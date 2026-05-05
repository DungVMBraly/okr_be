package adapter

import (
	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"gorm.io/gorm"
)

// Migrate runs GORM AutoMigrate for all registered models.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Team{},
		&models.TeamMember{},
	)
}
