// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import "@openzeppelin/contracts/token/ERC721/extensions/ERC721URIStorage.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/utils/Counters.sol";

/**
 * @title QNTMNFT
 * @notice Example ERC-721 NFT contract deployed on the QNTM blockchain.
 *
 * Demonstrates NFT deployment on QNTM's EVM-compatible chain.
 * Uses OpenZeppelin ERC721URIStorage for per-token metadata URIs.
 */
contract QNTMNFT is ERC721URIStorage, Ownable {
    using Counters for Counters.Counter;

    Counters.Counter private _tokenIdCounter;
    uint256 public constant MAX_SUPPLY = 10_000;

    event Minted(address indexed to, uint256 indexed tokenId, string tokenURI);

    constructor(address initialOwner)
        ERC721("QNTM NFT", "QNFT")
        Ownable(initialOwner)
    {}

    /**
     * @notice Mint a new NFT to the given address.
     * @param to Recipient address
     * @param uri Token metadata URI (IPFS or HTTPS)
     * @return tokenId The newly minted token ID
     */
    function mint(address to, string calldata uri) external onlyOwner returns (uint256) {
        uint256 tokenId = _tokenIdCounter.current();
        require(tokenId < MAX_SUPPLY, "QNTMNFT: max supply reached");

        _tokenIdCounter.increment();
        _safeMint(to, tokenId);
        _setTokenURI(tokenId, uri);

        emit Minted(to, tokenId, uri);
        return tokenId;
    }

    /**
     * @notice Returns the current total supply.
     */
    function totalSupply() external view returns (uint256) {
        return _tokenIdCounter.current();
    }
}
