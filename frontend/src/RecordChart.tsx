import { useState } from 'react'
import type { Text } from './localization'
import { recordLabel } from './localization/labels'

export function RecordChart({ rows, t }: { rows: Record<string, unknown>[]; t: Text }) {
  const fields = [...new Set(rows.flatMap(row => Object.keys(row).filter(key => typeof row[key] === 'number')))]
  const [selected, setSelected] = useState('')
  const field = fields.includes(selected) ? selected : fields[0]
  if (!field) return null
  const values = rows.map(row => typeof row[field] === 'number' ? row[field] as number : 0)
  const max = Math.max(1, ...values.map(Math.abs))
  return <section className="chart">
    <h2>{t.chart}</h2>
    <label>{t.field} <select value={field} onChange={event => setSelected(event.target.value)}>
      {fields.map(key => <option key={key} value={key}>{recordLabel(key, t)}</option>)}
    </select></label>
    <div className="bars">{values.map((value, index) => <div className="barRow" key={index}>
      <span>{String(rows[index].period ?? rows[index].month ?? index + 1)}</span><div className="barTrack"><div className="barFill" style={{ width: (Math.abs(value) / max * 100) + '%' }} /></div><strong>{value}</strong>
    </div>)}</div>
  </section>
}
