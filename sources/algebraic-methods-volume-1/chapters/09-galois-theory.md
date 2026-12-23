<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 341-380 | 第 9 章 Galois 理论 | engine: OXR API -->

<!-- page 341 -->

# 第九章 Galois 理论

Galois 理论的原初目的是研究多项式方程的解, 方法是考察根的置换. 经过 E. Artin 等人的改写, 现代视角下的 Galois 理论更应该视作域论的一个核心构件, 旨趣在于对可分正规扩张 (即 Galois 扩张) 及其自同构 (构成了 Galois 群) 的研究, 主要结果则是所谓的 Galois 对应 (定理 9.1.7, 9.2.4), 不妨将之理解为联系域论和群论性质的一部字典. 它有三种经典应用:

(a) 尺规作图问题,

(b) 代数基本定理的域论证明,

(c) 多项式方程的根式解判准.

对此三者，既有通行教材如 [58] 的珠玉在前，我们对 (a)，(c) 皆浅尝辄止，(b) 则索性划入习题；除了篇幅问题，这是考量到代数基本定理的“纯代数证明”非但是一个无望的追求（域 R 和 C 本无纯代数的定义），排斥分析工具也很难说是种健康的态度，除非这有助于彰明问题的本质或拓展视野。本章的主要目的乃是铺陈进一步研究所必需的，具有一般性和结构性的论断。正是基于这个考量，我们将把 Galois 的根式解判准（定理 9.7.3）化为 Kummer 理论的应用，并且着重处理无穷 Galois 扩张，后者是实用中必需的。

# 阅读提示

处理无穷 Galois 扩张的标准手法是引进一些简单的拓扑语汇, 称为 Galois 群上的 Krull 拓扑, 初学者可先略过, 只须留意到关于无穷 Galois 扩张的断言几乎总是以化到有限情形来处理. 关于 Kummer 理论, 最简洁的方法是引入 Galois 上同调 $H^{0}$, $H^{1}$ 和拓扑群的 Pontryagin 对偶理论来处理, 为了避免工具超载, 在 §9.6 中将采取略为迂回的办法; 无论如何处理, 实践中的技术硬核始终是所谓的 Hilbert 第 90 定理.

<!-- page 342 -->

# 9.1 有限 Galois 对应

回忆 $\text{Aut}_{F}(E)$ 表示域扩张 $E|F$ 的自同构群, $\text{Aut}(E)$ 表示域 $E$ 的自同构群. 如记 $E$ 的素域为 $\Bbbk$, 则 $\text{Aut}(E)=\text{Aut}_{\Bbbk}(E)$.

定义 9.1.1 可分正规扩张 $E|F$ 称为 Galois 扩张. 相应的 Galois 群定为 $\operatorname{Gal}(E|F):=\operatorname{Aut}_{F}(E)$.

我们习惯用 $\mathrm{Gal}(E|F)$ 的群论性质来描述 $E|F$, 例如称 $E|F$ 为交换 (或循环, 可解等) 扩张, 如果 $\mathrm{Gal}(E|F)$ 作为群是交换的 (或循环, 可解等).

铺展可分性与正规性的定义, 可知 Galois 扩张无非是一族无重根不可约多项式的分裂域. 我们马上会将之联系到自同构群, 此前需要 Galois 扩张的一些初步性质.

引理 9.1.2 Galois 扩张满足以下性质.

(i) 扩张 $L|F$ 为 Galois $\Longrightarrow$ 对任意中间域 $E$, 扩张 $L|E$ 仍为 Galois.

(ii) 设 $L|F$, $M|F$ 为 $\Omega|F$ 的子扩张, 则 $L|F$ 为 Galois $\Longrightarrow LM|M$ 为 Galois.

(iii) 在给定扩张 $\Omega|F$ 中, 任一族 Galois 子扩张之复合与交依然是 Galois 扩张.

证明 结合命题 8.3.9 (正规性) 与 8.4.10 (可分性).

以下选定代数闭包 $\overline{F}|F$. 回忆对任意正规扩张 $E|F$ 皆可嵌入 $\overline{F}$, 一旦选定嵌入, 定义-定理 8.3.4 加上引理 8.3.3 遂给出 $\mathrm{Hom}_{F}(E,\overline{F})=\mathrm{Aut}_{F}(E)$.

命题 9.1.3 对有限 Galois 扩张 $E|F$ 恒有 $|\mathrm{Gal}(E|F)|=[E:F]$.

证明 上述讨论说明 $|\operatorname{Hom}_{F}(E,\overline{F})|=|\operatorname{Gal}(E|F)|$，而可分性导致 $|\operatorname{Hom}_{F}(E,\overline{F})|=[E:F]_{s}=[E:F]$. $\square$

我们引进 Galois 理论中一对关键的操作. 对于任意扩张 $E|F$:

1. 对 $\operatorname{Aut}_{F}(E)$ 的子群 $H$, 定义其不动域为 $E^{H}:=\{x\in E:\forall\sigma\in H,\sigma(x)=x\}$, 易见 $E^{H}|F$ 是 $E|F$ 的子扩张;

2. 对于 $E|F$ 的子扩张 $K|F$ (或径称中间域), 定义 $\mathrm{Aut}_{F}(E)$ 的子群 $\mathrm{Aut}_{K}(E)$.
于是我们得到

{中间域 $K$} $\rightleftharpoons$ {子群 $H\subset\mathrm{Aut}_{F}(E)$}

$$
K|F\longmapsto\mathrm{Aut}_{K}(E)\tag{9.1}
$$

$E^{H}|F\longleftarrow H$

这对映射有以下初等性质.

<!-- page 343 -->

1. 上式两边都对 $\subset$ 构成偏序集, 而这对映射是反序的:

$$
H_{1}\subset H_{2}\implies E^{H_1}\supset E^{H_2},\quad K_{1}\subset K_{2}\implies\text{Aut}_{K_1}(E)\supset\text{Aut}_{K_2}(E).
$$

2. 我们有 $K\subset E^{\mathrm{Aut}_K(E)}$, $H\subset\mathrm{Aut}_{E^H}(E)$.

3. 群 $\operatorname{Aut}_{F}(E)$ 在映射的两边都有左作用: 在中间域上是 $(\sigma,K)\mapsto\sigma(K)$, 在子群上是共轭 $(\sigma,H)\mapsto\sigma H\sigma^{-1}$, 其中 $\sigma\in\operatorname{Aut}_{F}(E)$.

4. 承上, 对 $\sigma\in\operatorname{Aut}_{F}(E)$ 的作用有 “结构搬运” 的关系如下:

$$
\text{Aut}_{\sigma(K)}(E)=\sigma\text{Aut}_{K}(E)\sigma^{-1},\quad E^{\sigma H\sigma^{-1}}=\sigma(E^{H}).
$$

引理 9.1.4 对于 Galois 扩张 $E|F$ 有 $E^{Gal(E|F)}=F$，而且映射 $K\mapsto Aut_{K}(E)=Gal(E|K)$ 是单射.

证明 第一部分的要点在于证明 $E^{\mathrm{Gal}(E|F)}\subset F$. 令 $x\in E^{\mathrm{Gal}(E|F)}$, 极小多项式照例记作 $P_{x}\in F[X]$. 正规性确保 $P_{x}$ 在 $E$ 中分解为一次因式, 可分性确保其中无重根. 对于任一根 $y\in E$, 存在 $F$-嵌入 $\iota:F(x)\to F(y)\subset E$ 映 $x$ 为 $y$, 以命题 8.3.6 延拓 $\iota$ 为 $\sigma\in\mathrm{Gal}(E|F)$. 根据假设立得 $y=\sigma(x)=x$, 故 $\deg P_{x}=1$ 而 $x\in F$.

已知 $E|K$ 仍为 Galois, 第一部分给出 $E^{\mathrm{Gal}(E|K)}=K$, 于是 $K\mapsto\mathrm{Gal}(E|K)$ 是单射. $\square$

引理 9.1.5 承上, 对任何中间域 $K$ 和 $\sigma\in\operatorname{Gal}(E|F)$, 有

$$
\mathrm{Gal}(E|\sigma K)=\sigma\mathrm{Gal}(E|K)\sigma^{-1},
$$

而 $\operatorname{Gal}(E|K)\lhd\operatorname{Gal}(E|F)$ 当且仅当 $K|F$ 是 Galois 扩张.

证明 早先已经观察到所示等式. 由于 $K\mapsto$ Gal$(E|K)$ 是单射而 $\sigma$ 可任取, Gal$(E|K)\triangleleft$ Gal$(E|F)$ 当且仅当对每个 $\sigma$ 皆有 $\sigma(K)=K$, 这又等价于 $K|F$ 正规 (推论 8.3.7). 另一方面可分扩张的子扩张亦可分 (命题 8.4.10), 故条件也等价于 $K|F$ 是 Galois 扩张.口是公有

当 $[E:F]$ 无穷时引理 9.1.4 的映射非满. 本节旨在对有限 Galois 扩张证明 (9.1) 确为双射.

引理 9.1.6 (E. Artin) 设 $E$ 为域, $H$ 是 $\mathrm{Aut}(E)$ 的有限子群, 则 $E|E^{H}$ 是 Galois 扩张, 而且 $\mathrm{Gal}(E|E^{H})=H$.

证明 首务是证明 $E|E^{H}$ 为 Galois 扩张. 让 $\operatorname{Aut}(E)$ 透过作用于系数作用在多项式环 $E[X]$ 上, 则有性质 $\sigma(f_{1}\pm f_{2})=\sigma(f_{1})\pm\sigma(f_{2})$, $\sigma(f_{1}f_{2})=\sigma(f_{1})\sigma(f_{2})$ 等等. 令 $x\in E$, 置 $\mathcal{O}:=\{\tau(x):\tau\in H\}$ 和 $Q_{x}:=\prod_{y\in\mathcal{O}}(X-y)$, 于是 $Q_{x}\in E[X]^{H}=E^{H}[X]$ 而且

<!-- page 344 -->

$Q_{x}(x)=0$. 因为 $Q_{x}$ 在 $E$ 上分解为一次因子且无重根，由此知 $E|E^{H}$ 是可分正规扩张. 一并注意到 $\deg Q_{x}=|\mathcal{O}|\leq|H|$.

剩下部分的关键在于确立不等式

$$
\left[E:E^{H}\right]\leq|H|.\tag{9.2}
$$

上段论证表明 $x\in E\Longrightarrow[E^{H}(x):E^{H}]\leq|H|$. 取 $x\in E$ 使 $[E^{H}(x):E^{H}]$ 尽可能大,若 $E=E^{H}(x)$ 即得 (9.2); 设若不然, 取 $y\in E\smallsetminus E^{H}(x)$ 则有

$$
E^{H}(x,y)\supsetneq E^{H}(x)\supset E^{H}.
$$

由于 $E|E^{H}$ 可分，运用定理 8.5.4 可将 $E^{H}(x,y)$ 写成 $E^{H}(z)$ 形式，$z\in E$，如此则 $[E^{H}(z):E^{H}]>[E^{H}(x):E^{H}]$ 与 $x$ 的选取相悖.

回忆 $H\subset\mathrm{Gal}(E|E^{H})$, 综合以上结果得到 $E|E^{H}$ 有限, 且

$$
[E:E^{H}]\overset{(9.2)}{\leq}|H|\leq|\mathrm{Gal}(E|E^{H})|\overset{\because\text{命题 9.1.3}}{\s}=[E:E^{H}].
$$

于是等号处处成立，$H=\mathrm{Gal}(E|E^{H})$.

定理 9.1.7 (有限 Galois 对应) 设 $E|F$ 是有限 Galois 扩张, 则 (9.1) 给出互逆的双射

{中间域 $K$} $\rightleftharpoons$ {子群 $H\subset\mathrm{Gal}(E|F)$}

$$
K|F\longmapsto\mathrm{Gal}(E|K)
$$

$$
E^{H}|F\leftarrow H
$$

并满足以下性质:

(i) 反序: $H_{1}\subset H_{2}\iff E^{H_1}\supset E^{H_2}$ 且 $K_{1}\subset K_{2}\iff\operatorname{Aut}_{K_1}(E)\supset\operatorname{Aut}_{K_2}(E)$.

(ii) 双射对于 $\operatorname{Gal}(E|F)$ 在两边的左作用是等变的, 并且给出正规子群 $H\triangleleft\operatorname{Gal}(E|F)$ 和 Galois 子扩张 $K|F$ 的一一对应.

(iii) 对任何中间域 $K$ 皆有双射

$$
\mathrm{Gal}(E|F)/\mathrm{Gal}(E|K)\xrightarrow{\sim}\mathrm{Hom}_{F}(K,E)
$$

$$
\sigma\cdot\mathrm{Gal}(E|K)\longmapsto\sigma|_{K},
$$

而且 $(\mathrm{Gal}(E|F):\mathrm{Gal}(E|K))=[K:F]$. 当 $K|F$ 是 Galois 扩张时, 上式导出

<!-- page 345 -->

群同构

$$
\text{Gal}(E|F)/\text{Gal}(E|K)\to\text{Gal}(K|F).
$$

特别地, $|\mathrm{Gal}(E|F)|=[E:F]$.

证明 综合引理 9.1.4, 9.1.6 可见 (9.1) 确实给出互逆双射. 反序性质 (i) 已知, 而 (ii) 是引理 9.1.5 的复述.

至于 (iii), $\sigma,\sigma'\in\operatorname{Gal}(E|F)$ 在 $K$ 上的限制相同当且仅当 $\sigma^{-1}\sigma'|_{K}=\mathrm{id}_{K}$, 是以有单射 $\operatorname{Gal}(E|F)/\operatorname{Gal}(E|K)\to\operatorname{Hom}_{F}(K,E)$. 另一方面, 任何 $\operatorname{Hom}_{F}(K,E)$ 的元素都能延拓到 $\operatorname{Gal}(E|F)$ (命题 8.3.6), 故得双射.

为了证明 $\operatorname{Hom}_{F}(K,E)$ 的基数为 $[K:F]=[K:F]_{s}$, 我们取定代数闭包 $\overline{F}|E$ 并观察到 $\operatorname{Hom}_{F}(K,E)=\operatorname{Hom}_{F}(K,\overline{F})$: 这是推论 8.3.7 对扩张塔 $\overline{F}|E|K|F$ 的简单应用.

当 $K|F$ 为 Galois 扩张时, 推论 8.3.7 对扩张塔 $E|K|K|F$ 给出 $\mathrm{Hom}_{F}(K,E)=\mathrm{Hom}_{F}(K,K)=\mathrm{Gal}(K|F)$; 由此立见 $\sigma\mapsto\sigma|_{K}$ 是群同态. 明所欲证. $\square$

有限 Galois 对应实际是无穷情形的基础, 我们把一般的证明和进一步的性质安排在 §9.2 处理.

例 9.1.8 重拾例 8.3.11 中 $X^{3}-2\in\mathbb{Q}[X]$ 的分裂域 $\mathbb{Q}(\sqrt[3]{2},\omega)$，注意到 $\omega$ 在 $\mathbb{Q}$ 上的极小多项式为 $X^{2}+X+1$。绘制域图：

![](../images/11d85d8b10f5fe54881e0540.png)

因为 $[\mathbb{Q}(\sqrt[3]{2},\omega):\mathbb{Q}(\omega)]\leq3$，而 $2=[\mathbb{Q}(\omega):\mathbb{Q}]$ 和 $3=[\mathbb{Q}(\sqrt[3]{2}):\mathbb{Q}]$ 都得整除 $[\mathbb{Q}(\sqrt[3]{2},\omega):\mathbb{Q}]$，唯一的可能是 $[\mathbb{Q}(\sqrt[3]{2},\omega):\mathbb{Q}]=6$。因之 $G:=\mathrm{Gal}(\mathbb{Q}(\sqrt[3]{2},\omega)|\mathbb{Q})$ 是 6 阶群。任意 $\sigma\in G$ 的作用方式为 $\omega\mapsto\omega^{\pm1}$，$\sqrt[3]{2}\mapsto\omega^{k}\sqrt[3]{2}$ ($k=0,1,2$)，并且 $\sigma$ 完全由 $(\pm,k)$ 确定，至多有 6 种选取，于是每组 $(\pm,k)$ 都能在 $G$ 中实现。

一般来说, 可分多项式的分裂域的 Galois 群能嵌入为根集的对称群; 既然 $|G|=6=3!$, 现在可以等同 $G$ 与根集 $\{\sqrt[3]{2},\omega\sqrt[3]{2},\omega^{2}\sqrt[3]{2}\}$ 上的对称群 $\mathfrak{S}_{3}$. 列举子群并考量这

<!-- page 346 -->

些子群所固定的元素, 应用定理 9.1.7 立得反序对应:

![](../images/4515ed43fc0eca5a2991cf31.png)

对应的子群和中间域置于相同位置, 并以连线表示包含关系, 两侧的包含关系是上下颠倒的. 三个中间域 $\mathbb{Q}(\omega^{k}\sqrt[3]{2})$ $(k=0,1,2)$ 两两共轭, 这从群论一面看应该是明显的.

# 9.2 无穷 Galois 对应

在探讨无穷 Galois 扩张的 Galois 群时, 引入拓扑群的语言 (定义 4.10.1 及其后讨论) 是格外方便的.

定义 9.2.1 (Krull 拓扑) 对于 Galois 扩张 $E|F$, 赋予 $\mathrm{Gal}(E|F)$ 拓扑结构, 使得它在任意元素 $\sigma$ 处的一组邻域基为

$\sigma\operatorname{Gal}(E|K),\quad K|F:$ 有限 Galois 子扩张.

称之为 $\mathrm{Gal}(E|F)$ 上的 Krull 拓扑.

◇ 直观地把握, Krull 拓扑的效果相当于说: “当存在充分大的有限 Galois 子扩张 $K|F$ 使得 $\sigma|_{K}=\tau|_{K}$ 时, $\sigma$ 充分接近 $\tau$.”

◇ 由于 $\mathrm{Gal}(E|K)$ 是正规子群 (引理 9.1.5), 定义也可以用 $\mathrm{Gal}(E|K)\sigma$ 改述.

◇ 邻域基须对有限交封闭, 这点由 $\mathrm{Gal}(E|K)\cap\mathrm{Gal}(E|K')=\mathrm{Gal}(E|KK')$ 确保, 因为引理 9.1.2 断言 $KK'|F$ 依然是有限 Galois 扩张.

