package services

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type StatusBreakdownItem struct {
	StatusCode     int     `json:"status_code"`
	Label          string  `json:"label"`
	Count          int     `json:"count"`
	TotalLiability float64 `json:"total_liability"`
}

type DashboardOverview struct {
	AsAtDate                  string                `json:"as_at_date"`
	TotalActiveViolators      int                   `json:"total_active_violators"`
	TotalOldViolators         int                   `json:"total_old_violators"`
	FullySettledCount         int                   `json:"fully_settled_count"`
	ActivePayersCount         int                   `json:"active_payers_count"`
	NonPayingCount            int                   `json:"non_paying_count"`
	OutstandingBondValue      float64               `json:"outstanding_bond_value"`
	OutstandingOtherDues      float64               `json:"outstanding_other_dues"`
	OutstandingInterest       float64               `json:"outstanding_interest"`
	TotalOutstandingLiability float64               `json:"total_outstanding_liability"`
	StatusDistribution        []StatusBreakdownItem `json:"status_distribution"`
}

type StatutoryReport struct {
	ReportID    string                   `json:"report_id"`
	Title       string                   `json:"title"`
	Subtitle    string                   `json:"subtitle"`
	AsAtDate    string                   `json:"as_at_date"`
	Headers     []string                 `json:"headers"`
	Keys        []string                 `json:"keys"`
	Rows        []map[string]interface{} `json:"rows"`
	Totals      map[string]interface{}   `json:"totals,omitempty"`
	FooterNotes []string                 `json:"footer_notes,omitempty"`
}

type violatorSnapshot struct {
	ID                    uint64
	UPFNumber             string
	ViolatorGroup         string
	PaymentActivity       string
	StatusCode            int
	ActionCategory        string
	Title                 string
	Initials              string
	LastName              string
	Designation           string
	Department            string
	Faculty               string
	AgreementDate         string
	BondedPeriod          string
	VOPDate               string
	InitialBondValue      float64
	BondValueAdjustment   float64
	BondRevisionRemarks   string
	OtherDues             float64
	CurrentActionPosition string
	Remarks               string
	TransferredToOldAt    string
	SuretiesText          string
	EffectiveBondValue    float64
	RecoveryBondValue     float64
	PendingUPFOffset      float64
	BalanceBondValue      float64
	RecoveryOtherDues     float64
	BalanceOtherDues      float64
	TotalAccruedInterest  float64
	RecoveryInterest      float64
	BalanceInterest       float64
	TotalOutstanding      float64
	IsFullySettled        bool
	OpenedInReportYear    bool
	RecoveredInReportYear float64
	FullySettledInYear    bool
}

var aedStatusLabels = map[int]string{
	1: "1 - Fully settled",
	2: "2 - Bond value settled; other dues and/or interest pending",
	3: "3 - Under legal action",
	4: "4 - Partial payments made",
	5: "5 - Recoverable from UPF / Pension / Gratuity balance",
	6: "6 - Bond payment unpaid",
	7: "7 - Deducted from monthly salary",
}

