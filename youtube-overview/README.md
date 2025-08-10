# YouTube Video → Knowledge Pipeline

## Overview
This workflow ingests a **YouTube video**, retrieves its transcript via the YouTube API, segments it by topic, generates summaries and tags, and builds a retrieval-augmented chat interface so users can “ask” the video questions.

## Key Features
- **Transcript API Integration:** Fetches full transcript directly from YouTube without manual transcription.
- **Multi-Agent Coordination:** Distinct agents for each processing stage.
- **Searchable Knowledge Base:** Built from processed video content.
- **Timestamp Linking:** Answers cite specific moments in the video.

## Agent Roles
1. **Transcript Retriever** – Uses YouTube API to fetch video transcript and timestamps.
2. **Segmenter** – Chunks transcript into topic-based segments.
3. **Tagger** – Assigns SEO-friendly tags and short titles per segment.
4. **Summarizer** – Produces a structured outline of the video.
5. **Indexer** – Embeds and stores segments in vector DB.
6. **Q&A Agent** – Retrieves relevant segments to answer user queries.

## Tools
- **YouTube Transcript Tool:** Returns transcript + timestamps.
- **Vector Store Tool:** For retrieval during Q&A.
- **DB Tool:** Stores metadata and transcript.

## Backend Flow
1. User provides YouTube URL.
2. Transcript Retriever pulls full transcript.
3. Segmenter splits transcript into logical sections.
4. Tagger and Summarizer annotate segments.
5. Indexer stores embeddings + metadata in DB/vector DB.
6. Q&A Agent serves answers with citations/timestamps.

## Frontend (Vite)
- URL input for video.
- Segment/timestamp viewer.
- Chat interface for asking questions about the video.
