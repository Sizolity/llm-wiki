# 提取与校验说明

本书在 `sources/options-futures-and-other-derivatives/` 内以文件夹形式管理：原件、按章节拆分的主提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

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
└── images/                                      # 全书共享图片素材（198 个 PNG）
```

提取稿共 43 个 Markdown 文件。每个文件开头有来源、PDF 页码范围与结构标题注释，正文保留原提取页标记 `<!-- page N -->`（N 为 PDF 页序）；章节与参考稿中的图片统一以 `../images/<file>` 相对路径引用。

## 主提取稿

主提取稿由 `scripts/pdf/oxr_pipeline.py --mode v2`（RapidDoc，GPU）对原书 PDF 逐页转换，再按 PDF 书签目录、页标记与内容结构拆分得到：

- 正文 36 章按 PDF 书签的一级条目切分；第 36 章与术语表按实际内容边界（第 840/841 页）分开；
- 前置内容合并为 `chapters/00-front-matter.md`，术语表、DerivaGem 说明、交易所列表、正态分布表与索引放入 `reference/`；
- 图片统一移动到书籍文件夹根下的 `images/`，198 个图片引用全部有效，章节内引用路径已从旧 `options-futures-and-other-derivatives-images/` 改写为 `../images/`；
- 拆分后逐页核对：PDF 第 1–892 页全部覆盖且无重复，图片引用 198 个与磁盘文件一一对应。

## OXR API 全书交叉校验

2026 年 12 月 22 日使用 OXR 官方 API（与 `scripts/pdf/oxr_pipeline.py --engine api` 相同的 `/parse/sync` 接口与免费镜像）对全书 892 页做了交叉校验，共 62 个批次、892/892 页成功返回。为兼顾吞吐与内容规则，按页面内容类型分成 5 组，每组从原 PDF 抽取页面组成批次 PDF（每批不超过 15 页，直接上传原矢量页面，避免逐页重渲染上传）解析，并按对应 profile 的页眉/后处理规则处理：

| profile / 内容规则 | 页数 | 页面条件 | 规则要点 |
|---|---:|---|---|
| `form_single` | 25 | PDF 第 1–23 页（前置内容）、第 869–870 页（N(x) 数值表） | 保留页眉页脚与标题，不做页眉模式剥离 |
| `paper` | 25 | 插图不少于 2 张的页面 | 插图/图页规则，页眉剥离 |
| `code_tech` | 2 | 第 487–488 页（含代码块） | 保留代码块，页眉剥离 |
| `math_book` | 207 | 行间公式不少于 4 个的页面 | 公式 tuned 规则（标签合并、重复块去重等） |
| `book_scan` | 633 | 其余正文、术语与索引页面 | 一般正文规则，页眉剥离 |

校验方法：读取 OXR API 返回的逐页 JSON 块（Text / Title / Formula / Table / Picture / Caption / Footnote / Code Block 等）与主提取稿同页文本，去除 Markdown/HTML 标记与空白后计算字符相似度、英文词 Jaccard 与长度比，并对比结构块数量。

### 结果概览

- 892 页全部解析成功；字符相似度平均 **0.952**、中位 **0.976**，英文词 Jaccard 平均 **0.827**。
- 分规则相似度：`book_scan` 0.965（633 页）、`code_tech` 0.982（2 页）、`paper` 0.952（25 页）、`math_book` 0.940（207 页）、`form_single` 0.719（25 页）。
- OXR 结构块总计：Text 8207、Formula 1656、Title 1184、Footnote 337、Caption 316、Picture 243、Table 155、Code Block 14；主提取稿对应统计：行间公式 1618、HTML 表格 168、图片引用 198、代码围栏 2（两者统计口径不同，仅作量级对照）。
- 启发式差异页共 40 页：前置内容 13 页、主题索引 7 页、其余页面 20 页（主要为表格/图片块差异与个别公式密集页）。

### 差异类型与抽查结论

| 页面/范围 | 类型 | 观察 |
|---|---|---|
| PDF 第 7–18 页（目录、列表） | 前置内容 | OXR 省略目录点线引导符，词集 Jaccard 约 0.92–1.0，正文词条一致，无内容缺失；主提取稿保留完整点线格式 |
| PDF 第 471、534、545、627 页等 | 公式密集页 | OXR 公式 LaTeX 更紧凑、编号更干净（如第 471 页 `\tag{20A.2}` 修正了主提取稿的 `\tag{ð20A:2Þ}`）；主提取稿公式数量与内容完整 |
| PDF 第 640、724 页等 | Business Snapshot 框 | 主提取稿的 HTML 表格文本列交错（词序混乱）；OXR 按阅读顺序输出连贯正文与公式，质量更好 |
| PDF 第 808 页 | 公式回退页 | 主提取稿公式异常回退为页面区域截图；OXR 抽取出了正文表格与公式，可供复核 |
| PDF 第 868 页 | 表格 | 主提取稿的 HTML 表格保留交易所与网址两列；OXR 将表格拆成文本行并丢失网址列，主提取稿更完整 |
| PDF 第 875–892 页（主题索引） | 索引 | OXR 漏读部分列，并把若干条目误判为代码块（第 880、883、890 等页）；主提取稿基于文本层，内容更完整 |
| PDF 第 502、808 页等 | 插图 | OXR 检出 243 个 Picture 块，主提取稿为 198 张本地图片；第 502 页主提取稿 4 张图、OXR 识别为 1 张，插图仍以主提取稿的本地文件为准 |

### 结论

- OXR API 已对全书 892 页完成解析与交叉校验，文本页整体一致性高；主提取稿（RapidDoc v2）继续作为唯一引用来源，原因是它基于原 PDF 文本层，对前置目录、主题索引与整页文本更完整，并已提供本地化的 198 张图片。
- OXR 在公式 LaTeX 规范化（编号/tag）与 Business Snapshot 等框内多栏文本的阅读顺序上表现更好；上述差异页（如第 471、534、545、627、640、724、808 页）已标记，后续如需提升可逐页以 OXR 结果人工复核后替换。
- 全书 OXR 校验的逐页原始 JSON 块与批次缓存属于临时产物，未纳入版本控制；本文件只保留可复核的统计与结论。
