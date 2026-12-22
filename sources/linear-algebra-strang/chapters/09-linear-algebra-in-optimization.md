<!-- 来源: linear-algebra-strang.pdf | PDF 页: 346-380 | 第 9 章 优化中的线性代数（印刷页 335–369） | engine: OXR API -->

<!-- page 346 -->

# Chapter 9

# Linear Algebra in Optimization

9.1 Minimizing a Multivariable Function

9.2 Backpropagation and Stochastic Gradient Descent

9.3 Constraints, Lagrange Multipliers, Minimum Norms

9.4 Linear Programming, Game Theory, and Duality

This chapter combines calculus with linear algebra. The overall problem is to minimize a function $F(x)$ that depends on many variables $x=(x_{1},x_{2},\ldots,x_{n})$. Suppose we know the first derivatives of $F$—those are partial derivatives and they go into the gradient vector $\nabla F=(\partial F/\partial x_{1},\ldots,\partial F/\partial x_{n})$. Then at a “smooth” minimum point $x^{*}$ of $F(x)$, calculus tells us that $\nabla F(x^{*})=0$. That is a fundamental problem: To solve $n$ equations $\nabla F(x)=0$ with $n$ unknowns $x_{1}$ to $x_{n}$.

An important model problem has a quadratic function $Q(\boldsymbol{x})=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}-\boldsymbol{b}^{\mathrm{T}}\boldsymbol{x}$. In this case the gradient vector is $\nabla Q(\boldsymbol{x})=S\boldsymbol{x}-\boldsymbol{b}$. So $\nabla Q=0$ is a set of $n$ linear equations $S\boldsymbol{x}=\boldsymbol{b}$. When $S$ is a symmetric positive definite (constant) matrix, the solution $\boldsymbol{x}^{*}$ will be the minimum point for $Q(\boldsymbol{x})$.

When $F$ is not quadratic, its gradient $\nabla F$ is not linear and its second derivative matrix $S(x)$ is not constant. But if $S(x)$ is everywhere positive definite, then $F$ is a convex function. Its graph is still (roughly) a bowl. Section 9.1 follows $-\nabla F$ down towards $x^{*}$. And Section 9.2 shows how to compute that gradient $\nabla F$ by “backpropagation”.

There is another serious possibility to deal with in 9.3 and 9.4. There can be restrictions (constraints) on the allowed solutions $x$. A model problem could minimize a quadratic $Q(x)$ or a linear cost $c^{\mathrm{T}}x$ with the constraints $Ax=b$ and $x\geq0$ (meaning that every $x_{i}\geq0$). Now the graph of $Q(x)$ (the bowl) is chopped off by $m$ vertical planes $x_{i}=0$. The key problem is to know if $x_{i}>0$ or $x_{i}=0$ at the minimum.

The way to deal with a constraint like $x_{1}\geq0$ is to introduce a Lagrange multiplier $\lambda_{1}$. Before that, Sections 9.1-2 explain gradient descent and stochastic gradient descent. Those are the workhorses of deep learning in Chapter 10, with many variables in $x$.

<!-- page 347 -->

# 9.1 Minimizing a Multivariable Function

Suppose $\boldsymbol{F}(x_{1},\ldots,x_{n})$ is a function of $n$ variables. We need basic information about the first and second derivatives of $\boldsymbol{F}$. Those are “partial derivatives” when $n>1$.

The important facts are in equations (1) and (2). I don't believe you need a whole course (too much about integrals) to use these facts in minimizing the function $F(x)$.

One function $F$ One variable $x$ $F(x+\Delta x)\approx F(x)+\Delta x\frac{dF}{dx}(x)+\frac{1}{2}(\Delta x)^{2}\frac{d^{2}F}{dx^{2}}(x)$ (1)

(1)

This is the beginning of a Taylor series—and we don’t often go beyond that second order term. The first terms $F(x)+(\Delta x)(dF/dx)$ give a first order approximation to $F(x+\Delta x)$, using information at x. Then $1/2(\Delta x)^{2}F''$ makes it a second order approximation.

The $\Delta x$ term gives a point on the tangent line—tangent to the graph of $F(x)$. The $(\Delta x)^{2}$ term moves from the tangent line to the “tangent parabola”. The function $F$ will be convex—its slope increases and its graph bends upward, as in $y=x^{2}$—when the second derivative is positive: $d^{2}F/dx^{2}>0$. Equation (2) lifts (1) into $n$ dimensions.

One function $F$ Variables $x_{1}$ to $x_{n}$ $F(x+\Delta x)\approx F(x)+(\Delta x)^{\mathrm{T}}\nabla F+\frac{1}{2}(\Delta x)^{\mathrm{T}}S(\Delta x)$

This is the important formula! The vector $\nabla F$ is the gradient of $F$—the column vector of $n$ partial derivatives $\partial F/\partial x_{1}$ to $\partial F/\partial x_{n}$. $S$ is the symmetric matrix (Hessian matrix) of second derivatives $S_{ij}=\partial^{2}F/\partial x_{i}\partial x_{j}=\partial^{2}F/\partial x_{j}\partial x_{i}$.

The graph of $y=F(x_{1},\ldots,x_{n})$ is now a surface in $(n+1)$-dimensional space. The tangent line becomes a tangent plane at $x$. When the second derivative matrix $S$ is positive definite, $F$ is a strictly convex function: it stays above its tangents. A convex function $F$ has a minimum at $x^{*}$ if $\nabla F(x^{*})=0$: $n$ equations for $x^{*}$.

This third formula from calculus goes directly to our vector equation $\nabla F(x)=0$. Starting from a point $x$, we want to take a step $\Delta x$ that brings us close to the solution.

$$
\nabla F(x+\Delta x)\approx\nabla F(x)+S(x)\Delta x=0\text{ leads to }\Delta x=-S^{-1}(x)\nabla F(x)\tag{3}
$$

That formula for $\Delta\boldsymbol{x}$ tells us one step in Newton's Method. We are at a point $\boldsymbol{x}_{k}$ and we move to $\boldsymbol{x}_{k+1}=\boldsymbol{x}_{k}+\Delta\boldsymbol{x}$. The points $x_{0},x_{1},x_{2},\ldots$ often converge quickly to the minimum point $\boldsymbol{x}^{*}$ where $\nabla F(\boldsymbol{x}^{*})=0$. But the cost of fast convergence can be very high, to compute at each step all the second derivatives $\partial^{2}F/\partial x_{i}\partial x_{j}$ in the matrix $S(\boldsymbol{x})$.

Example 1 Our model function $F(\boldsymbol{x})=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}\boldsymbol{S}\boldsymbol{x}-\boldsymbol{x}^{\mathrm{T}}\boldsymbol{b}$ has $\boldsymbol{\nabla}F=\boldsymbol{S}\boldsymbol{x}-\boldsymbol{b}$. Newton's method using equation (3) solves $\boldsymbol{\nabla}F(\boldsymbol{x}^{*})=\boldsymbol{S}\boldsymbol{x}^{*}-\boldsymbol{b}=\boldsymbol{0}$ in one step !

$$
x_{1}-x_{0}=\Delta x=-S^{-1}\nabla F(x_{0})=-S^{-1}(Sx_{0}-b)=-x_{0}+S^{-1}b
$$

Cancel $-\boldsymbol{x}_{0}$ to see the point $\boldsymbol{x}_{1}$ where $\nabla F=0$: it is $\boldsymbol{x}_{1}=\boldsymbol{S}^{-1}\boldsymbol{b}=\boldsymbol{x}^{*}$.

<!-- page 348 -->

Example 2 Apply Newton's method to solve $\nabla F=x^{2}-4=0$. The derivative is $S(x)=2x$. Step $k$ is $\Delta x=-(1/S(x_{k}))\nabla F(x_{k})$:

$$
x_{k+1}-x_{k}=(-1/2x_{k})(x_{k}^{2}-4)\quad\text{or}\quad\boldsymbol{x_{k+1}}=\frac{1}{2}\left(\boldsymbol{x_{k}}+\frac{4}{\boldsymbol{x_{k}}}\right).\tag{4}
$$

The square root is $x^{*}=\sqrt{4}=2=\frac{1}{2}(2+\frac{4}{2})$. The key point is fast convergence to $x^{*}$.
Start from $x_{0}=4$:

$$
\boldsymbol{x_{1}}=\frac{1}{2}\left(x_{0}+\frac{4}{x_{0}}\right)=\frac{1}{2}\left(4+\frac{4}{4}\right)=\boldsymbol{2.5}
$$

$$
x_{2}=\frac{1}{2}\left(x_{1}+\frac{4}{x_{1}}\right)=\frac{1}{2}\left(2.5+\frac{4}{2.5}\right)=\frac{1}{2}(2.5+1.6)=2.05
$$

If you take 2 more steps, you see how quickly the error (the distance from $\sqrt{4}=2$) goes to zero. The count of zeros after the decimal point in $x_{k}-2$ doubles at every step.

$$
x_{0}=4\quad x_{1}=2.5\quad x_{2}=2.05\quad x_{3}=2.0006\quad x_{4}=2.000000009
$$

The wrong decimal is twice as far out at each step. The error $x_{k}-2$ is squared:

$$
\boxed{x_{k+1}-2=\frac{1}{2}\left(x_{k}+\frac{4}{x_{k}}\right)-2=\frac{1}{2x_{k}}(x_{k}-2)^{2}}\quad\boxed{||x_{k+1}-x^{*}||\approx\frac{1}{4}||x_{k}-x^{*}||^{2}}
$$

Squaring the error explains the speed of Newton's method—provided $x_{k}$ is close to $x^{*}$.

Summary Newton's method is fast near the true solution $x^{*}$, because it uses the second derivatives of $F(x)$. But those can be too expensive to compute—especially in high dimensions. Often neural networks are simply too large to use all the second derivatives of $F(x)$. Gradient descent is the algorithm of choice for deep learning.

# Gradient Descent = Steepest Descent

This section is about a fundamental problem: Minimize a function $F(\boldsymbol{x}_{1},\ldots,\boldsymbol{x}_{n})$. Calculus teaches us that all the first derivatives $\partial F/\partial x_{i}$ are zero at the minimum (when $F$ is smooth). If we have $n=20$ unknowns (a small number in deep learning), then minimizing one function $F$ produces 20 equations $\partial F/\partial x_{i}=0$. “Gradient descent” uses the derivatives $\partial F/\partial x_{i}$ to find a direction that reduces $F(\boldsymbol{x})$. The steepest direction, in which $F(\boldsymbol{x})$ decreases fastest at $\boldsymbol{x}_{k}$, is given by the negative gradient $-\nabla F(\boldsymbol{x}_{k})$:

# Steepest Direction

$$
\text{Gradient descent}\qquad x_{k+1}=x_{k}-s_{k}\nabla F(x_{k})\qquad(5)
$$ is a vector equation for each step $k=1,2,3,\ldots$ and $s_{k}$ is the stepsize or the learning rate. We hope to move toward the point $\boldsymbol{x}^{*}$ where the graph of $F(\boldsymbol{x})$ hits bottom.

<!-- page 349 -->

We are willing to assume for now that 20 first derivatives exist and can be computed. We are not willing to assume that those 20 functions also have 20 convenient derivatives $\partial/\partial x_{j}(\partial\boldsymbol{F}/\partial x_{i})$. Those are the 210 second derivatives of $\boldsymbol{F}$—which go into a 20 by 20 symmetric matrix $\boldsymbol{S}$. (Symmetry reduces $n^{2}=400$ to $\frac{1}{2}(n^{2}+n)=210$ derivatives.) The second derivatives would be very useful extra information, but in many problems we have to go without.

You should know that 20 first derivatives and 210 second derivatives don’t multiply the computing cost by 20 and 210. The neat idea of automatic differentiation—rediscovered and extended as backpropagation in machine learning—makes the cost much smaller.

Return for a moment to equation (5). The step $-s_{k}\nabla f(\boldsymbol{x}_{k})$ includes a minus sign (to descend) and a factor $s_{k}$ (to control the the stepsize) and the downhill vector $\nabla F$ (containing the first derivatives of $F$ computed at the current point $\boldsymbol{x}_{k}$). A lot of thought and computational experience have gone into the choice of stepsize and search direction.

# The Derivative of $f(x):n=1$

The derivative of $f(x)$ involves a limit—this is the key difference between calculus and algebra. We are comparing the values of $f$ at two nearby points $x$ and $x+\Delta x$, as $\Delta x$ approaches zero. More accurately, we are watching the slope $\Delta f/\Delta x$ between two points on the graph of $f(x)$:

$$
\text{Derivative of }f\text{ at }x\qquad\frac{df}{dx}=\text{limit of }\frac{\Delta f}{\Delta x}=\text{limit of }\left[\frac{f(x+\Delta x)-f(x)}{\Delta x}\right].\tag{6}
$$

This is a forward difference when $\Delta x>0$. It is a backward difference when $\Delta x<0$. When we have the same limit from both sides, that number is the slope of the graph at $x$.

The ramp function $\text{ReLU}(x)=f(x)=\max(0,x)$ is heavily involved in deep learning. ReLU has unequal slopes 1 to the right and 0 to the left of $x=0$. So the derivative of ReLU does not exist at that corner point in the graph.

For the smooth function $f(x)=x^{2}$, the ratio $\Delta f/\Delta x$ will safely approach the derivative $df/dx$ from both sides. But the approach could be slow (just first order). Look again at the point $x=0$, where the true derivative $df/dx=2x$ is now zero:

$$
The ratio $\frac{\Delta f}{\Delta x}$ at $x=0$ is $\frac{f(\Delta x)-f(0)}{\Delta x}=\frac{(\Delta x)^{2}-0}{\Delta x}=\Delta x$ Then limit $=\frac{df}{dx}=0$.
$$

As explained in Section 2.5, we get a better ratio (closer to the limiting slope $df/dx$) by averaging the forward difference (where $\Delta x>0$) with the backward difference (where $\Delta x<0$). Their average is a more accurate centered difference.

$$
\text{Centered at }x\frac{1}{2}\left[\frac{f(x+\Delta x)-f(x)}{\Delta x}+\frac{f(x-\Delta x)-f(x)}{-\Delta x}\right]=\frac{f(x+\Delta x)-f(x-\Delta x)}{2\Delta x}\tag{7}
$$

For the example $f(x)=x^{2}$ this centering will produce the exact derivative $df/dx=2x$. In the picture we are averaging plus and minus slopes to get the correct slope 0 at $x=0$.

<!-- page 350 -->

For all smooth functions, the centered differences reduce the error to size $(\Delta x)^{2}$. This is a big improvement over the error of size $\Delta x$ for uncentered differences $f(x+\Delta x)-f(x)$.

![](../images/a9bd2699eb8ad1fa4a059bd7.png)

$$
$\underline{f(x)=0}\qquad\underline{f(x)=x}$ slope 0 slope 1
$$

