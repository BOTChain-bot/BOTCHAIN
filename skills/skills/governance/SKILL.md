---
name: governance
description: Guidelines for voting operations, proposal construction, and weight calculations.
---
# BOT Chain Governance Developer Skill

This skill teaches the agent how to interact with DAO contracts, delegate voting rights, and execute passed proposals.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "cast vote on proposal", "delegate voting weight", or "create governance proposal".

---

## 3. Best Practices
*   **Voting Period Gating**: Verify that the block range is active (`block.number < endBlock`) before executing votes to prevent gas-wasting revert failures.
*   **Quorum Verification**: Ensure the proposed transaction has collected sufficient support votes to satisfy quorum levels before triggering execute.

---

## 🔗 Shared References
*   Review Governance ABI signatures: [depin-oracle-rwa.md](../../references/depin-oracle-rwa.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
