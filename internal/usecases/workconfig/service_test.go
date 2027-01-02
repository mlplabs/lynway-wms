package workconfig

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestResolveBaseWithoutCreatingRecords(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"theme": "dark", "print.printer.thermal": nil}); err != nil {
		t.Fatalf("set base: %v", err)
	}

	snapshot, err := service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if store.userSetCount() != 0 {
		t.Fatalf("resolve must not create user sets, got %d", store.userSetCount())
	}

	var theme string
	ok, err := snapshot.Get("theme", &theme)
	if err != nil || !ok || theme != "dark" {
		t.Fatalf("theme = %q, ok=%v, err=%v", theme, ok, err)
	}
	if source := snapshot.Source("theme"); source.Layer != LayerBase {
		t.Fatalf("theme source = %+v, want base", source)
	}
	raw, ok := snapshot.Raw("print.printer.thermal")
	if !ok || string(raw) != "null" {
		t.Fatalf("explicit null base value = %q, present=%v", raw, ok)
	}
}

func TestSetDefaultCreatesImplicitUserSetAndDropsRedundantOverride(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"a": "base", "b": "base"}); err != nil {
		t.Fatalf("set base: %v", err)
	}

	if err := service.SetDefault(ctx, 7, Patch{"a": "user", "c": 42}); err != nil {
		t.Fatalf("set default: %v", err)
	}
	if store.userSetCount() != 1 {
		t.Fatalf("expected one implicit user set, got %d", store.userSetCount())
	}

	snapshot, err := service.Resolve(ctx, Subject{UserID: 7})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var a string
	if ok, _ := snapshot.Get("a", &a); !ok || a != "user" {
		t.Fatalf("a = %q, ok=%v", a, ok)
	}
	var c int
	if ok, _ := snapshot.Get("c", &c); !ok || c != 42 {
		t.Fatalf("c = %d, ok=%v", c, ok)
	}
	// b is inherited and its source must remain base.
	if source := snapshot.Source("b"); source.Layer != LayerBase {
		t.Fatalf("b source = %+v, want base", source)
	}
	if source := snapshot.Source("a"); source.Layer != LayerUser || source.UserSetID == nil {
		t.Fatalf("a source = %+v, want user", source)
	}

	// Setting the inherited value must remove the override from the mask.
	if err := service.SetDefault(ctx, 7, Patch{"a": "base"}); err != nil {
		t.Fatalf("set inherited value: %v", err)
	}
	set, err := store.FindUserDefaultSet(ctx, 7)
	if err != nil || set == nil {
		t.Fatalf("find user set: %v, %+v", err, set)
	}
	if _, exists := set.Values["a"]; exists {
		t.Fatal("redundant override a must be removed")
	}
	if _, exists := set.Values["c"]; !exists {
		t.Fatal("unrelated override c must remain")
	}

	// Other users are unaffected.
	other, err := service.Resolve(ctx, Subject{UserID: 8})
	if err != nil {
		t.Fatalf("resolve other: %v", err)
	}
	if ok, _ := other.Get("a", &a); !ok || a != "base" {
		t.Fatalf("other user a = %q, ok=%v", a, ok)
	}
}

