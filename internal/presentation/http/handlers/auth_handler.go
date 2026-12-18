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

// bind parses+validates a body, runs fn, and writes the envelope.
func bind[T any, R any](c *fiber.Ctx, status int, fn func(T) (R, error)) error {
	var req T
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := fn(req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, status, "Operation successful", res)
}

func (h *AuthHandler) Signup(c *fiber.Ctx) error {
	return bind(c, fiber.StatusCreated, func(r dto.SignupRequest) (*dto.SignupResponse, error) {
		return h.authService.Signup(c.Context(), r)
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.LoginRequest) (*dto.AuthResponse, error) {
		return h.authService.Login(c.Context(), r)
	})
}

func (h *AuthHandler) VerifyMFA(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.MFAVerifyRequest) (*dto.AuthResponse, error) {
		return h.authService.VerifyMFALogin(c.Context(), r)
	})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
		return h.authService.Refresh(c.Context(), r)
	})
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.TokenRequest) (*dto.MessageResponse, error) {
		return h.authService.VerifyEmail(c.Context(), r)
	})
}

func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.EmailRequest) (*dto.MessageResponse, error) {
		return h.authService.ResendVerification(c.Context(), r)
	})
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.EmailRequest) (*dto.MessageResponse, error) {
		return h.authService.ForgotPassword(c.Context(), r)
	})
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	return bind(c, fiber.StatusOK, func(r dto.ResetPasswordRequest) (*dto.MessageResponse, error) {
		return h.authService.ResetPassword(c.Context(), r)
	})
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

func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	if err := h.authService.LogoutAll(c.Context(), userID); err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "All sessions signed out", nil)
}
