# Account Abstraction Reference (ERC-4337)

BOT Chain natively supports ERC-4337 Account Abstraction to allow gas sponsorship, multi-signature transactions, and spend-limiting rules for autonomous AI agents.

---

## 1. Core AA Elements

1.  **Smart Account (Wallet)**: The agent's wallet implemented as an EVM smart contract, maintaining rules on key authorization and transaction limits.
2.  **UserOperation**: A pseudo-transaction object representing the agent's intent, packaged with execution data, signatures, and paymaster configs.
3.  **Bundler**: A specialized node that gathers multiple `UserOperation` instances from the mempool and packages them into a single standard transaction to broadcast to the core ledger.
4.  **Paymaster**: An external contract that agrees to sponsor the transaction's gas fees on behalf of the smart account.

---

## 2. UserOperation Schema
When compiling operations, construct payload schemas to match the ERC-4337 entry point requirements:

```json
{
  "sender": "0x...",
  "nonce": "0x1",
  "initCode": "0x",
  "callData": "0x...",
  "callGasLimit": "0x5510",
  "verificationGasLimit": "0x13880",
  "preVerificationGas": "0xaa10",
  "maxFeePerGas": "0x3b9aca00",
  "maxPriorityFeePerGas": "0x3b9aca00",
  "paymasterAndData": "0x...",
  "signature": "0x..."
}
```
*Note: Make sure to target the official BOT Chain EntryPoint contract address when executing transaction submissions.*
