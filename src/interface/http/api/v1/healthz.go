package v1

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"repo.blockfint.com/kbao/kbao-membership-service/database/postgresql"
	"repo.blockfint.com/kbao/kbao-membership-service/database/redis"
	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
)

func Healthz(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call healthz")

	context.Writer.WriteHeader(http.StatusOK)
}

type DiagnosticResponse struct {
	ResponseCode    string                      `json:"response_code"`
	ResponseMessage string                      `json:"response_message"`
	Dependencies    map[string]DependencyStatus `json:"dependencies"`
}

type DependencyStatus struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func HealthzDiagnostic(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call healthz diagnostic")

	httpStatus := http.StatusOK
	diagnosticResponse := DiagnosticResponse{
		ResponseCode:    "0",
		ResponseMessage: "Success",
		Dependencies:    make(map[string]DependencyStatus),
	}
	// check database connection
	if err := checkDatabaseConnection(); err != nil {
		httpStatus = http.StatusInternalServerError
		diagnosticResponse.ResponseCode = "950001"
		diagnosticResponse.ResponseMessage = "Database connection error"
		diagnosticResponse.Dependencies["database"] = DependencyStatus{
			Status:  "error",
			Message: err.Error(),
		}
	} else {
		diagnosticResponse.Dependencies["database"] = DependencyStatus{
			Status:  "success",
			Message: "success",
		}
	}
	// check redis connection
	if err := checkRedisConnection(); err != nil {
		httpStatus = http.StatusInternalServerError
		diagnosticResponse.ResponseCode = "950002"
		diagnosticResponse.ResponseMessage = "Redis connection error"
		diagnosticResponse.Dependencies["redis"] = DependencyStatus{
			Status:  "error",
			Message: err.Error(),
		}
	} else {
		diagnosticResponse.Dependencies["redis"] = DependencyStatus{
			Status:  "success",
			Message: "success",
		}
	}

	context.JSON(httpStatus, diagnosticResponse)
}

func checkDatabaseConnection() error {
	if postgresql.DatabasePool == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	// Test database connection with ping
	ctx := context.Background()
	if err := postgresql.DatabasePool.Ping(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

func checkRedisConnection() error {
	if redis.RedisPool == nil {
		return fmt.Errorf("redis connection is not initialized")
	}

	// Test Redis connection with ping
	ctx := context.Background()
	_, err := redis.RedisPool.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	return nil
}
