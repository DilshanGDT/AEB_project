package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aeb-project/backend/internal/services"
)

type ReportHandler struct {
	DB              *sql.DB
	ViolatorHandler *ViolatorHandler
}

func NewReportHandler(db *sql.DB, vh *ViolatorHandler) *ReportHandler {
	return &ReportHandler{
		DB:              db,
		ViolatorHandler: vh,
	}
}

func parseReportAsAt(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Now(), nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid as_at date format (expected YYYY-MM-DD)")
	}
	return parsed, nil
}

// GetDashboardOverview handles GET /api/dashboard/overview?as_at=YYYY-MM-DD
func (h *ReportHandler) GetDashboardOverview(c *gin.Context) {
	asAtDate, err := parseReportAsAt(c.Query("as_at"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	overview, err := services.BuildDashboardOverview(h.DB, asAtDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build dashboard overview"})
		return
	}

	c.JSON(http.StatusOK, overview)
}

// GetReportTable handles GET /api/reports/:reportId?as_at=YYYY-MM-DD
func (h *ReportHandler) GetReportTable(c *gin.Context) {
	reportID := strings.TrimSpace(c.Param("reportId"))
	asAtDate, err := parseReportAsAt(c.Query("as_at"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	report, err := services.BuildStatutoryReport(h.DB, reportID, asAtDate)
	if err != nil {
		if strings.Contains(err.Error(), "unknown report ID") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate statutory report"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ExportReportPDF handles GET /api/reports/:reportId/export/pdf?as_at=YYYY-MM-DD
func (h *ReportHandler) ExportReportPDF(c *gin.Context) {
	reportID := strings.TrimSpace(c.Param("reportId"))
	asAtDate, err := parseReportAsAt(c.Query("as_at"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var pdfBytes []byte
	if reportID == "dashboard" {
		overview, err := services.BuildDashboardOverview(h.DB, asAtDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute dashboard summary"})
			return
		}
		t7, err := services.BuildStatutoryReport(h.DB, "table-7", asAtDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compute status matrix"})
			return
		}
		pdfBytes, err = services.GenerateDashboardPDF(overview, t7)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to render dashboard PDF"})
			return
		}
	} else {
		report, err := services.BuildStatutoryReport(h.DB, reportID, asAtDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		pdfBytes, err = services.GenerateReportPDF(report)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to render report PDF"})
			return
		}
	}

	filename := fmt.Sprintf("AED_%s_%s.pdf", reportID, asAtDate.Format("2006-01-02"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

// ExportReportXLSX handles GET /api/reports/:reportId/export/xlsx?as_at=YYYY-MM-DD
func (h *ReportHandler) ExportReportXLSX(c *gin.Context) {
	reportID := strings.TrimSpace(c.Param("reportId"))
	asAtDate, err := parseReportAsAt(c.Query("as_at"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	report, err := services.BuildStatutoryReport(h.DB, reportID, asAtDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	xlsxBytes, err := services.GenerateReportXLSX(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate Excel workbook"})
		return
	}

	filename := fmt.Sprintf("AED_%s_%s.xlsx", reportID, asAtDate.Format("2006-01-02"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", xlsxBytes)
}

// ExportIndividualPaymentSheetPDF handles GET /api/violators/:upfNumber/payment-sheet/pdf
func (h *ReportHandler) ExportIndividualPaymentSheetPDF(c *gin.Context) {
	upfNumber := strings.TrimSpace(c.Param("upfNumber"))

	detail, err := h.ViolatorHandler.buildDetailByUPF(upfNumber, time.Now())
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bond violator not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load bond violator details"})
		return
	}

	pdfBytes, err := services.GenerateIndividualPaymentSheetPDF(detail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to render Payment Details PDF"})
		return
	}

	filename := fmt.Sprintf("Payment_Details_UPF_%s.pdf", upfNumber)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
