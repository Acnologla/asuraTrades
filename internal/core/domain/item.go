package domain

import (
	"github.com/google/uuid"
)

type ItemType int

const (
	_ ItemType = iota
	LootboxType
	NormalType
	CosmeticType
	KeyType
	ShardType
	AchievementType
	SurvivalKeyType
	ConsumablesType
	RuneType
	WorldCupCardType
	ArmorType
)

var tradeableItemTypes = map[ItemType]struct{}{
	NormalType:       {},
	CosmeticType:     {},
	ShardType:        {},
	WorldCupCardType: {},
	ArmorType:        {},
} //use struct instead of bool to save memory

type Item struct {
	ID       uuid.UUID
	UserID   ID
	Quantity int
	ItemID   int
	Type     ItemType
	Extra    int
	Equip    bool
}

func (i *Item) GetID() uuid.UUID {
	return i.ID
}

func (i *Item) IsTradeable() bool {
	_, ok := tradeableItemTypes[i.Type]
	if !ok {
		return false
	}
	// Unlike asura's cardtrade flow (which removes exactly one unit per trade,
	// leaving any spare copies behind), a trade here always moves the item
	// row's entire Quantity at once - there's no partial-stack transfer. So an
	// equipped World Cup card can never be traded regardless of Quantity: doing
	// so would always wipe out the user's claimed album entry along with it.
	if i.Type == WorldCupCardType && i.Equip {
		return false
	}
	return true
}

func NewItem(userID ID, itemID int, t ItemType) *Item {
	return &Item{
		UserID: userID,
		ItemID: itemID,
		Type:   t,
	}
}
