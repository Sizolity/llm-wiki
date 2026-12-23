<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 265-306 | 第 7 章 代数初步 | engine: OXR API -->

<!-- page 265 -->

# 第七章 代数初步

代数学中出现的许多环结构同时是域上的向量空间：环的加法来自向量空间加法，而乘法 $(x,y)\mapsto xy$ 是向量空间上的双线性型．典型例子是域 $\mathbb{K}$ 上的 $n\times n$ 矩阵环 $M_{n}(\mathbb{K})$．实践中这类结构屡见不鲜，称为域上的“代数”．一般地说，代数既可以看作是带有交换环 $R$ 的纯量乘法的环，又能视为叠架在 $R$-模上的环结构；后一视角在幺半范畴和辫结构的框架下有深远的推广．

除了代数的一般概念，包括张量积和域变换等操作，本章还涉及:

1. 整性和有限性: 这些概念常见于域论和交换环论, 本章乘势予以一般的处理. 这方面一个重要且有趣的结果是 Frobenius 定理 7.2.9, 它断言有限维可除 $\mathbb{R}$-代数在同构意义下只有 $\mathbb{R},\mathbb{C},\mathbb{H}$ 三种.

2. 张量代数和由之衍生的对称代数和外代数: 它们是微分几何学的基本工具, 也是线性代数学的自然延伸; 譬如用外代数能为 $\mathbb{C}^{n}$ 的全体 $k$-维子空间赋予自然的几何结构, 称为 Grassmann 簇. 为了进行有系统的探究, 代数和张量积的抽象概念实属必要, 分次结构的概念也会自然地出现. 范畴语言在这些问题上将展现它独有的威力.

3. 迹和范数也是域论所需的概念, 它们本质上无非是线性代数的某种推广; 是以本章将在一般的框架下加以梳理, 并处理一般交换环上的行列式理论.

# 阅读提示

基于编排考量, 无法在本章多谈有趣的具体例子, 读者应以掌握矩阵代数的性质为首务. 因此本章的形式化风格也偏重, §7.2 和 §7.7 对此或有一定程度的调节作用.

张量积和分次结构是研究张量代数的必要准备, 为此还需要范畴语言. 不过读者亦可反其道而行: 因为张量代数兴许是一种更 “具体” 的数学对象 (至少更实用), 由之贯通前述各项预备知识也不失为一种办法, 这也合乎历史发展的顺序. §7.8

<!-- page 266 -->

的结果只会在域论的研究中用到.

张量代数的详细讨论理应是线性代数课程的内容, 读者可参照标准教材如 [52, 第六章].

# 7.1 交换环上的代数

以下设 $R$ 为非零交换环, 其上的模不必分左右, 但以下习惯用左模的记法. 本书所谓的代数都是含幺结合代数.

回忆到 $R$-模自动是 $(R,R)$-双模, 按 $rmr':=rr'm$ 定义双边纯量乘法便是. 以下将采用平衡积 (定义 6.5.5) 的 $(R,R)$-双模版本, 在注记 6.5.10 已有说明.

定义 7.1.1 环 $R$ 上的代数意指一个兼具环与 $R$-模结构的集合 $A$，使得环的加法等于 $R$-模的加法，而环的乘法 $(x,y)\mapsto xy$ 是平衡积 $A\times A\to A$（视 $A$ 为 $(R,R)$-双模），后者等价于：

$$
(rx)y=x(ry)=r(xy),\quad x,y\in A,\ r\in R.
$$

代数 $A_{1},A_{2}$ 间的同态意谓 $R$-线性的环同态 $A_{1}\to A_{2}$, 同理可对 $R$-代数定义同构的概念. 子代数是在纯量乘法下封闭的子环, 左/右理想和双边理想的定义类似.

约定 7.1.2 为了使理论规整, 如无另外申明, 本章不假设 $R$-代数 $A$ 是非零环. 这么作的便利可以从定义 7.1.6 察见端倪.

代数 $A$ 对双边理想 $I$ 的全体 (加法) 陪集构成商 $A/I$, 它兼具现成的环结构和商模结构, 易见 $A/I$ 对此构成一个代数, 自然地称为商代数. 准此要领, 可以探讨 $R$-代数之间的同构, 商, 同态的核等等概念. 如果代数 $A$ 作为环是除环, 便称 $A$ 为可除代数.

对于理想 $I\subset R$, 容易看出 $IA:=\{\sum_{k}t_{k}a_{k}:\forall k,t_{k}\in I,a_{k}\in A\}$ 构成 $A$ 的理想.

以 1 表 $A$ 的乘法幺元, $Z_{A}$ 表 $A$ 的中心. 因为定义蕴涵

$$
rx=1\cdot rx=(r\cdot1)x,\quad rx=rx\cdot1=x\cdot(r\cdot1),
$$

纯量乘法可以无歧义地写作左乘或右乘. 又由于上式导致 $(rs)\cdot1==r(s\cdot1)=(r\cdot1)(s\cdot1)$, 映射 $r\mapsto r\cdot1$ 给出环同态 $\sigma:R\to Z_{A}$. 反过来说, 给定环同态 $\phi:R\to A$ 也就赋予了 $A$ 一个 $R$-模结构 $\sigma(r)a=ra$, 左侧为环乘法, 右侧为模的纯量乘法; 它满足定义 7.1.1 当且仅当 $\operatorname{im}(\sigma)\subset Z_{A}$.

命题 7.1.3 在环 $A$ 上给定 $R$-代数结构相当于给定环同态 $\sigma:R\to Z_{A}$, 两者的对应由 $\sigma(r)a=ra$ 确定. 两个 $R$-代数间的同态 $\phi:A_{1}\to A_{2}$ 无非是令下图交换的环同态

<!-- page 267 -->

$\phi:A_{1}\to A_{2}$:

![](../images/9638a8bab2b1fdaec9c82c76.png)

其中同态 $\sigma_{i}:R\to Z_{A_i}$ 确定 $A_{i}$ 的 $R$-代数结构 $(i=1,2)$.

证明 先前已经说明了代数与同态 $R\to Z_{A}$ 的对应. 对于环同态 $\phi:A_{1}\to A_{2}$ 如上, 记 $1_{A_i}$ 为 $A_{i}$ 的幺元, 由等式 $\phi(ra)=\phi(r\cdot1_{A_1})\phi(a)$ 可知 $\phi$ 是 R-线性的当且仅当 $\phi(r\cdot1_{A_1})=r\cdot1_{A_2}$, 此即断言的条件. $\square$

记 $R$-代数所成范畴为 $R$-Alg. 当 $R$ 是域时可以谈论代数的维数.

注记 7.1.4 一个重要的特例是当 $R=\mathbb{Z}$ 时，$R$-代数与环是一回事，或者说 $\text{Ring}\simeq\mathbb{Z}$-Alg；所以代数可视为环的推广。对此至少有两种解释。

(i) 交换群和 $\mathbb{Z}$-模是一回事, 或者说范畴 $Ab$ 与 $\mathbb{Z}$-$Mod$ 等价 (实为同构).

(ii) 对任何环 $A$ 存在唯一的同态 $\mathbb{Z}\to A$ (5.2), 其像落在子环 $Z_{A}$ 中, 或者说 $\mathbb{Z}$ 是环范畴 Ring 的始对象.

代数的初步例子包括:

◇任意除环 $D$ 皆是其素子域上的代数.

◇ 交换环 $R$ 上幺半群环 (见 §5.6) 是 $R$-代数; 作为特例, 群环与熟知的多项式环当然也是代数.

◇交换环 $R$ 上的 $n\times n$-矩阵环 $M_{n}(R)$ 是 $R$-代数.

例 7.1.5 从可分无穷维 Hilbert 空间 $\mathcal{H}$ 映到自身的有界算子构成 $\mathbb{C}$-代数 $B(\mathcal{H})$，紧算子所成子集记作 $K(\mathcal{H})$。由基本的算子理论（如 [53, §4.1]）可知 $K(\mathcal{H})$ 是 $B(\mathcal{H})$ 的双边真理想。商 $B(\mathcal{H})/K(\mathcal{H})$ 被称为 Calkin 代数，它在算子理论和指标理论中是自然的对象；考虑 $B(\mathcal{H})/K(\mathcal{H})$ 相当于考虑有界算子在紧算子微扰下的类。此类代数还带有一些源于分析的额外结构（所谓 $C^{*}$-代数），这是代数学与分析学交融的例证之一。

视 $R$ 为 $R$-模. 对于任意 $R$-模 $M$, (i) 指定 $M$ 中的元素 $m$ 相当于指定模同态 $\eta:R\to M$, 两者间的关系是 $\eta(1)=m$; (ii) 指定 $(R,R)$-双模的平衡积 $m:M\times M\to M$ 相当于指定 $R$-模的同态 $\mu:M\underset{R}{\otimes}M\to M$ 使得 $\mu(x\otimes y)=m(x,y)$. 这是注记 6.5.10 中张量积的泛性质的直接转译. 由于 $R$ 交换, 张量积理论在此较 §6.5 的情形大大简化了.

现在我们可以将定义 7.1.1 改写为以下的图表形式, 彼此之间的过渡应是容易的, 请读者试着验证. 我们将 $R$-模的张量积函子 $-\otimes-$ 简写作 $-\otimes-$.

定义 7.1.6 交换环 $R$-上的代数是以下结构

<!-- page 268 -->

◇ 一个 $R$-模 $A$,

◇ 乘法态射 $\mu:A\otimes A\to A$,

◇幺元或称单位态射 $\eta:R\to A$,

使得以下各图表皆交换:

(i) 乘法结合律

![](../images/5bc223f7b858506455840e7f.png)

其中的自然同构（“结合约束”）$A\otimes(A\otimes A)\simeq(A\otimes A)\otimes A$ 来自命题 6.5.12;

(ii) 左/右幺元律

![](../images/b05ddd64235cb09cf7ec3f94.png)

其中的自然同构 $R\otimes A\simeq A$ 和 $A\otimes R\simeq A$ 来自命题 6.5.13.

从代数 $(A_{1},\mu_{1},\eta_{1})$ 到 $(A_{2},\mu_{2},\eta_{2})$ 的同态 $\phi:A_{1}\to A_{2}$ 是使得下列各图交换的模同态:

![](../images/af987d84bc8920ad23f75ad1.png)

子代数, 左右理想等可以依法用图表和子模定义. 这种定义方法的特色在于: 一旦将 $R$-模范畴, 张量积函子 $-\otimes-$ 和扮演 “幺元” 角色的对象 $R$ 视为给定了的, $R$-代数的定义可以完全由箭头及其合成来表述. 当 $A$ 取为零模时就得到零代数.

例 7.1.7 回忆注记 6.6.4: R-模之间的 Hom-集有自然的 R-模结构, 同态合成是 R-双线性型, 因而任意 R-模 M 的自同态构成一个 R-代数 $\mathrm{End}_{R}(M)$.

例 7.1.8 在上个例子中取自由模 $M=R^{\oplus n}$. 其自同态代数无非是 $R$ 上的矩阵代数 $M_{n}(R)$. 熟知的矩阵理论告诉我们 $M_{n}(R)$ 是秩 $n^{2}$ 的自由 $R$-模, 具有一组基

$$
E_{ij}:=(a_{kl})_{1\leq k,l\leq n},\quad a_{kl}=\begin{cases}1,&(k,l)=(i,j)\\0&(k,l)\neq(i,j)\end{cases}.
$$

<!-- page 269 -->

由于代数的乘法具双线性, $M_{n}(R)$ 的结构完全由基的乘法确定:

$$
\begin{array}{l}E_{ij}E_{kl}=\begin{cases}E_{il},&j=k,\\0,&j\neq k\end{cases}\qquad(7.1)\\=\delta_{j,k}E_{il};\end{array}
$$

这里 $\delta_{j,k}$ 是 Kronecker 的 $\delta$ 记号: 当 $j=k$ 时 $\delta_{j,k}=1$, 否则为零.

一般说来, 如果代数 $A$ 作为 $R$-模带有一组基 $(e_{i})_{i\in I}$ (当 $R$ 为域时总是有基), 那么 $A$ 的结构完全由基的乘法

$$
e_{i}e_{j}=\sum_{k\in I}a_{i,j}^{k}e_{k},\quad i,j\in I
$$

所确定, 资料 $(a_{i,j}^{k}\in R)_{i,j,k\in I}$ 称为 $A$ 对这组基的结构常数.

进一步, 我们还可以考虑任意 $R$-代数 $A$ 上的 $n\times n$-矩阵环 $M_{n}(A)$, 借助 $a\mapsto\left(\begin{array}{c}a\\\cdot\cdot\cdot\\a\end{array}\right)$ 将 $A$ 嵌入为 $M_{n}(A)$ 的子环, 从标准的矩阵操作遂可导出 $Z_{A}=Z_{M_n(A)}$; 特别地, $M_{n}(A)$ 也是 $R$-代数. 仍定义矩阵 $E_{ij}$ 如上, 则 $M_{n}$ 是自由左 $A$-模:

$$
M_{n}(A)=\bigoplus_{1\leq i,j\leq n}AE_{ij},
$$

而 $M_{n}(A)$ 的 $R$-代数结构完全由上述分解, $A$ 的 $R$-代数结构, 等式 (7.1) 连同 $aE_{ij}=E_{ij}a$ 所确定, 其中 $a\in A$ 而 $1\leq i,j\leq n$.

根据命题 6.3.6，环 $M_{n}(A)$ 也可以理解为 $\text{End}((A_{A})^{\oplus n})$，其中 $A_{A}$ 表示 A 视为右 A-模，而 $\text{End}=\text{End}_{\text{Mod}-A}$。这就为 $M_{n}(A)$ 给出了一个内禀的，不依赖基底选取的诠释：它是一个秩 n 自由右 A-模的自同态环。由于 $R\hookrightarrow Z_{A}$ 在右 A-模上的纯量乘法给出自同态，如此 $M_{n}(A)$ 的 R-代数结构亦属自明。形如 $M_{n}(A)$ 的代数或其子代数是非交换环论不竭的思想源头，一如学习线性代数时一般，内禀观点与矩阵观点必须一并掌握。

# 7.2 整性, 有限性和 Frobenius 定理

设 $A$ 为交换环 $R$ 上的代数; 本节一律假设 $A\neq\{0\}$. 对于任意 $x\in A$, 定义 $R[x]$ 为包含 $x$ 的最小子代数, 也说是 $x$ 生成的子代数. 单变元多项式的取值 (5.12) 给出满

<!-- page 270 -->

同态

$$
\text{ev}_{x}:R[X]\longrightarrow R[x]\subset A
$$

$$
\left(f(X)=\sum_{k}a_{k}X^{k}\right)\longmapsto f(x)=\sum_{k}a_{k}x^{k}
$$

符号 $R[x]$ 的意义因而是直观的. 更一般地说, 对任意 $x,y,\ldots\in A$ 皆可考虑它们生成的子代数 $R[x,y,\ldots]$, 不过一般只考虑它们两两交换的情形, 此时多项式的取值依然给出满同态

$$
\text{ev}_{(x,y,\ldots)}:R[X,Y,\ldots]\twoheadrightarrow R[x,y,\ldots].
$$

于是 $R[x,y,\ldots]$ 总是交换的.

定义 7.2.1 (整性) 若对 $x\in A$ 存在 $n\geq1$ 与 $a_{0},\ldots,a_{n-1}\in R$ 使得

$$
x^{n}+a_{n-1}x^{n-1}+\cdots+a_{0}=0\tag{7.2}
$$

则称 $x$ 在 $R$ 上是整的.

譬如当 $R=\mathbb{Z}$, $A\subset\mathbb{C}$ 时, $x\in A$ 整当且仅当它是整系数首一多项式的根, 亦即 $x$ 是代数整数.

任意环 $S$ 上的一个左模 $N$ 称为是忠实的, 如果 $\operatorname{ann}(M)=\{0\}$; 换言之 $s\in S$ 满足于 $sN=\{0\}$ 当且仅当 $s=0$. 右模亦同. 代数 $A$ 透过左乘成为忠实 $R[x]$-模, 事实上 $A$ 的任何包含 1 的子模皆是忠实的.

定理 7.2.2 对任意 $x\in A$, 以下陈述等价:

(i) $x$ 在 $R$ 上为整;

(ii) $R[x]$ 是有限生成 $R$-模;

(iii) $x$ 包含于 $A$ 的一个忠实 $R[x]$-子模 $M$，其中 $M$ 作为 $R$-模有限生成.

作为 (iii) 的特例, 当 $A$ 是有限生成 $R$-模时每个 $x\in A$ 皆整.

论证将用到任意交换环上的行列式及伴随矩阵理论．读者对域上的情形理应是熟悉的，例如 [51, 命题 4.11]；一般情形可以类似地论证, 我们会在定理 7.8.2 详述.

证明 (i) $\Longrightarrow$ (ii). 设 $x$ 在 $R$ 上整, 由 (7.2) 可将任何以 $R$ 为系数的 $x$ 的多项式逐步改写成次数 $<n$ 的形式, 故 $R[x]=\sum_{k=0}^{n-1}Rx^{k}$ 有限生成.

(ii) $\Longrightarrow$ (iii) 属显然.

(iii) $\implies$(i). 设 $x\in M=\sum_{k=1}^{m}Rb_{k}$. 从 $xM\subset M$ 可知存在矩阵 $T=$

<!-- page 271 -->

$(t_{ij})_{1\leq i,j\leq m}\in M_{m}(R)$ 使得

$$
xb_{i}=\sum_{j=1}^{m}t_{ij}b_{j},\quad i=1,\ldots,m
$$

亦即矩阵等式

$$
(x\cdot1_{m\times m}-T)\begin{pmatrix}b_{1}\\\vdots\\b_{m}\end{pmatrix}=\begin{pmatrix}0\\\vdots\\0\end{pmatrix}.\tag{7.3}
$$

暂且引入形式变元 $X$，置 $S(X):=X\cdot1_{m\times m}-T\in M_{m}(R[X])$，记其伴随矩阵为 $S^{\vee}(X)$，则 $S^{\vee}(X)S(X)=P(X)\cdot1_{m\times m}$，在此 $P(X):=\det(X\cdot1_{m\times m}-T)\in R[X]$ 是 $T$ 的特征多项式，它当然是 $m$ 次首一的。将 (7.3) 两边同时左乘以 $S^{\vee}(x)=\operatorname{ev}_{x}(S^{\vee}(X))$，由 $M_{m}(R[x])$ 中的等式 $S^{\vee}(x)S(x)=P(x)\cdot1_{m\times m}$ 遂得

