import { cleanup, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test } from 'vitest'
import { TaskBoard, type TaskGateway } from '../application/taskBoard.ts'
import type { Task } from '../domain/task.ts'
import { App } from './App.tsx'

afterEach(cleanup)

const task: Task = { id: '1', title: 'Write docs', status: 'todo', nextStatuses: ['doing'] }

function renderApp(overrides: Partial<TaskGateway> = {}) {
  const gateway: TaskGateway = {
    list: async () => [task],
    create: async (title) => ({ ...task, id: '2', title }),
    move: async (_, status) => ({ ...task, status, nextStatuses: ['todo', 'done'] }),
    ...overrides,
  }
  render(<App board={new TaskBoard(gateway)} />)
  return userEvent.setup()
}

const column = (name: RegExp) => within(screen.getByRole('region', { name }))

test('adds a task and moves it to the next column', async () => {
  const user = renderApp()
  await screen.findByText('Write docs')

  await user.type(screen.getByLabelText('New task'), 'Ship it{Enter}')
  expect(await column(/To do/).findByText('Ship it')).toBeDefined()
  expect(screen.getByLabelText<HTMLInputElement>('New task').value).toBe('')

  await user.click(screen.getByRole('button', { name: 'Move “Write docs” to Doing' }))
  expect(await column(/Doing/).findByText('Write docs')).toBeDefined()
})

test('keeps what was typed when adding fails', async () => {
  const user = renderApp({ create: () => Promise.reject(new Error('title too long')) })
  await screen.findByText('Write docs')

  await user.type(screen.getByLabelText('New task'), 'Ship it{Enter}')
  expect((await screen.findByRole('alert')).textContent).toContain('title too long')
  expect(screen.getByLabelText<HTMLInputElement>('New task').value).toBe('Ship it')
})
