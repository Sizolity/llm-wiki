<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 159-204 | 第 5 章 环论初步 | engine: OXR API -->

<!-- page 159 -->

# 第五章 环论初步

环是具有加法和乘法两种二元运算的结构，满足结合律，分配律等习见的运算法则，然而不要求乘法交换．交换环的根本例子是整数环 $\mathbb{Z}$．推而广之，在数论中，任意一个代数数域中的代数整数皆对加法和乘法构成交换环；正是在这个脉络下，Hilbert 于 1897 年出版的《数论报告》中首次引进了环的术语，其原文是德文 der Zahlring，即“数环”．非交换环的根本例子是域上的 $n\times n$-矩阵环，譬如 $n\times n$-实矩阵环 $M_{n}(\mathbb{R})$．综之，环结构在数学中的份量一目了然．

交换环与非交换环无论在性质或研究视角上都有明显差异，域和除环又各有其独特的方法论，必须各辟专章讨论。本章目的仅是铺陈共通的基本概念，并间杂以具体的经典结果，如：Wedderburn 小定理 5.2.6，唯一分解性 §5.7 以及对称多项式的初步理论 §5.8；这些结果还会在后续章节登场。

如不另作说明, 我们仅考虑含幺元的环, 而且一般假设环 $\neq\{0\}$. 为了避免悖论, 论及环范畴 Ring 时我们仍沿用约定 2.1.4, 假定所论的环在集合论意义下都是 “小” 的.

# 阅读提示

本章内容较偏于形式面向, 着眼于为后继章节搭建合适的框架, 前半部内容在一般的抽象代数课程多有涉及. 在 §5.4 介绍 Möbius 反演有双重目的, 一是顾及未熟悉经典 Möbius 反演公式的读者, 二是说明环论语言对计数组合学的应用; 习题中还会提供进一步的例子.

对称多项式也是大学数学课程常涉及的内容, 我们在 §5.8 引进的 Young 图处理手法既非最快也不是最简单的, 其用意是介绍一套应用范围更广的思考模式.

<!-- page 160 -->

# 5.1 基本概念

环是一种具备加, 减与乘法运算的代数结构, 亦可视为叠架在一个交换群 (运算写作加法) 上的乘法结构, 后一观点在理论上往往更为便利.

定义5.1.1 （含幺）环是一组资料$(R,+,\cdot)$，其中

1. $(R,+)$ 是交换群, 二元运算用加法符号记作 $(a,b)\mapsto a+b$, 加法幺元记为 0, 称之为 $R$ 的加法群;

2. 乘法运算 $\cdot:R\times R\to R$ 简记为 $a\cdot b=ab$，满足下述性质：对所有 $a,b,c\in R$，

◇ $a(b+c)=ab+ac,$ $(b+c)a=ba+ca$ （分配律，或曰双线性），

◇ $a(bc)=(ab)c$ (乘法结合律);

3. 存在元素 $1\in R$ 使得对所有 $a\in R$ 皆有 $a\cdot1=a=1\cdot a$ , 称作 $R$ 的 (乘法) 幺元. 除去和幺元相关性质得到的 $(R,+,.)$ 称作无幺环. 若子集 $S\subset R$ 对 $(+,.)$ 也构成环, 并且和 $R$ 共用同样的乘法幺元 $1$ , 则称 $S$ 为 $R$ 的子环, 或称 $R$ 是 $S$ 的环扩张或扩环.

以上定义蕴涵了 $(R,\cdot)$ 构成幺半群，故幺元 1 是唯一的，必要时标注为 $1_{R}$. 子环 $S\subset R$ 的定义相当于说 $(S,+)$ 为子群而 $(S,\cdot)$ 为子幺半群. 左乘映射 $b\mapsto ab$ 对每个 $a\in R$ 都是加法群 $(R,+)$ 的自同态，故环论公理蕴涵 $a\cdot0=0$；同理 $0\cdot a=0$. 此外，$(-1)a+a=(-1+1)a=0$ 蕴涵 $(-1)a=-a$；同理 $a(-1)=-a$.

留意到满足 1 = 0 的环只有一个元素 0，称作零环。本章如不另作说明，环皆指非零的含幺环，并将 $(R,+,\cdot)$ 简记为 R，其中对乘法可逆的元素全体记为 $R^{\times}$；这和先前关于幺半群中可逆元的符号是一致的。

定义 5.1.2 设 $R$ 为环, 定义其相反环 $R^{op}=(R,+,\odot)$, 其中仅乘法运算 $\odot$ 改为

$$
a\odot b:=ba,\quad a,b\in R.
$$

若 $R^{op}=R$ (即: $ab=ba$ 恒成立), 则 $R$ 称为交换环.

定义 5.1.3 设 $R,S$ 为环, 映射 $\varphi:R\to S$ 若满足下列条件则称为环同态: 对所有 $a,b\in R$

◇$\varphi(a+b)=\varphi(a)+\varphi(b)$, 这相当于说 $\varphi$ 是加法群的同态;

$\diamond\varphi(ab)=\varphi(a)\varphi(b);$

◇$\varphi(1_{R})=1_{S}$, 以上两条相当于说 $\varphi$ 是乘法幺半群的同态.

如去掉与 $1_{R}$, $1_{S}$ 相关的条件, 就得到无幺环之间的同态概念.

<!-- page 161 -->

由此可导出环的同构 (即可逆同态)，自同态，自同构等概念，与 §2.1 探讨范畴论时同一套路，不再赘述.

一个同态 $\varphi$ 是同构当且仅当它是双射, $\varphi$ 的像 $\operatorname{im}(\varphi)$ 是 $S$ 的子环. 对环同态依然有核 $\ker(\varphi):=\varphi^{-1}(0)$ 的概念, 我们马上会看到同态的核无非是环的双边理想.

例 5.1.4 非交换环的基本例子是矩阵环: 设 $n\in\mathbb{Z}_{\geq1}$ 而 $R$ 为环, 定义矩阵环 $M_{n}(R)$ 使其元素为 $n\times n$ 阶矩阵

$$
(a_{ij})_{1\leq i,j\leq n}=\begin{pmatrix}a_{11}&\cdots&a_{1n}\\\vdots&&\vdots\\a_{n1}&\cdots&a_{nn}\end{pmatrix},\quad\forall i,j,\ a_{ij}\in R
$$

加法, 乘法定义为习见的矩阵运算; 注意到这里不要求 R 交换. 矩阵环的幺元是

$$
1=\binom{1_{R}}{\ddots}{1_{R}}.
$$

例 5.1.5 设 $(A,+)$ 为交换群, 则 $A$ 的自同态集 $\operatorname{End}(A)$ 具有自然的环结构: 自同态的合成给出乘法 $\phi\psi=\phi\circ\psi$, 其中 $\phi,\psi\in\operatorname{End}(A)$, 而加法可以 “逐点地” 定义成

$$
\phi+\psi:a\longmapsto\phi(a)+\psi(a).
$$

容易验证这使 $(End(A),+,\cdot)$ 成环, 幺元是 $id_{A}$.

接着考虑环的商. 设 $R$ 为环, 这里的思路和 §4.2 类似: 给定集合 $R$ 上的等价关系 $\sim$, 试问在什么条件下能赋予 $R/\sim$ 典范的环结构, 使得商映射 $R\to R/\sim,r\mapsto[r]$ 为环同态? 环同态首先必是加法群的同态, 因而等价关系由一个加法子群 $I\subset R$ 确定, 使得对所有 $r,r^{\prime}\in R$ 有

