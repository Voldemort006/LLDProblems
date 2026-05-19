package domains

type RateLimitingConfigs struct {
	Endpoint  string
	Algorithm string
}

type AlgoConfig struct {
	Capacity            int
	RefillRatePerSecond int
}
