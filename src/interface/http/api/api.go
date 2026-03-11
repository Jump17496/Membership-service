package api

import (
	"github.com/gin-gonic/gin"
	"repo.blockfint.com/kbao/kbao-membership-service/interface/http/api/v1"
)

func AddRoute(router *gin.Engine) {
	apiRouter := router.Group("/api")
	v1.AddRoute(apiRouter)
}
