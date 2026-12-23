import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { TaskBoard } from './application/taskBoard.ts'
import { createHttpTaskGateway } from './infrastructure/httpTaskGateway.ts'
import { App } from './ui/App.tsx'
import './ui/styles.css'

// Composition root: the only place that knows every layer.
const board = new TaskBoard(createHttpTaskGateway())

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App board={board} />
  </StrictMode>,
)
