import { useEffect, useState } from 'react'

function readRoute() {
  const path = window.location.hash.slice(1) || '/'
  return new URL(path.startsWith('/') ? path : '/', window.location.origin)
}
export function useRoute() {
  const [route, setRoute] = useState(readRoute)
  useEffect(() => {
    const update = () => { setRoute(readRoute()); window.scrollTo(0, 0) }
    window.addEventListener('hashchange', update)
    return () => window.removeEventListener('hashchange', update)
  }, [])
  return route
}
export function navigate(path: string) { window.location.hash = path }
