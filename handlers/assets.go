package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"portfolio-server/models"
)

func ListAssetTypes(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := pool.Query(`SELECT code, "displayName", category, "pricingProvider", "metadataSchema" FROM "AssetType" ORDER BY code`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		var types []models.AssetType
		for rows.Next() {
			var at models.AssetType
			var schemaBytes []byte
			if err := rows.Scan(&at.Code, &at.DisplayName, &at.Category, &at.PricingProvider, &schemaBytes); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			if schemaBytes != nil {
				at.MetadataSchema = json.RawMessage(schemaBytes)
			}
			types = append(types, at)
		}
		if types == nil {
			types = []models.AssetType{}
		}
		c.JSON(http.StatusOK, types)
	}
}

func ListAssets(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")

		rows, err := pool.Query(
			`SELECT id, "typeCode", symbol, name, currency, metadata, "userId", "createdAt", "updatedAt"
			 FROM "Asset" WHERE "userId" = $1 ORDER BY "createdAt" DESC`,
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		var assets []models.Asset
		for rows.Next() {
			var a models.Asset
			var metaBytes []byte
			if err := rows.Scan(&a.ID, &a.TypeCode, &a.Symbol, &a.Name, &a.Currency, &metaBytes, &a.UserID, &a.CreatedAt, &a.UpdatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			if metaBytes != nil {
				a.Metadata = json.RawMessage(metaBytes)
			}
			assets = append(assets, a)
		}
		if assets == nil {
			assets = []models.Asset{}
		}
		c.JSON(http.StatusOK, assets)
	}
}

func CreateAsset(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")

		var req struct {
			Symbol   string `json:"symbol" binding:"required"`
			Name     string `json:"name" binding:"required"`
			TypeCode string `json:"typeCode" binding:"required"`
			Currency string `json:"currency" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req.Symbol = strings.ToUpper(req.Symbol)

		id := uuid.NewString()
		now := time.Now()
		_, err := pool.Exec(
			`INSERT INTO "Asset" (id, "typeCode", symbol, name, currency, "userId", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, req.TypeCode, req.Symbol, req.Name, req.Currency, userID, now, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create asset"})
			return
		}

		c.JSON(http.StatusCreated, models.Asset{
			ID: id, TypeCode: req.TypeCode, Symbol: req.Symbol,
			Name: req.Name, Currency: req.Currency, UserID: userID,
			CreatedAt: now, UpdatedAt: now,
		})
	}
}

func UpdateAsset(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")
		assetID := c.Param("id")

		var req struct {
			Symbol   string `json:"symbol" binding:"required"`
			Name     string `json:"name" binding:"required"`
			TypeCode string `json:"typeCode" binding:"required"`
			Currency string `json:"currency" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req.Symbol = strings.ToUpper(req.Symbol)

		now := time.Now()
		result, err := pool.Exec(
			`UPDATE "Asset" SET "typeCode" = $1, symbol = $2, name = $3, currency = $4, "updatedAt" = $5 WHERE id = $6 AND "userId" = $7`,
			req.TypeCode, req.Symbol, req.Name, req.Currency, now, assetID, userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update asset"})
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "updated"})
	}
}

func DeleteAsset(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")
		assetID := c.Param("id")

		result, err := pool.Exec(`DELETE FROM "Asset" WHERE id = $1 AND "userId" = $2`, assetID, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete asset"})
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
			return
		}

		c.Status(http.StatusNoContent)
	}
}
