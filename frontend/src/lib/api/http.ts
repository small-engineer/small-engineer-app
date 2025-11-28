// src/lib/api/http.ts
export class ApiError extends Error {
  status: number
  body: unknown

  constructor(status: number, body: unknown) {
    super(`API error: ${status}`)
    this.status = status
    this.body = body
  }
}

const BASE_PATH = '/api'

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${BASE_PATH}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init.headers ?? {})
    },
    ...init
  })

  const ct = res.headers.get('content-type') ?? ''
  const hasJson = ct.includes('application/json')

  let body: unknown = null
  if (hasJson) {
    body = await res.json().catch(() => null)
  } else {
    const txt = await res.text().catch(() => '')
    body = txt
  }

  if (!res.ok) {
    throw new ApiError(res.status, body)
  }

  return body as T
}
