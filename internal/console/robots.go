package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Store) ChipLotPage(ctx context.Context, current, size int, keyword string) (Page[ChipLot], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[ChipLot]{Records: make([]ChipLot, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_chip_lots WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询馆藏芯片批次列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item ChipLot
		var date *time.Time
		if err := rows.Scan(&item.ID, &item.Title, &item.MaterialClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status); err != nil {
			return page, fmt.Errorf("读取馆藏芯片批次信息: %w", err)
		}
		item.CatalogedOn = formatDate(date)
		page.Records = append(page.Records, item)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取馆藏芯片批次列表: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_chip_lots WHERE deleted_at IS NULL AND (title ILIKE $1 OR accession_number ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计馆藏芯片批次数量: %w", err)
	}
	return page, nil
}

func (s *Store) ChipLotList(ctx context.Context) ([]ChipLot, error) {
	page, err := s.ChipLotPage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) ChipLotByID(ctx context.Context, id string) (ChipLot, error) {
	var item ChipLot
	var date *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status
		FROM console_chip_lots WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&item.ID, &item.Title, &item.MaterialClass, &date, &item.AccessionNumber, &item.RepositoryCode, &item.StorageZone, &item.DonorName, &item.CuratorContact, &item.ConditionStatus, &item.Status,
	)
	item.CatalogedOn = formatDate(date)
	return item, wrap("查询馆藏芯片批次", err)
}

func (s *Store) CreateChipLot(ctx context.Context, item ChipLot) (ChipLot, error) {
	item.ID = uuid.NewString()
	_, err := s.pool.Exec(ctx, `INSERT INTO console_chip_lots(id,title,material_class,cataloged_on,accession_number,repository_code,storage_zone,donor_name,curator_contact,condition_status,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.ID, strings.TrimSpace(item.Title), item.MaterialClass, parseDate(item.CatalogedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status)
	return item, wrap("新增馆藏芯片批次", err)
}

func (s *Store) UpdateChipLot(ctx context.Context, item ChipLot) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_chip_lots SET title=$1,material_class=$2,cataloged_on=$3,accession_number=$4,repository_code=$5,storage_zone=$6,donor_name=$7,curator_contact=$8,condition_status=$9,status=$10,updated_at=now()
		WHERE id=$11 AND deleted_at IS NULL`, strings.TrimSpace(item.Title), item.MaterialClass, parseDate(item.CatalogedOn), item.AccessionNumber, item.RepositoryCode, item.StorageZone, item.DonorName, item.CuratorContact, item.ConditionStatus, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新馆藏芯片批次: 记录不存在")
	}
	return wrap("更新馆藏芯片批次", err)
}

func (s *Store) DeleteChipLot(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_chip_lots SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除馆藏芯片批次: 记录不存在")
	}
	return wrap("删除馆藏芯片批次", err)
}
