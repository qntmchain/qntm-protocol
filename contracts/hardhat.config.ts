import { HardhatUserConfig } from "hardhat/config";
import "@nomicfoundation/hardhat-toolbox";
import "@nomicfoundation/hardhat-verify";

const config: HardhatUserConfig = {
  solidity: {
    version: "0.8.24",
    settings: {
      optimizer: { enabled: true, runs: 200 },
      viaIR: true,
    },
  },
  networks: {
    // Local development (single node)
    localhost: {
      url: "http://127.0.0.1:8545",
    },
    // QNTM testnet
    qntm_testnet: {
      url: process.env.QNTM_RPC_URL ?? "https://rpc.testnet.qntmchain.ai",
      chainId: 7777,
      accounts: process.env.DEPLOYER_PRIVATE_KEY
        ? [process.env.DEPLOYER_PRIVATE_KEY]
        : [],
    },
    // Local Docker testnet
    qntm_docker: {
      url: "http://localhost:26657",
      chainId: 7777,
      accounts: process.env.DEPLOYER_PRIVATE_KEY
        ? [process.env.DEPLOYER_PRIVATE_KEY]
        : [],
    },
  },
  etherscan: {
    apiKey: {
      qntm_testnet: process.env.EXPLORER_API_KEY ?? "placeholder",
    },
    customChains: [
      {
        network: "qntm_testnet",
        chainId: 7777,
        urls: {
          apiURL: "https://explorer.testnet.qntmchain.ai/api",
          browserURL: "https://explorer.testnet.qntmchain.ai",
        },
      },
    ],
  },
  paths: {
    sources: "./contracts",
    tests: "./test",
    cache: "./cache",
    artifacts: "./artifacts",
  },
};

export default config;
