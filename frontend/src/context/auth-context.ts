import { createContext, useContext } from 'react'
import type { User } from '../types/api'

export interface AuthContextValue {
  user: User | null
  loading: boolean
  canWrite: boolean
  isMasterAdmin: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
  refreshUser: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}