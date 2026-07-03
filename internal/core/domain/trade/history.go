package trade

import "github.com/acnologla/asuraTrades/internal/core/domain"

type HistoryEntry struct {
	FirstUserID     domain.ID
	SecondUserID    domain.ID
	FirstUserItems  []*TradeItem
	SecondUserItems []*TradeItem
	FirstUserMoney  int
	SecondUserMoney int
}
