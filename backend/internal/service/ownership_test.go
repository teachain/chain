package service

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"

	"chain/backend/internal/config"
	"chain/backend/internal/database"
	"chain/backend/internal/model"
	"chain/backend/internal/repository"

	_ "github.com/go-sql-driver/mysql"
)

// 归属隔离集成测试：依赖本地 MySQL（读取 config.yaml，库名加 _test 后缀）。
// 无法连接时自动跳过，不影响其他单元测试。

var (
	dbReady    bool
	adminUID   uint
	walletSvc  *WalletService
	nodeSvc    *NodeService
	transferSvc *TransferService
	statsSvc   *StatsService
	userRepo   *repository.UserRepository
)

func TestMain(m *testing.M) {
	cfgPath := os.Getenv("TEST_CONFIG")
	if cfgPath == "" {
		cfgPath = "../../config.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Println("skip ownership tests: load config:", err)
		dbReady = false
		os.Exit(m.Run())
	}

	// 建独立的 chain_test 库，每次全新开始，保证测试确定性
	cfg.Database.Name += "_test"
	dsnNoDB := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port)
	raw, err := sql.Open("mysql", dsnNoDB)
	if err == nil {
		defer raw.Close()
		if _, err = raw.Exec("DROP DATABASE IF EXISTS " + cfg.Database.Name); err == nil {
			if _, err = raw.Exec("CREATE DATABASE " + cfg.Database.Name + " CHARACTER SET utf8mb4"); err != nil {
				err = fmt.Errorf("create test db: %w", err)
			}
		} else {
			err = fmt.Errorf("drop test db: %w", err)
		}
	}
	if err != nil {
		fmt.Println("skip ownership tests:", err)
		dbReady = false
		os.Exit(m.Run())
	}

	engine, err := database.New(cfg.Database)
	if err != nil {
		fmt.Println("skip ownership tests: init db:", err)
		dbReady = false
		os.Exit(m.Run())
	}

	repos := repository.NewRepositories(engine)
	walletSvc = NewWalletService(repos.Wallets, repos.Nodes)
	nodeSvc = NewNodeService(repos.Nodes)
	transferSvc = NewTransferService(repos.Transfers, repos.Wallets, repos.Nodes, repos.Receivers)
	statsSvc = NewStatsService(repos)
	userRepo = repos.Users

	admin, err := userRepo.GetByUsername("admin")
	if err != nil {
		fmt.Println("skip ownership tests: find admin:", err)
		dbReady = false
		os.Exit(m.Run())
	}
	adminUID = admin.ID
	dbReady = true
	os.Exit(m.Run())
}

func requireDB(t *testing.T) {
	t.Helper()
	if !dbReady {
		t.Skip("本地 MySQL 不可用，跳过归属隔离集成测试")
	}
}

// newBUser 创建第二个用户（幂等，返回其 ID）。
func newBUser(t *testing.T) uint {
	t.Helper()
	if u, err := userRepo.GetByUsername("userB"); err == nil {
		return u.ID
	}
	u := &model.User{Username: "userB", Password: "x"}
	if err := userRepo.Create(u); err != nil {
		t.Fatalf("create userB: %v", err)
	}
	return u.ID
}

// TestWalletOwnership 钱包按用户隔离：他人记录不可见、不可改、不可删。
func TestWalletOwnership(t *testing.T) {
	requireDB(t)
	uidB := newBUser(t)

	w, err := walletSvc.Create(adminUID, model.WalletRequest{
		Name: "A的钱包", Address: "0x1111111111111111111111111111111111111111", Keystore: "{}",
	})
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}

	// 列表隔离
	_, totalA, err := walletSvc.List(adminUID, repository.PageQuery{})
	if err != nil {
		t.Fatalf("list A: %v", err)
	}
	_, totalB, err := walletSvc.List(uidB, repository.PageQuery{})
	if err != nil {
		t.Fatalf("list B: %v", err)
	}
	if totalA != 3 || totalB != 0 { // seed 自带 2 个 demo 钱包已划给 admin + 本测试 1 个
		t.Fatalf("list totals: A=%d (want 3), B=%d (want 0)", totalA, totalB)
	}

	// 单条操作隔离：他人记录按不存在处理
	if _, err := walletSvc.Get(uidB, w.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Get by foreign user: err = %v, want ErrNotFound", err)
	}
	if _, err := walletSvc.Update(uidB, w.ID, model.WalletRequest{Name: "hack"}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Update by foreign user: err = %v, want ErrNotFound", err)
	}
	if err := walletSvc.Delete(uidB, w.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Delete by foreign user: err = %v, want ErrNotFound", err)
	}
	// 本人可正常操作
	if _, err := walletSvc.Get(adminUID, w.ID); err != nil {
		t.Fatalf("Get by owner: %v", err)
	}
}

// TestImportPrivateKeyDupScoped 重复地址校验按用户隔离：不同用户可导入同一地址。
func TestImportPrivateKeyDupScoped(t *testing.T) {
	requireDB(t)
	uidB := newBUser(t)
	req := model.ImportPrivateKeyRequest{
		Name: "同一地址",
		// hardhat account #1 测试私钥（公开测试数据）
		PrivateKey: "59c6995e998f97a5a003497f210877b2b3fdc7c3e4b1a4a2e8d1b6e0f9e4a1b2",
		Password:   "test-password-123",
	}
	if _, err := walletSvc.ImportPrivateKey(adminUID, req); err != nil {
		t.Fatalf("A import: %v", err)
	}
	if _, err := walletSvc.ImportPrivateKey(uidB, req); err != nil {
		t.Fatalf("B import same address: %v (不同用户应可导入同一地址)", err)
	}
	if _, err := walletSvc.ImportPrivateKey(adminUID, req); err == nil {
		t.Fatal("A import again: want duplicate rejection")
	}
}

