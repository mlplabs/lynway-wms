package barcodes

import (
	"bytes"
	"image/png"
	"testing"
)

func TestGenerateInternalEAN13(t *testing.T) {
	tests := []struct {
		name        string
		prefix      int
		companyCode int
		itemID      int
		want        string
		wantErr     bool
	}{
		{
			name:        "Обычный кейс",
			prefix:      20,
			companyCode: 48,
			itemID:      142,
			want:        "2048000001427",
			wantErr:     false,
		},
		{
			name:        "Минимальные значения (нули)",
			prefix:      20,
			companyCode: 0,
			itemID:      0,
			want:        "2000000000008",
			wantErr:     false,
		},
		{
			name:        "Максимальные значения",
			prefix:      29,
			companyCode: 99,
			itemID:      99999999,
			want:        "2999999999991",
			wantErr:     false,
		},
		{
			name:        "Ошибка: префикс меньше 20",
			prefix:      19,
			companyCode: 100,
			itemID:      1,
			wantErr:     true,
		},
		{
			name:        "Ошибка: префикс больше 29 (заводской 46)",
			prefix:      46,
			companyCode: 100,
			itemID:      1,
			wantErr:     true,
		},
		{
			name:        "Ошибка: код компании > 99",
			prefix:      20,
			companyCode: 100,
			itemID:      1,
			wantErr:     true,
		},
		{
			name:        "Ошибка: ID товара > 99999999",
			prefix:      20,
			companyCode: 1,
			itemID:      100000000,
			wantErr:     true,
		},
		{
			name:        "Ошибка: отрицательный ID",
			prefix:      20,
			companyCode: 1,
			itemID:      -5,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateInternalEAN13(tt.prefix, tt.companyCode, tt.itemID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateInternalEAN13() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("GenerateInternalEAN13() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateInternalEAN8(t *testing.T) {
	tests := []struct {
		name        string
		companyCode int
		itemID      int
		want        string
		wantErr     bool
	}{
		{
			name:        "Обычный кейс",
			companyCode: 24,
			itemID:      519,
			want:        "24005197",
			wantErr:     false,
		},
		{
			name:        "Минимальные значения",
			companyCode: 0,
			itemID:      0,
			want:        "00000000",
			wantErr:     false,
		},
		{
			name:        "Максимальные значения",
			companyCode: 99,
			itemID:      99999,
			want:        "99999995",
			wantErr:     false,
		},
		{
			name:        "Ошибка: код компании > 99",
			companyCode: 100,
			itemID:      1,
			wantErr:     true,
		},
		{
			name:        "Ошибка: ID товара > 99999",
			companyCode: 10,
			itemID:      100000,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateInternalEAN8(tt.companyCode, tt.itemID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateInternalEAN8() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("GenerateInternalEAN8() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInternalEAN(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		want    *InternalBarcode
		wantErr bool
	}{
		{
			name: "Валидный EAN-13",
			code: "2048000001427",
			want: &InternalBarcode{
				Format:      "EAN-13",
				Prefix:      20,
				CompanyCode: 48,
				ItemID:      142,
			},
			wantErr: false,
		},
		{
			name: "Валидный EAN-8",
			code: "24005197",
			want: &InternalBarcode{
				Format:      "EAN-8",
				Prefix:      0,
				CompanyCode: 24,
				ItemID:      519,
			},
			wantErr: false,
		},
		{
			name:    "Ошибка: битая контрольная сумма EAN-13",
			code:    "2048000001421", // последняя цифра изменена с 7 на 1
			wantErr: true,
		},
		{
			name:    "Ошибка: битая контрольная сумма EAN-8",
			code:    "24005190", // последняя цифра изменена с 6 на 0
			wantErr: true,
		},
		{
			name:    "Ошибка: неверная длина (12 символов)",
			code:    "204819000142",
			wantErr: true,
		},
		{
			name:    "Ошибка: буквы в штрихкоде",
			code:    "204819000142A",
			wantErr: true,
		},
		{
			name:    "Ошибка: внешний заводской префикс 460 (валидный по контрольной сумме)",
			code:    "4600000000017",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseInternalEAN(tt.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseInternalEAN() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && *got != *tt.want {
				t.Errorf("ParseInternalEAN() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestRoundTrip проверяет сквозной цикл: генерация -> парсинг для обоих форматов
func TestRoundTrip(t *testing.T) {
	// Проверка цикла для EAN-13
	ean13, err := GenerateInternalEAN13(25, 77, 88888888)
	if err != nil {
		t.Fatalf("Неожиданная ошибка генерации EAN-13: %v", err)
	}
	parsed13, err := ParseInternalEAN(ean13)
	if err != nil {
		t.Fatalf("Неожиданная ошибка парсинга EAN-13: %v", err)
	}
	if parsed13.Prefix != 25 || parsed13.CompanyCode != 77 || parsed13.ItemID != 88888888 {
		t.Errorf("Данные после парсинга EAN-13 не совпали: %+v", parsed13)
	}

	// Проверка цикла для EAN-8
	ean8, err := GenerateInternalEAN8(15, 43210)
	if err != nil {
		t.Fatalf("Неожиданная ошибка генерации EAN-8: %v", err)
	}
	parsed8, err := ParseInternalEAN(ean8)
	if err != nil {
		t.Fatalf("Неожиданная ошибка парсинга EAN-8: %v", err)
	}
	if parsed8.CompanyCode != 15 || parsed8.ItemID != 43210 {
		t.Errorf("Данные после парсинга EAN-8 не совпали: %+v", parsed8)
	}
}

func TestGenerateEANPNG(t *testing.T) {
	// 1. Валидная генерация PNG для EAN-13
	pngBytes, err := GenerateEANPNG("2048000001427", 285, 120)
	if err != nil {
		t.Fatalf("GenerateEANPNG() вернула ошибку: %v", err)
	}

	// Проверяем, что вернулся действительно валидный PNG нужных размеров
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("Результат не является валидным PNG: %v", err)
	}
	if img.Bounds().Dx() != 285 || img.Bounds().Dy() != 120 {
		t.Errorf("Неверные размеры PNG: получили %dx%d, ожидали 285x120", img.Bounds().Dx(), img.Bounds().Dy())
	}

	// 2. Ошибка при некорректном штрихкоде
	_, err = GenerateEANPNG("12345", 200, 100)
	if err == nil {
		t.Error("Ожидалась ошибка при передаче невалидного ШК, но получено nil")
	}

	// 3. Ошибка при нулевой ширине
	_, err = GenerateEANPNG("2048190001421", 0, 100)
	if err == nil {
		t.Error("Ожидалась ошибка при ширине 0, но получено nil")
	}
}
