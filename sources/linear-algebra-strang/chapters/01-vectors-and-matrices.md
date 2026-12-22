<!-- 来源: linear-algebra-strang.pdf | PDF 页: 12-49 | 第 1 章 向量与矩阵（印刷页 1–38） | engine: OXR API -->

<!-- page 12 -->

# 1 Vectors and Matrices

1.1 Vectors and Linear Combinations

1.2 Lengths and Angles from Dot Products

1.3 Matrices and Their Column Spaces

# 1.4 Matrix Multiplication $AB$ and $CR$

Linear algebra is about vectors $v$ and matrices $A$. Those are the basic objects that we can add and subtract and multiply (when their shapes match correctly). The first vector $v$ has two components $v_{1}=2$ and $v_{2}=4$. The vector $w$ is also 2-dimensional.

$$
\boldsymbol{v}=\left[\begin{array}{c}v_{1}\\v_{2}\end{array}\right]=\left[\begin{array}{c}\mathbf{2}\\\mathbf{4}\end{array}\right]\quad\boldsymbol{w}=\left[\begin{array}{c}w_{1}\\w_{2}\end{array}\right]=\left[\begin{array}{c}\mathbf{1}\\\mathbf{3}\end{array}\right]\quad\boldsymbol{v}+\boldsymbol{w}=\left[\begin{array}{c}\mathbf{3}\\\mathbf{7}\end{array}\right]
$$

The linear combinations of $v$ and $w$ are the vectors $cv+dw$ for all numbers $c$ and $d$:

The linear combinations $c\begin{bmatrix}2\\4\end{bmatrix}+d\begin{bmatrix}1\\3\end{bmatrix}=\begin{bmatrix}2c+1d\\4c+3d\end{bmatrix}$ fill the $xy$ plane

The length of that vector $w$ is $\|w\|=\sqrt{10}$, the square root of $w_{1}^{2}+w_{2}^{2}=1+9$. The dot product of $v$ and $w$ is $v\cdot w=v_{1}w_{1}+v_{2}w_{2}=(2)(1)+(4)(3)=14$. In Section 1.2, $v\cdot w$ will reveal the angle between those vectors.

The big step in Section 1.3 is to introduce a matrix. This matrix $A$ contains our two column vectors. The vectors have two components, so the matrix is 2 by 2:

$$
A=\left[\begin{array}{cc}v&w\end{array}\right]=\left[\begin{array}{cc}2&1\\4&3\end{array}\right].
$$

When a matrix multiplies a vector, we get a combination $cv+dw$ of its columns:

$$
A\ \text{times}\ \left[\begin{array}{c}c\\d\end{array}\right]=\left[\begin{array}{ll}2&1\\4&3\end{array}\right]\left[\begin{array}{c}c\\d\end{array}\right]=\left[\begin{array}{c}2c+1d\\4c+3d\end{array}\right]=cv+dw.
$$

And when we look at all combinations $Ax$ (with every $c$ and $d$), those vectors produce the column space of the matrix $A$. Here that column space is a plane.

With three vectors, the new matrix $B$ has columns $v,w,z$. In this example $z$ is a combination of $v$ and $w$. So the column space of $B$ is still the $xy$ plane. The vectors $v$ and $w$ are independent but $v,w,z$ are dependent. A combination produces zero:

$$
B=\begin{bmatrix}v&w&z\end{bmatrix}=\begin{bmatrix}2&1&3\\4&3&7\end{bmatrix}\text{ has }B\begin{bmatrix}1\\1\\-1\end{bmatrix}=v+w-z=\begin{bmatrix}2\\4\end{bmatrix}+\begin{bmatrix}1\\3\end{bmatrix}-\begin{bmatrix}3\\7\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}
$$

The final goal is to understand matrix multiplication $AB=A$ times each column of $B$.

<!-- page 13 -->

# 1.1 Vectors and Linear Combinations

1 $2v-3w$ is a linear combination $cv+dw$ of the vectors $v$ and $w$.

2 For $v=\begin{bmatrix}4\\1\end{bmatrix}$ and $w=\begin{bmatrix}2\\-1\end{bmatrix}$ that combination is $2\begin{bmatrix}4\\1\end{bmatrix}-3\begin{bmatrix}2\\-1\end{bmatrix}=\begin{bmatrix}2\\5\end{bmatrix}$.

3 All combinations $c\begin{bmatrix}4\\1\end{bmatrix}+d\begin{bmatrix}2\\-1\end{bmatrix}$ fill the xy plane. They produce every $\begin{bmatrix}x\\y\end{bmatrix}$.

4 The vectors $c\begin{bmatrix}1\\1\\2\end{bmatrix}+d\begin{bmatrix}0\\0\\4\end{bmatrix}$ fill a plane in xyz space.
$\begin{bmatrix}1\\2\\3\end{bmatrix}$ is not on that plane.

Calculus begins with numbers $x$ and functions $f(x)$. Linear algebra begins with vectors $v,w$ and their linear combinations $cv+dw$. Immediately this takes you into two or more (possibly many more) dimensions. But linear combinations of vectors $v$ and $w$ are built from just two basic operations :

Multiply a vector $v$ by a number $3v=3\begin{bmatrix}2\\1\end{bmatrix}=\begin{bmatrix}6\\3\end{bmatrix}$

Add vectors $v$ and $w$ of the same dimension: $v+w=\begin{bmatrix}2\\1\end{bmatrix}+\begin{bmatrix}4\\3\end{bmatrix}=\begin{bmatrix}6\\4\end{bmatrix}$

Those operations come together in a linear combination $cv+dw$ of $v$ and $w$:

Linear combination $c=5$ and $d=-2$ $5v-2w=5\begin{bmatrix}2\\1\end{bmatrix}-2\begin{bmatrix}4\\3\end{bmatrix}=\begin{bmatrix}10\\5\end{bmatrix}-\begin{bmatrix}8\\6\end{bmatrix}=\begin{bmatrix}2\\-1\end{bmatrix}$

That idea of a linear combination opens up two key questions :

1 Describe all the combinations $cv+dw$. Do they fill a plane or a line?

2 Find the numbers $c$ and $d$ that produce a specific combination $cv+dw=\begin{bmatrix}2\\0\end{bmatrix}$

We can answer those questions here in Section 1.1. But linear algebra is not limited to 2 vectors in 2-dimensional space. As long as we stay linear, the problems can get bigger (more dimensions) and harder (more vectors). The vectors will have $m$ components instead of 2 components. We will have $n$ vectors $\boldsymbol{v}_{1},\boldsymbol{v}_{2},\ldots,\boldsymbol{v}_{n}$ instead of 2 vectors. Those $n$ vectors in $m$-dimensional space will go into the columns of an $m$ by $n$ matrix $A$:

m rows
n columns
m by n matrix

$$
A=\begin{bmatrix}v_{1}&v_{2}&\cdots&v_{n}\end{bmatrix}
$$

Let me repeat the two key questions using $A$, and then retreat back to $m=2$ and $n=2$:

1 Describe all the combinations $Ax=x_{1}v_{1}+x_{2}v_{2}+\cdots+x_{n}v_{n}$ of the columns
2 Find the numbers $x_{1}$ to $x_{n}$ that produce a desired output vector $Ax=b$

<!-- page 14 -->

# Linear Combinations $cv+dw$

Start from the beginning. A vector v in 2-dimensional space has two components. To draw v and -v, use an arrow that begins at the zero vector :

![](../images/d47890ea4ce9cbb3e320f38c.png)

The vectors cv (for all numbers c) fill an infinitely long line in the xy plane. If w is not on that line, then the vectors dw fill a second line. We aim to see that the linear combinations $cv+dw$ fill the plane. Combining points on the v line and the w line gives all points.

Here are four different linear combinations—we can choose any numbers $c$ and $d$:

$$
1\boldsymbol{v}+1\boldsymbol{w}=\text{sum of vectors}
$$

$$
1\boldsymbol{v}-1\boldsymbol{w}=\text{ difference of vectors}
$$

$$
0\boldsymbol{v}+0\boldsymbol{w}=0\boldsymbol{zero\ vector}
$$

$cv+0w=vectorcv$ in the direction of v

# Solving Two Equations

Very often linear algebra offers the choice of a picture or a computation. The picture can start with $v+w$ and $w+v$ (those are equal). Another important vector is $w-v$, going backwards on $v$. The Preface has a picture with many more combinations—starting to fill a plane. But if we aim for a particular vector like $cv+dw=\begin{bmatrix}8\\2\end{bmatrix}$, it will be better to compute the exact numbers $c$ and $d$. Here are two ways to write down this problem.

$$
\text{Solve}\quad c\begin{bmatrix}2\\1\end{bmatrix}+d\begin{bmatrix}2\\-1\end{bmatrix}=\begin{bmatrix}8\\2\end{bmatrix}.\quad\text{This means}\quad\begin{array}{r}{2c+2d=8}\\ {c-d=2}\end{array}.
$$

The rules for solution are simple but strict. We can multiply equations by numbers (not zero!) and we can subtract one equation from another equation. Experience teaches that the key is to produce zeros on the left side of the equations. One zero will be enough!

$$
\frac{1}{2}(\text{equation 1})\text{ is }c+d=4\text{Subtract this from equation 2}\boldsymbol{\begin{array}{c}2c+2d=8\\\text{Then }c\text{ is eliminated}\end{array}}
$$

The second equation gives d = 1. Going upwards, the first equation becomes $2c+2=8$. Its solution is $c=3$. This combination is correct :

$$
3\begin{bmatrix}2\\1\end{bmatrix}+1\begin{bmatrix}2\\-1\end{bmatrix}=\begin{bmatrix}8\\2\end{bmatrix}.\quad\text{In matrix form}\quad\begin{bmatrix}2&2\\1&-1\end{bmatrix}\begin{bmatrix}3\\1\end{bmatrix}=\begin{bmatrix}8\\2\end{bmatrix}
$$

<!-- page 15 -->

<table><tr><td colspan="3">Column Way, Row Way, Matrix Way</td></tr><tr><td>Column way</td><td colspan="2">$c\left[\begin{array}{c}v_{1}\\v_{2}\end{array}\right]+d\left[\begin{array}{c}w_{1}\\w_{2}\end{array}\right]=\left[\begin{array}{c}b_{1}\\b_{2}\end{array}\right]$</td></tr><tr><td>Linear combination</td><td colspan="2"></td></tr><tr><td>Row way</td><td colspan="2">$v_{1}c+w_{1}d=b_{1}$</td></tr><tr><td>Two equations for c and d</td><td colspan="2">$v_{2}c+w_{2}d=b_{2}$</td></tr><tr><td>Matrix way</td><td colspan="2">$[\begin{array}{cc}v_{1}&amp;w_{1}\\v_{2}&amp;w_{2}\end{array}][\begin{array}{c}c\\d\end{array}]=[\begin{array}{c}b_{1}\\b_{2}\end{array}]$</td></tr><tr><td>2 by 2 matrix</td><td colspan="2"></td></tr></table>

If the points $v$ and $w$ and the zero vector $0$ are not on the same line, there is exactly one solution $c$, $d$. Then the linear combinations of $v$ and $w$ exactly fill the $xy$ plane. The vectors $v$ and $w$ are “linearly independent”. The 2 by 2 matrix $A=\begin{bmatrix}v&w\end{bmatrix}$ is “invertible”.

# Can Elimination Fail?

Elimination fails to produce a solution only when the equations don't have a solution in the first place. This can happen when the vectors v and w lie on the same line through the center point (0, 0). Those vectors are not independent.

The reason is clear: All combinations of $v$ and $w$ will then lie on that same line. If the desired vector $b$ is off the line, then the equations $cv+dw=b$ have no solution:

$$
\text{Example}\quad v=\left[\begin{array}{c}1\\2\end{array}\right]\quad w=\left[\begin{array}{c}3\\6\end{array}\right]\quad b=\left[\begin{array}{c}1\\0\end{array}\right]\quad1c+3d=1\quad2c+6d=0
$$

Those two equations can't be solved. To eliminate the 2 in the second equation, we multiply equation 1 by 2. Then elimination subtracts $2c+6d=2$ from the second equation $2c+6d=0$. The result is $0=-2$: impossible. We not only eliminated $c$, we also eliminated $d$.

With $v$ and $w$ on the same line, combinations of $v$ and $w$ fill that line but not a plane. When $b$ is not on that line, no combination of $v$ and $w$ equals $b$. The original vectors $v$ and $w$ are “linearly dependent” because $w=3v$.

Linear combinations of two independent vectors $v$ and $w$ in two-dimensional space can produce any vector $b$ in that plane. Then these equations have a solution :

2 equations  
2 unknowns

$$
c\boldsymbol{v}+d\boldsymbol{w}=\boldsymbol{b}
$$

$$
cv_{1}+dw_{1}=b_{1}cv_{2}+dw_{2}=b_{2}
$$

Summary The combinations $cv+dw$ fill the x-y plane unless v is in line with w.

Important Here is a different example where elimination seems to be in trouble. But we can easily fix the problem and go on.

$$
c\begin{bmatrix}0\\1\end{bmatrix}+d\begin{bmatrix}2\\3\end{bmatrix}=\begin{bmatrix}2\\7\end{bmatrix}\quad\text{or}\quad\begin{array}{l}0+2d=2\\c+3d=7\end{array}
$$

That zero looks dangerous. But we only have to exchange equations to find $d$ and $c$:

$$
\begin{array}{l}c+3d=7\\0+2d=2\end{array}\text{ leads to }\quad d=1\text{ and }c=4
$$

<!-- page 16 -->

# Vectors in Three Dimensions

Suppose $\boldsymbol{v}$ and $\boldsymbol{w}$ have three components instead of two. Now they are vectors in three-dimensional space (which we will soon call $\mathbf{R}^{3}$). We still think of points in the space and arrows out from the zero vector. And we still have linear combinations of $\boldsymbol{v}$ and $\boldsymbol{w}$:

$$
\boldsymbol{v}=\begin{bmatrix}2\\3\\1\end{bmatrix}\quad\boldsymbol{w}=\begin{bmatrix}1\\1\\0\end{bmatrix}\quad\boldsymbol{v}+\boldsymbol{w}=\begin{bmatrix}3\\4\\1\end{bmatrix}\quad c\boldsymbol{v}+d\boldsymbol{w}=\begin{bmatrix}2c+d\\3c+d\\c+0\end{bmatrix}
$$

But there is a difference! The combinations of $v$ and $w$ do not fill the whole 3-dimensional space. If we only have 2 vectors, their combinations can at most fill a 2-dimensional plane. It is not a case of linear dependence, it is just a case of not enough vectors.

We need three independent vectors if we want their combinations to fill 3-dimensional space. Here is the simplest choice $i,j,k$ for those three independent vectors :

(1)
$$
i=\begin{bmatrix}1\\0\\0\end{bmatrix}\qquad j=\begin{bmatrix}0\\1\\0\end{bmatrix}\qquad k=\begin{bmatrix}0\\0\\1\end{bmatrix}\qquad ci+dj+e\boldsymbol{k}=\begin{bmatrix}c\\d\\e\end{bmatrix}\tag{1}
$$

Now $i,j,k$ go along the $x,y,z$ axes in three-dimensional space $\mathbf{R}^{3}$. We can easily write any vector $v$ in $\mathbf{R}^{3}$ as a combination of $i,j,k$:

Vector form
Matrix form

