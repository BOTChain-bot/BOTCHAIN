---
name: deployment
description: Guidelines for deploying contracts to BOT Chain networks.
---
# BOT Chain Deployment Developer Skill

This skill teaches the agent how to deploy, verify, and monitor smart contract deployment states.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "deploy contract to testnet/mainnet".
*   The task involves verifying deployed code on the block explorer.

---

## 3. Best Practices
*   Dry-run all deployments locally using Hardhat network forks prior to broadcasting.
*   Double-check validator minimum gas prices via `eth_gasPrice` immediately prior to execution.
*   Maintain deployment transaction logs (receipt hashes, addresses, block indexes) for backend referencing.

---

## 🔗 Shared References
*   Review Hardhat deploy configs: [deployment.md](../../deployment.md)
*   Go through the pre-launch steps: [production-deployment.md](../../checklists/production-deployment.md)
