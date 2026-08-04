---
name: depin
description: Guidelines for programmatically managing GPU/CPU nodes and computing pools.
---
# BOT Chain DePIN Developer Skill

This skill teaches the agent how to register computing hardware, send node heartbeats, and claim DePIN compute mining rewards.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "register mining node", "map GPU device", "report compute heartbeat", or "claim computing rewards".

---

## 3. Best Practices
*   **Heartbeat Frequency**: Schedule node heatbeats consistently (e.g. hourly) to prevent validator consensus timeouts.
*   **Address Securing**: Ensure validator and reward recipient addresses are locked to prevent hijacked compute payouts.

---

## 🔗 Shared References
*   Review DePIN interface structures: [depin-oracle-rwa.md](../../references/depin-oracle-rwa.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
