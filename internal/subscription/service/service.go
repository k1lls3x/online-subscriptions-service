package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog"

	db "online-subscriptions-service/internal/gen/subscription"
	"online-subscriptions-service/internal/subscription/repository"
)

var (
	ErrNotFound         = errors.New("subscription not found")
	ErrInvalidDate      = errors.New("invalid date format, expected MM-YYYY")
	ErrInvalidUserID    = errors.New("invalid user_id format")
	ErrInvalidID        = errors.New("invalid id format")
	ErrInvalidPrice     = errors.New("price must be non-negative")
	ErrEmptyServiceName = errors.New("service_name is required")
)

type Service struct {
	repo *repository.Repository
	log  zerolog.Logger
}

func New(repo *repository.Repository, log zerolog.Logger) *Service {
	return &Service{
		repo: repo,
		log:  log.With().Str("layer", "service").Logger(),
	}
}

// CreateRequest represents the request to create a subscription
type CreateRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int32   `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"` // MM-YYYY
	EndDate     *string `json:"end_date"`   // MM-YYYY, optional
}

// UpdateRequest represents the request to update a subscription
type UpdateRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int32   `json:"price"`
	StartDate   string  `json:"start_date"` // MM-YYYY
	EndDate     *string `json:"end_date"`   // MM-YYYY, optional
}

// SubscriptionResponse represents the response for a subscription
type SubscriptionResponse struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	ServiceName string  `json:"service_name"`
	Price       int32   `json:"price"`
	StartDate   string  `json:"start_date"` // MM-YYYY
	EndDate     *string `json:"end_date"`   // MM-YYYY, optional
	CreatedAt   string  `json:"created_at"`
}

// TotalCostRequest represents the request for total cost calculation
type TotalCostRequest struct {
	UserID      string  `json:"user_id"`
	ServiceName *string `json:"service_name"` // optional filter
	PeriodStart string  `json:"period_start"` // MM-YYYY
	PeriodEnd   string  `json:"period_end"`   // MM-YYYY
}

