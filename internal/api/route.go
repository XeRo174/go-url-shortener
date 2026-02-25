package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoute(engine *gin.Engine, db *gorm.DB, codeLength int, serverName string) {
	apiPrefix := "/api"
	apiGroup := engine.Group(apiPrefix)
	urlGroup := engine.Group("")

	handler := NewHandler(db, serverName, codeLength)

	apiGroup.POST("/shorten", handler.CreateShortenUrl)
	apiGroup.GET("/stats/:short_code", handler.Stats)
	urlGroup.GET("/:short_code", handler.Redirect)

}