// TestNodeOwnership 节点按用户隔离。
func TestNodeOwnership(t *testing.T) {
	requireDB(t)
	uidB := newBUser(t)

	n, err := nodeSvc.Create(adminUID, model.NodeRequest{
		ChainID: "1", ChainName: "A的链", Endpoint: "https://example.invalid",
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}

	_, totalB, err := nodeSvc.List(uidB, repository.PageQuery{})
	if err != nil {
		t.Fatalf("list B: %v", err)
	}
	if totalB != 0 { // seed 的 2 个 demo 节点已划给 admin
		t.Fatalf("list B total = %d, want 0", totalB)
	}
	if _, err := nodeSvc.Get(uidB, n.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Get by foreign user: err = %v, want ErrNotFound", err)
	}
	if _, err := nodeSvc.Update(uidB, n.ID, model.NodeRequest{ChainID: "9", ChainName: "x", Endpoint: "y"}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Update by foreign user: err = %v, want ErrNotFound", err)
	}
	if err := nodeSvc.Delete(uidB, n.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Delete by foreign user: err = %v, want ErrNotFound", err)
	}
}

// TestTransferOwnership 转账必须用自己的钱包和节点；转账记录按用户隔离。
func TestTransferOwnership(t *testing.T) {
	requireDB(t)
	uidB := newBUser(t)

	nodeA, err := nodeSvc.Create(adminUID, model.NodeRequest{
		ChainID: "1", ChainName: "A链", Endpoint: "https://example.invalid",
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	walletA, err := walletSvc.Create(adminUID, model.WalletRequest{
		Name: "A转账钱包", Address: "0x2222222222222222222222222222222222222222", Keystore: "{}",
	})
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}

	// B 用 A 的钱包发起转账：必须在访问链上前拒绝（按不存在处理）
	_, err = transferSvc.Send(uidB, model.SendTransferRequest{
		WalletID: walletA.ID, NodeID: nodeA.ID,
		To: "0x3333333333333333333333333333333333333333", Value: "0.001", Password: "x",
	})
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("Send with foreign wallet: err = %v, want ErrNotFound (且不得触达链上)", err)
	}

	// 手动录入的转账记录归属创建人
	tr, err := transferSvc.Create(adminUID, model.TransferRequest{
		From: "0x2222222222222222222222222222222222222222",
		To:   "0x3333333333333333333333333333333333333333",
		Value: "1", ChainName: "A链",
	})
	if err != nil {
		t.Fatalf("create transfer: %v", err)
	}
	_, totalB, err := transferSvc.List(uidB, repository.PageQuery{})
	if err != nil {
		t.Fatalf("list B: %v", err)
	}
	if totalB != 0 { // seed 的 demo 转账已划给 admin
		t.Fatalf("list B total = %d, want 0", totalB)
	}
	_, totalA, err := transferSvc.List(adminUID, repository.PageQuery{})
	if err != nil {
		t.Fatalf("list A: %v", err)
	}
	if totalA != 3 { // seed 2 条 + 本条
		t.Fatalf("list A total = %d, want 3", totalA)
	}
	_ = tr
}

// TestStatsOwnership 统计按用户隔离：只统计自己的钱包/节点/转账（用增量断言，避免依赖执行顺序）。
func TestStatsOwnership(t *testing.T) {
	requireDB(t)
	uidB := newBUser(t)

	s0, err := statsSvc.Count(uidB)
	if err != nil {
		t.Fatalf("stats B before: %v", err)
	}
	if _, err := nodeSvc.Create(uidB, model.NodeRequest{ChainID: "1", ChainName: "B统计链", Endpoint: "https://example.invalid"}); err != nil {
		t.Fatalf("create node B: %v", err)
	}
	if _, err := walletSvc.Create(uidB, model.WalletRequest{Name: "B统计钱包", Address: "0x4444444444444444444444444444444444444444", Keystore: "{}"}); err != nil {
		t.Fatalf("create wallet B: %v", err)
	}
	if _, err := transferSvc.Create(uidB, model.TransferRequest{From: "0x4444444444444444444444444444444444444444", To: "0x3333333333333333333333333333333333333333", Value: "1", ChainName: "B统计链"}); err != nil {
		t.Fatalf("create transfer B: %v", err)
	}
	s1, err := statsSvc.Count(uidB)
	if err != nil {
		t.Fatalf("stats B after: %v", err)
	}
	if s1.Wallets-s0.Wallets != 1 || s1.Nodes-s0.Nodes != 1 || s1.Transfers-s0.Transfers != 1 {
		t.Fatalf("stats delta = wallets %+d, nodes %+d, transfers %+d, want +1 each",
			s1.Wallets-s0.Wallets, s1.Nodes-s0.Nodes, s1.Transfers-s0.Transfers)
	}

	// A 的统计不受 B 新增数据影响
	sA0, err := statsSvc.Count(adminUID)
	if err != nil {
		t.Fatalf("stats A: %v", err)
	}
	if sA0.Wallets <= s1.Wallets && sA0.Nodes <= s1.Nodes {
		t.Fatalf("stats A = %+v, should exceed B = %+v (seed 数据划给 admin)", sA0, s1)
	}
}
