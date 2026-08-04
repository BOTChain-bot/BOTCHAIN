# Debugging and RPC Diagnostics Manual

This guide helps developers diagnose and debug execution errors, RPC synchronization gaps, and EVM contract reverts on BOT Chain.

---

## 1. Quick RPC Diagnosis
If the RPC endpoint fails to respond or is out of sync, run these basic cURL commands to isolate issues:

### Check RPC Connection & Net Version:
```bash
curl -X POST --data '{"jsonrpc":"2.0","method":"net_version","params":[],"id":67}' -H "Content-Type: application/json" https://rpc.botchain.ai
```
*Expected response*: `{"jsonrpc":"2.0","id":67,"result":"677"}`

### Get Current Block Number:
```bash
curl -X POST --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' -H "Content-Type: application/json" https://rpc.botchain.ai
```

---

## 2. Smart Contract Revert Analysis
EVM reverts occur due to unmet assertions (`require` or `revert`).

### Extracting Revert Reason
1.  **Check JSON-RPC Data Payload**: Inspect the error object returned by the RPC node. The `data` field contains the hex-encoded revert string.
2.  **Decode the Hex Data**:
    ```javascript
    // In ethers.js
    const revertReason = ethers.toUtf8String("0x" + error.data.slice(138));
    ```

### Simulating Transactions using Hardhat/Foundry
Before broadcasting to the live mainnet, dry-run transactions against a local fork:
```bash
npx hardhat node --fork https://rpc.botchain.ai
```
This boots up a local instance synced to the BOT Chain mainnet, allowing you to test transactions locally with full stack-trace visibility.

---

## 3. Gas & Out-Of-Gas Reverts
*   **Gas Estimation Error**: If `eth_estimateGas` fails, the transaction is structurally invalid (e.g. failing checks).
*   **Gas Price Volatility**: Always include a 15-20% safety buffer over `eth_gasPrice` estimates to prevent transactions from getting stuck during high-frequency AI action rushes.
