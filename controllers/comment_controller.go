package controllers

import (
	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
)

type CommentController struct {
	service services.CommentService
	authz   services.AuthzService
}

func NewCommentController(s services.CommentService, authz services.AuthzService) *CommentController {
	return &CommentController{service: s, authz: authz}
}

func (c *CommentController) CreateComment(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")

	userPublicID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, userPublicID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		Message string `json:"message"`
	}
	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed Data", err.Error())
	}

	comment, err := c.service.Create(cardID, userPublicID, body.Message)
	if err != nil {
		return utils.BadRequest(ctx, "Failed create comment", err.Error())
	}
	return utils.Success(ctx, "Successfully created comment", comment)
}

func (c *CommentController) GetComments(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	comments, err := c.service.GetByCardID(cardID)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed get comments", err.Error())
	}
	return utils.Success(ctx, "Successfully get comments", comments)
}

func (c *CommentController) UpdateComment(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	commentID := ctx.Params("comment_id")

	requesterPublicID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, requesterPublicID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	var body struct {
		Message string `json:"message"`
	}
	if err := ctx.Bind().Body(&body); err != nil {
		return utils.BadRequest(ctx, "Failed Parsed Data", err.Error())
	}

	comment, err := c.service.Update(commentID, requesterPublicID, body.Message)
	if err != nil {
		return utils.BadRequest(ctx, "Failed update comment", err.Error())
	}
	return utils.Success(ctx, "Successfully updated comment", comment)
}

func (c *CommentController) DeleteComment(ctx fiber.Ctx) error {
	commentID := ctx.Params("comment_id")

	requesterPublicID, _, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}

	if err := c.service.Delete(commentID, requesterPublicID); err != nil {
		return utils.BadRequest(ctx, "Failed delete comment", err.Error())
	}
	return utils.Success(ctx, "Successfully deleted comment", commentID)
}