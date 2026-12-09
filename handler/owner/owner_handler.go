package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	owner_dto "ST/constants/dtos"
	helper "ST/handler/helper"
	owner_handler_port "ST/interface/handler"
	owner_port "ST/interface/service"
	CR "ST/utils/context_related"
	query "ST/utils/helpers"
	response "ST/utils/response"

	// "FMTS/pkg/utils"
	// context "FMTS/pkg/utils/context"
	// response "FMTS/pkg/utils/response"
	"ST/platform/logger"
	// helper "FMTS/internal/handlers/rest/http/owner/core"
)

type OwnerHandler struct {
	ownerService owner_port.OwnerPortService
	logger       logger.Logger
}

func NewOwnerHandler(
	service owner_port.OwnerPortService,
	logger logger.Logger,
) owner_handler_port.OwnerPortHandler {
	return &OwnerHandler{
		ownerService: service,
		logger:       logger,
	}
}

// CreateOwner
func (h *OwnerHandler) CreateOwner(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req owner_dto.CreateOwnerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(
			r.Context(),
			"[CreateOwner] decode error",
			zap.Error(err),
		)

		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			nil,
		)
		return
	}

	if err := req.Validate(); err != nil {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			map[string]interface{}{"error": err.Error()},
		)
		return
	}

	userCtx, err := CR.ExtractUserContext(r)
	if err != nil || userCtx.UserID == "" {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			nil,
		)
		return
	}

	owner := helper.MapCreateOwnerRequestToOwner(req)

	created, err := h.ownerService.CreateOwner(
		r.Context(),
		owner,
		userCtx.UserID,
	)
	if err != nil {
		h.logger.Error(
			r.Context(),
			"[CreateOwner] service error",
			zap.Error(err),
		)

		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(
		w,
		response.SuccUserCreated.Code,
		created,
	)
}

// GetOwnerByID
func (h *OwnerHandler) GetOwnerByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	owner, err := h.ownerService.GetOwnerByID(
		r.Context(),
		id,
	)
	if err != nil {
		h.logger.Error(
			r.Context(),
			"[GetOwnerByID] service error",
			zap.Error(err),
		)

		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(
		w,
		response.SuccUserFetchedByID.Code,
		owner,
	)
}

// ListOwners
func (h *OwnerHandler) ListOwners(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := query.BuildFilterStruct(r)

	owners, total, err := h.ownerService.ListOwners(
		r.Context(),
		query,
	)
	if err != nil {
		h.logger.Error(
			r.Context(),
			"[ListOwners] service error",
			zap.Error(err),
		)

		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	result := map[string]interface{}{
		"items":     owners,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PerPage,
	}

	response.SendSuccessRespose(
		w,
		response.SuccOwnerListFetch.Code,
		result,
	)
}

// UpdateOwner
func (h *OwnerHandler) UpdateOwner(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	var req owner_dto.UpdateOwnerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			nil,
		)
		return
	}

	if err := req.Validate(); err != nil {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			map[string]interface{}{"error": err.Error()},
		)
		return
	}

	userCtx, err := CR.ExtractUserContext(r)
	if err != nil || userCtx.UserID == "" {
		response.SendErrorResponse(
			w,
			"401",
			nil,
		)
		return
	}

	owner := helper.MapUpdateOwnerRequestToOwner(req)

	updated, err := h.ownerService.UpdateOwner(
		r.Context(),
		id,
		owner,
		userCtx.UserID,
	)
	if err != nil {
		h.logger.Error(
			r.Context(),
			"[UpdateOwner] service error",
			zap.Error(err),
		)

		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(
		w,
		response.SuccOwnerUpdated.Code,
		updated,
	)
}

// UpdateOwnerStatus
func (h *OwnerHandler) UpdateOwnerStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	var req owner_dto.UpdateOwnerStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			nil,
		)
		return
	}

	if err := req.Validate(); err != nil {
		response.SendErrorResponse(
			w,
			response.ErrInvalidInput.Code,
			map[string]interface{}{"error": err.Error()},
		)
		return
	}

	userCtx, err := CR.ExtractUserContext(r)
	if err != nil || userCtx.UserID == "" {
		response.SendErrorResponse(
			w,
			"401",
			nil,
		)
		return
	}

	updated, err := h.ownerService.UpdateOwnerStatus(
		r.Context(),
		id,
		req,
		userCtx.UserID,
	)
	if err != nil {
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(
		w,
		response.SuccOwnerUpdated.Code,
		updated,
	)
}

// DeleteOwner - soft delete
func (h *OwnerHandler) DeleteOwner(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	userCtx, err := CR.ExtractUserContext(r)
	if err != nil || userCtx.UserID == "" {
		response.SendErrorResponse(
			w,
			"401",
			nil,
		)
		return
	}

	err = h.ownerService.DeleteOwner(
		r.Context(),
		id,
		userCtx.UserID,
	)
	if err != nil {
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(
		w,
		response.SuccOwnerDeleted.Code,
		nil,
	)
}
