/**
 * QNTM Wallet SDK — Transaction Signing and Broadcast
 *
 * Signs transactions with FN-DSA-512 (Falcon-512, FIPS 206) and broadcasts
 * them to the QNTM node RPC.
 */

import OQS from 'liboqs-js';
import type { KeyPair } from './keys.js';

const FN_DSA_ALG = 'Falcon-512';

export interface TxConfig {
  chainId: string;
  accountNumber: bigint;
  sequence: bigint;
  gasLimit: bigint;
  feeAmount: string;  // e.g. "1000"
  feeDenom: string;   // e.g. "uqntm"
  memo?: string;
}

export interface Coin {
  denom: string;
  amount: string;
}

export interface MsgSend {
  fromAddress: string;
  toAddress: string;
  amount: Coin[];
}

export interface SignedTx {
  bodyBytes: Uint8Array;
  authInfoBytes: Uint8Array;
  signature: Uint8Array;
  publicKey: Uint8Array;
}

export interface BroadcastResponse {
  txHash: string;
  code: number;
  rawLog: string;
  gasUsed: string;
}

/** Sign a bank send transaction with FN-DSA-512. */
export async function signSend(
  kp: KeyPair,
  to: string,
  amount: string,
  denom: string,
  cfg: TxConfig,
): Promise<SignedTx> {
  const signDoc = buildSignDoc(kp.address, to, amount, denom, cfg);
  const signBytes = new TextEncoder().encode(JSON.stringify(signDoc));

  // Sign with FN-DSA-512 via liboqs WASM
  const oqs = await OQS.loadModule();
  const signer = new oqs.Signature(FN_DSA_ALG, kp.privateKey);
  const signature = signer.sign(signBytes);
  signer.free();

  return {
    bodyBytes: signBytes,
    authInfoBytes: new Uint8Array(0), // populated by full protobuf encoding
    signature,
    publicKey: kp.publicKey,
  };
}

/** Verify an FN-DSA-512 signature (for client-side verification before broadcast). */
export async function verifySig(
  publicKey: Uint8Array,
  message: Uint8Array,
  signature: Uint8Array,
): Promise<boolean> {
  const oqs = await OQS.loadModule();
  const verifier = new oqs.Signature(FN_DSA_ALG);
  const valid = verifier.verify(message, signature, publicKey);
  verifier.free();
  return valid;
}

/** Broadcast a signed transaction to the node RPC. */
export async function broadcast(
  nodeRPC: string,
  stx: SignedTx,
  mode: 'BROADCAST_MODE_SYNC' | 'BROADCAST_MODE_ASYNC' = 'BROADCAST_MODE_SYNC',
): Promise<BroadcastResponse> {
  const body = {
    tx: {
      body: { messages: JSON.parse(new TextDecoder().decode(stx.bodyBytes)) },
      auth_info: {
        signer_infos: [{
          public_key: {
            '@type': '/qntmchain.crypto.v1.PubKeyFNDSA512',
            key: toBase64(stx.publicKey),
          },
          mode_info: { single: { mode: 'SIGN_MODE_DIRECT' } },
        }],
      },
      signatures: [toBase64(stx.signature)],
    },
    mode,
  };

  const resp = await fetch(`${nodeRPC}/cosmos/tx/v1beta1/txs`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

  if (!resp.ok) {
    throw new Error(`broadcast: HTTP ${resp.status}: ${await resp.text()}`);
  }

  const data = await resp.json() as { tx_response: { txhash: string; code: number; raw_log: string; gas_used: string } };
  return {
    txHash: data.tx_response.txhash,
    code: data.tx_response.code,
    rawLog: data.tx_response.raw_log,
    gasUsed: data.tx_response.gas_used,
  };
}

/** Query the token balances for a QNTM address. */
export async function queryBalance(
  nodeRPC: string,
  address: string,
): Promise<Coin[]> {
  const resp = await fetch(`${nodeRPC}/cosmos/bank/v1beta1/balances/${address}`);
  if (!resp.ok) {
    throw new Error(`queryBalance: HTTP ${resp.status}`);
  }
  const data = await resp.json() as { balances: Coin[] };
  return data.balances;
}

function buildSignDoc(
  from: string,
  to: string,
  amount: string,
  denom: string,
  cfg: TxConfig,
): Record<string, unknown> {
  return {
    chain_id: cfg.chainId,
    account_number: cfg.accountNumber.toString(),
    sequence: cfg.sequence.toString(),
    fee: {
      amount: [{ denom: cfg.feeDenom, amount: cfg.feeAmount }],
      gas: cfg.gasLimit.toString(),
    },
    msgs: [{
      '@type': '/cosmos.bank.v1beta1.MsgSend',
      from_address: from,
      to_address: to,
      amount: [{ denom, amount }],
    }],
    memo: cfg.memo ?? '',
  };
}

function toBase64(bytes: Uint8Array): string {
  let binary = '';
  for (const b of bytes) binary += String.fromCharCode(b);
  return btoa(binary);
}
