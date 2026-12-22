<!-- 来源: linear-algebra-strang.pdf | PDF 页: 319-345 | 第 8 章 线性变换（印刷页 308–334） | engine: OXR API -->

<!-- page 319 -->

# Chapter 8

# Linear Transformations

8.1 The Idea of a Linear Transformation

8.2 The Matrix of a Linear Transformation

8.3 The Search for a Good Basis

The study of linear algebra can begin with matrices, or it can begin with linear transformations. We chose matrices. Another author might say: “Matrices are only a special case of linear transformations.” And going back even farther: “The real numbers are only a special case of a field.” All these topics and more are proper parts of the branch of mathematics called Algebra.

I am not quite sure how to respond. Perhaps I would say: “Before you study languages in general (the subject of linguistics), you need to know at least one language.” And working with column vectors and matrices and linear equations and inverses and vector spaces and orthogonality and linear independence and rank is so fascinating and rewarding.

To me, the variety of matrices is wonderful. It is like a community of people with different relations and different jobs. Matrices are unique, but factorization connects them to other matrices. You are allowed to have favorites. I hope you do.

P.S. Section 8.3 in this chapter discusses good bases for vector spaces of functions. The most natural extension from $\mathbf{R}^{n}$ to infinite dimensions is called “Hilbert space”. The lengths and the inner products of functions $f(x)$ and $g(x)$ have a natural form :

$$
||f||^{2}=\int|f(x)|^{2}dx\quad\text{and}\quad(f,g)=\int f(x)g(x)dx.
$$

The best bases $q_{1}(x),q_{2}(x),\ldots$ are orthogonal as always, and we will suggest three favorites. But there are many good ways to measure the length of $f(x)$ and its derivatives.
That paragraph left Algebra behind, and opened the way to Functional Analysis.

<!-- page 320 -->

# 8.1 The Idea of a Linear Transformation

1 A linear transformation $T$ takes vectors $\boldsymbol{v}$ to vectors $T(\boldsymbol{v})$. Linearity requires

$T(c\boldsymbol{v}+d\boldsymbol{w})=cT(\boldsymbol{v})+dT(w)$ Note $T(\boldsymbol{0})=\boldsymbol{0}$ so $T(\boldsymbol{v})=\boldsymbol{v}+\boldsymbol{u}_{0}$ is not linear.

2 The input vectors $\boldsymbol{v}$ and outputs $T(\boldsymbol{v})$ can be in $\mathbf{R}^{\boldsymbol{n}}$ or matrix space or function space.

3 If $A$ is $m$ by $n$, $T(\boldsymbol{v})=A\boldsymbol{v}$ is linear from the input space $\mathbf{R}^{n}$ to the output space $\mathbf{R}^{m}$.

4 The derivative $T(f)=\frac{df}{dx}$ is linear. The integral $T^{+}(f)=\int_{0}^{x}f(t)\,dt$ is its pseudoinverse.

5 The product $ST$ of two linear transformations is still linear: $\boxed{(ST)(v)=S(T(v))}$.

When a matrix $A$ multiplies a vector $v$, it “transforms” $v$ into another vector $Av$. In goes $v$, out comes $T(v)=Av$. A transformation $T$ follows the same idea as a function. In goes a number $x$, out comes $f(x)$. For one vector $v$ or one number $x$, we multiply by the matrix or we evaluate the function. The deeper goal is to see all vectors $v$ at once. We are transforming the whole space $V$ when we multiply every $v$ by $A$.

Start again with a matrix $A$. It transforms $v$ to $Av$. It transforms $w$ to $Aw$. Then we know what happens to $u=v+w$. There is no doubt about $Au$, it has to equal $Av+Aw$. Matrix multiplication $T(v)=Av$ gives an important linear transformation:

A transformation $T$ assigns an output $T(\boldsymbol{v})$ to each input vector $\boldsymbol{v}$ in $\mathbf{V}$. The transformation is linear if it meets these requirements for all $\boldsymbol{v}$ and $\boldsymbol{w}$: (a) $T(\boldsymbol{v}+\boldsymbol{w})=T(\boldsymbol{v})+T(\boldsymbol{w})$ (b) $T(c\boldsymbol{v})=cT(\boldsymbol{v})$ for all $c$.

If the input is $v=0$, the output must be $T(v)=0$. We combine rules (a) and (b) into one :

Linear transformation $T(cv+dw)$ must equal $cT(v)+dT(w)$.

Again I can test matrix multiplication for linearity: $A(cv+dw)=cAv+dAw$ is true.

A linear transformation is highly restricted. Suppose $T$ adds $\boldsymbol{u}_{0}$ to every vector. Then $T(\boldsymbol{v})=\boldsymbol{v}+\boldsymbol{u}_{0}$ and $T(\boldsymbol{w})=\boldsymbol{w}+\boldsymbol{u}_{0}$. This isn't good, or at least it isn't linear. Applying $T$ to $\boldsymbol{v}+\boldsymbol{w}$ produces $\boldsymbol{v}+\boldsymbol{w}+\boldsymbol{u}_{0}$. That is not the same as $T(\boldsymbol{v})+T(\boldsymbol{w})$:

Shift is not linear $v+w+u_{0}$ is not $T(v)+T(w)=(v+u_{0})+(w+u_{0})$.

The exception is when $u_{0}=0$. The transformation reduces to $T(v)=v$. This is the identity transformation (nothing moves, as in multiplication by the identity matrix). That is certainly linear. In this case the input space V is the same as the output space W.

<!-- page 321 -->

The linear-plus-shift transformation $T(\boldsymbol{v})=A\boldsymbol{v}+\boldsymbol{u}_{0}$ is called “affine”. Straight lines stay straight although $T$ is not linear. Computer graphics works with affine transformations because we must be able to shift images. This is developed on the website.

Example 1 Choose a fixed vector $\boldsymbol{a}=(1,3,4)$, and let $T(\boldsymbol{v})$ be the dot product $\boldsymbol{a}\cdot\boldsymbol{v}$:

The input is $v=(v_{1},v_{2},v_{3})$. The output is $T(v)=a\cdot v=v_{1}+3v_{2}+4v_{3}$.

Dot products are linear. The inputs $v$ come from three-dimensional space, so $\mathbf{V}=\mathbf{R}^{3}$. The outputs are just numbers, so the output space is $\mathbf{W}=\mathbf{R}^{1}$. We are multiplying by the row matrix $A=[1\ 3\ 4]$. Then $T(v)=Av$.

You will get good at recognizing which transformations are linear. If the output involves squares or products or lengths, $v_{1}^{2}$ or $v_{1}v_{2}$ or $\|v\|$, then $T$ is not linear.

Example 2 The length $T(\boldsymbol{v})=\|\boldsymbol{v}\|$ is not linear. Requirement (a) for linearity would be $\|\boldsymbol{v}+\boldsymbol{w}\|=\|\boldsymbol{v}\|+\|\boldsymbol{w}\|$. Requirement (b) would be $\|c\boldsymbol{v}\|=c\|\boldsymbol{v}\|$. Both are false!
Not (a): The sides of a triangle satisfy an inequality $\|\boldsymbol{v}+\boldsymbol{w}\|\leq\|\boldsymbol{v}\|+\|\boldsymbol{w}\|$.
Not (b): The length $\|-v\|$ is $\|\boldsymbol{v}\|$ and not $-\|\boldsymbol{v}\|$. For negative c, linearity fails.

Example 3 (Rotation) $T$ is the transformation that rotates every vector by $30^{\circ}$. The “domain” of $T$ is the $xy$ plane (all input vectors $\boldsymbol{v}$). The “range” of $T$ is also the $xy$ plane (all rotated vectors $T(\boldsymbol{v})$). We described $T$ without a matrix: rotate the plane by $30^{\circ}$.

Is rotation linear? Yes it is. We can rotate two vectors and add the results. The sum of rotations $T(\boldsymbol{v})+T(\boldsymbol{w})$ is the same as the rotation $T(\boldsymbol{v}+\boldsymbol{w})$ of the sum. The whole plane is turning together, in this linear transformation.

The rule of linearity extends to combinations of three vectors or n vectors :

(1)

The 2-vector rule starts the 3-vector proof: $T(cu+dv+ew)=T(cu)+T(dv+ew)$. Then linearity applies to both of those parts, to give three parts: $cT(u)+dT(v)+eT(w)$.

The $n$-vector rule (1) leads to a very important fact about linear transformations :

You see the reason: Every $u$ in the space is a combination of the basis vectors $v_{j}$. Then linearity tells us that $T(u)$ is the same combination of the outputs $T(v_{j})$.

<!-- page 322 -->

# Lines to Lines, Triangles to Triangles

Figure 8.1 shows the line from $v$ to $w$ in the input space. It also shows the line from $T(v)$ to $T(w)$ in the output space. Linearity tells us: Every point on the input line goes onto the output line. And more than that: Equally spaced points go to equally spaced points. The middle point $u=\frac{1}{2}v+\frac{1}{2}w$ goes to the middle point $T(u)=\frac{1}{2}T(v)+\frac{1}{2}T(w)$.

The second figure moves up a dimension. Now we have three corners $v_{1}$, $v_{2}$, $v_{3}$. Those inputs have three outputs $T(v_{1})$, $T(v_{2})$, $T(v_{3})$. The input triangle goes onto the output triangle. Equally spaced points stay equally spaced (along the edges, and then between the edges). The middle point $u=\frac{1}{3}(v_{1}+v_{2}+v_{3})$ goes to the middle point $T(u)=\frac{1}{3}(T(v_{1})+T(v_{2})+T(v_{3}))$.

![](../images/45043fbfa61359a1768787ad.png)

*Figure 8.1: Lines to lines, equal spacing to equal spacing, $\boldsymbol{u}=\boldsymbol{0}$ to $T(\boldsymbol{u})=\boldsymbol{0}$.*

This page in the book is visual, not theoretical. We will show four houses and the matrices that produce them. The columns of $H$ are the eleven corners of the first house. ($H$ is 2 by 12, so plot2d in Problem 25 will connect the 11th corner to the first.) $A$ multiplies the columns of the house matrix to produce the corners $AH$ of the other houses.

![](../images/4baa994056a5167d74029eb4.png)

*Figure 8.2: Linear transformations of a house drawn by $\mathbf{plot2d}(A*H)$.*

The 3Blue1Brown YouTube channel of Grant Sanderson has excellent graphics.

<!-- page 323 -->

# Linear Transformations in Calculus

How do you find the derivative of $u=6-4x+3x^{2}$? You start with the derivatives of 1, $x$, and $x^{2}$. Those are the basis vectors. Their derivatives are 0, 1, and $2x$. Then you use linearity for the derivative of any combination:

$$
\frac{du}{dx}=6\text{ (derivative of 1)}-4\text{ (derivative of }x)+3\text{ (derivative of }x^{2})=-4+6x.
$$

All of calculus depends on linearity! Precalculus finds a few key derivatives, for $x^{n}$ and $\sin x$ and $\cos x$ and $e^{x}$. Then linearity applies to all their combinations. The chain rule is special to calculus. That produces $(df/dg)(dg/dx)$ as the derivative of $f(g(x))$.

Nullspace of $T(u)=du/dx$. For the nullspace we solve $T(u)=0$. The derivative is zero when $u$ is a constant function. So the one-dimensional nullspace is a line in function space—all multiples of the special solution $u=1$.

Column space of $T(u)=du/dx$. In our example the input space contains all quadratics $a+bx+cx^{2}$. The outputs (the column space) are all linear functions $b+2cx$. Notice that the Counting Theorem is still true: $r+(n-r)=n$.

dimension (column space)+dimension (nullspace)=2+1=3=dimension (input space)

What is the matrix for $d/dx$? I can't leave derivatives without asking for a matrix. We have a linear transformation $T=d/dx$. We know what $T$ does to the basis functions :

