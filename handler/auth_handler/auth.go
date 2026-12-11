package auth

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	auth_handler_port "ST/interface/handler/auth"
	auth_port "ST/interface/service/auth"

	auth_dto "ST/constants/dtos/auth"
	response "ST/utils/response"

	auth_model "ST/constants/models/auth"
	helper "ST/handler/auth_handler/helper"

	// auth_model "FMTS/internal/constants/model/auth"

	// helper "FMTS/internal/handlers/rest/http/auth/helper"

	// "FMTS/pkg/response"
	"ST/platform/logger"
)

type AuthHandler struct {
	authService auth_port.AuthService
	logger      logger.Logger
}

func NewAuthHandler(
	service auth_port.AuthService,
	logger logger.Logger,
) auth_handler_port.AuthHandler {
	return &AuthHandler{
		authService: service,
		logger:      logger,
	}
}

type LoginRequest struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}

// Register Owner/Admin
func (h *AuthHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req auth_dto.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(r.Context(), "[Register] decode error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": "invalid request format"})
		return
	}

	if err := req.Validate(); err != nil {
		h.logger.Warn(r.Context(), "[Register] validation failed", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": err.Error()})
		return
	}

	user := auth_model.AuthUsers{}

	helper.MapRegisterRequestToAuthUser(&user, req)

	registeredUser, err := h.authService.Register(r.Context(), &user)
	if err != nil {
		h.logger.Error(r.Context(), "[Register] service error", zap.Error(err))
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(w, registeredUser, "Registration successful")
}

// Login Owner/Admin using phone number and password
func (h *AuthHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req auth_dto.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(r.Context(), "[Login] decode error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": "invalid request format"})
		return
	}

	if err := req.Validate(); err != nil {
		h.logger.Warn(r.Context(), "[Login] validation failed", zap.Error(err))
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	credentials := auth_model.Credentials{}
	helper.MapLoginRequestToCredentials(&credentials, req)

	tokens, err := h.authService.Login(r.Context(), &credentials)
	if err != nil {
		h.logger.Warn(r.Context(), "[Login] authentication failed", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"error": "invalid phone number or password"})
		return
	}

	response.SendSuccessRespose(w, tokens, "Login successful")
}

// Update Owner/Admin
func (h *AuthHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req auth_dto.UpdateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(r.Context(), "[Update] decode error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": "invalid request format"})
		return
	}

	if err := req.Validate(); err != nil {
		h.logger.Warn(r.Context(), "[Update] validation failed", zap.Error(err))
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	user := auth_model.AuthUsers{}

	helper.MapUpdateRequestToAuthUser(&user, req)

	updatedUser, err := h.authService.Update(r.Context(), &user)
	if err != nil {
		h.logger.Error(r.Context(), "[Update] service error", zap.Error(err))
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(w, updatedUser, "Account updated successfully")
}

// Refresh Token
func (h *AuthHandler) RefreshToken(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req auth_dto.RefreshTokenRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(r.Context(), "[RefreshToken] decode error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": "invalid request format"})
		return
	}

	refresh := auth_model.RefreshToken{}
	helper.MapRefreshRequestToModel(&refresh, req)

	tokens, err := h.authService.RefreshToken(r.Context(), &refresh)
	if err != nil {
		h.logger.Error(r.Context(), "[RefreshToken] service error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"error": "invalid refresh token"})
		return
	}

	response.SendSuccessRespose(w, tokens, "Token refreshed successfully")
}

// Logout
func (h *AuthHandler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {

	var req auth_dto.LogoutRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(r.Context(), "[Logout] decode error", zap.Error(err))
		response.SendErrorResponse(w, string(http.StatusBadRequest), map[string]interface{}{"error": "invalid request format"})
		return
	}

	logout := auth_model.Logout{}
	helper.MapLogoutRequestToModel(&logout, req)

	if err := h.authService.Logout(r.Context(), &logout); err != nil {
		h.logger.Error(r.Context(), "[Logout] service error", zap.Error(err))
		response.SendErrorResponse(w, err.Error(), nil)
		return
	}

	response.SendSuccessRespose(w, "200", "Logout successful")
}
