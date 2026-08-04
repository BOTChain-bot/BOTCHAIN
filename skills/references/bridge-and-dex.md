# Cross-Chain Bridge & DEX Reference

This reference details the mechanics of token bridging and native DEX swap executions on BOT Chain.

---

## 1. Cross-Chain Bridging
The official bridge (`bridge.botchain.ai`) lock-and-mint mechanism maps assets (e.g. USDT) from external chains into BOT Chain tokens.

### Bridge Token Interface
Bridge contracts inherit standard ERC-20 lock interfaces. When bridging from Ethereum to BOT Chain:
```solidity
interface IBridge {
    event Locked(address indexed token, address indexed sender, uint256 amount, uint256 destinationChainId);
    event Minted(address indexed token, address indexed recipient, uint256 amount);

    function lockTokens(
        address token,
        uint256 amount,
        uint256 destChainId,
        address recipient
    ) external payable;
}
```

---

## 2. Native DEX (BDEX) Swap Router
BDEX follows standard **Uniswap V2 Router** patterns, allowing agents to swap native `BOT` (via Wrapped BOT `WBOT`) and `USDT`.

### Swap Function Signatures
```solidity
interface IUniswapV2Router {
    function swapExactTokensForTokens(
        uint amountIn,
        uint amountOutMin,
        address[] calldata path,
        address to,
        uint deadline
    ) external returns (uint[] memory amounts);

    function swapExactETHForTokens(
        uint amountOutMin,
        address[] calldata path,
        address to,
        uint deadline
    ) external payable returns (uint[] memory amounts);
}
```

*Note: Path arrays for trading must explicitly list the `WBOT` contract address and target ERC-20 token address.*
