package response

import "github.com/gofiber/fiber/v2"

type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Code    string      `json:"code,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func JSON(c *fiber.Ctx, status int, payload interface{}) error {
	return c.Status(status).JSON(payload)
}

func OK(c *fiber.Ctx, payload interface{}) error {
	return Success(c, fiber.StatusOK, "Operation successful", payload)
}

func Created(c *fiber.Ctx, payload interface{}) error {
	return Success(c, fiber.StatusCreated, "Operation successful", payload)
}

func Success(c *fiber.Ctx, status int, msg string, payload interface{}) error {
	return JSON(c, status, SuccessResponse{Success: true, Message: msg, Data: payload})
}

func ErrorWithCode(c *fiber.Ctx, status int, code, msg string) error {
	return JSON(c, status, ErrorResponse{Success: false, Code: code, Message: msg})
}

func Validation(c *fiber.Ctx, msg string, errs interface{}) error {
	return JSON(c, fiber.StatusUnprocessableEntity, ErrorResponse{
		Success: false,
		Code:    "VALIDATION_FAILED",
		Message: msg,
		Errors:  errs,
	})
}

func BadRequest(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_JSON", msg)
}

func Unauthorized(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", msg)
}

func Forbidden(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusForbidden, "FORBIDDEN", msg)
}

func NotFound(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusNotFound, "NOT_FOUND", msg)
}

func Conflict(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusConflict, "CONFLICT", msg)
}

func Internal(c *fiber.Ctx, msg string) error {
	return ErrorWithCode(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", msg)
}