$$
P(x)b_{i}=0,\quad i=1,\ldots,m.
$$

故 $P(x)M=0$, 忠实性条件遂蕴涵整性 $P(x)=0$.

推论 7.2.3 设 $\{x_{i}\}_{i\in I}$ 是 $A$ 中一族对乘法两两交换的整元, 则它们生成的子代数 $R[\{x_{i}\}_{i\in I}]$ 中每个元素皆整. 作为推论, 若 $x,y\in A$ 是相交换的整元而 $r,s\in R$, 那么 $rx+sy$ 和 $xy$ 皆整.

证明 由于 $R[\{x_{i}\}_{i\in I}]$ 中的每个给定元素可以由有限多个 $x_{i}$ 表达，仅须考虑有限个元素 $x_{1},\ldots,x_{n}$ 的情形即可。考虑交换 R-代数 $R_{m}:=R[x_{1},\ldots,x_{m}]\subset A,R_{0}:=R$，则对每个 $0\leq m<n$:

◇ $R_{m}\subset R_{m+1}=R_{m}[x_{m+1}]$,

◇ $x_{m+1}$ 既在 $R$ 上整, 自然也在 $R_{m}$ 上整, 故定理 7.2.2 之 (ii) 说明 $R_{m+1}$ 是有限生成 $R_{m}$-模.

于是可以递归地推出 $R_{n}$ 是有限生成 $R$-模. 定理 7.2.2 之 (iii) 蕴涵 $R_{n}$ 中的元素皆整 (取 $M=R_{n}$). 证毕.

注记 7.2.4 给定整元 $x$, $y$ 及其满足的多项式方程 (7.2)，以上证明仅是抽象地指出 $x+y$ 和 $xy$ 为整。如欲具体构造以 $x+y$ 或 $xy$ 为根的首一项式，经典的办法是使用结式。

实际应用中 $R$ 为域的情形占了相当比重. 因此以下取定一个域 $\mathbb{k}$, 并且令 $A$ 为 $\mathbb{k}$-代数. 此时 $\mathbb{k}[X]$ 是主理想环 (例 5.7.7). 因为域的真理想只有 $\{0\}$, 同态 $\mathbb{k}\to Z_{A}$ 必为单射, $\mathbb{k}$ 可以视同 $A$ 的子环.

<!-- page 272 -->

定义 7.2.5 对 $\mathbb{k}$-代数 $A$ 中元素 $x$, 考察取值同态 $\mathrm{ev}_{x}:\mathbb{k}[X]\to A$, 其核 $\mathrm{ker}(\mathrm{ev}_{x})$ 可以表作主理想 $(P_{x})$.

◇ 若 $P_{x}=0$，则 $x$ 不是任何非零多项式在 $A$ 中的根，我们说 $x$ 在 $\Bbbk$ 上是超越的；

若 $P_{x}\neq0$，则称 $x$ 在 $\mathbb{k}$ 上是代数的；将 $P_{x}$ 除以其最高次项系数，可取 $P_{x}$ 为首一多项式以确保唯一性。由于 $P_{x}$ 是 $\ker(\mathrm{ev}_{x})$ 中最低次的首一多项式，可以合理地称之为 $x$ 的极小多项式。

以上讨论也说明在域 $\mathbb{k}$ 上整性等价于代数性. 多项式 $P_{x}$ 可谓内在地刻画了子代数 $\mathbb{k}[x]\simeq\mathbb{k}[X]/(P_{x})$ 的结构.

引理 7.2.6 设 $A$ 为 $\mathbb{k}$-代数, 对于 $A$ 中的代数元 $x$

$x$ 左可逆 $\Longleftrightarrow x$ 在 $\mathbb{k}[x]$ 中可逆 $\Longleftrightarrow x$ 右可逆.

证明 显然 $x\in\mathbb{k}[x]^{\times}$ 蕴涵 $x$ 在 $A$ 中左右皆可逆. 反过来说, 表极小多项式为 $P_{x}(X)=X^{n}+\cdots+a_{1}X+a_{0}$. 若 $x$ 左可逆或右可逆, 则必有 $a_{0}\neq0$, 否则

$$
x(x^{n-1}+\cdots+a_{1})=(x^{n-1}+\cdots+a_{1})x=0\implies x^{n-1}+\cdots+a_{1}=0,
$$

从而 $x$ 将是一个次数更低的多项式的根. 于是从

$$
x(x^{n-1}+\cdots+a_{1})=-a_{0}\in\mathbb{k}^{\times}
$$

导出 $x\in\mathbb{k}[x]^{\times}$.

引理 7.2.7 若 $\mathbb{k}$-代数 $A$ 中没有零元之外的零因子, 则 $\mathbb{k}[x]$ 对任何代数元 $x\in A$ 都是域, 同时 $P_{x}$ 不可约而 $\dim_{\mathbb{k}}\mathbb{k}[x]=\deg P_{x}$.

证明 将 $A$ 的 $\mathbb{k}$-子代数 $\mathbb{k}[x]$ 表作 $\mathbb{k}[X]/(P_{x})$. 其中无非零的零因子故 $(P_{x})$ 必为 $\mathbb{k}[X]$ 的素理想. 因为 $\mathbb{k}[X]$ 是主理想环, 定理 5.7.5 蕴涵 $P_{x}$ 不可约且 $\mathbb{k}[X]/(P_{x})$ 为域. 作为 $\mathbb{k}$-向量空间, $\mathbb{k}[X]/(P_{x})$ 具有显然的基 $\{X^{i}:0\leq i<\deg P_{x}\}$, 故维数为 $\deg P_{x}$. $\square$ 孔

在有限维 $\mathbb{k}$-代数 $A$ 中, 每个元素 $x$ 都是代数的. 如取定 $A$ 的一组基 $a_{1},\ldots,a_{n}$, 则有 $\mathbb{k}$-代数的嵌入

$$
m:A\longrightarrow\text{End}_{\Bbbk}(A)\simeq M_{n}(\Bbbk)
$$

$$
a\mapsto[m_{a}:x\mapsto ax].
$$

因此 $A$ 能具体实现在矩阵代数中, 部分性质能借此约到矩阵情形, 譬如 $xy=1\iff yx=1$. 然而这种情况并不多见.

最早吸引数学家注意的是 $\mathbb{k}=\mathbb{R}$ 上的有限维代数，$\mathbb{R}$，$\mathbb{C}$，$M_{n}(\mathbb{R})$，和例 5.2.7 的四元数代数 $\mathbb{H}$ 是经典的例子。其中实数域 $\mathbb{R}$ 和复数域 $\mathbb{C}$ 是熟悉的，矩阵代数 $M_{n}(\mathbb{R})$ 既不交换也不可除，而 $\mathbb{H}$ 的性质则引人瞩目：它是 4 维非交换可除代数，这是先贤们在寻

<!-- page 273 -->

求复数域推广的征途上获得的首个非凡成果. 自然的问题是: 在同构意义下, 是否还有其它的有限维可除 $\mathbb{R}$-代数? 答案是否定的.

引理 7.2.8 设环 $A$ 没有零元之外的零因子, 而 $x\in A$.

(i) 若 $A$ 是 $\mathbb{C}$-代数而 $x$ 在 $\mathbb{C}$ 上为代数元, 则 $\mathbb{C}[x]=\mathbb{C}$;

(ii) 若 $A$ 是 $\mathbb{R}$-代数而 $x$ 在 $\mathbb{R}$ 上为代数元, 则 $\mathbb{R}[x]=\mathbb{R}$ 或 $\mathbb{R}[x]\simeq\mathbb{C}$.

特别地，若 $\mathbb{C}$-代数 $A$ 的元素都是代数元，则 $A=\mathbb{C}$.

证明 考虑 $x$ 在 $\mathbb{R}$ 或 $\mathbb{C}$ 上的极小多项式 $P_{x}$，由引理 7.2.7 知 $P_{x}$ 不可约。在 $\mathbb{C}$-代数的情形，代数基本定理断言不可约复多项式只能是一次的，故 $\mathbb{C}[x]=\mathbb{C}$。在 $\mathbb{R}$-代数的情形，若 $\deg P_{x}=1$ 则 $x\in\mathbb{R}$ 而 $\mathbb{R}[x]=\mathbb{R}$。否则 $P_{x}$ 是无实根的二次多项式 $X^{2}-2bX+c$：这也是代数基本定理的推论。以下证明 $\mathbb{R}[X]/(P_{x})\simeq\mathbb{C}$。作配方

$$
P_{x}(X)=(X-b)^{2}-b^{2}+c=(c-b^{2})(Y^{2}+1),\quad Y:=\frac{X-b}{\sqrt{c-b^{2}}}.
$$

任何 $f(X)\in\mathbb{R}[X]$ 都能改写成变元 $Y$ 的多项式, 记作 $\tilde{f}(Y)\in\mathbb{R}[Y]$. 所求同构表作

$$
\mathbb{R}[X]/(P_{x})\xrightarrow{\sim}\mathbb{R}[Y]/(Y^{2}+1)=\mathbb{R}\oplus\mathbb{R}Y\xrightarrow{\sim}\mathbb{C}
$$

$$
f(X)\bmod(P_{x})\longmapsto\tilde{f}(Y)\bmod(Y^{2}+1)\longmapsto\tilde{f}(i)
$$

$$
r+sY\bmod(Y^{2}+1)\longmapsto r+si
$$

其中 $i\in\mathbb{C}$ 是 $-1$ 的平方根. 读者不妨参酌例 8.2.2.

定理 7.2.9 (F. G. Frobenius, 1877) 设 $D$ 是可除 $\mathbb{R}$-代数, 并且其中每个元素都是代数元, 则 $D$ 同构于 $\mathbb{R},\mathbb{C}$ 或 $\mathbb{H}$.

留意到有限维代数中的元素都是代数元. 以下证明取自 [26, (13.12)], 它同时阐明 H 中乘法定义其实是自然而然的.

证明 (R. Palais) 以下不妨设 $\dim_{\mathbb{R}}(D)\geq2$ (否则 $D=\mathbb{R}$). 引理 7.2.8 说明对任意 $x\in D\setminus\mathbb{R}\Longrightarrow\mathbb{R}[x]\simeq\mathbb{C}$, 因而在 $D$ 中至少能嵌入一份 $\mathbb{C}$. 以下固定一份嵌入 $\mathbb{C}\hookrightarrow D$ 并以左乘赋予 $D$ 相应的 $\mathbb{C}$-向量空间结构, 以 $i$ 表虚数单位 $\sqrt{-1}$. 定义

$$
D^{\pm}:=\{x\in D:xi=\pm ix\}=\{x\in D:ixi^{-1}=\pm x\};
$$

注意到 $\text{Ad}(i):x\mapsto ixi^{-1}$ 既是环自同构也是 $\mathbb{C}$-线性映射, 而且 $\text{Ad}(i)^{2}=\text{id}_{D}$, 于是 $D$

<!-- page 274 -->

分解为 ±1-特征空间

$$
D=D^{+}\oplus D^{-}
$$

$$
x=x^{+}+x^{-},\quad x^{\pm}=\frac{x\pm\mathrm{Ad}(i)(x)}{2}.
$$

我们首先证明 $D^{+}=\mathbb{C}$. 从定义可验证 $D^{+}\supset\mathbb{C}$ 且 $D^{+}$ 为 $\mathbb{C}$-代数, 其元素既然在 $\mathbb{R}$ 上为代数元, 在 $\mathbb{C}$ 上亦复如是, 引理 7.2.8 蕴涵 $D^{+}=\mathbb{C}$.

若 $D^{-}=\{0\}$ 则 $D=\mathbb{C}$, 否则取 $j\in D^{-}\smallsetminus\{0\}$; 右乘映射 $t\mapsto tj$ 给出 $\mathbb{C}$-线性单同态 $D^{-}\to D^{+}$, 于是 $1\leq\dim_{\mathbb{C}}D^{-}\leq\dim_{\mathbb{C}}D^{+}=1$, 从而

$$
D^{-}=D^{+}j,
$$

$$
D=\mathbb{R}\oplus\mathbb{R}i\oplus\mathbb{R}j\oplus\mathbb{R}ij.
$$

因为 $j$ 在 $\mathbb{R}$ 上的极小多项式为二次不可约, $j^{2}\in\mathbb{R}\oplus\mathbb{R}j$ 而 $j^{2}\notin\mathbb{R}_{>0}$; 另一方面 $j^{2}\in D^{+}\implies j^{2}\in\mathbb{C}=\mathbb{R}\oplus\mathbb{R}i$. 于是 $j^{2}\in\mathbb{R}_{<0}$. 以 $\mathbb{R}^{\times}$ 适当地拉伸 $j$ 后, 不妨假设 $j^{2}=-1$. 于是 $D$ 的乘法完全由

$$
i^{2}=j^{2}=-1,\quad ji=-ij.
$$

所确定. 比较例 5.2.7 可知 $D\simeq\mathbb{H}$.

若进一步放宽代数的乘法结合律, 则 $\mathbb{H}$ 还能嵌入称为八元数代数的结构 $\mathbb{O}$. 从 $\mathbb{R}$ 出发, 逐步造出 $\mathbb{C}$, $\mathbb{H}$, $\mathbb{O}$ 的一种手法是 Cayley–Dickson 过程或称 “加倍”, 习题将有深入阐述.

有限维可除代数在更一般的域如 $\mathbb{Q}$ 上的理论远为复杂, 与代数数论和几何学中的若干问题有着千丝万缕的联系. 以后我们还会回到这个课题.

# 7.3 代数的张量积

给定 $R$-代数 $A,B$, 本节将说明如何赋予 $A\otimes B$ 一个标准的 $R$-代数结构 (然非唯一选择). 与模论不同之处在于这里可以考虑无穷多个代数的张量积 (定义-定理 7.3.8).

定义 7.3.1 设 $A,B$ 为 $R$-代数, 各自的乘法等映射记作 $\mu_{A},\mu_{B}$ 等等. 定义两者的张量积为 $A\otimes B$ 配上乘法

$$
\mu_{A\otimes B}:(A\otimes B)\otimes(A\otimes B)\to(A\otimes(B\otimes A))\otimes B\to(A\otimes(A\otimes B))\otimes B
$$

$$
\to(A\otimes A)\otimes(B\otimes B)\xrightarrow{\mu_{A}\otimes\mu_{B}}A\otimes B
$$

<!-- page 275 -->

其中无名的同构照例是 $R$-模对 $\otimes$ 的结合约束与交换约束, 以及幺元

$$
\eta_{A\otimes B}:R\mathop{\to}\limits^{\sim}R\otimes R\xrightarrow{\eta_{A}\otimes\eta_{B}}A\otimes B,
$$

无名同构来自命题 6.5.13, 或者具体说是 $r\mapsto r\otimes1=1\otimes r$. 如具体用一族生成元描述 $A\otimes B$ 中的运算, 即为

$$
(a\otimes b)\cdot(a'\otimes b')=aa'\otimes bb',
$$

$$
1_{A\otimes B}=1_{A}\otimes1_{B}.
$$

代数性质的验证繁而不难，此处略去.

引理 7.3.2 承上, 交换约束 $c(A,B)$ 给出 $R$-代数的自然同构 $A\otimes B\overset{\sim}{\to}B\otimes A$.

证明 既可以用图表和各种约束满足的性质 (见 §3.3) 验证 $c(A,B)$ 是代数的同构, 亦可直接从元素层面观察如下

$$
(a\otimes b)\cdot(a'\otimes b')=aa'\otimes bb'\xrightarrow{c(A,B)}bb'\otimes aa'=c(A,B)(a\otimes b)\cdot c(A,B)(a'\otimes b'),
$$

$$
c(A,B)(1_{A\otimes B})=c(A,B)(1_{A}\otimes1_{B})=1_{B}\otimes1_{A}=1_{B\otimes A}.
$$

另外注意到 $A\times B\to A\otimes B$ 限制到 $A\times1_{B}$ 和 $1_{A}\times B$ 上, 就给出自然的模同态 $\iota_{A}:A\to A\otimes B$ 和 $\iota_{B}:B\to A\otimes B$. 其像可以写作 $A\otimes1$ 和 $1\otimes B$, 它们生成 $A\otimes B$. 下述结果支持了这个记法的合理性.

引理 7.3.3 当 $R$ 是域时, $\iota_{A}$ 和 $\iota_{B}$ 是嵌入.

证明 分别取 $A,B$ 在 $R$ 上的基 $J_{A},J_{B}$. 命题 6.5.11 给出 $R$-向量空间的自然同构 $A\otimes_{R}B\simeq\bigoplus_{\substack{a\in J_A\\b\in J_B}}Ra\otimes_{R}Rb$. 无妨假设 $1_{A}\in J_{A},1_{B}\in J_{B}$, 于是得知 $\iota_{A},\iota_{B}$ 分别将 $A,B$ 嵌入为直和项. $\square$

借此, 我们得到 $A\otimes B$ 的泛性质刻画.

命题 7.3.4 承上, $\iota_{A}$ 和 $\iota_{B}$ 是代数的同态, 它们的像在 $A\otimes B$ 中对乘法彼此交换. 资料 $(A\otimes B,\iota_{A},\iota_{B})$ 满足以下泛性质: 对于每一组资料 $(C,f_{A},f_{B})$, 其中 $C$ 是 $R$-代数而 $f_{A}:A\to C$ 和 $f_{B}:B\to C$ 的像相交换, 存在唯一的代数同态 $\phi:A\otimes B\to C$ 使下图交换

![](../images/1e3992f978abe144809d219c.png)

在至多差一个唯一同构的意义下,上述性质唯一地刻画了 $A\otimes B$.

<!-- page 276 -->

证明 容易看出 $\iota_{A}$ 和 $\iota_{B}$ 是代数的同态; 由 $(a\otimes1)(1\otimes b)=a\otimes b=(1\otimes b)(a\otimes1)$ 可知 $A\otimes1$ 和 $1\otimes B$ 相交换. 今给定资料 $(C,f_{A},f_{B})$, 断言中的交换图表说明合成映射 $A\times B\to A\otimes B\xrightarrow{\phi}C$ 必为 $(a,b)\mapsto f_{A}(a)f_{B}(b)$. 这样的映射是平衡积, 因而唯一地确定了 $\phi$. 至于 $\phi$ 的存在性, 平衡积 $(a,b)\mapsto f_{A}(a)f_{B}(b)$ 给出了 $\phi:A\otimes B\to C$, 而 $f_{A}$ 与 $f_{B}$ 的像相交换这点恰恰是令 $\phi$ 为代数同态所需的性质. $\square$

