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
		&models.KeyResult{},           // must come before ObjectiveCascadeLink (FK → key_results)
		&models.ObjectiveCascadeLink{}, // cascade links team_obj → company_kr
		&models.KRAssignee{},
		&models.ObjectiveAssignee{},
		&models.Checkin{},
		&models.FinalNote{},
	); err != nil {
		return err
	}

	// Migrate objective_cascade_links: replace company_objective_id → company_kr_id.
	// Uses IF EXISTS guards so it is idempotent on repeated startups.
	db.Exec(`
		DO $$
		BEGIN
			-- Drop old FK and column if still present from previous schema
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'objective_cascade_links'
				  AND column_name = 'company_objective_id'
			) THEN
				ALTER TABLE objective_cascade_links
					DROP CONSTRAINT IF EXISTS objective_cascade_links_company_objective_id_fkey,
					DROP COLUMN company_objective_id;
			END IF;

			-- Recreate unique constraint on new pair
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = 'uq_cascade_link_kr'
			) THEN
				ALTER TABLE objective_cascade_links
					ADD CONSTRAINT uq_cascade_link_kr UNIQUE (team_objective_id, company_kr_id);
			END IF;
		END$$;
	`)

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

	// team_members.user_id was removed from the GORM model but the column still
	// exists on the remote DB with a NOT NULL constraint, blocking every INSERT.
	// Drop the constraint so the column accepts NULL while legacy rows are unaffected.
	// Idempotent: no-op if column doesn't exist or is already nullable.
	db.Exec(`ALTER TABLE team_members ALTER COLUMN user_id DROP NOT NULL`)

	// Ensure the partial unique index exists with the correct WHERE clause.
	// GORM AutoMigrate does not reliably create partial indices on PostgreSQL,
	// so we manage it manually. We drop and recreate to guarantee the WHERE
	// clause is present — idempotent because deleted rows allow re-adds.
	db.Exec(`DROP INDEX IF EXISTS uq_team_member`)
	db.Exec(`
CREATE UNIQUE INDEX uq_team_member
ON team_members (team_id, username)
WHERE deleted_at IS NULL
`)

	return nil
}
