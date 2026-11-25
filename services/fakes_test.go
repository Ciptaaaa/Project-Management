package services

import (
	"errors"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/repositories"
	"github.com/google/uuid"
)

var (
	errRepo = errors.New("repository failure")
	errDB   = errors.New("database failure")
)

type userFake struct {
	FindByEmailFn       func(email string) (*models.User, error)
	FindByIDFn          func(id uint) (*models.User, error)
	FindByPublicIDFn    func(publicID string) (*models.User, error)
	CreateFn            func(user *models.User) error
	FindAllPaginationFn func(filter, sort string, limit, offset int) ([]models.User, int64, error)
	UpdateFn            func(user *models.User) error
	DeleteFn            func(id uint) error
}

func (f *userFake) Create(user *models.User) error {
	if f.CreateFn == nil {
		panic("userFake.Create called without a stub")
	}
	return f.CreateFn(user)
}

func (f *userFake) FindByEmail(email string) (*models.User, error) {
	if f.FindByEmailFn == nil {
		panic("userFake.FindByEmail called without a stub")
	}
	return f.FindByEmailFn(email)
}

func (f *userFake) FindByID(id uint) (*models.User, error) {
	if f.FindByIDFn == nil {
		panic("userFake.FindByID called without a stub")
	}
	return f.FindByIDFn(id)
}

