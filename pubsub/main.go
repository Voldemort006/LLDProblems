package main

import (
	"fmt"
	"pubsub/services"
	"time"
)

func main() {
	consumerService := services.NewConsumerService()
	topicService := services.NewTopicService(consumerService)

	orch := services.NewPubsubOrchestrator(topicService, consumerService)

	t1 := orch.AddTopic("t1", "topic-1")

	//t2 := orch.AddTopic("t2", "topic-2")

	c1 := orch.AddConsumer("c1", "consumer-1", []func(){})

	c2 := orch.AddConsumer("c2", "consumer-2", []func(){})

	var err error

	err = orch.Subscribe(c1, t1)

	err = orch.Subscribe(c2, t1)

	if err != nil {
		fmt.Println(err)
	}

	orch.AddMessage(t1, services.Message{
		Id:      "m1",
		Type:    "checkout.session",
		Content: "some-content",
	})

	if err != nil {
		fmt.Println(err)
	}

	time.Sleep(100 * time.Millisecond)

	orch.UnSubscribe(c1, t1)

	orch.AddMessage(t1, services.Message{
		Id:      "m2",
		Type:    "checkout.session",
		Content: "some-content",
	})

	time.Sleep(100 * time.Second)
}
