package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
)

func WorkerHealthCheck(c *gin.Context) {
	contextLogger, _ := c.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call worker health check")

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
