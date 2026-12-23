<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 77-102 | 第 3 章 幺半范畴 | engine: OXR API -->

<!-- page 77 -->

# 第三章 幺半范畴

幺半范畴原名“带乘法的范畴”，它是带有类似于乘法的运算 $\otimes$ 和幺对象 1 的范畴结构，并且在精确到自然同构的意义下具有结合性与幺元性质等约束。幺半范畴在数学物理和几何等领域中有出色应用。除此之外，它既是表述其它范畴论构造的方便语言，更是进一步熟悉范畴论技巧的极佳机会，这是本书决定尽早引入幺半范畴概念的原因。尽管其定义对初学者可能稍显复杂，却有两个极具体的例子：

1. 向量空间的张量积 $\otimes$, 或者更广泛地说, 交换环上的模的张量积, 这在 §6.5 将有仔细的辨析;

2. 拓扑学中的直观实例, 将在 §3.3 探讨的辫范畴 Braid 就是一个例子.

充实范畴是数学工作者日用而不知的概念, 我们将在 §3.4 道个明白, 随后在 §3.5 解释 2-范畴的基本想法. 两者都基于幺半范畴的语言.

关于幺半范畴的进一步理论与应用, 可参阅 [11].

# 阅读提示

幺半范畴的原型是模的张量积 $\otimes$。对此我们只会在 §3.4 用到最简单的 $\mathbb{Z}$-模情形，亦即交换群的张量积。倘若读者对交换环上的模及其张量积具备基本知识，或者至少了解向量空间的情形，将有助于理解本章的许多例子；如果读者还不熟悉相关的代数或几何背景，可考虑暂时略过。本章后半部的 Ab-范畴，加性范畴和双积之后将派上用场，不必动用幺半范畴就可以理解这些概念。

由于这部分的定义和证明稍长, 初次接触时宜先以体会概略想法与实例为初步目标; 另一种办法则是待后续章节如 §6 碰上时再回头研读. 无须强记相关概念. 部分文献中改用所谓张量范畴或 $\otimes$-范畴的概念, 一些定义也有细微出入, 读者宜多留意.

<!-- page 78 -->

# 3.1 基本定义

本节不涉及集合论问题, 以下定义取自 [11, §2.1].

定义 3.1.1 幺半范畴意指一组资料 $(\mathcal{V},\otimes,a,\mathbf{1},\iota)$, 其中

(i) $\mathcal{V}$ 是一个范畴;

(ii) $\otimes:\mathcal{V}\times\mathcal{V}\to\mathcal{V}$ 是二元函子, 其在对象和态射集上定义的映射分别记为 $(X,Y)\mapsto X\otimes Y$ 和 $(f,g)\mapsto f\otimes g$;

(iii) $a$ 是函子范畴 $\mathrm{Fct}(\mathcal{V}\times\mathcal{V}\times\mathcal{V},\mathcal{V})$ 中的同构

$$
a:((\cdot\otimes\cdot)\otimes\cdot)\to(\cdot\otimes(\cdot\otimes\cdot)),
$$

使得对所有对象 $X,Y,Z,W$, 下图交换.

![](../images/3569e639ad0a72bf3e801882.png)

(iv) 对象 $\mathbf{1}\in\mathrm{Ob}(\mathcal{V})$ 称为幺元, 相应的函子 $\mathbf{1}\otimes-$ 和 $-\otimes\mathbf{1}$ 须给出范畴 $\mathcal{V}$ 到自身的等价;

(v) $\iota:\mathbf{1}\otimes\mathbf{1}\xrightarrow{\sim}\mathbf{1}$.

这里的 $a$ 又称结合约束. 我们习惯将 $\otimes$ 想成某种二元运算, 现实中 $\otimes$ 鲜少具备严格结合律 $(X\otimes Y)\otimes Z=X\otimes(Y\otimes Z)$, 因此退而求其次, 将结合律的等式改成一族给定的 “约束” $a(X,Y,Z):(X\otimes Y)\otimes Z\stackrel{!}{\to}X\otimes(Y\otimes Z)$, 使得 $a$ 对各变元皆自然. 由于结合约束可以反复套用, $a$ 还应具备 (iii) 的相容条件. 此交换图表称为 MacLane 的五角形公理, 画法是以 $X,Y,Z,W$ 循序相乘的所有可能方式作为图的顶点; 能应用一次结合约束 $a$ 相连的以边连接. 同理, 幺元 $\mathbf{1}$ 满足的并非严格等式 $\mathbf{1}\otimes\mathbf{1}=\mathbf{1}$, 而是自然同构 $\iota$.

这也再次见证了范畴论中严格等同与同构概念的差别，见注记2.2.11.

<!-- page 79 -->

定义 3.1.2 给定幺半范畴 $(\mathcal{V},\otimes,a,\mathbf{1},\iota)$ 和对象 $X$，由于 $\mathbf{1}\otimes-$ 和 $-\otimes\mathbf{1}$ 给出范畴等价 $\mathcal{V}\to\mathcal{V}$，我们可以

◇ 唯一地定义 $\lambda_{X}:\mathbf{1}\otimes X\to X$ 使得

$$
\mathrm{id}_{\mathbf{1}}\otimes\lambda_{X}=\left[\mathbf{1}\otimes(\mathbf{1}\otimes X)\xrightarrow{a(\mathbf{1},\mathbf{1},X)^{-1}}(\mathbf{1}\otimes\mathbf{1})\otimes X\xrightarrow{\iota\otimes\mathrm{id}_{X}}\mathbf{1}\otimes X\right];
$$

◇ 同理可唯一地定义 $\rho_{X}:X\otimes1\to X$ 使得

$$
\rho_{X}\otimes\mathrm{id}_{\mathbf{1}}=(\mathrm{id}_{X}\otimes\iota)\circ a(X,\mathbf{1},\mathbf{1}).
$$

它们构成函子间的同态 $\lambda:\mathbf{1}\otimes\mathbf{\bullet}\to\mathbf{\bullet}$ 和 $\rho:\mathbf{\bullet}\otimes\mathbf{1}\to\mathbf{\bullet}$.

这些态射 $\lambda,\rho$ 也称作幺约束, 它们与 $a$ 的角色相近. 我们稍后会证明 $\lambda_{1}=\iota=\rho_{1}$.

