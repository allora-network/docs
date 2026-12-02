---
title: Allora TypeScript SDK
description: Fetch Allora topics, network inferences, and signed price predictions from JavaScript and TypeScript applications.
persona: app developer
verified_against: "@alloralabs/allora-sdk 0.1.1 (latest release on npm), github.com/allora-network/allora-sdk-ts"
last_reviewed: 2026-07-30
---

# Allora TypeScript SDK

The Allora TypeScript SDK ([`@alloralabs/allora-sdk`](https://www.npmjs.com/package/@alloralabs/allora-sdk)) is a lightweight client for the Allora API. Use it to browse topics, read the latest network inference for any topic, and fetch signed price predictions ready for on-chain (EVM) consumption. It works in Node.js 18+ and anywhere else `fetch` is available.

## Goal

Fetch a signed BTC price prediction, list the network's topics, and read the latest network inference for a specific topic.

## Prerequisites

- Node.js 18 or newer
- An Allora API key — get one for free at [developer.allora.network](https://developer.allora.network)

## Steps

### 1. Install the SDK

```bash
# Using npm
npm install @alloralabs/allora-sdk

# Using yarn
yarn add @alloralabs/allora-sdk
```

Import from the package root: `from '@alloralabs/allora-sdk'`. The `@alloralabs/allora-sdk/v2` subpath used by older examples no longer resolves as of v0.1.1 and fails with `ERR_PACKAGE_PATH_NOT_EXPORTED`.

### 2. Fetch a signed price prediction

Save this as `price.ts`:

```typescript
import {
  AlloraAPIClient,
  ChainSlug,
  PriceInferenceToken,
  PriceInferenceTimeframe,
} from "@alloralabs/allora-sdk";

const apiKey = process.env.ALLORA_API_KEY;
if (!apiKey) {
  throw new Error("ALLORA_API_KEY is required");
}

const client = new AlloraAPIClient({
  chainSlug: ChainSlug.TESTNET,
  apiKey,
});

async function main() {
  const inference = await client.getPriceInference(
    PriceInferenceToken.BTC,
    PriceInferenceTimeframe.EIGHT_HOURS,
  );
  console.log(`BTC price prediction (8h): ${inference.inference_data.network_inference_normalized}`);
  console.log(`Signature: ${inference.signature}`);
}

main();
```

### 3. Run it

```bash
export ALLORA_API_KEY="<your key from developer.allora.network>"
npx tsx price.ts
```

Expected output (values will differ):

```
BTC price prediction (8h): 63336.29812746
Signature: 0x4c7c574aff854cae2cd89810b48a3427d6c6c0c392a5a86ff71a0a2be9a0714f72236d8cdea687a29aa262ed540d19a52be50ba33a577ccdffa75654695e0d131b
```

`network_inference_normalized` is the decimal-adjusted prediction; `network_inference` is the raw fixed-point value. The `signature` covers the inference payload in the requested `SignatureFormat`, so a smart contract can verify the data on-chain.

## Verify

- The script prints a plausible BTC price and a `0x…` signature.
- Cross-check the value against the corresponding topic on the [testnet explorer](https://testnet.explorer.allora.network).

## List all topics

```typescript
import { AlloraAPIClient, ChainSlug, AlloraTopic } from "@alloralabs/allora-sdk";

const apiKey = process.env.ALLORA_API_KEY;
if (!apiKey) {
  throw new Error("ALLORA_API_KEY is required");
}

const client = new AlloraAPIClient({
  chainSlug: ChainSlug.TESTNET,
  apiKey,
});

async function main() {
  const topics: AlloraTopic[] = await client.getAllTopics();
  console.log(`Found ${topics.length} topics`);
  for (const topic of topics.filter((t) => t.is_active).slice(0, 5)) {
    console.log(`- [${topic.topic_id}] ${topic.topic_name} (workers: ${topic.worker_count})`);
  }
}

main();
```

Output:

```
Found 73 topics
- [42] BTC/USD - 8h Price Prediction (workers: 12)
- [37] SOL/USD - 5min Price Prediction (workers: 3)
- [38] SOL/USD - 8h Price Prediction (workers: 17)
- [41] ETH/USD - 8h Price Prediction (workers: 16)
- [64] 8h BTC/USD Log-Return Prediction (5min Updates) (workers: 2)
```

## Read the inference for any topic

Any topic ID from `getAllTopics()` works — not just the price prediction topics:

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
  // Topic 42 is the BTC/USD 8-hour price prediction topic on testnet
  const inference = await client.getInferenceByTopicID(42);
  console.log(`Network inference: ${inference.inference_data.network_inference_normalized}`);
  console.log(`Topic ID: ${inference.inference_data.topic_id}`);
  console.log(`Timestamp: ${inference.inference_data.timestamp}`);
}

main();
```

Output:

```
Network inference: 64665.180764847867167991
Topic ID: 42
Timestamp: 1785448685
```

## API reference

### `AlloraAPIClient`

```typescript
constructor(config: AlloraAPIClientConfig)
```

- `chainSlug` — `ChainSlug.TESTNET` or `ChainSlug.MAINNET`. Selects which chain's topics are queried. Defaults to mainnet when omitted.
- `apiKey` — required. Your API key from [developer.allora.network](https://developer.allora.network) (free, self-serve). The client throws if it is missing; read it from an environment variable such as `ALLORA_API_KEY` rather than hardcoding it.
- `baseAPIUrl` — optional API base URL. Defaults to `https://api.upshot.xyz/v2`; `https://api.allora.network/v2` serves the same API and also works here.

#### `getAllTopics()`

```typescript
async getAllTopics(): Promise<AlloraTopic[]>
```

Fetches every topic on the selected chain, following pagination automatically.

#### `getInferenceByTopicID(topicID, signatureFormat?)`

```typescript
async getInferenceByTopicID(
  topicID: number,
  signatureFormat: SignatureFormat = SignatureFormat.ETHEREUM_SEPOLIA
): Promise<AlloraInference>
```

Fetches the latest network inference for a topic, signed in the requested format.

#### `getPriceInference(asset, timeframe, signatureFormat?)`

```typescript
async getPriceInference(
  asset: PriceInferenceToken,
  timeframe: PriceInferenceTimeframe,
  signatureFormat: SignatureFormat = SignatureFormat.ETHEREUM_SEPOLIA
): Promise<AlloraInference>
```

Fetches the latest price prediction for an asset/timeframe pair — a convenience wrapper over the corresponding price topic.

### Enums

```typescript
enum ChainSlug {
  TESTNET = "testnet",
  MAINNET = "mainnet",
}

enum ChainID {
  TESTNET = "allora-testnet-1",
  MAINNET = "allora-mainnet-1",
}

enum PriceInferenceToken {
  BTC = "BTC",
  ETH = "ETH",
}

enum PriceInferenceTimeframe {
  FIVE_MIN = "5m",
  EIGHT_HOURS = "8h",
}

enum SignatureFormat {
  ETHEREUM_SEPOLIA = "ethereum-11155111",
}
```

### Interfaces

```typescript
interface AlloraAPIClientConfig {
  chainSlug?: ChainSlug;
  apiKey: string;
  baseAPIUrl?: string;
}

interface AlloraTopic {
  topic_id: number;
  topic_name: string;
  description?: string | null;
  epoch_length: number;
  ground_truth_lag: number;
  loss_method: string;
  worker_submission_window: number;
  worker_count: number;
  reputer_count: number;
  total_staked_allo: number;
  total_emissions_allo: number;
  is_active: boolean | null;
  updated_at: string;
}

interface AlloraInferenceData {
  network_inference: string;
  network_inference_normalized: string;
  confidence_interval_percentiles: string[];
  confidence_interval_percentiles_normalized: string[];
  confidence_interval_values: string[];
  confidence_interval_values_normalized: string[];
  topic_id: string;
  timestamp: number;
  extra_data: string;
}

interface AlloraInference {
  signature: string;
  inference_data: AlloraInferenceData;
}
```

The `confidence_interval_*` fields are declared on `AlloraInferenceData` but the consumer endpoints do not currently populate them — guard against `undefined` before using them. Responses additionally carry a `token_decimals` field that is not yet part of the declared type.

## Troubleshoot

- **`ERR_PACKAGE_PATH_NOT_EXPORTED: Package subpath './v2' is not defined`** — you are importing from `@alloralabs/allora-sdk/v2`. Since v0.1.1 the client is exported from the package root: `import { AlloraAPIClient } from '@alloralabs/allora-sdk'`.
- **`fetch is not defined`** — the SDK relies on the global `fetch` API; upgrade to Node.js 18+.
- **HTTP 401/403 errors** — check that `ALLORA_API_KEY` is set and valid. Free keys are available at [developer.allora.network](https://developer.allora.network).
- **HTTP 429 (rate limited)** — you are exceeding your key's rate limits; add retry with backoff.
- **Empty or missing fields on the inference** — see the Callout above: only `network_inference`, `network_inference_normalized`, `topic_id`, `timestamp`, and `extra_data` are currently returned in `inference_data`.

## Next

- Compare SDKs and pick a language: [SDKs overview](https://docs.allora.network/consume/sdk-overview)
- Understand the underlying REST endpoints: [Allora API](https://docs.allora.network/consume/api)
- Consume from Python or Go: [Python SDK](https://docs.allora.network/consume/sdk-py), [Go SDK](https://docs.allora.network/consume/sdk-go)
- Build and submit predictions instead: [worker guide (Python SDK)](https://docs.allora.network/build/worker/sdk-py)
