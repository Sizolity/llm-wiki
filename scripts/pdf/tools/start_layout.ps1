$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$Py = Join-Path $Root ".venv_oxr\Scripts\python.exe"
$env:MODEL_PATH = Join-Path $Root "models\OXR-1.0\layout_analysis\last.pth"
$env:DFINE_DEVICE = if ($env:DFINE_DEVICE) { $env:DFINE_DEVICE } else { "cuda" }   # 显存很紧时设为 "cpu"
$env:DFINE_CUDA_GRAPH = "0"
& $Py -m uvicorn dfine_la.api:app --app-dir (Join-Path $Root "oxr_src\services\layout_analyze") --host 127.0.0.1 --port 18081 --workers 1