*Figure 9.1: ReLU function = Ramp from deep learning. Centered slope of $f=x^{2}$ is exact.*

Most finite difference approximations are centered for extra accuracy. But we are still dividing by a small number $2\Delta x$. And for a multivariable function $F(x_{1},x_{2},\ldots,x_{n})$ we will need ratios $\Delta F/\Delta x_{i}$ in $n$ different directions—possibly for large $n$. Those ratios approximate the $n$ partial derivatives that go into the gradient vector grad $F=\nabla F$.

The gradient of $F(x_{1},\ldots,x_{n})$ is the column vector $\nabla F=\left(\frac{\partial F}{\partial x_{1}},\ldots,\frac{\partial F}{\partial x_{n}}\right)$.

Its components are the $n$ partial derivatives of $F$. $\nabla F$ points in the steepest direction. Examples 3-5 will show the value of vector notation ($\nabla F$ is always a column vector).

Example 3 For a constant column vector $a$, $F(x)=a^{\mathrm{T}}x$ has gradient $\nabla F=a$. The partial derivatives of $F=a_{1}x_{1}+\cdots+a_{n}x_{n}$ are the numbers $\partial F/\partial x_{k}=a_{k}$.

Example 4 For a symmetric matrix $S$, the gradient of $F=\frac{1}{2}x^{T}Sx$ is $\nabla F=Sx$. To see this for $n=2$, write out the function $F(x_{1},x_{2})$. The matrix $S$ is 2 by 2:

$$
\boldsymbol{F}=\frac{[x_{1}\quad x_{2}]}{2}\begin{bmatrix}a&b\\b&c\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\end{bmatrix}=\frac{1}{2}ax_{1}^{2}+\frac{1}{2}cx_{2}^{2}+\bx_{1}x_{2}\quad\begin{bmatrix}\partial f/\partial x_{1}\\\partial f/\partial x_{2}\end{bmatrix}=\begin{bmatrix}ax_{1}+bx_{2}\\bx_{1}+cx_{2}\end{bmatrix}=\boldsymbol{S}\begin{bmatrix}\boldsymbol{x_{1}}\\\boldsymbol{x_{2}}\end{bmatrix}.
$$

Example 5 For a positive definite symmetric matrix $S$, the minimum of a quadratic $F(x)=\frac{1}{2}x^{T}Sx-a^{T}x$ is the negative number $F_{\min}=-\frac{1}{2}a^{T}S^{-1}a$. This is an important example! The gradient is $\nabla F=Sx-a$. The minimum occurs at $x^{*}=S^{-1}a$ where first derivatives of $F$ are zero:

$$
\nabla F=\left[\begin{array}{c}\partial F/\partial x_{1}\\:\quad\partial F/\partial x_{n}\end{array}\right]=Sx-a=0\text{ at }x^{*}=S^{-1}a=\arg\min F.\tag{8}
$$

As always, that notation $\arg\min F$ stands for the point $x^{*}$ where the minimum of $F(x)$ is reached. Often we are more interested in this minimizing point $x^{*}$ than in the actual minimum value $F_{\min}=F(x^{*})$ at that point.

<!-- page 351 -->

$F_{\min}$ is $\frac{1}{2}(S^{-1}a)^{\mathrm{T}}S(S^{-1}a)-a^{\mathrm{T}}(S^{-1}a)=\frac{1}{2}a^{\mathrm{T}}S^{-1}a-a^{\mathrm{T}}S^{-1}a=-\frac{1}{2}a^{\mathrm{T}}S^{-1}a$.

The graph of $F$ is a bowl passing through zero at $x=0$ and dipping to $F_{\min}$ at $x^{*}$.
Example 6 The determinant $F(x)=\det X$ is a function of all $n^{2}$ variables $x_{ij}$. In the formula for $\det X$, each $x_{ij}$ along a row is multiplied by its “cofactor” $C_{ij}$. This cofactor in Chapter 5 is a determinant of size $n-1$, using all the entries in $X$ except row $i$ and column $j$—and $C_{ij}$ also includes the plus or minus sign $(-1)^{i+j}$:

Partial derivatives $\nabla F=\frac{\partial(\det X)}{\partial x_{ij}}=C_{ij}$ in the matrix $C$ of cofactors of $X$.

Example 7 The logarithm of the determinant is a most remarkable function :

$L(X)=\log(\det X)$ has partial derivatives $\frac{\partial L}{\partial x_{ij}}=\frac{C_{ij}}{\det X}=j,i$ entry of $X^{-1}$.

The chain rule for $L=\log F$ is $(\partial L/\partial F)(\partial F/\partial x_{ij})=(1/F)(\partial F/\partial x_{ij})=(1/\det X)C_{ij}$. Then this ratio of cofactor $C_{ij}$ to $\det X$ gives the $j,i$ entry of the inverse matrix $X^{-1}$.
It is neat that $X^{-1}$ contains the $n^{2}$ first derivatives of $L=\log\det X$. The second derivatives of $L$ are remarkable too. We have $n^{2}$ variables $x_{ij}$ and $n^{2}$ first derivatives in $\nabla L=(X^{-1})^{T}$. This means $n^{4}$ second derivatives ! What is amazing is that the matrix of second derivatives is negative definite when $X=S$ is symmetric positive definite. So we reverse the sign of $L$: positive definite second derivatives $\Rightarrow$ convex function.

$-\log(\det S)$ is a convex function of the entries of the positive definite matrix $S$.

# The Geometry of the Gradient Vector $\nabla F$

Start with a function $F(x,y)$ of $n=2$ variables. Its gradient is $\nabla F=(\partial F/\partial x,\partial F/\partial y)$. This vector changes length as we move the point $x,y$ where the derivatives are computed:

$$
\nabla F=\left(\frac{\partial F}{\partial x},\frac{\partial F}{\partial y}\right)\quad\mathbf{Length}=||\nabla F||=\sqrt{\left(\frac{\partial F}{\partial x}\right)^{2}+\left(\frac{\partial F}{\partial y}\right)^{2}}=\text{steepest slope of }F
$$

That length $||\nabla F||$ tells us the steepness of the graph of $z=F(x,y)$. The graph is normally a curved surface—like a valley in $xyz$ space. At each point there is a slope $\partial F/\partial x$ in the $x$-direction and a slope $\partial F/\partial y$ in the $y$-direction. The steepest slope is in the direction of $\nabla F=gradF$. The magnitude of that steepest slope is $||\nabla F||$.

Example 8 The graph of a linear function $F(x,y)=ax+by$ is the plane $z=ax+by$. The gradient is the vector $\nabla F=\begin{bmatrix}a\\b\end{bmatrix}$ of partial derivatives. The length of that vector is $||\nabla F||=\sqrt{a^{2}+b^{2}}$ = slope of the roof. The slope is steepest in the direction of $\nabla F$.

<!-- page 352 -->

That steepest direction is perpendicular to the level direction. The level direction $z=\text{constant}$ has $ax+by=\text{constant}$. It is the safe direction to walk, perpendicular to $\nabla F$. The component of $\nabla F$ in that flat direction is zero. Figure 9.2 shows the two perpendicular directions (level and steepest) on the plane $z=F(x,y)=x+2y$.

![](../images/1c125fad7886a74af84363c3.png)

*Figure 9.2: The negative gradient $-\nabla F$ gives the direction of steepest descent.*

Our basic Example 9 will be $F(x,y)=ax^{2}+by^{2}$. Its gradient is $\nabla F=\begin{bmatrix}2ax\\2by\end{bmatrix}$. $\nabla F$ tells us the steepest direction, changing from point to point. We are on a curved surface (a bowl opening upward). The bottom of the bowl is at x=y=0 where the gradient vector is zero. The slope in the steepest direction is $\|\nabla F\|$. At the minimum, $\nabla F=(2ax,2by)=(0,0)$ and slope=zero. The bowl is circular if a=b.

The level direction has $z=ax^{2}+by^{2}=constant$ height. That plane $z=constant$ cuts through the bowl in a level curve. In this example the level curve $ax^{2}+by^{2}=c$ is an ellipse. But there is a serious difficulty for steepest descent:

The steepest direction changes as you go down! The gradient doesn't point to the bottom!

![](../images/f17317140f88e3f54bc62f92.png)

The steepest direction is perpendicular to the flat direction but the steepest direction is not aimed at the minimum point

*Figure 9.3: Steepest descent moves down the bowl in the gradient direction $\begin{bmatrix}-2ax\\-2by\end{bmatrix}$.*

Let me repeat. At the point $x_{0},y_{0}$ the gradient direction for $\boldsymbol{F}=ax^{2}+by^{2}$ is along $\nabla\boldsymbol{F}=(2ax_{0},2by_{0})$. The steepest line is $(x,y)=(x_{0},y_{0})-s(2ax_{0},2by_{0})$ for all $s$. But if $a\neq b$, the lowest point $(x,y)=(0,0)$ does not lie on that line for any $s$.

<!-- page 353 -->

We will not find that minimum point $(0,0)$ in one step of "gradient descent". The steepest direction does not lead to the bottom of the bowl—except when $b=a$ and the bowl is circular.

Water changes direction as it goes down a mountain. Sooner or later, we must change direction too. In practice we keep going in the gradient direction and stop when our cost function $F$ is not decreasing quickly. At that point Step 1 ends and we recompute the gradient $\nabla F$. This gives a new descent direction for Step 2.

# An Important Example with Zig-Zag

The example $F(x,y)=\frac{1}{2}(x^{2}+by^{2})$ is extremely useful for $0<b\leq1$. Its gradient $\nabla F$ has two components $\partial F/\partial x=x$ and $\partial F/\partial y=by$. The minimum value of $F$ is zero. That minimum is reached at the point $(x^{*},y^{*})=(0,0)$. Best of all, steepest descent with exact line search (the best $s$) produces a simple formula for each $(x_{k},y_{k})$ in the slow progress down the bowl toward $(0,0)$. Starting at $(x_{0},y_{0})=(b,1)$ we find these points :

$$
x_{k}=b\left(\frac{b-1}{b+1}\right)^{k}\quad y_{k}=\left(\frac{1-b}{1+b}\right)^{k}\quad F(x_{k},y_{k})=\left(\frac{1-b}{1+b}\right)^{2k}F(x_{0},y_{0})\tag{9}
$$

If $b=1$, you see immediate success in one step. The point $(x_{1},y_{1})$ is $(0,0)$. The bowl is perfectly circular with $F=\frac{1}{2}(x^{2}+y^{2})$. The negative gradient direction goes exactly through $(0,0)$. Then the first step of gradient descent finds that correct minimizing point.

The real purpose of this example is seen when $b$ is small. The crucial ratio in equation (9) is $r=(1-b)/(1+b)$. For $b=\frac{1}{10}$ this ratio is $r=9/11$. For $b=\frac{1}{100}$ the ratio is $99/101$. The ratio is approaching 1 and the progress toward $(0,0)$ has virtually stopped when $b$ is very small.

Figure 9.4 shows the frustrating zig-zag pattern of the steps toward $(0,0)$. Every step is short and progress is very slow. This is a case where the stepsize $s_{k}$ in $\boldsymbol{x}_{k+1}=\boldsymbol{x}_{k}-s_{k}\nabla\boldsymbol{F}(\boldsymbol{x}_{k})$ was exactly chosen to minimize $F$ (an exact line search). But the direction of $-\nabla\boldsymbol{F}$, even if steepest at $(x_{k},y_{k})$, is pointing far from the final answer $(\boldsymbol{x}^{*},\boldsymbol{y}^{*})=(0,0)$. The bowl has become a narrow valley when $b$ is small. We are uselessly crossing the valley instead of moving down the valley to the bottom at $(0,0)$.

# Momentum and the Path of a Heavy Ball

The slow zig-zag path of steepest descent is a real problem. We have to improve it. Our model example $\boldsymbol{F}=\frac{1}{2}(x^{2}+by^{2})$ has only two variables $x,y$ and its second derivative matrix is diagonal—constant entries $\boldsymbol{F}_{xx}=1$ and $\boldsymbol{F}_{yy}=b$. But it shows the zig-zag problem very clearly when $\boldsymbol{b}=\lambda_{\min}/\lambda_{\max}$ is small.

Key idea: Zig-zag would not happen for a heavy ball rolling downhill. Its momentum carries it through the narrow valley—bumping the sides but moving mostly forward. So we add momentum with coefficient $\beta$ to the gradient (Polyak’s important idea). This gives one of the most convenient and potentially useful ideas in deep learning.

<!-- page 354 -->

![](../images/cecb1cf76c5c63d0fb825e41.png)

The first descent step starts out perpendicular to the level set. As it crosses through lower level sets, the function $F(x,y)$ is decreasing. Eventually its path is tangent to a level set $L$. Descent has stopped. Going further will increase $F$. The first step ends. The next step is perpendicular to $L$. So the zig-zag path took a $90^{\circ}$ turn.

Note to the reader Deep learning in Chapter 10 involves a sum of many functions $F(x,v_{i})$—one for every vector $v_{i}$ in the training set. The gradient is a sum of many gradients—too many to compute at each step. The solution in Section 9.2 is to randomly ("stochastically") choose only one or a few functions at every descent step.

*Figure 9.4: Slow convergence on a zig-zag path to the minimum of $F=x^{2}+by^{2}$.*

Key idea: The direction $z_{k}$ of the new step remembers the previous direction $z_{k-1}$.

$$
\text{Descent with momentum}\boxed{x_{k+1}=x_{k}-sz_{k}\text{ with }z_{k}=\nabla F(x_{k})+\beta z_{k-1}}\tag{10}
$$

Now we have two coefficients to choose—the stepsize $s$ and also $\beta$. Most important, the step to $x_{k+1}$ in equation (10) involves $z_{k-1}$. Momentum has turned a one-step method (gradient descent) into a two-step method. To get back to one step, we have to rewrite equation (10) as two equations (one vector equation) for $(x,z)$ at time $k+1$:

$$
\text{Descent with momentum}\quad\boxed{\begin{array}{l l}x_{k+1}&=x_{k}-sz_{k}\\z_{k+1}-\nabla F(x_{k+1})&=\beta z_{k}\end{array}}\tag{11}
$$

With those two equations, we have recovered a one-step method. This is exactly like reducing a single second order differential equation to a system of two first order equations.

# The Quadratic Model

When $F(x)=\frac{1}{2}x^{\mathrm{T}}Sx$ is quadratic, its gradient $\nabla F=Sx$ is linear. This is the model problem to understand: $S$ is symmetric positive definite and $\nabla F(x_{k+1})$ becomes $Sx_{k+1}$ in equation (11). Our 2 by 2 supermodel is included, when the matrix $S$ is diagonal with entries 1 and $b$. For every matrix $S$, you will see that its largest and smallest eigenvalues determine the best choices for $\beta$ and the stepsize $s$—so our 2 by 2 case actually contains the essence of the whole problem.

