# BOT Chain RPC Methods Reference

BOT Chain nodes expose standard EVM API methods over HTTP and WebSocket endpoints.

---

## 1. Supported JSON-RPC Methods

*   `eth_blockNumber`: Returns the latest block height.
*   `eth_getBalance`: Retrieves the balance of `BOT` tokens for an address.
*   `eth_getTransactionByHash`: Returns transaction details matching a hash.
*   `eth_getTransactionReceipt`: Retrieves the status, gas used, and logs of a transaction.
*   `eth_sendRawTransaction`: Submits a signed EVM transaction payload.
*   `eth_estimateGas`: Approximates the gas required to execute a transaction call.
*   `eth_gasPrice`: Returns the minimum gas price required for validator execution.
*   `eth_getCode`: Returns contract bytecode at a specific address.
*   `net_version`: Returns the chain ID configuration (returns `677` for mainnet, `678` for testnet).
