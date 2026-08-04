---
name: cli
description: Commands for launching local testnets and using hardhat/foundry CLIs.
---
# BOT Chain CLI Developer Skill

This skill teaches the agent how to run local nodes, execute CLI deployments, and manage testing keys.

---

## 2. Activation Instructions
Activate when the user asks to:
*   "Start a local node"
*   "Deploy using Hardhat CLI"
*   "Check RPC endpoint via bash"

---

## 3. Core Commands
*   **Hardhat local node**: `npx hardhat node`
*   **Foundry anvil fork**: `anvil --fork-url https://rpc.botchain.ai`
*   **cURL check**: `curl -s -X POST --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' -H "Content-Type: application/json" https://rpc.botchain.ai`

---

## 🔗 Shared References
*   Review contract deployment parameters: [deployment.md](../../deployment.md)
*   Check local node settings template: [docker-compose.yml](../../templates/docker-compose.yml)
