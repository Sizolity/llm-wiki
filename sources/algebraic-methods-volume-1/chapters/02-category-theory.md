<!-- 来源: algebraic-methods-volume-1.pdf | PDF 页: 33-76 | 第 2 章 范畴论基础 | engine: OXR API -->

<!-- page 33 -->

# 第二章 范畴论基础

概括地说, 范畴是由对象及其间的态射组成的数学结构, 从对象 $X$ 到对象 $Y$ 的态射 $f$ 习惯以箭头来表述

$$
X\overset{f}{\to}Y;
$$

而函子则可视作是范畴间保持箭头结构的某种 “映射”，函子之间的关系由自然变换描述。这套体系原是 Eilenberg 与 MacLane [10] 为研究代数拓扑学而引进的，它很快便发展为一门深入的学科，并成为同调代数，同伦论和代数几何等领域的基本语言。

数学中考虑的范畴经常以一类特定的结构为对象，例如群，环，向量空间，偏序集，拓扑空间等，而范畴中的态射经常是保结构的映射，如群同态，连续映射等．函子与自然变换在这种种结构之间搭起桥梁．譬如代数拓扑学中的同调群 $X\mapsto H_{n}(X,\mathbb{Z})$ 就是一族从拓扑空间范畴 Top 到交换群范畴 Ab 的函子 $(n=0,1,2,\ldots)$ 。范畴论的本意不止于研究它们各自的性质，还在于研究其间的联系．

范畴视角的特色正在于重视关联甚于数学对象本身, 并以同构代替严格等式, 最明显的例证是代数学中无所不在的泛性质. 是以从集合过渡到范畴不仅意味着在抽象的梯级上爬得更高, 还包含思维范式的转变. 数学中常见的 “自然映射” 和 “典范映射” 等说法, 在范畴框架下都能得到允当的解释.

一如所有成功的数学理论, 范畴论的成果远远超出了创立时的初衷. 纳结构于范畴的想法符合 Bourbaki 学派的数学观, 但是它仅反映了实践的一隅. 范畴里的对象未必是建立在集合上的结构, 而态射也未必是映射. 以下例子借自 [7] 中 Baez 和 Stay 的文章, 也敬邀读者进一步阅读原文:

<!-- page 34 -->

<table><tr><td></td><td>拓扑学(配边理论)</td><td>量子物理</td><td>数理逻辑(形式演绎系统)</td><td>计算机科学(带类型的λ-演算)</td></tr><tr><td>对象</td><td>流形</td><td>物理系统</td><td>命题</td><td>资料型态</td></tr><tr><td>态射</td><td>配边关系</td><td>过程</td><td>证明</td><td>程序</td></tr></table>

当然, 物理方面的应用终归要由实践来检验.

实用中往往会考虑带有特殊结构的范畴．幺半范畴是最常见的结构之一, 其中具有类似于乘法的操作, 我们将在下一章作进一步探讨.

关于范畴论的发展简史, 可参看 MacLane 在 [29] 给出的注记和文献, 哲学面向的评述请见 [31].

# 阅读提示

学习这部分的诀窍在于掌握例子．只要对代数结构有最初步的概念，可以尝试先掌握函子，自然变换与范畴等价的定义，交换图表的操作，以及§2.7中积和余积的泛性质刻画．时机成熟时再补全其余．然而本章介绍的所有概念终归都是必要的；一旦读者对具体的代数构造有了进一步感觉，就应该试着以泛性质，伴随函子和极限这些范畴概念交互印证．

为避免某些集合论的悖论, 我们必要时会采用 Grothendieck 宇宙的语言 (见 §1.5) 避开矛盾; 初学者可无视之. 然而集合的大小对于范畴的性质有实实在在的影响, 命题 2.8.2 是为一例.

# 2.1 范畴与态射

据范畴论的创立者 MacLane 自述，他定义函子的初衷是为了解释自然变换何以“自然”，为了说清何谓函子，方引入对象与态射的严格定义．然而在陈述理论时我们不得不逆序进行．

定义2.1.1 一个范畴C系指以下资料:

1. 集合 $\mathrm{Ob}(\mathcal{C})$, 其元素称作 $\mathcal{C}$ 的对象.

2. 集合 $\operatorname{Mor}(\mathcal{C})$，其元素称作 $\mathcal{C}$ 的态射，配上一对映射 $\operatorname{Mor}(\mathcal{C})\xrightarrow{s}^{\mathcal{C}}\operatorname{Ob}(\mathcal{C})$，其中 $s$ 和 $t$ 分别给出态射的来源和目标。对于 $X,Y\in\operatorname{Ob}(\mathcal{C})$，一般习惯记 $\operatorname{Hom}_{\mathcal{C}}(X,Y):=s^{-1}(X)\cap t^{-1}(Y)$ 或简记为 $\operatorname{Hom}(X,Y)$，称为 $\operatorname{Hom}$-集，其元素称为从 $X$ 到 $Y$ 的态射。

3. 对每个对象 $X$ 给定元素 $\mathrm{id}_{X}\in\mathrm{Hom}_{\mathcal{C}}(X,X)$，称为 $X$ 到自身的恒等态射.

<!-- page 35 -->

4. 对于任意 $X,Y,Z\in\mathrm{Ob}(\mathcal{C})$, 给定态射间的合成映射

$$
\circ:\mathrm{Hom}_{\mathcal{C}}(Y,Z)\times\mathrm{Hom}_{\mathcal{C}}(X,Y)\longrightarrow\mathrm{Hom}_{\mathcal{C}}(X,Z)
$$

$$
(f,g)\longmapsto f\circ g,
$$

不致混淆时常将 $f\circ g$ 简记为 $fg$. 它满足

(i) 结合律：对于任意态射 $h,g,f\in\operatorname{Mor}(\mathcal{C})$，若合成 $f(gh)$ 和 $(fg)h$ 都有定义，则

$$
f(gh)=(fg)h.
$$

故两边可以同写为 $f\circ g\circ h$ 或 $fgh$;

(ii) 对于任意态射 $f\in\operatorname{Hom}_{\mathcal{C}}(X,Y)$, 有

$$
f\circ\text{id}_{X}=f=\text{id}_{Y}\circ f.
$$

◇注意到 $id_{X}$ 被其性质唯一确定. 对象与态射集皆空的范畴称为空范畴, 记为 0.

◇ 一般也将 $f\in\operatorname{Hom}_{C}(X,Y)$ 写作 $f:X\to Y$ 或 $X\xrightarrow{f}Y$, 故态射有时又叫作箭头. 态射的合成对应于箭头的头尾衔接. 图表加箭头是讨论范畴的方便语言. 其中最常用的是交换图表的概念, “交换” 意指箭头的合成殊途同归, 例如以下图表

![](../images/4e441ca8fa50120e05281afb.png)

的交换性分别等价于 $gf=h$ 和 $vu=yx$. 态射的名称 (如 $f,g$ 等等) 如自明或不重要, 则常从图表中省去.

◇ 对于态射 $f:X\to Y$，若存在 $g:Y\to X$ 使得 $fg=\mathrm{id}_{Y}$，$gf=\mathrm{id}_{X}$，则称 $f$ 是同构 (或称可逆，写作 $f:X\to Y$)，而 $g$ 称为 $f$ 的逆，从恒等态射的性质易见逆若存在则唯一。从 $X$ 到 $Y$ 的同构集记为 $\mathrm{Isom}_{\mathcal{C}}(X,Y)$.

◇记 $\mathrm{End}_{\mathcal{C}}(X):=\mathrm{Hom}_{\mathcal{C}}(X,X)$，$\mathrm{Aut}_{\mathcal{C}}(X):=\mathrm{Isom}_{\mathcal{C}}(X,X)$，分别称作 $X$ 的自同态集和自同构集。这些集合在二元运算 $\circ$ 下封闭：用代数的语言来说，$\mathrm{End}(X)$ 是幺半群 (定义 4.1.1)，而 $\mathrm{Aut}(X)$ 是群 (定义 4.1.2).

# 定义2.1.2 称 $\mathcal{C}'$ 是 $\mathcal{C}$ 的子范畴, 如果

(i) $\text{Ob}(\mathcal{C}')\subset\text{Ob}(\mathcal{C})$;

(ii) $\operatorname{Mor}(\mathcal{C}')\subset\operatorname{Mor}(\mathcal{C})$, 并保持恒等态射;

(iii) 来源/目标映射 $\operatorname{Mor}(\mathcal{C}')\xrightarrow[s]{t}\operatorname{Ob}(\mathcal{C}')$ 是由 $\mathcal{C}$ 限制而来的, 而且

<!-- page 36 -->

(iv) $\mathcal{C}'$ 中态射的合成也是由 $\mathcal{C}$ 限制而来的.

简言之, 对任意 $\mathcal{C}'$ 中对象 $X,Y$, 有包含关系 $\mathrm{Hom}_{\mathcal{C}'}(X,Y)\subset\mathrm{Hom}_{\mathcal{C}}(X,Y)$, 它与态射的合成兼容. 如果 $\mathrm{Hom}_{\mathcal{C}'}(X,Y)=\mathrm{Hom}_{\mathcal{C}}(X,Y)$ 则称 $\mathcal{C}'$ 是全子范畴.

我们得留意一些集合论的小麻烦. 以下总假设已选定一个宇宙 $\mathcal{U}$; 相关概念见诸§1.5.

定义 2.1.3 一个范畴 $\mathcal{C}$ 称作是 $\mathcal{U}$-范畴, 如果对任意对象 $X,Y$, 集合 $\operatorname{Hom}_{\mathcal{C}}(X,Y)$ 都是 $\mathcal{U}$-小集. 如果态射集 $\operatorname{Mor}(\mathcal{C})$ 也是 $\mathcal{U}$-小集, 则称之为 $\mathcal{U}$-小范畴.

有些文献将 $U$-范畴称为局部 $U$-小范畴.

范畴 $\mathcal{C}$ 是 $\mathcal{U}$-小范畴当且仅当它是 $\mathcal{U}$-范畴且 $\operatorname{Ob}(\mathcal{C})$ 是 $\mathcal{U}$-小集. 这是因为 $X\mapsto\mathrm{id}_{X}$ 将 $\operatorname{Ob}(\mathcal{C})$ 嵌入 $\operatorname{Mor}(\mathcal{C})$ . 我们将一个群 (或环, 拓扑空间等等结构) 称为 $\mathcal{U}$-群 (或 $\mathcal{U}$-环, $\mathcal{U}$-拓扑空间等), 如果它作为集合是一个 $\mathcal{U}$-集合. 不致混淆时, 也简称作小集, 小群等等.

约定 2.1.4 既已经选定宇宙, 此后如不另外说明, 我们将略去符号 $\mathcal{U}$ 而将集合, 群等理解为 $\mathcal{U}$-集, $\mathcal{U}$-群等. 所论的范畴如不另外说明都是 $\mathcal{U}$-范畴.

根据假设 1.5.2, 对任意范畴 $\mathcal{C}$, 总是可以扩大宇宙 $\mathcal{U}$ 使得 $\mathcal{C}$ 是 $\mathcal{U}$-小范畴.

例2.1.5 考虑几个基本例子.

1. 预序集（定义 1.2.1）等同于任两个对象间至多只有一个态射的范畴：对于预序集 $(P,\leq)$，定义范畴使得其对象集为 $P$，而存在态射 $p\to p'$ 当且仅当 $p\leq p'$，此时这样的态射唯一。特别地，根据 §1.2 对有限序数的递归定义，任意 $n\in\mathbb{Z}_{\geq0}$ 视为序数等同于全序集 $\{0,\ldots,n-1\}$，而 $0$ 等同于 $\varnothing$。相应的范畴记为 $\mathbf{n}$，其结构可以形象地表为

$$
0\to1\to\cdots\to(n-1)\quad(略去恒等态射).
$$

作为特例, 0 给出空范畴 0, 而 1 给出恰有一个对象和一个态射的范畴 1.

2. 令 Set 为所有集合构成的范畴, 对象 $X,Y$ 之间的态射定义为集合 $X$ 到 $Y$ 的映射. 态射的合成就是映射的合成, 而恒等态射无非是恒等映射. 这是一个 $\mathcal{U}$-范畴.

3. 带基点的集合范畴 $\mathsf{Set}_{\bullet}$ 定义如下：对象是所有 $(X,x)$，其中 $X$ 是集合而 $x\in X$（所谓基点），从 $(X,x)$ 到 $(Y,y)$ 的态射是满足 $f(x)=y$ 的映射 $f:X\to Y$.

4. 令 Grp 为所有群构成的范畴, 对象之间的态射定义为群同态, 态射的合成与恒等态射定义与 Set 情形相同.

5. 令 Ab 为所有交换群 (或称 Abel 群, 二元运算用加法 + 表示) 构成的范畴, 态射的定义与 Grp 的情形相同. 它是 Grp 的全子范畴. 注意到交换群的同态可以相加, 因此对于任两个交换群 X, Y, 同态集 Hom(X, Y) 不仅是一个集合, 它还具

<!-- page 37 -->

有交换群的结构 (群运算记作 +), 这使得合成映射 $\mathrm{Hom}(Y,Z)\times\mathrm{Hom}(X,Y)\to\mathrm{Hom}(X,Z)$ 满足双线性:

$$
(f+g)h=fh+gh,\quad h(f+g)=hf+hg.
$$

这是 Ab-范畴的一个特殊情形, 将于例 3.4.7 进一步探讨.

6. 令 Top 为所有拓扑空间构成的范畴，空间皆假定为 Hausdorff 的，态射定义为连续映射，合成与恒等态射的定义同上；类似地定义带基点的拓扑空间范畴 Top. 我们也希望赋予同态集 Hom(X,Y) 额外的结构，例如紧开拓扑（见 [57, §9.3]），使得 Hom(Y,Z) × Hom(X,Y) → Hom(X,Z) 成为连续映射；我们更希望能有自然的同构

$$
\text{Hom}(X\times Y,Z)\xrightarrow{\sim}\text{Hom}(X,\text{Hom}(Y,Z)).
$$

相关的点集拓扑问题颇为棘手, 为了在确保良好的范畴性质的同时容许充分广的拓扑空间, 在同伦论里一般选用 Top 的一个子范畴 CGHaus, 称为紧生成 Hausdorff 空间范畴; 详见 [32, Chapter 5].

7. 选定一个域 $\mathbb{k}$, 令 $\mathsf{Vect}(\mathbb{k})$ 为 $\mathbb{k}$ 上所有向量空间构成的范畴, 态射为线性映射. 类此定义有限维向量空间范畴 $\mathsf{Vect}_{f}(\mathbb{k})$, 它是 $\mathsf{Vect}(\mathbb{k})$ 的全子范畴.

8. 给定集合 $S$, 定义相应的离散范畴 $\mathsf{Disc}(S)$: 其对象集为 $S$ 而态射仅有恒等态射 $\{\mathrm{id}_{x}:x\in S\}$.

我们会在 §3.4 进一步探讨态射集上的额外结构.

注记 2.1.6 如果不用约定 2.1.4 而径直考虑所有集合, 所有群等等构成的范畴, 则会面临悖论, 因为所有集合的全体并不构成集合. 常见的一种做法是区分类和集, 并要求对象全体成一个类 $\mathrm{Ob}(\mathcal{C})$, 而任一个态射集 $\mathrm{Hom}_{\mathcal{C}}(X,Y)$ 是集合. 用 ZFC 谈论类较为迂回, 而 NBG 集合论则特别适应于这个办法. 将真类引入范畴论公理会造成不少麻烦, 之后要讨论的函子范畴是一个例子. 因此我们宁可引入宇宙的概念, 并假设所考察的数学对象都是 $U$-小的. 读者可参阅 §1.5 的讨论.

单射和满射的概念有自然的范畴论推广.

定义 2.1.7 设 $X,Y$ 为范畴 $\mathcal{C}$ 中的对象, $f:X\to Y$ 为态射.

◇ 称 $f$ 为单态射, 如果对任何对象 $Z$ 和任一对态射 $g,h:Z\to X$ 有 $fg=fh\iff g=h$ (左消去律);

◇ 称 $f$ 为满态射, 如果对任何对象 $Z$ 和任一对态射 $g,h:Y\to Z$ 有 $gf=hf\iff g=h$ (右消去律).

<!-- page 38 -->

如存在 $g$ 使得 $gf=\mathrm{id}_{X}$, 则称 $f$ 左可逆而 $g$ 是它的一个左逆; 类似地, 若 $fg=\mathrm{id}_{Y}$ 则称 $f$ 右可逆而 $g$ 是个右逆.

显然左可逆蕴涵单, 而右可逆蕴涵满. 一个态射可逆当且仅当它左右皆可逆.

在范畴 Set, Grp 和 Vect($\Bbbk$) 中, 态射的单性与满性分别等价于集合论意义下的单射和满射, 而且既单又满的态射恰好是同构. 对其他范畴则略有区别. 例如在 Top 中, 态射 $f:X\to Y$ 有稠密的像便是满态射. 而在复拓扑向量空间范畴 TopVect($\mathbb{C}$) 中, 存在许多连续线性映射 $f:V\to W$, 使得 $f$ 是双射而非开映射, 这样的态射既单且满, 却不是同构.

定义2.1.8 若一个范畴 $\mathcal{C}$ 中的所有态射都可逆, 则称之为广群.

广群可作如下理解．只有一个对象的范畴与幺半群一一对应：相应的幺半群是$\mathrm{End}(x)$，其中$x$是唯一对象．那么群无非是只有一个对象的广群．由于广群里的箭头都是同构，它适合用来表述数学对象的分类问题．

例 2.1.9 (基本广群) 首先回顾些基础的拓扑概念, 细节可参看 [50, 第四章] 或 [57, §10.1]. 设 $X$ 是拓扑空间, 两点 $x,y$ 之间的道路意指连续映射 $f:[0,1]\to X$ 使得 $f(0)=x,f(1)=y$. 道路的合成无非是头尾相接: 对于 $x,y,z\in X$ 和道路 $f$ ($x$ 到 $y$), $f'$ ($y$ 到 $z$), 定义从 $x$ 到 $z$ 的道路 $f''$ 为

$$
f''(t)=\begin{cases}f(2t),&0\leq t\leq\frac{1}{2},\\f'(2t-1),&\frac{1}{2}<t\leq1.\end{cases}
$$

两条 $x,y$ 之间的道路 $f,f'$ 称为（定端）同伦的，如果存在连续映射 $F:[0,1]^{2}\to X$ 使得对每个 $t\in[0,1]$，$F(\cdot,t)$ 都是 $x,y$ 间的道路，而且 $F(\cdot,0)=f$，$F(\cdot,1)=f'$。同伦构成一个等价关系。易见道路的合成可以在同伦类的层次定义。

![](../images/3ec4dbffa5c52924c1b8ee92.png)

空间 $X$ 的基本广群 $\Pi_{1}(X)$ 定义为如下范畴, 其对象是 $X$ 中的点, 对任意 $x,y\in X$, 态射集 $\operatorname{Hom}(x,y)$ 定义为所有从 $x$ 到 $y$ 的道路类; 态射的合成定义为道路类的合成, 而恒等态射 $\mathrm{id}_{x}$ 由静止道路 $\forall t$, $\mathrm{id}_{x}(t)=x$ 表之. 对于给定的态射 $f:x\to y$ (视同同伦类中的某个代表元), 其逆可以取为反向道路

$$
f^{-1}(t):=f(1-t),\quad0\leq t\leq1.
$$

<!-- page 39 -->

可以验证这些操作都是良定的, 并使得 $\Pi_{1}(X)$ 成为广群. 注意到 $\operatorname{Aut}(x)=\operatorname{Hom}(x,x)$ 正好是以 $x$ 为基点的基本群 $\pi_{1}(X,x)$.

基本群是拓扑学中重要的不变量, 它为每个空间 $X$ 指定一个相应的代数结构 (群). 基本广群可以视为再高一阶的不变量: 它为 $X$ 指定一个范畴. 进一步的讨论见 [32, Chapter 2]. 但读者应该留意到还有大量的拓扑信息被 $\Pi_{1}(X)$ 的范畴结构遗漏了: 除了道路的同伦类, 我们应该计入道路间的所有同伦等价, 还可以设想同伦之间更有同伦, 直至无穷. 凡此种种都必须以更高阶的范畴语言反映.

最后介绍一个简单而方便的概念: 反范畴.

定义2.1.10 对于任意范畴 $\mathcal{C}$, 其反范畴 $\mathcal{C}^{\text{op}}$ 定义如下:

◇ $\mathrm{Ob}(\mathcal{C}^{\mathrm{op}})=\mathrm{Ob}(\mathcal{C})$,

◇ 对任意对象 $X,Y$, $\text{Hom}_{\mathcal{C}^{\text{op}}}(X,Y):=\text{Hom}_{\mathcal{C}}(Y,X)$,

◇ 态射 $f\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(Y,Z)$, $g\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(X,Y)$ 在 $\mathcal{C}^{\mathrm{op}}$ 中的合成 $f\circ^{\mathrm{op}}g$ 定义为 $\mathcal{C}$ 中的反向合成 $g\circ f$,

◇ 恒等态射定义同 $\mathcal{C}$.

容易验证 $\mathcal{C}^{\mathrm{op}}$ 满足范畴定义, 而且 $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}}=\mathcal{C}$. 一句话, $\mathcal{C}^{\mathrm{op}}$ 的构造就是反转箭头, 反转后范畴论的公理依然成立, 范畴论中的这种对称性也称作对偶原理. 举例明之, $\mathcal{C}^{\mathrm{op}}$ 中的单态射无非是 $\mathcal{C}$ 中的满态射. 在处理许多范畴论性质时, 善用对称性能省事不少.

