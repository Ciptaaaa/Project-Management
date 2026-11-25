package services

import (
	"errors"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/repositories"
	"github.com/google/uuid"
)

type BoardService interface {
	Create(board *models.Board) error
	Update(board *models.Board) error
	Delete(publicID string) error
	GetByPublicID(publicID string) (*models.Board, error)
	GetMembers(boardPublicID string) ([]models.UserResponse, error)
	AddMembers(boardPublicID string, userPublicIDS []string) error
	RemoveMembers(boardPublicID string, userPublicIDs []string) error
	GetAllByUserPaginate(userID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
}

type boardService struct {
	boardRepo repositories.BoardRepository
	userRepo repositories.UserRepository
	boardMemberRepo repositories.BoardMemberRepository
}

func NewBoardService(boardRepo repositories.BoardRepository,
	userRepo repositories.UserRepository, boardMemberRepo repositories.BoardMemberRepository) BoardService {
	return &boardService{boardRepo,userRepo,boardMemberRepo }
}

func (s *boardService) Create(board *models.Board) error {
	user, err:= s.userRepo.FindByPublicID(board.OwnerPublicID.String())
	if err != nil{
		return errors.New("owner not found")
	}
	board.PublicID = uuid.New()
	board.OwnerID = user.InternalID
	return s.boardRepo.Create(board)
}

func (s *boardService) Update(board *models.Board)error{
	return s.boardRepo.Update(board)
}

func (s *boardService) Delete(publicID string) error {
	if _, err := s.boardRepo.FindByPublicID(publicID); err != nil {
		return errors.New("board not found")
	}
	return s.boardRepo.Delete(publicID)
}

func (s *boardService) GetByPublicID( publicID string)(*models.Board, error){
	return s.boardRepo.FindByPublicID(publicID)
}

func (s *boardService) GetMembers(boardPublicID string) ([]models.UserResponse, error) {
	board, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return nil, errors.New("board not found")
	}
	members, err := s.boardMemberRepo.GetMembers(boardPublicID)
	if err != nil {
		return nil, err
	}

	seen := make(map[uuid.UUID]bool)
	result := make([]models.UserResponse, 0, len(members)+1)

	if owner, err := s.userRepo.FindByPublicID(board.OwnerPublicID.String()); err == nil {
		seen[owner.PublicID] = true
		result = append(result, models.UserResponse{
			PublicID:  owner.PublicID,
			Name:      owner.Name,
			Email:     owner.Email,
			Role:      owner.Role,
			CreatedAt: owner.CreatedAt,
			UpdatedAt: owner.UpdatedAt,
		})
	}

	for _, m := range members {
		if seen[m.PublicID] {
			continue
		}
		seen[m.PublicID] = true
		result = append(result, models.UserResponse{
			PublicID:  m.PublicID,
			Name:      m.Name,
			Email:     m.Email,
			Role:      m.Role,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return result, nil
}

func (s *boardService) AddMembers(boardPublicID string, userPublicIDS[]string)error{
	board,err := s.boardRepo.FindByPublicID(boardPublicID)
if err != nil{
	return errors.New("Board Not Found")
}


var userInternalIDs [] uint
for _,userPublicID := range userPublicIDS{
	user,err := s.userRepo.FindByPublicID(userPublicID)
	if err != nil {
		return errors.New("User Not Found:" + userPublicID)
	}
	userInternalIDs = append(userInternalIDs, uint(user.InternalID))
}

//Checked Members
existingMembers,err :=s.boardMemberRepo.GetMembers(string(board.PublicID.String()))
if err != nil {
	return err
}


//fast check using mapping
memberMap := make(map[uint]bool)
for _,member := range existingMembers{
	memberMap[uint(member.InternalID)] = true
}

var newMembersIDs  []uint 
for _, userID := range userInternalIDs {
	if !memberMap[userID]{
		newMembersIDs = append(newMembersIDs, userID)
	}
}
if len(newMembersIDs) == 0 {
	return nil
}

return s.boardRepo.AddMember(uint(board.InternalID), newMembersIDs)
}

func (s *boardService) RemoveMembers(boardPublicID string, userPublicIDs []string) error{
	board,err := s.boardRepo.FindByPublicID(boardPublicID)
if err != nil{
	return errors.New("Board Not Found")
}	

//validate member 
var userInternalIDs [] uint
for _,userPublicID := range userPublicIDs{
	user,err := s.userRepo.FindByPublicID(userPublicID)
	if err != nil {
		return errors.New("User Not Found:" + userPublicID)
	}
	userInternalIDs = append(userInternalIDs, uint(user.InternalID))
}
//checked member 
existingMembers,err :=s.boardMemberRepo.GetMembers(string(board.PublicID.String()))
if err != nil {
	return err
}


memberMap := make(map[uint]bool)
for _,member := range existingMembers{
	memberMap[uint(member.InternalID)] = true
}


var membersToRemove []uint
for _,userID := range userInternalIDs {

	if memberMap [userID]{
		membersToRemove = append(membersToRemove, userID)
	}
}
return s.boardRepo.RemoveMember(uint(board.InternalID), membersToRemove)
}

func (s *boardService) GetAllByUserPaginate(userID,filter,sort string, limit,offset int) ([]models.Board,int64,  error){
	return s.boardRepo.FindAllByUserPaginate(userID,filter,sort,limit,offset)
}