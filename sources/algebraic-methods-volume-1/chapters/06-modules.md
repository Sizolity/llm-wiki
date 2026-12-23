<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 205-264 | 第 6 章 模论 | engine: OXR API -->

<!-- page 205 -->

# 第六章 模论

模按纯量乘法的方式分成左右两种. 环 $R$ 上的左模 $M$ 粗看可以类比于向量空间, $M$ 本身对加法成群, 兼具 $R$ 的左纯量乘法 $R\times M\to M$. 从这个观点看, 向量空间是域上的模, 而交换群无非是 $\mathbb{Z}$-模.

模是数学中一种富于弹性，用途特别广泛的结构；例如 (a) 主理想环上的有限生成模结构定理涵摄了有限生成交换群的分类，以及线性变换的标准形理论；(b) 环 $R$ 上的模构成的范畴既是范畴论里的标准例子，又是同调代数的原初样板；(c) 模的张量积则为对称幺半范畴提供了极佳的例证．本章探讨的正合列，投射模与内射模理论如进一步发展，就导向交换环论和同调代数；而半单模和不可分模的讨论则自然地通向群和代数的表示理论．无论转向何方，张量积都是必备工具，也是初学模论的重点所在．

本章起将渐次增加范畴论的观点, 一方面固然是为了有效整理模的性质, 包括种种模范畴之间的函子, 与其间的自然变换, 另一方面也借此机会帮助读者熟悉范畴论的旨趣; 举凡伴随函子, 极限, 泛性质, 幺半范畴等概念都会在模论中找到合宜的位置, 表明这些抽象工夫既是自然的, 也是必要的.

# 阅读提示

张量积是模论的关键之一, 为了囊括一般情形, 我们将铺陈双模情形下的一般理论; 相关表述因而显得复杂, 读者不妨先从交换环上的情形切入, 参见例 6.5.3. 我们将使用幺半范畴和幺半函子的语言表述张量积的诸般性质, 读者不必为此逐条审视范畴论里的相关定义, 但是对幺半范畴的精神应当有切实的认识: 幺半范畴是带有 “张量积” ⊗ 的范畴 + 种种约束同构, 而幺半函子是在自然同构意义下保持 ⊗ 的函子.

本章关于正合列，投射/内射模和链条件的讨论可视为走进交换环论和同调代数前的热身运动，浅尝辄止．适于考察这些概念的一般框架是 Abel 范畴；环 $R$ 上的左模范畴就是 Abel 范畴的典型例子．

<!-- page 206 -->

# 6.1 基本概念

从形式观点看, 模是带有一族乘法算子的加法群. 回忆我们一贯的假设: 加法群意指交换群 $A$, 其二元运算记为 $+$, 幺元记为 $0$, 元素 $a\in A$ 的加法逆元记为 $-a$.

定义6.1.1 设R为环,所谓的左R-模意谓以下资料:

◇加法群$(M,+)$;

◇ 映射 $R\times M\to M$，记为 $(r,m)\mapsto r\cdot m=rm$ (左乘)，满足以下性质：

$$
r(m_{1}+m_{2})=rm_{1}+rm_{2},\quad r\in R,m_{1},m_{2}\in M,
$$

$$
(r_{1}+r_{2})m=r_{1}m+r_{2}m,\quad r_{1},r_{2}\in R,m\in M
$$

$$
(r_{1}r_{2})m=r_{1}(r_{2}m),
$$

$$
1_{R}\cdot m=m.
$$

若将定义中的左乘改为右乘 $(m,r)\mapsto mr$，条件改为 $m(r_{1}r_{2})=(mr_{1})r_{2}$ 等等，得到的概念称为右 $R$-模。一般简称 $M$ 是左或右 $R$-模。

比照熟悉的向量空间情形, 我们也称运算 $R\times M\to M$ 为 $R$ 的纯量乘法. 由以上公理容易导出在左 $R$-模 $M$ 中有下述性质

$$
0\cdot m=0,\quad m\in M,
$$

$$
(-1_{R})\cdot m=-m,
$$

$$
(n\cdot1_{R})\cdot m=nm=\underbrace{m+\cdots+m}_{n\text{项}},\quad n\in\mathbb{Z}_{\geq0},
$$

(6.1)

$$
(-n\cdot1_{R})\cdot m=-(nm).
$$

因此形如 $n\cdot m(n\in\mathbb{Z})$ 的表达式没有歧义: 既可视之为 $(M,+)$ 中的倍数运算, 亦可视为 $n\cdot1_{R}\in R$ 的乘法作用. 右模的情形类似.

注记 6.1.2 根据例 5.1.5, 任意加法群 $(M,+)$ 的自同态集 $\operatorname{End}(M)$ 具备自然的环结构, 其乘法是同态的合成, 加法是同态的 “逐点” 加法. 赋予 $(M,+)$ 左 $R$-模结构相当于给定环同态

$$
R\longrightarrow\text{End}(M)
$$

$$
r\longmapsto[m\mapsto rm],
$$

<!-- page 207 -->

而赋予右 R-模结构相当于给定环同态

$$
R^{\text{op}}\longrightarrow\text{End}(M)
$$

$$
r\longmapsto[m\mapsto mr].
$$

由此立得

左 $R$-模 = 右 $R^{\text{op}}$-模.

交换环 $R$ 上的模不分左右, 可以简称为 $R$-模.

例6.1.3 任意环 $R$ 对自身的左乘法构成左 $R$-模, 对右乘法构成右 $R$-模.

例 6.1.4 整数环 $\mathbb{Z}$ 上的模无非是加法群, 这是由于 $\mathbb{Z}$ 在 $M$ 上仅有唯一一种乘法作用, 即 (6.1). 所以交换群的理论可划为模论的一支.

定义 6.1.5 设 $M$ 为左 $R$-模, 子集 $M'\subset M$ 如满足

◇加法封闭性：$M'$是加法群$(M,+)$的子群，

◇ 纯量乘法封闭性：对每个 $r\in R$, $m\in M'$ 皆有 $rm\in M'$，

则称 $M'$ 为 $M$ 的子模. 右模的子模定义也是类似的.

若左或右 $R$-模 $M$ 没有除了 $\{0\}$ 和 $M$ 自身之外的子模, 而且 $M\neq\{0\}$, 则称 $M$ 为单模.

以下假设 $M$ 为左 $R$-模. 令 $\{M_{i}:i\in I\}$ 为 $M$ 的一族子模, 则其和

$$
\sum_{i\in I}M_{i}:=\left\{\begin{array}{ll}m_{i_1}+\cdots+m_{i_r}:&r\in\mathbb{Z}_{\geq1},\,i_{1},\ldots,i_{r}\in I\\&\forall1\leq k\leq r,\,m_{i_k}\in M_{i_k}\end{array}\right\}
$$

(约定空和为 $\{0\}$) 与交 (设 $I\neq\varnothing$)

$$
\bigcap_{i\in I}M_{i}
$$

仍为子模. 令 $S$ 为 $M$ 的子集, 我们可以定义由 $S$ 生成的子模 $\langle S\rangle$ 为 $M$ 中包含 $S$ 的最小子模, 亦即

$$
\langle S\rangle:=\cap_{\substack{M':子模\\M'\supset S}}M'.
$$

当 $S$ 是独点集 $\{x\}$ 时, $\langle S\rangle=\langle x\rangle$ 有直截了当的描述 $Rx:=\{rx:r\in R\}$; 对于一般情形, 容易验证 $\langle S\rangle=\sum_{x\in S}Rx\subset M$. 能表成 $Rx$ 的形式的模称为循环模; 当 $R=\mathbb{Z}$ 时, 循环模无非就是循环群.

对于右 $R$-模可以依样画葫芦来定义子模 $xR$ 等等, 不再赘述.

<!-- page 208 -->

例 6.1.6 环 R 对本身的乘法具有自然的左模和右模结构. 比较子模和理想的定义 5.1.6 可知

R 作为左 R-模的子模 = R 的左理想,

$R$ 作为右 $R$-模的子模 $=R$ 的右理想.

模论本身搭建在环的概念上, 以后将看到如何从 $R$-模观点反推 $R$ 的环论性质.

定义 6.1.7 设 $M_{1},M_{2}$ 为左 $R$-模, 映射 $\varphi:M_{1}\to M_{2}$ 若满足

◇ $\varphi$ 是加法群同态：对所有 $x,y\in M_{1}$ 皆有 $\varphi(x+y)=\varphi(x)+\varphi(y)$，

◇ $\varphi$ 保持纯量乘法：对所有 $r\in R$, $x\in M_{1}$ 皆有 $\varphi(rx)=r\varphi(x)$,

则称 $\varphi$ 为 $M_{1}$ 到 $M_{2}$ 的模同态．恒等映射显然是同态，而同态 $\varphi:M_{1}\to M_{2}$，$\psi:M_{2}\to M_{3}$ 的合成 $\psi\varphi:M_{1}\to M_{3}$ 仍为同态，由此得到左 $R$-模的范畴 $R$-Mod，以及同构，自同构等诸般概念．右 $R$-模范畴的定义类似，记为 Mod-$R$．

对于如上的同态 $\varphi$，定义其核或曰零核为 $\ker(\varphi):=\{x\in M_{1}:\varphi(x)=0\}$，其像为 $\operatorname{im}(\varphi):=\{\varphi(x):x\in M_{1}\}$，两者分别是 $M_{1}$ 和 $M_{2}$ 的子模.

一如幺半群和环的情形, 同态 $\varphi:M_{1}\to M_{2}$ 是同构当且仅当 $\varphi$ 是双射, 因为此时其逆映射 $\varphi^{-1}:M_{2}\to M_{1}$ 也是模同态: 仅须对定义中 $\varphi$ 满足的等式取 $\varphi^{-1}$ 即可.

注记 6.1.8 与交换群或 $\mathbb{Z}$-模的状况相同, 对于任意左 (或右) $R$-模 $M,M'$, 同态集 $\mathrm{Hom}_{R\text{-}\mathrm{Mod}}(M,M')=:\mathrm{Hom}_{R}(M,M')$ 构成加法群: 对任意 $\phi,\psi\in\mathrm{Hom}_{R}(M,M')$, 定义

$$
\phi+\psi:=[m\mapsto\phi(m)+\psi(m)]\in\mathrm{Hom}_{R}(M,M').
$$

群 $\mathrm{Hom}_{R}(M,M')$ 的零元是零态射 $\forall m\mapsto0$. 而且同态的合成运算

$$
\mathrm{Hom}_{R}(M',M'')\times\mathrm{Hom}_{R}(M,M')\longrightarrow\mathrm{Hom}_{R}(M,M'')
$$

$$
(\phi,\psi)\longmapsto\phi\psi
$$

是 $\mathbb{Z}$-双线性映射, 亦即:

$$
\phi(\psi_{1}+\psi_{2})=\phi\psi_{1}+\phi\psi_{2},\quad(\phi_{1}+\phi_{2})\psi=\phi_{1}\psi+\phi_{2}\psi.
$$

由此亦可看出 $M$ 的自同态集 $\mathrm{End}_{R}(M)$ 具备自然的环结构, 乘法由合成给出. 以下且考虑右 $R$-模, 任意模 $M$ 于是获得自然的左 $D:=\mathrm{End}_{R}(M)$-模结构如下

$$
D\times M\longrightarrow M
$$

$$
(\phi,m)\longmapsto\phi(m).
$$

<!-- page 209 -->

这里的要点是 $D$ 的乘法作用与 $R$ 的作用相“交换”，如 $\phi(mr)=\phi(m)r$. 我们尔后将见证这种结构的妙用，见约定 6.6.1, 6.11.1.

根据注记 6.1.2, 范畴 $R$-Mod 与 $\text{Mod-}R^{\text{op}}$ 等价. 为了省事, 以下固定环 $R$, 并且仅考虑左模的情形.

我们考虑模的商结构. 简言之, 给定左 $R$-模 $M$ 上一个 “保持模结构” 的等价关系 $\sim$ 相当于给定一个子模 $N$, 其间的联系是

$$
x\sim y\iff x-y\in N.
$$

细节可参看 4.2 的讨论. 以下只说明如何从给定的子模 $N\subset M$ 构造商模 $M\to M/N$. 首先注意到作为加法群的商 $(M/N,+)$ 已有了定义, 其元素是形如 $x+N$ 的加法陪集, 二元运算是 $(x+N)+(y+N)=x+y+N$; 眼下任务是添上 $R$ 的纯量乘法.

定义6.1.9 设 $N\subset M$ 为子模, 在加法商群 $M/N$ 上定义左 $R$-模结构

$$
r(x+N)=rx+N,\quad r\in R,x\in M.
$$

则商映射 $M\to M/N$ 是模同态, 称 $M/N$ 是 $M$ 对 $N$ 的商模.

商模满足与商群, 商环等类似的一些形式性质, 简要勾勒如次. 证明与群的情形类似, 而且由于不必考虑交换性, 其手法更为简单.

命题 6.1.10 商模 $M\twoheadrightarrow M/N$ 满足以下泛性质：对任意模同态 $\varphi:M\to M'$，若 $N\subset\ker(\phi)$，则存在唯一的同态 $\bar{\varphi}:M/N\to M'$ 使得图表

![](../images/70b1e87cdef8401a28c1a650.png)

交换.

证明 唯一的取法是 $\bar{\varphi}(x+N)=\varphi(x)$, 易证此为良定的.

命题 6.1.11 设 $\varphi:M_{1}\to M_{2}$ 是模同态, 则 $\varphi$ 诱导出同构 $\bar{\varphi}:M_{1}/\ker(\varphi)\to\operatorname{im}(\varphi)$, 它映 $m+\ker(\varphi)$ 为 $\varphi(m)$.

证明 应用命题 6.1.10.

<!-- page 210 -->

命题 6.1.12 设 $\varphi:M_{1}\to M_{2}$ 是满的模同态. 则有双射

$\{子模N_{2}\subset M_{2}\}\xrightarrow{1:1}\{子模N_{1}\subset M_{1}:N_{1}\supset\ker(\varphi)\}$

$N_{2}\xmapsto{\quad}\varphi^{-1}(N_{2})$

$\varphi(N_{1})\longleftarrow N_{1}.$

此双射满足 $N_{2}\subset N'_{2}\iff\varphi^{-1}(N_{2})\subset\varphi^{-1}(N'_{2})$. 而且合成态射 $M_{1}\xrightarrow{\varphi}M_{2}\twoheadrightarrow M_{2}/N_{2}$
诱导出同构 $M_{1}/\varphi^{-1}(N_{2})\rightsquigarrow M_{2}/N_{2}$.

如取 $\varphi$ 为商同态 $M\twoheadrightarrow M/N$，断言的同构可写成熟悉的形式 $M/N'\simeq(M/N)/(N'/N)$，其中 $N\subset N'$.

证明 例行公事.

命题 6.1.13 设 $M,N$ 是 $\mathcal{M}$ 的子模, 合成同态 $M\hookrightarrow M+N\twoheadrightarrow(M+N)/N$ 诱导出自然的模同构

$$
M/(M\cap N)\to(M+N)/N,
$$

$$
m+(M\cap N)\mapsto m+N,\quad m\in M.
$$

证明 将商同态 $\pi:\mathcal{M}\to\mathcal{M}/N$ 限制到 $M$ 上, 其像显然为 $\pi(M)=M+N$, 核为 $M\cap\ker(\pi)=M\cap N$. 应用命题 6.1.11 得到同构 $M/(M\cap N)\to(M+N)/N$, 它映 $m+(M\cap N)$ 为 $m+N$. $\square$

定义 6.1.14 对于模同态 $f:M\to M'$, 定义其余核为 $\mathrm{coker}(f):=M'/\mathrm{im}(f)$.

模范畴 $R$-Mod 的进一步性质将在 §6.8 予以探讨.

# 6.2 模的基本操作

本节取定环 $R$，所论的模皆为左 $R$-模。右模的情形是完全类似的。

定义 6.2.1 设 $M$ 为 $R$-模.

◇ 元素 $x\in M$ 的零化子定为 $R$ 的左理想如下

$$
\text{ann}_{M}(x):=\{r\in R:rx=0\}.
$$

若 $\mathrm{ann}_{M}(x)=\{0\}$ 则称 $x$ 是无挠的, 否则称之为挠元, 所有非零元皆无挠的模称为无挠模.

<!-- page 211 -->

◇模 $M$ 的零化子定为 $R$ 的双边理想如下

$$
\text{ann}(M):=\{r\in R:\forall x\in M,rx=0\}=\bigcap_{x\in M}\text{ann}_{M}(x).
$$

若 $R$ 的双边理想 $I$ 包含于 $\text{ann}(M)$, 则 $M$ 自然地成为 $R/I$-模: 加法不变, 纯量乘法按 $(r+I)m=rm$ 来定义, 其中 $(r,m)\in R\times M$.

◇ 模 $M$ 对右理想 $\mathfrak{a}\subset R$ 的 $\mathfrak{a}$-挠部分定为子模

$$
M[\mathfrak{a}]:=\{m\in M:\forall a\in\mathfrak{a},am=0\}.
$$

这些术语将在 §6.7 用到. 请读者验证 $M$ 作为 $R/ann(M)$-模自动是无挠的.

本节的后续目标是以下定理.

定理 6.2.2 范畴 $R$-Mod 是完备且余完备的, 并且具有零对象.

零对象是兼为始，终对象的对象，见定义 2.4.1。关于完备性及余完备性请参见定义 2.8.1，说穿了，R-模范畴具有所有小极限；关于形容词“小”请参看定义 2.1.3。关于 $\mathbb{Z}$-模即交换群的特例，在例 2.8.7 中已有勾勒。以下证明将一并引入关于直和与直积的一些标准记法。

证明 注记 6.1.8 已说明了 $R$-Mod 是 Ab-范畴：这是说其中 Hom-集有自然的加法群结构，使得态射的合成是双线性的；特别地，对任意 $M$，$M'$ 存在零态射 $0:M\to M'$，它将每个元素映到 0。下面将循序渐进地构作各类极限。

1. 范畴 $R$-Mod 的零对象是零模 $\{0\}$, 经常简记为 $0$. 其上的模结构只能是 $r\cdot0=0$. 显然, 出入零模的态射恰好是零态射, 因此它确实是范畴 $R$-Mod 的零对象.

2. 我们接着在 $R$\text{-}Mod 中构造积和余积. 设 $I$ 为小集, 而 $\{M_{i}:i\in I\}$ 为一族 $R$-模. 定义其积 (或称直积) $\prod_{i\in I}M_{i}$ 为

$$
\prod_{i\in I}M_{i}:=\{(m_{i})_{i\in I}:\forall i\in I,m_{i}\in M_{i}\},
$$

$$
(m_{i})_{i\in I}+(m'_{i})_{i\in I}:=(m_{i}+m'_{i})_{i\in I},
$$

$$
r(m_{i})_{i\in I}:=(rm_{i})_{i\in I},\quad r\in R.
$$

显然 $\prod_{i\in I}M_{i}$ 成 $R$-模, 其零元由 $\forall i\in I$, $m_{i}=0$ 给出. 它带有一族投影同态

$$
p_{j}:\prod_{i\in I}M_{i}\longrightarrow M_{j},\quad j\in I
$$

$$
(m_{i})_{i\in I}\longmapsto m_{j}.
$$

<!-- page 212 -->

定义其余积（惯称为直和）为

$$
\bigoplus_{i\in I}M_{i}:=\left\{(m_{i})_{i\in I}\in\prod_{i\in I}M_{i}:\text{仅至多有限个}m_{i}\neq0\right\}
$$

易见 $\bigoplus_{i\in I}M_{i}$ 为 $\prod_{i\in I}M_{i}$ 的子模. 它带有一族包含同态

$$
\iota_{j}:M_{j}\longrightarrow\prod_{i\in I}M_{i}
$$

$$
m_{j}\longmapsto(m_{i})_{i\in I},\quad m_{i}:=\begin{cases}m_{j},&i=j,\\0,&i\neq j.\end{cases}
$$

若每个 $M_{i}=M$，相应的直积与直和常写作 $M^{I}$ 和 $M^{\oplus I}$。当 $I=\{1,\ldots,n\}$ 时我们常采用 $M_{1}\times\cdots\times M_{n}$ 和 $M_{1}\oplus\cdots\oplus M_{n}$ 的写法；两者作为 $R$-模显然是一回事，读者可进一步参看 3.4.8 关于双积的讨论。我们回到一般的 $I$ 的情形，接着验证 §2.7 中积和余积的范畴论性质。

给定模 $M$ 和一族同态 $\phi_{j}:M\to M_{j}$, 我们希望存在唯一的 $\phi:M\to\prod_{i\in I}M_{i}$ 使得下图对每个 $j\in I$ 皆交换:

![](../images/650b369908e5a1703325900c.png)

此图定下了 $\phi(m)$ 的第 $j$ 个坐标, 因而唯一的取法显然是 $\phi(m)=(\phi_{i}(m))_{i\in I}$. 此即所求泛性质.

类似地, 给定模 $M$ 和一族同态 $\psi_{j}:M_{j}\to M$, 使图表

![](../images/c03d05a0b09a380c77d2f04b.png)

对每个 $j\in I$ 交换的同态 $\psi$ 有唯一的取法: $\psi((m_{i})_{i\in I})=\sum_{i\in I}\psi_{i}(m_{i})$ (有限和), 这是因为 $\bigoplus_{i\in I}M_{i}=\sum_{i\in I}\operatorname{im}(\iota_{i})$. 至此完成积和余积的构造.

3. 下一步是在 $R\text{-}Mod$ 中构造等化子和余等化子 (见 §2.7). 考虑一对同态 $f,g:X\to Y$. 等化子 $\ker(f,g)\to X$ 的泛性质 (2.12) 归结如下:

◇ 同态 $\iota:\ker(f,g)\to X$ 满足 $f\iota=g\iota$;

◇ 假若 $\phi:L\to X$ 满足 $f\phi=g\phi$, 则存在唯一的分解 $\phi=[L\xrightarrow{\exists!{\phi_{0}}}\ker(f,g)\xrightarrow{\iota}X]$. 
基于 Hom 集的加法群结构, 上述条件可以改写成 $(f-g)\iota=0,(f-g)\phi=0$, 因此构造

<!-- page 213 -->

$\ker(f,g)\to X$ 和构造 $\ker(f-g,0)\to X$ 是一回事. 我们立刻化约到 $g=0$ 的情形.
准此要领, 观察余等化子 $Y\to\operatorname{coker}(f,g)$ 的泛性质 (2.13), 可知它无非是 $Y\to\operatorname{coker}(f-g,0)$. 同样化约到 $g=0$ 的情形.

4. 现在描述等化子 $\ker(f,0)\to X$，其中 $f:X\to Y$ 是 $R$-模的同态。泛性质化约为:

$[\phi:L\to X,f\phi=0]\implies\phi$ 有唯一的分解 $L\to\ker(f,0)\to X$.

注意到 $f\phi=0\iff\operatorname{im}(\phi)\subset\ker(f)$，因此核 $\ker(f)\hookrightarrow X$ 给出所求的等化子 $\ker(f,0)\to X$.

5. 余等化子 $Y\to\operatorname{coker}(f,0)$ 的情形类似, 其泛性质化约为:

$[\psi:Y\to L,\psi f=0]\implies\psi$ 有唯一的分解 $Y\to\operatorname{coker}(f,0)\to L$.

由于 $\psi f=0\iff\operatorname{im}(f)\subset\ker(\psi)$, 应用命题 6.1.10 可知余核 $Y\to\operatorname{coker}(f):=Y/\operatorname{im}(f)$ 给出所求的余等化子.

根据上述构造和推论 2.8.4, 范畴 $R$-Mod 具有所有的小极限.

注记 6.2.3 类似于集合情形, 模的滤过 $\varinjlim$ 具有更容易掌握的构造, 它涵摄了代数学中俗称的直极限. 设 $I$ 为滤过小范畴 (定义 2.7.6) 并考虑函子 $\alpha:I\to R$-Mod, 对象层面记作 $i\mapsto M_{i}$, 则 $\varinjlim_{i}M_{i}:=\varinjlim\alpha$ 作为集合可以取为:

$$
\varinjlim_{i}M_{i}:=\left(\bigoplus_{i\in\operatorname{Ob}(I)}M_{i}\right)/\sim
$$

其中 $\sim$ 是由 (2.11) 定义的等价关系; 换句话说, 它是合成函子 $I\xrightarrow{\alpha}R\text{-Mod}\to\text{Set}$ 的 $\varinjlim$ . 与环的情形 (命题 5.5.9) 类似, 要点在于选取 R-模结构使得 $M_{j}\to\varinjlim_{i}M_{i}$ 成为同态, 选取既是明显的也是唯一的. 请读者仿照环的情形进行论证. 当 I 是全序集而所有转移同态 $i\leq j\Longrightarrow M_{i}\to M_{j}$ 都是单射时, 极限可以合理地写作 $\bigcup_{i}M_{i}$.

举例明之, 任何模 $M$ 皆可表为它的有限生成子模的 $\varinjlim$, 这个极限是滤过的, 写法 $M=\bigcup_{\substack{N\subset M\\\text{有限生成子模}}}N$ 也是自明的.

推论 6.2.4 范畴 $R$-Mod 是加性范畴 (参看定义 3.4.12). 特别地, $R$-模的有限直积与直和相等.

