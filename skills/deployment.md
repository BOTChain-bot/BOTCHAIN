# Smart Contract Deployment Guide

This document describes how to compile, deploy, and verify smart contracts on the BOT Chain Mainnet and Testnet.

---

## 1. Network Constants

| Parameter | Mainnet Value | Testnet Value |
|---|---|---|
| **Network Name** | BOT Chain Mainnet | BOT Chain Testnet |
| **RPC URL** | `https://rpc.botchain.ai` | `https://rpc-testnet.botchain.ai` |
| **Chain ID** | `677` | `678` |
| **Currency Symbol** | `BOT` | `BOT` |
| **Block Explorer** | `https://scan.botchain.ai` | `https://scan-testnet.botchain.ai` |

---

## 2. Hardhat Project Setup

To deploy using Hardhat, configure your `hardhat.config.ts` or `hardhat.config.js` to target the BOT Chain RPC:

```typescript
import { HardhatUserConfig } from "hardhat/config";
import "@nomicfoundation/hardhat-toolbox";
import * as dotenv from "dotenv";

dotenv.config();

const PRIVATE_KEY = process.env.PRIVATE_KEY || "0x0000000000000000000000000000000000000000000000000000000000000000";

const config: HardhatUserConfig = {
  solidity: "0.8.24",
  networks: {
    botchain: {
      url: "https://rpc.botchain.ai",
      chainId: 677,
      accounts: [PRIVATE_KEY],
    },
    botchainTestnet: {
      url: "https://rpc-testnet.botchain.ai",
      chainId: 678,
      accounts: [PRIVATE_KEY],
    }
  }
};

export default config;
```

---

## 3. Script-Based Deployment

Create a script `scripts/deploy.ts`:

```typescript
import { ethers } from "hardhat";

async function main() {
  const [deployer] = await ethers.getSigners();
  console.log("Deploying contract with account:", deployer.address);

  const balance = await ethers.provider.getBalance(deployer.address);
  console.log("Account balance:", ethers.formatEther(balance), "BOT");

  // Replace with actual contract name
  const SimpleContract = await ethers.getContractFactory("SimpleContract");
  const contract = await SimpleContract.deploy();

  await contract.waitForDeployment();
  console.log("Contract deployed to:", await contract.getAddress());
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
```

Execute deployment command:
```bash
npx hardhat run scripts/deploy.ts --network botchain
```

---

## 4. Contract Verification

If the BOT Chain explorer supports API-based verification, add standard custom network properties to your Hardhat explorer configuration:

```typescript
etherscan: {
  apiKey: {
    botchain: "not-needed"
  },
  customChains: [
    {
      network: "botchain",
      chainId: 677,
      urls: {
        apiURL: "https://scan.botchain.ai/api",
        browserURL: "https://scan.botchain.ai"
      }
    }
  ]
}
```
Verify via:
```bash
npx hardhat verify --network botchain <DEPLOYED_CONTRACT_ADDRESS>
```
