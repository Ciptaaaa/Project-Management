package repositories

import (
	"github.com/Ciptaaaa/Project-Management.git/config"
	"github.com/Ciptaaaa/Project-Management.git/models"
)

type ChecklistRepository interface {
	Create(item *models.CardChecklist) error
	FindByCardID(cardID int64) ([]models.CardChecklist, error)
	FindByPublicID(publicID string) (*models.CardChecklist, error)
	Update(item *models.CardChecklist) error
	Delete(id uint) error
}

type checklistRepository struct{}

func NewChecklistRepository() ChecklistRepository {
	return &checklistRepository{}
}

func (r *checklistRepository) Create(item *models.CardChecklist) error {
	return config.DB.Create(item).Error
}

func (r *checklistRepository) FindByCardID(cardID int64) ([]models.CardChecklist, error) {
	var items []models.CardChecklist
	err := config.DB.Where("card_internal_id = ?", cardID).Order("position ASC, created_at ASC").Find(&items).Error
	return items, err
}

func (r *checklistRepository) FindByPublicID(publicID string) (*models.CardChecklist, error) {
	var item models.CardChecklist
	err := config.DB.Where("public_id = ?", publicID).First(&item).Error
	return &item, err
}

func (r *checklistRepository) Update(item *models.CardChecklist) error {
	return config.DB.Model(&models.CardChecklist{}).Where("public_id = ?", item.PublicID).Updates(map[string]interface{}{
		"title":    item.Title,
		"is_done":  item.IsDone,
		"position": item.Position,
	}).Error
}

func (r *checklistRepository) Delete(id uint) error {
	return config.DB.Delete(&models.CardChecklist{}, id).Error
}
