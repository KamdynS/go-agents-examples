# Literature Review & Consensus Builder

## Overview
This workflow builds a **cited consensus document** on a topic by retrieving relevant literature, extracting claims, running adversarial debates between agents, and synthesizing a confidence-weighted summary.

## Key Features
- **Debate for Truth-Finding:** Agents argue for/against claims.
- **Evidence-Driven:** All claims tied to specific source excerpts.
- **Dynamic Retrieval:** Missing evidence triggers more searches.

## Agent Roles
1. **Planner** – Breaks research topic into subtopics and search queries.
2. **Retriever** – Pulls sources from vector DB.
3. **Claim Extractor** – Produces structured claims with citations.
4. **Debater A/B** – Argue for or against claim validity.
5. **Arbiter** – Chooses strongest argument, assigns confidence.
6. **Editor** – Produces final report with citations.

## Tools
- **Vector Store Tool:** Retrieves passages by semantic similarity.
- **DB Tool:** Tracks all claims and sources.

## Backend Flow
1. Planner decomposes question.
2. Retriever fetches relevant literature.
3. Claim Extractor structures the findings.
4. Debaters argue evidence strength.
5. Arbiter finalizes claim confidence.
6. Editor assembles consensus brief.

## Frontend (Vite)
- Debate transcript viewer.
- Confidence slider per claim.
- Clickable citations to source excerpts.
