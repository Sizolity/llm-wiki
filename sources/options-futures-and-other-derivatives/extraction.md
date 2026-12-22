# 提取与校验说明

本书在 `sources/options-futures-and-other-derivatives/` 内以文件夹形式管理：原件、按章节拆分的提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

## 目录结构

```text
sources/options-futures-and-other-derivatives/
├── options-futures-and-other-derivatives.pdf   # 原书 PDF（892 页，只读原件）
├── chapters/                                    # 前置内容与 36 个正文章节（PDF 第 1–840 页）
│   ├── 00-front-matter.md                       # 封面、版权页、目录、前言、致谢（第 1–23 页）
│   ├── 01-introduction.md                       # 第 1 章（第 24–46 页）
│   ├── ...
│   └── 36-derivatives-mishaps-and-what-we-can-learn-from-them.md  # 第 36 章（第 829–840 页）
├── reference/                                   # 术语表、软件说明、附录表格与索引（PDF 第 841–892 页）
│   ├── glossary.md                              # 术语表（第 841–862 页）
│   ├── derivagem-software.md                    # 第 863–867 页
│   ├── major-exchanges.md                       # 第 868 页
│   ├── normal-distribution-tables.md            # N(x) 表（第 869–870 页）
│   ├── author-index.md                          # 作者索引（第 871–874 页）
│   └── subject-index.md                         # 主题索引（第 875–892 页）
├── images/                                      # 全书共享图片素材（243 个 PNG）
└── extraction.md                                # 本说明
```

提取稿共 43 个 Markdown 文件。每个文件开头有来源、PDF 页码范围与结构标题注释（并标注提取引擎），正文保留页标记 `<!-- page N -->`（N 为 PDF 页序），图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- 由 `scripts/pdf/oxr_pipeline.py` 对应的 OXR 官方 API（`/parse/sync`）于 2026 年 12 月 22 日对全书 892 页提取，共 62 个批次：按页面内容类型分组（`form_single` 25 页：第 1–23、869–870 页；`paper` 25 页：插图不少于 2 张；`code_tech` 2 页：第 487–488 页；`math_book` 207 页：行间公式不少于 4 个；`book_scan` 633 页：其余页面），每批不超过 15 页，从原 PDF 抽取矢量页面组成批次 PDF 上传。
- 27 个批次按 OXR 返回的逐页 JSON 块切分为每页 Markdown 并校验首尾块；35 个批次（505 页）逐页单独请求 API，以单页响应作为该页结果。逐批原始返回（每页 Markdown 与 JSON 块）保留在工作区 `.workbuddy/oxr-extract/`（不纳入版本控制）。
- 按原书目录、PDF 书签一级条目与内容边界（第 840/841 页）拆分为 43 个文件：前置内容与 36 章放 `chapters/`，术语表、DerivaGem 软件说明、主要交易所、N(x) 表、作者索引与主题索引放 `reference/`；逐页核对 PDF 第 1–892 页全部覆盖且无重复。
- 图片下载为本地 PNG 存于 `images/` 并改写为 `../images/<file>` 引用：243 张图片、243 处引用一一对应，无远端 URL 残留（未被正文引用的 1 张主题索引标题图片已移除）。
- 例外说明：`reference/major-exchanges.md`（第 868 页，交易所与网址两列表格）与 `reference/subject-index.md`（第 875–892 页，三栏纯文本索引）的 OXR 版面结果存在列丢失或重复，按 `AGENT.md` §5.8（简单表格/纯文本页可保留 v2）使用 `scripts/pdf/oxr_pipeline.py --mode v2`（RapidDoc）的提取结果；这两个文件头标注 `engine: RapidDoc v2`，其余 41 个文件标注 `engine: OXR API`。
- 脚注后处理：OXR 输出的脚注定义（`[^旧标签]: $^{n}$ 文本`）与正文上标（`$^{n}$`）原本没有 Markdown 引用关系，且旧标签在按页拼接后会重复。已按各文件内的印刷编号配对重写为标准 Markdown 脚注 `[^n]` 引用与定义，共 327 对（其中 12 条原本以普通文本行开头的脚注定义一并纳入）；22 条无法唯一配对的旧定义改为普通文本段落，19 处找不到对应定义或编号重复的正文上标保留为行内上标，未强行配对。

## 已知留白

- OXR 的表格/图片块不还原原书字体、框线与排版样式；第 699 页图下方的分式被输出为普通文字行而非 LaTeX。
- 公式密集页与长词仍可能有个别符号或空格误差，引用原文时宜按页标记对照原 PDF 或原书页码。
- `reference/subject-index.md` 采用 v2 输出，子条目与主条目排在同一行；`reference/major-exchanges.md` 保留两列 HTML 表格。
- 公式后处理：按网页渲染校验修正了源稿中 51 处公式内未转义的货币 `$` 与 HTML 实体；Excel 单元格指令（第 21、27 章）改为代码块并按原 PDF 规范写法（如 `=$C$2*EXP(...)`），另修正第 32 章式 (32.3) 缺失的括号与第 33 章 `\text{5-year CMT\%}` 的转义。全书 10489 个公式片段经 KaTeX 渲染复核，错误数为 0。
