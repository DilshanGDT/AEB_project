package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"

	"aeb-project/backend/internal/middleware"
	"aeb-project/backend/internal/models"
	"aeb-project/backend/internal/services"
)

type UPFHandler struct {
	DB        *sql.DB
	Sanitizer *bluemonday.Policy
}

func NewUPFHandler(db *sql.DB) *UPFHandler {
	return &UPFHandler{
		DB:        db,
		Sanitizer: bluemonday.StrictPolicy(),
	}
}

func (h *UPFHandler) fetchUPFByID(appID uint64) (models.UpfApplication, error) {
	var app models.UpfApplication
	var sDate, recNo, rem sql.NullString
	var actAmt sql.NullFloat64
	var setPayID sql.NullInt64

	err := h.DB.QueryRow(
		`SELECT id, violator_id, DATE_FORMAT(upf_submission_date, '%Y-%m-%d'),
		        effective_interest_year, pending_upf_amount, estimated_gratuity, status,
		        DATE_FORMAT(settled_date, '%Y-%m-%d'), actual_received_amount, receipt_number,
		        settlement_payment_id, remarks, created_at
		 FROM upf_applications WHERE id = ?`,
		appID,
	).Scan(
		&app.ID, &app.ViolatorID, &app.UPFSubmissionDate,
		&app.EffectiveInterestYear, &app.PendingUPFAmount, &app.EstimatedGratuity, &app.Status,
		&sDate, &actAmt, &recNo, &setPayID, &rem, &app.CreatedAt,
	)
	if err != nil {
		return app, err
	}

	if sDate.Valid {
		app.SettledDate = &sDate.String
	}
	if actAmt.Valid {
		val := actAmt.Float64
		app.ActualReceivedAmount = &val
	}
	if recNo.Valid {
		app.ReceiptNumber = &recNo.String
	}
	if setPayID.Valid {
		val := uint64(setPayID.Int64)
		app.SettlementPaymentID = &val
	}
	if rem.Valid {
		app.Remarks = &rem.String
	}
	return app, nil
}

// ListUPFApplications handles GET /api/violators/:upfNumber/upf-applications
func (h *UPFHandler) ListUPFApplications(c *gin.Context) {
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	var violatorID uint64
	if err := h.DB.QueryRow("SELECT id FROM bond_violators WHERE upf_number = ?", targetUPF).Scan(&violatorID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look up bond violator"})
		return
	}

	rows, err := h.DB.Query(
		`SELECT id, violator_id, DATE_FORMAT(upf_submission_date, '%Y-%m-%d'),
		        effective_interest_year, pending_upf_amount, estimated_gratuity, status,
		        DATE_FORMAT(settled_date, '%Y-%m-%d'), actual_received_amount, receipt_number,
		        settlement_payment_id, remarks, created_at
		 FROM upf_applications
		 WHERE violator_id = ? ORDER BY upf_submission_date ASC, id ASC`,
		violatorID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load UPF applications"})
		return
	}
	defer rows.Close()

	apps := make([]models.UpfApplication, 0)
	for rows.Next() {
		var app models.UpfApplication
		var sDate, recNo, rem sql.NullString
		var actAmt sql.NullFloat64
		var setPayID sql.NullInt64
		if err := rows.Scan(
			&app.ID, &app.ViolatorID, &app.UPFSubmissionDate,
			&app.EffectiveInterestYear, &app.PendingUPFAmount, &app.EstimatedGratuity, &app.Status,
			&sDate, &actAmt, &recNo, &setPayID, &rem, &app.CreatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse UPF application"})
			return
		}
		if sDate.Valid {
			app.SettledDate = &sDate.String
		}
		if actAmt.Valid {
			val := actAmt.Float64
			app.ActualReceivedAmount = &val
		}
		if recNo.Valid {
			app.ReceiptNumber = &recNo.String
		}
		if setPayID.Valid {
			val := uint64(setPayID.Int64)
			app.SettlementPaymentID = &val
		}
		if rem.Valid {
			app.Remarks = &rem.String
		}
		apps = append(apps, app)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading UPF applications"})
		return
	}

	c.JSON(http.StatusOK, apps)
}

type createUPFRequest struct {
	UPFSubmissionDate     string  `json:"upf_submission_date" binding:"required"`
	EffectiveInterestYear int     `json:"effective_interest_year"`
	PendingUPFAmount      float64 `json:"pending_upf_amount" binding:"gt=0"`
	EstimatedGratuity     float64 `json:"estimated_gratuity" binding:"gte=0"`
	Remarks               *string `json:"remarks"`
}

