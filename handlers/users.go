package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"portfolio-server/models"
)

func GetMe(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")

		var user models.User
		err := pool.QueryRow(
			`SELECT id, email, name, "baseCurrency", "createdAt", "updatedAt" FROM "User" WHERE id = $1`,
			userID,
		).Scan(&user.ID, &user.Email, &user.Name, &user.BaseCurrency, &user.CreatedAt, &user.UpdatedAt)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}