# 2.2 函子与自然变换

定义 2.2.1 (函子) 设 $\mathcal{C}',\mathcal{C}$ 为范畴. 一个函子 $F:\mathcal{C}'\to\mathcal{C}$ 意谓以下资料:

(i) 对象间的映射 $F:\mathrm{Ob}(\mathcal{C}')\to\mathrm{Ob}(\mathcal{C})$.

(ii) 态射间的映射 $F:\mathrm{Mor}(\mathcal{C}')\to\mathrm{Mor}(\mathcal{C})$, 使得

◇$F$ 与来源和目标映射相交换 (即 $sF=Fs$, $tF=Ft$), 等价的说法是对每个$X,Y\in\operatorname{Ob}(\mathcal{C}')$ 皆有映射 $F:\operatorname{Hom}_{\mathcal{C}'}(X,Y)\to\operatorname{Hom}_{\mathcal{C}}(FX,FY)$;

$\diamondF(g\circ f)=F(g)\circ F(f),F(\mathrm{id}_{X})=\mathrm{id}_{FX}.$

对于 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$, $G:\mathcal{C}_{2}\to\mathcal{C}_{3}$, 合成函子 $G\circ F:\mathcal{C}_{1}\to\mathcal{C}_{3}$ 的定义是显然的: 取合成映射

$$
\mathrm{Ob}(\mathcal{C}_{1})\xrightarrow{F}\mathrm{Ob}(\mathcal{C}_{2})\xrightarrow{G}\mathrm{Ob}(\mathcal{C}_{3}),
$$

$$
Mor(\mathcal{C}_{1})\xrightarrow{F}Mor(\mathcal{C}_{2})\xrightarrow{G}Mor(\mathcal{C}_{3}).
$$

旧文献常将上述函子称为 $\mathcal{C}'$ 到 $\mathcal{C}$ 的共变函子, 而称形如 $F:(\mathcal{C}')^{\mathrm{op}}\to\mathcal{C}$ 的函子为反变函子.

<!-- page 40 -->

注记 2.2.2 从 $\mathcal{C}'$ 到 $\mathcal{C}$ 和从 $(\mathcal{C}')^{\mathrm{op}}$ 到 $\mathcal{C}^{\mathrm{op}}$ 的函子是一回事. 为资区分, 对于函子 $F:\mathcal{C}'\to\mathcal{C}$, 反范畴间的相应函子记为 $F^{\mathrm{op}}:(\mathcal{C}')^{\mathrm{op}}\to\mathcal{C}^{\mathrm{op}}$.

定义 2.2.3 对于函子 $F:\mathcal{C}'\to\mathcal{C}$,

1. 称 $F$ 是本质满的, 若 $C$ 中任一对象都同构于某个 $FX$;

2. 称 $F$ 是忠实的, 若对所有 $X,Y\in\operatorname{Ob}(\mathcal{C}')$ 映射 $\operatorname{Hom}_{\mathcal{C}'}(X,Y)\to\operatorname{Hom}_{\mathcal{C}}(FX,FY)$ 都是单射;

3. 称 $F$ 是全的, 如果上述映射对所有 $X,Y\in\operatorname{Ob}(\mathcal{C}')$ 都是满射.

例2.2.4 数学中用到的函子说之不尽, 略举数端如下.

1. 子范畴 $\mathcal{C}'\subset\mathcal{C}$ 显然给出一个包含函子 $\iota:\mathcal{C}'\hookrightarrow\mathcal{C}$; 包含函子总是忠实的, 它是全函子当且仅当 $\mathcal{C}'$ 是全子范畴. 取 $\mathcal{C}'=\mathcal{C}$ 就得到恒等函子 $\mathrm{id}_{\mathcal{C}}:\mathcal{C}\to\mathcal{C}$.

2. 考虑群范畴 Grp。对于任一个群 $G$，总是可以忘掉 $G$ 的群结构而视之为集合，群同态当然也可以视为集合间的映射，此程序给出忘却函子 $\mathbf{Grp}\to\mathbf{Set}$。准此要领可对其他结构定义忘却函子，例如 $\mathbf{Top}\to\mathbf{Set}$（忘掉空间的拓扑结构），$\mathbf{Vect}(\mathbb{k})\to\mathbf{Ab}$（忘掉 $\mathbb{k}$-向量空间 $V$ 的纯量乘法，只看它的加法群 $(V,+)$，这里 $\mathbb{k}$ 是任意域）等等，不一一列举。这类函子显然忠实而非全。

3. 考虑域 $\mathbb{k}$ 上的向量空间范畴 $\mathsf{Vect}(\mathbb{k})$. 对于任意 $\mathbb{k}$-向量空间 $V$, 定义其对偶空间

$$
V^{\vee}:=\mathrm{Hom}_{\Bbbk}(V,\Bbbk)=\{\Bbbk-\text{线性映射 }V\to\Bbbk\}.
$$

任一线性映射 $f:V_{1}\to V_{2}$ 诱导对偶空间的反向映射

$$
f^{\vee}:V_{2}^{\vee}\longrightarrow V_{1}^{\vee},
$$

$$
[\lambda:V_{2}\to\mathbb{k}]\longmapsto\lambda\circ f.
$$

易见 $D:V\mapsto V^{\vee}$, $f\mapsto f^{\vee}$ 定义了函子 $D:\mathrm{Vect}(\Bbbk)^{\mathrm{op}}\to\mathrm{Vect}(\Bbbk)$, 可以验证 $D$ 是忠实的. 根据注记 2.2.2, 我们有合成函子 $DD^{\mathrm{op}}:\mathrm{Vect}(\Bbbk)\to\mathrm{Vect}(\Bbbk)$.

将 $D$ 限制于有限维向量空间，便得到函子 $D:\mathrm{Vect}_{f}(\Bbbk)^{\mathrm{op}}\to\mathrm{Vect}_{f}(\Bbbk)$ 和 $DD^{\mathrm{op}}:\mathrm{Vect}_{f}(\Bbbk)\to\mathrm{Vect}_{f}(\Bbbk)$. 分别称为对偶和双对偶函子.

4. 对于任意群 $G$，定义导出子群 $G_{\mathrm{der}}$ 为子集 $\{xyx^{-1}y^{-1}:x,y\in G\}$ 生成的正规子群。商群 $G/G_{\mathrm{der}}$ 是交换群，称作 $G$ 的 Abel 化（参看引理 4.7.3）。对于任意群同态 $\varphi:G\to H$，从定义可看出 $\varphi(G_{\mathrm{der}})\subset H_{\mathrm{der}}$，因此 $\varphi$ 诱导出交换群的同态 $\bar{\varphi}:G/G_{\mathrm{der}}\to H/H_{\mathrm{der}}$。容易验证 $G\mapsto G/G_{\mathrm{der}}$，$\varphi\mapsto\bar{\varphi}$ 定义了 Abel 化函子 $\mathrm{Grp}\to\mathrm{Ab}$。Abel 化函子不是忠实函子。

<!-- page 41 -->

5. 对任意带点拓扑空间 $(X,x)$ 指定基本群 $\pi_{1}(X,x)$，这就给出了函子 $\mathrm{Top}_{\bullet}\to\mathrm{Grp}$. 代数拓扑学中还有许多例子，例如空间的同调群 $X\mapsto H_{n}(X;\mathbb{Z})$ 便给出了一族函子 $H_{n}:\mathrm{Top}\to\mathrm{Ab}$，其中 $n\in\mathbb{Z}_{\geq0}$，而上同调群给出函子 $H^{n}:\mathrm{Top}^{\mathrm{op}}\to\mathrm{Ab}$.

定义 2.2.5 (自然变换, 或函子间的态射) 函子 $F,G:\mathcal{C}'\to\mathcal{C}$ 之间的自然变换 $\theta$ 是一族态射

$$
\theta_{X}\in\operatorname{Hom}_{\mathcal{C}}(FX,GX),\quad X\in\operatorname{Ob}(\mathcal{C}')
$$

使得下图对所有 $C'$ 中的态射 $f:X\to Y$ 交换

$$
\begin{array}{c}FX\xrightarrow{\theta_{X}}GX\\\Big|\\\ FY\xrightarrow{\theta_{Y}}GY.\end{array}\tag{2.1}
$$

上述自然变换写作 $\theta:F\to G$, 或图解为

![](../images/3073b7807d27a9034a55bd4f.png)

上述带有双箭头 $\Rightarrow$ 的图表有时也被称为 2-胞腔, 参看 §3.5. 一种兴许更有益的看法是设想 $\theta$ 为从 $F$ 到 $G$ 的一个同伦.

约定 2.2.6 我们也将自然变换 $\theta:F\to G$ 称为从函子 $F$ 到 $G$ 的态射. 实用中经常会省略严格的范畴论框架, 只说态射 $\theta_{X}:FX\to GX$ 对于变元 $X$ 是自然的, 典范的, 或称满足函子性. 实践中经常把自然同构直接写成等号 =.

接着介绍自然变换的几种操作, 包括纵, 横两种合成.

◇ 考虑 $\mathcal{C}'$ 到 $\mathcal{C}$ 的三个函子间的态射 $\theta:F\to G,\psi:G\to H$. 纵合成 $\psi\circ\theta$ 的定义是 $\{\psi_{X}\circ\theta_{X}:X\in\mathrm{Ob}(\mathcal{C})\}$, 图解作

![](../images/7b28a08eff2b68a728883e8d.png)

◇考虑函子 $\mathcal{C}^{\prime\prime}\xrightarrow{F_{1}}\mathcal{C}^{\prime}\xrightarrow{G_{1}}\mathcal{C}$ 及态射 $\theta:F_{1}\to F_{2},\psi:G_{1}\to G_{2}$. 今将定义横合成 $\psi\circ\theta:G_{1}\circ F_{1}\to G_{2}\circ F_{2}$. 首先注意到对所有 $X\in\mathrm{Ob}(\mathcal{C}^{\prime\prime})$, 根据 $\psi$ 的自然

<!-- page 42 -->

性, 图表

$$
\begin{array}{l}G_{1}F_{1}(X)\xrightarrow{\psi_{F_1X}}G_{2}F_{1}(X)\\G_{1}(\theta_{X})\downarrow\qquad\downarrow G_{2}(\theta_{X})\end{array}\tag{2.2}
$$

交换. 对角合成 $\searrow$ 记作 $(\psi\circ\theta)_{X}:G_{1}F_{1}(X)\to G_{2}F_{2}(X)$, 此即所求的横合成, 我们马上会证明它的自然性, 读者也可以借机熟悉交换图表的运用. 图解:

![](../images/f65790e02c40422e5b61ae80.png)

◇横合成有下述特例. 请端详

![](../images/f1ec3a7e05b50ef1adbc064b.png)

先看左边三项: 我们将以 $\theta H:FH\to GH$ 简记横合成 $\theta\circ\mathrm{id}_{H}$; 具体地说, $(\theta H)_{X}=\theta_{HX}:FH(X)\to GH(X)$; 类似地处理右三项: 记 $K\theta:KF\to KG$ 为横合成 $\mathrm{id}_{K}\circ\theta$, 我们有 $(K\theta)_{X}=K(\theta_{X}):KF(X)\to KG(X)$.

注意到我们用同一个符号 $\circ$ 表示纵横合成, 如有混淆之虞将另作说明.

引理 2.2.7 以上定义的纵, 横合成 $\{(\psi\circ\theta)_{X}\}_{X}$ 都是函子间的态射, 而且各自满足严格结合律 $(\phi\circ\psi)\circ\theta=\phi\circ(\psi\circ\theta)$. 纵横合成之间满足下述关系: 对于图表

![](../images/e580756a63129ac3f77b9f1c.png)

以下的互换律成立

$$
\left(\psi'_{\text{纵}}\circ\theta'\right)_{\text{横}}\left(\psi_{\text{纵}}\circ\theta\right)=\left(\psi'_{\text{横}}\circ\psi\right)_{\text{纵}}\left(\theta'_{\text{横}}\circ\theta\right).
$$

证明 关于纵合成的断言是简单的, 以下证明横合成是函子间的态射. 我们沿用之前的

<!-- page 43 -->

符号. 对于 $\mathcal{C}''$ 中的态射 $f:X\to Y$, 考虑源于 (2.2) 的图表

$$
\begin{array}{ccc}G_{1}F_{1}(X)&\xrightarrow{G_{1}\theta_{X}}&G_{1}F_{2}(X)\xrightarrow{\psi_{F_2X}}G_{2}F_{2}(X)\\G_{1}F_{1}f\downarrow&&\downarrow G_{1}F_{2}f\qquad\qquad\downarrow G_{2}F_{2}f\\G_{1}F_{1}(Y)&\xrightarrow{G_{1}\theta_{Y}}&G_{1}F_{2}(Y)\xrightarrow{\psi_{F_2Y}}G_{2}F_{2}(Y).\end{array}
$$

![](../images/a3fe30df8981e8f8c742afc4.png)

按定义, 水平方向箭头合成后上下分别是 $(\psi\circ\theta)_{X}$ 和 $(\psi\circ\theta)_{Y}$. 因为 $\theta$ 是自然变换而 $G_{1}$ 是函子, 左方块交换; 由于 $\psi$ 是自然变换, 右方块交换. 将箭头分段作合成, 可知整个大方块交换, 此即 $\psi\circ\theta$ 所需性质.

现证明横合成的结合律: 考虑函子间的态射

![](../images/5f9b2695d8ad692fd78c4e6b.png)

对任意 $X\in\operatorname{Ob}(\mathcal{C}^{\prime\prime\prime})$, 考虑图表

![](../images/252632836d0ed429e6bd5e5b.png)

施 $\phi$ 的自然性于 $G_{2}F_{1}(X)\to G_{2}F_{2}(X)$ 可知菱形部分交换. 按 $\longrightarrow$ 合成给出 $(\phi\circ(\psi\circ\theta))_{X}$. 按 $\longrightarrow$ 合成则给出 $((\phi\circ\psi)\circ\theta)_{X}$; 这里仍须用上交换图表 (2.2). 结合律证毕.

最后一个等式可以同样按图索骥, 细节交给感兴趣的读者.

任意函子 $F$ 到自身有恒等态射 $\mathrm{id}_{F}:F\to F$ 。给定函子间的态射 $\theta:F_{1}\to F_{2}$，若态射 $\psi:F_{2}\to F_{1}$ 满足 $\psi\circ\theta=\mathrm{id}_{F_1}$，$\theta\circ\psi=\mathrm{id}_{F_2}$，则称 $\psi$ 是 $\theta$ 的逆。可逆的态射称为函子间的同构，写作 $\theta:F_{1}\hookrightarrow F_{2}$ 。由定义直接看出 $\theta$ 的逆若存在则是唯一的，记作 $\theta^{-1}$，它无非是在范畴中“逐点地”取逆：$(\theta^{-1})_{X}:=(\theta_{X})^{-1}:F_{2}X\xrightarrow{\sim}F_{1}X$ 。同理可见态射 $\theta$ 可逆当且仅当每个 $\theta_{X}$ 都可逆。易见同构的纵横合成仍是同构。函子间同构 $\theta:F_{1}\hookrightarrow F_{2}$ 的等价说法是称 $\theta_{X}:F_{1}X\xrightarrow{\sim}F_{2}X$ 对变元 $X$ 是自然同构或典范同构。

定义 2.2.8 (等价) 如果一对函子 $\mathcal{C}_{1}\xrightarrow[G]{F}\mathcal{C}_{2}$ 满足以下性质：存在函子之间的同构 $\theta:FG\rightsquigarrow\mathrm{id}_{\mathcal{C}_2},\psi:GF\rightsquigarrow\mathrm{id}_{\mathcal{C}_1}$，则称 $G$ 是 $F$ 的拟逆函子，并称 $F$ 是范畴 $\mathcal{C}_{1}$ 到 $\mathcal{C}_{2}$ 的等价.

<!-- page 44 -->

如果进一步有 $FG=\mathrm{id}_{\mathcal{C}_2}$, $GF=\mathrm{id}_{\mathcal{C}_1}$, 则称 $F$ 是范畴间的同构, 而 $G$ 是 $F$ 的逆. 容易证明等价的合成仍是等价, 细节留作习题.

例2.2.9 令 CHaus 为紧 Hausdorff 拓扑空间范畴，$C^{*}$-CommAlg 为含幺元的交换 $C^{*}$-代数所成范畴 (态射为保幺元的 *-同态). 交换版本的 Gelfand–Naimark 定理断言函子

CHaus $\xleftarrow{\quad}$ $C^{*}$-CommAlg

$X\longmapsto C(X)$: 连续复值函数空间

$\mathfrak{M}_{A}$: 极大理想空间 $\longleftarrow A$

互为拟逆：Gelfand 变换 $a\mapsto\hat{a}$ 给出自然同构 $A\to C(\mathfrak{M}_{A})$，可参看 [54, 定理 5.4.8]；反向的自然同构 $X\to\mathfrak{M}_{C(X)}$ 相对容易，参看 [54, 定理 5.3.2].

命题 2.2.10 若 $G,G'$ 是函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 的拟逆, 则存在函子的同构 $G\simeq G'$.

证明自然变换的横合成给出 $G\xrightarrow[\sim]{\psi'\circ id_{G}}(G'F)G=G'(FG)\xleftarrow[\sim]{id_{G'}\circ\theta}G'$.

