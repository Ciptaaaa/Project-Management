package controllers

import (
	"time"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type CardController struct {
	service services.CardService
	authz   services.AuthzService
}

func NewCardController(s services.CardService, authz services.AuthzService) *CardController {
	return &CardController{service: s, authz: authz}
}

func (c *CardController) CreateCard(ctx fiber.Ctx) error {
	type CreateCardRequest struct {
		ListPublicID string    `json:"list_id"`
		Title        string    `json:"title"`
		Description  string    `json:"description"`
		DueDate      time.Time `json:"due_date"`
		Position     int       `json:"position"`
	}

	var req CreateCardRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return utils.BadRequest(ctx, "Failed Get data", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessList(req.ListPublicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	card := &models.Card{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     &req.DueDate,
		Position:    req.Position,
	}

	if err := c.service.Create(card, req.ListPublicID); err != nil {
		return utils.InternalServerError(ctx, "Failed created card", err.Error())
	}
	return utils.Success(ctx, "Successfully created card", card)
}

func (c *CardController) UpdateCard(ctx fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}

	type updateCardRequest struct {
		ListPublicID string     `json:"list_id"`
		Title        string     `json:"title"`
		Description  string     `json:"description"`
		DueDate      *time.Time `json:"due_date"`
		Position     int        `json:"position"`
	}

	var req updateCardRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed data", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(publicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}
	if req.ListPublicID != "" {
		if err := c.authz.CanAccessList(req.ListPublicID, requesterID, requesterRole); err != nil {
			return respondAuthzError(ctx, err)
		}
	}

	card := &models.Card{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate,
		Position:    req.Position,
		PublicID:    uuid.MustParse(publicID),
	}

	if err := c.service.Update(card, req.ListPublicID); err != nil {
		return utils.InternalServerError(ctx, "Failed update data", err.Error())
	}
	return utils.Success(ctx, "Successfully updated data", card)
}

func (c *CardController) DeleteCard(ctx fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(publicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	card, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Card not found", err.Error())
	}

	if err := c.service.Delete(uint(card.InternalID)); err != nil {
		return utils.BadRequest(ctx, "Failed delete data", err.Error())
	}
	return utils.Success(ctx, "Successfully delete card", publicID)
}

func (c *CardController) GetListCard(ctx fiber.Ctx) error {
	listID := ctx.Params("list_id")
	if _, err := uuid.Parse(listID); err != nil {
		return utils.BadRequest(ctx, "Id list not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessList(listID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	cards, err := c.service.GetByListID(listID)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed get data", err.Error())
	}
	return utils.Success(ctx, "Successfully Get list card", cards)
}

func (c *CardController) GetCardDetail(ctx fiber.Ctx) error {
	cardPublicID := ctx.Params("id")
	if _, err := uuid.Parse(cardPublicID); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardPublicID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	card, err := c.service.GetByPublicID(cardPublicID)
	if err != nil {
		return utils.NotFound(ctx, "Card not found", err.Error())
	}
	return utils.Success(ctx, "Successfully get Card", card)
}

func (c *CardController) AddCardLabel(ctx fiber.Ctx) error {
	cardId := ctx.Params("id")

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardId, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		LabelID string `json:"label_id"`
	}

	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}
	if err := c.service.AddLabel(cardId, body.LabelID); err != nil {
		return utils.BadRequest(ctx, "Failed added data table", err.Error())
	}
	return utils.Success(ctx, "Successfully added data table", nil)
}

func (c *CardController) RemoveCardLabel(ctx fiber.Ctx) error {
	cardId := ctx.Params("id")

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardId, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		LabelID string `json:"label_id"`
	}

	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}
	if err := c.service.RemoveLabel(cardId, body.LabelID); err != nil {
		return utils.BadRequest(ctx, "Failed delete label", err.Error())
	}
	return utils.Success(ctx, "Successfully delete label", nil)
}

func (c *CardController) UpdatePosition(ctx fiber.Ctx) error {
	listID := ctx.Params("list_id")
	if _, err := uuid.Parse(listID); err != nil {
		return utils.BadRequest(ctx, "Id list not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessList(listID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var req struct {
		Positions []string `json:"positions"`
	}
	if err := ctx.Bind().Body(&req); err != nil {
		return utils.BadRequest(ctx, "Failed parse data", err.Error())
	}
	for _, id := range req.Positions {
		if _, err := uuid.Parse(id); err != nil {
			return utils.BadRequest(ctx, "Invalid card id in positions", err.Error())
		}
	}

	if err := c.service.UpdatePositions(listID, req.Positions); err != nil {
		return utils.InternalServerError(ctx, "Failed update card position", err.Error())
	}
	return utils.Success(ctx, "Successfully updated card position", nil)
}

func (c *CardController) AssignCardUser(ctx fiber.Ctx) error {
	cardId := ctx.Params("id")

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardId, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		UserID string `json:"user_id"`
	}

	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}
	if err := c.service.AssignUser(cardId, body.UserID); err != nil {
		return utils.BadRequest(ctx, "Failed assign user", err.Error())
	}
	return utils.Success(ctx, "Successfully assigned user", nil)
}

func (c *CardController) UnassignCardUser(ctx fiber.Ctx) error {
	cardId := ctx.Params("id")

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardId, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		UserID string `json:"user_id"`
	}

	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Id not valid", err.Error())
	}
	if err := c.service.UnassignUser(cardId, body.UserID); err != nil {
		return utils.BadRequest(ctx, "Failed unassign user", err.Error())
	}
	return utils.Success(ctx, "Successfully unassigned user", nil)
}

func (c *CardController) SearchBoardCards(ctx fiber.Ctx) error {
	boardID := ctx.Params("board_id")
	if _, err := uuid.Parse(boardID); err != nil {
		return utils.BadRequest(ctx, "Board ID not valid", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid token claims", err.Error())
	}
	if err := c.authz.CanAccessBoard(boardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	q := ctx.Query("q", "")
	labelID := ctx.Query("label_id", "")
	assigneeID := ctx.Query("assignee_id", "")
	due := ctx.Query("due", "")

	cards, err := c.service.SearchByBoard(boardID, q, labelID, assigneeID, due)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed search cards", err.Error())
	}
	return utils.Success(ctx, "Successfully search cards", cards)
}