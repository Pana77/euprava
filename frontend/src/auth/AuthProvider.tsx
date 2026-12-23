import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import * as keycloak from './keycloak'

type AuthState = ReturnType<typeof keycloak.authSnapshot> & { status: 'loading' | 'ready' | 'unavailable' }
type AuthContextValue = AuthState & { login: () => Promise<void>; logout: () => Promise<void> }
const empty: AuthContextValue = {
  status: 'unavailable', authenticated: false, subject: '', roles: [],
  login: async () => { throw new Error('Authentication unavailable') },
  logout: async () => { throw new Error('Authentication unavailable') }
}
const AuthContext = createContext<AuthContextValue>(empty)
export function useAuth() { return useContext(AuthContext) }

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ ...empty, status: 'loading' })
  useEffect(() => {
    let active = true
    const update = () => { if (active) setState({ ...keycloak.authSnapshot(), status: 'ready' }) }
    const unsubscribe = keycloak.listenForAuthChanges(update)
    keycloak.initializeAuth().then(() => {
      if (!active) return
      if (keycloak.authSnapshot().authenticated) keycloak.restoreRoute()
      update()
    }).catch(() => {
      if (active) setState({ ...empty, status: 'unavailable' })
    })
    return () => { active = false; unsubscribe() }
  }, [])
  return <AuthContext.Provider value={{ ...state, login: keycloak.login, logout: keycloak.logout }}>{children}</AuthContext.Provider>
}
