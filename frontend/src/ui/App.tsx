import { useEffect, useState, useSyncExternalStore, type FormEvent } from 'react'
import type { TaskBoard } from '../application/taskBoard.ts'
import { statuses, type Status, type Task } from '../domain/task.ts'

const labels: Record<Status, string> = { todo: 'To do', doing: 'Doing', done: 'Done' }

export function App({ board }: { board: TaskBoard }) {
  const { phase, tasks, error } = useSyncExternalStore(board.subscribe, board.getState)

  useEffect(() => {
    void board.load()
  }, [board])

  return (
    <main>
      <header>
        <h1>Tasks</h1>
        <NewTaskForm onAdd={(title) => board.add(title)} />
      </header>

      {error && (
        <div className="error" role="alert">
          <span>{error}</span>
          {phase === 'failed' && <button onClick={() => void board.load()}>Try again</button>}
        </div>
      )}

      {phase === 'loading' && <p role="status">Loading tasks…</p>}
      {phase === 'ready' && (
        <div className="board">
          {statuses.map((status) => (
            <Column
              key={status}
              status={status}
              tasks={tasks.filter((task) => task.status === status)}
              onMove={(id, to) => board.move(id, to)}
            />
          ))}
        </div>
      )}
    </main>
  )
}

function NewTaskForm({ onAdd }: { onAdd: (title: string) => Promise<boolean> }) {
  const [title, setTitle] = useState('')
  const [saving, setSaving] = useState(false)

  async function submit(event: FormEvent) {
    event.preventDefault()
    setSaving(true)
    if (await onAdd(title)) setTitle('')
    setSaving(false)
  }

  return (
    <form onSubmit={(event) => void submit(event)}>
      <label htmlFor="title">New task</label>
      <input id="title" value={title} onChange={(event) => setTitle(event.target.value)} autoComplete="off" />
      <button type="submit" disabled={saving || title.trim() === ''}>
        Add task
      </button>
    </form>
  )
}

interface ColumnProps {
  status: Status
  tasks: Task[]
  onMove: (id: string, to: Status) => Promise<boolean>
}

function Column({ status, tasks, onMove }: ColumnProps) {
  return (
    <section aria-labelledby={`column-${status}`}>
      <h2 id={`column-${status}`}>
        {labels[status]} <span className="count">{tasks.length}</span>
      </h2>
      {tasks.length === 0 ? (
        <p className="empty">No tasks</p>
      ) : (
        <ul>
          {tasks.map((task) => (
            <TaskCard key={task.id} task={task} onMove={onMove} />
          ))}
        </ul>
      )}
    </section>
  )
}

function TaskCard({ task, onMove }: { task: Task; onMove: ColumnProps['onMove'] }) {
  const [moving, setMoving] = useState(false)

  async function move(to: Status) {
    setMoving(true)
    await onMove(task.id, to)
    setMoving(false)
  }

  return (
    <li>
      <p>{task.title}</p>
      <div className="moves">
        {task.nextStatuses.map((to) => (
          <button
            key={to}
            disabled={moving}
            aria-label={`Move “${task.title}” to ${labels[to]}`}
            onClick={() => void move(to)}
          >
            Move to {labels[to]}
          </button>
        ))}
      </div>
    </li>
  )
}
