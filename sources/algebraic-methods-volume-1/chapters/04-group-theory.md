<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 103-158 | 第 4 章 群论 | engine: OXR API -->

<!-- page 103 -->

# 第四章 群论

群是代数学中最基本的结构之一. 本章涉及的内容大致有两类:

1. 形式构造, 包括幺半群和群的基本定义, 群作用, 直积, 自由群等概念, 这也是研究其它代数结构的基石.

2. 群本身的具体性质, 主要是组合面向, 包括有限群的 Sylow 三定理, 对称群和辫群的展示等. 这部分较富技巧性, 是群论引人入胜之处.

我们力求做到两者的交错搭配. 对于群论的基本概念, 本书不予连篇累牍的辨析, 但在形式性质及一些初等教材遗漏的重要构造 (如自由群, 完备化等) 方面则力求详备, 这也是为后续章节作铺垫. 至于群论的具体部分, 对称群可谓是群论和表示理论的思想泉源之一, 相关的 §4.9 是对此前理论的一次总操练. 有限生成交换群的分类是群论的另一个重要结果, 本书将其纳入模论处理, 见 §6.7.

尽管本章在逻辑上几乎是自足的, 我们期望读者对群有些许的基本认知. 此后凡论及群, 幺半群或其它代数结构组成的范畴时, 若无另外申明, 则一律沿用关于Grothendieck 宇宙的约定 2.1.4, 默认这些对象都是 “小” 的.

# 阅读提示

从 §4.1 到 §4.4 的内容属于群论的基础知识, 本章只是采取了一个稍广泛的框架. 随后的内容相较之下需要一定的技术, 然而也同样初等. §4.8 讨论的自由群无论怎么构造都难免琐碎, 本章从自由幺半群和融合积切入, 论证稍长但得到的结果更多, 实用上也是必要的.

如前所述，对称群 (§4.9) 是一类不得不谈的重要实例. 极限和完备化 (§4.10) 涉及一些点集拓扑的语言，对以后要陈述的无穷 Galois 理论不可或缺，更是从事进一步研究的必备素养.

本章的缺憾之一在于未探讨正多面体的旋转对称群, 这是几何直观与群论技巧的优美嵌合; 譬如正十二面体和正二十面体的群相同, 是 60 阶单群, 从它到交错群

<!-- page 104 -->

$\mathfrak{A}_{5}$ 的同构可用几何语言表述. 了解经典内容大有益处, 建议读者参阅相关教材如 [17, Chapter 8].

# 4.1 半群, 幺半群与群

本节借鉴 Bourbaki [3] 定义代数结构的进路, 思路是从带有二元运算的集合出发. 非空集合 $S$ 上的二元运算意谓一个映射 $S\times S\to S$, 一般用乘法记号写为 $(x,y)\mapsto x\cdot y$, 或索性简写为 $xy$; 二元运算可视作 $S$ 上的某种乘法. 反复操作可以得到形如 $x(yz)$, $(wx)(yz)$ 等等的表达式, 括号在此表示元素相乘的先后顺序. 如不致混淆, 我们经常略去结构 $(S,\cdot)$ 中的二元运算, 径以 $S$ 概括. Bourbaki 为这种混沌未开的结构起了个贴切的名字, 唤作 “岩浆” (法文: le magma).

首先收集关于 $(S,\cdot)$ 的一些初步概念.

◇ 在 $S$ 上定义新的二元运算 $\star$ 使得 $x\star y=y\cdot x$, 得到的新结构 $(S,\star)$ 记作 $S^{\mathrm{op}}$, 称为 $S$ 的相反结构.

◇ 若对所有 $x,y\in S$ 都有等式 $xy=yx$，则称 $S$ 满足交换律，或称 $S$ 是交换的；这等价于 $S=S^{\mathrm{op}}$.

若对所有 $x,y,z\in S$ 都有等式 $(xy)z=x(yz)$，则称 $S$ 满足结合律.

◇ 设 $u\in S$, 若相应的从 $S$ 到 $S$ 的左乘映射 $x\mapsto ux$ 是单射, 则称 $u$ 满足左消去律;
若右乘映射 $x\mapsto xu$ 是单射, 则称 $u$ 满足右消去律.

◇ 若 $A,B$ 为 $S$ 的子集, 定义

$$
AB:=\{ab:a\in A,b\in B\}\subset S;
$$

若 $A$ 或 $B$ 是独点集 $\{x\}$，则 $AB$ 相应地写作 $xB$ 或 $Ax$；在结合律的前提下还可以无歧义地定义子集 $ABC$, $ABCD$,...

◇ 若 $S$ 的子集 $A$ 满足 $AA\subset A$, 则称 $A$ 对乘法封闭.

◇ 元素 $1\in S$ 称为幺元或单位元, 如果

$$
\forall x\in S,x\cdot1=1\cdot x=x.
$$

注意到 $S$ 的幺元至多仅一个: 若 $1,1'\in S$ 皆为幺元, 则 $1=1\cdot1'=1'$. 此外 $S$ 的幺元也是 $S^{\mathrm{op}}$ 的幺元. 一些书籍将幺元记为 $e$.

<!-- page 105 -->

◇ 假设存在幺元 $1$. 对于元素 $x\in S$, 若存在 $y\in S$ 使得 $yx=1$, 则称 $x$ 左可逆而 $y$ 是 $x$ 的一个左逆; 若条件改为 $xy=1$, 则相应地得到右逆和右可逆元的定义. 左右皆可逆的元素称为可逆元. 幺元 $1$ 显然可逆.

定义 4.1.1 (半群与幺半群) 带有二元运算的非空集 $S$ 若满足结合律, 则称之为半群. 存在幺元的半群称为幺半群. 若 $M$ 是幺半群, 而子集 $M'\subset M$ 满足 (i) $M'$ 对乘法封闭, (ii) $1\in M'$, 则称 $M'$ 为 $M$ 的子幺半群.

对于半群 $S$, 结合律确保了任意元素 $x_{1},\ldots,x_{n}\in S$ 的连乘积 $x_{1}(x_{2}(\cdots x_{n})\cdots)$ 可以无歧义地写作 $x_{1}\cdots x_{n}$, 其解读与安插括号的方式无关. 当 $S$ 交换时, 此连乘积甚且与 $x_{1},\ldots,x_{n}$ 的顺序无关.

以下设 $M$ 是幺半群. 易证其中的左 (右) 可逆元满足左 (右) 消去律. 若 $x\in M$ 可逆, 则 $x$ 的左逆与右逆皆唯一并相等, 记为 $x^{-1}$. 论证如下: 若 $x$ 有左逆元 $y$ 和右逆元 $y'$, 则 $y'=(yx)y'=y(xy')=y$, 由此可一并导出左, 右逆的唯一性和等式. 所有可逆元构成的子集记为 $M^{\times}$, 它对乘法封闭, 实际上

$$
\forall x,y\in M^{\times},(xy)^{-1}=y^{-1}x^{-1}.
$$

定义 4.1.2 (群) 所有元素皆可逆的幺半群称为群. 群 $G$ 的基数 $|G|$ 称为它的阶.

任意幺半群 $M$ 的可逆元子集 $M^{\times}$ 对 $M$ 的乘法构成一个群, 称为 $M$ 的单位群. 根据先前关于二元运算的讨论, 可以定义交换幺半群或交换群的概念, 后者又称 Abel 群. 用同样套路定义相反幺半群或相反群, 并沿用符号 $G\mapsto G^{op}$.

对于 $n\in\mathbb{Z}_{\geq0}$ 和 $x\in M$, 我们引入记号

$$
x^{n}:=\underbrace{x\cdots x}_{n\text{项}}.
$$

特别地，$x^{0}:=1$，并且对可逆元有 $(x^{-1})^{n}=(x^{n})^{-1}$，后者可以无歧义地记作 $x^{-n}$.

约定 4.1.3 对于交换幺半群, 惯例是将其二元运算 $\cdot$ 写成加法 $+$, 并将幺元 1 写成 0, 元素 $x$ 的逆写成 $-x$; 但一些场合仍适用乘法记号. 必要时另外申明.

例 4.1.4 非负实数集 $\mathbb{R}_{\geq0}$ 对加法构成幺半群，而 $\mathbb{R}_{>0}$ 构成半群。进一步说，空间 $\mathbb{R}^{d}$ 中的任意闭凸锥 C 对向量加法构成幺半群，而 C 的内点集 $\operatorname{int}(C)$ 若非空则构成半群。两者皆交换。考虑锥中整点便得到幺半群 $C\cap\mathbb{Z}^{d}$ 及半群 $\operatorname{int}(C)\cap\mathbb{Z}^{d}$；它们一方面直接联系于线性不定方程和格点等计数组合学问题，另一方面则定义了一类称为仿射环面簇的几何对象。这些交换幺半群的结构远比相应的交换群要丰富的多。

例 4.1.5 (一般线性群) 考虑 $n\times n$ 实矩阵构成的集合 $M_{n}(\mathbb{R})$，并定义 $GL(n,\mathbb{R})$ 为其中的可逆矩阵构成的子集。显见 $M_{n}(\mathbb{R})$ 对矩阵乘法构成幺半群，其幺元为单位矩阵，但

<!-- page 106 -->

它不是群 (例: 零矩阵不可逆). 然而 $\mathrm{GL}(n,\mathbb{R})$ 对矩阵乘法则构成群, 它正是 $M_{n}(\mathbb{R})$ 的单位群. 这些结构在 $n>1$ 时非交换.

更一般地说, 对任意域 $F$ 依然能定义 $M_{n}(F)$ 和 $\mathrm{GL}(n,F)$, 后者称为 $F$ 上的一般线性群; 域是一种能作加减乘除的代数结构, 如大家熟悉的 $\mathbb{Q}$, $\mathbb{R}$, $\mathbb{C}$ 等, 或模素数 $p$ 的同余系 $\mathbb{Z}/p\mathbb{Z}$, 详见定义 5.2.3.

例 4.1.6 (对称群) 从任意集合 $X$ 映到自身的全体双射构成一个群, 称为 $X$ 上的对称群 $\mathfrak{S}_{X}:=\operatorname{Aut}(X)$. 其中的二元运算是双射的合成 $(f,g)\mapsto f\circ g$, 幺元为恒等映射 $\mathrm{id}_{X}:X\to X$, 而逆元无非是逆映射. 当 $X=\{1,\ldots,n\}$ ($n\in\mathbb{Z}_{\geq1}$) 时也记为 $\mathfrak{S}_{n}$, 称为 $n$ 次的对称群或置换群. 注意到 $|\mathfrak{S}_{n}|=n!$.

一般线性群和对称群是群论中的两类重要例子, 请读者铭记.

定义 4.1.7 (子群和正规子群) 设 $G$ 为群, 子集 $H\subset G$ 被称为 $G$ 的子群, 如果 (i) $H$ 是子幺半群, (ii) 对任意 $x\in H$ 有 $x^{-1}\in H$. 假若子群 $H$ 对所有 $x\in G$ 满足 $xH=Hx$, 则称 $H$ 为 $G$ 的正规子群, 记作 $H\lhd G$. 子群 $\{1\}\lhd G$ 称作 $G$ 的平凡子群.

正规子群的定义可以改写为 $\forall x\in G,xHx^{-1}=H$. 由于 $xHx^{-1}=H$ 等价于 $xHx^{-1}\subset H$ 且 $x^{-1}Hx\subset H$, 验证正规性时仅须对每个 $x$ 证明 $xHx^{-1}\subset H$ 即可. 最早洞悉正规子群的重要性者是 Galois.

定义 4.1.8 (单群) 若群 $G$ 不具有除 $\{1\},G$ 之外的正规子群, 则称 $G$ 为单群.

交错群 $\mathfrak{A}_{n}$ ($n\geq5$) 是最早被发现的一族非交换有限单群，将于定理 4.9.7 详述。有限单群在同构意义下的分类是群论发展的重大里程碑。从 Hölder 在 1892 年提出分类问题，直到 Aschbacher 和 Smith 在 2004 年左右补全 Gorenstein 等人的证明，历时凡百余年。相关文献卷轶浩繁，即便粗略地勾勒分类结果也需不少篇幅，请有兴趣的读者查阅 [47]。

子群的交仍是子群, 正规子群的交依然正规. 设 $E\subset G$ 是任意子集, 则包含 $E$ 的最小子群称为由 $E$ 生成的子群, 记为 $\langle E\rangle$. 其中的元素是由 $E$ 的元素出发, 从乘法及取逆运算所能得到的所有元素. 一种直截了当的写法是

$$
\langle E\rangle:=\bigcap_{\substack{H\subset G:\text{子群}\\H\supset E}}H.
$$

同理, 由 $E$ 生成的正规子群定义为 $\bigcap_{E\subset N\lhd G}N$. 当 $E$ 是独点集 $\{x\}$ 时, 使用简写

$$
\langle x\rangle:=\langle\{x\}\rangle=\{x^{n}:n\in\mathbb{Z}\}.
$$

对于任意 $G$ 与 $x\in G$, 记 $\text{ord}(x):=|\langle x\rangle|$, 称为 $x$ 的阶.

定义 4.1.9 (循环群) 若群 $G$ 中存在元素 $x$ 使得 $G=\langle x\rangle$, 则称 $G$ 为循环群. 换言之, 循环群是能由单个元素生成的群. 参看例 4.2.10.

<!-- page 107 -->

例 4.1.10 整数全体 $\mathbb{Z}$ 对加法构成群. 它由 $1\in\mathbb{Z}$ 生成故循环. 所有子群 $H\subset G$ 都形如 $H=n\mathbb{Z}=\{m\in\mathbb{Z}:n\mid m\}$: 当 $H\neq\{0\}$ 时取 $n$ 为 $H\cap\mathbb{Z}_{>0}$ 的最小元即可.

定义 4.1.11 (陪集) 设 $H$ 为群 $G$ 的子群. 定义:

◇左陪集：$G$中形如$xH$的子集，全体左陪集构成的集合记作$G/H$；

◇ 右陪集: $G$ 中形如 $Hx$ 的子集, 全体右陪集构成的集合记作 $H\backslash G;$

◇ 双陪集：设 $K$ 为另一子群，则 $G$ 中形如 $HxK:=\{hxk:h\in H,k\in K\}$ 的子集称为 $G$ 对 $(H,K)$ 的双陪集，全体双陪集构成的集合记作 $H\backslash G/K$.

陪集中的元素称为该陪集的一个代表元. 若 $H\triangleleft G$ 则左, 右陪集无异. 由于陪集的左右之分总能从符号辨明, 以下不再申明. 定义 $H$ 在 $G$ 中的指数

$$
(G:H):=|G/H|.
$$

陪集空间 $G/H$ 未必有限, 在此视 $(G:H)$ 为基数.

左, 右陪集其实是双陪集的特例, 分别取 $H$ 或 $K$ 为 $\{1\}$ 即是. 因此以下结果仅对双陪集陈述.

引理 4.1.12 设 $H,K$ 为群 $G$ 的子群, 则

(i) 对于任意双陪集 $HxK$, $HyK$, 其交非空当且仅当 $HxK=HyK$;

(ii) $G$ 写作无交并 $G=\bigsqcup_{x}HxK$, 其中我们对 $H\backslash G/K$ 中的每个双陪集挑选一代表元 $x$.

证明 设 $HxK\cap HyK\neq\varnothing$. 若 $hxk=h'yk'$, 则 $x=h^{-1}h'yk'k^{-1}\in HyK$, 从而 $HxK\subset HHyKK=HyK$; 由对称性得 $HyK\subset HxK$, 故两者相等. 由于任意 $g\in G$ 都属于 $HgK$, 断言的无交并是显然的. $\square$

对每个 $x\in G$, 左乘 $h\mapsto xh$ 给出集合间的双射 $H\to xH$, 这是因为群中的元素满足左消去律. 同理, 右乘给出双射 $H\to Hx$.

命题 4.1.13 设 $H$ 为群 $G$ 的子群, 则

(i)$|G|=(G:H)|H|$,特别地,当$G$有限时$|H|$必整除$|G|$ (称为 Lagrange 定理);

(ii) 若 $K$ 是 $H$ 的子群, 则 $(G:K)=(G:H)(H:K)$.

这里的乘法是基数的乘法.

证明 陪集分解

$$
H=\bigsqcup_{y}yK,
$$

$$
G=\bigsqcup_{x}xH=\bigsqcup_{x,y}xyK
$$

可用以证明 (ii). 由于 $(G:1)=|G|$, $(H:1)=|H|$, 取 $K=\{1\}$ 即得 (i).

<!-- page 108 -->

定义 4.1.14 (中心, 中心化子与正规化子) 设 $G$ 为群.

(i) $G$ 的中心定义为 $Z_{G}:=\{z\in G:\forall x\in G,xz=zx\}$;

(ii) 设 $E\subset G$ 为任意子集, 定义其中心化子为 $Z_{G}(E):=\{z\in G:\forall x\in E,xz=zx\}$;

(iii) 承上, 定义其正规化子为 $N_{G}(E):=\{n\in G:nEn^{-1}=E\}$.

当 $E$ 是独点集 $\{x\}$ 时, 使用简写 $Z_{G}(x)$ 和 $N_{G}(x)$.

易见 $Z_{G}(E)$ 和 $N_{G}(E)$ 都是子群, 而且 $Z_{G}(E)\lhd N_{G}(E)$, 它们仅与 $E$ 生成的子群 $\langle E\rangle$ 有关. 若 $H$ 是子群则 $H\lhd N_{G}(H)$. 取 $E=G$ 即有

$$
Z_{G}(G)=Z_{G}\lhd G=N_{G}(G).
$$

注记 4.1.15 若 $N,H\subset G$ 为子群, 而且 $H\subset N_{G}(N)$, 则 $HN=NH$ 是 $G$ 的子群而且 $N\lhd HN$. 请读者自行验证.

# 4.2 同态和商群

同态的意义是保结构的映射. 对于带二元运算的非空集 $S_{1},S_{2}$，同态 $\varphi:S_{1}\to S_{2}$ 所要保持的结构无非是二元运算，即：$\forall x,y\in S_{1},\varphi(xy)=\varphi(x)\varphi(y)$. 准此要领可定义半群的同态. 然而幺半群的情形更常见也更为实用，此时我们要求同态必须兼保乘法和幺元.

定义 4.2.1 (同态与同构) 设 $M_{1},M_{2}$ 为幺半群. 映射 $\varphi:M_{1}\to M_{2}$ 如满足下述性质即称为同态

(i) $\forall x,y\in M_{1},\varphi(xy)=\varphi(x)\varphi(y)$;

(ii) $\varphi(1)=1$.

从幺半群 $M$ 映至自身的同态称为自同态, 如恒等映射 $\mathrm{id}_{M}:M\to M$. 同态的合成仍为同态. 取常值 $1$ 的同态称作平凡同态.

若存在同态 $\psi:M_{2}\to M_{1}$ 使得 $\varphi\psi=\mathrm{id}_{M_2}$，$\psi\varphi=\mathrm{id}_{M_1}$，则称 $\varphi$ 可逆而 $\psi$ 是 $\varphi$ 的逆；可逆同态称作同构，写成 $\varphi:M_{1}\to M_{2}$ 。此时我们也称 $M_{1}$ 与 $M_{2}$ 同构。从幺半群映至自身的同构称为自同构。

从 $M_{1}$ 到 $M_{2}$ 的同态所成集合写作 $\mathrm{Hom}(M_{1},M_{2})$. 下述性质是显然的:

◇ $\varphi:M_{1}\to M_{2}$ 的逆若存在则唯一, 记作 $\varphi^{-1}$;

◇ $\varphi$ 可逆当且仅当 $\varphi$ 是双射.

◇ $\varphi$ 诱导出单位群之间的映射 $M_{1}^{\times}\to M_{2}^{\times}$. 事实上 $\forall x\in M_{1}^{\times}$, $\varphi(x)^{-1}=\varphi(x^{-1})$.

◇ 对任意幺半群 $M$，它的所有自同态对映射的合成 $\circ$ 构成一个幺半群 $\operatorname{End}(M):=\operatorname{Hom}(M,M)$，后者的单位群 $\operatorname{Aut}(M)$ 是 $M$ 的自同构群，顾名思义由自同构组成.

我们已经对幺半群定义了同态的概念. 群是幺半群的特例, 群之间的同态也称为群同态, 同样地定义群同构, 群自同构等概念. 而同态的定义在群的情形还有如下简化, 对

<!-- page 109 -->

于实际操作相当方便, 我们以后将不加说明地使用.

命题 4.2.2 设 $G_{1},G_{2}$ 为群. 映射 $\varphi:G_{1}\to G_{2}$ 为群同态当且仅当对所有 $x,y\in G_{1}$ 皆有 $\varphi(xy)=\varphi(x)\varphi(y)$.

证明 关键是 “当” 的方向. 对 $\varphi(1)\varphi(1)=\varphi(1\cdot1)=\varphi(1)$ 两边左乘以 $\varphi(1)^{-1}$ 即得 $\varphi(1)=1$. $\square$

有一类群自同构格外常见, 称为内自同构或伴随同构: 设 $G$ 为群, 对于 $x\in G$, 定义自同构

$$
\text{Ad}_{x}:G\longrightarrow G
$$

$$
g\longmapsto{x}g:=xgx^{-1}.
$$

容易验证 $\mathrm{Ad}_{1}=\mathrm{id}_{G}$ 而且 $\mathrm{Ad}_{xy}=\mathrm{Ad}_{x}\circ\mathrm{Ad}_{y}$，因此我们进一步导出群同态

$$
\text{Ad}:G\longrightarrow\text{Aut}(G)
$$

$$
x\longmapsto\mathrm{Ad}_{x}.
$$

定义 4.2.3 设 $\varphi:G_{1}\to G_{2}$ 为群同态. 它的像记作 $\operatorname{im}(\varphi):=\{\varphi(x):x\in G_{1}\}$, 而其核定义为

$$
\ker(\varphi):=\varphi^{-1}(1).
$$

从定义立刻得到 $\operatorname{im}(\varphi)$ 是 $G_{2}$ 的子群, 而 $\ker(\varphi)$ 是 $G_{1}$ 的正规子群. 举例明之, 群的中心 $Z_{G}$ 可描述为核 $\ker[\operatorname{Ad}:G\to\operatorname{Aut}(G)]$.

到了回头考察商结构的时候. 设 $S$ 为非空集合, 而 $\sim$ 是 $S$ 上的等价关系, 相应的等价类构成了商集 $S/\sim$. 包含元素 $x\in S$ 的等价类记为 $[x]$. 数学家关心的一般问题是: 如何让 $S/\sim$ 继承 $S$ 的代数或拓扑等诸般结构? 在此我们假设 $S$ 带有二元运算, 继承的意义是让商映射 $x\mapsto[x]$ 保持二元运算, 换言之, 要求等式

$$
[x]\cdot[y]=[x\cdot y],\quad x,y\in S
$$

在 $S/\sim$ 中成立. 显然这唯一地刻画了 $S/\sim$ 的二元运算, 问题是此运算是否良定? 读者沉思半晌当可明白, 这里必须加上条件

$$
(x\sim x')\wedge(y\sim y')\implies xy\sim x'y',\quad x,x',y,y'\in S.\tag{4.1}
$$

这般定出的结构 $S/\sim$ 称作商结构. 若 $S$ 是半群 (或幺半群, 群), 则 $S/\sim$ 亦然; 在后两种情况下, $S/\sim$ 的幺元是 [1], 元素的逆由 $[x]^{-1}=[x^{-1}]$ 给出. 以下考虑幺半群 $M$ 的情形. 对于 $M$ 上满足 (4.1) 的等价关系 $\sim$, 映射 $x\mapsto[x]$ 给出同态 $M\to M/\sim$. 商幺半群 $M/\sim$ 满足如下性质.

<!-- page 110 -->

