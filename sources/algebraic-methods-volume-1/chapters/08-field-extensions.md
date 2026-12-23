<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 307-340 | 第 8 章 域扩张 | engine: OXR API -->

<!-- page 307 -->

# 第八章 域扩张

本章考虑域的一般结构, 但不涉及 Galois 群. 域论探讨的基本课题是域嵌入, 或者说是域的扩张. 我们主要考察代数扩张, 这自然地联系于多项式及其根的性质. 本书采取的角度是系统地利用代数闭包的存在性, 对代数扩张作尽量广泛的处理. 由于我们将域 $F$ 的扩张视为一类特殊的 $F$-代数, 扩张中的极小多项式, 迹和范数等概念业已在第七章处理过, 本章只作必要的回顾, 不再重复证明.

# 阅读提示

处理代数扩张的基本工具是域嵌入的存在性和嵌入的延拓, 这些论断归根结柢都是关于多项式及其根的性质, 所以域论绝不抽象. 初读时可以略过 §§8.7–8.9. 有限域的完整探讨留待下一章.

# 8.1 扩张的几种类型

域是交换除环. 域的子环如本身也是域则称为子域. 由于域没有非平凡的真理想,任意域 $E$ 和 $F$ 之间的所有环同态 $F\to E$ 都是单的; 换言之, 域论的主角乃是域嵌入 $F\hookrightarrow E$. 同一个嵌入可以从不同视角观察:

◇给定嵌入 $u:F\to E$ 相当于赋 $E$ 以 $F$-代数的结构;

◇ 如将 $F$ 等同于 $u(F)\subset E$, 则可视 $F$ 为域 $E$ 的子域;

◇承上，亦可称$E$是$F$的扩张或扩域，本书记作符号$E|F$，许多文献记作$E/F$。留意到$E$透过乘法自然地成为$F$-向量空间。本书不要求扩域$E|F$中的$F$是$E$的子域而$F\hookrightarrow E$是包含映射，尽管这种假设颇为方便，并且在下述的同构意义下也是正当的。

<!-- page 308 -->

约定 8.1.1 对于域扩张 $E|F$, $E'|F$, 定义其间的 $F$-嵌入 $\phi:E\to E'$ 为使下图交换的环同态

![](../images/4a5b28fe28555cf79cf52b48.png)

全体 $F$-嵌入 $E\to E'$ 构成集合 $\mathrm{Hom}_{F}(E,E')$; 这无非是 $F$-代数范畴中的 $\mathrm{Hom}$-集. 准此要领, 可定义 $F$ 的扩域之间的同构和自同构概念.

对扩张 $E|F$ 如上, 若 $E$ 的 $F$-子代数本身成域, 则称为 $E|F$ 的子扩张. 从嵌入角度看, $u:F\hookrightarrow E$ 的子扩张是 $E$ 中满足 $E'\supset u(F)$ 的子域; 因而当 $F\subset E$ 时, $E|F$ 的子扩张也唤作中间域.

对域 $F$ 可定义其特征 $\operatorname{char}(F)$ (定义 5.2.1): $\operatorname{char}(F)$ 生成 $\ker[\mathbb{Z}\to F]$. 域特征或是零或是素数 $p$. 相应地, 域 $F$ 的最小子域或者是 $\mathbb{Q}$ (特征零的情形), 或者是 $\mathbb{F}_{p}:=\mathbb{Z}/p\mathbb{Z}$ (特征为素数 $p$ 的情形), 称作 $F$ 的素子域. 任何 $F$ 的子域都是 $F$ 对素子域的子扩张. 对任意 $u:F\hookrightarrow E$ 皆有 $\operatorname{char}(E)=\operatorname{char}(F)$, 而且 $u$ 限制在素子域上是恒等映射.

定义 8.1.2 令 $E|F$ 为域扩张.

◇定义$E|F$的次数为基数$[E:F]:=\dim_{F}E;$

◇ 如 $[E:F]$ 有限则称 $E|F$ 是有限扩张;

◇ 若每个 $x\in E$ 在 $F$ 上都是代数元 (定义 7.2.5), 亦即存在 $P\in F[X]\smallsetminus\{0\}$ 使得 $P(x)=0$, 则称 $E|F$ 是代数扩张.

◇ 对于 $x\in E$，定义 $F[x]$ 为 $x$ 生成的 $F$-子代数（见 §7.2 开头的讨论），多元情形 $F[x,y,\ldots]$ 的定义类此；

◇承上，定义$F(x)|F$为$x$在$F$上生成的子扩张，域$F(x)$的元素为$\frac{P(x)}{Q(x)}$的形式，其中$P,Q\in F[X]$且$Q(x)\neq0$，多元情形$F(x,y,\ldots)$的定义类此；

◇ 承上，若一族 $E$ 中元素 $\{x_{i}\}_{i\in I}$ 满足 $F(x_{i}:i\in I)=E$，则称 $\{x_{i}\}_{i\in I}$ 是 $E|F$ 的生成集，具有有限生成集的扩张称为有限生成扩张，能由单个元素生成的称为单扩张.

有限扩张 $E|F$ 必有限生成: 若 $x_{1},\ldots,x_{k}$ 是 $E$ 作为 $F$-向量空间的基, 那么当然有 $E=F(x_{1},\ldots,x_{k})$. 此外, $[E:F]=1\iff F\rightsquigarrow F\cdot1=E$, 经常直接写作 $E=F$.

例 8.1.3 在深入一般理论之前, 我们先浏览两个源于 19 世纪的经典案例.

◇ 代数数按定义是 $\mathbb{C}$ 中满足多项式方程 $P(\alpha)=0$ 的元素, 其中 $P\in\mathbb{Q}[t]$ 非零 ($t$ 表变元). 数论中研究向 $\mathbb{Q}$ 添进有限个代数数 $\alpha_{1},\ldots,\alpha_{n}$ 所得到的扩域, 称为数

<!-- page 309 -->

域，按我们的记号就是 $\mathbb{Q}(\alpha_{1},\ldots,\alpha_{n})|\mathbb{Q}$，以及这些域之间的嵌入及次数，自同构等性质. 我们马上会证明这些扩张都是有限代数扩张，并且全体代数数构成 $\mathbb{C}$ 的子域 $\overline{\mathbb{Q}}$. 如是添元操作 $F\rightsquigarrow F(\alpha,\beta,\ldots)$ 是域论独具特色的手法.

设 $X$ 为复一维的光滑紧复流形, 它们作为实流形是二维的, 又称紧 Riemann 曲面. 全体 $X$ 上的亚纯函数构成 $X$ 的函数域 $\mathbb{C}(X)$. 可证明紧 Riemann 曲面之间的满全纯映射 $f:X\to Y$ 透过亚纯函数的拉回诱导域嵌入 $f^{*}:\mathbb{C}(Y)\hookrightarrow\mathbb{C}(X)$ . 域扩张 $\mathbb{C}(X)|\mathbb{C}(Y)$ 的次数正好是 $f$ 在几何意义下的映射度. 当 $Y$ 取为复射影直线 $\mathbb{P}^{1}$ 时, $\mathbb{C}(Y)$ 等同于单变元有理函数域 $\mathbb{C}(t)$ , 它的有限扩域 $\mathbb{C}(X)$ 则称为复代数函数域. 代数曲线论的一条基本定理断言: 函数域之间的 $\mathbb{C}$-嵌入如实地反映了 Riemann 曲面之间所有非平凡的全纯映射. 由此可以约略体会 $\mathbb{C}(X)$ 的几何含义.

数域和函数域之间存在微妙的类比, 这始于 Dedekind 和 Weber 的深刻洞见 [8].

定义 8.1.4 设 $\Omega|F$ 为域扩张, $(E_{i}|F)_{i\in I}$ 为其中一族子扩张, 定义其复合 $\bigvee_{i\in I}E_{i}$ 为 $\Omega$ 中包含所有 $E_{i}$ 的最小域, 其元素形如有理分式

$$
\frac{P(x_{i_1},\ldots,x_{i_n})}{Q(x_{i_1},\ldots,x_{i_n})},\quad Q(x_{i_1},\ldots,x_{i_n})\neq0\tag{8.1}
$$

其中 $n\geq0$, $P,Q\in F[X_{1},\ldots,X_{n}]$, $i_{1},\ldots,i_{n}\in I$, $x_{i_k}\in E_{i_k}$. 有限多个子扩张的复合也写作 $E_{1}E_{2}$ 等等.

若将 $\Omega|F$ 的全体子扩张按 $\subset$ 作成偏序集, 那么复合给出其中任意子集的上确界, 下确界则由子扩张的交 $\bigcap_{i\in I}E_{i}$ 给出.

设 $L|E,E|F$ 为域扩张, 嵌入的合成 $F\hookrightarrow E\hookrightarrow L$ 给出域扩张 $L|F$. 这种结构称为域扩张的塔. 以下是引理 7.8.4 和推论 7.8.6 的直接应用.

命题 8.1.5 (次数的塔性质) 对于 $L,E,F$ 如上，

◇ 域扩张的次数满足 $[L:F]=[L:E][E:F]$;

若 $(x_{i})_{i\in I}$ 和 $(y_{j})_{j\in J}$ 分别是 $L$ 在 $E$ 上和 $E$ 在 $F$ 上的一组基, 则 $(x_{i}y_{j})_{(i,j)\in I\times J}$ 是 $L$ 在 $F$ 上的一组基.

次数的整除性质妙用无穷. 举例明之, 当 $[L:F]$ 为素数时可知中间域 $E$ 必为 $L$ 或 $F$.

现在转向本章的关键之一, 即代数扩张的研究. 下列性质是一切论证的起点.

1. 对于扩张 $E|F$ 中的代数元 $x\in E$ 可定义其在 $F$ 上的极小多项式 $P_{x}\in F[X]$ (定义 7.2.5); 对任意 $Q\in F[X]$ 皆有 $Q(x)=0\iff P_{x}\mid Q$.

<!-- page 310 -->

2. 承上, 引理 7.2.7 断言 $P_{x}$ 总不可约, 而且 $F(x)=F[x]$; 我们有 $F$-代数的同构

$$
F[X]/(P_{x})\overset{\sim}{\longrightarrow}F(x)
$$

$$
f+(P_{x})\longmapsto f(x)=\mathrm{ev}_{x}(f),
$$

$$
X+(P_{x})\longmapsto x
$$

因此极小多项式可谓内在地刻画了域 $F(x)$ 的结构，由此亦可见 $[F(x):F]=\deg P_{x}$.

3. 对 $E|F$ 的任意子扩张 $E'|F$, 上述 $x\in E$ 在 $E'$ 上当然也是代数的, 而且 $x$ 在 $E'$ 上的极小多项式必整除 $P_{x}$, 因此 $[E'(x):E']\leq[F(x):F]$.

我们将在 §8.3 给出构造代数扩张的一般方法.

例 8.1.6 (二次扩张) 设 $\operatorname{char}(F)\neq2$，则满足 $[E:F]=2$ 的扩张必形如 $E=F(\sqrt{a})$，其中 $a\in F^{\times}\setminus F^{\times2}$；此处惯例是以 $\sqrt{a}\in E$ 表 $a$ 的任一平方根。诚然，$[E:F]=2$ 蕴涵 $x\in E\setminus F\implies E=F(x)\simeq F[X]/(P_{x})$。将极小多项式 $P_{x}=X^{2}+tX+s$ 配方为 $(X+\frac{t}{2})^{2}+(s-\frac{t^{2}}{4})$，可进一步假设 $P_{x}=X^{2}-a$，这就给出了 $x=\sqrt{a}$。

引理 8.1.7 若域扩张 $E|F$ 满足 $E=F(y_{1},\ldots,y_{m})$，其中每个 $y_{i}$ 都是 $F$-上的代数元，则 $E|F$ 为有限扩张，此时 $E=F[y_{1},\ldots,y_{m}]$.

证明 由 $F(y_{1},\ldots,y_{m})=F(y_{1},\ldots,y_{m-1})(y_{m})$, $1\leq m\leq n$, 命题 8.1.5 连同上述观察可得

$$
\begin{aligned}[F(y_{1},\ldots,y_{n}):F]&=\prod_{m=1}^{n}[F(y_{1},\ldots,y_{m}):F(y_{1},\ldots,y_{m-1})]\\&=\prod_{m=1}^{n}[F(y_{1},\ldots,y_{m-1})(y_{m}):F(y_{1},\ldots,y_{m-1})]\\&\leq\prod_{m=1}^{n}[F(y_{m}):F]\leq\infty,\end{aligned}
$$

因而 $E|F$ 是有限扩张. 对 $m$ 递归可知

$$
\begin{aligned}E&=F(y_{1},\ldots,y_{m-1})(y_{m})=F(y_{1},\ldots,y_{m-1})[y_{m}]\\&=F[y_{1},\ldots,y_{m-1}][y_{m}]=F[y_{1},\ldots,y_{m}],\end{aligned}
$$

明所欲证.

引理8.1.8 有限扩张无非是有限生成的代数扩张.

<!-- page 311 -->

证明 定理 7.2.2 确保有限扩张 $E|F$ 必为代数扩张, 而有限扩张当然也是有限生成的. 反方向是引理 8.1.7 的直接结论. $\square$

我们经常要研讨扩张的性质在种种操作下的性状, 为节约笔墨, 引进 [28, V. §1] 的术语如下.

约定 8.1.9 设 $\mathcal{E}$ 为某个由域扩张构成的类, 若以下性质成立则称 $\mathcal{E}$ 为特出的:

D.1 对任意域扩张的塔 $L|E,E|F$, 皆有 $(E|F\in\mathcal{E})\wedge(L|E\in\mathcal{E})\iff L|F\in\mathcal{E}$;

D.2 设 $L|F$, $M|F$ 是给定的 $\Omega|F$ 的子扩张, 则 $L|F\in\mathcal{E}\implies LM|M\in\mathcal{E}$;

D.3 设 $L|F$, $M|F$ 同上, $(L|F\in\mathcal{E})\wedge(M|F\in\mathcal{E})\implies LM|F\in\mathcal{E}$. 注意到这其实是前两条的推论, 它也蕴涵 $\mathcal{E}$ 在有限复合下封闭.

经常以如下的域图表达上述三种情况:

![](../images/7b6595bad2f3be5123b7d21b.png)

若将 $\mathbf{D.3}$ 强化为 $\Omega|F$ 中任意一族属于 $\mathcal{E}$ 的子扩张其复合仍属于 $\mathcal{E}$, 容许无穷复合, 则称 $\mathcal{E}$ 对复合封闭.

取定如此一个特出的扩张类 $\mathcal{E}$, 我们可以在给定的扩张 $\Omega|F$ 里取并

![](../images/b991d572a31ee52e6032be9c.png)

假设 $F|F\in\mathcal{E}$ 使得并非空, 由于 $\mathcal{E}$ 对有限复合封闭, 此并集 $\bigcup_{L|F\in\mathcal{E}}L$ 对加法, 乘法与非零元的取逆皆封闭, 因而是 $\Omega$ 的子域. 事实上它也等于所有子扩张 $L|F\in\mathcal{E}$ 的复合.

取并的条件可以进一步放宽: 给定 $\Omega|F$, 若其中一族子扩张 $\mathcal{E}$ 对 $\subset$ 构成定义 1.2.3 下的滤过偏序集, 则其并仍为子扩张; 当一族子扩张对有限复合封闭时, 它对 $\subset$ 自动成为滤过偏序集. 下面看个例子.

例 8.1.10 给定域扩张 $E|F$，令 $\mathcal{E}=\{E|F$ 的有限生成子扩张 \}。那么 $\mathcal{E}$ 中元素是形如 $F(a_{1},\ldots,a_{m})$ 的子扩张，其中 $m\in\mathbb{Z}_{\geq1}$ 而 $a_{1},\ldots,a_{m}\in E$。由于

$$
F(a_{1},\ldots,a_{m})F(b_{1},\ldots,b_{n})=F(a_{1},\ldots,a_{m},b_{1},\ldots,b_{n}),
$$

<!-- page 312 -->

可见 $\mathcal{E}$ 对有限复合封闭, 但它显然不对无穷复合封闭. 对 $\mathcal{E}$ 中子扩张取并的结果是整个 $E|F$, 理由很简单: 对任意 $x\in E$ 皆有 $x\in F(x)$.

引理 8.1.11 有限扩张是特出的.

