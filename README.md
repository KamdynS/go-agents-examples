# Go Agents Example Projects

A collection of focused, production-leaning examples that showcase how to build agentic backends and thin frontends with `go-agents`. Each example is a small, single-purpose microservice with:
- Backend in Go (services/controllers/routes, SSE streaming, observability)
- Optional Vite React frontend for interaction and demos
- Docker-first DX (one-command compose where applicable)

These are intended to be copied and adapted into real systems.

## Examples

### 1) Basic RAG (backend + web)
- Goal: Retrieval-Augmented chat grounded in your docs.
- Backend: pgvector for embeddings, Redis for session memory, Anthropic (Haiku) default for chat, OpenAI embeddings.
- Frontend: Minimal chat with model override and SSE.
- Highlights: `llm.RouterClient` for model hotswap; adapters for pgvector/Redis; Prometheus metrics.
- Path: `rag/`

### 2) Writing Style (Style Extractor → Prompt Builder → Style-aware Chat)
- Goal: Learn a writer’s style from a corpus, synthesize a versioned Style Profile, generate a System Prompt, then chat/generate using that voice.
- Agents: Corpus Curator, Signal Extractor, Style Synthesizer, Critic & Guard, Prompt Builder, Style-aware Responder.
- Backend: Batch ingestion and analysis; JSON profile + compiled prompt; optional RAG for grounding.
- Frontend: Upload/ingest docs, inspect style profile and diffs, run chat with hot-swappable profiles.
- Highlights: Structured output + validation, safe paraphrased exemplars, profile versioning.
- Path: `writing-style/`

### 3) Research Planner (Planner → Web Tools → Fact Checker)
- Goal: Multi-agent research workflow that searches the web, extracts facts, and writes a cited brief; critic enforces evidence quality.
- Agents: Supervisor, Planner, Searcher, Synthesizer, Fact-Checker.
- Tools: Web search, web scraper, vector store.
- Frontend: DAG of agent actions, expandable source cards with citations.
- Highlights: Multi-agent orchestration with dynamic branching; retrieval loop on evidence gaps.
- Path: `research-planner/`

### 4) Grounded Long-form Writer
- Goal: Multi-thousand-word document, drafted in parallel sections, then grounded and harmonized.
- Agents: Outliner, Section Writers (parallel), Grounder, Style/Coherence Agent, Fact Checker.
- Backend: Section orchestration + grounding; per-section evidence and diffs; export to Markdown.
- Frontend: TOC viewer, per-section drafts before/after grounding.
- Highlights: Parallelism with goroutines; structured checks; retrieval per section.
- Path: `long-form-writer/`

### 5) Literature Review & Consensus Builder
- Goal: Build a cited consensus by extracting claims from literature, debating them, and synthesizing confidence-weighted conclusions.
- Agents: Planner, Retriever, Claim Extractor, Debaters (A/B), Arbiter, Editor.
- Tools: Vector store + metadata DB.
- Frontend: Debate transcript viewer, confidence sliders, clickable citations.
- Highlights: Adversarial debate to surface truth; evidence-driven claims.
- Path: `lit-review/`

### 6) YouTube Video → Knowledge Pipeline
- Goal: Ingest a video’s transcript, segment by topic, tag, summarize, and enable Q&A with timestamped citations.
- Agents: Transcript Retriever, Segmenter, Tagger, Summarizer, Indexer, Q&A Agent.
- Tools: YouTube transcript API, vector store.
- Frontend: Segment/timestamp viewer + chat.
- Highlights: External API integration, retrieval with time-linked sources.
- Path: `youtube-overview/`

## Patterns Highlighted
- Router LLM client with UI-driven model override and safe default (Anthropic Haiku).
- Structured outputs with schema validation for reliable tool responses.
- Pluggable stores: pgvector for retrieval; Redis for state/conversation.
- SSE streaming for responsive UIs.
- Observability primitives: Prometheus metrics and tracer hooks.
- Clean layering: `internal/{config,store,service,httpapi,agents,tools}`.

## Running
- Each example includes its own README with Docker instructions.
- For examples with a web UI, the frontend is dockerized where provided; otherwise, you’ll be prompted to scaffold and install with `pnpm`.

## Notes
- These examples intentionally omit CORS/auth; add at your edge proxy or gateway.
- Avoid logging secrets; provide keys via environment variables only.

License: Apache-2.0


