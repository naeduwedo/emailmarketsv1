const configuredAPIBaseURL = import.meta.env.VITE_API_BASE_URL
const isLocalDevAPI = configuredAPIBaseURL === 'http://localhost:8888' || configuredAPIBaseURL === 'http://localhost:8888/api'

const resolvedAPIBaseURL = import.meta.env.PROD && isLocalDevAPI
  ? ''
  : configuredAPIBaseURL ?? (import.meta.env.PROD ? '' : 'http://localhost:8888')

export const API_BASE_URL = resolvedAPIBaseURL.endsWith('/api')
  ? resolvedAPIBaseURL.slice(0, -4)
  : resolvedAPIBaseURL

export const API_PUBLIC_ORIGIN = API_BASE_URL || window.location.origin

export const apiPath = (path: string) => `${API_BASE_URL}${path}`

export const wsPath = (path: string) => {
  const baseURL = API_BASE_URL || window.location.origin
  const url = new URL(path, baseURL)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  return url.toString()
}
