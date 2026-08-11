package services

import (
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/google/uuid"
)

func TestBoardService_Create_Success(t *testing.T) {
	ownerPublicID := uuid.New()

	var saved *models.Board
	svc := NewBoardService(
		&boardFake{CreateFn: func(b *models.Board) error { saved = b; return nil }},
		&userFake{FindByPublicIDFn: func(publicID string) (*models.User, error) {
			if publicID != ownerPublicID.String() {
				t.Errorf("looked up owner %q, want %q", publicID, ownerPublicID)
			}
			return &models.User{InternalID: 8, PublicID: ownerPublicID}, nil
		}},
		&boardMemberFake{},
	)

	board := &models.Board{Title: "Trackora", OwnerPublicID: ownerPublicID}
	if err := svc.Create(board); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if saved == nil {
		t.Fatal("Create() did not call boardRepo.Create")
	}

	// OwnerID must come from the lookup, not the request body, or a client can
	// create a board in someone else's name.
	if saved.OwnerID != 8 {
		t.Errorf("OwnerID = %d, want 8 from the user lookup", saved.OwnerID)
	}
	if saved.PublicID == uuid.Nil {
		t.Error("board PublicID left empty")
	}
}

func TestBoardService_Create_IgnoresClientPublicID(t *testing.T) {
	clientChosenID := uuid.New()

	var saved *models.Board
	svc := NewBoardService(
		&boardFake{CreateFn: func(b *models.Board) error { saved = b; return nil }},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 1}, nil
		}},
		&boardMemberFake{},
	)

	if err := svc.Create(&models.Board{PublicID: clientChosenID}); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if saved.PublicID == clientChosenID {
		t.Error("client PublicID used as-is, want a freshly generated UUID")
	}
}

func TestBoardService_Create_OwnerNotFound(t *testing.T) {
	svc := NewBoardService(
		// CreateFn left nil: a board must never be stored without a valid owner.
		&boardFake{},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo }},
		&boardMemberFake{},
	)

	err := svc.Create(&models.Board{OwnerPublicID: uuid.New()})
	if err == nil {
		t.Fatal("Create() succeeded without an existing owner")
	}
	if err.Error() != "owner not found" {
		t.Errorf("error = %q, want \"owner not found\"", err.Error())
	}
}

func TestBoardService_AddMembers_OnlyNewOnes(t *testing.T) {
	boardPublicID := uuid.New()
	existingID, newID := uuid.New(), uuid.New()

	var addedIDs []uint
	var boardIDUsed uint

	svc := NewBoardService(
		&boardFake{
			FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 3, PublicID: boardPublicID}, nil
			},
			AddMemberFn: func(boardID uint, userIDs []uint) error {
				boardIDUsed = boardID
				addedIDs = userIDs
				return nil
			},
		},
		&userFake{FindByPublicIDFn: func(publicID string) (*models.User, error) {
			switch publicID {
			case existingID.String():
				return &models.User{InternalID: 20}, nil
			case newID.String():
				return &models.User{InternalID: 21}, nil
			}
			t.Errorf("unexpected user lookup: %q", publicID)
			return nil, errRepo
		}},
		&boardMemberFake{GetMembersFn: func(publicID string) ([]models.User, error) {
			if publicID != boardPublicID.String() {
				t.Errorf("looked up members with %q, want %q", publicID, boardPublicID)
			}
			return []models.User{{InternalID: 20}}, nil
		}},
	)

	err := svc.AddMembers(boardPublicID.String(), []string{existingID.String(), newID.String()})
	if err != nil {
		t.Fatalf("AddMembers() error: %v", err)
	}
	if boardIDUsed != 3 {
		t.Errorf("boardID = %d, want internal id 3", boardIDUsed)
	}
	if len(addedIDs) != 1 || addedIDs[0] != 21 {
		t.Errorf("added ids = %v, want [21] only", addedIDs)
	}
}

func TestBoardService_AddMembers_AllExistingSkipsRepo(t *testing.T) {
	// AddMemberFn left nil: reaching the repository panics.
	userPublicID := uuid.New()

	svc := NewBoardService(
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 20}, nil
		}},
		&boardMemberFake{GetMembersFn: func(string) ([]models.User, error) {
			return []models.User{{InternalID: 20}}, nil
		}},
	)

	if err := svc.AddMembers("board", []string{userPublicID.String()}); err != nil {
		t.Fatalf("AddMembers() error: %v", err)
	}
}

func TestBoardService_AddMembers_Rejected(t *testing.T) {
	tests := []struct {
		name        string
		board       *boardFake
		user        *userFake
		boardMember *boardMemberFake
		wantErr     string
	}{
		{
			name:        "board not found",
			board:       &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo }},
			user:        &userFake{},
			boardMember: &boardMemberFake{},
			wantErr:     "Board Not Found",
		},
		{
			// One missing user aborts the whole request, so no partial additions.
			name: "one missing user aborts everything",
			board: &boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
			}},
			user: &userFake{
				FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo },
			},
			boardMember: &boardMemberFake{},
			wantErr:     "User Not Found:ghost-user",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewBoardService(tc.board, tc.user, tc.boardMember)

			err := svc.AddMembers("board", []string{"ghost-user"})
			if err == nil {
				t.Fatal("AddMembers() succeeded, want an error")
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestBoardService_AddMembers_PropagatesGetMembersError(t *testing.T) {
	svc := NewBoardService(
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 20}, nil
		}},
		&boardMemberFake{GetMembersFn: func(string) ([]models.User, error) { return nil, errRepo }},
	)

	if err := svc.AddMembers("board", []string{"user"}); err != errRepo {
		t.Errorf("error = %v, want errRepo unchanged", err)
	}
}

