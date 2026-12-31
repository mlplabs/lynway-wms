package workconfig

import (
	"context"
	"encoding/json"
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
	if store.workplaceCount() != 0 {
		t.Fatalf("resolve must not create workplaces, got %d", store.workplaceCount())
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

func TestSetDefaultCreatesImplicitWorkplaceAndDropsRedundantOverride(t *testing.T) {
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
	if store.workplaceCount() != 1 {
		t.Fatalf("expected one implicit workplace, got %d", store.workplaceCount())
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
	if source := snapshot.Source("a"); source.Layer != LayerWorkplace || source.WorkplaceID == nil {
		t.Fatalf("a source = %+v, want workplace", source)
	}

	// Setting the inherited value must remove the override from the mask.
	if err := service.SetDefault(ctx, 7, Patch{"a": "base"}); err != nil {
		t.Fatalf("set inherited value: %v", err)
	}
	wp, err := store.FindUserDefaultWorkplace(ctx, 7)
	if err != nil || wp == nil {
		t.Fatalf("find workplace: %v, %+v", err, wp)
	}
	if _, exists := wp.Values["a"]; exists {
		t.Fatal("redundant override a must be removed")
	}
	if _, exists := wp.Values["c"]; !exists {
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

func TestResetRemovesWorkplaceWhenEmpty(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	service := NewService(store)

	if err := service.SetDefault(ctx, 1, Patch{"a": 1}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := service.ResetDefault(ctx, 1, "a"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if store.workplaceCount() != 0 {
		t.Fatalf("empty implicit workplace must be deleted, got %d", store.workplaceCount())
	}
}

func TestZoneWorkplacePrecedenceAndFallback(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"base": "yes"}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if err := service.SetDefault(ctx, 5, Patch{"printer": "user", "userOnly": true}); err != nil {
		t.Fatalf("set default: %v", err)
	}

	zoneID := 11
	zoneSubject := Subject{UserID: 5, ZoneID: &zoneID}

	// A zone without its own workplace inherits the user's implicit workplace.
	snapshot, err := service.Resolve(ctx, zoneSubject)
	if err != nil {
		t.Fatalf("resolve zone fallback: %v", err)
	}
	var printer string
	if ok, _ := snapshot.Get("printer", &printer); !ok || printer != "user" {
		t.Fatalf("zone fallback printer = %q, ok=%v", printer, ok)
	}

	// Once the zone has a workplace, the chain is base -> preset -> zone.
	if err := service.SetHere(ctx, zoneSubject, Patch{"printer": "zone", "extra": 1}); err != nil {
		t.Fatalf("set here: %v", err)
	}
	snapshot, err = service.Resolve(ctx, zoneSubject)
	if err != nil {
		t.Fatalf("resolve zone: %v", err)
	}
	if ok, _ := snapshot.Get("printer", &printer); !ok || printer != "zone" {
		t.Fatalf("zone printer = %q, ok=%v", printer, ok)
	}
	if snapshot.Has("userOnly") {
		t.Fatal("zone workplace must not merge the user's personal workplace")
	}

	// The user's default context is unchanged.
	personal, err := service.Resolve(ctx, Subject{UserID: 5})
	if err != nil {
		t.Fatalf("resolve personal: %v", err)
	}
	if ok, _ := personal.Get("printer", &printer); !ok || printer != "user" {
		t.Fatalf("personal printer = %q, ok=%v", printer, ok)
	}

	// Resetting the zone override falls back to the user's workplace again? No:
	// the zone workplace still exists because "extra" remains, so printer is inherited
	// from base (absent), not from the personal workplace.
	if err := service.ResetHere(ctx, zoneSubject, "printer"); err != nil {
		t.Fatalf("reset here: %v", err)
	}
	snapshot, err = service.Resolve(ctx, zoneSubject)
	if err != nil {
		t.Fatalf("resolve zone after reset: %v", err)
	}
	if snapshot.Has("printer") {
		t.Fatal("printer must not leak from personal workplace into zone chain")
	}

	// Removing the last zone override deletes the workplace, and fallback returns.
	if err := service.ResetHere(ctx, zoneSubject, "extra"); err != nil {
		t.Fatalf("reset here last: %v", err)
	}
	snapshot, err = service.Resolve(ctx, zoneSubject)
	if err != nil {
		t.Fatalf("resolve zone after delete: %v", err)
	}
	if ok, _ := snapshot.Get("printer", &printer); !ok || printer != "user" {
		t.Fatalf("fallback printer = %q, ok=%v", printer, ok)
	}
}

func TestSetHereWithoutZoneWritesDefaultWorkplace(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	service := NewService(store)

	if err := service.SetHere(ctx, Subject{UserID: 3}, Patch{"x": "y"}); err != nil {
		t.Fatalf("set here: %v", err)
	}
	wp, err := store.FindUserDefaultWorkplace(ctx, 3)
	if err != nil || wp == nil {
		t.Fatalf("expected user workplace, got %v, %+v", err, wp)
	}
	if _, ok := wp.Values["x"]; !ok {
		t.Fatal("expected x override on user workplace")
	}
}

func TestPresetInheritanceAndCopy(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	common := NewCommon(store)
	service := NewService(store)

	if err := common.SetBase(ctx, Patch{"a": "base", "b": "base"}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	preset, err := common.CreatePreset(ctx, "default", Patch{"a": "preset", "b": "preset", "p": 1})
	if err != nil {
		t.Fatalf("create preset: %v", err)
	}
	if err := common.LinkPresetToDefault(ctx, 10, &preset.ID); err != nil {
		t.Fatalf("link preset: %v", err)
	}

	snapshot, err := service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var a string
	if ok, _ := snapshot.Get("a", &a); !ok || a != "preset" {
		t.Fatalf("a = %q, ok=%v", a, ok)
	}
	if source := snapshot.Source("a"); source.Layer != LayerPreset || source.PresetID == nil || *source.PresetID != preset.ID {
		t.Fatalf("a source = %+v", source)
	}

	// Workplace overrides only the selected key.
	if err := service.SetDefault(ctx, 10, Patch{"b": "user"}); err != nil {
		t.Fatalf("set default: %v", err)
	}
	snapshot, err = service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var b string
	if ok, _ := snapshot.Get("b", &b); !ok || b != "user" {
		t.Fatalf("b = %q", b)
	}
	if source := snapshot.Source("b"); source.Layer != LayerWorkplace {
		t.Fatalf("b source = %+v", source)
	}
	if source := snapshot.Source("a"); source.Layer != LayerPreset {
		t.Fatalf("a source = %+v", source)
	}

	// Editing the linked preset changes inherited keys but not workplace overrides.
	if _, err := common.ReplacePreset(ctx, preset.ID, "default", Patch{"a": "preset2", "b": "preset2", "p": 2}); err != nil {
		t.Fatalf("replace preset: %v", err)
	}
	snapshot, err = service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if ok, _ := snapshot.Get("a", &a); !ok || a != "preset2" {
		t.Fatalf("a after preset edit = %q", a)
	}
	if ok, _ := snapshot.Get("b", &b); !ok || b != "user" {
		t.Fatalf("b after preset edit = %q", b)
	}

	// Copy creates independent values.
	if err := common.CopyPresetToDefault(ctx, 20, preset.ID); err != nil {
		t.Fatalf("copy preset: %v", err)
	}
	if _, err := common.ReplacePreset(ctx, preset.ID, "default", Patch{"a": "preset3"}); err != nil {
		t.Fatalf("replace preset again: %v", err)
	}
	copied, err := service.Resolve(ctx, Subject{UserID: 20})
	if err != nil {
		t.Fatalf("resolve copy: %v", err)
	}
	if ok, _ := copied.Get("a", &a); !ok || a != "preset2" {
		t.Fatalf("copy a = %q, want preset2", a)
	}
	if source := copied.Source("a"); source.Layer != LayerWorkplace {
		t.Fatalf("copy source = %+v, want workplace", source)
	}

	// Unlinking/removing preset resets inherited value to base.
	if err := common.DeletePreset(ctx, preset.ID); err != nil {
		t.Fatalf("delete preset: %v", err)
	}
	snapshot, err = service.Resolve(ctx, Subject{UserID: 10})
	if err != nil {
		t.Fatalf("resolve after delete: %v", err)
	}
	if ok, _ := snapshot.Get("a", &a); !ok || a != "base" {
		t.Fatalf("a after preset delete = %q, ok=%v", a, ok)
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
	if source := snapshot.Source("printer"); source.Layer != LayerWorkplace {
		t.Fatalf("source = %+v, want workplace", source)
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
	if err := common.LinkPresetToDefault(ctx, 0, &preset.ID); err == nil {
		t.Fatal("expected user required error")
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
