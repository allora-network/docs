---
title: "Allora API: How to Query Data of Existing Topics"
description: The Allora API provides an interface to query real-time on-chain data of the latest inferences made by workers.
persona: App developer
verified_against: Forge API Gateway (api.developer.allora.network) and Cosmos LCD emissions/v10
last_reviewed: 2026-12-03
---

# Allora API: How to Query Data of Existing Topics

The **Allora API** provides an interface to query real-time on-chain data of the latest inferences made by workers. Here's an explanation of how it works using the example endpoint:

## API Authentication

To access the Forge API Gateway (`https://api.developer.allora.network`), authenticate requests with a Forge API key.

### Obtaining an API Key

API keys are self-serve: sign up for a free account at the [Allora Developer Portal](https://developer.allora.network) and create an API key from your dashboard. API keys are prefixed with `forge_sk_`.

The same `forge_sk_` key works for both the Forge API Gateway (`https://api.developer.allora.network`, via `Authorization: Bearer`) and the Atlas data platform (`https://forge-data.allora.run/api`, via `X-API-Key`).

### Using an API Key

Include your key in gateway requests using the `Authorization: Bearer` header:

```bash
export ALLORA_API_KEY="forge_sk_..."

# List catalog topics for mainnet, testnet, or offchain
curl -s "https://api.developer.allora.network/testnet/topics" \
  -H "accept: application/json" \
  -H "Authorization: Bearer $ALLORA_API_KEY"

# Fetch the latest inference for a topic
curl -s "https://api.developer.allora.network/testnet/inference/69" \
  -H "accept: application/json" \
  -H "Authorization: Bearer $ALLORA_API_KEY"

# Fetch historical inferences (requires a positive account balance)
curl -s "https://api.developer.allora.network/testnet/historical/inference/69?limit=10" \
  -H "accept: application/json" \
  -H "Authorization: Bearer $ALLORA_API_KEY"
```

Replace `testnet` with `mainnet` or `offchain` as needed, and `69` with the topic ID you want to query.

### Forge API Gateway Response (`NetworkInference`)

`GET /{network}/inference/{topic_id}` returns a flat `NetworkInference` JSON object directly at the top level (no `network_inferences` wrapper):

```json
{
  "network": "testnet",
  "topic_id": 69,
  "combined_value": [{ "label_name": "y", "value": "63336.29812746" }],
  "naive_value": [{ "label_name": "y", "value": "63310.12000000" }],
  "label_names": ["y"],
  "nonce": 1349577,
  "extra_data": "",
  "timestamp_ms": 1785448685123,
  "consensus_time": "2026-07-14T10:40:00Z",
  "height_tx": 1349578,
  "inference_block_height": "1349577",
  "inferer_values": [
    { "worker": "allo1...", "values": [{ "label_name": "y", "value": "63340.50" }] }
  ],
  "forecaster_values": [],
  "cached_at": "2026-07-14T10:40:45Z",
  "next_prediction_expected_at": "2026-07-14T10:45:00Z",
  "is_stale": false,
  "seconds_late": null,
  "network_inference": "63336298127460000000000",
  "network_inference_normalized": "63336.29812746",
  "token_decimals": 18,
  "timestamp": 1785448685,
  "confidence_interval_percentiles": ["..."],
  "confidence_interval_percentiles_normalized": ["..."],
  "confidence_interval_values": ["..."],
  "confidence_interval_values_normalized": ["..."]
}
```

Use `network_inference_normalized` for human-readable prices (and `confidence_interval_values_normalized` for normalized confidence bounds); `network_inference` is the raw base-unit integer.

### API Key Security

Your API key is a sensitive credential that should be kept secure. Do not share your API key or commit it to version control systems. Instead, use environment variables or secure credential storage mechanisms to manage your API key.

```javascript
// Example of using an environment variable for API key
const apiKey = process.env.ALLORA_API_KEY;
```

### Rate Limiting

API requests are subject to rate limiting. If you exceed the rate limit, you will receive a 429 Too Many Requests response. To avoid rate limiting issues, consider implementing retry logic with exponential backoff in your applications.

## Direct Cosmos LCD Endpoints

If you query an Allora chain node's Cosmos REST / LCD interface directly (instead of the Forge API Gateway above), the endpoint returns a nested `network_inferences` envelope:

**Generic**: `https://allora-api.testnet.allora.network/emissions/{version_number}/latest_network_inferences/{topic_id}`

**Example**: `https://allora-api.testnet.allora.network/emissions/v10/latest_network_inferences/1`

Where:
- "v10" is the `emissions` API version, which depends on the deployed chain version of the network you are querying (testnet = `v10`, mainnet = `v9`). See [Networks](https://docs.allora.network/reference/networks) for the current version per network.
- "1" represents the topic ID

An **outlier-resistant** variant is available for single-label regression topics:

**Outlier-resistant**: `https://allora-api.testnet.allora.network/emissions/v10/latest_network_inferences_outlier_resistant/{topic_id}`

Sample Direct Cosmos REST / LCD Response (single-output regression topic, separate from the flat Forge Gateway HTTP response above):

```json
{
  "network_inferences": {
    "topic_id": "1",
    "nonce": "1349577",
    "combined_value": [
      { "label_id": 1, "label_name": "y", "value": "2605.533879185080648394998043723508" }
    ],
    "inferer_values": [
      {
        "worker": "allo102ksu3kx57w0mrhkg37kvymmk2lgxqcan6u7yn",
        "values": [
          { "label_id": 1, "label_name": "y", "value": "2611.01109296" }
        ]
      },
      {
        "worker": "allo10q6hm2yae8slpvvgmxqrcasa30gu5qfysp4wkz",
        "values": [
          { "label_id": 1, "label_name": "y", "value": "2661.505295679922" }
        ]
      }
    ],
    "forecaster_values": [
      {
        "worker": "allo1za8r9v0st4ntfyeka23qs5wvd7mvsnzhztupk0",
        "values": [
          { "label_id": 1, "label_name": "y", "value": "2610.160000000000000000000000000000" }
        ]
      }
    ],
    "naive_value": [
      { "label_id": 1, "label_name": "y", "value": "2605.533879185080648394998043723508" }
    ],
    "one_out_inferer_values": [
      {
        "withheld_inferer": "allo102ksu3kx57w0mrhkg37kvymmk2lgxqcan6u7yn",
        "combined_inference": [
          { "label_id": 1, "label_name": "y", "value": "2570.859434973857748387096774193548" }
        ]
      }
    ],
    "one_out_forecaster_values": [],
    "one_in_forecaster_values": [],
    "one_out_inferer_forecaster_values": []
  },
  "inference_block_height": "1349577"
}
```

Since v0.17.0 the network inference is returned as a **labeled bundle**. Every value carries a `label_id` and `label_name`. A **single-output** topic (like the one above) always uses the canonical label `y`, so each array holds a single entry. A **multi-output / classification** topic returns one entry per label — for example `combined_value` might contain `{ "label_name": "up", ... }`, `{ "label_name": "down", ... }`, and `{ "label_name": "flat", ... }`.

Please be aware that there may be some expected volatility in predictions due to the nascency of the network and the more forgiving testnet configurations currently in place. We are actively working on implementing an outlier protection mechanism, which will be applied at the consumer layer and tailored to individual use cases in the near future.

## Breaking Down the Response

Below is an explanation of the important fields in the JSON output. Every inference value is **labeled** (`label_id` + `label_name` + `value`); single-output topics use the canonical label `y`.

### `topic_id`
In this case, "1" represents the topic being queried. [Topics](https://docs.allora.network/operate/topics/create) define the context and rules for a particular inference.

### `combined_value`
The **combined value** is an optimized inference that represents a collective intelligence approach, taking both worker submissions and forecast data into account.

> If you are looking to just get one value or number from Allora for a data oracle, this is the one to take (for a single-output topic, the entry labeled `y`).

### `inferer_values`
Workers in the network submit their inferences, each represented by an `allo` address and one value per label. For example:

```json
{
    "worker": "allo102ksu3kx57w0mrhkg37kvymmk2lgxqcan6u7yn",
    "values": [
        { "label_id": 1, "label_name": "y", "value": "2611.01109296" }
    ]
}
```

Each worker submits values based on their own models. These individual submissions contribute to both the naive and combined values. The combined value gives higher weighting to more reliable workers, based on performance or other criteria.

### `forecaster_values`
The forecast-implied inferences, one per forecaster. A [forecast-implied inference](https://docs.allora.network/learn/inference-synthesis#forecast-implied-inferences) uses forecasted losses and worker inferences to produce a predicted value, weighted by how accurately each forecaster predicted losses in previous epochs.

### `naive_value`
The **naive value** omits all forecast-implied inferences from the weighted average by setting their weights to zero. It is used to quantify the contribution of the forecasting task to network accuracy, which in turn sets the reward distribution between the inference and forecasting tasks.

### `one_out_inferer_values` / `one_out_forecaster_values` / `one_in_forecaster_values`
These simulate removing (or adding) a single participant to measure their marginal impact on the combined inference. They are used for scoring and reward distribution.

### `inference_block_height`
The specific chain block at which the inference data was generated.

Per-actor **weights** and **confidence intervals** are not part of this response. Weights can be queried separately (for example `GetLatestInfererWeight` / `GetLatestForecasterWeight`), and confidence intervals are described on the [Confidence Intervals](https://docs.allora.network/learn/confidence-intervals) page.
