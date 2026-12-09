// Package context contains utility methods for context related functionalities.
package contextrelated

import (
	"ST/constants"
	"context"
	"net/http"
)

type UserContext struct {
	UserCode    string
	UserID      string
	FullName    string
	PhoneNumber string
	UserRole    string
	Email       string
}

func ExtractUserContext(r *http.Request) (UserContext, error) {
	// This method extracts users data from the middleware context
	get := func(key string) string {
		val, _ := r.Context().Value(constants.ContextKey(key)).(string)
		return val
	}

	return UserContext{
		// UserCode:    get("user_code"),
		UserID:      get("user_id"),
		FullName:    get("full_name"),
		PhoneNumber: get("phone_number"),
		UserRole:    get("user_role"),
		Email:       get("email"),
	}, nil
}

func ExtractContext(c context.Context) UserContext {
	// This method extracts users data from the middleware context
	get := func(key string) string {
		val, _ := c.Value(constants.ContextKey(key)).(string)
		return val
	}
	return UserContext{
		UserCode:    get("user_code"),
		UserID:      get("user_id"),
		FullName:    get("full_name"),
		PhoneNumber: get("phone_number"),
		UserRole:    get("user_role"),
		Email:       get("email"),
	}
}

func (u UserContext) IsIncomplete() bool {
	return u.UserID == "" || u.FullName == "" || u.PhoneNumber == ""
}

//
