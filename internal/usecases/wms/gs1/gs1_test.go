package gs1

import (
	"testing"
)

func TestParseGS1(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantErr       bool
		wantGTIN      string
		wantEAN13     string
		wantSerial    string
		wantSSCC      string
		wantBatch     string
		wantExpiry    string // YYYY-MM-DD
		wantCryptoKey string
		wantCryptoSig string
		wantUniqueCIS string
	}{
		{
			name:          "Реальный КИЗ (Одежда/Обувь: AI 01 + 21 со спецсимволами + 91 + 92)",
			input:         "]d20104670033010053215!\"%&'()*+,-./\x1d91FFD0\x1d92dGVzdC1zaWduYXR1cmUtNDQtY2hhcnMtbG9uZy1leGFtcGxl",
			wantGTIN:      "04670033010053",
			wantEAN13:     "4670033010053",
			wantSerial:    "5!\"%&'()*+,-./",
			wantCryptoKey: "FFD0",
			wantCryptoSig: "dGVzdC1zaWduYXR1cmUtNDQtY2hhcnMtbG9uZy1leGFtcGxl",
			wantUniqueCIS: "0104670033010053215!\"%&'()*+,-./",
		},
		{
			name:          "Реальный КИЗ (Вода/Молочка/БАД: AI 01 + 21 + короткий 93)",
			input:         "010460700489123421abc123XYZ\x1d93dGVz",
			wantGTIN:      "04607004891234",
			wantEAN13:     "4607004891234",
			wantSerial:    "abc123XYZ",
			wantCryptoSig: "dGVz",
			wantUniqueCIS: "010460700489123421abc123XYZ",
		},
		{
			name:          "Фарма / Продуктовый GS1 DataMatrix (01 + 17 годен до + 10 партия + 21 серия)",
			input:         "01046012345678901727050010B2026-09\x1d21SN00019482",
			wantGTIN:      "04601234567890",
			wantEAN13:     "4601234567890",
			wantExpiry:    "2027-05-31", // день 00 -> последний день мая 2027
			wantBatch:     "B2026-09",
			wantSerial:    "SN00019482",
			wantUniqueCIS: "010460123456789021SN00019482",
		},
		{
			name:     "Транспортная этикетка палеты GS1-128 (AI 00 SSCC)",
			input:    "]C100346070048900000125",
			wantSSCC: "346070048900000125",
		},
		{
			name:    "Ошибка: сканер съел \\x1d, и 93 прилипло к серийнику (превышена maxLen=20 для AI 21)",
			input:   "010460700489123421veryLongSerialNumber1234593dGVz",
			wantErr: true,
		},
		{
			name:    "Ошибка: битый/неполный GTIN",
			input:   "0104607004",
			wantErr: true,
		},
		{
			name:    "Ошибка: пустая строка",
			input:   "   ",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseGS1(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, но получено nil (результат: %+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}

			if got.GTIN != tc.wantGTIN {
				t.Errorf("GTIN = %q, ожидалось %q", got.GTIN, tc.wantGTIN)
			}
			if got.EAN13 != tc.wantEAN13 {
				t.Errorf("EAN13 = %q, ожидалось %q", got.EAN13, tc.wantEAN13)
			}
			if got.Serial != tc.wantSerial {
				t.Errorf("Serial = %q, ожидалось %q", got.Serial, tc.wantSerial)
			}
			if got.SSCC != tc.wantSSCC {
				t.Errorf("SSCC = %q, ожидалось %q", got.SSCC, tc.wantSSCC)
			}
			if got.BatchLot != tc.wantBatch {
				t.Errorf("BatchLot = %q, ожидалось %q", got.BatchLot, tc.wantBatch)
			}
			if got.CryptoKey != tc.wantCryptoKey {
				t.Errorf("CryptoKey = %q, ожидалось %q", got.CryptoKey, tc.wantCryptoKey)
			}
			if got.CryptoSign != tc.wantCryptoSig {
				t.Errorf("CryptoSign = %q, ожидалось %q", got.CryptoSign, tc.wantCryptoSig)
			}
			if got.UniqueCIS != tc.wantUniqueCIS {
				t.Errorf("UniqueCIS = %q, ожидалось %q", got.UniqueCIS, tc.wantUniqueCIS)
			}
			if tc.wantExpiry != "" {
				if got.ExpiryDate == nil {
					t.Fatalf("ExpiryDate = nil, ожидалось %q", tc.wantExpiry)
				}
				if actual := got.ExpiryDate.Format("2006-01-02"); actual != tc.wantExpiry {
					t.Errorf("ExpiryDate = %q, ожидалось %q", actual, tc.wantExpiry)
				}
			}
		})
	}
}
