package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) GetUserSettings(ctx context.Context, userID int) (*dbo.UserSettings, error) {
	const query = `
		SELECT thermal_printer_id, document_printer_id
		FROM user_settings
		WHERE user_id = $1`

	res := &dbo.UserSettings{}
	err := r.conn.QueryRowContext(ctx, query, userID).Scan(&res.ThermalPrinterID, &res.DocumentPrinterID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return res, nil
		}
		return nil, fmt.Errorf("get user settings: %w", err)
	}
	return res, nil
}

func (r *pgRepository) UpsertUserSettings(ctx context.Context, userID int, thermalPrinterID, documentPrinterID *int) error {
	const query = `
		INSERT INTO user_settings (user_id, thermal_printer_id, document_printer_id, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET thermal_printer_id = EXCLUDED.thermal_printer_id,
		    document_printer_id = EXCLUDED.document_printer_id,
		    updated_at = NOW()`

	if _, err := r.conn.ExecContext(ctx, query, userID, thermalPrinterID, documentPrinterID); err != nil {
		return fmt.Errorf("upsert user settings: %w", err)
	}
	return nil
}
