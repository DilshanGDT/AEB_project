package services

import (
	"database/sql"
	"fmt"
	"math"
	"time"

	"aeb-project/backend/internal/models"
)

func Round2(val float64) float64 {
	return math.Round(val*100) / 100
}

// AllocatePaymentPrincipalFirst deducts from Bond Value principal first,
// then Other Dues, then Compound Interest once principal reaches Rs. 0.00.
func AllocatePaymentPrincipalFirst(totalAmount, balBond, balOtherDues, balInterest float64) (float64, float64, float64) {
	rem := Round2(totalAmount)

	allocBond := math.Min(rem, math.Max(0, balBond))
	allocBond = Round2(allocBond)
	rem = Round2(rem - allocBond)

	allocOther := math.Min(rem, math.Max(0, balOtherDues))
	allocOther = Round2(allocOther)
	rem = Round2(rem - allocOther)

	allocInterest := math.Min(rem, math.Max(0, balInterest))
	allocInterest = Round2(allocInterest)
	rem = Round2(rem - allocInterest)

	if rem > 0 {
		allocBond = Round2(allocBond + rem)
	}

	return allocBond, allocOther, allocInterest
}

// ComputeBalancesAsAt calculates all 3 financial liability buckets up to a given cutoff date.
func ComputeBalancesAsAt(db *sql.DB, violatorID uint64, asAtDate time.Time) (models.ComputedBalances, error) {
	asAtStr := asAtDate.Format("2006-01-02")

	var initBond, adjBond, otherDues float64
	err := db.QueryRow(
		"SELECT initial_bond_value, bond_value_adjustment, other_dues FROM bond_violators WHERE id = ?",
		violatorID,
	).Scan(&initBond, &adjBond, &otherDues)
	if err != nil {
		return models.ComputedBalances{}, err
	}

	effectiveBond := math.Max(0, Round2(initBond+adjBond))

	var recBond, recOther, recInt float64
	err = db.QueryRow(
		`SELECT
			COALESCE(SUM(allocated_bond_value), 0),
			COALESCE(SUM(allocated_other_dues), 0),
			COALESCE(SUM(allocated_interest), 0)
		 FROM payments
		 WHERE violator_id = ?
		   AND cheque_realised = TRUE
		   AND payment_date <= ?`,
		violatorID, asAtStr,
	).Scan(&recBond, &recOther, &recInt)
	if err != nil {
		return models.ComputedBalances{}, err
	}

	var pendingUPF float64
	err = db.QueryRow(
		`SELECT COALESCE(SUM(pending_upf_amount), 0)
		 FROM upf_applications
		 WHERE violator_id = ?
		   AND upf_submission_date <= ?
		   AND (
		       status = 'PENDING_UPF'
		       OR (status = 'SETTLED_UPF' AND settled_date > ?)
		   )`,
		violatorID, asAtStr, asAtStr,
	).Scan(&pendingUPF)
	if err != nil {
		return models.ComputedBalances{}, err
	}

	var accruedInt float64
	err = db.QueryRow(
		`SELECT COALESCE(SUM(interest_amount), 0)
		 FROM annual_interest_ledgers
		 WHERE violator_id = ?
		   AND calculation_date <= ?`,
		violatorID, asAtStr,
	).Scan(&accruedInt)
	if err != nil {
		return models.ComputedBalances{}, err
	}

	balBond := math.Max(0, Round2(effectiveBond-recBond))
	balOther := math.Max(0, Round2(otherDues-recOther))
	balInt := math.Max(0, Round2(accruedInt-recInt))
	prinPlusOther := Round2(balBond + balOther)
	totOutstanding := Round2(balBond + balOther + balInt)

	return models.ComputedBalances{
		EffectiveBondValue:            effectiveBond,
		RecoveryBondValue:             Round2(recBond),
		PendingUPFOffset:              Round2(pendingUPF),
		BalanceBondValue:              balBond,
		RecoveryOtherDues:             Round2(recOther),
		BalanceOtherDues:              balOther,
		PrincipalPlusOtherDuesBalance: prinPlusOther,
		TotalAccruedInterest:          Round2(accruedInt),
		RecoveryInterest:              Round2(recInt),
		BalanceInterest:               balInt,
		TotalOutstandingLiability:     totOutstanding,
		IsFullySettled:                totOutstanding <= 0.00,
	}, nil
}

