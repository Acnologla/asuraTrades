package service_test

import (
	"context"
	"testing"

	"github.com/acnologla/asuraTrades/internal/core/domain"
	tradedomain "github.com/acnologla/asuraTrades/internal/core/domain/trade"
	"github.com/acnologla/asuraTrades/internal/core/port"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// historyStub stands in for the history port, which has no generated mock.
type historyStub struct{}

func (historyStub) Insert(context.Context, *tradedomain.HistoryEntry) error { return nil }

type addedItem struct {
	owner    domain.ID
	extra    int
	quantity int
}

// finishTrade runs FinishTrade with the transaction handing the mocked
// repositories to the service. Money is always zero in these tests, so the
// store port is never reached.
func (s *TradeServiceTestSuite) finishTrade(tradeID uuid.UUID, trade *tradedomain.Trade) error {
	s.mockCache.EXPECT().Get(tradeID).Return(trade, nil)
	s.mockTxProvider.EXPECT().Transact(s.ctx, gomock.Any()).DoAndReturn(
		func(_ context.Context, fn func(port.UserTradeTxAdapters, func(domain.ID) error) error) error {
			return fn(port.UserTradeTxAdapters{
				ItemRepository:    s.mockItemRepo,
				RoosterRepository: s.mockRoosterRepo,
				HistoryRepository: historyStub{},
			}, func(domain.ID) error { return nil })
		})
	return s.tradeService.FinishTrade(s.ctx, tradeID)
}

func newConfirmedTrade(t *testing.T, tradeID uuid.UUID, author, other domain.ID) *tradedomain.Trade {
	trade := tradedomain.NewTrade(tradeID, author, other)
	assert.NoError(t, trade.UpdateUserStatus(author, true))
	assert.NoError(t, trade.UpdateUserStatus(other, true))
	return trade
}

func TestFinishTradeItemTransfer(t *testing.T) {
	authorID, otherID, rowID := generateSnowflakeLikeID(), generateSnowflakeLikeID(), uuid.New()

	armor := func(quantity, extra int) domain.Item {
		return domain.Item{ID: rowID, UserID: authorID, ItemID: 3, Type: domain.ArmorType, Quantity: quantity, Extra: extra}
	}

	testCases := []struct {
		name     string
		snapshot domain.Item // the row as it was when added to the trade
		current  domain.Item // the row as it is when the trade finishes
		selected int
		wantAdds []addedItem
		wantErr  string
	}{
		{
			name:     "part of a gemmed stack moves without the gem",
			snapshot: armor(2, 10),
			current:  armor(2, 10),
			selected: 1,
			wantAdds: []addedItem{{otherID, 0, 1}},
		},
		{
			name:     "whole gemmed stack moves with one gemmed unit",
			snapshot: armor(2, 10),
			current:  armor(2, 10),
			selected: 2,
			wantAdds: []addedItem{{otherID, 10, 1}, {otherID, 0, 1}},
		},
		{
			name:     "single gemmed armor keeps its gem",
			snapshot: armor(1, 10),
			current:  armor(1, 10),
			selected: 1,
			wantAdds: []addedItem{{otherID, 10, 1}},
		},
		{
			name:     "plain armor stack stays plain",
			snapshot: armor(3, 0),
			current:  armor(3, 0),
			selected: 2,
			wantAdds: []addedItem{{otherID, 0, 2}},
		},
		{
			name:     "gem applied after the armor was added still travels",
			snapshot: armor(1, 0),
			current:  armor(1, 10),
			selected: 1,
			wantAdds: []addedItem{{otherID, 10, 1}},
		},
		{
			name:     "AFK marker of a normal item is not carried over",
			snapshot: domain.Item{ID: rowID, UserID: authorID, ItemID: 1, Type: domain.NormalType, Quantity: 1, Extra: 3},
			current:  domain.Item{ID: rowID, UserID: authorID, ItemID: 1, Type: domain.NormalType, Quantity: 1, Extra: 3},
			selected: 1,
			wantAdds: []addedItem{{otherID, 0, 1}},
		},
		{
			name:     "World Cup card equipped after being added is refused",
			snapshot: domain.Item{ID: rowID, UserID: authorID, ItemID: 1, Type: domain.WorldCupCardType, Quantity: 2},
			current:  domain.Item{ID: rowID, UserID: authorID, ItemID: 1, Type: domain.WorldCupCardType, Quantity: 2, Equip: true},
			selected: 1,
			wantErr:  "item is not tradeable",
		},
		{
			name:     "not enough items left in the row",
			snapshot: armor(2, 0),
			current:  armor(1, 0),
			selected: 2,
			wantErr:  "not enough items",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			suite := SetupTradeServiceTest(t)
			defer suite.Teardown()

			tradeID := uuid.New()
			trade := newConfirmedTrade(t, tradeID, authorID, otherID)
			for i := 0; i < tc.selected; i++ {
				row := tc.snapshot // a fresh copy per add, like a repository read
				assert.NoError(t, trade.AddItem(authorID, tradedomain.NewTradeItemItem(&row)))
			}

			current := tc.current
			suite.mockItemRepo.EXPECT().Get(suite.ctx, rowID).Return(&current, nil)

			var added []addedItem
			if tc.wantErr == "" {
				suite.mockItemRepo.EXPECT().Remove(suite.ctx, rowID, tc.selected).Return(nil)
				suite.mockItemRepo.EXPECT().Add(suite.ctx, gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, item *domain.Item, quantity int) error {
						added = append(added, addedItem{item.UserID, item.Extra, quantity})
						return nil
					}).Times(len(tc.wantAdds))
				suite.mockCache.EXPECT().Delete(tradeID).Return(nil)
			}

			err := suite.finishTrade(tradeID, trade)

			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.ElementsMatch(t, tc.wantAdds, added)
		})
	}
}

