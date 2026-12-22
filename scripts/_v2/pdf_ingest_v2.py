"""pdf_ingest_v2: 结构感知的 PDF -> Markdown 摄入（v2，结构增强版）。

针对纯文字抽取的三处缺陷做改进：
1. 公式：版面分析定位公式区域 -> PP-FormulaNet_plus-M 识别为 LaTeX（行内 $...$，行间 $$...$$）；
2. 表格：定位表格区域 -> RapidTable(SLANeXt) 还原为 HTML <table>，不再散成逐行文本；
3. 图片：插图/图表区域按整块裁切为 PNG 落盘，Markdown 里用 ![](xxx_images/<hash>.png) 引用，
   不再对图内文字做 OCR（v1 的 <!-- Start of picture text --> 片段不再出现）。

引擎：RapidDoc（RapidAI 开源，ONNX 推理）——版面 PP-DocLayoutV4、公式 PP-FormulaNet_plus-M、
表格 SLANeXt + RT-DETR 单元格检测、正文 OCR PP-OCRv6 Small；文本层可用的页正文走原生文本层，
扫描页走 OCR。逐页调用，输出 Markdown + 图片目录 + 每页统计 .stats.json。

只读源 PDF，不修改任何源文件。运行环境与用法见 docs/pdf-ingest.md（使用项目 .venv_doc 环境）。
本文件由 scripts/oxr_pipeline.py 在 --mode hybrid / v2 时内部调用，不单独作为入口。
"""
from __future__ import annotations

import argparse
import json
import re
import statistics
import sys
import time
from dataclasses import asdict, dataclass, field
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))


@dataclass
class PageResultV2:
    page: int  # 0-based
    text: str
    wall_ms: float
    chars: int = 0
    blocks: dict = field(default_factory=dict)
    images: list = field(default_factory=list)
    fallbacks: int = 0  # 公式识别异常、回退为页面区域截图的次数
    error: str | None = None


def _formula_suspicious(text: str) -> bool:
    """公式识别器对图示/交换图容易陷入重复生成（超长 \\quad / \\hspace 串），判定为异常。"""
    body = (text or "").strip().strip("$").strip()
    if len(body) > 1200:
        return True
    if body.count("\\quad") > 60 or body.count("\\hspace") > 25:
        return True
    return body.count("{array}") > 0 and body.count("\\quad") > 20


def _parse_pages(spec: str) -> list[int] | None:
    """'1,3,5-7' -> [0,2,4,5,6] (0-based)。空串返回 None（全部页）。"""
    spec = spec.strip()
    if not spec:
        return None
    out: list[int] = []
    for part in spec.split(","):
        part = part.strip()
        if not part:
            continue
        if "-" in part:
            a, b = part.split("-", 1)
            out.extend(range(int(a) - 1, int(b)))
        else:
            out.append(int(part) - 1)
    return out


