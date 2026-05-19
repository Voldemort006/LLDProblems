package domain

type SKU struct {
	Id           int
	Threshold    int
	SubscribedBy []*User
}
