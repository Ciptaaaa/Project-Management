package services

import (
	"errors"
	"fmt"

	"github.com/Ciptaaaa/Project-Management.git/repositories"
	"github.com/google/uuid"
)

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("not found")
)

type AuthzService interface {
	CanAccessBoard(boardPublicID, userPublicID, userRole string) error
	CanManageBoard(boardPublicID, userPublicID, userRole string) error
	CanAccessList(listPublicID, userPublicID, userRole string) error
	CanAccessCard(cardPublicID, userPublicID, userRole string) error
	CanDeleteAttachment(cardPublicID, attachmentPublicID, userPublicID, userRole string) error
}

type authzService struct {
	boardRepo       repositories.BoardRepository
	boardMemberRepo repositories.BoardMemberRepository
	listRepo        repositories.ListRepository
	cardRepo        repositories.CardRepository
	userRepo        repositories.UserRepository
	attachmentRepo  repositories.AttachmentRepository
}

func NewAuthzService(
	boardRepo repositories.BoardRepository,
	boardMemberRepo repositories.BoardMemberRepository,
	listRepo repositories.ListRepository,
	cardRepo repositories.CardRepository,
	userRepo repositories.UserRepository,
	attachmentRepo repositories.AttachmentRepository,
) AuthzService {
	return &authzService{
		boardRepo:       boardRepo,
		boardMemberRepo: boardMemberRepo,
		listRepo:        listRepo,
		cardRepo:        cardRepo,
		userRepo:        userRepo,
		attachmentRepo:  attachmentRepo,
	}
}

func (s *authzService) CanAccessBoard(boardPublicID, userPublicID, userRole string) error {
	board, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return fmt.Errorf("%w: board not found", ErrNotFound)
	}
	if userRole == "admin" || board.OwnerPublicID.String() == userPublicID {
		return nil
	}
	members, err := s.boardMemberRepo.GetMembers(boardPublicID)
	if err != nil {
		return err
	}
	for _, member := range members {
		if member.PublicID.String() == userPublicID {
			return nil
		}
	}
	return fmt.Errorf("%w: you do not have access to this board", ErrForbidden)
}

func (s *authzService) CanManageBoard(boardPublicID, userPublicID, userRole string) error {
	board, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return fmt.Errorf("%w: board not found", ErrNotFound)
	}
	if userRole == "admin" || board.OwnerPublicID.String() == userPublicID {
		return nil
	}
	return fmt.Errorf("%w: only board owner or admin can manage this board", ErrForbidden)
}

func (s *authzService) CanAccessList(listPublicID, userPublicID, userRole string) error {
	list, err := s.listRepo.FindByPublicID(listPublicID)
	if err != nil {
		return fmt.Errorf("%w: list not found", ErrNotFound)
	}
	return s.CanAccessBoard(list.BoardPublicID.String(), userPublicID, userRole)
}

func (s *authzService) CanAccessCard(cardPublicID, userPublicID, userRole string) error {
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return fmt.Errorf("%w: card not found", ErrNotFound)
	}
	list, err := s.listRepo.FindByID(uint(card.ListID))
	if err != nil {
		return fmt.Errorf("%w: list not found", ErrNotFound)
	}
	return s.CanAccessBoard(list.BoardPublicID.String(), userPublicID, userRole)
}

func (s *authzService) CanDeleteAttachment(cardPublicID, attachmentPublicID, userPublicID, userRole string) error {
	attUUID, err := uuid.Parse(attachmentPublicID)
	if err != nil {
		return fmt.Errorf("%w: invalid attachment id", ErrNotFound)
	}
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return fmt.Errorf("%w: card not found", ErrNotFound)
	}
	attachment, err := s.attachmentRepo.GetByPublicId(attUUID)
	if err != nil {
		return fmt.Errorf("%w: attachment not found", ErrNotFound)
	}
	if attachment.CardID != card.InternalID {
		return fmt.Errorf("%w: attachment does not belong to this card", ErrNotFound)
	}
	list, err := s.listRepo.FindByID(uint(card.ListID))
	if err != nil {
		return fmt.Errorf("%w: list not found", ErrNotFound)
	}
	board, err := s.boardRepo.FindByPublicID(list.BoardPublicID.String())
	if err != nil {
		return fmt.Errorf("%w: board not found", ErrNotFound)
	}
	if userRole == "admin" || board.OwnerPublicID.String() == userPublicID {
		return nil
	}
	requester, err := s.userRepo.FindByPublicID(userPublicID)
	if err != nil {
		return fmt.Errorf("%w: user not found", ErrForbidden)
	}
	if attachment.UserID == requester.InternalID {
		return nil
	}
	return fmt.Errorf("%w: you are not allowed to delete this attachment", ErrForbidden)
}
