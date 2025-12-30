package main

import (
	"context"
	"crypto/ecdsa"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// 命令行参数
	rpc := flag.String("rpc", "", "RPC URL")
	privateKeyHex := flag.String("prk", "", "私钥")
	to := flag.String("to", "", "收款地址")
	amount := flag.String("amount", "", "转账金额（ETH）")
	flag.Parse()

	if *rpc == "" || *to == "" || *amount == "" {
		log.Fatal("缺少参数：请提供 --rpc --password --to --amount")
	}

	// 加载私钥
	privateKey, err := crypto.HexToECDSA(*privateKeyHex)
	if err != nil {
		log.Fatalf("解析私钥失败: %v", err)
	}

	client, err := ethclient.Dial(*rpc)
	if err != nil {
		log.Fatalf("RPC 连接失败: %v", err)
	}

	// chainID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatalf("获取 chainID 失败: %v", err)
	}

	// nonce
	nonce, err := client.PendingNonceAt(context.Background(), common.HexToAddress("0xfbfF2FdC957a1bb762c8FC7B81C04D73C4F81007"))
	if err != nil {
		log.Fatalf("获取 nonce 失败: %v", err)
	}

	// ETH → wei
	wei := new(big.Float)
	ethVal, ok := new(big.Float).SetString(*amount)
	if !ok {
		log.Fatalf("金额格式错误: %s", *amount)
	}
	wei.Mul(ethVal, big.NewFloat(1e18))

	amountWei := new(big.Int)
	wei.Int(amountWei)

	// gas price
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatalf("获取 gasPrice 失败: %v", err)
	}

	toAddr := common.HexToAddress(*to)

	// 构造交易
	tx := types.NewTransaction(
		nonce,
		toAddr,
		amountWei,
		21000,
		gasPrice,
		nil,
	)

	// 签名
	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), privateKey)
	if err != nil {
		log.Fatalf("签名失败: %v", err)
	}

	// 广播
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatalf("广播交易失败: %v", err)
	}

	fmt.Printf("转账成功！\nTx Hash: %s\n", signedTx.Hash().Hex())
}

// 加载 keystore 私钥
func loadPrivateKey(keystoreDir, password string) (*ecdsa.PrivateKey, common.Address, error) {
	files, err := os.ReadDir(keystoreDir)
	if err != nil || len(files) == 0 {
		return nil, common.Address{}, fmt.Errorf("keystore 目录为空")
	}

	keyPath := filepath.Join(keystoreDir, files[0].Name())
	keyJSON, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, common.Address{}, err
	}

	key, err := keystore.DecryptKey(keyJSON, password)
	if err != nil {
		return nil, common.Address{}, err
	}

	return key.PrivateKey, key.Address, nil
}
