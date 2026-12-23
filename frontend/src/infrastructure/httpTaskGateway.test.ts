import { afterEach, expect, test, vi } from 'vitest'
import { createHttpTaskGateway } from './httpTaskGateway.ts'

afterEach(() => vi.unstubAllGlobals())

function stubFetch(response: Response | Error) {
  const fetch = vi.fn(async () => {
    if (response instanceof Error) throw response
    return response
  })
  vi.stubGlobal('fetch', fetch)
  return fetch
}

test('sends a move as a PATCH', async () => {
  const fetch = stubFetch(Response.json({ id: 'a/b' }))
  await createHttpTaskGateway().move('a/b', 'doing')
  expect(fetch).toHaveBeenCalledWith(
    '/api/tasks/a%2Fb',
    expect.objectContaining({ method: 'PATCH', body: '{"status":"doing"}' }),
  )
})

test.each([
  ['the API message', Response.json({ error: 'title too long' }, { status: 422 }), 'title too long'],
  ['the status when the body is not JSON', new Response('<html>', { status: 502 }), 'status 502'],
  ['a network failure', new TypeError('fetch failed'), 'Could not reach the server'],
])('reports %s', async (_, response, message) => {
  stubFetch(response)
  await expect(createHttpTaskGateway().list()).rejects.toThrow(message)
})
