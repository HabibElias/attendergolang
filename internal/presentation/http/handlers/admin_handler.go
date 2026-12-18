package handlers

import (
	"strconv"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

// AdminHandler exposes security administration endpoints (admin role only).
type AdminHandler struct {
	admin   *services.AdminService
	audit   *services.AuditService
	backups *services.BackupService
}

func NewAdminHandler(admin *services.AdminService, audit *services.AuditService, backups *services.BackupService) *AdminHandler {
	return &AdminHandler{admin: admin, audit: audit, backups: backups}
}

func reply[R any](c *fiber.Ctx, res R, err error) error {
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	res, err := h.admin.ListUsers(c.Context(), repositories.UserFilter{Query: c.Query("q"), Role: c.Query("role")})
	return reply(c, res, err)
}

func (h *AdminHandler) UnlockUser(c *fiber.Ctx) error {
	adminID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return nil
	}
	return reply(c, fiber.Map{"unlocked": true}, h.admin.UnlockUser(c.Context(), adminID, id))
}

func (h *AdminHandler) SetUserStatus(c *fiber.Ctx) error {
	adminID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return nil
	}
	return bind(c, fiber.StatusOK, func(r dto.DisableUserInput) (fiber.Map, error) {
		return fiber.Map{"disabled": r.Disabled}, h.admin.SetUserDisabled(c.Context(), adminID, id, r)
	})
}

func (h *AdminHandler) Roles(c *fiber.Ctx) error {
	return response.OK(c, h.admin.RoleMatrix())
}

func (h *AdminHandler) RoleRequests(c *fiber.Ctx) error {
	res, err := h.admin.ListRoleRequests(c.Context(), c.Query("status"))
	return reply(c, res, err)
}

func (h *AdminHandler) ReviewRoleRequest(c *fiber.Ctx) error {
	adminID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return nil
	}
	return bind(c, fiber.StatusOK, func(r dto.RoleReviewInput) (*dto.RoleRequestDTO, error) {
		return h.admin.ReviewRoleRequest(c.Context(), adminID, id, r)
	})
}

func (h *AdminHandler) AccessReview(c *fiber.Ctx) error {
	res, err := h.admin.AccessReviewReport(c.Context())
	return reply(c, res, err)
}

func (h *AdminHandler) CompleteAccessReview(c *fiber.Ctx) error {
	adminID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	return bind(c, fiber.StatusCreated, func(r dto.AccessReviewInput) (interface{}, error) {
		return h.admin.CompleteAccessReview(c.Context(), adminID, r)
	})
}

func (h *AdminHandler) AuditLogs(c *fiber.Ctx) error {
	before, _ := strconv.ParseUint(c.Query("before"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit"))
	res, err := h.audit.List(c.Context(), repositories.AuditFilter{Category: c.Query("category"), Actor: c.Query("actor"),
		Outcome: c.Query("outcome"), Limit: limit, BeforeID: uint(before)})
	return reply(c, res, err)
}

func (h *AdminHandler) VerifyAudit(c *fiber.Ctx) error {
	res, err := h.audit.VerifyChain(c.Context())
	return reply(c, res, err)
}

func (h *AdminHandler) Alerts(c *fiber.Ctx) error {
	res, err := h.admin.ListAlerts(c.Context(), c.Query("status"))
	return reply(c, res, err)
}

func (h *AdminHandler) AckAlert(c *fiber.Ctx) error {
	adminID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return nil
	}
	return reply(c, fiber.Map{"acknowledged": true}, h.admin.AckAlert(c.Context(), adminID, id))
}

func (h *AdminHandler) Backups(c *fiber.Ctx) error {
	res, err := h.backups.List()
	return reply(c, res, err)
}

func (h *AdminHandler) CreateBackup(c *fiber.Ctx) error {
	res, err := h.backups.Create(c.Context(), "manual")
	return reply(c, res, err)
}

func (h *AdminHandler) VerifyBackup(c *fiber.Ctx) error {
	res, err := h.backups.TestRestore(c.Context(), c.Params("name"))
	return reply(c, res, err)
}

// Overview aggregates the admin landing page in one call.
func (h *AdminHandler) Overview(c *fiber.Ctx) error {
	ctx := c.Context()
	alerts, err := h.admin.ListAlerts(ctx, "open")
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	pending, _ := h.admin.ListRoleRequests(ctx, "pending")
	review, _ := h.admin.AccessReviewReport(ctx)
	backups, _ := h.backups.List()
	integrity, _ := h.audit.VerifyChain(ctx)
	return response.OK(c, fiber.Map{"openAlerts": alerts, "pendingRoleRequests": pending, "accessReview": review,
		"backups": backups, "auditIntegrity": integrity})
}
