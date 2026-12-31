package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ListWallets handles GET /api/wallets.
func (h *Handler) ListWallets(c *gin.Context) {
	var q repository.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	items, total, err := h.svc.Wallets.List(userID(c), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, pageResult(q, items, total))
}

// CreateWallet handles POST /api/wallets.
func (h *Handler) CreateWallet(c *gin.Context) {
	var req model.WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	w, err := h.svc.Wallets.Create(userID(c), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// GenerateWallet handles POST /api/wallets/generate（生成新 Ethereum 钱包）.
func (h *Handler) GenerateWallet(c *gin.Context) {
	var req model.GenerateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请输入钱包名称和密码")
		return
	}
	w, err := h.svc.Wallets.Generate(userID(c), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// ImportPrivateKey handles POST /api/wallets/import-private-key（导入私钥钱包）.
func (h *Handler) ImportPrivateKey(c *gin.Context) {
	var req model.ImportPrivateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请输入钱包名称、私钥和密码")
		return
	}
	w, err := h.svc.Wallets.ImportPrivateKey(userID(c), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// UpdateWallet handles PUT /api/wallets/:id.
func (h *Handler) UpdateWallet(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var req model.WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	w, err := h.svc.Wallets.Update(userID(c), id, req)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "记录不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// DeleteWallet handles DELETE /api/wallets/:id.
func (h *Handler) DeleteWallet(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.Wallets.Delete(userID(c), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "记录不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// WalletBalance handles GET /api/wallets/:id/balance?nodeId=1.
func (h *Handler) WalletBalance(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	nodeID, err := strconv.ParseUint(c.Query("nodeId"), 10, 64)
	if err != nil || nodeID == 0 {
		response.Error(c, http.StatusBadRequest, "无效的节点 ID")
		return
	}
	balance, err := h.svc.Wallets.Balance(userID(c), id, uint(nodeID))
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "钱包或节点不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"balance": balance})
}

// AddressBalance handles GET /api/balance?address=0x..&nodeId=1（任意地址余额查询）.
func (h *Handler) AddressBalance(c *gin.Context) {
	address := strings.TrimSpace(c.Query("address"))
	nodeID, err := strconv.ParseUint(c.Query("nodeId"), 10, 64)
	if address == "" || err != nil || nodeID == 0 {
		response.Error(c, http.StatusBadRequest, "请提供钱包地址和节点")
		return
	}
	balance, err := h.svc.Wallets.BalanceByAddress(userID(c), address, uint(nodeID))
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "节点不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"address": address, "balance": balance})
}

// TxDetail handles GET /api/tx?hash=0x..&nodeId=1（链上交易详情查询）.
func (h *Handler) TxDetail(c *gin.Context) {
	hash := strings.TrimSpace(c.Query("hash"))
	nodeID, err := strconv.ParseUint(c.Query("nodeId"), 10, 64)
	if hash == "" || err != nil || nodeID == 0 {
		response.Error(c, http.StatusBadRequest, "请提供交易哈希和节点")
		return
	}
	detail, err := h.svc.Nodes.TxDetail(userID(c), hash, uint(nodeID))
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "节点不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, detail)
}