注记 2.2.11 我们业已对对象间的态射和函子间的态射（自然变换）定义了逆的概念，由此导出对象和自然变换的同构概念，其逆若存在则唯一．对于函子亦可定义逆的概念，逆函子若存在则唯一；相较之下，拟逆函子之间则可以差一个同构．实践表明范畴的同构概念不甚实用，等价的概念则处处出现．这体现了范畴论的一条经验准则：在函子层次，同构（如之前的 $\theta:FG\hookrightarrow\mathrm{id}$）几乎总是比严格相等（如之前的 $FG=\mathrm{id}$）来得管用．然而同构也不是任意的，所需的条件一般称为融贯性：以等价为例，读者兴许已经在先前论证中感到拟逆的概念有些松散，定理 2.6.12 将给出称为伴随等价的一种细化．

称一个全子范畴 $\mathcal{C}'\subset\mathcal{C}$ 是 $\mathcal{C}$ 的一副骨架, 如果对 $\mathcal{C}$ 的每个对象 $X$ 都存在同构 $X\to Y\in\operatorname{Ob}(\mathcal{C}')$, 而且此 $Y\in\operatorname{Ob}(\mathcal{C}')$ 是唯一的. 自为骨架的范畴称为骨架范畴.

引理 2.2.12 任意范畴 $\mathcal{C}$ 总有一副骨架 $\mathcal{C}'$, 而且包含函子 $\iota:\mathcal{C}'\hookrightarrow\mathcal{C}$ 是等价. 骨架范畴间的全忠实, 本质满函子都是同构.

证明 先证第一部分. 以选择公理在 $\mathrm{Ob}(\mathcal{C})$ 的每个同构类中选定代表元, 由这些代表元构成的全子范畴记作 $\mathcal{C}'$. 同理, 对每个 $X\in\mathrm{Ob}(\mathcal{C})$ 可以选定同构 $\theta_{X}:X\to\kappa(X)$, 其中 $\kappa(X)\in\mathrm{Ob}(\mathcal{C}')$; 不妨假设对于 $X\in\mathrm{Ob}(\mathcal{C}')$ 有 $\theta_{X}=\mathrm{id}_{X}$. 存在唯一一种方法将 $\kappa:\mathrm{Ob}(\mathcal{C})\to\mathrm{Ob}(\mathcal{C}')$ 延拓为函子并使得 $\theta:\mathrm{id}_{\mathcal{C}}\to\iota\kappa$: 置

$$
\kappa(f):=\theta_{Y}\circ f\circ\theta_{X}^{-1}\in\mathrm{Hom}_{\mathcal{C}'}(\kappa(X),\kappa(Y)),\quad f\in\mathrm{Hom}_{\mathcal{C}}(X,Y).
$$

另一方面, 我们有函子的等式 $\kappa\iota=\mathrm{id}_{\mathcal{C}'}$. 因此 $\kappa$ 是 $\iota$ 的拟逆函子.

对于第二部分, 设 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 是骨架范畴间的全忠实, 本质满函子. 对任意 $\mathcal{C}_{2}$ 中

<!-- page 45 -->

对象 $Z$，存在 $X$ 使得 $Z\simeq FX$，因此 $Z=FX$。这样的 $X$ 是唯一的，因为全忠实性和 $FX\simeq FX'$ 蕴涵 $X\simeq X'$。于是 $F$ 在对象集上是双射，由此可定义其逆函子 $G$。$\square$

定理 2.2.13 对于函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$, 以下叙述等价.

1. F 是范畴等价,

2. $F$ 是全忠实, 本质满函子.

证明 假设 $F$ 是范畴等价, 取拟逆函子 $G:\mathcal{C}_{2}\to\mathcal{C}_{1}$ 和 $GF\xrightarrow{\psi}\mathrm{id}_{\mathcal{C}_1}$, $FG\xrightarrow{\phi}\mathrm{id}_{\mathcal{C}_2}$. 对 $\mathcal{C}_{2}$ 中任何对象 $Z$ 都有 $\phi_{Z}:F(GZ)\xrightarrow{\sim}Z$ 故 $F$ 本质满, 同理 $G$ 本质满. 观察到

$$
\mathrm{Hom}(X,Y)\xrightarrow{F}\mathrm{Hom}(FX,FY)\xrightarrow{G}\mathrm{Hom}(GF(X),GF(Y))\xrightarrow{\sim}\mathrm{Hom}(X,Y)
$$

$$
f\longmapsto Ff\longmapsto GF(f)\longmapsto\psi_{Y}GF(f)\psi_{X}^{-1}
$$

合成为恒等映射, 故图中第一个箭头 $F$ 左可逆, 第二个箭头 $G$ 右可逆. 调换 $F,G$ 的角色可知当 $X,Y\in\mathrm{Ob}(\mathcal{C}_{1})$ 属于 $G$ 的像时, $\mathrm{Hom}(X,Y)\xrightarrow{F}\mathrm{Hom}(FX,FY)$ 右可逆. 然而 $\mathcal{C}_{1}$ 中每个对象都同构于 $G$ 的某个像, 综之 $F$ 是全忠实函子.

现证反向断言. 以引理 2.2.12 取骨架 $\iota_{i}:\mathcal{C}'_{i}\to\mathcal{C}_{i}$ 及其拟逆函子 $\kappa_{i}$ (此处 $i=1,2$). 函子 $F':=\kappa_{2}\circ F\circ\iota_{1}:\mathcal{C}'_{1}\to\mathcal{C}'_{2}$ 仍是全忠实本质满函子, 因而知 $F'$ 是范畴的同构. 设 $G:=\iota_{1}\circ F'^{-1}\circ\kappa_{2}$, 则

$$
GF=\iota_{1}F^{\prime-1}\kappa_{2}F\simeq\iota_{1}F^{\prime-1}\underbrace{\kappa_{2}F\iota_{1}}_{=F'}\kappa_{1}=\iota_{1}\kappa_{1}\simeq\mathrm{id}_{\mathcal{C}_1},
$$

$$
FG=F\iota_{1}F^{\prime-1}\kappa_{2}\simeq\iota_{2}\underbrace{\kappa_{2}F\iota_{1}}_{=F'}F^{\prime-1}\kappa_{2}=\iota_{2}\kappa_{2}\simeq\mathrm{id}_{\mathcal{C}_2}.
$$

这里用到了自然变换的横合成.

例 2.2.14 继续考虑某域 $\mathbb{k}$ 上的向量空间范畴 $\mathrm{Vect}(\mathbb{k})$ 及其子范畴 $\mathrm{Vect}_{f}(\mathbb{k})$. 在例 2.2.4 中已定义了双对偶函子 $DD^{\mathrm{op}}:\mathrm{Vect}(\mathbb{k})\to\mathrm{Vect}(\mathbb{k})$. 对于任意向量空间 $V$ 皆有求值映射

$$
\text{ev}:V\longrightarrow DD^{\text{op}}V=(V^{\vee})^{\vee}
$$

$$
v\longmapsto[\lambda\mapsto\lambda(v)].
$$

对于任意线性映射 $f:V\to W$, 从 $f^{\vee}$ 的定义不难检查以下图表

$$
\begin{array}{c}V\xrightarrow{\mathrm{ev}}DD^{\mathrm{op}}V\\f\Big\downarrow\qquad\qquad\Big\downarrow DD^{\mathrm{op}}f\\W\xrightarrow{\mathrm{ev}}DD^{\mathrm{op}}W\end{array}
$$

<!-- page 46 -->

是交换的, 于是有 $ev:id\to DD^{op}$. 容易看出 $ev:V\to DD^{op}V$ 总是单射, 事实上可以证明 $ev$ 是双射当且仅当 $V$ 有限维. 一切限制到全子范畴 $Vect_{f}(\Bbbk)$ 上, 遂有同构

$$
\text{ev}:\text{id}_{\text{Vect}_f(\Bbbk)}\xrightarrow{\sim}DD^{\text{op}}.
$$

同一式子在相反范畴中诠释, 便是

$$
\text{id}_{\text{Vect}_f(\Bbbk)^{\text{op}}}\overset{\sim}{\to}D^{\text{op}}D.
$$

故函子 $D:\mathrm{Vect}_{f}(\Bbbk)^{\mathrm{op}}\to\mathrm{Vect}_{f}(\Bbbk)$ 是范畴间的等价，而 $D^{\mathrm{op}}:\mathrm{Vect}_{f}(\Bbbk)\to\mathrm{Vect}_{f}(\Bbbk)^{\mathrm{op}}$ 则是它的拟逆.

例 2.2.15 选定域 $\mathbb{k}$，定义范畴 Mat 如下：其对象是 $\mathbb{Z}_{\geq0}$，对任意对象 $n,m\in\mathbb{Z}_{\geq0}$，定义 $\mathrm{Hom}(n,m):=M_{m\times n}(\mathbb{k})$ 为域 $\mathbb{k}$ 上的全体 $m\times n$ 矩阵 $A=(a_{ij})_{\begin{subarray}{c}1\leq i\leq m\\1\leq j\leq n\end{subarray}}$ 所成集合。约定 $M_{0\times n}(\mathbb{k})=M_{m\times0}(\mathbb{k}):=\{0\}$。态射的合成定义为寻常的矩阵乘法

$$
\begin{aligned}\operatorname{Hom}(n,m)\times\operatorname{Hom}(m,k)&\longrightarrow\operatorname{Hom}(n,k)\\ (A,B)&\longmapsto BA.\end{aligned}
$$

定义函子 $F:\mathrm{Mat}\to\mathrm{Vect}_{f}(\Bbbk)$ 如下：置 $F(n)=\Bbbk^{\oplus n}:=M_{n\times1}(\Bbbk)$，而对 $A\in\mathrm{Hom}(n,m)$，线性映射 $FA:\Bbbk^{\oplus n}\to\Bbbk^{\oplus m}$ 是矩阵乘法 $v\mapsto Av$。我们断言 $F$ 是范畴等价。

这一切只是虚张声势的线性代数. 首先留意到 $F:\operatorname{Hom}(n,m)\to\operatorname{Hom}_{\mathbb{k}}(\mathbb{k}^{\oplus{n}},\mathbb{k}^{\oplus{m}})$ 是双射, 这无非是线性映射的矩阵表达. 再者, 从 $V\simeq\mathbb{k}^{\oplus{\dim{V}}}$ ($V$ 是 $\mathbb{k}$-向量空间) 可知 $F$ 是全忠实本质满的, 由定理 2.2.13 可知它是范畴等价.

# 2.3 函子范畴

首先对范畴定义积和余积（又称无交并）的概念，这对陈述一些范畴性质格外有用.

回顾约定 2.1.4: 除非另作说明, 以下所论的范畴都是 $\mathcal{U}$-范畴, 这里 $\mathcal{U}$ 是选定的宇宙. 属于 $\mathcal{U}$ 的集合称为 $\mathcal{U}$-集.

定义 2.3.1 设 $I$ 为 $\mathcal{U}$-集, 而 $\{\mathcal{C}_{i}:i\in I\}$ 是一族范畴.

◇ 积范畴 $\prod_{i\in I}C_{i}$ 定义如下:

$$
\text{Ob}\left(\prod_{i\in I}\mathcal{C}_{i}\right):=\prod_{i\in I}\text{Ob}(\mathcal{C}_{i}),
$$

$$
\text{Hom}_{\prod_{i\in I}\mathcal{C}_i}((X_{i})_{i},(Y_{i})_{i}):=\prod_{i\in I}\text{Hom}_{\mathcal{C}_i}(X_{i},Y_{i}),
$$

<!-- page 47 -->

其中我们以 $(X_{i})_{i}$ 表示 $\prod_{i\in I}\mathrm{Ob}(\mathcal{C}_{i})$ 的元素. 态射的合成是逐个分量定义的.

◇ 余积 (又称无交并) 范畴 $\coprod_{i\in I}C_{i}$ 定义如下:

$$
\text{Ob}\left(\coprod_{i\in I}\mathcal{C}_{i}\right):=\coprod_{i\in I}\text{Ob}(\mathcal{C}_{i}),
$$

$$
\mathrm{Hom}_{\bigcup_{i\in I}\mathcal{C}_i}(X_{j},X_{k}):=\begin{cases}\mathrm{Hom}_{\mathcal{C}_j}(X_{j},X_{k}),&j=k,\\\varnothing,&j\neq k;\end{cases}
$$

其中对每个 $j\in I$, $X_{j}\in\operatorname{Ob}(\mathcal{C}_{j})$. 态射的合成是在各个 $\mathcal{C}_{i}$ 中个别定义的.

由于 $I$ 已假设是 $\mathcal{U}$-集, 我们造出的范畴仍然是 $\mathcal{U}$-范畴; 如果每个 $\mathcal{C}_{i}$ 都是 $\mathcal{U}$-小范畴, 则它们的积和余积亦然.

我们有一族投影函子 $\mathbf{pr}_{j}:\prod_{i\in I}\mathcal{C}_{i}\to\mathcal{C}_{j}$, 它将 $(X_{i})_{i}$ 映至 $X_{j}$, 在态射层面也是类似地投影到 $j$ 分量. 同理定义一族包含函子 $\iota_{j}:\mathcal{C}_{j}\to\coprod_{i\in I}\mathcal{C}_{i}$, 将 $\mathcal{C}_{j}$ 以自明的方式嵌入为全子范畴.

特别地，取 $I$ 为有限集便能定义 $\mathcal{C}_{1}\times\cdots\times\mathcal{C}_{n}$ 和 $\mathcal{C}_{1}\sqcup\cdots\sqcup\mathcal{C}_{n}$.

定义2.3.2 形如 $F:\mathcal{C}_{1}\times\mathcal{C}_{2}\to\mathcal{C}$ 的函子称为二元函子. 多元函子 $\mathcal{C}_{1}\times\cdots\times\mathcal{C}_{n}\to\mathcal{C}$ 的定义类似.

例 2.3.3 (Hom 函子) 给定范畴 $\mathcal{C}$, 则 $(X,Y)\mapsto\operatorname{Hom}_{\mathcal{C}}(X,Y)$ 定义了二元函子

$$
\text{Hom}_{\mathcal{C}}:\mathcal{C}^{\text{op}}\times\mathcal{C}\to\text{Set.}
$$

诚然，$\mathcal{C}$ 中的任一对态射 $f:X^{\prime}\to X,g:Y\to Y^{\prime}$ 诱导出

$$
\text{Hom}_{\mathcal{C}}(X,Y)\longrightarrow\text{Hom}_{\mathcal{C}}(X',Y')
$$

$$
\phi\longmapsto g\phi f.
$$

有时也说这是态射 $\phi$ 对 $f$ 作拉回, 对 $g$ 作推出. 拉回与推出习惯用符号 $f^{*}\phi=\phi f$ 和 $g_{*}\phi=g\phi$ 表示. 易见 $(f_{1}f_{2})^{*}=f_{2}^{*}f_{1}^{*}$ 和 $(f_{1}f_{2})_{*}=(f_{1})_{*}(f_{2})_{*}$.

定义2.3.4 (函子范畴) 设 $\mathcal{C}_{1},\mathcal{C}_{2}$ 为 $\mathcal{U}$-范畴, 定义函子范畴 $\operatorname{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})$: 其对象是 $\mathcal{C}_{1}$ 到 $\mathcal{C}_{2}$ 的函子, 任两个对象 $F,G$ 间的态射是自然变换 $\theta:F\to G$; 态射 $\theta:F\to G$ 与 $\psi:G\to H$ 的合成是自然变换的纵合成 $\psi\circ\theta:F\to H$.

此构造解释了约定 2.2.6.

注记 2.3.5 此定义需要一些解释. 首先注意到 $\mathrm{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})$ 的对象和态射都构成集合. 对于态射还有更精确的结果: 若 $\mathcal{C}_{1}$ 是 $\mathcal{U}$-小范畴, 则 $\mathrm{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})$ 是 $\mathcal{U}$-范畴, 这是因为对

<!-- page 48 -->

任两个 $F,G:\mathcal{C}_{1}\to\mathcal{C}_{2}$, 其间的自然变换是集合

$$
\prod_{X\in\text{Ob}(\mathcal{C}_1)}\text{Hom}_{\mathcal{C}_2}(FX,GX)
$$

的子集. 若 $\mathcal{C}_{1}$ 是 $\mathcal{U}$-小范畴, 则上式为 $\mathcal{U}$-小集.

此外还要用到自然变换拟合成的结合律，见引理2.2.7.

对函子 $F,G:\mathcal{C}_{1}\to\mathcal{C}_{2}$, 在反范畴中相应地有 $F^{op},G^{op}:\mathcal{C}_{1}^{op}\to\mathcal{C}_{2}^{op}$ (见注记 2.2.2), 易见自然变换 $\varphi:F\to G$ 在反范畴中被倒转为 $\varphi^{op}:G^{op}\to F^{op}$, 而且 $(\varphi^{op})^{op}=\varphi$. 摘要如下.

命题 2.3.6 存在自然同构 $\mathrm{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})^{\mathrm{op}}\overset{\sim}{\to}\mathrm{Fct}(\mathcal{C}_{1}^{\mathrm{op}},\mathcal{C}_{2}^{\mathrm{op}})$, 它将 $\varphi$ 映至 $\varphi^{\mathrm{op}}$.

今后用到的多数是 $\mathcal{C}_{1}$ 为小范畴的情形. 有时也把 $\mathrm{Fct}(\mathcal{C}_{1},\mathcal{C}_{2})$ 写作 $\mathcal{C}_{2}^{\mathcal{C}_1}$.

例 2.3.7 考虑集合 $I\in\mathcal{U}$, 取 $\mathcal{I}:=\text{Disc}(I)$ 为相应的离散范畴 (例 2.1.5), 则对任意 $\mathcal{C}$ 皆有范畴同构 $\mathcal{C}^{\mathcal{I}}\simeq\prod_{i\in I}\mathcal{C}$.

既定义了函子范畴, 其中自然可以讨论一个函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 的自同态幺半群 $\operatorname{End}(F)$ 与自同构群 $\operatorname{Aut}(F)$. 它们作为集合未必属于 $\mathcal{U}$.

定义 2.3.8 一个范畴 $\mathcal{C}$ 的中心定义为 $Z(\mathcal{C}):=\operatorname{End}(\operatorname{id}_{\mathcal{C}})$.

中心是范畴的一种极有用的不变量. 由 (2.1) 可知 $Z(\mathcal{C})$ 的元素无非是一族自同态
$
X \xrightarrow{\psi_X} X
$
$\psi_{X}: X \to X,$ 使得图表 $\begin{aligned} &f \downarrow \\ &Y \xrightarrow{\psi_Y} Y \end{aligned}$
$\begin{aligned} &\downarrow f \quad \text{对每个 } f:X \to Y \text{ 都交换.} \\ &Y \end{aligned}$

命题 2.3.9 中心 $Z(\mathcal{C})$ 对二元运算 $\circ$ 总是交换的.

证明 对给定的 $\theta,\psi\in\mathrm{End}(\mathrm{id}_{\mathcal{C}})$, 上图中取自同态 $\theta$, 对象 $X=Y$ 和态射 $f=\psi_{X}$ 便得到 $\theta_{X}\psi_{X}=\psi_{X}\theta_{X}$. $\square$

命题 2.3.10 范畴等价 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 诱导中心的同构. $Z(\mathcal{C}_{1})\simeq Z(\mathcal{C}_{2})$.

证明是容易的, 留作练习.

