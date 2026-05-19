package repository

//import "sync"
//
//// TokenBucketRateLimitsTableConcurrent uses sync.Map for concurrent access
//// sync.Map is optimized for two common use cases:
//// 1. When the entry for a given key is only ever written once but read many times
//// 2. When multiple goroutines read, write, and overwrite entries for disjoint sets of keys
//type TokenBucketRateLimitsTableConcurrent struct {
//	Capacity            int64
//	refillRatePerSecond int64
//	Bucket              sync.Map // map[string]*BucketConcurrent
//}
//
//type BucketConcurrent struct {
//	Tokens         int64
//	LastRefillTime int64
//	mu             sync.RWMutex // Still need mutex to protect individual bucket fields
//}
//
//func NewTokenBucketRateLimitsTableConcurrent(capacity int64, refillRatePerSecond int64) *TokenBucketRateLimitsTableConcurrent {
//	return &TokenBucketRateLimitsTableConcurrent{
//		Capacity:            capacity,
//		refillRatePerSecond: refillRatePerSecond,
//		// sync.Map is initialized to empty by default, no need to call make()
//	}
//}
//
//func NewBucketConcurrent() *BucketConcurrent {
//	return &BucketConcurrent{
//		Tokens:         0,
//		LastRefillTime: 1769167896,
//	}
//}
//
//// getOrCreateBucket safely gets or creates a bucket for the given clientId
//func (t *TokenBucketRateLimitsTableConcurrent) getOrCreateBucket(clientId string) *BucketConcurrent {
//	// LoadOrStore returns the existing value if present, otherwise stores and returns the new value
//	// The loaded result is true if the value was loaded, false if stored
//	actual, _ := t.Bucket.LoadOrStore(clientId, NewBucketConcurrent())
//
//	// Type assertion to convert interface{} to *BucketConcurrent
//	return actual.(*BucketConcurrent)
//}
//
//func (t *TokenBucketRateLimitsTableConcurrent) GetTokenBucketLastFillTime(clientId string) int64 {
//	bucket := t.getOrCreateBucket(clientId)
//
//	bucket.mu.RLock()
//	defer bucket.mu.RUnlock()
//
//	return bucket.LastRefillTime
//}
//
//func (t *TokenBucketRateLimitsTableConcurrent) SetTokens(clientId string, tokens int64) {
//	bucket := t.getOrCreateBucket(clientId)
//
//	bucket.mu.Lock()
//	defer bucket.mu.Unlock()
//
//	bucket.Tokens = tokens
//}
//
//func (t *TokenBucketRateLimitsTableConcurrent) SetTokenBucketLastFillTime(clientId string, lastFillTime int64) {
//	bucket := t.getOrCreateBucket(clientId)
//
//	bucket.mu.Lock()
//	defer bucket.mu.Unlock()
//
//	bucket.LastRefillTime = lastFillTime
//}
//
//func (t *TokenBucketRateLimitsTableConcurrent) GetTokens(clientId string) int64 {
//	bucket := t.getOrCreateBucket(clientId)
//
//	bucket.mu.RLock()
//	defer bucket.mu.RUnlock()
//
//	return bucket.Tokens
//}
//
//// Additional utility methods that sync.Map provides
//
//// Delete removes a bucket for a given clientId (useful for cleanup)
//func (t *TokenBucketRateLimitsTableConcurrent) DeleteBucket(clientId string) {
//	t.Bucket.Delete(clientId)
//}
//
//// Range iterates over all buckets (useful for monitoring/debugging)
//// The function f is called for each key-value pair
//// Iteration stops if f returns false
//func (t *TokenBucketRateLimitsTableConcurrent) Range(f func(clientId string, bucket *BucketConcurrent) bool) {
//	t.Bucket.Range(func(key, value interface{}) bool {
//		return f(key.(string), value.(*BucketConcurrent))
//	})
//}
//
//// Count returns the approximate number of buckets (requires full iteration)
//func (t *TokenBucketRateLimitsTableConcurrent) Count() int {
//	count := 0
//	t.Bucket.Range(func(key, value interface{}) bool {
//		count++
//		return true
//	})
//	return count
//}