对于任何有限子扩张 $L|F$, 总可取 $L$ 在 $E$ 中的正规闭包 $L'\supset L$ (定义 8.3.10, $L'|F$ 仍有限), 那么 $\operatorname{Gal}(E|L')\subset\operatorname{Gal}(E|L)$, 因此邻域基也可以取作 $\sigma\operatorname{Gal}(E|L)$ 之形, 其中 $L|F$ 取遍有限子扩张.

◇ 由 Krull 拓扑的定义易见取逆映射是连续的：这将邻域 $\sigma\operatorname{Gal}(E|K)$ 映至 $\operatorname{Gal}(E|K)\sigma^{-1}=\sigma^{-1}\operatorname{Gal}(E|K)$；类似地，乘法映 $\sigma\operatorname{Gal}(E|K)\times\tau\operatorname{Gal}(E|K)$ 为 $\sigma\tau\operatorname{Gal}(E|K)$，因此也连续。于是 $\operatorname{Gal}(E|K)$ 确实是拓扑群。

<!-- page 347 -->

引理 9.2.2 对任意 Galois 扩张 $E|F$，拓扑群 $\mathrm{Gal}(E|F)$ 是定义 4.10.5 下的 pro-有限群，确切地说，存在拓扑群的自然同构

$$
\operatorname{Gal}(E|F)\xrightarrow{\sim}\underset{K|F:\text{ 有限 }}{\varprojlim}\operatorname{Gal}(K|F).
$$

证明中会回顾极限 $\varprojlim_{K}\mathrm{Gal}(K|F)$ 的拓扑结构.

证明 回忆命题 8.1.12: $E|F$ 是有限子扩张 $L|F$ 之并; 若以 $L$ 的正规闭包 $K$ 代之, 还能进一步表 $E|F$ 为有限 Galois 子扩张 $K|F$ 之并. 正规扩张的性质和引理 8.3.3 蕴涵限制映射 $\sigma\mapsto\sigma|_{K}$ 给出同态 $\operatorname{Gal}(E|F)\to\operatorname{Gal}(K|F)$. 综上, 给定 $\sigma\in\operatorname{Gal}(E|F)$ 相当于给定一族 $\sigma_{K}\in\operatorname{Gal}(K|F)$, 使之满足兼容性 $K^{\prime}\supset K\implies\sigma_{K^\prime}|_{K}=\sigma_{K}$; 用投射极限的语言来说便是群同构

$$
\operatorname{Gal}(E|F)\xrightarrow{\sim}\varprojlim_{\substack{K|F:\text{有限}\\\text{Galois 子扩张}}}\operatorname{Gal}(K|F)
$$

$$
\sigma\longmapsto(\sigma|_{K})_{K}
$$

极限中的转移同态是限制映射 $\operatorname{Gal}(K|F)\to\operatorname{Gal}(K|F)$，其中 $K'\supset K$；此同构之逆映 $(\sigma_{K})_{K}$ 为 $x\mapsto\sigma_{K}(x)$，其中 $K|F$ 是包含 $x\in E$ 的任意有限 Galois 子扩张。将同构之右式嵌入积空间 $\prod_{K}\operatorname{Gal}(K|F)$，每个 $\operatorname{Gal}(K|F)$ 配备离散拓扑，则右式便是定义 4.10.5 中的 pro-有限群。另一方面，我们已在引理 4.10.4 探讨过 pro-有限群在 1 处的一族邻域基：对于右式，这无非是

$$
U_{L}:=\ker\left[p_{L}:\underleftarrow{K}\lim_{K}\mathrm{Gal}(K|F)\longrightarrow\mathrm{Gal}(L|F)\right].
$$

注意这里不必再取有限交，因为 $U_{L}\cap U_{M}=U_{LM}$；此外 $U_{L}$ 在同构下对应于 $\mathrm{Gal}(E|L)=\{\sigma\in\mathrm{Gal}(E|F):\sigma|_{L}=\mathrm{id}_{L}\}$。既然单位元的邻域基确定群的拓扑结构，于是 $\mathrm{Gal}(E|F)\xrightarrow{\sim}\lim_{K}\mathrm{Gal}(K|F)$ 是同胚。明所欲证。 $\square$

引理9.2.3 拓扑群 $G:=\mathrm{Gal}(E|F)$ 满足以下性质

(i) $G$ 是 Hausdorff 紧空间, 并且当 $E|F$ 有限时带有离散拓扑;

(ii) 对任意有限子扩张 $L|F$, 子群 $\mathrm{Gal}(E|L)$ 为开;

(iii) 任何开子群 $H$ 也是闭的, 并满足 $(G:H)<\infty$;

(iv) 对任意子扩张 $L|F$, 子群 $\mathrm{Gal}(E|L)$ 为闭;

(v) 若赋予 $E$ 离散拓扑, 则作用映射 $\mathrm{Gal}(E|F)\times E\to E$ 是连续的.

<!-- page 348 -->

证明 定理 4.10.6 说明 pro-有限群总是紧 Hausdorff 的, 有限集上的 Hausdorff 拓扑必然离散, 这就证明了 (i). 引理 4.10.3 即刻给出 (iii).

为了证明 (ii), 先注意到对任意 $x\in E$, 稳定化子群 $\mathrm{Stab}_{G}(x)=\{\sigma\in G:\sigma(x)=x\}$ 是开的, 这是因为 $F(x)$ 必包含于一个有限 Galois 子扩张 $K|F$ (例如其正规闭包), 所以 $\mathrm{Stab}_{G}(x)$ 包含开子群 $\mathrm{Gal}(E|K)$, 故 $\mathrm{Stab}_{G}(x)$ 为开 (仍用引理 4.10.3). 现将有限扩张 $L|F$ 写作 $L=F(x_{1},\ldots,x_{n})$, 则 $\mathrm{Gal}(E|L)=\bigcap_{i=1}^{n}\mathrm{Stab}_{G}(x_{i})$ 也是开子群.

对于 (iv), 设 $L|F$ 为任意子扩张, 则 $\operatorname{Gal}(E|L)=\bigcap_{x\in L}\operatorname{Stab}_{G}(x)$, 每个 $\operatorname{Stab}_{G}(x)$ 都是既开又闭的, 因而 $\operatorname{Gal}(E|L)$ 是闭子群.

最后证明 (v): 若 $(\sigma,x)\in\mathrm{Gal}(E|F)\times E$，则开集 $\mathrm{Stab}_{G}(x)\times\{x\}$ 映到开集 $\{x\}.$□

一切工具就绪, 可以陈述本节的主要结果.

定理 9.2.4 (无穷 Galois 对应) 设 $E|F$ 是 Galois 扩张, 则 (9.1) 给出互逆的双射

{中间域 $K$} $\rightleftharpoons$ {闭子群 $H\subset\mathrm{Gal}(E|F)$}

$$
K|F\longmapsto\mathrm{Gal}(E|K)
$$

$E^{H}|F\longleftarrow H$

并满足以下性质:

(i) 反序: $H_{1}\subset H_{2}\iff E^{H_1}\supset E^{H_2}$ 且 $K_{1}\subset K_{2}\iff\operatorname{Aut}_{K_1}(E)\supset\operatorname{Aut}_{K_2}(E)$.

(ii) 双射对于 $\operatorname{Gal}(E|F)$ 在两边的左作用是等变的, 并且给出正规闭子群 $H\lhd\operatorname{Gal}(E|F)$ 和 Galois 子扩张 $K|F$ 的一一对应.

(iii) 对任何中间域 $K$ 皆有双射

$$
\text{Gal}(E|F)/\text{Gal}(E|K)\xrightarrow{\sim}\text{Hom}_{F}(K,E)
$$

$$
\sigma\cdot\mathrm{Gal}(E|K)\longmapsto\sigma|_{K};
$$

当 $K|F$ 是 Galois 扩张时, 上式导出拓扑群的同构

$$
\text{Gal}(E|F)/\text{Gal}(E|K)\to\text{Gal}(K|F),
$$

其中左式赋予商拓扑.

(iv) 开子群对应到有限子扩张.

当 $E|F$ 有限时 Krull 拓扑为离散, 一切回归于定理 9.1.7.

<!-- page 349 -->

证明 对比定理 9.1.7 的论证, 无穷情形的主要差别在于要对闭子群 $H$ 证明

$$
\text{Gal }(E|E^{H})=H.
$$

包含关系 $\supset$ 已知. 今设 $\sigma\in\operatorname{Gal}(E|E^{H})$, 对任意有限 Galois 子扩张 $K|F$, 置

$$
\overline{H}:=\operatorname{im}[H\to\operatorname{Gal}(K|F)],
$$

$$
\sigma|_{K}\in\text{Gal }(K|K\cap E^{H})=\text{Gal }(K|K^{\overline{H}}).
$$

有限 Galois 对应遂给出 $\sigma|_{K}\in\overline{H}$. 易言之, $\sigma$ 的开邻域 $\sigma\operatorname{Gal}(E|K)$ 与 $H$ 有交. 因为 $K$ 可任取而 $H$ 为闭子集, 从此导出 $\sigma\in H$.

性质 (i), (ii), (iii) 的推导和有限情形完全相同, 以下略说 (iii) 中的拓扑性质: 当 $K|F$ 是 Galois 扩张时, 有限情形的论证给出群同构 $\operatorname{Gal}(E|F)/\operatorname{Gal}(E|K)\xrightarrow{\sim}\operatorname{Gal}(K|F)$; 因为紧空间的商仍紧, 而从紧空间到 Hausdorff 空间的连续双射必为同胚 (常识, 见 [57, 推论 7.2.9]), 此同构是拓扑群的同构.

最后处理 (iv). 已知开子群 $H\subset\mathrm{Gal}(E|F)$ 也是闭的, 并且 $(G:H)$ 有限, 因此形如 $H=\mathrm{Gal}(E|L)$. 上述性质蕴涵 $[L:F]_{s}=|\mathrm{Hom}_{F}(L,E)|=(G:H)$ 有限, 假若 $[L:F]$ 无穷, 则 $L|F$ 必包含一列严格递增的有限子扩张 $L_{0}\subsetneq L_{1}\subsetneq\cdots$; 然而可分性保证 $[L_{i}:F]=[L_{i}:F]_{s}\leq[L:F]_{s}$, 矛盾. $\square$

推论 9.2.5 (基变换) 取定扩域 $\Omega|F$，设 $L|F$ 是其中的 Galois 扩张而 $M|F$ 是任意子扩张，则 $LM|M$ 也是 Galois 扩张，并且有拓扑群的同构

$$
\text{Gal}(LM|M)\xrightarrow{\sim}\text{Gal}(L|L\cap M)\subset\text{Gal}(L|F)\sigma\longmapsto\sigma|_{L}.
$$

证明 引理 9.1.2 蕴涵 $LM|M$ 也是 Galois 扩张. 如果 $\sigma\in\operatorname{Gal}(LM|M)$, 则因为 $LM$ 的元素总能表成 $\frac{x_{1}y_{1}+\cdots+x_{n}y_{n}}{u_{1}v_{1}+\cdots+u_{m}v_{m}}$, 其中 $x_{i},u_{j}\in L$, $y_{i},v_{j}\in M$, 因此 $\sigma|_{L}=\operatorname{id}_{L}$ 蕴涵 $\sigma=\operatorname{id}_{LM}$. 所示同态是单射.

兹断言限制同态 $\mathrm{Gal}(LM|M)\to\mathrm{Gal}(L|L\cap M)$ 连续。为此只须考虑 $1$ 的邻域。若 $K|L\cap M$ 是 $L|L\cap M$ 的有限子扩张，那么 $KM|M$ 亦有限，而且故开子集 $\mathrm{Gal}(LM|KM)\subset\mathrm{Gal}(LM|M)$ 映入给定的开子集 $\mathrm{Gal}(K|L\cap M)\subset\mathrm{Gal}(L|L\cap M)$。

于是限制同态映紧群 $\operatorname{Gal}(LM|M)$ 为闭子群 $H\subset\operatorname{Gal}(L|F)$. 下面证明 $L^{H}=L\cap M$. 显然 $L\cap M\subset L^{H}$. 今假设 $x\in L^{H}$, 它作为 $LM$ 的元素被 $\operatorname{Gal}(LM|M)$ 固定, 定理 9.2.4 于是给出 $x\in M$. 综上, $H=\operatorname{Gal}(L|L\cap M)$. 最后, $\operatorname{Gal}(LM|M)\to\operatorname{Gal}(L|L\cap M)$ 是拓扑空间的连续双射, 由前述的拓扑常识可知它必为同胚. $\square$

推论 9.2.6 考虑 $\Omega|F$ 的 Galois 子扩张 $E|F,E'|F$. 此时 $EE'|F$ 也是 Galois 扩张, 并

<!-- page 350 -->

且有拓扑群之间的单同态

$$
\mathrm{Gal}(EE'|F)\longrightarrow\mathrm{Gal}(E|F)\times\mathrm{Gal}(E'|F)
$$

$$
\sigma\longmapsto(\sigma|_{E},\sigma|_{E'});
$$

若 $E\cap E'=F$ 则为同构.

证明 引理 9.1.2 蕴涵 $EE'|F$ 也是 Galois 扩张. 所示同态的连续性是明白的, 单性也可以用之前办法来证明. 今假设 $E\cap E'=F$. 分别施前一推论于

$$
\mathrm{Gal}(E'E|E)\to\mathrm{Gal}(E'|E'\cap E),\quad\mathrm{Gal}(EE'|E')\to\mathrm{Gal}(E|E\cap E')
$$

可知 $\{1\}\times\mathrm{Gal}(E'|F)$ 和 $\mathrm{Gal}(E|F)\times\{1\}$ 都在落在同态的像里, 满性于焉确立. 使用拓扑常识导出此时 $\mathrm{Gal}(EE'|F)\to\mathrm{Gal}(E|F)\times\mathrm{Gal}(E'|F)$ 实为同胚. $\square$

域 $F$ 的可分闭包 $F^{sep}|F$ 是正规扩张, 因而是 Galois 扩张, 而且它在 Galois 扩张中是极大的: 任何 Galois 扩张 $E|F$ 都能嵌入 $F^{sep}|F$ (见定义 8.4.11 及其后讨论). 相应的 Galois 群

$$
\Gamma_{F}:=\mathrm{Gal}(F^{\mathrm{sep}}|F)+\mathrm{Krull}拓扑
$$

称为 $F$ 的绝对 Galois 群, 它在同构意义下无关 $F^{\mathrm{sep}}$ 的选取. 当 $F=\mathbb{Q}$ 或其有限扩张 (称为数域) 时, $\Gamma_{F}$ 迄今仍是一个神秘的对象, 也是代数数论, 算术代数几何等领域探究的主要目标之一; 这方面任何一般性结果都弥足珍贵. 以下的 Neukirch-内田定理 (1969, 1976) 是一个著名例子, 它也是所谓远交换几何的基石之一.

定理 9.2.7 (J. Neukirch, 内田兴二) 设 $F_{1},F_{2}$ 为数域, 取定代数闭包 $\overline{F_{1}},\overline{F_{2}}$. 任何拓扑群的同构 $\psi:\Gamma_{F_1}\overset{\sim}{\to}\Gamma_{F_2}$ 都源自唯一的域同构 $\sigma$ 如下:

$$
\begin{array}{ccc}\overline{F_{1}}&\xrightarrow[\sim]{\sigma}\overline{F_{2}}&\\\uparrow&&\uparrow\\F_{1}&\xrightarrow[\sigma|_{F_1}]{}\,F_{2}&\end{array}\qquad\psi(g)=\sigma\circ g\circ\sigma^{-1};
$$

作为推论, 数域由其绝对 Galois 群所确定, 精确到同构.

该定理仅探讨两个绝对 Galois 群之间的同构, 至于如何从一个给定的 pro-有限群 $\Gamma$ 具体地构造数域 $F$, 则是另一个深具算术意蕴的问题, 望月新一为此开创的技术是引人瞩目的, 可参看他的工作 [33].

言归正传, 下面来澄清一般正规扩张的结构.

定理 9.2.8 设 $E|F$ 为正规扩张, 则

◇$E|E^{\mathrm{Aut}_F(E)}$ 是 Galois 扩张；

<!-- page 351 -->

◇$E^{Aut_F(E)}$ 等于 $F$ 在 $E$ 中的纯不可分闭包 $E^{a}$;

◇$E|E^{\mathrm{Aut}_F(E)}$ 的 Galois 群等于 $\mathrm{Aut}_{F}(E)$.

证明 先处理第一条. 设 $x\in E$，仿照引理 9.1.6 的办法定义 $\mathcal{O}:=\{\tau(x):\tau\in\mathrm{Aut}_{F}(E)\}$，这是 $\{y\in E:P_{x}(y)=0\}$ 的子集，因而 $\mathcal{O}$ 有限. 定义 $Q_{x}:=\prod_{y\in\mathcal{O}}(X-y)$，则 $Q_{x}\in E[X]^{\mathrm{Aut}_F(E)}=E^{\mathrm{Aut}_F(E)}[X]$ 满足于 $Q_{x}(x)=0$。显然 $E$ 是所有 $Q_{x}$ 的分裂域. 因为 $Q_{x}$ 在 $E$ 上分解为一次因子且无重根，故 $E|E^{\mathrm{Aut}_F(E)}$ 为 Galois 扩张.

现证第二条. 因为 $E^{\natural}$ 的元素相对于 $F$ 的极小多项式仅有一个根, 于是 $E^{\natural}\subset E^{\mathrm{Aut}_F(E)}$. 另一方面, 对任意 $x\in E^{\mathrm{Aut}_F(E)}$, 正规性确保其极小多项式 $P_{x}\in F[X]$ 在 $E$ 上分解为一次因子; 对每个根 $y$ 都存在 $\sigma\in\mathrm{Aut}_{F}(E)$ 使得 $y=\sigma(x)=x$, 于是 $[F(x):F]_{s}=1$. 因为 $x$ 可任取故 $E^{\mathrm{Aut}_F(E)}\subset E^{\natural}$.

纯不可分性蕴涵 $\mathrm{Aut}_{F}(E)$ 在 $E^{\natural}$ 上的作用平凡, 故 $\mathrm{Gal}(E|E^{\mathrm{Aut}_F(E)})=\mathrm{Aut}_{F}(E)$. $\square$ 特别地, 正规扩张 $E|F$ 拆为两段: 先是纯不可分扩张 $E^{\mathrm{Aut}_F(E)}|F$, 继而是 Galois 扩张 $E|E^{\mathrm{Aut}_F(E)}$. 命题 8.7.8 蕴涵 $E=E^{b}E^{\natural}$.

作为一则应用, 我们得到代数闭包的如下刻画.

命题 9.2.9 设 $E|F$ 是代数扩张, 若每个非常数多项式 $P\in F[X]$ 在 $E$ 中皆有根, 则 $E$ 是代数闭域.

证明 将 $E$ 嵌入 $F$ 的代数闭包 $\overline{F}$. 基于引理 8.2.6, 仅须对每个非常值多项式 $Q\in F[X]$ 在 $\overline{F}$ 中的分裂域 $K$ 证明 $K\subset E$. 根据上述讨论, $K=K^{\flat}K^{\natural}$, 于是仅须分别处理 $K|F$ 可分与纯不可分两种情形.

1. 考虑 $K|F$ 可分的情形, 定理 8.5.4 断言存在 $u\in K$ 使 $K=F(u)$. 按条件极小多项式 $P_{u}$ 在 $E$ 中有根 $v$, 于是存在 $\sigma\in Hom_{F}(K,\overline{F})$ 使得 $\sigma(u)=v$. 正规性确保 $K=\sigma(K)=\sigma(F(u))=F(v)\subset E$.

2. 当 $K|F$ 纯不可分时, 设 $p:=\operatorname{char}(F)>0$. 令 $x\in K$, 其极小多项式 $P_{x}$ 按条件在 $E$ 中有根, 而纯不可分性质蕴涵 $P_{x}$ 在 $\overline{F}$ 中恰有一根. 综之 $x\in E$.

明所欲证.

# 9.3 有限域

一旦掌握了代数扩张和 Galois 对应的基本工具, 推导有限域的理论可谓势如破竹.

首先注意到任何有限域 $F$ 都具有特征 $p>0$, 否则特征零将导致 $\mathbb{Q}$ 嵌入为 $F$ 的素子域. 以下取定素数 $p$. 如不另作说明, 以下论及的域同构, 嵌入和分裂域都作为 $\mathbb{F}_{p}$ 的扩域来理解.

<!-- page 352 -->

定理 9.3.1 任何特征 $p$ 的有限域 $F$ 都是 $\mathbb{F}_{p}:=\mathbb{Z}/p\mathbb{Z}$ 的有限扩张, $|F|=p^{[F:\mathbb{F}_p]}$. 进一步, 对任意 $q=p^{m}$ ($m\geq1$), 在同构意义下存在唯一的有限域 $F$ 使得 $|F|=q$, 记作 $\mathbb{F}_{q}$; 它是 $\mathbb{F}_{p}$ 的 Galois 扩张, 等于 $X^{q}-X\in\mathbb{F}_{p}[X]$ 的分裂域, 并且其元素皆满足 $x^{q}=x$.

证明 特征 $p$ 意谓 $F$ 是 $\mathbb{F}_{p}$ 的扩域，因而 $|F|=|\mathbb{F}_{p}|^{[F:\mathbb{F}_p]}=p^{[F:\mathbb{F}_p]}$。现在给定 $m\geq1$，我们说明如何构造有限域 $F$ 满足 $|F|=p^{m}=:q$。考虑 $X^{q}-X\in\mathbb{F}_{p}[X]$ 的分裂域 $F$。利用公式 $(x+y)^{q}=x^{q}+y^{q}$（见（5.3）可推出根集 $\{x\in F:x^{q}=x\}$ 构成 $F$ 的子域，它自动包含 $\mathbb{F}_{p}$ 作为素子域，因此分裂域 $F$ 恰是 $X^{q}-X$ 的根集。另一方面，$(X^{q}-X)^{\prime}=qX-1=-1\in\mathbb{F}_{q}^{\times}$ 和引理 8.4.2 蕴涵 $X^{q}-X$ 无重根，因此 $|F|=q$ 且 $F|\mathbb{F}_{p}$ 可分；特别地，$F|\mathbb{F}_{p}$ 是 Galois 扩张。

最后说明所有满足 $|F|=q$ 的域 $F$ 都是 $X^{q}-X$ 的分裂域, 如此便由分裂域的唯一性完成证明. 因为 $|F^{\times}|=q-1$, 命题 4.2.11 表明所有 $x\in F^{\times}$ 皆满足 $x^{q-1}=1$, 因之所有 $x\in F$ 都满足 $x^{q}=x$; 于是 $X^{q}-X$ 在 $F$ 中分解为一次因式 $\prod_{x\in F}(X-x)$, 其根集等于 $F$, 故 $F$ 正是分裂域. $\square$

注记 9.3.2 (Fermat 小定理) 对最简单的有限域 $\mathbb{F}_{p}=\mathbb{Z}/p\mathbb{Z}$，定理给出以下的同余等式：对所有 $x\in\mathbb{Z}$ 皆有 $x^{p}\equiv x\pmod{p}$，而当 $x$ 与 $p$ 互素时 $x^{p-1}\equiv1\pmod{p}$。这无非是数论中的 Fermat 小定理。当然它有更初等的证明。

观察到定理 9.3.1 的三条直接结论. 选定 $q=p^{m}$ 如上.

1. 对任意 $n\in\mathbb{Z}_{\geq1}$, 存在域嵌入 $\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^n}$. 这是因为 $\mathbb{F}_{q}$ (或 $\mathbb{F}_{q^n}$) 是 $\mathbb{F}_{p}$ 上多项式 $X^{q}-X$ (或 $X^{q^n}-X$) 的分裂域, 然而 $q-1\mid q^{n}-1$ 蕴涵 $X^{q}-X\mid X^{q^n}-X$, 故分裂域的唯一性导致存在 $\mathbb{F}_{p}$-嵌入 $\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^n}$.

2. 承上, 比较元素个数立见 $[\mathbb{F}_{q^n}:\mathbb{F}_{q}]=n$.

3. 推而广之，令 $a,b\in\mathbb{Z}_{\geq1}$ 并且任选域嵌入 $\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^a}$ 和 $\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^b}$，那么

