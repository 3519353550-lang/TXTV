package main

import (
	"zgsi/ks/TXTV/user/RabbitMQ"
	_ "zgsi/ks/TXTV/user/inits"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.VideoPublish)
	rabbitmq.VideoPublishConsumeSimple()
}
