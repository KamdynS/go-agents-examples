# Grounded Long-Form Writer

## Overview
Generates a multi-thousand-word document that is **both creative and fully grounded in evidence**, with agents working in parallel on different sections and grounding each statement in a source.

## Key Features
- **Parallel Drafting:** Multiple section writers run simultaneously.
- **Evidence Grounding:** Grounder replaces unsupported text with citations.
- **Style Harmonization:** Style agent ensures consistent tone.

## Agent Roles
1. **Outliner** – Creates TOC and section plans.
2. **Section Writers** – Draft each section independently.
3. **Grounder** – Replaces vague claims with cited facts.
4. **Style/Coherence Agent** – Harmonizes tone and structure.
5. **Fact Checker** – Verifies each statement before finalization.

## Tools
- **Vector Store Tool:** Retrieves relevant evidence per section.
- **DB Tool:** Stores drafts, sources, and final output.

## Backend Flow
1. Outliner creates section breakdown.
2. Writers draft in parallel.
3. Grounder enforces evidence citations.
4. Style Agent polishes narrative flow.
5. Fact Checker verifies accuracy.

## Frontend (Vite)
- Outline viewer.
- Per-section drafts with “before/after grounding” diff.
- Export to Markdown.