$$
\text{Hom}_{\mathbb{F}_q}(\mathbb{F}_{q^a},\mathbb{F}_{q^b})\neq\varnothing\iff a\mid b.
$$

先说明 $\Longrightarrow$: 若存在 $\mathbb{F}_{q}$-嵌入 $\mathbb{F}_{q^a}\hookrightarrow\mathbb{F}_{q^b}$, 那么 $a=[\mathbb{F}_{q^a}:\mathbb{F}_{q}]$ 遂整除 $[\mathbb{F}_{q^b}:\mathbb{F}_{q}]=b$.

对于 $\Longleftarrow$, 仍注意到 $\mathbb{F}_{q^a}$ (或 $\mathbb{F}_{q^b}$) 是 $\mathbb{F}_{q}$ 上多项式 $X^{q^a}-X$ (或 $X^{q^b}-X$) 的分裂域, 而 $a\mid b$ 蕴涵 $q^{a}-1\mid q^{b}-1$, 从而

$$
X^{q^a}-X=X\left(X^{q^a-1}-1\right)\mid X\left(X^{q^b-1}-1\right)=X^{q^b}-X,
$$

同样由分裂域的唯一性得出 $\mathbb{F}_{q}$-嵌入 $\mathbb{F}_{q^a}\hookrightarrow\mathbb{F}_{q^b}$.

有限域的 Galois 理论由 Frobenius 自同构主导. 我们先从较广的定义切入.

<!-- page 353 -->

定义 9.3.3 对任意交换 $\mathbb{F}_{q}$-代数 $A$, 定义其 Frobenius 自同态 $\mathrm{Fr}_{q}\in\mathrm{End}_{\mathbb{F}_q}(A)$ 为

$$
\mathrm{Fr}_{q}:A\longrightarrow A
$$

$$
x\longmapsto x^{q}.
$$

由于 (5.3), $\mathrm{Fr}_{q}$ 确实是环同态. 又由于 $\forall x\in\mathbb{F}_{q}$, $x^{q}=x$, 因之 $\mathrm{Fr}_{q}$ 确实是 $\mathbb{F}_{q}$-线性的.
对任何交换 $\mathbb{F}_{q}$-代数的同态 $\varphi:A\to B$, 下图因同态保乘法而交换

![](../images/ec99c281af9142373216db12.png)

![](../images/4978bbf1e18ab0780a017eae.png)

利用范畴语言, Frobenius 自同态的上述 “自然性” 归结为一条陈述: $\mathrm{Fr}_{q}$ 给出恒等函子 $\mathrm{id}:\mathbb{F}_{q}\text{-}\mathsf{Alg}\xrightarrow{\sim}\mathbb{F}_{q}\text{-}\mathsf{Alg}$ 的自同态. 落实到代数扩域 $E|\mathbb{F}_{q}$ 上, 引理 8.3.3 立刻给出 $\mathrm{Fr}_{q}\in\mathrm{Aut}_{\mathbb{F}_q}(E)$.

回忆到对任意 $n\in\mathbb{Z}_{\geq1}$，总存在域嵌入 $\iota:\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^n}$；任何 $\mathbb{F}_{q^n}$-代数 $A$ 透过 $\iota$ 成为 $\mathbb{F}_{q}$-代数，这时在 $\operatorname{End}_{\mathbb{F}_q}(A)$ 中显然有

$$
\mathrm{Fr}_{q^n}=\mathrm{Fr}_{q}^{n}.
$$

定理 9.3.4 令 $E|F$ 为特征 $p$ 的有限域的扩张, $|F|=q$, 则 $E|F$ 是 Galois 扩张, 群 $\operatorname{Gal}(E|F)$ 是由 $\operatorname{Fr}_{q}$ 生成的 $[E:F]$ 阶循环群.

证明 已知 $E|\mathbb{F}_{p}$ 是 Galois 扩张, 引理 9.1.2 确保 $E|F$ 也是 Galois 扩张. 因为 $\operatorname{Gal}(E|F)=[E:F]=:n$, 仅须再证 $\operatorname{Fr}_{q}$ 是群中的 $n$ 阶元即足.

我们业已看到任何 $x\in E$ 都满足 $x^{q^n}=x$，故 $\mathrm{Fr}_{q}^{n}=\mathrm{id}_{E}$；若 $d\mid n$ 且 $\mathrm{Fr}_{q}^{d}=\mathrm{id}_{E}$，则在 $E$ 中恒有 $x^{q^d}=x$，因为 $X^{q^d}-X\in F[X]$ 至多只有 $q^{d}$ 个根，故 $q^{n}=|E|\leq q^{d}$，从此立即导出 $d=n$.

定理 9.3.5 令 $E|F$ 为特征 $p$ 的有限域的扩张, $|F|=q$, $[E:F]=n$, 则对每个正因数 $d\mid n$ 都存在唯一的中间域 $E_{d}$ 使得 $[E:E_{d}]=d$, 由下式刻画

$$
E_{d}=\{x\in E:x^{q^{n/d}}=x\};
$$

而且 $d_{1}\mid d_{2}\iff E_{d_1}\supset E_{d_2}$. 这穷尽了所有 $E|F$ 的中间域.

沿用定理 9.3.1 的记号, 考虑元素个数可知上述中间域 $E_{d}$ 同构于 $\mathbb{F}_{q^{n/d}}$.

证明 由于 $\mathrm{Gal}(E|F)\simeq\mathbb{Z}/n\mathbb{Z}$, Galois 对应 (定理 9.1.7) 将一切化约为如下群论性质: 对每个 $d\mid n$ 都存在唯一的子群 $H_{d}\subset\mathbb{Z}/n\mathbb{Z}$ 使得 $|H_{d}|=d$, 而且 $H_{d_1}\subset H_{d_2}\iff d_{1}\mid$

<!-- page 354 -->

$d_{2}$; 对应于 $H_{d}$ 的中间域是 $E_{d}:=E^{H_d}$. 事实上 $H_{d}=\frac{n}{d}\mathbb{Z}/n\mathbb{Z}$, 请回忆例 4.2.10.

选定嵌入 $\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^n}$, 其存在性已在注记 9.3.2 之后说明. 那么定理 9.3.4 的性质不妨改写作

$$
\text{Gal}(\mathbb{F}_{q^n}|\mathbb{F}_{q})=\langle\text{Fr}_{q}\rangle\simeq\mathbb{Z}/n\mathbb{Z}.
$$

进一步, 若 $d|n$, 选定 $\mathbb{F}_{q}$-嵌入 $\mathbb{F}_{q^d}\hookrightarrow\mathbb{F}_{q^n}$, 则下图显然交换:

![](../images/9a7ec5bc6d6ae85fce6837ad.png)

*(9.3)*

当 $a|b$ 时 $\mathbb{F}_{q}$-嵌入 $\mathbb{F}_{q^a}\hookrightarrow\mathbb{F}_{q^b}$ 通常不止一种, 它们的合成更是错综复杂. 但总能选定一列域嵌入

$$
\mathbb{F}_{q}\hookrightarrow\mathbb{F}_{q^{2!}}\hookrightarrow\cdots\hookrightarrow\mathbb{F}_{q^{n!}}\hookrightarrow\cdots.
$$

每个 $\mathbb{F}_{q^m}$ 皆可嵌入足够大的 $\mathbb{F}_{q^{n!}}$, 这相当于从整除偏序集 $(\mathbb{Z}_{\geq1},|)$ 中萃取一个无上界的链 $1!|2!|3!|\cdots$ (想成将滤过偏序集 “拉直”). 对这列嵌入取递增并, 或者更严格地说取滤过极限 (命题 5.5.9)

$$
\overline{\mathbb{F}_{q}}:=\varinjlim_{n\geq1}\mathbb{F}_{q^{n!}}.
$$

这是一个 $\mathbb{F}_{q}$ 的代数扩域, 它实际更是 $\mathbb{F}_{q}$ 的代数闭包, 因为每个 $\mathbb{F}_{q}$ 的每个有限扩张都同构于某个 $\mathbb{F}_{q^m}$, 因而能嵌入 $\overline{\mathbb{F}_{q}}$. 赋绝对 Galois 群 $\Gamma_{\mathbb{F}_q}:=\mathrm{Gal}(\overline{\mathbb{F}_{q}}|\mathbb{F}_{q})$ 以 Krull 拓扑 (定义 9.2.1).

命题 9.3.6 在拓扑群的意义下，绝对 Galois 群 $\Gamma_{\mathbb{F}_q}=\mathrm{Gal}(\overline{\mathbb{F}_{q}}|\mathbb{F}_{q})$ 同构于 $\hat{\mathbb{Z}}:=\varprojlim_{m\geq1}\mathbb{Z}/n\mathbb{Z}$，右式按 $m|m'\Longrightarrow\mathbb{Z}/m'\mathbb{Z}\twoheadrightarrow\mathbb{Z}/m\mathbb{Z}$ 定义极限.

证明 先前讨论给出 $\hat{\mathbb{Z}}\simeq\varinjlim_{n\geq1}\mathbb{Z}/n!\mathbb{Z}$ (右式极限按 $1\leq2\leq\cdots$ 定义). 只消再以引理 9.2.2 描述 $\Gamma_{\mathbb{F}_q}$.

事实上 $\hat{\mathbb{Z}}$ 正是例 5.5.7 描绘的 Prüfer 环的加法群, 它也同构于 $\prod_{\ell:\text{素数}}\mathbb{Z}_{\ell}$, 其中 $\mathbb{Z}_{\ell}$ 表 $\ell$-进整数环. 抽象地看 $\hat{\mathbb{Z}}$ 是一个颇大的群, 作为集合不可数; 然而它在适当观点下又和 $\mathbb{Z}$ 相距不远. 为了解释这点, 注意到 $\hat{\mathbb{Z}}$ 有一个特别的元素 $(1\bmod n\mathbb{Z})_{n\geq1}$, 它在 (9.3) 下对应到 $\overline{\mathbb{F}_{q}}$ 的 Frobenius 自同构 $\operatorname{Fr}_{q}:x\mapsto x^{q}$. 易见 $(1\bmod n\mathbb{Z})_{n\geq1}$ 是无挠元,

<!-- page 355 -->

因而 $\langle\mathrm{Fr}_{q}\rangle\simeq\mathbb{Z}$.

引理 9.3.7 Frobenius 自同构生成稠密的子群 $\mathbb{Z}\simeq\langle\mathrm{Fr}_{q}\rangle\subset\mathrm{Gal}(\overline{\mathbb{F}_{q}}|\mathbb{F}_{q})$.

证明 尽管直接验证并不难, 我们在此更愿意运用完备化的一般理论. 将一切透过同构搬到 $\hat{\mathbb{Z}}$ 上处理. 易见 $\langle Fr_{q}\rangle$ 对应于自然同态

$$
\mathbb{Z}\hookrightarrow\underset{n\geq1}{\varprojlim}\mathbb{Z}/n\mathbb{Z}=\hat{\mathbb{Z}}
$$

的像. 例 5.5.7 已将 $\hat{\mathbb{Z}}$ 诠释为 $\mathbb{Z}$ 对于子群族 $(n\mathbb{Z})_{n\geq1}$ 的完备化; 一般理论表明 $\mathbb{Z}$ 在 $\hat{\mathbb{Z}}$ 中稠密. $\square$

有鉴于此，一般也说 $\mathrm{Fr}_{q}$ 是 $\mathrm{Gal}(\overline{\mathbb{F}}_{q}|\mathbb{F}_{q})$ 的一个拓扑生成元.

有限域上可以考虑种种的计数问题. 作为示例, 这里介绍一个最经典的结果: 不可约多项式的计数.

命题 9.3.8 (C. F. Gauss) 对任意 $n\geq1$，有限域 $\mathbb{F}_{q}$ 上的 $n$ 次首一不可约多项式个数 $\Psi_{n}(q)$ 有以下公式

$$
\Psi_{n}(q)=\frac{1}{n}\sum_{d|n}\mu\left(\frac{n}{d}\right)q^{d},
$$

其中 $\mu$ 表 Möbius 函数.

关于 Möbius 函数 $\mu$ 的定义与 Möbius 反演公式, 请参见例 5.4.7.

证明 设 $P\in\mathbb{F}_{q}[X]$ 是 $d$ 次不可约多项式. 利用定理 9.3.1 可知 $\mathbb{F}_{q}$ 的扩域 $\mathbb{F}_{q}[X]/(P)\simeq\mathbb{F}_{q^d}$ 中的每个元素 $x$ 都满足 $x^{q^d}-x=0$. 代入 $x=X+(P)$, 其极小多项式等于 $P$, 故 $P\mid X^{q^d}-X$. 若 $d\mid n$ 则亦有 $P\mid X^{q^n}-X$, 这是因为 $q^{d}-1\mid q^{n}-1$, 从而 $X^{q^d-1}-1\mid X^{q^n-1}-1$, 继而 $X^{q^d}-X\mid X^{q^n}-X$.

另一方面，固定 $n\geq1$。任何一个 $X^{q^n}-X$ 的不可约因子 $P$ 在 $X^{q^n}-X$ 的分裂域 $\mathbb{F}_{q^n}$ 里必有一根 $x$；于是定理 9.3.5 蕴涵 $d:=\deg P=[\mathbb{F}_{q}(x):\mathbb{F}_{q}]$ 整除 $n=[\mathbb{F}_{q^n}:\mathbb{F}_{q}]$。此外从 $(X^{q^n}-X)'=-1$ 可见 $X^{q^n}-X$ 无重根，因而无重因子。综上，在 $\mathbb{F}_{q}[X]$ 中将 $X^{q^n}-X$ 唯一地分解为首一不可约多项式，就得到

$$
X^{q^n}-X=\prod_{d|n}\prod_{\substack{P\in\mathbb{F}_q[X]\\\text{首一不可约}\\\text{deg }P=d}}\underbrace{P}_{\text{共 }\Psi_d(q)\text{ 项}}.
$$

比较两边次数可得 $q^{n}=\sum_{d|n}d\Psi_{d}(q)$；由于 $n\in\mathbb{Z}_{\geq1}$ 可任取，原断言由 Möbius 反演公式导出. $\square$

现将原式中的 $q$ 视作变元. 形如 $\Psi_{n}(q)$ 的多项式出现于许多计数问题中, 除了不

<!-- page 356 -->

可约多项式的计数如上, 还包括 (a) 初等组合学中的环状排列问题 (具体地说, 求用 $q$ 种珠子能作出几种长度为 $n$ 的项链), 以及 (b) $q$ 维向量空间上自由 Lie 代数的维数计算 (称为广义 Witt 公式).

# 9.4 分圆域

对于分圆多项式, 我们在定理 5.2.6 的证明中曾有惊鸿一瞥. 现在要建立较完整的理论.

定义9.4.1 取定代数闭包 $\overline{F}|F$ 和 $n\in\mathbb{Z}_{\geq1}$. 元素 $\zeta\in\overline{F}^{\times}$ 如满足 $\zeta^{n}=1$ 则称为 $n$ 次单位根, 如 $\zeta^{d}=1\iff d\mid n$ 则称 $\zeta$ 为 $n$ 次本原单位根.

命题 9.4.2 对于任意 $n$, 全体 $n$ 次单位根对乘法构成循环群 $\mu_{n}(\overline{F})$. 当 $\operatorname{char}(F)\nmid n$ 时, 我们有 $\mu_{n}(\overline{F})\subset F^{\mathrm{sep}\times}$, 而且 $\mu_{n}$ 是 $n$ 阶循环群, 其生成元正是 $n$ 次本原单位根.

证明 由于 $|\mu_{n}(\overline{F})|\leq n$，第一部分是定理 8.5.1 的直接推论。当 $\operatorname{char}(F)\nmid n$ 时，$(X^{n}-1)'=nX^{n-1}$ 与 $X^{n}-1$ 无公因子，引理 8.4.2 遂确保 $\mathbb{Z}/n\mathbb{Z}\simeq\mu_{n}(\overline{F})\subset F^{\mathrm{sep}}$。关于生成元的断言是水到渠成的。$\square$

命题 9.4.3 设 $\operatorname{char}(F)\nmid n$ 而 $\zeta_{n}$ 是 $n$ 次本原单位根. 则 $F(\zeta_{n})|F$ 是 Galois 扩张, 它是 $X^{n}-1$ 的分裂域, 并且有群的嵌入