$$
\boldsymbol{v}=\left[\begin{array}{c}v_{1}\\v_{2}\\v_{3}\end{array}\right]=v_{1}\boldsymbol{i}+v_{2}\boldsymbol{j}+v_{3}\boldsymbol{k}
$$

$$
\left[\begin{array}{c c c}{\mathbf{1}}&{0}&{0}\\ {0}&{\mathbf{1}}&{0}\\ {0}&{0}&{\mathbf{1}}\end{array}\right]\left[\begin{array}{c}{v_{1}}\\ {v_{2}}\\ {v_{3}}\end{array}\right]=\left[\begin{array}{c}{v_{1}}\\ {v_{2}}\\ {v_{3}}\end{array}\right]
$$

That is the 3 by 3 identity matrix $I$. Multiplying by $I$ leaves every vector unchanged. $I$ is the matrix analog of the number 1, because $Iv=v$ for every $v$.

Notice that we could not take a linear combination of a 2-dimensional vector $v$ and a 3-dimensional vector $w$. They are not in the same space.

# How Do We Know It is a Plane?

Suppose $\boldsymbol{v}$ and $\boldsymbol{w}$ are nonzero vectors with three components each. Assume they are independent, so the vectors point in different directions: $\boldsymbol{w}$ is not a multiple $\boldsymbol{cv}$. Then their linear combinations fill a plane inside 3-dimensional space. The surface is flat. Here is one way to see that this is true:

Look at any two combinations $cv+dw$ and $Cv+Dw$. Halfway between those points is $h=\frac{1}{2}(c+C)v+\frac{1}{2}(d+D)w$. This is another combination of $v$ and $w$. So our surface has the basic property of a plane: Halfway between any two points on the surface is another point $h$ on the surface. The surface must be flat!

Maybe that reasoning is not complete, even with the exclamation point. We depended on intuition for the properties of a plane. Another proof is coming in Section 1.2.

<!-- page 17 -->

# Problem Set 1.1

1 Under what conditions on $a,b,c,d$ is $\begin{bmatrix}c\\d\end{bmatrix}$ a multiple $m$ of $\begin{bmatrix}a\\b\end{bmatrix}$? Start with the two equations $c=ma$ and $d=mb$. By eliminating $m$, find one equation connecting $a,b,c,d$. You can assume no zeros in these numbers.

2 Going around a triangle from $(0,0)$ to $(5,0)$ to $(0,12)$ to $(0,0)$, what are those three vectors $u,v,w$? What is $u+v+w$? What are their lengths $||u||$ and $||v||$ and $||w||$? The length squared of a vector $u=(u_{1},u_{2})$ is $||u||^{2}=u_{1}^{2}+u_{2}^{2}$.

# Problems 3–10 are about addition of vectors and linear combinations.

3 Describe geometrically (line, plane, or all of $\mathbf{R}^{3}$) all linear combinations of

(a)$\begin{bmatrix}1\\2\\3\end{bmatrix}$ and $\begin{bmatrix}3\\6\\9\end{bmatrix}$

(b)

$\begin{bmatrix}1\\0\\0\end{bmatrix}$ and $\begin{bmatrix}0\\2\\3\end{bmatrix}$

(c)

$\begin{bmatrix}2\\0\\0\end{bmatrix}$ and $\begin{bmatrix}0\\2\\2\end{bmatrix}$ and $\begin{bmatrix}2\\2\\3\end{bmatrix}$

4 Draw $v=\begin{bmatrix}4\\1\end{bmatrix}$ and $w=\begin{bmatrix}-2\\2\end{bmatrix}$ and $v+w$ and $v-w$ in a single $xy$ plane.

5

If $\boldsymbol{v}+\boldsymbol{w}=\begin{bmatrix}5\\1\end{bmatrix}$ and $\boldsymbol{v}-\boldsymbol{w}=\begin{bmatrix}1\\5\end{bmatrix}$, compute and draw the vectors $\boldsymbol{v}$ and $\boldsymbol{w}$.

6

From $v=\begin{bmatrix}2\\1\end{bmatrix}$ and $w=\begin{bmatrix}1\\2\end{bmatrix}$, find the components of $3v+w$ and $cv+dw$.

7 Compute $u+v+w$ and $2u+2v+w$. How do you know $u,v,w$ lie in a plane?

These lie in a plane because $w=cu+dv$. Find $c$ and $d$

$$
\boldsymbol{u}=\begin{bmatrix}1\\2\\3\end{bmatrix}\quad\boldsymbol{v}=\begin{bmatrix}-3\\1\\-2\end{bmatrix}\quad\boldsymbol{w}=\begin{bmatrix}2\\-3\\-1\end{bmatrix}.
$$

8 Every combination of $\boldsymbol{v}=(1,-2,1)$ and $\boldsymbol{w}=(0,1,-1)$ has components that add to ___. Find c and d so that $c\boldsymbol{v}+d\boldsymbol{w}=(3,3,-6)$. Why is $(3,3,6)$ impossible?
9 In the xy plane mark all nine of these linear combinations:

$$
c\begin{bmatrix}2\\1\end{bmatrix}+d\begin{bmatrix}0\\1\end{bmatrix}\text{ with }c=0,1,2\text{ and }d=0,1,2.
$$

10 (Not easy) How could you decide if the vectors $\boldsymbol{u}=(1,1,0)$ and $\boldsymbol{v}=(0,1,1)$ and $\boldsymbol{w}=(a,b,c)$ are linearly independent or dependent?

<!-- page 18 -->

![](../images/01aeefd94fce32936082d1bb.png)

*Figure 1.1: Unit cube from $i,j,k$ and twelve clock vectors: all lengths = 1.*

11 If three corners of a parallelogram are $(1,1)$, $(4,2)$, and $(1,3)$, what are all three of the possible fourth corners? Draw those three parallelograms.

# Problems 12–15 are about special vectors on cubes and clocks in Figure 1.1.

12 Four corners of this unit cube are $(0,0,0)$, $(1,0,0)$, $(0,1,0)$, $(0,0,1)$. What are the other four corners? Find the coordinates of the center point of the cube. The center points of the six faces have coordinates ___. The cube has how many edges?
13 Review Question. In xyz space, where is the plane of all linear combinations of $i=(1,0,0)$ and $i+j=(1,1,0)$?
14 (a) What is the sum V of the twelve vectors that go from the center of a clock to the hours 1:00, 2:00, $\ldots$, 12:00?
(b) If the 2:00 vector is removed, why do the 11 remaining vectors add to 8:00?
(c) The components of that 2:00 vector are $v=(\cos\theta,\sin\theta)$? What is $\theta$?
15 Suppose the twelve vectors start from 6:00 at the bottom instead of $(0,0)$ at the center. The vector to 12:00 is doubled to $(0,2)$. The new twelve vectors add to _____.
16 Draw vectors u, v, w so that their combinations $cu+dv+ew$ fill only a line. Find vectors u, v, w in 3D so that their combinations $cu+dv+ew$ fill only a plane.
17 What combination $c\begin{bmatrix}1\\2\end{bmatrix}+d\begin{bmatrix}3\\1\end{bmatrix}$ produces $\begin{bmatrix}14\\8\end{bmatrix}$? Express this question as two equations for the coefficients c and d in the linear combination.

# Problems 18–19 go further with linear combinations of $v$ and $w$ (see Figure 1.2a).

18 Figure 1.2a shows $\frac{1}{2}v+\frac{1}{2}w$. Mark the points $\frac{3}{4}v+\frac{1}{4}w$ and $\frac{1}{4}v+\frac{1}{4}w$ and $v+w$. Draw the line of all combinations $cv+dw$ that have $c+d=1$.

19 Restricted by $0\leq c\leq1$ and $0\leq d\leq1$, shade in all the combinations $cv+dw$. Restricted only by $c\geq0$ and $d\geq0$ draw the “cone” of all combinations $cv+dw$.

<!-- page 19 -->

![](../images/3f60d97424fa5ab23ee87b27.png)

*Figure 1.2: Problems 18–19 in a plane*

![](../images/1dc154d5c9caa02faa9ffb61.png)

*Problems 20–23 in 3-dimensional space*

# Problems 20–23 deal with u, v, w in three-dimensional space (see Figure 1.2b).

20 Locate $\frac{1}{3}u+\frac{1}{3}v+\frac{1}{3}w$ and $\frac{1}{2}u+\frac{1}{2}w$ in Figure 1.2 b. Challenge problem: Under what restrictions on $c,d,e$, will the combinations $cu+dv+ew$ fill in the dashed triangle? To stay in the triangle, one requirement is $c\geq0,d\geq0,e\geq0$.

21 The three dashed lines in the triangle are $v-u$ and $w-v$ and $u-w$. Their sum is ___. Draw the head-to-tail addition around a plane triangle of $(3,1)$ plus $(-1,1)$ plus $(-2,-2)$.

22 Shade in the pyramid of combinations $cu+dv+ew$ with $c\geq0,d\geq0,e\geq0$ and $c+d+e\leq1$. Mark the vector $\frac{1}{2}(u+v+w)$ as inside or outside this pyramid.

23 If you look at all combinations of those u, v, and w, is there any vector that can't be produced from $cu+dv+ew$? Different answer if u, v, w are all in ___.

# Challenge Problems

24 How many corners $(\pm1,\pm1,\pm1,\pm1)$ does a cube of side 2 have in 4 dimensions? What is its volume? How many 3D faces? How many edges? Find one edge.

25 Find two different combinations of the three vectors $\boldsymbol{u}=(1,3)$ and $\boldsymbol{v}=(2,7)$ and $\boldsymbol{w}=(1,5)$ that produce $\boldsymbol{b}=(0,1)$. Slightly delicate question: If I take any three vectors $\boldsymbol{u}$, $\boldsymbol{v}$, $\boldsymbol{w}$ in the plane, will there always be two different combinations that produce $\boldsymbol{b}=(0,1)$?

26 The linear combinations of $\boldsymbol{v}=(a,b)$ and $\boldsymbol{w}=(c,d)$ fill the plane unless _____. Find four vectors $\boldsymbol{u}$, $\boldsymbol{v}$, $\boldsymbol{w}$, $\boldsymbol{z}$ with four nonzero components each so that their combinations $c\boldsymbol{u}+d\boldsymbol{v}+e\boldsymbol{w}+f\boldsymbol{z}$ produce all vectors in four-dimensional space.

27 Write down three equations for $c,d,e$ so that $cu+dv+ew=b$. Write this also as a matrix equation $Ax=b$. Can you somehow find $c,d,e$ for this $b$?

$$
\boldsymbol{u}=\left[\begin{array}{c}2\\-1\\0\end{array}\right]\quad\boldsymbol{v}=\left[\begin{array}{c}-1\\2\\-1\end{array}\right]\quad\boldsymbol{w}=\left[\begin{array}{c}0\\-1\\2\end{array}\right]\quad\boldsymbol{b}=\left[\begin{array}{c}1\\0\\0\end{array}\right].
$$

<!-- page 20 -->

# 1.2 Lengths and Angles from Dot Products

1 The “dot product” of $v=\begin{bmatrix}1\\2\end{bmatrix}$ and $w=\begin{bmatrix}4\\6\end{bmatrix}$ is $v\cdot w=(1)(4)+(2)(6)=4+12=16$.

2 The length squared of $v=(1,3,2)$ is $v\cdot v=1+9+4=14$. The length is $\|v\|=\sqrt{14}$.

3 $v=(1,3,2)$ is perpendicular to $w=(4,-4,4)$ because $v\cdot w=0$.

4 The angle $\theta=45^{\circ}$ between $\boldsymbol{v}=\left[\begin{array}{c}1\\0\end{array}\right]$ and $\boldsymbol{w}=\left[\begin{array}{c}1\\1\end{array}\right]$ has $\cos\theta=\frac{\boldsymbol{v}\cdot\boldsymbol{w}}{||\boldsymbol{v}||||\boldsymbol{w}||}=\frac{1}{(1)(\sqrt{2})}$.

Schwarz inequality | Triangle inequality

The most useful multiplication of vectors $v$ and $w$ is their dot product $v\cdot w$. We multiply the first components $v_{1}w_{1}$ and the second components $v_{2}w_{2}$ and so on. Then we add those results to get a single number $v\cdot w$:

$$
\boxed{\text{The dot product of }\boldsymbol{v}=\left[\begin{array}{c}v_{1}\\v_{2}\end{array}\right]\text{ and }\boldsymbol{w}=\left[\begin{array}{c}w_{1}\\w_{2}\end{array}\right]\text{ is }\boldsymbol{v}\cdot\boldsymbol{w}=v_{1}w_{1}+v_{2}w_{2}.}\tag{1}
$$

If the vectors are in $n$-dimensional space with $n$ components each, then

$$
\textbf{Dot product}\quad\boldsymbol{v}\cdot\boldsymbol{w}=v_{1}w_{1}+v_{2}w_{2}+\cdots+v_{n}w_{n}=\boldsymbol{w}\cdot\boldsymbol{v}\tag{2}
$$

The dot product $v\cdot v$ tells us the squared length $\|v\|^{2}=v_{1}^{2}+\cdots+v_{n}^{2}$ of a vector. In two dimensions, this is the Pythagoras formula $a^{2}+b^{2}=c^{2}$ for a right triangle. The sides have $a^{2}=v_{1}^{2}$ and $b^{2}=v_{2}^{2}$. The hypotenuse has $\|v\|^{2}=v_{1}^{2}+v_{2}^{2}=a^{2}+b^{2}$.

To reach $n$ dimensions, we can add one dimension at a time. Figure 1.2 shows $\boldsymbol{v}=(1,2)$ in two dimensions and $\boldsymbol{w}=(1,2,3)$ in three dimensions. Now the right triangle has sides $(1,2,0)$ and $(0,0,3)$. Those vectors add to $\boldsymbol{w}$. The first side is in the $xy$ plane, the second side goes up the perpendicular $z$ axis. For this triangle in 3D with hypotenuse $\boldsymbol{w}=(1,2,3)$, the law $a^{2}+b^{2}=c^{2}$ becomes $(1^{2}+2^{2})+(3^{2})=14=||\boldsymbol{w}||^{2}$.

![](../images/1238d4d55f103825bda442d6.png)

*Figure 1.3: The length $\sqrt{v\cdot v}=\sqrt{5}$ in a plane and $\sqrt{w\cdot w}=\sqrt{14}$ in three dimensions.*

<!-- page 21 -->

The length of a four-dimensional vector would be $\sqrt{v_{1}^{2}+v_{2}^{2}+v_{3}^{2}+v_{4}^{2}}$. Thus the vector $(1,1,1,1)$ has length $\sqrt{1^{2}+1^{2}+1^{2}+1^{2}}=2$. This is the diagonal through a unit cube in four-dimensional space. That diagonal in $n$ dimensions has length $\sqrt{n}$.

We use the words unit vector when the length of the vector is 1. Divide $v$ by $\|v\|$.

A unit vector $u$ has length $||u||=1$. If $v\neq0$ then $u=\frac{v}{||v||}$ is a unit vector.

Example 1 The standard unit vector along the $x$ axis is written $i$. In the $xy$ plane, the unit vector that makes an angle “theta” with the $x$ axis is $\boldsymbol{u}=(\cos\theta,\sin\theta)$:

