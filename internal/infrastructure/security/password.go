package security

import (
	"sync"

	"github.com/HabibElias/attendergolang/internal/config"
	"golang.org/x/crypto/bcrypt"
)

type BcryptHasher struct {
	complexity int
}

var (
	PWD     *BcryptHasher
	pwdOnce sync.Once
)

func NewBcryptHasher(complexity int) *BcryptHasher {
	if complexity < bcrypt.MinCost || complexity > bcrypt.MaxCost {
		complexity = bcrypt.DefaultCost
	}
	return &BcryptHasher{complexity: complexity}
}

func InitPasswordUtils(cfg *config.Config) {
	pwdOnce.Do(func() {
		PWD = NewBcryptHasher(cfg.Security.Complexity)
	})
}

func (b *BcryptHasher) HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), b.complexity)
	return string(hashed), err
}

func (b *BcryptHasher) CheckPasswordHash(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
