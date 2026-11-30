package handlers

import (
	"strconv"

	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func authContext(c *fiber.Ctx) (uuid.UUID, string, bool) {
	id, ok := c.Locals("user_id").(uuid.UUID)
	if !ok || id == uuid.Nil {
		_ = response.Unauthorized(c, "Authentication required.")
		return uuid.Nil, "", false
	}
	role, _ := c.Locals("role").(string)
	return id, role, true
}

func parseBodyAndValidate(c *fiber.Ctx, dst interface{}) bool {
	if err := c.BodyParser(dst); err != nil {
		_ = response.BadRequest(c, "Invalid JSON request body.")
		return false
	}
	if err := utils.ValidateStruct(dst); err != nil {
		_ = response.HandleDomainError(c, err)
		return false
	}
	return true
}

func parseUintParam(c *fiber.Ctx, paramName string) (uint, bool) {
	raw := c.Params(paramName)
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || val == 0 {
		_ = response.BadRequest(c, "Invalid "+paramName+" parameter.")
		return 0, false
	}
	return uint(val), true
}

func parseUUIDParam(c *fiber.Ctx, paramName string) (uuid.UUID, bool) {
	raw := c.Params(paramName)
	id, err := uuid.Parse(raw)
	if err != nil {
		_ = response.BadRequest(c, "Invalid "+paramName+" parameter.")
		return uuid.Nil, false
	}
	return id, true
}