命题 4.2.4 对于任意同态 $\varphi:M\to M'$ 使得 $(x\sim y)\Longrightarrow\varphi(x)=\varphi(y)$ 者, 存在唯一的同态 $\bar{\varphi}:(M/\sim)\to M'$ 使得下图交换.

![](../images/cc5fe24130e173d988194fe1.png)

这里的 $\bar{\varphi}$ 称为 $\varphi$ 的诱导同态. 图表交换意谓 $\bar{\varphi}$ 与 $M\to M/\sim$ 的合成等于 $\varphi$, 请参看 §2.1 的讨论.

证明 唯一的取法是 $\bar{\varphi}([x])=\varphi(x)$, 其中 $x\in M$.

命题 4.2.5 设 $\varphi:M\to M'$ 为满同态. 定义 $M$ 上的等价关系 $x\sim y\iff\varphi(x)=\varphi(y)$, 则 $\sim$ 满足 (4.1), 而且诱导同态 $\bar{\varphi}:(M/\sim)\to M'$ 是同构.

证明 条件 (4.1) 一望可知. 从 $\sim$ 的定义知 $\bar{\varphi}$ 是双射, 故为同构.

对于群 $G$ 的情形, 满足条件 (4.1) 的等价关系有更简单的描述: 定义 $N:=\{x\in G:1\sim x\}$, 则

$$
(x\sim y)\iff(x^{-1}y\in N).\tag{4.2}
$$

因此等价关系 $\sim$ 完全由子集 $N$ 确定. 反之, 给定子集 $N$, 可直接验证 (4.2) 给出等价关系当且仅当 $N$ 包含 1 而且对取逆和乘法封闭, 亦即 $N$ 是子群; 它满足 (4.1) 当且仅当 $N$ 是正规子群. 我们有双射 (回忆定义 4.1.11)

$$
G/\sim\overset{\sim}{\longrightarrow}G/N
$$

$$
[x]\longmapsto xN=Nx.
$$

这就解释了以下的商群定义.

定义4.2.6 (商群) 设 $G$ 为群, $N$ 为其正规子群. 在陪集空间 $G/N$ 上定义二元运算

$$
xN\cdot yN=xyN,\quad x,y\in G.
$$

这使得 $G/N$ 构成一个群, 称为 $G$ 模 $N$ 的商群, 其中的幺元是 $1\cdot N$ 而逆由 $(xN)^{-1}=x^{-1}N$ 给出. 群同态

$$
\pi:G\longrightarrow G/N
$$

$$
x\longmapsto xN
$$

<!-- page 111 -->

称为商同态.

注意到商同态 $\pi:G\to G/N$ 总是满的, 而且 $\ker(\pi)=N$. 现在可以陈述同态的几个基本性质.

命题 4.2.7 设 $\varphi:G_{1}\to G_{2}$ 是群同态, 则 $\varphi$ 诱导出同构 $\bar{\varphi}:G_{1}/\ker(\varphi)\to\operatorname{im}(\varphi)$, 它映陪集 $g\cdot\ker(\varphi)$ 为 $\varphi(g)$.

证明 应用命题 4.2.5.

命题 4.2.8 设 $\varphi:G_{1}\to G_{2}$ 是群之间的满同态. 则有双射

$\{子群H_{2}\subset G_{2}\}\stackrel{1:1}{\longleftrightarrow}\{子群H_{1}\subset G_{1}:H_{1}\supset\ker(\varphi)\}$
$\cup\quad\cup$

{正规子群$H_{2}\lhd G_{2}$} $\xleftrightarrow{1:1}$ {正规子群$H_{1}\lhd G_{1}:H_{1}\supset\ker(\varphi)$}

$H_{2}\longmapsto\varphi^{-1}(H_{2})$

$\varphi(H_{1})\longleftarrow H_{1}.$

此双射满足 $H_{2}\subset H_{2}'\iff\varphi^{-1}(H_{2})\subset\varphi^{-1}(H_{2}')$. 而且合成态射 $G_{1}\xrightarrow{\varphi}G_{2}\twoheadrightarrow G_{2}/H_{2}$
诱导出同构 $G_{1}/\varphi^{-1}(H_{2})\rightsquigarrow G_{2}/H_{2}$.

当 $\varphi$ 是商同态 $G\twoheadrightarrow G/N$ 时, 断言的同构可写成熟悉的形式 $G/H\stackrel{\sim}{\to}(G/N)/(H/N)$,
其中 $N\subset H,N,H\lhd G.$

证明 易见子群 $H_{1}\supset\ker(\varphi)$ 蕴涵 $H_{1}=\varphi^{-1}(\varphi(H_{1}))$，而 $\varphi$ 满蕴涵 $H_{2}=\varphi(\varphi^{-1}(H_{2}))$，由此得到互逆的双射。显然 $\varphi,\varphi^{-1}$ 都保持包含关系。关于正规子群的对应则是因为 $\varphi(gH_{1}g^{-1})=\varphi(g)\varphi(H_{1})\varphi(g)^{-1}$ 而 $\varphi$ 满，上述双射导致

$$
\forall g\in G_{1},gH_{1}g^{-1}=H_{1}\iff\forall\bar{g}\in G_{2},\bar{g}\varphi(H_{1})\bar{g}^{-1}=\varphi(H_{1}).
$$

最后，同构 $G_{1}/\varphi^{-1}(H_{2})\overset{\sim}{\to}G_{2}/H_{2}$ 源自命题 4.2.7.

命题 4.2.9 设 $H,N$ 是 $G$ 的子群而 $H\subset N_{G}(N)$，则 $N\cap H\lhd H$，而且合成同态 $H\hookrightarrow HN\twoheadrightarrow HN/N$ 诱导出的同态

$$
\theta:H/N\cap H\to HN/N
$$

是同构.

关于子群 $HN$ 请见注记 4.1.15. 许多书上采用的假设是 $N\lhd G$, 结果实则是等价的, 以 $HN$ 代 $G$ 即可.

<!-- page 112 -->

证明 从 $N_{G}(N)$ 的定义立得 $N\cap H\lhd H$. 将商同态 $\pi:HN\to HN/N$ 限制到 $H$ 上, 显然其像为 $\pi(H)=\pi(HN)=HN/N$, 核则为 $H\cap\ker(\pi)=N\cap H$. 所以命题 4.2.7 给出同构 $H/N\cap H\rightsquigarrow HN/N$, 这正是断言中的 $\theta$. $\square$

例 4.2.10 (循环群的结构) 考虑群 $\mathbb{Z}$, 二元运算取为整数加法. 对于 $n\in\mathbb{Z}$, 商群 $\mathbb{Z}/n\mathbb{Z}$ 是循环群, 生成元可取为陪集 $1+n\mathbb{Z}$. 由上述结果导出:

(i) 任何循环群都同构于某个 $\mathbb{Z}/n\mathbb{Z}$: 若 $G=\langle x\rangle$，则有满同态 $\mathbb{Z}\to\langle x\rangle$ 映 1 为 $x$，根据例 4.1.10 其核必为 $n\mathbb{Z}$ 的形式. 应用命题 4.2.7 可得 $\langle x\rangle\simeq\mathbb{Z}/n\mathbb{Z}$; 进一步, 若 $\operatorname{ord}(x)$ 有限则等于 $|n|$.

(ii) 群 $\mathbb{Z}/n\mathbb{Z}$ 的子群都形如 $m\mathbb{Z}/n\mathbb{Z}$, 其中 $m|n$: 这是命题 4.2.8 施于 $\mathbb{Z}\twoheadrightarrow\mathbb{Z}/n\mathbb{Z}$ 的结果, 因为 $m\mathbb{Z}\supset n\mathbb{Z}$ 当且仅当 $m|n$.

(iii) 设 $m\mid n$. 映射 $x\mapsto mx$ 显然诱导群同构 $\mathbb{Z}/\frac{n}{m}\mathbb{Z}\overset{\sim}{\to}m\mathbb{Z}/n\mathbb{Z}$, 故 $m\mathbb{Z}/n\mathbb{Z}$ 是 $\frac{n}{m}$ 阶循环群.

习见的同余式 $a\equiv b\mod{n}$ 说的无非是陪集 $a+n\mathbb{Z}$ 和 $b+n\mathbb{Z}$ 在 $\mathbb{Z}/n\mathbb{Z}$ 中相等.

命题 4.2.11 设 $x\in G$ 阶数有限, 则 $x^{\text{ord}(x)}=1$; 若 $G$ 有限则 $x^{|G|}=1$.

证明 仅须在循环子群 $\langle x\rangle\simeq\mathbb{Z}/\mathrm{ord}(x)\mathbb{Z}$ 中验证. 当 $G$ 有限时命题 4.1.13 蕴涵 $\mathrm{ord}(x)$ 整除 $|G|$. $\square$

谨介绍从交换幺半群构造交换群的一种基本构造.

定义-定理 4.2.12 设 $M$ 为交换幺半群, 二元运算表作加法 $(x,y)\mapsto x+y$. 定义商集

$$
K(M):=M\times M/(x,y)\sim(x',y')\iff\exists z\in M,x+y'+z=x'+y+z,
$$

含 $(x,y)$ 的等价类记为 $[x,y]$，并在 $K(M)$ 上定义二元运算 $[x,y]+[x',y']=[x+x',y+y']$，则 $(K(M),+)$ 构成交换群，$x\mapsto[x,0]$ 给出同态 $M\to K(M)$，并且有如下泛性质：对任意交换群 $(A,+)$ 和幺半群同态 $f:M\to A$，存在唯一的 $\psi:K(M)\to A$ 使下图交换

![](../images/af27c5e1c2ef926526e1ee5f.png)

称 $K(M)$ 为 $M$ 给出的 Grothendieck 群.

证明 容易验证 $\sim$ 是等价关系, 而且 $K(M)$ 的加法良定; 定义中的 $z$ 对此是必要的, 因为 $M$ 对加法未必有消去律. 同样地, 验证 $(K(M),+)$ 成群而 $x\mapsto[x,0]$ 为同态乃是例行公事: 元素 $[x,y]$ 的加法逆元无非是 $-[x,y]:=[y,x]$. 泛性质中 $\psi$ 的唯一选择是 $\psi([x,y])=\psi([x,0]-[y,0])=f(x)-f(y)$, 这是良定的. $\square$

<!-- page 113 -->

等价类 $[x,y]$ 可以设想成 $x-y$. 当 $M$ 取为 $\mathbb{Z}_{\geq0}$ 时, 以上正是构造整数 $\mathbb{Z}$ 的经典手法, 由之可以进一步定义 $\mathbb{Z}$ 上的乘法及初等算术 (见 [59, 第零章, §3]); 注意到以上构造未见负数或减法, 故无循环论证之虞. Grothendieck 群还会在更深入的代数理论中反复出现, 容后再述.

注记 4.2.13 从范畴 (定义 2.1.1) 观点看, 定义

◇ Mon: 以所有幺半群为对象的范畴;

◇Grp: 以所有群为对象的范畴;

◇ Ab: 以所有交换群 (Abel 群) 为对象的范畴.

这些范畴的态射都取作同态. 显然有 $\mathrm{Ab}\subset\mathrm{Grp}\subset\mathrm{Mon}$, 其中 $\subset$ 表示前者是后者的全子范畴 (定义 2.1.2). 严格说来, 这里得限制量词 “所有” 的范围, 以避免集合论悖论. 为此就必须按本章开头的办法, 固定一个 Grothendieck 宇宙 $\mathcal{U}$, 并假设所论的结构都是定义在 $\mathcal{U}$-集上的, 如此一来 $\mathrm{Mon}$ 等都是 $\mathcal{U}$-范畴. 详见定义 2.1.3 及其后的讨论.

以下且来个牛刀小试，看如何从范畴的高度梳理一些代数构造．命 CMon 为交换幺半群所成范畴．从定义-定理 4.2.12 可见交换幺半群的同态 $\phi:M\to N$ 自然地诱导出 $\psi:K(M)\to K(N)$ （在泛性质中取 $f:M\stackrel{{\varphi}}{{\to}}N\to K(N)$），而且 $K:CMon\to Ab$ 构成函子（定义 2.2.1）．另一方面，交换群自然也是交换幺半群，故有忘却函子 $U:Ab\to CMon$；定义-定理 4.2.12 的泛性质可以改写成双射

$$
\text{Hom}_{\text{Ab}}(K(M),A)\xrightarrow{\sim}\text{Hom}_{\text{CMon}}(M,U(A))
$$

$$
\psi\longmapsto f:=[M\to K(M)\xrightarrow{\psi}A].
$$

从伴随函子 (定义 2.6.1, 也参考命题 2.6.9) 的观点看, 这说的无非是 $(K,U)$ 构成伴随对. 是故精确到同构, 泛性质唯一确定了 $K(M)$ 连同 $M\to K(M)$.

# 4.3 直积, 半直积与群扩张

无论构造新群或分解既有的群都会碰上积构造. 我们从幺半群的情形入手.

定义 4.3.1 (幺半群的直积) 设 $I$ 为集合, $(M_{i})_{i\in I}$ 为一族以 $I$ 为指标的幺半群. 在集合的积 $\prod_{i\in I}M_{i}$ 上定义如下的幺半群结构:

将 $\prod_{i\in I}M_{i}$ 中的元素表作 $(x_{i})_{i\in I}$，则二元运算由 $(x_{i})_{i\in I}(y_{i})_{i\in I}=(x_{i}y_{i})_{i\in I}$ 给出；
◇ 么元为 $(1)_{i\in I}$；

若 $(x_{i})_{i\in I}$ 中每个 $x_{i}$ 皆可逆，则 $(x_{i})_{i\in I}^{-1}=(x_{i}^{-1})_{i\in I}$.

由此可知若每个 $M_{i}$ 都是群, 则 $\prod_{i\in I}M_{i}$ 亦然. 称此为 $(M_{i})_{i\in I}$ 的直积. 对每个 $j\in I$

<!-- page 114 -->

定义投影同态

$$
p_{j}:\prod_{i\in I}M_{i}\longrightarrow M_{j}
$$

$$
(x_{i})_{i\in I}\longmapsto x_{j}.
$$

有限个幺半群 $M_{1},\ldots M_{n}$ 的直积也写作 $M_{1}\times\cdots\times M_{n}$.

引理 4.3.2 沿用先前符号. 积 $\prod_{i\in I}M_{i}$ 满足下述性质: 对任意幺半群 $M'$ 及一族同态 $\varphi_{i}:M'\to M_{i}$, 存在唯一的 $\varphi:M'\to M$ 使得图表

$$
\begin{array}{c}\overset{M'}{\underset{\exists!\varphi\downarrow}{\downarrow}}\xrightarrow{\varphi_{j}}\\\prod_{i\in I}M_{i}\xrightarrow{p_{j}}M_{j}\end{array}
$$

对每个 $j$ 皆交换 (即: $\forall j\in I$, $\varphi_{j}=p_{j}\circ\varphi$).

证明 唯一的取法是 $\forall x\in M'$, $\varphi(x)=(\varphi_{i}(x))_{i\in I}$. 易证 $\varphi$ 是同态.

幺半群的直积实则是一种范畴论的构造, 而引理 4.3.2 给出了相应的泛性质. 在群论的研究中, 半直积是更富弹性也更为复杂的概念.

定义 4.3.3 (群的半直积) 设 $H,N$ 为群, 并给定同态 $\alpha:H\to\operatorname{Aut}(N)$. 相应的半直积 $N\rtimes_{\alpha}H$ 为如下定义的群 (下标 $\alpha$ 经常略去):

◇ 作为集合, $N\rtimes H$ 无非是积集 $N\times H$;

◇ 二元运算是 $(n,h)(n',h')=(n\alpha(h)(n'),hh')$，其中 $n,n'\in N$, $h,h'\in H$.

首先注意到 $N\rtimes H$ 满足结合律, 其幺元是 $(1,1)$ 而 $(n,h)^{-1}=(\alpha(h^{-1})(n^{-1}),h^{-1})$, 这些验证都是简单然而稍显冗长的. 对此宜作进一步的解释.

1. 透过单同态 $h\mapsto(1,h)$ 和 $n\mapsto(n,1)$ 可将 $H$ 和 $N$ 都视为 $N\rtimes H$ 的子群. 从二元运算的定义立得 $N\lhd(N\rtimes H)$. 符号 $N\rtimes H$ 遂有了便于记忆的诠释, 它实际是 $N\lhd\cdots$ 的变形.

2. 半直积里的二元运算可以拆开来看: (a) $H$ 内部的乘法, (b) $N$ 内部的乘法, (c) $H$ 与 $N$ 之间的乘法. 无论怎么乘, 我们都希望将结果写成形如 $(n,h)=n\cdot h$ 的标准形. 唯一待厘清的是如何将形如 $h\cdot n$ 的元素化成标准形. 既然 $N$ 是正规子群, 自然的想法是在 $N\rtimes H$ 里考虑

$$
hn=(hnh^{-1})h=\underbrace{\mathrm{Ad}_{h}(n)}_{\in N}h.\tag{4.3}
$$

于是乘法结构归结到同态 $H\ni h\mapsto \operatorname{Ad}_{h}|_{N}\in\operatorname{Aut}(N)$，这正是半直积定义里的 $\alpha$.
3. 当 $\alpha$ 是平凡同态时，$N\rtimes H=N\times H$.

<!-- page 115 -->

以下说明如何将一个给定的群描述为半直积.

引理 4.3.4 设 $G$ 为群, $H,N$ 为其子群而且 $H\subset N_{G}(N)$. 定义 $\alpha:H\to\operatorname{Aut}(N)$ 为 $\alpha(h)=\operatorname{Ad}_{h}|_{N}$, 则映射

$$
\mu:N\rtimes H\longrightarrow G
$$

$$
(n,h)\longrightarrow nh
$$

是同态; $\mu$ 是同构当且仅当 $NH=G$, $N\cap H=\{1\}$. 这时我们也称 $G$ 是子群 $N,H$ 的半直积.

如果 $N\cap H=\{1\}$ 且 $N\subset N_{G}(H)$, 则 $nh=hn$ 对任何 $n\in N$, $h\in H$ 恒成立; 换言之此时 $\alpha=1$.

证明 关于 $\mu$ 是同态的验证可参照之前讨论, 特别是 (4.3). 条件 $NH=G$ 确保 $G$ 中每个元素都能写作 $nh$ 的形式, 而条件 $N\cap H=\{1\}$ 确保写法唯一, 同样由先前讨论可知此时 $\mu$ 是同构; 反向断言是自明的.

至于乘法交换性，仅须注意到

$$
nhn^{-1}h^{-1}\in nHn^{-1}H\cap NhNh^{-1}
$$

由正规化子的条件知右项等于 $H\cap N=\{1\}$

例 4.3.5 设 $n\in\mathbb{Z}_{\geq0}$. 取循环群 $H:=\mathbb{Z}/2\mathbb{Z}$, $N:=\mathbb{Z}/n\mathbb{Z}$, 其二元运算写作加法 +. 令 $\tau$ 为 $H$ 中的非平凡元, 定义 $\alpha:H\to\operatorname{Aut}(N)$ 使得 $\alpha(\tau):x\mapsto-x$, 得到的 $N\rtimes H$ 是二面体群 $D_{2n}$. 几何上看, $D_{2n}$ 由固定平面上正 $n$ 边形的所有刚体运动组成. 这样的变换必然固定多边形的重心 (取为坐标原点), 分成旋转和反射两类. 请端详下图:

![](../images/e37df46282bd2b996fa95a9c.png)

![](../images/181e54e20493edd178842e0d.png)

$$
n=3
$$

$$
n=4
$$

![](../images/91fcf8fc46173af298b4b64b.png)

$$
n=5
$$

子群 $N=\mathbb{Z}/n\mathbb{Z}$ 对应到保持正 $n$ 边形的旋转 $(k+n\mathbb{Z}$ 的转角为 $\frac{2\pi k}{n})$，剩下 $n$ 个元素是对图中各虚线的镜射，例如 $\tau$ 可取为对水平轴的镜射。请读者试着验证。

表法 $G=NH\simeq N\rtimes H$ 也称为内半直积分解, 因为 $NH$ 由群 $G$ 自身的乘法结构描述, 而 $N\rtimes H$ 可谓是从外部构造的. 它们是一体两面, 不必强作区分. 对于直积, 我们还可以刻画多变元的情形.

<!-- page 116 -->

引理 4.3.6 设 $G_{1},\ldots,G_{n}$ 为群 $G$ 的子群, 假设

◇ 对每个 $i$ 皆有 $G_{i}\lhd G$,

◇ 对每个 $i$ 皆有 $G_{i}\cap(G_{1}\cdots\widehat{G_{i}}\cdots G_{n})=\{1\}$, 其中 $\cdots$ 表示略去该项,则 $G_{i},G_{j}$ 的元素对乘法相交换 $(i\neq j)$, 此时 $G_{1}\cdots G_{n}$ 是 $G$ 的正规子群, 而且

$$
\prod_{i=1}^{n}G_{i}\xrightarrow{\sim}G_{1}\cdots G_{n}
$$

$$
(g_{1},\ldots,g_{n})\longmapsto g_{1}\cdots g_{n}.
$$

当 $G=G_{1}\cdots G_{n}$ 时，此同构 $\prod_{i}G_{i}\rightsquigarrow G$ 称作 $G$ 的内直积分解.

证明 乘法交换性和 n = 2 的情形已经包含于引理 4.3.4；由此亦可推出对任意子列 $1\leq i_{1}<\cdots<i_{m}\leq n$，乘积 $G_{i_1}\cdots G_{i_m}$ 仍为 G 的正规子群。对 n 用引理 4.3.4 递归地论证就得到一般情形。 $\square$

定义 4.3.7 (正合列) 考虑一列群同态

$$
\cdots\stackrel{f_{0}}{\longrightarrow}G_{1}\stackrel{f_{1}}{\longrightarrow}G_{2}\stackrel{f_{2}}{\longrightarrow}\cdots\stackrel{f_{i}}{\longrightarrow}G_{i+1}\to\cdots,
$$

长度或有限或无限. 若对所有 $i$ 都有

$$
\text{im}(f_{i})=\text{ker}(f_{i+1}),
$$

则称此列正合. 我们经常把 $\{1\}$ 简写为 $1$, 或用加性符号记为 $0$. 举例明之, 对于任意同态 $\varphi:G\to G'$, 列 $G\to G'\to1$ 正合当且仅当 $\varphi$ 是满的, 列 $1\to G\to G'$ 正合当且仅当 $\varphi$ 是单的, 而我们恒有正合列

$$
1\to\ker(\varphi)\to G\xrightarrow{\varphi}\operatorname{im}(G)\to1
$$

其中 $\ker(\varphi)\to G$ 是自然的包含映射.

正合列经常和交换图表 (见 §2.1) 搭配. 其妙用在同调代数中才会完全彰显.

形如

$$
1\to N\to G\xrightarrow{p}H\to1
$$

的正合列称为群扩张. 若有群同态的交换图表

$$
\begin{array}{c|c|c}1&\longrightarrow&N\longrightarrow G\xrightarrow{p}H\longrightarrow1\\\&\Big\|&\downarrow^{\varphi}&\Big\|\\1&\longrightarrow&N\longrightarrow G'\xrightarrow{p'}H\longrightarrow1\end{array}
$$

<!-- page 117 -->

其横行皆是群扩张, 则称 $\varphi$ 是群扩张的等价. 不难验证此时 $\varphi$ 必为同构. 对于给定的 $H$ 和 $N$, 群扩张在等价意义下的分类是代数学中不时碰到的问题.

对于群扩张 $1\to N\to G\overset{p}{\to}H\to1$，同态 $s:H\to G$ 若满足 $ps=\mathrm{id}_{H}$，则称为该扩张的一个分裂。由此可建立半直积与可裂扩张的联系，细说如下。

1. 设 $G=N\rtimes_{\alpha}H$ 为半直积, 则有可裂的群扩张

$$
1\longrightarrow N\longrightarrow G\xrightarrow[s]{p}H\longrightarrow1
$$

其中 $p:G\to H$ 是投影同态 $(n,h)\mapsto h$，而 $s:H\hookrightarrow G$ 是包含同态 $s(h)=(1,h)$.

2. 反之, 给定如上的群扩张及其分裂 $s$, 定义 $\alpha:H\to\operatorname{Aut}(G)$ 为伴随自同构 $\alpha(h)=\operatorname{Ad}(s(h))|_{G}$, 则有群扩张的等价

![](../images/28a765052c4207f8614d85b7.png)

其中 $\varphi(n,h):=ns(h)$. 请读者验证 $\varphi$ 确实是一对一的群同态.

# 4.4 群作用和计数原理

无论从实际应用还是历史的发展观之，抽象的群往往都由它在某集合上的作用所描述，而考察种种群作用又是研究群性质的重要手段。本节的第一个目的是澄清群作用的基本概念。

定义 4.4.1 (幺半群作用) 设 X 为集合, M 为幺半群. M 在 X 上的作用定义为一个映射

$$
a:M\times X\to X,
$$

称为作用映射, 它必须满足以下性质

(i) 对所有 $g,g'\in M$ 和 $x\in X$, 有 $a(g',a(g,x))=a(g'g,x)$ (结合律),

(ii) 对所有 $x\in X$，有 $a(1,x)=x$.

带有 $M$ 作用的集合称为 $M$-集. 对所有 $m,x$ 皆有 $a(m,x)=x$ 的作用称为平凡作用.
$M$-集间的映射 $f:X\to Y$ 若满足

$$
f(a(m,x))=a(m,f(x)),\quad m\in M,x\in X
$$

则称为 $M$-等变映射. 若等变映射 $M_{1}\xrightarrow[g]{f}M_{2}$ 满足 $fg=\mathrm{id}_{M_2}$, $gf=\mathrm{id}_{M_1}$, 则称

<!-- page 118 -->

f,g为互逆的同构. 由此可以定义M-集之间的同构概念.

注记 4.4.2 一句话, 给定 $M$, 全体 $M$-集连同等变映射构成一范畴 $M$-Set. 这里严格地说也得限制 $M$-集 $X$ 的大小, 必须假设 $M$, $X$ 同属选定的宇宙 $\mathcal{U}$, 详见定义 2.1.3 及相关讨论.

习惯将 $M$-集带有的作用映射略去, 并将 $a(m,x)$ 写成 $m\cdot x$ 或 $mx$. 作用映射的条件和等变性遂有自然的写法

$$
m'(mx)=(m'm)x,
$$

