package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"repo.blockfint.com/kbao/kbao-membership-service/controller/health"
	"repo.blockfint.com/kbao/kbao-membership-service/interface/http/api"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
	"repo.blockfint.com/kbao/kbao-membership-service/util/otel"
)

const (
	ROUTE_GET  = "GET"
	ROUTE_POST = "POST"
)

var HttpServer http.Server
var router *gin.Engine
var methodRoutes map[string]map[string]gin.HandlerFunc

func InitHttpServer() {
	// Config Port and Address
	httpPort := viper.GetString("Interface.Http.Port")
	logger.Logger.Infof("HTTP server is initialized")

	// Init Gin Server

	gin.SetMode(gin.ReleaseMode)
	router = gin.New()

	// Config Middleware
	router.Use(otel.Middleware())
	router.Use(SetUserId())
	router.Use(SetRequestId())
	router.Use(Logger())
	router.Use(gin.Recovery())
	router.Use(SetCors())

	// Config Path
	api.AddRoute(router)

	AddRoute(router)
	router.GET("/swagger/v1/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// Init Http Server
	HttpServer = http.Server{
		Addr:    ":" + httpPort,
		Handler: router,
	}

	// Start Server
	logger.Logger.Infof("Serving HTTP API at http://127.0.0.1:%s", httpPort)
	if err := HttpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Logger.Infof("HTTP server listen and serves failed")
	}

}

func ShutdownHttpServer() {
	logger.Logger.Infof("HTTP server is shutting down")
	if err := HttpServer.Shutdown(context.Background()); err != nil {
		logger.Logger.Infof("HTTP server shut down failed: %s", err)
		return
	}
	logger.Logger.Infof("HTTP server shut down completed")
}

func AddRoute(router *gin.Engine) {
	for method, routes := range methodRoutes {
		if method == ROUTE_GET {
			for routeName, routeFunc := range routes {
				router.GET(routeName, routeFunc)
			}
		} else if method == ROUTE_POST {
			for routeName, routeFunc := range routes {
				router.POST(routeName, routeFunc)
			}
		}
	}
}

func init() {
	methodRoutes = make(map[string]map[string]gin.HandlerFunc)
	methodRoutes[ROUTE_GET] = make(map[string]gin.HandlerFunc)
	methodRoutes[ROUTE_GET]["/ping"] = Ping
	methodRoutes[ROUTE_GET]["/version"] = Version
	methodRoutes[ROUTE_GET]["/heart-beat"] = HeartBeat
	methodRoutes[ROUTE_GET]["/health/workers"] = health.WorkerHealthCheck

	methodRoutes[ROUTE_POST] = make(map[string]gin.HandlerFunc)
}
