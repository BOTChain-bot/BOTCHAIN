# Spend Vault Policies & Limits

This document specifies the rules for designing and implementing spend limits on AI Agent smart wallets to mitigate risk.

---

## 1. Spending Cap Types

1.  **Velocity Limits**: Cap total transactions within an hour or 24-hour cycle.
2.  **Per-Transaction Limits**: Restrict the maximum amount of native `BOT` or ERC-20 tokens transferred in a single call.
3.  **Target Whitelists**: Restrict destination contract interaction to trusted API and model registries only.

---

## 2. Policy-Checked Vault Contract Design
The core interface of a spend-vault contract should implement specific tracking modifiers:

```solidity
interface ISpendVault {
    struct Policy {
        uint256 dailyCap;
        uint256 spentToday;
        uint256 lastResetTimestamp;
        bool active;
    }

    event PolicyUpdated(address indexed targetContract, uint256 dailyCap);
    event WithdrawSucceeded(address indexed targetContract, uint256 amount);

    function updatePolicy(address targetContract, uint256 dailyCap, bool active) external;
    function executeTransaction(address targetContract, uint256 value, bytes calldata data) external returns (bytes memory);
}
```
Ensure all transactions check the `lastResetTimestamp` dynamically, resetting `spentToday` to zero if more than 24 hours have elapsed.
