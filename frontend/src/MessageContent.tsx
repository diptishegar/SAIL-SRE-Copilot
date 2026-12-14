import { Children, isValidElement, memo, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { BrowserOpenURL, ClipboardSetText } from '../wailsjs/runtime/runtime'
import './Markdown.css'

function CopyButton({ text, label, className }: { text: string; label: string; className?: string }) {
  const [status, setStatus] = useState('')

  async function copy() {
    try {
      setStatus(await ClipboardSetText(text) ? 'Copied' : 'Copy failed')
    } catch {
      setStatus('Copy failed')
    }
  }

  return <button type="button" className={className} onClick={copy} aria-live="polite">{status || label}</button>
}

export default memo(function MessageContent({ role, text, streaming = false }: { role: string; text: string; streaming?: boolean }) {
  if (role !== 'assistant') return <div className="message-text">{text}</div>

  return <>
    <div className="markdown">
      <ReactMarkdown remarkPlugins={[remarkGfm]} skipHtml components={{
        p({ children }) {
          const content = Children.toArray(children)
          const child = content[0]
          if (content.length === 1 && isValidElement(child) && child.type === 'strong') return <h3>{child}</h3>
          return <p>{children}</p>
        },
        pre({ children }) {
          const code = isValidElement<{ children?: string }>(children) ? children.props.children : undefined
          return <div className="code">
            {!streaming && typeof code === 'string' && <div className="code-top"><CopyButton text={code.replace(/\n$/, '')} label="Copy" /></div>}
            <pre>{children}</pre>
          </div>
        },
        a({ href, children }) {
          if (!href || !/^https?:\/\//i.test(href)) return <span title={href}>{children}</span>
          return <a href={href} onClick={event => { event.preventDefault(); BrowserOpenURL(href) }}>{children}</a>
        },
        img({ alt }) { return alt ? <span>{alt}</span> : null },
        table({ children }) { return <div className="table-scroll"><table>{children}</table></div> },
      }}>{text}</ReactMarkdown>
    </div>
    {!streaming && <CopyButton className="copy" text={text} label="Copy response" />}
  </>
})
