/**
 * @qntmchain/wallet-sdk
 *
 * Post-quantum wallet SDK for the QNTM blockchain.
 * Browser and Node.js compatible. PQC via liboqs WASM.
 *
 * @example
 * ```typescript
 * import { generateKey, signSend, broadcast } from '@qntmchain/wallet-sdk';
 *
 * // Generate a new keypair
 * const kp = await generateKey();
 * console.log(kp.address); // qntm1...
 * console.log(kp.mnemonic); // 24-word BIP-39 mnemonic — save this!
 *
 * // Sign a transaction
 * const stx = await signSend(kp, 'qntm1recipient...', '1000000', 'uqntm', {
 *   chainId: 'qntm-testnet-1',
 *   accountNumber: 1n,
 *   sequence: 0n,
 *   gasLimit: 200000n,
 *   feeAmount: '1000',
 *   feeDenom: 'uqntm',
 * });
 *
 * // Broadcast
 * const result = await broadcast('https://rpc.testnet.qntmchain.ai', stx);
 * console.log(result.txHash);
 * ```
 */

export { generateKey, keyFromMnemonic, addressFromPubKey, validateAddress } from './keys.js';
export type { KeyPair } from './keys.js';

export { signSend, verifySig, broadcast, queryBalance } from './tx.js';
export type { TxConfig, SignedTx, BroadcastResponse, Coin, MsgSend } from './tx.js';
