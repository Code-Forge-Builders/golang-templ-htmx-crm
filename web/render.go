package web

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

func Render(c *gin.Context, component templ.Component) {
	c.Status(http.StatusOK)
	c.Header("Content-Type", "text/html")

	component.Render(c.Request.Context(), c.Writer)
}
