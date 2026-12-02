import { useEffect, useState } from 'react'
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  RotateCcw,
  Search,
  ShieldAlert,
} from 'lucide-react'
import { apiRequest, ApiError } from '../api/client'
import type { AuditLog, AuditLogsPage as AuditLogsResponse } from '../types/api'

const ACTION_OPTIONS = [
  'LOGIN_SUCCESS',
  'LOGIN_FAILED',
  'LOGOUT',
  'CHANGE_PASSWORD',
  'CREATE_USER',
  'UPDATE_USER',
  'CREATE_AWLR_RATE',
  'UPDATE_AWLR_RATE',
  'BATCH_RECALCULATE_INTEREST',
  'CREATE_VIOLATOR',
  'UPDATE_VIOLATOR',
  'DELETE_VIOLATOR',
  'TRANSFER_TO_OLD',
  'RECALCULATE_INTEREST',
  'CREATE_PAYMENT',
  'UPDATE_PAYMENT',
  'DELETE_PAYMENT',
  'SUBMIT_UPF_APPLICATION',
  'SETTLE_UPF_APPLICATION',
]

const ENTITY_TYPE_OPTIONS = [
  'AUTH',
  'USER',
  'INTEREST_RATE',
  'INTEREST_LEDGER',
  'BOND_VIOLATOR',
  'PAYMENT',
  'UPF_APPLICATION',
]

