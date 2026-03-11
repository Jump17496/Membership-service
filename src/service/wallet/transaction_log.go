package wallet

import (
	"context"
	"encoding/json"
)

func (s *Service) LogTransaction(ctx context.Context, requestID string, endpoint string, method string, request interface{}, response interface{}, responseCode int) error {
	var requestBody []byte
	var responseBody []byte
	var err error

	if request != nil {
		requestBody, err = json.Marshal(request)
		if err != nil {
			s.Logger.Errorf("error marshaling request for transaction log: %v", err)
			return err
		}
	}

	if response != nil {
		responseBody, err = json.Marshal(response)
		if err != nil {
			s.Logger.Errorf("error marshaling response for transaction log: %v", err)
			return err
		}
	}

	return s.Repo.CreateTransactionLog(ctx, requestID, endpoint, method, requestBody, responseBody, responseCode)
}