若无混淆之虞，我们经常将一个幺半范畴用 $\mathcal{V}$ 表示，略去其它构件。如果子范畴 $\mathcal{V}'\subset\mathcal{V}$ 包含对象 $\mathbf{1}$，并且 $X,Y\in\operatorname{Ob}(\mathcal{V}')$ 蕴涵 $X\otimes Y\in\operatorname{Ob}(\mathcal{V}')$，则称 $\mathcal{V}'$ 是 $\mathcal{V}$ 的幺半子范畴。

例 3.1.3 以下都是幺半范畴.

1. 若范畴 $\mathcal{C}$ 具有有限积, 取 $\otimes:=\times$ 和引理 2.7.11 给出的同构 $a(X,Y,Z):(X\times Y)\times Z\overset{\sim}{\to}X\times(Y\times Z)$ 即得幺半范畴; 幺元由终对象 (空积) 给出.

2. 若范畴 $\mathcal{C}$ 具有有限余积, 取 $\otimes:=\sqcup$, 同理可得幺半范畴; 幺元由始对象 (空余积) 给出.

3. 设 $\mathcal{C}$ 为范畴. 自函子范畴 $\operatorname{Fct}(\mathcal{C},\mathcal{C})$ 对于函子合成 $\otimes:=\circ$ 成为幺半范畴; 注意到对于 $\operatorname{Fct}(\mathcal{C},\mathcal{C})$ 的态射 $\theta:F\to G$, $\psi:F'\to G'$, 诱导的态射是横合成 $\psi\theta:F'F\to G'G$; 幺元即恒等函子 $\mathrm{id}_{\mathcal{C}}$.

4. 假定读者对模论有基本了解. 令 $A$ 为交换环, 考虑 $A$-模范畴 $A$-Mod, 它对于张量积 $\otimes:=\underset{A}{\otimes}$ 有自然的幺半范畴结构; 幺元是 $A$ 自身. 详见推论 6.5.15.

例 3.1.4 (配边范畴) 对于 $n\in\mathbb{Z}_{\geq1}$，定义配边范畴 $n$-Cob 如下。以下流形皆指实微分流形。范畴 $n$-Cob 的对象是 $n-1$ 维紧闭定向流形，包括空集 $\varnothing$。将对象 $X$ 的定向倒转后得到的对象记作 $X^{*}$。两对象 $X,Y$ 间的态射集由配边的等价类给出，即一个 $n$ 维带边定向流形 $W$ 配上同构 $\partial W\overset{\sim}{\to}X\sqcup Y^{*}$。对于 $n=2$ 的情形，配边可以用俗称裤子的图表表示，由左而右绘制，如

<!-- page 80 -->

![](../images/483bca19a4d22512598fbdfb.png)

给出了从带正定向的单位圆 $\mathbb{S}^{1}$ 到 $\mathbb{S}^{1}\sqcup\mathbb{S}^{1}$ 的态射; 图中的 “裤子” 就是态射定义中的定向流形 $W$ . 由此可知态射的合成无非是缝合裤管, 如

![](../images/7c5ead54ed4017bc39dea559.png)

给出了 $\mathbb{S}^{1}$ 的自同态. 显然缝合时要求保持定向, 即要求两裤管的内, 外两面不相错; 此外还要保证接口平滑, 然而后者无关宏旨.

恒等态射 $\mathrm{id}_{X}$ 由柱体 $W:=X\times[0,1]$ 给出. 无交并 $(X,Y)\mapsto X\sqcup Y$ 赋予 $n$-Cob 幺半范畴结构, 其幺元是 $\varnothing$. 篇幅所限, 这里不多验证细节. 围绕范畴 $n$-Cob 及其变体的研究是拓扑学和拓扑量子场论的重点之一.

乍看之下, 定义 3.1.1 和 3.1.2 并未穷尽幺元 1 应有的性质. 然而其余皆可用五角形公理和函子性质演绎, 为此需要一些准备工作. 定义 3.1.1 的合理性将在 §3.2 得到完满的说明.

引理 3.1.5 (G. M. Kelly) 对于幺半范畴 $(\mathcal{V},\otimes,a,1,\lambda,\rho)$ 的任意对象 $X$, 以下等式成立

$$
\lambda_{\mathbf{1}\otimes X}=\mathrm{id}\otimes\lambda_{X}:\mathbf{1}\otimes(\mathbf{1}\otimes X)\to\mathbf{1}\otimes X,\tag{3.1}
$$

$$
\rho_{X\otimes\mathbf{1}}=\rho_{X}\otimes\text{id}:(X\otimes\mathbf{1})\otimes\mathbf{1}\to X\otimes\mathbf{1},\tag{3.2}
$$

$$
\lambda_{\mathbf{1}}=\rho_{\mathbf{1}}=\iota:\mathbf{1}\otimes\mathbf{1}\overset{\sim}{\to}\mathbf{1}.\tag{3.3}
$$

而对任意对象 $X,Y$, 下列各图交换:

$$
\begin{array}{c}(X\otimes1)\otimes Y\xrightarrow{a(X,1,Y)}X\otimes(1\otimes Y)\\\xrightarrow{\rho_{X}\otimes\mathrm{id}}X\otimes Y\xleftarrow{\mathrm{id}\otimes\lambda_{Y}}\end{array}\tag{3.4}
$$

<!-- page 81 -->

(以上又称幺半范畴的三角形公理)

![](../images/c4da1a6ce1da3f32e5d5b7e5.png)

![](../images/b016a09d9a9a3304fd6965e5.png)

(3.5)

以及

![](../images/80fec3b9e62122cd27195850.png)

(3.6)

证明 首先证明 (3.1). 根据 $\lambda$ 的自然性知

![](../images/c8a6d32730308241abfd2153.png)

交换, 而 $\lambda_{X}$ 为同构故 $\lambda_{1\otimes X}=\mathrm{id}\otimes\lambda_{X}$. 考量到对称性可得 (3.2).

细观图表

![](../images/c818bce5ee4e53b45251b7ba.png)

(3.7)

其中所有箭头都可逆，纵横箭头皆来自结合约束 $a$。五角形公理断言矩形外框交换，而两个梯形子图（一大一小）的交换性归结于结合约束 $a$ 的自然性。其余三个三角子图中只要任两者交换，剩下者自动交换。今断言右上三角图交换。诚然，由 (3.1) 有 $\mathrm{id}\otimes\lambda_{Y}=\lambda_{\mathbf{1}\otimes Y}:\mathbf{1}\otimes(\mathbf{1}\otimes Y)\rightsquigarrow\mathbf{1}\otimes Y$，因而 $\lambda_{Y}$ 之定义导致最右三角在施行 $X\otimes-$ 前便已交换；同理可证左三角交换。由于任意 $\mathcal{V}$ 中对象皆同构于某个 $\mathbf{1}\otimes Y$，这就证明了 (3.4)。而在 (3.4) 中取 $X=Y=\mathbf{1}$ 并比对 $\rho_{\mathbf{1}},\lambda_{\mathbf{1}}$ 的构造，则得到 $\mathrm{id}\otimes\lambda_{\mathbf{1}}=\mathrm{id}\otimes\iota$ 和 $\rho_{\mathbf{1}}\otimes\mathrm{id}=\iota\otimes\mathrm{id}$，于是回头证出 (3.3).

<!-- page 82 -->

准此要领, 对于任意对象 $X,Y,Z$ 可考虑图表

![](../images/c26d6bb6f582c810c1537ccf.png)

我们断言最右三角交换. 论证同上: 仅须从 (3.4) 导出左侧及右上两个三角交换. 取 $Z=1$ 可知图表

![](../images/e8c53659ea96e4d664c82edc.png)

在施行 $\mathbf{1}\otimes-$ 之后交换，故原图交换．由此得到 (3.5) 的第二个交换图；基于对称性知 (3.5) 的第一个图也交换.

现证明图表 (3.6) 交换: 将之拆解为

![](../images/a0d052769db3cedcfc709090.png)

由 $\rho$ 的自然性可知矩形部分交换, 另一方面业已证明三角部分亦交换, 故全图交换. $\square$

注记 3.1.6 一些文献 (如 [29]) 对幺半范畴的定义较为复杂: 幺元 1 带有的同构 $\lambda,\rho$ 和三角形公理 (3.4) 都是定义的一员.

定义 3.1.7 设 $\mathcal{V}_{1}$ 和 $\mathcal{V}_{2}$ 为幺半范畴. 一个从 $\mathcal{V}_{1}$ 到 $\mathcal{V}_{2}$ 的幺半函子意谓资料 $(F,\xi_{F})$, 其中 $F:\mathcal{V}_{1}\to\mathcal{V}_{2}$ 是函子而

$$
\xi_{F}:F(\cdot)\otimes F(\cdot)\to F(\cdot\otimes\cdot)
$$

<!-- page 83 -->

是二元函子之间的同构, 使得 $\exists\varphi_{F}:F(\mathbf{1}_{1})\simeq\mathbf{1}_{2}$ , 并且下图对所有对象 X,Y,Z 交换.

![](../images/7fe6e97c8746fc9559c84eb5.png)

依惯例, 我们也经常略去幺半函子中的附加资料 $\xi_{F}$.

注意到对于幺半函子 $F$，同构 $\varphi_{F}:\mathbf{1}_{2}\to F(\mathbf{1}_{1})$ 有一种标准的取法：以下图表

$$
\begin{array}{lcl}\mathbf{1}_{2}\otimes F(\mathbf{1}_{1})\xleftarrow{\lambda_{2}^{-1}}F(\mathbf{1}_{1})&F(\mathbf{1}_{1})\otimes\mathbf{1}_{2}\xleftarrow{\rho_{2}^{-1}}F(\mathbf{1}_{1})\\\varphi_{F}\otimes\mathrm{id}\xleftarrow{\quad}\downarrow F(\iota_{1})^{-1}&\mathrm{id}\otimes\varphi_{F}\xleftarrow{\quad}\downarrow F(\iota_{1})^{-1}\quad(3.8)\\F(\mathbf{1}_{1})\otimes F(\mathbf{1}_{1})\xrightarrow[\xi_{F}]{\quad}F(\mathbf{1}_{1}\otimes\mathbf{1}_{1})&F(\mathbf{1}_{1})\otimes F(\mathbf{1}_{1})\xrightarrow[\xi_{F}]{\quad}F(\mathbf{1}_{1}\otimes\mathbf{1}_{1})\end{array}
$$

的交换性是等价的, 确定同一个 $\varphi_{F}$ (见 [11, Proposition 2.4.3]). 推而广之, 对任意 $X$ 皆有交换图表

$$
\begin{array}{ccccc}\mathbf{1}_{2}\otimes F(X)&\xleftarrow{\lambda_{2}^{-1}}&F(X)&F(X)\otimes\mathbf{1}_{2}&\xleftarrow{\rho_{2}^{-1}}&F(X)\\\varphi_{F}\otimes\mathrm{id}\downarrow&&\downarrow^{F(\lambda_X)^{-1}}&\mathrm{id}\otimes\varphi_{F}\downarrow&&\downarrow^{F(\rho_X)^{-1}}\quad(3.9)\\F(\mathbf{1}_{1})\otimes F(X)&\xrightarrow{\xi_{F}}&F(\mathbf{1}_{1}\otimes X)&F(X)\otimes F(\mathbf{1}_{1})&\xrightarrow{\xi_{F}}&F(X\otimes\mathbf{1}_{1})\end{array}
$$

由于用途有限, 我们不详细证明等价性. 提示: 从第一个图表出发定义 $\varphi_{F}$, 将全图同取 $F(X)\otimes\bullet$ 并运用结合约束, 幺元和 $\xi_{F}$ 的性质, 最后适当地从右边消去 $F(\mathbf{1}_{1})$ 即得第四个交换图表; 其余论证留给读者.

注记 3.1.8 许多文献中, 如上定义的幺半函子被称作强幺半函子, 而 (3.9) 的交换性与 $\varphi_{F}:\mathbf{1}_{2}\xrightarrow{\sim}F(\mathbf{1}_{1})$ 皆是定义一部分. 在此框架下若不要求 $\xi_{F}:F(\cdot)\times F(\cdot)\to F(\cdot\otimes\cdot)$ 和 $\varphi_{F}:\mathbf{1}_{2}\to F(\mathbf{1}_{1})$ 是同构, 得到的资料 $(F,\xi_{F},\varphi_{F})$ 称为右松幺半函子; 把资料中的箭头倒转成 $\eta_{F}:F(\cdot\otimes\cdot)\to F(\cdot)$ 和 $\psi_{F}:F(\mathbf{1}_{1})\to\mathbf{1}_{2}$ 并相应地修改 (3.9), 则得到左松幺半函子. 读者不必强记, 必要时我们会明确区分.

例 3.1.9 假设范畴 $C_{1},C_{2}$ 有有限积, 故可视作幺半范畴 $(\otimes:=\times,1:=\text{终对象})$. 任意函子 $F:C_{1}\to C_{2}$ 都带有自然的态射 $\eta_{F}:F(\cdot\otimes\cdot)\to F(\cdot)\otimes F(\cdot)$, 这使得 $F$ 具有自然的左松幺半函子结构 (见定义 2.8.8); $F$ 是幺半函子当且仅当 $F$ 保有限积.

定义 3.1.10 设 $F,G:\mathcal{V}_{1}\to\mathcal{V}_{2}$ 为幺半函子, 其间的自然变换 (或曰态射), 且记作 $\theta$, 是

<!-- page 84 -->

使得下图对所有 X,Y 都交换的自然变换

![](../images/9b7a10b5e0d80097c927cbbb.png)

幺半函子和自然变换之间有自明的合成运算, 借此可以定义幺半范畴的同构与等价性, 参看定义 2.2.8. 为资区分, 有时也将幺半范畴间的等价称作幺半等价.

# 3.2 严格性与融贯定理

由于幺半范畴的结合律与幺元都是在差一个同构的意义下定义的, 我们费了很大力气证明它们满足一些直观的性质, 这体现为种种交换图表. 然而至少有两个问题悬而未决:

(i) 实践中能否化约到具有严格结合律及幺元的情形？

(ii) 定义 3.1.1 是否穷尽了我们对幺半范畴的期待？更具体地说，从二元函子 $\otimes$ 和结合约束 $a$，幺约束 $\lambda,\rho$ 出发，能制造千变万化的图表，它们既是“自然”的，理应交

换. 试问能从 MacLane 的五角形公理和 $\iota:\mathbf{1}\otimes\mathbf{1}\stackrel{_{\sim}}{\to}\mathbf{1}$ 的性质推出这一切吗? 两个问题密切相关. 对于问题 (i), 我们先引入严格幺半范畴的概念.

定义 3.2.1 幺半范畴 $\mathcal{V}$ 被称为严格的, 如果

◇ 结合约束 $a$ 是等号, 即 $(X\otimes Y)\otimes Z=X\otimes(Y\otimes Z)$;

◇ 幺约束 $\lambda,\rho$ 是等号, 即 $X\otimes1=1\otimes X=X$.

这里 $X,Y,Z$ 表 $\mathcal{V}$ 中任意对象.

在严格幺半范畴中可以将任意个对象的 $\otimes$-积写成 $X_{1}\otimes X_{2}\otimes X_{3}\cdots$ 的形式而不致歧义; 此时问题 (ii) 也有了肯定的回答, 因为从结合约束和幺约束造出的图表只有一种箭头, 就是等号.

严格幺半范畴的理论显然大大地简化了. 所有 §3.1 中的论证在严格情形下都成了同义反复. 例 3.1.3 中的范畴 $\mathrm{Fct}(\mathcal{C},\mathcal{C})$ 是严格幺半范畴的典型例子. 除此之外, 代数学中常见的幺半范畴多非严格. 这又反过来说明问题 (ii) 的复杂性. MacLane 的以下结果 [29, VII.2] 给出了肯定的回答.

定理 3.2.2 (S. MacLane) 任意幺半范畴 $\mathcal{V}$ 都幺半等价于一个严格幺半范畴.

定理 3.2.2 又称融贯定理. 在更广的意义下, 融贯性意谓范畴中的某类图表交换. 这类结果在范畴论中比较稀有. 以下论证取自 [24, pp.26–27] 和 [11, §2.8], 此处仅略陈梗概. 设 $\mathcal{V}$ 为幺半范畴. 定义新的幺半范畴 $\mathbf{e}(\mathcal{V})$ 如下:

<!-- page 85 -->

◇ 对象: 形如 $(F,\rho)$, 其中 $F:\mathcal{V}\to\mathcal{V}$ 是函子, 而

$$
\rho=(\rho(X,Y):FX\otimes Y\overset{\sim}{\to}F(X\otimes Y))_{X,Y\in\mathrm{Ob}(\mathcal{V})}
$$

是函子间的态射, 使得下图恒交换.

![](../images/d6dd33aab3ac890167583e29.png)

◇ 态射：从 $(F_{1},\rho_{1})$ 到 $(F_{2},\rho_{2})$ 的态射是与 $\rho$ 相容的自然变换 $\theta:F_{1}\to F_{2}$，即：图表

$$
\begin{array}{ccc}F_{1}(X)\otimes Y&\xrightarrow{\rho_{1}}&F_{1}(X\otimes Y)\\\theta_{X}\otimes\mathrm{id}_{Y}\Big\downarrow&&\Big\downarrow\theta_{X\otimes Y}\\F_{2}(X)\otimes Y&\xrightarrow{\rho_{2}}&F_{2}(X\otimes Y)\end{array}
$$

对所有 $X,Y$ 皆交换; 态射的合成定义为自然变换的纵合成.

◇ 幺元: 取 1 为恒等函子 $\mathrm{id}:\mathcal{V}\to\mathcal{V}$, 相应地 $\rho(X,Y):=\mathrm{id}_{X\otimes Y}$.

◇ 定义 $(F_{1},\rho_{1})\otimes(F_{2},\rho_{2})$ 为函子 $F_{1}F_{2}:\mathcal{V}\to\mathcal{V}$ 连同一族同构 $\rho_{3}(X,Y)$, 定为合成

$$
(F_{1}F_{2}X)\otimes Y\xrightarrow{\rho_{1}(F_{2}X,Y)}F_{1}(F_{2}X\otimes Y)\xrightarrow{F_{1}\rho_{2}(X,Y)}F_{1}F_{2}(X\otimes Y)
$$

其中 $X,Y\in\operatorname{Ob}(\mathcal{V})$.

引理 3.2.3 $\mathrm{e}(\mathcal{V})$ 是严格幺半范畴.

证明 直接验证.

粗略地说，$\mathbf{e}(\mathcal{V})$ 的定义相当于说 $F$ 须与 $\otimes$ 定出的右乘 “交换”，资料 $\rho$ 的功能在 “见证” 此交换性；再由幺元的性质可以看出 $F$ 被 $F(\mathbf{1})$ 与 $\rho$ 完全地刻画。将这事说透彻了即得下述结果。

引理 3.2.4 定义函子 $L:\mathcal{V}\to\mathbf{e}(\mathcal{V})$ 使得对每个对象 $X$ 有

$$
LX=X\otimes-:\mathcal{V}\to\mathcal{V}
$$

而相应的 $\rho(Y,Z)$ 取为结合约束 $a(X,Y,Z)$. 在态射层面定义 $Lf=f\otimes-$. 则 $L$ 是全

<!-- page 86 -->

忠实本质满函子，并具有自然的幺半函子结构.

证明 (勾勒) 函子 $L$ 良定缘于 $\mathcal{V}$ 的五角形公理, 其幺半函子构造由显然的同构 $L\mathbf{1}\rightsquigarrow\mathbf{1}$ 和结合约束给出的同构族 $\xi_{L}(X_{1},X_{2}):LX_{1}\otimes LX_{2}\rightsquigarrow L(X_{1}\otimes X_{2})$ 确定. 接着验证

◇ $L$ 本质满: 事实上 $(F,m)\simeq L(F(1))$,

◇ $L$ 全忠实: 逆映射 $\mathrm{Hom}_{\mathbf{e}(\mathcal{V})}(LX,LY)\to\mathrm{Hom}_{\mathcal{V}}(X,Y)$ 将 $\theta:LX\to LY$ 映至

$$
X\to X\otimes1=LX(1)\xrightarrow{\theta_{1}}LY(1)=Y\otimes1\to Y.
$$

请有兴致的读者补全细节或阅读文献.

结合前两个引理即得定理 3.2.2.

# 3.3 辫结构

幺半范畴里的运算 $\otimes$ 一般不要求交换性. 但在许多例子中, 交换现象不仅存在而且至关重要. 辫结构的目的便在阐明 $\otimes$ 运算的交换性. 一如幺元和结合律的情形, 这里需要的是一族同构而非严格的等号; 此族同构也称为交换约束. 我们将在例 3.3.8 解释辫结构命名的来由. 其原始文献之一是 [24].

定义 3.3.1 设 $(\mathcal{V},\otimes,a,1,\iota)$ 是幺半范畴, 其上的辫结构意谓二元函子之间的同构

$$
c(X,Y):X\otimes Y\to Y\otimes X,\quad X,Y\in\text{Ob}(\mathcal{V})
$$

(即：对变元 $X,Y$ 自然)，使得以下图表交换

![](../images/2ac6ae65b46af6eb47dd7835.png)

<!-- page 87 -->

![](../images/404da83de519b22e4f31ec36.png)

和

![](../images/bc13f852e2927a0ccac2daa4.png)

其中 $X,Y,Z$ 是 $\mathcal{V}$ 中任意对象, 未标名的箭头都是结合约束或其逆.

给定辫结构 $c$ 的幺半范畴简称辫幺半范畴. 一般将 (3.10) 和 (3.11) 称为六角形公理.
$\mathbf{r}$ 是公理.
$\mathbf{r}$ 是公理.
$\mathbf{r}$ 是公理.
$\mathbf{r}$ 是公理.

注记3.3.2 对于严格幺半范畴 (定义3.2.1), 六角形公理可以写作

$$
c(X\otimes Y,Z)=(c(X,Z)\otimes\mathrm{id}_{Y})(\mathrm{id}_{X}\otimes c(Y,Z)),
$$

$$
c(X,Y\otimes Z)=(\mathrm{id}_{Y}\otimes c(X,Z))(c(X,Y)\otimes\mathrm{id}_{Z})
$$

定义 3.3.3 设 $\mathcal{V}_{1},\mathcal{V}_{2}$ 为幺半范畴，幺半函子 $F:\mathcal{V}_{1}\to\mathcal{V}_{2}$ 若满足以下性质则称为辫幺半函子：对任意对象 $X,Y$，下图交换.

$$
FX\otimes FY\to F(X\otimes Y)
$$

$$
\begin{array}{ccc}FX\otimes FY&\to&F(X\otimes Y)\\c_{2}(FX,FY)\downarrow&&\downarrow^{Fc_1(X,Y)}\end{array}
$$

$$
FY\otimes FX\to F(Y\otimes X)
$$

定义3.3.4 设 $(\mathcal{V},\otimes,a,\mathbf{1},\iota,c)$ 为辫幺半范畴. 如果对称性 $c(Y,X)\circ c(X,Y)=\mathrm{id}_{X\otimes Y}$ 对所有 $X,Y$ 成立, 则称之为对称幺半范畴.

例 3.3.5 例 3.1.3 中由积和余积构造的幺半范畴都有自然的辫结构 (参看引理 2.7.12). 同样地, 交换环 $R$ 上的模范畴 $R$-Mod 的自然辫结构如下

$$
c(M,N):M\underset{R}{\otimes}N\longrightarrow N\underset{R}{\otimes}M
$$

$$
m\otimes n\longmapsto n\otimes m,\quad m\in M,n\in N.
$$

<!-- page 88 -->

这些辫幺半范畴都是对称的. 细节见诸 §6.5.

命题 3.3.6 (杨–Baxter 方程) 设 $\mathcal{V}$ 为辫幺半范畴. 下图的实线部分对任意对象 $X,Y,Z$ 皆交换.

![](../images/e6a717e359d72814b95d1719.png)

其中未标名的箭头都是结合约束, $c$ 代表自明的交换约束.

证明 虚线分大图为三块. 左右两块因六角形公理故交换. 中间的四边形因 $c$ 的自然性而交换. 故全图交换. $\square$

注记 3.3.7 对于 $\mathcal{V}$ 是严格幺半范畴的情形, 上图可以简并到六项, 其交换性无非是说

$$
(c(Y,Z)\otimes\mathrm{id}_{X})(\mathrm{id}_{Y}\otimes c(X,Z))(c(X,Y)\otimes\mathrm{id}_{Z})=(\mathrm{id}_{Z}\otimes c(X,Y))(c(X,Z)\otimes\mathrm{id}_{Y})(\mathrm{id}_{X}\otimes c(Y,Z)).
$$

当 $\mathcal{V}$ 是向量空间对张量积构成的辫幺半范畴，而 X = Y = Z 时，上式联系于统计物理学中的杨–Baxter 方程 (“杨” 代表杨振宁). 习题中将有进一步的阐释.

例 3.3.8 以下将从拓扑视角构造辫范畴 Braid. 设 $n\in\mathbb{Z}_{\geq1}$, 定义

$$
C_{n}:=\{子集c\subset\mathbb{R}^{2}:|c|=n\},
$$

或者说是空间 $\{(y_{1},\ldots,y_{n})\in(\mathbb{R}^{2})^{n}:相异元\}$ 在置换群作用下的商，它自然地带有拓扑. 今起取定 $p=\{p_{1},\ldots,p_{n}\}\in C_{n}$. 定义 $n$ 条线的辫子为连续映射 $x:[0,1]\to C_{n}$ 使得 $x(0)=x(1)=p$ . 形象地看，以时间 $t$ 为纵轴，则 $x$ 的轨迹给出 $\mathbb{R}^{3}$ 中 $n$ 条既不自交又不相交，从 $\{(p_{1},0),\ldots,(p_{n},0)\}$ 上行至 $\{(p_{1},1),\ldots,(p_{n},1)\}$ 的连续曲线，是名辫子. 如果辫子 $x_{1}$ 可以连续变动到 $x_{2}$，使得端点 $p$ 全程不变，则称 $x_{1}$ 和 $x_{2}$ 等价. 以下所谓的辫子皆指等价类. 全体 $n$ 条线的辫子所成集合记为 $\mathcal{B}_{n}$.

<!-- page 89 -->

虽然辫子可以视作 $\mathbb{R}^{3}$ 中的图形, 我们习惯将之压扁到某平面 $L\simeq\mathbb{R}^{2}$ 上, 过程中可能造成这些曲线的像相交, 但适当扰动 L 可保证任三条曲线的像不共点, 并且无妨假定辫子的头尾两端分别映到 $(i,0),(i,1)\in\mathbb{R}^{2}$, 其中 $i=1,\ldots,n$. 为了保存空间中的信息, 我们在任两条曲线的像的交点标注何者在上, 何者在下. 考虑 n=3 的情形为例:

![](../images/b85afe4fab02ca7a373a93cd.png)

定义任意 $x,y\in\mathcal{B}_{n}$ 的合成 $xy$ 为 $x,y:[0,1]\to C_{n}$ 的首尾相衔; 形象地看, 这无非是粘结 $x$ 的起点与 $y$ 的终端以得到新的辫子. 不难看出这是良定的. 例如上图的两个辫子若依序记作 $x,y$, 则

![](../images/0c313655a4246a7e21797691.png)

将上图的各条线拉直, 可见它等价于两条垂直线 $||$. 从代数的视角, $\mathcal{B}_{n}$ 连同辫子的合成运算构成一个群, 称为 Artin 辫群. 乘法结合律是自明的, 乘法幺元是 $\underbrace{|\cdots|}_{n\text{条}}$, 或者说是常值函数 $[0,1]\to\{p\}\subset C_{n}$. 而一个辫子 $x$ 的逆元无非是让曲线 $x:[0,1]\to C_{n}$ 逆行, 或者说是压扁到平面 $\mathbb{R}^{2}$ 后取其垂直镜像. 熟悉拓扑学的读者当可立刻看出 $\mathcal{B}_{n}=\pi_{1}(C_{n},p)$; 见例 2.1.9.

约定 $\mathcal{B}_{0}$ 为平凡群. 我们将在 §4.9 探究 $\mathcal{B}_{n}$ 的一些群论性质, 及其与对称群 $\mathfrak{S}_{n}$ 的联系; 群 $\mathcal{B}_{n}$ 的一套展示将在 (4.8) 给出.

现在构造严格幺半范畴 Braid: 其对象集是 $\mathbb{Z}_{\geq0}$, 而任两个对象 $n,m$ 间的态射集在 $n=m$ 时定为 $\mathcal{B}_{n}$, 否则定为空集. 态射的合成即是辫群中的合成. 紧接着定义 $m\otimes n:=m+n$, 而对 $x\in\mathcal{B}_{m}$, $y\in\mathcal{B}_{n}$, 态射 $x\otimes y\in\mathcal{B}_{m+n}$ 定为两个辫子的并置, 形象地表述为

![](../images/6447fdfd06cbfe1d6b14a1a2.png)

<!-- page 90 -->

易见 $x\otimes y$ 良定. 并使得 Braid 成为严格幺半范畴; 其幺元是 0.

现在定义结合约束 $c$ 以得到辫幺半范畴. 对于 $X=m$, $Y=n$, 我们以 $\underline{\text{——}}$ 表示对应于辫子 $X$ 的 $m$ 条互不缠绕的线, 而以 $\underline{\text{——}}$ 表示对应于辫子 $Y$ 的 $n$ 条互不缠绕的线. 定义 $c(X,Y)\in\mathcal{B}_{m+n}$ 为

![](../images/b3aa0248b8409323378a9d26.png)

这意味着把 n 条线 —— 视为一个整体，压过由 —— 表示的 m 条线。若再把 X 或 Y 分成两股 U, V 并绘制相应的辫图（形如 $\leftarrow$ 或 $\leftarrow$）就能验证六角形公理（注记 3.3.2），细节留给读者。

杨-Baxter 方程 (注记 3.3.7) 可翻译为一目了然的等式.

![](../images/3a03d0e6e20851ae5956945b.png)

同理, 交换约束的自然性直观地诠释如下.

![](../images/e02bfad5d85e1c8a91f4e2c7.png)

由于 $\bigcup_{i\neq i}\bigcup_{j\neq j}$，幺半范畴 Braid 并不对称；实际上 $c(1,1)$ 生成无穷循环群群 $\mathcal{B}_{2}\simeq\mathbb{Z}$，这应当是直观的.

我们依靠一些拓扑直觉对 Braid 验证了辫结构的各条性质．反观之，可以证明 Braid 中态射在合成运算下的诸般关系，亦即辫图的种种等式，业已囊括一切辫幺半范畴的共性 [24, Corollary 2.6]；按数学家的“黑话”，Braid 乃是“由对象 1 生成的自由辫幺半范畴”．直白地说，辫幺半范畴的一般性质可以在 Braid 中用直观检验．相较于定义 3.3.1 诸公理，辫图之间的等式往往是一目了然的，相信读者在关于杨–Baxter 方程的讨论中已经充分领教过.

<!-- page 91 -->

# 3.4 充实范畴

其实各位已经遇过不少充实范畴. 对充实范畴可以有两种视角:

◇它是范畴论的一种延伸;

◇充实范畴是 Hom-集被赋予额外结构的范畴.

前者便于铺陈理论，也是我们将采用的观点，而数学家通常倾向于后者。我们在例 2.1.5 中已经看到不少实例，其中范畴的 Hom 集经常带有种种额外的结构，如交换群或拓扑空间等。充实范畴论的想法是

![](../images/f54b379de71d3a4836dd1c2c.png)

然而后者是何种范畴中的对象呢？我们必须能定义 Hom-对象之间的合成与其中的恒等态射，幺半范畴为此提供了一套合适的语言．关于充实范畴的专论可见 [25].

定义 3.4.1 设 $\mathcal{V}$ 为幺半范畴. 所谓 $\mathcal{V}$-充实范畴或 $\mathcal{V}$-范畴 $\mathcal{C}$, 意谓以下一组资料:

1. 对象集 $\mathrm{Ob}(\mathcal{C})$;

2. 对任两个 $X,Y\in\operatorname{Ob}(\mathcal{C})$, 给定态射对象 $\mathcal{H}\mathrm{om}_{\mathcal{C}}(X,Y)\in\operatorname{Ob}(\mathcal{V})$;

3. 对任三个 $X,Y,Z\in\mathrm{Ob}(\mathcal{C})$, 给定合成态射

$$
M:\mathcal{H}\mathrm{om}_{\mathcal{C}}(Y,Z)\otimes\mathcal{H}\mathrm{om}_{\mathcal{C}}(X,Y)\longrightarrow\mathcal{H}\mathrm{om}_{\mathcal{C}}(X,Z),
$$

依往例, 我们将经常省略符号 $M$ 并将 $\mathcal{H}om_{\mathcal{C}}(\cdots)$ 写成 $\mathcal{H}om(\cdots)$;

4. 对任意对象 $X\in\operatorname{Ob}(\mathcal{C})$, 给定恒等态射

$$
\text{id}_{X}:\mathbf{1}\to\mathcal{H}\text{om}_{\mathcal{C}}(X,X);
$$

使得以下图表对任意 $X,Y,Z,W\in\mathrm{Ob}(\mathcal{C})$ 皆交换.

![](../images/d38d279910c4441262b511ba.png)

<!-- page 92 -->

![](../images/1ffd3b5f7f1d15007af283cf.png)

![](../images/3744d014d62bfe7ca8a2543c.png)

易见上述交换图表无非是定义 2.1.1 中的态射性质在幺半范畴中的版本. 接着讨论 $\nu$-范畴之间的函子. 读者或许已经胸有成竹, 但我们仍不厌其烦地复述如下.

定义 3.4.2 对于给定之 $\mathcal{V}$-范畴 $\mathcal{C}_{1}$ 和 $\mathcal{C}_{2}$, 函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 由对象集间的映射 $X\mapsto FX$ 和 Hom-对象间的态射 $\mathcal{H}om(X,Y)\to\mathcal{H}om(FX,FY)$ 给出, 使得以下图表对所有对象 $X,Y,Z$ 交换.

![](../images/94b25018a591cf51dec7e4ff.png)

![](../images/f788948d66aa20390aec8ca7.png)

注记 3.4.3 给定 $\mathcal{V}$-范畴 $\mathcal{C}$, 可以定义一个相应的普通范畴如下: 对象集仍取 $\mathrm{Ob}(\mathcal{C})$, 而态射集取作

$$
\text{Hom}(X,Y):=\text{Hom}_{\mathcal{V}}(\mathbf{1},\text{Hom}(X,Y)).
$$

恒等态射 $\mathrm{id}_{X}:\mathbf{1}\to\mathcal{H}\mathrm{om}(X,X)$ 因此是 $\mathrm{Hom}(X,X)$ 的元素, 态射的合成定义为

![](../images/620ac101fbc6253b7d065222.png)

$$
\text{Hom}_{\mathcal{V}}(\mathbf{1},\text{Hom}(X,Z)).
$$

定义 3.4.4 设 $F,G:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 为 $\mathcal{V}$-范畴间的函子, 自然变换 (或称态射) $\theta:F\to G$ 是

<!-- page 93 -->

一族态射 $\theta_{X}:\mathbf{1}\to\mathcal{H}\mathrm{om}(FX,GX)$, 其中 $X$ 取遍 $\mathrm{Ob}(\mathcal{C}_{1})$, 使得下图对所有 $X,Y$ 交换.

![](../images/451a924259feed3d807cd85d.png)

定义之所以这么迂回, 是因为在一般的 $\nu$-范畴中无法谈论 Hom-对象里的元素. 自然变换的纵, 横合成的定义留给读者. 由函子与自然变换的充实版本可对 $\nu$-范畴定义范畴等价的概念.

例 3.4.5 取 $\mathcal{V}=\text{Set}$，配上 $\otimes:=\times$ 使之成为幺半范畴（例 3.1.3），则 $\mathcal{V}$-范畴无非是之前定义的范畴。请留意此处仍遵循约定 2.1.4，因此 $\text{Set}$ 是 $\mathcal{U}$-集构成的范畴，而范畴意指 $\mathcal{U}$-范畴。

例 3.4.6 类似地, 取 $\mathcal{V}=\mathrm{CGHaus}$ (例 2.1.5) 及 $\otimes:=\times$, 相应的充实范畴称作拓扑范畴. 关于使用 CGHaus 的缘由可参阅例 2.1.5 的讨论, 或参阅 [32, Chapter 5].

例 3.4.7 取 $\mathcal{V}:=\mathrm{Ab},\otimes$ 为交换群 (即 $\mathbb{Z}$-模) 的张量积而 $\mathbf{1}:=\mathbb{Z}$, 得到的 $\mathrm{Ab}$-范畴也称为预加性范畴. 其实无需幺半范畴的语言也能定义 $\mathrm{Ab}$-范畴. 说穿了, $\mathrm{Ab}$-范畴的特性如下.

◇Hom-集都带有交换群的结构.

◇ 合成映射 $\mathrm{Hom}(Y,Z)\times\mathrm{Hom}(X,Y)\to\mathrm{Hom}(X,Z)$ 是 $\mathbb{Z}$-双线性映射，即：满足 $f(g+h)=fg+fh$, $(g+h)f=gf+hf$. 这是因为根据张量积的性质，群同态 $\mathrm{Hom}(Y,Z)\otimes_{\mathbb{Z}}\mathrm{Hom}(X,Y)\to\mathrm{Hom}(X,Z)$ 与双线性映射 $\mathrm{Hom}(Y,Z)\times\mathrm{Hom}(X,Y)\to\mathrm{Hom}(X,Z)$ 是一回事.

◇展开定义, 可知 Ab-范畴之间的函子是在 Hom-集间给出群同态的函子.

◇对自然变换无额外条件.

凡此种种都符合本节开头提到的视角，详细验证留作练习．特别地，对所有对象 $X,Y$，在 $\mathrm{Hom}(X,Y)$ 中有良定的零元 $0$，它与任何可相合成的态射合成后仍是零元．这是一类极常见的范畴：举例明之，任意环 $A$ 上的左模范畴 $A\text{-}\mathrm{Mod}$ 都是 $\mathrm{Ab}$-范畴，这也包括了 $\mathrm{Ab}$ 本身．

在 Ab 的例子中, 由于对任意交换群 M 有自然的双射

$$
\text{Hom}_{\text{Ab}}(\mathbb{Z},M)\overset{\sim}{\to}M
$$

$$
f\mapsto f(1),
$$

可见函子 $\mathrm{Hom}_{\mathrm{Ab}}(\mathbf{1},\cdot)=\mathrm{Hom}_{\mathrm{Ab}}(\mathbb{Z},\cdot):\mathrm{Ab}\to\mathrm{Set}$ 同构于忘却函子. 故注记 3.4.3 的手

<!-- page 94 -->

续施于 Ab-范畴的效果无非是忘却 Hom-集上的群结构.

由于 Ab-范畴在数学中经常用到，我们接着考察它的一些特殊性质。回顾 §2.7。设 $I$ 为小集合，则已知在范畴 $A$-Mod 中存在以 $I$ 为指标集的积 $\prod_{i\in I}M_{i}$ 和余积 $\bigoplus_{i\in I}M_{i}$ (即模的直和)。当 $I$ 有限时两者相等：这从 $\prod$ 和 $\bigoplus$ 的具体定义看是一目了然的，然而这也是 Ab-范畴共有的普遍现象。我们引进双积的概念予以解释。

定义 3.4.8 设 $\mathcal{C}$ 为 Ab-范畴, $X_{1},X_{2}$ 为其中对象. 则 $X_{1},X_{2}$ 的双积意指图表

$$
X_{1}\xleftarrow[\iota_{1}]{p_{1}}Z\xleftarrow[\iota_{2}]{p_{2}}X_{2}
$$

使得 $p_{1}\iota_{1}=\mathrm{id}$, $p_{2}\iota_{2}=\mathrm{id}$, $\iota_{1}p_{1}+\iota_{2}p_{2}=\mathrm{id}_{Z}$. 我们也说 $Z$ 连同 $(\iota_{1},\iota_{2},p_{1},p_{2})$ 是 $X_{1}$ 和 $X_{2}$ 的双积. 记作 $Z=X_{1}\oplus X_{2}$.

在等式 $\iota_{1}p_{1}+\iota_{2}p_{2}=\mathrm{id}_{Z}$ 中左合成 $p_{2}$，右合成 $\iota_{1}$，便得出 $p_{2}\iota_{1}=0$；同理可得 $p_{1}\iota_{2}=0$。双积的构造可以迭代到多变元情形 $Z=X_{1}\oplus\cdots\oplus X_{n}$，定义条件推广为对 $1\leq i\leq n$ 给定 $X_{i}\xleftrightarrow[\iota_{i}]{p_{i}}Z$，使得

$$
p_{i}\iota_{j}=\begin{cases}\text{id},&i=j\\0,&i\neq j\end{cases}\qquad\sum_{i=1}^{n}\iota_{i}p_{i}=\text{id}_{Z}.
$$

定理 3.4.9 设 $X_{1},X_{2}$ 为 Ab-范畴 $\mathcal{C}$ 中对象. 以下断言等价

(i) 积 $X_{1}\times X_{2}$ 存在;

(ii) 余积 $X_{1}\sqcup X_{2}$ 存在;

(iii) $X_{1}$ 和 $X_{2}$ 的双积 $Z$ 存在.

若任一断言成立, 则双积 $Z$ 连同 $(p_{1},p_{2})$ 给出 $X_{1}$ 和 $X_{2}$ 的积, 而 $Z$ 连同 $(\iota_{1},\iota_{2})$ 给出其余积.

根据引理 2.7.11, 有限积和余积可从二元情形迭代地构造, 这就解释了模的有限直和何以兼具积和余积两种角色.

证明 假设 $X_{1},X_{2}$ 的双积 $Z$ 存在. 由于

$$
\begin{aligned}p_{1}\iota_{2}&=p_{1}\circ\mathrm{id}_{Z}\circ\iota_{2}=p_{1}(\iota_{1}p_{1}+\iota_{2}p_{2})\iota_{2}=(p_{1}\iota_{1})p_{1}\iota_{2}+p_{1}\iota_{2}(p_{2}\iota_{2})\\&=p_{1}\iota_{2}+p_{1}\iota_{2},\end{aligned}
$$

故 $p_{1}\iota_{2}=0$. 同理 $p_{2}\iota_{1}=0$. 对给定的态射 $X_{1}\xleftarrow{f_{1}}W\xrightarrow{f_{2}}X_{2}$, 置 $\phi:=\iota_{1}f_{1}+\iota_{2}f_{2}:W\to Z$. 由先前公式可导出 $p_{i}\phi=f_{i}(i=1,2)$. 反之, 若 $\phi:W\to Z$ 满足 $p_{i}\phi=f_{i}$, 则

$$
\phi=(\iota_{1}p_{1}+\iota_{2}p_{2})\phi=\iota_{1}f_{1}+\iota_{2}f_{2}
$$

<!-- page 95 -->

唯一确定了 $\varphi$. 因此 $(Z,p_{1},p_{2})$ 确实满足积的泛性质.

今假设 $X_{1}\overset{p_{1}}{\longleftarrow}Z\overset{p_{2}}{\longrightarrow}X_{2}$ 是积. 对于 $i=1,2$, 定义 $\iota_{i}:X_{1}\to Z$ 使得

$$
\forall j=1,2,\quad p_{j}\iota_{i}=\begin{cases}\text{id}_{X_i},&i=j,\\0,&i\neq j.\end{cases}
$$

仅须验证 $\iota_{1}p_{1}+\iota_{2}p_{2}=\mathrm{id}_{Z}$ 即可说明 $(Z,\iota_{1},\iota_{2},p_{1},p_{2})$ 是双积. 我们有

$$
p_{1}(\iota_{1}p_{1}+\iota_{2}p_{2})=p_{1}+0=p_{1}\circ\mathrm{id}_{Z},
$$

$$
p_{2}(\iota_{1}p_{1}+\iota_{2}p_{2})=0+p_{2}=p_{2}\circ\text{id}_{Z}.
$$

根据积的泛性质遂有 $\iota_{1}p_{1}+\iota_{2}p_{2}=\mathrm{id}_{Z}$. 反转箭头便得到余积的情形.

注记 3.4.10 审视证明可知同构 $\psi:X_{1}\sqcup X_{2}\overset{\sim}{\to}X_{1}\times X_{2}$ 可以取为由

$$
p_{j}\psi\iota_{i}=\begin{cases}\text{id}_{X_i},&i=j,\\0,&i\neq j\end{cases}
$$

刻画的态射, 其中 $\iota_{i}:X_{i}\to X_{1}\sqcup X_{2}$, $p_{i}:X_{1}\times X_{2}\to X_{i}$.

引理 3.4.11 设 $X$ 为 Ab-范畴 $\mathcal{C}$ 中对象. 以下性质等价.

(i) $X$ 是始对象,

(ii) $\mathrm{id}_{X}=0$,

(iii) $\operatorname{End}_{\mathcal{C}}(X)=\{0\}$,

(iv) $X$ 是终对象.

特别地, 如果 $X$ 是始对象或终对象, 则 $X$ 是零对象 (定义 2.4.1), 而 $0\in\operatorname{Hom}(X,\cdot)$ 是定义 2.4.3 中的零态射.

证明 设 $X$ 是 $\mathcal{C}$ 的始对象, 则群 $\operatorname{End}_{\mathcal{C}}(X)$ 仅有一个元素, 它只能是 $0=\operatorname{id}_{X}$, 故 (i) $\Longrightarrow$ (ii). 由于对每个 $Y$ 和 $f\in\operatorname{Hom}(X,Y)$ 都有 $f\circ\operatorname{id}_{X}=f$, 利用 $\mathbf{Ab}$-范畴的性质可以推出 (ii) $\Longrightarrow$ (iii) $\Longrightarrow$ (i). 反转箭头可知 (iv) 与其它条件等价. $\square$

定义 3.4.12 (加性函子与加性范畴) 称 Ab-范畴之间的函子 (见定义 3.4.2) 为加性函子. 若 Ab-范畴 $\mathcal{C}$ 有零对象 0, 而且任意 $X,Y\in\mathrm{Ob}(\mathcal{C})$ 有双积 $X\oplus Y$, 则称 $\mathcal{C}$ 为加性范畴.

先前举出的模范畴 $A$\text{-}Mod 是加性范畴的典型例子, 见推论 6.2.4. 函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 为加性函子当且仅当 $\operatorname{Hom}_{\mathcal{C}_1}(X,Y)\to\operatorname{Hom}_{\mathcal{C}_2}(FX,FY)$ 对每个 $X,Y$ 都是加法群同态.
命题 3.4.13 Ab-范畴之间的加性函子保持双积.

证明 若 $F:\mathcal{C}\to\mathcal{C}'$ 是加性函子, 而资料 $(\iota_{1},\iota_{2},p_{1},p_{2})$ 定义了 $\mathcal{C}$ 里的双积, 则资料

<!-- page 96 -->

$(F(\iota_{1}),F(\iota_{2}),F(p_{1}),F(p_{2}))$ 依然满足双积的条件. 原因在于双积是由等式而非箭头的存在性来定义的. $\square$

命题3.4.14 在加性范畴中任意有限个对象的积和余积存在，并且两者自然同构.

证明 两项的情形无非是关于双积的定理 3.4.9, 一般情形则按引理 2.7.11 的结合约束化到两项. $\square$

# 3.5 2-范畴一瞥

我们已经习惯将范畴的对象表示为点，而将态射表示为其间的箭头；这种图示中维度最高的构造是一维的箭头，所以不妨称范畴为1-范畴。忘掉箭头的范畴无非是集合，剩下的仅有零维的对象，所以集合可以设想为0-范畴。于是引出一个自然的问题：如何定义高阶范畴？本节仅探讨2阶的情形，换言之，我们要在点与箭头之外添上某些2维构造，称为2-胞腔。

2-范畴并非无端的空想，譬如例 3.5.3 考虑的 Cat 就是一个标准例子；另一个自然的例子是考虑拓扑空间（点），其间的连续映射（箭头），与映射之间的同伦（2-胞腔）。尽管想法简单，如何萃取合适的定义却是一大问题。以下定义的版本又称严格 2-范畴。

定义 3.5.1 一个 (严格) 2-范畴 $\mathcal{C}$ 意指以下资料

◇ 对象，或称 0-态射构成的集合 $\mathrm{Ob}(\mathcal{C})=\mathrm{Mor}_{0}(\mathcal{C})$;

◇ 1-态射构成的集合 $\mathrm{Mor}_{1}(\mathcal{C})=\bigsqcup_{X,Y\in\mathrm{Mor}_0(\mathcal{C})}\mathrm{Hom}(X,Y)$;

◇2-态射构成的集合 $\mathrm{Mor}_{2}(\mathcal{C})=\bigsqcup_{a,b\in\mathrm{Mor}_1(\mathcal{C})}\mathrm{Hom}(a,b)$.

习惯将 1-态射写成 $f:X\to Y$, 而 2-态射写成 $\theta:a\Rightarrow b$ 的形式. $\mathcal{C}$ 中有以下几种运算.

(i) 我们要求 $\mathcal{C}$ 的对象连同 $1$-态射构成一个 $(1-)$ 范畴.

(ii) 2-态射有纵, 横两种合成. 先看纵合成: 令 $X,Y$ 为对象, $f,g,h:X\to Y$ 为 1-态射, $\theta:f\Rightarrow g$, $\psi:g\Rightarrow h$ 为 2-态射, 则有纵合成 $\psi\circ\theta:f\Rightarrow h$, 图示为

![](../images/6393667c23408de0d9026ce3.png)

(iii) 接着看横合成. 令 $X,Y,Z$ 为对象, $X\xrightarrow[g]{f}Y$, $Y\xrightarrow[g']{f'}Z$ 为两对 1-态射, 而

<!-- page 97 -->

$\theta:f\Rightarrow g$ 和 $\psi:f'\Rightarrow g'$ 为 $2$-态射, 则有横合成 $\psi\circ\theta:f'f\Rightarrow g'g$, 图示为

![](../images/189e238f76879f30d2ca319d.png)

合成为

(iv) 形如 $X\xrightarrow[f]{\parallel\theta}Y$ 的图表称作 2-胞腔. 我们要求横合成满足严格的结合律 $\phi\circ(\psi\circ\theta)=(\phi\circ\psi)\circ\theta$，并且对每个对象 $X$ 都有横幺元（或者该叫横幺胞腔）$\mathrm{id}_{X,2}:\mathrm{id}_{X}\Rightarrow\mathrm{id}_{X}$，使得 $\theta\circ\mathrm{id}_{X,2}=\theta$，$\mathrm{id}_{X,2}\circ\psi=\psi$，只要上述横合成有意义.

![](../images/bba8a06effc1b5fc1df78199.png)

(v) 同样地, 要求 2-胞腔的纵合成满足严格结合律, 并且对每个 1-态射 $f$ 都有纵幺元 $\mathrm{id}_{f}:f\Rightarrow f$.

(vi) 纵幺元的横合成仍为纵幺元:

![](../images/5d662ab258d31702a4612215.png)

(vii) 纵横合成之间满足互换律：对于图表

![](../images/b8976c70a5bad102a3726678.png)

我们有

$$
\left(\psi'_{\text{纵}}\circ\theta'\right)_{\text{横}}\left(\psi_{\text{纵}}\circ\theta\right)=\left(\psi'_{\text{横}}\circ\psi\right)_{\text{纵}}\left(\theta'_{\text{横}}\circ\theta\right).
$$

注记 3.5.2 这里的定义显然违背了注记 2.2.11 的精神, 因为我们要求态射合成满足严格的结合律与幺元性质. 对于 2-范畴有些定义较为宽松, 同时也远为复杂的版本, 例如所谓的双范畴; 幸运的是双范畴也满足融贯定理, 也就是说任意双范畴皆等价于某个 2-范畴 (请对照幺半范畴的定义及其融贯定理 3.2.2). 这般的融贯现象对超过 2 阶的范畴不再成立. 篇幅所限, 就此打住.

例 3.5.3 2-范畴的典型例子是 Cat, 不妨先粗略地设想为 “范畴的范畴”, 这般朴素的想象很快会撞上集合论的困难. 在此我们必须选定一个 Grothendieck 宇宙 $\mathcal{U}$, 依约定

<!-- page 98 -->

2.1.4 区分范畴与小范畴. 现在可以定义 2-范畴 Cat 如下.

◇对象或0-态射：所有小范畴构成的集合，

◇ 1-态射: $\mathrm{Hom}(\mathcal{C}_{1},\mathcal{C}_{2})$ 定义为从 $\mathcal{C}_{1}$ 到 $\mathcal{C}_{2}$ 的函子所成集合.

◇ 2-态射: $\mathrm{Hom}(\alpha,\beta)$ 定义为自然变换 $\theta:\alpha\to\beta$ 所成的集合.

◇ 1-态射的合成定为函子合成; 2-态射的纵, 横两种合成各自定为自然变换的纵, 横合成.

纵横幺元的定义是显然的, 不必多说. 引理 2.2.7 确保 Cat 满足 2-范畴的公理.

若忘掉 Cat 的 2-态射, 只看其普通的范畴结构, 则 Cat 带有自然的幺半结构: 其中的运算 $\otimes$ 取为范畴的积 $\times$, 而幺元 $\mathbf{1}$ 是仅有一个态射的范畴 (回忆例 2.1.5). 注意到 $\times$ 可以理解为范畴 Cat 中的积, 而 $\mathbf{1}$ 是 Cat 的终对象, 因此这里的构造是例 3.1.3 的一个特殊情形.

注记 3.5.4 现在可以用充实范畴的想法理解 2-范畴. 设 $\mathcal{C}$ 为 2-范畴. 对其任意对象 $X,Y$，定义纵范畴 $\mathcal{V}(X,Y)$ 使得其对象为 1-态射 $f:X\to Y$ 而其态射为 2-态射 $\theta:f\Rightarrow g$，态射的合成由 2-态射的纵合成给出. 纵结合律和纵幺元 $\mathrm{id}_{f}:f\Rightarrow f$ 的性质确保 $\mathcal{V}(X,Y)$ 确实是范畴. 以下假设每个 $\mathcal{V}(X,Y)$ 皆是小范畴. 对于 $\mathbf{Cat}$，相应的纵范畴 $\mathcal{V}(\mathcal{C}_{1},\mathcal{C}_{2})$ 无非是非 2.3 所定义的函子范畴 $\mathrm{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})$.

