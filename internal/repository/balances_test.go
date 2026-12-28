package repository

import "testing"

func TestParseBalanceCursor(t *testing.T) {
	tests := []struct {
		name                        string
		cursor                      string
		wantWhs, wantZone, wantCell int
		wantCnt, wantItm, wantLot   int
		wantSerial                  int
		wantOK                      bool
	}{
		{
			name:   "empty",
			cursor: "",
		},
		{
			name:       "legacy five parts",
			cursor:     "1:2:15:10:42",
			wantWhs:    1,
			wantZone:   2,
			wantCell:   15,
			wantCnt:    10,
			wantItm:    42,
			wantLot:    0,
			wantSerial: 0,
			wantOK:     true,
		},
		{
			name:       "seven parts",
			cursor:     "1:2:15:10:42:7:8",
			wantWhs:    1,
			wantZone:   2,
			wantCell:   15,
			wantCnt:    10,
			wantItm:    42,
			wantLot:    7,
			wantSerial: 8,
			wantOK:     true,
		},
		{
			name:   "invalid length",
			cursor: "1:2:15:10:42:7",
		},
		{
			name:   "invalid value",
			cursor: "1:2:x:10:42:7:8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			whs, zone, cell, cnt, itm, lot, serial, ok := parseBalanceCursor(tt.cursor)
			if ok != tt.wantOK ||
				whs != tt.wantWhs || zone != tt.wantZone || cell != tt.wantCell ||
				cnt != tt.wantCnt || itm != tt.wantItm || lot != tt.wantLot || serial != tt.wantSerial {
				t.Fatalf("parseBalanceCursor(%q) = (%d,%d,%d,%d,%d,%d,%d,%v), want (%d,%d,%d,%d,%d,%d,%d,%v)",
					tt.cursor, whs, zone, cell, cnt, itm, lot, serial, ok,
					tt.wantWhs, tt.wantZone, tt.wantCell, tt.wantCnt, tt.wantItm, tt.wantLot, tt.wantSerial, tt.wantOK)
			}
		})
	}
}
