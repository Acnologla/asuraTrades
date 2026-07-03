package port

import (
	"context"

	tradedomain "github.com/acnologla/asuraTrades/internal/core/domain/trade"
)

//go:generate mockgen -source=$GOFILE -destination=mock/$GOFILE -package=mock

type TradeHistoryRepository interface {
	Insert(ctx context.Context, entry *tradedomain.HistoryEntry) error
}
