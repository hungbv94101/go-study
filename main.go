package main

import (
	"go-study/concurrency-parttern/fanoutin"
	"go-study/concurrency-parttern/pipeline"
	"go-study/concurrency-parttern/producer"
	"go-study/concurrency-parttern/pubsub"
	"go-study/concurrency-parttern/workerpool"
)

func main() {
	option := 5
	switch option {
	case 1:
		fanoutin.FanoutIn()
	case 2:
		producer.ProducerConsumer()
	case 3:
		pipeline.Pipeline()
	case 4:
		workerpool.Workerpool()
	case 5:
		pubsub.Pubsub()
	default:
		// Other functions can be called here
	}
}
