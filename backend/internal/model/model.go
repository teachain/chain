package model

import "time"

// User 后台用户
type User struct {
	ID          uint       `xorm:"pk autoincr" json:"id"`
	Username    string     `xorm:"varchar(64) notnull unique" json:"username"`
	Password    string     `xorm:"varchar(128) notnull" json:"-"`
	LastLoginAt *time.Time `xorm:"datetime" json:"lastLoginAt"` // 最近一次登录时间
	CreatedAt   time.Time  `xorm:"created datetime" json:"createdAt"`
	UpdatedAt   time.Time  `xorm:"updated datetime" json:"updatedAt"`
}

// Wallet 钱包
type Wallet struct {
	ID        uint      `xorm:"pk autoincr" json:"id"`
	UserID    uint      `xorm:"notnull default 0" json:"-"`           // 归属用户 ID（数据按用户隔离）
	Name      string    `xorm:"varchar(128) notnull" json:"name"`     // 钱包名称
	Address   string    `xorm:"varchar(128) notnull" json:"address"`  // 钱包地址
	Keystore  string    `xorm:"text" json:"keystore"`                 // keystore 内容
	CreatedAt time.Time `xorm:"created datetime" json:"createdAt"`
	UpdatedAt time.Time `xorm:"updated datetime" json:"updatedAt"`
}

// Node 链节点
type Node struct {
	ID        uint      `xorm:"pk autoincr" json:"id"`
	UserID    uint      `xorm:"notnull default 0" json:"-"`            // 归属用户 ID（数据按用户隔离）
	ChainID   string    `xorm:"varchar(64) notnull" json:"chainId"`    // 链的标志
	ChainName string    `xorm:"varchar(64) notnull" json:"chainName"`  // 链的名称
	Endpoint  string    `xorm:"varchar(255) notnull" json:"endpoint"`  // 节点地址
	CreatedAt time.Time `xorm:"created datetime" json:"createdAt"`
	UpdatedAt time.Time `xorm:"updated datetime" json:"updatedAt"`
}

// 转账状态
const (
	TransferStatusPending   = "pending"   // 已广播，等待链上确认
	TransferStatusConfirmed = "confirmed" // 上链成功
	TransferStatusFailed    = "failed"    // 上链失败
	TransferStatusManual    = "manual"    // 手动录入（无链上交易）
)

// Transfer 转账记录
type Transfer struct {
	ID             uint       `xorm:"pk autoincr" json:"id"`
	UserID         uint       `xorm:"notnull default 0" json:"-"` // 归属用户 ID（发起人，数据按用户隔离）
	From           string     `xorm:"varchar(128) notnull 'from'" json:"from"`
	To             string     `xorm:"varchar(128) notnull 'to'" json:"to"`
	Value          string     `xorm:"varchar(78) notnull" json:"value"` // wei（大数值用字符串避免精度丢失）
	ChainName      string     `xorm:"varchar(64) notnull" json:"chainName"`
	TxHash         string     `xorm:"varchar(128)" json:"txHash"`        // 链上交易哈希（链上转账才有）
	Status         string     `xorm:"varchar(16)" json:"status"`         // pending/confirmed/failed/manual
	SentAt         *time.Time `xorm:"datetime" json:"sentAt"`            // 发起（广播）时间
	ConfirmedAt    *time.Time `xorm:"datetime" json:"confirmedAt"`       // 上链时间（区块时间戳）
	ConfirmSeconds int64      `xorm:"bigint" json:"confirmSeconds"`      // 确认耗时（秒）
	CreatedAt      time.Time  `xorm:"created datetime" json:"createdAt"`
}

// Receiver 接收者记录
type Receiver struct {
	ID        uint      `xorm:"pk autoincr" json:"id"`
	To        string    `xorm:"varchar(128) notnull 'to'" json:"to"` // 钱包地址
	CreatedAt time.Time `xorm:"created datetime" json:"createdAt"`
}

// HealthResponse is the payload returned by GET /api/health.
type HealthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

// HelloResponse is the payload returned by GET /api/hello.
type HelloResponse struct {
	Message string `json:"message"`
}

// Stats 仪表盘统计
type Stats struct {
	Users     int64 `json:"users"`
	Wallets   int64 `json:"wallets"`
	Nodes     int64 `json:"nodes"`
	Transfers int64 `json:"transfers"`
	Receivers int64 `json:"receivers"`
}

// PageResult 分页结果
type PageResult[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

// UserRequest 创建/更新用户请求；更新时 Password 为空表示不修改密码
type UserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password"`
}

// WalletRequest 创建/更新钱包请求
type WalletRequest struct {
	Name     string `json:"name" binding:"required"`
	Address  string `json:"address" binding:"required"`
	Keystore string `json:"keystore"`
}

// NodeRequest 创建/更新节点请求
type NodeRequest struct {
	ChainID   string `json:"chainId" binding:"required"`
	ChainName string `json:"chainName" binding:"required"`
	Endpoint  string `json:"endpoint" binding:"required"`
}

// TransferRequest 创建转账记录请求
type TransferRequest struct {
	From      string `json:"from" binding:"required"`
	To        string `json:"to" binding:"required"`
	Value     string `json:"value" binding:"required"`
	ChainName string `json:"chainName" binding:"required"`
}

// SendTransferRequest 真实上链转账请求
type SendTransferRequest struct {
	WalletID uint   `json:"walletId" binding:"required"` // 发送者钱包
	NodeID   uint   `json:"nodeId" binding:"required"`   // 链节点（决定链与 RPC endpoint）
	To       string `json:"to" binding:"required"`       // 接收地址
	Value    string `json:"value" binding:"required"`    // 数量（ETH 人类可读单位，如 0.001）
	Password string `json:"password" binding:"required"` // 发送者钱包 keystore 解密密码
}

// GenerateWalletRequest 生成新钱包请求（Ethereum 格式，keystore 用密码加密）
type GenerateWalletRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ImportPrivateKeyRequest 导入私钥钱包请求（私钥用密码加密为 keystore 存储，不落明文）
type ImportPrivateKeyRequest struct {
	Name       string `json:"name" binding:"required"`
	PrivateKey string `json:"privateKey" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

// TxDetail 链上交易详情
type TxDetail struct {
	Hash        string `json:"hash"`
	Status      string `json:"status"` // 成功 / 失败 / 待确认 / 未知
	From        string `json:"from"`
	To          string `json:"to"` // 合约创建交易为空
	Value       string `json:"value"` // ETH
	Nonce       uint64 `json:"nonce"`
	GasPrice    string `json:"gasPrice"` // wei
	GasLimit    uint64 `json:"gasLimit"`
	GasUsed     uint64 `json:"gasUsed"`
	BlockNumber uint64 `json:"blockNumber"` // 0 表示待确认
}

// ReceiverRequest 创建接收者记录请求
type ReceiverRequest struct {
	To string `json:"to" binding:"required"`
}
