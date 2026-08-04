---
name: api
description: Guidelines for assembling raw EVM JSON-RPC headers and query requests.
---
# BOT Chain API Developer Skill

This skill teaches the agent how to format raw HTTP JSON-RPC payloads to interact with BOT Chain nodes.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to query endpoints using `axios`, `fetch`, or `cURL`.
*   The goal involves calling low-level RPC methods directly.

---

## 3. Best Practices
*   Include `"Content-Type": "application/json"` headers in all POST requests.
*   Always include `"jsonrpc": "2.0"` in the request object.
*   Pass block height parameters as hex strings (e.g. `"latest"`, `"pending"`, or `"0x1"`).

---

## 🔗 Shared References
*   Review active raw API endpoints: [api-reference.md](../../api-reference.md)
*   Look up specific method signatures: [api-rpc-methods.md](../../references/api-rpc-methods.md)
