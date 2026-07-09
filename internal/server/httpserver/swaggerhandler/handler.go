package swaggerhandler

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

const openAPIPath = "docs/openapi.yaml"

type Handler struct{}

func New() Handler {
	return Handler{}
}

func EnabledFromEnv() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("SWAGGER_ENABLED")))
	return value != "false" && value != "0" && value != "no" && value != "off"
}

func (h Handler) SetRoutes(e *echo.Echo) {
	e.GET("/swagger", h.ServeUI)
	e.GET("/swagger/", h.ServeUI)
	e.GET("/swagger/openapi.yaml", h.ServeOpenAPI)
}

func (h Handler) ServeUI(c echo.Context) error {
	return c.HTML(http.StatusOK, swaggerHTML)
}

func (h Handler) ServeOpenAPI(c echo.Context) error {
	data, err := os.ReadFile(openAPIPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c.JSON(http.StatusNotFound, map[string]any{
				"success": false,
				"error": map[string]string{
					"code":    "OPENAPI_NOT_FOUND",
					"message": "OpenAPI spec file not found",
					"path":    openAPIPath,
				},
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]any{
			"success": false,
			"error": map[string]string{
				"code":    "OPENAPI_READ_ERROR",
				"message": "failed to read OpenAPI spec file",
			},
		})
	}

	return c.Blob(http.StatusOK, "application/yaml; charset=utf-8", data)
}

const swaggerHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Go RBAC API - Swagger UI</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist/swagger-ui.css">
  <style>
    body {
      margin: 0;
      background: #fafafa;
    }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist/swagger-ui-bundle.js"></script>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist/swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "/swagger/openapi.yaml",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout"
      });
    };
  </script>
</body>
</html>`
