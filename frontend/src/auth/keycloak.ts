import Keycloak from 'keycloak-js'

const keycloak = new Keycloak({
  url: import.meta.env.VITE_KEYCLOAK_URL || 'http://localhost:8081',
  realm: import.meta.env.VITE_KEYCLOAK_REALM || 'opengov',
  clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID || 'opengov-frontend'
})
let initialization: Promise<boolean> | undefined

export function initializeAuth() {
  if (!initialization) initialization = keycloak.init({ pkceMethod: 'S256', checkLoginIframe: false })
  return initialization
}
export function authSnapshot() {
  return {
    authenticated: !!keycloak.authenticated,
    subject: keycloak.subject || '',
    roles: keycloak.realmAccess?.roles || []
  }
}
export function listenForAuthChanges(update: () => void) {
  keycloak.onAuthSuccess = update
  keycloak.onAuthLogout = update
  keycloak.onAuthRefreshSuccess = update
  keycloak.onAuthRefreshError = () => { keycloak.clearToken(); update() }
  keycloak.onTokenExpired = () => {
    keycloak.updateToken(30).then(update).catch(() => { keycloak.clearToken(); update() })
  }
  return () => {
    keycloak.onAuthSuccess = undefined
    keycloak.onAuthLogout = undefined
    keycloak.onAuthRefreshSuccess = undefined
    keycloak.onAuthRefreshError = undefined
    keycloak.onTokenExpired = undefined
  }
}
export async function login() {
  sessionStorage.setItem('opengov:returnRoute', window.location.hash.slice(1) || '/')
  await keycloak.login({ redirectUri: window.location.origin + window.location.pathname })
}
export async function logout() {
  await keycloak.logout({ redirectUri: window.location.origin + window.location.pathname })
}
export function restoreRoute() {
  const route = sessionStorage.getItem('opengov:returnRoute')
  sessionStorage.removeItem('opengov:returnRoute')
  if (route && route.startsWith('/') && !route.startsWith('//')) window.location.hash = route
}
export async function accessToken() {
  if (!keycloak.authenticated) throw new Error('Authentication required')
  try {
    await keycloak.updateToken(30)
    if (!keycloak.token) throw new Error('Access token unavailable')
    return keycloak.token
  } catch {
    keycloak.clearToken()
    throw new Error('Session expired')
  }
}
