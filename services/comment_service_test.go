package services

import (
	"testing"
	"time"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/google/uuid"
)

func commentServiceWith(
	comment *commentFake,
	card *cardFake,
	user *userFake,
	list *listFake,
	board *boardFake,
) CommentService {
	return NewCommentService(comment, card, user, list, board)
}

func TestCommentService_Create_Success(t *testing.T) {
	cardPublicID := uuid.New()
	userPublicID := uuid.New()

	var saved *models.Comment

	svc := commentServiceWith(
		&commentFake{
			CreateFn: func(c *models.Comment) error { saved = c; return nil },
		},
		&cardFake{
			FindByPublicIDFn: func(publicID string) (*models.Card, error) {
				if publicID != cardPublicID.String() {
					t.Errorf("card looked up with %q, want %q", publicID, cardPublicID)
				}
				return &models.Card{InternalID: 11, PublicID: cardPublicID}, nil
			},
		},
		&userFake{
			FindByPublicIDFn: func(string) (*models.User, error) {
				return &models.User{
					InternalID: 5,
					PublicID:   userPublicID,
					Name:       "Diaze",
					Email:      "diaze@example.com",
					Password:   "$2a$10$secrethash",
					Role:       "user",
				}, nil
			},
		},
		&listFake{},
		&boardFake{},
	)

	comment, err := svc.Create(cardPublicID.String(), userPublicID.String(), "hello")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if saved == nil {
		t.Fatal("Create() did not call commentRepo.Create")
	}

	if saved.CardID != 11 {
		t.Errorf("CardID = %d, want internal id 11 rather than the public id", saved.CardID)
	}
	if saved.UserID != 5 {
		t.Errorf("UserID = %d, want 5", saved.UserID)
	}
	if saved.Message != "hello" {
		t.Errorf("Message = %q, want hello", saved.Message)
	}
	if saved.PublicID == uuid.Nil {
		t.Error("comment PublicID left empty")
	}
	if saved.CreatedAt.IsZero() {
		t.Error("CreatedAt left empty, comments cannot be ordered without it")
	}

	// The response carries UserLite. Swapping it for a full models.User would
	// put the password hash into the JSON response.
	if comment.User.Name != "Diaze" || comment.User.Email != "diaze@example.com" {
		t.Errorf("response user = %+v, want name and email populated", comment.User)
	}
	if comment.User.PublicID != userPublicID {
		t.Errorf("User.PublicID = %v, want %v", comment.User.PublicID, userPublicID)
	}
}

func TestCommentService_Create_Rejected(t *testing.T) {
	tests := []struct {
		name    string
		message string
		card    *cardFake
		user    *userFake
		comment *commentFake
		wantErr string
	}{
		{
			// The emptiness check must run first so a junk request never
			// reaches the database.
			name:    "empty message rejected before touching the repository",
			message: "",
			card:    &cardFake{},
			user:    &userFake{},
			comment: &commentFake{},
			wantErr: "message is required",
		},
		{
			name:    "card not found",
			message: "hello",
			card: &cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) { return nil, errRepo },
			},
			user:    &userFake{},
			comment: &commentFake{},
			wantErr: "card not found",
		},
		{
			name:    "user not found",
			message: "hello",
			card: &cardFake{
				FindByPublicIDFn: func(string) (*models.Card, error) {
					return &models.Card{InternalID: 1}, nil
				},
			},
			user: &userFake{
				FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo },
			},
			comment: &commentFake{},
			wantErr: "user not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := commentServiceWith(tc.comment, tc.card, tc.user, &listFake{}, &boardFake{})

			comment, err := svc.Create("card", "user", tc.message)
			if err == nil {
				t.Fatal("Create() succeeded, want an error")
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
			if comment != nil {
				t.Error("Create() failed but still returned a comment")
			}
		})
	}
}

