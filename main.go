// Command portfolio serves the portfolio website.
package main

import (
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"portfolio/internal/handlers"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.Static("/static", "web/static")

	contentPath := os.Getenv("CONTENT_FILE")
	if contentPath == "" {
		contentPath = "relavant_links.json"
	}
	e.GET("/", handlers.Home(contentPath))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