// TotalCostResponse represents the response for total cost calculation
type TotalCostResponse struct {
	TotalAmount int64  `json:"total_amount"`
	UserID      string `json:"user_id"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
}

// parseMonthYear parses date in MM-YYYY format to pgtype.Date (first day of month)
func parseMonthYear(s string) (pgtype.Date, error) {
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return pgtype.Date{}, ErrInvalidDate
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil || month < 1 || month > 12 {
		return pgtype.Date{}, ErrInvalidDate
	}

	year, err := strconv.Atoi(parts[1])
	if err != nil || year < 1900 || year > 9999 {
		return pgtype.Date{}, ErrInvalidDate
	}

	t := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return pgtype.Date{Time: t, Valid: true}, nil
}

// parseMonthYearEnd parses date in MM-YYYY format to the last day of the month
func parseMonthYearEnd(s string) (pgtype.Date, error) {
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return pgtype.Date{}, ErrInvalidDate
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil || month < 1 || month > 12 {
		return pgtype.Date{}, ErrInvalidDate
	}

	year, err := strconv.Atoi(parts[1])
	if err != nil || year < 1900 || year > 9999 {
		return pgtype.Date{}, ErrInvalidDate
	}

	// Get last day of month by going to next month and subtracting a day
	t := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	return pgtype.Date{Time: t, Valid: true}, nil
}

// formatDate formats pgtype.Date to MM-YYYY
func formatDate(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return fmt.Sprintf("%02d-%d", d.Time.Month(), d.Time.Year())
}

// toResponse converts db.Subscription to SubscriptionResponse
func toResponse(s db.Subscription) SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:          s.ID.String(),
		UserID:      s.UserID.String(),
		ServiceName: s.ServiceName,
		Price:       s.Price,
		StartDate:   formatDate(s.StartDate),
	}

	if s.EndDate.Valid {
		endDate := formatDate(s.EndDate)
		resp.EndDate = &endDate
	}

	if s.CreatedAt.Valid {
		resp.CreatedAt = s.CreatedAt.Time.Format(time.RFC3339)
	}

	return resp
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (SubscriptionResponse, error) {
	s.log.Debug().Str("service_name", req.ServiceName).Msg("creating subscription")

	// Validate
	if req.ServiceName == "" {
		return SubscriptionResponse{}, ErrEmptyServiceName
	}
	if req.Price < 0 {
		return SubscriptionResponse{}, ErrInvalidPrice
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return SubscriptionResponse{}, ErrInvalidUserID
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return SubscriptionResponse{}, err
	}

	var endDate pgtype.Date
	if req.EndDate != nil && *req.EndDate != "" {
		endDate, err = parseMonthYear(*req.EndDate)
		if err != nil {
			return SubscriptionResponse{}, err
		}
	}

	params := db.CreateSubscriptionParams{
		UserID:      userID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	sub, err := s.repo.Create(ctx, params)
	if err != nil {
		return SubscriptionResponse{}, err
	}

	return toResponse(sub), nil
}

func (s *Service) GetByID(ctx context.Context, idStr string) (SubscriptionResponse, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return SubscriptionResponse{}, ErrInvalidID
	}

	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SubscriptionResponse{}, ErrNotFound
		}
		return SubscriptionResponse{}, err
	}

	return toResponse(sub), nil
}

func (s *Service) List(ctx context.Context, userIDStr string) ([]SubscriptionResponse, error) {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	subs, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]SubscriptionResponse, len(subs))
	for i, sub := range subs {
		result[i] = toResponse(sub)
	}

	return result, nil
}

func (s *Service) Update(ctx context.Context, idStr string, req UpdateRequest) (SubscriptionResponse, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return SubscriptionResponse{}, ErrInvalidID
	}

	// Validate
	if req.ServiceName == "" {
		return SubscriptionResponse{}, ErrEmptyServiceName
	}
	if req.Price < 0 {
		return SubscriptionResponse{}, ErrInvalidPrice
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return SubscriptionResponse{}, err
	}

	var endDate pgtype.Date
	if req.EndDate != nil && *req.EndDate != "" {
		endDate, err = parseMonthYear(*req.EndDate)
		if err != nil {
			return SubscriptionResponse{}, err
		}
	}

	params := db.UpdateSubscriptionParams{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	sub, err := s.repo.Update(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SubscriptionResponse{}, ErrNotFound
		}
		return SubscriptionResponse{}, err
	}

	return toResponse(sub), nil
}

func (s *Service) Delete(ctx context.Context, idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return ErrInvalidID
	}

	// Check if exists first
	_, err = s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) GetTotalCost(ctx context.Context, req TotalCostRequest) (TotalCostResponse, error) {
	s.log.Debug().
		Str("user_id", req.UserID).
		Str("period_start", req.PeriodStart).
		Str("period_end", req.PeriodEnd).
		Msg("calculating total cost")

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return TotalCostResponse{}, ErrInvalidUserID
	}

	periodStart, err := parseMonthYear(req.PeriodStart)
	if err != nil {
		return TotalCostResponse{}, fmt.Errorf("period_start: %w", err)
	}

	periodEnd, err := parseMonthYearEnd(req.PeriodEnd)
	if err != nil {
		return TotalCostResponse{}, fmt.Errorf("period_end: %w", err)
	}

	serviceName := ""
	if req.ServiceName != nil {
		serviceName = *req.ServiceName
	}

	params := db.GetTotalPeriodCostParams{
		UserID:         userID,
		ServiceNameReq: serviceName,
		PeriodStart:    periodStart,
		PeriodEnd:      periodEnd,
	}

	total, err := s.repo.GetTotalCost(ctx, params)
	if err != nil {
		return TotalCostResponse{}, err
	}

	return TotalCostResponse{
		TotalAmount: total,
		UserID:      req.UserID,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
	}, nil
}