$$
\boldsymbol{v}_{1},\boldsymbol{v}_{2},\boldsymbol{v}_{3}=\mathbf{1},\boldsymbol{x},\boldsymbol{x}^{2}\quad\frac{d\boldsymbol{v}_{1}}{dx}=\mathbf{0}\quad\frac{d\boldsymbol{v}_{2}}{dx}=1=\boldsymbol{v}_{1}\quad\frac{d\boldsymbol{v}_{3}}{dx}=2x=\mathbf{2}\boldsymbol{v}_{2}.\tag{2}
$$

The 3-dimensional input space $\mathbf{V}$ (= quadratics) transforms to the 2-dimensional output space $\mathbf{W}$ (= linear functions). If $v_{1},v_{2},v_{3}$ were vectors, this would be the matrix :

$$
\boldsymbol{A}=\left[\begin{array}{ccc}0&\mathbf{1}&0\\0&0&2\end{array}\right]=\text{matrix form of the derivative }T=\frac{d}{dx}.\tag{3}
$$

The linear transformation $du/dx$ is perfectly copied by the matrix multiplication $Au$.

$$
\begin{array}{l}\textbf{Input }u\\a+bx+cx^{2}\end{array}\quad\textbf{Multiplication }Au=\begin{bmatrix}0&1&0\\0&0&2\end{bmatrix}\begin{bmatrix}a\\b\\c\end{bmatrix}=\begin{bmatrix}b\\2c\end{bmatrix}\quad\textbf{Output }\frac{du}{dx}=b+2cx.
$$

We will connect every transformation to a matrix ! The connection from $T$ to $A$ depended on choosing an input basis $1,x,x^{2}$ and an output basis $1,x$.

Next we look at integrals. They give the pseudoinverse $T^{+}$ of the derivative! I can’t write $T^{-1}$ and I can’t say “inverse” when $f=1$ has derivative $df/dx=0$.

<!-- page 324 -->

Example 5 Integration $T^{+}$ is also linear: $\int_{0}^{x}(D+Ex)dx=Dx+\frac{1}{2}Ex^{2}$.

The input basis is now $1,x$. The output basis is $1,x,x^{2}$. The matrix $A^{+}$ for $T^{+}$ is 3 by 2:

Input $v=D+Ex$ Multiplication $A^{+}v=\begin{bmatrix}0&0\\1&0\\0&\frac{1}{2}\end{bmatrix}\begin{bmatrix}D\\E\end{bmatrix}=\begin{bmatrix}\mathbf{0}\\D\\\frac{1}{2}\mathbf{E}\end{bmatrix}$ Output $=Integral\text{ of }v$ $T^{+}(v)=Dx+\frac{1}{2}Ex^{2}$

The Fundamental Theorem of Calculus says that integration is the (pseudo)inverse of differentiation. For linear algebra, the matrix $A^{+}$ is the (pseudo)inverse of the matrix $A$:

$$
A^{+}A=\begin{bmatrix}0&0\\1&0\\0&\frac{1}{2}\end{bmatrix}\begin{bmatrix}0&1&0\\0&0&2\end{bmatrix}=\begin{bmatrix}\mathbf{0}&0&0\\0&\mathbf{1}&0\\0&0&\mathbf{1}\end{bmatrix}\quad\text{and}\quad AA^{+}=\begin{bmatrix}\mathbf{1}&0\\0&\mathbf{1}\end{bmatrix}.\tag{4}
$$

The derivative of a constant function is zero. That zero is on the diagonal of $A^{+}A$. Calculus wouldn't be calculus without that 1-dimensional nullspace of $T=d/dx$.

# Examples of Transformations (mostly linear)

Example 6 Project every 3-dimensional vector onto the horizontal plane $z=1$. The vector $\boldsymbol{v}=(x,y,z)$ is transformed to $T(\boldsymbol{v})=(x,y,1)$. This transformation is not linear. Why not? It doesn't even transform $\boldsymbol{v}=\boldsymbol{0}$ into $T(\boldsymbol{v})=\boldsymbol{0}$.

Example 7 Suppose $A$ is an invertible matrix. Certainly $T(\boldsymbol{v}+\boldsymbol{w})=A\boldsymbol{v}+A\boldsymbol{w}=T(\boldsymbol{v})+T(\boldsymbol{w})$. Another linear transformation is multiplication by $A^{-1}$. This produces the inverse transformation $T^{-1}$, which brings every vector $T(\boldsymbol{v})$ back to $\boldsymbol{v}$:

$T^{-1}(T(\boldsymbol{v}))=\boldsymbol{v}$ matches the matrix multiplication $A^{-1}(A\boldsymbol{v})=\boldsymbol{v}$.
If $T(\boldsymbol{v})=A\boldsymbol{v}$ and $S(\boldsymbol{u})=B\boldsymbol{u}$, then $T(S(\boldsymbol{u}))$ matches $AB\boldsymbol{u}$.

We are reaching an unavoidable question. Are all linear transformations from $\mathbf{V}=\mathbf{R}^{n}$ to $\mathbf{W}=\mathbf{R}^{m}$ produced by matrices? When a linear $T$ is described as a “rotation” or “projection” or “..”, is there always a matrix $A$ hiding behind $T$? Is $T(\boldsymbol{v})$ always $A\boldsymbol{v}$?
The answer is yes! This is an approach to linear algebra that doesn’t start with matrices. We still end up with matrices—after we choose an input basis and output basis.

Note Transformations have a language of their own. For a matrix, the column space contains all outputs Av. The nullspace contains all inputs for which Av = 0. Translate those words into “range” and “kernel”:

Range of $T$ = set of all outputs $T(\boldsymbol{v})$. Range corresponds to column space.

Kernel of $T$ = set of all inputs for which $T(v)=0$. Kernel corresponds to nullspace. The range is in the output space $W$. The kernel is in the input space $V$. When $T$ is multiplication by a matrix, $T(v)=Av$, range is column space and kernel is nullspace.

<!-- page 325 -->

# ■ REVIEW OF THE KEY IDEAS

1. A transformation $T$ takes each $v$ in the input space to $T(v)$ in the output space.

2. $T$ is linear if $T(v+w)=T(v)+T(w)$ and $T(cv)=cT(v)$: lines to lines.

3. Combinations to combinations: $T(c_{1}v_{1}+\cdots+c_{n}v_{n})=c_{1}T(v_{1})+\cdots+c_{n}T(v_{n})$.

4. $T=derivative$ and $T^{+}=integral$ are linear. So is $T(\boldsymbol{v})=A\boldsymbol{v}$ from $\mathbf{R}^{n}$ to $\mathbf{R}^{m}$.

It is more interesting to see a transformation than to define it. When a 2 by 2 matrix $A$ multiplies all vectors in $\mathbf{R}^{2}$, we can watch how it acts. The eleven house vectors $\boldsymbol{v}$ are transformed into eleven vectors $A\boldsymbol{v}$. Straight lines between $\boldsymbol{v}$'s become straight lines between the transformed vectors $A\boldsymbol{v}$. (The transformation from house to house is linear!) Applying $A$ to a standard house produces a new house—possibly stretched or rotated or otherwise unlivable.

# WORKED EXAMPLES

8.1 A The elimination matrix $\begin{bmatrix}1&0\\1&1\end{bmatrix}$ gives a shearing transformation from $(x,y)$ to $T(x,y)=(x,x+y)$. If the inputs fill a square, draw the transformed square.

Solution The points $(1,0)$ and $(2,0)$ on the x axis transform by T to $(1,1)$ and $(2,2)$ on the $45^{\circ}$ line. Points on the y axis are not moved: $T(0,y)=(0,y)=$ eigenvectors with $\lambda=1$.

Vertical lines slide up
This is the shearing
Squares go to parallelograms

$$
A=\left[\begin{array}{cc}1&0\\1&1\end{array}\right]\begin{array}{c}\hbox{\textcircled{v}}\end{array}\begin{array}{c}(1,1)\\\hbox{\textcircled{ns}}\end{array}\begin{array}{c}(1,0)\end{array}
$$

8.1 B A nonlinear transformation $T$ is invertible if every $b$ in the output space comes from exactly one $x$ in the input space: $T(x)=b$ always has exactly one solution. Which of these transformations (on real numbers $x$) is invertible and what is $T^{-1}$? None are linear, not even $T_{3}$. When you solve $T(x)=b$, you are inverting $T$ to find $x$. $T_{1}(x)=x^{2}$ $T_{2}(x)=x^{3}$ $T_{3}(x)=x+9$ $T_{4}(x)=e^{x}$ $T_{5}(x)=\frac{1}{x}$ for nonzero $x$'s Solution $T_{1}$ is not invertible: $x^{2}=1$ has two solutions and $x^{2}=-1$ has no solution.

