# First PQC-Signed Transaction in 10 Minutes

This tutorial walks you through creating a QNTM account and sending your first
post-quantum signed transaction on the testnet. No crypto background required.

**Time:** ~8 minutes
**What you need:** Node.js 18+, a terminal

---

## Step 1: Get testnet tokens (2 min)

Before you can send anything, you need testnet QNTM.

1. Open: https://testnet.qntmchain.ai/faucet
2. Enter your GitHub account to log in (no new account needed)
3. You'll receive 100 QNTM. Keep this page open — we'll need your address.

---

## Step 2: Install the SDK (1 min)

```bash
mkdir qntm-tutorial && cd qntm-tutorial
npm init -y
npm install @qntmchain/wallet-sdk
```

---

## Step 3: Generate your wallet (1 min)

Create `generate.js`:

```javascript
import { generateKey } from '@qntmchain/wallet-sdk';

const kp = await generateKey();

console.log('=== YOUR QNTM WALLET ===');
console.log('Address: ', kp.address);
console.log('');
console.log('MNEMONIC (SAVE THIS — it is your private key backup):');
console.log(kp.mnemonic);
console.log('');
console.log('Do NOT share your mnemonic with anyone.');
```

```bash
node generate.js
```

You'll see something like:
```
=== YOUR QNTM WALLET ===
Address:  qntm1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9

MNEMONIC (SAVE THIS):
abandon ability able about above absent absorb abstract absurd abuse access accident ...
```

**Copy your address.** Go back to the faucet and enter it to receive your 100 QNTM.

---

## Step 4: Check your balance (1 min)

Create `balance.js` (replace the address with yours):

```javascript
import { queryBalance } from '@qntmchain/wallet-sdk';

const balances = await queryBalance(
  'https://testnet.qntmchain.ai/rpc',
  'qntm1YOUR_ADDRESS_HERE'
);

if (balances.length === 0) {
  console.log('No balance yet. Did you request from the faucet?');
} else {
  balances.forEach(b => console.log(`${Number(b.amount) / 1_000_000} QNTM`));
}
```

```bash
node balance.js
# → 100 QNTM
```

---

## Step 5: Send your first transaction (3 min)

Create `send.js`. You'll send 1 QNTM to the QNTM Foundation address:

```javascript
import { keyFromMnemonic, signSend, broadcast, queryBalance } from '@qntmchain/wallet-sdk';

// Paste YOUR mnemonic from Step 3:
const MNEMONIC = 'abandon ability able about above absent ...';
const RECIPIENT = 'qntm1qntmfoundation000000000000000000foundation';
const NODE_RPC = 'https://testnet.qntmchain.ai/rpc';

async function main() {
  // Restore wallet from mnemonic
  const kp = await keyFromMnemonic(MNEMONIC);
  console.log('Wallet address:', kp.address);

  // Get account info from node (needed for sequence number)
  const accountResp = await fetch(
    `${NODE_RPC}/cosmos/auth/v1beta1/accounts/${kp.address}`
  );
  const { account } = await accountResp.json();
  const accountNumber = BigInt(account.account_number ?? 0);
  const sequence = BigInt(account.sequence ?? 0);

  console.log(`Account #${accountNumber}, sequence ${sequence}`);

  // Sign the transaction
  const stx = await signSend(kp, RECIPIENT, '1000000', 'uqntm', {
    chainId: 'qntm-testnet-1',
    accountNumber,
    sequence,
    gasLimit: 200000n,
    feeAmount: '1000',
    feeDenom: 'uqntm',
    memo: 'my first PQC transaction!',
  });

  console.log('Transaction signed with FN-DSA-512 (Falcon-512, FIPS 206)');
  console.log(`Signature size: ${stx.signature.length} bytes (vs 64 bytes for secp256k1)`);

  // Broadcast to the network
  console.log('Broadcasting...');
  const result = await broadcast(NODE_RPC, stx);
  
  if (result.code !== 0) {
    console.error('Transaction failed:', result.rawLog);
    process.exit(1);
  }

  console.log('');
  console.log('=== TRANSACTION CONFIRMED ===');
  console.log('TX hash:', result.txHash);
  console.log('View on explorer: https://testnet.qntmchain.ai/explorer/tx/' + result.txHash);
}

main().catch(console.error);
```

```bash
node send.js
```

Output:
```
Wallet address: qntm1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9
Account #1, sequence 0
Transaction signed with FN-DSA-512 (Falcon-512, FIPS 206)
Signature size: 617 bytes (vs 64 bytes for secp256k1)
Broadcasting...

=== TRANSACTION CONFIRMED ===
TX hash: A1B2C3D4E5F6...
View on explorer: https://testnet.qntmchain.ai/explorer/tx/A1B2C3D4E5F6...
```

---

## What just happened?

Your transaction was:
1. **Signed** with Falcon-512 (FN-DSA, FIPS 206) — a post-quantum lattice signature
2. **Verified** by the QNTM node's AnteHandler (rejects any non-PQC signature)
3. **Confirmed** by 3 validators, each signing with ML-DSA-65 (FIPS 204)
4. **Encrypted in transit** via ML-KEM-768 (FIPS 203) between nodes

Every piece of classical cryptography (ECDSA, Ed25519, X25519) is gone. This transaction will still be secure when quantum computers can break all of those.

---

## Next steps

- [SDK Documentation](sdk.md) — full API reference
- [Validator Guide](validator-guide.md) — run a validator and earn staking rewards
- [Contracts Guide](contracts.md) — deploy Solidity smart contracts to QNTM
- [GitHub](https://github.com/qntmchain/qntm-protocol) — audit the source code
