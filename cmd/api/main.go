package main

import (
	"net/http"

	"github.com/DiilaNa/CMS-Backend-Go/config"
	"github.com/DiilaNa/CMS-Backend-Go/internal/database"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main(){

	cfg := config.LoadConfig()

	db := database.ConnectMySQL(cfg)
	_= db
	e := echo.New()

	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	e.GET("/api/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "ok",
			"message": "Back end is live",
		})
	})

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}