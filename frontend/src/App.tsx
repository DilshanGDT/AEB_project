import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AppLayout } from './components/AppLayout'
import { LoginPage } from './pages/LoginPage'
import { DashboardPage } from './pages/DashboardPage'
import { RegisterViolatorPage } from './pages/RegisterViolatorPage'
import { ViolatorsDirectoryPage } from './pages/ViolatorsDirectoryPage'

function ComingSoonView({ title }: { title: string }) {
  return (
    <div className="card">
      <h2 style={{ marginTop: 0 }}>{title}</h2>
      <p style={{ color: '#475569', marginBottom: 0 }}>
        This view will be implemented in the next step.
      </p>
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
            path="/"
            element={
              <ProtectedRoute>
                <AppLayout />
              </ProtectedRoute>
            }
          >
            <Route index element={<DashboardPage />} />
            <Route
              path="register"
              element={
                <ProtectedRoute
                  allowedRoles={[
                    'MASTER_ADMIN',
                    'AED_HANDLER',
                    'DEPUTY_REGISTRAR',
                    'ASSISTANT_REGISTRAR',
                  ]}
                >
                  <RegisterViolatorPage />
                </ProtectedRoute>
              }
            />
            <Route path="violators" element={<ViolatorsDirectoryPage />} />
            <Route
              path="violators/:upfNumber"
              element={<ComingSoonView title="Bond Violator Profile & Ledger (Step 10)" />}
            />
            <Route path="audit-logs" element={<ComingSoonView title="System Audit Logs (Step 11)" />} />
            <Route
              path="settings/interest-rates"
              element={
                <ProtectedRoute allowedRoles={['MASTER_ADMIN']}>
                  <ComingSoonView title="Annual CBSL AWLR Interest Rates (Step 11)" />
                </ProtectedRoute>
              }
            />
            <Route
              path="users"
              element={
                <ProtectedRoute allowedRoles={['MASTER_ADMIN']}>
                  <ComingSoonView title="Staff User Management (Step 11)" />
                </ProtectedRoute>
              }
            />
          </Route>

          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}