$T_{4}$ is not invertible because $e^{x}=-1$ has no solution. (If the output space changes to positive $b$'s then the inverse of $e^{x}=b$ is $x=\ln b$.)

Notice $T_{5}^{2}=$ identity. But $T_{3}^{2}(x)=x+18$. What are $T_{2}^{2}(x)$ and $T_{4}^{2}(x)$?

$T_{2},T_{3},T_{5}$ are invertible: $x^{3}=b$ and $x+9=b$ and $1/x=b$ have one solution $x$.

$$
x=T_{2}^{-1}(b)=b^{1/3}\quad x=T_{3}^{-1}(b)=b-9\quad x=T_{5}^{-1}(b)=1/b
$$

<!-- page 326 -->

# Problem Set 8.1

1 A linear transformation must leave the zero vector fixed: $T(\mathbf{0})=\mathbf{0}$. Prove this from $T(\mathbf{v}+\mathbf{w})=T(\mathbf{v})+T(\mathbf{w})$ by choosing $\mathbf{w}=$ _____ (and finish the proof). Prove it also from $T(c\mathbf{v})=cT(\mathbf{v})$ by choosing c = _____.

2 Requirement (b) gives $T(cv)=cT(v)$ and also $T(dw)=dT(w)$. Then by addition, requirement (a) gives $T(\quad)=(\quad)$. What is $T(cv+dw+eu)$?

3 Which of these transformations are not linear? The input is $v=(v_{1},v_{2})$:

(a) $T(\boldsymbol{v})=(v_{2},v_{1})$
(d) $T(\boldsymbol{v})=(0,1)$

(b) $T(\boldsymbol{v})=(v_{1},v_{1})$

(c) $T(\boldsymbol{v})=(0,v_{1})$

4 If $S$ and $T$ are linear transformations, is $T(S(v))$ linear or quadratic?

$$
T(S(\boldsymbol{v}_{1}+\boldsymbol{v}_{2}))=T(\_\_)=\_\_+\_\_.
$$

5 Suppose $T(\boldsymbol{v})=\boldsymbol{v}$ except that $T(0,v_{2})=(0,0)$. Show that this transformation satisfies $T(cv)=cT(\boldsymbol{v})$ but does not satisfy $T(\boldsymbol{v}+\boldsymbol{w})=T(\boldsymbol{v})+T(\boldsymbol{w})$.
6 Which of these transformations satisfy $T(\boldsymbol{v}+\boldsymbol{w})=T(\boldsymbol{v})+T(\boldsymbol{w})$ and which satisfy $T(cv)=cT(\boldsymbol{v})$?
(a) $T(\boldsymbol{v})=\boldsymbol{v}/\|\boldsymbol{v}\|$
(b) $T(\boldsymbol{v})=v_{1}+v_{2}+v_{3}$
(c) $T(\boldsymbol{v})=(v_{1},2v_{2},3v_{3})$
(d) $T(\boldsymbol{v})=$ largest component of $\boldsymbol{v}$.

7 For these transformations of $\mathbf{V}=\mathbf{R}^{2}$ to $\mathbf{W}=\mathbf{R}^{2}$, find $T(T(\mathbf{v}))$. Show that when $T(\mathbf{v})$ is linear, then also $T(T(\mathbf{v}))$ is linear.

(a) $T(\boldsymbol{v})=-\boldsymbol{v}$ (b) $T(\boldsymbol{v})=\boldsymbol{v}+(1,1)$

(c) $T(\boldsymbol{v})=90^{\circ}$ rotation $=(-v_{2},v_{1})$

(d) $T(\boldsymbol{v})=\text{projection}=\frac{1}{2}(v_{1}+v_{2},v_{1}+v_{2}).$

8 Find the range and kernel (like the column space and nullspace) of $T$:

(a) $T(v_{1},v_{2})=(v_{1}-v_{2},0)$
(c) $T(v_{1},v_{2})=(0,0)$

(b) $T(v_{1},v_{2},v_{3})=(v_{1},v_{2})$

(d) $T(v_{1},v_{2})=(v_{1},v_{1})$.

9 The transformation $T(v_{1},v_{2},v_{3})=(v_{2},v_{3},v_{1})$ is “cyclic”. What is $T(T(\boldsymbol{v}))$? What is $T^{3}(\boldsymbol{v})$? What is $T^{100}(\boldsymbol{v})$? Apply $T$ a hundred times to $(v_{1},v_{2},v_{3})$.

10 Suppose a linear $T$ transforms $(1,1)$ to $(2,2)$ and $(2,0)$ to $(0,0)$. Find $T(v)$:

(a) $\boldsymbol{v}=(2,2)$

(b) $v=(3,1)$

(c) $\boldsymbol{v}=(-1,1)$

<!-- page 327 -->

11 A linear transformation from $\mathbf{V}$ to $\mathbf{W}$ has a linear inverse from $\mathbf{W}$ to $\mathbf{V}$ when the range is all of $\mathbf{W}$ and the kernel (nullspace) contains only $\boldsymbol{v}=\boldsymbol{0}$. Then $T(\boldsymbol{v})=\boldsymbol{w}$ has one solution $\boldsymbol{v}$ for each $\boldsymbol{w}$ in $\mathbf{W}$. Why are these $T$'s not invertible?

(a) $T(v_{1},v_{2})=(v_{2},v_{2})$

$$
\mathbf{W}=\mathbf{R}^{2}
$$

(b) $T(v_{1},v_{2})=(v_{1},v_{2},v_{1}+v_{2})$ $\mathbf{W}=\mathbf{R}^{3}$

(c) $T(v_{1},v_{2})=v_{1}$

$$
\mathbf{W}=\mathbf{R}^{1}
$$

12 If $T(\boldsymbol{v})=A\boldsymbol{v}$ and $A$ is $m$ by $n$, then $T$ is “multiplication by $A$.”

(a) What are the input and output spaces $V$ and $W$?

(b) Why is range of $T$ = column space of $A$?

(c) Why is kernel of $T$ = nullspace of $A$?

# Problems 13-19 may be harder. The input space V contains all 2 by 2 matrices M.

13 $M$ is any 2 by 2 matrix and $A=\begin{bmatrix}\frac{1}{3}&\frac{2}{4}\end{bmatrix}$. The transformation $T$ is defined by $T(M)=AM$. What rules of matrix multiplication show that $T$ is linear?

14 Suppose $A=\begin{bmatrix}1&2\\3&5\end{bmatrix}$. Show that the range of $T$ is the whole matrix space $\mathbf{V}$ and the kernel is the zero matrix:

(1) If $AM=0$ prove that $M$ must be the zero matrix.

(2) Find a solution to $AM=B$ for any 2 by 2 matrix $B$.

15 Suppose $A=\begin{bmatrix}1&2\\3&6\end{bmatrix}$. Show that the identity matrix $I$ is not in the range of $T$. Find a nonzero matrix $M$ such that $T(M)=AM$ is zero.

16 Suppose $T$ transposes every 2 by 2 matrix $M$. Try to find a matrix $A$ which gives $AM=M^{T}$. Show that no matrix $A$ will do it. To professors: Is this a linear transformation that doesn't come from a matrix? The matrix should be 4 by 4!

17 The transformation $T$ that transposes every 2 by 2 matrix is definitely linear. Which of these extra properties are true?

(a) $T^{2}=$ identity transformation.

(b) The kernel of $T$ is the zero matrix.

(c) Every 2 by 2 matrix is in the range of $T$.

(d) $T(M)=-M$ is impossible.

18 Suppose $T(M)=[\begin{matrix}1&0\\0&0\end{matrix}][M][\begin{matrix}0&0\\0&1\end{matrix}]$. Find a matrix with $T(M)\neq0$. Describe all matrices with $T(M)=0$ (the kernel) and all output matrices $T(M)$ (the range).

19 Why does every linear transformation $T$ from $\mathbf{R}^{2}$ to $\mathbf{R}^{2}$ take squares to parallelograms? Rectangles also go to parallelograms (squashed if $T$ is not invertible).

<!-- page 328 -->

# Questions 20–26 are about house transformations. The output is $T(H)=AH$.

20 How can you tell from the picture of $T$ (house) that $A$ is

(a) a diagonal matrix? (b) a rank-one matrix? (c) a lower triangular matrix?

21 Draw a picture of $T$ (house) for these matrices:

$$
D=\begin{bmatrix}2&0\\0&1\end{bmatrix}\text{ and }A=\begin{bmatrix}.7&.7\\.3&.3\end{bmatrix}\text{ and }U=\begin{bmatrix}1&1\\0&1\end{bmatrix}.
$$

22 What are the conditions on $A=\begin{bmatrix}^{a}^{b}^{c}^{d}\end{bmatrix}$ to ensure that $T$ (house) will

2 What are the conditions on $A=\begin{bmatrix}a&b\\c&d\end{bmatrix}$ to ensure that $T$ (house) will (a) sit straight up? (b) rotate the house with no change in its shape?

23 Describe $T$ (house) when $T(\boldsymbol{v})=-\boldsymbol{v}+(1,0)$. This $T$ is “affine”.

24 Change the house matrix $H$ to add a chimney.

25 The standard house is drawn by plot2d(H). Circles from o and lines from −:

$$
x=H(1,:')';y=H(2,:')';
$$

$$
axis([-1010-1010]),axis('square')
$$

$$
\text{plot}(x,y,'o',x,y,-');
$$

Test plot2d(A'*H) and plot2d(A'*A*H) with the matrices in Figure 8.2.

26 Without a computer sketch the houses $A*H$ for these matrices $A$:

$$
\begin{bmatrix}1&0\\0&.1\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}.5&.5\\.5&.5\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}.5&.5\\-.5&.5\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}1&1\\1&0\end{bmatrix}.
$$

27 This code creates a vector theta of 50 angles. It draws the unit circle and then it draws $T$ (circle) = ellipse. $T(\boldsymbol{v})=A\boldsymbol{v}$ takes circles to ellipses.

A = [2 1;1 2] % You can change A

theta = [0:2 * pi/50:2 * pi];

circle = [cos(theta); sin(theta)];

ellipse = A * circle;

axis([-4 4 -4 4]); axis('square')

```
A = [2 1; 1 2]    % You can change A
theta = [0:2 * pi/50:2 * pi];
circle = [cos(theta); sin(theta)];
ellipse = A * circle;
axis([-4 4 -4 4]); axis('square')
plot(circle(1,:), circle(2,:), ellipse(1,:), ellipse(2,:))
```

plot(circle(1,:), circle(2,:), ellipse(1,:), ellipse(2,:))

28 What conditions on $\det A=ad-bc$ ensure that the output house $AH$ will

(a) be squashed onto a line?

(b) keep its endpoints in clockwise order (not reflected)?

(c) have the same area as the original house?

<!-- page 329 -->

# 8.2 The Matrix of a Linear Transformation

1 Linearity tells us all $T(v)$ if we know $T(v_{1}),\ldots,T(v_{n})$ for an input basis $v_{1},\ldots,v_{n}$.

2 Column $j$ in the “matrix for $T$” comes from applying $T$ to the input basis vector $v_{j}$.
3 Write $T(v_{j})=a_{1j}w_{1}+\cdots+a_{mj}w_{m}$ in the output basis of $w$'s. Those $a_{ij}$ go into column $j$.
4 The matrix for $T(x)=Ax$ is $A$, if the input and output bases = columns of $I_{n\times n}$ and $I_{m\times m}$.
5 When the bases change to $v$'s and $w$'s, the matrix for the same $T$ changes from $A$ to $W^{-1}AV$.
6 Best bases: $V=W=eigenvectors$ and $V,W=singularvectors$ change $A$ to $\Lambda$ and $\Sigma$.

The next pages assign a matrix $A$ to every linear transformation $T$. For ordinary column vectors, the input $v$ is in $V=R^{n}$ and the output $T(v)$ is in $W=R^{m}$. The matrix $A$ for this transformation will be $m$ by $n$. Our choice of bases in $V$ and $W$ will decide $A$.

The standard basis vectors for $\mathbf{R}^{n}$ and $\mathbf{R}^{m}$ are the columns of $I$. That choice leads to a standard matrix. Then $T(\boldsymbol{v})=A\boldsymbol{v}$ in the normal way. But these spaces also have other bases, so the same transformation $T$ is represented by other matrices. A main theme of linear algebra is to choose the bases that give the best matrix (a diagonal matrix) for $T$.

All vector spaces $\mathbf{V}$ and $\mathbf{W}$ have bases. Each choice of those bases leads to a matrix for $T$. When the input basis is different from the output basis, the matrix for $T(\boldsymbol{v})=\boldsymbol{v}$ will not be the identity $I$. It will be the “change of basis matrix”. Here is the key idea :

Suppose we know outputs $T(v)$ for the input basis vectors $v_{1}$ to $v_{n}$.

Columns 1 to $n$ of the matrix will contain those outputs $T(v_{1})$ to $T(v_{n})$.

A times c = matrix times vector = combination of those n columns.

$Ac$ gives the correct combination $c_{1}T(v_{1})+\cdots+c_{n}T(v_{n})=T(v)$.

Reason Every $v$ is a unique combination $c_{1}v_{1}+\cdots+c_{n}v_{n}$ of the basis vectors $v_{j}$. Since $T$ is a linear transformation (here is the moment for linearity), $T(v)$ must be the same combination $c_{1}T(v_{1})+\cdots+c_{n}T(v_{n})$ of the outputs $T(v_{j})$ in the columns.

Our first example gives the matrix $A$ for the standard basis vectors in $\mathbf{R}^{2}$ and $\mathbf{R}^{3}$. The two columns of $A$ are the outputs from $\boldsymbol{v}_{1}=(1,0)$ and $\boldsymbol{v}_{2}=(0,1)$.

Example 1 Suppose $T$ transforms $\boldsymbol{v}_{1}=(1,0)$ to $T(\boldsymbol{v}_{1})=(2,3,4)$. Suppose the second basis vector $\boldsymbol{v}_{2}=(0,1)$ goes to $T(\boldsymbol{v}_{2})=(5,5,5)$. If $T$ is linear from $\mathbf{R}^{2}$ to $\mathbf{R}^{3}$ then its “standard matrix” is 3 by 2. Those outputs $T(\boldsymbol{v}_{1})$ and $T(\boldsymbol{v}_{2})$ go into the columns of $A$:

$$
A=\begin{bmatrix}2&5\\3&5\\4&5\end{bmatrix}\qquad c_{1}=1\text{ and }c_{2}=1\text{ give }T(\boldsymbol{v}_{1}+\boldsymbol{v}_{2})=\begin{bmatrix}2&5\\3&5\\4&5\end{bmatrix}\begin{bmatrix}1\\1\end{bmatrix}=\begin{bmatrix}7\\8\\9\end{bmatrix}.
$$

<!-- page 330 -->

# Change of Basis : Matrix $B$

Example 2 Suppose the input space $\mathbf{V}=\mathbf{R}^{2}$ is also the output space $\mathbf{W}=\mathbf{R}^{2}$. Suppose that $T(\boldsymbol{v})=\boldsymbol{v}$ is the identity transformation. You might expect its matrix to be $I$, but that only happens when the input basis is the same as the output basis. I will choose different bases to see how the matrix is constructed.

For this special case $T(\boldsymbol{v})=\boldsymbol{v}$, I will call the matrix $B$ instead of $A$. We are just changing basis from the $\boldsymbol{v}$'s to the $\boldsymbol{w}$'s. Each $\boldsymbol{v}$ is a combination of $\boldsymbol{w}_{1}$ and $\boldsymbol{w}_{2}$.

Input $\left[v_{1}v_{2}\right]=\begin{bmatrix}3&6\\3&8\end{bmatrix}$ Output $\left[w_{1}w_{2}\right]=\begin{bmatrix}3&0\\1&2\end{bmatrix}$ Change $v_{1}=1w_{1}+1w_{2}$ of basis $v_{2}=2w_{1}+3w_{2}$

Please notice! I wrote the input basis $v_{1},v_{2}$ in terms of the output basis $w_{1},w_{2}$. That is because of our key rule. We apply the identity transformation $T$ to each input basis vector: $T(v_{1})=v_{1}$ and $T(v_{2})=v_{2}$. Then we write those outputs $v_{1}$ and $v_{2}$ in the output basis $w_{1}$ and $w_{2}$. Those bold numbers 1, 1 and 2, 3 tell us column 1 and column 2 of the matrix $B$ (the change of basis matrix): $WB=V$ so $B=W^{-1}V$.

Matrix $B$ for change of basis $\begin{bmatrix}w_{1}&w_{2}\end{bmatrix}\begin{bmatrix}B\end{bmatrix}=\begin{bmatrix}v_{1}&v_{2}\end{bmatrix}$ is $\begin{bmatrix}3&0\\1&2\end{bmatrix}\begin{bmatrix}1&2\\1&3\end{bmatrix}=\begin{bmatrix}3&6\\3&8\end{bmatrix}$. (1)

When the input basis is in the columns of a matrix $V$, and the output basis

is in the columns of $W$, the change of basis matrix for $T=I$ is $B=W^{-1}V$.

The key I see a clear way to understand that rule $B=W^{-1}V$. Suppose the same vector $u$ is written in the input basis of $v$'s and the output basis of $w$'s. I will do that three ways:

$$
\begin{array}{l}\boldsymbol{u}=c_{1}\boldsymbol{v}_{1}+\cdots+c_{n}\boldsymbol{v}_{n}\\\boldsymbol{u}=d_{1}\boldsymbol{w}_{1}+\cdots+d_{n}\boldsymbol{w}_{n}\end{array}\text{ is }\left[\boldsymbol{v}_{1}\cdots\boldsymbol{v}_{n}\right]\left[\begin{array}{c}c_{1}\\\vdots\\c_{n}\end{array}\right]=\left[\boldsymbol{w}_{1}\cdots\boldsymbol{w}_{n}\right]\left[\begin{array}{c}d_{1}\\\vdots\\d_{n}\end{array}\right]\text{ and }\boldsymbol{V}\boldsymbol{c}=\boldsymbol{W}\boldsymbol{d}.
$$

The coefficients $d$ in the new basis of $w$'s are $d=W^{-1}Vc$. Then $B$ is $W^{-1}V$. (2)

This formula $B=W^{-1}V$ produces one of the world's greatest mysteries: When the standard basis $V=I$ is changed to a different basis $W$, the change of basis matrix is not $W$ but $B=W^{-1}$. Larger basis vectors have smaller coefficients!

$\begin{bmatrix}x\\y\end{bmatrix}$ in the standard basis has coefficients $\begin{bmatrix}w_{1}&w_{2}\end{bmatrix}^{-1}\begin{bmatrix}x\\y\end{bmatrix}$ in the $w_{1},w_{2}$ basis.

<!-- page 331 -->

# Construction of the Matrix for T

Now we construct a matrix for any linear transformation. Suppose $T$ transforms the space $\mathbf{V}$ ($n$-dimensional) to the space $\mathbf{W}$ ($m$-dimensional). We choose a basis $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ for $\mathbf{V}$ and we choose a basis $\boldsymbol{w}_{1},\ldots,\boldsymbol{w}_{m}$ for $\mathbf{W}$. The matrix $A$ will be $m$ by $n$. To find the first column of $A$, apply $T$ to the first basis vector $\boldsymbol{v}_{1}$. The output $T(\boldsymbol{v}_{1})$ is in $\mathbf{W}$.

$T(v_{1})$ is a combination $a_{11}w_{1}+\cdots+a_{m1}w_{m}$ of the output basis for $W$.

These numbers $a_{11},\ldots,a_{m1}$ go into the first column of $A$. Transforming $v_{1}$ to $T(v_{1})$ matches multiplying $(1,0,\ldots,0)$ by $A$. It yields that first column of the matrix. When $T$ is the derivative and the first basis vector is 1, its derivative is $T(v_{1})=0$. So for the derivative matrix below, the first column of $A$ is all zero.

Example 3 The input basis of $v$'s is $1,x,x^{2},x^{3}$. The output basis of $w$'s is $1,x,x^{2}$.

Then $T$ takes the derivative: $T(v)=\frac{dv}{dx}$ and $A$ = "derivative matrix".

$$
\text{If }\boldsymbol{v}=c_{1}+c_{2}x+c_{3}x^{2}+c_{4}x^{3}
$$

$$
\text{then}\frac{dv}{dx}=\mathbf{1}c_{2}+2c_{3}x+3c_{4}x^{2}
$$

$$
A\mathbf{c}=\left[\begin{array}{l l l l}0&\mathbf{1}&0&0\\0&0&\mathbf{2}&0\\0&0&0&\mathbf{3}\end{array}\right]\left[\begin{array}{c}c_{1}\\c_{2}\\c_{3}\\c_{4}\end{array}\right]=\left[\begin{array}{c}c_{2}\\2c_{3}\\3c_{4}\end{array}\right]
$$

Key rule: The $j$th column of $A$ is found by applying $T$ to the $j$th basis vector $\boldsymbol{v}_{j}$
$T(\boldsymbol{v}_{j})=$ combination of output basis vectors $=a_{1j}\boldsymbol{w}_{1}+\cdots+a_{mj}\boldsymbol{w}_{m}.$

These numbers $a_{ij}$ go into $A$. The matrix is constructed to get the basis vectors right. Then linearity gets all other vectors right. Every $v$ is a combination $c_{1}v_{1}+\cdots+c_{n}v_{n}$, and $T(v)$ is a combination of the $w$'s. When $A$ multiplies the vector $c=(c_{1},\ldots,c_{n})$ in the $v$ combination, $Ac$ produces the coefficients in the $T(v)$ combination. This is because matrix multiplication (combining columns) is linear like $T$.

Every linear transformation from V to W converts to a matrix using the bases.

Example 4 For the integral $T^{+}(v)$, the first basis function is again 1. Its integral is the second basis function x. So the first column of the “integral matrix” $A^{+}$ is (0, 1, 0, 0).

The integral of $d_{1}+d_{2}x+d_{3}x^{2}$

$$
\text{is}\quad d_{1}x+\frac{1}{2}d_{2}x^{2}+\frac{1}{3}d_{3}x^{3}
$$

is

$$
A^{+}\boldsymbol{d}=\begin{bmatrix}0&0&0\\\mathbf{1}&0&0\\0&\frac{1}{2}&0\\0&0&\frac{1}{3}\end{bmatrix}\begin{bmatrix}d_{1}\\d_{2}\\d_{3}\end{bmatrix}=\begin{bmatrix}0\\\boldsymbol{d_{1}}\\\frac{1}{2}\boldsymbol{d_{2}}\\\frac{1}{3}\boldsymbol{d_{3}}\end{bmatrix}
$$

If you integrate a function and then differentiate, you get back to the start. So $AA^{+}=I$. But if you differentiate before integrating, the constant term is lost. So $A^{+}A$ is not I.

<!-- page 332 -->

The integral of the derivative of 1 is zero :

$$
T^{+}T(1)=\text{integral of zero function}=0.
$$

This matches $A^{+}A$, whose first column is all zero. The derivative $T$ has a kernel (the constant functions). Its matrix $A$ has a nullspace. Main idea again: $Av$ copies $T(v)$.
The examples of the derivative and integral made three points. First, linear transformations $T$ are everywhere—in calculus and differential equations and linear algebra. Second, spaces other than $\mathbf{R}^{n}$ are important—we had functions in $\mathbf{V}$ and $\mathbf{W}$. Third, if we differentiate and then integrate, we can multiply their matrices $A^{+}A$.

# Matrix Products AB Match Transformations TS

We have come to something important—the real reason for the rule to multiply matrices. At last we discover why! Two linear transformations $T$ and $S$ are represented by two matrices $A$ and $B$. Now compare $TS$ with the multiplication $AB$:

When we apply the transformation $T$ to the output from $S$, we get $TS$ by this rule: $(TS)(\boldsymbol{u})$ is defined to be $\boldsymbol{T}(S(\boldsymbol{u}))$. The output $S(\boldsymbol{u})$ becomes the input to $T$.

When we apply the matrix $A$ to the output from $B$, we multiply $AB$ by this rule: $(AB)(\boldsymbol{x})$ is defined to be $A(Bx)$. The output $Bx$ becomes the input to $A$.
Matrix multiplication gives the correct matrix $AB$ to represent $TS$.

The transformation $S$ is from a space $\mathbf{U}$ to $\mathbf{V}$. Its matrix $B$ uses a basis $\boldsymbol{u}_{1},\ldots,\boldsymbol{u}_{p}$ for $\mathbf{U}$ and a basis $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ for $\mathbf{V}$. That matrix is $n$ by $p$. The transformation $T$ is from $\mathbf{V}$ to $\mathbf{W}$ as before. Its matrix $A$ must use the same basis $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ for $\mathbf{V}$—this is the output space for $S$ and the input space for $T$. Then the matrix $AB$ matches $TS$.

Multiplication The linear transformation TS starts with any vector u in U, goes to $S(u)$ in V and then to $T(S(u))$ in W. The matrix AB starts with any x in $R^{p}$, goes to Bx in $R^{n}$ and then to ABx in $R^{m}$. The matrix AB correctly represents TS:

$$
TS:\mathbf{U}\to\mathbf{V}\to\mathbf{W}AB:(m\text{ by }n)(n\text{ by }p)=(m\text{ by }p).
$$

Product of transformations TS matches product of matrices AB. An important case is when the spaces U, V, W are the same and their bases are the same $\Rightarrow$ square matrices.

Example 5 $S$ rotates the plane by $\theta$ and $T$ also rotates by $\theta$. Then $TS$ rotates by $2\theta$. This transformation $T^{2}$ corresponds to the rotation matrix $A^{2}$ through $2\theta$:

$$
T=S\quad A=B\quad T^{2}=\text{rotation by }2\theta\quad A^{2}=\begin{bmatrix}\cos2\theta&-\sin2\theta\\\sin2\theta&\cos2\theta\end{bmatrix}.\tag{4}
$$

$$
A^{2}=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}=\begin{bmatrix}\cos^{2}\theta-\sin^{2}\theta&-2\sin\theta\cos\theta\\2\sin\theta\cos\theta&\cos^{2}\theta-\sin^{2}\theta\end{bmatrix}.\tag{5}
$$