$$
\text{Unit vectors}\quad\boldsymbol{i}=\begin{bmatrix}1\\0\end{bmatrix}\quad\text{and}\quad\boldsymbol{u}=\begin{bmatrix}\cos\theta\\\sin\theta\end{bmatrix}.\text{ Notice }\boldsymbol{i}\cdot\boldsymbol{u}=\cos\theta.
$$

$u=(\cos\theta,\sin\theta)$ is a unit vector because $u\cdot u=\cos^{2}\theta+\sin^{2}\theta=1$.

In four dimensions, one example of a unit vector is $\boldsymbol{u}=\left(\frac{1}{2},\frac{1}{2},\frac{1}{2},\frac{1}{2}\right)$. Or you could start with the vector $\boldsymbol{v}=(1,5,5,7)$. Then $||\boldsymbol{v}||^{2}=1+25+25+49=100$. So $\boldsymbol{v}$ has length 10 and $\boldsymbol{u}=\boldsymbol{v}/10$ is a unit vector.

The word “unit” is always indicating that some measurement equals “one”. The unit price is the price for one item. A unit cube has sides of length one. A unit circle is a circle with radius one. Now we see that a “unit vector” has length = 1.

# Perpendicular Vectors

Suppose the angle between $\boldsymbol{v}$ and $\boldsymbol{w}$ is $90^{\circ}$. Its cosine is zero. That produces a valuable test $\boldsymbol{v}\cdot\boldsymbol{w}=\boldsymbol{0}$ for perpendicular vectors.

(3)

Perpendicular vectors have $v\cdot w=0$. Then $\|v+w\|^{2}=\|v\|^{2}+\|w\|^{2}$. (3)

This is the most important special case. It has brought us back to $90^{\circ}$ angles and lengths $a^{2}+b^{2}=c^{2}$. The algebra for perpendicular vectors ($\boldsymbol{v}\cdot\boldsymbol{w}=0=\boldsymbol{w}\cdot\boldsymbol{v}$) is easy :

$$
||v+w||^{2}=(v+w)\cdot(v+w)=v\cdot v+v\cdot w+w\cdot v+w\cdot w=||v||^{2}+||w||^{2}.\tag{4}
$$

Two terms were zero. Please notice that $||v-w||^{2}$ is also equal to $||v||^{2}+||w||^{2}$.

Example 2 The vector $\boldsymbol{v}=(1,1)$ is at a $45^{\circ}$ angle with the $x$ axis The vector $\boldsymbol{w}=(1,-1)$ is at a $-45^{\circ}$ angle with the $x$ axis The sum $\boldsymbol{v}+\boldsymbol{w}$ is $(2,0)$. The difference $\boldsymbol{v}-\boldsymbol{w}$ is $(0,2)$.

So the angle between $(1,1)$ and $(1,-1)$ is $90^{\circ}$. Their dot product is $\boldsymbol{v}\cdot\boldsymbol{w}=1-1=0$. This right triangle has $||\boldsymbol{v}||^{2}=2$ and $||\boldsymbol{w}||^{2}=2$ and $||\boldsymbol{v}-\boldsymbol{w}||^{2}=||\boldsymbol{v}+\boldsymbol{w}||^{2}=4$.

<!-- page 22 -->

Example 3 The vectors $\boldsymbol{v}=(4,2)$ and $\boldsymbol{w}=(-1,2)$ have a zero dot product:

Dot product is zero
Vectors are perpendicular

$$
\begin{bmatrix}4\\2\end{bmatrix}\cdot\begin{bmatrix}-1\\2\end{bmatrix}=-4+4=0.
$$

Put a weight of 4 at the point $x=-1$ (left of zero) and a weight of 2 at the point $x=2$ (right of zero). The $x$ axis will balance on the center point like a see-saw. The weights balance because the dot product is $(4)(-1)+(2)(2)=0$.

This example is typical of engineering and science. The vector of weights is $(w_{1},w_{2})=(4,2)$. The vector of distances from the center is $(v_{1},v_{2})=(-1,2)$. The weights times the distances, $w_{1}v_{1}$ and $w_{2}v_{2}$, give the “moments”. The equation for the see-saw to balance is $w\cdot v=w_{1}v_{1}+w_{2}v_{2}=0$ = zero dot product.

Example 4 The unit vectors $\boldsymbol{v}=(1,0)$ and $\boldsymbol{u}=(\cos\theta,\sin\theta)$ have $\boldsymbol{v}\cdot\boldsymbol{u}=\cos\theta$. Now we are connecting the dot product to the angle between vectors.

Cosine of the angle $\theta$ The cosine formula is easy to remember for unit vectors:

```
If $||v||=1$ and $||u||=1$, the angle $\theta$ between $v$ and $u$ has $\cos\theta=v\cdot u$.
```

In mathematics, zero is always a special number. For dot products, it means that these two vectors are perpendicular. The angle between them is $90^{\circ}$. The clearest example of perpendicular vectors is $i=(1,0)$ along the x axis and $j=(0,1)$ up the y axis. Again the dot product is $i\cdot j=0+0=0$. The cosine of $90^{\circ}$ is zero.

![](../images/6127c436010184155cce7777.png)

![](../images/5ece3a87d48db41915f6c2f8.png)

*Figure 1.4: Left: The coordinate vectors $i$ and $j$. The unit vector $u$ divides $v=(1,1)$ by its length $\|v\|=\sqrt{2}$. Right: The unit vector $u=(\cos\theta,\sin\theta)$ is at angle $\theta$ with $i$.*

Example 5 Dot products enter in economics and business. We have three goods to buy. Their prices for each unit are $(p_{1},p_{2},p_{3})$—this is the price vector $p$. The quantities we buy are $(q_{1},q_{2},q_{3})$. Buying $q_{1}$ units at the price $p_{1}$ brings in $q_{1}p_{1}$. The total cost adds up quantities $q$ times prices $p$. This is the dot product $q\cdot p$ in three dimensions:

$$
Cost=(q_{1},q_{2},q_{3})\cdot(p_{1},p_{2},p_{3})=q_{1}p_{1}+q_{2}p_{2}+q_{3}p_{3}=dotproduct.
$$

A zero dot product means that “the books balance”. Total sales equal total purchases if $q\cdot p=0$. Then $p$ is perpendicular to $q$ (in three-dimensional space). A supermarket with thousands of goods goes quickly into high dimensions.

Spreadsheets have become essential in management. They compute linear combinations and dot products. What you see on the screen is a matrix.

<!-- page 23 -->

# The Angle Between Two Vectors

We know that perpendicular vectors have $\boldsymbol{v}\cdot\boldsymbol{w}=0$. The dot product is zero when the angle is $90^{\circ}$. Our next step is to connect all dot products to angles. The dot product $\boldsymbol{v}\cdot\boldsymbol{w}$ finds the angle between any two nonzero vectors $\boldsymbol{v}$ and $\boldsymbol{w}$.

Example 6 The unit vectors $\boldsymbol{v}=(\cos\alpha,\sin\alpha)$ and $\boldsymbol{w}=(\cos\beta,\sin\beta)$ have $\boldsymbol{v}\cdot\boldsymbol{w}=\cos\alpha\cos\beta+\sin\alpha\sin\beta$. In trigonometry this is the formula for $\cos(\beta-\alpha)$. Figure 1.5 shows that the angle between the unit vectors $\boldsymbol{v}$ and $\boldsymbol{w}$ is $\beta-\alpha$.

The dot product $w\cdot v$ equals $v\cdot w$. The order of $v$ and $w$ makes no difference.

![](../images/90a2dd95ab8272611499b247.png)

*Figure 1.5: Unit vectors: $\boldsymbol{u}\cdot\boldsymbol{i}=\cos\theta$. The angle between the vectors is $\theta$.*

Suppose $\boldsymbol{v}\cdot\boldsymbol{w}$ is not zero. It may be positive, it may be negative. The sign of $\boldsymbol{v}\cdot\boldsymbol{w}$ immediately tells whether we are below or above a right angle. The angle is less than $90^{\circ}$ when $\boldsymbol{v}\cdot\boldsymbol{w}$ is positive. The angle is above $90^{\circ}$ when $\boldsymbol{v}\cdot\boldsymbol{w}$ is negative.

The borderline is where vectors are perpendicular to $\boldsymbol{v}$. On that dividing line between plus and minus, $\boldsymbol{w}_{2}=(1,-3)$ is perpendicular to $\boldsymbol{v}=(3,1)$. Their dot product is zero. Then $\boldsymbol{w}_{3}$ goes beyond a $90^{\circ}$ angle with $\boldsymbol{v}$. The test becomes $\boldsymbol{v}\cdot\boldsymbol{w}_{3}<0$: negative.

![](../images/977ab012991c8055af3d6a84.png)

*Figure 1.6: Small angle $v\cdot w_{1}>0$. Right angle $v\cdot w_{2}=0$. Large angle $v\cdot w_{3}<0$.*

The dot product reveals the exact angle $\theta$. To repeat: For unit vectors $u$ and $U$, the dot product $u\cdot U$ is the cosine of $\theta$. This remains true in $n$ dimensions.

Remember that $\cos\theta$ is never greater than 1. It is never less than -1. The dot product of unit vectors is between -1 and 1. The cosine of $\theta$ is revealed by $u\cdot U$.

What if $\boldsymbol{v}$ and $\boldsymbol{w}$ are not unit vectors? Divide by their lengths to get $\boldsymbol{u}=\boldsymbol{v}/\|\boldsymbol{v}\|$ and $\boldsymbol{U}=\boldsymbol{w}/\|\boldsymbol{w}\|$. Then the dot product of those unit vectors $\boldsymbol{u}$ and $\boldsymbol{U}$ gives $\cos\theta$.

```
COSINE FORMULA If $v$ and $w$ are nonzero vectors then $\frac{v\cdot w}{\|v\|\|w\|} = \cos\theta$. (5)
```

<!-- page 24 -->

Whatever the angle, this dot product of $v/\|v\|$ with $w/\|w\|$ never exceeds one. That is the “Schwarz inequality” $|v\cdot w|\leq\|v\|\|w\|$ for dot products—or more correctly the Cauchy-Schwarz-Bunyakowsky inequality. It was found in France and Germany and Russia (and maybe elsewhere—it is the most important inequality in mathematics).

Since $|\cos\theta|$ never exceeds 1, the cosine formula in (5) gives two great inequalities.

The triangle inequality comes directly from the Schwarz inequality !

$$
||v+w||^{2}=v\cdot v+v\cdot w+w\cdot v+w\cdot w\leq||v||^{2}+2||v||||w||+||w||^{2}.\tag{6}
$$

The square root is $||v+w||\leq||v||+||w||$. Side 3 cannot exceed Side 1 + Side 2.

Example 7 Find $\cos\theta$ for $v=\begin{bmatrix}2\\1\end{bmatrix}$ and $w=\begin{bmatrix}1\\2\end{bmatrix}$ and check both inequalities.

The dot product is $v\cdot w=4$. Both $v$ and $w$ have length $\sqrt{5}$. So $||v||||w||=5$.

$$
\cos\theta=\frac{\boldsymbol{v}\cdot\boldsymbol{w}}{\|\boldsymbol{v}\|\|\boldsymbol{w}\|}=\frac{4}{\sqrt{5}\sqrt{5}}=\frac{4}{5}.
$$

The Schwarz inequality is 4 < 5. By the triangle inequality, side 3 = $\|v+w\|$ is less than side 1 + side 2. With $v+w=(3,3)$ the three side lengths are $\sqrt{18}<\sqrt{5}+\sqrt{5}$. Square this inequality to get 18 < 20. This confirms the triangle inequality.

Example 8 The dot product of $v=(a,b)$ and $w=(b,a)$ is 2ab. Their lengths are $\|v\|=\|w\|=\sqrt{a^{2}+b^{2}}$. The Schwarz inequality $v\cdot w\leq\|v\|\|w\|$ is $2ab\leq a^{2}+b^{2}$. Any numbers $a^{2}$ and $b^{2}$ have geometric mean $|ab|\leq$ arithmetic mean $\frac{1}{2}(a^{2}+b^{2})$. The proof is that $\frac{1}{2}(a^{2}+b^{2})-ab=\frac{1}{2}(a-b)^{2}$ is a perfect square: never negative!

# A Plane in 3 Dimensions

Suppose $n$ is a unit vector with three components $n_{1},n_{2},n_{3}$. Look at all vectors $w$ in $\mathbb{R}^{3}$ that are perpendicular to $n$ (so $w\cdot n=0$):

The vectors $w$ with $w\cdot n=0$ fill a 2-dimensional plane in $\mathbf{R}^{3}$

The whole plane is perpendicular to its “normal vector n”. The equation of a 2-dimensional plane in 3-dimensional space is $n_{1}w_{1}+n_{2}w_{2}+n_{3}w_{3}=0$. For the “xy plane” the normal vector n going straight upward has components 0, 0, 1. So the equation of the xy plane is just $w_{3}=0$ or z=0, which we already knew.

<!-- page 25 -->

# WORKED EXAMPLES

1.2 A For the vectors $\boldsymbol{v}=(3,4)$ and $\boldsymbol{w}=(4,3)$ test the Schwarz inequality on $\boldsymbol{v}\cdot\boldsymbol{w}$ and the triangle inequality on $\|\boldsymbol{v}+\boldsymbol{w}\|$. Find $\cos\theta$ for the angle between $\boldsymbol{v}$ and $\boldsymbol{w}$.

Solution The dot product is $v\cdot w=(3)(4)+(4)(3)=24$. The length of $v$ is $\|v\|=\sqrt{9+16}=5$ and also $\|w\|=5$. The sum $v+w=(7,7)$ has length $7\sqrt{2}<10$.

Schwarz inequality $|v\cdot w|\leq\|v\|\|w\|$ is 24<25.

Triangle inequality $\|v+w\|\leq\|v\|+\|w\|$ is $7\sqrt{2}<5+5$.

Cosine of angle

$$
\cos\theta=\frac{24}{25}\quad\text{Thin angle from }\boldsymbol{v}=(3,4)\text{ to }\boldsymbol{w}=(4,3)
$$

1.2 B Which $v$ and $w$ give equality $|v\cdot w|=\|v\|\|w\|$ and $\|v+w\|=\|v\|+\|w\|$?

Equality: One vector is a multiple of the other as in $w=cv$. Then the angle is $0^{\circ}$ or $180^{\circ}$. In this case $|\cos\theta|=1$ and $|v\cdot w|$ equals $\|v\|\|w\|$. If the angle is $0^{\circ}$, as in $w=2v$, then $\|v+w\|=\|v\|+\|w\|$ (both sides give $3||v||$). This $v,2v,3v$ triangle is flat.

1.2 C Find a unit vector $u$ in the direction of $v=(3,4)$. Find a unit vector $U$ that is perpendicular to $u$. There are two possibilities for $U$.

Solution For a unit vector $u$, divide $v$ by its length $\|v\|=5$. For a perpendicular vector $V$ we can choose $(-4,3)$ or $(4,-3)$. For a unit vector $U$, divide $V$ by its length $\|V\|=5$.

1.2 D We want to explain the angle formula $\boldsymbol{v}\cdot\boldsymbol{w}=||\boldsymbol{v}||||\boldsymbol{w}||\cos\theta$. This is $ab\cos\theta$ in the Law of Cosines $c^{2}=a^{2}+b^{2}-2ab\cos\theta$.

Use Pythagoras in the left triangle !

