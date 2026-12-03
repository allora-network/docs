package main

import (
	"context"
	"fmt"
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
		fmt.Fprintln(os.Stderr, "failed to create API client:", err)
		os.Exit(1)
	}

	// Fetch a single topic (42 is the BTC/USD 8-hour price prediction topic)
	topic, err := client.GetTopic(42)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to fetch topic:", err)
		os.Exit(1)
	}
	fmt.Printf("Topic %d: %s (epoch length: %d, loss: %s)\n",
		topic.ID, topic.Metadata, topic.EpochLength, topic.LossMethod)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	inference, err := client.GetNetworkInference(ctx, 42)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to fetch inference:", err)
		os.Exit(1)
	}
	fmt.Printf("Latest network inference: %s\n", inference.NetworkInferenceNormalized)

	// Iterate over every topic in the network catalog
	count := 0
	for _, err := range client.GetTopics() {
		if err != nil {
			fmt.Fprintln(os.Stderr, "failed to fetch topics:", err)
			os.Exit(1)
		}
		count++
	}
	fmt.Printf("Catalog topics: %d\n", count)
}
