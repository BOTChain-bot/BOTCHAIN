---
name: wallet
description: Guidelines for mobile deep-linking and browser extension overrides.
---
# BOT Chain BO Wallet Developer Skill

This skill teaches the agent how to configure dApp connections to the native BO Wallet interface.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "connect BO Wallet", "configure mobile wallet link", or "prompt native sign screen".

---

## 3. Best Practices
*   **Provider Checks**: BO Wallet exposes standard EIP-1193 interfaces but may carry custom identification tags. Inspect `window.ethereum.isBoWallet` to target features.
*   **Deep-linking Routing**: Construct standard wallet connect bridge URIs to redirect users on mobile browsers to their BO Wallet app.

---

## 🔗 Shared References
*   Review wallet dictionary terms: [botchain-dictionary.md](../../glossary/botchain-dictionary.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
