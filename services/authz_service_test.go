package services

import (
	"errors"
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/google/uuid"
)

func TestAuthzService_CanAccessBoard(t *testing.T) {
	ownerID := uuid.New()
	memberID := uuid.New()
	strangerID := uuid.New()
	boardID := uuid.New()

	svc := NewAuthzService(
		&boardFake{
			FindByPublicIDFn: func(id string) (*models.Board, error) {
				if id != boardID.String() {
					return nil, errRepo
				}
				return &models.Board{InternalID: 1, PublicID: boardID, OwnerPublicID: ownerID}, nil
			},
		},
		&boardMemberFake{
			GetMembersFn: func(string) ([]models.User, error) {
				return []models.User{{InternalID: 2, PublicID: memberID}}, nil
			},
		},
		&listFake{},
		&cardFake{},
		&userFake{},
		nil,
	)

	if err := svc.CanAccessBoard(boardID.String(), ownerID.String(), "user"); err != nil {
		t.Errorf("owner should access board, got: %v", err)
	}
	if err := svc.CanAccessBoard(boardID.String(), memberID.String(), "user"); err != nil {
		t.Errorf("member should access board, got: %v", err)
	}
	if err := svc.CanAccessBoard(boardID.String(), strangerID.String(), "admin"); err != nil {
		t.Errorf("admin should access board, got: %v", err)
	}
	if err := svc.CanAccessBoard(boardID.String(), strangerID.String(), "user"); !errors.Is(err, ErrForbidden) {
		t.Errorf("stranger should get ErrForbidden, got: %v", err)
	}
	if err := svc.CanAccessBoard(uuid.NewString(), ownerID.String(), "user"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing board should get ErrNotFound, got: %v", err)
	}
}

func TestAuthzService_CanManageBoard(t *testing.T) {
	ownerID := uuid.New()
	memberID := uuid.New()
	boardID := uuid.New()

	svc := NewAuthzService(
		&boardFake{
			FindByPublicIDFn: func(string) (*models.Board, error) {
				return &models.Board{InternalID: 1, PublicID: boardID, OwnerPublicID: ownerID}, nil
			},
		},
		&boardMemberFake{},
		&listFake{},
		&cardFake{},
		&userFake{},
		nil,
	)

	if err := svc.CanManageBoard(boardID.String(), ownerID.String(), "user"); err != nil {
		t.Errorf("owner should manage board, got: %v", err)
	}
	if err := svc.CanManageBoard(boardID.String(), memberID.String(), "admin"); err != nil {
		t.Errorf("admin should manage board, got: %v", err)
	}
	if err := svc.CanManageBoard(boardID.String(), memberID.String(), "user"); !errors.Is(err, ErrForbidden) {
		t.Errorf("non-owner member should get ErrForbidden, got: %v", err)
	}
}
