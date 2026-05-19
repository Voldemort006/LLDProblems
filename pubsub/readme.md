/**
Problem Statement
Design and implement an in-memory Publish-Subscribe (Pub/Sub) messaging
system that ensures guaranteed delivery of every published message to all
active subscribers of a topic, in the same order as published.
Features:
Expose topics
Publisher to push messages against a topic
Subscribe and unsubscribe from topic
Subscriber to consume from topic. A topic can have multiple subscribers
Maintain the state of consumption of each message in each topic for each consumer.
Maintain order of message consumption for each consumer.
Filtered message consumption in a topic by the consumer
Handle cases of consumers not being available. What to do with those messages?
*/

Message
    - id
    - type
    - content any

consumerMeta
    - *consumer
    - offset // init to 0

Topic
    - id
    - name
    - []Message
    - map[id]*consumerMeta

Consumer
    - id
    - name
    - filterRules []func

Public APIs
 

Services
  PubSubService - open public apis. Client only interacts with this. Facade pattern
// Add topic(id, name) -> client will send Id for now just so that code is readable. In general id is generate at backend
// AddmessageToTopic(id, message) -> err
// Add consumer(id, name, rules filterRules)
// SubscribeToTopic(consumerId, topicId )
// UnsubscribeToTopic(consuemrId, topicId) -> err in case consumer was never attached to topic, topic now found

TopicService
    mu sync.mutex
    topics map[topicId]*topic

AddTopic()
SubscribeToTopic(consumerId, topicId )
UnsubscribeToTopic(consuemrId, topicId)
AddmessageToTopic(id, message)

ConsumerService
    mu sync.mutex
    consumers map[consumerId]*consumer

AddConsumer()
RecieveMessage(consumerId, messageId)

Use read write lock when writing to buffer and only read lock when reading from buffer