class StructureIngestor:
    """RapidDoc 封装：逐页返回 Markdown 片段、图片与块统计。"""

    def __init__(self, use_gpu: bool = False, formula: bool = True, table: bool = True,
                 lang: str = "ch", image_dir_name: str = "images"):
        if use_gpu:
            import os

            import gpu_env

            gpu_env.enable_cuda_dlls()
            os.environ["RAPID_DOC_DEVICE_MODE"] = "cuda"
        try:
            from rapid_doc import RapidDoc
        except ImportError as exc:  # pragma: no cover - 环境提示
            raise SystemExit(
                "未找到 rapid_doc：请用项目 .venv_doc 环境的 Python 运行本脚本"
                f"（当前解释器：{sys.executable}；环境安装见 docs/pdf-ingest.md）。原始错误：{exc}"
            ) from exc
        self.image_dir_name = image_dir_name
        # preload_model=True：初始化时就把版面/公式/表格/OCR 模型全部加载并预热，
        # 这样每页 wall_ms 只含该页推理耗时，模型加载单独记在 engine_load_ms。
        self.engine = RapidDoc(
            formula_enable=formula,
            table_enable=table,
            lang=lang,
            image_dir_name=image_dir_name,
            preload_model=True,
        )
        self.load_ms = 0.0

    def process_page(self, pdf: Path, pno: int) -> tuple[PageResultV2, dict[str, bytes]]:
        t0 = time.perf_counter()
        res = self.engine(str(pdf), start_page_id=pno, end_page_id=pno)
        wall = round((time.perf_counter() - t0) * 1000, 1)
        content = res.content_list_json or []
        blocks: dict[str, int] = {}
        for item in content:
            t = item.get("type", "other")
            blocks[t] = blocks.get(t, 0) + 1
        img_bytes: dict[str, bytes] = {}
        raw_images = {Path(k).name: b for k, b in (res.images or {}).items()}
        md = (res.markdown or "").strip()

        # --- 公式异常回退：识别器输出不可信时，裁取原页面区域作为图片，不输出乱码 LaTeX ---
        eq_items = [c for c in content if c.get("type") == "equation"]
        bad = {i for i, e in enumerate(eq_items) if _formula_suspicious(e.get("text", ""))}
        fallbacks = 0
        if bad:
            import pymupdf

            # content_list 的 bbox 是缩放后的像素坐标；middle.json 的 para_blocks 才是 pt 坐标，
            # 且 interline_equation 的出现顺序与 Markdown 中 $$ 块一一对应。
            pdf_info = (res.middle_json or {}).get("pdf_info") or [{}]
            eq_bboxes = [b.get("bbox") for b in (pdf_info[0].get("para_blocks") or [])
                         if b.get("type") in ("interline_equation", "equation")]
            doc = pymupdf.open(str(pdf))
            page = doc[pno]
            disp = list(re.finditer(r"\$\$\s*\n?(.*?)\n?\s*\$\$", md, flags=re.S))
            pieces: list[str] = []
            last = 0
            for j, m in enumerate(disp):
                if j not in bad:
                    continue
                bbox = eq_bboxes[j] if j < len(eq_bboxes) else None
                if not bbox:
                    continue
                rect = pymupdf.Rect(*bbox) + (-2, -2, 2, 2)  # 四周各留 2pt 白边
                pix = page.get_pixmap(clip=rect, dpi=200, alpha=False)
                name = f"formula_fallback_p{pno + 1}_{j + 1}.png"
                raw_images[name] = pix.tobytes("png")
                pieces.append(md[last:m.start()])
                pieces.append(f"<!-- 公式识别异常，已回退为页面区域截图 -->\n\n![]({self.image_dir_name}/{name})")
                last = m.end()
                fallbacks += 1
            if pieces:
                pieces.append(md[last:])
                md = "".join(pieces)
            doc.close()

        # res.images 里还混有公式/表格的临时裁片；只落盘 Markdown 真正引用到的整图。
        refs = re.findall(r"!\[[^\]]*\]\(([^)]+)\)", md)
        for ref in refs:
            name = Path(ref).name
            if name in raw_images:
                img_bytes[name] = raw_images[name]
        r = PageResultV2(page=pno, text=md, wall_ms=wall, chars=len(md),
                         blocks=blocks, images=sorted(img_bytes), fallbacks=fallbacks)
        return r, img_bytes