读者在确保纸张存量的前提下,不妨试着以图表重述这些性质与证明.

注记 7.3.5 现在我们可以解释如何将双模纳入左模或右模的框架, 为此仅需使用 $\mathbb{Z}$-代数的张量积. 令 $S,T$ 为环, 亦即 $\mathbb{Z}$-代数, 则有范畴间的同构

$$
\left(S\underset{\mathbb{Z}}{\otimes}T^{\text{op}}\right)\text{-}\mathsf{Mod}\simeq(S,T)\text{-}\mathsf{Mod}\simeq\mathsf{Mod}\text{-}\left(S^{\text{op}}\underset{\mathbb{Z}}{\otimes}T\right).
$$

这是因为赋交换群 $(M,+)$ 以 $(S,T)$-双模结构相当于指定像相交换的环同态 $S\to\text{End}(M)$ 和 $T^{\text{op}}\to\text{End}(M)$ (比照注记 6.1.2)，这也就等于指定环同态 $S\underset{\mathbb{Z}}{\otimes}T^{\text{op}}\to\text{End}(M)$ 或者 $\left(S^{\text{op}}\underset{\mathbb{Z}}{\otimes}T\right)^{\text{op}}\to\text{End}(M)$.

注记 7.3.6 非零 $R$-代数的张量积可以是零代数. 例如取 $a,b\in\mathbb{Z}_{>1}$ 互素, 则存在整数 $u,v$ 使得 $1=ua+vb$, 因而 $\mathbb{Z}/a\mathbb{Z}\underset{\mathbb{Z}}{\otimes}\mathbb{Z}/b\mathbb{Z}=0$. 然而当 $A,B$ 都是非零自由 $R$-模时, 推论 6.5.16 确保 $A\underset{R}{\otimes}B$ 自由且秩为 $A,B$ 的秩之和, 因而非零. 当 $R$ 是域时, 以上假设总是成立. 这套论证可以直接推广到稍后要讨论的无穷张量积 (定义-定理 7.3.8).

例 7.3.7 回到非交换代数基本范例：矩阵代数．以下置 $\otimes:=\otimes_{R}$．我们证明对任意 $R$-代数 $A,B$ 皆有同构

$$
M_{n}(A)\otimes B\to M_{n}(A\otimes B)\tag{7.4}
$$

$$
M_{n}(R)\otimes M_{m}(R)\to M_{nm}(R).\tag{7.5}
$$

两者并用可得

$$
M_{n}(A)\otimes M_{n}(B)\simeq A\otimes M_{n}(R)\otimes M_{m}(R)\otimes\simeq M_{nm}(A\otimes B).\tag{7.6}
$$

先处理 (7.4), 此映射无非是 $(a_{ij})_{i,j}\otimes b\mapsto(a_{ij}\otimes b)_{i,j}$. 命题 6.5.11, 例 7.1.8 及其后的讨论表明 $M_{n}(A)\otimes B$ 是自由左 $A\otimes B$-模

$$
M_{n}(A)\otimes B=\bigoplus_{i,j}(A\otimes B)(E_{ij}\otimes1),
$$

同时 $M_{n}(A\otimes B)$ 也是自由的: $M_{n}(A\otimes B)=\bigoplus_{i,j}(A\otimes B)E_{ij}$. 对于任意 $i,j$, 将

<!-- page 277 -->

$(a\otimes b)E_{ij}$ 映至 $(a\otimes b)(E_{ij}\otimes1)$, 此双射显然保持乘法结构, 由此可知 (7.4) 确为同构.

接着解释 (7.5). 首先抽象地令 $V$, $W$ 分别是与秩 $n$ 和 $m$ 的自由 $R$-模, 那么命题 6.5.11 蕴涵 $V\otimes W$ 是秩 $nm$ 自由 $R$-模, 张量积的函子性给出 $R$-代数的同态 $\operatorname{End}(V)\otimes\operatorname{End}(W)\to\operatorname{End}(V\otimes W)$.

取定基以假设 $V=R^{\oplus n}$, $W=R^{\oplus m}$, 于是 $\mathrm{End}(V)\otimes\mathrm{End}(W)$ 等同于自由 $R$-模:

$$
M_{n}(R)\otimes M_{m}(R)=\bigoplus_{\substack{1\leq i,j\leq n\\1\leq r,s\leq m}}RE_{ij}\otimes E_{rs}
$$

作为 $R$-代数, 其乘法由 $(E_{ij}\otimes E_{rs})\cdot(E_{kl}\otimes E_{tu})=\delta_{j,k}\delta_{s,t}E_{il}\otimes E_{ru}$ 完全确定. 选定双射

$$
f:\{1,\ldots,n\}\times\{1,\ldots,m\}\xrightarrow{1:1}\{1,\ldots,nm\}
$$

则可等同 $V\otimes W$ 与 $R^{\oplus nm}$, 易见图表

$$
\begin{array}{ccc}\operatorname{End}(V)\otimes\operatorname{End}(W)&\longrightarrow&\operatorname{End}(V\otimes W)\\\simeq\downarrow&&\downarrow\simeq\\M_{n}(R)\otimes M_{m}(R)&\longrightarrow&M_{nm}(R)\\\cup&&\cup\\E_{ij}\otimes E_{rs}&\longmapsto&E_{f(i,r),f(j,s)}\end{array}
$$

交换，而第二行显为同构。这就构造了所求的 $(7.5)$.

言归正传. 代数间张量积的定义与泛性质在多元情形 $\bigotimes_{i\in I}A_{i}$ 有直截了当的推广, 其中 $I$ 为有限集. 这般构造具有明了的函子性, 例如对同态族 $f_{i}:A_{i}\to A'_{i}$ 存在自然的 $\bigotimes_{i\in I}f_{i}:\bigotimes_{i\in I}A_{i}\to\bigotimes_{i\in I}A'_{i}$, 使得图表

$$
\begin{array}{ccc}A_{j}&\xrightarrow{f_{j}}&A'_{j}\\\downarrow&&\downarrow\\\bigotimes_{i}A_{i}&\xrightarrow[\bigotimes_{i}f_{i}]&\bigotimes_{i}A'_{i}\end{array}
$$

对所有 $j\in I$ 交换, 如此等等.

命题 7.3.4 所述的泛性质能推广到任意一族 $(f_{i}:A_{i}\to C)_{i\in I}$，这里 $I$ 可以是无穷集。为了给出相应的泛对象，亦即无穷张量积，先作如是观察：若 $J\subset I$ 是两个有限集，仿照之前 $\iota_{A}$ 的构造可得到 $f_{JI}:\bigotimes_{i\in J}A_{i}\to\bigotimes_{i\in I}A_{i}$，而且 $K\subset J\subset I\implies f_{JI}f_{KJ}=f_{KI}$。现在令 $I$ 为任意集合并给定一族 $R$-代数 $(A_{i})_{i\in I}$；注意到 $I$ 的所有子集相对于 $\subset$ 构成 §4.10 定义的滤过偏序集。环对滤过偏序的 $\varinjlim$ 已经在命题 5.5.9 中构造了，这可以毫无困难地推广到 $R$-代数的范畴。

<!-- page 278 -->

定义-定理 7.3.8 对于任意的 $R$-代数族 $(A_{i})_{i\in I}$, 定义

$$
\bigotimes_{i\in I}A_{i}:=\varinjlim_{\substack{J\subset I\\\text{有限子集}}}\bigotimes_{i\in J}A_{i}
$$

其中对于 $K\subset J$, 构造极限所用的态射是 $f_{KJ}:\bigotimes_{i\in K}A_{i}\to\bigotimes_{i\in J}A_{i}$. 它带有一族同态 $\iota_{j}:A_{j}\to\bigotimes_{i\in I}A_{i}$. 资料 $(\bigotimes_{i\in I}A_{i},(\iota_{i})_{i\in I})$ 满足类似于命题 7.3.4 的泛性质.

证明 (勾勒) 容易验证 $\iota_{i,J}:A_{i}\to\bigotimes_{i\in J}A_{i}$ 与同态族 $f_{KJ}$ 相容: $i\in K\subset J\implies f_{KJ}\circ\iota_{i,K}=\iota_{i,J}$, 因而我们得到 $\iota_{i}:A_{i}\to\bigotimes_{i\in I}A_{i}$, 验证它们是代数同态只是例行公事. 泛性质的验证一样是化约到有限张量积的情形: 对于资料 $(C,(f_{i}:A_{i}\to C)_{i\in I})$, 所求的 $\phi:\bigotimes_{i}A_{i}\to C$ 能且仅能是 $\phi_{J}:\bigotimes_{i\in J}A_{i}\to C$ 的 $\varinjlim_{J}$.

推论 7.3.9 张量积给出交换 $R$-代数范畴 $R$-CAlg 中的余积. 范畴 $R$-CAlg 是余完备的. 证明 容易证明交换 $R$-代数的张量积仍然交换, 留作习题. 在命题 7.3.4 (或其无穷版本) 所述的张量积泛性质中, 若只计入交换的 $R$-代数 $C$, 得到的无非是余积的泛性质. 另一方面, $R$-CAlg 中任一对态射 $f,g:A\to B$ 总有余等化子 $\operatorname{coker}(f,g)$, 它是 $B$ 对 $\{a\in A:f(a)-g(a)\}$ 所生成理想的商 (容许为零代数). 从定理 2.8.3 立刻导出一般 $\varinjlim$ 的存在性. $\square$

最后, 我们用张量积来构作代数的基变换. 请先回忆 §6.6 中的简单构造: 取定交换环的同态 $\phi:R\to S$, 视 $S$ 为 $R$-模. 对于任意 $R$-代数 $A$, 张量积 $A\underset{R}{\otimes}S$ 自然地具有 $S$-代数结构: 按命题 7.1.3 的观点, 这是因为 $\iota_{S}:S\to A\underset{R}{\otimes}S$ 的像落在 $A\underset{R}{\otimes}S$ 的中心里.

反向观之, 将一个 $S$-代数 $B$ 的纯量乘法透过 $\phi$ 拉回, 就得到一个 $R$-代数. 如只看模结构, 则这两套操作正是推论 6.6.8 的函子 $R$-Mod $\xleftrightarrow[\mathcal{F}_{R\to S}]{P_{R\to S}}S$-Mod . 计入乘法, 则以上讨论给出一对函子 $R$-Alg $\xleftrightarrow[\mathcal{F}_{R\to S}]{P_{R\to S}}S$-Alg .

命题 7.3.10 上述函子构成 $R$-代数和 $S$-代数范畴之间的伴随对 $(P_{R\to S},\mathcal{F}_{R\to S})$. 对于同态 $Q\to R\to S$, 存在同构 $P_{R\to S}\circ P_{Q\to R}\simeq P_{Q\to S}$ 和等式 $\mathcal{F}_{Q\to R}\circ\mathcal{F}_{R\to S}=\mathcal{F}_{Q\to S}$.
证明 设 $A,B$ 分别为 $R$-代数和 $S$-代数. 我们回顾 $(P_{R\to S},\mathcal{F}_{R\to S})$ 在模的层次的伴随同构 (6.2), 它映 $R$-模同态 $f:A\to B$ 至 $S$-模同态 $f':A\otimes_{R}S\to B,f'(a\otimes s)=f(a)s\in B$; 反过来, 将 $f'$ 与 $A\to A\otimes_{R}S$ 合成便回归 $f$. 欲证明这对函子在代数的层次相伴随, 仅须证明前述映射将代数同态映至代数同态, 而这是直截了当的.

至于伴随性与合成同态 $Q\to R\to S$ 的性质, 可仿照引理 6.6.9 的办法处理.

命题 7.3.11 函子 $P_{R\to S}$ 是幺半函子: 存在自然的 $S$-代数同构

$$
P_{R\to S}(A)\underset{S}{\otimes}P_{R\to S}(B)\overset{\sim}{\to}P_{R\to S}(A\underset{R}{\otimes}B).
$$

<!-- page 279 -->

证明 主要是应用

$$
(A\underset{R}{\otimes}S)\underset{S}{\otimes}(B\underset{R}{\otimes}S)\xrightarrow{\sim}(A\underset{R}{\otimes}B)\underset{R}{\otimes}S
$$

$$
(a\otimes s)\otimes(b\otimes t)\longmapsto(a\otimes b)\otimes st,
$$

$$
(a\otimes s)\otimes(b\otimes1)\longleftarrow(a\otimes b)\otimes s
$$

细节繁而不难, 留给读者.

环 $R$ 上的代数 $A$ 可以理解为一族以极大理想谱 $\text{MaxSpec}(R)$ 为参数空间, “代数地” 变化的域上代数: 对每个极大理想 $\mathfrak{m}$ 取域 $R/\mathfrak{m}$ 上相应的代数为基变换 $P_{R\to R/\mathfrak{m}}(A)=A\underset{R}{\otimes}R/\mathfrak{m}$, 又称 $A$ 的 $\bmod\mathfrak{m}$ 约化, 此术语从下述结果看是合理的.

引理 7.3.12 设 $A_{1},A_{2}$ 为 $R$-代数, $\mathfrak{a}_{i}\subset A_{i}$ 为理想, 则存在自然的同构

$$
(A_{1}/\mathfrak{a}_{1})\mathop{\otimes}_{R}(A_{2}/\mathfrak{a}_{2})\xrightarrow{\sim}A_{1}\mathop{\otimes}_{R}A_{2}/\left(\mathfrak{a}_{1}\mathop{\otimes}_{R}A_{2}+A_{1}\mathop{\otimes}_{R}\mathfrak{a}_{2}\right),
$$

为了符号清爽, 这里我们将 $\mathfrak{a}_{1}\otimes A_{2}$ 和 $A_{1}\otimes\mathfrak{a}_{2}$ 等同于它们在 $A_{1}\otimes A_{2}$ 中的像.

作为推论，对任意理想 $I\subset R$ 和 $R$-代数 $A$，有自然同构 $A\underset{R}{\otimes}(R/I)\overset{\sim}{\to}A/IA$.

证明 对于第一个断言，记 $\mathscr{A}:=A_{1}\otimes A_{2}/(\mathfrak{a}_{1}\otimes A_{2}+A_{1}\otimes\mathfrak{a}_{2})$，必须对自明的同态 $\iota_{i}:A_{i}/\mathfrak{a}_{i}\to\mathscr{A}$ $(i=1,2)$ 验证命题 7.3.4 里的泛性质；这是平凡的练习.

对于第二个断言，我们取 $A_{1}=A$，$\mathfrak{a}_{1}=\{0\}$，$A_{2}=R$，$\mathfrak{a}_{2}=I$，并利用同构 $A\otimes_{R}R\overset{\sim}{\to}A$，它映 $A\otimes I$ 的像为 $IA$. $\square$

# 7.4 分次代数

代数上的分次结构在应用中是自然而然的, 初步例证是多项式代数 $R[X]=\bigoplus_{n\geq0}RX^{n}$. 我们还会进一步研究分次代数间的张量积, 这是 §7.3 中构造的推广.

定义7.4.1 (分次模与分次代数) 令 $I$ 为交换幺半群, 以 $+$ 表二元运算, 0 表幺元.

◇交换环 $R$ 上的 $I$-分次模是配备直和分解 $M=\bigoplus_{i\in I}M_{i}$ 的模 $M$. 全体 $I$-分次模可作成幺半范畴 $(R\text{-}\text{Mod}_{I},\otimes)$: 从 $M$ 到 $N$ 的分次同态意谓满足 $\forall i\varphi(M_{i})\subset N_{i}$ 的同态, 张量积 $M\otimes N$ 上诱导自然的分次结构 (回忆命题 6.5.11 断言张量积保直和)

$$
(M\otimes N)_{k}=\bigoplus_{\substack{i,j\in I\\i+j=k}}M_{i}\otimes N_{j}.
$$

称 $x\in M_{i}\smallsetminus\{0\}$ 为 $M$ 中次数为 $i$ 的齐次元, 也记作 $\deg(x)=i$; 对 $0$ 不定义次

<!-- page 280 -->

数. 分次子模意谓 $M$ 中满足 $N=\bigoplus_{i}(N\cap M_{i})$ 的子模.

◇交换环 $R$ 上的 $I$-分次代数是配备直和分解 $A=\bigoplus_{i\in I}A_{i}$ 的 $R$-代数，其乘法满足 $A_{i}\cdot A_{j}\subset A_{i+j}$ 且 $1\in A_{0}$；因此 $A_{0}$ 是子代数。同样可将 $I$-分次代数作成范畴 $R\text{-Alg}_{I}$，同态 $\varphi:A\to B$ 须同时是 $I$-分次模的同态，亦即适合于 $\varphi(A_{i})\subset B_{i}$。分次理想意谓 $A$ 中形如 $\mathfrak{a}=\bigoplus_{i}(\mathfrak{a}\cap A_{i})$ 的理想；因而当 $\mathfrak{a}\neq A$ 时 $A/\mathfrak{a}=\bigoplus_{i}A_{i}/\mathfrak{a}\cap A_{i}$ 仍是分次代数。

当 $(I,+)\subset(\mathbb{Z},+)$ 时, 我们径称这些对象是分次的.

引理 7.4.2 在 $I$-分次代数 (或分次模) 中的双边理想 $\mathfrak{a}$ (或子模) 是分次的当且仅当它能由齐次元生成.

证明 以下只处理理想情形. 分次理想按定义当然由齐次元生成. 欲证其逆, 只需说明 $\mathfrak{a}$ 有齐次生成元 $\{a_{s}:s\in S\}$ 蕴涵 $\mathfrak{a}=\sum_{i}\mathfrak{a}\cap A_{i}$. 按生成元的定义, $\mathfrak{a}$ 中元素是形如 $ua_{s}v$ 的元素的 $R$-线性组合, 其中 $u,v\in A$; 将 $u,v$ 进一步拆成齐次项则可假设这些 $ua_{s}v$ 都是齐次元. 证毕.

任意 $R$-代数 $A$ 可赋予平凡的 $I$-分次结构: 置 $A_{0}=A$, 其余 $A_{i}=\{0\}$. 对 $A=R$ 这是唯一的取法. 所以分次模的定义可以合理地拓展如下, 若分次 $R$-模 $M$ 亦是 $R$-代数 $A$ 作用下的左模, 那么当 $A_{i}\cdot M_{j}\subset M_{i+j}$ 对所有 $i,j\in I$ 恒成立时, 称 $M$ 是分次 $A$-模.

