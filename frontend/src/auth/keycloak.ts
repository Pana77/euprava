import Keycloak from 'keycloak-js'

const keycloak = new Keycloak({
  url: import.meta.env.VITE_KEYCLOAK_URL || 'http://localhost:8081',
  realm: import.meta.env.VITE_KEYCLOAK_REALM || 'opengov',
  clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID || 'opengov-frontend'
})
let initialization: Promise<boolean> | undefined
const sessionKey = 'opengov:sessionPresent'

async function initializeAdapter() {
  const redirectUri = window.location.origin + window.location.pathname
  const restore = sessionStorage.getItem(sessionKey) === 'true'
  let available = false
  if (restore) {
    try {
      const response = await fetch(
        (import.meta.env.VITE_KEYCLOAK_URL || 'http://localhost:8081') + '/realms/' +
        (import.meta.env.VITE_KEYCLOAK_REALM || 'opengov') + '/.well-known/openid-configuration',
        { signal: AbortSignal.timeout(3000) }
      )
      available = response.ok
    } catch { /* Public pages remain available when Keycloak is offline. */ }
  }
  const authenticated = await keycloak.init({
    ...(restore && available ? { onLoad: 'check-sso' as const } : {}),
    pkceMethod: 'S256', checkLoginIframe: false, redirectUri
  })
  if (authenticated) sessionStorage.setItem(sessionKey, 'true')
  else if (available) sessionStorage.removeItem(sessionKey)
  return authenticated
}

export function initializeAuth() {
  if (!initialization) {
    const route = window.location.hash.slice(1)
    if (route.startsWith('/') && !route.startsWith('//')) sessionStorage.setItem('opengov:returnRoute', route)
    initialization = initializeAdapter()
  }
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
  keycloak.onAuthSuccess = () => { sessionStorage.setItem(sessionKey, 'true'); update() }
  keycloak.onAuthLogout = () => { sessionStorage.removeItem(sessionKey); update() }
  keycloak.onAuthRefreshSuccess = update
  keycloak.onAuthRefreshError = () => { sessionStorage.removeItem(sessionKey); keycloak.clearToken(); update() }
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
  sessionStorage.removeItem(sessionKey)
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
    sessionStorage.removeItem(sessionKey)
    keycloak.clearToken()
    throw new Error('Session expired')
  }
}
