package evm

import (
	"strings"

	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

const complianceRegistryABI = `[
		{
			"type": "constructor",
			"inputs": [
				{
					"name": "initialOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "isAllowed",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "isBlacklisted",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "isOperator",
			"inputs": [
				{ "name": "op", "type": "address", "internalType": "address" }
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "isWhitelisted",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "owner",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "renounceOwnership",
			"inputs": [],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setBlacklisted",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setBlacklistedBatch",
			"inputs": [
				{
					"name": "accounts",
					"type": "address[]",
					"internalType": "address[]"
				},
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setOperator",
			"inputs": [
				{ "name": "op", "type": "address", "internalType": "address" },
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setOperators",
			"inputs": [
				{
					"name": "ops",
					"type": "address[]",
					"internalType": "address[]"
				},
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setWhitelisted",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setWhitelistedBatch",
			"inputs": [
				{
					"name": "accounts",
					"type": "address[]",
					"internalType": "address[]"
				},
				{ "name": "allowed", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "transferOwnership",
			"inputs": [
				{
					"name": "newOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "event",
			"name": "BlacklistSet",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "allowed",
					"type": "bool",
					"indexed": false,
					"internalType": "bool"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OperatorSet",
			"inputs": [
				{
					"name": "operator",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "allowed",
					"type": "bool",
					"indexed": false,
					"internalType": "bool"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OwnershipTransferred",
			"inputs": [
				{
					"name": "previousOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "newOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "WhitelistSet",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "allowed",
					"type": "bool",
					"indexed": false,
					"internalType": "bool"
				}
			],
			"anonymous": false
		},
		{ "type": "error", "name": "NotOwnerOrOperator", "inputs": [] },
		{
			"type": "error",
			"name": "OwnableInvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "OwnableUnauthorizedAccount",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "ZeroAddress", "inputs": [] }
	]`

const oracleABI = `[
		{
			"type": "constructor",
			"inputs": [
				{
					"name": "initialOwner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "complianceRegistry",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "initialTwapWindow",
					"type": "uint32",
					"internalType": "uint32"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "REGISTRY",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IComplianceRegistry"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "increaseObservationCardinalityNext",
			"inputs": [
				{
					"name": "cardinalityNext",
					"type": "uint16",
					"internalType": "uint16"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "owner",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "pool",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IUniswapV3Pool"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "poolFee",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint24", "internalType": "uint24" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "quoteExactInput",
			"inputs": [
				{
					"name": "tokenIn",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "amountIn",
					"type": "uint128",
					"internalType": "uint128"
				}
			],
			"outputs": [
				{
					"name": "amountOut",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "renounceOwnership",
			"inputs": [],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setPool",
			"inputs": [
				{
					"name": "pool_",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setTwapWindow",
			"inputs": [
				{
					"name": "seconds_",
					"type": "uint32",
					"internalType": "uint32"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "token0",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "token1",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "transferOwnership",
			"inputs": [
				{
					"name": "newOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "twapWindow",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint32", "internalType": "uint32" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "watPriceUsdcE6",
			"inputs": [
				{ "name": "wat", "type": "address", "internalType": "address" },
				{ "name": "usdc", "type": "address", "internalType": "address" }
			],
			"outputs": [
				{
					"name": "usdcAmountE6",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "event",
			"name": "ObservationCardinalityIncreased",
			"inputs": [
				{
					"name": "cardinalityNext",
					"type": "uint16",
					"indexed": false,
					"internalType": "uint16"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OwnershipTransferred",
			"inputs": [
				{
					"name": "previousOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "newOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "PoolSet",
			"inputs": [
				{
					"name": "pool",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "token0",
					"type": "address",
					"indexed": false,
					"internalType": "address"
				},
				{
					"name": "token1",
					"type": "address",
					"indexed": false,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "TwapWindowSet",
			"inputs": [
				{
					"name": "seconds_",
					"type": "uint32",
					"indexed": false,
					"internalType": "uint32"
				}
			],
			"anonymous": false
		},
		{ "type": "error", "name": "InvalidTwapWindow", "inputs": [] },
		{ "type": "error", "name": "NotOwnerOrRegistryOperator", "inputs": [] },
		{
			"type": "error",
			"name": "OwnableInvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "OwnableUnauthorizedAccount",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "PoolNotSet", "inputs": [] },
		{ "type": "error", "name": "PoolTokenMismatch", "inputs": [] },
		{ "type": "error", "name": "ZeroAddress", "inputs": [] }
	]`

const erc721ABI = `[
		{
			"type": "constructor",
			"inputs": [
				{
					"name": "initialOwner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "complianceRegistry",
					"type": "address",
					"internalType": "address"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "REGISTRY",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IComplianceRegistry"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "approve",
			"inputs": [
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "balanceOf",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "getApproved",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "isApprovedForAll",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "operator",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "mint",
			"inputs": [
				{ "name": "to", "type": "address", "internalType": "address" },
				{ "name": "uri", "type": "string", "internalType": "string" }
			],
			"outputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "name",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "string", "internalType": "string" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "nextTokenId",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "owner",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "ownerOf",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "renounceOwnership",
			"inputs": [],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "safeTransferFrom",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "safeTransferFrom",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				},
				{ "name": "data", "type": "bytes", "internalType": "bytes" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setApprovalForAll",
			"inputs": [
				{
					"name": "operator",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "approved", "type": "bool", "internalType": "bool" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setTokenURI",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				},
				{ "name": "uri", "type": "string", "internalType": "string" }
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "supportsInterface",
			"inputs": [
				{
					"name": "interfaceId",
					"type": "bytes4",
					"internalType": "bytes4"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "symbol",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "string", "internalType": "string" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "tokenURI",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [
				{ "name": "", "type": "string", "internalType": "string" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "transferFrom",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "transferOwnership",
			"inputs": [
				{
					"name": "newOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "event",
			"name": "Approval",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "approved",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"indexed": true,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "ApprovalForAll",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "operator",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "approved",
					"type": "bool",
					"indexed": false,
					"internalType": "bool"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OwnershipTransferred",
			"inputs": [
				{
					"name": "previousOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "newOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "Transfer",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "to",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"indexed": true,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "error",
			"name": "ComplianceViolation",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721IncorrectOwner",
			"inputs": [
				{
					"name": "sender",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InsufficientApproval",
			"inputs": [
				{
					"name": "operator",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InvalidApprover",
			"inputs": [
				{
					"name": "approver",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InvalidOperator",
			"inputs": [
				{
					"name": "operator",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InvalidReceiver",
			"inputs": [
				{
					"name": "receiver",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721InvalidSender",
			"inputs": [
				{
					"name": "sender",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC721NonexistentToken",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{ "type": "error", "name": "NotOwnerOrRegistryOperator", "inputs": [] },
		{
			"type": "error",
			"name": "OwnableInvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "OwnableUnauthorizedAccount",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "TokenDoesNotExist",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{ "type": "error", "name": "ZeroAddress", "inputs": [] }
	]`

const marketplaceABI = `[
		{
			"type": "constructor",
			"inputs": [
				{
					"name": "initialOwner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "complianceRegistry",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "wat", "type": "address", "internalType": "address" },
				{
					"name": "oracle",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "usdc",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "miniatureNft",
					"type": "address",
					"internalType": "address"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "MINIATURE_NFT",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IERC721"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "ORACLE",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IOracle"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "REGISTRY",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IComplianceRegistry"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "USDC",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "WAT",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IERC20"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "buy",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "cancelListing",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "createListing",
			"inputs": [
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "priceWat",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "listingValueUsdcE6",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "listings",
			"inputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"outputs": [
				{
					"name": "seller",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "priceWat",
					"type": "uint256",
					"internalType": "uint256"
				},
				{ "name": "active", "type": "bool", "internalType": "bool" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "minListingValueUsdcE6",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "nextListingId",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "onERC721Received",
			"inputs": [
				{ "name": "", "type": "address", "internalType": "address" },
				{ "name": "", "type": "address", "internalType": "address" },
				{ "name": "", "type": "uint256", "internalType": "uint256" },
				{ "name": "", "type": "bytes", "internalType": "bytes" }
			],
			"outputs": [
				{ "name": "", "type": "bytes4", "internalType": "bytes4" }
			],
			"stateMutability": "pure"
		},
		{
			"type": "function",
			"name": "owner",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "renounceOwnership",
			"inputs": [],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "setMinListingValueUsdcE6",
			"inputs": [
				{
					"name": "minValueUsdcE6",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "transferOwnership",
			"inputs": [
				{
					"name": "newOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "event",
			"name": "ListingCancelled",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"indexed": true,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "ListingCreated",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"indexed": true,
					"internalType": "uint256"
				},
				{
					"name": "seller",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "nft",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "tokenId",
					"type": "uint256",
					"indexed": false,
					"internalType": "uint256"
				},
				{
					"name": "priceWat",
					"type": "uint256",
					"indexed": false,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "MinListingValueUpdated",
			"inputs": [
				{
					"name": "minListingValueUsdcE6",
					"type": "uint256",
					"indexed": false,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OwnershipTransferred",
			"inputs": [
				{
					"name": "previousOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "newOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "Sale",
			"inputs": [
				{
					"name": "listingId",
					"type": "uint256",
					"indexed": true,
					"internalType": "uint256"
				},
				{
					"name": "buyer",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{ "type": "error", "name": "InvalidListing", "inputs": [] },
		{
			"type": "error",
			"name": "ListingBelowMinValue",
			"inputs": [
				{
					"name": "valueUsdcE6",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "minUsdcE6",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{ "type": "error", "name": "ListingNotActive", "inputs": [] },
		{
			"type": "error",
			"name": "NotAllowed",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "NotApproved", "inputs": [] },
		{ "type": "error", "name": "NotSeller", "inputs": [] },
		{ "type": "error", "name": "NotTokenOwner", "inputs": [] },
		{
			"type": "error",
			"name": "OwnableInvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "OwnableUnauthorizedAccount",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "PriceZero", "inputs": [] },
		{
			"type": "error",
			"name": "ReentrancyGuardReentrantCall",
			"inputs": []
		},
		{ "type": "error", "name": "TransferFailed", "inputs": [] },
		{ "type": "error", "name": "ZeroAddress", "inputs": [] }
	]`

const erc20ABI = `[
		{
			"type": "constructor",
			"inputs": [
				{
					"name": "initialOwner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "complianceRegistry",
					"type": "address",
					"internalType": "address"
				}
			],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "REGISTRY",
			"inputs": [],
			"outputs": [
				{
					"name": "",
					"type": "address",
					"internalType": "contract IComplianceRegistry"
				}
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "allowance",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "spender",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "approve",
			"inputs": [
				{
					"name": "spender",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "value",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "balanceOf",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "burn",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "amount",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "decimals",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint8", "internalType": "uint8" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "mint",
			"inputs": [
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "amount",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "name",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "string", "internalType": "string" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "owner",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "address", "internalType": "address" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "renounceOwnership",
			"inputs": [],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "symbol",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "string", "internalType": "string" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "totalSupply",
			"inputs": [],
			"outputs": [
				{ "name": "", "type": "uint256", "internalType": "uint256" }
			],
			"stateMutability": "view"
		},
		{
			"type": "function",
			"name": "transfer",
			"inputs": [
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "value",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "transferFrom",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"internalType": "address"
				},
				{ "name": "to", "type": "address", "internalType": "address" },
				{
					"name": "value",
					"type": "uint256",
					"internalType": "uint256"
				}
			],
			"outputs": [{ "name": "", "type": "bool", "internalType": "bool" }],
			"stateMutability": "nonpayable"
		},
		{
			"type": "function",
			"name": "transferOwnership",
			"inputs": [
				{
					"name": "newOwner",
					"type": "address",
					"internalType": "address"
				}
			],
			"outputs": [],
			"stateMutability": "nonpayable"
		},
		{
			"type": "event",
			"name": "Approval",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "spender",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "value",
					"type": "uint256",
					"indexed": false,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "OwnershipTransferred",
			"inputs": [
				{
					"name": "previousOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "newOwner",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				}
			],
			"anonymous": false
		},
		{
			"type": "event",
			"name": "Transfer",
			"inputs": [
				{
					"name": "from",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "to",
					"type": "address",
					"indexed": true,
					"internalType": "address"
				},
				{
					"name": "value",
					"type": "uint256",
					"indexed": false,
					"internalType": "uint256"
				}
			],
			"anonymous": false
		},
		{
			"type": "error",
			"name": "ComplianceViolation",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InsufficientAllowance",
			"inputs": [
				{
					"name": "spender",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "allowance",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "needed",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InsufficientBalance",
			"inputs": [
				{
					"name": "sender",
					"type": "address",
					"internalType": "address"
				},
				{
					"name": "balance",
					"type": "uint256",
					"internalType": "uint256"
				},
				{
					"name": "needed",
					"type": "uint256",
					"internalType": "uint256"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InvalidApprover",
			"inputs": [
				{
					"name": "approver",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InvalidReceiver",
			"inputs": [
				{
					"name": "receiver",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InvalidSender",
			"inputs": [
				{
					"name": "sender",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "ERC20InvalidSpender",
			"inputs": [
				{
					"name": "spender",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "NotOwnerOrRegistryOperator", "inputs": [] },
		{
			"type": "error",
			"name": "OwnableInvalidOwner",
			"inputs": [
				{
					"name": "owner",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{
			"type": "error",
			"name": "OwnableUnauthorizedAccount",
			"inputs": [
				{
					"name": "account",
					"type": "address",
					"internalType": "address"
				}
			]
		},
		{ "type": "error", "name": "ZeroAddress", "inputs": [] }
	]`

func mustParseABI(jsonABI string) abi.ABI {
	parsed, err := abi.JSON(strings.NewReader(jsonABI))
	if err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "Failed to parse ABI", "abi", logging.Fields{
			"error": err.Error(),
		})
	}
	return parsed
}