func loadAllViolatorSnapshots(db *sql.DB, asAtDate time.Time) ([]violatorSnapshot, error) {
	asAtStr := asAtDate.Format("2006-01-02")
	yearStartStr := fmt.Sprintf("%d-01-01", asAtDate.Year())

	rows, err := db.Query(
		`SELECT id, upf_number, violator_group, payment_activity, status_code, action_category,
		        title, initials, last_name, designation, department, faculty,
		        COALESCE(DATE_FORMAT(agreement_date, '%Y-%m-%d'), ''),
		        COALESCE(CONCAT(DATE_FORMAT(bonded_period_start, '%Y-%m-%d'), ' to ', DATE_FORMAT(bonded_period_end, '%Y-%m-%d')), ''),
		        COALESCE(DATE_FORMAT(vop_date, '%Y-%m-%d'), ''),
		        initial_bond_value, bond_value_adjustment,
		        COALESCE(bond_revision_remarks, ''),
		        other_dues,
		        COALESCE(current_action_position, ''),
		        COALESCE(remarks, ''),
		        COALESCE(DATE_FORMAT(transferred_to_old_at, '%Y-%m-%d'), '')
		 FROM bond_violators
		 WHERE vop_date IS NULL OR vop_date <= ?
		 ORDER BY id ASC`,
		asAtStr,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]violatorSnapshot, 0)
	for rows.Next() {
		var s violatorSnapshot
		if err := rows.Scan(
			&s.ID, &s.UPFNumber, &s.ViolatorGroup, &s.PaymentActivity, &s.StatusCode, &s.ActionCategory,
			&s.Title, &s.Initials, &s.LastName, &s.Designation, &s.Department, &s.Faculty,
			&s.AgreementDate, &s.BondedPeriod, &s.VOPDate,
			&s.InitialBondValue, &s.BondValueAdjustment, &s.BondRevisionRemarks,
			&s.OtherDues, &s.CurrentActionPosition, &s.Remarks, &s.TransferredToOldAt,
		); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range list {
		bal, err := ComputeBalancesAsAt(db, list[i].ID, asAtDate)
		if err != nil {
			return nil, err
		}
		list[i].EffectiveBondValue = bal.EffectiveBondValue
		list[i].RecoveryBondValue = bal.RecoveryBondValue
		list[i].PendingUPFOffset = bal.PendingUPFOffset
		list[i].BalanceBondValue = bal.BalanceBondValue
		list[i].RecoveryOtherDues = bal.RecoveryOtherDues
		list[i].BalanceOtherDues = bal.BalanceOtherDues
		list[i].TotalAccruedInterest = bal.TotalAccruedInterest
		list[i].RecoveryInterest = bal.RecoveryInterest
		list[i].BalanceInterest = bal.BalanceInterest
		list[i].TotalOutstanding = bal.TotalOutstandingLiability
		list[i].IsFullySettled = bal.IsFullySettled

		if list[i].VOPDate != "" && list[i].VOPDate >= yearStartStr && list[i].VOPDate <= asAtStr {
			list[i].OpenedInReportYear = true
		}

		var recYear float64
		_ = db.QueryRow(
			`SELECT COALESCE(SUM(total_amount), 0)
			 FROM payments
			 WHERE violator_id = ?
			   AND cheque_realised = TRUE
			   AND payment_date >= ?
			   AND payment_date <= ?`,
			list[i].ID, yearStartStr, asAtStr,
		).Scan(&recYear)
		list[i].RecoveredInReportYear = Round2(recYear)

		if list[i].IsFullySettled && recYear > 0 {
			list[i].FullySettledInYear = true
		}

		// Load sureties summary for Old Violator detailed schedule
		sRows, err := db.Query(
			"SELECT surety_order, full_name, address FROM violator_sureties WHERE violator_id = ? ORDER BY surety_order ASC",
			list[i].ID,
		)
		if err == nil {
			parts := make([]string, 0)
			for sRows.Next() {
				var ord int
				var sName, sAddr string
				if err := sRows.Scan(&ord, &sName, &sAddr); err == nil {
					parts = append(parts, fmt.Sprintf("%d. %s (%s)", ord, sName, sAddr))
				}
			}
			_ = sRows.Err()
			sRows.Close()
			list[i].SuretiesText = strings.Join(parts, "; ")
		}
	}

	return list, nil
}

func BuildDashboardOverview(db *sql.DB, asAtDate time.Time) (*DashboardOverview, error) {
	snaps, err := loadAllViolatorSnapshots(db, asAtDate)
	if err != nil {
		return nil, err
	}

	overview := &DashboardOverview{
		AsAtDate: asAtDate.Format("2006-01-02"),
	}

	statusCounts := make(map[int]int)
	statusTotals := make(map[int]float64)

	for _, s := range snaps {
		if s.ViolatorGroup == "ACTIVE" {
			overview.TotalActiveViolators++
		} else {
			overview.TotalOldViolators++
		}

		if s.IsFullySettled {
			overview.FullySettledCount++
		}
		if s.PaymentActivity == "ACTIVE_PAYER" {
			overview.ActivePayersCount++
		} else {
			overview.NonPayingCount++
		}

		overview.OutstandingBondValue = Round2(overview.OutstandingBondValue + s.BalanceBondValue)
		overview.OutstandingOtherDues = Round2(overview.OutstandingOtherDues + s.BalanceOtherDues)
		overview.OutstandingInterest = Round2(overview.OutstandingInterest + s.BalanceInterest)
		overview.TotalOutstandingLiability = Round2(overview.TotalOutstandingLiability + s.TotalOutstanding)

		if s.ViolatorGroup == "ACTIVE" {
			statusCounts[s.StatusCode]++
			statusTotals[s.StatusCode] = Round2(statusTotals[s.StatusCode] + s.TotalOutstanding)
		}
	}

	dist := make([]StatusBreakdownItem, 0, 7)
	for code := 1; code <= 7; code++ {
		dist = append(dist, StatusBreakdownItem{
			StatusCode:     code,
			Label:          aedStatusLabels[code],
			Count:          statusCounts[code],
			TotalLiability: statusTotals[code],
		})
	}
	overview.StatusDistribution = dist

	return overview, nil
}

