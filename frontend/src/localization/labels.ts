import type { Text } from './index'

export function recordLabel(key: string, t: Text) {
  const labels: Record<string, string> = {
    value: t.recordValue, period: t.recordPeriod, month: t.recordMonth, date: t.recordDate,
    year: t.recordYear, name: t.recordName, count: t.recordCountLabel,
  }
  return Object.hasOwn(labels, key) ? labels[key] : key
}

export function roleLabel(role: string, t: Text) {
  const labels: Record<string, string> = {
    citizen: t.citizenRole, data_publisher: t.publisherRole, administrator: t.administratorRole,
  }
  return Object.hasOwn(labels, role) ? labels[role] : role
}

export function statusLabel(status: string, t: Text) {
  const labels: Record<string, string> = {
    published: t.publishedStatus, draft: t.draftStatus, pending: t.pendingStatus,
  }
  return Object.hasOwn(labels, status) ? labels[status] : status
}
