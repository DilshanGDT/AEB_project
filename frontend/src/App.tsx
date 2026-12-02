import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { useAuth } from './context/auth-context'
import { ProtectedRoute } from './components/ProtectedRoute'
import { LoginPage } from './pages/LoginPage'

function TempHomeShell() {
  const { user, logout } = useAuth()
  return (
    <div style={{ padding: '32px', maxWidth: '720px', margin: '0 auto' }}>
      <div className="card">
        <h2 style={{ marginTop: 0 }}>Authenticated as {user?.full_name}</h2>
        <p>
          <strong>Email:</strong> {user?.email} | <strong>Role:</strong> {user?.role}
        </p>
        <p style={{ color: '#475569' }}>
          Cookie-based authentication is verified and working. Ready for Step 8 (Split-Screen Layout, Dashboard Charts & Statutory Report Tables 1–7).
        </p>
        <button className="btn btn-secondary" onClick={() => void logout()}>
          Test Logout
        </button>
      </div>
    </div>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route
            path="/*"
            element={
              <ProtectedRoute>
                <TempHomeShell />
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}