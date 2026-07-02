package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	rpc := flag.String("rpc", "", "RPC URL")
	keystorePath := flag.String("keystore", "", "Path to the encrypted keystore file")
	passwordPath := flag.String("password-file", "", "Path to a file containing the keystore password")
	to := flag.String("to", "", "Recipient address")
	amount := flag.String("amount", "", "Transfer amount in ether")
	flag.Parse()

	if *rpc == "" || *keystorePath == "" || *passwordPath == "" || *to == "" || *amount == "" {
		log.Fatal("missing required arguments: --rpc --keystore --password-file --to --amount")
	}
	if !common.IsHexAddress(*to) {
		log.Fatalf("invalid recipient address: %s", *to)
	}

	client, err := ethclient.Dial(*rpc)
	if err != nil {
		log.Fatalf("failed to connect to RPC endpoint: %v", err)
	}

	privateKey, from, err := loadPrivateKey(*keystorePath, *passwordPath)
	if err != nil {
		log.Fatalf("failed to load keystore: %v", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatalf("failed to get chain ID: %v", err)
	}

	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		log.Fatalf("failed to get pending nonce for %s: %v", from.Hex(), err)
	}

	amountWei, err := etherToWei(*amount)
	if err != nil {
		log.Fatalf("invalid amount: %v", err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatalf("failed to get gas price: %v", err)
	}

	tx := types.NewTransaction(
		nonce,
		common.HexToAddress(*to),
		amountWei,
		21000,
		gasPrice,
		nil,
	)

	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), privateKey)
	if err != nil {
		log.Fatalf("failed to sign transaction: %v", err)
	}

	if err := client.SendTransaction(context.Background(), signedTx); err != nil {
		log.Fatalf("failed to broadcast transaction: %v", err)
	}

	fmt.Printf("Transfer sent\nFrom: %s\nTx hash: %s\n", from.Hex(), signedTx.Hash().Hex())
}

func loadPrivateKey(keystorePath, passwordPath string) (*ecdsa.PrivateKey, common.Address, error) {
	info, err := os.Stat(keystorePath)
	if err != nil {
		return nil, common.Address{}, err
	}
	if info.IsDir() {
		return nil, common.Address{}, fmt.Errorf("keystore must be a file, not a directory")
	}

	keyJSON, err := os.ReadFile(filepath.Clean(keystorePath))
	if err != nil {
		return nil, common.Address{}, err
	}
	passwordBytes, err := os.ReadFile(filepath.Clean(passwordPath))
	if err != nil {
		return nil, common.Address{}, err
	}

	key, err := keystore.DecryptKey(keyJSON, string(bytes.TrimSpace(passwordBytes)))
	if err != nil {
		return nil, common.Address{}, err
	}
	return key.PrivateKey, key.Address, nil
}

func etherToWei(amount string) (*big.Int, error) {
	whole, fractional, ok := strings.Cut(strings.TrimSpace(amount), ".")
	if !ok {
		fractional = ""
	}
	if whole == "" {
		whole = "0"
	}
	if strings.HasPrefix(whole, "-") || len(fractional) > 18 {
		return nil, fmt.Errorf("amount must be a positive decimal with at most 18 fractional digits")
	}
	if !isDecimal(whole) || (fractional != "" && !isDecimal(fractional)) {
		return nil, fmt.Errorf("amount %q is not a decimal number", amount)
	}

	weiString := strings.TrimLeft(whole+fractional+strings.Repeat("0", 18-len(fractional)), "0")
	if weiString == "" {
		weiString = "0"
	}
	wei, ok := new(big.Int).SetString(weiString, 10)
	if !ok || wei.Sign() <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero")
	}
	return wei, nil
}

func isDecimal(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
