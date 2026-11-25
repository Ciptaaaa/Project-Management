package controllers

import (
	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type ChecklistController struct {
	service services.ChecklistService
	authz   services.AuthzService
}

func NewChecklistController(s services.ChecklistService, authz services.AuthzService) *ChecklistController {
	return &ChecklistController{service: s, authz: authz}
}

func (c *ChecklistController) CreateChecklist(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		Title    string `json:"title"`
		Position int    `json:"position"`
	}
	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed Data", err.Error())
	}

	item, err := c.service.Create(cardID, body.Title, body.Position)
	if err != nil {
		return utils.BadRequest(ctx, "Failed create checklist item", err.Error())
	}
	return utils.Success(ctx, "Successfully created checklist item", item)
}

func (c *ChecklistController) GetChecklists(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	items, err := c.service.GetByCardID(cardID)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed get checklist items", err.Error())
	}
	return utils.Success(ctx, "Successfully get checklist items", items)
}

func (c *ChecklistController) UpdateChecklist(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	checklistID := ctx.Params("checklist_id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}
	if _, err := uuid.Parse(checklistID); err != nil {
		return utils.BadRequest(ctx, "Invalid checklist id", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		Title    *string `json:"title"`
		IsDone   *bool   `json:"is_done"`
		Position *int    `json:"position"`
	}
	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed Data", err.Error())
	}

	item, err := c.service.Update(cardID, checklistID, body.Title, body.IsDone, body.Position)
	if err != nil {
		return utils.BadRequest(ctx, "Failed update checklist item", err.Error())
	}
	return utils.Success(ctx, "Successfully updated checklist item", item)
}

func (c *ChecklistController) DeleteChecklist(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	checklistID := ctx.Params("checklist_id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}
	if _, err := uuid.Parse(checklistID); err != nil {
		return utils.BadRequest(ctx, "Invalid checklist id", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	if err := c.service.Delete(cardID, checklistID); err != nil {
		return utils.BadRequest(ctx, "Failed delete checklist item", err.Error())
	}
	return utils.Success(ctx, "Successfully deleted checklist item", checklistID)
}
