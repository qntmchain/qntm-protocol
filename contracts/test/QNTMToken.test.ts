import { expect } from "chai";
import { ethers } from "hardhat";
import { QNTMToken } from "../typechain-types";

describe("QNTMToken", () => {
  let token: QNTMToken;
  let owner: Awaited<ReturnType<typeof ethers.getSigner>>;
  let user: Awaited<ReturnType<typeof ethers.getSigner>>;

  beforeEach(async () => {
    [owner, user] = await ethers.getSigners();
    const factory = await ethers.getContractFactory("QNTMToken");
    token = await factory.deploy("QNTM Token", "QNTM", owner.address) as QNTMToken;
    await token.waitForDeployment();
  });

  it("has correct name and symbol", async () => {
    expect(await token.name()).to.equal("QNTM Token");
    expect(await token.symbol()).to.equal("QNTM");
    expect(await token.decimals()).to.equal(18);
  });

  it("mints tokens to recipient", async () => {
    const amount = ethers.parseEther("1000");
    await token.mint(user.address, amount);
    expect(await token.balanceOf(user.address)).to.equal(amount);
    expect(await token.totalSupply()).to.equal(amount);
  });

  it("rejects mint from non-owner", async () => {
    await expect(
      token.connect(user).mint(user.address, ethers.parseEther("1"))
    ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount");
  });

  it("enforces max supply", async () => {
    const maxSupply = await token.MAX_SUPPLY();
    await token.mint(owner.address, maxSupply);
    await expect(
      token.mint(owner.address, 1n)
    ).to.be.revertedWith("QNTMToken: exceeds max supply");
  });

  it("supports ERC-20 transfers", async () => {
    await token.mint(owner.address, ethers.parseEther("100"));
    await token.transfer(user.address, ethers.parseEther("10"));
    expect(await token.balanceOf(user.address)).to.equal(ethers.parseEther("10"));
  });
});
