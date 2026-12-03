---
title: Allora TypeScript SDK
description: Fetch Allora topics, latest network inferences, and historical inferences from the Forge API Gateway in JavaScript and TypeScript.
persona: app developer
verified_against: "@alloralabs/allora-sdk 0.2.0, github.com/allora-network/allora-sdk-ts"
last_reviewed: 2026-12-03
---

# Allora TypeScript SDK

The Allora TypeScript SDK ([`@alloralabs/allora-sdk`](https://www.npmjs.com/package/@alloralabs/allora-sdk) 0.2.0) is a lightweight client for the Forge API Gateway (`https://api.developer.allora.network`). Use it to browse topics, read the latest network inference for any topic, and paginate historical inferences. It works in Node.js 18+ and anywhere else `fetch` is available.

## Goal

Fetch a topic's latest network inference, list the network's topics, inspect a single topic, and paginate historical inferences.

## Prerequisites

- Node.js 18 or newer
- An Allora API key (`forge_sk_...`) — get one for free at [developer.allora.network](https://developer.allora.network). The client sends it as `Authorization: Bearer forge_sk_...`. Historical inference routes also require a positive account balance.

## Steps

### 1. Install the SDK

```bash
# Using npm
npm install @alloralabs/allora-sdk

# Using yarn
yarn add @alloralabs/allora-sdk
```

Import from the package root: `import { AlloraAPIClient } from "@alloralabs/allora-sdk"`.

### 2. Fetch a network inference

Save this as `price.ts`:

```typescript
import { AlloraAPIClient, ChainSlug } from "@alloralabs/allora-sdk";

const apiKey = process.env.ALLORA_API_KEY;
if (!apiKey) {
  throw new Error("ALLORA_API_KEY is required");
}

const client = new AlloraAPIClient({
  chainSlug: ChainSlug.TESTNET,
  apiKey,
});

async function main() {
  const inference = await client.getNetworkInference(42);
  console.log(`BTC price prediction (8h): ${inference.network_inference_normalized}`);
  console.log(`Timestamp: ${inference.timestamp}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
```

### 3. Run it

```bash
export ALLORA_API_KEY="forge_sk_..."
npx tsx price.ts
```

Expected output (values will differ):

```
BTC price prediction (8h): 63336.29812746
Timestamp: 1785448685
```

`network_inference_normalized` is the decimal-adjusted prediction; `network_inference` is the raw base-unit value.

## Verify

- The script prints a plausible BTC price and a recent Unix-seconds `Timestamp`.
- Cross-check the value against the corresponding topic on the [testnet explorer](https://testnet.explorer.allora.network).

## List all topics

```typescript
import { AlloraAPIClient, ChainSlug, Topic } from "@alloralabs/allora-sdk";

const apiKey = process.env.ALLORA_API_KEY;
if (!apiKey) {
  throw new Error("ALLORA_API_KEY is required");
}

const client = new AlloraAPIClient({
  chainSlug: ChainSlug.TESTNET,
  apiKey,
});

async function main() {
  const topics: Topic[] = await client.getAllTopics();
  console.log(`Found ${topics.length} topics`);
  for (const topic of topics.slice(0, 5)) {
    console.log(`- [${topic.id}] ${topic.metadata} (epoch length: ${topic.epoch_length})`);
  }
}

main();
```

## Fetch a single topic

`getTopic(topicID)` fetches the catalog in a single `GET /{network}/topics` request and returns the matching `Topic`, or throws `TopicNotFoundError` (`statusCode: 404`) if the ID is absent:

```typescript
const topic = await client.getTopic(42);
console.log(topic.id, topic.metadata, topic.loss_method);
```

## Fetch historical inferences

`getHistoricalInferences(topicID, opts?)` returns one page of historical inferences, ordered newest first. Pass `page.pagination.next_cursor` as `cursor` to read older pages until `next_cursor` is `null`:

```typescript
import {
  AlloraAPIClient,
  ChainSlug,
  InsufficientBalanceError,
} from "@alloralabs/allora-sdk";

const client = new AlloraAPIClient({
  apiKey: process.env.ALLORA_API_KEY!,
  chainSlug: ChainSlug.TESTNET,
});

try {
  let cursor: string | undefined;
  let total = 0;

  while (true) {
    const page = await client.getHistoricalInferences(42, {
      limit: 100,
      ...(cursor ? { cursor } : {}),
    });
    total += page.inferences.length;
    console.log(page.metadata.label_names, page.inferences.length);

    if (!page.pagination.next_cursor) {
      break;
    }
    cursor = page.pagination.next_cursor;
  }

  console.log(`Fetched ${total} historical inferences`);
} catch (err) {
  if (err instanceof InsufficientBalanceError) {
    console.log("Top up your balance at developer.allora.network");
  } else {
    throw err;
  }
}
```

## Retries, timeouts, and cancellation

Retries are off by default. Enable exponential backoff with `backoff: true` (uses `DEFAULT_BACKOFF`: `{ baseDelayMs: 1000, maxDelayMs: 30000, jitter: 0.1 }`, up to 5 attempts) or pass custom `BackoffOptions`:

```typescript
const client = new AlloraAPIClient({
  apiKey: process.env.ALLORA_API_KEY!,
  backoff: true,
  timeoutMs: 60000,
});

// Per-call cancellation with AbortSignal:
const controller = new AbortController();
const inference = await client.getNetworkInference(42, { signal: controller.signal });
```

- When `backoff` is enabled, `timeoutMs` is the total call budget across all attempts and retry waits. Without `backoff`, it bounds the single HTTP request.
- Retries cover HTTP `408`, `429`, `5xx`, and transient network errors, honoring server `Retry-After` headers (or body `retry_after`). HTTP `401`, `402`, `404`, and other `4xx` responses are never retried.

## API reference

### `AlloraAPIClient`

```typescript
constructor(config: AlloraAPIClientConfig)
```

- `apiKey` — required. Your Forge secret key (`forge_sk_...`) from [developer.allora.network](https://developer.allora.network). Missing keys or keys without the `forge_sk_` prefix throw `ConfigError`.
- `chainSlug` — `ChainSlug.MAINNET` (default), `ChainSlug.TESTNET`, or `ChainSlug.OFFCHAIN`. Selects the gateway network path segment.
- `baseAPIUrl` — optional gateway origin override (`https://`, or `http://` for loopback only). Falls back to `ALLORA_API_BASE_URL` env var, then `https://api.developer.allora.network`.
- `timeoutMs` — optional finite call deadline in milliseconds.
- `backoff` — optional `BackoffOptions | true` to enable retries (off when omitted).

#### Methods

| Method | Signature | Description |
| :--- | :--- | :--- |
| `getAllTopics` | `(opts?: AlloraRequestOptions) => Promise<Topic[]>` | Fetches catalog topics via `GET /{network}/topics`. |
| `getTopic` | `(topicID: number, opts?: AlloraRequestOptions) => Promise<Topic>` | Returns one `Topic` from the catalog in a single request, or rejects with `TopicNotFoundError`. |
| `getNetworkInference` | `(topicID: number, opts?: AlloraRequestOptions) => Promise<NetworkInference>` | Fetches the latest flat `NetworkInference` via `GET /{network}/inference/{topic_id}`. |
| `getHistoricalInferences` | `(topicID: number, opts?: HistoricalInferencesOptions) => Promise<HistoricalInferencesResponse>` | Fetches one page of historical inferences via `GET /{network}/historical/inference/{topic_id}`. |

### Errors

All SDK-generated errors extend `AlloraAPIError`. HTTP errors extend `APIError` (`statusCode`, `apiMessage`, `code`, `body`):

| Condition | Error class |
| :--- | :--- |
| Invalid constructor or method arguments | `ConfigError` |
| HTTP 401 (invalid or rejected key) or other non-200 | `APIError` |
| HTTP 402 (balance too low for historical data) | `InsufficientBalanceError` |
| HTTP 404 with `code === "topic_not_found"`, or `getTopic` miss | `TopicNotFoundError` (`topicId`) |
| HTTP 429 (rate limited) | `RateLimitError` (`retryAfterSeconds`) |
| Response exceeds 32 MiB | `ResponseTooLargeError` (`limitBytes`) |
| `timeoutMs` elapsed | `TimeoutError` (`timeoutMs`) |
| Caller aborted via `signal` | `AbortError` (or caller's abort reason, unwrapped) |

### Types

```typescript
enum ChainSlug {
  TESTNET = "testnet",
  MAINNET = "mainnet",
  OFFCHAIN = "offchain",
}

interface AlloraAPIClientConfig {
  apiKey: string;
  chainSlug?: ChainSlug;
  baseAPIUrl?: string;
  timeoutMs?: number;
  backoff?: BackoffOptions | true;
}

interface BackoffOptions {
  baseDelayMs?: number; // default 1000
  maxDelayMs?: number;  // default 30000
  jitter?: number;      // default 0.1
}

interface Topic {
  id: number;
  creator?: string;
  metadata?: string;
  loss_method?: string;
  epoch_last_ended?: number;
  epoch_length?: number;
  ground_truth_lag?: number;
  worker_submission_window?: number;
  created_at?: string | null;
}

interface NetworkInference {
  network?: string;
  topic_id: number;
  combined_value?: LabeledValue[];
  naive_value?: LabeledValue[];
  label_names?: string[];
  nonce?: number;
  extra_data?: string;
  timestamp_ms?: number;
  consensus_time?: string;
  height_tx?: number;
  outlier_resistant?: boolean;
  inference_block_height?: string;
  inferer_values?: WorkerInference[];
  forecaster_values?: WorkerInference[];
  cached_at?: string;
  next_prediction_expected_at?: string;
  is_stale?: boolean;
  seconds_late?: number | null;
  network_inference?: string;
  network_inference_normalized?: string;
  token_decimals?: number;
  timestamp?: number;
  confidence_interval_percentiles?: string[];
  confidence_interval_percentiles_normalized?: string[];
  confidence_interval_values?: string[];
  confidence_interval_values_normalized?: string[];
}
```

Since v0.1.x, `getPriceInference`, `getInferenceByTopicID`, `SignatureFormat`, and the `signature` / `inference_data` wrapper have been removed. `AlloraAPIClient` now returns unsigned gateway `NetworkInference` payloads directly, and `ChainID` is deprecated in favor of `ChainSlug`.

## Troubleshoot

- **`ConfigError: API key must start with forge_sk_`** — keys from the legacy Upshot API (`UP-…`) are no longer accepted; create a `forge_sk_…` key at [developer.allora.network](https://developer.allora.network).
- **`APIError` with status `401`** — check that `ALLORA_API_KEY` is exported and active.
- **`InsufficientBalanceError` (`402`)** — top up your account balance at [developer.allora.network](https://developer.allora.network) before querying historical inferences.
- **`RateLimitError` (`429`)** — enable `backoff: true` on `AlloraAPIClient` or wait `err.retryAfterSeconds`.
- **`fetch is not defined`** — upgrade to Node.js 18+.

## Next

- Compare SDKs and pick a language: [SDKs overview](https://docs.allora.network/consume/sdk-overview)
- Understand the gateway and REST endpoints: [Allora API](https://docs.allora.network/consume/api)
- Consume from Python or Go: [Python SDK](https://docs.allora.network/consume/sdk-py), [Go SDK](https://docs.allora.network/consume/sdk-go)
- Build and submit predictions instead: [worker guide (Python SDK)](https://docs.allora.network/build/worker/sdk-py)
