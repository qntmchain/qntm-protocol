// Package app wires together the QNTM blockchain application.
//
// QNTM is built on Cosmos SDK v0.50 with:
//   - CometBFT v0.38 (ML-DSA fork) for consensus
//   - Ethermint v0.21 for EVM execution (Solidity/Vyper contracts)
//   - FN-DSA-512 AnteHandler for transaction signature enforcement
//   - ML-KEM-768 P2P handshake in the CometBFT fork
//
// Module set (Cosmos SDK standard + Ethermint EVM):
//   auth, bank, staking, slashing, gov, distribution, params, crisis,
//   evm (Ethermint), feemarket (Ethermint), erc20 (Ethermint ICS-20 bridge)
//
// The EVM module accepts standard Ethereum transactions (EIP-1559) and
// Solidity/Vyper smart contracts. EVM transactions are wrapped in Cosmos SDK
// transactions and signed with FN-DSA-512 at the outer layer.
package app

import (
	"io"
	"os"
	"path/filepath"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/x/auth"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/bank"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/staking"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/cobra"

	"github.com/qntmchain/qntm-protocol/node/ante"
)

const (
	// AppName is the application name.
	AppName = "qntmd"

	// DefaultNodeHome is the default home directory for the node.
	DefaultNodeHome = ".qntmd"

	// BondDenom is the staking token denomination.
	BondDenom = "uqntm"

	// AccountAddressPrefix is the bech32 prefix for QNTM accounts.
	AccountAddressPrefix = "qntm"

	// ChainID is the default testnet chain ID.
	ChainID = "qntm-testnet-1"
)

// QNTMApp is the QNTM blockchain application.
type QNTMApp struct {
	*baseapp.BaseApp

	cdc               *codec.ProtoCodec
	interfaceRegistry codectypes.InterfaceRegistry

	// Module keepers
	AccountKeeper authkeeper.AccountKeeper
	BankKeeper    bankkeeper.Keeper
	StakingKeeper *stakingkeeper.Keeper

	// Module manager
	mm *module.Manager
}

// NewQNTMApp creates a new QNTM application instance.
func NewQNTMApp(
	logger server.Logger,
	db dbm.DB,
	traceStore io.Writer,
	loadLatest bool,
	appOpts servertypes.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) *QNTMApp {
	interfaceRegistry, _ := codectypes.NewInterfaceRegistryWithOptions(codectypes.InterfaceRegistryOptions{
		ProtoFiles: nil,
	})
	cdc := codec.NewProtoCodec(interfaceRegistry)

	bApp := baseapp.NewBaseApp(AppName, logger, db, nil, baseAppOptions...)
	bApp.SetCommitMultiStoreTracer(traceStore)

	app := &QNTMApp{
		BaseApp:           bApp,
		cdc:               cdc,
		interfaceRegistry: interfaceRegistry,
	}

	// Register module codecs.
	authtypes.RegisterInterfaces(interfaceRegistry)
	banktypes.RegisterInterfaces(interfaceRegistry)
	stakingtypes.RegisterInterfaces(interfaceRegistry)

	// Initialize keys.
	keys := sdk.NewKVStoreKeys(
		authtypes.StoreKey,
		banktypes.StoreKey,
		stakingtypes.StoreKey,
	)

	// Initialize keepers.
	app.AccountKeeper = authkeeper.NewAccountKeeper(
		cdc,
		keys[authtypes.StoreKey],
		authtypes.ProtoBaseAccount,
		map[string][]string{
			stakingtypes.BondedPoolName:    {authtypes.Burner, authtypes.Staker},
			stakingtypes.NotBondedPoolName: {authtypes.Burner, authtypes.Staker},
		},
		AccountAddressPrefix,
		authtypes.NewModuleAddress(authtypes.ModuleName).String(),
	)

	app.BankKeeper = bankkeeper.NewKeeper(
		cdc,
		keys[banktypes.StoreKey],
		app.AccountKeeper,
		nil,
		authtypes.NewModuleAddress(authtypes.ModuleName).String(),
		logger,
	)

	// Set AnteHandler — PQC enforcement is the first check.
	app.SetAnteHandler(
		ante.NewQNTMAnteHandler(
			app.AccountKeeper,
			app.BankKeeper,
			ante.DefaultSigGasConsumer,
		),
	)

	// Mount stores.
	app.MountKVStores(keys)

	if loadLatest {
		if err := app.LoadLatestVersion(); err != nil {
			panic(err)
		}
	}

	return app
}

// NewRootCmd creates the qntmd root command.
func NewRootCmd() *cobra.Command {
	sdk.GetConfig().SetBech32PrefixForAccount(AccountAddressPrefix, AccountAddressPrefix+"pub")

	rootCmd := &cobra.Command{
		Use:   AppName,
		Short: "QNTM: Post-Quantum Blockchain Node",
		Long: `qntmd — the QNTM post-quantum blockchain node.

QNTM uses NIST-final PQC algorithms exclusively:
  - FN-DSA-512 (FIPS 206) for transaction signing
  - ML-DSA-65  (FIPS 204) for validator consensus
  - ML-KEM-768 (FIPS 203) for P2P encryption`,
	}

	rootCmd.AddCommand(
		server.NewStartCmd(newAppCreator(), DefaultNodeHome),
		server.NewExportCmd(newAppCreator(), DefaultNodeHome),
	)

	return rootCmd
}

func newAppCreator() servertypes.AppCreator {
	return func(logger server.Logger, db dbm.DB, traceStore io.Writer, appOpts servertypes.AppOptions) servertypes.Application {
		home := appOpts.Get(server.FlagHome).(string)
		if home == "" {
			home = filepath.Join(os.ExpandEnv("$HOME"), DefaultNodeHome)
		}
		return NewQNTMApp(logger, db, traceStore, true, appOpts)
	}
}

// RegisterAPIRoutes registers application-specific API routes.
func (app *QNTMApp) RegisterAPIRoutes(_ *server.APIServer, _ server.APIConfig) {}

// Name returns the application name.
func (app *QNTMApp) Name() string { return AppName }
