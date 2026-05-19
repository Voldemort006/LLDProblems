package main

import (
	"fmt"
	"time"
)

//Add topic
// Add subscriber
// add message
// remove subscriber

type Message struct {
	Id      int
	Content any
}

type Consumer func(msg *Message) error
type Subscriber struct {
	Id          string
	Offset      int
	HandlerFunc Consumer
	Topic       *Topic
}

func (s *Subscriber) ReceiveMessage(msg *Message) error {
	err := s.HandlerFunc(msg)

	if err != nil {
		return err
	}

	s.Offset = msg.Id

	return nil
}

type SubscriberMeta struct {
	MsgChan    chan *Message
	Subscriber *Subscriber
}

type Topic struct {
	Id          string
	Messages    []*Message
	Subscribers map[string]*SubscriberMeta
	MsgChan     chan *Message
}

type PubSubService struct {
	Topics      map[string]*Topic
	Subscribers map[string]*Subscriber
}

func NewPubSubService() *PubSubService {
	return &PubSubService{
		Topics:      make(map[string]*Topic),
		Subscribers: make(map[string]*Subscriber),
	}
}

func (pb *PubSubService) AddTopic(id string) *Topic {
	pb.Topics[id] = &Topic{
		Id:          id,
		Messages:    make([]*Message, 0),
		Subscribers: make(map[string]*SubscriberMeta),
		MsgChan:     make(chan *Message, 10000),
	}

	go pb.NotifyAll(pb.Topics[id])

	return pb.Topics[id]
}

func (pb *PubSubService) AddMessage(topic *Topic, msg *Message) error {
	pb.Topics[topic.Id].Messages = append(pb.Topics[topic.Id].Messages, msg)

	topic.MsgChan <- msg

	return nil
}

func (pb *PubSubService) NotifyAll(topic *Topic) {
	for msg := range topic.MsgChan {
		for _, subMeta := range topic.Subscribers {
			subMeta.MsgChan <- msg
		}
	}
}

func (pb *PubSubService) AddSubscriber(topic *Topic, subscriber *Subscriber) error {
	if _, ok := pb.Topics[topic.Id]; !ok {
		return fmt.Errorf("topic %s not exist", topic.Id)
	}

	if _, ok := pb.Topics[topic.Id].Subscribers[subscriber.Id]; ok {
		return fmt.Errorf("subscriber %s already exist", subscriber.Id)
	}

	pb.Subscribers[subscriber.Id] = subscriber

	pb.Topics[topic.Id].Subscribers[subscriber.Id] = &SubscriberMeta{
		MsgChan:    make(chan *Message, 10000),
		Subscriber: subscriber,
	}

	pb.SendToSubscriber(pb.Topics[topic.Id].Subscribers[subscriber.Id])

	return nil
}

func (pb *PubSubService) SendToSubscriber(subscriber *SubscriberMeta) {
	go func() {
		for m := range subscriber.MsgChan {
			err := subscriber.Subscriber.ReceiveMessage(m)

			if err != nil {
				fmt.Printf("error: %+v sending message to subscriber with id: %+v\n", err, subscriber.Subscriber.Id)
			}
		}

	}()
}

func (pb *PubSubService) RemoveSubscriber(topic *Topic, subscriber *Subscriber) error {
	if _, ok := pb.Topics[topic.Id]; !ok {
		return fmt.Errorf("topic %s not exist", topic.Id)
	}

	if _, ok := pb.Topics[topic.Id].Subscribers[subscriber.Id]; ok {
		close(pb.Topics[topic.Id].Subscribers[subscriber.Id].MsgChan)
		delete(pb.Topics[topic.Id].Subscribers, subscriber.Id)
	}

	return nil
}

func main() {
	pbs := NewPubSubService()

	topic1 := pbs.AddTopic("TOPIC - 1")

	subscriber1 := &Subscriber{
		Id:          "Sub - 1",
		Offset:      0,
		HandlerFunc: func(msg *Message) error { fmt.Printf("Sub - 1: %+v\n", msg); return nil },
		Topic:       topic1,
	}

	subscriber2 := &Subscriber{
		Id:          "Sub - 2",
		Offset:      0,
		HandlerFunc: func(msg *Message) error { fmt.Printf("Sub - 2: %+v\n", msg); return nil },
		Topic:       topic1,
	}

	pbs.AddSubscriber(topic1, subscriber1)

	pbs.AddSubscriber(topic1, subscriber2)

	for i := 1; i <= 10; i++ {
		_ = pbs.AddMessage(topic1, &Message{
			Id:      i,
			Content: "hello world",
		})
	}

	time.Sleep(time.Second)

	pbs.RemoveSubscriber(topic1, subscriber1)

	for i := 1; i <= 2; i++ {
		_ = pbs.AddMessage(topic1, &Message{
			Id:      i,
			Content: fmt.Sprintf("After removing %+v", subscriber1.Id),
		})
	}

	//if err != nil {
	//	fmt.Printf("error: %+v\n", err)
	//}

	time.Sleep(5 * time.Second)
}
