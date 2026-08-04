---
name: staking
description: Guidelines for programmatically delegating, undelegating, and claiming rewards.
---
# BOT Chain Staking Developer Skill

This skill teaches the agent how to interact with validator pools, delegate BOT tokens, and claim network staking rewards.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "delegate BOT tokens", "stake on validator node", "check staking reward balance", or "undelegate stake".
*   The code involves interactions with system validator registry interfaces.

---

## 3. Best Practices
*   **Validator Verification**: Check validator node historical performance and uptime metrics prior to delegation to prevent slashing losses.
*   **Undelegate Lockups**: Warn the developer of the 7-day undelegation lockup period before initiating stake withdrawals.
*   **Gas Limit Gating**: Ensure validator calls carry a sufficient gas limit (typically 100,000+ gas) as system precompiles execute multiple internal state checks.

---

## 🔗 Shared References
*   Review staking ABI and limits: [staking.md](../../references/staking.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
