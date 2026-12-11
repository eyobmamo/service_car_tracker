package auth

import "net/http"

type AuthHandler interface {
    Register(w http.ResponseWriter, r *http.Request)

    Login(w http.ResponseWriter, r *http.Request)

    Update(w http.ResponseWriter, r *http.Request)

    RefreshToken(w http.ResponseWriter, r *http.Request)

    Logout(w http.ResponseWriter, r *http.Request)
}