To follow the steps of accelerated descent, track each eigenvector $q$ of $S$. Suppose $Sq=\lambda q$ and $x_{k}=c_{k}q$ and $z_{k}=d_{k}q$ and $\nabla F_{k}=Sx_{k}=\lambda c_{k}q$. Then our equation (11) connects the numbers $c_{k}$ and $d_{k}$ at step $k$ to the next $c_{k+1}$ and $d_{k+1}$ at step $k+1$.

<!-- page 355 -->

Following the eigenvector $q$ $\begin{aligned}c_{k+1}&=c_{k}-s\,d_{k}\\-\lambda\,c_{k+1}+d_{k+1}&=\beta\,d_{k}\end{aligned}$ $\begin{bmatrix}1&0\\-\lambda&1\end{bmatrix}\begin{bmatrix}c_{k+1}\\d_{k+1}\end{bmatrix}=\begin{bmatrix}1&-s\\0&\beta\end{bmatrix}\begin{bmatrix}c_{k}\\d_{k}\end{bmatrix}$ (12)

Finally we invert the first matrix ($-\lambda$ becomes $+\lambda$) to see each descent step clearly :

Descent step multiplies by $R\boxed{\begin{bmatrix}c_{k+1}\\d_{k+1}\end{bmatrix}=\begin{bmatrix}1&0\\\lambda&1\end{bmatrix}\begin{bmatrix}1&-s\\0&\beta\end{bmatrix}\begin{bmatrix}c_{k}\\d_{k}\end{bmatrix}=\begin{bmatrix}1&-s\\\lambda&\beta-\lambda s\end{bmatrix}\begin{bmatrix}c_{k}\\d_{k}\end{bmatrix}=R\begin{bmatrix}c_{k}\\d_{k}\end{bmatrix}}$ (13)

(13)

After $k$ steps the starting vector is multiplied by $R^{k}$. For fast convergence to zero (which is the minimum of $\boldsymbol{F}=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}$) we want both eigenvalues $e_{1}$ and $e_{2}$ of $R$ to be as small as possible. Clearly those eigenvalues of $R$ depend on the eigenvalue $\lambda$ of $S$. That eigenvalue $\lambda$ could be anywhere between $\lambda_{\min}(S)$ and $\lambda_{\max}(S)$. Our problem is:

Choose $s$ and $\beta$ to minimize $\max\left[|e_{1}(\lambda)|,|e_{2}(\lambda)|\right]$ for $\lambda_{\min}(S)\leq\lambda\leq\lambda_{\max}(S)$.

It seems a miracle that this problem has a beautiful solution. The optimal $s$ and $\beta$ are

$$
s=\left(\frac{2}{\sqrt{\lambda_{\max}}+\sqrt{\lambda_{\min}}}\right)^{2}\quad\mathrm{~and~}\quad\beta=\left(\frac{\sqrt{\lambda_{\max}}-\sqrt{\lambda_{\min}}}{\sqrt{\lambda_{\max}}+\sqrt{\lambda_{\min}}}\right)^{2}.\tag{14}
$$

Think of the 2 by 2 supermodel, when $S$ has eigenvalues $\lambda_{max}=1$ and $\lambda_{min}=b$:

$$
s=\left(\frac{2}{1+\sqrt{b}}\right)^{2}\quad\text{and}\quad\beta=\left(\frac{1-\sqrt{b}}{1+\sqrt{b}}\right)^{2}\tag{15}
$$

These choices of stepsize and momentum give a convergence rate that looks like the rate in equation (9) for ordinary steepest descent (no momentum). But there is a crucial difference: The number b in (9) is replaced by $\sqrt{b}$ in (15).

(16)

Ordinary descent factor $\left(\frac{1-b}{1+b}\right)^{2}$ Accelerated descent factor $\left(\frac{1-\sqrt{b}}{1+\sqrt{b}}\right)^{2}$ (16)

So similar but so different. The real test comes when $b$ is very small. Then the ordinary descent factor is essentially $1-4b$, very close to 1. The accelerated descent factor is essentially $1-4\sqrt{b}$, much further below 1.

To emphasize the improvement that momentum brings, suppose $b=1/100$. Then $\sqrt{b}=1/10$ (ten times larger than $b$). The convergence factors in equation (16) are

Steepest descent $\left(\frac{.99}{1.01}\right)^{2}\approx.96$ Accelerated descent $\left(\frac{.9}{1.1}\right)^{2}\approx.67$

Ten steps of ordinary descent multiply the starting error by 0.67. This is matched by a single momentum step. Ten steps with the momentum term multiply the error by 0.018.

Notice that the condition number $\lambda_{max}/\lambda_{min}=1/b$ of $S$ controls everything.

<!-- page 356 -->

Note 1 Nesterov also created an improvement on gradient descent—different from momentum.

Note 2 “Adaptive” methods use all earlier choices of the step direction to modify the current direction $\nabla L_{k}$ for the step to $x_{k+1}$. The formula for the current direction becomes $D_{k}=\delta D_{k-1}+(1-\delta)\nabla L_{k}$. Class projects confirmed the speedup that comes from using the earlier directions which went into $D_{k-1}$.

The batch size $B$ in stochastic gradient descent can increase at later steps.

# Problem Set 9.1

1 For which functions $F(x)$ are equations (1) and (2) exactly correct for all $x$?

2 Write down Newton's method for the equation $x^{2}+1=0$. It can't converge (there is no real solution). If $x_{n}=\cos\theta/\sin\theta$ show that $x_{n+1}=\cos2\theta/\sin2\theta$. This is an example of "chaos" in College Math J. 22 (1991) 3-12.

3 The determinant of a 1 by 1 matrix is just $\det X=x_{11}$. Find the first and second derivatives of $F(X)=-\log(\det X)=-\log x_{11}$ for $x_{11}>0$. Sketch the graph of $F=-\log x$ to see that this function $F$ is convex.

4 A symmetric 2 by 2 matrix has $\det(A)=ac-b^{2}$. Show from the matrix of second derivatives that $F=-\log(ac-b^{2})$ is a convex function of a, b, c.

5 What is the gradient descent equation $\boldsymbol{x}_{k+1}=\boldsymbol{x}_{k}-s_{k}\nabla F(\boldsymbol{x}_{k})$ for the least squares problem of minimizing $F(\boldsymbol{x})=\frac{1}{2}||A\boldsymbol{x}-\boldsymbol{b}||^{2}$?

6 Find the gradient of $F$ and the gradient descent equations for $F(x,y)=\frac{1}{2}\left(x^{2}+\frac{1}{4}y^{2}\right)$. Starting from $(x_{0},y_{0})=\left(\frac{1}{4},1\right)$ confirm or improve equation (9) for $(x_{1},y_{1})$.

7 Add momentum to Problem 6 and take one “accelerated” step: equations (10)–(11).

8 Show that this non-quadratic example has its minimum at $x=0$ and $y=+\infty$:

$$
\boldsymbol{F}(x,y)=\frac{1}{2}\boldsymbol{x}^{2}+\boldsymbol{e}^{-\boldsymbol{y}}\quad\nabla\boldsymbol{F}=\begin{bmatrix}\boldsymbol{x}\\-\boldsymbol{e}^{-\boldsymbol{y}}\end{bmatrix}\quad\boldsymbol{S}=\begin{bmatrix}1&0\\0&e^{-y}\end{bmatrix}
$$

Take one gradient descent step from $(x_{0},y_{0})=(1,1)$.

<!-- page 357 -->

# 9.2 Backpropagation and Stochastic Gradient Descent

This short section explains the key computational step in deep learning. The goal of that step is to optimize the set of weights $x$ in the learning function $F(x,v)$. We are given the “training data”—a large set of input vectors $v_{1},\ldots,v_{N}$. For each input vector $v_{i}$ we know the correct output vector $w_{i}$. Our goal is to choose the weights $x$ so that the error vectors $e_{i}=F(x,v_{i})-w_{i}$ are as small as possible. We are fitting the learning function $F$ to the $N$ points of training data, by choosing weights $x$ that minimize the total loss $L(x)$:

$$
\text{Minimize}\quad\boldsymbol{L}(\boldsymbol{x})=\frac{1}{N}\sum_{i=1}^{N}\ell(\boldsymbol{e}_{i})=\frac{1}{N}\sum_{i=1}^{N}\ell(\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v}_{i})-\boldsymbol{w}_{i}).\tag{1}
$$

The best weights $x$ will depend on the form we choose for the learning function $F(x,v)$. The weights also depend on the loss function $\ell$ that we choose to measure the errors $e_{i}$. If we choose the “square loss” $\ell(e)=||e||^{2}$, our problem is to find a least squares fit of the training data $(v_{1},w_{1}),\ldots,(v_{N},w_{N})$.

Here is a big picture of the problem. We are creating a function $F$ that approximates or even “interpolates” the training data: $F(v_{i})\approx w_{i}$ for $i=1,\ldots,N$. Then when we have new test data $V$, we will estimate the unknown output $W$ by our function $F(V)$. Suppose we are trying to read a handwritten number $W$. We have $N$ pictures $v_{1},\ldots,v_{N}$ of known numbers $w_{1},\ldots,w_{N}$. Based on that training data, how do we weight the pixels in the new picture $V$ to learn the number $W$ in that picture?

Interpolation is an old problem. Deep learning is a new approach—much more successful than past approaches. One of the worst approaches is to fit the data by a very high degree polynomial $F$. The result is extremely unstable. A small change in the input $V$ produces a large change in the output $W=F(V)$. We have chosen the wrong form (a polynomial) for the learning function $F$. Chapter 10 will describe a much better choice for the form of $F$. This section is about “fitting the function $F$ to the training data”. We are choosing the weights $x$ to achieve $F(x,v_{i})\approx w_{i}$ for each data point.

Three big steps are involved in constructing and using the learning function $F$:

1 Choose the form of $F(x,v)$. It includes a nonlinear function, often "ReLU".

2 Compute the weights $x$ in $F$ that best fit the training data $F(x,v_{i})\approx w_{i}$.

3 Using those weights, evaluate $W=F(x,V)$ for new test data V.

Step 1 is the goal of Chapter 10 in this book. We will create a “neural net” to describe the form of $F$. The key point is that $F$ is produced by a chain of simpler functions $F_{1}$ to $F_{L}$:

$$
\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v})=\boldsymbol{F}_{L}(\boldsymbol{F}_{L-1}(\ldots(\boldsymbol{F}_{2}(\boldsymbol{F}_{1}(\boldsymbol{v})))))\tag{2}
$$

Each function $F_{k}$ in that chain has its own set of weights $x_{k}$. You will see in Chapter 10 that the individual functions $F_{k}$ have a simple piecewise linear form. It is the chain of functions $F_{1}$ to $F_{L}$ that produces a powerful learning function $F$.

Section 10.1 will count the (large) number of linear pieces of $F$ created by ReLU.

<!-- page 358 -->

This section describes the backpropagation algorithm that efficiently finds the derivatives of $\boldsymbol{F}$ with respect to the weight matrices $\boldsymbol{x}_{1}$ to $\boldsymbol{x}_{L}$ in the functions $\boldsymbol{F}_{1}$ to $\boldsymbol{F}_{L}$. By knowing those derivatives $\partial\boldsymbol{F}_{k}/\partial\boldsymbol{x}_{k}$, we can use gradient descent (or stochastic gradient descent) to optimize the weights. So once the form of $\boldsymbol{F}$ is chosen, deep learning is all about computing the weights $\boldsymbol{x}$ that minimize a sum of losses $\ell(\boldsymbol{x},\boldsymbol{v}_{i})$:

$$
\text{Loss function}\qquad\ell(\boldsymbol{x},\boldsymbol{v}_{i})=\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v}_{i})-\boldsymbol{w}_{i}=\text{approximate}-\text{true}
$$

A personal note. I am greatly in debt to two friends who explained the computation of the gradients $\nabla F$ and $\nabla\ell$ (the derivatives of the loss with respect to the weights). One is Alexander Craig, who was a student in my Math 18.065 class at MIT. His project for the class was backpropagation, and his report was wonderful. Alex shared in the writing of this section 9.2. My other source of support was Andreas Griewank, one of the principal creators of “automatic differentiation”. This algorithm finds the derivatives of $F$ and $\ell$ with respect to each of the weights with amazing speed. Applied recursively to the chain of $L$ functions $F=F_{L}(F_{L-1}(\ldots F_{1}))$ this is backpropagation.

The reader will know that based on this computational engine, deep learning has been an overwhelming success.

# The Multivariable Chain Rule

We begin with the chain rule for a composite function $h(\boldsymbol{x})=f(g(\boldsymbol{x}))$ of several input variables $x_{1},\ldots,x_{m}$. The outputs from $g(\boldsymbol{x})$ have $n$ components $g_{1},\ldots,g_{n}$. Then the outputs from $h(\boldsymbol{x})=f(g(\boldsymbol{x}))$ have $p$ components $h_{1},\ldots,h_{p}$. The Jacobian matrices $\partial f/\partial g$ and $\partial g/\partial x$ contain the partial derivatives of $f$ and $g$ separately:

$$
\frac{\partial f}{\partial g}=\left[\begin{array}{c c c}{\frac{\partial f_{1}}{\partial g_{1}}}&{\cdots}&{\frac{\partial f_{1}}{\partial g_{n}}}\\ {\vdots}&{\ddots}&{\vdots}\\ {\frac{\partial f_{p}}{\partial g_{1}}}&{\cdots}&{\frac{\partial f_{p}}{\partial g_{n}}}\end{array}\right]\qquad\frac{\partial g}{\partial x}=\left[\begin{array}{c c c}{\frac{\partial g_{1}}{\partial x_{1}}}&{\cdots}&{\frac{\partial g_{1}}{\partial x_{m}}}\\ {\vdots}&{\ddots}&{\vdots}\\ {\frac{\partial g_{n}}{\partial x_{1}}}&{\cdots}&{\frac{\partial g_{n}}{\partial x_{m}}}\end{array}\right]\tag{3}
$$

Each $h_{i}$ depends on the $g$'s and each $g_{j}$ depends on the $x$'s. Therefore $h_{i}$ depends on $x_{1},\ldots,x_{m}$. The chain rule aims to find all the derivatives $\partial h_{i}/\partial x_{k}$. The scalar rule is a dot product (row $i$ of $\partial f/\partial g$) $\cdot$ (column $k$ of $\partial g/\partial x$). The multivariable chain rule for $\partial h/\partial x$ is exactly the matrix product $(\partial f/\partial g)(\partial g/\partial x)$:

$$
\frac{\partial h_{i}}{\partial x_{k}}=\frac{\partial h_{i}}{\partial g_{1}}\frac{\partial g_{1}}{\partial x_{k}}+\cdots+\frac{\partial h_{i}}{\partial g_{n}}\frac{\partial g_{n}}{\partial x_{k}}=\left(\text{row }i\text{ of }\frac{\partial f}{\partial g}\right)\cdot\left(\text{column }j\text{ of }\frac{\partial g}{\partial x}\right)\tag{4}
$$

