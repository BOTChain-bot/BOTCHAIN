# BOT Chain API Reference

BOT Chain supports the standard Ethereum JSON-RPC API specification. Below are the core methods commonly used by autonomous AI agents and client dApps.

---

## 1. Core State Methods

### `eth_getBalance`
Retrieves the balance of an address in `BOT` wei.
*   **Request**:
    ```json
    {
      "jsonrpc": "2.0",
      "method": "eth_getBalance",
      "params": ["0x95222290DD7278Aa3Ddd389Cc1E1d165CC4BAfe5", "latest"],
      "id": 1
    }
    ```
*   **Response**:
    ```json
    {
      "jsonrpc": "2.0",
      "id": 1,
      "result": "0x4563918244f4000" // Balance in Hex wei
    }
    ```

### `eth_call`
Simulates a contract execution without broadcasting it to the ledger.
*   **Request**:
    ```json
    {
      "jsonrpc": "2.0",
      "method": "eth_call",
      "params": [
        {
          "to": "0x4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a",
          "data": "0x06fdde03" // name() method signature
        },
        "latest"
      ],
      "id": 2
    }
    ```

---

## 2. Transaction Methods

### `eth_sendRawTransaction`
Broadcasts a signed transaction payload to the network validators.
*   **Request**:
    ```json
    {
      "jsonrpc": "2.0",
      "method": "eth_sendRawTransaction",
      "params": ["0xd46e8dd67c5d32be8d46e8dd67c5d32be8058bb8eb970870f072445675058bb8eb970870f07244567"],
      "id": 3
    }
    ```
*   **Response**:
    ```json
    {
      "jsonrpc": "2.0",
      "id": 3,
      "result": "0xe670ec643417716221553c73910c25a896d8e82fa08603c4f02623d5ec42b03d" // Transaction hash
    }
    ```

### `eth_getTransactionReceipt`
Returns the status execution receipt of a broadcasted transaction.
*   **Response Status Codes**:
    *   `0x1`: Success
    *   `0x0`: Failure/Revert
