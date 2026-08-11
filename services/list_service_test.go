package services

import (
	"strings"
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/models/types"
	"github.com/google/uuid"
)

func listServiceWith(list *listFake, board *boardFake, listPos *listPosFake) ListService {
	return NewListService(list, board, listPos)
}

func listTitles(lists []models.List) []string {
	out := make([]string, 0, len(lists))
	for _, l := range lists {
		out = append(out, l.Title)
	}
	return out
}

func TestListService_GetByBoardID_Success(t *testing.T) {
	boardPublicID := uuid.New()
	a, b := uuid.New(), uuid.New()

	svc := listServiceWith(
		&listFake{FindByBoardIDFn: func(boardID string) ([]models.List, error) {
			if boardID != boardPublicID.String() {
				t.Errorf("lists looked up with %q, want %q", boardID, boardPublicID)
			}
			return []models.List{
				{PublicID: a, Title: "A"},
				{PublicID: b, Title: "B"},
			}, nil
		}},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 1, PublicID: boardPublicID}, nil
		}},
		&listPosFake{GetListOrderFn: func(boardID string) ([]uuid.UUID, error) {
			if boardID != boardPublicID.String() {
				t.Errorf("order looked up with %q, want %q", boardID, boardPublicID)
			}
			return []uuid.UUID{b, a}, nil
		}},
	)

	got, err := svc.GetByBoardID(boardPublicID.String())
	if err != nil {
		t.Fatalf("GetByBoardID() error: %v", err)
	}
	if got == nil {
		t.Fatal("GetByBoardID() returned nil without an error")
	}

	if len(got.Lists) != 2 || got.Lists[0].Title != "B" || got.Lists[1].Title != "A" {
		t.Errorf("list order = %v, want [B A] following Positions", listTitles(got.Lists))
	}
	if len(got.Positions) != 2 || got.Positions[0] != b {
		t.Errorf("Positions = %v, want [%v %v]", got.Positions, b, a)
	}
}

func TestListService_GetByBoardID_EmptyBoardTreatedAsError(t *testing.T) {
	// Known gap: a valid board with no lists yet returns an error, so a freshly
	// created board looks broken to the frontend. The check also runs after the
	// list query, so that query result is discarded.
	var listsStillQueried bool

	svc := listServiceWith(
		&listFake{FindByBoardIDFn: func(string) ([]models.List, error) {
			listsStillQueried = true
			return []models.List{}, nil
		}},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 1}, nil
		}},
		&listPosFake{GetListOrderFn: func(string) ([]uuid.UUID, error) {
			return []uuid.UUID{}, nil
		}},
	)

	got, err := svc.GetByBoardID("new-board")
	if err == nil {
		t.Fatal("an empty board now returns an empty result, update this test")
	}
	if !strings.HasPrefix(err.Error(), "Lists position not found") {
		t.Errorf("error = %q, want the \"Lists position not found\" prefix", err.Error())
	}
	if got != nil {
		t.Error("GetByBoardID() failed but still returned a result")
	}
	if !listsStillQueried {
		t.Error("listRepo.FindByBoardID is no longer called, the check moved earlier — update this test")
	}
}

func TestListService_GetByBoardID_Failures(t *testing.T) {
	tests := []struct {
		name       string
		list       *listFake
		board      *boardFake
		listPos    *listPosFake
		wantPrefix string
	}{
		{
			name:       "board not found",
			list:       &listFake{},
			board:      &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo }},
			listPos:    &listPosFake{},
			wantPrefix: "Board not found",
		},
		{
			name: "list order lookup fails",
			list: &listFake{},
			board: &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 1}, nil
			}},
			listPos:    &listPosFake{GetListOrderFn: func(string) ([]uuid.UUID, error) { return nil, errRepo }},
			wantPrefix: "Failed to get list order",
		},
		{
			name: "list lookup fails",
			list: &listFake{FindByBoardIDFn: func(string) ([]models.List, error) { return nil, errRepo }},
			board: &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 1}, nil
			}},
			listPos: &listPosFake{GetListOrderFn: func(string) ([]uuid.UUID, error) {
				return []uuid.UUID{uuid.New()}, nil
			}},
			wantPrefix: "Failed to get list",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := listServiceWith(tc.list, tc.board, tc.listPos).GetByBoardID("board")
			if err == nil {
				t.Fatal("GetByBoardID() succeeded, want an error")
			}
			if !strings.HasPrefix(err.Error(), tc.wantPrefix) {
				t.Errorf("error = %q, want the %q prefix", err.Error(), tc.wantPrefix)
			}
			if got != nil {
				t.Error("GetByBoardID() failed but still returned a result")
			}
		})
	}
}