$$
\begin{array}{l}\mathrm{Gal}(F(\zeta_{n})|F)\xmapsto{\quad(\mathbb{Z}/n\mathbb{Z})^{\times}}\\\stackrel{{\cup}}{{\sigma}}\xmapsto{\quad(\mathbb{Z}/n\mathbb{Z}:\quad\forall\zeta\in\mu_{n}(\overline{F}),\sigma(\zeta)=\zeta^{a})}.\end{array}\tag{9.4}
$$

证明 因为 $\zeta_{n}$ 生成 $\mu_{n}(\overline{F})$，故 $F(\zeta_{n})$ 是 $X^{n}-1$ 的分裂域，又由先前结果可知 $F(\zeta_{n})|F$ 可分，故为 Galois 扩张。任意 $\sigma\in\mathrm{Gal}(F(\zeta_{n})|F)$ 由它在 $\zeta_{n}$ 上的作用决定：$\sigma(\zeta_{n})$ 仍是 $\mu_{n}(\overline{F})$ 的生成元，因此形如 $\zeta_{n}^{a}$，其中 $(a,n)=1$，这就是所求的群嵌入。 $\square$

现在转向 $F=\mathbb{Q}$ 的情形.

定义-定理 9.4.4 次数为 $n\geq1$ 的分圆多项式定义为

$$
\Phi_{n}:=\prod_{d|n}(X^{d}-1)^{\mu(n/d)}
$$

其中 $\mu:\mathbb{Z}_{\geq1}\to\{0,\pm1\}$ 为例 5.4.7 介绍的 Möbius 函数；$\Phi_{n}$ 是次数为 $\varphi(n)=|(\mathbb{Z}/n\mathbb{Z})^{\times}|$ (Euler 函数) 的整系数首一多项式, 这族多项式的等价刻画是

$$
\forall n\in\mathbb{Z}_{\geq1},\prod_{d|n}\Phi_{d}=X^{n}-1.
$$

<!-- page 357 -->

证明 初看 $\Phi_{n}$ 只是有理函数域 $\mathbb{Q}(X)$ 的成员. 以下说明 $\Phi_{n}$ 实际是首一整系数多项式. 这里的进路是应用 $\mathbb{Q}[X]$ 中最大公因式的性质 (见例 5.7.16):

$$
(X^{a}-1,X^{b}-1)=X^{(a,b)}-1,\quad a,b\geq1.\tag{9.5}
$$

考虑形式导数 $(X^{a}-1)'=aX^{a-1}$ 可知 $X^{a}-1$ 无重因子. 权且定义

$$
\mathring{\Phi}_{n}:=(X^{n}-1)\Big/\prod\left\{P\in\mathbb{Q}[X]:\begin{array}{l}\text{首一不可约多项式,}\\\exists d\mid n,\,d\neq n\text{使得}P\mid X^{d}-1\end{array}\right\}.
$$

由注记 5.7.13 可知乘积里的 $P$ 系数为整. 于是商 $\mathring{\Phi}_{n}$ 也是整系数首一多项式. 进一步, 我们断言 $a\neq b\Longrightarrow(\mathring{\Phi}_{a},\mathring{\Phi}_{b})=1$, 缘由如下: (9.5) 导致 $(\mathring{\Phi}_{a},\mathring{\Phi}_{b})$ 整除 $X^{(a,b)}-1$; 设若 $a<b$, 那么 $(a,b)\mid b,(a,b)\neq b$ 连同 $\mathring{\Phi}_{b}$ 的定义导致 $X^{(a,b)}-1$ 和 $\mathring{\Phi}_{b}$ 互素, 从而 $(\mathring{\Phi}_{a},\mathring{\Phi}_{b})=1$.

今将往证 $\mathring{\Phi}_{n}=\Phi_{n}$. 根据经典 Möbius 反演公式的乘性版本, 这等价于

$$
\forall n\in\mathbb{Z}_{\geq1},\quad\prod_{d|n}\mathring{\Phi}_{d}=X^{n}-1.
$$

按构造, $X^{n}-1$ 的任何素因子皆须整除某个 $\mathring{\Phi}_{d}$, 其中 $d\mid n$; 反之 $\mathring{\Phi}_{d}\mid X^{n}-1$ 亦属显然. 以上左式的各项互素且首一, 两边皆无重因子, 由 $\mathbb{Q}[X]$ 的唯一分解性立刻推得上式.

对上式两边取次数可得 $n=\sum_{d|n}\deg\Phi_{d}$; 由 Möbius 反演公式和初等数论中的性质 $\sum_{d|n}\varphi(d)=n$ (见 (5.9)) 立得 $\deg\Phi_{n}=\varphi(n)$. $\square$

上面刻画 $\Phi_{n}$ 时特意避开了复数. 如容许在 $\mathbb{C}$ 上操作, 则 $X^{n}-1=\prod_{z^n=1}(X-z)$, 分圆多项式的刻画即刻给出

$$
\Phi_{n}=\prod_{\zeta:n\text{次本原单位根}}(X-\zeta);
$$

将全体单位根 $\{z\in\mathbb{C}:z^{n}=1\}$ 摆上复平面, 立可明白 “分圆” 的意蕴.

本节的技术核心是以下结果.

定理 9.4.5 对每个 $n\geq1$, 分圆多项式 $\Phi_{n}$ 是 $\varphi(n)$ 次不可约首一整系数多项式. 它是任意 $n$ 次本原单位根 $\zeta_{n}\in\mathbb{C}^{\times}$ 的极小多项式.

证明 取定断言中的 $\zeta_{n}$，极小多项式记为 $P$，则 $P\mid\Phi_{n}$。如能证明每个 $n$ 次本原单位根 $\zeta$ 都是 $P$ 的根，则 $\deg P=\varphi(n)=\deg\Phi_{n}$，从而 $\Phi_{n}=P$ 不可约。为此仅须证明对 $\zeta$ 如上及满足 $p\nmid n$ 的素数 $p$，皆有 $P(\zeta)=0\implies P(\zeta^{p})=0$ 即足；因为从 $\zeta_{n}$ 出发，能

<!-- page 358 -->

从这套手续穷尽 $\mu_{n}(\mathbb{C})$ 的每个生成元.

注意到 $\Phi_{n}(\zeta^{p})=0$，并且有分解 $\Phi_{n}=PQ$，而 Gauss 引理即刻给出 $P,Q\in\mathbb{Z}[X]$ 且是首一的。若 $P(\zeta)=0$ 而 $P(\zeta^{p})\neq0$，则势必有 $Q(\zeta^{p})=0$，此时 $P(X),Q(X^{p})$ 有公共根 $\zeta$，再次应用 Gauss 引理可知它们在 $\mathbb{Z}[X]$ 中有次数 $\geq1$ 之首一公因子。考虑多项式的 mod $p$ 约化 $P,Q\mapsto\bar{P},\bar{Q}\in\mathbb{F}_{p}[X]$。任何 $\bar{x}\in\mathbb{F}_{p}$ 皆满足 $\bar{x}^{p}=\bar{x}$，因之有 $\overline{Q(X^{p})}=\bar{Q}(X^{p})=\bar{Q}(X)^{p}$；从此导出 $\bar{P},\bar{Q}$ 在 $\mathbb{F}_{p}[X]$ 中有公因子。然而 $\bar{P}\bar{Q}=\overline{X^{n}-1}$，而 $p\mid n\Longrightarrow(X^{n}-1)'=nX^{n-1}\in\mathbb{F}_{p}[X]$ 非零，从引理 8.4.2 易见 $X^{n}-1$ 在 $\mathbb{F}_{p}[X]$ 中无重根，矛盾。$\square$

定理 9.4.6 任一 $n$ 次本原单位根 $\zeta_{n}$ 生成的扩张 $\mathbb{Q}(\zeta_{n})|\mathbb{Q}$ 是 $\varphi(n)$ 次 Galois 扩张, 它包含所有 $n$ 次单位根, 并且 (9.4) 给出群同构 $\operatorname{Gal}(\mathbb{Q}(\zeta_{n})|\mathbb{Q})\simeq(\mathbb{Z}/n\mathbb{Z})^{\times}$.

我们称 $\mathbb{Q}(\zeta_{n})$ 为第 $n$ 个分圆域.

证明 上来已阐明 $\mathbb{Q}(\mu_{n})\simeq\mathbb{Q}[X]/(\Phi_{n})$，故 $[\mathbb{Q}(\zeta_{n}):\mathbb{Q}]=\deg\Phi_{n}=\varphi(n)$，这也是 Galois 群的阶数. 另一方面 $\varphi(n)=|(\mathbb{Z}/n\mathbb{Z})^{\times}|$. 因此命题 9.4.3 的群嵌入自动是同构.口

命题 9.4.7 给定正整数 $m,n$，记其最大公因数为 $(m,n)$，最小公倍数为 $[m,n]$，则分圆域满足

◇ $\mathbb{Q}(\zeta_{m})\mathbb{Q}(\zeta_{n})=\mathbb{Q}(\zeta_{m},\zeta_{n})=\mathbb{Q}(\zeta_{[m,n]})$;

◇ 当 $(m,n)=1$ 时，$\mathbb{Q}(\zeta_{m})\cap\mathbb{Q}(\zeta_{n})=\mathbb{Q}$.

证明 择定 mn 次本原单位根 $\zeta_{mn}$, 并选用 $\zeta_{m}:=\zeta_{mn}^{n}$, $\zeta_{n}:=\zeta_{mn}^{m}$, 于是

$$
\zeta_{m}^{\mathbb{Z}}\cdot\zeta_{n}^{\mathbb{Z}}=\zeta_{mn}^{n\mathbb{Z}+m\mathbb{Z}}=\zeta_{mn}^{(m,n)\mathbb{Z}}=\zeta_{mn/(m,n)}^{\mathbb{Z}}=\zeta_{[m,n]}^{\mathbb{Z}},
$$

故 $\mathbb{Q}(\zeta_{m},\zeta_{n})=\mathbb{Q}(\zeta_{[m,n]})$. 简记 $G_{N}:=\operatorname{Gal}(\mathbb{Q}(\zeta_{N})|\mathbb{Q})$, 其中 $N\in\mathbb{Z}_{\geq1}$. 先前对 Galois 群的描述可置入交换图表

![](../images/af11d6d0d55a884fb1ab2361.png)

下层箭头来自自明的环同态 $\mathbb{Z}/m\mathbb{Z}\leftarrow\mathbb{Z}/mn\mathbb{Z}\twoheadrightarrow\mathbb{Z}/n\mathbb{Z}$. 以下设 $(m,n)=1$, 则中国剩余定理 5.5.2 给出 $\mathbb{Z}/mn\mathbb{Z}\xrightarrow{\sim}\mathbb{Z}/m\mathbb{Z}\times\mathbb{Z}/n\mathbb{Z}$. 上图说明此同构限制为

$$
\mathrm{Gal}(\mathbb{Q}(\zeta_{mn})|\mathbb{Q}(\zeta_{m}))\to\{1\}\times(\mathbb{Z}/n\mathbb{Z})^{\times},\quad\mathrm{Gal}(\mathbb{Q}(\zeta_{mn})|\mathbb{Q}(\zeta_{n}))\to(\mathbb{Z}/m\mathbb{Z})^{\times}\times\{1\},
$$

而且这两个子群生成 $G_{mn}$. 将此群论陈述以定理 9.1.7 译为域论, 那么包含关系颠倒, 子群生成的群反映为中间域的交, 这就给出 $\mathbb{Q}(\zeta_{m})\cap\mathbb{Q}(\zeta_{n})=\mathbb{Q}$.

<!-- page 359 -->

