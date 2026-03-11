package controller

import (
	"go.uber.org/zap"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

type Controller struct {
	RequestId string
	UserId    string
	Logger    *zap.SugaredLogger
}

func New(requestId *string, userId *string) Controller {
	controllerObj := Controller{
		RequestId: *requestId,
		UserId:    *userId,
	}

	controllerObj.Logger = logger.Logger.With(
		"request_id", *requestId,
		"user_id", *userId,
		"part", "controller",
	)

	return controllerObj
}
