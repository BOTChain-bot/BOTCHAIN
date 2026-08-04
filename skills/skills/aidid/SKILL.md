---
name: aidid
description: Guidelines for registering, updating, and resolving Autonomous Intelligent Device Identities (AIDID).
---
# BOT Chain AIDID Identity Developer Skill

This skill teaches the agent how to register on-chain AI Agent profiles, resolve controller credentials, and verify identities.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "register agent identity", "set model hash", "verify agent profile", or "resolve controller address".
*   The code involves interactions with system identity registries.

---

## 3. Best Practices
*   **Controller Isolation**: Always recommend using an ephemeral session key as the `controller` address to prevent exposing the primary wallet.
*   **Data Integrity**: Ensure the model weight hash matches standard IPFS or Arweave schemas before registering the profile.
*   **Reputation Checks**: Validate the agent's target client reputation status before triggering high-value operations.

---

## 🔗 Shared References
*   Review AIDID registry structure and details: [aidid-registry.md](../../references/aidid-registry.md)
*   Check EVM transaction setup: [code-patterns.md](../../code-patterns.md)
