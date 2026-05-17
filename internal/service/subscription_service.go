package service

import (
	"errors"
	"subscription-service/internal/models"
	"subscription-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepo
}

func NewSubscriptionService(repo *repository.SubscriptionRepo) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(sub *models.Subscription) error {
	if sub.ServiceName == "" || sub.Price <= 0 || sub.UserID == uuid.Nil {
		return errors.New("invalid subscription data")
	}
	sub.StartDate = time.Date(sub.StartDate.Year(), sub.StartDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	if sub.EndDate != nil {
		end := time.Date(sub.EndDate.Year(), sub.EndDate.Month(), 1, 0, 0, 0, 0, time.UTC)
		sub.EndDate = &end
		if sub.EndDate.Before(sub.StartDate) {
			return errors.New("end date cannot be before start date")
		}
	}
	return s.repo.Create(sub)
}

func (s *SubscriptionService) Get(id uuid.UUID) (*models.Subscription, error) {
	return s.repo.GetByID(id)
}

func (s *SubscriptionService) Update(sub *models.Subscription) error {
	existing, err := s.repo.GetByID(sub.ID)
	if err != nil || existing == nil {
		return errors.New("subscription not found")
	}
	if sub.ServiceName == "" || sub.Price <= 0 || sub.UserID == uuid.Nil {
		return errors.New("invalid subscription data")
	}
	sub.StartDate = time.Date(sub.StartDate.Year(), sub.StartDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	if sub.EndDate != nil {
		end := time.Date(sub.EndDate.Year(), sub.EndDate.Month(), 1, 0, 0, 0, 0, time.UTC)
		sub.EndDate = &end
		if sub.EndDate.Before(sub.StartDate) {
			return errors.New("end date cannot be before start date")
		}
	}
	return s.repo.Update(sub)
}

func (s *SubscriptionService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *SubscriptionService) List(limit, offset int) ([]models.Subscription, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.List(limit, offset)
}

func (s *SubscriptionService) AggregateByPeriod(startMonth, endMonth string, userID *uuid.UUID, serviceName *string) (int, error) {
	start, err := time.Parse("01-2006", startMonth)
	if err != nil {
		return 0, errors.New("invalid start_date format, expected MM-YYYY")
	}
	end, err := time.Parse("01-2006", endMonth)
	if err != nil {
		return 0, errors.New("invalid end_date format, expected MM-YYYY")
	}
	start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	end = time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)
	return s.repo.AggregateByPeriod(start, end, userID, serviceName)
}
