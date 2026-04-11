// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Permit.sol";
import "@openzeppelin/contracts/access/Ownable.sol";

/**
 * @title QNTMToken
 * @notice Example ERC-20 token deployed on the QNTM blockchain.
 *
 * This is an example contract demonstrating EVM compatibility on QNTM.
 * Standard OpenZeppelin ERC-20 with permit (EIP-2612) and ownable minting.
 *
 * Note: EVM transactions on QNTM are wrapped in Cosmos SDK transactions signed
 * with FN-DSA-512 at the outer layer. The EVM execution layer is Ethermint-compatible
 * and runs standard Solidity/Vyper contracts without modification.
 */
contract QNTMToken is ERC20, ERC20Permit, Ownable {
    uint8 private constant _DECIMALS = 18;
    uint256 public constant MAX_SUPPLY = 1_000_000_000 * 10 ** 18; // 1 billion tokens

    constructor(
        string memory name,
        string memory symbol,
        address initialOwner
    ) ERC20(name, symbol) ERC20Permit(name) Ownable(initialOwner) {}

    /**
     * @notice Mint new tokens. Only callable by the owner.
     * @param to Recipient address
     * @param amount Amount to mint (in wei, 18 decimals)
     */
    function mint(address to, uint256 amount) external onlyOwner {
        require(totalSupply() + amount <= MAX_SUPPLY, "QNTMToken: exceeds max supply");
        _mint(to, amount);
    }

    function decimals() public pure override returns (uint8) {
        return _DECIMALS;
    }
}
