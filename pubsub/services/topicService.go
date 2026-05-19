package services

import (
	"fmt"
	"sync"
	"time"
)

type Message struct {
	Id      string
	Type    string
	Content any
}

type SubscriptionMeta struct {
	Offset       int
	Subscription *Subscription
}

type Topic struct {
	Id               string
	Name             string
	Messages         []Message
	SubscriptionMeta map[string]*SubscriptionMeta
}

type TopicService struct {
	Mu              sync.Mutex
	Topics          map[string]*Topic
	ConsumerService IConsumer
	TopicsChannel   chan *Topic
}

func NewTopicService(service IConsumer) *TopicService {
	ts := &TopicService{
		Topics:          make(map[string]*Topic),
		ConsumerService: service,
		TopicsChannel:   make(chan *Topic, 10000),
	}

	ts.pushMessageToConsumers()

	return ts
}

func (ts *TopicService) AddTopic(topicId string, topicName string) *Topic {
	ts.Mu.Lock()

	if t, ok := ts.Topics[topicId]; ok {
		ts.Mu.Unlock()
		return t
	}

	ts.Topics[topicId] = &Topic{
		Id:   topicId,
		Name: topicName,
	}

	ts.Topics[topicId].SubscriptionMeta = make(map[string]*SubscriptionMeta)

	ts.Mu.Unlock()

	//go func() {
	ts.TopicsChannel <- ts.Topics[topicId]
	//}()

	return ts.Topics[topicId]
}

func (ts *TopicService) AddMessageToTopic(topic *Topic, message Message) error {
	ts.Mu.Lock()
	defer ts.Mu.Unlock()

	if _, ok := ts.Topics[topic.Id]; !ok {
		return fmt.Errorf("topic %s not exist", topic.Id)
	}

	ts.Topics[topic.Id].Messages = append(ts.Topics[topic.Id].Messages, message)

	return nil
}

func (ts *TopicService) SubscribeToTopic(subscription *Subscription, topic *Topic) error {
	if ts.ConsumerService.GetConsumer(subscription.Id) == nil {
		return fmt.Errorf("consumer: %+v not exist", subscription.Id)
	}

	ts.Mu.Lock()
	defer ts.Mu.Unlock()

	if _, ok := ts.Topics[topic.Id]; !ok {
		return fmt.Errorf("topic %s not exist", topic.Id)
	}

	ts.Topics[topic.Id].SubscriptionMeta[subscription.Id] = &SubscriptionMeta{
		Offset:       0,
		Subscription: subscription,
	}

	return nil
}

func (ts *TopicService) UnSubscribeToTopic(subscription *Subscription, topic *Topic) error {
	if ts.ConsumerService.GetConsumer(subscription.Id) == nil {
		return fmt.Errorf("consumer: %+v not exist", subscription.Id)
	}

	ts.Mu.Lock()
	defer ts.Mu.Unlock()

	if _, ok := ts.Topics[topic.Id]; !ok {
		return fmt.Errorf("topic %s not exist", topic.Id)
	}

	if _, ok := ts.Topics[topic.Id].SubscriptionMeta[subscription.Id]; !ok {
		return nil
	}

	delete(ts.Topics[topic.Id].SubscriptionMeta, subscription.Id)

	return nil
}

func (ts *TopicService) pushMessageToConsumers() {
	go func() {
		for topic := range ts.TopicsChannel {
			for {
				for _, c := range topic.SubscriptionMeta {
					if c.Offset < len(topic.Messages) {
						err := ts.ConsumerService.ReceiveMessage(c.Subscription, topic.Messages[c.Offset])

						if err == nil {
							c.Offset++
						}
					}

					time.Sleep(time.Millisecond * 100)
				}
			}
		}
	}()

}