func BuildStatutoryReport(db *sql.DB, reportID string, asAtDate time.Time) (*StatutoryReport, error) {
	snaps, err := loadAllViolatorSnapshots(db, asAtDate)
	if err != nil {
		return nil, err
	}

	displayDate := asAtDate.Format("02.01.2006")
	isoDate := asAtDate.Format("2006-01-02")

	switch reportID {
	case "table-1":
		return buildReportTable1(db, snaps, displayDate, isoDate)
	case "table-2":
		return buildReportTable2(snaps, displayDate, isoDate), nil
	case "table-3":
		return buildReportTable3(snaps, displayDate, isoDate), nil
	case "table-4":
		return buildReportTable4(snaps, displayDate, isoDate), nil
	case "table-5":
		return buildReportTable5(snaps, displayDate, isoDate), nil
	case "table-6":
		return buildReportTable6(snaps, displayDate, isoDate), nil
	case "table-7":
		return buildReportTable7(snaps, displayDate, isoDate), nil
	default:
		return nil, fmt.Errorf("unknown report ID '%s'", reportID)
	}
}

// Report Table 1 — Annual Bond Liability & Recovery Trend (Active Bond Violators)
func buildReportTable1(db *sql.DB, snaps []violatorSnapshot, displayDate, isoDate string) (*StatutoryReport, error) {
	rows := make([]map[string]interface{}, 0)

	histRows, err := db.Query(
		`SELECT period_label, total_bond_liability, amount_recovered, total_outstanding_liability,
		        total_violators, settled_violators, remaining_violators
		 FROM historical_annual_summaries
		 WHERE year_end_date < ?
		 ORDER BY year_end_date ASC`,
		isoDate,
	)
	if err != nil {
		return nil, err
	}
	defer histRows.Close()

	for histRows.Next() {
		var label string
		var totLiab, recAmt, outLiab float64
		var totViol, setViol, remViol int
		if err := histRows.Scan(&label, &totLiab, &recAmt, &outLiab, &totViol, &setViol, &remViol); err != nil {
			return nil, err
		}
		rows = append(rows, map[string]interface{}{
			"period":            label,
			"total_liability":   totLiab,
			"amount_recovered":  recAmt,
			"total_outstanding": outLiab,
			"total_violators":   totViol,
			"settled_violators": setViol,
			"remaining":         remViol,
		})
	}
	if err := histRows.Err(); err != nil {
		return nil, err
	}

	var curBond, curOther, curInt, curRec, curOut float64
	var curTotViol, curSetViol int
	for _, s := range snaps {
		if s.ViolatorGroup != "ACTIVE" {
			continue
		}
		curTotViol++
		if s.IsFullySettled {
			curSetViol++
		}
		curBond = Round2(curBond + s.BalanceBondValue)
		curOther = Round2(curOther + s.BalanceOtherDues)
		curInt = Round2(curInt + s.BalanceInterest)
		curRec = Round2(curRec + s.RecoveryBondValue + s.RecoveryOtherDues + s.RecoveryInterest)
		curOut = Round2(curOut + s.TotalOutstanding)
	}
	curTotalLiab := Round2(curOut + curRec)

	rows = append(rows, map[string]interface{}{
		"period":            displayDate,
		"total_liability":   curTotalLiab,
		"amount_recovered":  curRec,
		"total_outstanding": curOut,
		"total_violators":   curTotViol,
		"settled_violators": curSetViol,
		"remaining":         curTotViol - curSetViol,
	})

	return &StatutoryReport{
		ReportID: "table-1",
		Title:    fmt.Sprintf("Details of Staff of Universities and Higher Education Institutes who have breached the Bonds and Agreements - University of Peradeniya (Active Bond Violators) as at %s", displayDate),
		Subtitle: "Report Table 1 - Annual Bond Liability & Recovery Trend",
		AsAtDate: isoDate,
		Headers: []string{
			"As At Date",
			"Total Bond Liability (Rs.)",
			"Amount Recovered (Rs.)",
			"Total Outstanding Liability (Rs.)",
			"Total Violators",
			"Fully Settled Violators",
			"Remaining Violators",
		},
		Keys: []string{
			"period", "total_liability", "amount_recovered", "total_outstanding",
			"total_violators", "settled_violators", "remaining",
		},
		Rows: rows,
		Totals: map[string]interface{}{
			"balance_bond_value":          curBond,
			"balance_other_dues":          curOther,
			"balance_interest":            curInt,
			"total_outstanding_liability": curOut,
		},
		FooterNotes: []string{
			fmt.Sprintf("Current Active Breakdown as at %s -> Balance Bond Value: Rs. %.2f | Balance Other Dues: Rs. %.2f | Balance Interest: Rs. %.2f | Total Outstanding: Rs. %.2f",
				displayDate, curBond, curOther, curInt, curOut),
		},
	}, nil
}