证明 对于 D.1 考量的扩张 $E|F$ 和 $L|E$，命题 8.1.5 的等式 $[L:F]=[L:E][E:F]$ 蕴涵 $L|F$ 有限当且仅当 $L|E$ 和 $E|F$ 皆有限。今考虑 D.2：取 $\Omega|F$ 中的子扩张 $L|F$，$M|F$ 使得 $L|F$ 有限，可表作 $L=F(x_{1},\ldots,x_{n})$，每个 $x_{i}$ 皆为代数元。于是 $LM=M(x_{1},\ldots,x_{n})|M$。每个 $x_{i}$ 在 M 上也是代数元，从引理 8.1.7 立得 $LM|M$ 有限。于是有限扩张是特出的。 $\square$

命题8.1.12 代数扩张是有限子扩张的并. 代数扩张是特出的而且对复合封闭.

证明 任一代数扩张 $E|F$ 是所有 $F(x)|F$ 的并, 其中 $x$ 取遍 $E$ 的元素, 因而是有限子扩张的并.

今证明代数扩张的特出性. 考虑域扩张 $L|E$ 和 $E|F$ 及性质 D.1. 显然 $L|F$ 代数蕴涵 $L|E$ 和 $E|F$ 皆代数. 今假设 $L|E$ 和 $E|F$ 皆为代数扩张, 对 $x\in L$ 令 $P_{x}\in E[X]$ 为其极小多项式, $P_{x}$ 的系数生成有限生成子扩张 $E_{0}|F$, 故引理 8.1.8 确保 $[E_{0}:F]$ 有限; 又由 $[E_{0}(x):E_{0}]\leq\deg P_{x}$ 可知 $[F(x):F]\leq[E_{0}(x):F]=[E_{0}(x):E_{0}][E_{0}:F]$ 亦有限, 所以 $x$ 在 $F$ 上为代数元.

现证明 $\Omega|F$ 的任两个代数子扩张 $L|F$, $M|F$ 的复合 $LM|F$ 仍是代数的 (性质 D.
3). 任意 $x\in LM$ 表为 (8.1) 的形式时只牵涉有限多个 $L$ 和 $M$ 里的元素, 由于 $L$ 和 $M$ 的有限生成子扩张必为有限扩张 (引理 8.1.8), 两个有限扩张的复合仍然有限 (引理 8.1.11), 故 $x$ 在 $F$ 上是代数的. 此性质可以推广到任意一族代数子扩张 $E_{i}|F$ 的复合, 这是因为任意 $x\in\bigvee_{i}E_{i}$ 总落在有限多个 $E_{i}$ 的复合里.

若只假设 $L|F$ 是代数扩张, 则因为 $LM|M$ 是所有 $M(x)|M$ 的复合 $(x\in L)$, 而且 $[M(x):M]\leq[F(x):F]<\infty$, 从前两步知 $LM|M$ 是代数扩张. 这就证出了 D.2. $\square$

*命题 8.1.13 对任意代数扩张 $E|F$ 皆有*

◇$|E|=|F|$，若$|F|$无穷；

◇ $|E|\leq\aleph_{0}$, 若 $|F|$ 有限.

这里 $\aleph_{0}$ 表示第一个无穷基数.

证明 令 $\text{Irr}(F)_{n}$ 表示 $F[X]$ 中 $n$ 次不可约首一多项式所成子集, $\text{Irr}(F):=\bigcup_{n\geq1}\text{Irr}(F)_{n}$. 定义映射 $m:E\to\text{Irr}(F)$, 它映 $x\in E$ 至其极小多项式 $P_{x}\in F[X]$. 多项式的根数不超

<!-- page 313 -->

过次数, 因而基数的运算 (详见 §1.4) 给出

$$
|E|=\sum_{n\geq1}|m^{-1}(\text{Irr}(F)_{n})|\leq\sum_{n\geq1}n|\text{Irr}(F)_{n}|\leq\sum_{n\geq1}n|F|^{n-1}.
$$

当 $|F|$ 无穷时，推论 1.4.9 蕴涵 $n|F|^{n-1}=|F|$，从而 $|E|\leq|\mathbb{Z}_{\geq1}|\cdot|F|=\aleph_{0}|F|=|F|$。
当 $|F|$ 有限时，同样由推论 1.4.9 可知 $|E|\leq|\mathbb{Z}_{\geq1}|\cdot|\mathbb{Z}_{\geq1}|=\aleph_{0}$. $\square$

# 8.2 代数闭包

域论的原初目的是研究多项式的根. 对于域扩张 $E|F$ 中的任一代数元 $x\in E$，我们业已定义了相应的极小多项式 $P_{x}\in F[X]$，它是满足 $P_{x}(x)=0$ 的首一不可约多项式. 反过来说，从给定的域 $F$ 和非常值多项式 $P\in F[X]$ 出发，我们能否构造扩域 $E|F$ 使得 $P$ 在 $E$ 中有根？显然只须考虑 $P$ 不可约的情形. 构造的思路是“形式地”向 $F$ 添加根；引理 7.2.7 的同构 $F[X]/(P_{x})\xrightarrow{X\mapsto x}F(x)=F[x]$ 为我们指出一条明路.

命题 8.2.1 (L. Kronecker) 设 $P\in F[X]$ 为不可约多项式, 定义 $F$-代数 $E:=F[X]/(P)$. 则 $E|F$ 是域扩张, $[E:F]=\deg P$ 且陪集 $x:=X+(P)\in E$ 满足 $P(x)=0$.

证明 因为 $F[X]$ 是主理想环而 $P$ 不可约, $(P)$ 是极大理想. 因而 $E$ 确实是域. 显然 $E$ 作为 $F$ -向量空间有一组基 $\{x^{i}:0\leq i\leq\deg P\}$. 视 $P$ 为 $E[X]$ 的元素, 在 $E$ 中容易计算 $P(x)=P(X+(P))=P(X)+(P)=0$. 明所欲证.

例 8.2.2 (A. L. Cauchy, 1847) 复数域 $\mathbb{C}$ 可按以下方式构造为实系数多项式的等价类. 二次多项式 $X^{2}+1\in\mathbb{R}[X]$ 无实根, 故不可约. 按命题 8.2.1 构造 $\mathbb{R}$ 的二次扩域 $\mathbb{R}[X]/(X^{2}+1)$; 记陪集 $X+(X^{2}+1)$ 为 $i$, 则 $\mathbb{R}[X]/(X^{2}+1)=\mathbb{R}\oplus\mathbb{R}i$ 作为 $\mathbb{R}$-代数的结构完全由关系式 $i^{2}+1=0$ 确定, 这正是复数域的刻画. 因此 $\mathbb{R}[X]/(X^{2}+1)\simeq\mathbb{C}$.

命题 8.2.3 设 $E|F$, $L|F$ 为域扩张.

(i) 设 $\phi:E\to L$ 为 $F$-嵌入, $u\in E$ 为 $F$ 上代数元, 则 $\phi(u)$ 也是 $F$ 上代数元并且与 $u$ 有同样的极小多项式.

(ii) 若代数元 $u\in E$ 和 $v\in L$ 具有同样的极小多项式 $P$, 则存在唯一的 $F$-嵌入 $\iota:F(u)\to L$ 使得 $\iota(u)=v$; 它满足 $\operatorname{im}(\iota)=F(v)$.

证明 先看第一部分. 设 $P\in F[X]$ 为 $u$ 的极小多项式, 因为 $\phi$ 是 $F$-代数的同态故 $P(\phi(u))=\phi(P(u))=\phi(0)=0$, 从而 $\phi(u)$ 是代数元; 又由于 $P$ 已不可约, 它必然是 $\phi(u)$ 的极小多项式.

今考虑第二部分. 由于 $u$ 生成 $F(u)$, 所求 $F$-嵌入 $\iota:F(u)\to L$ 完全由 $u$ 的像 $v$

<!-- page 314 -->

确定, 而且 $\iota(F(u))=F(v)$. 仅须证明 $\iota$ 存在. 请看交换图表:

![](../images/1b93610521cace632c4d42a7.png)

利用命题 8.2.1, 我们可以对 $F$ 和 $P\in F[X]$ 逐步构造有限扩张 $F=F_{0}\hookrightarrow F_{1}\hookrightarrow\cdots\hookrightarrow F_{m}=E$, 每次添入 $P\in F_{i}[X]$ 的一个根, 使得 $P$ 最后在 $E$ 中分解成一次因子的积. 从理论角度看, 一劳永逸的办法是构造充分大的扩张 $\overline{F}|F$ 使得每个 $P\in F[X]$ 在 $\overline{F}$ 上都分解成一次因式的积. 这导向了代数闭域和代数闭包的概念.

定义 8.2.4 如果域 $E$ 上的每个非常值多项式 $P\in E[X]$ 都有根, 亦即有一次因子, 则称 $E$ 是代数闭域.

熟知的代数闭域例子是复数域 $\mathbb{C}$, 这是代数基本定理的内容.

引理 8.2.5 域 $E$ 是代数闭域当且仅当它没有非平凡的代数扩张，亦即：$L|E$ 为代数扩张 $\iff L=E$.

证明 设 $E$ 代数闭而 $L|E$ 是代数扩张, 对任意 $x\in L$, 它在 $E$ 上的极小多项式 $P_{x}$ 必有一次因子; 又由于 $P_{x}$ 不可约, 从而 $\deg P_{x}=1$ 故 $x\in E$.

反之假设 $E$ 非代数闭, $P\in E[X]$ 在 $E$ 上无根; 可以假设 $P$ 不可约, 命题 8.2.1 遂给出 $E$ 的扩域 $L:=E[X]/(P)$ 使得 $[L:E]=\deg P>1$. 证毕 $\square$

引理 8.2.6 设 $E|F$ 是代数扩张, 则 $E$ 是代数闭域的充要条件是每个非常数多项式 $P\in F[X]$ 在 $E$ 中皆分解成一次因子.

证明 必要性是代数闭域定义的直接结论, 现证充分性. 鉴于引理 8.2.5, 仅须对每个代数扩张 $L|E$ 证明 $L=E$. 命题 8.1.12 确保 $L|F$ 也是代数扩张, 对任意 $x\in L$, 极小多项式 $P_{x}\in F[X]$ 按假设在 $E[X]$ 中分解为 $P_{x}=\prod_{i=1}^{n}(X-\alpha_{i})$, 从而 $P_{x}(x)=0$ 确保存在 $1\leq i\leq n$ 使得 $x=\alpha_{i}\in E$. 明所欲证. $\square$

以上引理的条件还可以改进为: 每个非常数多项式 $P\in F[X]$ 在 $E$ 中皆有根. 我们将在命题 9.2.9 利用 Galois 理论证之.

定义 8.2.7 域扩张 $\overline{F}|F$ 若满足 (i) $\overline{F}$ 为代数闭域, (ii) $\overline{F}|F$ 为代数扩张, 则称之为 $F$ 的代数闭包.

命题 8.1.12 即刻导向一条常用性质: 设 $E|F$ 为代数扩张, 而 $\overline{E}|E$ 是 $E$ 的代数闭包, 那么 $\overline{E}|F$ 也是 $F$ 的代数闭包.

定理 8.2.8 (E. Steinitz) 对任意域 $F$，代数闭包 $\overline{F}|F$ 存在，并且在 $F$-同构的意义下唯一.

<!-- page 315 -->

