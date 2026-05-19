package rateLimitFactory

//
//import (
//	"fmt"
//	"rate_limiter/domains"
//	"rate_limiter/repository"
//	"rate_limiter/services"
//	"rate_limiter/utils"
//)
//
//type FixedWindowRateLimitingService struct {
//	RateLimitTable *repository.FixedWindowRateLimitTable
//	LockingService *services.LockingService
//}
//
//const AllowedCounts = 10
//
//func NewRateLimitingService() *FixedWindowRateLimitingService {
//	return &FixedWindowRateLimitingService{
//		RateLimitTable: repository.NewRateLimitTable(),
//		LockingService: services.NewLockingService(),
//	}
//}
//
//func (r *FixedWindowRateLimitingService) IsAllowed(req *domains.Request) *domains.RateLimitResponse {
//	r.LockingService.Lock(req.ClientId, req.Timestamp)
//
//	defer func(LockingService *services.LockingService, clientId string, timeBucket int64) {
//		err, _ := LockingService.Unlock(clientId, timeBucket)
//		if err != nil {
//			fmt.Println("Error occurred while unlocking: ", err)
//		}
//	}(r.LockingService, req.ClientId, req.Timestamp)
//
//	r.RateLimitTable.AddReqInTimeBucket(req.ClientId, req.Timestamp)
//
//	totalReqs := r.RateLimitTable.GetReqInTimeBucket(req.ClientId, req.Timestamp)
//
//	if totalReqs <= AllowedCounts {
//		return &domains.RateLimitResponse{
//			IsAllowed:         true,
//			StatusCode:        202,
//			RemainingRequests: AllowedCounts - totalReqs,
//			NextRetry:         utils.BucketStartTime(req.Timestamp),
//		}
//	}
//
//	return &domains.RateLimitResponse{
//		IsAllowed:         false,
//		RemainingRequests: 0,
//		NextRetry:         utils.BucketStartTime(req.Timestamp + 1),
//		StatusCode:        429,
//	}
//}
