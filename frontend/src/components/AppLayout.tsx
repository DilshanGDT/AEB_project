import { useEffect, useRef, useState, type FormEvent } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import {
  BarChart3,
  ChevronDown,
  FileText,
  KeyRound,
  LogOut,
  Percent,
  UserCheck,
  UserPlus,
  Users,
} from 'lucide-react'
import { useAuth } from '../context/auth-context'
import { apiRequest, ApiError } from '../api/client'

export function AppLayout() {
  const { user, canWrite, isMasterAdmin, logout } = useAuth()
  const navigate = useNavigate()

  const [menuOpen, setMenuOpen] = useState(false)
  const [showLogoutModal, setShowLogoutModal] = useState(false)
  const [showPasswordModal, setShowPasswordModal] = useState(false)

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [pwError, setPwError] = useState('')
  const [pwSuccess, setPwSuccess] = useState('')
  const [pwSaving, setPwSaving] = useState(false)

  const menuRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  const handleConfirmLogout = async () => {
    setShowLogoutModal(false)
    await logout()
    navigate('/login', { replace: true })
  }

  const openPasswordModal = () => {
    setMenuOpen(false)
    setCurrentPassword('')
    setNewPassword('')
    setConfirmPassword('')
    setPwError('')
    setPwSuccess('')
    setShowPasswordModal(true)
  }

  const handlePasswordSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setPwError('')
    setPwSuccess('')

    if (newPassword.length < 10) {
      setPwError('New password must be at least 10 characters long.')
      return
    }
    if (newPassword !== confirmPassword) {
      setPwError('New password and confirmation do not match.')
      return
    }

    setPwSaving(true)
    try {
      await apiRequest('/auth/password', {
        method: 'PUT',
        body: JSON.stringify({
          current_password: currentPassword,
          new_password: newPassword,
        }),
      })
      setPwSuccess('Password updated successfully.')
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
    } catch (err) {
      setPwError(err instanceof ApiError ? err.message : 'Failed to update password.')
    } finally {
      setPwSaving(false)
    }
  }

  const initials = user?.full_name
    ? user.full_name
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((n) => n[0].toUpperCase())
        .join('')
    : 'AD'

  return (
    <div className="app-shell">
      {/* Top Navigation Bar */}
      <header className="topbar">
        <div className="topbar-brand">
          {/* University of Peradeniya Institutional Emblem */}
          <svg width="38" height="38" viewBox="0 0 48 48" fill="none" aria-hidden="true">
            <circle cx="24" cy="24" r="22" fill="#FEF3C7" stroke="#D97706" strokeWidth="2.5" />
            <path d="M24 9L36 16V26C36 33.5 30.8 38.8 24 41C17.2 38.8 12 33.5 12 26V16L24 9Z" fill="#7A1C1C" />
            <circle cx="24" cy="24" r="5" fill="#FDE68A" />
          </svg>
          <div>
            <div className="topbar-subtitle">UNIVERSITY OF PERADENIYA</div>
            <div className="topbar-title">
              Academic Establishments Division — Bond Violator Management System
            </div>
          </div>
        </div>

        {/* Right User Menu */}
        <div className="user-menu-wrapper" ref={menuRef}>
          <button
            type="button"
            className="user-menu-trigger"
            onClick={() => setMenuOpen((prev) => !prev)}
          >
            <span className="user-avatar-circle">{initials}</span>
            <span style={{ fontWeight: 600, fontSize: '13.5px' }}>{user?.full_name}</span>
            <span className="user-role-pill">{user?.role}</span>
            <ChevronDown size={15} />
          </button>

          {menuOpen && (
            <div className="user-dropdown">
              <div className="user-dropdown-header">
                <div style={{ fontWeight: 600, color: '#0f172a' }}>{user?.full_name}</div>
                <div>{user?.email}</div>
              </div>
              <button type="button" className="user-dropdown-item" onClick={openPasswordModal}>
                <KeyRound size={15} />
                Change Password
              </button>
              <button
                type="button"
                className="user-dropdown-item danger"
                onClick={() => {
                  setMenuOpen(false)
                  setShowLogoutModal(true)
                }}
              >
                <LogOut size={15} />
                Logout
              </button>
            </div>
          )}
        </div>
      </header>

      {/* Main Split-Screen Workspace */}
      <div className="workspace-body">
        <aside className="sidebar">
          <div className="sidebar-section-label">AED Operations</div>

          <NavLink
            to="/"
            end
            className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
          >
            <BarChart3 size={17} />
            Dashboard & Reports
          </NavLink>

          {canWrite && (
            <NavLink
              to="/register"
              className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
            >
              <UserPlus size={17} />
              Register Bond Violator
            </NavLink>
          )}

          <NavLink
            to="/violators"
            className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
          >
            <Users size={17} />
            All Bond Violators
          </NavLink>

          <NavLink
            to="/audit-logs"
            className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
          >
            <FileText size={17} />
            Audit Logs
          </NavLink>

          {isMasterAdmin && (
            <>
              <div className="sidebar-section-label">System Administration</div>
              <NavLink
                to="/settings/interest-rates"
                className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
              >
                <Percent size={17} />
                Annual Interest Rates
              </NavLink>
              <NavLink
                to="/users"
                className={({ isActive }) => `sidebar-link${isActive ? ' active' : ''}`}
              >
                <UserCheck size={17} />
                User Management
              </NavLink>
            </>
          )}

          {!canWrite && (
            <div
              style={{
                marginTop: 'auto',
                padding: '10px 12px',
                background: 'rgba(255,255,255,0.06)',
                borderRadius: '6px',
                fontSize: '12px',
                color: '#cbd5e1',
              }}
            >
              <strong>View-Only Mode ({user?.role})</strong>: Editing and registration actions are disabled.
            </div>
          )}
        </aside>

        <main className="main-content">
          <Outlet />
        </main>
      </div>

      {/* Logout Confirmation Modal */}
      {showLogoutModal && (
        <div className="modal-backdrop">
          <div className="modal-card" style={{ maxWidth: '400px' }}>
            <h3 style={{ marginTop: 0, marginBottom: '8px' }}>Confirm Logout</h3>
            <p style={{ color: '#475569', marginTop: 0, marginBottom: '20px' }}>
              Are you sure you want to log out?
            </p>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => setShowLogoutModal(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-danger"
                onClick={() => void handleConfirmLogout()}
              >
                Logout
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Change Password Modal */}
      {showPasswordModal && (
        <div className="modal-backdrop">
          <div className="modal-card" style={{ maxWidth: '430px' }}>
            <h3 style={{ marginTop: 0, marginBottom: '14px' }}>Change Account Password</h3>

            {pwError && (
              <div className="alert-error" style={{ marginBottom: '12px' }}>
                {pwError}
              </div>
            )}
            {pwSuccess && (
              <div className="alert-success" style={{ marginBottom: '12px' }}>
                {pwSuccess}
              </div>
            )}

            <form onSubmit={handlePasswordSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div className="form-group">
                <label>Current Password</label>
                <input
                  type="password"
                  className="form-control"
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>New Password (Minimum 10 Characters)</label>
                <input
                  type="password"
                  className="form-control"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  minLength={10}
                  required
                />
              </div>
              <div className="form-group">
                <label>Confirm New Password</label>
                <input
                  type="password"
                  className="form-control"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  minLength={10}
                  required
                />
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '8px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setShowPasswordModal(false)}
                >
                  Close
                </button>
                <button type="submit" className="btn btn-primary" disabled={pwSaving}>
                  {pwSaving ? 'Updating...' : 'Update Password'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}