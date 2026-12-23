# 提取与校验说明

本书在 `sources/algebraic-methods-volume-1/` 内以文件夹形式管理：网络版原件、按章节拆分的提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

## 目录结构

```text
sources/algebraic-methods-volume-1/
├── algebraic-methods-volume-1.pdf   # 原书 PDF（443 页，只读原件）
├── chapters/                        # 前置内容、导言与 10 个正文章节（PDF 第 1–430 页）
│   ├── 00-front-matter.md           # 封面、网络版说明、目录、导言（第 1–16 页）
│   ├── 01-set-theory.md             # 第 1 章 集合论（第 17–32 页）
│   ├── ...
│   └── 10-valuations-of-fields.md   # 第 10 章 域的赋值（第 381–430 页）
├── reference/                       # 参考与检索材料（PDF 第 431–443 页）
│   ├── bibliography.md              # 参考文献（第 431–436 页）
│   ├── symbol-index.md              # 符号索引（第 437–438 页）
│   └── subject-index.md             # 名词索引暨英译（第 439–443 页）
├── images/                          # 全书共享图片素材（211 个 PNG）
└── extraction.md                    # 本说明
```

提取稿共 14 个 Markdown 文件。每个文件开头有来源、PDF 页码范围与结构注释（并标注提取引擎），正文保留页标记 `<!-- page N -->`（N 为 PDF 页序，比原书印刷页码大 6），图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- 由 `scripts/pdf/oxr_pipeline.py` 对应的 OXR 官方 API（`/parse/sync`）于 2026 年 12 月 23 日对全书 443 页提取，使用 `math_book` profile，按每批 12 页分为 37 批；6 批由 API 返回的逐页 JSON 块成功切分，31 批因公式密集、短行或跨块等原因切分校验未通过，相关页回退为单页单独请求后逐页拼接。
- 批次 PDF 以 `garbage=4, deflate=True` 压缩后上传：未压缩的高分辨率嵌入字体/图片使部分批次超过 10 MB，触发 API 的 HTTP 413；压缩后约 1–1.2 MB，可正常提交。
- 按 PDF 书签一级条目拆分：前置内容与导言、10 个正文章节放 `chapters/`，参考文献与两组索引放 `reference/`；逐页核对第 1–443 页全部覆盖且无重复。
- 图片下载为本地 PNG 存于 `images/`，提取稿中以 `../images/<file>` 引用：211 张图片均为正文实际引用，无远端 URL 残留。

## 已知留白

- OXR 不还原原书的字体、框线与排版样式；交换图与数学公式分别以图片或 LaTeX 形式保留，个别符号、空格或行断可能与原件有细微差异，引用原文时宜按页标记对照 PDF 或按印刷页码对照原书。
- 单页回退的页为逐页单独请求，阅读顺序与同页 OXR 结果一致，但未经过批次切分的首尾块交叉校验。原书正文使用半角标点，提取稿按原貌保留，未统一为全角。
