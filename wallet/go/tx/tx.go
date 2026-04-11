// Package tx implements FN-DSA-512 transaction signing and broadcast for the QNTM wallet SDK.
//
// Transaction flow:
//  1. Build a Cosmos SDK Tx (body: messages, auth_info: fee + pubkey)
//  2. Compute SignDoc bytes (canonical protobuf serialisation)
//  3. Sign with FN-DSA-512 private key
//  4. Broadcast to node RPC via POST /cosmos/tx/v1beta1/txs
package tx

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/qntmchain/qntm-protocol/crypto/fndsa"
	"github.com/qntmchain/qntm-protocol/wallet/go/keys"
)

const (
	broadcastPath  = "/cosmos/tx/v1beta1/txs"
	queryBalancePath = "/cosmos/bank/v1beta1/balances"
	httpTimeout    = 15 * time.Second
)

// BroadcastMode controls how the node acknowledges the transaction.
type BroadcastMode string

const (
	// BroadcastSync waits for CheckTx (mempool acceptance) before returning.
	BroadcastSync BroadcastMode = "BROADCAST_MODE_SYNC"
	// BroadcastAsync returns immediately after receiving the transaction.
	BroadcastAsync BroadcastMode = "BROADCAST_MODE_ASYNC"
)

// TxConfig holds the parameters needed to sign and broadcast a transaction.
type TxConfig struct {
	ChainID       string
	AccountNumber uint64
	Sequence      uint64
	GasLimit      uint64
	FeeAmount     string // e.g. "1000uqntm"
	Memo          string
}

// SignedTx is a signed transaction ready to broadcast.
type SignedTx struct {
	BodyBytes     []byte
	AuthInfoBytes []byte
	Signature     []byte
	PubKey        fndsa.PublicKey
}

// MsgSend represents a bank send message.
type MsgSend struct {
	FromAddress string `json:"from_address"`
	ToAddress   string `json:"to_address"`
	Amount      []Coin `json:"amount"`
}

// Coin represents a token amount.
type Coin struct {
	Denom  string `json:"denom"`
	Amount string `json:"amount"`
}

// BroadcastResponse is the node's response to a broadcast request.
type BroadcastResponse struct {
	TxResponse struct {
		TxHash    string `json:"txhash"`
		Code      int    `json:"code"`
		RawLog    string `json:"raw_log"`
		GasUsed   string `json:"gas_used"`
		GasWanted string `json:"gas_wanted"`
	} `json:"tx_response"`
}

// BalanceResponse is the node's response to a balance query.
type BalanceResponse struct {
	Balances []Coin `json:"balances"`
}

// Client handles transaction signing and RPC calls.
type Client struct {
	nodeRPC    string
	httpClient *http.Client
}

// NewClient creates a wallet client for the given node RPC URL.
func NewClient(nodeRPC string) *Client {
	return &Client{
		nodeRPC: nodeRPC,
		httpClient: &http.Client{
			Timeout: httpTimeout,
		},
	}
}

// SignSend signs a bank send transaction.
func SignSend(kp keys.KeyPair, to, amount, denom string, cfg TxConfig) (SignedTx, error) {
	if len(kp.PrivateKey) == 0 {
		return SignedTx{}, errors.New("tx: keypair has no private key")
	}

	// Build the sign doc — a simplified JSON representation for signing.
	// In production, this uses protobuf SignDoc as specified by Cosmos SDK.
	signDoc := buildSignDoc(kp.Address, to, amount, denom, cfg)
	signBytes, err := json.Marshal(signDoc)
	if err != nil {
		return SignedTx{}, fmt.Errorf("tx: marshal sign doc: %w", err)
	}

	// Sign with FN-DSA-512.
	sig, err := fndsa.Sign(kp.PrivateKey, signBytes, fndsa.Level1)
	if err != nil {
		return SignedTx{}, fmt.Errorf("tx: sign: %w", err)
	}

	return SignedTx{
		BodyBytes: signBytes,
		Signature: sig,
		PubKey:    kp.PublicKey,
	}, nil
}

// Broadcast broadcasts a signed transaction to the node.
func (c *Client) Broadcast(ctx context.Context, stx SignedTx, mode BroadcastMode) (BroadcastResponse, error) {
	// Build the broadcast request body.
	body := map[string]interface{}{
		"tx": map[string]interface{}{
			"body": map[string]interface{}{
				"messages": json.RawMessage(stx.BodyBytes),
			},
			"auth_info": map[string]interface{}{
				"signer_infos": []map[string]interface{}{{
					"public_key": map[string]interface{}{
						"@type": "/qntmchain.crypto.v1.PubKeyFNDSA512",
						"key":   base64.StdEncoding.EncodeToString(stx.PubKey),
					},
					"mode_info": map[string]interface{}{
						"single": map[string]string{"mode": "SIGN_MODE_DIRECT"},
					},
				}},
			},
			"signatures": []string{base64.StdEncoding.EncodeToString(stx.Signature)},
		},
		"mode": string(mode),
	}

	data, err := json.Marshal(body)
	if err != nil {
		return BroadcastResponse{}, fmt.Errorf("broadcast: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.nodeRPC+broadcastPath, bytes.NewReader(data))
	if err != nil {
		return BroadcastResponse{}, fmt.Errorf("broadcast: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return BroadcastResponse{}, fmt.Errorf("broadcast: http: %w", err)
	}
	defer resp.Body.Close()

	var result BroadcastResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return BroadcastResponse{}, fmt.Errorf("broadcast: decode: %w", err)
	}
	if result.TxResponse.Code != 0 {
		return result, fmt.Errorf("broadcast: node error code %d: %s",
			result.TxResponse.Code, result.TxResponse.RawLog)
	}
	return result, nil
}

// QueryBalance returns the token balances for a QNTM address.
func (c *Client) QueryBalance(ctx context.Context, address string) ([]Coin, error) {
	url := fmt.Sprintf("%s%s/%s", c.nodeRPC, queryBalancePath, address)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("query: request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query: http: %w", err)
	}
	defer resp.Body.Close()

	var result BalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("query: decode: %w", err)
	}
	return result.Balances, nil
}

// buildSignDoc constructs the canonical sign document for a bank send transaction.
func buildSignDoc(from, to, amount, denom string, cfg TxConfig) map[string]interface{} {
	return map[string]interface{}{
		"chain_id":       cfg.ChainID,
		"account_number": fmt.Sprintf("%d", cfg.AccountNumber),
		"sequence":       fmt.Sprintf("%d", cfg.Sequence),
		"fee": map[string]interface{}{
			"amount":   []Coin{{Denom: denom, Amount: cfg.FeeAmount}},
			"gas":      fmt.Sprintf("%d", cfg.GasLimit),
		},
		"msgs": []map[string]interface{}{{
			"@type":        "/cosmos.bank.v1beta1.MsgSend",
			"from_address": from,
			"to_address":   to,
			"amount":       []Coin{{Denom: denom, Amount: amount}},
		}},
		"memo": cfg.Memo,
	}
}
