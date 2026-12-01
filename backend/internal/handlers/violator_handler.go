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

type ViolatorHandler struct {
	DB        *sql.DB
	Sanitizer *bluemonday.Policy
}

func NewViolatorHandler(db *sql.DB) *ViolatorHandler {
	return &ViolatorHandler{
		DB:        db,
		Sanitizer: bluemonday.StrictPolicy(),
	}
}

type violatorRequest struct {
	UPFNumber               string          `json:"upf_number" binding:"required"`
	ViolatorGroup           string          `json:"violator_group"`
	PaymentActivity         string          `json:"payment_activity"`
	StatusCode              int             `json:"status_code"`
	ActionCategory          string          `json:"action_category"`
	Title                   string          `json:"title" binding:"required"`
	Initials                string          `json:"initials" binding:"required"`
	LastName                string          `json:"last_name" binding:"required"`
	NICNumber               *string         `json:"nic_number"`
	PermanentAddress        *string         `json:"permanent_address"`
	Designation             string          `json:"designation" binding:"required"`
	Department              string          `json:"department" binding:"required"`
	Faculty                 string          `json:"faculty" binding:"required"`
	FirstAppointmentDate    *string         `json:"first_appointment_date"`
	AgreementDate           *string         `json:"agreement_date"`
	BondedPeriodStart       *string         `json:"bonded_period_start"`
	BondedPeriodEnd         *string         `json:"bonded_period_end"`
	StudyType               *string         `json:"study_type"`
	StudyCountryInstitute   *string         `json:"study_country_institute"`
	ReturnedAssumedDuty     *bool           `json:"returned_assumed_duty"`
	VOPDate                 *string         `json:"vop_date"`
	NatureOfDefault         *int            `json:"nature_of_default"`
	InitialBondValue        float64         `json:"initial_bond_value" binding:"gte=0"`
	BondValueEffectiveDate  *string         `json:"bond_value_effective_date"`
	BondValueAdjustment     float64         `json:"bond_value_adjustment"`
	BondRevisionRemarks     *string         `json:"bond_revision_remarks"`
	OtherDues               float64         `json:"other_dues" binding:"gte=0"`
	UPFBalance              *float64        `json:"upf_balance"`
	UPFBalanceAsAtDate      *string         `json:"upf_balance_as_at_date"`
	GratuityEntitlement     string          `json:"gratuity_entitlement"`
	EstimatedGratuityAmount float64         `json:"estimated_gratuity_amount" binding:"gte=0"`
	OtherRecoveryConsent    *string         `json:"other_recovery_consent"`
	InterestFrozen          bool            `json:"interest_frozen"`
	InterestFreezeReason    string          `json:"interest_freeze_reason"`
	GracePeriodEndDate      *string         `json:"grace_period_end_date"`
	InterestFreezeRemarks   *string         `json:"interest_freeze_remarks"`
	LegalActionTaken        bool            `json:"legal_action_taken"`
	CurrentActionPosition   *string         `json:"current_action_position"`
	Remarks                 *string         `json:"remarks"`
	Sureties                []models.Surety `json:"sureties"`
}

func (h *ViolatorHandler) cleanOptStr(val *string) interface{} {
	if val == nil {
		return nil
	}
	cleaned := strings.TrimSpace(h.Sanitizer.Sanitize(*val))
	if cleaned == "" {
		return nil
	}
	return cleaned
}

func parseOptDateStr(val *string) (interface{}, error) {
	if val == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil, nil
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return nil, fmt.Errorf("invalid date format '%s' (expected YYYY-MM-DD)", trimmed)
	}
	return trimmed, nil
}

func parseAsAtParam(raw string) time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		if parsed, err := time.Parse("2006-01-02", trimmed); err == nil {
			return parsed
		}
	}
	return time.Now()
}

