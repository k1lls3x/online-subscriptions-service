package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	db "online-subscriptions-service/internal/gen/subscription"
)

type Repository struct {
	q   *db.Queries
	log zerolog.Logger
}

func New(pool *pgxpool.Pool, log zerolog.Logger) *Repository {
	return &Repository{
		q:   db.New(pool),
		log: log.With().Str("layer", "repository").Logger(),
	}
}

func (r *Repository) Create(ctx context.Context, params db.CreateSubscriptionParams) (db.Subscription, error) {
	r.log.Debug().
		Str("user_id", params.UserID.String()).
		Str("service_name", params.ServiceName).
		Int32("price", params.Price).
		Msg("creating subscription")

	sub, err := r.q.CreateSubscription(ctx, params)
	if err != nil {
		r.log.Error().Err(err).Msg("failed to create subscription")
		return db.Subscription{}, err
	}

	r.log.Info().Str("id", sub.ID.String()).Msg("subscription created")
	return sub, nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (db.Subscription, error) {
	r.log.Debug().Str("id", id.String()).Msg("getting subscription by id")

	sub, err := r.q.GetSubscription(ctx, id)
	if err != nil {
		r.log.Error().Err(err).Str("id", id.String()).Msg("failed to get subscription")
		return db.Subscription{}, err
	}

	return sub, nil
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID) ([]db.Subscription, error) {
	r.log.Debug().Str("user_id", userID.String()).Msg("listing subscriptions")

	subs, err := r.q.ListSubscriptions(ctx, userID)
	if err != nil {
		r.log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to list subscriptions")
		return nil, err
	}

	r.log.Debug().Int("count", len(subs)).Msg("subscriptions listed")
	return subs, nil
}

func (r *Repository) Update(ctx context.Context, params db.UpdateSubscriptionParams) (db.Subscription, error) {
	r.log.Debug().Str("id", params.ID.String()).Msg("updating subscription")

	sub, err := r.q.UpdateSubscription(ctx, params)
	if err != nil {
		r.log.Error().Err(err).Str("id", params.ID.String()).Msg("failed to update subscription")
		return db.Subscription{}, err
	}

	r.log.Info().Str("id", sub.ID.String()).Msg("subscription updated")
	return sub, nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	r.log.Debug().Str("id", id.String()).Msg("deleting subscription")

	err := r.q.DeleteSubscription(ctx, id)
	if err != nil {
		r.log.Error().Err(err).Str("id", id.String()).Msg("failed to delete subscription")
		return err
	}

	r.log.Info().Str("id", id.String()).Msg("subscription deleted")
	return nil
}

func (r *Repository) GetTotalCost(ctx context.Context, params db.GetTotalPeriodCostParams) (int64, error) {
	r.log.Debug().
		Str("user_id", params.UserID.String()).
		Str("service_name", params.ServiceNameReq).
		Msg("calculating total cost")

	total, err := r.q.GetTotalPeriodCost(ctx, params)
	if err != nil {
		r.log.Error().Err(err).Msg("failed to calculate total cost")
		return 0, err
	}

	r.log.Debug().Int64("total", total).Msg("total cost calculated")
	return total, nil
}
