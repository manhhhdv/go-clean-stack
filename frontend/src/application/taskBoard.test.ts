import { expect, test, vi } from 'vitest'
import type { Task } from '../domain/task.ts'
import { TaskBoard, type TaskGateway } from './taskBoard.ts'

const todo: Task = { id: '1', title: 'Write docs', status: 'todo', nextStatuses: ['doing'] }
const doing: Task = { ...todo, status: 'doing', nextStatuses: ['todo', 'done'] }

function gateway(overrides: Partial<TaskGateway> = {}): TaskGateway {
  return {
    list: async () => [todo],
    create: async (title) => ({ ...todo, id: '2', title }),
    move: async () => doing,
    ...overrides,
  }
}

test('loads, adds and moves tasks, telling subscribers', async () => {
  const board = new TaskBoard(gateway())
  const listener = vi.fn()
  board.subscribe(listener)

  await board.load()
  expect(board.getState()).toEqual({ phase: 'ready', tasks: [todo], error: null })

  expect(await board.add('Ship it')).toBe(true)
  expect(board.getState().tasks.map((task) => task.title)).toEqual(['Ship it', 'Write docs'])

  expect(await board.move('1', 'doing')).toBe(true)
  expect(board.getState().tasks[1]).toEqual(doing)
  expect(listener).toHaveBeenCalled()
})

test('a failed load can be retried', async () => {
  const list = vi.fn<TaskGateway['list']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue([todo])
  const board = new TaskBoard(gateway({ list }))

  await board.load()
  expect(board.getState()).toMatchObject({ phase: 'failed', error: 'offline' })

  await board.load()
  expect(board.getState()).toEqual({ phase: 'ready', tasks: [todo], error: null })
})

test('a refused move keeps the task and reports why', async () => {
  const board = new TaskBoard(gateway({ move: () => Promise.reject(new Error('cannot move')) }))
  await board.load()

  expect(await board.move('1', 'done')).toBe(false)
  expect(board.getState()).toEqual({ phase: 'ready', tasks: [todo], error: 'cannot move' })
})
