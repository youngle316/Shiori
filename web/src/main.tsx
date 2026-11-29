import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@xyflow/react/dist/style.css'
import './index.css'
import { App } from './App'
import { initializeTheme } from './lib/theme'
import { zh } from './lib/i18n'

initializeTheme()
document.documentElement.lang = zh ? 'zh-Hans' : 'en'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
