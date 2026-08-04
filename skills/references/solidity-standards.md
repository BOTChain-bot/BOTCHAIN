# Solidity Coding Standards on BOT Chain

This reference ensures that smart contracts deployed to BOT Chain are secure, gas-efficient, and optimized for execution.

---

## 1. Compiler and Optimization Settings
*   **Recommended Version**: Use Solidity version `0.8.24` or higher.
*   **EVM Version**: Target the standard EVM compatibility layer (`shanghai` or `cancun`).
*   **Optimizer Settings**: Enable the Solidity optimizer during compilation to reduce deployment cost:
    ```json
    {
      "enabled": true,
      "runs": 200
    }
    ```

---

## 2. Security Patterns

### Reentrancy Protection
Always import and inherit OpenZeppelin's `ReentrancyGuard` or use the checks-effects-interactions pattern to safeguard state mutation calls:
```solidity
import "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract SecureVault is ReentrancyGuard {
    mapping(address => uint256) public balances;

    function withdraw(uint256 amount) external nonReentrant {
        require(balances[msg.sender] >= amount, "Balance too low");
        balances[msg.sender] -= amount;
        
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

### Safe Math Operations
Since Solidity `0.8.0` overflow/underflow checks are built-in. Do not use custom unchecked blocks for math arithmetic unless code optimization for gas recovery is explicitly verified to be safe.
