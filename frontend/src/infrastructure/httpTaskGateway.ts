import type { TaskGateway } from '../application/taskBoard.ts'
import type { Task } from '../domain/task.ts'

export function createHttpTaskGateway(baseUrl = '/api'): TaskGateway {
  return {
    list: () => request<Task[]>(`${baseUrl}/tasks`),
    create: (title) => request<Task>(`${baseUrl}/tasks`, 'POST', { title }),
    move: (id, status) => request<Task>(`${baseUrl}/tasks/${encodeURIComponent(id)}`, 'PATCH', { status }),
  }
}

async function request<T>(url: string, method = 'GET', body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(url, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new Error('Could not reach the server. Check that the API is running.')
  }
  if (!response.ok) {
    // A proxy in front of the API may answer with something other than JSON.
    const failure = (await response.json().catch(() => null)) as { error?: string } | null
    throw new Error(failure?.error ?? `The server answered with status ${response.status}`)
  }
  return (await response.json()) as T
}