$$
\begin{aligned}c^{2}&=(a\sin\theta)^{2}+(b-a\cos\theta)^{2}\\&=a^{2}\sin^{2}\theta+b^{2}-2ab\cos\theta+a^{2}\cos^{2}\theta\\&=a^{2}+b^{2}-2ab\cos\theta\end{aligned}
$$

![](../images/21bb03642841d679680ddd32.png)

The picture shows the sides $a=||v||,b=||w||,c=||v-w||$ and two right triangles.

Compare with $||v-w||^{2}=||v||^{2}+||w||^{2}-2v\cdot w$ to match $v\cdot w$ with $||v||||w||\cos\theta$.

<!-- page 26 -->

# Problem Set 1.2

1 Calculate the dot products $u\cdot v$ and $u\cdot w$ and $u\cdot(v+w)$ and $w\cdot v$:

$$
\boldsymbol{u}=\begin{bmatrix}-.6\\.8\end{bmatrix}\quad\boldsymbol{v}=\begin{bmatrix}4\\3\end{bmatrix}\quad\boldsymbol{w}=\begin{bmatrix}1\\2\end{bmatrix}.
$$

2 Compute the lengths $\|\boldsymbol{u}\|$ and $\|\boldsymbol{v}\|$ and $\|\boldsymbol{w}\|$ of those vectors. Check the Schwarz inequalities $|\boldsymbol{u}\cdot\boldsymbol{v}|\leq\|\boldsymbol{u}\|\|\boldsymbol{v}\|$ and $|\boldsymbol{v}\cdot\boldsymbol{w}|\leq\|\boldsymbol{v}\|\|\boldsymbol{w}\|$.

3 Find unit vectors in the directions of v and w in Problem 1, and find the cosine of their angle $\theta$. Choose vectors a, b, c that make $0^{\circ}$, $90^{\circ}$, and $180^{\circ}$ angles with w.

4 For any unit vectors v and w, find the dot products (actual numbers) of

6 (a) Describe every vector $\boldsymbol{w}=(w_{1},w_{2})$ that is perpendicular to $\boldsymbol{v}=(2,-1)$.
(b) All vectors perpendicular to $\boldsymbol{V}=(1,1,1)$ lie on a _____ in 3 dimensions.
(c) The vectors perpendicular to both $(1,1,1)$ and $(1,2,3)$ lie on a _____.

7 Find the angle $\theta$ (from its cosine) between these pairs of vectors:

(a) $\boldsymbol{v}=\begin{bmatrix}1\\\sqrt{3}\end{bmatrix}$ and $\boldsymbol{w}=\begin{bmatrix}1\\0\end{bmatrix}$

(b) $v=\begin{bmatrix}2\\2\\-1\end{bmatrix}$ and $w=\begin{bmatrix}2\\-1\\2\end{bmatrix}$

(c) $\boldsymbol{v}=\begin{bmatrix}1\\\sqrt{3}\end{bmatrix}$ and $\boldsymbol{w}=\begin{bmatrix}-1\\\sqrt{3}\end{bmatrix}$

(d) $v=\begin{bmatrix}3\\1\end{bmatrix}$ and $w=\begin{bmatrix}-1\\-2\end{bmatrix}$.

8 True or false (give a reason if true or find a counterexample if false):

(a) If $\boldsymbol{u}=(1,1,1)$ is perpendicular to $\boldsymbol{v}$ and $\boldsymbol{w}$, then $\boldsymbol{v}$ is parallel to $\boldsymbol{w}$.
(b) If $\boldsymbol{u}$ is perpendicular to $\boldsymbol{v}$ and $\boldsymbol{w}$, then $\boldsymbol{u}$ is perpendicular to $\boldsymbol{v}+2\boldsymbol{w}$.
(c) If $\boldsymbol{u}$ and $\boldsymbol{v}$ are perpendicular unit vectors then $\|\boldsymbol{u}-\boldsymbol{v}\|^{2}=2$. Yes!

9 The slopes of the arrows from $(0,0)$ to $(v_{1},v_{2})$ and $(w_{1},w_{2})$ are $v_{2}/v_{1}$ and $w_{2}/w_{1}$. Suppose the product $v_{2}w_{2}/v_{1}w_{1}$ of those slopes is $-1$. Show that $v\cdot w=0$ and the vectors are perpendicular. (The line $y=4x$ is perpendicular to $y=-\frac{1}{4}x$.)

10 Draw arrows from $(0,0)$ to the points $\boldsymbol{v}=(1,2)$ and $\boldsymbol{w}=(-2,1)$. Multiply their slopes. That answer is a signal that $\boldsymbol{v}\cdot\boldsymbol{w}=0$ and the arrows are _____.

11 If $\boldsymbol{v}\cdot\boldsymbol{w}$ is negative, what does this say about the angle between $\boldsymbol{v}$ and $\boldsymbol{w}$? Draw a 3-dimensional vector $\boldsymbol{v}$ (an arrow), and show where to find all $\boldsymbol{w}$'s with $\boldsymbol{v}\cdot\boldsymbol{w}<0$.

<!-- page 27 -->

With $\boldsymbol{v}=(1,1)$ and $\boldsymbol{w}=(1,5)$ choose a number c so that $\boldsymbol{w}-c\boldsymbol{v}$ is perpendicular to c. Then find the formula for c starting from any nonzero v and w.

3 Find nonzero vectors $u,v,w$ that are perpendicular to $(1,1,1,1)$ and to each other.

The geometric mean of $x=2$ and $y=8$ is $\sqrt{xy}=4$. The arithmetic mean is larger: $\frac{1}{2}(x+y)=$ ___. This would come from the Schwarz inequality for $v=(\sqrt{2},\sqrt{8})$ and $w=(\sqrt{8},\sqrt{2})$. Find $\cos\theta$ for this $v$ and $w$.

How long is the vector $\boldsymbol{v}=(1,1,\ldots,1)$ in 9 dimensions? Find a unit vector $\boldsymbol{u}$ in the same direction as $\boldsymbol{v}$ and a unit vector $\boldsymbol{w}$ that is perpendicular to $\boldsymbol{v}$.

16 What are the cosines of the angles $\alpha,\beta,\theta$ between the vector $(1,0,-1)$ and the unit vectors $i,j,k$ along the axes? Check the formula $\cos^{2}\alpha+\cos^{2}\beta+\cos^{2}\theta=1$.

# Problems 17–20 lead to the main facts about lengths and angles in triangles.

The vectors $\boldsymbol{v}=(4,2)$ and $\boldsymbol{w}=(-1,2)$ are two sides of a right triangle. Check the Pythagoras formula $a^{2}+b^{2}=c^{2}$ which is for right triangles only:

$$
(\text{length of }v)^{2}+(\text{length of }w)^{2}=(\text{length of }v+w)^{2}.
$$

18 (Rules for dot products) These equations are simple but useful:

Use (1) and (2) with $u=v+w$ to prove $\|v+w\|^{2}=v\cdot v+2v\cdot w+w\cdot w$.

19 The “Law of Cosines” comes from $(\boldsymbol{v}-\boldsymbol{w})\cdot(\boldsymbol{v}-\boldsymbol{w})=\boldsymbol{v}\cdot\boldsymbol{v}-2\boldsymbol{v}\cdot\boldsymbol{w}+\boldsymbol{w}\cdot\boldsymbol{w}$:

Cosine Law

$$
\|\boldsymbol{v}-\boldsymbol{w}\|^{2}=\|\boldsymbol{v}\|^{2}-2\|\boldsymbol{v}\|\|\boldsymbol{w}\|\cos\theta+\|\boldsymbol{w}\|^{2}.
$$

Draw a triangle with sides $v$ and $w$ and $v-w$. Which of the angles is $\theta$ ?

The triangle inequality says: (length of $v+w$) $\leq$ (length of $v$) + (length of $w$).
Problem 18 found $\|v+w\|^{2}=\|v\|^{2}+2v\cdot w+\|w\|^{2}$. Increase that $v\cdot w$ to $\|v\|\|w\|$ to show that $\|side3\|$ cannot exceed $\|side1\|+\|side2\|$:

$$
\|\boldsymbol{v}+\boldsymbol{w}\|^{2}\leq(\|\boldsymbol{v}\|+\|\boldsymbol{w}\|)^{2}\text{ or }
$$

21 The Schwarz inequality $|v\cdot w|\leq\|v\|\|w\|$ by algebra instead of trigonometry:
(a) Multiply out both sides of $(v_{1}w_{1}+v_{2}w_{2})^{2}\leq(v_{1}^{2}+v_{2}^{2})(w_{1}^{2}+w_{2}^{2})$.
(b) Show that the difference between those two sides equals $(v_{1}w_{2}-v_{2}w_{1})^{2}$. This cannot be negative since it is a square—so the inequality is true.

22 One-line proof of the inequality $|\boldsymbol{u}\cdot\boldsymbol{U}|\leq1$ for unit vectors $(u_{1},u_{2})$ and $(U_{1},U_{2})$:

$$
|\boldsymbol{u}\cdot\boldsymbol{U}|\leq|u_{1}||U_{1}|+|u_{2}||U_{2}|\leq\frac{u_{1}^{2}+U_{1}^{2}}{2}+\frac{u_{2}^{2}+U_{2}^{2}}{2}=1.
$$

Put $(u_{1},u_{2})=(.6,.8)$ and $(U_{1},U_{2})=(.8,.6)$ in that whole line and find $\boldsymbol{u}\cdot\boldsymbol{U}$.

<!-- page 28 -->

![](../images/875b207105665402c1c9b2f1.png)

(a) Why is $|\cos\theta|$ never greater than 1? (b) Find $\cos\theta$ in an equilateral triangle.

Show that the squared diagonal lengths $\|\boldsymbol{v}+\boldsymbol{w}\|^{2}+\|\boldsymbol{v}-\boldsymbol{w}\|^{2}$ in a parallelogram add to the sum of the four squared side lengths $2\|\boldsymbol{v}\|^{2}+2\|\boldsymbol{w}\|^{2}$.

(Recommended) If $||\boldsymbol{v}||=5$ and $||\boldsymbol{w}||=3$, what are the smallest and largest possible values of $||\boldsymbol{v}-\boldsymbol{w}||$? What are the smallest and largest possible values of $\boldsymbol{v}\cdot\boldsymbol{w}$?

# Challenge Problems

26 Can three vectors in the $xy$ plane have $\boldsymbol{u}\cdot\boldsymbol{v}<0$ and $\boldsymbol{v}\cdot\boldsymbol{w}<0$ and $\boldsymbol{u}\cdot\boldsymbol{w}<0$? I don't know how many vectors in $xyz$ space can have all negative dot products. (Four of those vectors in the plane would certainly be impossible ...).

Find 4 perpendicular unit vectors of the form $\left(\pm\frac{1}{2},\pm\frac{1}{2},\pm\frac{1}{2},\pm\frac{1}{2}\right)$: Choose + or -.

Using $v=\operatorname{randn}(3,1)$ in MATLAB, create a random unit vector $u=v/\|v\|$. Using $V=\operatorname{randn}(3,30)$ create 30 more random unit vectors $U_{j}$. What is the average size of the dot products $|u\cdot U_{j}|$? In calculus, the average is $\int_{0}^{\pi}|\cos\theta|d\theta/\pi=2/\pi$.

29 In the $xy$ plane, when could four vectors $\boldsymbol{v}_{1}$, $\boldsymbol{v}_{2}$, $\boldsymbol{v}_{3}$, $\boldsymbol{v}_{4}$ not be the four sides of a quadrilateral? We could not allow them to have any 4 lengths.

<!-- page 29 -->

# 1.3 Matrices and Their Column Spaces

1 $A=\begin{bmatrix}1&2\\3&4\\5&6\end{bmatrix}$ is a 3 by 2 matrix: $m=3$ rows and $n=2$ columns. Rank 2.

2 The 3 components of $A\boldsymbol{x}$ are dot products of the 3 rows of $A$ with the vector $\boldsymbol{x}$ :

Row at a time A times x

$$
\left[\begin{array}{l l}1&2\\3&4\\5&6\end{array}\right]\left[\begin{array}{l}7\\8\end{array}\right]=\left[\begin{array}{l l}1\cdot7+2\cdot8\\3\cdot7+4\cdot8\\5\cdot7+6\cdot8\end{array}\right]=\left[\begin{array}{l}23\\53\\83\end{array}\right].
$$

3 Ax is also a combination of the columns of $A$ $\left[\begin{array}{cc}1&2\\3&4\\5&6\end{array}\right]\left[\begin{array}{c}7\\8\end{array}\right]=7\left[\begin{array}{c}1\\3\\5\end{array}\right]+8\left[\begin{array}{c}2\\4\\6\end{array}\right].$

4 The column space of $A$ contains all combinations $Ax=x_{1}a_{1}+x_{2}a_{2}$ of the columns.
5 Rank one matrices: All columns of $A$ (and all combinations $Ax$) are on one line.

Sections 1.1 and 1.2 explained the mechanics of vectors—linear combinations, dot products, lengths, and angles. We have vectors in $\mathbf{R}^{2}$ and $\mathbf{R}^{3}$ and every $\mathbf{R}^{n}$.

Section 1.3 begins the algebra of $m$ by $n$ matrices: our true goal. A typical matrix $A$ is a rectangle of $m$ times $n$ numbers—$m$ rows and $n$ columns. If $m$ equals $n$ then $A$ is a “square matrix”. The examples below are 3 by 3 matrices.

![](../images/624cb2ded79442be25d0b968.png)

We often think of the columns of $A$ as vectors $\boldsymbol{a}_{1},\boldsymbol{a}_{2},\ldots,\boldsymbol{a}_{n}$. Each of those $n$ vectors is in $m$-dimensional space. In this example the $\boldsymbol{a}$'s have $m=3$ components each:

$m=3$ rows
$n=4$ columns
3 by 4 matrix A

![](../images/fbbd556a13f362e0f069412d.png)

$$
A=\begin{bmatrix}a_{1}&a_{2}&a_{3}&a_{4}\end{bmatrix}=\begin{bmatrix}-1&1&0&0\\0&-1&1&0\\0&0&-1&1\end{bmatrix}
$$

This is a “difference matrix” because $A$ times $x$ produces a vector $Ax$ of differences like $x_{2}-x_{1}$. How does an $m$ by $n$ matrix $A$ multiply an $n$ by 1 vector $x$? There are two ways to the same answer—we work with the rows of $A$ or we work with the columns.

The row picture of $Ax$ will come from dot products of $x$ with the rows of $A$.

```
The row picture of $Ax$ will come from dot products of $x$ with the rows of $A$.
The column picture will come from linear combinations of the columns of $A$.
```

The column picture will come from linear combinations of the columns of $A$.

<!-- page 30 -->

Row picture of Ax Each row of $A$ multiplies the column vector $x$. Those multiplications row times column are dot products! The first dot product comes from row 1 of $A$:

$$
(\mathbf{row1})\cdot\boldsymbol{x}=(-1,1,0,0)\cdot(x_{1},x_{2},x_{3},x_{4})=\boldsymbol{x_{2}}-\boldsymbol{x_{1}}.
$$

It takes $m$ times $n$ small multiplications to find the $m=3$ dot products that go into $Ax$.

Three rows
Three dot products

