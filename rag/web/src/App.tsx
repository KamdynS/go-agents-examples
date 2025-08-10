import { useRef, useState } from 'react'
import './App.css'

export default function App() {
  const [q, setQ] = useState('Why is Go good for services?')
  const [model, setModel] = useState('')
  const [sessionId, setSessionId] = useState('s1')
  const [stream, setStream] = useState(true)
  const [answer, setAnswer] = useState('')
  const [loading, setLoading] = useState(false)

  const ask = async () => {
    setLoading(true)
    setAnswer('')
    const body = { q, top_k: 3, session_id: sessionId, model }
    try {
      if (stream) {
        const resp = await fetch('/query', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'Accept': 'text/event-stream' },
          body: JSON.stringify(body)
        })
        const reader = resp.body?.getReader()
        if (!reader) return
        const decoder = new TextDecoder()
        while (true) {
          const { value, done } = await reader.read()
          if (done) break
          const chunk = decoder.decode(value)
          chunk.split('\n\n').forEach(line => {
            if (line.startsWith('data: ')) {
              setAnswer(prev => prev + line.slice(6))
            }
          })
        }
      } else {
        const resp = await fetch('/query', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
        const json = await resp.json()
        setAnswer(json.answer || '')
      }
    } finally {
      setLoading(false)
    }
  }

  const ingest = async () => {
    const id = prompt('doc id?') || ''
    const content = prompt('content?') || ''
    if (!id || !content) return
    await fetch('/ingest', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id, content }) })
    alert('Ingested')
  }

  return (
    <div style={{ maxWidth: 900, margin: '2rem auto', fontFamily: 'Inter, system-ui' }}>
      <h2>Basic RAG</h2>
      <div style={{ display: 'flex', gap: 8, marginBottom: 8 }}>
        <input value={q} onChange={e => setQ(e.target.value)} placeholder="Ask a question" style={{ flex: 1 }} />
        <button onClick={ask} disabled={loading}>{loading ? 'Asking...' : 'Ask'}</button>
        <button onClick={ingest}>Ingest Doc</button>
      </div>
      <div style={{ display: 'flex', gap: 12, marginBottom: 12, alignItems: 'center' }}>
        <label>Model override: <input value={model} onChange={e => setModel(e.target.value)} placeholder="e.g. claude-3-5-haiku or gpt-4o-mini" style={{ width: 320 }} /></label>
        <label>Stream: <input type="checkbox" checked={stream} onChange={e => setStream(e.target.checked)} /></label>
        <label>Session: <input value={sessionId} onChange={e => setSessionId(e.target.value)} style={{ width: 120 }} /></label>
      </div>
      <pre style={{ whiteSpace: 'pre-wrap', background: '#f7f7f8', padding: 12, minHeight: 200 }}>{answer}</pre>
    </div>
  )
}
