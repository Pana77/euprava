import { beforeEach, describe, expect, it, vi } from 'vitest'

const adapter = vi.hoisted(() => ({
  authenticated: true, subject: 'test-user', realmAccess: { roles: ['citizen'] }, token: 'test-token',
  init: vi.fn(async () => true), login: vi.fn(async () => {}), logout: vi.fn(async () => {}),
  updateToken: vi.fn(async () => true), clearToken: vi.fn()
}))
vi.mock('keycloak-js', () => ({ default: class { constructor() { return adapter } } }))

import { initializeAuth, login, logout, accessToken, authSnapshot } from './keycloak'

beforeEach(() => { vi.clearAllMocks(); sessionStorage.clear() })
describe('Keycloak adapter integration', () => {
  it('initializes with S256 PKCE and keeps the token in memory', async () => {
    await initializeAuth()
    expect(adapter.init).toHaveBeenCalledWith({
      pkceMethod: 'S256', checkLoginIframe: false,
      redirectUri: location.origin + location.pathname
    })
    expect(await accessToken()).toBe('test-token')
    expect(localStorage.length).toBe(0)
    expect(sessionStorage.getItem('opengov:sessionPresent')).toBe('true')
    expect(Object.values(sessionStorage)).not.toContain('test-token')
    expect(authSnapshot().roles).toContain('citizen')
  })
  it('redirects for login and logout', async () => {
    await login(); await logout()
    expect(adapter.login).toHaveBeenCalledWith({ redirectUri: location.origin + location.pathname })
    expect(adapter.logout).toHaveBeenCalledWith({ redirectUri: location.origin + location.pathname })
  })
  it('clears an expired session when refresh fails', async () => {
    adapter.updateToken.mockRejectedValueOnce(new Error('expired'))
    await expect(accessToken()).rejects.toThrow('Session expired')
    expect(adapter.clearToken).toHaveBeenCalled()
  })
  it('keeps public pages available when the identity server is offline', async () => {
    vi.resetModules()
    sessionStorage.setItem('opengov:sessionPresent', 'true')
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new Error('offline'))
    try {
      const auth = await import('./keycloak')
      await auth.initializeAuth()
      expect(adapter.init).toHaveBeenCalledWith({
        pkceMethod: 'S256', checkLoginIframe: false, redirectUri: location.origin + location.pathname
      })
    } finally { fetchMock.mockRestore() }
  })
})