func TestCommentService_Create_WhitespaceOnlyAccepted(t *testing.T) {
	// Known gap: the check is `message == ""` rather than TrimSpace, so a
	// whitespace-only comment reaches the database and renders as an empty
	// bubble. Tightening the validation flips this test red by design.
	var createCalled bool

	svc := commentServiceWith(
		&commentFake{CreateFn: func(*models.Comment) error { createCalled = true; return nil }},
		&cardFake{FindByPublicIDFn: func(string) (*models.Card, error) {
			return &models.Card{InternalID: 1}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 1}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	if _, err := svc.Create("card", "user", "   "); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if !createCalled {
		t.Error("whitespace-only messages are now rejected, update this test")
	}
}

func TestCommentService_Create_PropagatesRepoError(t *testing.T) {
	// Unlike the other failures, the error from commentRepo.Create travels
	// out unchanged instead of being replaced with a new message.
	svc := commentServiceWith(
		&commentFake{CreateFn: func(*models.Comment) error { return errRepo }},
		&cardFake{FindByPublicIDFn: func(string) (*models.Card, error) {
			return &models.Card{InternalID: 1}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 1}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	if _, err := svc.Create("card", "user", "hello"); err != errRepo {
		t.Errorf("error = %v, want errRepo unchanged", err)
	}
}

func TestCommentService_GetByCardID(t *testing.T) {
	t.Run("looks comments up by the card internal id", func(t *testing.T) {
		svc := commentServiceWith(
			&commentFake{
				FindByCardIDFn: func(cardID int64) ([]models.Comment, error) {
					if cardID != 77 {
						t.Errorf("cardID = %d, want internal id 77 rather than the public id", cardID)
					}
					return []models.Comment{{InternalID: 1}, {InternalID: 2}}, nil
				},
			},
			&cardFake{FindByPublicIDFn: func(string) (*models.Card, error) {
				return &models.Card{InternalID: 77}, nil
			}},
			&userFake{}, &listFake{}, &boardFake{},
		)

		comments, err := svc.GetByCardID("card")
		if err != nil {
			t.Fatalf("GetByCardID() error: %v", err)
		}
		if len(comments) != 2 {
			t.Errorf("got %d comments, want 2", len(comments))
		}
	})

	t.Run("card not found", func(t *testing.T) {
		svc := commentServiceWith(
			&commentFake{},
			&cardFake{FindByPublicIDFn: func(string) (*models.Card, error) { return nil, errRepo }},
			&userFake{}, &listFake{}, &boardFake{},
		)

		if _, err := svc.GetByCardID("card"); err == nil || err.Error() != "card not found" {
			t.Errorf("error = %v, want \"card not found\"", err)
		}
	})
}

// Delete is the only place permissions are evaluated in this package, so it
// gets the most coverage. Three paths may delete: the author, a site admin,
// and the board owner. Everyone else is rejected.

func TestCommentService_Delete_AuthorMayDelete(t *testing.T) {
	var deletedID uint

	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9, CardID: 4}, nil
			},
			DeleteFn: func(id uint) error { deletedID = id; return nil },
		},
		&cardFake{},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 9, Role: "user"}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	if err := svc.Delete("comment", "author"); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if deletedID != 30 {
		t.Errorf("deleted id = %d, want comment internal id 30", deletedID)
	}
}

func TestCommentService_Delete_AdminMayDeleteOthers(t *testing.T) {
	// This is why Register forces the role to "user": role "admin" bypasses
	// every ownership check below. The card, list and board fakes are left
	// empty, so reaching the board-owner path panics instead of passing.
	var deleteCalled bool

	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9}, nil
			},
			DeleteFn: func(uint) error { deleteCalled = true; return nil },
		},
		&cardFake{},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 100, Role: "admin"}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	if err := svc.Delete("comment", "admin"); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if !deleteCalled {
		t.Error("an admin could not delete someone else's comment")
	}
}

func TestCommentService_Delete_CapitalizedAdminFallsThrough(t *testing.T) {
	// The check is `requester.Role == "admin"` exactly, so a row stored as
	// "Admin" is not treated as an admin and drops to the board-owner path.
	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9, CardID: 4}, nil
			},
		},
		&cardFake{FindByIDFn: func(uint) (*models.Card, error) { return nil, errRepo }},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 100, Role: "Admin"}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	err := svc.Delete("comment", "capitalized-admin")
	if err == nil {
		t.Fatal("role \"Admin\" is now treated as admin, update this test")
	}
	if err.Error() != "card not found" {
		t.Errorf("error = %q, want the board-owner path to run", err.Error())
	}
}

func TestCommentService_Delete_BoardOwnerMayDelete(t *testing.T) {
	boardPublicID := uuid.New()
	var deleteCalled bool

	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9, CardID: 4}, nil
			},
			DeleteFn: func(uint) error { deleteCalled = true; return nil },
		},
		&cardFake{FindByIDFn: func(id uint) (*models.Card, error) {
			if id != 4 {
				t.Errorf("card looked up with id %d, want 4", id)
			}
			return &models.Card{InternalID: 4, ListID: 2}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 50, Role: "user"}, nil
		}},
		&listFake{FindByIDFn: func(id uint) (*models.List, error) {
			if id != 2 {
				t.Errorf("list looked up with id %d, want 2", id)
			}
			return &models.List{InternalID: 2, BoardPublicID: boardPublicID}, nil
		}},
		&boardFake{FindByPublicIDFn: func(publicID string) (*models.Board, error) {
			if publicID != boardPublicID.String() {
				t.Errorf("board looked up with %q, want %q", publicID, boardPublicID)
			}
			return &models.Board{OwnerID: 50}, nil
		}},
	)

	if err := svc.Delete("comment", "board-owner"); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if !deleteCalled {
		t.Error("the board owner could not delete a comment on their own board")
	}
}