// Report Table 2 — Bond Liability Overview (Active vs. Old Violators)
func buildReportTable2(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	type cohortAgg struct {
		count     int
		additions int
		settled   int
		balBond   float64
		balOther  float64
		balInt    float64
		totalOut  float64
	}
	active := cohortAgg{}
	old := cohortAgg{}

	for _, s := range snaps {
		target := &active
		if s.ViolatorGroup == "OLD" {
			target = &old
		}
		target.count++
		if s.OpenedInReportYear {
			target.additions++
		}
		if s.IsFullySettled {
			target.settled++
		}
		target.balBond = Round2(target.balBond + s.BalanceBondValue)
		target.balOther = Round2(target.balOther + s.BalanceOtherDues)
		target.balInt = Round2(target.balInt + s.BalanceInterest)
		target.totalOut = Round2(target.totalOut + s.TotalOutstanding)
	}

	makeRow := func(label string, a cohortAgg) map[string]interface{} {
		return map[string]interface{}{
			"category":          label,
			"violator_count":    a.count,
			"additions":         a.additions,
			"settled_count":     a.settled,
			"balance_bond":      a.balBond,
			"balance_other":     a.balOther,
			"balance_interest":  a.balInt,
			"total_outstanding": a.totalOut,
		}
	}

	combined := cohortAgg{
		count:     active.count + old.count,
		additions: active.additions + old.additions,
		settled:   active.settled + old.settled,
		balBond:   Round2(active.balBond + old.balBond),
		balOther:  Round2(active.balOther + old.balOther),
		balInt:    Round2(active.balInt + old.balInt),
		totalOut:  Round2(active.totalOut + old.totalOut),
	}

	return &StatutoryReport{
		ReportID: "table-2",
		Title:    fmt.Sprintf("Summary of Bond Recovery as at %s - Bond Liability Overview", displayDate),
		Subtitle: "Report Table 2 - Active vs. Old Bond Violators Comparison",
		AsAtDate: isoDate,
		Headers: []string{
			"Violator Cohort",
			"Total Violators",
			"Additions in Year",
			"Fully Settled",
			"Outstanding Bond Value (Rs.)",
			"Other Outstanding Dues (Rs.)",
			"Outstanding Interest (Rs.)",
			"Total Outstanding Liability (Rs.)",
		},
		Keys: []string{
			"category", "violator_count", "additions", "settled_count",
			"balance_bond", "balance_other", "balance_interest", "total_outstanding",
		},
		Rows: []map[string]interface{}{
			makeRow("Active Bond Violators", active),
			makeRow("Old Bond Violators", old),
		},
		Totals: makeRow("Combined Total", combined),
	}
}

