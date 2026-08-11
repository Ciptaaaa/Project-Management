// Create and Update are not covered here: both call config.DB.Begin() directly,
// so they need a live database rather than a fake repository.
package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/models/types"
	"github.com/google/uuid"
)

func newCard(id uuid.UUID, title string, createdAt time.Time) models.Card {
	return models.Card{PublicID: id, Title: title, CreatedAt: createdAt}
}

func cardTitles(cards []models.Card) []string {
	out := make([]string, 0, len(cards))
	for _, c := range cards {
		out = append(out, c.Title)
	}
	return out
}

func sameOrder(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func cardServiceWith(card *cardFake, list *listFake, user *userFake, label *labelFake) CardService {
	return NewCardService(card, list, user, label)
}

func TestSortCardByPosition(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name  string
		cards []models.Card
		order []uuid.UUID
		want  []string
	}{
		{
			name:  "order decides the result",
			cards: []models.Card{newCard(a, "A", base), newCard(b, "B", base), newCard(c, "C", base)},
			order: []uuid.UUID{c, a, b},
			want:  []string{"C", "A", "B"},
		},
		{
			name:  "empty order falls back to creation time",
			cards: []models.Card{newCard(a, "newer", base.Add(time.Hour)), newCard(b, "older", base)},
			order: nil,
			want:  []string{"older", "newer"},
		},
		{
			name: "cards missing from the order go last",
			cards: []models.Card{
				newCard(a, "unlisted", base),
				newCard(b, "B", base),
				newCard(c, "C", base),
			},
			order: []uuid.UUID{b, c},
			want:  []string{"B", "C", "unlisted"},
		},
		{
			name: "several unlisted cards keep creation order among themselves",
			cards: []models.Card{
				newCard(uuid.New(), "second", base.Add(2*time.Hour)),
				newCard(uuid.New(), "first", base.Add(time.Hour)),
				newCard(a, "listed", base),
			},
			order: []uuid.UUID{a},
			want:  []string{"listed", "first", "second"},
		},
		{
			name:  "order ids without a matching card produce no blanks",
			cards: []models.Card{newCard(a, "A", base)},
			order: []uuid.UUID{uuid.New(), a, uuid.New()},
			want:  []string{"A"},
		},
		{
			name:  "no cards stays empty",
			cards: []models.Card{},
			order: []uuid.UUID{a, b},
			want:  []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := cardTitles(sortCardByPosition(tc.cards, tc.order))
			if !sameOrder(got, tc.want) {
				t.Errorf("order = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSortCardByPosition_NeverDropsCards(t *testing.T) {
	// utils.SortListByPosition drops entries missing from the order; the card
	// version must not, or cards vanish from a list after a reorder.
	base := time.Now()
	cards := []models.Card{
		newCard(uuid.New(), "A", base),
		newCard(uuid.New(), "B", base),
		newCard(uuid.New(), "C", base),
	}

	orders := [][]uuid.UUID{
		nil,
		{},
		{uuid.New()},
		{cards[1].PublicID},
		{uuid.New(), uuid.New(), uuid.New()},
	}

	for _, order := range orders {
		got := sortCardByPosition(cards, order)
		if len(got) != len(cards) {
			t.Errorf("order %v left %d cards, want %d", order, len(got), len(cards))
		}
	}
}

func TestSortCardByPosition_SortsCallerSliceInPlace(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	base := time.Now()
	original := []models.Card{newCard(a, "A", base), newCard(b, "B", base)}

	sortCardByPosition(original, []uuid.UUID{b, a})

	if got := cardTitles(original); !sameOrder(got, []string{"B", "A"}) {
		t.Errorf("caller slice = %v, want [B A] because sorting happens in place", got)
	}
}

func TestCardService_GetByListID_Success(t *testing.T) {
	listPublicID := uuid.New()
	a, b := uuid.New(), uuid.New()
	base := time.Now()

	svc := cardServiceWith(
		&cardFake{
			FindCardPositionByListIDFn: func(id int64) (*models.CardPosition, error) {
				if id != 12 {
					t.Errorf("position looked up with id %d, want list internal id 12", id)
				}
				return &models.CardPosition{CardOrder: types.UUIDArray{b, a}}, nil
			},
			FindByListIDFn: func(publicID string) ([]models.Card, error) {
				if publicID != listPublicID.String() {
					t.Errorf("cards looked up with %q, want list public id %q", publicID, listPublicID)
				}
				return []models.Card{newCard(a, "A", base), newCard(b, "B", base)}, nil
			},
		},
		&listFake{FindByPublicIDFn: func(string) (*models.List, error) {
			return &models.List{InternalID: 12, PublicID: listPublicID}, nil
		}},
		&userFake{}, &labelFake{},
	)

	cards, err := svc.GetByListID(listPublicID.String())
	if err != nil {
		t.Fatalf("GetByListID() error: %v", err)
	}
	if got := cardTitles(cards); !sameOrder(got, []string{"B", "A"}) {
		t.Errorf("order = %v, want [B A] following CardOrder", got)
	}
}

func TestCardService_GetByListID_WithoutPositionKeepsRepoOrder(t *testing.T) {
	base := time.Now()
	fromRepo := []models.Card{
		newCard(uuid.New(), "second", base.Add(time.Hour)),
		newCard(uuid.New(), "first", base),
	}

	tests := []struct {
		name     string
		position *models.CardPosition
	}{
		{"nil position", nil},
		{"empty CardOrder", &models.CardPosition{CardOrder: types.UUIDArray{}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := cardServiceWith(
				&cardFake{
					FindCardPositionByListIDFn: func(int64) (*models.CardPosition, error) {
						return tc.position, nil
					},
					FindByListIDFn: func(string) ([]models.Card, error) { return fromRepo, nil },
				},
				&listFake{FindByPublicIDFn: func(string) (*models.List, error) {
					return &models.List{InternalID: 1}, nil
				}},
				&userFake{}, &labelFake{},
			)

			cards, err := svc.GetByListID("list")
			if err != nil {
				t.Fatalf("GetByListID() error: %v", err)
			}
			if got := cardTitles(cards); !sameOrder(got, []string{"second", "first"}) {
				t.Errorf("order = %v, want the repository order untouched", got)
			}
		})
	}
}

func TestCardService_GetByListID_Failures(t *testing.T) {
	tests := []struct {
		name       string
		card       *cardFake
		list       *listFake
		wantPrefix string
	}{
		{
			name:       "list not found",
			card:       &cardFake{},
			list:       &listFake{FindByPublicIDFn: func(string) (*models.List, error) { return nil, errRepo }},
			wantPrefix: "List not found",
		},
		{
			name: "card position lookup fails",
			card: &cardFake{FindCardPositionByListIDFn: func(int64) (*models.CardPosition, error) {
				return nil, errRepo
			}},
			list: &listFake{FindByPublicIDFn: func(string) (*models.List, error) {
				return &models.List{InternalID: 1}, nil
			}},
			wantPrefix: "failed to get card position",
		},
		{
			name: "card lookup fails",
			card: &cardFake{
				FindCardPositionByListIDFn: func(int64) (*models.CardPosition, error) { return nil, nil },
				FindByListIDFn:             func(string) ([]models.Card, error) { return nil, errRepo },
			},
			list: &listFake{FindByPublicIDFn: func(string) (*models.List, error) {
				return &models.List{InternalID: 1}, nil
			}},
			wantPrefix: "failed to get card",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := cardServiceWith(tc.card, tc.list, &userFake{}, &labelFake{})

			cards, err := svc.GetByListID("list")
			if err == nil {
				t.Fatal("GetByListID() succeeded, want an error")
			}
			if !strings.HasPrefix(err.Error(), tc.wantPrefix) {
				t.Errorf("error = %q, want the %q prefix", err.Error(), tc.wantPrefix)
			}
			if cards != nil {
				t.Error("GetByListID() failed but still returned cards")
			}
		})
	}
}

func TestCardService_LabelAndAssignee_ForwardInternalIDs(t *testing.T) {
	// Both arguments are uint, so swapping them still compiles. These subtests
	// are the only thing standing between that and a silent mislink.
	t.Run("AddLabel", func(t *testing.T) {
		var cardID, labelID uint
		svc := cardServiceWith(
			&cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) {
					return &models.Card{InternalID: 41}, nil
				},
				AddLabelFn: func(c, l uint) error { cardID, labelID = c, l; return nil },
			},
			&listFake{}, &userFake{},
			&labelFake{FindByPublicIDFn: func(string) (*models.Label, error) {
				return &models.Label{InternalID: 7}, nil
			}},
		)

		if err := svc.AddLabel("card", "label"); err != nil {
			t.Fatalf("AddLabel() error: %v", err)
		}
		if cardID != 41 || labelID != 7 {
			t.Errorf("args = (card %d, label %d), want (41, 7)", cardID, labelID)
		}
	})

	t.Run("RemoveLabel", func(t *testing.T) {
		var cardID, labelID uint
		svc := cardServiceWith(
			&cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) {
					return &models.Card{InternalID: 41}, nil
				},
				RemoveLabelFn: func(c, l uint) error { cardID, labelID = c, l; return nil },
			},
			&listFake{}, &userFake{},
			&labelFake{FindByPublicIDFn: func(string) (*models.Label, error) {
				return &models.Label{InternalID: 7}, nil
			}},
		)

		if err := svc.RemoveLabel("card", "label"); err != nil {
			t.Fatalf("RemoveLabel() error: %v", err)
		}
		if cardID != 41 || labelID != 7 {
			t.Errorf("args = (card %d, label %d), want (41, 7)", cardID, labelID)
		}
	})

	t.Run("AssignUser", func(t *testing.T) {
		var cardID, userID uint
		svc := cardServiceWith(
			&cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) {
					return &models.Card{InternalID: 41}, nil
				},
				AssignUserFn: func(c, u uint) error { cardID, userID = c, u; return nil },
			},
			&listFake{},
			&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
				return &models.User{InternalID: 6}, nil
			}},
			&labelFake{},
		)

		if err := svc.AssignUser("card", "user"); err != nil {
			t.Fatalf("AssignUser() error: %v", err)
		}
		if cardID != 41 || userID != 6 {
			t.Errorf("args = (card %d, user %d), want (41, 6)", cardID, userID)
		}
	})

	t.Run("UnassignUser", func(t *testing.T) {
		var cardID, userID uint
		svc := cardServiceWith(
			&cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) {
					return &models.Card{InternalID: 41}, nil
				},
				UnassignUserFn: func(c, u uint) error { cardID, userID = c, u; return nil },
			},
			&listFake{},
			&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
				return &models.User{InternalID: 6}, nil
			}},
			&labelFake{},
		)

		if err := svc.UnassignUser("card", "user"); err != nil {
			t.Fatalf("UnassignUser() error: %v", err)
		}
		if cardID != 41 || userID != 6 {
			t.Errorf("args = (card %d, user %d), want (41, 6)", cardID, userID)
		}
	})
}