func TestBoardService_AddMembers_EmptyList(t *testing.T) {
	svc := NewBoardService(
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
		}},
		&userFake{},
		&boardMemberFake{GetMembersFn: func(string) ([]models.User, error) { return nil, nil }},
	)

	if err := svc.AddMembers("board", []string{}); err != nil {
		t.Fatalf("AddMembers() error: %v", err)
	}
}

func TestBoardService_RemoveMembers_OnlyActualMembers(t *testing.T) {
	memberID, nonMemberID := uuid.New(), uuid.New()

	var removedIDs []uint
	svc := NewBoardService(
		&boardFake{
			FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
			},
			RemoveMemberFn: func(boardID uint, userIDs []uint) error {
				if boardID != 3 {
					t.Errorf("boardID = %d, want 3", boardID)
				}
				removedIDs = userIDs
				return nil
			},
		},
		&userFake{FindByPublicIDFn: func(publicID string) (*models.User, error) {
			if publicID == memberID.String() {
				return &models.User{InternalID: 20}, nil
			}
			return &models.User{InternalID: 99}, nil
		}},
		&boardMemberFake{GetMembersFn: func(string) ([]models.User, error) {
			return []models.User{{InternalID: 20}}, nil
		}},
	)

	err := svc.RemoveMembers("board", []string{memberID.String(), nonMemberID.String()})
	if err != nil {
		t.Fatalf("RemoveMembers() error: %v", err)
	}
	if len(removedIDs) != 1 || removedIDs[0] != 20 {
		t.Errorf("removed ids = %v, want [20] only", removedIDs)
	}
}

func TestBoardService_RemoveMembers_NoMatchStillCallsRepo(t *testing.T) {
	// Known gap: AddMembers returns early when nothing is new, RemoveMembers has
	// no such guard and calls RemoveMember with an empty slice. Harmless today,
	// but it becomes a full member wipe if RemoveMember ever reads empty as "all".
	var calledWithEmpty bool

	svc := NewBoardService(
		&boardFake{
			FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
			},
			RemoveMemberFn: func(_ uint, userIDs []uint) error {
				calledWithEmpty = len(userIDs) == 0
				return nil
			},
		},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 99}, nil
		}},
		&boardMemberFake{GetMembersFn: func(string) ([]models.User, error) {
			return []models.User{{InternalID: 20}}, nil
		}},
	)

	if err := svc.RemoveMembers("board", []string{uuid.New().String()}); err != nil {
		t.Fatalf("RemoveMembers() error: %v", err)
	}
	if !calledWithEmpty {
		t.Error("RemoveMember is no longer called with an empty list, the guard was added — update this test")
	}
}

func TestBoardService_RemoveMembers_Rejected(t *testing.T) {
	t.Run("board not found", func(t *testing.T) {
		svc := NewBoardService(
			&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo }},
			&userFake{},
			&boardMemberFake{},
		)

		err := svc.RemoveMembers("board", []string{"user"})
		if err == nil || err.Error() != "Board Not Found" {
			t.Errorf("error = %v, want \"Board Not Found\"", err)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		svc := NewBoardService(
			&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 3, PublicID: uuid.New()}, nil
			}},
			&userFake{FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo }},
			&boardMemberFake{},
		)

		err := svc.RemoveMembers("board", []string{"ghost-user"})
		if err == nil || err.Error() != "User Not Found:ghost-user" {
			t.Errorf("error = %v, want \"User Not Found:ghost-user\"", err)
		}
	})
}

func TestBoardService_DelegatesToRepository(t *testing.T) {
	t.Run("GetAllByUserPaginate forwards arguments in order", func(t *testing.T) {
		svc := NewBoardService(
			&boardFake{FindAllByUserPaginateFn: func(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error) {
				if userPublicID != "user-1" || filter != "sprint" || sort != "-title" || limit != 5 || offset != 15 {
					t.Errorf("args = (%q, %q, %q, %d, %d), want (user-1, sprint, -title, 5, 15)",
						userPublicID, filter, sort, limit, offset)
				}
				return []models.Board{{InternalID: 1}}, 9, nil
			}},
			&userFake{}, &boardMemberFake{},
		)

		boards, total, err := svc.GetAllByUserPaginate("user-1", "sprint", "-title", 5, 15)
		if err != nil {
			t.Fatalf("GetAllByUserPaginate() error: %v", err)
		}
		if len(boards) != 1 || total != 9 {
			t.Errorf("got %d boards and total %d, want 1 and 9", len(boards), total)
		}
	})

	t.Run("GetByPublicID and Update propagate errors", func(t *testing.T) {
		svc := NewBoardService(
			&boardFake{
				FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo },
				UpdateFn:         func(*models.Board) error { return errRepo },
			},
			&userFake{}, &boardMemberFake{},
		)

		if _, err := svc.GetByPublicID("board"); err != errRepo {
			t.Errorf("GetByPublicID error = %v, want errRepo", err)
		}
		if err := svc.Update(&models.Board{}); err != errRepo {
			t.Errorf("Update error = %v, want errRepo", err)
		}
	})
}