$$
1\cdot x=x,
$$

$$
f(mx)=mf(x),
$$

其中 $m,m'\in M,x\in X$. 这般定义的作用称为 $M$ 的左作用, 因以 $M$ 的左乘表示之故. 我们同样可以定义 $M$ 的右作用 $(x,m)\mapsto xm$. 上述定义可以逐条改写, 例如 $(xm)m'=x(mm')$ 等. 一劳永逸的方法则是利用对偶性: $M$ 的右作用无非是 $M^{op}$ 的左作用. 本节针对左作用的陈述都有相应的右版本, 不再赘述.

例 4.4.3 对任意集合 $X$，对称群 $\mathfrak{S}_{X}$ 当然地作用于 $X$ 上：$a:(\sigma,x)\mapsto\sigma(x)$. 类似地，实 $n\times n$ 矩阵所成幺半群 $M_{n}(\mathbb{R})$ 作用于 $\mathbb{R}^{n}$：视 $\mathbb{R}^{n}$ 元素为 $n\times1$ 阶竖直矩阵，则作用 $(A,x)\mapsto Ax$ 无非是矩阵乘法.

例 4.4.4 若群 $G$ 左作用于 $X$，而 $Y$ 是任意集合，则 $G$ 在 $\{f:\映射X\to Y\}$ 上有自然的左作用 $a(g,f)=[x\mapsto f(g^{-1}x)]$；若 $G$ 右作用于 $X$，则相应的左作用取为 $[x\mapsto f(xg)]$。请读者验证细节。

例 4.4.5 以下讨论可参看 [54, 例 7.2.4]. 设 $n\geq1$, 空间 $C_{\infty}(\mathbb{R}^{n})$ 为速降函数空间 $\mathscr{S}(\mathbb{R}^{n})$ (参看 [53, 例 3.2.7]) 在 $L^{\infty}(\mathbb{R}^{n})$ 中的闭包. 定义幺半群 $(\mathbb{R}_{\geq0},+)$ 在 $C_{\infty}(\mathbb{R}^{n})$ 上的作用如下:

$$
a(t,u)=\begin{cases}G_{t}*u,&t>0,\\u,&t=0,\end{cases}
$$

其中 $*$ 是卷积而 $G_{t}$ 是 $\mathbb{R}^{n}$ 上熟知的热核函数

$$
G_{t}(x):=(4\pi t)^{-\frac{n}{2}}e^{-\|x\|^2/4t},\quad x\in\mathbb{R}^{n}.
$$

根据热传导方程的理论，$v(t,\cdot):=a(t,u)$ 满足初值问题 $\frac{\partial v}{\partial t}=\Delta v$，$v(0,\cdot)=u(\cdot)$，因此 $a$ 的确给出幺半群作用。泛函分析中称此为算子（幺）半群。由于热传导磨光函数的奇点，此作用无法延拓到群 $(\mathbb{R},+)$。

定义 4.4.6 设幺半群 $M$ 作用于 $X$. 定义

<!-- page 119 -->

◇ 不动点集 $X^{M}:=\{x\in X:\forall m\in M,mx=x\}$;

对于 $x\in X$, 轨道 $Mx:=\{mx:m\in M\}$, 其元素称为该轨道的代表元, 轨道 $Mx$ 是 $X$ 的 $M$-子集;

◇ 承上, 其稳定化子定为 $M$ 的子幺半群 $\mathrm{Stab}_{M}(x):=\{m\in M:mx=x\}$.

最常用的作用还是群作用. 对于群 $G$, 作用的基本构件是形如 $G/H$ 的陪集空间, 其作用映射由 $(g,xH)\mapsto gxH$ 给出. 以下结果告诉我们如何将一般的 $G$-集分解成陪集空间的无交并. 这也是计数原理的出发点.

# 引理 4.4.7 设群 $G$ 作用于 $X$, 则

(i) 有轨道分解 $X=\bigsqcup_{x}Gx$，其中我们对每个轨道选定代表元 $x$；

(ii) 对每个 $x\in X$，映射

$$
G/\text{Stab}_{G}(x)\longrightarrow Gx
$$

$$
g\cdot\mathrm{Stab}_{G}(x)\longmapsto gx
$$

是 G-集间的同构;

(iii) 特别地, 我们有基数的等式 (参看 (1.2))

$$
|X|=\sum_{x}(G:\text{Stab}_{G}(x));
$$

(iv) 对所有 $x\in X$ 和 $g\in G$, 有

$$
\text{Stab}_{G}(gx)=g\text{Stab}_{G}(x)g^{-1}.
$$

证明 首先证明若两轨道 $Gx,Gy$ 有交, 则 $Gx=Gy$. 诚然, 若 $gx=g'y$, 则 $x=g^{-1}g'y\in Gy$, 故 $Gx\subset Gy$; 由对称性导出 $Gx=Gy$. 由 $\forall x,x=1\cdot x\in Gx$ 立得轨道分解. 关于映射 $G/\mathrm{Stab}_{G}(x)\to Gx$ 的断言是稳定化子定义的直接推论. 配合轨道分解便导出基数等式. 最后一个等式可经由定义验证. $\square$

由此可见性质“$x,y$ 属同一轨道”给出 $X$ 上的等价关系. 相应的商集或曰轨道空间记为 $G\setminus X$; 对于右作用, 轨道空间自然就记为 $X/G$. 留意到给定 $G$ 在 $X$ 上的作用相当于给定同态 $G\to\mathfrak{S}_{X}$, 它映 $g$ 为 $[x\mapsto gx]$.

# 定义 4.4.8 设 $G$ 为群, $X$ 为 $G$-集, 我们称 $G$ 在 $X$ 上的作用是

◇ 忠实的, 如果相应的 $G\to\mathfrak{S}_{X}$ 是单射, 这相当于 $\bigcap_{x\in X}\mathrm{Stab}_{G}(x)=\{1\}$;

◇ 自由的或单的, 如果对任意 $x\in X$ 都有 $\mathrm{Stab}_{G}(x)=\{1\}$;

◇传递的, 如果 $X$ 仅有一个轨道, 这相当于要求对所有 $x,y\in X$ 皆存在 $g\in G$ 使得 $gx=y$;

◇ 推而广之, 若对每个 $1\leq m\leq n$, 群 $G$ 在 $\{(x_{1},\ldots,x_{m})\in X^{m}$: 相异元\} 上的作

<!-- page 120 -->

用皆传递, 则称 $G$ 在 $X$ 上的作用为 $n$-传递的.

传递的 G-集又称 G-齐性空间，自由的 G-齐性空间称为 G-主齐性空间或挠子.

作为引理 4.4.7 的推论，陪集空间 G/H 在同构意义下穷尽了所有齐性空间.

这些术语有显然的几何渊源, 为此必须引入流形结构及底空间. 然而本节考虑的仅有集合, 主要的应用在于集合的计数问题, 详见 §4.5. 我们且先看些一般例子.

例 4.4.9 (平移作用与陪集) 设 $G$ 为群而 $H$ 为其子群, 则 $H$ 在 $G$ 上的左作用 $(h,g)\mapsto hg$ 称为左平移作用. 易见 (i) 相应的轨道无非是陪集 $Hg$ ($g\in G$), (ii) 轨道空间无非是陪集空间 $H\setminus G$, (iii) 此作用是自由的, 它是传递的当且仅当 $H=G$. 这些断言对 $H$ 在 $G$ 上的右平移作用 $(g,h)\mapsto gh$ 同样成立, 相应的轨道空间无非是 $G/H$.

现在设 $H,K$ 为 $G$ 的子群. 双陪集有类似的解读: 考虑 $H\times K^{\mathrm{op}}$ 在 $G$ 上的左作用

$$
((h,k),g)\mapsto hgk,\quad(h,k)\in H\times K^{\text{op}},\ g\in G.
$$

相应的轨道正好是双陪集 $HgK$ ($g\in G$), 轨道空间等同于 $H\backslash G/K$. 但此作用的其它性质则远比左陪集或右陪集的情形复杂.

例 4.4.10 (共轭作用) 依旧设 $G$ 为群. 伴随自同构 $\mathrm{Ad}:G\to\mathrm{Aut}(G)$ 给出的作用称为 $G$ 的共轭作用 $G\times G\to G$ (在此考虑左作用). 定义展开后无非是

$$
(g,x)\longmapsto{^g}x:=gxg^{-1}.
$$

共轭作用下的轨道称为 $G$ 中的共轭类.

推而广之, 对任意子集 $E\subset G$ 我们业已定义子群 $N_{G}(E)$, 它在 $E$ 上的作用也叫共轭. 若两子集 $E,E'$ 满足 $\exists g\in G,E'=gEg^{-1}$, 则称 $E$ 与 $E'$ 共轭.

非交换群共轭作用的性状一般相当复杂. 对于 $x\in G$, 其稳定化子群正是中心化子 $Z_{G}(x)$, 而不动点集则是中心 $Z_{G}$. 剖析 $G$ 的共轭作用是了解其群结构的必由之路.

挠子是一类特别常见的 $G$-集, 这套语言需要有合适的几何背景方能发力: 参看 §4.11. 以下仅介绍最初步的例子.

例4.4.11 设 $G_{1},G_{2}$ 为群, 置

$$
\text{Isom}(G_{1},G_{2}):=\{\text{同构}\varphi:G_{1}\to G_{2}\}.
$$

当 $\text{Isom}(G_{1},G_{2})$ 非空时, 其上有 $\text{Aut}(G_{2})$ 的左作用 $(g,\varphi)\mapsto g\circ\varphi$, 其中 $g\in\text{Aut}(G_{2})$. 这使得 $\text{Isom}(G_{1},G_{2})$ 成为 $\text{Aut}(G_{2})$-挠子. 虽然这里只考虑群同构, 类似构造实则可以在任意范畴中进行, 请参见 §2.1.

我们当然不必自限于左作用，$\operatorname{Aut}(G_{1})$ 也借映射合成右作用于 $\operatorname{Isom}(G_{1},G_{2})$，两侧的作用满足 $(g\circ\varphi)\circ g'=g\circ(\varphi\circ g')$，故可并作 $\operatorname{Aut}(G_{1})\times\operatorname{Aut}(G_{2})^{op}$-作用，无论左看

<!-- page 121 -->

右看 Isom$(G_{1},G_{2})$ 都是挠子. 这样的结构称为双挠子.

挠子原来的定义稍显曲折, 然而它另有简捷的刻画如下, 在范畴论的框架中将会格外方便; 可参看 §4.11.

引理 4.4.12 设 $X$ 为 $G$-集, 则 $X$ 为挠子当且仅当映射

$$
\Phi:G\times X\longrightarrow X\times X
$$

$$
(g,x)\longmapsto(x,gx)
$$

是双射.

证明 据定义 $\Phi^{-1}(x,y)=\{g\in G:gx=y\}$. 因此映射 $\Phi$ 是单射当且仅当 $X$ 自由, 是满射当且仅当 $X$ 传递. $\square$

# 4.5 Sylow 定理

首先引入 $p$-群的概念.

定义 4.5.1 设 $p$ 为素数. 满足 $|G|=p^{m},m\in\mathbb{Z}_{\geq0}$ 的群 $G$ 称为 $p$-群.

应用命题 4.1.13, 易见 $p$-群的子群和商群仍是 $p$-群.

命题 4.5.2 设 $G$ 为非平凡 $p$-群, 则任意有限 $G$-集 $X$ 皆满足

$$
|X|\equiv|X^{G}|\mod{p}.
$$

证明 对任意 $x\in X$，命题 4.1.13 蕴涵 $(G:\mathrm{Stab}_{G}(x))$ 是 $p$ 的幂. 故有

$$
[x\notin X^{G}]\iff[\text{Stab}_{G}(x)\neq G]\iff(G:\text{Stab}_{G}(x))\equiv0\text{ mod }p.
$$

套入引理 4.4.7 即得所求.

推论 4.5.3 设 $G$ 为非平凡的 $p$-群, 则 $Z_{G}\neq\{1\}$.

证明 考虑 $G$ 的共轭作用 (例 4.4.10). 由命题 4.5.2 得到

$$
0\equiv|G|\equiv|Z_{G}|\mod{p},
$$

故 $|Z_{G}|>1$.

此式可用以递归地研究 $p$-群的结构, 兹举一例.

<!-- page 122 -->

推论 4.5.4 设 $G$ 为 $p$-群而 $H\subsetneq G$ 为真子群, 则 $H\subsetneq N_{G}(H)$. 特别地, $(G:H)=p$ 蕴涵 $H\lhd G$.

证明 已知 $Z_{G}$ 非平凡, 显然 $Z_{G}\subset N_{G}(H)$. 若 $Z_{G}\not\subset H$, 则 $H\subsetneq Z_{G}H\subset N_{G}(H)$. 因此不妨假设 $Z_{G}\subset H$. 现在对 $|G|$ 递归论证: 定义 $\bar{G}:=G/Z_{G}$, $\bar{H}:=H/Z_{G}$, 可假设

$$
\bar{H}\subseteq N_{\bar{G}}(\bar{H}).
$$

容易看出 $N_{G}(H)/Z_{G}=N_{\bar{G}}(\bar{H})$. 应用命题 4.2.8 即得 $H\subsetneq N_{G}(H)$.

另一个直接而重要的推论如下. 先回忆我们在 §4.1 定义的元素 $x\in G$ 的阶 $\operatorname{ord}(x)$. 
推论 4.5.5 (Cauchy 定理) 设 $G$ 为有限群, 素数 $p$ 整除 $|G|$, 则存在 $x\in G$ 使得 $\operatorname{ord}(x)=p$.

证明 定义集合

$$
X_{p}:=\{(g_{i})_{1\leq i\leq p}\in G^{p}:g_{1}\cdots g_{p}=1\}.
$$

不妨将下标 $1\leq i\leq p$ 看成 $\mathbb{Z}/p\mathbb{Z}$ 里的元素. 如此一来循环群 $\mathbb{Z}/p\mathbb{Z}$ 就作用在 $X_{p}$ 上: 陪集 $m+p\mathbb{Z}$ 的作用是平移下标

$$
(g_{i})_{i\in\mathbb{Z}/p\mathbb{Z}}\longmapsto(g_{i+m})_{i\in\mathbb{Z}/p\mathbb{Z}}.
$$

须证明此作用不逸出 $X_{p}$，仅须检查 $m=1$ 的情形：对等式 $g_{1}\cdots g_{p}=1$ 左乘以 $g_{1}^{-1}$，右乘以 $g_{1}$ 即是。由此导出 $(X_{p})^{\mathbb{Z}/p\mathbb{Z}}=\{(x,\ldots,x):x^{p}=1\}$。注意到 $x^{p}=1$ 且 $x\neq1$ 等价于 $\mathrm{ord}(x)=p$（参看例 4.2.10）。

由于 $g_{p}=(g_{1}\cdots g_{p-1})^{-1}$，投影映射 $X_{p}\to G^{p-1}$，$(g_{i})_{1\leq i\leq p}\mapsto(g_{i})_{1\leq i<p}$ 是双射，故

$$
|X_{p}|=|G|^{p-1}\equiv0\mod{p}.
$$

另一方面，命题4.5.2给出

$$
|X_{p}|\equiv|(X_{p})^{\mathbb{Z}/p\mathbb{Z}}|=1+|\{x\in G:\text{ord}(x)=p\}|\mod{p},
$$

故 $\{x\in G:\text{ord}(x)=p\}$ 非空.

约定 4.5.6 设 $p$ 为素数, $n\in\mathbb{Z}_{\geq1}$, 若 $p^{a}\mid n$ 而且 $p^{a+1}\nmid n$, 则写作 $p^{a}\|n$.

定义 4.5.7 设 $G$ 为 $n$ 阶有限群, $p$ 为素数. 设 $p^{m}\|n$, 满足 $|H|=p^{m}$ 的子群 $H$ 称为 $G$ 的 Sylow $p$-子群.

这意谓 $p$-子群 $H$ 在 Lagrange 定理的约束下达到最大可能阶数. 此定义显然仅在 $p\mid n$ 时才有实质意涵.

<!-- page 123 -->

引理 4.5.8 设 $p$ 为素数. 对任意非负整数 $b\leq a,a\neq0$ 和 $m$, 二项式系数满足同余式

$$
\begin{pmatrix}p^{m}a\\p^{m}b\end{pmatrix}\equiv\begin{pmatrix}a\\b\end{pmatrix}\mod{p}.
$$

证明 考虑以符号 $T$ 为变元的整系数多项式. 由于 $0<c<p\implies p\mid\binom{p}{c}$, 故

$$
(T+1)^{pa}=(T^{p}+p(\cdots)+1)^{a}\equiv(T^{p}+1)^{a}\mod{p}.
$$

即：两边逐系数模 $p$ 同余. 两侧以二项式定理展开, 比较 $T^{pb}$ 的系数即得 $m=1$ 的情形. 迭代 $m$ 次遂得一般情形. $\square$

定理 4.5.9 (Sylow 第一定理) 对任意素数 $p$, 任意有限群 $G$ 含有 Sylow $p$-子群.

下面论证供鉴赏之用, 另有它证如 [28, Theorem 6.2].

证明 (H. Wielandt) 置 $n:=|G|$，不妨假设 $p^{m}\|n$，$m\geq1$。定义

$$
Y:=\{\text{子集}E\subset G:|E|=p^{m}\}.
$$

由引理 4.5.8 知

$$
|Y|=\binom{n}{p^{m}}\equiv\binom{p^{-m}n}{1}=p^{-m}n\not\equiv0\mod{p}.
$$

群 $G$ 以左平移 $(g,E)\mapsto gE$ 作用于 $Y$. 由引理 4.4.7 和以上同余式知存在 $E\in Y$ 使得 $p\nmid(G:\mathrm{Stab}_{G}(E))$, 我们断言 $H:=\mathrm{Stab}_{G}(E)$ 是 Sylow $p$-子群. 首先注意到 $p\nmid\frac{|G|}{|H|}$ 故 $p^{m}$ 整除 $|H|$. 任取 $g\in E$, 由稳定化子的性质知 $Hg\subset E$; 配合 $|H|=|Hg|$ 遂得到 $|H|\leq|E|=p^{m}$, 故 $|H|=p^{m}$. 明所欲证. $\square$

引理 4.5.10 设 $p$ 为素数, 而 $P$ 是 $G$ 的 Sylow $p$-子群. 若 $G$ 的 $p$-子群 $H$ 满足 $H\subset N_{G}(P)$, 则 $H\subset P$.

证明 对群 $HP$ 应用命题 4.2.9 可得群同构 $HP/P\simeq H/H\cap P$, 故 $HP$ 仍是 $p$-群. 又因为 $P\subset HP\subset G$ 而 $P$ 是 Sylow $p$-子群, 必有 $HP=P$, 而这又等价于 $H\subset P$. $\square$

定理 4.5.11 (Sylow 第二定理) 令 $G$ 为有限群, $p$ 为素数. 则

(i) 任意 $p$-子群 $H\subset G$ 皆包含于某个 Sylow $p$-子群;

(ii) $G$ 的任两个 Sylow $p$-子群 $P,P'$ 皆共轭;

特别地，$G$ 中存在正规的 Sylow $p$-子群当且仅当 $G$ 有唯一的 Sylow $p$-子群.

证明 选定 Sylow $p$-子群 $P\subset G$, 并考虑它在 $G$ 的共轭作用下的轨道

$$
X:=\{gPg^{-1}:g\in G\}
$$

<!-- page 124 -->

任意 $Q\in X$ 都是 $G$ 的 Sylow $p$-子群，而且其稳定化子群是 $N_{G}(Q)$. 我们有 $G$-集的同构

$$
G/N_{G}(P)\xrightarrow{\sim}X
$$

$$
gN_{G}(P)\longmapsto gPg^{-1}.
$$

由于 $P\subset N_{G}(P)$，我们有 $|X|\not\equiv0\mod{p}$。现假设 $H\subset G$ 为 $p$-子群，那么 $H$ 也共轭作用于 $X$ 上。应用命题 4.5.2 得 $X^{H}$ 非空。取 $Q\in X^{H}$，从定义知 $H\subset N_{G}(Q)$，上述引理遂保证 $H\subset Q$，这就证明了第一个断言。若进一步要求 $H$ 为 Sylow $p$-子群，则必有 $H=Q$。由于 $X$ 中元素相互共轭，第二个断言随之得证。$\square$

定理 4.5.12 (Sylow 第三定理) 承上, $G$ 中 Sylow $p$-子群的个数 $\equiv1\mod{p}$.

证明 沿用上个证明的框架, 选定 Sylow $p$-子群 $P$ 并取 $H=P$, 以上业已证明了 $X^{P}$ 中的元素必为包含 $P$ 的 $p$-子群, 故 $X^{P}=\{P\}$. 套回命题 4.5.2 遂得 $|X|\equiv|X^{P}|=1 \mod p$. $\square$

命题 4.5.13 对每个素数 $p$, 有限群 $G$ 的每个 Sylow $p$-子群皆正规的充分必要条件是 $G=\prod_{p_1|G_1}H_{p}$, 其中 $H_{p}$ 是 $p$-子群.

证明 设 $p_{1}<\cdots<p_{r}$ 为素数. 若 $G$ 同构于直积 $\prod_{i=1}^{r}H_{p_i}$, 其中 $|H_{p_i}|=p_{i}^{a_i}$ ($a_{i}\in\mathbb{Z}_{\geq1}$), 那么 $H_{p_i}$ 自然地嵌入为 $G$ 的正规 Sylow $p_{i}$-子群, 而 $|G|=\prod_{i=1}^{r}p_{i}^{a_i}$.

