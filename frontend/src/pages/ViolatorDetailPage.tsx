import { useEffect, useState, type FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import {
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Download,
  Pencil,
  Plus,
  RefreshCw,
  Save,
  Trash2,
  X,
} from 'lucide-react'
import { apiRequest, ApiError, downloadBinaryFile, formatCurrency } from '../api/client'
import { useAuth } from '../context/auth-context'
import type {
  BondViolatorDetail,
  BondViolatorInput,
  GratuityEntitlement,
  InterestFreezeReason,
  PaymentActivity,
  PaymentReceipt,
  PaymentType,
  Surety,
  UpfApplication,
  ViolatorGroup,
  YearlyPaymentsResponse,
} from '../types/api'

const MONTH_LABELS = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
]

const AED_STATUS_OPTIONS = [
  { code: 1, label: '1 - Fully settled' },
  { code: 2, label: '2 - Bond value settled; other dues and/or interest pending' },
  { code: 3, label: '3 - Under legal action (interest frozen)' },
  { code: 4, label: '4 - Partial payments made' },
  { code: 5, label: '5 - Recoverable from UPF / Pension / Gratuity balance' },
  { code: 6, label: '6 - Bond payment unpaid' },
  { code: 7, label: '7 - Deducted from monthly salary (interest frozen)' },
]

const UGC_ACTION_OPTIONS = [
  { code: '01', label: '01 - Settled during the year' },
  { code: '02', label: '02 - Recovering in progress' },
  { code: '03', label: '03 - Action taken by the university' },
  { code: '04', label: '04 - Court Case' },
  { code: '05', label: '05 - Pending Legal actions' },
  { code: '06', label: '06 - No Response / Address cannot be traced' },
  { code: '07', label: '07 - Other' },
]

