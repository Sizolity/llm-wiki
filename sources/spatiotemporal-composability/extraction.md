# 提取与校验说明

本文件夹收录论文 `spatiotemporal-composability.pdf`（arXiv:2608.25512v1，92 页，只读原件）及其 Markdown 提取稿 `spatiotemporal-composability.md`。

## 提取方式

- 由 `scripts/pdf/oxr_pipeline.py` 对应的 OXR 官方 API（`/parse/sync`）于 2026 年 12 月 22 日提取，使用 `paper` profile，按每批 12 页分为 8 批。
- 其中 7 批由 API 返回的逐页 JSON 块成功切分；第 1 批（第 1–12 页，含目录长表）切分校验未通过，12 页均回退为单页单独请求后逐页拼接。逐批原始返回保留在工作区 `.workbuddy/oxr-extract-all/`（不纳入版本控制）。
- 提取稿开头标注来源与 PDF 页码范围（第 1–92 页），正文保留 `<!-- page N -->` 页标记（N 为 PDF 页序）。
- API 返回的 3 张插图下载为本地 PNG 存于 `images/`，提取稿中以相对路径 `images/<file>` 引用；无远端图片 URL 残留。参考文献中的 URL 为原文内容，按原貌保留。

## 已知留白

- OXR 不还原原 PDF 的字体、栏排与表格边框；形式化定义与证明中的数学符号已转为 LaTeX，个别符号、字体变体或空格可能与原件有细微差异，引用时宜按页标记对照 PDF。
- 第 2 页目录为点线引导的页码表，提取为纯文本，缩进与对齐不还原。
