import { useEffect, useRef, useState } from 'react'

export default function DeleteIncidentDialog({ title, onCancel, onDelete }: { title: string; onCancel: () => void; onDelete: () => Promise<void> }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    const element = dialog.current
    if (element && !element.open) element.showModal()
    return () => element?.close()
  }, [])

  async function confirm() {
    setPending(true)
    setError('')
    try {
      await onDelete()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setPending(false)
    }
  }

  return <dialog className="delete-dialog" ref={dialog} aria-labelledby="delete-title" aria-describedby="delete-description" onCancel={event => {
    event.preventDefault()
    if (!pending) onCancel()
  }}>
    <h2 id="delete-title">Delete saved incident?</h2>
    <p id="delete-description">This permanently deletes the saved chat for <strong>{title}</strong>.</p>
    {error && <p className="delete-error" role="alert">{error}</p>}
    <div className="delete-actions">
      <button type="button" disabled={pending} onClick={onCancel}>Cancel</button>
      <button type="button" className="danger" disabled={pending} onClick={confirm}>{pending ? 'Deleting…' : 'Delete incident'}</button>
    </div>
  </dialog>
}
