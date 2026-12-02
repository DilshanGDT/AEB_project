package handlers

import (
	"database/sql"
	"fmt"
	"math"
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

type PaymentHandler struct {
	DB        *sql.DB
	Sanitizer *bluemonday.Policy
}

func NewPaymentHandler(db *sql.DB) *PaymentHandler {
	return &PaymentHandler{
		DB:        db,
		Sanitizer: bluemonday.StrictPolicy(),
	}
}

type paymentReceiptRequest struct {
	PaymentDate        string   `json:"payment_date" binding:"required"`
	ReceiptNumber      *string  `json:"receipt_number"`
	ReceiptType        *string  `json:"receipt_type"`
	PaymentType        string   `json:"payment_type" binding:"required"`
	ChequeNumber       *string  `json:"cheque_number"`
	ChequeRealised     *bool    `json:"cheque_realised"`
	AccountCode        *string  `json:"account_code"`
	TotalAmount        float64  `json:"total_amount" binding:"gt=0"`
	AllocatedBondValue *float64 `json:"allocated_bond_value"`
	AllocatedOtherDues *float64 `json:"allocated_other_dues"`
	AllocatedInterest  *float64 `json:"allocated_interest"`
	Remarks            *string  `json:"remarks"`
}

func (h *PaymentHandler) cleanOptText(val *string) interface{} {
	if val == nil {
		return nil
	}
	cleaned := strings.TrimSpace(h.Sanitizer.Sanitize(*val))
	if cleaned == "" {
		return nil
	}
	return cleaned
}

func normalizePaymentType(raw string) (string, error) {
	pt := strings.ToUpper(strings.TrimSpace(raw))
	switch pt {
	case "DIRECT", "SALARY", "UPF", "GRATUITY":
		return pt, nil
	default:
		return "", fmt.Errorf("payment_type must be DIRECT, SALARY, UPF, or GRATUITY")
	}
}

func (h *PaymentHandler) fetchReceiptByID(paymentID uint64) (models.PaymentReceipt, error) {
	var p models.PaymentReceipt
	var recNo, recType, chqNo, accCode, rem sql.NullString

	err := h.DB.QueryRow(
		`SELECT id, violator_id, payment_year, payment_month, DATE_FORMAT(payment_date, '%Y-%m-%d'),
		        receipt_number, receipt_type, payment_type, cheque_number, cheque_realised,
		        account_code, total_amount, allocated_bond_value, allocated_other_dues,
		        allocated_interest, remarks, created_at
		 FROM payments WHERE id = ?`,
		paymentID,
	).Scan(
		&p.ID, &p.ViolatorID, &p.PaymentYear, &p.PaymentMonth, &p.PaymentDate,
		&recNo, &recType, &p.PaymentType, &chqNo, &p.ChequeRealised,
		&accCode, &p.TotalAmount, &p.AllocatedBondValue, &p.AllocatedOtherDues,
		&p.AllocatedInterest, &rem, &p.CreatedAt,
	)
	if err != nil {
		return p, err
	}

	if recNo.Valid {
		p.ReceiptNumber = &recNo.String
	}
	if recType.Valid {
		p.ReceiptType = &recType.String
	}
	if chqNo.Valid {
		p.ChequeNumber = &chqNo.String
	}
	if accCode.Valid {
		p.AccountCode = &accCode.String
	}
	if rem.Valid {
		p.Remarks = &rem.String
	}
	return p, nil
}

// GetPayments handles GET /api/violators/:upfNumber/payments?year=YYYY
func (h *PaymentHandler) GetPayments(c *gin.Context) {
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

	selectedYear := time.Now().Year()
	if yrStr := strings.TrimSpace(c.Query("year")); yrStr != "" {
		parsedYr, err := strconv.Atoi(yrStr)
		if err != nil || parsedYr < 1990 || parsedYr > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid year query parameter"})
			return
		}
		selectedYear = parsedYr
	}

	rows, err := h.DB.Query(
		`SELECT id, violator_id, payment_year, payment_month, DATE_FORMAT(payment_date, '%Y-%m-%d'),
		        receipt_number, receipt_type, payment_type, cheque_number, cheque_realised,
		        account_code, total_amount, allocated_bond_value, allocated_other_dues,
		        allocated_interest, remarks, created_at
		 FROM payments
		 WHERE violator_id = ? AND payment_year = ?
		 ORDER BY payment_date ASC, id ASC`,
		violatorID, selectedYear,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load payment receipts"})
		return
	}
	defer rows.Close()

	monthlyTotals := make(map[string]float64, 12)
	for m := 1; m <= 12; m++ {
		monthlyTotals[strconv.Itoa(m)] = 0.0
	}

	receipts := make([]models.PaymentReceipt, 0)
	yearlyTotal := 0.0

	for rows.Next() {
		var p models.PaymentReceipt
		var recNo, recType, chqNo, accCode, rem sql.NullString
		if err := rows.Scan(
			&p.ID, &p.ViolatorID, &p.PaymentYear, &p.PaymentMonth, &p.PaymentDate,
			&recNo, &recType, &p.PaymentType, &chqNo, &p.ChequeRealised,
			&accCode, &p.TotalAmount, &p.AllocatedBondValue, &p.AllocatedOtherDues,
			&p.AllocatedInterest, &rem, &p.CreatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse payment receipt"})
			return
		}
		if recNo.Valid {
			p.ReceiptNumber = &recNo.String
		}
		if recType.Valid {
			p.ReceiptType = &recType.String
		}
		if chqNo.Valid {
			p.ChequeNumber = &chqNo.String
		}
		if accCode.Valid {
			p.AccountCode = &accCode.String
		}
		if rem.Valid {
			p.Remarks = &rem.String
		}

		if p.ChequeRealised {
			key := strconv.Itoa(p.PaymentMonth)
			monthlyTotals[key] = services.Round2(monthlyTotals[key] + p.TotalAmount)
			yearlyTotal = services.Round2(yearlyTotal + p.TotalAmount)
		}

		receipts = append(receipts, p)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading payment receipts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"year":           selectedYear,
		"monthly_totals": monthlyTotals,
		"yearly_total":   yearlyTotal,
		"receipts":       receipts,
	})
}

