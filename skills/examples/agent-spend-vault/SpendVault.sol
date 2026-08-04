// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

contract SpendVault {
    address public owner;
    address public agent;
    uint256 public dailyLimit;
    uint256 public spentToday;
    uint256 public lastResetTime;

    mapping(address => bool) public whitelistedTargets;

    event Deposited(address indexed sender, uint256 amount);
    event Withdrawn(address indexed recipient, uint256 amount);
    event TargetUpdated(address indexed target, bool allowed);

    modifier onlyOwner() {
        require(msg.sender == owner, "Caller is not owner");
        _;
    }

    modifier onlyAgent() {
        require(msg.sender == agent, "Caller is not the authorized agent");
        _;
    }

    constructor(address _agent, uint256 _dailyLimit) {
        owner = msg.sender;
        agent = _agent;
        dailyLimit = _dailyLimit;
        lastResetTime = block.timestamp;
    }

    receive() external payable {
        emit Deposited(msg.sender, msg.value);
    }

    function setWhitelistedTarget(address target, bool allowed) external onlyOwner {
        whitelistedTargets[target] = allowed;
        emit TargetUpdated(target, allowed);
    }

    function executeTransaction(address target, uint256 value, bytes calldata data) external onlyAgent returns (bytes memory) {
        require(whitelistedTargets[target], "Target address is not whitelisted");
        
        // Reset spending cap daily
        if (block.timestamp >= lastResetTime + 1 days) {
            spentToday = 0;
            lastResetTime = block.timestamp;
        }

        require(spentToday + value <= dailyLimit, "Daily spending limit exceeded");
        spentToday += value;

        (bool success, bytes memory result) = target.call{value: value}(data);
        require(success, "External call execution reverted");

        emit Withdrawn(target, value);
        return result;
    }
}
