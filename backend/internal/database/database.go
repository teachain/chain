// Package database sets up the XORM engine, schema sync and seed data.
package database

import (
	"fmt"
	"log"

	"chain/backend/internal/config"
	"chain/backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"xorm.io/xorm"
	"xorm.io/xorm/names"

	_ "github.com/go-sql-driver/mysql"
)

// New creates a XORM engine, syncs the schema and seeds initial data.
func New(cfg config.DatabaseConfig) (*xorm.Engine, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)

	engine, err := xorm.NewEngine("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("create engine: %w", err)
	}
	// GonicMapper keeps column names stable: ID -> id, ChainID -> chain_id,
	// LastLoginAt -> last_login_at.
	engine.SetMapper(names.GonicMapper{})

	if err := engine.Sync2(
		new(model.User),
		new(model.Wallet),
		new(model.Node),
		new(model.Transfer),
		new(model.Receiver),
	); err != nil {
		return nil, fmt.Errorf("sync schema: %w", err)
	}

	if err := seed(engine); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}

	if err := migrateOwnership(engine); err != nil {
		return nil, fmt.Errorf("migrate ownership: %w", err)
	}
	return engine, nil
}

// migrateOwnership 数据隔离升级：把无归属（user_id=0）的存量钱包/节点/转账
// 全部划给最早的账户（首个引入数据隔离前的数据视为 admin 所有）。
func migrateOwnership(engine *xorm.Engine) error {
	first := new(model.User)
	has, err := engine.Asc("id").Get(first)
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	for _, table := range []string{"wallet", "node", "transfer"} {
		if _, err := engine.Exec(
			fmt.Sprintf("UPDATE `%s` SET user_id = ? WHERE user_id = 0", table), first.ID,
		); err != nil {
			return fmt.Errorf("backfill %s: %w", table, err)
		}
	}
	return nil
}

// seed inserts the initial admin account and demo rows on first run.
func seed(engine *xorm.Engine) error {
	if count, err := engine.Count(new(model.User)); err != nil {
		return err
	} else if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if _, err := engine.Insert(&model.User{Username: "admin", Password: string(hash)}); err != nil {
			return err
		}
		log.Println("seeded admin user: admin / admin123")
	}

	if count, err := engine.Count(new(model.Node)); err != nil {
		return err
	} else if count == 0 {
		nodes := []*model.Node{
			{ChainID: "1", ChainName: "Ethereum", Endpoint: "https://mainnet.infura.io/v3/demo"},
			{ChainID: "56", ChainName: "BNB Chain", Endpoint: "https://bsc-dataseed.binance.org"},
		}
		if _, err := engine.Insert(nodes); err != nil {
			return err
		}
		log.Println("seeded demo nodes")
	}

	if count, err := engine.Count(new(model.Wallet)); err != nil {
		return err
	} else if count == 0 {
		wallets := []*model.Wallet{
			{Name: "运营钱包", Address: "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", Keystore: `{"version":3,"id":"demo"}`},
			{Name: "冷钱包", Address: "0xab5801a7d398eb1f96a45c73d38fc34f1d9c1f60", Keystore: `{"version":3,"id":"demo"}`},
		}
		if _, err := engine.Insert(wallets); err != nil {
			return err
		}
		log.Println("seeded demo wallets")
	}

	if count, err := engine.Count(new(model.Transfer)); err != nil {
		return err
	} else if count == 0 {
		transfers := []*model.Transfer{
			{From: "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", To: "0xab5801a7d398eb1f96a45c73d38fc34f1d9c1f60", Value: "1000000000000000000", ChainName: "Ethereum", Status: model.TransferStatusManual},
			{From: "0xab5801a7d398eb1f96a45c73d38fc34f1d9c1f60", To: "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", Value: "500000000000000000", ChainName: "BNB Chain", Status: model.TransferStatusManual},
		}
		if _, err := engine.Insert(transfers); err != nil {
			return err
		}
		log.Println("seeded demo transfers")
	}

	if count, err := engine.Count(new(model.Receiver)); err != nil {
		return err
	} else if count == 0 {
		receivers := []*model.Receiver{
			{To: "0xab5801a7d398eb1f96a45c73d38fc34f1d9c1f60"},
			{To: "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045"},
		}
		if _, err := engine.Insert(receivers); err != nil {
			return err
		}
		log.Println("seeded demo receivers")
	}
	return nil
}