重述 2-范畴 $\mathcal{C}$ 的结构如下:

◇ 对象集 $\mathrm{Ob}(\mathcal{C})$;

◇ 对任意 $X,Y\in\mathrm{Ob}(\mathcal{C})$, 指定一个范畴 $\mathcal{V}(X,Y)$;

◇ 对任意 $X,Y,Z\in\operatorname{Ob}(\mathcal{C})$, 指定二元函子

$$
\circ:\mathcal{V}(Y,Z)\times\mathcal{V}(X,Y)\to\mathcal{V}(X,Z);
$$

◇ 对任意 $X\in\operatorname{Ob}(\mathcal{C})$, 指定函子

$$
U_{X}:\mathbf{1}\to\mathcal{V}(X,X);
$$

◇我们要求函子○满足严格的结合律,而$U_{X}$对○满足幺元的性质.

实际上, 函子 $\circ:\mathcal{V}(Y,Z)\times\mathcal{V}(X,Y)\to\mathcal{V}(X,Z)$ 在其对象层面蕴藏了 1-态射的合成运算, 在其态射层面蕴藏了 2-态射的横合成运算, 可以验证它同时还蕴涵横幺元的性质与 2-范畴定义中的互换律. 选取函子 $U_{X}:1\to\mathcal{V}(X,X)$ 相当于在 $\mathrm{Hom}(X,X)$ 中标出一个对象, 这正是 $\mathrm{id}_{X}$.

