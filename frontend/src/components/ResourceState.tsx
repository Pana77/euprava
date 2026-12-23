import type { Text } from '../localization'
export function ResourceState({ error, retry, t }: { error: boolean; retry: () => void; t: Text }) {
  return error ? <div role="alert"><p>{t.error}</p><button onClick={retry}>{t.retry}</button></div>
    : <p role="status">{t.loading}</p>
}