func (f *userFake) FindByPublicID(publicID string) (*models.User, error) {
	if f.FindByPublicIDFn == nil {
		panic("userFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *userFake) FindAllPagination(filter, sort string, limit, offset int) ([]models.User, int64, error) {
	if f.FindAllPaginationFn == nil {
		panic("userFake.FindAllPagination called without a stub")
	}
	return f.FindAllPaginationFn(filter, sort, limit, offset)
}

func (f *userFake) Update(user *models.User) error {
	if f.UpdateFn == nil {
		panic("userFake.Update called without a stub")
	}
	return f.UpdateFn(user)
}

func (f *userFake) Delete(id uint) error {
	if f.DeleteFn == nil {
		panic("userFake.Delete called without a stub")
	}
	return f.DeleteFn(id)
}

type cardFake struct {
	CreateFn                   func(card *models.Card) error
	UpdateFn                   func(card *models.Card) (*models.Card, error)
	DeleteFn                   func(id uint) error
	FindByIDFn                 func(id uint) (*models.Card, error)
	FindByPublicIDFn           func(publicID string) (*models.Card, error)
	FindByListIDFn             func(listID string) ([]models.Card, error)
	SearchByBoardFn            func(boardPublicID, query, labelPublicID, assigneePublicID, due string) ([]models.Card, error)
	FindCardPositionByListIDFn func(id int64) (*models.CardPosition, error)
	UpdatePositionFn           func(listID string, position []string) error
	AddLabelFn                 func(cardID, labelID uint) error
	RemoveLabelFn              func(cardID, labelID uint) error
	AssignUserFn               func(cardID, userID uint) error
	UnassignUserFn             func(cardID, userID uint) error
}

func (f *cardFake) Create(card *models.Card) error {
	if f.CreateFn == nil {
		panic("cardFake.Create called without a stub")
	}
	return f.CreateFn(card)
}

func (f *cardFake) Update(card *models.Card) (*models.Card, error) {
	if f.UpdateFn == nil {
		panic("cardFake.Update called without a stub")
	}
	return f.UpdateFn(card)
}

func (f *cardFake) Delete(id uint) error {
	if f.DeleteFn == nil {
		panic("cardFake.Delete called without a stub")
	}
	return f.DeleteFn(id)
}

func (f *cardFake) FindByID(id uint) (*models.Card, error) {
	if f.FindByIDFn == nil {
		panic("cardFake.FindByID called without a stub")
	}
	return f.FindByIDFn(id)
}

func (f *cardFake) FindByPublicID(publicID string) (*models.Card, error) {
	if f.FindByPublicIDFn == nil {
		panic("cardFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *cardFake) FindByListID(listID string) ([]models.Card, error) {
	if f.FindByListIDFn == nil {
		panic("cardFake.FindByListID called without a stub")
	}
	return f.FindByListIDFn(listID)
}

func (f *cardFake) SearchByBoard(boardPublicID, query, labelPublicID, assigneePublicID, due string) ([]models.Card, error) {
	if f.SearchByBoardFn == nil {
		panic("cardFake.SearchByBoard called without a stub")
	}
	return f.SearchByBoardFn(boardPublicID, query, labelPublicID, assigneePublicID, due)
}

func (f *cardFake) FindCardPositionByListID(id int64) (*models.CardPosition, error) {
	if f.FindCardPositionByListIDFn == nil {
		panic("cardFake.FindCardPositionByListID called without a stub")
	}
	return f.FindCardPositionByListIDFn(id)
}

func (f *cardFake) UpdatePosition(listID string, position []string) error {
	if f.UpdatePositionFn == nil {
		panic("cardFake.UpdatePosition called without a stub")
	}
	return f.UpdatePositionFn(listID, position)
}

func (f *cardFake) AddLabel(cardID, labelID uint) error {
	if f.AddLabelFn == nil {
		panic("cardFake.AddLabel called without a stub")
	}
	return f.AddLabelFn(cardID, labelID)
}

func (f *cardFake) RemoveLabel(cardID, labelID uint) error {
	if f.RemoveLabelFn == nil {
		panic("cardFake.RemoveLabel called without a stub")
	}
	return f.RemoveLabelFn(cardID, labelID)
}

func (f *cardFake) AssignUser(cardID, userID uint) error {
	if f.AssignUserFn == nil {
		panic("cardFake.AssignUser called without a stub")
	}
	return f.AssignUserFn(cardID, userID)
}

func (f *cardFake) UnassignUser(cardID, userID uint) error {
	if f.UnassignUserFn == nil {
		panic("cardFake.UnassignUser called without a stub")
	}
	return f.UnassignUserFn(cardID, userID)
}

type listFake struct {
	CreateFn          func(list *models.List) error
	UpdateFn          func(list *models.List) error
	DeleteFn          func(id uint) error
	UpdatePositionFn  func(boardPublicID string, position []string) error
	GetCardPositionFn func(listPublicID string) ([]uuid.UUID, error)
	FindByBoardIDFn   func(boardID string) ([]models.List, error)
	FindByPublicIDFn  func(publicID string) (*models.List, error)
	FindByIDFn        func(id uint) (*models.List, error)
}

func (f *listFake) Create(list *models.List) error {
	if f.CreateFn == nil {
		panic("listFake.Create called without a stub")
	}
	return f.CreateFn(list)
}

func (f *listFake) Update(list *models.List) error {
	if f.UpdateFn == nil {
		panic("listFake.Update called without a stub")
	}
	return f.UpdateFn(list)
}

func (f *listFake) Delete(id uint) error {
	if f.DeleteFn == nil {
		panic("listFake.Delete called without a stub")
	}
	return f.DeleteFn(id)
}

func (f *listFake) UpdatePosition(boardPublicID string, position []string) error {
	if f.UpdatePositionFn == nil {
		panic("listFake.UpdatePosition called without a stub")
	}
	return f.UpdatePositionFn(boardPublicID, position)
}

func (f *listFake) GetCardPosition(listPublicID string) ([]uuid.UUID, error) {
	if f.GetCardPositionFn == nil {
		panic("listFake.GetCardPosition called without a stub")
	}
	return f.GetCardPositionFn(listPublicID)
}

func (f *listFake) FindByBoardID(boardID string) ([]models.List, error) {
	if f.FindByBoardIDFn == nil {
		panic("listFake.FindByBoardID called without a stub")
	}
	return f.FindByBoardIDFn(boardID)
}

func (f *listFake) FindByPublicID(publicID string) (*models.List, error) {
	if f.FindByPublicIDFn == nil {
		panic("listFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *listFake) FindByID(id uint) (*models.List, error) {
	if f.FindByIDFn == nil {
		panic("listFake.FindByID called without a stub")
	}
	return f.FindByIDFn(id)
}

type boardFake struct {
	CreateFn                func(board *models.Board) error
	UpdateFn                func(board *models.Board) error
	DeleteFn                func(publicID string) error
	FindByPublicIDFn        func(publicID string) (*models.Board, error)
	AddMemberFn             func(boardID uint, userIDs []uint) error
	RemoveMemberFn          func(boardID uint, userIDs []uint) error
	FindAllByUserPaginateFn func(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
}

func (f *boardFake) Create(board *models.Board) error {
	if f.CreateFn == nil {
		panic("boardFake.Create called without a stub")
	}
	return f.CreateFn(board)
}

func (f *boardFake) Update(board *models.Board) error {
	if f.UpdateFn == nil {
		panic("boardFake.Update called without a stub")
	}
	return f.UpdateFn(board)
}

func (f *boardFake) Delete(publicID string) error {
	if f.DeleteFn == nil {
		panic("boardFake.Delete called without a stub")
	}
	return f.DeleteFn(publicID)
}

func (f *boardFake) FindByPublicID(publicID string) (*models.Board, error) {
	if f.FindByPublicIDFn == nil {
		panic("boardFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *boardFake) AddMember(boardID uint, userIDs []uint) error {
	if f.AddMemberFn == nil {
		panic("boardFake.AddMember called without a stub")
	}
	return f.AddMemberFn(boardID, userIDs)
}

func (f *boardFake) RemoveMember(boardID uint, userIDs []uint) error {
	if f.RemoveMemberFn == nil {
		panic("boardFake.RemoveMember called without a stub")
	}
	return f.RemoveMemberFn(boardID, userIDs)
}

func (f *boardFake) FindAllByUserPaginate(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	if f.FindAllByUserPaginateFn == nil {
		panic("boardFake.FindAllByUserPaginate called without a stub")
	}
	return f.FindAllByUserPaginateFn(userPublicID, filter, sort, limit, offset)
}

type commentFake struct {
	CreateFn         func(comment *models.Comment) error
	FindByCardIDFn   func(cardID int64) ([]models.Comment, error)
	FindByPublicIDFn func(publicID string) (*models.Comment, error)
	UpdateFn         func(comment *models.Comment) error
	DeleteFn         func(id uint) error
}

func (f *commentFake) Create(comment *models.Comment) error {
	if f.CreateFn == nil {
		panic("commentFake.Create called without a stub")
	}
	return f.CreateFn(comment)
}

func (f *commentFake) FindByCardID(cardID int64) ([]models.Comment, error) {
	if f.FindByCardIDFn == nil {
		panic("commentFake.FindByCardID called without a stub")
	}
	return f.FindByCardIDFn(cardID)
}

func (f *commentFake) FindByPublicID(publicID string) (*models.Comment, error) {
	if f.FindByPublicIDFn == nil {
		panic("commentFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *commentFake) Update(comment *models.Comment) error {
	if f.UpdateFn == nil {
		panic("commentFake.Update called without a stub")
	}
	return f.UpdateFn(comment)
}

func (f *commentFake) Delete(id uint) error {
	if f.DeleteFn == nil {
		panic("commentFake.Delete called without a stub")
	}
	return f.DeleteFn(id)
}

type labelFake struct {
	CreateFn         func(label *models.Label) error
	UpdateFn         func(label *models.Label) error
	DeleteFn         func(id uint) error
	FindByPublicIDFn func(publicID string) (*models.Label, error)
	GetAllLabelFn    func() ([]models.Label, error)
}

func (f *labelFake) Create(label *models.Label) error {
	if f.CreateFn == nil {
		panic("labelFake.Create called without a stub")
	}
	return f.CreateFn(label)
}

func (f *labelFake) Update(label *models.Label) error {
	if f.UpdateFn == nil {
		panic("labelFake.Update called without a stub")
	}
	return f.UpdateFn(label)
}

func (f *labelFake) Delete(id uint) error {
	if f.DeleteFn == nil {
		panic("labelFake.Delete called without a stub")
	}
	return f.DeleteFn(id)
}

func (f *labelFake) FindByPublicID(publicID string) (*models.Label, error) {
	if f.FindByPublicIDFn == nil {
		panic("labelFake.FindByPublicID called without a stub")
	}
	return f.FindByPublicIDFn(publicID)
}

func (f *labelFake) GetAllLabel() ([]models.Label, error) {
	if f.GetAllLabelFn == nil {
		panic("labelFake.GetAllLabel called without a stub")
	}
	return f.GetAllLabelFn()
}

type boardMemberFake struct {
	GetMembersFn func(boardPublicID string) ([]models.User, error)
}

func (f *boardMemberFake) GetMembers(boardPublicID string) ([]models.User, error) {
	if f.GetMembersFn == nil {
		panic("boardMemberFake.GetMembers called without a stub")
	}
	return f.GetMembersFn(boardPublicID)
}

type listPosFake struct {
	GetByBoardFn      func(boardPublicID string) (*models.ListPosition, error)
	CreateOrUpdateFn  func(boardPublicID string, listOrder []uuid.UUID) error
	GetListOrderFn    func(boardPublicID string) ([]uuid.UUID, error)
	UpdateListOrderFn func(position *models.ListPosition) error
}

func (f *listPosFake) GetByBoard(boardPublicID string) (*models.ListPosition, error) {
	if f.GetByBoardFn == nil {
		panic("listPosFake.GetByBoard called without a stub")
	}
	return f.GetByBoardFn(boardPublicID)
}

func (f *listPosFake) CreateOrUpdate(boardPublicID string, listOrder []uuid.UUID) error {
	if f.CreateOrUpdateFn == nil {
		panic("listPosFake.CreateOrUpdate called without a stub")
	}
	return f.CreateOrUpdateFn(boardPublicID, listOrder)
}

func (f *listPosFake) GetListOrder(boardPublicID string) ([]uuid.UUID, error) {
	if f.GetListOrderFn == nil {
		panic("listPosFake.GetListOrder called without a stub")
	}
	return f.GetListOrderFn(boardPublicID)
}

func (f *listPosFake) UpdateListOrder(position *models.ListPosition) error {
	if f.UpdateListOrderFn == nil {
		panic("listPosFake.UpdateListOrder called without a stub")
	}
	return f.UpdateListOrderFn(position)
}

// Fails here, naming the missing method, if an interface gains a method a fake lacks.
var (
	_ repositories.UserRepository         = (*userFake)(nil)
	_ repositories.CardRepository         = (*cardFake)(nil)
	_ repositories.ListRepository         = (*listFake)(nil)
	_ repositories.BoardRepository        = (*boardFake)(nil)
	_ repositories.CommentRepository      = (*commentFake)(nil)
	_ repositories.LabelRepository        = (*labelFake)(nil)
	_ repositories.BoardMemberRepository  = (*boardMemberFake)(nil)
	_ repositories.ListPositionRepository = (*listPosFake)(nil)
)
