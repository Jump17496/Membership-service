package v1

import (
	"github.com/gin-gonic/gin"
	walletRoute "repo.blockfint.com/kbao/kbao-membership-service/interface/http/api/v1/wallet"
)

const (
	ROUTE_POST = "POST"
)

var methodRoutes = map[string]map[string]gin.HandlerFunc{
	ROUTE_POST: make(map[string]gin.HandlerFunc),
}

func AddRoute(router *gin.RouterGroup) {
	v1Router := router.Group("/v1")
	walletRoute.AddRoute(v1Router)

	for method, routes := range methodRoutes {
		if method == ROUTE_POST {
			for routeName, routeFunc := range routes {
				v1Router.POST(routeName, routeFunc)
			}
		}
	}
	v1Router.GET("/healthz", Healthz)
	v1Router.GET("/healthz/diagnostic", HealthzDiagnostic)
}
