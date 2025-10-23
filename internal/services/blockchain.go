package services

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"copy-trading-bot/internal/config"
	"copy-trading-bot/pkg/logger"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/shopspring/decimal"
)

type BlockchainService struct {
	client     *ethclient.Client
	privateKey *ecdsa.PrivateKey
	chainID    *big.Int
	config     config.BSCConfig
	logger     *logger.Logger
}

func NewBlockchainService(cfg config.BSCConfig, logger *logger.Logger) *BlockchainService {
	client, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		logger.Fatal("Failed to connect to BSC", err)
	}

	privateKey, err := crypto.HexToECDSA(cfg.PrivateKey)
	if err != nil {
		logger.Fatal("Failed to parse private key", err)
	}

	chainID := big.NewInt(cfg.ChainID)

	return &BlockchainService{
		client:     client,
		privateKey: privateKey,
		chainID:    chainID,
		config:     cfg,
		logger:     logger,
	}
}

func (bs *BlockchainService) GetBalance(address common.Address) (*big.Int, error) {
	balance, err := bs.client.BalanceAt(context.Background(), address, nil)
	if err != nil {
		return nil, err
	}
	return balance, nil
}

func (bs *BlockchainService) GetTokenBalance(tokenAddress, holderAddress common.Address) (*big.Int, error) {
	// ERC20 balanceOf function signature
	balanceOfSignature := "0x70a08231"

	// Pad the holder address to 32 bytes
	paddedAddress := common.LeftPadBytes(holderAddress.Bytes(), 32)

	// Create the data payload
	data := append(common.FromHex(balanceOfSignature), paddedAddress...)

	// Create the call message
	callMsg := ethereum.CallMsg{
		To:   &tokenAddress,
		Data: data,
	}

	// Execute the call
	result, err := bs.client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		return nil, err
	}

	// Convert result to big.Int
	balance := new(big.Int).SetBytes(result)
	return balance, nil
}

func (bs *BlockchainService) GetTokenSymbol(tokenAddress common.Address) (string, error) {
	// ERC20 symbol() function signature
	symbolSignature := "0x95d89b41"

	callMsg := ethereum.CallMsg{
		To:   &tokenAddress,
		Data: common.FromHex(symbolSignature),
	}

	result, err := bs.client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		return "", err
	}

	// Decode the string result (skip first 32 bytes which is the offset)
	if len(result) < 64 {
		return "", fmt.Errorf("invalid symbol response")
	}

	// Extract the string length
	length := new(big.Int).SetBytes(result[32:64]).Uint64()

	// Extract the string data
	if len(result) < int(64+length) {
		return "", fmt.Errorf("invalid symbol data")
	}

	symbol := string(result[64 : 64+length])
	return strings.TrimRight(symbol, "\x00"), nil
}

func (bs *BlockchainService) GetTokenDecimals(tokenAddress common.Address) (uint8, error) {
	// ERC20 decimals() function signature
	decimalsSignature := "0x313ce567"

	callMsg := ethereum.CallMsg{
		To:   &tokenAddress,
		Data: common.FromHex(decimalsSignature),
	}

	result, err := bs.client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		return 0, err
	}

	// Convert result to uint8
	decimals := uint8(result[len(result)-1])
	return decimals, nil
}

func (bs *BlockchainService) SwapTokens(tokenAddress, recipient common.Address, amount *big.Int, minAmountOut *big.Int) (string, error) {
	// This is a simplified swap implementation
	// In production, you would integrate with PancakeSwap or other DEX contracts

	// For now, we'll simulate a swap by transferring tokens
	// In a real implementation, you would call the DEX contract's swap function

	// Get the public key from private key
	publicKey := bs.privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Get nonce
	nonce, err := bs.client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return "", err
	}

	// Get gas price
	gasPrice, err := bs.client.SuggestGasPrice(context.Background())
	if err != nil {
		return "", err
	}

	// Create transaction
	tx := types.NewTransaction(nonce, tokenAddress, big.NewInt(0), 100000, gasPrice, nil)

	// Sign transaction
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(bs.chainID), bs.privateKey)
	if err != nil {
		return "", err
	}

	// Send transaction
	err = bs.client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return "", err
	}

	return signedTx.Hash().Hex(), nil
}

func (bs *BlockchainService) GetTransactionReceipt(txHash common.Hash) (*ethereum.Receipt, error) {
	receipt, err := bs.client.TransactionReceipt(context.Background(), txHash)
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

func (bs *BlockchainService) EstimateGas(to common.Address, data []byte) (uint64, error) {
	callMsg := ethereum.CallMsg{
		To:   &to,
		Data: data,
	}

	gasLimit, err := bs.client.EstimateGas(context.Background(), callMsg)
	if err != nil {
		return 0, err
	}

	return gasLimit, nil
}

func (bs *BlockchainService) GetCurrentGasPrice() (*big.Int, error) {
	gasPrice, err := bs.client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, err
	}
	return gasPrice, nil
}

func (bs *BlockchainService) ConvertToWei(amount decimal.Decimal, decimals int32) *big.Int {
	multiplier := decimal.NewFromInt(10).Pow(decimal.NewFromInt(int64(decimals)))
	weiAmount := amount.Mul(multiplier)
	return weiAmount.BigInt()
}

func (bs *BlockchainService) ConvertFromWei(amount *big.Int, decimals int32) decimal.Decimal {
	multiplier := decimal.NewFromInt(10).Pow(decimal.NewFromInt(int64(decimals)))
	weiDecimal := decimal.NewFromBigInt(amount, 0)
	return weiDecimal.Div(multiplier)
}
