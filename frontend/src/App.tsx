import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AppLayout } from './components/AppLayout'
import { LoginPage } from './pages/LoginPage'
import { DashboardPage } from './pages/DashboardPage'
import { RegisterViolatorPage } from './pages/RegisterViolatorPage'
import { ViolatorsDirectoryPage } from './pages/ViolatorsDirectoryPage'
import { ViolatorDetailPage } from './pages/ViolatorDetailPage'
import { AuditLogsPage } from './pages/AuditLogsPage'
import { InterestRatesPage } from './pages/InterestRatesPage'
import { UsersManagementPage } from './pages/UsersManagementPage'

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
            <Route path="violators/:upfNumber" element={<ViolatorDetailPage />} />
            <Route path="audit-logs" element={<AuditLogsPage />} />
            <Route
              path="settings/interest-rates"
              element={
                <ProtectedRoute allowedRoles={['MASTER_ADMIN']}>
                  <InterestRatesPage />
                </ProtectedRoute>
              }
            />
            <Route
              path="users"
              element={
                <ProtectedRoute allowedRoles={['MASTER_ADMIN']}>
                  <UsersManagementPage />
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