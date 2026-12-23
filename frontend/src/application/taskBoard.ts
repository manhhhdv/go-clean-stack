import type { Status, Task } from '../domain/task.ts'

/** What the board needs from the outside world. Infrastructure implements it. */
export interface TaskGateway {
  list(): Promise<Task[]>
  create(title: string): Promise<Task>
  move(id: string, to: Status): Promise<Task>
}

export interface BoardState {
  phase: 'loading' | 'ready' | 'failed'
  tasks: readonly Task[]
  error: string | null
}

/** The board's state and actions, independent of any UI framework. */
export class TaskBoard {
  #state: BoardState = { phase: 'loading', tasks: [], error: null }
  readonly #listeners = new Set<() => void>()
  readonly #gateway: TaskGateway

  constructor(gateway: TaskGateway) {
    this.#gateway = gateway
  }

  getState = (): BoardState => this.#state

  subscribe = (listener: () => void): (() => void) => {
    this.#listeners.add(listener)
    return () => this.#listeners.delete(listener)
  }

  async load(): Promise<void> {
    this.#set({ phase: 'loading', error: null })
    try {
      this.#set({ phase: 'ready', tasks: await this.#gateway.list() })
    } catch (error) {
      this.#set({ phase: 'failed', error: messageOf(error) })
    }
  }

  /** Resolves to whether the task was added, so a form knows if it can clear. */
  add(title: string): Promise<boolean> {
    return this.#attempt(async () => {
      const task = await this.#gateway.create(title)
      this.#set({ tasks: [task, ...this.#state.tasks] })
    })
  }

  move(id: string, to: Status): Promise<boolean> {
    return this.#attempt(async () => {
      const moved = await this.#gateway.move(id, to)
      this.#set({ tasks: this.#state.tasks.map((task) => (task.id === id ? moved : task)) })
    })
  }

  async #attempt(action: () => Promise<void>): Promise<boolean> {
    this.#set({ error: null })
    try {
      await action()
      return true
    } catch (error) {
      this.#set({ error: messageOf(error) })
      return false
    }
  }

  #set(change: Partial<BoardState>): void {
    this.#state = { ...this.#state, ...change }
    this.#listeners.forEach((listener) => listener())
  }
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'Something went wrong'
}
