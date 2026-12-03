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