func validateViolatorPayload(req *violatorRequest) error {
	if req.ViolatorGroup == "" {
		req.ViolatorGroup = "ACTIVE"
	}
	if req.ViolatorGroup != "ACTIVE" && req.ViolatorGroup != "OLD" {
		return fmt.Errorf("violator_group must be ACTIVE or OLD")
	}

	if req.PaymentActivity == "" {
		req.PaymentActivity = "NON_PAYING"
	}
	if req.PaymentActivity != "ACTIVE_PAYER" && req.PaymentActivity != "NON_PAYING" {
		return fmt.Errorf("payment_activity must be ACTIVE_PAYER or NON_PAYING")
	}

	if req.StatusCode == 0 {
		req.StatusCode = 6
	}
	if req.StatusCode < 1 || req.StatusCode > 7 {
		return fmt.Errorf("status_code must be between 1 and 7")
	}

	if req.ActionCategory == "" {
		req.ActionCategory = "03"
	}
	validCats := map[string]bool{"01": true, "02": true, "03": true, "04": true, "05": true, "06": true, "07": true}
	if !validCats[req.ActionCategory] {
		return fmt.Errorf("action_category must be 01 through 07")
	}

	if req.StudyType != nil && strings.TrimSpace(*req.StudyType) != "" {
		st := strings.ToUpper(strings.TrimSpace(*req.StudyType))
		if st != "LOCAL" && st != "FOREIGN" {
			return fmt.Errorf("study_type must be LOCAL or FOREIGN")
		}
		req.StudyType = &st
	}

	if req.NatureOfDefault != nil && (*req.NatureOfDefault < 1 || *req.NatureOfDefault > 3) {
		return fmt.Errorf("nature_of_default must be 1, 2, or 3")
	}

	if req.GratuityEntitlement == "" {
		req.GratuityEntitlement = "UNKNOWN"
	}
	if req.GratuityEntitlement != "ENTITLED" && req.GratuityEntitlement != "NOT_ENTITLED" && req.GratuityEntitlement != "UNKNOWN" {
		return fmt.Errorf("gratuity_entitlement must be ENTITLED, NOT_ENTITLED, or UNKNOWN")
	}

	if req.InterestFreezeReason == "" {
		req.InterestFreezeReason = "NONE"
	}
	validReasons := map[string]bool{
		"NONE": true, "PRIOR_AGREED_PLAN": true, "LEGAL_ACTION": true,
		"SALARY_DEDUCTION": true, "GRACE_PERIOD": true, "MANUAL_OVERRIDE": true,
	}
	if !validReasons[req.InterestFreezeReason] {
		return fmt.Errorf("invalid interest_freeze_reason")
	}

	// Automatically enforce interest freeze rules for statuses 3 and 7
	if req.StatusCode == 3 {
		req.InterestFrozen = true
		req.InterestFreezeReason = "LEGAL_ACTION"
		req.LegalActionTaken = true
	} else if req.StatusCode == 7 {
		req.InterestFrozen = true
		req.InterestFreezeReason = "SALARY_DEDUCTION"
	}

	if len(req.Sureties) > 3 {
		return fmt.Errorf("a maximum of 3 sureties can be registered per violator")
	}

	return nil
}

func scanBondViolatorRow(scanner interface {
	Scan(dest ...interface{}) error
}) (models.BondViolator, error) {
	var v models.BondViolator
	var nic, permAddr, firstAppt, agreeDate, bondStart, bondEnd sql.NullString
	var studyType, studyInst, vopDate, bondEffDate, bondRevRem sql.NullString
	var upfAsAt, graceEnd, freezeRem, curPos, remarks, transOld sql.NullString
	var retDuty sql.NullBool
	var natDefault sql.NullInt64
	var upfBal sql.NullFloat64

	err := scanner.Scan(
		&v.ID, &v.UPFNumber, &v.ViolatorGroup, &v.PaymentActivity, &v.StatusCode, &v.ActionCategory,
		&v.Title, &v.Initials, &v.LastName, &nic, &permAddr,
		&v.Designation, &v.Department, &v.Faculty, &firstAppt, &agreeDate, &bondStart, &bondEnd,
		&studyType, &studyInst, &retDuty, &vopDate, &natDefault,
		&v.InitialBondValue, &bondEffDate, &v.BondValueAdjustment, &bondRevRem, &v.OtherDues,
		&upfBal, &upfAsAt, &v.GratuityEntitlement, &v.EstimatedGratuityAmount, &remarks,
		&v.InterestFrozen, &v.InterestFreezeReason, &graceEnd, &freezeRem,
		&v.LegalActionTaken, &curPos, &transOld, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return v, err
	}

	if nic.Valid {
		v.NICNumber = &nic.String
	}
	if permAddr.Valid {
		v.PermanentAddress = &permAddr.String
	}
	if firstAppt.Valid {
		v.FirstAppointmentDate = &firstAppt.String
	}
	if agreeDate.Valid {
		v.AgreementDate = &agreeDate.String
	}
	if bondStart.Valid {
		v.BondedPeriodStart = &bondStart.String
	}
	if bondEnd.Valid {
		v.BondedPeriodEnd = &bondEnd.String
	}
	if studyType.Valid {
		v.StudyType = &studyType.String
	}
	if studyInst.Valid {
		v.StudyCountryInstitute = &studyInst.String
	}
	if retDuty.Valid {
		val := retDuty.Bool
		v.ReturnedAssumedDuty = &val
	}
	if vopDate.Valid {
		v.VOPDate = &vopDate.String
	}
	if natDefault.Valid {
		val := int(natDefault.Int64)
		v.NatureOfDefault = &val
	}
	if bondEffDate.Valid {
		v.BondValueEffectiveDate = &bondEffDate.String
	}
	if bondRevRem.Valid {
		v.BondRevisionRemarks = &bondRevRem.String
	}
	if upfBal.Valid {
		val := upfBal.Float64
		v.UPFBalance = &val
	}
	if upfAsAt.Valid {
		v.UPFBalanceAsAtDate = &upfAsAt.String
	}
	if graceEnd.Valid {
		v.GracePeriodEndDate = &graceEnd.String
	}
	if freezeRem.Valid {
		v.InterestFreezeRemarks = &freezeRem.String
	}
	if curPos.Valid {
		v.CurrentActionPosition = &curPos.String
	}
	if remarks.Valid {
		v.Remarks = &remarks.String
	}
	if transOld.Valid {
		v.TransferredToOldAt = &transOld.String
	}
	v.Sureties = make([]models.Surety, 0)

	return v, nil
}

