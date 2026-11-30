package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type ClassHandler struct {
	classService *services.ClassService
}

func NewClassHandler(classService *services.ClassService) *ClassHandler {
	return &ClassHandler{classService: classService}
}

func (h *ClassHandler) ListClasses(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	items, err := h.classService.ListClasses(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, items)
}

func (h *ClassHandler) GetClass(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	classID, valid := parseUintParam(c, "id")
	if !valid {
		return nil
	}
	item, err := h.classService.GetClass(c.Context(), userID, role, classID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, item)
}

func (h *ClassHandler) CreateClass(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.CreateClassRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	item, err := h.classService.CreateClass(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, item)
}

func (h *ClassHandler) UpdateClass(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	classID, valid := parseUintParam(c, "id")
	if !valid {
		return nil
	}
	var req dto.UpdateClassRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	item, err := h.classService.UpdateClass(c.Context(), userID, classID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, item)
}

func (h *ClassHandler) DeleteClass(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	classID, valid := parseUintParam(c, "id")
	if !valid {
		return nil
	}
	if err := h.classService.DeleteClass(c.Context(), userID, classID); err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Classroom deleted", nil)
}

func (h *ClassHandler) JoinClass(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.JoinClassRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	item, err := h.classService.JoinClassByCode(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, item)
}

func (h *ClassHandler) ListDirectory(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	items, err := h.classService.ListDirectory(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, items)
}

func (h *ClassHandler) LookupStudents(c *fiber.Ctx) error {
	_, role, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.LookupStudentsRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.classService.LookupStudentsByEmails(c.Context(), role, req.Emails)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *ClassHandler) EnrollSingleStudent(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.EnrollSingleStudentRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.classService.EnrollSingleStudent(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, res)
}

func (h *ClassHandler) BulkEnrollStudents(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.BulkStudentsRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.classService.BulkEnrollStudents(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, res)
}

func (h *ClassHandler) DiscoverClasses(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	items, err := h.classService.DiscoverClasses(c.Context(), userID, c.Query("q"))
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, items)
}

func (h *ClassHandler) RequestJoinClass(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.CreateJoinRequestInput
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.classService.RequestJoinClass(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.Created(c, res)
}

func (h *ClassHandler) ListJoinRequests(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	items, err := h.classService.ListJoinRequests(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, items)
}

func (h *ClassHandler) ReviewJoinRequest(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	reqID, valid := parseUUIDParam(c, "id")
	if !valid {
		return nil
	}
	var req dto.ReviewJoinRequestInput
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.classService.ReviewJoinRequest(c.Context(), userID, reqID, req.Decision)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}
