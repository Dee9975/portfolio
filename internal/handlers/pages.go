// Package handlers holds the HTTP handlers for the site's pages.
package handlers

import (
	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"

	"portfolio/internal/content"
	"portfolio/internal/views"
)

// render writes only the page fragment for htmx requests,
// and the full layout-wrapped page for normal requests.
func render(c echo.Context, title string, page templ.Component) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	// Vary so caches don't serve a fragment for a full-page request.
	c.Response().Header().Add("Vary", "HX-Request")

	h := c.Request().Header
	// History restore after a cache miss needs the full page.
	if h.Get("HX-Request") == "true" && h.Get("HX-History-Restore-Request") != "true" {
		return page.Render(c.Request().Context(), c.Response())
	}
	return views.Layout(title, page).Render(c.Request().Context(), c.Response())
}

// Home reads the content file on every request so edits show up without a restart.
func Home(contentPath string) echo.HandlerFunc {
	return func(c echo.Context) error {
		profile, err := content.Load(contentPath)
		if err != nil {
			return err
		}
		return render(c, profile.Name, views.Home(profile))
	}
}
