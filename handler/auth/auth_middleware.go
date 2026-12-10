package middleware

import (
	"ST/platform/logger"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"

	// "encoding/json"
	"ST/constants"
	response "ST/utils/response"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type UserPayload struct {
	UserID         string `json:"user_id"`
	UserRole       string `json:"user_role"`
	FullName       string `json:"full_name"`
	UserName       string `json:"username"`
	OrganizationID string `json:"organization_id,omitempty"`
	UserType       string `json:"user_type"` // "individual" or "company"
	PhoneNumber    string `json:"phone_number"`
	Email          string `json:"email"`
}

type AuthMiddleware interface {
	AccessControl(allowedRoles []string) func(http.Handler) http.Handler
	AuthenticateToken(next http.Handler) http.Handler
}

type authMiddleware struct {
	logger       logger.Logger
	JWTSecretKey string
	Key          string
	IV           string
}

// func CORS() func(http.Handler) http.Handler {
// 	return cors.Handler(cors.Options{
// 		AllowedOrigins: []string{
// 			"http://192.168.43.113:8081",
// 			"http://localhost:8081",      // Add this for local frontend testing
// 			"http://127.0.0.1:8081",      // Add this for safety
// 		},
// 		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
// 		AllowedHeaders: []string{
// 			"Accept", "Authorization", "Content-Type", "X-CSRF-Token",
// 			"X-Api-Applicationid", // Go canonicalizes headers; capital letters are safer
// 		},
// 		ExposedHeaders:   []string{"Link"},
// 		AllowCredentials: true,
// 		MaxAge:           300,
// 	})
// }

func InitAuthMiddleware(secretKey, key, iv string, logger logger.Logger) AuthMiddleware {
	return &authMiddleware{
		JWTSecretKey: secretKey,
		Key:          key,
		IV:           iv,
		logger:       logger,
	}
}

// Role-based Access Control
func (a *authMiddleware) AccessControl(allowedRoles []string) func(http.Handler) http.Handler {
	roleSet := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		roleSet[strings.ToUpper(role)] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(constants.ContextKey("user_role")).(string)
			if !ok || role == "" {
				a.logger.Warn(r.Context(), "Role missing from context for request", zap.String("path", r.URL.Path))
				response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"message": "unauthorized: role missing"})
				return
			}

			a.logger.Info(r.Context(), "Checking access for role", zap.String("role", role), zap.Any("allowed_roles", allowedRoles))

			if _, allowed := roleSet[strings.ToUpper(role)]; !allowed {
				a.logger.Warn(r.Context(), "Access denied for role", zap.String("role", role), zap.Any("allowed_roles", allowedRoles))
				response.SendErrorResponse(w, string(http.StatusForbidden), map[string]interface{}{"message": "access denied: invalid role"})
				return
			}

			a.logger.Info(r.Context(), "Access granted for role", zap.String("role", role))
			next.ServeHTTP(w, r)
		})
	}
}

// Token Authentication
func (a *authMiddleware) AuthenticateToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tokenString == "" {
			response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"message": "missing access token"})
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("invalid signing method")
			}
			return []byte(a.JWTSecretKey), nil
		})

		if err != nil || !token.Valid {
			a.logger.Warn(r.Context(), "token invalid", zap.Error(err))
			response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"message": "invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.SendErrorResponse(w, string(http.StatusUnauthorized), map[string]interface{}{"message": "invalid token claims"})
			return
		}

		userID := claims["user_id"].(string)
		Email := claims["email"].(string)
		UserRole := claims["role"].(string)
		FullName := claims["full_name"].(string)
		PhoneNumber := claims["phone_number"].(string)

		// encrypted, ok := claims["data"].(string)
		// if !ok || encrypted == "" {
		// 	response.SendErrorResponse(w, "token data missing", http.StatusUnauthorized, nil)
		// 	return
		// }

		// decrypted, err := a.decryptUserData(encrypted)
		// if err != nil {
		// 	a.logger.Warn(r.Context(), "decrypt failed", zap.Error(err))
		// 	response.SendErrorResponse(w, "token decryption failed", http.StatusUnauthorized, nil)
		// 	return
		// }

		// var user UserPayload
		// if err := json.Unmarshal([]byte(decrypted), &user); err != nil {
		// 	a.logger.Error(r.Context(), "Failed to unmarshal decrypted data", zap.Error(err), zap.String("decrypted", decrypted))
		// 	response.SendErrorResponse(w, "invalid token user data", http.StatusUnauthorized, nil)
		// 	return
		// }

		// Log the extracted user data for debugging
		a.logger.Info(r.Context(), "Extracted user data", zap.String("user_id", userID), zap.String("user_role", UserRole), zap.String("full_name", FullName), zap.String("email", Email))

		ctx := context.WithValue(r.Context(), constants.ContextKey("user_id"), userID)
		ctx = context.WithValue(ctx, constants.ContextKey("full_name"), FullName)
		ctx = context.WithValue(ctx, constants.ContextKey("user_name"), FullName)
		// ctx = context.WithValue(ctx, constant.ContextKey("user_type"), user.UserType)
		ctx = context.WithValue(ctx, constants.ContextKey("phone_number"), PhoneNumber)
		ctx = context.WithValue(ctx, constants.ContextKey("user_role"), UserRole)
		ctx = context.WithValue(ctx, constants.ContextKey("email"), Email)

		// ctx = context.WithValue(ctx, constant.ContextKey("organization_id"), user.OrganizationID)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

// AES-256 CBC Decryption
func (a *authMiddleware) decryptUserData(data string) (string, error) {
	key, iv := []byte(a.Key), []byte(a.IV)
	if len(key) != 32 || len(iv) != aes.BlockSize {
		return "", errors.New("invalid key or IV length")
	}

	ciphertext, err := hex.DecodeString(data)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	decrypted := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, ciphertext)

	unpadded := pkcs7Unpad(decrypted, aes.BlockSize)
	if unpadded == nil {
		return "", errors.New("invalid padding on decrypted data")
	}
	return string(unpadded), nil
}

func pkcs7Unpad(data []byte, blockSize int) []byte {
	length := len(data)
	if length == 0 || length%blockSize != 0 {
		return nil
	}
	padding := int(data[length-1])
	return data[:length-padding]
}
