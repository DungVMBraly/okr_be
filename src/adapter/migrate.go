package adapter

import (
	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"gorm.io/gorm"
)

// Migrate runs GORM AutoMigrate for all registered models.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.Team{},
		&models.TeamMember{},
		&models.OKRCycle{},
		&models.AuditLog{},
		&models.FinalSnapshot{},
		&models.SnapshotObjective{},
		&models.SnapshotKeyResult{},
		&models.SnapshotWeeklyProgress{},
		&models.Objective{},
		&models.ObjectiveCascadeLink{},
		&models.KeyResult{},
		&models.KRAssignee{},
		&models.Checkin{},
		&models.FinalNote{},
	); err != nil {
		return err
	}

	db.Exec(`
CREATE OR REPLACE FUNCTION check_checkin_cycle_consistency()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM key_results kr
        JOIN objectives obj ON kr.objective_id = obj.id
        WHERE kr.id = NEW.kr_id AND obj.cycle_id = NEW.cycle_id
    ) THEN
        RAISE EXCEPTION 'checkin cycle_id does not match kr/objective chain';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
`)

	db.Exec(`
DROP TRIGGER IF EXISTS trg_checkin_cycle_consistency ON checkins;
CREATE TRIGGER trg_checkin_cycle_consistency
    BEFORE INSERT ON checkins
    FOR EACH ROW EXECUTE FUNCTION check_checkin_cycle_consistency();
`)

	return nil
}