更干净的手法是将分次代数视为叠架在分次模上的结构．这相当于在代数 $A$ 的箭头定义 7.1.6 中要求 $A$ 是 $I$-分次模，而且乘法 $A\otimes A\to A$ 和幺元 $R\to A$ 都是 $I$-分次模的同态．且看些初步例子．

◇多项式环 $R[X_{0},\ldots,X_{n}]$ 是 $\mathbb{Z}_{\geq0}$-分次代数, 其中

$$
R[X_{0},\ldots,X_{n}]_{i}=\bigoplus_{|\boldsymbol{a}|=i}RX_{0}^{a_0}\cdots X_{n}^{a_n},
$$

因此次数 $i$ 的齐次元恰好是 $R$ 上的 $i$ 次齐次多项式. 此时的分次理想也称为齐次理想, 扣除少部分例外情形, 它们在代数几何学中对应于射影空间 $\mathbb{P}^{n}$ 里的闭子概形.

◇ 设 $\Gamma$ 为交换幺半群, 则定义 5.6.1 的幺半群环 $R[\Gamma]=\bigoplus_{\gamma\in\Gamma}R\gamma$ 构成 $\Gamma$-分次代数, 这几乎是同义反复.

◇ 光滑微分流形 $X$ 上的所有 $\mathbb{C}$-值微分形式对运算 $(\omega,\eta)\mapsto\omega\wedge\eta$ 构成 $\mathbb{C}$-代数, 记作 $A(X)=\bigoplus_{k=0}^{\dim X}A^{k}(M)$, 其中 $A^{k}(M)$ 表示 $k$ 次微分形式构成的 $\mathbb{C}$-向量空间, 基本理论可参考 [61, §3.2]. 回忆到 $A^{0}(X)=C^{\infty}(X)$ 而 $A^{k}(X)$ 中任意元素 $\omega$ 在

<!-- page 281 -->

局部坐标 $x_{1},\ldots,x_{n}$ 下可唯一地表作

$$
\omega=\sum_{1\leq i_1<\cdots<i_k\leq n}f_{i_1,\ldots,i_k}\mathrm{d}x_{i_1}\wedge\cdots\wedge\mathrm{d}x_{i_k},\quad f_{i_1,\ldots,i_k}\in C^{\infty}(X)
$$

的形式. 于是 $A(X)$ 构成分次代数, 乘法不交换, 然 “虽不中亦不远矣”, 因为几何学中有熟悉的公式

$$
\omega\wedge\eta=(-1)^{ab}\eta\wedge\omega,\quad\omega\in A^{a}(X),\eta\in A^{b}(X).
$$

代数 $A(X)$ 的另一个关键性质是它具有外微分运算 $d:A(X)\to A(X)$.

最后一则例子的 $A(X)$ 蕴藏了丰富的代数结构, 它在几何学中也是不可或缺的工具, 主要归功于 Élie Cartan 的工作. 我们由 $A(X)$ 的乘法换位公式抽绎出如下定义.

定义 7.4.3 给定交换幺半群 $(I,+)$ 以及加法同态 $\epsilon:I\to\mathbb{Z}/2\mathbb{Z}$, 分次代数 $A$ 如满足

$$
xy=(-1)^{\epsilon(\deg x)\epsilon(\deg y)}yx,\quad x,y\in A:\text{齐次元}
$$

则称 $A$ 的乘法是 $\epsilon$-交换的.

取 $\epsilon=0$ 则回归到交换分次代数. 最寻常的选取自然是 $I\subset\mathbb{Z}$ 而 $\epsilon:\mathbb{Z}\to\mathbb{Z}/2\mathbb{Z}$ 是商同态的情形, 这时我们常把 $\epsilon$-交换称作反交换. 有时我们还会加上性质

$$
[\epsilon(\deg x)=1\in\mathbb{Z}/2\mathbb{Z}]\implies x^{2}=0.\tag{7.7}
$$

当 $2\in R^{\times}$ 时, $\epsilon$-交换性蕴涵 $\epsilon(\deg x)=1\implies x^{2}=-x^{2}\implies x^{2}=0$, 条件 (7.7) 自动成立. 在微分几何等应用中常取 $R=\mathbb{C},\mathbb{R}$, 故无差异.

不难从定义验证 $I$-分次代数 $A,B$ 的张量积对 $(A\otimes B)_{i}=\bigoplus_{j+k=i}A_{i}\otimes B_{j}$ 仍然成 $I$-分次代数, 而且交换约束 $c(A,B):A\otimes B\to B\otimes A$ 是分次代数的同构. 不消说, 无穷多个分次代数的张量积也有类似的结果. 对于反交换分次代数的情形, 譬如 $A(X)$, 则须稍加 “扭转” $A\otimes B$ 的乘法以获得期望的性质. 我们希望用一套统一的框架来理解这一机制.

处理此类问题的制高点是引入 $I$-分次模范畴 $R\text{-}\mathsf{Mod}_{I}$ 的一个辫结构 (定义 3.3.1),亦即自然同构 $c_{\epsilon}(M,N):M\otimes N\to N\otimes M$ 如下

$$
c_{\epsilon}(M,N):M_{i}\otimes N_{j}\overset{\sim}{\longrightarrow}N_{j}\otimes M_{i}
$$

$$
x\otimes y\longmapsto(-1)^{\epsilon(\deg x)\epsilon(\deg y)}y\otimes x,\quad i,j\in I.
$$

<!-- page 282 -->

这也称为 Koszul 辫结构, 容易验证它满足辫结构定义 3.3.1 的所有要求, 更满足对称性

$$
c_{\epsilon}(A,B)c_{\epsilon}(B,A)=\text{id.}\tag{7.8}
$$

此外，定义 7.4.3 能以幺半范畴的语言改写为

$$
A:\epsilon\text{-交换 }\Longleftrightarrow\mu_{A}\circ c_{\epsilon}(A,A)=\mu_{A}
$$

在此 $\mu_{A}:A\otimes A\to A$ 表 $A$ 的乘法.

定义-定理 7.4.4 (Koszul 符号律) 取定 $I,\epsilon:I\to\mathbb{Z}/2\mathbb{Z}$ 并令 $A,B$ 为 $I$-分次代数. 在张量积 $A\otimes B$ 上定义乘法使得对齐次元有

