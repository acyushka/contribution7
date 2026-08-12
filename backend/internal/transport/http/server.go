package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/domain/models"
	applogger "github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/logger"
	authservice "github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/services/auth"
	"github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/services/training"
	usersservice "github.com/34Minnesota/avito-antiscam-monorepo/backend/internal/services/users"
)

type Server struct {
	auth     *authservice.Service
	users    *usersservice.UsersService
	training *training.Service
	logger   *applogger.Logger
}

func NewServer(
	auth *authservice.Service,
	users *usersservice.UsersService,
	training *training.Service,
	logger *applogger.Logger,
) *Server {
	return &Server{
		auth:     auth,
		users:    users,
		training: training,
		logger:   logger,
	}
}

// ListScenarios godoc
//
//	@Summary		Получить список сценариев
//	@Description	Возвращает доступные пользователю сценарии.
//	@Tags			training
//	@Produce		json
//	@Security		SessionID
//	@Param			role	query		string	false	"Роль пользователя"	Enums(buyer,seller)
//	@Success		200		{object}	ScenariosResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/v1/scenarios [get]
func (s *Server) ListScenarios(c *gin.Context) {
	userID, ok := CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return
	}

	role := models.Role(c.Query("role"))
	if role != "" && (role != models.RoleBuyer && role != models.RoleSeller) {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "bad_request",
			Message: "неизвестная роль: " + string(role),
		})
		return
	}

	scenarios, err := s.training.Catalog(c.Request.Context(), userID, role)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("list scenarios failed", zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "internal_error",
			Message: "failed to list scenarios",
		})
		return
	}
	c.JSON(http.StatusOK, ScenariosResponse{
		Scenarios: scenarios,
	})
}

// StartAttempt godoc
//
//	@Summary		Начать попытку
//	@Description	Создаёт новую попытку прохождения сценария.
//	@Tags			attempts
//	@Accept			json
//	@Produce		json
//	@Security		SessionID
//	@Param			request	body		StartAttemptRequest	true	"Данные сценария"
//	@Success		201		{object}	training.StartResult
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/v1/attempts [post]
func (s *Server) StartAttempt(c *gin.Context) {
	userID, ok := CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return
	}

	var req StartAttemptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "bad_request",
			Message: err.Error(),
		})
		return
	}

	result, err := s.training.Start(c.Request.Context(), userID, req.ScenarioID)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("start attempt failed", zap.Error(err))
		}
		writeTrainingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

// SubmitChoice godoc
//
//	@Summary		Сделать выбор в попытке
//	@Description	Отправляет выбор пользователя для текущей сцены.
//	@Tags			attempts
//	@Accept			json
//	@Produce		json
//	@Security		SessionID
//	@Param			attemptID	path		string			true	"ID попытки"
//	@Param			request		body		ChoiceRequest	true	"Выбор пользователя"
//	@Success		200			{object}	training.ChoiceResult
//	@Failure		400			{object}	ErrorResponse
//	@Failure		401			{object}	ErrorResponse
//	@Failure		404			{object}	ErrorResponse
//	@Failure		409			{object}	ErrorResponse
//	@Failure		422			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Router			/v1/attempts/{attemptID}/choice [post]
func (s *Server) SubmitChoice(c *gin.Context) {
	userID, ok := CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return
	}

	attemptID, err := uuid.Parse(c.Param("attemptID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "bad_request",
			Message: err.Error(),
		})
		return
	}

	var req ChoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "bad_request",
			Message: err.Error(),
		})
		return
	}

	result, err := s.training.Choose(c.Request.Context(), userID, attemptID, req.SceneID, req.OptionID, *req.ExpectedRevision)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("submit choice failed", zap.Error(err))
		}
		writeTrainingError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetSummary godoc
//
//	@Summary		Получить результат попытки
//	@Description	Возвращает итоговую информацию по попытке пользователя.
//	@Tags			attempts
//	@Produce		json
//	@Security		SessionID
//	@Param			attemptID	path		string	true	"ID попытки"
//	@Success		200			{object}	training.SummaryResult
//	@Failure		400			{object}	ErrorResponse
//	@Failure		401			{object}	ErrorResponse
//	@Failure		404			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Router			/v1/attempts/{attemptID}/summary [get]
func (s *Server) GetSummary(c *gin.Context) {
	userID, ok := CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "unauthorized",
			Message: "unauthorized",
		})
		return
	}

	attemptID, err := uuid.Parse(c.Param("attemptID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "bad_request",
			Message: err.Error(),
		})
		return
	}

	summary, err := s.training.Summary(c.Request.Context(), userID, attemptID)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("get summary failed", zap.Error(err))
		}
		writeTrainingError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}