const violatorSelectColumns = `
	SELECT id, upf_number, violator_group, payment_activity, status_code, action_category,
	       title, initials, last_name, nic_number, permanent_address,
	       designation, department, faculty,
	       DATE_FORMAT(first_appointment_date, '%Y-%m-%d'),
	       DATE_FORMAT(agreement_date, '%Y-%m-%d'),
	       DATE_FORMAT(bonded_period_start, '%Y-%m-%d'),
	       DATE_FORMAT(bonded_period_end, '%Y-%m-%d'),
	       study_type, study_country_institute, returned_assumed_duty,
	       DATE_FORMAT(vop_date, '%Y-%m-%d'),
	       nature_of_default, initial_bond_value,
	       DATE_FORMAT(bond_value_effective_date, '%Y-%m-%d'),
	       bond_value_adjustment, bond_revision_remarks, other_dues,
	       upf_balance,
	       DATE_FORMAT(upf_balance_as_at_date, '%Y-%m-%d'),
	       gratuity_entitlement, estimated_gratuity_amount, remarks,
	       interest_frozen, interest_freeze_reason,
	       DATE_FORMAT(grace_period_end_date, '%Y-%m-%d'),
	       interest_freeze_remarks, legal_action_taken, current_action_position,
	       DATE_FORMAT(transferred_to_old_at, '%Y-%m-%d'),
	       created_at, updated_at
	FROM bond_violators`

func (h *ViolatorHandler) loadSureties(violatorID uint64) ([]models.Surety, error) {
	rows, err := h.DB.Query(
		`SELECT id, violator_id, surety_order, full_name, address
		 FROM violator_sureties WHERE violator_id = ? ORDER BY surety_order ASC`,
		violatorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Surety, 0)
	for rows.Next() {
		var s models.Surety
		if err := rows.Scan(&s.ID, &s.ViolatorID, &s.SuretyOrder, &s.FullName, &s.Address); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

// ListViolators handles GET /api/violators with column-header dropdown filters
func (h *ViolatorHandler) ListViolators(c *gin.Context) {
	asAtDate := parseAsAtParam(c.Query("as_at"))

	whereClauses := make([]string, 0)
	args := make([]interface{}, 0)

	if search := strings.TrimSpace(c.Query("search")); search != "" {
		like := "%" + search + "%"
		whereClauses = append(whereClauses, "(upf_number LIKE ? OR last_name LIKE ? OR initials LIKE ?)")
		args = append(args, like, like, like)
	}
	if act := strings.TrimSpace(c.Query("payment_activity")); act != "" {
		whereClauses = append(whereClauses, "payment_activity = ?")
		args = append(args, act)
	}
	if cohort := strings.TrimSpace(c.Query("cohort")); cohort != "" {
		whereClauses = append(whereClauses, "violator_group = ?")
		args = append(args, cohort)
	}
	if desig := strings.TrimSpace(c.Query("designation")); desig != "" {
		whereClauses = append(whereClauses, "designation = ?")
		args = append(args, desig)
	}
	if dept := strings.TrimSpace(c.Query("department")); dept != "" {
		whereClauses = append(whereClauses, "department = ?")
		args = append(args, dept)
	}
	if fac := strings.TrimSpace(c.Query("faculty")); fac != "" {
		whereClauses = append(whereClauses, "faculty = ?")
		args = append(args, fac)
	}
	if vopYear := strings.TrimSpace(c.Query("vop_year")); vopYear != "" {
		if yr, err := strconv.Atoi(vopYear); err == nil {
			whereClauses = append(whereClauses, "YEAR(vop_date) = ?")
			args = append(args, yr)
		}
	}
	if vopFrom := strings.TrimSpace(c.Query("vop_from")); vopFrom != "" {
		whereClauses = append(whereClauses, "vop_date >= ?")
		args = append(args, vopFrom)
	}
	if vopTo := strings.TrimSpace(c.Query("vop_to")); vopTo != "" {
		whereClauses = append(whereClauses, "vop_date <= ?")
		args = append(args, vopTo)
	}
	if statusStr := strings.TrimSpace(c.Query("status_code")); statusStr != "" {
		if sc, err := strconv.Atoi(statusStr); err == nil && sc >= 1 && sc <= 7 {
			whereClauses = append(whereClauses, "status_code = ?")
			args = append(args, sc)
		}
	}

	query := violatorSelectColumns
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}
	query += " ORDER BY id ASC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bond violators"})
		return
	}
	defer rows.Close()

	violators := make([]models.BondViolator, 0)
	for rows.Next() {
		v, err := scanBondViolatorRow(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse bond violator record"})
			return
		}
		violators = append(violators, v)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading bond violator records"})
		return
	}

	settledFilter := strings.TrimSpace(c.Query("settled"))
	results := make([]models.BondViolatorSummary, 0, len(violators))

	for _, v := range violators {
		bal, err := services.ComputeBalancesAsAt(h.DB, v.ID, asAtDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute violator balances"})
			return
		}

		if settledFilter == "true" && !bal.IsFullySettled {
			continue
		}
		if settledFilter == "false" && bal.IsFullySettled {
			continue
		}

		var consent sql.NullString
		_ = h.DB.QueryRow("SELECT other_recovery_consent FROM bond_violators WHERE id = ?", v.ID).Scan(&consent)
		if consent.Valid {
			v.OtherRecoveryConsent = &consent.String
		}

		results = append(results, models.BondViolatorSummary{
			BondViolator:     v,
			ComputedBalances: bal,
		})
	}

	c.JSON(http.StatusOK, results)
}