$$
A\boldsymbol{x}=\begin{bmatrix}-1&1&0&0\\0&-1&1&0\\0&0&-1&1\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{bmatrix}=\begin{bmatrix}\text{row }1\cdot\boldsymbol{x}\\\text{row }2\cdot\boldsymbol{x}\\\text{row }3\cdot\boldsymbol{x}\end{bmatrix}=\begin{bmatrix}\boldsymbol{x_{2}}-\boldsymbol{x_{1}}\\\boldsymbol{x_{3}}-\boldsymbol{x_{2}}\\\boldsymbol{x_{4}}-\boldsymbol{x_{3}}\end{bmatrix}\tag{1}
$$

Notice well that each row of $A$ has the same number of components as the vector $x$. Four columns of $A$ multiply $x_{1}$ to $x_{4}$. Otherwise multiplying $Ax$ would be impossible.

Column picture of $Ax$ The matrix $A$ times the vector $x$ is a combination of the columns of $A$. The $n$ columns are multiplied by the $n$ numbers in $x$. Then add those column vectors $x_{1}a_{1},\ldots,x_{n}a_{n}$ to find the same vector $Ax$ as in equation (1):

$$
A\boldsymbol{x}=x_{1}(\text{column }\boldsymbol{a}_{1})+x_{2}(\text{column }\boldsymbol{a}_{2})+x_{3}(\text{column }\boldsymbol{a}_{3})+x_{4}(\text{column }\boldsymbol{a}_{4})\tag{2}
$$

This combination of $n$ columns involves exactly the same multiplications as dot products of $x$ with the $m$ rows. But it is higher level! We have a vector equation instead of three dot products. You see the same result $Ax$ in equation (1) above and equation (3) below.

# Combination of columns

$$
A\boldsymbol{x}=x_{1}\begin{bmatrix}-1\\0\\0\end{bmatrix}+x_{2}\begin{bmatrix}1\\-1\\0\end{bmatrix}+x_{3}\begin{bmatrix}0\\1\\-1\end{bmatrix}+x_{4}\begin{bmatrix}0\\0\\1\end{bmatrix}=\begin{bmatrix}\boldsymbol{x_{2}}-\boldsymbol{x_{1}}\\\boldsymbol{x_{3}}-\boldsymbol{x_{2}}\\\boldsymbol{x_{4}}-\boldsymbol{x_{3}}\end{bmatrix}\tag{3}
$$

Let me admit something right away. If I have numbers in $A$ and $x$, and I want to compute $Ax$, then I tend to use dot products: the row picture. But if I want to understand $Ax$, the column picture is better. “The column vector $Ax$ is a combination of the columns of $A$.”

We are aiming for a picture of not just one combination $Ax$ of the columns (from a particular $x$). What we really want is a picture of all combinations of the columns (from multiplying $A$ by all vectors $x$). This figure shows one combination $2a_{1}+a_{2}$ and then it tries to show the plane of all combinations $x_{1}a_{1}+x_{2}a_{2}$ (for every $x_{1}$ and $x_{2}$).

![](../images/3ef9729e30d026758a6429dc.png)

*Figure 1.7: A linear combination of $a_{1}$ and $a_{2}$. All linear combinations fill a plane.*

The next important words are independence, dependence, and column space.

<!-- page 31 -->

Here is a key point! Columns of $A$ might or might not contribute anything new. They might be combinations of earlier columns (which we already included). Example 1 shows 3 columns that give 3 new directions. Those columns are “independent”:

$$
A_{1}=\left[\begin{array}{l l l}{1}&{0}&{0}\\ {2}&{4}&{0}\\ {3}&{5}&{6}\end{array}\right]
$$

If we look at all combinations of the columns, we see all vectors $(b_{1},b_{2},b_{3})$ in 3D space. The first column $x_{1}(1,2,3)$ allows us to match any number $b_{1}$. Then $x_{2}(0,4,5)$ leaves $b_{1}$ alone and we can match any number $b_{2}$. Finally $x_{3}(0,0,6)$ doesn't touch $b_{1}$ and $b_{2}$ and allows us to match any $b_{3}$. We have found $x_{1},x_{2},x_{3}$ so that $A_{1}x=b$.

Independence means: The only combination of columns that produces $Ax=(0,0,0)$ is $x=(0,0,0)$. The columns are independent when each new column is a vector that we don't already have as a combination of previous columns. Independence will be important.

$$
A_{2}=\left[\begin{array}{l l l}1&2&3\\1&4&5\\6&0&6\end{array}\right]
$$

The opposite of independent is “dependent”. These three columns of $A_{2}$ are dependent. Column 3 is in the plane of columns 1 and 2. Nothing new from column 3.

I usually test independence going from left to right. The column $(1,1,6)$ is no problem. Column 2 is not a multiple of column 1 and $(2,4,0)$ gives a new direction. But column 3 is the sum of columns 1 and 2. The third column vector $(3,5,6)$ is not independent of $(1,1,6)$ and $(2,4,0)$. That matrix $A_{2}$ only has two independent columns.

If I went from right to left, I would start with independent columns 3 and 2. Then column 1 is a combination (column 3 minus column 2). Either way we find that the three columns are in the same plane: two independent columns produce a plane in 3D.

That plane is the column space of this matrix : Plane = all combinations of the columns.

Dependent columns in Example 2

$$
column1+column2-column3is(0,0,0).
$$

Example 3 $A_{3}=\begin{bmatrix}1&3&4\\2&6&8\\5&15&20\end{bmatrix}$

Now $a_{2}$ is 3 times $a_{1}$. And $a_{3}$ is 4 times $a_{1}$.

Every pair of columns is dependent.

This example is important. You could call it an extreme case. All three columns of $A_{3}$ lie on the same line in 3-dimensional space. That line consists of all column vectors $(c,2c,5c)$—all the multiples of $(1,2,5)$. Notice that c = 0 gives the center point $(0,0,0)$.

That line in 3D is the column space for this matrix $A_{3}$. The line contains all vectors $A_{3}x$. By allowing every vector $x$, we fill in the column space of $A_{3}$—and here we only filled one line. That is almost the smallest possible column space.

[^17]: The column space $\mathrm{C}(A)$ contains all vectors $Ax$: All combinations of the columns.

<!-- page 32 -->

# Thinking About the Column Space of A

“Vector spaces” are a central topic. Examples are coming unusually early. They give you a chance to see what linear algebra is about. The combinations of all columns produce the column space, but you only need independent columns. So we start with column 1, and go from left to right in identifying independent columns. Here are two examples $A_{4}$ and $A_{5}$.

$$
A_{4}=\left[\begin{array}{c c c c}{1}&{1}&{1}&{1}\\ {0}&{1}&{1}&{1}\\ {0}&{0}&{1}&{1}\\ {0}&{0}&{0}&{1}\end{array}\right]\qquad A_{5}=\left[\begin{array}{c c c c}{1}&{1}&{0}&{0}\\ {0}&{1}&{1}&{0}\\ {0}&{0}&{1}&{1}\\ {1}&{0}&{0}&{1}\end{array}\right]
$$

$A_{4}$ has four independent columns. For example, column 4 is not a combination of columns 1, 2, 3. There are no dependent columns in $A_{4}$. Triangular matrices like $A_{4}$ are easy provided the main diagonal has no zeros. Here the diagonal is 1, 1, 1, 1.

$A_{5}$ is not so easy. Columns 1 and 2 and 3 are independent. The big question is whether column 4 is a combination of columns 1, 2, 3. To match the final 1 in column 4, that combination will have to start with column 1.

To cancel the 1 in the top left corner of $A_{5}$, we need minus the second column. Then we need plus column 3 so that -1 and +1 in row 2 will also cancel. Now we see what is true about this matrix $A_{5}$: Only 3 independent columns because

$$
Column\ 4\ of\ A_{5}=Column\ 1-Column\ 2+Column\ 3.\tag{4}
$$

The next step is to “visualize” the column space—all combinations of the four columns. That word is in quotes because the task may be impossible. I don’t think that drawing a 4-dimensional figure would help (possibly this is wrong). $A_{4}$ is a good place to start.

Do you see why $\mathbf{C}(A_{4})$ is the whole space $\mathbf{R}^{4}$? If we look to algebra, we see that every vector $v$ in $\mathbf{R}^{4}$ is a combination of the columns. Here is the combination:

$$
\boldsymbol{v}=\begin{bmatrix}v_{1}\\v_{2}\\v_{3}\\v_{4}\end{bmatrix}=(v_{1}-v_{2})\begin{bmatrix}1\\0\\0\\0\end{bmatrix}+(v_{2}-v_{3})\begin{bmatrix}1\\1\\0\\0\end{bmatrix}+(v_{3}-v_{4})\begin{bmatrix}1\\1\\1\\0\end{bmatrix}+(v_{4})\begin{bmatrix}1\\1\\1\\1\end{bmatrix}\tag{5}
$$

This says : Every $v$ is in the column space. We solved the four equations $A_{4}x=v!$

The short useful word “span” describes all the linear combinations of a set of vectors. So the span of the columns of A (independent or not) is the column space.

Geometrically, here is one way to look at $A_{4}$. The first column $(1,0,0,0)$ is responsible for a line in 4-dimensional space. That line contains every vector $(c_{1},0,0,0)$. The second column is responsible for another line, containing every vector $(c_{2},c_{2},0,0)$. If you add every vector $(c_{1},0,0,0)$ to every vector $(c_{2},c_{2},0,0)$, you get a 2-dimensional plane inside 4-dimensional space. That plane is the span of columns 1 and 2.

<!-- page 33 -->

That was the first two columns. The main rule of linear algebra is keep going. The last two columns give two more directions in $\mathbf{R}^{4}$. The four columns are independent. At the end, equation (5) shows how every 4-dimensional vector is a combination of the four columns of $A_{4}$. The column space of $A_{4}$ is all of $\mathbf{R}^{4}$.

If we attempt the same plan for the matrix $A_{5}$, the first 3 columns cooperate. But column 4 of $A_{5}$ is a combination of columns 1, 2, 3. Those three columns combine to give a three-dimensional subspace inside $\mathbf{R}^{4}$. Column 4 happens to be in that subspace.

That three-dimensional subspace is the whole column space $\mathbf{C}(A_{5})$. We can only solve $A_{5}\boldsymbol{x}=\boldsymbol{v}$ when $\boldsymbol{v}$ is in $\mathbf{C}(A_{5})$. The matrix $A_{5}$ only has three independent columns.

I always write $\mathbf{C}(A)$ for the column space of $A$. When $A$ has $m$ rows, the columns are vectors in $m$-dimensional space $\mathbf{R}^{m}$. The column space might fill all of $\mathbf{R}^{m}$ or it might not. For $m=3$, here are all four possibilities for column spaces in 3-dimensional space :

<table><tr><td>1.</td><td>The whole space $\mathbf{R}^{3}$</td><td>$A$ has 3 independent columns</td></tr><tr><td>2.</td><td>A plane in $\mathbf{R}^{3}$ going through (0,0,0)</td><td>2 independent columns</td></tr><tr><td>3.</td><td>A line in $\mathbf{R}^{3}$ going through (0,0,0)</td><td>1 independent column</td></tr><tr><td>4.</td><td>The single point (0,0,0) in $\mathbf{R}^{3}$</td><td>$A$ is a matrix of zeros !</td></tr></table>

Here are simple matrices to show those four possibilities for the column space $\mathbf{C}(A)$:

$\left[\begin{array}{ccc}\mathbf{1}&0&0\\0&\mathbf{1}&0\\0&0&\mathbf{1}\end{array}\right]\quad\left[\begin{array}{ccc}\mathbf{1}&0&0\\0&\mathbf{1}&0\\0&0&0\end{array}\right]\quad\left[\begin{array}{ccc}\mathbf{1}&0&0\\0&0&0\\0&0&0\end{array}\right]\quad\left[\begin{array}{ccc}0&0&0\\0&0&0\\0&0&0\end{array}\right]$
$\mathbf{C}(A)=\mathbf{R}^{3}=xyz$ space
$\mathbf{C}(A)=xy$ plane
$\mathbf{C}(A)=x$ axis
$\mathbf{C}(A)=$ one point $(0,0,0)$

Author’s note The words “column space” did not appear in Chapter 1 of the 5th edition. I thought the idea of a space was too important to come so soon. Now I think that the best way to understand such an important idea is to see it early and often. It is examples more than definitions that make ideas clear—in mathematics as in life.

Here is a succession of questions. With practice in the next section 1.4, you will find the keys to the answers. They give a real understanding of any matrix $A$.

1. How many columns of $A$ are independent? That number $r$ is the “rank” of $A$.

2. Which are the first $r$ independent columns? They are a “basis” for the column space.

3. What combinations of those $r$ basic columns produce the remaining $n-r$ columns?

4. Write any $A$ as an $m$ by $r$ column matrix $C$ times an $r$ by $n$ matrix $R:A=CR$.

5. (Amazing) The r rows of R are a basis for the row space of A : combinations of rows.

Section 1.4 will explain how to multiply those matrices $C$ and $R$. The result is $A=CR$. $C$ contains columns from $A$. Please notice that the rows of $R$ do not come directly from $A$.

<!-- page 34 -->

# Matrices of Rank One

Now we come to the building blocks for all matrices. Every matrix of rank $r$ is the sum of $r$ matrices of rank one. For a rank one matrix, all column vectors lie along the same line. That one line through $(0,0,0)$ is the whole column space of the rank one matrix.

Example $A_{6}=\begin{bmatrix}1&3&-2\\4&12&-8\\2&6&-4\end{bmatrix}$ has rank $r=1$. All columns: same direction !

Columns 2 and 3 are multiples $3\boldsymbol{a}_{1}$ and $-2\boldsymbol{a}_{1}$ of the first column $\boldsymbol{a}_{1}=(1,4,2)$. The column space $\mathbf{C}(A_{6})$ is only a line containing all vectors $c\boldsymbol{a}_{1}=(c,4c,2c)$.

Here is a wonderful fact about any rank one matrix. You may have noticed the rows of $A_{6}$. All the rows are multiples of one row. When the column space is a single line in $m$-dimensional space, the row space is a single line in $n$-dimensional space. All rows of this matrix $A_{6}$ are multiples of ___.

An example like $A_{6}$ raises a basic question. If all columns are in the same direction, why does it happen that all rows are in the same direction? To find an answer, look first at this 2 by 2 matrix. Column 2 is $m$ times column 1:

$A=\begin{bmatrix}a&ma\\b&mb\end{bmatrix}$ Is row 2 a multiple of row 1?

Yes! The second row $(b,mb)$ is $\frac{b}{a}$ times the first row $(a,ma)$. If the column rank is 1, then the row rank is 1. To cover every possibility we have to check the case when a = 0. Then row 1 = $\begin{bmatrix}0&0\end{bmatrix}=0$ times row 2.

Our 2 by 2 proof is complete. Let me look at this 3 by 3 matrix. $\text{Rank}=1$ if $a\neq0$.

$A=\begin{bmatrix}a&ma&pa\\b&mb&pb\\c&mc&pc\end{bmatrix}$ Column 2 is m times column 1 Column 3 is p times column 1 Rows 2 and 3 are b/a and c/a times row 1

This matrix does not have two independent columns. Is it the same for the rows of $A$? Is row 2 in the same direction as row 1? Yes. Is row 3 in the same direction as row 1? Yes. The rule still holds. The row rank of this $A$ is also 1 (equal to the column rank).

Now jump from rank one matrices to all matrices. At this point we could make a guess: It looks possible that row rank equals column rank for every matrix. If $A$ has $r$ independent columns, then $A$ has $r$ independent rows. A wonderful fact!

