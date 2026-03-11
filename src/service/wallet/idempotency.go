package wallet

import (
	"context"
	"encoding/json"
)

func (s *Service) CheckIdempotency(ctx context.Context, requestID string) (bool, interface{}, int) {
	exists, responseBody, responseCode, err := s.Repo.CheckIdempotency(ctx, requestID)
	if err != nil {
		s.Logger.Errorf("error checking idempotency: %v", err)
		return false, nil, 0
	}

	if !exists {
		return false, nil, 0
	}

	var response interface{}
	if len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, &response); err != nil {
			s.Logger.Errorf("error unmarshaling idempotency response: %v", err)
			return false, nil, 0
		}
	}

	return true, response, responseCode
}

func (s *Service) SaveIdempotency(ctx context.Context, requestID string, response interface{}, responseCode int) error {
	responseBody, err := json.Marshal(response)
	if err != nil {
		s.Logger.Errorf("error marshaling response for idempotency: %v", err)
		return err
	}

	return s.Repo.SaveIdempotency(ctx, requestID, responseBody, responseCode)
}