export function AuditLogsPage() {
  const [data, setData] = useState<AuditLogsResponse | null>(null)
  const [page, setPage] = useState<number>(1)
  const limit = 25

  // Filter States
  const [userEmail, setUserEmail] = useState<string>('')
  const [actionFilter, setActionFilter] = useState<string>('')
  const [entityTypeFilter, setEntityTypeFilter] = useState<string>('')
  const [entityIdentifier, setEntityIdentifier] = useState<string>('')
  const [fromDate, setFromDate] = useState<string>('')
  const [toDate, setToDate] = useState<string>('')

  const [expandedRowId, setExpandedRowId] = useState<number | null>(null)
  const [loading, setLoading] = useState<boolean>(true)
  const [error, setError] = useState<string>('')

  useEffect(() => {
    let active = true
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('limit', String(limit))
    if (userEmail.trim()) params.set('user_email', userEmail.trim())
    if (actionFilter) params.set('action', actionFilter)
    if (entityTypeFilter) params.set('entity_type', entityTypeFilter)
    if (entityIdentifier.trim()) params.set('entity_identifier', entityIdentifier.trim())
    if (fromDate) params.set('from_date', fromDate)
    if (toDate) params.set('to_date', toDate)

    apiRequest<AuditLogsResponse>(`/audit-logs?${params.toString()}`)
      .then((res) => {
        if (!active) return
        setData(res)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load audit logs')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [page, userEmail, actionFilter, entityTypeFilter, entityIdentifier, fromDate, toDate])

  const hasFilters = Boolean(
    userEmail.trim() ||
      actionFilter ||
      entityTypeFilter ||
      entityIdentifier.trim() ||
      fromDate ||
      toDate
  )

  const resetFilters = () => {
    setUserEmail('')
    setActionFilter('')
    setEntityTypeFilter('')
    setEntityIdentifier('')
    setFromDate('')
    setToDate('')
    setPage(1)
  }

  const totalPages = data ? Math.max(1, Math.ceil(data.total / limit)) : 1

  const formatTimestamp = (iso: string) => {
    const dt = new Date(iso)
    if (Number.isNaN(dt.getTime())) return iso
    return dt.toLocaleString('en-GB', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    })
  }

  const hasDiffSnapshots = (log: AuditLog) =>
    log.old_values !== null && log.old_values !== undefined ||
    log.new_values !== null && log.new_values !== undefined

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: '12px',
        }}
      >
        <div>
          <h1 style={{ margin: 0, fontSize: '21px', fontWeight: 700 }}>
            System Audit Logs (Append-Only Trail)
          </h1>
          <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
            Immutable chronological record of all authentication events, violator updates, payments, UPF settlements, and rate changes.
          </p>
        </div>

        <div
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: '6px',
            padding: '6px 12px',
            background: '#fef2f2',
            border: '1px solid #fecaca',
            borderRadius: '6px',
            color: '#991b1b',
            fontSize: '12px',
            fontWeight: 600,
          }}
        >
          <ShieldAlert size={15} />
          Strictly Append-Only (No Edit/Delete Permitted)
        </div>
      </div>

      {/* Filter Bar */}
      <div className="card">
        <div className="form-grid">
          <div className="form-group">
            <label>Administrator Email</label>
            <div style={{ position: 'relative' }}>
              <Search
                size={14}
                color="#64748b"
                style={{ position: 'absolute', left: '10px', top: '10px' }}
              />
              <input
                type="text"
                className="form-control"
                style={{ paddingLeft: '30px', width: '100%' }}
                placeholder="e.g., admin@pdn.ac.lk"
                value={userEmail}
                onChange={(e) => {
                  setUserEmail(e.target.value)
                  setPage(1)
                }}
              />
            </div>
          </div>

          <div className="form-group">
            <label>Action Type</label>
            <select
              className="form-control"
              value={actionFilter}
              onChange={(e) => {
                setActionFilter(e.target.value)
                setPage(1)
              }}
            >
              <option value="">All Actions</option>
              {ACTION_OPTIONS.map((act) => (
                <option key={act} value={act}>
                  {act}
                </option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label>Entity Type</label>
            <select
              className="form-control"
              value={entityTypeFilter}
              onChange={(e) => {
                setEntityTypeFilter(e.target.value)
                setPage(1)
              }}
            >
              <option value="">All Entities</option>
              {ENTITY_TYPE_OPTIONS.map((et) => (
                <option key={et} value={et}>
                  {et}
                </option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label>UPF Number / Entity Identifier</label>
            <input
              type="text"
              className="form-control"
              placeholder="e.g., 11656 or OLD-001"
              value={entityIdentifier}
              onChange={(e) => {
                setEntityIdentifier(e.target.value)
                setPage(1)
              }}
            />
          </div>

          <div className="form-group">
            <label>From Date</label>
            <input
              type="date"
              className="form-control"
              value={fromDate}
              onChange={(e) => {
                setFromDate(e.target.value)
                setPage(1)
              }}
            />
          </div>

          <div className="form-group">
            <label>To Date</label>
            <input
              type="date"
              className="form-control"
              value={toDate}
              onChange={(e) => {
                setToDate(e.target.value)
                setPage(1)
              }}
            />
          </div>
        </div>

        {hasFilters && (
          <div style={{ marginTop: '12px', display: 'flex', justifyContent: 'flex-end' }}>
            <button type="button" className="btn btn-secondary btn-sm" onClick={resetFilters}>
              <RotateCcw size={14} /> Reset Filters
            </button>
          </div>
        )}
      </div>

      {error && <div className="alert-error">{error}</div>}

      {/* Audit Logs Table */}
      <div className="table-wrapper">
        <table className="data-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Timestamp</th>
              <th>User Email</th>
              <th>Role</th>
              <th>Action</th>
              <th>Entity</th>
              <th>Identifier</th>
              <th>Description</th>
              <th>IP Address</th>
              <th className="text-center">Snapshot</th>
            </tr>
          </thead>
          <tbody>
            {loading && !data ? (
              <tr>
                <td colSpan={10} className="text-center" style={{ padding: '24px', color: '#64748b' }}>
                  Loading audit logs...
                </td>
              </tr>
            ) : !data || data.items.length === 0 ? (
              <tr>
                <td colSpan={10} className="text-center" style={{ padding: '24px', color: '#64748b' }}>
                  No audit log entries match the selected filters.
                </td>
              </tr>
            ) : (
              data.items.map((log) => {
                const isExpanded = expandedRowId === log.id
                const canExpand = hasDiffSnapshots(log)
                return (
                  <>
                    <tr key={log.id}>
                      <td>#{log.id}</td>
                      <td style={{ whiteSpace: 'nowrap', fontSize: '12px' }}>
                        {formatTimestamp(log.created_at)}
                      </td>
                      <td style={{ fontWeight: 600 }}>{log.user_email}</td>
                      <td>
                        <span className="badge badge-active">{log.user_role}</span>
                      </td>
                      <td style={{ whiteSpace: 'nowrap' }}>
                        <span
                          className={`badge ${
                            log.action.includes('DELETE') || log.action === 'LOGIN_FAILED'
                              ? 'badge-danger'
                              : 'badge-frozen'
                          }`}
                        >
                          {log.action}
                        </span>
                      </td>
                      <td style={{ whiteSpace: 'nowrap', fontSize: '12px' }}>{log.entity_type}</td>
                      <td style={{ fontWeight: 700, color: '#1e3a8a', whiteSpace: 'nowrap' }}>
                        {log.entity_identifier}
                      </td>
                      <td style={{ maxWidth: '320px' }}>{log.description}</td>
                      <td style={{ fontSize: '12px', color: '#475569' }}>
                        {log.ip_address || '-'}
                      </td>
                      <td className="text-center">
                        {canExpand ? (
                          <button
                            type="button"
                            className="icon-btn"
                            title="Inspect Before/After JSON Snapshot"
                            onClick={() =>
                              setExpandedRowId(isExpanded ? null : log.id)
                            }
                          >
                            {isExpanded ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                          </button>
                        ) : (
                          <span style={{ color: '#94a3b8', fontSize: '12px' }}>-</span>
                        )}
                      </td>
                    </tr>
                    {isExpanded && canExpand && (
                      <tr key={`${log.id}-snapshot`}>
                        <td colSpan={10} style={{ background: '#f8fafc', padding: '14px' }}>
                          <div
                            style={{
                              display: 'grid',
                              gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
                              gap: '12px',
                            }}
                          >
                            <div>
                              <div style={{ fontSize: '11.5px', fontWeight: 700, color: '#991b1b', marginBottom: '4px' }}>
                                Previous Values (old_values)
                              </div>
                              <pre
                                style={{
                                  margin: 0,
                                  padding: '10px',
                                  background: '#ffffff',
                                  border: '1px solid #e2e8f0',
                                  borderRadius: '6px',
                                  fontSize: '11.5px',
                                  maxHeight: '220px',
                                  overflow: 'auto',
                                }}
                              >
                                {log.old_values
                                  ? JSON.stringify(log.old_values, null, 2)
                                  : 'null (New Record)'}
                              </pre>
                            </div>
                            <div>
                              <div style={{ fontSize: '11.5px', fontWeight: 700, color: '#166534', marginBottom: '4px' }}>
                                Recorded Values (new_values)
                              </div>
                              <pre
                                style={{
                                  margin: 0,
                                  padding: '10px',
                                  background: '#ffffff',
                                  border: '1px solid #e2e8f0',
                                  borderRadius: '6px',
                                  fontSize: '11.5px',
                                  maxHeight: '220px',
                                  overflow: 'auto',
                                }}
                              >
                                {log.new_values
                                  ? JSON.stringify(log.new_values, null, 2)
                                  : 'null (Deleted Record)'}
                              </pre>
                            </div>
                          </div>
                        </td>
                      </tr>
                    )}
                  </>
                )
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination Footer */}
      {data && (
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            fontSize: '13px',
            color: '#475569',
          }}
        >
          <div>
            Showing page <strong>{data.page}</strong> of <strong>{totalPages}</strong> ({data.total}{' '}
            total audit records)
          </div>
          <div style={{ display: 'flex', gap: '8px' }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
            >
              <ChevronLeft size={14} /> Previous
            </button>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={page >= totalPages}
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
            >
              Next <ChevronRight size={14} />
            </button>
          </div>
        </div>
      )}
    </div>
  )
}