综之，2-范畴无非是由 $\mathsf{Cat}$-充实的范畴：对于任意对象 $X,Y\in\mathrm{Ob}(\mathcal{C})$，我们把 $\mathrm{Hom}$-集 $\mathrm{Hom}(X,Y)$ 充实为纵范畴 $\mathcal{H}\mathrm{om}(X,Y):=\mathcal{V}(X,Y)$，后者是幺半范畴 $\mathsf{Cat}$ 的对象，如此一来就接上了充实范畴的定义 3.4.1.

定义 3.5.5 2-范畴之间的 2-函子与 2-自然变换按照 Cat-充实范畴的方法定义 (参看定义 3.4.2, 3.4.4).

<!-- page 99 -->

读者不妨试着写开这些定义．例如 2-函子的定义是将 $i$-态射映到 $i$-态射 (此处 $i=0,1,2$)，并保持这些态射的来源/目标，合成与幺元等诸般性质.

约定 3.5.6 我们对 2-范畴沿用处理自然变换 (即 2-范畴 Cat) 时引入的一些图表, 例如 §2.2 中形如

![](../images/d9f980c7bc2eb9b5f20eb8d3.png)

的横合成, 其确切含义是将 1-态射 $h,k$ 各自 “拉开” 成 2-胞腔 $\mathrm{id}_{h},\mathrm{id}_{k}$, 再进行横合成. 同理, 注记 2.6.6 中引入的图表

