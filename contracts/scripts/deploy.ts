import { ethers } from "hardhat";

async function main() {
  const [deployer] = await ethers.getSigners();
  console.log("Deploying with:", deployer.address);
  console.log("Balance:", ethers.formatEther(await deployer.provider.getBalance(deployer.address)), "QNTM");

  // Deploy ERC-20
  const TokenFactory = await ethers.getContractFactory("QNTMToken");
  const token = await TokenFactory.deploy("QNTM Token", "QNTM", deployer.address);
  await token.waitForDeployment();
  const tokenAddr = await token.getAddress();
  console.log("QNTMToken deployed to:", tokenAddr);

  // Deploy ERC-721
  const NFTFactory = await ethers.getContractFactory("QNTMNFT");
  const nft = await NFTFactory.deploy(deployer.address);
  await nft.waitForDeployment();
  const nftAddr = await nft.getAddress();
  console.log("QNTMNFT deployed to:", nftAddr);

  console.log("\nDeployment complete. Add to hardhat.config.ts for verification:");
  console.log(`  QNTMToken: ${tokenAddr}`);
  console.log(`  QNTMNFT:   ${nftAddr}`);
}

main().catch((e) => { console.error(e); process.exit(1); });
