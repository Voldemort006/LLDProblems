Rate Limiter
Entites
 - Request
   - clientId
   - timestamp in epoch ms
- RateLimitingConfigs - factory pattern
   - endpoint
   - algorithm
   - AlgoConfig
     - capacity
     - refillRatePerSecond
- RateLimitResponse
  - isAllowed
  - remainingRequests
  - nextRetry

Service
- Controller
    1. define endpoint here
    2. get request
    3. check if it is allowed
    4. pass or fail depending on step 3
- RateLimitingService
    map<clientId, reqSoFar>
    isAllowed() -> acquire lock on clientId here

Repo
- RateLimitTable
  - map<clientId, <timestamp, reqSoFar>>
  - addReqInTimeBucket()
  - getRequestInTimeBucket()
    