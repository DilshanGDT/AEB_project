import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { Plus, Trash2, UserPlus } from 'lucide-react'
import { apiRequest, ApiError } from '../api/client'
import type {
  BondViolatorDetail,
  BondViolatorInput,
  GratuityEntitlement,
  InterestFreezeReason,
  PaymentActivity,
  Surety,
  ViolatorGroup,
} from '../types/api'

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

export function RegisterViolatorPage() {
  const navigate = useNavigate()

  // Section 1: Personal & Identification
  const [title, setTitle] = useState('Mr')
  const [initials, setInitials] = useState('')
  const [lastName, setLastName] = useState('')
  const [nicNumber, setNicNumber] = useState('')
  const [upfNumber, setUPFNumber] = useState('')
  const [permanentAddress, setPermanentAddress] = useState('')

  // Section 2: Employment & Study Leave
  const [designation, setDesignation] = useState('Lecturer (Probationary)')
  const [department, setDepartment] = useState('')
  const [faculty, setFaculty] = useState('')
  const [firstAppointmentDate, setFirstAppointmentDate] = useState('')
  const [agreementDate, setAgreementDate] = useState('')
  const [bondedPeriodStart, setBondedPeriodStart] = useState('')
  const [bondedPeriodEnd, setBondedPeriodEnd] = useState('')
  const [studyType, setStudyType] = useState<'' | 'LOCAL' | 'FOREIGN'>('FOREIGN')
  const [studyCountryInstitute, setStudyCountryInstitute] = useState('')
  const [returnedAssumedDuty, setReturnedAssumedDuty] = useState<'UNKNOWN' | 'YES' | 'NO'>('NO')

  // Section 3: Breach, Status & Financial Opening Balances
  const [vopDate, setVOPDate] = useState('')
  const [violatorGroup, setViolatorGroup] = useState<ViolatorGroup>('ACTIVE')
  const [paymentActivity, setPaymentActivity] = useState<PaymentActivity>('NON_PAYING')
  const [natureOfDefault, setNatureOfDefault] = useState<string>('2')
  const [statusCode, setStatusCode] = useState<number>(6)
  const [actionCategory, setActionCategory] = useState<string>('03')

  const [initialBondValue, setInitialBondValue] = useState<string>('0')
  const [bondValueEffectiveDate, setBondValueEffectiveDate] = useState('')
  const [bondValueAdjustment, setBondValueAdjustment] = useState<string>('0')
  const [bondRevisionRemarks, setBondRevisionRemarks] = useState('')
  const [otherDues, setOtherDues] = useState<string>('0')

  const [upfBalance, setUPFBalance] = useState<string>('')
  const [upfBalanceAsAtDate, setUPFBalanceAsAtDate] = useState('')
  const [gratuityEntitlement, setGratuityEntitlement] = useState<GratuityEntitlement>('UNKNOWN')
  const [estimatedGratuityAmount, setEstimatedGratuityAmount] = useState<string>('0')
  const [otherRecoveryConsent, setOtherRecoveryConsent] = useState('')

  const [interestFrozen, setInterestFrozen] = useState<boolean>(false)
  const [interestFreezeReason, setInterestFreezeReason] = useState<InterestFreezeReason>('NONE')
  const [gracePeriodEndDate, setGracePeriodEndDate] = useState('')
  const [interestFreezeRemarks, setInterestFreezeRemarks] = useState('')

  // Section 4: Sureties (1 to 3)
  const [sureties, setSureties] = useState<Surety[]>([
    { surety_order: 1, full_name: '', address: '' },
  ])

  // Section 5: Legal & Correspondence Remarks
  const [legalActionTaken, setLegalActionTaken] = useState<boolean>(false)
  const [currentActionPosition, setCurrentActionPosition] = useState('')
  const [remarks, setRemarks] = useState('')

  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleStatusChange = (newStatus: number) => {
    setStatusCode(newStatus)
    if (newStatus === 3) {
      setInterestFrozen(true)
      setInterestFreezeReason('LEGAL_ACTION')
      setLegalActionTaken(true)
    } else if (newStatus === 7) {
      setInterestFrozen(true)
      setInterestFreezeReason('SALARY_DEDUCTION')
    }
  }

  const addSurety = () => {
    if (sureties.length >= 3) return
    setSureties([
      ...sureties,
      { surety_order: sureties.length + 1, full_name: '', address: '' },
    ])
  }

  const removeSurety = (index: number) => {
    const next = sureties
      .filter((_, idx) => idx !== index)
      .map((s, idx) => ({ ...s, surety_order: idx + 1 }))
    setSureties(next)
  }

  const updateSurety = (index: number, field: 'full_name' | 'address', value: string) => {
    setSureties(
      sureties.map((s, idx) => (idx === index ? { ...s, [field]: value } : s))
    )
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)

    const validSureties = sureties
      .filter((s) => s.full_name.trim() !== '' || s.address.trim() !== '')
      .map((s, idx) => ({
        surety_order: idx + 1,
        full_name: s.full_name.trim(),
        address: s.address.trim(),
      }))

    const payload: BondViolatorInput = {
      upf_number: upfNumber.trim(),
      violator_group: violatorGroup,
      payment_activity: paymentActivity,
      status_code: statusCode,
      action_category: actionCategory,
      title: title.trim(),
      initials: initials.trim(),
      last_name: lastName.trim(),
      nic_number: nicNumber.trim() || null,
      permanent_address: permanentAddress.trim() || null,
      designation: designation.trim(),
      department: department.trim(),
      faculty: faculty.trim(),
      first_appointment_date: firstAppointmentDate || null,
      agreement_date: agreementDate || null,
      bonded_period_start: bondedPeriodStart || null,
      bonded_period_end: bondedPeriodEnd || null,
      study_type: studyType || null,
      study_country_institute: studyCountryInstitute.trim() || null,
      returned_assumed_duty:
        returnedAssumedDuty === 'UNKNOWN' ? null : returnedAssumedDuty === 'YES',
      vop_date: vopDate || null,
      nature_of_default: natureOfDefault ? Number(natureOfDefault) : null,
      initial_bond_value: Number(initialBondValue) || 0,
      bond_value_effective_date: bondValueEffectiveDate || null,
      bond_value_adjustment: Number(bondValueAdjustment) || 0,
      bond_revision_remarks: bondRevisionRemarks.trim() || null,
      other_dues: Number(otherDues) || 0,
      upf_balance: upfBalance.trim() === '' ? null : Number(upfBalance),
      upf_balance_as_at_date: upfBalanceAsAtDate || null,
      gratuity_entitlement: gratuityEntitlement,
      estimated_gratuity_amount: Number(estimatedGratuityAmount) || 0,
      other_recovery_consent: otherRecoveryConsent.trim() || null,
      interest_frozen: interestFrozen,
      interest_freeze_reason: interestFrozen ? interestFreezeReason : 'NONE',
      grace_period_end_date: gracePeriodEndDate || null,
      interest_freeze_remarks: interestFreezeRemarks.trim() || null,
      legal_action_taken: legalActionTaken,
      current_action_position: currentActionPosition.trim() || null,
      remarks: remarks.trim() || null,
      sureties: validSureties,
    }

    try {
      const created = await apiRequest<BondViolatorDetail>('/violators', {
        method: 'POST',
        body: JSON.stringify(payload),
      })
      navigate(`/violators/${encodeURIComponent(created.upf_number)}`)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to register bond violator.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div style={{ maxWidth: '1080px' }}>
      <div style={{ marginBottom: '18px' }}>
        <h1 style={{ margin: 0, fontSize: '21px', fontWeight: 700 }}>
          Register Bond Violator
        </h1>
        <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
          Internal Academic Establishments Division (AED) intake form for Active and Legacy (Old) bond violators.
        </p>
      </div>

      {error && (
        <div className="alert-error" style={{ marginBottom: '16px' }}>
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '18px' }}>
        {/* Section 1: Personal & Identification Details */}
        <div className="card">
          <h3 style={{ marginTop: 0, marginBottom: '14px', fontSize: '15.5px', color: '#7a1c1c' }}>
            1. Personal & Identification Details
          </h3>
          <div className="form-grid">
            <div className="form-group">
              <label>Title *</label>
              <select
                className="form-control"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
              >
                <option value="Mr">Mr</option>
                <option value="Mrs">Mrs</option>
                <option value="Miss">Miss</option>
                <option value="Dr">Dr</option>
                <option value="Prof">Prof</option>
                <option value="Rev">Rev</option>
              </select>
            </div>

            <div className="form-group">
              <label>Initials *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., A. B."
                value={initials}
                onChange={(e) => setInitials(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>Last Name / Surname *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., Perera"
                value={lastName}
                onChange={(e) => setLastName(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>UPF Number (or Legacy Code e.g. OLD-001) *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., 11656 or OLD-001"
                value={upfNumber}
                onChange={(e) => setUPFNumber(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>NIC / Passport No.</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., 925481234V"
                value={nicNumber}
                onChange={(e) => setNicNumber(e.target.value)}
              />
            </div>

            <div className="form-group" style={{ gridColumn: '1 / -1' }}>
              <label>Permanent Address</label>
              <input
                type="text"
                className="form-control"
                placeholder="Permanent residential address"
                value={permanentAddress}
                onChange={(e) => setPermanentAddress(e.target.value)}
              />
            </div>
          </div>
        </div>

        {/* Section 2: Employment & Study Leave Details */}
        <div className="card">
          <h3 style={{ marginTop: 0, marginBottom: '14px', fontSize: '15.5px', color: '#7a1c1c' }}>
            2. Employment & Study Leave Details
          </h3>
          <div className="form-grid">
            <div className="form-group">
              <label>Designation *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., Lecturer (Probationary)"
                value={designation}
                onChange={(e) => setDesignation(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>Department / Division *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., Statistics & Computer Science"
                value={department}
                onChange={(e) => setDepartment(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>Faculty *</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., Science"
                value={faculty}
                onChange={(e) => setFaculty(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>Date of First Appointment</label>
              <input
                type="date"
                className="form-control"
                value={firstAppointmentDate}
                onChange={(e) => setFirstAppointmentDate(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Agreement Signing Date</label>
              <input
                type="date"
                className="form-control"
                value={agreementDate}
                onChange={(e) => setAgreementDate(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Bonded Period Start</label>
              <input
                type="date"
                className="form-control"
                value={bondedPeriodStart}
                onChange={(e) => setBondedPeriodStart(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Bonded Period End</label>
              <input
                type="date"
                className="form-control"
                value={bondedPeriodEnd}
                onChange={(e) => setBondedPeriodEnd(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Study Leave Type</label>
              <select
                className="form-control"
                value={studyType}
                onChange={(e) => setStudyType(e.target.value as '' | 'LOCAL' | 'FOREIGN')}
              >
                <option value="">-- Not Specified --</option>
                <option value="FOREIGN">Foreign Study Leave</option>
                <option value="LOCAL">Local Study Leave</option>
              </select>
            </div>

            <div className="form-group">
              <label>Returned & Assumed Duty</label>
              <select
                className="form-control"
                value={returnedAssumedDuty}
                onChange={(e) =>
                  setReturnedAssumedDuty(e.target.value as 'UNKNOWN' | 'YES' | 'NO')
                }
              >
                <option value="NO">No</option>
                <option value="YES">Yes</option>
                <option value="UNKNOWN">Not Specified</option>
              </select>
            </div>

            <div className="form-group" style={{ gridColumn: '1 / -1' }}>
              <label>Country & Institution of Study</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., United Kingdom - University of Manchester"
                value={studyCountryInstitute}
                onChange={(e) => setStudyCountryInstitute(e.target.value)}
              />
            </div>
          </div>
        </div>

        {/* Section 3: Breach, Status & Financial Opening Balances */}
        <div className="card">
          <h3 style={{ marginTop: 0, marginBottom: '14px', fontSize: '15.5px', color: '#7a1c1c' }}>
            3. Breach Classification, Financial Opening Balances & Interest Controls
          </h3>
          <div className="form-grid">
            <div className="form-group">
              <label>Vacation of Post (VOP) Date</label>
              <input
                type="date"
                className="form-control"
                value={vopDate}
                onChange={(e) => setVOPDate(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Violator Cohort *</label>
              <select
                className="form-control"
                value={violatorGroup}
                onChange={(e) => setViolatorGroup(e.target.value as ViolatorGroup)}
              >
                <option value="ACTIVE">ACTIVE — Active Bond Violator</option>
                <option value="OLD">OLD — Old / Legacy Bond Violator</option>
              </select>
            </div>

            <div className="form-group">
              <label>Payment Activity Indicator *</label>
              <select
                className="form-control"
                value={paymentActivity}
                onChange={(e) => setPaymentActivity(e.target.value as PaymentActivity)}
              >
                <option value="NON_PAYING">Red Dot — Non-Paying / Unreachable</option>
                <option value="ACTIVE_PAYER">Green Dot — Active Payer</option>
              </select>
            </div>

            <div className="form-group">
              <label>Nature of Default</label>
              <select
                className="form-control"
                value={natureOfDefault}
                onChange={(e) => setNatureOfDefault(e.target.value)}
              >
                <option value="">-- Not Specified --</option>
                <option value="1">1 - Non-completion of study program</option>
                <option value="2">2 - Failure to resume duties on due date</option>
                <option value="3">3 - Ceased communication / Untraceable</option>
              </select>
            </div>

            <div className="form-group">
              <label>AED Recovery Status (1–7) *</label>
              <select
                className="form-control"
                value={statusCode}
                onChange={(e) => handleStatusChange(Number(e.target.value))}
              >
                {AED_STATUS_OPTIONS.map((opt) => (
                  <option key={opt.code} value={opt.code}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="form-group">
              <label>UGC Annex II Action Category (01–07) *</label>
              <select
                className="form-control"
                value={actionCategory}
                onChange={(e) => setActionCategory(e.target.value)}
              >
                {UGC_ACTION_OPTIONS.map((opt) => (
                  <option key={opt.code} value={opt.code}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="form-group">
              <label>Initial Bond Value (Rs.) *</label>
              <input
                type="number"
                step="0.01"
                min="0"
                className="form-control"
                value={initialBondValue}
                onChange={(e) => setInitialBondValue(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label>Bond Value Effective / Calculation Date</label>
              <input
                type="date"
                className="form-control"
                value={bondValueEffectiveDate}
                onChange={(e) => setBondValueEffectiveDate(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Bond Value Revision / Adjustment (+/- Rs.)</label>
              <input
                type="number"
                step="0.01"
                className="form-control"
                value={bondValueAdjustment}
                onChange={(e) => setBondValueAdjustment(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Bond Revision Remarks</label>
              <input
                type="text"
                className="form-control"
                placeholder="Reason for approved adjustment"
                value={bondRevisionRemarks}
                onChange={(e) => setBondRevisionRemarks(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Other Dues (Rs.) (Airfare / Notice Salary)</label>
              <input
                type="number"
                step="0.01"
                min="0"
                className="form-control"
                value={otherDues}
                onChange={(e) => setOtherDues(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Verified UPF Balance (Rs.)</label>
              <input
                type="number"
                step="0.01"
                min="0"
                className="form-control"
                placeholder="Optional"
                value={upfBalance}
                onChange={(e) => setUPFBalance(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>UPF Balance Valuation Date (As At)</label>
              <input
                type="date"
                className="form-control"
                value={upfBalanceAsAtDate}
                onChange={(e) => setUPFBalanceAsAtDate(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Gratuity Entitlement</label>
              <select
                className="form-control"
                value={gratuityEntitlement}
                onChange={(e) =>
                  setGratuityEntitlement(e.target.value as GratuityEntitlement)
                }
              >
                <option value="UNKNOWN">Unknown / Pending Verification</option>
                <option value="ENTITLED">Entitled</option>
                <option value="NOT_ENTITLED">Not Entitled</option>
              </select>
            </div>

            <div className="form-group">
              <label>Estimated Gratuity Amount (Rs.)</label>
              <input
                type="number"
                step="0.01"
                min="0"
                className="form-control"
                value={estimatedGratuityAmount}
                onChange={(e) => setEstimatedGratuityAmount(e.target.value)}
              />
            </div>

            <div className="form-group">
              <label>Consent for Other Recovery Sources</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., UPF, Gratuity & Pension Fund"
                value={otherRecoveryConsent}
                onChange={(e) => setOtherRecoveryConsent(e.target.value)}
              />
            </div>
          </div>

          {/* Interest Freeze / Exemption Controls */}
          <div
            style={{
              marginTop: '16px',
              padding: '12px 14px',
              background: '#f8fafc',
              border: '1px solid #e2e8f0',
              borderRadius: '6px',
            }}
          >
            <label
              style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: '8px',
                fontWeight: 700,
                cursor: 'pointer',
              }}
            >
              <input
                type="checkbox"
                checked={interestFrozen}
                onChange={(e) => {
                  const checked = e.target.checked
                  setInterestFrozen(checked)
                  if (checked && interestFreezeReason === 'NONE') {
                    setInterestFreezeReason('MANUAL_OVERRIDE')
                  } else if (!checked) {
                    setInterestFreezeReason('NONE')
                  }
                }}
              />
              Freeze Annual Compound Interest Accrual (UGC Circular No. 01/2024(i))
            </label>

            <div className="form-grid" style={{ marginTop: '10px' }}>
              <div className="form-group">
                <label>Interest Freeze / Exemption Reason</label>
                <select
                  className="form-control"
                  value={interestFreezeReason}
                  onChange={(e) => {
                    const reason = e.target.value as InterestFreezeReason
                    setInterestFreezeReason(reason)
                    setInterestFrozen(reason !== 'NONE')
                  }}
                >
                  <option value="NONE">None (Standard Annual Compounding)</option>
                  <option value="PRIOR_AGREED_PLAN">
                    Prior Agreed Recovery Plan (Before 01.01.2024)
                  </option>
                  <option value="LEGAL_ACTION">Under Legal / Court Action (Status 3)</option>
                  <option value="SALARY_DEDUCTION">
                    Monthly Salary Deduction Active (Status 7)
                  </option>
                  <option value="GRACE_PERIOD">
                    Governing Authority Approved Grace Period
                  </option>
                  <option value="MANUAL_OVERRIDE">Manual Administrative Exemption</option>
                </select>
              </div>

              <div className="form-group">
                <label>Grace Period End Date (If Applicable)</label>
                <input
                  type="date"
                  className="form-control"
                  value={gracePeriodEndDate}
                  onChange={(e) => setGracePeriodEndDate(e.target.value)}
                />
              </div>

              <div className="form-group">
                <label>Interest Freeze Audit Remarks</label>
                <input
                  type="text"
                  className="form-control"
                  placeholder="Council decision / circular reference"
                  value={interestFreezeRemarks}
                  onChange={(e) => setInterestFreezeRemarks(e.target.value)}
                />
              </div>
            </div>
          </div>
        </div>

        {/* Section 4: Sureties (1 to 3) */}
        <div className="card">
          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              marginBottom: '12px',
            }}
          >
            <h3 style={{ margin: 0, fontSize: '15.5px', color: '#7a1c1c' }}>
              4. Sureties / Guarantors (Up to 3)
            </h3>
            {sureties.length < 3 && (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={addSurety}
              >
                <Plus size={14} />
                Add Surety
              </button>
            )}
          </div>

          {sureties.length === 0 ? (
            <p style={{ color: '#64748b', margin: 0, fontSize: '13px' }}>
              No sureties added. Click “Add Surety” if guarantors are recorded on the bond agreement.
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}>
              {sureties.map((s, idx) => (
                <div
                  key={idx}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '1fr 1.6fr auto',
                    gap: '10px',
                    alignItems: 'end',
                    padding: '10px',
                    background: '#f8fafc',
                    border: '1px solid #e2e8f0',
                    borderRadius: '6px',
                  }}
                >
                  <div className="form-group">
                    <label>Surety #{idx + 1} Full Name</label>
                    <input
                      type="text"
                      className="form-control"
                      placeholder="Full name of guarantor"
                      value={s.full_name}
                      onChange={(e) => updateSurety(idx, 'full_name', e.target.value)}
                    />
                  </div>
                  <div className="form-group">
                    <label>Surety #{idx + 1} Permanent Address</label>
                    <input
                      type="text"
                      className="form-control"
                      placeholder="Address of guarantor"
                      value={s.address}
                      onChange={(e) => updateSurety(idx, 'address', e.target.value)}
                    />
                  </div>
                  <button
                    type="button"
                    className="icon-btn danger"
                    title="Remove Surety"
                    onClick={() => removeSurety(idx)}
                  >
                    <Trash2 size={15} />
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Section 5: Legal & Correspondence Remarks */}
        <div className="card">
          <h3 style={{ marginTop: 0, marginBottom: '14px', fontSize: '15.5px', color: '#7a1c1c' }}>
            5. Legal Action & Administrative Remarks
          </h3>
          <div className="form-grid">
            <div className="form-group">
              <label>Legal / University Action Taken</label>
              <select
                className="form-control"
                value={legalActionTaken ? 'YES' : 'NO'}
                onChange={(e) => setLegalActionTaken(e.target.value === 'YES')}
              >
                <option value="NO">No</option>
                <option value="YES">Yes</option>
              </select>
            </div>

            <div className="form-group" style={{ gridColumn: 'span 2' }}>
              <label>Current Legal / Court / Attorney General Stage</label>
              <input
                type="text"
                className="form-control"
                placeholder="e.g., Demand letter issued / Referred to Legal Officer / AG Dept"
                value={currentActionPosition}
                onChange={(e) => setCurrentActionPosition(e.target.value)}
              />
            </div>

            <div className="form-group" style={{ gridColumn: '1 / -1' }}>
              <label>General Administrative Remarks</label>
              <textarea
                rows={3}
                className="form-control"
                placeholder="Correspondence history, council approvals, or FR 109 notes"
                value={remarks}
                onChange={(e) => setRemarks(e.target.value)}
              />
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '12px' }}>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => navigate('/violators')}
          >
            Cancel
          </button>
          <button type="submit" className="btn btn-primary" disabled={submitting}>
            <UserPlus size={16} />
            {submitting ? 'Registering Violator...' : 'Register Bond Violator'}
          </button>
        </div>
      </form>
    </div>
  )
}