<!-- page 49 -->

# 2.4 泛性质

许多数学构造能以泛性质唯一地刻画. 我们使用始, 终对象和逗号范畴的语言予以阐述.

定义 2.4.1 范畴 $\mathcal{C}$ 中的对象 $X$ 称为始对象, 如果对所有对象 $Y$ 集合 $\operatorname{Hom}_{\mathcal{C}}(X,Y)$ 恰有一个元素. 类似地, 称 $X$ 为终对象, 如果对所有对象 $Y$ 集合 $\operatorname{Hom}_{\mathcal{C}}(Y,X)$ 恰有一个元素. 若 $X$ 既是始对象又是终对象, 则称之为零对象.

始, 终对象是相互对偶的概念: $\mathcal{C}$ 的始对象无非是 $\mathcal{C}^{\mathrm{op}}$ 的终对象, 反之亦然.

命题 2.4.2 设 $X,X'$ 为 $\mathcal{C}$ 中的始对象，则存在唯一的同构 $X\overset{\sim}{\to}X'$. 同样性质对终对象也成立.

证明 仅需处理始对象情形. 假设 $X,X'$ 都是始对象, 则存在唯一的态射 $f:X\to X'$ 和 $g:X'\to X$. 其合成 $gf:X\to X$ 也是唯一的, 它只能是 $\mathrm{id}_{X}$; 同理 $fg=\mathrm{id}_{X'}$. 因此 $f:X\rightsquigarrow X'$ 即所求. $\square$

定义2.4.3 设 $\mathcal{C}$ 中有零对象, 记作 $0$. 对任意 $X,Y\in\mathrm{Ob}(\mathcal{C})$ 定义零态射 $0:X\to Y$ 为

$$
X\to0\to Y
$$

的合成.

两点观察: (1) 零态射从左右合成任何态射仍是零态射. (2) 零态射的定义无关零对象的选取: 若 $0,0'$ 都是零对象, 则出入 $0,0'$ 的箭头都是唯一的, 下图自动交换

![](../images/57934434adea1fc4c03a7607.png)

例2.4.4 一般而言，始对象和终对象未必存在（例：考虑离散范畴）。以下是一些典型例子:

1. 集合范畴 Set: $\varnothing$ 是始对象, $\{\mathrm{pt}\}$ 是终对象;

2. 带基点的集合范畴 $\text{Set}_{\bullet}$: ($\{pt\},pt$) 是零对象;

3. 群范畴 Grp: 平凡群 {1} 是零对象, 取常值 1 的同态是零态射;

4. 域 $\mathbb{k}$ 上的向量空间范畴 $\mathsf{Vect}(\mathbb{k})$: 零空间是零对象, 零映射是零态射.

<!-- page 50 -->

始，终对象及其唯一性一般被用来表述泛性质，我们先看些例子.

例 2.4.5 选定域 $\mathbb{k}$，定义函子 $V:\mathrm{Set}\to\mathrm{Vect}(\mathbb{k})$ 如下：对于集合 $X$，命 $V(X):=\bigoplus_{x\in X}\mathbb{k}x$ 为以 $X$ 为基的 $\mathbb{k}$-向量空间。任意映射 $f:X\to Y$ 皆诱导出线性映射 $V(f):V(X)\to V(Y)$，它由在基上的限制 $f$ 所刻画。令 $U:\mathrm{Vect}(\mathbb{k})\to\mathrm{Set}$ 为忘却函子（例 2.2.4），则 $x\mapsto x\in V(X)$ 给出态射 $\iota:X\to UV(X)$。尽管有些拗口，不妨设想 $V(X)$ 是 $X$ 上的“自由向量空间”。

为阐明 $V(X)$ 的泛性质, 定义范畴 $(X/U)$ 使得其对象形如 $(W,i:X\to U(W)),$其中 $W\in\mathrm{Ob}\,\mathrm{Vect}(\Bbbk)$ 而 $X\xrightarrow{i}U(W)$ 是 $\mathsf{Set}$ 中的态射, 态射定为使下图交换的线性映射 $h:W_{1}\to W_{2}$:

![](../images/748ee3dd9e5e58405c49999a.png)

我们断言 $(V(X),\iota)$ 是 $(X/U)$ 中的始对象。这说的无非是对任意 $(W,i)\in\mathrm{Ob}(X/U)$，存在唯一的 $h:V(X)\to W$ 使图表

![](../images/07a93a6c09aff9471d6537cb.png)

交换. 由于 $X$ 是 $V(X)$ 的基, 这般 $h$ 是唯一确定了的.

上图涉及 $h$ 的条件称为 $V(X)$ 满足的泛性质. 根据命题 2.4.2, 我们说泛性质刻画了 $V(X)$ 连同 $\iota:X\to UV(X)$, 至多差一个唯一的同构. 之后我们还会遇到更精密的“自由对象”的构造, 如 §4.8 的自由群.

例 2.4.6 考虑所有度量空间 $(X,d)$ 构成的范畴 Metr，其中的态射是保距映射 $f:(X,d_{X})\to(Y,d_{Y})$，即：$\forall u,v,d_{Y}(f(u),f(v))=d_{X}(u,v)$。完备度量空间构成的全子范畴记作 ComMetr。熟知的完备化构造 [57, §8.1] 给出一个函子

$$
C:\text{Metr}\longrightarrow\text{ComMetr}
$$

$$
(X,d)\longmapsto(\hat{X},\hat{d}),
$$

其中 $\hat{X}$ 是所有 $X$ 中的 Cauchy 列 $\vec{x}=(x_{n})_{n\geq0}$ 的等价类, 而 $\hat{d}(\vec{x},\vec{y}):=\lim_{n\to\infty}d(x_{n},y_{n})$. 以下略去度量 $d$. 令 $I:\mathsf{ComMetr}\to\mathsf{Metr}$ 为包含函子. 对于给定的度量空间 $X$, 对角嵌入 $x\mapsto(x_{n}:=x)_{n\geq1}$ 给出态射 $\iota:X\to I(\hat{X})$. 仿照前个例子定义范畴 $(X/I)$ 使其对象形如 $(Y,i:X\to I(Y))$.

完备化 $\hat{X}$ 的泛性质众所周知, 用范畴 $(X/I)$ 重述如下: 对任意 $(Y,i)\in\mathrm{Ob}(X/I)$,

<!-- page 51 -->

存在唯一的态射 $h:\hat{X}\to Y$ 使得图表

![](../images/4c775a0623ffa7e63495e2d2.png)

交换, 这归结为 $X$ 在 $\hat{X}$ 中的稠密性. 因此完备化 $(\hat{X},\iota:X\to I(\hat{X}))$ 可以刻画为 $(X/I)$ 的始对象.

以上例子还可以用伴随函子或可表函子处理, 稍后讨论. 我们先借此机会引入一套广泛的构造.

定义 2.4.7 (逗号范畴) 对于函子 $\mathcal{A}\xrightarrow{S}\mathcal{C}\xleftarrow{T}\mathcal{B}$, 定义逗号范畴 $(S/T)$ 如下:

◇ 对象：形如 $(A,B,f)$, 其中 $A\in\mathrm{Ob}(\mathcal{A})$, $B\in\mathrm{Ob}(\mathcal{B})$, $f:SA\to TB$;

◇ 态射：从 $(A,B,f)$ 到 $(A',B',f')$ 的态射形如 $(g,h)$，其中 $g:A\to A'$，$h:B\to B'$ 分别是 $\mathcal{A},\mathcal{B}$ 中的态射，使得下图交换

![](../images/ec21fdf10a31080f61196e42.png)

态射的合成是 $(g_{1},h_{1})\circ(g_{2},h_{2})=(g_{1}\circ g_{2},h_{1}\circ h_{2})$，而 $(A,B,f)$ 到自身的恒等态射是 $(\mathrm{id}_{A},\mathrm{id}_{B})$.

我们有明显的左, 右投影函子 $P:(S/T)\to\mathcal{A}$ 和 $Q:(S/T)\to\mathcal{B}$. 早期文献把 $(S/T)$ 写作 $(S,T)$, 因而得名. 且先看些例子.

请回忆例 2.1.5 定义的范畴 $\mathbf{1}$, 它仅含一个态射. 指定 $\mathcal{C}$ 中的一个对象 $X$ 相当于指定一个函子 $j_{X}:\mathbf{1}\to\mathcal{C}$.

1. 考虑函子 $T:\mathcal{C}'\to\mathcal{C}$ 及 $X\in\mathrm{Ob}(\mathcal{C})$. 对应于 $\mathbf{1}\xrightarrow{j_{X}}\mathcal{C}\xleftarrow{T}\mathcal{C}'$ 的逗号范畴 $(X/T):=(j_{X}/T)$ 的对象形如 $(W,X\xrightarrow{i}TW)_{W\in\mathrm{Ob}(\mathcal{C}')}$, 而 $(W_{1},i_{1}),(W_{2},i_{2})$ 间的态射是使得下图交换的 $h:W_{1}\to W_{2}$:

![](../images/d7118360f59c41cb004a32d6.png)

合成态射的定义显然故略去. 这正是例 2.4.5 和例 2.4.6 使用的范畴.

2. 反过来考虑 $\mathcal{C}'\xrightarrow{T}\mathcal{C}\xleftarrow{j_{X}}1$. 逗号范畴 $(T/X)$ 的对象形如 $(W,TW\xrightarrow{p}X)_{W\in\mathrm{Ob}(\mathcal{C}')}$,

<!-- page 52 -->

从 $(W_{1},p_{1})$ 到 $(W_{2},p_{2})$ 的态射是使得下图交换的 $f:W_{1}\to W_{2}$:

![](../images/b0f28087637aa256feb1378d.png)

这类范畴在几何学中不时出现. 取 $T=\mathrm{id}_{\mathcal{C}}$, 一种看法是把 $p:W\to X$ 想成在 $X$ 上 “纤维化” 的对象. 不妨取 $\mathcal{C}$ 为某些空间的范畴 (如拓扑空间、复代数簇等等), 映射 $p:W\to X$ 可以设想为一族被 $X$ 参数化的空间: 对每一点 $x\in X$, 相应的空间是 $x$ 上的纤维 $W_{x}:=p^{-1}(x)$.

3. 逗号范畴 $(\mathrm{id}_{\mathcal{C}}/\mathrm{id}_{\mathcal{C}})$ 的对象是 $\mathcal{C}$ 中的所有态射 $f:X\to Y$, 两个对象 $f:X\to Y$, $f':X'\to Y'$ 之间的态射是交换图表 $\begin{array}{ccc}X&\xrightarrow{f}&Y.\\\downarrow&&\downarrow\\X'&\xrightarrow{f'}&Y'\end{array}$. 不难理解, $(\mathrm{id}_{\mathcal{C}}/\mathrm{id}_{\mathcal{C}})$ 也叫 $\mathcal{C}$

![](../images/8c8b8e83567490c34d0f5fea.png)

的箭头范畴.

# 2.5 可表函子

以下选定范畴 $\mathcal{C}$. 这里需留意一些集合论的问题: 依约定 2.1.4, 宇宙 $\mathcal{U}$ 已固定, $\mathcal{C}$ 是一个 $\mathcal{U}$-范畴, 而 $\mathsf{Set}$ 表示 $\mathcal{U}$-集所成的范畴. 定义

$$
\mathcal{C}^{\wedge}:=\text{Fct}(\mathcal{C}^{\text{op}},\text{Set}),
$$

$$
\mathcal{C}^{\vee}:=\text{Fct}(\mathcal{C}^{\text{op}},\text{Set}^{\text{op}})=\text{Fct}(\mathcal{C},\text{Set})^{\text{op}}.
$$

当 $\mathcal{C}$ 是 $\mathcal{U}$-小范畴时, $\mathcal{C}^{\wedge}$ 和 $\mathcal{C}^{\vee}$ 都是 $\mathcal{U}$-范畴, 一般情形则否. 基于一些几何学的渊源 (主要是层论), 也把 $\mathcal{C}^{\wedge}$ 称作 $\mathcal{C}$ 上的预层范畴. 命题 2.3.6 蕴涵

$$
(\mathcal{C}^{\vee})^{\text{op}}=(\mathcal{C}^{\text{op}})^{\wedge}.\tag{2.3}
$$

以下讨论涉及 $\mathrm{Hom}_{\mathcal{C}}$ 的函子性, 读者可回忆例 2.3.3. 定义函子

$$
h_{\mathcal{C}}:\mathcal{C}\longrightarrow\mathcal{C}^{\wedge},
$$

$$
S\longmapsto\operatorname{Hom}_{\mathcal{C}}(\cdot,S).
$$

我们有自然的求值函子 $\mathrm{ev}^{\wedge}:\mathcal{C}^{\mathrm{op}}\times\mathcal{C}^{\wedge}\to\mathsf{Set}$, 它将 $(S,A)$ 映至集合 $A(S)$. 同理定

<!-- page 53 -->

义函子

$$
k_{\mathcal{C}}:\mathcal{C}\longrightarrow\mathcal{C}^{\vee},
$$

$$
\text{ev}^{\vee}:(\mathcal{C}^{\vee})^{\text{op}}\times\mathcal{C}\longrightarrow\text{Set}
$$

$$
S\longleftrightarrow\operatorname{Hom}_{\mathcal{C}}(S,\cdot)
$$

$$
(B,S)\quad\longmapsto B(S).
$$

定理 2.5.1 (米田信夫) 对于 $S\in\mathrm{Ob}(\mathcal{C})$ 和 $A\in\mathcal{C}^{\wedge}$, 映射

$$
\begin{array}{c}\operatorname{Hom}_{\mathcal{C}^\wedge}(h_{\mathcal{C}}(S),A)\longrightarrow A(S)\\\left[\operatorname{Hom}_{\mathcal{C}}(\cdot,S)\xrightarrow{\phi}A(\cdot)\right]\longmapsto\phi_{S}(\operatorname{id}_{S})\end{array}\tag{2.4}
$$

是双射; 它给出函子的同构 $\mathrm{Hom}_{\mathcal{C}^\wedge}(h_{\mathcal{C}}(\cdot),\cdot)\overset{\sim}{\to}\mathrm{ev}^{\wedge}$. 函子 $h_{\mathcal{C}}$ 是全忠实的.

同理，存在自然的函子同构 $\mathrm{Hom}_{\mathcal{C}^\vee}(\cdot,k_{\mathcal{C}}(\cdot))\stackrel{\sim}{\to}\mathrm{ev}^{\vee}$. 函子 $k_{\mathcal{C}}$ 是全忠实的.

此结果一般称为米田引理, 函子 $h_{\mathcal{C}},k_{\mathcal{C}}$ 相应地称为米田嵌入.

证明 由 (2.3) 仅需证明第一部分. 映射 (2.4) 对 $S,A$ 的函子性是显见的. 对于 $\mathcal{C}$ 中任一态射 $f:T\to S$, 令 $u_{S}:=\phi_{S}(\mathrm{id}_{S})\in A(S)$. 交换图表

$$
\begin{array}{ccccccc}\mathrm{id}_{S}&\in&\operatorname{Hom}_{\mathcal{C}}(S,S)&\xrightarrow{\phi_{S}}&A(S)&\ni&u_{S}\\\downarrow&&f^{*}\downarrow&&\downarrow^{A(f)}&&\downarrow\\f&\in&\operatorname{Hom}_{\mathcal{C}}(T,S)&\xrightarrow{\phi_{T}}&A(T)&\ni&\phi_{T}(f)\end{array}
$$

道尽一切. 最后在 (2.4) 中取 $A=h_{\mathcal{C}}(T)$ 即得 $h_{\mathcal{C}}$ 的全忠实性.

证明里 $u_{S}$ 的用法是一种标准技巧, 今后还会反复运用.

定义2.5.2 称 $A:\mathcal{C}^{\mathrm{op}}\to\mathsf{Set}$ 是可表函子, 如果存在 $X\in\mathrm{Ob}(\mathcal{C})$ 及同构 $\phi:h_{\mathcal{C}}(X)\xrightarrow{\sim}A$, 并称 $(X,\phi)$ 是其代表元. 类似地, 可以用 $k_{\mathcal{C}}$ 定义函子 $B:\mathcal{C}\to\mathsf{Set}$ 的可表性和代表元.

注记 2.5.3 从定理 2.5.1 的证明可知: 给定资料 $(X,\phi:h_{\mathcal{C}}(X)\to A)$ 相当于给定 $(X,u)$, 这里的 $u\in A(X)$ 是 $\mathrm{id}_{X}:X\to X$ 在 $\phi_{X}$ 下的像; 对 $\mathcal{C}$ 中态射 $f:T\to X$, 我们有 $\phi_{T}(f)=A(f)(u)$.

有鉴于此，可表函子 $A$ 的代表元可以用 $(X,u)$ 描述，其中的 $u$ 一般称为泛族；术语源于几何学中模空间的研究.

引理 2.5.4 若函子 $A:\mathcal{C}^{\mathrm{op}}\to\mathsf{Set}$ 可表, 则其代表元 $(X,\phi:h_{\mathcal{C}}(X)\overset{\sim}{\to}A)$ 在至多差一个唯一同构的意义下是唯一的. 对函子 $B:\mathcal{C}\to\mathsf{Set}$ 也有类似性质.

代表元及其同构可以用 §2.4 讨论过的逗号范畴 $(h_{\mathcal{C}}/A)$ 解释，对应于函子 $\mathcal{C}\xrightarrow{h_{\mathcal{C}}}$

<!-- page 54 -->

$\mathcal{C}^{\wedge}\stackrel{j_{A}}{\longleftarrow}1$, 详见下述证明.

证明 对于任意 $Y\in\mathrm{Ob}(\mathcal{C})$ 与 $\psi:h_{\mathcal{C}}(Y)\to A$, 根据定理 2.5.1 断言的全忠实性, 存在唯一的 $f\in\mathrm{Hom}_{\mathcal{C}}(Y,X)$ 使下图交换.

$$
\begin{array}{c}h_{\mathcal{C}}(Y)\xrightarrow{h_{\mathcal{C}}(f)}h_{\mathcal{C}}(X)\\\xrightarrow[\psi]{}A\xleftarrow{\simeq_{\phi}}\end{array}
$$

审视 $(h_{\mathcal{C}}/A)$ 之定义 2.4.7 可知 $(X,\phi)$ 是其终对象. 由命题 2.4.2 遂有唯一性.

例 2.5.5 回顾例 2.4.5 的函子 $V:\mathrm{Set}\to\mathrm{Vect}(\Bbbk)$. 其泛性质给出了

$$
\text{Hom}_{\text{Set}}(X,U(\cdot))\overset{\sim}{\to}\text{Hom}_{\text{Vect}(\mathbf{k})}(V(X),\cdot).
$$

因此 $V(X)$ 连同上述同构表示了函子 $\mathrm{Hom}_{\mathrm{Set}}(X,U(\cdot))$.

例 2.5.6 考虑函子 $P:\mathrm{Set}^{\mathrm{op}}\to\mathrm{Set}$，它将 $\mathrm{Set}$ 的对象 $S$ 映至其幂集 $P(S)$，将态射 $f:S\to T$ 映至 $T\supset A\mapsto f^{-1}(A)\subset S$。置 $\Omega:=\{0,1\}$，$u:=\{1\}\in P(\Omega)$。利用注记 2.5.3，我们断言 $(\Omega,u)$ 给出同构 $\phi:\mathrm{Hom}_{\mathcal{C}}(\cdot,\Omega)\xrightarrow{\sim}P$，从而 $P$ 可表。

对任意 Set 的对象 S, 相应的映射是

$$
\phi_{S}:\text{Hom}_{\text{Set}}(S,\Omega)\longrightarrow P(S)f\longmapsto f^{-1}(\{1\}).
$$

由中学数学可知 $\phi_{S}$ 是双射, 其逆将 $A\in P(S)$ 映至函数 $\mathbf{1}_{A}:S\to\Omega$, 其定义是 $\mathbf{1}_{A}(s)=1$ 当且仅当 $s\in A$.

可表函子在数学中有许多深刻的实例, 例如代数几何学中的模空间 (表几何对象的分类问题), 或拓扑学中的 Eilenberg-MacLane 空间 (表同调函子) 等等.

我们将经常省略符号 $h_{\mathcal{C}}$ 或 $k_{\mathcal{C}}$，将 $\mathcal{C}$ 直接看作 $\mathcal{C}^{\wedge}$ 或 $\mathcal{C}^{\vee}$ 的全子范畴. 在代数几何学等实际应用中，常有许多构造在 “具体” 的给定范畴 $\mathcal{C}$ 中颇为棘手，在 $\mathcal{C}^{\wedge}$ 或 $\mathcal{C}^{\vee}$ 中却有直截了当的定义. 所以不妨将米田嵌入类比于分析学中 L. Schwartz 的广义函数理论，惟其抽象，故堪实用.

<!-- page 55 -->

# 2.6 伴随函子

D. Kan 在 1958 年首先阐释了伴随对的概念. 伴随性在范畴论及其应用中几乎无所不在, 相关历史注记可参阅 [29, p.107].

定义 2.6.1 伴随对意指下述资料 $(F,G,\varphi)$, 其中 $C_{1}\xrightleftharpoons[G]{F}C_{2}$ 是一对函子, 而 $\varphi$ 是函子的同构

$$
\varphi:\mathrm{Hom}_{\mathcal{C}_2}(F(\cdot),\cdot)\overset{\sim}{\to}\mathrm{Hom}_{\mathcal{C}_1}(\cdot,G(\cdot)).
$$

一般称 $G$ 是 $F$ 的右伴随, $F$ 是 $G$ 的左伴随, 或说 $(F,G,\varphi)$ 是伴随对; 资料中的 $\varphi$ 经常省略不记.

例 2.6.2 选定域 $\mathbb{k}$. 在例 2.2.4 中, 我们业已定义了对偶函子 $D:\mathrm{Vect}(\mathbb{k})^{\mathrm{op}}\to\mathrm{Vect}(\mathbb{k})$, $DV:=V^{\vee}$. 存在自然的同构

$$
\varphi_{V,W}:\mathrm{Hom}_{\Bbbk}(V,W^{\vee})\longrightarrow\mathrm{Hom}_{\Bbbk}(W,V^{\vee})
$$

$$
f\longmapsto[w\mapsto[v\mapsto f(v)(w)]]
$$

其中 $V,W$ 是 $\mathbb{k}$-向量空间. 实际上, 两边都自然地同构于双线性型 $B:V\times W\to\mathbb{k}$ 构成的空间: 仅需将 $f\in\operatorname{Hom}_{\mathbb{k}}(V,W^{\vee})$ 映到 $B:(v,w)\mapsto f(v)(w)$; 交换 $V,W$ 的角色就得到 $\operatorname{Hom}_{\mathbb{k}}(W,V^{\vee})$ 情形. 这些同构重写为

$$
\varphi_{VW}:\mathrm{Hom}_{\mathtt{Vect}(\Bbbk)}(V,DW)\to\mathrm{Hom}_{\mathtt{Vect}(\Bbbk)^{\mathrm{op}}}(D^{\mathrm{op}}V,W)
$$

并且对变元 $V,W$ 满足函子性, 由此得到伴随对 $(D^{\mathrm{op}},D,\varphi)$.

注意到 $D$ 限制在 $\mathsf{Vect}_{f}(\Bbbk)$ 上给出范畴等价 $\mathsf{Vect}(\Bbbk)_{f}^{\mathrm{op}}\to\mathsf{Vect}_{f}(\Bbbk)$，见例 2.2.14。其证明关键是考虑态射 $\mathrm{id}_{\mathsf{Vect}(\Bbbk)}\to DD^{\mathrm{op}}$，它仅当限制在 $\mathsf{Vect}_{f}(\Bbbk)$ 上才是同构。对于一般的伴随对 $(F,G,\varphi)$，类似的态射仍扮演关键角色。

定义 2.6.3 设 $(F,G,\varphi)$ 为伴随对, 定义态射

$$
\eta=(\eta_{X})_{X\in\text{Ob}(\mathcal{C}_1)}:\text{id}_{\mathcal{C}_1}\longrightarrow GF
$$

如下

$$
\mathrm{Hom}_{\mathcal{C}_2}(FX,FX)\xrightarrow{\varphi}\mathrm{Hom}_{\mathcal{C}_1}(X,GFX)
$$

$$
\text{id}_{FX}\longmapsto\eta_{X}.
$$

<!-- page 56 -->

同理, 反转箭头即可定义态射 $\varepsilon=(\varepsilon_{X})_{X}:FG\to\mathrm{id}_{\mathcal{C}_2}$. 我们称 $\eta$ 是 $(F,G,\varphi)$ 的单位, 而 $\varepsilon$ 是余单位.

须验证 $\eta_{X}$ 确为自然变换. 诚然, 对于 $\mathcal{C}_{1}$ 中的态射 $h:X'\to X$, 由 $\varphi$ 的自然性知

![](../images/45d358aa4e97cf1cb723dceb.png)

的上, 下两子图皆交换; 按图索骥知 $\begin{array}{ccc}X'&\xrightarrow{\eta_{X'}}&GFX'\\\overset{h}{\downarrow}&\varphi(Fh)&\downarrow GFh\\X&\xrightarrow{\eta_{X}}&GFX\end{array}$ 也交换. 同理可证 $\varepsilon$ 是自然变换.

