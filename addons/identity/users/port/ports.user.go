package port

import (
	"context"
	"io"
	"time"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
)

type UserRepo interface {
	List(ctx context.Context, filter UserFilter) ([]*domain.User, int, error)
	Find(ctx context.Context, id string) (*domain.User, error)
	Insert(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Exists(ctx context.Context, id string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	UpdateAvatarPath(ctx context.Context, userID string, imgPath string, updatedAt time.Time) error
	UpdateActive(ctx context.Context, userID string, active bool, updatedAt time.Time) error
	UpdateRoles(ctx context.Context, userID string, roleIDs []string, updatedAt time.Time) error
	ConfirmEmail(ctx context.Context, userID string) error

	// Admin
	ExistsAdmin(ctx context.Context) (bool, error)

	CreateIndexes() error
}

type UserFilter struct {
	Query  string
	RoleID string
	Active *bool
	Limit  int
	Offset int
}

type UserSrv interface {
	List(ctx context.Context, filter UserFilter) ([]*domain.User, int, error)
	Get(ctx context.Context, userID string) (*domain.User, error)
	GetAvatarURL(ctx context.Context, userID string) (string, error)
	SetActive(ctx context.Context, actorID, userID string, active bool) error
	SetRoles(ctx context.Context, actorID, userID string, roleIDs []string) ([]string, error)
	ListUsers(ctx context.Context, query identityCore.UsersQuery) (*identityCore.UsersPage, error)
	UploadAvatar(ctx context.Context, path string, file io.Reader, userID string, contentType string) error
}

type UserFileStg interface {
	GetImage(ctx context.Context, imgPath string) (string, error)
	UploadImage(ctx context.Context, imgPath string, file io.Reader, contentType string) error
}
