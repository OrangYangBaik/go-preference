package routes

import (
	"go-preference/controllers"

	"github.com/labstack/echo/v4"
)

func SetupPreferenceRoutes(g *echo.Group, preferenceController controllers.PreferenceController) {
	g.GET("/preferences", preferenceController.GetUserPreferences)
	g.POST("/preferences/update", preferenceController.UpdateUserPreferences)
	g.POST("/preferences/status", preferenceController.UpdateUserPreferencesStatus)
	g.POST("/telegram/test", preferenceController.TestTelegramIntegration)
}
