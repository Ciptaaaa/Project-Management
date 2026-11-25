package controllers

import (
	"errors"

	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func extractRequester(ctx fiber.Ctx) (publicID, role string, err error) {
	claims, ok := ctx.Locals("user").(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("claims missing")
	}
	publicID, ok = claims["public_id"].(string)
	if !ok || publicID == "" {
		return "", "", errors.New("public_id claim missing")
	}
	role, _ = claims["role"].(string)
	return publicID, role, nil
}

func respondAuthzError(ctx fiber.Ctx, err error) error {
	if errors.Is(err, services.ErrNotFound) {
		return utils.NotFound(ctx, "Resource not found", err.Error())
	}
	if errors.Is(err, services.ErrForbidden) {
		return utils.Forbidden(ctx, "Forbidden", err.Error())
	}
	return utils.InternalServerError(ctx, "Authorization check failed", err.Error())
}