func TestCommentService_Delete_OutsiderRejected(t *testing.T) {
	// Not the author, not an admin, not the board owner. DeleteFn is left
	// unset, so a permission leak panics rather than passing quietly.
	boardPublicID := uuid.New()

	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9, CardID: 4}, nil
			},
		},
		&cardFake{FindByIDFn: func(uint) (*models.Card, error) {
			return &models.Card{InternalID: 4, ListID: 2}, nil
		}},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 777, Role: "user"}, nil
		}},
		&listFake{FindByIDFn: func(uint) (*models.List, error) {
			return &models.List{InternalID: 2, BoardPublicID: boardPublicID}, nil
		}},
		&boardFake{FindByPublicIDFn: func(string) (*models.Board, error) {
			return &models.Board{OwnerID: 50}, nil
		}},
	)

	err := svc.Delete("comment", "outsider")
	if err == nil {
		t.Fatal("an unauthorized user deleted the comment")
	}
	if err.Error() != "you are not allowed to delete this comment" {
		t.Errorf("error = %q", err.Error())
	}
}

func TestCommentService_Delete_LookupChainFails(t *testing.T) {
	boardPublicID := uuid.New()

	tests := []struct {
		name    string
		comment *commentFake
		card    *cardFake
		user    *userFake
		list    *listFake
		board   *boardFake
		wantErr string
	}{
		{
			name: "comment not found",
			comment: &commentFake{
				FindByPublicIDFn: func(string) (*models.Comment, error) { return nil, errRepo },
			},
			card: &cardFake{}, user: &userFake{}, list: &listFake{}, board: &boardFake{},
			wantErr: "comment not found",
		},
		{
			name: "requester not found",
			comment: &commentFake{
				FindByPublicIDFn: func(string) (*models.Comment, error) {
					return &models.Comment{InternalID: 1, UserID: 9}, nil
				},
			},
			card: &cardFake{},
			user: &userFake{
				FindByPublicIDFn: func(string) (*models.User, error) { return nil, errRepo },
			},
			list: &listFake{}, board: &boardFake{},
			wantErr: "requester not found",
		},
		{
			name: "parent list of the card not found",
			comment: &commentFake{
				FindByPublicIDFn: func(string) (*models.Comment, error) {
					return &models.Comment{InternalID: 1, UserID: 9, CardID: 4}, nil
				},
			},
			card: &cardFake{FindByIDFn: func(uint) (*models.Card, error) {
				return &models.Card{InternalID: 4, ListID: 2}, nil
			}},
			user: &userFake{FindByPublicIDFn: func(string) (*models.User, error) {
				return &models.User{InternalID: 777, Role: "user"}, nil
			}},
			list:    &listFake{FindByIDFn: func(uint) (*models.List, error) { return nil, errRepo }},
			board:   &boardFake{},
			wantErr: "list not found",
		},
		{
			name: "parent board of the list not found",
			comment: &commentFake{
				FindByPublicIDFn: func(string) (*models.Comment, error) {
					return &models.Comment{InternalID: 1, UserID: 9, CardID: 4}, nil
				},
			},
			card: &cardFake{FindByIDFn: func(uint) (*models.Card, error) {
				return &models.Card{InternalID: 4, ListID: 2}, nil
			}},
			user: &userFake{FindByPublicIDFn: func(string) (*models.User, error) {
				return &models.User{InternalID: 777, Role: "user"}, nil
			}},
			list: &listFake{FindByIDFn: func(uint) (*models.List, error) {
				return &models.List{InternalID: 2, BoardPublicID: boardPublicID}, nil
			}},
			board: &boardFake{
				FindByPublicIDFn: func(string) (*models.Board, error) { return nil, errRepo },
			},
			wantErr: "board not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := commentServiceWith(tc.comment, tc.card, tc.user, tc.list, tc.board)

			err := svc.Delete("comment", "requester")
			if err == nil {
				t.Fatal("Delete() succeeded, want an error")
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestCommentService_Delete_PropagatesRepoDeleteError(t *testing.T) {
	svc := commentServiceWith(
		&commentFake{
			FindByPublicIDFn: func(string) (*models.Comment, error) {
				return &models.Comment{InternalID: 30, UserID: 9, CreatedAt: time.Now()}, nil
			},
			DeleteFn: func(uint) error { return errRepo },
		},
		&cardFake{},
		&userFake{FindByPublicIDFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 9, Role: "user"}, nil
		}},
		&listFake{},
		&boardFake{},
	)

	if err := svc.Delete("comment", "author"); err != errRepo {
		t.Errorf("error = %v, want errRepo unchanged", err)
	}
}
