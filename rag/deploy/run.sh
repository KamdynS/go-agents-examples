#!/usr/bin/env bash
set -euo pipefail

# Usage: OPENAI_API_KEY=... ANTHROPIC_API_KEY=... ./run.sh

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
PROJECT_ROOT=$(cd "$SCRIPT_DIR/../../.." && pwd)

export COMPOSE_PROJECT_NAME=rag

cd "$SCRIPT_DIR"

docker compose up --build