func TestResetRemovesUserSetWhenEmpty(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	service := NewService(store)

	if err := service.SetDefault(ctx, 1, Patch{"a": 1}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := service.ResetDefault(ctx, 1, "a"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if store.userSetCount() != 0 {
		t.Fatalf("empty implicit user set must be deleted, got %d", store.userSetCount())
	}
}

func TestResolveSetResolvesExplicitUserSet(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"base": "yes"}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if err := service.SetDefault(ctx, 5, Patch{"printer": "default"}); err != nil {
		t.Fatalf("set default: %v", err)
	}
	second, err := store.CreateUserSet(ctx, 5, "second", Values{"printer": json.RawMessage(`"second"`)})
	if err != nil {
		t.Fatalf("create second set: %v", err)
	}

	personal, err := service.Resolve(ctx, Subject{UserID: 5})
	if err != nil {
		t.Fatalf("resolve default: %v", err)
	}
	var printer string
	if ok, _ := personal.Get("printer", &printer); !ok || printer != "default" {
		t.Fatalf("default set printer = %q, ok=%v", printer, ok)
	}
	if source := personal.Source("printer"); source.Layer != LayerUser || source.UserSetID == nil {
		t.Fatalf("default set source = %+v", source)
	}

	explicit, err := service.ResolveSet(ctx, second.ID)
	if err != nil {
		t.Fatalf("resolve second set: %v", err)
	}
	if ok, _ := explicit.Get("printer", &printer); !ok || printer != "second" {
		t.Fatalf("second set printer = %q, ok=%v", printer, ok)
	}
	if source := explicit.Source("base"); source.Layer != LayerBase {
		t.Fatalf("second set base source = %+v", source)
	}
	if source := explicit.Source("printer"); source.UserSetID == nil || *source.UserSetID != second.ID {
		t.Fatalf("second set source = %+v", source)
	}
}

func TestPresetApplicationCopiesValuesIndependently(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"a": "base", "b": "base"}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if err := service.SetDefault(ctx, 10, Patch{"a": "old", "b": "old", "x": 1}); err != nil {
		t.Fatalf("set default: %v", err)
	}
	preset, err := common.CreatePreset(ctx, "default", Patch{"a": "preset", "p": 1})
	if err != nil {
		t.Fatalf("create preset: %v", err)
	}
	if err := common.ApplyPresetToDefault(ctx, 10, preset.ID); err != nil {
		t.Fatalf("apply preset to default: %v", err)
	}

	snapshot, err := service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var a string
	if ok, _ := snapshot.Get("a", &a); !ok || a != "preset" {
		t.Fatalf("a = %q, ok=%v", a, ok)
	}
	if snapshot.Has("x") {
		t.Fatal("preset must replace the whole set, not merge with old overrides")
	}
	if ok, _ := snapshot.Get("b", &a); !ok || a != "base" {
		t.Fatalf("b = %q, ok=%v, want inherited base", a, ok)
	}
	if source := snapshot.Source("a"); source.Layer != LayerUser {
		t.Fatalf("a source = %+v, want user", source)
	}

	// Editing the preset does not affect already copied user values.
	if _, err := common.ReplacePreset(ctx, preset.ID, "default", Patch{"a": "preset2", "p": 2}); err != nil {
		t.Fatalf("replace preset: %v", err)
	}
	snapshot, err = service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve after preset edit: %v", err)
	}
	if ok, _ := snapshot.Get("a", &a); !ok || a != "preset" {
		t.Fatalf("a after preset edit = %q, want preset", a)
	}

	// Creating a new user set from the preset copies the current preset values.
	second, err := common.CreateUserSetFromPreset(ctx, 10, "work", preset.ID)
	if err != nil {
		t.Fatalf("create user set from preset: %v", err)
	}
	if second.Name != "work" || second.UserID != 10 {
		t.Fatalf("new user set = %+v", second)
	}
	explicit, err := service.ResolveSet(ctx, second.ID)
	if err != nil {
		t.Fatalf("resolve new set: %v", err)
	}
	if ok, _ := explicit.Get("a", &a); !ok || a != "preset2" {
		t.Fatalf("new set a = %q, ok=%v", a, ok)
	}
	defaultSet, err := service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve default set: %v", err)
	}
	var defaultA string
	if ok, _ := defaultSet.Get("a", &defaultA); !ok || defaultA != "preset" {
		t.Fatalf("default set a = %q, want preset", defaultA)
	}

	// Applying a preset to an existing set replaces its values completely.
	if err := common.ApplyPresetToSet(ctx, preset.ID, second.ID); err != nil {
		t.Fatalf("apply preset to set: %v", err)
	}
	updated, err := service.ResolveSet(ctx, second.ID)
	if err != nil {
		t.Fatalf("resolve updated set: %v", err)
	}
	if ok, _ := updated.Get("a", &a); !ok || a != "preset2" {
		t.Fatalf("updated set a = %q", a)
	}

	// Deleting the preset does not affect existing user sets.
	if err := common.DeletePreset(ctx, preset.ID); err != nil {
		t.Fatalf("delete preset: %v", err)
	}
	copied, err := service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve after preset delete: %v", err)
	}
	if ok, _ := copied.Get("a", &a); !ok || a != "preset" {
		t.Fatalf("a after preset delete = %q, ok=%v", a, ok)
	}

	if _, err := common.CreateUserSetFromPreset(ctx, 10, "work", preset.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found for deleted preset, got %v", err)
	}
	if _, err := common.CreateUserSetFromPreset(ctx, 10, "work", 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found for missing preset, got %v", err)
	}
}

