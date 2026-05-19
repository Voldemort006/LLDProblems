package services

type ITopic interface {
	AddTopic(topicId string, topicName string) *Topic
	AddMessageToTopic(topic *Topic, message Message) error
	SubscribeToTopic(consumer *Consumer, topic *Topic) error
	UnSubscribeToTopic(consumer *Consumer, topic *Topic) error
}

type IConsumer interface {
	GetConsumer(consumerId string) *Consumer
	ReceiveMessage(consumer *Consumer, message Message) error
	AddConsumer(consumerId string, consumerName string, filterRules []func()) *Consumer
}