Comparing (4) with (5) produces $\cos2\theta=\cos^{2}\theta-\sin^{2}\theta$ and $\sin2\theta=2\sin\theta\cos\theta$.

<!-- page 333 -->

Example 6 $S$ rotates by the angle $\theta$ and $T$ rotates by $-\theta$. Then $TS=I$ leads to $AB=I$. In this case $T(S(\boldsymbol{u}))$ is $\boldsymbol{u}$. We rotate forward and back. For the matrices to match, $AB\boldsymbol{x}$ must be $\boldsymbol{x}$. The matrices with $\theta$ and $-\theta$ are inverses.

$$
AB=\begin{bmatrix}\cos\theta&\sin\theta\\-\sin\theta&\cos\theta\end{bmatrix}\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}=\begin{bmatrix}\cos^{2}\theta+\sin^{2}\theta&0\\0&\cos^{2}\theta+\sin^{2}\theta\end{bmatrix}=I.
$$

# Choosing the Best Bases

Now comes the final step in this section of the book. Choose bases that diagonalize the matrix. With the standard basis (the columns of $I$) our transformation $T$ produces some matrix $A$—probably not diagonal. That same $T$ is represented by different matrices when we choose different bases. The two great choices are eigenvectors and singular vectors:

Eigenvectors If $T$ transforms $\mathbf{R}^{n}$ to $\mathbf{R}^{n}$, its matrix $A$ is square. If there are $n$ independent eigenvectors, choose those as the input and output basis. In this good basis, the matrix for $T$ is the diagonal eigenvalue matrix $\Lambda$.

