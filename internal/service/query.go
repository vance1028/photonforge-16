package service

import (
	"context"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/pagination"
)

func (s *Service) SearchMeasurementJobs(ctx context.Context, query pagination.Query, case_recordID string, status domain.MeasurementJobStatus) (pagination.Page[domain.MeasurementJob], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListMeasurementJobs(ctx, query.Offset, query.Limit, case_recordID, status)
	if err != nil {
		return pagination.Page[domain.MeasurementJob]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