此外，单位和余单位各自按下式确定了 $\varphi$

$$
\begin{aligned}\varphi(f)=Gf\circ\eta_{X}:X\to GY,\quad\forall f:FX\to Y;\\\varphi^{-1}(g)=\varepsilon_{Y}\circ Fg:FX\to Y,\quad\forall g:X\to GY.\end{aligned}\tag{2.5}
$$

同样用交换图表论证之: 对于 $\varphi(f)$, 考虑

$$
\begin{array}{ccccccc}\mathrm{id}_{FX}&\in&\operatorname{Hom}(FX,FX)&\xrightarrow{\varphi}&\operatorname{Hom}(X,GFX)&&\ni&\eta_{X}\\\downarrow&&f_{*}\downarrow&&\downarrow^{(Gf)_{*}}&&\downarrow\\f&\in&\operatorname{Hom}(FX,Y)&\xrightarrow{\varphi}&\operatorname{Hom}(X,GY)&\ni&\varphi(f)=Gf\circ\eta_{X}.\end{array}
$$

![](../images/cdbb756f95b458cec74e0012.png)

反转箭头便得到 $\varphi^{-1}(g)$ 的情形.

以下要用到自然变换 $\eta G$, $G\varepsilon$, $F\eta$ 和 $\varepsilon F$, 相关符号的解释见 §2.2.

引理 2.6.4 对于伴随对 $(F,G,\varphi)$ 和相应的 $\eta:\mathrm{id}\to GF,\varepsilon:FG\to\mathrm{id}$, 我们有自然变换之间的等式.

$$
\begin{aligned}\left[G\xrightarrow{\eta G}(GF)G=G(FG)\xrightarrow{G\varepsilon}G\right]&=\mathrm{id}_{G},\\left[F\xrightarrow{F\eta}F(GF)=(FG)F\xrightarrow{\varepsilon F}F\right]&=\mathrm{id}_{F}.\end{aligned}\tag{2.6}
$$

证明 对任意 $Y\in\mathrm{Ob}(\mathcal{C}_{2})$, 据 $\varepsilon_{Y}:FGY\to Y$ 的定义和 (2.5) 可得

$$
\text{id}_{GY}=\varphi(\varepsilon_{Y})=G(\varepsilon_{Y})\circ\eta_{GY}:\ GY\to GY.
$$

<!-- page 57 -->

此即第一式. 同理, 用 $\mathrm{id}_{FX}=\varphi^{-1}(\eta_{X})$ 配合 (2.5) 可证第二式.

命题 2.6.5 对于给定的函子 $\mathcal{C}_{1}\xrightleftharpoons[G]{F}\mathcal{C}_{2}$，以下的映射互为逆

$\{\varphi:(F,G,\varphi)$ 是伴随对$\}\rightleftharpoons\{(\eta,\varepsilon):$ 满足 (2.6) $\}$

$$
\varphi\longmapsto(\eta_{X}:=\varphi(\mathrm{id}_{FX}),\varepsilon_{Y}:=\varphi^{-1}(\mathrm{id}_{GY})),
$$

$$
\varphi(f):=Gf\circ\eta_{X}\longleftarrow(\eta,\varepsilon).
$$

因此伴随对亦可用资料 $(F,G,\eta,\varepsilon)$ 描述，这样的好处是不牵涉 Hom 集.

证明 给定 $(\eta,\varepsilon)$ 满足 (2.6). 定义 $\varphi(f)=Gf\circ\eta_{X}$ 和 $\psi(g)=\varepsilon_{Y}\circ Fg$ 如 (2.5), 其中 $f:FX\to Y,g:X\to GY$. 依据 $\eta,\varepsilon$ 的自然性, $\varphi$ 和 $\psi$ 构成函子间的一对态射 $\mathrm{Hom}(F(\cdot),\cdot)\rightleftharpoons\mathrm{Hom}(\cdot,G(\cdot))$.

我们断言 $\psi\varphi=\mathrm{id}$: 左式将 $f$ 映至 $\varepsilon_{Y}\circ FGf\circ F\eta_{X}$. 由于 $\varepsilon$ 的自然性, 图表

$$
\begin{array}{ccc}FX&\xrightarrow{F\eta_{X}}&FGFX\xrightarrow{FGf}FGY\\&&\varepsilon_{FX}\downarrow&&\downarrow\varepsilon_{Y}\\&&FX\xrightarrow[f]{~}Y\end{array}
$$

交换. 因此 $\psi\varphi(f)=f\circ\varepsilon_{FX}\circ F\eta_{X}$, 根据 (2.6) 这无非是 $f$. 同理可证 $\varphi\psi=\mathrm{id}$. 故 $(F,G,\varphi)$ 是伴随对. 由定义立见 $\varphi(\mathrm{id}_{FX})=\eta_{X}$, $\psi(\mathrm{id}_{GY})=\varepsilon_{Y}$.

配合先前的讨论可以看出 ← 和 → 互逆. 证毕.

资料 $(F,G,\eta,\varepsilon)$ 里的 $\varepsilon$ (或 $\eta$) 是同构当且仅当 $G$ (或 $F$) 是全忠实函子; 习题中将勾勒其证明.

注记 2.6.6 关系式 (2.6) 还能用 2-胞腔 (见 §2.2) 的写法概括. 将横合成 $\eta G=\eta\circ\mathrm{id}_{G}:G\to GFG$ 表作

![](../images/30b6f5d303d599066f2a4852.png)

类似地描绘 $G\varepsilon$, $F\eta$, $\varepsilon F$ 等图表. 则 (2.6) 说的是

$$
\left[\begin{array}{c}\mathcal{C}_{2}\xrightarrow[ \text{ id }]{\text{ id }}\mathcal{C}_{1}\xrightarrow[F]{\text{ id }\Downarrow\eta}\mathcal{C}_{2}\xrightarrow[G]{\text{ id }}\mathcal{C}_{1}\\\xrightarrow[\text{ id }]{\text{ id }\Downarrow\text{ id }}\end{array}\right]=[\text{ id }_{G}:G\to G]
$$

<!-- page 58 -->

以及

![](../images/49a534e9adbb37af0de92fb7.png)

其中左图皆表自然变换的纵合成. 进一步, 还可以把图表调整为便于记忆的形式:

![](../images/16648e2bc68fc3f8ebbb149b.png)

和

![](../images/3310f460f0fdff591a8efe00.png)

![](../images/4519fae6a342921d130d9b29.png)

职是之故，(2.6) 又叫作三角等式. 我们在 §3.5 还会遇到这些图表.

例 2.6.7 忘却函子 $Top\to Set$ 兼有左右伴随函子: 左伴随函子 $L:Set\to Top$ 赋予一个集合离散拓扑 (所有子集皆开), 而右伴随函子 $R:Set\to Top$ 赋予一个集合 S 平凡拓扑 (仅 $\varnothing,S$ 开).

例2.6.8 数学中还有许多构造是忘却函子或包含函子的左伴随. 以下举少量例子.

1. 忘却函子 $\mathrm{Grp}\to\mathrm{Set}$ 的左伴随是自由群函子: $F:X\mapsto\mathbf{F}(X)$ (定义 4.8.2), 其单位是集合 $X$ 到其自由群的嵌入 $X\hookrightarrow\mathbf{F}(X)$. 以后我们还会考察自由模和多项式环等类似的自由构造, 无论对哪一种结构, 准则不外乎

“自由是遗忘的左伴随”.

命题 2.6.10 将阐明伴随函子的唯一性, 故上句应当视作自由构造的一般刻画.

2. 包含函子 $\mathsf{Ab}\to\mathsf{Grp}$ 的左伴随是 $\mathsf{Abel}$ 化函子 $G\mapsto G/G_{\mathrm{der}}$, 其单位是商同态 $G\to G/G_{\mathrm{der}}$.

3. 沿用例 2.4.6 的记号. 包含函子 $\mathsf{ComMetr}\to\mathsf{Metr}$ 的左伴随是完备化 $(X,d)\mapsto(\hat{X},\hat{d})$, 其单位是标准 (对角) 的等距嵌入 $X\hookrightarrow\hat{X}$.

4. 令 CHaus 为紧 Hausdorff 拓扑空间构成的范畴, 包含函子 $\mathrm{CHaus}\to\mathrm{Top}$ 的左伴随是 Stone-Čech 紧化 $X\mapsto\beta X$, 其单位是紧化带有的连续映射 $X\to\beta X$.

<!-- page 59 -->

以下结果表明伴随函子对变元 $Y\in\mathrm{Ob}(\mathcal{C}_{2})$ 其实是一种“逐点”的构造. 置

$$
A_{Y}:=\operatorname{Hom}_{\mathcal{C}_2}(F(\cdot),Y)\in\mathcal{C}_{1}^{\wedge}.
$$

命题 2.6.9 函子 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 有右伴随的充分必要条件是 $A_{Y}$ 对每个 $Y$ 皆可表; 类似地, $G:\mathcal{C}_{2}\to\mathcal{C}_{1}$ 有左伴随的充分必要条件是 $\operatorname{Hom}_{\mathcal{C}_1}(X,G(\cdot))$ 对每个 $X$ 皆可表.

证明 证明 $F$ 的情形即可. 必要性是显然的. 反之, 假设对每个 $Y$ 存在对象 $GY$ 和同构 $\psi_{Y}:h_{\mathcal{C}_1}(GY)\xrightarrow{\sim}A_{Y}:=\operatorname{Hom}(F(\cdot),Y)$. 请留意 $h_{\mathcal{C}}(GY)=\operatorname{Hom}_{\mathcal{C}_2}(\cdot,GY)$. 引理 2.5.4 断言 $(GY,\psi_{Y})$ 的唯一性: 它是逗号范畴 $(h_{\mathcal{C}_1}/A_{Y})$ 的终对象. 对每个 $Y$ 选定 $(GY,\psi_{Y})$. 任意态射 $h:Y\to Y'$ 诱导 $h_{*}:A_{Y}\to A_{Y'}$, 因而存在唯一的 $Gh:GY\to GY'$ 使得下图交换

