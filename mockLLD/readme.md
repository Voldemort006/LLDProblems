Rate limiting library
- microservice can integerate with library
- can select an algorithm - fixed window, sliding window provide configuration
- microservice would call isAllowed(userId) and it returns boolean value
- rate limiting will be on userId level

microservice level and across all the APIs of that microservice
P1 -> microservice can change the config of a algo mid way
Scale -> in-memory with test cases
Code quality, readable and maintainable code
fail open or fail close? -> we want to make it fail close, that means we won't allow any requests

Entities
 - RateLimitConfig

Services
 - FixedWindow, SlidingWindow etc -> contain their own data structure to keep a count of each request per userId. AddUser(userId, some configs) and IsAllowed(userId)
 - RateLimitService -> orchestrator, main will talk to this, should also keep an map of userId -> rate limit algo
 - IRateLimitAlgorithm

APIs
 - IsAllowed(userId string) boolean, return false in case of any error
   - fetch the config for userId, then call the class to check if this request is allowed or not
 - AddRateLimitConfig(userId, noOfReqPerSec int...) RateLimitConfig, err
   - just add the configs into the required data structure
Both of these should be in orchestrotor


