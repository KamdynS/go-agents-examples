# Research Planner → Web Tools → Fact-Checker

## Overview
This example demonstrates a **multi-agent research workflow** that takes a natural language question, decomposes it into sub-tasks, performs online searches, extracts facts, and produces a well-cited research brief. A **fact-checker agent** critiques and verifies claims, looping back for more evidence as needed.

## Key Features
- **Planner–Executor–Critic Loop:** Planner agent decomposes the query, executors perform searches and extract facts, and a critic validates evidence quality.
- **Dynamic Graph:** Planner can spawn new tasks mid-run based on evidence gaps.
- **Tool Integration:** Web search and page content scraping.
- **Memory:** Vector store for source text, Postgres for metadata and logs.

## Agent Roles
1. **Supervisor** – Oversees workflow execution and routing between agents.
2. **Planner** – Breaks down the query into researchable subtopics.
3. **Searcher** – Performs search queries and scrapes top results.
4. **Synthesizer** – Writes the initial research brief.
5. **Fact-Checker** – Challenges weak or unsupported claims, triggering additional search if needed.

## Tools
- **Web Search Tool:** Takes a query, returns ranked URLs.
- **Web Scraper Tool:** Extracts clean text from URLs.
- **Vector Store Tool:** Embeds and retrieves evidence passages.

## Backend Flow
1. Receive user query.
2. Planner generates subtopic list.
3. Searcher fetches URLs and scrapes pages.
4. Synthesizer drafts a research brief.
5. Fact-Checker verifies claims and loops back to Searcher if evidence is weak.
6. Final brief compiled and stored in DB.

## Frontend (Vite)
- Input box for query.
- Live DAG of agent actions.
- Expandable source cards showing citations and original text.