I believe that this is the first great theorem in linear algebra. So far we have only seen the case of rank one matrices. The next section 1.4 will explain matrix multiplication $AB$ and lead us toward an understanding of “row rank = column rank” for all matrices.

<!-- page 35 -->

# Problem Set 1.3

This section introduced column spaces. But we don’t yet have a computational system to decide independence or dependence of column vectors. So these problems stay with whole numbers and small matrices.

1 Describe the column space of these matrices: a point, a line, a plane, all of 3D.

$$
A_{1}=\left[\begin{array}{l l}2&2\\1&1\\5&6\end{array}\right]\qquad A_{2}=\left[\begin{array}{l l}1&0\\1&1\\1&1\end{array}\right]\qquad A_{3}=\left[\begin{array}{l l}1&5\\2&10\\1&5\end{array}\right]\qquad A_{4}=\left[\begin{array}{l l}0&0\\0&0\\0&0\end{array}\right]
$$

2 Find a combination of the columns that produces $(0,0,0)$: column space = plane. The trivial combination (zero times every column) is not allowed.

Which columns are dependent on earlier columns?

$$
A_{1}=\left[\begin{array}{i}1&2&3\\4&5&6\\7&8&9\end{array}\right]
$$

$$
A_{2}=\left[\begin{array}{l l l}1&4&7\\2&5&8\\3&6&9\end{array}\right]
$$

3 Describe the column spaces in $\mathbf{R}^{3}$ of $B$ and $C$:

$$
B=\begin{bmatrix}1&2\\2&1\\3&3\end{bmatrix}\quad C=\begin{bmatrix}&\\B&-B\end{bmatrix}\quad(3\text{ rows},4\text{ columns})
$$

4 Multiply Ax and By and Iz using dot products as in (rows of $A$) $\cdot$ $x$:

$$
A\boldsymbol{x}=\left[\begin{array}{l l l}2&1&2\\4&2&4\\0&1&0\end{array}\right]\left[\begin{array}{l}1\\2\\5\end{array}\right]\quad B\boldsymbol{y}=\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l}4\\4\\10\end{array}\right]\quad I\boldsymbol{z}=\left[\begin{array}{l l l}1&0&0\\0&1&0\\0&0&1\end{array}\right]\left[\begin{array}{l}z_{1}\\z_{2}\\z_{3}\end{array}\right]
$$

5 Multiply the same $A$ times $x$ and $B$ times $y$ and $I$ times $z$ using combinations of the columns of $A$ and $B$ and $I$, as in $Ax=1$(column 1) + 2(column 2) + 5(column 3).
6 In Problem 5, how many independent columns does $A$ have? How many independent columns in $B$? How many independent columns in $A+B$?
7 Can you find $A$ and $B$ (both with two independent columns) so that $A+B$ has (a) 1 independent column (b) No independent columns (c) 4 independent columns
8 The “column space” of a matrix contains all combinations of the columns. Describe the column spaces in $\mathbf{R}^{3}$ of $A$ and $B$ and $C$:

$$
A=\left[\begin{array}{l l l}1&0&0\\0&1&0\\0&0&1\end{array}\right]\qquad B=\left[\begin{array}{l l}2&4\\1&2\\2&4\end{array}\right]\qquad C=\left[\begin{array}{l l l l}1&0&1&2\\0&2&2&4\\0&2&2&4\end{array}\right]
$$

9 Find a 3 by 3 matrix A with 3 independent columns and all nine entries = 1 or 2. What is the maximum possible number of 1's with independent columns?

<!-- page 36 -->

10 Complete $A$ and $B$ so that they are rank one matrices. What are the column spaces of $A$ and $B$? What are the row spaces of $A$ and $B$?

$$
A=\begin{bmatrix}3&\\5&15\end{bmatrix}\qquad B=\begin{bmatrix}1&2&-5\\4&\end{bmatrix}
$$

11 Suppose $A$ is a 5 by 2 matrix with columns $a_{1}$ and $a_{2}$. We include one more column to produce $B$ (5 by 3). Do $A$ and $B$ have the same column space if
(a) the new column is the zero vector? (b) the new column is $(1,1,1,1,1)$?
(c) the new column is the difference $a_{2}-a_{1}$?

12 Explain this important sentence. It connects column spaces to linear equations.

The equation $A\boldsymbol{x}=\boldsymbol{b}$ looks for a combination of $\boldsymbol{c}$olumns of $A$ that produces $\boldsymbol{b}$. What vector will solve $A\boldsymbol{x}=\boldsymbol{b}$ for these right hand sides $\boldsymbol{b}$?

$$
\left[\begin{array}{l l}1&3\\2&4\end{array}\right]\left[\begin{array}{l}x_{1}\\x_{2}\end{array}\right]=\left[\begin{array}{l}4\\6\end{array}\right]\quad\text{or}\quad\left[\begin{array}{l}-2\\-2\end{array}\right]\quad\text{or}\quad\left[\begin{array}{l}1\\1\end{array}\right]
$$

13 Find two 3 by 3 matrices $A$ and $B$ with the same column space = the plane of all vectors perpendicular to $(1,1,1)$. What is usually the column space of $A+B$?

14 Which numbers $q$ would leave $A$ with two independent columns?

$$
A=\left[\begin{array}{l l l}1&0&2\\3&1&9\\5&0&q\end{array}\right]\qquad A=\left[\begin{array}{l l l}1&4&7\\2&5&8\\3&6&q\end{array}\right]\qquad A=\left[\begin{array}{l l l}1&1&2\\2&2&4\\0&0&q\end{array}\right]
$$

15 Suppose $A$ times $x$ equals $b$. If you add $b$ as an extra column of $A$, explain why the rank $r$ (number of independent columns) stays the same.

# 16 True or false

(a) If the 5 by 2 matrices $A$ and $B$ have independent columns, so does $A+B$.

(b) If the $m$ by $n$ matrix $A$ has $n$ independent columns, then $m\geq n$.

(c) A random 3 by 3 matrix almost surely has 3 independent columns.

17 If $A$ and $B$ have rank 1, what are the possible ranks of $A+B$? Give an example of each possibility. Why is rank 4 impossible?

18 Find the linear combination $3s_{1}+4s_{2}+5s_{3}=b$. Then write $b$ as a matrix-vector multiplication $Sx$, with 3, 4, 5 in $x$. Compute the three dot products $(row\ of\ S)\cdot x$:

$$
s_{1}=\begin{bmatrix}1\\1\\1\end{bmatrix}\quad s_{2}=\begin{bmatrix}0\\1\\1\end{bmatrix}\quad s_{3}=\begin{bmatrix}0\\0\\1\end{bmatrix}\text{ go into the columns of }S.
$$

<!-- page 37 -->

19 If $(a,b)$ is a multiple of $(c,d)$ with $abcd\neq0$, show that $(a,c)$ is a multiple of $(b,d)$. This is surprisingly important; two columns are falling on one line. You could use numbers first to see how $a$, $b$, $c$, $d$ are related. The question will lead to:

If $\begin{bmatrix}a&b\\c&d\end{bmatrix}$ has dependent rows, then it also has dependent columns.

20 Solve these equations $S_{y}=b$ with $s_{1},s_{2},s_{3}$ in the columns of the sum matrix S:

$$
\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l}y_{1}\\y_{2}\\y_{3}\end{array}\right]=\left[\begin{array}{l}1\\1\\1\end{array}\right]\text{ and }\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l}y_{1}\\y_{2}\\y_{3}\end{array}\right]=\left[\begin{array}{l}1\\4\\9\end{array}\right].
$$

The sum of the first 3 odd numbers is _____. The sum of the first 10 is _____.

21 Solve these three equations for $y_{1}$, $y_{2}$, $y_{3}$ in terms of $c_{1}$, $c_{2}$, $c_{3}$:

$$
S\boldsymbol{y}=\boldsymbol{c}\qquad\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l}y_{1}\\y_{2}\\y_{3}\end{array}\right]=\left[\begin{array}{l}c_{1}\\c_{2}\\c_{3}\end{array}\right].
$$

Write the solution y as a matrix A times the vector c. A is the “inverse matrix” $S^{-1}$. Are the columns of S independent or dependent?

22 The three rows of this square matrix $A$ are dependent. Then linear algebra says that the three columns must also be dependent. Find $x\neq0$ that solves $Ax=0$:

$$
A=\begin{bmatrix}1&2&3\\3&5&6\\4&7&9\end{bmatrix}\quad\begin{array}{l}\text{Row 1}+\text{ row 2}=\text{ row 3}\\A\text{ has only two independent rows}\\\text{Then only two independent columns}\end{array}
$$

23 Which numbers c give dependent columns? Then a combination of columns is zero.

$$
\left[\begin{array}{l l l}1&1&0\\3&2&1\\7&4&c\end{array}\right]\quad\left[\begin{array}{l l l}1&0&c\\1&1&0\\0&1&1\end{array}\right]\quad\left[\begin{array}{l l l}c&c&c\\2&1&5\\3&3&6\end{array}\right]\quad\left[\begin{array}{l l l}c&1\\4&c\end{array}\right]
$$

24 If the columns combine into $Ax=0$ then each row of $A$ has row $\cdot x=0$:

$$
\text{If}\quad\left[\begin{array}{ccc}a_{1}&a_{2}&a_{3}\end{array}\right]\left[\begin{array}{c}x_{1}\\x_{2}\\x_{3}\end{array}\right]=\left[\begin{array}{c}0\\0\\0\end{array}\right]
$$

$$
\mathbf{then\ by\ rows}\left[\begin{array}{l}r_{1}\cdot x\\r_{2}\cdot x\\r_{3}\cdot x\end{array}\right]=\left[\begin{array}{l}0\\0\\0\end{array}\right].
$$

The three rows also lie in a plane. Why is that plane perpendicular to $x$?

<!-- page 38 -->

# 1.4 Matrix Multiplication $AB$ and $CR$

1 To multiply $AB$ we need row length for $A=\text{column length for }B$.

2 The number in row $i$, column $j$ of $AB$ is $(\text{row }i\text{ of }A)\cdot(\text{column }j\text{ of }B)$.

3 By columns: A times column j of B produces column j of AB.

4 Usually $AB$ is different from $BA$. But always $(AB)C=A(BC)$.

5 If $A$ has $r$ independent columns in $C$, then $A=CR=(m\times r)(r\times n)$.

We know how to multiply a matrix $A$ times a column vector $x$ or $b$. This section moves to matrix-matrix multiplication: a matrix $A$ times a matrix $B$. The new rule builds on the old one, when the matrix $B$ has columns $b_{1},b_{2},\ldots,b_{p}$. We just multiply $A$ times each of those $p$ columns of $B$ to find the $p$ columns of $AB$.

Column $j$ of $AB$ equals $A$ times column $j$ of $B$

$$
\text{If }B=\left[b_{1}\cdots b_{p}\right]\text{ then }AB=\left[Ab_{1}\cdots Ab_{p}\right]\tag{1}
$$

To see that clearly, start with a 2 by 2 “exchange matrix” for $B$. So $B$ has two columns $b_{1}$ and $b_{2}$. We multiply $A$ times each column to produce a column of $AB$:

$$
A\mathbf{b}_{1}=\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}\mathbf{0}\\\mathbf{1}\end{bmatrix}=\begin{bmatrix}\mathbf{2}\\\mathbf{4}\end{bmatrix}\quad A\mathbf{b}_{2}=\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}\mathbf{1}\\\mathbf{0}\end{bmatrix}=\begin{bmatrix}\mathbf{1}\\\mathbf{3}\end{bmatrix}\quad A\mathbf{B}=\begin{bmatrix}\mathbf{1}&\mathbf{2}\\\mathbf{3}&\mathbf{4}\end{bmatrix}\begin{bmatrix}\mathbf{0}&\mathbf{1}\\\mathbf{1}&\mathbf{0}\end{bmatrix}=\begin{bmatrix}\mathbf{2}&\mathbf{1}\\\mathbf{4}&\mathbf{3}\end{bmatrix}
$$

For this matrix $B$, the result of multiplying $AB$ is to exchange the columns of $A$.

There is more to see when we multiply the same $A$ by a full $2$ by $2$ matrix $B$:

$$
\left[\begin{array}{cc}1&2\\3&4\end{array}\right]\left[\begin{array}{cc}5&6\\7&8\end{array}\right]\text{ has }Ab_{1}=\left[\begin{array}{cc}1&2\\3&4\end{array}\right]\left[\begin{array}{c}5\\7\end{array}\right]\text{ and }Ab_{2}=\left[\begin{array}{cc}1&2\\3&4\end{array}\right]\left[\begin{array}{c}6\\8\end{array}\right]
$$

Here is the point. We can multiply $Ab_{1}$ (matrix times vector) the row way or the column way. The row way uses dot products of $b_{1}$ with every row of $A$:

Row way
Dot products

$$
A\boldsymbol{b}_{1}=\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}5\\7\end{bmatrix}=\begin{bmatrix}\text{row }1\cdot\boldsymbol{b}_{1}\\\text{row }2\cdot\boldsymbol{b}_{1}\end{bmatrix}=\begin{bmatrix}1\cdot5+2\cdot7\\3\cdot5+4\cdot7\end{bmatrix}=\begin{bmatrix}\boldsymbol{19}\\\boldsymbol{43}\end{bmatrix}\tag{2}
$$

The column way uses a combination of the columns of $A$ to find $Ab_{1}$. Same result:

Column way
Combine columns

$$
A\boldsymbol{b}_{1}=\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}5\\7\end{bmatrix}=\boldsymbol{5}\begin{bmatrix}1\\3\end{bmatrix}+\boldsymbol{7}\begin{bmatrix}2\\4\end{bmatrix}=\begin{bmatrix}5\\15\end{bmatrix}+\begin{bmatrix}14\\28\end{bmatrix}=\begin{bmatrix}\boldsymbol{19}\\\boldsymbol{43}\end{bmatrix}\tag{3}
$$

Both ways use the same 4 multiplications. With numbers like these, I think most people choose the row way. To multiply $AB$, take the dot product of each row of $A$ with each column of $B$. When $A$ has 2 rows and $B$ has 2 columns, that means 4 dot products.

<!-- page 39 -->

When $A$ is $m$ by $n$ and $B$ is $n$ by $p$, then $AB$ is $m$ by $p$. So we need $mp$ dot products.

Row way

Rows of A

$$
AB=\begin{bmatrix}\text{row }1\cdot\text{col }1&\text{row }1\cdot\text{col }2\\\text{row }2\cdot\text{col }1&\text{row }2\cdot\text{col }2\end{bmatrix}=\begin{bmatrix}19&22\\43&50\end{bmatrix}\tag{4}
$$

Now compute $AB$ the column way : combinations of columns of $A$. This is a vector operation and it produces whole columns of $AB$. Equation (3) found the first column. Now we find 22 and 50 in the second column of $AB$ from $A$ times $b_{2}$ :

$$
ColumnwayforAb_{2}Ab_{2}=\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}6\\8\end{bmatrix}=6\begin{bmatrix}1\\3\end{bmatrix}+8\begin{bmatrix}2\\4\end{bmatrix}=\begin{bmatrix}6\\18\end{bmatrix}+\begin{bmatrix}16\\32\end{bmatrix}=\begin{bmatrix}22\\50\end{bmatrix}\tag{5}
$$

