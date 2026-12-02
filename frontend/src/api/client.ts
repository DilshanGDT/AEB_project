export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const headers = new Headers(options.headers || {})
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const response = await fetch(`/api${path}`, {
    ...options,
    headers,
    credentials: 'include',
  })

  if (!response.ok) {
    let errMsg = `Request failed (${response.status})`
    try {
      const data = await response.json()
      if (data && typeof data.error === 'string') {
        errMsg = data.error
      }
    } catch {
      // Fallback to status message if response is non-JSON
    }
    throw new ApiError(errMsg, response.status)
  }

  if (response.status === 204) {
    return undefined as T
  }

  return (await response.json()) as T
}

export async function downloadBinaryFile(path: string, fallbackFilename: string): Promise<void> {
  const response = await fetch(`/api${path}`, {
    method: 'GET',
    credentials: 'include',
  })

  if (!response.ok) {
    let errMsg = `Download failed (${response.status})`
    try {
      const data = await response.json()
      if (data && typeof data.error === 'string') {
        errMsg = data.error
      }
    } catch {
      // Ignore parse error
    }
    throw new ApiError(errMsg, response.status)
  }

  const blob = await response.blob()
  const disposition = response.headers.get('Content-Disposition') || ''
  const match = disposition.match(/filename="?([^";]+)"?/)
  const filename = match ? match[1] : fallbackFilename

  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.URL.revokeObjectURL(url)
}

export function formatCurrency(amount: number | null | undefined): string {
  const val = typeof amount === 'number' && !Number.isNaN(amount) ? amount : 0
  return val.toLocaleString('en-LK', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}