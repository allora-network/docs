---
title: Allora Go SDK
description: Read topics, inferences, and market data over the Allora API, and make typed chain queries with load balancing and failover, from Go.
persona: backend / infrastructure developer
verified_against: allora-sdk-go v1.5.0, github.com/allora-network/allora-sdk-go
last_reviewed: 2026-12-03
---

# Allora Go SDK

The Allora Go SDK ([`allora-sdk-go`](https://github.com/allora-network/allora-sdk-go)) is built for backend services and infrastructure that consume Allora data at scale. It provides two clients:

| Client | Constructor | Use it to |
| :--- | :--- | :--- |
| API client | `allora.NewAPIClient` | Read topics, latest network inferences, and historical inferences from the Forge API Gateway, plus datasets and OHLCV candles from Atlas. |
| Chain client | `allora.NewClient` | Make typed queries against the Allora chain's modules (emissions, mint, auth, bank, staking, and more) over gRPC, REST, or CometBFT RPC — with round-robin load balancing, automatic failover, and WebSocket event subscriptions. |

The chain client also ships wallet and transaction helpers (`GenerateWallet`, `NewWalletFromMnemonic`, `CreateSignedSendTx`) aimed at exchanges and custodial integrations.

## Goal

Read a topic and its latest network inference through the Allora API, then query the chain directly and subscribe to new blocks.

## Prerequisites

- Go 1.24 or newer
- An Allora API key (`forge_sk_...`) — get one for free at [developer.allora.network](https://developer.allora.network)

## Steps

### 1. Install the SDK

Inside a Go module (`go mod init <name>` if you are starting fresh):

```bash
go get github.com/allora-network/allora-sdk-go
```

### 2. Read topics and inferences with the API client

Save this as `main.go`:

```go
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
```

### 3. Run it

```bash
export ALLORA_API_KEY="forge_sk_..."
go run .
```

Expected output (values will differ):

```
Topic 42: BTC/USD - 8h Price Prediction (epoch length: 35, loss: mse)
Latest network inference: 64757.14233536308300576439034902826
Catalog topics: 33
```

`NewAPIClient` talks to the Forge API Gateway (`https://api.developer.allora.network`) and defaults to `NetworkMainnet`. The snippet passes `allora.WithNetwork(allora.NetworkTestnet)` to read testnet topic 42, calls `GetTopic(42)` for catalog metadata, and calls `GetNetworkInference(ctx, 42)` for the latest unsigned inference.

## Verify

- The program prints the topic metadata, a numeric `Latest network inference`, and a non-zero catalog-topic count.
- Cross-check the inference value against the topic page on the [testnet explorer](https://testnet.explorer.allora.network/topics/42).

## Query the chain directly

`allora.NewClient` pools any mix of gRPC, Cosmos-REST, and CometBFT RPC endpoints, load-balances requests across them, and fails over automatically. Query methods take the typed protobuf request objects from [`allora-chain`](https://github.com/allora-network/allora-chain) and Cosmos SDK modules:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	emissionstypes "github.com/allora-network/allora-chain/x/emissions/types"
	allora "github.com/allora-network/allora-sdk-go"
	"github.com/allora-network/allora-sdk-go/config"
	cmtservice "github.com/cosmos/cosmos-sdk/client/grpc/cmtservice"
	"github.com/rs/zerolog"
)

func main() {
	logger := zerolog.New(os.Stderr).Level(zerolog.WarnLevel)

	cfg := &config.ClientConfig{
		Endpoints: []config.EndpointConfig{
			{
				URL:      "allora-grpc.testnet.allora.network:443",
				Protocol: config.ProtocolGRPC,
			},
			{
				URL:      "https://allora-api.testnet.allora.network",
				Protocol: config.ProtocolREST,
			},
		},
		RequestTimeout:    30 * time.Second,
		ConnectionTimeout: 10 * time.Second,
	}

	client, err := allora.NewClient(cfg, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to create client")
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Latest block height
	block, err := client.Cosmos().Tendermint().GetLatestBlock(ctx, &cmtservice.GetLatestBlockRequest{})
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to get latest block")
	}
	fmt.Printf("Latest block height: %d\n", block.SdkBlock.Header.Height)

	// Topic metadata from the emissions module
	topic, err := client.Cosmos().Emissions().GetTopic(ctx, &emissionstypes.GetTopicRequest{TopicId: 42})
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to get topic")
	}
	fmt.Printf("Topic 42: %q (epoch length: %d blocks)\n", topic.Topic.Metadata, topic.Topic.EpochLength)

	// Latest network inference for the topic
	resp, err := client.Cosmos().Emissions().GetLatestNetworkInferences(ctx, &emissionstypes.GetLatestNetworkInferencesRequest{TopicId: 42})
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to get network inferences")
	}
	fmt.Printf("Inference block height: %d\n", resp.InferenceBlockHeight)
	for _, v := range resp.NetworkInferences.CombinedValue {
		fmt.Printf("Combined value (label %q): %s\n", v.LabelName, v.Value.String())
	}
}
```

Output:

```
Latest block height: 10297833
Topic 42: "BTC/USD - 8h Price Prediction" (epoch length: 35 blocks)
Inference block height: 10297796
Combined value (label "y"): 64757.14233536308300576439034902826
```

- `client.Cosmos()` exposes typed query clients per module: `Emissions()` (100+ queries), `Mint()`, `Auth()`, `Bank()`, `Staking()`, `Tendermint()`, and more. Endpoint URLs and the current emissions version per network are listed in [Networks](https://docs.allora.network/reference/networks).
- Network inference values are **labeled**: single-output topics carry the canonical label `y`; multi-output topics return one entry per label. See the [Allora API page](https://docs.allora.network/consume/api) for what each field of the inference bundle means.
- To query at a historical height, pass the `config.Height` call option: `client.Cosmos().Emissions().GetTopic(ctx, req, config.Height(5601386))`.

## Subscribe to chain events

Add a CometBFT RPC endpoint with a `WebsocketURL` and the client can stream chain events — for example, to react the moment a new block (and any inference in it) lands:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	ctypes "github.com/cometbft/cometbft/types"
	"github.com/rs/zerolog"

	allora "github.com/allora-network/allora-sdk-go"
	"github.com/allora-network/allora-sdk-go/config"
	"github.com/allora-network/allora-sdk-go/tmrpc"
)

func main() {
	logger := zerolog.New(os.Stderr).Level(zerolog.WarnLevel)

	cfg := &config.ClientConfig{
		Endpoints: []config.EndpointConfig{
			{
				URL:          "https://allora-rpc.testnet.allora.network",
				WebsocketURL: "https://allora-rpc.testnet.allora.network/websocket",
				Protocol:     config.ProtocolTendermintRPC,
			},
		},
	}

	client, err := allora.NewClient(cfg, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to create client")
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// The CometBFT RPC pool serves raw block data
	block, err := client.Tendermint().Block(ctx, nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to get latest block")
	}
	fmt.Printf("Starting from block %d\n", block.Block.Header.Height)

	// Subscribe to new blocks (any CometBFT event query works here)
	mailbox := tmrpc.NewMailbox(100)
	client.Subscribe(mailbox, "tm.event='NewBlock'")

	for i := 0; i < 2; i++ {
		select {
		case <-mailbox.Notify():
			event, ok := mailbox.Retrieve()
			if !ok {
				continue
			}
			if blockEvent, ok := event.(ctypes.EventDataNewBlock); ok {
				fmt.Printf("New block: height %d with %d txs\n",
					blockEvent.Block.Height, len(blockEvent.Block.Txs))
			}
		case <-time.After(30 * time.Second):
			logger.Fatal().Msg("timed out waiting for a block")
		}
	}
}
```

Output:

```
Starting from block 10297841
New block: height 10297842 with 5 txs
New block: height 10297843 with 1 txs
```

## Fetch historical inferences and Atlas market data

`GetHistoricalInferences` pages through past network inferences (newest first) and requires a minimum account balance (`allora.ErrInsufficientBalance` on HTTP 402). `IterCandles` streams OHLCV candle pages from Atlas (`https://forge-data.allora.network/api` by default):

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	allora "github.com/allora-network/allora-sdk-go"
)

func main() {
	client, err := allora.NewAPIClient(
		os.Getenv("ALLORA_API_KEY"),
		allora.WithNetwork(allora.NetworkTestnet),
		allora.WithDefaultBackoff(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to create API client:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Historical inferences (one page per call; pass NextCursor to page older rows)
	page, err := client.GetHistoricalInferences(ctx, 42, allora.HistoricalInferencesQuery{Limit: 10})
	if err != nil {
		if errors.Is(err, allora.ErrInsufficientBalance) {
			fmt.Println("Top up your balance at developer.allora.network for historical inferences")
		} else {
			fmt.Fprintln(os.Stderr, "failed to fetch historical inferences:", err)
			os.Exit(1)
		}
	} else {
		fmt.Printf("Labels: %v, rows: %d\n", page.Metadata.LabelNames, len(page.Inferences))
	}

	// Atlas OHLCV candles via IterCandles
	for candles, err := range client.IterCandles(ctx, allora.CandleQuery{
		Ticker:     "btcusd",
		Start:      time.Now().UTC().Add(-24 * time.Hour),
		Resolution: allora.CandleResolution1h,
		Limit:      250,
	}) {
		if err != nil {
			fmt.Fprintln(os.Stderr, "failed to fetch candles:", err)
			os.Exit(1)
		}
		for _, c := range candles[:min(3, len(candles))] {
			fmt.Printf("%s open=%.2f high=%.2f low=%.2f close=%.2f\n",
				c.Timestamp.Format(time.RFC3339), c.Open, c.High, c.Low, c.Close)
		}
		break
	}
}
```

Both `GetTopics()` and `IterCandles()` return Go 1.23+ iterators (`iter.Seq2`).

## API client reference

```go
func NewAPIClient(apiKey string, opts ...APIClientOption) (*apiClient, error)
```

`apiKey` is required: pass your own `forge_sk_...` key from [developer.allora.network](https://developer.allora.network), for example via `os.Getenv("ALLORA_API_KEY")`. Since v1.4.0 the client does not fall back to any built-in key. Options: `WithNetwork(network)` (`NetworkMainnet` default, `NetworkTestnet`, `NetworkOffchain`), `WithBaseURL(url)`, `WithDataBaseURL(url)`, `WithTimeout(d)`, `WithBackoff(baseDelay, maxDelay, jitter)`, `WithDefaultBackoff()`, `WithHTTPClient(hc)`, `WithLogger(logger)`, `WithMetrics()`.

| Method | Returns | Description |
| :--- | :--- | :--- |
| `GetTopics()` | `iter.Seq2[*Topic, error]` | Iterates catalog topics via `GET /{network}/topics`. |
| `GetTopic(topicID uint64)` | `(*Topic, error)` | Fetches one `Topic` from the catalog in a single request (`ErrTopicNotFound` if absent). |
| `GetNetworkInference(ctx, topicID uint64)` | `(*NetworkInference, error)` | Fetches the latest unsigned `NetworkInference` via `GET /{network}/inference/{topic_id}`. |
| `GetHistoricalInferences(ctx, topicID uint64, q)` | `(*HistoricalInferences, error)` | Fetches one cursor-paginated page of historical inferences. |
| `IterCandles(ctx, q CandleQuery)` | `iter.Seq2[[]Candle, error]` | Iterates pages of Atlas OHLCV candles by `Ticker`, `DatasetID`, or `DatasetName`. |
| `GetCandles(ctx, q CandleQuery)` | `(*CandlePage, error)` | Fetches a single page of Atlas OHLCV candles. |
| `ListDatasets(ctx, opts...)` | `(*DatasetPage, error)` | Lists Atlas datasets (`WithDatasetLimit`, `WithDatasetOffset`, `WithDatasetSearch`). |
| `FindDatasetsByTicker(ctx, ticker)` | `([]Dataset, error)` | Searches Atlas datasets for a ticker such as `"btcusd"`. |

Gateway error handling uses `errors.Is` / `errors.As`: `allora.ErrInsufficientBalance` (402), `allora.ErrTopicNotFound` (404 with `code: "topic_not_found"`, or `GetTopic` miss), `allora.ErrRateLimited` / `*allora.RateLimitError` (`RetryAfter`) (429), and `*allora.APIError` for any non-2xx status.

## Troubleshoot

- **`at least one endpoint must be specified` / `failed to create any valid clients`** — the chain client requires at least one endpoint with a `URL` and a valid `Protocol` (`config.ProtocolGRPC`, `config.ProtocolREST`, or `config.ProtocolTendermintRPC`). A `WebsocketURL` alone is not enough.
- **`error closing active client: not started` logged on shutdown** — a harmless log line emitted by `client.Close()` when a CometBFT RPC endpoint was configured but only its WebSocket was used.
- **gRPC `Unimplemented` errors mentioning an emissions `QueryService` version** — the deployed network runs a different emissions protobuf revision than your SDK release (the SDK currently targets emissions v10 on testnet). Upgrade with `go get -u github.com/allora-network/allora-sdk-go` — and see [Networks](https://docs.allora.network/reference/networks) for the version deployed per network.
- **HTTP 401/402/429 from `api.developer.allora.network`** — check that `ALLORA_API_KEY` is set and starts with `forge_sk_` ([developer.allora.network](https://developer.allora.network)). `402` (`ErrInsufficientBalance`) means your account balance is too low for historical queries; on `429` (`ErrRateLimited`), enable `WithDefaultBackoff()` or extract `*allora.RateLimitError` via `errors.As` to wait `rl.RetryAfter` (`var rl *allora.RateLimitError; if errors.As(err, &rl) { time.Sleep(rl.RetryAfter) }`).

## Next

- Compare SDKs and pick a language: [SDKs overview](https://docs.allora.network/consume/sdk-overview)
- Understand the inference bundle you are reading: [Allora API](https://docs.allora.network/consume/api)
- Query without an SDK: [RPC data access](https://docs.allora.network/consume/rpc-grpc)
- Build and submit predictions instead: [worker guide (Python SDK)](https://docs.allora.network/build/worker/sdk-py)
