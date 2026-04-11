# QNTM Wallet SDK Guide

Two SDKs — same interface, different runtimes:

| SDK | Package | Use case |
|-----|---------|----------|
| Go | `github.com/qntmchain/qntm-protocol/wallet/go` | Backend, validators, CLIs |
| TypeScript | `@qntmchain/wallet-sdk` | Browser, frontend, wallets |

Both use NIST-final PQC:
- **ML-DSA-65** (FIPS 204) for account key generation
- **FN-DSA-512** (FIPS 206) for transaction signing

---

## Go SDK

### Install

```bash
go get github.com/qntmchain/qntm-protocol/wallet/go

# liboqs required (CGO):
sudo apt-get install liboqs-dev   # Ubuntu
```

### Generate a keypair

```go
import "github.com/qntmchain/qntm-protocol/wallet/go/keys"

// New random keypair
kp, err := keys.Generate()
// kp.Mnemonic  → 24-word BIP-39 seed phrase (save this!)
// kp.Address   → "qntm1..."
// kp.PublicKey → ML-DSA-65 public key (1952 bytes)

// Restore from mnemonic
kp, err = keys.FromMnemonic("word word word ...")
```

### Send a transaction

```go
import (
    "context"
    "github.com/qntmchain/qntm-protocol/wallet/go/keys"
    "github.com/qntmchain/qntm-protocol/wallet/go/tx"
)

kp, _ := keys.FromMnemonic("your 24 words here")

cfg := tx.TxConfig{
    ChainID:       "qntm-testnet-1",
    AccountNumber: 1,
    Sequence:      0,
    GasLimit:      200000,
    FeeAmount:     "1000",
    Memo:          "",
}

stx, err := tx.SignSend(kp, "qntm1recipient...", "1000000", "uqntm", cfg)
if err != nil { /* handle */ }

client := tx.NewClient("https://rpc.testnet.qntmchain.ai")
result, err := client.Broadcast(context.Background(), stx, tx.BroadcastSync)
fmt.Println(result.TxResponse.TxHash)
```

### Query balance

```go
client := tx.NewClient("https://rpc.testnet.qntmchain.ai")
balances, err := client.QueryBalance(context.Background(), kp.Address)
for _, b := range balances {
    fmt.Printf("%s %s\n", b.Amount, b.Denom)
}
```

---

## TypeScript SDK

### Install

```bash
npm install @qntmchain/wallet-sdk
```

> The SDK bundles liboqs-js (WASM). No native dependencies. Works in browser and Node.js 18+.

### Generate a keypair

```typescript
import { generateKey, keyFromMnemonic } from '@qntmchain/wallet-sdk';

// New random keypair
const kp = await generateKey();
console.log(kp.mnemonic);  // "word word word ..." — save this!
console.log(kp.address);   // "qntm1..."

// Restore from mnemonic
const kp2 = await keyFromMnemonic('word word word ...');
```

### Send a transaction

```typescript
import { generateKey, signSend, broadcast } from '@qntmchain/wallet-sdk';

const kp = await keyFromMnemonic('your 24 words here');

const stx = await signSend(kp, 'qntm1recipient...', '1000000', 'uqntm', {
  chainId: 'qntm-testnet-1',
  accountNumber: 1n,
  sequence: 0n,
  gasLimit: 200000n,
  feeAmount: '1000',
  feeDenom: 'uqntm',
});

const result = await broadcast('https://rpc.testnet.qntmchain.ai', stx);
console.log(result.txHash);
```

### Query balance

```typescript
import { queryBalance } from '@qntmchain/wallet-sdk';

const balances = await queryBalance(
  'https://rpc.testnet.qntmchain.ai',
  'qntm1your-address-here'
);
balances.forEach(b => console.log(`${b.amount} ${b.denom}`));
```

### Browser usage (Vite example)

```typescript
// The SDK is tree-shakeable. Import only what you need.
import { generateKey } from '@qntmchain/wallet-sdk';

document.getElementById('generate-btn')!.addEventListener('click', async () => {
  const kp = await generateKey();
  document.getElementById('address')!.textContent = kp.address;
  document.getElementById('mnemonic')!.textContent = kp.mnemonic ?? '';
});
```

---

## Key Security Rules

1. **Never log or transmit private keys or mnemonics.** Both SDKs keep them in memory only.
2. **Back up the mnemonic.** It's the only way to recover the account. Losing it means losing access.
3. **Zero private keys after use** in long-running processes: `privateKey.fill(0)` (TypeScript) or copy-zero (Go).
4. **Account address ≠ signing key.** The ML-DSA-65 keypair generates your address (identity). The FN-DSA-512 keypair signs transactions. By default these are derived from the same mnemonic.