$$
(a\otimes b)(a'\otimes b')=(-1)^{\epsilon(\deg b)\epsilon(\deg a')}aa'\otimes bb',
$$

则

(i) $A\otimes B$ 对此乘法成为 $I$-分次代数;

(ii) 自然同态 $\iota_{A}:A\to A\otimes B$ 和 $\iota_{B}:B\to A\otimes B$ 都是分次代数的同态;

(iii) 若 $A$ 和 $B$ 都是 $\epsilon$-交换的, 则 $A\otimes B$ 亦然;

(iv) Koszul 辩结构 $c_{\epsilon}(A,B):A\otimes B\to B\otimes A$ 是分次代数的同构.

换言之，我们在原张量积乘法的每一个分次部分 $(A_{i}\otimes B_{j})\otimes(A_{k}\otimes B_{l})\to A_{i+k}\otimes B_{j+l}$ 以符号 $(-1)^{\epsilon(j)\epsilon(k)}$ 扭转. 证明无非是定义的直接操演，要点在于理解定义的想法. 假定 $A,B$ 皆为 $\epsilon$-交换，使 $A\otimes B$ 成为 $\epsilon$-交换的至少需要哪些条件呢？断言 (ii) 应该是个自然的要求，这就确定了乘法规律 $(a\otimes1)(a^{\prime}\otimes1)=aa^{\prime}\otimes1$ 和 $(1\otimes b)(1\otimes b^{\prime})=1\otimes bb^{\prime}$; 一般情形下，结合律蕴涵

$$
(a\otimes b)(a'\otimes b')=(a\otimes1)((1\otimes b)(a'\otimes1))(1\otimes b').
$$

假若 $A\otimes B$ 为 $\epsilon$-交换, 则必有 $(1\otimes b)(a'\otimes1)=(-1)^{\epsilon(\deg b)\epsilon(\deg a)}(a'\otimes1)(1\otimes b)$. 代回前一步就得到定义中以 $\epsilon$ 扭转的乘法律. 于是在 (ii) 的制约下, Koszul 符号律对于 $\epsilon$-交换 $I$-分次代数不仅自然甚且必然. 这点可以用范畴语言利索地总结.

命题 7.4.5 令 $R$-$CAlg_{I}^{\epsilon}$ 全体 $\epsilon$-交换 $I$-分次代数构成的范畴，则张量积 $\otimes$ 配合 Koszul 符号律给出 $R$-$CAlg_{I}^{\epsilon}$ 上的余积。此外 $R$-$CAlg_{I}^{\epsilon}$ 是余完备的。如果 $A$, $B$ 皆满足 (7.7)，则 $A\otimes B$ 亦然。

习惯简记交换 $I$-分次代数范畴 $R$-$\mathsf{CAlg}_{I}^{0}$ 为 $R$-$\mathsf{CAlg}_{I}$.

证明 前半部是推论 7.3.9 的自然延伸, 以上已实质说明了有限余积的构造, 在此同样可以取滤过极限以处理无穷张量积. 欲证 $R\text{-}CAlg_{I}^{\epsilon}$ 余完备只须对任一对态射 $f,g:A\to B$ 构造余等化子 $B\to\text{coker}(f,g)$; 留意到 $\{a\in A:f(a)-g(a)\}$ 生成分次理

<!-- page 283 -->

想 $I$, 故 $B/I$ 即所求.

今假设 $A,B$ 满足 (7.7), 考虑 $A\otimes B$ 的齐次元 $x=\sum_{i=1}^{n}x_{i}\otimes y_{i}$, 记 $p_{i}:=\epsilon(\deg x_{i})$, $q_{i}:=\epsilon(\deg y_{i})$ 并假设 $\forall i,p_{i}+q_{i}=1$. 计算

$$
\begin{array}{l}x^{2}=\left(\sum_{i=1}^{n}x_{i}\otimes y_{i}\right)^{2}=\sum_{i,j}(-1)^{q_ip_j}x_{i}x_{j}\otimes y_{i}y_{j}\\=\left(\sum_{i=j}+\sum_{i\neq j}\right)\cdots=0+\sum_{i\neq j}(-1)^{q_ip_j}x_{i}x_{j}\otimes y_{i}y_{j}.\end{array}
$$

对每个 $1\leq i,j\leq n$,

$$
\begin{aligned}(-1)^{q_ip_j}x_{i}x_{j}\otimes y_{i}y_{j}&=(-1)^{q_ip_j+p_ip_j+q_iq_j}x_{j}x_{i}\otimes y_{j}y_{i}\\&=(-1)^{p_iq_j+q_ip_j+p_ip_j+q_iq_j}\cdot(-1)^{q_jp_i}x_{j}x_{i}\otimes y_{j}y_{i}.\end{aligned}
$$

由于在 $\mathbb{Z}/2\mathbb{Z}$ 中 $q_{j}p_{i}+q_{i}p_{j}+p_{i}p_{j}+q_{i}q_{j}=(p_{i}+q_{i})(p_{j}+q_{j})=1$，交换 $i\neq j$ 后以上和式的项变号相消，如愿得到 $x^{2}=0$. $\square$

回到几何的源头, 不难看出 Koszul 符号律与 $\omega\otimes\eta\mapsto\omega\wedge\eta$ 几乎将 $A(X)\otimes A(Y)$ 等同于 $A(X\times Y)$, 因而是合理的. 为此仅须取定 $X$ 和 $Y$ 的局部坐标 $x_{1},\ldots,x_{n}$ 和 $y_{1},\ldots,y_{m}$, 其并构成 $X\times Y$ 的局部坐标; 微分形式的乘法要求在 $A(X\times Y)$ 中有

$$
(\mathrm{d}y_{i_1}\wedge\cdots\wedge\mathrm{d}y_{i_k})\wedge(\mathrm{d}x_{j_1}\wedge\cdots\wedge\mathrm{d}x_{j_l})=(-1)^{kl}\mathrm{d}x_{i_1}\wedge\cdots\wedge\mathrm{d}x_{i_l}\wedge\mathrm{d}y_{i_1}\wedge\cdots\wedge\mathrm{d}y_{i_k}
$$

这无非是 Koszul 符号律; 之所以 “几乎” 等同, 是因为 $C^{\infty}(X)\otimes C^{\infty}(Y)\neq C^{\infty}(X\times Y)$, 欲得等式须取拓扑向量空间的完备张量积 $\hat{\otimes}$.

从对称幺半范畴的高度观照. 将分次代数看作叠架在分次模上的结构, Koszul 符号律相当于定义 $A\otimes B$ 上的乘法 $\mu_{A\otimes B}$ 为合成态射 (省去结合约束)

$$
A\otimes B\otimes A\otimes B\xrightarrow{\mathrm{id}_{A}\otimes c_{\epsilon}(B,A)\otimes\mathrm{id}_{B}}A\otimes A\otimes B\otimes B\xrightarrow{\mu_{A}\otimes\mu_{B}}A\otimes B;
$$

取 $\epsilon=0$, $c_{0}(B,A)=c(B,A)$, 便是无扭转的版本. 分次代数 $A$ 的 $\epsilon$-交换性还能刻画为 $A=A^{\epsilon-\mathrm{op}}$, 其中 $\epsilon$-相反代数 $A^{\epsilon-\mathrm{op}}$ 的构造是以 $\mu_{A}\circ c_{\epsilon}(A,A)$ 代 $\mu_{A}$, 读者可以验证 $A^{\epsilon-\mathrm{op}}$ 确实是代数.

综之, 在同一个幺半范畴 $(R-\mathrm{Mod}_{I},\otimes)$ 上考虑不同的对称辫结构, 便在分次代数上导种种出不同版本的交换性与张量积上的乘法. 这般思路在当代数学中并非孤例.

定义-定理 7.4.4 毕竟是一些初等的代数性质, 直接验证既不难也不繁; 不过既然已经踏上制高点, 在对称幺半范畴的框架下进行验证兴许更有趣, 也利于进一步的推广.

<!-- page 284 -->

兹以性质 (iv) 为例, 需证明的是图表

![](../images/e617b3fcbd5fa2d85054bdbd.png)

交换, 其中 $\mu_{A}$, $\mu_{B}$ 表代数的乘法, 并在图中省去交换约束. 下块的交换性可归结于 $c_{\epsilon}(-,-)$ 的函子性. 上块交换性从辫子观点则一目了然 (回忆 §3.3):

![](../images/67dc0a972c3ab304464f5252.png)

形式地论证则须先将 $c_{\epsilon}(A\otimes A,B\otimes B)$ 以 (3.10)，(3.11) 拆解为最右辫子上部的形貌，然而这也毫无困难.

注记 7.4.6 函数 $P_{R\to S}$，$\mathcal{F}_{R\to S}$ 在 $I$-分次代数和分次模情形有显而易见的推广，以及相应的伴随关系。以基变换 $P_{R\to S}$ 为例，若赋予 $S$ 平凡的分次 $S_{0}=S$，自然可以拓展 $P_{R\to S}=-\otimes S$ 为函子 $R\text{-Alg}_{I}\to S\text{-Alg}_{I}$。对于 $\epsilon$-对称代数的推广也是直截了当的。

# 7.5 张量代数

取定交换环 $R$. 在 §6.5 已经系统地处理了模的张量积, 眼下的交换情形更为简单: 以下记 $\otimes=\otimes_{R}$, 我们可以考虑多个模的张量积 $M_{1}\otimes(M_{2}\otimes(\cdots\otimes M_{n})\cdots)$, 由于有结合约束, 括号放置顺序在此不是问题, 一劳永逸的办法则是仿照命题 6.5.12 的证明, 对任意 $R$-模 $A$ 考虑 $R$-模

$$
\mathrm{Mul}(M_{1},\cdots,M_{n};A):=\{\text{多重线性映射 }B:M_{1}\times\cdots\times M_{n}\to A\}
$$

<!-- page 285 -->

其中我们称 $B$ 为多重线性映射, 如果它对每个变元 $x_{i}\in M_{i}$ 皆为 $R$-线性的.

我们欲定义的资料为 $R$-模 $M_{1}\otimes\cdots\otimes M_{n}$ 连同多重线性映射 $M_{1}\times\cdots\times M_{n}\to M_{1}\otimes\cdots\otimes M_{n}$, 后者记作 $(x_{1},\cdots,x_{n})\mapsto x_{1}\otimes\cdots\otimes x_{n}$. 它们由泛性质

$$
\begin{aligned}\operatorname{Hom}(M_{1}\otimes\cdots\otimes M_{n},\bullet)&\xrightarrow{\sim}\operatorname{Mul}(M_{1},\cdots,M_{n};\bullet)\\&\varphi\longmapsto[(x_{1},\ldots,x_{n})\mapsto\varphi(x_{1}\otimes\cdots\otimes x_{n})]\end{aligned}\tag{7.9}
$$

刻画. 此时仍然有多变元的结合约束

$$
(M_{1}\otimes\cdots\otimes M_{n})\otimes(M_{n+1}\otimes\cdots\otimes M_{m})\to M_{1}\otimes\cdots\otimes M_{m}
$$

满足合适的函子性质. 定义模 $M$ 的 $n$ 重张量积为

$$
T^{n}(M):=\underbrace{M\otimes\cdots\otimes M}_{n\text{份}},\quad n\geq1,
$$

$$
T^{0}(M):=R.
$$

结合约束导出自然同态 $\mu_{i,j}:T^{i}M\otimes T^{j}M\to T^{i+j}M$.

定义 7.5.1 (张量代数) 定义 $R$-模 $M$ 的张量代数为 $T(M):=\bigoplus_{n=0}^{\infty}T^{i}(M)$，其乘法和幺元分别由诸 $\mu_{i,j}$ 和 $R=T^{0}(M)\hookrightarrow T(M)$ 给出。它带有自然的 $R$-模单同态 $M=T^{1}(M)\hookrightarrow T(M)$。同时 $T(M)$ 也是定义 7.4.1 中的分次代数，其 $k$ 次齐次部分无非是 $T^{k}(M)$。

乘法的定义如在元素层面展开，无非是张量积

$$
(x_{1}\otimes\cdots\otimes x_{n})\cdot(y_{1}\otimes\cdots\otimes y_{m})=x_{1}\otimes\cdots\otimes x_{n}\otimes y_{1}\otimes\cdots\otimes y_{m}.
$$

至于所需的结合律等性质，归根结柢是源于结合约束的函子性. 注意到 $M=T^{1}(M)$ 生成 $T(M)$. 由于每个 $T^{k}(\cdot)$ 都是函子，易证 $T(\cdot)$ 亦然：若 $M\to N$ 是模的同态，则存在唯一的代数同态 $T(M)\to T(N)$ 使图表 M $\downarrow$ N $\downarrow$ 交换.

$$
T(M)\to T(N)
$$

下述泛性质表明 $(T(M),M\to T(M))$ 可谓是模 $M$ 上的 “自由代数”.

定理 7.5.2 张量代数满足如下泛性质：对任意 $R$-代数 $A$ 连同 $R$-模同态 $f:M\to A$，存在唯一的 $R$-模同态 $\varphi:T(M)\to A$ 使下图交换：

![](../images/d9c383a952196af05df6f95f.png)

<!-- page 286 -->

换句话说，函子间有伴随关系 $\mathrm{Hom}_{R-\mathrm{Alg}}(T(-),-)simeq\mathrm{Hom}_{R-\mathrm{Mod}}(-,U(-))$，此处 $U:R-\mathrm{Alg}\to R-\mathrm{Mod}$ 表忘却函子.

证明 同态 $\varphi:T(M)\to A$ 由它在每个直和项 $T^{n}(M)$ 上的限制确定, 根据泛性质, 当 $n\geq1$ 时后者又由多重线性映射

$$
M\times\cdots\times M\longrightarrow A(x_{1},\cdots,x_{n})\longmapsto\varphi(x_{1}\otimes\cdots\otimes x_{n})
$$

所确定．图表中的代数间同态必须满足 $\varphi(x_{1}\otimes\cdots\otimes x_{n})=f(x_{1})\cdots f(x_{n})$，右边是 $(x_{1},\ldots,x_{n})$ 的多重线性映射；由泛性质知这唯一确定了 $\varphi$。欲证明存在性，仅须倒转以上论证以构造模同态 $\varphi:T(M)\to A$，并按部就班地验证它的乘性。□

既谈到伴随函子, 借机回忆范畴论中的标准手法: 同构 $\mathrm{Hom}_{R-\mathrm{Alg}}(T(-),-)\simeq\mathrm{Hom}_{R-\mathrm{Mod}}(-,U(-))$ 将左端的 $\mathrm{id}_{T(M)}:T(M)\to T(M)$ 映到 $R$-模同态 $M\to UT(M)=T(M)$, 这正是唯一确定了伴随同构的 “单位” 态射 (定义 2.6.3). 所以伴随诠释一并容纳了 $T(M)$ 和 $M\to T(M)$ 的构造.

引理 7.5.3 张量代数的构造与基变换相交换: 对环同态 $R\to S$ 存在唯一的分次 $S$-代数同构 $\psi_{M}:T(M\otimes S)\to T(M)\otimes S$, 使得图表

![](../images/59a0517e0018d96763ca2057.png)

在 $S$-Mod 中交换. 于是有函子的同构 $T(-\otimes S)\to T(-)\otimes S$.

证明 由于 $M\stackrel{1}{\rightsquigarrow}T^{1}(M)$ 生成 $R$-代数 $T(M)$，同构 $\psi_{M}$ 的唯一性和分次性都是明白的。证其存在的手法有多种，直接在集合元素和映射层面验证兴许最快，然而我们更希望凸显伴随函子的枢纽角色。是以考虑基变换函子 $P_{R\to S}:R\text{-Mod}\xrightarrow{-\otimes S}S\text{-Mod}$，以及拉回函子 $\mathcal{F}_{R\to S}:S\text{-Mod}\to R\text{-Mod}$；它们对 $R$ 和 $S$-代数的版本分别记为 $P_{R\to S}^{a},\mathcal{F}_{R\to S}^{a}$。推论 6.6.8 及命题 7.3.10 给出伴随对 $(P_{R\to S},\mathcal{F}_{R\to S})$ 和 $(P_{R\to S}^{a},\mathcal{F}_{R\to S}^{a})$；此外还有定理 7.5.2 的伴随对 $(T,U)$。为简化符号，此处略去伴随对所需的同构。

依命题 2.6.11 作伴随对的合成, 得出 $(TP_{R\to S},\mathcal{F}_{R\to S}U)$ 和 $(P_{R\to S}^{a}T,U\mathcal{F}_{R\to S}^{a})$ 也是伴随对. 显然 $\mathcal{F}_{R\to S}U=U\mathcal{F}_{R\to S}^{a}$, 命题 2.6.10 断言的唯一性遂给出 $\psi:TP_{R\to S}\stackrel{\sim}{\to}P_{R\to S}^{a}T$. 考虑单位 (定义 2.6.3) 可得自然的交换图表

![](../images/d112bffa0e42a74f28f6c538.png)

<!-- page 287 -->

而且此图也唯一确定了 $\psi_{M}$ (因为 $U$, $\mathcal{F}_{R\to S}$ 皆忠实). 利用伴随对 $(P_{R\to S},\mathcal{F}_{R\to S})$ 及自然性可知这等价于

![](../images/7cac043102b39c2c2c2f0c44.png)

交换. 展开图中诸函子的定义即得断言的交换图表. 由此亦见 $\psi_{M}$ 保持分次.

推论 7.5.4 张量代数的构造 $T(-):R\text{-Mod}\to R\text{-Alg}_{\mathbb{Z}}$ 保任意的 $\varinjlim$：存在分次代数的自然同构 $\varinjlim_{i}T(M_{i})\to T(\varinjlim_{i}M_{i})$。模的商同态 $M\twoheadrightarrow M/N$ 映至 $T(M)\to T(M)/\langle N\rangle\simeq T(M/N)$，其中 $\langle N\rangle$ 表示 $N$ 生成的分次理想。

证明 因为 $T$ 有右伴随函子 $U$, 保 $\xrightarrow{\lim}$ 是定理 2.8.12 的形式结论. 商同态 $M\to M/N$ 可以视同 $R$-Mod 中的余等化子 $M\to\operatorname{coker}(\iota,0)$, 其中 $\iota:N\hookrightarrow M$. 它被 $T$ 映至 $T(M)\to\operatorname{coker}(T(\iota),T(0))$; 为了得到自然同构 $\operatorname{coker}(T(\iota),T(0))\simeq T(M)/\langle N\rangle$, 仅须回忆 $R$-Alg$_{\mathbb{Z}}$ 中余等化子的构造 (命题 7.4.5), 并留意 $T(0):T(N)\to T(M)$ 诱导 $R=T^{0}(N)\hookrightarrow T^{0}(M)$ 而在 $T^{>0}(N)$ 上为零. $\square$

# 7.6 对称代数和外代数

沿用上节的符号.

定义 7.6.1 (对称代数与外代数) 以齐次生成元定义 $T(M)$ 的分次双边理想

$$
I_{\text{Sym}}(M):=\langle x\otimes y-y\otimes x:x,y\in M\rangle,
$$

$$
I_{\bigwedge}(M):=\langle x\otimes x:x\in M\rangle.
$$

相应的商代数

$$
\text{Sym}(M):=T(M)/I_{\text{Sym}}(M),
$$

$$
\bigwedge(M):=T(M)/I_{\bigwedge}(M)
$$

分别称为 $M$ 的对称代数和外代数.

当 $R=\mathbb{C}$ 而 $M$ 是 Hilbert 空间时, $\text{Sym}(M)$ 是量子物理学中常用的 (Bose 子) Fock 空间, 取 $\bigwedge(M)$ 就得到 (Fermi 子) Fock 空间; 从 $M$ 过渡到其 Fock 空间是所谓二次量子化的一道步骤.

我们先作一些基本的观察.

<!-- page 288 -->

◇ 引理 7.4.2 确保 $I_{\mathrm{Sym}}(M)=\bigoplus_{n}I_{\mathrm{Sym}}^{n}(M)$ 和 $I_{\bigwedge}(M)=\bigoplus_{n}I_{\bigwedge}^{n}(M)$ 都是分次理想, 因之 $\mathrm{Sym}(M)=\bigoplus_{n\geq0}\mathrm{Sym}^{n}(M)$ 和 $\bigwedge(M)=\bigoplus_{n\geq0}\bigwedge^{n}(M)$ 自然地成为分次代数. 由于这些理想由二次齐次元生成, 我们仍有从 $M\to T(M)$ 诱导的单同态 $M\to\mathrm{Sym}(M)$ 和 $M\to\bigwedge(M)$.

◇ 任意模同态 $M\to N$ 诱导 $I_{\mathrm{Sym}}(M)\to I_{\mathrm{Sym}}(N)$ 和 $I_{\bigwedge}(M)\to I_{\bigwedge}(N)$, 因之 $\mathrm{Sym}(\cdot)$ 和 $\bigwedge(\cdot)$ 皆为函子.

◇ 对称代数的乘法习惯写作 $(x,y)\mapsto xy$; 当 $x,y\in M$ 时 $xy=yx$, 又由于 $M$ 生成 $\mathrm{Sym}(M)$ 故 $\mathrm{Sym}(M)$ 是交换 $R$-代数. 由此知对称代数可谓是 $T(M)$ 的交换化.

◇ 外代数的乘法习惯写作 $(x,y)\mapsto x\wedge y$. 注意到对每个 $x,y\in M$,

$$
(x+y)\otimes(x+y)-x\otimes x-y\otimes y=x\otimes y+y\otimes x\in I_{\bigwedge}(M),
$$

上式蕴涵 $x\wedge y=-y\wedge x$，这是定义 7.4.3 中反交换性对一次齐次元的情形。由于 $M$ 生成 $\bigwedge(M)$，对任意齐次元 $x,y$ 皆可导出 $x\wedge y=(-1)^{\deg x\deg y}y\wedge x$。反之若假设 $2\in R^{\times}$，则反交换性又蕴涵 $x\wedge x=-x\wedge x=0$ 对任意 $x\in M$ 成立，故此时外代数可谓是 $T(M)$ 的反交换化。

最后我们对 $\bigwedge(M)$ 验证 (7.7). 一次情形是明显的, 而任意奇数次齐次元可表作 $\omega=\sum_{i=1}^{k}t_{i}\wedge\eta_{i}$, 其中 $\deg(t_{i})=1$, $\deg(\eta_{i})\in2\mathbb{Z}$, 反交换性蕴涵

$$
\begin{aligned}\omega\wedge\omega&=\sum_{i,j}t_{i}\wedge\eta_{i}\wedge t_{j}\wedge\eta_{j}=\sum_{i,j}t_{i}\wedge t_{j}\wedge\eta_{i}\wedge\eta_{j}\\&=\sum_{i}(t_{i}\wedge t_{i})\wedge(\eta_{i}\wedge\eta_{i})+\sum_{i<j}(t_{i}\wedge t_{j}+t_{j}\wedge t_{i})\wedge\eta_{i}\wedge\eta_{j}\\&=0+0=0.\end{aligned}
$$

总结部分结果如下.

引理 7.6.2 对称代数 $\mathrm{Sym}(M)$ 是交换分次代数; 外代数 $\bigwedge(M)$ 是反交换分次代数并满足性质 (7.7).

例 7.6.3 设 $M$ 为秩一自由模 $M=Rx$. 则作为分次代数有 $Sym(M)=R[x]=\bigoplus_{n\geq0}Rx^{n}$, 而 $\bigwedge(M)=R\oplus Rx$.

引理 7.6.4 对称代数与外代数的构造与基变换交换: 对环同态 $R\to S$, 引理 7.5.3 中的函子同构 $T(-\otimes S)\to T(-)\otimes S$ 自然地导出

$$
\text{Sym}(-\otimes S)\to\text{Sym}(-)\otimes S,\quad\bigwedge(-\otimes S)\to\bigwedge(-)\otimes S,
$$

<!-- page 289 -->

而且同构保分次结构.

证明 由引理 7.5.3 配上理想生成元的描述, 立得 $T(-\otimes S)\overset{\sim}{\to}T(-)\otimes S$ 导出分次同构 $I_{\mathrm{Sym}}(M\otimes S)\overset{\sim}{\to}I_{\mathrm{Sym}}(M)\otimes S$ 和 $I_{\bigwedge}(M\otimes S)\overset{\sim}{\to}I_{\bigwedge}(M)\otimes S$. 张量积保商 (命题 6.9.2) 故证毕. $\square$

一如多元张量积, $M$ 的 $n$ 次对称幂 $\mathrm{Sym}^{n}(M)$ 和外幂 $\Lambda^{n}(M)$ 也由泛性质刻画.
令 $A$ 为任意 $R$-模, $n\geq1$, 置

$$
\begin{aligned}\text{Sym}(M\times n;A)&:=\left\{B\in\text{Mul}\left(\underbrace{M,\ldots,M}_{n\text{份}};A\right):B(\ldots,x,y,\ldots)=B(\ldots,y,x,\ldots)\right\},\\\text{Alt}(M\times n;A)&:=\left\{B\in\text{Mul}\left(\underbrace{M,\ldots,M}_{n\text{份}};A\right):B(\ldots,x,x,\ldots)=0\right\}\end{aligned}
$$

定义式中 $x,y\in M$ 而且比邻出现的位置是任意的. 我们分别称 $\mathrm{Sym}(M\times n;A)$ 和 $\mathrm{Alt}(M\times n;A)$ 的元素为 $M$ 上取值在 $A$ 中的对称和反对称 $n$ 重线性映射.为了会通线性代数中相似的概念, 请先注意到对称群 $\mathfrak{S}_{n}$ 以 $(\sigma B)(x_{1},\ldots,x_{n})=B(x_{\sigma^{-1}(1)},\ldots,x_{\sigma^{-1}(n)})$ 左作用于 $\mathrm{Mul}(M,\ldots,M;A)$, 并回忆 $\mathfrak{S}_{n}$ 由对换 $\tau_{i}:=(i\quad i+1)$ 生成, $1\leq i<n$ (引理 4.9.4).

对于 $\operatorname{Sym}(M\times n;A)$, 定义可以改写为 $\forall i,\tau_{i}B=B$, 或者进一步 $\forall\sigma\in\mathfrak{S}_{n},\sigma B=B$. 这是对称多重线性映射的合理定义.

◇ 对于 $\mathrm{Alt}(M\times n;A)$, 参照先前推导 $\bigwedge(M)$ 反交换的办法, 依样画葫芦地从

$$
B(\ldots,x+y,x+y,\ldots,\ldots)=B(\ldots,x,x,\ldots)=B(\ldots,y,y,\ldots)=0
$$

导出 $B(\ldots,x,y,\ldots)=-B(\ldots,y,x,\ldots)$，亦即 $\tau_{i}B=-B$；或者进一步：

$$
\forall\sigma\in\mathfrak{S}_{n},\sigma B=\operatorname{sgn}(\sigma)B.
$$

当 $2\in R^{\times}$ 时，取 $x=y$ 还能反推 $B(\ldots,x,x,\ldots)=0$. 综之，$\operatorname{Alt}(M\times n;-)$ 也是反对称多重线性映射的合理定义，至少在 $2\in R^{\times}$ 时毫无争议.

当 $n=0$ 时, 定义 $\mathrm{Sym}(M\times0;A)=\mathrm{Alt}(M\times0;A)=A$; 注意到 $\mathrm{Sym}^{0}=\bigwedge^{0}=R$.

<!-- page 290 -->

命题 7.6.5 对任意 $M$ 和 $n\geq1$ 如上, 我们有函子的同构

$$
\text{Hom}_{R\text{-}\mathsf{Mod}}(\text{Sym}^{n}(M),-)\xrightarrow{\sim}\text{Sym}(M\times n;-)
$$

$$
\varphi\longmapsto[(x_{1},\ldots,x_{n})\mapsto\varphi(x_{1}\cdots x_{n})],
$$

$$
\text{Hom}_{R\text{-}\mathsf{Mod}}(\bigwedge^{n}(M),-)\longrightarrow\text{Alt}(M\times n;-)
$$

$$
\varphi\longmapsto[(x_{1},\ldots,x_{n})\mapsto\varphi(x_{1}\wedge\cdots\wedge x_{n})].
$$

当 $n=0$ 时以上同构按定义依然成立.

证明 略去 $n=0$ 的平凡情形. 对于 $\mathrm{Sym}^{n}(M)$ 情形, 观察到 $I_{\mathrm{Sym}}^{n}(M)$ 由以下形式的元素生成

$$
a(x\otimes y)b-a(y\otimes x)b,\quad x,y\in M,\ a,b\in T(M):\text{齐次元},\quad\deg(a)+\deg(b)+2=n.
$$

在多重张量积的泛性质 (7.9) 中, $\varphi:T^{n}(M)\to A$ 在 $I_{\mathrm{Sym}}^{n}(M)$ 上为零当且仅当相应的 $B\in\mathrm{Mul}(M,\cdots,M;A)$ 满足

$$
B(\ldots,x,y,\ldots)=\varphi(\cdots\otimes x\otimes y\otimes\cdots)=\varphi(\cdots\otimes y\otimes x\otimes\cdots)=B(\ldots,y,x,\ldots).
$$

由此立见所求同构. 反对称情形可以类似地梳理.

引进符号 $R\text{-}\mathsf{CAlg}_{\mathbb{Z}}$ 表交换 $\mathbb{Z}$-分次 $R$-代数所成范畴，$R\text{-}\mathsf{CAlg}_{\mathbb{Z}}^{-}$ 表反交换并满足 (7.7) 的 $\mathbb{Z}$-分次 $R$-代数所成范畴. 我们立即导出以下结果.

定理 7.6.6 模同态 $M\to\mathrm{Sym}(M)$ 和 $M\to\bigwedge(M)$ 诱导出函子间的同构

$$
\mathrm{Hom}_{R\text{-}\mathsf{CAlg}_{\mathbb{Z}}}(\mathrm{Sym}(-),-)\xrightarrow{\sim}\mathrm{Hom}_{R\text{-}\mathsf{Mod}}(-,U(-)),
$$

$$
\mathrm{Hom}_{R\text{-}\mathsf{CAlg}_{\mathbb{Z}}^-}(\bigwedge(-),-)\xrightarrow{\sim}\mathrm{Hom}_{R\text{-}\mathsf{Mod}}(-,U(-)),
$$

其中 $U$ 表示忘却函子 $R\text{-}\mathsf{CAlg}_{\mathbb{Z}},R\text{-}\mathsf{CAlg}_{\mathbb{Z}}^{-}\to R\text{-}\mathsf{Mod}$.

证明 以对称代数的情形为例, 上示同构映 $f:\mathrm{Sym}(M)\to A$ 为合成 $M\hookrightarrow\mathrm{Sym}(M)\xrightarrow{f}A$, 反向则映 $R$-模同态 $\varphi:M\to A$ 为 $f:\mathrm{Sym}(M)\to A$, $f(x_{1}\cdots x_{n})=\varphi(x_{1})\cdots\varphi(x_{n})$, 后者良定是命题 7.6.5 的推论. $\square$

命题 7.4.5 确保 $R-\mathrm{CAlg}_{\mathbb{Z}}$ 和 $R-\mathrm{CAlg}_{\mathbb{Z}}^{-}$ 都是余完备范畴. 依靠定理 7.6.6, 以下断言的证明和推论 7.5.4 全然相同.

推论 7.6.7 函子 $\mathrm{Sym}:R\text{-}\mathsf{Mod}\to R\text{-}\mathsf{CAlg}_{\mathbb{Z}}$ 保 $\underrightarrow{\lim}$, 而且模的商同态 $M\to M/N$ 映至 $\mathrm{Sym}(M)\twoheadrightarrow\mathrm{Sym}(M)/\langle N\rangle\simeq\mathrm{Sym}(M/N)$. 函子 $\bigwedge:R\text{-}\mathsf{Mod}\to R\text{-}\mathsf{CAlg}_{\mathbb{Z}}$ 亦同.

<!-- page 291 -->

直和与张量积分别是 $R$-Mod 和 $R$-CAlgZ 或 $R$-CAlgZ 中的余积. 仔细展开定义就可以得到以下结果.

推论 7.6.8 对称代数和外代数的构造化直和为张量积: 对于任一族 $R$-模 $\{M_{i}\}_{i\in I}$, 置 $M:=\bigoplus_{i\in I}M_{i}$. 存在分次 $R$-代数的自然同构 $\bigotimes_{i\in I}\operatorname{Sym}(M_{i})\xrightarrow{\sim}\operatorname{Sym}(M)$ 和 $\bigotimes_{i\in I}\bigwedge(M_{i})\xrightarrow{\sim}\bigwedge(M)$, 其中 $\bigotimes_{i}\bigwedge(M_{i})$ 按 Koszul 符号律 (定义-定理 7.4.4) 配备分次 $R$-代数结构. 它们由以下交换图表刻画: 对每个 $j\in I$,

![](../images/b41ad8e5e7c2dbc75987783e.png)

推论 7.6.9 设 $M=\bigoplus_{x\in X}Rx$ 是以集合 $X$ 为基的自由 $R$-模. 则

◇ Sym(M) 作为分次 $R$-代数同构于多项式代数 $R[X]$;

◇ 赋予 $X$ 任意全序, 则 $\bigwedge(M)$ 作为 $R$-模是以

$$
\{x_{1}\wedge\cdots\wedge x_{k}:k\geq0,x_{1}<\ldots<x_{k}\in X\}
$$

为基的自由模.

如果 $R$-模 $N$ 由 $n$ 个元素生成, 那么 $m>n\Longrightarrow\bigwedge^{m}N=\{0\}$.

证明 关于自由模 $M$ 的断言可由推论 7.6.8 化约为秩一的情形, 亦即例 7.6.3. 设 $R$-模 $N$ 带有满同态 $R^{\oplus n}\twoheadrightarrow N$, 则推论 7.6.7 蕴涵分次同态 $\bigwedge(R^{\oplus n})\twoheadrightarrow\bigwedge(N)$ 为满, 关于 $\bigwedge^{m}N$ 的断言因之化约到自由模情形. $\square$

最后，我们来看看如何会通微分几何等学科里常见的定义．命题 7.6.5 的泛性质表明 $\mathrm{Sym}(M)$ 与 $\bigwedge(M)$ 定为 $T(M)$ 的商实属合理，然而在一些场合（如 [61, §2.2]）它们被定为全体对称张量 $T_{\mathrm{Sym}}(M)$ 和斜称张量 $T_{\wedge}(M)$，是 $T(M)$ 的子模而非商模；我们简要地回顾这些定义．留意到对称群 $\mathfrak{S}_{n}$ 在 $T^{n}(M)$ 上有左作用 $\sigma(x_{1}\otimes\cdots\otimes x_{m})=x_{\sigma^{-1}(1)}\otimes\cdots\otimes x_{\sigma^{-1}(m)}$，对于任意群同态 $\chi:\mathfrak{S}_{n}\to\{\pm1\}$，我们定义

$$
T_{\chi}^{n}:=\{x\in T(M):\forall\sigma\in\mathfrak{S}_{n},\sigma x=\chi(\sigma)x\},
$$

$$
T_{\chi}(M):=\bigoplus_{n\geq1}T_{\chi}^{n}(M),
$$

$$
T_{\text{Sym}}(M):=T_{1}(M),\quad T_{\wedge}:=T_{\text{sgn}}(M).
$$

将每个 $\sigma$ 看作 $T^{n}(M)$ 的模自同态. 当 $n!\in R^{\times}$ 时, 容易看出 $\mathrm{End}_{R}(T^{n}(M))$ 中元素

$$
e_{\chi}=e_{\chi}^{n}:=\frac{1}{n!}\sum_{\sigma\in\mathfrak{S}_n}\chi(\sigma)^{-1}\sigma
$$

<!-- page 292 -->

满足于

$$
e_{\chi}|_{T_\chi^n(M)}=\text{id},\quad e_{\chi}\tau=\chi(\tau)e_{\chi}=\tau e_{\chi},\quad\tau\in\mathfrak{S}_{n}.\tag{7.10}
$$

由此导出 $\operatorname{im}(e_{\chi})=T_{\chi}^{n}(M)$, 继而 $e_{\chi}^{2}=e_{\chi}$, 根据 §6.12 的理论遂有

$$
T^{n}(M)=T_{\chi}^{n}(M)\oplus\ker(e_{\chi})
$$

$$
x=e_{\chi}(x)+(1-e_{\chi})(x).
$$

以下不妨设 $n\geq2$. 条件 $n!\in R^{\times}$ 蕴涵 $2\in R^{\times}$, 根据本节伊始的讨论和 (7.10),

$$
I_{\mathrm{Sym}}^{n}(M)=\sum_{\tau\in\mathfrak{S}_n}\operatorname{im}(\tau-1)\subset\ker(e_{1}),
$$

$$
I_{\bigwedge}^{n}(M)=\sum_{\tau\in\mathfrak{S}_n}\operatorname{im}(\tau-\operatorname{sgn}(\tau))\subset\ker(e_{\operatorname{sgn}});
$$

实际上仅取 $\tau=(i+i+1)$ 即可生成; 留意到上式对 $n=1$ 是平凡的. 另一方面, $1-e_{\chi}=\frac{1}{n!}\sum_{\tau}(1-\chi(\tau)^{-1}\tau)$ 的像即 $\ker(e_{\chi})$ 又包含于 $I_{\infty}^{n}(M)$ (取 $\chi=1,\sigma$, 此时 $\chi=\chi^{-1}$). 于是我们抵达以下结果.

定理 7.6.10 当 $n!\in R^{\times}$ 时 $\ker(e_{1})=I_{\mathrm{Sym}}^{n}$, $\ker(e_{\mathrm{sgn}})=I_{\Lambda}^{n}$, 因而有 $R$-模的同构

$$
e_{1}:T_{\text{Sym}}^{n}(M)\xrightarrow{\sim}\text{Sym}^{n}(M),
$$

$$
e_{\mathrm{sgn}}:T_{\wedge}^{n}(M)\longrightarrow\bigwedge^{n}(M).
$$

当 $R\supset\mathbb{Q}$ 时，对称代数与外代数作为 $R$-模可以嵌入 $T(M)$；对称（或反对称）张量的乘法在齐次元上转译为 $(x,y)\mapsto e_{1}^{\deg x+\deg y}(x\otimes y)$（或 $(x,y)\mapsto e_{\mathrm{sgn}}^{\deg x+\deg y}(x\otimes y)$），容或差一个约定俗成的因子，参看 [61, §2 (3.1)]。此时

$$
T^{2}(M)=\text{Sym}^{2}(M)\oplus\bigwedge^{2}(M),
$$

$$
x\otimes y=x\cdot y+x\wedge y,\quad x,y\in M.
$$

<!-- page 293 -->

# 7.7 牛刀小试: Grassmann 簇

令 $F$ 为域, $V$ 为有限维非零 $F$-向量空间. 置 $n:=\dim_{F}V$. 本节的目的是研究 $V$ 中的全体 $k$-维向量子空间 $W$ 构成的集合 $\mathbf{G}(k,V)$, 此处 $0\leq k\leq n$. 确切地说, 我们希冀对 $\mathbf{G}(k,V)$ 的元素得到方便的参数化, 并赋予合适的几何结构. 这些几何对象称为 Grassmann 簇, 它们在许多领域中都是必备工具, 譬如:

(a) 研究 $\mathbb{R}^{n}$ 的 $k$ 维闭子流形 $M$ (如光滑曲面): 各点切空间构成从 $M$ 到 $\mathbf{G}(k,\mathbb{R}^{n})$ 或其带定向版本的光滑映射, 称为 Gauss 映射, 它蕴藏了子流形几何的丰富信息.

(b) 同伦论中酉群 $\mathrm{U}(k)$ 的分类空间 $\mathbf{BU}(k)$ 可以构造为归纳极限 $\varinjlim_{n\geq k}\mathbf{G}(k,\mathbb{C}^{n})$. 定义 7.6.1 的外代数为处理这些问题提供了有力工具. 我们先端详一些简单的特例.

◇ 略去平凡的情形 $k=0,n$.

◇当 $k=1$ 时 $\mathbf{G}(1,V)$ 是 $V$ 中全体直线. 于是有双射

$$
(V\smallsetminus\{0\})/F^{\times}\xrightarrow{1:1}\mathbf{G}(1,V)F^{\times}\cdot v\mapsto Fv
$$

如此得到的对象称为射影空间 $\mathbb{P}(V)$. 我们知道 $\mathbb{P}(V)$ 具有良好的几何结构：取基以等同 $V$ 和 $F^{n+1}$ 并记 $\mathbb{P}^{n}:=\mathbb{P}(F^{n+1})$. 将 $(x_{0},\ldots,x_{n})\in F^{n+1}\setminus\{0\}$ 张成的直线记为 $(x_{0}:\cdots:x_{n})\in\mathbb{P}^{n}$, 那么 $\mathbb{P}^{n}=\bigcup_{i=0}^{n}U_{i}$, 其中 $U_{i}:=\{(x_{0}:\cdots:x_{n}):x_{i}\neq0\}$. 每一片 $U_{i}$ 里的元素都可以唯一地表作 $(x_{0}:\cdots:\frac{1}{i}:\cdots x_{n})$, 因而有双射 $\varphi_{i}:U_{i}\xrightarrow{\sim}F^{n}$. 进一步, 容易对 $i\neq i'$ 在 $U_{i}\cap U_{i'}$ 上验证

$$
\varphi_{i'}\circ\varphi_{i}^{-1}((x_{j})_{j\neq i})=\left(\frac{x_{j}}{x_{i'}}\right)_{j\neq i'}.
$$

当 $F=\mathbb{R},\mathbb{C}$ 时，立见坐标卡 $(U_{i},\varphi_{i})_{i=0}^{n}$ 赋予 $\mathbb{P}^{n}$ 微分流形或复流形的结构；对于一般的 $F$，可以用代数几何的语言说 $\mathbb{P}^{n}$ 构成 $F$ 上的代数簇。它们是几何学的基本对象，详细讨论可见 $[52,\S5.3]$.

◇ 向量空间的嵌入 $V\hookrightarrow V'$ 自然地诱导 $\mathbf{G}(k,V)\hookrightarrow\mathbf{G}(k,V')$; 作为特例, $\mathbb{P}(V)\hookrightarrow\mathbb{P}(V')$.

给定 $k$ 维子空间 $W$ 相当于在对偶空间 $V^{\vee}=\mathrm{Hom}_{F}(V,F)$ 中给定 $n-k$ 维子空间 $W^{\perp}:=\{\check{v}\in V^{\vee}:\check{v}|_{W}=0\}$, 故有自然双射

$$
\mathbf{G}(k,V)\simeq\mathbf{G}(n-k,V^{\vee}).
$$

<!-- page 294 -->

特别地, $\mathbf{G}(n-1,V)$ 可以等同于射影空间 $\mathbb{P}(V^{\vee})$.

定义–定理 7.7.1 (Plücker 嵌入) 给定 $V,k$ 如上, 则下式给出良定的单射

$$
\psi:\mathbf{G}(k,V)\longrightarrow\mathbb{P}(\bigwedge^{k}V)
$$

$$
W\longmapsto F^{\times}\cdot w_{1}\wedge\cdots\wedge w_{k}=\bigwedge^{k}W\smallsetminus\{0\}
$$

其中 $w_{1},\ldots,w_{k}$ 是 $W$ 的任意一组基.

证明 先说明 $\psi$ 良定: 不妨任选子空间 $U$ 使得 $V=U\oplus W$, 推论 7.6.8 断言对任意 $h$ 皆有线性同构

$$
\bigoplus_{a+b=h}(\bigwedge^{a}U\otimes\bigwedge^{b}W)\xrightarrow{\sim}\bigwedge^{h}V
$$

$$
\eta\otimes\xi\longmapsto\eta\wedge\xi.
$$

取 $h=k$，于是推论 7.6.9 确保 $w_{1}\wedge\cdots\wedge w_{k}$ 是直和项 $(a,b)=(0,k)$ 里的非零元，张成直线 $\bigwedge^{k}W$. 命 $F^{\times}\Lambda:=\psi(W)$. 先前的观察 $\wedge:\bigwedge U\otimes\bigwedge W\to\bigwedge V$ 蕴涵

$$
W=\{v\in V:v\wedge\Lambda=0\}\tag{7.11}
$$

借此可从 $\psi(W)$ 读出 $W$.

凭嵌入 $\psi$ 还不足以彰显 $\mathbf{G}(k,V)$ 的几何性质, 我们欲尽可能精确地刻画 $\psi$ 的像. 为此就必须对外代数有更深入的理解. 回忆 $V^{\vee}$ 是 $V$ 的对偶空间. 记 $\langle\cdot,\cdot\rangle:V^{\vee}\times V\to F$ 为自然配对.

定义-定理 7.7.2 存在唯一的线性映射 $\iota:V^{\vee}\to\operatorname{End}_{F}(\bigwedge V)$ 满足以下性质:

$$
\iota(\check{v})(v)=\langle\check{v},v\rangle,\quad v\in V=\bigwedge^{1}V,
$$

$$
\iota(\check{v})(\xi\wedge\eta)=\iota(\check{v})(\xi)\wedge\eta+(-1)^{\deg\xi}\xi\wedge\iota(\check{v})(\eta),
$$

其中 $\xi,\eta\in\bigwedge V$ 是外代数中的齐次元；因此对每个 $h$ 皆有 $\iota(\check{v})(\bigwedge^{h+1}V)\subset\bigwedge^{h}(V)$.

证明 显然这样的 $\iota$ 是唯一的, 它必满足

$$
\iota(\check{v})(v_{0}\wedge\cdots\wedge v_{h})=\sum_{i=0}^{k}(-1)^{i}v_{0}\wedge\cdots\wedge\langle\check{v},v_{i}\rangle\wedge\cdots\wedge v_{h}
$$

其中 $v_{0},\ldots,v_{h}\in V$. 反之, 要验证这确实给出良定的 $\iota(\check{v})\in\operatorname{Hom}_{F}(\bigwedge^{h+1}V,\bigwedge^{h}V)$, 仅

<!-- page 295 -->

须回顾 $\bigwedge V$ 在定义 7.6.1 中的构造. 细节留给有兴趣的读者.

为了具体地了解 $\iota$，且取定一组基 $v_{1},\ldots,v_{n}$，并令 $\check{v}_{1},\ldots,\check{v}_{n}$ 为 $V^{\vee}$ 的对偶基。因此 $\bigwedge^{k}V$ 有一组基形如 $\{v_{i_1}\wedge\cdots\wedge v_{i_k}:1\leq i_{1}<\cdots<i_{l}\leq n\}$。不妨考虑 $\check{v}=\check{v}_{1}$ 的情形，以上刻画立刻给出

$$
\iota(\check{v}_{1})(v_{i_1}\wedge\cdots\wedge v_{i_k})=\begin{cases}v_{i_2}\wedge\cdots\wedge v_{i_k},&i_{1}=1\\0,&i_{1}>1.\end{cases}\tag{7.12}
$$

职是之故，$\iota$ 也叫外代数的缩并运算．迭代施行缩并以对任意 $\check{v}_{1},\ldots,\check{v}_{r}\in V^{\vee}$ 得到 $\iota(\check{v}_{1})\cdots\iota(\check{v}_{r})\in\mathrm{End}_{F}(\bigwedge V)$，易见这对 $(\check{v}_{1},\ldots,\check{v}_{r})$ 是多重线性的，进一步还能证明它诱导出

$$
\bigwedge^{r}(V^{\vee})\to\operatorname{End}_{F}(\bigwedge V).\tag{7.13}
$$

快速推导 (7.13) 的一种办法是不失一般性设 $\check{v}=\check{v}_{1}$ 一如 (7.12) 的情形, 由之立见 $\iota(\check{v})\iota(\check{v})=0$; 再回顾定义 7.6.1 的构造便知此已足够.

转回 Plücker 嵌入. 对任意之 $F^{\times}\Lambda\in\mathbb{P}(\bigwedge^{k}V)$, 我们先为问题 $\psi(W)\stackrel{?}{=}F^{\times}\Lambda$ 找出一个最优逼近解 $W$.

引理 7.7.3 设 $1\leq k\leq n$ 而 $\Lambda\in\bigwedge^{k}V$ 非零，定义 $W\subset V$ 为所有 $\{\iota(\Xi)\Lambda:\Xi\in\Lambda^{k-1}(V^{\vee})\}$ 生成的子空间。则对任意子空间 $W_{0}\subset V$ 皆有

$$
\Lambda\in\operatorname{im}\left[\bigwedge^{k}W_{0}\to\bigwedge^{k}V\right]\iff W_{0}\supset W.
$$

特别地, 取 $W_{0}=W$ 可得 $\dim W\geq k$, 而且 $\dim W=k$ 蕴涵 $\psi(W)=F^{\times}\Lambda$.

证明 对给定的 $W_{0}$ 取 $U$ 使得 $V=U\oplus W_{0}$, 相应地 $V^{\vee}=U^{\vee}\oplus W_{0}^{\vee}$. 仍有分解

$$
\wedge:\bigoplus_{a+b=k}(\bigwedge^{a}U\otimes\bigwedge^{b}W_{0})\xrightarrow{\sim}\bigwedge^{k}V.
$$

因此 $\Lambda\in\operatorname{im}[\bigwedge^{k}W_{0}\to\bigwedge^{k}V]$ 的充要条件是 $\Lambda$ 对 $a>0$ 的分量皆为零. 无妨取定

$$
\underbrace{u_{1},\ldots,u_{n-r}}_{U\text{ 的基}},\underbrace{w_{1},\ldots,w_{r}}_{W_0\text{ 的基}}.
$$

倘若 $\Lambda$ 对某个 $a>0$ 有非零分量, 譬如说按基底展开后

$$
u_{1}\wedge\cdots\wedge u_{i_a}\wedge w_{i_{a+1}}\wedge\cdots\wedge w_{i_k}
$$

<!-- page 296 -->

的系数非零, 那么用 $\Xi:=\check{u}_{2}\wedge\cdots\wedge\check{w}_{i_k}$ (取对偶基) 对 $\Lambda$ 缩并, 从 (7.12) 知结果是 $u_{1}$ 的非零倍数, 故 $W\not\subset W_{0}$. 反过来说, 假若 $\Lambda\in\bigwedge^{k}W_{0}$, 那么它无论如何缩并都仍在 $\bigwedge^{\leq k}W_{0}$ 中, 故 $W\subset W_{0}$. 断言的最后一条性质归因于 $\dim W=k\implies\dim\bigwedge^{k}W=1$. $\square$

引理 7.7.4 对非零元 $\Lambda\in\bigwedge^{k}V$ 定义 $W$ 如上, 并定义 $W':=\{w\in W:w\wedge\Lambda=0\}$, 则

$$
F^{\times}\cdot\Lambda\in\text{im}(\psi)\iff W'=W;
$$

当条件成立时 $\psi(W)=F^{\times}\cdot\Lambda$.

证明 假如 $F^{\times}\cdot\Lambda=\psi(W_{0})$，则 $\dim_{F}W_{0}=k$ 而且引理 7.7.3 给出 $W_{0}\supset W$，配合 $\dim_{F}W\geq k$ 遂有 $W_{0}=W$；由先前的观察 (7.11) 立见 $W'=W$。反之假设 $W'=W$，由于双线性型

$$
\wedge:\bigwedge^{\dim W-k}W\otimes\bigwedge^{k}W\to\bigwedge^{\dim W}W
$$

非退化 (应用推论 7.6.9) 而 $\Lambda\in\bigwedge^{k}W\smallsetminus\{0\}$, 故唯一的可能是 $\dim W=k$; 于是引理 7.7.3 蕴涵 $F^{\times}\Lambda=\psi(W)$. $\square$

条件 $W'=W$ 等价于 $(\iota(\Xi)\Lambda)\wedge\Lambda=0$ 对所有 $\Xi\in\bigwedge^{k-1}(V^{\vee})$ 皆成立. 我们于是得到 $\mathbf{G}(k,V)\hookrightarrow\mathbb{P}(\bigwedge^{k}V)$ 的定义方程组如下.

定理 7.7.5 (Plücker 关系式) Plücker 嵌入 $\psi:\mathbf{G}(k,V)\hookrightarrow\mathbb{P}(\bigwedge^{k}V)$ 的像等于齐次二次函数族

$$
f_{\Xi}:\bigwedge^{k}V\longrightarrow\bigwedge^{k+1}V
$$

$$
\Lambda\longmapsto(\iota(\Xi)\Lambda)\wedge\Lambda,\quad\Xi\in\bigwedge^{k-1}(V^{\vee})
$$

的共同零点.

齐次条件蕴涵零点集对拉伸不变, 故定义出 $\mathbb{P}(\bigwedge^{k}V)$ 的子集; 取基将 $f_{\Xi}$ 的值按分量展开, 可进一步将 $\mathrm{im}(\psi)$ 的定义方程组写成一族二次齐次多项式. 用代数几何的语言说, $\psi$ 将 $\mathbf{G}(k,V)$ 嵌入为射影代数簇.

以 $k=2$ 的情形为例, 并假设 $2\in F^{\times}$, 缩并的性质蕴涵 $(\iota(\Xi)\Lambda)\wedge\Lambda=\frac{1}{2}\iota(\Xi)(\Lambda\wedge\Lambda)$; 以 (7.12) 计算缩并可知 Plücker 关系式化为 $\Lambda\wedge\Lambda=0$. 进一步假设 $\dim V=4$, 取定基 $e_{1},\ldots,e_{4}$ 并使用坐标 $\Lambda=\sum_{i<j}\lambda_{ij}e_{i}\wedge e_{j}$, 直接计算可得 Plücker 关系式为

$$
\lambda_{12}\lambda_{34}-\lambda_{13}\lambda_{24}+\lambda_{14}\lambda_{23}=0.
$$

从几何观点看, 这说明 $\mathbf{G}(2,V)$ 嵌入为 $\mathbb{P}(\bigwedge^{2}V)\simeq\mathbb{P}^{5}$ 中的二次超曲面, 它们是经典代数几何中饶富兴味的对象.

<!-- page 297 -->

# 7.8 行列式, 迹, 判别式

令 $R$ 为交换环, 今后记 $\otimes:=\otimes_{R}$.

先设 $E$ 是秩 $n$ 自由 $R$-模, $n\in\mathbb{Z}_{\geq0}$. 推论 7.6.9 确保 $\bigwedge^{\max}(E):=\bigwedge^{n}(E)$ 是秩一自由 $R$-模, 其自同态必为纯量乘法 $x\mapsto rx$ 的形式 ($r\in R$ 唯一确定), 因而环 $\mathrm{End}_{R}(\bigwedge^{\max}(E))$ 可以等同于 $R$.

定义 7.8.1 设 $E$ 是有限秩自由 $R$-模. 对于 $\varphi\in\operatorname{End}_{R}(E)$, 从函子性导出的同态记为 $\det(\varphi)\in\operatorname{End}_{R}(\bigwedge^{\max}(E))=R$.

一旦取定 $E$ 的基 $x_{1},\ldots,x_{n}$ 并设 $\varphi(x_{j})=\sum_{i=1}^{n}x_{i}a_{ij}$，根据命题 7.6.5 和反交换多重线性映射的性质，可见

$$
(\det\varphi)(x_{1}\wedge\cdots\wedge x_{n})=\varphi(x_{1})\wedge\cdots\wedge\varphi(x_{n})=\underbrace{\sum_{1\leq j_1,\ldots,j_n\leq n}}_{\text{相异}}a_{j_11}a_{j_22}\cdots a_{j_nn}x_{j_1}\wedge\cdots\wedge x_{j_n}(\text{置 }\sigma(i)=j_{i})=\sum_{\sigma\in S_n}\text{sgn}(\sigma)a_{\sigma(1)1}\cdots a_{\sigma(n)n}x_{1}\wedge\cdots\wedge x_{n}.\tag{7.14}
$$

定义 $R$ 上矩阵 $A:=(a_{ij})_{i,j}$ 的行列式为 $R$ 的元素

$$
\det A:=\sum_{\sigma\in\mathfrak{S}_n}\operatorname{sgn}(\sigma)a_{\sigma(1)1}\cdots a_{\sigma(n)n},\tag{7.15}
$$

因而 $\det\varphi$ 等同于 $\det A$, 兼容于线性代数中习见的定义. 且看如何从这个视角简洁地推导行列式的基本性质, 适用于任意交换环 $R$.

定理 7.8.2 取定自由 $R$-模 $E$ 的基 $x_{1},\ldots,x_{n}$, 并利用 §6.3 的结果将 $\mathrm{End}_{R}(E)$ 的元素等同于 $M_{n}(R)$ 的元素. 对每个 $A\in M_{n}(R)$ 定义其伴随矩阵为

$$
A^{\vee}:=(A_{ji})_{\substack{1\leq i\leq n\\1\leq j\leq n}},\quad A_{ij}:=(-1)^{i+j}M_{ij}
$$

其中 $M_{ij}\in R$ 是从 $A$ 去掉第 $i$ 个横行及第 $j$ 个竖列所得矩阵的行列式, 又称余子式.

(i) 对 $\varphi,\psi\in\operatorname{End}_{R}(M)$ 恒有 $\det(\varphi\psi)=\det(\varphi)\det(\psi)$, 而且 $\det(\operatorname{id}_{E})=1$.

(ii) 矩阵转置 $A\mapsto{}^{t}A$ 不改变行列式.

(iii) 伴随矩阵满足 $AA^{\vee}=\det(A)\cdot1_{n}=A^{\vee}A$.

<!-- page 298 -->

(iv) 自同态 $\varphi\in\operatorname{End}_{R}(E)$ 可逆当且仅当 $\det\varphi\in R^{\times}$, 此时相应的矩阵 $A$ 满足 $A^{-1}=(\det A)^{-1}A^{\vee}$.

证明 (i) 源自 $\bigwedge^{n}(\cdot)$ 的函子性. (ii) 则是 (7.15) 与 $\operatorname{sgn}(\sigma)=\operatorname{sgn}(\sigma^{-1})$ 的直接推论. 重点在于 (iii). 由于转置颠倒乘法顺序, 基于 (ii) 和容易的等式 $(^{t}A)^{\vee}=^{t}(A^{\vee})$, 仅须证明 $A^{\vee}A=\det(A)\cdot1_{n}$ 即足.

设 $A=(a_{ij})_{i,j}$ 对应于 $\varphi\in M_{n}(R)$. 在 $\bigwedge^{n}E$ 中展开

$$
\det\varphi(x_{1}\wedge\cdots\wedge x_{n})=\sum_{i=1}^{n}x_{i}a_{i1}\wedge[\varphi(x_{2})\wedge\cdots\wedge\varphi(x_{n})].
$$

注意到 $x_{i}\wedge\cdots\wedge x_{i}=0$，故右式的 $[\cdots]$ 展开后含 $x_{i}$ 的部分无所贡献，其计算化为求

$$
R^{\oplus(n-1)}\xrightarrow{\text{分量 1 为零}}\underbrace{R^{\oplus n}}_{=E}\xrightarrow{\varphi}R^{\oplus n}\xrightarrow{\text{舍去分量 }i}R^{\oplus(n-1)}
$$

的行列式, 亦即 $M_{i1}$. 于是

$$
\det\varphi(x_{1}\wedge\cdots\wedge x_{n})=\sum_{i=1}^{n}a_{i1}x_{i}\wedge(M_{i1}x_{1}\wedge\cdots\widehat{x_{i}}\cdots\wedge x_{n})
$$

其中 $\widehat{x}_{i}$ 代表移除该项. 让 $x_{i}$ 归位后得到 $\sum_{i}(-1)^{i+1}M_{i1}a_{i1}x_{1}\wedge\cdots\wedge x_{n}$. 这就说明 $A^{\vee}A$ 的 $(1,1)$ 项等于 $\det A$. 同理可证 $A^{\vee}A$ 的每个对角元都是 $\det A$.

接着证明 $A^{\vee}A$ 的第 $(i,j)$ 项 $\sum_{k}(-1)^{i+k}M_{ki}a_{kj}$ 在 $i\neq j$ 时为零。观察到它与 $A$ 的第 $i$ 个竖列无关，因此不妨设 $A$ 的第 $i,j$ 列相同，即 $a_{ki}=a_{kj}$，那么上式也等于 $A^{\vee}A$ 的第 $(i,i)$ 项即 $\det A$。然而对应 $A$ 之自同态 $\varphi$ 的像落在一个由 $n-1$ 个元素生成的子模 $E'\subset E$ 中。于是有分解 $\bigwedge^{n}E\underbrace{\to\bigwedge^{n}E'}_{\bigwedge^{n}\varphi}\to\bigwedge^{n}E$，推论 7.6.9 蕴涵中项为零，故 $\det\varphi=0$。

