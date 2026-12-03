package service

import "chain/backend/internal/repository"

// Services aggregates all business services.
type Services struct {
	Health    *HealthService
	Hello     *HelloService
	Auth      *AuthService
	Stats     *StatsService
	Users     *UserService
	Wallets   *WalletService
	Nodes     *NodeService
	Transfers *TransferService
	Receivers *ReceiverService
}

// NewServices wires all services on top of the repositories.
func NewServices(repos *repository.Repositories, authSecret string) *Services {
	users := NewUserService(repos.Users)
	return &Services{
		Health:    NewHealthService(),
		Hello:     NewHelloService(),
		Auth:      NewAuthService(users, authSecret),
		Stats:     NewStatsService(repos),
		Users:     users,
		Wallets:   NewWalletService(repos.Wallets, repos.Nodes),
		Nodes:     NewNodeService(repos.Nodes),
		Transfers: NewTransferService(repos.Transfers, repos.Wallets, repos.Nodes, repos.Receivers),
		Receivers: NewReceiverService(repos.Receivers),
	}
}
