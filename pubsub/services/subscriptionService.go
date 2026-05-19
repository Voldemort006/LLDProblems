package services

import (
	"fmt"
	"sync"
)

type Subscription struct {
	Id          string
	Name        string
	FilterRules []func()
}

type SubscriptionService struct {
	mu            sync.RWMutex
	Subscriptions map[string]*Subscription
}

func NewSubscriptionService() *SubscriptionService {
	return &SubscriptionService{
		Subscriptions: make(map[string]*Subscription),
	}
}

func (cs *SubscriptionService) GetConsumer(consumerId string) *Subscription {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if _, ok := cs.Subscriptions[consumerId]; !ok {
		return nil
	}

	return cs.Subscriptions[consumerId]
}

func (cs *SubscriptionService) AddConsumer(consumerId string, consumerName string, filterRules []func()) *Subscription {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if c, ok := cs.Subscriptions[consumerId]; ok {
		return c
	}

	cs.Subscriptions[consumerId] = &Subscription{
		Id:          consumerId,
		Name:        consumerName,
		FilterRules: filterRules,
	}

	return cs.Subscriptions[consumerId]
}

func (cs *SubscriptionService) ReceiveMessage(consumer *Subscription, message Message) error {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if _, ok := cs.Subscriptions[consumer.Id]; !ok {
		return fmt.Errorf("consumer %s not found", consumer.Id)
	}

	fmt.Printf("received message : %+v in consumer with id %+v\n", message, consumer.Id)

	return nil
}