def build_markdown(source_name: str, title: str, pages: list[PageResultV2]) -> str:
    out = [f"# {title or Path(source_name).stem}", "",
           f"> 来源：`{source_name}` · 由 pdf_ingest_v2（RapidDoc 结构增强）生成", ""]
    for r in pages:
        b = r.blocks
        tag = (f"text={b.get('text', 0)} eq={b.get('equation', 0)} img={b.get('image', 0)} "
               f"table={b.get('table', 0)} fb={r.fallbacks}")
        out.append(f"<!-- page {r.page + 1} · {r.wall_ms:.0f}ms · {tag} -->")
        out.append("")
        out.append(r.text if not r.error else f"> [page {r.page + 1} 解析失败：{r.error}]")
        out.append("")
    return "\n".join(out)


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="PDF -> Markdown（v2：公式 LaTeX / 表格 HTML / 插图整图裁切）")
    ap.add_argument("pdf")
    ap.add_argument("--out", required=True, help="输出 .md 路径；图片落在同级 <stem>_images/")
    ap.add_argument("--pages", default="", help="1-based 页码，逗号分隔，支持区间如 3-5；缺省为全部页")
    ap.add_argument("--gpu", action="store_true", help="ONNXRuntime CUDAExecutionProvider（RTX 5060 实测可用）")
    ap.add_argument("--no-formula", action="store_true", help="关闭公式识别（公式区按普通文字 OCR/文本层）")
    ap.add_argument("--no-table", action="store_true", help="关闭表格识别（表格区按普通文字输出）")
    ap.add_argument("--lang", default="ch", help="OCR 语言，默认 ch（中英混排）")
    ap.add_argument("--image-dir", default="", help="图片目录名（相对 md 所在目录），默认 <md stem>_images")
    args = ap.parse_args(argv)

    import pymupdf

    src = Path(args.pdf).resolve()
    out_path = Path(args.out).resolve()
    out_path.parent.mkdir(parents=True, exist_ok=True)
    images_dir_name = args.image_dir or f"{out_path.stem}_images"
    images_dir = out_path.parent / images_dir_name

    doc = pymupdf.open(src)
    total = doc.page_count
    pages = _parse_pages(args.pages)
    if pages is None:
        pages = list(range(total))
    pages = [p for p in pages if 0 <= p < total]

    t0 = time.perf_counter()
    ing = StructureIngestor(use_gpu=args.gpu, formula=not args.no_formula, table=not args.no_table,
                            lang=args.lang, image_dir_name=images_dir_name)
    ing.load_ms = round((time.perf_counter() - t0) * 1000, 1)

    results: list[PageResultV2] = []
    for i, pno in enumerate(pages, 1):
        try:
            r, img_bytes = ing.process_page(src, pno)
            if img_bytes:
                images_dir.mkdir(parents=True, exist_ok=True)
                for name, data in img_bytes.items():
                    (images_dir / name).write_bytes(data)
        except Exception as exc:  # noqa: BLE001 - 单页失败不拖垮整份文档
            r = PageResultV2(page=pno, text="", wall_ms=0.0, error=f"{type(exc).__name__}: {exc}")
        results.append(r)
        b = r.blocks
        print(f"[{i}/{len(pages)}] page {pno + 1}: {r.wall_ms:.0f}ms chars={r.chars} "
              f"text={b.get('text', 0)} eq={b.get('equation', 0)} img={b.get('image', 0)} table={b.get('table', 0)} "
              f"fb={r.fallbacks}"
              + (f" ERROR={r.error}" if r.error else ""), flush=True)

    title = (doc.metadata or {}).get("title") or ""
    out_path.write_text(build_markdown(src.name, title, results), encoding="utf-8")

    eq_pages = [r for r in results if r.blocks.get("equation")]
    tbl_pages = [r for r in results if r.blocks.get("table")]
    img_pages = [r for r in results if r.images]
    stats = {
        "source": str(src), "out": str(out_path), "images_dir": str(images_dir),
        "engine": "rapid_doc (PP-DocLayoutV4 + PP-FormulaNet_plus-M + SLANeXt + PP-OCRv6 Small)",
        "gpu": args.gpu, "formula": not args.no_formula, "table": not args.no_table,
        "pages_total": total, "pages_processed": len(results), "engine_load_ms": ing.load_ms,
        "wall_ms_avg": round(statistics.fmean([r.wall_ms for r in results]), 1) if results else None,
        "wall_ms_total": round(sum(r.wall_ms for r in results), 1),
        "pages_with_equations": len(eq_pages), "equations_total": sum(r.blocks.get("equation", 0) for r in results),
        "pages_with_tables": len(tbl_pages), "tables_total": sum(r.blocks.get("table", 0) for r in results),
        "images_total": sum(len(r.images) for r in results),
        "formula_fallbacks": sum(r.fallbacks for r in results),
        "pages": [asdict(r) | {"text": r.text[:200]} for r in results],
    }
    stats_path = out_path.with_suffix(".stats.json")
    stats_path.write_text(json.dumps(stats, ensure_ascii=False, indent=1, default=str), encoding="utf-8")
    print(json.dumps({k: v for k, v in stats.items() if k != "pages"}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
