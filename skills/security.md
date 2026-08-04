# Security and Safety Protocol for BOT Chain

Due to the autonomous nature of AI Agents executing transactions on BOT Chain, security is paramount. A compromised private key or an unrestricted spending policy can lead to immediate capital drain.

---

## 1. Private Key Management for AI Agents

> [!CAUTION]
> AI agents should **never** have direct access to root/owner private keys that control large token reserves or governance powers.

### Key Isolation Architecture
*   **Signer vs. Controller**: The owner wallet should remain offline or in secure cold storage. Use the owner key only to deploy agent contracts or authorize specific spending bounds.
*   **Ephemeral Session Keys**: Generate low-value, short-lived signer keys for actual on-chain agent operations. The agent signs transactions using these keys, which are only authorized to spend limited gas or trigger specific whitelisted contracts.

---

## 2. Spend Policy Vaults (`botspend` Pattern)
Autonomous spend limits are implemented using EVM Account Abstraction (ERC-4337).

### core features of a Secure Spend Vault:
*   **Whitelisting**: Agents can only execute transaction calls (`target`) against a predefined list of smart contracts (e.g., specific AI inference providers or swap routers).
*   **Gas Limit Gating**: Individual transactions are capped at reasonable gas values to prevent out-of-gas drainage loops.
*   **Daily Spending Caps**: Set hard limits on the amount of `BOT` or ERC-20 tokens that can be transferred out per day.
*   **Multi-Sig Interception**: Transactions exceeding threshold sizes are automatically routed to a multi-sig vault for manual approval.

---

## 3. Paymaster Security
If you are sponsoring agent transactions (using Gasless / Paymaster transactions):
1.  **Sybil Protection**: Restrict gas sponsorship to registered AIDIDs on the BOT Chain network.
2.  **Rate Limiting**: Track and limit the transaction frequency from individual IP addresses or public keys.
3.  **Strict Calldata Checks**: Paymasters must parse and inspect transaction calldata (`UserOperation.callData`) to ensure the agent is not calling malicious external targets under your gas sponsorship.