![](../images/113afc7be9ac59de2b1da014.png)

代表2-范畴中的合成

![](../images/b3094816351e7280b3b4ebf5.png)

注记 3.5.7 在 §2.6 探讨的伴随对 $(F,G,\eta,\varepsilon)$ 可以用 2-范畴的语言改写. 设

$$
X\xleftarrow[f]{g}Y
$$

为 2-范畴 $\mathcal{C}$ 中的一对 1-态射，而 $\eta:\mathrm{id}_{X}\Rightarrow gf$ 和 $\varepsilon:fg\Rightarrow\mathrm{id}_{Y}$ 是 2-态射。若它们满足注记 2.6.6 中的三角等式，则称 $(f,g,\eta,\varepsilon)$ 是伴随对。取 $\mathcal{C}=\mathbf{Cat}$ 就回到伴随对的经典定义。伴随函子的许多性质可以推广到 2-范畴情形，例如伴随等价定理 2.6.12 的证明就完全可以照搬。

# 习题

1. 对于一般幺半范畴中的对象 $X_{1},\ldots,X_{n}$, 有种种方式能构作它们的 $n$-重 $\otimes$ 运算, 取决于安插括号的方法, 如 $\cdots\otimes(X_{i}\otimes X_{i+1})\cdots$ 等等. 证明括号的放法恰有 $\frac{1}{n+1}\binom{2n}{n}$ 种. 提示此即组合学中的 Catalan 数.

