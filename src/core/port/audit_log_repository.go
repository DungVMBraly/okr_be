package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IAuditLogRepository interface {
	Create(ctx context.Context, log *entities.AuditLog) error
	FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.AuditLog, error)
	FindByCycleID(ctx context.Context, cycleID uuid.UUID) ([]*entities.AuditLog, error)
}
