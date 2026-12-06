package response

import (
	"github.com/acnologla/asuraTrades/internal/core/domain"
)

type UserItemResponse struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Quantity int    `json:"quantity"`
	ItemID   int    `json:"item_id"`
	Type     int    `json:"type"`
	Extra    int    `json:"extra"`
}

type UserRoosterResponse struct {
	ID      string `json:"id"`
	UserID  string `json:"user_id"`
	Origin  string `json:"origin"`
	Type    int    `json:"type"`
	Special bool   `json:"special"`
}

type UserPetResponse struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Type   int    `json:"type"`
	Level  int    `json:"level"`
}

type UserTokenResponse struct {
	ID       string                 `json:"id"`
	OtherID  string                 `json:"other_id"`
	Xp       int                    `json:"xp"`
	Roosters []*UserRoosterResponse `json:"roosters"`
	Items    []*UserItemResponse    `json:"items"`
	Pets     []*UserPetResponse     `json:"pets"`
}

func NewUserTokenResponse(userTrade *domain.UserTrade, userProfile *domain.UserProfile) *UserTokenResponse {
	roosters := make([]*UserRoosterResponse, len(userProfile.Roosters))
	uID := userProfile.ID.String()
	for i, rooster := range userProfile.Roosters {
		roosters[i] = &UserRoosterResponse{
			ID:      rooster.ID.String(),
			UserID:  uID,
			Origin:  rooster.Origin,
			Type:    rooster.Type,
			Special: rooster.Special,
		}
	}
	items := make([]*UserItemResponse, len(userProfile.Items))
	for i, item := range userProfile.Items {
		items[i] = &UserItemResponse{
			ID:       item.ID.String(),
			UserID:   uID,
			Quantity: item.Quantity,
			ItemID:   item.ItemID,
			Type:     int(item.Type),
			Extra:    item.Extra,
		}
	}
	pets := make([]*UserPetResponse, len(userProfile.Pets))
	for i, pet := range userProfile.Pets {
		pets[i] = &UserPetResponse{
			ID:     pet.ID.String(),
			UserID: uID,
			Type:   int(pet.Type),
			Level:  pet.Level,
		}
	}
	return &UserTokenResponse{
		ID:       userProfile.ID.String(),
		OtherID:  userTrade.OtherID.String(),
		Xp:       userProfile.Xp,
		Roosters: roosters,
		Items:    items,
		Pets:     pets,
	}
}
