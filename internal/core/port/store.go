package port

import (
	"context"

	"github.com/acnologla/asuraTrades/internal/core/domain"
)

//go:generate mockgen -source=$GOFILE -destination=mock/$GOFILE -package=mock

type StoreRepository interface {
	DeductMoney(ctx context.Context, userID domain.ID, amount int) error
	AddMoney(ctx context.Context, userID domain.ID, amount int) error
}
