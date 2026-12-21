"""pdf_ingest: 逐页分流的 PDF -> Markdown 摄入（基础版）。

流程：
1. 逐页看文本层：可抽取的页走 PyMuPDF 直抽（native），不送 OCR；
2. 无文本层的页：按 DPI 渲染成图，送 RapidOCR（PP-OCRv6 Small）识别；
3. 按页拼成一份 Markdown，并输出每页路由与耗时、置信度统计。

只保留文字内容，不还原公式、表格或图片结构；需要结构时使用 pdf_ingest_v2.py 或 oxr_pipeline.py。
只读源 PDF，不修改任何源文件。运行环境与用法见 docs/pdf-ingest.md。
"""
from __future__ import annotations

import argparse
import json
import statistics
import sys
import time
from dataclasses import dataclass, field
from pathlib import Path

import numpy as np
import pymupdf

TEXT_PAGE_MIN_CHARS = 50


def _clean(text: str) -> str:
    return "".join(text.split())


@dataclass
class PageResult:
    page: int  # 0-based
    route: str  # "native" | "ocr"
    text: str
    wall_ms: float
    lines: int = 0
    conf_avg: float | None = None
    conf_min: float | None = None
    chars: int = 0
    extra: dict = field(default_factory=dict)


class PdfIngestor:
    def __init__(self, dpi: int = 200, native_mode: str = "md", use_ocr: bool = True, use_gpu: bool = False):
        self.dpi = dpi
        self.native_mode = native_mode  # "md" (布局 Markdown) | "text" (纯文本层)
        self.use_gpu = use_gpu
        self._engine = None
        if use_ocr:
            params: dict = {"Global.log_level": "warning"}
            if use_gpu:
                from gpu_env import enable_cuda_dlls

                enable_cuda_dlls()
                params["EngineConfig.onnxruntime.use_cuda"] = True
            from rapidocr import RapidOCR

            self._engine = RapidOCR(params=params)
        self.load_ms = 0.0

    # ---- native -----------------------------------------------------------
    def _native(self, doc: pymupdf.Document, pno: int) -> tuple[str, float]:
        t0 = time.perf_counter()
        if self.native_mode == "md":
            text = doc.to_markdown(pages=[pno]) or ""
        else:
            text = doc[pno].get_text("text") or ""
        return text.strip(), (time.perf_counter() - t0) * 1000

    # ---- ocr --------------------------------------------------------------
    def _render(self, doc: pymupdf.Document, pno: int) -> np.ndarray:
        pix = doc[pno].get_pixmap(dpi=self.dpi, alpha=False)
        arr = np.frombuffer(pix.samples, dtype=np.uint8).reshape(pix.height, pix.width, pix.n)
        return arr[:, :, :3].copy()

    def _ocr(self, doc: pymupdf.Document, pno: int) -> tuple[str, float, int, float | None, float | None]:
        t0 = time.perf_counter()
        img = self._render(doc, pno)
        res = self._engine(img)
        wall = (time.perf_counter() - t0) * 1000
        txts = list(res.txts or [])
        scores = [float(s) for s in (res.scores or [])]
        text = "\n".join(txts).strip()
        avg = round(statistics.fmean(scores), 4) if scores else None
        mn = round(min(scores), 4) if scores else None
        return text, wall, len(txts), avg, mn

    # ---- public -----------------------------------------------------------
    def process_page(self, doc: pymupdf.Document, pno: int) -> PageResult:
        raw = (doc[pno].get_text("text") or "").strip()
        if len(_clean(raw)) >= TEXT_PAGE_MIN_CHARS:
            text, ms = self._native(doc, pno)
            return PageResult(page=pno, route="native", text=text, wall_ms=round(ms, 1), chars=len(text))
        if self._engine is None:
            return PageResult(page=pno, route="none", text="", wall_ms=0.0, chars=0)
        text, ms, nlines, avg, mn = self._ocr(doc, pno)
        return PageResult(
            page=pno, route="ocr", text=text, wall_ms=round(ms, 1), lines=nlines,
            conf_avg=avg, conf_min=mn, chars=len(text),
        )


def build_markdown(source_name: str, title: str, pages: list[PageResult]) -> str:
    out = [f"# {title or Path(source_name).stem}", "", f"> 来源：`{source_name}` · 由 pdf_ingest 生成", ""]
    for r in pages:
        out.append(f"<!-- page {r.page + 1} · route={r.route} · {r.wall_ms:.0f}ms -->")
        out.append("")
        out.append(r.text)
        out.append("")
    return "\n".join(out)


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="PDF -> Markdown 逐页分流摄入（原生文本层 + RapidOCR）")
    ap.add_argument("pdf")
    ap.add_argument("--out", required=True, help="输出 .md 路径")
    ap.add_argument("--pages", default="", help="1-based 页码，逗号分隔；缺省为全部页")
    ap.add_argument("--dpi", type=int, default=200)
    ap.add_argument("--native-mode", choices=["md", "text"], default="md")
    ap.add_argument("--gpu", action="store_true", help="RapidOCR 走 onnxruntime CUDAExecutionProvider")
    args = ap.parse_args(argv)

    src = Path(args.pdf)
    doc = pymupdf.open(src)
    total = doc.page_count
    if args.pages.strip():
        pages = [int(x) - 1 for x in args.pages.split(",") if x.strip()]
    else:
        pages = list(range(total))
    pages = [p for p in pages if 0 <= p < total]

    t0 = time.perf_counter()
    ing = PdfIngestor(dpi=args.dpi, native_mode=args.native_mode, use_gpu=args.gpu)
    ing.load_ms = round((time.perf_counter() - t0) * 1000, 1)

    results: list[PageResult] = []
    for i, pno in enumerate(pages, 1):
        r = ing.process_page(doc, pno)
        results.append(r)
        print(f"[{i}/{len(pages)}] page {pno + 1}: {r.route} {r.wall_ms:.0f}ms chars={r.chars}"
              + (f" conf={r.conf_avg}" if r.conf_avg is not None else ""), flush=True)

    title = (doc.metadata or {}).get("title") or ""
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(build_markdown(src.name, title, results), encoding="utf-8")

    native = [r for r in results if r.route == "native"]
    ocr = [r for r in results if r.route == "ocr"]
    stats = {
        "source": str(src), "out": str(out_path), "pages_total": total, "pages_processed": len(results),
        "dpi": args.dpi, "native_mode": args.native_mode, "engine_load_ms": ing.load_ms,
        "native_pages": len(native), "ocr_pages": len(ocr),
        "native_ms_avg": round(statistics.fmean([r.wall_ms for r in native]), 1) if native else None,
        "ocr_ms_avg": round(statistics.fmean([r.wall_ms for r in ocr]), 1) if ocr else None,
        "ocr_conf_avg": round(statistics.fmean([r.conf_avg for r in ocr if r.conf_avg is not None]), 4) if ocr else None,
        "pages": [r.__dict__ | {"text": r.text[:200]} for r in results],
    }
    stats_path = out_path.with_suffix(".stats.json")
    stats_path.write_text(json.dumps(stats, ensure_ascii=False, indent=1, default=str), encoding="utf-8")
    print(json.dumps({k: v for k, v in stats.items() if k != "pages"}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
