package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type AttendanceHandler struct {
	sessionService *services.SessionService
}

func NewAttendanceHandler(sessionService *services.SessionService) *AttendanceHandler {
	return &AttendanceHandler{sessionService: sessionService}
}

func (h *AttendanceHandler) SubmitCheckIn(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.CheckInRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	receipt, err := h.sessionService.SubmitCheckIn(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, receipt)
}

func (h *AttendanceHandler) ListReceipts(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	receipts, err := h.sessionService.ListStudentReceipts(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, receipts)
}

func (h *AttendanceHandler) GetSessionRoster(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	sessionID, valid := parseUintParam(c, "sessionId")
	if !valid {
		return nil
	}
	roster, err := h.sessionService.GetSessionRoster(c.Context(), userID, sessionID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, roster)
}

func (h *AttendanceHandler) OverrideRosterStatus(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	sessionID, validSession := parseUintParam(c, "sessionId")
	if !validSession {
		return nil
	}
	studentID, validStudent := parseUUIDParam(c, "studentId")
	if !validStudent {
		return nil
	}
	var req dto.OverrideStatusRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	if err := h.sessionService.OverrideRosterStatus(c.Context(), userID, sessionID, studentID, req.Status); err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Roster status updated", nil)
}