证明 定理 6.2.2 构作了积和余积; 根据双积的定义 3.4.8 和定理 3.4.9 可知这蕴涵双积存在性, 故 Ab-范畴 R-Mod 实为加性范畴. 有限直积与直和的等同是命题 3.4.14, 按构造看亦属显然. $\square$

引理 6.2.5 设环 $R$ 为直积 $R=\prod_{i\in I}R_{i}$, 其中 $I$ 是有限集. 对每个 $i\in I$ 定义 $R$ 的双

<!-- page 214 -->

边理想 $\mathfrak{b}_{i}:=\prod_{\substack{j\in I\\j\neq i}}R_{j}$，以及

$$
e_{i}:=(\delta_{i,j})_{j\in I}\in R,\quad\delta_{i,j}=\begin{cases}1,&i=j\\0,&i\neq j.\end{cases}
$$

对任意左 $R$-模 $M$ 定义 $M_{i}:=\{m\in M:\mathfrak{b}_{i}m=0\}$, 则有直和分解

$$
\bigoplus_{\substack{i\in I\\\cup}}M_{i}\xrightarrow{\sim}\substack{M\\\cup}
$$

$$
(m_{i})_{i\in I}\longmapsto\sum_{i\in I}m_{i}
$$

$$
(e_{i}m)_{i\in I}\longleftarrow m
$$

证明 运用性质 $\mathfrak{b}_{i}e_{i}=0,\sum_{i}e_{i}=1$ 和 $i\neq j\implies e_{j}\in\mathfrak{b}_{i}$ 来验证.

在此亦可将 $M_{i}$ 视为 $R_{i}\simeq R/\mathfrak{b}_{i}$ 上的左模.

注记 6.2.6 反之, 给定一族左 $R_{i}$-模 $M_{i}$, 透过投影同态 $R\to R_{i}$ 将之拉回为左 $R$-模, 可构造直和 $M=\bigoplus_{i}M_{i}$. 容易验证两种构造在精确到自然同构的意义下互逆. 是以给定一个 $R$ 模相当于给定一族 $R_{i}$-模. 用范畴论的语言说, 我们得到 $R$-Mod 和 $\prod_{i\in I}(R_{i}$-Mod) 间的范畴等价.

# 6.3 自由模

仍固定环 $R$. 接着考虑模范畴 $R$-Mod 中的 “自由” 构造. 设 $X$ 为 (小) 集合. 对每个 $x\in X$ 定义循环模 $Rx$ 如下: 其元素是形如 $rx$ 的符号, 其中 $r\in R$; 加法和纯量乘法分别定为 $rx+r'x=(r+r')x$, $r(r'x)=(rr')x$. 换言之, $Rx$ 其实就是作为左 $R$-模的 $R$, 只是形式地在右侧添上符号 $x$.

定义 6.3.1 以 $X$ 为基的自由模定义为 $R^{\oplus X}=\bigoplus_{x\in X}Rx$. 作为集合有自然的包含映射

$$
X\longrightarrow R^{\oplus X}
$$

$$
x\parallel1\cdot x.
$$

其中的元素可以写成有限和 $m=\sum_{x\in X}a_{x}x$ 或数组 $(a_{x})_{x\in X}$，其中 $a_{x}\in R$ 是唯一确定的，至多有限项非零；这与定理 6.2.2 证明中介绍的符号一致.

这是自由模与基的外在定义，稍后将给出内在版本。易见 $X\mapsto R^{\oplus X}$ 定义函子 $\mathrm{Set}\to R\mathrm{-Mod}$, 它由以下泛性质刻画。

命题 6.3.2 对任意 $R$-模 $M$ 和集合的映射 $\phi:X\to M$, 存在唯一的模同态 $\varphi:R^{\oplus X}\to$

<!-- page 215 -->

$M$ 使下图交换.

![](../images/a5c5729551500740ce16fe94.png)

证明 显然对每个 $x\in X$ 必须有 $\varphi(rx)=r\varphi(x)=r\phi(x)\in M$，这就完全确定了 $\varphi$. $\square$ 因此函子 $X\mapsto R^{\oplus X}$ 是忘却函子的左伴随函子：换言之，存在自然同构

$$
\text{Hom}_{R}(R^{\oplus X},M)\xrightarrow{\sim}\text{Hom}_{\text{Set}}(X,M),
$$

其中的变元 $X$ 取遍集合而 $M$ 取遍 $R$-模. 换个观点看, 给出始于 $R^{\oplus X}$ 的同态相当于对基 $X$ 的每个元素指派其像, 不需任何约束条件, 因而是 “自由” 的.

借此机会,我们将线性代数中几个常见的概念推广到模上.

定义 6.3.3 设 $X$ 为 $R$-模 $M$ 的子集. 根据命题 6.3.2, 包含映射 $X\hookrightarrow M$ 诱导出同态 $\sigma:R^{\oplus X}\to M$. 我们称

◇$X$ 是线性无关的或自由的, 如果 $\sigma$ 是单射, 反之则称 $X$ 是线性相关的;

◇$X$ 生成或张成 $M$, 如果 $\sigma$ 是满射, 此时称 $X$ 为 $M$ 的生成集. 具有有限生成集的模成为有限生成模.

线性无关生成集称为基;具有基的模亦称自由模,这是定义6.3.1的内禀版本.

注意到 $\sigma$ 单等价于 $\ker(\sigma)=\{0\}$, 这相当于说

$$
\underbrace{\sum_{x\in X}r_{x}x}_{M\text{中有限和}}=0\iff\forall x\in X,r_{x}=0.
$$

而 $\sigma$ 满等价于每个元素皆可表作 $R$-线性组合 $\sum_{x\in X}r_{x}x$. 这都是线性代数熟知的定义. 显然 $X$ 是 $R^{\oplus X}$ 的基, 故自由模的内禀和外在定义是兼容的.

举例明之. 设 $\Delta$ 为幺半群, 读者可以验证定义 5.6.1 构作的幺半群环 $R[\Delta]$ 对 $R$ 的左乘作用 $r\cdot(\sum_{\delta\in\Delta}r_{\delta}\delta)=\sum_{\delta\in\Delta}rr_{\delta}\delta$ (其中 $r\in R$) 构成左 $R$-模, 而且 $\Delta\subset R[\Delta]$ 是基. 右乘情形依此类推. 作为特例, 多项式环 $R[X]=\bigoplus_{n\geq0}RX^{n}$ 是以 $\Delta:=\{X^{n}:n\geq0\}$ 为基的自由左 $R$-模.

推论 6.3.4 在同构意义下, 任意模 $M$ 皆可表成自由模的商.

证明 取 $M$ 的子集 $X$ 和相应的同态 $\sigma:R^{\oplus X}\to M$, 则 $\operatorname{im}(\sigma)\simeq R^{\oplus X}/\ker(\sigma)$. 如取 $X$ 为 $M$ 的生成集 (譬如 $X=M$), 则 $\operatorname{im}(\sigma)=M$.

<!-- page 216 -->

当基 $X$ 有限时，$R^{\oplus X}$ 的自同态环可以表成熟悉的矩阵环形式，见例 5.1.4。不失一般性设 $X=\{1,\ldots,n\}$. 我们先从 Mod-$R$ 中一般的有限积说起，关键在于应用推论 6.2.4; 事实上以下论证适用于任意加性范畴 (定义 3.4.12). 选定

◇正整数n,m;

◇ 对象 $M_{1},\ldots,M_{n}$ 和 $M'_{1},\ldots,M'_{m}$.

此处 $\bigoplus_{i=1}^{n}M_{i}$ 兼有直积直和两种角色, 分别由两族态射 $\bigoplus_{i=1}^{n}M_{i}\xrightarrow{p_{j}}M_{j}$ 和 $M_{j}\xrightarrow{\iota_{j}}\bigoplus_{i=1}^{n}M_{i}$ 给出. 同理有 $p'_{j},\iota'_{j}$ 等态射. 于是根据积和余积的泛性质,

$$
\mathrm{Hom}\left(\bigoplus_{j=1}^{n}M_{j},\bigoplus_{i=1}^{m}M'_{i}\right)\xrightarrow[\sim]{\phi\mapsto(p'_{i}\phi)_{i}}\prod_{i=1}^{m}\mathrm{Hom}\left(\bigoplus_{j=1}^{n}M_{j},M'_{i}\right)\xrightarrow[(\text{p}'_{i}\phi)_{i}\mapsto(p'_{i}\phi\iota_{j})_{i,j}}\prod_{j=1}^{n}\prod_{i=1}^{m}\mathrm{Hom}(M_{j},M'_{i}).
$$

因此 $\phi:\bigoplus_{j=1}^{n}M_{j}\to\bigoplus_{i=1}^{m}M'_{i}$ 完全由同态族

$$
\phi_{ij}:=p'_{i}\phi\iota_{j}:M_{j}\to M'_{i},\quad1\leq i\leq m,\ 1\leq j\leq n
$$

确定, 表为矩阵

$$
\phi\longleftrightarrow\mathcal{M}(\phi)=(\phi_{ij})_{\substack{1\leq i\leq m\\1\leq j\leq n}}=\begin{pmatrix}\phi_{11}&\cdots&\phi_{1n}\\\vdots&\ddots&\vdots\\\phi_{m1}&\cdots&\phi_{mn}\end{pmatrix}.
$$

回忆矩阵的乘法 $C=AB$ 由 $c_{ik}=\sum_{j}a_{ij}b_{jk}$ 确定. 对于矩阵 $\mathcal{M}(\phi)$, 尽管诸元取值在容或不同的 Hom (成加法群) 中, 下面涉及的运算仍是良定的.

