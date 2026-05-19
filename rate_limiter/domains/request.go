package domains

type Request struct {
	ClientId  string
	Timestamp int64
	Endpoint  string
	ABc string
}

func NewRequest(clientId string, timestamp int64, endpoint string, abc string) *Request {
	return &Request{
		ClientId:  clientId,
		Timestamp: timestamp,
		Endpoint:  endpoint,
		ABc: abc,
	}
}
