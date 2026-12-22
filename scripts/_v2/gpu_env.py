"""为 onnxruntime-gpu 注册 pip 安装的 CUDA 13 / cuDNN 运行库目录。

这些 DLL 位于 <venv>/Lib/site-packages/nvidia/{cu13,cudnn}/bin，不在系统 PATH 中。
"""
from __future__ import annotations

import os
import sys
from pathlib import Path


def enable_cuda_dlls() -> list[str]:
    root = Path(sys.prefix) / "Lib" / "site-packages" / "nvidia"
    added: list[str] = []
    for sub in (root / "cu13" / "bin" / "x86_64", root / "cudnn" / "bin", root / "cu13" / "bin"):
        if sub.exists():
            if hasattr(os, "add_dll_directory"):
                try:
                    os.add_dll_directory(str(sub))
                except OSError:
                    pass
            os.environ["PATH"] = str(sub) + os.pathsep + os.environ.get("PATH", "")
            added.append(str(sub))
    return added


def cuda_available() -> bool:
    enable_cuda_dlls()
    try:
        import onnxruntime as ort

        return "CUDAExecutionProvider" in ort.get_available_providers()
    except Exception:  # noqa: BLE001
        return False