综上，每个 $\mathbb{Q}(\zeta_{n})$ 都是 $\mathbb{Q}$ 的交换扩张；这意谓 $\operatorname{Gal}(\mathbb{Q}(\zeta_{n})|\mathbb{Q})$ 是交换群，而根据 Galois 对应，$\mathbb{Q}(\zeta_{n})|\mathbb{Q}$ 的子扩张当然也是交换扩张。代数数论中著名的 Kronecker–Weber 定理断言其逆：任何 $\mathbb{Q}$ 的有限交换扩张都包含于某个 $\mathbb{Q}(\zeta_{n})$，只要 $n$ “充分可除”。这相当于说所有分圆域的复合（即并，因为分圆域的有限复合仍是分圆域）给出了 $\mathbb{Q}$ 的极大交换扩张 $\mathbb{Q}^{\mathrm{ab}}$，见 §9.6。著名的 Hilbert 第 12 问题寻求 $K^{\mathrm{ab}}$ 的显式描述，这里 $K$ 可以是任何数域，亦即 $\mathbb{Q}$ 的有限扩张。对于虚二次域 $K=\mathbb{Q}(\sqrt{D})$ ($D<0$）的情形，Kronecker 的“青年之梦”（德文：der Jugendtraum）用椭圆函数在挠点的取值实现了 $K^{\mathrm{ab}}$。其它情形仍无完整解答，一般认为这与 Langlands 纲领有着深切的联系。

# 9.5 正规基定理

以下的一般性结果曾被 E. Artin 用于证明 Galois 对应, 它本身也是饶富趣味的.

定理 9.5.1 (Dedekind–Artin) 设 $(\Gamma,\cdot)$ 为幺半群而 $E$ 为整环, $E$ 对环的乘法也构成幺半群. 那么 $\mathcal{X}:=\operatorname{Hom}_{\text{幺半群}}(\Gamma,E)$ 在 $E$ 上线性无关: 具体地说, 若有 $\Gamma$ 到 $E$ 的函数间的等式

$$
\sum_{\chi\in\mathcal{X}}a_{\chi}\chi(\cdot)=0,\quad a_{\chi}\in E\quad(至多有限个系数a_{\chi}\非零),
$$

则对每个 $\chi\in\mathcal{X}$ 皆有 $a_{\chi}=0$.

证明 假设等式 $\sum_{\chi}a_{\chi}\chi(\cdot)=0$ 成立，令 $J:=\{\chi\in\mathcal{X}:a_{\chi}\neq0\}$，断言相当于 $J=\varnothing$ 恒成立。设若不然，取满足上式的 $(a_{\chi})_{\chi\in\mathcal{X}}$ 使得 $J\neq\varnothing$ 但 $|J|$ 尽可能小。因为 $\chi(1)=1$，代入后可以排除 $|J|=1$ 的情形。倘若 $|J|\geq2$ 则可取相异元 $\xi,\eta\in J$ 和 $g\in\Gamma$ 使得 $\xi(g)\neq\eta(g)$。于是

$$
\sum_{\chi\in J}a_{\chi}\chi(g)\chi(\cdot)=\sum_{\chi\in J}a_{\chi}\chi(g\cdot)=0,
$$

$$
\sum_{\chi\in J}a_{\chi}\xi(g)\chi(\cdot)=\xi(g)\sum_{\chi\in J}a_{\chi}\chi(\cdot)=0.
$$

相减给出新的线性关系 $\sum_{\chi\in J}a_{\chi}(\chi(g)-\xi(g))\chi(\cdot)=0$，系数非零的 $\chi$ 构成 $J$ 的真子集 $J'$ (排除了 $\xi$)，然而 $J'$ 非空 (包含 $\eta$)，这与 $|J|$ 的极小性相悖. $\square$

定理中的 $\chi:\Gamma\to E$ 习惯称为取值在 $E$ 中的特征标，多见于 $\Gamma$ 为群的情形。域论中常见的应用则是取 $A$ 为 $F$-代数，$\Gamma=(A,\cdot)$ 而 $E$ 为 $F$ 的域扩张，然后考虑 $\chi\in\mathrm{Hom}_{F-\mathrm{Alg}}(A,E)$。定理 9.5.1 在此框架下有如下应用。

定理 9.5.2 设 $F$ 为无穷域, $A$ 为 $F$-代数, $E|F$ 为域扩张, 则 $\operatorname{Hom}_{F\text{-Alg}}(A,E)$ 在下述意义下在 $E$ 上代数无关: 设 $\chi_{1},\ldots,\chi_{n}\in\operatorname{Hom}_{F\text{-Alg}}(A,E)$ 为一族相异同态, 而 $P\in E[X_{1},\ldots,X_{n}]$ 满足于 $\forall x\in A$, $P(\chi_{1}(x),\ldots,\chi_{n}(x))=0$, 那么 $P=0$.

<!-- page 360 -->

证明 (Bourbaki [5, V. §6.2]) 定理 9.5.1 断言 $E^{n}$ 的子集 $\{(\chi_{1}(x),\ldots,\chi_{n}(x)):x\in A\}$ 不包含于任何 $E$-向量子空间 $\subsetneq E^{n}$，因而该子集线性张出 $E^{n}$。于是可从中萃取 $a_{1},\ldots,a_{n}\in A$ 使矩阵 $(\chi_{i}(a_{j}))_{1\leq i,j\leq n}$ 有逆 $(b_{ij})_{i,j}$。我们有 $E$-代数的互逆同构

$$
\begin{aligned}E[X_{1},\ldots,X_{n}]&\xleftarrow{\sim}E[X_{1},\ldots,X_{n}]\\f&\xmapsto{\sim}f\left(\sum_{j=1}^{n}\chi_{1}(a_{j})X_{j},\ldots,\sum_{j=1}^{n}\chi_{n}(a_{j})X_{j}\right)\\g\left(\sum_{j=1}^{n}b_{1j}X_{j},\ldots,\sum_{j=1}^{n}b_{nj}X_{j}\right)&\xleftarrow{\sim}g\end{aligned}
$$

取 $Q$ 使得在此对应下有 $P\leftrightarrow Q$，问题化为证 $Q=0$。对任意 $y_{1},\ldots,y_{n}\in F$ 取 $x:=\sum_{i=1}^{n}y_{i}a_{i}$，容易验证

$$
Q(y_{1},\ldots,y_{n})=P(\chi_{1}(x),\ldots,\chi_{n}(x))=0.
$$

因为 $F$ 是无穷域, 下述引理蕴涵 $Q=0$.

引理 9.5.3 设 $A$ 是无穷域 $F$ 上的代数. 若 $Q\in A[X_{1},\ldots,X_{n}]$ 不是零多项式, 则存在 $(y_{1},\ldots,y_{n})\in F^{n}$ 使得 $Q(y_{1},\ldots,y_{n})\neq0$.

证明 对于非零的 $Q=\sum_{a}c_{a}X^{a}$ (多重指标符号), 存在 $b$ 使得 $c_{b}\in A\smallsetminus\{0\}$. 常识确保存在 $F$-向量空间的同态 $\lambda:A\to F$ 使得 $\lambda(c_{b})\neq0$. 置

$$
Q_{1}:=\sum_{\boldsymbol{a}}\lambda(c_{\boldsymbol{a}})X^{\boldsymbol{a}}\in F[X_{1},\ldots,X_{n}]\smallsetminus\{0\}.
$$

命题 5.6.11 断言存在 $(y_{1},\ldots,y_{n})\in F^{n}$ 使得 $\lambda(Q(y_{1},\ldots,y_{n}))=Q_{1}(y_{1},\ldots,y_{n})\neq0$. □
定理 9.5.2 中条件 $F$ 无穷是必需的：若 $F\simeq\mathbb{F}_{q}$，取 $n=1$，$\chi=\mathrm{id}:F\to F$ 和 $f(X)=X^{q}-X$ 便得到反例.

现在触及本节的核心概念.

定义 9.5.4 设 $E|F$ 为有限 Galois 扩张. 若 $F$-向量空间 $E$ 的一组基形如 $\{\sigma(x):\sigma\in\mathrm{Gal}(E|F)\}$, 其中 $x\in E$, 则称之为正规基.

命题 9.1.3 断言 $|\mathrm{Gal}(E|F)|=[E:F]$, 定义因而是合情合理 的, 要点在于证明正规基存在.

引理 9.5.5 取定有限 Galois 扩张 $E|F$, 置 $G:=\operatorname{Gal}(E|F)$. 一族以 $G$ 为下标的 $E$ 中元素 $\{x_{\sigma}:\sigma\in G\}$ 是 $E$ 的基当且仅当以 $G$ 为下标, 取值在域 $E$ 的矩阵

$$
\mathcal{T}:=(\tau(x_{\sigma}))_{\substack{\sigma\in G\\\tau\in G}}
$$

<!-- page 361 -->

可逆; 这里不妨取 $\sigma$ 为纵坐标, $\tau$ 为横坐标.

证明 因为 $[E:F]=|G|$，子集 $\{x_{\sigma}:\sigma\in G\}$ 为基等价于它在 $F$ 上线性无关，又等价于它是生成集。如有关系式 $\sum_{\tau}a_{\tau}x_{\tau}=0$，其中 $a_{\tau}\in F$ 不全为零，则对每个 $\sigma\in G$ 皆有 $\sum_{\tau}a_{\tau}\sigma(x_{\tau})=\sigma(\sum_{\tau}a_{\tau}x_{\tau})=0$；这相当于说 $\mathcal{T}$ 左乘以横向量 $(a_{\tau})_{\tau}$ 为零，故 $\mathcal{T}$ 不可逆。

反过来说, 设 $T$ 不可逆, 因此 $\mathcal{T}$ 右乘以一个非零竖向量 $(a_{\sigma})_{\sigma}$ 后为零, 其中 $a_{\sigma}\in E$; 换言之, $\forall\tau,\sum_{\sigma}\sigma(x_{\tau})a_{\sigma}=0$. 若 $x\in E$ 能作 $\sum_{\tau}b_{\tau}x_{\tau}$, 其中 $b_{\tau}\in F$, 则 $x$ 满足于

$$
\sum_{\sigma}a_{\sigma}\sigma(x)=\sum_{\sigma}\sum_{\tau}a_{\sigma}b_{\tau}\sigma(x_{\tau})=\sum_{\tau}b_{\tau}\left(\sum_{\sigma}\sigma(x_{\tau})a_{\sigma}\right)=0.
$$

因此 $\{x_{\sigma}:\sigma\in G\}$ 无法生成 $F$-向量空间 $E$, 否则将有 $\sum_{\sigma}a_{\sigma}\sigma(x)=0$ 对所有 $x\in E$ 成立, 违背定理 9.5.1. $\square$

定理 9.5.6 任何有限 Galois 扩张 $E|F$ 都有正规基.

证明 仍令 $G:=\mathrm{Gal}(E|F)$. 我们先处理 $F$ 无穷的情形. 根据上述引理, 对于 $x\in E$, 有正规基 $\{\sigma(x):\sigma\in G\}$ 的充要条件是以 $G$ 为下标的矩阵 $(\sigma^{-1}\tau(x))_{\sigma,\tau\in G}$ 可逆 (取 $\sigma^{-1}$ 不过是重排矩阵的行, 无关宏旨). 现在引入有 $|G|$ 个变元的多项式代数 $F[X_{\sigma}:\sigma\in G]$. 考虑矩阵 $(X_{\sigma^{-1}\tau})_{\sigma,\tau}$ 之行列式

$$
A:=\det((X_{\sigma^{-1}\tau})_{\sigma,\tau\in G})\in F[X_{\sigma}:\sigma\in G].
$$

代入 $X_{1}=1$, $X_{\sigma\neq1}=0$ 求对角矩阵行列式，可知 $A\neq0$. 假若 $E|F$ 无正规基，那么对每个 $x\in E$, 在多项式 $A$ 中代值 $X_{\sigma}\rightsquigarrow\sigma(x)$ 皆得到 $A((\sigma(x)_{\sigma\in G}))=0$，这与定理 9.5.2 相违.

今设 $F$ 有限, $[E:F]=n$ 而 $F\simeq\mathbb{F}_{q}$, 此时 $G=\{\mathrm{Fr}_{q}^{k}:0\leq k<n\}$. 下面运用线性变换标准形的思路: 视 $E$ 为 $F[X]$-模, 乘法定为 $f\cdot x=f(\mathrm{Fr}_{q})(x)$, 其中 $(f,x)\in F[X]\times E$; 这当然是个有限生成模. 根据定理 6.7.8, 存在 $F[X]$-模的分解

$$
E\simeq F[X]/(P_{1})\oplus\cdots\oplus F[X]/(P_{s}),\quad P_{1}\mid P_{2}\mid\cdots\mid P_{s}.
$$

由 $[E:F]$ 有限可知每个 $P_{i}$ 皆非零，不妨取为首一多项式. 由 $\mathrm{ann}_{F[X]}(E)=(P_{s})$ 和 $\mathrm{Fr}_{q}^{n}=\mathrm{id}_{E}$ 可知 $P_{s}|X^{n}-1$. 若 $\deg P_{s}<n$，则 $P_{s}(\mathrm{Fr}_{q})=0$ 给出 $\{\mathrm{Fr}_{q}^{k}:0\leq k<n\}$ 的非平凡线性关系，违背定理 9.5.1. 若 $P_{s}=X^{n}-1$，则 $n=[E:F]=\sum_{i=1}^{s}\deg P_{i}$ 蕴涵 $E\simeq F[X]/(X^{n}-1)$. 令 $x\in E$ 为此同构下对应 $1+(X^{n}-1)$ 的元素. 因为 $\{X^{k}+(X^{n}-1):0\leq k<n\}$ 是 $F[X]/(X^{n}-1)$ 在 $F$ 上的基，而乘以 $X^{k}$ 对应到 $E$ 中的 $\mathrm{Fr}_{q}^{k}$ 作用，是故 $\{\mathrm{Fr}_{q}^{k}(x):0\leq k<n\}$ 给出 $E$ 的基. 这是一组正规基. $\square$

从表示理论的观点看, 定理 9.5.6 无非是说 $E$ 作为群 $G$ 的一个表示, 实则同构于

<!-- page 362 -->

所谓的正则表示 $F[G]$. 倘若读者愿意接受更多待定义的概念, 我们可以采取 Galois 上同调的观点, 说 $E$ 连同其 $G$ 作用是受 “诱导” 的, 因而有平凡的同调性质.

# 9.6 Kummer 理论

回忆到 Galois 扩张 $E|F$ 称为交换 (或循环) 的, 如果 $\mathrm{Gal}(E|F)$ 是交换 (或循环) 群.

约定 9.6.1 称交换扩张 $E|F$ 有指数 $n\geq1$，如果 $G:=\mathrm{Gal}(E|F)$ 是指数 $n$ 的交换群，这意谓每个 $\sigma\in G$ 都满足 $\sigma^{n}=1$.

命题 9.6.2 设 $E|F$ 为交换 (或循环) 扩张, 则对任意中间域 $M$, 扩张 $E|M$ 和 $M|F$ 也是交换 (或循环) 的. 交换扩张对任意复合封闭, 并且指数 $n$ 的扩张复合后仍有指数 $n$.

职是之故, 我们可以在取定的可分闭包 $F^{sep}$ 中论及极大交换扩张 $F^{ab}$, 和极大指数 $n$扩张 $F_{n}\subset F^{ab}$.

证明 关于中间域的断言是 Galois 对应的简单结论. 至于复合, 取定扩张 $\Omega|F$ 及其中一族 Galois 子扩张 $(E_{i}|F)_{i\in I}$. 已知 $E:=\bigvee_{i\in I}E_{i}$ 是 $F$ 的 Galois 扩张, 应用群的嵌入

$$
\text{Gal}(E|F)\longrightarrow\prod_{i\in I}\text{Gal}(E_{i}|F)
$$

$$
\sigma\longmapsto(\sigma|_{E_i})_{i\in I}
$$

即得余下断言.

今后取定 $F$ 及其可分闭包 $F^{\mathrm{sep}}$; 以下谈及 $F$ 的代数扩张时都假定在 $F^{\mathrm{sep}}$ 中. 在 $F$ 包含所有 $n$ 次单位根而且 $n$ 和 $\operatorname{char}(F)$ 互素 (或 $n=\operatorname{char}(F)>0$) 的前提下, 经典 Kummer 理论 (或 Artin–Schreier 理论) 描述了 $F$ 的所有指数 $n$ 的交换扩张. 本节予以统一的处理. 以下结果都可以在一个给定的有限 Galois 扩张 $L|F$ 中操作, 这里处理无穷情形, 读者当借机锻炼自己对无穷 Galois 对应的掌握.

照例记绝对 Galois 群为 $\Gamma_{F}:=\operatorname{Gal}(F^{\text{sep}}|F)$, 左作用在 $F^{\text{sep}}$ 上; 易见 $F^{\text{sep}}$ 也是任意子扩张 $E|F$ 的可分闭包, 故无妨记 $\Gamma_{E}:=\operatorname{Gal}(F^{\text{sep}}|E)$. 本节考虑两种情形

交换群 $A:=\begin{cases}(F^{\mathrm{sep}})^{\times},&\text{(群运算为域的乘法)}\\F^{\mathrm{sep}},&\text{(群运算为域的加法)}.\end{cases}$ (9.6)

以下一律将 $A$ 的群运算写作 $+$. 在 $A$ 上有自然的 $\Gamma_{F}$-作用, 它保持群结构, 亦即 $\sigma(a+a')=\sigma(a)+\sigma(a')$. 将 $(F^{\mathrm{sep}})^{\times}$ 的群运算也写作 $+$ 也许有些滑稽, 但便于保持符号的统一. 这套理论可以容许更抽象的 $A$, 详见 [35, IV.3].

<!-- page 363 -->

对于任意子群 $H\subset\Gamma_{F}$ 和任意子扩张 $E|F$，记

$$
A^{H}:=\{a\in A:\forall\sigma\in H,\sigma(a)=a\},
$$

$A_{E}:=A^{\Gamma_E}=E$ 或 $E^{\times}$, 按 $A$ 的选取而定.

因此 $\Gamma_{F}$ 在 $A_{E}$ 上的作用透过 $\Gamma_{F}/\Gamma_{E}=\mathrm{Gal}(E|F)$ 分解, 而且

$$
A=\bigcup_{E|F:\text{有限}}A_{E}.\tag{9.7}
$$

◇ 化用群表示理论的一些想法，给定 $A$ 上保持群结构的 $\Gamma_{F}$-作用相当于赋 $A$ 以左 $\mathbb{Z}[\Gamma_{F}]$-模结构，这里 $\mathbb{Z}[\Gamma_{F}]$ 表 $\Gamma_{F}$ 的群环 (定义 5.6.3)：群作用和模乘法由

$$
\mathbb{Z}[\Gamma_{F}]\times A\longrightarrow A
$$

$$
\left(\sum_{\sigma}a_{\sigma}\sigma,a\right)\longmapsto\sum_{\sigma}a_{\sigma}\sigma(a),\quad(\text{有限和}).
$$

相互确定. 性质 (9.7) 也称为 $\mathbb{Z}[\Gamma_{F}]$-模 $A$ 的 “光滑性”. 本节主要在符号上诉诸模论诠释, 例如 $(\sigma+\tau)(a)=\sigma(a)+\tau(a)$ 等等, 这种记法是十分方便的.

◇ 设 $L|F$, $E|F$ 都是 Galois 子扩张, $[L:E]<\infty$. 定义相应的范数映射为

$$
\begin{aligned}\mathcal{N}_{L|E}:A_{L}&\longrightarrow A_{E}\\a&\longmapsto\sum_{\sigma\in\Gamma_E/\Gamma_L}\sigma(a).\end{aligned}
$$

◇ 因为这里具体将 $A$ 选作 $F^{\mathrm{sep}}$ 的子集, 对于任意子集 $S\subset A$ 都可以谈论它在 $F$ 上生成的子扩张 $F(S)|S$.

定义 9.6.3 (Tate 上同调) 对于 (9.6) 中的 $A$ 和有限 Galois 扩张 $E|F$, 定义商群

$$
\hat{\mathrm{H}}^{-1}(E|F,A_{E}):=\ker\left(\mathcal{N}_{E|F}\right)\bigg/\sum_{\sigma\in\operatorname{Gal}(E|F)}(\sigma-1)A_{E}.
$$

这是良定的: 对任意 $\sigma\in\operatorname{Gal}(E|F)$ 皆有 $\mathcal{N}_{E|F}(\sigma(a))=\mathcal{N}_{E|F}(a)$, 从而 $\mathcal{N}_{E|F}((\sigma-1)(a))=0$. 在 Galois 上同调的理论中, $\hat{H}^{-1}$ 实为 Tate 上同调函子列 $\hat{H}^{i}$ 的一员 $(i\in\mathbb{Z})$; 本节只用到 $\hat{H}^{-1}$, 且不涉及较深入的性质.

引理 9.6.4 当 $E|F$ 是循环扩张时, $\sum_{\sigma\in\operatorname{Gal}(E|F)}(\sigma-1)A_{E}=(\tau-1)(A_{E})$, 这里 $\tau\in\operatorname{Gal}(E|F)$ 是任意生成元.

<!-- page 364 -->

证明 应用群环 $\mathbb{Z}[\mathrm{Gal}(E|F)]$ 中的等式 $\tau^{k}-1=(\tau-1)\cdot\sum_{i=0}^{k-1}\tau^{i}$.

我们还需要选定一个左 $\mathbb{Z}[\Gamma_{F}]$-模的满同态 $\wp:A\to A$，服从于以下条件：存在 $n\in\mathbb{Z}_{\geq1}$ 使得

$$
\mu_{\wp}:=\ker(\wp)\simeq\mathbb{Z}/n\mathbb{Z},\quad\mu_{\wp}\subset A_{F}.
$$

在本节的具体场景中，$(A,\wp)$ 有以下两类选择.

例 9.6.5 (经典 Kummer 理论) 选定正整数 $n$，并取 $A:=(F^{\mathrm{sep}})^{\times}$（此处将群运算写回乘法），定理 8.6.2 表明此时 $\mathcal{N}_{L|E}:a\mapsto\prod_{\sigma\in\mathrm{Gal}(L|E)}\sigma(a)$ 无非是 Galois 扩张的范数映射 $N_{L|E}$. 我们假设

◇ 或者 $\operatorname{char}(F)=0$, 或者 $p:=\operatorname{char}(F)>0$ 而 $p\nmid n$;

$\diamond F^{\times}$ 包含所有 $n$ 次单位根.

取同态

$$
\wp:(F^{\text{sep}})^{\times}\longrightarrow(F^{\text{sep}})^{\times}
$$

$$
a\longmapsto a^{n}.
$$

条件确保 $(X^{n}-b)'=nX^{n-1}$ 与 $X^{n}-b$ 在 $F[X]$ 中无公因子, 故 $\wp$ 为满射. 此外 $\mu_{\wp}=\{\zeta\in F^{\mathrm{sep}}:\zeta^{n}=1\}\subset F^{\times}$ 同构于 $\mathbb{Z}/n\mathbb{Z}$.

例 9.6.6 (Artin–Schreier 理论) 设 $n=p:=\operatorname{char}(F)>0$. 取 $A:=F^{\mathrm{sep}}$. 定理 8.6.2 表明此时 $\mathcal{N}_{L|E}$ 无非是 Galois 扩张的迹映射 $\mathrm{Tr}_{L|E}$. 取

$$
\wp:F^{\text{sep}}\longrightarrow F^{\text{sep}}
$$

$$
a\longmapsto a^{p}-a.
$$

易见 $\wp(a+b)=\wp(a)+\wp(b)$, 而且 $(X^{p}-X)'=-1$ 确保 $\wp$ 为满射. 此外 $\mu_{\wp}=\{\zeta\in F^{\mathrm{sep}}:\zeta^{p}=\zeta\}=\mathbb{F}_{p}$, 故 $\mu_{\wp}\simeq\mathbb{Z}/p\mathbb{Z}$.

无论 $(A,\wp)$ 如何选取, 我们一律赋予 $\mu_{\wp}$ 离散拓扑, 并且定义

$\mathrm{Hom}_{c}(\Gamma_{F},\mu_{\wp}):=\{\text{同态 }\xi:\Gamma_{F}\to\mu_{\wp}$，透过某个有限的 $\mathrm{Gal}(E|F)$ 分解$\}$
$=\{\text{同态 }\xi:\Gamma_{F}\to\mu_{\wp}$，对 Krull 拓扑连续}\}$ (9.8)
$=\mathrm{Hom}_{c}(\mathrm{Gal}(F_{n}|F),\mu_{\wp}),\quad F_{n}|F:\text{极大指数 }n\text{ 扩张.}$

命 $(\xi+\eta)(\sigma)=\xi(\sigma)+\eta(\sigma)$ 使 $\mathrm{Hom}_{c}(\Gamma_{F},\mu_{\wp})$ 成为交换群. 最后定义

$$
\chi:A_{F}\longrightarrow\mathrm{Hom}_{\mathrm{c}}(\Gamma_{F},\mu_{\wp})
$$

$$
a\longmapsto[\chi_{a}(\sigma)=(\sigma-1)(\alpha)],\quad\alpha\in\wp^{-1}(a).
$$

<!-- page 365 -->

以下说明映射 $\chi$ 是良定的同态:

◇ $\wp((\sigma-1)(\alpha))=(\sigma-1)\wp(\alpha)=(\sigma-1)(a)=0$ 蕴涵 $\chi_{a}(\sigma)\in\mu_{\wp}$;

◇$\mu_{\wp}\subset A_{F}$ 蕴涵 $\chi_{a}(\sigma)$ 无关 $\alpha$ 的选取;

◇ 由 $\sigma\tau-1=\sigma(\tau-1)+(\sigma-1)$ 知 $\chi_{a}:\Gamma_{F}\to\mu_{\wp}$ 为群同态;

◇ 用 (9.7) 取有限 Galois 扩张 $E|F$ 使得 $\alpha\in A_{E}$, 则 $\chi_{a}$ 透过 $\Gamma_{E}$ 分解;

◇ 易证 $\chi_{a+b}(\sigma)=\chi_{a}(\sigma)+\chi_{b}(\sigma)$, 因此 $\chi$ 是群同态.

今后也引入记法 $\chi(a,\sigma)=\chi_{a}(\sigma)$，它对两个变元 $a,\sigma$ 皆有加性。最后，$\chi_{a}=0\iff\alpha\in A_{F}\iff a\in\wp(A_{F})$.

在定理 9.6.9 和 9.6.10 中，将分别对例 9.6.5 和 9.6.6 证明

$$
E|F\text{ 是循环扩张 }\implies\hat{\mathrm{H}}^{-1}(E|F,A_{E})=0.\tag{9.9}
$$

我们且承认这一关键性质, 先来陈述 Kummer 理论的两个主定理.

定理 9.6.7 给定 $(A,\wp)$, $\mu_{\wp}\simeq\mathbb{Z}/n\mathbb{Z}$, 并定义 $\chi$ 如上, 则有交换群的正合列 (定义 4.3.7):

$$
0\to\mu_{\wp}\to A_{F}\xrightarrow{\wp}A_{F}\xrightarrow{\chi}\underbrace{\operatorname{Hom}_{c}(\Gamma_{F},\mu_{\wp})}_{=\operatorname{Hom}_{c}(\operatorname{Gal}(F_n|F),\mu_{\wp})}\to0.
$$