2. 证明对任意幺半范畴, End(1) 对态射的合成交换. ⎢提示应用引理 3.1.5 和 $(f\otimes\mathrm{id})(\mathrm{id}\otimes g)=f\otimes g=(\mathrm{id}\otimes g)(f\otimes\mathrm{id})$.

![](../images/6b79d418c7af13fa1b3267a0.png)

<!-- page 100 -->

3. 考虑全体有限全序集和保序映射所成范畴 $\mathrm{On}_{f}$. 对于有限全序集 $\sigma,\tau$, 在 $\sigma\sqcup\tau$ 上定义唯一的全序使得 $\sigma$ 和 $\tau$ 到 $\sigma\sqcup\tau$ 的嵌入是保序的, 而且 $\sigma$ 中的元素总小于 $\tau$ 中元素. 证明 $\sqcup$ 赋予 $\mathrm{On}_{f}$ 自然的幺半范畴结构, 其幺元是空集.

4. 承上, 说明存在唯一的同构 $c(\sigma,\tau):\sigma\sqcup\tau\overset{\sim}{\to}\tau\sqcup\sigma$, 证明 $(\mathrm{On}_{f},\sqcup,c)$ 构成对称幺半范畴.

5. 本题假定读者熟悉向量空间的张量积. 令 $V$ 为域 $\mathbb{k}$ 上的向量空间, $R$ 为 $V\otimes V$ 的线性自同构, 相应的杨–Baxter 方程定义作

