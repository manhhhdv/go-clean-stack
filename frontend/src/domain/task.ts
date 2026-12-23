export const statuses = ['todo', 'doing', 'done'] as const

export type Status = (typeof statuses)[number]

export interface Task {
  id: string
  title: string
  status: Status
  /** Where the task can move next. The server owns the workflow. */
  nextStatuses: Status[]
}