证明 若不管末项 0，则正合性已由以上讨论说明。关键在证明末项正合，亦即 $\chi$ 的满足。给定 $f\in\mathrm{Hom}_{c}(\Gamma_{F},\mu_{\wp})$，取中间域 M 使得 $\ker(f)=\Gamma_{M}$，则 f 分解为 $\Gamma_{F}\to\mathrm{Gal}(M|F)\hookrightarrow\mu_{\wp}$；由此亦见 M|F 是指数 n 的有限交换扩张。利用有限交换群的结构定理（推论 6.7.9）将 $G:=\mathrm{Gal}(M|F)$ 分解为循环子群的直积 $\prod_{i=1}^{n}H_{i}$。令 $K_{i}:=\prod_{j\neq i}H_{j}$。于是仅须固定 i，考虑只在 $H_{i}$ 上非零，亦即透过 $G\to G/K_{i}$ 分解的 f 即可。取中间域 E 使得 $\mathrm{Gal}(M|E)=K_{i}$，那么 $\mathrm{Gal}(E|F)=G/K_{i}\simeq H_{i}$ 是循环群。现在满足性归结为：对指数 n 的循环有限子扩张 $E|F$，证明每个同态 $f:\mathrm{Gal}(E|F)\to\mu_{\wp}$ 都属于 $\mathrm{im}(\chi)$。

选定 $\mathrm{Gal}(E|F)$ 的生成元 $\tau$，命 $\eta:=f(\tau)$，于是 $\mathcal{N}_{E|F}(\eta)=[E:F]f(\tau)=0$。引理 9.6.4 和 (9.9) 断言的 $\hat{\mathrm{H}}^{-1}(E|F,A_{E})=0$ 遂保证

$$
\exists\alpha\in A_{E},\eta=(\tau-1)(\alpha).
$$

进一步，从 $(\tau-1)\wp(\alpha)=\wp((\tau-1)(\alpha))=\wp(\eta)=0$ 导出 $a:=\wp(\alpha)\in A_{E}$. 于是乎 $\chi_{a}(\tau)=\eta=f(\tau)$，如愿导出 $\chi_{a}=f$. $\square$

<!-- page 366 -->

定理 9.6.8 给定 $(A,\wp)$ 和 $n$ 如上, 则有互逆的双射

{子群 $\Delta:\wp(A_{F})\subset\Delta\subset A_{F}$} $\xleftarrow{1:1}\{E|F:\text{指数 }n\text{ 的交换扩张}\}$

$$
\Delta\longmapsto F(\wp^{-1}(\Delta))
$$

$\wp(A_{E})\cap A_{F}\rightleftarrow E,$

并且当 $\Delta\leftrightarrow E|F$ 时从 $\chi$ 导出群同构

$$
\Delta/\wp(A_{F})\to\operatorname{Hom}_{c}(\operatorname{Gal}(E|F),\mu_{\wp}),\quad\operatorname{Gal}(E|F)\xrightarrow[\text{同胚}]{\sim}\operatorname{Hom}(\Delta/\wp(A_{F}),\mu_{\wp}).\tag{9.10}
$$

证明 从先前定义的 $\chi(a,\sigma)=\chi_{a}(\sigma)$ 构造一对映射

{子群 $\Delta:\wp(A_{F})\subset\Delta\subset A_{F}\}\Longleftrightarrow\left\{\Gamma\triangleleft^{\text{闭}}\Gamma_{F}:\Gamma_{F}/\Gamma\text{ 交换并且有指数 }n\right\}$

$\frac{Galois\text{ 对应}}{\bar{\Gamma}=\Gamma_{F}/\Gamma}\{\bar{\Gamma}\subset\operatorname{Gal}(F_{n}|F):\text{闭子群}\}$

$$
\Delta\xmapsto{\text{恒等}}\Gamma:=\left\{\gamma\in\Gamma_{F}:\chi(\Delta,\gamma)\stackrel{\text{恒等}}{=}1\right\}
$$

$$
\Delta:=\left\{a\in A_{F}:\chi(a,\Gamma)\stackrel{\text{恒等}}{=}1\right\}\longleftrightarrow\Gamma.\tag{9.11}
$$

映射 $\leftarrow$ 良定是显然的. 接着观察到 $\to$ 也良定: 闭子群之交 $\bigcap_{\delta\in\Delta}\ker(\chi_{\delta})=\Gamma$ 仍闭. 又因为 $\gamma\mapsto\chi(\cdot,\gamma)$ 诱导群嵌入 $\Gamma_{F}/\Gamma\hookrightarrow\operatorname{Hom}(\Delta/\wp(A_{F}),\mu_{\wp})$, 故 $\Gamma_{F}/\Gamma$ 确实是有指数 $n$ 的交换群.

从 $\chi$ 的定义可见 $\chi(\Delta,\gamma)=1$ 等价于 $\gamma$ 固定 $F(\wp^{-1}(\Delta))$，而 $\chi(a,\Gamma_{E})=1$ 等价于 $a\in\wp(A_{E})$，于是在 Galois 对应 $\Gamma=\Gamma_{E}\leftrightarrow E$ 下，(9.11) 无非是定理所断言的双射。剩下的任务是证明 (9.11) 的映射互逆，并且 $\chi$ 诱导出 $\Delta/\wp(A_{F})\rightsquigarrow\operatorname{Hom}_{c}(\Gamma_{F}/\Gamma,\mu_{\wp})$ 和 $\Gamma_{F}/\Gamma\rightsquigarrow\operatorname{Hom}(\Delta/\wp(A_{F}),\mu_{\wp})$。

后续推导是拓扑群理论中 Pontryagin对偶性[63,第三章]的标准结果. 此处将从代数角度勾勒. 考虑不带拓扑(或曰带离散拓扑)的指数$n$交换群$A$,构成的范畴记为$\mathcal{I}_{n}$. 若考虑兼为pro-有限群的$A$(定义4.10.5), 相应范畴记为$\mathcal{P}_{n}$, 这时$A$成为紧Hausdorff群, 而态射取作连续同态. 择定同构$\mu_{\varphi}\simeq\frac{1}{n}\mathbb{Z}/\mathbb{Z}$.

1. 设 $A$ 属于 $\mathcal{I}_{n}$, 定义 $A^{\vee}:=\operatorname{Hom}(A,\mu_{\wp})=\operatorname{Hom}(A,\mathbb{Q}/\mathbb{Z})$. 一般而言 $A=\varinjlim A^{\flat}$, 其中 $A^{\flat}$ 取遍 $A$ 的有限生成子群; $A^{\flat}$ 和 $(A^{\flat})^{\vee}$ 自动是有限的. 于是 $A^{\vee}\simeq\varprojlim(A^{\flat})^{\vee}$ 自然是 $\mathcal{P}_{n}$ 的对象.

<!-- page 367 -->

2. 设 $A$ 属于 $\mathcal{P}_{n}$, 定义 $A^{\vee}:=\mathrm{Hom}_{c}(A,\mu_{\wp})=\mathrm{Hom}_{c}(A,\mathbb{Q}/\mathbb{Z})$. 一如既往, $\mathrm{Hom}_{c}$ 意谓同态须透过对某个开子群 $U$ 的商 $A/U$ 来分解. 这里 $A/U$ 自动是有限群, 论证和引理 9.2.3 (iii) 完全相同. 从 $\mathrm{Hom}_{c}$ 的定义导出 $A^{\vee}=\varinjlim_{U}(A/U)^{\vee}$, 视作 $\mathcal{I}_{n}$ 的对象.

观察到 $D:=(\cdots)^{\vee}$ 给出一对函子 $\mathcal{I}_{n}^{\mathrm{op}}\xleftarrow{D\infty}P_{n}$. 我们有自然同态 $\iota_{A}:A\to A^{\vee\vee}$ 映 $a$ 为 $[\lambda\mapsto\lambda(a)]\in(A^{\vee})^{\vee}$; 当 $A$ 离散时验证 $\iota_{A}(a)\in\mathrm{Hom}_{c}(A^{\vee},\mathbb{Q}/\mathbb{Z})$ 是毫无困难的. 自然性相当于说 $\iota=(\iota_{A})_{A}$ 给出函子间的态射 $\mathrm{id}_{\mathcal{I}_n}\to D^{\mathrm{op}}\circ D$ 和 $\mathrm{id}_{P_n}\to D\circ D^{\mathrm{op}}$. 今断言: $\iota_{A}$ 总是同构, 当 $A$ pro-有限时 $\iota_{A}$ 还是同胚.

若 $A$ 有限则 $A^{\vee}$ 亦有限，相应的同构无非是推论 6.7.11. 一般情形下:

◇ 当 $A=\varinjlim A^{\flat}$ 属于 $\mathcal{I}_{n}$, 则 $A^{\vee\vee}=\left(\varprojlim_{A^\flat}(A^{\flat})^{\vee}\right)^{\vee}\simeq\varinjlim_{A^\flat}(A^{\flat})^{\vee\vee}$.

◇ 当 $A=\varprojlim_{U}A/U$ 属于 $\mathcal{P}_{n}$, 则 $A^{\vee\vee}=(\varinjlim_{U}(A/U)^{\vee})^{\vee}\simeq\varprojlim_{U}(A/U)^{\vee\vee}$, 这自然也是同胚.

读者可自行验证下图交换, 所求性质于是化约到有限群的情形.

![](../images/5699a3abf1d13640c0453c92.png)

对于闭子群 $H\subset A$，记 $H^{\perp}:=\ker(A^{\vee}\xrightarrow{限制}H^{\vee})$，这是 $A^{\vee}$ 的闭子群。如在 (9.11) 中以定理 9.6.7 等同 $A_{F}/\wp(A_{F})\simeq\operatorname{Gal}(F_{n}|F)^{\vee}$，$(A_{F}/\wp(A_{F}))^{\vee}\simeq\operatorname{Gal}(F_{n}|F)$，那么两个方向的映射都形如 $H\mapsto H^{\perp}$；它们互逆相当于说 $H^{\perp\perp}=H^{\vee\vee}\subset A^{\vee\vee}$，其中取 $A$ 为 $A_{F}/\wp(A_{F})$ 或 $\operatorname{Gal}(F_{n}|F)$。性质 $H^{\perp\perp}=H^{\vee\vee}$ 是推论 6.7.12 (iii) 的明显类比，证明也全然相似：一切归结为同构 $\iota$。同理，断言的群同构可以比照推论 6.7.12 (i)，(ii) 来导出。口

定理 9.6.8 完全描述了 $F$ 的所有 (a) 指数 $n$ 交换扩张, 其中 $F$ 的特征不整除 $n$, 且 $F$ 含所有 $n$ 次单位根; (b) 指数 $p$ 交换扩张, 其中 $p=\operatorname{char}(F)>0$. 这些结果将在 §9.7 中小试身手.

我们回头来确立 (9.9)，这是以下两条定理的内容.

定理 9.6.9 (Hilbert 第 90 定理, 乘性版本) 设 $E|F$ 为有限循环 Galois 扩张, $\tau$ 为 $\operatorname{Gal}(E|F)$ 的一个生成元. 若 $a\in E^{\times}$ 满足 $\operatorname{N}_{E|F}(a)=1$, 则存在 $\alpha\in E^{\times}$ 使得 $a=\tau(\alpha)\alpha^{-1}$.

定理得名于 Hilbert 的 [19, §54, Satz 90]; Kummer 在分圆域情形更早得到了这个结果.