Example 7 The projection matrix $T$ projects every $\boldsymbol{v}=(x,y)$ in $\mathbf{R}^{2}$ onto the line $y=-x$. Using the standard basis, $\boldsymbol{v}_{1}=(1,0)$ projects to $T(\boldsymbol{v}_{1})=\left(\frac{1}{2},-\frac{1}{2}\right)$. For $\boldsymbol{v}_{2}=(0,1)$ the projection is $T(\boldsymbol{v}_{2})=\left(-\frac{1}{2},\frac{1}{2}\right)$. Those are the columns of $A$:

Projection matrix
Standard bases
Not diagonal

$$
A=\begin{bmatrix}\frac{1}{2}&-\frac{1}{2}\\-\frac{1}{2}&\frac{1}{2}\end{bmatrix}\text{ has }A^{\text{T}}=A\text{ and }A^{2}=A.
$$

Now comes the main point of eigenvectors. Make them the basis vectors ! Diagonalize !

When the basis vectors are eigenvectors, the matrix becomes diagonal.

$\boldsymbol{v}_{1}=\boldsymbol{w}_{1}=(1,-1)$ projects to itself : $T(\boldsymbol{v}_{1})=\boldsymbol{v}_{1}$ and $\lambda_{1}=1$

$\boldsymbol{v}_{2}=\boldsymbol{w}_{2}=(1,1)$ projects to zero : $T(\boldsymbol{v}_{2})=\boldsymbol{0}$ and $\lambda_{2}=0$

$$
\textbf{Eigenvector bases Diagonal matrix}$\quad\text{The new matrix is }\begin{bmatrix}1&0\\0&0\end{bmatrix}=\begin{bmatrix}\lambda_{1}&0\\0&\lambda_{2}\end{bmatrix}=\Lambda.\tag{6}
$$

Eigenvectors are the perfect basis vectors. They produce the eigenvalue matrix $\Lambda$.

What about other choices of input basis = output basis? Put those basis vectors into the columns of $B$. We saw above that the change of basis matrices (between standard basis and new basis) are $B_{\text{in}}=B$ and $B_{\text{out}}=B^{-1}$. The new matrix for $T$ is similar to $A$:

$A_{new}=B^{-1}AB$ in the new basis of $b$'s is similar to $A$ in the standard basis :

$$
A_{b's\text{ to }b's}=B^{-1}{}_{\text{standard to }b's}\quad A_{\text{standard}}\quad B_{b's\text{ to standard}}\tag{7}
$$

I used the multiplication rule for the transformation $ITI$ and the matrices $B^{-1}AB$.

<!-- page 334 -->

Finally we allow different spaces $V$ and $W$, and different bases $v$'s and $w$'s. When we know $T$ and we choose bases, we get a matrix $A$. Probably $A$ is not symmetric or even square. But we can always choose $v$'s and $w$'s that produce a diagonal matrix. This will be the singular value matrix $\Sigma=\text{diag}(\sigma_{1},\ldots,\sigma_{r})$ in the decomposition $A=U\Sigma V^{T}$.

Singular vectors The SVD says that $U^{-1}AV=\Sigma$. The right singular vectors $v_{1},\ldots,v_{n}$ will be the input basis. The left singular vectors $u_{1},\ldots,u_{m}$ will be the output basis. By the rule for matrix multiplication, the matrix for the same transformation in these new bases is $B_{out}^{-1}AB_{in}=U^{-1}AV=\Sigma$. Diagonal !

I can’t say that $\Sigma$ is “similar” to $A$. We are working now with two bases, input and output. But those are orthonormal bases and they preserve the lengths of vectors. Following a good suggestion by David Vogan, I propose that we say: $\Sigma$ is “isometric” to $A$.

Definition $C=Q_{1}^{-1}AQ_{2}$ is isometric to $A$ if $Q_{1}$ and $Q_{2}$ are orthogonal.

Example 8 To construct the matrix $A$ for the transformation $T=\frac{d}{dx}$, we chose the input basis $1,x,x^{2},x^{3}$ and the output basis $1,x,x^{2}$. The matrix $A$ was simple but unfortunately it wasn't diagonal. But we can take each basis in the opposite order.

Now the input basis is $x^{3}$, $x^{2}$, $x$, 1 and the output basis is $x^{2}$, $x$, 1. The change of basis matrices $B_{\text{in}}$ and $B_{\text{out}}$ are permutations. The matrix for $T(\boldsymbol{u})=d\boldsymbol{u}/dx$ with the new bases is the diagonal singular value matrix $\boldsymbol{B}_{\text{out}}^{-1}\boldsymbol{A}\boldsymbol{B}_{\text{in}}=\boldsymbol{\Sigma}$ with $\sigma$'s = 3, 2, 1:

$$
B_{\text{out}}^{-1}AB_{\text{in}}=\begin{bmatrix}&&1\\&1&\\1&&\end{bmatrix}\begin{bmatrix}0&\mathbf{1}&0&0\\0&0&\mathbf{2}&0\\0&0&0&\mathbf{3}\end{bmatrix}\begin{bmatrix}&&&1\\&&1&\\&1&&\\1&&&\end{bmatrix}=\begin{bmatrix}\mathbf{3}&0&0&0\\0&\mathbf{2}&0&0\\0&0&\mathbf{1}&0\end{bmatrix}.\tag{8}
$$

Well, this was a tough section. We found that $x^{3}$, $x^{2}$, $x$ have derivatives $3x^{2}$, $2x$, $1$.

# REVIEW OF THE KEY IDEAS

1. If we know $T(\boldsymbol{v}_{1}),\ldots,T(\boldsymbol{v}_{n})$ for a basis, linearity will determine all other $T(\boldsymbol{v})$.

2. $\left\{\begin{array}{l}\text{Linear transformation }T\\\text{Input basis }\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}\\\text{Output basis }\boldsymbol{w}_{1},\ldots,\boldsymbol{w}_{m}\end{array}\right\}\to\begin{array}{l}\text{Matrix }A\text{ (}m\text{ by }n\text{)}\\\text{represents }T\\\text{in these bases}\end{array}$    $\begin{array}{l}\text{Column }j\text{ of }A\text{ is }a_{1j}\text{ to }a_{mj}\\\text{exactly when }T(\boldsymbol{v}_{j})=a_{1j}\boldsymbol{w}_{1}+\cdots+a_{mj}\boldsymbol{w}_{m}\end{array}$

3. The change of basis matrix $B=W^{-1}V=B_{\text{out}}^{-1}B_{\text{in}}$ represents the identity $T(\boldsymbol{v})=\boldsymbol{v}$.

4. If $A$ and $B$ represent $T$ and $S$, and the output basis for $S$ is the input basis for $T$, then the matrix $AB$ represents the transformation $T(S(\boldsymbol{u}))$.

5. The best input-output bases are eigenvectors and/or singular vectors of A. Then

$$
B^{-1}AB=\Lambda=\text{eigenvalues}\qquad B_{\text{out}}^{-1}AB_{\text{in}}=\Sigma=\text{singular values.}
$$

<!-- page 335 -->

# Problem Set 8.2

# Questions 1–4 extend the first derivative example to higher derivatives.

1 The transformation $S$ takes the second derivative. Keep $1,x,x^{2},x^{3}$ as the input basis $v_{1},v_{2},v_{3},v_{4}$ and also as output basis $w_{1},w_{2},w_{3},w_{4}$. Write $S(v_{1}),S(v_{2}),S(v_{3}),S(v_{4})$ in terms of the $w$'s. Find the 4 by 4 matrix $A_{2}$ for $S$.

2 What functions have $S(\boldsymbol{v})=\boldsymbol{0}$? They are in the kernel of the second derivative S. What vectors are in the nullspace of its matrix $A_{2}$ in Problem 1?

3 The second derivative $A_{2}$ is not the square of a rectangular first derivative matrix $A_{1}$:

$$
A_{1}=\left[\begin{array}{l l l l}0&1&0&0\\0&0&2&0\\0&0&0&3\end{array}\right]\text{ does not allow }A_{1}^{2}=A_{2}.
$$

Add a zero row 4 to $A_{1}$ so that output space = input space. Compare $A_{1}^{2}$ with $A_{2}$. Conclusion: We want output basis = _____ basis. Then m = n.

4 (a) The product TS of first and second derivatives produces the third derivative. Add zeros to make 4 by 4 matrices, then compute $A_{1}A_{2}=A_{3}$.

(b) The matrix $A_{2}^{2}$ corresponds to $S^{2}=fourth$ derivative. Why is this zero?

# Questions 5–9 are about a particular transformation $T$ and its matrix $A$.

5 With bases $v_{1}$, $v_{2}$, $v_{3}$ and $w_{1}$, $w_{2}$, $w_{3}$, suppose $T(v_{1})=w_{2}$ and $T(v_{2})=T(v_{3})=w_{1}+w_{3}$. T is a linear transformation. Find the matrix A and multiply by the vector $(1,1,1)$. What is the output from T when the input is $v_{1}+v_{2}+v_{3}$?

6 Since $T(\boldsymbol{v}_{2})=T(\boldsymbol{v}_{3})$, the solutions to $T(\boldsymbol{v})=\boldsymbol{0}$ are $\boldsymbol{v}=\underline{\text{____}}$. What vectors are in the nullspace of $A?$ Find all solutions to $T(\boldsymbol{v})=\boldsymbol{w}_{2}$.

7 Find a vector that is not in the column space of $A$. Find a combination of $w$'s that is not in the range of the transformation $T$.

8 You don't have enough information to determine $T^{2}$. Why is its matrix not necessarily $A^{2}$? What more information do you need?

9 Find the rank of A. The rank is not the dimension of the whole output space W. It is the dimension of the _____ of T.

# Questions 10–13 are about invertible linear transformations.

10 Suppose $T(\boldsymbol{v}_{1})=\boldsymbol{w}_{1}+\boldsymbol{w}_{2}+\boldsymbol{w}_{3}$ and $T(\boldsymbol{v}_{2})=\boldsymbol{w}_{2}+\boldsymbol{w}_{3}$ and $T(\boldsymbol{v}_{3})=\boldsymbol{w}_{3}$. Find the matrix A for T using these basis vectors. What input vector v gives $T(\boldsymbol{v})=\boldsymbol{w}_{1}$?

11 Invert the matrix $A$ in Problem 10. Also invert the transformation $T$—what are $T^{-1}(w_{1})$ and $T^{-1}(w_{2})$ and $T^{-1}(w_{3})$?

12 Which of these are true and why is the other one ridiculous?

(a) $T^{-1}T=I$ (b) $T^{-1}(T(\boldsymbol{v}_{1}))=\boldsymbol{v}_{1}$ (c) $T^{-1}(T(\boldsymbol{w}_{1}))=\boldsymbol{w}_{1}$.

<!-- page 336 -->

13 Suppose the spaces $\mathbf{V}$ and $\mathbf{W}$ have the same basis $v_{1},v_{2}$.

(a) Describe a transformation $T$ (not $I$) that is its own inverse.

