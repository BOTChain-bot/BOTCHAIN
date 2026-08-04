# Production Deployment Checklist

Ensure all items are verified before launching any smart contract or AI Agent on the BOT Chain Mainnet.

---

## Pre-Deployment Preparation
- [ ] **Chain ID Check**: Confirm network parameter target is Chain ID `677`.
- [ ] **Contract Compilation**: Compile with optimization flags enabled (`runs: 200`).
- [ ] **Gas Estimation**: Run dry-runs on testnet or local fork to verify gas usage bounds.
- [ ] **Balance Check**: Confirm the deployer wallet holds sufficient native `BOT` balance for gas and target contract value.

---

## Deployment & Verification
- [ ] **Run Deployment**: Run Hardhat or Foundry script referencing correct network configs.
- [ ] **Capture Details**: Store contract addresses and transaction receipt hashes in deployment logs.
- [ ] **Explorer Verification**: Upload source code variables and verify the deployment state on `scan.botchain.ai`.
- [ ] **Check Event Emits**: Confirm initialization constructor emits standard index logs.
