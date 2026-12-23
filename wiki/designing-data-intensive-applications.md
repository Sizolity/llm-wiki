# Designing Data-Intensive Applications

> Martin Kleppmann 与 Chris Riccomini 合著的数据系统著作第 2 版，以权衡与原理为主线，比较存储、复制、事务、分布式系统与批流处理的架构取舍。

**Designing Data-Intensive Applications: The Big Ideas Behind Reliable, Scalable, and Maintainable Systems** 是 Martin Kleppmann 与 Chris Riccomini 合著的数据系统著作，第 2 版由 O'Reilly Media 于 2026 年 2 月出版，ISBN 978-1-098-11906-5，本地收录的 PDF 共 673 页[1]、[2]。第 1 版出版于 2017 年 3 月；第 2 版全面修订以反映此后十年的技术变化，篇幅约增加 60 页[1]。

## 主旨与第 2 版变化

作者在前言中强调，面对众多数据库与数据处理技术，答案是「视情况而定」：不同技术做出不同权衡，没有一种方案适合所有场景，因此全书聚焦那些持久成立的底层原理，并通过剖析真实系统的内部算法来解释「为什么这样设计」[1]。第 2 版最大的技术变化是 AI 兴趣爆发与云原生数据系统架构兴起，新增了支撑 AI 与机器学习的数据系统内容，包括向量索引、DataFrame 与大规模训练数据批处理系统，并把基于对象存储而非本地磁盘的云原生思想贯穿全书[1]。此外还增补同步引擎与本地优先软件、工作流引擎与持久执行、形式化方法与随机测试、GraphQL，以及 GDPR 等法律背景；MapReduce 已基本过时，批处理章节相应重写；第 10 章「一致性与共识」几乎完全重写[1]。

## 章节结构

全书含前言、14 章正文、术语表、索引与作者简介；下列页码为 PDF 页序[1]、[2]：

| 章 | PDF 页 | 主题 |
| --- | --- | --- |
| 前言与致谢 | 19–24 | 读者对象、第 2 版变化、约定与致谢 |
| 第 1 章 | 25–56 | 数据系统架构中的权衡：操作型与分析型、云与自建、分布式与单节点、法律与社会 |
| 第 2 章 | 57–88 | 定义非功能性需求：可靠性、可扩展性、可维护性 |
| 第 3 章 | 89–138 | 数据模型与查询语言 |
| 第 4 章 | 139–184 | 存储与检索 |
| 第 5 章 | 185–220 | 编码与演化 |
| 第 6 章 | 221–274 | 复制 |
| 第 7 章 | 275–300 | 分片 |
| 第 8 章 | 301–368 | 事务 |
| 第 9 章 | 369–424 | 分布式系统的麻烦 |
| 第 10 章 | 425–474 | 一致性与共识 |
| 第 11 章 | 475–510 | 批处理 |
| 第 12 章 | 511–562 | 流处理 |
| 第 13 章 | 563–608 | 流式系统的哲学 |
| 第 14 章 | 609–626 | 做正确的事 |
| 术语表、索引、作者简介与版本说明 | 627–673 | 参考材料 |

第 1 章除数据系统架构的传统权衡外，还包含云与自建、云原生系统架构以及数据系统、法律与社会等小节；前言说明云原生思想贯穿全书，并补充了 GDPR 等法律背景[1]、[2]。

## 本地收录

本工作区把原 PDF 作为只读来源收录于 `sources/designing-data-intensive-applications/`：原件 673 页[2]，提取稿按 PDF 书签拆为 18 个文件[3]：`chapters/` 存放前置内容、14 个正文章节（第 1–626 页），`reference/` 存放术语表、索引与作者简介（第 627–673 页）。每个文件开头标注来源与页码范围，正文以 `<!-- page N -->` 标记 PDF 页序；全书共享图片放书籍文件夹根下的 `images/`，由章节稿相对引用[3]。引用原文时宜按页标记对照 PDF。

## 参考

1. [前置内容：版权页、目录与前言][c-ddia-front]（PDF 第 1–24 页）
2. [原书 PDF][c-ddia-pdf]（第 2 版，673 页）
3. [提取与校验说明][c-ddia-extraction]（目录结构、提取方式与已知留白）

[c-ddia-front]: ../sources/designing-data-intensive-applications/chapters/00-front-matter.md
[c-ddia-pdf]: ../sources/designing-data-intensive-applications/designing-data-intensive-applications.pdf
[c-ddia-extraction]: ../sources/designing-data-intensive-applications/extraction.md
