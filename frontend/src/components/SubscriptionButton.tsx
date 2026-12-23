import { useCallback, useState } from 'react'
import { accountRequest } from '../api/account'
import { useAuth } from '../auth/AuthProvider'
import { useResource } from '../hooks/useResource'
import type { Text } from '../localization'

export function SubscriptionButton({ id, t }: { id: string; t: Text }) {
  const auth = useAuth()
  if (!auth.authenticated || !auth.roles.includes('citizen')) return null
  return <SubscriptionControl id={id} t={t} />
}
function SubscriptionControl({ id, t }: { id: string; t: Text }) {
  const [revision, setRevision] = useState(0)
  const [error, setError] = useState(false)
  const [busy, setBusy] = useState(false)
  const load = useCallback((signal: AbortSignal) =>
    accountRequest<{ items: string[] }>('/me/subscriptions', 'GET', undefined, signal), [revision])
  const { data } = useResource(load)
  if (!data) return null
  const subscribed = data.items.includes(id)
  async function toggle() {
    setBusy(true); setError(false)
    try {
      await accountRequest('/datasets/' + encodeURIComponent(id) + '/subscriptions', subscribed ? 'DELETE' : 'POST')
      setRevision(value => value + 1)
    } catch { setError(true) }
    finally { setBusy(false) }
  }
  return <><button disabled={busy} onClick={toggle}>{subscribed ? t.unsubscribe : t.subscribe}</button>
    {error && <p role="alert">{t.error}</p>}</>
}