func resolveAllocations(req paymentReceiptRequest, bal models.ComputedBalances) (float64, float64, float64, error) {
	totalAmt := services.Round2(req.TotalAmount)

	hasManual := req.AllocatedBondValue != nil || req.AllocatedOtherDues != nil || req.AllocatedInterest != nil
	if !hasManual {
		b, o, i := services.AllocatePaymentPrincipalFirst(totalAmt, bal.BalanceBondValue, bal.BalanceOtherDues, bal.BalanceInterest)
		return b, o, i, nil
	}

	var b, o, i float64
	if req.AllocatedBondValue != nil {
		b = services.Round2(*req.AllocatedBondValue)
	}
	if req.AllocatedOtherDues != nil {
		o = services.Round2(*req.AllocatedOtherDues)
	}
	if req.AllocatedInterest != nil {
		i = services.Round2(*req.AllocatedInterest)
	}

	if b < 0 || o < 0 || i < 0 {
		return 0, 0, 0, fmt.Errorf("allocated amounts cannot be negative")
	}
	if math.Abs(services.Round2(b+o+i)-totalAmt) > 0.009 {
		return 0, 0, 0, fmt.Errorf("allocated_bond_value + allocated_other_dues + allocated_interest must equal total_amount")
	}

	return b, o, i, nil
}