The learning function $F$ is a chain of functions $F_{1}$ to $F_{L}$. Then the matrix chain rule for the $x$-derivatives of $F_{L}(F_{L-1}(\ldots F_{1}(v)))$ becomes a product of $L$ matrices:

$$
\text{Matrix Chain Rule}\quad\frac{\partial F}{\partial x}=\frac{\partial F_{L}}{\partial F_{L-1}}\quad\frac{\partial F_{L-1}}{\partial F_{L-2}}\quad\cdots\quad\frac{\partial F_{1}}{\partial x}\tag{5}
$$

<!-- page 359 -->

# Stochastic Gradient Descent

Before we compute derivatives by backpropagation, there is an important decision to make. The loss function $L(\boldsymbol{x})$ that we minimize is a sum of individual errors $\ell(F(\boldsymbol{x},\boldsymbol{v}_{i})-\boldsymbol{w}_{i})$ for every sample $\boldsymbol{v}_{i}$ in the training set. The derivative of $F(\boldsymbol{x},\boldsymbol{v}_{i})$ for one sample is hard enough ! Computing derivatives for every sample with respect to every weight at every step of steepest descent is an enormous task. We have to reduce this computation.

Stochastic gradient descent randomly selects one sample input or a small batch of $B$ samples, to improve the weights from $\boldsymbol{x}_{k}$ to $\boldsymbol{x}_{k+1}$. This works surprisingly well. Often the first descent steps show big improvements in the weights $\boldsymbol{x}$. Close to the optimal weights, the iterations can become erratic and we may not see fast convergence—but high precision is not needed or expected. Often we can stop the descent iterations early. SGD reduces the cost of each gradient step (from weights $\boldsymbol{x}_{k}$ to $\boldsymbol{x}_{k+1}$) to an acceptable level.

# SGD for Ordinary Least Squares

Least squares provides an excellent (and optional) test of this “stochastic” idea. We are minimizing $\|Ax-b\|^{2}$. At each step we randomly choose one sample row $a_{i}$ of A. We adjust the current approximation $x_{k}$ so the column $x_{k+1}$ solves equation i of $Ax=b$:

$$
\boldsymbol{x}_{k+1}=\boldsymbol{x}_{k}+\frac{\boldsymbol{b}_{i}-\boldsymbol{a}_{i}\boldsymbol{x}_{k}}{||\boldsymbol{a}_{i}||^{2}}\boldsymbol{a}_{i}^{\mathrm{T}}\quad\text{solves}\quad\boldsymbol{a}_{i}\boldsymbol{x}_{k+1}=\boldsymbol{b}_{i}.\tag{6}
$$

Kaczmarz introduced this method, thinking to cycle over and over from the first row of $A$ to the last row. Strohmer and Vershynin changed to randomly chosen rows $a_{i}$ (stochastic descent). They proved a form of exponential convergence to the solution of the least squares equation $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$. A key point in the convergence shows up in Figure 9.5: Fast start toward the best $\boldsymbol{x}^{*}$ and oscillating finish. So stop early.

![](../images/c02e115fb568b2c4b51fc3c4.png)

![](../images/130543d20a83e2fed09134a6.png)

![](../images/9f2aedc0e0503e67106894cf.png)

*Figure 9.5: The left figure shows a trajectory of stochastic gradient descent with two unknowns. The early iterations succeed but later iterations oscillate (as shown in the inset). On the right, the quadratic cost function decreases quickly at first and then fluctuates instead of converging. The four paths in that graph start from the same $x_{0}$ with random choices of $i$ as in equation (6).*

<!-- page 360 -->

# The Key Ideas of Backpropagation

For the present, we keep the idea simple and the notation simple. Our learning function $F$ depends on the weights $x$ (the matrices $A_{1}$ to $A_{L}$ and the vectors $b_{1}$ to $b_{L}$ at layers 1 to $L$). The special simplifying feature is that each weight enters only one of the functions $F_{1}$ to $F_{L}$ in the chain. We will write $x_{j}$ for the matrix $A_{j}$ and vector $b_{j}$ that enter layer $j$: $F_{j}=\text{ReLU}(A_{j}F_{j-1}+b_{j})$. ReLU is a famously simple function—see Figure 10.1. The chain rule for the derivative of the loss $\ell$ with respect to the weights $x_{j}$ in $F_{j}$ is

$$
\frac{\partial\ell}{\partial x_{j}}=\frac{\partial\ell}{\partial F_{L}}\cdot\frac{\partial F_{L}}{\partial F_{L-1}}\cdot\frac{\partial F_{L-1}}{\partial F_{L-2}}\cdots\frac{\partial F_{j+1}}{\partial F_{j}}\cdot\frac{\partial F_{j}}{\partial x_{j}}\tag{7}
$$

The key point is that this involves only the weights $x_{j}$ to $x_{L}$—not earlier weights. So the efficient computation starts with $\partial\ell/\partial F_{L}\cdot\partial F_{L}/\partial F_{L-1}$ (involving $A_{L}$ and $b_{L}$). Then the next step introduces only the weights $A_{L-1}$ and $b_{L-1}$ in $\boldsymbol{x}_{L-1}$. We have every reason to choose the backward mode in this differentiation:

# Computing $\partial F/\partial x_{j}$ involves only the last weights from $x_{j}$ to $x_{L}$

Remember that the weights $x_{j}$ include the matrix $A_{j}$ and the vector $b_{j}$. The derivative of $F_{j}$ with respect to $A_{j}$ will need three components (this makes it a tensor). We will compute that derivative a few pages onward. Here we take the final step from the gradient of $F$ to the gradient of the loss $\ell$. This step displays the second big reward for computing successive derivatives backward from the output.

Second key point: The loss $\ell(\boldsymbol{x},\boldsymbol{v})$ is a scalar function of the output vector $\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v})$. In the simplest case of a “square loss”, that function is the squared length of the error:

$$
\text{Loss:}\quad\ell(\boldsymbol{x})=(\boldsymbol{w}-\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v}))^{\text{T}}(\boldsymbol{w}-\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v}))\quad\text{and}\quad\frac{\partial\ell}{\partial\boldsymbol{F}}=2(\boldsymbol{w}-\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v}))\quad(8)
$$

Here $w$ is the true (desired) output from the original training sample $v$, and $F(x,v)$ is the computed output at layer $L$ using the weights. The key point for this and other choices of $\ell$ is that $\partial\ell/\partial F$ is a vector. Then the backward chain of matrices $M_{k}=\partial F_{k}/\partial F_{k-1}$ multiplies that vector. At every step this multiplication becomes a vector times a matrix!

$$
(\text{vector})(\text{matrix})\not(\text{matrix})(\text{matrix})\qquad\frac{\partial\ell}{\partial x_{j}}=\left(\left(\left(\frac{\partial\ell}{\partial F}M_{L}\right)M_{L-1}\right)\ldots M_{j+1}\right)\tag{9}
$$

Suppose for example that each matrix $M$ is $n$ by $n$. Then each vector-matrix step in the chain needs $n^{2}$ multiplications. If we choose the opposite order, with matrix-matrix steps, those would have $n^{3}$ multiplications. The backward order ($L$ first) is very much faster.

# Summary

Reverse-mode differentiation is more efficient than forward-mode for two key reasons:

1. Most operations are vector-matrix multiplications (or vector-tensor).

2. Work will be reused for the remaining derivative computations.

<!-- page 361 -->

Reverse mode differentiation achieves these efficiencies by rearranging the parentheses in the chain rule from left to right—from the loss function at the output back to layer $j$:

$$
\textbf{Back-Prop}\quad\frac{\partial\ell}{\partial b_{j}}=\left(\left(\left(\frac{\partial\ell}{\partial F_{L}}\cdot\frac{\partial F_{L}}{\partial F_{L-1}}\right)\cdot\frac{\partial F_{L-1}}{\partial F_{L-2}}\right)\cdots\frac{\partial F_{j+1}}{\partial F_{j}}\right)\cdot\frac{\partial F_{j}}{\partial b_{j}}\tag{10}
$$

Since $\partial\ell/\partial F_{L}$ is a vector, our intermediate results are mostly vectors. So we are performing vector-matrix multiplications. When we compute $\partial\ell/\partial A_{j}$ we cannot avoid a single vector-tensor contraction at the end—because $A$ is a matrix. Section 10.2 computes that matrix $\partial F_{j}/\partial A_{j}$.

Summary In addition to this speed-up for every operation, reverse-mode also requires fewer total operations because it allows us to reuse work in a remarkably elegant way. The key insight here is that the chain rule expressions for all derivatives at layers $j\leq k$ share the same prefix $\partial\ell/\partial F_{k}$. Since reverse-mode groups the terms from the left, it can reuse $\partial\ell/\partial F_{k}$ in all computations for layers $j\leq k$. Backpropagation uses this optimization at every layer, resulting in the following algorithm:

To initialize, perform a forward pass through the chain using input $v$, and store all intermediate results $F_{j}$. Also, compute $\partial\ell/\partial F_{L}$. Then,

```
To initialize, perform a forward pass through the chain using input $v$, and store all intermediate results $F_j$. Also, compute $\partial \ell / \partial F_L$. Then,
for $j = L \to 1$ do
    Compute and store $\frac{\partial \ell}{\partial b_j} = \frac{\partial \ell}{\partial F_j} \cdot \frac{\partial F_j}{\partial b_j}$ and $\frac{\partial \ell}{\partial A_j} = \frac{\partial \ell}{\partial F_j} \cdot \frac{\partial F_j}{\partial A_j}$
    if $j \neq 1$ then
        Compute $\partial \ell / \partial F_{j-1}$ to be used at the next iteration:
        $\frac{\partial \ell}{\partial F_{j-1}} = \frac{\partial \ell}{\partial F_j} \cdot \frac{\partial F_j}{\partial F_{j-1}}$
    end if
end for
```

for $j=L\to1$ do
Compute and store

$$
\frac{\partial\ell}{\partial b_{j}}=\frac{\partial\ell}{\partial F_{j}}\cdot\frac{\partial F_{j}}{\partial b_{j}}\quad\text{and}\quad\frac{\partial\ell}{\partial A_{j}}=\frac{\partial\ell}{\partial F_{j}}\cdot\frac{\partial F_{j}}{\partial A_{j}}
$$

if $j\neq1$ then

Compute $\partial\ell/\partial F_{j-1}$ to be used at the next iteration:

$$
\frac{\partial\ell}{\partial F_{j-1}}=\frac{\partial\ell}{\partial F_{j}}\cdot\frac{\partial F_{j}}{\partial F_{j-1}}
$$

end if
end for

Thus backpropagation computes all the required derivatives in a single backward pass through the network. It requires only $2L$ vector-matrix multiplies and $L$ vector-tensor contractions. To compute the same values, forward-mode differentiation would require $O(L^{2})$ matrix-tensor contractions and matrix-matrix multiplies. Backpropagation is more efficient by multiple orders of magnitude.

# Backpropagation in Keras and TensorFlow

Keras is one of the most popular machine learning libraries available today. It provides an simple interface to neural networks in Python, and it executes backpropagation internally using the TensorFlow library.

<!-- page 362 -->

TensorFlow’s implementation of backpropagation (see arXiv 1610.01178) is a significantly more complex and powerful generalization of the algorithm we described above. TensorFlow is designed to differentiate arbitrarily complex chains of functions. To do this, it constructs a computational graph representing the function to be differentiated. Then it inserts into that graph the operations representing the derivatives, usually working backwards from output to input. At that point, TensorFlow can perform the derivative computation for arbitrary input to the network. In the case where the network has the structure we describe above, TensorFlow’s computational graph with derivatives would produce the same operations as our pseudocode.

The essay https://www.simplilearn.com/keras-vs-tensorflow-vs-pytorch-article may be useful in coding backbpropagation.

# Backpropagation on the Website

Coding for deep learning is discussed on the website https://math.mit.edu/linearalgebra. It has its own section on that site—we hope it allows you to create a learning function $F(\boldsymbol{x},\boldsymbol{v})$ and test it on examples. Python and Julia and MATLAB are the website languages.

# Derivatives of $Av+b$

We now compute the derivatives of each layer $F_{j}$ with respect to the weights $A_{j}$ and $b_{j}$ introduced at that layer. The layer equation begins with the vector $w_{j}=A_{j}v_{j-1}+b_{j}$ and then computes $v_{j}=\text{ReLU}(w_{j})$. We will take the easiest step first, and we drop the index $j$ for now. Our function is $w(A,b)=Av+b$.

First of all, what is the derivative of the $i$th output $w_{i}=(Av+b)_{i}$ with respect to the $j$th input $b_{j}$? An unusual question with an easy answer :

$$
\text{If }i=j,\text{ then }\frac{\partial w_{i}}{\partial b_{i}}=1\quad\text{If }i\neq j\text{ then }\frac{\partial w_{i}}{\partial b_{j}}=0.\tag{11}
$$

This $1-0$ alternative appears so often in mathematics that it has its own notation $\delta_{ij}$:

$$
\delta_{ij}=\left\{\begin{array}{ll}1&\text{if }i=j\\0&\text{if }i\neq j\end{array}\right\}=\text{ the entries in the identity matrix }I
$$

Next, what is the derivative of the $i$th output $w_{i}$ with respect to the $(j,k)$ input $A_{jk}$? Suddenly we have three indices $i,j,k$. This indicates that our derivative is a tensor (more exactly, a 3-way tensor). Tensors are like matrices but with more indices—instead of a rectangle of numbers in a matrix, we now have a 3-dimensional “box of numbers”.

Note We remark here that tensors are important, theoretically and also computationally. (They enter multilinear algebra.) But they are not trivial extensions of the idea of matrices. Even the rank of a tensor is not easy to define, and the SVD factorization (for example) fails. At least rank one seems straightforward: The tensor entries $T_{ijk}$ have the product form $a_{i}b_{j}c_{k}$ for three vectors $\boldsymbol{a},\boldsymbol{b},\boldsymbol{c}$—like $A_{i}b_{j}$ for a rank one matrix.

<!-- page 363 -->

Here is the tensor derivative formula when $w=Av+b$:

$$
T_{ijk}=\frac{\partial w_{i}}{\partial A_{jk}}=v_{k}\delta_{ij}\text{ as in }T_{111}=v_{1}\text{ and }T_{122}=0.\tag{12}
$$

This says: Row $j$ of $A$ affects component $i$ of $\boldsymbol{w}=A\boldsymbol{v}+\boldsymbol{b}$ only if $j=i$. And when we do have $j=i$, the number $A_{jk}$ in that row is multiplying $v_{k}$. So the derivative of the output $w_{i}$ with respect to the matrix entry $A_{jk}$ is just $v_{k}$ when $i=j$.

