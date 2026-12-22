# 提取与校验说明

本文件夹收录论文 `attention-is-all-you-need.pdf`（arXiv:1706.03762v7，15 页，只读原件）及其 Markdown 提取稿 `attention-is-all-you-need.md`。

## 提取方式

- 由 `scripts/pdf/oxr_pipeline.py` 对应的 OXR 官方 API（`/parse/sync`）于 2026 年 12 月 22 日提取，使用 `paper` profile 的页眉剥离与重叠去重规则，按每批 12 页分为 2 批；两批均由 API 返回的逐页 JSON 块成功切分，无需单页回退。
- 提取稿开头标注来源与 PDF 页码范围（第 1–15 页），正文保留 `<!-- page N -->` 页标记（N 为 PDF 页序）。
- API 返回的 5 张插图下载为本地 PNG 存于 `images/`，提取稿中以相对路径 `images/<file>` 引用；无远端图片 URL 残留。参考文献中的 URL 为原文内容，按原貌保留。

## 已知留白

- OXR 不还原原 PDF 的字体、栏排与表格边框；正文中的数学公式已转为 LaTeX，个别符号或空格可能与原件有细微差异，引用时宜按页标记对照 PDF。
- 论文摘要第 1 页报告英法任务 41.8 BLEU，正文第 6.1 节记为 41.0 BLEU，原文两处不一致，提取稿按原貌保留，未作改写。
