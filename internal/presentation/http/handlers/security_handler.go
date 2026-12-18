package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// SecurityHandler serves account self-service: password, MFA, sessions, roles.
type SecurityHandler struct {
	auth  *services.AuthService
	admin *services.AdminService
}

func NewSecurityHandler(auth *services.AuthService, admin *services.AdminService) *SecurityHandler {
	return &SecurityHandler{auth: auth, admin: admin}
}

// withUser binds a body and passes the authenticated user ID.
func withUser[T any, R any](c *fiber.Ctx, fn func(uuid.UUID, T) (R, error)) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	return bind(c, fiber.StatusOK, func(r T) (R, error) { return fn(userID, r) })
}

func (h *SecurityHandler) Status(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.auth.SecurityStatus(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *SecurityHandler) ChangePassword(c *fiber.Ctx) error {
	return withUser(c, func(id uuid.UUID, r dto.ChangePasswordRequest) (*dto.MessageResponse, error) {
		return h.auth.ChangePassword(c.Context(), id, r)
	})
}

func (h *SecurityHandler) BeginMFA(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.auth.BeginMFASetup(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *SecurityHandler) ConfirmMFA(c *fiber.Ctx) error {
	return withUser(c, func(id uuid.UUID, r dto.MFACodeRequest) (*dto.BackupCodesResponse, error) {
		return h.auth.ConfirmMFASetup(c.Context(), id, r)
	})
}

func (h *SecurityHandler) RegenerateCodes(c *fiber.Ctx) error {
	return withUser(c, func(id uuid.UUID, r dto.MFACodeRequest) (*dto.BackupCodesResponse, error) {
		return h.auth.RegenerateBackupCodes(c.Context(), id, r)
	})
}

func (h *SecurityHandler) DisableMFA(c *fiber.Ctx) error {
	return withUser(c, func(id uuid.UUID, r dto.MFADisableRequest) (*dto.MessageResponse, error) {
		return h.auth.DisableMFA(c.Context(), id, r)
	})
}

func (h *SecurityHandler) Sessions(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.auth.ListSessions(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *SecurityHandler) RevokeSession(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return nil
	}
	if err := h.auth.RevokeSession(c.Context(), userID, id); err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Session revoked", nil)
}

func (h *SecurityHandler) RequestRole(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	return bind(c, fiber.StatusCreated, func(r dto.RoleChangeRequestInput) (*dto.RoleRequestDTO, error) {
		return h.admin.RequestRoleChange(c.Context(), userID, r)
	})
}

func (h *SecurityHandler) MyRoleRequests(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.admin.MyRoleRequests(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}