// CreatePayment handles POST /api/violators/:upfNumber/payments
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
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

	var req paymentReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment receipt payload: " + err.Error()})
		return
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PaymentDate))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment_date format (expected YYYY-MM-DD)"})
		return
	}

	payType, err := normalizePaymentType(req.PaymentType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	realised := true
	if req.ChequeRealised != nil {
		realised = *req.ChequeRealised
	}

	bal, err := services.ComputeBalancesAsAt(h.DB, violatorID, payDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute violator balances"})
		return
	}

	allocBond, allocOther, allocInt, err := resolveAllocations(req, bal)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payYear := payDate.Year()
	payMonth := int(payDate.Month())
	totalAmt := services.Round2(req.TotalAmount)

	res, err := h.DB.Exec(
		`INSERT INTO payments (
			violator_id, payment_year, payment_month, payment_date,
			receipt_number, receipt_type, payment_type, cheque_number, cheque_realised,
			account_code, total_amount, allocated_bond_value, allocated_other_dues,
			allocated_interest, remarks, created_by, updated_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		violatorID, payYear, payMonth, payDate.Format("2006-01-02"),
		h.cleanOptText(req.ReceiptNumber), h.cleanOptText(req.ReceiptType), payType,
		h.cleanOptText(req.ChequeNumber), realised, h.cleanOptText(req.AccountCode),
		totalAmt, allocBond, allocOther, allocInt,
		h.cleanOptText(req.Remarks), user.ID, user.ID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save payment receipt"})
		return
	}

	newID64, _ := res.LastInsertId()
	newID := uint64(newID64)

	if realised && existingActivity == "NON_PAYING" {
		_, _ = h.DB.Exec("UPDATE bond_violators SET payment_activity = 'ACTIVE_PAYER', updated_by = ? WHERE id = ?", user.ID, violatorID)
	}

	_ = services.RecalculateViolatorInterest(h.DB, violatorID)

	createdReceipt, err := h.fetchReceiptByID(newID)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"id": newID, "total_amount": totalAmt})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "CREATE_PAYMENT",
		EntityType:       "PAYMENT",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Recorded %s receipt (Rs. %.2f) on %s for UPF %s", payType, totalAmt, payDate.Format("2006-01-02"), targetUPF),
		NewValues:        createdReceipt,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusCreated, createdReceipt)
}

// UpdatePayment handles PUT /api/violators/:upfNumber/payments/:paymentId
func (h *PaymentHandler) UpdatePayment(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	paymentID, err := strconv.ParseUint(c.Param("paymentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}

	var violatorID uint64
	if err := h.DB.QueryRow("SELECT id FROM bond_violators WHERE upf_number = ?", targetUPF).Scan(&violatorID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look up bond violator"})
		return
	}

	oldReceipt, err := h.fetchReceiptByID(paymentID)
	if err != nil || oldReceipt.ViolatorID != violatorID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment receipt not found for this violator"})
		return
	}

	var req paymentReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment receipt payload: " + err.Error()})
		return
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PaymentDate))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment_date format (expected YYYY-MM-DD)"})
		return
	}

	payType, err := normalizePaymentType(req.PaymentType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	realised := oldReceipt.ChequeRealised
	if req.ChequeRealised != nil {
		realised = *req.ChequeRealised
	}

	bal, err := services.ComputeBalancesAsAt(h.DB, violatorID, payDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute balances"})
		return
	}
	if oldReceipt.ChequeRealised {
		bal.BalanceBondValue = services.Round2(bal.BalanceBondValue + oldReceipt.AllocatedBondValue)
		bal.BalanceOtherDues = services.Round2(bal.BalanceOtherDues + oldReceipt.AllocatedOtherDues)
		bal.BalanceInterest = services.Round2(bal.BalanceInterest + oldReceipt.AllocatedInterest)
	}

	allocBond, allocOther, allocInt, err := resolveAllocations(req, bal)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payYear := payDate.Year()
	payMonth := int(payDate.Month())
	totalAmt := services.Round2(req.TotalAmount)

	_, err = h.DB.Exec(
		`UPDATE payments SET
			payment_year = ?, payment_month = ?, payment_date = ?,
			receipt_number = ?, receipt_type = ?, payment_type = ?, cheque_number = ?, cheque_realised = ?,
			account_code = ?, total_amount = ?, allocated_bond_value = ?, allocated_other_dues = ?,
			allocated_interest = ?, remarks = ?, updated_by = ?
		 WHERE id = ? AND violator_id = ?`,
		payYear, payMonth, payDate.Format("2006-01-02"),
		h.cleanOptText(req.ReceiptNumber), h.cleanOptText(req.ReceiptType), payType,
		h.cleanOptText(req.ChequeNumber), realised, h.cleanOptText(req.AccountCode),
		totalAmt, allocBond, allocOther, allocInt,
		h.cleanOptText(req.Remarks), user.ID, paymentID, violatorID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update payment receipt"})
		return
	}

	_ = services.RecalculateViolatorInterest(h.DB, violatorID)

	updatedReceipt, err := h.fetchReceiptByID(paymentID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "Payment receipt updated"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "UPDATE_PAYMENT",
		EntityType:       "PAYMENT",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Updated payment receipt #%d (Rs. %.2f) for UPF %s", paymentID, totalAmt, targetUPF),
		OldValues:        oldReceipt,
		NewValues:        updatedReceipt,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, updatedReceipt)
}

// DeletePayment handles DELETE /api/violators/:upfNumber/payments/:paymentId
func (h *PaymentHandler) DeletePayment(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	paymentID, err := strconv.ParseUint(c.Param("paymentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}

	var violatorID uint64
	if err := h.DB.QueryRow("SELECT id FROM bond_violators WHERE upf_number = ?", targetUPF).Scan(&violatorID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look up bond violator"})
		return
	}

	oldReceipt, err := h.fetchReceiptByID(paymentID)
	if err != nil || oldReceipt.ViolatorID != violatorID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment receipt not found for this violator"})
		return
	}

	if _, err := h.DB.Exec("DELETE FROM payments WHERE id = ? AND violator_id = ?", paymentID, violatorID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete payment receipt"})
		return
	}

	_ = services.RecalculateViolatorInterest(h.DB, violatorID)

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "DELETE_PAYMENT",
		EntityType:       "PAYMENT",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Deleted payment receipt #%d (Rs. %.2f) for UPF %s", paymentID, oldReceipt.TotalAmount, targetUPF),
		OldValues:        oldReceipt,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "Payment receipt deleted successfully"})
}
