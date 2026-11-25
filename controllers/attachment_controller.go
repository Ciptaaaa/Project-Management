package controllers

import (
	"path/filepath"
	"strings"

	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const maxAttachmentSize = 10 << 20 // 10 MB

var allowedAttachmentExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".txt":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".zip":  true,
}

type AttachmentController struct {
	service services.AttachmentService
	authz   services.AuthzService
}

func NewAttachmentController(s services.AttachmentService, authz services.AuthzService) *AttachmentController {
	return &AttachmentController{service: s, authz: authz}
}

func (c *AttachmentController) UploadAttachments(ctx fiber.Ctx) error {
	cardID := ctx.Params("id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}

	userPublicID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanAccessCard(cardID, userPublicID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return utils.BadRequest(ctx, "Failed to read uploaded file", err.Error())
	}
	if fileHeader.Size > maxAttachmentSize {
		return utils.BadRequest(ctx, "File too large", "maximum file size is 10MB")
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedAttachmentExts[ext] {
		return utils.BadRequest(ctx, "Invalid file type", "unsupported file extension")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return utils.BadRequest(ctx, "Failed to open uploaded file", err.Error())
	}
	defer file.Close()

	attachment, err := c.service.Create(cardID, userPublicID, file, fileHeader.Filename)
	if err != nil {
		return utils.BadRequest(ctx, "Failed to upload attachment", err.Error())
	}
	return utils.Success(ctx, "Successfully uploaded attachment", attachment)
}

func (c *AttachmentController) GetAttachments(ctx fiber.Ctx) error {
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

	attachments, err := c.service.GetByCardID(cardID)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed to get attachments", err.Error())
	}
	return utils.Success(ctx, "Successfully get attachments", attachments)
}

func (c *AttachmentController) DeleteAttachments(ctx fiber.Ctx) error {
	cardID := ctx.Params("card_id")
	attachmentID := ctx.Params("attachment_id")
	publicID, err := uuid.Parse(attachmentID)
	if err != nil {
		return utils.BadRequest(ctx, "Invalid attachment id", err.Error())
	}

	requesterID, requesterRole, err := extractRequester(ctx)
	if err != nil {
		return utils.Unauthorized(ctx, "Invalid Token Claims", err.Error())
	}
	if err := c.authz.CanDeleteAttachment(cardID, attachmentID, requesterID, requesterRole); err != nil {
		return respondAuthzError(ctx, err)
	}

	if err := c.service.DeleteByPublicID(publicID); err != nil {
		return utils.InternalServerError(ctx, "Failed to delete attachment", err.Error())
	}
	return utils.Success(ctx, "Successfully deleted attachment", attachmentID)
}