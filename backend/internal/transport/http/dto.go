package httptransport

import (
	"github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/services/training"
	"github.com/google/uuid"
)

type StartAttemptRequest struct {
	ScenarioID uuid.UUID `json:"scenario_id" binding:"required"`
}

type ScenariosResponse struct {
	Scenarios []training.ScenarioCard `json:"scenarios"`
}

type ChoiceRequest struct {
	SceneID          string `json:"scene_id" binding:"required"`
	OptionID         string `json:"option_id" binding:"required"`
	ExpectedRevision *int   `json:"expected_revision" binding:"required,gte=0"`
}
