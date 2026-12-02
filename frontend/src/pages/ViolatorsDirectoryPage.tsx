import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Check,
  Filter,
  Pencil,
  RotateCcw,
  Search,
  Trash2,
  X,
} from 'lucide-react'
import { apiRequest, ApiError, formatCurrency } from '../api/client'
import { useAuth } from '../context/auth-context'
import type {
  BondViolatorInput,
  BondViolatorSummary,
  FilterOptionsResponse,
  PaymentActivity,
  ViolatorGroup,
} from '../types/api'

type PopoverKey =
  | 'upf'
  | 'cohort'
  | 'designation'
  | 'department'
  | 'faculty'
  | 'vop'
  | 'status'
  | null

const STATUS_NAMES: Record<number, string> = {
  1: '1 - Fully settled',
  2: '2 - Bond settled; dues/int pending',
  3: '3 - Under legal action',
  4: '4 - Partial payments made',
  5: '5 - Recoverable from UPF/Gratuity',
  6: '6 - Bond payment unpaid',
  7: '7 - Deducted from salary',
}

function formatDDMMYYYY(iso?: string | null): string {
  if (!iso) return '-'
  const parts = iso.split('-')
  if (parts.length !== 3) return iso
  return `${parts[2]}/${parts[1]}/${parts[0]}`
}

interface InlineEditDraft {
  payment_activity: PaymentActivity
  violator_group: ViolatorGroup
  designation: string
  department: string
  faculty: string
  status_code: number
  remarks: string
}

