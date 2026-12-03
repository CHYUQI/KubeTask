import { APIError } from './error.js'

export const API_BASE = '/api/v1'
export const REQUEST_TIMEOUT = 10000

export { APIError } from './error.js'

export async function checkAPIResponse(response, request) {
  if (response.ok) return
  if (response.status === 401) {
    request.requireAuthentication()
    throw new APIError('errors.authRequired', 401, 'errors.authRequired')
  }
  if (response.status === 403) throw new APIError('errors.forbidden', 403, 'errors.forbidden')
  let message = response.statusText
  try { message = (await response.json()).error || message } catch { /* 非 JSON 错误保留状态描述。 */ }
  if (response.status === 503 && message === 'Service Unavailable') {
    throw new APIError('errors.serviceUnavailable', 503, 'errors.serviceUnavailable')
  }
  throw new APIError(
    message || 'errors.requestFailed',
    response.status,
    message ? undefined : 'errors.requestFailed',
    message ? undefined : { status: response.status },
  )
}
