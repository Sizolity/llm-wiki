# 提取与校验说明

本书在 `sources/what-is-chatgpt-doing/` 内以文件夹形式管理：EPUB 原件、按目录拆分的提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

## 目录结构

```text
sources/what-is-chatgpt-doing/
├── what-is-chatgpt-doing.epub  # 原书 EPUB（只读原件）
├── chapters/                   # 导读序、前言与两篇正文（NCX 目录 1–19、21–25）
│   ├── 00-front-matter.md      # 导读序、前言（目录 1–2）
│   ├── 01-part-one.md          # 第一篇扉页（目录 3）
│   ├── 02-one-word-at-a-time.md # 它只是一次添加一个词（目录 4）
│   ├── ...
│   └── 22-the-road-ahead.md    # 前方的路（目录 25）
├── reference/                  # 致谢与相关资源（NCX 目录 20、26）
│   ├── acknowledgments.md      # 致谢（目录 20）
│   └── resources.md            # 相关资源（目录 26）
├── images/                     # 全书共享图片素材（142 个文件，含 13 个 SVG）
└── extraction.md               # 本说明
```

提取稿共 25 个 Markdown 文件。每个文件开头有来源、EPUB 目录序号范围与结构注释，正文以 `<!-- section N · 标题 -->` 标记 NCX 目录项，图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- EPUB 为 ZIP 容器（OPF 元数据与阅读顺序、NCX 目录、XHTML 正文），由 `scripts/epub_extract.py` 直接解析，无需联网或 OCR：读取 `content.opf` 与 `toc.ncx`，按 NCX 的 26 个目录项拆分 XHTML 正文，按阅读顺序合并封面与章节内容。
- 正文为 Calibre 生成的 XHTML：合并且逐字符拆分的 `<b>`/`<i>` 标签（避免破碎的强调标记），把 `<sup>` 内的脚注记号替换为标准 Markdown 脚注 `[^n]`，并把 `<aside epub:type="footnote">` 的编者注按引用顺序排于所在章节末，共 6 条。
- 图片（含封面 JPEG、正文截图与 13 个内嵌 SVG 公式）从 EPUB 内复制到 `images/`，共 142 个文件，与提取稿中的 142 处 `../images/<file>` 引用一一对应，无遗漏、无未引用文件、无远端 URL 残留；脚注记号小图不作为正文图片保留。
- 拆分时按原书两篇结构把「致谢」与「相关资源」归入 `reference/`，其余 23 个目录项归入 `chapters/`。

## 已知留白

- EPUB 无固定页码，以 `<!-- section N · 标题 -->` 及章节标题定位，引用时宜对照原书印刷页码或 EPUB 目录。
- 书中 Wolfram 语言代码与运行结果以截图形式保留在 `images/`，未做 OCR 转写；个别 SVG 为行内数学公式（如 $x_i$），保持矢量原貌。
- 原书正文使用半角标点与无空格的中英混排，提取稿按原貌保留，未统一为全角或补空格。
