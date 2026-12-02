import { useEffect, useState } from 'react'
import { Calendar, Download, FileSpreadsheet } from 'lucide-react'
import { apiRequest, ApiError, downloadBinaryFile, formatCurrency } from '../api/client'
import type { DashboardOverview, StatutoryReport } from '../types/api'

type ReportId = 'table-7' | 'table-1' | 'table-2' | 'table-3' | 'table-4' | 'table-5' | 'table-6'

const REPORT_OPTIONS: { id: ReportId; label: string }[] = [
  { id: 'table-7', label: 'Table 7: Active Violators Matrix (Default)' },
  { id: 'table-1', label: 'Table 1: Annual Liability Trend' },
  { id: 'table-2', label: 'Table 2: Active vs. Old Overview' },
  { id: 'table-3', label: 'Table 3: Status of Active Bond (1–7)' },
  { id: 'table-4', label: 'Table 4: UGC Annex I Summary' },
  { id: 'table-5', label: 'Table 5: Old Violators Schedule' },
  { id: 'table-6', label: 'Table 6: Old Violators Summary' },
]

const INTEGER_KEYS = new Set([
  'no',
  'status_code',
  'violator_count',
  'additions',
  'settled_count',
  'total_violators',
  'settled_violators',
  'remaining',
  'fully_recovered',
])

