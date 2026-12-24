# 提取与校验说明

本书在 `sources/the-mythical-man-month/` 内以文件夹形式管理：40 周年中文纪念版原件 PDF、按章节拆分的提取稿与全书共享图片统一存放，不保留整本书的单一大 Markdown 文件。

## 目录结构

```text
sources/the-mythical-man-month/
├── the-mythical-man-month.pdf   # 原书 PDF（40 周年中文纪念版，389 页，只读）
├── chapters/                    # 前置内容、19 个正文章节（PDF 第 1–314 页）
│   ├── 00-front-matter.md
│   ├── 01-the-tar-pit.md
│   ├── ...
│   └── 19-the-mythical-man-month-20-years-later.md
├── reference/                   # 注解与参考文献、中文版附录（PDF 第 315–389 页）
│   ├── notes-and-references.md
│   └── appendix-practical-experience.md
├── images/                      # 全书共享图片素材（49 个 PNG）
└── extraction.md                # 本说明
```

提取稿共 22 个 Markdown 文件。每个文件开头有来源、PDF 页码范围与结构注释（并标注提取引擎），正文保留页标记 `<!-- page N -->`（N 为 PDF 页序），图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- 原件为纯扫描图像 PDF（无文本层，96 MB，389 页）。使用 OXR 官方免费 API（`/parse/sync`，单任务串行）对全书提取，按每批 12 页分为 33 批；批次 PDF 以 `garbage=4, deflate=True` 压缩后上传，以免触发 HTTP 413。33 批均一次成功，无单页回退。
- 逐页 Markdown 由 API 返回的逐页 JSON 块按块序重建，与 API 整体 Markdown 输出一致，再按 PDF 书签的章/节边界拆为 22 个文件；逐页核对第 1–389 页全部覆盖且无重复。
- 图片 URL 下载为本地 PNG 存于 `images/`，提取稿中以 `../images/<file>` 引用：49 张图片均为正文实际引用，无远端图片 URL 残留；无替代文字的图片按邻近图注或 PDF 页码补全了替代文字。
- PDF 第 312、336、370 页为扫描空白页，保留页标记但不产生正文。

## 已知留白

- OXR 不还原原书的版式、字体与颜色，部分页眉（如「神话」）可能与正文连排；图注、表格与插图以识别文本或图片形式保留，涉及精确数字时宜对照 PDF 原件。
- 第 16 章存在少量脚注被识别为 LaTeX 上标形式（如 `$^{\text{[1]}}$`），正文含义不受影响；中文版附录中的推荐语与读者感言按识别原貌保留。
