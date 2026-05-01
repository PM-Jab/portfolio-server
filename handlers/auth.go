package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"portfolio-server/config"
	"portfolio-server/middleware"
	"portfolio-server/models"
)

var seedAssetTypes = []struct{ Code, DisplayName, Category string }{
	{"stock", "Stock", "equity"},
	{"crypto", "Cryptocurrency", "digital"},
	{"cash", "Cash", "cash"},
	{"gold", "Gold", "commodity"},
	{"bond", "Bond", "fixed_income"},
	{"real_estate", "Real Estate", "alternative"},
}

func Register(pool *sql.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name     string `json:"name"`
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=8"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var exists bool
		if err := pool.QueryRow(`SELECT EXISTS(SELECT 1 FROM "User" WHERE email = $1)`, req.Email).Scan(&exists); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}

		var name *string
		if req.Name != "" {
			name = &req.Name
		}
		id := uuid.NewString()
		now := time.Now()

		_, err = pool.Exec(
			`INSERT INTO "User" (id, email, "passwordHash", name, "baseCurrency", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			id, req.Email, string(hash), name, "USD", now, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}

		for _, at := range seedAssetTypes {
			pool.Exec(
				`INSERT INTO "AssetType" (code, "displayName", category, "pricingProvider") VALUES ($1, $2, $3, 'mock') ON CONFLICT (code) DO NOTHING`,
				at.Code, at.DisplayName, at.Category,
			)
		}

		token, err := generateToken(id, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"token": token,
			"user":  models.User{ID: id, Email: req.Email, Name: name, BaseCurrency: "USD", CreatedAt: now, UpdatedAt: now},
		})
	}
}

func Login(pool *sql.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user models.User
		err := pool.QueryRow(
			`SELECT id, email, "passwordHash", name, "baseCurrency", "createdAt", "updatedAt" FROM "User" WHERE email = $1`,
			req.Email,
		).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.BaseCurrency, &user.CreatedAt, &user.UpdatedAt)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}

		token, err := generateToken(user.ID, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
	}
}

func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		// JWT is stateless; the client discards the token
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
	}
}

func generateToken(userID, secret string) (string, error) {
	claims := middleware.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
