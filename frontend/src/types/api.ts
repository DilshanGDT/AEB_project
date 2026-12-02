export type UserRole =
  | 'MASTER_ADMIN'
  | 'AED_HANDLER'
  | 'DEPUTY_REGISTRAR'
  | 'ASSISTANT_REGISTRAR'
  | 'BURSAR'

export interface User {
  id: number
  email: string
  full_name: string
  role: UserRole
  is_active: boolean
  created_by?: number | null
  created_at: string
  updated_at: string
}

export interface AnnualInterestRate {
  rate_year: number
  awlr_rate: number
  circular_ref: string
  effective_from: string
  updated_by?: number | null
  created_at: string
  updated_at: string
}

export interface Surety {
  id?: number
  violator_id?: number
  surety_order: number
  full_name: string
  address: string
}

export type ViolatorGroup = 'ACTIVE' | 'OLD'
export type PaymentActivity = 'ACTIVE_PAYER' | 'NON_PAYING'
export type GratuityEntitlement = 'ENTITLED' | 'NOT_ENTITLED' | 'UNKNOWN'
export type InterestFreezeReason =
  | 'NONE'
  | 'PRIOR_AGREED_PLAN'
  | 'LEGAL_ACTION'
  | 'SALARY_DEDUCTION'
  | 'GRACE_PERIOD'
  | 'MANUAL_OVERRIDE'

export interface BondViolatorInput {
  upf_number: string
  violator_group: ViolatorGroup
  payment_activity: PaymentActivity
  status_code: number
  action_category: string
  title: string
  initials: string
  last_name: string
  nic_number?: string | null
  permanent_address?: string | null
  designation: string
  department: string
  faculty: string
  first_appointment_date?: string | null
  agreement_date?: string | null
  bonded_period_start?: string | null
  bonded_period_end?: string | null
  study_type?: 'LOCAL' | 'FOREIGN' | null
  study_country_institute?: string | null
  returned_assumed_duty?: boolean | null
  vop_date?: string | null
  nature_of_default?: number | null
  initial_bond_value: number
  bond_value_effective_date?: string | null
  bond_value_adjustment: number
  bond_revision_remarks?: string | null
  other_dues: number
  upf_balance?: number | null
  upf_balance_as_at_date?: string | null
  gratuity_entitlement: GratuityEntitlement
  estimated_gratuity_amount: number
  other_recovery_consent?: string | null
  interest_frozen: boolean
  interest_freeze_reason: InterestFreezeReason
  grace_period_end_date?: string | null
  interest_freeze_remarks?: string | null
  legal_action_taken: boolean
  current_action_position?: string | null
  remarks?: string | null
  sureties?: Surety[]
}

export interface BondViolatorSummary extends BondViolatorInput {
  id: number
  transferred_to_old_at?: string | null
  created_at: string
  updated_at: string
  effective_bond_value: number
  recovery_bond_value: number
  pending_upf_offset: number
  balance_bond_value: number
  recovery_other_dues: number
  balance_other_dues: number
  principal_plus_other_dues_balance: number
  total_accrued_interest: number
  recovery_interest: number
  balance_interest: number
  total_outstanding_liability: number
  is_fully_settled: boolean
}

export type PaymentType = 'DIRECT' | 'SALARY' | 'UPF' | 'GRATUITY'

export interface PaymentReceipt {
  id: number
  violator_id: number
  payment_year: number
  payment_month: number
  payment_date: string
  receipt_number?: string | null
  receipt_type?: string | null
  payment_type: PaymentType
  cheque_number?: string | null
  cheque_realised: boolean
  account_code?: string | null
  total_amount: number
  allocated_bond_value: number
  allocated_other_dues: number
  allocated_interest: number
  remarks?: string | null
  created_at: string
}

export interface YearlyPaymentsResponse {
  year: number
  monthly_totals: Record<string, number>
  yearly_total: number
  receipts: PaymentReceipt[]
}

export interface UpfApplication {
  id: number
  violator_id: number
  upf_submission_date: string
  effective_interest_year: number
  pending_upf_amount: number
  estimated_gratuity: number
  status: 'PENDING_UPF' | 'SETTLED_UPF' | 'REJECTED'
  settled_date?: string | null
  actual_received_amount?: number | null
  receipt_number?: string | null
  settlement_payment_id?: number | null
  remarks?: string | null
  created_at: string
}

export interface AnnualInterestLedger {
  id: number
  violator_id: number
  interest_year: number
  calculation_date: string
  opening_principal_base: number
  pending_upf_deducted: number
  prior_unpaid_interest: number
  applied_rate: number
  interest_amount: number
  is_frozen: boolean
  freeze_reason?: string | null
  calculated_at: string
}

export interface BondViolatorDetail extends BondViolatorSummary {
  interest_ledger: AnnualInterestLedger[]
  upf_applications: UpfApplication[]
  payments: PaymentReceipt[]
}

export interface FilterOptionsResponse {
  designations: string[]
  departments: string[]
  faculties: string[]
  vop_years: number[]
}

export interface StatusBreakdownItem {
  status_code: number
  label: string
  count: number
  total_liability: number
}

export interface DashboardOverview {
  as_at_date: string
  total_active_violators: number
  total_old_violators: number
  fully_settled_count: number
  active_payers_count: number
  non_paying_count: number
  outstanding_bond_value: number
  outstanding_other_dues: number
  outstanding_interest: number
  total_outstanding_liability: number
  status_distribution: StatusBreakdownItem[]
}

export interface StatutoryReport {
  report_id: string
  title: string
  subtitle: string
  as_at_date: string
  headers: string[]
  keys: string[]
  rows: Record<string, unknown>[]
  totals?: Record<string, unknown>
  footer_notes?: string[]
}

export interface AuditLog {
  id: number
  user_email: string
  user_role: string
  action: string
  entity_type: string
  entity_identifier: string
  description: string
  old_values?: unknown
  new_values?: unknown
  ip_address?: string | null
  created_at: string
}

export interface AuditLogsPage {
  total: number
  page: number
  limit: number
  items: AuditLog[]
}