import type { Text } from '../localization'

export type AccountSection = 'account' | 'subscriptions' | 'notifications' | 'login' | 'admin'

export function AccountPage({ section, t }: { section: AccountSection; t: Text }) {
  const titles = { account: t.account, subscriptions: t.subscriptions, notifications: t.notifications, login: t.login, admin: t.admin }
  return <section className="wrap section accountPage">
    <h1>{titles[section]}</h1>
    <nav className="accountNav" aria-label={t.account}>
      {(['account', 'subscriptions', 'notifications', 'admin'] as const).map(key =>
        <a key={key} href={'#/' + key} aria-current={section === key ? 'page' : undefined}>{titles[key]}</a>)}
    </nav>
    <div className="notice" role="status"><p>{section === 'admin' ? t.adminUnavailable : t.authUnavailable}</p>
      {section !== 'login' && <a className="link" href="#/login">{t.login}</a>}
      {section === 'login' && <button disabled>{t.login}</button>}
    </div>
  </section>
}
