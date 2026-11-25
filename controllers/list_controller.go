package controllers

import (
	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type ListController struct {
	service services.ListService
	authz   services.AuthzService
}

func NewListController(s services.ListService, authz services.AuthzService) *ListController {
	return &ListController{service: s, authz: authz}
}

func (c *ListController) CreateList(ctx fiber.Ctx) error {
	list := new(models.List)
	if err := ctx.Bind().Body(list); err != nil {
		return utils.BadRequest(ctx, "Failed Bind data ", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessBoard(list.BoardPublicID.String(), requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	if err := c.service.Create(list); err != nil {
		return utils.BadRequest(ctx, "Failed Create List", err.Error())
	}
	return utils.Success(ctx, "Successfully Created List!", list)
}

func (c *ListController) UpdateList(ctx fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "ID not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessList(publicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	list := new(models.List)
	if err := ctx.Bind().Body(list); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed Data", err.Error())
	}

	existingList, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "List not found!", err.Error())
	}

	list.InternalID = existingList.InternalID
	list.PublicID = existingList.PublicID

	if err := c.service.Update(list); err != nil {
		return utils.BadRequest(ctx, "Failed List Update", err.Error())
	}

	updatedList, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Notfound List", err.Error())
	}
	return utils.Success(ctx, "Successfully Updated List", updatedList)
}

func (c *ListController) GetListOnBoard(ctx fiber.Ctx) error {
	boardPublicID := ctx.Params("board_id")
	if _, err := uuid.Parse(boardPublicID); err != nil {
		return utils.BadRequest(ctx, "ID not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessBoard(boardPublicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	lists, err := c.service.GetByBoardID(boardPublicID)
	if err != nil {
		return utils.NotFound(ctx, "Failed get data!", err.Error())
	}
	return utils.Success(ctx, "Successfully Get Data", lists)
}

func (c *ListController) DeleteList(ctx fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "ID not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessList(publicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	list, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "List not foun!", err.Error())
	}

	if err := c.service.Delete(uint(list.InternalID)); err != nil {
		return utils.InternalServerError(ctx, "Failed Remove list", err.Error())
	}
	return utils.Success(ctx, "Succesfully Delete List", publicID)
}

func (c *ListController) UpdateListPosition(ctx fiber.Ctx) error {
	boardID := ctx.Params("board_id")
	if _, err := uuid.Parse(boardID); err != nil {
		return utils.BadRequest(ctx, "ID not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessBoard(boardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}
	var positionUUID []uuid.UUID
	if err := ctx.Bind().Body(&positionUUID); err != nil{
		var positionString []string
		if err := ctx.Bind().Body(&positionString); err != nil{
			return utils.BadRequest(ctx,"Invalid Position Format",err.Error())
		}
		for _,s := range positionString{
			u, err := uuid.Parse(s)
			if err != nil{
				return utils.BadRequest(ctx,"Invalid Position Format",err.Error())
			}
			positionUUID= append(positionUUID, u)
		}
	}

if err :=c.service.UpdatePositions(boardID,positionUUID); err !=nil{
	return utils.InternalServerError(ctx, "Failed Update List",err.Error())
}	
return utils.Success(ctx,"Position List Updated",nil)
}