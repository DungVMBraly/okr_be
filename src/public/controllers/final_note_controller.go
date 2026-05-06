package controllers

import (
	"errors"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FinalNoteController struct {
	noteRepo      port.IFinalNoteRepository
	objectiveRepo port.IObjectiveRepository
	krRepo        port.IKeyResultRepository
	cycleRepo     port.IOKRCycleRepository
}

func NewFinalNoteController(
	noteRepo port.IFinalNoteRepository,
	objectiveRepo port.IObjectiveRepository,
	krRepo port.IKeyResultRepository,
	cycleRepo port.IOKRCycleRepository,
) *FinalNoteController {
	return &FinalNoteController{
		noteRepo:      noteRepo,
		objectiveRepo: objectiveRepo,
		krRepo:        krRepo,
		cycleRepo:     cycleRepo,
	}
}

type createNoteRequest struct {
	Content string `json:"content"`
}

// CreateObjectiveNote POST /api/v1/objectives/:id/final-notes
func (ctrl *FinalNoteController) CreateObjectiveNote(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		username, _ = claims["preferred_username"].(string)
	}

	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	var req createNoteRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Content == "" {
		return Error(c, 400, "content is required")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), objectiveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to fetch objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if cycle.Status != entities.CycleStatusReviewing {
		return Error(c, 409, "final notes only allowed during cycle review")
	}

	note := &entities.FinalNote{
		EntityType: entities.FinalNoteEntityObjective,
		EntityID:   objectiveID,
		Content:    req.Content,
		Author:     username,
	}
	if err := ctrl.noteRepo.Create(c.Context(), note); err != nil {
		return Error(c, 500, "failed to create note")
	}
	return Success201(c, note)
}

// CreateKRNote POST /api/v1/key-results/:id/final-notes
func (ctrl *FinalNoteController) CreateKRNote(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		username, _ = claims["preferred_username"].(string)
	}

	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	var req createNoteRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Content == "" {
		return Error(c, 400, "content is required")
	}

	kr, err := ctrl.krRepo.FindByID(c.Context(), krID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "key result not found")
		}
		return Error(c, 500, "failed to fetch key result")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		return Error(c, 500, "failed to load objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if cycle.Status != entities.CycleStatusReviewing {
		return Error(c, 409, "final notes only allowed during cycle review")
	}

	note := &entities.FinalNote{
		EntityType: entities.FinalNoteEntityKeyResult,
		EntityID:   krID,
		Content:    req.Content,
		Author:     username,
	}
	if err := ctrl.noteRepo.Create(c.Context(), note); err != nil {
		return Error(c, 500, "failed to create note")
	}
	return Success201(c, note)
}

// CreateReply POST /api/v1/final-notes/:id/replies
func (ctrl *FinalNoteController) CreateReply(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		username, _ = claims["preferred_username"].(string)
	}

	parentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid note id")
	}

	var req createNoteRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Content == "" {
		return Error(c, 400, "content is required")
	}

	parent, err := ctrl.noteRepo.FindByID(c.Context(), parentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "parent note not found")
		}
		return Error(c, 500, "failed to fetch parent note")
	}

	// Load cycle via entity
	var cycleID uuid.UUID
	if parent.EntityType == entities.FinalNoteEntityObjective {
		obj, err := ctrl.objectiveRepo.FindByID(c.Context(), parent.EntityID)
		if err != nil {
			return Error(c, 500, "failed to load objective")
		}
		cycleID = obj.CycleID
	} else {
		kr, err := ctrl.krRepo.FindByID(c.Context(), parent.EntityID)
		if err != nil {
			return Error(c, 500, "failed to load key result")
		}
		obj, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
		if err != nil {
			return Error(c, 500, "failed to load objective")
		}
		cycleID = obj.CycleID
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), cycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if cycle.Status != entities.CycleStatusReviewing {
		return Error(c, 409, "final notes only allowed during cycle review")
	}

	note := &entities.FinalNote{
		EntityType: parent.EntityType,
		EntityID:   parent.EntityID,
		ParentID:   &parentID,
		Content:    req.Content,
		Author:     username,
	}
	if err := ctrl.noteRepo.Create(c.Context(), note); err != nil {
		return Error(c, 500, "failed to create reply")
	}
	return Success201(c, note)
}

// ListObjectiveNotes GET /api/v1/objectives/:id/final-notes
func (ctrl *FinalNoteController) ListObjectiveNotes(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	notes, err := ctrl.noteRepo.FindByEntity(c.Context(), entities.FinalNoteEntityObjective, objectiveID)
	if err != nil {
		return Error(c, 500, "failed to fetch notes")
	}

	return Success(c, buildThreaded(notes))
}

// ListKRNotes GET /api/v1/key-results/:id/final-notes
func (ctrl *FinalNoteController) ListKRNotes(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	notes, err := ctrl.noteRepo.FindByEntity(c.Context(), entities.FinalNoteEntityKeyResult, krID)
	if err != nil {
		return Error(c, 500, "failed to fetch notes")
	}

	return Success(c, buildThreaded(notes))
}

// buildThreaded organizes flat notes into a threaded structure (roots with Replies filled)
func buildThreaded(notes []*entities.FinalNote) []entities.FinalNote {
	noteMap := make(map[uuid.UUID]*entities.FinalNote, len(notes))
	for _, n := range notes {
		cp := *n
		cp.Replies = []entities.FinalNote{}
		noteMap[n.ID] = &cp
	}

	var roots []entities.FinalNote
	for _, n := range notes {
		if n.ParentID == nil {
			if note, ok := noteMap[n.ID]; ok {
				roots = append(roots, *note)
			}
		} else {
			if parent, ok := noteMap[*n.ParentID]; ok {
				if child, ok := noteMap[n.ID]; ok {
					parent.Replies = append(parent.Replies, *child)
				}
			}
		}
	}
	if roots == nil {
		roots = []entities.FinalNote{}
	}
	return roots
}
