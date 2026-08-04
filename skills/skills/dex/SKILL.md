---
name: dex
description: Methods for executing token wraps (WBOT) and swapping liquidity pools.
---
# BOT Chain DEX Developer Skill

This skill teaches the agent how to execute token swaps and manage liquidity operations on the native BDEX platform.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "swap tokens", "wrap BOT to WBOT", or "add liquidity to pool".
*   The code involves interactions with Uniswap V2 router routers or factory interfaces.

---

## 3. Best Practices
*   **Slippage Management**: Always configure a minimum return parameter (`amountOutMin`) to protect against sandwich attacks.
*   **Wrap Native Assets**: Convert native `BOT` to `WBOT` prior to trading inside ERC-20 routing pairs.
*   **Set Expirations**: Use short deadlines (e.g. 5-10 minutes from current block) to prevent stuck transactions.

---

## 🔗 Shared References
*   Review DEX interface and signatures: [bridge-and-dex.md](../../references/bridge-and-dex.md)
*   Check transaction execution: [code-patterns.md](../../code-patterns.md)
