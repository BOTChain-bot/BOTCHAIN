---
name: frontend
description: Wallet integration patterns (MetaMask, WalletConnect) and provider wrapper context hooks.
---
# BOT Chain Frontend Developer Skill

This skill teaches the agent how to build React/Next.js UI interfaces that connect to wallets and interact with BOT Chain.

---

## 2. Activation Instructions
Activate when:
*   Frontend files (`page.tsx`, `components/`) are active.
*   The developer requests "wallet connection", "read balance hook", or "metamask network prompt".

---

## 3. Best Practices
*   **Dynamic Loading**: Do not invoke `window.ethereum` during static site generation; run checks inside React `useEffect` hooks.
*   **Auto-Switch Chain**: Prompt the user to add or switch to the Chain ID `677` immediately if an incorrect network configuration is detected.
*   **Loading Indicators**: Show micro-animations during transaction sign prompts to prevent multiple identical submissions.

---

## 🔗 Shared References
*   Review network connection profiles: [network-specs.md](../../references/network-specs.md)
*   Look up wallet configuration keys: [botchain-dictionary.md](../../glossary/botchain-dictionary.md)
