package services

import "fmt"

type PubsubOrchestrator struct {
	TopicService    ITopic
	ConsumerService IConsumer
}

func NewPubsubOrchestrator(topicService ITopic, consumerService IConsumer) *PubsubOrchestrator {
	return &PubsubOrchestrator{
		TopicService:    topicService,
		ConsumerService: consumerService,
	}
}

func (orchestrator *PubsubOrchestrator) AddTopic(topicId, topicName string) *Topic {
	return orchestrator.TopicService.AddTopic(topicId, topicName)
}

func (orchestrator *PubsubOrchestrator) AddMessage(topic *Topic, message Message) error {
	// add validation here
	return orchestrator.TopicService.AddMessageToTopic(topic, message)
}

func (orchestrator *PubsubOrchestrator) Subscribe(consumer *Subscription, topic *Topic) error {
	return orchestrator.TopicService.SubscribeToTopic(consumer, topic)
}

func (orchestrator *PubsubOrchestrator) UnSubscribe(consumer *Subscription, topic *Topic) error {
	return orchestrator.TopicService.UnSubscribeToTopic(consumer, topic)
}

func (orchestrator *PubsubOrchestrator) AddConsumer(consumerId string, consumerName string, filterRules []func()) *Subscription {
	if consumerId == "" || len(consumerId) > 100 {
		fmt.Printf("invalid consumerId %+v\n", consumerId)
		return nil
	}

	return orchestrator.ConsumerService.AddConsumer(consumerId, consumerName, filterRules)
}