func TestApplyEmptyPresetToDefaultRemovesSet(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := service.SetDefault(ctx, 2, Patch{"a": 1}); err != nil {
		t.Fatalf("set default: %v", err)
	}
	preset, err := common.CreatePreset(ctx, "empty", Patch{})
	if err != nil {
		t.Fatalf("create preset: %v", err)
	}
	if err := common.ApplyPresetToDefault(ctx, 2, preset.ID); err != nil {
		t.Fatalf("apply empty preset: %v", err)
	}
	if store.userSetCount() != 0 {
		t.Fatalf("empty default set must be removed, got %d", store.userSetCount())
	}
}

func TestExplicitNullIsDistinctFromAbsent(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"printer": 5}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if err := service.SetDefault(ctx, 1, Patch{"printer": nil}); err != nil {
		t.Fatalf("set explicit auto: %v", err)
	}

	snapshot, err := service.Resolve(ctx, Subject{UserID: 1})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !snapshot.Has("printer") {
		t.Fatal("explicit null must remain present")
	}
	raw, _ := snapshot.Raw("printer")
	if string(raw) != "null" {
		t.Fatalf("raw = %q, want null", raw)
	}
	if source := snapshot.Source("printer"); source.Layer != LayerUser {
		t.Fatalf("source = %+v, want user", source)
	}

	if err := service.ResetDefault(ctx, 1, "printer"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	snapshot, err = service.Resolve(ctx, Subject{UserID: 1})
	if err != nil {
		t.Fatalf("resolve after reset: %v", err)
	}
	var id int
	if ok, _ := snapshot.Get("printer", &id); !ok || id != 5 {
		t.Fatalf("printer = %d, ok=%v, want inherited 5", id, ok)
	}
}

func TestPresetCRUDValidation(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)

	if _, err := common.CreatePreset(ctx, "", Patch{"a": 1}); err == nil {
		t.Fatal("expected error for empty preset name")
	}
	preset, err := common.CreatePreset(ctx, "one", Patch{"a": 1})
	if err != nil {
		t.Fatalf("create preset: %v", err)
	}
	list, err := common.ListPresets(ctx)
	if err != nil || len(list) != 1 || list[0].ID != preset.ID {
		t.Fatalf("list presets = %+v, err=%v", list, err)
	}
	if _, err := common.GetPreset(ctx, 999); err == nil {
		t.Fatal("expected not found for missing preset")
	}
	if err := common.ApplyPresetToDefault(ctx, 0, preset.ID); !errors.Is(err, ErrUserRequired) {
		t.Fatalf("expected user required error, got %v", err)
	}
	if _, err := common.CreateUserSetFromPreset(ctx, 1, "", preset.ID); !errors.Is(err, ErrInvalidUserSet) {
		t.Fatalf("expected invalid user set error, got %v", err)
	}
	if _, err := common.CreateUserSetFromPreset(ctx, 1, "work", preset.ID); err != nil {
		t.Fatalf("create user set from preset: %v", err)
	}
	if _, err := common.CreateUserSetFromPreset(ctx, 1, "work", preset.ID); !errors.Is(err, ErrUserSetExists) {
		t.Fatalf("expected duplicate user set error, got %v", err)
	}
}

func TestSnapshotGetRawAndValues(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	service := NewService(store)
	if err := service.SetDefault(ctx, 1, Patch{"num": json.Number("12"), "str": "value"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	snapshot, err := service.Resolve(ctx, Subject{UserID: 1})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var num int
	if ok, err := snapshot.Get("num", &num); err != nil || !ok || num != 12 {
		t.Fatalf("num = %d, ok=%v, err=%v", num, ok, err)
	}
	if ok, err := snapshot.Get("missing", &num); err != nil || ok {
		t.Fatalf("missing lookup = ok:%v err:%v", ok, err)
	}
	values := snapshot.Values()
	if len(values) != 2 {
		t.Fatalf("values len = %d", len(values))
	}
	if got := snapshot.Source("missing"); got.Layer != LayerUnknown {
		t.Fatalf("missing source = %+v", got)
	}
	if len(snapshot.Keys()) != 2 {
		t.Fatalf("keys len = %d", len(snapshot.Keys()))
	}
}
