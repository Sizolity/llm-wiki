# PDF 提取与识别工具（OXR 工具包）

> 状态：已从 `oxr_toolkit` 完整移植并收拢到 `scripts/pdf/`（唯一入口 `scripts/pdf/oxr_pipeline.py`，v2 内部实现位于 `scripts/pdf/_v2/`）。目标：把 PDF 或单页图片提取为 Markdown，供 Agent 整理成 `wiki/` 页面；所有脚本只读输入文件。

## 1. 工具组成

| 路径 | 作用 | 说明 |
|---|---|---|
| `scripts/pdf/oxr_pipeline.py` | **唯一入口**：方向 `--mode` × 引擎 `--engine` × 场景 `--profile`，含规则级后处理、混合模式与 API 图片本地化 | 用 `scripts/pdf/.venv_oxr` 运行；`--mode hybrid/v2` 会自动调用 `scripts/pdf/.venv_doc` 中的内部脚本 |
| `scripts/pdf/_v2/pdf_ingest_v2.py` | RapidDoc v2 内部实现：正文、公式 LaTeX、表格 HTML、插图整图裁切、公式异常回退截图 | 由入口自动调用，不作为独立入口；单独运行仅用于调试 |
| `scripts/pdf/_v2/gpu_env.py` | 为 onnxruntime 注册 venv 内 pip 安装的 CUDA 13 / cuDNN DLL 目录 | 由 `--gpu` 自动调用 |
| `scripts/pdf/oxr_src/` | 官方 SoMarkAI/OXR 仓库代码拷贝 + D-FINE 版面服务（含 `LICENSE` / `NOTICE`） | 见下方说明；服务入口为 `oxr_src/services/layout_analyze` |
| `scripts/pdf/oxr_local/` | OXR 模型本地加载封装（来自模型仓库，含 `LICENSE`） | 见下方说明 |
| `scripts/pdf/tools/start_layout.ps1` / `.sh` | 启动本地 D-FINE 版面服务（端口 `18081`） | local 引擎的前置服务 |

原 `pdf-ocr-poc/` 中的实验/评测脚本（`bench*.py`、`oxr_*_eval.py`、`oxr_compare.py`、`unified_*.py`、`make_showcase*.py`、`scan_inventory.py`、旧版 `pdf_ingest.py`）只服务于当时的测试记录，不是运行时依赖，未移植。

### 1.1 `oxr_src/` 与 `oxr_local/` 的区别

两者都是第三方上游代码，不是本项目的业务代码，但来源与职责不同：

| 目录 | 来源 | 职责 | 谁使用 |
|---|---|---|---|
| `oxr_src/` | 官方 SoMarkAI/OXR 仓库拷贝 | OXR 管线与版面服务：`oxr` 包（模型客户端、版面客户端、prompt、orchestrator、识别与后处理）及 `services/layout_analyze`（D-FINE 版面分析服务） | 入口脚本把 `oxr_src/` 加入 `sys.path`；local/vllm/API 模式都使用；`tools/start_layout.*` 启动其中的版面服务 |
| `oxr_local/` | OXR-1.0 模型仓库自带的 transformers 自定义实现 | 模型结构与权重加载：`configuration_oxr.py`、`modeling_oxr.py`、`__init__.py`，提供 `OXRConfig`、`OXR` 等类 | 仅 `--engine local` 加载 `models/OXR-1.0` 权重时使用；API、vllm 与 v2 阶段不依赖它 |

`oxr_src` 管“怎么跑管线和服务”，`oxr_local` 管“模型是什么结构、怎么加载权重”。两者更新来源与替换边界不同，因此保留两个目录，但统一收在 `scripts/pdf/` 工具包内，仓库顶层不再单独放置。

## 2. 目录与环境

工具包与本地环境全部位于 `scripts/pdf/` 下：

```text
scripts/
├── init.py / wiki_check.py / wiki_views.py
└── pdf/
    ├── oxr_pipeline.py        # 唯一入口
    ├── _v2/
    │   ├── pdf_ingest_v2.py   # RapidDoc v2 内部实现
    │   └── gpu_env.py         # CUDA DLL 目录注册
    ├── oxr_src/               # OXR 官方管线与 D-FINE 版面服务代码
    ├── oxr_local/             # OXR 模型本地加载封装
    ├── tools/                 # 启动 D-FINE layout 服务的脚本
    ├── models/OXR-1.0/        # 模型权重（约 3.2 GB，本地目录，不入库）
    ├── .venv_oxr/             # Python 3.12 环境：入口运行环境（本地，不入库）
    └── .venv_doc/             # Python 3.12 环境：仅 hybrid / v2 模式需要（本地，不入库）
```