Equations (3) and (5) gave the same two columns of $AB$ as equation (4). Both ways use the same 8 multiplications; only the order is different. To multiply an $m$ by $n$ matrix $A$ times an $n$ by $p$ matrix $B$, we can count the small multiplications: $AB$ is $m$ by $p$.

Row way mp dot products in AB, n multiplications each: mnp small multiplications
Column way p columns in AB, mn multiplications each: mnp small multiplications
The actual speed will depend on how the matrices are stored. I think column storage is usual. Please note that it is faster to move large pieces of a matrix from storage rather than individual numbers. In a big multiplication, matrix-matrix operations using BLAS 3 (Level 3 Basic Linear Algebra Subprograms) are the best. The comparison with Level 1 (vector-vector) and Level 2 (matrix-vector) is online at netlib.org/blas/.

So far we have used $(\text{row})\cdot(\text{column})$ dot products and $(\text{matrix})(\text{column})Ab_{j}$ in multiplying $AB$. The other two ways are $(\text{row})(\text{matrix})$ and $(\text{column})(\text{row})$, coming soon. All four ways use the same $mnp$ multiplications in varying orders to find $AB$.

If $A$ and $B$ are 2 by 2, that means $n^{3}=8$ small multiplications for $AB$.${}^{\dagger}$ See below.

# $AB$ is usually different from $BA$

For $B=\begin{bmatrix}0&1\\1&0\end{bmatrix}$, $AB$ exchanged the columns of $A$. But $BA$ exchanges the rows of $A$!

$$
AB=\left[\begin{array}{cc}2&1\\4&3\end{array}\right]\qquad BA=\left[\begin{array}{cc}0&1\\1&0\end{array}\right]\left[\begin{array}{cc}1&2\\3&4\end{array}\right]=\left[\begin{array}{cc}3&4\\1&2\end{array}\right]\tag{6}
$$

Matrix multiplication is not commutative. In general $BA\neq AB$. Multiply $A$ on the left for row operations on $A$, and multiply on the right by $B$ for column operations on $A$.

Question Why does squaring the exchange matrix give $B^{2}=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}0&1\\1&0\end{bmatrix}=I?$

[^19]: Strassen noticed that 7 multiplications are enough for 2 by 2 matrices, at the cost of extra additions. For $n$ by $n$ matrices this reduces the multiplication count to $n^{c}$, where $c=\log_{2}7$ instead of the usual $c=\log_{2}8=3$. Hard work has now reduced $c$ even more. Certainly $c$ cannot go below 2, because all of the $n^{2}$ entries in $A$ and $B$ must be used. Finding the smallest exponent $c$ is an extremely tough unsolved problem.

<!-- page 40 -->

# $AB$ times $C=A$ times $BC$

For matrix multiplication, this associative law is true. We are not willing to give up this extremely useful law. We can multiply $AB$ first or we can multiply $BC$ first. The matrices stay in the order $A,B,C$ and their sizes must be right for multiplication: $A$ is $m\times n$ $B$ is $n\times p$ $C$ is $p\times q$. Then $AB$ is $m\times p$ and $(AB)C$ is $m\times q$. We can test the law using the exchange matrix $B$ on the rows and the columns of $A$:

$$
(BA)B=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}0&1\\1&0\end{bmatrix}=\begin{bmatrix}3&4\\1&2\end{bmatrix}\begin{bmatrix}0&1\\1&0\end{bmatrix}=\begin{bmatrix}4&3\\2&1\end{bmatrix}
$$

$$
B(AB)=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}1&2\\3&4\end{bmatrix}\begin{bmatrix}0&1\\1&0\end{bmatrix}=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}2&1\\4&3\end{bmatrix}=\begin{bmatrix}4&3\\2&1\end{bmatrix}
$$

So row operations on $A$ can come before or after column operations on $A$.

Notice the meaning of $(AB)C=A(BC)$ when $C$ is just a column vector $x$. If that vector $x$ has a single 1 in component $j$, then the associative law is $(AB)x=A(Bx)$. This tells us how to multiply matrices! The left side is column $j$ of $AB$. The right side is $A$ times column $j$ of $B$. So their equality is exactly the rule for matrix multiplication that we saw in equation (1). It is simply the right rule.

Let me bring together the important facts about $ABC$ and also $A$ times $B+C$:

Associative $(AB)C=A(BC)$ and Distributive $A(B+C)=AB+AC$ (7)

```
Associative $(AB)C = A(BC)$ and Distributive $A(B+C)=AB+AC$ (7)
```

# Review of $AB$

Dot products $(\text{Row }i\text{ of }A)\cdot(\text{Col }j\text{ of }B)=(AB)_{ij}=$ number in row $i$, $\text{col }j$ of $AB$
Combine columns $(\text{Matrix }A)(\text{Column }b_{j}\text{ of }B)$ $=$ vector in column $j$ of $AB$

With numbers (the usual way), $mp$ dot products produce the $m$ by $p$ matrix $AB$. With vectors (the big picture), $p$ combinations $Ab_{j}$ produce the $p$ columns of $AB$.

For computing by hand, I would use the row way to find each number in $AB$. I visualize multiplication by columns: The columns $Ab_{j}$ in $AB$ are combinations of columns of $A$.

# Rank One Matrices and $A=CR$

All columns of a rank one matrix lie on the same line. That line is the column space of A. Examples in Section 1.3 pointed to a remarkable fact: The rows also lie on a line. When all the columns of A are in the same column direction, then all the rows of A are in the same row direction. Here is a new example of this extreme case: rank r = 1.

$$
\mathbf{Example~1}\qquad A=\left[\begin{array}{I}1&2&10&100\\3&6&30&300\\2&4&20&200\end{array}\right]=\begin{array}{l}\text{rank one matrix}\\\text{one independent column}\\\text{one independent row !}\end{array}
$$

<!-- page 41 -->

All columns are multiples of $(1,3,2)$. All rows are multiples of $1\ 2\ 10\ 100$. Only one independent row when there is only one independent column. Why is this true? Another example: Matrix of all 1's = (Column of 1's) times (Row of 1's).

Our approach is through matrix multiplication. We factor $A$ into $C$ times $R$. For this very special matrix, $C$ has one column and $R$ has one row. $CR$ is $(3\times1)(1\times4)$.

$$
\textbf{Rank}=1\quad\boxed{A=\begin{bmatrix}1&2&10&100\\3&6&30&300\\2&4&20&200\end{bmatrix}=\begin{bmatrix}1\\3\\2\end{bmatrix}\begin{bmatrix}1&2&10&100\end{bmatrix}=CR}
$$

The dot products (row of $C$) $\cdot$ (column of $R$) are small multiplications like 1 times 1. The last dot product is 2 times 100. We are following the dot product rule! This is multiplication of thin matrices $CR$. 12 small multiplications produce the 12 numbers in $A$.
The rows of $A$ are numbers 1, 3, 2 times the (only) row [ 1 2 10 100 ] of $R$. By factoring this special $A$ into one column times one row, the conclusion jumps out:

If the column space of $A$ is a line, the row space of $A$ is also a line.

One column in $C$, one row in $R$. Our next goal is to allow $r$ columns in $C$ and to find $r$ rows in $R$. And to see $A=CR$. That number $r$ is the “rank” of $A$.

# C Contains the First r Independent Columns of A

Suppose we go from left to right, looking for independent columns in any matrix $A$:

If column 1 of $A$ is not all zero, put it into the matrix $C$
If column 2 of $A$ is not a multiple of column 1, put it into $C$
If column 3 of $A$ is not a combination of columns 1 and 2, put it into $C$. Continue.

At the end $C$ will have $r$ columns taken from $A$. That number $r$ is the rank of $A$ and $C$. The $n$ columns of $A$ might be dependent. The $r$ columns of $C$ will surely be independent.

Independent No column of $C$ is a combination of previous columns
columns No combination of columns gives $Cx=0$ except $x=$ all zeros

Those $r$ independent columns in $C$ combine to give all $n$ columns in $A$.

$C\boldsymbol{x}=0$ means that $x_{1}$(column 1 of $C$) + $x_{2}$(column 2 of $C$) + $\cdots$ = zero vector. With independent columns, $C\boldsymbol{x}=0$ only happens if all $x$'s are zero. Otherwise we can divide by the last nonzero coefficient $x$ and that column would be a combination of the earlier columns—which our construction forbids. $C$ always has independent columns.

Example 2 $A=\begin{bmatrix}2&6&4\\4&12&8\\1&3&5\end{bmatrix}$ leads to $C=\begin{bmatrix}2&4\\4&8\\1&5\end{bmatrix}$ Rank $r=2$

Columns 1 and 3 go into $C$. Column 2 is 3 times column 1: not independent, not in $C$.

<!-- page 42 -->

# Matrix Multiplication $C$ times $R$

R tells how to produce all columns of A from the columns of C. Then A = CR. The first column of A is actually in C, so the first column of R just has 1 and 0. The third column of A comes second in C, so the third column of R just has 0 and 1.

(9)

Notice $I$
inside $R$ $A=CR$ is $\begin{bmatrix}2&6&4\\4&12&8\\1&3&5\end{bmatrix}=\begin{bmatrix}2&4\\4&8\\1&5\end{bmatrix}\begin{bmatrix}1&?&0\\0&?&1\end{bmatrix}.$ (9)

Two columns of $A$ went straight into $C$, so part of $R$ is the identity matrix. The question marks are in column 2 because column 2 of $A$ is not in $C$. It is a dependent column. Column 2 of $A$ is 3 times column 1, so that number 3 goes into $R$.

$$
\begin{array}{l}A\text{ is }m\times n\\C\text{ is }m\times r\\R\text{ is }r\times n\end{array}\quad\boldsymbol{A=CR}\text{ is }\left[\begin{array}{ccc}2&6&4\\4&12&8\\1&3&5\end{array}\right]=\left[\begin{array}{ccc}2&4\\4&8\\1&5\end{array}\right]\left[\begin{array}{ccc}1&3&0\\0&0&1\end{array}\right]\tag{10}
$$

That example is typical of $A=CR$. We review the descriptions of $C$ and $R$.

1. C contains a full set of r independent columns (chosen left to right) in A

2. $R=[\begin{matrix}I&F\end{matrix}]$ contains the identity matrix $I$ in the same $r$ columns that held $C$.

3. The dependent columns of A are combinations CF of the independent columns in C. That matrix F goes into the other n - r columns of $R=\begin{bmatrix}I&F\end{bmatrix}$. A = CR becomes $A=C\begin{bmatrix}I&F\end{bmatrix}=\begin{bmatrix}C&CF\end{bmatrix}=\begin{bmatrix}$indep cols of A&dep cols of A$\end{bmatrix}$ (in correct order) C has the same column space as A. R has the same row space as A. Here $F=\begin{bmatrix}-1\\2\end{bmatrix}$

$$
\begin{array}{l}\textbf{Example 3}\\\textbf{of }A=CR\\\textbf{Rank 2}\end{array}\quad\left[\begin{array}{ccc}1&2&3\\4&5&6\\7&8&9\end{array}\right]=\left[\begin{array}{ccc}1&2\\4&5\\7&8\end{array}\right]\left[\begin{array}{ccc}\mathbf{1}&\mathbf{0}&-\mathbf{1}\\\mathbf{0}&\mathbf{1}&\mathbf{2}\end{array}\right]\tag{11}
$$

When a column of $A$ goes into $C$, a column of $I$ goes into $R$.

```
Column $j$ of $A = C$ times column $j$ of $R$.    Row $i$ of $A = \text{row } i$ of $C$ times $R$.
```

If all columns of $A$ are independent, then $C=A$. What matrix is $R$? Answer $R=I$.

<!-- page 43 -->

Chapter 1 finds $C$ (independent columns of $A$) before $R$. Chapter 3 will find $R$ first.
Here column 3 of $A$ is the 2nd independent column in $C$. Then column 3 of $R$ is $\begin{bmatrix}0\\1\end{bmatrix}$
$A=\begin{bmatrix}1&2&3&4\\1&2&4&5\end{bmatrix}=\begin{bmatrix}1&3\\1&4\end{bmatrix}\begin{bmatrix}1&2&0&1\\0&0&1&1\end{bmatrix}=CR$ All three ranks = 2
$R$ tells how to recover all columns of $A$ from the independent columns in $C$.

Here is an informal proof that the row rank of $A$ equals the column rank of $A$

1. The $r$ columns of $C$ are independent (they are chosen that way from $A$)

2. Every column of $A$ is a combination of those $r$ columns of $C$ (this is $A=CR$)

3. The $r$ rows of $R$ are independent (they contain the $r$ by $r$ matrix $I$)

4. Every row of $A$ is a combination of the $r$ rows of $R$ (this is $A=CR$ by rows!)

# How to Find the Matrix R

Up to now you have had very little help in discovering the matrix $R$ in $A=CR$. If you could tell that column 3 of this matrix $A$ is a combination of columns 1 and 2, then the numbers $x$ and $y$ in that combination will go into column 3 of $R$:

Example 4 $A=\begin{bmatrix}1&3&4\\2&4&2\\3&7&6\end{bmatrix}$ $x\begin{bmatrix}1\\2\\3\end{bmatrix}+y\begin{bmatrix}3\\4\\7\end{bmatrix}\stackrel{?}{=}\begin{bmatrix}4\\2\\6\end{bmatrix}$. (12)

(12)

But even for this small matrix, we can't immediately see $x$ and $y$. So we don't know the rank of $A$ (2 or 3 ?). There has to be a good way to discover $x$ and $y$.

That good way is elimination. It will be the key algorithm in Chapter 2 for square matrices and again in Chapter 3 for all matrices. We want to introduce it now for this matrix.

The idea is to simplify $A$ by “row operations”. That will simplify the equations for $x$ and $y$. We will eliminate the 2 and 3 in column 1 of $A$. To do that, subtract 2 times row 1 from row 2 of $A$ and also subtract 3 times row 1 from row 3. The matrix $A$ changes to $B$.

$$
B=\begin{bmatrix}1&3&4\\0&-2&-6\\0&-2&-6\end{bmatrix}\qquad x\begin{bmatrix}1\\0\\0\end{bmatrix}+y\begin{bmatrix}3\\-2\\-2\end{bmatrix}\stackrel{?}{=}\begin{bmatrix}4\\-6\\-6\end{bmatrix}\tag{13}
$$

We only did what is legal. Subtracting an equation from an equation leaves a new equation. The new equation is $-2y=-6$, so we know y = 3. Then if x = -5 the top equation becomes $-5+9=4$, which is correct. The original equations (12) are solved by $-5,3$:

$$
\begin{array}{r}x=-5\\y=+3\end{array}-5\left[\begin{array}{c}1\\2\\3\end{array}\right]+3\left[\begin{array}{c}3\\4\\7\end{array}\right]=\left[\begin{array}{c}4\\2\\6\end{array}\right]
$$

Column 3 of $A$ is dependent

<!-- page 44 -->

So $-5$ and $3$ are the numbers we needed in column 3 of $R$. All the ranks are $r=2$:

$$
A=\left[\begin{array}{l l l}1&3&4\\2&4&2\\3&7&6\end{array}\right]=\left[\begin{array}{l l l}1&3\\2&4\\3&7\end{array}\right]\left[\begin{array}{l l l}1&0&-5\\0&1&3\end{array}\right]=CR.\tag{14}
$$

There is more to see in this example. The elimination process that reduced $A$ to $B$ is called row reduction. I will complete it from $B$ to $U$, to make the matrix even simpler. Just subtract row 2 of $B$ from row 3 of $B$ to see a row of zeros in $U$:

$$
A\to B=\left[\begin{array}{l l l}1&3&4\\0&-2&-6\\0&-2&-6\end{array}\right]\to U=\left[\begin{array}{l l l}1&3&4\\0&-2&-6\\0&0&0\end{array}\right]=\begin{array}{l}\textbf{upper triangular}\\\textbf{matrix }U\end{array}.\tag{15}
$$

That zero row is a clear signal: the row rank is also 2. Chapter 2 will stop with $U$. Chapter 3 will eliminate upward to produce more zeros. We end up with $R_{0}$ and $R$:

$$
U=\left[\begin{array}{c c c}{1}&{3}&{4}\\ {0}&{-2}&{-6}\\ {0}&{0}&{0}\end{array}\right]\to\left[\begin{array}{c c c}{1}&{3}&{4}\\ {0}&{1}&{3}\\ {0}&{0}&{0}\end{array}\right]\to\left[\begin{array}{c c c}{1}&{0}&{-5}\\ {0}&{1}&{3}\\ {0}&{0}&{0}\end{array}\right]=R_{0}
$$

All rows of $R_{0}$ are combinations of the original rows of $A$

That zero row of $R_{0}$ shows that $A$ has rank $r=2$

Those words “basis” and “dimension” will be properly defined later in Section 3.4.

Chapter 1 starts with independent columns of A, placed in C.
Chapter 3 starts with the rows of A, and combines them into R.

We are emphasizing $CR$ because both matrices are so important. $C$ contains $r$ independent columns of $A$. $R$ tells how to combine those columns to give all columns of $A$. ($R$ contains $I$, because $r$ columns of $A$ are already in $C$.) Chapter 3 will produce $R$ directly from $A$ by elimination, the most used algorithm in computational mathematics.

A = CR will be the key to a fundamental problem: Solving linear equations Ax = b.

<!-- page 45 -->

# Columns of $A$ times Rows of $B$ ... Columns of $C$ times Rows of $R$

Before this chapter ends, I want to add this message. There is another way to multiply matrices (producing the same matrix $AB$ or $CR$ as always). This way is not so well known, but it is powerful. The new way multiplies columns of $A$ times rows of $B$.

$$
AB=\begin{bmatrix}|&|\\a_{1}&\cdots&a_{n}\\|&|\end{bmatrix}\begin{bmatrix}-&b_{1}^{*}&-\\&\vdots&\\-&b_{n}^{*}&-\end{bmatrix}=a_{1}b_{1}^{*}+a_{2}b_{2}^{*}+\cdots+a_{n}b_{n}^{*}.\\\text{columns }a_{k}\quad\text{rows }b_{k}^{*}\quad\text{Add columns }a_{k}\text{ times rows }b_{k}^{*}
$$

Those matrices $a_{k}b_{k}^{*}$ are called outer products. We recognize that they have rank one : column times row. They are entirely different from dot products (rows times columns). If $A$ is an $m$ by $n$ matrix and $B$ is an $n$ by $p$ matrix, then columns of $A$ times rows of $B$ adds up to the same answer $AB$ as dot products of rows of $A$ and columns of $B$.

AB involves the same mnp small multiplications but in a new order !

(Row) • (Column) mp dot products, n multiplications each total mnp
(Column) (Row) n rank one matrices, mp multiplications each total mnp

Columns × Rows $\begin{bmatrix}1&4\\2&5\\3&6\end{bmatrix}\begin{bmatrix}7&8&9\\10&11&12\end{bmatrix}=\begin{bmatrix}1\\2\\3\end{bmatrix}\begin{bmatrix}7&8&9\end{bmatrix}+\begin{bmatrix}4\\5\\6\end{bmatrix}\begin{bmatrix}10&11&12\end{bmatrix}$

$\text{Rank 1}+\text{Rank 1}=\begin{bmatrix}7&8&9\\14&16&18\\21&24&27\end{bmatrix}+\begin{bmatrix}40&44&48\\50&55&60\\60&66&72\end{bmatrix}=\begin{bmatrix}47&52&57\\64&71&78\\81&90&99\end{bmatrix}=AB$

This example has $mnp=(3)(2)(3)=18$. At the start of the second line you see the 18 multiplications (in two 3 by 3 matrices). Then 9 additions give the correct answer $AB$.

As we learned in this section, the rank of $AB$ is 2. Two independent columns, not three. Two independent rows, not three. The next chapter uses different words. $AB$ has no inverse matrix: it is not invertible. And in Chapter 5: The determinant of $AB$ is zero.

# Note about the matrix $R$

We were amazed to learn that the row matrix $R$ in $A=CR$ is already a famous matrix in linear algebra! It is essentially the “reduced row echelon form” of the original $A$. MATLAB calls it $\mathbf{rref}(A)$ and includes $m-r$ zero rows. With the zero rows, we call it $R_{0}$.

The factorization $A=CR$ is a big step in linear algebra. The Problem Set will look closely at the matrix $R$, its form is remarkable. $R$ has the identity matrix in $r$ columns. Then $C$ multiplies each column of $R$ to produce a column of $A$. $R_{0}$ comes in Chapter 3.

Example 5 $A=\left[\begin{array}{ccc}a_{1}&a_{2}&3a_{1}+4a_{2}\end{array}\right]=\left[\begin{array}{ccc}a_{1}&a_{2}\end{array}\right]\left[\begin{array}{ccc}1&0&3\\0&1&4\end{array}\right]=CR.$

<!-- page 46 -->

Here $a_{1}$ and $a_{2}$ are the independent columns of $A$. The third column is dependent—a combination of $a_{1}$ and $a_{2}$. Therefore it is in the plane produced by columns 1 and 2. All three matrices $A,C,R$ have rank $r=2$.

We can try that new way (columns $\times$ rows) to quickly multiply $CR$ in Example 5:
Columns of $C$ times rows of $R$ $CR=a_{1}[1\ 0\ \ 3]+a_{2}[0\ 1\ \ 4]=[a_{1}\ a_{2}\ 3a_{1}+4a_{2}]=A$

# (3 by 2) $(2\text{ by }4)=(3\text{ by }4)$

# Four Ways to Multiply $AB=C$

![](../images/911c5e81dbf5660955036a33.png)

# Problem Set 1.4

1 Rewrite this four-way table for $AB=C$ when $A$ is $m$ by $n$ and $B$ is $n$ by $p$. How many dot products and columns and rows and rank one matrices go into $AB?$ In all four cases the total count of small multiplications is $mnp$.
2 If all columns of $A=\begin{bmatrix}a&a&a\end{bmatrix}$ contain the same $a\neq0$, what are $C$ and $R$?
3 Multiply $A$ times $B$ (3 examples) using dot products: (each row) $\cdot$ (each column).

$$
\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l l l}1&0&0\\-1&1&0\\1&-1&1\end{array}\right]\quad\left[\begin{array}{l l l}1&2&3\end{array}\right]\left[\begin{array}{l l l}4\\5\\6\end{array}\right]\quad\left[\begin{array}{l l l}4\\5\\6\end{array}\right]\left[\begin{array}{l l l}1&2&3\end{array}\right]
$$