// CreateUPFApplication handles POST /api/violators/:upfNumber/upf-applications (Stage 1)
func (h *UPFHandler) CreateUPFApplication(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	var violatorID uint64
	var existingActivity string
	if err := h.DB.QueryRow("SELECT id, payment_activity FROM bond_violators WHERE upf_number = ?", targetUPF).Scan(&violatorID, &existingActivity); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look up bond violator"})
		return
	}

	var req createUPFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UPF application payload: " + err.Error()})
		return
	}

	subDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.UPFSubmissionDate))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid upf_submission_date format (expected YYYY-MM-DD)"})
		return
	}

	effYear := req.EffectiveInterestYear
	if effYear == 0 {
		effYear = subDate.Year()
	}

	var cleanRemarks interface{}
	if req.Remarks != nil && strings.TrimSpace(*req.Remarks) != "" {
		cleanRemarks = strings.TrimSpace(h.Sanitizer.Sanitize(*req.Remarks))
	}

	pendingAmt := services.Round2(req.PendingUPFAmount)
	estGrat := services.Round2(req.EstimatedGratuity)

	res, err := h.DB.Exec(
		`INSERT INTO upf_applications
		 (violator_id, upf_submission_date, effective_interest_year, pending_upf_amount,
		  estimated_gratuity, status, remarks, created_by, updated_by)
		 VALUES (?, ?, ?, ?, ?, 'PENDING_UPF', ?, ?, ?)`,
		violatorID, subDate.Format("2006-01-02"), effYear, pendingAmt,
		estGrat, cleanRemarks, user.ID, user.ID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record UPF application submission"})
		return
	}

	newID64, _ := res.LastInsertId()
	newID := uint64(newID64)

	if existingActivity == "NON_PAYING" {
		_, _ = h.DB.Exec("UPDATE bond_violators SET payment_activity = 'ACTIVE_PAYER', updated_by = ? WHERE id = ?", user.ID, violatorID)
	}

	// Recalculate annual compound interest so pending UPF is immediately deducted from principal base
	_ = services.RecalculateViolatorInterest(h.DB, violatorID)

	createdApp, err := h.fetchUPFByID(newID)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"id": newID, "status": "PENDING_UPF"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "SUBMIT_UPF_APPLICATION",
		EntityType:       "UPF_APPLICATION",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Recorded duly completed UPF application submitted on %s (Pending Offset: Rs. %.2f) for UPF %s", subDate.Format("2006-01-02"), pendingAmt, targetUPF),
		NewValues:        createdApp,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusCreated, createdApp)
}

type settleUPFRequest struct {
	SettledDate          string  `json:"settled_date" binding:"required"`
	ActualReceivedAmount float64 `json:"actual_received_amount" binding:"gt=0"`
	ReceiptNumber        *string `json:"receipt_number"`
	Remarks              *string `json:"remarks"`
}

// SettleUPFApplication handles PATCH /api/upf-applications/:id/settle (Stage 2)
func (h *UPFHandler) SettleUPFApplication(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)

	appID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UPF application ID"})
		return
	}

	existingApp, err := h.fetchUPFByID(appID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "UPF application not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load UPF application"})
		return
	}

	if existingApp.Status != "PENDING_UPF" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only PENDING_UPF applications can be settled"})
		return
	}

	var targetUPF string
	_ = h.DB.QueryRow("SELECT upf_number FROM bond_violators WHERE id = ?", existingApp.ViolatorID).Scan(&targetUPF)

	var req settleUPFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UPF settlement payload: " + err.Error()})
		return
	}

	settledDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.SettledDate))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid settled_date format (expected YYYY-MM-DD)"})
		return
	}

	actualAmt := services.Round2(req.ActualReceivedAmount)

	var cleanReceipt interface{}
	if req.ReceiptNumber != nil && strings.TrimSpace(*req.ReceiptNumber) != "" {
		cleanReceipt = strings.TrimSpace(h.Sanitizer.Sanitize(*req.ReceiptNumber))
	}

	var cleanRemarks interface{}
	if req.Remarks != nil && strings.TrimSpace(*req.Remarks) != "" {
		cleanRemarks = strings.TrimSpace(h.Sanitizer.Sanitize(*req.Remarks))
	}

	bal, err := services.ComputeBalancesAsAt(h.DB, existingApp.ViolatorID, settledDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute violator balances"})
		return
	}

	allocBond, allocOther, allocInt := services.AllocatePaymentPrincipalFirst(
		actualAmt, bal.BalanceBondValue, bal.BalanceOtherDues, bal.BalanceInterest,
	)

	tx, err := h.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to begin database transaction"})
		return
	}
	defer tx.Rollback()

	// Post actual received funds into the payments ledger as payment_type = 'UPF'
	payRes, err := tx.Exec(
		`INSERT INTO payments (
			violator_id, payment_year, payment_month, payment_date,
			receipt_number, payment_type, cheque_realised,
			total_amount, allocated_bond_value, allocated_other_dues,
			allocated_interest, remarks, created_by, updated_by
		) VALUES (?, ?, ?, ?, ?, 'UPF', TRUE, ?, ?, ?, ?, ?, ?, ?)`,
		existingApp.ViolatorID, settledDate.Year(), int(settledDate.Month()), settledDate.Format("2006-01-02"),
		cleanReceipt, actualAmt, allocBond, allocOther,
		allocInt, cleanRemarks, user.ID, user.ID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record UPF settlement payment"})
		return
	}

	paymentID64, _ := payRes.LastInsertId()
	paymentID := uint64(paymentID64)

	_, err = tx.Exec(
		`UPDATE upf_applications SET
			status = 'SETTLED_UPF',
			settled_date = ?,
			actual_received_amount = ?,
			receipt_number = ?,
			settlement_payment_id = ?,
			remarks = COALESCE(?, remarks),
			updated_by = ?
		 WHERE id = ?`,
		settledDate.Format("2006-01-02"), actualAmt, cleanReceipt, paymentID, cleanRemarks, user.ID, appID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update UPF application status"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit UPF settlement"})
		return
	}

	_ = services.RecalculateViolatorInterest(h.DB, existingApp.ViolatorID)

	settledApp, err := h.fetchUPFByID(appID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": appID, "status": "SETTLED_UPF", "settlement_payment_id": paymentID})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "SETTLE_UPF_APPLICATION",
		EntityType:       "UPF_APPLICATION",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Confirmed UPF settlement of Rs. %.2f on %s for UPF %s", actualAmt, settledDate.Format("2006-01-02"), targetUPF),
		OldValues:        existingApp,
		NewValues:        settledApp,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, settledApp)
}
