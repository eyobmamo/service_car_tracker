package helper

import (
	auth_dto "ST/constants/dtos/auth"
	auth_model "ST/constants/models/auth"
)

func MapRegisterRequestToAuthUser(user *auth_model.AuthUsers, req auth_dto.RegisterRequest) {
	user.Phone = req.PhoneNumber
	user.Password = req.Password
}

func MapLoginRequestToCredentials(creds *auth_model.Credentials, req auth_dto.LoginRequest) {
	creds.PhoneNumber = req.PhoneNumber
	creds.Password = req.Password
}

func MapUpdateRequestToAuthUser(user *auth_model.AuthUsers, req auth_dto.UpdateRequest) {
	if req.PhoneNumber != "" {
		user.Phone = req.PhoneNumber
	}

	if req.Password != "" {
		user.Password = req.Password
	}
}

func MapRefreshRequestToModel(refresh *auth_model.RefreshToken, req auth_dto.RefreshTokenRequest) {
	refresh.Token = req.Token
}

func MapLogoutRequestToModel(logout *auth_model.Logout, req auth_dto.LogoutRequest) {
	logout.Token = req.Token
}
