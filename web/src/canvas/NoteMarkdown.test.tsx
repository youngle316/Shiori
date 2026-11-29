import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { NoteMarkdown } from './NoteMarkdown'

describe('NoteMarkdown', () => {
  it('opens links outside the whiteboard, in the browser', () => {
    const { container } = render(<NoteMarkdown text="see [site](https://example.com)" />)
    const a = container.querySelector('a')!
    expect(a.getAttribute('target')).toBe('_blank')
    expect(a.getAttribute('rel')).toContain('noopener')
  })
  it('marks Octarine highlights and shows HTML as text', () => {
    const { container } = render(<NoteMarkdown text={'~🟠key~ <img src=x onerror=alert(1)>'} />)
    expect(container.querySelector('mark')?.textContent).toBe('key')
    expect(container.querySelector('img')).toBeNull()
  })
})