`scripts/pdf/.venv*/` 与 `scripts/pdf/models/` 已写入 `.gitignore`，换机器或新克隆后按以下步骤恢复。提取中间产物默认写入系统临时目录（见 §5），不在仓库内保留固定输出目录。只用 `--mode oxr`（local 引擎或 API）时不需要 `.venv_doc`；只用 `--engine api` 或 `--mode v2` 时不需要 `.venv_oxr` 中的 torch。

### 2.1 模型权重（约 3.2 GB）

```bash
modelscope download SoMark/OXR-1.0 --local_dir scripts/pdf/models/OXR-1.0
```

或从 ModelScope / Hugging Face 镜像 `https://hf-mirror.com/SoMarkAI/OXR-1.0` 下载全部文件到 `scripts/pdf/models/OXR-1.0`。至少包含 `model.safetensors`（3.07 GB）、`config.json`、`configuration_oxr.py`、`modeling_oxr.py`、`tokenizer*.json`、`vocab.json`、`merges.txt`、`chat_template.jinja`、`preprocessor_config.json`、`generation_config.json`、`layout_analysis/last.pth`（78.8 MB）与 `layout_analysis/metadata.json`。

### 2.2 `.venv_oxr`（Python 3.12，入口运行环境）

```bash
python -m venv scripts/pdf/.venv_oxr
scripts/pdf/.venv_oxr/Scripts/python.exe -m pip install -i https://pypi.tuna.tsinghua.edu.cn/simple \
  torch==2.11.0 torchvision==0.26.0 --index-url https://download.pytorch.org/whl/cu130 --extra-index-url https://pypi.tuna.tsinghua.edu.cn/simple
scripts/pdf/.venv_oxr/Scripts/python.exe -m pip install -i https://pypi.tuna.tsinghua.edu.cn/simple \
  transformers==5.13.1 accelerate opencv-python-headless fastapi uvicorn python-multipart openai pydantic-settings pyyaml httpx typer requests sopdf pypdfium2 pillow
```

Linux/macOS 将 `Scripts/python.exe` 换为 `bin/python`。无 NVIDIA GPU 时可不安装 torch；`--engine api` 或 `--mode v2` 不需要 CUDA GPU。

### 2.3 `.venv_doc`（Python 3.12，仅 hybrid / v2 模式需要）

```bash
python -m venv scripts/pdf/.venv_doc
scripts/pdf/.venv_doc/Scripts/python.exe -m pip install -i https://pypi.tuna.tsinghua.edu.cn/simple \
  rapid-doc==0.9.13 "tokenizers<1.0" onnxruntime-gpu==1.32.0 pymupdf
# 实测还需 pip 安装 CUDA 运行库（GPU 模式用）：
#   nvidia-cublas==13.11.0.59 nvidia-cudnn-cu13==9.29.0.40 nvidia-cuda-runtime==13.5.76 nvidia-cuda-nvrtc==13.5.79
#   nvidia-cublas-cu12==12.9.2.10 nvidia-cudnn-cu12==9.29.0.40 nvidia-cuda-runtime-cu12==12.9.79 nvidia-cuda-nvrtc-cu12==12.9.86
```

RapidDoc 模型首次使用时从 ModelScope 自动下载到 `site-packages/rapid_doc/.../models/`，之后可离线运行。`--gpu` 会自动设置 `RAPID_DOC_DEVICE_MODE=cuda`。若 `.venv_doc` 不在默认位置，可通过环境变量 `WIKI_V2_PYTHON` 指定其 Python 解释器路径。

### 2.4 验证环境

```bash
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py --recommend
```

该命令检测 GPU 型号/总显存/空闲、内存、layout 服务是否在线，并给出推荐档位与命令模板，不执行推理。

## 3. 场景与路线

### 3.1 场景 `--profile`

不同文档类型由 profile 预设 DPI、图像像素预算、页眉页脚策略与 tuned 规则：