(b) Describe a transformation $T$ (not $I$) that equals $T^{2}$.

(c) Why can't the same $T$ be used for both (a) and (b)?

# Questions 14–19 are about changing the basis.

14 (a) What matrix $B$ transforms $(1,0)$ into $(2,5)$ and transforms $(0,1)$ to $(1,3)$?

(b) What matrix $C$ transforms $(2,5)$ to $(1,0)$ and $(1,3)$ to $(0,1)$?

(c) Why does no matrix transform $(2,6)$ to $(1,0)$ and $(1,3)$ to $(0,1)$?

(a) What matrix $M$ transforms $(1,0)$ and $(0,1)$ to $(r,t)$ and $(s,u)$?

(b) What matrix $N$ transforms $(a,c)$ and $(b,d)$ to $(1,0)$ and $(0,1)$?

(c) What condition on $a$, $b$, $c$, $d$ will make part (b) impossible?

16 (a) How do $M$ and $N$ in Problem 15 yield the matrix that transforms $(a,c)$ to $(r,t)$ and $(b,d)$ to $(s,u)$?

(b) What matrix transforms $(2,5)$ to $(1,1)$ and $(1,3)$ to $(0,2)$?

17 If you keep the same basis vectors but put them in a different order, the change of basis matrix $B$ is a _____ matrix. If you keep the basis vectors in order but change their lengths, $B$ is a _____ matrix.

18 The matrix that rotates the axis vectors $(1,0)$ and $(0,1)$ through an angle $\theta$ is $Q$. What are the coordinates $(a,b)$ of the original $(1,0)$ using the new (rotated) axes? This inverse can be tricky. Draw a figure or solve for $a$ and $b$:

$$
Q=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\quad\begin{bmatrix}1\\0\end{bmatrix}=a\begin{bmatrix}\cos\theta\\\sin\theta\end{bmatrix}+b\begin{bmatrix}-\sin\theta\\\cos\theta\end{bmatrix}.
$$

19 The matrix that transforms $(1,0)$ and $(0,1)$ to $(1,4)$ and $(1,5)$ is $B=____$. The combination $a(1,4)+b(1,5)$ that equals $(1,0)$ has $(a,b)=($ , $)$. How are those new coordinates of $(1,0)$ related to $B$ or $B^{-1}$?

# Questions 20–23 are about the space of quadratic polynomials $y=A+Bx+Cx^{2}$.

20 The parabola $w_{1}=\frac{1}{2}(x^{2}+x)$ equals one at $x=1$, and zero at $x=0$ and $x=-1$. Find the parabolas $w_{2}$, $w_{3}$, and then find $y(x)$ by linearity.

(a) $w_{2}$ equals one at $x=0$ and zero at $x=1$ and $x=-1$.

(b) $w_{3}$ equals one at $x=-1$ and zero at $x=0$ and $x=1$.

(c) $\boldsymbol{y}(x)$ equals 4 at $x=1$ and 5 at $x=0$ and 6 at $x=-1$. Use $w_{1}$, $w_{2}$, $w_{3}$.

21 One basis for second-degree polynomials is $\boldsymbol{v}_{1}=1$ and $\boldsymbol{v}_{2}=x$ and $\boldsymbol{v}_{3}=x^{2}$. Another basis is $\boldsymbol{w}_{1},\boldsymbol{w}_{2},\boldsymbol{w}_{3}$ from Problem 20. Find two change of basis matrices, from the $\boldsymbol{w}$'s to the $\boldsymbol{v}$'s and from the $\boldsymbol{v}$'s to the $\boldsymbol{w}$'s.

<!-- page 337 -->

22 What are the three equations for $A$, $B$, $C$ if the parabola $y=A+Bx+Cx^{2}$ equals 4 at $x=a$ and 5 at $x=b$ and 6 at $x=c$? Find the determinant of the 3 by 3 matrix. That matrix transforms values like 4, 5, 6 to parabolas $y$—or is it the other way?

23 Under what condition on the numbers $m_{1},m_{2},\ldots,m_{9}$ do these three parabolas give a basis for the space of all parabolas $a+bx+cx^{2}$?

$$
\boldsymbol{v}_{1}=m_{1}+m_{2}x+m_{3}x^{2},\quad\boldsymbol{v}_{2}=m_{4}+m_{5}x+m_{6}x^{2},\quad\boldsymbol{v}_{3}=m_{7}+m_{8}x+m_{9}x^{2}.
$$

24 The Gram-Schmidt process changes a basis $a_{1},a_{2},a_{3}$ to an orthonormal basis $q_{1},q_{2},q_{3}$. These are columns in $A=QR$. Show that $R$ is the change of basis matrix from the $a$'s to the $q$'s ($a_{2}$ is what combination of $q$'s when $A=QR$?).

25 Elimination changes the rows of $A$ to the rows of $U$ with $A=LU$. Row 2 of $A$ is what combination of the rows of $U$? Writing $A^{T}=U^{T}L^{T}$ to work with columns, the change of basis matrix is $B=L^{T}$. We have bases if the matrices are _____.

26 Suppose $\boldsymbol{v}_{1}$, $\boldsymbol{v}_{2}$, $\boldsymbol{v}_{3}$ are eigenvectors for $T$. This means $T(\boldsymbol{v}_{i})=\lambda_{i}\boldsymbol{v}_{i}$ for $i=1,2,3$. What is the matrix for $T$ when the input and output bases are the $\boldsymbol{v}$'s?

27 Every invertible linear transformation can have $I$ as its matrix! Choose any input basis $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$. For output basis choose $\boldsymbol{w}_{i}=T(\boldsymbol{v}_{i})$. Why must $T$ be invertible?

28 Using $v_{1}=w_{1}$ and $v_{2}=w_{2}$ find the standard matrix for these $T$'s:
(a) $T(v_{1})=0$ and $T(v_{2})=3v_{1}$ (b) $T(v_{1})=v_{1}$ and $T(v_{1}+v_{2})=v_{1}$.

29 Suppose $T$ reflects the $xy$ plane across the $x$ axis and $S$ is reflection across the $y$ axis. If $\boldsymbol{v}=(x,y)$ what is $S(T(\boldsymbol{v}))$? Find a simpler description of the product $ST$.

30 Suppose $T$ is reflection across the $45^{\circ}$ line, and $S$ is reflection across the $y$ axis. If $\boldsymbol{v}=(2,1)$ then $T(\boldsymbol{v})=(1,2)$. Find $S(T(\boldsymbol{v}))$ and $T(S(\boldsymbol{v}))$. Usually $ST\neq TS$.

31 The product of two reflections is a rotation. Multiply these reflection matrices to find the rotation angle:

$$
\begin{bmatrix}\cos2\theta&\sin2\theta\\\sin2\theta&-\cos2\theta\end{bmatrix}\quad\begin{bmatrix}\cos2\alpha&\sin2\alpha\\\sin2\alpha&-\cos2\alpha\end{bmatrix}.
$$

32 Suppose $A$ is a 3 by 4 matrix of rank $r=2$, and $T(\boldsymbol{v})=A\boldsymbol{v}$. Choose input basis vectors $\boldsymbol{v}_{1},\boldsymbol{v}_{2}$ from the row space of $A$ and $\boldsymbol{v}_{3},\boldsymbol{v}_{4}$ from the nullspace. Choose output basis vectors $\boldsymbol{w}_{1}=A\boldsymbol{v}_{1}$, $\boldsymbol{w}_{2}=A\boldsymbol{v}_{2}$ in the column space and $\boldsymbol{w}_{3}$ from the nullspace of $A^{T}$. What specially simple matrix represents $T$ in these special bases?

33 The space M of 2 by 2 matrices has the basis $v_{1},v_{2},v_{3},v_{4}$ in Worked Example 8.2 A. Suppose T multiplies each matrix by $\begin{bmatrix}a&b\\c&d\end{bmatrix}$. With w's equal to v's, what 4 by 4 matrix A represents this transformation T on matrix space?

34 True or False: If we know $T(\boldsymbol{v})$ for $n$ different nonzero vectors in $\mathbf{R}^{n}$, then we know $T(\boldsymbol{v})$ for every vector $\boldsymbol{v}$ in $\mathbf{R}^{n}$.

<!-- page 338 -->

# 8.3 The Search for a Good Basis

1 With a new input basis $B_{\text{in}}$ and output basis $B_{\text{out}}$, every matrix $A$ becomes $B_{\text{out}}^{-1}AB_{\text{in}}$.
2 $B_{\text{in}}=B_{\text{out}}$ = “generalized eigenvectors of $A$” produces the Jordan form $J=B^{-1}AB$.
3 The Fourier matrix $F=B_{\text{in}}=B_{\text{out}}$ diagonalizes every circulant matrix (use the FFT).
4 Sines, cosines, $e^{ikx}$, Legendre and Chebyshev: those are great bases for function space.

This is an important section of the book. The first chapters prepared the way by explaining the idea of a basis. Chapter 6 introduced the eigenvectors $x$ and Chapter 7 found singular vectors $v$ and $u$. Those basis vectors are two winners but many other choices are very valuable. So many computations begin with a choice of basis.

The input basis vectors will be the columns of $B_{\text{in}}$. The output basis vectors will be the columns of $B_{\text{out}}$. Always $B_{\text{in}}$ and $B_{\text{out}}$ are invertible—basis vectors are independent!

Pure algebra If $A$ is the matrix for a transformation $T$ in the standard basis, then

$$
B_{\text{out}}^{-1}AB_{\text{in}}\text{ is the matrix in the new bases.}\tag{1}
$$

The standard basis vectors are the columns of the identity: $B_{\text{in}}=I_{\text{n}\times\text{n}}$ and $B_{\text{out}}=I_{\text{m}\times\text{m}}$. Now we are choosing special bases to make the matrix clearer and simpler than A. When $B_{\text{in}}=B_{\text{out}}=B$, the square matrix $B^{-1}AB$ is similar to A: same eigenvalues.

Applied algebra Applications are all about choosing good bases. Here are four important choices for vectors and three choices for functions. Eigenvectors and singular vectors led to $\Lambda$ and $\Sigma$ in Section 8.2. The Jordan form is new.

1 $B_{in}=B_{out}=eigenvector\ matrix\ X$. Then $X^{-1}AX=eigenvalues\ in\ \Lambda$. This choice requires $A$ to be a square matrix with $n$ independent eigenvectors. “$A$ must be diagonalizable.” We get $\Lambda$ when $B_{in}=B_{out}$ is the eigenvector matrix $X$.

2 $B_{\text{in}}=V$ and $B_{\text{out}}=U$: singular vectors of A. Then $U^{-1}AV=diagonal\Sigma$. $\Sigma$ is the singular value matrix (with $\sigma_{1},\ldots,\sigma_{r}$ on its diagonal) when $B_{\text{in}}$ and $B_{\text{out}}$ are the singular vector matrices V and U. Recall that those columns of $B_{\text{in}}$ and $B_{\text{out}}$ are orthonormal eigenvectors of $A^{T}A$ and $AA^{T}$. Then $A=U\Sigma V^{T}$ gives $\Sigma=U^{-1}AV$.

3 $B_{in}=B_{out}=generalized\ eigenvectors\ of\ A$. Then $B^{-1}AB=Jordan\ form\ J$. A is a square matrix but it may only have s independent eigenvectors. (If s = n then B is X and J is $\Lambda$.) In all cases Jordan constructed n - s additional “generalized” eigenvectors, aiming to make the Jordan form J as diagonal as possible:

i) There are $s$ square blocks along the diagonal of $J$.

ii) Each block has one eigenvalue $\lambda$, one eigenvector, and $1$'s above the diagonal.

The best $J$ has $n$ $1\times1$ blocks, each containing an eigenvalue. Then $J=\Lambda$ (diagonal).

<!-- page 339 -->

