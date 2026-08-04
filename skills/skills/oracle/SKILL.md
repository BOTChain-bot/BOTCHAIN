---
name: oracle
description: Guidelines for fetching price parameters and handling exponent logic.
---
# BOT Chain Oracle Developer Skill

This skill teaches the agent how to read pricing data (e.g. Pyth price feeds) dynamically for trading decisions.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "query current token price", "integrate Pyth oracles", or "read price feed ID".

---

## 3. Best Practices
*   **Exponent Resolution**: Pyth prices are returned as integers with a separate exponent (`expo`). Always compute `price * 10^expo` to get the base decimal price.
*   **Freshness Threshold**: Check the price `publishTime` to reject stale or delayed oracle updates (typically > 60 seconds old).

---

## 🔗 Shared References
*   Review Oracle interfaces: [depin-oracle-rwa.md](../../references/depin-oracle-rwa.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
