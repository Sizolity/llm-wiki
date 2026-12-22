r"""OXR 摄入统一脚本（唯一入口；方向 oxr / hybrid / v2；引擎 local / vllm / api）。

启动时自动识别环境并**显示**启动计划（GPU 空闲显存 → 选择 full 或 cpu_gpu；检查 layout/vLLM 是否就绪）；
不做任何自动退回：OXR 不可用直接报错终止，需要 v2 时显式 `--mode v2` / `--mode hybrid`。
环境安装、profile 选择与输出说明见 docs/pdf-ingest.md。

方向（--mode）：
  oxr    : 全量 OXR（每页都走 OXR 管线：D-FINE 版面 → OXR 识别/阅读顺序 → 后处理）
  hybrid : 混合（v2 全量打底 + 对含公式/表格/图片的页用 OXR 精修，逐页合并）
  v2     : 只用 RapidDoc v2（显式选择）
加载方式（--load，local 引擎）：
  auto   : 空闲显存 ≥4.8GB → full；2.6–4.8GB → cpu_gpu；<2.6GB → 报错
  full   : 模型全部层在 GPU（实测峰值分配 ~3.4GB @0.92MP；driver 级约 3.9GB）
  cpu_gpu: ViT 视觉编码器放 CPU（fp32），LLM/投影头在 GPU（实测峰值分配 ~2.4GB，页面耗时约 ×1.7）
场景（--profile）：
  paper（论文）/ math_book（数学书·教材）/ book_scan（扫描书）/ notes_thesis（讲义/学位论文）
  exam_paper（试卷）/ code_tech（技术书/代码）/ form_single（合同/表单）/ default（2.4MP 对照）
  auto（= math_book，0.92MP + tuned 通用）

用法（在仓库根目录运行；local 引擎需先启动 D-FINE layout 服务，见 docs/pdf-ingest.md）：
  scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py <input.pdf|.png> --profile paper --mode oxr
  scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py <input.pdf> --profile math_book --mode hybrid --gpu
  scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py <input.pdf> --mode v2 --gpu
  # --load full|cpu_gpu 可显式覆盖自动识别；--engine vllm --vllm-url ... 走官方 vLLM HTTP
  # 第三种 OXR 使用方式：--engine api（官方免费 API：free-oxr.somark.ai/.cn；可用 --api-url/--api-key 换正式 API）
  scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py page.png --mode oxr --engine api
  # 省略 --out 时输出到系统临时目录的一次性目录（整理完可删除）；需要固定位置时传 --out <dir>
规则级微调（profile.tune，不改权重）：重叠 Text/Formula 去重、混合公式改文本 prompt 拼 gathered、
页眉模式剥离 + 跨页重复首尾行清理、(N) 并入 \tag、相邻重复块去重。
"""
from __future__ import annotations

import argparse
import asyncio
import json
import os
import re
import subprocess
import sys
import threading
import time
import types
from pathlib import Path

import cv2
import numpy as np

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "oxr_src"))
MODEL_DIR = ROOT / "models" / "OXR-1.0"
CJK = re.compile(r"[\u4e00-\u9fff]")

DEFAULT_HEADER_PATTERNS = [
    r"^\s*#{1,3}\s*\d{1,4}\s*第\s*\d+\s*章[^\n]*\n+",
    r"^\s*#{1,3}\s*\d{1,4}\s+(?:Chapter|CHAPTER)\b[^\n]*\n+",
    r"^\s*#{1,3}\s*\d{1,4}\s*\n+",
]