func TestCardService_LabelAndAssignee_MissingEntity(t *testing.T) {
	// AddLabel uses capitalized messages while its siblings use lowercase.
	// Pinned as written: if the frontend matches on these strings, changing one
	// without the other breaks it.
	missingCard := &cardFake{
		FindByPublicIDFn: func(string) (*models.Card, error) { return nil, errRepo },
	}
	presentCard := &cardFake{
		FindByPublicIDFn: func(string) (*models.Card, error) {
			return &models.Card{InternalID: 41}, nil
		},
	}
	missingLabel := &labelFake{
		FindByPublicIDFn: func(string) (*models.Label, error) { return nil, errRepo },
	}
	missingUser := &userFake{
		FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo },
	}

	tests := []struct {
		name    string
		run     func(CardService) error
		card    *cardFake
		user    *userFake
		label   *labelFake
		wantErr string
	}{
		{
			name: "AddLabel with a missing card",
			run:  func(s CardService) error { return s.AddLabel("card", "label") },
			card: missingCard, user: &userFake{}, label: &labelFake{},
			wantErr: "Card Not found!",
		},
		{
			name: "AddLabel with a missing label",
			run:  func(s CardService) error { return s.AddLabel("card", "label") },
			card: presentCard, user: &userFake{}, label: missingLabel,
			wantErr: "Label Not found!",
		},
		{
			name: "RemoveLabel with a missing card",
			run:  func(s CardService) error { return s.RemoveLabel("card", "label") },
			card: missingCard, user: &userFake{}, label: &labelFake{},
			wantErr: "card not found",
		},
		{
			name: "RemoveLabel with a missing label",
			run:  func(s CardService) error { return s.RemoveLabel("card", "label") },
			card: presentCard, user: &userFake{}, label: missingLabel,
			wantErr: "label not found",
		},
		{
			name: "AssignUser with a missing card",
			run:  func(s CardService) error { return s.AssignUser("card", "user") },
			card: missingCard, user: &userFake{}, label: &labelFake{},
			wantErr: "card not found",
		},
		{
			name: "AssignUser with a missing user",
			run:  func(s CardService) error { return s.AssignUser("card", "user") },
			card: presentCard, user: missingUser, label: &labelFake{},
			wantErr: "user not found",
		},
		{
			name: "UnassignUser with a missing card",
			run:  func(s CardService) error { return s.UnassignUser("card", "user") },
			card: missingCard, user: &userFake{}, label: &labelFake{},
			wantErr: "card not found",
		},
		{
			name: "UnassignUser with a missing user",
			run:  func(s CardService) error { return s.UnassignUser("card", "user") },
			card: presentCard, user: missingUser, label: &labelFake{},
			wantErr: "user not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run(cardServiceWith(tc.card, &listFake{}, tc.user, tc.label))
			if err == nil {
				t.Fatal("succeeded, want an error")
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestCardService_UpdatePositions(t *testing.T) {
	t.Run("verifies the list before touching card_positions", func(t *testing.T) {
		var listVerified bool
		var listIDUsed string
		var orderUsed []string

		svc := cardServiceWith(
			&cardFake{UpdatePositionFn: func(listID string, position []string) error {
				if !listVerified {
					t.Error("UpdatePosition ran before the list was verified")
				}
				listIDUsed = listID
				orderUsed = position
				return nil
			}},
			&listFake{FindByPublicIDFn: func(string) (*models.List, error) {
				listVerified = true
				return &models.List{InternalID: 1}, nil
			}},
			&userFake{}, &labelFake{},
		)

		if err := svc.UpdatePositions("list-9", []string{"card-2", "card-1"}); err != nil {
			t.Fatalf("UpdatePositions() error: %v", err)
		}
		if listIDUsed != "list-9" {
			t.Errorf("listID = %q, want list-9 (the public id, not the internal one)", listIDUsed)
		}
		if len(orderUsed) != 2 || orderUsed[0] != "card-2" {
			t.Errorf("order = %v, want it forwarded unchanged", orderUsed)
		}
	})

	t.Run("list not found", func(t *testing.T) {
		svc := cardServiceWith(
			&cardFake{},
			&listFake{FindByPublicIDFn: func(string) (*models.List, error) { return nil, errRepo }},
			&userFake{}, &labelFake{},
		)

		err := svc.UpdatePositions("list", []string{"card"})
		if err == nil || err.Error() != "list not found" {
			t.Errorf("error = %v, want \"list not found\"", err)
		}
	})

	t.Run("empty order is still forwarded", func(t *testing.T) {
		// Known gap, matching the list service: an empty order overwrites the
		// stored one instead of being rejected.
		var forwardedEmpty bool
		svc := cardServiceWith(
			&cardFake{UpdatePositionFn: func(_ string, position []string) error {
				forwardedEmpty = len(position) == 0
				return nil
			}},
			&listFake{FindByPublicIDFn: func(string) (*models.List, error) {
				return &models.List{InternalID: 1}, nil
			}},
			&userFake{}, &labelFake{},
		)

		if err := svc.UpdatePositions("list", []string{}); err != nil {
			t.Fatalf("UpdatePositions() error: %v", err)
		}
		if !forwardedEmpty {
			t.Error("empty orders are now rejected, the guard was added — update this test")
		}
	})

	t.Run("repository error is wrapped, not swallowed", func(t *testing.T) {
		svc := cardServiceWith(
			&cardFake{UpdatePositionFn: func(string, []string) error { return errRepo }},
			&listFake{FindByPublicIDFn: func(string) (*models.List, error) {
				return &models.List{InternalID: 1}, nil
			}},
			&userFake{}, &labelFake{},
		)

		err := svc.UpdatePositions("list", []string{"card"})
		if err == nil {
			t.Fatal("UpdatePositions() succeeded, want an error")
		}
		if !strings.Contains(err.Error(), "failed to update card position") {
			t.Errorf("error = %q, want it to mention failed to update card position", err.Error())
		}
		if !errors.Is(err, errRepo) {
			t.Error("the original error cannot be unwrapped, use %w when wrapping")
		}
	})
}

func TestCardService_DelegatesToRepository(t *testing.T) {
	svc := cardServiceWith(
		&cardFake{
			FindByIDFn:       func(id uint) (*models.Card, error) { return &models.Card{InternalID: int64(id)}, nil },
			FindByPublicIDFn: func(string) (*models.Card, error) { return nil, errRepo },
			DeleteFn:         func(uint) error { return errRepo },
		},
		&listFake{}, &userFake{}, &labelFake{},
	)

	card, err := svc.GetByID(15)
	if err != nil {
		t.Fatalf("GetByID() error: %v", err)
	}
	if card.InternalID != 15 {
		t.Errorf("InternalID = %d, want 15", card.InternalID)
	}
	if _, err := svc.GetByPublicID("card"); !errors.Is(err, errRepo) {
		t.Errorf("GetByPublicID error = %v, want errRepo", err)
	}
	if err := svc.Delete(1); !errors.Is(err, errRepo) {
		t.Errorf("Delete error = %v, want errRepo", err)
	}
}
