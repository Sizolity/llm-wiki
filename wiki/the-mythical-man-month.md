# 人月神话（40 周年中文纪念版）

> 小弗雷德里克·布鲁克斯基于 IBM OS/360 开发经验撰写的软件工程文集，讨论大型编程项目的管理、概念完整性与「没有银弹」论断。

《人月神话》是 [美] 小弗雷德里克·布鲁克斯（Frederick P. Brooks, Jr.）所著的软件工程文集，40 周年中文纪念版由 UMLChina 翻译组汪颖翻译、清华大学出版社于 2015 年出版，ISBN 978-7-302-39264-4[1]。其英文底本为 Addison-Wesley 出版的 *The Mythical Man-Month: Essays on Software Engineering, Anniversary Edition*（1995 年，ISBN 978-0-201-83595-3）[1]。本地收录的中文纪念版 PDF 共 389 页[2]。

## 成书背景

布鲁克斯于 1964 年担任 IBM 的 OS/360 操作系统开发经理，1965 年离开 IBM 前往北卡罗来纳州 Chapel Hill 后，开始系统反思该项目在进度、成本与质量上的教训[1]。第 1 版序言写于 1974 年 10 月；20 周年纪念版序言写于 1995 年 3 月，他决定不对原版作实质修订，仅作少量修正并扩充新的回顾章节[1]。

## 核心观点

第 1 版序言将全书中心论点概括为：大型编程项目因人员分工而与小项目存在本质差别，管理的关键在于维持产品自身的概念完整性[1]。第 3 章提出「外科手术队伍」的组织方式，第 4 章围绕概念完整性讨论「贵族专制、民主政治和系统设计」的取舍[3]、[4]。

第 2 章指出人和月不能互换，进度与工作量不能混淆；对于可以分解但需要沟通的任务，增加人手会带来培训与交流负担，从而可能延长而非缩短进度[5]。

第 16 章重印 1986 年发表的论文《没有银弹：软件工程的根本和次要问题》，把软件活动区分为构造抽象概念结构的根本任务与将其映射到机器语言的次要任务，并断言 10 年内不会出现单项技术或管理突破，使生产率、可靠性或简洁性获得数量级提升；章末建议通过快速原型、有机更新与培养杰出概念设计人员来渐进改善[6]。第 17 章回应了对该论断的公开批评；第 18 章逐章列出原书观点的是非，第 19 章补充 20 年后的回顾，并说明新观点不再来自作者的工业界亲身经历，而是来自教学与同行反馈[1]、[7]、[8]。

## 章节结构

中文纪念版含前置内容、19 个正文章节、注解与参考文献及中文版附录；下表按 PDF 页序分段[1]、[2]：

| 部分 | 章节 | PDF 页 |
| --- | --- | --- |
| 前置内容 | 封面、版权、代序、20 周年纪念版序言、第 1 版序言与目录 | 1–20 |
| 项目管理与概念完整性 | 第 1–7 章（焦油坑、人月神话、外科手术队伍、贵族专制与民主政治、画蛇添足、贯彻执行、为什么巴比伦塔会失败） | 21–104 |
| 估算、工具与文档 | 第 8–15 章（胸有成竹、削足适履、提纲挈领、未雨绸缪、干将莫邪、整体部分、祸起萧墙、另外一面） | 105–200 |
| 没有银弹与回顾 | 第 16–19 章（没有银弹、再论「没有银弹」、观点的是与非、20 年后的《人月神话》及结束语） | 201–314 |
| 注解与参考文献 | 全书注解与引用文献 | 315–334 |
| 中文版附录 | 人月落地实战体验：名家谈人月、名著评人月与读者感言 | 335–389 |

## 本地收录

本工作区按书籍文件夹将原件与提取稿统一收于 `sources/the-mythical-man-month/`：PDF 原件 389 页[2]；提取稿共 22 个 Markdown 文件，其中 `chapters/` 收录前置内容与 19 个正文章节，`reference/` 收录注解与参考文献、中文版附录，全书共享的 49 张图片存于 `images/`，提取结论见 `extraction.md`[9]。原件为纯扫描图像，提取使用 OXR 官方 API 分 33 批完成，逐页保留 `<!-- page N -->` 标记；第 312、336、370 页为扫描空白页[9]。引用原文时宜按页标记对照 PDF。

## 参考

1. [前置内容：封面、版权、代序、序言与目录][c-front]（PDF 第 1–20 页）
2. [原书 PDF][c-pdf]（40 周年中文纪念版，389 页）
3. [第 3 章：外科手术队伍][c-ch3]（PDF 第 47–58 页）
4. [第 4 章：贵族专制、民主政治和系统设计][c-ch4]（PDF 第 59–70 页）
5. [第 2 章：人月神话][c-ch2]（PDF 第 31–46 页）
6. [第 16 章：没有银弹][c-ch16]（PDF 第 201–228 页）
7. [第 18 章：《人月神话》的观点：是与非][c-ch18]（PDF 第 251–276 页）
8. [第 19 章：20 年后的《人月神话》][c-ch19]（PDF 第 277–314 页）
9. [提取与校验说明][c-extraction]（目录结构、提取方式与已知留白）

[c-front]: ../sources/the-mythical-man-month/chapters/00-front-matter.md
[c-pdf]: ../sources/the-mythical-man-month/the-mythical-man-month.pdf
[c-ch3]: ../sources/the-mythical-man-month/chapters/03-the-surgical-team.md
[c-ch4]: ../sources/the-mythical-man-month/chapters/04-aristocracy-democracy-and-design.md
[c-ch2]: ../sources/the-mythical-man-month/chapters/02-the-mythical-man-month.md
[c-ch16]: ../sources/the-mythical-man-month/chapters/16-no-silver-bullet.md
[c-ch18]: ../sources/the-mythical-man-month/chapters/18-the-mythical-man-month-a-reply.md
[c-ch19]: ../sources/the-mythical-man-month/chapters/19-the-mythical-man-month-20-years-later.md
[c-extraction]: ../sources/the-mythical-man-month/extraction.md
