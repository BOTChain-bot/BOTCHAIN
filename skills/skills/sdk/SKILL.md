---
name: sdk
description: Guidelines for integrating Javascript/TypeScript SDKs (Ethers, Viem, Web3.js) with BOT Chain.
---
# BOT Chain SDK Developer Skill

This skill teaches the agent how to initialize Web3 connections, sign payloads, and query on-chain balances.

---

## 2. Activation Instructions
Activate when:
*   Workspace files import `"ethers"`, `"viem"`, or `"web3"`.
*   The developer asks to "connect to provider", "initialize wallet signer", or "read contract variable in typescript".

---

## 3. Implementation Checklist
*   Initialize providers explicitly using the Chain ID `677` (Mainnet) or `678` (Testnet).
*   Avoid hardcoded RPC endpoints where possible; allow loading via `.env` keys.
*   Convert BigInt return values using `ethers.formatUnits` to prevent JSON serialization errors.

---

## 🔗 Shared References
*   Inspect typescript script templates: [code-patterns.md](../../code-patterns.md)
*   Check SDK initialization networks: [network-specs.md](../../references/network-specs.md)
