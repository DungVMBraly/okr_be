package adapter

import (
	"github.com/golibs-starter/golib/log"
)

// RunMigrations runs GORM AutoMigrate for all models.
// Extend this function as you add new domain models.
func RunMigrations() error {
	log.Info("[Migration] Placeholder – extend with db.AutoMigrate(...) when models are added")
	return nil
}