最后证 (iv): 若 $\varphi$ 可逆, 则 (i) 蕴涵 $\det\varphi\in R^{\times}$; 若 $\det\varphi\in R^{\times}$, 则 (iii) 具体给出对应矩阵 $A$ 之逆. $\square$

对任何 $R$-模 $E$, 令 $E^{\vee}:=\operatorname{Hom}_{R}(E,R)$, 则有良定的 $R$-模同态

$$
\begin{array}{c}R\longleftarrow E^{\vee}\otimes E\longrightarrow\operatorname{End}_{R}(E)\\f(x)\longleftarrow f\otimes x\longmapsto[v\mapsto f(v)x].\end{array}\tag{7.16}
$$

设 $E$ 为自由模, 且 $n:=rk_{R}(E)$ 有限. 引理 6.3.5 及其上关于矩阵的讨论表明此时 $E^{\vee}$ 也是秩 $n$ 自由模, 而在 (7.16) 中 $E^{\vee}\otimes E\to\operatorname{End}_{R}(E)$. 实际上, 一旦取定 $E$ 的基

<!-- page 299 -->

$x_{1},\ldots,x_{n}$, 并且定义

$$
\check{x}_{i}:a_{1}x_{1}+\cdots+a_{n}x_{n}\longmapsto a_{i},\quad1\leq i\leq n
$$

