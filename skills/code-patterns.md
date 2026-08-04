# Reusable TypeScript Code Patterns

This guide outlines implementation patterns for reading chain state, signing payloads, and executing transactions on the BOT Chain.

---

## 1. Provider Initialization
Set up a connection using `ethers.js` (v6):

```typescript
import { ethers } from "ethers";

const RPC_URL = "https://rpc.botchain.ai";
const chainId = 677;

// Connect to the public HTTP endpoint
const provider = new ethers.JsonRpcProvider(RPC_URL, {
  name: "botchain",
  chainId: chainId,
});

async function checkConnection() {
  const blockNumber = await provider.getBlockNumber();
  console.log("Current block height:", blockNumber);
}
```

---

## 2. Read Native Balance
Query the native `BOT` balance of a specific wallet address:

```typescript
async function getBOTBalance(address: string): Promise<string> {
  const balanceWei = await provider.getBalance(address);
  return ethers.formatEther(balanceWei); // Returns balance in BOT
}
```

---

## 3. Broadcast Signed Transaction
Build, sign, and broadcast a transaction payload:

```typescript
import { Wallet } from "ethers";

async function transferBOT(
  privateKey: string,
  recipientAddress: string,
  amountBOT: string
) {
  const wallet = new Wallet(privateKey, provider);
  
  const tx = await wallet.sendTransaction({
    to: recipientAddress,
    value: ethers.parseEther(amountBOT),
    // Explicit fee values recommended for AI agent transactions
    gasLimit: 21000, 
  });

  console.log("Transaction broadcasted. Hash:", tx.hash);
  const receipt = await tx.wait();
  console.log("Transaction confirmed in block:", receipt?.blockNumber);
}
```
