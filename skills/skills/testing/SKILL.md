---
name: testing
description: Test runner configuration, assertions, and mock structures for smart contracts.
---
# BOT Chain Testing Developer Skill

This skill teaches the agent how to write unit and integration tests using Hardhat and Foundry.

---

## 2. Activation Instructions
Activate when:
*   Files under `test/` or `test.ts` are open in the editor.
*   The developer asks to "run tests", "verify mock contract", or "write transaction assertion".

---

## 3. Core Testing Workflow
1.  **Isolation**: Use mock signers to evaluate fail conditions without making actual network calls.
2.  **Coverage**: Verify that state modification transactions emit events (e.g. check for matching topics).
3.  **Assertions**: Use `expect` syntax from Chai library (e.g. `expect(tx).to.be.revertedWith`).

---

## 🔗 Shared References
*   Review GitHub Actions workflow: [ci-cd.yml](../../templates/ci-cd.yml)
*   Check Solidity test optimization: [solidity-standards.md](../../references/solidity-standards.md)
