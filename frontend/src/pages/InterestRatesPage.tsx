import { useEffect, useState, type FormEvent } from 'react'
import { Pencil, Percent, Plus, RefreshCw, Save, X } from 'lucide-react'
import { apiRequest, ApiError } from '../api/client'
import type { AnnualInterestRate } from '../types/api'

export function InterestRatesPage() {
  const [rates, setRates] = useState<AnnualInterestRate[]>([])
  const [loading, setLoading] = useState<boolean>(true)
  const [error, setError] = useState<string>('')
  const [notice, setNotice] = useState<string>('')
  const [reloadTick, setReloadTick] = useState<number>(0)

  // Modal Form State (Add or Edit)
  const [showModal, setShowModal] = useState<boolean>(false)
  const [editingYear, setEditingYear] = useState<number | null>(null)
  const [rateYear, setRateYear] = useState<string>(String(new Date().getFullYear()))
  const [awlrRate, setAwlrRate] = useState<string>('')
  const [circularRef, setCircularRef] = useState<string>('')
  const [effectiveFrom, setEffectiveFrom] = useState<string>('')
  const [saving, setSaving] = useState<boolean>(false)

  const [recalculating, setRecalculating] = useState<boolean>(false)

  useEffect(() => {
    let active = true
    apiRequest<AnnualInterestRate[]>('/settings/interest-rates')
      .then((list) => {
        if (!active) return
        setRates(list)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load interest rates')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadTick])

  const openAddModal = () => {
    const nextYear = rates.length > 0 ? Math.max(...rates.map((r) => r.rate_year)) + 1 : 2026
    setEditingYear(null)
    setRateYear(String(nextYear))
    setAwlrRate('')
    setCircularRef(`UGC Finance Circular Letter No. 01/2024 (CBSL AWLR as at 31.12.${nextYear - 1})`)
    setEffectiveFrom(`${nextYear}-01-01`)
    setError('')
    setShowModal(true)
  }

  const openEditModal = (item: AnnualInterestRate) => {
    setEditingYear(item.rate_year)
    setRateYear(String(item.rate_year))
    setAwlrRate(String(item.awlr_rate))
    setCircularRef(item.circular_ref)
    setEffectiveFrom(item.effective_from)
    setError('')
    setShowModal(true)
  }

  const handleSaveRate = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    setNotice('')

    const yr = Number(rateYear)
    const payload = {
      rate_year: yr,
      awlr_rate: Number(awlrRate),
      circular_ref: circularRef.trim(),
      effective_from: effectiveFrom,
    }

    try {
      if (editingYear !== null) {
        await apiRequest(`/settings/interest-rates/${editingYear}`, {
          method: 'PUT',
          body: JSON.stringify(payload),
        })
        setNotice(`Updated ${editingYear} CBSL AWLR interest rate to ${Number(awlrRate).toFixed(4)}%.`)
      } else {
        await apiRequest('/settings/interest-rates', {
          method: 'POST',
          body: JSON.stringify(payload),
        })
        setNotice(`Configured ${yr} CBSL AWLR interest rate at ${Number(awlrRate).toFixed(4)}%.`)
      }
      setShowModal(false)
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to save interest rate')
    } finally {
      setSaving(false)
    }
  }

  const handleBatchRecalculate = async () => {
    if (
      !window.confirm(
        'Recalculate annual compound interest across all registered bond violators using the configured AWLR table?'
      )
    ) {
      return
    }

    setRecalculating(true)
    setError('')
    setNotice('')
    try {
      const res = await apiRequest<{ message: string; recalculated_count: number }>(
        '/interest/recalculate-all',
        { method: 'POST' }
      )
      setNotice(
        `Batch recalculation completed successfully across ${res.recalculated_count} bond violator accounts.`
      )
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Batch recalculation failed')
    } finally {
      setRecalculating(false)
    }
  }

  return (
    <div style={{ maxWidth: '980px', display: 'flex', flexDirection: 'column', gap: '16px' }}>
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
            Annual CBSL AWLR Interest Rates
          </h1>
          <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
            Configure annual Central Bank of Sri Lanka Average Weighted Lending Rates per UGC Finance Circulars No. 01/2024 & 01/2024(i).
          </p>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px' }}>
          <button
            type="button"
            className="btn btn-navy"
            disabled={recalculating}
            onClick={() => void handleBatchRecalculate()}
          >
            <RefreshCw size={15} />
            {recalculating ? 'Recalculating All...' : 'Recalculate All Violators'}
          </button>

          <button type="button" className="btn btn-primary" onClick={openAddModal}>
            <Plus size={15} /> Add Annual AWLR Rate
          </button>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {notice && <div className="alert-success">{notice}</div>}

      <div className="table-wrapper">
        <table className="data-table">
          <thead>
            <tr>
              <th>Rate Year</th>
              <th className="text-right">CBSL AWLR Rate (%)</th>
              <th>Effective From</th>
              <th>UGC Circular Reference</th>
              <th className="text-center">Actions</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={5} className="text-center" style={{ padding: '22px', color: '#64748b' }}>
                  Loading annual interest rates...
                </td>
              </tr>
            ) : rates.length === 0 ? (
              <tr>
                <td colSpan={5} className="text-center" style={{ padding: '22px', color: '#64748b' }}>
                  No annual interest rates configured yet.
                </td>
              </tr>
            ) : (
              rates.map((item) => (
                <tr key={item.rate_year}>
                  <td style={{ fontWeight: 700, fontSize: '14px' }}>{item.rate_year}</td>
                  <td className="num-cell" style={{ fontWeight: 700, color: '#7a1c1c' }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: '4px' }}>
                      {item.awlr_rate.toFixed(4)} <Percent size={13} />
                    </span>
                  </td>
                  <td>{item.effective_from}</td>
                  <td>{item.circular_ref}</td>
                  <td className="text-center">
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      onClick={() => openEditModal(item)}
                    >
                      <Pencil size={13} /> Edit Rate
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Add / Edit AWLR Rate Modal */}
      {showModal && (
        <div className="modal-backdrop">
          <div className="modal-card" style={{ maxWidth: '470px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h3 style={{ margin: 0 }}>
                {editingYear !== null
                  ? `Edit ${editingYear} CBSL AWLR Interest Rate`
                  : 'Add Annual CBSL AWLR Interest Rate'}
              </h3>
              <button type="button" className="icon-btn" onClick={() => setShowModal(false)}>
                <X size={15} />
              </button>
            </div>

            <form onSubmit={handleSaveRate} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Applicable Calendar Year *</label>
                <input
                  type="number"
                  min={2000}
                  max={2100}
                  className="form-control"
                  value={rateYear}
                  disabled={editingYear !== null}
                  onChange={(e) => setRateYear(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label>CBSL AWLR Rate (%) (As at 31st Dec of Preceding Year) *</label>
                <input
                  type="number"
                  step="0.0001"
                  min="0"
                  max="100"
                  className="form-control"
                  placeholder="e.g., 11.9300"
                  value={awlrRate}
                  onChange={(e) => setAwlrRate(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label>Effective From Date *</label>
                <input
                  type="date"
                  className="form-control"
                  value={effectiveFrom}
                  onChange={(e) => setEffectiveFrom(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label>UGC Circular Reference *</label>
                <input
                  type="text"
                  className="form-control"
                  value={circularRef}
                  onChange={(e) => setCircularRef(e.target.value)}
                  required
                />
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '6px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={saving}
                  onClick={() => setShowModal(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={saving}>
                  <Save size={15} /> {saving ? 'Saving...' : 'Save Rate'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}