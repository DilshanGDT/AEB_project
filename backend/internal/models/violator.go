package models

import "time"

type AnnualInterestRate struct {
	RateYear      int       `json:"rate_year"`
	AWLRRate      float64   `json:"awlr_rate"`
	CircularRef   string    `json:"circular_ref"`
	EffectiveFrom string    `json:"effective_from"`
	UpdatedBy     *uint64   `json:"updated_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Surety struct {
	ID          uint64 `json:"id,omitempty"`
	ViolatorID  uint64 `json:"violator_id,omitempty"`
	SuretyOrder int    `json:"surety_order"`
	FullName    string `json:"full_name"`
	Address     string `json:"address"`
}

type BondViolator struct {
	ID                      uint64    `json:"id"`
	UPFNumber               string    `json:"upf_number"`
	ViolatorGroup           string    `json:"violator_group"`
	PaymentActivity         string    `json:"payment_activity"`
	StatusCode              int       `json:"status_code"`
	ActionCategory          string    `json:"action_category"`
	Title                   string    `json:"title"`
	Initials                string    `json:"initials"`
	LastName                string    `json:"last_name"`
	NICNumber               *string   `json:"nic_number"`
	PermanentAddress        *string   `json:"permanent_address"`
	Designation             string    `json:"designation"`
	Department              string    `json:"department"`
	Faculty                 string    `json:"faculty"`
	FirstAppointmentDate    *string   `json:"first_appointment_date"`
	AgreementDate           *string   `json:"agreement_date"`
	BondedPeriodStart       *string   `json:"bonded_period_start"`
	BondedPeriodEnd         *string   `json:"bonded_period_end"`
	StudyType               *string   `json:"study_type"`
	StudyCountryInstitute   *string   `json:"study_country_institute"`
	ReturnedAssumedDuty     *bool     `json:"returned_assumed_duty"`
	VOPDate                 *string   `json:"vop_date"`
	NatureOfDefault         *int      `json:"nature_of_default"`
	InitialBondValue        float64   `json:"initial_bond_value"`
	BondValueEffectiveDate  *string   `json:"bond_value_effective_date"`
	BondValueAdjustment     float64   `json:"bond_value_adjustment"`
	BondRevisionRemarks     *string   `json:"bond_revision_remarks"`
	OtherDues               float64   `json:"other_dues"`
	UPFBalance              *float64  `json:"upf_balance"`
	UPFBalanceAsAtDate      *string   `json:"upf_balance_as_at_date"`
	GratuityEntitlement     string    `json:"gratuity_entitlement"`
	EstimatedGratuityAmount float64   `json:"estimated_gratuity_amount"`
	OtherRecoveryConsent    *string   `json:"other_recovery_consent"`
	InterestFrozen          bool      `json:"interest_frozen"`
	InterestFreezeReason    string    `json:"interest_freeze_reason"`
	GracePeriodEndDate      *string   `json:"grace_period_end_date"`
	InterestFreezeRemarks   *string   `json:"interest_freeze_remarks"`
	LegalActionTaken        bool      `json:"legal_action_taken"`
	CurrentActionPosition   *string   `json:"current_action_position"`
	Remarks                 *string   `json:"remarks"`
	TransferredToOldAt      *string   `json:"transferred_to_old_at"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
	Sureties                []Surety  `json:"sureties"`
}

type ComputedBalances struct {
	EffectiveBondValue            float64 `json:"effective_bond_value"`
	RecoveryBondValue             float64 `json:"recovery_bond_value"`
	PendingUPFOffset              float64 `json:"pending_upf_offset"`
	BalanceBondValue              float64 `json:"balance_bond_value"`
	RecoveryOtherDues             float64 `json:"recovery_other_dues"`
	BalanceOtherDues              float64 `json:"balance_other_dues"`
	PrincipalPlusOtherDuesBalance float64 `json:"principal_plus_other_dues_balance"`
	TotalAccruedInterest          float64 `json:"total_accrued_interest"`
	RecoveryInterest              float64 `json:"recovery_interest"`
	BalanceInterest               float64 `json:"balance_interest"`
	TotalOutstandingLiability     float64 `json:"total_outstanding_liability"`
	IsFullySettled                bool    `json:"is_fully_settled"`
}

type BondViolatorSummary struct {
	BondViolator
	ComputedBalances
}

type PaymentReceipt struct {
	ID                 uint64    `json:"id"`
	ViolatorID         uint64    `json:"violator_id"`
	PaymentYear        int       `json:"payment_year"`
	PaymentMonth       int       `json:"payment_month"`
	PaymentDate        string    `json:"payment_date"`
	ReceiptNumber      *string   `json:"receipt_number"`
	ReceiptType        *string   `json:"receipt_type"`
	PaymentType        string    `json:"payment_type"`
	ChequeNumber       *string   `json:"cheque_number"`
	ChequeRealised     bool      `json:"cheque_realised"`
	AccountCode        *string   `json:"account_code"`
	TotalAmount        float64   `json:"total_amount"`
	AllocatedBondValue float64   `json:"allocated_bond_value"`
	AllocatedOtherDues float64   `json:"allocated_other_dues"`
	AllocatedInterest  float64   `json:"allocated_interest"`
	Remarks            *string   `json:"remarks"`
	CreatedAt          time.Time `json:"created_at"`
}

type UpfApplication struct {
	ID                    uint64    `json:"id"`
	ViolatorID            uint64    `json:"violator_id"`
	UPFSubmissionDate     string    `json:"upf_submission_date"`
	EffectiveInterestYear int       `json:"effective_interest_year"`
	PendingUPFAmount      float64   `json:"pending_upf_amount"`
	EstimatedGratuity     float64   `json:"estimated_gratuity"`
	Status                string    `json:"status"`
	SettledDate           *string   `json:"settled_date"`
	ActualReceivedAmount  *float64  `json:"actual_received_amount"`
	ReceiptNumber         *string   `json:"receipt_number"`
	SettlementPaymentID   *uint64   `json:"settlement_payment_id"`
	Remarks               *string   `json:"remarks"`
	CreatedAt             time.Time `json:"created_at"`
}

type AnnualInterestLedger struct {
	ID                   uint64    `json:"id"`
	ViolatorID           uint64    `json:"violator_id"`
	InterestYear         int       `json:"interest_year"`
	CalculationDate      string    `json:"calculation_date"`
	OpeningPrincipalBase float64   `json:"opening_principal_base"`
	PendingUPFDeducted   float64   `json:"pending_upf_deducted"`
	PriorUnpaidInterest  float64   `json:"prior_unpaid_interest"`
	AppliedRate          float64   `json:"applied_rate"`
	InterestAmount       float64   `json:"interest_amount"`
	IsFrozen             bool      `json:"is_frozen"`
	FreezeReason         *string   `json:"freeze_reason"`
	CalculatedAt         time.Time `json:"calculated_at"`
}

type BondViolatorDetail struct {
	BondViolatorSummary
	InterestLedger  []AnnualInterestLedger `json:"interest_ledger"`
	UPFApplications []UpfApplication       `json:"upf_applications"`
	Payments        []PaymentReceipt       `json:"payments"`
}