// GetFilterOptions handles GET /api/violators/filter-options
func (h *ViolatorHandler) GetFilterOptions(c *gin.Context) {
	fetchDistinctStrings := func(col string) ([]string, error) {
		q := fmt.Sprintf("SELECT DISTINCT %s FROM bond_violators WHERE %s IS NOT NULL AND %s != '' ORDER BY %s ASC", col, col, col, col)
		rows, err := h.DB.Query(q)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		items := make([]string, 0)
		for rows.Next() {
			var val string
			if err := rows.Scan(&val); err != nil {
				return nil, err
			}
			items = append(items, val)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return items, nil
	}

	designations, err := fetchDistinctStrings("designation")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load designation filter options"})
		return
	}
	departments, err := fetchDistinctStrings("department")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load department filter options"})
		return
	}
	faculties, err := fetchDistinctStrings("faculty")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load faculty filter options"})
		return
	}

	yrRows, err := h.DB.Query("SELECT DISTINCT YEAR(vop_date) FROM bond_violators WHERE vop_date IS NOT NULL ORDER BY YEAR(vop_date) DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load VOP year filter options"})
		return
	}
	defer yrRows.Close()

	vopYears := make([]int, 0)
	for yrRows.Next() {
		var yr int
		if err := yrRows.Scan(&yr); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse VOP year"})
			return
		}
		vopYears = append(vopYears, yr)
	}
	if err := yrRows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading VOP years"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"designations": designations,
		"departments":  departments,
		"faculties":    faculties,
		"vop_years":    vopYears,
	})
}

