package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
)

func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func Version(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version": global_variable.VERSION,
	})
}

func HeartBeat(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
