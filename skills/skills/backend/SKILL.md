---
name: backend
description: Event indexing architecture and database synchronization patterns.
---
# BOT Chain Backend Developer Skill

This skill teaches the agent how to build reliable backend services that listen to blocks and index contract events.

---

## 2. Activation Instructions
Activate when:
*   Backend scripts (`index.ts`, `server.js`) are active.
*   The developer asks to "listen to contract events", "index transactions", or "write event webhook sync".

---

## 3. Best Practices
*   **Block Confirmation Buffer**: Do not execute state changes immediately on new block announcements. Wait for at least 3-6 blocks (~9-18 seconds) to prevent indexing chain reorg revisions.
*   **Error Retries**: Implement exponential backoff for database and RPC querying networks when connections fail.
*   **Event Logs**: Track contract events using specific topic signatures to avoid querying full block details.

---

## 🔗 Shared References
*   Review node setup compose files: [docker-compose.yml](../../templates/docker-compose.yml)
*   Check RPC endpoint lists: [network-specs.md](../../references/network-specs.md)
