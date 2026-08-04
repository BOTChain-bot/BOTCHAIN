# DePIN, Oracle, Governance, and RWA Specifications

This reference documents the contract schemas and parameters for interacting with advanced modular layers on BOT Chain.

---

## 1. DePIN Compute Registry (CaryPact Integration)
Hardware nodes map CPU/GPU availability to on-chain registries to join compute pools.

### Registry Interface
```solidity
interface ICaryPactRegistry {
    struct Device {
        string hardwareType;   // e.g. "NVIDIA-H100"
        uint256 computeCores;
        uint256 rewardBalance;
        bool online;
    }

    event DeviceRegistered(address indexed owner, address indexed deviceAddress, string hardwareType);
    event RewardPaid(address indexed deviceAddress, uint256 amount);

    function registerDevice(address deviceAddress, string calldata hardwareType, uint256 cores) external;
    function reportHeartbeat(address deviceAddress) external;
    function claimComputeRewards(address deviceAddress) external;
}
```

---

## 2. Oracle Price Feeds (Pyth Protocol)
Query asset prices (e.g. WBOT/USDT) directly from oracle interfaces:

```solidity
interface IPythPriceFeed {
    struct Price {
        int64 price;
        uint64 conf;
        int32 expo;
        uint256 publishTime;
    }

    function getPrice(bytes32 priceFeedId) external view returns (Price memory);
    function getPriceUnsafe(bytes32 priceFeedId) external view returns (Price memory);
}
```

---

## 3. Governance DAO Voting
Submit proposals and vote on network parameters:

```solidity
interface IGovernanceDAO {
    struct Proposal {
        uint256 id;
        string description;
        uint256 forVotes;
        uint256 againstVotes;
        uint256 endBlock;
        bool executed;
    }

    function propose(string calldata description, bytes calldata executionData, uint256 votingPeriodBlocks) external returns (uint256 proposalId);
    function castVote(uint256 proposalId, bool support) external;
    function executeProposal(uint256 proposalId) external payable;
}
```

---

## 4. Real-World Asset (RWA) Tokenization
Standardized RWA asset fractionalization factory signatures:

```solidity
interface IRWATokenFactory {
    event AssetTokenized(address indexed tokenAddress, string assetName, uint256 valuation);

    function tokenizeAsset(
        string calldata name,
        string calldata symbol,
        uint256 valuation,
        string calldata legalDocumentHash
    ) external returns (address tokenAddress);
}
```
