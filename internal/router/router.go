package router

import "github.com/gin-gonic/gin"

func NewRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	return r
}
