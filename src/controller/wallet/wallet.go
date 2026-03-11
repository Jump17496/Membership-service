package wallet

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.uber.org/zap"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
	"repo.blockfint.com/kbao/kbao-membership-service/service/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/util"

	custom_error "repo.blockfint.com/kbao/kbao-membership-service/custom_error"
	commonDto "repo.blockfint.com/kbao/kbao-membership-service/dto/common"
)

// @Summary Get Wallet
// @Description Get wallet balance for a customer
// @Tags Wallet
// @Accept json
// @Produce json
// @Param customer_id query string true "Customer ID"
// @Success 200 {object} walletDto.GetWalletResponse
// @Failure 400,401,403,404,500 {object} commonDto.Response[any]
// @Router /v1/wallet [get]
func GetWallet(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call interface to get wallet")

	requestId, _ := context.Get(global_variable.KEY_REQUEST_ID)
	requestIdStr := requestId.(string)

	customerID := context.Query("customer_id")
	if customerID == "" {
		response := custom_error.ErrorResponse(custom_error.ErrValidation, "customer_id is required")
		context.JSON(custom_error.ErrValidation.HTTPCode, response)
		return
	}

	walletService := wallet.New(requestIdStr)
	result, err := walletService.GetWallet(context.Request.Context(), customerID)
	if err != nil {
		response := custom_error.ErrorResponse(err)
		var httpCode int
		if _, ok := err.(custom_error.ErrorCode); ok {
			httpCode = err.(custom_error.ErrorCode).HTTPCode
		} else {
			httpCode = custom_error.ErrValidation.HTTPCode
		}
		context.JSON(httpCode, response)
		return
	}

	response := commonDto.NewResponse(
		int32(custom_error.Success.ResponseCode),
		custom_error.Success.ResponseMessage,
		result,
	)

	// Log transaction
	requestBody, _ := json.Marshal(map[string]string{"customer_id": customerID})
	responseBody, _ := json.Marshal(response)
	walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/wallet", "GET", requestBody, responseBody, http.StatusOK)

	context.JSON(custom_error.Success.HTTPCode, response)
}

// @Summary Earn Points
// @Description Earn points for a customer
// @Tags Wallet
// @Accept json
// @Produce json
// @Param request body walletDto.EarnPointRequest true "Request body"
// @Param X-Request-ID header string true "Request ID for idempotency"
// @Success 200 {object} walletDto.EarnPointResponse
// @Failure 400,401,403,404,500 {object} commonDto.Response[any]
// @Router /v1/earn [post]
func EarnPoint(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call interface to earn points")

	requestId, _ := context.Get(global_variable.KEY_REQUEST_ID)
	requestIdStr := requestId.(string)

	// Check idempotency
	idempotencyKey := context.GetHeader("X-Request-ID")
	if idempotencyKey == "" {
		idempotencyKey = requestIdStr
	}

	walletService := wallet.New(requestIdStr)
	exists, cachedResponse, cachedCode := walletService.CheckIdempotency(context.Request.Context(), idempotencyKey)
	if exists {
		apiLogger.Infof("idempotent request detected: %s", idempotencyKey)
		context.JSON(cachedCode, cachedResponse)
		return
	}

	var request walletDto.EarnPointRequest
	if err := context.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		apiLogger.Errorf("could not bind json body: %s", err.Error())

		isValidation, errorMessage := util.ParseValidationErrorToString(err)
		if isValidation {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, errorMessage)
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		} else {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, err.Error())
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		}
	}

	result, err := walletService.EarnPoint(context.Request.Context(), request)
	if err != nil {
		response := custom_error.ErrorResponse(err)
		var httpCode int
		if _, ok := err.(custom_error.ErrorCode); ok {
			httpCode = err.(custom_error.ErrorCode).HTTPCode
		} else {
			httpCode = custom_error.ErrValidation.HTTPCode
		}

		// Log transaction
		requestBody, _ := json.Marshal(request)
		responseBody, _ := json.Marshal(response)
		walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/earn", "POST", requestBody, responseBody, httpCode)

		context.JSON(httpCode, response)
		return
	}

	response := commonDto.NewResponse(
		int32(custom_error.Success.ResponseCode),
		custom_error.Success.ResponseMessage,
		result,
	)

	// Save idempotency
	responseBody, _ := json.Marshal(response)
	walletService.SaveIdempotency(context.Request.Context(), idempotencyKey, response, http.StatusOK)

	// Log transaction
	requestBody, _ := json.Marshal(request)
	walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/earn", "POST", requestBody, responseBody, http.StatusOK)

	context.JSON(custom_error.Success.HTTPCode, response)
}

