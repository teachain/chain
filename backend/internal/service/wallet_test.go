package service

import (
	"strings"
	"testing"

	"chain/backend/internal/model"

	"github.com/ethereum/go-ethereum/crypto"
)

// TestImportPrivateKeyValidation 验证导入私钥的入库前校验：
// 密码长度、私钥格式不合法时必须报错，且不触达数据库（repo 为 nil 不应 panic）。
func TestImportPrivateKeyValidation(t *testing.T) {
	s := &WalletService{} // repo 为 nil：校验应在访问数据库之前完成
	const validKey = "11ee3c6eea7b9cb57a8e08b58e58e13cba8423257d1a497b8badd80f1f7ff8c6"

	if _, err := s.ImportPrivateKey(1, model.ImportPrivateKeyRequest{
		Name: "测试钱包", PrivateKey: validKey, Password: "1234567",
	}); err == nil || !strings.Contains(err.Error(), "密码长度至少 8 位") {
		t.Fatalf("short password: err = %v, want 密码长度至少 8 位", err)
	}

	if _, err := s.ImportPrivateKey(1, model.ImportPrivateKeyRequest{
		Name: "测试钱包", PrivateKey: "not-a-hex-key", Password: "12345678",
	}); err == nil || !strings.Contains(err.Error(), "私钥格式不正确") {
		t.Fatalf("bad key: err = %v, want 私钥格式不正确", err)
	}
}

// TestParsePrivateKey 验证私钥解析：兼容 0x 前缀与首尾空白，拒绝非法输入。
func TestParsePrivateKey(t *testing.T) {
	const raw = "11ee3c6eea7b9cb57a8e08b58e58e13cba8423257d1a497b8badd80f1f7ff8c6"
	wantKey, _ := crypto.HexToECDSA(raw)
	wantAddr := crypto.PubkeyToAddress(wantKey.PublicKey).Hex()

	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "不带前缀", input: raw},
		{name: "带0x前缀", input: "0x" + raw},
		{name: "带0X前缀", input: "0X" + raw},
		{name: "含首尾空白", input: "  " + raw + "\n"},
		{name: "空输入", input: "   ", wantErr: true},
		{name: "含非法字符", input: "zz" + raw[2:], wantErr: true},
		{name: "长度不足", input: raw[:63], wantErr: true},
		{name: "全零私钥", input: "0000000000000000000000000000000000000000000000000000000000000000", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pk, err := parsePrivateKey(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("input %q: expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: unexpected error: %v", tc.input, err)
			}
			if got := crypto.PubkeyToAddress(pk.PublicKey).Hex(); got != wantAddr {
				t.Fatalf("address = %s, want %s", got, wantAddr)
			}
		})
	}
}