反过来设 $|G|=p_{1}^{a_1}\cdots p_{r}^{a_r}$，而且对每个 $1\leq i\leq r$ 皆有正规 Sylow $p_{i}$-子群 $H_{p_i}$，它们的阶数两两互素，运用命题 4.1.13 可以在 $G$ 中验证 $H_{p_i}\cap\prod_{j\neq i}H_{p_j}=\{1\}$。于是引理 4.3.6 的条件成立，得到同构 $\prod_{i=1}^{r}H_{p_i}\xrightarrow{\sim}H_{p_1}\cdots H_{p_r}\subset G$。比较阶数可知 $H_{p_1}\cdots H_{p_r}=G$。□

# 4.6 群的合成列

将一个群设法拆解为较小的构件是群论的常见手法, 合成列是其中一例.

定义 4.6.1 (正规列) 群 $G$ 的递降子群链

$$
G=G_{0}\supset G_{1}\supset\cdots\supset G_{n}=\{1\}
$$

如满足 $\forall0\leq i<n$, $G_{i+1}\lhd G_{i}$, 则称之为正规列, 而群族

$$
G_{i}/G_{i+1},\quad i=0,\ldots,n-1
$$

<!-- page 125 -->

称为该列的子商. 正规列的加细是透过形如

$$
[\cdots\supset G_{i}\supset G_{i+1}\supset\cdots]\rightsquigarrow[\cdots\supset G_{i}\supset G'\supset G_{i+1}\supset\cdots]
$$

的反复插项得到的新列. 插入 $G'=G_{i}$ 或 $G_{i+1}$ 得到的加细是平凡的; 反之则称为真加细.

下节将考虑一种特殊的正规列, 在此一并定义.

定义 4.6.2 (中心列) 群 $G$ 的正规列 $G=G_{0}\supset G_{1}\supset\cdots$ 如对每个 $i$ 都满足

$$
G_{i}\lhd G,
$$

$$
G_{i}/G_{i+1}\subset Z_{G/G_{i+1}},
$$

则称为中心列.

定义4.6.3（合成列）若群$G$的正规列$G=G_{0}\supset G_{1}\supset\cdots$满足$G_{i+1}\subsetneq G_{i}$，而且子商皆为单群，则称之为合成列.

细观单群定义可见合成列正是无冗余项，而且无法再（真）加细的列。有限群总有合成列，一般的群则未必。

引理 4.6.4 (Zassenhaus 引理) 固定群 $G$, 考虑子群 $U,V$ 及各自的正规子群 $u\lhd U$, $v\lhd V$. 则有

$$
u(U\cap v)\lhd u(U\cap V),
$$

$$
(u\cap V)v\lhd(U\cap V)v,
$$

其中各项在注记 4.1.15 的意义下都是子群, 而且有自然的同构

$$
\frac{u(U\cap V)}{u(U\cap v)}\simeq\frac{(U\cap V)v}{(u\cap V)v}.
$$

证明 我们将表解各子群之间的关系, 图例如下:

![](../images/a7ac0c1d8eef35ed7f6ab4e9.png)

<!-- page 126 -->

其中 $H\subset N_{G}(N)$. 现断言有以下图表:

![](../images/1a040934255038a1e678e981.png)

首先留意有性质 $U\cap V\subset N_{G}(u)\cap N_{G}(v)$ 等等, 图中的积 $u(U\cap V)$ 等因而是子群. 图例第一条 (即: 子群在下) 显然成立. 又可逐一验证

$$
u(U\cap v)\cap(U\cap V)=(u\cap V)(U\cap v)=(U\cap V)\cap(u\cap V)v,
$$

$$
u\cap(u\cap V)(U\cap v)=u\cap V,
$$

$$
(u\cap V)(U\cap v)\cap v=U\cap v.
$$

故图例第三条 (子群交) 也成立. 同理可验证图例第四条 (子群积). 至于第二条 (正规子群), 从 $v\triangleleft V$ 可导出 $U\cap v\triangleleft U\cap V$, 从而 $u(U\cap v)\triangleleft u(U\cap V)$; 同理有 $(u\cap V)v\triangleleft(U\cap V)v$, 取交即得 $(u\cap V)(U\cap v)\triangleleft U\cap V$. 至此证成断言.

现在考虑图表中的两个平行四边形. 分别运用命题 4.2.9 可得自然同构

![](../images/56bbcc7b53094704172a4e3c.png)

明所欲证.

定义 4.6.5 设 $G=G_{0}\supset\cdots$ 为正规列, 我们视其子商 $(G_{i}/G_{i+1})_{i\geq0}$ 为不计顺序, 但计入重数的集合. 如果两个正规列长度相同, 而且其子商在上述意义下相等, 则称两正规列等价.

<!-- page 127 -->

# 定理 4.6.6 (Schreier 加细定理) 设

$$
G=G_{0}\supset\cdots\supset G_{r}\supset G_{r+1}=\{1\},
$$

$$
G=H_{0}\supset\cdots\supset H_{s}\supset H_{s+1}=\{1\}
$$

为 $G$ 的两个正规列, 则两者有等价的加细.

证明 对每个 $0\leq i\leq r$, $0\leq j\leq s$ 定义

$$
G_{i,j}:=G_{i+1}(H_{j}\cap G_{i}),
$$

$$
H_{j,i}:=(G_{i}\cap H_{j})H_{j+1}.
$$

先看 $G_{i,j}$，由 $G_{i+1}\lhd G_{i}$ 知其为子群。包含关系 $G_{i,j+1}\lhd G_{i,j}$ 成立，而且

$$
G_{i,0}=G_{i+1}(G\cap G_{i})=G_{i},\quad G_{i,s+1}=G_{i+1},
$$

遂得到 $(G_{i})_{i=0}^{r}$ 的加细

$$
\mathcal{G}:=[\cdots\supset G_{i}=G_{i,0}\supset G_{i,1}\supset\cdots G_{i,s}\supset G_{i,s+1}=G_{i+1}\supset\cdots].
$$

同理可见 $H_{j,i}$ 给出 $(H_{j})_{j=0}^{s}$ 的加细, 记为 $\mathcal{H}$. 在引理 4.6.4 中取 $u:=G_{i+1}$, $U:=G_{i}$ 和 $v:=H_{j+1}$, $V:=H_{j}$, 遂导出

$$
\frac{G_{i,j}}{G_{i,j+1}}=\frac{u(U\cap V)}{u(U\cap v)}\simeq\frac{(U\cap V)v}{(u\cap V)v}=\frac{H_{j,i}}{H_{j,i+1}}.
$$

当 $(i,j)$ 取遍所有可能, 正规列 $\mathcal{G}$, $\mathcal{H}$ 的各个子商在同构两边都恰好出现一次. 证毕. $\square$

# 定理 4.6.7 (Jordan–Hölder 定理) 群 $G$ 的任两个合成列皆等价.

证明 这是定理 4.6.6 配合定义 4.6.3 的直接推论.

因此，一旦群 $G$ 有合成列，则其子商在定义 4.6.5 的意义下无关合成列的选取.

定义 4.6.8 假设群 $G$ 有合成列, 定义其合成因子或 Jordan–Hölder 因子集 $JH(G)$ 为其任意合成列的全体子商 (不计顺序, 计入重数).

带重数集 $\mathrm{JH}(G)$ 是一种管用的不变量, 但它无法在同构意义下刻画群. 例如群 $\mathbb{Z}/4\mathbb{Z}$ 与 $\mathbb{Z}/2\mathbb{Z}\times\mathbb{Z}/2\mathbb{Z}$ 的合成因子都是 $\{\mathbb{Z}/2\mathbb{Z},\mathbb{Z}/2\mathbb{Z}\}$, 但两群不同构.

此外，给定群的正合列 $1\to N\to G\xrightarrow{\pi}Q\to1$. 假设 $N,Q$ 皆有合成列，则 $G$ 亦有

<!-- page 128 -->

合成列，而且

$$
\text{JH}(G)=\text{JH}(N)\cup\text{JH}(Q),\tag{4.4}
$$

这里的并集当然是计入重数的. 论证如下: 分别考虑 $Q$ 和 $N$ 的合成列 $(Q_{i})_{i}$, $(N_{j})_{j}$, 两者可以衔接成合成列

$$
G\supset\pi^{-1}(Q_{1})\supset\cdots\supset\pi^{-1}(Q_{r})=N\supset N_{1}\supset\cdots.
$$

其合成因子正是 $\mathrm{JH}(N)\cup\mathrm{JH}(Q)$.

命题 4.6.9 若 $G$ 为有限交换群, 则 $\mathrm{JH}(G)$ 中的元素都是素数阶群.

留意: 素数阶群都是循环群.

证明 可假设 $G$ 非平凡群. 推论 4.5.5 确保存在素数 $p$ 及 $p$ 阶元素 $t\in G$. 考虑交换群的正合列

$$
1\to\langle t\rangle\to G\to G/\langle t\rangle\to1
$$

并利用 (4.4) 施递归于 $|G|$，即得所求.

我们将在推论 6.7.9 详细描述有限交换群的结构.

# 4.7 可解群与幂零群

可解群的概念源于 Galois 对高次方程根式解的研究, 幕零与超可解群则是其变体. 这些概念在 Lie 群, Lie 代数的研究中占有重要地位, 本节主要介绍其群论的面向. 请先回忆定义 4.6.1, 4.6.2 中的子群列.

定义 4.7.1 设 $G$ 为群.

1. 若存在正规列 $G=G_{0}\supset G_{1}\supset\cdots\supset G_{r}=\{1\}$ 使得每个子商都交换, 则称之为可解群;

2. 承上, 若对每个 $i$ 皆有 $G_{i}\lhd G$, 且 $G_{i}/G_{i+1}$ 是素数阶循环群, 则称之为超可解群;

3. 如果存在中心列 $G=G_{0}\supset G_{1}\supset\cdots\supset G_{r}=\{1\}$，则称之为幂零群.

我们希望在上述定义中找到一类典则的正规列/中心列, 借以检验一个群是否可解或幂零. 以下概念是必要的.

定义 4.7.2 对于 $x,y\in G$，定义换位子

$$
[x,y]:=xyx^{-1}y^{-1}.
$$

<!-- page 129 -->

对任意子集 $A,B\subset G$, 置 $[A,B]\lhd G$ 为包含 $\{[a,b]:a\in A,b\in B\}$ 的最小正规子群, 或简称为它们生成的正规子群. 递归地定义 $G$ 之

◇导出列：$\begin{cases}\mathcal{D}^{i+1}G:=[\mathcal{D}^{i}G,\mathcal{D}^{i}G]\quad(i\geq0)\\\mathcal{D}^{0}G:=G,\end{cases}$

◇降中心列：$\begin{cases}\mathscr{C}^{i+1}G:=[\mathscr{C}^{i}G,G]\quad(i\geq0)\\\mathscr{C}^{0}G:=G.\end{cases}$

容易验证以下性质. 设 $i\in\mathbb{Z}_{\geq0}$:

◇ $xy=yx\iff[x,y]=1$，而 $[x,y]^{-1}=[y,x]$;

◇ 对于任意群同态 $\varphi:G_{1}\to G_{2}$, 有 $\varphi[x,y]=[\varphi(x),\varphi(y)]$;

◇ $\mathcal{D}^{i}G\subset\mathcal{C}^{i}G$;

◇ $\mathcal{D}^{i}G\lhd G$, $\mathcal{C}^{i}G\lhd G$: 事实上 $G$ 的任何自同构都保持子群 $\mathcal{D}^{i}G$ 和 $\mathcal{C}^{i}G$.

关于 $\mathscr{D}^{i}G,\mathscr{C}^{i}G$ 的性质可以递归地证明. 我们也称 $G_{der}:=\mathscr{D}^{1}G$ 为 $G$ 的导出子群. 而 $G_{ab}:=G/G_{der}$ 称为 $G$ 的交换化. 下述泛性质表明了 $G\to G_{ab}$ 是 $G$ 的”极大交换商”.

引理 4.7.3 商群 $G_{ab}$ 是交换群. 对任意交换群 $A$ 和同态 $\varphi:G\to A$, 存在唯一的同态 $\psi:G_{ab}\to A$ 使下图交换.

![](../images/377d75164633b03fb2f037dc.png)

特别地，商群 $G/N$ 交换当且仅当 $N\supset G_{der}$，相应地有商同态 $G_{ab}\twoheadrightarrow G/N$.

证明 设 $x,y\in G$ 映至 $\bar{x},\bar{y}\in G/G_{\mathrm{der}}$，则 $[\bar{x},\bar{y}]$ 是 $[x,y]\in G_{\mathrm{der}}$ 的像，故平凡。关于 $\psi$ 的存在性相当于 $\ker(\varphi)\supset G_{\mathrm{der}}$，由 $1=[\varphi(x),\varphi(y)]=\varphi([x,y])$ 立可导出。唯一性则缘于 $\psi(\bar{x})=\varphi(x)$。 $\square$

引理 4.7.4 对任意群 $G$,

(i) 对每个 $i$, 商群 $\mathcal{D}^{i}G/\mathcal{D}^{i+1}G$ 交换, 而 $\mathcal{C}^{i}G/\mathcal{C}^{i+1}G$ 包含于 $Z_{G/\mathcal{C}^{i+1}G}$;

(ii) 群 $G$ 可解当且仅当 $n$ 充分大时 $\mathscr{D}^{n}G=\{1\}$;

(iii) 群 $G$ 幂零当且仅当 $n$ 充分大时 $\mathcal{C}^{n}G=\{1\}$.

证明 先证 (i). 商群 $\mathcal{D}^{i}G/\mathcal{D}^{i+1}G$ 交换缘于引理 4.7.3. 另一方面, 置 $\bar{G}:=G/\mathcal{C}^{i+1}G$; 据定义 $[\mathcal{C}^{i}G,G]\subset\mathcal{C}^{i+1}G$ 等价于 $[\mathcal{C}^{i}G/\mathcal{C}^{i+1}G,\bar{G}]=\{1\}$, 后者又等价于 $\mathcal{C}^{i}G/\mathcal{C}^{i+1}G\subset Z_{\bar{G}}$.

现证 (ii). 假设有正规列 $G=G_{0}\supset G_{1}\supset\cdots\supset G_{r}=\{1\}$，其子商皆交换. 对 $G\to G/G_{1}$ 应用引理 4.7.3 可得 $\mathcal{D}^{1}G\subset G_{1}$. 由此递归地对所有 $i\geq0$ 导出 $\mathcal{D}^{i}G\subset G_{i}$. 是以 $\mathcal{D}^{r}G=\{1\}$. 反之若 $\mathcal{D}^{r}G=\{1\}$，则正规列 $G_{i}:=\mathcal{D}^{i}G$ 满足所需条件.

<!-- page 130 -->

对 (iii) 的证明类似. 设有中心列 $G=G_{0}\supset G_{1}\supset\cdots\supset G_{r}=\{1\}$. 对 (i) 的论证中业已说明了 $G_{i}/G_{i+1}\subset Z_{G/G_{i+1}}$ 蕴涵 $[G_{i},G]\subset G_{i+1}$ ($i=0$ 的情形是显然的), 故可递归地导出 $\mathscr{C}^{i}G\subset G_{i}$, 故 $\mathscr{C}^{r}G=\{1\}$. 反之假设 $\mathscr{C}^{r}G=\{1\}$, 那么 $G_{i}:=\mathscr{C}^{i}G$ 给出所求的中心列. 证毕. $\square$

注记 4.7.5 设 $G$ 为幂零群, $\mathscr{C}^{n}G=\{1\}$, 则对任意 $x\in G$, 映射 $[x,\cdot]:g\mapsto[x,g]$ 迭代 $n$ 次后的像落在 $\mathscr{C}^{n}G$, 故成为平凡映射 $g\mapsto1$. 这解释了“幂零”一词的来由.

引理 4.7.6 设 $G$ 为群, 用 $\mathcal{P}$ 代表可解, 超可解或幂零三种性质之一.

若 $G$ 具有性质 $\mathcal{P}$, 则 $G$ 的子群和商群都有性质 $\mathcal{P}$;

◇设 $N\lhd G$, 令 $\bar{G}:=G/N$, 则 $G$ 可解当且仅当 $N,\bar{G}$ 皆可解.

证明 设 $N$ 是 $G$ 的子群, $\bar{G}$ 是 $G$ 的商群. 由定义知 $\mathcal{D}^{i}N\subset\mathcal{D}^{i}G$, 而 $\mathcal{D}^{i}\bar{G}$ 是 $\mathcal{D}^{i}G$ 的商群; 类似性质对 $\mathcal{C}^{i}G$ 亦成立. 由此知性质 $\mathcal{P}\in\{\text{可解, 幂零}\}$ 传递到 $N$ 和 $\bar{G}$ 上. 接着证明 $N\lhd G$ 和 $\bar{G}=G/N$ 皆可解蕴涵 $G$ 可解: 假设 $\mathcal{D}^{r}\bar{G}=\{1\}$ 且 $\mathcal{D}^{s}N=\{1\}$, 则 $\mathcal{D}^{r}G\subset N$, 而 $\mathcal{D}^{r+s}G\subset\mathcal{D}^{s}N=\{1\}$, 故 $G$ 可解.

最后证明超可解性可以传递到子群 $N$ 和商群 $\bar{G}$. 设有 $G=G_{0}\supset\cdots\supset G_{r}=\{1\}$ 使得 $G_{i}\lhd G$ 且各子商皆为素数阶循环群. 取 $N_{i}:=N\cap G_{i}$ 及 $\bar{G}_{i}:=\pi(G_{i})$ (正规情形), 其中 $\pi:G\to\bar{G}$ 是满同态, 分别得到 $N$ 与 $\bar{G}$ 中满足类似性质的子群列, 故 $N,\bar{G}$ 皆为超可解群. $\square$

由 $\mathcal{D}^{i}G\subset\mathcal{C}^{i}G$ 知幂零蕴涵可解. 事实上还有下述稍强的结果.

引理 4.7.7 对于有限群, 幂零 $\implies$ 超可解 $\implies$ 可解.

证明 显然超可解蕴涵可解. 现给定幂零群 $G$，假设 $\mathscr{C}^{r+1}G=\{1\}$. 已知 $\mathscr{C}^{r}G$ 包含于 $G=G/\mathscr{C}^{r+1}G$ 的中心; 特别地, 它是交换群. 故可取其中的合成列

$$
\mathcal{C}^{r}G=V_{0}\supset V_{1}\supset\cdots\supset V_{s+1}=\{1\}
$$

使其子商皆为素数阶循环群 (命题 4.6.9). 对降中心列的长度 $r$ 作归纳, 知 $\bar{G}:=G/\mathscr{C}^{r}G$ 也有正规列

$$
\bar{G}=\bar{G}_{0}\supset\cdots\supset\bar{G}_{t+1}=\{1\},\quad\bar{G}_{i}\lhd\bar{G}
$$

满足与 $(V_{i})_{i}$ 相同的性质. 取 $G_{i}$ 为 $\bar{G}_{i}$ 在 $G$ 中原像, 则 $G_{i}\lhd G$; 另一方面, $V_{j}\subset\mathscr{C}^{r}G\subset Z_{G}$ 蕴涵 $V_{j}\lhd G$. 于是子群列

$$
G=G_{0}\supset\cdots\supset G_{t}\supset V_{0}\supset\cdots\supset V_{s+1}=\{1\}
$$

满足超可解群所需条件.

关于可解有限群最著名的结果当属 Feit–Thompson 定理 [12]：任意奇数阶有限群

<!-- page 131 -->

皆可解．该定理曾经有力地推动了有限群的分类工作；作为一篇有限群论的论文，其长度与繁复亦属空前，然而还远远不是绝后的.

例 4.7.8 可解群的典型例子是上三角矩阵群. 具体地说, 选定任意域 $\Bbbk$, 记 $\mathrm{GL}(n,\Bbbk)$ 为 $\Bbbk$ 上的 $n\times n$ 可逆矩阵对乘法构成的群 $(n\in\mathbb{Z}_{\geq1})$. 考虑 $\mathrm{GL}(n,\Bbbk)$ 的如下子群

$$
B:=\begin{pmatrix}*&\cdots&*\\&\ddots&\vdots\\0&&*\end{pmatrix}\supset U:=\begin{pmatrix}1&\cdots&*\\&\ddots&\vdots\\0&&1\end{pmatrix}
$$

其中 * 表任意元素, 此外对 $B,U$ 分别要求对角元全可逆和全为 1. 那么 $B$ 是可解群, $U$ 是幂零群. 这些性质可以用矩阵计算说明, 但这里从抽象观点考察或许更合适: 以下设 $\mathcal{V}$ 为 $n$ 维 $\mathbb{k}$-向量空间. 考虑线性子空间链

$$
\mathcal{V}=\mathcal{V}_{0}\supset\cdots\supset\mathcal{V}_{n}=\{0\},\quad\dim_{\Bbbk}\mathcal{V}_{i}/\mathcal{V}_{i+1}=1\quad(0\leq i<n).
$$

方便起见, 对 $m>n$ 置 $\mathcal{V}_{m}:=\{0\}$. 记 $\mathcal{V}$ 的线性自同构群记为 $\mathrm{GL}(\mathcal{V})$. 命

$$
U_{r}:=\{x\in\mathrm{GL}(\mathcal{V}):\forall i,(x-1)(\mathcal{V}_{i})\subset\mathcal{V}_{i+r}\},r\in\mathbb{Z}_{\geq1};
$$

当然，1 代表恒等映射. 显然 $U_{1}\supset U_{2}\supset\cdots\supset U_{n}=\{1\}$. 一并留意到 $U_{r}$ 的定义蕴涵 $\forall i,x(\mathcal{V}_{i})\subset\mathcal{V}_{i}$. 我们断言每个 $U_{r}$ 都是子群，而且对所有 $r,s$ 都有 $[U_{r},U_{s}]\subset U_{r+s}$.

首先, 若 $x,x'\in U_{r}$, 则 $xx'-1=(x-1)x'+(x'-1)$ 依然将每个 $\mathcal{V}_{i}$ 映入 $\mathcal{V}_{i+r}$, 故 $U_{r}$ 对乘法封闭. 若 $x=1-X\in U_{r}$, 则 $\mathrm{End}_{\mathbb{k}}(\mathcal{V})$ 中的等式 $X^{n}=0$ 和

$$
(1-X)^{-1}=\sum_{k=0}^{n-1}X^{k}=1+X\sum_{k=1}^{n-1}X^{k-1}\in U_{r},
$$

说明 $U_{r}$ 对取逆封闭. 现在设 $x=1-X\in U_{r}$ 而 $y=1-Y\in U_{s}$. 按上式在 $\mathrm{End}_{\Bbbk}(\mathcal{V})$ 中展开 $[y,x]=yxy^{-1}x^{-1}$. 为了方便集项, 我们用 $qX,vY$ 取代 $X,Y$, 其中 $q,v$ 是形式变元; 这相当于容许线性变换的系数为 $q,v$ 的多项式. 于是

$$
(1-vY)(1-qX)(1-vY)^{-1}(1-qX)^{-1}=(1-vY)(1-qX)\cdot\sum_{h=0}^{n-1}v^{h}Y^{h}\cdot\sum_{k=0}^{n-1}q^{k}X^{k}
$$

$=\text{常数项}+\text{仅含}q\text{的项}+\text{仅含}v\text{的项}+\text{含}qv\text{的项.}$

左式代入 $q=v=0$ 可知常数项为 1; 代入 $v=0$ (或 $q=0$) 可知仅含 $q$ (或仅含 $v$) 的项为 0; 代入 $q=v=1$ 则得到 $[y,x]$: 其中含 $qv$ 的项同时有 $X$ 和 $Y$ 出现, 这样的项必

<!-- page 132 -->

