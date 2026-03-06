package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type IAuthHandler interface {
	RegisterRoutes(r *gin.Engine)
	RenderLoginPage(c *gin.Context)
	RenderRegisterPage(c *gin.Context)
	HandleLogin(c *gin.Context)
	HandleLogout(c *gin.Context)
	HandleRegister(c *gin.Context)
}

type AuthHandler struct {
	authService IAuthService
}

func NewAuthHandler(authService IAuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/login", h.RenderLoginPage)
	r.POST("/login", h.Login)
}

func (h *AuthHandler) RenderLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.templ", gin.H{})
}

func (h *AuthHandler) RenderRegisterPage(c *gin.Context) {
}

func (h *AuthHandler) Login(c *gin.Context) {
	var loginDto LoginDto
	if err := c.ShouldBindJSON(&loginDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.authService.Authenticate(loginDto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("token", token.Token, int(token.ExpiresAt.Unix()), "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
}

func (h *AuthHandler) Logout(c *gin.Context) {

}

func (h *AuthHandler) Register(c *gin.Context) {

}