Example 1 This Jordan matrix $J$ has eigenvalues $\lambda=2,2,3,3$ (two double eigenvalues). Those eigenvalues lie along the diagonal because $J$ is triangular. There are two independent eigenvectors for $\lambda=2$, but there is only one line of eigenvectors for $\lambda=3$. This will be true for every matrix $C=BJB^{-1}$ that is similar to $J$.

Jordan matrix $J=\begin{bmatrix}2&&&\\&2&&\\&&\begin{bmatrix}3&1\\0&3\end{bmatrix}\end{bmatrix}$ Two 1 by 1 blocks One 2 by 2 block $J$ has 3 eigenvectors Eigenvalues 2, 2, 3, 3

Two eigenvectors for $\lambda=2$ are $\boldsymbol{x}_{1}=(1,0,0,0)$ and $\boldsymbol{x}_{2}=(0,1,0,0)$. One eigenvector for $\lambda=3$ is $\boldsymbol{x}_{3}=(0,0,1,0)$. The “generalized eigenvector” for this Jordan matrix is the fourth standard basis vector $\boldsymbol{x}_{4}=(0,0,0,1)$. The eigenvectors for $J$ (normal and generalized) are just the columns $\boldsymbol{x}_{1}$, $\boldsymbol{x}_{2}$, $\boldsymbol{x}_{3}$, $\boldsymbol{x}_{4}$ of the identity matrix $I$.

Notice $(J-3I)x_{4}=x_{3}$. The generalized eigenvector $x_{4}$ connects to the true eigenvector $x_{3}$. A true $x_{4}$ would have $(J-3I)x_{4}=0$, but that doesn't happen here!

Every matrix $C=BJB^{-1}$ that is similar to this $J$ will have true eigenvectors $b_{1},b_{2},b_{3}$ in the first three columns of $B$. The fourth column of $B$ will be a generalized eigenvector $b_{4}$ of $C$, tied to the true $b_{3}$. Here is a quick proof that uses $Bx_{3}=b_{3}$ and $Bx_{4}=b_{4}$ to show: The fourth column $b_{4}$ is tied to $b_{3}$ by $(C-3I)b_{4}=b_{3}$.

$$
(BJB^{-1}-3I)\boldsymbol{b}_{4}=BJ\boldsymbol{x}_{4}-3B\boldsymbol{x}_{4}=B(J-3I)\boldsymbol{x}_{4}=B\boldsymbol{x}_{3}=\boldsymbol{b}_{3}.\tag{2}
$$

The point of Jordan’s theorem is that every square matrix $A$ has a complete set of eigenvectors and generalized eigenvectors. When those go into the columns of $B$, the matrix $B^{-1}AB=J$ is in Jordan form. Based on Example 1, here is a description of $J$.

# The Jordan Form

For every $A$, we want to choose $B$ so that $B^{-1}AB$ is as nearly diagonal as possible. When $A$ has a full set of $n$ eigenvectors, they go into the columns of $B$. Then $B=X$. The matrix $X^{-1}AX$ is diagonal, period. This is the Jordan form of $A$—when $A$ can be diagonalized. In the general case, eigenvectors are missing and $\Lambda$ can't be reached.

Suppose $A$ has $s$ independent eigenvectors. Then it is similar to a Jordan matrix with $s$ blocks. Each block has an eigenvalue on the diagonal with 1's just above it. This block accounts for exactly one eigenvector of $A$. Then $B$ contains generalized eigenvectors as well as ordinary eigenvectors.

When there are $n$ eigenvectors, all $n$ blocks will be 1 by 1. In that case $J=\Lambda$.

The Jordan form solves the differential equation $du/dt=Au$ for any square matrix $A=BJB^{-1}$. The solution $e^{At}u(0)$ becomes $u(t)=Be^{Jt}B^{-1}u(0)$. $J$ is triangular and its matrix exponential $e^{Jt}$ involves $e^{\lambda t}$ times powers $1,t,\ldots,t^{s-1}$. Overall the Jordan form deals optimally with repeated eigenvalues.

<!-- page 340 -->

(Jordan form) If $A$ has $s$ independent eigenvectors, it is similar to a matrix $J$ that has $s$ Jordan blocks $J_{1},\ldots,J_{s}$ on its diagonal. $B$ contains “generalized eigenvectors”:

$$
JordanformofA\qquad B^{-1}AB=\begin{bmatrix}J_{1}&&\\&\ddots&\\&&J_{s}\end{bmatrix}=J.\tag{3}
$$

Each block $J_{i}$ has one eigenvalue $\lambda_{i}$, one eigenvector, and 1's just above the diagonal :

$$
JordanblockinJ\qquad J_{i}=\left[\begin{array}{c c c c}\lambda_{i}&1&&\\&\cdot&\\&&\cdot&1\\&&&\lambda_{i}\end{array}\right].\tag{4}
$$

Matrices are similar if they share the same Jordan form $J$—not otherwise.

The Jordan form $J$ has an off-diagonal 1 for each missing eigenvector (and the 1's are next to the eigenvalues). In every family of similar matrices, we are picking one outstanding member called $J$. It is nearly diagonal (or if possible completely diagonal). We can quickly solve $d\boldsymbol{u}/dt=J\boldsymbol{u}$ and take powers $J^{k}$. Every other matrix in the family has the form $BJB^{-1}$.

Jordan’s Theorem is proved in my textbook Linear Algebra and Its Applications. Please refer to that book (or more advanced books) for the proof. The reasoning is rather intricate and in actual computations the Jordan form is not at all popular—its calculation is not stable. A slight change in $A$ will separate the repeated eigenvalues and remove the off-diagonal $1$’s—switching Jordan to a diagonal $\Lambda$.

Proved or not, you have caught the central idea of similarity—to make $A$ as simple as possible while preserving its essential properties. The best basis $B$ gives $B^{-1}AB=J$.

Question Find the eigenvalues and all possible Jordan forms if $A^{2}=$ zero matrix.

Answer The eigenvalues must all be zero, because $Ax=\lambda x$ leads to $A^{2}x=\lambda^{2}x=0x$. The Jordan form of $A$ has $J^{2}=0$ because $J^{2}=(B^{-1}AB)(B^{-1}AB)=B^{-1}A^{2}B=0$. Every block in $J$ has $\lambda=0$ on the diagonal. Look at $J_{k}^{2}$ for block sizes 1, 2, 3:

$$
\left[0\right]^{2}=\left[0\right]\quad\left[0\quad1\atop0\quad0\right]^{2}=\left[0\quad0\atop0\quad0\right]\quad\left[0\quad1\quad0\atop0\quad0\quad1\atop0\quad0\quad0\right]^{2}=\left[0\quad0\quad1\atop0\quad0\quad0\atop0\quad0\quad0\right]
$$

Conclusion: If $J^{2}=0$ then all block sizes must be 1 or 2. $J^{2}$ is not zero for 3 by 3. The maximum rank of $J$ is $n/2$, when there are $n/2$ blocks, each of size 2 and rank 1.

<!-- page 341 -->

Now come three great bases of applied mathematics: Fourier, Legendre, and Chebyshev. Their discrete forms are vectors in $\mathbf{R}^{n}$. Their continuous forms are functions. Since they are chosen once and for all, without knowing the matrix $A$, these bases $B_{\text{in}}=B_{\text{out}}$ probably don't diagonalize $A$. But for many important matrices $A$ in applied mathematics, the matrices $B^{-1}AB$ are close to diagonal.

4 $B_{in}=B_{out}=$ Fourier matrix $F$ Then $Fx$ is a Discrete Fourier Transform of $x$.
Those words are telling us: The Fourier matrix with columns = eigenvectors of $P$ in equation (6) is important. Those are good basis vectors to work with.
We ask: Which matrices are diagonalized by $F?$ This time we are starting with the eigenvectors $(1,\lambda,\lambda^{2},\lambda^{3})$ and finding the matrices that have those eigenvectors:

$$
\text{If }\boldsymbol{\lambda}^{4}=\mathbf{1}\text{ then}\quad P\boldsymbol{x}=\left[\begin{array}{cccc}0&1&0&0\\0&0&1&0\\0&0&0&1\\1&0&0&0\end{array}\right]\left[\begin{array}{c}1\\\lambda\\\lambda^{2}\\\lambda^{3}\end{array}\right]=\lambda\left[\begin{array}{c}1\\\lambda\\\lambda^{2}\\\lambda^{3}\end{array}\right]=\lambda\boldsymbol{x}.\tag{5}
$$

$P$ is a permutation matrix. The equation $Px=\lambda x$ says that $x$ is an eigenvector and $\lambda$ is an eigenvalue of $P$. Notice how the fourth row of this vector equation is $1=\lambda^{4}$. That rule for $\lambda$ makes everything work.

Does this give four different eigenvalues $\lambda$? Yes. The four numbers $\lambda=1,i,-1,-i$ all satisfy $\lambda^{4}=1$. (You know $i^{2}=-1$. Squaring both sides gives $i^{4}=1$.) So those four numbers are the eigenvalues of $P$, each with its eigenvector $\boldsymbol{x}=(1,\lambda,\lambda^{2},\lambda^{3})$. The eigenvector matrix $F$ diagonalizes the permutation matrix $P$ above :

Eigenvalue matrix $\Lambda$ for $P$ $\begin{bmatrix}1&&&\\&i&&\\&&-1&\\&&&-i\end{bmatrix}$ Eigenvector matrix is Fourier matrix $F$ $\begin{bmatrix}1&1&1&1\\1&i&-1&-i\\1&i^{2}&1&(-i)^{2}\\1&i^{3}&-1&(-i)^{3}\end{bmatrix}$ (6)

Those columns of $F$ are orthogonal. They are eigenvectors of $P$ and every circulant matrix $C=c_{0}I+c_{1}P+c_{2}P^{2}+c_{3}P^{3}$. Unfortunately this Fourier matrix $F$ is complex (it is the most important complex matrix in the world). Multiplications $Fx$ are done millions of times very quickly, by the Fast Fourier Transform.

Circulant matrix $C=\begin{bmatrix}c_{0}&c_{1}&c_{2}&c_{3}\\c_{3}&c_{0}&c_{1}&c_{2}\\c_{2}&c_{3}&c_{0}&c_{1}\\c_{1}&c_{2}&c_{3}&c_{0}\end{bmatrix}$ has four eigenvectors in the Fourier matrix $F$ has four eigenvalues in the vector $Fc$ $\lambda=c_{0}+c_{1}+c_{2}+c_{3}$ has eigenvector $(1,1,1,1)$

For more about circulant matrices please see Section 6.4.

<!-- page 342 -->

Circulant matrices have constant diagonals. The same number $c_{0}$ goes down the main diagonal. The number $c_{1}$ is on the diagonal above, and that diagonal “wraps around” or “circles around” to the southwest corner of $C$. This explains the name circulant and it indicates that these matrices are periodic or cyclic. Even the powers of $\lambda$ cycle around because $\lambda^{4}=1$ leads to $\lambda^{5},\lambda^{6},\lambda^{7},\lambda^{8}=\lambda,\lambda^{2},\lambda^{3},\lambda^{4}$.

Constancy down the diagonals is a crucial property. It corresponds to constant coefficients in a differential equation. This is exactly when Fourier works perfectly!

The equation $\frac{d^{2}u}{dt^{2}}=-u$ is solved by $u=c_{0}\cos t+c_{1}\sin t$.

The equation $\frac{d^{2}u}{dt^{2}}=tu$ cannot be solved by elementary functions.

These equations are linear. The first is the oscillation equation for a simple spring. It is Newton's Law $f=ma$ with mass $m=1$, $a=d^{2}u/dt^{2}$, and force $f=-u$. Constant coefficients produce the differential equations that you can really solve.

The equation $u''=tu$ has a variable coefficient $t$. This is Airy's equation in physics and optics (it was derived to explain a rainbow). The solutions change completely when $t$ passes through zero, and those solutions require infinite series. We won't go there.

The point is that equations with constant coefficients have simple solutions like $e^{\lambda t}$. You discover $\lambda$ by substituting $e^{\lambda t}$ into the differential equation. That number $\lambda$ is like an eigenvalue. For $u=\cos t$ and $u=\sin t$ the number is $\lambda=i$. Euler's great formula $e^{it}=\cos t+i\sin t$ introduces complex numbers as we saw in the eigenvalues of $P$ and $C$.

# Bases for Function Space

For functions of $x$, the first basis I would think of contains the powers $1,x,x^{2},x^{3},\ldots$. Unfortunately this is a terrible basis. Those functions $x^{n}$ are just barely independent. $x^{10}$ is almost a combination of other basis vectors $1,x,\ldots,x^{9}$. It is virtually impossible to compute with this “ill-conditioned” basis.

If we had vectors instead of functions, the test for a good basis would look at $B^{\mathrm{T}}B$. This matrix contains all inner products between the basis vectors (columns of $B$). The basis is orthonormal when $B^{\mathrm{T}}B=I$. That is best possible. But the basis $1,x,x^{2},\ldots$ produces the evil Hilbert matrix: $B^{\mathrm{T}}B$ has an enormous ratio between its largest and smallest eigenvalues. A large condition number signals an unhappy choice of basis. When the integrals go from $x=0$ to $x=1$, the inner product of $x^{i}$ with $x^{j}$ is

$$
\int_{0}^{1}x^{i}x^{j}dx=\left.\frac{x^{i+j+1}}{i+j+1}\right]_{x=0}^{x=1}=\frac{1}{i+j+1}=\text{entries of Hilbert matrix }B^{\text{T}}B
$$

