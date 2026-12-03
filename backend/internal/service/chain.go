package service

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// weiPerEther = 10^18
const weiPerEther int64 = 1_000_000_000_000_000_000

// etherToWei 解析人类可读的 ETH 数量为 wei。
// 纯字符串运算，无浮点精度损失。
func etherToWei(s string) (*big.Int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("数量不能为空")
	}
	if strings.HasPrefix(s, "-") {
		return nil, errors.New("数量必须大于 0")
	}
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	if intPart == "" {
		intPart = "0"
	}
	if len(fracPart) > 18 {
		return nil, errors.New("小数位最多 18 位")
	}
	for len(fracPart) < 18 {
		fracPart += "0"
	}
	digits := intPart + fracPart
	for _, c := range digits {
		if c < '0' || c > '9' {
			return nil, errors.New("无效的数量")
		}
	}
	wei, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return nil, errors.New("无效的数量")
	}
	if wei.Sign() <= 0 {
		return nil, errors.New("数量必须大于 0")
	}
	return wei, nil
}

// weiToEther 将 wei 转为 ETH 数量字符串（最多 18 位小数，去掉多余的 0）。
func weiToEther(wei *big.Int) string {
	s := wei.String()
	for len(s) < 19 { // 整数部分至少 1 位 + 18 位小数
		s = "0" + s
	}
	intPart := s[:len(s)-18]
	frac := strings.TrimRight(s[len(s)-18:], "0")
	if frac == "" {
		return intPart
	}
	return intPart + "." + frac
}

// sendOnChain 解密 keystore 并通过节点广播一笔普通 ETH 转账，返回交易哈希与 wei 数量。
func sendOnChain(keystoreJSON, password, toAddr, valueEth, endpoint string) (string, *big.Int, error) {
	if !common.IsHexAddress(toAddr) {
		return "", nil, errors.New("接收地址不是有效的十六进制地址")
	}
	to := common.HexToAddress(toAddr)

	// 解密 keystore，密码错误在此报错
	key, err := keystore.DecryptKey([]byte(keystoreJSON), password)
	if err != nil {
		return "", nil, errors.New("密码错误或 keystore 文件无效")
	}
	from := crypto.PubkeyToAddress(key.PrivateKey.PublicKey)

	value, err := etherToWei(valueEth)
	if err != nil {
		return "", nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	client, err := ethclient.DialContext(ctx, endpoint)
	if err != nil {
		return "", nil, errors.New("连接节点失败：" + err.Error())
	}

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return "", nil, errors.New("获取链 ID 失败：" + err.Error())
	}
	nonce, err := client.PendingNonceAt(ctx, from)
	if err != nil {
		return "", nil, errors.New("获取 nonce 失败：" + err.Error())
	}
	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		return "", nil, errors.New("获取 gas 价格失败：" + err.Error())
	}

	// 普通 ETH 转账固定消耗 21000 gas
	signed, err := types.SignTx(
		types.NewTx(&types.LegacyTx{
			Nonce:    nonce,
			To:       &to,
			Value:    value,
			Gas:      21000,
			GasPrice: gasPrice,
		}),
		types.LatestSignerForChainID(chainID),
		key.PrivateKey,
	)
	if err != nil {
		return "", nil, errors.New("交易签名失败：" + err.Error())
	}
	if err := client.SendTransaction(ctx, signed); err != nil {
		return "", nil, errors.New("广播交易失败：" + err.Error())
	}
	return signed.Hash().Hex(), value, nil
}

// chainBalance 查询地址在指定节点上的原生币余额，返回 ETH 数量字符串。
func chainBalance(address, endpoint string) (string, error) {
	if !common.IsHexAddress(address) {
		return "", errors.New("钱包地址不是有效的十六进制地址")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := ethclient.DialContext(ctx, endpoint)
	if err != nil {
		return "", errors.New("连接节点失败：" + err.Error())
	}
	balance, err := client.BalanceAt(ctx, common.HexToAddress(address), nil)
	if err != nil {
		return "", errors.New("查询余额失败：" + err.Error())
	}
	return weiToEther(balance), nil
}