证明 (E. Artin) 先说明唯一性. 令 $\overline{F}|F,\overline{F}'|F$ 为代数闭包, 定义 $\mathcal{P}$ 为全体资料 $(E,\iota)$ 所成集合, 其中 $E|F$ 是 $\overline{F}|F$ 的子扩张而 $\iota\in\operatorname{Hom}_{F}(E,\overline{F}')$. 显然 $(F,F\hookrightarrow\overline{F}')\in\mathcal{P}$ 故 $\mathcal{P}$ 非空. 赋予 $\mathcal{P}$ 偏序

$$
(E,\iota)\leq(E_{1},\iota_{1})\iff(E\subset E_{1})\wedge(\iota_{1}|_{E}=\iota).
$$

易见 $(\mathcal{P},\leq)$ 中每个链 $\{(L_{i},\iota_{i})\}_{i\in I}$ 都有个上界 $(L,\iota)$: 取子扩张 $L:=\bigcup_{i}L_{i}$ 和 $\iota:L\to\overline{F}'$ 使得 $\iota|_{L_i}=\iota_{i}$ 即是. Zorn 引理 (定理 1.3.6) 遂确保 $(\mathcal{P},\leq)$ 有极大元 $(E,\phi)$.

我们断言 $E=\overline{F}$. 设若不然, 取 $u\in\overline{F}\smallsetminus E$, 它在 $E$ 上有极小多项式 $P_{u}\in E[X]$. 透过 $\phi$ 将 $\overline{F}'$ 视为 $E$ 的扩域, 那么 $P_{u}$ 在 $\overline{F}'$ 中必有一根 $v$, 故命题 8.2.3 给出唯一的 $E$-嵌入 $E(u)\hookrightarrow\overline{F}'$ 映 $u$ 为 $v$; 这与 $\phi$ 的极大性矛盾.

只须再证 $\phi(\overline{F})=\overline{F}'$ 便有 $F$-同构 $\phi:\overline{F}\simeq\overline{F}'$。由 $\overline{F}$ 代数闭可知其同构像 $\phi(\overline{F})$ 亦然，又由于 $\overline{F}'|F$ 为代数扩张可知 $\overline{F}'|\phi(\overline{F})$ 亦是代数扩张，于是乎引理 8.2.5 断言 $\phi(\overline{F})=\overline{F}'$。唯一性证毕。

我们对存在性部分给两种论证．其一虽然利索，但要用到 §7.3 介绍的 $F$-代数的张量积构造．对每个不可约多项式 $P\in F[X]$，按之前讨论可用命题 8.2.1 逐步构造有限扩张 $E_{P}|F$，使得 $P$ 在 $E_{P}$ 上分解成一次因子之积．该如何找到一个由全体 $E_{P}$ 生成的扩域，或退而求其次，寻求如此的交换 $F$-代数？范畴观点提供了一条线索：考虑交换 $F$-代数的无穷张量积（定义-定理 7.3.8）

$$
A:=\bigotimes_{\substack{P\in F[X]\\\text{不可约首一}}}E_{P}.
$$

我们有一族 $F$-同态 $E_{P}\hookrightarrow A$，其像生成交换 $F$-代数 $A$；注记 7.3.6 保证 $A$ 非零。基于选择公理的命题 5.3.6 断言 $A$ 有极大理想 $I$，故商代数 $\overline{F}:=A/I$ 为域，而且仍由一族 $F$-嵌入 $E_{P}\to\overline{F}$ 的像生成，因而 $\overline{F}|F$ 为使得每个 $P$ 分解为一次因子的代数扩张。命题 8.2.6 立即蕴涵 $\overline{F}$ 代数闭。

第二种论证是直接以定理 1.3.6 寻求 $F$ 的一个极大代数扩张. 取充分大的集合 $\Omega$ 使得 $|\Omega|>\max\{|F|,\aleph_{0}\}$，而且 $F\subset\Omega$；我们的目的是将所有的代数扩张嵌入为“宇宙”集 $\Omega$ 的子集. 定义集合 $\mathcal{Q}$ 为全体代数扩张 $E|F$，适合于(i)作为集合有 $F\subset E\subset\Omega$，(ii)域扩张 $E|F$ 由包含映射 $F\hookrightarrow E$ 确定. 易见 $\mathcal{Q}$ 确为集合, $F|F\in\mathcal{Q}$. 接着赋予 $\mathcal{Q}$ 偏序

$$
E|F\leq E_{1}|F\iff E\subset E_{1}\text{ (子域).}
$$

熟悉的并集构造表明 $(\mathcal{Q},\leq)$ 中每个链都有上界, 故存在极大元 $\overline{F}|F$. 我们断言 $\overline{F}$ 的代数扩张 $L|\overline{F}$ 只能是 $L=\overline{F}$, 如是则从引理 8.2.5 导出 $\overline{F}$ 代数闭. 首务是调整 $L|F$ 为 $\mathcal{Q}$ 的元素.

命题 8.1.13 断言对任意代数扩张 $E|F$ 皆有 $|E|\leq\max\{|F|,\aleph_{0}\}<|\Omega|$，这当然适用

<!-- page 316 -->

于 $E=L,\overline{F}$. 我们需要一点基数的估计:

◇ 根据 $\Omega$ 的选取, $|\Omega\smallsetminus\overline{F}|$ 和 $|\overline{F}|$ 皆非零, 其中必有一者无穷; 事实上 $|\Omega\smallsetminus\overline{F}|\geq|\overline{F}|$, 否则推论 1.4.9 将导出矛盾 $|\Omega|=\max\{|\Omega\smallsetminus\overline{F}|,|\overline{F}|\}=|\overline{F}|<|\Omega|$.

◇ 于是 $|\Omega|=\max\{|\Omega\smallsetminus\overline{F}|,|\overline{F}|\}=|\Omega\smallsetminus\overline{F}|$, 进而

$$
|L\smallsetminus\overline{F}|\leq|L|\leq\max\{|F|,\aleph_{0}\}<|\Omega|=|\Omega\smallsetminus\overline{F}|.
$$

◇ 故存在集合的单射 $f:L\hookrightarrow\Omega$ 使得 $f|_{\overline{F}}=\mathrm{id}_{\overline{F}}$；将域结构用 $f$ 搬到 $f(L)$ 上，不动 $\overline{F}\subset\Omega$ 的域结构，这就使 $f(L)|F$ 成为 $\mathcal{Q}$ 的一员.

在 $(\mathcal{Q},\leq)$ 中遂有 $f(L)|F\geq\overline{F}|F$. 极大性质蕴涵 $f(L)=\overline{F}$, 故 $L=\overline{F}$. 明所欲证. $\square$
推论 8.2.9 设 $\overline{F}|F$ 为代数闭包, $E|F$ 为代数扩张, 则存在 $F$-嵌入 $\iota\in\operatorname{Hom}_{F}(E,\overline{F})$. 当 $E|F$ 有限时 $|\operatorname{Hom}_{F}(E,\overline{F})|\leq[E:F]$.

证明 取 $E$ 的代数闭包 $\overline{E}$ 并视 $E$ 为其子域. 由定义可知 $\overline{E}|F$ 也是代数闭包, 唯一性遂给出 $F$-同构 $\phi:\overline{E}\simeq\overline{F}$. 取 $\iota:=\phi|_{E}$ 即证出第一个断言. 今假设 $E=F(x_{1},\ldots,x_{n})$ 为 $F$ 的有限扩张, 考虑限制映射

$$
\mathrm{Hom}_{F}(F(x_{1},\ldots,x_{n}),\overline{F})\xrightarrow{\mathrm{res}_{n}}\mathrm{Hom}_{F}(F(x_{1},\ldots,x_{n-1}),\overline{F})\xrightarrow{\mathrm{res}_{n-1}}\cdots\xrightarrow{\mathrm{res}_{1}}\mathrm{Hom}_{F}(F,\overline{F})=\{*\}.
$$

对于任意 $\phi\in\operatorname{Hom}_{F}(F(x_{1},\ldots,x_{i-1}),\overline{F})$, 命题 8.2.3 确保原像集 $\operatorname{res}_{i}^{-1}(\phi)$ 的大小不超过 $x_{i}$ 在 $F(x_{1},\ldots,x_{i-1})$ 上的极小多项式次数, 因此

$$
|\mathrm{Hom}_{F}(F(x_{1},\ldots,x_{n}),\overline{F})|\leq\prod_{i=1}^{n}[F(x_{1},\ldots,x_{i}):F(x_{1},\ldots,x_{i-1})]=[E:F],
$$

明所欲证.

命题 8.2.10 若 $\Omega$ 是代数闭域, $\Omega|F$ 为域扩张, 令 $\overline{F}:=\{x\in\Omega:\text{在 }F\text{ 上代数}\}$, 则 $\overline{F}|F$ 是 $F$ 的代数闭包.

证明 每个 $x\in\overline{F}$ 生成有限扩张 $F(x)=F[x]$，而代数扩张对复合封闭，因此 $\overline{F}=\bigvee_{x\in\overline{F}}F(x)$ 确实是 $F$ 的代数扩张。每个首一不可约多项式 $P\in F[X]$ 皆在 $\Omega$ 中分解成一次因子 $\prod_{\alpha}(X-\alpha)$，按定义有 $\alpha\in\overline{F}$，于是引理 8.2.6 蕴涵 $\overline{F}$ 是代数闭域。$\square$

从 $\mathbb{C}$ 的代数闭性出发, 代数闭包的第一个例子是 $\mathbb{C}|\mathbb{R}$. 其次是取 $\mathbb{C}$ 中全体 $\mathbb{Q}$ 上代数数所成子域 $\overline{\mathbb{Q}}$, 这是因为命题 8.2.10 断言 $\overline{\mathbb{Q}}$ 是 $\mathbb{Q}$ 的代数闭包. 对于一般情形, 定理

<!-- page 317 -->

8.2.8 仅抽象地给出代数闭包 $\overline{F}|F$ 的存在和唯一性; 证明的任一条进路都避不开选择公理, 因而是非构造性的.

# 8.3 分裂域和正规扩张

我们已经看到任何非常数的 $P\in F[X]$ 都在某个有限扩张 $E|F$ 上分解为一次因子. 本节旨在对这类构造作更细致的梳理.

定义 8.3.1 设 $\mathcal{P}$ 为 $F[X]$ 中一族非常数多项式. 若域扩张 $E|F$ 满足于

◇ 每个 $P\in\mathcal{P}$ 皆在 $E$ 上分解成一次因子, 亦即 $P=c_{P}\prod_{j=1}^{n_P}(X-\alpha_{P,j})$, 其中 $\alpha_{P,j}\in E$, $c_{P}\in F^{\times}$,

$\diamond$ 诸根 $\{\alpha_{P,j}:P\in\mathcal{P},1\leq j\leq n_{P}\}$ 在 $F$ 上生成 $E$.

则称 $E|F$ 为多项式族 $\mathcal{P}$ 的分裂域.

分裂域总是代数扩张．可以想象，最复杂的应当是 $\mathcal{P}:=F[X]\setminus F$ 的情形，此时引理 8.2.6 表明分裂域正是 F 的代数闭包，存在性已经证明．不过在针对多项式方程的研究中，我们更常考虑的是单个多项式 $P\in F[X]$ 的分裂域.

命题 8.3.2 对任一族非常数多项式 $\mathcal{P}$，分裂域 $E|F$ 总是存在，并在 $F$-同构的意义下唯一；任意 $n\geq1$ 次多项式 $P$ 的分裂域在 $F$ 上的次数 $\leq n!$.

证明 首先证明存在性. 取代数闭包 $\overline{F}|F$. 每个 $P\in\mathcal{P}$ 都在 $\overline{F}$ 上分解为 $P=c_{P}\prod_{j=1}^{n_P}(X-\alpha_{P,j})$. 取由所有根生成的子扩张 $E=F(\alpha_{P,j}:P\in\mathcal{P},1\leq j\leq n_{i})$ 即所求. 若要在 $\overline{F}|F$ 的子扩张中寻求 $\mathcal{P}$ 的分裂域, 这显然是唯一选择.

现证唯一性. 设 $E|F,E'|F$ 为 $\mathcal{P}$ 的分裂域, 分别取代数闭包 $\overline{F}|E$ 和 $\overline{F}'|E'$, 以下不妨视 $E\subset\overline{F},E'\subset\overline{F}'$. 由定义可知 $\overline{F}|F$ 和 $\overline{F}'|F$ 也是代数闭包, 因此定理 8.2.8 给出 $F$-同构 $u:\overline{F}\rightsquigarrow\overline{F}'$. 既然 $E|F$ 由 $\mathcal{P}$ 中所有多项式在 $\overline{F}$ 中的根生成, 同样性质透过 $u$ 照搬到 $u(E)\subset\overline{F}'$, 于是 $u(E)|F$ 等同于 $E'|F$, 所求的 $F$-同构无非是 $u|_{E}$.

至于次数，假设 $\deg P=n\geq1$，多项式 $P$ 在分裂域 $E$ 中的根记为 $\alpha_{1},\ldots,\alpha_{n}$. 当 $n=1$ 时显然 $E=F$，当 $n>1$ 时记 $F_{1}:=F(\alpha_{1})$，由于 $[F_{1}:F]\leq\deg P=n$ 而 $E$ 是 $P/(X-\alpha_{1})$ 在 $F_{1}$ 上的分裂域，可用命题 8.1.5 递归地推出 $[E:F]=[E:F_{1}][F_{1}:F]\leq(n-1)!n=n!$. $\square$

引理 8.3.3 对任意代数扩张 $L|F$, 任何 $F$-嵌入 $\iota:L\to L$ 都是同构. 换言之 $\operatorname{End}_{F}(L)=$ $\operatorname{Aut}_{F}(L)$.

证明 仅须说明 $\iota$ 为满射. 对任意 $y\in L$, 其极小多项式 $P_{y}$ 在 $L$ 中的根记为 $y_{1},\ldots,y_{m}$, 并定义 $L|F$ 的子扩张 $L_{0}:=F(y_{1},\ldots,y_{m})$. 由于 $F$-嵌入 $\iota$ 诱导根集 $\{y_{1},\ldots,y_{m}\}$ 上的置换, 故 $\iota|_{L_0}:L_{0}\hookrightarrow L_{0}$. 引理 8.1.8 断言 $L_{0}|F$ 有限, 基于维数考量可知 $\iota|_{L_0}$ 实为同构; 特别地, $y\in\operatorname{im}(\iota)$.

<!-- page 318 -->

定义-定理 8.3.4 对于代数扩张 $E|F$，以下性质等价:

N.1 任一不可约多项式 $P\in F[X]$ 若在 $E$ 中有根, 则它在 $E[X]$ 中分解为一次因子之积.

N.2 取定代数闭包 $\overline{F}|E$ 并视 $E$ 为 $\overline{F}$ 的子域, 则任意 $\iota\in\operatorname{Hom}_{F}(E,\overline{F})$ 皆满足 $\iota(E)=E$.

N.3 存在一族非常数多项式 $\mathcal{P}$ 使得 $E|F$ 是 $\mathcal{P}$ 的分裂域.

满足以上任一条的代数扩张称为正规扩张.

证明 $(\mathbf{N.1})\Longrightarrow(\mathbf{N.2})$: 给定 $\iota\in\mathrm{Hom}_{F}(E,\overline{F})$, 记 $x\in E$ 的极小多项式为 $P_{x}\in F[X]$, 则 $\iota(x)$ 仍是 $P_{x}$ 的根. 根据条件 $P_{x}$ 在 $E[X]$ 中分解为一次因子 $(X-\alpha_{1})\cdots(X-\alpha_{n})$, 因而 $\exists i,\iota(x)=\alpha_{i}\in E$. 由于 $x$ 可任取, 立见 $\iota(E)\subset E$. 应用引理 8.3.3 可得 $\iota(E)=E$.

$(\mathbf{N.2})\Longrightarrow(\mathbf{N.1})$: 若 $P$ 有根 $x\in E$, 设 $y\in\overline{F}$ 为 $P$ 的任意根. 命题 8.2.3 给出 $F$-嵌入 $\iota_{0}:F(x)\to\overline{F}$ 使得 $\iota_{0}(x)=y$. 借助于 $\iota_{0}$ 可将 $\overline{F}|F(x)$ 看作代数闭包, 推论 8.2.9 给出以下交换图表

![](../images/0254970a2ae7364c3052ed21.png)

因此 $y=\iota_{0}(x)=\iota(x)\in E$, 可见 $P$ 的所有根都在 $E$ 里.

(N.1) $\Longrightarrow$ (N.3): 取 $\mathcal{P}$ 为所有在 $E$ 中有根的不可约多项式, 条件蕴涵分裂域 $\subset E$. 由于每个 $x\in E$ 都是极小多项式 $P_{x}$ 的根, 相应的分裂域正是 $E$.

(N.3) $\Longrightarrow$ (N.2): 对每个 $\iota\in\operatorname{Hom}_{F}(E,\overline{F})$ 和 $P\in\mathcal{P}$, 嵌入 $\iota$ 诱导 $R_{x}:=\{x\in\overline{F}:P(x)=0\}$ 上的置换. 分裂域 $E$ 由 $\bigcup_{P\in\mathcal{P}}R_{x}$ 在 $F$ 上生成, 故 $\iota(E)=E$. $\square$

顺势引进以下术语.

定义 8.3.5 称 $\Omega|F$ 的两个子扩张 $E|F$, $E'|F$ 为共轭的, 如果存在 $\sigma\in\mathrm{Aut}_{F}(\Omega)$ 使得 $\sigma(E)=E'$; 如果对 $x,y\in\Omega$ 存在 $\sigma\in\mathrm{Aut}_{F}(\Omega)$ 使得 $\sigma(x)=y$, 则称 $x$ 与 $y$ 共轭.

元素的共轭显然是等价关系. 来由之一是 $\Omega|F=\mathbb{C}|\mathbb{R}$ 的情形: 由于 $\mathbb{C}=\mathbb{R}\oplus\mathbb{R}i\simeq\mathbb{R}[X]/(X^{2}+1)$, 而 $X^{2}+1$ 的根为 $\pm i$, 自同构 $\sigma\in\mathrm{Aut}_{\mathbb{R}}(\mathbb{C})$ 由像 $\sigma(i)=\pm i$ 唯一确定, 所以 $\sigma$ 必为 $\mathrm{id}_{\mathbb{C}}$ 或复共轭 $x+yi\mapsto x-yi$.

命题 8.3.6 设 $L|F$ 为正规扩张, $E|F$ 为其子扩张, 则任何 $\iota\in\operatorname{Hom}_{F}(E,L)$ 都能延拓为某个 $\tilde{\iota}\in\operatorname{Aut}_{F}(L)$.

证明 根据引理 8.3.3, 仅须延拓 $\iota$ 为 $\tilde{\iota}:L\to L$ 即可. 取 $L$ 的代数闭包 $\overline{F}$, 仍记 $E\overset{\iota}{\to}L\hookrightarrow\overline{F}$ 的合成为 $\iota$, 那么 $\iota:E\to\overline{F}$ 也是 $E$ 的代数闭包; 进一步, 它还给出 $F$ 的

<!-- page 319 -->

代数闭包, 符号 $\overline{F}$ 因之是合理的. 对代数闭包 $E\overset{\iota}{\to}\overline{F}$ 和包含映射 $E\hookrightarrow L$ 应用推论 8.2.9, 立得域嵌入 $\tilde{\iota}:L\to\overline{F}$ 使得 $\tilde{\iota}|_{E}=\iota$. 若能说明 $\tilde{\iota}(L)\subset L$ 便可完成证明.

既然 $\overline{F}$ 通过 $\iota$ 成为 $F$ 的代数闭包, 从 $L|F$ 的正规性和 N.2 立可导出 $\bar{\iota}(L)\subset L$, 明所欲证. $\square$

由此引出正规扩张定义 N.2 的一条有用推广.

推论 8.3.7 对于正规扩张 $L|F$，其子扩张 $E|F$ 正规的充要条件是:

$\triangleright$ N.2' 对每个 $\sigma\in\mathrm{Aut}_{F}(L)$ 都有 $\sigma(E)\subset E$.

作为应用, 若在代数扩张的四层塔 $L|E|K|F$ 中, $L|F$ 和 $E|F$ 皆正规, 那么 $\operatorname{Hom}_{F}(K,L)=$ $\operatorname{Hom}_{F}(K,E)$.

证明 取定代数闭包 $\overline{F}|L$. 若 $E|F$ 正规, 则因为 $\mathrm{Aut}_{F}(L)\subset\mathrm{Hom}_{F}(L,\overline{F})$, 按 N.2 必有 $\sigma(E)\subset E$. 反之设 $\forall\sigma\sigma(E)\subset E$, 命题 8.3.6 确保任何 $\iota\in\mathrm{Hom}_{F}(E,\overline{F})$ 总能延拓到 $\overline{F}\to\overline{F}$, 后者在 $L$ 上的限制记为 $\sigma$; 条件 N.2 确保 $\sigma\in\mathrm{End}_{F}(L)=\mathrm{Aut}_{F}(L)$, 故 $\iota(E)=\sigma(E)\subset E$. 这就证出第一部分.

至于第二部分，显然 $\operatorname{Hom}_{F}(K,E)\subset\operatorname{Hom}_{F}(K,L)$。若 $\iota\in\operatorname{Hom}_{F}(K,L)$，用命题 8.3.6 延拓 $\iota$ 为 $\sigma\in\operatorname{Aut}_{F}(L)$，再由第一部分导出 $\iota(K)\subset\sigma(E)\subset E$。证毕。☐
在 N.2' 中取 $L=\overline{F}$，立见正规扩张无非是 $\overline{F}|F$ 中对共轭关系封闭的子扩张。

推论 8.3.8 代数闭包 $\overline{F}|F$ 中两个元素 $x,y$ 共轭当且仅当它们有相同的极小多项式.

证明 显然 $F$-自同构保持元素的极小多项式不变. 反之设 $x,y$ 同为不可约多项式 $P\in F[X]$ 的根. 命题 8.2.3 给出 $F$-嵌入 $\iota:F(x)\to\overline{F}$ 使得 $\iota(x)=y$. 以命题 8.3.6 将 $\iota$ 延拓为 $\sigma\in\operatorname{Aut}_{F}(\overline{F})$, 即得共轭关系 $\sigma(x)=y$.

虽然正规扩张的子扩张未必正规, 对于其它操作仍有良好的封闭性.

命题 8.3.9 正规扩张满足以下性质.

(i) 扩张 $L|F$ 正规 $\Longrightarrow$ 对任意中间域 $E$, 扩张 $L|E$ 正规.

(ii) 设 $L|F,M|F$ 为 $\Omega|F$ 的子扩张, 则 $L|F$ 正规 $\implies LM|M$ 正规.

(iii) 在给定扩张 $\Omega|F$ 中, 任一族正规子扩张之复合与交依然正规.

证明 设 $L|F$, $M|F$ 皆是 $\Omega|F$ 的子扩张, 若 $L|F$ 是 $\mathcal{P}\subset F[X]$ 的分裂域, 则 $LM|M$ 是 $\mathcal{P}\subset M[X]$ 的分裂域, 故为正规扩张. 这就证明了 (ii); 取特例 $\Omega=L$ 而 $M=E\subset L$ 就得到 (i).

设 $\{L_{i}|F\}_{i\in I}$ 是 $\Omega|F$ 的一族正规子扩张，其交 $\bigcap_{i}L_{i}|F$ 与复合 $\bigvee_{i}L_{i}|F$ 仍是代数扩张（命题 8.1.12）。取定包含 $\bigvee_{i}L_{i}$ 的代数闭包 $\overline{F}$，它同时也是 $\bigcap_{i}L_{i}$，每个 $L_{i}$ 以及 $F$ 的代数闭包，而复合 $\bigvee_{i}L_{i}$ 可视作 $\overline{F}|F$ 中的复合。我们先证 $\bigvee_{i}L_{i}|F$ 正规：对任意

<!-- page 320 -->

$\iota\in\operatorname{Hom}_{F}(\bigvee_{i}L_{i},\overline{F})$, 正规性蕴涵

$$
\iota\left(\bigvee_{i\in I}L_{i}\right)=\bigvee_{i\in I}\iota(L_{i})=\bigvee_{i\in I}L_{i}.
$$

接着证明 $\bigcap_{i}L_{i}|F$ 正规：因为 $\bigvee_{i}L_{i}\big|\bigcap_{i}L_{i}$ 是代数扩张，推论 8.2.9 断言任意 $\iota\in\operatorname{Hom}_{F}\left(\bigcap_{i}L_{i},\overline{F}\right)$ 皆可延拓为 $\bigvee_{i}L_{i}\to\overline{F}$，继而也能限制到每个 $L_{i}$ 上；正规性蕴涵

$$
\iota\left(\bigcap_{i\in I}L_{i}\right)=\bigcap_{i\in I}\iota(L_{i})=\bigcap_{i\in I}L_{i}.
$$

明所欲证.

定义 8.3.10 设 $E|F$ 为代数扩张, $\overline{F}|E$ 为选定的代数闭包. 定义 $E|F$ 的正规闭包 $M|F$ 为 $\overline{F}|F$ 中所有含 $E|F$ 的正规子扩张之交.

因为 $\overline{F}|F$ 正规, 此交非空. 命题 8.3.9 表明 $M|F$ 是 $\overline{F}|F$ 中包含 $E$ 的最小正规子扩张.
进一步,

$$
M\xlongequal{\because\mathbf{N.2}'}\bigvee_{\sigma\in\operatorname{Aut}_F(\overline{F})}\sigma(E)\xlongequal{\because\text{命题 8.3.6}}\bigvee_{\sigma\in\operatorname{Hom}_F(E,\overline{F})}\sigma(E).
$$

进一步假设 $E|F$ 有限, 则推论 8.2.9 蕴涵以上复合仅含有限项, 此时 $M|F$ 也是有限扩张. 且看个标准例子.

例 8.3.11 $\overline{\mathbb{Q}}|\mathbb{Q}$ 的子扩张 $\mathbb{Q}(2^{1/3})|\mathbb{Q}$ 非正规, 因为 $\mathbb{Q}(2^{1/3})\subset\mathbb{R}$ 而 $2^{1/3}$ 在 $\overline{\mathbb{Q}}$ 中尚有共轭 $\omega2^{1/3},\omega22^{1/3}$, 其中 $\omega=e^{2\pi i/3}$: 它们是极小多项式 $X^{3}-2$ 在 $\overline{\mathbb{Q}}$ 中的根. 正规闭包是 $\mathbb{Q}(2^{1/3},\omega)$.

# 8.4 可分性

对于任意域 $F$，命题 5.6.7 按习见的公式 $(\sum_{k\geq0}a_{k}X^{k})'=\sum_{k\geq1}ka_{k}X^{k-1}$ 在 $F[X]$ 上定义了求导运算 $P\mapsto P'$。以下选定代数闭包 $\overline{F}|F$。记非零多项式 $P,Q$ 的最大首一公因式为 $(P,Q)$，这是唯一确定的。

引理 8.4.1 设 $P,Q\in F[X]$ 非零, $L|F$ 是任意域扩张, 则 $(P,Q)=1$ 在 $F[X]$ 中成立当且仅当它在 $L[X]$ 中成立.

证明 若 $P,Q$ 在 $F[X]$ 中有非常数的公因子, 则在 $L[X]$ 中亦然. 若两者在 $F[X]$ 中互素, 则存在 $U,V\in F[X]$ 使得 $UP+VQ=1$, 而此式又在 $L[X]$ 中蕴涵 $P,Q$ 互素. ☐

引理 8.4.2 非零多项式 $P\in F[X]$ 在其分裂域上有重根的充要条件是 $(P,P')\neq1$.

<!-- page 321 -->

证明 引理 8.4.1 表明条件 $(P,P')\neq1$ 在 $F$ 上和在分裂域 $L$ 上是等价的. 一切化约为以下熟知的等式: 对任意域扩张 $L|F$ 和 $c\in L$, 存在 $Q\in L[X]$ 使得

$$
P=P(c)+(X-c)P'(c)+(X-c)^{2}Q.\tag{8.2}
$$

诚然，由于 $X\mapsto X-c$ 诱导 $L[X]$ 作为 $L$-代数的自同构，问题容易化约到 $c=0$ 的明显情形.

附带一提, 检验重根的另一种方式是运用例 5.8.6 介绍的判别式.

定理 8.4.3 对于不可约多项式 $P\in F[X]$, 以下陈述等价.

(i) $P$ 在代数闭包 $\overline{F}$ 上有重根,

(ii) $P$ 在其分裂域上有重根,

(iii) $P'=0$,

(iv) $\operatorname{char}(F)=p>0$, 而且 $P$ 形如 $\sum_{k\geq0}^{n}a_{k}X^{pk}$.

证明 $(i)\implies(ii)$ 属显然.

(ii) $\Longrightarrow$ (iii): 若 $P$ 在分裂域上有重根则 $(P,P')\neq1$, 然而 $P$ 不可约而 $\deg P'<\deg P$, 唯一的可能是 $P'=0$.

(iii) $\implies(\text{iv})$: 设 $P=\sum_{h\geq0}b_{h}X^{h}$, 条件 $P'=0$ 相当于 $\forall h\in\mathbb{Z}_{\geq1},hb_{h}=0$. 由于 $\deg P>0$, 仅当 $p:=\operatorname{char}(F)>0$ 时条件才可能成立, 此时 $p\nmid h\implies b_{h}=0$.

$(iv)\implies(i):设P=\sum_{k\geq0}a_{k}X^{pk}=P_{1}(X^{p}),这里P_{1}:=\sum_{k\geq0}a_{k}X^{k}.令y_{1},\ldots,y_{k}\in为P_{1}\text{在}\overline{F}\text{中的根;对每个}y_{i}\text{,取}x_{i}\in\overline{F}\text{满足于}x_{i}^{p}=y_{i}.\text{由}\operatorname{char}(F)=p之故,应用(5.3)\text{可得}$

$$
(X^{p}-y_{i})=(X-x_{i})^{p},
$$

因此 $x_{i}$ 作为 $P$ 的根其重数 $\geq p>0$.

定义 8.4.4 (可分元) 在域扩张 $E|F$ 中, 若代数元 $x\in E$ 的极小多项式 $P_{x}\in F[X]$ 在分裂域上无重根, 则称 $x$ 在 $F$ 上为可分元.

以上定理给出可分性的初步判准．为了进一步剖析，以下假设 $\operatorname{char}(F)=p>0$ 并回忆定理 8.4.3 (iv) 的构造：设 $P\in F[X]$ 不可约而且 $P'=0$ . 则必可写成 $P(X)=P_{1}(X^{p})$ 之形式．观察到

$$
F[X]\longrightarrow F[X]
$$

$$
f(X)\longmapsto f(X^{p})
$$

是 $F$-代数的同态, 并且 $\deg f(X^{p})=pf(X)$. 于是 $P$ 不可约确保 $P_{1}$ 亦不可约. 如果 $P'_{1}=0$ 则续行如是操作, 得到 $P_{1}(X)=P_{2}(X^{p})$ 而 $P_{2}$ 仍不可约. 基于次数考量, 迭代

<!-- page 322 -->

必在有限步内停止, 并给出

$$
P(X)=P^{\flat}\left(X^{p^m}\right),\quad P^{\flat}\in F[X]:\text{不可约},(P^{\flat})'\neq0.\tag{8.3}
$$

将 $P^{\flat}$ 在 $\overline{F}[X]$ 中分解为一次因子 $c\prod_{i=1}^{k}(X-y_{i})$，定理 8.4.3 蕴涵 $i=j\iff y_{i}=y_{j}$. 对每个 $y_{i}$ 取 $x_{i}\in\overline{F}$ 使得 $x_{i}^{p^m}=y_{i}$. 同样由 (5.3) 可知 $X^{p^m}-y_{i}=(X-x_{i})^{p^m}$，因此 $x_{i}$ 是唯一的. 结论：$P$ 在 $\overline{F}[X]$ 中分解为

$$
P=c\prod_{i=1}^{k}(X-x_{i})^{p^m},\quad i=j\iff x_{i}=x_{j}
$$

特别地，$P$ 在分裂域中的根其重数一律为 $p^{m}$. 此处思路是将问题拆作两段，一是无重根或曰“可分”的多项式 $P^{b}$，二是形如 $X^{p^m}-y_{i}$ 的“纯不可分”多项式，尔后探讨可分性时会反复运用这个构造. 现在我们可以着手定义可分扩张.

定义 8.4.5 设 $E|F$ 为代数扩张, 定义其可分次数为 $[E:F]_{s}:=|\mathrm{Hom}_{F}(E,\overline{F})|$.

因为 $F$ 的代数闭包在同构意义下唯一, $[E:F]_{s}$ 的定义与 $\overline{F}|F$ 的选取无关. 此外推论 8.2.9 还蕴涵 $[E:F]_{s}\geq1$.

命题 8.4.6 若 $L|E$ 和 $E|F$ 为代数扩张, 则 $[L:F]_{s}=[L:E]_{s}[E:F]_{s}$, 其中 $[L:E]_{s}=\mathrm{Hom}_{E}(L,\overline{F})$ 可由任意 $F$-嵌入 $\sigma:E\to\overline{F}$ 来定义, 乘法是基数的乘法.

证明 将选定的嵌入 $F\hookrightarrow\overline{F}$ 延拓为 $\tau:L\to\overline{F}$ 可以分作两步. 第一步是延拓到 $\sigma:E\to\overline{F}$, 第二步是将每个 $\sigma$ 延拓为 $\tau:L\to\overline{F}$. 第一步按定义恰有 $[E:F]_{s}$ 种选择.

接着考虑给定之 $\sigma\in\mathrm{Hom}_{F}(E,\overline{F})$. 因为 $F\hookrightarrow\overline{F}$ 给出代数扩张, $E\xrightarrow{\sigma}\overline{F}$ 亦然, 而 $\overline{F}$ 又是代数闭的, 故 $E\xrightarrow{\sigma}\overline{F}$ 给出 $E$ 的代数闭包. 于是第二步按定义对每个 $\sigma$ 都恰有 $[L:E]_{s}$ 种选择. 基数相乘得出 $[L:F]_{s}=[L:E]_{s}[E:F]_{s}$. $\square$

单扩张 $F(x)|F$ 的可分次数可直接从 $x$ 的极小多项式计算.

引理 8.4.7 考虑形如 $F(x)|F$ 的有限扩张, 记 $x$ 的极小多项式为 $P_{x}$. 则 $[F(x):F]_{s}$ 等于 $P_{x}$ 在 $\overline{F}$ 中的根数 (不计重数). 当 $\operatorname{char}(F)=0$ 时 $[F(x):F]_{s}=[F(x):F]=\deg P_{x}$. 若 $p:=\operatorname{char}(F)>0$, 按 (8.3) 将 $P_{x}$ 写作

$$
P_{x}(X)=P_{x}^{\flat}\left(X^{p^m}\right),
$$

则 $[F(x):F]_{s}=\deg P_{x}^{\flat}$, $[F(x):F]=p^{m}[F(x):F]_{s}$. 特别地, $x$ 可分当且仅当 $[F(x):F]_{s}=[F(x):F]$.

证明 命题 8.2.3 断言 $[F(x):F]_{s}$ 等于 $P_{x}$ 在 $\overline{F}$ 中的根数 (不计重数). 定理 8.4.3 表明仅当 $p:=\operatorname{char}(F)>0$ 时才可能有重根, 在对 (8.3) 的讨论中业已说明相异根恰有

<!-- page 323 -->

$\deg P_{x}^{\flat}$ 个, 每个重数皆为 $p^{m}$.

对于一般的有限扩张 $E|F$, 推论 8.2.9 断言 $[E:F]_{s}\leq[E:F]$, 我们还能进一步得到整除性.

定义-定理 8.4.8 以下仅考虑有限扩张.

(i) 对每个 $E|F$ 皆有 $[E:F]_{s}\mid[E:F]$, 于是可定义 $E|F$ 的不可分次数为

$$
[E:F]_{i}:=\frac{[E:F]}{[E:F]_{s}}.
$$

(ii) 仅当 $p:=\operatorname{char}(F)>0$ 时才可能有 $[E:F]_{i}>1$, 此时它必为 $p^{m}$ 的形式.

(iii) 有限扩张的不可分次数满足 $[L:F]_{i}=[L:E]_{i}[E:F]_{i}$.

(iv) 以下等价: (a) $E$ 在 $F$ 上有一族可分生成元, (b) 等式 $[E:F]_{s}=[E:F]$ 成立, (c) $E$ 中每个元素在 $F$ 上皆可分.

(v) 对于单扩张 $F(x)|F$, 极小多项式 $P_{x}$ 在 $\overline{F}$ 中每个根的重数都是 $[F(x):F]_{i}$; 特别地, $x$ 在 $F$ 上可分当且仅当 $[F(x):F]_{i}=1$.

证明 我们首先证明 (i). 设 $E=F(x_{1},\ldots,x_{n})$，置 $F_{m}:=F(x_{1},\ldots,x_{m})$，比较命题 8.1.5 和 8.4.6 可知对每一段中间扩张 $F_{m}|F_{m-1}$ 证明 $[F_{m}:F_{m-1}]_{s}|[F_{m}:F_{m-1}]$ 即足. 因此不妨假设 $E=F(x)$，这是引理 8.4.7 处理过的情形，由之也一并得到 (ii).

性质 (iii) 是 $[L:F]$ 和 $[L:F]_{s}$ 的相应性质的直接结论.

从上述论证看出：若 $E$ 的每个生成元 $x_{m}$ 在 $F$ 上皆可分，那么在 $F_{m-1}$ 上当然也可分，于是 $[E:F]=\prod_{i=1}^{n}[F_{m}:F_{m-1}]=\prod_{i=1}^{n}[F_{m}:F_{m-1}]_{s}=[E:F]_{s}$ 。若假设 $[E:F]=[E:F]_{s}$，则对任意 $x\in E$ 皆有 $[F(x):F]_{i}\mid[E:F]_{i}=1$，引理 8.4.7 遂确保 $x$ 可分。至此证出 (iv)。最后 (v) 是引理 8.4.7 的直接结论。$\square$

定义 8.4.9 若代数扩张 $E|F$ 里的每个元素在 $F$ 上皆可分, 则称为可分扩张. 因此有限扩张 $E|F$ 可分当且仅当 $[E:F]_{s}=[E:F]$, 或等价地说 $[E:F]_{i}=1$.

命题 8.4.10 可分扩张是约定 8.1.9 意义下的特出扩张，并对复合封闭.

证明 先确立性质 D.1, 作以下简单观察:

若 $x\in L$ 在 $F$ 上可分 (即: 极小多项式在 $\overline{F}$ 中无重根), 自然也在 $E$ 上可分, 因此 $L|F$ 可分蕴涵 $L|E$ 可分, 显然也蕴涵 $E|F$ 可分.

若 $L|E$, $E|F$ 皆可分, 对任意 $x\in L$ 考虑极小多项式 $Q_{x}\in E[X]$, 其系数生成 $E|F$ 的有限子扩张 $E_{0}|F$. 定义-定理 8.4.8 之 (iv) 说明 $E_{0}|F$ 可分, 而 $x$ 又在 $E_{0}$ 上可分, 于是 $E_{0}(x)\supset F(x)$ 及定义-定理 8.4.8 之 (iii) 和 (v) 蕴涵

$[F(x):F]_{i}$ 整除 $[E_{0}(x):F]_{i}=[E_{0}(x):E_{0}]_{i}[E_{0}:F]_{i}=1,$

<!-- page 324 -->

故 $x$ 在 $F$ 上可分.

特出扩张的性质 D.2, D.3 与复合封闭性都是以下性质的结论: 若代数扩张 $E|F$ 有一族在 $F$ 上可分的生成元, 则 $E|F$ 可分. 诚然, 这是因为任意 $x$ 可以用有限多个生成元表示, 从而可化约到有限扩张情形, 再应用定义-定理 8.4.8 之 (iv). $\square$

可分扩张的复合封闭性使得我们能定义闭包的概念.

定义 8.4.11 任意扩张 $\Omega|F$ 的可分子扩张之复合仍为可分扩张，称为 $F$ 在 $\Omega$ 中的可分闭包。在代数闭包 $\overline{F}|F$ 中的可分闭包简称为 $F$ 的可分闭包，记作 $F^{sep}|F$。

可分闭包也有以下内禀的刻画, 不必绕道 $\overline{F}|F$.

命题 8.4.12 可分闭包 $F^{\mathrm{sep}}|F$ 是正规扩张：它实际是 $\mathcal{P}:=\{P\in F[X]:$ 不可约，$P'\neq0\}$ 的分裂域.

此外还可以仿照定义代数闭包的方式, 将 $F^{sep}|F$ 定义为 $F$ 极大可分扩张; 参看引理 8.2.5.

定义 8.4.13 若域 $F$ 的所有代数扩张都可分, 则称 $F$ 为完全域.

对于 $p:=\text{char}(F)>0$ 情形的研究, (5.3) 将扮演关键角色; 它确保下述性质.

◇ 对任意 $m\geq0$ 定义 $F^{p^m}:=\{x^{p^m}:x\in F\}$，则它是 $F$ 的子域；诚然，$F^{p^m}$ 对乘法和非零元的取逆 $y\mapsto y^{-1}$ 封闭，包含素子域 $\mathbb{F}_{p}$，并且对加法和加法取逆 $y\mapsto-y=\underbrace{(-1)}_{\in\mathbb{F}_p}\cdot y$ 也封闭.

◇ 任意 $a\in F$ 在 $\overline{F}$ 中有唯一的 $p^{m}$ 次根, 不妨记为 $a^{p^{-m}}$.

引理 8.4.14 设 $p:=\operatorname{char}(F)>0$, $m\geq1$. 多项式 $X^{p^m}-a\in F[X]$ 不可约当且仅当 $a\notin F^{p}$.

证明 若 $a=b^{p}$, $b\in F$, 则 $X^{p^m}-a=\left(X^{p^{m-1}}-b\right)^{p}$ 可约. 以下假设 $a\notin F^{p}$.

令 $P$ 为 $\alpha:=a^{p-m}\in\overline{F}$ 在 $F$ 上的极小多项式. 由于 $X^{p^m}-a=(X-\alpha)^{p^m}$ 在 $F[X]$ 中的任何素因子都有根 $\alpha$, 因而被 $P$ 整除, 从 $F[X]$ 的唯一分解性可知存在正整数 $k$ 使得 $X^{p^m}-a=P^{k}$; 目标是说明 $k=1$. 比较次数可知 $k=p^{n}$ ($n\leq m$), 继而比较常数项可知 $-a\in F^{p^n}$, 于是 $a\in F^{p^n}$; 条件表明 $n=0$, 证毕. $\square$

特别地, 若 $x\in E\smallsetminus F$ 而 $a:=x^{p}\in F$, 那么引理 8.4.14 蕴涵 $X^{p}-a\in F[X]$ 是 $x$ 的极小多项式; 从引理 8.4.7 立见 $[F(x):F]_{s}=1$. 在 §8.7 将对这类多项式作更完整的讨论. 我们先将焦点转回完全域.

定理 8.4.15 域 $F$ 是完全域当且仅当 (a) $\operatorname{char}(F)=0$, 或者 (b) $p:=\operatorname{char}(F)>0$ 而 $F=F^{p}$.

<!-- page 325 -->

证明 根据定理 8.4.3, 仅须在 $p:=\operatorname{char}(F)>0$ 的情形下验证 $F=F^{p}$ 等价于所有不可约的 $P\in F[X]$ 皆满足 $P'\neq0$. 首先设 $F=F^{p}$, 若 $P'=0$ 则有表达式 $P=\sum_{k\geq0}a_{k}X^{pk}$, 取 $a'_{k}\in F$ 使得 $(a'_{k})^{p}=a_{k}$, 这将导致 $P=(\sum_{k\geq0}a'_{k}X^{k})^{p}$ 可约.

反之设 $\exists a\in F\setminus F^{p}$. 引理 8.4.14 表明 $P:=X^{p}-a\in F[X]$ 不可约, 同时 $P'=pX^{p-1}=0$. 证毕. $\square$

推论 8.4.16 有限域都是完全域.

证明 有限域 $F$ 的特征必为某素数 $p$, 否则 $\mathbb{Q}\hookrightarrow F$. 映射 $x\mapsto x^{p}$ 是 $F$ 的加法群自同态, 其核为 $\{x\in F:x^{p}=0\}=\{0\}$ 故为单射, 有限性遂蕴涵 $F=F^{p}$. $\square$

# 8.5 本原元素定理

本节伊始, 我们先回顾第五章习题中的一道结果.

定理 8.5.1 令 $F$ 为域, 则 $F^{\times}$ 的任何有限子群都是循环群. 特别地, 当 $F$ 为有限域时 $F^{\times}$ 是循环群.

证明 在 §5 的习题中业已勾勒了一套基于分圆多项式的进路, 此处改用有限生成交换群的结构定理 (推论 6.7.9) 另作证明. 设 $A\subset F^{\times}$ 为有限群, 根据前引结果, 存在 >1 的整数 $d_{1}\mid\cdots\mid d_{n}$ 使得 $A\simeq\bigoplus_{i=1}^{n}\mathbb{Z}/d_{i}\mathbb{Z}$. 由此可见 $\{a\in A:a^{d_n}=1\}$ 有 $\prod_{i=1}^{n}d_{i}$ 个元素, 然而多项式 $X^{d_n}-1$ 在 F 中至多有 $d_{n}$ 个根, 于是 n=1, 故 A 确为循环群. $\square$

定义 8.5.2 设 $E|F$ 为有限扩张, 若 $u\in E$ 满足于 $E=F(u)$ 则称 $u$ 为 $E|F$ 的本原元素.

例 8.5.3 先尝试二次数域的情形. 设 $p,q$ 为相异素数. 易见 $p$ 在 $\mathbb{Q}(\sqrt{p})=\mathbb{Q}+\mathbb{Q}\sqrt{q}$ 中无平方根, 故 $[\mathbb{Q}(\sqrt{p},\sqrt{q}):\mathbb{Q}]=[\mathbb{Q}(\sqrt{p},\sqrt{q}):\mathbb{Q}(\sqrt{q})][\mathbb{Q}(\sqrt{q}):\mathbb{Q}]=4$. 验证 $u:=\sqrt{p}+\sqrt{q}$ 是 $\mathbb{Q}(\sqrt{p},\sqrt{q})|\mathbb{Q}$ 的本原元素如下:

$$
u^{3}=(\sqrt{p}+\sqrt{q})^{3}=p\sqrt{p}+3p\sqrt{q}+3q\sqrt{p}+q\sqrt{q}=(p+3q)\sqrt{p}+(3p+q)\sqrt{q},
$$

从而 $\sqrt{q}=(2p-2q)^{-1}(u^{3}-(p+3q)u)\in\mathbb{Q}(u)$, 又由 $\sqrt{p}=u-\sqrt{q}\in\mathbb{Q}(u)$ 知 $u$ 确为本原元素.

对于更一般的域扩张, 类似运算很快会变得十分棘手, 所幸我们有以下的一般定理.

定理 8.5.4 有限可分扩张 $E|F$ 必有本原元素. 当 $F$ 无穷而 $E=F(x_{1},\ldots,x_{n})$ 时, 结果可以进一步强化为: 设 $x_{2},\ldots,x_{n}$ 在 $F$ 上可分, 则本原元素可取作 $x_{1},\ldots,x_{n}$ 在 $F$ 上的线性组合.

<!-- page 326 -->

证明 若 $F$ 有限则 $E$ 亦有限, 定理 8.5.1 给出 $E^{\times}$ 的生成元 $u$; 显然 $E^{\times}=\langle u\rangle\Longrightarrow E=F(u)$. 有限域的情形得证.

假设 $F$ 无穷而 $E=F(x_{1},\ldots,x_{n})$，先考察 $n=2$ 的情形。令 $P_{1},P_{2}$ 为 $x_{1},x_{2}$ 各自的极小多项式。今将证明对于“一般的”$t\in F$ 有 $E=F(x_{1}+tx_{2})$；留意到 $x_{1}=(x_{1}+tx_{2})-tx_{2}$，故证明 $x_{2}\in F(x_{1}+tx_{2})$ 即可。

将 $F(x_{1},x_{2})$ 嵌入代数闭包 $\overline{F}$ 并在 $F(x_{1}+tx_{2})[X]$ 中考虑元素

$$
P_{1}(x_{1}+tx_{2}-tX),\quad P_{2}(X).
$$

由于两者在 $\overline{F}$ 中有公共根 $x_{2}$, 引理 8.4.1 蕴涵它们的最大首一公因式 $R\in F(x_{1}+tx_{2})[X]$ 满足 $\deg R\geq1$. 如能取 $t$ 使得 $\deg R=1$ 则必有 $R=X-x_{2}$, 此时如愿导出 $x_{2}\in F(x_{1}+tx_{2})$.

反设 $\deg R>1$，从 $R\mid P_{2}$ 和 $P_{2}$ 无重根 (这里用上可分性) 可知 $R$ 在 $\overline{F}$ 中有根 $y\neq x_{2}$. 同样地, $R\mid P_{1}(x_{1}+tx_{2}-tX)$ 蕴涵 $P_{1}(x_{1}+t(x_{2}-y))=0$, 遂有

$$
x_{1}+t(x_{2}-y)=z,\quad z\in\overline{F}:P_{1}(z)=0.
$$

对每个 $P_{1}$ 的根 $z$ 和 $P_{2}$ 的根 $y\neq x_{2}$，上式都唯一确定了 $t$。因为根数有限而 $F$ 无穷，总能取 $t$ 使得上式对每组 $(z,y)$ 皆不成立，于是 $\deg R=1$。

当 $n>2$ 时, 可利用 $F(x_{1},\ldots,x_{n})=F(x_{1},\ldots,x_{n-1})(x_{n})$ 递归地论证.

下述刻画则给出了存在本原元素的充要条件. 为了陈述方便, 以下设 $F\subset E$.

定理 8.5.5 (E. Steinitz) 有限扩张 $E|F$ 是单扩张 (亦即存在本原元素) 当且仅当仅有有限个中间域 $F\subset M\subset E$.

证明 当 $F$ 有限时 $E$ 亦有限, 此时当然仅有有限个中间域, 而定理 8.5.4 断言存在本原元素. 以下只处理 $F$ 无穷的情形.

先假设 $E=F(u)$. 对任意中间域 $M$, 令 $u$ 在 $M$ 上的极小多项式为 $P_{M}\in M[X]$; 于是 $P_{M}\mid P_{F}$. 我们断言 $M|F$ 由 $P_{M}$ 的系数 $c_{0},\ldots,c_{m}$ 生成. 诚然, $P_{M}$ 既然在 $M$ 上不可约, 在 $F(c_{0},\ldots,c_{m})\subset M$ 上亦不可约, 因此

$$
[E:M]=\deg P_{M}=[E:F(c_{0},\ldots,c_{m})],
$$

于是 $M=F(c_{0},\ldots,c_{m})$, 亦即 $M$ 可由 $P_{M}$ 重构. 由此见得映射

{中间域 $F\subset M\subset L$} $\to\{P_{F}$ 在 $E[X]$ 中的首一因式}

$$
M\longmapsto P_{M}
$$

是单射, 右侧有限导致左侧亦有限.

<!-- page 327 -->

今假设仅有有限个中间域 $M$。每个 $M$ 同时也是 $E$ 的 $F$-向量子空间。利用 $F$ 无穷的条件，我们断言有限多个真子空间不能覆盖整个 $E$，于是取 $u\in E\setminus\bigcup\{M:M\subsetneq E\}$ 即为本原元素。下面证明断言：设若不然，则 $E$ 可被有限多个线性超平面覆盖，亦即

$$
E=\bigcup_{i=1}^{k}\{x\in E:L_{i}(x)=0\},
$$

其中 $L_{1},\ldots,L_{k}:E\to F$ 是一些非零 F-线性映射；那么 $\prod_{i=1}^{k}L_{i}$ 是在 $E\simeq F^{[E:F]}$ 上恒取零值的 k 次多项式函数，这与命题 5.6.11 相悖.

借用代数几何的术语, 证明最后一段实际说明了单扩张 $E|F$ 中 $E$ 的 “一般” (即: 扣除有限个 $M\subsetneq E$) 元素都是本原元素.

我们将在习题中给出扩张无本原元素的具体例子, 并验证此时确有无穷多个中间域.

# 8.6 域扩张中的范数与迹

对于有限扩张 $E|F$, 定义 7.8.3 对任意 $F$-代数 $E$ 定义了从 $E$ 映到 $F$ 的范数 $N_{E|F}$ 与迹 $Tr_{E|F}$ 两种映射, 它们分别是乘法幺半群和加法群的同态. 对于域扩张的塔 $L|E|F$, 定理 7.8.5 给出

$$
\mathrm{N}_{L|F}=\mathrm{N}_{E|F}\mathrm{N}_{L|E},\quad\mathrm{Tr}_{L|F}=\mathrm{Tr}_{E|F}\mathrm{Tr}_{L|E}.
$$

对域扩张 $E|F$ 和元素 $x\in E$, 其范数和迹的计算遂可拆作两段:

$$
\mathrm{N}_{E|F}(x)=\mathrm{N}_{F(x)|F}(\mathrm{N}_{E|F(x)}(x)),\quad\mathrm{Tr}_{E|F}(x)=\mathrm{Tr}_{F(x)|F}(\mathrm{Tr}_{E|F(x)}(x)),
$$

而 $E|F(x)$ 段是容易的：因为 $x\in F(x)$, §7.8 列出的性质表明

$$
\mathrm{N}_{E|F(x)}(x)=x^{[E:F(x)]},\quad\mathrm{Tr}_{E|F(x)}(x)=[E:F(x)]x.\tag{8.4}
$$

一如既往, 合理的策略是从考察 $N_{F(x)|F}(x)$ 和 $\mathrm{Tr}_{F(x)|F}(x)$ 入手.

定理 8.6.1 设 $x$ 在 $F$ 上的极小多项式为 $P_{x}=X^{n}+a_{n-1}X^{n-1}+\cdots+a_{0}$，则

$$
\mathrm{N}_{F(x)|F}(x)=(-1)^{n}a_{n},\quad\mathrm{Tr}_{F(x)|F}(x)=-a_{n-1}.
$$

证明 使用原始定义 7.8.3. 取 $F$-向量空间 $F(x)$ 的基 $1,x,\ldots,x^{n-1}$ (计入顺序). 因为

<!-- page 328 -->

$x\cdot x^{n-1}=\sum_{i=0}^{n-1}(-a_{i})x^{i}$, 对应于左乘映射 $m_{x}:a\mapsto xa$ 的矩阵是

$$
A:=\begin{pmatrix}0&\cdots&0&-a_{0}\\1&&&-a_{1}\\&\ddots&&\vdots\\&&1&-a_{n-1}\end{pmatrix}
$$

容易计算 $N_{F(x)|F}(x)=\det(A)=(-1)^{n}a_{0}$，而 $\operatorname{Tr}_{F(x)|F}(x)=\operatorname{Tr}(A)=-a_{n-1}$.

定理 8.6.2 对于有限扩张 $E|F$ 和 $x\in E$, 取定代数闭包 $\overline{F}|F$, 则有

$$
\begin{aligned}\mathrm{N}_{E|F}(x)&=\prod_{\sigma\in\operatorname{Hom}_F(E,\overline{F})}\sigma(x)^{[E:F]_i},\\\operatorname{Tr}_{E|F}(x)&=[E:F]_{i}\sum_{\sigma\in\operatorname{Hom}_F(E,\overline{F})}\sigma(x)\\&=\begin{cases}\sum_{\sigma\in\operatorname{Hom}_F(E,\overline{F})}\sigma(x),&E|F\text{ 可分}\\0,&E|F\text{ 不可分}.\end{cases}\end{aligned}
$$

证明 记 $x$ 的极小多项式为 $P_{x}=X^{n}+a_{n-1}X^{n-1}+\cdots+a_{0}$. 定理 8.6.1 中的 $(-1)^{n}a_{0}$ 和 $-a_{n-1}$ 分别是 $P_{x}$ 在 $\overline{F}$ 中诸根的积与和, 计入重数; 根的重数皆等于 $[F(x):F]_{i}$ (定义-定理 8.4.8 (v)). 配合命题 8.2.3 可将此改写为

$$
\begin{aligned}\mathrm{N}_{F(x)|F}(x)&=\prod_{\sigma\in\mathrm{Hom}_F(F(x),\overline{F})}\sigma(x)^{[F(x):F]_i},\\\mathrm{Tr}_{F(x)|F}(x)&=[F(x):F]_{i}\sum_{\sigma\in\mathrm{Hom}_F(F(x),\overline{F})}\sigma(x).\end{aligned}
$$

每个 $\sigma\in\operatorname{Hom}_{F}(F(x),\overline{F})$ 到 $E$ 有 $[E:F(x)]_{s}$ 种延拓，是以 (8.4) 给出

$$
\begin{aligned}\mathrm{N}_{E|F}(x)&=\mathrm{N}_{F(x)|F}(x)^{[E:F(x)]}=\prod_{\sigma\in\mathrm{Hom}_F(F(x),\overline{F})}\sigma(x)^{[F(x):F]_i[E:F(x)]}\\&=\prod_{\sigma\in\mathrm{Hom}_F(E,\overline{F})}\sigma(x)^{[F(x):F]_i[E:F(x)]_i[E:F(x)]_s/[E:F(x)]_s}\\&=\prod_{\sigma\in\mathrm{Hom}_F(E,\overline{F})}\sigma(x)^{[E:F]_i}.\end{aligned}
$$

同样运算中以加代乘, 便得出 $\mathrm{Tr}_{E|F}(x)=[E:F]_{i}\sum_{\sigma\in\mathrm{Hom}_F(E,\overline{F})}\sigma(x)$. 由于 $E|F$ 可分

<!-- page 329 -->

当且仅当 $[E:F]_{i}=1$，而不可分情形必为特征 $p>0$ 且 $[E:F]_{i}=p^{m},m\geq1$，此时 $[E:F]_{i}\cdot1_{\overline{F}}=0$.

以上公式有助于了解定义 7.8.7 后讨论的迹型式

$$
\begin{aligned}\operatorname{Tr}_{E|F}:E\times E&\longrightarrow F\\ (x,y)&\longmapsto\operatorname{Tr}_{E|F}(xy).\end{aligned}
$$

这是 $E$ 上的对称双线性型. 更广泛地说, 设 $V,W$ 是有限维 $F$-向量空间, $B:V\times W\to F$ 是双线性映射, 如果

$$
B(v,\cdot)=0\iff v=0,\quad B(\cdot,w)=0\iff w=0
$$

则称 $B$ 是非退化的. 今假设 $\dim_{F}V=\dim_{F}W=n$. 若 $V$ 的一组基 $x_{1},\ldots,x_{n}$ 和 $W$ 的一组基 $y_{1},\ldots,y_{n}$ (计顺序) 满足于

$$
B(x_{i},y_{j})=\begin{cases}1,&i=j\\0,&i\neq j\end{cases}
$$

则称两者相对偶. 线性代数的基本理论蕴涵 $V,W$ 有一对对偶基当且仅当 $B$ 非退化, 这时任意 $(x_{i})_{i}$ 都有唯一的对偶基.

定理 8.6.3 设 $E=F(x)$, 其中 $x$ 的极小多项式 $P_{x}$ 为 $n$ 次, 记

$$
\frac{P_{x}}{X-x}=\sum_{i=0}^{n-1}b_{i}X^{i}\in E[X].
$$

若 $P'_{x}(x)\neq0$, 则对 $E$ 的基 $1,x,\ldots,x^{n}$, 相对于 $\mathrm{Tr}_{E|F}$ 的对偶基为

$$
\frac{b_{0}}{P'_{x}(x)},\ldots,\frac{b_{n-1}}{P'_{x}(x)}.
$$

证明 取定代数闭包 $\overline{F}$ 并将 $E$ 嵌入. 令 $x_{1},\ldots,x_{n}\in\overline{F}$ 为 $P_{x}$ 的根, 定理 8.4.3 确保无重根, 而且 $E|F$ 可分. 一并注意到对每个 $1\leq i,k\leq n$ 皆有

$$
\frac{P_{x}}{X-x_{i}}\bigg|_{X=x_k}=\begin{cases}P'_{x}(x_{k}),&k=i\\0,&k\neq i.\end{cases}
$$

<!-- page 330 -->

(这是初等的, 参看 (8.2)). 我们首先断言

$$
\sum_{i=1}^{n}\frac{P_{x}}{X-x_{i}}\cdot\frac{x_{i}^{j}}{P'_{x}(x_{i})}=X^{j},\quad0\leq j\leq n-1.
$$

对每个 $j$, 从以上观察得知两边之差是有 $n$ 个根 $x_{1},\ldots,x_{n}$ 的 $\leq n-1$ 次多项式, 故两边相等. 此式又可写作

$$
\sum_{\sigma\in\operatorname{Hom}_F(E,\overline{F})}\sigma\left(\frac{P_{x}}{X-x}\cdot\frac{x^{j}}{P'_{x}(x)}\right)=X^{j}\quad\left\|\begin{array}{l}\sigma\leftrightarrow i\\\sigma(x)=x_{i}\end{array}\right.
$$

此处将 $\sigma$ 作用在多项式系数上, 自然地延拓为 $F$-代数的同态 $E[X]\xrightarrow{\sigma}\overline{F}[X]$. 比较 $X^{i}$ 在两边的系数并应用定理 8.6.2 可得

$$
\mathrm{Tr}_{E|F}\left(x^{j}\cdot\frac{b_{i}}{P'_{x}(x)}\right)=\sum_{\sigma\in\mathrm{Hom}_F(E,\overline{F})}\sigma\left(b_{i}\cdot\frac{x^{j}}{P'_{x}(x)}\right)=\begin{cases}1,&i=j,\\0,&i\neq j\end{cases}
$$

此即对偶基的条件.

对于可分有限扩张 $E|F$, 定理 8.5.4 确保上述定理的前提成立, 而对不可分有限扩张恒有 $Tr_{E|F}=0$. 以下推论是水到渠成的.

推论 8.6.4 有限扩张 $E|F$ 的迹型式 $\mathrm{Tr}_{E|F}:E\times E\to F$ 非退化当且仅当 $E|F$ 可分.

如果只为论证 $\mathrm{Tr}_{E|F}$ 非退化，稍后介绍的定理 9.5.1 能够给出更短的证明，不过对偶基的显式描述在代数数论等场合相当管用，这是玄虚的论证所不及处。我们留作习题。

# 8.7 纯不可分扩张

由于不可分现象仅在特征 $p>0$ 时出现, 本节固定素数 $p$, 考虑的域一概为特征 $p$.
定义 8.7.1 (纯不可分元) 设 $\Omega|F$ 为域扩张, 若代数元 $x\in\Omega$ 的极小多项式形如 $P_{x}=X^{p^m}-a\in F[X]$, 其中 $m\geq0$, 则称 $x$ 在 $F$ 上是纯不可分元.

由引理 8.4.7 知 $x$ 是纯不可分元当且仅当 $[F(x):F]=[F(x):F]_{i}=p^{m}$，这又等价于 $[F(x):F]_{s}=1$；此时 (8.3) 给出的可分多项式 $P_{x}^{\flat}$ 为一次的 $X-a$。以下是引理 8.4.14 的直接结论.

命题 8.7.2 假设存在 $k\geq0$ 使得 $x^{p^k}\in F$. 取 $m:=\min\{k\geq0:x^{p^k}\in F\}$, $a:=x^{p^m}$, 则 $x$ 是以 $X^{p^m}-a$ 为极小多项式的纯不可分元.

<!-- page 331 -->

定义-定理 8.7.3 对于代数扩张 $E|F$，以下条件等价.

(i) $E$ 中每个元素在 $F$ 上都是纯不可分元;

(ii) $E|F$ 由一族纯不可分元生成;

(iii) $[E:F]_{s}=1$ (回忆可分次数对任何代数扩张皆有定义);

当任一条件成立时，称 $E|F$ 为纯不可分扩张.

证明 (i) $\Longrightarrow$ (ii): 显然.

(ii) $\Longrightarrow$ (iii): 取代数闭包 $\overline{F}|F$, 并回忆 $\operatorname{Hom}_{F}(E,\overline{F})$ 非空 (推论 8.2.9), $\iota\in\operatorname{Hom}_{F}(E,\overline{F})$ 由它在一族生成元上的作用确定. 先前的讨论已指出每个不可分生成元 $x$ 的极小多项式都形如 $X^{p^m}-a$, 故 $\iota\in\operatorname{Hom}_{F}(E,\overline{F})$ 必将 $x$ 映至 $X^{p^m}-a$ 在 $\overline{F}$ 中的唯一根 $a^{-p^m}$, 这就意谓着 $[E:F]_{s}=|\operatorname{Hom}_{F}(E,\overline{F})|=1$.

(iii) $\Longrightarrow$ (i): 设 $x\in E$, 命题 8.4.6 蕴涵 $1=[E:F]_{s}=[E:F(x)]_{s}[F(x):F]_{s}$, 于是 $[F(x):F]_{s}=1$. 按先前讨论可知这等价于 $x$ 纯不可分. $\square$

若取定代数闭包 $\overline{F}|E$，并定义 $\overline{F}$ 的子域（简单验证留予读者）

$$
F^{p^{-\infty}}:=\{x\in\overline{F}:\exists m\geq1,x^{p^m}\in F\}
$$

则 $E|F$ 纯不可分等价于 $E\subset F^{p^{-\infty}}$。可见 $F^{p^{-\infty}}$ 实为 $F$ 上所有形如 $X^{p^m}-a$ 的多项式的分裂域，也称作 $F$ 的完全闭包。习题将阐释这个术语的由来。

引理8.7.4 纯不可分扩张必为正规扩张.

证明 用正规扩张的刻画 (N.1): 纯不可分扩张中任意元素的极小多项式恰有一根. ☐命题 8.7.5 纯不可分扩张在约定 8.1.9 的意义下是特出的, 并且对复合封闭.

证明 先确立性质 D.1. 取定代数闭包 $\overline{F}|L$. 若 $L\subset E^{p^{-\infty}}$, $E\subset F^{p^{-\infty}}$, 则从定义易见 $L\subset F^{p^{-\infty}}$. 反之 $L\subset F^{p^{-\infty}}\Longrightarrow(L\subset E^{p^{-\infty}})\wedge(E\subset F^{p^{-\infty}})$ 则更显然.

至于 D.2，注意到 $L|F$ 纯不可分蕴涵每个 $x\in L$ 都在 $M$ 上纯不可分（因为 $x^{p^m}\in F\subset M$）。由于 $L$ 生成扩张 $LM|M$，定义-定理 8.7.3 的 (ii) 说明 $LM|M$ 纯不可分。同样基于生成元的论证表明纯不可分的任意复合仍是纯不可分扩张。

引理 8.7.6 若代数扩张 $E|F$ 既可分又是纯不可分, 则 $[E:F]=1$.

证明 因为可分和纯不可分扩张都是特出的, 仅须考虑 $E=F(x)$ 的情形. 条件相当于 $[E:F]_{s}=[E:F]_{i}=1$. $\square$

任意代数扩张可以拆成两段：先是极大可分子扩张，继而是纯不可分扩张.

命题 8.7.7 对于任意代数扩张 $E|F$，记子扩张 $E^{b}|F$ 为 $F$ 在 $E$ 中的可分闭包（定义 8.4.11），则 $E|E^{b}$ 是纯不可分扩张.

<!-- page 332 -->

证明 将任一 $x\in E$ 的极小多项式记为 $P_{x}\in F[X]$, 实行 (8.3) 的操作以得到 $P_{x}(X)=P_{x}^{\flat}(X^{p^m})$, 其中 $P_{x}^{\flat}$ 不可约且在代数闭包上无重根. 这就表明 $y:=x^{p^m}$ 在 $F$ 上可分, 于是 $x^{p^m}\in F(y)\subset E^{\flat}$ 表明 $x$ 在 $E^{\flat}$ 上纯不可分. $\square$

既然纯不可分扩张是特出的, 我们同样能对 $E|F$ 定义极大纯不可分子扩张 $E^{\natural}$, 或称 $F$ 在 $E$ 中的纯不可分闭包. 与前述结果比较, 人们自然会问: $E|E^{\natural}$ 是否可分? 对此有以下简单的刻画.

命题 8.7.8 沿用以上符号, 扩张 $E|E^{\natural}$ 可分 $\Longleftrightarrow E=E^{\flat}E^{\natural}$.

证明 （$\Longrightarrow$）: 已知 $E|E^{\flat}$ 纯不可分, 故 $E|E^{\flat}E^{\natural}$ 亦然; 同理知 $E|E^{\natural}$ 可分蕴涵 $E|E^{\flat}E^{\natural}$ 可分, 运用引理 8.7.6 可得 $E=E^{\flat}E^{\natural}$.

$(\Longleftarrow)$: 仅须观察到 $E^{\flat}|F$ 可分蕴涵 $E^{\flat}E^{\natural}|E^{\natural}$ 可分.

习题将给出 $E|E^{\natural}$ 不可分的例子. 之后我们会证明正规扩张总满足 $E|E^{\natural}$ 可分 (定理 9.2.8).

# 8.8 超越扩张

选定域 $F$. 扩张 $\Omega|F$ 中的非代数元称作超越元. 于是 $x\in\Omega$ 是超越元当且仅当 $F$-代数的同态

$$
F[X]\longrightarrow\Omega
$$

$$
X\longmapsto x
$$

为单, 此时 $F[X]\overset{\sim}{\to}F[x]\subsetneq F(x)\leftarrow F(X)$; 例如数学分析中熟知的 $\pi,e\in\mathbb{R}$ 皆是 $\mathbb{Q}$ 上的超越元, 证明参见 [58, §7]. 受此启发, 多变元情形亦有如下定义.

定义 8.8.1 子集 $\mathcal{X}\subset\Omega$ 若满足以下条件, 则称它在 $F$ 上是代数无关的: 对所有 $n\geq1$, 相异元 $x_{1},\ldots,x_{n}\in\mathcal{X}$ 和多项式 $P\in F[X_{1},\ldots,X_{n}]$, 我们有

$$
P(x_{1},\ldots,x_{n})=0\iff P=0.
$$

换言之, $\mathcal{X}$ 的元素在 $F$ 上除 $0=0$ 外再无其它代数关系; 等价地说 $F[\mathcal{X}]\hookrightarrow\Omega$.

例 8.8.2 根据对称多项式基本定理 5.8.5，初等对称多项式 $e_{0},\ldots,e_{n}$ 在有理函数域 $F(X_{1},\ldots,X_{n})$ 中是代数无关的。它们生成的子域无非是 $F(X_{1},\ldots,X_{n})^{\mathfrak{S}_n}$.

今后定义

$$
\text{Indep}_{F}(\Omega):=\{\mathcal{X}\subset\Omega:\text{代数无关}\}
$$

<!-- page 333 -->

按定义 $\varnothing\in\text{Indep}_{F}(\Omega)$，而且 $\mathcal{X}\in\text{Indep}_{F}(\Omega)$ 蕴涵 $\mathcal{X}$ 的子集也都属于 $\text{Indep}_{F}(\Omega)$. 集合 $\text{Indep}_{F}(\Omega)$ 对 $\subset$ 构成非空偏序集.

定义-定理 8.8.3 任意扩张 $\Omega|F$ 皆有极大的代数无关子集 (容许为空), 这般子集称作 $\Omega|F$ 的超越基.

显然存在非空超越基当且仅当 $\Omega|F$ 非代数扩张.

证明 根据定理 1.3.6，仅须证明偏序集 $(Indep_{F}(\Omega),\subset)$ 中每个链 $\{\mathcal{X}_{i}:i\in I\}$ 都有上界。取 $\mathcal{X}:=\bigcup_{i\in I}\mathcal{X}_{i}$。由于任意 $x_{1},\ldots,x_{n}\in\mathcal{X}$ 总包含于某个 $\mathcal{X}_{i}$，代数无关性对 $\mathcal{X}$ 依然成立。$\square$

设 $\mathcal{B}$ 为超越基, 根据以上讨论可知

◇ 代数无关性等价于 $\mathcal{B}$ 生成的子扩张 $F(\mathcal{B})|F$ 自然地同构于以 $\mathcal{B}$ 为变元集的有理函数域;

◇Ω|F(B)是代数扩张, 否则F(B)上的超越元x∈Ω将使得B∪{x}∈IndepF(Ω);

◇反过来说, 满足以上两个性质的子集 $\mathcal{B}$ 必为超越基.

一个域扩张能有多组超越基, 但其基数是唯一确定的. 我们着手来证明这点.

引理 8.8.4 设 $\mathcal{B},\mathcal{B}'$ 是 $\Omega|F$ 的两组超越基. 若 $\mathcal{B}$ 无穷则 $|\mathcal{B}'|\geq|\mathcal{B}|$.

证明 每个 $b'\in\mathcal{B}'$ 在 $F(\mathcal{B})$ 上都有极小多项式 $P_{b'}\in F(\mathcal{B})[Y]$；将其系数表作既约分式，并定义有限集 $E_{b'}:=\{b\in\mathcal{B}:\text{在 }P_{b'}\text{ 系数中出现}\}$. 取并 $\mathcal{B}'':=\bigcup_{b'}E_{b'}\subset\mathcal{B}$ 可知 $\Omega|F(\mathcal{B}'')$ 是代数扩张，因此必有 $\mathcal{B}''=\mathcal{B}$. 于是 $\mathcal{B}'$ 也无穷. 推论 1.4.9 蕴涵

$$
\max\{|\mathcal{B}'|,\aleph_{0}\}=|\mathcal{B}'|\cdot\aleph_{0}\geq\left|\bigcup_{b'\in\mathcal{B}'}E_{b'}\right|=|\mathcal{B}|,
$$

最左端无非是 $|\mathcal{B}'|$.

引理 8.8.5 (换元性质) 设 $\mathcal{B}$, $\mathcal{B}'$ 是 $\Omega|F$ 的两组有限超越基, $b'\in\mathcal{B}'\smallsetminus\mathcal{B}$, 则存在 $b\in\mathcal{B}\smallsetminus\mathcal{B}'$ 使得 $(\mathcal{B}'\smallsetminus\{b'\})\cup\{b\}$ 仍是超越基.

证明 由 $\mathcal{B}'$ 非空可知 $\mathcal{B}$ 非空. 每个 $b\in\mathcal{B}$ 都在 $F(\mathcal{B}')$ 上代数, 因而是一个多项式 $P_{b}\in F[\mathcal{B}'][Y]$ 的根. 我们断言 $b'$ 必须出现在某个 $P_{b}$ 中: 设若不然, 那么每个 $b\in\mathcal{B}$ 都在 $F(\mathcal{B}'\setminus\{b'\})$ 上代数, 因而 $\mathcal{B}'\setminus\{b'\}$ 是超越基, 矛盾.

取 $b\in\mathcal{B}$ 使得 $b'$ 在 $P_{b}$ 中出现. 定义 $\mathcal{B}^{\prime\prime}:=(\mathcal{B}^{\prime}\smallsetminus\{b^{\prime}\})\cup\{b\}$.

(a) 每个 $\beta^{\prime}\in\mathcal{B}^{\prime}$ 都在 $F(\mathcal{B}^{\prime\prime})$ 上代数：运用 $P_{b}(b)=0$ 验证 $\beta^{\prime}=b^{\prime}$ 的情形即足.

(b) 假若 $\mathcal{B}''\notin\mathrm{Indep}_{F}(\Omega)$, 由于 $\mathcal{B}'\setminus\{b'\}\in\mathrm{Indep}_{F}(\Omega)$ 可知 $b$ 在 $F(\mathcal{B}'\setminus\{b'\})$ 上代数; 根据上一步观察可知 $b'$ 在 $F(\mathcal{B}'\setminus\{b'\})$ 上亦代数, 矛盾.

<!-- page 334 -->

因此 $\mathcal{B}''$ 确为超越基. 最后观察到 $b\notin\mathcal{B}'$. 设若不然, 则 $b'\notin\mathcal{B}\implies b'\neq b\implies\mathcal{B}''=\mathcal{B}'\setminus\{b'\}$, 与超越基是极大代数无关子集这一定义矛盾. $\square$

定义-定理 8.8.6 域扩张 $\Omega|F$ 的任两组超越基 $\mathcal{B}$, $\mathcal{B}'$ 都满足 $|\mathcal{B}|=|\mathcal{B}'|$; 此共同的基数称为 $\Omega|F$ 的超越次数, 记作 $\mathrm{tr.}\deg(\Omega|F)$.

证明 思路与定义-定理 6.4.7 一致. 若存在无穷的超越基, 那么引理 8.8.4 蕴涵所有超越基皆无穷, 而且 $|\mathcal{B}|\leq|\mathcal{B}'|\leq|\mathcal{B}|$, 于是 $|\mathcal{B}|=|\mathcal{B}'|$.

假设所有超越基皆有限，引理 8.8.5 蕴涵 $\Omega$ 中的全体超越基构成定义 6.4.5 所述的拟阵，命题 6.4.6 立刻给出 $|\mathcal{B}|=|\mathcal{B}'|$.

当 $\Omega$ 是代数闭域时, 综上可知 $\Omega$ 是 $F(\mathcal{B})$ 的代数闭包, 而 $F(\mathcal{B})$ 是以 $\mathcal{B}$ 为变元集的有理函数域. 以下推论因之是明白的.

推论 8.8.7 设 $\Omega_{1},\Omega_{2}$ 为 $F$ 的扩张, $\Omega_{1},\Omega_{2}$ 皆代数闭, 则作为 $F$-代数有同构 $\Omega_{1}\simeq\Omega_{2}$ 的充要条件是 $\mathrm{tr.}\deg(\Omega_{1}|F)=\mathrm{tr.}\deg(\Omega_{2}|F)$.

推论 8.8.8 设 $E_{1},E_{2}$ 为代数闭域, $\operatorname{char}(E_{1})=\operatorname{char}(E_{2})$ 而且 $\kappa:=|E_{1}|=|E_{2}|>\aleph_{0}$, 则存在域同构 $E_{1}\simeq E_{2}$.

证明 令 $F$ 为 $E_{1},E_{2}$ 共有的素域, $|F|\leq\aleph_{0}$. 取超越基 $\mathcal{B}_{i}\subset E_{i}$ (必无穷), 并注意到命题 $8.1.13$ 蕴涵 $\kappa=|F(\mathcal{B}_{i})|=|F[\mathcal{B}_{i}]|$. 由推论 $1.4.9$ 可知

$$
\begin{aligned}|\mathcal{B}_{i}|&\leq|F[\mathcal{B}_{i}]|\leq\sum_{n\geq0}|\{P\in F[\mathcal{B}_{i}]:\deg P=n\}|\\&\leq\sum_{n\geq0}|\mathcal{B}_{i}|=|\mathcal{B}_{i}|.\end{aligned}
$$

于是 $\kappa=|\mathcal{B}_{i}|$, 再利用前一推论遂有 $E_{1}\simeq E_{2}$.

作为特例, 所有特征零且基数为 $2^{\aleph_0}=|\mathbb{C}|$ (例 1.4.7) 的代数闭域都与 $\mathbb{C}$ 同构, 这在算术代数几何中是一个常用的小技巧. 按模型论的术语, 此推论相当于说特征 $p\geq0$ 的代数闭域理论 $ACF_{p}$ 是 $\kappa$-等势同构的, 其中 $\kappa$ 是任意 $>\aleph_{0}$ 的基数; 详见 [49, §6.1.1 和第 8 章].

命题 8.8.9 若 $\mathcal{C}$ 是 $L|E$ 的超越基而 $\mathcal{B}$ 是 $E|F$ 的超越基, 则 $\mathcal{B}\sqcup\mathcal{C}$ 给出 $L|F$ 的超越基, 特别地 $\mathrm{tr.}\deg(L|F)=\mathrm{tr.}\deg(L|E)+\mathrm{tr.}\deg(E|F)$.

证明 细察定义可知 $\mathcal{C}$ 在有理函数域 $F(\mathcal{B})\subset E$ 上代数无关蕴涵 $\mathcal{B}\sqcup\mathcal{C}$ 在 $F$ 上亦无关. 代数扩张的特出性 (命题 8.1.12) 蕴涵 $E(\mathcal{C})|F(\mathcal{B})(\mathcal{C})=F(\mathcal{B}\sqcup\mathcal{C})$ 是代数的, 故 $L|F(\mathcal{B}\sqcup\mathcal{C})$ 亦然. $\square$

<!-- page 335 -->

# 8.9 张量积的应用

考虑域扩张 $\Omega|F$ 的子扩张 $E|F$ 和 $E'|F$. 张量积的泛性质给出 $F$-代数的同态

$$
m:E\otimes_{F}E'\longrightarrow EE'\subset\Omega
$$

$$
x\otimes y\longmapsto xy.
$$

简单的事实: $E\underset{F}{\otimes}E'\neq\{0\}$ (注记 7.3.6).

引理 8.9.1 同态 $m$ 的核是素理想, $EE'$ 则可等同于 $\operatorname{im}(m)$ 的分式域; 当 $E|F$ 和 $E'|F$ 为代数扩张时, $\operatorname{im}(m)=EE'$.

证明 第一个断言缘于 $\mathrm{im}(m)\subset\Omega$ 是非零整环. 域复合的显式描述表明 $EE'$ 正是 $\mathrm{im}(m)$ 的分式域. 若 $E|F$ 和 $E'|F$ 为代数扩张则 $EE'|F$ 亦然, 从而任何非零元 $x\in\mathrm{im}(m)$ 之逆都落在 $F[x]$ 中, 从而 $\mathrm{im}(m)$ 已然是域. $\square$

定义 8.9.2 如果上述同态 $m$ 为单, 则称 $E|F,E'|F$ 为线性无交的.

线性无交性有初等的线性代数刻画如下, 它同时表明这和许多其它的域论性质一样, 本质上是 “有限” 的.

命题 8.9.3 以下性质等价:

(i) 子扩张 $E|F,E'|F$ 线性无交;

(ii) 任意有限个 $F$ 上线性无关的元素 $x_{1},\ldots,x_{n}\in E$ 在 $E'$ 上也线性无关;

(iii) 任意有限个 $F$ 上线性无关的元素 $y_{1},\ldots,y_{n}\in E'$ 在 $E$ 上也线性无关.

证明 基于对称性，仅须说明 $(i)\iff(ii)$. 给定线性无关元 $x_{1},\ldots,x_{n}\in E$，取 $F$-子空间 $W\subset E$ 使得 $\langle x_{1},\ldots,x_{n}\rangle\oplus W=E$. 张量积保直和，故下图的箭头 $i$ 为单射：

![](../images/52ab2df6f4b19e76d8653d5e.png)

易验证图表交换. 如 (i) 成立则 $m$ 为单射, 故底层的水平箭头亦单, 这无非是 (ii) 的改述. 反之假定 (ii) 成立. 根据张量积的构造, 任意 $E\underset{F}{\otimes}E'$ 的元素都属于一个形如 $\langle x_{1},\ldots,x_{n}\rangle\underset{F}{\otimes}E'$ 的向量子空间, 不妨设 $x_{1},\ldots,x_{n}$ 线性无关. 再次端详上图, 可知 $m$ 拉回到 $\langle x_{1},\ldots,x_{n}\rangle\underset{F}{\otimes}E'$ 为单. 因此 $m$ 为单同态. $\square$

张量积的另一个简单应用: 任两个扩域都能在某一个大扩域中作复合.

<!-- page 336 -->

命题 8.9.4 对任意域 $F$ 及域扩张 $F_{1}|F,F_{2}|F$, 总存在域扩张 $\Omega|F$ 及 $F$-嵌入 $\iota_{i}:F_{i}\hookrightarrow\Omega$ $(i=1,2)$. 特别地, 复合 $F_{1}F_{2}$ 在 $\Omega$ 中有意义.

证明 先前已提到 $F_{1}\underset{F}{\otimes}F_{2}$ 是非零 $F$-代数. 由命题 5.3.6 知它有极大理想 $\mathfrak{m}$. 于是可取 $\Omega:=(F_{1}\underset{F}{\otimes}F_{2})/\mathfrak{m}$ 及 $F$-代数的同态 $\iota_{i}:F_{i}\hookrightarrow F_{1}\underset{F}{\otimes}F_{2}\twoheadrightarrow\Omega(i=1,2)$. $\square$

以下取定域 $F$ 及其代数闭包 $\overline{F}$.

定义 8.9.5 设 $A$ 为非零的交换 $F$-代数.

若存在 $F$-代数的同构 $A\simeq\underbrace{F\times\cdots\times F}_{n\text{ 项}}=F^{n}$，其中 $n=\dim_{F}A$，则称 $A$ 为可对角化的；

◇ 若 $\overline{F}$-代数 $A\otimes_{F}\overline{F}$ (基变换, 见 §7.3) 可对角化, 则称 $A$ 为平展的.

平展一词源于代数几何, 优点之一是它对基变换封闭. 着手证明下述断言之前, 先作两条简单观察: 可对角化代数的张量积显然可对角化, 其基变换亦然.

引理 8.9.6 设 $A,B$ 为平展 $F$-代数, 则 $A\underset{F}{\otimes}B$ 亦平展. 给定任意域扩张 $L|F$ 和平展 $F$-代数 $A$, 则 $L$-代数 $A\underset{F}{\otimes}L$ 也是平展的.

证明 对于第一个断言, 命题 7.3.11 提供了 $\overline{F}$-代数的自然同构

$$
(A\underset{F}{\otimes}B)\underset{F}{\otimes}\overline{F}\simeq(A\underset{F}{\otimes}\overline{F})\underset{\overline{F}}{\otimes}(B\underset{F}{\otimes}\overline{F}),
$$

从而问题化简到 $F=\overline{F}$ 而 $A,B$ 皆可对角化的情形. 对于第二个断言, 取定 $L$ 的代数闭包 $\overline{L}$, 则 $\overline{F}$ 可以嵌入 $\overline{L}$. 命题 6.5.13 的自然同构给出

$$
(A\underset{F}{\otimes}L)\underset{L}{\otimes}\overline{L}\simeq A\underset{F}{\otimes}\overline{L}\simeq(A\underset{F}{\otimes}\overline{F})\underset{\overline{F}}{\otimes}\overline{L}
$$

将问题化简到 $F=\overline{F}$ 而 A 可对角化的情形; 这都能归为先前的观察.

对于任意域扩张 $E|F$，给定 $E$-代数的同构 $\Lambda:A_{E}:=A\underset{F}{\otimes}E\overset{}{\to}E^{n}$ 相当于给定一族 $\lambda_{1},\ldots,\lambda_{n}\in\operatorname{Hom}_{E-\operatorname{Alg}}(A_{E},E)$，使其为对偶向量空间 $A_{E}^{\vee}:=\operatorname{Hom}_{E}(A_{E},E)$ 的一组基：对应由 $\Lambda=(\lambda_{1},\ldots,\lambda_{n})$ 确定。因为 $\overline{F}|F$ 是有限子扩张之并，平展代数 $A$ 具备的同构 $A_{\overline{F}}\overset{}{\to}\overline{F}^{n}$ 总可以定义在充分大的有限子扩张 $E|F$ 上，亦即 $A_{E}$ 可对角化。

引理 8.9.7 平展 $F$-代数 $A$ 仅有有限多个子代数和理想, 而且子代数和对真理想的商仍然平展. 更精确地说, 当 $A\simeq F^{n}$ 可对角化时:

<!-- page 337 -->

◇ 子代数一一对应于无交并分解 $\{1,\ldots,n\}=I_{1}\sqcup\cdots\sqcup I_{r}$, 相应的子代数由幂等元

$$
e_{I}:=(x_{i})_{i=1}^{n},\quad x_{i}=\begin{cases}1,&i\in I\\0,&i\notin I\end{cases},\quad I=I_{1},\ldots,I_{r}
$$

生成，因而亦可对角化；

◇ 理想一一对应于子集 $I\subset\{1,\ldots,n\}$，相应的理想由 $e_{I}$ 生成，当 $I\neq\{1,\ldots,n\}$ 时商代数也是可对角化的.

证明 先处理 $A=F^{n}$ 情形. 关于理想和商的断言相对容易, 以下专注探讨子代数 $B\subset A$. 坐标投影 $e_{i}:A\to F$ $(i=1,\ldots,n)$ 限制在 $B$ 上给出 $B^{\vee}=\mathrm{Hom}_{F}(B,F)$ 的一组生成元 $\bar{e}_{i}\in\mathrm{Hom}_{F\text{-Alg}}(B,F)$, 从中拣择一组基 $\bar{e}_{i_1},\bar{e}_{i_2},\ldots,\bar{e}_{i_r}$ 便给出 $B\to F^{r}$, 故 $B$ 可对角化. 今定义 $f_{j}$ 为 $(0,\ldots,\underbrace{1}_{第j个},\ldots,0)\in F^{r}$ 在 $B\to F^{r}$ 下的原像. 如此则有 $B=F[f_{1},\ldots,f_{r}]$ 和

$$
f_{j}^{2}=f_{j},\quad\sum_{j=1}^{r}f_{j}=1,
$$

$$
j\neq k\implies f_{j}f_{k}=0;
$$

(比对模的情形 §6.12). 在 $A=F^{n}$ 中按坐标考察这组等式, 可知 $f_{1},\ldots,f_{r}$ 必来自断言中的 $\{1,\ldots,n\}=I_{1}\sqcup\cdots\sqcup I_{r}$.

在平展情形下，$-\underset{F}{\otimes}\overline{F}$ 将 $A$ 的子代数 (或理想) 映到 $A\underset{F}{\otimes}\overline{F}\simeq\overline{F}^{n}$ 的子代数 (或理想)，这是单射：因为对任何 $F$-子空间 $B\subset A$ 皆有 $(B\underset{F}{\otimes}\overline{F})\cap(A\otimes1)=B\otimes1=B$。剩下的断言化约到可对角化的情形。$\square$

我们对有限可分扩张得到精简的刻画.

命题 8.9.8 有限扩张 $E|F$ 可分当且仅当 $E$ 是平展 $F$-代数, 此时有 $F^{\mathrm{sep}}$-代数的同构 $E\underset{F}{\otimes}F^{\mathrm{sep}}\simeq(F^{\mathrm{sep}})^{[E:F]}$.

证明 设 $E$ 平展. 以命题 8.7.7 将 $E|F$ 拆为纯不可分的 $E|E^{\flat}$ 和可分的 $E^{\flat}|F$. 为证明 $E|F$ 可分不妨设 $p:=\operatorname{char}(F)>0$. 现在运用引理 8.9.7: 在同构 $E\otimes_{F}\overline{F}\hookrightarrow\overline{F}^{n}$ 下, $E^{\flat}\otimes_{F}\overline{F}$ 对应到由无交并 $\{1,\ldots,n\}=I_{1}\sqcup\cdots\sqcup I_{r}$ 确定的子代数 $B$. 设 $x\in E\otimes_{F}\overline{F}$ 对应到 $y\in\overline{F}^{n}$, 则存在 $m\gg0$ 使得 $y^{p^m}\in B$; 由于 $\overline{F}$ 中任意元素有唯一的 $p^{m}$-次方根, 从 $B$ 的显式描述可知 $y\in B$, 相应地 $x\in E^{\flat}\otimes_{F}\overline{F}$. 由于我们都在域上操作, $E^{\flat}\otimes_{F}=E\otimes_{F}\overline{F}$ 蕴涵 $E^{\flat}=E$, 故 $E|F$ 可分.

今设 $E|F$ 可分, $n:=[E:F]$. 由本原元素定理 8.5.4 不妨设 $E=F(u)\simeq F[X]/(P_{u})$, 此处 $P_{u}$ 表 $u$ 的极小多项式. 由于在 $\overline{F}$ 上 $P_{u}=\prod_{i=1}^{n}(X-\alpha_{i})$ 无重因子,

<!-- page 338 -->

置 $L:=F(\alpha_{1},\ldots,\alpha_{n})\subset F^{\mathrm{sep}}$, 中国剩余定理 5.5.2 蕴涵 $L$-代数的同构

$$
E_{L}:=E\otimes_{F}L\simeq L[X]/(\prod_{i=1}^{n}(X-\alpha_{i}))=\prod_{i=1}^{n}L[X]/(X-\alpha_{i})\simeq L^{n},
$$

从而知 $E\underset{F}{\otimes}L$ 可对角化; 那么 $F^{\mathrm{sep}}$-代数 $E\underset{F}{\otimes}F^{\mathrm{sep}}$ 亦可对角化, 故 $E$ 平展. 断言的第二部分得证. $\square$

注记 8.9.9 由此可将定理 8.5.4 的前半部化为定理 8.5.5 的特例: 可分扩张 $E|F$ 平展, 于是引理 8.9.7 蕴涵 $E|F$ 仅有有限多个中间域.

可分性与张量积的联系能够进一步拓展到无穷扩张, 甚至涵摄非代数扩张的情形.这方面主要是 MacLane 的工作, 关键是运用 Teichmüller 引入的 $p$-基. 这套理论颇为精密, 可以划作交换环论的一支, 宜待适当时机再作处理.

如果一个环没有非零的幂零元, 则称之为既约的. 显然, 既约环的子环也是既约的.

推论8.9.10 对于有限维交换非零F-代数A，下述条件等价.

(i) $A$ 是平展代数.

(ii) 对任意域扩张 $E|F$, 代数 $A_{E}$ 皆为既约.

(iii) 代数 $A_{\overline{F}}$ 既约.

(iv) 存在 $F$ 的有限可分扩张 $E_{1},\ldots,E_{n}$ ($n\geq1$) 使得 $A\simeq E_{1}\times\cdots\times E_{n}$.

证明 $(i)\Longrightarrow(ii)$: 从 $A\hookrightarrow A\underset{F}{\otimes}\overline{F}\simeq\overline{F}^{\dim A}$ 知 $A$ 既约, 由于 $A_{E}$ 是平展 $E$-代数, 同理可知 $A_{E}$ 既约.

(ii) $\Longrightarrow$ (iii) 属显然, 现证 (iii) $\Longrightarrow$ (iv). 若 $A$ 为域则 $A|F$ 可分, 这是因为对任意 $u\in A$, 子域 $F[u]\simeq F[X]/(P_{u})$ 基变换到 $\overline{F}$ 后既约, 由此可推得 $P_{u}$ 在 $\overline{F}$ 中无重根. 设若 $A$ 不是域, 则存在非零真理想 $\mathfrak{a}\subsetneq A$. 因为 $A$ 既约故 $\{0\}\neq\mathfrak{a}^{2}\subset\mathfrak{a}$; 取 $\mathfrak{a}$ 之维数极小便可保证 $\mathfrak{a}^{2}=\mathfrak{a}$. 今将证明存在幂等元 $e\in A$ 使得 $\mathfrak{a}=Ae$, 如是则有非平凡的直积分解 $A=eA\times(1-e)A$, 施递归于 $\dim_{F}A$ 便能将 $A$ 分解为可分扩张之直积.

取 $\mathfrak{a}$ 的生成元 $a_{1},\ldots,a_{m}$，则 $\mathfrak{a}^{2}=\mathfrak{a}$ 蕴涵存在矩阵 $B\in M_{m}(\mathfrak{a})$ 使 $(a_{1},\ldots,a_{m})B=(a_{1},\ldots,a_{m})$，亦即 $(a_{1},\ldots,a_{m})(1_{m\times m}-B)=0$。运用伴随矩阵与行列式的关系 (定理 7.8.2)，进一步导出

$$
\det(1-B)(a_{1},\ldots,a_{m})=(a_{1},\ldots,a_{m})(1_{m\times m}-B)(1_{m\times m}-B)^{\vee}=0.
$$

于是 $\forall i$, $\det(1-B)a_{i}=0$ (证定理 7.2.2 时用过类似技术). 然而 $\det(1-B)$ 又可表为 $1-e$ 之形, $e\in\mathfrak{a}$; 容易验证 $\forall a\in\mathfrak{a}$, $ea=a$, 因而 $Ae=\mathfrak{a}$ 而且 $e$ 是非零幂等元. 证毕.

$(iv)\Longrightarrow(i)$. 平展代数的直积仍平展, 从命题 8.9.8 即刻导出 $E_{1}|F,\ldots,E_{n}|F$ 有限可分蕴涵 $E_{1}\times\cdots\times E_{n}$ 平展. $\square$

至此，单个平展代数的结构可谓完全清楚了．读者或许要问：既然平展代数无非是

<!-- page 339 -->

可分扩张的积, 引入此概念何益? 一个理由是基变换保持平展性质 (引理 8.9.6), 寻求这种封闭性是现代数学的一个基本思想. 另一个理由则是平展 $F$-代数所成的范畴等价于有限 $\Gamma_{F}$-集范畴, 这里 $\Gamma_{F}$ 是 $F$ 的绝对 Galois 群, 配备 Krull 拓扑. 相关概念在第九章及其习题部分将有仔细解说.

# 习题

1. 证明对任意扩域 $\Omega|F$ 中的代数元 $\alpha\in\Omega$, 若 $[F(\alpha):F]$ 为奇数, 则 $F(\alpha)=F(\alpha^{2})$.

2. 设 $\alpha,\beta\in\overline{F}$ 为不可约首一多项式 $P\in F[X]$ 的根. 证明当 $\deg P>1$ 为奇数时 $\alpha+\beta\notin F$.
$\text{提示}$ 若 $c:=\alpha+\beta\in F$, 则 $P(X)$ 和 $Q(X):=(-1)^{\deg P}P(c-X)$ 有公共根, 由此证明 $P=Q$, 然后将根按 $x\leftrightarrow c-x$ 配对.

3. 对于任意特征 $p>0$ 的域 $F$, 证明完全闭包 $K:=F^{p-\infty}$ 满足于 $K^{p}=K$ (即: $K$ 是完全域), 而且若 $E$ 为完全域而 $E|F$ 为代数扩张, 则 $K|F$ 可嵌入为 $E|F$ 的子扩张.

4. (G. Elencwajg) 置 $\mathbb{F}_{2}:=\mathbb{Z}/2\mathbb{Z}$, 取双变元有理函数域 $F:=\mathbb{F}_{2}(u,v)$ 及多项式 $P:=X^{6}+uvX^{2}+u\in F[X]$. 试证:

(i) $P$ 不可约, 而且 $E:=F[X]/(P)$ 满足于 $[E:F]=6$, $[E:F]_{s}=3$; (提示用 Eisenstein 判准 (定理 5.7.17) 证明 $P$ 不可约, 然后以引理 8.4.7 计算可分次数.

(ii) 纯不可分闭包 $E^{\natural}\subset E$ 等于 $F$. $\boxed{\text{提示}}$ 仅须证 $\beta\in E$, $\beta^{2}\in F\implies\beta\in F$. 把所有项用基 $1,X,\ldots,X^{5}\mod{P}$ 展开来考察 $\beta^{2}\in F$ 何时成立.

于是此例中 $E|E^{b}$ 不可分.

5. 设 $p$ 为素数, $\mathbb{F}_{p}:=\mathbb{Z}/p\mathbb{Z}$. 考虑二元有理函数域 $K:=\mathbb{F}_{p}(X,Y)$.

(i) 验证 $K^{p}=\mathbb{F}_{p}(X^{p},Y^{p})$, $K=K^{p}(X,Y)$, 而且 $a\in K\implies[K^{p}(a):K^{p}]\leq p$.

(ii) 由命题 8.1.5 和 8.4.6 推出

$$
[K:K^{p}]=[\mathbb{F}_{p}(X,Y):\mathbb{F}_{p}(X^{p},Y)]\cdot[\mathbb{F}_{p}(X^{p},Y):\mathbb{F}_{p}(X^{p},Y^{p})]=p^{2},
$$

$$
[K:K^{p}]_{s}=[\mathbb{F}_{p}(X,Y):\mathbb{F}_{p}(X^{p},Y)]_{s}\cdot[\mathbb{F}_{p}(X^{p},Y):\mathbb{F}_{p}(X^{p},Y^{p})]_{s}=1.
$$

(iii) 验证 $\{X^{i}Y^{j}:0\leq i,j<p\}$ 构成 $K^{p}$-向量空间 $K$ 的一组基.

(iv) 证明当 $c$ 遍历 $K^{p}$ 的元素时 (无穷多个), 中间域 $K^{p}(cX+Y)$ 各各相异. $\boxed{\text{提示}}$ 假若 $c\neq c'$ 给出同样的中间域 $M$, 那么 $(c-c')X\in M$, 从而导出 $X,Y\in M$ 故 $M=K$, 由此可见矛盾.

于是 $K|K^{p}$ 是有限纯不可分扩张, 有无穷多个中间域, 并且不是单扩张; 请对比定理 8.5.5 和 8.5.4 的情形.

6. 对于任意域 $F$ 上的单变元有理函数域 $F(X)$ 及 $u:=\frac{r}{s}\in F(X)\setminus F$, 其中 $r,s\in F[X]$ 互素.

(i) 证明 $X$ 在 $F(u)$ 上是代数元, $u$ 在 $F$ 上是超越元;

<!-- page 340 -->

(ii) 引入自由变元 $Z,W$, 证明 $P(Z,W):=r(Z)-Ws(Z)$ 作为 $F[Z,W]$ 的元素不可约, 继而 $P(Z,u)$ 作为 $F(u)[Z]$ 的元素不可约;

(iii) 导出 $[F(X):F(u)]=\max\{\deg r,\deg s\}$.

7. 承上, 证明 $\operatorname{Aut}_{F}(F(X))\simeq\operatorname{PGL}(2,F):=\operatorname{GL}(2,F)/F^{\times}$, 作用方式为 $(\begin{smallmatrix}a&b\\c&d\end{smallmatrix})\cdot X=\frac{aX+b}{cX+d}$.

8. (Lüroth 定理) 证明 $F(X)|F$ 的子扩张 $K|F$ 或者是 $F$，或如上题的形式 $K=F(u)$. $\boxed{\text{提示}}$ 设 $X$ 在 $K\neq F$ 上有极小多项式 $Q(Z)=Z^{n}+u_{n-1}Z^{n-1}+\cdots+u_{0}$；取 $i$ 使得 $u=\frac{r}{s}=u_{i}\notin F$. 我们有 $Q(Z)|P(Z,u)$. 证明 $P(Z,u)\in F^{\times}Q(Z)$ 以得出 $K=F(u)$.

9. 对以下的有限扩张 $E|F$ 确定 $N_{E|F}(E^{\times})\subset F^{\times}$：

(i) $E$, $F$ 为有限域； $\boxed{\text{提示}}$ 不妨使用 Galois 理论.

(ii) $E=\mathbb{C}$, $F=\mathbb{R}$;

(iii) $E=\mathbb{Q}(\sqrt{-1})$, $F=\mathbb{Q}$.

10. 承上, 对于有限域 $E,F$ 证明 $\mathrm{Tr}_{E|F}(E)=F$.

11. 设 $F$ 为有限域, $a,b\in F^{\times}$, $c\in F$, 证明存在 $(x,y)\in F^{2}$ 使得 $ax^{2}+by^{2}=c$.

12. 令 $\sigma\in\mathrm{Aut}(\mathbb{R})$.

(i) 证明 $x\geq0\iff\sigma(x)\geq0$. 提示 $x\geq0\iff\exists y\in\mathbb{R},x=y^{2}$

(ii) 由此导出对所有有理数 $a<b$ 皆有 $\sigma([a,b])=[a,b]$.

(iii) 证明 $\sigma=\mathrm{id}_{\mathbb{R}}$.

13. 证明 $\mathrm{Aut}(\mathbb{C})$ 无穷.

14. 证明 $\mathbb{Q}$ 的有限生成扩张皆可嵌入 $\mathbb{C}|\mathbb{Q}$.

15. 构造互不同构的特征 $0$ 代数闭域 $F_{1},F_{2}$ 使得 $|F_{1}|=|F_{2}|=\aleph_{0}$.

16. 令 $A$ 为域 $F$ 上的有限维交换代数. 证明 $A$ 平展的充要条件是定义 7.8.7 中的判别式 $d_{A}\neq0$. （提示） 判别式非零当且仅当迹型式 $(x,y)\mapsto\mathrm{Tr}_{A|F}(xy)$ 非退化, 而此条件可以基变换到任意扩域上检验. 应用推论 8.6.4 和 8.9.10, 并注意到 $x\in A$ 幂零则 $\mathrm{Tr}_{A|F}(x)=0$.
