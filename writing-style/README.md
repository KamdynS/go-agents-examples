# Style Extractor → System Prompt Builder → Style-Aware Chat

## Overview
This example shows an **agentic workflow** that learns a user’s writing style from a knowledge base (notes, docs, past emails/posts), synthesizes a reusable **“Style Profile”**, renders a human-readable **System Prompt**, and then uses that prompt to power a **style-aware chat** and content generation experience.

The flow is split into two phases:
1. **Style Extraction** (batch or on demand): ingest + analyze corpus → build/update Style Profile → compile System Prompt.
2. **Style-Aware Chat** (real time): prepend the System Prompt to conversations or content tasks.

---

## Goals
- Derive a **concise, controllable** representation of a writer’s style (tone, structure, devices, vocabulary).
- Make the style **transparent**: end users can inspect and tweak the System Prompt.
- Keep the style **grounded** in evidence from the corpus with traceability (examples + citations).
- Be **safe**: avoid copying sensitive content verbatim; prefer abstracted rules and short, obfuscated examples.

---

## Key Features
- **Multi-agent analysis** that triangulates style from multiple angles (tone, syntax, structure, persona).
- **Evidence-driven** style rules with short, anonymized **style exemplars**.
- **Deterministic prompt builder** that converts the Style Profile → System Prompt string.
- **Hot-swap**: the chat endpoint accepts a profile ID or prompt string to switch voices at runtime.
- **Versioned profiles** with diffs so users can see what changed and why.

---

## Agents

1. **Corpus Curator**
   - Filters the knowledge base to a representative, safe subset.
   - Deduplicates near-duplicates; removes PII; enforces length & domain mix.
   - Output: `curated_docs[]` with provenance metadata.

2. **Signal Extractor**
   - For each document: detects **tone**, **formality**, **politeness**, **persona markers**, **rhetorical devices**, **sentence length distribution**, **paragraph cadence**, **formatting habits** (lists, headings, code blocks), **preferred citations**, **common openings/closings**, **lexical choices** (jargon vs. plain), and **taboo/avoid** items.
   - Output: `doc_style_signals` per document.

3. **Style Synthesizer**
   - Aggregates signals across documents; computes consensus + outliers.
   - Produces a **Style Profile vN** (see schema below) with **confidence scores** and short **style exemplars** (1–2 sentences each, lightly paraphrased).
   - Output: `style_profile.json`.

4. **Critic & Guard**
   - Verifies the profile is **non-identifying**, avoids copying long spans, and contains **operable** rules (not vague).
   - Enforces safety policies (no personal secrets; no doxxing; no medical/legal claims).
   - May request the Synthesizer to revise sections.

5. **Prompt Builder**
   - Deterministically converts `style_profile.json` → **System Prompt** string.
   - Splits into **hard constraints** (must-follow) and **soft preferences** (nice-to-have).
   - Output: `system_prompt.txt` + `prompt_metadata.json`.

6. **Style-Aware Responder (runtime)**
   - Chat/generation agent that prepends the chosen System Prompt.
   - Optional **Grounder** sub-step to inject retrieval snippets (RAG) while keeping style intact.

---

## Data Model

### `StyleProfile` (JSON)
```json
{
  "profile_id": "sp_2025-08-10_01",
  "created_at": "2025-08-10T15:00:00Z",
  "source_stats": {
    "doc_count": 128,
    "tokens_analyzed": 420000,
    "domains": ["emails", "blog", "docs", "issues"]
  },
  "voice": {
    "persona": "pragmatic, candid, mildly playful, teacherly",
    "tone": "confident, non-florid, concrete",
    "formality": "semi-formal",
    "politeness": "direct but courteous"
  },
  "structure": {
    "openings": ["short context, then thesis line"],
    "paragraph_style": "short paragraphs, 2–4 sentences",
    "lists_usage": "frequent; prefers bullets over numbers unless steps",
    "sectioning": "light headings; avoids heavy sub-sub-headers"
  },
  "rhetoric": {
    "devices": ["contrast (but/however)", "rule of three", "mini-examples"],
    "instructional_patterns": ["why → how → caveats → next steps"]
  },
  "syntax": {
    "avg_sentence_length": 15,
    "variance": "medium",
    "imperatives": "often",
    "first_person": "occasional (we/I)"
  },
  "lexicon": {
    "preferred_terms": ["concrete", "pragmatic", "latency", "throughput"],
    "avoid_terms": ["leverage (as verb)", "synergy"],
    "jargon_level": "contextual"
  },
  "formatting": {
    "code_blocks": "fenced with brief headers",
    "emphasis": "bold for key terms; sparse italics",
    "links": "in-line with short anchor text",
    "citations": "inline bracketed [source] with link"
  },
  "do": [
    "Lead with the answer; add detail after.",
    "Show one tactical example per claim.",
    "State assumptions and constraints."
  ],
  "dont": [
    "No purple prose.",
    "Avoid passive voice when giving instructions.",
    "Don't bury the lede."
  ],
  "exemplars": [
    {
      "purpose": "Explain a trade-off succinctly",
      "text": "If you need throughput, batch. If you need latency, stream. You rarely get both for free.",
      "provenance": "blog:2024-10-12",
      "paraphrased": true
    }
  ],
  "confidence": {
    "overall": 0.86,
    "voice": 0.9,
    "structure": 0.8,
    "lexicon": 0.75
  },
  "safety_notes": [
    "All exemplars paraphrased; no PII.",
    "No confidential project names included."
  },
  "version": 3,
  "previous_profile_id": "sp_2025-07-01_02"
}