将 $\mathcal{V}_{i}$ 映入 $\mathcal{V}_{i+r+s}$. 综之 $[x,y]^{-1}=[y,x]\in U_{r+s}$, 于是证出了 $[U_{r},U_{s}]\subset U_{r+s}$. 作为推论, $xyx^{-1}=[x,y]y$ 导致 $r\geq s\implies U_{r}\lhd U_{s}$.

以下定义 $U:=U_{1}$. 于是乎 $U_{r}\lhd U$ 和 $[U_{r},U]\subset U_{r+1}$. 这说明 $(U_{r})_{1\leq r\leq n}$ 是 $U$ 的中心列, 从而 $U$ 是幂零群. 我们有满的群同态 $\Phi$

$$
\begin{aligned}B:=\{x\in\mathrm{GL}(\mathcal{V}):\forall i,x(\mathcal{V}_{i})\subset\mathcal{V}_{i}\}&\xrightarrow{\Phi}\bigoplus_{i=0}^{n-1}\mathrm{GL}(\mathcal{V}_{i}/\mathcal{V}_{i+1})\simeq(\Bbbk^{\times})^{n},\\&x\mapsto(x|_{\mathcal{V}_i/\mathcal{V}_{i+1}})_{i=0}^{n},\end{aligned}
$$

其中因为 $x$ 保持每个 $\mathcal{V}_{i}$, 可取 $x$ 在每个子商 $\mathcal{V}_{i}/\mathcal{V}_{i+1}$ 上的诱导自同构. 显然 $\ker(\Phi)=U$, 所以 $U\lhd B$ 而且 $B/U\simeq\operatorname{im}(\Phi)$ 交换. 若取定 $\mathcal{V}$ 的基 $e_{1},\ldots,e_{n}$ 使得

$$
\mathcal{V}_{i}=\bigoplus_{1\leq j\leq n-i}\Bbbk e_{j}
$$

并且将 $\mathrm{GL}(\mathcal{V})$ 中的元素写成矩阵, 一切回归之前对 $B,U$ 的矩阵定义, 而 $x|_{\mathcal{V}_i/\mathcal{V}_{i+1}}$ 恰是 $x$ 的第 $i$ 个对角元. 从 $B/U$ 交换和引理 4.7.6 立见 $B$ 可解.

现在考虑另一种构造. 对于群 $G$, 取 $Z^{0}=\{1\}$, 并递归地定义 $Z^{i+1}\lhd G$ 为 $Z_{G/Z^i}$ 对商同态 $G\twoheadrightarrow G/Z^{i}$ 的原像 $(i\geq0)$. 因此 $Z^{i+1}\supset Z^{i}$. 称 $\{1\}=Z^{0}\subset Z^{1}\subset\cdots\supset G$ 为群 $G$ 的升中心列. 设若存在 $n$ 使得 $Z^{n}=G$, 逆序观察遂得 $G=Z^{n}\supset Z^{n-1}\supset\cdots\supset Z^{0}=\{1\}$, 由构造易知此为 $G$ 的中心列, 故此时 $G$ 幂零.

命题4.7.9 令 $p$ 为素数, 则有限 $p$-群皆幂零.

证明 设 $|G|=p^{n}$. 考虑 $G$ 的升中心列 $(Z^{i})_{i}$; 由前述观察知对每个 $i\geq0$, 或者 $Z^{i}=G$ 或者 $G/Z^{i}$ 是非平凡 $p$-群. 后一情形下推论 4.5.3 蕴涵 $Z_{G/Z^i}\neq\{1\}$ 故 $Z^{i+1}\supsetneq Z^{i}$, 此时 $p|(Z^{i+1}:Z^{i})$. 于是升中心列必须在 $n$ 步内止于 $G$. $\square$

例 4.7.10 Heisenberg 群是一类特别的幂零群. 为方便起见, 我们仅在实数域 $\mathbb{R}$ 上操作. 考虑一个有限维 $\mathbb{R}$-向量空间 $W$ 连同其上的非退化双线性型

$$
\langle\cdot|\cdot\rangle:W\times W\to\mathbb{R},
$$

并假设 $\langle\cdot|\cdot\rangle$ 反对称: $\forall w,w'$, $\langle w|w'\rangle=-\langle w'|w\rangle$; 这类双线性型称作辛形式. 定义

$$
\mathcal{H}(W):=\mathbb{R}\times W,
$$

其上的二元运算定为

$$
(t,X)\cdot(s,Y):=\left(t+s+\frac{\langle X,Y\rangle}{2},X+Y\right).
$$

<!-- page 133 -->

请读者验证 $\mathcal{H}(W)$ 满足群公理, 而且 $\mathbb{R}=\mathbb{R}\times\{0\}$ 正是 $\mathcal{H}(W)$ 的中心. 我们有群的正合列

$$
0\to\mathbb{R}\to\mathcal{H}(W)\to W\to0
$$

其中 $\mathbb{R}$ 和 $W$ 对加法构成群. 因而 $\mathcal{H}(W)\supset\mathbb{R}\supset\{0\}$ 是中心列, $\mathcal{H}(W)$ 是幂零群.

为说明 Heisenberg 群的来由, 下面取定 $n$ 维 $\mathbb{R}$-向量空间 $V$. 我们须考虑 $V$ 上的某个复值函数空间, 具体选取无关宏旨, 以下不妨就使用速降函数空间 $\mathscr{S}(V)\ni f$; 定义其上的算子空间

$$
L':=\{f\mapsto xf:x\in\operatorname{Hom}_{\mathbb{R}}(V,\mathbb{R})\}(逐点乘以x),
$$

$$
L:=\{f\mapsto\partial_{v}f:v\in V.\tag{方向导数}
$$

若选取 $V$ 的一组基 $v_{1},\ldots,v_{n}$ 及其对偶基 $x_{1},\ldots,x_{n}$ (即: $x_{i}(v_{j})=\delta_{i,j}$)，那么 $\partial_{v_1},\ldots,\partial_{v_n}$ 和 $x_{1},\ldots,x_{n}$ 分别构成了 $L$ 和 $L'$ 的基. 对于任意线性算子 $X,Y:\mathscr{S}(V)\to\mathscr{S}(V)$，相应的换位子 $[X,Y]$ 定义成线性算子 $XY-YX$. 则 $[\cdot,\cdot]$ 是反对称双线性型, 而且对任意 $1\leq i,j\leq n$ 有

$$
[x_{i},x_{j}]=0,\quad[\partial_{v_i},\partial_{v_j}]=0,
$$

$$
[\partial_{v_i},x_{j}]=\delta_{i,j}:=\begin{cases}1,&i=j,\\0,&i\neq j.\end{cases}
$$

这些等式不外是初等数学分析. 由以上关系式知 $L\cap L'=\{0\}$，且 $[\cdot,\cdot]$ 在向量空间的直和 $W:=L\oplus L'$ 上非退化. 如此遂从 $V$ 得到 Heisenberg 群 $\mathcal{H}(W)$. 在量子力学中，取 $V=\mathbb{R}^{3}$ 并适当选取量纲使得 $\hbar=1$，则 $L$ 和 $L'$ 分别由空间中的动量 $p_{i}:=\sqrt{-1}\partial_{v_i}$ 和位置算子 $q_{i}:=x_{i}$ 张成. 关系式 $[\partial_{v_i},x_{j}]=\delta_{i,j}$ 化作量子力学里熟知的典则对易关系. 注意到 $p_{i}$ 正是 $q_{i}$ 的 Fourier 变换.

# 4.8 自由群

设 X 为集合. 概略地说, X 上的自由群 $\mathbf{F}(X)$ 是由从 X 的元素出发, “形式地” 进行乘法与取逆所能得到的表达式组成的群. 这些表达式称为自由群里的字, 也称 X 为字母集. 例如当 $X=\{x,y\}$ 时, $\mathbf{F}(X)$ 是由

$$
1,x,y,x^{-1},y^{-1},xy,yx,x^{2},yxy,\cdots
$$

等无穷多个字组成的集合. “自由”意谓字的乘法除群论的基本要求如结合律和$xx^{-1}=1$ 外, 再无其它约束. 自由群可以由泛性质 (参看 §2.4) 刻画. 我们也一并考虑

<!-- page 134 -->

自由幺半群.

定义 4.8.1 (自由幺半群) 考虑形如 $(\mathbf{M}(X),\iota)$ 的资料, 其中 $\mathbf{M}(X)$ 是幺半群而 $\iota:X\to\mathbf{M}(X)$ 是集合间的映射. 若对任意幺半群 $M'$ 及映射 $\iota':X\to M'$, 存在唯一的同态 $\varphi:\mathbf{M}(X)\to M$ 使得下图交换

![](../images/b2c2f2d72f23ac12babab973.png)

则称 $(\mathbf{M}(X),\iota)$ 为 $X$ 上的自由幺半群.

定义 4.8.2 (自由群) 考虑形如 $(\mathbf{F}(X),\iota)$ 的资料, $\mathbf{F}(X)$ 是群而 $\iota:X\to\mathbf{F}(X)$ 是集合间的映射. 若对任意群 $G$ 及映射 $\iota':X\to G$, 存在唯一的同态 $\varphi:\mathbf{F}(X)\to G$ 使得下图交换

![](../images/cfc626c7e57130d36fb20406.png)

则称 $(\mathbf{F}(X),\iota)$ 为 $X$ 上的自由群.

由定义立得 $\mathbf{M}(X)$, $\mathbf{F}(X)$ 的一些形式性质, 例如任意映射 $f:X\to Y$ 给出唯一的交换图表

![](../images/11c9b8d40aba04e7a72e1539.png)

其中 $\varphi_{f}$ 是同态：在 $\mathbf{M}(X)$ 的泛性质中取 $M'=\mathbf{M}(Y)$，$\iota'=\iota_{Y}\circ f$ 即可；显然 $\varphi_{\mathrm{id}_X}=\mathrm{id}_{\mathbf{M}(X)}$，因此 $X\mapsto\mathbf{M}(X)$ 成为函子。同理 $X\mapsto\mathbf{F}(X)$ 也有类似的函子性，记号中经常略去 $\iota$。

注记 4.8.3 换个角度看, 自由群的构造 $X\mapsto(\mathbf{F}(X),\iota:X\to\mathbf{F}(X))$ 决定了忘却函子 $U:\mathsf{Grp}\to\mathsf{Set}$ 的左伴随函子:

$$
\begin{aligned}\operatorname{Hom}_{\text{Set}}(X,G)&\xrightarrow{\sim}\operatorname{Hom}_{\text{Grp}}(\mathbf{F}(X),G)\\\iota'&\longmapsto\varphi.\end{aligned}
$$

大而化之地说，代数学中的一条基本原理是

自由构造 = 忘却函子的左伴随.

之后讨论多项式环, 自由模等构造时还会反复见证这一原理.

<!-- page 135 -->

给定 $X$，由 §2.4 的讨论知自由幺半群或自由群若存在，则在差一个唯一同构的意义下是唯一的。举自由群为例，若资料 $(F_{1},\iota_{1})$ 和 $(F_{2},\iota_{2})$ 都是自由幺半群，则从定义知存在唯一的同态 $F_{1}\xleftrightarrow[\psi]{\varphi}F_{2}$ 使得 $\varphi\iota_{1}=\iota_{2},\psi\iota_{2}=\iota_{1}$。由唯一性可知 $\varphi\psi\iota_{2}=\iota_{2}\implies\varphi\psi=\mathrm{id}_{F_2}$，同理 $\psi\varphi=\mathrm{id}_{F_1}$，它们是所求的同构。

万事俱备，只差构造。我们先处理自由幺半群 $(\mathbf{M}(X),\iota)$。定义 $\mathbf{M}(X)$ 为形如

$$
g:=x_{1}x_{2}\cdots x_{n},\quad n\in\mathbb{Z}_{\geq0},\quad x_{1},\ldots,x_{n}\in X
$$

的“字”构成的集合; 严格说, 字 $g$ 是 $X$ 中一个 $n$ 项的序列 $(x_{1})_{i=1}^{n}$; 称 $n$ 为字 $g$ 的长度. 当 $n=0$ 时相应的字是空的 (即空序列), 记之为 1.

设 $g=x_{1}\cdots x_{n}$, $h=y_{1}\cdots y_{m}$ 为两个字, 其积 $gh$ 无非是两字的合成

$$
gh:=x_{1}\cdots x_{n}y_{1}\cdots y_{m};
$$

按定义自然有 $g\cdot1=g=1\cdot g$ 以及结合律 $g(hk)=(gh)k$. 这就赋予 $\mathbf{M}(X)$ 幺半群结构. 映射 $\iota:X\to\mathbf{M}(X)$ 将 $x\in X$ 映到长为一的字 $x\in\mathbf{M}(X)$.

引理 4.8.4 上述资料 $(\mathbf{M}(X),\iota)$ 是 $X$ 上的自由幺半群.

证明 对于任意幺半群 $M'$ 及映射 $\iota':X\to M'$, 定义 4.8.1 中的 $\varphi$ 必满足

$$
\varphi:x_{1}\cdots x_{n}\longmapsto\iota'(x_{1})\cdots\iota'(x_{n}),\quad x_{1},\ldots,x_{n}\in X
$$

于是 $\varphi$ 唯一; 按 $\mathbf{M}(X)$ 的构造, 上式亦给出良定的 $\varphi$.

以下策略是从幺半群的融合积构造自由群.

定义 4.8.5 (融合积) 令 $(M_{i})_{i\in I}$ 为一族幺半群. 给定幺半群 $A$ 及一族同态 $(f_{i}:A\to M_{i})_{i\in I}$. 满足以下泛性质的资料 $(M,(\varphi_{i})_{i\in I})$ 称为 $(M_{i},f_{i})_{i\in I}$ 的融合积:

◇$M$ 是幺半群, $\forall i\in I,\varphi_{i}:M_{i}\to M$ 是同态;

◇合成同态 $h:=\varphi_{i}f_{i}:A\to M$ 与 $i$ 无关；

◇ 若资料 $(M',(\varphi'_{i})_{i\in I})$ 也满足以上性质, 则存在唯一同态 $\varphi:M\to M'$ 使得下图交换.

![](../images/9107b9bfcc061292ac1a18ab.png)

融合积既以泛性质定义, 自然满足熟知的唯一性, 不再赘述. 在此给出一种构造方

<!-- page 136 -->

法：取$M_{i}$的无交并和相应的自由幺半群

$$
S:=\bigsqcup_{i\in I}M_{i},\quad\iota:S\to\mathbf{M}(S).
$$

我们希望在 $\mathbf{M}(S)$ 中嫁接各个 $M_{i}$ 的乘法, 并黏合诸 $f_{i}$ 的像. 请考虑幺半群 $(\mathbf{M}(S),\cdot)$ 上由

$$
\underbrace{xy}_{\text{在 }M_i\text{ 中}}\sim\underbrace{x\cdot y}_{\text{在 }M(S)\text{ 中}},\quad i\in I,\ x,y\in M_{i},
$$

$$
\underbrace{1}_{M_i\ \text{幺元}}^{i}\sim\underbrace{1}_{\mathbf{M}(S)\ \text{幺元}}^{i},\quad i\in I,
$$

$$
f_{i}(a)\sim f_{j}(a),\quad i,j\in I,\ a\in A,
$$

和 (4.1) 生成的等价关系 ~. 根据 §4.2 中关于商结构的讨论, 商集

$$
M:=\mathbf{M}(S)/\sim.
$$

具有自然的幺半群结构. 定义合成同态 $\varphi_{i}:M_{i}\to\mathbf{M}(S)\to M$，由构造知同态 $\varphi_{i}f_{i}$ 无关乎 $i$，记之为 $h:A\to M$。而且 $M$ 中任意元素总能表成形如 $\varphi_{i}(x)(i\in I)$ 的元素的积.

引理 4.8.6 以上构造的资料 $(M,(\varphi_{i})_{i\in I})$ 是 $(M_{i},f_{i})_{i\in I}$ 的融合积.

证明 对于定义 4.8.5 中考察的资料 $(M',(\varphi'_{i})_{i\in I})$, 逐步导出

(i) 同态 $\mathbf{M}(S)\to M'$, 使得 $\varphi_{i}(x)\in M_{i}$ 映至 $\varphi'_{i}(x)$ (用定义 4.8.1);

(ii) 同态 $\varphi:M=(\mathbf{M}(S)/\sim)\to M'$, 使得图表

$$
\begin{array}{c}\mathbf{M}(S)\xrightarrow{\quad}M'\\\downarrow\xrightarrow{\varphi}\\M=\mathbf{M}(S)/\sim\end{array}
$$

交换 (利用等价关系 ~ 的定义).

易见 $\varphi$ 使定义 4.8.5 中的图表交换. 既然诸 $\varphi_{i}$ 的像生成 $M$, 这是唯一的取法.

根据以上构造, 融合积 $M$ 的元素总能表成形如

$$
m=\varphi_{i_1}(m_{1})\varphi_{i_2}(m_{2})\cdots\varphi_{i_n}(m_{n}),\quad m_{j}\in M_{i_j}
$$

的有限积; 不致混淆时简记为

$$
m=m_{1}\cdots m_{n}\in M.
$$

<!-- page 137 -->

若每个 $m_{j}\in M_{i_j}$ 皆可逆，则 $m_{1}\cdots m_{n}\in M$ 亦可逆, 这是因为

$$
(m_{1}\cdots m_{n})^{-1}=m_{n}^{-1}\cdots m_{1}^{-1}.\tag{4.5}
$$

今引入条件

$$
\forall i\in I,\exists\text{子集}H_{i}\subset M_{i}\text{使得}\begin{array}{l}A\times H_{i}\xrightarrow{1:1}M_{i}\\\cup\qquad\cup\\ (a,x_{i})\longmapsto f_{i}(a)x_{i}.\end{array}\tag{4.6}
$$

