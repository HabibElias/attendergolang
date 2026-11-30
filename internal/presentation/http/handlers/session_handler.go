package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type SessionHandler struct {
	sessionService *services.SessionService
}

func NewSessionHandler(sessionService *services.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

func (h *SessionHandler) ListSessions(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	overview, err := h.sessionService.ListSessionsOverview(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, overview)
}

func (h *SessionHandler) GetSession(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	sessionID, valid := parseUintParam(c, "id")
	if !valid {
		return nil
	}
	detail, err := h.sessionService.GetSessionDetail(c.Context(), userID, role, sessionID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, detail)
}

func (h *SessionHandler) StartSession(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.StartSessionRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	sess, err := h.sessionService.StartSession(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, sess)
}

func (h *SessionHandler) RotateCode(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	classID, valid := parseUintParam(c, "classId")
	if !valid {
		return nil
	}
	sess, err := h.sessionService.RotateCode(c.Context(), userID, classID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, sess)
}

func (h *SessionHandler) CloseSession(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	classID, valid := parseUintParam(c, "classId")
	if !valid {
		return nil
	}
	sess, err := h.sessionService.CloseSession(c.Context(), userID, classID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, sess)
}