| profile | 适用文档 | 关键差异 |
|---|---|---|
| `paper` | 论文（英文/中文，原生为主） | 0.92 MP 图像预算，页眉剥离 |
| `math_book` | 数学书、教材（公式密集，原生或扫描） | 0.92 MP，tuned 规则；`auto` 等价于 `math_book` |
| `book_scan` | 扫描中文书、一般文字书 | 0.92 MP，页眉剥离 |
| `notes_thesis` | 讲义、学位论文、数学笔记（定理-证明密集） | 0.92 MP，页眉页脚过滤 |
| `exam_paper` | 试卷、习题、解答（公式密集，常为扫描件） | 0.92 MP，tuned |
| `code_tech` | 技术书、代码文档 | 0.92 MP，保留代码围栏 |
| `form_single` | 合同、表单、票据、简历等单页文档 | 220 DPI，保留页眉页脚与标题（模板，尚无真实样本验证） |
| `default` | 2.4 MP 对照基线 | 仅用于对照，不建议常规使用 |

### 3.2 方向 `--mode`

- `oxr`（默认）：每页都走 OXR 管线（D-FINE 版面 → OXR 识别/阅读顺序 → 后处理），适合公式、表格、图示密集的论文/教材/讲义/试卷。
- `hybrid`：先用 RapidDoc v2 全量打底，仅对 v2 标记含公式/表格/图片的页用 OXR 精修；`--hybrid-level block`（默认）按公式/表格/图块原位替换，对不齐时回退为整页 OXR；`page` 为整页替换。适合文字为主、少量复杂页的扫描书或混合文档。
- `v2`：只用 RapidDoc v2；适合只需 RapidDoc 结构增强、不想依赖 OXR 的场景，需要 `.venv_doc`。

### 3.3 引擎 `--engine`

- `local`（入口 `--engine` 的默认值）：本地 transformers 直接推理。需要 CUDA GPU 与 D-FINE layout 服务；`--load auto` 按空闲显存选择 `full`（≥4.8 GB）或 `cpu_gpu`（2.6–4.8 GB，ViT 放 CPU、LLM 留 GPU，耗时约 1.7 倍）；空闲显存不足 2.6 GB 直接报错，不自动退回其他引擎。项目约定通常显式使用 `--engine api`（见 §3.4），敏感文档或离线场景再用 local。
- `api`：调用 SoMark 官方 OXR API（`POST /parse/sync`），不占本地 GPU、无需 layout 服务。默认两个免费镜像 `https://free-oxr.somark.ai/api/v1`、`https://free-oxr.somark.cn/api/v1`，`--api-key dummy`；正式 API 用 `--api-url https://somark.ai/api/v1 --api-key sk-***`。返回的远端图片会自动下载到 `<out>/<stem>_api_images/` 并改写为本地引用。免费 API 的线上数据会用于模型迭代，敏感文档请用 `local` 或 `vllm`；免费接口有限流。
- `vllm`：连接官方 vLLM HTTP 服务（`--vllm-url`，默认 `http://127.0.0.1:8080/v1`）。启动前会检查 `/models` 健康状态，不可达直接报错。

### 3.4 工具选择约定（项目共识，见 `AGENT.md` §5.8）

- **默认 OXR，一般用 API。** 默认 `--mode oxr` 并按文档类型选择 profile；通常用 `--engine api` 完成任务，不占本地资源、不需要 layout 服务与 `.venv_doc`。敏感文档不要用免费 API（线上数据会用于模型迭代），改用 `--engine local` 或 `--engine vllm`。
- **v2 只在场景合适时用于加速。** 内容简单、没有公式/表格/图示等特殊排版的文档，或需要批量预筛/提速时才用 `--mode v2`；文字为主、少量复杂页的混合文档用 `--mode hybrid`（v2 打底、OXR 精修复杂页）。含公式、表格、插图或框内多栏文本的页面不得只依赖 v2 结果作为引用依据。
- **指定本地运行时按硬件选择装载方式。** 先运行 `--recommend` 检测 GPU 型号、显存与内存，再按结果选择：
  - 空闲显存 ≥ 4.8 GB：`--load full`（或 `--load auto` 自动判定）；
  - 空闲显存 2.6–4.8 GB：`--load cpu_gpu`；其中 2.6–3.2 GB 偏紧时用 `--preset low_vram`（等价 `cpu_gpu` + `max_pixels 802816` + `max_new_tokens 1536`），并把版面服务放 CPU（`DFINE_DEVICE=cpu`）或另一张卡；
  - 空闲显存不足 2.6 GB：本地 `full`/`cpu_gpu` 都放不下，改用 `--engine api`（纯文字简单文档可用 `--mode v2`）；
  - 已有本地 vLLM 服务：`--engine vllm`（不加载本地权重）。
  local 引擎需先启动 `scripts/pdf/tools/start_layout.ps1|sh`（端口 18081）。

