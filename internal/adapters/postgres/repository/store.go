package repository

import (
	"context"
	"errors"

	"github.com/acnologla/asuraTrades/internal/adapters/postgres"
	"github.com/acnologla/asuraTrades/internal/core/domain"
	"github.com/acnologla/asuraTrades/internal/core/port"
	"github.com/google/uuid"
)

type StoreRepository struct {
	db postgres.Database
}

func (r *StoreRepository) DeductMoney(ctx context.Context, userID domain.ID, amount int) error {
	cmdTag, err := r.db.Exec(ctx,
		"UPDATE store SET money = money - $2 WHERE userid = $1 AND money >= $2",
		userID, amount)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errors.New("not enough store money")
	}
	return nil
}

func (r *StoreRepository) AddMoney(ctx context.Context, userID domain.ID, amount int) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO store (id, userid, name, tags, money)
		VALUES ($1, $2, 'Lojinha', ARRAY[]::text[], $3)
		ON CONFLICT (userid) DO UPDATE SET money = store.money + EXCLUDED.money`,
		uuid.New(), userID, amount)
	return err
}

func NewStoreRepository(db postgres.Database) port.StoreRepository {
	return &StoreRepository{db: db}
}
