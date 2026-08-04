---
name: smart-contracts
description: Guidelines for coding, building, and compiling EVM Solidity smart contracts for BOT Chain.
---
# BOT Chain Smart Contracts Developer Skill

This skill guides the agent in writing, compiling, and validating Solidity contracts for BOT Chain.

---

## 2. Activation Instructions
Activate when:
*   The developer has `.sol` files open in the workspace.
*   The developer instructs the agent to: "compile solidity", "configure hardhat", "write a spend limit contract", or "deploy contract".

---

## 3. Best Practices for Smart Contracts
*   **Compiler Optimization**: Force compilation optimizer runs to 200 or 1000 to keep contract deployment bytecode compact.
*   **Standards Check**: Target the cancun EVM version and ensure `SafeMath` is avoided on Solidity `0.8.x` projects.
*   **Modifiers Validation**: Implement `nonReentrant` modifiers on all critical transfer methods to prevent state manipulation exploits.

---

## 🔗 Shared References
*   Review contract optimization rules: [solidity-standards.md](../../references/solidity-standards.md)
*   Inspect sample contract code: [SimpleContract.sol](../../examples/smart-contract-hardhat/contracts/SimpleContract.sol)
