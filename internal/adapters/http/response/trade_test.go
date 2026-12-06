package response_test

import (
	"encoding/json"
	"testing"

	"github.com/acnologla/asuraTrades/internal/adapters/http/response"
	"github.com/acnologla/asuraTrades/internal/core/domain"
	tradedomain "github.com/acnologla/asuraTrades/internal/core/domain/trade"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func jsonFields(t *testing.T, v any) map[string]any {
	raw, err := json.Marshal(v)
	assert.NoError(t, err)
	fields := map[string]any{}
	assert.NoError(t, json.Unmarshal(raw, &fields))
	return fields
}

func TestNewTradeResponseCarriesItemDetails(t *testing.T) {
	author, other := domain.ID(1), domain.ID(2)
	trade := tradedomain.NewTrade(uuid.New(), author, other)

	rooster := &domain.Rooster{ID: uuid.New(), UserID: author, Type: 4, Special: true}
	pet := &domain.Pet{ID: uuid.New(), UserID: author, Type: 2, Level: 7}
	armor := &domain.Item{ID: uuid.New(), UserID: author, ItemID: 3, Type: domain.ArmorType, Quantity: 1, Extra: 10}
	assert.NoError(t, trade.AddItem(author, tradedomain.NewTradeItemRooster(rooster)))
	assert.NoError(t, trade.AddItem(author, tradedomain.NewTradeItemPet(pet)))
	assert.NoError(t, trade.AddItem(author, tradedomain.NewTradeItemItem(armor)))

	items := response.NewTradeResponse(trade).Users[author.String()].Items

	if assert.Len(t, items, 3) {
		assert.Equal(t, true, jsonFields(t, items[0].Data)["special"])
		assert.EqualValues(t, 7, jsonFields(t, items[1].Data)["level"])
		assert.EqualValues(t, 10, jsonFields(t, items[2].Data)["extra"])
	}
}

func TestNewUserTokenResponseCarriesItemExtra(t *testing.T) {
	author, other := domain.ID(1), domain.ID(2)
	armor := &domain.Item{ID: uuid.New(), UserID: author, ItemID: 3, Type: domain.ArmorType, Quantity: 1, Extra: 10}
	profile := domain.NewUserProfile(&domain.User{ID: author}, nil, []*domain.Item{armor}, nil)

	resp := response.NewUserTokenResponse(&domain.UserTrade{AuthorID: author, OtherID: other}, profile)

	if assert.Len(t, resp.Items, 1) {
		assert.EqualValues(t, 10, jsonFields(t, resp.Items[0])["extra"])
	}
}