$$
\begin{array}{ccc}h_{\mathcal{C}_1}(GY)&\xrightarrow[\sim]{\psi_{Y}}&A_{Y}\\h_{\mathcal{C}_1}(Gh)\big\downarrow&&\big\downarrow^{h_*}\\h_{\mathcal{C}_1}(GY')&\xrightarrow[\psi_{Y'}]{\sim}&A_{Y'}.\end{array}
$$

由此易知 $(GY,\psi_{Y})_{Y}$ 给出 $G:\mathcal{C}_{2}\to\mathcal{C}_{1}$ 和 $\varphi=\psi^{-1}:\operatorname{Hom}(F(\cdot),\cdot)\xrightarrow{\sim}\operatorname{Hom}(\cdot,G(\cdot))$. $\square$
命题 2.6.10 函数 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 若有右伴随，则在下述意义下唯一：若 $(F,G,\varphi)$ 和 $(F,G',\varphi')$ 是伴随对，则存在唯一的同构 $\psi:G\xrightarrow{\sim}G'$ 使得对每个 $Y\in\operatorname{Ob}(\mathcal{C}_{1})$ 下图交换

![](../images/20db32ff4c064f02c1560d7e.png)

左伴随也满足类似的唯一性.

证明 类似命题 2.6.9 的证明, 我们利用 $(GY,\varphi_{Y})$, $(G'Y,\varphi_{Y}')$ 在 $(h_{\mathcal{C}_1}/A_{Y})$ 中同为终对象的性质, 对每个 $Y$ 制造同构 $\psi_{Y}:GY\to G'Y$, 并用终对象的泛性证明 $(\psi_{Y})_{Y}$ 成一自然变换. $\square$

伴随对还可以作合成, 以下我们略去其中的 $\varphi$, 其定义在证明中是明显的.

命题 2.6.11 考虑函子 $\mathcal{C}_{1}\xrightleftarrow{F}_{G}\mathcal{C}_{2}\xrightleftarrow{F'}{\mathcal{C}_{3}}$ 若 $(F,G,\eta,\varepsilon),(F',G',\eta',\varepsilon')$ 是伴随对，则 $(F'F,GG',G\eta'F\circ\eta,\varepsilon'\circ F'\varepsilon G')$ 亦然. 其中 $\circ$ 代表纵合成.

证明 考虑以下同构

$$
\mathrm{Hom}_{\mathcal{C}_3}(F'F(\cdot),\cdot)\to\mathrm{Hom}_{\mathcal{C}_2}(F(\cdot),G'(\cdot))\to\mathrm{Hom}_{\mathcal{C}_1}(\cdot,GG'(\cdot))
$$

<!-- page 60 -->

的合成. 单位和余单位的计算留予读者.

最后, 我们比较范畴等价 (定义 2.2.8) 与伴随对 $(F,G,\eta,\varepsilon)$ 的定义. 拟逆函子带有的同构 $\eta:\mathrm{id}_{\mathcal{C}_1}\overset{\sim}{\to}GF$ 和 $\varepsilon:FG\overset{\sim}{\to}\mathrm{id}_{\mathcal{C}_2}$ 形似伴随对的单位和余单位, 问题是它们未必适合于三角等式 (2.6), 须作适当调整. 本书不调用以下定理, 但证明是有趣的.

定理 2.6.12 (伴随等价) 考虑互为拟逆的函子 $\mathcal{C}_{1}\xrightleftharpoons[G]{F}\mathcal{C}_{2}$ , 并给定同构 $\eta:\mathrm{id}\rightsquigarrow GF$ 和 $\varepsilon:FG\rightsquigarrow\mathrm{id}$ , 那么存在唯一的 $\varepsilon':FG\rightsquigarrow\mathrm{id}$ 使得 $(F,G,\eta,\varepsilon')$, $(G,F,\varepsilon'^{-1},\eta^{-1})$ 皆成伴随对.

![](../images/98e87351664723900b7e388f.png)

证明 首务是定义 $\varepsilon'$ 并验证 $(F,G,\eta,\varepsilon')$ 所需满足的三角等式

$$
(\varepsilon'F)(F\eta)=\mathrm{id}_{F},\tag{2.7}
$$

$$
(G\varepsilon')(\eta G)=\mathrm{id}_{G}.\tag{2.8}
$$

既然 $\varepsilon',\eta$ 为同构, 对上式所有态射取逆也就导出 $(G,F,\varepsilon'^{-1},\eta^{-1})$ 的情形. 兹定义同构 $FG\to\mathrm{id}$

$$
\varepsilon':=\varepsilon\cdot(F\eta^{-1}G)\cdot(FG\varepsilon^{-1})\quad(纵合成).
$$

我们用称为线图的可视化技巧来研究函子与其间的态射，符号中将省略范畴。图中以函子为节点，以函子间的态射为边，自上而下。若函子 $A,B$ 的合成有意义，合成函子 $AB=A\circ B$ 以节点的水平并置表示。纵，横两种合成分别有如下图解。

![](../images/104db0247753fdc248101b33.png)

引理 2.2.7 相当于说图表合成时可以先纵后横, 或先横后纵. 我们按惯例不标注恒等函子. 于是 $\eta,\varepsilon$ 及其逆图解如下.

![](../images/2f12645ff423b223acc09364.png)

<!-- page 61 -->

对于函子的恒等自同构, 相应的边不予命名. 兹断言 $\varepsilon':FG\to\mathrm{id}$ 有两种表法如下:

![](../images/4632a0f7310a13ca99e1a81e.png)

左边诚然是 $\varepsilon\cdot(F\eta^{-1}G)\cdot(FG\varepsilon^{-1})$ 的图解, 因为 $FG\varepsilon^{-1}$ 无非是 $\varepsilon^{-1}$ 左横合成 $\mathrm{id}_{F}$, $\mathrm{id}_{G}$, 依此类推. 为了过渡到右图, 将 $FG\varepsilon^{-1}:FG\to FGFG$ 表作:

![](../images/627512072deb1b0e074c1bb4.png)

因为与恒等函子的横合成不起作用, 上层的 $\varepsilon$ 放在左侧或右侧是一样的, 右图遂化作

![](../images/750bc7192d2d65366f3401f5.png)

等式右边的底部再装配 $\epsilon\cdot(F\eta^{-1}G)$, 便是 (2.9).

现在来证明 (2.8). 将 (2.9) 的左图代入 $\varepsilon'$，省略函子标记以表 $(G\varepsilon')(\eta G)$ 为

![](../images/0c4b6e463fde5a915103ed66.png)

从左图化到右图的方法是先将图按垂直方向拉开 (即在中间插入 $\mathrm{id}_{F}$, $\mathrm{id}_{G}$ 等), 然后将 $\eta^{-1}$ 向左挪动, 道理和 (2.9) 的论证类似. 现在可以用 $\eta\eta^{-1}=\mathrm{id}_{GF}$ 和 $\varepsilon^{-1}\varepsilon=\mathrm{id}$ 来将

<!-- page 62 -->

右图化作

![](../images/5df28a6c2ec5ab5367e4638c.png)

这就证出了 (2.8). 至于 (2.7) 的情形几乎以上论证的镜像, 唯一差别是改用 (2.9) 的右图代入 $\varepsilon'$。

最后证唯一性．假设 $\varepsilon'':FG\to\mathrm{id}$ 也满足 (2.7) 和 (2.8)．注意到 $\varepsilon''\cdot(\varepsilon'FG)=\varepsilon'\cdot(FG\varepsilon'')$；这是因为两者对应同一个图表 $FGFG\to\mathrm{id}$：

![](../images/599ad7cb35bdf4ef3fc6131c.png)

此外易见 $(\varepsilon'F\cdot F\eta)G=\varepsilon'FG\cdot F\eta G$ 和 $F(G\varepsilon''\cdot\eta G)=FG\varepsilon''\cdot F\eta G$; 应用 (2.7) 和 (2.8) 可知这两者都等于 $\mathrm{id}_{FG}$; 综之 $\varepsilon''=\varepsilon''\cdot(\varepsilon'FG)(F\eta G)=\epsilon'(FG\varepsilon')(F\eta G)=\epsilon'$. 唯一性得证. $\square$

范畴论中还有许多类似的可视化技巧, 读者不妨参阅 P. Selinger 在 [7, Chapter 4] 撰写的综述. 在 §3.3 还会碰上类似的手法.

# 2.7 极限

我们先给出极限的一般定义, 然后逐步剖析.

定义2.7.1 令 $I,\mathcal{C}$ 为范畴. 定义对角函子 $\Delta:\mathcal{C}\to\mathcal{C}^{I}:=\mathrm{Fct}(I,\mathcal{C})$ 如下: 它将任一 $X\in\mathrm{Ob}(\mathcal{C})$ 映至常值函子

$$
\Delta(X):I\longrightarrow\mathcal{C}\begin{cases}\forall i\in\text{Ob}(I),&i\longmapsto X\\\forall[i\to j]\in\text{Mor}(I),&[i\to j]\longmapsto[\text{id}_{X}:X\to X].\end{cases}
$$

给定态射 $f:X\to Y$，范畴 $\mathcal{C}^{I}$ 中 $\Delta(f):\Delta(X)\to\Delta(Y)$ 的定义是显然的：它对每个 $i\in\mathrm{Ob}(I)$ 指定 $f:X\to Y$.

以 $I^{\mathrm{op}}$ 代 $I$, 同样可定义对角函子 $\Delta:\mathcal{C}\to\mathcal{C}^{I^{\mathrm{op}}}:=\mathrm{Fct}(I^{\mathrm{op}},\mathcal{C})$. 回忆定义 2.4.7 及

<!-- page 63 -->

其后的讨论: 对于函子 $I\stackrel{\alpha}{\to}\mathcal{C}\stackrel{\beta}{\leftarrow}I^{\mathrm{op}}$, 可以构造两种逗号范畴

$$
\begin{aligned}\left[1\stackrel{j_{\alpha}}{\longrightarrow}\mathcal{C}^{I}\xleftarrow{\Delta}\mathcal{C}\right]&\rightsquigarrow&(j_{\alpha}/\Delta)=:(\alpha/\Delta),\\\left[\mathcal{C}\stackrel{\Delta}{\longrightarrow}\mathcal{C}^{I^{\text{op}}}\stackrel{j_{\beta}}{\longleftarrow}1\right]&\rightsquigarrow&(\Delta/j_{\beta})=:(\Delta/\beta).\end{aligned}
$$

定义 2.7.2 (极限) 令 $I,C$ 为范畴. 考虑函子 $\alpha:I\to\mathcal{C}$ 和 $\beta:I^{\text{op}}\to\mathcal{C}$.

1. 逗号范畴 $(\alpha/\Delta)$ 中若存在始对象则记作 $\varinjlim\alpha$，称为 $\alpha$ 的归纳极限；

2. 逗号范畴 $(\Delta/\beta)$ 中若存在终对象则记作 $\varprojlim\beta$, 称为 $\beta$ 的投射极限. 我们也说它们是以 $I$ 为指标的极限.

关于极限的术语尚未统一, 以下是几种常见版本.

<table><tr><td>$\xrightarrow{\text{lim}}$</td><td>$\xleftarrow{\text{lim}}$</td></tr><tr><td>归纳极限</td><td>投射极限</td></tr><tr><td>正向极限</td><td>逆向极限</td></tr><tr><td>余极限 (colim)</td><td>极限 (lim)</td></tr></table>

![](../images/836aac684ae0a0eb7080ca9c.png)

命题 2.4.2 确保各极限若存在则唯一. 更明确地说, 逗号范畴给出下述基于 $\mathcal{C}$ 中交换图表的描述

$(\alpha/\Delta):\left\{\begin{array}{l}\text{对象: }\left(L,(\alpha(i)\xrightarrow{f_{i}}L)_{i\in\mathrm{Ob}(I)}\right),\quad\forall[i\xrightarrow{\phi}j],\quad\alpha(i)\xrightarrow{\alpha(\phi)}\alpha(j)\\\text{态射: }\left[\varphi:(L,(f_{i})_{i})\to(L',(f'_{i})_{i})\right]=\forall i,\quad\alpha(i)\xrightarrow{f_{i}}L\\f'_{i}\xrightarrow{\downarrow\varphi}L'\end{array}\right.$
$(\Delta/\beta):\left\{\begin{array}{l}\text{对象: }\left(L,(L\xrightarrow{g_{i}}\beta(i))_{i\in\mathrm{Ob}(I)}\right),\quad\forall[i\xrightarrow{\phi}j],\quad\beta(i)\xleftarrow{\beta(\phi)}\beta(j)\\\text{态射: }\left[\varphi:(L,(g_{i})_{i})\to(L',(g'_{i})_{i})\right]=\forall i,\quad\beta(i)\xleftarrow{g_{i}}L\\g'_{i}\xleftarrow{\downarrow\varphi}L'\end{array}\right.$

一些文献将 $(\alpha/\Delta)$ 和 $(\Delta/\beta)$ 的对象分别称作余锥和锥, 这是直观的.

依此，$\alpha$ 的归纳极限可以重新理解为资料 $(\underrightarrow{\lim}\alpha,\alpha(i)\xrightarrow{\iota_{i}}\underrightarrow{\lim}\alpha)$，而 $\beta$ 的投射极限

<!-- page 64 -->

为资料 $(\varprojlim\beta,p_{i}:\varprojlim\beta\xrightarrow{p_{i}}\beta(i))$，各自的泛性质图解为

![](../images/e4c423f61bfaaf4089a07db0.png)

![](../images/dd48d306151f181968fa90bf.png)

*(2.10)*

图表的读法是: 对每个 $(\alpha/\Delta)$ 或 $(\Delta/\beta)$ 的对象 $(L,\ldots)$, 图中存在唯一的态射 $\dashrightarrow$ 使得全图对任意 $\phi\in\mathrm{Mor}(I)$ 皆交换.

注记 2.7.3 注意到 (2.10) 中两图箭头反向. 其实 $\varinjlim$ 和 $\varprojlim$ 是对偶的概念: 设 $\alpha:I\to\mathcal{C}$, 对反范畴有相应的 $\alpha^{\mathrm{op}}:I^{\mathrm{op}}\to\mathcal{C}^{\mathrm{op}}$ (注记 2.2.2). 对 $I^{\mathrm{op}}$ 和 $\mathcal{C}^{\mathrm{op}}$ 仍有相应的对角函子 $\Delta^{\mathrm{op}}$. 从而导出

$$
(\alpha/\Delta)^{\text{op}}=(\Delta^{\text{op}}/\alpha^{\text{op}}),
$$

$\varprojlim(\alpha^{op})=\varinjlim\alpha$, 假设任一侧的极限存在.

**引理 2.7.4** 设 $\psi:\alpha\to\alpha'$ 是函子范畴 $\mathcal{C}^{I}$ 中的态射，假定相应的 $\varinjlim$ 皆存在，则存在唯一的态射 $\varinjlim_{\psi(i)\downarrow}\alpha(i)\longrightarrow\varinjlim_{\psi_1\to\psi_2}\alpha$ 使得 $\psi_{i}\uparrow$ $\varinjlim_{\psi_1\to\psi_2}\alpha'(\psi_{i})\to\varinjlim_{\psi_1\to\psi_2}\alpha'(\psi_{i})\to\varinjlim_{\psi_2\to\psi_1}\alpha'(\psi_{2})$
则 $\varinjlim_{\psi_2\to\psi_1}(\psi_{2}\psi_{1})=\varinjlim_{\psi_2\to\psi_1}\varinjlim_{\psi_1\to\psi_2}\varinjlim_{\psi_1\to\psi_2}\varphi_{1}\varinjlim_{\psi_2\to\psi_1}\varphi_{2}$ 对 $\varprojlim$ 也有类似的结果：$\psi:\beta\to\beta'$ 自然地诱导出 $\varprojlim_{\psi}\beta\to\varprojlim_{\psi}\beta'$ 等等.

证明 在 $\varinjlim\alpha$ 的泛性质中考虑 $L:=\varinjlim\alpha'\leftarrow\alpha'(i)\xleftarrow{\psi(i)}\alpha(i)$ 即可. 性质 $\varinjlim(\psi_{2}\psi_{1})=\varinjlim\psi_{2}\varinjlim\psi_{1}$ 源自

$$
\begin{array}{ccc}\alpha(i)&\longrightarrow&\alpha'(i)\longrightarrow\alpha''(i)\\\downarrow&\downarrow&\downarrow\\\underrightarrow{\lim}\alpha&\longrightarrow&\underrightarrow{\lim}\alpha'\longrightarrow\underrightarrow{\lim}\alpha''\end{array}\qquad i\in\mathrm{Ob}(I)
$$

全图的交换性.

以下遵循约定 2.1.4, 区分范畴与小范畴. 我们仅考虑 $I$ 是小范畴情形的极限. 这主要是为了陈述方便, 而且按假设 1.5.2 总能扩大所选的宇宙 $\mathcal{U}$ 使得所论的范畴都是小范畴. 但也请读者先留个心眼, 因为在一些场合下集合的大小确实会造成实质差异, 例如下面要提到的命题 2.8.2.

<!-- page 65 -->

例 2.7.5 取 $\mathcal{C}:=\text{Set}$ 并设 $I$ 是小范畴. 我们先构造 $\underbrace{\lim}\beta$. 定义

$$
\begin{aligned}\varprojlim\beta&:=\left\{(x_{i})_{i\in\operatorname{Ob}(I)}\in\prod_{i}\beta(i):\forall\sigma\in\operatorname{Hom}_{I}(i,j),\beta(\sigma)(x_{j})=x_{i}\right\}\\&=\ker\left[\prod_{i}\beta(i)\rightrightarrows\prod_{\sigma}\beta(s(\sigma))\right]\text{（等化子）},\end{aligned}
$$

$\ker[\cdots]$ 的双箭头分别以映射 $(x_{i})_{i}\mapsto x_{s(\sigma)}$ 和 $(x_{i})_{i}\mapsto\beta(\sigma)(x_{t(\sigma)})$ 为其 “$\sigma$-坐标”，其中 $\sigma$ 取遍 $I$ 中态射。上式是 $\mathsf{Set}$ 的一个对象，它带有一族投影映射 $p_{j}:\varprojlim\beta\to\beta(j)$，$p_{j}((x_{i})_{i})=x_{j}$，其中 $j$ 取遍 $\mathrm{Ob}(I)$。不难验证 $(\varprojlim\beta,(p_{j})_{j})$ 是 $\beta$ 的投射极限。

接着考虑 $\alpha:I\to\text{Set}$. 定义

$$
\varinjlim\alpha:=\left(\bigsqcup_{i\in\operatorname{Ob}(I)}\alpha(i)\right)/\sim
$$

其中$\bigsqcup_{i}\alpha(i)$ 代表无交并，$\sim$ 是下述关系生成的等价关系

$$
x\sim\alpha(\sigma)(x),\quad\sigma:i\to j,\quad x\in\alpha(i).
$$

由商集的性质得到一族映射 $\iota_{j}:\alpha(j)\to\varinjlim\alpha$，其中 $j$ 取遍 $\operatorname{Ob}(I)$；它映 $x\in\alpha(j)$ 至含 $x$ 的等价类。不难验证 $(\varinjlim\alpha,(\iota_{j})_{j})$ 是 $\alpha$ 的归纳极限。
定理：如果

上述构造有一个明显缺陷：它仅说明如何“生成”等价关系～，却没有直接的描述。弥补这点需要对 $I$ 施加进一步的条件，我们顺势引入滤过范畴的概念。

定义2.7.6 非空范畴I若满足以下条件，则称为滤过的：

◇ 对任意 $i,j\in\operatorname{Ob}(I)$ 存在 $k\in\operatorname{Ob}(I)$ 及态射 $i\to k,j\to k$;

◇ 对任意箭头 $f,g:i\to j$, 存在 $k\in\text{Ob}(I)$ 和 $h:j\to k$, 使得 $hf=hg$.

对于来自非空偏序集 $(I,\leq)$ 的范畴, 第二个条件是多余的, 此时我们回到 §4.10 定义之滤过偏序概念. 例如偏序集 $(\mathbb{Z}_{\geq1},\leq)$ 便是滤过偏序集.

现在回到例 2.7.5 的函子 $\alpha:I\to\mathsf{Set}$ 并假设 $I$ 滤过. 在无交并 $\bigsqcup_{i\in\mathrm{Ob}(I)}\alpha(i)$ 上定义关系 $\sim$ 如下: 对任意 $i,j\in\mathrm{Ob}(I)$ 及 $x_{i}\in\alpha(i)$, $x_{j}\in\alpha(j)$, 若

$$
\text{存在}\begin{cases}f:i\to k,\\g:j\to k\end{cases}\text{ 使得 }\alpha(f)(x_{i})=\alpha(g)(x_{j})\in\alpha(k)\tag{2.11}
$$

则定 $x_{i}\sim x_{j}$，显然例 2.7.5 中的等价关系也必须满足这个性质，若我们能说明 $\sim$ 已然是等价关系，则这里的 $\sim$ 就是例 2.7.5 中的 $\sim$。反身性和对称性实属显然，现验证传递

<!-- page 66 -->

性如下：设 $(x_{i}\sim x_{j})\wedge(x_{j}\sim x_{k})$，存在图表

![](../images/b9a85b6f4aa62c8e5a552c14.png)

其中的虚线箭头和 $g$ 由定义 2.7.6 的第一条补全. 然而 $x_{h}$ 和 $x_{h'}$ 在虚箭头下的像未必相同, 为此我们利用定义第二条找到 $I$ 中态射 $g\to g'$, 使得合成态射 $j\to h\to g\to g'$ 同 $j\to h'\to g\to g'$ 相等; 在图表中以 $g'$ 代 $g$ 便可确保 $x_{i}\sim x_{k}$. 故 $\sim$ 为等价关系. 由 $\sim$ 的定义亦可导出 (2.10) 的左图交换. 综之,

$$
\varinjlim\alpha:=\bigsqcup_{i\in\operatorname{Ob}(I)}\alpha(i)/\sim
$$

尔后我们还会在不同范畴中反复考虑滤过的$\underset{\to}{\lim}$.

例 2.7.7 同样方法可构造范畴 $\mathcal{C}:=\text{Top}$ 中的极限. 对于小范畴 $I$, 极限 $(\varinjlim\alpha,\iota_{j})$ 和 $(\varprojlim\beta,p_{j})$ 的构造与 $\text{Set}$ 完全相同, 只消赋予这些集合商拓扑或子空间拓扑 [57, §3.1, §3.4].

给定范畴 $\mathcal{C}$. 尽管所论的极限在 $\mathcal{C}$ 中未必存在, 一旦将 $\mathcal{C}$ 嵌入函子范畴 $\mathcal{C}^{\wedge}$ 或 $\mathcal{C}^{\vee}$ (参考 §2.5), 则能确保所有 (小) 极限的存在性.

命题 2.7.8 设 $I$ 为小范畴，函子 $\alpha:I\to\mathcal{C}^{\wedge}$ 的极限由如下定义的对象 “$\varinjlim$” $\alpha\in\mathrm{Ob}(\mathcal{C}^{\wedge})$

$$
“\varinjlim”\alpha:S\longmapsto\varinjlim(\alpha(S)),
$$

$$
[T\xrightarrow{f}S]\rightsquigarrow\varinjlim\alpha(S)\xrightarrow{\varinjlim\alpha(f)}\varinjlim\alpha(T),
$$

连同自然态射族 $\alpha(j)(\cdot)\to\underrightarrow{\lim}\alpha(\cdot)$ 给出, 其中 $j\in\operatorname{Ob}(I)$ 而 $\underrightarrow{\lim}\alpha(f)$ 的构造见引理 2.7.4; 这里不带引号的 $\underrightarrow{\lim}$ 是 Set 中的极限. 类似地, 函子 $\beta:I^{\mathrm{op}}\to\mathcal{C}^{\wedge}$ 的极限由

$$
\text{``}\varprojlim\text{"}\beta:S\longmapsto\varprojlim\left(\beta(S)\right)
$$

等资料给出. 类似性质对取值在 $\mathcal{C}^{\vee}$ 的情形同样成立, 我们在符号上将这些极限不予区

<!-- page 67 -->

分地记作

$$
“\varinjlim”\alpha:S\longmapsto\varprojlim(\alpha(S)),\alpha:I\to\mathcal{C}^{\wedge}或\mathcal{C}^{\vee},
$$

$$
“\varprojlim”\beta:S\longmapsto\varinjlim(\beta(S)),\beta:I^{\text{op}}\to\mathcal{C}^{\wedge}\text{或}\mathcal{C}^{\vee}.
$$

证明 讨窍是对函子逐点地（或逐对象地）取极限以化约到 Set 情形，仅以 $\alpha:I\to\mathcal{C}^{\wedge}$ 和 “$\varinjlim$”$\alpha$ 的情形阐释．考虑相应的图表 (2.10) 并给定 $L\in\mathcal{C}^{\wedge}$ 和一族态射 $\alpha(i)\to L$．对于每个 $S\in\mathrm{Ob}(\mathcal{C})$，根据 Set 中 $\varinjlim$ 的构造可知存在唯一的 $\varphi(S)$ 使得图表 $\begin{aligned}\alpha(i)(S)&\xrightarrow{\text{常}}\varinjlim_{\varphi(S)}\alpha(S)\\&\xrightarrow{L(S)}\end{aligned}$ 对所有 i 交换．关键在于证明这些 $\varphi(\cdot)$ 能在 $\mathcal{C}^{\wedge}$

中拼为 “$\varinjlim$”$\alpha\xrightarrow{\varphi}L$．考虑 $\mathcal{C}$ 中任意态射 $f:T\to S$，以下将 $L(S)$ 视同常值函子 $\Delta(L(S)):I\to\mathbf{Set}$，易见其 $\varinjlim$ 是 $L(S)$ 自身 (请验证)；对 $L(T)$ 亦同．于是由引理 2.7.4 导出：对每个 $i\in\mathrm{Ob}(I)$

![](../images/0b44801f6c326fa91ea6f611.png)

$$
\varinjlim\alpha(S)\xrightarrow{\lim\alpha(f)}\varinjlim\alpha(T)
$$

![](../images/e5feb78b6b398d63770f9bed.png)

$$
L(S)\xrightarrow[L(f)]{}L(T)
$$

而右图就是 $\varphi(\cdot)$ 所需的函子性.

如此一来, 极限的存在性就归结为函子的可表性, 见 §2.5.

命题 2.7.9 设 $I$ 为小范畴. 以下我们利用函子 $k_{\mathcal{C}}$ 和 $h_{\mathcal{C}}$, 分别将 $\mathcal{C}$ 看作 $\mathcal{C}^{\vee}$ 和 $\mathcal{C}^{\wedge}$ 的子范畴.

1. 函子 $\alpha:I\to\mathcal{C}$ 的归纳极限存在当且仅当 “$\varinjlim$” $\alpha\in\mathcal{C}^{\vee}$ 可表; 给定 $\alpha$ 的极限相当于给定对象 $\varinjlim\alpha\in\mathrm{Ob}(\mathcal{C})$ 连同一个同构 $k_{\mathcal{C}}(\varinjlim\alpha)\to\varinjlim\alpha$.

2. 函子 $\beta:I^{\mathrm{op}}\to\mathcal{C}$ 的投射极限存在当且仅当 “$\varprojlim$” $\beta\in\mathcal{C}^{\wedge}$ 可表；给定 $\beta$ 的极限相当于给定对象 $\varprojlim\beta\in\mathrm{Ob}(\mathcal{C})$ 连同一个同构 $h_{\mathcal{C}}(\varprojlim\beta)\to\varprojlim\beta$.

极限的性质遂可简洁地刻画为

$$
\text{Hom}_{\mathcal{C}}(\underrightarrow{\lim}\alpha,\cdot)\xrightarrow{\sim}\underleftarrow{i}\text{Hom}_{\mathcal{C}}(\alpha(i),\cdot)=\text{“}\underrightarrow{\lim}\alpha,
$$

$$
\text{Hom}_{\mathcal{C}}(\cdot,\varprojlim\beta)\to\varprojlim_{i}\text{Hom}_{\mathcal{C}}(\cdot,\beta(i))=\varinjlim\beta.
$$

注意到这里的 $\mathcal{C}^{\vee}$ 与 $\mathcal{C}^{\wedge}$ 不能互换：在 $\mathrm{Hom}_{\mathcal{C}}$ 外头的极限必须是 $\varprojlim$!

<!-- page 68 -->

证明 先考虑归纳极限的情形. 将 (2.10) 中的泛性质改写为: 给定 $\alpha$ 的极限相当于给定对象 $\underrightarrow{\lim}\alpha\in\mathrm{Ob}(\mathcal{C})$, 连同一族态射 $\iota_{i}:\alpha(i)\to\underrightarrow{\lim}\alpha$, 使得函子间的态射

$$
k_{\mathcal{C}}(\varprojlim\alpha)\longrightarrow\operatorname{Hom}_{\mathcal{C}}(\varinjlim\alpha,\cdot)\xrightarrow{\xi}\xrightarrow{\varprojlim}_{\cup}\operatorname{Hom}_{\mathcal{C}}(\alpha(i),\cdot)=\text{“}\varinjlim\alpha\cup f\longmapsto(\iota_{i}^{*}f=f\circ\iota_{i})_{i\in\operatorname{Ob}(I)}
$$

为同构．反过来说，任何同构 $\xi:k_{\mathcal{C}}(\varinjlim\alpha)\rightsquigarrow\varinjlim\alpha$ 都可由一族 $\iota_{i}:\alpha(i)\to\varinjlim\alpha$ 如是导出：这是定理 2.5.1 的应用，或者更直截了当地将上图的变元取为 $\varinjlim\alpha$，则 $f=\mathrm{id}$ 的像就是所求的 $(\iota_{i})_{i}$．

投射极限的处理方法完全类似, 此时考察的同构是

$$
\begin{aligned}\operatorname{Hom}_{\mathcal{C}}(\cdot,\varprojlim\beta)&\longrightarrow\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}}(\cdot,\beta(i))=\text{``}\varprojlim\beta\\&\cup\quad\cup\\f&\longmapsto(p_{i*}f=p_{i}\circ f)_{i\in\operatorname{Ob}(I)}\end{aligned}
$$

明所欲证.

命题 2.7.9 可将极限的许多性质化约到集合情形, 实质地简化论证. 我们且看一个例子.

引理 2.7.10 设 $I,J$ 为小范畴, 假设 $\mathcal{C}$ 中具有以 $I,J$ 为指标的 $\xrightarrow{\lim}$. 考虑函子 $\alpha:I\times J\to\mathcal{C}$, 存在典范同构

$$
\varinjlim_{j}\left(\varinjlim\alpha(\cdot,j)\right)\simeq\varinjlim\alpha\simeq\varinjlim_{i}\left(\varinjlim\alpha(i,\cdot)\right)
$$

其中左项极限先对 $I$ 再对 $J$ 取, 右项反之. 投射极限 $\varprojlim\beta$ 的情形类似.

证明 证 $\varinjlim$ 情形即足. 给定 $I$ 中的态射 $i\to i'$, 引理 2.7.4 对每个 $j$ 给出自然的交换图表

![](../images/bf0448e70aa1651386132d1e.png)

因此断言中左项的极限有意义, 右项亦同. 命题 2.7.9 将断言化约到范畴 $C=\text{Set}$ 中的 $\varprojlim$ 情形, 后者从例 2.7.5 的构造看乃是自明的. $\square$

如果范畴 $I$ 的对象和态射集皆为有限集, 相应的极限称为有限极限, 此时常用图表来描述 $I$ 的构造. 极限可以分成两步来构造: 积 (或余积) 与等化子 (或余等化子); 以下讨论中都假设所论极限存在.

<!-- page 69 -->

1. 取 $I$ 为离散范畴, 不妨把 $I$ 等同于 $\mathrm{Ob}(I)$. 此时 $\varinjlim\alpha(i)$ 称作对象 $X_{i}:=\alpha(i)$ 的余积, 写作 $\coprod_{i\in I}X_{i}$; 相应地, $\prod_{i\in I}Y_{i}:=\varprojlim\beta(i)$ 称作对象 $Y_{i}:=\beta(i)$ 的积. 泛性质 (2.10) 化作

$$
\begin{aligned}\operatorname{Hom}_{\mathcal{C}}\left(\coprod_{i\in I}X_{i},\cdot\right)&\xrightarrow{\sim}\prod_{i\in I}\operatorname{Hom}_{\mathcal{C}}(X_{i},\cdot)&\operatorname{Hom}_{\mathcal{C}}\left(\cdot,\prod_{i\in I}Y_{i}\right)&\xrightarrow{\sim}\prod_{i\in I}\operatorname{Hom}_{\mathcal{C}}(\cdot,Y_{i})\\\phi&\xmapsto{\quad\quad\quad\quad}(\phi\iota_{i})_{i\in I}&\phi&\xmapsto{\quad\quad\quad\quad}(p_{i}\phi)_{i\in I}\end{aligned}
$$

此处用到态射 $\iota_{j}:X_{j}\to\coprod_{i}X_{i}$ 和 $p_{j}:\prod_{i}Y_{i}\to Y_{j}$, 后者称为到 $Y_{j}$ 的投影.

有限个对象的余积或积习惯写作 $X_{1}\sqcup\cdots\sqcup X_{n}$ 或 $Y_{1}\times\cdots\times Y_{n}$. 这些符号兼容于 Set 与 Top 情形下的惯例 (积空间, 无交并).

2. 取空范畴 $I=\mathbf{0}$, 此时 (2.10) 表明 $\varinjlim$ 是始对象而 $\varprojlim$ 是终对象. 它们也可以分别被理解为空余积和空积.

3. 取 $I$ 为图表 $\bullet\Longrightarrow\bullet$ 给出的范畴 (两个对象, 两个非 id 的态射), 显然 $I^{\mathrm{op}}\simeq I$. 函子 $\alpha:I\to\mathcal{C}$ 或 $\beta:I^{\mathrm{op}}\to\mathcal{C}$ 可以理解为 $\mathcal{C}$ 中两个平行箭头 $X\xrightarrow[g]{f}Y$; 相应的极限记为 $\mathrm{coker}(f,g):=\varinjlim\alpha$ (称为余等化子), $\mathrm{ker}(f,g):=\varprojlim\beta$ (称为等化子或差核). 等化子 $\mathrm{ker}(f,g)$ 的泛性质表作

$$
\begin{array}{c}\operatorname{ker}(f,g)\longrightarrow X\xrightarrow[g]{\operatorname{!}}Y\end{array}\tag{2.12}
$$

意谓：两合成态射 $\ker(f,g)\to X\stackrel{f}{\to}Y$ 和 $\ker(f,g)\to X\stackrel{g}{\to}Y$ 相等，而且对任意 $\phi:L\to X$，若 $f\phi=g\phi$ 则存在唯一的态射 $L\dashrightarrow\ker(f,g)$ 使左三角交换。同理，余等化的泛性质表作

$$
\begin{array}{c}\overset{f}{X}\xrightarrow[g]{\uparrow}L\uparrow-\exists!Y\longrightarrow\operatorname{coker}(f,g),\end{array}\tag{2.13}
$$

意谓：$X\xrightarrow{f}Y\to\text{coker}(f,g)$ 等于 $X\xrightarrow{g}Y\to\text{coker}(f,g)$，而且对任意 $\psi:Y\to L$，若 $\psi f=\psi g$ 则存在唯一的 $\text{coker}(f,g)\dashrightarrow L$ 使右三角交换。
当 $\mathcal{C}=\text{Set}$ 时，$f,g:X\rightrightarrows Y$ 的等化子是子集 $\{x:f(x)=g(x)\}\hookrightarrow X$，余等化子是商集 $Y\twoheadrightarrow Y/\sim$，其中 $\sim$ 是由 $f(x)\sim g(x)$ 生成的等价关系；$\mathcal{C}=\text{Top}$ 的情况类似.
研究一般极限的性质前，先对以上特例搜集一些简单的性质.

*引理 2.7.11 (积和余积的结合约束) 设有小集合的无交并分解 $I=\bigsqcup_{j\in J}I_{j}$. 若范畴 $\mathcal{C}$*

<!-- page 70 -->

具有以 $J$ 和每个 $I_{j}$ 为指标的积, 则以 $I$ 为指标的积也存在. 而且有唯一的同构 $a$ 及交换图表如下

![](../images/6abdca2598efcd50f2ccb4c1.png)

同样断言对余积和态射 $\iota_{k}:X_{k}\to\coprod_{i\in I}X_{i}$ 等也成立.

以上结果称为“结合约束”而非结合律，因为它体现为一个唯一的同构而非等号。以下结果表明积和余积也具有某种“交换约束”。其证明皆可仿照引理 2.7.10 的论证，化归为熟知的集合情形。

引理 2.7.12 (积和余积的交换约束) 设 $\sigma:I\to I$ 为小集合的双射. 设范畴 $\mathcal{C}$ 具有以 $I$ 为指标的积, $\{X_{i}\}_{i\in I}$ 为一族对象, 则有唯一的同构 $c$ 及交换图表如下

![](../images/5fde76e2575553bbb12e835f.png)

同样断言对余积和态射 $\iota_{j}:X_{j}\to\coprod_{i\in I}X_{i}$ 等也成立.

引理 2.7.13 设 $f,g:X\to Y$. 若 $\ker(f,g)$ 存在则 $\ker(f,g)\to X$ 是单态射. 若 $\coker(f,g)$ 存在则 $Y\to\coker(f,g)$ 是满态射.

证明 若态射 $\mu,\nu:L\rightrightarrows\ker(f,g)$ 与 $\ker(f,g)\to X$ 的合成是同一个态射 $\phi:L\to X$，那么 $f\phi=g\phi$，则在交换图表 (2.12) 中可将dash取为 $\mu$ 或 $\nu$，从唯一性得知 $\mu=\nu$。故 $\ker(f,g)\to X$ 是单的。倒转箭头可证 $\operatorname{coker}(f,g)$ 的情形。□

# 2.8 完备性

极限能够统摄数学实践中许多重要的构造, 如拓扑学中的积空间, 商空间等. 在为数学问题制定范畴时, 我们自然也希望其中具有充分多的极限. 这就引向了以下概念.

定义2.8.1 对于范畴 $\mathcal{C}$，若对有所有小范畴 $I$，所有以 $I$ 为指标的 $\varprojlim$ 都存在，则称之为完备的；若所有以 $I$ 为指标的 $\varinjlim$ 都存在，则称之为余完备的.

举例明之，Set 既是完备也是余完备的，见例 2.7.5. 定义中如不要求 $\mathcal{C}$ 比 $I$ 来得 “大”，应用范围将大大地受限. 请看以下结果.

命题 2.8.2 (P. Freyd) 小范畴 $\mathcal{C}$ 完备当且仅当 $\mathcal{C}$ 来自一个预序集 $(P,\leq)$ (例 2.1.5), 其中每个子集都有上确界.

<!-- page 71 -->

证明 假设 $\mathcal{C}$ 完备. 假若存在相异的态射 $f,g:X\to Y$, 对于小集合 $I$ 可构造 $\prod_{i\in I}Y$, 故 $\mathrm{Hom}_{\mathcal{C}}(X,\prod_{i\in I}Y)\supset\{f,g\}^{I}$. 取 $|I|=|\mathrm{Mor}(\mathcal{C})|$ 并运用定理 1.4.3 便导出矛盾. 因此 $\mathcal{C}$ 是预序集. 另一方面, 从 (2.10) 不难看出一个预序集 $(P,\leq)$ 中的 $\varprojlim\beta$ 无非是子集 $\{\beta(i):i\in\mathrm{Ob}(I)\}$ 的上确界; 注意到上确界在同构意义下是唯一的. 证毕. $\square$

定理 2.8.3 设 $I$ 为小范畴, $\mathcal{C}$ 为范畴.

1. 若对所有子集 $J\subset\operatorname{Ob}(I)$ 和 $\mathcal{C}$ 中的对象族 $(X_{j})_{j\in J}$ 都存在 $\prod_{j\in J}X_{j}$, 而且对所有 $f,g:X\to Y$ 都存在 $\ker(f,g)$, 则 $\mathcal{C}$ 有所有以 $I$ 为指标的 $\varprojlim$.

2. 若对所有子集 $J\subset\text{Ob}(I)$ 和 $(X_{j})_{j\in J}$ 都存在 $\coprod_{j\in J}X_{j}$, 而且对所有 $f,g:X\to Y$ 都存在 $\text{coker}(f,g)$, 则 $\mathcal{C}$ 有所有以 $I$ 为指标的 $\varinjlim$.

证明 两断言显然对偶, 以 $\mathcal{C}^{\mathrm{op}}$ 代 $\mathcal{C}$ 可互相过渡. 故以下仅考虑 $\lim$ 情形.

考虑函子 $\beta:I^{\mathrm{op}}\to\mathcal{C}$. 对于 $I$ 中的态射 $\sigma:i\to j$, 请回忆早先定义的来源 $s(\sigma)=i$ 与目标 $t(\sigma)=j$. 构造积 $\prod_{i\in\mathrm{Ob}(I)}\beta(i)$ 与 $\prod_{\sigma\in\mathrm{Mor}(I)}\beta(s(\sigma))$. 对每个 $\sigma\in\mathrm{Mor}(I)$ 定义一对态射

![](../images/b33ac8254a4b6184e16f2cbd.png)

故从积的泛性质导出相应的态射 $\prod_{i\in\mathrm{Ob}(I)}\beta(i)\xrightarrow[g]{f}\prod_{\sigma\in\mathrm{Mor}(I)}\beta(s(\sigma))$ . 今断言下述资料构成了所欲的 $\varprojlim\beta$:

$$
\ker(f,g),\quad\left(q_{j}:\ker(f,g)\to\prod_{i\in\mathrm{Ob}(I)}\beta(i)\xrightarrow{p_{j}}\beta(j)\right)_{j\in\mathrm{Ob}(I)}.\tag{2.14}
$$

根据例 2.7.5 中的极限构造和命题 2.7.8 在 $\mathcal{C}^{\wedge}$ 中操作, 知函子 “$\varprojlim$” $\beta$ 等于

$$
\begin{aligned}\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}}(\cdot,\beta(i))&=\ker\left[\prod_{i}\operatorname{Hom}_{\mathcal{C}}(\cdot,\beta(i))\rightrightarrows\prod_{\sigma}\operatorname{Hom}_{\mathcal{C}}(\cdot,\beta(s(\sigma)))\right]\\&=\operatorname{Hom}_{\mathcal{C}}(\cdot,\ker(f,g)).\end{aligned}
$$

这就说明函子 “$\varprojlim$”β 可表，细观 $q_{j}$ 可知在上式左侧取投影 $\varprojlim_{i}\operatorname{Hom}(\cdot,\beta(i))\to\operatorname{Hom}(\cdot,\beta(j))$ 相当于在右侧取 $q_{j*}:\operatorname{Hom}(\cdot,\ker(f,g))\to\operatorname{Hom}(\cdot,\beta(j))$。应用命题 2.7.9 便得到断言 (2.14).

简洁起见，今后把以小集合 $I$（视为离散范畴）为指标的积称为小积，类似地定义小余积。以下结果是定理 2.8.3 的直接推论。

<!-- page 72 -->

推论 2.8.4 范畴 $\mathcal{C}$ 完备当且仅当它有所有等化子和小积, 余完备当且仅当它有所有等化子和小余积.

范畴 $\mathcal{C}$ 具有所有的有限 $\varprojlim$ 当且仅当它有终对象, 所有 $\ker(f,g)$ 和所有 $X\times Y$; 它具有所有的有限 $\varinjlim$ 当且仅当它有始对象, 所有 $\operatorname{coker}(f,g)$ 和所有 $X\sqcup Y$.

谨介绍两种最常见的极限构造: 纤维积及其对偶版本纤维余积. 以下假设所论极限存在.

定义 2.8.5 设 $I$ 为图表 $\bullet\leftarrow\bullet\to\bullet$ 给出的范畴 (略去恒等态射).

1. 函数 $\beta:I^{\mathrm{op}}\to\mathcal{C}$ 对应到 $\mathcal{C}$ 中箭头 $X\to Z\leftarrow Y$. 置 $X\underset{Z}{\times}Y:=\varprojlim\beta$, 称为 $X\to Z$ 和 $Y\to Z$ 的纤维积或拉回.

2. 函子 $\alpha:I\to\mathcal{C}$ 对应到 $\mathcal{C}$ 中箭头 $X\leftarrow Z\to Y$. 置 $X\underset{Z}{\sqcup}Y:=\xrightarrow{\lim}\alpha$, 称为 $X\leftarrow Z$ 和 $Y\leftarrow Z$ 的纤维余积或推出.

循 (2.10) 的惯例, 拉回和推出的泛性质图解为

![](../images/d54585bfbddb07be7ddc3b5e.png)

(2.15)

约定2.8.6 拉回和推出的交换图表经常出现，一般以符号□和⊕标记，如:

![](../images/d9fb4810965438706e75d476.png)

(2.16)

拉回图表也经常被称为 Cartesius 图表; Renatus Cartesius 是 René Descartes 的拉丁文名字.

例2.8.7 以下几个范畴都是完备且余完备的.

◇ Set: 参见例 2.7.5.

◇ Top: 参见例 2.7.7.

◇ Grp: 我们假设基本的群论知识并用推论 2.8.4 证明之. 令 $I$ 为小集合.

<!-- page 73 -->

- 一族群 $(G_{i})_{i\in I}$ 的积是群的直积 $\prod_{i\in I}G_{i}$ (定义 4.3.1), 连同其投影同态 $p_{j}:\prod_{i}G_{i}\to G_{j}(j\in I)$;

- 一族群 $(G_{i})_{i\in I}$ 的余积是群的自由积 $\circledast_{i\in I}G_{i}$ (定义 4.8.9), 连同包含同态 $\iota_{j}:G_{j}\to\circledast_{i\in I}G_{i}$;

- 对于群同态 $f,g:G\to H$, 定义 $\ker(f,g):=\{x\in G:f(x)=g(x)\}\hookrightarrow G$ 与 $H\twoheadrightarrow\operatorname{coker}(f,g):=H/N$, 其中 $N$ 是由子集

$$
\{f(x)h(y):x,y\in G,xy=1\}
$$

生成的正规子群.

◇ 范畴 Ab: 依旧用推论 2.8.4 证之.

- 积的定义与 Grp 情形相同，即直积;

- 一族交换群 $(G_{i})_{i\in I}$ 的余积是交换群的直和 $\bigoplus_{i\in I}G_{i}$ (命题 4.8.11), 连同包含态射 $\iota_{j}:G_{j}\to\bigoplus_{i\in I}G_{i}$;

- 对于交换群同态 $f,g:G\to H$, 定义 $\ker(f,g):=\ker(f-g)\hookrightarrow G$ 与 $H\twoheadrightarrow\operatorname{coker}(f,g):=H/(f-g)(G)$. 这解释了“差核”一词的来历.

以上范畴都不是小范畴，所以这不违反命题2.8.2.

我们转向极限与函子的关系. 令 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 为函子, 并令 $I$ 为小范畴. 根据命题 2.7.9, 以 $I$ 为指标的极限其存在性归结于函子 “$\varinjlim$” $\alpha\in\operatorname{Ob}(\mathcal{C}_{i}^{\vee})$ 或 “$\varprojlim$” $\beta\in\operatorname{Ob}(\mathcal{C}_{i}^{\wedge})$ 的可表性, 这里 $I\xrightarrow{\alpha}\mathcal{C}_{i}\xleftarrow{\beta}I^{\mathrm{op}}(i=1,2)$ . 今将研究 $\mathcal{C}_{1}$ 中的极限在 $F$ 下的像.

先考虑 $\alpha:I\to\mathcal{C}_{1}$. 假设 $\varinjlim\alpha$ 在 $\mathcal{C}_{1}$ 中存在; 以下将省略符号 $k_{\mathcal{C}_2}$. 命题 2.7.8 蕴涵 “$\varinjlim$”$F\alpha$ 在 $\mathcal{C}_{2}^{\vee}$ 中是 $F\alpha$ 的 $\varinjlim$; 按照泛性质 (2.10) 得出由

![](../images/5ac20015fed5ff666cd9c57c.png)

刻画的态射 “$\varinjlim$” $F\alpha\to F\varinjlim\alpha$. 同理, 设 $\varprojlim\beta$ 在 $\mathcal{C}_{1}$ 中存在, 将上图箭头倒转可得 $\mathcal{C}_{2}^{\wedge}$ 中的态射 $F\varprojlim\beta\to“\varprojlim$”$F\beta$.

定义 2.8.8 设 $F$ 和 $\alpha,\beta$ 如上，并假设 $\alpha,\beta$ 的极限都存在.

◇ 称 $F$ 保 $\varinjlim\alpha$, 如果 “$\varinjlim$”$(F\alpha)\to F(\varinjlim\alpha)$;

◇ 称 $F$ 保 $\varprojlim\beta$, 如果 $F(\varprojlim\beta)\to\varprojlim\varprojlim(F\beta)$.

<!-- page 74 -->

由命题 2.7.9 可知对于保 $\underrightarrow{\lim}\alpha$ (相应地, $\underleftarrow{\lim}\beta$) 的函子 $F$, 极限 $\underrightarrow{\lim}(F\alpha)$ (相应地, $\underleftarrow{\lim}\beta$) 在 $\mathcal{C}_{2}$ 中存在.

注记 2.8.9 根据定理 2.8.3, 特别是 (2.14), 要验证 $F$ 是否保以所有 $I$ 为指标的 $\varprojlim$, 仅需检验它是否保积和等化子即可. 同样地, 对于以 $I$ 为指标的 $\varinjlim$ 仅需在余积和余等化子上检验.

例 2.8.10 忘却函子 $\mathrm{Top}\to\mathrm{Set}$ 保所有小极限: 参看例 2.7.7. 相对地, $\mathrm{Ab}\to\mathrm{Grp}$ 保小 $\varprojlim$ 但不保小 $\varinjlim$: 举例明之, $\mathrm{Ab}$ 中的余积是交换群的直积, 而在 $\mathrm{Grp}$ 中是自由积, 两者判若云泥.

命题 2.8.11 设 $I$ 为小范畴, $X\in\mathrm{Ob}(\mathcal{C})$.

◇ 函子 $\mathrm{Hom}_{\mathcal{C}}(X,\cdot):\mathcal{C}\to\mathsf{Set}$ 保以 $I$ 为指标的 $\varprojlim$ (假设存在);

◇ 函子 $\mathrm{Hom}_{\mathcal{C}}(\cdot,X):\mathcal{C}^{\mathrm{op}}\to\mathsf{Set}$ 保以 $I$ 为指标的 $\varprojlim$ (假设存在).

证明 这是命题 2.7.8, 2.7.9 的改写; 须留意到 $\mathcal{C}^{\mathrm{op}}$ 中的 $\varprojlim$ 无非是 $\mathcal{C}$ 中的 $\varinjlim$.

验证函子保极限的一种有力技术是 §2.6 介绍的伴随函子.

定理 2.8.12 考虑伴随对 $(F,G,\varphi)$, 其中 $\mathcal{C}_{1}\xleftrightarrow[G]{F}\mathcal{C}_{2}$. 则 $\left\{\begin{array}{l}F\text{ 保 }\xrightarrow{\lim}\\G\text{ 保 }\xleftarrow{\lim}\end{array}\right.$; 这里假设所论的极限存在, 并且是小极限.

证明 根据注记 2.7.3 的对偶性, 证第二条即足. 考虑函子 $\beta:I^{op}\to\mathcal{C}_{2}$ 并假设 $\varprojlim\beta$ 存在. 根据命题 2.7.8, 2.7.9 及伴随同构 $\varphi$ 的函子性, 有 $\mathcal{C}_{1}^{\wedge}$ 中的同构

$$
\begin{aligned}\operatorname{Hom}_{\mathcal{C}_1}\left(\cdot,G(\varprojlim\beta)\right)&\rightsquigarrow\operatorname{Hom}_{\mathcal{C}_2}\left(F(\cdot),\varprojlim\beta\right)\\&=\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}_2}(F(\cdot),\beta(i))\\&\rightsquigarrow\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}_1}(\cdot,G\beta(i))=\text{``}\varprojlim\text{''}G\beta.\end{aligned}
$$

这是否完成了证明呢？严格说还差一步，因为尚须验证此同构符合定义 2.8.8 的构造。虽说这类验证几无悬念，基于教学考量，以下仍证明如仪。

<!-- page 75 -->

对任意 $j\in\mathrm{Ob}(i)$ 记投影态射为 $p_{j}:\varprojlim\beta\to\beta(j)$. 有交换图表如下

$$
\begin{array}{ccc}\operatorname{Hom}_{\mathcal{C}_1}\left(\cdot,G(\varprojlim\beta)\right)&\xrightarrow{(Gp_{j})_{*}}&\operatorname{Hom}_{\mathcal{C}_1}(\cdot,G\beta(j))\\\downarrow&&\downarrow^{\varphi}\\\operatorname{Hom}_{\mathcal{C}_2}\left(F(\cdot),\varprojlim\beta\right)&\xrightarrow{p_{j*}}&\operatorname{Hom}_{\mathcal{C}_1}(F(\cdot),\beta(j))\\\left|\vphantom{\lim}\right.&\left|\vphantom{\lim}\right|&\\\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}_2}(F(\cdot),\beta(i))&\twoheadrightarrow&\operatorname{Hom}_{\mathcal{C}_1}(F(\cdot),\beta(j))\\\downarrow&&\downarrow^{\varphi^{-1}}\\\varprojlim_{i}\operatorname{Hom}_{\mathcal{C}_1}(\cdot,G\beta(i))&\longrightarrow&\operatorname{Hom}_{\mathcal{C}_1}(\cdot,G\beta(j))\end{array}
$$

