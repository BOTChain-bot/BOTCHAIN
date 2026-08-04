# Smart Contract and Agent Security Audit Checklist

Run this security checklist for all smart contracts and wallet integrations running on BOT Chain.

---

## Smart Contract Audit Items
- [ ] **Reentrancy Guard**: Verify all external calls are protected by `nonReentrant` modifiers or follow check-effects-interactions.
- [ ] **Access Control**: Confirm state modification functions are locked behind `onlyOwner` or `onlyAgent` restrictions.
- [ ] **Integer Overflow**: Ensure compiler target is at least `0.8.0` to activate built-in bounds checks.
- [ ] **Events Logging**: Verify all key state mutations emit tracking events.

---

## Agent System Audit Items
- [ ] **Secrets Management**: Confirm all seed phrases and private keys are isolated using environment files, not repository files.
- [ ] **Daily Spend Caps**: Validate that the agent's spend vault enforces maximum daily limits.
- [ ] **Calldata Inspection**: Ensure target whitelisting blocks the agent from calling arbitrary external contracts.
