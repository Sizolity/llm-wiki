<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 381-430 | 第 10 章 域的赋值 | engine: OXR API -->

<!-- page 381 -->

# 第十章 域的赋值

按后见之明，赋值在域论中是自然的对象，例如

◇ 给定了素数 $p$, 对域 $\mathbb{Q}$ 的任意元素 $x\neq0$ 可以考虑 $p$ 在其素因子分解中出现的次数 $v_{p}(x)$, 另外定义 $v_{p}(0)=\infty$;

◇ 类似地, 对于 Riemann 曲面 $X$ 上的一点 $x$ 及 $X$ 上的亚纯函数 $f$, 可考虑 $f$ 在 $x$ 处的消没次数 $v_{x}(f)\in\mathbb{Z}\sqcup\{\infty\}$.

推而广之，赋值论考虑满足一定条件的函数 $v:A\to\Gamma\sqcup\{\infty\}$，其中 $A$ 是交换环而 $\Gamma$ 是全序交换群（例如加法群 $\mathbb{Z}$，$\mathbb{R}$）。容许一般的全序交换群是 Krull 的创见，最常见的 $\Gamma\subset\mathbb{R}$ 情形则称为秩 1 赋值。赋值自然地引向拓扑结构，极限和完备性，如 $p$-进数域 $\mathbb{Q}_{p}$ 正是 $\mathbb{Q}$ 对 $v_{p}$ 的完备化。完备化为域论的研究提供了一系列解析工具，譬如多项式求根时使用的 Hensel 引理（定理 10.8.4）。这些概念在代数数论和代数几何中顺理成章，本书只予以粗浅的介绍。

涵摄秩 1 赋值而稍加广泛的概念是绝对值, 譬如对 $\mathbb{Q}$ 可取 $|\cdot|_{p}:=p^{-v_p(\cdot)}$ ($p$ 为素数) 或寻常的绝对值 $|\cdot|_{\infty}$, 相关的分类定理是优美而富于技巧的.

本章最后介绍的 Witt 向量是将特征 $p>0$ 的完全域提升到特征 0 的有力工具, 应用包括了代数几何中特征 $p$ 代数簇的上同调理论等等. 它的原初设想很自然: 如何从 $p$-进制展开来理解 $\mathbb{Q}_{p}$ 及其非分歧扩张的代数结构? E. Witt 对此作出了初等又精妙的回答.

# 阅读提示

首先 §10.1 是一些关于拓扑的预备知识和定义, 如读者对完备化已有很好的掌握则可略过, 借机学习 Cartan 的滤子语言也不无益处. 我们在 §10.2 和 §10.3 探讨取值在一般全序交换群 $\Gamma$ 中的赋值, 亦即 Krull 赋值, 然而在许多应用中只需要秩 1 情形.

<!-- page 382 -->

§10.4 旨在讨论绝对值及其分类. 随后 §10.5 把焦点转向环 $K^{\circ}\langle t\rangle$, 或者按几何视角即单位闭圆盘的情形; 这是非 Archimedes 解析几何的基本样板, 同时是一窥赋值论面貌的有趣例子.

赋值延拓的讨论 (§10.6 和 §10.7) 较冗长而且需要技巧, 尤其是在非完备的情形, 尽管成果终归是单纯的. 相关理论常见于代数数论的教科书, 如 [62]; 在此之所以不避重复地研究, 主要缘于我们认为这是自然的理势. 请读者按自己的兴趣和时间来斟酌. 相关讨论参考了 [28, Chapter XII] 和 [35, Chapter II] 的进路.

# 10.1 滤子

滤子的概念肇端于 H. Cartan, 详述见 [4]. 它用于收敛性和完备化的探究是一套特别精练的语言, 在数理逻辑领域也多有应用. 本节需要点集拓扑学的一些基础知识.

定义 10.1.1 非空集 $X$ 上的一个滤子意谓具以下条件的子集族 $\mathfrak{F}\subset P(X),\mathfrak{F}\neq\varnothing$:

F.1 若 $A,B\in\mathfrak{F}$, 则 $A\cap B\in\mathfrak{F}$ (向下封闭性);

F.2 若 $A\in\mathfrak{F}$ 而 $X\supset A'\supset A$，则 $A'\in\mathfrak{F}$ (向上封闭性);

$\mathbf{F.3}\varnothing\notin\mathfrak{F}.$

若子集族 $\mathfrak{B}\neq\varnothing$ 具较弱的条件如下, 则称之为 $X$ 上的滤子基:

FB.1 若 $A,B\in\mathfrak{B}$, 则存在 $C\in\mathfrak{B}$ 使得 $C\subset A\cap B$,

FB.2 $\varnothing\notin\mathfrak{B}$.

对于滤子基 $\mathfrak{B}$, 称 $\mathfrak{F}:=\{F\subset X:\exists B\in\mathfrak{B},F\supset B\}$ 为 $\mathfrak{B}$ 生成的滤子, 而称 $\mathfrak{B}$ 为 $\mathfrak{F}$ 的一个基. 若 $\mathfrak{F}\subset\mathfrak{F}'$ 皆是 $X$ 上的滤子, 则称 $\mathfrak{F}'$ 是 $\mathfrak{F}$ 的加细.

例 10.1.2 设 $(x_{k})_{k=1}^{\infty}$ 为 $X$ 中的序列. 定义 $\mathfrak{F}$ 为全体满足下述条件之子集 $E\subset X$

$$
\exists N\geq1,k\geq N\implies x_{k}\in E.
$$

易对 $\mathfrak{F}$ 验证滤子的条件; 全体形如 $\{x_{k},x_{k+1},\ldots\}$ 的子集 ($k\geq N$ 任取, 其中 $N\geq1$ 是某个选定的整数) 则构成 $\mathfrak{F}$ 的基.

例 10.1.3 设 $X$ 为拓扑空间. 对每个 $x\in X$ 取 $\mathfrak{N}_{x}$ 为 $x$ 的全体邻域: 请回忆 $E\subset X$ 是 $x$ 的邻域相当于存在开集 $U$ 使得 $x\in U\subset E$. 易见 $\mathfrak{N}_{x}$ 构成 $X$ 上的滤子. 点集拓扑学中所谓 $x$ 的邻域基 (见 [57, 定义 2.6.3]) 无非是滤子 $\mathfrak{N}_{x}$ 的基.

<!-- page 383 -->

事实上 $\{\mathfrak{N}_{x}:x\in X\}$ 完全确定了 $X$ 的拓扑结构, 这是因为 $V\subset X$ 为开集当且仅当 $V$ 是它每一点的邻域. 甚至能证明给定 $X$ 上的拓扑相当于给定一族滤子 $\{\mathfrak{N}_{x}:x\in X\}$, 使得对每个 $x$ 皆有

◇ 若 $E\in\mathfrak{N}_{x}$, 则 $x\in E$;

若 $E\in\mathfrak{N}_{x}$, 则存在 $F\in\mathfrak{N}_{x}$ 使得 $F\subset E$ 且 $y\in F\implies E\in\mathfrak{N}_{y}$.

对应关系由 $\mathfrak{N}_{x}=\{E:x\text{ 的邻域}\}$ 刻画. 详见 [57, 定理 2.2.3]. 因此拓扑结构亦可用滤子的语言改写. 我们马上会看到这套进路的长处.

回顾定义 4.10.1 谈及的拓扑群. 本节只考虑 Hausdorff 交换拓扑群, 群运算写作加法. 这些群构成范畴 TopAb, 其态射取作连续群同态. 准此要领, 可以得到 Hausdorff 拓扑环范畴 TopRing 和 Hausdorff 拓扑域范畴 TopField; 对于拓扑域, 我们要求乘法取逆 $K^{\times}\to K^{\times}$ 也是连续的. 进一步, 还可以谈论拓扑环上的拓扑模.

以下固定拓扑空间 $X$，相应的邻域滤子仍记为 $\mathfrak{N}_{x}$，$x\in X$。根据例 10.1.2，任意序列 $(x_{k})_{k=1}^{\infty}$ 都生成 $X$ 上的滤子，而 $X$ 上的滤子可视作序列的某种推广。

▷ 收敛性 称 $X$ 上的滤子基 $\mathfrak{F}$ 收敛于 $x\in X$, 如果每个 $x$ 的邻域都包含某个 $F\in\mathfrak{F}$, 写作 $\mathfrak{F}\to x$; 当 $\mathfrak{F}$ 是滤子时, 这等价于 $\mathfrak{F}$ 是 $\mathfrak{N}_{x}$ 的加细. 此时 FB.1 蕴涵 $x$ 属于每个 $F\in\mathfrak{F}$ 的闭包. 请读者检查这一切和序列情形是兼容的.

▷ 分离性 空间 X 是 Hausdorff 空间当且仅当每个滤子至多收敛到一个点.

▷ 连续性 对于函数 $f:X\to Y$ 和 $X$ 上的滤子 $\mathfrak{F}$, 置

$$
f\mathfrak{F}:=\{F\subset Y:\exists E\in\mathfrak{F},F\supset f(E)\},
$$

这是 $Y$ 上的滤子 (理由: $f(A)\cap f(B)\supset f(A\cap B)$). 事实: $f$ 连续当且仅当对每个 $x\in X$ 都有 $(\mathfrak{F}\to x)\Longrightarrow(f\mathfrak{F}\to f(x)).$

▷ Cauchy 滤子 设 $(A,+)$ 是 Hausdorff 交换拓扑群, 此时

$$
\mathfrak{N}_{0}+x=\mathfrak{N}_{x}=x+\mathfrak{N}_{0},\quad-\mathfrak{N}_{0}=\mathfrak{N}_{0}.
$$

称 $A$ 上的滤子 $\mathfrak{F}$ 是 Cauchy 滤子, 如果对任何邻域 $U\in\mathfrak{N}_{0}$ 皆存在 $E\in\mathfrak{F}$ 使得

$$
E-E:=\{x-y:x,y\in E\}\subset U.
$$

以同样性质定义 Cauchy 滤子基, 它们生成 Cauchy 滤子.

(a) 由定义立见 Cauchy 滤子的加细仍是 Cauchy 滤子.

(b) 对于任意 $x\in A$, 邻域族 $\mathfrak{N}_{x}$ 是 Cauchy 滤子: 诚然, 根据群运算的连续性, 对给定的 $U$ 可取 $E_{0}\in\mathfrak{N}_{0}$ 使得 $E_{0}-E_{0}\subset U$, 从而 $E:=x+E_{0}\in\mathfrak{N}_{x}$ 满足于 $E-E=E_{0}-E_{0}\subset U$.

<!-- page 384 -->

(c) 综上，收敛滤子 $\mathfrak{F}$ 必为 Cauchy 滤子，因为此时 $\mathfrak{F}$ 是某 $\mathfrak{N}_{x}$ 的加细.

此外，拓扑群的连续同态 $f:A\to B$ 映任意 Cauchy 滤子 $\mathfrak{F}$ 为 Cauchy 滤子 $f\mathfrak{F}$: 给定 $0\in B$ 的邻域 $V$，以 $f$ 的连续性取 $0\in A$ 的邻域 $U$ 使得 $f(U)\subset V$，再取 $E\in\mathfrak{F}$ 使得 $E-E\subset U$，于是 $F:=f(E)\in f\mathfrak{F}$ 满足

$$
F-F=f(E-E)\subset f(U)\subset V.
$$

同样地, 请读者验证这一切兼容于 Cauchy 序列的经典概念.

完备性 如果交换拓扑群 $A$ 中的每个 Cauchy 滤子都收敛, 则称 $A$ 是完备的. 一般只对 Hausdorff 空间探讨完备性.

若对所有 $x\in X$，滤子 $\mathfrak{N}_{x}$ 皆有可数基，则称 $X$ 满足第一可数公理。这类例子包括了习见的度量空间 $(X,d)$，因所有以 $x$ 为球心，$d$-半径为 $\frac{1}{2},\frac{1}{3},\ldots$ 的开球给出一族可数基。在第一可数公理下，前述拓扑性质的刻画中可以用序列代替滤子，这是点集拓扑的标准知识，详参 [57, §5.1]。

对于 Hausdorff 交换拓扑群 $A$, 其完备化指的是范畴 $\mathsf{TopAb}$ 中的一个态射 $\iota:A\to\hat{A}$, 满足于

(CO.1) $\iota:A\to\iota(A)$ 为同胚,

(CO.2) $\iota(A)\subset\hat{A}$ 稠密,

(CO.3) $\hat{A}$ 在 Cauchy 滤子意义下完备.

命题 10.1.4 将证明这组性质唯一刻画了 $(\hat{A},\iota)$. 存在性的构造在 §4.10 已有勾勒, 以下则改以滤子处理, 大体遵循 [41, §8] 的进路, 读者亦可参阅 [4, Chapitre III]. 受篇幅和主题限制, 繁琐的验证将会略去.

1. 首先, 对任意 $A$ 上的滤子基 $\mathfrak{B}$ 定义

$$
\hat{\mathfrak{B}}:=\text{由滤子基 }\{B+U:B\in\mathfrak{B},U\ni0:\text{开邻域}\}.\tag{10.1}
$$

若 $\mathfrak{B}$ 是 Cauchy 滤子 $\mathfrak{F}$ 的基, 则 $\hat{\mathfrak{B}}$ 给出包含于 $\mathfrak{F}$ 的最小的 Cauchy 滤子, 这样得到的滤子可称作极小 Cauchy 滤子.

2. 取特例 $\mathfrak{B}=\{\{x\}\}$ 则有 $\hat{\mathfrak{B}}=\mathfrak{N}_{x}$, 故 $\mathfrak{N}_{x}$ 都是极小 Cauchy 滤子. 今定义

$$
\iota:A\longrightarrow\hat{A}:=\{\mathfrak{F}:A\text{ 上极小 Cauchy 滤子}\}
$$

$$
x\longmapsto\hat{x}=\mathfrak{N}_{x}.
$$

对极小 Cauchy 滤子 $\mathfrak{F},\mathfrak{G}$ 可构作 Cauchy 滤子基 $\{F+G:F\in\mathfrak{F},G\in\mathfrak{G}\}$ 和 $\{-F:F\in\mathfrak{F}\}$; 再以 (10.1) 析取相应的极小 Cauchy 滤子, 便在 $\hat{A}$ 上定义出交换群结构. 这使 $\iota$ 变为群同态. 由于 $A$ 是 Hausdorff 空间, $\iota$ 是单射. 不难验证 $\hat{0}:=\mathfrak{N}_{0}$ 是 $(\hat{A},+)$ 的幺元.

<!-- page 385 -->

3. 赋予 $\hat{A}$ 拓扑如下. 对于滤子 $\hat{x}\in\hat{A}$ 及每个 $U\in\hat{x}$, 定义

$$
U^{\dagger}:=\{\mathfrak{F}\in\hat{A}:U\in\mathfrak{F}\},\quad\mathfrak{N}_{\hat{x}}:=\{U^{\dagger}:U\in\hat{x}\};\tag{10.2}
$$

向上封闭性表明 $U\subset V\implies U^{\{\dagger\}}\subset V^{\{\dagger\}}$. 如是确定了 $\hat{A}$ 的拓扑群结构, 使得 $\mathfrak{N}_{\hat{x}}$ 给出 $\hat{x}$ 的邻域基. 此外, 既然 $\hat{A}$ 中的 Cauchy 滤子极小, 我们有 $\bigcap_{U\in\mathfrak{N}_0}U^{\{\dagger\}}=\{\mathfrak{F}\in\hat{A}:\mathfrak{F}\supset\mathfrak{N}_{0}\}=\{\hat{0}\}$, 于是从 (4.10) 立见 $\hat{A}$ 是 Hausdorff 空间.

4. 必须验证 $\iota$ 给出同胚 $A\to\iota(A)$. 考虑 $x\in X$ 的开邻域 $U\in\hat{x}=\mathfrak{N}_{x}$; 显见 $\iota^{-1}(U^{\{\dagger\}})=\{y:U\in\mathfrak{N}_{y}\}=U$, 由此可导出 $\iota$ 是同胚. 进一步证 $\iota(A)$ 之稠密性如下. 取定 Cauchy 滤子基 $\mathfrak{B}$, 构造 $\hat{\mathfrak{B}}$ 并考虑其邻域 $U^{\{\dagger\}}(U\in\hat{\mathfrak{B}})$; 须证明 $U^{\{\dagger\}}\cap\iota(A)\neq\varnothing$. 无妨设 $U=B+V$, 其中 $B\in\mathfrak{B}$ 而 $V\ni0$ 是 $A$ 中邻域. 对任意 $b\in B$, 从 $b+V\subset U$ 推出 $U\in\mathfrak{N}_{b}$, 亦即 $\iota(b)\in U^{\{\dagger\}}$.

5. 最后谈谈完备性: 设 $\hat{\mathfrak{F}}$ 为 $\hat{A}$ 上的 Cauchy 滤子, 置

$$
\mathfrak{G}_{0}:=\left\{U\subset A:U\neq\varnothing,U^{\dagger}\in\hat{\mathfrak{F}}\right\},\text{见(10.2).}
$$

可以证明 $\mathfrak{G}_{0}$ 是 $A$ 上的 Cauchy 滤子基, 并且 $\hat{\mathfrak{F}}$ 收敛于相应的极小 Cauchy 滤子 $\mathfrak{G}\in\hat{A}$.

进一步假定 $A$ 是拓扑环, 乘法映射写作 $m$. 这时拓扑环的结构可以延拓到 $\hat{A}$ 上, 而且 $A$ 交换当且仅当 $\hat{A}$ 交换. 要点在于证明若 $\mathfrak{F},\mathfrak{G}$ 为 $A$ 上的 Cauchy 滤子基, 则其像 $m(\mathfrak{F},\mathfrak{G})$ 亦然. 细观等式

