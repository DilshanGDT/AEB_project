import { useEffect, useState, type ReactNode } from 'react'
import { apiRequest } from '../api/client'
import type { User } from '../types/api'
import { AuthContext } from './auth-context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  const refreshUser = async () => {
    try {
      const profile = await apiRequest<User>('/auth/me')
      setUser(profile)
    } catch {
      setUser(null)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    let active = true
    apiRequest<User>('/auth/me')
      .then((profile) => {
        if (active) setUser(profile)
      })
      .catch(() => {
        if (active) setUser(null)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  const login = async (email: string, password: string) => {
    const loggedInUser = await apiRequest<User>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
    setUser(loggedInUser)
  }

  const logout = async () => {
    try {
      await apiRequest('/auth/logout', { method: 'POST' })
    } finally {
      setUser(null)
    }
  }

  const canWrite = Boolean(user && user.role !== 'BURSAR')
  const isMasterAdmin = Boolean(user && user.role === 'MASTER_ADMIN')

  return (
    <AuthContext.Provider
      value={{ user, loading, canWrite, isMasterAdmin, login, logout, refreshUser }}
    >
      {children}
    </AuthContext.Provider>
  )
}