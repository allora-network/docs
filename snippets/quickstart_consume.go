package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	allora "github.com/allora-network/allora-sdk-go"
)

func main() {
	client, err := allora.NewAPIClient(
		os.Getenv("ALLORA_API_KEY"),
		allora.WithNetwork(allora.NetworkTestnet),
	)
	if err != nil {
		log.Fatal(err)
	}

	topic, err := client.GetTopic(69)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	inference, err := client.GetNetworkInference(ctx, 69)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (topic %d)\n", topic.Metadata, topic.ID)
	fmt.Printf("Network inference: %s\n", inference.NetworkInferenceNormalized)
}
