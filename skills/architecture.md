# BOT Chain Architecture Specification

This document provides a technical layout of the BOT Chain Layer 1 network architecture. AI agents should reference this documentation to understand the execution environment, identity concepts, and protocol limits.

---

## 1. Network Core Concepts
BOT Chain is an AI-native Layer 1 blockchain powered by **Bohr Life Inc.** designed specifically for low-latency, high-throughput AI agent communication and decentralized value exchange.

Key features include:
*   **EVM Compatibility**: Standard Solidity compilers (e.g. `solc`), libraries (`ethers.js`, `viem`), and deployment chains (Hardhat, Foundry) run natively on Chain ID `677`.
*   **Dynamic Sharding**: The ledger utilizes real-time state sharding to split computational loads, dynamically merging/splitting shards based on transaction volume to ensure low transaction fees.
*   **Dual-Mining Consensus**: Combines Proof of Stake (PoS) staking with DePIN hardware mining. Nodes secure the network via staked BOT tokens and by contributing GPU/CPU hardware capacity to the decentralized computing network (CaryPact).

---

## 2. Three-Layer Decoupling Protocol
BOT Chain partitions standard blockchain activity into three distinct layers to prevent network congestion from mixed DeFi, NFT, and agent identity payloads:

```mermaid
graph TD
    A[Core Ledger & Consensus Layer] --> B[DeFi & Asset Settlement Layer]
    A --> C[NFT & Digital Artifact Layer]
    A --> D[AIDID & AI Agent Interaction Layer]
    
    style D fill:#f9f,stroke:#333,stroke-width:2px
```

1.  **DeFi & Settlement Layer**: Handles low-level BOT token transactions, token swaps, liquidity pools, and gas payments.
2.  **NFT & Digital Asset Layer**: Designed for high-performance minting and transfer of digital goods, model weights certificates, and intellectual property.
3.  **AIDID & AI Agent Layer**: Standardizes AI Agent identities, reputation scores, autonomous interactions, and cryptographic proof logging.

---

## 3. AIDID: Native AI Agent Identity Protocol
Instead of standard anonymous public key addresses, BOT Chain introduces the **Autonomous Intelligent Device Identity (AIDID)** standard:
*   **On-chain Registry**: Every agent registers a unique cryptographic ID bound to an owner/controller wallet.
*   **Metadata Integration**: The AIDID contract holds links to model schemas, endpoint routes, policy configurations, and compute limits.
*   **Verification**: Agents sign their messages/actions using their local AIDID private key. Smart contracts check this signature against the registry database to grant access to compute resources.
