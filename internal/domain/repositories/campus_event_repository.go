package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
)

type CampusEventRepository interface {
	Create(ctx context.Context, event *entities.CampusEvent) error
	ListAll(ctx context.Context) ([]entities.CampusEvent, error)
}
