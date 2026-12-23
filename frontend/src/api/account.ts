import { accessToken } from '../auth/keycloak'

export async function accountRequest<T>(path: string, method = 'GET', body?: unknown, signal?: AbortSignal): Promise<T> {
  const token = await accessToken()
  const response = await fetch('/api/v1' + path, {
    method, signal, headers: { Authorization: 'Bearer ' + token, ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) },
    body: body === undefined ? undefined : JSON.stringify(body)
  })
  if (!response.ok) throw new Error('Authenticated request failed')
  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}
