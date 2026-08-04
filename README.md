# BOT Chain

BOT Chain is an EVM-compatible Layer 1 blockchain optimized for autonomous AI Agents, decentralized computing, and native Agent Identities.

## 🧠 AI Agent Skills Registry

This repository contains the integrated canonical AI Agent Skills registry, which provides prompts, templates, and specifications for building on BOT Chain. These skills are structured for seamless loading into AI coding assistants (such as Claude Code, Codex, Cursor, and Gemini CLI) to enable instant context injection and zero-hallucination code generation.

The skills are located in the [skills/](skills/) directory.

### ⚡ Loading Skills

You can load these skills directly into your AI coding assistant (such as Cursor, Claude Code, or Gemini CLI) for zero-hallucination context injection:

* **Local Import**: Point your coding assistant to the local `skills/` directory.
* **Global Installation**:
  ```bash
  npx skills add https://github.com/blockchainBard101/botchain-skills.git
  ```

### Directory of Skills

Load these specific sub-skills depending on the task:

*   **Core Blockchain Setup**: [botchain-core](skills/skills/botchain-core/SKILL.md)
*   **Identity Registry**: [aidid](skills/skills/aidid/SKILL.md)
*   **Smart Contract Development**: [smart-contracts](skills/skills/smart-contracts/SKILL.md)
*   **Command Line Setup**: [cli](skills/skills/cli/SKILL.md)
*   **SDK Integrations**: [sdk](skills/skills/sdk/SKILL.md)
*   **JSON-RPC APIs**: [api](skills/skills/api/SKILL.md)
*   **Contract Deployments**: [deployment](skills/skills/deployment/SKILL.md)
*   **Testing Suites**: [testing](skills/skills/testing/SKILL.md)
*   **Web Interfaces**: [frontend](skills/skills/frontend/SKILL.md)
*   **Event Listeners**: [backend](skills/skills/backend/SKILL.md)
*   **Security & Paymasters**: [security](skills/skills/security/SKILL.md)
*   **Diagnostics**: [debugging](skills/skills/debugging/SKILL.md)
*   **Decentralized Exchange**: [dex](skills/skills/dex/SKILL.md)
*   **Cross-Chain Bridge**: [bridge](skills/skills/bridge/SKILL.md)
*   **Validator Staking**: [staking](skills/skills/staking/SKILL.md)
*   **Compute Mining (DePIN)**: [depin](skills/skills/depin/SKILL.md)
*   **Oracle price feeds**: [oracle](skills/skills/oracle/SKILL.md)
*   **DAO Voting**: [governance](skills/skills/governance/SKILL.md)
*   **BO Wallet Integration**: [wallet](skills/skills/wallet/SKILL.md)
*   **RWA Tokenization**: [rwa](skills/skills/rwa/SKILL.md)

---

## 🔗 Shared References

*   [architecture.md](skills/architecture.md)
*   [deployment.md](skills/deployment.md)
*   [security.md](skills/security.md)
*   [debugging.md](skills/debugging.md)
*   [common-errors.md](skills/common-errors.md)
*   [api-reference.md](skills/api-reference.md)
*   [code-patterns.md](skills/code-patterns.md)