则 $\{\check{x}_{1},\ldots,\check{x}_{n}\}$ 为 $E^{\vee}$ 的基 (称为对偶基), 因而导出三向对应:

![](../images/0d609ada20937cefcdd4d3d0.png)

类似于向量空间的情形, 无须选基也能对 $\varphi\in\operatorname{End}_{R}(M)$ 定义下述对象:

◇ 行列式 $\det(\varphi)\in R$: 业已于定义 7.8.1 探讨;

◇迹 $\operatorname{Tr}(\varphi)\in R$: 它无非是 $\varphi$ 在 (7.16) 下按模同态 $\operatorname{End}_{R}(M)\to E^{\vee}\otimes E\to R$ 得到的像; 从矩阵观点看就是寻常的 $\operatorname{Tr}(A)=\sum_{i=1}^{n}a_{ii}$.

◇ 特征多项式 $\operatorname{char}(\varphi,X):=\det(X\cdot\mathrm{id}-\varphi)\in R[X]$, 以 $X$ 为变元; 这里将 $\varphi$ 等同于 $\operatorname{End}_{R[X]}(M\otimes_{R}R[X])$ 中相应的元素.

需要突出 $E$ 或 $R$ 的地位时, 就写作 $\det_{R}(\varphi|E)$, $\operatorname{Tr}_{R}(\varphi|E)$, $\operatorname{char}_{R}(\varphi|E)$. 对任意 $\varphi,\psi\in\operatorname{End}_{R}(E)$, 我们有

$$
\det(\varphi\psi)=\det(\varphi)\det(\psi),\quad\det(\mathrm{id}_{E})=1,\quad\det(0)=0
$$

$$
\det(r\varphi)=r^{\operatorname{rk}_R(E)}\det(\varphi),\quad r\in R,
$$

$$
\mathrm{Tr}(r\varphi+s\psi)=r\cdot\mathrm{Tr}(\varphi)+s\cdot\mathrm{Tr}(\varphi),\quad r,s\in R,
$$

$$
\text{Tr}(1)=\text{rk}_{R}(E).
$$

以下考虑一个 $R$-代数 $A$，并假设 $A$ 是有限秩 $n$ 的自由 $R$-模.

定义 7.8.3 对如上的 $A$ 和 $a\in A$, 定义 $R$-模自同态 $m_{a}\in\operatorname{End}_{R}(A)$ 为左乘 $x\mapsto ax$, 并定义迹 $\operatorname{Tr}_{A|R}(a)$, 范数 $\operatorname{N}_{A|R}(a)$ 和特征多项式 $\operatorname{char}_{A|R}(a,X)$ 为

$$
\mathrm{Tr}_{A|R}(a):=\mathrm{Tr}(m_{a}),
$$

$$
\mathrm{N}_{A|R}(a):=\det(m_{a}),
$$

$$
\begin{aligned}\text{char}_{A|R}(a,X)&:=\text{char}(m_{a},X)=\det_{R[X]}(m_{X-a}\mid A[X])\\&=\text{N}_{A[X]|R[X]}(X-a).\quad(\because A[X]\simeq A\otimes_{R}R[X])\end{aligned}
$$

<!-- page 300 -->

由于 $a\mapsto m_{a}$ 是代数同态 $A\to\operatorname{End}_{R}(A)$, 行列式 (或迹) 是从 $A$ 到 $R$ 的乘法幺半群 (或加法群) 的同态. 本节的重点是建立行列式与迹的传递性.

引理 7.8.4 设 $A$ 为交换 $R$-代数, $E$ 为自由 $A$-模. 若 $A$ 视为 $R$-模为自由模, 则 $E$ 视为 $R$-模也是自由的. 取定 $E$ 在 $A$ 上的基 $(e_{i})_{i\in I}$ 和 $A$ 在 $R$ 上的基 $(a_{j})_{j\in J}$, 则 $(a_{j}e_{i})_{(i,j)\in I\times J}$ 构成 $E$ 在 $R$ 上的基; 因而 $\operatorname{rk}_{R}(E)=\operatorname{rk}_{R}(A)\operatorname{rk}_{A}(E)$.

证明 每个 $e\in E$ 都能唯一表成 $A$-线性组合 $\sum_{i}u_{i}e_{i}$，而每个 $u_{i}$ 又能唯一表成 $R$-线性组合 $\sum_{j}r_{ij}a_{j}$，因此 $(a_{j}e_{i})_{i,j}$ 确实构成 $R$-模 $E$ 的基：每个 $e$ 都有唯一表法 $e=\sum_{i,j}r_{ij}a_{j}e_{i}$.

定理 7.8.5 设 $A$ 为交换 $R$-代数, 同时是有限秩自由 $R$-模, 而 $E$ 为一个有限秩自由 $A$-模. 将给定的 $\varphi\in\mathrm{End}_{A}(E)$ 看作 $\mathrm{End}_{R}(E)$ 的元素, 则

$$
\text{Tr}_{R}(\varphi)=\text{Tr}_{A|R}(\text{Tr}_{A}(\varphi)),\quad\text{N}_{R}(\varphi)=\text{N}_{A|R}(\det_{A}(\varphi)),
$$

$$
\text{char}(\varphi,X)=\text{N}_{A[X]|R[X]}(\text{char}_{A}(\varphi,X)).
$$

证明 取定 $E$ 的 $A$-基 $e_{1},\ldots,e_{n}$ 和 $A$ 的 $R$-基 $a_{1},\ldots,a_{m}$. 先将 $\varphi$ 透过 $\varphi(e_{i})=\sum_{k=1}^{n}c_{ik}e_{k}$ 等同于矩阵 $(c_{ik})_{1\leq i,k\leq n}\in M_{n}(A)$. 那么