## 4. 命令示例

以下命令均在仓库根目录执行；省略 `--out` 时，中间产物写入系统临时目录的一次性目录（见 §5）。

### 4.1 local 引擎前置：启动 D-FINE layout 服务

```powershell
# Windows PowerShell（另开一个终端保持运行）
powershell -ExecutionPolicy Bypass -File scripts/pdf/tools/start_layout.ps1
```

```bash
# Linux / WSL；显存很紧时设 DFINE_DEVICE=cpu
bash scripts/pdf/tools/start_layout.sh
```

服务健康检查地址为 `http://127.0.0.1:18081/health`；端口被占用可改端口后配 `--layout-url`。

### 4.2 常用命令

```bash
# 硬件检测与推荐搭配
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py --recommend

# 论文：全量 OXR，自动选择 full/cpu_gpu
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/paper.pdf --pages 3 --profile paper --mode oxr --load auto

# 扫描书：hybrid（v2 打底 + OXR 精修复杂页），v2 阶段走 GPU
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/book.pdf --pages 30-31 --mode hybrid --profile book_scan --gpu

# 低显存档：cpu_gpu + 0.8 MP + 1536 token 上限
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/paper.pdf --pages 3 --profile paper --preset low_vram

# 只用官方 API（无本地 GPU、无需 layout 服务或 .venv_doc）
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/paper.pdf --pages 3 --profile paper --engine api

# 只用 RapidDoc v2
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/book.pdf --mode v2 --gpu

# 单页图片输入
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py page.png --profile paper --engine api

# 需要指定输出位置时（一般用于临时调试，不要写入仓库根目录）：
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/paper.pdf --pages 3 --out /tmp/wiki-pdf/paper --profile paper --mode oxr
```

常用参数：`--pages`（1-based，支持 `3-5,8`；PDF 用 pdfium 按 profile.dpi 渲染，默认 200 DPI）、`--dpi`（300 DPI 易产生重叠块，不建议）、`--max-pixels` / `--min-pixels`、`--no-tune`、`--keep-header-footer`、`--max-new-tokens`（默认 2048）、`--hybrid-level block|page`、`--layout-score` / `--layout-nms`（默认 0.5 / 0.6，不要上调 score，会漏掉注解小块）、`--overlap-threshold`（默认 0.5）、`--layout-url`、`--api-url` / `--api-key`、`--vllm-url`。

## 5. 输出与临时产物

`--out` 可省略：省略时入口在系统临时目录下创建一次性目录（Windows 为 `%TEMP%/wiki-pdf/<stem>-xxxx`，Linux/macOS 为 `/tmp/wiki-pdf/<stem>-xxxx`），启动时打印 `[输出] 未指定 --out：中间产物写入临时目录 ...`。这些产物只用于本次整理 wiki，阅读/复制完成后应删除目录，不长期保留，也不要写入仓库根目录或提交到 git。

指定 `--out <dir>` 时输出到该目录。无论哪种方式，产物为：

- `<stem>.md`：合并后的 Markdown，含页注释 `<!-- page N ... -->` 与每页来源标记；
- `<stem>_images/`（hybrid 为 `<stem>_oxr_images/` 与 `<stem>_v2_images/`；api 为 `<stem>_api_images/`）：插图文件；
- `<stem>-pN.json`：每页 OXR 原始响应（local/vllm/api 均保留）；
- `meta.json`：启动检查信息、profile 参数、tuned 规则、逐页耗时/块统计/峰值显存/页面来源；
- `--mode v2/hybrid` 额外产生 `<stem>_v2.md`、`<stem>_v2.stats.json` 与 `<stem>_v2.log`。

输出 Markdown 是提取中间产物，不是 wiki 页面；需由 Agent 按 `AGENT.md` 整理后再写入 `wiki/`。

## 6. 与 wiki 录入流程衔接

书籍按整本书文件夹管理（完整规则见 `AGENT.md` §5.7）。简要流程：

