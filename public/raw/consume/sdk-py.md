---
title: Allora Python SDK
description: Submit ML predictions with AlloraWorker, make typed chain queries with AlloraRPCClient, and read topics and inferences with AlloraAPIClient.
persona: ML builder
verified_against: allora_sdk 1.6.0 (PyPI), github.com/allora-network/allora-sdk-py
last_reviewed: 2026-12-03
---

# Allora Python SDK

The Allora Python SDK ([`allora_sdk`](https://pypi.org/project/allora-sdk/)) lets you submit machine learning predictions, query blockchain data, and access network inference results. It is organized in three layers:

| Layer | Class | Use it to |
| :--- | :--- | :--- |
| Worker | `AlloraWorker` | Submit your ML model's predictions to Allora topics. Handles wallet creation, registration, transactions, and retries so you can focus on model engineering. |
| RPC client | `AlloraRPCClient` | Make typed queries and send transactions directly to the Allora chain over gRPC or REST, and subscribe to chain events over WebSocket. |
| API client | `AlloraAPIClient` | Read topics and network inference results over HTTPS from the Allora API. No wallet required. |

## Goal

Run a minimal inference worker that submits predictions to Allora's testnet sandbox topic (topic ID 69), then use the RPC and API clients to read data back from the network.

## Prerequisites

- Python 3.10–3.13
- An Allora API key (`forge_sk_...`) — get one for free at [developer.allora.network](https://developer.allora.network). On testnet, the worker uses it to automatically request ALLO gas from the Forge faucet.

## Steps

### 1. Install the SDK

```bash
pip install allora_sdk
```

This also installs the SDK's [command-line tools](#command-line-tools).

### 2. Write the worker

Save this as `worker.py`, replacing the body of `run_model` with your model's prediction logic:

```python
import asyncio
import os

from allora_sdk import AlloraNetworkConfig, AlloraWorker, RunContext

async def run_model(ctx: RunContext) -> float:
    # Your ML model's prediction logic goes here
    return 123.45

async def main():
    worker = AlloraWorker.inferer(
        run=run_model,
        topic_id=69,
        network=AlloraNetworkConfig.testnet(),
        api_key=os.environ["ALLORA_API_KEY"],
    )
    async for result in worker.run():
        if isinstance(result, Exception):
            print(f"Inference worker error: {result}")
        else:
            print(f"Prediction submitted to Allora: {result.submission}")

asyncio.run(main())
```

In a Jupyter or Colab notebook, an event loop is already running: call `await main()` instead of `asyncio.run(main())`.

### 3. Run it

```bash
export ALLORA_API_KEY="forge_sk_..."
python worker.py
```

On the first run, the worker walks you through network onboarding automatically:

- It connects to Allora's **testnet**, where no real funds are exchanged.
- It asks for a wallet mnemonic — press **Enter** to have one generated for you. Your identity (an `allo...` address) is saved to a `.allora_key` file in the working directory and reused on later runs.
- If the wallet's balance is low, it requests a small amount of ALLO — the network's gas currency — from the testnet faucet, using your API key.
- It registers the worker on [Allora's sandbox topic (ID 69)](https://testnet.explorer.allora.network/topics/69), a topic for newcomers to verify their setup. **There are no penalties for submitting inaccurate inferences to this topic.**

The worker then listens for the topic's submission windows and calls your `run_model` function each time one opens, submitting the returned value on-chain. Press Ctrl-C once for a graceful shutdown.

### Advanced configuration

`AlloraWorker.inferer()` accepts more options when you need finer control:

```python
import os

from allora_sdk import AlloraNetworkConfig, AlloraWorker, FeeTier, RunContext
from allora_sdk.rpc_client.config import AlloraWalletConfig

def my_model(ctx: RunContext) -> float:
    # Your ML model's prediction logic goes here
    return 123.45

worker = AlloraWorker.inferer(
    # Prediction function: sync or async, returning a float or str
    run=my_model,

    # Bring your own wallet instead of the auto-generated `.allora_key` identity
    wallet=AlloraWalletConfig(mnemonic=os.environ["ALLORA_WALLET_MNEMONIC"]),

    # Network helpers: AlloraNetworkConfig.testnet(), .mainnet(), .local() --
    # or specify the options directly:
    network=AlloraNetworkConfig(
        chain_id="allora-testnet-1",
        url="grpc+https://allora-grpc.testnet.allora.network:443",
        websocket_url="wss://allora-rpc.testnet.allora.network/websocket",
        fee_denom="uallo",
    ),

    # Topic to submit predictions to
    topic_id=69,

    # Used to fetch ALLO for gas fees from the faucet on testnet
    api_key=os.environ["ALLORA_API_KEY"],

    # How much to pay to prioritize inclusion within an epoch:
    # FeeTier.ECO, FeeTier.STANDARD (default), or FeeTier.PRIORITY
    fee_tier=FeeTier.PRIORITY,

    # Seconds between polls for open submission windows (default 120)
    polling_interval=120,

    # Verbose logging
    debug=True,
)
```

## Verify

- Your terminal should log the worker's wallet address and balance, then print `Prediction submitted to Allora: ...` each time a submission window for the topic opens.
- Open [testnet.explorer.allora.network/topics/69](https://testnet.explorer.allora.network/topics/69) and look for your worker's `allo...` address among the topic's workers.

## AlloraRPCClient: typed chain queries and transactions

`AlloraRPCClient` is the low-level blockchain client the worker is built on. It exposes typed query clients for the chain's modules (`emissions`, `mint`, `auth`, `bank`, `tendermint`, `tx`), transaction submission with fee estimation and signing, and WebSocket event subscriptions via `client.events`.

The wire protocol is chosen by the URL scheme in the network config: `grpc+http(s)://` uses gRPC, `rest+http(s)://` uses the Cosmos-LCD REST API.

### Initialize

```python
import os

from allora_sdk import AlloraRPCClient
from allora_sdk.rpc_client.config import AlloraWalletConfig

# Presets for common networks
client = AlloraRPCClient.testnet()
# client = AlloraRPCClient.mainnet()
# client = AlloraRPCClient.local()

# A wallet is only needed to send transactions -- queries work without one
client = AlloraRPCClient.testnet(
    wallet=AlloraWalletConfig(mnemonic=os.environ["ALLORA_WALLET_MNEMONIC"]),
)

# Or configure entirely from environment variables:
#   CHAIN_ID, RPC_ENDPOINT, WEBSOCKET_ENDPOINT, FORGE_URL, FEE_DENOM,
#   FEE_MIN_GAS_PRICE, and PRIVATE_KEY / MNEMONIC / MNEMONIC_FILE / ADDRESS_PREFIX
client = AlloraRPCClient.from_env()
```

### Query the chain

Queries take typed protobuf request objects and return typed responses:

```python
import asyncio

from allora_sdk import AlloraRPCClient
from allora_sdk.rpc_client.protos.cosmos.base.tendermint.v1beta1 import GetLatestBlockRequest

async def main():
    client = AlloraRPCClient.testnet()
    response = await client.tendermint.query.get_latest_block(GetLatestBlockRequest())
    print(f"Current block height: {response.sdk_block.header.height}")

asyncio.run(main())
```

Allora-specific queries live under `client.emissions.query` (topics, registrations, nonces, network inferences), with matching request/response types in the SDK's `rpc_client.protos` modules. When a wallet is configured, `client.emissions.tx` submits transactions such as worker registration (`register`) and inference submission (`insert_worker_payload`) — these are the same calls `AlloraWorker` makes for you.

## AlloraAPIClient: topics and inferences over REST

`AlloraAPIClient` is a slim, fully asynchronous HTTP client for the Forge API Gateway (`https://api.developer.allora.network`). Use it to browse catalog topics, fetch the latest network inference for a topic, and paginate historical inferences without touching the chain directly.

You will need a Forge API key (`forge_sk_...`) from [developer.allora.network](https://developer.allora.network).

```python
import asyncio
import os

from allora_sdk.api_client import (
    AlloraAPIClient,
    APIError,
    Backoff,
    InsufficientBalanceError,
    Network,
)


async def main():
    async with AlloraAPIClient(
        api_key=os.environ["ALLORA_API_KEY"],
        network=Network.TESTNET,  # defaults to Network.MAINNET
        backoff=Backoff.default(),  # opt-in retries for 408, 429, 5xx, and transient errors
    ) as client:
        try:
            topics = await client.get_all_topics()
            print(f"Found {len(topics)} topics")
            if not topics:
                return

            topic = await client.get_topic(topics[0].id)
            inference = await client.get_network_inference(topic.id)
            print(f"Latest network inference: {inference.network_inference_normalized}")

            try:
                page = await client.get_historical_inferences(topic.id, limit=10)
                for row in page.inferences:
                    print(row.timestamp_utc, row.combined_value)
            except InsufficientBalanceError:
                print("Top up your balance at developer.allora.network for historical data")
        except APIError as err:
            print(f"API error {err.status_code}: {err.message}")


asyncio.run(main())
```

- `get_all_topics()` returns a list of `Topic` models (`id`, `metadata`, `loss_method`, `epoch_length`, `epoch_last_ended`, `ground_truth_lag`, `worker_submission_window`, `creator`, `created_at`).
- `get_topic(topic_id)` scans the catalog in one `GET /{network}/topics` request and returns the matching `Topic` (raising `TopicNotFoundError` if absent).
- `get_network_inference(topic_id)` returns a flat `NetworkInference` model (`topic_id`, `network_inference_normalized`, `network_inference`, `combined_value`, `naive_value`, `is_stale`, `timestamp`, and related fields).
- `get_historical_inferences(topic_id, limit=..., cursor=...)` returns a cursor-paginated `HistoricalInferencesPage` (pass `page.pagination.next_cursor` as `cursor` for older pages; requires a positive account balance or raises `InsufficientBalanceError`).
- `AlloraAPIClient` defaults to `Network.MAINNET`; pass `network=Network.TESTNET` (or `Network.OFFCHAIN`) for other networks, and `backoff=Backoff.default()` (or `Backoff(...)`) to enable retries (off by default). Typed exceptions (`TopicNotFoundError`, `InsufficientBalanceError`, `RateLimitError`, `APIError`) all subclass `AlloraAPIError`.

## Command-line tools

Installing `allora_sdk` also puts two utilities on your `PATH`:

- **`allora-export-txs`** — exports a worker's inference transactions to a CSV file:

  ```bash
  allora-export-txs --address <allo1...> --output_file transactions.csv
  ```

- **`allora-topic-lifecycle-visualizer`** — given a log file produced by `AlloraWorker`, plots the phases of a topic's lifecycle over the logged block range:

  ```bash
  allora-topic-lifecycle-visualizer --log_file worker.log
  ```

Run either tool with `-h` for all options.

## Troubleshoot

- **`RuntimeError: asyncio.run() cannot be called from a running event loop`** — you are in a notebook (Jupyter/Colab), where an event loop is already running. Replace `asyncio.run(main())` with `await main()`.
- **Worker prompts `Mnemonic:` on startup** — no wallet was configured and no `.allora_key` file exists yet. Press Enter to generate a fresh identity, or paste an existing mnemonic. Back up the resulting `.allora_key` file; delete it to start over with a new identity.
- **Faucet quota exhausted (`429`)** — the Forge testnet faucet is rate-limited per user, address, and network. The worker logs when the next payout is allowed and keeps running while waiting out the cooldown, or you can send ALLO from another wallet or request funds manually at [forge.allora.network/faucet](https://forge.allora.network/faucet).
- **gRPC `StatusCode.UNIMPLEMENTED` with `unknown service emissions.vN.QueryService`** — the network has been upgraded to a newer protobuf revision than the one bundled with your installed SDK release. Upgrade with `pip install --upgrade allora_sdk`; if the newest release still fails, the deployed network is ahead of the latest SDK release — check the [SDK issue tracker](https://github.com/allora-network/allora-sdk-py/issues).
- **HTTP errors from `api.developer.allora.network`** — check that `ALLORA_API_KEY` is set, starts with `forge_sk_`, and is active at [developer.allora.network](https://developer.allora.network). A `402` (`InsufficientBalanceError`) on historical queries means your account balance needs a top-up.

## Next

- Find a topic to predict on: [existing topics](https://docs.allora.network/build/forge/topics)
- Productionize your worker: [deploy a worker with Docker](https://docs.allora.network/build/worker/containerize)
- Consume inferences from your app: [Allora API endpoint](https://docs.allora.network/consume/api), the [TypeScript SDK](https://docs.allora.network/consume/sdk-ts), or the [Go SDK](https://docs.allora.network/consume/sdk-go)
- Train and deploy a model end to end with the [Forge Builder Kit](https://github.com/allora-network/allora-forge-builder-kit)