$$
\varphi(a_{j}e_{i})=a_{j}\varphi(e_{i})=\sum_{k=1}^{n}a_{j}c_{ik}e_{k}.
$$

而 $a_{j}c_{ik}=m_{c_{ik}}(a_{j})$ 可进一步按 $R$-基 $a_{1},\ldots,a_{m}$ 展开；当 $j$ 变动，其系数无非是对应到 $m_{c_{ik}}\in\mathrm{End}_{R}(A)$ 的 $m$-阶方阵。如果将 $\varphi$ 透过 $R$-基 $\{a_{j}e_{i}\}_{i,j}$ 以矩阵表示，结果可以视为 $R$-上由 $m\times m$-分块构成的 $nm$-阶方阵，第 $(i,k)$ 个分块正是 $m_{c_{ik}}$ 对应的方阵。既然 $A$ 交换，这 $n^{2}$ 个分块对乘法对乘法两两交换。关于迹和范数的等式遂化约到线性代数的引理 7.8.8，至于 $\mathrm{char}(\varphi,X)$ 则可化约为范数情形。

推论 7.8.6 设 $A$-代数 $B$ 同时也是有限秩自由 $A$-模, 那么任意 $b\in B$ 皆满足

$$
\mathrm{Tr}_{B|R}(b)=\mathrm{Tr}_{A|R}(\mathrm{Tr}_{B|A}(b)),\quad\mathrm{N}_{B|R}(b)=\mathrm{N}_{A|R}(\mathrm{N}_{B|A}(b)),\quad\mathrm{char}_{B|R}(b,X)=\mathrm{N}_{A[X]|R[X]}(\mathrm{char}_{B|A}(b,X)).
$$

证明 在定理 7.8.5 中以 $B$ 代 $E$ 即可.

定义 7.8.7 设 $A$ 为 $R$-代数, 作为 $R$-模有基 $x_{1},\ldots,x_{n}$, 定义相应的判别式为

$$
d(x_{1},\ldots,x_{n}):=\det_{R}(\text{Tr}_{A|R}(x_{i}x_{j}))_{1\leq i,j\leq n}\in R.
$$

对称 $R$-双线性型 $(x,y)\mapsto\mathrm{Tr}_{A|R}(xy)$ 称为 $A$ 的迹型式. 不同的基 $x_{i}$, $y_{j}$ 由 $T=$

<!-- page 301 -->

$(t_{ij})_{i,j}\in\{M\in M_{n}(R):\det(M)\in R^{\times}\}$ 透过 $y_{i}=\sum_{j}t_{ij}x_{j}$ 联系. 易见

$$
d(y_{1},\ldots,y_{n})=\det(T)^{2}d(x_{1},\ldots,x_{n})
$$

因而 $d_{A}:=d(x_{1},\ldots,x_{n})\mod{R}^{\times2}\in R/R^{\times2}$ 仅和代数 $A$ 有关, 称作 $A$ 的判别式; 特别地, $d_{A}$ 在 $R$ 中生成的主理想良定, 称为判别式理想. 迹型式和由此派生的判别式都是代数 $A$ 的有用不变量.

现在来补全定理 7.8.5 的证明.

引理 7.8.8 设为交换环 $R$ 上的 $nk$-阶方阵 $X$ 用 $k\times k$-分块表示为

$$
X=\begin{pmatrix}a_{11}&\cdots&a_{1n}\\\vdots&\ddots&\vdots\\a_{n1}&\cdots&a_{nn}\end{pmatrix},\quad a_{ij}\in M_{k}(R)
$$

其中每个 $a_{ij}$ 同属于 $M_{k}(R)$ 的某个交换子代数 $A$. 如视 $X$ 为 $M_{n}(A)$ 的元素, 得到的迹与行列式分别记为 $\operatorname{Tr}_{A}(X)$ 和 $\det_{A}(X)$, 以下也看作 $M_{k}(R)$ 的元素; 另记 $R$ 上矩阵代数的迹和行列式为 $\operatorname{Tr}_{R}$ 和 $\det_{R}$, 则

$$
\mathrm{Tr}_{R}(X)=\mathrm{Tr}_{R}(\mathrm{Tr}_{A}(X)),
$$

$$
\det_{R}(X)=\det_{R}(\det_{A}(X)).
$$

证明 (Bourbaki [3, III.112]) 迹的情形甚明显, 以下用经典的矩阵打洞技巧处理行列式情形. 首先 $n=1$ 的情形是自明的, 以下设 $n\geq2$. 为 $R$ 添上形式变元 $Z$ (不妨看作对 $X$ 的微扰), 表 $X+Z$ 为 $A[Z]$ 上的 $n\times n$ 方阵 $(\nu_{ij})_{i,j}$. 因为 $A$ 交换, 可在 $M_{n}(A[Z])$ 中取 $X+Z$ 的伴随矩阵 $(X+Z)^{\vee}=(\check{\nu}_{ij})_{1\leq i,j\leq n}$. 这样的目的是得到 $A[Z]$ 上的矩阵等式:

$$
U:=\begin{pmatrix}\check{\nu}_{11}&0&\cdots&0\\\check{\nu}_{12}&1&\cdots&0\\\vdots&0&1&\cdots\\\check{\nu}_{1n}&0&\cdots&1\end{pmatrix},\quad Q:=\begin{pmatrix}\nu_{22}&\cdots&\nu_{2n}\\\vdots&\ddots&\\\nu_{n2}&\cdots&\nu_{nn}\end{pmatrix}
$$

<!-- page 302 -->

满足

$$
(X+Z)U=\begin{pmatrix}\det_{A[Z]}(X+Z)&\nu_{12}&\cdots&\nu_{1n}\\0&\nu_{22}&\cdots&\nu_{2n}\\\vdots&\vdots&\ddots&\\0&\nu_{n2}&\cdots&\nu_{nn}\end{pmatrix}=\begin{pmatrix}\det_{A[Z]}(X+Z)&*\\0&Q\end{pmatrix};
$$

视之为 $R[Z]$ 上的分块矩阵, 则分块矩阵的乘法说明上式仍成立. 行列式的运算规律旋即给出

$$
\det_{R[Z]}(X+Z)\cdot\det_{R[Z]}(U)=\det_{R[Z]}\left(\det_{A[Z]}(X+Z)\right)\cdot\det_{R[Z]}(Q),
$$

$$
\det_{R[Z]}(U)=\det_{R[Z]}(\check{\nu}_{11})
$$

递归地假设 $\det_{R[Z]}(Q)=\det_{R[Z]}(\det_{A[Z]}(Q))$，而 $A[Z]$ 上的伴随矩阵的定义表明 $\det_{A[Z]}(Q)=\check{\nu}_{11}$。如能在以上第一条等式两边消去 $\det_{R[Z]}(\check{\nu}_{11})$，则

$$
\det_{R[Z]}(X+Z)=\det_{R[Z]}\left(\det_{A[Z]}(X+Z)\right),
$$

代入 $Z=0$ 即得所求 $\det_{R}(X)=\det_{R}(\det_{A}(X))$. 然而按 $\nu_{ij}$ 的定义, $\det_{R[Z]}(\check{\nu}_{11})=\det_{R[Z]}(Q)$ 是 $Z$ 的 $(n-1)k$ 次首一多项式, 故确实可以消去. 明所欲证. $\square$

# 习题

1. 设 $M$ 为交换环 $R$ 上的模, 定义 $R$-模 $D(M):=R\oplus M$ 并赋予乘法 $(r,m)(r',m')=(rr',rm'+r'm)$. 证明 $D(M)$ 成为 $R$-代数.

2. 以显式给出 $\mathbb{C}$-代数的同构 $\mathbb{C}\underset{\mathbb{R}}{\otimes}\mathbb{C}\to\mathbb{C}\oplus\mathbb{C}$.

3. 验证 (5.13) 定义的 $\mathfrak{o}_{D}$ 恰是 $\mathbb{Q}(\sqrt{D})$ 中的代数整数集.

4. 设 $R$ 为交换整环, 令 $K=\text{Frac}(R)$ 为其分式域. 元素 $x\in K$ 称为殆整的, 如果存在非零元 $u\in R$ 使得对所有 $n\geq1$ 都有 $ux^{n}\in R$; 显然 $R$ 的元素皆殆整. 证明

◇K中所有殆整元构成一个子环;

◇ 若 $x\in K$ 在 $R$ 上整, 则 $x$ 是殆整的;

◇ 当 $R$ 是 Noether 环时 (定义 6.10.1), 殆整元都是整元. 提示 此时 $R[x]$ 是 $u^{-1}R$ 的子模.

![](../images/6a9c581f1b47c451f631d78c.png)

<!-- page 303 -->

5. 本题所论的代数可以是非结合代数, 这相当于在定义 7.1.6 中省去乘法结合律, 但仍要求存在幺元. 取定域 $F$ 并考虑有限维 $F$-代数 $A$. 定义结合子

$$
(x,y,z):=(xy)z-x(yz),\quad x,y,z\in A.
$$

若 $(x,x,y)=0=(x,y,y)$ 恒成立, 则称 $A$ 是交错代数. 若 $\pi\in\operatorname{End}_{F}(A)$ 满足 $\pi(xy)=\pi(y)\pi(x)$, $\pi(1_{A})=1_{A}$ 和 $\pi^{2}=\operatorname{id}_{A}$, 则称之为对合.

(i) 证明结合子对每个变元都是线性的; 当 $A$ 为交错代数时, 证明 $(x,y,z)=-(y,x,z)$ 和 $(x,y,z)=-(x,z,y)$.

(ii) 设对合 $x\mapsto\bar{x}$ 满足 $t(x):=x+\bar{x}\in F\cdot1_{A}$ 和 $n(x):=\bar{x}x=x\bar{x}\in F\cdot1_{A}$, 则任意 $x\in A$ 都满足二次方程 $x^{2}-t(x)x+n(x)1_{A}=0$.

(iii) 设 $A$ 交错并考虑对合如上, 证明 $(xy)\bar{y}=n(y)x$, $\bar{x}(xy)=n(x)y$ 以及 $n(xy)=n(x)n(y)$. 提示 对于最后一条, 将 $n(xy)$ 改写为 $((xy)\bar{y})\bar{x}-(xy,\bar{y},\bar{x})=n(x)n(y)-(\bar{x},xy,\bar{y})$, 问题归结为证 $(\bar{x},xy,\bar{y})=0$.

(iv) 设 $A$ 为 $F$-代数, $n:A\to F$ 是满足 $n(xy)=n(x)n(y)$ 之二次映射, 这意谓 $n$ 满足 $n(tx)=t^{2}n(x)$ ($t\in F$) 而 $B(x,y):=n(x+y)-n(x)-n(y)$ 是对称双线性型. 证明

$$
B(xy,xy')=n(x)B(y,y')=B(yx,y'x),
$$

$$
B(xy',x'y)+B(xy,x'y')=B(x,x')B(y,y');
$$

在上一小题的假设下，证明 $B(xy,z)=B(y,\bar{x}z)=B(x,z\bar{y})$. （提示）此时 $t(x)=B(1,x)$ 而 $\bar{x}=t(x)1_{A}-x$，对 $y$ 亦然.

6. 本题仍容许非结合代数. 设 $A$ 为域 $F$ 上的有限维代数, 并给定对合 $\pi:A\to A$ 满足于

$$
x+\pi(x)\in F\cdot1_{A},\quad x\pi(x)=\pi(x)x\in F\cdot1_{A}
$$

置 $t(x),n(x)$ 如上题，并假设 $B_{n}(x,y):=n(x+y)-n(x)-n(y)$ 非退化：

$$
B_{n}(x,-)=0\iff x=0\iff B_{n}(-,x)=0,\quad x\in A;
$$

定义 Cayley-Dickson 代数 $\text{CD}(A,\lambda):=A\oplus vA$，其中 $v$ 仅是符号，乘法定为

$$
(a+vb)\cdot(a'+vb')=aa'+\lambda b'\pi(b)+v(\pi(a)b'+a'b).
$$

定义 $N(a+vb)=n(a)-\lambda n(b)$, $\Pi(a+vb)=\pi(a)-vb$.

(i) 证明 $\mathrm{CD}(A,\lambda)$ 是 $F$-代数, 它以 $1:=1_{A}+v\cdot0$ 为幺元, 包含 $A$ 作为子代数.

(ii) 证明 $\Pi$ 是 $\mathrm{CD}(A,\lambda)$ 的对合, 并且对每个 $x\in\mathrm{CD}(A,\lambda)$ 皆有

$$
T(x):=x+\Pi(x)\in F\cdot1,\quad N(x)=x\Pi(x)=\Pi(x)x\in F\cdot1;
$$

<!-- page 304 -->

(iii) 我们有

$\mathrm{CD}(A,\lambda)$ 交错 $\Longleftrightarrow A$ 结合,

$\mathrm{CD}(A,\lambda)$ 结合 $\iff A$ 交换,

$\mathrm{CD}(A,\lambda)$ 交换 $\iff A=F$.

提示 对于第一个 $\implies$, 从 $N((a+vb)(c+vd))=N(a+vb)N(c+vd)$ (上题结果) 和 $N(v)=-\lambda$ 推出 $B_{n}(ac,d\pi(b))=B_{n}(\pi(a)d,cb)=B_{n}(cb,\pi(a)d)$, 进而得到 $(ac)b=a(cb)$. 对于第二个 $\implies$, 观察到 $v(ba)=(va)b$.

(iv) 从 $A=F=\mathbb{R}$ 出发, 取 $\lambda=-1$ 可以逐步得到 $\mathbb{C}$, $\mathbb{H}$ 和一个 8 维非结合交错代数 $\mathbb{O}$, 而且每个 $x\in\mathbb{O}\setminus\{0\}$ 都有乘法逆元.

代数 ① 习称为八元数代数. 其性质, 作用与简史详见 [1].

7. 对交换环 $R$ 及其理想 $I,J$, 证明 $R/I\underset{R}{\otimes}R/J\simeq R/(I+J)$.

8. 对任意域 $\mathbb{k}$ 建立自然同构

$$
\Bbbk[X_{1}^{\pm1},\ldots,X_{n}^{\pm1}]^{\mathfrak{S}_n}\simeq\Bbbk[e_{1},\ldots,e_{n-1}]\otimes_{\Bbbk}[e_{n}^{\pm1}]
$$

其中 $e_{1},\ldots,e_{n}$ 是定义 5.8.3 中的初等对称多项式.

9. 仍设 $R$ 为交换环. 证明若 $M\simeq R/I_{1}\oplus\cdots\oplus R/I_{n}$, 其中 $I_{1}\subset\cdots\subset I_{n}$ 为理想, 则

$$
\text{ann}\left(\bigwedge^{a}M\right)=I_{a},\quad a=1,\ldots,n.
$$

以此简化定理 6.7.8 中唯一性的证明, 并将之推广到任何交换环.

10. 对于域 $F$ 上的有限维向量空间 $V$，定义 $F[V]$ 为 $V$ 上的多项式代数：确切地说，取定基 $v_{1},\ldots,v_{n}\in V$，则 $F[V]$ 是以对偶基 $\check{v}_{1},\ldots,\check{v}_{n}\in V^{\vee}$ 为变元的多项式代数；内禀视角下则有 $F[V]=\operatorname{Sym}(V^{\vee})$。任一 $P\in F[V]$ 可在给定的点 $v\in V$ 上求值，记为 $P_{v}\in F$。以下设 $|F|$ 无穷，$A$ 是有限维 $F$-代数。

(i) 引入变元 $\lambda$ 并定义 $\mathcal{P}:=\{P(\lambda)\in F[A][\lambda]:P\text{ 首一, }\forall a\in A,P_{a}(a)=0\}$; 证明存在唯一的 $P_{A}(\lambda)\in\mathcal{P}$ 使 $\deg_{\lambda}P_{A}(\lambda)$ 极小. 提示为证 $\mathcal{P}$ 非空, 考虑 $P_{a}(\lambda):=\det(\lambda\cdot\mathrm{id}_{A}-L_{a})$, 其中 $L_{a}:A\to A$ 是左乘作用, 符号 $a$ 表 $A$ 中“一般”的元素; $P_{a}(\lambda)$ 的系数落在 $F[A]$ 中.

(ii) 证明若 $Q(\lambda)\in F[A][\lambda]$ 满足 $\forall a Q_{a}(a)=0$, 则 $P_{A}(\lambda)$ 整除 $Q(\lambda)$. 职是之故, $P_{A}(\lambda)$ 称为 $A$ 的泛极小多项式.

(iii) 任给域扩张 $E\supset F$, 得到 $E$-代数 $B:=A_{E}$. 证明 $P_{A}(\lambda)=P_{B}(\lambda)$. 由此将 $P_{A}(\lambda)$ 的定义延拓到 $F$ 有限的情形.

(iv) 对 $A=M_{n}(F)$ 及 $A=\mathbb{H}$ (此时 $F=\mathbb{R}$) 确定 $P_{A}(\lambda)$.

以上也适用于有限维非结合含幺代数, 前提是每个 $a\in A$ 皆生成一个结合代数; 这涵摄了交错代数的情形.

<!-- page 305 -->

11. 设 $M$ 是交换环 $R$ 上的投射模, 证明对每个 $n\geq0$, 模 $T^{n}M$, $\mathrm{Sym}^{n}M$ 和 $\bigwedge^{n}M$ 都是投射的. $\boxed{\text{提示}}$ 可利用命题 6.9.8.

12. 试证 Cartan 引理如次: 设 $V$ 为域 $F$ 上的有限维向量空间, $v_{1},\ldots,v_{m}\in V$ 线性无关.
证明若 $w_{1},\ldots,w_{m}\in V$ 满足于 $\sum_{i=1}^{m}v_{i}\wedge w_{i}=0$, 则存在一族 $(a_{ij}\in F)_{1\leq i,j\leq m}$ 使得 $w_{i}=\sum_{i=1}^{m}a_{ij}v_{j}$, 而且 $a_{ij}=a_{ji}$.

13. 承上, 设 $\xi\in\bigwedge^{k}V$, 证明存在 $\xi_{1},\ldots,\xi_{m}\in\bigwedge^{k-1}V$ 使得 $\xi=\sum_{i=1}^{m}v_{i}\wedge\xi_{i}$ 的充要条件是 $v_{1}\wedge\cdots\wedge v_{m}\wedge\xi=0$.

14. 证明定义-定理 7.7.2 的缩并运算对任意 $m\geq0$ 诱导出典范同构 $\bigwedge^{m}(V^{\vee})\to(\bigwedge^{m}V)^{\vee}$.

<!-- page 306 -->
