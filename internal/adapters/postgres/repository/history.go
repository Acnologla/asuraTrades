package repository

import (
	"context"
	"encoding/json"

	"github.com/acnologla/asuraTrades/internal/adapters/postgres"
	tradedomain "github.com/acnologla/asuraTrades/internal/core/domain/trade"
	"github.com/acnologla/asuraTrades/internal/core/port"
	"github.com/google/uuid"
)

type TradeHistoryRepository struct {
	db postgres.Database
}

// tradeHistoryItem mirrors the JSON contract read by the asura bot's
// TradeHistoryItem entity (src/entities/trade.go) - keep both in sync.
type tradeHistoryItem struct {
	Kind        string `json:"kind"`
	ItemType    int    `json:"item_type,omitempty"`
	ItemID      int    `json:"item_id,omitempty"`
	Quantity    int    `json:"quantity,omitempty"`
	Extra       int    `json:"extra,omitempty"`
	RoosterType int    `json:"rooster_type,omitempty"`
	Special     bool   `json:"special,omitempty"`
	PetType     int    `json:"pet_type,omitempty"`
	PetLevel    int    `json:"pet_level,omitempty"`
}

func encodeTradeItems(items []*tradedomain.TradeItem) ([]byte, error) {
	encoded := make([]tradeHistoryItem, 0, len(items))
	for _, item := range items {
		switch item.Type {
		case tradedomain.ItemTradeType:
			i := item.Item()
			encoded = append(encoded, tradeHistoryItem{
				Kind:     "item",
				ItemType: int(i.Type),
				ItemID:   i.ItemID,
				Quantity: i.Quantity,
				Extra:    i.Extra,
			})
		case tradedomain.RoosterTradeType:
			r := item.Rooster()
			encoded = append(encoded, tradeHistoryItem{
				Kind:        "rooster",
				RoosterType: r.Type,
				Special:     r.Special,
			})
		case tradedomain.PetTradeType:
			p := item.Pet()
			encoded = append(encoded, tradeHistoryItem{
				Kind:     "pet",
				PetType:  p.Type,
				PetLevel: p.Level,
			})
		}
	}
	return json.Marshal(encoded)
}

func (r *TradeHistoryRepository) Insert(ctx context.Context, entry *tradedomain.HistoryEntry) error {
	firstItems, err := encodeTradeItems(entry.FirstUserItems)
	if err != nil {
		return err
	}
	secondItems, err := encodeTradeItems(entry.SecondUserItems)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx,
		`INSERT INTO trade_history (id, first_user_id, second_user_id, first_user_items, second_user_items, first_user_money, second_user_money)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New(), entry.FirstUserID, entry.SecondUserID, firstItems, secondItems, entry.FirstUserMoney, entry.SecondUserMoney)
	return err
}

func NewTradeHistoryRepository(db postgres.Database) port.TradeHistoryRepository {
	return &TradeHistoryRepository{db: db}
}
