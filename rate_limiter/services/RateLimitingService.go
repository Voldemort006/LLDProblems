package services

import (
	"fmt"
	"rate_limiter/domains"
	"rate_limiter/services/rateLimitFactory"
	"time"
)

type RateLimitingService struct {
	EndPointRateLimits map[string]rateLimitFactory.IRateLimit
}

func NewRateLimiter(a *domains.RateLimitingConfigs) *RateLimitingService {
	endpointRateLimits := make(map[string]rateLimitFactory.IRateLimit)

	rateLimitAlgo := rateLimitFactory.NewRateLimitFactory(convertAlgoToToken(a.Algorithm))

	endpointRateLimits[a.Endpoint] = rateLimitAlgo.RateLimitAlgo

	return &RateLimitingService{
		//RateLimitingFactory: rateLimitAlgo,
		EndPointRateLimits: endpointRateLimits,
	}
}

func convertAlgoToToken(algoName string) int64 {
	switch algoName {
	case "TOKEN_BUCKET":
		return 1
	}

	return 0
}

func (a *RateLimitingService) CheckRateLimits(clientId, endpoint string) *domains.RateLimitResponse {
	r := &domains.Request{
		ClientId:  clientId,
		Endpoint:  endpoint,
		Timestamp: time.Now().UnixMilli(),
	}

	if _, ok := a.EndPointRateLimits[endpoint]; !ok {
		fmt.Printf("Invalid endpoint %s\n", endpoint)

		return &domains.RateLimitResponse{
			IsAllowed:         false,
			RemainingRequests: 0,
			NextRetry:         time.Now(),
			StatusCode:        400,
		}
	}
	rateLimitAlgo := a.EndPointRateLimits[r.Endpoint]

	return rateLimitAlgo.IsAllowed(r)
}
