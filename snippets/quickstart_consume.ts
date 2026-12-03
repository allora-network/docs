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
