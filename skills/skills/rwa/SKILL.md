---
name: rwa
description: Guidelines for deploying tokenized assets and validating legal document hashes.
---
# BOT Chain RWA Tokenization Developer Skill

This skill teaches the agent how to deploy fractional asset tokens using BOT Chain's modular RWA factories.

---

## 2. Activation Instructions
Activate when:
*   The developer asks to "tokenize real-world asset", "mint fractional token", or "interact with RWA factory".

---

## 3. Best Practices
*   **Document Verification**: Ensure that the legal document hash (`legalDocumentHash`) represents a verified, immutable reference metadata sheet prior to contract deployment.
*   **Valuation Sync**: Audit and map valuation figures to ensure they match real-world appraisal certifications.

---

## 🔗 Shared References
*   Review RWA interfaces: [depin-oracle-rwa.md](../../references/depin-oracle-rwa.md)
*   Check RPC configurations: [network-specs.md](../../references/network-specs.md)