export function DashboardPage() {
  const todayISO = new Date().toISOString().slice(0, 10)
  const [asAtDate, setAsAtDate] = useState<string>(todayISO)
  const [selectedReport, setSelectedReport] = useState<ReportId>('table-7')

  const [overview, setOverview] = useState<DashboardOverview | null>(null)
  const [report, setReport] = useState<StatutoryReport | null>(null)
  const [loading, setLoading] = useState<boolean>(true)
  const [exporting, setExporting] = useState<boolean>(false)
  const [error, setError] = useState<string>('')

  useEffect(() => {
    let active = true
    Promise.all([
      apiRequest<DashboardOverview>(`/dashboard/overview?as_at=${asAtDate}`),
      apiRequest<StatutoryReport>(`/reports/${selectedReport}?as_at=${asAtDate}`),
    ])
      .then(([ov, rep]) => {
        if (!active) return
        setOverview(ov)
        setReport(rep)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load dashboard data')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [asAtDate, selectedReport])

  const handleDateChange = (newDate: string) => {
    if (!newDate) return
    setLoading(true)
    setAsAtDate(newDate)
  }

  const handleSelectReport = (repId: ReportId) => {
    if (repId === selectedReport) return
    setLoading(true)
    setSelectedReport(repId)
  }

  const handleExport = async (path: string, fallbackName: string) => {
    setExporting(true)
    setError('')
    try {
      await downloadBinaryFile(path, fallbackName)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Export failed')
    } finally {
      setExporting(false)
    }
  }

  const renderCell = (key: string, val: unknown) => {
    if (val === null || val === undefined || val === '') {
      return '-'
    }
    if (typeof val === 'number') {
      if (INTEGER_KEYS.has(key)) {
        return val.toLocaleString('en-US')
      }
      return formatCurrency(val)
    }
    return String(val)
  }

  const isNumericCol = (key: string, sampleVal: unknown) => {
    return typeof sampleVal === 'number' && !INTEGER_KEYS.has(key)
  }

  const maxStatusCount = overview
    ? Math.max(1, ...overview.status_distribution.map((s) => s.count))
    : 1

  const totalOut = overview?.total_outstanding_liability || 0
  const bondPct = totalOut > 0 ? ((overview?.outstanding_bond_value || 0) / totalOut) * 100 : 0
  const otherPct = totalOut > 0 ? ((overview?.outstanding_other_dues || 0) / totalOut) * 100 : 0
  const intPct = totalOut > 0 ? ((overview?.outstanding_interest || 0) / totalOut) * 100 : 0

  return (
    <div>
      {/* Header & Global As At Date Selector */}
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: '14px',
          marginBottom: '18px',
        }}
      >
        <div>
          <h1 style={{ margin: 0, fontSize: '21px', fontWeight: 700 }}>
            Dashboard Summaries & Statutory Reports
          </h1>
          <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
            Real-time bond recovery metrics and UGC/Audit schedules computed as at {asAtDate}
          </p>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '10px' }}>
          <label
            htmlFor="asAtDatePicker"
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: '6px',
              background: '#ffffff',
              border: '1px solid #cbd5e1',
              borderRadius: '6px',
              padding: '6px 10px',
              fontWeight: 600,
              fontSize: '13px',
            }}
          >
            <Calendar size={15} color="#7a1c1c" />
            <span>As At Date:</span>
            <input
              id="asAtDatePicker"
              type="date"
              value={asAtDate}
              onChange={(e) => handleDateChange(e.target.value)}
              style={{ border: 'none', outline: 'none', fontWeight: 600, color: '#0f172a' }}
            />
          </label>

          <button
            type="button"
            className="btn btn-primary"
            disabled={exporting}
            onClick={() =>
              void handleExport(
                `/reports/dashboard/export/pdf?as_at=${asAtDate}`,
                `AED_Dashboard_${asAtDate}.pdf`
              )
            }
          >
            <Download size={15} />
            Export Summary PDF
          </button>
        </div>
      </div>

      {error && (
        <div className="alert-error" style={{ marginBottom: '16px' }}>
          {error}
        </div>
      )}

      {/* Summary KPI Cards */}
      {overview && (
        <>
          <div className="kpi-grid">
            <div className="kpi-card">
              <div className="kpi-label">Registered Violators</div>
              <div className="kpi-value">
                {overview.total_active_violators + overview.total_old_violators}
              </div>
              <div className="kpi-sub">
                Active: <strong>{overview.total_active_violators}</strong> | Old:{' '}
                <strong>{overview.total_old_violators}</strong>
              </div>
            </div>

            <div className="kpi-card green">
              <div className="kpi-label">Settlement & Payment Activity</div>
              <div className="kpi-value">{overview.fully_settled_count} Settled</div>
              <div className="kpi-sub">
                <span style={{ color: '#16a34a', fontWeight: 700 }}>●</span> Active Payers:{' '}
                <strong>{overview.active_payers_count}</strong> |{' '}
                <span style={{ color: '#dc2626', fontWeight: 700 }}>●</span> Non-Paying:{' '}
                <strong>{overview.non_paying_count}</strong>
              </div>
            </div>

            <div className="kpi-card navy">
              <div className="kpi-label">Outstanding Principal & Dues</div>
              <div className="kpi-value">
                Rs. {formatCurrency(overview.outstanding_bond_value + overview.outstanding_other_dues)}
              </div>
              <div className="kpi-sub">
                Bond: Rs. {formatCurrency(overview.outstanding_bond_value)} | Dues: Rs.{' '}
                {formatCurrency(overview.outstanding_other_dues)}
              </div>
            </div>

            <div className="kpi-card amber">
              <div className="kpi-label">Total Outstanding Liability</div>
              <div className="kpi-value">
                Rs. {formatCurrency(overview.total_outstanding_liability)}
              </div>
              <div className="kpi-sub">
                Includes Accrued Interest: Rs. {formatCurrency(overview.outstanding_interest)}
              </div>
            </div>
          </div>

          {/* Visual Analytical Charts */}
          <div className="charts-grid">
            {/* Chart 1: Active Violators by AED Recovery Status (1-7) */}
            <div className="card">
              <h3 style={{ margin: '0 0 12px', fontSize: '15px' }}>
                Active Violators Distribution by AED Status (1–7)
              </h3>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '9px' }}>
                {overview.status_distribution.map((item) => {
                  const pct = Math.round((item.count / maxStatusCount) * 100)
                  return (
                    <div key={item.status_code}>
                      <div
                        style={{
                          display: 'flex',
                          justifyContent: 'space-between',
                          fontSize: '12px',
                          marginBottom: '3px',
                        }}
                      >
                        <span style={{ fontWeight: 600 }}>{item.label}</span>
                        <span style={{ color: '#475569', fontVariantNumeric: 'tabular-nums' }}>
                          {item.count} ({formatCurrency(item.total_liability)})
                        </span>
                      </div>
                      <div
                        style={{
                          height: '8px',
                          background: '#e2e8f0',
                          borderRadius: '999px',
                          overflow: 'hidden',
                        }}
                      >
                        <div
                          style={{
                            width: `${pct}%`,
                            height: '100%',
                            background: item.status_code === 1 ? '#16a34a' : '#1e3a8a',
                            borderRadius: '999px',
                            transition: 'width 0.3s ease',
                          }}
                        />
                      </div>
                    </div>
                  )
                })}
              </div>
            </div>

            {/* Chart 2: 3-Bucket Outstanding Liability Composition */}
            <div className="card">
              <h3 style={{ margin: '0 0 12px', fontSize: '15px' }}>
                Outstanding Liability Composition (3 Financial Buckets)
              </h3>

              <div
                style={{
                  height: '22px',
                  borderRadius: '8px',
                  overflow: 'hidden',
                  display: 'flex',
                  background: '#e2e8f0',
                  marginBottom: '16px',
                }}
              >
                <div
                  title={`Balance Bond Value: ${bondPct.toFixed(1)}%`}
                  style={{ width: `${bondPct}%`, background: '#7a1c1c' }}
                />
                <div
                  title={`Balance Other Dues: ${otherPct.toFixed(1)}%`}
                  style={{ width: `${otherPct}%`, background: '#d97706' }}
                />
                <div
                  title={`Balance Compound Interest: ${intPct.toFixed(1)}%`}
                  style={{ width: `${intPct}%`, background: '#1e3a8a' }}
                />
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: '10px', fontSize: '13px' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>
                    <strong style={{ color: '#7a1c1c' }}>■</strong> Balance Bond Value (Principal)
                  </span>
                  <span style={{ fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
                    Rs. {formatCurrency(overview.outstanding_bond_value)} ({bondPct.toFixed(1)}%)
                  </span>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>
                    <strong style={{ color: '#d97706' }}>■</strong> Balance Other Dues
                  </span>
                  <span style={{ fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
                    Rs. {formatCurrency(overview.outstanding_other_dues)} ({otherPct.toFixed(1)}%)
                  </span>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>
                    <strong style={{ color: '#1e3a8a' }}>■</strong> Balance Compound Interest
                  </span>
                  <span style={{ fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
                    Rs. {formatCurrency(overview.outstanding_interest)} ({intPct.toFixed(1)}%)
                  </span>
                </div>
              </div>
            </div>
          </div>
        </>
      )}

      {/* Statutory Report Tables 1-7 Section */}
      <div className="card">
        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: '12px',
            marginBottom: '12px',
          }}
        >
          <h2 style={{ margin: 0, fontSize: '17px' }}>Statutory UGC & Audit Report Schedules</h2>

          <div style={{ display: 'flex', gap: '8px' }}>
            <button
              type="button"
              className="btn btn-navy btn-sm"
              disabled={exporting || loading}
              onClick={() =>
                void handleExport(
                  `/reports/${selectedReport}/export/pdf?as_at=${asAtDate}`,
                  `AED_${selectedReport}_${asAtDate}.pdf`
                )
              }
            >
              <Download size={14} />
              Export PDF
            </button>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={exporting || loading}
              onClick={() =>
                void handleExport(
                  `/reports/${selectedReport}/export/xlsx?as_at=${asAtDate}`,
                  `AED_${selectedReport}_${asAtDate}.xlsx`
                )
              }
            >
              <FileSpreadsheet size={14} />
              Export Excel (.xlsx)
            </button>
          </div>
        </div>

        {/* Report Selector Tabs */}
        <div className="report-tabs">
          {REPORT_OPTIONS.map((opt) => (
            <button
              key={opt.id}
              type="button"
              className={`report-tab-btn${selectedReport === opt.id ? ' active' : ''}`}
              onClick={() => handleSelectReport(opt.id)}
            >
              {opt.label}
            </button>
          ))}
        </div>

        {loading && !report ? (
          <p style={{ color: '#475569' }}>Loading statutory report...</p>
        ) : report ? (
          <div>
            <div
              style={{
                background: '#f8fafc',
                border: '1px solid #e2e8f0',
                borderRadius: '6px',
                padding: '10px 14px',
                marginBottom: '12px',
              }}
            >
              <div style={{ fontSize: '11.5px', fontWeight: 700, color: '#1e3a8a', textTransform: 'uppercase' }}>
                {report.subtitle}
              </div>
              <div style={{ fontSize: '14px', fontWeight: 700, color: '#0f172a', marginTop: '2px' }}>
                {report.title}
              </div>
            </div>

            <div className="table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    {report.headers.map((header, i) => {
                      const key = report.keys[i]
                      const sample = report.rows[0]?.[key] ?? report.totals?.[key]
                      const right = isNumericCol(key, sample)
                      const center = INTEGER_KEYS.has(key)
                      return (
                        <th
                          key={key}
                          className={right ? 'text-right' : center ? 'text-center' : ''}
                        >
                          {header}
                        </th>
                      )
                    })}
                  </tr>
                </thead>
                <tbody>
                  {report.rows.length === 0 ? (
                    <tr>
                      <td colSpan={report.headers.length} className="text-center" style={{ padding: '20px', color: '#64748b' }}>
                        No records found for this report criteria as at {asAtDate}.
                      </td>
                    </tr>
                  ) : (
                    report.rows.map((row, rIdx) => (
                      <tr key={rIdx}>
                        {report.keys.map((key) => {
                          const val = row[key]
                          const right = isNumericCol(key, val)
                          const center = INTEGER_KEYS.has(key)
                          return (
                            <td
                              key={key}
                              className={right ? 'num-cell' : center ? 'text-center' : ''}
                            >
                              {renderCell(key, val)}
                            </td>
                          )
                        })}
                      </tr>
                    ))
                  )}

                  {report.totals && (
                    <tr className="totals-row">
                      {report.keys.map((key) => {
                        const val = report.totals?.[key]
                        const right = isNumericCol(key, val)
                        const center = INTEGER_KEYS.has(key)
                        return (
                          <td
                            key={key}
                            className={right ? 'num-cell' : center ? 'text-center' : ''}
                          >
                            {renderCell(key, val)}
                          </td>
                        )
                      })}
                    </tr>
                  )}
                </tbody>
              </table>
            </div>

            {report.footer_notes && report.footer_notes.length > 0 && (
              <div
                style={{
                  marginTop: '10px',
                  padding: '8px 12px',
                  background: '#fffbeb',
                  border: '1px solid #fde68a',
                  borderRadius: '6px',
                  fontSize: '12.5px',
                  color: '#92400e',
                }}
              >
                {report.footer_notes.map((note, idx) => (
                  <div key={idx}>{note}</div>
                ))}
              </div>
            )}
          </div>
        ) : null}
      </div>
    </div>
  )
}