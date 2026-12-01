package services

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"

	"aeb-project/backend/internal/models"
)

func formatCellValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case float64:
		return fmt.Sprintf("%.2f", val)
	case int:
		return fmt.Sprintf("%d", val)
	case string:
		return val
	default:
		return fmt.Sprintf("%v", val)
	}
}

func GenerateReportPDF(report *StatutoryReport) ([]byte, error) {
	orientation := "L"
	if len(report.Headers) <= 4 {
		orientation = "P"
	}

	pdf := fpdf.New(orientation, "mm", "A4", "")
	pdf.SetMargins(10, 12, 10)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 6, "UNIVERSITY OF PERADENIYA - ACADEMIC ESTABLISHMENTS DIVISION", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "B", 9.5)
	pdf.MultiCell(0, 5, report.Title, "", "C", false)
	pdf.Ln(3)

	pageW, _ := pdf.GetPageSize()
	usableW := pageW - 20.0
	colCount := len(report.Headers)
	if colCount == 0 {
		colCount = 1
	}
	colW := usableW / float64(colCount)

	// Header Row
	pdf.SetFillColor(30, 58, 138)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 7.5)
	for _, h := range report.Headers {
		pdf.CellFormat(colW, 7, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Data Rows
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Arial", "", 7.5)
	for rIdx, row := range report.Rows {
		fill := rIdx%2 == 1
		if fill {
			pdf.SetFillColor(248, 250, 252)
		}
		for _, key := range report.Keys {
			raw := row[key]
			align := "L"
			if _, isFloat := raw.(float64); isFloat {
				align = "R"
			} else if _, isInt := raw.(int); isInt {
				align = "C"
			}
			txt := formatCellValue(raw)
			if len(txt) > 38 {
				txt = txt[:35] + "..."
			}
			pdf.CellFormat(colW, 6.5, txt, "1", 0, align, fill, 0, "")
		}
		pdf.Ln(-1)
	}

	// Totals Row
	if len(report.Totals) > 0 {
		pdf.SetFillColor(226, 232, 240)
		pdf.SetFont("Arial", "B", 7.5)
		for _, key := range report.Keys {
			raw := report.Totals[key]
			align := "L"
			if _, isFloat := raw.(float64); isFloat {
				align = "R"
			} else if _, isInt := raw.(int); isInt {
				align = "C"
			}
			pdf.CellFormat(colW, 7, formatCellValue(raw), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	if len(report.FooterNotes) > 0 {
		pdf.Ln(3)
		pdf.SetFont("Arial", "I", 7.5)
		for _, note := range report.FooterNotes {
			pdf.MultiCell(0, 4.5, note, "", "L", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func GenerateDashboardPDF(overview *DashboardOverview, table7 *StatutoryReport) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(12, 12, 12)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 7, "UNIVERSITY OF PERADENIYA - ACADEMIC ESTABLISHMENTS DIVISION", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(0, 6, fmt.Sprintf("Bond Violator Liability & Recovery Executive Summary as at %s", overview.AsAtDate), "", 1, "C", false, 0, "")
	pdf.Ln(4)

	kpis := [][2]string{
		{"Active Bond Violators", fmt.Sprintf("%d", overview.TotalActiveViolators)},
		{"Old Bond Violators", fmt.Sprintf("%d", overview.TotalOldViolators)},
		{"Fully Settled Accounts", fmt.Sprintf("%d", overview.FullySettledCount)},
		{"Active Payers vs. Non-Paying", fmt.Sprintf("%d / %d", overview.ActivePayersCount, overview.NonPayingCount)},
		{"Outstanding Bond Value (Rs.)", fmt.Sprintf("%.2f", overview.OutstandingBondValue)},
		{"Outstanding Other Dues (Rs.)", fmt.Sprintf("%.2f", overview.OutstandingOtherDues)},
		{"Outstanding Compound Interest (Rs.)", fmt.Sprintf("%.2f", overview.OutstandingInterest)},
		{"Total Outstanding Liability (Rs.)", fmt.Sprintf("%.2f", overview.TotalOutstandingLiability)},
	}

	pdf.SetFont("Arial", "B", 8.5)
	for i := 0; i < len(kpis); i += 2 {
		pdf.SetFillColor(241, 245, 249)
		pdf.CellFormat(75, 7, kpis[i][0], "1", 0, "L", true, 0, "")
		pdf.CellFormat(60, 7, kpis[i][1], "1", 0, "R", false, 0, "")
		pdf.CellFormat(5, 7, "", "", 0, "C", false, 0, "")
		pdf.CellFormat(75, 7, kpis[i+1][0], "1", 0, "L", true, 0, "")
		pdf.CellFormat(60, 7, kpis[i+1][1], "1", 1, "R", false, 0, "")
	}

	pdf.Ln(6)
	pdf.SetFont("Arial", "B", 9.5)
	pdf.CellFormat(0, 6, table7.Title, "", 1, "L", false, 0, "")
	pdf.Ln(2)

	colWidths := []float64{85, 32, 39, 39, 39, 41}
	pdf.SetFillColor(30, 58, 138)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 7.5)
	for idx, h := range table7.Headers {
		pdf.CellFormat(colWidths[idx], 7, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Arial", "", 7.5)
	for _, row := range table7.Rows {
		for idx, key := range table7.Keys {
			align := "R"
			if idx == 0 {
				align = "L"
			} else if idx == 1 {
				align = "C"
			}
			pdf.CellFormat(colWidths[idx], 6.5, formatCellValue(row[key]), "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
	}

	if len(table7.Totals) > 0 {
		pdf.SetFillColor(226, 232, 240)
		pdf.SetFont("Arial", "B", 7.5)
		for idx, key := range table7.Keys {
			align := "R"
			if idx == 0 {
				align = "L"
			} else if idx == 1 {
				align = "C"
			}
			pdf.CellFormat(colWidths[idx], 7, formatCellValue(table7.Totals[key]), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func GenerateReportXLSX(report *StatutoryReport) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Report"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")

	_ = f.SetCellValue(sheet, "A1", "University of Peradeniya - Academic Establishments Division")
	_ = f.SetCellValue(sheet, "A2", report.Title)

	headerRow := 4
	for cIdx, h := range report.Headers {
		cell, _ := excelize.CoordinatesToCellName(cIdx+1, headerRow)
		_ = f.SetCellValue(sheet, cell, h)
	}

	currRow := headerRow + 1
	for _, row := range report.Rows {
		for cIdx, key := range report.Keys {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, currRow)
			_ = f.SetCellValue(sheet, cell, row[key])
		}
		currRow++
	}

	if len(report.Totals) > 0 {
		for cIdx, key := range report.Keys {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, currRow)
			_ = f.SetCellValue(sheet, cell, report.Totals[key])
		}
		currRow += 2
	}

	for _, note := range report.FooterNotes {
		cell, _ := excelize.CoordinatesToCellName(1, currRow)
		_ = f.SetCellValue(sheet, cell, note)
		currRow++
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateIndividualPaymentSheetPDF produces the printable individual file sheet matching VOP document.jpeg
func GenerateIndividualPaymentSheetPDF(detail *models.BondViolatorDetail) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 14, 15)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 13)
	pdf.CellFormat(0, 8, "Payment Details of Bond Violators", "", 1, "C", false, 0, "")
	pdf.Ln(3)

	optStr := func(p *string) string {
		if p == nil {
			return "-"
		}
		return *p
	}

	upfBalStr := "-"
	if detail.UPFBalance != nil {
		upfBalStr = fmt.Sprintf("Rs. %.2f", *detail.UPFBalance)
		if detail.UPFBalanceAsAtDate != nil {
			upfBalStr += fmt.Sprintf("  (as at %s)", *detail.UPFBalanceAsAtDate)
		}
	}

	gratStr := detail.GratuityEntitlement
	if detail.EstimatedGratuityAmount > 0 {
		gratStr += fmt.Sprintf("  (Rs. %.2f)", detail.EstimatedGratuityAmount)
	}

	bondStr := fmt.Sprintf("Rs. %.2f", detail.EffectiveBondValue)
	if detail.BondValueEffectiveDate != nil {
		bondStr += fmt.Sprintf("  (Effective: %s)", *detail.BondValueEffectiveDate)
	}

	metaRows := [][2]string{
		{"Name", fmt.Sprintf("%s %s %s", detail.Title, detail.Initials, detail.LastName)},
		{"Designation", detail.Designation},
		{"Department", detail.Department},
		{"Faculty", detail.Faculty},
		{"Date of First Appointment", optStr(detail.FirstAppointmentDate)},
		{"VOP Date", optStr(detail.VOPDate)},
		{"UPF Balance", upfBalStr},
		{"UPF No.", detail.UPFNumber},
		{"Gratuity Amount", gratStr},
		{"Bond Value", bondStr},
		{"Other Dues", fmt.Sprintf("Rs. %.2f", detail.OtherDues)},
		{"Total Accrued Interest", fmt.Sprintf("Rs. %.2f", detail.TotalAccruedInterest)},
		{"Total Outstanding Liability", fmt.Sprintf("Rs. %.2f", detail.TotalOutstandingLiability)},
	}

	for _, m := range metaRows {
		pdf.SetFont("Arial", "B", 9.5)
		pdf.CellFormat(58, 6.5, m[0], "", 0, "L", false, 0, "")
		pdf.CellFormat(5, 6.5, ":", "", 0, "C", false, 0, "")
		pdf.SetFont("Arial", "", 9.5)
		pdf.CellFormat(117, 6.5, m[1], "", 1, "L", false, 0, "")
	}

	pdf.Ln(5)

	// Receipt Ledger Table (No., Date, Receipt Number, Payment Type, Amount)
	headers := []string{"No.", "Date", "Receipt Number", "Payment Type", "Amount (Rs.)"}
	widths := []float64{14, 32, 46, 44, 44}

	pdf.SetFillColor(226, 232, 240)
	pdf.SetFont("Arial", "B", 9)
	for i, h := range headers {
		pdf.CellFormat(widths[i], 7.5, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 9)
	totalPaid := 0.0
	rowNum := 0

	for _, p := range detail.Payments {
		rowNum++
		recNo := "-"
		if p.ReceiptNumber != nil && *p.ReceiptNumber != "" {
			recNo = *p.ReceiptNumber
		}
		pType := p.PaymentType
		if !p.ChequeRealised {
			pType += " (Pending Cheque)"
		} else {
			totalPaid = Round2(totalPaid + p.TotalAmount)
		}

		pdf.CellFormat(widths[0], 6.8, fmt.Sprintf("%d", rowNum), "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[1], 6.8, p.PaymentDate, "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[2], 6.8, recNo, "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[3], 6.8, pType, "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[4], 6.8, fmt.Sprintf("%.2f", p.TotalAmount), "1", 1, "R", false, 0, "")
	}

	// Pad remaining blank rows up to at least 15 rows like the physical ledger form
	for rowNum < 15 {
		rowNum++
		pdf.CellFormat(widths[0], 6.5, fmt.Sprintf("%d", rowNum), "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[1], 6.5, "", "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[2], 6.5, "", "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[3], 6.5, "", "1", 0, "L", false, 0, "")
		pdf.CellFormat(widths[4], 6.5, "", "1", 1, "R", false, 0, "")
	}

	pdf.SetFont("Arial", "B", 9.5)
	pdf.SetFillColor(241, 245, 249)
	pdf.CellFormat(widths[0]+widths[1]+widths[2]+widths[3], 7.5, "Total Realised Payments (Rs.)", "1", 0, "C", true, 0, "")
	pdf.CellFormat(widths[4], 7.5, fmt.Sprintf("%.2f", totalPaid), "1", 1, "R", true, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
