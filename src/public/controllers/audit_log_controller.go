package controllers

import (
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuditLogController struct {
	repo port.IAuditLogRepository
}

func NewAuditLogController(repo port.IAuditLogRepository) *AuditLogController {
	return &AuditLogController{repo: repo}
}

// List handles GET /api/v1/audit-logs
// If entity_type + entity_id provided → FindByEntity
// Else if cycle_id provided → FindByCycleID
// Else 400
func (ctrl *AuditLogController) List(c *fiber.Ctx) error {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")
	cycleIDStr := c.Query("cycle_id")

	if entityType != "" && entityIDStr != "" {
		entityID, err := uuid.Parse(entityIDStr)
		if err != nil {
			return Error(c, 400, "invalid entity_id")
		}
		logs, err := ctrl.repo.FindByEntity(c.Context(), entityType, entityID)
		if err != nil {
			return Error(c, 500, "failed to fetch audit logs")
		}
		if logs == nil {
			logs = []*entities.AuditLog{}
		}
		return Success(c, logs)
	}
	if cycleIDStr != "" {
		cycleID, err := uuid.Parse(cycleIDStr)
		if err != nil {
			return Error(c, 400, "invalid cycle_id")
		}
		logs, err := ctrl.repo.FindByCycleID(c.Context(), cycleID)
		if err != nil {
			return Error(c, 500, "failed to fetch audit logs")
		}
		if logs == nil {
			logs = []*entities.AuditLog{}
		}
		return Success(c, logs)
	}
	return Error(c, 400, "cycle_id or (entity_type and entity_id) required")
}
