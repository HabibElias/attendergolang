package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type ProfileHandler struct {
	profileService *services.ProfileService
}

func NewProfileHandler(profileService *services.ProfileService) *ProfileHandler {
	return &ProfileHandler{profileService: profileService}
}

func (h *ProfileHandler) GetProfile(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.profileService.GetProfile(c.Context(), userID)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *ProfileHandler) SetupOnboarding(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.SetupProfileRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.profileService.SetupOnboarding(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *ProfileHandler) UpdateProfile(c *fiber.Ctx) error {
	userID, _, ok := authContext(c)
	if !ok {
		return nil
	}
	var req dto.UpdateProfileRequest
	if !parseBodyAndValidate(c, &req) {
		return nil
	}
	res, err := h.profileService.UpdateProfile(c.Context(), userID, req)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}
