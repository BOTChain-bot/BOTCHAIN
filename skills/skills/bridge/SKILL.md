---
name: bridge
description: Methods for executing cross-chain token locks and listening for mint events.
---
# BOT Chain Bridge Developer Skill

This skill teaches the agent how to configure lock-and-mint transactions to move assets across networks.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "bridge assets", "send token to Ethereum mainnet", or "verify lock status".

---

## 3. Best Practices
*   **Approve Limits**: Always trigger ERC-20 `approve` before locking assets in the bridge contract.
*   **Destination Chain Check**: Ensure the destination Chain ID is set correctly (e.g. `1` for Ethereum, `677` for BOT Chain).
*   **Handle Confirmations**: Wait for source chain confirmation states before advising the user that the bridge transfer is processing.

---

## 🔗 Shared References
*   Review bridge contract parameters: [bridge-and-dex.md](../../references/bridge-and-dex.md)
*   Check RPC endpoint lists: [network-specs.md](../../references/network-specs.md)