4 Test the truth of the associative law $(AB)C=A(BC)$.

$$
(a)\left[1\ 1\right]\left[1\ 1\right]\left[1\ 1\ 1\right]
$$

$$
(b)\quad\left[\begin{array}{cc}1&2\\0&1\end{array}\right]\left[\begin{array}{cc}1&3\\0&1\end{array}\right]\left[\begin{array}{cc}1&4\\0&1\end{array}\right]
$$

<!-- page 47 -->

5 Why is it impossible for a matrix A with 7 columns and 4 rows to have 5 independent columns? This is not a trivial or useless question.

6 Going from left to right, put each column of $A$ into the matrix $C$ if that column is not a combination of earlier columns:

$$
A=\begin{bmatrix}2&-2&1&6&0\\1&-1&0&2&0\\3&-3&0&6&1\end{bmatrix}\qquad C=\begin{bmatrix}2&\\1&\\3&\end{bmatrix}
$$

7 Find $R$ in Problem 6 so that $A=CR$. If your $C$ has $r$ columns, then $R$ has $r$ rows. The 5 columns of $R$ tell how to produce the 5 columns of $A$ from the columns in $C$.

8 This matrix $A$ has 3 independent columns. So $C$ has the same 3 columns as $A$. What is the 3 by 3 matrix $R$ so that $A=CR$? What is different about $B=CR$?

$$
\text{Upper triangular}\quad A=\begin{bmatrix}2&2&2\\0&4&4\\0&0&6\end{bmatrix}\quad B=\begin{bmatrix}2&2&2\\0&0&4\\0&0&6\end{bmatrix}
$$

9 Suppose $A$ is a random 4 by 4 matrix. The probability is 1 that the columns of $A$ are “independent”. In that case, what are the matrices $C$ and $R$ in $A=CR?$

Note Random matrix theory has become an important part of applied linear algebra—especially for very large matrices when even multiplication $AB$ is too expensive. An example of “probability 1” is choosing two whole numbers at random. The probability is 1 that they are different. But they could be the same! Problem 10 is another example of this type.

10 Suppose $A$ is a random 4 by 5 matrix. With probability 1, what can you say about $C$ and $R$ in $A=CR$? In particular, which columns of $A$ (going into $C$) are probably independent of previous columns, when you go from left to right?

11 Create your own example of a 4 by 4 matrix $A$ of rank $r=2$. Then factor $A$ into $CR=(4\text{ by }2)(2\text{ by }4)$.

12 Factor these matrices into $A=CR=(m\text{ by }r)(r\text{ by }n)$: all ranks equal to $r$.

$$
A_{1}=\begin{bmatrix}1&2&3\\1&3&4\end{bmatrix}\quad A_{2}=\begin{bmatrix}0&1&2&3\\0&1&3&5\end{bmatrix}\quad A_{3}=\begin{bmatrix}2&1&3\\6&3&9\end{bmatrix}\quad A_{4}=\begin{bmatrix}1&0&0&4\\0&2&2&0\end{bmatrix}
$$

Starting from $C=\begin{bmatrix}1\\3\end{bmatrix}$ and $R=\begin{bmatrix}2&4\end{bmatrix}$ compute CR and RC and CRC and RCR.

14 Complete these 2 by 2 matrices to meet the requirements printed underneath:

$$
\left[\begin{array}{l l}3&6\\5\end{array}\right]\qquad\left[\begin{array}{l l}6&7\\7\end{array}\right]\qquad\left[\begin{array}{l l}2\\3&6\end{array}\right]\quad\left[\begin{array}{l l}3&4\\&-3\end{array}\right]
$$

rank one orthogonal columns rank 2 $A^{2}=I$

<!-- page 48 -->

15 Suppose $A=CR$ with independent columns in $C$ and independent rows in $R$. Explain how each of these logical steps follows from $A=CR=(m\text{ by }r)(r\text{ by }n)$.

1. Every column of $A$ is a combination of columns of $C$.

2. Every row of $A$ is a combination of rows of $R$. What combination is row 1?

3. The number of columns of $C$ = the number of rows of $R$ (needed for $CR$).

4. Column rank equals row rank. The number of independent columns of A equals the number of independent rows in A.

16 (a) The vectors $ABx$ produce the column space of $AB$. Show why this vector $ABx$ is also in the column space of $A$. (Is $ABx=Ay$ for some vector $y$?) Conclusion: The column space of $A$ contains the column space of $AB$.

(b) Choose nonzero matrices $A$ and $B$ so the column space of $AB$ contains only the zero vector. This is the smallest possible column space.

17 True or false, with a reason (not easy):

(a) If $3$ by $3$ matrices $A$ and $B$ have rank $1$, then $AB$ will always have rank $1$.

(b) If $3$ by $3$ matrices $A$ and $B$ have rank $3$, then $AB$ will always have rank $3$.
(c) If $A$ and $B$ have rank $3$, then $AB$ will always have rank $3$.

(c) Suppose $AB=BA$ for every 2 by 2 matrix $B$. Then $A=\begin{bmatrix}c&0\\0&c\end{bmatrix}=cI$ for some number $c$. Only those matrices $A=cI$ commute with every $B$.

18 This section mentioned a special case of the law $(AB)C=A(BC)$.

$$
A=C=\text{ exchange matrix }\left[\begin{array}{cc}0&1\\1&0\end{array}\right]\qquad B=\left[\begin{array}{cc}1&2\\3&4\end{array}\right].
$$

(a) First compute $AB$ (row exchange) and also $BC$ (column exchange).

(b) Now compute the double exchanges: $(AB)C$ with rows first and $A(BC)$ with columns first. Verify that those double exchanges produce the same $ABC$.

19 Test the column-row matrix multiplication in equation (16) to find $AB$ and $BA$:

$$
AB=\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\left[\begin{array}{l l l}1&1&1\\0&1&1\\0&0&1\end{array}\right]\quad BA=\left[\begin{array}{l l l}1&1&1\\0&1&1\\0&0&1\end{array}\right]\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]
$$

20 How many small multiplications for $(AB)C$ and $A(BC)$ if those matrices have sizes $ABC=(4\times3)(3\times2)(2\times1)$? The two counts are different.

<!-- page 49 -->

# Thoughts on Chapter 1

Most textbooks don’t have a place for the author’s thoughts. But a lot of decisions go into starting a new textbook. This chapter has intentionally jumped right into the subject, with discussion of independence and rank. There are so many good ideas ahead, and they take time to absorb, so why not get started? Here are two questions that influenced the writing.

What makes this subject easy? All the equations are linear.

What makes this subject hard? So many equations and unknowns and ideas.

Book examples are small size. But if we want the temperature at many points of an engine, there is an equation at every point: easily $n=1000$ unknowns.

I believe the key is to work right away with matrices. $Ax=b$ is a perfect format to accept problems of all sizes. The linearity is built into the symbols $Ax$ and the rule is $A(x+y)=Ax+Ay$. Each of the $m$ equations in $Ax=b$ represents a flat surface:

$2x+5y-4z=6$ is a plane in three-dimensional space

$2x+5y-4z+7w=9$ is a 3D plane (hyperplane?) in four-dimensional space

Linearity is on our side, but there is a serious problem in visualizing 10 planes meeting in 11-dimensional space. Hopefully they meet along a line: dimension $11-10=1$. An 11th plane should cut through that line at one point (which solves all 11 equations). What the textbook and the notation must do is to keep the counting simple

Here is what we expect for a random $m$ by $n$ matrix $A$:

$m<n$ Probably many solutions to the $m$ equations $Ax=b$

$m=n$ Probably one solution to the $n$ equations $Ax=b$

$m>n$ Probably no solution : too many equations with only $n$ unknowns in $x$

But this count is not necessarily what we get! Columns of $A$ can be combinations of previous columns: nothing new. An equation can be a combination of previous equations. The rank $r$ tells us the real size of our problem, from independent columns and rows. The beautiful formula is $A=CR=(m\times r)(r\times n)$: three matrices of rank $r$.

Notice: The columns of $A$ that go into $C$ must multiply the matrix $I$ inside $R$.

We end with the great associative law $(AB)C=A(BC)$. Suppose $C$ has 1 column:

The same is true for every column of $C$. Therefore $(AB)C=A(BC)$.

Notice that over and over—for $Ax$ and $AB$ and $CR$—we write about linear combinations of columns of $A$ or $C$.

Not about dot products with the rows!
