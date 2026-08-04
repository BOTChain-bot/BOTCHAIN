# BOT Chain Network Reference Specifications

This document outlines the operational configurations of the BOT Chain environments.

## 1. Network Specifics

| Param | Mainnet | Testnet |
|---|---|---|
| **Network Name** | BOT Chain Mainnet | BOT Chain Testnet |
| **Chain ID** | `677` (Hex: `0x2a5`) | `678` (Hex: `0x2a6`) |
| **RPC Endpoint** | `https://rpc.botchain.ai` | `https://rpc-testnet.botchain.ai` |
| **Currency** | `BOT` | `BOT` |
| **Explorer** | `https://scan.botchain.ai` | `https://scan-testnet.botchain.ai` |
| **Bridge** | `https://bridge.botchain.ai` | N/A |
| **Wallet Portal** | `https://wallet.botchain.ai` | N/A |

---

## 2. Block and Transaction Limits
*   **Average Block Interval**: ~3 seconds.
*   **Target Gas Limit Per Block**: 30,000,000 gas.
*   **Standard Transaction Gas Limit**: 21,000 gas for standard BOT transfers.
*   **Minimum Gas Price**: Configured dynamically; typically around 5-10 Gwei.

---

## 3. Testnet Faucet
To request testnet `BOT` tokens for smart contract deployment and transaction fees:
1.  Navigate to the official faucet interface at the developer portal.
2.  Input your testnet address.
3.  The faucet transfers 10 testnet `BOT` tokens per daily allocation request.

---

## 🌐 External Reference Resources
*   **Official Website**: [botchain.ai](https://www.botchain.ai/)
*   **Developer Documentation**: [dev-docs.botchain.ai](https://dev-docs.botchain.ai/)
*   **Quick Start Guide**: [dev-docs.botchain.ai Quick Guide](https://dev-docs.botchain.ai/docs/Developers/quick-guide/)
*   **Mainnet Explorer**: [scan.botchain.ai](https://scan.botchain.ai/)
*   **Token Bridge**: [bridge.botchain.ai](https://bridge.botchain.ai/)
*   **BO Web Wallet**: [wallet.botchain.ai](https://wallet.botchain.ai/)
