package controllers

import (
	"errors"

	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SnapshotController struct {
	repo port.IFinalSnapshotRepository
}

func NewSnapshotController(repo port.IFinalSnapshotRepository) *SnapshotController {
	return &SnapshotController{repo: repo}
}

// GetSnapshot GET /api/v1/final-snapshots/:id
func (ctrl *SnapshotController) GetSnapshot(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid snapshot id")
	}
	snapshot, err := ctrl.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "snapshot not found")
		}
		return Error(c, 500, "failed to fetch snapshot")
	}
	return Success(c, snapshot)
}
