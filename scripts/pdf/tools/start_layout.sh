#!/usr/bin/env bash
# Linux / WSL: 启动 D-FINE 版面服务（18081）。显存很紧时: DFINE_DEVICE=cpu bash tools/start_layout.sh
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export MODEL_PATH="$ROOT/models/OXR-1.0/layout_analysis/last.pth"
export DFINE_DEVICE="${DFINE_DEVICE:-cuda}"
export DFINE_CUDA_GRAPH=0
exec "$ROOT/.venv_oxr/bin/python" -m uvicorn dfine_la.api:app --app-dir "$ROOT/oxr_src/services/layout_analyze" --host 127.0.0.1 --port 18081 --workers 1
