package domain

import "sliceLLDInterview/utils"

type Order struct {
	ID                string
	UserID            string
	Status            utils.OrderStatus
	Instructions      map[string]any
	PaymentCollected  bool
	Metadata          AuditMetadata
	OrderLineItems    []*OrderLineItem
	StatusTransitions []*OrderStatusTransition
}
