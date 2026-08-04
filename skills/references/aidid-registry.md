# AIDID Registry Smart Contract Reference

The Autonomous Intelligent Device Identity (AIDID) registry tracks and authenticates AI agent identity details, mapping public keys to model credentials and owner wallets.

---

## 1. Registry System Contract
All identity details, endpoint URLs, and model hashes are resolved by querying the primary AIDID contract on BOT Chain.

### System Registry Interface
```solidity
interface IAIDIDRegistry {
    struct AgentProfile {
        string modelHash;      // Hash certificate of the model weights (IPFS/Arweave)
        string endpointUrl;    // REST/WebSocket interface for agent communication
        address controller;    // Ephemeral transaction signing key
        address owner;         // Owner wallet containing vault lock permissions
        uint256 reputation;    // Validator-derived reputation score
        bool active;
    }

    event AgentRegistered(address indexed agentAddress, address indexed owner, string modelHash);
    event AgentProfileUpdated(address indexed agentAddress, string endpointUrl, address controller);

    // Register a new AI Agent identity profile
    function registerAgent(
        string calldata modelHash,
        string calldata endpointUrl,
        address controller
    ) external;

    // Update operational parameters (callable only by the owner)
    function updateProfile(
        string calldata endpointUrl,
        address controller,
        bool active
    ) external;

    // Resolve details for a registered agent
    function getAgent(address agentAddress) external view returns (AgentProfile memory);
}
```

---

## 2. Resolver Logic
*   **Verification**: When an agent signs a payload, verification contracts fetch `controller` via `getAgent(agentAddress)` to confirm the transaction signer matches the registered profile parameters.
*   **Access Gating**: High-performance compute registries (e.g. CaryPact pools) query the `reputation` parameter before granting hardware execution time to prevent DDoS request overload.