// Report Table 3 — Status of Active Bond (Breakdown by AED Status 1-7)
func buildReportTable3(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	counts := make(map[int]int)
	totals := make(map[int]float64)
	var grandCount int
	var grandTotal float64

	for _, s := range snaps {
		if s.ViolatorGroup != "ACTIVE" {
			continue
		}
		counts[s.StatusCode]++
		totals[s.StatusCode] = Round2(totals[s.StatusCode] + s.TotalOutstanding)
		grandCount++
		grandTotal = Round2(grandTotal + s.TotalOutstanding)
	}

	rows := make([]map[string]interface{}, 0, 7)
	for code := 1; code <= 7; code++ {
		rows = append(rows, map[string]interface{}{
			"status_code":       code,
			"description":       aedStatusLabels[code],
			"violator_count":    counts[code],
			"total_outstanding": totals[code],
		})
	}

	return &StatutoryReport{
		ReportID: "table-3",
		Title:    fmt.Sprintf("Summary of Bond Recovery as at %s - Status of Active Bond", displayDate),
		Subtitle: "Report Table 3 - Active Bond Violators by AED Recovery Status (1-7)",
		AsAtDate: isoDate,
		Headers: []string{
			"Status Code",
			"Recovery Status Description",
			"No. of Violators",
			"Total Outstanding Bond Liability (Rs.)",
		},
		Keys: []string{"status_code", "description", "violator_count", "total_outstanding"},
		Rows: rows,
		Totals: map[string]interface{}{
			"status_code":       "Total",
			"description":       "All Active Bond Violators",
			"violator_count":    grandCount,
			"total_outstanding": grandTotal,
		},
	}
}

// Report Table 4 — UGC Annex I Summary of Bond Details
func buildReportTable4(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	type annexRow struct {
		label         string
		opening       float64
		additions     float64
		recoveries    float64
		closing       float64
		recoveredCnt  int
		revisionNotes []string
	}

	act := annexRow{label: "Active Bond Violators"}
	old := annexRow{label: "Old Bond Violators"}

	for _, s := range snaps {
		target := &act
		if s.ViolatorGroup == "OLD" {
			target = &old
		}
		totPaid := Round2(s.RecoveryBondValue + s.RecoveryOtherDues + s.RecoveryInterest)
		priorPaid := Round2(totPaid - s.RecoveredInReportYear)

		if s.OpenedInReportYear {
			target.additions = Round2(target.additions + s.EffectiveBondValue + s.OtherDues + s.TotalAccruedInterest)
		} else {
			openVal := Round2((s.EffectiveBondValue + s.OtherDues + s.TotalAccruedInterest) - priorPaid)
			if openVal < 0 {
				openVal = 0
			}
			target.opening = Round2(target.opening + openVal)
		}

		target.recoveries = Round2(target.recoveries + s.RecoveredInReportYear)
		target.closing = Round2(target.closing + s.TotalOutstanding)
		if s.IsFullySettled {
			target.recoveredCnt++
		}
		if s.BondValueAdjustment != 0 && s.BondRevisionRemarks != "" {
			target.revisionNotes = append(target.revisionNotes, fmt.Sprintf("UPF %s: Rs. %.2f (%s)", s.UPFNumber, s.BondValueAdjustment, s.BondRevisionRemarks))
		}
	}

	toMap := func(r annexRow) map[string]interface{} {
		return map[string]interface{}{
			"category":        r.label,
			"opening_balance": r.opening,
			"additions":       r.additions,
			"recoveries":      r.recoveries,
			"closing_balance": r.closing,
			"fully_recovered": r.recoveredCnt,
		}
	}

	notes := append(act.revisionNotes, old.revisionNotes...)

	return &StatutoryReport{
		ReportID: "table-4",
		Title:    fmt.Sprintf("Summary of Bond Details (UGC Annex I) as at %s", displayDate),
		Subtitle: "Report Table 4 - Reconciliation of Opening Balance, Additions, Recoveries & Closing Balance",
		AsAtDate: isoDate,
		Headers: []string{
			"Category",
			"Opening Balance (01.01) (Rs.)",
			"Additions During Period (Rs.)",
			"Recoveries During Period (Rs.)",
			"Closing Balance (Rs.)",
			"Fully Recovered Count",
		},
		Keys: []string{
			"category", "opening_balance", "additions", "recoveries", "closing_balance", "fully_recovered",
		},
		Rows: []map[string]interface{}{
			toMap(act),
			toMap(old),
		},
		Totals: map[string]interface{}{
			"category":        "Total",
			"opening_balance": Round2(act.opening + old.opening),
			"additions":       Round2(act.additions + old.additions),
			"recoveries":      Round2(act.recoveries + old.recoveries),
			"closing_balance": Round2(act.closing + old.closing),
			"fully_recovered": act.recoveredCnt + old.recoveredCnt,
		},
		FooterNotes: notes,
	}
}