export function ViolatorsDirectoryPage() {
  const { canWrite } = useAuth()
  const navigate = useNavigate()

  const [violators, setViolators] = useState<BondViolatorSummary[]>([])
  const [filterOptions, setFilterOptions] = useState<FilterOptionsResponse>({
    designations: [],
    departments: [],
    faculties: [],
    vop_years: [],
  })

  // Filter States
  const [search, setSearch] = useState('')
  const [activityFilter, setActivityFilter] = useState('')
  const [cohortFilter, setCohortFilter] = useState('')
  const [designationFilter, setDesignationFilter] = useState('')
  const [departmentFilter, setDepartmentFilter] = useState('')
  const [facultyFilter, setFacultyFilter] = useState('')
  const [vopYearFilter, setVopYearFilter] = useState('')
  const [vopFromFilter, setVopFromFilter] = useState('')
  const [vopToFilter, setVopToFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [settledFilter, setSettledFilter] = useState('')

  const [openPopover, setOpenPopover] = useState<PopoverKey>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [reloadTick, setReloadTick] = useState(0)

  // Inline Row Editing
  const [editingUPF, setEditingUPF] = useState<string | null>(null)
  const [draft, setDraft] = useState<InlineEditDraft | null>(null)
  const [savingRow, setSavingRow] = useState(false)

  // Delete Confirmation Modal
  const [deleteTarget, setDeleteTarget] = useState<BondViolatorSummary | null>(null)
  const [deleting, setDeleting] = useState(false)

  const tableContainerRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    const handleOutside = (e: MouseEvent) => {
      if (
        tableContainerRef.current &&
        !tableContainerRef.current.contains(e.target as Node)
      ) {
        setOpenPopover(null)
      }
    }
    document.addEventListener('mousedown', handleOutside)
    return () => document.removeEventListener('mousedown', handleOutside)
  }, [])

  useEffect(() => {
    let active = true
    apiRequest<FilterOptionsResponse>('/violators/filter-options')
      .then((opts) => {
        if (active) setFilterOptions(opts)
      })
      .catch(() => {
        // Non-blocking
      })
    return () => {
      active = false
    }
  }, [reloadTick])

  useEffect(() => {
    let active = true
    const params = new URLSearchParams()
    if (search.trim()) params.set('search', search.trim())
    if (activityFilter) params.set('payment_activity', activityFilter)
    if (cohortFilter) params.set('cohort', cohortFilter)
    if (designationFilter) params.set('designation', designationFilter)
    if (departmentFilter) params.set('department', departmentFilter)
    if (facultyFilter) params.set('faculty', facultyFilter)
    if (vopYearFilter) params.set('vop_year', vopYearFilter)
    if (vopFromFilter) params.set('vop_from', vopFromFilter)
    if (vopToFilter) params.set('vop_to', vopToFilter)
    if (statusFilter) params.set('status_code', statusFilter)
    if (settledFilter) params.set('settled', settledFilter)

    const qs = params.toString()
    const path = qs ? `/violators?${qs}` : '/violators'

    apiRequest<BondViolatorSummary[]>(path)
      .then((list) => {
        if (!active) return
        setViolators(list)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load bond violators')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [
    search,
    activityFilter,
    cohortFilter,
    designationFilter,
    departmentFilter,
    facultyFilter,
    vopYearFilter,
    vopFromFilter,
    vopToFilter,
    statusFilter,
    settledFilter,
    reloadTick,
  ])

  const hasActiveFilters = Boolean(
    search.trim() ||
      activityFilter ||
      cohortFilter ||
      designationFilter ||
      departmentFilter ||
      facultyFilter ||
      vopYearFilter ||
      vopFromFilter ||
      vopToFilter ||
      statusFilter ||
      settledFilter
  )

  const resetAllFilters = () => {
    setSearch('')
    setActivityFilter('')
    setCohortFilter('')
    setDesignationFilter('')
    setDepartmentFilter('')
    setFacultyFilter('')
    setVopYearFilter('')
    setVopFromFilter('')
    setVopToFilter('')
    setStatusFilter('')
    setSettledFilter('')
    setOpenPopover(null)
  }

  const startInlineEdit = (v: BondViolatorSummary) => {
    setEditingUPF(v.upf_number)
    setDraft({
      payment_activity: v.payment_activity,
      violator_group: v.violator_group,
      designation: v.designation,
      department: v.department,
      faculty: v.faculty,
      status_code: v.status_code,
      remarks: v.remarks || '',
    })
  }

  const saveInlineEdit = async (v: BondViolatorSummary) => {
    if (!draft) return
    setSavingRow(true)
    setError('')

    const payload: BondViolatorInput = {
      upf_number: v.upf_number,
      violator_group: draft.violator_group,
      payment_activity: draft.payment_activity,
      status_code: draft.status_code,
      action_category: v.action_category,
      title: v.title,
      initials: v.initials,
      last_name: v.last_name,
      nic_number: v.nic_number,
      permanent_address: v.permanent_address,
      designation: draft.designation.trim() || v.designation,
      department: draft.department.trim() || v.department,
      faculty: draft.faculty.trim() || v.faculty,
      first_appointment_date: v.first_appointment_date,
      agreement_date: v.agreement_date,
      bonded_period_start: v.bonded_period_start,
      bonded_period_end: v.bonded_period_end,
      study_type: v.study_type,
      study_country_institute: v.study_country_institute,
      returned_assumed_duty: v.returned_assumed_duty,
      vop_date: v.vop_date,
      nature_of_default: v.nature_of_default,
      initial_bond_value: v.initial_bond_value,
      bond_value_effective_date: v.bond_value_effective_date,
      bond_value_adjustment: v.bond_value_adjustment,
      bond_revision_remarks: v.bond_revision_remarks,
      other_dues: v.other_dues,
      upf_balance: v.upf_balance,
      upf_balance_as_at_date: v.upf_balance_as_at_date,
      gratuity_entitlement: v.gratuity_entitlement,
      estimated_gratuity_amount: v.estimated_gratuity_amount,
      other_recovery_consent: v.other_recovery_consent,
      interest_frozen: v.interest_frozen,
      interest_freeze_reason: v.interest_freeze_reason,
      grace_period_end_date: v.grace_period_end_date,
      interest_freeze_remarks: v.interest_freeze_remarks,
      legal_action_taken: v.legal_action_taken,
      current_action_position: v.current_action_position,
      remarks: draft.remarks.trim() || null,
      sureties: undefined,
    }

    try {
      await apiRequest(`/violators/${encodeURIComponent(v.upf_number)}`, {
        method: 'PUT',
        body: JSON.stringify(payload),
      })
      setEditingUPF(null)
      setDraft(null)
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to save inline edits')
    } finally {
      setSavingRow(false)
    }
  }

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return
    setDeleting(true)
    setError('')
    try {
      await apiRequest(`/violators/${encodeURIComponent(deleteTarget.upf_number)}`, {
        method: 'DELETE',
      })
      setDeleteTarget(null)
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to delete bond violator')
    } finally {
      setDeleting(false)
    }
  }

  const togglePopover = (key: PopoverKey) => {
    setOpenPopover((prev) => (prev === key ? null : key))
  }

  return (
    <div>
      {/* Top Toolbar */}
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: '12px',
          marginBottom: '16px',
        }}
      >
        <div>
          <h1 style={{ margin: 0, fontSize: '21px', fontWeight: 700 }}>
            All Bond Violators Directory (Active & Old)
          </h1>
          <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
            Click any row to open the individual profile, compound interest schedule, UPF applications, and Jan–Dec receipt ledger.
          </p>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '10px' }}>
          <div style={{ position: 'relative' }}>
            <Search
              size={15}
              color="#64748b"
              style={{ position: 'absolute', left: '10px', top: '9px' }}
            />
            <input
              type="text"
              className="form-control"
              style={{ paddingLeft: '32px', width: '250px' }}
              placeholder="Search UPF No. or Last Name..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          {hasActiveFilters && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={resetAllFilters}
            >
              <RotateCcw size={14} />
              Reset All Filters
            </button>
          )}
        </div>
      </div>

      {/* Legend Bar */}
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          gap: '18px',
          alignItems: 'center',
          fontSize: '12.5px',
          color: '#475569',
          marginBottom: '12px',
        }}
      >
        <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
          <span className="activity-dot active" /> Active Payer (Installments / Salary / UPF)
        </span>
        <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
          <span className="activity-dot non-paying" /> Non-Paying / Unreachable Violator
        </span>
        <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
          <span
            style={{
              display: 'inline-block',
              width: '14px',
              height: '14px',
              background: '#dcfce7',
              border: '1px solid #86efac',
              borderRadius: '3px',
            }}
          />
          Fully Settled Account (Total Outstanding = Rs. 0.00)
        </span>
      </div>

      {error && (
        <div className="alert-error" style={{ marginBottom: '14px' }}>
          {error}
        </div>
      )}

      {/* Main Directory Data Table */}
      <div className="table-wrapper" ref={tableContainerRef} style={{ minHeight: '340px' }}>
        <table className="data-table">
          <thead>
            <tr>
              <th>No.</th>
              <th>Title</th>
              <th>Initials & Last Name</th>

              {/* UPF Number Header with Payment Activity Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>UPF Number</span>
                  <button
                    type="button"
                    className={`th-filter-btn${activityFilter ? ' filtered' : ''}`}
                    title="Filter by Payment Activity"
                    onClick={() => togglePopover('upf')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'upf' && (
                    <div className="header-popover">
                      <div className="header-popover-title">Payment Activity</div>
                      <button
                        type="button"
                        className={`popover-option${activityFilter === '' ? ' selected' : ''}`}
                        onClick={() => {
                          setActivityFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Violators
                      </button>
                      <button
                        type="button"
                        className={`popover-option${activityFilter === 'ACTIVE_PAYER' ? ' selected' : ''}`}
                        onClick={() => {
                          setActivityFilter('ACTIVE_PAYER')
                          setOpenPopover(null)
                        }}
                      >
                        <span className="activity-dot active" /> Active Payers (Green Dot)
                      </button>
                      <button
                        type="button"
                        className={`popover-option${activityFilter === 'NON_PAYING' ? ' selected' : ''}`}
                        onClick={() => {
                          setActivityFilter('NON_PAYING')
                          setOpenPopover(null)
                        }}
                      >
                        <span className="activity-dot non-paying" /> Non-Paying (Red Dot)
                      </button>
                    </div>
                  )}
                </div>
              </th>

              {/* Cohort Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>Cohort</span>
                  <button
                    type="button"
                    className={`th-filter-btn${cohortFilter ? ' filtered' : ''}`}
                    title="Filter by Cohort"
                    onClick={() => togglePopover('cohort')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'cohort' && (
                    <div className="header-popover">
                      <div className="header-popover-title">Violator Group</div>
                      <button
                        type="button"
                        className={`popover-option${cohortFilter === '' ? ' selected' : ''}`}
                        onClick={() => {
                          setCohortFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Cohorts
                      </button>
                      <button
                        type="button"
                        className={`popover-option${cohortFilter === 'ACTIVE' ? ' selected' : ''}`}
                        onClick={() => {
                          setCohortFilter('ACTIVE')
                          setOpenPopover(null)
                        }}
                      >
                        Active Violators
                      </button>
                      <button
                        type="button"
                        className={`popover-option${cohortFilter === 'OLD' ? ' selected' : ''}`}
                        onClick={() => {
                          setCohortFilter('OLD')
                          setOpenPopover(null)
                        }}
                      >
                        Old Violators
                      </button>
                    </div>
                  )}
                </div>
              </th>

              {/* Designation Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>Designation</span>
                  <button
                    type="button"
                    className={`th-filter-btn${designationFilter ? ' filtered' : ''}`}
                    title="Filter by Designation"
                    onClick={() => togglePopover('designation')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'designation' && (
                    <div className="header-popover" style={{ maxHeight: '260px', overflowY: 'auto' }}>
                      <div className="header-popover-title">Designation</div>
                      <button
                        type="button"
                        className={`popover-option${designationFilter === '' ? ' selected' : ''}`}
                        onClick={() => {
                          setDesignationFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Designations
                      </button>
                      {filterOptions.designations.map((d) => (
                        <button
                          key={d}
                          type="button"
                          className={`popover-option${designationFilter === d ? ' selected' : ''}`}
                          onClick={() => {
                            setDesignationFilter(d)
                            setOpenPopover(null)
                          }}
                        >
                          {d}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </th>

              {/* Department Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>Department / Division</span>
                  <button
                    type="button"
                    className={`th-filter-btn${departmentFilter ? ' filtered' : ''}`}
                    title="Filter by Department"
                    onClick={() => togglePopover('department')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'department' && (
                    <div className="header-popover" style={{ maxHeight: '260px', overflowY: 'auto' }}>
                      <div className="header-popover-title">Department / Division</div>
                      <button
                        type="button"
                        className={`popover-option${departmentFilter === '' ? ' selected' : ''}`}
                        onClick={() => {
                          setDepartmentFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Departments
                      </button>
                      {filterOptions.departments.map((dept) => (
                        <button
                          key={dept}
                          type="button"
                          className={`popover-option${departmentFilter === dept ? ' selected' : ''}`}
                          onClick={() => {
                            setDepartmentFilter(dept)
                            setOpenPopover(null)
                          }}
                        >
                          {dept}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </th>

              {/* Faculty Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>Faculty</span>
                  <button
                    type="button"
                    className={`th-filter-btn${facultyFilter ? ' filtered' : ''}`}
                    title="Filter by Faculty"
                    onClick={() => togglePopover('faculty')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'faculty' && (
                    <div className="header-popover" style={{ maxHeight: '260px', overflowY: 'auto' }}>
                      <div className="header-popover-title">Faculty</div>
                      <button
                        type="button"
                        className={`popover-option${facultyFilter === '' ? ' selected' : ''}`}
                        onClick={() => {
                          setFacultyFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Faculties
                      </button>
                      {filterOptions.faculties.map((fac) => (
                        <button
                          key={fac}
                          type="button"
                          className={`popover-option${facultyFilter === fac ? ' selected' : ''}`}
                          onClick={() => {
                            setFacultyFilter(fac)
                            setOpenPopover(null)
                          }}
                        >
                          {fac}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </th>

              {/* VOP Date Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>VOP Date</span>
                  <button
                    type="button"
                    className={`th-filter-btn${
                      vopYearFilter || vopFromFilter || vopToFilter ? ' filtered' : ''
                    }`}
                    title="Filter by VOP Year or Date Range"
                    onClick={() => togglePopover('vop')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'vop' && (
                    <div className="header-popover" style={{ minWidth: '240px' }}>
                      <div className="header-popover-title">VOP Date Filter</div>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
                        <div className="form-group">
                          <label>VOP Year</label>
                          <select
                            className="form-control"
                            value={vopYearFilter}
                            onChange={(e) => setVopYearFilter(e.target.value)}
                          >
                            <option value="">All Years</option>
                            {filterOptions.vop_years.map((yr) => (
                              <option key={yr} value={String(yr)}>
                                {yr}
                              </option>
                            ))}
                          </select>
                        </div>
                        <div className="form-group">
                          <label>From Date</label>
                          <input
                            type="date"
                            className="form-control"
                            value={vopFromFilter}
                            onChange={(e) => setVopFromFilter(e.target.value)}
                          />
                        </div>
                        <div className="form-group">
                          <label>To Date</label>
                          <input
                            type="date"
                            className="form-control"
                            value={vopToFilter}
                            onChange={(e) => setVopToFilter(e.target.value)}
                          />
                        </div>
                        <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '4px' }}>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => {
                              setVopYearFilter('')
                              setVopFromFilter('')
                              setVopToFilter('')
                            }}
                          >
                            Clear
                          </button>
                          <button
                            type="button"
                            className="btn btn-primary btn-sm"
                            onClick={() => setOpenPopover(null)}
                          >
                            Done
                          </button>
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              </th>

              <th className="text-right">Bond Value (Rs.)</th>
              <th className="text-right">Recovery of Bond (Rs.)</th>
              <th className="text-right">Pending UPF Offset (Rs.)</th>
              <th className="text-right">Balance Bond Value (Rs.)</th>
              <th className="text-right">Other Dues (Rs.)</th>
              <th className="text-right">Recovery Other Dues (Rs.)</th>
              <th className="text-right">Balance Other Dues (Rs.)</th>
              <th className="text-right">Principal + Other Bal. (Rs.)</th>
              <th className="text-right">Accrued Interest (Rs.)</th>
              <th className="text-right">Recovery Interest (Rs.)</th>
              <th className="text-right">Balance Interest (Rs.)</th>
              <th className="text-right">Total Outstanding (Rs.)</th>

              {/* AED Status Header Filter */}
              <th>
                <div className="th-filter-wrap">
                  <span>AED Status</span>
                  <button
                    type="button"
                    className={`th-filter-btn${statusFilter || settledFilter ? ' filtered' : ''}`}
                    title="Filter by AED Status or Settlement"
                    onClick={() => togglePopover('status')}
                  >
                    <Filter size={12} />
                  </button>
                  {openPopover === 'status' && (
                    <div className="header-popover" style={{ right: 0, left: 'auto', minWidth: '250px' }}>
                      <div className="header-popover-title">AED Recovery Status</div>
                      <button
                        type="button"
                        className={`popover-option${!statusFilter && !settledFilter ? ' selected' : ''}`}
                        onClick={() => {
                          setStatusFilter('')
                          setSettledFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        All Statuses
                      </button>
                      <button
                        type="button"
                        className={`popover-option${settledFilter === 'true' ? ' selected' : ''}`}
                        onClick={() => {
                          setSettledFilter('true')
                          setStatusFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        Settled Accounts (Rs. 0.00)
                      </button>
                      <button
                        type="button"
                        className={`popover-option${settledFilter === 'false' ? ' selected' : ''}`}
                        onClick={() => {
                          setSettledFilter('false')
                          setStatusFilter('')
                          setOpenPopover(null)
                        }}
                      >
                        Unsettled Accounts (&gt; Rs. 0.00)
                      </button>
                      <div style={{ borderTop: '1px solid #e2e8f0', margin: '4px 0' }} />
                      {[1, 2, 3, 4, 5, 6, 7].map((code) => (
                        <button
                          key={code}
                          type="button"
                          className={`popover-option${statusFilter === String(code) ? ' selected' : ''}`}
                          onClick={() => {
                            setStatusFilter(String(code))
                            setSettledFilter('')
                            setOpenPopover(null)
                          }}
                        >
                          {STATUS_NAMES[code]}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </th>

              <th>Remarks</th>
              {canWrite && <th className="text-center">Actions</th>}
            </tr>
          </thead>

          <tbody>
            {loading ? (
              <tr>
                <td colSpan={canWrite ? 24 : 23} className="text-center" style={{ padding: '24px', color: '#64748b' }}>
                  Loading bond violator records...
                </td>
              </tr>
            ) : violators.length === 0 ? (
              <tr>
                <td colSpan={canWrite ? 24 : 23} className="text-center" style={{ padding: '24px', color: '#64748b' }}>
                  No bond violators match the selected filters.
                </td>
              </tr>
            ) : (
              violators.map((v, idx) => {
                const isEditing = editingUPF === v.upf_number && draft !== null
                return (
                  <tr
                    key={v.id}
                    className={v.is_fully_settled ? 'row-settled' : undefined}
                    style={{ cursor: isEditing ? 'default' : 'pointer' }}
                    onClick={() => {
                      if (!isEditing) {
                        navigate(`/violators/${encodeURIComponent(v.upf_number)}`)
                      }
                    }}
                  >
                    <td className="text-center">{idx + 1}</td>
                    <td>{v.title}</td>
                    <td style={{ whiteSpace: 'nowrap', fontWeight: 600 }}>
                      {v.initials} {v.last_name}
                    </td>

                    {/* UPF Number + Payment Activity Indicator Dot */}
                    <td style={{ whiteSpace: 'nowrap' }}>
                      <div style={{ display: 'inline-flex', alignItems: 'center', gap: '7px' }}>
                        {isEditing ? (
                          <select
                            className="inline-input"
                            value={draft.payment_activity}
                            onClick={(e) => e.stopPropagation()}
                            onChange={(e) =>
                              setDraft({
                                ...draft,
                                payment_activity: e.target.value as PaymentActivity,
                              })
                            }
                          >
                            <option value="ACTIVE_PAYER">Green (Active)</option>
                            <option value="NON_PAYING">Red (Non-Paying)</option>
                          </select>
                        ) : (
                          <span
                            className={`activity-dot ${
                              v.payment_activity === 'ACTIVE_PAYER' ? 'active' : 'non-paying'
                            }`}
                            title={
                              v.payment_activity === 'ACTIVE_PAYER'
                                ? 'Active Payer'
                                : 'Non-Paying / Unreachable'
                            }
                          />
                        )}
                        <strong style={{ color: '#1e3a8a' }}>{v.upf_number}</strong>
                      </div>
                    </td>

                    {/* Cohort */}
                    <td>
                      {isEditing ? (
                        <select
                          className="inline-input"
                          value={draft.violator_group}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({
                              ...draft,
                              violator_group: e.target.value as ViolatorGroup,
                            })
                          }
                        >
                          <option value="ACTIVE">ACTIVE</option>
                          <option value="OLD">OLD</option>
                        </select>
                      ) : (
                        <span
                          className={`badge ${
                            v.violator_group === 'ACTIVE' ? 'badge-active' : 'badge-old'
                          }`}
                        >
                          {v.violator_group}
                        </span>
                      )}
                    </td>

                    {/* Designation */}
                    <td>
                      {isEditing ? (
                        <input
                          type="text"
                          className="inline-input"
                          value={draft.designation}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({ ...draft, designation: e.target.value })
                          }
                        />
                      ) : (
                        v.designation
                      )}
                    </td>

                    {/* Department */}
                    <td>
                      {isEditing ? (
                        <input
                          type="text"
                          className="inline-input"
                          value={draft.department}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({ ...draft, department: e.target.value })
                          }
                        />
                      ) : (
                        v.department
                      )}
                    </td>

                    {/* Faculty */}
                    <td>
                      {isEditing ? (
                        <input
                          type="text"
                          className="inline-input"
                          value={draft.faculty}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({ ...draft, faculty: e.target.value })
                          }
                        />
                      ) : (
                        v.faculty
                      )}
                    </td>

                    <td style={{ whiteSpace: 'nowrap' }}>{formatDDMMYYYY(v.vop_date)}</td>
                    <td className="num-cell">{formatCurrency(v.effective_bond_value)}</td>
                    <td className="num-cell">{formatCurrency(v.recovery_bond_value)}</td>
                    <td className="num-cell">{formatCurrency(v.pending_upf_offset)}</td>
                    <td className="num-cell">{formatCurrency(v.balance_bond_value)}</td>
                    <td className="num-cell">{formatCurrency(v.other_dues)}</td>
                    <td className="num-cell">{formatCurrency(v.recovery_other_dues)}</td>
                    <td className="num-cell">{formatCurrency(v.balance_other_dues)}</td>
                    <td className="num-cell">{formatCurrency(v.principal_plus_other_dues_balance)}</td>
                    <td className="num-cell">{formatCurrency(v.total_accrued_interest)}</td>
                    <td className="num-cell">{formatCurrency(v.recovery_interest)}</td>
                    <td className="num-cell">{formatCurrency(v.balance_interest)}</td>
                    <td className="num-cell" style={{ fontWeight: 700 }}>
                      {formatCurrency(v.total_outstanding_liability)}
                    </td>

                    {/* AED Status */}
                    <td style={{ whiteSpace: 'nowrap' }}>
                      {isEditing ? (
                        <select
                          className="inline-input"
                          value={draft.status_code}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({ ...draft, status_code: Number(e.target.value) })
                          }
                        >
                          {[1, 2, 3, 4, 5, 6, 7].map((c) => (
                            <option key={c} value={c}>
                              {STATUS_NAMES[c]}
                            </option>
                          ))}
                        </select>
                      ) : v.is_fully_settled ? (
                        <span className="badge badge-settled">1 - Fully Settled</span>
                      ) : (
                        STATUS_NAMES[v.status_code] || v.status_code
                      )}
                    </td>

                    {/* Remarks */}
                    <td style={{ maxWidth: '220px' }}>
                      {isEditing ? (
                        <input
                          type="text"
                          className="inline-input"
                          value={draft.remarks}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) =>
                            setDraft({ ...draft, remarks: e.target.value })
                          }
                        />
                      ) : (
                        v.remarks || '-'
                      )}
                    </td>

                    {/* Row Actions (Hidden for BURSAR) */}
                    {canWrite && (
                      <td
                        className="text-center"
                        style={{ whiteSpace: 'nowrap' }}
                        onClick={(e) => e.stopPropagation()}
                      >
                        {isEditing ? (
                          <div style={{ display: 'inline-flex', gap: '6px' }}>
                            <button
                              type="button"
                              className="icon-btn save"
                              title="Save Changes"
                              disabled={savingRow}
                              onClick={() => void saveInlineEdit(v)}
                            >
                              <Check size={14} />
                            </button>
                            <button
                              type="button"
                              className="icon-btn"
                              title="Cancel"
                              onClick={() => {
                                setEditingUPF(null)
                                setDraft(null)
                              }}
                            >
                              <X size={14} />
                            </button>
                          </div>
                        ) : (
                          <div style={{ display: 'inline-flex', gap: '6px' }}>
                            <button
                              type="button"
                              className="icon-btn"
                              title="Inline Edit Row"
                              onClick={() => startInlineEdit(v)}
                            >
                              <Pencil size={14} />
                            </button>
                            <button
                              type="button"
                              className="icon-btn danger"
                              title="Delete Bond Violator"
                              onClick={() => setDeleteTarget(v)}
                            >
                              <Trash2 size={14} />
                            </button>
                          </div>
                        )}
                      </td>
                    )}
                  </tr>
                )
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Delete Confirmation Modal */}
      {deleteTarget && (
        <div className="modal-backdrop">
          <div className="modal-card" style={{ maxWidth: '430px' }}>
            <h3 style={{ marginTop: 0, marginBottom: '8px', color: '#dc2626' }}>
              Confirm Bond Violator Deletion
            </h3>
            <p style={{ color: '#475569', marginTop: 0, marginBottom: '18px' }}>
              Are you sure you want to delete{' '}
              <strong>
                {deleteTarget.title} {deleteTarget.initials} {deleteTarget.last_name}
              </strong>{' '}
              (UPF No: <strong>{deleteTarget.upf_number}</strong>)? This action will be recorded in the permanent audit log.
            </p>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
              <button
                type="button"
                className="btn btn-secondary"
                disabled={deleting}
                onClick={() => setDeleteTarget(null)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-danger"
                disabled={deleting}
                onClick={() => void handleConfirmDelete()}
              >
                {deleting ? 'Deleting...' : 'Delete Record'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}