func TestListService_UpdatePositions_Success(t *testing.T) {
	boardPublicID := uuid.New()
	newOrder := []uuid.UUID{uuid.New(), uuid.New()}

	var saved *models.ListPosition
	svc := listServiceWith(
		&listFake{},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 1, PublicID: boardPublicID}, nil
		}},
		&listPosFake{
			GetByBoardFn: func(publicID string) (*models.ListPosition, error) {
				// The id used here is the PublicID from the board lookup, not the
				// raw caller argument.
				if publicID != boardPublicID.String() {
					t.Errorf("position looked up with %q, want %q", publicID, boardPublicID)
				}
				return &models.ListPosition{
					InternalID: 4,
					ListOrder:  types.UUIDArray{uuid.New()},
				}, nil
			},
			UpdateListOrderFn: func(p *models.ListPosition) error { saved = p; return nil },
		},
	)

	if err := svc.UpdatePositions(boardPublicID.String(), newOrder); err != nil {
		t.Fatalf("UpdatePositions() error: %v", err)
	}
	if saved == nil {
		t.Fatal("UpdatePositions() did not call UpdateListOrder")
	}
	if saved.InternalID != 4 {
		t.Errorf("InternalID = %d, want 4 — the existing row must be updated, not a new one inserted", saved.InternalID)
	}
	if len(saved.ListOrder) != 2 || saved.ListOrder[0] != newOrder[0] {
		t.Errorf("ListOrder = %v, want %v with the old order fully replaced", saved.ListOrder, newOrder)
	}
}

func TestListService_UpdatePositions_EmptyOrderOverwritesStored(t *testing.T) {
	// Known gap: an empty order is written straight through, wiping the stored
	// order. Combined with SortListByPosition dropping unlisted lists, every
	// list on the board disappears from the UI while the rows still exist.
	var savedCount int

	svc := listServiceWith(
		&listFake{},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 1, PublicID: uuid.New()}, nil
		}},
		&listPosFake{
			GetByBoardFn: func(string) (*models.ListPosition, error) {
				return &models.ListPosition{
					InternalID: 4,
					ListOrder:  types.UUIDArray{uuid.New(), uuid.New()},
				}, nil
			},
			UpdateListOrderFn: func(p *models.ListPosition) error {
				savedCount = len(p.ListOrder)
				return nil
			},
		},
	)

	if err := svc.UpdatePositions("board", []uuid.UUID{}); err != nil {
		t.Fatalf("UpdatePositions() error: %v", err)
	}
	if savedCount != 0 {
		t.Errorf("stored ListOrder holds %d ids — empty lists are now rejected, update this test", savedCount)
	}
}

func TestListService_UpdatePositions_Failures(t *testing.T) {
	tests := []struct {
		name    string
		board   *boardFake
		listPos *listPosFake
		wantErr string
	}{
		{
			name:    "board not found",
			board:   &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo }},
			listPos: &listPosFake{},
			wantErr: "Board not found",
		},
		{
			name: "list position row missing",
			board: &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 1, PublicID: uuid.New()}, nil
			}},
			listPos: &listPosFake{
				GetByBoardFn: func(string) (*models.ListPosition, error) { return nil, errRepo },
			},
			wantErr: "List position not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := listServiceWith(&listFake{}, tc.board, tc.listPos).
				UpdatePositions("board", []uuid.UUID{uuid.New()})
			if err == nil {
				t.Fatal("UpdatePositions() succeeded, want an error")
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestListService_UpdatePositions_PropagatesSaveError(t *testing.T) {
	svc := listServiceWith(
		&listFake{},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 1, PublicID: uuid.New()}, nil
		}},
		&listPosFake{
			GetByBoardFn: func(string) (*models.ListPosition, error) {
				return &models.ListPosition{InternalID: 4}, nil
			},
			UpdateListOrderFn: func(*models.ListPosition) error { return errRepo },
		},
	)

	if err := svc.UpdatePositions("board", []uuid.UUID{uuid.New()}); err != errRepo {
		t.Errorf("error = %v, want errRepo unchanged", err)
	}
}

func TestListService_DelegatesToRepository(t *testing.T) {
	t.Run("GetById forwards the id", func(t *testing.T) {
		svc := listServiceWith(
			&listFake{FindByIDFn: func(id uint) (*models.List, error) {
				if id != 33 {
					t.Errorf("id = %d, want 33", id)
				}
				return &models.List{InternalID: 33}, nil
			}},
			&boardFake{}, &listPosFake{},
		)

		if _, err := svc.GetById(33); err != nil {
			t.Fatalf("GetById() error: %v", err)
		}
	})

	t.Run("GetByPublicID forwards the public id", func(t *testing.T) {
		svc := listServiceWith(
			&listFake{FindByPublicIDFn: func(publicID string) (*models.List, error) {
				if publicID != "list-abc" {
					t.Errorf("publicID = %q, want list-abc", publicID)
				}
				return &models.List{}, nil
			}},
			&boardFake{}, &listPosFake{},
		)

		if _, err := svc.GetByPublicID("list-abc"); err != nil {
			t.Fatalf("GetByPublicID() error: %v", err)
		}
	})

	t.Run("Update and Delete do not swallow errors", func(t *testing.T) {
		svc := listServiceWith(
			&listFake{
				UpdateFn: func(*models.List) error { return errRepo },
				DeleteFn: func(uint) error { return errRepo },
			},
			&boardFake{}, &listPosFake{},
		)

		if err := svc.Update(&models.List{}); err != errRepo {
			t.Errorf("Update error = %v, want errRepo", err)
		}
		if err := svc.Delete(1); err != errRepo {
			t.Errorf("Delete error = %v, want errRepo", err)
		}
	})
}
