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

// UnitsKeepingExtra returns how many of the moved units of this row keep its
// Extra when traded. Extra means different things per item type (an armor's
// gem bonus, a Normal item's AFK marker, ...), and only the armor gem is part
// of the item itself, so no other type carries it over. The gem is stored on
// the whole row although only one unit holds it, so it only travels when the
// entire row moves; every other unit moved is a plain copy.
func (i *Item) UnitsKeepingExtra(moved int) int {
	if i.Type != ArmorType || i.Extra == 0 || moved < i.Quantity {
		return 0
	}
	return 1
}

func NewItem(userID ID, itemID int, t ItemType) *Item {
	return &Item{
		UserID: userID,
		ItemID: itemID,
		Type:   t,
	}
}