引理 6.3.5 对于 $\phi:\bigoplus_{i=1}^{n}M_{i}\to\bigoplus_{i=1}^{n'}M'_{i}$ 和 $\psi:\bigoplus_{i=1}^{n'}M'_{i}\to\bigoplus_{i=1}^{n''}M''_{i}$，相应的矩阵满足

$$
\mathcal{M}(\psi\phi)=\mathcal{M}(\psi)\mathcal{M}(\phi)
$$

其中矩阵元的相乘由合成 $\mathrm{Hom}(M_{k},M'_{j})\times\mathrm{Hom}(M'_{j},M''_{i})\to\mathrm{Hom}(M_{k},M''_{i})$ 给出.

证明 应用环 $\mathrm{End}_{R}(\bigoplus_{i}M'_{i})$ 中的等式 $\sum_{j=1}^{n'}\iota'_{j}p'_{j}=1$, $p'_{i}\iota'_{i}=\mathrm{id}_{M'_i}$ 和 $i\neq j\implies p'_{i}\iota'_{j}=0$ (双积定义 3.4.8 的多元版本) 计算 $\psi\phi$ 的第 $(i,k)$ 个矩阵系数 $\mathcal{M}(\psi\phi)_{ik}$: 根据

<!-- page 217 -->

同态合成的结合律与双线性, 可得

$$
\begin{aligned}\mathcal{M}(\psi\phi)_{ik}=p_{i}^{\prime\prime}\psi\phi\iota_{k}&=\sum_{j=1}^{n^\prime}p_{i}^{\prime\prime}\psi(\iota_{j}^{\prime}p_{j}^{\prime})\phi\iota_{k}\\&=\sum_{j=1}^{n^\prime}(p_{i}^{\prime\prime}\psi\iota_{j}^{\prime})(p_{j}^{\prime}\phi\iota_{k})=\sum_{j=1}^{n^\prime}\mathcal{M}(\psi)_{ij}\mathcal{M}(\phi)_{jk}.\end{aligned}
$$

这正是矩阵乘法. 断言得证.

上述论证和线性代数中用矩阵表示线性变换的办法如出一辙.

命题 6.3.6 模 $R^{\oplus n}$ 的自同态环自然地同构于 $n\times n$ 矩阵环 $M_{n}(R^{\mathrm{op}})$，此同构由 $\phi\mapsto\mathcal{M}(\phi)$ 导出。进一步，加法群 $\mathrm{Hom}_{R}(R^{\oplus n},R^{\oplus m})$ 自然地同构于全体 $m\times n$ 矩阵的加法群 $M_{m\times n}(R^{\mathrm{op}})$；同态的合成对应到矩阵乘法。

如改用右 $R$-模, 则相应地有 $\mathrm{Hom}_{R}(R^{\oplus n},R^{\oplus m})\simeq M_{m\times n}(R)$.

证明 视 $R$ 为左 $R$-模, 标作 $_{R}R$. 任意 $\phi\in\text{End}_{(R}R)$ 皆满足 $\phi(r)=r\phi(1)$, 由此可证

$$
\text{End}_{(R}R) \longrightarrow R^{\text{op}}
$$

$$
\phi\longmapsto\phi(1)
$$

是环同构: 其逆将 $r\in R$ 映至右乘自同态 $x\mapsto xr$ (留意到乘法顺序将倒转). 在先前的讨论和引理 6.3.5 中代入 $M_{i}=M'_{j}=_{R}R$, 即得所求. 对于右模则有 $\operatorname{End}(R_{R})\simeq R$, 其余相同. $\square$

下述“生成引理”涉及 §1.4 简介的无穷基数.

引理 6.3.7 设 $I$ 为无穷集, $(M_{i})_{i\in I}$ 为一族非零模, 则 $\bigoplus_{i\in I}M_{i}$ 的任意生成集 $S$ 皆满足 $|S|\geq|I|$.

证明 任意 $s\in S$ 可写成 $(s_{i})_{i\in I}$, 记 $E_{s}:=\{i\in I:s_{i}\neq0\}$. 根据直和定义 $E_{s}$ 有限, 而 $S$ 生成 $\bigoplus_{i\in I}M_{i}$ 蕴涵了 $\bigcup_{s\in S}E_{s}=I$, 因之 $S$ 无穷. 推论 1.4.9 遂蕴涵基数不等式

$$
\max\{|S|,\aleph_{0}\}=|S|\cdot\aleph_{0}\geq\left|\bigcup_{s\in S}E_{s}\right|=|I|,
$$

而最左端无非是 $|S|$.

最后来探讨自由模的秩. 以下设 $R$ 非零. 自然的想法是定 $M\simeq R^{\oplus X}$ 的秩为 $|X|$, 然而须说明这和基 $X\subset M$ 的选择无关. 当 $R$ 为域时, 向量空间的理论说明秩确实是良定的, 读者应已熟知有限维情形, 而定义-定理 6.4.7 将给出一般的证明, 引理 6.3.7 会派上用场. 由此可以推得交换环上的自由模也具有类似性质.

<!-- page 218 -->

命题 6.3.8 设 $R$ 为交换环, 则 $R^{\oplus X}\simeq R^{\oplus Y}$ 当且仅当 $|X|=|Y|$.

证明 显然 $|X|=|Y|$ 蕴涵 $R^{\oplus X}\simeq R^{\oplus Y}$. 为证明另一个方向, 我们应用命题 5.3.6 取 $R$ 的一个极大理想 $\mathfrak{m}$. 对任意 $R$-模 $M$, 定义 $\mathfrak{m}M$ 为形如 $am$ ($m\in M$, $a\in\mathfrak{m}$) 的元素生成的子模. 于是 $M/\mathfrak{m}M$ 是 $R/\mathfrak{m}$-模, 亦即域 $R/\mathfrak{m}$ 上的向量空间. 当 $M=R^{\oplus X}$ 时易见 $\mathfrak{m}M=\mathfrak{m}^{\oplus X}$, 故有向量空间的同构

$$
M/\mathfrak{m}M\mathrel{\mathop{\longrightarrow}}(R/\mathfrak{m})^{\oplus X}
$$

$$
(a_{x})_{x\in X}+\mathfrak{m}M\longmapsto(a_{x}+\mathfrak{m})_{x\in X}.
$$

故 $|X|=\dim_{R/\mathfrak{m}}(M/\mathfrak{m}M)$，等式右边只和 $M$ 的 $R$-模结构有关，不依赖基的选取。 ☐

定义 6.3.9 (自由模的秩) 设 $E$ 为非零交换环 $R$ 上的自由模, 其秩定义为 $\mathrm{rk}_{R}(E):=|X|$, 如果 $E\simeq R^{\oplus X}$. 根据前述命题, 这是良定的.

注记 6.3.10 对于一般的环 $R$，如果 $I$ 为无穷集，$R^{\oplus I}\simeq R^{\oplus J}$，则引理 6.3.7 蕴涵 $|J|\geq|I|$，由对称性故 $|I|=|J|$。因此环 $R$ 上的自由模有良定的秩当且仅当

$$
\forall n,m\in\mathbb{Z}_{\geq0},R^{\oplus n}\simeq R^{\oplus m}\iff n=m.
$$

称此为左不变基数性质 (英文简写为 IBN); 若考虑右模则谓右不变基数性质. 除环, 交换环和有限环皆有不变基数性质. 进一步的讨论可参看 [27, §1].

# 6.4 向量空间

读者理应接触过向量空间的理论．从代数观点看，向量空间大致是一种带有加法和纯量乘法的结构，纯量乘法一般来自实数域 $\mathbb{R}$ 或复数域 $\mathbb{C}$，然而向量空间的代数性质实则可以建立在任意域上．我们还能进一步舍弃乘法交换性，进而考虑除环上的向量空间．这既是一种自然又轻松的推广，对于环论的研究也是必要的．

定义 6.4.1 设 $D$ 为除环. 我们称右 $D$-模为 $D$-向量空间. 其子模, 商模等也称为子空间, 商空间.

定义中选取左模或右模其实无关宏旨, 当 $D$ 为域时更可以不论左右. 这里选取右乘主要是为了符号的方便: 若 $\varphi:V\to V'$ 为 $D$-向量空间的态射 (亦即右 $D$-模的态射), 则态射对纯量乘法的性质可以写成类似结合律的形式:

$$
\varphi(vd)=(\varphi v)d,\quad v\in V,\ d\in D.
$$

以下选定除环 $D$. 子空间, 基和维数等概念可以毫不费力地推广到 $D$-向量空间上.

<!-- page 219 -->

定义-定理 6.4.2 设 $V$ 为 $D$-向量空间, $X\subset V$, 以下性质等价:

(i) X 是 V 的极大线性无关子集;

(ii) 包含映射 $X\hookrightarrow V$ 诱导出同构 $D^{\oplus X}\to V$;

(iii) $X$ 是 $V$ 的极小生成集;

(iv) $V$ 中的任意元素皆可表成形如 $\sum_{x\in X}xd_{x}$ 的有限和，其中 $(d_{x})_{x\in X}$ 是唯一的。
满足以上任一性质的 $X$ 称为 $V$ 的基.

满足以上任一性质的 $X$ 称为 $V$ 的基.

证明 (i) $\Longrightarrow$ (ii): 给定 $v\in V$，由 $X$ 的极大性知 $X\sqcup\{v\}$ 必线性相关，从而存在等式 $\sum_{x\in X\sqcup\{v\}}xd_{x}=0$，其中 $d_{x}$ 不全为零；由 $X$ 的线性无关性可知 $d_{v}\neq0$，因此 $v=-\sum_{x\in X}xd_{x}d_{v}^{-1}$ 属于 $D^{\oplus X}\to V$ 的像。既然 $D^{\oplus X}\to V$ 是单射，它实为同构。

(ii) $\Longrightarrow$ (iii): 不妨设 $V=D^{\oplus X}$. 显然 $X$ 生成 $V$; 假若 $X'\subset X\smallsetminus\{y\}$ (其中 $y\in X$), 则 $y$ 显然不属于 $X'$ 生成的子模 $D^{\oplus X'}$, 因而 $X$ 是极小生成集.

(iii) $\Longrightarrow$ (iv): 由 $X$ 生成 $V$ 可知任意元素皆可表成有限和 $\sum_{x\in X}xd_{x}$. 假若

$$
\sum_{x\in X}xd_{x}=\sum_{x\in X}xd'_{x},\quad\exists y\in X,d_{y}\neq d'_{y},
$$

则 $y=-\sum_{x\neq y}x(d_{x}-d'_{x})(d_{y}-d'_{y})^{-1}$，由此导出 $X\smallsetminus\{y\}$ 也生成 $V$，矛盾.

$(iv)\implies(i):$ 子集 $X$ 显然线性无关. 任意 $v\in V$ 可表为 $\sum_{x\in X}xd_{x}$，亦即 $v-\sum_{x\in X}xd_{x}=0$，是以 $X\sqcup\{v\}$ 线性相关. $\square$

命题 6.4.3 任意 $V$ 中的线性无关子集 $X$ 皆包含于某个基 $B$; 特别地, $V$ 有基.

证明 选定 $X$，令 $\mathcal{E}:=\{Y\subset V:\text{线性无关},Y\supset X\}$，赋 $\mathcal{E}$ 以偏序 $Y\leq Y'\iff Y\subset Y'$。今将运用 Zorn 引理（定理 1.3.6）证明偏序集 $(\mathcal{E},\leq)$ 有极大元，从而得到所求之基：仅须证明 $(\mathcal{E},\leq)$ 中任意链 $\mathcal{E}'$ 有上界即可。令 $Y\subset V$ 为 $\mathcal{E}'$ 中所有元素之并，我们断言 $Y$ 线性无关：假设等式

$$
\sum_{y\in Y}yd_{y}=0\quad(有限和)
$$

成立, 由于 $\mathcal{E}'$ 为全序, 可取充分大的 $Y_{0}\in\mathcal{E}'$ 使得 $y\notin Y_{0}\Longrightarrow d_{y}=0$; 再利用 $Y_{0}$ 的线性无关性质, 即可导出 $\forall y\in Y,d_{y}=0$. 此 $Y$ 即为所求上界. $\square$

引理 6.4.4 (Steinitz 换元性质) 设 $X$, $Y$ 为 $V$ 的两组有限基, $y\in Y\smallsetminus X$, 则存在 $x\in X\smallsetminus Y$ 使得 $(Y\smallsetminus\{y\})\cup\{x\}$ 为基.

证明 留意到 $X$ 非空确保 $Y$ 非空. 每个 $x\in X$ 可唯一地展为 $Y$ 的 $D$-线性组合, 我们断言 $y$ 必须出现在某个 $x$ 的展式中, 否则 $Y\setminus\{y\}$ 将是 $V$ 的一组生成元, 与基的定义矛盾. 取如是 $x$ 并定义 $Z:=(Y\setminus\{y\})\cup\{x\}$. 观察到 (a) 每个 $Y$ 中元素都能展成 $Z$

<!-- page 220 -->

的线性组合, 考虑 $y$ 的情形并利用 $x$ 的展式即可; (b) $Z$ 必线性无关: 否则因为 $Y\setminus\{y\}$ 线性无关故, $x$ 必能表成 $Y\setminus\{y\}$ 的线性组合, 回忆上一步可知 $y$ 也能表成 $Y\setminus\{y\}$ 的线性组合, 矛盾. 于是 $V$ 中元素能唯一地表成 $Z$ 的线性组合. 最后观察到 $x\notin Y$: 设若不然, 则 $y\notin X\Longrightarrow y\neq x\Longrightarrow Z=Y\setminus\{y\}$, 与基是极大线性无关子集这一性质矛盾.

换元性质是证明维数良定的关键. 由于类似论证在代数学中并非孤例, 在此乘势引入一套组合学的工具.

定义 6.4.5 (H. Whitney) 设 $E$ 为集合, Bs 为 $E$ 的一族有限子集; 如下列条件满足则称资料 $(E,Bs)$ 为拟阵:

B.1 集合 Bs 非空；

B.2 若 $X,Y\in\text{Bs}$ 而 $y\in Y\smallsetminus X$, 则存在 $x\in X\smallsetminus Y$ 使得 $(Y\smallsetminus\{y\})\cup\{x\}\in\text{Bs}$.

举例来说, 只要 D-向量空间 V 有一组有限基, 那么引理 6.3.7 蕴涵每个基皆有限, 这时运用引理 6.4.4, 取 $E:=V$ 和 $Bs:=\{V$ 的基 $\}$ 便给出拟阵. 一般定义中还要求 $E$ 有限, 不过这点在此无关宏旨. 拟阵的奥妙在于它有种种等价然而面貌迥异的刻画, 感兴趣的读者可参阅专著 [36].

命题 6.4.6 设 $(E,Bs)$ 为拟阵, 则 Bs 的每个元素都有相同的基数; 此基数称为该拟阵的秩.

证明 设若不然，取 $X,Y\in$ Bs 使得 $|Y|>|X|$ 且 $|Y\setminus X|$ 尽可能小；前一条件保证 $Y\setminus X\neq\varnothing$. 根据换元性质 (B.2) 可取 $y\in Y\setminus X$ 和 $x\in X\setminus Y$ 使得 $Y':=(Y\setminus\{y\})\cup\{x\}\in$ Bs. 从 $|Y|=|Y'|>|X|$ 和 $|Y'\setminus X|<|Y\setminus X|$ 导出矛盾. $\square$

定义-定理 6.4.7 (维数的不变性) 设 $X,Y$ 为 $V$ 的两组基, 则 $|X|=|Y|$. 于是可定义 $V$ 的维数为基数 $|X|$, 记作 $\dim V$ 或 $\dim_{D}V$, 其中 $X$ 为 $V$ 的任意基.

证明 如先前观察到的, 引理 6.3.7 蕴涵 V 的基或者全有限, 或全无限; 而且在无限情形有 $|X|\leq|Y|\leq|X|$, 此时配合定理 1.4.2 立即导出 $|X|=|Y|$.

假设 $V$ 的基皆有限，应用拟阵结构和命题 6.4.6 即得 $|X|=|Y|$.

我们在 §6.3 以此证明了非零交换环上的自由模有良定的秩.

<!-- page 221 -->

# 6.5 模的张量积

张量积是模论中最常用的构造之一．不妨先从熟悉的向量空间情形入手：令 $X,Y$ 为 $\mathbb{C}$-向量空间；考虑取值在某一 $\mathbb{C}$-向量空间 $A$ 的函数 $B:X\times Y\to A$ . 如果 $B(x,\cdot)$ 和 $B(\cdot,y)$ 对所有 $x,y$ 都是线性映射，则 $B$ 称为双线性型．所谓 $X$ 和 $Y$ 的张量积无非是“泛双线性型” $X\times Y\to X\otimes Y$ . 更精确地说，我们要求每个双线性型 $B:X\times Y\to A$

皆能按$\begin{array}{c}X\times Y\longrightarrow X\otimes Y\\\xrightarrow{B}\begin{array}{c}\mathbb{C}\\\downarrow\exists!f\end{array}$分解，其中$f$是唯一确定的线性映射.先不论构造，记

$(x,y)\in X\times Y$ 在 $X\underset{\mathbb{C}}{\otimes}Y$ 中的像为 $x\otimes y$. 双线性蕴涵

$$
(x+x')\otimes y=x\otimes y+x'\otimes y,\quad x\otimes(y+y')=x\otimes y+x\otimes y',
$$

$$
(tx)\otimes y=t(x\otimes y)=x\otimes(ty),\quad t\in\mathbb{C}.
$$

可以想见, 向量空间 $X\otimes_{\mathbb{C}}Y$ 应当由所有 $x\otimes y$ 张成, 而且除上列性质外 $X\otimes_{\mathbb{C}}Y$ 再无其它约束, 否则就不成其 “泛” 了.

对于一般的模, 问题的表述并无不同, 但是需要一系列的准备工作, 首先是双模的概念.

定义 6.5.1 (双模) 设 $R,S$ 为环, 所谓 $(R,S)$-双模意谓一个兼具左 $R$-模与右 $S$-模结构的加法群 $M$, 满足下式

$$
r(ms)=(rm)s,\quad m\in M,\ r\in R,\ s\in S.
$$

此式遂可简写为 $rms$；既可以把它理解为某种乘法的结合律，又可视为 $R$ 左乘与 $S$ 右乘之间的交换性。对 $(R,S)$-双模可以定义显然的同态，同构，商模等概念，从而得到双模范畴 $(R,S)$-Mod，无须赘述。注记 7.3.5 将说明如何将双模理论化到单模的情形。

例 6.5.2 存在范畴间的同构 $R$-Mod $\simeq(R,\mathbb{Z})$-Mod. 这是因为任意左 $R$-模 $M$ 有唯一的 $\mathbb{Z}$-右乘结构 $ma:=am$，其中 $m\in M$，$a\in\mathbb{Z}$，双模公理显然满足. 同理，Mod-$R\simeq(\mathbb{Z},R)$-Mod.

例 6.5.3 当 $R$ 交换时, 任意左 $R$-模 $M$ 都自然地成为 $(R,R)$-双模: 置 $rmr':=rr'm$ 即可.

约定 6.5.4 今后我们将不时使用符号 $RM$ (或 $M_{S},_{R}M_{S}$) 表示 $M$ 带有左 $R$-模 (或右 $S$-模, $(R,S)$-双模) 结构.

双模的语言便于研究张量积，而张量积是由某种泛性质所刻画的“平衡积”，后者是

<!-- page 222 -->

双线性型的非交换版本. 下面先从取值在一个交换群 $A$ 里的平衡积入手, $A$ 为双模的一般情形将在注记 6.5.10 讨论.

定义 6.5.5 (平衡积: 单边情形) 设 $R$ 为环. 考虑模 $M_{R,R}N$ 和交换群 $(A,+)$. 映射

$$
B:M\times N\to A
$$

若满足以下条件则称为平衡积:

(i) $B(x+x',y)=B(x,y)+B(x',y),$

(ii) $B(x,y+y')=B(x,y)+B(x,y'),$

(iii) $B(xr,y)=B(x,ry)$,

其中 $x,x'\in M,y,y'\in N$ 和 $r\in R$ 为任意元素. 所有平衡积 $B:M\times N\to A$ 所成集合记为 $\mathrm{Bil}(M,N;A)$, 对加法构成交换群.

给定 $M,N$, 所有从 $M\times N$ 出发的平衡积构成一个范畴 $\mathsf{Bil}(M,N;*)$: 从对象 $B$ 到 $B'$ 的态射定为如下形式的交换图表:

![](../images/17abcfc90c39c7414b149577.png)

即将定义的张量积 $M\times N\to M\underset{R}{\otimes}N$ 无非是 $\mathrm{Bil}(M,N;*)$ 的始对象; 见定义 2.4.1.
定义 6.5.6 满足下述泛性质的平衡积 $M\times N\to M\underset{R}{\otimes}N$ 称为 $M_{R}$ 和 $_{R}N$ 的张量积: 对任意平衡积 $B:M\times N\to A$, 存在唯一的群同态 $M\underset{R}{\otimes}N\to A$ 使得下图交换

![](../images/464f65d45049ba4d3ff57df4.png)

既然 $M\times N\to M\otimes N$ 被泛性质刻画，它是唯一确定的，精确到一个唯一同构。我们习惯省去箭头，径称 $M\otimes N$ 为 $M$ 和 $N$ 的张量积；有时连 $\otimes$ 的下标 $R$ 一并省去。元素 $(x,y)$ 在 $M\otimes N$ 中的像记为 $x\otimes y$。请留意：单讨论 $M\otimes N$ 本身的结构并无多大意义，下面探究张量积满足的种种函子性质时，映射 $(x,y)\mapsto x\otimes y$ 总要一并考量。

引理 6.5.7 对任意 $M_{R},_{R}N$, 张量积 $M\times N\to M\underset{R}{\otimes}N$ 存在.

<!-- page 223 -->

证明 受本节开头的讨论启发, 考虑集合 $M\times N$ 上的自由 $\mathbb{Z}$-模 $F$, 其中形如

$$
(x+x',y)-(x,y)-(x',y)
$$

$$
(x,y+y')-(x,y)-(x,y')
$$

$$
(xr,y)-(x,ry)
$$

的元素生成一个 $\mathbb{Z}$-子模 $I$. 记 $M\underset{R}{\otimes}N:=F/I$, 并记 $(x,y)\in M\times N$ 在 $F/I$ 中的像为 $x\otimes y$. 今将证明映射 $M\times N\to M\underset{R}{\otimes}N$ 即所求.

根据自由模的定义, 给定交换群 $A$ 及映射 $B:M\times N\to A$ 相当于给定同态 $\beta:F\to A$, 对应关系由

$$
\beta(x,y)=B(x,y),(x,y)\in M\times N
$$

唯一确定. 因此 $B$ 是平衡积当且仅当 $\beta$ 在 $I$ 上为零, 作为特例 $M\times N\to F/I$ 也是平衡积; 此时令 $\bar{\beta}:F/I\to A$ 为 $\beta$ 诱导的同态. 平衡积 $B:M\times N\to A$ 与同态 $\bar{\beta}:M\underset{R}{\otimes}N\to A$ 的对应遂由

$$
\bar{\beta}(x\otimes y)=B(x,y)
$$

所刻画; 此式等价于定义 6.5.6 中图表的交换性.

引理 6.5.8 张量积 $M\underset{R}{\otimes}N$ 对 $M,N$ 满足函子性: 设若 $\varphi:M\to M',\psi:N\to N'$ 为模同态, 则存在唯一的同态 $\varphi\otimes\psi:M\underset{R}{\otimes}N\to M'\underset{R}{\otimes}N'$ 使下图交换.

$$
\begin{array}{ccc}M\times N&\longrightarrow&M\underset{R}{\otimes}N\\\overset{\varphi\times\psi}{\downarrow}&&\downarrow\exists!\varphi\otimes\psi\\M'\times N'&\longrightarrow&M'\underset{R}{\otimes}N'\end{array}
$$

证明 合成映射 $M\times N\xrightarrow{\phi\times\psi}M'\times N'\to M'\otimes N'$ 显然也是平衡积, 用定义 6.5.6 便得到唯一之 $\varphi\otimes\psi:M\otimes N\to M'\otimes N'$ 使上图交换. $\square$

以上引理的条件相当于要求

$$
(\varphi\otimes\psi)(x\otimes y)=\varphi(x)\otimes\psi(y).
$$

这唯一确定了同态 $\varphi\otimes\psi$. 由此刻画可知同态的张量积与同态的合成兼容:

$$
(\varphi\otimes\psi)\circ(\varphi'\otimes\psi')=(\varphi\circ\varphi')\otimes(\psi\circ\psi'),
$$

<!-- page 224 -->

前提是合成同态 $\varphi\circ\varphi'$ 和 $\psi\circ\psi'$ 有定义.

命题 6.5.9 给定环 $Q,R,S$ 和双模 ${}_{Q}M_{R},{}_{R}N_{S}$, 张量积 $M\underset{R}{\otimes}N$ 带有唯一的 $(Q,S)$-双模结构使得

$$
q(x\otimes y)s=qx\otimes ys,\quad q\in Q,\ s\in S.
$$

不妨设想符号 $\otimes_{R}$ 的作用是缩并掉邻接的 $R$-模结构.

证明 给定 $q\in Q$ 和 $s\in S$. 根据双模定义, $q$ 在 $M$ 上的左乘与 $s$ 在 $N$ 上的右乘分别给出 $M$ 和 $N$ 作为 $R$-模的自同态, 于是引理 6.5.8 给出由下式刻画的群同态

$$
M\underset{R}{\otimes}N\longrightarrow M\underset{R}{\otimes}N
$$

$$
x\otimes y\longmapsto qx\otimes ys.
$$

考虑所有 $q,s$ 便得到所求的双模结构.

注记 6.5.10 (双模的平衡积) 对于双模 ${}_{Q}M_{R}$, ${}_{R}N_{S}$, 同样可定义附加 $(Q,S)$-双模结构的平衡积 $B:M\times N\to A$, 其中我们要求 $A$ 是 $(Q,S)$-双模, 并对 $B$ 加上额外条件

$$
B(rx,ys)=rB(x,y)s,\quad r\in R,\ s\in S.
$$

不难验证 $M\times N\to M\underset{R}{\otimes}N$ 便是这样的平衡积, 并且满足与定义 6.5.6 类似的泛性质.
取 $Q=S=\mathbb{Z}$ 便回到原先情形.

引理 6.5.8 断言的函子性也有直截了当的推广, 我们得到函子

$$
\underset{R}{\otimes}:((Q,R)\text{-}\mathsf{Mod})\times((R,S)\text{-}\mathsf{Mod})\longrightarrow(Q,S)\text{-}\mathsf{Mod}
$$

$$
(M,N)\mapsto M\underset{R}{\otimes}N\text{ (对象层次)}
$$

$$
(\varphi,\psi)\longmapsto\varphi\otimes\psi\quad(\text{态射层次}).
$$

当 $R$ 交换时，按例 6.5.3 等同 $R$-Mod 与 $(R,R)$-Mod，可得函子

$$
\underset{R}{\otimes}:R\text{-}\mathsf{Mod}\times R\text{-}\mathsf{Mod}\longrightarrow R\text{-}\mathsf{Mod};
$$

进一步假设 $R=S$ 为域, 则一切化约到向量空间的张量积与双线性型.

接着探讨张量积函子一些标准的函子性质, 这在应用中是十分要紧的.

<!-- page 225 -->

命题 6.5.11 (张量积保持直和) 对任意左, 右 $R$-模族 $(N_{j})_{j\in J}$ 和 $(M_{i})_{i\in I}$, 存在自然同态

$$
(\prod_{i\in I}M_{i})\underset{R}{\otimes}(\prod_{j\in J}N_{j})\longrightarrow\prod_{(i,j)\in I\times J}M_{i}\underset{R}{\otimes}N_{j}\cup\cup
$$

$$
(\bigoplus_{i\in I}M_{i})\underset{R}{\otimes}\left(\bigoplus_{j\in J}N_{j}\right)\xrightarrow{\sim}\bigoplus_{(i,j)\in I\times J}M_{i}\underset{R}{\otimes}N_{j}
$$

它对变元 $(N_{j})_{j\in J}$ 和 $(M_{i})_{i\in I}$ 具备函子性. 当 $M_{i}$, $N_{j}$ 具有双模结构时, 此性质可以延伸到注记 6.5.10 版本的张量积.

证明 首先观察到显然的平衡积

$$
\prod_{i\in I}M_{i}\times\prod_{j\in J}N_{j}\longrightarrow\prod_{(i,j)\in I\times J}M_{i}\otimes_{R}N_{j}
$$

$$
((x_{i})_{i},(y_{j})_{j})\longmapsto(x_{i}\otimes y_{j})_{i,j}
$$

它在 $\bigoplus_{i\in I}M_{i}\times\bigoplus_{j\in J}N_{j}$ 上的限制的像落在 $\bigoplus_{(i,j)\in I\times J}M_{i}\otimes_{R}N_{j}$ 中, 因为仅涉及有限个非零的 $x_{i}\otimes y_{j}$. 这就给出了断言中的两个同态, 且记涉及直和的同态为 $\Phi$.

为了证明 $\Phi$ 为同构, 仅须验证对每个交换群 $A$ 有以下交换图表 (可参看定理 2.5.1)

$$
\begin{array}{c}\operatorname{Hom}\left(\left(\bigoplus_{i\in I}M_{i}\right)_{\overset{R}{R}}\left(\bigoplus_{j\in J}N_{j}\right),A\right)\xrightarrow{\sim}\operatorname{Bil}\left(\bigoplus_{i}M_{i},\bigoplus_{j}N_{j};A\right)\\\uparrow_{\Phi^*}\operatorname{拉回}\xrightarrow{\simeq\downarrow\text{限制}}\prod_{i,j}\operatorname{Bil}(M_{i},N_{j};A)\\\simeq\uparrow\\\operatorname{Hom}\left(\left(\bigoplus_{i,j}M_{i}\otimes_{\overset{R}{R}}N_{j}\right),A\right)\xrightarrow{\sim}\prod_{i,j}\operatorname{Hom}\left(M_{i}\otimes_{\overset{R}{R}}N_{j},A\right)\end{array}
$$

其中 $\mathrm{Hom}=\mathrm{Hom}_{\mathrm{Ab}}$. 一切在注记 6.5.10 的情形有显然的推广.

命题 6.5.12 (张量积的结合约束) 设 $Q,R,S,T$ 为环. 存在典范同构

$$
M\underset{R}{\otimes}(M'\underset{S}{\otimes}M'')\longrightarrow(M\underset{R}{\otimes}M')\underset{S}{\otimes}M''
$$

$$
x\otimes(y\otimes z)\longmapsto(x\otimes y)\otimes z.
$$

这里“典范同构”意味将双模 $QM_{R}$, $RM_{S}^{\prime}$, $SM_{T}^{\prime\prime}$ 视为变元, 而同构的两端皆视为从

$$
((Q,R)\text{-}\mathsf{Mod})\times((R,S)\text{-}\mathsf{Mod})\times((S,T)\text{-}\mathsf{Mod})
$$

<!-- page 226 -->

到 $(Q,T)$-Mod 的函子.

证明 为了简化论述, 取 $Q=T=\mathbb{Z}$. 注意到对任意交换群 $(A,+)$, 在范畴 Ab 中有

$$
\mathrm{Hom}\left((M\underset{R}{\otimes}M')\underset{S}{\otimes}M'',A\right)=\mathrm{Bil}\left((M\underset{R}{\otimes}M')\times M'';A\right).
$$

我们断言右项典范同构于“三元平衡积”所成的群, 亦即满足下述条件的映射 $D:M\times M'\times M''\to A$:

(i) $D(x+x',y,z)=D(x,y,z)+D(x',y,z);$

(ii) 同上, 但改为对变元 $y$, $z$ 操作;

(iii) $D(xr,y,sz)=D(x,rys,z)$, 其中 $r\in R,s\in S$.

诚然, 给定如此的 $D$, 对每个固定的变元 $z\in Z$, 映射 $D(\cdot,\cdot,z)$ 属于 $\mathrm{Bil}(M\times M';A)$, 故存在同态 $B(\cdot,z):M\underset{R}{\otimes}M''\to A$ 使得 $D(x,y,z)=B(x\otimes y,z)$. 现在变动 $z$. 从 $D$ 的性质与 $M\underset{R}{\otimes}M'$ 的右 $S$-模结构可知

$$
B(x\otimes y,z+z')=B(x\otimes y,z)+B(x\otimes y,z'),
$$

$$
B(x\otimes y,sz)=B(x\otimes ys,z)=B((x\otimes y)s,z),\quad s\in S.
$$

进而 $B\in\mathrm{Bil}\left((M\underset{R}{\otimes}M')\times M'';A\right)$，相应的同态 $\varphi:(M\underset{R}{\otimes}M')\underset{S}{\otimes}M''\to A$ 由等式

$$
\varphi((x\otimes y)\otimes z)=D(x,y,z).
$$

刻画. 以上每一步都可以倒转, 因而得到双射 $B\leftrightarrow D$. 同理,

$$
\begin{aligned}\operatorname{Hom}\left(\mathcal{M}\underset{R}{\otimes}(M'\underset{S}{\otimes}M''),A\right)&=\operatorname{Bil}\left(M\times(M'\underset{S}{\otimes}M'');A\right)\\&=\{D:M\times M'\times M''\to A,\text{ 三元平衡积}\},\end{aligned}
$$

而且若首项里的同态 $\psi$ 对应末项的 $D$, 那么 $\psi(x\otimes(y\otimes z))=D(x,y,z)$. 由于 $A$ 可任取, 从定理 2.5.1 遂得 $M\underset{R}{\otimes}(M'\underset{S}{\otimes}M'')\xrightarrow{\simeq}(M\underset{R}{\otimes}M')\underset{S}{\otimes}M''$ 使得 $(x\otimes y)\otimes z\mapsto x\otimes(y\otimes z)$. 此同构对 $M,M',M''$ 的函子性是自明的. $\square$

命题 6.5.13 (张量积的幺元) 设 $R$, $S$ 为环. 利用环的乘法结构将 $R$ 和 $S$ 分别视为 $(R,R)$-双模和 $(S,S)$-双模, 则存在典范同构

$$
M\underset{S}{\otimes}S\xrightarrow{\sim}M\xleftarrow{\sim}R\underset{R}{\otimes}M
$$

$$
m\otimes s\longmapsto ms
$$

$rm\longleftrightarrow r\otimes m$

<!-- page 227 -->

其中 $RMS$ 视为变元, 上述三项皆视为 $(R,S)$-Mod 到自身的函子.

证明 以下仅证明 $M\underset{S}{\otimes}S\rightsquigarrow M$，另一侧完全类似。以 $\mathrm{Hom}_{(R,S)}$ 表 $(R,S)$-Mod 的 Hom. 对任意 $(R,S)$-双模 $A$ 都有

$$
\begin{array}{c}\operatorname{Hom}_{(R,S)}(M,A)\xleftrightarrow{1:1}\left\{M\underset{S}{\otimes}S\xrightarrow{\text{平衡积}}A\right\}\xleftrightarrow{1:1}\operatorname{Hom}_{(R,S)}\left(M\underset{S}{\otimes}S,A\right)\\\phi\xleftarrow{\quad}B\xmapsto{\varphi(m\otimes s)=B(m,s)}\varphi.\end{array}
$$

第一个双射由 $\phi(m)=B(m,1)$ 给出, 这是因为 $B(m,s)=B(ms,1)$ 故 $B$ 由 $\phi$ 确定,而平衡积性质转译为双模同态的性质

$$
r\phi(m)s=rB(m,1)s=B(rm,s)=B(rms,1)=\phi(rms).
$$

第二个双射是张量积的泛性质． 综上 $\varphi(m\otimes s)=\phi(ms)$． 于是加法群的同构 $\mathrm{Hom}_{(R,S)}(M,A)\xrightarrow{\phi\mapsto\varphi}\mathrm{Hom}_{(R,S)}(M\underset{S}{\otimes}S,A)$ 无非是对 $m\otimes s\mapsto ms$ 作拉回；应用定理 2.5.1 便完成证明． $\square$

以下考虑的交换约束仅在 $R$ 交换时才有意义, 此时由例 6.5.3 可以将 $R$-模一律视为 $(R,R)$-双模.

命题 6.5.14 (张量积的交换约束) 设 R 为交换环, 存在典范同构

$$
c(M,N):M\underset{R}{\otimes}N\xrightarrow{\sim}N\underset{R}{\otimes}M
$$

$$
x\otimes y\longmapsto y\otimes x
$$

两边都视为以 $M$, $N$ 为变元的函子 $(R\text{-}\mathsf{Mod})\times(R\text{-}\mathsf{Mod})\to R\text{-}\mathsf{Mod}$. 它满足 $c(N,M)\circ c(M,N)=\text{id}_{M\otimes N}$.

证明 对注记 6.5.10 中考虑的满足 $B(rm,sn)=rB(m,n)s$ 的平衡积集合 $\mathrm{Bil}(M,N;A)$ (其中 $A$ 是任意 $R$-模), 存在自然双射

$$
c(M,N;A):\text{Bil}(M,N;A)\to\text{Bil}(N,M;A)
$$

$$
B\mapsto[B^{\text{op}}:(n,m)\mapsto B(m,n)].
$$

根据该注记提及的泛性质, 立得自然同构 $c(M,N):M_{R}\otimes N\to N_{R}\otimes M$, 满足 $c(M,N)(x\otimes y)=y\otimes x$. 由显然的等式 $c(N,M;A)\circ c(M,N;A)=\text{id}$ 得出 $c(N,M)\circ c(M,N)=\text{id}.\square$
推论 6.5.15 对任意交换环 $R$, 资料 $R\text{-Mod},\otimes_{R}R$ 连同上述典范同构构成对称幺半范

<!-- page 228 -->

畴 (见定义 3.1.1, 3.3.4).

证明 运用例 6.5.3, 命题 6.5.12, 6.5.13 和 6.5.14. 幺半范畴和辫结构的公理容易从上述同构的刻画 (如 $x\otimes(y\otimes z)\mapsto(x\otimes y)\otimes z$ 和 $x\otimes y\mapsto y\otimes x$ 等) 直接验证. ☐

上述各种性质并用, 就得到以下熟知的结果.

推论 6.5.16 设 $M$, $N$ 为交换环 $R$ 上的自由模, 分别取基 $X$, $Y$, 则 $M\underset{R}{\otimes}N$ 也是自由 $R$-模, 以 $X\times Y\xleftrightarrow{1:1}\{x\otimes y:x\in X,y\in Y\}$ 为其基. 特别地, $\operatorname{rk}_{R}(M\underset{R}{\otimes}N)=\operatorname{rk}_{R}(M)\operatorname{rk}_{R}(N)$.

# 6.6 环变换

对于给定的环 $R$, $S$, 如何以函子联系它们的模范畴 $R$-Mod 和 $S$-Mod? 诸函子间又有何联系? 这类课题不单有理论上的兴趣, 在表示论, 交换代数等学科中的应用也无所不在. 本节将运用双模的语言, 就 Hom 和张量积函子予以剖析.

首先考虑 Hom 函子. 注记 6.1.8 表明模范畴中的 Hom 自然地形成加法群. 今考虑其上的模结构.

约定 6.6.1 取定环 $R$. 对于左模 $RM$, $RM'$, 本节将同态集 $\text{Hom}(RM,RM')$ 在 $M$ 上的作用以右乘表示:

$$
\text{Hom}(_{R}M,_{R}M')\ni f:m\longmapsto mf\in M'.
$$

对于 $M_{R}$, $M'_{R}$ 的情形, 同态集 $\mathrm{Hom}(M_{R},M'_{R})$ 在 $M$ 上的作用以左乘表示:

$$
\text{Hom}(M_{R},M'_{R})\ni f:m\longmapsto fm\in M'.
$$

在左模情形, 约定中同态的位置和一般惯例是颠倒的. 此处写法的优势在于模同态的性质可以看作乘法结合律: 对任意 $r\in R$ 和 $m\in M$,

$$
(rm)f=r(mf)\text{（左模）}
$$

$$
f(mr)=(fm)r.\tag{右模}
$$

定义6.6.2 设 $Q,R,S$ 为环. 对于双模 $QM_{R}$, $QM'_{S}$, 它们作为左 $Q$-模的 Hom 群 $\operatorname{Hom}_{(Q}M_{,Q}M')$ 具备自然的 $(R,S)$-双模结构如下: 对任意 $f\in\operatorname{Hom}_{(Q}M_{,Q}M')$,

$$
rfs:m\longmapsto\underbrace{((mr)f)}_{\in M}^{e_{M'}}s,\quad r\in R,\ s\in S.
$$

<!-- page 229 -->

类似地, 对于 $RMS_{Q}M'_{S}$, 它们作为右 $S$-模的 Hom 群 $\operatorname{Hom}(M_{S},M'_{S})$ 具备自然的 $(Q,R)$-双模结构: 对任意 $f\in\operatorname{Hom}(M_{S},M'_{S})$,

$$
qfr:m\longmapsto q\underbrace{f(rm)}_{\in M}^{\in M'},q\in Q,r\in R.
$$

从结合律诠释, 这些定义十分自然, 而双模性质的验证也是容易的; 显然 $\mathrm{Hom}(-,-)$ 给出从 $((Q,R)\text{-}\mathsf{Mod})^{\mathrm{op}}\times(Q,S)\text{-}\mathsf{Mod}$ 到 $(R,S)\text{-}\mathsf{Mod}$ 的函子.

例 6.6.3 (对偶函子) 取 $M'={}_{R}R_{R}$, 便得到函子 $\operatorname{Hom}(-,{}_{R}R):(R\text{-}\mathsf{Mod})^{op}\to\mathsf{Mod}-R$ 和 $\operatorname{Hom}(-,R_{R}):(\mathsf{Mod}-R)^{op}\to R\text{-}\mathsf{Mod}$. 这推广了线性代数中对偶空间的构造.

注记 6.6.4 当 $Q=R=S$ 为交换环时，范畴 $R$-Mod 里的 Hom 集不仅仅是加法群，它本身还是 $R$-Mod 的对象（参看例 6.5.3）；事实上，$R$ 在模同态 $f:M\to N$ 上的纯量乘法无非是 $rf:m\mapsto rf(m)$，这是线性代数中熟知的构造。由此可以直接验证同态的合成是 $R$-双线性型：对于 $f\in\operatorname{Hom}_{R}(M,N)$，$g\in\operatorname{Hom}_{R}(L,M)$ 和 $r\in R$，恒有 $(rf)g=r(fg)=f(rg)$。

从 $R$-Mod 标准的幺半范畴结构 (推论 6.5.15), 可径行验证它对自身构成充实范畴, 参看 §3.4. 这种自为充实的 Hom-结构在数学中十分常见, 惯称为内 Hom.

张量积最根本的性质之一在于它和 Hom-函子的伴随性, 归根结底, 这无非是张量积泛性质的下述改写.

# 定理 6.6.5 设 $Q,R,S$ 为环. 存在典范同构

$$
\mathrm{Hom}_{(Q,S)-\mathsf{Mod}}\left(M\underset{R}{\otimes}N,A\right)\xrightarrow{\sim}\mathrm{Hom}_{(R,S)-\mathsf{Mod}}(N,\mathrm{Hom}_{(Q}M,_{Q}A))
$$

$$
\varphi\longmapsto[y\mapsto[x\mapsto\varphi(x\otimes y)]],
$$

和

$$
\mathrm{Hom}_{(Q,S)-\mathsf{Mod}}\left(M\underset{R}{\otimes}N,A\right)\xrightarrow{\sim}\mathrm{Hom}_{(Q,R)-\mathsf{Mod}}(M,\mathrm{Hom}(N_{S},A_{S}))
$$

$$
\varphi\longmapsto[x\mapsto[y\mapsto\varphi(x\otimes y)]],
$$

同构两端视为以 $QM_{R}$, $RN_{S}$ 和 $QA_{S}$ 为变元的函子

$$
((Q,R)\text{-}\mathsf{Mod})^{\text{op}}\times((R,S)\text{-}\mathsf{Mod})^{\text{op}}\times((Q,S)\text{-}\mathsf{Mod})\to\text{Ab.}
$$

证明 先证第一个断言. 根据注记 6.5.10, $\text{Hom}_{(Q,S)-\text{Mod}}\left(M\underset{R}{\otimes}N,A\right)$ 等同于从 $M\times N$ 到 $A$ 的所有平衡积 $B$ (记入 $(Q,S)$-双模结构) 所成的加法群; 记此对应为 $\varphi\leftrightarrow B$. 给

<!-- page 230 -->

定平衡积 $B:M\times N\to A$ 相当于给定映射 $N\ni y\mapsto B(\cdot,y)=\varphi(\bullet\otimes y)$，记之为 $\Phi$，平衡积的定义转译为

◇$\Phi\in\operatorname{Hom}(N,\operatorname{Hom}(M,A))$(右侧是加法群范畴 $\mathsf{Ab}$ 的 $\mathrm{Hom}$);

◇ qm 在 $\Phi(n)$ 下的像 (即 $B(qm,n)$) 等于 m 在 $\Phi(n)$ 下的像 (即 $B(m,n)$) 左乘以 q, 简言之 $\Phi(n)\in\operatorname{Hom}_{(QM,QA)}$;

◇ 对 $\Phi(n)$ 采取约定 6.6.1, 则有 $m\Phi(ns)=B(m,ns)=B(m,n)s=(m\Phi(n))s$;

◇ 同上, $mr\Phi(n)=B(mr,n)=B(m,rn)=m\Phi(rn)$.

根据定义 6.6.2, 末两条相当于说 $\Phi(n)s=\Phi(ns)$, $\Phi(rn)=r\Phi(n)$, 因此给定平衡积 $B:M\times N\to A$ 相当于给定 $(R,S)$-双模的同态 $\Phi:N\to\operatorname{Hom}_{(Q}M,_{Q}A)$. 同构 $\varphi\mapsto B\mapsto\Phi$ 的函子性是自明的.

第二个断言的证明完全类似, 考虑映射 $x\mapsto B(x,\cdot)=\varphi(x\otimes\bullet)$ 即可.

推论 6.6.6 设 $M$ 为 $(Q,R)$-双模, 则函子

$$
M\underset{R}{\otimes}-(R,S)\text{-}\mathsf{Mod}\to(Q,S)\text{-}\mathsf{Mod}
$$

有右伴随函子 $\mathrm{Hom}_{(Q}M,_{Q}(-)$). 类似地, 设 $N$ 为 $(R,S)$-双模, 则函子

$$
-\underset{R}{\otimes}N:(Q,R)\text{-}\mathsf{Mod}\to(Q,S)\text{-}\mathsf{Mod}
$$

有右伴随函子 $\mathrm{Hom}(N_{S},(-)_{S})$. 两者的伴随同构皆来自定理 6.6.5.

证明 回忆伴随函子之定义 2.6.1.

回归本节开始的设定: 令 $f:R\to S$ 为环同态, 则 $S$ 具有 $(R,S)$-双模和 $(S,R)$-双模结构: 律定 $R$ 在 $S$ 上的左, 右乘法分别为

$$
rs:=f(r)s,\quad sr:=sf(r),
$$

等式右侧表示 $S$ 中的乘法. 因此函子 $-\otimes_{R}S$ 和 $S\otimes_{R}-$ 等有意义. 另一方面, 从定义 6.6.2 又可以得到函子 $\operatorname{Hom}(S_{R},(-)_{R}):\operatorname{Mod}-R\to\operatorname{Mod}-S$ 和 $\operatorname{Hom}(_{R}S,_{R}(-)):R-\operatorname{Mod}\to S-\operatorname{Mod}$; 与定义 6.6.2 不同的是此处只有 $S$ 是双模, 然而从例 6.5.2 可知 $(-)_{R}=\mathbb{Z}(-)_{R}$, $_{R}(-)={}_{R}(-)_{\mathbb{Z}}$ 等等, 故无妨碍.

另一方面, 由于任意左 $S$-模 $M$ 可借由 $rm:=f(r)m$ 变成左 $R$-模, 右模亦同, 同态 $f$ 导出所谓的拉回或忘却函子

$$
\mathcal{F}_{R\to S}:\text{Mod-}S\longrightarrow\text{Mod-}R,
$$

$$
_{R\to S}\mathcal{F}:S\text{-}\mathsf{Mod}\longrightarrow R\text{-}\mathsf{Mod}.
$$

<!-- page 231 -->

引理6.6.7 存在函子之间的同构

$$
\text{Hom}(_{S}S, _{S}(-))\simeq _{R\to S}\mathcal{F}\simeq _{R}S\underset{S}{\otimes}-,
$$

$$
\text{Hom}(S_{S},(-)_{S})\simeq\mathcal{F}_{R\to S}\simeq-\underset{S}{\otimes}S_{R}.
$$

证明处理第二条即可. 考虑模 $M_{S}$, 模同态的定义蕴涵了交换群的同构

$$
\text{Hom}(S_{S},M_{S})\overset{\sim}{\longrightarrow}M
$$

$$
\varphi\longmapsto\varphi(1).
$$

这里仍沿用约定 6.6.1. 由于 $(\varphi r)(1)=\varphi(r\cdot1)=\varphi(1\cdot f(r))=\varphi(1)f(r)$, 前述同构给出 $\mathrm{Hom}(SS,SM)\xrightarrow{\sim}\mathcal{F}_{R\to S}(M)$; 它对 $M$ 的函子性是容易验证的.

另一方面, 命题 6.5.13 给出右 $S$-模的自然同构 $M\underset{S}{\otimes}S_{S}\overset{}{\to}M$ 映 $m\otimes s$ 为 $ms$. 回忆 $M\underset{S}{\otimes}S$ 的右模结构可知 $\mathcal{F}_{R\to S}(M\underset{S}{\otimes}S_{S})=M\underset{S}{\otimes}\mathcal{F}_{R\to S}(S_{S})=M\underset{S}{\otimes}S_{R}$. $\square$

推论 6.6.8 设 $f:R\to S$ 为环同态. 以下每个图表

![](../images/3c05fc502e02f507c3aa97b6.png)

![](../images/e84e3c1e5686496a2f6a7c1e.png)

中的函子皆具有如下所示的伴随关系:

![](../images/db251eeccd634ac01d36bf41.png)

*右伴随*

涉及的伴随同构皆来自定理 6.6.5.

证明 左模和右模情形的证明相同, 下面仅考虑左模 $R M, S N$. 引理 6.6.7 配合定理 6.6.5 蕴涵

$$
\begin{aligned}\operatorname{Hom}_{(RM,R\to S}\mathcal{F}(SN))&\simeq\operatorname{Hom}_{(RM,\operatorname{Hom}(SS,SN))}\\&\simeq\operatorname{Hom}_{\left(S\otimes_{R}M,SN\right)}\end{aligned}
$$

<!-- page 232 -->

其中每一步都是典范同构, 因而给出了 $(S\underset{R}{\otimes}-,_{R\to S}\mathcal{F})$ 的伴随关系. 同理

$$
\begin{aligned}\operatorname{Hom}_{(R\to S}\mathcal{F}(SN),RM)&\simeq\operatorname{Hom}\left(_{RS}\otimes_{S}N,RM\right)\\&\simeq\operatorname{Hom}_{(SN,\operatorname{Hom}(RS,RM))},\end{aligned}
$$

每一步都是典范同构. 明所欲证.

对给定的环同态 $f:R\to S$，推论 6.6.8 中的函子也标作

$$
P_{R\to S}:=-\underset{R}{\otimes}S,\quad I_{R\to S}:=\operatorname{Hom}(S_{R},(-)_{R});
$$

$$
_{R\to S}P:=_{S}S\otimes_{R}-,\quad_{R\to S}I:=\operatorname{Hom}(_{R}S,_{R}(-)).
$$

字母 $P$ 暗示“投射”, $I$ 暗示“归纳”, 它们显然都是加性函子. 实践中往往需要上述伴随同构的显式描述. 以伴随对 $(R\to_{S}P,R\to_{S}\mathcal{F})$ 为例, 证明中的同构按定义铺开为

$$
\mathrm{Hom}_{(R}M,_{R\to S}\mathcal{F}(SN))\longrightarrow\mathrm{Hom}_{(R}M,\mathrm{Hom}_{(SS,SN))}\longrightarrow\mathrm{Hom}_{(S\otimes R}M,SN)
$$

$$
f\longmapsto[m\mapsto[s\mapsto s(mf)]]\longmapsto[s\otimes m\mapsto s(mf)];\tag{6.2}
$$

右模情形亦同. 这是实际操作张量积时常用的公式.

引理 6.6.9 考虑环同态 $Q\xrightarrow[f]{gf}R\xrightarrow[g]{}S$ . 相应的忘却函子满足等式

$$
\mathcal{F}_{Q\to R}\circ\mathcal{F}_{R\to S}=\mathcal{F}_{Q\to S},
$$

$$
Q\to R\mathcal{F}\circ R\to S\mathcal{F}=Q\to S\mathcal{F};
$$

而函子 $P,I$ 满足同构

$$
P_{R\to S}\circ P_{Q\to R}\simeq P_{Q\to S},\quad I_{R\to S}\circ I_{Q\to R}\simeq I_{Q\to S},
$$

$$
R\to SP\circ Q\to RP\simeq Q\to SP,\quad R\to SI\circ Q\to RI\simeq Q\to SI.
$$

证明 忘却函子 $\mathcal{F}$ 的情形是自明的. 其余运用推论 6.6.8 和伴随函子的合成性质 (命题 2.6.11) 即可导出; 左模和右模的情形当然是类似的. $\square$

以下考虑 $R$ 为交换环的情形, 推论 6.5.15 断言 $(R\text{-}\mathsf{Mod},\otimes,\ldots)$ 构成幺半范畴. 关于幺半函子的概念见定义 3.1.7.

<!-- page 233 -->

命题 6.6.10 对交换环之间的同态 $R\to S$，函子 $P_{R\to S}:R\text{-Mod}\to S\text{-Mod}$ 具备自然的幺半函子结构.

证明 我们只给出幺半函子所需的函子同构 $P_{R\to S}(-)\underset{S}{\otimes}P_{R\to S}(-)\xrightarrow[\xi]{\sim}P_{R\to S}\left(-\underset{R}{\otimes}-\right)$.
回忆到 $P_{R\to S}(M)=M\underset{R}{\otimes}S$; 对于 $R$-模 $M$, $N$, 取以下诸同构的合成为 $\xi(M,N)$:

$$
(M\mathop{\otimes}_{R}S)\mathop{\otimes}_{S}(N\mathop{\otimes}_{R}S)\nrightarrowtail(M\mathop{\otimes}_{R}S)\mathop{\otimes}_{S}(S\mathop{\otimes}_{R}N)\nrightarrowtail M\mathop{\otimes}_{R}(S\mathop{\otimes}_{R}N)\nrightarrowtail(M\mathop{\otimes}_{R}N)\mathop{\otimes}_{R}S
$$

$$
(x\otimes s)\otimes(y\otimes t)\longmapsto(x\otimes s)\otimes(t\otimes y)\longmapsto(x\otimes st\otimes y)\longmapsto(x\otimes y)\otimes st
$$

其中第一步和最后一步是 $\otimes_{R}$ 的交换约束 (命题 6.5.14), 中间是结合约束与幺元约束 $S\otimes_{S}\overset{\sim}{\to}S$ (命题 6.5.13) 的应用. 从第二行的描述容易验证定义 3.1.7 中的交换图表,而条件 $P_{R\to S}(R)=S$ 是幺元约束的直接推论. $\square$

# 6.7 主理想环上的有限生成模

本节的环都是非零含幺交换整环. 为环 $R$ 的主理想引进标准的符号 $(a):=Ra$，其中 $a\in R$. 留意到 $(a)(b)=(ab)$. 现在将关于挠元与挠部分的一般定义 6.2.1 施于整环 $R$. 任意 $R$-模 $M$ 的所有挠元构成一个子模 $M_{tor}\subset M$，称为挠子模: 这是因为 $ax=0$，$by=0$ 蕴涵 $ab(x+y)=0$. 对于主理想 $(a)$，相应的挠部分 $M[\alpha]\subset M$ 简记为 $M[a]$.

定义6.7.1 设 $M$ 为 $R$-模. 其无挠商定义为商模

$$
M_{\mathrm{tf}}:=M/M_{\mathrm{tor}}.
$$

注意到任意模同态 $\varphi:M\to N$ 都满足 $\varphi(M_{\text{tor}})\subset N_{\text{tor}}$, 从而诱导 $\varphi_{\text{tf}}:M_{\text{tf}}\to N_{\text{tf}}$. 显然无挠商 $M\mapsto M_{\text{tf}}$ 实际给出一个函子.

引理 6.7.2 任意 R-模 M 的无挠商 $M_{tf}$ 都是无挠模. 对商同态 $M\to M_{tf}$ 的拉回给出自然同构

$$
\text{Hom}_{R}(M_{\text{tf}},N)\to\text{Hom}_{R}(M,N),\quad\text{当 }N\text{ 为无挠 }R\text{-模}.
$$

记 $R\text{-}\mathrm{Mod}_{\mathrm{tf}}$ 为所有无挠 $R$-模构成的全子范畴, 那么函子 $M\mapsto M_{\mathrm{tf}}$ 连同上述同构给出了包含函子 $R\text{-}\mathrm{Mod}_{\mathrm{tf}}\to R\text{-}\mathrm{Mod}$ 的左伴随. 此即无挠商的泛性质.

证明 设 $\bar{x}\in M_{\mathrm{tf}}$ 为挠元，并取原像 $x\in M$；仅须证明 $x\in M_{\mathrm{tor}}$ 即可得到第一个断言。设 $r\in R,r\neq0$ 且 $r\bar{x}=0$，则 $rx\in M_{\mathrm{tor}}$；再取非零的 $s\in R$ 使得 $srx=0$ 便导出 $x\in M_{\mathrm{tor}}$。

今设 $N$ 无挠, $\varphi\in\operatorname{Hom}_{R}(M,N)$. 应用性质 $\varphi(M_{\mathrm{tor}})\subset N_{\mathrm{tor}}=\{0\}$ 和命题 6.1.10

<!-- page 234 -->

立得分解 $\varphi=[M\to M_{tf}\xrightarrow{\varphi_{tf}}N]$.

约定 6.7.3 本节后续部分一律假设 $R$ 为主理想环 (见定义 5.3.7).

引理 6.7.4 设 $E$ 为自由 $R$-模, 则 $E$ 的任意子模 $M$ 皆自由, 而且 $\mathrm{rk}_{R}(M)\leq\mathrm{rk}_{R}(E)$. 关于自由模 $E$ 的基与秩 $\mathrm{rk}_{R}(E)$, 请参看定义 6.3.9.

证明注意到 $M$ 无挠. 选定 $E$ 的基 $X$ 并考虑集合

$$
\mathcal{P}:=\left\{\begin{array}{l}(Y,Y',b):\begin{array}{l}Y'\subset Y:X\text{ 的子集 }\\M_{Y}:=M\cap\sum_{y\in Y}Ry\text{ 是自由模 }\\b:Y'\to M\text{ 为映射 }\\\{b(y):y\in Y'\}\text{ 构成 }M_{Y}\text{ 的基 }\end{array}\end{array}\right\}.
$$

赋 $\mathcal{P}$ 以偏序

$$
(Y,Y',b)\leq(Y_{1},Y'_{1},b_{1})\iff(Y\subset Y_{1})\wedge(Y'\subset Y'_{1})\wedge(b_{1}|_{Y'}=b).
$$

显然 $\mathcal{P}$ 非空 (它包含 $Y=Y'=\varnothing$), 且其中每个链都有上界: 取链中诸 $Y'\subset Y$ 的并 $\mathcal{Y}'\subset\mathcal{Y}$ 并将诸函数 $b$ 粘合为 $\mathcal{Y}'\to B$, 便给出 $M_{\mathcal{Y}}$ 的基. Zorn 引理 (定理 1.3.6) 确保 $(\mathcal{P},\leq)$ 有极大元, 我们仅须证明其中的极大元 $(Y,Y',b)$ 必满足 $Y=X$, 此时 $\mathrm{rk}_{R}(M)=|Y'|\leq|X|=\mathrm{rk}_{R}(E)$.

假设 $(Y,Y',b)\in\mathcal{P},Y\neq X$. 对于 $x\in X\smallsetminus Y$, 定义理想

$$
\mathfrak{a}:=\left\{a\in R:\left(ax+\sum_{y\in Y}Ry\right)\cap M\neq\varnothing\right\}.
$$

1. 若 $\mathfrak{a}=\{0\}$ 则 $M_{Y\sqcup\{x\}}=M_{Y}$, 此时取 $Y_{1}=Y\sqcup\{x\}$, $Y_{1}'=Y'$ 和 $b_{1}=b$ 就得到 $\mathcal{P}$ 中严格大于 $(Y,Y',b)$ 的元素.

2. 若 $\mathfrak{a}\neq\{0\}$, 取非零元 $a\in R$ 使得 $\mathfrak{a}=(a)$, 并且取 $m_{x}\in M$ 使得

$$
m_{x}\in ax+\sum_{y\in R}Ry.
$$

任意 $M_{Y\sqcup\{x\}}$ 中的元素 $m'$ 如在 $E$ 中以 $Y\sqcup\{x\}$ 展开, 则 $x$ 的系数必属于 $(a)$, 因而存在 $r\in R$ 使得 $m'-rm_{x}\in M_{Y}$. 由此可知

$$
M_{Y\sqcup\{x\}}=Rm_{x}\oplus M_{Y},
$$

<!-- page 235 -->

从而可以取 $Y_{1}:=Y\sqcup\{x\}$, $Y'_{1}:=Y'\sqcup\{x\}$, $b_{1}:Y_{1}\to M$ 满足 $b|_{Y'}=b$, $b(x)=m_{x}$, 它们给出 $\mathcal{P}$ 中严格大于 $(Y,Y',b)$ 的元素.

综上可知 $(\mathcal{P},\leq)$ 的极大元 $(Y,Y',b)$ 必满足 $Y=X$.

当 $\text{rk}_{R}(E)=|X|$ 有限时, 证明中 $(\mathcal{P},\leq)$ 里极大元的存在性是明白的, 不需 Zorn 引理.
作为一则应用, 我们得到以下的直和分解.

命题 6.7.5 设 $M$ 为 $R$-模, 而且 $M_{\mathrm{tf}}$ 有限生成. 那么 $M_{\mathrm{tf}}$ 是自由模, 并且存在有限秩自由子模 $E\subset M$ 使得 $M=M_{\mathrm{tor}}\oplus E$.

证明 选定有限生成无挠 $R$-模 $M_{\mathrm{tf}}$ 的一个有限生成集 $X$，取其中极大的线性无关子集 $Y$。对每个 $x\in X\setminus Y$，我们未必能将 $x$ 表成 $Y$ 的线性组合，然而因为 $Y\sqcup\{x\}$ 线性相关，总存在 $a_{x}\in R$，$a_{x}\neq0$ 使得 $a_{x}x\in\sum_{y\in Y}Ry$。置 $a:=\prod_{x\in X\setminus Y}a_{x}$，则同态

$$
M_{\mathrm{tf}}\longrightarrow\bigoplus_{y\in Y}Ry=R^{\oplus Y}
$$

$$
m\longmapsto am
$$

是单射; 从引理 6.7.4 立得 $M_{tf}$ 是有限秩自由模.

选取 $M_{\mathrm{tf}}$ 的基 $B$, 并为每个 $\bar{b}\in B$ 拣选原像 $b\in M$. 容易验证 $E:=\sum_{\bar{b}\in B}Rb=\bigoplus_{\bar{b}\in B}Rb$ 是 $M$ 的自由子模, 而且 $M\to M_{\mathrm{tf}}$ 限制为同构 $E\rightsquigarrow M_{\mathrm{tf}}$. 由此知 $M=M_{\mathrm{tor}}\oplus E$.

基于命题 6.7.5, 将有限生成 R-模的研究化约到 $M=M_{tor}$ 情形兴许是方便的, 此时有以下分解. 请回忆主理想环 R 必是唯一分解环 (定理 5.7.5).

引理 6.7.6 假设 $R$-模 $M$ 满足 $\operatorname{ann}(M)\neq\{0\}$, 设 $R$ 中元素 $\prod_{i=1}^{m}p_{i}^{n_i}$ 生成理想 $\operatorname{ann}(M)$, 其中 $p_{1},\ldots,p_{m}$ 是 $R$ 中互不整除的不可约元. 则 $M$ 有直和分解

$$
M=\bigoplus_{i=1}^{m}M[p_{i}^{n_i}].
$$

分解中对应到 $p=p_{i}$ 的子模还可以更内禀地写作 $M[p^{\infty}]:=\bigcup_{n\geq0}M[p^{n}]$, 称作 $M$ 的 $p$-准素部分.

证明 可视 $M$ 为 $R/(\prod_{i=1}^{m}p_{i}^{n_i})$ 上的模. 置 $I_{i}:=(p_{i}^{n_i})$, 主理想环的唯一分解性质蕴涵 $(\prod_{i}p_{i}^{n_i})=\bigcap_{i}I_{i}$, 而且 $I_{1},\ldots,I_{m}$ 满足定理 5.5.2 的前提, 故

$$
R/(\prod_{i=1}^{m}p_{i}^{n_i})\to\prod_{i=1}^{m}R/(p_{i}^{n_i}).
$$

引理 6.2.5 给出相应的直和分解 $M=\bigoplus_{i=1}^{m}M_{i}$, 其中每个 $M_{i}$ 实际是 $R/(p_{i}^{n_i})$-模; 由条

<!-- page 236 -->

件可知对任意 $N$ 皆有 $(\prod_{j\neq i}p_{j}^{n_j})+(p_{i}^{N})=R$, 由此容易导出 $M_{i}=M[p_{i}^{n_i}]=M[p_{i}^{\infty}].\square$

现在一切就绪, 可以着手证明主理想环上的模的结构定理及其推论.

定理 6.7.7 (初等因子定理) 设 $E$ 为秩 $n$ 的自由 $R$-模 $(n\in\mathbb{Z}_{\geq0})$, $M$ 为其子模, 则存在 $E$ 的基 $\{e_{1},\ldots,e_{n}\}$ 及理想族 $\mathfrak{d}_{i}=(d_{i})$, $i=1,\ldots,n$, 满足于

$\diamond\mathfrak{d}_{1}\supset\cdots\supset\mathfrak{d}_{n};$

◇ 定义 $0\leq k\leq n$ 使得 $\mathfrak{o}_{i}\neq(0)\iff i\leq k$, 则元素

$$
d_{i}e_{i},\quad1\leq i\leq k
$$

构成 $M$ 的基.

如此的理想链 $\mathfrak{d}_{1}\supset\mathfrak{d}_{2}\supset\cdots\supset\mathfrak{d}_{n}$ 由模 $E$ 和 $M$ 完全确定, 其中的真理想由 $E/M$ 的同构类完全确定.

证明 先证明这样一组基的存在性. 对任意 $\lambda\in Hom_{R}(E,R)$，像集 $\lambda(M)$ 是 R 的理想. 理想族 $\{\lambda(M):\lambda\in Hom_{R}(E,R)\}$ 中总是存在相对于包含关系 $\subset$ 的极大元，否则可以从中萃取处理想的无穷升链 $\mathfrak{a}_{1}\subsetneq\mathfrak{a}_{2}\subsetneq\cdots$，与引理 5.7.4 矛盾. 取一极大元 $\lambda_{1}(M)=\langle d_{1}\rangle=:\mathfrak{d}_{1}$. 若 $d_{1}=0$ 则 $M=\{0\}$；此时可取任意基 $e_{1},\ldots,e_{n}$.

若 $d_{1}\neq0$, 取 $x_{1}\in M$, $x_{1}\neq0$ 使得 $\lambda_{1}(x_{1})=d_{1}$. 我们断言对任意 $\lambda\in\operatorname{Hom}_{R}(E,R)$ 都有 $\lambda(x_{1})\in(d_{1})$, 这相当于说理想 $(b):=(\lambda(x_{1}))+(d_{1})$ 满足 $(b)=(d_{1})$. 设若不然, 则 $(b)\supsetneq(d_{1})$ 故存在 $u,v\in R$ 使得

$$
b=u\lambda(x_{1})+v\lambda_{1}(x_{1})=(u\lambda+v\lambda_{1})(x_{1})\notin(d_{1}),
$$

与 $\lambda_{1}(M)$ 的极大性矛盾. 由于 $\lambda$ 可任取, $x_{1}$ 在 $E$ 的任一组基下展开后其坐标皆被 $d_{1}$ 整除, 故存在 $e_{1}\in E$ 使得 $x_{1}=d_{1}e_{1}$.

根据引理 6.7.4 可知 $E':=\ker(\lambda_{1})$ 也是自由模, $E'\cap Re_{1}=\{0\}$. 由 $\lambda_{1}(e_{1})=1$ 可以推得任意 $e\in E$ 具有唯一表法

$$
e=\lambda_{1}(e)e_{1}+\underbrace{e-\lambda_{1}(e)e_{1}}_{\in E'}\in Re_{1}\oplus E',
$$

故 $E=Re_{1}\oplus E'$. 当 $e\in M$ 时, $\lambda_{1}(e)e_{1}\in(d_{1})e_{1}=Rx_{1}\subset M$, 故

$$
M=Rx_{1}\oplus\underbrace{(M\cap E')}_{:=M'}.
$$

对 $M'\subset E'$ 重复之前的操作, 可得 $\mathfrak{d}_{2}=(d_{2})=\lambda_{2}(M')$, 其中 $\lambda_{2}\in\mathrm{Hom}_{R}(E',R)$. 取 $x_{2}\in M'$ 使得 $\lambda_{2}(x_{2})=d_{2}$. 我们断言 $\mathfrak{d}_{1}\supset\mathfrak{d}_{2}$: 这是由于 $\lambda_{2}$ 可延拓为同态 $\tilde{\lambda}_{2}:E\to R$

<!-- page 237 -->

使得 $\tilde{\lambda}_{2}(e_{1})=0$; 另一方面取 $u,v\in R$ 使得 $(ud_{1}+vd_{2})=(d_{1})+(d_{2})$, 配合 $E'$ 的定义可得

$$
ud_{1}+vd_{2}=(u\lambda_{1}+v\tilde{\lambda}_{2})(x_{1}+x_{2})\in(u\lambda_{1}+v\tilde{\lambda}_{2})(M),
$$

于是从 $\lambda_{1}(M)$ 极大可知 $(d_{1})+(d_{2})=(d_{1})$, 亦即 $\mathfrak{d}_{1}\supset\mathfrak{d}_{2}$. 如是反复降秩操作, 便得到所求的各个 $e_{i}$ 和 $\mathfrak{d}_{i}$.

最后证唯一性, 注意到

$$
(E/M)_{\text{tor}}\simeq\bigoplus_{\substack{1\leq i\leq k\\\mathfrak{d}_i\neq R}}R/\mathfrak{d}_{i},\quad(E/M)_{\text{tf}}\simeq R^{\oplus(n-k)}.
$$

因为 $R$ 是整环, 根据注记 6.3.10 从 $(E/M)_{\mathrm{tf}}$ 可读出 $n-k$. 如能从 $N:=(E/M)_{\mathrm{tor}}$ 读出剩下的资料 $o_{i}\neq R$, 则 $|\{i:\mathfrak{d}_{i}=R\}|$ 也可以从 $rk_{R}(M)$ 来确定. 是故下面转向 $N:=\bigoplus_{i=1}^{k}R/\mathfrak{d}_{i}$ 的研究. 为简化符号, 不妨假设 $o_{1}\neq R$.

引理 6.7.6 表 $N$ 为 $\bigoplus_{p}N[p^{\infty}]$, 此分解只和模 $N$ 本身的结构相关. 对于每个选定的不可约元 $p$, 易知 $(R/\mathfrak{d}_{i})[p^{\infty}]=R/(p^{n_i})$, 这里 $n_{i}$ 是 $p$ 在 $d_{i}$ 的不可约分解中的次数 (参看引理 6.7.6 的证明). 问题遂化约到 $d_{i}=p^{n_i}$ 的情形, $p$ 是选定的不可约元而 $1\leq n_{1}\leq n_{2}\leq\cdots\leq n_{h}$.

以 $pN$ 表子模 $\{px:x\in N\}$, 则有同构

![](../images/39ff8f315c05da5b64b1a2f9.png)

$$
N[p]\xrightarrow{\sim}\bigoplus_{1\leq i\leq h}p^{n_i-1}\frac{R}{p^{n_i}R}
$$

将此观察施于 $p^{j}N=\bigoplus_{i}p^{j}R/(p^{n_i})$，便能从 $p^{j}N$ 的模结构读出非零的直和项数 $\nu_{j}:=|\{i:n_{i}>j\}|$:

$$
\dim_{R/(p)}(p^{j}N)[p]=\nu_{j}=\dim_{R/(p)}\frac{p^{j}N}{p^{j+1}N}.\tag{6.3}
$$

化用 §5.8 的手法, 将资料 $n_{1}\leq\cdots\leq n_{h}$ 表解如下: 从下到上依序在第 $i$ 个横行放

<!-- page 238 -->

置 $n_{i}$ 个方块, 譬如下图 (取 $n_{1}=n_{2}=1$, $n_{3}=2$, ...):

![](../images/b1d06ab9804ce61b89482f04.png)

![](../images/0d8e4786972b013991a89629.png)

(6.4)

竖着数,容易看出第 $j+1$ 列恰有 $\nu_{j}$ 个方块,所以资料 $(n_{i})_{i\geq1}$ 和 $(\nu_{j})_{j\geq0}$ 实为一体两面,相互确定的.运用 (6.3) 可以从 $N$ 的结构读出 $(\nu_{j})_{j}$,继而读出 $(n_{i})_{i}$. $\square$

一旦给定了 $E$ 的基和 $M$ 的生成元, 上述证明也可以用矩阵的算法表述, 得到的结果又称为矩阵的 Smith 标准形. 详见 [59, 第六章 §5].

定理 6.7.8 主理想环 $R$ 上的有限生成模 $N$ 皆同构于形如

$$
N\simeq\bigoplus_{i=1}^{n}R/\mathfrak{d}_{i},\quad R\neq\mathfrak{d}_{1}\supset\cdots\supset\mathfrak{d}_{n}
$$

的模, 真理想链 $\mathfrak{d}_{1}\supset\cdots\supset\mathfrak{d}_{n}$ 被 $N$ 的同构类唯一地确定, 称为 $N$ 的初等因子.

证明 将 $N$ 写成 $E/M$ 的形式, 其中 $E$ 为有限秩自由 $R$-模. 对 $M\subset E$ 应用定理 6.7.7 即足. $\square$

由于 $\mathbb{Z}$-模无非是交换群 (例 6.1.4), 我们立刻得到以下经典的结构定理.

推论 6.7.9 有限生成交换群 $G$ 皆同构于形如 $\bigoplus_{i=1}^{n}\mathbb{Z}/d_{i}\mathbb{Z}$ 的群, 其中

$$
d_{1},\ldots,d_{n}\in\mathbb{Z}_{\geq0}\smallsetminus\{1\},\quad d_{1}\mid d_{2}\mid\cdots\mid d_{n}
$$

由 $G$ 的同构类所唯一确定. 当 $G$ 有限时 $d_{1},\ldots,d_{n}$ 非零.

注记 6.7.10 在研究定理 6.7.8 中的分解时，另一进路是先按命题 6.7.5 化约到 $N=N_{tor}$ 情形．这时既可以 (a) 先以引理 6.7.6 将模 $N$ 唯一地写为 $p$-准素部分的直和，从而选定 $p$ 并化约到 $N=N[p^{\infty}]$ 的情形，(b) 亦可将 $N$ 的每个直和项 $R/\mathfrak{d}_{i}$ 分解为准素部分（注意到 $\mathfrak{d}_{i}\neq\{0\}$），这一步说穿了无非是中国剩余定理（定理 5.5.2）．两者当然是殊途同归的，最后都对 $N$ 得到一族更细的不变量 $(p^{v_1}),(p^{v_2}),\ldots$，其中 $p$ 取遍有限多个素元而 $v_{1}\leq v_{2}\leq\cdots$，模 $N$ 相应地分解为诸 $R/(p^{v_i})$ 的直和．这一版本有时要比定理 6.7.8 来得方便．

下面是一则简单应用. 我们称交换群 $(A,+)$ 具有指数 $m\in\mathbb{Z}_{\geq1}$, 如果 $mA=\{0\}$; 命题 4.2.11 断言有限交换群都具有指数. 对指数 $m$ 的群定义其对偶群为 $A^{\vee}:=m$

<!-- page 239 -->

Hom($A,\frac{1}{m}\mathbb{Z}/\mathbb{Z}$), 其上加法定为 $(f_{1}+f_{2})(\cdot)=f_{1}(\cdot)+f_{2}(\cdot)$; 它仍有指数 $m$. 定义中 $\frac{1}{m}\mathbb{Z}/\mathbb{Z}$ 显然可换为 $\mathbb{Z}/m\mathbb{Z}$, 前者的好处是它等于 $(\mathbb{Q}/\mathbb{Z})[m]\subset\mathbb{Q}/\mathbb{Z}$. 如此一来 Hom($A,\frac{1}{m}\mathbb{Z}/\mathbb{Z}$) = Hom($A,\mathbb{Q}/\mathbb{Z}$) (思之), 因此定义 $A^{\vee}:=\text{Hom}(A,\mathbb{Q}/\mathbb{Z})$ 可以同时囊括所有指数.

举 $A:=\mathbb{Z}/n\mathbb{Z}$ 为例, 这时有群同构 $\mathbb{Z}/n\mathbb{Z}\rightsquigarrow A^{\vee}$ 映 $a+n\mathbb{Z}\in A$ 为 $A^{\vee}$ 的元素 $[b+n\mathbb{Z}\mapsto\frac{ab}{n}+\mathbb{Z}\in\mathbb{Q}/\mathbb{Z}]$. 验证是直截了当的, 谨付读者.

具有指数的交换群全体构成范畴 $\mathrm{Ab}_{e}$. 若 $\varphi:A\to B$ 是 $\mathrm{Ab}_{e}$ 中同态, 自然有同态 $\varphi^{\vee}:B^{\vee}\to A^{\vee}$ 将 $f$ “拉回”为 $f\circ\varphi$. 显见 $(\varphi\psi)^{\vee}=\psi^{\vee}\varphi^{\vee}$, 于是 $A\mapsto A^{\vee}$ 给出加性函子 $D:\mathrm{Ab}_{e}\to\mathrm{Ab}_{e}^{\mathrm{op}}$. 在 $\mathrm{Ab}_{e}$ 里有自然同构

$$
\begin{array}{ccc}(A\times B)^{\vee}&\xrightarrow{\sim}&A^{\vee}\times B^{\vee}\\\cup&&\cup\\f&\longmapsto(f|_{A\times0},f|_{0\times B})&(A,B\in\text{Ob}(\mathsf{Ab}_{e}))\end{array}
$$

$$
[(a,b)\mapsto f_{1}(a)+f_{2}(b)]\longleftrightarrow(f_{1},f_{2})
$$

故可将 $(f_{1},f_{2})$ 视同 $(A\times B)^{\vee}$ 的元素. 这也是函子 $D$ 保双积 (命题 3.4.13) 的形式推论. 此外还有自然的 “求值” 同态

$$
\iota_{A}:A\longrightarrow A^{\vee\vee}=D^{\mathrm{op}}D(A)\qquad(6.5)a\longmapsto[A^{\vee}\ni f\mapsto f(a)].
$$

作为一则简单练习，请验证对任意 $A\xrightarrow{\varphi}B$ 皆有 $\varphi^{\vee\vee}\circ\iota_{A}=\iota_{B}\circ\varphi$；按上述范畴论诠释，$\iota:=(\iota_{A})_{A}$ 给出函子间的态射 $\mathsf{Ab}_{e}\xrightarrow[\mathcal{D}^{\mathrm{op}}\mathcal{D}]{\mathrm{id}}\mathsf{Ab}_{e}$. 此时例 2.2.14 有如下类比.

推论 6.7.11 (有限交换群的对偶性) 设 $A$ 为有限交换群, 则 $\iota_{A}:A\overset{\sim}{\to}A^{\vee\vee}$.

证明 以 $\Psi_{A,B}$ 记前述的自然同构 $(A\times B)^{\vee\vee}\overset{\sim}{\to}(A^{\vee}\times B^{\vee})^{\vee}\overset{\sim}{\to}A^{\vee\vee}\times B^{\vee\vee}$. 毫不意外, 展开其定义可见下图交换.

![](../images/d4eb179af35960fce9dc6ce9.png)

依据推论 6.7.9, 问题遂化简到 $A=\mathbb{Z}/n\mathbb{Z}$ 情形, 由先前对 $(\mathbb{Z}/n\mathbb{Z})^{\vee}$ 的描述可直接验证 $\iota_{\mathbb{Z}/n\mathbb{Z}}$ 为同构. $\square$

因此 $\iota:\mathrm{id}\to D^{\mathrm{op}}D$ 是函子间的同构，而 $D,D^{\mathrm{op}}$ 是加性范畴间的等价。以下是此一“对

<!-- page 240 -->

偶性”的形式结论.

推论 6.7.12 设 $H$ 为有限交换群 $A$ 的子群, $f\mapsto f|_{H}$ 给出 “限制” 同态 $r_{H}:A^{\vee}\to H^{\vee}$, 其核记作 $H^{\perp}$, 则

(i) $r_{H}:A^{\vee}/H^{\perp}\stackrel{\sim}{\to}H^{\vee}$;

(ii) $H^{\perp}=(A/H)^{\vee}\hookrightarrow A^{\vee}$;

(iii) 作为 $A^{\vee\vee}$ 的子群有 $H^{\vee\vee}=H^{\perp\perp}$, 而且 $\iota_{A}|_{H}:H\to H^{\perp\perp}$.

证明 因为 $D$ 给出加性范畴的等价, 它变 $A/H=\operatorname{coker}[H\hookrightarrow A]$ 为 $\ker(r_{H})=H^{\perp}$, 也变 $H=\ker[A\to A/H]$ 为 $\operatorname{coker}[(A/H)^{\vee}\to A^{\vee}]=\operatorname{coker}[H^{\perp}\hookrightarrow A^{\vee}]=A^{\vee}/H^{\perp}$, 如是便导出 (i), (ii).

接着考虑(iii). 将 $H\hookrightarrow A$ 看作 $A\to A/H$ 的核. 由于 $D^{\mathrm{op}}D$ 保核, 诱导的自然同态 $H^{\vee\vee}\to A^{\vee\vee}$ 可视同 $\ker[A^{\vee\vee}\to(A/H)^{\vee\vee}]$. 然而 $A^{\vee\vee}\to(A/H)^{\vee\vee}\simeq(H^{\perp})^{\vee}$ 无非是 $r_{H^\perp}$, 它的核正是 $H^{\perp\perp}$. 由于 $\iota_{A}$ 限制在 $H$ 上成为 $\iota_{H}:H\rightsquigarrow H^{\vee\vee}$ (缘于 $\iota$ 的函子性), 这就证完了(iii). $\square$

对于有限维向量空间及其对偶空间, 类似性质应当是读者熟知的.

# 6.8 正合列入门

取定环 $R$. 以下只考虑左 $R$-模; 右 $R$-模 (亦即左 $R^{\text{op}}$-模) 情形是完全相同的. 同理可处理 $(R,S)$-双模的情形.

模范畴 $R$-Mod 是所谓 Abel 范畴的样板. 细节留待同调代数的章节处理. 粗略地说, 这意谓

◇ $R$-Mod 是加性范畴 (推论 6.2.4), 特别地, $R$-Mod 中有双积, 而同态集 $\mathrm{Hom}_{R}(M,N)$ 具有自然的加法群结构;

◇ $R$-Mod 中的任意态射 $f:M\to N$ 都有核 $\ker(f)\hookrightarrow M$ 和余核 $N\twoheadrightarrow\operatorname{coker}(f)$，它们分别是范畴论中等化子和余等化子的特例 (见定理 6.2.2);

◇承上，自然态射 $M/\ker(f)\to\ker[N\to\operatorname{coker}(f)]$ 是同构：按定义实属显然.

从上述性质出发可以建立同调代数的一般理论，这是 Grothendieck 的奠基工作 [14].然而本节的结果都可以从模的角度直接验证.

定义 6.8.1 由 $R$-模构成的复形系指一列 $R$-模, 连同其间循序相连的同态, 形如

$$
\cdots\to W\to X\to Y\to Z\to\cdots,
$$

此链既容许无穷延伸, 也可以在一边或两边有端点, 我们要求其中任何两个头尾相连

<!-- page 241 -->

的同态

$$
X\to Y\to Z,
$$

皆合成为零映射 $X\overset{0}{\to}Z$，等价的说法是 $\operatorname{im}[X\to Y]\subset\ker[Y\to Z]$；复形在 $Y$ 处的同调群定义为 $R$-模

$$
\ker[Y\to Z]/\operatorname{im}[X\to Y].
$$

若 $\ker[Y\to Z]=\operatorname{im}[X\to Y]$, 则称复形在项 $Y$ 处正合, 处处正合的复形称作正合列.

习惯上, 我们经常将复形的项用一些整数编号, 写作 $[\cdots\to M_{i}\xrightarrow{d_{i}}M_{i-1}\to\cdots]$ 或 $(M_{\bullet},d_{\bullet})$. 于是复形的条件化为对任一个非端点项 $M_{i}$ 皆有

$$
d_{i}d_{i+1}=0,
$$

在第 i 项的同调群记为

$$
\text{H}_{i}(M_{\bullet}):=\frac{\ker[d_{i}:M_{i}\to M_{i-1}]}{\text{im}[d_{i+1}:M_{i+1}\to M_{i}]}.
$$

正合性化作条件 $\mathrm{H}_{i}(M_{\bullet})=0$.

无端点的复形 $M_{\bullet}$ 可以是上有界 ($k\gg0\implies M_{k}=0$)，下有界 ($k\gg0\implies M_{-k}=0$) 或者有界的 ($|k|\gg0\implies M_{k}=0$)；多余的零项可在不影响正合性的前提下予以舍弃，例如有界复形总可以化作 $0\to M_{n}\to\cdots\to M_{1}\to0$ 的形式.

若改用上标 $(M^{\bullet},d^{\bullet})$ 为复形编号，并要求 $d^{i}:M^{i}\to M^{i+1}$，得到的理论是完全类似的。因为标号在上，此时称

$$
\mathrm{H}^{i}(M^{\bullet}):=\frac{\ker[d^{i}:M^{i}\to M^{i+1}]}{\operatorname{im}[d^{i-1}:M^{i-1}\to M^{i}]}.
$$

为在 $i$ 处的上同调群. 沟通两套标号方法的桥梁是令 $M^{i}:=M_{-i}$, 并取 $d^{i}:M^{i}\to M^{i+1}$ 为 $d_{-i}$.

我们偶尔也会处理环状的复形, 这相当于在定义中以 $i\in\mathbb{Z}/n\mathbb{Z}$ 标号. 同态 $d_{i}$ 经常简写作 $d$.

定义 6.8.2 对任意两复形 $M_{\bullet}$, $N_{\bullet}$, 假定标号方式相同, 其间的态射是一族同态 $\phi=(\phi_{i}:M_{i}\to N_{i})_{i}$, 使得下图对每个 $i$ 交换

$$
\begin{array}{ccc}M_{i}&\xrightarrow{d_{i}}&M_{i-1}\\\Big\downarrow&&\Big\downarrow f_{i-1}\\N_{i}&\xrightarrow{d_{i}}&N_{i-1}.\end{array}
$$

<!-- page 242 -->

因此复形间有同构的概念，并且可以将给定端点（或无界）的 $R$-模复形作成一个范畴。态射 $\phi$ 在同调层次上诱导显然的同态 $H_{i}(\phi):H_{i}(M_{\bullet})\to H_{i}(N_{\bullet})$。

同调构成了一族从复形范畴到 $\mathbf{Ab}$ 的加性函子 $(H_{i})_{a<i<b}$. 此外, 可以逐项地构造一族复形 $(M_{\bullet,i})_{i\in I}$ 的

◇ 积 $\prod_{i}M_{\bullet,i}$,

◇ 直和 $\prod_{i}M_{\bullet,i}$, 或者更一般地说

◇ 极限 $\varprojlim_{i}M_{\bullet,i}$ 或 $\varinjlim_{i}M_{\bullet,i}$;

对于极限情形,须假定 $I$ 是小范畴并对 $I$ 中每个态射 $i\to j$ 给定所谓的转移同态 $M_{\bullet,j}\to M_{\bullet,i}$ ($\varprojlim$ 情形) 或 $M_{\bullet,i}\to M_{\bullet,j}$ ($\varinjlim$ 情形),使之与 $I$ 中态射的合成兼容; 在此同态当然都是指复形的同态. 函子性表明 $\forall i,g_{i}f_{i}=0\Longrightarrow(\prod_{i}g_{i})(\prod_{i}f_{i})=0$ 等等,是故这些构造依然给出复形.

引理 6.8.3 复形族 $(M_{\bullet,i})_{i}$ 的积 (或直和) 正合当且仅当每个 $M_{\bullet,i}$ 皆正合. 正合列的滤过 $\varinjlim$ (见注记 6.2.3) 依然正合.

证明 处理正合性仅须考虑三项的复形 $L_{i}\xrightarrow{f_{i}}M_{i}\xrightarrow{g_{i}}N_{i}$. 显见 $\mathrm{im}(\prod_{i}f_{i})=\prod_{i}\mathrm{im}(f_{i})$, $\mathrm{ker}(\prod_{i}g_{i})=\prod_{i}\mathrm{ker}(g_{i})$, 以 $\bigoplus_{i}$ 代 $\prod_{i}$ 亦同, 断言第一部分因之是自明的. 在滤过 $\varinjlim$ 的情形必须验证 $\ker(\varinjlim_{i}g_{i})\subset\mathrm{im}(\varinjlim_{i}f_{i})$, 这是注记 6.2.3 中构造的直接操演, 留作习题. $\square$

接着考察几类最简单的正合列. 回忆到出入零模的同态只有零同态.

◇ 列 $0\to M\to0$ 正合当且仅当 $M=\{0\}$;

◇ 列 $0\to M'\to M$ 正合当且仅当 $M'\to M$ 是单射：正合性等价于 $\ker[M'\to M]=\operatorname{im}[0\to M']=0$;

◇ 列 $M\to M''\to0$ 正合当且仅当 $M\to M''$ 是满射：正合性等价于 $\mathrm{im}[M\to M'']=\ker[M''\to0]=M''$；

◇ 列 $0\to M'\to M\to0$ 正合当且仅当 $M\to M'$ 是同构, 这是前两者的推论.

定义 6.8.4 短正合列是形如 $0\to M'\xrightarrow{f}M\xrightarrow{g}M''\to0$ 的正合列.

根据上例，短正合列中的 $M'\hookrightarrow M$ 可视为子模的嵌入，而 $M\to M''$ 是满射，中项 $M$ 处的正合性等价于 $\ker[M\xrightarrow{g}M'']=M'$. 所以根据命题 6.1.11，在复形同构的意义下短正合列无非是描述商模 $M''=M/M'$ 的构造. 模的短正合列可以类比于 §4.3 讨论的群扩张，而模的情形更单纯. 相应于群扩张的分裂，对模的短正合列也有分裂的概念，它联系于模的双积分解（见定义 3.4.8）.

命题 6.8.5 设 $0\to M'\xrightarrow{f}M\xrightarrow{g}M''\to0$ 为范畴 $R$-Mod 中的短正合列, 以下陈述等价.

<!-- page 243 -->

(i) 存在 $s:M''\to M$ 使得 $gs=\mathrm{id}_{M''}$.

(ii) 存在 $r:M'\to M$ 使得 $rf=\mathrm{id}_{M'}$.

(iii) 存在图表 $M'\xleftrightarrow[f]{r}M\xleftrightarrow[g]{s}M''$ 使 $M$ 成为双积 $M'\oplus M''$.

(iv) 映射 $g_{*}:\operatorname{Hom}(X,M)\to\operatorname{Hom}(X,M'')$ 对每个 $R$-模 $X$ 皆满.

(v) 映射 $f^{*}:\operatorname{Hom}(M,X)\to\operatorname{Hom}(M',X)$ 对每个 $R$-模 $X$ 皆满.

当上述任一条件满足时, 我们称短正合列 $0\to M'\to M\to M''\to0$ 分裂.

回忆到 $g_{*}(\varphi)=g\varphi$, $f^{*}(\psi)=\psi f$. 基于拓扑学的考量, 给定 $f:M'\to M$ 和 $g:M\to M''$, 当 $gs=\mathrm{id}$ 时称 $s$ 为 $g$ 的一个截面, 当 $rf=\mathrm{id}$ 时称 $r$ 为 $f$ 的一个收缩. 截面和收缩的存在性分别蕴涵 $g$ 单, $f$ 满.

证明 先证 (i) $\Longrightarrow$ (iii). 若 $gs=\mathrm{id}_{M''}$, 由 $g(\mathrm{id}_{M}-sg)=g-gsg=0$ 故存在 $r:M\to M'$ 及分解 $(\mathrm{id}_{M}-sg)=fr$. 右合成 $f$ 得到 $frf=f-sgf=f$, 由于 $f$ 满, $rf=\mathrm{id}_{M'}$. 综上可得双积的定义性质

$$
rf=\text{id}_{M'},\quad gs=\text{id}_{M''},\quad fr+sg=\text{id}_{M}.
$$

同理, 从 $rf=\mathrm{id}_{M'}$ 出发可得 $s:M''\to M$ 使 $(\mathrm{id}_{M}-fr)=sg$, 依此证明 (ii) $\Longrightarrow$ (iii). 而 (iii) $\Longrightarrow$ (i), (ii) 是自明的.

由 $g_{*}s_{*}=(gs)_{*}$ 和 $f^{*}r^{*}=(rf)^{*}$ 可知 (i) $\Longrightarrow$ (iv), (ii) $\Longrightarrow$ (v). 另一方面, 在 (iv) 中取 $X=M''$ 便得出 $s\in\operatorname{Hom}_{R}(M'',M)$ 使得 $g_{*}(s)=gs=\operatorname{id}_{M''}$, 故 (v) $\Longrightarrow$ (i); 同理, 取 $X=M'$ 可知 (v) $\Longrightarrow$ (ii). $\square$

下面介绍研究正合列的一个基本工具, 俗称蛇形引理. 考虑交换图表如下

![](../images/5de0f0221178742f00665ab9.png)

其中

◇ $X^{\prime}\to X\to X^{\prime\prime}\to0$ 和 $0\to Y^{\prime}\to Y\to Y^{\prime\prime}$ 皆为正合列，

◇ $\ker':=\ker[X'\to Y']\hookrightarrow X'$，而 $\ker$ 和 $\ker''$ 的定义也类似，

<!-- page 244 -->

◇ $Y'\twoheadrightarrow\text{coker}':=\text{coker}[X'\to Y']$, 而 $\text{coker}$ 和 $\text{coker}''$ 的定义也类似, 于是上图纵向各列皆正合,

◇ 同态 $X'\to X$ 和 $Y'\to Y$ 等自然地导出 $\ker'\to\ker$ 和 $\coker'\to\coker$ 等同态.
由构造易见实线部分确实给出一个交换图表. 所谓连接同态 $\delta:\ker''\to\coker'$ 的构造尚待说明, 权且分作三步:

(i) 对于给定的 $x''\in\ker''$, 由 $X\to X''\to0$ 的正合性可取 $x\in X$ 使得 $x\mapsto x''$.

(ii) 令 $y\in Y$ 为 $x$ 在 $X\to Y$ 下的像, 由图表交换可知 $y\in\ker[Y\to Y'']$.

(iii) 由于 $Y'\to Y\to Y$ 正合, 存在唯一的 $y'\in Y'$ 使得 $y'\mapsto y$, 命 $y'\mapsto\bar{y}'\in coker'$. 利用图表的交换性与正合性, 可知第一步取的 $x$ 至多只差个 $X'\to X$ 的像, 从而第二步的 $y$ 至多只差个 $X'\to Y'\hookrightarrow Y$ 的像, 从而 $\bar{y}'$ 无关于 $x$ 的选取. 于是连接同态 $\delta(x'')=\bar{y}'$ 是良定的.

命题 6.8.6 列 $\ker'(\to\ker\to\ker''\xrightarrow{\delta}\coker'\to\coker\to\coker''$ 正合.

证明 我们只验证 $\ker''$ 和 $\mathrm{coker}'$ 两项, 其余是容易的. 假设在以上构造中 $x''\mapsto\bar{y}'=0$, 细审构造可知这相当于存在 $x'\in X'$ 使得 $x-x'\in\ker$; 由于 $X'\to X\to X''$ 正合, 后者等价于 $x''\in\mathrm{im}[\ker\to\ker'']$. 在 $\ker''$ 处的正合性成立.

今考虑 $y'\in Y'$ 及其像 $\bar{y}'\in\text{coker}'$。条件 $\bar{y}'\mapsto0\in\text{coker}$ 等价于 $\exists x_{0}\in X$ 映至 $y'\in Y'$ 在 $Y$ 中的像；此 $x_{0}$ 在 $X\to X''\to Y''$ 下的像自动是零，因此 $x_{0}\mapsto x''\in\text{ker}''$。因此回忆连接同态 $\delta$ 的构造可知 $\bar{y}'\mapsto0$ 等价于 $\exists x''\in\text{ker}''$ 使得 $\delta(x'')=\bar{y}'$。$\square$
这种证明技巧是“图追踪”的典型例子，特色之一是自己动手比读书更快。以下是另一个称为五项引理的有用例子。其于上述原用，即圣读者自证。

# 命题 6.8.7 考虑 R-模的交换图表

![](../images/ac8983184c0c5d5c08eba962.png)

并假设横行皆正合.

1. 若 $f_{1}$ 满而 $f_{2},f_{4}$ 单, 则 $f_{3}$ 为单;

2. 若 $f_{5}$ 单而 $f_{2},f_{4}$ 满，则 $f_{3}$ 为满;

3. 特别地, 若 $f_{1}$ 满, $f_{5}$ 单而 $f_{2},f_{4}$ 皆为同构, 则 $f_{3}$ 为同构.

为理解下一个定义，注意到若 $0\to X'\to X\to X''$ 为复形，应用命题 6.1.10 可知 $X'\to X$ 透过 $X'\to\ker[X\to X'']$ 分解。根据先前讨论，复形正合等价于 $X'\rightsquigarrow\ker[X\to X'']$。同理，复形 $X'\to X\to X''\to0$ 诱导出态射 $\operatorname{coker}[X'\to X]\to X''$，正合等价于 $\operatorname{coker}[X'\to X]\rightsquigarrow X''$。

<!-- page 245 -->

定义 6.8.8 设 $R,S$ 为环, $F:R\text{-Mod}\to S\text{-Mod}$ 为加性函子.

◇ 若对每个 $R$-Mod 中的正合列 $0\to X'\to X\to X''$, 像 $0\to FX'\to FX\to FX''$ 也正合, 则称 $F$ 为左正合函子;

◇ 若对每个 $R\text{-}\mathsf{Mod}$ 中的正合列 $X'\to X\to X''\to0$，像 $FX'\to FX\to FX''\to0$ 也正合，则称 $F$ 为右正合函子；

◇左右皆正合的函子称为正合函子.

函子的左/右正合性在合成下保持不变. 由于加性函子 $F$ 保持零态射, 对给定的 $(M_{\bullet},d_{\bullet})$ 其像 $(FM_{\bullet},F(d_{\bullet}))$ 仍为复形. 左正合函子的定义相当于保持态射的核, 这是因为根据定义前的讨论, $F$ 左正合等价于当 $0\to X'\to X\to X''$ 正合时, 自然的合成态射

$$
F(\ker[X\to X''])\xleftarrow{\sim}FX'\xrightarrow{}\ker[FX\to FX'']
$$

是同构, 亦即 $F$ 保核. 同理可知右正合性相当于 $F$ 保余核. 一并注意到在模范畴中总有 $\operatorname{im}[X\to Y]=\ker[Y\to\operatorname{coker}(X\to Y)]$, 因此正合函子也保持态射的像.

观察到 $(M_{\bullet},d_{\bullet})$ 可拆解为复形

$$
\mathfrak{C}_{i}:\quad0\to N_{i}\hookrightarrow M_{i}\xrightarrow{d_{i}}N_{i-1}\to0,\quad N_{i}:=\ker(d_{i})
$$

的组合, 反之从给定的一串 $(\mathfrak{C}_{i})_{i}$ 又可以衔接出一个复形 $(M_{\bullet},d_{\bullet})$, 且 $(M_{\bullet},d_{\bullet})$ 正合当且仅当每个 $\mathfrak{C}_{i}$ 皆正合. 因此要验证 $F$ 的正合性仅须考虑短正合列即足.

命题 6.8.9 对于加性函子 $F:R\text{-Mod}\to S\text{-Mod}$, 以下叙述等价:

◇$F$ 正合,

◇$F$ 保持所有短正合列，

◇$F$ 保持所有正合列.

若 $F$ 正合, 则对任意复形 $(M_{\bullet},d_{\bullet})$ 和任意 $i$ 皆有自然同构 $H_{i}(FM_{\bullet})\to F(H_{i}(M_{\bullet}))$.

证明 先前已经说明第一部分. 至于第二部分, 注意到正合函子在同构意义下保持态射的核, 像及余核, 故诱导出同构

$$
\frac{\ker(F(d_{i}))}{\operatorname{im}(F(d_{i+1}))}\xrightarrow{\sim}\frac{F(\ker(d_{i}))}{F(\operatorname{im}(d_{i+1}))}.
$$

明所欲证.

请回忆函子保极限的概念 (定义 2.8.8). 本节都在 Ab-范畴中考虑.

命题 6.8.10 加性函子 $F:R$-Mod $\to S$-Mod 左正合当且仅当它保所有有限 $\varprojlim$, 右正合当且仅当它保所有有限 $\varinjlim$.

<!-- page 246 -->

证明 命题 3.4.13 断言加性函子保双积, 故保所有有限积和余积. 由于 $F$ 左 (或右) 正合相当于它保持核 (或余核), 在 $\mathrm{Ab}$-范畴中后者等价于 $F$ 保等化子 (或余等化子), 由注记 2.8.9 立得所求. $\square$

# 6.9 投射模, 内射模, 平坦模

首先考虑三个环 $A$, $B$, $C$ 和相应的各种双模, 并且对 §6.6 中的函子研究其正合性. 温馨提示: 对任意范畴 $\mathcal{C}$, 在 $\mathcal{C}^{\text{op}}$ 中的 $\varprojlim$ 无非是 $\mathcal{C}$ 中的 $\varinjlim$.

命题 6.9.1 定义 6.6.2 中的函子

$$
\operatorname{Hom}((-)_{C},(-)_{C}):(B,C)\text{-}\mathsf{Mod}^{\text{op}}\times(A,C)\text{-}\mathsf{Mod}\to(A,B)\text{-}\mathsf{Mod},
$$

$$
\operatorname{Hom}(A(-),A(-)):(A,B)\text{-}\mathsf{Mod}^{\text{op}}\times(A,C)\text{-}\mathsf{Mod}\to(B,C)\text{-}\mathsf{Mod}
$$

对两个变元皆保所有 $\varprojlim$, 因而对两个变元皆是左正合的.

证明 命题 2.8.11 断言 Hom 对两个变元皆保任意 $\underset{\cdot}{\lim}$，加性则属显然. $\square$

命题 6.9.2 张量积函子

$$
-\underset{B}{\otimes}-(A,B)\text{-Mod}\times(B,C)\text{-Mod}\longrightarrow(A,C)\text{-Mod}
$$

对两个变元皆保所有 $\varinjlim$, 因而对两个变元皆是右正合的.

证明 依定理 2.8.12 和定理 6.6.5, 函子 $\otimes$ 对每个变元皆保 $\varinjlim$, 加性则属显然. ☐

今后取定环 $R$. 回忆到 $(R,\mathbb{Z})$-Mod $=R$-Mod, $(\mathbb{Z},R)$-Mod $=\text{Mod}-R$, 而 $(\mathbb{Z},\mathbb{Z})$-Mod $=\text{Ab}$, 于是在命题 6.9.1, 6.9.2 中对双模定义的 $\text{Hom}$, $\otimes$ 函子也相应地简化了.

定义6.9.3 以下设P,I为左R-模,右模的情形类似:

1. 若函子 $\mathrm{Hom}(P,-):R\text{-}\mathsf{Mod}\to\mathsf{Ab}$ 正合，则称 $P$ 是投射模；

2. 若函子 $\mathrm{Hom}(-,I):R\mathrm{-Mod}^{\mathrm{op}}\to\mathrm{Ab}$ 正合, 则称 $I$ 是内射模.

定义 6.9.4 设 $M$ 为左 $R$-模. 若函子

$$
-\underset{R}{\otimes}M:\operatorname{Mod}-R\to\mathsf{Ab}
$$

正合, 则称 $M$ 是平坦模. 右模的情形类似.

引理 6.9.5 直和 $\bigoplus_{i\in I}M_{i}$ 是平坦 (或投射) 模当且仅当每个 $M_{i}$ 是平坦 (或投射) 模; 直积 $\prod_{i\in I}M_{i}$ 是内射模当且仅当每个 $M_{i}$ 是内射模.

<!-- page 247 -->

证明 命题 6.9.1, 6.9.2 直接蕴涵了自然同构

$$
\mathrm{Hom}(\bigoplus_{i}M_{i},-)\simeq\prod_{i}\mathrm{Hom}(M_{i},-),\mathrm{Hom}(-,\prod_{i}M_{i})\simeq\prod_{i}\mathrm{Hom}(-,M_{i}),-\otimes_{R}\left(\bigoplus_{i}M_{i}\right)\simeq\bigoplus_{i}(-\otimes_{R}M_{i}).
$$

再应用引理 6.8.3 即足.

例 6.9.6 对任意集 $X$，自由左 $R$-模 $R^{\oplus X}$ 既是平坦的也是投射的。运用引理 6.9.5 以化约到 $|X|=1$，$R^{\oplus X}=R$ 的情形，此时 $\operatorname{Hom}(R,-)$ 和 $-\underset{R}{\otimes}R$ 都同构于恒等函子，是故正合。

命题 6.9.7 平坦模的滤过 $\varinjlim$ (注记 6.2.3) 仍是平坦模.

证明 设 $I$ 为滤过范畴, 对每个对象 $i$ 指派了平坦模 $P_{i}$ 和相容的态射族 $(P_{i}\to P_{j})_{i\to j}$. 已知张量积保任意 $\varinjlim$ (命题 6.9.2), 而且引理 6.8.3 断言滤过 $\varinjlim$ 保正合列, 故 $0\to M'\to M\to M''\to0$ 的正合性导致在以下交换图表中

$$
0\longrightarrow M'\otimes\lim_{R\to i}P_{i}\longrightarrow M\otimes\lim_{R\to i}P_{i}\longrightarrow M''\otimes\lim_{R\to i}P_{i}\longrightarrow0
$$

$$
0\longrightarrow\varinjlim_{i}(M'\otimes P_{i})\longrightarrow\varinjlim_{i}(M\otimes P_{i})\longrightarrow\varinjlim_{i}(M''\otimes P_{i})\longrightarrow0
$$

第二行正合, 因之第一行也正合.

回到定义 6.9.3 的投射模与内射模, 它们的泛性质图解如下

1. 模 $P$ 投射当且仅当对每个正合列 $M\to M''\to0$ 和 $P\to M''$, 下图可以补入 $\dashrightarrow$ 使之交换

$$
M\xleftarrow{\exists}\begin{array}{l}P\\\downarrow\\\longrightarrow M^{\prime\prime}\longrightarrow0\end{array};\tag{正合}
$$

2. 模 $I$ 内射当且仅当对每个正合列 $0\to M'\to M$ 和 $M'\to I$, 下图可以补入 $\dashrightarrow$ 使之交换

![](../images/a095a735a5823777968ac440.png)

<!-- page 248 -->

两则泛性质可谓是对偶的，将交换图中的箭头倒转便可相互过渡；然而它们的性质却有相当差别。鉴于这两类模在同调代数中的经典地位，本节续作进一步然而是极其有限的探讨，读者可以进一步参阅专著如 [27, Chapter 1]。

命题 6.9.8 在短正合列 $0\to I\xrightarrow{f}M\xrightarrow{g}P\to0$ 中，若 (i) $I$ 是内射模，或 (ii) $P$ 是投射模，则此短正合列分裂。一个左 $R$-模 $P$ 是投射模当且仅当它可表成一个自由模 $F$ 的直和项，此时可取 $F$ 的基使之对应于 $P$ 的一族生成元。

证明 当 $I$ 内射时, $0\to I\to M$ 正合蕴涵 $\operatorname{Hom}_{R}(M,I)\xrightarrow{f^{*}}\operatorname{Hom}_{R}(I,I)\to0$ 正合, 于是存在 $r\in\operatorname{Hom}_{R}(M,I)$ 使得 $rf=\operatorname{id}_{I}$, 故命题 6.8.5 蕴涵 $0\to I\to M\to P\to0$ 分裂. 准此要领, 当 $P$ 投射时 $\operatorname{Hom}_{R}(P,M)\xrightarrow{g_{*}}\operatorname{Hom}_{R}(P,P)\to0$ 正合, 由此得到 $g$ 的截面 $s$ 及分裂性.

现证后半部. 设 $P$ 为投射模并且由子集 $S$ 生成, 置 $F:=R^{\oplus S}$, 由此导出的满射 $F\to P$ 根据第一部分具有截面, 于是命题 6.8.5 将 $P$ 嵌入为 $F$ 的直和项. 反之例 6.9.6 已说明任意自由模 $F$ 皆投射, 从而引理 6.9.5 蕴涵其直和项 $P$ 亦投射. $\square$

运用引理 6.9.5 并配合例 6.9.6, 遂得如下结果.

推论 6.9.9 凡投射模必平坦.

任何模 $M$ 总可以写成自由模的商, 因而也可写成投射模 $P$ 的商; 用正合列表述即是 $P\to M\to0$. 既然内射模的定义与投射模的相对偶, 一个自然的问题是有无正合列 $0\to M\to I$ 使得 $I$ 内射, 亦即: 是否任何模都能嵌入内射模? 答案是肯定的 (定理 6.9.14), 然而证明稍费工夫. 这两个方向的构造是同调代数里至关紧要的投射分解 (或自由分解) 和内射分解的基石. 我们先建立内射模的若干一般性质.

命题 6.9.10 (R. Baer) 模 $I$ 是内射模当且仅当对任何左理想 $\mathfrak{a}\subset R$，任一模同态 $f:\mathfrak{a}\to I$ 皆可延拓为同态 $R\to I$.

证明 内射模的性质相当于说对任意模嵌入 $g:M'\hookrightarrow M$，每个同态 $h:M'\to I$ 都能延拓为 $\tilde{h}:M\to I$。断言的刻画无非是特例 $M'=\mathfrak{a}\hookrightarrow R=M$。今假设断言的延拓性质成立。考虑非空偏序集 $(\mathcal{P},\leq)$，其元素形如 $(M_{1},h_{1})$，在此 $M'\subset M_{1}\subset M$ 是中间模，$h_{1}:M_{1}\to I$ 是 $h$ 的延拓，而 $(M_{1},h_{1})\leq(M_{2},h_{2})$ 当且仅当 $(M_{1}\subset M_{2})\wedge(h_{2}|_{M_1}=h_{1})$。习见的取并手法和 Zorn 引理确保 $\mathcal{P}$ 中存在极大元，我们断言 $(M_{1},h_{1})\in\mathcal{P}$ 如极大必满足 $M_{1}=M$。

假若 $M_{1}\neq M$，取 $x\in M\smallsetminus M_{1}$ 并定义左理想 $\mathfrak{a}:=\{r\in R:rx\in M_{1}\}$。故有合成同态 $\phi:\mathfrak{a}\overset{r\mapsto rx}{\hookrightarrow}M_{1}\xrightarrow{h_{1}}I$。据假设存在 $\phi$ 的延拓 $\tilde{\phi}:R\to I$，置

$$
h_{2}:(M_{2}:=M_{1}+Rx)\longrightarrow I
$$

$$
x_{1}+rx\longmapsto h_{1}(x_{1})+\tilde{\phi}(r);
$$

<!-- page 249 -->

从 $\phi$ 的定义可以验证 $h_{2}:M_{2}\to I$ 良定. 因此 $(M_{2},h_{2})>(M_{1},h_{1})$, 明所欲证.

以下称 $\mathbb{Z}$-模 $A$ 为可除的, 如果 $n\neq0\implies nA=A$.

引理 6.9.11 一个 $\mathbb{Z}$-模 $I$ 可除当且仅当它是内射 $\mathbb{Z}$-模.

证明 对任意 $n\in\mathbb{Z}\smallsetminus\{0\}$, 我们有交换图表:

![](../images/f1c0cdcd38d7ae4c904284ca.png)

由于 $\mathbb{Z}$ 的非零理想皆形如 $\mathfrak{a}=n\mathbb{Z}$, 代入命题 6.9.10 即可.

交换群和 $\mathbb{Z}$-模是一回事，而加法群 $\mathbb{Q}$ 是可除的。可除 $\mathbb{Z}$-模的直和与商显然可除。

引理 6.9.12 任意 $\mathbb{Z}$-模 $A$ 皆可嵌入内射 $\mathbb{Z}$-模.

证明 表 $A$ 为自由 $\mathbb{Z}$-模的商: $A\simeq\mathbb{Z}^{\oplus X}/N$. 使用嵌入 $\mathbb{Z}^{\oplus X}/N\hookrightarrow\mathbb{Q}^{\oplus X}/N$ 并观察到 $\mathbb{Q}^{\oplus X}/N$ 可除. $\square$

为了进行下一步，请回忆对于环 $R$ 和 $S$, 左 $S$-模 $N$ 与 $(S,R)$-双模 $P$, 按定义 6.6.2 可赋予 $\mathrm{Hom}_{S-\mathrm{Mod}}(P,N)$ 左 $R$-模结构: 办法是用约定 6.6.1 置

$$
p(rf)=(pr)f,\quad p\in P,\ r\in R,\ f:P\to N.
$$

引理 6.9.13 在上述假设下, 若 $N$ 是内射左 $S$-模而 $P$ 是平坦右 $R$-模, 则 $\mathrm{Hom}_{S\text{-}\mathrm{Mod}}(P,N)$ 是内射左 $R$-模.

证明 使用自然同构

$$
\text{Hom}_{R\text{-}\mathsf{Mod}}(-,\text{Hom}_{S\text{-}\mathsf{Mod}}(P,N))\xrightarrow{\sim}\text{Hom}_{S\text{-}\mathsf{Mod}}\left(P\otimes_{R}-,N\right),
$$

这里调用了定理 6.6.5 中的伴随关系; 条件表明右端函子保正合列.

定理 6.9.14 任意 $R$-模 $M$ 皆可嵌入一个内射 $R$-模.

证明 将 $M$ 视为左 $\mathbb{Z}$-模嵌入内射左 $\mathbb{Z}$-模 $J$. 视 $R$ 为 $(\mathbb{Z},R)$-双模. 例 6.9.6 配合引理

<!-- page 250 -->

6.9.13 (取 $S=\mathbb{Z}$, $P=\mathbb{Z}R_{R}$) 蕴涵 $\mathrm{Hom}_{\mathbb{Z}\text{-}\mathsf{Mod}}(R,J)$ 是内射左 $R$-模. 于是

$$
\cup x\longmapsto(r\mapsto rx)
$$

是一连串左 $R$-模的嵌入 (根据先前回顾, 每个 Hom 都带有来自 $R_{R}$ 的左 $R$-模结构), 其终点是内射模. $\square$

# 6.10 链条件和模的合成列

本节所探讨的合成列是群的情形 §4.6 的自然推广，并且技术上更加简单。链条件则是模论中最基本的概念之一。

定义 6.10.1 称模 $M$ 为 Noether 模或满足升链条件, 如果对任意子模升链

$$
M_{0}\subset\cdots\subset M_{i}\subset M_{i+1}\subset\cdots,\quad i\in\mathbb{Z}_{\geq0}
$$

皆存在 $k$ 使得 $i\geq k\implies M_{i}=M_{k}$. 称模 $M$ 为 Artin 模或满足降链条件, 如果对任意子模降链

$$
M_{0}\supset\cdots\supset M_{i}\supset M_{i+1}\supset\cdots,\quad i\in\mathbb{Z}_{\geq0}
$$

皆存在 $k$ 使得 $i\geq k\implies M_{i}=M_{k}$.

若环 $R$ 作为左 $R$-模是 Noether (或 Artin) 模, 则称 $R$ 是左 Noether (或 Artin) 环; 可以类似地定义右 Noether (或 Artin) 环的概念.

上述条件 $i\geq k\Longrightarrow M_{i}=M_{k}$ 习称为链的稳定性. 左 (右) Noether/Artin 环要求的无非是左 (右) 理想的升链/降链条件, 对交换环不必分左右. 下面是几个基本例子.

◇ 易见 $\mathbb{Z}$ 是 Noether 环然非 Artin 环; 事实上根据下面的引理 6.10.4, 主理想环 (定义 5.3.7) 都是交换 Noether 环.

◇ 任意除环都是左右 Noether 和 Artin 环. 除环上的向量空间是 Noether 或 Artin 模当且仅当其维数有限.

◇ 交换环的局部化 $R\rightsquigarrow R[S^{-1}]$ 保持 Noether 和 Artin 性质 (命题 5.3.13), 这里 $S\subset R$ 是任意不含零的乘性子集.

引理 6.10.2 在短正合列 $0\to M'\to M\to M''\to0$ 中, $M$ 为 Noether (或 Artin) 模的充分必要条件是 $M'$, $M''$ 皆为 Noether (或 Artin) 模.

设 $M$, $N$ 是给定的模 $\Omega$ 的子模, 则当 $M$, $N$ 皆为 Noether (或 Artin) 模时, $M+N\subset\Omega$ 亦然. 特别地, Noether (或 Artin) 模的性质在子模, 商及有限直和下保持.

<!-- page 251 -->

证明 对于第一个断言, 由于 $M'$ 和 $M''$ 中的升 (或降) 链可以分别嵌入和拉回到 $M$ 中相应的链, 保持包含关系不变 (命题 6.1.12), 故 $M'$ 和 $M''$ 继承 $M$ 的链条件. 今设 $M'$ 和 $M''$ 皆为 Noether (或 Artin) 模, 考虑 $M$ 中的升 (或降) 链 $(M_{i})_{i=1}^{\infty}$. 据假设

$$
M'_{i}:=M_{i}\cap M',\quad M''_{i}:=(M_{i}+M')/M'
$$

作为 $M'$ 和 $M''$ 中的链对 $i\gg0$ 都是稳定的. 命题 6.1.13 蕴涵 $0\to M'_{i}\to M_{i}\to M''_{i}\to0$ 正合. 在升链情形下, 对交换图表

$$
\begin{array}{ccccc}0&\longrightarrow&M_{i}'&\longrightarrow&M_{i}&\longrightarrow&M_{i}''&\longrightarrow&0\\\ &\downarrow&&\downarrow&&\downarrow&\\0&\longrightarrow&M_{i+1}'&\longrightarrow&M_{i+1}&\longrightarrow&M_{i+1}''&\longrightarrow&0\end{array}
$$

当 $i\gg0$ 时, $M'_{i}\hookrightarrow M'_{i+1}$ 和 $M''_{i}\hookrightarrow M''_{i+1}$ 都变为同构; 根据命题 6.8.7, 命题 6.8.6 或直接作图追踪, 可知此时 $M_{i}\hookrightarrow M_{i+1}$ 亦为同构. 降链情形亦同.

为证第二个断言，仅须对短正合列

$$
\begin{array}{c}0\xrightarrow{}M\xrightarrow{}M+N\xrightarrow{}(M+N)/N\xrightarrow{}0\\\downarrow\simeq\\M/M\cap N\qquad(\because\text{命题 6.1.13})\end{array}
$$

应用上述结果.

命题6.10.3 设 $R$ 为左 Noether (或 Artin) 环, 则每个有限生成左 $R$-模都是 Noether (或 Artin) 模. 以右代左结果亦同.

证明 仅须考虑 Noether 情形. 设 $M$ 由有限子集 $X$ 生成, 对正合列 $R^{\oplus X}\to M\to0$ 应用上述结果. $\square$

引理 6.10.4 模 $M$ 是 Noether 模当且仅当每个子模 $N\subset M$ 都是有限生成的.

证明 假设 $N$ 非有限生成, 则可以递归地在 $N$ 中选取 $x_{1},\ldots,x_{i},\ldots$ 使得 $N_{i}:=\langle x_{1},\ldots,x_{i}\rangle$ 满足 $N_{i+1}\supsetneq N_{i}$, 由此得到永不稳定的子模升链, $M$ 非 Noether. 反过来, 假设每个子模 $N$ 皆有限生成, 对于 $M$ 中给定的升链 $(M_{i})_{i=1}^{\infty}$ 可定义子模 $N:=\bigcup_{i}M_{i}$; 设 $N$ 由有限子集 $X$ 生成, 由于每个 $x\in X$ 都属于某个 $M_{i(x)}$, 因而 $i\geq\max\{i(x):x\in X\}\Longrightarrow M_{i}=N$, 升链趋于稳定. $\square$

注记 6.10.5 不难看出 $M$ 是 Noether (或 Artin) 模当且仅当任一 $M$ 的子模族 $\mathcal{S}\neq\varnothing$ 相对于 $\subset$ 都有极大 (或极小) 元. 此性质显然蕴涵链条件 (给定链 $(M_{i})_{i=1}^{\infty}$，考虑 $\mathcal{S}=\{M_{i}:i\geq1\}$)，反过来说，如果子模族 $\mathcal{S}$ 没有极大 (或极小) 元，则从中可萃取一条

<!-- page 252 -->

升链 (或降链) 使得 $M_{i}\neq M_{i+1},i=1,2,\ldots$

下述定理给出了一套系统地构造交换 Noether 模的方法, 在代数几何学中尤其重要.

定理 6.10.6 (Hilbert 基定理) 令 $R$ 为 Noether 环, 则对任意 $n\geq1$ 多项式环 $R[X_{1},\ldots,X_{n}]$ 也是 Noether 环.

特别地, 系数在域上的有限元多项式环之商皆为 Noether 环.

证明 由于 $R[X_{1},\ldots,X_{n+1}]\simeq R[X_{1},\ldots,X_{n}][X_{n+1}]$，断言化约到 $n=1$ 亦即环 $R[X]$ 的情形。给定理想 $\mathfrak{a}\subset R[X]$，我们将指出如何递归地构造一列元素 $f_{1},\ldots,f_{m}\in\mathfrak{a}$ 使之生成 $\mathfrak{a}$，由引理 6.10.4 遂导出 $R[X]$ 为 Noether 环。

对任意 $f=\sum_{k=0}^{n}a_{k}X^{k}\in R[X]$, $a_{n}\neq0$, 定义其领导系数为

$$
\text{in}(f):=a_{n}.
$$

取 $f_{1}\in\mathfrak{a}\setminus\{0\}$ 使得 $\deg f_{1}$ 最小. 今假设已选取 $f_{1},\ldots,f_{k}\in\mathfrak{a}$, 倘若 $\mathfrak{a}=\langle f_{1},\ldots,f_{k}\rangle$ 则构造终止, 否则选择 $f_{k+1}\in\mathfrak{a}$ 使得 (i) $f_{k+1}\in\mathfrak{a}\setminus\langle f_{1},\ldots,f_{k}\rangle$; (ii) 在前述条件下 $\deg f_{k+1}$ 取最小可能的值. 置 $\alpha_{i}:=\operatorname{in}(f_{i})$. 由 $R$ 的升链条件, 理想 $\langle\alpha_{1},\ldots\rangle$ 有一族生成元 $\alpha_{1},\ldots,\alpha_{m}$. 倘若上述构造可以走到第 $m+1$ 步, 则有

$$
\text{in}(f_{m+1})=\sum_{i=1}^{m}u_{i}f_{i},\quad u_{1},\ldots,u_{m}\in R.
$$

根据前 $m$ 步的选取，对 $i=1,\ldots,m$ 皆有 $d_{i}:=\deg f_{m+1}-\deg f_{i}\geq0$. 显见

$$
f_{m+1}-\sum_{i=1}^{m}u_{i}f_{i}X^{d_i}\quad\in\mathfrak{a}\setminus\langle f_{1},\ldots,f_{m}\rangle
$$

的次数严格小于 $\deg f_{m+1}$, 此与 $f_{m+1}$ 的选取矛盾.

对于定义 5.6.8 里的形式幂级数环也有对应的结论.

定理 6.10.7 令 $R$ 为 Noether 环, 则对任意 $n\geq1$ 环 $R[\![X_{1},\ldots,X_{n}]\!]$ 也是 Noether 环.

证明 由 $R[\![X_{1},\ldots,X_{n+1}]\!]\simeq R[\![X_{1},\ldots,X_{n}]\!][\![X_{n+1}]\!]$ 化约到环 $R[\![X]\!]$ 的情形. 以下的证明理路与 $R[X]$ 的情形类似, 差异在于要考虑最低次项:

◇ 对任意 $f=\sum_{n\geq m}a_{n}X^{n}\in R$[X], 其中 $a_{m}\neq0$, 置 $v_{X}(f):=\min\{n:a_{n}\geq0\}$;

◇ 并将 $\operatorname{in}(f)$ 的定义改为 $a_{m}$;

◇ 在论证中以 $v_{X}$ 代 deg;

生成元 $f_{1},\ldots,f_{m}$ 的构造法是完全相同的.

<!-- page 253 -->

现在我们不用花太大力气, 就可以把 §4.6 的合成列概念移植到模论. 以下固定环 $R$ 并考虑其左模.

定义 6.10.8 设 $(I,\leq)$ 为全序集, 模 $M$ 的以 $I$ 为指标集的滤过是指一族子模

$$
M_{i}\subset M(i\in I),\quad i\leq j\implies M_{j}\subset M_{i}.
$$

今考虑 $I=\{0,\ldots,n\}$，形如 $M=M_{0}\supset M_{1}\supset\cdots\supset M_{n}=\{0\}$ 的滤过，诸商模 $M_{i}/M_{i+1}$ 称为其子商．若每个子商都是单模，则称此滤过为其合成列．其长度记为 $n+1$.

一如群的情形, 对形式如上的滤过可以透过插项来加细

$$
(\cdots\supset M_{i}\supset M_{i+1}\supset\cdots)\rightsquigarrow(\cdots\supset M_{i}\supset N\supset M_{i+1}\supset\cdots).
$$

合成列便是既无冗余项 $(M_{i+1}\subsetneq M_{i})$ 又无真加细 $(M_{i}\supset N\supset M_{i+1}\implies(N=M_{i})\vee(N=M_{i+1}))$ 的滤过. 因为这里不必操心子群的正则性, 所需论证较群的情形 (§4.6) 大大地简化了.

引理 6.10.9 模 M 有合成列的充要条件是它兼为 Noether 模和 Artin 模. 这类模被称为有限长度模.

证明 给定滤过 $(M_{i})_{i=0}^{n}$，注意到子商 $M_{i}/M_{i+1}$ 既是单模，自然也兼为 Noether 模和 Artin 模. 对短正合列 $0\to M_{i+1}\to M_{i}\to M_{i}/M_{i+1}\to0$ 从 $i=n-1$ 开始一步步利用命题 6.10.2，便可得到 $M_{n-1},\ldots,M_{0}=M$ 都是既 Noether 又 Artin 的.

反向假设 $M$ 是 Noether 模, 考虑子模族 $\mathcal{S}=\{N:N\subsetneq M\text{ 真子模}\}$. 当 $M\neq\{0\}$ 时 $\mathcal{S}\neq\varnothing$, 于是注记 6.10.5 蕴涵 $\mathcal{S}$ 包含极大元 $M_{1}$, 换言之 $M/M_{1}$ 是单模. 由于 $M_{1}$ 也是 Noether 的, 若 $M_{1}\neq0$ 则可续行此法, 得到一条降链 $M=M_{0}\supsetneq M_{1}\supseteq\cdots$. 若 $M$ 也是 Artin 模, 则此降链必须在有限步内终止于 $\{0\}$; 而按构造可知 $M_{i}/M_{i+1}$ 皆单. 此即所求的合成列. $\square$

对于模 $M$ 的合成列 $(M_{i})_{i=0}^{n}$，定义其 Jordan–Hölder 因子或合成因子构成的集合为

$$
\text{JH}(M):=\{M_{i}/M_{i+1}:i=0,\ldots,n-1\}.
$$

一般只考虑诸子商 $M_{i}/M_{i+1}$ 的同构类, 故应视 $\mathrm{JH}(M)$ 为带重数的集合, 因为同构的子商容许出现多次. 带重数集之间有自然的并运算 $\cup$ (元素的重数相加). 如果模 $M$ 的两个合成列具有同样的 Jordan–Hölder 因子集 (计入重数), 则称两合成列是等价的.

定理 6.10.10 (模的 Jordan–Hölder 定理) 对于有限长度模 $M$，任两个合成列都是等价的。换言之，带重数集 $JH(M)$ 的定义不依赖于合成列的选取。特别地，合成列的长度也是唯一的。

<!-- page 254 -->

在短正合列 $0\to M'\to M\to M''\to0$ 中, 模 $M$ 长度有限当且仅当 $M'$, $M''$ 亦然, 此时在计入重数的意义下有

$$
\mathrm{JH}(M)=\mathrm{JH}(M')\cup\mathrm{JH}(M'').
$$

证明 如上述，这是群的情形 §4.6 的简化版本：关键的 Zassenhaus 引理 4.6.4 和 Schreier 加细定理 4.6.6 对模依然成立. 短正合列与有限长度模的关系是命题 6.10.2 和引理 6.10.9 的直接推论. $\square$

# 6.11 半单模

本节将采取下述方便的约定, 这是约定 6.6.1 的特例.

约定 6.11.1 设 $M$ 为非零的左 $R$-模, 定义环 $A:=\operatorname{End}_{R}(M)^{\mathrm{op}}$, 则 $M$ 对下述右乘自然地成为右 $A$-模

$$
(m,a)\mapsto a(m),\quad m\in M,\ a\in A;
$$

取 $\text{End}_{R}(M)$ 的相反环是为了照顾映射合成的习惯写法. 事实上 $M$ 对此构成 $(R,A)$-双模: 乘法结合律 $r(ma)=(rm)a$ 反映了映射 $a$ 的 $R$-线性.

同理, 对非零右 $R$-模 $M$ 置 $A:=\operatorname{End}_{R}(M)$, 则左乘 $(a,m)\mapsto a(m)$ 赋予 $M$ 自然的 $(A,R)$-双模结构, 仍有乘法结合律 $a(mr)=(am)r$.

言归正传．单模的概念业已在定义 6.1.5 中提及, 我们现在予以进一步的考察．除非另作说明, 本节主要考虑环 $R$ 上的左模．若干例子:

◇ 设 $\mathfrak{a}\subset R$ 为左理想, 则商 $R/\mathfrak{a}$ 为单当且仅当 $\mathfrak{a}$ 是极大左理想.

◇除环 $D$ 上的向量空间 $V$ 是单 $D$-模当且仅当 $\dim_{D}V=1$.

◇ 设 $D$ 为除环, $V$ 为非零的右 $D$-向量空间, 定义环 $R:=\operatorname{End}(V_{D})$. 按约定 6.11.1 赋予 $V$ 左 $R$-模结构. 由于任意 $v\in V\setminus\{0\}$ 满足 $Rv=V$, 故 $V$ 作为 $R$-模总是单的. 常见的具体情形是给定 $n\in\mathbb{Z}_{\geq1}$, 将 $V=D^{n}$ 视同列向量 (竖), 此时 $R$ 可以等同于矩阵环 $M_{n}(D)$, 以矩阵的左乘作用于 $V$.

若考虑左 $D$-向量空间则须视 $V$ 为右 $R^{op}$-模; 当 $V=D^{n}$ 视同行 (横) 向量时, 以右乘代左乘, 上述的矩阵诠释依然成立.

引理 6.11.2 (Schur 引理) 设 $M_{1}$, $M_{2}$ 为单模, 则任何 $\varphi\in\mathrm{Hom}_{R}(M_{1},M_{2})$ 或者是同构, 或者是零同态. 特别地, 对任意单模 $M$, 自同态环 $\mathrm{End}_{R}(M)$ 必为除环.

证明 单模按定义非零. 运用单性可知或者 $\ker(\varphi)=M_{1}$，此时 $\varphi=0$；或者 $\ker(\varphi)=0$，此时 $M_{1}\simeq\operatorname{im}(\varphi)=M_{2}$，故 $\varphi$ 是同构. $\square$

<!-- page 255 -->

作为推论, 给定有限直和分解 $M=\bigoplus_{i=1}^{r}M_{i}^{\oplus n_i}$, 其中 $M_{1},\ldots,M_{r}$ 是互不同构的单模, 则引理 6.3.5 表明

$$
\text{End}_{R}(M)\to\prod_{i=1}^{r}M_{n_i}(D_{i})
$$

其中 $D_{i}:=\operatorname{End}_{R}(M_{i})^{op}$ 是除环, $M_{i}^{\oplus n_i}$ 是右 $D_{i}$-模, 而 $M$ 是右 $\operatorname{End}_{R}(M)^{op}$-模, 上述同构保持这些模结构.

引理 6.11.3 对任意非零模 $M$ 皆存在子模 $M_{2}\subset M_{1}\subset M$ 使得 $M_{1}/M_{2}$ 为单.

证明 取 $m\in M\setminus\{0\}$, $M_{1}:=Rm$, 定义 $R$ 的左理想 $\mathfrak{a}:=\ker[R\xrightarrow{r\mapsto rm}M_{1}]$ 以使 $R/\mathfrak{a}\simeq M_{1}$. 由 Zorn 引理 (定理 1.3.6) 知存在极大左理想 $\mathfrak{b}\supset\mathfrak{a}$, 取对应于 $\mathfrak{b}/\mathfrak{a}\subset R/\mathfrak{a}$ 的子模 $M_{2}\subset M_{1}$ 即可. $\square$

命题 6.11.4 对于模 M, 下述条件等价:

(i) $M$ 可表为一族单子模的和: $M=\sum_{i\in I}M_{i}$.

(ii) $M$ 可表为一族单子模的直和: $M=\bigoplus_{i\in I}M_{i}$.

(iii) 任意子模 $M'\subset M$ 皆为直和项: 换言之存在子模 $M''\subset M$ 使得 $M=M'\oplus M''$. 满足上述等价条件的模 $M$ 称为半单模.

在短正合列 $0\to M'\to M\to M''\to0$ 中，若 $M$ 半单则 $M'$ 和 $M''$ 皆半单.

证明 先证明给定短正合列 $0\to M'\to M\to M''\to0$，条件 (iii) 若对 M 成立，则对 $M'$ 和 $M''$ 亦然。设 $M'_{0}\subset M'$ 为子模，按假设存在 $N\subset M$ 使得 $M=M'_{0}\oplus N$。容易验证 $M'=M'_{0}\oplus(N\cap M')$，故 (iii) 对 M' 成立。另一方面，按假设 M' 是直和项：$M\simeq M'\oplus S$，于是 $M''\simeq M/M'$ 同构于 M 的子模 S，由前一步知 $M''$ 也满足 (iii)。这也说明了命题的最后一部分。

现证 (i) $\Longrightarrow$ (ii). 设 $M=\sum_{i\in I}M_{i}$, 每个 $M_{i}$ 都是单子模. 置

$$
\mathcal{J}:=\left\{J\subset I:\sum_{i\in J}M_{i}\text{是直和}\right\}.
$$

我们将用 Zorn 引理证明偏序集 $(\mathcal{J},\subset)$ 有极大元. 注意到空和定义为零模故 $\varnothing\in\mathcal{J}$, $\mathcal{J}\neq\varnothing$. 我们断言 $(\mathcal{J},\subset)$ 中每个链都有上界, 论证如下: 给定全序子集 $\mathcal{J}'\subset\mathcal{J}$, 并集 $J':=\cup_{J\in\mathcal{J}'}J$ 仍属于 $\mathcal{J}$, 这是因为 $\sum_{i\in J'}M_{i}$ 为直和当且仅当

$$
\forall i\in J',M_{i}\cap\sum_{\substack{j\in\mathcal{J}'\\j\neq i}}M_{j}=\{0\},
$$

而此条件仅须对 $J'$ 的有限子集检验即可.

<!-- page 256 -->

取 $J$ 为 $(\mathcal{J},\subset)$ 的极大元. 若 $\bigoplus_{i\in J}M_{i}=M$ 则得到 (ii), 否则存在 $k\in I$ 使得 $M_{k}\not\subset\bigoplus_{i\in J}M_{i}$; 因为 $M_{k}$ 单, $M_{k}\cap\bigoplus_{i\in J}M_{i}=\{0\}$, 由此可推出 $J\sqcup\{k\}\in\mathcal{J}$, 矛盾.

现证 (ii) $\Longrightarrow$ (iii). 任取子模 $M'\subset M=\bigoplus_{i\in I}M_{i}$, 置

$$
\mathcal{J}:=\left\{J\subset I:M'+\bigoplus_{i\in J}M_{i}\text{是直和}\right\}.
$$

仿照前面论证可知存在极大元 $J\in\mathcal{J}$, 我们断言 $M'':=\bigoplus_{i\in J}M_{i}$ 满足 $M=M'\oplus M''$. 设若不然, 必存在 $k\in I$ 使 $M_{k}\not\subset M'\oplus M''$, 单性蕴涵 $M_{k}\cap(M'\oplus M'')=\{0\}$, 从而 $J\sqcup\{k\}\in\mathcal{J}$ 导致矛盾.

现证 (iii) $\Longrightarrow$ (i). 我们断言任意非零子模 $M'\subset M$ 皆有单子模. 假设此性质并定义 $\operatorname{soc}(M)$ 为 $M$ 中所有单子模的和, 由 (iii) 知存在 $M'\subset M$ 使得 $M=\operatorname{soc}(M)\oplus M'$, 若 $M'\neq\{0\}$ 则存在单子模 $N\subset M'$, 于是从 $N\subset\operatorname{soc}(M)\cap M'=\{0\}$ 导出矛盾.

最后断言的证明如下. 引理 6.11.3 给出 $M'$ 的单子商 $M_{1}/M_{2}$. 证明开端已经说明了 $M'$ 和 $M_{1}$ 继承 $M$ 之性质 (iii), 于是存在嵌入 $M_{1}/M_{2}\hookrightarrow M_{1}\subset M'$, 此即所求的单子模. $\square$

证明中为任意模 $M$ 引入了基座的概念, 其定义为

$$
\operatorname{soc}(M):=\sum_{\substack{N\subset M\\\text{单子模}}}N,
$$

换言之, $\operatorname{soc}(M)$ 是 $M$ 的极大半单子模. 单模的同态像或者是零, 或者仍是单模, 于是任意模同态 $\varphi:M_{1}\to M_{2}$ 皆诱导 $\operatorname{soc}(\varphi):\operatorname{soc}(M_{1})\to\operatorname{soc}(M_{2})$. 换句话说, $\operatorname{soc}(-)$ 定义了从 $R\text{-}\mathsf{Mod}$ 到由半单模组成的全子范畴 $R\text{-}\mathsf{Mod}_{\mathrm{ss}}$ 的函子.

另一个有用的概念是有限长度模M的半单化：取

$$
M_{\mathrm{ss}}:=\bigoplus_{N\in\mathrm{JH}(M)}N,
$$

直和中计入 Jordan–Hölder 因子的重数. 尽管 $M_{ss}$ 的同构类按定理 6.10.10 是唯一确定的, 然而 $M\mapsto M_{ss}$ 并非函子, 其定义涉及合成列的选取.

下面的 Fitting 引理在许多数学问题中有出乎意料的妙用, 我们将在 §6.12 运用.

引理 6.11.5 (H. Fitting) 设 $M$ 为有限长度非零模, $u\in\operatorname{End}_{R}(M)$. 存在典范分解

$$
M=\ker(u^{\infty})\oplus\operatorname{im}(u^{\infty})
$$

其中 $\ker(u^{\infty})$ 和 $\operatorname{im}(u^{\infty})$ 在 $u$ 作用下不变, 而且

◇$u|\operatorname{im}(u^{\infty})$ 是 $\operatorname{im}(u^{\infty})$ 的可逆自同态,

<!-- page 257 -->

◇$u|\ker(u^{\infty})$ 是 $\ker(u^{\infty})$ 的幂零自同态.

证明 因为 $M$ 长度有限, 子模链

$$
\ker(u)\subset\ker(u^{2})\subset\cdots,
$$

$$
\text{im}(u)\supset\text{im}(u^{2})\supset\cdots
$$

分别终止于 $\ker(u^{\infty})$ 和 $\operatorname{im}(u^{\infty})$，不难看出它们是 $u$-不变的。主要任务是证明直和分解 $M=\ker(u^{\infty})\oplus\operatorname{im}(u^{\infty})$。取 $n\gg0$ 使得 $\ker(u^{\infty})=\ker(u^{n})$，$\operatorname{im}(u^{\infty})=\ker(u^{n})$。若 $x\in\operatorname{im}(u^{\infty})$，$x=u^{n}(y_{n})$ 满足 $u^{n}(x)=0$，则 $y_{n}\in\ker(u^{2n})=\ker(u^{n})$，故 $x=0$。于是 $\ker(u^{\infty})\cap\operatorname{im}(u^{\infty})=\{0\}$。

另一方面, 任意 $x\in M$ 可表作

$$
x=\underbrace{(x-u^{n}(y))}_{\in\ker(u^n)}+\underbrace{u^{n}(y)}_{\in\operatorname{im}(u^n)},\quad y\in M,u^{n}(x)=u^{2n}(y),
$$

这样的 $y$ 之所以存在是因为 $\operatorname{im}(u^{n})=\operatorname{im}(u^{2n})$; 由此得出 $\ker(u^{\infty})+\operatorname{im}(u^{\infty})=M$. 直和分解成立.

容易看出 $u|\ker(u^{\infty})$ 幂零而 $u|\operatorname{im}(u^{\infty})$ 是满射. 从 $\ker(u)\cap\operatorname{im}(u^{\infty})\subset\ker(u^{\infty})\cap\operatorname{im}(u^{\infty})=\{0\}$ 可知 $u|\operatorname{im}(u^{\infty})$ 亦为单射. 证毕. $\square$

# 6.12 不可分模

深入不可分模之前，我们先考虑一个稍广的概念。请回忆加性范畴的定义 3.4.12。
定义 6.12.1 加性范畴 $\mathcal{C}$ 中的非零对象 $M$ 称为不可分的，如果它仅有唯一一种双积表达式 $M=X\oplus Y$（见定义 3.4.8 及其符号，在此不论顺序），由 $\iota_{1}=p_{1}:M\xrightarrow{\mathrm{id}}M$ 和零态射 $0\xleftarrow{p_{2}}M$ 给出，亦即平凡双积：$X=M,Y=0$。

取定环 $R$，定义施于加性范畴 $R$-Mod 便得到不可分模的概念。它通常弱于单性。
例 6.12.2 设 $R$ 为主理想环，$\mathfrak{p}$ 为其中的非零素理想，$n\geq1$，则 $R$-模 $R/\mathfrak{p}^{n}$ 不可分，然而在 $n\geq2$ 时非单。

加性范畴中的自同态集带有环结构. 环中元素 $a$ 如满足 $a^{2}=a$ 则称为幂等元. 如存在 $m>1$ 使得 $a^{m}=0$ 则称为幂零元. 本节还需要进一步的概念.

定义 6.12.3 在本节中, 若环 $S$ 的子集 $S\setminus S^{\times}$ 构成双边理想, 则称 $S$ 是局部环.

当 $S$ 交换时, 这相当于要求 $S$ 有唯一的极大理想 $\mathfrak{m}:=S\smallsetminus S^{\times}$, 这是局部交换环的寻常定义.

<!-- page 258 -->

我们先考察加性范畴 $\mathcal{C}$ 中非零对象的有限直和分解 $M=\bigoplus_{i=1}^{n}M_{i}$. 根据双积定义 3.4.8 的 $n$ 元情形, 对每个 $1\leq1\leq n$ 都有投影态射

$$
p_{i}:M\twoheadrightarrow M_{i}
$$

$$
\sum_{j=1}^{n}m_{j}\mapsto m_{i},\quad\forall j,m_{j}\in M_{j},
$$

再与包含态射 $\iota_{i}:M_{i}\hookrightarrow M$ 合成就得到 $e_{i}=\iota_{i}p_{i}\in\text{End}(M)$. 它们有以下性质:

E.1 $e_{i}$ 是幂等元: $e_{i}^{2}=(\iota_{i}p_{i})(\iota_{i}p_{i})=\iota_{i}(p_{i}\iota_{i})p_{i}=\iota_{i}p_{i}$.

E.2 正交性: $i\neq j\implies e_{i}e_{j}=\iota_{i}p_{i}\iota_{j}p_{j}=0$.

E.3 等式 $\sum_{i=1}^{n}e_{i}=1$ 在环 $\operatorname{End}(M)$ 中成立.

注意到 $e_{i}=1\iff M_{i}=M$, 而 $e_{i}=0\iff M_{i}=\{0\}$.

接着取定环 $R$ 并考察范畴 $\mathcal{C}=R\text{-}\mathcal{M}\text{od}$ 的情形. 此时直和项 $M_{i}$ 可以由幂等态射的核来刻画: $\iota:M_{i}\to\ker(\sum_{j\neq i}e_{j})\subset M$. 逆观之, 给定满足 $\mathbf{E.1}-\mathbf{E.3}$ 的幂等元族 $(e_{i})_{i=1}^{n}$, 定义核 $M_{i}:=\ker(\sum_{j\neq i}e_{j})\xrightarrow{\iota_{i}}M$ 如上. 立见 $\operatorname{im}(e_{i})\subset M_{i}$, 因此 $e_{i}$ 可分解为 $\iota_{i}p_{i}$, 其中 $p_{i}:M\to M_{i}$. 我们导出

$\forall i,j,p_{i}\iota_{j}=\begin{cases}\mathrm{id}_{M_i},&i=j\\0,&i\neq j\end{cases}$ $\because$ 两侧左合成单射 $\iota_{i}$ 后验证,

$$
\sum_{i=1}^{n}\iota_{i}p_{i}=\sum_{i=1}^{n}e_{i}=\mathrm{id}_{M}.
$$

这无非是双积定义 3.4.8 的 $n$ 元版本，于是 $\bigoplus_{i=1}^{n}M_{i}=M$.

命题 6.12.4 对于 $R$-Mod 的任意非零对象 $M$, 上述方法给出双射

$$
\left\{\text{直和分解}M=\bigoplus_{i=1}^{n}M_{i},M_{i}\subset M\right\}\\\updownarrow1:1
$$

$\{\mathrm{End}_{R}(M)$ 中的幂等元系 $(e_{i})_{i=1}^{n}$: 满足性质 $\mathbf{E.1}-\mathbf{E.3}\}$,

直和分解项的重排对应于 $e_{1},\ldots,e_{n}$ 上的重排. 模 $M$ 不可分当且仅当在环 $\operatorname{End}_{R}(M)$ 中有 $e^{2}=e\Longrightarrow(e=0\vee e=1)$.

证明 易见上述的双向映射 (直和分解 $\leftrightarrow$ 幂等元系) 是互逆的, 而且显然保持重排作用. 当 $n=2$ 时, 由上述讨论可知直和分解 $M=X\oplus Y$ 一一对应于幂等元 $e\in\mathrm{End}_{R}(M)$, 平凡分解对应于 $e=0,1$. $\square$

<!-- page 259 -->

给定一族幂等元 $(e_{i})_{i=1}^{n}$ 模满足 E.1 和 E.2 者，可以添入幂等元 $e_{n+1}:=1-\sum_{i=1}^{n}e_{i}$，扩增后的 $(e_{i})_{i=1}^{n+1}$ 仍然正交并满足 $\sum_{i=1}^{n+1}e_{i}=1$，而且每个有 $n+1$ 个元素并满足性质 E.1 — E.3 的幂等元系都来自这套手续.

注记 6.12.5 命题 6.12.4 中的对应对于比 R-Mod 更广的一类范畴也成立。仔细观察上述讨论，可知关键在于要求任意幂等自同态 $e:M\to M$ 皆有核 $\ker(e):=\ker(e,0)$ 。满足这种性质的加性范畴称为伪 Abel 范畴或 Karoubi 范畴。这个概念在 K-理论和代数几何中有所应用，在此不细说，仅须牢记一点：以后将介绍的 Abel 范畴必是伪 Abel 范畴；而范畴 R-Mod 既是 Abel 范畴的一类特例，也是一般理论的样板。

引理 6.12.6 设 $\mathcal{C}$ 为加性范畴, $M$ 为 $\mathcal{C}$ 中的非零对象.

1. 若 $\operatorname{End}_{R}(M)$ 是局部环, 则 $M$ 不可分.

2. 当 $\mathcal{C}=R\text{-}\mathsf{Mod}$, 模 $M$ 不可分且长度有限时, 任意元素 $u\in\operatorname{End}_{R}(M)$ 或者幂零, 或者可逆, 而且 $\operatorname{End}_{R}(M)$ 是局部环.

证明 如有非平凡的分解 $M=X\oplus Y$，相应的幂等元 $e_{1}$，$e_{2}$ 非零并满足 $e_{1}e_{2}=0$，故皆不可逆，然而 $e_{1}+e_{2}=1$，与 $\mathrm{End}(M)$ 的局部性矛盾.

设 $M$ 长度有限, Fitting 引理 6.11.5 蕴涵 $\operatorname{End}_{R}(M)$ 的元素或幂零或可逆. 为了证明 $\operatorname{End}_{R}(M)$ 是局部环, 仅须说明在 $\operatorname{End}_{R}(M)$ 中 (a) 幂零元乘以任何元素依然幂零, (b) 幂零元的和依然幂零. 首先对 (a) 设 $u,v\in\operatorname{End}_{R}(M)$, 其中 $u\neq0$ 不可逆. 取 $n\geq1$ 使得 $u^{n+1}=0$, $u^{n}\neq0$, 由 $u^{n}(uv)=0=(vu)u^{n}$ 知 $uv$ 和 $vu$ 皆不可逆. 今对 (b) 取幂零元 $u_{1}$, $u_{2}$. 假若 $u_{1}+u_{2}$ 可逆, 置 $v_{i}:=u_{i}(u_{1}+u_{2})^{-1}$ ($i=1,2$), $v_{1}+v_{2}=1$. 上一步蕴涵 $v_{1},v_{2}$ 不可逆幂零, 由熟悉的公式

$$
(1-v_{2})^{-1}=1+v_{2}+v_{2}^{2}+\cdots\quad(\text{有限和}),
$$

知 $v_{1}=1-v_{2}$ 可逆, 矛盾.

引理 6.12.7 设 $M$, $N$ 为 $R$-Mod (或任一仿 Abel 范畴, 如上述) 的非零对象, $N$ 不可分. 若 $u\in\operatorname{Hom}_{R}(M,N)$, $v\in\operatorname{Hom}(N,M)$ 满足 $vu\in\operatorname{End}(M)$ 可逆, 则 $u$ 和 $v$ 皆为同构.

证明 置 $e:=u(vu)^{-1}v\in\operatorname{End}_{R}(N)$, 于是乎

$$
e^{2}=u(vu)^{-1}vu(vu)^{-1}v=u(vu)^{-1}v=e.
$$

由 $(vu)^{-1}veu=(vu)^{-1}vu(vu)^{-1}vu=1$ 和 $M$ 非零可知 $e\neq0$，又因为 $N$ 不可分，必有 $e=1$。于是从 $e$ 的定义看出 $u$ 有右逆，同时 $u$ 也有左逆 $(vu)^{-1}v:N\to M$，故 $u$ 为同构。从而 $v=(vu)u^{-1}$ 亦为同构。$\square$

<!-- page 260 -->

定理 6.12.8 假设在 $R$-Mod (或任一伪 Abel 范畴) 中有同构

$$
\bigoplus_{i=1}^{r}M_{i}\simeq\bigoplus_{j=1}^{s}N_{j}
$$

其中每个 $M_{i}$, $N_{j}$ 都不可分 (容许重复), $\text{End}(M_{i})$, $\text{End}(N_{j})$ 皆是定义 6.12.3 意义下的局部环, 则 $r=s$ 而且 $(M_{i})_{i=1}^{r}$, $(N_{j})_{j=1}^{s}$ 精确到重排是逐项同构的, 亦即

$$
\exists\sigma\in\mathfrak{S}_{r},\forall1\leq i\leq r,M_{i}\simeq N_{\sigma(i)}.
$$

证明 不妨设 $s\geq r\geq1$, 置 $M=\bigoplus_{i=1}^{r}M_{i}$. 命题 6.12.4 给出环 $\mathrm{End}(M)$ 的幂等元及其分解:

$$
e_{i}:M\overset{p_{i}}{\twoheadrightarrow}M_{i}\overset{\iota_{i}}{\hookrightarrow}M,
$$

$$
f_{j}:M\overset{q_{j}}{\twoheadrightarrow}N_{j}\overset{\kappa_{j}}{\hookrightarrow}M.
$$

使用公式 $p_{1}\iota_{1}=\mathrm{id}_{M_1}$ 可得

$$
\sum_{j=1}^{s}p_{1}f_{j}\iota_{1}=p_{1}\left(\sum_{j=1}^{s}f_{j}\right)\iota_{1}=p_{1}\cdot\mathrm{id}_{M}\cdot\iota_{1}=\mathrm{id}_{M_1}.
$$

根据条件, End($M_{1}$) 是局部环, 必存在 $j_{0}$ 使 $p_{1}f_{j_0}\iota_{1}\in$ End($M_{1}$)$^{\times}$; 重排下标以确保 $j_{0}=1$. 由 $p_{1}f_{1}\iota_{1}=(p_{1}\kappa_{1})(q_{1}\iota_{1})$ 配合引理 6.12.7 便得到同构 $q_{1}\iota_{1}:M_{1}\to N_{1}$ 和 $p_{1}\kappa_{1}:N_{1}\to M_{1}$. 于是当 $r=s=1$ 时定理证毕.

以下设 $s>1$. 将 $\mathrm{id}_{M}$ 按两套直和分解和 §6.3 的办法表成矩阵形式

$$
\mathcal{M}:\bigoplus_{i=1}^{r}M_{i}\xrightarrow{(q_{j}\iota_{i}\in\operatorname{Hom}(M_{i},N_{j}))_{i,j\geq1}}\bigoplus_{j=1}^{s}N_{j}
$$

我们业已说明了矩阵的左上角 $q_{1}\iota_{1}$ 是可逆元. 按照线性代数中熟悉的消元法, 将 $\mathcal{M}$ 从左, 右分别合成一个可逆方阵后, 可得新的 $\mathcal{M}^{\prime}:\bigoplus_{i=1}^{r}M_{i}\to\bigoplus_{j=1}^{s}N_{j}$ 使其矩阵形如

$$
\begin{pmatrix}q_{1}\iota_{1}&0&\cdots&0\\0&&&\\\vdots&&\mathcal{M}''&\\0&&&\end{pmatrix}
$$

<!-- page 261 -->

而且 $\mathcal{M}'$ 依然可逆. 同样由矩阵运算可知块 $\mathcal{M}'':\bigoplus_{i>1}M_{i}\to\bigoplus_{j>1}N_{j}$ 亦为同构, 对 $\max\{r,s\}$ 递归地论证即可完成证明. $\square$

推论 6.12.9 (Krull–Remak–Schmidt) 任意长度有限的非零 $R$-模 $M$ 都能分解为不可分模的直和 $M=\bigoplus_{i=1}^{n}M_{i}$, 而且 $M_{1},\ldots,M_{n}$ 在同构和重排的意义下唯一.

证明 唯一性源自引理 6.12.6 和定理 6.12.8. 至于存在性, 设有非平凡分解 $M=X\oplus Y$, 则 $\ell(X),\ell(Y)<\ell(M)$; 若 X, Y 中任一者可分, 续行如是操作, 分解必在 $\ell(M)$ 步内停止. $\square$

推论 6.7.9 中有限交换群的结构定理如按注记 6.7.10 的办法细分, 可视为 Krull-Remak-Schmidt 定理的一个简单特例.

# 习题

1. 对于小范畴 $I$ 以及函子 $\alpha:I\to R$-Mod, 在对象层面记作 $i\mapsto M_{i}$, 证明 $\varinjlim_{i}M_{i}:=\varinjlim\alpha$ 有直接的构造如下:

$$
\varinjlim_{i}M_{i}:=\left(\bigoplus_{i\in\mathrm{Ob}(I)}M_{i}\right)\big/N
$$

其中子模 $N=\left\langle\alpha(f)(x_{i})-x_{j}:i\overset{f}{\to}j,x_{i}\in M_{i},x_{j}\in M_{j}\right\rangle.$

2. 任取环 $A$ 和右 $A$-模 $V=A^{\oplus I}$，其中 $I$ 为无穷集。证明环 $R:=\mathrm{End}(V_{A})$ 满足 $(R_{R})^{\oplus2}\simeq R_{R}$，因此 $R$ 不满足右不变基数性质。提示选取同构 $V\overset{\sim}{\to}V\oplus V$ 并应用函子 $\mathrm{Hom}_{A}(V,-)$。

![](../images/5a45da4789495f6b564805ff.png)

3. 回忆范畴中心的概念 (定义 2.3.8)，对任意环 $R$ 证明 $\mathrm{Mod}-R$ 的中心等同于环的中心 $Z_{R}$.
[提示] 先观察到 $R$ 视为右 $R$-模其自同态环等同于 $R$.

4. 完整证明注记 6.5.10 的断言.

5. 对于主理想环 $R$ 上的有限生成模 $N$，证明子模 $N_{0}$ 的初等因子 $\mathfrak{d}(N_{0})_{1}\supset\cdots$ 可以作为子理想插入 $N$ 的初等因子 $\mathfrak{d}(N)_{1}\supset\cdots$；阐明这句话的意义，并对商模证明同样结果。提示化约到 $N=N[p^{\infty}]$ 的情形，利用 (6.3) 证明 $N_{0}$ 的图表 (6.4) 可以嵌入 $N$ 的图表。

6. 命题 6.8.6 中的连接同态具备函子性, 试解释之.

7. (Schanuel 引理) 给定 $R$-Mod 中的短正合列

$$
0\to K\to P\xrightarrow{\phi}M\to0,
$$

$$
0\to L\to Q\xrightarrow{\psi}M\to0,
$$

其中 $P,Q$ 都是投射左 $R$-模.

(a) 定义子模 $X:=\{(p,q)\in P\oplus Q:\phi(p)=\psi(q)\}$，说明有自然的短正合列 $0\to L\to X\to P\to0$ 和 $0\to K\to X\to Q\to0$;

<!-- page 262 -->

![](../images/ca650854145420deeaef198a.png)

(b) 证明 $K\oplus Q\simeq L\oplus P$. （提示）应用命题 6.9.8.

8. 置 $\mathbb{Z}_{(p)}:=\bigcup_{k\geq0}p^{-k}\mathbb{Z}$, 证明 $\mathbb{Z}_{(p)}/\mathbb{Z}$ 作为 $\mathbb{Z}$-模是 Artin 模, 然非 Noether 模.

9. 令 $R$ 为整环而 $K$ 为其分式域. 若对每个 $x\in K^{\times}$ 皆有 $x\in R$ 或 $x^{-1}\in R$, 则称 $R$ 为赋值环 (亦见定义 10.6.2).

(i) 证明赋值环 $R$ 中的有限生成理想都是主理想;

(ii) 证明赋值环 $R$ 是 Noether 环当且仅当 $R$ 是主理想环;

(iii) 说明 $\mathbb{C}[\![t]\!]$ 是 Noether 赋值环, 而 $\bigcup_{n\geq1}\mathbb{C}[\![t^{1/2^n}]\!]$ 是非 Noether 的赋值环.

10. 定义 $\mathbb{Z}$-模 $D:=\mathbb{R}\otimes_{\mathbb{Z}}(\mathbb{R}/\pi\mathbb{Z})$，此处 $\pi$ 表圆周率。证明在 $D$ 中 $a\otimes b=0\iff b\in\mathbb{Q}\pi$。
$\underline{\text{提示}}$ 方向 $\Longleftarrow$ 比较容易。对于 $\Longrightarrow$，一种方法是表 $\mathbb{R}$ 为其一切有限生成 $\mathbb{Z}$-子模 $M$ 的滤过 $\varinjlim$，则命题 6.9.2 说明 $D\simeq\varinjlim_{M}\left(M\otimes_{\mathbb{Z}}\mathbb{R}/\pi\mathbb{Z}\right)$，右侧仍是滤过 $\varinjlim$。故若 $a\in\mathbb{R}\setminus\{0\}$ 满足 $a\otimes b=0$，则存在有限生成 $\mathbb{Z}$-子模 $M\subset\mathbb{R}$，$M\supset\mathbb{Z}a$ 满足于 $a\otimes b\mapsto0\in M\otimes_{\mathbb{Z}}\mathbb{R}/\pi\mathbb{Z}$；用初等因子定理 6.7.7 证明此时必有 $b\in\mathbb{Q}\pi$。

11. (Hilbert 第三问题) 按定义, 三维 Euclid 空间 $\mathbb{E}^{3}$ (取定原点后 $\simeq\mathbb{R}^{3}$) 中的多面体是由有限多个半平面 $H_{\alpha}=\{x\in\mathbb{E}^{3}:\alpha(x)\geq0\}$ 交出的有界子集 $P$, 其中 $\alpha:\mathbb{E}^{3}\to\mathbb{R}$ 是仿射函数; 具体观之, 它们无非是中学数学里的空间多面体, 例如

![](../images/2dfbbb147efdc98039e8b3c8.png)

等等. 能经由一连串平移, 镜射和旋转而叠合的两个多面体称为全等的, 我们今后仅在全等意义下考察多面体. 其严格定义则是凸分析的内容.

若两个多面体 $P,P^{\prime}$ 能各自剖分成同样多份较小的多面体 (比方用平面切割)

$$
P=P_{1}\cup\cdots\cup P_{r},\quad P'=P'_{1}\cup\cdots\cup P'_{r}
$$

使得对每个 $P_{i}$ 皆全等于 $P'_{i}$，则称 $P$ 和 $P'$ 是剖分全等的。按常理，任何关于多面体体积的合理概念都应当在剖分全等下不变；对于二维空间 $\mathbb{E}^{2}$ 自然也有相应的定义。为了研究多面体的体积，Euclid 在《几何原本》卷 XI 运用了所谓的 Eudoxus 穷竭法，这是现代极限概念的先声。包括 Gauss 在内的许多数学家对此不甚满意，他们问：是否能用初等的剖分方法来判定两个多面体有相同体积？二维情形的答案是肯定的 (Bolyai–Gerwien 定理, 见 [17, Theorem 24.7])，三维情形则是 Hilbert 在 1900 年世界数学家大会上提出的问题之一。以下勾勒 M. Dehn 对此的否证。

(i) 对于多面体 $P$ 的棱 $E$, 记其长度为 $\ell(E)\in\mathbb{R}$, 而其二面角 $\angle E\in\mathbb{R}/\pi\mathbb{Z}$ 定义如下: 任取过 $E$ 内部一点 $x$ 并与 $E$ 垂直的平面 $L$, 计算多边形 $L\cap P$ 在顶点 $x$ 处的内角即是 $\angle E$. 定义 $P$ 的 Dehn 不变量为

$$
\delta(P):=\sum_{E:\text{棱}}\ell(E)\otimes\angle E\in A.
$$

<!-- page 263 -->

证明任意立方体的 $\delta$ 为 $0$. 证明棱长为 $\ell$ 的正四面体的 $\delta$ 为 $6\ell\otimes\arccos(\frac{1}{3})$.

(ii) 证明若空间中某一平面 $\alpha=0$ 将多面体 $P$ 切成两份 $P=P_{+}\cup P_{-}$，这里 $P_{\pm}:=P\cap\{\pm\alpha\geq0\}$，则 $\delta(P)=\delta(P_{+})+\delta(P_{-})$。所以 Dehn 不变量在剖分全等下保持不变。提示讨论平面 $\alpha=0$ 截出的新棱，典型状况含以下几种

![](../images/f147e55401116b4a3a42d4f2.png)

![](../images/34c481090c478f112100ba3a.png)

其中粗线代表所考虑的新棱, 阴影是平面截出的部分. 以张量积的性质导出 $\delta(P)=\delta(P_{+})+\delta(P_{-})$.

(iii) 证明正四面体不可能与立方体剖分全等, 尽管它们的体积可以相同. 提示问题归结为 $\arccos(\frac{1}{3})\notin\mathbb{Q}\pi$ . 读者可尝试直接论证, 或承认之后的命题 9.8.5.

![](../images/37a5b38b2a9de4694c90d432.png)

注记: J.-P. Sydler (1965) 证明了 $\mathbb{E}^{3}$ 中两个多面体 $P,P'$ 剖分全等当且仅当它们有相同的体积与 Dehn 不变量.

12. 证明推论 6.7.11 的构造 $A\mapsto A^{\vee}$ 给出从有限交换群范畴 $\mathrm{FinAb}$ 到 $\mathrm{FinAb}^{\mathrm{op}}$ 的等价, 并说明它是正合函子.

13. 对于具有指数的交换群 $A$，证明 (6.5) 的同态 $\iota_{A}$ 是单射. （提示）容易处理循环群的情形，利用 $\mathbb{Q}/\mathbb{Z}$ 是可除 $\mathbb{Z}$-模的性质以过渡到一般情况.

![](../images/ce83fcbe5c31a5638b389c5e.png)

14. 用图追踪完成命题 6.8.7 的证明.

<!-- page 264 -->