其中 (a) 第一和第三个方块因 $\varphi$ 的函子性而交换, (b) 右列合成是 id, (c) 左列的合成是前一步得到的同构. 这就表明同构 $G\varprojlim\beta\to\varprojlimG\beta$ 和定义 2.8.8 中的 $G\varprojlim\beta\to\varprojlim G\beta$ 由同一族交换图表所刻画, 至此证毕. $\square$

回顾例 2.8.10. 可以说函子 $\mathrm{Top}\to\mathrm{Set}$ 之所以保小极限，是因为它兼有左，右伴随（例 2.6.7）。而根据例 2.6.8 和引理 4.7.3，忘却函子 $U:\mathrm{Ab}\to\mathrm{Grp}$ 有左伴随 $G\mapsto G/G_{\mathrm{der}}$，故保小 $\varprojlim$；从它不保余积又能反推 $U$ 无右伴随。

# 习题

1. 设 $A\overset{f}{\to}B\overset{g}{\to}C\overset{h}{\to}D$ 是任意范畴中的态射. 证明若 $A\overset{gf}{\to}C$ 和 $B\overset{hg}{\to}D$ 皆为同构. 则 $f,g,h$ 全是同构.

2. 对范畴 $\mathcal{C}$, $\mathcal{C}'$ 定义其并 $\mathcal{C}\star\mathcal{C}'$ 如下:

