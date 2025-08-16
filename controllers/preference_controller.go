package controllers

import (
	"go-preference/dtos"
	"go-preference/models"
	"go-preference/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

type PreferenceController interface {
	GetUserPreferences(ctx echo.Context) error
	UpdateUserPreferences(ctx echo.Context) error
	UpdateUserPreferencesStatus(ctx echo.Context) error
	TestTelegramIntegration(ctx echo.Context) error
}

type preferenceController struct {
	Svc services.PreferenceService
}

func NewPreferenceController(svc services.PreferenceService) PreferenceController {
	return &preferenceController{Svc: svc}
}

func (c *preferenceController) GetUserPreferences(ctx echo.Context) error {
	googleID := ctx.Get("google_id").(string)
	preferences, err := c.Svc.GetUserPreferences(googleID)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, dtos.Response{
			Data:    nil,
			Message: "Failed to get user preferences",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    preferences,
		Message: "User preferences retrieved successfully",
		Error:   nil,
	})
}

func (c *preferenceController) UpdateUserPreferences(ctx echo.Context) error {
	var req models.UserPreference
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Invalid request data",
			Error:   err.Error(),
		})
	}

	googleID := ctx.Get("google_id").(string)
	err := c.Svc.UpdateUserPreferences(googleID, req)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update user preferences",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "User preferences updated successfully",
		Error:   nil,
	})
}

func (c *preferenceController) UpdateUserPreferencesStatus(ctx echo.Context) error {
	var req struct {
		Status bool `json:"service_enabled"`
	}

	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Invalid request data",
			Error:   err.Error(),
		})
	}
	googleID := ctx.Get("google_id").(string)
	err := c.Svc.UpdateUserPreferencesStatus(googleID, req.Status)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update user preferences status",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "User preferences status updated successfully",
		Error:   nil,
	})
}

func (c *preferenceController) TestTelegramIntegration(ctx echo.Context) error {
	var req dtos.TestTelegramIntegration
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Invalid request data",
			Error:   err.Error(),
		})
	}

	err := c.Svc.TestTelegramIntegration(req)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to test Telegram integration",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Telegram integration test successful",
		Error:   nil,
	})
}
