package service

import (
	"github.com/zergolf1994/go-platform/internal/config"
)

// Services holds all service instances
type Services struct {
	Auth      *AuthService
	User      *UserService
	Workspace *WorkspaceService
	File      *FileService
	Domain    *DomainService
	Admin     *AdminService
}

// NewServices creates all services
func NewServices(cfg *config.Config) *Services {
	return &Services{
		Auth:      NewAuthService(cfg),
		User:      &UserService{},
		Workspace: &WorkspaceService{},
		File:      &FileService{},
		Domain:    &DomainService{},
		Admin:     &AdminService{},
	}
}

// ─── Auth Service ────────────────────────────────────────────────────

type AuthService struct {
	cfg *config.Config
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{cfg: cfg}
}

// ─── Stub Services ───────────────────────────────────────────────────

type UserService struct{}
type WorkspaceService struct{}
type FileService struct{}
type DomainService struct{}
type AdminService struct{}
