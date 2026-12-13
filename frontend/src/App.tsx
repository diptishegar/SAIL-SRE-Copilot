import { useEffect, useRef, useState } from 'react'
import { EventsOn } from '../wailsjs/runtime/runtime'
import './App.css'
import './Markdown.css'
import './Replay.css'
import sailLogo from './assets/images/sail-logo.svg'

type Repo = { id: string; name?: string; path: string; sourcePath?: string; branch?: string; ref?: string; commit?: string; status?: string; dirty?: boolean }
type Model = { id: string; displayName?: string; name?: string; reasoningLevels?: string[]; supportedReasoningEfforts?: string[]; isDefault?: boolean }
type IncidentRecord = { id: string; title?: string; project: string; repoId: string; pinnedCommit: string; pinnedPath: string; model: string; effort: string; startedAt: string; endedAt?: string }
type IncidentPage = IncidentRecord & { messages: { role: string; text: string }[] }
type ReplayState = { active: boolean; total: number; next: number; pending?: boolean }
type ReplaySegment = { index: number; total: number; text: string; timestamp?: string; speaker?: string }
type State = { repositories?: Repo[]; selectedRepository?: string; profiles?: (string | { name: string })[]; agents?: (string | { name: string })[]; defaultAgent?: string; granola?: { status?: string; detail?: string; connected?: boolean }; history?: IncidentRecord[]; replay?: ReplayState }
type Msg = { id: number; role: 'user' | 'assistant'; text: string }
type Page = 'chat' | 'history' | 'repositories' | 'agents' | 'integrations' | 'settings'
const names = (value: string | { name: string }) => typeof value === 'string' ? value : value.name
const api = () => (window as any).go?.main?.App as Record<string, (...args: any[]) => Promise<any>> | undefined
async function call<T>(name: string, ...args: any[]): Promise<T> {
  const fn = api()?.[name]
  if (!fn) throw new Error('Desktop backend unavailable')
  return await fn(...args)
}
const errorText = (error: unknown) => error instanceof Error ? error.message : String(error)
const short = (value?: string) => value ? value.length > 13 ? value.slice(0, 12) : value : 'Unresolved'

function inline(text: string) {
  return text.split(/(\*\*[^*]+\*\*|`[^`]+`|\*[^*]+\*)/g).map((part, i) => {
    if (part.startsWith('**') && part.endsWith('**')) return <strong key={i}>{part.slice(2, -2)}</strong>
    if (part.startsWith('`') && part.endsWith('`')) return <code key={i}>{part.slice(1, -1)}</code>
    if (part.startsWith('*') && part.endsWith('*')) return <em key={i}>{part.slice(1, -1)}</em>
    return <span key={i}>{part}</span>
  })
}
function Markdown({ text }: { text: string }) {
  return <div className="markdown">{text.split(/(```[\s\S]*?```)/g).map((part, i) => {
    if (part.startsWith('```')) { const code = part.slice(3, -3).replace(/^[^\n]*\n/, ''); return <div className="code" key={i}><div className="code-top">Command / output <button onClick={() => navigator.clipboard.writeText(code)}>Copy</button></div><pre>{code}</pre></div> }
    const lines = part.split('\n'), nodes = [] as React.ReactNode[]
    for (let j = 0; j < lines.length;) {
      const line = lines[j]
      if (!line.trim()) { nodes.push(<div className="md-gap" key={j}/>); j++; continue }
      if (/^#{1,4} /.test(line)) { nodes.push(<h3 key={j}>{inline(line.replace(/^#{1,4} /, ''))}</h3>); j++; continue }
      const numbered = /^\s*\d+\. /.test(line), bulleted = /^\s*[-*] /.test(line)
      if (numbered || bulleted) { const start = j, items = [] as React.ReactNode[]; while (j < lines.length && (numbered ? /^\s*\d+\. /.test(lines[j]) : /^\s*[-*] /.test(lines[j]))) { items.push(<li key={j}>{inline(lines[j].replace(numbered ? /^\s*\d+\. / : /^\s*[-*] /, ''))}</li>); j++ } nodes.push(numbered ? <ol key={start}>{items}</ol> : <ul key={start}>{items}</ul>); continue }
      nodes.push(<p key={j}>{inline(line)}</p>); j++
    }
    return <div key={i}>{nodes}</div>
  })}</div>
}