$$
x'y' - xy = (x' - x)y_1 + x_1(y' - y) + (x' - x)(y' - y_1) + (x - x_1)(y' - y).
$$

给定充分小的邻域 $0\in W\subset A$，只要 $x,x'$（或 $y,y'$）取自 $\mathfrak{F}$（或 $\mathfrak{G}$）中充分小的子集 $F$（或 $G$），便可确保 $(x'-x)(y'-y)\in W$。再取 $(x_{1},y_{1})\in F\times G$ 则有 $(x'-x)(y'-y_{1})+(x-x_{1})(y'-y)\in W+W$。今固定 $(x_{1},y_{1})$，应用乘法连续性可取到 $F\supset F^{\dagger}\in\mathfrak{F}$ 和 $G\supset G^{\dagger}\in\mathfrak{G}$ 使得当 $x,x'\in F^{\dagger}$，$y,y'\in G^{\dagger}$ 时 $(x'-x)y_{1}\in W$，$x_{1}(y'-y)\in W$。综之，$x'y'-xy\in4W$，这就说明 $m(\mathfrak{F},\mathfrak{G})$ 是 Cauchy 滤子基。

命题 10.1.4 完备化 $\iota:A\to\hat{A}$ 具备如下泛性质：对任意完备的 Hausdorff 交换拓扑群 $B$ 以及 TopAb 中态射 $f:A\to B$，存在唯一的态射 $\hat{f}:\hat{A}\to B$ 使下图交换

![](../images/9d857f389102185a83ab18fd.png)

当 $A$ 给定, 如是资料 $(\hat{A},\iota)$ 在差一个唯一同构的意义下是唯一的, 称为 $A$ 的完备化. 此断言对范畴 TopRing 仍成立.

<!-- page 386 -->

证明 下面只用性质 $\mathbf{CO.1}-\mathbf{CO.3}$, 无涉 $(\hat{A},\iota)$ 的具体造法. 关于 $(\hat{A},\iota)$ 的唯一性是范畴论的一般原理, 见 §2.4. 给定 $\hat{x}\in\hat{A}$, 关于 $\iota$ 的条件确保 $\{\iota^{-1}(U):U\in\mathfrak{N}_{\hat{x}}\}$ 生成一个 $A$ 上的 Cauchy 滤子 $\mathfrak{N}_{\hat{x}}^{\flat}$, 故 $B$ 完备 Hausdorff 和 $f$ 连续蕴涵 $f\mathfrak{N}_{\hat{x}}^{\flat}$ 有唯一的极限 $\hat{f}(\hat{x})$, 而且易见 $\hat{f}\iota=f$. 基于此构造, 我们顺带得出 $\hat{f}(\hat{x})$ 属于每个 $f(\iota^{-1}(U))$ 在 $B$ 中的闭包, $U\in\mathfrak{N}_{\hat{x}}$.

接着说明以上定义的 $\hat{f}$ 连续，至于 $\hat{f}$ 的唯一性则是稠密性的立即结论。设 $V$ 为 $y:=\hat{f}(\hat{x})$ 的邻域，上一段说明存在开的 $U\in\mathfrak{N}_{\hat{x}}$ 使得 $f(\iota^{-1}(U))\subset V$，我们希望证明 $\hat{f}(U)\subset V$。又因为 $U$ 是它每个元素的邻域，上段给出 $\hat{f}(U)$ 包含于 $f(\iota^{-1}(U))$ 的闭包，故包含于 $V$ 的闭包。但引理 4.10.2 断言 $y$ 有一组闭邻域基，明所欲证。

特别地，若 $f:A\to B$ 是 TopAb 或 TopRing 中的态射，应用泛性质于合成态射 $A\xrightarrow{f}B\to\hat{B}$，立见存在唯一的 $\hat{f}$ 使图表 $A\xrightarrow{f}B$ $\downarrow\quad\downarrow$ 交换。称此为完备化的函子性：以 $\hat{A}\xrightarrow{\hat{f}}\hat{B}$

交换群情形为例, $A\mapsto\hat{A}$ 确定了从 TopAb 到完备群所成之全子范畴 ComTopAb 的一个函子.

一般而言, 拓扑域 $K$ 作为环的完备化 $\hat{K}$ 未必是域, 反例见 [41, Example 8.59]. 使 $\hat{K}$ 为拓扑域的必要条件显然有

$$
\begin{array}{c}K^{\times}\xrightarrow{\sim}K^{\times}\\\cup\\\ x\longmapsto x^{-1}\end{array}\text{ 连续地延拓为 }\quad\hat{K}\setminus\{0\}\to\hat{K}\setminus\{0\}.\tag{10.3}
$$

这也是充分条件, 因为等式 $x^{-1}x=1=xx^{-1}$ 按连续性延拓到 $\hat{K}$, 亦见 [4, III.6, Proposition 7]. 当拓扑结构来自赋值或绝对值时 (10.3) 总成立, 这是 §10.3 和 §10.4 将探讨的课题.

# 10.2 Krull 赋值与完备化

本节讨论的环均为非零交换环. 且先从例 8.1.3 的两个案例管窥赋值的大要.

例 10.2.1 $(p-$进数) 域 $\mathbb{Q}$ 上通常的拓扑结构源于绝对值函数给出的度量，数论上常记为 $|\cdot|_{\infty}$：两有理数 $x,y$ 相接近意谓 $|x-y|_{\infty}\ll1$。一般而言，$\mathbb{Q}$ 上的绝对值意谓满足 (a) $|x|\geq0$ 且 $|x|=0\iff x=0$，(b) $|xy|=|x||y|$，(c) 三角不等式 $|x+y|\leq|x|+|y|$ 的实值函数。从绝对值衍生 $\mathbb{Q}$ 的度量 $d(x,y)=|y-x|$，从而赋 $\mathbb{Q}$ 以拓扑。今给定素数 $p$，我们欲在 $\mathbb{Q}$ 上定义另一个绝对值 $x\mapsto|x|_{p}\in\mathbb{R}_{\geq0}$，使得

$$
x\text{“接近”}y\iff|x-y|_{p}\ll1\iff x-y\in p^{n}\cdot\frac{r}{s},\quad n\gg0,(p,s)=1.
$$

<!-- page 387 -->

为此, 定任意 $a\in\mathbb{Z}$ 的 $p$-进赋值为

$$
v_{p}(a):=\sup\{n\in\mathbb{Z}:a\in p^{n}\mathbb{Z}\},\quad v_{p}(0)=\infty.
$$

约定 $x+\infty=\infty$ 无伤大雅, 于是 $v_{p}(ab)=v_{p}(a)+v_{p}(b)$, 并且此式将 $v_{p}$ 自然地延拓到 $\mathbb{Q}\to\mathbb{Z}\sqcup\{\infty\}$. 它给出 $p$-进绝对值

$$
|x|_{p}:=p^{-v_p(x)},|0|_{p}=p^{-\infty}:=0.
$$

不难验证 $v_{p}(x+y)\geq\min\{v_{p}(x),v_{p}(y)\}$，相应地 $|x+y|_{p}\leq\max\{|x|_{p},|y|_{p}\}\leq|x|_{p}+|y|_{p}$，称作强三角不等式。综上可见 $|\cdot|_{p}$ 确为 $\mathbb{Q}$ 上的绝对值，或者说提供了“距离”的一种度量。特别地，分析学中 Cauchy 列的概念对 $|\cdot|_{p}$ 依然适用；仿照从 $\mathbb{Q}$ 造 $\mathbb{R}$ 的手法，可作完备化

$$
\mathbb{Z}\rightsquigarrow\mathbb{Z}_{p},\quad\mathbb{Q}\rightsquigarrow\mathbb{Q}_{p}.
$$

它们仍分别带有环和域的结构, $v_{p}$ (或 $|\cdot|_{p}$) 也仍有定义. 譬如 $\lim_{k\to\infty}p^{k}=0$, 而序列 $1+p+\cdots+p^{n}=\frac{1-p^{n+1}}{1-p}$ 在 $\mathbb{Z}_{p}$ 中收敛于 $(1-p)^{-1}$.

如仔细梳理上述构造 (见命题 10.3.5), 可知 $\mathbb{Z}_{p}$ 正是例 5.5.6 用环论语言构作的 $p$-进整数环, 而 $\mathbb{Q}_{p}$ 则等同于 $\mathbb{Z}_{p}$ 的分式域; 事实上 $\mathbb{Z}_{p}=\{x\in\mathbb{Q}_{p}:v_{p}(x)\geq0\}$. 这套想法是 K. Hensel 于 1897 年首次提出的. 对于 $\mathbb{Q}$ 的有限扩张, 以素理想代替素数也会有类似结果. 关于 $p$-进数一词, 在 §10.9 将有合理的解释.

例 10.2.2 今考虑一元有理函数域 $\mathbb{C}(t)$. 引进复一维射影空间 $\mathbb{P}^{1}:=\mathbb{C}\sqcup\{\无穷远点\}$, 或 $\triangleright$ Riemann 球面, 这是复变函数论的基本舞台. 对于任意 $x\in\mathbb{P}^{1}$ 定义赋值 $f\mapsto v_{x}(f)$ 为 $f\in\mathbb{C}(t)$ 在 $x$ 处的消没次数, 亦即

$$
f(t)=a_{k}(t-x)^{k}+高次项,\quad k=v_{x}(f),\ a_{k}\in\mathbb{C}\setminus\{0\}.
$$

当 $x$ 为无穷远点时定义 $v_{x}(f/g)=\deg g-\deg f$ (思之). 如此一来, $v_{x}:\mathbb{C}(t)\to\mathbb{Z}\sqcup\{\infty\}$ 也具有和前述 $p$-进赋值相似的性质, 不妨取 $x=0$, 对绝对值 $|\cdot|_{x}:=e^{-v_x(\cdot)}$ 作完备化得到

$\mathbb{C}(t)\rightsquigarrow\text{Laurent 级数环 }\mathbb{C}(\left(t\right)),\quad\mathbb{C}[t]\rightsquigarrow\text{形式幂级数环 }\mathbb{C}[t].$

推而广之, 考虑任意紧 Riemann 曲面 $X$ 的亚纯函数域 $\mathbb{C}(X)$, 及其在 $x\in X$ 处的消没次数 (在局部坐标下定义), 依然会有类似的理论.

现在来定义一般的赋值. 首先, 所赋之 “值” 必须落在一个全序交换群 $\Gamma$ 中. 本章习惯用加法表示 $\Gamma$ 的二元运算, 标准例子是 $\mathbb{R}$ 及其加法子群.

定义 10.2.3 全序交换群意谓一个交换群 $(\Gamma,+)$ 配上子集 $P\subset\Gamma$, 满足于

<!-- page 388 -->

◇ $\Gamma=P\sqcup\{0\}\sqcup(-P)$,

◇ $P+P\subset P$.

由此确定了 $\Gamma$ 上的全序: $x<y\iff y-x\in P$, 而且 $P=\{x\in\Gamma:x>0\}$. 所以给定 $(\Gamma,P)$ 相当于给定 $(\Gamma,\leq)$.

全体全序交换群对保序同态构成一范畴, 依此可以谈论全序交换群的同构和嵌入等等.
以下性质对任意全序交换群 $\Gamma$ 皆成立:

◇ $x\leq x',y\leq y'$ 蕴涵 $x+y\leq x'+y'$;

◇ $x\leq0\iff(-x)\geq0$;

◇ Γ 无挠: $(n\in\mathbb{Z}_{\geq1})\wedge(nx=0)\implies x=0$, 这是因为 $x>0$ (或 $x<0$) 将导致 $nx>0$ (或 $nx<0$).

为了行文方便, 我们习惯将 $\Gamma$ 延拓为全序集 $\Gamma\sqcup\{\infty\}$, 使得 $\forall x\in\Gamma,x<\infty$, 并将 $\Gamma$ 的加法扩展为 $\forall x,x+\infty=\infty$.

定义 10.2.4 (W. Krull) 设 $A$ 为环, $(\Gamma,\leq)$ 为全序交换群. 环 $A$ 上以 $\Gamma$ 为值群的赋值意谓满足下述性质之映射 $v:A\to\Gamma\sqcup\{\infty\}$

$$
v(xy)=v(x)+v(y),\quad x,y\in A,\tag{10.4}
$$

$$
v(x+y)\geq\min\{v(x),v(y)\},\tag{10.5}
$$

$$
v(1)=0,\quad v(0)=\infty.\tag{10.6}
$$

此外, 我们要求 $v(A)\smallsetminus\{\infty\}$ 生成群 $\Gamma$. 若存在全序交换群的嵌入 $\Gamma\hookrightarrow\mathbb{R}$, 则称 $v$ 为秩 $1$ 赋值.

秩1一词关乎值群的秩,习题中将有说明.

请验证例 10.2.1 中的 $v_{p}:\mathbb{Q}\to\mathbb{Z}\sqcup\{\infty\}$ 确实满足赋值的条件. 在秩 1 赋值的情形下, 可以取 $q\in\mathbb{R}_{>1}$ 并定义 $|\cdot|:=q^{-v(\cdot)}$, 从而将赋值的定义转译为 $|xy|=|x||y|$, $|1|=1$, $|0|=0$ 和强三角不等式 $|x+y|\leq\max\{|x|,|y|\}$; 我们将在 §10.4 详细讨论这一视角, 见命题 10.4.2.

当然, 以乘法记 $\Gamma$ 的群运算, 倒转序结构并以符号 $0$ 代替 $\infty$ 也有类似效果, 许多文献就是这么表述的. 但这只是改变记号, 关键在于值群的结构.

引理 10.2.5 设 $v:A\to\Gamma\sqcup\{\infty\}$ 为赋值.

(i) 若 $x\in A^{\times}$, 则 $v(x^{-1})=-v(x)\in\Gamma$;

(ii) 单位根的赋值恒为零: 若 $y^{n}=1$ ($n\geq1$), 则 $v(y)=0$, 特别地 $v(-1)=0$;

(iii) $v^{-1}(\infty)=\{x\in A:v(x)=\infty\}\subsetneq A$ 是素理想;

证明 对于 (i), 应用 $v(x^{-1})+v(x)=v(1)=0$. 对 (ii) 则利用 $\Gamma$ 的无挠性. 性质 $x+\infty=\infty$, (10.4) 和 (10.5) 共同给出 (iii). $\square$

<!-- page 389 -->

由此知 $v$ 分解为 $A/v^{-1}(\infty)\xrightarrow{v}\Gamma\sqcup\{\infty\}$; 故研究赋值的一般性质时经常假定 $v^{-1}(\infty)=\{0\}$.

不等式 (10.5) 实际蕴涵更强的性质.

引理 10.2.6 设 $v:A\to\Gamma\sqcup\{\infty\}$ 为赋值, 则对任意 $n\geq1$ 皆有

$$
v(x_{1}+\cdots+x_{n})\geq\min\{v(x_{1}),\ldots,v(x_{n})\},\quad x_{1},\ldots,x_{n}\in A.
$$

若存在 $i$ 使得 $j\neq i\Longrightarrow v(x_{j})>v(x_{i})$, 则 $v(x_{1}+\cdots+x_{n})=v(x_{i})$.

证明 第一个断言容易从 $n=2$ 情形递归地导出. 今设 $\{v(x_{j})\}_{j=1}^{n}$ 仅对下标 $i$ 取极小值, $n\geq2$. 置 $x:=x_{i}$, $y:=\sum_{j\neq i}x_{j}$. 于是 $v(y)\geq\min\{v(x_{j}):j\neq i\}>v(x)$. 假若 $v(x_{1}+\cdots+x_{n})=v(x+y)>v(x)$, 则从

$$
v(x)=v(x+y-y)\geq\min\{v(x+y),v(-y)\}=\min\{v(x+y),v(y)\}>v(x)
$$

导出矛盾.

赋值 $v$ 诱导出 $A$ 上的拓扑结构: 对照本节伊始的例子, 合理的方法是从

$$
U_{\epsilon}:=\{x\in A:v(x)>\epsilon\},\quad\epsilon\in\Gamma
$$

入手. 由 $v$ 的基本性质即刻导出 $U_{\epsilon}+U_{\eta}\subset U_{\min\{\epsilon,\eta\}}$, $U_{\epsilon}U_{\eta}\subset U_{\epsilon+\eta}$ 和 $-U_{\epsilon}=U_{\epsilon}$. 所以 $A$ 具有拓扑结构使得

◇在0点的一组邻域基由诸$U_{\epsilon}$给出;

◇ 环论运算 $(x,y)\mapsto x+y$, $(x,y)\mapsto xy$ 和 $x\mapsto-x$ 都是连续映射;

◇ $\bigcap_{\epsilon}U_{\epsilon}=v^{-1}(\infty)$.

第二条表明 $A$ 实为拓扑环. 第三条加上 (4.10) 则表明 $A$ 是 Hausdorff 空间当且仅当 $v^{-1}(\infty)=\{0\}$. 今后我们总假设 $v^{-1}(\infty)=\{0\}$.

引理 10.2.7 对于任意 $\gamma\in\Gamma$, 子集 $\{x\in A:v(x)=\gamma\}$ 为开集; $\{x\in A:v(x)\geq\gamma\}$ 和 $\{x\in A:v(x)>\gamma\}$ 皆是既开又闭的.

证明 引理 10.2.6 给出 $\{x:v(x)=\gamma\}=\bigcup_{x:v(x)=\gamma}(x+U_{\gamma})$，故为开集。同理可知 $\{x:v(x)\geq\gamma\}$ 为开，由 $\{x:v(x)\geq\gamma\}=A\smallsetminus\bigcup_{\eta<\gamma}\{x:v(x)=\eta\}$ 和 $\{x:v(x)>\gamma\}=A\smallsetminus\bigcup_{\eta\leq\gamma}\{x:v(x)=\eta\}$ 立得第二个断言。□

进一步考察 $A$ 上的拓扑及其完备化. 当 $\Gamma\subset\mathbb{R}$ (秩 1 赋值) 时 $|\cdot|:=e^{-v(\cdot)}$ 赋予 $A$ 度量空间结构 $d(x,y)=|x-y|$; 特别地 $A$ 满足拓扑学中的第一可数公理, 其拓扑性质可以用序列的收敛性来描述, 习见的完备化理论这时可以直接套用.

以下采用 §10.1 介绍的滤子理论过渡到一般情形. 首先利用命题 10.1.4 在范畴 TopRing 中构作完备化 $\iota:A\hookrightarrow\hat{A}$. 第二步是将 $v:A\to\Gamma\sqcup\{\infty\}$ 延拓为赋值

<!-- page 390 -->

$\hat{v}:\hat{A}\to\Gamma\sqcup\{\infty\}$, 为此需要以下引理.

引理 10.2.8 设 $\mathfrak{F}$ 是 $A$ 上的一个 Cauchy 滤子, 以下两种情况必居其一:

(i) 存在 $F\in\mathfrak{F}$ 和 $\gamma\in\Gamma$, 使得 $x\in F\implies v(x)=\gamma$;

(ii) 对每个 $\gamma\in\Gamma$, 总存在 $F\in\mathfrak{F}$ 使得 $F\subset U_{\gamma}$.

情形 $(i)$ 中的 $\gamma$ 是唯一的. 情形 $(ii)$ 发生的充要条件是 $\mathfrak{F}\to0$.

证明 先假定对一切 $(\gamma,F)\in\Gamma\times\mathfrak{F}$ 皆存在 $x\in F$ 满足 $v(x)>\gamma$，则按照 Cauchy 滤子的定义，先取定 $\gamma$ 再取 $F$ 充分小以确保 $F-F\subset U_{\gamma}$。根据引理 10.2.6，对任意 $y\in F$ 皆有 $v(y)\geq\min\{v(x),v(y-x)\}>\gamma$，此即 (ii) 的情形。显然 (ii) 等价于 $\mathfrak{F}\to0$。

前一假定若不成立, 则存在 $(\eta,F)$ 使得 $x\in F\Longrightarrow v(x)\leq\eta$. 同样可缩小 $F$ 来确保 $F-F\subset U_{\eta}$, 则对任意 $x,y\in F$ 皆有 $v(x)=\min\{v(y),v(x-y)\}=v(y)$, 记此值为 $\gamma$, 此即 (i) 的情形. 因为定义保证任意 $F,F'\in\mathfrak{F}$ 的交非空, 故 $\gamma$ 唯一. $\square$

因之对 Cauchy 滤子 $\mathfrak{F}$ 可合理地定义

$$
\hat{v}(\mathfrak{F}):=\begin{cases}\gamma,&\text{情形(i)},\\\infty,&\text{情形(ii)}.\end{cases}
$$

回忆完备化 $(\hat{A},\iota)$ 的构造. 同样经由一些繁而不难的论证, 从此可以导出

$\diamond\hat{v}\circ\iota=v;$

◇ $\hat{v}:\hat{A}\to\Gamma\sqcup\{\infty\}$ 是赋值;

◇ $\hat{v}$ 诱导 $\hat{A}$ 上既有的拓扑.

命题 10.2.9 设 $v:K\to\Gamma\sqcup\{\infty\}$ 为域 $K$ 的赋值, 则 $K$ 对此成为拓扑域. 取逆映射 $x\mapsto x^{-1}$ 可以连续延拓到 $\hat{K}\smallsetminus\{0\}$ 上, 并使得 $\hat{K}$ 成为拓扑域.

证明 由于 $x^{-1}-y^{-1}=(xy)^{-1}(y-x)$，取逆映射在每个开集 $\{x\in K:v(x)=\gamma\}$ 上皆连续. 引理 10.2.8 断言 K 上的 Cauchy 滤子 $\mathfrak{F}$ 若不收敛于 0，则必含落在某个 $\{x:v(x)=\gamma\}$ 里的滤子基，由此验证条件 (10.3) 以导出 $\hat{K}$ 为拓扑域. $\square$

方便起见, 我们经常省略 $\iota:A\hookrightarrow\hat{A}$ 并记 $\hat{v}$ 为 $v$.

注记 10.2.10 当 $v(A)\geq0$ 时，赋值的性质确保对于每个 $\epsilon>0$，子集 $U_{\epsilon}$ 是 $A$ 的理想。当 $\epsilon<\eta$ 时有自然的商同态 $A/U_{\eta}\to A/U_{\epsilon}$，因此可定义环 $\varprojlim_{\epsilon\in\Gamma}A/U_{\epsilon}$（见 §5.5）。将注记 5.5.5 中关于进制拓扑及完备化的讨论与命题 10.1.4 的情形作对比，可见 TopRing 中存在自然的交换图表：

$$
\varprojlim_{\epsilon}A/U_{\epsilon}\xrightarrow[\leftarrow]{\sim}\hat{A}A^{\iota}\tag{10.7}
$$

<!-- page 391 -->

赋值所诱导的拓扑有许多不共于经典分析学的性质, 全归因于 (10.5), 例如引理 10.2.7 蕴涵 A 是全不连通空间; 下面则是另一个典型.

命题 10.2.11 设环 $A$ 对赋值 $v$ 完备, 则无穷级数 $\sum_{i=1}^{\infty}a_{i}$ 在 $A$ 中收敛的充要条件是 $\lim_{i\to\infty}a_{i}=0$.

证明 定义 $A_{n}:=\sum_{i=1}^{n}a_{i}$. 如极限 $\lim_{n\to\infty}A_{n}$ 存在则 $a_{i}=A_{i+1}-A_{i}\xrightarrow{i\to\infty}0$, 这点对任何拓扑交换群皆成立. 今反设 $\lim_{i\to\infty}a_{i}=0$. 给定 $\epsilon\in\Gamma$, 取 $N$ 使得 $i\geq N\implies v(a_{i})>\epsilon$, 则当 $i\geq j\geq N$ 时

$$
v(A_{i}-A_{j})\geq\min\{v(a_{k}):j<k\leq i\}>\epsilon.
$$

所以 $(A_{i})_{i=1}^{\infty}$ 是 Cauchy 序列, 明所欲证.

# 10.3 域上的赋值

现在转向域 $K$ 及赋值 $v:K\to\Gamma\sqcup\{\infty\}$. 根据引理 10.2.5 和域的代数性质, 此时自动有 $v^{-1}(\infty)=\{0\}$, 而且 $v(K^{\times})=\Gamma$.

定义-定理 10.3.1 考虑域 $K$ 和赋值 $v:K\to\Gamma\sqcup\{\infty\}$.

(i) $K^{\circ}:=\{x\in K:v(x)\geq0\}$ 是 $K$ 的子环，称为其赋值环；

(ii) $(K^{\circ})^{\times}=\{x\in K^{\circ}:v(x)=0\}$;

(iii) 对于任意 $\alpha\in\Gamma_{\geq0}$, 子集 $v^{-1}(\Gamma_{>\alpha})=\{x\in K:v(x)>\alpha\}$ 是 $K^{\circ}$ 的真理想, 而 $K^{\circ\circ}:=v^{-1}(\Gamma_{>0})$ 是 $K^{\circ}$ 中唯一的极大理想, 称 $\kappa:=K^{\circ}/K^{\circ\circ}$ 为相应的剩余类域;

(iv) 若 $(\Gamma,\leq)\simeq(\mathbb{Z},\leq)$ 则称 $v$ 为离散赋值 (因而是秩 $1$ 的), 此时 $K^{\circ}$ 是主理想环, 其理想皆形如 $v^{-1}(\Gamma_{\geq\alpha})$, 其中 $\alpha\geq0$.

相对于 $v$ 诱导的拓扑, $K^{\circ}$ 及以上定义的理想在 $A$ 中既开又闭.

证明 由赋值的基本定义易见 (i), 兼知当 $\alpha\in\Gamma_{\geq0}$ 时 $v^{-1}(\Gamma_{>\alpha})$ 是 $K^{\circ}$ 的真理想. 由 $v(x^{-1})=-v(x)$ 得出 (ii). 既然 $K^{\circ}\smallsetminus K^{\circ\circ}=v^{-1}(0)$ 由 $K^{\circ}$ 的可逆元构成, 立得 $K^{\circ\circ}$ 是唯一极大理想, 此即 (iii).

至于 (iv), 假定 $(\Gamma,\leq)=(\mathbb{Z},\leq)$. 对于任意非零理想 $\mathfrak{a}\subset K^{\circ}$, 取 $a\in\mathfrak{a}$ 使 $\alpha:=v(a)\in\mathbb{Z}_{\geq0}$ 极小, 则对任意 $x\in\mathfrak{a}$ 皆有 $xa^{-1}\in K^{\circ}=v^{-1}(\Gamma_{\geq0})$, 亦即 $\mathfrak{a}=(a)=v^{-1}(\Gamma_{\geq\alpha})$. 最后关于拓扑性质的断言是引理 10.2.7 的直接推论. $\square$

因此 $v$ 透过 $K^{\times}/(K^{\circ})^{\times}\stackrel{\sim}{\to}\Gamma$ 分解, 而且 $v(x)\geq v(y)\iff x/y\in K^{\circ}$. 可见精确到同构, 赋值环 $K^{\circ}\subset K$ 完全确定了 $v$. 这证成了下述定义.

<!-- page 392 -->

定义 10.3.2 设 $v,w$ 为 $K$ 的赋值. 当以下任一等价条件满足时称 $v$ 和 $w$ 是等价的:

◇ 存在交换群的保序同构 $\gamma:v(K^{\times})\to w(K^{\times})$ 使得 $\gamma\circ v=w$;

◇ $v$ 和 $w$ 给出相同的赋值环 $K^{\circ}$.

等价的赋值定出相同的拓扑域结构, 其逆一般不真; 秩 1 赋值的情形将于命题 10.4.4 处理.

对于赋值域 $K$ 中的任意非零元 $x$，必有 $x\in K^{\circ}$ 或 $x^{-1}\in K^{\circ}$，因此 $K$ 可视同 $K^{\circ}$ 的分式域；相关理论见诸 §5.3。许多情形下只需向 $K^{\circ}$ 添加一个逆元就能得到 $K$。

引理 10.3.3 对于 $(K,v)$ 如上, 设 $\varpi\in K^{\circ}\backslash\{0\}$, $\gamma:=v(\varpi)$ 满足于 $\{k\gamma:k=0,1,2,\ldots\}$ 在 $\Gamma$ 中无上界, 则有自然同构 $K=K^{\circ}[\frac{1}{\varpi}]$; 此处 $K^{\circ}[\frac{1}{\varpi}]$ 表整环 $K^{\circ}$ 对乘性子集 $\varpi^{\mathbb{Z}}$ 的局部化, 见 §5.3.

证明 由于 $K$ 是 $K^{\circ}$ 的分式域, $K^{\circ}[\frac{1}{\varpi}]$ 可嵌入 $K$. 对任意 $x\in K$ 取 $k\geq0$ 使得 $k\gamma\geq-v(x)$, 则 $x\varpi^{k}\in K^{\circ}$, 亦即 $x\in K^{\circ}[\frac{1}{\varpi}]$. 证毕. $\square$

此同构还从 $K^{\circ}$ 确定了 $K$ 的拓扑: 表 $K^{\circ}[\frac{1}{\varpi}]$ 为递增并 $\bigcup_{k\geq0}\varpi^{-k}K^{\circ}$, 每个子集 $\varpi^{-k}K^{\circ}$ 都是既开又闭的, 并且透过 $x\mapsto\varpi^{k}x$ 同胚于 $K^{\circ}$.

焦点转向完备化. 命题 10.1.4 给出 $K\hookrightarrow\hat{K}$ 和 $K^{\circ}\hookrightarrow\widehat{K^{\circ}}$, 而且命题 10.2.9 延拓 $v$ 为 $\hat{K}$ 的赋值, 仍记为 $v$. 下面说明 $(\hat{K})^{\circ}=\{x\in\hat{K}:v(x)\geq0\}$ 可以视同 $\widehat{K^{\circ}}$.

命题 10.3.4 存在拓扑环的同构 $\Xi:\widehat{K}^{\circ}\overset{\sim}{\to}(\hat{K})^{\circ}$ 使下图交换

![](../images/db438478f13cce57d37974c8.png)

而且 $\Xi$ 诱导剩余类域的同构 $K^{\circ}/K^{\circ\circ}\to\hat{K}^{\circ}/\hat{K}^{\circ\circ}$.

证明 以 $\iota$ 记合成同态 $K^{\circ}\to K\to\hat{K}$; 考察赋值可知 $\iota(K^{\circ})\subset(\hat{K})^{\circ}$. 首先观察到 $\iota:K^{\circ}\to(\hat{K})^{\circ}$ 是完备化, 换言之 $K^{\circ}\to\iota(K^{\circ})$ 是同胚且其像在 $\hat{K}^{\circ}$ 中稠密. 这是因为 $\iota$ 是 $K\to\hat{K}$ 被条件 $v\geq0$ 截出的部分, 而 $v\geq0$ 截出既开又闭的子环. 命题 10.1.4 遂给出 TopRing 中的交换图表

$$
\overset{\widehat{K^{\circ}}}{\nwarrow}\xrightarrow[\sim]{\exists!\Xi}(\hat{K})^{\circ}\\K^{\circ}\nearrow_{\iota}
$$

此即第一个断言．其次，赋值的延拓给出 $\hat{K}^{\circ\circ}\cap K=K^{\circ\circ}$，故 $\Xi|_{K^\circ}$ 导出单同态 $K^{\circ}/K^{\circ\circ}\to\hat{K}^{\circ}/\hat{K}^{\circ\circ}$；又因为 $\iota(K^{\circ})$ 在 $(\hat{K})^{\circ}$ 中稠密而 $\hat{K}^{\circ\circ}$ 是开理想，从上图可见此同态为满. $\square$

<!-- page 393 -->

命题 10.3.5 设理想 $\mathfrak{a}\subset K^{\circ}$ 给出 0 的邻域基 $\{\mathfrak{a}^{k}\}_{k\geq1}$, 并且 $\varpi\in K^{\circ}\setminus\{0\}$ 满足于 $\{v(\varpi)^{k}:k\geq1\}$ 在 $\Gamma$ 中无上界, 则域 $K$ 对 $v$ 的完备化 $\hat{K}$ 可等同于

$$
\widehat{K^{\circ}}\left[\frac{1}{\varpi}\right]=\left(\underset{k\geq1}{\operatorname{lim}}K^{\circ}/\mathfrak{a}^{k}\right)\left[\frac{1}{\varpi}\right].
$$

例如当 $v:K\to\mathbb{Z}\sqcup\{\infty\}$ 为离散赋值时，可取 $\varpi$ 使得 $v(\varpi)=1$，而 $\mathfrak{a}:=(\varpi)=K^{\circ\circ}$.

证明 完备化 $\hat{K}$ 与 $K$ 有相同的值群 $\Gamma$. 将 $\varpi$ 视同 $\hat{K}$ 的元素, 于是引理 10.3.3 蕴涵 $\hat{K}=\hat{K}^{\circ}[\frac{1}{\varpi}]$. 应用前一结果及 (10.7) 导出 $\hat{K}^{\circ}=\widehat{K}^{\circ}\simeq\varprojlim_{k\geq1}K^{\circ}/\mathfrak{a}^{k}$. $\square$

施之于 $v_{p}:\mathbb{Q}\to\mathbb{Z}\sqcup\{\infty\}$, 立得 $\mathbb{Q}_{p}=\mathbb{Z}_{p}[\frac{1}{p}]$; 这正是 $p$-进数域在 §5.5 中的构造.

现在考虑对秩 1 赋值 $v$ 完备的域 $K$. 对照于分析学中从 $\mathbb{R}$ 到 $\mathbb{C}$ 的思路, 在此我们也希望从 $K$ 过渡到一个既完备又是代数闭的域. 推论 10.7.2 将说明 $v$ 可以唯一地延拓到代数闭包 $\overline{K}$ 上. 然而 $\overline{K}$ 一般并不完备; 当 $K=\mathbb{Q}_{p}$ 时可参阅 [45, Proposition 5.1] 的讨论. 为了开展分析学, 应当进一步考虑 $\overline{K}$ 的完备化 $\widehat{K}$, 如是反复

$$
K\hookrightarrow\overline{K}\hookrightarrow\widehat{\overline{K}}\hookrightarrow\overline{\widehat{\overline{K}}}\hookrightarrow\cdots
$$

似乎没有尽头. 所幸从之后将证明的推论 10.8.8 可知 $\widehat{K}$ 总是代数闭域. 当 $K=\mathbb{Q}_{p}$ 时, 一般记 $\widehat{K}=\mathbb{C}_{p}$; 它是发展 $p$-进分析学的一个合理基础, 却远非其终点.

# 10.4 绝对值, 局部域和整体域

例 10.2.1 已经简单提过有理数域 $\mathbb{Q}$ 上的两种“绝对值”：寻常的绝对值 $|\cdot|_{\infty}$ 及 $p$-进绝对值 $|\cdot|_{p}=p^{-v_p(\cdot)}$，其中 $p$ 是素数；后一情形中的 $v_{p}$ 导向了 Krull 赋值的概念。本节将回头探讨域上的绝对值。

定义 10.4.1 (绝对值) 域 $K$ 上的绝对值指的是一个函数 $|\cdot|:K\to\mathbb{R}_{\geq0}$, 满足以下条件:

(i) $|x|=0\iff x=0$,

(ii) $|xy|=|x||y|$,

(iii) $|x+y|\leq|x|+|y|$ (三角不等式).

绝对值 $|\cdot|$ 透过 $d(x,y):=|x-y|$ 在 $K$ 上诱导度量空间的结构, 从而使 $K$ 成为 Hausdorff 拓扑域. 如果 $K$ 上两个绝对值 $|\cdot|,|\cdot|'$ 诱导相同的拓扑结构, 则称它们是等价的.

观察到 (i) 和 (ii) 蕴涵 $|1|=1$，而且 $|-x|=|x|$. 一个平庸的例子是取 $x\neq0\Longrightarrow|x|=1$，相应地得到 $K$ 的离散拓扑；今后我们将排除这个情形.

引理 10.4.2 对于域 $K$ 上两个绝对值 $|\cdot|,|\cdot|'$, 以下性质等价:

<!-- page 394 -->

(i) $|\cdot|$ 等价于 $|\cdot|'$;

(ii) $|x|<1\implies|x|'<1$;

(iii) 存在 $t\in\mathbb{R}_{>0}$ 使得 $|\cdot|=(|\cdot|')^{t}$.

证明 (i) $\Longrightarrow$ (ii): 对于任何绝对值 $|\cdot|$ 及相应的拓扑, 皆有 $|x|<1\iff\lim_{n\to\infty}x^{n}=0$, 于是条件 (i) 蕴涵 $|x|<1\iff|x|'<1$.

现证 (ii) $\Longrightarrow$ (iii). 在条件 (ii) 中取 $x^{-1}$ 可见 $|x|>1\Longrightarrow|x'|>1$. 取定 $y\in K^{\times}$ 使得 $|y|>1$, 那么对任意 $x\in K^{\times}$ 都存在 $r(x)\in\mathbb{R}$ 使得 $|x|=|y|^{r(x)}$; 按约定 $r(x)\neq0$. 取有理数列

$$
\frac{m_{i}}{n_{i}}>r(x),\quad n_{i}>0,\quad\lim_{i\to\infty}\frac{m_{i}}{n_{i}}=r(x).
$$

则 $|x|<|y|^{m_i/n_i}$, 故

$$
\left|\frac{x^{n_i}}{y^{m_i}}\right|<1,\quad\text{从而}\quad\left|\frac{x^{n_i}}{y^{m_i}}\right|'<1,\quad|x|'<(|y|')^{\frac{m_i}{n_i}}.
$$

取极限知 $|x|^{\prime}\leq(|y|^{\prime})^{r(x)}$. 若改用有理数列 $\frac{m_{i}}{n_{i}}<r(x)$ 逼近 $r(x)$, 得到的是 $|x|^{\prime}\geq(|y|^{\prime})^{r(x)}$, 故 $|x|^{\prime}=(|y|^{\prime})^{r(x)}$. 因此对任意 $x\in K^{\times}$ 皆有

$$
\frac{\log|x|}{\log|x|'}=\frac{r(x)\log|y|}{r(x)\log|y|'}=\frac{\log|y|}{\log|y|'}=:t.
$$

由于 $|y|>1\implies|y'|>1$, 我们得到 (iii) 断言之常数 $t\in\mathbb{R}_{>0}$. 最后, (iii) $\implies(\mathrm{i})$ 为显然. $\square$

定义 10.4.3 对于绝对值 $|\cdot|:K\to\mathbb{R}_{\geq0}$，如 $\{|n|:n\in\mathbb{Z}\}\subset\mathbb{R}_{\geq0}$ 无界则称 $|\cdot|$ 是 Archimedes 的，如有界称 $|\cdot|$ 是非 Archimedes 的.

此术语源于实数的 Archimedes 性质: 对任意 $\alpha,\beta\in\mathbb{R}_{>0}$, 总有正整数 $n$ 使得 $n\alpha>\beta$.
命题 10.4.4 绝对值 $|\cdot|:K\to\mathbb{R}_{\geq0}$ 为非 Archimedes 当且仅当存在定义 10.2.4 下的赋值 $v:K\to\Gamma\sqcup\{\infty\}$ 使得 $(\Gamma,\leq)\subset(\mathbb{R},\leq)$ (作为全序交换群), 而且 $e^{-v(\cdot)}=|\cdot|$; 这里约定 $e^{-\infty}=0$. 此时有强三角不等式

$$
|x+y|\leq\max\{|x|,|y|\},|x|>|y|\implies|x+y|=|x|.
$$

此外，$K$ 的两个赋值 $v_{1},v_{2}$ 等价当且仅当它们对应的绝对值等价.

证明 给定秩 1 赋值 $v:K\to\Gamma\sqcup\{\infty\}$ (亦即 $(\Gamma,\leq)\subset(\mathbb{R},\leq)$)，置 $|\cdot|:=e^{-v(\cdot)}$，则因为 $x\mapsto e^{x}$ 给出保序同构 $(\mathbb{R},+)\overset{\sim}{\to}(\mathbb{R}_{>0},\times)$，性质 $|xy|=|x|\cdot|y|$ 和 $|x|+|y|\leq\max\{|x|,|y|\}$ 分别对应到 (10.4) 和 (10.5)，而且 $v^{-1}(\infty)=\{0\}$（因 K 是域）对应于 $x\neq0\implies|x|>0$。综上，秩 1 赋值 $v:K\to\Gamma\sqcup\{\infty\}$ 一一对应于满足强三角不等式

<!-- page 395 -->

的绝对值 $|\cdot|:K\to\mathbb{R}_{\geq0}$. 公式 $|x|>|y|\implies|x+y|=|x|$ 无非是引理 10.2.6 的转译. 此时 $|n|=|1+\cdots+1|\leq|1|$.

反设存在 $N$ 使得 $\forall n\in\mathbb{Z}_{\geq1},|n|\leq N$. 对任意 $x,y\in K$,

$$
|x+y|^{n}\leq\sum_{k=0}^{n}\left|\binom{n}{k}\right|\cdot|x|^{k}|y|^{n-k}\leq(n+1)N\cdot\max\{|x|,|y|\}^{n}.
$$

两边取 $n$ 次方根, 再令 $n\to\infty$ 即得强三角不等式 $|x+y|\leq\max\{|x|,|y|\}$. 最后关于赋值等价性的断言是引理 10.4.2 (iii) 的直接结论. $\square$

定理 10.4.5 (Artin–Whaples 遍近定理) 设 $|\cdot|_{i}$ 是域 $K$ 上一族互不等价的绝对值 $(i=1,\ldots,n)$. 令 $x_{1},\ldots,x_{n}\in K$, $\epsilon>0$, 则存在 $x\in K$ 使得

$$
|x-x_{i}|_{i}<\epsilon,\quad i=1,\ldots,n.
$$

证明 我们断言存在 $z\in K$ 使得 $|z|_{1}>1$ 而 $2\leq j\leq n\implies|z|_{j}<1$. 先从 n=2 的情形做起. 引理 10.4.2 蕴涵存在 $\alpha,\beta\in K^{\times}$ 使得

$$
|\alpha|_{1},|\beta|_{2}<1,\quad|\alpha|_{2},|\beta|_{1}\geq1.
$$

所以 $z:=\beta/\alpha$ 满足 $|z|_{1}>1$, $|z|_{2}<1$. 借由递归, 设 $n\geq3$ 并且已有 $w\in K$ 使得 $|w|_{1}>1$ 而 $2\leq j\leq n-1\implies|w|_{j}<1$. 又由 $n=2$ 的情形可取 $y$ 满足 $|y|_{1}>1$ 而 $|y|_{n}<1$.

如 $|w|_{n}\leq1$, 则当 $m\gg0$ 时 $w^{m}y$ 即所求.

如 $|w|_{n}>1$，因为当 $m\to\infty$ 时 $w^{m}/(1+w^{m})$ 对 $|\cdot|_{1}$ 和 $|\cdot|_{n}$ 的值趋近于 1，对 $|\cdot|_{i\neq1,n}$ 的值趋近于 0，故取

$$
\frac{w^{m}}{1+w^{m}}\cdot y,\quad m\gg0
$$

即所求.

置 $z_{1}(m):=\frac{z^{m}}{1+z^{m}}\in K$. 设 $1\leq k\leq n$, 我们有

$$
\lim_{m\to+\infty}z_{1}(m)=\begin{cases}1,&k=1,\\0,&k\neq1.\end{cases}\quad(\text{相对于 }|\cdot|_{k}).
$$

对于 $|\cdot|_{2},\ldots,|\cdot|_{n}$ 如法炮制得到 $z_{2}(m),\ldots,z_{n}(m)$. 最后, 取 $x=z_{1}(m)x_{1}+\cdots+z_{n}(m)x_{n}$ 和 $m\gg0$ 即可. $\square$

<!-- page 396 -->

定理 10.4.6 (A. Ostrowski) 精确到等价, $\mathbb{Q}$ 上的绝对值只有 $p$-进绝对值 $|\cdot|_{p}$, 其中 $p$ 取遍素数, 和寻常的绝对值 $|\cdot|_{\infty}$. 它们互不等价.

证明 首先设 $|\cdot|:\mathbb{Q}\to\mathbb{R}_{\geq0}$ 非 Archimedes; 对任意 $n\in\mathbb{Z}_{\geq1}$ 皆有 $|n|=|1+\cdots+1|\leq|1|=1$. 必存在素数 $p$ 使得 $|p|<1$, 否则利用整数的素因子分解可推出 $|\cdot|=1$. 强三角不等式蕴涵 $\{n\in\mathbb{Z}:|n|<1\}$ 为 $\mathbb{Z}$ 的素理想, 故等于某个 $p\mathbb{Z}$. 将任意 $\alpha\in\mathbb{Q}^{\times}$ 写作 $\alpha=p^{k}\cdot\frac{a}{b}$, 其中整数 $a,b$ 皆与 $p$ 互素, 则

$$
|\alpha|<1\iff|p|^{k}<1\iff k>0\iff|\alpha|_{p}<1.
$$

所以引理 10.4.2 蕴涵 $|\cdot|$ 等价于 $|\cdot|_{p}$.

接着处理 $|\cdot|$ 为 Archimedes 绝对值的情形. 考虑整数 $n,m>1$. 首先将 $m$ 用 $n$-进制展开为 $m=a_{0}+a_{1}n^{1}+\cdots+a_{k}n^{k}$, 其中 $0\leq a_{i}<n$ 为整数. 那么

$$
k\leq\frac{\log m}{\log n},\quad|a_{i}|\leq a_{i}\cdot|1|=a_{i}<n.
$$

于是三角不等式蕴涵

$$
|m|\leq\sum_{i=0}^{k}|a_{i}|\cdot|n|^{i}\leq\sum_{i=0}^{k}n|n|^{i};
$$

从这步可以看出 $|n|\geq1$, 否则 $|m|\leq n\sum_{i=0}^{\infty}|n|^{i}=n/(1-|n|)$ 与 Archimedes 假设矛盾. 继而

$$
|m|\leq(1+k)n\cdot|n|^{k}\leq\left(1+\frac{\log m}{\log n}\right)\cdot n\cdot|n|^{\log m/\log n}.
$$

在不等式中以 $m^{t}$ 代 $m$, 其中 $t\in\mathbb{Z}_{\geq1}$, 得到 $|m|^{t}\leq\left(1+t\cdot\frac{\log m}{\log n}\right)n|n|^{t\log m/\log n}$. 两边同取 $t$ 次方根并让 $t\to\infty$, 整理后可得

$$
|m|^{\frac{1}{\log m}}\leq|n|^{\frac{1}{\log n}}.
$$

从对称性导出 $|m|^{1/\log m}=|n|^{1/\log n}$; 记此常数为 $e^{s}$. 由于对每个 $n\in\mathbb{Z}_{\geq1}$ 皆有 $|n|=e^{s\log n}=|n|_{\infty}^{s}$, 立得 $|\cdot|=|\cdot|_{\infty}^{s}$ 和 $s>0$. 最后, 应用引理 10.4.2 之 (ii) 易见绝对值 $|\cdot|_{v}$ 互不等价 ($v$ 取遍素数与 $\infty$). $\square$

转回一般情形. 回顾 §10.1 的讨论, 对拓扑域 $(K,|\cdot|)$ 作完备化可得完备拓扑环 $\hat{K}$. 以下性质成立:

$\diamond\hat{K}$ 仍是拓扑域,

◇ $K$ 上绝对值连续地延拓为 $|\cdot|:\hat{K}\to\mathbb{R}_{\geq0}$.

<!-- page 397 -->

因为度量空间总满足第一可数公理，$\hat{K}$ 既可以由极小 Cauchy 滤子来构造，亦可仿照从 $\mathbb{Q}$ 造 $\mathbb{R}$ 的手法构造为 Cauchy 列的等价类（见 [57, §8.1]）；在此仍采取滤子语言。假定 $\hat{x}$ 是 $K$ 上的 Cauchy 滤子，因此对每个 $\epsilon>0$ 总存在 $E\in\hat{x}$ 使得 $|E-E|<\epsilon$；由 $\|x|-|y|\|_{\mathbb{R}}\leq|x-y|$ 可知 $\{|E|:E\in\hat{x}\}$ 构成 $\mathbb{R}_{\geq0}$ 上的 Cauchy 滤子基，于是有极限 $|\hat{x}|\in\mathbb{R}_{\geq0}$；这就说明了 $|\cdot|$ 的延拓方法。由于 $|x^{-1}-y^{-1}|=|xy|^{-1}\cdot|y-x|$，取逆运算可连续地延拓到不以 $0$ 为极限的极小 Cauchy 滤子。从 (10.3) 导出 $\hat{K}$ 仍是拓扑域。

域对绝对值的完备化具有函子性: 设 $\iota:K_{1}\hookrightarrow K_{2}$ 为域嵌入, 并且 $K_{1},K_{2}$ 上给定的绝对值满足 $|\iota(x)|_{2}=|x|_{1}$, 则 $\iota$ 连续地延拓为域嵌入 $\hat{K}_{1}\hookrightarrow\hat{K}_{2}$. 计入命题 10.4.4, 对于非 Archimedes 绝对值, 这一切和我们在 §10.3 的构造是匹配的.

我们需要以下的标准定义.

定义 10.4.7 (范数) 给定 $(K,|\cdot|)$，赋范 $K$-向量空间系指如下资料 $(E,\|\cdot\|)$，其中 $E$ 是 $K$-向量空间，而映射 $\|\cdot\|:E\to\mathbb{R}_{\geq0}$（称作范数）满足以下性质.

NM.1 $\|v\|=0\iff v=0$;

NM.2 $\|tv\|=|t|\cdot\|v\|$, 其中 $t\in K$;

NM.3 $\|v+w\|\leq\|v\|+\|w\|$ (三角不等式).

若对 $E$ 上范数 $\|\cdot\|$, $\|\cdot\|$ 存在常数 $c_{1},c_{2}\in\mathbb{R}_{>0}$ 使得 $c_{1}\|\cdot\|\leq\|\cdot\|\leq c_{2}\|\cdot\|$, 则称两者是等价的.

范数使 $E$ 成为拓扑 $K$-向量空间: 其拓扑由度量 $d(x,y)=\|x-y\|$ 确定; 特别地, $E$ 的拓扑由序列的收敛性刻画. 以下性质同样是熟知的, 参见 [53, 推论 1.4.17].

引理 10.4.8 两范数等价的充要条件是它们诱导相同的拓扑.

命题 10.4.9 设 $(K,|\cdot|)$ 完备, $E$ 是有限维 $K$-向量空间, 则:

(i) 若 $E=K^{n}$, 则 $\sup-\|(x_{1},\ldots,x_{n})\|:=\sup\{|x_{1}|,\ldots,|x_{n}|\}$ 定义 $K^{n}$ 的范数, 相应的拓扑是 $K^{n}$ 的积拓扑;

(ii) E 的范数两两等价;

(iii) $E$ 对任意范数皆完备;

(iv) 设 $|\cdot|_{1},|\cdot|_{2}:K\to\mathbb{R}_{\geq0}$ 是使 $K$ 完备的等价绝对值, $(E_{i},\|\cdot\|_{i})$ 是相对于 $(K,|\cdot|_{i})$ 的有限维赋范向量空间 $(i=1,2)$, 则任何 $K$-线性映射 $E_{1}\to E_{2}$ 皆连续.

证明 关于 (i) 的验证是容易的, 同时 $K$ 完备蕴涵 $K^{n}$ 对 $\sup-\|\cdot\|$ 亦完备, 细节留予读者. 关键在于证 (ii). 取 $E$ 的基 $v_{1},\ldots,v_{n}$, 相应地得到同构 $E\simeq K^{n}$. 因此 $K^{n}$ 上的 $\sup-\|\cdot\|$ 借同构拉回到 $E$ 上. 我们必须证明 $E$ 上任何范数 $\|\cdot\|$ 都等价于此拉回; 如此则 $E\simeq K^{n}$ 为同胚, 从而 $E$ 也是完备的, 这就顺带得出了 (iii). 范数定义直接给出一个

方向的估计

<!-- page 398 -->

$$
\|a_{1}v_{1}+\cdots+a_{n}v_{n}\|\leq\left(\sum_{i=1}^{n}\|v_{i}\|\right)\sup\{|a_{i}|:i=1,\ldots,n\}.
$$

而且 $n=1$ 时此为等式. 以下对 $n$ 施递归: 设 $n\geq2$, 对每个 $i=1,\ldots,n$ 命 $E_{i}:=\bigoplus_{j\neq i}Kv_{j}$. 根据递归知 $E_{i}$ 完备, 从而是 $E$ 的闭子空间; 因此 $\bigcup_{i=1}^{n}(E_{i}+v_{i})$ 是 $E$ 中不含 $0$ 的闭集. 故有

$$
\exists\eta\in\mathbb{R}_{>0},\inf_{x\in E_i}\|x+v_{i}\|\geq\eta,\quad i=1,\ldots,n.
$$

对于 $(a_{1},\ldots,a_{n})\in K^{n}\setminus\{0\}$, 若 $\sup_{i}|a_{i}|=|a_{k}|$ 则

$$
\begin{aligned}\|a_{1}v_{1}+\cdots+a_{n}v_{n}\|&=|a_{k}|\cdot\left\|\frac{a_{1}}{a_{k}}v_{1}+\cdots+v_{k}+\cdots+\frac{a_{n}}{a_{k}}v_{n}\right\|\\&\geq|a_{k}|\eta=\eta\cdot\sup\{|a_{i}|:i=1,\ldots,n\}.\end{aligned}
$$

上式在 $(a_{1},\ldots,a_{n})=(0,\ldots,0)$ 时也成立, 这就给出另一方向的估计.

性质 (iv) 归结为: 任何线性映射 $K^{n}\to K^{m}$ 相对于 $K^{n},K^{m}$ 上的积拓扑 (由 $|\cdot|_{1}$ 或 $|\cdot|_{2}$ 诱导) 都是连续的. 与 $m$ 个坐标投影 $K^{m}\to K$ 合成后, 问题进一步化为证任何线性映射 $K^{n}\to K$ 皆连续, 这也是容易的. $\square$

注记 10.4.10 对一般的完备拓扑域 $K$ 上的拓扑向量空间 (总假设 Hausdorff 性质, 且 $K$ 非离散) 仍有同样的结果: 有限维 $K$-向量空间 $E$ 具有唯一的拓扑结构, 满足完备性, 而且其间的线性映射自动连续. 其证明比较迂回, 对于 $K=\mathbb{R}$ 或 $\mathbb{C}$ 的情形可参考泛函分析的书籍.

Archimedes 绝对值的典型例子是 $K=\mathbb{R},\mathbb{C}$ 连同标准的绝对值 $|\cdot|_{\infty}$, 当然它们皆完备. 出人意料的是 Archimedes 完备域仅此二例.

定理 10.4.11 (A. Ostrowski) 若 $K$ 对 Archimedes 绝对值 $|\cdot|$ 是完备的, 则存在从 $K$ 到 $\mathbb{R}$ 或 $\mathbb{C}$ 的域同构 $\sigma$ 以及 $t\in\mathbb{R}_{>0}$, 使得

$$
|\sigma(x)|_{\infty}=|x|^{t},\quad x\in K.
$$

证明 Archimedes 条件蕴涵 $\operatorname{char}(K)=0$. 根据定理 10.4.6, 完备性导致 $K$ 包含 $\mathbb{Q}$ 对唯一的 Archimedes 绝对值 $|\cdot|_{\infty}$ 的完备化 $\mathbb{R}$. 以下的策略是证明

$$
任何x\in K都是某个Q_{x}\in\mathbb{R}[X]的根,degQ_{x}=2.(10.8)
$$

若然, 则或者 $K=\mathbb{R}$, 或者存在 $\mathbb{R}$-代数的嵌入 $\mathbb{C}\hookrightarrow K$; 在后一情形, 因为 $Q_{x}$ 在 $\mathbb{C}$ 上

<!-- page 399 -->

分解成一次因子, 故每个 $x$ 都属于 $\mathbb{C}$ 的像. 综之有 $\mathbb{R}$-代数的同构 $\sigma:K\to\mathbb{R}$ 或 $\mathbb{C}$. 视此为 Frobenius 定理 7.2.9 的推论也未尝不可, 但这里的情形简单得多. 最后, 命题 10.4.9 (iv) 蕴涵 $\sigma$ 也是同胚, 因此绝对值 $|\sigma(\cdot)|_{\infty}$ 等价于 $|\cdot|$.

为了证明 (10.8), 固定 $x\in K$, 端详连续函数

$$
f:\mathbb{C}\longrightarrow\mathbb{R}_{\geq0}
$$

$$
z\longmapsto|x^{2}-(z+\bar{z})x+z\bar{z}|.
$$

易见当 $|z|_{\infty}\to\infty$ 时 $f$ 也趋向无穷, 故 $f$ 取到极小值 $m\in\mathbb{R}_{\geq0}$. 仅须证明 $m=0$. 置 $S:=f^{-1}(m)$, 这是 $\mathbb{C}$ 中有界闭集故紧; 取 $w\in S$ 使得 $|w|_{\infty}$ 极大. 假若 $m>0$, 选取 $\epsilon\in\mathbb{R}_{>0}\hookrightarrow K$ 充分接近 $0$ 以确保 $|\epsilon|<m$; 考量判别式可知 $g(X):=X^{2}-(w+\bar{w})X+w\bar{w}+\epsilon\in\mathbb{R}[X]$ 有根 $\alpha\neq\bar{\alpha}$. 由 $\alpha\bar{\alpha}=w\bar{w}+\epsilon$ 可知 $|\alpha|_{\infty}>|w|_{\infty}$, $\alpha\notin S$, 从而 $f(\alpha)>m$.

现在选定 $n$ 并考虑 $G(X)=(g(X)-\epsilon)^{n}-(-\epsilon)^{n}\in\mathbb{R}[X]$, 设其根为 $\alpha_{1},\ldots,\alpha_{2n}\in\mathbb{C}$ (容许重复), 而且不妨设 $\alpha_{1}=\alpha$. 由于复共轭诱导根的置换, 我们有

$$
G(X)^{2}=\prod_{i=1}^{2n}(X-\alpha_{i})(X-\overline{\alpha}_{i})=\prod_{i=1}^{2n}\left(X^{2}-(\alpha_{i}+\overline{\alpha_{i}})X+\alpha_{i}\overline{\alpha_{i}}\right),
$$

$$
|G(x)|^{2}=|G(x)^{2}|=\prod_{i=1}^{2n}|f(\alpha_{i})|\geq f(\alpha)m^{2n-1}.
$$

另一方面，

$$
|G(x)|\leq|x^{2}-(w+\bar{w})x+w\bar{w}|^{n}+|-\epsilon|^{n}=f(w)^{n}+|\epsilon|^{n}=m^{n}+|\epsilon|^{n}.
$$

两者联立遂得

$$
\sqrt{\frac{f(\alpha)}{m}}\leq1+\left(\frac{|\epsilon|}{m}\right)^{n};
$$

取极限 $n\to+\infty$ 得 $f(\alpha)\leq m$, 与先前导出的 $f(\alpha)>m$ 矛盾.

透过完备化, Archimedes 绝对值的分类也彻底明白了: 精确到等价, 所有 Archimedes 的 $(K,|\cdot|)$ 都来自于域嵌入 $\iota:K\hookrightarrow\mathbb{C}$ 和 $|\cdot|=|\iota(\cdot)|_{\infty}$.

综上, 至少在技术层面, 探讨绝对值的性质时往往可以化约到非 Archimedes 情形, 继而过渡到秩 1 赋值的研究. 这并不是说 $|\cdot|_{\infty}$ 的研究是简单或无关紧要的: 在数论的研究中, 根本的难点往往正在于寻觅一套自然的理论, 让 $|\cdot|_{2},|\cdot|_{3},\ldots,|\cdot|_{\infty}$ 能在其中各安生理.

定义 10.4.12 称域 $K$ 连同其绝对值 $|\cdot|:K\to\mathbb{R}_{\geq0}$ 为局部域, 如果 (a) $K$ 对 $|\cdot|$ 完备, (b) $K$ 作为拓扑空间是局部紧的.

<!-- page 400 -->

回忆局部紧的定义 [57, §7.6]: 每个 $x\in K$ 都有紧邻域 (见例 10.1.3); 因为 $(K,+)$ 成群, 仅须对 x = 0 验证即可. 对于 Archimedes 情形, 显然 $K=\mathbb{R},\mathbb{C}$ 的拓扑皆局部紧, 由定理 10.4.11, 这就穷尽了所有 Archimedes 局部域.

对局部域及相关结构如群 $\mathrm{GL}(n,K)$ 及其齐性空间等等，可以开展调和分析的研究，这是 Langlands 纲领的重要成分；对 Archimedes 局部域的情形，这正是经典意义下的 Lie 群和非交换调和分析理论。进一步的介绍请见 [63]。

局部与整体相对．整体域的定义是 $\mathbb{Q}$ 或 $\mathbb{F}_{q}(t)$ 的有限扩张，这里 $\mathbb{F}_{q}$ 表示 $q$ 个元素的有限域，$t$ 为有理函数域的变元．局部域的分类是已知的：它们正是整体域对某一绝对值的完备化，见 [35, II. (5.2)]．对于 $\mathbb{F}_{q}(t)$ 的情形，局部和整体的几何意蕴相当显豁：对照复数域上的情形，不妨视 $\mathbb{F}_{q}(t)$ 为 $\mathbb{F}_{q}$ 上的一维射影空间 $\mathbb{P}_{\mathbb{F}_q}^{1}$ 上的全体有理函数，考虑其绝对值 $|\cdot|_{0}:=q^{-v_0(\cdot)}$，其中 $v_{0}$ 表函数在 $t=0$ 的消没次数（对照例 10.2.2），则完备化 $\mathbb{F}_{q}(t)$ 无非是取这些函数在 $t=0$ 附近的 Laurent 展开，体现的因而是 $\mathbb{P}_{\mathbb{F}_q}^{1}$ 在一点处的局部性状．

# 10.5 个案研究: 单位闭圆盘

现在选定域 $K$ 及非 Archimedes 绝对值 $|\cdot|:K\to\mathbb{R}_{\geq0}$，并假设 $K$ 对 $|\cdot|$ 完备；对应的赋值记为 $v:K\to\mathbb{R}\sqcup\{\infty\}$，今后我们将不加说明地在 $v$ 和 $|\cdot|$ 之间切换。以下皆以符号 $t$ 表 $K$ 上幂级数环或其子环中的变元。

定义 10.5.1 定义

$$
K\langle t\rangle:=\left\{f=\sum_{n\geq0}c_{n}t^{n}\in K\left[t\right]:\lim_{n\to\infty}|c_{n}|=0\right\},
$$

并对如上的 $f\in K\langle t\rangle$ 定义

$$
\|f\|:=\sup_{n\geq0}|c_{n}|,
$$

称为 $K\langle t\rangle$ 上的 Gauss 范数; 注意到 $|c_{n}|\to0$ 蕴涵上确界 $\sup_{n\geq0}|c_{n}|$ 确实被某个 $|c_{n}|$ 取到.

眼前有两个任务，一是检查 $K\langle t\rangle$ 是 $K\llbracket t\rrbracket$ 的 K-子代数；二是确立 $\|\cdot\|$ 的范数性质.

<!-- page 401 -->

引理 10.5.2 以上定义的 $K\langle t\rangle$ 是 $K\llbracket t\rrbracket$ 的子代数，并且 $\|\cdot\|$ 满足以下性质:

$$
\|f\|=0\iff f=0,
$$

$$
\|f+g\|\leq\max\{\|f\|,\|g\|\},
$$

$$
\|cf\|=|c|\cdot\|f\|,\quad c\in K,
$$

$$
\|fg\|=\|f\|\cdot\|g\|.
$$

满足 $\|fg\|=\|f\|\cdot\|g\|$ 的范数也叫作乘性范数.

证明 容易从 $(K,|\cdot|)$ 的性质导出 $K\langle t\rangle$ 对加法和 K 的纯量乘法封闭, 而 $\|\cdot\|$ 的前三条性质也是自明的. 重点在乘法. 令 $f=\sum_{n}a_{n}t^{n}$ 和 $g=\sum_{n}b_{n}t^{n}$ 为 $K\langle t\rangle$ 中元素. 幂级数 $fg=\sum_{n}c_{n}t^{n}$ 的系数满足

$$
|c_{n}|=\left|\sum_{i+j=n}a_{i}b_{j}\right|\leq\max\{|a_{i}|\cdot|b_{j}|:i+j=n\}\leq\max\left\{|a_{i}|\cdot\|g\|,\|f\|\cdot|b_{j}|:i,j\geq\frac{n}{2}\right\}
$$

最后一项当 $n\to\infty$ 时收敛于 0. 故 $K\langle t\rangle$ 对乘法封闭, 我们还顺手得出了 $\|fg\|\leq\|f\|\cdot\|g\|$. 为了说明等号成立, 请回忆存在 $c,d\in K$ 使得 $|c|=\|f\|,|d|=\|g\|$, 而

$$
\|fg\|=|cd|\cdot\left\|\frac{f}{c}\cdot\frac{g}{d}\right\|
$$

故问题化约为证明 $\|f\|=\|g\|=1\implies\|fg\|=1$。以下与 Gauss 引理 5.7.12 的证明相仿：关键在于说明 $fg$ 有某项系数不属于 $K^{\circ\circ}=\{x:|x|<1\}$。考虑商同态 $K^{\circ}\to\kappa:=K^{\circ}/K^{\circ\circ}$：因为 $f,g\in K^{\circ}[\![t]\!]$ 的系数皆趋近 0，它们在商同态下的像 $\bar{f},\bar{g}$（非零）和 $\overline{fg}$ 实则落在 $\kappa[t]$。既然 $\kappa[t]$ 为整环，$\overline{fg}=\bar{f}\cdot\bar{g}\neq0$ 故 $fg$ 必有系数不属于 $K^{\circ\circ}$。证毕。$\square$

留意到 $-\log\|\cdot\|$ 也给出环 $K\langle t\rangle$ 上的秩 1 赋值, 它延拓了 $v:K\to\mathbb{R}\sqcup\{\infty\}$. 无论采取范数还是赋值的语言, $K\langle t\rangle$ 都带有自然的拓扑 $K$-代数结构.

引理 10.5.3 拓扑 $K$-代数 $K\langle t\rangle$ 是完备的.

证明 只须证每个 Cauchy 序列 $(a_{k})_{k=1}^{\infty}$ 皆收敛. 置 $a_{0}:=0$ 和 $f_{k}:=a_{k+1}-a_{k}$, 问题化约为证无穷级数 $\sum_{k=0}^{\infty}f_{k}$ 在 $K\langle t\rangle$ 中收敛于某个 $f$.

注意到 $\lim_{k\to\infty}\|f_{k}\|=0$. 置 $f_{k}=\sum_{h\geq0}c_{k,h}t^{h}$，则 $K\langle t\rangle$ 的定义蕴涵对每个 $k$ 皆有 $\lim_{h\to\infty}c_{k,h}=0$. 因为 $K$ 完备，命题 10.2.11 确保 $c_{k}:=\sum_{h\geq0}c_{k,h}$ 存在. 我们断言 $f:=\sum_{k\geq0}c_{k}t^{k}\in K\langle t\rangle$ 并给出 $\sum_{k=0}^{\infty}f_{k}$.

<!-- page 402 -->

对任意 $\epsilon>0$, 取 $N$ 使得 $k\geq N\implies\|f_{k}\|<\epsilon$, 于是

$$
k\geq N\implies|c_{k}|\leq\sup_{h\geq0}|c_{k,h}|=\|f_{k}\|\leq\epsilon,
$$

故 $f:=\sum_{k\geq0}c_{k}t^{k}\in K\langle t\rangle$. 其次, 在 $K\langle t\rangle$ 中有等式

$$
f-\sum_{k=0}^{N}f_{k}=\sum_{h\geq0}\left(c_{k}-\sum_{k=0}^{N}c_{k,h}\right)t^{h}=\sum_{h\geq0}\underbrace{\left(\sum_{k>N}c_{k,h}\right)t^{h}}_{|\cdot|\leq\epsilon}
$$

从而 $f=\sum_{k=0}^{\infty}f_{k}$.

注记 10.5.4 基于命题 10.2.11, 对任意 $x\in K$ 和 $f=\sum_{k\geq0}c_{k}t^{k}\in K\llbracket t\rrbracket$, 能以收敛无穷级数对 $f$ 在 $t=x$ 处求值的充要条件是

$$
\lim_{k\to\infty}|c_{k}|\cdot|x|^{k}=0.
$$

当 $x$ 取遍“单位闭圆盘” $K^{\circ}=\{x:|x|\leq1\}$ 的元素时, 为了让求值有意义, 合理的要求是 $\lim_{k\to\infty}|c_{k}|=0$, 亦即 $f\in K\langle t\rangle$. 请读者琢磨这和 $\mathbb{C}$ 上情形的异同.

现代数学的一个基本见地是沿波讨源：为了研究或表述一个几何对象 $X$ 的性质，可以从 $X$ 上的全体函数，或更精确地说是这些函数构成的“层” $\mathcal{O}_{X}$ 出发。套用于 $X=K^{\circ}$，相系的几何可以设想为某种 $K$ 上的非 Archimedes 解析几何，而 $K\langle t\rangle$ 就是单位闭圆盘的一种代数化身；之所以称为解析几何，是因为我们依靠收敛幂级数来探测或表达相关的性质。我们马上会看到，除了 Gauss 范数之外，许多其它的范数乃至于秩 $>1$ 之赋值都会自然登场。

让我们迅速勾勒 $K\langle T\rangle$ 上的几种赋值; 它们在 Huber 的进制空间理论中一同描述了 $K^{\circ}$ 的解析几何. 为了得到干净的结果, 下面假定 K 不仅完备还是代数闭的. 对任意 $x\in K$ 和 $r\in\mathbb{R}_{\geq0}$, 定义闭圆盘 $B(x,r):=\{y\in K:|y-x|\leq r\}$.

I. 经典点: 对每个 $x\in K^{\circ}$, 映射 $f\mapsto|f|_{x}:=|f(x)|$ 给出 $K\langle t\rangle$ 上的乘性范数, 相应地 $w_{x}:f\mapsto-\log|f|_{x}$ 给出 $K\langle t\rangle$ 的秩 1 赋值, 可以证明 $x=y\iff w_{x}$ 等价于 $w_{y}$, 而且 $w_{x}^{-1}(\infty)=\mathfrak{m}_{x}:=\{f:f(x)=0\}$.

II. 半径为 $0\leq r\leq1$，圆心为 $x\in K^{\circ}$ 且 $r\in|K|$ 的闭圆盘 $B:=B(x,r)$：对 $f=\sum_{n\geq0}c_{n}(t-x)^{n}\in K\langle t\rangle$，相应的乘性范数是 $|f|_{B}:=\sup_{n\geq0}|c_{n}|r^{n}$。我们仍可定义相应的秩 1 赋值

$$
w_{B}=-\log|\cdot|_{B}=\inf\{v(c_{n})-n\log r:n=0,1,2,\ldots\}.
$$

$\diamond r=0\Longrightarrow|f|_{B}=|f|_{x}$, 回到 I 的情形;

<!-- page 403 -->

$\diamond r=1\Longrightarrow|f|_{B}=\|f\|$, 回到 Gauss 范数.

III. 同上, 但半径 $r\notin|K|$. 可以证明无论 $r$ 是否属于 $|K|$, 总有 $|f|_{B}=\sup_{x\in B}|f(x)|$, 从而 $|\cdot|_{B}$ 确实只与闭圆盘 $B$ 有关, 而与圆心 $x$ 的选取无关.

IV. 尽头点: 设 $B_{1}\supset B_{2}\supset\cdots$ 为 $K^{\circ}$ 中一列闭圆盘, 并且 $\bigcap_{k\geq1}B_{k}=\varnothing$, 定义乘性范数 $|f|_{(B_k)_{k\geq1}}:=\inf_{k\geq1}|f|_{B_k}$; 同样地, 我们也有相应的秩 1 赋值 $w_{(B_k)_{k\geq1}}$. 留意到 $\mathbb{C}$ 中递相嵌套的闭圆盘 $B_{1}\supset B_{2}\supset\cdots$ 必然有交, 在此则未必.

V. 赋予 $\Gamma:=\mathbb{R}\oplus\mathbb{Z}\alpha$ 全序交换群的结构 ($\alpha$ 仅是一个方便的符号), 以使

$$
r>0\implies r>\alpha>0;
$$

思路：$\alpha$ 是“正无穷小”. 现在对 $x\in K^{\circ}$ 和 $0\leq r<1$ 定义赋值

$$
w_{x,-}:K\langle t\rangle\longrightarrow\Gamma\sqcup\{\infty\}
$$

$$
f=\sum_{n\geq0}c_{n}(t-x)^{n}\longmapsto\inf\{v(c_{n})-n\log r+n\alpha:n=0,1,2,\ldots\}.
$$

不妨想象它对应到 $B(x,re^{-\alpha})$，其半径小于但无穷接近 $r$。可以证明 $w_{x-}$ 只和开圆盘 $\{y:|y-x|<r\}$ 有关。当 $r\notin|K|$ 时，$w_{x-}$ 等价于 III 的 $w_{B(x,r)}=-\log|\cdot|_{B(x,r)}$；而当 $r\in|K|$ 时 $w_{x-}$ 与上述几种赋值皆不等价。

同理, 对于 $0<r\leq1$ 的情形引进负无穷小 $-\alpha$, 则得赋值 $w_{x,+}$; 它只和 $B(x,r)$有关.

这些赋值的共性之一在于它们限制到 $K^{\circ}\langle t\rangle=K\langle t\rangle\cap K^{\circ}[\![t]\!] $ 上都 $\geq0$ 。以上Ⅰ型点容易理解，它们恰是 $K^{\circ}$ 的元素，然而Ⅰ型点构成的拓扑空间“完全不连通”（见 [63，定义 1.7.3]），照搬经典方法得到的几何乏善可陈。另外，Ⅱ和Ⅲ两型的点可以比作代数几何学中常用的“泛点”。当Ⅱ，III两型点的 $r\in[0,1]$ 连续地变化时，在适当的拓扑下，这些赋值（或点）描出一棵无穷分枝的树：

◇ 它以 Gauss 范数 $(r=1)$ 为根，

◇以Ⅰ和Ⅳ型点为树梢，

◇以Ⅱ型点为分枝处, 周边簇拥着一群无穷近的V型点.

对之只能写意地描绘，以下将 V 型点画作

<!-- page 404 -->

![](../images/d6474485fec040a8cbc037c8.png)

全体 I—IV 型点构成了对应于单位闭圆盘的 Berkovich 空间. 余下 V 型点对应于秩 $>1$ 之赋值, 它们的几何图像比较隐晦, 技术上却有其方便, 也自有思想渊源: 比照代数几何学, 这正是奇点理论中经典的 Zariski–Riemann 空间的变奏. 这类赋值空间在数论, 代数几何与动力系统的研究中应用甚多. 我们点到为止.

# 10.6 一般扩域的赋值

第一步是对域上赋值给出基于环论的描述.

命题 10.6.1 设 $K^{\circ}$ 为整环，$K:=\operatorname{Frac}(K^{\circ})$ 为其分式域。若对任意 $x\in K^{\times}$ 皆有 $x\in K^{\circ}$ 或 $x^{-1}\in K^{\circ}$，则存在赋值 $v:K\to\Gamma$ 使得 $K^{\circ}$ 是相应的赋值环，而且 $v$ 在等价（定义 10.3.2）意义下唯一。

证明 唯一性已经在定义 10.3.2 之前讨论过了. 以下构造 $v$. 取 $\Gamma:=K^{\times}/K^{\circ\times}$ (乘法群), 定义序结构 $xK^{\circ\times}\leq yK^{\circ\times}\iff x^{-1}y\in K^{\circ}$. 容易由条件看出 $(\Gamma,\leq)$ 是全序交换群, 而 $v:K^{\times}\to\Gamma$ 是商同态. 要点在于检验 (10.5). 令 $x,y\in K^{\times}$, $\alpha:=xy^{-1}$, 不妨假设 $x+y\neq0$, 我们有

$$
v(x+y)<v(y)\iff\frac{x+y}{y}=\alpha+1\notin K^{\circ}\iff\alpha\notin K^{\circ}.
$$

同理, $v(x+y)<v(x)\iff\alpha^{-1}\notin K^{\circ}$. 这两者不能同时成立.

定义 10.6.2 我们将满足命题 10.6.1 中条件的整环 $K^{\circ}$ 称为赋值环. 若相应的赋值离散, 则称 $K^{\circ}$ 为离散赋值环.

根据命题 10.6.1，此定义非但不以 §10.3 的理论为前提，还反过来决定了分式域 $K=\operatorname{Frac}(K^{\circ})$ 及其上的赋值 v. 具有唯一极大理想的交换环称为局部环，定义-定理 10.3.1 断言赋值环必为局部环.

延拓赋值的根本工具是以下关于交换环的定理.

定理 10.6.3 (C. Chevalley) 设 $L$ 为域, $R\subset L$ 为子环, 而 $\mathfrak{p}$ 是 $R$ 的素理想. 必存在以 $L$ 为分式域的赋值环 $\mathfrak{o}$, 使得 $\mathfrak{o}\supset R$ 而且其极大理想 $\mathfrak{m}$ 满足 $\mathfrak{m}\cap R=\mathfrak{p}$.

<!-- page 405 -->

证明 回忆 §5.3: 因 $\mathfrak{p}\subset R$ 为素理想之故, $S:=R\setminus\mathfrak{p}$ 是乘性子集, 故可定义局部化 $R_{\mathfrak{p}}:=R[S^{-1}]$. 命题 5.3.13 保证 $R_{\mathfrak{p}}$ 是局部环: 它只有唯一一个极大理想 $\mathfrak{p}[S^{-1}]=\mathfrak{p}R_{\mathfrak{p}}$. 今考虑所有满足下列条件的资料 $(A,\mathfrak{a})$:

$R_{\mathfrak{p}}\subset A\subset L:$ 子环, $\mathfrak{a}\subsetneq A:$ 真理想, $\mathfrak{a}\supset\mathfrak{p}R_{\mathfrak{p}}.$

全体 $(A,\mathfrak{a})$ 构成非空集 $\mathcal{P}$, 具有偏序

$$
(A_{1},\mathfrak{a}_{1})\leq(A_{2},\mathfrak{a}_{2})\iff(A_{1}\subset A_{2})\wedge(\mathfrak{a}_{1}\subset\mathfrak{a}_{2}).
$$

对每个 $(A,\mathfrak{a})\in\mathcal{P}$, 交集 $\mathfrak{a}\cap R_{\mathfrak{p}}$ 必为 $R_{\mathfrak{p}}$ 的真理想, 否则将有 $1\in\mathfrak{a}$. 故 $\mathfrak{a}\cap R_{\mathfrak{p}}=\mathfrak{p}R_{\mathfrak{p}}$, 从而有

$$
\mathfrak{p}=(\mathfrak{p}R_{\mathfrak{p}}\cap R)=\mathfrak{a}\cap R_{\mathfrak{p}}\cap R=\mathfrak{a}\cap R
$$

(回忆命题 5.3.13 及它之前的讨论). 利用熟悉的论证, 以 Zorn 引理选取 $(\mathcal{P},\leq)$ 的极大元 $(\mathfrak{o},\mathfrak{m})$. 注意到极大性蕴涵 $\mathfrak{m}\subset\mathfrak{o}$ 是极大理想, 故仅须证明 $\mathfrak{o}$ 为赋值环并且分式域为 $L$.

首先证明 $o\setminus m=o^{\times}$ . 若 $y\in o\setminus m$ 而 $y^{-1}\notin o$ , 则可构造扩环 $o[y^{-1}]$ 及其理想 $m[y^{-1}]$ . 如 $m[y^{-1}]$ 为真理想则给出 $(\mathcal{P},\leq)$ 中更大的元素, 矛盾. 如果 $m[y^{-1}]\ni1$ , 则存在等式 $c_{0}+c_{1}y^{-1}+\cdots+c_{k}y^{-k}=1$ , 系数 $c_{i}\in m$ . 两边同乘以 $y^{k}$ 给出

$$
c_{0}y^{k}+c_{1}y^{k-1}+\cdots+c_{k}=y^{k}.
$$

由 $(o,\mathfrak{m})$ 极大可知 $\mathfrak{m}$ 是极大理想, 特别地也是素理想, 故左式属于 $\mathfrak{m}$ 而右式不然, 矛盾.

假若 $\mathfrak{o}$ 不是以 $L$ 为分式域的赋值环, 则存在 $x\in L^{\times}$ 使得 $x^{\pm1}\notin\mathfrak{o}$, 因此 $\mathfrak{o}\subsetneq\mathfrak{o}[x^{\pm1}]\subset L$. 由 $(\mathfrak{o},\mathfrak{m})$ 在 $\mathcal{P}$ 中的极大性必有 $\mathfrak{m}\cdot\mathfrak{o}[x^{\pm1}]=\mathfrak{o}[x^{\pm1}]$. 于是存在等式

$$
\sum_{i=0}^{n}a_{i}x^{i}=1=\sum_{j=0}^{m}b_{j}x^{-j},\quad a_{i},b_{j}\in\mathfrak{m},\quad a_{n},b_{m}\neq0.
$$

考虑这般等式中 $n,m$ 均极小者; 应用对称性 $x\leftrightarrow x^{-1}$ 不妨假定 $n\geq m$. 根据上一步有 $1-b_{0}\in\mathfrak{o}^{\times}$, 右式可改写作

$$
1=\sum_{j=1}^{m}c_{j}x^{-j},\quad c_{j}:=b_{j}(1-b_{0})^{-1}\in\mathfrak{m},
$$

<!-- page 406 -->

左右同乘以 $x^{n}$ 给出 $x^{n}=\sum_{j=1}^{m}c_{j}x^{n-j}$. 于是

$$
1=\sum_{i=0}^{n-1}a_{i}x^{i}+\sum_{j=1}^{m}a_{n}c_{j}x^{n-j}
$$

这与 $n$ 的极小性矛盾. 明所欲证.

定理 10.6.4 给定域 $K$ 和赋值 $v:K\to\Gamma\sqcup\{\infty\}$，对任意域扩张 $L|K$ 皆存在赋值 $w:L\to\Gamma'\sqcup\{\infty\}$，$\Gamma'\supset\Gamma$，使得 $w|_{K}=v$.

证明 不妨设 $L\supset K$。在定理 10.6.3 中取 $(R,\mathfrak{p})=(K^{\circ},K^{\circ\circ})$，遂得以 $L$ 为分式域的赋值环 $\mathfrak{o}\supset K^{\circ}$，使得极大理想 $\mathfrak{m}$ 满足 $\mathfrak{m}\cap K^{\circ}=K^{\circ\circ}$。我们断言 $K\cap\mathfrak{o}=K^{\circ}$：已知 $K\cap\mathfrak{o}\supset K^{\circ}$，设 $x\in K\cap\mathfrak{o}$，若 $x\notin K^{\circ}$ 则必有 $x^{-1}\in K^{\circ\circ}\subset\mathfrak{m}$，从而 $x,x^{-1}\in\mathfrak{o}^{\times}$，但局部环 $\mathfrak{o}$ 必满足 $\mathfrak{o}^{\times}=\mathfrak{o}\setminus\mathfrak{m}$，矛盾。

根据命题 10.6.1, 子环 $\mathfrak{o}$ 确定赋值 $w:L\to\Gamma'\sqcup\{\infty\}$. 由于 $\{x\in K:w(x)\geq0\}=K\cap\mathfrak{o}$, 基于定义 10.3.2 和以上断言立见 $w|_{K}$ 等价于 $v$, 而且在等价意义下不妨设 $\Gamma'\supset\Gamma$ 而 $w|_{K}=v$. $\square$

对于 $L|K$, 这般赋值延拓简记为 $w\mid v$. 相应地有赋值环和剩余类域的嵌入

$$
K_{v}^{\circ}\hookrightarrow L_{w}^{\circ},\quad K_{v}^{\circ\circ}=L_{w}^{\circ\circ}\cap K_{v}^{\circ},\quad\kappa(v)\hookrightarrow\kappa(w).
$$

定义 10.6.5 对于域扩张 $L|K$ 和赋值的延拓 $w\mid v$, 定义基数

$$
e(w\mid v):=(w(L^{\times}):v(K^{\times})),
$$

$$
f(w\mid v):=[\kappa(w):\kappa(v)],
$$

分别称为 $w\mid v$ 的分歧次数和剩余次数.

命题 10.6.6 承上, 对完备化 $\hat{L}|\hat{K}$ 和 $\hat{w}|\hat{v}$ 有 $e(w|v)=e(\hat{w}|\hat{v})$ 和 $f(w|v)=f(\hat{w}|\hat{v})$.

证明 按 §10.2 的构造, 完备化保持值群不变, 命题 10.3.4 确保剩余类域亦不变.

命题 10.6.7 设 $L|M|K$ 为域扩张的塔, $w\mid v\mid u$ 为其上赋值的延拓, 则 $e(w\mid u)=e(w\mid u)e(u\mid v)$, $f(w\mid u)=f(w\mid u)f(u\mid v)$.

证明 缘由是域扩张的次数和群的指数都具有塔性质 (命题 4.1.13, 8.1.5).

命题 10.6.8 对于有限域扩张 $L|K$ 和赋值的延拓 $w|v$，必有

$$
e(w\mid v)f(w\mid v)\leq[L:K].
$$

证明 取 $\{y_{i}\in L^{\times}\}_{i=1}^{m},\{z_{j}\in L^{\circ}\}_{j=1}^{n}$ 使得

<!-- page 407 -->

◇ $w(y_{1}),\ldots,w(y_{m})\bmod v(K^{\times})$ 相异,

◇ $z_{1},\ldots,z_{n}$ 在 $\kappa(w)$ 中的像在 $\kappa(v)$ 上线性无关.
对之证明 $\{y_{i}z_{j}\in L\}_{\substack{1\leq i\leq m\\1\leq j\leq n}}$ 在 $K$ 上线性无关即可. 设有

$$
\sum_{i,j}a_{ij}y_{i}z_{j}=0,\quad a_{ij}\in K\text{不全为零.}
$$

命 $A_{i}:=\sum_{j}a_{ij}z_{j}$. 兹断言当 $a_{i1},\ldots,a_{in}$ 不全为零时 $A_{i}\neq0$. 取 $1\leq t\leq n$ 使得 $v(a_{it})$ 尽可能小; 于是 $w(a_{it}^{-1}A_{i})=w\left(\sum_{j}a_{it}^{-1}a_{ij}z_{j}\right)$ 必为 0, 否则 $\sum_{j}a_{it}^{-1}a_{ij}z_{j}\in L^{\circ}$ 将导致 $z_{1},\ldots,z_{m}$ 在 $\kappa(w)$ 中的像 $\kappa(v)$-线性相关. 此论证连带说明了当 $A_{i}\neq0$ 时, 取 $t$ 如上则有

$$
w(A_{i})=v(a_{it})+w\left(\sum_{j}a_{it}^{-1}a_{ij}z_{j}\right)=v(a_{it})\in v(K^{\times}).
$$

上述讨论表明关系式 $\sum_{i}A_{i}y_{i}=0$ 中必有非零项. 根据引理 10.2.6, 必存在 $i\neq k$ 使得 $A_{i}y_{i}$, $A_{k}y_{k}$ 皆非零而且其 $w$-赋值相同, 由此导出矛盾如下

$$
w(y_{i})=w(y_{k})+w(A_{k})-w(A_{i})\equiv w(y_{k})\pmod{v(K^{\times})}.
$$

明所欲证.

上述结果对超越域扩张也有相应的类比，称作 Abhyankar 不等式:

$$
\mathrm{tr.}\deg(\kappa(w)|\kappa(v))+\mathrm{rk}_{\mathbb{Q}}\left(\left(w(L^{\times})/v(K^{\times})\right)\underset{\mathbb{Z}}{\otimes}\mathbb{Q}\right)\leq\mathrm{tr.}\deg(L|K);
$$

这在代数几何学的奇点解消理论中是个有用的工具.

推论 10.6.9 承上, 值群 $w(L^{\times})$ 可以保序地嵌入 $v(K^{\times})$. 因此 $v$ 是秩 1 赋值 (或离散赋值) 当且仅当 $w$ 亦然.

证明 全序交换群必无挠, 因之 $\gamma\mapsto e(w\mid v)\cdot\gamma$ 给出保序单自同态 $\Gamma_{w}\hookrightarrow\Gamma_{w}$, 其像落在 $\Gamma_{v}$ 中. 特别地 $\Gamma_{v}\subset\mathbb{R}\iff\Gamma_{w}\subset\mathbb{R}$, 而且 $\Gamma_{v}\simeq\mathbb{Z}\iff\Gamma_{w}\simeq\mathbb{Z}$. $\square$

命题 10.6.8 的叙述看似颇弱, 却是一窥赋值在代数扩张中如何延拓的垫脚石. 这一课题是下节的主要任务.

<!-- page 408 -->

# 10.7 代数扩域的赋值

我们从基域 $K$ 完备的情形入手.

定理 10.7.1 设域 $K$ 对秩 1 赋值 $v:K\to\mathbb{R}\sqcup\{\infty\}$ 完备, $L|K$ 是有限扩张, 则存在唯一的延拓 $w\mid v$; 这样的 $w$ 自动是秩 1 的, 并满足完备性和

$$
w(x)=\frac{1}{[L:K]}\cdot v(\mathrm{N}_{L|K}(x)),\quad x\in L^{\times}.
$$

证明 置 $n=[L:K]$. 根据定理 10.6.4 和推论 10.6.9, 所求的延拓 $w$ 不仅存在, 而且其值群可以保序嵌入 $\mathbb{R}$. 赋值 $v$ 和 $w$ 各自给出 $K,L$ 上的非 Archimedes 绝对值 $|\cdot|_{v}$, $|\cdot|_{w}$. 因此 $(L,|\cdot|_{w})$ 相对于 $(K,|\cdot|_{v})$ 是有限维赋范向量空间, 命题 10.4.9 确保 $L$ 对 $|\cdot|_{w}$ (亦即对 $w$) 完备; 进一步, 如取定 $K$ 上的基 $x_{1},\ldots,x_{n}\in L$, 则相应的 $K^{n}\rightsquigarrow L$ 乃是同胚.

证明 $w(x)=\frac{1}{n}v(N_{L|K}(x))\in\mathbb{R}$ 即可得到 $w$ 的唯一性. 为此, 利用基 $x_{1},\ldots,x_{n}$ 将 $N_{L|K}$ 视同映射 $K^{n}\simeq L\to K$; 根据定义 7.8.3, $N_{L|K}(x)=\det(m_{x}:K^{n}\to K^{n})$ 实为 $K$ 上的 $n$ 元多项式函数. 细观 $K^{n}$ 上的范数 $\sup-\|\cdot\|$ 可知多项式函数皆连续.

取定 $x\in L^{\times}$. 考虑

$$
y:=\frac{\mathrm{N}_{L|K}(x)}{x^{n}},\quad\mathrm{N}_{L|K}(y)=1,\quad w(y)=v(\mathrm{N}_{L|K}(x))-nw(x).
$$

假若 $w(y)>0$ 则在 $L$ 中 $\lim_{k\to\infty}y^{k}=0$，这同 $\mathrm{N}_{L|K}(y^{k})=\mathrm{N}_{L|K}(y)^{k}=1$ 和 $\mathrm{N}_{L|K}$ 的连续性矛盾。假若 $w(y)<0$ 则 $\lim_{k\to\infty}y^{-k}=0$ 同样导出矛盾。于是 $w(y)=0$，明所欲证。$\square$

推论 10.7.2 若域 $K$ 对秩 1 赋值 $v:K\to\mathbb{R}\sqcup\{\infty\}$ 完备, 则 $v$ 可唯一地延拓到任何代数扩张 $L|K$ 上的秩 1 赋值.

证明 由命题 8.1.12, $L|K$ 是有限子扩张的并.

推论 10.7.3 设域 $K$ 对绝对值 $|\cdot|_{K}$ 完备, $L|K$ 是有限扩张, 则 $L$ 上存在唯一的绝对值 $|\cdot|$ 延拓 $|\cdot|_{K}$, 它由下式给出

$$
|x|=\left|\mathrm{N}_{L|K}(x)\right|_{K}^{1/[L:K]},\quad x\in L.
$$

而且 $L$ 对之是完备的. 进一步, $|\cdot|_{K}$ 可唯一地延拓到任何代数扩张 $L|K$ 上.

证明 根据命题 10.4.4, 非 Archimedes 绝对值的情形归结为前述定理及推论; 至于 Archimedes 的情形则可由定理 10.4.11 处理. $\square$

<!-- page 409 -->

定理 10.7.4 在定理 10.7.1 的条件下, 进一步假设 $v$ 为离散赋值, 则

$$
e(w\mid v)f(w\mid v)=[L:K].
$$

证明 记 $e:=e(w\mid v)$, $f:=f(w\mid v)$. 命题 10.6.8 给出 $ef\leq[L:K]$.

不妨设 $v(K^{\times})=\mathbb{Z}$，推论 10.6.9 表明 $w$ 亦离散，而且 $w(L^{\times})=\frac{1}{e}\mathbb{Z}$. 取定 $\varpi\in K^{\circ\circ}$ 和 $\Pi\in L^{\circ\circ}$ 使得 $v(\varpi)=1$，$w(\Pi)=\frac{1}{e}$. 今将往证 $L^{\circ}$ 作为 $K^{\circ}$-模有 $ef$ 个生成元：若然，由于 $v,w$ 都是秩 1 赋值，可应用引理 10.3.3 得出

$$
L=L^{\circ}\left[\frac{1}{\varpi}\right]\supset K^{\circ}\left[\frac{1}{\varpi}\right]=K,
$$

由此知 $L$ 作为 $K$-向量空间也有 $ef$ 个生成元, 从而得到 $ef\geq[L:K]$.

以下将赋值环元素在剩余类域中的像以上划线标记, 如 $z\mapsto\bar{z}$ 等. 取 $\{z_{j}\in L^{\circ}\}_{j=1}^{f}$ 使得

$$
\kappa(w)=\bigoplus_{j=1}^{f}\kappa(v)\cdot\bar{z}_{j}.
$$

对任意 $x\in L^{\circ}$，存在 $a_{1},\ldots,a_{f}\in K^{\circ}$ 使得 $\bar{x}=\sum_{j}\bar{a}_{j}\bar{z}_{j}$；易言之 $w(x-\sum_{j}a_{j}z_{j})>0$。
此式可进一步写作

$$
x=\sum_{j=1}^{f}a_{j}z_{j}+\Pi^{r}\varpi^{q}\cdot x',\quad x'\in(L^{\circ})^{\times},\quad0\leq r<e,\ q\geq0,\ q+\frac{r}{e}>0.
$$

对 $x^{\prime}$ 重复操作得到 $a_{1}^{\prime},\ldots,a_{f}^{\prime}$ 使 $w(x^{\prime}-\sum_{j}a_{j}^{\prime}z_{j})>0$, 代入上一步可得

$$
x=\sum_{j=1}^{f}\left(a_{j}+\Pi^{r}\varpi^{q}a'_{j}\right)z_{j}+\Pi^{r'}\varpi^{q'}x'',
$$

$$
x''\in(L^{\circ})^{\times},\quad0\leq r'<e,\ q'\geq0.\quad q'+\frac{r'}{e}>q+\frac{r}{e}.
$$

如是迭代以逼近 $x$，并按 $\varpi$ 的幂次 $q$ 整理之，得到一族系数 $a_{j}^{(q,r)}\in K^{\circ}$ 使得序列

$$
x_{N}:=\sum_{j=1}^{f}\sum_{r=0}^{e-1}\left(\sum_{q=0}^{N-1}a_{j}^{(q,r)}\varpi^{q}\right)\Pi^{r}z_{j},\quad N\geq1
$$

满足于 $w(x_{N}-x)\geq N$. 由此可知

◇ $\lim_{N\to\infty}x_{N}=x;$

◇ 由命题 10.2.11 和 $K$ 的完备性, 每个无穷级数 $\sum_{q=0}^{\infty}a_{j}^{(q,r)}\varpi^{q}$ 皆有极限 $a_{j}^{(r)}\in K^{\circ}$.

<!-- page 410 -->

取极限给出 $x=\sum_{j=1}^{f}\sum_{r=0}^{e-1}a_{j}^{(r)}\Pi^{r}z_{j}$. 这就说明 $L^{{\circ}}=\sum_{\substack{1\leq j\leq f\\0\leq r<e}}K^{{\circ}}\cdot\Pi^{r}z_{j}$. 证毕.

现在考虑 $K$ 上的秩 $1$ 赋值 $v$, 完备化记为 $K_{v}$, 其赋值仍标作 $v$. 记 $\overline{K_{v}}$ 为 $K_{v}$ 的一个代数闭包. 推论 10.7.2 说明 $v$ 唯一地延拓为 $\overline{K_{v}}$ 上的秩 $1$ 赋值 $\bar{v}$.

现在给定代数扩张 $L|K$. 照例记全体 $K$-嵌入 $L\to\overline{K_{v}}$ 为 $\mathrm{Hom}_{K}(L,\overline{K_{v}})$, 群 $\mathrm{Aut}_{K_v}(\overline{K_{v}})$ 在此集合上有自然的左作用 $\iota\xmapsto{\sigma}\circ\iota$. 考量 $v$ 在 $L$ 上的所有延拓 $w\mid v$, 分成两种情形:

1. 设 $L|K$ 有限, 记 $L_{w}$ 为 $L$ 对 $w$ 的完备化. 由完备化的函子性可得域图

![](../images/0e7c465a9b52fcb15412afac.png)

因而在 $L_{w}$ 中可作复合 $LK_{v}$. 然而 $[LK_{v}:K_{v}]\leq[L:K]$ 有限故定理 10.7.1 蕴涵 $LK_{v}$ 对 $w$ 完备, 同时包含 $L$, 再由完备化 $L_{w}$ 的性质即知

$$
LK_{v}=L_{w},\quad[L_{w}:K_{v}]\leq[L:K].\tag{10.9}
$$

2. 对于一般的代数扩张 $L|K$ 和 $w|v$, 我们取

$$
L_{w}:=\varinjlim_{E|K:\text{有限}}E_{w}.
$$

根据先前讨论，对 $L|K$ 的任两个有限子扩张 $M\supset E$，其完备化皆有自然嵌入 $E_{w}\hookrightarrow ME_{w}=M_{w}$，上述极限（或递增并）因之是合理的。应用 (10.9) 可知 $E_{w}|K_{v}$ 有限，故 $L_{w}|K_{v}$ 是代数扩张，赋值 $v$ 在 $L_{w}$ 上的唯一延拓仍记为 $w$。

3. 如果 $L|K$ 是 Galois 扩张, 那么 $\operatorname{Gal}(L|K)$ 也自然地右作用在全体赋值 $w|v$ 上: $w\mapsto w\circ\tau$ (此处 $\tau\in\operatorname{Gal}(L|K)$). 称 $\operatorname{Stab}_{\operatorname{Gal}(L|K)}(w)$ 为赋值 $w$ 的分解群.

定理 10.7.5 对任意代数扩张 $L|K$, 我们有双射

$$
\ce{Aut_K_v(\overline{K_v})\backslash Hom_K(L, \overline{K_v}) ->[1:1] \{w : L 的秩 1 赋值, w | v\}}
$$

$$
\iota\xmapsto{\bar{v}\circ\iota.}
$$

若 $L|K$ 是 Galois 扩张, 则对任意 $w,w'\mid v$ 都存在 $\tau\in\operatorname{Gal}(L|K)$ 使得 $w'=w\circ\tau$.

<!-- page 411 -->

证明 先说明所示映射良定. 显然 $(\bar{v}\circ\iota)|_{K}=\bar{v}|_{K}=v$. 若 $\sigma\in\mathrm{Aut}_{K_v}(\overline{K_{v}})$, 由延拓 $\bar{v}\mid v$ 的唯一性可知 $\bar{v}\circ\sigma=\bar{v}$, 从而 $\bar{v}\circ\sigma\iota=\bar{v}\circ\iota$.

下一步是说明映射为满. 定义 $L_{w}$ 如上. 既知 $L_{w}|K_{v}$ 仍是代数扩张, 故存在 $K_{v}$-嵌入 $i:L_{w}\hookrightarrow\overline{K_{v}}$. 再次运用赋值延拓的唯一性导出 $w=\bar{v}\circ i$. 取 $\iota=i|_{L}$ 便是.

下面证映射为单：假设 $\iota_{1},\iota_{2}:L\to\overline{K_{v}}$ 满足 $\bar{v}\circ\iota_{1}=w=\bar{v}\circ\iota_{2}$. 当 $L|K$ 有限时，取完备化可从 $\iota_{i}$ 导出 $\hat{\iota}_{i}:L_{w}\hookrightarrow\overline{K_{v}}$；对于一般的 $L|K$, 考虑其有限子扩张 $E|K$ 亦可如是操作. 假设相当于 $\iota_{2}\iota_{1}^{-1}:\iota_{1}(L)\rightsquigarrow\iota_{2}(L)$ 保持赋值 $\bar{v}$，于是 $K$-嵌入 $\iota_{2}\iota_{1}^{-1}$ 连续地延拓为 $K_{v}$-嵌入 $\sigma_{0}:\hat{\iota}_{1}(L_{w})\rightsquigarrow\hat{\iota}_{2}(L_{w})$. 根据命题 8.3.6，进一步延拓 $\sigma_{0}$ 为 $\sigma\in\mathrm{Aut}_{K_v}(\overline{K_{v}})$. 此时有 $\iota_{2}=\sigma\iota_{1}$.

最后, 假定 $L|K$ 为有限 Galois 扩张, $w,w'\mid v$ 相异. 我们将从 $w\operatorname{Gal}(L|K)\cap w'\operatorname{Gal}(L|K)=\varnothing$ 导出矛盾. 逼近定理 10.4.5 断言存在 $x\in L$ 使 $w\tau(x)>0$ 而 $w'\tau(x)<0$, 其中 $\tau\in\operatorname{Gal}(L|K)$ 任取. 定理 8.6.2 给出

$$
0<\sum_{\tau}w\tau(x)=v(\mathrm{N}_{L|K}(x))=\sum_{\tau}w'\tau(x)<0
$$

故矛盾. 对于一般的 Galois 扩张 $L|K$, 对其有限 Galois 子扩张 $E|K$ 定义

$$
\mathcal{T}_{E}:=\{\tau\in\mathrm{Gal}(L|K):w'|_{E}=w\tau|_{E}\}.
$$

目标是证 $\bigcap_{E}\mathcal{T}_{E}\neq\varnothing$. 因为 $[E:K]$ 有限而 $\mathcal{T}_{E}$ 是一些 $\operatorname{Gal}(L|E)$-陪集之并, 它对 Krull 拓扑既开又闭 (引理 9.2.3). 运用标准的紧性论证: 假若 $\bigcap_{E}\mathcal{T}_{E}=\varnothing$, 因 $\operatorname{Gal}(L|K)$ 为紧空间故存在 $E_{1},\ldots,E_{k}$ 使得 $\bigcap_{i=1}^{k}\mathcal{T}_{E_i}=\varnothing$; 然而 $M:=E_{1}\cdots E_{k}$ 是 $K$ 的有限 Galois 扩张, 而上式蕴涵 $w|_{M}$ 和 $w'|_{M}$ 不在同一个 $\operatorname{Gal}(M|K)$-轨道中. 矛盾. $\square$

引理 10.7.6 设 $L=K(x)$，其中 $x$ 的极小多项式为 $P\in K[X]$。设 $P$ 在 $K_{v}[X]$ 中的不可约分解为 $P=P_{1}^{m_1}\cdots P_{n}^{m_n}$，则 $\{w:w\mid v\}$ 与 $\{P_{1},\ldots,P_{m}\}$ 一一对应：设 $P_{i}$ 有根 $\alpha\in\overline{K_{v}}$，则相应的 $w$ 由 $\bar{v}\circ\iota_{\alpha}$ 给出，此处 $\iota_{\alpha}:F(x)\to\overline{K_{v}}$ 由 $\iota_{\alpha}(x)=\alpha$ 确定。

证明 根据定理 10.7.5, 一切归结为域论性质

$$
\begin{array}{c}\operatorname{Aut}_{K_v}(\overline{K_{v}})\setminus\operatorname{Hom}_{K}(K(x),\overline{K_{v}})\\\downarrow_{1:1}\\\operatorname{Aut}_{K_v}(\overline{K_{v}})\setminus\{\alpha\in\overline{K_{v}}:P(\alpha)=0\}\xrightarrow{1:1}\{P_{1},\ldots,P_{n}\\end{array}
$$

第一个双射源于命题 8.2.3, 第二个源于推论 8.3.8.

有鉴于此，不妨将 $P$ 在 $K_{v}[X]$ 中的不可约分解用 $w\mid v$ 标号，写作 $P=\prod_{w\mid v}P_{w}^{m_w}$.

<!-- page 412 -->

定理 10.7.7 设 $L=K(u)$ 为 $K$ 的有限扩张, 则有 $K_{v}$-代数的满同态

$$
\Phi:L\underset{K}{\otimes}K_{v}\twoheadrightarrow\prod_{w\mid v}L_{w}
$$

$$
x\otimes t\mapsto(xt)_{w}.
$$

当 $L|K$ 可分时 $\Phi$ 是同构.

证明 令 $u$ 的极小多项式为 $P\in K[X]$. 它在 $K_{v}[X]$ 中分解为 $P=\prod_{w|v}P_{w}^{m_w}$. 请回忆引理 10.7.6 的证明: $w$ 由 $K$-嵌入 $\iota_{w}:L\to\overline{K_{v}}$ 给出, 其中 $\iota_{w}(u)$ 为 $P_{w}$ 之根, 取完备化得到 $\hat{\iota}_{w}:L_{w}\hookrightarrow\overline{K_{v}}$; 同时 (10.9) 给出

$$
L_{w}=LK_{v}=K_{v}(u)\xhookrightarrow{\hat{\iota}_{w}}\overline{K_{v}};
$$

故 $L_{w}\simeq K_{v}[X]/(P_{w})$. 综之有 $K_{v}$-代数范畴中的交换图表

![](../images/f3b6027b18237a2340602dc9.png)

顶层的水平同构是中国剩余定理 5.5.2. 故 $\Phi$ 满; 当 $L|K$ 可分时 $m_{w}=1$, 所有箭头皆为同构. $\square$

推论 10.7.8 (赋值论基本等式) 设 $v$ 是 $K$ 的离散赋值, 则对任何有限扩张 $L|K$ 皆有

$$
\sum_{w|v}e(w|v)f(w|v)=\sum_{w|v}[L_{w}:K_{v}]\leq[L:K];
$$

当 $L|K$ 可分时等式成立. 若 $L|K$ 为有限 Galois 扩张, 则 $e(w\mid v)$, $f(w\mid v)$ 和 $w$ 无关, 此时对任意 $w\mid v$ 皆有

$$
[L:K]=e(w\mid v)f(w\mid v)\cdot|\text{Stab}_{\text{Gal}(L\mid K)}(w)|.
$$

证明 分而治之. 定理 10.7.4 和命题 10.6.6 给出

$$
[L_{w}:K_{v}]=e(\hat{w}|\hat{v})f(\hat{w}|\hat{v})=e(w|v)f(w|v).
$$

<!-- page 413 -->

当 $L|K$ 可分时，由本原元素定理 8.5.4 可直接设 $L=K(u)$，代入定理 10.7.7 并对同构 $\Phi$ 的两边计算维数可得 $\sum_{w|v}[L_{w}:K_{v}]=[L:K]$。断言的等式成立。

我们必须对一般的有限扩张 $L|K$ 建立不等式 $\sum_{w|v}[L_{w}:K_{v}]\leq[L:K]$. 施递归于 $[L:K]$: 对于单扩张 $L=K(u)$, 定理 10.7.7 中的 $\Phi$ 为满同态故 $\sum_{w|v}[L_{w}:K_{v}]\leq[L:K]$. 一般情形下取中间域 $L\supsetneq M\supsetneq K$, 扩张次数的塔性质给出

$$
\begin{aligned}\sum_{w|v}[L_{w}:K_{v}]&=\sum_{u|v}\sum_{w|u}[L_{w}:M_{u}][M_{u}:K_{v}]\\&\leq\sum_{u|v}[L:M][M_{u}:K_{v}]\leq[L:M][M:K]=[L:K].\end{aligned}
$$

对于 Galois 扩张的情形, 应用定理 10.7.5 给予的对称性, 此时 $|\mathrm{Stab}_{\mathrm{Gal}(L|K)}(w)|$ 无非是延拓 $w|v$ 的个数. $\square$

# 10.8 完备域中求根

令 $K$ 为对秩 1 赋值 $v$ 完备的域, 取定代数闭包 $\overline{K}|K$. 回忆定理 10.7.1: $v$ 可唯一地延拓到 $\overline{K}$ 上, 仍记为 $v$. 本节介绍对 $K$ 上多项式求根的若干基本工具; 基于命题 10.4.4, 本节的理论也完全可以用非 Archimedes 绝对值的语言改述.

定义 10.8.1 (Newton 折线) 令 $P=\sum_{k=0}^{n}a_{k}X^{k}\in K[X],P\neq0$. 定义其 Newton 折线 $\mathbf{NP}(P)$ 为

$$
(i,v(a_{i})),\quad i=0,\ldots,n,\quad略去使v(a_{i})=\infty者.
$$

在 $\mathbb{R}^{2}$ 中的下凸包.

换言之, 我们先取这些点在 $\mathbb{R}^{2}$ 中的凸包, 这是一个凸多面体, 而 $\mathbf{NP}(P)$ 是由其中下侧的边 (即: 外法向量下指) 构成之折线; 根据凸性, 其组成线段的斜率从左向右严格递增.

例 10.8.2 取 $K=\mathbb{Q}_{p}$ 连同其 $p$-进赋值 $v=v_{p}$ (例 10.2.1). 取 $P=pX^{4}-pX^{3}+p^{3}X^{2}+X-p$, 下图的阴影部分是上述凸包, 而粗线是 Newton 折线.

<!-- page 414 -->

![](../images/15306e03c1e8920ce1ae710c.png)

折线由斜率为 $-1$ 和 $\frac{1}{3}$ 的两线段构成.

# 定理 10.8.3 符号如上, 则对每个 $s\in\mathbb{R}$,

NP$(P)$ 中存在斜率为 -s 的线段 $\iff\exists\lambda\in\overline{K},P(\lambda)=0\wedge v(\lambda)=s.$
而且斜率 -s 的线段投影在 x 轴上的长度等于 $\overline{K}$ 中满足 $v(\lambda)=s$ 的根数 (计入重数).
证明 不妨假设 $a_{0}a_{n}\neq0.$ 垂直平移 NP$(P)$ 后可进一步假设 $a_{n}=1.$ 列出 P 的根 $\lambda_{1},\ldots,\lambda_{n}\in\overline{K}$ (计入重数), 按赋值递增排列:

$$
\begin{array}{ccc}v(\lambda_{1})=\cdots=v(\lambda_{t_1})&=&v_{1}\quad\textrm{(t_1项)}\\&&\wedge\\v(\lambda_{t_1+1})=\cdots=v(\lambda_{t_1+t_2})&=v_{2}\quad\textrm{(t_2项)}\\&&\wedge\\\vdots&&\vdots&\vdots\end{array}
$$

则 $v(a_{n})=0$，而且对 $0\leq k<n$ 皆有

$$
v(a_{n-k})=v\left(\sum_{1\leq i_1<\cdots<i_k\leq n}\lambda_{i_1}\cdots\lambda_{i_k}\right)\geq\min_{i_1<\cdots<i_k}\{v(\lambda_{i_1})+\cdots+v(\lambda_{i_k})\}.
$$

于是当 $0\leq k\leq t_{1}$ 时 $v(a_{n-k})\geq kv_{1}$; 此外引理 10.2.6 蕴涵 $v(a_{n-t_1})=t_{1}v_{1}$, 因为右式的极小值恰好取在 $(i_{1},\ldots,i_{t_1})=(1,\ldots,t_{1})$. 假如 $t_{1}=n$, 则这表明 $\mathbf{NP}(P)$ 仅由一个斜率 $-v_{1}$ 的线段构成. 若 $t_{1}<n$, 同理知

$$
0\leq k\leq t_{2}\implies v(a_{n-t_1-k})\geq t_{1}v_{1}+kv_{2},\quad v(a_{n-t_1-t_2})=t_{1}v_{1}+t_{2}v_{2}.
$$

准此要领, $\mathbf{NP}(P)$ 从右至左由斜率为 $-v_{1}>-v_{2}>\cdots$ 的线段给出, 其在 $x$ 轴上的投影长依次为 $t_{1},t_{2},\ldots$ 如此等等. $\square$

<!-- page 415 -->

K. Hensel 的引理是分析学思想应用于代数学与数论的范例. 它的形式多样, 这里仅介绍其一.

定理 10.8.4 (Hensel 引理) 设 $K$ 对秩 1 赋值 $v$ 完备, $P\in K^{\circ}[X]$. 若 $x_{0}\in K^{\circ}$ 满足

$$
v(P(x_{0}))>2v(P'(x_{0})),
$$

其中 $P'\in K^{\circ}[X]$ 为 $P$ 的形式导数 (命题 5.6.7), 则存在 $x\in K^{\circ}$ 使得 $P(x)=0$ 并且

$$
v(x-x_{0})\geq v(P(x_{0}))-v(P'(x_{0}))>v(P'(x_{0})).
$$

唯一性成立: 设 $x,x'\in K^{\circ}$ 为 $P$ 的根, 而且 $v(x-x_{0})$ 和 $v(x'-x_{0})$ 皆 $>v(P'(x_{0}))$, 则 $x=x'$.

证明 我们将构造 $K^{\circ}$ 中的序列 $x_{0},x_{1},\ldots$, 使得对所有 $i\geq0$ 皆有

$$
\begin{array}{c}v(P(x_{i+1}))\geq v(P(x_{i}))+\underbrace{v(P(x_{0}))-2v(P'(x_{0}))}_{>0},\\v(P'(x_{i+1}))=v(P'(x_{0})),\end{array}\tag{10.10}
$$

$$
v(x_{i+1}-x_{i})\geq v(P(x_{i}))-v(P'(x_{0})).
$$

给定如上序列, 则 $v(P(x_{i}))$ 递增无上界, 命题 10.2.11 遂给出极限

$$
x:=\lim_{i\to\infty}x_{i}=x_{0}+\sum_{i=0}^{\infty}(x_{i+1}-x_{i})\in K^{\circ},\qquad P(x)=0.
$$

此外 $v(P(x_{i}))\geq v(P(x_{0}))$ 蕴涵 $v(x_{i+1}-x_{i})\geq v(P(x_{0}))-v(P'(x_{0}))$；取极限得到 $v(x-x_{0})\geq\inf_{i\geq0}v(x_{i+1}-x_{i})\geq v(P(x_{0}))-v(P'(x_{0}))$. 所以 $x$ 具备所求之全部性质.
下一步是从 $x_{0}$ 出发, 递归地构造 $(x_{i})_{i\geq0}$.

假设已构造满足 (10.10) 的 $x_{0},\ldots,x_{i}$, 其中 $i\geq0$. 以下说明如何构造 $x_{i+1}$, 思路类似于 Newton 法. 兹引进新变元 $Y$, 置

$$
P(X+Y)=P_{0}(X)+P_{1}(X)Y+P_{2}(X)Y^{2}+\cdots,\quad P_{k}\in K^{\circ}[X].
$$

易见 $P_{0}=P$ 而 $P_{1}=P'$. 条件蕴涵 $P_{1}(x_{i})\neq0$, 故可取 $t:=-P(x_{i})/P'(x_{i})$, 它满足于

$$
v(t)=v(P(x_{i}))-v(P'(x_{i}))=v(P(x_{i}))-v(P'(x_{0})),
$$

$$
2v(t)=v(P(x_{i}))+v(P(x_{i}))-2v(P'(x_{0}))\geq v(P(x_{i}))+v(P(x_{0}))-2v(P'(x_{0}))>0.
$$

<!-- page 416 -->

特别地 $v(t)>0$, 从而 $x_{i+1}:=x_{i}+t\in K^{\circ}$. 于是 $t$ 的选取导致

$$
P(x_{i+1})=P(x_{i}+t)=\sum_{2\leq k\leq\deg P}P_{k}(x_{i})t^{k},
$$

$$
v(P(x_{i+1}))\geq2v(t)\geq v(P(x_{i}))+v(P(x_{0}))-2v(P'(x_{0})),
$$

$$
v(x_{i+1}-x_{i})=v(t)=v(P(x_{i}))-v(P'(x_{0})).
$$

同理, 由系数在 $K^{\circ}$ 上的展式 $P'(X+Y)=P'(X)+P_{1}''(X)Y+\cdots$ 可知

$$
P'(x_{i+1})-P'(x_{i})\in t\cdot K^{\circ},\quad v(P'(x_{i+1})-P'(x_{i}))\geq v(t).
$$

然而 $v(t)\geq v(P(x_{0}))-v(P'(x_{0}))>v(P'(x_{0}))$, 又 $v(P'(x_{i}))=v(P'(x_{0}))$, 引理 10.2.6 即刻给出 $v(P'(x_{i+1}))=v(P'(x_{i}))$. 如是造出满足 (10.10) 的 $x_{0},\ldots,x_{i+1}$.

最后验证唯一性. 观察到 $x\in K^{\circ}$ 和 $v(x-x_{0})>v(P'(x_{0}))$ 蕴涵 $P'(x)-P'(x_{0})\in(x-x_{0})K^{\circ}$ 的赋值大于 $v(P'(x_{0}))$, 于是引理 10.2.6 给出 $v(P'(x))=v(P'(x_{0}))$. 现在考虑 P 的相异根 $x,x'\in K^{\circ}$. 存在 $Q\in K^{\circ}[X]$ 使得 $P(X)=(X-x)(X-x')Q(X)$. 于是

$$
P'(x)=(x-x')Q(x),
$$

$$
v(P'(x))\geq v(x-x')\geq\min\{v(x-x_{0}),v(x'-x_{0})\}.
$$

假若 $v(x-x_{0}),v(x'-x_{0})>v(P'(x_{0}))$，前述观察将导致 $v(P'(x_{0}))\geq\cdots>v(P'(x_{0}))$，矛盾. $\square$

最常见的是 $v(P'(x_{0}))=0$ 的特例如下：置 $\kappa:=K^{\circ}/K^{\circ\circ}$ 为剩余类域，以 $x\mapsto\bar{x}$ 表商同态 $K^{\circ}\twoheadrightarrow\kappa$。任何 $Q\in K^{\circ}[X]$ 在 $\bmod K^{\circ\circ}$ 后可以在 $\bar{x}$ 处取值，记为 $Q(\bar{x})$ 等等。

推论 10.8.5 设 $K$ 对秩 1 赋值 $v$ 完备, $P\in K^{\circ}[X]$. 若 $\bar{x}_{0}\in\kappa$ 满足于 $P(\bar{x}_{0})=0$, $P'(\bar{x}_{0})\neq0$, 则存在唯一的 $x\in K^{\circ}$ 使得

$$
\bar{x}=\bar{x}_{0}\in\kappa,\quad P(x)=0.
$$

证明 任取 $x_{0}\mapsto\bar{x}_{0}$, 条件变为 $v(P(x_{0}))>0$ 而 $v(P'(x_{0}))=0$. 代入定理 10.8.4.

在 $\kappa$ 中解方程比在 $K$ 中容易得多, 下面是一则关键例子. 对任意交换环 $R$ 和整数 $m\neq0$, 定义乘法群 $\mu_{m}(R):=\{x\in R^{\times}:x^{m}=1\}$.

例 10.8.6 (Teichmüller 代表元) 设 $K$ 的剩余类域 $\kappa\simeq\mathbb{F}_{q}$, 其中 $q$ 是素数 $p$ 的幂. 给

<!-- page 417 -->

定非零整数 $m$，我们有群同态

$$
\mu_{m}(K)\longrightarrow\mu_{m}(\kappa)
$$

$$
x\longmapsto x\bmod K^{\circ\circ}.
$$

当 $p\nmid m$ 时上式为同构: 考虑多项式 $P:=X^{m}-1\in K^{\circ}[X]$. 每个 $\bar{x}\in\kappa^{\times}$ 皆满足 $P'(\bar{x})=m\bar{x}^{m-1}\neq0$, 于是推论 10.8.5 表明 $\mu_{m}(K)\to\mu_{m}(\kappa)$. 对特例 $m=q-1$ 得到群同构

$$
\mu_{q-1}(K)\xrightarrow{\sim}\mu_{q-1}(\kappa)=\kappa^{\times}.
$$

对应于 $\bar{x}\in\kappa^{\times}$ 的 $x\in\mu_{q-1}(K)$ 称为 $\bar{x}$ 在 $K$ 中的 Teichmüller 代表元. 方便起见, 再定义 $0$ 的 Teichmüller 代表元为 $0\in K$, 这样就得到乘法幺半群的嵌入 $\kappa\hookrightarrow K^{\circ}$.

定理 10.8.7 (M. Krasner) 设 $K$ 对秩 1 赋值 $v$ 完备. 取定可分闭包 $K^{sep}\subset\overline{K}$ 并设 $x,y\in K^{sep}$. 以 $x=x_{1},\ldots,x_{n}\in K^{sep}$ 表 $x$ 的极小多项式 $P_{x}\in K[X]$ 的所有根 (换言之: $x$ 的所有共轭元). 若

$$
v(x-y)>v(x-x_{i}),\quad i=2,\ldots,n.
$$

则必有 $K(x)\subset K(y)$. 这里我们以推论 10.7.2 将 $\nu$ 延拓到 $K^{sep}$ 上.

证明 策略是证明 $x$ 被所有 $\sigma\in\operatorname{Gal}(K^{\mathrm{sep}}|K(y))$ 固定, 继而从 Galois 对应 (定理 9.2.4) 推出 $x\in K(y)$. 鉴于赋值延拓的唯一性, 对任意 $\sigma$ 如上皆有 $v\circ\sigma=v$, 从而

$$
v(y-\sigma(x))=v(\sigma(y-x))=v(y-x)>v(x-x_{i}),\quad i=2,\ldots,n.
$$

于是乎

$$
v(x-\sigma(x))\geq\min\{v(x-y),v(y-\sigma(x))\}>v(x-x_{i}),\quad i=2,\ldots,n.
$$

因为存在 $1\leq j\leq n$ 使得 $\sigma(x)=x_{j}$; 上述不等式遂导致 $j=1$, $\sigma(x)=x$.

推论 10.8.8 设 $|\cdot|$ 是可分闭域 (或代数闭域) $K$ 上的绝对值, 则相应的完备化 $\hat{K}$ 也是可分闭域 (或代数闭域).

回忆到 $K$ 可分闭意谓它在 $\overline{K}$ 中的可分闭包等于自身, 当 $\operatorname{char}(K)=0$ 时这等价于代数闭.

证明 若 $|\cdot|$ 是 Archimedes 绝对值, 则定理 10.4.11 蕴涵 $\hat{K}=\mathbb{R}$ 或 $\mathbb{C}$; 前一情形将导致 $\mathbb{Q}\subset K\subset\mathbb{R}$, 不可能代数闭. 因此以下可假定 $|\cdot|$ 非 Archimedes, 对应于 $K$ 的一个秩 1 赋值. 对于可分闭域情形, 设 $x\in\hat{K}^{sep}$, 由于 $K$ 在 $\hat{K}$ 中稠密, 可取首一的 $P\in K[X]$ 使其系数足够接近 $P_{x}$, 于是 $|P(x)|=|P(x)-P_{x}(x)|$ 亦可取到任意小. 考察

<!-- page 418 -->

多项式的判别式 (例 5.8.6) 知 $P$ 和 $P_{x}$ 一样无重根, 故 $P$ 分裂成一次因子, 并且存在根 $y\in K$ 使得 $|y-x|$ 充分小. 从定理 10.8.7 立得 $\hat{K}(x)\subset\hat{K}(y)=\hat{K}$.

对于代数闭域情形, 无妨设 $\operatorname{char}(K)=p>0$. 设 $x\in\hat{K}$, 其在 $\hat{K}$ 上的极小多项式写作 $P_{x}(X)=P_{x}^{b}(X^{p^m})$ 之形, 其中 $P_{x}^{b}$ 无重根. 因此 $y:=x^{p^m}\in\hat{K}^{\mathrm{sep}}$; 由上一步知 $\hat{K}^{\mathrm{sep}}=\hat{K}$, 故可取 $K$ 中点列 $y_{1},y_{2},\ldots$ 使得 $|y_{k}-y|\to0$. 易见 $\left|y_{k}^{p^{-m}}-y^{p^{-m}}\right|\to0$, 于是 $x=y^{p^{-m}}\in\hat{K}$. 明所欲证. $\square$

# 10.9 Witt 向量

本节取定素数 $p$.

我们先回忆 $p$-进整数环 $\mathbb{Z}_{p}$ 的结构. 由于 $\mathbb{Z}_{p}/p\mathbb{Z}_{p}$ 可等同于 $\mathbb{F}_{p}$, 可选定某一映射 $\tau:\mathbb{F}_{p}\to\mathbb{Z}_{p}$ 使得 $\tau(x)\equiv x\pmod{p\mathbb{Z}_{p}}$, 称 $\tau(x)$ 为 $x$ 的一个提升. 设 $\tilde{x}\in\mathbb{Z}_{p}$, 记它在 $\mathbb{F}_{p}$ 中的像为 $x$, 则存在 $\tilde{x}_{1}\in\mathbb{Z}_{p}$ 使得 $\tilde{x}=\tau(x)+p\tilde{x}_{1}$; 因 $p$ 非零因子, $\tilde{x}_{1}$ 唯一. 重复操作可得 $\tilde{x}_{1}=\tau(x_{1})+p\tilde{x}_{2}$ 等等, 于是得到 $\mathbb{F}_{p}$ 中唯一确定的序列 $x_{0},x_{1},\ldots$, 使得 $n\geq0$ 时

$$
\tilde{x}=\tau(x_{0})+\tau(x_{1})p+\cdots+\tau(x_{n})p^{n}+\tilde{x}_{n+1}p^{n+1},\quad\tilde{x}_{n+1}\in\mathbb{Z}_{p}.
$$

无穷级数 $\sum_{n=0}^{\infty}\tau(x_{n})p^{n}$ 在 $\mathbb{Z}_{p}$ 中收敛到 $\tilde{x}$. 反之, 根据命题 10.2.11, 任意数列 $(x_{n}\in\mathbb{F}_{p})_{n\geq0}$ 确定了 $\tilde{x}:=\sum_{n=0}^{\infty}\tau(x_{n})p^{n}\in\mathbb{Z}_{p}$. 综上得出集合的双射

$$
\prod_{n\geq0}\mathbb{F}_{p}\xrightarrow{1:1}\mathbb{Z}_{p}
$$

$$
(x_{n})_{n\geq0}\longmapsto\sum_{n=0}^{\infty}\tau(x_{n})p^{n}.
$$

这般描述简则简矣, 问题在于

◇ 双射与提升 $x\mapsto\tau(x)$ 的选取有关, 对之是否有一个典范的, 方便的取法?

◇ $\mathbb{Z}_{p}$ 的环结构如何体现在 $\prod_{n\geq0}\mathbb{F}_{p}$ 上？

对于第一个问题, 例 10.8.6 给出了一个标准的 $\tau:\mathbb{F}_{p}\to\mathbb{Z}_{p}$, 它同时还是乘法幺半群的同态. 要完满解答第二个问题, 我们宜将视野放广.

定义 10.9.1 设 $\kappa$ 为交换 $\mathbb{F}_{p}$-代数. 若 $\mathrm{Fr}_{p}:x\mapsto x^{p}$ 是 $\kappa$ 的自同构, 则称 $\kappa$ 为完全的.

这是域的情形的自然延伸, 见定理 8.4.15. 定义 9.3.3 也涉及了类似的映射.

定义 10.9.2 设 $A$ 为交换环, 并给定理想降链 $\mathfrak{a}_{1}\supset\mathfrak{a}_{2}\supset\cdots$ 使得

◇ 相应的拓扑使 $A$ 成为完备 Hausdorff 拓扑环 (见注记 5.5.5), 亦即 $A\toq\varprojlim_{n}A/\mathfrak{a}_{n}$;

◇ 对每个 $n,m$ 皆有 $\mathfrak{a}_{n}\mathfrak{a}_{m}\subset\mathfrak{a}_{n+m}$;

◇ $p\in\mathfrak{a}_{1}$ 并且剩余环 $\kappa:=A/\mathfrak{a}_{1}$ 是完全的.

<!-- page 419 -->

我们称 $A$ 对这些资料构成 $p$-环. 如进一步要求 $p$ 在 $A$ 中非零因子, 而且 $\mathfrak{a}_{n}=p^{n}A$, 则称 $A$ 为严格 $p$-环.

例如 $\mathbb{Z}_{p}$ 是严格 $p$-环, 而 $\mathbb{F}_{p}$-代数 $\mathbb{F}_{p}[t]$ 对 $\mathfrak{a}_{n}:=(t^{n})$ 构成 $p$-环, 但显然不严格.

引理 10.9.3 设交换环 $A$ 具有理想降链 $\mathfrak{a}_{1}\supset\mathfrak{a}_{2}\supset\cdots$ 使得 $\mathfrak{a}_{n}\mathfrak{a}_{m}\subset\mathfrak{a}_{n+m}$ 而 $p\in\mathfrak{a}_{1}$, 则对任意 $a,b\in A$ 皆有

$$
a\equiv b\pmod{\mathfrak{a}_{m}}\implies a^{p^n}\equiv b^{p^n}\pmod{\mathfrak{a}_{m+n}}.
$$

此结果可谓是本节一切论证的枢纽, 实用中常取 $a_{n}=p^{n}A$ 的情形.

证明 易化约到 $n=1$ 的情形. 其次置 $P(X,Y):=\frac{X^{p}-Y^{p}}{X-Y}\in\mathbb{Z}[X,Y]$, 条件蕴涵 $P(a,b)\equiv P(a,a)\equiv pa^{p-1}\pmod{\mathfrak{a}_{m}}$, 于是 $a^{p}-b^{p}=(a-b)P(a,b)$ 属于 $\mathfrak{a}_{m}(pA+\mathfrak{a}_{m})\subset\mathfrak{a}_{m+1}$. 证毕. $\square$

命题 10.9.4 设 $A$ 为 $p$-环, $\kappa:=A/\mathfrak{a}_{1}$, 则存在唯一的映射 $\tau:\kappa\to A$ 使得

◇ $\tau(x)$ 在 $\kappa$ 中的像为 $x$;

◇ $\tau$ 满足乘性: $\tau(1)=1$, $\tau(xy)=\tau(x)\tau(y)$.

称 $\tau$ 为 Teichmüller 提升. 若 $A$ 是 $\mathbb{F}_{p}$-代数, 则 $\tau$ 也满足加性 $\tau(x+y)=\tau(x)+\tau(y)$.

证明 由于 $\kappa$ 是完全的, 对 $x\in\kappa$ 和任意 $n\geq0$ 存在唯一的 $p^{n}$-次根 $x^{p-n}\in\kappa$, 对之任取 $A$ 中原像 $[x^{p-n}]$. 我们希望定义

$$
\tau(x):=\lim_{n\to\infty}\left[x^{p^{-n}}\right]^{p^n}.
$$

当 $n\geq m$ 时 $\left[x^{p^{-n}}\right]^{p^{n-m}}$ 是 $x^{p^{-m}}$ 的一个原像, 不妨就记作 $\left[x^{p^{-m}}\right]$. 引理 10.9.3 蕴涵 $\left[x^{p^{-n}}\right]^{p^n}=\left[x^{p^{-m}}\right]^{p^m}$ 在 $A/\mathfrak{a}_{m+1}$ 中的像仅依赖于 $x^{p^{-m}}\in\kappa$

因为 $A$ 完备，这说明定义 $\tau$ 的极限确实存在，而且仅和 $x$ 有关。显然 $\tau(x)\equiv x$ $(\text{mod } \mathfrak{a}_{1})$.

性质 $(xy)^{p-n}=x^{p-n}y^{p-n}$ 蕴涵 $\tau$ 的乘性, 而且任意乘性提升 $\tau':\kappa\to A$ 都满足 $\tau'(x^{p-n})^{p-n}=\tau'(x)$, 在先前论证中取 $[\cdots]=\tau'(\cdots)$ 便导出唯一性 $\tau=\tau'$. 最后, 当 $A$ 是 $\mathbb{F}_{p}$-代数时, 以上构造和 $A$ 中公式 $\tilde{x}^{p}+\tilde{y}^{p}=(\tilde{x}+\tilde{y})^{p}$ 确保 $\tau$ 的加性. $\square$

令 $A$ 为严格 $p$-环, $\kappa:=A/pA$. 现在可以照搬本节开头处理 $\mathbb{Z}_{p}$ 的方法, 得到典范

<!-- page 420 -->

的集合双射

$$
\prod_{n\geq0}\kappa\xrightarrow{1:1}A\qquad(10.11)(x_{n})_{n\geq0}\longmapsto\sum_{n=0}^{\infty}\tau(x_{n}^{p-n})p^{n}.
$$

环 $A$ 的零元和幺元显然对应于 $(0,0,\ldots)$ 和 $(1,0,\ldots)$. 注意到当 $\kappa=\mathbb{F}_{p}$ 时恒有 $x^{p^{-n}}=x$. 取 $x^{p^{-n}}$ 的妙用将在后续证明中体现.

我们欲探讨 $A$ 的环结构如何拉回到 $\prod_{n\geq0}\kappa$ 上, 相应的环将另外记为 $W(\kappa)$, 以区别于直积. 兹以加法为例, 置

$$
\sum_{n\geq0}\tau\left(S_{n}(x_{0},\ldots,y_{0},\ldots)^{p^{-n}}\right)p^{n}=\sum_{n\geq0}\tau(x_{n}^{p^{-n}})p^{n}+\sum_{n\geq0}\tau(y_{n}^{p^{-n}})p^{n},
$$

如何描述 $S_{n}$？首先对上述等式两边同模 $pA$，可知 $S_{0}=x_{0}+y_{0}\in\kappa$。为了描述 $S_{1}$，必须考察

$$
\tau(x_{0}+y_{0})+\tau(S_{1}^{p^{-1}})p\equiv\tau(x_{0})+\tau(y_{0})+\left(\tau(x_{1}^{p^{-1}})+\tau(y_{1}^{p^{-1}})\right)p\pmod{p^{2}A}.
$$

如何确定 $\tau(x_{0})+\tau(y_{0})-\tau(x_{0}+y_{0})\mod{p}^{2}A$? 诀窍在于回忆命题 10.9.4 之证明

$$
\tau(z)\equiv\left[z^{p^{-n}}\right]^{p^n}\pmod{p^{n+1}A},\quad z\in\kappa,\tag{10.12}
$$

其中 $[\cdots]$ 是任意原像. 引理 10.9.3 给出 $[x^{1/p}+y^{1/p}]^{p}\equiv([x^{1/p}]+[y^{1/p}])^{p}\pmod{p^{2}A}.$
因为 $p\in A$ 非零因子, 从模 $p^{2}A$ 的同余式得出

$$
\begin{aligned}S_{1}^{p-1}&=x_{1}^{1/p}+y_{1}^{1/p}+\frac{1}{p}\left(\left[x_{0}^{1/p}\right]^{p}+\left[y_{0}^{1/p}\right]^{p}-\left[x_{0}^{1/p}+y_{0}^{1/p}\right]^{p}\right)\bmod pA\\&=x_{1}^{1/p}+y_{1}^{1/p}-\sum_{0<k<p}\frac{1}{p}\binom{p}{k}\left[x_{0}^{1/p}\right]^{k}\left[y_{0}^{1/p}\right]^{p-k}\bmod pA.\end{aligned}
$$

对两边应用 $z\mapsto z^{p}$ 和 $[z^{1/p}]^{p}\equiv z\pmod{pA}$ 可得

$$
S_{1}=x_{1}+y_{1}-\sum_{0<k<p}\frac{1}{p}\binom{p}{k}x_{0}^{k}y_{0}^{p-k}.
$$

高阶项 $S_{2},S_{3},\ldots$ 的面貌比较复杂, 但算法是明确的. 由此不难察觉

◇环 $A$ 的加法和乘法反映在 $W(\kappa)$ 上, 由一族多项式 $S_{n}$, $P_{n}$ 按分量给出;

◇ 这族多项式的形式和 $A$ 或 $\kappa$ 无关，并且可以按递归方式写作整系数多项式.

这就提示了严格 $p$-环的结构应该具备某种泛性。E. Witt 的工作 [48] 出色地解决了这些问题。然而为了构造 $S_{n},P_{n}$, 我们势必要考虑分量 $x_{i}$ 取值在一般交换环 $R$ 中的情形,

<!-- page 421 -->

并探讨相对应的 Witt 环 W(R); 这般迂回不仅必要, 而且正是 Witt 工作的精华所在.

以下将借鉴 [18, §1] 的处理方式, 差别在于该文一次涵摄了所有的素数 $p$, 获得的环称为大 Witt 环.

定义 10.9.5 设 $R$ 为交换环, 定义 $\mathrm{W}(R):=\prod_{i\geq0}R$, 并对每个 $n\geq0$ 定义映射

$$
w_{n}:\mathrm{W}(R)\longrightarrow R
$$

$$
x=(x_{j})_{j\geq0}\longmapsto w_{n}(x_{0},\ldots,x_{n})=\sum_{i=0}^{n}x_{i}^{p^{n-i}}p^{i}.
$$

进一步定义 $w:W(R)\to\prod_{n\geq0}R$ 为 $w(x):=(w_{0}(x),w_{1}(x),w_{2}(x),\ldots)$.

传统上称 $w_{n}(x)$ 为 $x$ 的第 $n$ 个幻影分量 (德文: die Geisterkomponente), 因为在我们的原始问题中 $R=\kappa$ 总是 $\mathbb{F}_{p}$-代数, 这时 $w_{n}(x)$ 坍缩为 $x_{0}^{p^n}$, 然而解开 $W(\kappa)$ 秘密的钥匙正是剩下的 “幻影”. 此外尚有几点观察:

◇ 对于任意的交换环同态 $\phi:R\to S$，相应地有映射 $\mathrm{W}(\phi):\mathrm{W}(R)\to\mathrm{W}(S)$，它映 $(x_{i})_{i}$ 为 $(\phi(x_{i}))_{i}$.

◇ 映射 $w$ 的值域 $\prod_{i\geq0}R$ 具有直积的环结构 (定义 5.5.1), 亦即逐分量地进行环运算.

◇ 称 $R$ 是 $p$-无挠的, 如果 $pr=0\iff r=0$ 对所有 $r\in R$ 恒成立. 在 $p$-无挠的条件下, 从 $w_{0},\ldots,w_{n}$ 可以逐步反解 $x_{0},\ldots,x_{n}$, 故此时 $w$ 是单射.

下面的任务是赋予 $W(R)$ 自然的环结构; 由于 Witt 环 $W(R)$ 作为集合等于 $R\times R\times\cdots$, 前人称 $W(R)$ 的元素为 Witt 向量. 我们需要一个方便的引理.

引理 10.9.6 (B. Dwork) 假定存在环同态 $\phi_{p}:R\to R$ 使得 $\phi_{p}(r)\equiv r^{p}\pmod{pR}$, 则 $w$ 的像等于

$$
\left\{(r_{n})_{n\geq0}\in\prod_{n\geq0}R:\quad\forall n\geq1,\ r_{n}\equiv\phi_{p}(r_{n-1})\pmod{p^{n}R}\right\}.
$$

证明 由于 $\phi_{p}$ 是环同态, 当 $n\geq1$ 时根据引理 10.9.3 得到

$$
\phi_{p}(w_{n-1}(x))=\sum_{i<n}\phi_{p}(x_{i})^{p^{n-1-i}}p^{i}\equiv\sum_{i<n}x_{i}^{p^{n-i}}p^{i}\pmod{p^{n}R}.
$$

故确有 $w_{n}(x)\equiv\phi_{p}(w_{n-1}(x))\pmod{p^{n}R}$. 反之给定一列 $r_{0},r_{1},\ldots\in R$ 满足于 $r_{n}\equiv\phi_{p}(r_{n-1})\pmod{p^{n}R}$, 我们递归地构作 $x_{0}:=r_{0},\ldots,x_{n-1}\in R$ 并假设 $i<n\implies w_{i}((x_{0},\ldots,x_{i}))=r_{i}$, 那么前段论证给出

$$
r_{n}-\sum_{i<n}x_{i}^{p^{n-i}}p^{i}\equiv r_{n}-\phi_{p}(w_{n-1}(x))\equiv0\pmod{p^{n}R},
$$

<!-- page 422 -->

故存在 $x_{n}\in R$ 使得 $r_{n}=\sum_{i<n}x_{i}^{p^{n-i}}p^{i}+x_{n}p^{n}$, 亦即 $r_{n}=w_{n}(x_{0},\ldots,x_{n})$.

于是在引理的条件下立见 $\operatorname{im}(w)$ 为 $\prod_{i\geq0}R$ 的子环.

定理 10.9.7 在 $W(R)$ 上存在唯一的交换环结构使得 $w:W(R)\to\prod_{n\geq0}R$ 对所有 $R$ 都是环同态, 并使 $(0,0,\ldots)$ 为零元, $(1,0,\ldots)$ 为幺元. 进一步,

◇ 对每个环同态 $\phi:R\to S$ 下图皆交换

$$
\begin{array}{ccc}\mathrm{W}(R)&\xrightarrow{\mathrm{W}(\phi)}&\mathrm{W}(S)\\\downarrow&&\downarrow^{w}\\\prod_{n\geq0}R&\xrightarrow[\prod_n\phi]{\prod_{n\geq0}S}&\end{array}
$$

◇存在唯一确定的多项式族 $S_{n}\in\mathbb{Z}[X_{0},\ldots,Y_{0},\ldots],P_{n}\in\mathbb{Z}[X_{0},\ldots,Y_{0},\ldots]$ 和 $M_{n}\in\mathbb{Z}[X_{0},\ldots,X_{n}]$ 使得 $W(R)$ 的环结构由

$$
(x_{n})_{n\geq0}+(y_{n})_{n\geq0}=(S_{n}(x_{0},\ldots,x_{n},y_{0},\ldots,y_{n}))_{n\geq0},
$$

所确定.

因此 $W(\cdot)$ 给出从交换环范畴 CRing 到自身的函子.

证明 给定 $(x_{i})_{i},(y_{i})_{i}\in W(R)$，为了定义其间自然的（即对 $R$ 具函子性）群运算，我们先取 $x_{i}:=X_{i}$，$y_{i}:=Y_{i}$ 为自由变元，而 $R:=\mathbb{Z}[X_{0},\ldots,Y_{0},\ldots]$。根据多项式环的泛性质，存在自同态 $\phi_{p}:R\to R$ 使得

$$
\phi_{p}(X_{n})=X_{n}^{p},\quad\phi_{p}(Y_{n})=Y_{n}^{p},
$$

配合 Fermat 小定理 (注记 9.3.2) 可知 $\forall r\phi_{p}(r)=r^{p}\pmod{pR}$. 引理 10.9.6 确保环 $\prod_{n\geq0}R$ 的元素

$$
w(x)+w(y),\quad w(x)w(y),\quad-w(x)
$$

仍落在 $\operatorname{im}(w)$ 中. 因 $R$ 为 $p$-无挠, 它们对 $w$ 的原像皆唯一, 分别记为 $(S_{i})_{i},(P_{i})_{i},(M_{i})_{i}$ (处理 $M_{i}$ 时改用环 $\mathbb{Z}[X_{0},X_{1},\ldots]$); 又由引理的证明可知 $S_{i},P_{i},M_{i}$ 仅涉及变元 $X_{0},\ldots,X_{i}$ 和 $Y_{0},\ldots,Y_{i}$. 我们断言对一般的 $R$, 这些整系数多项式使 $\operatorname{W}(R)$ 成交

<!-- page 423 -->

换环:

$$
(x_{i})_{i}+(y_{i})_{i}=(S_{i}(x,y))_{i},\quad(x_{i})_{i}(y_{i})_{i}=(P_{i}(x,y))_{i},\quad-(x_{i})_{i}=(M_{i}(x))_{i},
$$

$$
0_{\mathrm{W}(R)}=(0,0,\ldots),\quad1_{\mathrm{W}(R)}=(1,0,\ldots).
$$

兹举加法为例，利用从 $\mathbb{Z}[X_{0},\ldots,Y_{0},\ldots]$ 到 $R$ 的同态 $\begin{matrix}X_{i}\mapsto x_{i}\\Y_{i}\mapsto y_{i}\end{matrix}$，以上对自由变元的定义说明图表

![](../images/4c3c7cdc26c85f94771dbbe1.png)

交换. 当 $R$ 为 $p$-无挠时 $w$ 为单射, 而且 $w(0_{W(R)})=(0,\ldots,0)$ 故交换律, 结合律和零元等性质继承自 $\prod_{i\geq0}R$. 对于一般的 $R$, 取定一族生成元 $\mathcal{X}\subset R$ 并构作多项式环 $R':=\mathbb{Z}[\mathcal{X}]$; 相应地有满射 $R'\to R$ 和 $W(R')\to W(R)$. 由于 $R'$ 为 $p$-无挠, $W(R)$ 的环论公理仍可化约到 $W(R')$ 上检验.

同理可证对任意环同态 $\phi:R\to S$ , 映射 $W(\phi):W(R)\to W(S)$ 是环同态. 这套论证也表明了所求环结构的唯一性. $\square$

由于 $S_{n}$, $P_{n}$ 和 $M_{n}$ 只涉及变元 $X_{0},\ldots,X_{n}$ 和 $Y_{0},\ldots,Y_{n}$, 可定义截断的 Witt 环

$$
W_{n}(R):=\{(x_{0},\ldots,x_{n-1}):x_{i}\in R\}.
$$

它依然具备映射 $w_{i}:\mathrm{W}_{n}(R)\to R$ ($0\leq i<n$)，并且有自然的环同态 $\mathrm{W}(\cdot)\to\mathrm{W}_{n}(\cdot)$ 和 $\mathrm{W}_{n+1}(\cdot)\to\mathrm{W}_{n}(\cdot)$（即“截断”）等等. 请读者验证环 $\mathrm{W}_{1}(R)$ 实际就是 $R$.

Witt 环上还有如下几种简单然而极重要的运算.

1. 移位 (德文: die Verschiebung) $V:\mathrm{W}(R)\to\mathrm{W}(R)$, 映 $(x_{0},x_{1},\ldots)$ 为 $(0,x_{0},x_{1},\ldots)$. 显然 $V$ 满足函子性: 对于任意环同态 $\phi:R\to S$ 皆有 $V\circ\mathrm{W}(\phi)=\mathrm{W}(\phi)\circ V$. 下面说明 $V$ 实则是加法群的同态: 易见下图交换

![](../images/1964a414a034c49de58f0ab8.png)

显然 $V^{w}$ 是加法群的同态; 当 $R$ 为 $p$-无挠时 $w$ 为单同态, 故 $V$ 亦满足加性; 对于一般的 $R$ 可按定理 10.9.7 的证明处理.

2. Frobenius 同态 $F:\mathrm{W}(R)\to\mathrm{W}(R)$. 它被刻画对 $R$ 具函子性并使下图交换的一

<!-- page 424 -->

族同态

![](../images/846ff3a9ec7fb572f9380439.png)

其验证同于定理 10.9.7 的证明: 我们先考虑以自由变元为分量的元素 $(X_{i})_{i\geq0}\in\mathrm{W}(\mathbb{Z}[X_{0},\ldots])$, 并注意到环 $\mathbb{Z}[X_{0},\ldots]$ 带有自同态 $\phi_{p}:X_{i}\mapsto X_{i}^{p}$ 满足 $\phi_{p}(x)\equiv x^{p}$ $(\bmod p)$. 应用引理 10.9.6 以说明 $F^{w}(w(X_{0},X_{1},\ldots))\in\mathrm{im}(w)$, 其唯一的原像记为 $(F_{i}(X_{0},X_{1},\ldots))_{i\geq0}\in\mathrm{W}(\mathbb{Z}[X_{0},\ldots])$. 这就为任意环 $R$ 定义了 $F(x_{0},x_{1},\ldots)=(F_{i}(x_{0},x_{1},\ldots))_{i\geq0}$. 要证明 $F$ 为环同态, 只须注意到 $F^{w}$ 也是环同态, 并重复定理 10.9.7 证明的技巧. 同理可证函子性.

3. Teichmüller 提升 $\tau:R\to\mathrm{W}(R)$, 它映 $x$ 为 $(x,0,0,\ldots)$. 此映射显然也对 $R$ 满足函子性, 并且有交换图表

![](../images/072b00839e19986627c326ec.png)

显然 $\tau^{w}$ 是乘法幺半群的同态, 运用上述论证化约到 $p$-无挠情形, 可知 $\tau$ 亦满足乘性 $\tau(xy)=\tau(x)\tau(y)$, 而且 $\tau(1)=(1,0,\ldots)=1_{W(R)}$.

此外 $\ker[W(\cdot)\twoheadrightarrow W_{n}(\cdot)]=\operatorname{im}(V^{n})$，特别地 $\operatorname{im}(V^{n})$ 是理想；而且映射 $V$ 同样可以定义在截断版本 $W_{n}(\cdot)$ 上，给出加法群的短正合列

$$
\begin{array}{l}0\xrightarrow{\quad}W_{n}(\cdot)\xrightarrow{\quad V^{r}}W_{n+r}(\cdot)\xrightarrow{\quad(\text{截断})^{n}}W_{r}(\cdot)\xrightarrow{\quad}0\\ (x_{0},\ldots,x_{n-1})\longmapsto(0,\ldots,0,x_{0},\ldots,x_{n-1})\\ (y_{0},\ldots,y_{n+r-1})\longmapsto(y_{0},\ldots,y_{r-1})\end{array}\tag{10.13}
$$

综之，无论 $W(R)$，$W_{n}(R)$ 还是它们之间的同态和运算 $V$，$F$ 等，对环 $R$ 都具函子性。如只看 $W(R)$，$W_{n}(R)$ 的加法群结构，则我们造出的实则是一族定义 4.11.3 下的群函子，连同其间的态射 $W(\cdot)\to W_{n}(\cdot)$ 和 $V$，$F$ 等等。这点对于算术代数几何中的应用至关重要，它们是 Dieudonné 模理论的起点。

引理 10.9.8 记 $(x_{i})_{i\geq0}\in W(R)$ 在 $F$ 下的像为 $(F(x)_{i})_{i\geq0}$，则对每个 $n$ 都有 $F(x)_{n}\equiv x_{n}^{p}\pmod{pR}$.

证明 处理 $x_{i}=X_{i}$ 是自由变元而 $R=\mathbb{Z}[X_{0},\ldots]$ 的情形即可. 定义 $F_{n}\in\mathbb{Z}[X_{0},\ldots]$

<!-- page 425 -->

的条件是当 $n\geq0$ 时 $w_{n}(F_{0},F_{1},\ldots)=w_{n+1}(X_{0},X_{1},\ldots)$, 亦即

$$
\sum_{i=0}^{n}F_{i}^{p^{n-i}}p^{i}=\sum_{i=0}^{n+1}X_{i}^{p^{n+1-i}}p^{i}.
$$

当 $n=0$ 时这表明 $F_{0}=X_{0}^{p}+pX_{1}\equiv X_{0}^{p}$ (mod $pR$). 今假设 $i<n\implies F_{i}\equiv X_{i}^{p}$ (mod $pR$), 上式变为

$$
F_{n}p^{n}=X_{0}p^{n+1}+X_{n}^{p}p^{n}+\sum_{i<n}\left(X_{i}^{p^{n+1-i}}-F_{i}^{p^{n-i}}\right)p^{i}.
$$

引理 10.9.3 及递归假设蕴涵 $i<n\implies F_{i}^{p^{n-i}}\equiv X_{i}^{p^{n+1-i}}\pmod{p^{n+1-i}}$, 故

$$
F_{n}p^{n}\equiv X_{n}^{p}p^{n}\pmod{p^{n+1}R}.
$$

由于 $R$ 是 $p$-无挠的, 因之有 $F_{n}\equiv X_{n}^{p}\pmod{pR}$. 证毕.

命题10.9.9 对任意交换环R，上述映射满足关系式

$$
FV(x)=px,
$$

$$
V(F(x)y)=xV(y);
$$

当 $R$ 是 $\mathbb{F}_{p}$-代数时, 进一步有

$$
F((x_{i})_{i\geq0})=(x_{i}^{p})_{i\geq0},
$$

$$
FV(x)=VF(x)=px.
$$

证明 对于前两条等式, 只消在 $\prod_{n\geq0}R$ 中对 $F^{w}$ 和 $V^{w}$ 验证相应的关系. 当 $R$ 是 $\mathbb{F}_{p^-}$ 代数时, 引理 10.9.8 蕴涵 $F(x_{0},x_{1},\ldots)=(x_{0}^{p},x_{1}^{p},\ldots)$; 此时当然有 $VF(x)=FV(x)=(0,x_{0}^{p},x_{1}^{p},\ldots)$, 证毕. $\square$

等式 $FV=p$ 导致 $F(\operatorname{im}(V^{n+1}))=p\operatorname{im}(V^{n})$, 所以 $F$ 诱导出截断 Witt 环的同态 $W_{n+1}(R)\xrightarrow{F}W_{n}(R)$. 综之, 我们有三道自然映射:

$$
W_{n}(R)\xleftarrow[\text{截断}]{F}W_{n+1}(R),\quad n\in\mathbb{Z}_{\geq1}.
$$

对于完全 $\mathbb{F}_{p}$-代数, $W(\cdot)$ 和 $W_{n}(\cdot)$ 的结构更为清晰.

引理 10.9.10 设 $\kappa$ 为完全 $\mathbb{F}_{p}$-代数，则 $W(\kappa)$ 成为严格 $p$-环，并具有一族自然同构

<!-- page 426 -->

$\mathrm{W}(\kappa)/p^{n}\mathrm{W}(\kappa)\rightsquigarrow\mathrm{W}_{n}(\kappa)$, 其中 $n\geq1$. 特别地, 我们有自然同构 $\mathrm{W}(\kappa)/p\mathrm{W}(\kappa)\rightsquigarrow\kappa$.

证明 由于 $\kappa$ 是完全 $\mathbb{F}_{p}$-代数, 命题 10.9.9 给出 $VF=p=FV$ 及 $F\mathrm{W}(\kappa)=\mathrm{W}(\kappa)$, 故

$$
p^{n}\mathrm{W}(\kappa)=V^{n}F^{n}\mathrm{W}(\kappa)=V^{n}\mathrm{W}(\kappa)=\ker[\mathrm{W}(\kappa)\to\mathrm{W}_{n}(\kappa)],
$$

因之 $\mathrm{W}(\kappa)/p^{n}\mathrm{W}(\kappa)\xrightarrow{\sim}\mathrm{W}_{n}(\kappa)$，特别地 $\mathrm{W}(\kappa)/p\mathrm{W}(\kappa)\xrightarrow{\sim}\kappa$。此外易见下图交换

$$
\begin{array}{ccc}\mathrm{W}(\kappa)/p^{n+1}\mathrm{W}(\kappa)&\longrightarrow&\mathrm{W}_{n+1}(\kappa)\\\Big\downarrow&&\Big\downarrow\\\mathrm{W}(\kappa)/p^{n}\mathrm{W}(\kappa)&\longrightarrow&\mathrm{W}_{n}(\kappa)\end{array}
$$

而 $\mathrm{W}(\kappa)$ 按构造可等同于 $\varprojlim_{n}\mathrm{W}_{n}(\kappa)$. 综之, $\mathrm{W}(\kappa)$ 对注记 5.5.5 所谓 $p\mathrm{W}(\kappa)$-进拓扑是完备 Hausdorff 环. 只须再说明 $\mathrm{W}(\kappa)$ 为 $p$-无挠的, 这是由于 $p(x_{0},\ldots)=FV(x_{0},\ldots)=(0,x_{0}^{p},x_{1}^{p},\ldots)$, 而因为 $\kappa$ 是完全 $\mathbb{F}_{p}$-代数, $p(x_{0},\ldots)=0\iff\forall i x_{i}=0$. $\square$

现在可以轻松处理本节开头所设置的问题。以下置 $p$-Perf 为完全 $\mathbb{F}_{p}$-代数所成范畴，$p$-Strict 为严格 $p$-环所成范畴，态射皆取为环同态。取剩余类环 $A\mapsto\kappa:=A/pA$ 给出函子 $r:p$-Strict $\to p$-Perf。

定理 10.9.11 函子 $\kappa\mapsto W(\kappa)$ 和 $r$ 给出互为拟逆的范畴等价 $p$-Perf $\xleftarrow[r]{W(\cdot)}p$-Strict .

证明 引理 10.9.10 阐明当 $W(\cdot)$ 确实给出函子 $p$-Perf $\to p$-Strict，而且 $r\circ W\simeq\text{id}$. 剩下的是给出函子的同构 $W\circ r\simeq\text{id}$. 为此我们重拾本节伊始的讨论：$A$ 为严格 $p$-环，$\kappa:=r(A)$ 为其剩余类环，$\tau:\kappa\to A$ 为 Teichmüller 提升. 所求的自然同构取作

$$
W(\kappa)\longrightarrow A
$$

$$
(x_{n})_{n\geq0}\longmapsto\sum_{n\geq0}\tau(x_{n}^{p^{-n}})p^{n}.
$$

在关于 (10.11) 的讨论中已知这是双射. 由于 $(1,0,\ldots)\mapsto1\in A$，而且 $A\rightsquigarrow\varprojlim A/p^{n+1}A$，只消对每个 $n\geq0$ 证明合成映射 $\mathrm{W}(\kappa)\to A\to A/p^{n+1}A$ 保持加法和乘法即足. 以下只处理加法，乘法情形准此可知. 由 (10.12) 推得 $\tau(x_{i}^{p-i})\equiv\tau(x_{i}^{p-n})^{p^{n-i}}$ ($\mathrm{mod}$ $p^{n-i+1}A$)，其中 $0\leq i\leq n$；继而

$$
\tau\left(x_{i}^{p^{-i}}\right)p^{i}\equiv\tau\left(x_{i}^{p^{-n}}\right)^{p^{n-i}}p^{i}\pmod{p^{n+1}A}.
$$

<!-- page 427 -->

同法处置 $y_{i}$. 证明目标是等同 $(S_{i}(x_{0},\ldots,y_{0},\ldots))_{i\geq0}$ 在 $A/p^{n+1}A$ 中的像和

$$
\sum_{i=0}^{n}\tau\left(x_{i}^{p-n}\right)^{p^{n-i}}p^{i}+\sum_{i=0}^{n}\tau\left(y_{i}^{p-n}\right)^{p^{n-i}}p^{i}\mod{p}^{n+1}A.\tag{10.14}
$$

从 $W(A)$ 环结构的刻画可见

$$
\sum_{i=0}^{n}S_{i}\left(\tau(x_{0}^{p^{-n}}),\ldots\right)^{p^{n-i}}p^{i}=\sum_{i=0}^{n}\tau\left(x_{i}^{p^{-n}}\right)^{p^{n-i}}p^{i}+\sum_{i=0}^{n}\tau\left(x_{i}^{p^{-n}}\right)^{p^{n-i}}p^{i}.
$$

暂以$[\cdots]$记$\kappa$中元素在$A$中的任意原像, 应用引理 10.9.3 导出

$$
\sum_{i=0}^{n}\left[S_{i}(x_{0}^{p^{-n}},\ldots,y_{0}^{p^{-n}},\ldots)\right]^{p^{n-i}}p^{i}\equiv(10.14)\pmod{p^{n+1}A};
$$

原像 $[\cdots]$ 的选取不影响上式，不妨就取为 $\tau(\cdots)$. 整系数蕴涵 $S_{i}(x_{0}^{p^{-n}},\ldots,y_{0}^{p^{-n}})=S_{i}(x_{0},\ldots,y_{0},\ldots)^{p^{-n}}$. 综合 $\tau$ 的乘性遂导出

$$
\sum_{i\geq0}\tau\left(S_{i}(x_{0},\ldots,y_{0},\ldots)^{p^{-i}}\right)p^{i}\equiv(10.14)\pmod{p^{n+1}A}
$$

明所欲证.

作为特例, $W(\mathbb{F}_{p})\simeq\mathbb{Z}_{p}$, $W(\mathbb{F}_{p})/pW(\mathbb{F}_{p})\simeq\mathbb{F}_{p}$. 习题将给出 $W(\cdot)$ 的另一种刻画.

最后回到赋值. 考虑 $\kappa$ 是特征 $p$ 的完全域 (定义 8.4.13) 的情形.

命题 10.9.12 设 $\kappa$ 是特征 $p$ 的完全域, 则 $W(\kappa)$ 是完备离散赋值整环, 其分式域为 $K:=W(\kappa)[\frac{1}{p}]$.

证明 回忆命题 5.5.8 证明中依赖的性质 (a) — (c) 对 $W(\kappa)$ 同样成立, 该处处理 $\mathbb{Z}_{p}$ 的方法遂可照搬来证明 $W(\kappa)$ 是以 $K:=W(\kappa)[\frac{1}{p}]$ 为分式域的整环, $v(x):=\sup\{n\in\mathbb{Z}:x\in p^{n}W(\kappa)\}$ 给出 $K$ 的离散赋值, 它在 $K^{\circ}=W(\kappa)$ 上诱导 $p$-进拓扑. $\square$

现在可以应用 $W(\cdot)$ 来分类某些满足 $e(w\mid v)=1$ 的域扩张.

命题 10.9.13 考虑特征 $p$ 完全域的扩张 $\lambda|\kappa$, 并且记 $L:=\mathrm{W}(\lambda)[\frac{1}{p}]$, 则

◇ 自然同态 $W(\kappa)\to W(\lambda)$ 为单, 从而导出域扩张 $L|K;$

◇ 相应的赋值 $w|v$ 满足 $e(w|v)=1$.

进一步假设 $n:=[\lambda:\kappa]$ 有限，则

◇ W(λ) 是秩 n 自由 W(κ)-模, 从而 [L:K] = n;

◇ 在同构意义下 $L|K$ 是唯一满足 $e(w\mid v)=1$ 而剩余类域同构于 $\lambda|\kappa$ 的有限扩张.
证明 因为 $W(\kappa)$ 是离散赋值环, $\ker[W(\kappa)\to W(\lambda)]$ 如非零则形如 $p^{m}W(\kappa)$, 然而

<!-- page 428 -->

$\mathrm{W}(\lambda)$ 是 $p$-无挠的, 矛盾. 构作 $\mathrm{W}(\kappa)[\frac{1}{p}]\hookrightarrow\mathrm{W}(\lambda)[\frac{1}{p}]$ 即得 $L|K$. 两者的值群都是由 $p$ 的赋值生成的, 故 $e(w\mid v)=1$.

设 $\lambda$ 在 $\kappa$ 上有一组基 $f_{1},\ldots,f_{n}$. 我们断言 $\mathrm{W}(\lambda)=\bigoplus_{i=1}^{n}\mathrm{W}(\kappa)\tau(f_{i})$. 首先, 若有非平凡线性关系 $\sum_{i}a_{i}\tau(f_{i})=0$, 调整系数后可假设某一 $a_{i}\notin p\mathrm{W}(\kappa)$, 模 $p$ 即得矛盾. 其次, 对任何 $x\in\mathrm{W}(\lambda)$ 考虑它模 $p$ 的像, 可得 $a_{1},\ldots,a_{n}\in\mathrm{W}(\kappa)$ 和 $x'\in K^{\circ}$ 使得 $x-\sum_{i}a_{i}\tau(f_{i})=px'$, 对 $x',\ldots$ 重复操作并运用完备性即得 $x\in\sum_{i=1}^{n}\mathrm{W}(\kappa)\tau(f_{i})$.

最后固定 $\kappa$, 若有限扩张 $L|K$ 满足 $e(w\mid v)=1$, 则 $L^{\circ\circ}=pL^{\circ}$, $L=L^{\circ}[\frac{1}{p}]$ 而且 $L^{\circ}$ 也是严格 $p$-环, $L^{\circ}\leftarrow K^{\circ}$; 相应的剩余类域扩张记为 $\lambda|\kappa$. 应用定理 10.9.11 可导出 $\mathrm{W}(\kappa)$-代数的同构 $L^{\circ}\simeq\mathrm{W}(\lambda)$. $\square$

# 习题

1. 非空集 $X$ 上的全体滤子对 $\subset$ 成偏序集，极大者称为超滤；在集合论和模型论上的应用见 [23, §7] 和 [49, §5.4]. 证明

（i）任何滤子 $\mathcal{F}$ 都包含于一个超滤；

(ii) 滤子 $\mathfrak{F}$ 是超滤当且仅当 $\forall A\subset X,(A\in\mathfrak{F})\vee(X\smallsetminus A\in\mathfrak{F})$.

2. 用 §2.6 的伴随函子概念阐释命题 10.1.4.

3. 对于全序交换群 $(\Gamma,\leq)$, 定义其凸子群 $\Gamma'\subset\Gamma$ 为满足

$$
0\leq\delta\leq\gamma,\gamma\in\Gamma'\implies\delta\in\Gamma'
$$

的子群. 证明 $\Gamma$ 的全体凸子群对 $\subset$ 构成全序集 $\Sigma(\Gamma)$. $\boxed{\text{提示}}$ 设若不然, 存在凸子群 $H,H'\subset\Gamma$ 及正元 $x\in H\smallsetminus H'$ 和 $x'\in H'\smallsetminus H$; 无论 $x'>x$ 或 $x'<x$ 都与凸性矛盾.

![](../images/0de3bd0df9e79277f16dbac6.png)

4. 定义全序交换群 $(\Gamma,\leq)$ 的秩为 $(\Sigma(\Gamma),\subset)$ 的序型 (见 §1.2); 若全序集 $(\Sigma(\Gamma),\subset)$ 同构于 $\{0\leq\cdots\leq n\}$, 则也称 $(\Gamma,\leq)$ 的秩为 $n$. 证明若 $(\Gamma,\leq)\hookrightarrow(\mathbb{R},+)$, 则 $\Gamma$ 的秩 $\leq1$; 证明秩 $0$ 的 $\Gamma$ 必为平凡群.

5. 对非零的全序交换群 $(\Gamma,\leq)$，证明以下性质等价.

(i) $\Gamma$ 的秩为 1.

(ii) 对任意 $\epsilon,\gamma\in\Gamma$ 满足 $\epsilon>0$ 和 $\gamma\geq0$ 者, 存在正整数 $n$ 使得 $n\epsilon>\gamma$.

(iii) 存在全序交换群的嵌入 $\Gamma\hookrightarrow\mathbb{R}$.

提示关于 (i) $\iff$ (ii): 对任意正元 $\gamma\in\Gamma$ 定义 $H_{\gamma}:=\{x\in\Gamma:\exists n\in\mathbb{Z}_{\geq1}|x|\leq n\gamma\}$，这里 $|x|=\max\{x,-x\}$；验证 $H_{\gamma}$ 是含 $\gamma$ 的最小凸子群，继而说明 (i) 和 (ii) 皆等价于 $\gamma>0\implies H_{\gamma}=\Gamma$. 已知 (iii) $\implies$ (ii)，重点在证明 (ii) $\implies$ (iii): 假若 $\Gamma$ 有极小正元 $\epsilon$，则 $\Gamma=\mathbb{Z}\epsilon\simeq\mathbb{Z}$；若无极小正元，则照搬 Dedekind 分割的思路，选定 $\epsilon>0$ 来定义保序嵌入 $I_{\epsilon}:\gamma\mapsto\sup S_{<\gamma}\in\mathbb{R}$，其中 $S_{<\gamma}:=\{\frac{m}{n}:(n,m)\in\mathbb{Z}_{\geq1}\times\mathbb{Z},n\gamma>m\epsilon\}$.

6. 给定全序交换群 $(\Gamma,\leq)$，在 $\Gamma\sqcup\{\infty\}$ 上定义拓扑使得 $V_{\alpha}:=\{\gamma:\gamma>\alpha\}$ 为其开集 $(\alpha\in\Gamma)$。证明赋值 $v:A\to\Gamma$ 在 $A$ 上诱导的拓扑是使 $A$ 成为拓扑环并使 $v$ 连续的最粗拓扑。

<!-- page 429 -->

7. 证明 $\mathbb{Z}[\![X]\!]/(X-p)\simeq\mathbb{Z}_{p}$. $\boxed{\text{提示}}$ 存在满同态 $\mathbb{Z}[\![X]\!]\to\mathbb{Z}_{p}$ 映 $X$ 为 $p$. 假设 $\sum_{i\geq0}a_{i}X^{i}\mapsto0$, 展开等式 $(X-p)(\sum_{i\geq0}b_{i}X^{i})=\sum_{i\geq0}a_{i}X^{i}$ 以证明此时有解 $b_{0},b_{1},\ldots\in\mathbb{Z}$.

8. 分类有理函数域 $\mathbb{F}_{q}(t)$ 上的绝对值, 获取与定理 10.4.6 相似的结果.

9. 证明 Artin 乘积公式:

$$
x\in\mathbb{Q}^{\times}\implies\prod_{v=\infty\text{ 或素数}}|x|_{v}=1,
$$

右式仅至多有限项 $\neq1$. 对域 $\mathbb{F}_{q}(t)$ 建立相应的结果.

10. 推广定义 10.5.1 和引理 10.5.2, 10.5.3 至多变元情形 $K\langle t_{1},\ldots,t_{n}\rangle$. 几何上的对应物自然是闭多圆盘 $\{(t_{1},\ldots,t_{n}):\forall i|t_{i}|\leq1\}$.

11. 设交换环 $R$ 对真理想 $\mathfrak{a}$ 满足 $R\stackrel{\sim}{\to}\varprojlim_{m\geq1}R/\mathfrak{a}^{m}$ (亦即 $R$ 对 $\mathfrak{a}$-进拓扑为完备 Hausdorff 的, 见注记 5.5.5). 仿照 $K\langle t\rangle$ 的办法定义

$$
R\langle t\rangle:=\left\{\sum_{n\geq0}a_{n}t^{n}\in R\llbracket t\rrbracket:\lim_{n\to\infty}a_{n}=0\quad(\mathfrak{a}-\text{进意义下})\right\}.
$$

试给出同构 $R\langle t\rangle\simeq\varprojlim_{m\geq1}(R/\mathfrak{a}^{m})[t]$.

12. 设 $|\cdot|$ 为 $K$ 的非 Archimedes 绝对值, $r\in\mathbb{R}_{>0}$. 证明若 $x,x'\in K$ 满足 $|x-x'|\leq r$, 则 $\{y:|y-x|\leq r\}=\{y:|y-x'|\leq r\}$.

13. 证明 §10.5 中的 V 型点给出 $K\langle t\rangle$ 的秩 2 赋值.

14. 证明整环 $R$ 为离散赋值环当且仅当 $R$ 是局部主理想环, 但不是域. 试描述相应的离散赋值.

15. 以 Newton 折线和定理 10.8.3 重新证明 Eisenstein 判准 (定理 5.7.17) 在 $\mathbb{Z}_{p}$ 上的情形.

16. 证明 $p$-进数域 $\mathbb{Q}_{p}$ 满足 $\operatorname{Aut}(\mathbb{Q}_{p})=\{\mathrm{id}\}$. （提示）须证自同态保持赋值 $v_{p}$. 以 Hensel 引理说明 $a\in\mathbb{Z}_{p}^{\times}$ 当且仅当对每个与 $p(p-1)$ 互素之 $m$, 存在 $x\in\mathbb{Z}_{p}$ 满足 $X^{m}=a$.

17. 设 $L|K$ 为纯不可分扩张, 证明 $K$ 上秩 1 赋值 $v$ 有唯一的延拓到 $L$.

18. 举例说明推论 10.6.8 在不可分情形可以有严格不等式.

19. 令 $p$ 为素数, $a\in\mathbb{Z}_{p}^{\times}$, 记它在 $\mathbb{Z}_{p}/p\mathbb{Z}_{p}=\mathbb{F}_{p}$ 中的像为 $\bar{a}$. 利用定理 10.8.4 证明以下结果:

(i) 当 $p>2$ 时, $X^{2}=a$ 在 $\mathbb{Z}_{p}$ 中有解当且仅当 $X^{2}=\bar{a}$ 在 $\mathbb{F}_{p}$ 中有解; 当 $X^{2}=a$ 在 $\mathbb{Z}_{p}$ 中有解当且仅当 $X^{2}=\bar{a}$ 在 $\mathbb{F}_{p}$ 中有解;

(ii) 当 $p=2$ 时, $X^{2}=a$ 在 $\mathbb{Z}_{p}$ 中有解当且仅当 $a\equiv1\pmod{8}$;

(iii) 进一步探讨当 $a\in\mathbb{Q}_{p}$ 时 $X^{2}=a$ 在 $\mathbb{Q}_{p}$ 中有解的充要条件.

20. 证明 $|\mathbb{Q}_{p}|=|\mathbb{Z}_{p}|=2^{\aleph_0}$. （提示）运用 Witt 向量和推论 1.4.9.

21. 证明 $\mathbb{Q}_{p}$ 的代数闭包作为域同构于 $\mathbb{C}$. 提示运用推论 8.8.8.

22. 以 $p$-Ring 表示 $p$-环范畴, 取剩余类环给出函子 $p$-Ring $\xrightarrow{r}p$-Perf. 证明 $p$-Perf $\xrightarrow{\text{W}}p$-Strict $\subset p$-Ring 是 $r$ 的左伴随函子.

<!-- page 430 -->
