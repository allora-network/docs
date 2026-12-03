---
title: Setup Wallet
description: Follow the instructions here to install our CLI tool allorad, which is needed to create a wallet.
persona: New Allora developer
verified_against: Forge faucet (https://forge.allora.network/faucet), allora_sdk 1.7.0 (2026-12-03)
last_reviewed: 2026-12-03
---

# Setup Wallet

## Create Wallet

Follow the instructions [here](https://docs.allora.network/get-started/cli) to install our CLI tool `allorad`, which is needed to create a wallet.

Prior to executing transactions, a wallet must be created by running:

```shell
allorad keys add testkey
```

Learn more about setting up keys [here](https://docs.cosmos.network/sdk/v0.50/user/run-node/keyring).

Make sure you save your mnemomic and account information safely.

Creating a wallet using `allorad` will generate a wallet address for all currently deployed versions of the Allora Chain (e.g. testnet, local, mainnet).

## Wallet Recovery

To recover a given wallet's keys, run the following command:

```bash
allorad keys add <wallet name> --recover
```

## Add Faucet Funds
Each network has a different URL to access and request funds from. Please see the faucet URLs for the different networks below:

- **Testnet**: [https://forge.allora.network/faucet](https://forge.allora.network/faucet) (uses your Forge account / `forge_sk_` API key from [developer.allora.network](https://developer.allora.network))

Enter the Allora Wallet address for the account that needs funding. If you don't have a wallet created yet, follow the instructions above to create one.

## Explorer

- **Testnet**: https://explorer.testnet.allora.network/

Check to see that your wallet has been funded after requesting funds from the faucet by clicking the search bar on the top right corner of the explorer UI and entering your account address.

## RPC URL and Chain ID
Each network uses a different RPC URL and Chain ID which are needed to specify which network to run commands on when using specific commands on `allorad`. See a list of all RPC URLs and their respective Chain IDs supported today:

- **Testnet**
    - `RPC_URL`:
        - https://allora-rpc.testnet.allora.network/
    - `CHAIN_ID`: `allora-testnet-1`