Example There are six $b$'s and $a$'s in $\left[\begin{array}{c}w_{1}\\w_{2}\end{array}\right]=\left[\begin{array}{c}b_{1}\\b_{2}\end{array}\right]+\left[\begin{array}{c}a_{11}v_{1}+a_{12}v_{2}\\a_{21}v_{1}+a_{22}v_{2}\end{array}\right]$.

Derivatives of $w_{1}$ $\frac{\partial w_{1}}{\partial b_{1}}=1,\frac{\partial w_{1}}{\partial b_{2}}=0,\frac{\partial w_{1}}{\partial a_{11}}=v_{1},\frac{\partial w_{1}}{\partial a_{12}}=v_{2},\frac{\partial w_{1}}{\partial a_{21}}=\frac{\partial w_{1}}{\partial a_{22}}=0.$

# Derivatives for Hidden Layers

Now suppose there is one hidden layer, so $L=2$. The output is $w=v_{L}=v_{2}$, the hidden layer contains $v_{1}$, and the input is $v_{0}=v$.

$$
\boldsymbol{v}_{1}=\text{ReLU}(\boldsymbol{b}_{1}+A_{1}\boldsymbol{v}_{0})\quad\text{and}\quad\boldsymbol{w}=\boldsymbol{b}_{2}+A_{2}\boldsymbol{v}_{1}=\boldsymbol{b}_{2}+A_{2}\text{ReLU}(\boldsymbol{b}_{1}+A_{1}\boldsymbol{v}_{0}).
$$

Equations (11)–(12) give the derivatives of $w$ with respect to the last weights $b_{2}$ and $A_{2}$. The function ReLU is absent at the output and $v$ is $v_{1}$. But the derivatives of $w$ with respect to $b_{1}$ and $A_{1}$ do involve the nonlinear function ReLU acting on $b_{1}+A_{1}v_{0}$.

So the derivatives in $\partial\boldsymbol{w}/\partial A_{1}$ need the chain rule $\partial f/\partial x=(\partial f/\partial g)(\partial g/\partial x)$:

Chain rule $\frac{\partial w}{\partial A_{1}}=\frac{\partial[A_{2}\operatorname{ReLU}(b_{1}+A_{1}v_{0})]}{\partial A_{1}}=A_{2}\operatorname{ReLU}'(b_{1}+A_{1}v_{0})\frac{\partial(b_{1}+A_{1}v_{0})}{\partial A_{1}}.$

That chain rule has three factors. Starting from $v_{0}$ at layer $L-2=0$, the weights $b_{1}$ and $A_{1}$ bring us toward the layer $L-1=1$. The derivatives of that step are exactly like (11) and (12). But the output of that partial step is not $v_{L-1}$. To find that hidden layer we first have to apply ReLU. So the chain rule includes its derivative ReLU'. Then the final step (to $w$) multiplies by the last weight matrix $A_{2}$.

The Problem Set extends these formulas to $L$ layers. They could be useful. But with pooling and batch normalization, automatic differentiation seems to defeat hard coding.

Very important Notice how formulas like (13) go backwards from $w$ to $v$. Automatic backpropagation will do this too. “Reverse mode” starts with the output.

# Details of the Derivatives $\partial w/\partial A_{1}$

We feel some responsibility to look more closely at equation (13). Its nonlinear part $\mathbf{ReLU}'$ comes from the derivative of the nonlinear activation function. The usual choice is the ramp function $\mathrm{ReLU}(x)=(x)_{+}=\mathrm{limitingcaseofan}S$-shaped sigmoid function.

$$
\frac{d(\mathbf{ReLU})}{dx}=\begin{cases}0&x<0\\1&x>0\end{cases}\quad\mathbf{ReLU}'(\boldsymbol{b}_{1}+A_{1}\boldsymbol{v}_{0})=\begin{cases}0&\text{ when }(\boldsymbol{b}_{1}+A_{1}\boldsymbol{v}_{0})_{i}<0\\1&\text{ when }(\boldsymbol{b}_{1}+A_{1}\boldsymbol{v}_{0})_{i}>0\end{cases}
$$

<!-- page 364 -->

![](../images/92a4b836cd29ef920590f58e.png)

![](../images/b5bc1f6f449f3100428ed7a2.png)

![](../images/5e8f428844737d2ca61ebe8a.png)

*Figure 9.6: The graphs of ReLU and Leaky ReLU (two options for nonlinear activation).*

Returning to formula (13), write $A$ and $\boldsymbol{b}$ for the matrix $A_{L-1}$ and the vector $\boldsymbol{b}_{L-1}$ that produce the last hidden layer. Then ReLU and $A_{L}$ and $\boldsymbol{b}_{L}$ produce the final output $\boldsymbol{w}=\boldsymbol{v}_{L}$. Our interest is in $\partial w/\partial A$, the dependence of $\boldsymbol{w}$ on the next to last matrix of weights.

$$
\boldsymbol{w}=A_{L}(\operatorname{ReLU}(A\boldsymbol{v}+\boldsymbol{b}))+\boldsymbol{b}_{L}\quad\text{and}\quad\frac{\partial\boldsymbol{w}}{\partial A}=A_{L}\operatorname{ReLU}'(A\boldsymbol{v}+\boldsymbol{b})\frac{\partial(A\boldsymbol{v}+\boldsymbol{b})}{\partial A}\tag{14}
$$

We think of ReLU as a diagonal matrix of ReLU functions acting component by component on $Av+b$. Then $J=\text{ReLU}'(Av+b)$ is a diagonal matrix with 1's for positive components and 0's for negative components. (Don't ask about the derivative of ReLU at 0):

$$
\boldsymbol{w}=A_{L}\operatorname{ReLU}(A\boldsymbol{v}+\boldsymbol{b})\quad\text{and}\quad\frac{\partial\boldsymbol{w}}{\partial A}=A_{L}J\frac{\partial(A\boldsymbol{v}+\boldsymbol{b})}{\partial A}\tag{15}
$$

We know every component ($v_{k}$ or zero) of the third factor from the derivatives in (11)–(12).

When the sigmoid function $\text{ReLU}_{a}$ replaces the ReLU function, the diagonal matrix $J=\text{ReLU}_{a}'(Av+b)$ no longer contains 1's and 0's. Now we evaluate the derivative $dR_{a}/dx$ at each component of $Av+b$.

In practice, backpropagation finds the derivatives with respect to all $A$'s and $b$'s. It creates those derivatives automatically and very effectively.

# Problem Set 9.2

1 For the equations $x+2y=3$ and $2x+3y=5$, test the Kaczmarz iteration in equation (6) starting with $(x_{0},y_{0})=(0,0)$. Compare the cyclic order (equation 1, 2, 1, 2, ...) with random order.

2 Write down the first backpropagation step to minimize $\ell(x)=(1-F(x))^{2}$ and $F(x)=F_{2}(F_{1}(x))$ with $F_{2}=(F_{1}(x))=\cos(\sin x)$ and $x_{0}=0$. This 1-variable question can't show the virtues of backpropagation.

<!-- page 365 -->

3 Suppose ReLU is replaced by the smooth nonlinear activation function tanh :

Hyperbolic tangent $\tanh(x)=\frac{e^{x}-e^{-x}}{e^{x}+e^{-x}}$

(a) What 3 numbers give the limit of $\tanh(x)$ as $x\to0$ and $x\to\infty$ and $x\to-\infty$?

(b) Sketch the graph of $y=\tanh(x)$ from $x=-\infty$ to $x=+\infty$.

(c) Find the derivative $dy/dx$ to show that tanh is steadily increasing.

4 Before ReLU, tanh was a popular nonlinear “activation function” in deep learning. It is an option in playground.tensorflow.org. Because it is a smooth function, its derivatives can be computed for all inputs (unlike ReLU). The input $b$ could be a scalar or a vector:

Find the gradient with respect to $b$ of the vector with components $\tanh(Ax+b)$.

5 $F=F_{2}(x,F_{1}(y))$ is a function of $x$ and $y$. Find its partial derivatives $\partial F/\partial x$ and $\partial F/\partial y$. Which of these derivatives would you compute first?

<!-- page 366 -->

# 9.3 Constraints, Lagrange Multipliers, Minimum Norms

We start with the line $3x+4y=1$ in the $xy$ plane. That is the constraint—our solution must be a point that lies on that line. The problem is to find the point $(x,y)$ with minimum norm. The solution $(x^{*},y^{*})$ will depend on the choice of norm. Here are the three most popular ways to measure the size $\|v\|$ of a vector $v=(x,y)$.

$\ell^{1}$ norm $||v||_{1}=|x|+|y|$

$\ell^{2}$ norm $||v||_{2}=\sqrt{x^{2}+y^{2}}$

$\ell^{\infty}$ norm $\|v\|_{\infty}=\max$ of $|x|$ and $|y|$

All norms must obey $||cv||=|c|||v||$ and the triangle inequality $||v+w||\leq||v||+||w||$. $\ell^{p}$ norms $||v||_{p}=(|x|^{p}+|y|^{p})^{1/p}$ for $p\geq1$

For the vector $v=(1,1)$, those three norms are $\|v\|=2,\sqrt{2}$, and 1. A good way to visualize each norm is to draw the regions where $\|v\|_{1}\leq1$ and $\|v\|_{2}\leq1$ and $\|v\|_{\infty}\leq1$. The picture below shows a diamond and a circle and a square. For the $\ell^{p}$ norms, the shapes of the regions $\|v\|_{p}\leq1$ would gradually approach the square as $p\to\infty$.

To see why $p<1$ fails to give a norm, we include the picture for $p=\frac{1}{2}$. In that case $v=(1,0)$ and $w=(0,1)$ have norm 1, but $v+w$ has norm $(1+1)^{2}=4$. This violates the triangle inequality $||v+w||\leq||v||+||w||$ and shows that $p=\frac{1}{2}$ does not give a legal norm.

![](../images/bef08f9c3e8677d5c366244d.png)

*Figure 9.7: The important vector norms $||\boldsymbol{v}||_{1},||\boldsymbol{v}||_{2},||\boldsymbol{v}||_{\infty}$ and a failure for p<1.*

If we move up to $\boldsymbol{v}=(x,y,z)$ in three dimensions, the circle will become a ball $x^{2}+y^{2}+z^{2}\leq1$. The square $\|\boldsymbol{v}\|_{\infty}\leq1$ will become a cube $-1\leq x,y,z\leq1$. The diamond $|x|+|y|+|z|\leq1$ from the $\boldsymbol{\ell}_{1}$ norm will now have six corners. A sharp corner of that diamond will still be first to touch a line or a plane in 3D, as the diamond grows.

The next figure shows the winning vectors $v^{*}$ in the three important norms.

<!-- page 367 -->

Now we are ready to minimize $\|\boldsymbol{v}\|_{1}$ and $\|\boldsymbol{v}\|_{2}$ and $\|\boldsymbol{v}\|_{\infty}$ with the linear constraint $3\boldsymbol{x}+4\boldsymbol{y}=1$. A picture shows the line and the three minimum points, depending on the choice of norm. We are scaling down the pictures of $\|\boldsymbol{v}\|=1$ until they barely touch the constraint line. The touching points $\boldsymbol{v}^{*}$ are the solutions for the $\ell^{1}$ and $\ell^{2}$ and $\ell^{\infty}$ norms.

![](../images/cee1178432445661484bc302.png)

*Figure 9.8: The solutions $v^{*}$ to the $\ell^{1}$ and $\ell^{2}$ and $\ell^{\infty}$ minimizations. The first is sparse.*

The first figure displays a highly important property of the minimizing solution to the $\ell^{1}$ problem: That solution $v^{*}=\left(0,\frac{1}{4}\right)$ has only one nonzero component. The vector $v^{*}$ is sparse. This is because a diamond touches a line at a sharp point. The line (or a plane like $3x+4y+5z=1$ in three dimensions) contains the vectors that satisfy the constraints Av = b. The diamond expands to meet that plane at the corner $(x,y,z)=\left(0,0,\frac{1}{5}\right)$ of the diamond! And $v^{*}=\left(0,0,\frac{1}{5}\right)$ has two zeros.

The essential point is that the solutions to those $\ell_{1}$ problems are sparse. They have few nonzero components, and those components have meaning. By contrast the least squares solution (using $\ell^{2}$) has many small and non-interesting components in $n$ dimensions. By squaring, those components become very small and hardly affect the $\ell^{2}$ distance.

One final observation: The “$\ell^{0}$ norm” of a vector $v$ counts the number of nonzero components. But this is not a true norm. The points with $\|v\|_{0}=1$ lie on the $x$ axis or $y$ axis—one nonzero component only. The figure for $p=\frac{1}{2}$ on the previous page becomes even more extreme—just a cross or a skeleton along the two axes.

Of course this skeleton is not at all convex. The “zero norm” violates the fundamental requirement that $||2\boldsymbol{v}||=2||\boldsymbol{v}||$. In fact $||2\boldsymbol{v}||_{0}=||\boldsymbol{v}||_{0}=$ number of nonzeros in $\boldsymbol{v}$.

The wonderful observation is that we can find a sparse solution to $Av=b$ by using the $\ell^{1}$ norm. We have “convexified” that $\ell^{0}$ skeleton (which lies only along the axes). We filled out the skeleton to make it convex, and the result was the $\ell^{1}$ diamond.

Summary These vector problems show the importance of the choice of norm. For the matrix problems of Chapter 10, we will again have an important decision—this time for a matrix norm. Convexity will again be a crucial property—tied to the triangle inequality $\|A+B\|\leq\|A\|+\|B\|$ for matrix norms.

<!-- page 368 -->

# Lagrange Multipliers = Derivatives of the Cost

Now we will redo the $\ell^{2}$ problem using Lagrange multipliers, because that idea extends to all “quadratic programs” and even to “convex programs”. You will see how Lagrange multipliers deal with constraints. We want to bring out the meaning of those multipliers $\lambda_{1},\ldots,\lambda_{m}$. After introducing them and using them, it is a big mistake to discard them.

Our first example is in two dimensions. The function $F$ is quadratic. The set $K$ is linear.

Minimize $F(x)=x_{1}^{2}+x_{2}^{2}$ on the line $K:a_{1}x_{1}+a_{2}x_{2}=b$

On the line $K$, we are looking for the point that is nearest to $(0,0)$. The cost $F(x)$ is distance squared. In Figure 9.7, the constraint line was tangent to the circle at the winning point $x^{*}=(x_{1}^{*},x_{2}^{*})$. We discover this from simple calculus, after we bring the constraint equation $a_{1}x_{1}+a_{2}x_{2}=b$ into the function $F=x_{1}^{2}+x_{2}^{2}$.

This was Lagrange's beautiful idea.

Subtract from $F(x)$ an unknown multiplier $\lambda$ times $a_{1}x_{1}+a_{2}x_{2}-b$

