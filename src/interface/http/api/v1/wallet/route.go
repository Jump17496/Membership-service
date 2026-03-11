package wallet

import (
	"github.com/gin-gonic/gin"
	controller "repo.blockfint.com/kbao/kbao-membership-service/controller/wallet"
)

const (
	ROUTE_GET  = "GET"
	ROUTE_POST = "POST"
)

var methodRoutes = map[string]map[string]gin.HandlerFunc{
	ROUTE_GET:  make(map[string]gin.HandlerFunc),
	ROUTE_POST: make(map[string]gin.HandlerFunc),
}

// AddRoute initializes wallet-related routes
// @Tags Wallet
// @Description Routes for wallet management
func AddRoute(router *gin.RouterGroup) {
	// Register routes directly
	router.GET("/wallet", controller.GetWallet)
	router.POST("/earn", controller.EarnPoint)
	router.POST("/burn", controller.BurnPoint)
	router.POST("/exchange", controller.ExchangePoint)
}
