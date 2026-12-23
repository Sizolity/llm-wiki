# 这就是 ChatGPT

> 斯蒂芬·沃尔弗拉姆解读 ChatGPT 工作原理的科普小书，由中文导读序、两篇长文与编者注组成，以第一性原理说明语言模型为何能生成有意义的文本。

**这就是 ChatGPT**（英文原题 *What Is ChatGPT Doing ... and Why Does It Work*）是斯蒂芬·沃尔弗拉姆（Stephen Wolfram）撰写的科普著作，中文版由人民邮电出版社出版，ISBN 978-7-115-61808-5，译本含中文导读序与编者注[1]。本书主体由沃尔弗拉姆在 ChatGPT 发布后不久所写的两篇长文组成：第一篇解释 ChatGPT 的内部机理与它为何能生成类似人类的语言，第二篇展望让 ChatGPT 借助 Wolfram|Alpha 获得计算知识超能力[1]。本地收录的是 EPUB 版，共 26 个 NCX 目录项[2]。

## 内容主旨

沃尔弗拉姆在前言中把本书定位为用第一性原理解释 ChatGPT 工作原理及其为何奏效的技术、科学与哲学故事[1]。第一篇从「一次添加一个词」出发，依次讲解概率、模型、神经网络及其训练、嵌入、Transformer 架构、意义空间与语义语法，最后回到「ChatGPT 到底在做什么」[1]、[3]。第二篇讨论把 Wolfram|Alpha 的计算能力接入 ChatGPT，使其能完成纯语言模型不擅长的计算任务[1]。

在作者看来，ChatGPT 的神经网络由大量简单元素构成，基本操作是根据当前文本为每个新词（或标记）生成概率列表，并无循环或重新计算数据；令人意外的是，这一过程能产生连贯的类人文本，说明人类语言及其背后的思维模式在结构上比想象中更「符合规律」[3]。由于不借助外部工具时它只是生成「听起来正确」的文本，而非执行正确计算，作者主张用语义语法、计算语言与 Wolfram 语言等外部计算工具补足其局限[3]。

## 章节结构

全书按 EPUB 目录分为导读序、前言、两篇正文与参考材料；下表按本地提取稿的目录序号与文件名列出[2]、[3]：

| 部分 | 目录序号 | 内容 |
| --- | --- | --- |
| 导读序、前言 | 1–2 | 中文导读序「奇事·奇人·奇书」；作者前言（2023 年 2 月 28 日） |
| 第一篇：ChatGPT 在做什么？它为何能做到这些？ | 3–19 | 扉页及 16 节：它只是一次添加一个词、概率从何而来、什么是模型、类人任务的模型、神经网络、机器学习和神经网络的训练、训练的实践和学问、「足够大的神经网络当然无所不能！」、「嵌入」的概念、ChatGPT 的内部原理、ChatGPT 的训练、在基础训练之外、真正让 ChatGPT 发挥作用的是什么、意义空间和语义运动定律、语义语法和计算语言的力量、那么 ChatGPT 到底在做什么 |
| 致谢 | 20 | 致谢 |
| 第二篇：利用 Wolfram\|Alpha 为 ChatGPT 赋予计算知识超能力 | 21–25 | 扉页、ChatGPT 和 Wolfram\|Alpha、一个简单的例子、再举几个例子、前方的路 |
| 相关资源 | 26 | 相关资源 |

第一篇第 11 节「ChatGPT 的内部原理」专门介绍 Transformer 架构与注意力块：GPT-2 有 12 个注意力块，ChatGPT 的 GPT-3 有 96 个；注意力头用于回顾标记序列并把过去的内容打包成有助于预测下一个标记的形式[4]。这与 [Attention Is All You Need][p-attention] 提出的架构直接相关。

## 本地收录

本工作区把原 EPUB 作为只读来源收录于 `sources/what-is-chatgpt-doing/`：原件[2]，提取稿由 `scripts/epub_extract.py` 按 NCX 目录拆为 25 个文件[3]：`chapters/` 存放导读序、前言与两篇正文的 23 个目录项，`reference/` 存放致谢与相关资源；每个文件开头标注来源与目录序号范围，正文以 `<!-- section N · 标题 -->` 标记目录项。全书共享的 142 个图片（含 13 个 SVG 公式）放在书籍文件夹根下的 `images/`，由提取稿以 `../images/<file>` 引用；6 条编者注按引用顺序转为标准 Markdown 脚注附于所在章节末[3]。引用原文时宜按目录序号与章节标题对照 EPUB 或原书印刷页码。

## 相关页面

- [Attention Is All You Need][p-attention]

## 参考

1. [前置内容：导读序与前言][c-wolfram-front]（EPUB 目录 1–2）
2. [原书 EPUB][c-wolfram-epub]（26 个目录项）
3. [提取与校验说明][c-wolfram-extraction]（目录结构、提取方式与已知留白）
4. [ChatGPT 的内部原理][c-wolfram-transformer]（EPUB 目录 13）

[p-attention]: ./attention-is-all-you-need.md

[c-wolfram-front]: ../sources/what-is-chatgpt-doing/chapters/00-front-matter.md
[c-wolfram-epub]: ../sources/what-is-chatgpt-doing/what-is-chatgpt-doing.epub
[c-wolfram-extraction]: ../sources/what-is-chatgpt-doing/extraction.md
[c-wolfram-transformer]: ../sources/what-is-chatgpt-doing/chapters/11-inside-chatgpt.md
