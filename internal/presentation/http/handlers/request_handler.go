package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type RequestHandler struct {
	requestService *services.RequestService
}

func NewRequestHandler(requestService *services.RequestService) *RequestHandler {
	return &RequestHandler{requestService: requestService}
}

func (h *RequestHandler) ListRequests(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	items, err := h.requestService.ListRequests(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, items)
}

func (h *RequestHandler) CreateRequest(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.CreateExcuseRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	created, err := h.requestService.CreateRequest(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, created)
}

func (h *RequestHandler) ReviewRequest(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	requestID, valid := parseUUIDParam(c, "id")
	if !valid {
		return nil
	}
	var req dto.ReviewExcuseRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	updated, err := h.requestService.ReviewRequest(c.Context(), userID, requestID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, updated)
}
