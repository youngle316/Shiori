import ReactMarkdown, { type Components, type Options } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { previewMarkdown, remarkHighlights } from './preview'

// A single ~ is Octarine's highlight, not a strikethrough.
const plugins: Options['remarkPlugins'] = [[remarkGfm, { singleTilde: false }], remarkHighlights]

// A link must not take the whiteboard's own page somewhere else: it opens in the browser.
const components: Components = {
  a: ({ node: _node, ...props }) => <a {...props} target="_blank" rel="noopener noreferrer" />,
}

/** A note's text as a card shows it. HTML in the note shows as text, never as markup. */
export function NoteMarkdown({ text }: { text: string }) {
  return <ReactMarkdown remarkPlugins={plugins} components={components}>{previewMarkdown(text)}</ReactMarkdown>
}
