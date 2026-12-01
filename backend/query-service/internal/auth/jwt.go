package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/observer/backend/query-service/internal/models"
)

var jwtSecret []byte

// InitJWT initializes the JWT secret
func InitJWT(secret string) {
	jwtSecret = []byte(secret)
}

// GenerateToken generates a JWT token for a user
func GenerateToken(user *models.User, org *models.Organization, permissions []string) (string, error) {
	if len(jwtSecret) == 0 {
		return "", fmt.Errorf("JWT secret not initialized")
	}

	claims := jwt.MapClaims{
		"user_id":         user.ID,
		"email":           user.Email,
		"organization_id": user.OrganizationID,
		"permissions":     permissions,
		"tier":            org.Tier,
		"exp":             time.Now().Add(24 * time.Hour).Unix(),
		"iat":             time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ValidateToken validates a JWT token and returns the claims
func ValidateToken(tokenString string) (*models.Claims, error) {
	if len(jwtSecret) == 0 {
		return nil, fmt.Errorf("JWT secret not initialized")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Extract claims
		userID, ok := claims["user_id"].(float64)
		if !ok {
			return nil, fmt.Errorf("invalid user_id in token")
		}

		orgID, ok := claims["organization_id"].(float64)
		if !ok {
			return nil, fmt.Errorf("invalid organization_id in token")
		}

		email, ok := claims["email"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid email in token")
		}

		tier, ok := claims["tier"].(string)
		if !ok {
			tier = "basic" // Default to basic if not present
		}

		// Extract permissions
		var permissions []string
		if claims["permissions"] != nil {
			permissionsInterface, ok := claims["permissions"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("invalid permissions in token")
			}
			permissions = make([]string, len(permissionsInterface))
			for i, p := range permissionsInterface {
				if perm, ok := p.(string); ok {
					permissions[i] = perm
				}
			}
		} else {
			permissions = []string{}
		}

		return &models.Claims{
			UserID:         int(userID),
			Email:          email,
			OrganizationID: int(orgID),
			Permissions:    permissions,
			Tier:           tier,
		}, nil
	}

	return nil, fmt.Errorf("invalid token")
}