$$
(r\sim r')\iff(r-r'\sim0)\iff(r-r'\in I).
$$

现在计入乘法，～须满足条件

$$
(r\sim r')\wedge(s\sim s')\implies(rs\sim r's').
$$

由环的公理易知 $rs-r's'=r(s-s')+(r-r')s'$. 因此我们的条件化归为: $\forall r\in R$, 有

<!-- page 162 -->

$rI\subset I$, $Ir\subset I$; 这里

$$
rI:=\{ra:a\in R\}\subset R,
$$

$$
Ir:=\{ar:a\in R\}\subset R,
$$

两者皆为 $R$ 的加法子群. 事实上由 $R$ 含幺元可知以上条件等价于 $Ir=rI=I$. 于是我们提炼出以下定义.

定义 5.1.6 设 $R$ 为环, $I\subset R$ 为加法子群.

(i) 若对每个 $r\in R$ 皆有 $rI\subset I$，则称 $I$ 为 $R$ 的左理想；

(ii) 若对每个 $r\in R$ 皆有 $Ir\subset I$, 则称 $I$ 为 $R$ 的右理想;

(iii) 若 $I$ 兼为左, 右理想, 则称作双边理想.

满足 $I\neq R$ 的左, 右或双边理想称为真理想. 交换环的左, 右理想不分, 简称为理想.

关于加法子群的前提可以放宽为 $I$ 对加法封闭且非空, 因为 $(-1)r=-r$. 理想具有以下几种最简单的运算.

◇ 设 $I_{1},I_{2}$ 为 $R$ 的左理想 (或右理想, 双边理想), 则 $I_{1}+I_{2}$ 与 $I_{1}\cap I_{2}$ 亦然. 推而广之, 对于任意一族 $R$ 的左理想 (或右理想, 双边理想) $\{I_{t}:t\in T\}$, 定义其和

$$
\sum_{t\in T}I_{t}:=\left\{r_{t_1}+\cdots+r_{t_n}:\begin{array}{l}n\in\mathbb{Z}_{\geq1},t_{1},\ldots,t_{n}\in T,\\\forall1\leq j\leq n,r_{t_j}\in I_{t_j}\end{array}\right\},
$$

对 $T=\varnothing$ 约定空和为 $\{0\}$，则 $\sum_{t\in T}I_{t}$ 也是左理想 (或右理想, 双边理想). 同理，当 $T\neq\varnothing$ 时，类似断言对交 $\bigcap_{t\in T}I_{t}$ 也成立.

◇ 对 $R$ 的任意子集 $S$, 定义由 $S$ 生成的左理想 (或右理想, 双边理想) 为包含 $S$ 的最小的左理想 (或右理想, 双边理想), 即 $\bigcap_{I\supset S}I$, 其中 $I$ 取遍左理想 (或右理想, 双边理想).

◇设 $I$ 为双边理想, $S$ 为子环, 则 $S+I$ 亦为子环.

◇ 设 $S$ 为子环, $I$ 在 $R$ 中为左理想 (或右理想, 双边理想, 子环), 则 $S\cap I$ 在 $S$ 中亦然.

◇定义双边理想 $I$, $J$ 的积 $IJ$ 为由子集 $\{xy:x\in I,y\in J\}$ 生成的理想, 注意到

<!-- page 163 -->

$IJ$ 的元素能表为这些 $xy$ 的和. 积运算具有以下简单性质,

$$
\begin{array}{c}IJ\subset I\cap J\subset I+J,\\ (\sum_{t\in T}I_{t})J=\sum_{t\in T}(I_{t}J),\quad J(\sum_{t\in T}I_{t})=\sum_{t\in T}JI_{t},\\I(JK)=(IJ)K.\end{array}
$$

利用最后一条结合律, 可定义有限多个理想的积 $I_{1}\cdots I_{n}$; 理想 $I$ 的幂次可递归地按 $I^{0}=R$ 和 $I^{k}=I\cdot I^{k-1}$ 来定义, 此处 $k\in\mathbb{Z}_{\geq1}$.

一般将有限个元素 $r_{1},\ldots,r_{n}\in R$ 生成的双边理想记为 $\langle r_{1},\ldots,r_{n}\rangle$. 在交换环的情形也习惯写作 $(r_{1},\ldots,r_{n})$.

定义5.1.7 设 $I$ 为 $R$ 的双边理想, 赋予加法群 $R/I$ 乘法运算如下

$$
(r+I)\cdot(s+I):=(rs+I),\quad r,s\in R.
$$

则 $R/I$ 构成一个环, 称为 $R$ 模 $I$ 的商环. 商映射 $R\twoheadrightarrow R/I$ 称为商同态.

我们在定义 5.1.6 前的讨论中业已说明了 R/I 确实成环, 其幺元是 $1_{R/I}=1_{R}+I$; 而且从定义立得 $R\twoheadrightarrow R/I$ 确实为同态. 须注意到 R/I 是零环当且仅当 I=R, 我们通常仅考虑 I 是真理想的情形. 取商 R/I 的操作有时也叫作 mod I.

例 5.1.8 设 $n\in\mathbb{Z}$，则 $n\mathbb{Z}$ 是 $\mathbb{Z}$ 的理想。当 $n\neq0$ 时商环 $\mathbb{Z}/n\mathbb{Z}$ 中的运算无非就是数论中的同余类操作。反过来看，任意理想 $I\subset\mathbb{Z}$ 必为 $I=n\mathbb{Z}$ 的形式：$I=\{0\}$ 时自不待言，如非零则取 $I\cap\mathbb{Z}_{>0}$ 中的极小元 $n$，由带余除法知 $I$ 中元素必被 $n$ 整除；如要求 $n\geq0$，则 $n$ 是唯一确定的。这表明 $\mathbb{Z}$ 是稍后将介绍的主理想环（定义 5.3.7）的初等例子。

商环满足一些与商群共通的性质如下, 证明和群的情形如出一辙, 留作练习.

命题 5.1.9 设 $I\subset R$ 为双边理想, 则对任意环同态 $\varphi:R\to R'$ 满足 $\varphi(I)=0$ 者, 存在唯一的同态 $\bar{\varphi}:R/I\to R'$ 使得下图交换.

$$
\begin{array}{c}R\\\downarrow\\R/I\end{array}\xrightarrow{\varphi}R^{\prime}\\\searrow\\\exists!\bar{\varphi}
$$

命题 5.1.10 设 $\varphi:R\to R'$ 为环同态, 则 $\ker(\varphi):=\varphi^{-1}(0)$ 是 $R$ 的双边理想, 且诱导同态 $\bar{\varphi}:(R/I)\to\operatorname{im}(\varphi)$ 是环同构.

<!-- page 164 -->

接着观察到对任意环同态 $\varphi:R_{1}\to R_{2}$, 理想间有相应的原像映射:

$$
\{R_{2}\text{的双边理想}\}\longrightarrow\{R_{1}\text{的双边理想}\quad(5.1)I_{2}\longmapsto\varphi^{-1}(I_{2}).
$$

此映射满足

$$
I_{2}\subset I'_{2}\implies\varphi^{-1}(I_{2})\subset\varphi^{-1}(I'_{2}).
$$

如取 $\varphi$ 为子环的包含映射 $R_{1}\hookrightarrow R_{2}$, 便得到 $I_{2}\mapsto I_{2}\cap R_{1}$. 下面考虑另一个极端, 即商同态或满同态 (回忆命题 5.1.10) 的情形.

命题 5.1.11 设 $\varphi:R_{1}\to R_{2}$ 是满的环同态. 则 (5.1) 诱导出双射

{双边理想 $I_{2}\subset R_{2}\}\xleftrightarrow{1:1}\{\text{双边理想 }I_{1}\subset R_{1}:I_{1}\supset\ker(\varphi)\}$

$I_{2}\longmapsto\varphi^{-1}(I_{2})$

$\varphi(I_{1})\longleftarrow I_{1}.$

而且合成同态 $R_{1}\xrightarrow{\varphi}R_{2}\twoheadrightarrow R_{2}/I_{2}$ 诱导出环同构 $R_{1}/\varphi^{-1}(I_{2})\simeq R_{2}/I_{2}$.

接着考虑子环 $S\subset R$ 及双边理想 $I\subset R$. 合成同态 $S\hookrightarrow R\twoheadrightarrow R/I$ 的像为 $R/I$ 的子环 $(S+I)/I$, 它的核显然是 $I\cap S$. 以下证明与群的情形同一套路, 是故略去.

命题 5.1.12 设 $S$ 是 $R$ 的子环而 $I$ 是 $R$ 的双边理想, 则合成同态 $S\twoheadrightarrow(S+I)/I$ 诱导的环同态

$$
\theta:S/I\cap S\to(S+I)/I
$$

乃是同构.

和左理想或右理想相关的构造将在模论部分统一处理.

# 5.2 几类特殊的环

设 $R$ 为环, 以下皆假设 $R$ 非零. 对任意 $x\in R$, 定义其中心化子

$$
Z_{R}(x):=\{r\in R:rx=xr\};
$$

环 $R$ 的中心定为

$$
Z_{R}:=\{r\in R:\forall s\in S,rs=sr\}=\bigcap_{x\in R}Z_{R}(x).
$$

<!-- page 165 -->

这些都是 $R$ 的子环, 而且 $Z_{R}$ 是交换环.

既然 $R$ 对乘法构成幺半群，故可定义其中元素的左逆与右逆。设 $r\in R$ 非零，若 $r$ 可逆，其逆记为 $r^{-1}$；全体可逆元构成的乘法群记为 $R^{\times}$。若存在 $r'\neq0$ 使得 $rr'=0$ 则称 $r$ 为左零因子；条件改作 $r'r=0$ 则称右零因子。为 $R$ 中左或右零因子的元素统称为零因子。元素 $r\in R\setminus\{0\}$ 非左零因子当且仅当 $r$ 的左乘满足消去律，这是由于 $ra=rb\iff r(a-b)=0$；右零因子的情形类似。

由于环对加法成群, 对其中元素可取任意整数倍: 如 $(-1)r=-r$, $nr=\frac{r+\cdots+r}{n}$, $(-n)r=nr$ 等等 (设 $n\geq0$). 不难验证映射

$$
\begin{array}{l}\mathbb{Z}\longrightarrow R\\a\longmapsto a\cdot1_{R}\end{array}\tag{5.2}
$$

为环同态; 这也是从 $\mathbb{Z}$ 到 $R$ 的唯一同态, 像包含于 $Z_{R}$. 由命题 5.1.10 和例 5.1.8 知其像必同构于某个 $\mathbb{Z}/p\mathbb{Z}$, 其中 $p\in\mathbb{Z}_{\geq0}$ 是唯一的. 此时必有 $p\neq1$, 否则在 $R$ 中 $1=0$ 将导致 $R$ 是零环. 记此数 $p$ 为 $\operatorname{char}(R)$.

定义 5.2.1 设 $R$ 非零环, 定义其特征为上述的 $\mathrm{char}(R)$.

如果 $R$ 中没有非零的零因子, 则 $\mathbb{Z}/p\mathbb{Z}$ 亦然, 后者成立当且仅当 $p=0$ 或素数. 以下的公式在域论中格外有用: 设交换环 $R$ 的特征为素数 $p$, 则

$$
(u+v)^{p^m}=u^{p^m}+v^{p^m},\quad u,v\in R,\ m\geq0;\tag{5.3}
$$

这是 $R$ 上二项式定理和引理 4.5.8 的直接应用.

定义 5.2.2 无非零的零因子的交换环称为整环.

定义5.2.3 若环R中的每个非零元皆可逆，则称R为除环.交换除环称为域.

按本节的约定，除环不能是零环;某些文献将除环称作体.

例 5.2.4 设 $p$ 为素数, 则商环 $\mathbb{Z}/p\mathbb{Z}$ 是域, 一般记为 $\mathbb{F}_{p}$. 诚然, 若 $x\in\mathbb{Z}$ 和 $p$ 互素, 则辗转相除法表明 $xy+pz=1$ 有整数解 $y,z$, 因而 $y+p\mathbb{Z}$ 给出 $x+p\mathbb{Z}$ 的乘法逆元.

除环 $D$ 中可作除法, 故存在包含 $1$ 的最小子域, 称为 $D$ 的素子域; 当 $\operatorname{char}(D)=0$ 时, $\mathbb{Z}\hookrightarrow D$, 故其素子域同构于有理数域 $\mathbb{Q}$; 若 $\operatorname{char}(D)=p>0$, 其素子域是上述之 $\mathbb{F}_{p}$.

环上的拓扑, 几何结构或有限性等条件往往与其代数性质有着微妙的关系. 下述两个结果是绝佳范例. 定理 5.2.6 的证明略需一些多项式和初等数论的知识.

命题 5.2.5 有限环 $D$ 若无非零的零因子, 则 $D$ 必为除环.

证明 设 $x\in D$, $x\neq0$. 由条件可知从 $D$ 到自身的左乘映射 $L_{x}:r\mapsto xr$ 为单射. 因为 $D$ 有限, $L_{x}$ 自动是双射, 故存在 $x'\in R$ 使得 $xx'=1$, 即 $x$ 右可逆. 同理, 考虑右乘

<!-- page 166 -->

映射可知 $x$ 左可逆. 因而 $x\in D^{\times}$.

定理 5.2.6 (Wedderburn 小定理) 有限除环必为域.

证明 (E. Witt) 设 $D$ 为有限除环. 对任意 $r\in D^{\times}$, 应用 $r^{\pm1}$ 在 $D$ 上的共轭作用可知对任意 $x\in D$,

$$
x r=r x\iff r^{-1}x=x r^{-1}.
$$

由之得到两条推论：第一，$Z_{D}(x)\smallsetminus\{0\}$ 对取逆封闭，因而 $Z_{D}(x)$ 是子除环；第二，$Z_{D}\smallsetminus\{0\}$ 也对取逆封闭，从而 $Z_{D}$ 是域。以下置 $F:=Z_{D}$，记其基数为 $q\in\mathbb{Z}_{\geq2}$。

注意到 $D$ 在 $F$ 的乘法作用下构成 $F$-向量空间, 由假设知 $n:=\dim_{F}D$ 有限. 下面证明 $n=1$, 由此立见 $D=F$ 交换.

对乘法群 $D^{\times}=D\smallsetminus\{0\}$ 的共轭作用应用引理 4.4.7, 可得

$$
q^{n}-1=\underbrace{q-1}_{=|F^\times|}+\sum_{x}(D^{\times}:Z_{D}(x)^{\times})\tag{5.4}
$$

其中 $x$ 取遍 $D^{\times}\smallsetminus F^{\times}$ 在共轭作用下的一组代表元. 注意到 $Z_{D}(x)$ 也是 $F$-向量空间, 维数记为 $n(x)\in\mathbb{Z}_{\geq1}$, 故 $n(x)<n$ 而

$$
(D^{\times}:Z_{D}(x)^{\times})=\frac{q^{n}-1}{q^{n(x)}-1}.
$$

兹断言 $n(x)|n.$ 根据初等数论的结果或稍后的例 5.7.16, 可知 $q^{n}-1$ 和 $q^{n(x)}-1$ 的最大公因子是 $q^{(n,n(x))}-1$, 因此 $\frac{q^{n}-1}{q^{n(x)}-1}=(D^{\times}:Z_{D}(x)^{\times})\in\mathbb{Z}$ 导致所求之 $n(x)|n.$ 另一条途径则是将 $D$ 视为除环 $Z_{D}(x)$ 上的左向量空间, 那么 $n/n(x)=\dim_{Z_D(x)}D$; 这需要 §6.4 的理论, 留给读者探究.

下面将应用分圆多项式的理论: 这是一族最高次项系数为 $1$ (简称首一) 的整系数多项式 $\Phi_{r}(X),r\in\mathbb{Z}_{\geq1}$, 使得

$$
X^{m}-1=\prod_{r|m}\Phi_{r}(X),\quad m\in\mathbb{Z}_{\geq1},
$$

$$
\deg\Phi_{r}=\varphi(r):=|(\mathbb{Z}/r\mathbb{Z})^{\times}|\quad\text{(Euler 函数)}
$$

<!-- page 167 -->

恒成立. 直接的定义是

$$
\Phi_{m}(X)=(X^{m}-1)\cdot\prod_{\substack{p:\text{素数}\\p|m}}(X^{m/p}-1)^{-1}\cdot\prod_{\substack{p\neq q:\text{素数}\\pq|m}}(X^{m/pq}-1)\cdots=\prod_{d|m}(X^{d}-1)^{\mu(m/d)},
$$

$$
\begin{aligned}\deg\Phi_{m}&=\sum_{d|m}d\mu\left(\frac{m}{d}\right)=\sum_{h|m}\frac{m}{h}\cdot\mu(h)\\&=\varphi(m)\quad\because\text{初等数论, 或 (5.9);}\end{aligned}
$$

其中 $\mu$ 表 Möbius 函数

$$
\mu(d)=\begin{cases}(-1)^{(d\text{的素因子个数})},&d\text{无1之外的平方因子}\\0,&d\text{有平方因子}\neq1.\end{cases}
$$

由于在整系数多项式环中 $X^{(a,b)}-1$ 是 $X^{a}-1$ 和 $X^{b}-1$ 的最大公因子 (例 5.7.16)，这般定义的 $\Phi_{m}(X)$ 确实是首一整系数多项式，它实际是运用容斥原理从 $X^{m}-1$ 移除所有来自 $X^{d}-1$ ($d\mid m,d\neq m$) 的首一因子后的硬核；我们将在 §5.4 讨论 Möbius 反演的一般框架，并在例 5.4.7 回顾这里用上的经典版本 (精确地说是其 “乘性” 情形). 分圆多项式的系统性研究是 §9.4 的任务.

在复数域 $\mathbb{C}$ 上 $\Phi_{m}(X)$ 可分解为 $\prod_{\zeta}(X-\zeta)$, 其中 $\zeta$ 取遍 $\mathbb{C}^{\times}$ 中的 $m$ 次单位原根. 因为 $n(x)|n$ 而 $n(x)<n$, 我们有整系数首一多项式之间的整除关系

$$
\Phi_{n}(X)\mid X^{n}-1,\quad\Phi_{n}(X)\mid\prod_{\substack{d\mid n\\d\nmid n(x)}}\Phi_{d}(X)=\frac{X^{n}-1}{X^{n(x)}-1};
$$

上式也可以透过在 $\mathbb{C}$ 上作分解来证明. 代值 $X\rightsquigarrow q\in\mathbb{Z}$ 以后可见 (5.4) 中的 $q^{n}-1$ 及每一项 $\frac{q^{n}-1}{q^{n(x)}-1}$ 都被 $\Phi_{n}(q)$ 整除, 因而 $\Phi_{n}(q)\mid q-1$. 另一方面, 假若 $n>1$, 则对每个 $\mathbb{C}^{\times}$ 中的 $n$ 次单位原根 $\zeta$ 皆有

![](../images/5bcfa588f1cf926ace34a112.png)

于是 $|\Phi_{n}(q)|=\prod_{\zeta}|q-\zeta|>q-1$，导出矛盾.

非交换除环的发现甚晚，可稽的最早例子是 W. Hamilton 于 1843 年发现的四元数

<!-- page 168 -->

代数. 以后探讨有限维代数时将给出构造这类除环的一些系统性的方法.

例 5.2.7 (四元数) 考虑以 $1,i,j,k$ 为基的实向量空间 $\mathbb{H}:=\mathbb{R}1\oplus\mathbb{R}i\oplus\mathbb{R}j\oplus\mathbb{R}k$. 其上具有良定的乘法使得 $\mathbb{H}$ 成环并满足:

◇乘法 $(x,y)\mapsto xy$ 是 $\mathbb{H}$ 上的双线性映射;

◇1 是乘法单位元, 故我们可将 $\mathbb{R}$ 等同于 $\mathbb{R}\cdot1$ 嵌入 $Z_{\mathbb{H}}$;

$$
\diamond i^{2}=j^{2}=-1;
$$

$\diamond ij=k=-ji.$

由此可以推导出 $k^{2}=-1$, $jk=i=-kj$, $ki=j=-ik$. 细节留给读者. 由向量空间结构和前两条性质, 我们也说 $\mathbb{H}$ 是一个 “$\mathbb{R}$-代数”, 定义 7.1.1 将有详细解释. 此外亦可将复数域 $\mathbb{C}=\mathbb{R}\oplus\mathbb{R}i$ 嵌入 $\mathbb{H}$. 下面验证 $\mathbb{H}$ 是除环: 如定义共轭运算

$$
z=a+bi+cj+dk\longmapsto\bar{z}=a-bi-cj-dk
$$

则有性质 $\overline{zw}=\bar{w}\bar{z},z\bar{z}=\bar{z}z=a^{2}+b^{2}+c^{2}+d^{2}\in\mathbb{R}$, 由此可得

$$
z^{-1}=(z\bar{z})^{-1}\bar{z}=(\underbrace{a^{2}+b^{2}+c^{2}+d^{2}}_{\neq0})^{-1}\bar{z},\quad z\in\mathbb{H}\setminus\{0\}.
$$

这里用到的关键性质可归结为 $a^{2}+b^{2}+c^{2}=-1$ 在实数域 $\mathbb{R}$ 中无解, 更强的陈述是 $-1$ 在 $\mathbb{R}$ 中非平方和; 具后一条件的域称作形实域, 它们在域论, 二次型和模型论等研究中是饶富兴味的对象, 见 [49, §9.1].

# 5.3 交换环初探

交换环的理论与一般的非交换情形面貌迥异, 一方面体现于交换环所独有的一些概念与技术, 另一方面则归因于交换环在代数几何, 代数数论及代数组合学等领域中的关键地位. 本节目的仅在铺陈基本概念, 包括交换环的局部化, 较深入的研究将另辟专章讨论.

本节只论含幺交换环, 故理想不分左右.

# 定义5.3.1 环 $R$ 的真理想 $I$ 称为

◇ 素理想, 如果 $xy\in I$ 蕴涵 $x\in I$ 或 $y\in I$;

◇ 极大理想, 如果 $I\neq R$ 且不存在严格包含 $I$ 的理想.

分别记 $R$ 中素理想和极大理想所成的集合为 $\mathrm{Spec}R$ 与 $\mathrm{MaxSpec}R$, 称为 $R$ 的素谱和极大理想谱.

<!-- page 169 -->

对任意环都能对左, 右和双边理想定义极大性的概念, 但用途不如交换情形来得广泛.

引理 5.3.2 对任意环同态 $\varphi:R_{1}\to R_{2}$，式 (5.1) 映素理想为素理想；换言之，由 $\varphi$ 导出映射

$$
\varphi^{\sharp}:\text{Spec }R_{2}\longrightarrow\text{Spec }R_{1}
$$

$$
I_{2}\longmapsto\varphi^{-1}(I_{2}).
$$

以范畴语言诠释, 映射

$$
R\longmapsto\operatorname{Spec}R,
$$

$$
[\varphi:R_{1}\to R_{2}]\longmapsto[\varphi^{\sharp}:\mathrm{Spec}\,R_{2}\to\mathrm{Spec}\,R_{1}]
$$

定义出函子 $Spec:CRing^{op}\to Set$，其中 $CRing$ 表示交换环所成的范畴.

证明 设 $I_{2}$ 为 $R_{2}$ 的素理想. 若在 $R_{1}$ 中有 $xy\in\varphi^{-1}(I_{2})$，则 $\varphi(x)\varphi(y)\in I_{2}$，从而 $x,y$ 必有一者落在 $\varphi^{-1}(I_{2})$. 于是 $\varphi^{-1}(I_{2})$ 为 $R_{1}$ 的素理想. 为证明 Spec 给出函子 $\mathrm{CRing}^{\mathrm{op}}\to\mathrm{Set}$，仅须对任一对可合成的同态 $\varphi,\psi$ 证明 $(\varphi\circ\psi)^{\sharp}=\psi^{\sharp}\circ\phi^{\sharp}$: 观察到 $(\varphi\circ\psi)^{-1}=\psi^{-1}\circ\varphi^{-1}$ 足矣. $\square$

注记 5.3.3 对 MaxSpec 一般而言没有相应的结果, 参看例 5.3.14.

# 命题 5.3.4 设 $I$ 为 $R$ 的真理想, 则

1. 在命题 5.1.11 的双射

$$
\{J\subset R:理想,J\supset I\}\longrightarrow\{\bar{J}\subset R/I:理想\}
$$

$$
J\longmapsto\bar{J}:=J/I
$$

中，$\bar{J}$ 为素理想 (极大理想) 当且仅当 $J$ 亦然；

2. R/I 为整环当且仅当 I 为素理想;

3. $R/I$ 为域当且仅当 $I$ 为极大理想.

证明 先证明第一条断言. 极大理想的情形是命题 5.1.11 的显然推论. 引理 5.3.2 表明 $\bar{J}\in\operatorname{Spec}R/I\implies J\in\operatorname{Spec}R$. 今假设 $J\in\operatorname{Spec}R$, $J\supset I$, 则在 $R/I$ 中 $\bar{x}\bar{y}\in\bar{J}$ 当且仅当 $xy\in J$, 这里 $x,y$ 分别是 $\bar{x},\bar{y}$ 的任意原像, 这就表明 $\bar{J}\in\operatorname{Spec}R/I$.

取 J = I，则余下两条断言分别化约为：R 是整环（域）当且仅当 $\{0\}$ 是素理想（极大理想）。说 $\{0\}$ 是素理想无非是说 xy = 0 当且仅当 x = 0 或 y = 0，这正是整环定义。另一方面，$\{0\}$ 是极大理想等价于 R 仅有一个真理想 $\{0\}$，这相当于说对任意非零元 $x\in R$，理想 $Rx=\langle x\rangle$ 只能是 R 全体；换言之存在 y 使得 $xy=1=yx$。□

<!-- page 170 -->

推论 5.3.5 极大理想必为素理想.

其逆一般不成立, 因为整环未必是域.

命题 5.3.6 设 $R$ 为任意环 (未必交换). 对 $R$ 的任意真双边理想 $I$, 存在极大双边理想 $\mathfrak{m}$ 使得 $\mathfrak{m}\supset I$.

取 $I=\{0\}$ 即知 $R$ 必有极大双边理想. 此结果一般施于 $R$ 为交换环的情形.

证明 以下理想皆指双边理想. 由命题 5.1.11 立即化约到 $I=\{0\}$ 的情形, 亦即 $R$ 中极大理想的存在性. 先观察到 $R$ 的真理想构成一个偏序集 $(\mathcal{P},\leq)$: 定义 $I_{1}\leq I_{2}\iff I_{1}\subset I_{2}$, 于是 $\mathcal{P}$ 中的极大元正好是 $R$ 的极大理想. 下面将运用 Zorn 引理 (定理 1.3.6) 给出极大元. 首先注意到 $\mathcal{P}$ 中任意链 (即全序子集) 都有上界: 设 $\mathcal{C}\subset\mathcal{P}$ 为链, 由全序性质可知 $J:=\bigcup_{i\in\mathcal{C}}I$ 亦为 $R$ 的理想; 若 $J=R$, 则存在 $I\in\mathcal{C}$ 使得 $1\in I$, 亦即 $I=R$, 与 $\mathcal{P}$ 的定义矛盾. 是故 $J\in\mathcal{P}$ 提供了 $\mathcal{C}$ 的上界. 证毕. $\square$

定义 5.3.7 设 $I$ 为 $R$ 的理想, 若存在 $a\in R$ 使得 $I=\langle a\rangle=Ra$, 则称 $I$ 为主理想. 若整环 $R$ 的所有理想皆为主理想, 则称 $R$ 为主理想环.

例如整数环 $\mathbb{Z}$ 即是主理想环 (例 5.1.8).

下面探讨交换环的局部化, 思路是形式地在环中添进某些乘法逆元.

定义 5.3.8 设 $R$ 为交换环. 子集 $S\subset R$ 若对环的乘法构成幺半群, 则称 $S$ 为 $R$ 的乘性子集.

构作对乘性子集 $S$ 的局部化 $R[S^{-1}]$ 如下. 首先在集合 $R\times S$ 上定义关系

$$
(r,s)\sim(r',s')\iff[\exists t\in S,trs'=tr's].
$$

易证～是等价关系, 相应的商集记为 $R[S^{-1}]$, 其中的等价类 $[r,s]$ 应该设想为 “商” $r/s$, 且对任意 $t\in S$ 皆有 $[r,s]=[rt,st]$. 以下定义的环运算因而是顺理成章的:

$$
[r,s]+[r',s']=[rs'+r's,ss'],
$$

$$
[r,s]\cdot[r',s']=[rr',ss'].
$$

请读者验证 $R[S^{-1}]$ 对此确实成交换环, 零元为 $0=[0,s]$ 而幺元为 $1=[s,s]$, 其中 $s\in S$ 可任取. 由此得到

$$
[r,s]=0\iff[\exists t\in S,tr=0].\tag{5.5}
$$

因此 $R[S^{-1}]$ 是零环当且仅当存在 $s\in S$ 使得 $sR=0$, 我们既假定 $R$ 含幺元, 这也相当于说 $0\in S$; 一般总排除这种情形.

<!-- page 171 -->

另一方面，$r\mapsto[r,1]$ 给出环同态 $R\to R[S^{-1}]$. 注意到 $s\in S$ 的像落在 $R[S^{-1}]^{\times}$ 中，其逆无非是 $[1,s]$. 局部化应当同态射 $R\to R[S^{-1}]$ 一并考量. 从范畴论的角度看，局部化构造 $R\to R[S^{-1}]$ 是令 $S$ 中元素可逆的“最经济”的方式，它被以下的泛性质唯一刻画.

命题 5.3.9 局部化 $R\to R[S^{-1}]$ 满足下述泛性质：任意交换环的同态 $\varphi:R\to A$ 若满足 $\varphi(S)\subset A^{\times}$，则存在唯一的环同态 $\varphi[S^{-1}]:R[S^{-1}]\to A$ 使下图交换.

![](../images/97be48223015d01af004af53.png)

证明 图表交换等价于

$$
[r,s]=[r,1]\cdot[1,s]\xmapsto{\varphi[S^{-1}]}\varphi(r)\varphi(s)^{-1}\in A.
$$

反过来，易证此式确实定义了环同态 $R[S^{-1}]\to A$.

引理 5.3.10 设 $S\subset R$ 为乘性子集, $0\notin S$, 则 $[r,s]\in R[S^{-1}]$ 可逆当且仅当存在 $r_{1}\in R$ 使得 $rr_{1}\in S$.

证明 若 $rr_{1}\in S$ 则 $[r,s][r_{1}s,rr_{1}]=1$. 反之设存在 $[r',s']$ 使得 $[r,s][r',s']=1$, 则存在 $t\in S$ 使得 $trr'=tss'$, 因而 $r(tr')\in S$. $\square$

原环 $R$ 的部分信息可能在局部化过程中丢失. 由 (5.5) 可知

$$
\ker[R\to R[S^{-1}]]=\{r\in R:\exists s\in R,sr=0\}.
$$

我们希望取尽可能大的 $S$ 使得 $R[S^{-1}]$ 是 $R$ 的扩环. 前述讨论自然引向以下结果.

引理 5.3.11 设 $S\subset R$ 为乘性子集, $0\notin S$. 则局部化态射 $R\to R[S^{-1}]$ 是单射当且仅当 $S$ 不含零因子. 另一方面, $R\smallsetminus\{0\}$ 中的所有非零因子构成 $R$ 的乘性子集, 相应的局部化记为

$$
R\hookrightarrow\text{Frac}(R),
$$

而 $\text{Frac}(R)$ 称为 $R$ 的全分式环.

当 $R$ 是整环时, $\text{Frac}(R)$ 无非是对 $S:=R\smallsetminus\{0\}$ 的局部化; 此时由引理 5.3.10 知 $\text{Frac}(R)$ 是域: 事实上 $r\neq0$ 时 $[r,s]^{-1}=[s,r]$; 称此为 $R$ 的分式域.

例 5.3.12 整数环 $\mathbb{Z}$ 的分式域同构于 $\mathbb{Q}$: 将 $[r,s]\in\text{Frac}(R)$ 映至 $r/s$ 即可.

<!-- page 172 -->

下面研究局部化对理想的影响. 给定乘性子集 $S,0\notin S$. 对任意理想 $I\subset R$, 定义

$$
I[S^{-1}]:=\{[r,s]:r\in I,s\in S\}\subset R[S^{-1}].
$$

由 $R[S^{-1}]$ 的环结构定义, 易证 $I[S^{-1}]$ 事实上是由 $I$ 在 $R\to R[S^{-1}]$ 下的像所生成的理想. 另一方面, 据 (5.1) 可得理想间的映射

$$
J\mapsto I:=\{r\in R:[r,1]\in J\}\tag{5.6}
$$

其中 $J$ 是 $R[S^{-1}]$ 的理想, 而右式无非是 $J$ 对 $R\to R[S^{-1}]$ 的原像. 兹考察

$\{I:R$ 的理想$\}\xrightarrow{I\mapsto I[S^{-1}]}\{J:R[S^{-1}]$ 的理想$\}.$

今断言上图按 $\overset{(\rightleftharpoons)}{\sqcup}$ 之合成是 id: 显然 $I\leftarrow J$ 蕴涵 $I[S^{-1}]\subset J$, 另一方面, 对任意 $[r,s]\in J$ 皆有 $[r,1]=[r,s][s,1]\in J$, 故 $r\in I$, 于是 $J\subset I[S^{-1}]$. 由此可见 $I\mapsto I[S^{-1}]$ 为满而 (5.6) 为单. 然而若不限定所论的理想, 则上图按 $\overset{(\rightleftharpoons)}{\sqcup}$ 合成未必是 id, 从以下证明可以窥见端倪.

命题 5.3.13 令 $S$ 为 $R$ 的乘性子集, $0\notin S$.

1. 对任意理想 $I$, 等式 $I[S^{-1}]=R[S^{-1}]$ 成立当且仅当 $I\cap S\neq\varnothing$.

2. 映射 $I\mapsto I[S^{-1}]$ 诱导出双射

$$
\{I\in\operatorname{Spec}R:I\cap S=\varnothing\}\xrightarrow{1:1}\operatorname{Spec}R[S^{-1}],
$$

其逆是前述之 (5.6).

3. 上述双射保持包含关系：$I_{1}\subset I_{2}\iff I_{1}[S^{-1}]\subset I_{2}[S^{-1}]$.

证明 由于 $1\in R[S^{-1}]$ 对应到形如 $[r,s]$ 并存在 $t\in S$ 使 $tr=ts\in S$ 的等价类, 立得第一条断言.

现在设 $I\in\operatorname{Spec}R$, $I\cap S=\varnothing$. 则在 $R[S^{-1}]$ 中

$$
[r_{1},s_{1}][r_{2},s_{2}]\in I[S^{-1}]\iff r_{1}r_{2}\in I\iff(r_{1}\in I\text{ 或 }r_{2}\in I),
$$

故 $I[S^{-1}]$ 为素理想. 它对 $R\to R[S^{-1}]$ 的原像等于

$$
\{r\in R:\exists a\in I,s\in S,\quad[r,1]=[a,s]\}\in\mathrm{Spec}\,R\quad\because\text{引理 5.3.2;}
$$

此集可进一步改写为 $\{r\in R:\exists s\in S,rs\in I\}$, 由于 $S$ 与素理想 $I$ 不交, 此原像无非是

<!-- page 173 -->

$I$. 配合先前的讨论, 这就证明了 $I\mapsto I[S^{-1}]$ 在素理想层面是双射. 关于包含关系的断言是显然的. $\square$

前述双射又可表作

$$
\text{Spec }R[S^{-1}]=\text{Spec }R\smallsetminus\{I\in\text{Spec }R:I\cap S\neq\varnothing\}.
$$

若视素谱 $\mathrm{Spec}R$ 为某种意义下的“空间”，不妨设想 $R\mapsto R[S^{-1}]$ 的效果是在 $\mathrm{Spec}R$ 中隐去与 $S$ 有交的“点”，这就解释了局部化一词的由来。篇幅所限，这里还不能详细展开素谱的几何意涵。

例 5.3.14 取定 $\mathfrak{p}\in\operatorname{Spec}R$，则 $S:=R\setminus\mathfrak{p}$ 为乘性子集。由前述双射知 $R_{\mathfrak{p}}:=R[S^{-1}]$ 的素理想一一对应于 $R$ 中包含于 $\mathfrak{p}$ 的素理想，而 $\mathfrak{p}[S^{-1}]=\mathfrak{p}R_{\mathfrak{p}}$ 是 $R_{\mathfrak{p}}$ 唯一的极大理想，尽管相应的 $\mathfrak{p}\in\operatorname{Spec}R$ 未必极大。这是交换环论的常用技巧。

# 5.4 间奏: Möbius 反演

Möbius 反演公式是组合学与数论中的基本工具。之所以专辟一节讨论，有三重目的：一是迅速地补全我们需要的情形，二是演示环论的一种有趣应用，三则是说明如何从高观点梳理经典的 Möbius 反演公式，将之阐述为偏序集中的一套计数手段。本节将取法 [37, §§3.7–3.8]，以代数工具演绎 Möbius 反演的基本理路。

定义 5.4.1 若非空偏序集 $(P,\leq)$ 中对任意 $x\leq y$，子集 $[x,y]:=\{z\in P:x\leq z\leq y\}$ 皆有限，则称 $(P,\leq)$ 为局部有限偏序集.

对于局部有限的 $(P,\leq)$, 定义环 $(I(P,\leq),+,\star)$ 如下.

◇ 它作为加法群由所有函数 $f:\{(x,y)\in P^{2}:x\leq y\}\to\mathbb{Q}$ 构成，加法为 $(f+g)(x,y)=f(x,y)+g(x,y)$;

◇ 乘法定为 $(f\star g)(x,y)=\sum_{z:x\leq z\leq y}f(x,z)g(z,y);$

◇ 乘法幺元 $\delta\in I(P,\leq)$ 为

$$
\delta(x,y)=\begin{cases}1,&x=y\\0,&x<y\end{cases}
$$

这是数学中常用的符号记法, 称为 Kronecker 的 $\delta$.

局部有限确保 $I(P,\leq)$ 的乘法是良定的. 环公理的验证毫无困难, 例如乘法结合律成立的缘由就和矩阵乘法情形如出一辙; 细节留给读者. 如在定义中容许函数取值在任意域 $\mathbb{k}$ 中, 便得到所谓 $\mathbb{k}$ 上的关联代数; 域上代数的概念将在 §7.1 介绍, 这里按下不表.

翻转序关系得到的 $(P,\geq)$ 依然是局部有限偏序集. 细观乘法定义可知

$$
I(P,\geq)=I(P,\leq)^{\text{op}}.\tag{5.7}
$$

<!-- page 174 -->

引理 5.4.2 设 $(P,\leq)$ 局部有限, 对任意 $f\in I(P,\leq)$, 以下陈述等价:

$\diamond f$ 有乘法左逆元,

◇ 对每个 $x\in P$ 皆有 $f(x,x)\neq0$,

◇$f$有乘法右逆元.

特别地，在环 $I(P,\leq)$ 中左可逆 $\iff$ 可逆 $\iff$ 右可逆.

证明 公式 $g\star f=\delta$ 展开后无非是

$$
g(x,x)f(x,x)=1,\quad x\in P
$$

$$
g(x,y)f(y,y)=-\sum_{x\leq z<y}g(x,z)f(z,y),\quad x,y\in P,\ x<y.
$$

因而此式成立蕴涵 $\forall xf(x,x)\neq0$; 反之, 当 $\forall xf(x,x)\neq0$ 时上式唯一地定义了 $g(x,y)$ 使得 $g\star f=\delta$. 由此可见 $f$ 左可逆等价于 $f(x,x)\neq0$. 考虑 $(P,\geq)$ 并利用 (5.7) 便得到右可逆的情形. $\square$

对于局部有限偏序集 $(P,\leq)$, 定义

$$
\zeta=\zeta_{P}\in I(P,\leq),\quad\forall x\leq y,\zeta(x,y)=1,
$$

$$
\mu=\mu_{P}\in I(P,\leq),\quad\mu:=\zeta^{-1}.
$$

此处 $\zeta$ 的可逆性由引理 5.4.2 保证. 我们也称函数 $\mu$ 为 $(P,\leq)$ 的 Möbius 函数 $\mu$. 性质 $\mu\star\zeta=\delta=\zeta\star\mu$ 展开了无非是

$$
\sum_{z\in[x,y]}\mu(x,z)=\delta(x,y)=\sum_{z\in[x,y]}\mu(z,y).\tag{5.8}
$$

回顾引理 5.4.2 证明中的递归公式, 还能进一步导出 $\mu$ 取值在 $\mathbb{Z}$. 这对后续应用是要紧的.

命题 5.4.3 (Möbius 反演公式 (Gian-Carlo Rota, 1964)) 设 $(A,+)$ 为交换群. 设偏序集 $(P,\leq)$ 满足

$\forall x\in P,\quad\{y\in P:y\leq x\}$ 有限,

则 $(P,\leq)$ 为局部有限偏序集；并且对任意函数 $f,g:P\to A$，有

$$
\forall x,\quad g(x)=\sum_{y\leq x}f(y)\iff\forall x,\quad f(x)=\sum_{y\leq x}g(y)\mu(y,x).
$$

<!-- page 175 -->

证明 条件显然蕴涵 $(P,\leq)$ 局部有限, 且断言中的和式皆有限. 如第一式成立, 则

$$
\begin{aligned}\sum_{y\leq x}g(y)\mu(y,x)&=\sum_{z\leq y\leq x}f(z)\mu(y,x)\\&=\sum_{z\leq x}\left(\sum_{z\leq y\leq x}\mu(y,x)\right)f(z).\end{aligned}
$$

同理，如第二式成立则

$$
\sum_{y\leq x}f(y)=\sum_{z\leq x}\left(\sum_{z\leq y\leq x}\mu(z,y)\right)g(z).
$$

代入 $\mathbb{Z}$ 中的等式 (5.8) 立得断言.

例 5.4.4 (色多项式) 试问如何用一个有 q 种颜色的色盘为一份地图上色, 使得相邻的区/县颜色相异? 下图是兰州市的例子, 我们也一并给出图论的改述.

![](../images/3a5a2334253a3321654ab27a.png)

*★ 图源: Wikimedia Commons, 蓝线为黄河.*

若用顶点对应区县，相邻者以边相连，那么原问题就等价于为一个有限平面图 $\Gamma$ 的每个顶点上色（$q$ 种选择），使得每条边的两端不同色。如此则可探讨任意有限图的着色。称这种着色方式为“恰当”的。

记 $\Gamma$ 的所有恰当着色方式的个数为 $M_{\Gamma}(q)$. 为了计数, 先不管着色是否恰当, 则着色方式恰有 $q^{V(\Gamma)}$ 种, 其中 $V(\Gamma)$ 为顶点或者说区县的个数. 我们称 $\Gamma'$ 是 $\Gamma$ 的子地图, 如果 $\Gamma'$ 是从 $\Gamma$ 合并若干行政区划得到的, 或从图论角度看就是缩并, 记为 $\Gamma'\leq\Gamma$. 如是则使 $\Gamma$ 的全体子地图对 $\leq$ 构成有限偏序集. 于是看出

$$
q^{V(\Gamma)}=\sum_{\Gamma'\leq\Gamma}M_{\Gamma'}(q);
$$

诚然, 对任何一种地图着色, 总能合并相邻的同色区县使之变为恰当的. 现在应用命题

<!-- page 176 -->

5.4.3 导出

$$
M_{\Gamma}(q)=\sum_{\Gamma'\leq\Gamma}q^{V(\Gamma')}\mu(\Gamma',\Gamma).
$$

视 $q$ 为变元, 则整系数多项式 $M_{\Gamma}(q)$ 给出图 $\Gamma$ 的一个代数不变量, 称为 $\Gamma$ 的色多项式, 这是 Birkhoff 研究四色问题时引入的. 在统计物理学中, $M_{\Gamma}(q)$ 对应于反铁磁 $q$-态 Potts 模型的配分函数在零温极限的情形; 见 [40].

下一步是推导经典的 Möbius 反演, 仍需几道工序.

引理 5.4.5 设 $(P_{1},\leq),\ldots,(P_{n},\leq)$ 为局部有限偏序集。赋予积集 $P:=\prod_{i=1}^{n}P_{i}$ 序结构 $(x_{i})_{i=1}^{n}\leq(y_{i})_{i=1}^{n}\iff\forall i x_{i}\leq y_{i}$，则 $(P,\leq)$ 依然是局部有限偏序集，其 Möbius 函数为

$$
\mu_{P}(x,y)=\prod_{i=1}^{n}\mu_{P_i}(x_{i},y_{i}),\quad x=(x_{i})_{i},\ y=(y_{i})_{i}\in P
$$

证明 极易看出 $(P,\leq)$ 是局部有限偏序集. 剩下工作是对如上定义的 $\mu_{P}$ 验证 (5.8), 这可以归结为 P 上的求和公式

$$
\sum_{\substack{z=(z_i)_i\in P\\x\leq z\leq y}}=\sum_{x_1\leq z_1\leq y_n}\cdots\sum_{x_n\leq z_n\leq y_n}.
$$

尚需一个毫不困难的推广．考虑一族局部有限的偏序集 $(P_{i},\leq)_{i\in I}$．假定对“几乎所有的”下标 $i$ (确切地说, 至多有限个下标除外)，我们取定了元素 $\mathring{x}_{i}\in P_{i}$．定义所谓受限积 $P:=\prod'_{i}P_{i}$ 为

$$
\left\{(x_{i})_{i}\in\prod_{i\in I}P_{i}:\text{对几乎所有 }i,\text{ 有 }x_{i}=\mathring{x}_{i}\right\}
$$

此处 $\prod_{i}'P_{i}$ 继承 $\prod_{i}P_{i}$ 的积偏序: $(x_{i})_{i}\leq(y_{i})_{i}\iff\forall i x_{i}\leq y_{i}$. 那么 $(P,\leq)$ 仍然局部有限, 而且 Möbius 函数的表法照旧

$$
\mu_{P}(x,y)=\prod_{i}\mu_{P_i}(x_{i},y_{i})
$$

对几乎所有 $i$ 都有 $x_{i}=y_{i}=\mathring{x}_{i}$ 而 $\mu_{P_i}(\mathring{x}_{i},\mathring{x}_{i})=1$，乘积因之有限。欲证上式仅须对每个 $x\leq y$ 验证 (5.8)，然而该式中仅涉及使得 $x_{i},y_{i}\neq\mathring{x}_{i}$ 的有限多个下标 $i$，问题立刻化约到有限积的情形。现在可以阐述经典的 Möbius 反演公式。

<!-- page 177 -->

例 5.4.6 考虑全序集 $(\mathbb{Z}_{\geq0},\leq)$, 它当然使得 $\{y:y\leq x\}$ 对每个 $x$ 皆为有限集. 取

$$
\mu(n,m):=\begin{cases}1,&n-m=0\\-1,&n-m=-1,\\0,&\text{其它情形.}\end{cases}
$$

不待计算立见 (5.8) 成立. 此即所求的 Möbius 函数. 在此特例下, 请读者将命题 5.4.3 的反演公式翻译为一望可知的计数原理.

例 5.4.7 (A. F. Möbius, 1832) 现在赋予 $\mathbb{Z}_{\geq1}$ 整除偏序: 定义 $n\prec m\iff n\mid m$; 同样地, $\{y:y\prec x\}$ 对每个 $x$ 都有限, 因为每个正整数仅有有限多个因子. 正整数的唯一分解给出偏序集的同构 (即保序双射):

$$
\begin{array}{c}\prod_{p:\text{素数}}^{\prime}(\mathbb{Z}_{\geq0},\leq)\xrightarrow{\sim}(\mathbb{Z}_{\geq1},\prec)\\ (n_{p})_{p}\longmapsto\prod_{p:\text{素数}}p^{n_p},\end{array}
$$

左端实际是之前解释过的受限积, 取 $\mathring{x}_{p}=0$. 因此 $\prod_{p}p^{n_p}$ 有限, 映射是良定的. 根据引理 5.4.5 的受限积版本, $(\mathbb{Z}_{\geq1},\prec)$ 的 Möbius 函数 $\mu$ 表作

$$
\begin{aligned}\mu\left(\prod_{p}n_{p},\prod_{p}m_{p}\right)&=\prod_{p:\text{素数}}\mu_{(\mathbb{Z}_{\geq0},\leq)}(n_{p},m_{p})\\&=\begin{cases}\prod_{p:\text{素数}}(-1)^{n_p-m_p},&\forall p\quad n_{p}-m_{p}\geq-1,\\0,&\exists p\quad n_{p}-m_{p}<-1.\end{cases}\end{aligned}
$$

记 $\mu(n):=\mu(1,n)$，则 $\mu(d,n)=\mu(n/d)$，而上式给出直截了当的描述

$\mu(n)=\begin{cases}(-1)^{(n\text{的素因子个数})},&n\text{无平方因子}\neq1,\\0,&\text{其它情形.}\end{cases}$

对于交换群 $(A,+)$ 及任意函数 $f,g:\mathbb{Z}_{\geq1}\to A$，命题 5.4.3 化作

$$
\forall n,g(n)=\sum_{d|n}f(d)\iff\forall n,f(n)=\sum_{d|n}g(d)\mu\left(\frac{n}{d}\right).
$$

此即熟知的 Möbius 反演公式, 实践中又分为 (a) 加性情形: $A$ 取为 $\mathbb{Z}$, $\mathbb{C}$ 等加法群, 以及 (b) 乘性情形: $A$ 取为 $\mathbb{Q}^{\times}$ 或非零有理多项式 $\mathbb{Q}(X)^{\times}$ 等乘法群. 但理论框架并无二致.

<!-- page 178 -->

现在来考虑一个初等应用. 对于任意 $n\in\mathbb{Z}_{\geq1}$, 熟知的 Euler 函数 $\varphi(n):=|(\mathbb{Z}/n\mathbb{Z})^{\times}|$ 无非是计算所有 $\leq n$ 而与 $n$ 互素的正整数个数. 以下等式恒成立:

$$
\sum_{d|n}\varphi(d)=n,\quad(5.9)\sum_{d|n}d\mu\left(\frac{n}{d}\right)=\varphi(n).
$$

第一式的一种解释如下：将 $n$ 个有理数 $\frac{1}{n},\ldots,\frac{n}{n}$ 全化作最简分数，则 $\varphi(d)$ 正好是其中分母化为 $d$ 的元素个数；应用 Möbius 反演立得第二式。这些都是初等数论中熟知的性质。

# 5.5 环的极限与完备化

本节中出现的 $I$ 皆为非空集或非空范畴. 我们将按照直积, $\varprojlim$ 和 $\varinjlim$ 的顺序解说, 顺带引入点集拓扑的语言来讨论完备化.

定义 5.5.1 设 $\{R_{i}:i\in I\}$ 为一族环. 其直积 $\prod_{i\in I}R_{i}$ 在加法群的层次与定义 4.3.1 相同, 我们在 $\prod_{i\in I}R_{i}$ 上定义乘法运算为

$$
(r_{i})_{i\in I}\cdot(s_{i})_{i\in I}=(r_{i}\cdot s_{i})_{i\in I}.
$$

换言之, $\prod_{i\in I}R_{i}$ 同时是乘法幺半群的直积, 其幺元是 $(1_{R_i})_{i\in I}$. 易证 $\prod_{i\in I}R_{i}$ 满足环的公理.

对每个 $j\in I$, 投影映射 $(r_{i})_{i\in I}\mapsto r_{j}$ 是 $\prod_{i\in I}R_{i}$ 到 $R_{j}$ 的环同态. 环直积及其投影同态在环范畴中也满足泛性质 (对照引理 4.3.2), 证明与幺半群情形相同, 此处略去.

定理 5.5.2 (中国剩余定理) 设 $R$ 为环, $I_{1},\ldots I_{n}$ 为一族理想. 假设对每个 $i\neq j$ 皆有 $I_{i}+I_{j}=R$, 则环同态

$$
\varphi:R\longrightarrow\prod_{i=1}^{n}R/I_{i},
$$

$$
r\longmapsto(r\bmod I_{i})_{i=1}^{n}
$$

诱导出环同构 $R/(\bigcap_{i=1}^{n}I_{i})\to\prod_{i=1}^{n}R/I_{i}$.

连带地，$\varphi$ 也诱导群同构 $(R/(\bigcap_{i=1}^{n}I_{i}))^{\times}\to\prod_{i=1}^{n}(R/I_{i})^{\times}$.

证明 显然 $\ker(\varphi)=\bigcap_{i=1}^{n}I_{i}$, 仅须证明 $\varphi$ 是满的. 取定 $1\leq i\leq n$, 对每个 $j\neq i$ 存在 $r_{j}\in I_{i}$ 和 $s_{j}\in I_{j}$ 使得 $r_{j}+s_{j}=1$. 以下的连乘积 $\prod_{j}$ 约定为按 $j=1,2,\ldots$ 循序相乘:

<!-- page 179 -->

展开 $1=\prod_{j\neq i}(r_{j}+s_{j})$ 并分离 $s:=\prod_{j}s_{j}\in\prod_{j\neq i}I_{j}$ 与其余诸项之和 $r\in I_{i}$, 遂得

$$
1=r+s\in I_{i}+\prod_{j\neq i}I_{j}.
$$

因此 $y_{i}:=s$ 在 $R/I_{j}$ ($j\neq i$) 中的像是 0, 在 $R/I_{i}$ 中的像是 1. 由于对任意 $x_{1},\ldots,x_{n}\in R$ 有

$$
\varphi(x_{1}y_{1}+\cdots+x_{n}y_{n})=(x_{i}\bmod I_{i})_{i=1}^{n},
$$

故 $\varphi$ 确为满射.

现于定理中取 $R=\mathbb{Z}$，$I_{i}=a_{i}\mathbb{Z}$，其中 $a_{i}\geq1$；如置 $a$ 为 $a_{1},\ldots,a_{n}$ 的最小公倍数，则 $\bigcap_{i=1}^{n}I_{i}=a\mathbb{Z}$。定理的条件相当于 $a_{1},\ldots,a_{n}$ 两两互素，而结论是说 $\mathbb{Z}/a\mathbb{Z}\rightsquigarrow\prod_{i=1}^{n}\mathbb{Z}/a_{i}\mathbb{Z}$。这是中国剩余定理在初等数论中的面貌。

今将证明环范畴 Ring 中存在非空的 $\varprojlim$。下面沿用 §2.7 的符号，考虑函子 $\beta:I^{\mathrm{op}}\to\mathsf{Ring}$，其中 $I$ 是小范畴（见约定 2.1.4）。为了符号方便，不妨就假定 $I$ 实际是一个小的非空偏序集 $(I,\leq)$，而 $\beta$ 对应到环族 $\{R_{i}=\beta(i)\}_{i\in I}$ 及同态族 $\{\varphi_{ij}=\beta(j\to i):R_{i}\to R_{j}\}_{i\geq j}$，后者须满足相容条件

$$
i\geq j\geq k\implies\varphi_{jk}\varphi_{ij}=\varphi_{ik}:R_{i}\to R_{k}.
$$

下面构造极限 $\varprojlim\alpha=\varprojlim_{i\in I}R_{i}$, 其手法与群的情形 §4.10 是一贯的.

命题 5.5.3 定义 $\prod_{i\in I}R_{i}$ 的子环

$$
\varliminf_{i\in I}R_{i}:=\left\{(r_{i})_{i\in I}\in\prod_{i\in I}R_{i}:\forall i\geq j,\varphi_{ij}(r_{i})=r_{j}\right\}.
$$

则 $\varprojlim_{i\in I}R_{i}$ 连同投影同态族 $(p_{j}:\varprojlim_{i\in I}R_{i}\to R_{j})_{j\in I}$ 满足如下泛性质：对任意环 $S$ 及同态族 $(q_{j}:S\to R_{j})_{j\in I}$，若图表

![](../images/848e74bcafb730e9ec43dc4c.png)

对 $I$ 中每个 $i\geq j$ 皆交换, 则存在唯一环同态 $\varphi:S\to\varprojlim_{i\in I}R_{i}$ 使下图对每个 $j\in I$ 皆交换:

![](../images/a5bd52b2f31cde7b4d1f775d.png)

<!-- page 180 -->

证明 由于每个 $\varphi_{ij}$ 都是环同态, 易见 $\underleftarrow_{i}R_{i}$ 为 $\prod_{i\in I}R_{i}$ 的子环. 图表交换相当于说对每个 $s\in S$ 皆有 $\varphi(s)=(q_{i}(s))_{i\in I}$, 后者落在 $\underleftarrow_{i}R_{i}$ 中当且仅当 $(S,q_{i})$ 满足命题中的交换性条件. 这就唯一给出了 $\varphi$.

对于一般的小范畴 $I$，极限 $\varprojlim\beta\subset\prod_{i\in\mathrm{Ob}(I)}\beta(i)$ 的构造方法完全类似。现在转向其特例完备化，假设 $(I,\leq)$ 为滤过偏序集（定义 1.2.3）。

定义 5.5.4 (环的完备化) 设 $R$ 为环, $(\mathfrak{a}_{i})_{i\in I}$ 为一族 $R$ 的双边真理想, 使得 $i\geq j$ 蕴涵 $\mathfrak{a}_{i}\subset\mathfrak{a}_{j}$, 从而导出商映射 $\varphi_{ij}:R/\mathfrak{a}_{i}\to R/\mathfrak{a}_{j}$. 相应的极限 $\varprojlim_{i\in I}R/\mathfrak{a}_{i}$ 称作 $R$ 对 $(\mathfrak{a}_{i})_{i\in I}$ 的完备化.

从商同态族 $R\to R/\mathfrak{a}_{i}$ 导出自然的环同态 $\iota:R\to\varprojlim_{i}R/\mathfrak{a}_{i}$, 其核是 $\bigcap_{i}\mathfrak{a}_{i}$; 以 $R/\ker(\iota)$ 代 $R$, 总能化约到 $\ker(\iota)=\{0\}$ 的情形, 以下不妨如是假设.

令 $\mathfrak{A}_{j}$ 表 $\varprojlim_{i}R/\mathfrak{a}_{i}\to R/\mathfrak{a}_{j}$ 的核, 即

$$
\mathfrak{A}_{j}=\left\{(r_{i})_{i\in I}\in\underset{i}{\varprojlim}R/\mathfrak{a}_{i}:i\leq j\implies r_{i}=0\right\}.
$$

兹引进拓扑环的概念：这意谓一个环兼有拓扑空间结构，而环的加法，取负和乘法皆连续；特别地，拓扑环对加法构成拓扑交换群．现在赋予每个 $R/\mathfrak{a}_{i}$ 离散拓扑，则 $\varprojlim_{i\in I}R/\mathfrak{a}_{i}$ 无非是对加法群 $R$ 及 $\{\mathfrak{a}_{i}\}_{i\in I}$ 作定义 4.10.8 的完备化．因而 $(\varprojlim_{i}R_{i},+)$ 成为完备 Hausdorff 拓扑群，理想族 $\{\mathfrak{A}_{i}\}_{i\in I}$ 给出 0 处的邻域基．进一步，$\varprojlim_{i}R_{i}$ 成拓扑环：乘法连续性是下述性质的直接推论

$$
(j,k\geq i)\implies\mathfrak{A}_{j}\cdot\mathfrak{A}_{k}\subset\mathfrak{A}_{i}.
$$

若每个 $R/\mathfrak{a}_{i}$ 皆为有限环, 则从引理 4.10.4 知 $\varprojlim_{i}R/\mathfrak{a}_{i}$ 是紧的.

注记 5.5.5 令 $\hat{R}:=\varprojlim_{i}R/\mathfrak{a}_{i}$. 就拓扑观点看, 这里的构造相当于令 $(\mathfrak{a}_{i})_{i\in I}$ 为 $0\in R$ 的一组邻域基, 使 $R$ 成 Hausdorff 拓扑环 (见 (4.10)), 再仿照 §4.10 作环 $R$ 的完备化 $\hat{R}$. 一如群的情形, 环的完备化意谓一个连续环同态 $\iota:R\to\hat{R}$, 由以下性质刻画 (精确到唯一同构):

CO.1 $\iota:R\to\iota(R)$ 为同胚,

CO.2 $\iota$ 的像稠密,

CO.3 $\hat{R}$ 是完备的 Hausdorff 拓扑环.

实践中常取定一个双边理想 $\mathfrak{a}$，考虑全序集 $I=(\mathbb{Z}_{\geq0},\leq)$ 和 $\mathfrak{a}_{i}=\mathfrak{a}^{i+1}$；此时 $R$ 上的拓扑称为 $\mathfrak{a}$-进拓扑。如果存在 $\mathfrak{a}$ 使得 $R$ 带 $\mathfrak{a}$-进拓扑，我们则称 $R$ 带有进制拓扑，这是一类常见的拓扑环。留意到 $\mathfrak{a}$ 的选取并不唯一：读者可以验证对任意 $k\in\mathbb{Z}_{\geq1}$，由 $\mathfrak{a}^{k}$ 和 $\mathfrak{a}$ 确定的进制拓扑是一样的。

例 5.5.6 考虑环 $R=\mathbb{Z}$ 及其理想族 $\mathfrak{a}_{i}:=p^{i+1}\mathbb{Z}$, 其中 $p$ 是取定的素数. 相应的完备化

<!-- page 181 -->

$\mathbb{Z}_{p}$ 称为 $p$-进整数环, 它是 $\mathbb{Z}$ 对其 $p\mathbb{Z}$-进拓扑 (今后简称 $p$-进拓扑) 的完备化.

例 5.5.7 取集合 $I:=\mathbb{Z}_{>1}$，并以整除性定义滤过偏序：$N\prec N'\iff N\mid N'$，此时有商同态 $\mathbb{Z}/N'\mathbb{Z}\to\mathbb{Z}/N\mathbb{Z}$。相应的完备化 $\hat{\mathbb{Z}}:=\varprojlim_{N}\mathbb{Z}/N\mathbb{Z}$ 称作 Prüfer 环。事实上 $\hat{\mathbb{Z}}\simeq\prod_{p}\mathbb{Z}_{p}$，其中 $p$ 取遍素数。缘由如下：$N$ 有唯一的素因子分解 $N=\prod_{p}p^{v_p(N)}$，对任意 $N\prec N'$ 皆有交换图表

![](../images/fd42ffdb910cba0ca370bf71.png)

其中横向同构来自中国剩余定理, 纵向是商同态. 左右比较完备化得 $\prod_{p}\mathbb{Z}_{p}\rightsquigarrow\hat{\mathbb{Z}}$.

环 $\mathbb{Z}_{p}$ 是完备化的典型. 鉴于其应用之广, 以下将进一步探讨 $\mathbb{Z}_{p}$ 的性质, 同时演示交换环论中的一些基本技巧. 首先, 观察到 $\varprojlim$ 的构造蕴涵

$$
\begin{aligned}p^{n+1}\mathbb{Z}_{p}&=\{(x_{i})_{i\geq0}:x_{i}\in p^{n+1}\cdot\mathbb{Z}/p^{i+1}\mathbb{Z}\}\\&=\{(x_{i})_{i\geq0}:i\leq n\implies x_{i}=0\}=\ker\left[\mathbb{Z}_{p}\xrightarrow{p_{n}}\mathbb{Z}/p^{n+1}\mathbb{Z}\right].\end{aligned}
$$

从而 $\mathbb{Z}_{p}/p^{n+1}\mathbb{Z}_{p}\rightsquigarrow\mathbb{Z}/p^{n+1}\mathbb{Z}$. 这也蕴涵 $p\mathbb{Z}_{p}$ 是极大理想. 此外留意到 $p$ 在 $\mathbb{Z}_{p}$ 中非零因子: 如果 $(x_{i})_{i}\neq0$, 取 $n$ 使得 $x_{n-1}\neq0$, 则必有 $x_{n}\notin p^{n}\mathbb{Z}/p^{n+1}\mathbb{Z}$, 从而 $px_{n}\neq0$.

对任意 $x=(x_{i}\in\mathbb{Z}/p^{i+1}\mathbb{Z})_{i\geq0}\in\mathbb{Z}_{p}$, 由以上观察可以定义

$$
v_{p}(x):=\sup\{n:x\in p^{n}\mathbb{Z}_{p}\}=\inf\{n:x_{n}\neq0\}.
$$

函数 $v_{p}:\mathbb{Z}_{p}\to\mathbb{Z}_{\geq0}\sqcup\{\infty\}$ 称为 $p$-进赋值.

命题 5.5.8 对任意素数 $p$, 以下性质成立.

1. $\mathbb{Z}_{p}$ 是整环, 而且 $v_{p}(x)=\infty\iff x=0$.

2. 对任意 $x,y\in\mathbb{Z}_{p}$

$$
v_{p}(xy)=v_{p}(x)+v_{p}(y),
$$

$$
v_{p}(x+y)\geq\min\{v_{p}(x),v_{p}(y)\},\quad(第三角不等式).
$$

3. 元素 $x\in\mathbb{Z}_{p}$ 可逆当且仅当 $v_{p}(x)=0$.

4. $\mathbb{Z}_{p}$ 是主理想环, 其非零理想皆为 $p^{n}\mathbb{Z}_{p}=\{x\in\mathbb{Z}_{p}:v_{p}(x)\geq n\}$ 的形式.

<!-- page 182 -->

证明 记 $W:=\mathbb{Z}_{p}$. 之后的论证仅需要定义 $v_{p}(x)=\sup\{n:x\in p^{n}W\}$ 和业已经观察过的性质: (a) $W\to\varprojlim_{n\geq0}W/p^{n+1}W$; (b) $p$ 在 $W$ 中不是零因子; (c) $W/pW$ 是域.

首先, $v_{p}(x)=\infty$ 等价于 $x\in\bigcap_{n\geq0}p^{n+1}W$, 然而 (a) 蕴涵此时 $x=0$. 接着证明 $W$ 为整环: 若 $x,y\in W$ 皆非零, 由前一步可假设 $x=p^{v_p(x)}x'$, $y=p^{v_p(y)}y'$ 满足于 $x',y'\notin pW$, 再由 (b) 知问题化为证 $x'y\neq0$. 然而 $W/pW$ 是域故 $x'y\notin pW$, 特别地 $x'y\neq0$.

下面证明 $v_{p}$ 的两条性质. 同样置 $x=p^{v_p(x)}x'$ 和 $y=p^{v_p(y)}y'$. 不妨设 $v_{p}(x)\geq v_{p}(y)$, 则 $x+y\in p^{v_p(y)}W$ 故 $v_{p}(x+y)\geq\min\{v_{p}(x),v_{p}(y)\}$. 又从 $x'y'\notin pW$ 可导出 $v_{p}(xy)=v_{p}(x)+v_{p}(y)$.

令 $x\in W^{\times}$，考虑其模 $pW$ 的像可知 $v_{p}(x)=0$。相反地，假设 $x\in W\smallsetminus pW$，由 (c) 知存在 $a\in W$ 使得 $ax\equiv1\pmod{pW}$。因此不妨假设 $x\equiv1\pmod{pW}$。置 $x=1-t$，$v_{p}(t)\geq1$。在 Hausdorff 拓扑环 $W$ 中有等式

$$
x(1+t+\cdots+t^{N})=(1-t)(1+t+\cdots+t^{N})=1-t^{N+1}.
$$

当 $N\to\infty$ 时右式趋近于 1. 如能证明 $y_{N}:=1+t+\cdots+t^{N}$ 亦收敛, 则其极限给出 $x^{-1}$. 为此, 仅需观察到对于 $N'\geq N$, 和式 $y_{N'}$ 中 $t^{N}$ 以后的项不影响它模 $p^{N}W$ 的类.

最后证明关于理想的断言. 假设 $I$ 是 $W$ 中的非零理想. 定义 $n:=\min\{v_{p}(x):x\in I\}$，于是 $I\subset p^{n}W$. 取非零元 $x=p^{n}y\in I$ 满足 $v_{p}(x)=n$，于是 $y$ 必可逆，从而 $p^{n}W=xW\subset I$. 明所欲证. $\square$

环 $\mathbb{Z}_{p}$ 对乘性子集 $\{1,p,p^{2},\ldots\}$ 的局部化 $\mathbb{Z}_{p}[\frac{1}{p}]=:\mathbb{Q}_{p}$ 称为 $p$-进数域. 由以上对可逆元的刻画知 $\mathbb{Q}_{p}=\mathrm{Frac}(\mathbb{Z}_{p})$, 其非零元可以唯一地表作 $p^{a}t$ 的形式, 其中 $t\in\mathbb{Z}_{p}^{\times}$ 而 $a\in\mathbb{Z}$. 同时赋值 $v_{p}$ 在 $\mathbb{Q}_{p}$ 上有自然延拓: $v_{p}(p^{a}t)=a$; 请读者验证命题 5.5.8 的不等式在 $\mathbb{Q}_{p}$ 上仍旧成立. 另一方面, $\mathbb{Q}_{p}$ 也可以视为域 $\mathbb{Q}$ 对赋值 $v_{p}|_{\mathbb{Q}}$ 的完备化, 一步到位地构造, 这点将在 §10.3 作细致讨论.

下面转向 $\varinjlim$ 的研究. 考虑小范畴 $I$ 及函子 $\alpha:I\to\mathbf{Ring}$. 我们即将为滤过的 $I$ 定义极限 $\varinjlim\alpha$ (定义 2.7.6). 应用中 $I$ 往往是滤过偏序集, 不过为突出滤过条件的作用, 我们将不厌其烦地处理一般情形. 且先回忆对 $I$ 中的每个态射 $f:i\to j$, 都有相应的环同态 $\alpha(f):\alpha(i)\to\alpha(j)$.

假设 $I$ 滤过. 在例 2.7.5 中, 我们业已在 $\bigsqcup_{i\in\operatorname{Ob}(I)}\alpha(i)$ 上以 (2.11) 定义了等价关系 $\sim$, 从而将 $\mathsf{Set}$ 中的 $\varinjlim\alpha$ 实现为相应的商集 $\bigsqcup_{i\in\operatorname{Ob}(I)}\alpha(i)/\sim$; 对每个 $j\in\operatorname{Ob}(I)$ 皆有映射

$$
\iota_{j}:\alpha(j)\to\bigsqcup_{i\in\text{Ob}(I)}\alpha(i)\xrightarrow{\text{商映射}}\underbrace{\lim}\alpha.
$$

<!-- page 183 -->

今将往证商集 $\varinjlim\alpha$ 上具有唯一的环结构使得对每个 $f:j\to j',$

$$
\alpha(j)\xrightarrow[\begin{array}{c}\lim_{\alpha}\alpha\\\longrightarrow\end{array}]{\alpha(f)}\alpha(j')\qquad(5.10)
$$

皆是 Ring 中的交换图表.

我们沿用构造集合的滤过极限时的符号. 定义 $\underset{\cdot}{\lim}\alpha$ 的环结构如下: 对其中任两个等价类 $[r_{i}]$, $[r'_{j}]$, 按滤过范畴定义总能找到从 $i,j$ 到某个 $k\in\mathrm{Ob}(I)$ 的箭头以及 $r_{k},r'_{k}\in\alpha(k)$ 使得 $[r_{i}]=[r_{k}]$ 且 $[r'_{j}]=[r'_{k}]$. 在 (5.10) 中取 $f=\mathrm{id}:k\to k$ 可知 $[r_{i}][r'_{j}]$ 的定义只能是 $[r_{k}r'_{k}]$. 同样手法可以证明此乘法良定, 并给出环结构 (幺元为 $1\in\alpha(i)$ 的等价类, $i$ 任取) 使得 (5.10) 恒交换: 在比较种种不同选取给出的乘法时, 我们总是可以在范畴 $I$ 中走得足够 “深” 以消除所有不确定性, 这是定义 2.7.6 的要旨. 这就验证了断言.

命题 5.5.9 对滤过小范畴 $I$ 和 $\alpha:I\to\mathsf{Ring}$ 如上，环 $\varinjlim\alpha$ 连同同态族 $\iota_{j}:\alpha(j)\to\varinjlim\alpha$ 构成范畴 $\mathsf{Ring}$ 中的 $\varinjlim\alpha$.

证明 若忘掉环结构, $\varinjlim\alpha$ 作为集合是 $\alpha(i)$ 在 $\mathsf{Set}$ 中的极限. 因而对任意环 $R$ 及同态族 $(\iota'_{j}:\alpha(j)\to R)_{j\in\mathrm{Ob}(I)}$ 使得图表

![](../images/69ba24808c2d80d1a3a06fa5.png)

恒交换者, 存在唯一的集合映射 $\varphi:\underrightarrow{\lim}\alpha\to R$ 使得

![](../images/019339470bf9509510a7eb92.png)

恒交换. 事实上 $\varphi([r_{i}])=\iota'_{i}(r_{i})$，需要证明的是 $\varphi$ 为环同态. 论证与先前类似: 应用滤过范畴的条件, 再配合环同态族 $\iota'_{j}:\alpha(j)\to R$ 的性质即可, 细节留予读者. $\square$

以上皆假设 $I$ 非空, 现在补全 $I$ 是空范畴的情形. 注意到空 $\underset{\to}{\lim}$ 无非是范畴中的始对象. 从 (5.2) 及随后的讨论, 立得以下简单而重要的结果.

命题 5.5.10 整数环 $\mathbb{Z}$ 是环范畴 Ring 的始对象.

读者可能要问：环范畴里是否总有一般的小$\uwave{\lim}$？由于本章只论非零含幺环，答案

<!-- page 184 -->

是否定的：以下例子说明一对同态 $f,g:S\to S$ 的余等化子未必存在。考虑多项式环 $R=\mathbb{C}[X]$ 和 $S=\mathbb{C}$，取同态 $f:P\mapsto P(0)$ 和 $g:P\mapsto P(1)$，其中 $P\in\mathbb{C}[X]$。若有环同态 $h:S\to T$ 满足 $hf=hg$，取 $P(X)=-X$ 则有 $h(1)=h(P(0)-P(1))=0$，这与 $h(1)=1$ 矛盾。

# 5.6 从幺半群环到多项式环

读者对有理系数多项式环 $\mathbb{Q}[X]=\{a_{0}+a_{1}X+\cdots+a_{n}X^{n}:n\geq0,a_{i}\in\mathbb{Q}\}$ 理应是熟悉的, 它作为 $\mathbb{Q}$-向量空间以 $\{X^{i}:i\geq0\}$ 为基, 其间的乘法不外是幺半群 $(\mathbb{Z}_{\geq0},+)$ 上加法的改述. 若代之以一般的幺半群便得到如下推广. 以下固定环 $R$, 考察以其元素为系数的多项式.

定义 5.6.1 令 $M$ 为幺半群. 幺半群环 $R[M]$ 定义如下: 其元素是积集 $R^{M}$ 中形如 $(r_{m})_{m\in M}$ 的列, 至多仅有限多项非零; 惯常将 $(r_{m})_{m\in M}$ 形式地写作 $R$ 上的有限线性组合

$$
f=\sum_{m\in M}r_{m}m,
$$

这里的 $r_{m}$ 称为 $m$ 在 $f$ 中的系数. 分别定义 $R[M]$ 的加法和乘法为

$$
\left(\sum_{m}r_{m}m\right)+\left(\sum_{m}s_{m}m\right)=\sum_{m}(r_{m}+s_{m})m,
$$

$$
\left(\sum_{m}r_{m}m\right)\cdot\left(\sum_{m}s_{m}m\right)=\sum_{m}\left(\sum_{\substack{x,y\in M\\xy=m}}r_{x}s_{y}\right)m,
$$

易见其中每个和都仅有有限个非零项，故运算良定.

不难验证 $R[M]$ 满足环的公理, 其零元是 $0=\sum_{m}0\cdot m$, 幺元是 $1=1_{R}\cdot1_{M}$: 这里的 $1_{R},1_{M}$ 分别表 $R$ 和 $M$ 的幺元. 事实上 $R[M]$ 的乘法运算是由 $(rm)\cdot(r'm')=rr'(mm')$ 和分配律所唯一确定的 $(r,r'\in R,m,m'\in M)$. 乘法结合律仅须对形如 $rm$ 的项验证即可.

注意到幺半群环带有自然的同态

$$
\begin{array}{ccc}M&\xrightarrow{\text{幺半群}}(R[M],\cdot)&R\xrightarrow{\text{环}}R[M]\\\cup&\cup&\cup\\m&\longmapsto1\cdot m&r\longmapsto r\cdot1.\end{array}
$$

两者皆单，而且其像在 $R[M]$ 中对乘法互相交换，即 $(r\cdot1)(1\cdot m)=(1\cdot m)(r\cdot1)$ (尽管 $R$, $M$ 各自都未必交换). 这为 $R[M]$ 的构造提供了一个泛性质的解释.

<!-- page 185 -->

命题 5.6.2 幺半群环由下述泛性质刻画：对任意环 $S$，幺半群同态 $f:M\to(S,\cdot)$ 及环同态 $g:R\to S$，若 $f$ 和 $g$ 的像对 $S$ 的乘法互相交换，则存在唯一的环同态 $\varphi:R[M]\to S$，使得 $f$ 和 $g$ 分别等于 $M\to R[M]$ 和 $R\to R[M]$ 合成上 $\varphi$。

证明 唯一的取法是 $\varphi(rm)=g(r)f(m)$. 细节留给读者.

倘若读者愿提前调用 §7.1 的语汇，特别是命题 7.1.3，那么当 $R$ 交换时上述同态 $R\hookrightarrow R[M]$ 赋予 $R[M]$ 一个 $R$-代数的结构；职是之故，$R[M]$ 也称为交换环 $R$ 上的幺半群代数.

定义 5.6.3 当 $M$ 为群时, 环 $R[M]$ 称为 $M$ 在 $R$ 上的群环. 当 $R$ 交换时也称之为 $R$ 上的群代数.

群环是表示理论的基本语言. 这里先回到本节开头的楔子, 同时也是环论中最基本的构造之一: 多项式环.

定义 5.6.4 (多项式环) 对集合 $\mathcal{X}$ 取 $(\mathbf{M}(\mathcal{X}),\cdot)$ 为 $\mathcal{X}$ 上的自由交换幺半群 (定义 4.8.10, 注意: 此处改用乘法符号), 则 $R[\mathcal{X}]:=R[\mathbf{M}(\mathcal{X})]$ 称为 $R$ 上以 $\mathcal{X}$ 为变元集的多项式环, 它带有自然映射 $\mathcal{X}\to R[\mathcal{X}]$. 当 $\mathcal{X}=\{X,Y,\ldots\}$ 时也写作 $R[\mathcal{X}]=R[X,Y,\ldots]$.

当 $R$ 交换时, 也称 $R[\mathcal{X}]$ 是以 $\mathcal{X}$ 为变元集的多项式代数, 依此类推.

命题 5.6.5 以下泛性质刻画 $R[\mathcal{X}]$ 和 $\mathcal{X}\to R[\mathcal{X}]$: 对任意环 $S$, 映射 $f:\mathcal{X}\to S$ 及环同态 $g:R\to S$, 若 $f$ 和 $g$ 的像在 $S$ 中对乘法相交换, 则存在唯一的环同态 $\varphi:R[\mathcal{X}]\to S$ 使得 $f$ 和 $g$ 分别等于 $\mathcal{X}\to R[\mathcal{X}]$ 和 $R\to R[\mathcal{X}]$ 合成上 $\varphi$.

证明 这是幺半群环与 $\mathbf{M}(\mathcal{X})$ 的泛性质的嫁接.

称映射 $\mathbf{M}(\mathcal{X})\to R[\mathcal{X}]$ 的像为单项式. 对任意 $f\in R[\mathcal{X}]$, 称 $1\in\mathbf{M}(\mathcal{X})$ 在 $f$ 中的系数为 $f$ 的常数项. 注意到一些性质:

◇$R[\mathcal{X}]$ 交换当且仅当 $R$ 交换;

◇ 若 $R$ 是交换整环, 则 $R[\mathcal{X}]$ 亦然;

◇ 任意环同态 $R\to R'$ 和映射 $\mathcal{X}\to\mathcal{X}'$ 诱导出自然的同态 $R[\mathcal{X}]\to R'[\mathcal{X}']$;

◇ 对任意集合 $\mathcal{X},\mathcal{Y}$ 有自然同构 $R[\mathcal{X}][\mathcal{Y}]=R[\mathcal{Y}][\mathcal{X}]=R[\mathcal{X}\sqcup\mathcal{Y}]$.

以最后一个性质为例, 我们既可直接给出自明的同构, 也可用泛性质说明: 对任意环 $S$, 给定环同态 $\varphi:R[\mathcal{X}][\mathcal{Y}]\to S$ 相当于给定像相交换的映射 $\mathcal{Y}\to S$ 及环同态 $R[\mathcal{X}]\to S$; 对后者再应用一次泛性质, 知其无非是给定映射 $\mathcal{Y}\to S$, $\mathcal{X}\to S$ (亦即给定 $\mathcal{X}\sqcup\mathcal{Y}\to S$) 及环同态 $R\to S$, 使得三者的像对乘法交换. 这正是 $R[\mathcal{X}\sqcup\mathcal{Y}]$ 的泛性质.

定义5.6.6 (有理函数域) 若 $F$ 是域, 多项式环 $F[\mathcal{X}]$ 的分式域 $F(\mathcal{X})$ 称为 $F$ 上以 $\mathcal{X}$ 为变元集的有理函数域. 当 $\mathcal{X}=\{X,Y,\ldots\}$ 时也写作 $F(\mathcal{X})=F(X,Y,\ldots)$.

<!-- page 186 -->

一如前述的多项式, 这里的有理函数实非函数, 只是约定俗成. 稍后将看到数学分析里的幂级数 (如 $e^{X}=\sum_{n>0}X^{n}/n!$) 等也有形式的构造.

我们进一步把 $R[\mathcal{X}]$ 写明白. 回忆 $\mathbf{M}(\mathcal{X})$ 中的元素可以唯一地表成 $X_{1}^{a_1}\cdots X_{n}^{a_n}$ 的形式, 其中 $X_{1},\ldots,X_{n}\in\mathcal{X}$ 而 $a_{1},\ldots,a_{n}\geq0$ (不计顺序). 因而 $R[\mathcal{X}]$ 中的元素是形如 $X_{1}^{a_1}\cdots X_{n}^{a_n}$ 的“单项式”的线性组合 (以 $R$ 为系数); 这确乎是多项式的抽象版本, 变元集正是 $\mathcal{X}$. 以下专门考察 $\mathcal{X}=\{X_{1},\ldots,X_{n}\}$ 的情形, 此时 $R[\mathcal{X}]=R[X_{1},\ldots,X_{n}]$ 为 $n$ 元多项式环; 元素用经典的记号 $f=f(X_{1},\ldots,X_{n})$ 表之. 环 $R[X_{1},\ldots,X_{n}]$ 中的元素表作

$$
f=\sum_{a_1,\ldots,a_n\in\mathbb{Z}_{\geq0}}c_{a_1,\ldots,a_n}X_{1}^{a_1}\cdots X_{n}^{a_n}.
$$

下标稍嫌繁杂, 我们顺势引进方便的多重指标符号

$$
\boldsymbol{a}:=(a_{1},\ldots,a_{n}),\quad a_{1},\ldots,a_{n}\in\mathbb{Z}_{\geq0},
$$

$$
|\boldsymbol{a}|:=a_{1}+\cdots+a_{n},
$$

$$
c_{\boldsymbol{a}}:=c_{a_1,\ldots,a_n},
$$

$$
\mathbf{X}^{\mathbf{a}}:=X_{1}^{a_1}\cdots X_{n}^{a_n}.
$$

准此，定义多项式 $f$ 的全次数为 $\deg f:=\max\{|a|:|c_{a}|\neq0\}$. 如果 $f$ 满足于 $c_{a}\neq0\iff|a|=m$，则称 $f$ 是 $m$ 次齐次多项式.

对多重指标 $\boldsymbol{a}=(a_{1},\ldots,a_{n})$, $\boldsymbol{b}=(b_{1},\ldots,b_{n})$, 置 $\boldsymbol{a}+\boldsymbol{b}:=(a_{1}+b_{1},\ldots,a_{n}+b_{n})$, 那么 $R[X_{1},\ldots,X_{n}]$ 中的乘法化成简练的形式

$$
\left(\sum_{\boldsymbol{a}'}c'_{\boldsymbol{a}'}\boldsymbol{X}^{\boldsymbol{a}'}\right)\cdot\left(\sum_{\boldsymbol{a}''}c''_{\boldsymbol{a}''}\boldsymbol{X}^{\boldsymbol{a}''}\right)=\sum_{\boldsymbol{a}}\underbrace{\left(\sum_{\boldsymbol{a}'+\boldsymbol{a}''=\boldsymbol{a}}c'_{\boldsymbol{a}'}c''_{\boldsymbol{a}''}\right)\boldsymbol{X}^{\boldsymbol{a}}}_{\text{有限和}}.\tag{5.11}
$$

当 $n=1$, 我们回到熟知的单变元多项式环 $R[X]$. 形如 $X^{n}+a_{n-1}X^{n-1}+\cdots+a_{0}\in R[X]$ 的多项式 ($n\geq1$) 称为首一多项式. 微积分学中的求导运算可以形式地定义在 $R[X]$ 上.

# 命题 5.6.7 映射

$$
\partial:R[X]\longrightarrow R[X]
$$

$$
f(X)=\sum_{k\geq0}a_{k}X^{k}\longmapsto f'(X):=\sum_{k\geq1}ka_{k}X^{k-1}
$$

满足于

◇$(rf+sg)^{\prime}=rf^{\prime}+sg^{\prime}$, 其中 $r,s\in R$ 而 $f,g\in R[X]$;

◇ Leibniz 律: $(fg)'=fg'+f'g$.

<!-- page 187 -->

证明 直接验证.

在多变元情形 $R[X_{1},\ldots,X_{n}]$ 可以对每个变元求偏导 $\partial_{i}:=\frac{\partial}{\partial X_{i}}$, 方式是显然的.

定义5.6.8 (形式幂级数与 Laurent 级数) 定义 $n$ 元形式幂级数环 $R[\![X_{1},\ldots,X_{n}]\!]$ 为 $R[X_{1},\ldots,X_{n}]$ 对理想族

$$
\mathfrak{a}_{i}:=\langle X_{1},\ldots,X_{n}\rangle^{i},\quad\mathfrak{a}_{1}\supset\mathfrak{a}_{2}\supset\cdots,
$$

的完备化; 按 §5.1 的定义,

$$
\langle X_{1},\ldots,X_{n}\rangle=\{f\in R[X_{1},\ldots,X_{n}]:\text{常数项}=0\}.
$$

另一方面，假设 $R$ 交换并取 $R[\![X]\!]$ 的乘性子集

$$
S:=\{\boldsymbol{X}^{\boldsymbol{a}}:|\boldsymbol{a}|\geq0\}.
$$

则 $R[\![X_{1},\ldots,X_{n}]\!]$ 对 $S$ 的局部化记为 $R(\!(X_{1},\ldots,X_{n}\!))$, 称作 $R$ 上的 $n$ 元形式 Laurent 级数环.

注记 5.6.9 不难递归地证明 $\mathfrak{a}_{i}$ 的元素皆为 $\{\boldsymbol{X}^{\boldsymbol{a}}:|\boldsymbol{a}|\geq i\}$ 中元素以 $R$ 为系数的线性组合. 形式幂级数环的元素一般定义为形如

$$
\sum_{\boldsymbol{a}}c_{\boldsymbol{a}}\boldsymbol{X}^{\boldsymbol{a}},\quad c_{\boldsymbol{a}}\in R
$$

的无穷和; 这里不要求任何收敛性, 故曰 “形式”. 其加法 (逐系数相加) 和乘法 (参看 (5.11)) 运算都和多项式情形类似, 兹不赘述. 以下说明这般定义的环无非就是 $R[\![X_{1},\ldots,X_{n}]\!]$.

先观察到商映射给出加法群的同构

$$
R_{<i}:=\left\{\sum_{|\boldsymbol{a}|<i}c_{\boldsymbol{a}}\boldsymbol{X}^{\boldsymbol{a}}:c_{\boldsymbol{a}}\in R\right\}\xrightarrow{\sim}R[X_{1},\ldots,X_{n}]/\mathfrak{a}_{i},\quad i\geq0.
$$

在此同构下，商同态 $R[X_{1},\ldots,X_{n}]/\mathfrak{a}_{i+1}\twoheadrightarrow R[X_{1},\ldots,X_{n}]/\mathfrak{a}_{i}$ 等同于截断映射 $\tau_{<i}:R_{<i+1}\to R_{<i}$ (即舍弃 $|\boldsymbol{a}|=i$ 的项)；留意到 $\tau_{<0}=0$ . 由此得出同构

$$
\varprojlim_{i\geq1}R_{<i}\xrightarrow{\sim}\left\{\text{无穷和 }\sum_{a}c_{a}X^{a}\right\}
$$

$$
(f_{i})_{i\geq1}\longmapsto\sum_{i\geq1}(f_{i}-\tau_{<i-1}(f_{i})),
$$

<!-- page 188 -->

其逆为

$$
\sum_{\boldsymbol{a}}c_{\boldsymbol{a}}\boldsymbol{X}^{\boldsymbol{a}}\longmapsto(f_{i})_{i\geq1},\quad f_{i}:=\sum_{|\boldsymbol{a}|<i}c_{\boldsymbol{a}}\boldsymbol{X}^{\boldsymbol{a}}.
$$

可直接验证两边的环结构在同构下相匹配.

由此亦可看出局部化 $R((X_{1},\ldots,X_{n}))$ 相当于在无穷和 $\sum_{a}c_{a}X^{a}$ 中容许在至多有限个项中 $a_{1},\ldots,a_{n}$ 可取负整数值. 这正是复变函数论中亚纯函数在有限阶极点附近的 Laurent 展开式.

同于多项式情形, 我们称 $f=\sum_{a}c_{a}X^{a}$ 中的系数 $c_{0}=c_{(0,\ldots,0)}$ 为 $f$ 的常数项.
命题 5.6.10 形式幂级数 $f\in R[X_{1},\ldots,X_{n}]$ 可逆当且仅当其常数项 $c_{0}$ 在 $R$ 中可逆.
作为推论, 若 $R$ 为域且 $n=1$ (即单变元情形), 则 $R((X))$ 无非是 $R[X]$ 的分式域; 请读者对照 $\mathbb{Q}_{p}$ 的情形.

证明 考虑对理想 $\mathfrak{a}_{1}=\langle X_{1},\ldots,X_{n}\rangle$ 的商同态 $R[\![X_{1},\ldots,X_{n}]\!]\to R$，它将 $f$ 映至 $c_{0}$。故 $f$ 可逆蕴涵 $c_{0}\in R^{\times}$。下面证明其逆命题。假设 $f$ 的常数项可逆，以 $c_{0}^{-1}f$ 代 $f$，可化约到 $f\in1+\mathfrak{a}_{1}$ 的情形。后续论证类似于命题 5.5.8 的证明：置 $a:=1-f$，$a\in\mathfrak{a}_{1}$。在 Hausdorff 拓扑环 $R[\![X_{1},\ldots,X_{n}]\!]$ 中有等式

$$
(1-a)^{-1}=1+a+a^{2}+\cdots\quad(\text{收敛级数}),
$$

故 $f$ 可逆.

最后假设 $R$ 交换. 多项式 $f\in R[X,Y,\ldots\ldots]$ 可在任意点 $(x,y,\ldots)\in R\times R\times\cdots$ 上取值, 记为 $f(x,y,\ldots)$ 或 $\mathrm{ev}_{(x,y,\ldots\ldots)}(f)$, 办法是在表达式中代入 $X=x$, $Y=y$ 等等. 推而广之, 考虑以 $\mathcal{X}$ 为变元集的多项式, 设 $R\to R'$ 是交换环的同态, 命题 5.6.5 之泛性质蕴涵: 对任意映射 $\sigma:\mathcal{X}\to R'$, 存在唯一的同态 $\mathrm{ev}_{\sigma}:R[\mathcal{X}]\to R'$ 满足 $\forall X\in\mathcal{X}$, $\mathrm{ev}_{\sigma}(X)=\sigma(X)$. 这相当于视 $\sigma$ 为空间 $(R')^{\mathcal{X}}$ 中的点, 对多项式 $f\in R[\mathcal{X}]$ 在该点求值. 这就给出环同态

$$
\begin{array}{r l} \mathrm{ev}: R[\mathcal{X}] & \longrightarrow \{\text{映射}(R')^{\mathcal{X}} \to R'\} \\ f & \longmapsto [\sigma \mapsto \mathrm{ev}_{\sigma}(f)], \end{array}\tag{5.12}
$$

右侧的环结构来自函数的逐点加法和乘法，乘法幺元为常值函数 1。简单起见取恒等同态 $R'=R$，那么同态 ev 将一个多项式 $f\in R[\mathcal{X}]$ 映至相应的多项式函数 $R^{\mathcal{X}}\to R$。多项式与多项式函数一般来说是不同的概念。举例明之，取 p 为素数，$R=\mathbb{Z}/p\mathbb{Z}$ 而 $\mathcal{X}=\{X\}$ 为独点集，则多项式 $f(X)=X^{p}-X$ 在 R 上恒取零值（这是初等数论中的 Fermat 小定理，见注记 9.3.2），然而 f 作为 $(\mathbb{Z}/p\mathbb{Z})[X]$ 的元素非零，于是 (5.12) 非单。

另一方面, 以下命题表明当 $R$ 为无穷整环时, 其上的多项式与多项式函数是一

<!-- page 189 -->

回事.

命题 5.6.11 当 $R$ 为无穷整环时, (5.12) 中的 ev (取 $R'=R$) 是单同态.

证明 须说明 $ev(f)=0\Longrightarrow f=0$ 。因为 $f$ 只涉及 $\mathcal{X}$ 中有限多个变元，问题化约到有限元情形 $R[\mathcal{X}]=R[X_{1},\ldots,X_{n}]$；以下对 $n\geq1$ 递归地论证。当 $n=1$ 时，因为域 $\text{Frac}(R)$ 上多项式的根数不超过次数，断言得证。当 $n\geq2$ 时，将 $f\neq0$ 写作

$$
f=\sum_{i=0}^{m}f_{i}(X_{1},\ldots,X_{n-1})X_{n}^{i},\quad f_{i}\in R[X_{1},\ldots,X_{n-1}],f_{m}\neq0.
$$

于是存在 $(r_{1},\ldots,r_{n-1})\in R^{n-1}$ 使 $f_{m}(r_{1},\ldots,r_{n-1})\neq0$. 因之 $f(r_{1},\ldots,r_{n-1},X)\in R[X]$ 非零多项式, 从而非零函数. 证毕. $\square$

注记 5.6.12 现在回到一般框架, 给定环同态 $\phi:R\to R^{\prime}$. 对于 $R^{\prime}$ 中的一族元素 $\mathcal{E}=\{s_{x}\}_{x\in\mathcal{X}}$ (视同映射 $\sigma:\mathcal{X}\to R^{\prime}$), 环同态 $\mathrm{ev}_{\sigma}:R[\mathcal{X}]\to R^{\prime}$ 的像记为 $R[\mathcal{E}]$, 它是 $R^{\prime}$ 的子环, 称为 $\{s_{x}\}_{x}$ 在 $R$ 上生成的子环. 当 $\mathcal{X}=\{1,\ldots,n\}$ 时将之简记为 $R[s_{1},\ldots,s_{n}]$, 由下述形式的元素构成

$$
f(s_{1},\ldots,s_{n}):=\text{ev}_{(s_1,\ldots,s_n)}(f)=\sum_{\boldsymbol{a}}\phi(c_{\boldsymbol{a}})s_{1}^{a_1}\cdots s_{n}^{a_n},
$$

其中 $f=\sum_{\boldsymbol{a}}c_{\boldsymbol{a}}X^{\boldsymbol{a}}\in R[X_{1},\ldots,X_{n}].$

局部化的符号 $R[S^{-1}]$ 和此处类似, 实属有意为之, 缘由就留给读者琢磨了.

# 5.7 唯一分解性

本节探讨整环 $R$ 中元素的乘积分解，聚焦于整环中的整除性，以及如何将元素表成不可约元的乘积。数论中的经典案例是 $R=\mathbb{Z}$，或者推而广之，$R$ 是某些由代数整数构成的环，如例 5.7.8 的 Gauss 整数环。这些问题曾有力地推动了交换环论的发展。唯一分解性质在代数几何学中也扮演要角，它反映代数方程的零点集上一些较精密的几何性质。

在整环 $R$ 中定义整除关系 $x\mid y\iff(\exists a\in R,y=ax)\iff\langle y\rangle\subset\langle x\rangle$. 留意到 $x,y$ 相互整除当且仅当它们差一个 $R^{\times}$ 中元素. 在整除性问题中 $R^{\times}$ 显然不起作用, 故我们引进商幺半群 $\mathcal{P}:=(R\setminus\{0\})/R^{\times}$. 如不另外申明, 本节以 $\mathring{x}\in\mathcal{P}$ 标记 $x\in R\setminus\{0\}$ 的像, 这只是临时的符号. 易见整除性赋予 $\mathcal{P}$ 偏序:

$$
\mathring{y}\leq\mathring{x}\iff x\mid y.
$$

<!-- page 190 -->

如果 $x,y\in R$ 在 $\mathcal{P}$ 中有上确界 $\mathring{d}$ (定义 1.2.2), $d\in R$ 是其原像, 则称 $d$ 是 $x,y$ 的最大公因子; 按上确界定义 $\mathring{d}$ 是唯一的. 若 $x,y$ 的最大公因子为 $\mathring{1}$, 则称 $x,y$ 互素.

我们以后谈及唯一分解，最大公因子等概念时，实际都是在 $\mathcal{P}:=(R\setminus\{0\})/R^{\times}$ 中考虑. 又因为 $\mathring{x}=\mathring{y}\iff\langle x\rangle=\langle y\rangle$，所以 $\mathcal{P}$ 的元素可等同于 $R$ 的主理想.

定义 5.7.1 整环 $R$ 中的非零元 $r$ 称为不可约的, 如果 $r\notin R^{\times}$ 而且在 $R$ 中 $d\mid r$ 蕴涵 $\langle d\rangle=\langle r\rangle$ 或 $d\in R^{\times}$. 不可约性仅取决于 $r$ 在 $\mathcal{P}$ 中的像. 如果 $\mathcal{P}$ 的每个元素 $\mathring{r}$ 都能写成

$$
\mathring{r}=\prod_{i=1}^{n}\mathring{p}_{i},\quad n\in\mathbb{Z}_{\geq0}
$$

其中 $\mathring{p}_{i}\in\mathcal{P}$ 不可约, 而且 $\{\mathring{p}_{1},\ldots,\mathring{p}_{n}\}$ (计重数但不计顺序) 是唯一的, 则称 $R$ 为唯一分解环; 称 $\mathring{p}_{1},\ldots,\mathring{p}_{n}$ (或其原像 $p_{1},\ldots,p_{n}\in R$) 是 $\mathring{r}$ (或其原像 $r\in R$) 的不可约因子.
约定 $n=0\iff\mathring{r}=1$.

众所周知 $\mathbb{Z}$ 是唯一分解环, 这一事实也称作算术基本定理. 在唯一分解环中若 $a|b$ 而 $b\neq0$, 那么将 $a$ 和 $b/a$ 的不可约分解相乘便得到 $b$ 的不可约分解; 作为推论, $a$ 的不可约因子 (计重数) 构成 $b$ 的不可约因子的子集, 而精确到 $R^{\times}$, 任意 $b\in R\setminus\{0\}$ 只有有限多个因子.

如果整环 $R$ 中的非零元 $p$ 满足 $p\notin R^{\times}$ 而且 $p\mid ab\iff(p\mid a)\vee(p\mid b)$，则称 $p$ 是素元. 我们先作些初步观察:

◇ 元素 $p$ 是素元当且仅当 $\langle p\rangle$ 是素理想.

◇ 素元必不可约：若有分解 $p=ab$ 则不妨设 $p\mid a$，因此 $a,p$ 相互整除，$b\in R^{\times}$。其逆对一般整环不成立。

唯一分解环中任两个元素 $x,y\neq0$ 总有最大公因子. 进一步, 此环的不可约元 $p$ 皆为素元: 若 $(p\nmid a)\wedge(p\nmid b)$, 那么 $a,b$ 的不可约分解相乘后仍不含 $p$, 故有 $p\nmid ab$.

◇ 命 $\mathcal{P}_{0}$ 为 $R$ 中所有 $\neq R$ 的主理想的集合, 配备偏序 $\subset$, 则元素 $p\in R\smallsetminus\{0\}$ 不可约当且仅当 $\langle p\rangle$ 在 $\mathcal{P}_{0}$ 中是极大元.

diamond 在唯一分解环中，$\mathcal{P}_{0}$ 中的无穷升链 $\langle a_{1}\rangle\subset\langle a_{2}\rangle\subset\cdots$ 必须“稳定化”，具体地说，存在 $m\geq1$ 使得 $\langle a_{m}\rangle=\langle a_{m+1}\rangle=\cdots$。这是由于精确到 $R^{\times}$，每个 $a_{i}$ 只能有有限多个因子。此性质称为偏序集 $\mathcal{P}_{0}$ 的升链条件。

◇反过来说，若 $\mathcal{P}_{0}$ 满足升链条件如上，那么任意非零元 $r\in R$ 都能分解为不可约元的积。设若不然，则有分解 $r=r_{1}r'$，$r_{1}=r_{2}r''$ 等等，使得 $r',r'',\ldots\notin R^{\times}$，故 $\langle r_{1}\rangle\subsetneq\langle r_{2}\rangle\subsetneq\cdots$ 以至于无穷，矛盾。

◇ 如果 $R$ 中的不可约元皆为素元, 例如唯一分解环, 那么不可约分解满足定义 $5.7.1$ 中的唯一性. 理路同于算术基本定理的证明: 假若 $\mathcal{P}$ 中有两个不可约分解

<!-- page 191 -->

$\mathring{p}_{1}\cdots\mathring{p}_{m}=\mathring{q}_{1}\cdots\mathring{q}_{n}$, 则由素性知存在 $j$ 使得 $p_{1}\mid q_{j}$, 由不可约性知 $\langle p_{1}\rangle=\langle q_{j}\rangle$.

于是等式两边可以消掉 $\mathring{p}_{1}=\mathring{q}_{j}$, 如是反复以推导唯一性.

于是我们得到唯一分解环的另一种刻画.

# 命题 5.7.2 整环 R 是唯一分解环的充要条件是

◇ 在 $R$ 中所有 $\neq R$ 的主理想构成的偏序集 $(\mathcal{P}_{0},\subset)$ 满足升链条件;

◇$R$ 中的不可约元皆是素元.

证明 业已说明唯一分解环满足所列条件. 反之, 上述讨论表明 $\mathcal{P}_{0}$ 的升链条件保证不可约分解存在, 不可约元为素元则保证唯一性. $\square$  
元是同义词.

局部化保持唯一分解性.

命题 5.7.3 设 $S$ 是唯一分解环 $R$ 的乘性子集, $0\notin S$, 则 $R[S^{-1}]$ 也是唯一分解环.

证明 因 $R[S^{-1}]\hookrightarrow\text{Frac}(R)$ 故 $R[S^{-1}]$ 为整环. 现将 $R$ 中的不可约元 $p$ 划作两类. (i) $p$ 整除某个 $S$ 中元素; 依引理 5.3.10, 这等价于 $p$ 在 $R[S^{-1}]$ 中可逆. (ii) $p$ 不整除 $S$ 中任一元素; 此时 $p$ 在 $R[S^{-1}]$ 中不可约, 证明如下. 首先它的像不可逆. 其次设 $p=\frac{r}{s}\cdot\frac{r'}{s'}$, 则 $p$ 为素元故 $ss'p=rr'$ 蕴涵 $p|r$ 或 $p|r'$; 不妨设 $p|r$, 则从 $1=\frac{r/p}{s}\cdot\frac{r'}{s'}$ 可见 $\frac{r'}{s'}$ 在 $R[S^{-1}]$ 中可逆.

给定非零元 $\frac{r}{s}\in R[S^{-1}]$. 在 $R$ 中作不可约分解 $\mathring{r}=\prod_{i=1}^{m}\mathring{p}_{i}\cdot\prod_{j=1}^{n}\mathring{q}_{j}$, 其中 $p_{i},q_{j}$ 分属 (i), (ii) 两类不可约元. 那么 $\prod_{j=1}^{n}\mathring{q}_{j}$ 就给出 $\frac{\mathring{s}}{s}$ 的不可约分解. 另外 $\langle q_{j}\rangle$ 是素理想且不交 $S$; 命题 5.3.13 说明 $\langle q_{j}\rangle[S^{-1}]=q_{j}R[S^{-1}]$ 也是素理想. 按稍早的讨论, 这就确保 $R[S^{-1}]$ 中不可约分解的唯一性. $\square$

现在着手将唯一分解性推广到主理想环上.

引理 5.7.4 对于主理想环 R 中的理想升链

$$
\mathfrak{a}_{1}\subset\mathfrak{a}_{2}\subset\cdots,
$$

总存在 $m\geq1$ 使得 $\mathfrak{a}_{m}=\mathfrak{a}_{m+1}=\cdots$

换言之, $R$ 的理想满足升链条件. 在定义 6.10.1 将有更加系统的研究.

证明 由于 $\mathfrak{a}=\bigcup_{i=1}^{\infty}\mathfrak{a}_{i}$ 仍为理想, 可写成 $\mathfrak{a}=\langle a\rangle$ 的形式. 取 $m$ 充分大使得 $a\in\mathfrak{a}_{m}$ 即可. ☐

定理 5.7.5 主理想环都是唯一分解环, 其中的非零素理想皆由单个不可约元生成, 因而是极大理想.

证明 鉴于唯一分解环的刻画和引理 5.7.4, 仅须证明 $R$ 中每个不可约元 $p$ 都是素元即可建立唯一分解性. 由于 $R$ 是主理想环, 不可约元的定义蕴涵 $\langle p\rangle$ 是 $R$ 的极大理想; 推论 5.3.5 蕴涵 $\langle p\rangle$ 是素理想, 于是 $p$ 是素元.

<!-- page 192 -->

判定一个环是否为主理想环并不容易. 回顾基本案例, 证明 $\mathbb{Z}$ 是主理想环的传统办法是带余除法, 我们将此办法略作推广如下.

引理 5.7.6 设 $R$ 为整环, 若存在良序集 $L$ (定义 1.2.5) 和函数 $N:R\smallsetminus\{0\}\to L$, 使得对任意 $x\in R$, $d\in R\smallsetminus\{0\}$ 都存在 $q\in R$ 使 $r:=x-qd$ 满足

$$
r=0,或者r\neq0而N(r)<N(d).
$$

则 $R$ 是主理想环, 因而也是唯一分解环. 满足此条件的 $R$ 称作 Euclid 环.

证明 以上条件是带余除法的直接推广, $r$ 扮演了余数的角色. 仿照 $R=\mathbb{Z}$ 的情形, 容易证明对任意非零理想 $\mathfrak{a}\subset R$, 若 $a\in\mathfrak{a}\smallsetminus\{0\}$ 取到最小可能的 $N(a)\in L$, 则 $\mathfrak{a}=\langle a\rangle$. 例 5.7.7 域 $\mathbb{k}$ 上的一元多项式环 $\mathbb{k}[X]$ 是主理想环. 为此取 $N$ 为次数函数 $\deg:\mathbb{k}[X]\setminus\{0\}\to\mathbb{Z}_{\geq0}$ 即可, 这相当于运用域上多项式的带余除法.

例 5.7.8 Gauss 整数环定义为

$$
\mathbb{Z}[\sqrt{-1}]:=\{x+y\sqrt{-1}:x,y\in\mathbb{Z}\quad(作为\mathbb{C}的子环).
$$

兹断言这是 Euclid 环, 因此是主理想环. 在引理 5.7.6 中取范数映射

$$
N(x+y\sqrt{-1})=|x+y\sqrt{-1}|^{2}=x^{2}+y^{2}\in\mathbb{Z}_{\geq0}.
$$

为了验证所需条件, 仅须对给定的 $x,d$ 取 $q\in\mathbb{Z}[\sqrt{-1}]$ 为复平面上距 $\frac{x}{d}$ 最近的整点, 并注意到 $|\frac{x}{d}-q|^{2}\leq\frac{1}{2^{2}}+\frac{1}{2^{2}}=\frac{1}{2}\implies N(x-qd)<N(d)$.

注意到 $\mathbb{Z}[\sqrt{-1}]$ 对共轭运算 $z\mapsto\bar{z}$ 封闭, $N(z)=z\bar{z}$ 是乘法幺半群的同态, 由此不难推得 $\mathbb{Z}[\sqrt{-1}]^{\times}=N^{-1}(\mathbb{Z}^{\times})=\{\pm1,\pm\sqrt{-1}\}$.

基于数论的考量, 一个自然的推广是考虑无平方因子的 $D\in\mathbb{Z}_{\neq0}$, 相应的二次数域 $\mathbb{Q}(\sqrt{D}):=\mathbb{Q}+\mathbb{Q}\sqrt{D}\subset\mathbb{C}$ 和包含于其中的某一类整环 $\mathfrak{o}_{D}$, 并研究其是否具唯一分解性或为主理想环. 合理的选择是取 $\mathbb{Q}(\sqrt{D})$ 中由代数整数构成的子环

$$
\mathfrak{o}_{D}:=\begin{cases}\mathbb{Z}\oplus\mathbb{Z}\sqrt{D},&D\not\equiv1\pmod{4}\\\mathbb{Z}\oplus\mathbb{Z}\cdot\frac{1+\sqrt{D}}{2},&D\equiv1\pmod{4}.\end{cases}\tag{5.13}
$$

整性是 §7.2 的主题, 先请读者动手验证 $o_{D}$ 为子环. 当 $D>0$ 时仍有许多相关问题未解. 对于 $D<0$, Heegner–Stark 定理完全确定了使 $o_{D}$ 为主理想环的 $D$:

$$
D=-1,-2,-3,-7,-11,-19,-43,-67,-163.
$$

这是更广阔的 Gauss 类数问题的一则特例. 20 世纪以降的数论发展表明, 这一大类代

<!-- page 193 -->

数/数论问题与模形式 (分析学对象) 和椭圆曲线 (几何学对象) 有极为密切的联系, 例证之一是 D. Goldfeld 对类数问题取得的重大突破, 谌向感兴趣的读者推荐他自撰的综述 [13].

且看如何用 $\mathbb{Z}[\sqrt{-1}]$ 的唯一分解性来证明数论中一个绝非显然的定理, 对 $\mathbb{Z}[\sqrt{-1}]$ 结构的进一步梳理留作习题.

定理 5.7.9 (Fermat) 素数 $p$ 能写成 $x^{2}+y^{2}$ 的形式 $(x,y\in\mathbb{Z})$ 当且仅当 $p=2$ 或 $p\equiv1$ (mod 4); 解 $(x,y)$ 在至多差一个重排和符号的意义下唯一.

证明 这是不可约元分类的一个简单结论. 任何不可约元 $\mathfrak{p}\in\mathbb{Z}[-1]$ 都整除 $N(\mathfrak{p}):=\mathfrak{p}\bar{\mathfrak{p}}\in\mathbb{Z}$，因而整除某个素数 $p\in\mathbb{Z}$，该素数唯一：若 $\mathfrak{p}$ 整除另一素数 $p'$，那么从 $p\mathbb{Z}+p'\mathbb{Z}=\mathbb{Z}$ 推出 $\mathfrak{p}\mid1$，矛盾. 不可约元的分类化约到以下问题：对于每个素数 $p$，研究它在 $\mathbb{Z}[-1]$ 中的不可约分解.

照例以 $\mathring{\xi}$ 表示 $\xi$ (非零元) $\bmod\mathbb{Z}[\sqrt{-1}]^{\times}$ 的类, 任何非零整数 $a$ 在 $\mathbb{Z}[\sqrt{-1}]$ 中可以作唯一分解

$\mathring{a}=\displaystyle\prod_{\mathring{\mathfrak{p}}}\mathring{\mathfrak{p}}^{n(\mathfrak{p})},\quad\mathfrak{p}\in\mathbb{Z}[\sqrt{-1}]:$相异不可约元,

出现的不可约因子分成两种:

$\diamond\mathring{\mathfrak{p}}\neq\mathring{\bar{\mathfrak{p}}}$, 此时 $\bar{a}=a$ 和唯一分解性蕴涵 $n(\mathfrak{p})=n(\bar{\mathfrak{p}})$;

$\diamond\bar{\mathfrak{p}}=\mathfrak{p}$, 其中 $u\in\mathbb{Z}[\sqrt{-1}]^{\times}=\{\pm1,\pm\sqrt{-1}\}$, 直接计算表明精确到 $\mathbb{Z}[\sqrt{-1}]^{\times}$, 唯二可能是 $\mathfrak{p}\in\mathbb{Z}$ 或 $\mathfrak{p}=1\pm\sqrt{-1}$.

对分解的两边取 $N$ 得 $a^{2}=\prod_{\hat{\mathfrak{p}}}N(\mathfrak{p})^{n(\mathfrak{p})}$. 今取 $a=p$ 为素数, 由 $N(\mathfrak{p})\in\mathbb{Z}_{>1}$ 知不可约分解中至多只有两个不可约元, 特别地, 对任意 $\mathfrak{q}\in\mathbb{Z}[-1]$, 等式 $p=\mathfrak{q}\bar{\mathfrak{q}}$ 蕴涵 $\mathfrak{q}$ 不可约. 特例: $2=N(1+\sqrt{-1})$ 蕴涵 $1\pm\sqrt{-1}$ 不可约.

于是 $p$ 的分解有三种互斥的情形:

$\triangleright$ 分裂 $\mathring{p}=\mathring{p}\mathring{p}$ 可约而 $\mathring{p}\neq\mathring{p}$, 此时必有 $p=p\bar{p}=N(p)$, 这是因为两边都是正整数, 可以排除可逆元 $\{\pm\sqrt{-1},\pm1\}$ 的作用.

$\triangleright$ 分歧 $\mathring{p}=\mathring{p}^{2}$ 可约, $\mathring{\overline{p}}=\mathring{p}$; 因为 $p$ 是素数, 不可能有 $\mathfrak{p}\in\mathbb{Z}$, 故可以设 $\mathfrak{p}=1\pm\sqrt{-1}$ 而 $p=N(\mathfrak{p})=2$.

▷ 惯性 $\mathring{p}=\mathring{p}$ 不可约, 适当用 $\mathbb{Z}[\sqrt{-1}]^{\times}$ 调整 $\mathfrak{p}$ 后可设 $\mathfrak{p}\in\mathbb{Z}$.

令 $\mathfrak{p}=x+\sqrt{-1}y\in\mathbb{Z}[-1]$，那么 $N(\mathfrak{p})=x^{2}+y^{2}$。综上，平方和问题 $p=x^{2}+y^{2}$ 有解当且仅当 $p=N(\mathfrak{p})$，此式成立时 $\mathfrak{p}$ 不可约，正好对应到 $p$ 分裂或分歧的情形。此时从唯一分解性（精确到 $\pm1,\pm\sqrt{-1}$ 和 $\mathfrak{p}\leftrightarrow\bar{\mathfrak{p}}$）直接推出解 $(x,y)$ 的唯一性（精确到符号和重排）。欲证的断言归结到以下性质：素数 $p$

分歧 $\iff p=2$, 分裂 $\iff p\equiv1\pmod{4}$, 惯性 $\iff p\equiv3\pmod{4}$.

分歧情形 $p=2$ 已经处理. 此外容易验证 $x^{2}+y^{2}\equiv0,1,2\pmod{4}$, 因此 $p\equiv3\pmod{4}$ 导致 $p$ 是惯性素数. 以下设 $p\equiv1\pmod{4}$. 初等数论告诉我们 $(\mathbb{Z}/p\mathbb{Z})^{\times}$ 是

<!-- page 194 -->

p-1 阶循环群; 事实上任何有限域的乘法群皆循环 (本章习题). 任取 $(\mathbb{Z}/p\mathbb{Z})^{\times}$ 的生成元 $g\bmod p$, 数论中称 $g\bmod p$ 的原根, 那么 $g^{\frac{p-1}{2}}\equiv-1\pmod{p}$, 故整数 $t:=g^{\frac{p-1}{4}}$ 满足同余式 $t^{2}+1\equiv0\pmod{p}$. 因而在 $\mathbb{Z}[\sqrt{-1}]$ 中 $p\mid(t+\sqrt{-1})(t-\sqrt{-1})$. 显然 $p\nmid(t\pm\sqrt{-1})$, 于是 $p$ 在 $\mathbb{Z}[\sqrt{-1}]$ 中可约, 从 $p\neq2$ 遂知 $p$ 分裂. $\square$

一般说来，$\{\mathrm{Euclid}\text{ 环}\}\subsetneq\{\text{主理想环}\}\subsetneq\{\text{唯一分解环}\}$，是主理想环而非 $\mathrm{Euclid}$ 环的例子参见 [46]；因而上述种种判准的效力委实有限。往后将在交换代数部分作更深入的介绍。以下着眼于唯一分解环上的多项式环。

命题 5.7.10 (一次因式检验法) 考虑唯一分解环 R 上的多项式

$$
f(X)=a_{n}X^{n}+a_{n-1}X^{n-1}+\cdots+a_{0},\quad a_{n}\neq0.
$$

若 $\alpha\in\text{Frac}(R)$ 满足 $f(\alpha)=0$ 则 $\alpha$ 可表作 $p/q$，其中 $p,q\in R$ 互素，$q\mid a_{n}$ 而 $p\mid a_{0}$.

若 $\alpha\in\text{Frac}(R)$ 满足 $f(\alpha)=0$ 则 $\alpha$ 可表作 $p/q$，其中 $p,q\in R$ 互素，$q\mid a_{n}$ 而 $p\mid a_{0}$。
特别地，若 $\alpha\in\text{Frac}(R)$ 是 $R[X]$ 中首一多项式的根，则 $\alpha\in R$；满足这条性质的整环称为整闭环.

证明 在唯一分解环中总存在互素的 $p,q$ 使得 $\alpha=p/q$. 从 $0=\sum_{i=0}^{n}a_{i}p^{i}q^{n-j}$ 可知 $q|a_{n}p^{n},p|a_{0}q^{n}$; 断言是互素性质的直接结论. $\square$

对于唯一分解环 $R$ 中的不可约元 $p$, 照例记其类为 $\mathring{p}\in(R\setminus\{0\})/R^{\times}=\displaystyle\mathcal{P}$. 定义函数 $v_{p}:R\setminus\{0\}\to\mathbb{Z}_{\geq0}$ 以使任意 $a\neq0$ 在 $(R\setminus\{0\})/R^{\times}$ 中分解为

$$
\mathring{a}=\prod_{\mathring{p}:v_p(a)\neq0}\mathring{p}^{v_p(a)},
$$

显然 $v_{p}(ab)=v_{p}(a)+v_{p}(b)$，借此可将 $v_{p}$ 延拓为群同态 $\text{Frac}(R)^{\times}\to\mathbb{Z}$. 约定 $v_{p}(0):=\infty$，则 $v_{p}(ab)=v_{p}(a)+v_{p}(b)$ 在 $\text{Frac}(R)$ 中恒成立. 不难看出 $(\forall a,v_{p}(a)=0)\iff a\in R^{\times}$.

定义5.7.11 设 $R$ 为唯一分解环, $K:=\text{Frac}(R)$ 而 $p\in R$ 为不可约元. 对任意非零多项式 $f(X)=\sum_{i=0}^{n}a_{i}X^{i}\in R[X]$ 定义

$$
v_{p}(f):=\min\{v_{p}(a_{i}):i=0,\ldots,n\}.
$$

继而定义 $K^{\times}/R^{\times}$ 的元素

$$
c_{p}(f):=\mathring{p}^{v_p(f)},\quad c(f):=\prod_{\mathring{p}:v_p(f)\neq0}c_{p}(f),
$$

引理 5.7.12 (C. F. Gauss) 对每个不可约元 $p$, 函数 $c$ 皆满足乘性 $c(fg)=c(f)c(g)$.

<!-- page 195 -->

证明 设 $f,g\in K[X]\smallsetminus\{0\}$. 置 $f=c(f)f^{b}$, $g=c(g)g^{b}$ 以化约到 $c(f)=c(g)=1$ 的情形, 此时显然有 $f,g\in R[X]$. 我们将证明对每个 $p$ 皆有 $v_{p}(fg)=0$.

对任意非零 $h\in R[X]$ 显然有 $v_{p}(h)\geq0$, 而且 $v_{p}(h)>0$ 当且仅当 $h$ 在 $R[X]/pR[X]=(R/\langle p\rangle)[X]$ 中的像为零. 由于 $\langle p\rangle$ 为素理想, $(R/\langle p\rangle)[X]$ 是整环; 代入 $h=f,g,fg$ 即得 $v_{p}(fg)=0$. $\square$

注记 5.7.13 Gauss 引理一个常用的特例如下：设 $f,g\in K[X]$ 是首一多项式，则 $fg\in R[X]\Longrightarrow f,g\in R[X]$: 这是因为首一多项式总满足 $v_{p}\leq0$, 而 $R[X]$ 的元素满足 $v_{p}\geq0$. 因此对任意 $p$ 皆有 $v_{p}(f)+v_{p}(g)=v_{p}(fg)=0$, 故 $v_{p}(f)=v_{p}(g)=0$.

定理 5.7.14 设 $R$ 是唯一分解环. 对任意 $n\geq0$, 环 $R[X_{1},\ldots,X_{n}]$ 仍是唯一分解环, 其中不可约元的分类为

(a) $f=a$, 其中 $a$ 是 $R$ 的不可约元,

(b) $c(f)=1$ 而且 $f$ 在 $K[X_{1},\ldots,X_{n}]$ 中不可约.

证明 基于自然同构 $R[X_{1},\ldots,X_{n+1}]\simeq R[X_{1},\ldots,X_{n}][X_{n+1}]$, 探讨 $n=1$ 即环 $R[X]$ 的情形即可.

置 $K:=\operatorname{Frac}(R)$. 由例 5.7.7 知 $K[X]$ 是唯一分解环. (a) 注意到 $R[X]^{\times}=R^{\times}$. 易见 $R$ 的不可约元在 $R[X]$ 中仍不可约. (b) 今考察 $K[X]$ 中满足 $c(f)=1$ 的不可约元 $f$. 假设 $f=gh$, 其中 $g,h\in R[X]$, 则不失一般性可设 $g\in R\cap K[X]^{\times}$, 而 $c(f)=1$ 蕴涵 $g\in R^{\times}$. 综之, 这两类元素都是 $R[X]$ 的不可约元. 任意非零的 $f\in R[X]$ 在 $K[X]$ 中能分解为

$$
f=ap_{1}\cdots p_{n}
$$

其中 $a\in K^{\times}$ 而 $p_{1},\ldots,p_{n}$ 是 $K[X]$ 的不可约元. 将各个 $p_{i}$ 用 $K^{\times}$ 中的元素调整, 可以假设 $c(p_{i})=1$, 这样的 $p_{i}\in R[X]$ 精确到 $R^{\times}$. 引理 5.7.12 蕴涵 $c(f)=c(a)$, 而在 $R$ 中还有唯一分解 $a=q_{1}\cdots q_{m}$. 如是得到的分解 $f=q_{1}\cdots q_{m}p_{1}\cdots p_{n}$ 至多差个 $R^{\times}$ 是唯一的. 这就说明 $R[X]$ 的唯一分解性. $\square$

例 5.7.15 设 $R$ 是唯一分解环, 定理 5.7.14 和命题 5.7.3 蕴涵 $R[X_{1},\ldots,X_{n}]$ 的局部化也是唯一分解环; 例如多变元 Laurent 多项式环 $R[X_{1}^{\pm1},\ldots,X_{n}^{\pm1}]$ 等等.

例 5.7.16 考虑任一唯一分解环 $R$ 及非零元 $X\in R$，例如多项式环 $\mathbb{Q}[X],\mathbb{Z}[X]\ni X$。对任意 $a,b\in\mathbb{Z}_{\geq1}$，记其最大公因数为 $(a,b)$，今将往证 $X^{(a,b)}-1$ 是 $X^{a}-1$ 和 $X^{b}-1$ 的最大公因子；将证明的结论其实稍强：$R$ 中理想之和 $(X^{a}-1)+(X^{b}-1)$ 等于 $(X^{(a,b)}-1)$。

(i) 如果 $a\mid b$, 由 $X^{b}-1=(X^{a}-1)(1+X^{a}+\cdots+X^{a(\frac{b}{a}-1)})$ 可知 $X^{a}-1=X^{(a,b)}-1\mid X^{b}-1$.

(ii) 注意到对交换环中的任意元素 $f,g,t$ 皆有

$$
(f)+(g)=(f)+(g+tf).
$$

<!-- page 196 -->

今设 $a<b$, $a\nmid b$. 在 $\mathbb{Z}$ 中作带余除法 $b=aq+r$ ($0<r<a$), 则

$$
X^{b}-1=X^{r}(X^{aq}-1)+(X^{r}-1).
$$

由 $X^{a}-1\mid X^{aq}-1$ 立得理想的等式 $(X^{a}-1)+(X^{b}-1)=(X^{a}-1)+(X^{r}-1)$;
而在 $\mathbb{Z}$ 中又有 $(a)+(b)=(a)+(r)$, 亦即 $(a,b)=(a,r)$. 根据辗转相除法, 或者说对 $\max\{a,b\}$ 递归, 终归能化约到情形 $(i)$.

定理 5.7.17 (Eisenstein 判准) 设 $R$ 是唯一分解环, $K:=\text{Frac}(R)$ 而 $p$ 是其中的不可约元. 若 $f=\sum_{i=1}^{n}a_{i}X^{i}\in R[X]$ 满足

◇ 存在指标 $k\leq n$ 使得 $0\leq i<k\implies p\mid a_{i}$,

$\diamond p\nmid a_{k},$

$\diamond p^{2}\nmid a_{0},$

则 $f$ 必有次数 $\geq k$ 的不可约因子. 特别地, 当 $k=n$ 时 $f$ 在 $K[X]$ 中不可约, 进一步假设 $c(f)=1$ 则 $f$ 在 $R[X]$ 中不可约.

证明 根据定理 5.7.14 在 $R[X]$ 中作分解 $f=ap_{1}\cdots p_{m}$，其中 $a\in R$ 而 $p_{1},\ldots,p_{m}$ 是满足 $c(p_{i})=1$ 的不可约多项式。我们的条件蕴涵 $p\nmid a$。记 $p_{i}$ 的常数项为 $c_{i}$，由于 $p^{2}\nmid a_{0}$，适当重排下标后可以假设

$$
p\mid c_{1},\quad p^{2}\nmid c_{1},
$$

$$
i>1\implies p\nmid c_{i}.
$$

考虑 $f$ 在环 $(R/\langle p\rangle)[X]$ 中的像, 可得等式

$$
(a\bmod p)\cdot\prod_{i=1}^{m}(p_{i}\bmod p)=\bar{a}_{k}X^{k}+高次项,\quad\bar{a}_{k}\neq0.
$$

由于 $R/\langle p\rangle$ 是整环，$a\cdot\prod_{i>1}p_{i}$ 在 $\bmod p$ 之后常数项非零，因而 $p_{1}\bmod p$ 形如

$$
\bar{b}_{h}X^{h}+高次项,\quad\bar{b}_{h}\neq0,\quad h\geq k,
$$

于是 $\deg p_{1}\geq k$, 明所欲证.

<!-- page 197 -->

# 5.8 对称多项式入门

取定交换环 $R$. 对于任意 $n\in\mathbb{Z}_{\geq1}$, 对称群 $\mathfrak{S}_{n}$ 在多项式环 $R[X_{1},\ldots,X_{n}]$ 上有自明的作用

$$
(\sigma f)(X_{1},\ldots,X_{n})=f(X_{\sigma(1)},\ldots,X_{\sigma(n)}),\quad\sigma\in\mathfrak{S}_{n},f\in R[X_{1},\ldots,X_{n}].
$$

定义

$$
\Lambda_{n}=R[X_{1},\ldots,X_{n}]^{\mathfrak{S}_n}:=\{f\in R[X_{1},\ldots,X_{n}]:\forall\sigma\in\mathfrak{S}_{n},\sigma f=f\}.
$$

易见此作用满足性质

$$
\sigma(f+g)=\sigma(f)+\sigma(g),\quad\sigma(fg)=\sigma(f)\sigma(g),\quad\sigma(1)=1
$$

因此 $\Lambda_{n}$ 是 $R[X_{1},\ldots,X_{n}]$ 的子环, 称为 $R$ 上的 $n$ 元对称多项式环, 其元素称为 $n$ 元对称多项式. 对域 $F$ 上的有理函数环也有相应的版本 $F(X_{1},\ldots,X_{n})^{\mathfrak{S}_n}$.

将 $f\in R[X_{1},\ldots,X_{n}]$ 用 §5.6 的多重指标符号展成 $\sum_{a}c_{a}X^{a}$，那么对称性等价于：若下标 $a=(a_{1},\ldots,a_{n})$ 和 $b=(b_{1},\ldots,b_{m})$ 差一个重排，则 $c_{a}=c_{b}$。留意到 $m\leq n\Longrightarrow\Lambda_{m}\subset\Lambda_{n}$。

考虑一族正整数 $\lambda_{1},\ldots,\lambda_{r}$, 其中 $1\leq r\leq n$, 不计顺序, 容许重复. 置

$$
m_{\lambda_1,\ldots,\lambda_n}:=\sum_{\boldsymbol{a}}\boldsymbol{X}^{\boldsymbol{a}},
$$

其指标 $\boldsymbol{a}$ 取遍 $(\lambda_{1},\ldots,\lambda_{r})$ 的所有不同排列. 为了得到唯一性, 今后总排定 $\lambda_{1},\ldots,\lambda_{r}$ 的顺序, 记为

$$
\lambda:=(\lambda_{1}\geq\lambda_{2}\geq\cdots\geq\lambda_{r}),\quad\lambda_{i}\in\mathbb{Z},1\leq\lambda_{i}\leq n,
$$

$$
m_{\lambda}:=m_{\lambda_1,\ldots,\lambda_r}.
$$

称 $r$ 为 $\lambda$ 的长度. 之前讨论表明所有 $f\in\Lambda_{n}$ 都能表成有限和 $f=\sum_{\lambda}r_{\lambda}m_{\lambda}$，其中的系数 $r_{\lambda}$ 是唯一确定的. 如果 $R$ 是域，这无非是说向量空间 $\Lambda_{n}$ 有一组基 $(m_{\lambda})_{\lambda}$；对于一般的 $R$，相应的概念则是自由 $R$-模（定义 6.3.1），暂时不必钻研这些术语.

以上资料 $\lambda=(\lambda_{1}\geq\cdots\geq\lambda_{r})$ 常称作分拆, 对此有格外方便的表法曰 Young 图:

<!-- page 198 -->

我们从上而下, 在第 $i$ 个横行从左而右放置 $\lambda_{i}$ 个方格, 例如

![](../images/a3bf6e87c51c9e952630ab2a.png)

等等. 容易看出如是图表与分拆 $\lambda=(\lambda_{1}\geq\cdots\geq\lambda_{r})$ 有一一对应. 使 $m_{\lambda}$ 落在 $\Lambda_{n}$ 中的充要条件是 $\lambda_{1}$ (即 Young 图的宽度) 不超过 $n$.

处理 Young 图的一般性质时宜抛开宽度限制. 此时 Young 图具备明显的“共轭”操作: 将对应于 $\lambda=(\lambda_{1}\geq\cdots)$ 的 Young 图对轴 $\setminus$ 作镜射, 所得图形依然是 Young 图; 假它在第 $i$ 个横行有 $\bar{\lambda}_{i}$ 个方格, 相应的资料记为 $\bar{\lambda}=(\bar{\lambda}_{1}\geq\cdots)$, 称 $\bar{\lambda}$ 为 $\lambda$ 的共轭. 显然 $\bar{\lambda}=\lambda$. 一例如下:

![](../images/9a9e698ef6f153cf278085e3.png)

定义 5.8.1 为分拆或 Young 图定义

▷ 支配序 记 $\mu\leq\lambda$, 如果对每个 $k$ 都有

$$
\mu_{1}+\cdots+\mu_{k}\leq\lambda_{1}+\cdots+\lambda_{k},\tag{5.14}
$$

▷ 字典序 记 $\mu\prec\lambda$, 如果存在 $k\geq1$ 使得

$$
0\leq i<k\implies\mu_{i}=\mu_{k},\quad\mu_{k}<\lambda_{k}.
$$

当 $k$ 超过 $\lambda$ (或 $\mu$) 的行数时, 约定 $\lambda_{k}=0$ (或 $\mu_{k}=0$).

命题 5.8.2 全体分拆或 Young 图对支配序 $\leq$ 构成偏序集, 对字典序 $\preceq$ 构成全序集, 而且对每个 $\lambda$, 集合 $\{\mu:\mu\leq\lambda\}$ 有限. 我们有 $\mu\leq\lambda\implies\mu\preceq\lambda$.

证明 前半部属显然. 今假设 $\mu<\lambda$, 则可取最小的 $k\geq1$ 使得 $\mu_{k}<\lambda_{k}$, 此即字典序 $\mu\prec\lambda$ 定义中的 $k$. $\square$

尽管 $\Lambda_{n}$ 中元素能唯一地表作诸 $m_{\lambda}$ 的 $R$-线性组合, 但这组基对乘法的性质并不明朗, 实用上还有些累赘. 为此我们引进如下经典对象.

<!-- page 199 -->

定义 5.8.3 (初等对称多项式) 对于 $1\leq k\leq n$，定义

$$
e_{k}:=\sum_{1\leq i_1<\cdots<i_k\leq n}X_{i_1}\cdots X_{i_n}.
$$

易见这是 $\Lambda_{n}$ 中的元素, 称为第 $k$ 个 $n$ 元初等对称多项式.

令 $e_{0}:=1$, 于是等价的刻画是

$$
\sum_{i=0}^{n}e_{i}Y^{n-i}=\prod_{i=1}^{n}(Y-X_{i}),或者
$$

$$
E(Y):=\sum_{i=0}^{n}e_{i}Y^{i}=\prod_{i=1}^{n}(1+X_{i}Y)
$$

其中 $Y$ 是额外引入的变元. 对每个分拆 $\lambda=(\lambda_{1}\geq\cdots\geq\lambda_{r})$ 定义

$$
e_{\lambda}:=e_{\lambda_1}\cdots e_{\lambda_r}
$$

这在当 $n$ 大于等于 $\bar{\lambda}$ 的长度时有意义，并且 $e_{\lambda}\in\Lambda_{n}$.

引理 5.8.4 对于任意 $\lambda=(\lambda_{1}\geq\cdots\geq\lambda_{r})$ 和 $n\geq r$, 存在一族 $a_{\lambda,\mu}\in\mathbb{Z}_{\geq0}$, 其中 $\mu\leq\lambda$, 使得

$$
e_{\bar{\lambda}}=\sum_{\mu\leq\lambda}a_{\lambda,\mu}m_{\mu},\quad a_{\lambda,\lambda}=1
$$

在 $\Lambda_{n}$ 中成立, 其中 $\mu\leq\lambda$ 意谓支配序 (5.14).

证明 按定义, 乘积 $e_{\bar{\lambda}}=e_{\bar{\lambda}_1}e_{\bar{\lambda}_2}\cdots$ 为所有单项式

$$
\left(X_{i_1}\cdots X_{i_{\bar{\lambda}_1}}\right)\left(X_{j_1}\cdots X_{j_{\bar{\lambda}_2}}\right)\cdots=X_{1}^{b_1}\cdots X_{n}^{b_n}
$$

的和, 其下标满足 $i_{1}<\cdots<i_{\bar{\lambda}_1}$, $j_{1}<\cdots j_{\bar{\lambda}_2}$ 等等. 因此有 $e_{\bar{\lambda}}=\sum_{\mu}a_{\lambda,\mu}m_{\mu}$, 其中 $a_{\lambda,\mu}\in\mathbb{Z}_{\geq0}$. 欲进一步理解 $a_{\lambda,\mu}$, 必须梳理每个变元 $X_{i}$ 在左式中出现的次数 $b_{i}$. 为此, 我们将下标 $i_{1},\ldots$ 和 $j_{1},\ldots$ 等等 (作为变元的标记) 逐列填入 $\lambda$ 的 Young 图, 如:

![](../images/200d1e2086cc2d0e2dd5cb73.png)

<!-- page 200 -->

每列数字严格递增，故 $\leq r$ 的数字只能填入前 $r$ 行，共有 $\lambda_{1}+\cdots+\lambda_{r}$ 个空位，于是对每个 $r\geq1$ 皆有 $b_{1}+\cdots+b_{r}\leq\lambda_{1}+\cdots+\lambda_{r}$。特别地，当 $(b_{1}\geq\cdots\geq b_{n})=:\mu$ 时也是如此，故支配序的定义蕴涵 $a_{\lambda,\mu}\neq0\Longrightarrow\mu\leq\lambda$。

当 $\mu=\lambda$ 时, 以上论证表明 Young 图恰有一种填法: 在第 $i$ 行置 $\lambda_{i}=b_{i}$ 个 $i$. 故 $m_{\lambda}$ 之系数 $a_{\lambda,\lambda}=1$. 明所欲证.

泛性质给出从 $n$ 元多项式环 $R[t_{1},\ldots,t_{n}]$ 到 $\Lambda_{n}$ 的同态 $\Phi$, 它映每个 $t_{i}$ 为 $e_{i}$, 而 $\Phi|_{R}=\mathrm{id}_{R}$.

定理 5.8.5 (对称多项式基本定理) 自然同态 $\Phi:R[t_{1},\ldots,t_{n}]\xrightarrow{t_{i}\mapsto e_{i}}\Lambda_{n}$ 是环同构, 因此我们无妨将 $\Lambda_{n}$ 和 $n$ 元多项式环 $R[e_{1},\ldots,e_{n}]$ 等同.

若 $F$ 为域, 则有 $F(X_{1},\ldots,X_{n})^{\mathfrak{S}_n}=F(e_{1},\ldots,e_{n})$.

证明 引理 5.8.4 和命题 5.8.2 表明 $e_{\bar{\lambda}}$ 和 $m_{\lambda}$ 之间由一个幂幺三角阵联系 (诸 $\lambda$ 以 $\preceq$ 排序). 由此知每个 $f\in\Lambda_{n}$ 都能表作有限和 $f=\sum_{\lambda}c_{\lambda}e_{\bar{\lambda}}$, 其中 $\lambda$ 取遍所有长度 $\leq n$ 的分拆, 而 $c_{\lambda}\in R$ 是唯一确定的: 这源于 $m_{\lambda}$ 的相应性质.

考虑到 $e_{\bar{\lambda}}=\prod_{i\geq1}e_{\bar{\lambda}_i}$, $e_{(0)}:=1$ 和明显的性质 $(\lambda\text{ 长度 }\leq n)\iff(\bar{\lambda}_{1}\leq n)$, 这相当于说任意 $f$ 都能唯一地表成 $e_{1},\ldots,e_{n}$ 的多项式. 这就证明了前半部.

现在设 $F$ 为域, 显见包含关系 $F(e_{1},\ldots,e_{n})\subset F(X_{1},\ldots,X_{n})^{\mathfrak{S}_n}$. 反之任一非零元 $f\in F(X_{1},\ldots,X_{n})^{\mathfrak{S}_n}$ 可表作分式 $g/h$; 取 $\tilde{h}:=\prod_{\sigma\in\mathfrak{S}_n}\sigma h$, 则 $\tilde{h},f\tilde{h}\in\Lambda_{n}$. 由此导出 $f=f\tilde{h}/\tilde{h}\in F(e_{1},\ldots,e_{n})$. 证毕. $\square$

例 5.8.6 (判别式) 显然 $\prod_{1\leq i<j\leq n}(X_{i}-X_{j})^{2}$ 属于 $\mathbb{Z}[X_{1},\ldots,X_{n}]^{\mathfrak{S}_n}$，故可记为 $\delta\in\mathbb{Z}[e_{1},\ldots,e_{n}]$。令 $F$ 为域，$x_{1},\ldots,x_{n}\in F$。考虑以 $Y$ 为变元的首一多项式 $P=\sum_{i=0}^{n}c_{i}Y^{n-i}=\prod_{i=1}^{n}(Y-x_{i})$，则其系数由 $c_{i}=e_{i}(X_{1}=x_{1},\ldots,X_{n}=x_{n})$ 确定。因此

$P\text{ 有重根}\iff\prod_{i<j}(x_{i}-x_{j})^{2}=0\iff\delta(e_{1}=c_{1},\ldots,e_{n}=c_{n})=0.$

这提供了检验重根的一种算法.

另一类常见的对称多项式是幂和. 对每个 $k\in\mathbb{Z}_{\geq0}$ 定义

$$
p_{k}:=\sum_{r=1}^{n}X_{r}^{k}\in\Lambda_{n}.
$$

定理 5.8.7 (Newton 公式) 幂和 $p_{1},\ldots,p_{n},\ldots$ 满足于

$$
\sum_{\substack{i+j=k\\0\leq i\leq n\\j\geq1}}(-1)^{j+1}e_{i}p_{j}=\begin{cases}(-1)^{k}ke_{k},&1\leq k\leq n\\0,&k>n.\end{cases}
$$

<!-- page 201 -->

证明 应用以 $Y$ 为变元的生成级数, 在 $R[Y]$ 中形式地计算

$$
P(Y):=\sum_{k\geq1}p_{k}Y^{k-1}=\sum_{r=1}^{n}\frac{X_{r}}{1-X_{r}Y},
$$

$$
E(Y):=\sum_{k=0}^{n}e_{k}Y^{k}=\prod_{r=1}^{n}(1+X_{r}Y).
$$

于焉导出 $P(-Y)=\frac{d}{dY}\log E(Y)=E'(Y)/E(Y)$. 移项展开后比较系数即可.

对于 $1\leq k\leq n$, Newton 公式将 $p_{k}$ 递归地表为 $(-1)^{k+1}ke_{k}+R[e_{1},\ldots,e_{k-1}]$ 的元素. 当 $R\supset\mathbb{Q}$ 时, 因为 $p_{1}=e_{1}$, 由此又可以递归地说明

◇ $R[p_{1},\cdots,p_{n}]=R[e_{1},\ldots,e_{n}]=\Lambda_{n},$

◇ $R[p_{1},\ldots,p_{n}]$ 可以视同 $R$ 上的 $n$ 元多项式环.

以上获得的结论与方法同等重要, 这还仅只是敲开了对称多项式理论的大门, 有心一窥堂奥的读者可参阅 [30].

# 习题

1. 证明若环 $R$ 的每个元素 $x$ 都满足 $x^{2}=x$，则 $R$ 交换. 也请尝试 $x^{3}=x$ 的情形.

2. 证明除环的素子域总包含于中心.

3. 对任意域 $\mathbb{k}$ 和 $d\in\mathbb{Z}_{\geq1}$，乘法群 $\mathbb{k}^{\times}$ 中满足 $\operatorname{ord}(z)=d$ 的元素个数不超过 $\varphi(d)$，其中 $\varphi$ 是 Euler 函数。提示可利用定理 5.2.6 证明中的分圆多项式理论：若 $\operatorname{ord}(z)=d$ 则 $\Phi_{d}(z)=0$。

4. 承上, 证明 $\mathbb{k}^{\times}$ 的有限子群必为循环群. ▶提示〉对于阶数为 $n$ 的子群 $H$, 证明逐项的不等式

$$
n=\sum_{d|n}|\{x\in H:\text{ord}(x)=d\}|\leq\sum_{d|n}\varphi(d)
$$

其中 $\varphi$ 是 Euler 函数, 再利用数论的公式 $\sum_{d|n}\varphi(d)=n$.

5. 令 $D$ 为一个特征 $p>0$ 的除环. 证明 $D^{\times}$ 的有限子群 $H$ 必为循环群; 给出特征 $0$ 时的反例. $\text{提示}$ 设 $D$ 的子域为 $\mathbb{F}_{p}=\mathbb{Z}/p\mathbb{Z}$, 证明 $\{\sum_{h\in H}a_{h}h:\forall h\in H,a_{h}\in\mathbb{F}_{p}\}$ 构成 $D$ 的有限子环, 因而为域; 反例可在例 5.2.7 的四元数环 $\mathbb{H}$ 中寻找.

6. 试对无幺元的交换环 $R$ 定义局部化：设 $S$ 非空且对乘法封闭；此时得到的 $R[S^{-1}]$ 总含幺元 $1=[t,t]$ (任选 $t\in S$)，局部化同态是 $r\mapsto[rt,t]$，而 $s\in S$ 在 $R[S^{-1}]$ 中的逆是 $[t,st]$.

7. 补全例 5.5.7 中论证, 并证明 $\prod_{p}\mathbb{Z}_{p}\overset{\sim}{\to}\hat{\mathbb{Z}}$ 是拓扑群的同态.

8. 给出全分式环构造 $R\to\text{Frac}(R)$ 满足的泛性质.

<!-- page 202 -->

9. 给定局部有限偏序集 $(P,\leq)$，证明对 $k=1,2,\ldots$，元素 $\zeta\in I(P,\leq)$ 皆满足

$$
\zeta^{k}(x,y)=\sum_{x=x_0\leq\cdots\leq x_k=y}1,
$$

$$
(\zeta-1)^{k}(x,y)=\sum_{x=x_0<\cdots<x_k=y}1,
$$

其中 $1$ 代表 $I(P,\leq)$ 的幺元, 亦即 §5.4 定义的函数 $\delta$.

10. 向给定的有限偏序集 $(P,\leq)$ 添加下界 $\hat{0}$ 和上界 $\hat{1}$, 得到的偏序集记为 $\hat{P}$. 记

$$
c_{i}:=\left|\{x_{0},\ldots,x_{i}\in\hat{P}:\hat{0}=x_{0}<\cdots<x_{i}=\hat{1}\}\right|.
$$

证明 $\mu(\hat{0},\hat{1})=\sum_{i\geq0}(-1)^{i}c_{i}$，这里 $\mu:=\mu_{\hat{P}}$。能否赋予 $\mu(\hat{0},\hat{1})$ 拓扑诠释？（参见 [37, §3.8]）$\boxed{\text{提示}}$ $\mu(\hat{0},\hat{1})=(1+(\zeta-1))^{-1}$。

11. 承上, 对 $n\geq2$ 置 $Z(P,n):=\zeta^{n}(\hat{0},\hat{1})$, 证明 $Z(P,n)=\sum_{i=2}^{n}c_{i}\binom{n-2}{i-2}$, 从而 $Z(P,s)$ 的定义能延拓到任意 $s\in\mathbb{C}$. 证明 $Z(P,1)=\mu(\hat{0},\hat{1})=\sum_{i}(-1)^{i}c_{i}$. （提示）我们有 $\binom{-1}{k}=(-1)^{k}$.

12. 考虑域 $\mathbb{k}$ 上的“分数指数”多项式集 $R:=\mathbb{k}[X,X^{1/2},\ldots,X^{1/2^n},\ldots]$, 带有自明的环结构. 证明 $R^{\times}=\mathbb{k}^{\times}$, 而且 $X\in R$ 无法分解为不可约元的积.

13. 证明多项式 $P\in\mathbb{Q}[X]$ 满足 $P(\mathbb{Z})\subset\mathbb{Z}$ 当且仅当 $P$ 形如 $\sum_{k=0}^{n}a_{k}\binom{X}{k}$，其中 $a_{0},\ldots,a_{n}\in\mathbb{Z}$ 而 $\binom{X}{k}=X(X-1)\cdots(X-k+1)/k!$；这种多项式称为整值多项式。 [提示] 利用杨辉三角的性质，对 $n:=\deg P$ 施递归。

![](../images/f749f424dc8921d688d29994.png)

14. 对于交换环 $R$ 上的齐次 $m$ 次多项式 $f\in R[X_{1},\ldots,X_{n}]$, 证明其形式偏导数满足 Euler 恒等式

$$
\sum_{i=1}^{n}X_{i}\cdot\frac{\partial f}{\partial X_{i}}=mf.
$$

试着在 $R=\mathbb{R}$ 时给出微分几何的解释. ▶提示▸当 $R=\mathbb{R}$ 时对伸缩作用 $\mathbb{R}^{\times}\times\mathbb{R}^{n}\ni(t,v)\mapsto tv\in\mathbb{R}^{n}$ 求导.

15. 延伸定理 5.7.9 的论证来刻画不定方程 $n=x^{2}+y^{2}$ 对哪些整数 $n$ 有解, 并描述解的个数.

16. 令 $\omega:=\frac{-1+\sqrt{-3}}{2}$. 验证 $\mathbb{Z}[\omega]=\mathbb{Z}\oplus\mathbb{Z}\omega$ 是 $\mathbb{C}$ 的子环, 对共轭封闭. 对付 $\mathbb{Z}[-1]$ 的技术可以沿用, 此时仍有范数映射 $N(z)=z\bar{z}$.

(i) 证明 $\mathbb{Z}[\omega]$ 是 Euclid 环并确定 $\mathbb{Z}[\omega]^{\times}$;

(ii) 修改定理 5.7.9 的论证来分类 $\mathbb{Z}[\omega]$ 中的不可约元, 精确到 $\mathbb{Z}[\omega]^{\times}$; $\boxed{\text{提示}}$ 当 $p=3$ 时分歧, $p\equiv1\pmod{3}$ 时分裂, $p\equiv2\pmod{3}$ 时惯性.

![](../images/a2d029b5e80e15d823a371a2.png)

(iii) 以此研究不定方程 $n=x^{2}+xy+y^{2}$ 的解数, 可从 $n$ 是素数的情形入手.

环 $\mathbb{Z}[\omega]$ 也称为 Eisenstein 整数环.

17. 设 $\mathbb{k}$ 为域, 证明 (i) $Z^{2}-XY$ 是 $\mathbb{k}[X,Y,Z]$ 的不可约元, 因而生成一素理想; (ii) $X,Y,Z$ 在商环 $\mathbb{k}[X,Y,Z]/(Z^{2}-XY)$ 中的像皆不可约; (iii) 考虑 $Z^{2}$ 的像的分解以说明 $\mathbb{k}[X,Y,Z]/(Z^{2}-XY)$ 非唯一分解环.

18. 当 $p$ 为素数时, 证明 $\Phi_{p}(X)=\sum_{k=0}^{p-1}X^{k}=(X^{p}-1)/(X-1)$ 在 $\mathbb{Z}[X]$ 和 $\mathbb{Q}[X]$ 中皆不可约. $\boxed{\text{提示}}$ 作变元变换 $Y:=X-1$, 用定理 5.7.17 证明 $((Y+1)^{p}-1)/Y$ 在 $\mathbb{Z}[Y]$ 中不可约.

<!-- page 203 -->

19. 设 $R$ 为整环, 证明 $n$ 阶行列式 $\det$ 作为以矩阵元 $(X_{ij})_{1\leq i,j\leq n}$ 为变元的多项式是不可约的. [提示] 若 $\det=fg$, 且设变元 $X_{11}$ 出现在 $f$ 中, 先论证 $g$ 中无形如 $X_{1j}$ 的变元, 其次论证 $g$ 中无形如 $X_{jj}$ 的变元 (否则 $X_{1j}$ 必须在 $g$ 中出现), 因而 $f$ 包含项 $X_{11}\cdots X_{nn}$, 比较次数可知 $g$ 为常数.

20. 同上, 但考虑对称 $n$ 阶方阵的行列式作为以 $(X_{ij})_{i\leq j}$ 为变元之多项式, 证其不可约.

21. 对 $n=2,3$ 的情形具体写下例 5.8.6 的判别式 $\delta$.

22. 若域 $\mathbb{k}$ 上的多项式 $\phi$ 满足于 $\phi(X+Y)=\phi(X)+\phi(Y)\in\mathbb{k}[X,Y]$, 则称 $\phi$ 为加性多项式.

(i) 证明加性多项式对加法与合成 $(\phi\circ\psi)(X)=\phi(\psi(X))$ 构成环.

(ii) 证明当 $\operatorname{char}(\Bbbk)=0$ 时, 加性多项式形如 $\phi(X)=a_{0}X$, 当 $p:=\operatorname{char}(\Bbbk)$ 为素数时它们形如 $\phi=\sum_{i=0}^{n}a_{i}X^{p^i}$, 其中 $a_{i}\in\Bbbk,n\geq0$.提示应用引理 4.5.8.

(iii) 对特征 $p>0$ 情形引入变元 $\tau$ 来定义环 $\Bbbk\{\tau\}$，其中元素写作多项式 $\sum_{i=0}^{n}a_{i}\tau^{i}$，但修改乘法使得当 $a\in\Bbbk$ 时 $\tau a=a^{p}\tau$，因而 $(a\tau^{i})(b\tau^{j})=ab^{p^i}\tau^{i+j}$ 对所有 $i,j\geq0$ 成立。证明 $\sum_{i=0}^{n}a_{i}X^{p^i}\mapsto\sum_{i=0}^{n}a_{i}\tau^{i}$ 给出从加性多项式环到 $\Bbbk\{\tau\}$ 的同构。

<!-- page 204 -->
