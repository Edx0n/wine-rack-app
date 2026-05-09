package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/wine-rack-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handlers.NewWineHandler()

	e.GET("/wines", h.List)
	e.POST("/wines", h.Create)
	e.GET("/wines/:id", h.Get)
	e.PUT("/wines/:id", h.Update)
	e.DELETE("/wines/:id", h.Delete)
	e.GET("/stats", h.GetStats)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	e.Logger.Fatal(e.Start(":" + port))
}