// @Summary Burn Points
// @Description Burn points for a customer
// @Tags Wallet
// @Accept json
// @Produce json
// @Param request body walletDto.BurnPointRequest true "Request body"
// @Param X-Request-ID header string true "Request ID for idempotency"
// @Success 200 {object} walletDto.BurnPointResponse
// @Failure 400,401,403,404,500 {object} commonDto.Response[any]
// @Router /v1/burn [post]
func BurnPoint(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call interface to burn points")

	requestId, _ := context.Get(global_variable.KEY_REQUEST_ID)
	requestIdStr := requestId.(string)

	// Check idempotency
	idempotencyKey := context.GetHeader("X-Request-ID")
	if idempotencyKey == "" {
		idempotencyKey = requestIdStr
	}

	walletService := wallet.New(requestIdStr)
	exists, cachedResponse, cachedCode := walletService.CheckIdempotency(context.Request.Context(), idempotencyKey)
	if exists {
		apiLogger.Infof("idempotent request detected: %s", idempotencyKey)
		context.JSON(cachedCode, cachedResponse)
		return
	}

	var request walletDto.BurnPointRequest
	if err := context.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		apiLogger.Errorf("could not bind json body: %s", err.Error())

		isValidation, errorMessage := util.ParseValidationErrorToString(err)
		if isValidation {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, errorMessage)
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		} else {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, err.Error())
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		}
	}

	result, err := walletService.BurnPoint(context.Request.Context(), request)
	if err != nil {
		response := custom_error.ErrorResponse(err)
		var httpCode int
		if _, ok := err.(custom_error.ErrorCode); ok {
			httpCode = err.(custom_error.ErrorCode).HTTPCode
		} else {
			httpCode = custom_error.ErrValidation.HTTPCode
		}

		// Log transaction
		requestBody, _ := json.Marshal(request)
		responseBody, _ := json.Marshal(response)
		walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/burn", "POST", requestBody, responseBody, httpCode)

		context.JSON(httpCode, response)
		return
	}

	response := commonDto.NewResponse(
		int32(custom_error.Success.ResponseCode),
		custom_error.Success.ResponseMessage,
		result,
	)

	// Save idempotency
	responseBody, _ := json.Marshal(response)
	walletService.SaveIdempotency(context.Request.Context(), idempotencyKey, response, http.StatusOK)

	// Log transaction
	requestBody, _ := json.Marshal(request)
	walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/burn", "POST", requestBody, responseBody, http.StatusOK)

	context.JSON(custom_error.Success.HTTPCode, response)
}

// @Summary Exchange Points
// @Description Exchange points from one type to another
// @Tags Wallet
// @Accept json
// @Produce json
// @Param request body walletDto.ExchangePointRequest true "Request body"
// @Param X-Request-ID header string true "Request ID for idempotency"
// @Success 200 {object} walletDto.ExchangePointResponse
// @Failure 400,401,403,404,500 {object} commonDto.Response[any]
// @Router /v1/exchange [post]
func ExchangePoint(context *gin.Context) {
	contextLogger, _ := context.Get(global_variable.KEY_LOGGER)
	apiLogger := contextLogger.(*zap.SugaredLogger)
	apiLogger.Info("call interface to exchange points")

	requestId, _ := context.Get(global_variable.KEY_REQUEST_ID)
	requestIdStr := requestId.(string)

	// Check idempotency
	idempotencyKey := context.GetHeader("X-Request-ID")
	if idempotencyKey == "" {
		idempotencyKey = requestIdStr
	}

	walletService := wallet.New(requestIdStr)
	exists, cachedResponse, cachedCode := walletService.CheckIdempotency(context.Request.Context(), idempotencyKey)
	if exists {
		apiLogger.Infof("idempotent request detected: %s", idempotencyKey)
		context.JSON(cachedCode, cachedResponse)
		return
	}

	var request walletDto.ExchangePointRequest
	if err := context.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		apiLogger.Errorf("could not bind json body: %s", err.Error())

		isValidation, errorMessage := util.ParseValidationErrorToString(err)
		if isValidation {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, errorMessage)
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		} else {
			response := custom_error.ErrorResponse(custom_error.ErrValidation, err.Error())
			context.JSON(custom_error.ErrValidation.HTTPCode, response)
			return
		}
	}

	result, err := walletService.ExchangePoint(context.Request.Context(), request)
	if err != nil {
		response := custom_error.ErrorResponse(err)
		var httpCode int
		if _, ok := err.(custom_error.ErrorCode); ok {
			httpCode = err.(custom_error.ErrorCode).HTTPCode
		} else {
			httpCode = custom_error.ErrValidation.HTTPCode
		}

		// Log transaction
		requestBody, _ := json.Marshal(request)
		responseBody, _ := json.Marshal(response)
		walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/exchange", "POST", requestBody, responseBody, httpCode)

		context.JSON(httpCode, response)
		return
	}

	response := commonDto.NewResponse(
		int32(custom_error.Success.ResponseCode),
		custom_error.Success.ResponseMessage,
		result,
	)

	// Save idempotency
	responseBody, _ := json.Marshal(response)
	walletService.SaveIdempotency(context.Request.Context(), idempotencyKey, response, http.StatusOK)

	// Log transaction
	requestBody, _ := json.Marshal(request)
	walletService.LogTransaction(context.Request.Context(), requestIdStr, "/api/v1/exchange", "POST", requestBody, responseBody, http.StatusOK)

	context.JSON(custom_error.Success.HTTPCode, response)
}
