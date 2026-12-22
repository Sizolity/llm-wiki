# Introduction to Linear Algebra

> Gilbert Strang 的线性代数教材第 6 版英文影印本，以四种基本子空间与五种矩阵分解为主线，把向量、矩阵、正交性、特征值与数据应用串成一条路径。

**Introduction to Linear Algebra** 是 Gilbert Strang 撰写的线性代数教材，第 6 版由 Wellesley–Cambridge Press 出版[1]。本地收录的是清华大学出版社 2024 年获授权在中国大陆发行的英文影印版（English reprint edition），依据 2023 年英文原版，ISBN 978-7-302-66667-7，共 442 页 PDF[1]、[2]。作者在前言中把全书组织原则概括为矩阵的五种分解，并新增深度学习与从数据中学习的内容[1]。

## 版本信息

| 项目 | 内容 |
| --- | --- |
| 作者 | Gilbert Strang，麻省理工学院数学教授[1] |
| 版次 | 第 6 版（Sixth Edition）[1] |
| 英文原版 | Wellesley–Cambridge Press，2023 年[1] |
| 本地影印版 | 清华大学出版社，2024 年 7 月第 1 版，2024 年 12 月第 2 次印刷[1] |
| 影印版 ISBN | 978-7-302-66667-7[1] |
| 本地原件 | 442 页 PDF[2] |

## 五种分解

作者在前言中把五种矩阵分解列为全书的组织线索，按章节推进逐步引入[1]：

1. `A = CR`：由 `C` 中 `A` 的独立列与 `R` 中行组合得到所有列（第 1、2、4、6、7 章）；
2. `A = LU`：下三角 `L` 乘上三角 `U`，来自消元（第 2 章）；
3. `A = QR`：正交矩阵 `Q` 乘上三角 `R`（第 4 章）；
4. `S = QΛQᵀ`：对称矩阵的正交对角化（第 6 章）；
5. `A = UΣVᵀ`：奇异值分解（SVD），`U` 与 `V` 为正交矩阵，`Σ` 为对角矩阵（第 7 章）[1]。

作者称最后一种「最重要」，并指出即使读者在第 6 章之前跳过特征值与特征向量，也可先读第 7.1 节的奇异值分解[1]。

## 章节结构

全书共 10 章，另含 10 个附录与三类索引；下列印刷页码取自原书目录，本地 PDF 页序约为印刷页码加 11[1]：

### 基础与方程组（第 1–2 章）

1. **Vectors and Matrices**（向量与矩阵）：向量与线性组合、点积与长度角度、矩阵与列空间、矩阵乘法与 `A = CR`；
2. **Solving Linear Equations Ax = b**（求解线性方程组）：消元与回代、消元矩阵与逆矩阵、矩阵计算与 `A = LU`、置换与转置、导数与有限差分矩阵。

### 子空间与分解（第 3–7 章）

3. **The Four Fundamental Subspaces**（四个基本子空间）：向量空间与子空间、`Ax = 0` 的零空间、`Ax = b` 的完全解、独立性与基与维数、四个子空间的维数；
4. **Orthogonality**（正交性）：向量与子空间的正交、投影到直线与子空间、最小二乘逼近、正交基与 Gram–Schmidt、伪逆；
5. **Determinants**（行列式）：3 阶行列式与余子式、行列式的计算与使用、面积与体积；
6. **Eigenvalues and Eigenvectors**（特征值与特征向量）；
7. **The Singular Value Decomposition (SVD)**（奇异值分解）：奇异值与奇异向量、图像处理、主成分分析（PCA）。

### 变换、优化与数据（第 8–10 章）

8. **Linear Transformations**（线性变换）：线性变换的矩阵、基变换；
9. **Linear Algebra in Optimization**（优化中的线性代数）：最小二乘、反向传播与随机梯度下降、约束与拉格朗日乘子、线性规划与对偶；
10. **Learning from Data**（从数据中学习）：有监督学习函数、创建与实验、均值方差与协方差。

### 附录与索引

附录 1–10 覆盖 `AB` 与 `A+B` 的秩、矩阵分解的参数计数、数值线性代数的算法、方阵 Jordan 形、张量、矩阵问题的条件数、Markov 矩阵与 Perron–Frobenius、消元与分解、计算机图形学；末尾为方程索引、符号索引与主题索引[1]。

## 本地收录

本工作区把英文影印版原 PDF 作为只读来源收录于 `sources/linear-algebra-strang/`：原件 442 页[2]，提取稿按原书目录拆为 13 个文件[3]：`chapters/` 存放前置内容（第 1–11 页）与 10 个正文章节（第 12–410 页），`reference/` 存放附录与索引（第 411–442 页）。每个文件开头标注来源与页码范围，正文以 `<!-- page N -->` 标记 PDF 页序；全书共享图片放书籍文件夹根下的 `images/`，由章节稿相对引用[3]。引用原文时宜按页标记对照 PDF 或按印刷页码对照原书。

## 参考

1. [前置内容：版权页、目录与前言][c-strang-front]（PDF 第 1–11 页）
2. [原书 PDF][c-strang-pdf]（第 6 版英文影印版，442 页）
3. [提取与校验说明][c-strang-extraction]（目录结构、提取方式与已知留白）

[c-strang-front]: ../sources/linear-algebra-strang/chapters/00-front-matter.md
[c-strang-pdf]: ../sources/linear-algebra-strang/linear-algebra-strang.pdf
[c-strang-extraction]: ../sources/linear-algebra-strang/extraction.md