$$
\begin{array}{r l r}&{\mathbf{Lagrangian}}&{\boldsymbol{L(x,\lambda)}}={\boldsymbol{F}}(x)-\lambda(a_{1}x_{1}+a_{2}x_{2}-b)\\&{=x_{1}^{2}+x_{2}^{2}-\lambda(a_{1}x_{1}+a_{2}x_{2}-b)}&{(1)}\end{array}
$$

Set the derivatives $\partial L/\partial x_{1}$ and $\partial L/\partial x_{2}$ and $\partial L/\partial\lambda$ to zero.

Solve those three equations for $x_{1},x_{2},\lambda$.

$$
\partial L/\partial x_{1}=2x_{1}-\lambda a_{1}=0\tag{2a}
$$

$$
\partial L/\partial x_{2}=2x_{2}-\lambda a_{2}=0\tag{2b}
$$

$$
\partial L/\partial\lambda=-(a_{1}x_{1}+a_{2}x_{2}-b)=0\text{ (the constraint!)}\tag{2c}
$$

The first equations give $x_{1}=\frac{1}{2}\lambda a_{1}$ and $x_{2}=\frac{1}{2}\lambda a_{2}$. Substitute into $a_{1}x_{1}+a_{2}x_{2}=b$:

$$
\frac{1}{2}\lambda a_{1}^{2}+\frac{1}{2}\lambda a_{2}^{2}=b\text{ and }\lambda=\frac{2b}{a_{1}^{2}+a_{2}^{2}}.\tag{3}
$$

Substituting $\lambda$ into (2a) and (2b) reveals the closest point $(x_{1}^{*},x_{2}^{*})$ and the minimum cost $(x_{1}^{*})^{2}+(x_{2}^{*})^{2}$:

$$
x_{1}^{*}=\frac{1}{2}\lambda a_{1}=\frac{a_{1}b}{a_{1}^{2}+a_{2}^{2}}\quad x_{2}^{*}=\frac{1}{2}\lambda a_{2}=\frac{a_{2}b}{a_{1}^{2}+a_{2}^{2}}\quad(x_{1}^{*})^{2}+(x_{2}^{*})^{2}=\frac{b^{2}}{a_{1}^{2}+a_{2}^{2}}
$$

The derivative of the minimum cost with respect to the constraint level $b$ is the Lagrange multiplier $\lambda$!

$$
\boxed{\frac{d}{db}\left(\frac{b^{2}}{a_{1}^{2}+a_{2}^{2}}\right)=\frac{2b}{a_{1}^{2}+a_{2}^{2}}=\lambda.}\tag{4}
$$

<!-- page 369 -->

# Quadratic Programming with Positive Definite S

We now move that example from the plane $\mathbf{R}^{2}$ to the space $\mathbf{R}^{n}$. Instead of one constraint on $x$ we have $m$ constraints $A^{\mathrm{T}}x=b$. The matrix $A^{\mathrm{T}}$ will be $m$ by $n$. There will be $m$ Lagrange multipliers $\lambda_{1},\ldots,\lambda_{m}$: one for each constraint. The cost function $F(x)=\frac{1}{2}x^{\mathrm{T}}Sx$ allows any symmetric positive definite matrix $S$. Up to now we had $S=I$.

![](../images/3186a6251a24cfa60c8db81d.png)

*Figure 9.9: The constraint line is tangent to the minimum cost circle at the solution $x^{*}$.
In three dimensions the circle and line become a sphere and plane.*

$$
\text{Problem: Minimize}\quad F=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}\quad\text{subject to}\quad\boldsymbol{A}^{\mathrm{T}}\boldsymbol{x}=\boldsymbol{b}.\tag{5}
$$

With $m$ constraints there will be $m$ Lagrange multipliers $\boldsymbol{\lambda}=(\lambda_{1},\ldots,\lambda_{m})$. They build the constraints $A^{\mathrm{T}}\boldsymbol{x}=\boldsymbol{b}$ into the Lagrangian $L(\boldsymbol{x},\boldsymbol{\lambda})=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}-\boldsymbol{\lambda}^{\mathrm{T}}(A^{\mathrm{T}}\boldsymbol{x}-\boldsymbol{b})$. The $n+m$ derivatives of $L$ give $n+m$ equations for a vector $\boldsymbol{x}$ in $\mathbf{R}^{n}$ and $\boldsymbol{\lambda}$ in $\mathbf{R}^{m}$:

$$
\begin{array}{l l}x\text{-derivatives of }L:&Sx-A\lambda=0\\\lambda\text{-derivatives of }L:&A^{\mathrm{T}}x= b\end{array}\tag{6}
$$

The first equations give $x=S^{-1}A\lambda$. Then the second equations give $A^{\mathrm{T}}S^{-1}A\lambda=b$. This determines the optimal multipliers $\lambda^{*}$ and then the optimal $x^{*}=S^{-1}A\lambda^{*}$:

$$
\text{Solution }\lambda^{*},x^{*}\quad\lambda^{*}=(A^{\text{T}}S^{-1}A)^{-1}b\quad x^{*}=S^{-1}A(A^{\text{T}}S^{-1}A)^{-1}b.\tag{7}
$$

Minimum cost $F^{*}=\frac{1}{2}(\boldsymbol{x}^{*})^{\mathrm{T}}S\boldsymbol{x}^{*}=\frac{1}{2}\boldsymbol{b}^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}A^{\mathrm{T}}S^{-1}SS^{-1}A(A^{\mathrm{T}}S^{-1}A)^{-1}\boldsymbol{b}$. This simplifies a lot !

$$
\begin{array}{l}\text{Minimum cost }F^{*}=\frac{1}{2}b^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}b\\\text{Gradient of cost }\frac{\partial F^{*}}{\partial b}=(A^{\mathrm{T}}S^{-1}A)^{-1}b=\lambda^{*}\end{array}\tag{8}
$$

<!-- page 370 -->

This is truly a model problem. Please note that $F(\boldsymbol{x})=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}-\boldsymbol{c}^{\mathrm{T}}\boldsymbol{x}$ can include a linear term, and that some authors reverse $\lambda$ to $-\lambda$. When the constraint changes to $m$ inequalities $A^{\mathrm{T}}\boldsymbol{x}\leq\boldsymbol{b}$, the multipliers become $\lambda_{i}\geq0$ and the problem becomes distinctly harder! A zero component $\lambda_{i}^{*}=0$ in the solution signals that the $i$th constraint $\boldsymbol{a}_{i}^{\mathrm{T}}\boldsymbol{x}\leq b_{i}$ is not active. The minimum of $F$ would be the same without that $i$th constraint.

Here is the “saddle point matrix” or “Karush-Kuhn-Tucker matrix” in (6):

$$
\mathbf{KKT matrix}\qquad K\left[\begin{array}{c}x\\-\lambda\end{array}\right]=\left[\begin{array}{cc}S&A\\A^{\mathrm{T}}&0\end{array}\right]\left[\begin{array}{c}x\\-\lambda\end{array}\right]=\left[\begin{array}{c}0\\b\end{array}\right].\tag{9}
$$

That symmetric matrix $K$ is not positive definite or negative definite. Suppose you multiply the first block row $[S\ A]$ by $A^{\mathrm{T}}S^{-1}$ to get $[A^{\mathrm{T}}\ A^{\mathrm{T}}S^{-1}A]$. Subtract from the second block row to see a zero block:

$$
\left[\begin{array}{cc}S&A\\0&-A^{\mathrm{T}}S^{-1}A\end{array}\right]\left[\begin{array}{c}x\\-\lambda\end{array}\right]=\left[\begin{array}{c}0\\b\end{array}\right].\tag{10}
$$

This is just elimination on the 2 by 2 block matrix $K$. That new block in the 2, 2 position is called the Schur complement (named after the greatest linear algebraist of all time).

We reached the same equation $A^{\mathrm{T}}S^{-1}A\lambda=b$ as before. Elimination is simply an organized way to solve linear equations. The first $n$ pivots were positive because $S$ is positive definite. Now there will be $m$ negative pivots because $-A^{\mathrm{T}}S^{-1}A$ is negative definite. This is the unmistakable sign of a saddle point in the Lagrangian $L(x,\lambda)$. That function $L=\frac{1}{5}x^{\mathrm{T}}Sx-\lambda^{\mathrm{T}}(A^{\mathrm{T}}x-b)$ is convex in $x$ and concave in $\lambda$!

That function $L=\frac{1}{2}\boldsymbol{x}^{\top}S\boldsymbol{x}-\boldsymbol{\lambda}^{\top}(A^{\top}\boldsymbol{x}-\boldsymbol{b})$ is convex in $\boldsymbol{x}$ and concave in $\boldsymbol{\lambda}$ !

# Minimax = Maximin

There is more to learn from this problem. The $x$-derivative and the $\lambda$-derivative of $L$ were set to zero in equation (6). We solved those two equations for $x^{*}$ and $\lambda^{*}$. That pair $(x^{*},\lambda^{*})$ is a saddle point of $L=\frac{1}{2}x^{\mathrm{T}}Sx-\lambda^{\mathrm{T}}(A^{\mathrm{T}}x-b)$. By solving (6) we found the minimum cost and its derivative in (8).

Suppose we separate this into two problems: a minimum and a maximum problem. First minimize $L(\boldsymbol{x},\boldsymbol{\lambda})$ for each fixed $\lambda$. The minimizing $\boldsymbol{x}^{*}$ depends on $\boldsymbol{\lambda}$. Then find the $\boldsymbol{\lambda}^{*}$ that maximizes $L(\boldsymbol{x}^{*}(\boldsymbol{\lambda}),\boldsymbol{\lambda})$.

Minimize $L$ at $x^{*}=S^{-1}A\lambda$ At that point $x^{*}$, $\min L=-\frac{1}{2}\lambda^{\mathrm{T}}A^{\mathrm{T}}S^{-1}A\lambda+\lambda^{\mathrm{T}}b$
Maximize that minimum $\lambda^{*}=(A^{\mathrm{T}}S^{-1}A)^{-1}b$ gives $L=\frac{1}{2}b^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}b$

$$
\max_{\lambda}\min_{x}L=\frac{1}{2}b^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}b
$$

This maximin was $x$ first and $\lambda$ second. The reverse order is minimax: $\lambda$ first, $x$ second.

The maximum over $\lambda$ of $L(\boldsymbol{x},\lambda)=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}-\lambda^{\mathrm{T}}(A^{\mathrm{T}}\boldsymbol{x}-\boldsymbol{b})$ is $\left\{\begin{array}{l}+\infty\text{ if }A^{\mathrm{T}}\boldsymbol{x}\neq\boldsymbol{b}\\\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}\text{ if }A^{\mathrm{T}}\boldsymbol{x}=\boldsymbol{b}\end{array}\right.$

<!-- page 371 -->

The minimum over $x$ of that maximum over $\lambda$ is our same answer $\frac{1}{2}b^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}b$.

$$
\min_{x}\max_{\lambda}L=\frac{1}{2}b^{\mathrm{T}}(A^{\mathrm{T}}S^{-1}A)^{-1}b
$$

At the saddle point $(x^{*},\lambda^{*})$ we have $\frac{\partial L}{\partial x}=\frac{\partial L}{\partial\lambda}=0$ and $\max_{\lambda}\min_{x}L=\min_{x}\max_{\lambda}L$.

# Quadratic Programming: General Case

Now we have reached a dominant problem in applied and computational optimization. The quantity to minimize is still a quadratic starting with $\frac{1}{2}x^{\mathrm{T}}Sx$. The constraints to satisfy are still linear. The difference is that $S$ may be only semidefinite and some or all of the constraints may be inequalities.

In this case the Lagrange multipliers also obey linear inequalities ! Normally, either the constraint on $x$ or the constraint on $\lambda$ turns out to be tight (meaning that equality holds). The difficulty is : We don’t know which of those inequalities is the tight one. And even just 10 constraint pairs would lead to $2^{10}$ configurations of $(\lambda=0)$ or $(\lambda>0)$. We cannot try all of those 1024 possibilities. We won’t have to, if we depend properly on linear algebra.

Our reference for this topic is the excellent textbook “Numerical Optimization” by Wright and Nocedal. Here is the basic problem of quadratic programming:

$$
\begin{align*}\text{Minimize}&q(x)=\frac{1}{2}x^{\mathrm{T}}Sx+x^{\mathrm{T}}c\\\text{subject to}&a_{i}^{\mathrm{T}}x=b_{i}\quad i=1\text{ to }m\\&a_{j}^{\mathrm{T}}x\geq c_{j}\quad j=1\text{ to }p\end{align*}\tag{equations) (inequalities}
$$

<table><tr><td>Minimize</td><td>q(x) = $\frac{1}{2}x^{T}Sx+x^{T}c$</td><td></td><td></td></tr><tr><td>subject to</td><td>$a_{i}^{T}x=b_{i}$</td><td>i = 1 to m</td><td>(equations)</td></tr><tr><td></td><td>$a_{j}^{T}x\geq c_{j}$</td><td>j = 1 to p</td><td>(inequalities)</td></tr></table>

The problem is convex if $S=S^{\mathrm{T}}$ is positive semidefinite, as we assume. Nonconvex problems could have several local minima.

Start with only equality constraints $A\boldsymbol{x}=\boldsymbol{b}$ and no inequalities. Introduce Lagrange multipliers $\lambda_{1}$ to $\lambda_{m}$ as before, for those $m$ constraints on $\boldsymbol{x}$ :

The “Lagrangian” is $L=\frac{1}{2}x^{\mathrm{T}}Sx+x^{\mathrm{T}}c-\lambda^{\mathrm{T}}(Ax-b)$.

Its $x$ derivatives give $Sx^{*}+c-A^{\mathrm{T}}\lambda^{*}=0$.

Its $\lambda$ derivatives give $Ax^{*}=b$ (reproducing the constraints)

As before, those equations yield the KKT matrix. This is the central matrix of constrained optimization: size $n+m$:

$$
K\begin{bmatrix}x^{*}\\-\lambda^{*}\end{bmatrix}=\begin{bmatrix}S&A^{T}\\A&0\end{bmatrix}\begin{bmatrix}x^{*}\\-\lambda^{*}\end{bmatrix}=\begin{bmatrix}-c\\b\end{bmatrix}\tag{11}
$$

Notice that many authors define the problem so that $-A^{T}$ replaces $A^{T}$ in the matrix equation. Wright and Nocedal show how a simple restatement of the problem leads to the symmetric (but not positive definite or even semidefinite!) KKT matrix in (11).

<!-- page 372 -->

Crucial question : When is the KKT matrix invertible ? We can certainly assume that $A$ has full rank $m$—the constraints are independent. Then we see an easy case that assumes all independent columns in $K$:

# If $S$ is positive definite, then $K$ is invertible.

But now $S$ might be only semidefinite! In that case $S$ needs help from $A$, to make those first $n$ columns of $K$ independent. Here is the key condition that allows $A$ to give full support to $S$—making $K$ invertible even if $S$ is not:

