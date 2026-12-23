# 提取与校验说明

本书在 `sources/designing-data-intensive-applications/` 内以文件夹形式管理：第 2 版原件、按章节拆分的提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

## 目录结构

```text
sources/designing-data-intensive-applications/
├── designing-data-intensive-applications.pdf   # 原书 PDF（第 2 版，673 页，只读原件）
├── chapters/                                   # 前置内容、14 个正文章节（PDF 第 1–626 页）
│   ├── 00-front-matter.md                      # 封面、版权、目录、前言与致谢（第 1–24 页）
│   ├── 01-trade-offs-in-data-systems-architecture.md  # 第 1 章（第 25–56 页）
│   ├── ...
│   └── 14-doing-the-right-thing.md             # 第 14 章（第 609–626 页）
├── reference/                                  # 术语表、索引与作者简介（PDF 第 627–673 页）
│   ├── glossary.md                             # 术语表（第 627–632 页）
│   ├── index.md                                # 索引（第 633–671 页）
│   └── about-the-authors.md                    # 作者简介与版本说明（第 672–673 页）
├── images/                                     # 全书共享图片素材（152 个 PNG）
└── extraction.md                               # 本说明
```

提取稿共 18 个 Markdown 文件。每个文件开头有来源、PDF 页码范围与结构注释（并标注提取引擎），正文保留页标记 `<!-- page N -->`（N 为 PDF 页序），图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- 由 `scripts/pdf/oxr_pipeline.py` 对应的 OXR 官方 API（`/parse/sync`）于 2026 年 12 月 23 日对全书 673 页提取，使用 `book_scan` profile，按每批 12 页分为 57 批：49 批由 API 返回的逐页 JSON 块成功切分，8 批因空白页、短行或跨块等原因切分校验未通过，相关页回退为单页单独请求后逐页拼接。
- 批次 PDF 以 `garbage=4, deflate=True` 压缩后上传，以免高分辨率内嵌内容触发 API 的 HTTP 413。
- 按 PDF 书签一级条目拆分：前置内容与 14 章放 `chapters/`，术语表、索引与作者简介放 `reference/`；逐页核对第 1–673 页全部覆盖且无重复。
- 图片下载为本地 PNG 存于 `images/`，提取稿中以 `../images/<file>` 引用：152 张图片均为正文实际引用，无远端 URL 残留。

## 已知留白

- OXR 不还原原书的字体、颜色、框线与排版样式；插图与图表以图片形式保留，未转成结构化表格，引用其中数字时宜对照 PDF。
- 单页回退的页为逐页单独请求，阅读顺序与同页 OXR 结果一致，但未经过批次切分的首尾块交叉校验。原书正文使用半角标点，提取稿按原貌保留，未统一为全角。