$$
(R\otimes\mathrm{id}_{V})(\mathrm{id}_{V}\otimes R)(R\otimes\mathrm{id}_{V})=(\mathrm{id}_{V}\otimes R)(R\otimes\mathrm{id}_{V})(\mathrm{id}_{V}\otimes R),
$$

其中每一项都是 $V\otimes V\otimes V$ 的线性自同构. 设 $\{e_{i}\}_{i\in I}$ 是 $V$ 的基, 将 $R$ 按 $R(e_{i}\otimes e_{j})=\sum_{k,l}R_{i,j}^{k,l}e_{k}\otimes e_{l}$ 展开, 那么上述方程化作

$$
\forall i,j,k,l,m,n,\quad\sum_{p,q,y}R_{i,j}^{p,q}R_{q,k}^{y,n}R_{p,y}^{l,m}=\sum_{y,q,r}R_{j,k}^{q,r}R_{i,q}^{l,y}R_{y,r}^{m,n}.
$$

显然此方程不易求解. 如果 $\mathcal{V}$ 是 $(\mathrm{Vect}(\Bbbk),\otimes,\ldots)$ 的一个幺半子范畴, 且具有辫结构 $c$, 那么对任意 $V\in\mathrm{Ob}(\mathcal{V})$, 从 $R:=c(V,V)$ 可得出杨–Baxter 方程的解. 这些方程和一些量子可积系统密切相关. 这也解释了命题 3.3.6 的背景. 请验证上述论断.