# 分场景配置（试验中可调）。所有参数都能被命令行覆盖。
PROFILES: dict[str, dict] = {
    "default": {
        "desc": "通用默认（= oxr_tuned 当前基线）",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 1344 * 1792,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "paper": {
        "desc": "论文（英文/中文，原生为主）：官方插件同档 0.92MP 图像预算，快且省显存",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "math_book": {
        "desc": "数学书/教材（公式密集，原生或扫描）：0.92MP 实测与 2.4MP 输出逐字一致（CER 0），省约 1GB 显存",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "book_scan": {
        "desc": "扫描中文书/一般书（文字为主，插图少）：0.92MP + 页眉剥离",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "notes_thesis": {
        "desc": "讲义/学位论文/数学笔记（定理-证明密集，页眉常含节名）：0.92MP + tuned（页眉页脚过滤）",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "exam_paper": {
        "desc": "试卷/习题/解答（公式密集，常为扫描件；页眉页码不需要）：0.92MP + tuned",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "code_tech": {
        "desc": "技术书/代码文档（含 Code Block 围栏代码）：0.92MP + tuned",
        "dpi": 200, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": False, "tune": True, "hybrid": "none",
        "header_patterns": DEFAULT_HEADER_PATTERNS,
    },
    "form_single": {
        "desc": "合同/表单/票据/简历等单页文档（保留页眉页脚与标题，不做页眉剥离）：模板，待样本验证",
        "dpi": 220, "min_pixels": 448 * 448, "max_pixels": 960 * 960,
        "keep_header_footer": True, "tune": True, "hybrid": "none",
        "header_patterns": [],
    },
}


def _norm(s: str) -> str:
    return re.sub(r"\s+", "", s)


def _area(b):
    x1, y1, x2, y2 = b.bbox
    return max(0.0, x2 - x1) * max(0.0, y2 - y1)


def _overlap_ratio(b, other):
    ax1, ay1, ax2, ay2 = b.bbox
    bx1, by1, bx2, by2 = other.bbox
    iw = max(0.0, min(ax2, bx2) - max(ax1, bx1))
    ih = max(0.0, min(ay2, by2) - max(ay1, by1))
    a = _area(b)
    return (iw * ih / a) if a > 0 else 0.0


def _tune_layout_filter(blocks, image, tune_rules):
    from oxr.pipeline.models import BlockType

    if not tune_rules.get("deoverlap", True):
        return blocks
    kept = []
    for b in blocks:
        if b.type == BlockType.TEXT:
            thr = tune_rules.get("overlap_threshold", 0.5)
            hit = [o for o in blocks if o.type in (BlockType.FORMULA, BlockType.TABLE) and _overlap_ratio(b, o) > thr]
            if hit:
                for o in hit:
                    if o.type == BlockType.FORMULA:
                        o._tuned_force_text = True
                        o._tuned_text_bbox = b.bbox
                continue
        kept.append(b)
    return kept


def _postprocess_md(md: str, header_patterns, tune_rules) -> str:
    def merge_tag(m):
        math, num = m.group(1).rstrip(), m.group(2)
        if "\\tag" in math:
            return f"$$\n{math}\n$$"
        return f"$$\n{math}\\tag{{{num}}}\n$$"

    if tune_rules.get("strip_header", True):
        for pat in header_patterns:
            new = re.sub(pat, "", md, count=1)
            if new != md:
                md = new
                break
    if tune_rules.get("merge_tags", True):
        md = re.sub(r"\$\$\n(.*?)\n\$\$\n+[（(]\s*(\d+[a-z]?)\s*[)）]", merge_tag, md, flags=re.S)
    if tune_rules.get("dedupe", True):
        blocks = [b.strip() for b in re.split(r"\n{2,}", md) if b.strip()]
        out: list[str] = []
        for b in blocks:
            if out and _norm(b) == _norm(out[-1]):
                continue
            if re.fullmatch(r"[（(]\s*\d+[a-z]?\s*[)）]", b) and out and "\\tag" in out[-1]:
                continue
            out.append(b)
        md = "\n\n".join(out)
    return md.strip() + "\n"


def _layout_healthy(url: str) -> bool:
    try:
        import requests

        s = requests.Session()
        s.trust_env = False
        r = s.get(url.rstrip("/") + "/health", timeout=3)
        return r.ok
    except Exception:  # noqa: BLE001
        return False


def _load_pages(input_path: Path, pages_spec: str, dpi: int):
    """返回 [(0-based 页序号, 页名, BGR ndarray), ...]。PDF 用 pdfium 按 dpi 渲染；图片直接读。"""
    suffix = input_path.suffix.lower()
    if suffix == ".pdf":
        import pypdfium2 as pdfium

        doc = pdfium.PdfDocument(str(input_path))
        n = len(doc)
        want = _parse_pages(pages_spec, n)
        out = []
        for pno in want:
            pil = doc[pno].render(scale=dpi / 72).to_pil().convert("RGB")
            bgr = cv2.cvtColor(np.array(pil), cv2.COLOR_RGB2BGR)
            out.append((pno, f"{input_path.stem}-p{pno + 1}", bgr))
        return out
    buf = np.fromfile(str(input_path), dtype=np.uint8)
    bgr = cv2.imdecode(buf, cv2.IMREAD_COLOR)
    if bgr is None:
        raise SystemExit(f"无法读取图片：{input_path}")
    return [(0, input_path.stem, bgr)]


def _parse_pages(spec: str, total: int) -> list[int]:
    spec = (spec or "").strip()
    if not spec:
        return list(range(total))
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
    return [p for p in out if 0 <= p < total]


def _default_out_dir(stem: str) -> Path:
    """未指定 --out 时在系统临时目录下创建一次性输出目录。"""
    import tempfile

    safe = re.sub(r'[<>:"/\\|?*\x00-\x1f]+', "_", stem).strip(" .")[:60] or "document"
    base = Path(tempfile.gettempdir()) / "wiki-pdf"
    base.mkdir(parents=True, exist_ok=True)
    return Path(tempfile.mkdtemp(prefix=safe + "-", dir=str(base)))


class OxrRunner:
    """本地 OXR（transformers 直推，可 ViT-CPU 混合）或 vLLM HTTP（官方 client）的识别器装配。"""

    def __init__(self, profile: dict, args, rules: dict):
        self.profile = profile
        self.args = args
        self.rules = rules
        self.engine = args.engine
        self.call_log: list[dict] = []
        self.retry_log: list[dict] = []
        self.load_s = 0.0
        self.model = None
        self.tok = None
        self.gen_lock = threading.Lock()

    # ---- 本地模型加载 + 补丁 ----
    def load_local(self):
        import torch

        import oxr_local  # noqa: F401  注册 Siglip2Navit
        import oxr.model.client as client_mod
        from oxr.model.client import ModelOutput
        from oxr.model.prompts import PROMPT_FORMULA_RECOGNITION, PROMPT_TEXT_RECOGNITION
        from oxr_local import OXR, OXRConfig

        t0 = time.perf_counter()
        cfg = OXRConfig.from_pretrained(str(MODEL_DIR))
        model = OXR.from_pretrained(str(MODEL_DIR), config=cfg, dtype=torch.bfloat16, device_map="cuda:0")
        model.eval()
        tok = model.text_tokenizer
        if getattr(tok, "chat_template", None) is None:
            tok.chat_template = (MODEL_DIR / "chat_template.jinja").read_text(encoding="utf-8")
        self.model, self.tok = model, tok
        hybrid = self.profile.get("hybrid", "none") == "vit_cpu"
        if hybrid:
            import oxr_local.modeling_oxr as mo

            model.visual_tokenizer.vit.to(device="cpu", dtype=torch.float32)

            def emb_forward(m_self, visual_tokens):
                if visual_tokens.dtype in [torch.int8, torch.int16, torch.int32, torch.int64, torch.long]:
                    return torch.nn.Embedding.forward(m_self, visual_tokens)
                return torch.matmul(visual_tokens.to(device=m_self.weight.device, dtype=m_self.weight.dtype), m_self.weight)

            mo.OXREmbedding.forward = emb_forward

            def merge_cpu(m_self, input_ids, pixel_values, grid_thws):
                placeholder_token_mask = torch.lt(input_ids, 0)
                multimodal_embeds = m_self.get_wte()(torch.masked_fill(input_ids, placeholder_token_mask, 0))
                if pixel_values is not None:
                    visual_indicator_embeds = m_self.vte(m_self.indicator_token_indices).to(
                        dtype=multimodal_embeds.dtype, device=multimodal_embeds.device
                    )
                    vt = m_self.visual_tokenizer
                    vit_out = vt.vit(pixel_values.to(dtype=torch.float32), grid_thws.to("cpu"), output_hidden_states=True, return_dict=True)
                    feat = vit_out.hidden_states[-1]
                    feat = feat.reshape(feat.shape[0] // (vt.vit.config.hidden_stride ** 2), -1)
                    head = vt.head
                    hdev = next(head.parameters()).device
                    logits = head(feat.to(device=hdev, dtype=next(head.parameters()).dtype))
                    vtoks = torch.softmax(logits, dim=-1, dtype=torch.float32).to(logits.dtype)
                    pad = torch.zeros((vtoks.shape[0], len(mo.INDICATOR_IDS)), dtype=vtoks.dtype, device=vtoks.device)
                    vtoks = torch.cat((vtoks, pad), dim=1)
                    visual_embeds = m_self.vte(vtoks).to(dtype=multimodal_embeds.dtype, device=multimodal_embeds.device)
                    for i, indicator_id in enumerate(mo.INDICATOR_IDS):
                        multimodal_embeds[input_ids == indicator_id] = visual_indicator_embeds[i]
                    multimodal_embeds[input_ids == mo.VISUAL_ATOM_ID] = visual_embeds
                return multimodal_embeds

            mo.OXR.merge_multimodal = merge_cpu

        min_px, max_px = self.profile["min_pixels"], self.profile["max_pixels"]

        def local_generate(prompt: str, image_bgr: np.ndarray, max_tokens: int | None) -> tuple[str, str]:
            from PIL import Image

            pil = Image.fromarray(cv2.cvtColor(image_bgr, cv2.COLOR_BGR2RGB))
            messages = [{"role": "user", "content": [{"type": "image", "image": pil}, {"type": "text", "text": prompt}]}]
            input_ids, pixel_values, grid_thws = model.preprocess_inputs(
                messages, min_pixels=min_px, max_pixels=max_px
            )
            cap = int(getattr(self.args, "max_new_tokens", 2048) or 2048)
            mt = min(int(max_tokens), cap) if max_tokens else cap
            if hybrid:
                ids = input_ids.to("cuda")
                px, gr = pixel_values, grid_thws
            else:
                ids = input_ids.to("cuda")
                px = pixel_values.to("cuda", dtype=torch.bfloat16)
                gr = grid_thws.to("cuda")
            with self.gen_lock, torch.inference_mode():
                out = model.generate(
                    ids, pixel_values=px, grid_thws=gr, max_new_tokens=mt, do_sample=False, eos_token_id=[151643, 151645]
                )
            ids_out = out[0].tolist()
            finish = "length" if (len(ids_out) >= mt and ids_out[-1] not in (151643, 151645)) else "stop"
            self.call_log.append({"prompt": prompt[:32], "new_tokens": len(ids_out), "finish": finish})
            return tok.decode(ids_out, skip_special_tokens=True), finish

        def compose_cjk_formula(text_out: str) -> str | None:
            t = text_out.strip()
            t = re.sub(r"\$\s*(?:\\text\{)?\\?([\u4e00-\u9fff])\\?\s*}?\s*\$", r"\1", t)
            i = t.find("$")
            if i < 0:
                return None
            prefix = t[:i]
            if "\n" in prefix:
                labels = [ln.strip() for ln in prefix.splitlines() if ln.strip()]
            else:
                toks = prefix.split()
                if len(toks) > 1 and all(len(x) == 1 and CJK.fullmatch(x) for x in toks):
                    labels = toks
                else:
                    labels = [prefix.strip()] if prefix.strip() else []
            math = t[i:].strip()
            math = re.sub(r"^\$\$?", "", math).strip()
            math = re.sub(r"\$\+\s*$", "", math).strip()
            math = re.sub(r"\$+\s*$", "", math).strip()
            num = None
            m = re.search(r"[（(]\s*(\d+[a-z]?)\s*[)）]\s*$", math)
            if m:
                num = m.group(1)
                math = math[: m.start()].strip()
            math = math.replace("$", "").strip()
            if not labels or not math or len(labels) > 6 or any(CJK.search(l) is None or len(l) > 8 for l in labels):
                return None
            if num and "\\tag" not in math:
                math = f"{math}\\tag{{{num}}}"
            lab = r"\\".join(rf"\text{{{l}}}" for l in labels)
            return rf"\begin{{gathered}}{lab}\end{{gathered}}\quad {math}"

        self._compose_cjk_formula = compose_cjk_formula

        async def local_call(client_self, prompt, image, timeout, model_options=None, max_tokens=None):
            rp = 1.0
            if model_options:
                rp = float(model_options.get("repetition_penalty", 1.0) or 1.0)
            t_start = time.perf_counter()
            text, finish = await asyncio.to_thread(local_generate, prompt, image, max_tokens)
            if self.rules.get("mixed_formula_text_prompt", True):
                raw_cjk = bool(CJK.search(re.sub(r"\\(?:text|textrm|textbf|mbox|mathrm)\{[^{}]*\}", "", text)))
                if prompt == PROMPT_FORMULA_RECOGNITION and raw_cjk:
                    alt, alt_finish = await asyncio.to_thread(local_generate, PROMPT_TEXT_RECOGNITION, image, max_tokens)
                    composed = compose_cjk_formula(alt)
                    self.retry_log.append({"orig": text[:60], "alt": alt[:80], "ok": bool(composed)})
                    if composed:
                        text, finish = composed, alt_finish
            usage = types.SimpleNamespace(prompt_tokens=0, completion_tokens=0, total_tokens=0)
            return ModelOutput(text, finish_reason=finish, usage=usage)

        client_mod.OXRModelClient._call_vision_model = local_call
        self.load_s = time.perf_counter() - t0

    # ---- 识别路由（tune 规则）----
    def install_tuned_hooks(self):
        if not self.rules.get("enabled", True):
            return
        import oxr.pipeline.orchestrator as orch
        from oxr.pipeline import recognition as rec_mod
        from oxr.pipeline.models import BlockType
        from oxr.pipeline.postprocess.formula_postprocess import postprocess_formula
        from oxr.utils.image import crop_image

        compose = getattr(self, "_compose_cjk_formula", None)

        def _compose(text_out):
            if compose is not None:
                return compose(text_out)
            # vllm 引擎时也允许用同一组合器（纯字符串逻辑）
            t = text_out.strip()
            t = re.sub(r"\$\s*(?:\\text\{)?\\?([\u4e00-\u9fff])\\?\s*}?\s*\$", r"\1", t)
            i = t.find("$")
            if i < 0:
                return None
            prefix = t[:i]
            labels = [ln.strip() for ln in prefix.splitlines() if ln.strip()] if "\n" in prefix else (
                prefix.split() if len(prefix.split()) > 1 and all(len(x) == 1 and CJK.fullmatch(x) for x in prefix.split()) else [prefix.strip()]
            )
            labels = [l for l in labels if l]
            math = t[i:].strip()
            math = re.sub(r"^\$\$?", "", math).strip()
            math = re.sub(r"\$+\s*$", "", math).strip()
            num = None
            m = re.search(r"[（(]\s*(\d+[a-z]?)\s*[)）]\s*$", math)
            if m:
                num = m.group(1)
                math = math[: m.start()].strip()
            math = math.replace("$", "").strip()
            if not labels or not math or len(labels) > 6 or any(CJK.search(l) is None or len(l) > 8 for l in labels):
                return None
            if num and "\\tag" not in math:
                math = f"{math}\\tag{{{num}}}"
            lab = r"\\".join(rf"\text{{{l}}}" for l in labels)
            return rf"\begin{{gathered}}{lab}\end{{gathered}}\quad {math}"

        orig_recognize_block = rec_mod.recognize_block

        async def tuned_recognize_block(block, page_image, sem, file_name, page_num, model_options=None, element_formats=None, table_images=None):
            if getattr(block, "_tuned_force_text", False) and block.type == BlockType.FORMULA:
                bbox = getattr(block, "_tuned_text_bbox", None) or block.bbox
                crop_img = crop_image(page_image, bbox)
                raw = await rec_mod.model_client.recognize_text(crop_img, model_options)
                composed = _compose(str(raw))
                if composed:
                    return postprocess_formula(block, composed)
            return await orig_recognize_block(block, page_image, sem, file_name, page_num, model_options, element_formats, table_images)

        rec_mod.recognize_block = tuned_recognize_block

        orig_analyze = orch.analyze_layouts

        async def tuned_analyze(images, model_options=None, **kw):
            pages_blocks = await orig_analyze(images, model_options, **kw)
            return [_tune_layout_filter(blocks, images[i], self.rules) for i, blocks in enumerate(pages_blocks)]

        orch.analyze_layouts = tuned_analyze


def _vllm_healthy(url: str) -> bool:
    try:
        import requests

        sess = requests.Session()
        sess.trust_env = False
        return sess.get(url.rstrip("/") + "/models", timeout=4).ok
    except Exception:  # noqa: BLE001
        return False


def _v2_python() -> Path:
    env_py = os.environ.get("WIKI_V2_PYTHON", "").strip()
    candidates = [Path(env_py)] if env_py else []
    candidates += [ROOT / ".venv_doc" / "Scripts" / "python.exe", ROOT / ".venv_doc" / "bin" / "python"]
    for cand in candidates:
        if cand.is_file():
            return cand
    raise SystemExit("[v2] 未找到 .venv_doc Python 环境（安装见 docs/pdf-ingest.md；可用 WIKI_V2_PYTHON 指定解释器）")


def _run_v2_stage(inp: Path, pages_spec: str, out_dir: Path, profile: dict, gpu: bool):
    """运行 RapidDoc v2（.venv_doc 子进程）→ (md_path, stats, rc)。"""
    py = _v2_python()
    md_path = out_dir / f"{inp.stem}_v2.md"
    src = inp
    tmp_pdf = None
    if inp.suffix.lower() != ".pdf":
        from PIL import Image

        img = Image.open(inp).convert("RGB")
        tmp_pdf = out_dir / f".{inp.stem}.v2tmp.pdf"
        img.save(tmp_pdf, "PDF", resolution=profile.get("dpi", 200))
        src = tmp_pdf
    cmd = [str(py), str(ROOT / "_v2" / "pdf_ingest_v2.py"), str(src), "--out", str(md_path)]
    if pages_spec:
        cmd += ["--pages", pages_spec]
    if gpu:
        cmd += ["--gpu"]
    log = out_dir / f"{inp.stem}_v2.log"
    print("[v2] 启动 RapidDoc v2：" + " ".join(cmd), flush=True)
    with open(log, "wb") as fh:
        rc = subprocess.call(cmd, stdout=fh, stderr=subprocess.STDOUT)
    if tmp_pdf is not None and tmp_pdf.exists():
        tmp_pdf.unlink()
    stats: dict = {}
    sp = md_path.with_suffix(".stats.json")
    if sp.exists():
        try:
            stats = json.loads(sp.read_text(encoding="utf-8"))
        except Exception:  # noqa: BLE001
            stats = {}
    return md_path, stats, rc


def _v2_flags(stats: dict) -> dict[int, list[str]]:
    """从 v2 stats 的每页 blocks 统计里找出需要用 OXR 精修的页（1-based 页号 → flags）。"""
    flags: dict[int, list[str]] = {}
    for pg in (stats.get("pages") or []):
        pno = int(pg.get("page", 0)) + 1
        b = pg.get("blocks") or {}
        fl = []
        if b.get("equation", 0) > 0:
            fl.append("formula")
        if b.get("table", 0) > 0:
            fl.append("table")
        if b.get("image", 0) > 0:
            fl.append("image")
        if fl:
            flags[pno] = fl
    return flags


def _split_v2_markdown(md: str):
    """按 <!-- page N ... --> 注释切分 v2 合并 md → (header, [(page_no, comment, body), ...])。"""
    pat = re.compile(r"<!-- page (\d+) · ([^>]*?) -->\n?")
    matches = list(pat.finditer(md))
    if not matches:
        return md, []
    header = md[: matches[0].start()].rstrip() + "\n"
    pages = []
    for i, m in enumerate(matches):
        body_start = m.end()
        body_end = matches[i + 1].start() if i + 1 < len(matches) else len(md)
        pages.append((int(m.group(1)), m.group(2), md[body_start:body_end].strip()))
    return header, pages


COMPLEX_RE = re.compile(r"\$\$[\s\S]*?\$\$|!\[[^\]]*\]\([^)]*\)|<table[\s\S]*?</table>", re.I)


def _complex_segments(md: str):
    segs = []
    for m in COMPLEX_RE.finditer(md):
        seg = m.group(0)
        kind = "formula" if seg.startswith("$$") else ("image" if seg.startswith("![") else "table")
        segs.append((m.start(), m.end(), kind, seg))
    return segs


def _merge_page_block_level(v2_body: str, oxr_md: str):
    """块级合并：v2 文本打底，按序用 OXR 的公式/表格/图块替换 v2 中同位置同类块。
    仅当两边复杂块数量与类型序列完全一致时生效；否则返回 None（由调用方回退到页级 OXR 整页）。"""
    a = _complex_segments(v2_body)
    b = _complex_segments(oxr_md)
    if not b or len(a) != len(b):
        return None
    if [x[2] for x in a] != [x[2] for x in b]:
        return None
    out: list[str] = []
    last = 0
    for (s1, e1, _, _), (_, _, _, seg_o) in zip(a, b):
        out.append(v2_body[last:s1])
        out.append(seg_o)
        last = e1
    out.append(v2_body[last:])
    return "".join(out)


def _api_session():
    """外部 API 会话：默认遵循环境代理（WIKI_PDF_TRUST_ENV=0 可禁用）。"""
    import requests

    sess = requests.Session()
    flag = os.environ.get("WIKI_PDF_TRUST_ENV", "1").strip().lower()
    sess.trust_env = flag not in ("0", "false", "no", "off")
    return sess


def _localize_api_images(md: str, out_dir: Path, dir_name: str) -> tuple[str, int]:
    """把 API markdown 里的远端图片 URL 下载到本地 <out>/<dir_name>/ 并改写为相对引用。"""
    import hashlib

    sess = _api_session()
    saved = 0

    def repl(m):
        nonlocal saved
        alt, url = m.group(1), m.group(2)
        try:
            r = sess.get(url, timeout=60)
            r.raise_for_status()
            ext = Path(url.split("?")[0]).suffix or ".png"
            name = hashlib.sha1(url.encode("utf-8")).hexdigest()[:16] + ext
            d = out_dir / dir_name
            d.mkdir(parents=True, exist_ok=True)
            if not (d / name).exists():
                (d / name).write_bytes(r.content)
            saved += 1
            return f"![{alt}]({dir_name}/{name})"
        except Exception:  # noqa: BLE001
            return m.group(0)

    out = re.sub(r"!\[([^\]]*)\]\((https?://[^)\s]+)\)", repl, md)
    return out, saved


def _api_endpoints(args) -> list[str]:
    return [u.strip().rstrip("/") for u in str(args.api_url).split(",") if u.strip()]


def _api_parse_page(png_bytes: bytes, endpoints: list[str], api_key: str, timeout: int = 300):
    """调官方 OXR API /parse/sync（multipart：file + api_key + output_formats + element_formats）。"""
    last = None
    for base in endpoints:
        try:
            sess = _api_session()
            r = sess.post(
                base + "/parse/sync",
                data={
                    "api_key": api_key,
                    "output_formats": ["markdown", "json"],
                    "element_formats": json.dumps({"image": "url", "formula": "latex", "table": "html", "cs": "image"}),
                },
                files={"file": ("page.png", png_bytes, "image/png")},
                timeout=timeout,
            )
            r.raise_for_status()
            d = r.json()
            if d.get("code") != 0:
                raise RuntimeError(f"code={d.get('code')} message={d.get('message')}")
            return base, d
        except Exception as exc:  # noqa: BLE001
            last = f"{base}: {type(exc).__name__}: {exc}"
    raise RuntimeError(last)


def _run_oxr_via_api(args, inp: Path, out_dir: Path, stem: str, profile: dict, rules: dict,
                     startup: dict, v2_text: str, v2_md_path, v2_flags: dict) -> int:
    """OXR 第三种使用方式：官方 API（不占本地 GPU / 不需要 D-FINE 服务）。支持 mode=oxr / hybrid。"""
    endpoints = _api_endpoints(args)
    pages_spec = args.pages if args.mode == "oxr" else ",".join(str(p) for p in sorted(v2_flags))
    pages = _load_pages(inp, pages_spec, profile["dpi"])
    entries: list[dict] = []
    total_t0 = time.perf_counter()
    for pidx, pname, bgr in pages:
        ok, buf = cv2.imencode(".png", bgr)
        png = buf.tobytes()
        t1 = time.perf_counter()
        try:
            base, d = _api_parse_page(png, endpoints, args.api_key)
        except Exception as exc:  # noqa: BLE001
            print(f"[api] page {pidx + 1} FAILED {exc}", flush=True)
            continue
        wall = time.perf_counter() - t1
        res = d["data"]["result"]
        md = (res.get("outputs") or {}).get("markdown", "")
        if rules["enabled"]:
            md = _postprocess_md(md, profile.get("header_patterns", DEFAULT_HEADER_PATTERNS), rules)
        md, n_img_local = _localize_api_images(md, out_dir, f"{stem}_api_images")
        (out_dir / f"{pname}.json").write_text(json.dumps(d, ensure_ascii=False, indent=1), encoding="utf-8")
        j = (res.get("outputs") or {}).get("json") or {}
        pages_j = j.get("pages") or [{}]
        blocks = pages_j[0].get("blocks") or []
        btypes = [b.get("type") for b in blocks]
        pm = {
            "page_index": pidx + 1, "wall_s": round(wall, 2), "chars": len(md), "block_types": btypes,
            "display_math": len(re.findall(r"\$\$", md)) // 2,
            "tables": md.count("<table"), "images": len(re.findall(r"!\[[^\]]*\]\(", md)),
            "api_endpoint": base, "processing_time_ms": d["data"]["metadata"].get("processing_time_ms"),
            "api_images_localized": n_img_local,
        }
        entries.append({"pidx": pidx, "md": md, "pm": pm, "wall": wall, "nblocks": len(btypes)})
        print(f"[api] page {pidx + 1}: {wall:.1f}s (server {pm['processing_time_ms']}ms) chars={pm['chars']} "
              f"blocks={len(btypes)} eq={pm['display_math']} tables={pm['tables']} imgs={pm['images']}", flush=True)

    if args.mode == "oxr":
        cross_note = []
        if rules["enabled"] and rules.get("strip_header", True) and len(entries) >= 2:
            _cross_page_cleanup(entries)
            cross_note = entries[0].get("cross_page_removed", [])
            for e in entries:
                pm = e["pm"]
                pm["chars"] = len(e["md"])
                pm["display_math"] = len(re.findall(r"\$\$", e["md"])) // 2
                pm["tables"] = e["md"].count("<table")
                pm["images"] = len(re.findall(r"!\[[^\]]*\]\(", e["md"]))
        doc_parts = [f"# {stem}", "",
                     f"> OXR 全量 · profile=`{args.profile}` · engine=`api` · dpi={profile['dpi']} · tune={rules['enabled']} · endpoint=`{endpoints[0]}`", ""]
        for e in entries:
            doc_parts += [f"<!-- page {e['pidx'] + 1} · {e['wall']:.1f}s · profile={args.profile} · {e['nblocks']} blocks -->", "", e["md"], ""]
        (out_dir / f"{stem}.md").write_text("\n".join(doc_parts).rstrip() + "\n", encoding="utf-8")
        meta = {"input": str(inp), "mode": "oxr", "engine": "api", "profile": args.profile, "startup": startup,
                "params": profile, "rules": rules, "wall_total_s": round(time.perf_counter() - total_t0, 1),
                "cross_page_removed": cross_note, "pages": [e["pm"] for e in entries]}
        (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
        print(json.dumps({"mode": "oxr", "engine": "api", "wall_total_s": meta["wall_total_s"]}, ensure_ascii=False))
        return 0

    # hybrid：v2 底稿 + API 精修页
    oxr_by_page = {e["pidx"] + 1: e for e in entries}
    header, v2_pages = _split_v2_markdown(v2_text)
    used = sorted(oxr_by_page)
    parts = [header.rstrip(), "", f"> 混合模式 hybrid：v2 全量打底 + OXR(官方API) 精修页 {used}（profile=`{args.profile}`）", ""]
    page_sources = []
    for pno, comment, body in v2_pages:
        if pno in oxr_by_page:
            e = oxr_by_page[pno]
            merged = _merge_page_block_level(body, e["md"]) if getattr(args, "hybrid_level", "block") == "block" else None
            if merged is not None:
                parts += [f"<!-- page {pno} · source=hybrid-block（v2 文本 + OXR-API 公式/表格/图块） · {e['wall']:.1f}s · {e['nblocks']} OXR blocks -->", "", merged.strip(), ""]
                page_sources.append({"page": pno, "source": "hybrid-block", "v2_flags": v2_flags.get(pno, []), "wall_s": e["pm"]["wall_s"]})
            else:
                parts += [f"<!-- page {pno} · source=oxr-api · {e['wall']:.1f}s · {e['nblocks']} blocks -->", "", e["md"], ""]
                page_sources.append({"page": pno, "source": "oxr_api", "v2_flags": v2_flags.get(pno, []), "wall_s": e["pm"]["wall_s"]})
        else:
            parts += [f"<!-- page {pno} · source=v2 · {comment} -->", "", body, ""]
            page_sources.append({"page": pno, "source": "v2"})
    (out_dir / f"{stem}.md").write_text("\n".join(parts).rstrip() + "\n", encoding="utf-8")
    meta = {"input": str(inp), "mode": "hybrid", "engine": "api", "profile": args.profile, "startup": startup,
            "params": profile, "rules": rules, "wall_total_s": round(time.perf_counter() - total_t0, 1),
            "v2_md": str(v2_md_path), "page_sources": page_sources, "oxr_pages": [e["pm"] for e in entries]}
    (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
    print(f"[hybrid/api] 完成：OXR(API) 精修页 {used} → {out_dir / (stem + '.md')}", flush=True)
    return 0


def _recommend_print() -> None:
    """显存有限机器的最佳搭配推荐（功能入口：--recommend）。"""
    lines = ["=" * 78, "[显存/硬件检测与最佳搭配推荐]"]
    has = False
    fg = None
    try:
        import torch

        has = torch.cuda.is_available()
        if has:
            free, total = torch.cuda.mem_get_info()
            fg = free / 1e9
            lines.append(f"GPU: {torch.cuda.get_device_name(0)} 总显存 {total / 1e9:.1f}GB，空闲 {fg:.1f}GB")
        else:
            lines.append("GPU: 不可用（CUDA 未检测到）")
    except Exception as exc:  # noqa: BLE001
        lines.append(f"GPU: 不可用（未安装或无法加载 torch：{type(exc).__name__}）")
    try:
        import psutil

        vm = psutil.virtual_memory()
        lines.append(f"内存: 总 {vm.total / 1e9:.1f}GB，可用 {vm.available / 1e9:.1f}GB（cpu_gpu 混合需 ≥16GB 更稳）")
    except Exception:  # noqa: BLE001
        pass
    lines.append(f"D-FINE layout(127.0.0.1:18081): {'healthy ✓' if _layout_healthy('http://127.0.0.1:18081') else '未启动（local 引擎需先启动，见 docs/pdf-ingest.md）'}")
    if has and fg is not None:
        if fg >= 4.8:
            tier = "充裕档（空闲 ≥4.8GB）"
            rec = "--engine local --load full --profile math_book  # 论文/讲义用 paper，扫描书用 book_scan"
            mem = "OXR 峰值驱动级 ≈3.9GB（0.92MP 图像预算）+ D-FINE ≈0.5GB；实测 8GB 卡 ~17–40s/页"
        elif fg >= 3.2:
            tier = "紧张档（空闲 3.2–4.8GB）"
            rec = "--engine local --load cpu_gpu --profile math_book --max-new-tokens 1536   # 或 --preset low_vram"
            mem = "OXR 峰值 torch 分配 ≈2.4GB（ViT 放 CPU，LLM/投影头留 GPU），耗时 ≈1.7×；可与 D-FINE(≈0.5GB) 同卡"
        elif fg >= 2.6:
            tier = "很紧张档（空闲 2.6–3.2GB）"
            rec = "--engine local --load cpu_gpu --max-pixels 802816 --max-new-tokens 1536（D-FINE 改 DFINE_DEVICE=cpu 或另卡）；否则 --engine api"
            mem = "OXR ≈2.4GB；D-FINE 若同卡约 +0.5GB 会挤，建议移走或改用官方 API"
        else:
            tier = "不足档（空闲 <2.6GB）"
            rec = "--engine api（官方 API，不占本地 GPU；免费镜像 free-oxr.somark.ai/.cn，api_key=dummy）"
            mem = "本地 full/cpu_gpu 都放不下；纯文字/表格少的文档也可 --mode v2（RapidDoc，内存/显存需求另计）"
    else:
        tier = "无 GPU"
        rec = "--engine api（官方 API）；或 --mode v2 / --mode hybrid --engine api（v2 阶段不加 --gpu 走 CPU）"
        mem = "本地 OXR 需 NVIDIA CUDA GPU"
    lines += [
        f"推荐档位: {tier}",
        f"推荐搭配: {rec}",
        f"显存账:   {mem}",
        "",
        "命令模板（先启动 D-FINE layout 服务；详见 docs/pdf-ingest.md）：",
        "  python scripts/pdf/oxr_pipeline.py <input.pdf|.png> --profile math_book --mode oxr --load auto",
        "  python scripts/pdf/oxr_pipeline.py <input.pdf> --profile book_scan --mode hybrid --engine local --load auto --gpu",
        "  python scripts/pdf/oxr_pipeline.py <input.pdf> --profile paper --mode oxr --engine api",
        "说明：--load auto 会按空闲显存自动在 full / cpu_gpu 间选择并在启动横幅中【显示】；不做任何自动退回（不足会直接报错）。",
        "=" * 78,
    ]
    print("\n".join(lines), flush=True)


def _detect_startup(args, profile: dict, need_oxr: bool) -> dict:
    """自动识别环境并【显示】启动计划；不做自动退回（不可用直接报错）。"""
    info: dict = {"mode": args.mode, "engine": args.engine, "profile": args.profile}
    cuda_ok = False
    try:
        import torch

        cuda_ok = torch.cuda.is_available()
        if cuda_ok:
            free, total = torch.cuda.mem_get_info()
            info.update(gpu=torch.cuda.get_device_name(0), gpu_free_gb=round(free / 1e9, 2), gpu_total_gb=round(total / 1e9, 2))
    except Exception:  # noqa: BLE001
        pass
    if not info.get("gpu"):
        info.update(gpu=None, gpu_free_gb=None, gpu_total_gb=None)

    if need_oxr:
        if args.engine == "api":
            eps = _api_endpoints(args)
            try:
                sess = _api_session()
                sess.get(eps[0], timeout=6)
            except Exception as exc:  # noqa: BLE001
                raise SystemExit(f"[启动检查] 官方 API {eps[0]} 不可达（{type(exc).__name__}）：无法启动 OXR engine=api")
            info.update(load="api", api_endpoints=eps, api_key=args.api_key, api_ok=True)
        elif args.engine == "local":
            if not cuda_ok:
                raise SystemExit("[启动检查] 无可用 CUDA GPU：无法启动 OXR（不会自动退回；如只跑 v2 请显式 --mode v2）")
            if args.load == "auto":
                free_gb = info["gpu_free_gb"]
                if free_gb >= 4.8:
                    load = "full"
                elif free_gb >= 2.6:
                    load = "cpu_gpu"
                else:
                    raise SystemExit(f"[启动检查] GPU 空闲显存仅 {free_gb}GB（<2.6GB），full/cpu_gpu 均无法容纳 OXR；请释放显存或显式 --mode v2")
            else:
                load = args.load
            info["load"] = load
            if load == "cpu_gpu":
                profile["hybrid"] = "vit_cpu"
                if args.max_pixels is None:
                    profile["max_pixels"] = min(int(profile["max_pixels"]), 896 * 896)
            else:
                profile["hybrid"] = "none"
            if not _layout_healthy(args.layout_url):
                raise SystemExit(f"[启动检查] D-FINE layout 服务 {args.layout_url} 未就绪：无法启动 OXR（不会自动退回 v2；请先起服务，或显式 --mode v2 / --engine vllm）")
            info.update(layout_url=args.layout_url, layout_ok=True)
        else:
            if not _vllm_healthy(args.vllm_url):
                raise SystemExit(f"[启动检查] vLLM 服务 {args.vllm_url} 不可达（不会自动退回 local/v2）")
            info.update(load="vllm_remote", vllm_url=args.vllm_url, vllm_ok=True)

    print("=" * 78)
    print(f"[启动检查] 方向(mode)={args.mode} · 场景(profile)={args.profile}（{profile.get('desc', '')}）")
    if info.get("gpu"):
        print(f"[启动检查] GPU: {info['gpu']} 总显存 {info['gpu_total_gb']}GB / 空闲 {info['gpu_free_gb']}GB")
    if need_oxr and args.engine == "local":
        desc = {"full": "显存全量加载（模型所有层常驻 GPU）",
                "cpu_gpu": "CPU+GPU 混合推理（ViT 视觉编码器放 CPU 内存，LLM/投影头留 GPU）"}[info["load"]]
        print(f"[启动检查] OXR 加载方式: {info['load']} — {desc}")
        print(f"[启动检查] 参数: dpi={profile['dpi']} max_pixels={profile['max_pixels']} keep_header_footer={profile.get('keep_header_footer')} "
              f"tune={profile.get('tune')} hybrid={profile.get('hybrid')}")
        print(f"[启动检查] D-FINE layout: {args.layout_url} healthy ✓")
    if need_oxr and args.engine == "vllm":
        print(f"[启动检查] OXR 引擎: vllm（远端 {args.vllm_url}）可达 ✓")
    if need_oxr and args.engine == "api":
        print(f"[启动检查] OXR 使用方式: api — 官方 API（{ ' , '.join(info.get('api_endpoints', [])) }；api_key={args.api_key}）✓（不占本地 GPU/无需 layout 服务）")
        print("[启动检查] 提示：免费 API 线上数据会被用于模型迭代，敏感文档请用 --engine local / vllm")
    print("=" * 78, flush=True)
    return info


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="OXR 统一摄入试验脚本（分场景 profile；oxr 全量 / hybrid 混合）")
    ap.add_argument("input", nargs="?", default=None, help="PDF 或页面图片（配合 --recommend 可省略）")
    ap.add_argument("--out", default=None, help="输出目录（md / images / per-page json / meta）；缺省在系统临时目录下创建一次性目录")
    ap.add_argument("--mode", choices=["oxr", "hybrid", "v2"], default="oxr", help="oxr=全量 OXR；hybrid=v2 全量+OXR 精修复杂页；v2=只用 v2")
    ap.add_argument("--profile", choices=list(PROFILES) + ["auto"], default="auto")
    ap.add_argument("--load", choices=["auto", "full", "cpu_gpu"], default="auto", help="local 引擎加载方式；auto 按空闲显存自动识别并显示")
    ap.add_argument("--pages", default="", help="PDF 页码（1-based，如 3 或 3-5,8）")
    ap.add_argument("--dpi", type=int, default=None, help="PDF 渲染 DPI（默认 profile.dpi）")
    ap.add_argument("--max-pixels", type=int, default=None)
    ap.add_argument("--min-pixels", type=int, default=None)
    ap.add_argument("--keep-header-footer", action="store_true", default=None)
    ap.add_argument("--no-tune", action="store_true")
    ap.add_argument("--engine", choices=["local", "vllm", "api"], default="local",
                    help="local=本地 transformers（load 选 full/cpu_gpu 或 auto）；vllm=官方 vLLM HTTP；api=官方 API")
    ap.add_argument("--vllm-url", default="http://127.0.0.1:8080/v1")
    ap.add_argument("--api-url", default="https://free-oxr.somark.ai/api/v1,https://free-oxr.somark.cn/api/v1",
                    help="官方 API base URL（逗号分隔可配免费镜像）；正式 SoMark API 换成 https://somark.ai/api/v1")
    ap.add_argument("--api-key", default="dummy", help="免费 API 用 dummy；正式 API 用 sk-***")
    ap.add_argument("--hybrid-level", choices=["block", "page"], default="block",
                    help="hybrid 时复杂页融合粒度：block=v2 文本+OXR 公式/表/图块（默认，对不齐回退页级）；page=整页替换为 OXR")
    ap.add_argument("--layout-score", type=float, default=None, help="D-FINE 版面分数阈值（默认 0.5，经 OXR__LAYOUT_ANALYZE_MODEL__SCORE_THRESHOLD 注入）")
    ap.add_argument("--layout-nms", type=float, default=None, help="D-FINE NMS IoU 阈值（默认 0.6）")
    ap.add_argument("--overlap-threshold", type=float, default=None, help="tuned 规则：Text/Formula 重叠丢弃阈值（默认 0.5）")
    ap.add_argument("--max-new-tokens", type=int, default=2048, help="单块生成 token 上限（默认 2048；防扫描密排页病态长输出反复重试）")
    ap.add_argument("--recommend", action="store_true", help="检测硬件并输出显存有限机器的最佳搭配（不跑推理）")
    ap.add_argument("--preset", choices=["low_vram"], default=None, help="快捷预设：low_vram = cpu_gpu + max_pixels 802816 + max_new_tokens 1536")
    ap.add_argument("--layout-url", default="http://127.0.0.1:18081")
    ap.add_argument("--gpu", action="store_true", help="v2 阶段启用 GPU（hybrid/v2 模式）")
    args = ap.parse_args(argv)
    if args.recommend or not args.input:
        _recommend_print()
        return 0
    if args.preset == "low_vram":
        args.load = "cpu_gpu"
        if args.max_pixels is None:
            args.max_pixels = 896 * 896
        args.max_new_tokens = min(args.max_new_tokens, 1536)
        print("[启动检查] preset=low_vram → load=cpu_gpu, max_pixels=802816, max_new_tokens<=1536", flush=True)

    if args.profile == "auto":
        args.profile = "math_book"
        print("[启动检查] profile=auto → math_book（0.92MP + tuned；通用默认，可按场景选 paper/math_book/book_scan）", flush=True)
    profile = dict(PROFILES[args.profile])
    profile["tune"] = (not args.no_tune) and profile.get("tune", True)
    if args.dpi is not None:
        profile["dpi"] = args.dpi
    if args.max_pixels is not None:
        profile["max_pixels"] = args.max_pixels
    if args.min_pixels is not None:
        profile["min_pixels"] = args.min_pixels
    if args.keep_header_footer is not None:
        profile["keep_header_footer"] = True

    inp = Path(args.input).resolve()
    if args.out:
        out_dir = Path(args.out).resolve()
        out_dir.mkdir(parents=True, exist_ok=True)
    else:
        out_dir = _default_out_dir(inp.stem)
        print(f"[输出] 未指定 --out：中间产物写入临时目录 {out_dir}（整理完成后可删除）", flush=True)
    stem = inp.stem

    # ---------- 方向 2/3：v2 / hybrid 的 v2 阶段 ----------
    v2_md_path = None
    v2_stats: dict = {}
    v2_flags: dict[int, list[str]] = {}
    if args.mode in ("v2", "hybrid"):
        print(f"[启动检查] 方向(mode)={args.mode}：先跑 RapidDoc v2 全量打底", flush=True)
        v2_md_path, v2_stats, v2_rc = _run_v2_stage(inp, args.pages, out_dir, profile, args.gpu)
        if v2_rc != 0 or not v2_md_path.exists():
            raise SystemExit(f"[v2] 失败 rc={v2_rc}，见 {out_dir / (inp.stem + '_v2.log')}")
        v2_text = v2_md_path.read_text(encoding="utf-8")
        if args.mode == "v2":
            (out_dir / f"{stem}.md").write_text(v2_text, encoding="utf-8")
            meta = {"input": str(inp), "mode": "v2", "profile": args.profile, "v2_md": str(v2_md_path), "v2_stats": v2_stats}
            (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
            print(f"[v2] 完成 → {out_dir / (stem + '.md')}", flush=True)
            return 0
        v2_flags = _v2_flags(v2_stats)
        if not v2_flags:
            (out_dir / f"{stem}.md").write_text(v2_text, encoding="utf-8")
            meta = {"input": str(inp), "mode": "hybrid", "profile": args.profile, "note": "v2 全量页均无 公式/表格/图片 块，无 OXR 精修页", "v2_stats": v2_stats}
            (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
            print("[hybrid] v2 各页均无公式/表格/图片块，无需 OXR 精修；已直接写出 v2 结果", flush=True)
            return 0

    # ---------- 启动检查（显示；不自动退回） ----------
    startup = _detect_startup(args, profile, need_oxr=True)
    engine = args.engine
    rules = {"enabled": profile.get("tune", True), "deoverlap": True, "mixed_formula_text_prompt": True,
             "strip_header": True, "merge_tags": True, "dedupe": True,
             "overlap_threshold": (args.overlap_threshold if args.overlap_threshold is not None else 0.5)}
    if engine == "api":
        return _run_oxr_via_api(args, inp, out_dir, stem, profile, rules, startup,
                                (v2_text if args.mode == "hybrid" else ""), v2_md_path, v2_flags)
    images_dir_name = f"{stem}_images" if args.mode == "oxr" else f"{stem}_oxr_images"

    os.environ["OXR__LAYOUT_ANALYZE_MODEL__URL"] = args.layout_url
    if args.layout_score is not None:
        os.environ["OXR__LAYOUT_ANALYZE_MODEL__SCORE_THRESHOLD"] = str(args.layout_score)
    if args.layout_nms is not None:
        os.environ["OXR__LAYOUT_ANALYZE_MODEL__NMS_IOU_THRESHOLD"] = str(args.layout_nms)
    os.environ["OXR__OXR_MODEL__MAX_CONCURRENCY"] = "1"
    if engine == "local":
        os.environ["OXR__OXR_MODEL__URL"] = "http://127.0.0.1:9/v1"
    else:
        os.environ["OXR__OXR_MODEL__URL"] = args.vllm_url
        os.environ.setdefault("OXR__OXR_MODEL__MAX_TOKENS", str(args.max_new_tokens))
    os.environ["OXR__PIPELINE__IMAGE_OUTPUT_DIR"] = str(out_dir / "_imgs")

    import torch

    import oxr.pipeline.orchestrator as orch
    from oxr.config.settings import settings

    settings.debug = True
    runner = OxrRunner(profile, argparse.Namespace(**{**vars(args), "engine": engine}), rules)
    if engine == "local":
        runner.load_local()
        print(f"[OXR] local 模型加载完成 {runner.load_s:.1f}s hybrid={profile.get('hybrid')}", flush=True)
    else:
        print(f"[OXR] 使用远端 vLLM {args.vllm_url}（不加载本地模型）", flush=True)
    runner.install_tuned_hooks()

    pages_spec = args.pages if args.mode == "oxr" else ",".join(str(p) for p in sorted(v2_flags))
    pages = _load_pages(inp, pages_spec, profile["dpi"])
    page_entries: list[dict] = []
    total_t0 = time.perf_counter()
    for pidx, pname, bgr in pages:
        runner.call_log.clear()
        runner.retry_log.clear()
        torch.cuda.reset_peak_memory_stats()
        t1 = time.perf_counter()
        try:
            result = asyncio.run(
                orch.process_decoded_document(
                    [bgr], pname, ["markdown", "json"],
                    keep_header_footer=bool(profile.get("keep_header_footer")),
                    element_formats={"image": "url", "formula": "latex", "table": "html", "cs": "image"},
                    asset_dir=out_dir / images_dir_name, asset_url_prefix=images_dir_name,
                )
            )
        except Exception as exc:  # noqa: BLE001
            import traceback

            traceback.print_exc()
            print(f"page {pidx + 1}: FAILED {exc}", flush=True)
            continue
        wall = time.perf_counter() - t1
        md = result["outputs"]["markdown"]
        if rules["enabled"]:
            md = _postprocess_md(md, profile.get("header_patterns", DEFAULT_HEADER_PATTERNS), rules)
        (out_dir / f"{pname}.json").write_text(json.dumps(result, ensure_ascii=False, indent=1), encoding="utf-8")
        blocks = result["outputs"]["json"]["pages"][0]["blocks"]
        btypes = [b.get("type") for b in blocks]
        pm = {
            "page_index": pidx + 1, "wall_s": round(wall, 2), "chars": len(md),
            "block_types": btypes,
            "display_math": len(re.findall(r"\$\$", md)) // 2,
            "tables": md.count("<table"), "images": len(re.findall(r"!\[[^\]]*\]\(", md)),
            "gen_calls": len(runner.call_log), "gen_new_tokens": sum(c["new_tokens"] for c in runner.call_log),
            "gen_length_hits": sum(1 for c in runner.call_log if c["finish"] == "length"),
            "formula_prompt_retries": len(runner.retry_log),
            "peak_vram_gb": round(torch.cuda.max_memory_allocated() / 1e9, 2) if engine == "local" else None,
            "debug_timing": result["metadata"].get("debug_timing"),
        }
        page_entries.append({"pidx": pidx, "md": md, "pm": pm, "wall": wall, "nblocks": len(btypes)})
        print(f"[OXR] page {pidx + 1}: {wall:.1f}s chars={pm['chars']} blocks={len(btypes)} eq={pm['display_math']} "
              f"tables={pm['tables']} imgs={pm['images']} calls={pm['gen_calls']} peak={pm['peak_vram_gb']}GB", flush=True)

    cross_note = []
    if args.mode == "oxr" and rules["enabled"] and rules.get("strip_header", True) and len(page_entries) >= 2:
        _cross_page_cleanup(page_entries)
        cross_note = page_entries[0].get("cross_page_removed", [])
        for e in page_entries:
            pm = e["pm"]
            pm["chars"] = len(e["md"])
            pm["display_math"] = len(re.findall(r"\$\$", e["md"])) // 2
            pm["tables"] = e["md"].count("<table")
            pm["images"] = len(re.findall(r"!\[[^\]]*\]\(", e["md"]))

    if args.mode == "oxr":
        doc_parts = [f"# {stem}", "",
                     f"> OXR 全量 · profile=`{args.profile}` · engine=`{engine}` · load=`{startup.get('load')}` · dpi={profile['dpi']} · "
                     f"max_pixels={profile['max_pixels']} · hybrid={profile.get('hybrid')} · tune={rules['enabled']}", ""]
        for e in page_entries:
            doc_parts += [f"<!-- page {e['pidx'] + 1} · {e['wall']:.1f}s · profile={args.profile} · {e['nblocks']} blocks -->", "", e["md"], ""]
        (out_dir / f"{stem}.md").write_text("\n".join(doc_parts).rstrip() + "\n", encoding="utf-8")
        meta = {"input": str(inp), "mode": "oxr", "profile": args.profile, "engine": engine, "startup": startup,
                "params": profile, "rules": rules, "model_load_s": round(runner.load_s, 1),
                "wall_total_s": round(time.perf_counter() - total_t0, 1), "cross_page_removed": cross_note,
                "pages": [e["pm"] for e in page_entries]}
        (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
        print(json.dumps({k: meta[k] for k in ("mode", "profile", "engine", "wall_total_s")} | {"load": startup.get("load")}, ensure_ascii=False))
        return 0

    # ---------- hybrid：合并 v2 底稿 + OXR 精修页 ----------
    oxr_by_page = {e["pidx"] + 1: e for e in page_entries}
    header, v2_pages = _split_v2_markdown(v2_text)
    used_oxr = sorted(p for p in oxr_by_page)
    parts = [header.rstrip(), "",
             f"> 混合模式 hybrid：v2 全量打底 + OXR 精修页 {used_oxr}（profile=`{args.profile}` engine=`{engine}` load=`{startup.get('load')}`）", ""]
    page_sources = []
    for pno, comment, body in v2_pages:
        if pno in oxr_by_page:
            e = oxr_by_page[pno]
            merged = _merge_page_block_level(body, e["md"]) if getattr(args, "hybrid_level", "block") == "block" else None
            if merged is not None:
                parts += [f"<!-- page {pno} · source=hybrid-block（v2 文本 + OXR 公式/表格/图块） · {e['wall']:.1f}s · {e['nblocks']} OXR blocks -->", "", merged.strip(), ""]
                page_sources.append({"page": pno, "source": "hybrid-block", "v2_flags": v2_flags.get(pno, []), "wall_s": e["pm"]["wall_s"]})
            else:
                parts += [f"<!-- page {pno} · source=oxr · {e['wall']:.1f}s · profile={args.profile} · {e['nblocks']} blocks -->", "", e["md"], ""]
                page_sources.append({"page": pno, "source": "oxr", "v2_flags": v2_flags.get(pno, []), "wall_s": e["pm"]["wall_s"]})
        else:
            parts += [f"<!-- page {pno} · source=v2 · {comment} -->", "", body, ""]
            page_sources.append({"page": pno, "source": "v2"})
    (out_dir / f"{stem}.md").write_text("\n".join(parts).rstrip() + "\n", encoding="utf-8")
    meta = {"input": str(inp), "mode": "hybrid", "profile": args.profile, "engine": engine, "startup": startup,
            "params": profile, "rules": rules, "model_load_s": round(runner.load_s, 1),
            "wall_total_s": round(time.perf_counter() - total_t0, 1), "v2_md": str(v2_md_path),
            "v2_flags": {str(k): v for k, v in v2_flags.items()},
            "page_sources": page_sources, "oxr_pages": [e["pm"] for e in page_entries]}
    (out_dir / "meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1), encoding="utf-8")
    print(f"[hybrid] 完成：OXR 精修页 {used_oxr}，其余 {len([p for p in page_sources if p['source'] == 'v2'])} 页来自 v2 → {out_dir / (stem + '.md')}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
