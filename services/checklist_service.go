package services

import (
	"errors"
	"time"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/repositories"
	"github.com/google/uuid"
)

type ChecklistService interface {
	Create(cardPublicID, title string, position int) (*models.CardChecklist, error)
	GetByCardID(cardPublicID string) ([]models.CardChecklist, error)
	Update(cardPublicID, checklistPublicID string, title *string, isDone *bool, position *int) (*models.CardChecklist, error)
	Delete(cardPublicID, checklistPublicID string) error
}

type checklistService struct {
	checklistRepo repositories.ChecklistRepository
	cardRepo      repositories.CardRepository
}

func NewChecklistService(checklistRepo repositories.ChecklistRepository, cardRepo repositories.CardRepository) ChecklistService {
	return &checklistService{checklistRepo: checklistRepo, cardRepo: cardRepo}
}

func (s *checklistService) Create(cardPublicID, title string, position int) (*models.CardChecklist, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return nil, errors.New("card not found")
	}
	item := &models.CardChecklist{
		PublicID:  uuid.New(),
		CardID:    card.InternalID,
		Title:     title,
		IsDone:    false,
		Position:  position,
		CreatedAt: time.Now(),
	}
	if err := s.checklistRepo.Create(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *checklistService) GetByCardID(cardPublicID string) ([]models.CardChecklist, error) {
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return nil, errors.New("card not found")
	}
	return s.checklistRepo.FindByCardID(card.InternalID)
}

func (s *checklistService) Update(cardPublicID, checklistPublicID string, title *string, isDone *bool, position *int) (*models.CardChecklist, error) {
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return nil, errors.New("card not found")
	}
	item, err := s.checklistRepo.FindByPublicID(checklistPublicID)
	if err != nil {
		return nil, errors.New("checklist item not found")
	}
	if item.CardID != card.InternalID {
		return nil, errors.New("checklist item does not belong to this card")
	}
	if title != nil {
		if *title == "" {
			return nil, errors.New("title cannot be empty")
		}
		item.Title = *title
	}
	if isDone != nil {
		item.IsDone = *isDone
	}
	if position != nil {
		item.Position = *position
	}
	if err := s.checklistRepo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *checklistService) Delete(cardPublicID, checklistPublicID string) error {
	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return errors.New("card not found")
	}
	item, err := s.checklistRepo.FindByPublicID(checklistPublicID)
	if err != nil {
		return errors.New("checklist item not found")
	}
	if item.CardID != card.InternalID {
		return errors.New("checklist item does not belong to this card")
	}
	return s.checklistRepo.Delete(uint(item.InternalID))
}
