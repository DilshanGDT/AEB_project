package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"

	"aeb-project/backend/internal/middleware"
	"aeb-project/backend/internal/models"
	"aeb-project/backend/internal/services"
)

type SettingsHandler struct {
	DB        *sql.DB
	Sanitizer *bluemonday.Policy
}

func NewSettingsHandler(db *sql.DB) *SettingsHandler {
	return &SettingsHandler{
		DB:        db,
		Sanitizer: bluemonday.StrictPolicy(),
	}
}

func (h *SettingsHandler) ListInterestRates(c *gin.Context) {
	rows, err := h.DB.Query(
		`SELECT rate_year, awlr_rate, circular_ref, DATE_FORMAT(effective_from, '%Y-%m-%d'),
		        updated_by, created_at, updated_at
		 FROM annual_interest_rates ORDER BY rate_year DESC`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load annual interest rates"})
		return
	}
	defer rows.Close()

	rates := make([]models.AnnualInterestRate, 0)
	for rows.Next() {
		var item models.AnnualInterestRate
		if err := rows.Scan(&item.RateYear, &item.AWLRRate, &item.CircularRef, &item.EffectiveFrom, &item.UpdatedBy, &item.CreatedAt, &item.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse interest rates"})
			return
		}
		rates = append(rates, item)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading interest rates"})
		return
	}

	c.JSON(http.StatusOK, rates)
}

type interestRateRequest struct {
	RateYear      int     `json:"rate_year" binding:"required,min=2000,max=2100"`
	AWLRRate      float64 `json:"awlr_rate" binding:"gte=0,lte=100"`
	CircularRef   string  `json:"circular_ref" binding:"required"`
	EffectiveFrom string  `json:"effective_from" binding:"required"`
}

func (h *SettingsHandler) CreateInterestRate(c *gin.Context) {
	admin, _ := middleware.GetCurrentUser(c)

	var req interestRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid interest rate payload"})
		return
	}

	circRef := strings.TrimSpace(h.Sanitizer.Sanitize(req.CircularRef))
	effFrom := strings.TrimSpace(req.EffectiveFrom)

	_, err := h.DB.Exec(
		`INSERT INTO annual_interest_rates (rate_year, awlr_rate, circular_ref, effective_from, updated_by)
		 VALUES (?, ?, ?, ?, ?)`,
		req.RateYear, req.AWLRRate, circRef, effFrom, admin.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("Interest rate for year %d already exists", req.RateYear)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save annual interest rate"})
		return
	}

	var saved models.AnnualInterestRate
	_ = h.DB.QueryRow(
		`SELECT rate_year, awlr_rate, circular_ref, DATE_FORMAT(effective_from, '%Y-%m-%d'),
		        updated_by, created_at, updated_at
		 FROM annual_interest_rates WHERE rate_year = ?`, req.RateYear,
	).Scan(&saved.RateYear, &saved.AWLRRate, &saved.CircularRef, &saved.EffectiveFrom, &saved.UpdatedBy, &saved.CreatedAt, &saved.UpdatedAt)

	adminID := admin.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &adminID,
		UserEmail:        admin.Email,
		UserRole:         admin.Role,
		Action:           "CREATE_AWLR_RATE",
		EntityType:       "INTEREST_RATE",
		EntityIdentifier: strconv.Itoa(req.RateYear),
		Description:      fmt.Sprintf("Configured %d CBSL AWLR rate at %.4f%%", req.RateYear, req.AWLRRate),
		NewValues:        saved,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusCreated, saved)
}

func (h *SettingsHandler) UpdateInterestRate(c *gin.Context) {
	admin, _ := middleware.GetCurrentUser(c)

	yearVal, err := strconv.Atoi(c.Param("year"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid year parameter"})
		return
	}

	var existing models.AnnualInterestRate
	err = h.DB.QueryRow(
		`SELECT rate_year, awlr_rate, circular_ref, DATE_FORMAT(effective_from, '%Y-%m-%d'),
		        updated_by, created_at, updated_at
		 FROM annual_interest_rates WHERE rate_year = ?`, yearVal,
	).Scan(&existing.RateYear, &existing.AWLRRate, &existing.CircularRef, &existing.EffectiveFrom, &existing.UpdatedBy, &existing.CreatedAt, &existing.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Interest rate for specified year not found"})
		return
	}

	var req interestRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid interest rate payload"})
		return
	}

	circRef := strings.TrimSpace(h.Sanitizer.Sanitize(req.CircularRef))
	effFrom := strings.TrimSpace(req.EffectiveFrom)

	_, err = h.DB.Exec(
		`UPDATE annual_interest_rates
		 SET awlr_rate = ?, circular_ref = ?, effective_from = ?, updated_by = ?
		 WHERE rate_year = ?`,
		req.AWLRRate, circRef, effFrom, admin.ID, yearVal,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update annual interest rate"})
		return
	}

	var updated models.AnnualInterestRate
	_ = h.DB.QueryRow(
		`SELECT rate_year, awlr_rate, circular_ref, DATE_FORMAT(effective_from, '%Y-%m-%d'),
		        updated_by, created_at, updated_at
		 FROM annual_interest_rates WHERE rate_year = ?`, yearVal,
	).Scan(&updated.RateYear, &updated.AWLRRate, &updated.CircularRef, &updated.EffectiveFrom, &updated.UpdatedBy, &updated.CreatedAt, &updated.UpdatedAt)

	adminID := admin.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &adminID,
		UserEmail:        admin.Email,
		UserRole:         admin.Role,
		Action:           "UPDATE_AWLR_RATE",
		EntityType:       "INTEREST_RATE",
		EntityIdentifier: strconv.Itoa(yearVal),
		Description:      fmt.Sprintf("Updated %d CBSL AWLR rate to %.4f%%", yearVal, req.AWLRRate),
		OldValues:        existing,
		NewValues:        updated,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, updated)
}

func (h *SettingsHandler) RecalculateAllInterest(c *gin.Context) {
	admin, _ := middleware.GetCurrentUser(c)

	rows, err := h.DB.Query("SELECT id FROM bond_violators")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bond violators"})
		return
	}
	defer rows.Close()

	ids := make([]uint64, 0)
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read violator IDs"})
			return
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating bond violators"})
		return
	}

	recalculated := 0
	for _, id := range ids {
		if err := services.RecalculateViolatorInterest(h.DB, id); err == nil {
			recalculated++
		}
	}

	adminID := admin.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &adminID,
		UserEmail:        admin.Email,
		UserRole:         admin.Role,
		Action:           "BATCH_RECALCULATE_INTEREST",
		EntityType:       "INTEREST_LEDGER",
		EntityIdentifier: "ALL",
		Description:      fmt.Sprintf("Batch recalculated annual compound interest for %d violators", recalculated),
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{
		"message":            "Batch compound interest recalculation completed",
		"recalculated_count": recalculated,
	})
}
