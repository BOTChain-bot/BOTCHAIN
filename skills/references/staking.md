# Staking & Validator Delegation Reference

This document outlines the EVM contract interfaces for staking, delegating tokens, and claiming validator rewards on BOT Chain's Proof of Stake Authority (PoSA) consensus network.

---

## 1. Staking System Contract
Delegation and validator registrations are handled via a precompiled system contract deployed on the BOT Chain network.

### System Staking ABI Interface
```solidity
interface IStakingSystem {
    event Delegated(address indexed delegator, address indexed validator, uint256 amount);
    event Undelegated(address indexed delegator, address indexed validator, uint256 amount);
    event RewardsClaimed(address indexed delegator, uint256 amount);

    // Delegate native BOT to a validator node
    function delegate(address validatorAddress) external payable;

    // Withdraw staked BOT from a validator
    function undelegate(address validatorAddress, uint256 amount) external;

    // Claim accumulated validator rewards
    function claimRewards() external;

    // Get current delegation balance
    function getDelegation(address delegator, address validator) external view returns (uint256);
}
```

---

## 2. Validator Node Requirements
To participate as an active validator:
*   **Validator Minimum Stake**: 100,000 BOT.
*   **Hardware Contributions**: Active nodes must map their DePIN CPU/GPU credentials to their validator validator credentials on-chain to qualify for hardware mining bonuses.
*   **Lockup Period**: Undelegated stake remains locked for 7 days before being withdrawable to prevent flash stake manipulation.