// RecalculateViolatorInterest rebuilds a violator's annual_interest_ledgers rows
// in accordance with UGC Finance Circulars No. 01/2024, 01/2024(i), and Letter UGC/ACC-UGC (13.08.2026).
func RecalculateViolatorInterest(db *sql.DB, violatorID uint64) error {
	var initBond, adjBond float64
	var statusCode int
	var interestFrozen bool
	var freezeReason string
	var vopDateNull, graceEndNull sql.NullTime

	err := db.QueryRow(
		`SELECT initial_bond_value, bond_value_adjustment, status_code,
		        interest_frozen, interest_freeze_reason, vop_date, grace_period_end_date
		 FROM bond_violators WHERE id = ?`,
		violatorID,
	).Scan(&initBond, &adjBond, &statusCode, &interestFrozen, &freezeReason, &vopDateNull, &graceEndNull)
	if err != nil {
		return fmt.Errorf("load violator for interest recalculation: %w", err)
	}

	totalBond := math.Max(0, Round2(initBond+adjBond))

	firstInterestYear := 2024
	if vopDateNull.Valid {
		vopYear := vopDateNull.Time.Year()
		if vopYear >= 2024 {
			firstInterestYear = vopYear + 1
		}
	}

	currentYear := time.Now().Year()

	// Load configured CBSL AWLR rates
	rateRows, err := db.Query(
		`SELECT rate_year, awlr_rate FROM annual_interest_rates
		 WHERE rate_year >= ? AND rate_year <= ?
		 ORDER BY rate_year ASC`,
		firstInterestYear, currentYear,
	)
	if err != nil {
		return fmt.Errorf("load annual interest rates: %w", err)
	}
	defer rateRows.Close()

	type rateItem struct {
		year int
		rate float64
	}
	rates := make([]rateItem, 0)
	for rateRows.Next() {
		var item rateItem
		if err := rateRows.Scan(&item.year, &item.rate); err != nil {
			return err
		}
		rates = append(rates, item)
	}
	if err := rateRows.Err(); err != nil {
		return fmt.Errorf("iterate annual interest rates: %w", err)
	}

	// Clear existing interest ledger entries before regenerating
	if _, err := db.Exec("DELETE FROM annual_interest_ledgers WHERE violator_id = ?", violatorID); err != nil {
		return fmt.Errorf("clear existing interest ledger: %w", err)
	}

	cumulativeAccrued := 0.0

	for _, r := range rates {
		calcDate := time.Date(r.year, time.January, 1, 0, 0, 0, 0, time.Local)
		calcDateStr := calcDate.Format("2006-01-02")

		var bondPaidBefore, intPaidBefore float64
		err := db.QueryRow(
			`SELECT COALESCE(SUM(allocated_bond_value), 0), COALESCE(SUM(allocated_interest), 0)
			 FROM payments
			 WHERE violator_id = ?
			   AND cheque_realised = TRUE
			   AND payment_date < ?`,
			violatorID, calcDateStr,
		).Scan(&bondPaidBefore, &intPaidBefore)
		if err != nil {
			return err
		}

		openingPrincipal := math.Max(0, Round2(totalBond-bondPaidBefore))

		// Deduct duly completed UPF applications submitted on or before calculation date
		var pendingUPFDeducted float64
		err = db.QueryRow(
			`SELECT COALESCE(SUM(pending_upf_amount), 0)
			 FROM upf_applications
			 WHERE violator_id = ?
			   AND (upf_submission_date <= ? OR effective_interest_year <= ?)
			   AND (
			       status = 'PENDING_UPF'
			       OR (status = 'SETTLED_UPF' AND settled_date >= ?)
			   )`,
			violatorID, calcDateStr, r.year, calcDateStr,
		).Scan(&pendingUPFDeducted)
		if err != nil {
			return err
		}

		effectivePrincipal := math.Max(0, Round2(openingPrincipal-pendingUPFDeducted))
		priorUnpaidInterest := math.Max(0, Round2(cumulativeAccrued-intPaidBefore))

		isFrozen := false
		var appliedFreezeReason interface{} = nil
		interestAmt := 0.0

		if openingPrincipal <= 0 || effectivePrincipal <= 0 {
			interestAmt = 0.0
		} else if interestFrozen {
			isFrozen = true
			appliedFreezeReason = freezeReason
		} else if statusCode == 3 {
			isFrozen = true
			appliedFreezeReason = "LEGAL_ACTION"
		} else if statusCode == 7 {
			isFrozen = true
			appliedFreezeReason = "SALARY_DEDUCTION"
		} else if graceEndNull.Valid && !calcDate.After(graceEndNull.Time) {
			isFrozen = true
			appliedFreezeReason = "GRACE_PERIOD"
		} else {
			compoundingBase := Round2(effectivePrincipal + priorUnpaidInterest)
			interestAmt = Round2(compoundingBase * (r.rate / 100.0))
		}

		_, err = db.Exec(
			`INSERT INTO annual_interest_ledgers
			 (violator_id, interest_year, calculation_date, opening_principal_base,
			  pending_upf_deducted, prior_unpaid_interest, applied_rate, interest_amount,
			  is_frozen, freeze_reason)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			violatorID, r.year, calcDateStr, openingPrincipal,
			pendingUPFDeducted, priorUnpaidInterest, r.rate, interestAmt,
			isFrozen, appliedFreezeReason,
		)
		if err != nil {
			return fmt.Errorf("insert interest ledger year %d: %w", r.year, err)
		}

		cumulativeAccrued = Round2(cumulativeAccrued + interestAmt)
	}

	// Auto-update status to 1 (Fully Settled) if total liability is 0.00
	bal, err := ComputeBalancesAsAt(db, violatorID, time.Now())
	if err == nil && bal.IsFullySettled && statusCode != 1 {
		_, _ = db.Exec(
			"UPDATE bond_violators SET status_code = 1, action_category = '01' WHERE id = ?",
			violatorID,
		)
	}

	return nil
}
