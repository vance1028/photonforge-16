package console

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Store) GasReadingPage(ctx context.Context, current, size int, chip_lotID string) (Page[GasReading], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[GasReading]{Records: make([]GasReading, 0), Current: current, Size: size}
	where := ""
	args := []any{size, offset}
	if chip_lotID != "" {
		where = "WHERE h.chip_lot_id=$3"
		args = append(args, chip_lotID)
	}
	rows, err := s.pool.Query(ctx, `SELECT h.id,h.chip_lot_id,e.title,h.relative_humidity,h.temperature_c,h.illuminance_lux,h.acidity_ph,h.pest_index,h.remark,h.recorded_at
		FROM console_optical_readings h JOIN console_chip_lots e ON e.id=h.chip_lot_id `+where+` ORDER BY h.recorded_at DESC LIMIT $1 OFFSET $2`, args...)
	if err != nil {
		return page, fmt.Errorf("查询舱室环境记录: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item GasReading
		if err := rows.Scan(&item.ID, &item.ChipLotID, &item.ChipLotTitle, &item.RelativeHumidity, &item.TemperatureC, &item.IlluminanceLux, &item.AcidityPH, &item.PestIndex, &item.Remark, &item.RecordedAt); err != nil {
			return page, fmt.Errorf("读取舱室环境记录: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	countQuery := `SELECT count(*) FROM console_optical_readings`
	countArgs := []any{}
	if chip_lotID != "" {
		countQuery += ` WHERE chip_lot_id=$1`
		countArgs = append(countArgs, chip_lotID)
	}
	if err := s.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计舱室环境记录: %w", err)
	}
	return page, rows.Err()
}

func (s *Store) CreateGasReading(ctx context.Context, item GasReading) (GasReading, error) {
	item.ID = uuid.NewString()
	if item.RecordedAt.IsZero() {
		if err := s.pool.QueryRow(ctx, `INSERT INTO console_optical_readings(id,chip_lot_id,relative_humidity,temperature_c,illuminance_lux,acidity_ph,pest_index,remark)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING recorded_at`, item.ID, item.ChipLotID, item.RelativeHumidity, item.TemperatureC, item.IlluminanceLux, item.AcidityPH, item.PestIndex, item.Remark).Scan(&item.RecordedAt); err != nil {
			return GasReading{}, wrap("新增舱室环境记录", err)
		}
	} else {
		_, err := s.pool.Exec(ctx, `INSERT INTO console_optical_readings(id,chip_lot_id,relative_humidity,temperature_c,illuminance_lux,acidity_ph,pest_index,remark,recorded_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.ID, item.ChipLotID, item.RelativeHumidity, item.TemperatureC, item.IlluminanceLux, item.AcidityPH, item.PestIndex, item.Remark, item.RecordedAt)
		if err != nil {
			return GasReading{}, wrap("新增舱室环境记录", err)
		}
	}
	return item, nil
}

func (s *Store) LogPage(ctx context.Context, current, size int) (Page[Log], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[Log]{Records: make([]Log, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,username,operation,method,ip,created_at FROM console_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询日志: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Log
		if err := rows.Scan(&item.ID, &item.Username, &item.Operation, &item.Method, &item.IP, &item.CreateTime); err != nil {
			return page, fmt.Errorf("读取日志: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_logs`).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计日志: %w", err)
	}
	return page, rows.Err()
}