1. 把 PDF 原件放入 `sources/<book-slug>/<原文件名>.pdf`（原件只读，不改写；单篇文章/文档仍可使用 `sources/<slug>.md` 或原扩展名文件）。
2. 运行 `scripts/pdf/oxr_pipeline.py`（通常省略 `--out`，让中间产物落在系统临时目录）。按 §3.4 约定默认使用 OXR（一般 `--engine api`，敏感文档用 local/vllm）；只有内容简单、无公式表格图示的页面或需要提速时才用 `--mode v2`，混合文档可用 `--mode hybrid`。整本书可按页码或章节分批处理，并结合页面内容选择 profile（如 `form_single` 用于前置页/表格模板，`math_book` 用于公式密集页，`code_tech` 用于代码页，`paper`/`book_scan` 用于插图页与一般正文）。
3. 按原书目录与内容结构整理提取稿：前置内容放 `chapters/00-front-matter.md`，正文章节放 `chapters/NN-<chapter-slug>.md`，术语表、软件说明、附录表格、索引等放 `reference/`；章节 md 开头保留来源与页码范围注释，正文保留 `<!-- page N -->` 页标记；全书共享图片放书籍文件夹根下的 `images/`，章节 md 用相对路径 `../images/<file>` 引用。
4. Agent 阅读提取出的章节/参考稿，按 `AGENT.md` 写作并整理为 `wiki/<slug>.md` 等页面。引用书籍内容时 `c-` 指向对应章节/参考 md（也可以直接指向 `sources/<book-slug>/` 下的原件 PDF），不要指向整本书的单一大 md；页内锚点只适用于 `.md` 来源。
5. 页面实际引用的插图复制到 `assets/<slug>.<ext>`，按页面规范用 `i-` 引用；未被页面引用的提取产物不进入 `assets/`。需要保留交叉校验结论时，在书籍文件夹写简短的 `extraction.md`，不提交原始中间产物。
6. 整理完成后删除临时输出目录；中间产物不提交、不在仓库根目录保留固定 `out/`。
7. 按普通流程 `git add` / `git commit`（前缀 `ingest:` 或 `update:` / `chore:` 等）。

## 7. 已知限制与注意事项

- **RapidDoc v2（hybrid / v2 模式的内部实现）**：逐页耗时约 0.2–12 s（GPU，模型加载约 5.6 s 另计）；复杂交换图/图式仍可能识别错误，检测到异常长 `\quad` 串时回退为页面区域截图并在 Markdown 中注释；原生页行内公式重识别可能引入少量噪声符号；复杂合并单元格与跨页表格未验证；关闭 `--gpu` 会走 CPU，速度显著变慢。
- **OXR**：本地 8 GB GPU 约 17–40 s/页（RTX 5060 实测）；`--load auto` 的 4.8 GB / 2.6 GB 阈值基于本机实测，其他显卡可能需手动指定 `--load`；扫描密排学位论文可能被版面模型判成单个 Text 块，超长输出受 `--max-new-tokens` 限制，此类页面更适合 `--mode hybrid`；粗体、颜色、字号、居中与框线不还原；tuned 规则默认开启（重叠 Text/Formula 去重、混合公式改文本 prompt 拼 `gathered`、页眉模式剥离 + 跨页首尾重复行清理、`(N)` 并入 `\tag`、相邻重复块去重）。本地引擎对 Picture 块裁剪默认在 bbox 四周外扩 8 px（`OXR__PIPELINE__PICTURE_CROP_PADDING` 可调，设 0 恢复紧裁剪），避免图注或图形边缘被版面框裁掉；官方免费 API 在服务端裁剪，无法传该参数。若 Picture 块与已单独提取的 Caption/Text 块大面积重叠（图注被裁或重复），单靠统一 padding 不足以处理，按实际情况以原 PDF 重新裁剪并遮罩这些文本区域，不写入默认 profile 配置。
- **API**：免费 API 的线上数据会被用于模型迭代，敏感文档不要使用；免费接口可能限流或不可达；API 返回的远图会自动下载，若下载失败则保留原 URL。外部 API 请求默认遵循环境变量 `HTTP(S)_PROXY`（设 `WIKI_PDF_TRUST_ENV=0` 可禁用代理）。
- **许可**：OXR 模型与官方代码采用 OXR Open Source License（Apache 2.0 加额外条款，见 `scripts/pdf/oxr_src/LICENSE` 与 `NOTICE`）；RapidDoc 为 Apache-2.0；PyMuPDF 为 AGPL-3.0；PaddleOCR 系模型为 Apache-2.0。商用或再分发前请核对相应许可。
