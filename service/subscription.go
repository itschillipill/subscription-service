package service

import (
	"fmt"
	"regexp"
	"subscription-service/model"
	"subscription-service/repo"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repo.Repository
}

func NewSubscriptionService(repo *repo.Repository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	if !isValidDateFormat(req.StartDate) {
		return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY")
	}

	if req.EndDate != nil && !isValidDateFormat(*req.EndDate) {
		return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY")
	}

	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := s.repo.Create(sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *SubscriptionService) GetByID(id uuid.UUID) (*model.Subscription, error) {
	return s.repo.GetByID(id)
}

func (s *SubscriptionService) Update(id uuid.UUID, updates *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	if updates.StartDate != nil && !isValidDateFormat(*updates.StartDate) {
		return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY")
	}

	if updates.EndDate != nil && !isValidDateFormat(*updates.EndDate) {
		return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY")
	}

	return s.repo.Update(id, updates)
}

func (s *SubscriptionService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *SubscriptionService) List() ([]model.Subscription, error) {
	return s.repo.List()
}

func (s *SubscriptionService) CalculateTotalCost(filter *model.CostFilter) (*model.TotalCost, error) {
	if !isValidDateFormat(filter.StartDate) {
		return nil, fmt.Errorf("invalid start_date format, expected MM-YYYY")
	}

	if !isValidDateFormat(filter.EndDate) {
		return nil, fmt.Errorf("invalid end_date format, expected MM-YYYY")
	}

	return s.repo.CalculateTotalCost(filter)
}

func isValidDateFormat(date string) bool {
	pattern := `^(0[1-9]|1[0-2])-\d{4}$`
	matched, _ := regexp.MatchString(pattern, date)
	return matched
}
