package main

import "log"

func worker() {
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	rabbitChannel, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitChannel.Close()
}
