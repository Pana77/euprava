import { useCallback, useState } from 'react'
import { accountRequest } from '../api/account'
import { useAuth } from '../auth/AuthProvider'
import { ResourceState } from '../components/ResourceState'
import { useResource } from '../hooks/useResource'
import type { Text } from '../localization'
import { roleLabel, statusLabel } from '../localization/labels'

export type AccountSection = 'account' | 'subscriptions' | 'notifications' | 'login' | 'admin'

function ProtectedView({ section, t }: { section: Exclude<AccountSection, 'login'>; t: Text }) {
  const auth = useAuth()
  const [versionID, setVersionID] = useState('')
  const [datasetID, setDatasetID] = useState('')
  const [message, setMessage] = useState('')
  const [refresh, setRefresh] = useState(0)
  const allowed = section !== 'admin' || auth.roles.includes('administrator')
  const load = useCallback(async (signal: AbortSignal) => {
    if (section === 'subscriptions') return accountRequest<{ items: string[] }>('/me/subscriptions', 'GET', undefined, signal)
    if (section === 'notifications') {
      const result = await accountRequest<{ versionIds: string[] }>('/me/notifications', 'GET', undefined, signal)
      return { items: result.versionIds }
    }
    if (section === 'admin' && allowed) {
      const result = await accountRequest<{ items: { id: string; title: string; status: string }[] }>('/admin/datasets', 'GET', undefined, signal)
      return { items: result.items.map(item => item.title + ' · ' + item.id + ' · ' + statusLabel(item.status, t)) }
    }
    return { items: [] as string[] }
    // Refresh after a successful administrative operation.
  }, [section, allowed, refresh, t])
  const resource = useResource(load)
  if (!allowed) return <p role="alert">{t.forbidden}</p>
  async function publish(event: React.FormEvent) {
    event.preventDefault()
    try {
      await accountRequest('/admin/datasets/' + encodeURIComponent(datasetID.trim()) + '/versions/' + encodeURIComponent(versionID.trim()) + '/publish', 'POST')
      setMessage(t.publishedSuccess); setRefresh(value => value + 1)
    } catch { setMessage(t.error) }
  }
  return <>
    {section === 'account' && <><p>{t.subject}: {auth.subject}</p><p>{t.roles}: {auth.roles.map(role => roleLabel(role, t)).join(', ')}</p>
      <button onClick={() => { auth.logout().catch(() => setMessage(t.error)) }}>{t.logout}</button></>}
    {section !== 'account' && (!resource.data ? <ResourceState error={resource.error} retry={resource.retry} t={t} /> :
      resource.data.items.length ? <ul>{resource.data.items.map(item => <li key={item}>
        {section === 'subscriptions' ? <a href={'#/datasets/' + encodeURIComponent(item)}>{item}</a> : item}
      </li>)}</ul> : <p>{t.empty}</p>)}
    {section === 'admin' && <form className="filters" onSubmit={publish}>
      <label>{t.datasetID}<input required value={datasetID} onChange={event => setDatasetID(event.target.value)} /></label>
      <label>{t.versionID}<input required value={versionID} onChange={event => setVersionID(event.target.value)} /></label>
      <button>{t.publishAction}</button>
    </form>}
    {message && <p role="status">{message}</p>}
  </>
}

export function AccountPage({ section, t }: { section: AccountSection; t: Text }) {
  const auth = useAuth()
  const [error, setError] = useState(false)
  const titles = { account: t.account, subscriptions: t.subscriptions, notifications: t.notifications, login: t.login, admin: t.admin }
  return <section className="wrap section accountPage">
    <h1>{titles[section]}</h1>
    {auth.authenticated && <nav className="accountNav" aria-label={t.account}>
      {(['account', 'subscriptions', 'notifications', ...(auth.roles.includes('administrator') ? ['admin' as const] : [])] as const).map(key =>
        <a key={key} href={'#/' + key} aria-current={section === key ? 'page' : undefined}>{titles[key]}</a>)}
    </nav>}
    {auth.status === 'loading' ? <p role="status">{t.loading}</p> :
      auth.status === 'unavailable' ? <p role="alert">{t.authUnavailable}</p> :
      !auth.authenticated ? <div className="notice"><p>{t.loginRequired}</p>
        <button onClick={() => { auth.login().catch(() => setError(true)) }}>{t.login}</button></div> :
      section === 'login' ? <a href="#/account">{t.account}</a> : <ProtectedView key={section} section={section} t={t} />}
    {error && <p role="alert">{t.authUnavailable}</p>}
  </section>
}
