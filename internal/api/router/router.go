package router

import (
	"imsdemo/internal/platform/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Db *database.Manager
}

func SetupRouter(deps *Dependencies) *gin.Engine {
	r := gin.New()

	r.GET("/health", health())

	r.GET("/ready", ready(deps))

	r.GET("/ping", ping())

	return r
}

func ready(deps *Dependencies) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if deps == nil {

		}
	}
}

func health() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "healthy"})
	}
}

func ping() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "pong"})
	}
}
