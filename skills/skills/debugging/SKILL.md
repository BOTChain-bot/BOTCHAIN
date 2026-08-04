---
name: debugging
description: Methods for recovering EVM stack traces and inspecting transaction statuses on BOT Chain.
---
# BOT Chain Debugging Developer Skill

This skill teaches the agent how to evaluate EVM reverts, diagnose RPC connections, and monitor transaction statuses.

---

## 2. Activation Instructions
Activate when:
*   The developer reports: "transaction failed", "RPC timeout", or "contract call reverted".

---

## 3. Core Debugging Flow
1.  **RPC Availability**: Verify connectivity by running a basic connection check method (`net_version`).
2.  **Estimate Gas Check**: Try estimating gas via `eth_estimateGas`. If it reverts, the contract code conditions are failing.
3.  **Trace Transactions**: Use block explorers to examine target logs, revert details, and transfer events.

---

## 🔗 Shared References
*   Review transaction tracing steps: [debugging.md](../../debugging.md)
*   Look up error resolution options: [common-errors.md](../../common-errors.md)
