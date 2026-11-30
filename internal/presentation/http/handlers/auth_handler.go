package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Signup(c *fiber.Ctx) error {
	var req dto.SignupRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.authService.Signup(c.Context(), req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, res)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.authService.Login(c.Context(), req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req dto.RefreshTokenRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.authService.Refresh(c.Context(), req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	if err := h.authService.Logout(c.Context(), userID); err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Logged out successfully", nil)
}