# If the columns of $N$ are a basis for the nullspace of $A$, then

the reduced matrix $N^{T}SN$ must be positive definite for $K$ to be invertible.

Note that $N$ has $n-m$ columns, so $N^{\text{T}}SN$ has size $n-m$. The assistance from $A$ is producing independence of the first $n$ columns of $K$, when $S$ by itself has dependent columns. Here is the proof.

Suppose the KKT matrix is not invertible: $\left[\begin{array}{cc}S&A^{\mathrm{T}}\\A&0\end{array}\right]\left[\begin{array}{c}w\\v\end{array}\right]=\left[\begin{array}{c}0\\0\end{array}\right]$.

Then $Aw=0$. So $w=Ny$ for some $y$:

$$
0=\begin{bmatrix}\boldsymbol{w}\\\boldsymbol{v}\end{bmatrix}^{\mathrm{T}}\begin{bmatrix}S&A^{\mathrm{T}}\\A&0\end{bmatrix}\begin{bmatrix}\boldsymbol{w}\\\boldsymbol{v}\end{bmatrix}=\boldsymbol{w}^{\mathrm{T}}S\boldsymbol{w}=\boldsymbol{y}^{\mathrm{T}}N^{\mathrm{T}}S\boldsymbol{N}\boldsymbol{y}.
$$

This proves : If $K$ is not invertible then $N^{T}SN$ is not positive definite. Some vector $w\neq0$ is in the nullspace of both $S$ and $A$.

In the good case, when the KKT matrix is invertible, how should we solve equation (11) for the optimal $x$ and $\lambda$? This is a numerical question. The easy choice is elimination, with row exchanges to avoid small pivots. But row exchanges will ruin the symmetry of $K$. (Symmetry normally makes elimination go twice as fast, because we only need half of the matrix.) Wright and Nocedal develop stable algorithms that find $x$ and $\lambda$ quickly.

# Inequality Constraints

Finally we come to problems with $p$ inequalities $a_{j}^{\mathrm{T}}x\geq c_{j}$ in addition to the $m$ equality constraints $a_{i}^{\mathrm{T}}x=b_{i}$. Here at the start is the crucial question: Which of those $p$ inequalities are “active” at the optimal solution $x^{*}$ of the problem ? If we knew that “active set” in advance, we could turn those inequalities into equations—and just ignore the “inactive” inequalities. But we don’t know active from inactive until we solve the problem.

Here is a rough description of a successful active set method.

As we solve the problem, we have a “working set” of equality constraints at each step. If our current solution $x_{k}$ does not minimize the quadratic for this working set problem, we temporarily ignore all constraints outside the working set and solve that subproblem. Now move as far as possible toward that solution, until running into a “blocking constraint”. Add that constraint to the new working set and solve again.

Wright and Nocedal turn that rough idea into a very useful active set algorithm. The final working set is the correct active set of constraints that become equalities at the optimal $x^{*}$. When we describe the simplex method for linear programming, you will see a similar idea. Each step moves in a cost-reducing direction until it hits a new constraint.

<!-- page 373 -->

# Dual Problems in Science and Engineering

Minimizing a quadratic $\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}$ with a linear constraint $A^{\mathrm{T}}\boldsymbol{x}=\boldsymbol{b}$ is not just an abstract exercise. It is the central problem in physical applied mathematics—when a linear differential equation is made discrete. Here are two major examples in engineering.

1 Network equations for electrical circuits

Unknowns : Voltages at nodes, currents along edges

Equations : Kirchhoff's Laws (balance of currents at each node)

Constraint : Ohm's Law (current proportional to voltage drop)

Matrices : $A^{T}S^{-1}A$ is the conductance matrix.

2 Finite element method for structures

Unknowns : Displacements at nodes, stresses in the structure

Equations: Balance of forces at each node

Constraint : Stress-strain relations (Hooke's Law for a spring)

Matrices : $A^{T}S^{-1}A$ is the stiffness matrix.

The full list would extend to every field of engineering. For stable problems, the stiffness matrix and the conductance matrix are symmetric positive definite. Normally the constraints are equations and not inequalities. Then mathematics offers three approaches to the modeling of the physical problem:

(i) Linear equations with the stiffness matrix or conductance matrix $A^{T}S^{-1}A$

(ii) Minimization with currents or stresses as the unknowns $x$

(iii) Maximization with voltages or displacements as the unknowns $\lambda$

In the end, the linear equations (i) are the popular choice. We reduce equation (9) to equation (10). Those network equations account for Kirchhoff and Ohm together. The structure equations account for force balance and elastic properties of the material. All electrical and mechanical laws are built into the final system with $A^{T}S^{-1}A$.

For problems of fluid flow, that system of equations is often in its saddle point form. The unknowns $x$ and $\lambda$ are velocities and pressures. The numerical analysis is well described in Finite Elements and Fast Iterative Solvers by Elman, Silvester, and Wathen.

For network equations and finite element equations leading to conductance matrices and stiffness matrices $A^{T}CA$, one reference is my textbook on Computational Science and Engineering. The video lectures for Math 18.085 are on OpenCourseWare ocw.mit.edu.

In statistics and least squares (linear regression), the matrix $A^{T}\Sigma^{-1}A$ includes $\Sigma$ = covariance matrix. We divide by variances $\sigma^{2}$ to whiten the noise : $\Sigma=I$.

For nonlinear problems, the energy is no longer a quadratic $\frac{1}{2}\mathbf{x}^{\mathrm{T}}S\mathbf{x}$. Geometric nonlinearities appear in the matrix $A$. Material nonlinearities (usually simpler) appear in the matrix $S$. Large displacements and large stresses are a typical source of nonlinearity.

<!-- page 374 -->

# Problem Set 9.3

1 For $v=(x,y)$ on the constraint line $3x+4y=1$, find the point $v_{p}^{*}=(x_{p}^{*},y_{p}^{*})$ that minimizes $||v||^{p}=|x|^{p}+|y|^{p}$. As $p$ increases from $p=1$ to $p=\infty$, that point $v_{p}^{*}$ should move down the line from $v_{1}^{*}=\left(0,\frac{1}{4}\right)$ to $v_{\infty}^{*}=\left(\frac{1}{7},\frac{1}{7}\right)$.

2 “The triangle inequality $\|v+w\|\leq\|v\|+\|w\|$ is satisfied when the unit ball $\|v\|\leq1$ has a convex shape”—and not otherwise. This means that between any two points $v_{1},v_{2}$ in the ball where $\|v\|\leq1$, the straight line must stay in the ball. Connect this convexity requirement to the triangle inequality.

3 Minimize $F(\boldsymbol{x})=\frac{1}{2}\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}=\frac{1}{2}x_{1}^{2}+2x_{2}^{2}$ subject to $A^{\mathrm{T}}\boldsymbol{x}=x_{1}+3x_{2}=b$.

(a) What is the Lagrangian $L(\boldsymbol{x},\lambda)$ for this problem?

(b) Find and solve for $x^{*}$ and $\lambda^{*}$ the 3 equations “derivative of L = zero”.

(c) Draw Figure 9.7 for this problem with constraint line tangent to cost circle.

(d) Verify that the derivative of the minimum cost is $\partial F^{*}/\partial b=\lambda^{*}$.

4 Minimize $F(\boldsymbol{x})=\frac{1}{2}\left(x_{1}^{2}+4x_{2}^{2}\right)$ subject to $2x_{1}+x_{2}=5$. Find and solve the three equations $\partial L/\partial x_{1}=0$ and $\partial L/\partial x_{2}=0$ and $\partial L/\partial\lambda=0$. Draw the constraint line $2x_{1}+x_{2}=5$ tangent to the ellipse $\frac{1}{2}\left(x_{1}^{2}+4x_{2}^{2}\right)=F_{\min}$ at the minimum $(x_{1}^{*},x_{2}^{*})$.

5 The saddle point matrix $K$ in equation (9) reduces to $U$ by elimination. How many positive pivots for $K$? How many positive eigenvalues for $K$?

$$
K=\begin{bmatrix}S&A\\A^{\mathrm{T}}&0\end{bmatrix}=\begin{bmatrix}1&0&1\\0&4&3\\1&3&0\end{bmatrix}\to U=\begin{bmatrix}S&A\\0&-A^{\mathrm{T}}S^{-1}A\end{bmatrix}
$$

6 For any invertible symmetric matrix $S$, the number of positive pivots equals the number of positive eigenvalues. The pivots appear in $S=LDL^{T}$ (triangular $L$) The eigenvalues appear in $S=Q\Lambda Q^{T}$ (orthogonal $Q$). A nice proof sends $L$ and $D$ to $Q$ and $\Lambda$. The eigenvalues don't cross zero: The same signs in $D$ and $\Lambda$.

Prove this “Law of Inertia” for any 2 by 2 invertible symmetric matrix $S$: $S$ has 0 or 1 or 2 positive eigenvalues when it has 0 or 1 or 2 positive pivots.

1. Take the determinant of $LDL^{T}=Q\Lambda Q^{T}$ to show that $\det D$ and $\det\Lambda$ have the same sign. If the determinant is negative then S has _ positive eigenvalue in $\Lambda$ and _ positive pivot in D.

2. If the determinant is positive, $S$ could be positive definite or negative definite. Show that both pivots of $S$ are positive when both eigenvalues are positive.

7 Find the minimum value of $F(\boldsymbol{x})=\frac{1}{2}(x_{1}^{2}+x_{2}^{2}+x_{3}^{2})$ with one constraint $x_{1}+x_{2}+x_{3}=3$ and then with an additional constraint $x_{1}+2x_{2}+3x_{3}=12$. The first minimum value should be less than the second minimum value: Why? The two problems have a _ and _ tangent to a sphere in $\mathbf{R}^{3}$.

8 Describe the points $x=\begin{bmatrix}x_{1}&x_{2}\end{bmatrix}^{\mathrm{T}}$ in the square $|x_{1}|\leq1,|x_{2}|\leq1$ by a system $Ax\leq b$ of linear inequalities. The problem is to find A and b.

<!-- page 375 -->

# 9.4 Linear Programming, Game Theory, and Duality

This section is about piecewise linear optimization problems—not quadratics. The standard LP problem has linear cost $c^{T}x$ (to be minimized). It has linear constraints $Ax=b$. And it requires $x\geq0$ (every component has $x_{k}\geq0$). It is those inequalities that make life interesting. My favorite is the max flow / min cut problem coming below.

An inequality constraint $x_{k}\geq0$ has two states—active and inactive. If the minimizing solution ends up with $x_{k}^{*}>0$, then that requirement was inactive—it didn’t change anything. Its Lagrange multiplier will have $\lambda_{k}^{*}=0$. The minimum cost is not affected by that constraint on $x_{k}$. But if the constraint $x_{k}\geq0$ actively forces the best $x^{*}$ to have $x_{k}^{*}=0$, then the multiplier will have $\lambda_{k}^{*}>0$. So the optimality condition is $x_{k}^{*}\lambda_{k}^{*}=0$ for each $k$.

Our approach here will be to see the “duality” between a minimum problem and a maximum problem—two linear programs that are solved at the same time. Dantzig invented the simplex algorithm to find the optimal solution.

One more point about linear programming. It solves all 2-person zero sum games. Profit to one player is loss to the other player. The game begins with a payoff matrix $A$, and the rules are simple. At every step, player $R$ chooses a row of $A$ and player $C$ chooses a column. Usually not the same choices every turn—a mixed strategy tends to be better. Then $R$ pays $C$ the number in that row and column of $A$.

The best strategies $x$ and $y$ (min for $R$, max for $C$) give a saddle point of $x^{\mathrm{T}}Ay$. Three person games (like Jeopardy!) are another world entirely, much more difficult.

# Linear Programming

Linear programming starts with a cost vector $c=(c_{1},\ldots,c_{n})$. The problem is to minimize the cost $F(\boldsymbol{x})=c_{1}x_{1}+\cdots+c_{n}x_{n}=\boldsymbol{c}^{\mathrm{T}}\boldsymbol{x}$. The constraints are $m$ linear equations $A\boldsymbol{x}=\boldsymbol{b}$ and $n$ inequalities $x_{1}\geq0,\ldots,x_{n}\geq0$. We just write $\boldsymbol{x}\geq0$ to include all $n$ components:

Linear Program

$$
\textbf{Minimize }c^{\mathrm{T}}x\text{ subject to }Ax=b\text{ and }x\geq0\tag{1}
$$

If $A$ is 1 by 3, $Ax=b$ gives a plane like $x_{1}+x_{2}+2x_{3}=4$ in 3-dimensional space. That plane will be chopped off by the constraints $x_{1}\geq0,x_{2}\geq0,x_{3}\geq0$. This leaves a triangle on a plane, with corners at $(x_{1},x_{2},x_{3})=(4,0,0)$ and $(0,4,0)$ and $(0,0,2)$. Our problem is to find the point $x^{*}$ in this triangle $K$ that minimizes the cost $c^{\mathrm{T}}x$.

Because the cost is linear, its minimum is reached at a corner of $K$. Linear programming has to find that minimum cost corner $x^{*}$. Computing all corners is exponentially impractical when $m$ and $n$ are large. So Dantzig's simplex method finds one starting corner that satisfies $Ax=b$ and $x\geq0$. Then it moves along an edge of the triangle $K$ to another (lower cost) corner. The cost $c^{\mathrm{T}}x$ drops at every step.

It is a linear algebra problem to find the steepest edge and the next corner (where that edge ends). The simplex method repeats this step many times, from corner to corner.

New starting corner, new steepest edge, new lower cost corner in the simplex method. Each step reduces the cost $c^{\mathrm{T}}x$. The method stops when the corner has minimum cost.

<!-- page 376 -->

Our first interest is to identify the dual problem—a maximum problem for $\boldsymbol{y}$ in $\mathbf{R}^{m}$. It is standard to use $\boldsymbol{y}$ instead of $\boldsymbol{\lambda}$ for the dual unknowns—the Lagrange multipliers.

Dual Problem

$$
\text{Maximize}\quad y^{\text{T}}b\quad\text{subject to}\quad A^{\text{T}}y\leq c.\tag{2}
$$

This is another linear program for the simplex method to solve. It has the same inputs $A$, $b$, $c$ as before. When the matrix $A$ is $m$ by $n$, the matrix $A^{\mathrm{T}}$ is $n$ by $m$. So $A^{\mathrm{T}}\boldsymbol{y}\leq c$ has $n$ constraints. A beautiful fact : $\boldsymbol{y}^{\mathrm{T}}\boldsymbol{b}$ in the maximum problem is never larger than $c^{\mathrm{T}}\boldsymbol{x}$ in the minimum problem. Maximum of $\boldsymbol{y}^{\mathrm{T}}\boldsymbol{b}$ in $(2)\leq$ minimum of $c^{\mathrm{T}}\boldsymbol{x}$ in (1)