证明 令 $m:=[E:F]$. 根据 $\{\tau^{k}:0\leq k<m\}$的线性无关性质 (定理 9.5.1 中取

<!-- page 368 -->

$\Gamma=(E^{\times},\cdot)$，存在 $\gamma\in E^{\times}$ 使得在 $E$ 中有

$$
\beta:=\sum_{k=0}^{m-1}\left(\prod_{0\leq h<k}\tau^{h}(a)\right)\cdot\tau^{k}(\gamma)\neq0,
$$

其中约定 $k=0\implies\prod_{0\leq h<k}\tau^{h}(a)=1$. 因此

$$
\tau(\beta)=\sum_{k=0}^{m-1}\left(\prod_{1\leq h<k+1}\tau^{h}(a)\right)\cdot\tau^{k+1}(\gamma)=\sum_{k=1}^{m}\left(\prod_{1\leq h<k}\tau^{h}(a)\right)\cdot\tau^{k}(\gamma).
$$

与 $\beta$ 比较每个 $\tau^{k}(\gamma)$ 的系数: 分开考量 $\tau^{k}\neq1$ 与 $\tau^{k}=1$ 的情形并运用 $\prod_{h\in\mathbb{Z}/m\mathbb{Z}}\tau^{h}(a)=\mathrm{N}_{E|F}(a)=1$, 可得 $\tau(\beta)=a^{-1}\beta$. 取 $\alpha:=\beta^{-1}$. $\square$

定理 9.6.10 (Hilbert 第 90 定理, 加性版本) 设 $E|F$ 为有限循环 Galois 扩张, $\tau$ 为 $\operatorname{Gal}(E|F)$ 的一个生成元. 若 $a\in E$ 满足 $\operatorname{Tr}_{E|F}(a)=0$, 则存在 $\alpha\in E^{\times}$ 使得 $a=\tau(\alpha)-\alpha$.

证明 沿用记法 $(\sigma_{1}+\sigma_{2})(a)=\sigma_{1}(a)+\sigma_{2}(a)$，并且令 $m:=[E:F]$. 在定理 9.5.1 中取 $\Gamma=(E,+)$，可知存在 $\gamma\in E$ 使得 $\mathrm{Tr}_{E|F}(\gamma)\neq0$. 定义

$$
\beta:=\sum_{k=0}^{m-1}\left(\sum_{0\leq h<k}\tau^{h}(a)\right)\cdot\tau^{k}(\gamma),
$$

其中约定 $k=0\implies\sum_{0\leq h<k}\tau^{h}(a)=0\cdot a=0$. 同样有

$$
\tau(\beta)=\sum_{k=1}^{m}\left(\sum_{1\leq h<k}\tau^{h}(a)\right)\cdot\tau^{k}(\gamma);
$$

仍与 $\beta$ 比较每个 $\tau^{k}(\gamma)$ 的系数, 分开考量 $\tau^{k}\neq1$ 和 $\tau^{k}=1$ 并应用 $(\sum_{h\in\mathbb{Z}/m\mathbb{Z}}\tau^{h})(a)=\mathrm{Tr}_{E|F}(a)=0$ 可得

$$
\beta-\tau(\beta)=\sum_{k\in\mathbb{Z}/m\mathbb{Z}}a\tau^{k}(\gamma)=\operatorname{Tr}_{E|F}(\gamma)a.
$$

取 $\alpha:=-\mathrm{Tr}_{E|F}(\gamma)^{-1}\beta$.

<!-- page 369 -->

# 9.7 根式解判准

重温定义 4.7.1, 说一个有限群 $G$ 可解相当于说存在 $G$ 的一列子群 $G=G_{0}\supset\cdots\supset G_{k}=\{1\}$, 其中 $G_{i+1}\lhd G_{i}$, 使得每个子商 $G_{i}/G_{i+1}$ 都交换. 加细为合成列 (定义 4.6.3) 后可知这等价于说 $G$ 的合成因子都是素数阶循环群.

沿用定义 9.1.1 之约定, 我们可以谈论一个有限 Galois 扩张 $E|F$ 是否可解; 不过在本节中, 将此概念推广到有限可分扩张会更方便. 以下选定代数闭包 $\overline{F}$ 并假设 $E\subset\overline{F}$.

定义 9.7.1 称有限可分扩张 $E|F$ 是可解扩张，如果其正规闭包 $E^{\dagger}|F$ 是可解的，亦即 $G:=\mathrm{Gal}(E^{\dagger}|F)$ 是有限可解群。等价的说法是：$E|F$ 可以嵌入一个有限 Galois 扩张 $L|F$ 使得 $\mathrm{Gal}(L|F)$ 可解。

群论引理 4.7.6 断言可解群的商和子群皆可解. 回忆到 $\overline{F}|F$ 的 Galois 子扩张 $L|F$ 包含 $E$ 当且仅当 $L\supset E^{\dagger}$, 此时 Galois 对应给出 $\mathrm{Gal}(L|F)\twoheadrightarrow\mathrm{Gal}(E^{\dagger}|F)$, 这就表明定义中的两种说法相互等价.

定义9.7.2 称一个可分扩张$E|F$有根式解, 如果存在可分扩张的塔

$$
F=E_{0}\subset E_{1}\subset\cdots\subset E_{k}
$$

使得 $E\subset E_{k}$，而且对每个 $0\leq i<k$，以下两种情形必居其一：

(i) $E_{i+1}=E_{i}(\alpha)$, 其中 $\alpha$ 是 $X^{n}-a$ 的根, $a\in E_{i}^{\times}$ 而 $n\in\mathbb{Z}_{\geq1}$ 不被 $\operatorname{char}(F)$ 整除;

(ii) $E_{i+1}=E_{i}(\alpha)$, 其中 $\alpha$ 是 $X^{p}-X-a$ 的根, $a\in E_{i}$ 而 $p:=\operatorname{char}(F)>0$.

将 (ii) 叫做根式或许有些别扭, 但由以下主定理观之则纯乎自然. 此外, 以上定义排除了形如 $E=F(\sqrt[p]{a})$ 的 “根式” 扩张, 其中 $p=\operatorname{char}(F)>0$, 否则必须处理稍加复杂的非可分情形, 命题 8.7.7 可以照料这点, 不过我们不愿节外生枝.

定理 9.7.3 (É. Galois) 有限可分扩张 $E|F$ 有根式解当且仅当它是可解扩张.

证明 先证明有根式解 $\Longrightarrow$ 可解. 设 $F=E_{0}\subset\cdots\subset E_{k}$ 如定义 $9.7.2,E_{k}\supset E$ 而 $E_{i+1}=E_{i}(\alpha_{i+1})$. 取 $m$ 为所有情形 (i) 中出现的 $n$ 之最小公倍数, $\operatorname{char}(F)\nmid m$. 取 $m$ 次本原单位根 $\zeta\in F^{\mathrm{sep}}$ 并定义 $E'_{i}:=E_{i}(\zeta)$. 扩张 $E'_{k}|F$ 的正规闭包是一个 Galois 扩张 $L|F$. 记 $\operatorname{Gal}(L|F)=\{\eta_{1},\eta_{2},\ldots,\eta_{[E:F]}\}$, 那么 $L|F$ 是所有 $\eta_{i}(E'_{k})$ 之复合, 故由下述元素生成

$$
\zeta,\eta_{1}(\alpha_{1}),\eta_{2}(\alpha_{1}),\ldots,\eta_{1}(\alpha_{2}),\eta_{2}(\alpha_{2}),\ldots,\eta_{1}(\alpha_{3}),\eta_{2}(\alpha_{3}),\ldots
$$

循序向 $F$ 逐步添进这列元素, 得到新的扩张塔 $F=L_{0}\subset L_{1}\subset\cdots\subset L_{h}=L$. 除了首

<!-- page 370 -->

段 $L_{1}=F(\zeta)$，它的每一段仍然划为 (i)，(ii) 两种情形，而且情形 (i) 中出现的指数 $n$ 的集合 (不计重数) 并无改变. 下面分析每段扩张 $L_{i+1}|L_{i}$.

$\triangleright i=0$: 首段 因为 $(m,p)=1$，命题 9.4.3 断言 $F(\zeta)=L_{1}|F$ 为交换扩张.

$\triangleright i\geq1$: 情形 (i) 写作 $L_{i+1}=L_{i}(\sqrt[n]{a})$, 其中, $i\geq1$, $a\in L_{i}^{\times}$ 而 $\mathrm{char}(F)\nmid n$. 在例 9.6.5 的经典 Kummer 理论中取 $\Delta=\langle a\rangle\cdot L_{i}^{\times n}$ 并应用定理 9.6.8, 可知此段为指数 $n$ 的交换扩张.

▷ $i\geq1$: 情形 (ii) 写作 $L_{i+1}=L_{i}(\alpha)$, $\alpha^{p}-\alpha=a\in L_{i}$ 而 $i\geq1$. 在例 9.6.6 的 Artin–Schreier 理论中取 $\Delta:=\mathbb{Z}a+\{x^{p}-x:x\in L_{i}\}$, 同理可知此段是指数 $p$ 的交换扩张.

综之，命 $G_{i}:=\operatorname{Gal}(L|L_{i})$，则 $L_{i+1}|L_{i}$ 为 Galois 扩张，故 $G_{i+1}\lhd G_{i}$，给出群正规列 $G_{0}\supset G_{1}\supset\cdots$；其子商皆交换故 $G_{0}=\operatorname{Gal}(L|F)$ 可解。由 $E\subset L$ 导出 $E|F$ 为可解扩张。

接着证可解 $\Longrightarrow$ 有根式解. 不妨设 $E|F$ 是可解 Galois 扩张, 取定 $G:=\mathrm{Gal}(E|F)$ 的合成列 $G=G_{0}\supsetneq\cdots\supsetneq G_{k}=\{1\}$; 本节伊始已说明每个 $G_{i}/G_{i+1}$ 都是素数阶循环群. Galois 对应给出相应之

$$
F=E_{0}\subset\cdots\subset E_{k}=E,\quad E_{i}=E^{G_i},\text{ Gal}(E_{i+1}|E_{i})=G_{i}/G_{i+1}.
$$

设 $p:=\operatorname{char}(F)$, 取

$$
$m:=\{(G_{i}:G_{i+1}):0\leq i<k,p\nmid(G_{i}:G_{i+1})\}$中所有数的最小公倍数,
$$

并取 $m$ 次本原单位根 $\zeta\in F^{\mathrm{sep}}$. 置 $E'_{i}:=E_{i}(\zeta)$. 每个 $E'_{i+1}|E'_{i}$ 的 Galois 群都是 $G_{i}/G_{i+1}$ 的子群 (推论 9.2.5). 进一步:

若 $p\nmid(G_{i}:G_{i+1})$，于例 9.6.5 的经典 Kummer 理论中取 $n:=(G_{i}:G_{i+1})$，应用定理 9.6.8 可得

$$
E'_{i+1}=E'_{i}(\alpha),\quad\alpha^{n}=a\in(E'_{i})^{\times}.
$$

若 $p=(G_{i}:G_{i+1})$，应用例 9.6.6 的 Artin–Schreier 理论，同样得出

$$
E'_{i+1}=E'_{i}(\alpha),\quad\alpha^{p}-\alpha=a\in E'_{i}.
$$

综上, 扩张塔 $F\subset F(\zeta)=E'_{0}\subset\cdots\subset E'_{k}$ 满足定义 9.7.2 的条件, 而 $E'_{k}\supset E$ 故 $E|F$ 有根式解. 明所欲证. $\square$

附带一提,上述论证仅需定理 9.6.8 在有限扩张时的情形,其证明可以大大地简化.

现在试着从经典视角来打量这些结果.

给定非零多项式 $P\in F[X]$, 假定 $P$ 在 $\overline{F}$ 上无重根, 记其分裂域为 $L$, 那么 $L$ 也是 $F$ 的可分扩张; 定义 $\operatorname{Gal}(P):=\operatorname{Gal}(L|F)$, 不妨唤作 $P$ 的 Galois 群. 以上定理表明在

<!-- page 371 -->

定义 9.7.2 的意义下, $P$ 的根能用根式表达 (特征 $p>0$ 时有但书, 回忆定义中的 (ii) ) 当且仅当群 $\operatorname{Gal}(P)$ 可解. 另一方面, $\operatorname{Gal}(P)$ 的元素诱导根的置换, 而且完全由此置换确定, 因而若将 $P$ 的根编号为 $\alpha_{1},\ldots,\alpha_{n}\in L$, 则有群嵌入

$$
\text{Gal}(P)\hookrightarrow\mathfrak{S}_{n}.
$$

引理 9.7.4 给定无重根非零多项式 $P\in F[X]$, 则 $P$ 不可约当且仅当 $\operatorname{Gal}(P)$ 在 $P$ 的根集上的作用是传递的.

证明 对不可约的 $P$ 的任意一对根 $\alpha\neq\beta\in\overline{F}$，推论 8.3.8 给出 $\sigma\in\operatorname{Aut}_{F}(\overline{F})$ 使得 $\sigma(\alpha)=\beta$，将 $\sigma$ 限制到分裂域 $L$ 即是 $\operatorname{Gal}(P)$ 的元素. 反之设 $P=QR$ 可约，$\deg Q,\deg R\geq1$，则 $\operatorname{Gal}(P)$ 的作用不混合 $Q$ 和 $R$ 的根集，故不传递. $\square$

今后只考虑 $P$ 不可约的情形．我们自然要问：$\mathrm{Gal}(P)$ 是否可解？更广泛地说，如何从 $P$ 确定 $\mathrm{Gal}(P)$ 的群论性质，比如说它的合成因子？基于上述引理，至少知道 $\mathrm{Gal}(P)$ 在根集 $\xleftrightarrow{1:1}\{1,\ldots,n\}$ 上的作用传递．根的置换是极具体的对象，但要析取进一步的信息绝非易事．这些群论问题与经典方程理论中的预解式遥相呼应，Lagrange，Galois 等先贤多有阐发．这些问题不仅有理论上的兴趣，还是实际计算 Galois 群的必由之路．我们不拟在正文里涉入太深，但一个经典定理却不能不提．

定理 9.7.5 (N. H. Abel, P. Ruffini) 对于任意 $n\geq1$, 构作 $F$ 上的 $n$ 元有理函数域 $F(t_{1},\ldots,t_{n})$. 则多项式

$$
P:=X^{n}-t_{1}X^{n-1}+t_{2}X^{n-2}+\cdots+(-1)^{n}t_{n}\in F(t_{1},\ldots,t_{n})[X]
$$

不可约, 并且 $\mathrm{Gal}(P)\to\mathfrak{S}_{n}$. 特别地, 当 $n\geq5$ 时 $P$ 无法用根式求解.

这里取系数 $t_{1},\ldots,t_{n}$ 为独立变元, 意蕴在于考虑 $F$ 上 “一般的” $n$ 次首一多项式. 在这个意义下, “一般的” 五次以上多项式方程无根式解.

证明考虑 $n$ 元多项式环 $F[x_{1},\ldots,x_{n}]$, 其上有左 $\mathfrak{S}_{n}$-作用 $\sigma:f\mapsto f(X_{\sigma(1)},\cdots,X_{\sigma(n)})$. 习见的 $n$ 元初等对称多项式 $e_{1},\ldots,e_{n}$ (参见 §5.8) 由下式刻画

$$
\prod_{i=1}^{n}(X-x_{i})=X^{n}-e_{1}X^{n-1}+\cdots+(-1)^{n}e_{n},\quad X:\text{变元}.
$$

对称多项式基本定理 5.8.5 给出 F-代数的同构

$$
F(x_{1},\ldots,x_{n})^{\mathfrak{S}_n}=F(e_{1},\ldots,e_{n})\xleftarrow[\sim]{e_{i}\leftarrow t_{i}}F(t_{1},\ldots,t_{n}).
$$

借此视 $F(x_{1},\ldots,x_{n})$ 为 $F(t_{1},\ldots,t_{n})$ 的扩张. 从 $F(x_{1},\ldots,x_{n})^{\mathfrak{S}_n}=F(t_{1},\ldots,t_{n})$ 和引理 9.1.6 知 $F(x_{1},\ldots,x_{n})$ 是 $F(t_{1},\ldots,t_{n})$ 的 Galois 扩张, Galois 群实现为 $\mathfrak{S}_{n}$

<!-- page 372 -->

在 $\{x_{1},\ldots,x_{n}\}$ 上的当然作用. 然而 $\{x_{1},\ldots,x_{n}\}$ 无非是 $P$ 的根集, 于是导出 $F(x_{1},\ldots,x_{n})$ 是 $P$ 的分裂域, $\operatorname{Gal}(P)=\mathfrak{S}_{n}$, 而引理 9.7.4 蕴涵 $P$ 不可约. 当 $n\geq5$ 时应用推论 4.9.8 可知 $P$ 无法用根式求解. $\square$

回到 $\mathbb{Q}$ 上. 随机地选取次数 $n$ 的 $P\in\mathbb{Q}[X]$, 则 ($P$ 不可约 $\wedge$ $\operatorname{Gal}(P)=\mathfrak{S}_{n}$) 的发生概率在适当意义下是 $1$; 这是 van der Waerden 的结果 [44].

此外，无根式解不代表没有其它求解的进路，兹举一例．当系数在 $\mathbb{C}$ 上时，F. Klein 集 C. Hermite 等先驱之大成，在 1884 年提出了一套用楔形式解五次方程的手法，正二十面体的旋转群 $\mathfrak{A}_{4}$ 在其中大显身手；相关文献和现代语汇下的重述可见 [34]．楔形式是一类具有特殊对称性的复变函数，这么看来 Klein 的解法反而使五次方程复杂化了；此发现的真正价值毋宁说是揭示了一个跨领域的统一视野．这类发现向来是数学发展的重要动力．Klein 的眼界一贯宏大，他对五次方程和正二十面体的研究在楔形式理论发展初期正起到了这种作用．

对于 Galois 群还可以逆向思考: 给定一个基域, 如 $\mathbb{Q}$ 或有理函数域 $\mathbb{Q}(t)$ 等, 试问有哪些有限群能实现为其扩张的 Galois 群? 这类引人入胜的难题被称为 Galois 逆问题. 对于 $\mathbb{Q}$ 上情形, 重要的里程碑包括

$\diamond$ $\mathfrak{S}_{n}$, $\mathfrak{A}_{n}$ (D. Hilbert),

◇ 有限可解群 (I. R. Shafarevich),

$\diamond\ PSL(2,\mathbb{F}_{p}):=\mathrm{SL}(2,\mathbb{F}_{p})/\pm1$, 其中 $p$ 是满足某些二次剩余条件的奇素数 (施光彦),

◇ 俗称魔群的最大散在单群 $M$ (J. G. Thompson).

这份列表无论就任何标准都远非完备，更不足以说明其中深刻的群论，数论与几何技术；是以请感兴趣的读者移步 [38]。值得一提的是对于所谓有限 Lie 型群的情形，如上述的 $PSL(2,\mathbb{F}_{p})$ 乃至于更一般的 $PSL(2,\mathbb{F}_{q})$ 等等，晚近的研究时常诉诸 Galois 表示和模形式理论的深刻结果，后者从经典角度看可谓是分析学的一支。这表明了 Galois 理论旺盛的生命力，以及数学各领域间理所当然的互通声气。

关于 Galois 理论的其它经典课题, 技巧及简史, 不妨参阅 [58].

# 9.8 尺规作图问题

以下需要平面几何学的基础常识. 为了替作图问题建立一套代数模型, 首务是澄清尺规作图的几何意义. 给定平面的一个子集 $\mathcal{S}$, 由之可以构作

◇ 过任两点 $A,B\in\mathcal{S}$ 的直线;

◇以点 $x\in S$ 为圆心, 以某线段 $\overline{AB}$ 之长 $(A,B\in\mathcal{S})$ 为半径的圆.利用这般构作的线和圆, 定义 $\mathcal{S}'$ 为 $\mathcal{S}$ 与如下点集之并:

◇ 相异直线之交，

◇ 相异圆之交，

<!-- page 373 -->

◇线与圆之交.

如是反复, 遂有平面的子集链 $\mathcal{S}\subset\mathcal{S}'\subset\mathcal{S}''\subset\cdots$, 其并记作 $\mathrm{Con}(\mathcal{S})$. 行文至此, 不难明白 $\mathrm{Con}(\mathcal{S})$ 正是从 $\mathcal{S}$ 出发, 通过直尺 (画线) 和圆规 (作圆) 所能得到的所有点集.

在平面几何学中，有时还会在给定的点集中任取其一，或者取落在某个给定圆内/外的点，或者取落在某条给定直线一侧的点等等．由于此处研究的不是具体的作图问题，而是所有尺规可构的点，无须操心这些细节．关于平面几何与作图问题的深入讨论，[17] 是一部高观点而不失 Euclid 家法的著作．

在平面上建立坐标系. 具体地说, 我们要求 $\mathcal{S}$ 包含选定的原点 $(0,0)$ 和规定方向的单位长 $(1,0)$; 这么一来也能够以尺规作出单位圆, $y$ 轴和点 $(0,1)$. 不妨等同 $\mathbb{R}^{2}$ 与复平面 $\mathbb{C}$, 其中 $(x,y)\leftrightarrow x+y\sqrt{-1}\in\mathbb{C}$. 于是 $\operatorname{Con}(\mathcal{S})\subset\mathbb{C}$, 而构作角度相当于构作单位圆上的点. 这是作图问题代数化的第一步.

引理 9.8.1 给定子集 $\{0,1\}\subset\mathcal{S}\subset\mathbb{C}$, 则 $\mathrm{Con}(\mathcal{S})$ 是 $\mathbb{C}$ 的子域. 而且有

$$
\alpha^{2}\in\operatorname{Con}(\mathcal{S})\implies\alpha\in\operatorname{Con}(\mathcal{S}),
$$

$$
\alpha\in\text{Con}(\mathcal{S})\implies\bar{\alpha}\in\text{Con}(\mathcal{S}).
$$

证明 首先说明 $\mathrm{Con}(\mathcal{S})$ 对四则运算封闭. 显然 $\alpha\in\mathrm{Con}(\mathcal{S})\Longrightarrow-\alpha\in\mathrm{Con}(\mathcal{S})$. 复数加法可由平行四边形实作. 观察到复数 $\alpha\neq0$ 属于 $\mathrm{Con}(\mathcal{S})$ 当且仅当 $|\alpha|,\frac{\alpha}{|\alpha|}\in\mathrm{Con}(\mathcal{S})$. 现在给定 $\alpha,\beta\in\mathbb{C}$, 积 $\alpha\beta$ 的构作分成两步: 幅角之和与绝对值之积. 角度之和与差的作法是熟知的, 绝对值则可用相似三角形的性质相乘: 设 $\alpha,\beta>0$, 下图给出 $\gamma=\alpha\beta$:

![](../images/857e3b7ebbee92edbfbad3cd.png)

同理, 除法归结为正数相除的情形. 给定 $\gamma,\alpha>0$, 上图亦说明如何构作 $\beta=\gamma/\alpha$.

已知如何平分 $\alpha\in\mathbb{C}$ 的幅角, 平方根的构作归结为 $\alpha>0$ 的情形. 请端详下图:

![](../images/f0147aba86cd5662252d1be7.png)

$$
|AQ|=1,|QB|=\alpha.
$$

根据相似形的性质导出 $|PQ|=\sqrt{\alpha}$. 最后，共轭 $\alpha\mapsto\bar{\alpha}$ 无非是对实轴作镜射.

<!-- page 374 -->

此引理蕴涵 $\sqrt{-1}\in\operatorname{Con}(\mathcal{S})$ 和

$$
z\in\text{Con}(\mathcal{S})\iff\text{Re}(z),\text{Im}(z)\in\text{Con}(\mathcal{S}).
$$

定理 9.8.2 给定子集 $\{0,1\}\subset\mathcal{S}\subset\mathbb{C}$, 生成的子域记为 $\mathbb{Q}(\mathcal{S})$, 则复数 $z$ 满足 $z\in\operatorname{Con}(\mathcal{S})$ 当且仅当存在域扩张的塔

$$
\mathbb{Q}(\mathcal{S})=F_{0}\subset F_{1}\subset\cdots\subset F_{n}\subset\mathbb{C}
$$

其中 $z\in F_{n}$，而且对每个 $0\leq i<n$ 皆有 $[F_{i+1}:F_{i}]=2$。特别地，$z$ 在 $\mathbb{Q}(\mathcal{S})$ 上代数。易言之，尺规作图的本领不多不少正是四则运算和取平方根。

证明 我们将运用一个性质: 若 $E=F_{m}$ 和 $E'=F'_{n}$ 皆是如上的二次扩张塔的末项, 则其复合 $EE'$ 亦然. 这点极易对 $\max\{n,m\}$ 递归地证明.

设 $z$ 落在如上的 $F_{n}$ 中. 因为这里只涉及特征零的域, 二次扩张 $F_{i+1}|F_{i}$ 必为 $F_{i+1}=F_{i}(\sqrt{\alpha_{i}})$ 之形, $\alpha_{i}\in F_{i}^{\times}$. 配合引理 9.8.1 立得 $z\in F_{n}\subset\operatorname{Con}(\mathcal{S})$. 反之令 $z\in\operatorname{Con}(\mathcal{S})$. 回顾定义

$$
\text{Con}(\mathcal{S})=\bigcup_{k\geq0}\mathcal{S}^{(k)},\quad\mathcal{S}^{0}=\mathcal{S},\quad\mathcal{S}^{(k+1)}=(\mathcal{S}^{(k)})'.
$$

给定一族点 $z_{j}=x_{j}+y_{j}\sqrt{-1}\in\mathcal{S}^{(k)}(j=1,\ldots,m)$，并假设它们都落在同一个二次扩张塔 $\mathbb{Q}(\mathcal{S})=F_{0}\subset\cdots\subset F_{n}\subset\mathbb{C}$ 中；取复合后可假设 $F_{n}$ 对复共轭封闭. 从 $z_{1},\ldots,z_{m}$ 出发作直线和圆，其方程的系数都是 $x_{j},y_{j}$ 的多项式，因而也落在 $F_{n}$. 今探讨其间所有可能的交点，分成实部虚部考虑:

(a) 线交线: 相当于解 $F_{n}$ 上的二元线性方程组, 不必扩张 $F_{n}$;

(b) 线交圆: 相当于解一个系数在 $F_{n}$ 里的二次方程, 交点坐标落在 $F_{n}$ 的二次扩张里;

(c) 圆交圆: 如交两点, 圆方程相减给出过交点的直线; 如切于一点则给出公切线. 化约到线交圆的情形.

综之, $\mathcal{S}^{(k+1)}$ 的元素仍包含于二次扩张的塔. 证毕.

作为推论, $z\in\operatorname{Con}(\mathcal{S})$ 蕴涵 $[\mathbb{Q}(z,\mathcal{S}):\mathbb{Q}(\mathcal{S})]\in2^{\mathbb{Z}}$, 但其逆一般不真. 更完整的刻画可由 Galois 理论给出. 首先留意到定理 9.8.2 对 z 的刻画与有根式解扩张的刻画 (定义 9.7.2 和定理 9.7.3) 极为相近, 差异仅在于此处 $F_{i+1}$ 是由向 $F_{i}$ 添入平方根获得的, 条件更严. 这条性质同样可由群论刻画如下 (施于 $F=\mathbb{Q}(\mathcal{S})\subset\mathbb{C}$).

定理 9.8.3 设域 $F$ 的特征 $\neq2$ 而 $E|F$ 是可分有限扩张, 以下陈述等价.

(i) 存在二次域扩张的塔 $F=E_{0}\subset\cdots\subset E_{n}$ 使得 $E\subset E_{n}$;

(ii) 正规闭包 $E^{\dagger}|F$ 的 Galois 群是 $2$-群 (回顾定义 4.5.1).

<!-- page 375 -->

证明 重复定理 9.7.3 的论证可知 (i) 等价于 $G:=\mathrm{Gal}(E^{\dagger}|F)$ 有合成列 $G=G_{0}\supset\cdots\supset G_{n}=\{1\}$ 满足于 $G_{i}/G_{i+1}\simeq\mathbb{Z}/2\mathbb{Z}$，特别地 G 是 2-群；此处由于 $\mathrm{char}(F)\neq2$，不必再调用 Artin–Schreier 理论或添加单位根，状况简化不少。反之命题 4.7.9 蕴涵任意 2-群皆可解，故具有如是合成列。综上得 (i) $\Longleftrightarrow$ (ii)。□

I. M. Isaacs [20] 发现一个有趣的相关结果: 设不可约多项式 $P\in\mathbb{Q}[X]$ 的所有根都是实数. 假设其中一根 $\alpha$ 可由实根式表达, 这相当于说存在定义 9.7.2 中的塔 $\mathbb{Q}=E_{0}\subset\cdots\subset E_{n}\ni\alpha$, 但要求 $E_{n}\subset\mathbb{C}$ 且每一段 $E_{i+1}|E_{i}$ 添入的根都是实数, 那么 $\mathrm{Gal}(P)$ 是 2-群. 是故这类多项式的所有根都是尺规可构的.

对于最低要求 $\mathcal{S}=\{0,1\}$ 的情形, 域 $\operatorname{Con}:=\operatorname{Con}(\mathcal{S})$ 由经典意义下所有尺规可构的复数组成. 现在可以处理曾令无数数学爱好者绞尽脑汁的古希腊三大作图难题. 代数方法说明它们在尺规的约束下一般无解.

▷ 倍立方体 给定边长 $a$ 的正立方体, 如何构作另一个正立方体使其体积加倍? 此处将构作正立方体理解为构作其边长. 问题等于是从 $\mathcal{S}=\{0,1,a\}$ 出发构作 $b>0$ 使得 $b^{3}=2a^{3}$. 取 $a=1$, 则 $[\mathbb{Q}(2^{1/3}):\mathbb{Q}]=3\notin2^{\mathbb{Z}}$ 说明 $b$ 无法由尺规构作.

▷ 化圆为方 给定一个圆，能否以尺规构造一个面积等于圆面积的正方形？同样可将问题理解为构造正方形的边长，且可设圆半径为单位长 1，问题遂化为以尺规构作$\sqrt{\pi}$. 此问题的解答最终归结为 $\pi$ 的超越性.

三等分角 给定平面上的角度 $\theta$，求以尺规构造 $\theta/3$。前面说过构作角度 $\theta$ 相当于构作单位圆上的 $\omega:=e^{i\theta}$，三等分角问题相当于从 $\mathcal{S}=\{0,1,\omega\}$ 出发构造 $\eta:=e^{i\theta/3}$，$\eta^{3}=\omega$。为了说明一般而言 $\eta\notin\mathrm{Con}(\mathcal{S})$，以下取 $\theta:=\pi/3$：易见 $\omega=\frac{1+\sqrt{-3}}{2}\in\mathrm{Con}$，问题归结为证明 $\eta\notin\mathrm{Con}(\mathcal{S})=\mathrm{Con}$。设若不然，则 $\alpha:=\mathrm{Re}(\eta)=\cos(\theta/3)\in\mathrm{Con}$，然而三倍角公式 $\cos(3x)=4\cos^{3}x-3\cos x$ 导致

$$
4\alpha^{3}-3\alpha-\cos\theta=4\alpha^{3}-3\alpha-\frac{1}{2}=0.
$$

代换 $\beta=2\alpha$ 给出 $\beta^{3}-3\beta-1=0$; 容易验证 $X^{3}-3X-1\in\mathbb{Q}[X]$ 无有理根故不可约. 于是由

$$
[\mathbb{Q}(\alpha):\mathbb{Q}]=[\mathbb{Q}(\beta):\mathbb{Q}]=3\notin2^{\mathbb{Z}}
$$

知 $\alpha\notin$ Con, 矛盾.

以上对三等分角的处理导向了同样经典的作图问题: 有哪些正 $n$ 边形可由尺规构造? 这个问题可以精确地表述为: 哪些 $n\in\mathbb{Z}_{\geq1}$ 满足于 $\zeta_{n}:=e^{\frac{2\pi i}{n}}\in\text{Con}$? (请读者思之)

我们需要以下概念: 形如 $p=2^{2^a}+1$ 之素数称为 Fermat 素数. 注意到 $A\geq1$ 且 $2^{A}+1$ 为素数蕴涵 $A=2^{a}$, 这是因为若 $d$ 是 $A$ 的奇素因子, 则中学数学给出 $2^{A/d}+1\mid2^{A}+1$. 截至 2018 年, 已知的 Fermat 素数只有 $a=0,1,2,3,4$ 的情形.

<!-- page 376 -->

定理 9.8.4 正整数 $n$ 满足 $\zeta_{n}\in\text{Con}$ 当且仅当 $n$ 形如 $2^{a}p_{1}\cdots p_{k}$, 其中 $p_{1},\ldots,p_{k}$ 是相异的 Fermat 素数.

证明 应用定理 9.8.3, 问题归结为说明分圆扩张 $\mathbb{Q}(\zeta_{n})|\mathbb{Q}$ 的 Galois 群 $G_{n}$ 何时为 2-群. 令 $n=\prod_{p:\text{素数}}p^{n_p}$, 中国剩余定理配合定理 9.4.6 给出

$$
G_{n}\simeq(\mathbb{Z}/n\mathbb{Z})^{\times}\simeq\prod_{p:\text{素数}}(\mathbb{Z}/p^{n_p}\mathbb{Z})^{\times}.
$$

原问题化为研究 $(\mathbb{Z}/p^{m}\mathbb{Z})^{\times}$ 何时为 2-群. 由于该群有 $p^{m}-p^{m-1}=p^{m-1}(p-1)$ 个元素, 当 $p=2$ 时性质显然成立. 当 $p>2$ 时须要求 $m=1$, 而且此时得到 2-群的充要条件是 $p-1=2^{A}$, 其中 $A\in\mathbb{Z}_{\geq1}$. 此即等价于 $p$ 是 Fermat 素数. $\square$

对于特例 $n=17$，正 17 边形的尺规作法是 Gauss 在 1796 年给出的，详见 [17, §29]。以上证明还有一个简单的变奏如下。

命题 9.8.5 设 $\theta\in\mathbb{Q}\pi$，则 $\cos\theta$ 为有理数当且仅当 $\theta\in\{\frac{\pi\mathbb{Z}}{2},\frac{\pi\mathbb{Z}}{3}\}$.

由 $\sin\theta=\cos(\frac{\pi}{2}-\theta)$ 可推出 $\sin\theta$ 的情形, 兹不赘述.

证明 只需说明 “仅当” 方向. 若 $a:=\cos\theta\in\mathbb{Q}$，那么 $e^{i\theta}=\cos\theta+i\sin\theta\in\mathbb{Q}(i\sqrt{1-a^{2}})$. 令 $\theta=\frac{2\pi m}{n}$，$(n,m)=1$，则 $\mathbb{Q}(\zeta_{n})=\mathbb{Q}(e^{i\theta})$ 成为 $\mathbb{Q}$ 的 $\leq2$ 次扩张. 依旧利用 $\mathrm{Gal}(\mathbb{Q}(\zeta_{n})|\mathbb{Q})\simeq(\mathbb{Z}/n\mathbb{Z})^{\times}$ 并考虑 $n$ 的素因子分解知此时必有 $n=2,3,4,6$，可以逐一检验. $\square$

# 习题

1. 如果集合 $X$ 带有左 $\Gamma_{F}$-作用，并且 $\mathrm{Stab}_{\Gamma_F}(x)$ 对每个 $x\in X$ 皆是 $\Gamma_{F}$ 的开子群，则称 $X$ 为 $\Gamma_{F}$-集. 全体有限 $\Gamma_{F}$-集对等变映射构成范畴 $\Gamma_{F}$-Set. 另一方面，记 $F$-EtAlg 为全体平展 $F$-代数（定义 8.9.5）所成范畴，态射为 $F$-代数的同态. 证明 $\Gamma_{F}$-Set$^{\mathrm{op}}$ 同 $F$-EtAlg 等价. 提示 > 定义函子 $\Theta:\Gamma_{F}$-Set$^{\mathrm{op}}\to F$-EtAlg 如下. 给定 $X$，取 $\Theta(X)$ 为 $(F^{\mathrm{sep}})^{X}$ 的 $\Gamma_{F}$-不动子代数. 等变映射 $f:Y\to X$ 自然地诱导 $f^{*}:(F^{\mathrm{sep}})^{X}\to(F^{\mathrm{sep}})^{Y}$，进而导出 $\Theta(f)$. 拟逆函子可取为 $\mathrm{Hom}_{F\text{-}\mathrm{EtAlg}}(-,F^{\mathrm{sep}})$.

2. 设 $\mathbb{F}_{q}\subset F$. 仿照引理 8.4.14 的思路, 证明 $X^{q}-X-a\in F[X]$ 不可约当且仅当 $a\notin\{b^{q}-b:b\in F\}$; 证明此时 $F[X]/(X^{q}-X-a)$ 是 $F$ 的正规扩张.

3. 设 $F$ 为特征 $p$ 的有限域, $n\geq1$ 而 $f_{1},\ldots,f_{m}\in F[X_{1},\ldots,X_{n}]$. 假设它们的全次数满足

$$
\deg f_{1}+\cdots+\deg f_{m}<n.
$$

(i) 证明 $f_{1}=\cdots=f_{m}=0$ 在 $F^{n}$ 中的解数 $\equiv0\pmod{p}$. $\boxed{\text{提示}}$ 令 $q:=|F|$, 那么解数 $\mod{p}$ 同余 $\sum_{x\in F^n}\prod_{i=1}^{m}(1-f_{i}(x))^{q-1}$; 此外 $0\leq k<q-1\implies\sum_{a\in F}a^{k}=0$.

![](../images/aa971a7a224464cccf5e1bb2.png)

<!-- page 377 -->

(ii) 推出若 $(0,\ldots,0)$ 是 $f_{1}=\cdots=f_{m}=0$ 的解 (例如当 $f_{1},\ldots,f_{m}$ 皆齐次的情形), 则方程组必有一个不全为零的解.

此结果称为 Chevalley–Warning 定理. 它联系到以下概念: 称域 $F$ 为 $C_{1}$ 的, 如果 $F$ 上变元数目超过全次数的齐次多项式皆有 $\neq(0,\ldots,0)$ 的解. 因之有限域是 $C_{1}$ 域. 曾炯之首先研究了 $C_{1}$ 域, 相关性质可用于算术代数几何的研究.

4. 对任意素数 $p$ 和正整数 $n$，证明

$$
\Phi_{pn}(X)=\begin{cases}\Phi_{n}(X^{p}),&p\mid n\\\frac{\Phi_{n}(X^{p})}{\Phi_{n}(X)},&p\nmid n.\end{cases}
$$

5. 证明当 $n>1$ 时分圆多项式 $\Phi_{n}$ 的常数项总是 $1$.

6. 固定 $n\in\mathbb{Z}_{\geq1}$, 证明:

(i) 设 $p$ 是素数, $p\nmid n$, 则存在 $a\in\mathbb{Z}$ 使得 $\Phi_{n}(a)\equiv0\pmod{p}$ 当且仅当 $a\pmod{p}$ 是 $(\mathbb{Z}/p\mathbb{Z})^{\times}$ 中的 $n$ 阶元, 此时 $p\equiv1\pmod{n}$;

(ii) 证明数列 $1+n\mathbb{Z}_{\geq1}$ 中有无穷多个素数; 这是 Dirichlet 定理的特例.

7. 对分圆域 $\mathbb{Q}(\zeta_{n})$ 证明 $\mathbb{Q}(\zeta_{n})\cap\mathbb{R}=\mathbb{Q}(\zeta_{n}+\zeta_{n}^{-1})$. 计算它对 $\mathbb{Q}$ 的扩张次数.

8. 设 $p$ 为素数. 证明 $\mathbb{Q}(\zeta_{p})$ 包含唯一的满足 $[E:\mathbb{Q}]=2$ 的子域 $E$, 而且 $E\subset\mathbb{R}$ 当且仅当 $p\equiv1\pmod{4}$.

9. 以定理 9.5.1 搭配定理 8.6.2, 重新证明可分扩张的迹型式 $(x,y)\mapsto\mathrm{Tr}_{E|F}(xy)$ 非退化.

10. 确定 $\mathbb{Q}(\sqrt{2},\sqrt{3})$ 在 $\mathbb{Q}$ 上的次数, 描述 Galois 群并给出一组正规基.

11. 证明 Galois 扩张 $E|F$ 是交换扩张当且仅当它的每个有限子扩张 $M|F$ 皆是交换扩张.

12. 令 $D_{1},\ldots,D_{n}$ 为两两互素的无平方因子整数. 令 $L:=\mathbb{Q}(\sqrt{D_{1}},\ldots,\sqrt{D_{n}})$. 以 Kummer 理论证明 $L|\mathbb{Q}$ 是 Galois 扩张, 且 $\operatorname{Gal}(L|\mathbb{Q})$ 同构于 $(\mathbb{Z}/2\mathbb{Z})^{n}$.

13. 设 $P\in F[X]$ 为 $n\geq1$ 次无重根多项式，其根记为 $\alpha_{1},\ldots,\alpha_{n}\in F^{\mathrm{sep}}$，分裂域记为 $L$。回忆例 5.8.6 讨论的判别式 $\delta:=\prod_{i<j}(\alpha_{i}-\alpha_{j})^{2}$，它是 $P$ 的系数之多项式，而且无关根的排序。

(i) 证明 $\operatorname{Gal}(L|F)\cap\mathfrak{A}_{n}=\operatorname{Gal}\left(L\mid F(\sqrt{\delta})\right)$;

(ii) 在 $n=2,3$ 的情形求 $\delta(P)$ 的公式, 据此给出判定三次多项式的 Galois 群的一套办法.

14. 证明若子群 $H\subset\mathfrak{S}_{p}$ 含有一个对换和一个 $p$-循环 ($p$ 为素数)，则 $H=\mathfrak{S}_{p}$.

15. 假设次数为素数 $p$ 的不可约多项式 $P\in\mathbb{Q}[X]$ 恰有 $p-2$ 个实根, 证明 $\operatorname{Gal}(P)=\mathfrak{S}_{p}$. 具体给出 $p=3$ 的例子.

16. 以下探讨四次多项式 $P=X^{4}-a_{1}X^{3}+a_{2}X^{2}-a_{3}X^{2}+a_{4}\in F[X]$ 的 Galois 群, 此处设 $P$ 不可约而 $\operatorname{char}(F)\neq2$, 其分裂域记作 $L$.

(i) 证明 $F$ 上的四次不可约多项式皆无重根, 而且皆能化为以上形式.

<!-- page 378 -->

(ii) 设 $P$ 在 $L$ 里的根为 $x_{1},\ldots,x_{4}$, 定义

$$
u:=x_{1}x_{2}+x_{3}x_{4},
$$

$$
v:=x_{1}x_{3}+x_{2}x_{4},
$$

$$
w:=x_{1}x_{4}+x_{2}x_{3}.
$$

将 $G:=\operatorname{Gal}(L|F)$ 视为 $\mathfrak{S}_{4}$ 的子群, 证明 $F(u,v,w)=L^{G\cap V}$, 其中

$$
V:=\{1,(12)(34),(13)(24),(14)(23)\}\lhd\mathfrak{S}_{4},\quad V\simeq(\mathbb{Z}/2\mathbb{Z})^{2}.
$$

(iii) 证明

$$
Q:=(X-u)(X-v)(X-w)=X^{3}-a_{2}X^{2}+(a_{1}a_{3}-4a_{4})X-(a_{1}^{2}a_{4}+a_{3}^{2}-4a_{2}a_{4}),
$$

而且 $P,Q$ 有相同的判别式 $\delta\in F^{\times}$; 证明 $Q$ 的 Galois 群是 $G/G\cap V$. 一般称 $Q$ 为 $P$ 的三次预解式.

(iv) 分类 $\mathfrak{S}_{4}$ 的传递子群: (a) $\mathfrak{S}_{4}$, (b) $\mathfrak{A}_{4}$, (c) $V$, (d) 4 阶循环群 (两两共轭), (e) Sylow 2-子群 $\simeq D_{8}$ (两两共轭).

(v) 建立下表:

<table><tr><td>δ</td><td>\(Q\in F[X]\)</td><td>G</td><td>\(|G/G\cap V|\)</td></tr><tr><td>\(\notin F^{×2}\)</td><td>不可约</td><td>\(\mathfrak{S}_{4}\)</td><td>6</td></tr><tr><td>\(\in F^{×2}\)</td><td>不可约</td><td>\(\mathfrak{A}_{4}\)</td><td>3</td></tr><tr><td>\(\notin F^{×2}\)</td><td>可约</td><td>\(D_{8}\) 或 \(\mathbb{Z}/4\mathbb{Z}\)</td><td>2</td></tr><tr><td>\(\in F^{×2}\)</td><td>可约</td><td>V</td><td>1</td></tr></table>

17. 继续考虑上题中 $\delta\notin F^{\times2}$ 而 $Q$ 可约的情形, 此时 $Q$ 的分裂域是 $F(\sqrt{\delta})$. 若 $P$ 在 $F(\sqrt{\delta})$ 上可约则 $G\simeq D_{8}$, 否则 $G\simeq\mathbb{Z}/4\mathbb{Z}$. 然而这并不是唯一的区分方法.

18. 补全定理 9.8.3 的证明.

19. 有序域指的是一个域 $F$ 配上一个子集 $P\subset F$ (称为正锥), 满足于

◇ $x,y\in P\implies x+y,xy\in P;$

◇ $F=P\sqcup\{0\}\sqcup(-P)$.

证明

(i) 定义 $x<y\iff y-x\in P$ 将使 $(F,\leq)$ 成为全序集;

(ii) $0<x<y\implies x^{-1}>y^{-1}>0$

(iii) $x<y$, $z>0$ 蕴涵 $xz<yz$;

(iv) 任意平方和皆 $\geq0$, 特别地 $\operatorname{char}(F)=0$;

(v) $-1$ 不能表为平方和. 由此证明 $\mathbb{C}$ 无法被赋予有序域结构.

20. 假设有序域 $F$ 满足条件 (a) $P=F^{\times2}$ (因此序由 $F$ 的域结构完全确定); (b) 任意奇数次 $P\in F[X]$ 在 $F$ 中有根. 依序证明

<!-- page 379 -->

(i) F 的奇数次有限扩张只有 F 本身;

(ii)$[F(\sqrt{-1}):F]=2$且$F(\sqrt{-1})$中任何元素皆有平方根;

(iii) 应用引理 8.2.6 导出 $F(\sqrt{-1})$ 是代数闭域.

提示 设 $P\in F[X]$ 为不可约多项式，令 $L|F$ 为 $P\cdot(X^{2}+1)$ 的分裂域，$G:=\text{Gal}(L|F)$. 任何 Sylow 2-子群 $H\subset G$ 皆给出奇数次扩张 $L^{H}|F$，故 $G$ 是 2-群. 若子群 $\text{Gal}(L|F(\sqrt{-1}))$ 非平凡，则命题 4.7.9 和 Galois 对应将给出 $F(\sqrt{-1})$ 在 $L$ 中的 2 次扩张，矛盾；若 $m=1$ 则必有 $L=F(\sqrt{-1})$.

显然 $F=\mathbb{R}$ 满足条件 (a) 和 (b)，而 $\mathbb{C}=\mathbb{R}(\sqrt{-1})$，于是此题给出代数基本定理的又一证明，习见的其它证明则更依赖于复变函数论等分析学工具。此处并不是要尽量剥离非代数的成分，用分析少者胜，而在于这些条件确实有助于洞悉代数基本定理的底蕴，并推至更广的情形。满足条件 (a)，(b) 的域 $F$ 称为实闭域，见 [49, 第 9 章]；Artin 和 Schreier 奠定了实闭域的一般理论，见 [28, Chapter XI]。或许更值得一书的是：实闭域可谓是模型论中 $o$-极小结构的先声，后者在几何学中有出色应用。

<!-- page 380 -->