func TestFinishTradeRoosterTransfer(t *testing.T) {
	authorID, otherID, roosterID := generateSnowflakeLikeID(), generateSnowflakeLikeID(), uuid.New()
	snapshot := domain.Rooster{ID: roosterID, UserID: authorID, Type: 4, Special: true}

	t.Run("equipped after being added is refused", func(t *testing.T) {
		suite := SetupTradeServiceTest(t)
		defer suite.Teardown()

		tradeID := uuid.New()
		trade := newConfirmedTrade(t, tradeID, authorID, otherID)
		offered := snapshot
		assert.NoError(t, trade.AddItem(authorID, tradedomain.NewTradeItemRooster(&offered)))

		current := snapshot
		current.Equip = true
		suite.mockRoosterRepo.EXPECT().Get(suite.ctx, roosterID).Return(&current, nil)

		err := suite.finishTrade(tradeID, trade)

		assert.EqualError(t, err, "item is not tradeable")
	})

	t.Run("unequipped rooster moves with its special flag", func(t *testing.T) {
		suite := SetupTradeServiceTest(t)
		defer suite.Teardown()

		tradeID := uuid.New()
		trade := newConfirmedTrade(t, tradeID, authorID, otherID)
		offered := snapshot
		assert.NoError(t, trade.AddItem(authorID, tradedomain.NewTradeItemRooster(&offered)))

		current := snapshot
		var created *domain.Rooster
		suite.mockRoosterRepo.EXPECT().Get(suite.ctx, roosterID).Return(&current, nil)
		suite.mockRoosterRepo.EXPECT().Delete(suite.ctx, roosterID).Return(nil)
		suite.mockRoosterRepo.EXPECT().Create(suite.ctx, gomock.Any()).DoAndReturn(
			func(_ context.Context, rooster *domain.Rooster) error {
				created = rooster
				return nil
			})
		suite.mockRoosterRepo.EXPECT().GetUserRoosterQuantityAndUserLimit(suite.ctx, otherID).Return(1, 0, nil)
		suite.mockCache.EXPECT().Delete(tradeID).Return(nil)

		err := suite.finishTrade(tradeID, trade)

		assert.NoError(t, err)
		if assert.NotNil(t, created) {
			assert.Equal(t, otherID, created.UserID)
			assert.True(t, created.Special)
		}
	})
}