$$
\text{Ob}(\mathcal{C}\star\mathcal{C}'):=\text{Ob}(\mathcal{C})\sqcup\text{Ob}(\mathcal{C}'),
$$

$$
\mathrm{Hom}_{\mathcal{C}\star\mathcal{C}'}(X,Y):=\begin{cases}\mathrm{Hom}_{\mathcal{C}}(X,Y),&X,Y\in\mathrm{Ob}(\mathcal{C})\\\mathrm{Hom}_{\mathcal{C}'}(X,Y),&X,Y\in\mathrm{Ob}(\mathcal{C}'),\\\text{独点集}\ {*\},&X\in\mathrm{Ob}(\mathcal{C}),Y\in\mathrm{Ob}(\mathcal{C}'),\\\varnothing,&X\in\mathrm{Ob}(\mathcal{C}'),Y\in\mathrm{Ob}(\mathcal{C}).\end{cases}
$$

为 $\mathcal{C}\star\mathcal{C}'$ 中的态射合理地定义合成和单位元, 并验证 $\mathcal{C}\star\mathcal{C}'$ 确实构成范畴; 它包含 $\mathcal{C}$ 和 $\mathcal{C}'$ 作为全子范畴. 对于有限序数范畴, 证明 $\mathbf{n}\star\mathbf{m}$ 同构于 $\mathbf{n}+\mathbf{m}$.

3. 选定 Grothendieck 宇宙, 证明其中全体有限全序集及其间的保序映射构成一个范畴 $\mathrm{Ord}_{f}$. 证明有限序数 $\mathbf{0},\mathbf{1},\ldots$ 构成此范畴的骨架.

4. 设 $\mathcal{C}$ 为范畴, 并对每个 $X,Y\in\mathrm{Ob}(\mathcal{C})$ 在 $\mathrm{Hom}_{\mathcal{C}}(X,Y)$ 上给定二元关系 $\mathcal{R}$. 构造相应的商范畴 $\mathcal{C}/\mathcal{R}$ 连同函子 $Q:\mathcal{C}\to\mathcal{C}/\mathcal{R}$ 使得

<!-- page 76 -->

◇ 对任意 $\mathcal{C}$ 中态射 $f,g$ 有 $f\mathcal{R}g\implies Q(f)=Q(g),$

◇ 函子 $Q$ 在对象集上是双射,

◇ 对任何函子 $S:\mathcal{C}\to\mathcal{C}'$ 满足 $f\mathcal{R}g\Longrightarrow S(f)=S(g)$ 者, 存在唯一的函子 $\bar{S}:\mathcal{C}/\mathcal{R}\to\mathcal{C}'$ 使得 $S=\bar{S}Q$.

说明 $Q:\mathcal{C}\to\mathcal{C}/\mathcal{R}$ 的唯一性.

5. 设 $F:\mathcal{C}_{1}\to\mathcal{C}_{2}$ 和 $G:\mathcal{C}_{2}\to\mathcal{C}_{3}$ 为范畴等价 (即: 具有逆拟函子), 证明 $GF:\mathcal{C}_{1}\to\mathcal{C}_{3}$ 也是等价, 其拟逆可以取为 $F$ 和 $G$ 的拟逆之合成.

6. 详述例 2.6.8 中各个伴随对的余单位.

7. 记 Ring 为以环为对象, 环同态为态射的范畴, 注意到这里的环皆含乘法幺元, 同态按定义须保幺元. 如果不假设环含幺, 所得范畴记为 Rng (这可能是本书中唯一一次考虑这类环). 证明显然的函子 $Ring\to Rng$ 具有左伴随.

8. 设 $(F,G,\varphi)$ 是伴随对, 则 (i) $\eta:\mathrm{id}_{\mathcal{C}_1}\to GF$ 为同构当且仅当 $F$ 是全忠实函子; (ii) $\varepsilon:FG\to\mathrm{id}_{\mathcal{C}_2}$ 为同构当且仅当 $G$ 是全忠实函子. $\boxed{\text{提示}}$ 基于对偶性 (以 $\mathcal{C}_{i}^{\mathrm{op}}$ 代 $\mathcal{C}_{i}$ ), 仅需证 (i). 先证明对所有 $\mathcal{C}_{1}$ 中的态射 $f:X\to Y$ 都有 $\varphi(Ff)=\eta_{Y}f:X\to GFY$: 这是缘于 $\varphi$ 的自然性导致图表

![](../images/6bee90a0af3f927e1ecffd17.png)

交换. 米田引理 (定理 2.5.1) 表明 $\eta_{Y}:Y\to GFY$ 当且仅当 $f\mapsto\eta_{Y}f$ 给出双射 $\operatorname{Hom}(X,Y)\to\operatorname{Hom}(X,GFY)$，其中 $X$ 取遍 $\mathcal{C}_{1}$ 的对象；既然 $\varphi$ 是同构，这又相当于 $f\mapsto Ff$ 是双射，亦即 $F$ 是全忠实的.

9. 假设 $\mathcal{C}$ 既是完备也是余完备的. 对于小范畴 $I$, 证明对角函子 $\Delta:\mathcal{C}\to\mathcal{C}^{I}$ (定义 2.7.1) 有左, 右伴随函子, 阐释它们与 $\mathcal{C}$ 中的 $\varinjlim$ 与 $\varprojlim$ 的关系, 相应的单位和余单位作何解释?

10. 设域 $\mathbb{k}$ 为域, 证明在 $\mathbb{k}$-向量空间范畴 $\mathrm{Vect}_{f}(\mathbb{k})$ 里, 每个对象都同构于一些有限维子空间的 $\varinjlim$. 将此想法移植到交换群范畴 $\mathrm{Ab}$ (考虑有限生成交换群的 $\varinjlim$).

11. 设 $\mathcal{C}$ 是 $\mathcal{C}'$ 的全子范畴, 包含函子记为 $J:\mathcal{C}\to\mathcal{C}'$. 说明对任意两个函子 $F,G:\mathcal{C}_{0}\rightrightarrows\mathcal{C}$, 与 $J$ 的横合成诱导双射

$$
\text{Hom}_{\text{Fct}(\mathcal{C}_0,\mathcal{C}')(JF,JG)}(JF,JG)=\text{Hom}_{\text{Fct}(\mathcal{C}_0,\mathcal{C})}(F,G).
$$

12. 在带基点的集合范畴 Set. 中描述积和余积, 证明它是完备且余完备的. 推广到 Top. 的情形.

13. 考虑忘却函子 $\mathrm{Set}_{\bullet}\to\mathrm{Set}$, 找出 $U$ 的左伴随, 并证明 $U$ 无右伴随.
