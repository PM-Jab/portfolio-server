package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"portfolio-server/models"
)

func ListTransactions(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")
		assetID := c.Query("assetId")

		query := `SELECT t.id, t."assetId", t."txType", t.quantity, t.price, t.fee, t.currency, t."executedAt", t.notes, t."createdAt", t."updatedAt"
		          FROM "Transaction" t
		          JOIN "Asset" a ON a.id = t."assetId"
		          WHERE a."userId" = $1`
		args := []any{userID}

		if assetID != "" {
			query += ` AND t."assetId" = $2`
			args = append(args, assetID)
		}
		query += ` ORDER BY t."executedAt" DESC`

		rows, err := pool.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		var txs []models.Transaction
		for rows.Next() {
			var tx models.Transaction
			if err := rows.Scan(&tx.ID, &tx.AssetID, &tx.TxType, &tx.Quantity, &tx.Price, &tx.Fee, &tx.Currency, &tx.ExecutedAt, &tx.Notes, &tx.CreatedAt, &tx.UpdatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			txs = append(txs, tx)
		}
		if txs == nil {
			txs = []models.Transaction{}
		}
		c.JSON(http.StatusOK, txs)
	}
}

func CreateTransaction(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")

		var req struct {
			AssetID    string         `json:"assetId" binding:"required"`
			TxType     models.TxType  `json:"txType" binding:"required"`
			Quantity   string         `json:"quantity" binding:"required"`
			Price      string         `json:"price" binding:"required"`
			Fee        string         `json:"fee"`
			Currency   string         `json:"currency" binding:"required"`
			ExecutedAt time.Time      `json:"executedAt" binding:"required"`
			Notes      *string        `json:"notes"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.Fee == "" {
			req.Fee = "0"
		}

		var count int
		if err := pool.QueryRow(`SELECT COUNT(*) FROM "Asset" WHERE id = $1 AND "userId" = $2`, req.AssetID, userID).Scan(&count); err != nil || count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
			return
		}

		id := uuid.NewString()
		now := time.Now()
		_, err := pool.Exec(
			`INSERT INTO "Transaction" (id, "assetId", "txType", quantity, price, fee, currency, "executedAt", notes, "createdAt", "updatedAt")
			 VALUES ($1, $2, $3::"TxType", $4, $5, $6, $7, $8, $9, $10, $11)`,
			id, req.AssetID, string(req.TxType), req.Quantity, req.Price, req.Fee,
			req.Currency, req.ExecutedAt, req.Notes, now, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create transaction"})
			return
		}

		c.JSON(http.StatusCreated, models.Transaction{
			ID: id, AssetID: req.AssetID, TxType: req.TxType,
			Quantity: req.Quantity, Price: req.Price, Fee: req.Fee,
			Currency: req.Currency, ExecutedAt: req.ExecutedAt,
			Notes: req.Notes, CreatedAt: now, UpdatedAt: now,
		})
	}
}

func DeleteTransaction(pool *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("userID")
		txID := c.Param("id")

		result, err := pool.Exec(
			`DELETE FROM "Transaction" WHERE id = $1 AND "assetId" IN (SELECT id FROM "Asset" WHERE "userId" = $2)`,
			txID, userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete transaction"})
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
			return
		}

		c.Status(http.StatusNoContent)
	}
}