// Report Table 5 — Detailed Schedule of Old Bond Violators
func buildReportTable5(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	rows := make([]map[string]interface{}, 0)
	var sumBond, sumRec, sumOther, sumInt, sumOut float64

	idx := 0
	for _, s := range snaps {
		if s.ViolatorGroup != "OLD" {
			continue
		}
		idx++
		totRec := Round2(s.RecoveryBondValue + s.RecoveryOtherDues + s.RecoveryInterest)
		rows = append(rows, map[string]interface{}{
			"no":                idx,
			"upf_number":        s.UPFNumber,
			"name":              fmt.Sprintf("%s %s %s", s.Title, s.Initials, s.LastName),
			"designation":       s.Designation,
			"department":        s.Department,
			"vop_date":          s.VOPDate,
			"sureties":          s.SuretiesText,
			"bond_value":        s.EffectiveBondValue,
			"other_dues":        s.OtherDues,
			"amount_recovered":  totRec,
			"accrued_interest":  s.TotalAccruedInterest,
			"total_outstanding": s.TotalOutstanding,
			"action_status":     s.CurrentActionPosition,
			"remarks":           s.Remarks,
		})
		sumBond = Round2(sumBond + s.EffectiveBondValue)
		sumOther = Round2(sumOther + s.OtherDues)
		sumRec = Round2(sumRec + totRec)
		sumInt = Round2(sumInt + s.TotalAccruedInterest)
		sumOut = Round2(sumOut + s.TotalOutstanding)
	}

	return &StatutoryReport{
		ReportID: "table-5",
		Title:    fmt.Sprintf("Details of Staff of Universities and Higher Education Institutes who have breached the bonds and agreements as at %s (Old Bond Violators)", displayDate),
		Subtitle: "Report Table 5 - Detailed Schedule of Old Bond Violators",
		AsAtDate: isoDate,
		Headers: []string{
			"No.", "UPF / File No.", "Name", "Designation", "Department", "VOP Date",
			"Sureties", "Bond Value (Rs.)", "Other Dues (Rs.)", "Recovered (Rs.)",
			"Compound Interest (Rs.)", "Total Outstanding (Rs.)", "Current Action / FR 109 Status", "Remarks",
		},
		Keys: []string{
			"no", "upf_number", "name", "designation", "department", "vop_date",
			"sureties", "bond_value", "other_dues", "amount_recovered",
			"accrued_interest", "total_outstanding", "action_status", "remarks",
		},
		Rows: rows,
		Totals: map[string]interface{}{
			"no":                "",
			"upf_number":        "",
			"name":              "Total Old Bond Violators",
			"designation":       "",
			"department":        "",
			"vop_date":          "",
			"sureties":          "",
			"bond_value":        sumBond,
			"other_dues":        sumOther,
			"amount_recovered":  sumRec,
			"accrued_interest":  sumInt,
			"total_outstanding": sumOut,
			"action_status":     "",
			"remarks":           "",
		},
	}
}

