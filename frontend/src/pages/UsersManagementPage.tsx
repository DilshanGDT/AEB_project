import { useEffect, useState, type FormEvent } from 'react'
import { Check, Pencil, UserPlus, X } from 'lucide-react'
import { apiRequest, ApiError } from '../api/client'
import { useAuth } from '../context/auth-context'
import type { User, UserRole } from '../types/api'

const ROLE_OPTIONS: { value: UserRole; label: string }[] = [
  { value: 'AED_HANDLER', label: 'AED_HANDLER (Operational CRUD)' },
  { value: 'DEPUTY_REGISTRAR', label: 'DEPUTY_REGISTRAR (Operational CRUD)' },
  { value: 'ASSISTANT_REGISTRAR', label: 'ASSISTANT_REGISTRAR (Operational CRUD)' },
  { value: 'BURSAR', label: 'BURSAR (Strictly View-Only)' },
  { value: 'MASTER_ADMIN', label: 'MASTER_ADMIN (Full System Owner)' },
]

export function UsersManagementPage() {
  const { user: currentUser } = useAuth()

  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState<boolean>(true)
  const [error, setError] = useState<string>('')
  const [notice, setNotice] = useState<string>('')
  const [reloadTick, setReloadTick] = useState<number>(0)

  // Create Staff User Modal
  const [showCreateModal, setShowCreateModal] = useState<boolean>(false)
  const [newEmail, setNewEmail] = useState<string>('')
  const [newFullName, setNewFullName] = useState<string>('')
  const [newRole, setNewRole] = useState<UserRole>('AED_HANDLER')
  const [newPassword, setNewPassword] = useState<string>('')
  const [creating, setCreating] = useState<boolean>(false)

  // Inline Row Edit State
  const [editingUserId, setEditingUserId] = useState<number | null>(null)
  const [editFullName, setEditFullName] = useState<string>('')
  const [editRole, setEditRole] = useState<UserRole>('AED_HANDLER')
  const [editActive, setEditActive] = useState<boolean>(true)
  const [savingEdit, setSavingEdit] = useState<boolean>(false)

  useEffect(() => {
    let active = true
    apiRequest<User[]>('/users')
      .then((list) => {
        if (!active) return
        setUsers(list)
        setError('')
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(err instanceof ApiError ? err.message : 'Failed to load staff users')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadTick])

  const openCreateModal = () => {
    setNewEmail('')
    setNewFullName('')
    setNewRole('AED_HANDLER')
    setNewPassword('')
    setError('')
    setShowCreateModal(true)
  }

  const handleCreateUser = async (e: FormEvent) => {
    e.preventDefault()
    setCreating(true)
    setError('')
    setNotice('')

    try {
      const created = await apiRequest<User>('/users', {
        method: 'POST',
        body: JSON.stringify({
          email: newEmail.trim(),
          full_name: newFullName.trim(),
          role: newRole,
          password: newPassword,
        }),
      })
      setShowCreateModal(false)
      setNotice(`Created staff account for ${created.full_name} (${created.email}) as ${created.role}.`)
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to create staff account')
    } finally {
      setCreating(false)
    }
  }

  const startEdit = (u: User) => {
    setEditingUserId(u.id)
    setEditFullName(u.full_name)
    setEditRole(u.role)
    setEditActive(u.is_active)
    setError('')
    setNotice('')
  }

  const saveEdit = async (u: User) => {
    setSavingEdit(true)
    setError('')
    setNotice('')

    try {
      await apiRequest<User>(`/users/${u.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          full_name: editFullName.trim(),
          role: editRole,
          is_active: editActive,
        }),
      })
      setEditingUserId(null)
      setNotice(
        `Updated permissions for ${u.email}.${!editActive ? ' Active sessions immediately revoked.' : ''}`
      )
      setReloadTick((t) => t + 1)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to update staff account')
    } finally {
      setSavingEdit(false)
    }
  }

  return (
    <div style={{ maxWidth: '1040px', display: 'flex', flexDirection: 'column', gap: '16px' }}>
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
            Administrative Staff User Management
          </h1>
          <p style={{ margin: '2px 0 0', color: '#475569', fontSize: '13px' }}>
            Provision university administrative accounts, assign RBAC roles, or deactivate accounts with immediate session revocation.
          </p>
        </div>

        <button type="button" className="btn btn-primary" onClick={openCreateModal}>
          <UserPlus size={16} /> Provision Staff Account
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {notice && <div className="alert-success">{notice}</div>}

      <div className="table-wrapper">
        <table className="data-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Full Name</th>
              <th>University Email</th>
              <th>RBAC Role</th>
              <th className="text-center">Account Status</th>
              <th>Created At</th>
              <th className="text-center">Actions</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={7} className="text-center" style={{ padding: '22px', color: '#64748b' }}>
                  Loading staff accounts...
                </td>
              </tr>
            ) : (
              users.map((u) => {
                const isEditing = editingUserId === u.id
                const isSelf = currentUser?.id === u.id
                return (
                  <tr key={u.id}>
                    <td>#{u.id}</td>
                    <td>
                      {isEditing ? (
                        <input
                          type="text"
                          className="inline-input"
                          value={editFullName}
                          onChange={(e) => setEditFullName(e.target.value)}
                        />
                      ) : (
                        <strong>{u.full_name}</strong>
                      )}
                    </td>
                    <td>{u.email}</td>
                    <td>
                      {isEditing ? (
                        <select
                          className="inline-input"
                          value={editRole}
                          disabled={isSelf}
                          onChange={(e) => setEditRole(e.target.value as UserRole)}
                        >
                          {ROLE_OPTIONS.map((r) => (
                            <option key={r.value} value={r.value}>
                              {r.label}
                            </option>
                          ))}
                        </select>
                      ) : (
                        <span
                          className={`badge ${
                            u.role === 'MASTER_ADMIN'
                              ? 'badge-old'
                              : u.role === 'BURSAR'
                              ? 'badge-frozen'
                              : 'badge-active'
                          }`}
                        >
                          {u.role}
                        </span>
                      )}
                    </td>
                    <td className="text-center">
                      {isEditing ? (
                        <label style={{ display: 'inline-flex', alignItems: 'center', gap: '6px', cursor: isSelf ? 'not-allowed' : 'pointer' }}>
                          <input
                            type="checkbox"
                            checked={editActive}
                            disabled={isSelf}
                            onChange={(e) => setEditActive(e.target.checked)}
                          />
                          {editActive ? 'Active' : 'Deactivated'}
                        </label>
                      ) : u.is_active ? (
                        <span className="badge badge-settled">Active</span>
                      ) : (
                        <span className="badge badge-danger">Deactivated</span>
                      )}
                    </td>
                    <td style={{ fontSize: '12px', color: '#475569' }}>
                      {new Date(u.created_at).toLocaleDateString('en-GB')}
                    </td>
                    <td className="text-center">
                      {isEditing ? (
                        <div style={{ display: 'inline-flex', gap: '6px' }}>
                          <button
                            type="button"
                            className="icon-btn save"
                            title="Save User Changes"
                            disabled={savingEdit}
                            onClick={() => void saveEdit(u)}
                          >
                            <Check size={14} />
                          </button>
                          <button
                            type="button"
                            className="icon-btn"
                            title="Cancel"
                            onClick={() => setEditingUserId(null)}
                          >
                            <X size={14} />
                          </button>
                        </div>
                      ) : (
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => startEdit(u)}
                        >
                          <Pencil size={13} /> Edit
                        </button>
                      )}
                    </td>
                  </tr>
                )
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Provision New Staff Account Modal */}
      {showCreateModal && (
        <div className="modal-backdrop">
          <div className="modal-card" style={{ maxWidth: '460px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h3 style={{ margin: 0 }}>Provision Staff Account</h3>
              <button type="button" className="icon-btn" onClick={() => setShowCreateModal(false)}>
                <X size={15} />
              </button>
            </div>

            <form onSubmit={handleCreateUser} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Full Name *</label>
                <input
                  type="text"
                  className="form-control"
                  placeholder="e.g., K. M. Nimal Perera"
                  value={newFullName}
                  onChange={(e) => setNewFullName(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label>University Email *</label>
                <input
                  type="email"
                  className="form-control"
                  placeholder="e.g., officer.aed@pdn.ac.lk"
                  value={newEmail}
                  onChange={(e) => setNewEmail(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label>Assigned RBAC Role *</label>
                <select
                  className="form-control"
                  value={newRole}
                  onChange={(e) => setNewRole(e.target.value as UserRole)}
                >
                  {ROLE_OPTIONS.map((r) => (
                    <option key={r.value} value={r.value}>
                      {r.label}
                    </option>
                  ))}
                </select>
              </div>

              <div className="form-group">
                <label>Initial Password (Minimum 10 Characters) *</label>
                <input
                  type="password"
                  minLength={10}
                  className="form-control"
                  placeholder="Enter strong temporary password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  required
                />
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '6px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={creating}
                  onClick={() => setShowCreateModal(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={creating}>
                  <UserPlus size={15} /> {creating ? 'Creating...' : 'Create Staff Account'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}