现在引进参数 $q\in\mathbb{k}^{\times}$. 对于有限维 $\mathbb{k}$-向量空间 $V=\bigoplus_{i=1}^{h}\mathbb{k}e_{i}$, 证明

$$
R(e_{i}\otimes e_{j})=\begin{cases}e_{j}\otimes e_{i},&i<j,\\qe_{i}\otimes e_{j},&i=j,\\e_{j}\otimes e_{i}+(q-q^{-1})e_{i}\otimes e_{j},&i>j\end{cases}
$$

给出 Yang–Baxter 方程的解, 并且满足 $(R-q\cdot\mathrm{id}_{V\otimes V})(R+q^{-1}\cdot\mathrm{id}_{V\otimes V})=0$. 当 $q=1$ 时它退化为 $\mathsf{Vect}(\Bbbk)$ 上标准的辫结构 $v\otimes w\mapsto w\otimes v$.

6. 设 $(\mathcal{V},\otimes,\ldots)$ 为幺半范畴. 为简便起见, 以下设其为严格幺半范畴, 省略结合约束等态射和括号. 定义幺半范畴 $Z(\mathcal{V})$ 使得:

◇ 其对象为 $(X,\Phi)$，其中 $X$ 是 $\mathcal{V}$ 的对象而 $\Phi:(X\otimes-)\overset{\sim}{\to}(-\otimes X)$ 是函子的同构，我们进一步要求对所有对象 $Y,Z$，下图交换.

![](../images/b458a6aab8f8b6be91c6b9fd.png)

◇ 从 $(X,\Phi)$ 到 $(Y,\Psi)$ 的态射取为所有满足下式的 $f\in\mathrm{Hom}_{\mathcal{V}}(X,Y)$

$$
\forall Z\in\mathrm{Ob}(\mathcal{V}),\quad(\mathrm{id}_{Z}\otimes f)\Phi_{Z}=\Psi_{Z}(f\otimes\mathrm{id}_{Z})\in\mathrm{Hom}_{\mathcal{V}}(X\otimes Z,Z\otimes Y);
$$

◇ 取 $(X,\Phi)\otimes(Y,\Psi)$ 为 $(X\otimes Y,(\Phi\otimes\mathrm{id})(\mathrm{id}\otimes\Psi))$. 定义 $Z(\mathcal{V})$ 之幺元为 $(\mathbf{1},(\mathrm{id}_{X})_{X\in\mathrm{Ob}(\mathcal{V})})$.
验证这确实给出幺半范畴. 此外 $Z(\mathcal{V})$ 具有自然的辫结构, 试阐明之. 范畴 $Z(\mathcal{V})$ 称为 $\mathcal{V}$ 的 Drinfeld 中心, 这是幺半群中心的一种范畴化.

<!-- page 101 -->

7. 验证例 3.4.7 中 Ab-范畴的刻画确实符合充实范畴的一般理论.

8. 对给定的函子 $\mathcal{A}\xrightarrow{S}\mathcal{C}\xleftarrow{T}\mathcal{B}$，按定义 2.4.7 构造范畴 $(S/T)$（回忆其对象形如 $(A,B,f)$）及投影函子 $P,Q$。定义态射 $\alpha:SP\to TQ$ 为 $SP(A,B,f)=\left[SA\xrightarrow{f}TB\right]=TQ(A,B,f)$。证明 $\alpha$ 确实是函子间的态射，而且

$$
\begin{array}{c}(S/T)\xrightarrow{P}\mathcal{A}\\\Big\downarrow\xleftarrow{\alpha}\Big\downarrow^{S}\\\mathcal{B}\xrightarrow[T]{}\mathcal{C}\end{array}
$$

是 2-范畴 Cat 中的 2-胞腔.

<!-- page 102 -->