// Report Table 6 — Summary of Old Bond Violators
func buildReportTable6(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	var totalOld, transferredCount, settledCount int
	var sumBond, sumOther, sumRec, sumBalPrincipal, sumBalInt, sumOut float64

	for _, s := range snaps {
		if s.ViolatorGroup != "OLD" {
			continue
		}
		totalOld++
		if s.TransferredToOldAt != "" {
			transferredCount++
		}
		if s.IsFullySettled {
			settledCount++
		}
		totRec := Round2(s.RecoveryBondValue + s.RecoveryOtherDues + s.RecoveryInterest)
		sumBond = Round2(sumBond + s.EffectiveBondValue)
		sumOther = Round2(sumOther + s.OtherDues)
		sumRec = Round2(sumRec + totRec)
		sumBalPrincipal = Round2(sumBalPrincipal + s.BalanceBondValue + s.BalanceOtherDues)
		sumBalInt = Round2(sumBalInt + s.BalanceInterest)
		sumOut = Round2(sumOut + s.TotalOutstanding)
	}

	rows := []map[string]interface{}{
		{
			"metric": "Total Old Bond Violators (Including Transferred from Active)",
			"value":  fmt.Sprintf("%d (Original: %d | Transferred from Active: %d | Settled: %d)", totalOld, totalOld-transferredCount, transferredCount, settledCount),
		},
		{"metric": "Total Bond Value (Rs.)", "value": sumBond},
		{"metric": "Total Other Dues (Rs.)", "value": sumOther},
		{"metric": "Total Amount Recovered (Rs.)", "value": sumRec},
		{"metric": "Outstanding Principal & Other Dues (Rs.)", "value": sumBalPrincipal},
		{"metric": "Outstanding Compound Interest (Rs.)", "value": sumBalInt},
		{"metric": "Total Outstanding Obligation as at " + displayDate + " (Rs.)", "value": sumOut},
	}

	return &StatutoryReport{
		ReportID: "table-6",
		Title:    fmt.Sprintf("Details of Staff of Universities and Higher Education Institutes who have breached the Bonds and Agreements - University of Peradeniya (Old Violators) as at %s - Summary", displayDate),
		Subtitle: "Report Table 6 - Aggregate Summary of Old Bond Violators",
		AsAtDate: isoDate,
		Headers:  []string{"Summary Particulars", "Figure / Amount (Rs.)"},
		Keys:     []string{"metric", "value"},
		Rows:     rows,
	}
}

// Report Table 7 — Active Bond Violators Summary by Status (Read-Only Matrix)
func buildReportTable7(snaps []violatorSnapshot, displayDate, isoDate string) *StatutoryReport {
	type statusRowAgg struct {
		count    int
		balBond  float64
		balOther float64
		balInt   float64
		totalOut float64
	}
	matrix := make(map[int]statusRowAgg)
	grand := statusRowAgg{}

	for _, s := range snaps {
		if s.ViolatorGroup != "ACTIVE" {
			continue
		}
		cur := matrix[s.StatusCode]
		cur.count++
		cur.balBond = Round2(cur.balBond + s.BalanceBondValue)
		cur.balOther = Round2(cur.balOther + s.BalanceOtherDues)
		cur.balInt = Round2(cur.balInt + s.BalanceInterest)
		cur.totalOut = Round2(cur.totalOut + s.TotalOutstanding)
		matrix[s.StatusCode] = cur

		grand.count++
		grand.balBond = Round2(grand.balBond + s.BalanceBondValue)
		grand.balOther = Round2(grand.balOther + s.BalanceOtherDues)
		grand.balInt = Round2(grand.balInt + s.BalanceInterest)
		grand.totalOut = Round2(grand.totalOut + s.TotalOutstanding)
	}

	rows := make([]map[string]interface{}, 0, 7)
	for code := 1; code <= 7; code++ {
		m := matrix[code]
		rows = append(rows, map[string]interface{}{
			"status_label":      aedStatusLabels[code],
			"violator_count":    m.count,
			"balance_bond":      m.balBond,
			"balance_other":     m.balOther,
			"balance_interest":  m.balInt,
			"total_outstanding": m.totalOut,
		})
	}

	return &StatutoryReport{
		ReportID: "table-7",
		Title:    fmt.Sprintf("Active Bond Violators Liability Summary by Recovery Status as at %s", displayDate),
		Subtitle: "Report Table 7 - Statutory Status Matrix (Read-Only)",
		AsAtDate: isoDate,
		Headers: []string{
			"AED Recovery Status (1-7)",
			"No. of Bond Violators",
			"Balance Bond Value (Rs.)",
			"Balance Other Dues (Rs.)",
			"Balance Interest (Rs.)",
			"Total Outstanding Bond Liability (Rs.)",
		},
		Keys: []string{
			"status_label", "violator_count", "balance_bond",
			"balance_other", "balance_interest", "total_outstanding",
		},
		Rows: rows,
		Totals: map[string]interface{}{
			"status_label":      "Total",
			"violator_count":    grand.count,
			"balance_bond":      grand.balBond,
			"balance_other":     grand.balOther,
			"balance_interest":  grand.balInt,
			"total_outstanding": grand.totalOut,
		},
	}
}
