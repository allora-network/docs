---
title: Consume an inference in 2 minutes
description: Fetch the Allora network's latest aggregated inference with a single curl, then with the TypeScript, Python, or Go SDK.
persona: app developer
verified_against: Forge API Gateway (api.developer.allora.network); @alloralabs/allora-sdk 0.2.0 (npm); allora_sdk 1.7.0 (PyPI); allora-sdk-go v1.5.0
last_reviewed: 2026-12-03
---

# Consume an inference in 2 minutes

## Goal

Fetch the network's latest aggregated inference for a live topic from the
Forge API Gateway (`api.developer.allora.network`) — first with a single `curl`,
then with the SDK of your choice. The examples query **topic 69** ("PLAYGROUND:
1 day BTC/USD Price Prediction") on testnet — the same topic the
[worker quickstart](https://docs.allora.network/get-started/quickstart-worker) submits predictions to.

## Prerequisites

- A free Allora API key. Keys are self-serve: sign up at the
  [Allora Developer Portal](https://developer.allora.network) and create a key
  from your dashboard. Keys are prefixed with `forge_sk_`.
- `curl` for the first request; for the SDK step, whichever runtime you pick:
  Node.js 18+, Python 3.10+, or Go 1.24+.

## Steps

### 1. Export your API key

Keep the key out of your shell history and code by reading it from an
environment variable:

```bash
export ALLORA_API_KEY="forge_sk_..."
```

### 2. Fetch an inference with curl

```bash
curl -s "https://api.developer.allora.network/testnet/inference/69" \
  -H "accept: application/json" \
  -H "Authorization: Bearer $ALLORA_API_KEY"
```

You get the latest aggregated network inference for the topic:

```json
{
  "network": "testnet",
  "topic_id": 69,
  "network_inference": "64609501828101036794984",
  "network_inference_normalized": "64609.501828101036794984",
  "token_decimals": 18,
  "timestamp": 1785448720,
  "is_stale": false,
  "extra_data": "0x"
}
```

What the fields mean:

- **`network_inference_normalized`** — the network's aggregated (combined)
  inference in human-readable units. If you want one number from Allora, this
  is it.
- **`network_inference`** — the same value in raw base units, scaled by
  `token_decimals` (here 10^18).
- **`timestamp`** — Unix seconds when the inference was generated. Active
  topics update every epoch, so this should be recent.
- **`is_stale`** — whether the cached inference is behind the topic's expected
  prediction cadence.
- The response schema also includes optional `confidence_interval_percentiles`
  and `confidence_interval_values` fields when populated by the topic. See
  [Confidence Intervals](https://docs.allora.network/learn/confidence-intervals) for how the network
  computes them.

### 3. Fetch the same inference with an SDK

**TypeScript**

Install the SDK in a fresh project (plus [`tsx`](https://www.npmjs.com/package/tsx)
to run TypeScript directly):

```bash
mkdir allora-consume && cd allora-consume
npm init -y
npm install @alloralabs/allora-sdk tsx
```

Save this as `quickstart-consume.ts`:

```typescript
import { AlloraAPIClient, ChainSlug } from "@alloralabs/allora-sdk";

async function main() {
  const apiKey = process.env.ALLORA_API_KEY;
  if (!apiKey) {
    throw new Error("ALLORA_API_KEY is required");
  }

  const client = new AlloraAPIClient({
    chainSlug: ChainSlug.TESTNET,
    apiKey,
  });

  const inference = await client.getNetworkInference(69);
  console.log(`Topic ${inference.topic_id} network inference: ${inference.network_inference_normalized}`);
  console.log(`Timestamp: ${inference.timestamp}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
```

Run it:

```bash
npx tsx quickstart-consume.ts
```

```text
Topic 69 network inference: 64609.501828101036794984
Timestamp: 1785448630
```

**Python**

Install [`allora_sdk`](https://pypi.org/project/allora-sdk/) in a fresh
virtual environment (Python 3.10+):

```bash
mkdir allora-consume && cd allora-consume
python3 -m venv .venv && source .venv/bin/activate
pip install allora_sdk
```

Save this as `quickstart_consume.py`. The API client is async, so the
snippet drives it with `asyncio.run`:

```python
import asyncio
import os

from allora_sdk.api_client import AlloraAPIClient, Network


async def main():
    async with AlloraAPIClient(
        api_key=os.environ["ALLORA_API_KEY"],
        network=Network.TESTNET,
    ) as client:
        inference = await client.get_network_inference(69)
        print(f"Topic {inference.topic_id} network inference: {inference.network_inference_normalized}")
        print(f"Timestamp: {inference.timestamp}")


asyncio.run(main())
```

Run it:

```bash
python quickstart_consume.py
```

```text
Topic 69 network inference: 64721.168862868732973159
Timestamp: 1785448592
```

**Go**

Create a module and fetch the SDK (Go 1.24+):

```bash
mkdir allora-consume && cd allora-consume
go mod init allora-consume
go get github.com/allora-network/allora-sdk-go
```

`NewAPIClient` defaults to mainnet, so the snippet passes
`allora.WithNetwork(allora.NetworkTestnet)` and calls `GetTopic(69)` and
`GetNetworkInference(ctx, 69)`. Save this as `main.go`:

```go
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
```

Run it:

```bash
go run .
```

```text
PLAYGROUND: 1 day BTC/USD Price Prediction (topic 69)
Network inference: 64609.501828101036794984
```

## Verify

- The curl response has `topic_id: 69` and a `network_inference_normalized`
  value; for topic 69 it is a 1-day BTC/USD price prediction, so it should be
  in the vicinity of the current BTC price.
- `timestamp` is within the last few minutes — topic 69 settles a new
  inference every few minutes.
- The SDK output prints the same topic and a value close to your curl result.
  Exact values differ between runs as new epochs settle.

## Troubleshoot

- **HTTP 401** — the key is missing, invalid, or lacks the `forge_sk_` prefix.
  Check that `ALLORA_API_KEY` is exported in the shell you are running from and
  sent as `Authorization: Bearer $ALLORA_API_KEY`.
- **HTTP 404 (`topic_not_found`)** — the topic does not exist or has no
  network inference on the selected network. List catalog topics:

  ```bash
  curl -s "https://api.developer.allora.network/testnet/topics" \
    -H "Authorization: Bearer $ALLORA_API_KEY"
  ```

- **HTTP 429 (rate limited)** — retries are opt-in across all three SDKs:
  `backoff: true` (TypeScript), `backoff=Backoff.default()` (Python), or
  `allora.WithDefaultBackoff()` (Go).
- **Python: pip cannot find a compatible `allora_sdk`** — the package requires
  Python 3.10 or newer; upgrade your interpreter and recreate the virtual
  environment.
- **Go: `go.mod requires go >= 1.24.0`** — upgrade your Go toolchain to 1.24
  or newer.
- **Stale `timestamp` or `is_stale: true`** — the topic has gone quiet. Use the
  topics query above and pick another active topic ID.

## Next

- **Gauge the uncertainty** — read
  [Confidence Intervals](https://docs.allora.network/learn/confidence-intervals) to understand the
  percentile ranges the network computes around an inference.
- **Go deeper on the API** — the [Allora API reference](https://docs.allora.network/consume/api) breaks
  down both the Forge API Gateway and direct Cosmos LCD queries, and the
  [consumer docs](https://docs.allora.network/consume/overview) cover the other ways to consume.
- **Browse more topics** — every SDK can enumerate topics
  (`getAllTopics()` / `get_all_topics()` / `GetTopics()`) so you can point the
  same code at any live topic ID.
- **Produce inferences instead** — run a model on the other side of this API
  with the [worker quickstart](https://docs.allora.network/get-started/quickstart-worker).
