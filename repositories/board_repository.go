package repositories

import (
	"strings"
	"time"

	"github.com/Ciptaaaa/Project-Management.git/config"
	"github.com/Ciptaaaa/Project-Management.git/models"
)

var allowedBoardSortFields = map[string]string{
	"id":         "internal_id",
	"title":      "title",
	"created_at": "created_at",
	"due_date":   "due_date",
}

func buildBoardSortClause(sort string) string {
	if sort == "" {
		return ""
	}
	desc := strings.HasPrefix(sort, "-")
	key := strings.TrimPrefix(sort, "-")
	col, ok := allowedBoardSortFields[key]
	if !ok {
		return ""
	}
	if desc {
		return col + " DESC"
	}
	return col + " ASC"
}

type BoardRepository interface {
	Create(board *models.Board) error
	Update(board *models.Board) error
	Delete(publicID string) error
	FindByPublicID(publicID string) (*models.Board, error)
	AddMember(boardID uint, userIDs []uint) error
	RemoveMember(boardId uint, userIDs []uint) error
	FindAllByUserPaginate(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
}

type boardRepository struct {
}

func NewBoardRepository() BoardRepository {
	return &boardRepository{}
}

func (r *boardRepository) Create(board *models.Board)error{
	return config.DB.Create(board).Error
}

func (r *boardRepository) Update(board *models.Board) error {
	return config.DB.Model(&models.Board{}).Where("public_id = ?", board.PublicID).Updates(map[string]interface{}{
		"title":board.Title,
		"description":board.Description,
		"due_date":board.Duedate,
	}).Error
}

func (r *boardRepository) Delete(publicID string) error {
	return config.DB.Where("public_id = ?", publicID).Delete(&models.Board{}).Error
}

func (r *boardRepository) FindByPublicID(publicID string) (*models.Board, error){
	var board models.Board
	err:= config.DB.Where("public_id = ?", publicID).First(&board).Error
	return &board, err
}

func (r *boardRepository) AddMember(boardID uint, userIDs []uint)error{
	if len(userIDs) == 0 {
		return nil
	}
	now := time.Now()
	var members []models.BoardMember
 	for _, userID := range userIDs{
	members= append(members, models.BoardMember{
		BoardID: int64(boardID),
		UserID: int64(userID),
		JoinedAt: now,
	})
 }
 return config.DB.Create(&members).Error

}


func (r *boardRepository) RemoveMember(boardId uint, userIDs []uint) error{
	if len(userIDs) == 0 { 
		return nil
	}
	return config.DB.Where("board_internal_id = ? AND user_internal_id IN (?)",boardId,userIDs).Delete(&models.BoardMember{}).Error
}

func (r *boardRepository) FindAllByUserPaginate(userPublicID, filter,sort string, limit,offset int) ([]models.Board,int64,  error){
	var board []models.Board
	var total int64

	query := config.DB.Model(&models.Board{}).Where(
    "owner_public_id = ? OR internal_id IN ("+"SELECT board_members.board_internal_id FROM board_members "+"JOIN users ON users.internal_id = board_members.user_internal_id "+"WHERE users.public_id = ?)",
    userPublicID, userPublicID,
)
	if filter != "" { 
		query = query.Where("title ILIKE ?","%"+filter+"%")
	}
	//counting

	if err := query.Count(&total).Error; err !=nil{
		return nil, 0,err
	}

	//sorting creaated at

	if sortClause := buildBoardSortClause(sort); sortClause != "" {
		query = query.Order(sortClause)
	} else {
		query = query.Order("created_at desc")
	}

	if err := query.Limit(limit).Offset(offset).Find(&board).Error; err != nil{
		return nil, 0, err
	}

	return board,total,nil
} 