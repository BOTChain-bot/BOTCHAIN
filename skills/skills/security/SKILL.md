---
name: security
description: Guidelines for isolating keys, implementing multisig approvals, and auditing smart contracts.
---
# BOT Chain Security Developer Skill

This skill teaches the agent how to evaluate threat risks, secure signing keys, and audit Solidity contract interactions.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "secure keys", "encrypt private keys", or "audit smart contract code".

---

## 3. Core Security Directives
1.  **Never Hardcode Secrets**: Fail immediately if credentials or private key variables are checked into Git. Require loading via environmental vars (`.env`) or secure vault services.
2.  **Enforce Limits**: For automated transactions, implement daily caps and whitelist target addresses.
3.  **Validate Signatures**: Always verify transaction signatures on-chain using OpenZeppelin's `ECDSA.sol` to prevent signature replay attacks.

---

## 🔗 Shared References
*   Review key hardening strategies: [security.md](../../security.md)
*   Go through the contract audit checklist: [security-audit.md](../../checklists/security-audit.md)
*   Check spend limit rules: [spend-policies.md](../../references/spend-policies.md)
*   Inspect spend vault contract example: [SpendVault.sol](../../examples/agent-spend-vault/SpendVault.sol)