将 $M$ 的元素表成 $m=m_{1}\cdots m_{n}$ 的形式, $m_{j}\in M_{i_j}$, 其中 $i_{1},\ldots,i_{n}\in I$. 集项后可以假设相邻的 $i_{j}$ 必相异. 据 (4.6) 可设 $m_{j}=f_{i_j}(a_{j})x_{j}$, 其中 $a_{j}\in A$ 而 $x_{j}\in H_{i_j}$. 我们希望在 $m$ 的表达式中将 $a_{j}$ 全移到左端. 为此考察 $n=2$ 的情形足矣: 在 $M_{1}$ 中可写 $x_{1}f_{i_1}(a_{2})=f_{i_1}(a'_{2})x'_{1}$; 于是融合积 $M$ 的性质确保 $h(a_{1})x_{1}h(a_{2})x_{2}=h(a_{1})h(a'_{2})x'_{1}x_{2}$. 如此工序给出的表达式

$$
m=h(a)x_{1}\cdots x_{n}
$$

称为既约的, 其中的 $n$ 称为该表达式的长度; 零长的既约表达式无非是 $h(a)$ 的形式 $(a\in A)$.

引理 4.8.7 假设融合积中的 $A$ 满足条件 (4.6), 则每个元素都有唯一的既约表法, 两元素相等当且仅当其既约表法相同. 特别地, 此时每个 $\varphi_{i}:M_{i}\to M$ 皆单.

当 $A$ 是群时引理条件自动成立: 考虑 $A$ 透过 $f_{i}$ 在 $M_{i}$ 上的左乘作用, 为每个轨道选取代表元即得 $H_{i}$.

证明 以下思路并不难, 写严谨了则颇费笔墨, 所以我们仅述其概要. 选定一族子集 $(H_{i}\subset M_{i})_{i\in I}$ 满足 (4.6), 定义 $\Sigma$ 为如下形式的序列所成集合

$$
[a;x_{1},\ldots,x_{n}],\quad a\in A,\ n\geq0,\ x_{j}\in H_{i_j},x_{j}\neq1,
$$

其中 $i_{1},\ldots,i_{n}\in I$, 我们还要求相邻的 $i_{j}$ 相异. 定义映射

$$
\Phi:\Sigma\longrightarrow M
$$

$$
[a;x_{1},\ldots,x_{n}]\longmapsto h(a)x_{1}\cdots x_{n}.
$$

它映 $[1]$ (取 $n=0$) 为 1. 先前关于既约表达式的推导蕴涵 $\Phi$ 为满, 以下仅需说明 $\Phi$ 为单.

我们欲借 $\Phi$ 在 $\Sigma$ 中模拟 $M$ 的左乘作用. 先取定 $i\in I$. 定义幺半群作用 $\alpha_{i}:M_{i}\times\Sigma\to\Sigma$ 如下. 任意 $\xi\in M_{i}$ 有唯一写法 $\xi=f_{i}(a'')x$ (此处 $a''\in A,x\in H_{i_j}$);

<!-- page 138 -->

对于 $\sigma=[a;x_{1},\ldots,x_{n}]\in\Sigma$, 仿前段方法定义 $(a',x')$ 使得 $xf_{i}(a)=f_{i}(a')x'$. 置

$$
\alpha_{i}(\xi,\sigma):=\begin{cases}[a''a';x'x_{1},\ldots,x_{n}],&i_{1}=i,\\ [a''a';x',x_{1},\ldots,x_{n}],&i_{1}\neq i.\end{cases}
$$

另定义作用 $\alpha_{A}:A\times\Sigma\to\Sigma$ 使得 $\alpha_{A}(a,[b;\ldots])=[ab;\ldots]$. 视此诸作用为同态族 $M_{i}\to\operatorname{End}(\Sigma)$, $A\to\operatorname{End}(\Sigma)$, 其中 $\operatorname{End}(\Sigma)$ 表所有映射 $\Sigma\to\Sigma$ 所成幺半群.

据融合积的泛性质, 上述诸同态可黏合为 $M\to\operatorname{End}(\Sigma)$, 亦即幺半群的作用 $\alpha:M\times\Sigma\to\Sigma$. 易证

$$
\alpha(\Phi(\sigma),[1])=\sigma,\quad\sigma\in\Sigma.
$$

由此立得 $\Phi$ 是单射.

命题 4.8.8 设 $X$ 为集合. 在定义 4.8.5 中取 $I=X$, $A=\{1\}$, 对每一 $x\in X$ 取 $M_{x}:=\mathbb{Z}$ (加法群); 记其融合积为 $(\mathbf{F}(X),(\iota_{x})_{x\in X})$. 定 $\iota(x)=\iota_{x}(1)$, 则 $(\mathbf{F}(X),\iota)$ 是 $X$ 上的自由群.

证明 由 (4.5) 知 $\mathbf{F}(X)$ 是群. 为验证泛性质, 给定群 $G$ 和映射 $\iota':X\to G$, 我们对每个 $x\in X$ 定义同态

$$
\varphi'_{x}:\mathbb{Z}\longrightarrow G,
$$

$$
a\longmapsto\iota'(x)^{a}.
$$

此族同态满足定义 4.8.5 中的条件, 故存在唯一同态 $\varphi:\mathbf{F}(X)\to G$ 使得

$$
\varphi(\iota_{x}(a))=\varphi'_{x}(a)=\iota'(x)^{a},\quad x\in X,\ a\in\mathbb{Z}.
$$

根据群同态的性质, 上式可以化约到 $a=1$ 的情形, 亦即 $\varphi(\iota(x))=\iota'(x)$, 这正是自由群的泛性质. $\square$

从关于融合积的讨论知 $\mathbf{F}(X)$ 的元素能表成 $\iota_{x}(a)\iota_{y}(b)\cdots$ 的形式, 其中 $x,y,\ldots\in X$ 而 $a,b,\ldots\in\mathbb{Z}$ , 我们简记为 $x^{a}y^{b}\cdots$ 进一步还能拆解为 $a,b,\ldots\in\{\pm1\}$ 的情形, 称 $\mathbf{F}(X)$ 中形如

$$
x_{1}^{\pm1}\cdots x_{n}^{\pm1},\quad x_{1},\ldots,x_{n}\in X,\text{（容许重复）}
$$

的表达式称为字. 相应地可定义既约字的概念. 定义 $g\in\mathbf{F}(X)$ 的长度为这般表达式的最短长度. 易见 $\ell(g)=0\iff g=1$, 而 $\ell(g)=1\iff g\in\iota(X)\sqcup\iota(X)^{-1}$.

融合积的用途不止于此. 考虑以下情形: 在定义 4.8.5 中假设 $A$ 和每个 $M_{i}=G_{i}$ 都是群. 相应的融合积记为 $*_{\frac{i\in I}{A}}G_{i}$. 由 (4.5) 知 $*_{\frac{i\in I}{A}}G_{i}$ 是群. 它带有一族态射 $\iota_{i}:G_{i}\to*_{\frac{i\in I}{A}}G_{i}$.

<!-- page 139 -->

定义 4.8.9 (自由积) 设 $I$ 为集合, $(G_{i})_{i\in I}$ 为一族群, 在融合积的定义中取 $A=\{1\}$, 得到的资料 $(*_{i\in I}G_{i},(\iota_{i})_{i\in I})$ 称为 $(G_{i})_{i\in I}$ 的自由积. 当 $I$ 是有限集 $\{1,\ldots,n\}$ 时也写作 $G_{1}*\cdots*G_{n}$.

其泛性质与定义 4.8.5 类似, 留给读者表述.

紧接着考察交换情形, 我们同样从泛性质出发, 叙述将尽量简省. 以下交换幺半群的二元运算一律用加法表示.

定义 4.8.10 (自由交换幺半群与自由交换群) 设 $X$ 为集合. 若资料 $(M,\iota)$ 满足 (i) $M$ 是交换幺半群, (ii) $\iota:X\to M$ 是映射, (iii) 对任意资料 $(M',\iota')$ 如上, 存在唯一同态 $\varphi:M\to M'$ 使得图表 $X\xrightarrow[\iota']{\iota}M$ 交换. 则称 $(M,\iota)$ 为 $X$ 上的自由交换幺半群. 若在条件中要求 $M,M'$ 为交换群, 就得到自由交换群的概念.

我们将用直和来进行构造.

命题 4.8.11 设 $(M_{i})_{i\in I}$ 为一族交换幺半群, 定义其直和为子幺半群

$$
\bigoplus_{i\in I}M_{i}:=\left\{(m_{i})_{i\in I}\in\prod_{i\in I}M_{i}:\text{除至多有限个 }i\text{ 外, }m_{i}=0\right\}.
$$

则相对于包含态射 $\iota_{j}:M_{j}\to\bigoplus_{i\in I}M_{i}$ (即：嵌入第 $j$ 个位置)，以下泛性质成立：对任意一族交换幺半群同态 $\iota'_{j}:M_{j}\to M'$，下图交换.

![](../images/13412eb458a435de56c32e1b.png)

证明 能且仅能取 $\varphi:(m_{i})_{i\in I}\mapsto\sum_{i\in I}\iota'_{i}(m_{i})$, 后者是有限和.

回到 $X$ 上的自由交换幺半群. 其构造是取 $X$ 份 $\mathbb{Z}_{\geq0}$ 的直和

$$
\mathbb{Z}_{\geq0}^{\oplus X}:=\left\{\text{形式和 }\sum_{x\in X}a_{x}\cdot x:\forall x,a_{x}\in\mathbb{Z}_{\geq0},\text{仅有限项非零}\right\}.
$$

“形式和”意谓 $\sum_{x}a_{x}x$ 其实应看成元素族 $(a_{x})_{x\in X}$; 映射 $\iota:X\to\mathbb{Z}_{\geq0}^{\oplus X}$ 由 $\iota(x)=1\cdot x=:x$ 给出.

若在以上定义中将幺半群 $\mathbb{Z}_{\geq0}$ 换成群 $\mathbb{Z}$，就得到自由交换群 $(\mathbb{Z}^{\oplus X},\iota)$。注意到 $-(\sum_{x}a_{x}x)=\sum_{x}(-a_{x})x$。

命题 4.8.12 任何群 $G$ 都能表成某个自由群的商. 实际上若子集 $X\subset G$ 生成 $G$, 则

<!-- page 140 -->

$X\hookrightarrow G$ 诱导满同态 $p:\mathbf{F}(X)\to G$.

证明 同态 $p$ 映 $\mathbf{F}(X)$ 中的字 $x_{1}^{\pm1}\cdots x_{n}^{\pm1}$ 为 $x_{1}^{\pm1}\cdots x_{n}^{\pm1}\in G$, 故 $\operatorname{im}(p)=\langle X\rangle$.

正规子群 $\ker(p)\lhd\mathbf{F}(X)$ 的元素可以视为生成元 $X$ 在 $G$ 中满足的关系，我们欲以一组生成元描述之。确切地说，对任意群 $\mathcal{G}$ 及其子集 $Y$，定义 $\langle Y\rangle_{\mathrm{nor}}$ 为 $\mathcal{G}$ 中包含 $Y$ 的最小正规子群，它作为子群由 $\{gyg^{-1}:y\in Y,g\in G\}$ 生成。我们希望取 $Y\subset\mathbf{F}(X)$ 使得 $\langle Y\rangle_{\mathrm{nor}}=\ker(p)$，这就引向了以下概念。

定义 4.8.13 (群展示) 群 $G$ 的展示意指一个集合 $X$, 子集 $Y\subset\mathbf{F}(X)$ 连同一个同构

$$
\mathbf{F}(X)/\langle Y\rangle_{\text{nor}}\overset{\sim}{\to}G;
$$

当 $X$ 可取为有限集时称 $G$ 有限生成, 当 $X,Y$ 俱有限时称 $G$ 具备有限展示.

一句话，展示 = 生成元 + 关系。习惯将有限展示写成

$$
G=\langle x_{1},\ldots,x_{n}|w_{1}=1,\ldots,w_{m}=1\rangle
$$

的形式. 其中 $X=\{x_{1},\ldots,x_{n}\}$ 而 $\ker[\mathbf{F}(X)\to G]=\langle w_{1},\ldots,w_{n}\rangle_{\mathrm{nor}}$.

例 4.8.14 对于 $n\in\mathbb{Z}_{\geq1}$, 例 4.3.5 的二面体群 $D_{2n}$ 有如下展示

$$
D_{2n}=\langle a,b|a^{n}=1,b^{2}=1,b^{-1}ab=a^{-1}\rangle.
$$

参照例 4.3.5 的符号, 生成元 $a$ 对应于 $\mathbb{Z}/n\mathbb{Z}$ 的生成元 $1+n\mathbb{Z}$, 而 $b$ 对应于 $\tau\in\mathbb{Z}/2\mathbb{Z}$. 我们还可以使用生成元 $\sigma:=ab$, $\tau:=b$ 给出另一套展示

$$
D_{2n}\simeq\langle\sigma,\tau|\sigma^{2}=1,\tau^{2}=1,(\sigma\tau)^{n}=1\rangle.
$$

例 4.8.15 R. Gurannick 和 G. Malle 证明了一切非交换有限单群都可以用两个相互共轭的元素生成, 见 [16, Corollary 8.3]; 当然, 其间的关系可以极复杂. 证明技术是曲折的, 依赖于有限单群的分类和较深入的群表示论.

莫忘我们的初衷是探索 $G$ 的结构．对给定的有限展示，M. Dehn [9] 提出了以下问题.

▷ 字问题 如何判断给定的字 $w\in\mathbf{F}(X)$ 是否属于 $\langle Y\rangle_{\mathrm{nor}}$?

▷ 共轭问题 如何判断两字 $w,w^{\prime}\in\mathbf{F}(X)$ 在 $G$ 中的像是否共轭？

▷ 同构问题 如何判断两个有限展示是否给出同构的群？

<!-- page 141 -->

三个问题在算法上都是不可判定的, 但对于特定的某类群 (例如辫群 $\mathcal{B}_{n}$) 则存在算法. 这类问题属于组合群论, 本书不拟细说. 读者在定理 4.9.9 的证明中当可领略其复杂性. 关于可判定性或曰可计算性的研究属于数理逻辑的一支, 称为递归论.

定理 4.8.16 (Nielsen–Schreier) 自由群的子群也是自由群.

证明 我们采取拓扑论证. 考虑自由群 $\mathbf{F}(X)$; 论证中读者可假设 $X$ 有限, 以利直观. 设 $(B_{X},\star)$ 是由 $X$ 份 $\mathbb{S}^{1}$ 粘在一点得到的带基点拓扑空间, 例如当 $|X|=4$ 时:

![](../images/fba5a7facbc5926d4a89bc41.png)

我们断言存在群同构 $\mathbf{F}(X)\stackrel{\sim}{\to}\pi_{1}(B_{X},\star)$，它将 $x\in X$ 映至 $B_{X}$ 中从 $\star$ 出发，沿第 $x$ 份 $\mathbb{S}^{1}$ 顺向绕一圈的道路. 当 $|X|=1$ 时这无非是习见的同构 $\pi_{1}(\mathbb{S}^{1},\star)\stackrel{\sim}{\to}\mathbb{Z}$ [50，第四章 §3.1]. 一般情形则从 van Kampen 定理导出，其有限版本可见 [50，附录 B].

回顾图的概念. 一个图 $\Gamma=(V,E,s,t)$ 是由顶点集 $V$ 和边集 $E$ 组成的, 边有头尾两端, 由一对映射 $s,t:E\to V$ 给出. 从 $\Gamma$ 可以构造其几何实现 $|\Gamma|$ : 说穿了, 这无非是对每个边具体地取一份区间 [0,1], 并沿顶点黏合成 $|\Gamma|$. 以下等同 $\Gamma$ 与 $|\Gamma|$ , 所论的图因之是无向的. 先前定义的 $B_{X}$ 就是仅有一个顶点的图. 图论的一个基本结果断言当 $\Gamma$ 连通时, 必存在极大子树 $T$: 它是 $\Gamma$ 的子图, 包含 $\Gamma$ 的每个顶点并且不含回路. 直观地看, 我们可以在 $\Gamma$ 中让树 $T$ 连续地收缩到某顶点 $\star$ (这称为形变收缩, 见 [50, 第四章 §4.3]); 譬如在下图中缩掉粗线标出的极大子树, 就得到之前的四叶幸运草.

![](../images/570cc1b4987a3c3117704b6b.png)

一般情形下, 因 $T$ 含所有顶点, 商空间 $\Gamma/T$ 将同胚于某个 $B_{Y}$. 故

$\pi_{1}(\Gamma,\star)\to\pi_{1}(\Gamma/T,\star)\simeq\pi_{1}(B_{Y},\star)$ 是自由群.

取定集合 $X$，复叠空间的理论 [50，第五章 §4] 告诉我们对 $\mathbf{F}(X)\simeq\pi_{1}(B_{X},\star)$ 的任意子群 $H$，皆存在复叠空间 $\widetilde{B_{X}}\to B_{X}$ 使得 $H$ 是单同态 $\pi_{1}\left(\widetilde{B_{X}},\star\right)\to\pi_{1}(B_{X},\star)$ 的像。至此，我们只消证明 $\pi_{1}\left(\widetilde{B_{X}},\star\right)$ 自由；断言归结为以下性质：

图的复叠空间仍为图.

这是复叠空间的道路提升性质的直接推论.

<!-- page 142 -->

# 4.9 对称群

对集合 $X$, 其对称群 $\mathfrak{S}_{X}$ 是全体双射 $X\xrightarrow{1:1}X$ 对映射合成所构成的群, 它自然地左作用于 $X$ 上, 其中元素也称为置换. 本节仅关心 $n:=|X|$ 有限的情形, 此时 $|\mathfrak{S}_{X}|=n!$. 习惯上经常将 $X$ 的元素等同于 $\{1,\ldots,n\}$ 并记 $\mathfrak{S}_{n}:=\mathfrak{S}_{\{1,\ldots,n\}}$.

对集合 $X,Y$ 存在自然的群嵌入 $\mathfrak{S}_{X}\times\mathfrak{S}_{Y}\hookrightarrow\mathfrak{S}_{X\sqcup Y}$，或记作 $\mathfrak{S}_{n}\times\mathfrak{S}_{m}\hookrightarrow\mathfrak{S}_{n+m}$。这里 $\mathfrak{S}_{X}$ 和 $\mathfrak{S}_{Y}$ 在 $\mathfrak{S}_{X\sqcup Y}$ 中之所以对乘法交换，是因为它们所挪动的元素“不交”。这自然地导向下述定义。

定义 4.9.1 设 $a_{1},\ldots,a_{m}$ 是 $X$ 中相异的元素. 对称群 $\mathfrak{S}_{X}$ 中的 $m$-循环 (又称轮换) $(a_{1}\cdots a_{m})$ 是下述映射 $\sigma:X\to X$

$$
\sigma(a_{i})=a_{i+1},\quad i\in\mathbb{Z}/m\mathbb{Z},
$$

$$
\sigma(x)=x,\quad x\notin\{a_{1},\ldots,a_{m}\},
$$

在此将下标 $\{1,\ldots,m\}$ 方便地视为 $\mathbb{Z}/m\mathbb{Z}$ 中元素，即模 $m$ 的同余类。称 $m$ 为该循环的长度；2-循环 $(ab)$ 又称对换。我们称 $\mathfrak{S}_{X}$ 中两个循环 $(a_{1}\cdots a_{m})$，$(b_{1}\cdots b_{k})$ 不交，如果 $\{a_{1},\ldots,a_{m}\}\cap\{b_{1},\ldots,b_{k}\}=\varnothing$。

由先前讨论可知不交的循环对乘法相交换. 同样显然的是 $\text{ord}((a_{1}\cdots a_{m}))=m$.

命题 4.9.2 (循环分解) 每个 $\sigma\in\mathfrak{S}_{X}$ 都能表成不交的循环之积

$$
\sigma=(a_{1}a_{2}\cdots)(b_{1}b_{2}\cdots)\cdots
$$

其中的循环 $(a_{1}\cdots)$, $(b_{1}\cdots)$ 在至多差一个顺序的意义下唯一. 由于 1-循环是单位元, 乘积中可以省去.

证明 这无非是 $X$ 在 $\sigma$ 生成的有限循环群 $\langle\sigma\rangle$ 下的轨道分解 (引理 4.4.7), 每个循环对应到一个轨道, 描述了 $\sigma$ 在该轨道上的作用. $\square$

我们称循环分解中出现的循环长度 $n_{1},n_{2},\ldots$ (包括长度为一的循环) 为 $\sigma$ 的循环型, 计重数不计顺序. 为了得到唯一性, 不妨排成 $n_{1}\geq n_{2}\geq\cdots$, 循环型因之对应于整数 $n:=|X|$ 的分拆: $n=n_{1}+n_{2}+\cdots$. 上面对阶数的讨论蕴涵 $\sigma$ 的阶数等于 $n_{1},n_{2},\ldots$ 的最小公倍数.

据此，共轭作用在对称群情形下有干净的陈述.

引理 4.9.3 设 $\tau=(a_{1}a_{2}\cdots)(b_{1}\cdots)\cdots$ 为上述的循环分解, $\tau\in\mathfrak{S}_{X}$, 则

$$
\sigma\tau\sigma^{-1}=(\sigma(a_{1})\sigma(a_{2})\cdots)(\sigma(b_{1})\cdots)\cdots.
$$

<!-- page 143 -->

作为推论, 元素 $\tau$ 的共轭类由其循环型确定; $\mathfrak{S}_{X}$ 中的共轭类一一对应于循环型 $n_{1}\geq n_{2}\geq\cdots$, 后者又一一对应于整数 $n=|X|$ 的分拆.

证明 易见 $\sigma\tau\sigma^{-1}$ 将 $\sigma(a_{i})$ 映至 $\sigma(a_{i+1})$, 将 $\sigma(b_{j})$ 映至 $\sigma(b_{j+1})$, 依此类推. 由于 $\sigma$ 是双射, 由此唯一确定了 $\sigma\tau\sigma^{-1}$ 的循环分解. 适当选取 $\sigma$ 即可使 $\sigma\tau\sigma^{-1}$ 成为任意与 $\tau$ 有同样循环型的元素, 证毕. $\square$

下面我们改采符号 $\mathfrak{S}_{n}$.

引理 4.9.4 群 $\mathfrak{S}_{n}$ 由对换 $\tau_{i}=(i\quad i+1)$ 生成, 这里 $1\leq i<n$.

证明 将给定的置换 $\sigma$ 视同数列 $\sigma(1),\ldots,\sigma(n)$，则表 $\sigma$ 为诸 $\tau_{i}$ 的积相当于借由反复交换数列中的相邻项，将 $\sigma(1),\ldots,\sigma(n)$ 逐步化成 $1,\ldots,n$；这当然是可行的。严格论证留给有闲情逸致的读者。 $\square$

引理 4.9.5 存在唯一的群同态 $\mathrm{sgn}:\mathfrak{S}_{n}\to\{\pm1\}$ 使得 $\mathrm{sgn}((a_{1}\cdots a_{m}))=(-1)^{m+1}$.

证明 群 $\mathfrak{S}_{n}$ 在函数集 $\{f:\mathbb{Z}^{n}\to\mathbb{Z}\}$ 上有自然的左作用

$$
(\sigma f)(x_{1},\ldots,x_{n})=f(x_{\sigma^{-1}(1)},\ldots,x_{\sigma^{-1}(n)}),
$$

此作用对函数的逐点加法显然为线性: $\sigma(f\pm g)=\sigma f\pm\sigma g$, 其中 $k\in\mathbb{Z}$. 今考虑函数

$$
\Delta(x_{1},\ldots,x_{n})=\prod_{1\leq i<j\leq n}(x_{j}-x_{i}).
$$

对于 $\sigma\in\mathfrak{S}_{n}$, 显见存在 $\operatorname{sgn}(\sigma)=\pm1$ 使得 $\sigma\Delta=\operatorname{sgn}(\sigma)\Delta$. 因为 $\Delta$ 不恒为零 (代入 $x_{i}=i$ 可知), $\operatorname{sgn}(\sigma)$ 是唯一确定的, 因而 $\operatorname{sgn}:\mathfrak{S}_{n}\to\{\pm1\}$ 是群同态. 容易验证对每个 $1\leq i<n$ 皆有 $\tau_{i}\Delta=-\Delta$. 对换之间两两共轭, 故对所有对换 $\tau\in\mathfrak{S}_{n}$ 皆有 $\operatorname{sgn}(\tau)=-1$. 由

$$
(a_{1}\cdots a_{m})=(a_{1}a_{m})(a_{1}\cdots a_{m-1})=\cdots=(a_{1}a_{m})(a_{1}a_{m-1})\cdots(a_{1}a_{2})
$$

可见 $\text{sgn}((a_{1}\cdots a_{m}))=(-1)^{m+1}$. 唯一性导自命题 4.9.2.

定义 4.9.6 (交错群) 定义交错群 $\mathfrak{A}_{n}$ 为 $\ker[\mathfrak{S}_{n}\xrightarrow{\mathrm{sgn}}\{\pm1\}]$, 它是 $\mathfrak{S}_{n}$ 的正规子群.

落在 $\mathfrak{A}_{n}$ 中的置换称为偶置换, 否则称为奇置换. 当 $n>1$ 时 $(\mathfrak{S}_{n}:\mathfrak{A}_{n})=|\{\pm1\}|=2$. 当 $n\geq4$ 时 $\mathfrak{A}_{n}$ 非交换, 例如: (123)(124)=(13)(24) 而 (124)(123)=(14)(23).

我们需要以下简单的性质:

◇ 群 $\mathfrak{S}_{n}$ 的导出子群 (见 §4.7) $\mathcal{D}^{1}\mathfrak{S}_{n}$ 等于 $\mathfrak{A}_{n}$. 当 $n=1$ 时此为显然. 以下解释 $n\geq2$ 情形: $\mathfrak{S}_{n}$ 由对换生成, 每个对换都共轭于 $(1\ 2)$, 故交换商 $\mathfrak{S}_{n}/\mathcal{D}^{1}\mathfrak{S}_{n}$ 由

<!-- page 144 -->

(1 2) 的像生成, 这是二阶元. 另一方面引理 4.7.3 给出满同态

$$
\mathfrak{S}_{n}/\mathcal{D}^{1}\mathfrak{S}_{n}\overset{\text{商同态}}{\to}\mathfrak{S}_{n}/\mathfrak{A}_{n}\simeq\{\pm1\}.
$$

比较阶数可见以上同态实为同构, 亦即 $\mathscr{D}^{1}\mathfrak{S}_{n}=\mathfrak{A}_{n}$.

◇ 所有 $\mathfrak{S}_{n}$ 中长度为奇数的循环皆包含于 $\mathfrak{A}_{n}$.

◇ 当 $n\geq3$ 时, $\mathfrak{A}_{n}$ 由 3-循环 (形如 $(ijk)$) 生成. 这是由于任意 $\sigma\in\mathfrak{A}_{n}$ 可以表成对换的积, $\mathrm{sgn}(\sigma)=1$ 确保乘积有偶数个项. 运用以下观察

$$
(ij)(kl)=\begin{cases}1,&\{i,j\}=\{k,l\},\\3\text{-循环},&\{i,j\}\cap\{k,l\}\text{恰有一元素},\\ (ijk)(jkl),&\{i,j\}\cap\{k,l\}=\varnothing\end{cases}
$$

可将乘积改写为 3-循环的积.

◇ 当 $n\geq5$ 时，任两个 3-循环 $(ijk),(i'j'k')$ 在 $\mathfrak{A}_{n}$ 中共轭. 首先留意到引理 4.9.3 蕴涵存在 $\sigma\in\mathfrak{S}_{n}$ 使得 $\sigma(ijk)\sigma^{-1}=(i'j'k')$. 若 $\sigma\in\mathfrak{A}_{n}$ 则收工，否则取相异元 $l,m\in\{1,\ldots,n\}\setminus\{i,j,k\}$ 并置 $\sigma':=\sigma\cdot(lm)\in\mathfrak{A}_{n}$; 对之仍有 $\sigma'(ijk)(\sigma')^{-1}=(i'j'k')$.

以下记任意置换 $\sigma$ 的不动点集为 $\text{Fix}(\sigma):=\{i:\sigma(i)=i\}$.

定理 4.9.7 (É. Galois) 当 $n\geq5$ 时 $\mathfrak{A}_{n}$ 是单群.

证明 设 $H\triangleleft\mathfrak{A}_{n}$, $H\neq\{1\}$. 从以上性质可知找出一个 3-循环 $\sigma\in H$ 即足. 兹断言取 $\sigma\in H\searrow\{1\}$ 使得 $|\mathrm{Fix}(\sigma)|$ 极大便是.

如果 $\sigma$ 的循环分解中只有对换, 那么分解中至少含两项如 $(ij)(kl)$, 其中 $\{i,j\}\cap\{k,l\}=\varnothing$. 由于 $n\geq5$, 可取 $r\notin\{i,j,k,l\}$ 并定义

$$
\tau:=(klr),\quad\sigma':=[\tau,\sigma]=\tau\sigma\tau^{-1}\sigma^{-1}\in H\quad(\because H\lhd\mathfrak{A}_{n}).\tag{4.7}
$$

可直接验证 $i,j\in\operatorname{Fix}(\sigma')\smallsetminus\operatorname{Fix}(\sigma)$, $\sigma'(k)=r\neq k$, 以及

$$
\text{Fix}(\sigma)\setminus\{r\}=\text{Fix}(\sigma)\setminus\{k,l,r\}=\text{Fix}(\sigma)\cap\text{Fix}(\tau)\subset\text{Fix}(\sigma').
$$

综之 $|\text{Fix}(\sigma')|>|\text{Fix}(\sigma)|$, 矛盾.

设 $\sigma$ 的循环分解中包含长度 $>2$ 的项 $(ijk\cdots)$. 假若 $\sigma=(ijk)$ 则是所求的 3-循环; 否则因为 $\sigma$ 不可能是 4-循环, $\sigma$ 除了 $i,j,k$ 之外还挪动至少两个相异元 $r,l$. 依然以

<!-- page 145 -->

(4.7) 式定义 $\sigma'\in H$. 可以验证 $j\in\operatorname{Fix}(\sigma')$, $\sigma'(k)=l\neq k$ 和

$$
\text{Fix}(\sigma)=\text{Fix}(\sigma)\setminus\{k,l,r\}=\text{Fix}(\sigma)\cap\text{Fix}(\tau)\subset\text{Fix}(\sigma').
$$

仍得到矛盾 $|\text{Fix}(\sigma')|>|\text{Fix}(\sigma)|$. 明所欲证.

当 $n\geq5$ 时 $\mathfrak{A}_{n}$ 是非交换单群, 因此它必然等于自身的导出子群 $\mathscr{D}^{1}\mathfrak{A}_{n}$. 下述推论是证明五次以上方程无根式解 (定理 9.7.5) 的群论钥匙.

推论 4.9.8 当 $n\geq5$ 时, 对所有 $i\geq1$ 都有 $\mathcal{D}^{i}\mathfrak{S}_{n}=\mathfrak{A}_{n}$; 作为推论, 当 $n\geq5$ 时 $\mathfrak{S}_{n}$ 不可解.

证明 已知 $\mathcal{D}^{1}\mathfrak{S}_{n}=\mathfrak{A}_{n}$. 配合前述讨论, 当 $n\geq5$ 时, 对所有 $i\geq1$ 皆有 $\mathcal{D}^{i}\mathfrak{S}_{n}=\mathcal{D}^{i-1}\mathfrak{A}_{n}=\mathfrak{A}_{n}$. 关于不可解性的断言请见引理 4.7.4. $\square$

读者可以动手验证 $\mathcal{D}^{1}\mathfrak{A}_{4}=\{\text{id},(12)(34),(13)(24),(14)(23)\}$，同构于 $(\mathbb{Z}/2\mathbb{Z})^{2}$. 因此 $n<5$ 时 $\mathfrak{S}_{n}$ 确实可解.

我们接着考察 $\mathfrak{S}_{n}$ 的展示. 为此不妨一并考虑例 3.3.8 提到的辫群 $\mathcal{B}_{n}$. 简要摘录之前的构造如下: 形象地看, $\mathcal{B}_{n}$ 是由所有 $n$ 条线编成的辫子为元素的群, 辫子在空间 $\mathbb{R}^{3}$ 中连续的形变下 (不动端点, 不割断线) 视为等价. 辫子可以图解为诸如 $(n=2,3)$

![](../images/ddf289fb71328cfd62fcb20c.png)

的形式. 辫群中的乘法是将辫子从上而下地接合, 如

![](../images/a2cac43ba3be4cf6bed87bd2.png)

结合律一望可知, $\mathcal{B}_{n}$ 的幺元是 $n$ 条平行线 $|\cdots|$. 辫子的图表对水平轴作镜射给出其逆, 何以故? 请端详上图.

两组辫子的“横向并列”导出群同态 $\mathcal{B}_{n}\times\mathcal{B}_{m}\to\mathcal{B}_{n+m}$.

显然 $\mathcal{B}_{1}=\{1\}$. 以下假设 $n\geq2$. 对 $1\leq i<n$, 定义元素 $\sigma_{i}\in\mathcal{B}_{n}$ 使得其中第 $i$, $i+1$ 条线的缠绕模式为

![](../images/ad1b78ea92945d6eba90f262.png)

<!-- page 146 -->

其余诸线则不相缠绕. 容易看出当 $|i-j|>1$ 时, $\sigma_{i}$, $\sigma_{j}$ 影响的线不交故 $\sigma_{i}\sigma_{j}=\sigma_{j}\sigma_{i}$;
另一方面, “杨-Baxter 方程”

![](../images/a3d362ffb6a29428266e92f5.png)

表明 $\sigma_{i}\sigma_{i+1}\sigma_{i}=\sigma_{i+1}\sigma_{i}\sigma_{i+1}$ 对 $1\leq i<n-1$ 恒成立. 请读者试着直观地理解 (a) 元素 $\sigma_{1},\ldots,\sigma_{n-1}$ 生成 $\mathcal{B}_{n}$, (b) 关系式 $|i-j|>1\Longrightarrow\sigma_{i}\sigma_{j}=\sigma_{j}\sigma_{i}$ 和 $\sigma_{i}\sigma_{i+1}\sigma_{i}=\sigma_{i+1}\sigma_{i}\sigma_{i+1}$ 完全描述了 $\mathcal{B}_{n}$ 的结构. 更精简的说法是借助群的展示

$$
\left\langle\sigma_{1},\ldots,\sigma_{n-1}\middle|\begin{array}{l l}\sigma_{i}\sigma_{j}=\sigma_{j}\sigma_{i},&|i-j|>1\\\sigma_{i}\sigma_{i+1}\sigma_{i}=\sigma_{i+1}\sigma_{i}\sigma_{i+1},&1\leq i<n-1\end{array}\right\rangle\to\mathcal{B}_{n}.\tag{4.8}
$$

这个展示既可以从 $\mathcal{B}_{n}$ 的拓扑诠释推导, 亦可直接当作辫群的组合学定义. 留意到 $\mathcal{B}_{2}\simeq\mathbb{Z}$, 当 $n\geq3$ 时 $\mathcal{B}_{n}$ 是无穷非交换群.

现在我们来联系 $\mathcal{B}_{n}$ 与 $\mathfrak{S}_{n}$. 对每条辫子 $x\in\mathcal{B}_{n}$, 定义相应的 $\sigma\in\mathfrak{S}_{n}$ 使得辫图从底端 $i$ 走到顶端 $\sigma(i)$ 如下

![](../images/3d334a0c9b2e4d0a5c7b72bd.png)

易见这给出群同态 $\mathcal{B}_{n}\to\mathfrak{S}_{n}$, 它使图表

![](../images/780b0ea2f063956637a307f2.png)

交换, 并将 $\sigma_{i}\in\mathcal{B}_{n}$ 映到对换

$$
\tau_{i}:=(i\quad i+1)\in\mathfrak{S}_{n},\quad1\leq i<n.
$$

引理 4.9.4 断言它们生成 $\mathfrak{S}_{n}$. 如改从 $\mathcal{B}_{n}$ 的展示 (4.8) 切入, 我们可以先在 $\mathfrak{S}_{n}$ 中验证

关系式

<!-- page 147 -->

$$
|i-j|\geq1\implies\tau_{i}\tau_{j}=\tau_{j}\tau_{i},
$$

$$
\tau_{i}^{2}=1,\quad1\leq i<n,
$$

$$
\tau_{i}\tau_{i+1}\tau_{i}=\tau_{i+1}\tau_{i}\tau_{i+1}=(i\quad i+2),\quad1\leq i<n-1.
$$

所以 $\sigma_{i}\mapsto\tau_{i}$ 确定了同态 $\mathcal{B}_{n}\to\mathfrak{S}_{n}$. 这就引出一个显然的问题: 这些关系式是否给出 $\mathfrak{S}_{n}$ 的展示?

为避免歧义，另立符号 $\tilde{\tau}_{i}$ 代入以上三族关系式，联立后能够化作等价形式

$$
\tilde{\tau}_{i}^{2}=1,\quad1\leq i<n
$$

$$
|i-j|\geq1\implies(\tilde{\tau}_{i}\tilde{\tau}_{j})^{2}=1,\tag{4.9}
$$

$$
(\tilde{\tau}_{i}\tilde{\tau}_{i+1})^{3}=1,\quad1\leq i<n-1.
$$

定义 $\mathfrak{S}'_{n}:=\langle\tilde{\tau}_{1},\ldots,\tilde{\tau}_{n}|$ 满足于 (4.9) $\rangle$，另外约定 $\mathfrak{S}'_{n}:=\{1\}$. 因之有群同态 $\mathcal{B}_{n}\to\mathfrak{S}'_{n}\twoheadrightarrow\mathfrak{S}_{n}$，满足 $\sigma_{i}\mapsto\tilde{\tau}_{i}\mapsto\tau_{i}$. 从 $\mathcal{B}_{n}$ 过渡到 $\mathfrak{S}'_{n}$ 相当于忽视缠绕 $\overbrace{\cup}$.

![](../images/b503e03fe1101420f18b6b07.png)

定理 4.9.9 映射 $\mathfrak{S}_{n}'\to\mathfrak{S}_{n}$ 是同构, 换言之 (4.9) 确实给出 $\mathfrak{S}_{n}$ 的展示.

证明 既然 $\mathfrak{S}_{n}'\to\mathfrak{S}_{n}$ 是满同态, 只要递归地证明 $|\mathfrak{S}_{n}'|\leq n!$ 即可. 因 $n=1,2$ 的情形是平凡的, 以下设 $n>2$. 展示 (4.9) 给出自然同态 $\mathfrak{S}_{n-1}'\to\mathfrak{S}_{n}'$. 我们暂不知这是否为单射, 但总能让 $\mathfrak{S}_{n-1}'$ 以右乘作用在 $\mathfrak{S}_{n}'$ 上并考察其轨道. 今断言

$$
\mathfrak{S}'_{n}=1\cdot\mathfrak{S}'_{n-1}\cup\tilde{\tau}_{n-1}\mathfrak{S}'_{n-1}\cup\cdots\cup(\tilde{\tau}_{1}\cdots\tilde{\tau}_{n-1}\mathfrak{S}'_{n-1}),
$$

若此式成立, 立得 $\mathfrak{S}'_{n}\leq n|\mathfrak{S}'_{n-1}|\leq n(n-1)!=n!$.

仅须证明等式右侧在每个 $\tilde{\tau}_{i}$ 的左乘下保持封闭. 考虑 $\tilde{\tau}_{i}(\tilde{\tau}_{j}\cdots\tilde{\tau}_{n-1})\mathfrak{S}'_{n-1}$: 当 $i=j-1$ 或 $i=j$ 时显然有封闭性 $(\tilde{\tau}_{j}^{2}=1)$; 当 $i<j-1$ 时用 (4.9) 可将 $\tilde{\tau}_{i}$ 朝右吸收到 $\mathfrak{S}'_{n-1}$, 依然封闭. 故以下假设 $i>j$. 我们利用 (4.9) 的第二式将 $\tilde{\tau}_{i}$ 右移 (为强调故变化字体), 直到

$$
\cdots\tilde{\tau}_{i-2}\tilde{\tau}_{i}\tilde{\tau}_{i-1}\tilde{\tau}_{i}\tilde{\tau}_{i+1}\cdots\mathfrak{S}'_{n-1}.
$$

接着应用 (4.9) 的第三式 (或它在 (4.8) 中的形式) 化之为

$$
\cdots\tilde{\tau}_{i-2}\tilde{\tau}_{i-1}\tilde{\tau}_{i}\tilde{\tau}_{i-1}\tilde{\tau}_{i+1}\cdots\mathfrak{S}'_{n-1}.
$$

上式标出的 $\tilde{\tau}_{i-1}$ 可一路右移直到并入 $\mathfrak{S}'_{n-1}$, 故所求的左乘封闭性成立.

展示 (4.9) 表明对称群属于一类称为 Coxeter 群的构造, 它们带有形如 $W=$

<!-- page 148 -->

$\langle S|(st)^{m(s,t)}=1,s,t\in S\rangle$的展示, 其中

◇$S$ 是有限集,

$\diamond m:S\times S\to\mathbb{Z}_{\geq1}\sqcup\{\infty\}$ (取 $\infty$ 意谓无关系),

◇ $\forall s,t\in S$, $m(s,t)=m(t,s)$,

$\diamond s=t\iff m(s,t)=1.$

例 4.8.14 表明二面体群 $D_{2n}$ 也具有这种展示. Coxeter 群是研究 Lie 群, Lie 代数和相关表示理论的必备工具.

# 4.10 群的极限和完备化

基于 §4.8 的构造和例 2.8.7, 群范畴 Grp 和其子范畴 Ab 中可以定义极限 $\underrightarrow{\lim}$ 和 $\underleftarrow{\lim}$. 构造方法已在例 2.8.7 大致说明. 本节将深入探讨 $\underrightarrow{\lim}$ 的情形.

对于小范畴 $I$, 给定函子 $\beta:I^{\mathrm{op}}\to\mathsf{Grp}$ 相当于给定一族群 $\{G_{i}:=\beta(i):i\in\mathrm{Ob}(I)\}$, 并对每个箭头 $s:i\to j$ 指定群同态 $\beta(s):G_{j}\to G_{i}$, 使得

◇ $\beta(\mathrm{id}:i\to i)=\mathrm{id}_{G_i}$,

◇ 合成箭头 $i\to j\to k$ 给出合成同态 $G_{k}\to G_{j}\to G_{i}$.

例 2.8.7 已将 $\varprojlim_{i}G_{i}:=\varprojlim\beta$ 的存在性归结为积和等化子的存在性. 铺开定理 2.8.3 证明中的构造, 便得到明白的表法

$$
\varprojlim_{i}G_{i}:=\left\{(x_{i})_{i\in I}\in\prod_{i\in I}G_{i}:\forall s:i\to j,\beta(s)(x_{j})=x_{i}\right\}.
$$

显然 $\varprojlim_{i}G_{i}$ 构成直积 $\prod_{i\in I}G_{i}$ 的子群. 同时我们也得到自明的投影同态 $p_{j}:\varprojlim_{i}G_{i}\to G_{j}$.

以下将假设 $I$ 实由偏序集 $(I,\leq)$ 给出 (参看例 2.1.5); 并且 $(I,\leq)$ 是滤过的, 即任意两元素都有共同上界 (定义 1.2.3). 滤过偏序是滤过范畴的一个特例, 请见定义 2.7.6.
首先回顾一些点集拓扑学的定义, 详见 [63, 第一章].

定义 4.10.1 一个拓扑群 $G$ 意指群 $G$ 上带有拓扑结构, 使得乘法 $m:G\times G\to G$ 与取逆运算 $i:G\to G$ 皆为连续映射.

典型例子是加法群 $(\mathbb{R}^{n},+)$. 作为推论, 任意 $g\in G$ 的左乘或右乘作用都给出同胚 $G\to G$, 取逆亦同. 基于此, 群的拓扑完全由幺元 1 的邻域基反映, 因为总能以左右乘法将基平移到 $G$ 的每一点, 而且 1 的一组邻域基各个取逆后仍是邻域基. 反过来, 给定群 $G$ 的一族子集 $\{H_{i}\ni1\}_{i\in I}$, 能否靠左右平移赋予 $G$ 拓扑群结构, 并使该子集给出 1 处的开邻域基? 以下情形对我们已经足够了: 假定 $(I,\leq)$ 是滤过偏序集, $i\leq j\implies H_{j}\subset H_{i}$ 而且 $\forall iH_{i}\lhd G$, 那么这样的拓扑总是存在: 事实上

子集 $E\subset G$ 为开 $\iff\forall x\in E,\exists i\in I,xH_{i}=H_{i}x\subset E.$

<!-- page 149 -->

易见这的确使 G 成拓扑群, 验证留作简单习题. 进一步, 拓扑的分离性公理也简化了.

引理 4.10.2 设 G 为拓扑群, 则

$$
G:\text{Hausdorff}\iff\{1\}\subset G\text{为闭子集}\iff\bigcap_{U\ni1:\text{开邻域}}U=\{1\}.\tag{4.10}
$$

此外, 任何 $x\in G$ 都有一组由闭邻域构成的邻域基.

证明 先处理第一条. 对每个 $x\in G$ 置 $\mathfrak{N}_{x}:=\{x$ 的所有邻域\}. 先前关于邻域基的讨论给出 $\mathfrak{N}_{x}=x\mathfrak{N}_{1}=x\mathfrak{N}_{1}^{-1}$ (意谓对每个邻域都用 $x$ 平移或取逆), 从而

$$
\begin{aligned}x\in\overline{\{1\}}&\iff1\in\bigcap_{V\in\mathfrak{N}_x}V=\bigcap_{U\in\mathfrak{N}_1}xU^{-1}\\&\iff x^{-1}\in\bigcap_{U\in\mathfrak{N}_1}U^{-1}\iff x\in\bigcap_{U\in\mathfrak{N}_1}U.\end{aligned}
$$

换言之 $\overline{\{1\}}=\bigcap_{U\in\mathfrak{N}_1}U$. 由之立见第二个 $\iff$. 对第一个 $\iff$ 仅 $\Leftarrow$ 方向非平凡: 定义连续函数 $\nu:G\times G\to G$ 映 $(x,y)$ 为 $xy^{-1}$, 那么 $G$ 是 Hausdorff 空间等价于对角子集 $\Delta_{G}\subset G\times G$ 为闭, 但 $\Delta_{G}=\nu^{-1}(1)$ 而 $\{1\}\subset G$ 为闭.

第二条即刻化约到 $x=1$ 的情形; 由于群运算的连续性, 对任何开邻域 $V\ni1$ 皆存在开集 $U\ni1$ 使得 $U^{-1}U\subset V$, 只须观察到闭包 $\bar{U}$ 包含于 $U^{-1}\cdot U$: 这是因为 $g\in\bar{U}$ 蕴涵 $Ug\cap U\neq\varnothing$. $\square$

引理 4.10.3 设拓扑群 $G$ 的子群 $H$ 是 $1$ 的邻域, 则 $H$ 既开又闭, 而且 $G$ 紧蕴涵 $(G:H)$ 有限.

证明 取开集 $U$ 使得 $1\in U\subset H$, 因此 $H=\bigcup_{x\in H}Ux$ 为开. 取 $G/H$ 在 $G$ 中的一族代表元 $\Xi$, 则陪集分解 (引理 4.1.12) 给出 $G$ 的开覆盖 $G=\bigsqcup_{x\in\Xi}xH$. 于是 $H=G\smallsetminus\bigsqcup_{\substack{x\in\Xi\\xH\neq H}}xH$ 为闭, 而且当 $G$ 紧时 $\Xi$ 有限. $\square$

回到 $\varprojlim_{i}G_{i}$. 今假设每个 $G_{i}$ 皆是拓扑群, 且对每个 $i\leq j$ 同态 $G_{j}\to G_{i}$ 皆连续. 我们赋 $\prod_{i\in I}G_{i}$ 予积拓扑 (见 $[57,\S3.3]$), 其子群 $\varprojlim_{i}G_{i}$ 遂继承了自然的拓扑群结构.

引理 4.10.4 拓扑群 $\varprojlim_{i}G_{i}$ 在 1 处有一组形如

$$
\mathcal{U}_{I_0}=\bigcap_{i\in I_0}p_{i}^{-1}(U_{i}),\quad I_{0}\subset I:\text{ 有限子集 },\quad U_{i}\ni1:\text{ 开子集 }
$$

的邻域基. 若每个 $G_{i}$ 都是 Hausdorff 空间, 则 $\varprojlim_{i}G_{i}$ 亦然; 如进一步假设每个 $G_{i}$ 皆紧, 则 $\varprojlim_{i}G_{i}$ 是紧 Hausdorff 空间.

由于已设 $(I,\leq)$ 滤过, 描述邻域基时可取 $I_{0}$ 的上界 $j$, 从而化约到 $I_{0}=\{j\}$ 的情形.

<!-- page 150 -->

证明 邻域基的描述是积拓扑定义的直接推论．Hausdorff 空间的积和子空间仍是 Hausdorff 的, 而 Tychonoff 定理 [57, 定理 7.7.2] 断言紧空间的积仍紧; 从 Hausdorff 性质可推出 $\varprojlim_{i}G_{i}$ 是 $\prod_{i}G_{i}$ 的闭子群 (它由一族连续函数的等式定义), 故紧．□

在代数及数论中, 较常见的是每个 $G_{i}$ 皆为有限群的情形, 此时赋予 $G_{i}$ 离散拓扑使之成为 Hausdorff 紧群.

定义 4.10.5 (pro-有限群) 同构意义下形如 $\varprojlim_{i}G_{i}$, 其中 $(I,\leq)$ 滤过而且每个 $G_{i}$ 皆有限的拓扑群, 称作 pro-有限群.

定理 4.10.6 一个拓扑群 $G$ 是 pro-有限群当且仅当它是 Hausdorff 紧群, 而且 1 处有一组由正规子群构成的邻域基.

证明 假设 $G=\varprojlim_{i}G_{i}$ 为 pro-有限. 我们业已说明 $G$ 为 Hausdorff 紧群. 引理 4.10.4 中的 $U_{i}$ 可取为 $\{1\}$, 从而 1 的邻域基由一族正规开子群 $U$ 组成.

现假设拓扑群 $G$ 满足所示条件，取一组正规子群构成的邻域基，记为 $I$；集合的包含关系使 $I$ 成为偏序集，邻域基的性质确保 $(I,\leq)$ 滤过。将对应于 $i\in I$ 的正规子群记为 $N_{i}$。引理 4.10.3 蕴涵 $G/N_{i}$ 有限，$N_{i}$ 既开且闭。

根据泛性质, 全体商映射 $G\to G/N_{i}$ 确定了同态 $\varphi:G\to\varprojlim_{i}G/N_{i}$. 我们断言 $\varphi$ 是拓扑群的同构. 首先, 不难验证 $\varphi$ 连续, 而且 Hausdorff 性质确保 $\ker(\varphi)=\bigcap_{i\in I}N_{i}=\{1\}$, 故 $\varphi$ 为单射. 今断言 $\operatorname{im}(\varphi)$ 在 $\varprojlim_{i}G/N_{i}$ 中稠密. 诚然, 取 $x=(x_{i})_{i\in\varprojlim_{i}G/N_{i}}$, 对任意有限子集 $I_{0}\subset I$, 仅需说明 $x^{-1}\operatorname{im}(\varphi)$ 交 $\bigcap_{i\in I_0}\ker(p_{i})$. 根据滤过偏序集的定义, 存在 $I_{0}$ 的一个上界 $k\in I$; 取 $y\in G$ 使得 $p_{k}(y)=x_{k}$, 那么对每个 $i\in I_{0}$ 都会有 $p_{i}(x)=x_{i}$, 因而 $x^{-1}\varphi(y)\in\bigcap_{i\in I_0}\ker(p_{i})$.

由于 $G$ 和 $\varprojlim_{i}G/N_{i}$ 都是紧 Hausdorff 空间, 综上 $\varphi$ 自动成为同胚 (见 [57, §7.2]). 明所欲证.  $\square$

注记 4.10.7 以上条件可以化成更有拓扑味儿的形式: $G$ 为 pro-有限当且仅当 $G$ 是完全不连通的紧群. 证明见 [63, 命题 1.9.3].

定义 4.10.8 (群的完备化) 设 $G$ 为群. 假设偏序集 $(I,\leq)$ 滤过. 对每个 $i\in\mathrm{Ob}(I)$ 取定正规子群 $H_{i}\lhd G$, 并假设 $i\leq j\Longrightarrow H_{j}\subset H_{i}$. 则在 $\varprojlim$ 的定义中可取 $G_{i}:=G/H_{i}$, 而且 $i\leq j$ (即 $i\to j$) 给出商同态 $G/H_{j}\twoheadrightarrow G/H_{i}$. 极限 $\varprojlim_{i}G/H_{i}$ 称作 $G$ 对子群族 $(H_{i})_{i\in I}$ 的完备化.

完备化带有显然的同态 $\iota:G\xrightarrow{g\mapsto(gH_{i})_{i\in I}}\varprojlim_{i}G/H_{i}$. 以下概略解释“完备化”与拓扑的关联. 简单起见, 今后假定偏序集 $I$ 可数. 读者对于以 Cauchy 列从 $\mathbb{Q}$ 构造 $\mathbb{R}$ 的手法理应有基本的认知.

定义 4.10.9 拓扑群 $G$ 中的点列 $(x_{n})_{n\geq0}$ 称为 Cauchy 列, 如果对任意 $1$ 的开邻域 $U$, 存在 $N\geq0$ 使得 $n,m\geq N\Longrightarrow x_{n}x_{m}^{-1}\in U$. 假定 $G$ 在 $1$ 处有一组可数邻域基, 如果群 $G$ 的每个 Cauchy 序列都收敛, 则称 $G$ 为完备的.

<!-- page 151 -->

今后总假设有 1 的可数邻域基. 考虑 $G$ 在拓扑意义下的完备化: 这系指一个拓扑群的同态 $\iota:G\to\hat{G}$, 满足下述性质:

CO.1 $\iota:G\to\iota(G)\subset\hat{G}$ 是同胚;

CO.2 $\iota$ 的像稠密;

CO.3 $\hat{G}$ 是完备的 Hausdorff 拓扑群.

完备化的构造方式不止一种，要旨在于性质 $\mathbf{CO.1}-\mathbf{CO.3}$ 唯一刻画了 $(\hat{G},\iota)$，精确到一个唯一同构；其证明可以参照大同小异的命题 10.1.4，或度量空间情形 [57, §8.1]。如直观地把握，则这三条性质说明 $\hat{G}$ 中元素可以用 $G$ 中的 Cauchy 列代表，而且只要 $\hat{x},\hat{y}\in\hat{G}$ 足够接近，则 $G$ 中以之为极限的 Cauchy 列 $(x_{n})_{n}$，$(y_{n})_{n}$ 也会足够接近（当 $n\gg0$）；于是 $\hat{G}$ 的结构完全被 $G$ 确定。如此则思过半矣。

定理 4.10.10 考虑定义 4.10.8 中的资料 $\{H_{i}\lhd G\}_{i\in I}$ 并假定 $\bigcap_{i}H_{i}=\{1\}$，赋予 $G$ 以 $\{H_{i}:i\in I\}$ 为 $1$ 的邻域基之 Hausdorff 拓扑群结构，并赋予每个 $G/H_{i}$ 离散拓扑。进一步设 $I$ 可数，则 $\iota:G\to\varprojlim_{i}G/H_{i}$ 满足 CO.1 — CO.3，因而也是拓扑意义下的完备化。

证明 可数条件蕴涵 $G$ 和 $\hat{G}:=\varprojlim_{i}G/H_{i}$ 在幺元处确实有可数邻域基. 由 $\ker(\iota)=\bigcap_{i}H_{i}=\{1\}$ 知 $\iota$ 为单. 引理 4.10.4 中 $\hat{G}$ 的邻域基 $\mathcal{U}_{j}:=\{\hat{y}=(\bar{y}_{i})_{i}\in\hat{G}:i\leq j\implies\bar{y}_{i}=1\}$ 满足 $\iota^{-1}(\mathcal{U}_{j})=H_{j}$, 因此得到 $\iota$ 连续和 CO.1. 至于 CO.2, 对 $\hat{x}=(\bar{x}_{i})_{i}\in\hat{G}$ 和任给之 $j\in I$, 取 $G\ni x_{j}\mapsto\bar{x}_{j}$, 则 $\iota(x_{j})\in\hat{x}\mathcal{U}_{j}$, 故 $\iota(G)$ 稠密.

兹确立 $\mathbf{CO.3}$. 对于 $\hat{G}$ 中 Cauchy 列 $(\hat{x}_{n})_{n}$, 对任给之 $j$, 当 $n,m\gg0$ 时 $\hat{x}_{n}\hat{x}_{m}^{-1}\in\mathcal{U}_{j}$, 故 $\hat{x}_{n}$ 的 $j$-分量当 $n\gg0$ 时为常数, 记作 $\bar{x}_{j}\in G/H_{j}$. 置 $\hat{x}:=(\bar{x}_{i})_{i}\in\hat{G}$ 即为 $(\hat{x}_{n})_{n}$ 的极限. $\square$

注记 4.10.11 若舍去邻域基的可数条件, 则完备性须改以网 (Moore-Smith 收敛性) 或滤子的语言陈述, 我们将在 §10.1 引入滤子, 并回头考察 $\iota:G\to\hat{G}$ 的构造.

例 4.10.12 ($p$-进数) 取 $I$ 为全序集 $\mathbb{Z}_{\geq0}$. 对每个 $i\geq0$ 定义 $H_{i}:=p^{i+1}\mathbb{Z}$. 完备化 $\varprojlim_{i}\mathbb{Z}/p^{i+1}\mathbb{Z}$ 记作 $\mathbb{Z}_{p}$, 其元素无非是一族 $(a_{i}\in\mathbb{Z}/p^{i+1}\mathbb{Z})_{i\geq1}$, 满足 $a_{i+1}\mapsto a_{i}$. 称此为 $p$-进数的加法群; 我们会在 §5.5 探讨 $\mathbb{Z}_{p}$ 上的乘法结构.

例 4.10.13 (Tate 模) 设 $A$ 为交换群, $\ell$ 为素数. 仍取 $I=\mathbb{Z}_{\geq0}$ 如上. 对每个 $N\in\mathbb{Z}$ 置 $A[N]:=\ker[a\mapsto a^{N}]$, 显然 $N\mid N'\Longrightarrow A[N]\subset A[N']$; 置 $A[\ell^{\infty}]:=\bigcup_{n\geq0}A[\ell^{n}]$. 定义函子 $V:I^{op}\to Grp$ 为

$$
V(i):=A[\ell^{\infty}],
$$

$$
V(i\to i+1):=[a\mapsto a^{\ell}].
$$

<!-- page 152 -->

置 $V_{\ell}(A):=\varprojlim_{i}V(i)$. 其元素 $(a_{i}\in A[\ell^{\infty}])_{i\geq0}$ 须满足 $a_{i+1}^{\ell}=a_{i}$. 称此为有理 Tate 模. 以同样方式定义一函子 $T:I^{\mathrm{op}}\to\mathrm{Grp}$, 但要求 $T(0)=\{1\}$, 得到的极限是

$$
T_{\ell}(A):=\varprojlim_{i}T(i)\subset V_{\ell}(A),
$$

称为群 $A$ 的 Tate 模. 请留意到 $T(i)=A[\ell^{i}]$.

举例明之．取复环面 $E:=\mathbb{C}/(\mathbb{Z}\oplus\mathbb{Z}\tau)$ 所成的加法群，其中 $\operatorname{Im}(\tau)>0$ . 映射 $(a,b)\mapsto a+b\tau$ 导出同构 $(\mathbb{R}/\mathbb{Z})^{2}\overset{v}{\to}E$ ，而 $(\mathbb{R}/\mathbb{Z})[\ell^{i}]=\ell^{-i}\mathbb{Z}/\mathbb{Z}$ . 易见图表

![](../images/694e9a3c62e9d1b93932a2cc.png)

交换, 故 $T_{\ell}(E)\simeq\mathbb{Z}_{\ell}\oplus\mathbb{Z}_{\ell}$. 令 $\Gamma:=\mathbb{Z}\oplus\mathbb{Z}\tau$, 以上论证实则说明了 $T_{\ell}(E)$ 自然同构于 $\Gamma$ 对 $(\ell^{i}\Gamma)_{i\geq0}$ 的完备化.

当 $\ell$ 取遍所有素数, 不妨设想 $T_{\ell}(E)$ 代数地“模拟”了定义 $E$ 的格 $\Gamma$, 而后者又是 $E$ 的拓扑不变量 $H_{1}(E,\mathbb{Z})$. 这般手法对复环面自然是迂回. 然而 $E$ 又可看作射影平面 $\mathbb{P}^{2}(\mathbb{C})$ 中的三次代数曲线, 连同一个给定的点 $O$ (对应于复环面的零点), 此即域 $\mathbb{C}$ 上的椭圆曲线; 后一种解读能在任意代数闭域上操作, 相应的曲线依然是交换群. 这种代数框架是处理相关数论问题所必须的, 此时不易沿用习见的同调理论, Tate 模 $T_{\ell}(E)$ 就成为极有力的工具.

# 4.11 范畴中的群

群范畴 Grp, Ab 的性质已经谈了不少, 现在我们反其道而行, 试着在一般范畴中辨识具有 “群” 特质的对象. 此节可以视为范畴论的初步练习.

以下取 $\mathcal{C}$ 为范畴，并假设 $\mathcal{C}$ 具备有限积; 特别地, $\mathcal{C}$ 中有一个择定的终对象 $\mathbf{1}$, 亦即空积.

定义 4.11.1 范畴 $\mathcal{C}$ 中的群对象系指一族资料 $(G,m,i,e)$, 其中

◇$G$ 是 $\mathcal{C}$ 的对象,

◇ $m:G\times G\to G$ (乘法), $i:G\to G$ (取逆) 及 $e:1\to G$ (幺元) 是 $\mathcal{C}$ 中的态射, 满足下列条件:

<!-- page 153 -->

# ▷ 结合律 在 $\mathcal{C}$ 中有交换图表

![](../images/3e204f2381f9ff69f4337da2.png)

其中的无名同构 $G\times(G\times G)\simeq(G\times G)\times G$ 是积的结合约束 (引理 2.7.11).

▷ 幺元性质 同样利用结合约束 (空积情形), 我们要求下图交换

![](../images/9e05e6d6f09b8a98afd6802f.png)

# ▷ 逆元性质 下图交换

![](../images/9e71e17303bfca7dd4cccef2.png)

我们经常省去群对象中的 $(m,i,e)$. 群对象 $G_{1},G_{2}$ 之间的同态是指保持 $m,i,e$ 的态射 $\varphi:G_{1}\to G_{2}$, 这相当于说以下图表交换:

![](../images/12db28e85773afcff9df3d75.png)

据此可以定义群对象的同构, 自同构等概念. 如果合成态射 $G\times G\xrightarrow{\text{置换}}G\times G\xrightarrow{m}G$ (参看引理 2.7.12) 等于 $G\times G\xrightarrow{m}G$, 则称 $G$ 为交换的.

以上定义显然是用范畴语言重写群的定义, 取 $\mathcal{C}=\text{Set}$ 就回到定义 4.1.2; 差异在于这里的 $i$, $e$ 都是给定的, 不似抽象情形下是乘法结构的派生物. 群的抽象理论可以照搬到 $\mathcal{C}$ 上, 例如 $\mathcal{C}$ 中 $G$ 的群作用可以看作一个对象 $E\in\text{Ob}(\mathcal{C})$ 配上作用态射

$$
a:G\times E\to E
$$

使之满足定义 4.4.1 诸条件, 由此出发建立范畴中的群作用, 等变态射等诸般概念. 当然这一切都得用箭头改写. 举例明之, 关于挠子的判准 (引理 4.4.12) 已然是范畴化了的.

<!-- page 154 -->

例 4.11.2 范畴 Top 的群对象即是拓扑群, 而光滑流形范畴的群对象是 Lie 群. 这类群对象的作用是几何与拓扑学关注的重点. 若考虑 Top 中由完全不连通紧空间构成的全子范畴, 则其中的群对象是 pro-有限群, 参看注记 4.10.7.

从定义 4.11.1 中的大量图表可看出群对象的箭头定义并不便于操作，可表函子在此派上用场。下面设 $\mathcal{C}$ 为任意范畴。我们引入 §2.5 定义的范畴 $\mathcal{C}^{\wedge}:=\mathrm{Fct}(\mathcal{C}^{\mathrm{op}},\mathsf{Set})$ 及米田嵌入 $h_{\mathcal{C}}:\mathcal{C}\hookrightarrow\mathcal{C}^{\wedge}$.

定义 4.11.3 范畴 $\mathcal{C}^{\wedge}$ 中的群函子系指对象 $G$ 及以下一族资料：对每个 $S\in\text{Ob}(\mathcal{C})$，给定集合 $G(S)$ 上的一个群结构，并要求对任意 $\mathcal{C}$ 中的态射 $f:S\to T$，相应的映射 $G(f):G(T)\to G(S)$ 都是群同态。换言之，群函子无非是形如

$$
G:\mathcal{C}^{\text{op}}\to\text{Grp}
$$

的函子, 其间的同态, 同构等概念有显然的定义.

根据命题 2.7.8, 函子范畴 $\mathcal{C}^{\wedge}$ 中存在任意小极限. 这些极限的定义是“逐点”的, 例如 $(X\times Y)(\cdot)=X(\cdot)\times Y(\cdot)$ 和 $\mathbf{1}(\cdot)=\{\mathrm{pt}\}$ 等等. 于是

![](../images/c373bfeb753fd3b391f9e47d.png)

由此可见群函子正是 $\mathcal{C}^{\wedge}$ 中的群对象.

群函子比群对象更容易处理, 诸多性质很容易对 $S\in\operatorname{Ob}(\mathcal{C})$ 逐一验证, 亦即化约到群 $G(S)$ 的情形. 一般群对象的研究因而可以分两步走, 首先是 $\mathcal{C}^{\wedge}$ 的情形, 而第二步探讨是函子的可表性, 见定义 2.5.2.

# 引理 4.11.4 假设 $\mathcal{C}$ 具有有限积, 则

$h:\{\mathcal{C}的群对象\}\longrightarrow\{\mathcal{C}^{\wedge}中的群函子\}.$

$$
(G,\cdots)\longmapsto(h_{\mathcal{C}}(G),\cdots)
$$

<!-- page 155 -->

是全忠实函子, 满足 $G(\cdot)$ 可表的群函子 $(G(\cdot),\cdots)$ 都同构于 $h$ 的某个像.

证明 这是定理 2.5.1 的直接推论.

群函子的实例之一是 §10.9 将介绍的 Witt 加法群函子 $\mathbf{W}:\mathrm{CRing}\to\mathrm{Ab}$, 这里 CRing 表交换群范畴.

注记 4.11.5 同理, $\mathcal{C}^{\wedge}$ 中可以考虑群函子的作用: 给定群函子 $G$ 和任意 $E\in\mathrm{Ob}(\mathcal{C}^{\wedge})$, 所谓的作用无非是对每个 $S$ 给定真正的群作用

$$
a(S):G(S)\times E(S)\to E(S)
$$

使得对每个 $f:S\to T$, 图表

![](../images/3f30687ccc6cfe6378b5b1b9.png)

交换. 如考虑可表的 $G,E$ 即导出 $\mathcal{C}$ 中群对象的作用 $a:G\times E\to E$.

准此要领可以处理环, 模等对象的范畴版本. 这里按下不表.

# 习题

1. 设 $S$ 为半群. 证明元素 $1\in S$ 是幺元当且仅当 (i) $1\cdot1=1$, (ii) $1$ 满足左, 右消去律. 读者不妨对照定义 3.1.1.

2. 以泛性质解释命题 4.2.4 (见 §2.4 的讨论), 并说明它在何种意义下唯一地刻画了商幺半群 $M/\sim$.

3. 证明群 $G$ 的子集 $S$ 是子群当且仅当 $S$ 非空而且对运算 $(x,y)\mapsto xy^{-1}$ 封闭.

4. 假设群 $G$ 的每个元素 $x$ 都满足 $x^{2}=1$，证明 $G$ 交换.

5. 证明群 $G$ 的全体内自同构 $\{\mathrm{Ad}_{g}:g\in G\}$ 成为 $\mathrm{Aut}(G)$ 的正规子群, 记之为 $\mathrm{Inn}(G)$, 称商群 $\mathrm{Out}(G):=\mathrm{Aut}(G)/\mathrm{Inn}(G)$ 为 $G$ 的外自同构群. 探讨如何对任意群扩张 $1\to N\to G\to H\to1$ 自然地导出同态 $H\to\mathrm{Out}(N)$.

6. 证明交换单群为素数阶循环群.

7. 对有限群 $G$ 的任意子群 $H,K$, 证明 $|HK|=\frac{|H||K|}{|H\cap K|}$.

8. (Neumann 引理) 设 $H_{1},\ldots,H_{n}$ 为 $G$ 的子群, 并且存在 $\{a_{ij}\in G\}_{\substack{1\leq i\leq m\\1\leq j\leq n}}$ 使得 $G=\bigcup_{i,j}H_{i}a_{ij}$. 证明必有某个 $H_{i}$ 使得 $(G:H_{i})$ 有限. $\boxed{\text{提示}}$ 不妨设 $n\geq2$ 而 $(G:H_{1})$ 无穷, 此时存在 $H_{1}b$ 与 $\bigcup_{j}H_{1}a_{1j}$ 无交; 证明 $H_{1}\subset\bigcup_{i\geq2}\bigcup_{j}H_{i}a_{ij}b^{-1}$ 以递归到 $n-1$ 的情形.

<!-- page 156 -->

9. 证明任意有限群 $G$ 都能嵌入某个对称群 $\mathfrak{S}_{n}$. 提示让 $G$ 在某个有限集上忠实作用.

![](../images/a85ab833b164556051718104.png)

10. 设 $H$ 是群 $G$ 的子群, $(G:H)$ 有限, 证明存在正规子群 $H^{\prime}\lhd G$ 使得 $(G:H^{\prime})$ 有限而且 $H^{\prime}\subset H$. $\boxed{\text{提示}}$ 让 $G$ 在陪集空间 $G/H$ 上作用, 考虑同态 $G\to\operatorname{Aut}(G/H)$ 的核.

11. 证明若交换群中的元素 $x,y$ 的阶数 $a,b\in\mathbb{Z}_{\geq1}$ 互素, 则 $xy$ 的阶数为 $ab$.

12. 设 $A$ 为有限交换群, $A'$ 为其子群, 证明任何同态 $A'\to\mathbb{Q}/\mathbb{Z}$ 都能延拓到 $A\to\mathbb{Q}/\mathbb{Z}$.

13. 群 $G$ 能表成半直积 $N\rtimes H$ 当且仅当存在可裂扩张 $1\to N\to G\to H\to1$. 这两类对象（半直积分解/可裂扩张）在什么意义下一一对应？

14. 设 $I$ 为集合, $(G_{i})_{i\in I}$ 为一族以 $I$ 为指标的群. 假设 $I_{0}\subset I$ 为有限子集, 而且对每个 $i\in I\setminus I_{0}$ 皆给定子群 $H_{i}\subset G_{i}$ (利索的讲法: 对几乎所有指标 $i$ 给定 $H_{i}$), 定义受限积为

$$
\prod'_{i\in I}G_{i}:=\left\{(x_{i})_{i\in I}\in\prod_{i\in I}G_{i}:\exists\text{有限子集}I_{x}\subset I,i\notin I_{x}\implies x_{i}\in H_{i}\right\};
$$

换言之, 我们要求其中元素几乎所有的坐标 $x_{i}$ 都落在 $H_{i}$. 证明 $\prod_{i\in I}^{\prime}G_{i}$ 是 $\prod_{i\in I}G_{i}$ 的子群.如取 $H_{i}=\{1\}$, 所得结构称为群的直和 $\bigoplus_{i\in I}G_{i}$.

15. 对于任意有限群 $G$ 在有限集 $X$ 上的左作用, 证明:

(i) $|G|\cdot|G\backslash X|=\sum_{g\in G}|\{x\in X:gx=x\}|$;

(ii) 一个传递作用是 2-传递的当且仅当 $\sum_{g\in G}|\{x\in X:gx=x\}|^{2}=2|G|$.

16. 设 $G$ 为群.

(i) 对任意子群 $H\subset G$，证明陪集空间 $G/H$ 在 $G$-集范畴中的自同构群等同于 $N_{G}(H)/H$.

(ii) 对任意子群 $H,K\subset G$, 明确给出从双陪集空间 $H\setminus G/K$ 到商空间 $G\setminus(G/H\times G/K)$ 的双射, 这里 $G$ 按 $(aH,bK)\overset{g}{\mapsto}(gaH,gbK)$ 左作用于 $G/H\times G/K$.

(iii) 考虑 $G\times G$ 的子群 $\Delta:=\{(g,g):g\in G\}$ 和 $\Delta':=\{(g,g^{-1}):g\in G\}$. 命 $\text{Conj}(G)$ 为 $G$ 中共轭类所成之集合. 明确给出从 $\Delta\backslash(G\times G)/\Delta'$ 到 $\text{Conj}(G)$ 的双射.

17. 证明在阶数为 $pq$ ($p<q$ 为素数) 的群 $G$ 中, Sylow $q$-子群总是正规的, 而且当 $p\nmid q-1$ 时 $G\simeq\mathbb{Z}/q\mathbb{Z}\times\mathbb{Z}/p\mathbb{Z}$.

18. 证明阶数为 $30$ 的群总是有正规的 Sylow 子群, 故非单群.

19. 设 $F$ 为有限域, $|F|=q=p^{m}$, 其中 $p$ 是素数 (尚不熟悉有限域的读者不妨取 $F:=\mathbb{Z}/p\mathbb{Z}$).

(i) 确定系数在 $F$ 上的 $n\times n$-可逆矩阵所成乘法群 $GL(n,F)$ 的阶数;

(ii) 验证幂幺上三角阵子群 $U$ 是 $\mathrm{GL}(n,F)$ 的 Sylow $p$-子群;

(iii) 证明 $N_{\mathrm{GL}(n,F)}(U)$ 是可逆上三角阵所成子群.

20. 对素数 $p$ 证明对称群 $\mathfrak{S}_{p}$ 中的 $p$-子群个数有 $(p-2)!$ 个, 并从 Sylow 第三定理导出初等数论中的 Wilson 定理: $(p-1)!\equiv-1\pmod{p}$.

21. 证明若 $G/Z_{G}$ 是循环群, 则 $G$ 交换; 证明阶数为 $p^{2}$ (这里 $p$ 为素数) 的群皆交换.

22. 设 $X$ 为集合, 证明幺半群族 $(\mathbb{Z}_{\geq0})_{x\in X}$ 对 $A=\{1\}$ 的融合积是自由幺半群 $\mathbf{M}(X)$.

23. 证明 $\mathbf{F}(X)$ 的交换化是 $\mathbb{Z}^{\oplus X}$. $\boxed{\text{提示}}$ 利用泛性质.

![](../images/8ebbd4965487fba6902f2db6.png)

<!-- page 157 -->

24. 设子群 $H\subset G$ 满足 $(G:H)$ 有限, 证明以下方法给出良定的同态 $G_{ab}\xrightarrow{\mathrm{Ver}}H_{ab}$, 称为转移:任取陪集分解 $G=\bigsqcup_{i=1}^{n}\rho_{i}H$, 对 $g\in G$ 有 $g\rho_{i}=\rho_{j}h_{i}$, 其中 $h_{i}\in H$ 而 $1\leq j\leq n$ 依赖于 $i$,置 $\mathrm{Ver}(gG_{\mathrm{der}})=\prod_{i=1}^{n}(h_{i}H_{\mathrm{der}})$.

25. 令群 $G$ 作用于集合 $X$ 而 $G_{1},\ldots,G_{r}$ 为 $G$ 的非平凡子群, $G=\langle G_{1},\ldots,G_{r}\rangle$, 且其中至少有一个子群的阶数 $>2$. 证明以下俗称乒乓引理的结果: 设存在不交的非空集 $X_{1},\ldots,X_{r}\subset X$ 使得

$$
\forall1\leq i\neq j\leq r,\forall g\in G_{i}\sim\{1\},gX_{j}\subset X_{i},
$$

则从自由积 $G_{1}\cdot\cdots\cdot G_{r}$ 到 $G$ 的自然同态是同构. $\boxed{\text{提示}}$ 不妨假设 $|G_{1}|\geq3$，须证明既约字 $w$ 的像在 $X$ 上作用若平凡，则 $w=1$。对 $w\neq1$ 取适当共轭以确保该既约字为 $w=g_{1}\cdot\cdots g_{1}'$ 的形式，然后论证 $j\neq1\implies w(X_{j})\subset X_{1}$。

![](../images/13c776ac0ddee95ae6d00171.png)

26. 考虑 pro-有限群 $\mathcal{G}:=\varprojlim_{U}G/U$ 和 $\mathcal{H}:=\varprojlim_{V}H/V$, 说明

$$
\text{Hom}_{\text{c}}(\mathcal{G},\mathcal{H})\simeq\varinjlim_{U}\varprojlim_{V}\text{Hom }(G/U,H/V),
$$

其中 $\text{Hom}_{c}$ 表连续同态集.

<!-- page 158 -->