export function ViolatorDetailPage() {
  const { upfNumber } = useParams<{ upfNumber: string }>()
  const navigate = useNavigate()
  const { canWrite } = useAuth()

  const decodedUPF = decodeURIComponent(upfNumber || '')

  const [detail, setDetail] = useState<BondViolatorDetail | null>(null)
  const [selectedYear, setSelectedYear] = useState<number>(new Date().getFullYear())
  const [yearlyPayments, setYearlyPayments] = useState<YearlyPaymentsResponse | null>(null)

  const [loading, setLoading] = useState<boolean>(true)
  const [error, setError] = useState<string>('')
  const [notice, setNotice] = useState<string>('')
  const [reloadTick, setReloadTick] = useState<number>(0)

  // Top Profile Edit Mode
  const [editingProfile, setEditingProfile] = useState<boolean>(false)
  const [savingProfile, setSavingProfile] = useState<boolean>(false)
  const [editTitle, setEditTitle] = useState('')
  const [editInitials, setEditInitials] = useState('')
  const [editLastName, setEditLastName] = useState('')
  const [editUPF, setEditUPF] = useState('')
  const [editCohort, setEditCohort] = useState<ViolatorGroup>('ACTIVE')
  const [editActivity, setEditActivity] = useState<PaymentActivity>('NON_PAYING')
  const [editStatus, setEditStatus] = useState<number>(6)
  const [editActionCat, setEditActionCat] = useState<string>('03')
  const [editDesignation, setEditDesignation] = useState('')
  const [editDepartment, setEditDepartment] = useState('')
  const [editFaculty, setEditFaculty] = useState('')
  const [editFirstAppt, setEditFirstAppt] = useState('')
  const [editVOPDate, setEditVOPDate] = useState('')
  const [editInitBond, setEditInitBond] = useState('0')
  const [editBondEffDate, setEditBondEffDate] = useState('')
  const [editBondAdj, setEditBondAdj] = useState('0')
  const [editBondRevRem, setEditBondRevRem] = useState('')
  const [editOtherDues, setEditOtherDues] = useState('0')
  const [editUPFBal, setEditUPFBal] = useState('')
  const [editUPFAsAt, setEditUPFAsAt] = useState('')
  const [editGratEnt, setEditGratEnt] = useState<GratuityEntitlement>('UNKNOWN')
  const [editGratAmt, setEditGratAmt] = useState('0')
  const [editConsent, setEditConsent] = useState('')
  const [editIntFrozen, setEditIntFrozen] = useState(false)
  const [editFreezeReason, setEditFreezeReason] = useState<InterestFreezeReason>('NONE')
  const [editGraceEnd, setEditGraceEnd] = useState('')
  const [editFreezeRem, setEditFreezeRem] = useState('')
  const [editLegalPos, setEditLegalPos] = useState('')
  const [editRemarks, setEditRemarks] = useState('')
  const [editSureties, setEditSureties] = useState<Surety[]>([])

  // Transfer to Old Modal
  const [showTransferModal, setShowTransferModal] = useState(false)
  const [transferDate, setTransferDate] = useState(new Date().toISOString().slice(0, 10))
  const [transferRemarks, setTransferRemarks] = useState('')
  const [transferring, setTransferring] = useState(false)

  // Stage 1 UPF Application Modal
  const [showUPFModal, setShowUPFModal] = useState(false)
  const [upfSubDate, setUpfSubDate] = useState(new Date().toISOString().slice(0, 10))
  const [upfEffYear, setUpfEffYear] = useState(String(new Date().getFullYear()))
  const [upfPendingAmt, setUpfPendingAmt] = useState('')
  const [upfEstGrat, setUpfEstGrat] = useState('0')
  const [upfRemarks, setUpfRemarks] = useState('')
  const [submittingUPF, setSubmittingUPF] = useState(false)

  // Stage 2 Settle UPF Modal
  const [settleTarget, setSettleTarget] = useState<UpfApplication | null>(null)
  const [settledDate, setSettledDate] = useState(new Date().toISOString().slice(0, 10))
  const [actualReceived, setActualReceived] = useState('')
  const [settleReceiptNo, setSettleReceiptNo] = useState('')
  const [settleRemarks, setSettleRemarks] = useState('')
  const [settlingUPF, setSettlingUPF] = useState(false)

  // Monthly Receipt Ledger Edit Panel & Modal
  const [receiptPanelOpen, setReceiptPanelOpen] = useState(false)
  const [selectedMonthFilter, setSelectedMonthFilter] = useState<number | null>(null)
  const [editingReceipt, setEditingReceipt] = useState<PaymentReceipt | null>(null)
  const [showReceiptForm, setShowReceiptForm] = useState(false)
  const [payDate, setPayDate] = useState(new Date().toISOString().slice(0, 10))
  const [receiptNo, setReceiptNo] = useState('')
  const [receiptType, setReceiptType] = useState('')
  const [payType, setPayType] = useState<PaymentType>('DIRECT')
  const [chequeNo, setChequeNo] = useState('')
  const [chequeRealised, setChequeRealised] = useState(true)
  const [accountCode, setAccountCode] = useState('')
  const [payAmount, setPayAmount] = useState('')
  const [payRemarks, setPayRemarks] = useState('')
  const [savingReceipt, setSavingReceipt] = useState(false)

  useEffect(() => {
    if (!decodedUPF) return
    let active = true

    Promise.all([
      apiRequest<BondViolatorDetail>(`/violators/${encodeURIComponent(decodedUPF)}`),
      apiRequest<YearlyPaymentsResponse>(
        `/violators/${encodeURIComponent(decodedUPF)}/payments?year=${selectedYear}`
      ),
    ])
      .then(([det, pays]) => {
        if (!active) return
        setDetail(det)
        setYearlyPayments(pays)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load violator profile')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [decodedUPF, selectedYear, reloadTick])

  const openProfileEditor = (d: BondViolatorDetail) => {
    setEditTitle(d.title)
    setEditInitials(d.initials)
    setEditLastName(d.last_name)
    setEditUPF(d.upf_number)
    setEditCohort(d.violator_group)
    setEditActivity(d.payment_activity)
    setEditStatus(d.status_code)
    setEditActionCat(d.action_category)
    setEditDesignation(d.designation)
    setEditDepartment(d.department)
    setEditFaculty(d.faculty)
    setEditFirstAppt(d.first_appointment_date || '')
    setEditVOPDate(d.vop_date || '')
    setEditInitBond(String(d.initial_bond_value))
    setEditBondEffDate(d.bond_value_effective_date || '')
    setEditBondAdj(String(d.bond_value_adjustment))
    setEditBondRevRem(d.bond_revision_remarks || '')
    setEditOtherDues(String(d.other_dues))
    setEditUPFBal(d.upf_balance !== null && d.upf_balance !== undefined ? String(d.upf_balance) : '')
    setEditUPFAsAt(d.upf_balance_as_at_date || '')
    setEditGratEnt(d.gratuity_entitlement)
    setEditGratAmt(String(d.estimated_gratuity_amount))
    setEditConsent(d.other_recovery_consent || '')
    setEditIntFrozen(d.interest_frozen)
    setEditFreezeReason(d.interest_freeze_reason)
    setEditGraceEnd(d.grace_period_end_date || '')
    setEditFreezeRem(d.interest_freeze_remarks || '')
    setEditLegalPos(d.current_action_position || '')
    setEditRemarks(d.remarks || '')
    setEditSureties(
      d.sureties && d.sureties.length > 0
        ? d.sureties.map((s, i) => ({
            surety_order: i + 1,
            full_name: s.full_name,
            address: s.address,
          }))
        : []
    )
    setEditingProfile(true)
    setNotice('')
    setError('')
  }

  const handleSaveProfile = async (e: FormEvent) => {
    e.preventDefault()
    if (!detail) return
    setSavingProfile(true)
    setError('')
    setNotice('')

    const cleanSureties = editSureties
      .filter((s) => s.full_name.trim() !== '' || s.address.trim() !== '')
      .map((s, idx) => ({
        surety_order: idx + 1,
        full_name: s.full_name.trim(),
        address: s.address.trim(),
      }))

    const payload: BondViolatorInput = {
      upf_number: editUPF.trim(),
      violator_group: editCohort,
      payment_activity: editActivity,
      status_code: editStatus,
      action_category: editActionCat,
      title: editTitle.trim(),
      initials: editInitials.trim(),
      last_name: editLastName.trim(),
      nic_number: detail.nic_number,
      permanent_address: detail.permanent_address,
      designation: editDesignation.trim(),
      department: editDepartment.trim(),
      faculty: editFaculty.trim(),
      first_appointment_date: editFirstAppt || null,
      agreement_date: detail.agreement_date,
      bonded_period_start: detail.bonded_period_start,
      bonded_period_end: detail.bonded_period_end,
      study_type: detail.study_type,
      study_country_institute: detail.study_country_institute,
      returned_assumed_duty: detail.returned_assumed_duty,
      vop_date: editVOPDate || null,
      nature_of_default: detail.nature_of_default,
      initial_bond_value: Number(editInitBond) || 0,
      bond_value_effective_date: editBondEffDate || null,
      bond_value_adjustment: Number(editBondAdj) || 0,
      bond_revision_remarks: editBondRevRem.trim() || null,
      other_dues: Number(editOtherDues) || 0,
      upf_balance: editUPFBal.trim() === '' ? null : Number(editUPFBal),
      upf_balance_as_at_date: editUPFAsAt || null,
      gratuity_entitlement: editGratEnt,
      estimated_gratuity_amount: Number(editGratAmt) || 0,
      other_recovery_consent: editConsent.trim() || null,
      interest_frozen: editIntFrozen,
      interest_freeze_reason: editIntFrozen ? editFreezeReason : 'NONE',
      grace_period_end_date: editGraceEnd || null,
      interest_freeze_remarks: editFreezeRem.trim() || null,
      legal_action_taken: editStatus === 3 ? true : detail.legal_action_taken,
      current_action_position: editLegalPos.trim() || null,
      remarks: editRemarks.trim() || null,
      sureties: cleanSureties,
    }

    try {
      const updated = await apiRequest<BondViolatorDetail>(
        `/violators/${encodeURIComponent(detail.upf_number)}`,
        {
          method: 'PUT',
          body: JSON.stringify(payload),
        }
      )
      setEditingProfile(false)
      setNotice('Bond violator profile and financial parameters updated.')
      if (updated.upf_number !== detail.upf_number) {
        navigate(`/violators/${encodeURIComponent(updated.upf_number)}`, { replace: true })
      } else {
        setReloadTick((t) => t + 1)
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to update bond violator')
    } finally {
      setSavingProfile(false)
    }
  }

  const handleTransferToOld = async (e: FormEvent) => {
    e.preventDefault()
    if (!detail) return
    setTransferring(true)
    setError('')
    try {
      await apiRequest(`/violators/${encodeURIComponent(detail.upf_number)}/transfer-to-old`, {
        method: 'POST',
        body: JSON.stringify({
          transferred_date: transferDate,
          remarks: transferRemarks.trim(),
        }),
      })
      setShowTransferModal(false)
      setTransferRemarks('')
      setNotice('Bond violator transferred to OLD cohort with audit log entry.')
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to transfer cohort')
    } finally {
      setTransferring(false)
    }
  }

  const handleRecalculateInterest = async () => {
    if (!detail) return
    setError('')
    setNotice('')
    try {
      await apiRequest(`/violators/${encodeURIComponent(detail.upf_number)}/recalculate-interest`, {
        method: 'POST',
      })
      setNotice('Annual compound interest schedule recalculated.')
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to recalculate interest')
    }
  }

  const handleCreateUPF = async (e: FormEvent) => {
    e.preventDefault()
    if (!detail) return
    setSubmittingUPF(true)
    setError('')
    try {
      await apiRequest(`/violators/${encodeURIComponent(detail.upf_number)}/upf-applications`, {
        method: 'POST',
        body: JSON.stringify({
          upf_submission_date: upfSubDate,
          effective_interest_year: Number(upfEffYear) || new Date().getFullYear(),
          pending_upf_amount: Number(upfPendingAmt),
          estimated_gratuity: Number(upfEstGrat) || 0,
          remarks: upfRemarks.trim() || null,
        }),
      })
      setShowUPFModal(false)
      setUpfPendingAmt('')
      setUpfRemarks('')
      setNotice('Stage 1 UPF application recorded. Pending UPF offset subtracted from interest base.')
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to record UPF application')
    } finally {
      setSubmittingUPF(false)
    }
  }

  const openSettleModal = (app: UpfApplication) => {
    setSettleTarget(app)
    setSettledDate(new Date().toISOString().slice(0, 10))
    setActualReceived(String(app.pending_upf_amount))
    setSettleReceiptNo('')
    setSettleRemarks('')
  }

  const handleSettleUPF = async (e: FormEvent) => {
    e.preventDefault()
    if (!settleTarget) return
    setSettlingUPF(true)
    setError('')
    try {
      await apiRequest(`/upf-applications/${settleTarget.id}/settle`, {
        method: 'PATCH',
        body: JSON.stringify({
          settled_date: settledDate,
          actual_received_amount: Number(actualReceived),
          receipt_number: settleReceiptNo.trim() || null,
          remarks: settleRemarks.trim() || null,
        }),
      })
      setSettleTarget(null)
      setNotice('Stage 2 UPF settlement confirmed and posted to realised recovery.')
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to settle UPF application')
    } finally {
      setSettlingUPF(false)
    }
  }

  const openNewReceiptForm = (monthIndex?: number) => {
    setEditingReceipt(null)
    const m = monthIndex || new Date().getMonth() + 1
    const mm = String(m).padStart(2, '0')
    setPayDate(`${selectedYear}-${mm}-01`)
    setReceiptNo('')
    setReceiptType('')
    setPayType('DIRECT')
    setChequeNo('')
    setChequeRealised(true)
    setAccountCode('')
    setPayAmount('')
    setPayRemarks('')
    setReceiptPanelOpen(true)
    setShowReceiptForm(true)
  }

  const openEditReceiptForm = (rec: PaymentReceipt) => {
    setEditingReceipt(rec)
    setPayDate(rec.payment_date)
    setReceiptNo(rec.receipt_number || '')
    setReceiptType(rec.receipt_type || '')
    setPayType(rec.payment_type)
    setChequeNo(rec.cheque_number || '')
    setChequeRealised(rec.cheque_realised)
    setAccountCode(rec.account_code || '')
    setPayAmount(String(rec.total_amount))
    setPayRemarks(rec.remarks || '')
    setShowReceiptForm(true)
  }

  const handleSaveReceipt = async (e: FormEvent) => {
    e.preventDefault()
    if (!detail) return
    setSavingReceipt(true)
    setError('')

    const payload = {
      payment_date: payDate,
      receipt_number: receiptNo.trim() || null,
      receipt_type: receiptType.trim() || null,
      payment_type: payType,
      cheque_number: chequeNo.trim() || null,
      cheque_realised: chequeRealised,
      account_code: accountCode.trim() || null,
      total_amount: Number(payAmount),
      remarks: payRemarks.trim() || null,
    }

    try {
      if (editingReceipt) {
        await apiRequest(
          `/violators/${encodeURIComponent(detail.upf_number)}/payments/${editingReceipt.id}`,
          {
            method: 'PUT',
            body: JSON.stringify(payload),
          }
        )
        setNotice('Payment receipt updated and balances recalculated.')
      } else {
        await apiRequest(`/violators/${encodeURIComponent(detail.upf_number)}/payments`, {
          method: 'POST',
          body: JSON.stringify(payload),
        })
        setNotice('Payment receipt recorded with principal-first allocation.')
      }
      setShowReceiptForm(false)
      setEditingReceipt(null)
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to save payment receipt')
    } finally {
      setSavingReceipt(false)
    }
  }

  const handleDeleteReceipt = async (rec: PaymentReceipt) => {
    if (!detail) return
    if (!window.confirm(`Delete payment receipt #${rec.id} (Rs. ${formatCurrency(rec.total_amount)})?`)) {
      return
    }
    setError('')
    try {
      await apiRequest(
        `/violators/${encodeURIComponent(detail.upf_number)}/payments/${rec.id}`,
        { method: 'DELETE' }
      )
      setNotice('Payment receipt deleted and interest recalculated.')
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to delete payment receipt')
    }
  }

  const handleExportPaymentSheet = async () => {
    if (!detail) return
    try {
      await downloadBinaryFile(
        `/violators/${encodeURIComponent(detail.upf_number)}/payment-sheet/pdf`,
        `Payment_Details_UPF_${detail.upf_number}.pdf`
      )
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to export Payment Details PDF')
    }
  }

  if (loading && !detail) {
    return <p style={{ color: '#475569' }}>Loading bond violator profile...</p>
  }

  if (!detail) {
    return (
      <div className="card">
        <div className="alert-error">{error || 'Bond violator not found.'}</div>
        <button
          type="button"
          className="btn btn-secondary"
          style={{ marginTop: '12px' }}
          onClick={() => navigate('/violators')}
        >
          <ArrowLeft size={15} /> Back to Directory
        </button>
      </div>
    )
  }

  const visibleReceipts = (yearlyPayments?.receipts || []).filter((r) =>
    selectedMonthFilter ? r.payment_month === selectedMonthFilter : true
  )

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '18px' }}>
      {/* Top Action Header */}
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: '12px',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => navigate('/violators')}
          >
            <ArrowLeft size={15} /> Back
          </button>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <span
                className={`activity-dot ${
                  detail.payment_activity === 'ACTIVE_PAYER' ? 'active' : 'non-paying'
                }`}
              />
              <h1 style={{ margin: 0, fontSize: '20px', fontWeight: 700 }}>
                {detail.title} {detail.initials} {detail.last_name} — UPF {detail.upf_number}
              </h1>
              <span
                className={`badge ${
                  detail.violator_group === 'ACTIVE' ? 'badge-active' : 'badge-old'
                }`}
              >
                {detail.violator_group}
              </span>
            </div>
            <div style={{ fontSize: '13px', color: '#475569', marginTop: '2px' }}>
              {detail.designation} • {detail.department} • Faculty of {detail.faculty}
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '8px' }}>
          <button
            type="button"
            className="btn btn-navy btn-sm"
            onClick={() => void handleExportPaymentSheet()}
          >
            <Download size={14} /> Export Payment Details Sheet (PDF)
          </button>

          {canWrite && detail.violator_group === 'ACTIVE' && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => setShowTransferModal(true)}
            >
              <ArrowRight size={14} /> Transfer to Old Violators
            </button>
          )}

          {canWrite && !editingProfile && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => openProfileEditor(detail)}
            >
              <Pencil size={14} /> Edit Profile
            </button>
          )}
        </div>
      </div>

      {/* Light-Green Fully Settled Banner (Section 7.7) */}
      {detail.is_fully_settled && (
        <div className="settled-banner">
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: '8px' }}>
            <CheckCircle2 size={18} />
            BOND OBLIGATION FULLY SETTLED — Total Outstanding Liability is Rs. 0.00
          </span>
          <span className="badge badge-settled">Status 1: Fully Settled</span>
        </div>
      )}

      {error && <div className="alert-error">{error}</div>}
      {notice && <div className="alert-success">{notice}</div>}

      {/* Card 1: Top Summary & Editable Details */}
      <div className="card">
        <h3 style={{ marginTop: 0, marginBottom: '12px', fontSize: '15.5px', color: '#7a1c1c' }}>
          Financial Summary & Bond Violator Profile
        </h3>

        {/* 3-Bucket Balance Summary Cards */}
        <div className="summary-balance-grid">
          <div className="balance-box">
            <div className="balance-box-label">Effective Bond Value</div>
            <div className="balance-box-val">Rs. {formatCurrency(detail.effective_bond_value)}</div>
            <div style={{ fontSize: '11.5px', color: '#475569', marginTop: '2px' }}>
              Recovered: Rs. {formatCurrency(detail.recovery_bond_value)} | Bal: Rs.{' '}
              {formatCurrency(detail.balance_bond_value)}
            </div>
          </div>

          <div className="balance-box">
            <div className="balance-box-label">Pending UPF Offset</div>
            <div className="balance-box-val" style={{ color: '#1e3a8a' }}>
              Rs. {formatCurrency(detail.pending_upf_offset)}
            </div>
            <div style={{ fontSize: '11.5px', color: '#475569', marginTop: '2px' }}>
              Deducted from interest principal base
            </div>
          </div>

          <div className="balance-box">
            <div className="balance-box-label">Other Dues Balance</div>
            <div className="balance-box-val">Rs. {formatCurrency(detail.balance_other_dues)}</div>
            <div style={{ fontSize: '11.5px', color: '#475569', marginTop: '2px' }}>
              Total: Rs. {formatCurrency(detail.other_dues)} | Rec: Rs.{' '}
              {formatCurrency(detail.recovery_other_dues)}
            </div>
          </div>

          <div className="balance-box">
            <div className="balance-box-label">Accrued Interest Balance</div>
            <div className="balance-box-val">Rs. {formatCurrency(detail.balance_interest)}</div>
            <div style={{ fontSize: '11.5px', color: '#475569', marginTop: '2px' }}>
              Accrued: Rs. {formatCurrency(detail.total_accrued_interest)} | Rec: Rs.{' '}
              {formatCurrency(detail.recovery_interest)}
            </div>
          </div>

          <div className={`balance-box ${detail.is_fully_settled ? 'settled' : 'highlight'}`}>
            <div className="balance-box-label">Total Outstanding Liability</div>
            <div className="balance-box-val">
              Rs. {formatCurrency(detail.total_outstanding_liability)}
            </div>
            <div style={{ fontSize: '11.5px', color: '#475569', marginTop: '2px' }}>
              Principal + Other Dues + Interest
            </div>
          </div>
        </div>

        {editingProfile ? (
          <form onSubmit={handleSaveProfile} style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
            <div className="form-grid">
              <div className="form-group">
                <label>Title</label>
                <input
                  className="form-control"
                  value={editTitle}
                  onChange={(e) => setEditTitle(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Initials</label>
                <input
                  className="form-control"
                  value={editInitials}
                  onChange={(e) => setEditInitials(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Last Name</label>
                <input
                  className="form-control"
                  value={editLastName}
                  onChange={(e) => setEditLastName(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>UPF Number</label>
                <input
                  className="form-control"
                  value={editUPF}
                  onChange={(e) => setEditUPF(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Cohort</label>
                <select
                  className="form-control"
                  value={editCohort}
                  onChange={(e) => setEditCohort(e.target.value as ViolatorGroup)}
                >
                  <option value="ACTIVE">ACTIVE</option>
                  <option value="OLD">OLD</option>
                </select>
              </div>
              <div className="form-group">
                <label>Payment Activity Indicator</label>
                <select
                  className="form-control"
                  value={editActivity}
                  onChange={(e) => setEditActivity(e.target.value as PaymentActivity)}
                >
                  <option value="ACTIVE_PAYER">Active Payer (Green Dot)</option>
                  <option value="NON_PAYING">Non-Paying (Red Dot)</option>
                </select>
              </div>
              <div className="form-group">
                <label>AED Recovery Status (1–7)</label>
                <select
                  className="form-control"
                  value={editStatus}
                  onChange={(e) => {
                    const sc = Number(e.target.value)
                    setEditStatus(sc)
                    if (sc === 3) {
                      setEditIntFrozen(true)
                      setEditFreezeReason('LEGAL_ACTION')
                    } else if (sc === 7) {
                      setEditIntFrozen(true)
                      setEditFreezeReason('SALARY_DEDUCTION')
                    }
                  }}
                >
                  {AED_STATUS_OPTIONS.map((o) => (
                    <option key={o.code} value={o.code}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="form-group">
                <label>UGC Annex II Category (01–07)</label>
                <select
                  className="form-control"
                  value={editActionCat}
                  onChange={(e) => setEditActionCat(e.target.value)}
                >
                  {UGC_ACTION_OPTIONS.map((o) => (
                    <option key={o.code} value={o.code}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="form-group">
                <label>Designation</label>
                <input
                  className="form-control"
                  value={editDesignation}
                  onChange={(e) => setEditDesignation(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Department</label>
                <input
                  className="form-control"
                  value={editDepartment}
                  onChange={(e) => setEditDepartment(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Faculty</label>
                <input
                  className="form-control"
                  value={editFaculty}
                  onChange={(e) => setEditFaculty(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Date of First Appointment</label>
                <input
                  type="date"
                  className="form-control"
                  value={editFirstAppt}
                  onChange={(e) => setEditFirstAppt(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>VOP Date</label>
                <input
                  type="date"
                  className="form-control"
                  value={editVOPDate}
                  onChange={(e) => setEditVOPDate(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Initial Bond Value (Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  className="form-control"
                  value={editInitBond}
                  onChange={(e) => setEditInitBond(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Bond Value Effective Date</label>
                <input
                  type="date"
                  className="form-control"
                  value={editBondEffDate}
                  onChange={(e) => setEditBondEffDate(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Bond Revision Adjustment (+/- Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  className="form-control"
                  value={editBondAdj}
                  onChange={(e) => setEditBondAdj(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Bond Revision Remarks</label>
                <input
                  className="form-control"
                  value={editBondRevRem}
                  onChange={(e) => setEditBondRevRem(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Other Dues (Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  className="form-control"
                  value={editOtherDues}
                  onChange={(e) => setEditOtherDues(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>UPF Balance (Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  className="form-control"
                  value={editUPFBal}
                  onChange={(e) => setEditUPFBal(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>UPF Balance As At Date</label>
                <input
                  type="date"
                  className="form-control"
                  value={editUPFAsAt}
                  onChange={(e) => setEditUPFAsAt(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Gratuity Entitlement</label>
                <select
                  className="form-control"
                  value={editGratEnt}
                  onChange={(e) => setEditGratEnt(e.target.value as GratuityEntitlement)}
                >
                  <option value="UNKNOWN">Unknown</option>
                  <option value="ENTITLED">Entitled</option>
                  <option value="NOT_ENTITLED">Not Entitled</option>
                </select>
              </div>
              <div className="form-group">
                <label>Estimated Gratuity Amount (Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  className="form-control"
                  value={editGratAmt}
                  onChange={(e) => setEditGratAmt(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Other Recovery Consent</label>
                <input
                  className="form-control"
                  value={editConsent}
                  onChange={(e) => setEditConsent(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Interest Freeze Rule</label>
                <select
                  className="form-control"
                  value={editFreezeReason}
                  onChange={(e) => {
                    const r = e.target.value as InterestFreezeReason
                    setEditFreezeReason(r)
                    setEditIntFrozen(r !== 'NONE')
                  }}
                >
                  <option value="NONE">None (Active Compounding)</option>
                  <option value="PRIOR_AGREED_PLAN">Prior Agreed Plan (Before 01.01.2024)</option>
                  <option value="LEGAL_ACTION">Legal Action (Status 3)</option>
                  <option value="SALARY_DEDUCTION">Salary Deduction (Status 7)</option>
                  <option value="GRACE_PERIOD">Approved Grace Period</option>
                  <option value="MANUAL_OVERRIDE">Manual Override</option>
                </select>
              </div>
              <div className="form-group">
                <label>Grace Period End Date</label>
                <input
                  type="date"
                  className="form-control"
                  value={editGraceEnd}
                  onChange={(e) => setEditGraceEnd(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Interest Freeze Remarks</label>
                <input
                  className="form-control"
                  value={editFreezeRem}
                  onChange={(e) => setEditFreezeRem(e.target.value)}
                />
              </div>
              <div className="form-group" style={{ gridColumn: '1 / -1' }}>
                <label>Current Legal / Action Position</label>
                <input
                  className="form-control"
                  value={editLegalPos}
                  onChange={(e) => setEditLegalPos(e.target.value)}
                />
              </div>
              <div className="form-group" style={{ gridColumn: '1 / -1' }}>
                <label>Remarks</label>
                <textarea
                  rows={2}
                  className="form-control"
                  value={editRemarks}
                  onChange={(e) => setEditRemarks(e.target.value)}
                />
              </div>
            </div>

            {/* Editable Sureties */}
            <div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                <strong style={{ fontSize: '13px' }}>Sureties / Guarantors (Max 3)</strong>
                {editSureties.length < 3 && (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() =>
                      setEditSureties([
                        ...editSureties,
                        { surety_order: editSureties.length + 1, full_name: '', address: '' },
                      ])
                    }
                  >
                    <Plus size={13} /> Add Surety
                  </button>
                )}
              </div>
              {editSureties.map((s, idx) => (
                <div
                  key={idx}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '1fr 1.5fr auto',
                    gap: '8px',
                    marginBottom: '8px',
                  }}
                >
                  <input
                    className="form-control"
                    placeholder="Surety Name"
                    value={s.full_name}
                    onChange={(e) =>
                      setEditSureties(
                        editSureties.map((item, i) =>
                          i === idx ? { ...item, full_name: e.target.value } : item
                        )
                      )
                    }
                  />
                  <input
                    className="form-control"
                    placeholder="Surety Address"
                    value={s.address}
                    onChange={(e) =>
                      setEditSureties(
                        editSureties.map((item, i) =>
                          i === idx ? { ...item, address: e.target.value } : item
                        )
                      )
                    }
                  />
                  <button
                    type="button"
                    className="icon-btn danger"
                    onClick={() =>
                      setEditSureties(editSureties.filter((_, i) => i !== idx))
                    }
                  >
                    <Trash2 size={14} />
                  </button>
                </div>
              ))}
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
              <button
                type="button"
                className="btn btn-secondary"
                disabled={savingProfile}
                onClick={() => setEditingProfile(false)}
              >
                Cancel
              </button>
              <button type="submit" className="btn btn-primary" disabled={savingProfile}>
                <Save size={15} /> {savingProfile ? 'Saving...' : 'Save Profile Changes'}
              </button>
            </div>
          </form>
        ) : (
          <>
            <div className="detail-kv-grid">
              <div className="detail-kv-item">
                <div className="detail-kv-label">Date of First Appointment</div>
                <div className="detail-kv-value">{detail.first_appointment_date || '-'}</div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">VOP Date</div>
                <div className="detail-kv-value">{detail.vop_date || '-'}</div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">AED Recovery Status (1–7)</div>
                <div className="detail-kv-value">
                  {AED_STATUS_OPTIONS.find((s) => s.code === detail.status_code)?.label ||
                    detail.status_code}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">UGC Annex II Category (01–07)</div>
                <div className="detail-kv-value">
                  {UGC_ACTION_OPTIONS.find((c) => c.code === detail.action_category)?.label ||
                    detail.action_category}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">Initial Bond Value & Effective Date</div>
                <div className="detail-kv-value">
                  Rs. {formatCurrency(detail.initial_bond_value)}
                  {detail.bond_value_effective_date ? ` (${detail.bond_value_effective_date})` : ''}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">Bond Revision Adjustment</div>
                <div className="detail-kv-value">
                  Rs. {formatCurrency(detail.bond_value_adjustment)}
                  {detail.bond_revision_remarks ? ` — ${detail.bond_revision_remarks}` : ''}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">UPF Balance (As At Date)</div>
                <div className="detail-kv-value">
                  {detail.upf_balance !== null && detail.upf_balance !== undefined
                    ? `Rs. ${formatCurrency(detail.upf_balance)} (${detail.upf_balance_as_at_date || 'N/A'})`
                    : '-'}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">Gratuity Entitlement & Amount</div>
                <div className="detail-kv-value">
                  {detail.gratuity_entitlement} (Rs. {formatCurrency(detail.estimated_gratuity_amount)})
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">Interest Freeze Status</div>
                <div className="detail-kv-value">
                  {detail.interest_frozen
                    ? `FROZEN (${detail.interest_freeze_reason})`
                    : 'Active Annual Compounding'}
                </div>
              </div>
              <div className="detail-kv-item">
                <div className="detail-kv-label">Current Legal / Action Stage</div>
                <div className="detail-kv-value">{detail.current_action_position || '-'}</div>
              </div>
              <div className="detail-kv-item" style={{ gridColumn: '1 / -1' }}>
                <div className="detail-kv-label">Remarks</div>
                <div className="detail-kv-value">{detail.remarks || '-'}</div>
              </div>
            </div>

            {detail.sureties && detail.sureties.length > 0 && (
              <div style={{ marginTop: '12px', paddingTop: '10px', borderTop: '1px solid #e2e8f0' }}>
                <div className="detail-kv-label" style={{ marginBottom: '6px' }}>
                  Registered Sureties / Guarantors
                </div>
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px' }}>
                  {detail.sureties.map((s) => (
                    <div
                      key={s.surety_order}
                      style={{
                        background: '#f8fafc',
                        border: '1px solid #e2e8f0',
                        borderRadius: '6px',
                        padding: '6px 10px',
                        fontSize: '12.5px',
                      }}
                    >
                      <strong>Surety #{s.surety_order}:</strong> {s.full_name} — {s.address}
                    </div>
                  ))}
                </div>
              </div>
            )}
          </>
        )}
      </div>

      {/* Card 2: Annual Compound Interest Breakdown Table */}
      <div className="card">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: '12px',
          }}
        >
          <div>
            <h3 style={{ margin: 0, fontSize: '15.5px', color: '#7a1c1c' }}>
              Annual Compound Interest Schedule (UGC Finance Circulars No. 01/2024 & 01/2024(i))
            </h3>
            <p style={{ margin: '2px 0 0', fontSize: '12.5px', color: '#475569' }}>
              Compounds annually on [Effective Balance Bond Value + Cumulative Unpaid Interest] using CBSL AWLR rates.
            </p>
          </div>
          {canWrite && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void handleRecalculateInterest()}
            >
              <RefreshCw size={14} /> Recalculate Interest
            </button>
          )}
        </div>

        <div className="table-wrapper">
          <table className="data-table">
            <thead>
              <tr>
                <th>Interest Year</th>
                <th>Calculation Date</th>
                <th className="text-right">Opening Principal Base (Rs.)</th>
                <th className="text-right">Pending UPF Deducted (Rs.)</th>
                <th className="text-right">Prior Unpaid Interest (Rs.)</th>
                <th className="text-right">Applied AWLR (%)</th>
                <th className="text-right">Calculated Interest (Rs.)</th>
                <th className="text-center">Status</th>
              </tr>
            </thead>
            <tbody>
              {detail.interest_ledger.length === 0 ? (
                <tr>
                  <td colSpan={8} className="text-center" style={{ padding: '16px', color: '#64748b' }}>
                    No annual interest entries accrued yet.
                  </td>
                </tr>
              ) : (
                detail.interest_ledger.map((row) => (
                  <tr key={row.id}>
                    <td style={{ fontWeight: 700 }}>{row.interest_year}</td>
                    <td>{row.calculation_date}</td>
                    <td className="num-cell">{formatCurrency(row.opening_principal_base)}</td>
                    <td className="num-cell">{formatCurrency(row.pending_upf_deducted)}</td>
                    <td className="num-cell">{formatCurrency(row.prior_unpaid_interest)}</td>
                    <td className="num-cell">{row.applied_rate.toFixed(2)}%</td>
                    <td className="num-cell" style={{ fontWeight: 700 }}>
                      {formatCurrency(row.interest_amount)}
                    </td>
                    <td className="text-center">
                      {row.is_frozen ? (
                        <span className="badge badge-frozen">
                          Frozen ({row.freeze_reason || 'EXEMPT'})
                        </span>
                      ) : (
                        <span className="badge badge-active">Active</span>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Card 3: Two-Stage UPF Recovery Applications Panel */}
      <div className="card">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: '12px',
          }}
        >
          <div>
            <h3 style={{ margin: 0, fontSize: '15.5px', color: '#7a1c1c' }}>
              Two-Stage UPF Refund & Recovery Applications (UGC Letter UGC/ACC-UGC 13.08.2026)
            </h3>
            <p style={{ margin: '2px 0 0', fontSize: '12.5px', color: '#475569' }}>
              Stage 1 deducts pending UPF from interest principal upon duly completed AED submission; Stage 2 posts realised recovery when funds arrive.
            </p>
          </div>
          {canWrite && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => setShowUPFModal(true)}
            >
              <Plus size={14} /> Record Stage 1 UPF Submission
            </button>
          )}
        </div>

        <div className="table-wrapper">
          <table className="data-table">
            <thead>
              <tr>
                <th>AED Submission Date</th>
                <th className="text-center">Effective Interest Year</th>
                <th className="text-right">Pending UPF Offset (Rs.)</th>
                <th className="text-right">Est. Gratuity (Rs.)</th>
                <th className="text-center">Stage Status</th>
                <th>Settled Date</th>
                <th className="text-right">Actual Received (Rs.)</th>
                <th>Receipt No.</th>
                {canWrite && <th className="text-center">Action</th>}
              </tr>
            </thead>
            <tbody>
              {detail.upf_applications.length === 0 ? (
                <tr>
                  <td colSpan={canWrite ? 9 : 8} className="text-center" style={{ padding: '16px', color: '#64748b' }}>
                    No UPF recovery applications recorded for this violator.
                  </td>
                </tr>
              ) : (
                detail.upf_applications.map((app) => (
                  <tr key={app.id}>
                    <td style={{ fontWeight: 600 }}>{app.upf_submission_date}</td>
                    <td className="text-center">{app.effective_interest_year}</td>
                    <td className="num-cell">{formatCurrency(app.pending_upf_amount)}</td>
                    <td className="num-cell">{formatCurrency(app.estimated_gratuity)}</td>
                    <td className="text-center">
                      {app.status === 'PENDING_UPF' ? (
                        <span className="badge badge-old">PENDING_UPF (In Processing)</span>
                      ) : (
                        <span className="badge badge-settled">SETTLED_UPF</span>
                      )}
                    </td>
                    <td>{app.settled_date || '-'}</td>
                    <td className="num-cell">
                      {app.actual_received_amount !== null && app.actual_received_amount !== undefined
                        ? formatCurrency(app.actual_received_amount)
                        : '-'}
                    </td>
                    <td>{app.receipt_number || '-'}</td>
                    {canWrite && (
                      <td className="text-center">
                        {app.status === 'PENDING_UPF' ? (
                          <button
                            type="button"
                            className="btn btn-navy btn-sm"
                            onClick={() => openSettleModal(app)}
                          >
                            Confirm UPF Settlement
                          </button>
                        ) : (
                          <span style={{ color: '#64748b', fontSize: '12px' }}>Completed</span>
                        )}
                      </td>
                    )}
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Card 4: Year-Navigable Monthly Recovery Table (Jan-Dec) & Receipt Ledger */}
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
          <div>
            <h3 style={{ margin: 0, fontSize: '15.5px', color: '#7a1c1c' }}>
              Monthly Recovery Schedule (Jan–Dec) & Receipt Ledger
            </h3>
            <p style={{ margin: '2px 0 0', fontSize: '12.5px', color: '#475569' }}>
              Click any month cell or the Edit (Pencil) icon below to inspect, add, or update Shroff/Accounts payment receipts.
            </p>
          </div>

          {/* Year Selector with Left (<) and Right (>) Navigation Arrows */}
          <div
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: '8px',
              background: '#f8fafc',
              border: '1px solid #cbd5e1',
              borderRadius: '8px',
              padding: '4px 10px',
            }}
          >
            <button
              type="button"
              className="icon-btn"
              title="Previous Year"
              onClick={() => setSelectedYear((y) => y - 1)}
            >
              <ChevronLeft size={16} />
            </button>
            <span style={{ fontWeight: 700, fontSize: '15px', minWidth: '52px', textAlign: 'center' }}>
              {selectedYear}
            </span>
            <button
              type="button"
              className="icon-btn"
              title="Next Year"
              onClick={() => setSelectedYear((y) => y + 1)}
            >
              <ChevronRight size={16} />
            </button>
          </div>
        </div>

        {/* 12-Month Summary Grid */}
        <div className="table-wrapper">
          <table className="data-table">
            <thead>
              <tr>
                {MONTH_LABELS.map((m) => (
                  <th key={m} className="text-right">
                    {m}
                  </th>
                ))}
                <th className="text-right">Yearly Total (Rs.)</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                {MONTH_LABELS.map((_, idx) => {
                  const monthNum = idx + 1
                  const val = yearlyPayments?.monthly_totals?.[String(monthNum)] || 0
                  return (
                    <td key={monthNum} style={{ padding: '4px' }}>
                      <button
                        type="button"
                        className="month-cell-btn"
                        title={`View or add ${MONTH_LABELS[idx]} ${selectedYear} receipts`}
                        onClick={() => {
                          setSelectedMonthFilter(monthNum)
                          setReceiptPanelOpen(true)
                        }}
                      >
                        {formatCurrency(val)}
                      </button>
                    </td>
                  )
                })}
                <td className="num-cell" style={{ fontWeight: 700, background: '#f1f5f9' }}>
                  {formatCurrency(yearlyPayments?.yearly_total || 0)}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        {/* Bottom Pencil Edit Icon & Receipt Ledger Drawer */}
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginTop: '10px',
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => {
                setSelectedMonthFilter(null)
                setReceiptPanelOpen((prev) => !prev)
              }}
            >
              <Pencil size={14} />
              {receiptPanelOpen
                ? 'Hide Receipt Entries'
                : `Edit / View ${selectedYear} Receipts (${yearlyPayments?.receipts.length || 0})`}
            </button>

            {selectedMonthFilter !== null && receiptPanelOpen && (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => setSelectedMonthFilter(null)}
              >
                Showing {MONTH_LABELS[selectedMonthFilter - 1]} — Show All Months
              </button>
            )}
          </div>

          {canWrite && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => openNewReceiptForm(selectedMonthFilter || undefined)}
            >
              <Plus size={14} /> Add Payment Receipt
            </button>
          )}
        </div>

        {/* Underlying Individual Receipts Table */}
        {receiptPanelOpen && (
          <div style={{ marginTop: '14px', paddingTop: '14px', borderTop: '1px solid #e2e8f0' }}>
            <div className="table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Payment Date</th>
                    <th>Receipt No.</th>
                    <th>Receipt Type</th>
                    <th>Payment Type</th>
                    <th>Cheque No.</th>
                    <th className="text-center">Realised</th>
                    <th className="text-right">Total (Rs.)</th>
                    <th className="text-right">Bond Alloc.</th>
                    <th className="text-right">Other Alloc.</th>
                    <th className="text-right">Interest Alloc.</th>
                    <th>Remarks</th>
                    {canWrite && <th className="text-center">Actions</th>}
                  </tr>
                </thead>
                <tbody>
                  {visibleReceipts.length === 0 ? (
                    <tr>
                      <td
                        colSpan={canWrite ? 12 : 11}
                        className="text-center"
                        style={{ padding: '16px', color: '#64748b' }}
                      >
                        No payment receipts recorded for this selection.
                      </td>
                    </tr>
                  ) : (
                    visibleReceipts.map((r) => (
                      <tr key={r.id}>
                        <td style={{ whiteSpace: 'nowrap' }}>{r.payment_date}</td>
                        <td>{r.receipt_number || '-'}</td>
                        <td>{r.receipt_type || '-'}</td>
                        <td>
                          <span className="badge badge-active">{r.payment_type}</span>
                        </td>
                        <td>{r.cheque_number || '-'}</td>
                        <td className="text-center">
                          {r.cheque_realised ? (
                            <span className="badge badge-settled">Yes</span>
                          ) : (
                            <span className="badge badge-danger">Pending</span>
                          )}
                        </td>
                        <td className="num-cell" style={{ fontWeight: 700 }}>
                          {formatCurrency(r.total_amount)}
                        </td>
                        <td className="num-cell">{formatCurrency(r.allocated_bond_value)}</td>
                        <td className="num-cell">{formatCurrency(r.allocated_other_dues)}</td>
                        <td className="num-cell">{formatCurrency(r.allocated_interest)}</td>
                        <td>{r.remarks || '-'}</td>
                        {canWrite && (
                          <td className="text-center" style={{ whiteSpace: 'nowrap' }}>
                            <div style={{ display: 'inline-flex', gap: '6px' }}>
                              <button
                                type="button"
                                className="icon-btn"
                                title="Edit Receipt"
                                onClick={() => openEditReceiptForm(r)}
                              >
                                <Pencil size={13} />
                              </button>
                              <button
                                type="button"
                                className="icon-btn danger"
                                title="Delete Receipt"
                                onClick={() => void handleDeleteReceipt(r)}
                              >
                                <Trash2 size={13} />
                              </button>
                            </div>
                          </td>
                        )}
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>

      {/* Modal: Transfer to Old Violators */}
      {showTransferModal && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <h3 style={{ marginTop: 0 }}>Transfer to Old Bond Violators Cohort</h3>
            <p style={{ color: '#475569', fontSize: '13px' }}>
              This moves <strong>{detail.upf_number}</strong> from <strong>ACTIVE</strong> to{' '}
              <strong>OLD</strong> cohort (for legacy / FR 109 schedules) and logs an immutable audit entry.
            </p>
            <form onSubmit={handleTransferToOld} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Transfer Effective Date</label>
                <input
                  type="date"
                  className="form-control"
                  value={transferDate}
                  onChange={(e) => setTransferDate(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Transfer Remarks / Council Minute Reference</label>
                <textarea
                  rows={3}
                  className="form-control"
                  value={transferRemarks}
                  onChange={(e) => setTransferRemarks(e.target.value)}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={transferring}
                  onClick={() => setShowTransferModal(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={transferring}>
                  {transferring ? 'Transferring...' : 'Confirm Transfer'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal: Stage 1 UPF Application Submission */}
      {showUPFModal && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <h3 style={{ marginTop: 0 }}>Record Stage 1 UPF Application Submission</h3>
            <p style={{ color: '#475569', fontSize: '13px' }}>
              Per UGC Letter <strong>UGC/ACC-UGC (13.08.2026)</strong>, enter the exact date the duly completed UPF application was submitted to AED.
            </p>
            <form onSubmit={handleCreateUPF} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Duly Completed Application Submission Date to AED *</label>
                <input
                  type="date"
                  className="form-control"
                  value={upfSubDate}
                  onChange={(e) => {
                    setUpfSubDate(e.target.value)
                    if (e.target.value) {
                      setUpfEffYear(e.target.value.slice(0, 4))
                    }
                  }}
                  required
                />
              </div>
              <div className="form-group">
                <label>Effective Interest Year *</label>
                <input
                  type="number"
                  className="form-control"
                  value={upfEffYear}
                  onChange={(e) => setUpfEffYear(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Pending UPF Offset Amount (Rs.) *</label>
                <input
                  type="number"
                  step="0.01"
                  min="0.01"
                  className="form-control"
                  value={upfPendingAmt}
                  onChange={(e) => setUpfPendingAmt(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Estimated Gratuity Amount (Rs.)</label>
                <input
                  type="number"
                  step="0.01"
                  min="0"
                  className="form-control"
                  value={upfEstGrat}
                  onChange={(e) => setUpfEstGrat(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Remarks</label>
                <input
                  className="form-control"
                  value={upfRemarks}
                  onChange={(e) => setUpfRemarks(e.target.value)}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={submittingUPF}
                  onClick={() => setShowUPFModal(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={submittingUPF}>
                  {submittingUPF ? 'Saving...' : 'Save Stage 1 UPF'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal: Stage 2 Confirm UPF Settlement */}
      {settleTarget && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <h3 style={{ marginTop: 0 }}>Confirm Stage 2 UPF Funds Received</h3>
            <p style={{ color: '#475569', fontSize: '13px' }}>
              Pending UPF Offset: <strong>Rs. {formatCurrency(settleTarget.pending_upf_amount)}</strong>. Confirming settlement clears the pending offset and posts actual credited funds into realised recovery.
            </p>
            <form onSubmit={handleSettleUPF} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Funds Credited / Settled Date *</label>
                <input
                  type="date"
                  className="form-control"
                  value={settledDate}
                  onChange={(e) => setSettledDate(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Actual Received Amount (Rs.) *</label>
                <input
                  type="number"
                  step="0.01"
                  min="0.01"
                  className="form-control"
                  value={actualReceived}
                  onChange={(e) => setActualReceived(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Shroff / Accounts Receipt Number</label>
                <input
                  className="form-control"
                  value={settleReceiptNo}
                  onChange={(e) => setSettleReceiptNo(e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Reconciliation Remarks</label>
                <input
                  className="form-control"
                  value={settleRemarks}
                  onChange={(e) => setSettleRemarks(e.target.value)}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={settlingUPF}
                  onClick={() => setSettleTarget(null)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={settlingUPF}>
                  {settlingUPF ? 'Confirming...' : 'Confirm UPF Settlement'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal: Add / Edit Payment Receipt */}
      {showReceiptForm && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h3 style={{ margin: 0 }}>
                {editingReceipt ? `Edit Payment Receipt #${editingReceipt.id}` : 'Record Shroff / Accounts Receipt'}
              </h3>
              <button
                type="button"
                className="icon-btn"
                onClick={() => setShowReceiptForm(false)}
              >
                <X size={15} />
              </button>
            </div>
            <form onSubmit={handleSaveReceipt} style={{ display: 'flex', flexDirection: 'column', gap: '11px' }}>
              <div className="form-grid">
                <div className="form-group">
                  <label>Payment Date *</label>
                  <input
                    type="date"
                    className="form-control"
                    value={payDate}
                    onChange={(e) => setPayDate(e.target.value)}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Total Amount (Rs.) *</label>
                  <input
                    type="number"
                    step="0.01"
                    min="0.01"
                    className="form-control"
                    value={payAmount}
                    onChange={(e) => setPayAmount(e.target.value)}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Receipt Number</label>
                  <input
                    className="form-control"
                    placeholder="e.g., 104566"
                    value={receiptNo}
                    onChange={(e) => setReceiptNo(e.target.value)}
                  />
                </div>
                <div className="form-group">
                  <label>Receipt Type</label>
                  <input
                    className="form-control"
                    placeholder="e.g., 26SOB200"
                    value={receiptType}
                    onChange={(e) => setReceiptType(e.target.value)}
                  />
                </div>
                <div className="form-group">
                  <label>Payment Type *</label>
                  <select
                    className="form-control"
                    value={payType}
                    onChange={(e) => setPayType(e.target.value as PaymentType)}
                  >
                    <option value="DIRECT">DIRECT (Shroff / Bank)</option>
                    <option value="SALARY">SALARY (Monthly Payroll Deduction)</option>
                    <option value="UPF">UPF</option>
                    <option value="GRATUITY">GRATUITY</option>
                  </select>
                </div>
                <div className="form-group">
                  <label>Cheque Number (If Applicable)</label>
                  <input
                    className="form-control"
                    value={chequeNo}
                    onChange={(e) => setChequeNo(e.target.value)}
                  />
                </div>
                <div className="form-group">
                  <label>Account Code</label>
                  <input
                    className="form-control"
                    placeholder="e.g., 101040080001-01-0"
                    value={accountCode}
                    onChange={(e) => setAccountCode(e.target.value)}
                  />
                </div>
                <div className="form-group" style={{ justifyContent: 'center' }}>
                  <label style={{ display: 'inline-flex', alignItems: 'center', gap: '8px', cursor: 'pointer', marginTop: '14px' }}>
                    <input
                      type="checkbox"
                      checked={chequeRealised}
                      onChange={(e) => setChequeRealised(e.target.checked)}
                    />
                    Cheque / Receipt Realised
                  </label>
                </div>
              </div>
              <div className="form-group">
                <label>Remarks</label>
                <input
                  className="form-control"
                  value={payRemarks}
                  onChange={(e) => setPayRemarks(e.target.value)}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '6px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={savingReceipt}
                  onClick={() => setShowReceiptForm(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={savingReceipt}>
                  <Save size={15} /> {savingReceipt ? 'Saving...' : 'Save Receipt'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}