$$
\textbf{Weak duality}\quad y^{\text{T}}b=y^{\text{T}}(Ax)=(A^{\text{T}}y)^{\text{T}}x\leq c^{\text{T}}x\tag{3}
$$

Maximizing pushes $y^{\text{T}}b$ upward. Minimizing pushes $c^{\text{T}}x$ downward. The great duality theorem (the minimax theorem) says that they meet at the best $x^{*}$ and the best $y^{*}$.

Duality The maximum of $y^{\mathrm{T}}b$ in (2) equals the minimum of $c^{\mathrm{T}}x$ in (1).

The simplex method will solve both problems at once. For many years that method had no competition. Now this has changed. Newer algorithms go directly through the set of allowed $x$'s instead of traveling around its edges (from corner to corner). Interior point methods are competitive because they can use calculus to achieve steepest descent.
The situation right now is that either method could win—along the edges or inside.

# Key points about linear programming and the simplex method

1. The set of vectors with $Ax=b$ is chopped off by the planes $x_{i}\geq0$.

2. The minimum cost $c^{\mathrm{T}}x$ occurs at a corner of that feasible set $K$.

3. The simplex method travels from corner to corner on the boundary of K.

4. It stops at the best corner, where all outgoing edges increase the cost $c^{T}x$.

# An Example is Online

This book’s website math.mit.edu/linearalgebra develops an example: A Ph.D and a friend and a computer charge only $5, $3, $8 for each hour of homework help, to solve 4 hard problems. They work $x_{1},x_{2},x_{3}$ hours and they solve 1, 1, 2 problems per hour.

Minimize cost $c^{T}x=5x_{1}+3x_{2}+8x_{3}$ with $x\geq0$ and $Ax=x_{1}+x_{2}+2x_{3}=4$ problems.
The plane $Ax=4$ cuts the $x_{1},x_{2},x_{3}$ axes at the corners $(4,0,0)$ and $(0,4,0)$ and $(0,0,2)$: all by Ph.D or all by friend or all by computer. One of those corners is the optimal solution !
In this small example you can find the cost of all three corners. In a realistic problem, the simplex method moves to a lower cost corner as one $x_{i}$ drops to zero and another $x_{i}$ increases from zero. Duality holds at the eventual winning corner.

<!-- page 377 -->

# Max Flow-Min Cut

Here is a special linear program. The matrix $A$ will be the incidence matrix of a graph. The equation $A^{T}y=0$ means that flow in equals flow out at every node. Each edge of the graph has a capacity constraint $M_{j}$—which the flow $y_{j}$ along that edge cannot exceed.

The maximum problem sends the greatest possible flow from the source node $s$ to the sink node $t$. This flow is returned from $t$ to $s$ on a special edge with unlimited capacity—drawn on the next page. The constraints on $\boldsymbol{y}$ are Kirchhoff's Current Law $A^{T}\boldsymbol{y}=0$ and the capacity bounds $|y_{j}|\leq M_{j}$ on each edge of the graph. The beauty of this example is that you can solve it by common sense (for a small graph). In the process, you discover and solve the dual minimum problem, which finds the “mincut” of smallest capacity.

![](../images/7fc12dde44d01eee57bcfedf.png)

*3 cuts : capacity 17 15 14 = capacity of the min cut*

Maximize the flow $M$ from source $s$ to sink $t$ (and back). The capacity $M_{j}$ is shown on every edge

*Figure 9.10: The max flow $M$ is bounded by the capacity of any cut (dotted line). By duality, the capacity of the minimum cut equals the maximum flow: Here $M=14$.*

Begin by sending flow out of the source. The three edges going out from $s$ have capacity $7+2+8=17$. Is there a tighter bound than $M\leq17$?

Yes, a cut through the three middle edges only has capacity $6+4+5=15$. Therefore 17 cannot reach the sink. Is there a tighter bound than $M\leq15$?

Yes, a cut through five later edges only has capacity $3+2+4+3+2=14$. The total flow $M$ cannot exceed 14. Is that flow of 14 achievable and is this the tightest cut?
Yes, 14 is the min cut (it is an $\ell^{1}$ problem!). By duality 14 is also the max flow.

Wikipedia shows a list of faster and faster algorithms to solve this important problem. It has many applications. If the capacities $M_{j}$ are integers, the optimal flows $y_{j}$ are integers. Normally integer programs are extra difficult, but not here.

A special max flow problem has all capacities $M_{j}=1$ or 0. The graph is bipartite (all edges go from a node in part 1 down to a node in part 2). We are matching people in part 1 to jobs in part 2 (at most one person per job and one job per person). Then the maximum matching is $M=\max$ flow in the graph $=\max$ number of matchings.

![](../images/6a4298ed1d91f6f2f7b12521.png)

This bipartite graph allows a perfect matching: $M=5$. Remove the edge from 2 down to 1. Now only $M=4$ assignments are possible, because 2 and 5 will only be qualified for job 5.

For bipartite graphs, max flow = min cut is König's theorem and Hall's marriage theorem.

<!-- page 378 -->

# Two Person Games

Games with three or more players are very difficult to solve. Groups of players can combine against the others, and those alliances are unstable. New teams will often form. It took John Nash to make good progress, leading to his Nobel Prize (in economics !). But two-person zero-sum games were completely solved by von Neumann. We will see their close connection to linear programming and duality. Here are the rules.

The players are $R$ and $C$. There is a payoff matrix $A$. At every turn, player $R$ chooses a row of $A$ and player $C$ chooses a column. The number in that row and column of $A$ is the payoff from $R$ to $C$. Then $R$ and $C$ take another turn.

$R$ wants to minimize the payoff and $C$ wants to maximize. Here is a very small payoff matrix. It has two rows for $R$ to choose and three columns for $C$:

![](../images/b7bf93306e5d60bfabc2dc5d.png)

C likes those large numbers in column 3. R sees that the smallest number in that column is 2 (in row 1). Both players have no reason to move from this simple strategy of column 3 for C and row 1 for R. The payoff from R to C is 2 on every turn.

# 2 is smallest in its column and largest in its row

This is a saddle point. $C$ cannot expect to win more than 2. $R$ cannot expect to lose less than 2. The optimal strategies $x^{*}$ and $y^{*}$ are clear: row 1 for $R$ and column 3 for $C$.
But a change in column 3 will require new thinking by both players.

New payoff matrix

$$
\begin{array}{c}\hline y_{1}&y_{2}&y_{3}\\x_{1}&\mathbf{1}&\mathbf{0}&\mathbf{4}\\x_{2}&\mathbf{3}&-\mathbf{1}&\mathbf{2}\end{array}
$$

R likes those small and favorable numbers in column 2. But C will never choose that column. Column 3 looks best (biggest) for C, and R should counter by choosing row 2 (to avoid paying 4). But then column 1 becomes better than column 3 for C, because winning 3 in column 1 is better than winning 2.

You are seeing that $C$ still wants column 3 but must go sometimes to column 1. Also $R$ must have a mixed strategy: choose rows 1 and 2 with probabilities $x_{1}$ and $x_{2}$. The choice at each turn must be unpredictable, or the other player will take advantage. So the decision for $R$ is two probabilities $x_{1}\geq0$ and $x_{2}\geq0$ that add to $x_{1}+x_{2}=1$.

$$
\begin{array}{r|c|c}\text{row 1}&1&0&4\\\text{row 2}&3&-1&2\\x_{1}(\text{row 1})+x_{2}(\text{row 2})&x_{1}+3x_{2}&-x_{2}&4x_{1}+2x_{2}\end{array}
$$

R will choose fractions $x_{1}$ and $x_{2}$ to make the worst (largest) payoff as small as possible. Remembering $x_{2}=1-x_{1}$, this will happen when the two largest payoffs are equal:

<!-- page 379 -->

$$
$x_{1}+3x_{2}=4x_{1}+2x_{2}$ means $x_{1}+3(1-x_{1})=4x_{1}+2(1-x_{1})$.
$$

That equation gives $x_{1}^{*}=\frac{1}{4}$ and $x_{2}^{*}=\frac{3}{4}$. The new mixed row is 2.5, -.75, 2.5. Similarly C will choose columns 1, 2, 3 with probabilities $y_{1},y_{2},y_{3}$. Again they add to 1. That mixed strategy combines the three original columns into a new column for C.

*column 1 column 2 column 3 mix 1, 2, 3*

<table><tr><td>column 1</td><td>column 2</td><td>column 3</td><td>mix 1,2,3</td></tr><tr><td>1</td><td>0</td><td>4</td><td>$y_{1}+4y_{3}$</td></tr><tr><td>3</td><td>-1</td><td>2</td><td>$3y_{1}-y_{2}+2y_{3}$</td></tr></table>

C will choose the fractions $y_{1}+y_{2}+y_{3}=1$ to make the worst (smallest) payoff as large as possible. That happens when $y_{2}=0$ and $y_{3}=1-y_{1}$. The two mixed payoffs are equal:

$$
y_{1}+4(1-y_{1})=3y_{1}+2(1-y_{1})\quad\text{gives}\quad-3y_{1}+4=y_{1}+2\quad\text{and}\quad\boldsymbol{y}_{1}^{*}=\boldsymbol{y}_{3}^{*}=\frac{1}{2}.
$$

The new mixed column has 2.5 in both components. These optimal strategies identify 2.5 as the value of the game. With the mixed strategy $x_{1}^{*}=\frac{1}{4}$ and $x_{2}^{*}=\frac{3}{4}$, Player $R$ can guarantee to pay no more than 2.5. Player $C$ can guarantee to receive no less than 2.5. We have found the saddle point (best mixed strategies), with payoff = 2.5 both ways.

Von Neumann's minimax theorem for games gives a solution for every payoff matrix. It is equivalent to the duality theorem $\min c^{\mathrm{T}}x=maxy^{\mathrm{T}}b$ for linear programming.

# Semidefinite Programming (SDP)

The cost to minimize is still $c^{\mathrm{T}}\boldsymbol{x}$: linear cost. But now the constraints on $\boldsymbol{x}$ involve symmetric matrices $S$. We are given $S_{0}$ to $S_{n}$ and $S(\boldsymbol{x})=S_{0}+x_{1}S_{1}+\cdots+x_{n}S_{n}$ is required to be positive semidefinite (or definite). Fortunately this is a convex set of $\boldsymbol{x}$'s—the average of two semidefinite matrices is semidefinite. (Just average the two energies $\boldsymbol{v}^{\mathrm{T}}S\boldsymbol{v}\geq0$.)
Now the set of allowed $\boldsymbol{x}$'s could have curved sides instead of flat sides :

$S_{0}+x_{1}S_{1}+x_{2}S_{2}=\begin{bmatrix}x_{1}&1\\1&x_{2}\end{bmatrix}$ is positive semidefinite when $x_{1}\geq0$ and $x_{1}x_{2}\geq1$.

Minimizing the maximum eigenvalue of $S(\boldsymbol{x})$ is also included with an extra variable $t$:

Minimize $t$ so that $tI-S(x)$ is positive semidefinite.

For those and most semidefinite problems, interior-point methods are the best. Essentially we are solving a least squares problem at each iteration—usually 5 to 50 iterations.

As in linear programming, there is a dual problem (a maximization). The value of this dual is never above the value $c^{\mathrm{T}}x$ of the original. When we maximize in the dual and minimize $c^{\mathrm{T}}x$ in the primal, we hope to make those answers equal. But this might not happen for semidefinite programs with matrix inequalities.

SDP gives a solution method for matrix problems that previously looked too difficult.

<!-- page 380 -->

# Problem Set 9.4

1 Is the constraint $x\geq0$ needed in equation (3) for weak duality? Is the inequality $A^{\mathrm{T}}y\leq c$ already enough to prove that $(A^{\mathrm{T}}y)^{\mathrm{T}}x\leq c^{\mathrm{T}}x$? I don't think so.

2 Suppose the constraints are $x_{1}+2x_{2}+2x_{3}=4$ and $x_{1}\geq0,x_{2}\geq0,x_{3}\geq0$. Find the three corners of this triangle in $\mathbf{R}^{3}$. Which corner minimizes the cost $c^{\mathrm{T}}\boldsymbol{x}=5x_{1}+3x_{2}+8x_{3}$?

3 What maximum problem for $y$ is the dual to Problem 2? One constraint in the primal problem means one unknown $y$ in the dual problem. Solve this dual problem.

4 Suppose the constraints are $x\geq0$ and $x_{1}+2x_{3}+x_{4}=4$ and $x_{2}+x_{3}-x_{4}=2$. Two equality constraints on four unknowns, so a corner like $x=(0,6,0,4)$ has 4-2=2 zeros. Find another corner with $x=(x_{1},x_{2},0,0)$ and show that it costs more than the first corner.

5 Find the optimal (minimizing) strategy for $R$ to choose rows. Find the optimal (maximizing) strategy for $C$ to choose columns. What is the payoff from $R$ to $C$ in each game, at this optimal minimax point $x^{*}$, $y^{*}$?

$$
\begin{array}{ccc}\text{Payoff}&\left[\begin{array}{cc}1&2\\4&8\end{array}\right]&\left[\begin{array}{cc}1&4\\8&2\end{array}\right]\end{array}
$$

6 If $A^{\mathrm{T}}=-A$ (antisymmetric payoff matrix), why is this a fair game for $R$ and $C$ with minimax payoff equal to zero?

7 Suppose the payoff matrix is a diagonal matrix $\Sigma$ with entries $\sigma_{1}>\sigma_{2}>\ldots>\sigma_{n}$. What strategies are optimal for player $R$ and player $C$?

8 Convert $\|(x_{1},x_{2},x_{3})\|_{1}\leq2$ in the $\ell^{1}$ norm to eight linear inequalities $Ax\leq b$. The constraint $\|x\|\leq2$ in the $\ell^{\infty}$ norm also produces eight linear inequalities.

9 In the $\ell^{2}$ norm, $\|\boldsymbol{x}\|\leq2$ is a quadratic inequality $x_{1}^{2}+x_{2}^{2}+x_{3}^{2}\leq4$. But in semidefinite programming (SDP) this becomes one matrix inequality $\boldsymbol{X}\boldsymbol{X}^{\mathrm{T}}\leq4I$. Why is this constraint $\boldsymbol{X}\boldsymbol{X}^{\mathrm{T}}\leq4I$ equivalent to $\boldsymbol{x}^{\mathrm{T}}\boldsymbol{x}\leq4$?

10 Suppose the constraints on $x_{1},\ldots,x_{n}$ are $Ax\leq b$ and $x\geq0$ (every $x_{i}\geq0$). If two vectors $x$ and $X$ satisfy these constraints, show that their midpoint $M=\frac{1}{2}x+\frac{1}{2}X$ satisfies the constraints. The constraint set $K$ is convex.

Note Duality offers an important option: Solve the primal or the dual. That applies to optimization in machine learning.