func (h *ViolatorHandler) buildDetailByUPF(upfNumber string, asAtDate time.Time) (*models.BondViolatorDetail, error) {
	row := h.DB.QueryRow(violatorSelectColumns+" WHERE upf_number = ?", upfNumber)
	v, err := scanBondViolatorRow(row)
	if err != nil {
		return nil, err
	}

	var consent sql.NullString
	_ = h.DB.QueryRow("SELECT other_recovery_consent FROM bond_violators WHERE id = ?", v.ID).Scan(&consent)
	if consent.Valid {
		v.OtherRecoveryConsent = &consent.String
	}

	sureties, err := h.loadSureties(v.ID)
	if err != nil {
		return nil, err
	}
	v.Sureties = sureties

	bal, err := services.ComputeBalancesAsAt(h.DB, v.ID, asAtDate)
	if err != nil {
		return nil, err
	}

	// Load annual compound interest ledger
	intRows, err := h.DB.Query(
		`SELECT id, violator_id, interest_year, DATE_FORMAT(calculation_date, '%Y-%m-%d'),
		        opening_principal_base, pending_upf_deducted, prior_unpaid_interest,
		        applied_rate, interest_amount, is_frozen, freeze_reason, calculated_at
		 FROM annual_interest_ledgers
		 WHERE violator_id = ? ORDER BY interest_year ASC`,
		v.ID,
	)
	if err != nil {
		return nil, err
	}
	defer intRows.Close()

	interestLedger := make([]models.AnnualInterestLedger, 0)
	for intRows.Next() {
		var item models.AnnualInterestLedger
		var fReason sql.NullString
		if err := intRows.Scan(
			&item.ID, &item.ViolatorID, &item.InterestYear, &item.CalculationDate,
			&item.OpeningPrincipalBase, &item.PendingUPFDeducted, &item.PriorUnpaidInterest,
			&item.AppliedRate, &item.InterestAmount, &item.IsFrozen, &fReason, &item.CalculatedAt,
		); err != nil {
			return nil, err
		}
		if fReason.Valid {
			item.FreezeReason = &fReason.String
		}
		interestLedger = append(interestLedger, item)
	}
	if err := intRows.Err(); err != nil {
		return nil, err
	}

	// Load UPF applications
	upfRows, err := h.DB.Query(
		`SELECT id, violator_id, DATE_FORMAT(upf_submission_date, '%Y-%m-%d'),
		        effective_interest_year, pending_upf_amount, estimated_gratuity, status,
		        DATE_FORMAT(settled_date, '%Y-%m-%d'), actual_received_amount, receipt_number,
		        settlement_payment_id, remarks, created_at
		 FROM upf_applications
		 WHERE violator_id = ? ORDER BY upf_submission_date ASC, id ASC`,
		v.ID,
	)
	if err != nil {
		return nil, err
	}
	defer upfRows.Close()

	upfApps := make([]models.UpfApplication, 0)
	for upfRows.Next() {
		var app models.UpfApplication
		var sDate, recNo, rem sql.NullString
		var actAmt sql.NullFloat64
		var setPayID sql.NullInt64
		if err := upfRows.Scan(
			&app.ID, &app.ViolatorID, &app.UPFSubmissionDate,
			&app.EffectiveInterestYear, &app.PendingUPFAmount, &app.EstimatedGratuity, &app.Status,
			&sDate, &actAmt, &recNo, &setPayID, &rem, &app.CreatedAt,
		); err != nil {
			return nil, err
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
		upfApps = append(upfApps, app)
	}
	if err := upfRows.Err(); err != nil {
		return nil, err
	}

	// Load payment receipts
	payRows, err := h.DB.Query(
		`SELECT id, violator_id, payment_year, payment_month, DATE_FORMAT(payment_date, '%Y-%m-%d'),
		        receipt_number, receipt_type, payment_type, cheque_number, cheque_realised,
		        account_code, total_amount, allocated_bond_value, allocated_other_dues,
		        allocated_interest, remarks, created_at
		 FROM payments
		 WHERE violator_id = ? ORDER BY payment_date ASC, id ASC`,
		v.ID,
	)
	if err != nil {
		return nil, err
	}
	defer payRows.Close()

	payments := make([]models.PaymentReceipt, 0)
	for payRows.Next() {
		var p models.PaymentReceipt
		var recNo, recType, chqNo, accCode, rem sql.NullString
		if err := payRows.Scan(
			&p.ID, &p.ViolatorID, &p.PaymentYear, &p.PaymentMonth, &p.PaymentDate,
			&recNo, &recType, &p.PaymentType, &chqNo, &p.ChequeRealised,
			&accCode, &p.TotalAmount, &p.AllocatedBondValue, &p.AllocatedOtherDues,
			&p.AllocatedInterest, &rem, &p.CreatedAt,
		); err != nil {
			return nil, err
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
		payments = append(payments, p)
	}
	if err := payRows.Err(); err != nil {
		return nil, err
	}

	return &models.BondViolatorDetail{
		BondViolatorSummary: models.BondViolatorSummary{
			BondViolator:     v,
			ComputedBalances: bal,
		},
		InterestLedger:  interestLedger,
		UPFApplications: upfApps,
		Payments:        payments,
	}, nil
}

// GetViolator handles GET /api/violators/:upfNumber
func (h *ViolatorHandler) GetViolator(c *gin.Context) {
	upfNumber := strings.TrimSpace(c.Param("upfNumber"))
	asAtDate := parseAsAtParam(c.Query("as_at"))

	detail, err := h.buildDetailByUPF(upfNumber, asAtDate)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load bond violator details"})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// CreateViolator handles POST /api/violators
func (h *ViolatorHandler) CreateViolator(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)

	var req violatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bond violator payload: " + err.Error()})
		return
	}

	req.UPFNumber = strings.TrimSpace(h.Sanitizer.Sanitize(req.UPFNumber))
	req.Title = strings.TrimSpace(h.Sanitizer.Sanitize(req.Title))
	req.Initials = strings.TrimSpace(h.Sanitizer.Sanitize(req.Initials))
	req.LastName = strings.TrimSpace(h.Sanitizer.Sanitize(req.LastName))
	req.Designation = strings.TrimSpace(h.Sanitizer.Sanitize(req.Designation))
	req.Department = strings.TrimSpace(h.Sanitizer.Sanitize(req.Department))
	req.Faculty = strings.TrimSpace(h.Sanitizer.Sanitize(req.Faculty))

	if req.UPFNumber == "" || req.LastName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UPF Number and Last Name are required"})
		return
	}

	if err := validateViolatorPayload(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	firstAppt, err := parseOptDateStr(req.FirstAppointmentDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agreeDate, err := parseOptDateStr(req.AgreementDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondStart, err := parseOptDateStr(req.BondedPeriodStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondEnd, err := parseOptDateStr(req.BondedPeriodEnd)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	vopDate, err := parseOptDateStr(req.VOPDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondEffDate, err := parseOptDateStr(req.BondValueEffectiveDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	upfAsAt, err := parseOptDateStr(req.UPFBalanceAsAtDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	graceEnd, err := parseOptDateStr(req.GracePeriodEndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to begin database transaction"})
		return
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO bond_violators (
			upf_number, violator_group, payment_activity, status_code, action_category,
			title, initials, last_name, nic_number, permanent_address,
			designation, department, faculty, first_appointment_date, agreement_date,
			bonded_period_start, bonded_period_end, study_type, study_country_institute,
			returned_assumed_duty, vop_date, nature_of_default, initial_bond_value,
			bond_value_effective_date, bond_value_adjustment, bond_revision_remarks, other_dues,
			upf_balance, upf_balance_as_at_date, gratuity_entitlement, estimated_gratuity_amount,
			other_recovery_consent, interest_frozen, interest_freeze_reason, grace_period_end_date,
			interest_freeze_remarks, legal_action_taken, current_action_position, remarks,
			created_by, updated_by
		) VALUES (
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?
		)`,
		req.UPFNumber, req.ViolatorGroup, req.PaymentActivity, req.StatusCode, req.ActionCategory,
		req.Title, req.Initials, req.LastName, h.cleanOptStr(req.NICNumber), h.cleanOptStr(req.PermanentAddress),
		req.Designation, req.Department, req.Faculty, firstAppt, agreeDate,
		bondStart, bondEnd, req.StudyType, h.cleanOptStr(req.StudyCountryInstitute),
		req.ReturnedAssumedDuty, vopDate, req.NatureOfDefault, req.InitialBondValue,
		bondEffDate, req.BondValueAdjustment, h.cleanOptStr(req.BondRevisionRemarks), req.OtherDues,
		req.UPFBalance, upfAsAt, req.GratuityEntitlement, req.EstimatedGratuityAmount,
		h.cleanOptStr(req.OtherRecoveryConsent), req.InterestFrozen, req.InterestFreezeReason, graceEnd,
		h.cleanOptStr(req.InterestFreezeRemarks), req.LegalActionTaken, h.cleanOptStr(req.CurrentActionPosition), h.cleanOptStr(req.Remarks),
		user.ID, user.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("UPF Number '%s' is already registered", req.UPFNumber)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register bond violator"})
		return
	}

	violatorID64, _ := res.LastInsertId()
	violatorID := uint64(violatorID64)

	for idx, s := range req.Sureties {
		sName := strings.TrimSpace(h.Sanitizer.Sanitize(s.FullName))
		sAddr := strings.TrimSpace(h.Sanitizer.Sanitize(s.Address))
		if sName == "" && sAddr == "" {
			continue
		}
		order := s.SuretyOrder
		if order < 1 || order > 3 {
			order = idx + 1
		}
		if _, err := tx.Exec(
			"INSERT INTO violator_sureties (violator_id, surety_order, full_name, address) VALUES (?, ?, ?, ?)",
			violatorID, order, sName, sAddr,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save violator surety"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit bond violator registration"})
		return
	}

	_ = services.RecalculateViolatorInterest(h.DB, violatorID)

	detail, err := h.buildDetailByUPF(req.UPFNumber, time.Now())
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"id": violatorID, "upf_number": req.UPFNumber})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "CREATE_VIOLATOR",
		EntityType:       "BOND_VIOLATOR",
		EntityIdentifier: req.UPFNumber,
		Description:      fmt.Sprintf("Registered bond violator %s %s %s (UPF: %s)", req.Title, req.Initials, req.LastName, req.UPFNumber),
		NewValues:        detail.BondViolator,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusCreated, detail)
}

// UpdateViolator handles PUT /api/violators/:upfNumber
func (h *ViolatorHandler) UpdateViolator(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	oldDetail, err := h.buildDetailByUPF(targetUPF, time.Now())
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load existing bond violator"})
		return
	}

	var req violatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid update payload: " + err.Error()})
		return
	}

	req.UPFNumber = strings.TrimSpace(h.Sanitizer.Sanitize(req.UPFNumber))
	if req.UPFNumber == "" {
		req.UPFNumber = targetUPF
	}
	req.Title = strings.TrimSpace(h.Sanitizer.Sanitize(req.Title))
	req.Initials = strings.TrimSpace(h.Sanitizer.Sanitize(req.Initials))
	req.LastName = strings.TrimSpace(h.Sanitizer.Sanitize(req.LastName))
	req.Designation = strings.TrimSpace(h.Sanitizer.Sanitize(req.Designation))
	req.Department = strings.TrimSpace(h.Sanitizer.Sanitize(req.Department))
	req.Faculty = strings.TrimSpace(h.Sanitizer.Sanitize(req.Faculty))

	if err := validateViolatorPayload(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	firstAppt, err := parseOptDateStr(req.FirstAppointmentDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agreeDate, err := parseOptDateStr(req.AgreementDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondStart, err := parseOptDateStr(req.BondedPeriodStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondEnd, err := parseOptDateStr(req.BondedPeriodEnd)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	vopDate, err := parseOptDateStr(req.VOPDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bondEffDate, err := parseOptDateStr(req.BondValueEffectiveDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	upfAsAt, err := parseOptDateStr(req.UPFBalanceAsAtDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	graceEnd, err := parseOptDateStr(req.GracePeriodEndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to begin database transaction"})
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`UPDATE bond_violators SET
			upf_number = ?, violator_group = ?, payment_activity = ?, status_code = ?, action_category = ?,
			title = ?, initials = ?, last_name = ?, nic_number = ?, permanent_address = ?,
			designation = ?, department = ?, faculty = ?, first_appointment_date = ?, agreement_date = ?,
			bonded_period_start = ?, bonded_period_end = ?, study_type = ?, study_country_institute = ?,
			returned_assumed_duty = ?, vop_date = ?, nature_of_default = ?, initial_bond_value = ?,
			bond_value_effective_date = ?, bond_value_adjustment = ?, bond_revision_remarks = ?, other_dues = ?,
			upf_balance = ?, upf_balance_as_at_date = ?, gratuity_entitlement = ?, estimated_gratuity_amount = ?,
			other_recovery_consent = ?, interest_frozen = ?, interest_freeze_reason = ?, grace_period_end_date = ?,
			interest_freeze_remarks = ?, legal_action_taken = ?, current_action_position = ?, remarks = ?,
			updated_by = ?
		 WHERE id = ?`,
		req.UPFNumber, req.ViolatorGroup, req.PaymentActivity, req.StatusCode, req.ActionCategory,
		req.Title, req.Initials, req.LastName, h.cleanOptStr(req.NICNumber), h.cleanOptStr(req.PermanentAddress),
		req.Designation, req.Department, req.Faculty, firstAppt, agreeDate,
		bondStart, bondEnd, req.StudyType, h.cleanOptStr(req.StudyCountryInstitute),
		req.ReturnedAssumedDuty, vopDate, req.NatureOfDefault, req.InitialBondValue,
		bondEffDate, req.BondValueAdjustment, h.cleanOptStr(req.BondRevisionRemarks), req.OtherDues,
		req.UPFBalance, upfAsAt, req.GratuityEntitlement, req.EstimatedGratuityAmount,
		h.cleanOptStr(req.OtherRecoveryConsent), req.InterestFrozen, req.InterestFreezeReason, graceEnd,
		h.cleanOptStr(req.InterestFreezeRemarks), req.LegalActionTaken, h.cleanOptStr(req.CurrentActionPosition), h.cleanOptStr(req.Remarks),
		user.ID, oldDetail.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("UPF Number '%s' is already in use", req.UPFNumber)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update bond violator"})
		return
	}

	if req.Sureties != nil {
		if _, err := tx.Exec("DELETE FROM violator_sureties WHERE violator_id = ?", oldDetail.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update sureties"})
			return
		}
		for idx, s := range req.Sureties {
			sName := strings.TrimSpace(h.Sanitizer.Sanitize(s.FullName))
			sAddr := strings.TrimSpace(h.Sanitizer.Sanitize(s.Address))
			if sName == "" && sAddr == "" {
				continue
			}
			order := s.SuretyOrder
			if order < 1 || order > 3 {
				order = idx + 1
			}
			if _, err := tx.Exec(
				"INSERT INTO violator_sureties (violator_id, surety_order, full_name, address) VALUES (?, ?, ?, ?)",
				oldDetail.ID, order, sName, sAddr,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save updated surety"})
				return
			}
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit update"})
		return
	}

	_ = services.RecalculateViolatorInterest(h.DB, oldDetail.ID)

	updatedDetail, err := h.buildDetailByUPF(req.UPFNumber, time.Now())
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "Updated successfully"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "UPDATE_VIOLATOR",
		EntityType:       "BOND_VIOLATOR",
		EntityIdentifier: req.UPFNumber,
		Description:      fmt.Sprintf("Updated bond violator profile/status for UPF %s", req.UPFNumber),
		OldValues:        oldDetail.BondViolator,
		NewValues:        updatedDetail.BondViolator,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, updatedDetail)
}

// DeleteViolator handles DELETE /api/violators/:upfNumber
func (h *ViolatorHandler) DeleteViolator(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	oldDetail, err := h.buildDetailByUPF(targetUPF, time.Now())
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to locate bond violator"})
		return
	}

	if _, err := h.DB.Exec("DELETE FROM bond_violators WHERE id = ?", oldDetail.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete bond violator"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "DELETE_VIOLATOR",
		EntityType:       "BOND_VIOLATOR",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Deleted bond violator record %s %s %s (UPF: %s)", oldDetail.Title, oldDetail.Initials, oldDetail.LastName, targetUPF),
		OldValues:        oldDetail.BondViolator,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "Bond violator deleted successfully"})
}

type transferCohortRequest struct {
	TransferredDate string `json:"transferred_date"`
	Remarks         string `json:"remarks"`
}

// TransferToOld handles POST /api/violators/:upfNumber/transfer-to-old
func (h *ViolatorHandler) TransferToOld(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	targetUPF := strings.TrimSpace(c.Param("upfNumber"))

	var violatorID uint64
	var existingGroup string
	var existingRemarks sql.NullString
	err := h.DB.QueryRow(
		"SELECT id, violator_group, remarks FROM bond_violators WHERE upf_number = ?",
		targetUPF,
	).Scan(&violatorID, &existingGroup, &existingRemarks)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bond violator"})
		return
	}

	if existingGroup == "OLD" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Violator is already in the OLD cohort"})
		return
	}

	var req transferCohortRequest
	_ = c.ShouldBindJSON(&req)

	transferDate := time.Now().Format("2006-01-02")
	if strings.TrimSpace(req.TransferredDate) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(req.TransferredDate)); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transferred_date format (expected YYYY-MM-DD)"})
			return
		}
		transferDate = strings.TrimSpace(req.TransferredDate)
	}

	cleanNote := strings.TrimSpace(h.Sanitizer.Sanitize(req.Remarks))
	combinedRemarks := existingRemarks.String
	if cleanNote != "" {
		if combinedRemarks != "" {
			combinedRemarks += " | "
		}
		combinedRemarks += fmt.Sprintf("[Transferred to Old on %s]: %s", transferDate, cleanNote)
	}

	_, err = h.DB.Exec(
		`UPDATE bond_violators
		 SET violator_group = 'OLD', transferred_to_old_at = ?, remarks = ?, updated_by = ?
		 WHERE id = ?`,
		transferDate, combinedRemarks, user.ID, violatorID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to transfer violator to OLD cohort"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "TRANSFER_TO_OLD",
		EntityType:       "BOND_VIOLATOR",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Transferred bond violator UPF %s from ACTIVE to OLD cohort on %s", targetUPF, transferDate),
		OldValues:        gin.H{"violator_group": "ACTIVE"},
		NewValues:        gin.H{"violator_group": "OLD", "transferred_to_old_at": transferDate},
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{
		"message":               "Bond violator transferred to OLD cohort",
		"upf_number":            targetUPF,
		"violator_group":        "OLD",
		"transferred_to_old_at": transferDate,
	})
}

// GetInterestLedger handles GET /api/violators/:upfNumber/interest-ledger
func (h *ViolatorHandler) GetInterestLedger(c *gin.Context) {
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
		`SELECT id, violator_id, interest_year, DATE_FORMAT(calculation_date, '%Y-%m-%d'),
		        opening_principal_base, pending_upf_deducted, prior_unpaid_interest,
		        applied_rate, interest_amount, is_frozen, freeze_reason, calculated_at
		 FROM annual_interest_ledgers
		 WHERE violator_id = ? ORDER BY interest_year ASC`,
		violatorID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch interest ledger"})
		return
	}
	defer rows.Close()

	ledger := make([]models.AnnualInterestLedger, 0)
	for rows.Next() {
		var item models.AnnualInterestLedger
		var fReason sql.NullString
		if err := rows.Scan(
			&item.ID, &item.ViolatorID, &item.InterestYear, &item.CalculationDate,
			&item.OpeningPrincipalBase, &item.PendingUPFDeducted, &item.PriorUnpaidInterest,
			&item.AppliedRate, &item.InterestAmount, &item.IsFrozen, &fReason, &item.CalculatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse interest ledger"})
			return
		}
		if fReason.Valid {
			item.FreezeReason = &fReason.String
		}
		ledger = append(ledger, item)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading interest ledger"})
		return
	}

	c.JSON(http.StatusOK, ledger)
}

// RecalculateSingleInterest handles POST /api/violators/:upfNumber/recalculate-interest
func (h *ViolatorHandler) RecalculateSingleInterest(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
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

	if err := services.RecalculateViolatorInterest(h.DB, violatorID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to recalculate interest"})
		return
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "RECALCULATE_INTEREST",
		EntityType:       "INTEREST_LEDGER",
		EntityIdentifier: targetUPF,
		Description:      fmt.Sprintf("Recalculated annual compound interest ledger for UPF %s", targetUPF),
		IPAddress:        c.ClientIP(),
	})

	h.GetInterestLedger(c)
}