Note Now the columns of $B$ are functions instead of vectors. We still use $B^{\mathrm{T}}B$ to test for independence. So we need to know the dot product (inner product is a better name) of two functions—those are the numbers in $B^{\mathrm{T}}B$.

<!-- page 343 -->

The dot product of vectors is just $x^{T}y=x_{1}y_{1}+\cdots+x_{n}y_{n}$. The inner product of functions will integrate instead of adding, but the idea is completely parallel:

Inner product $(f,g)=\int f(x)g(x)dx$

Complex inner product $(f,g)=\int\overline{f(x)}g(x)dx$, $\overline{f}=$ complex conjugate

Weighted inner product $(f,g)_{w}=\int w(x)\overline{f(x)}g(x)dx$, $w=$ weight function

# Orthogonal Bases for Function Space

Here are the three leading even-odd bases for theoretical and numerical computations:

```
5. The Fourier basis
1, $\sin x$, $\cos x$, $\sin 2x$, $\cos 2x$, $\dots$
6. The Legendre basis
1, $x$, $x^{2} - \frac{1}{3}$, $x^{3} - \frac{3}{5}x$, $\dots$
7. The Chebyshev basis
1, $x$, $2x^{2} - 1$, $4x^{3} - 3x$, $\dots$
```

The Fourier basis functions (sines and cosines) are all periodic. They repeat over every $2\pi$ interval because $\cos(x+2\pi)=\cos x$ and $\sin(x+2\pi)=\sin x$. So this basis is especially good for functions $f(x)$ that are themselves periodic : $f(x+2\pi)=f(x)$.

This basis is also orthogonal. Every sine and cosine is orthogonal to every other one.

Most important, the sine-cosine basis is also excellent for approximation. If we have a smooth periodic function $f(x)$, then a few sines and cosines (low frequencies) are all we need. Jumps in $f(x)$ and noise in the signal are seen in higher frequencies (larger $n$). We hope and expect that the signal is not drowned by the noise.

The Fourier transform connects $f(x)$ to the coefficients $a_{k}$ and $b_{k}$ in its Fourier series :

Fourier series $f(x)=a_{0}+b_{1}\sin x+a_{1}\cos x+b_{2}\sin2x+a_{2}\cos2x+\cdots$

We see that function space is infinite-dimensional. It takes infinitely many basis functions to capture perfectly a typical $f(x)$. But the formula for each coefficient (for example $a_{3}$) is just like the formula $b^{\mathrm{T}}a/a^{\mathrm{T}}a$ for projecting a vector $b$ onto the line through $a$. Here we are projecting the function $f(x)$ onto the line in function space through $\cos3x$:

$$
\text{Fourier coefficient}\quad a_{3}=\frac{(f(x),\cos3x)}{(\cos3x,\cos3x)}=\frac{\int f(x)\cos3x\,dx}{\int\cos3x\cos3x\,dx}.\tag{7}
$$

Note The sine-cosine basis is not so excellent when the function $f(x)$ has a jump (like a 0–1 function). The Fourier approximations will overshoot the jump. This Gibbs phenomenon doesn’t get better by including more sines and cosines in the approximation.

<!-- page 344 -->

# Legendre Polynomials and Chebyshev Polynomials

The Legendre polynomials are the result of applying the Gram-Schmidt idea (Section 4.4). The plan is to orthogonalize the powers $1,x,x^{2},\ldots$. To start, the odd function $x$ is already orthogonal to the even function $1$ over the interval from $-1$ to $1$. Their product $(x)(1)=x$ integrates to zero. But the inner product between $x^{2}$ and $1$ is $\int x^{2}\,dx=2/3$:

$\frac{(x^{2},1)}{(1,1)}=\frac{\int x^{2}\,dx}{\int1\,dx}=\frac{2/3}{2}=\frac{1}{3}$ Gram-Schmidt chooses $x^{2}-\frac{1}{3}=$ Legendre

Similarly the odd power $x^{3}$ has a component $3x/5$ in the direction of the odd function $x$:

$$
\frac{(x^{3},x)}{(x,x)}=\frac{\int x^{4}dx}{\int x^{2}dx}=\frac{2/5}{2/3}=\frac{3}{5}
$$

Gram-Schmidt chooses $x^{3}-\frac{3}{5}x=\text{Legendre}$

Continuing Gram-Schmidt for $x^{4},x^{5},\ldots$ produces the orthogonal Legendre functions.

Finally we turn to the Chebyshev polynomials $1$, $x$, $2x^{2}-1$, $4x^{3}-3x$. They don't come from Gram-Schmidt. Instead they are connected to $1$, $\cos\theta$, $\cos2\theta$, $\cos3\theta$. This gives a giant computational advantage—we can use the Fast Fourier Transform. The connection of Chebyshev to Fourier appears when we set $x=\cos\theta$:

$$
\begin{array}{rl}\textbf{Chebyshev}&2x^{2}-1=2(\cos\theta)^{2}-1=\cos2\theta\\\textbf{to Fourier}&4x^{3}-3x=4(\cos\theta)^{3}-3(\cos\theta)=\cos3\theta\end{array}
$$

The $n^{th}$ degree Chebyshev polynomial $T_{n}(x)$ converts to $\cos n\theta=T_{n}(\cos\theta)$.

Note These polynomials are the basis for a big software project called “chebfun”. Every function $f(x)$ is replaced by a super-accurate Chebyshev approximation. Then you can integrate $f(x)$, and solve $f(x)=0$, and find its maximum or minimum. More than that, you can solve differential equations involving $f(x)$—fast and to high accuracy.

When chebfun replaces $f(x)$ by a polynomial, you are ready to solve problems.

# REVIEW OF THE KEY IDEAS

1. A basis is good if its matrix $B$ is well-conditioned. Orthogonal bases are best.

2. Also good if $\Lambda=B^{-1}AB$ is diagonal. But the Jordan form $J$ is very unstable.

3. The Fourier matrix diagonalizes constant-coefficient periodic equations: perfection.

4. The basis 1, $x,x^{2},\ldots$ leads to $B^{T}B=$ Hillbert matrix: Terrible for computations.

5. Legendre and Chebyshev polynomials are excellent bases for function space.

<!-- page 345 -->

# Problem Set 8.3

1 In Example 1, what is the rank of $J-3I$? What is the dimension of its nullspace? This dimension gives the number of independent eigenvectors for $\lambda=3$.
The algebraic multiplicity is 2, because $\det(J-\lambda I)$ has the repeated factor $(\lambda-3)^{2}$. The geometric multiplicity is 1, because there is only 1 independent eigenvector.

2 These matrices $A_{1}$ and $A_{2}$ are similar to $J$. Solve $A_{1}B_{1}=B_{1}J$ and $A_{2}B_{2}=B_{2}J$ to find the basis matrices $B_{1}$ and $B_{2}$ with $J=B_{1}^{-1}A_{1}B_{1}$ and $J=B_{2}^{-1}A_{2}B_{2}$.

$$
J=\begin{bmatrix}0&1\\0&0\end{bmatrix}\quad A_{1}=\begin{bmatrix}0&4\\0&0\end{bmatrix}\quad A_{2}=\begin{bmatrix}4&-8\\2&-4\end{bmatrix}\quad\begin{array}{l}\text{trace }0+0\\\text{determinant }0\end{array}
$$

3 This transpose block $J^{T}$ has the same triple eigenvalue 2 (with only one eigenvector) as $J$. Find the basis change $B$ so that $J=B^{-1}J^{T}B$ (which means $BJ=J^{T}B$):

$$
J^{\mathrm{T}}\text{ is similar to }J=B^{-1}J^{\mathrm{T}}B\quad J=\left[\begin{array}{ccc}2&1&0\\0&2&1\\0&0&2\end{array}\right]\quad J^{\mathrm{T}}=\left[\begin{array}{ccc}2&0&0\\1&2&0\\0&1&2\end{array}\right]
$$

4 $J$ and $K$ are Jordan forms with the same zero eigenvalues and the same rank 2. But show that no invertible $B$ solves $BK=JB$, so $K$ is not similar to $J$:

$$
J=\begin{bmatrix}0&1&0&0\\&0&0&0\\&&0&1\\&&&0\end{bmatrix}\qquad K=\begin{bmatrix}0&1&0&0\\&0&1&0\\&&0&0\\&&&0\end{bmatrix}\qquad\text{Different block sizes !}
$$

5 If $A^{3}=0$ show that all $\lambda=0$, and all Jordan blocks with $J^{3}=0$ have size 1, 2, or 3. It follows that rank $(A)\leq2n/3$. If $A^{n}=0$ why is rank $(A)<n$?
6 Show that $\boldsymbol{u}(t)=\begin{bmatrix}te^{\lambda t}\\e^{\lambda t}\end{bmatrix}$ solves $\frac{d\boldsymbol{u}}{dt}=J\boldsymbol{u}$ with $J=\begin{bmatrix}\lambda&1\\0&\lambda\end{bmatrix}$ and $\boldsymbol{u}(0)=\begin{bmatrix}0\\1\end{bmatrix}$. $J$ is not diagonalizable so $te^{\lambda t}$ enters the solution to $d\boldsymbol{u}/dt=J\boldsymbol{u}$.
7 Show that the difference equation $v_{k+2}-2\lambda v_{k+1}+\lambda^{2}v_{k}=0$ is solved by $v_{k}=\lambda^{k}$ and also by $v_{k}=k\lambda^{k}$. Those correspond to $e^{\lambda t}$ and $te^{\lambda t}$ in Problem 6.
8 What are the 3 solutions to $\lambda^{3}=1$? They are complex numbers $\lambda=\cos\theta+i\sin\theta=e^{i\theta}$. Then $\lambda^{3}=e^{3i\theta}=1$ when the angle $3\theta$ is 0 or $2\pi$ or $4\pi$. Write the 3 by 3 Fourier matrix $F$ with columns $(1,\lambda,\lambda^{2})$.
9 Check that any 3 by 3 circulant $C$ has eigenvectors $(1,\lambda,\lambda^{2})$ from Problem 8. If the rows of your matrix $C$ contain $c_{0},c_{1},c_{2}$ then its eigenvalues are in $Fc$.
10 Using formula (7) find $a_{3}\cos3x$ in the Fourier series of $f(x)=\begin{cases}1&\text{for }-L\leq x\leq L\\0&\text{for }L\leq|x|\leq2\pi\end{cases}$