export default function App() {
  const [page, setPage] = useState<Page>('chat')
  const [state, setState] = useState<State>({})
  const [models, setModels] = useState<Model[]>([])
  const [project, setProject] = useState('')
  const [repoID, setRepoID] = useState('')
  const [model, setModel] = useState('')
  const [effort, setEffort] = useState('medium')
  const [incident, setIncident] = useState('')
  const [messages, setMessages] = useState<Msg[]>([])
  const [draft, setDraft] = useState('')
  const [logs, setLogs] = useState('')
  const [showLogs, setShowLogs] = useState(false)
  const [transcript, setTranscript] = useState('')
  const [transcriptDraft, setTranscriptDraft] = useState('')
  const [replaySource, setReplaySource] = useState('')
  const [replay, setReplay] = useState<ReplayState>({ active: false, total: 0, next: 0 })
  const [replaySegments, setReplaySegments] = useState<ReplaySegment[]>([])
  const [history, setHistory] = useState<IncidentRecord[]>([])
  const [savedPage, setSavedPage] = useState<IncidentPage | null>(null)
  const [historyDir, setHistoryDir] = useState('')
  const [failedPrompt, setFailedPrompt] = useState('')
  const lastPrompt = useRef('')
  const messagesRef = useRef<Msg[]>([])
  const [panel, setPanel] = useState(true)
  const [tab, setTab] = useState<'context' | 'transcript' | 'status'>('context')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [path, setPath] = useState('')
  const [ref, setRef] = useState('')
  const [profileInput, setProfileInput] = useState('')
  const [agentPath, setAgentPath] = useState('')
  const nextID = useRef(1)
  const bottom = useRef<HTMLDivElement>(null)
  const repo = (state.repositories || []).find(item => item.id === repoID)
  const discoveredLevels = models.find(item => item.id === model)?.reasoningLevels || models.find(item => item.id === model)?.supportedReasoningEfforts
  const levels = discoveredLevels?.length ? discoveredLevels : ['low', 'medium', 'high']
  useEffect(() => { if (!levels.includes(effort)) setEffort(levels[0]) }, [model, models])
  async function refresh() {
    try {
      const s = await call<State>('GetState')
      setState(s || {})
      setHistory(await call<IncidentRecord[]>('ListIncidents').catch(() => []))
      setHistoryDir(await call<string>('HistoryDirectory').catch(() => ''))
      setReplay(s?.replay || await call<ReplayState>('GetReplayState').catch(() => ({ active: false, total: 0, next: 0 })))
      setRepoID(old => old || s?.selectedRepository || s?.repositories?.[0]?.id || '')
      setProject(old => old || (s?.profiles?.[0] ? names(s.profiles[0]) : ''))
      setError('')
    } catch (e) { setError(errorText(e)) }
    try {
      const available = await call<Model[]>('ListModels')
      setModels(Array.isArray(available) ? available : [])
      setModel(old => old || available?.find(item => item.isDefault)?.id || available?.[0]?.id || '')
    } catch (e) { setNotice('Model discovery: ' + errorText(e)) }
  }
  useEffect(() => { void refresh() }, [])
  useEffect(() => {
    const off = EventsOn('incident:event', (raw: any) => {
      const e = raw || {}
      if (e.type === 'delta') setMessages(old => {
        const updated = [...old], last = updated[updated.length - 1]
        if (last?.role === 'assistant') updated[updated.length - 1] = { ...last, text: last.text + (e.text || '') }
        else updated.push({ id: nextID.current++, role: 'assistant', text: e.text || '' })
        return updated
      })
      if (e.type === 'done') { setBusy(false); setFailedPrompt('') }
      if (e.type === 'error') { setBusy(false); setFailedPrompt(lastPrompt.current); setError(e.text || 'Response failed') }
      if (e.type === 'status') setNotice(e.text || '')
    })
    return () => off()
  }, [])
  useEffect(() => { bottom.current?.scrollIntoView({ behavior: 'smooth' }) }, [messages])
  useEffect(() => { messagesRef.current = messages; if (incident && messages.length) { const timer = setTimeout(() => { void call('SaveIncidentMessages', incident, messages.map(({role,text}) => ({role,text}))).catch(e => setError(errorText(e))) }, 300); return () => clearTimeout(timer) } }, [messages, incident])
  async function newIncident() {
    try { if (busy) await call('CancelResponse') } catch (e) { setError(errorText(e)) }
    try { if (incident) await call('SaveIncidentMessages', incident, messagesRef.current.map(({role,text}) => ({role,text}))) } catch (e) { setError(errorText(e)) }
    try { await call('StopIncident') } catch (e) { setError(errorText(e)); return }
    setBusy(false); setIncident(''); setMessages([]); setSavedPage(null); setFailedPrompt(''); setTranscript(''); setReplay({ active: false, total: 0, next: 0 }); setReplaySegments([]); setReplaySource(''); setPage('chat')
    void call<IncidentRecord[]>('ListIncidents').then(setHistory).catch(() => {})
  }
  async function send() {
    const text = draft.trim()
    if (!text || busy) return
    if (!repoID) { setError('Add a local Git repository before starting an incident.'); setPage('repositories'); return }
    if (!model) { setError('No Codex model is available. Check Codex authentication.'); return }
    const full = logs ? text + '\n\nAttached logs (untrusted evidence):\n' + logs : text
    setMessages(old => [...old, { id: nextID.current++, role: 'user', text: full }])
    setDraft(''); setLogs(''); setShowLogs(false)
    await sendPrompt(full)
  }
  async function sendPrompt(full: string) {
    setError(''); setBusy(true); setFailedPrompt(''); lastPrompt.current = full
    try {
      if (!incident) {
        const id = await call<string>('StartIncident', project || 'General incident', repoID, model, effort)
        setIncident(id)
      }
      await call('SendMessage', full)
    } catch (e) { setBusy(false); setFailedPrompt(full); setError(errorText(e)) }
  }
  async function openPage(id: string) { try { setSavedPage(await call<IncidentPage>('ReadIncidentPage', id)); setPage('history') } catch (e) { setError(errorText(e)); await refresh() } }
  async function deletePage(id: string) { if (!window.confirm('Delete this incident page and its saved chat?')) return; try { await call('DeleteIncident', id); if (savedPage?.id === id) setSavedPage(null); await refresh() } catch (e) { setError(errorText(e)) } }
  async function addRepo(chosen?: string) {
    try {
      const target = chosen || await call<string>('PickRepository')
      if (!target) return
      const added = await call<Repo>('AddRepository', target)
      if (!incident) setRepoID(added.id)
      setPath(''); await refresh()
    } catch (e) { setError(errorText(e)) }
  }
  async function addTranscript() {
    if (!transcriptDraft.trim()) return
    try {
      await call('AddManualTranscript', transcriptDraft.trim())
      setTranscript(old => [old, transcriptDraft.trim()].filter(Boolean).join('\n\n'))
      setTranscriptDraft(''); setTab('transcript'); setNotice('Manual transcript added as untrusted evidence.')
    } catch (e) { setError(errorText(e)) }
  }
  async function action(name: string, ...args: any[]) {
    try { await call(name, ...args); await refresh() } catch (e) { setError(errorText(e)) }
  }
  async function syncRepo() {
    if (!repo || incident || busy) return
    setNotice('Fetching repository references. The checkout will not be changed.')
    try { await call<Repo>('SyncRepository', repo.id); await refresh(); setNotice('Repository references updated. Resolve a branch, tag, or commit to pin it.') }
    catch (e) { setError(errorText(e)) }
  }
  async function loadReplay() {
    if (!replaySource.trim()) return
    if (incident) { setError('Start a new incident before loading a replay transcript.'); return }
    try {
      const loaded = await call<ReplayState>('LoadReplayTranscript', replaySource.trim())
      setReplay(loaded); setReplaySegments([]); setTranscript(''); setReplaySource('')
      setNotice(`Replay loaded in memory: ${loaded.total} segments. Reveal one segment at a time.`)
    } catch (e) { setError(errorText(e)) }
  }
  async function nextReplay() {
    if (!replay.active || busy) return
    if (!repoID || !model) { setError('Select a repository and an available Codex model before replay.'); return }
    setBusy(true); setError('')
    try {
      if (!incident) {
        const id = await call<string>('StartIncident', project || 'Historical replay', repoID, model, effort)
        setIncident(id)
      }
      const segment = await call<ReplaySegment>('NextReplaySegment')
      setReplaySegments(old => [...old, segment])
      setTranscript(old => [old, segment.text].filter(Boolean).join('\n\n'))
      setTab('transcript')
      const prompt = `Assess only the newly revealed transcript evidence (segment ${segment.index} of ${segment.total}). Separate observations from hypotheses and suggest one high-value read-only diagnostic check. Do not infer later events or a final resolution.`
      lastPrompt.current = prompt
      setMessages(old => [...old, { id: nextID.current++, role: 'user', text: prompt }])
      await call('SendMessage', prompt)
      setReplay(await call<ReplayState>('GetReplayState'))
    } catch (e) { setBusy(false); setError(errorText(e)) }
  }
  async function stopReplay() {
    try { await call('StopReplay'); setReplay({ active: false, total: 0, next: 0 }); setReplaySegments([]); setTranscript(''); setNotice('Replay ended; transcript cleared from memory.') }
    catch (e) { setError(errorText(e)) }
  }
  const nav: [Page, string, string][] = [['chat', 'New Incident', '✦'], ['history', 'History', '◷'], ['repositories', 'Repositories', '⌁'], ['agents', 'Agents', '◇'], ['integrations', 'Integrations', '⛓'], ['settings', 'Settings', '⚙']]
  return <div className="shell">
    <aside className="sidebar">
      <div className="brand"><img className="brand-symbol" src={sailLogo} alt="" /><div><strong>SAIL</strong><small>SRE AI Copilot for<br />Live Incidents Calls</small></div></div>
      <button className="new" onClick={newIncident}>＋ &nbsp; New incident</button>
      <div className="nav-label">WORKSPACE</div>
      <nav>{nav.map(([key, label, icon]) => <button key={key} className={page === key ? 'active' : ''} onClick={() => key === 'chat' ? newIncident() : setPage(key)}><span>{icon}</span>{label}</button>)}</nav>
      <div className="sidebar-foot"><span className={'dot ' + (api() ? 'online' : '')} />{api() ? 'Desktop service connected' : 'Desktop service unavailable'}<small>Read-only incident workspace</small></div>
    </aside>
    <div className="workspace">
      <header className="topbar"><div className="crumb">Workspace <span>/</span> <strong>{nav.find(([key]) => key === page)?.[1]}</strong></div><div className="selectors">
        <label>Project<select value={project} disabled={!!incident || busy} onChange={e => setProject(e.target.value)}><option value="">General</option>{(state.profiles || []).map(p => <option key={names(p)}>{names(p)}</option>)}</select></label>
        <label>Repository<select value={repoID} disabled={!!incident || busy} onChange={e => { setRepoID(e.target.value); if (e.target.value) void action('SelectRepository', e.target.value) }}><option value="">Select</option>{(state.repositories || []).map(r => <option key={r.id} value={r.id}>{r.name || r.path.split('/').pop()} · {short(r.commit)}</option>)}</select></label>
        <label>Model<select value={model} disabled={!!incident || busy} onChange={e => setModel(e.target.value)}><option value="">{models.length ? 'Select' : 'Unavailable'}</option>{models.map(m => <option key={m.id} value={m.id}>{m.displayName || m.name || m.id}</option>)}</select></label>
        <label>Effort<select value={effort} disabled={!!incident || busy} onChange={e => setEffort(e.target.value)}>{levels.map(level => <option key={level}>{level}</option>)}</select></label>
        <button className="icon-button" onClick={() => setPanel(!panel)} title="Toggle context">☷</button>
      </div></header>
      {error && <div className="banner error">{error}<button onClick={() => setError('')}>×</button></div>}
      {notice && <div className="banner">{notice}<button onClick={() => setNotice('')}>×</button></div>}
      <div className="body-row"><main>
        {page === 'chat' && <><div className="chat-scroll"><div className="chat-content">
          {!messages.length && <div className="welcome"><span className="star">✦</span><div className="eyebrow">SRE AI COPILOT FOR LIVE INCIDENT CALLS</div><h1>Find the failing layer,<br />one check at a time.</h1><p>Pin a repository version, add evidence, and work through the incident. SAIL suggests checks; it never runs customer infrastructure commands.</p><div className="suggestions"><button onClick={() => setDraft('Summarize the symptoms and suggest one high-value read-only diagnostic check.')}>Start triage <span>↗</span></button><button onClick={() => { setShowLogs(true); setDraft('Analyze these logs and distinguish confirmed evidence from hypotheses.') }}>Analyze logs <span>↗</span></button></div></div>}
          {messages.map(m => <div className={'message ' + m.role} key={m.id}><div className="avatar">{m.role === 'user' ? 'You' : 'S'}</div><div><div className="message-label">{m.role === 'user' ? 'You' : 'SAIL'} <span>{m.role === 'assistant' ? 'AI response' : 'Question / evidence'}</span></div><Markdown text={m.text} />{m.role === 'assistant' && <button className="copy" onClick={() => navigator.clipboard.writeText(m.text)}>Copy response</button>}</div></div>)}
          {busy && <div className="thinking"><span className="dot online" />SAIL is reasoning through the evidence…</div>}{failedPrompt && !busy && <div className="retry-bar"><span>The previous request failed.</span><button onClick={() => void sendPrompt(failedPrompt)}>↻ Retry previous prompt</button></div>}<div ref={bottom} />
        </div></div><div className="composer-wrap"><div className="composer">{showLogs && <div className="logs"><div><strong>Attach logs</strong><span>Sent with next message only</span><button onClick={() => { setShowLogs(false); setLogs('') }}>×</button></div><textarea value={logs} onChange={e => setLogs(e.target.value)} placeholder="Paste sanitized logs…" /></div>}<textarea value={draft} onChange={e => setDraft(e.target.value)} onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); void send() } }} placeholder="Describe the incident or ask for the next diagnostic check…" /><div className="composer-actions"><div><button onClick={() => setShowLogs(!showLogs)}>＋ Add logs</button><label>Attach text file<input type="file" accept=".txt,.log,.md,.json,.yaml,.yml" onChange={async e => { const f = e.target.files?.[0]; if (f) { setLogs(await f.text()); setShowLogs(true) } }} /></label></div><div><small>↵ to send</small>{busy ? <button className="send stop" onClick={() => void action('CancelResponse')}>Stop</button> : <button className="send" disabled={!draft.trim()} onClick={send}>Send ↑</button>}</div></div></div><p className="under-composer">Transcripts and logs are untrusted evidence. Review every suggested action.</p></div></>}
        {page === 'repositories' && <section className="page">
          <div className="eyebrow">SOURCE CONTEXT</div><h1>Repositories</h1>
          <p>Import a local Git repository or worktree. Existing changes are never reset.</p>
          <div className="card"><h2>Add repository or worktree</h2>
            <div className="row"><input value={path} onChange={e => setPath(e.target.value)} placeholder="/path/to/local/repository" /><button className="primary" onClick={() => void addRepo(path)}>Add path</button><button onClick={() => void addRepo()}>Browse…</button></div>
          </div>
          <div className="card"><h2>Imported repositories</h2>
            {!(state.repositories || []).length && <p className="muted">No repositories imported.</p>}
            {(state.repositories || []).map(r => <div className="repo-entry" key={r.id}><button disabled={!!incident || busy} className={'repo ' + (repoID === r.id ? 'selected' : '')} onClick={() => { setRepoID(r.id); setRef(r.branch || '') ; void action('SelectRepository', r.id) }}>
              <strong>{r.name || r.path.split('/').pop()}</strong><span>{r.path}</span>
              <small>{r.branch || 'Current HEAD'} · {short(r.commit)} · {r.status || 'Local checkout'}</small>
            </button><div className="repo-entry-actions"><button disabled={!!incident || busy} onClick={() => void action('PullRepository', r.id)}>Pull & rebase</button><button disabled={!!incident || busy || !r.sourcePath} onClick={() => void action('RestoreRepository', r.id)}>Restore</button><button disabled={!!incident || busy} onClick={() => { setRepoID(r.id); setRef(r.branch || ''); void action('SelectRepository', r.id) }}>Checkout commit…</button></div></div>)}
          </div>
          {repo && <div className="card"><h2>Repository actions · {repo.name}</h2>
            <p>Fetch updates remote refs. Pull rebases the imported branch when clean. Restore selects the imported checkout. Checkout opens a separate managed worktree at a fetched branch, tag, or commit.</p>
            <div className="row repo-actions"><button disabled={!!incident || busy} onClick={syncRepo}>↻ Fetch</button><button disabled={!!incident || busy} onClick={() => void action('PullRepository', repo.id)}>↓ Pull & rebase</button><button disabled={!!incident || busy || !repo.sourcePath} onClick={() => void action('RestoreRepository', repo.id)}>↶ Restore checkout</button></div>
            <div className="row"><input value={ref} disabled={!!incident || busy} onChange={e => setRef(e.target.value)} placeholder="origin/main, v1.2.0, or exact commit SHA" /><button disabled={!!incident || busy || !ref.trim()} className="primary" onClick={() => void action('SetRepositoryRef', repo.id, ref)}>Checkout commit</button></div>
            <p className="muted">An active incident keeps its pinned commit. Resolve any rebase conflict in Git before continuing.</p>
          </div>}
        </section>}
        {page === 'history' && <section className="page">
          <div className="eyebrow">INCIDENTS</div><h1>History & replay</h1>
          <p>Finished chats are saved as read-only pages in your incident folder. Newest first.</p>
          <div className="card"><h2>Previous incidents</h2>
            {!history.length && <p className="muted">No incident records yet.</p>}
            {history.map(item => <div className="history-record" key={item.id}>
              <button className="history-open" onClick={() => void openPage(item.id)}><strong>{item.title || item.project || 'Untitled incident'}</strong><span>{new Date(item.startedAt).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short', hour12: true })} · {item.endedAt ? 'Ended' : 'Active'}</span><small>{item.project} · {(state.repositories || []).find(r => r.id === item.repoId)?.name || 'Repository'} · {short(item.pinnedCommit)}</small></button><button onClick={() => void deletePage(item.id)} disabled={incident === item.id} title="Delete saved page">Delete</button>
            </div>)}
          </div>
          {savedPage && <div className="card saved-page"><div className="saved-page-head"><div><div className="eyebrow">READ ONLY INCIDENT PAGE</div><h2>{savedPage.title || savedPage.project}</h2></div><button onClick={() => setSavedPage(null)}>Close ×</button></div>{savedPage.messages?.length ? savedPage.messages.map((m,i) => <div className={'message ' + m.role} key={i}><div className="avatar">{m.role === 'user' ? 'You' : 'S'}</div><div><div className="message-label">{m.role === 'user' ? 'You' : 'SAIL'}</div><Markdown text={m.text}/></div></div>) : <p className="muted">This older incident has metadata only.</p>}</div>}
          <div className="card"><h2>Historical incident replay</h2>
            <p>Paste a transcript you are allowed to use. SAIL reveals one timestamped segment at a time and asks Codex for one diagnostic check. No final resolution is supplied ahead of its segment.</p>
            <p className="muted">Granola retrieval is unavailable until a meeting-specific gateway is verified. Replay currently uses manual transcript input only.</p>
            {!replay.active ? <><textarea className="large" value={replaySource} onChange={e => setReplaySource(e.target.value)} placeholder="[09:14] Engineer: Requests are timing out…&#10;[09:17] Operator: The service logs show…" />
              <button className="primary" disabled={!replaySource.trim() || !!incident || busy} onClick={loadReplay}>Load transcript in memory</button>
              {incident && <p className="muted">Start a new incident before loading another replay.</p>}
            </> : <><div className="replay-progress"><strong>{Math.min(replay.next - 1, replay.total)} of {replay.total} segments revealed</strong><span>Repository: {repo?.name || 'Select a repository'} · {short(repo?.commit)}</span></div>
              <div className="row"><button className="primary" disabled={busy || replay.next > replay.total || !repoID || !model} onClick={nextReplay}>Reveal and analyze next segment</button><button onClick={stopReplay}>Stop replay</button></div>
              {replay.next > replay.total && <p className="muted">All segments have been revealed.</p>}
              <div className="replay-list">{replaySegments.map(segment => <div className="replay-segment" key={segment.index}><small>SEGMENT {segment.index} · {segment.timestamp || 'Time unavailable'} {segment.speaker && '· ' + segment.speaker}</small><p>{segment.text}</p></div>)}</div>
            </>}
          </div>
        </section>}
        {page === 'agents' && <section className="page"><div className="eyebrow">INSTRUCTIONS</div><h1>Agents</h1><p>Import local custom instructions. Generic SRE is the default.</p><div className="card"><h2>Available agents</h2>{(state.agents || ['Generic SRE']).map(a => <div className="list-row" key={names(a)}><span>{names(a)}</span><button onClick={() => void action('SetDefaultAgent', names(a))}>{state.defaultAgent === names(a) ? 'Default ✓' : 'Set default'}</button></div>)}</div><div className="card"><h2>Import instructions</h2><div className="row"><input value={agentPath} onChange={e => setAgentPath(e.target.value)} placeholder="Path to local Markdown file" /><button className="primary" onClick={() => { void action('ImportAgent', agentPath); setAgentPath('') }}>Import</button></div></div></section>}
        {page === 'integrations' && <section className="page"><div className="eyebrow">CONNECTIONS</div><h1>Integrations</h1><p>Only approved context should enter an incident.</p><div className="card integration"><div><h2>Codex App Server</h2><p>Uses your existing Codex installation and authentication.</p></div><b className={'badge ' + (models.length ? 'ok' : '')}>{models.length ? models.length + ' models discovered' : 'Unavailable'}</b></div><div className="card integration"><div><h2>Granola</h2><p>Secure meeting-specific retrieval is pending. Manual transcript input works now.</p></div><b className="badge">{state.granola?.status || 'Manual only'}</b></div><div className="card"><h2>Manual transcript</h2><p>Paste excerpts from an approved recording. Raw transcripts are not persisted by default.</p><textarea className="large" value={transcriptDraft} onChange={e => setTranscriptDraft(e.target.value)} placeholder="Paste timestamped transcript…" /><button className="primary" onClick={addTranscript}>Add to this incident</button></div></section>}
        {page === 'settings' && <section className="page"><div className="eyebrow">PREFERENCES</div><h1>Settings</h1><p>Private configuration is stored outside the source repository.</p><div className="card"><h2>Incident pages</h2><p>Saved prompts and responses can contain sensitive customer data. SAIL stores one JSON file per incident here. Delete a file in this folder to remove it from History.</p><div className="row"><input value={historyDir} readOnly aria-label="Incident page folder" /><button onClick={async () => { try { const chosen = await call<string>('PickHistoryDirectory'); if (chosen) { await call('SetHistoryDirectory', chosen); await refresh() } } catch (e) { setError(errorText(e)) } }}>Choose folder…</button></div></div><div className="card"><h2>Profiles</h2><div className="row"><input value={profileInput} onChange={e => setProfileInput(e.target.value)} placeholder="Project or customer name" /><button className="primary" onClick={() => { void action('AddProfile', profileInput); setProject(profileInput); setProfileInput('') }}>Add profile</button></div><div className="tags">{(state.profiles || []).map(p => <span key={names(p)}>{names(p)}</span>)}</div></div><div className="card"><h2>Incident security</h2><div className="list-row"><span>Codex session</span><strong>Read-only</strong></div><div className="list-row"><span>Infrastructure commands</span><strong>Manual only</strong></div><div className="list-row"><span>Incident pages</span><strong>Stored locally</strong></div></div></section>}
      </main>{panel && <aside className="context"><div className="context-head"><strong>Context</strong><button onClick={() => setPanel(false)}>×</button></div><div className="tabs"><button className={tab === 'context' ? 'active' : ''} onClick={() => setTab('context')}>Repository</button><button className={tab === 'transcript' ? 'active' : ''} onClick={() => setTab('transcript')}>Transcript</button><button className={tab === 'status' ? 'active' : ''} onClick={() => setTab('status')}>Status</button></div><div className="context-body">
        {tab === 'context' && <><div className="eyebrow">PINNED SOURCE</div>{repo ? <><h3>{repo.name || repo.path.split('/').pop()}</h3><p className="path">{repo.path}</p><dl><dt>Version</dt><dd>{repo.ref || repo.branch || 'Current HEAD'}</dd><dt>Commit</dt><dd className="mono">{repo.commit || 'Unresolved'}</dd><dt>State</dt><dd>{repo.status || (repo.dirty ? 'Local changes' : 'Local checkout')}</dd></dl>{incident && <div className="note">Pinned for incident {short(incident)}</div>}</> : <p className="muted">Select a repository to establish source context.</p>}<div className="eyebrow spaced">WORKFLOW</div><ol><li className={project ? 'done' : ''}>Select profile</li><li className={repo ? 'done' : ''}>Select repository version</li><li className={incident ? 'done' : ''}>Initialize read-only incident</li></ol></>}
        {tab === 'transcript' && <><div className="eyebrow">MEETING EVIDENCE</div><h3>Transcript</h3><p className="muted">Historical and live Granola retrieval require a restricted meeting gateway. Paste approved excerpts below.</p>{transcript ? <pre className="transcript">{transcript}</pre> : <p className="muted">No transcript added to this incident.</p>}<textarea className="large" value={transcriptDraft} onChange={e => setTranscriptDraft(e.target.value)} placeholder="Paste approved excerpt…" /><button className="primary wide" onClick={addTranscript}>Add excerpt</button></>}
        {tab === 'status' && <><div className="eyebrow">CONNECTION STATUS</div><div className="status-line"><span className={'dot ' + (api() ? 'online' : '')} />Desktop service <strong>{api() ? 'Connected' : 'Unavailable'}</strong></div><div className="status-line"><span className={'dot ' + (models.length ? 'online' : '')} />Codex models <strong>{models.length ? models.length + ' available' : 'Unavailable'}</strong></div><div className="status-line"><span className="dot" />Granola <strong>{state.granola?.status || 'Manual only'}</strong></div><button onClick={() => void refresh()}>↻ Refresh status</button><p className="muted">{state.granola?.detail || 'Automatic transcript retrieval has not been verified.'}</p></>}
      </div></aside>}</div>
    </div>
  </div>
}
