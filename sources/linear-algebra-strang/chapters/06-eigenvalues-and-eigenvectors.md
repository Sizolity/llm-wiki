<!-- 来源: linear-algebra-strang.pdf | PDF 页: 227-296 | 第 6 章 特征值与特征向量（印刷页 216–285） | engine: OXR API -->

<!-- page 227 -->

# Chapter 6

# Eigenvalues and Eigenvectors

6.1 Introduction to Eigenvalues: $Ax=\lambda x$

6.2 Diagonalizing a Matrix

6.3 Symmetric Positive Definite Matrices

6.4 Complex Numbers and Vectors and Matrices

6.5 Solving Linear Differential Equations

Eigenvalues and eigenvectors have new information about a square matrix—deeper than its rank or its column space. We look for eigenvectors $x$ that don’t change direction when they are multiplied by $A$. Then $Ax=\lambda x$ with eigenvalue $\lambda$. (You could call $\lambda$ the stretching factor.) Multiplying again gives $A^{2}x=\lambda^{2}x$. We can go onwards to $A^{100}x=\lambda^{100}x$. And we can combine two or more eigenvectors:

$$
A(\boldsymbol{x}_{1}+\boldsymbol{x}_{2})=\lambda_{1}\boldsymbol{x}_{1}+\lambda_{2}\boldsymbol{x}_{2}\qquad A^{2}(c_{1}\boldsymbol{x}_{1}+c_{2}\boldsymbol{x}_{2})=c_{1}\lambda_{1}^{2}\boldsymbol{x}_{1}+c_{2}\lambda_{2}^{2}\boldsymbol{x}_{2}
$$

When we separate the input into eigenvectors, each eigenvector just goes its own way.

The eigenvalues are the growth factors in $A^{n}x=\lambda^{n}x$. If all $|\lambda_{i}|<1$ then $A^{n}$ will eventually approach zero. If any $|\lambda_{i}|>1$ then $A^{n}$ eventually grows. If $\lambda=1$ then $A^{n}x$ never changes (a steady state). For the economy of a country or a company or a family, the size of $\lambda$ is a critical number.

Properties of a matrix are reflected in the properties of the $\lambda$'s and the $x$'s. A symmetric matrix $S$ has perpendicular eigenvectors—and all its eigenvalues are real numbers. The kings of linear algebra are symmetric matrices with positive eigenvalues. These “positive definite matrices” signal a minimum point for a function like the energy $f(x)=\frac{1}{2}x^{\mathrm{T}}Sx$. That is the $n$-dimensional form of the calculus test $d^{2}f/dx^{2}>0$ for a minimum of $f(x)$.

This chapter ends by solving linear differential equations $du/dt=Au$. The pieces of the solution are $u(t)=e^{\lambda t}x$ instead of $u_{n}=\lambda^{n}x$—exponentials instead of powers. The whole solution is $u(t)=e^{At}u(0)$. For linear differential equations with a constant matrix $A$, please use its eigenvectors.

Section 6.4 gives the rules for complex matrices—including the famous Fourier matrix.

<!-- page 228 -->

# 6.1 Introduction to Eigenvalues: $Ax=\lambda x$

1 If $\underline{Ax}=\lambda x$ then $x\neq0$ is an eigenvector of $A$ and the number $\lambda$ is the eigenvalue.
2 Then $\underline{A^{n}x}=\lambda^{n}x$ for every $n$ and $(A+cI)x=(\lambda+c)x$ and $A^{-1}x=x/\lambda$ if $\lambda\neq0$.
3 $(A-\lambda I)x=0\Rightarrow$ the determinant of $A-\lambda I$ is zero: this equation produces $n\lambda$'s.
4 Check $\lambda$'s by $(\lambda_{1})(\lambda_{2})\cdots(\lambda_{n})=\det A$ and $\lambda_{1}+\cdots+\lambda_{n}=$ diagonal sum $a_{11}+\cdots+a_{nn}$.
5 Projections have $\lambda=1$ and $0$. Rotations have $\lambda=e^{i\theta}$ and $e^{-i\theta}$: complex numbers!

This chapter enters a new part of linear algebra. The first part was about $Ax=b$: linear equations for a steady state. Now the second part is about change. Time enters the picture—continuous time in a differential equation $du/dt=Au$ or time steps $k=1,2,3,\ldots$ in $u_{k+1}=Au_{k}$. Those equations are NOT solved by elimination.

We want “eigenvectors” $x$ that don’t change direction when you multiply by $A$. The solution vector $u(t)$ or $u_{k}$ stays in the direction of that fixed vector $x$. Then we only look for the number (changing with time) that multiplies $x$: a one-dimensional problem.

A good model comes from the powers $A,A^{2},A^{3},\ldots$ of a matrix. Suppose you need the hundredth power $A^{100}$. Its columns are very close to the eigenvector $x=(.6,.4)$:

$$
A=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}\quad A_{2}=\begin{bmatrix}.70&.45\\.30&.55\end{bmatrix}\quad A_{3}=\begin{bmatrix}.650&.525\\.350&.475\end{bmatrix}
$$

$A^{100}\approx\begin{bmatrix}.6000&.6000\\.4000&.4000\end{bmatrix}$

$A^{100}$ was found by using the eigenvalues 1 and 1/2 of this $A$, not by multiplying 100 matrices. Eigenvalues and eigenvectors are a new way to see into the heart of a matrix.

To explain eigenvalues, we first explain eigenvectors. Almost all vectors will change direction, when they are multiplied by $A$. Certain exceptional vectors $x$ are in the same direction as $Ax$. Those are the “eigenvectors”. Multiply an eigenvector by $A$, and the vector $Ax$ is a number $\lambda$ times the original $x$.

The basic equation is $Ax=\lambda x$. The number $\lambda$ is an eigenvalue of $A$.

The eigenvalue $\lambda$ tells whether the special vector $x$ is stretched or shrunk or reversed—when it is multiplied by $A$. We may find $\lambda=2$ or $\frac{1}{2}$ or $-1$. The eigenvalue $\lambda$ could be zero! Then $Ax=0x$ means that this eigenvector $x$ is in the nullspace of $A$.

If $A$ is the identity matrix, every vector has $Ax=x$. All vectors are eigenvectors of $I$. All eigenvalues “lambda” are $\lambda=1$. This is unusual to say the least. Most 2 by 2 matrices have two eigenvector directions and two eigenvalues. We will show that $\det(A-\lambda I)=0$.

This section explains how to compute the $x$'s and $\lambda$'s. It can come early in the course. We only need the determinant $ad-bc$ of a 2 by 2 matrix. Example 1 uses $\det(A-\lambda I)=0$ to find the eigenvalues $\lambda=1$ and $\lambda=\frac{1}{2}$ for the matrix $A$ that appears above.

<!-- page 229 -->

Example 1 The key numbers in $\det(A-\lambda I)$ are $.8+.7=1.5=\frac{3}{2}$ on the diagonal of $A$ and $(.8)(.7)-(.3)(.2)=.5=$ determinant of $A=\frac{1}{2}$:

$$
A=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}\quad\det\begin{bmatrix}.8-\lambda&.3\\.2&.7-\lambda\end{bmatrix}=\lambda^{2}-\frac{3}{2}\lambda+\frac{1}{2}=(\lambda-1)\left(\lambda-\frac{1}{2}\right).
$$

I factored the quadratic into $\lambda-1$ times $\lambda-\frac{1}{2}$, to see the two eigenvalues $\lambda=1$ and $\frac{1}{2}$. This tells us that $A-I$ and $A-\frac{1}{2}I$ (with zero determinant) are not invertible. The eigenvectors $x_{1}$ and $x_{2}$ are in the nullspaces of $A-I$ and $A-\frac{1}{2}I$.

$(A-I)\boldsymbol{x}_{1}=0$ is $A\boldsymbol{x}_{1}=\boldsymbol{x}_{1}$. That first eigenvector is $\boldsymbol{x}_{1}=(.6,.4)$.

$(A-\frac{1}{2}I)\boldsymbol{x}_{2}=0$ is $A\boldsymbol{x}_{2}=\frac{1}{2}\boldsymbol{x}_{2}$. That second eigenvector is $\boldsymbol{x}_{2}=(1,-1)$:

$$
\boldsymbol{x}_{1}=\begin{bmatrix}.6\\.4\end{bmatrix}\quad\text{and}\quad A\boldsymbol{x}_{1}=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}\begin{bmatrix}.6\\.4\end{bmatrix}=\begin{bmatrix}.6\\.4\end{bmatrix}\quad(A\boldsymbol{x}_{1}=\boldsymbol{x}_{1}\text{ means that }\boldsymbol{\lambda}_{1}=1)
$$

$$
\boldsymbol{x}_{2}=\begin{bmatrix}\mathbf{1}\\-\mathbf{1}\end{bmatrix}\quad\text{and}\quad A\boldsymbol{x}_{2}=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}\begin{bmatrix}1\\-1\end{bmatrix}=\begin{bmatrix}.5\\-.5\end{bmatrix}\quad(\text{this is }\frac{1}{2}\boldsymbol{x}_{2}\text{ so }\boldsymbol{\lambda}_{2}=\frac{1}{2}).
$$

From $Ax_{1}=x_{1}$ we get $A^{2}x_{1}=Ax_{1}=x_{1}$. Every power of $A$ will have $A^{n}x_{1}=x_{1}$. Multiplying $x_{2}$ by $A$ gave $\frac{1}{2}x_{2}$, and if we multiply again we get $A^{2}x_{2}=(\frac{1}{2})^{2}$ times $x_{2}$.

The eigenvectors of $A$ remain eigenvectors of $A^{2}$. The eigenvalues $\lambda$ are squared.

This pattern succeeds because the eigenvectors $x_{1},x_{2}$ stay in their own directions. The eigenvalues of $A^{100}$ are $1^{100}=1$ and $(\frac{1}{2})^{100}=$ very small number.

An eigenvector $x$ of $A$ is also an eigenvector of every $A^{n}$. Then $A^{n}x=\lambda^{n}x$.

Other vectors do change direction. But all other vectors are combinations of the two eigenvectors $x_{1}$ and $x_{2}$. The first column (.8, .2) of A is the combination (.6, .4) + (.2, -.2).

$$
\begin{bmatrix}.8\\.2\end{bmatrix}=\begin{bmatrix}.6\\.4\end{bmatrix}+\begin{bmatrix}.2\\-.2\end{bmatrix}=x_{1}+.2x_{2}\tag{1}
$$

![](../images/797ef3aa88a51f2f7bc368d5.png)

*Figure 6.1: The first columns of $A$, $A^{2}$, $A^{3}$ are $\begin{bmatrix}.\mathbf{8}\\.2\end{bmatrix},\begin{bmatrix}.\mathbf{7}\\.3\end{bmatrix},\begin{bmatrix}.\mathbf{65}\\.35\end{bmatrix}$ approaching $\begin{bmatrix}.\mathbf{6}\\.4\end{bmatrix}$.*

<!-- page 230 -->

Multiply each $x_{i}$ by $\lambda_{i}$ for column 1 of $A^{2}$ $A\begin{bmatrix}.8\\.2\end{bmatrix}$ is $x_{1}+\frac{1}{2}(.2)x_{2}=\begin{bmatrix}.6\\.4\end{bmatrix}+\begin{bmatrix}.1\\-.1\end{bmatrix}=\begin{bmatrix}.7\\.3\end{bmatrix}$ (2)

Each eigenvector is multiplied by its eigenvalue, when we multiply by $A$. At every step $x_{1}$ is unchanged, because $\lambda_{1}=1$. But $x_{2}$ is multiplied 99 times by $\lambda_{2}=\frac{1}{2}$:

$$
\textbf{Column 1 of A}^{100}\quad A^{99}\begin{bmatrix}.8\\.2\end{bmatrix}\quad\text{is really}\quad\boldsymbol{x}_{1}+(\cdot2)\left(\frac{1}{2}\right)^{99}\boldsymbol{x}_{2}=\begin{bmatrix}.6\\.4\end{bmatrix}+\begin{bmatrix}\text{very}\\\text{small}\\\text{vector}\end{bmatrix}.\quad(3)
$$

This is the first column of $A^{100}$. The number we originally wrote as .6000 was not exact. We left out (.2) times $(\frac{1}{2})^{99}$ which wouldn't show up for 30 decimal places.

The eigenvector $x_{1}$ is a “steady state” that doesn’t change (because it has $\lambda_{1}=1$). The eigenvector $x_{2}$ is a “decaying mode” that virtually disappears (because $\lambda_{2}=.5$). The higher the power of $A$, the more closely its columns approach the steady state.

This particular $A$ is called a Markov matrix. Its largest eigenvalue is $\lambda=1$. Its eigenvector $\boldsymbol{x}_{1}=(.6,.4)$ is the steady state—which all columns of $A^{k}$ will approach. See Appendix 8. A giant Markov matrix is the key to Google’s superfast web search.

For projection matrices $P$, the column space projects to itself $(Px=x)$. The nullspace of $P$ projects to zero $(Px=0x)$. The eigenvalues of $P$ are $\lambda=1$ and $\lambda=0$.

Example 2

The projection matrix $P=\begin{bmatrix}.5&.5\\.5&.5\end{bmatrix}$ has eigenvalues $\lambda=1$ and $\lambda=0$.

Its eigenvectors are $\boldsymbol{x}_{1}=(1,1)$ and $\boldsymbol{x}_{2}=(1,-1)$. Then $P\boldsymbol{x}_{1}=\boldsymbol{x}_{1}$ (steady state) and $P\boldsymbol{x}_{2}=\boldsymbol{0}$ (nullspace). This example is a Markov matrix and a singular matrix (with $\lambda=0$). Most important, $P$ is a symmetric matrix. That makes its eigenvectors orthogonal.

1. Markov matrix : Each column of $P$ adds to 1. Then $\lambda=1$ is an eigenvalue.

2. $P$ is a singular matrix. $\lambda=0$ is an eigenvalue.

3. $P=P^{\mathrm{T}}$ is a symmetric matrix. Perpendicular eigenvectors $\left[\begin{array}{c}1\\1\end{array}\right]$ and $\left[\begin{array}{c}1\\-1\end{array}\right]$.

The only eigenvalues of a projection matrix are 0 and 1. The eigenvectors for $\lambda=0$ (which means $P\boldsymbol{x}=0\boldsymbol{x}$) fill up the nullspace. The eigenvectors for $\lambda=1$ (which means $P\boldsymbol{x}=\boldsymbol{x}$) fill up the column space. The nullspace is projected to zero. The column space projects onto itself. The projection keeps the column space and destroys the nullspace:

Project each part $v=\begin{bmatrix}1\\-1\end{bmatrix}+\begin{bmatrix}2\\2\end{bmatrix}=\begin{bmatrix}3\\1\end{bmatrix}$ projects onto $Pv=\begin{bmatrix}0\\0\end{bmatrix}+\begin{bmatrix}2\\2\end{bmatrix}$

Projections have $\lambda=0$ and 1. Permutations have all $|\lambda|=1$. The next matrix $E$ is a reflection and at the same time a permutation. $E$ also has special eigenvalues.

<!-- page 231 -->

# Example 3

The exchange matrix $E=\begin{bmatrix}0&1\\1&0\end{bmatrix}$ has eigenvalues 1 and -1.

The eigenvector $(1,1)$ is unchanged by $E$. The second eigenvector is $(1,-1)$—its signs are reversed by $E$. A matrix with no negative entries can still have a negative eigenvalue! The eigenvectors for $E$ are the same as for $P$, because $E=2P-I$:

$$
E=2P-I\qquad\begin{bmatrix}0&1\\1&0\end{bmatrix}=2\begin{bmatrix}.5&.5\\.5&.5\end{bmatrix}-\begin{bmatrix}1&0\\0&1\end{bmatrix}.\tag{4}
$$

When a matrix is shifted by $I$, each $\lambda$ is shifted by $1$. No change in the eigenvectors.

![](../images/1655e96d4e36cc6fd1e59a88.png)

*Figure 6.2: Projections $P$ have eigenvalues 1 and 0. Exchanges $E$ have $\lambda=1$ and $-1$. A typical $x$ changes direction, but an eigenvector $Ax=\lambda x$ stays on the line through $x$.*

# The Equation for the Eigenvalues: $\det(A-\lambda I)=0$

For projection matrices we found $\lambda$'s and $x$'s by geometry: $Px=x$ and $Px=0$. For other matrices we use determinants and linear algebra. This is the key calculation—almost every application starts by solving $\det(A-\lambda I)=0$ and $Ax=\lambda x$.

First move $\lambda x$ to the left side. Write the equation $Ax=\lambda x$ as $(A-\lambda I)x=0$. The matrix $A-\lambda I$ times the eigenvector $x$ is the zero vector. The eigenvectors make up the nullspace of $A-\lambda I$. When we know an eigenvalue $\lambda$, we find an eigenvector by solving $(A-\lambda I)x=0$.

Eigenvalues first. If $(A-\lambda I)x=0$ has a nonzero solution, $A-\lambda I$ is not invertible. The determinant of $A-\lambda I$ must be zero. This is how to recognize an eigenvalue $\lambda$:

Eigenvalues The number $\lambda$ is an eigenvalue of $A$ if and only if $A-\lambda I$ is singular.

Equation for the $n$ eigenvalues of $A$

$$
\det(A-\lambda I)=0.
$$

This “characteristic polynomial” $\det(A-\lambda I)$ involves only $\lambda$, not $x$. Since $\lambda$ appears all along the main diagonal of $A-\lambda I$, the determinant in (5) includes $(-\lambda)^{n}$. Then equation (5) has $n$ solutions $\lambda_{1}$ to $\lambda_{n}$ and $A$ has $n$ eigenvalues.

<!-- page 232 -->

An $n$ by $n$ matrix has $n$ eigenvalues (repeated $\lambda$'s are possible!) Each $\lambda$ leads to $x$ :
For each eigenvalue $\lambda$ solve $(A-\lambda I)x=0$ or $Ax=\lambda x$ to find an eigenvector $x$.

Example 4 $A=\begin{bmatrix}1&2\\2&4\end{bmatrix}$ is already singular (zero determinant). Find its $\lambda$'s and $x$'s.

When $A$ is singular, $\lambda=0$ is one of the eigenvalues. The equation $Ax=0x$ has solutions. They are the eigenvectors for $\lambda=0$. But $\det(A-\lambda I)=0$ is the way to find all $\lambda$'s and $x$'s. Always subtract $\lambda I$ from $A$:

Subtract $\lambda$ along the diagonal to find $A-\lambda I=\begin{bmatrix}1-\lambda&2\\2&4-\lambda\end{bmatrix}.$ (6)

Take the determinant “$ad-bc$” of this 2 by 2 matrix. From $1-\lambda$ times $4-\lambda$, the “$ad$” part is $\lambda^{2}-5\lambda+4$. The “$bc$” part, not containing $\lambda$, is 2 times 2.

$$
\det\begin{bmatrix}1-\lambda&2\\2&4-\lambda\end{bmatrix}=(1-\lambda)(4-\lambda)-(2)(2)=\lambda^{2}-5\lambda.\tag{7}
$$

Set this determinant $\lambda^{2}-5\lambda$ to zero. One solution is $\lambda=0$ (as expected, since $A$ is singular). Factoring into $\lambda$ times $\lambda-5$, the other root is $\lambda=5$:

$$
\det(A-\lambda I)=\lambda^{2}-5\lambda=0\quad\text{yields the eigenvalues}\quad\lambda_{1}=0\quad\text{and}\quad\lambda_{2}=5.
$$

Now find the eigenvectors. Solve $(A-\lambda I)\boldsymbol{x}=0$ separately for $\lambda_{1}=0$ and $\lambda_{2}=5$:

$$
(A-0I)\boldsymbol{x}=\begin{bmatrix}1&2\\2&4\end{bmatrix}\begin{bmatrix}y\\z\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\text{ yields an eigenvector }\boxed{\begin{bmatrix}y\\z\end{bmatrix}=\begin{bmatrix}2\\-1\end{bmatrix}}\text{ for }\boldsymbol{\lambda}_{1}=0\\ (A-5I)\boldsymbol{x}=\begin{bmatrix}-4&2\\2&-1\end{bmatrix}\begin{bmatrix}y\\z\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\text{ yields an eigenvector }\boxed{\begin{bmatrix}y\\z\end{bmatrix}=\begin{bmatrix}1\\2\end{bmatrix}}\text{ for }\boldsymbol{\lambda}_{2}=5
$$

The matrices $A-0I$ and $A-5I$ are singular (because $0$ and $5$ are eigenvalues). The eigenvectors $(2,-1)$ and $(1,2)$ are in the nullspaces: $(A-\lambda I)\boldsymbol{x}=\boldsymbol{0}$ is $A\boldsymbol{x}=\lambda\boldsymbol{x}$.

We need to emphasize: There is nothing exceptional about $\lambda=0$. Like every other number, zero might be an eigenvalue and it might not. If $A$ is singular, the eigenvectors for $\lambda=0$ fill the nullspace: $Ax=0x=0$. If $A$ is invertible, zero is not an eigenvalue.

In the example, the shifted matrix $A-5I$ is singular and 5 is the other eigenvalue.

Summary To solve the eigenvalue problem for an $n$ by $n$ matrix, follow these steps :

1. Compute the determinant of $A-\lambda I$. With $\lambda$ subtracted along the diagonal, this determinant starts with $\lambda^{n}$ or $-\lambda^{n}$. It is a polynomial in $\lambda$ of degree $n$.

2. Find the roots of this polynomial, by solving $\det(A-\lambda I)=0$. The $n$ roots are the $n$ eigenvalues of $A$. They make $A-\lambda I$ singular.

3. For each eigenvalue $\lambda$, solve $(A-\lambda I)x=0$ to find an eigenvector $x$.

<!-- page 233 -->

A note on the eigenvectors of 2 by 2 matrices. When $A-\lambda I$ is singular, both rows are multiples of a vector $(a,b)$. The eigenvector is any multiple of $(b,-a)$. The example had

$\lambda=0:$ rows of $A-0I$ in the direction $(1,2)$; eigenvector in the direction $(2,-1)$

$\lambda=5:$ rows of $A-5I$ in the direction $(-4,2)$; eigenvector in the direction $(2,4)$.

Previously we wrote that last eigenvector as (1,2). Both (1,2) and (2,4) are correct. There is a whole line of eigenvectors—any nonzero multiple of x is as good as x. MATLAB’s `eig(A)` divides by the length, to make each eigenvector x into a unit vector.

We must add a warning. Some 2 by 2 matrices have only one line of eigenvectors. This can only happen when two eigenvalues are equal. (On the other hand $A=I$ has equal eigenvalues and plenty of eigenvectors.) Without a full set of eigenvectors, we don’t have a basis. We can’t write every $v$ as a combination of eigenvectors. In the language of the next section, we can’t diagonalize a matrix without $n$ independent eigenvectors.

# Determinant and Trace

Bad news first: If you add a row of $A$ to another row, or exchange rows, the eigenvalues usually change. Elimination does not preserve the $\lambda$'s. The triangular $U$ has its eigenvalues sitting along the diagonal—they are the pivots. But they are not the eigenvalues of $A$! Eigenvalues are changed when row 1 is added to row 2:

$$
U=\begin{bmatrix}1&3\\0&0\end{bmatrix}\quad\text{has }\lambda=0\text{ and }\lambda=1;\quad A=\begin{bmatrix}1&3\\2&6\end{bmatrix}\quad\text{has }\lambda=0\text{ and }\lambda=7.
$$

Good news second: The product $\lambda_{1}$ times $\lambda_{2}$ and the sum $\lambda_{1}+\lambda_{2}$ can be found quickly from the matrix. For this $A$, the product is 0 times 7. That agrees with the determinant of $A$ (which is 0). The sum of eigenvalues is $0+7$. That agrees with the sum down the main diagonal (the trace is $1+6$). These quick checks always work.

The product $(\lambda_{1})\cdots(\lambda_{n})$ of the n eigenvalues equals the determinant of A $\lambda_{1}+\lambda_{2}+\cdots+\lambda_{n}$ equals the sum of the n diagonal entries = (trace of A)

Those checks are very useful. They are proved in Problems 16–17 and again in the next section. They don’t remove the pain of computing $\lambda$’s. But when the computation is wrong, they generally tell us so. To compute the correct $\lambda$’s, go back to $\det(A-\lambda I)=0$.

The trace and determinant do tell everything when the matrix is 2 by 2. We never want to get those wrong! Here trace = 3 and det = 2, so they all have $\lambda=1$ and 2:

$$
A=\begin{bmatrix}1&9\\0&2\end{bmatrix}\text{ or }\begin{bmatrix}3&1\\-2&0\end{bmatrix}\text{ or }\begin{bmatrix}7&-3\\10&-4\end{bmatrix}.\tag{8}
$$

That first $A$ is one of the best matrices for finding eigenvalues: because it is triangular.

Why do the eigenvalues 1 and 2 of that triangular matrix lie along its diagonal ?

<!-- page 234 -->

# Imaginary Eigenvalues

One more bit of news (not too terrible). The eigenvalues might not be real numbers.

Example 5 The $90^{\circ}$ rotation $Q=\begin{bmatrix}0&-1\\1&0\end{bmatrix}$ has no real eigenvectors. Its eigenvalues are $\lambda_{1}=i$ and $\lambda_{2}=-i$. Then $\lambda_{1}+\lambda_{2}=\text{trace}=0$ and $\lambda_{1}\lambda_{2}=\text{determinant}=1$.

After a rotation, no real vector $Qx$ stays in the same direction as $x$ ($x=0$ is useless). There cannot be an eigenvector, unless we go to imaginary numbers. Which we do.

To see how $i=\sqrt{-1}$ can help, look at $Q^{2}$ which is $-I$. If $Q$ is rotation through $90^{\circ}$, then $Q^{2}$ is rotation through $180^{\circ}$. Its eigenvalues are $-1$ and $-1$. (Certainly $-Ix=-1x$.) Squaring $Q$ will square each $\lambda$, so we must have $\lambda^{2}=-1$. The eigenvalues of the $90^{\circ}$ rotation matrix $Q$ are $+i$ and $-i$, because $i^{2}=-1$.

Those $\lambda$'s come as usual from $\det(Q-\lambda I)=0$. This equation gives $\lambda^{2}+1=0$. Its roots are $i$ and $-i$. We meet the imaginary numbers $i$ and $-i$ also in the eigenvectors:

Complex

eigenvectors

$$
\begin{bmatrix}0&-1\\1&0\end{bmatrix}\begin{bmatrix}\mathbf{1}\\\mathbf{i}\end{bmatrix}=-\mathbf{i}\begin{bmatrix}\mathbf{1}\\\mathbf{i}\end{bmatrix}
$$

$$
\begin{bmatrix}0&-1\\1&0\end{bmatrix}\begin{bmatrix}i\\\mathbf{1}\end{bmatrix}=i\begin{bmatrix}i\\\mathbf{1}\end{bmatrix}.
$$

Somehow these complex vectors $\boldsymbol{x}_{1}=(1,i)$ and $\boldsymbol{x}_{2}=(i,1)$ keep their direction as they are rotated in complex space. Don't ask me how. This example makes the important point that real matrices can easily have complex eigenvalues and eigenvectors. The particular eigenvalues $i$ and $-i$ also illustrate two properties of the special matrix $Q$.

1. $Q$ is an orthogonal matrix so the absolute value of each $\lambda$ is $|\lambda|=1$.

2. $Q$ is a skew-symmetric matrix so each $\lambda$ is pure imaginary.

A symmetric matrix ($S^{T}=S$) can be compared to a real number. A skew-symmetric matrix ($A^{T}=-A$) can be compared to an imaginary number. An orthogonal matrix ($Q^{T}Q=I$) corresponds to a complex number with $|\lambda|=1$. For the eigenvalues of $S$ and $A$ and $Q$, those are more than analogies—they are facts to be proved.

The eigenvectors for all these special matrices are perpendicular. Somehow $(i,1)$ and $(1,i)$ are perpendicular (Section 6.4 will explain the dot product of complex vectors).

# Eigenvalues of $AB$ and $A+B$

The first guess about the eigenvalues of $AB$ is not true. An eigenvalue $\lambda$ of $A$ times an eigenvalue $\beta$ of $B$ usually does not give an eigenvalue of $AB$:

False proof

$$
AB\boldsymbol{x}=A\beta\boldsymbol{x}=\beta A\boldsymbol{x}=\beta\lambda\boldsymbol{x}.\tag{9}
$$

It seems that $\beta$ times $\lambda$ is an eigenvalue. When $x$ is an eigenvector for $A$ and $B$, this proof is correct. The mistake is to expect that $A$ and $B$ automatically share the same eigenvector $x$. Usually they don't. Eigenvectors of $A$ are generally not eigenvectors of $B$.

<!-- page 235 -->

A and B could have all zero eigenvalues while 1 is an eigenvalue of AB and $A+B$:

$A=\begin{bmatrix}0&1\\0&0\end{bmatrix}$ and $B=\begin{bmatrix}0&0\\1&0\end{bmatrix}$; then $AB=\begin{bmatrix}1&0\\0&0\end{bmatrix}$ and $A+B=\begin{bmatrix}0&1\\1&0\end{bmatrix}$.

For the same reason, the eigenvalues of $A+B$ are generally not $\lambda+\beta$. Here $A+B$ has eigenvalues 1 and -1 while $\lambda$ and $\beta$ are zero. (At least the trace of $A+B$ is zero.)

The false proof suggests what is true. Suppose $x$ really is an eigenvector for both $A$ and $B$. Then we do have $ABx=\lambda\beta x$ and $BAx=\lambda\beta x$. When all $n$ eigenvectors are shared by $A$ and $B$, we can multiply eigenvalues and we find $AB=BA$. That test is important in quantum mechanics—time out to mention this application of linear algebra:

A and B share the same n independent eigenvectors if and only if $AB=BA$.

Heisenberg’s uncertainty principle In quantum mechanics, the position matrix $P$ and the momentum matrix $Q$ do not commute. In fact $QP-PQ=I$ (these are infinite matrices). To have $Px=0$ at the same time as $Qx=0$ would require $x=Ix=0$. If we knew the position exactly, we could not also know the momentum exactly. Problem 36 derives Heisenberg’s uncertainty principle $\|Px\|\|Qx\|\geq\frac{1}{2}\|x\|^{2}$.

# ■ REVIEW OF THE KEY IDEAS

1. $A\boldsymbol{x}=\lambda\boldsymbol{x}$ says that eigenvectors $\boldsymbol{x}$ keep the same direction when multiplied by $A$.

2. $A\boldsymbol{x}=\lambda\boldsymbol{x}$ also says that $\det(A-\lambda I)=0$. This equation determines $n$ eigenvalues.

3. The sum of the $\lambda$'s equals the sum down the main diagonal of $A$ (the trace). The product of the $\lambda$'s equals the determinant of $A$.

4. Projections $P$, exchanges $E$, $90^{\circ}$ rotations $Q$ have eigenvalues $1,0,-1,i,-i$. Singular matrices have $\lambda=0$. Triangular matrices have $\lambda$'s on their diagonal.

5. Special properties of a matrix lead to special eigenvalues and eigenvectors. That is a major theme of Chapter 6.

# WORKED EXAMPLES

6.1 A Find the eigenvalues and eigenvectors of $A$ and $A^{2}$ and $A^{-1}$ and $A+4I$:

$$
A=\begin{bmatrix}2&-1\\-1&2\end{bmatrix}\text{ and }A^{2}=\begin{bmatrix}5&-4\\-4&5\end{bmatrix}.
$$

Check the trace $\lambda_{1}+\lambda_{2}=4$ and the determinant $\lambda_{1}$ times $\lambda_{2}=3$.

<!-- page 236 -->

6.1. Introduction to Eigenvalues : $Ax=\lambda x$

Solution The eigenvalues of $A$ come from $\det(A-\lambda I)=0$:

$$
A=\begin{bmatrix}2&-1\\-1&2\end{bmatrix}\quad\det(A-\lambda I)=\begin{vmatrix}2-\lambda&-1\\-\1&2-\lambda\end{vmatrix}=\lambda^{2}-4\lambda+3=0.
$$

This factors into $(\lambda-1)(\lambda-3)=0$ so the eigenvalues of $A$ are $\lambda_{1}=1$ and $\lambda_{2}=3$. For the trace, the sum $2+2$ agrees with $1+3$. The determinant $3$ agrees with the product $\lambda_{1}\lambda_{2}$.

The eigenvectors come separately by solving $(A-\lambda I)\boldsymbol{x}=\boldsymbol{0}$ which is $A\boldsymbol{x}=\lambda\boldsymbol{x}$:

$$
\lambda=1:\quad(A-I)x=\begin{bmatrix}1&-1\\-1&1\end{bmatrix}\begin{bmatrix}x\\y\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\text{ gives the eigenvector }x_{1}=\begin{bmatrix}1\\1\end{bmatrix}
$$

$$
\boldsymbol{\lambda}=\mathbf{3}:(A-3I)\boldsymbol{x}=\begin{bmatrix}-1&-1\\-1&-1\end{bmatrix}\begin{bmatrix}x\\y\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\mathrm{gives\the\eigenvector}\boldsymbol{x}_{2}=\begin{bmatrix}1\\-1\end{bmatrix}
$$

$A^{2}$ and $A^{-1}$ and $A+4I$ keep the same eigenvectors as $A$ itself. Their eigenvalues are $\lambda^{2}$ and $\lambda^{-1}$ and $\lambda+4$:

$$
A^{2}\text{ has eigenvalues }1^{2}=1\text{ and }3^{2}=9\quad A^{-1}\text{ has }\frac{1}{1}\text{ and }\frac{1}{3}\quad A+4I\text{ has }\begin{array}{l}1+4=5\\3+4=7\end{array}
$$

Notes for later sections: $A$ has orthogonal eigenvectors (Section 6.3 on symmetric matrices). $A$ can be diagonalized since $\lambda_{1}\neq\lambda_{2}$ (Section 6.2). $A$ is similar to every 2 by 2 matrix with eigenvalues 1 and 3 (Section 6.2). $A$ is a positive definite matrix (Section 6.3) since $A=A^{T}$ and the $\lambda$'s are positive.

# 6.1 B How can you estimate the eigenvalues of any $A$? Gershgorin gave this answer.

Every eigenvalue of $A$ must be “near” at least one of the entries $a_{ii}$ on the main diagonal. For $\lambda$ to be “near $a_{ii}$” means that $|a_{ii}-\lambda|$ is no more than the sum $R_{i}$ of all other $|a_{ij}|$ in that row $i$ of the matrix. Then $R_{i}$ is the radius of a circle centered at $a_{ii}$.

Every $\lambda$ is in the circle around one or more diagonal entries $a_{ii}$: $|a_{ii}-\lambda|\leq R_{i}$.

Here is the reasoning. When $\lambda$ is an eigenvalue, $A-\lambda I$ is not invertible. Then $A-\lambda I$ cannot be diagonally dominant (see Section 2.5). So at least one diagonal entry $a_{ii}-\lambda$ is not larger than the sum $R_{i}$ of all other entries $|a_{ij}|$ (we take absolute values!) in row $i$.

Example Every eigenvalue $\lambda$ of this $A$ falls into one or both of the Gershgorin circles: The centers are $a$ and $d$. The radii of the circles are $R_{1}=|b|$ and $R_{2}=|c|$.

$$
A=\begin{bmatrix}a&b\\c&d\end{bmatrix}\quad\begin{array}{l l}\text{First circle:}&|\lambda-a|\leq|b|\\\text{Second circle:}&|\lambda-d|\leq|c|\end{array}
$$

Those are circles in the complex plane, since $\lambda$ could certainly be a complex number.

<!-- page 237 -->

6.1 C Find the eigenvalues and eigenvectors of this symmetric 3 by 3 matrix S:

Symmetric matrix

Singular matrix

Trace $1+2+1=4$

$$
S=\left[\begin{array}{rrr}1&-1&0\\-1&2&-1\\0&-1&1\end{array}\right]
$$

Solution Since all rows of $S$ add to zero, the vector $\boldsymbol{x}=(1,1,1)$ gives $S\boldsymbol{x}=\boldsymbol{0}$. This is an eigenvector for $\lambda=0$. To find $\lambda_{2}$ and $\lambda_{3}$, compute the 3 by 3 determinant:

$$
$\det(S-\lambda I)=\begin{vmatrix}1-\lambda&-1&0\\-1&2-\lambda&-1\\0&-1&1-\lambda\end{vmatrix}=\left(1-\lambda\right)\left(2-\lambda\right)\left(1-\lambda\right)-2\left(1-\lambda\right)=\left(1-\lambda\right)\left[\left(2-\lambda\right)(1-\lambda)-2\right]$
(1) (2) (3)
$$

Those three factors give $\lambda=0,1,3$ as the solutions to $\det(S-\lambda I)=0$. Each eigenvalue corresponds to an eigenvector (or a line of eigenvectors):

$$
\boldsymbol{x}_{1}=\begin{bmatrix}1\\1\\1\end{bmatrix}\quad S\boldsymbol{x}_{1}=\boldsymbol{0}\boldsymbol{x}_{1}\quad\boldsymbol{x}_{2}=\begin{bmatrix}1\\0\\-1\end{bmatrix}\quad S\boldsymbol{x}_{2}=\boldsymbol{1}\boldsymbol{x}_{2}\quad\boldsymbol{x}_{3}=\begin{bmatrix}1\\-2\\1\end{bmatrix}\quad S\boldsymbol{x}_{3}=\boldsymbol{3}\boldsymbol{x}_{3}.
$$

I notice again that eigenvectors are perpendicular when $S$ is symmetric. We were lucky to find $\lambda=0,1,3$. For a larger matrix I would use $\text{eig}(A)$, and never touch determinants.
The full command $[\boldsymbol{X},\boldsymbol{E}]=\text{eig}(A)$ will produce unit eigenvectors in the columns of $X$.

# Problem Set 6.1

1 The example at the start of the chapter has powers of this matrix $A$:

$$
A=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}\quad\text{and}\quad A^{2}=\begin{bmatrix}.70&.45\\.30&.55\end{bmatrix}\quad\text{and}\quad A^{\infty}=\begin{bmatrix}.6&.6\\.4&.4\end{bmatrix}.
$$

Find the eigenvalues of these matrices. All powers have the same eigenvectors. Show from A how a row exchange can produce different eigenvalues.

2 Find the eigenvalues and eigenvectors of these two matrices:

$$
A=\begin{bmatrix}1&4\\2&3\end{bmatrix}\quad\text{and}\quad A+I=\begin{bmatrix}2&4\\2&4\end{bmatrix}.
$$

$A+I$ has the _____ eigenvectors as $A$. Its eigenvalues are _____ by 1.

3 Compute the eigenvalues and eigenvectors of $A$ and $A^{-1}$. Check the trace!

$$
A=\begin{bmatrix}0&2\\1&1\end{bmatrix}\quad\text{and}\quad A^{-1}=\begin{bmatrix}-1/2&1\\1/2&0\end{bmatrix}.
$$

$A^{-1}$ has the _____ eigenvectors as A. When A has eigenvalues $\lambda_{1}$ and $\lambda_{2}$, its inverse has eigenvalues _____ .

<!-- page 238 -->

6.1. Introduction to Eigenvalues : $Ax=\lambda x$

4 Compute the eigenvalues and eigenvectors of $A$ and $A^{2}$:

$$
A=\begin{bmatrix}-1&3\\2&0\end{bmatrix}\quad\text{and}\quad A^{2}=\begin{bmatrix}7&-3\\-2&6\end{bmatrix}.
$$

$A^{2}$ has the same _____ as $A$. When $A$ has eigenvalues $\lambda_{1}$ and $\lambda_{2}$, $A^{2}$ has eigenvalues _____ . In this example, how do you see that $\lambda_{1}^{2}+\lambda_{2}^{2}=13$?

5 Find the eigenvalues of $A$ and $B$ (easy for triangular matrices) and $A+B$:

$$
A=\begin{bmatrix}3&0\\1&1\end{bmatrix}\text{ and }B=\begin{bmatrix}1&1\\0&3\end{bmatrix}\text{ and }A+B=\begin{bmatrix}4&1\\1&4\end{bmatrix}.
$$

Eigenvalues of $A+B$ (are equal to)(are not equal to) eigenvalues of $A$ plus eigenvalues of $B$.

6 Find the eigenvalues of $A$ and $B$ and $AB$ and $BA$:

$$
A=\begin{bmatrix}1&0\\1&1\end{bmatrix}\text{ and }B=\begin{bmatrix}1&2\\0&1\end{bmatrix}\text{ and }AB=\begin{bmatrix}1&2\\1&3\end{bmatrix}\text{ and }BA=\begin{bmatrix}3&2\\1&1\end{bmatrix}.
$$

(a) Are the eigenvalues of $AB$ equal to eigenvalues of $A$ times eigenvalues of $B$?
(b) Are the eigenvalues of $AB$ equal to the eigenvalues of $BA$?

7 Elimination produces $A=LU$. The eigenvalues of $U$ are on its diagonal; they are the _____. The eigenvalues of $L$ are on its diagonal; they are all _____. The eigenvalues of $A$ are not the same as _____.

(b) If you know that $\lambda$ is an eigenvalue, the way to find $x$ is to _____.

9 What do you do to the equation $A\boldsymbol{x}=\lambda\boldsymbol{x}$, in order to prove (a), (b), and (c)?

(a) $\lambda^{2}$ is an eigenvalue of $A^{2}$, as in Problem 4.
(b) $\lambda^{-1}$ is an eigenvalue of $A^{-1}$, as in Problem 3.
(c) $\lambda+1$ is an eigenvalue of $A+I$, as in Problem 2.
(

10 Find the eigenvalues and eigenvectors for both of these Markov matrices $A$ and $A^{\infty}$. Explain from those answers why $A^{100}$ is close to $A^{\infty}$:

$$
A=\begin{bmatrix}.6&.2\\.4&.8\end{bmatrix}\quad\text{and}\quad A^{\infty}=\begin{bmatrix}1/3&1/3\\2/3&2/3\end{bmatrix}=\text{limit of }A^{n}
$$

11 Here is a strange fact about 2 by 2 matrices with eigenvalues $\lambda_{1}\neq\lambda_{2}$: The columns of $A-\lambda_{1}I$ are multiples of the eigenvector $x_{2}$. Any idea why this should be?

<!-- page 239 -->

12 Find three eigenvectors for this matrix $P$ (projection matrices have $\lambda=1$ and 0):

Projection matrix

$$
P=\left[\begin{array}{l l l}.2&.4&0\\.4&.8&0\\0&0&1\end{array}\right].
$$

If two eigenvectors share the same $\lambda$, so do all their linear combinations. Find an eigenvector of $P$ with no zero components.

13 From the unit vector $u=\left(\frac{1}{6},\frac{1}{6},\frac{3}{6},\frac{5}{6}\right)$ construct the rank one projection matrix $P=uu^{\mathrm{T}}$. This matrix has $P^{2}=P$ because $u^{\mathrm{T}}u=1$.

(a) $P\boldsymbol{u}=\boldsymbol{u}$ comes from $(\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}})\boldsymbol{u}=\boldsymbol{u}$(____). Then $\lambda=1$.

(b) If $\boldsymbol{v}$ is perpendicular to $\boldsymbol{u}$ show that $P\boldsymbol{v}=\boldsymbol{0}$. Then $\lambda=0$.

(c) Find three independent eigenvectors of $P$ all with eigenvalue $\lambda=0$.

14 Solve $\det(Q-\lambda I)=0$ by the quadratic formula to reach $\lambda=\cos\theta\pm i\sin\theta$:

$$
Q=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\quad\text{rotates the }xy\text{ plane by the angle }\theta.\text{ No real }\lambda\text{'s.}
$$

Find the eigenvectors of $Q$ by solving $(Q-\lambda I)\boldsymbol{x}=0$. Use $i^{2}=-1$.

15 Every permutation matrix leaves $x=(1,1,\ldots,1)$ unchanged. Then $\lambda=1$. Find two more $\lambda$'s (possibly complex) for these permutations, from $\det(P-\lambda I)=0$:

$$
P=\begin{bmatrix}0&1&0\\0&0&1\\1&0&0\end{bmatrix}\quad\text{and}\quad P=\begin{bmatrix}0&0&1\\0&1&0\\1&0&0\end{bmatrix}.\quad\text{All }|\lambda|=1
$$

16 The determinant of A equals the product $\lambda_{1}\lambda_{2}\cdots\lambda_{n}$. Start with the polynomial $\det(A-\lambda I)$ separated into its n factors $\lambda_{i}-\lambda$ (always possible). Then set $\lambda=0$: $\det(A-\lambda I)=(\lambda_{1}-\lambda)(\lambda_{2}-\lambda)\cdots(\lambda_{n}-\lambda)$ so $\det A=$ ___.

Check this rule for $\det A$ in Example 1 where the Markov matrix has $\lambda=1$ and $\frac{1}{2}$.

17 The sum of the diagonal entries (the trace) equals the sum of the eigenvalues:

$$
A=\begin{bmatrix}a&b\\c&d\end{bmatrix}\quad\text{has}\quad\det(A-\lambda I)=\lambda^{2}-(a+d)\lambda+ad-bc=0.
$$

The quadratic formula gives the eigenvalues $\lambda=(a+d+\sqrt{2})/2$ and $\lambda=_____$. Their sum is ______. If $A$ has $\lambda_{1}=3$ and $\lambda_{2}=4$ then $\det(A-\lambda I)=_____$.

18 If $A$ has $\lambda_{1}=4$ and $\lambda_{2}=5$ then $\det(A-\lambda I)=(\lambda-4)(\lambda-5)=\lambda^{2}-9\lambda+20$.
Find three matrices that have trace $a+d=9$ and determinant $20$ and $\lambda=4,5$.

<!-- page 240 -->

19 A 3 by 3 matrix $B$ is known to have eigenvalues $0,1,2$. This information is enough to find three of these (give the answers where possible):

(a) the rank of $B$

(b) the determinant of $B^{\mathrm{T}}B$

(c) the eigenvalues of $B^{\mathrm{T}}B$

(d) the eigenvalues of $(B^{2}+I)^{-1}$.

20 Choose the last rows of A and C to give eigenvalues 4, 7 and 1, 2, 3:

Companion matrices

$$
A=\begin{bmatrix}0&1\\ *&*\end{bmatrix}\quad C=\begin{bmatrix}0&1&0\\0&0&1\\ *&*&*\end{bmatrix}.
$$

21 The eigenvalues of $A$ equal the eigenvalues of $A^{T}$. This is because $\det(A-\lambda I)$ equals $\det(A^{T}-\lambda I)$. That is true because ___. Show by an example that the eigenvectors of $A$ and $A^{T}$ are not the same.

22 Construct any 3 by 3 Markov matrix $M$: positive entries down each column add to 1. Show that $M^{T}(1,1,1)=(1,1,1)$. By Problem 21, $\lambda=1$ is also an eigenvalue of $M$. Challenge: A 3 by 3 singular Markov matrix with trace $\frac{1}{2}$ has what $\lambda$'s?

23 Find three 2 by 2 matrices that have $\lambda_{1}=\lambda_{2}=0$. The trace is zero and the determinant is zero. A might not be the zero matrix but check that $A^{2}=0$.

24 This matrix is singular with rank one. Find three $\lambda$'s and three eigenvectors:

$$
A=\left[\begin{array}{l}1\\2\\1\end{array}\right]\left[2\quad1\quad2\right]=\left[\begin{array}{l l l}2&1&2\\4&2&4\\2&1&2\end{array}\right].
$$

25 Suppose $A$ and $B$ have the same eigenvalues $\lambda_{1},\ldots,\lambda_{n}$ with the same independent eigenvectors $x_{1},\ldots,x_{n}$. Then $A=B$. Reason: Any vector $x$ is a combination $c_{1}x_{1}+\cdots+c_{n}x_{n}$. What is $Ax$? What is $Bx$?

26 The block $B$ has eigenvalues 1, 2 and $C$ has eigenvalues 3, 4 and $D$ has eigenvalues 5, 7. Find the eigenvalues of the 4 by 4 matrix $A$:

$$
A=\begin{bmatrix}B&C\\0&D\end{bmatrix}=\begin{bmatrix}0&1&3&0\\-2&3&0&4\\0&0&6&1\\0&0&1&6\end{bmatrix}.
$$

27 Find the rank and the four eigenvalues of $A$ and $C$:

$$
A=\begin{bmatrix}1&1&1&1\\1&1&1&1\\1&1&1&1\\1&1&1&1\end{bmatrix}\quad\text{and}\quad C=\begin{bmatrix}1&0&1&0\\0&1&0&1\\1&0&1&0\\0&1&0&1\end{bmatrix}.
$$

<!-- page 241 -->

28 Subtract $I$ from $A$ in Problem 27. Find the $\lambda$'s and then the determinants of

$$
B=A-I=\begin{bmatrix}0&1&1&1\\1&0&1&1\\1&1&0&1\\1&1&1&0\end{bmatrix}\quad\text{and}\quad C=I-A=\begin{bmatrix}0&-1&-1&-1\\-1&0&-1&-1\\-1&-1&0&-1\\-1&-1&-1&0\end{bmatrix}.
$$

29 (Review) Find the eigenvalues of $A$, $B$, and $C$:

$$
A=\begin{bmatrix}1&2&3\\0&4&5\\0&0&6\end{bmatrix}\text{ and }B=\begin{bmatrix}0&0&1\\0&2&0\\3&0&0\end{bmatrix}\text{ and }C=\begin{bmatrix}2&2&2\\2&2&2\\2&2&2\end{bmatrix}.
$$

30 When $a+b=c+d$ show that $(1,1)$ is an eigenvector and find both eigenvalues:

$$
A=\begin{bmatrix}a&b\\c&d\end{bmatrix}.
$$

31 If we exchange rows 1 and 2 and columns 1 and 2, the eigenvalues don't change. Find eigenvectors of $A$ and $B$ for $\lambda=11$. Rank one gives $\lambda_{2}=\lambda_{3}=0$.

$$
A=\begin{bmatrix}1&2&1\\3&6&3\\4&8&4\end{bmatrix}\quad\text{and}\quad B=PAP^{\text{T}}=\begin{bmatrix}6&3&3\\2&1&1\\8&4&4\end{bmatrix}.
$$

32 Suppose $A$ has eigenvalues $0,3,5$ with independent eigenvectors $\boldsymbol{u},\boldsymbol{v},\boldsymbol{w}$.

(a) Give a basis for the nullspace and a basis for the column space.
(b) Find a particular solution to $A\boldsymbol{x}=\boldsymbol{v}+\boldsymbol{w}$. Find all solutions.
(c) $A\boldsymbol{x}=\boldsymbol{u}$ has no solution. If it did then _____ would be in the column space.

# Challenge Problems

Show that $u$ is an eigenvector of the rank one $2\times2$ matrix $A=uv^{\mathrm{T}}$. Find both eigenvalues of $A$. Check that $\lambda_{1}+\lambda_{2}$ agrees with the trace $u_{1}v_{1}+u_{2}v_{2}$.

34 Find the eigenvalues of this permutation matrix $P$ from $\det(P-\lambda I)=0$. Which vectors are not changed by the permutation? They are eigenvectors for $\lambda=1$. Can you find three more eigenvectors?

$$
P=\left[\begin{array}{l l l l}0&0&0&1\\1&0&0&0\\0&1&0&0\\0&0&1&0\end{array}\right].
$$

<!-- page 242 -->

35 There are six 3 by 3 permutation matrices $P$. What numbers can be the determinants of $P$? What numbers can be pivots? What numbers can be the trace of $P$? What four numbers can be eigenvalues of $P$, as in Problem 15?

36 (Heisenberg's Uncertainty Principle) $AB-BA=I$ can happen for infinite matrices with $A=A^{\mathrm{T}}$ and $B=-B^{\mathrm{T}}$. Then

$$
\boldsymbol{x}^{\mathrm{T}}\boldsymbol{x}=\boldsymbol{x}^{\mathrm{T}}AB\boldsymbol{x}-\boldsymbol{x}^{\mathrm{T}}BA\boldsymbol{x}\leq2\|A\boldsymbol{x}\|\|B\boldsymbol{x}\|.
$$

Explain that last step by using the Schwarz inequality $|\boldsymbol{u}^{\mathrm{T}}\boldsymbol{v}|\leq||\boldsymbol{u}||||\boldsymbol{v}||$. Then Heisenberg's inequality says that $\|A\boldsymbol{x}\|/\|\boldsymbol{x}\|$ times $\|B\boldsymbol{x}\|/\|\boldsymbol{x}\|$ is at least $\frac{1}{2}$. It is impossible to get the position error and momentum error both very small.

Find a 2 by 2 rotation matrix (other than I) with $A^{3}=I$. Its eigenvalues must satisfy $\lambda^{3}=1$. They can be $e^{2\pi i/3}$ and $e^{-2\pi i/3}$. What are the trace and determinant of A?

8 (a) Find the eigenvalues and eigenvectors of $A$. They depend on $c$:

$$
A=\begin{bmatrix}.4&1-c\\.6&c\end{bmatrix}.
$$

(b) Show that $A$ has just one line of eigenvectors when $c=1.6$.

(c) This is a Markov matrix when $c=0.8$. Then $A^{n}$ approaches what matrix $A^{\infty}$?

# Eigshow in MATLAB

There is a MATLABdemo (just type eigshow), displaying the eigenvalue problem for a 2 by 2 matrix. It starts with the unit vector $\boldsymbol{x}=(1,0)$. The mouse makes this vector move around the unit circle. At the same time the screen shows A x, in color and also moving. Possibly A x is ahead of x. Possibly A x is behind x. Sometimes A x is parallel to x.

At that parallel moment, $A\boldsymbol{x}=\lambda\boldsymbol{x}$ (at $\boldsymbol{x}_{1}$ and $\boldsymbol{x}_{2}$ in the second figure).

![](../images/ab4e77a4b9fe015f43d152a6.png)

*These are not eigenvectors*

![](../images/1d602dec8d3f9845576d1660.png)

*Ax lines up with x at eigenvectors*

The eigenvalue $\lambda$ is the length of $A\boldsymbol{x}$, when the unit eigenvector $\boldsymbol{x}$ lines up. The built-in choices for $A$ illustrate three possibilities: 0, 1, or 2 real vectors where $A\boldsymbol{x}$ crosses $\boldsymbol{x}$.

The axes of the ellipse are singular vectors in Section 7.1.

<!-- page 243 -->

# 6.2 Diagonalizing a Matrix

1 The columns of $AX=X\Lambda$ are $Ax_{k}=\lambda_{k}x_{k}$. The eigenvalue matrix $\Lambda$ is diagonal.
2 $n$ independent eigenvectors in $X$ diagonalize $A$ $\boxed{A=X\Lambda X^{-1}\text{ and }A^{k}=X\Lambda^{k}X^{-1}}$
3 Solve $u_{k+1}=Au_{k}$ by $u_{k}=A^{k}u_{0}=X\Lambda^{k}X^{-1}u_{0}=\boxed{c_{1}(\lambda_{1})^{k}x_{1}+\cdots+c_{n}(\lambda_{n})^{k}x_{n}}$
4 No equal eigenvalues $\Rightarrow$ eigenvector matrix $X$ is invertible and $A$ can be diagonalized. Repeated eigenvalue $\Rightarrow A$ might have too few independent eigenvectors. Then $X^{-1}$ fails.
5 Every matrix $C=B^{-1}AB$ has the same eigenvalues as $A$. These $C$'s are “similar” to $A$.

When $\boldsymbol{x}$ is an eigenvector, multiplication by $A$ is just multiplication by a number $\lambda$: $A\boldsymbol{x}=\lambda\boldsymbol{x}$. All the difficulties of matrices are swept away, and we can follow the eigenvectors separately. The eigenvalues go into a diagonal matrix, and $A^{100}=X\Lambda^{100}X^{-1}$.

The point of this section is very direct. The matrix $A$ turns into a diagonal matrix $\Lambda$ when we use the eigenvectors properly. This is the matrix form of our key idea. We start right off with that one essential computation. The next page explains why $AX=X\Lambda$.

Diagonalization Suppose the $n$ by $n$ matrix $A$ has $n$ linearly independent eigenvectors $x_{1},\ldots,x_{n}$. Put those $x_{i}$ into the columns of an invertible eigenvector matrix $X$. Then $X^{-1}AX$ is the diagonal eigenvalue matrix $\Lambda$:

Eigenvector matrix X
Eigenvalue matrix $\Lambda$
$X^{-1}AX=\Lambda=\begin{bmatrix}\lambda_{1}&&\\&\ddots&\\&&\lambda_{n}\end{bmatrix}.$
(1)

The matrix $A$ is “diagonalized.” We use capital lambda for the eigenvalue matrix, because the small $\lambda$’s (the eigenvalues) are on its diagonal.

Example 1 This $A$ is triangular so its eigenvalues are on the diagonal: $\lambda=2$ and $\lambda=6$.

![](../images/fdc8d79c0d36971550ffc0a4.png)

In other words $A=X\Lambda X^{-1}$. Then watch $A^{2}=X\Lambda X^{-1}X\Lambda X^{-1}$. So $A^{2}$ is $X\Lambda^{2}X^{-1}$.

$A^{2}$ has the same eigenvectors in $X$. It has squared eigenvalues $4$ and $36$ in $\Lambda^{2}$.

<!-- page 244 -->

Why is $AX=X\Lambda$? $A$ multiplies its eigenvectors, which are the columns of $X$. The first column of $AX$ is $Ax_{1}$. That is $\lambda_{1}x_{1}$. Each column of $X$ is multiplied by its eigenvalue:

A times X $\quad AX=A\begin{bmatrix}x_{1}&\cdots&x_{n}\end{bmatrix}=\begin{bmatrix}\lambda_{1}x_{1}&\cdots&\lambda_{n}x_{n}\end{bmatrix}.$

This matrix $AX$ splits into $X$ times $\Lambda$ (not $\Lambda X$, that would multiply rows of $X$):

X times $\Lambda$ $\left[\lambda_{1}x_{1}\quad\cdots\quad\lambda_{n}x_{n}\right]=\left[x_{1}\quad\cdots\quad x_{n}\right]\left[\begin{array}{ccc}\lambda_{1}&&\\&\ddots&\\&&\lambda_{n}\end{array}\right]=X\Lambda.$

Keep those matrices in the right order! Then $\lambda_{1}$ multiplies the first column $x_{1}$, as shown. The diagonalization is complete, and we can write $AX=X\Lambda$ in two good ways:

$$
AX=X\Lambda\quad\mathrm{is}\quad\boldsymbol{X}^{-1}\boldsymbol{A}\boldsymbol{X}=\boldsymbol{\Lambda}\quad\mathrm{or}\quad\boldsymbol{A}=\boldsymbol{X}\boldsymbol{\Lambda}\boldsymbol{X}^{-1}.
$$

The matrix $X$ has an inverse, because its columns (the eigenvectors of $A$) were assumed to be linearly independent. Without $n$ independent eigenvectors, we can't diagonalize $A$.

A and $\Lambda$ have the same eigenvalues $\lambda_{1},\ldots,\lambda_{n}$. The eigenvectors are different. The job of the original eigenvectors $x_{1},\ldots,x_{n}$ was to diagonalize A. Those eigenvectors in X produce $A=X\Lambda X^{-1}$. You will soon see their simplicity and importance and meaning. The kth power will be $A^{k}=X\Lambda^{k}X^{-1}$ which is easy to compute using $X^{-1}X=I$:

$$
A^{k}=(X\Lambda X^{-1})(X\Lambda X^{-1})\cdots(X\Lambda X^{-1})=X\Lambda^{k}X^{-1}.
$$

$$
\begin{array}{l}A^{k}=X\Lambda^{k}X^{-1}\\\text{Example 1}\end{array}\quad\begin{bmatrix}2&4\\0&6\end{bmatrix}^{k}=\begin{bmatrix}1&1\\0&1\end{bmatrix}\begin{bmatrix}2^{k}\\&6^{k}\end{bmatrix}\begin{bmatrix}1&-1\\0&1\end{bmatrix}=\begin{bmatrix}2^{k}&6^{k}-2^{k}\\0&6^{k}\end{bmatrix}=A^{k}.
$$

With $k=1$ we get $A$. With $k=0$ we get $A^{0}=I$ (and $\lambda^{0}=1$). With $k=-1$ we get $A^{-1}$.
When $k=2$, you can see how $A^{2}=[4\ 32;\ 0\ 36]$ fits that formula.

Here are four small remarks before we use $\Lambda$ again in Example 2.

Remark 1 Suppose the eigenvalues are $n$ different numbers (like 2 and 6). Then it is automatic that the $n$ eigenvectors will be independent. The eigenvector matrix $X$ will be invertible. Any matrix that has no repeated eigenvalues can be diagonalized.

Remark 2 We can multiply eigenvectors by any nonzero constants. $A(cx)=\lambda(cx)$ is still true. In Example 1, we can divide $x=(1,1)$ by $\sqrt{2}$ to produce a unit vector.

MATLAB and virtually all other codes produce eigenvectors of length $||\boldsymbol{x}||=1$.

<!-- page 245 -->

Remark 3 The eigenvalues in $\Lambda$ come in the same order as the eigenvectors in $X$. To reverse the order of 2 and 6 in $\Lambda$, put the eigenvector $(1,1)$ before $(1,0)$ in $X$:

$$
X^{-1}AX=\Lambda_{\text{new}}\quad\begin{bmatrix}0&1\\1&-1\end{bmatrix}\begin{bmatrix}2&4\\0&6\end{bmatrix}\begin{bmatrix}1&1\\1&0\end{bmatrix}=\begin{bmatrix}6&0\\0&2\end{bmatrix}=\Lambda_{\text{new}}
$$

To diagonalize $A$ we must use an eigenvector matrix. From $X^{-1}AX=\Lambda$ we know that $AX=X\Lambda$. Suppose the first column of $X$ is $x$. Then the first columns of $AX$ and $X\Lambda$ are $Ax$ and $\lambda_{1}x$. For those to be equal, $x$ must be an eigenvector.

Remark 4 (repeated warning for repeated eigenvalues) Some matrices have too few eigenvectors. Those matrices cannot be diagonalized. Here are two examples:

Not diagonalizable

$$
A=\begin{bmatrix}1&-1\\1&-1\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}0&1\\0&0\end{bmatrix}.
$$

Their eigenvalues happen to be 0 and 0. Nothing is special about $\lambda=0$, the problem is the repetition of $\lambda$. All eigenvectors of the first matrix are multiples of $(1,1)$:

Only one line of eigenvectors

$$
A\boldsymbol{x}=0\boldsymbol{x}\quad\text{means}\quad\begin{bmatrix}1&-1\\1&-1\end{bmatrix}\begin{bmatrix}\boldsymbol{x}\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\quad\text{and}\quad\boldsymbol{x}=c\begin{bmatrix}1\\1\end{bmatrix}.
$$

There is no second eigenvector, so this unusual matrix $A$ cannot be diagonalized.

Those matrices are the best examples to test any statement about eigenvectors. In many true-false questions, non-diagonalizable matrices lead to false.

Remember that there is no connection between invertibility and diagonalizability:

- Invertibility is concerned with the eigenvalues (we must have $\lambda\neq0$).

- Diagonalizability is concerned with the eigenvectors ($n$ independent $x$'s).

Each eigenvalue has at least one eigenvector! $A-\lambda I$ is singular. If $(A-\lambda I)x=0$ leads you to $x=0$, $\lambda$ is not an eigenvalue. Look for a mistake in solving $\det(A-\lambda I)=0$.

Fact : Eigenvectors for $n$ different $\lambda$'s are independent. Then we can diagonalize $A$.

Independent $x$ from different $\lambda$ Eigenvectors that correspond to distinct (all different) eigenvalues are linearly independent. An $n$ by $n$ matrix that has $n$ different eigenvalues (no repeated $\lambda$'s) must be diagonalizable.

Proof Suppose $c_{1}\boldsymbol{x}_{1}+c_{2}\boldsymbol{x}_{2}=\boldsymbol{0}$ ($n=2$). Multiply by $A$ to find $c_{1}\lambda_{1}\boldsymbol{x}_{1}+c_{2}\lambda_{2}\boldsymbol{x}_{2}=\boldsymbol{0}$. Multiply by $\lambda_{2}$ to find $c_{1}\lambda_{2}\boldsymbol{x}_{1}+c_{2}\lambda_{2}\boldsymbol{x}_{2}=\boldsymbol{0}$. Now subtract one from the other:

Subtraction leaves $(\lambda_{1}-\lambda_{2})c_{1}x_{1}=0.$ Therefore $c_{1}=0.$

Since the $\lambda$'s are different and $\boldsymbol{x}_{1}\neq\boldsymbol{0}$, we are forced to the conclusion that $c_{1}=0$. Similarly $c_{2}=0$. Only the combination with $c_{1}=c_{2}=0$ gives $c_{1}\boldsymbol{x}_{1}+c_{2}\boldsymbol{x}_{2}=\boldsymbol{0}$. So the eigenvectors $\boldsymbol{x}_{1}$ and $\boldsymbol{x}_{2}$ must be independent.

<!-- page 246 -->

This proof extends directly to $n$ eigenvectors. Suppose that $c_{1}\boldsymbol{x}_{1}+\cdots+c_{n}\boldsymbol{x}_{n}=\boldsymbol{0}$. Multiply by $A$, multiply by $\lambda_{n}$, and subtract. This multiplies $\boldsymbol{x}_{n}$ by $\lambda_{n}-\lambda_{n}=0$, and $\boldsymbol{x}_{n}$ is gone. Now multiply by $A$ and by $\lambda_{n-1}$ and subtract. This removes $\boldsymbol{x}_{n-1}$. Eventually only $\boldsymbol{x}_{1}$ is left:

$$
\text{We reach}\quad(\lambda_{1}-\lambda_{2})\cdots(\lambda_{1}-\lambda_{n})c_{1}\boldsymbol{x}_{1}=\boldsymbol{0}\quad\text{which forces}\quad c_{1}=0.\tag{3}
$$

Similarly every $c_{i}=0$. When the $\lambda$'s are all different, the eigenvectors are independent. A full set of eigenvectors can go into the columns of the invertible eigenvector matrix $X$.

Example 2 Powers of $A$ The Markov matrix $A=\begin{bmatrix}8&3\\2&7\end{bmatrix}$ in the last section had $\lambda_{1}=1$ and $\lambda_{2}=.5$. Here is $A=X\Lambda X^{-1}$ with those eigenvalues in the diagonal $\Lambda$:

Markov example

$$
A=\begin{bmatrix}.8&.3\\.2&.7\end{bmatrix}=\begin{bmatrix}.6&1\\.4&-1\end{bmatrix}\begin{bmatrix}1&0\\0&.5\end{bmatrix}\begin{bmatrix}1&1\\.4&-.6\end{bmatrix}=X\Lambda X^{-1}.
$$

The eigenvectors $(.6,.4)$ and $(1,-1)$ are in the columns of $X$. They are also the eigenvectors of $A^{2}$. Watch how $A^{2}$ has the same $X$, and the eigenvalue matrix of $A^{2}$ is $\Lambda^{2}$:

Same $X$ for $A^{2}$

$$
\boxed{A^{2}}=X\Lambda X^{-1}X\Lambda X^{-1}=\boxed{X\Lambda^{2}X^{-1}}.\tag{4}
$$

Just keep going, and you see why the high powers $A^{k}$ approach a “steady state”:

Powers of A

$$
A^{k}=X\Lambda^{k}X^{-1}=\begin{bmatrix}.6&1\\.4&-1\end{bmatrix}\begin{bmatrix}1^{k}&0\\0&(.5)^{k}\end{bmatrix}\begin{bmatrix}1&1\\.4&-.6\end{bmatrix}.
$$

As $k$ gets larger, $(.5)^{k}$ gets smaller. In the limit it disappears completely. That limit is $A^{\infty}$:

Limit $k\to\infty$

$$
A^{\infty}=\begin{bmatrix}.6&1\\.4&-1\end{bmatrix}\begin{bmatrix}1&0\\0&0\end{bmatrix}\begin{bmatrix}1&1\\.4&-.6\end{bmatrix}=\begin{bmatrix}.6&.6\\.4&.4\end{bmatrix}.
$$

The limit has the eigenvector $\boldsymbol{x}_{1}$ in both columns. We saw this $A^{\infty}$ on the very first page of Chapter 6. Now we see it coming from powers like $A^{100}=X\Lambda^{100}X^{-1}$.

Question $\quad$ When does $A^{k}\to zero$ matrix? $\quad$ Answer $\quad$ All $|\lambda|<1$.

# Similar Matrices : Same Eigenvalues

Suppose the eigenvalue matrix $\Lambda$ is fixed. As we change the eigenvector matrix $X$, we get a whole family of different matrices $A=X\Lambda X^{-1}$—all with the same eigenvalues in $\Lambda$. All those matrices $A$ (with the same $\Lambda$) are called similar.

This idea extends to matrices that can’t be diagonalized. Again we choose one constant matrix C (not necessarily $\Lambda$). And we look at the whole family of matrices $A=BCB^{-1}$, allowing all invertible matrices B. Again those matrices A and C are called similar.

We are using $C$ instead of $\Lambda$ because $C$ might not be diagonal. We are using $B$ instead of $X$ because the columns of $B$ might not be eigenvectors. We only require that $B$ is invertible—the key fact about similar matrices stays true: Similar matrices $A$ and $C$ have the same $n$ eigenvalues.

<!-- page 247 -->

# All the matrices $A=BCB^{-1}$ are “similar.” They all share the eigenvalues of $C$.

Proof If $Cx=\lambda x$, then $BCB^{-1}$ has the same eigenvalue $\lambda$ with new eigenvector $Bx$:

Similar matrix, same $\lambda$ $(BCB^{-1})(Bx)=BCx=B\lambda x=\lambda(Bx)$. (5)

(5)

A fixed matrix $C$ produces a family of similar matrices $BCB^{-1}$, allowing all $B$. When $C$ is the identity matrix, the “family” is very small. The only member is $BIB^{-1}=I$. The identity matrix is the only diagonalizable matrix with all eigenvalues $\lambda=1$.

The family is larger when $\lambda=1$ and $1$ with only one eigenvector (not diagonalizable). The simplest $C$ is the Jordan form—developed in Appendix 5. All the similar matrices have two parameters $r$ and $s$, not both zero: always determinant $=1$ and trace $=2$.

$$
C=\begin{bmatrix}1&1\\0&1\end{bmatrix}=\text{Jordan form gives }A=BCB^{-1}=\begin{bmatrix}1-rs&r^{2}\\-s^{2}&1+rs\end{bmatrix}.\tag{6}
$$

For an important example I will take eigenvalues $\lambda=1$ and 0 (not repeated!). Now the whole family is diagonalizable with the same eigenvalue matrix $\Lambda$. We get every 2 by 2 matrix with eigenvalues 1 and 0. The trace is 1, the determinant is zero, here they are:

$$
\begin{array}{ll}\mathbf{All}&\Lambda=\left[\begin{array}{cc}1&0\\0&\mathbf{0}\end{array}\right]\quad A=\left[\begin{array}{cc}1&1\\0&0\end{array}\right]\text{ or }\ A=\left[\begin{array}{cc}.5&.5\\.5&.5\end{array}\right]\text{ or any }A=\frac{\boldsymbol{x}\boldsymbol{y}^{\mathrm{T}}}{\boldsymbol{x}^{\mathrm{T}}\boldsymbol{y}}.\end{array}
$$

The family contains all $2\times2$ matrices with $A^{2}=A$, including $A=\Lambda$ when $B=I$.

If $A$ is $m$ by $n$ and $B$ is $n$ by $m$, $AB$ and $BA$ have the same nonzero eigenvalues. Proof. Start with this identity between square matrices (easily checked). The first and third matrices are inverses. The “size matrix” shows the shapes of all blocks.

$$
\left[\begin{array}{cc}I&-A\\0&I\end{array}\right]\left[\begin{array}{cc}AB&0\\B&0\end{array}\right]\left[\begin{array}{cc}I&A\\0&I\end{array}\right]=\left[\begin{array}{cc}0&0\\B&BA\end{array}\right]\qquad\left[\begin{array}{cc}m\times m&m\times n\\n\times m&n\times n\end{array}\right]
$$

This equation $D^{-1}ED=F$ says $F$ is similar to $E$—they have the same $m+n$ eigenvalues.
$\begin{bmatrix}AB&0\\B&0\end{bmatrix}$ has the $m$ eigenvalues of $AB$ $\begin{bmatrix}0&0\\B&BA\end{bmatrix}$ has the $n$ eigenvalues of $BA$ plus $n$ zeros.

So $AB$ and $BA$ have the same eigenvalues except for $|n-m|$ zeros. Wow.

# Fibonacci Numbers

We present a famous example, where eigenvalues tell how fast the Fibonacci numbers grow. Every new Fibonacci number is the sum of the two previous $F$'s :

<table><tr><td>The sequence</td><td>0,1,1,2,3,5,8,13,</td><td>comes from</td><td>$F_{k+2}=F_{k+1}+F_{k}$.</td></tr></table>

These numbers turn up in a fantastic variety of applications. Plants and trees grow in a spiral pattern, and a pear tree has 8 growths for every 3 turns. For a willow those numbers can be 13 and 5. The champion is a sunflower of Daniel O’Connell, which had 233 seeds in 144 loops. Those are the Fibonacci numbers $F_{13}$ and $F_{12}$. Our problem is more basic.

<!-- page 248 -->

Problem: Find the Fibonacci number $F_{100}$ The slow way is to apply the rule $F_{k+2}=F_{k+1}+F_{k}$ one step at a time. By adding $F_{6}=8$ to $F_{7}=13$ we reach $F_{8}=21$. Eventually we come to $F_{100}$. Linear algebra gives a better way.

The key is to begin with a matrix equation $\mathbf{u}_{k+1}=A\mathbf{u}_{k}$. That is a one-step rule for vectors, while Fibonacci gave a two-step rule for scalars. We match those rules by putting two Fibonacci numbers $F_{k+1}$ and $F_{k}$ into a vector. Then you will see the matrix $A$.

$$
Let\boxed{u_{k}=\begin{bmatrix}F_{k+1}\\F_{k}\end{bmatrix}}.Therule\begin{array}{l}F_{k+2}=F_{k+1}+F_{k}\\F_{k+1}=F_{k+1}\end{array}is\boxed{u_{k+1}=\begin{bmatrix}1&1\\1&0\end{bmatrix}u_{k}=Au_{k}}.(7)
$$

Every step multiplies by $A=\begin{bmatrix}1&1\\1&0\end{bmatrix}$. After 100 steps we reach $u_{100}=A^{100}u_{0}$:

$$
\boldsymbol{u}_{0}=\begin{bmatrix}1\\0\end{bmatrix},\quad\boldsymbol{u}_{1}=\begin{bmatrix}1\\1\end{bmatrix},\quad\boldsymbol{u}_{2}=\begin{bmatrix}2\\1\end{bmatrix},\quad\boldsymbol{u}_{3}=\begin{bmatrix}3\\2\end{bmatrix},\quad\ldots,\quad\boldsymbol{u}_{100}=\begin{bmatrix}F_{101}\\F_{100}\end{bmatrix}.
$$

Powers of $A$ are just right for eigenvalues ! Subtract $\lambda$ from the diagonal of $A$ :

$$
A-\lambda I=\begin{bmatrix}1-\lambda&1\\1&-\lambda\end{bmatrix}\text{ leads to }\det(A-\lambda I)=\lambda^{2}-\lambda-1\quad\begin{array}{l}a=+1\\b=-1\\c=-1\end{array}
$$

The equation $\lambda^{2}-\lambda-1=0$ is solved by the quadratic formula $(-b\pm\sqrt{b^{2}-4ac})/2a$:

$$
\text{Eigenvalues of }A$ $\boxed{\lambda_{1}=\frac{1+\sqrt{5}}{2}\approx1.618}$ and $\boxed{\lambda_{2}=\frac{1-\sqrt{5}}{2}\approx-.618}
$$

Solving $(A-\lambda I)\boldsymbol{x}=0$ leads to eigenvectors $\boldsymbol{x}_{1}=(\lambda_{1},1)$ and $\boldsymbol{x}_{2}=(\lambda_{2},1)$. Step 2 finds the combination of those eigenvectors that gives the starting vector $\boldsymbol{u}_{0}=(F_{1},F_{0})=(1,0)$:

$$
\begin{bmatrix}1\\0\end{bmatrix}=\frac{1}{\lambda_{1}-\lambda_{2}}\left(\begin{bmatrix}\lambda_{1}\\1\end{bmatrix}-\begin{bmatrix}\lambda_{2}\\1\end{bmatrix}\right)\quad\text{or}\quad\boldsymbol{u}_{0}=\frac{\boldsymbol{x}_{1}-\boldsymbol{x}_{2}}{\lambda_{1}-\lambda_{2}}.\tag{8}
$$

Step 3 multiplies $u_{0}$ by $A^{100}$ to find $u_{100}$. The eigenvectors $x_{1}$ and $x_{2}$ stay separate! $x_{1}$ is multiplied by $(\lambda_{1})^{100}$ and $x_{2}$ is multiplied by $(\lambda_{2})^{100}$:

100 steps from $u_{0}$

$$
\boxed{\boldsymbol{u}_{100}=\frac{(\lambda_{1})^{100}\boldsymbol{x}_{1}-(\lambda_{2})^{100}\boldsymbol{x}_{2}}{\lambda_{1}-\lambda_{2}}}\tag{9}
$$

We want $F_{100}=$ second component of $\boldsymbol{u}_{100}$. The second components of $\boldsymbol{x}_{1}$ and $\boldsymbol{x}_{2}$ are 1. The difference between $\lambda_{1}=(1+\sqrt{5})/2$ and $\lambda_{2}=(1-\sqrt{5})/2$ is $\sqrt{5}$. And $\lambda_{2}^{100}\approx0$.

$$
100\text{th Fibonacci number}=\frac{\lambda_{1}^{100}-\lambda_{2}^{100}}{\lambda_{1}-\lambda_{2}}=\text{nearest integer to }\frac{1}{\sqrt{5}}\left(\frac{1+\sqrt{5}}{2}\right)^{100}.\tag{10}
$$

Every $F_{k}$ is a whole number. The ratio $F_{101}/F_{100}$ must be very close to the limiting ratio $(1+\sqrt{5})/2$. The Greeks called this number the “golden mean”. For some reason a rectangle with sides 1.618 and 1 looks especially graceful.

<!-- page 249 -->

# Matrix Powers $A^{k}$

Fibonacci's example is a typical difference equation $u_{k+1}=Au_{k}$. Each step multiplies by A. The solution is $u_{k}=A^{k}u_{0}$. We want to make clear how diagonalizing the matrix gives a quick way to compute $A^{k}$ and find $u_{k}$ in three steps.

The eigenvector matrix $X$ produces $A=X\Lambda X^{-1}$. This is a factorization of the matrix, like $A=LU$ or $A=QR$. The new factorization is perfectly suited to computing powers, because every time $X^{-1}$ multiplies $X$ we get $I$:

Powers of A

$$
A^{k}\boldsymbol{u}_{0}=(X\Lambda X^{-1})\cdots(X\Lambda X^{-1})\boldsymbol{u}_{0}=X\Lambda^{k}X^{-1}\boldsymbol{u}_{0}
$$

I will split $X\Lambda^{k}X^{-1}u_{0}$ into Steps 1, 2, 3 that show how eigenvalues lead to $u_{k}$.

1. Write $u_{0}$ as a combination $Xc=c_{1}x_{1}+\cdots+c_{n}x_{n}$ of eigenvectors. $c=X^{-1}u_{0}$.

2. Multiply each eigenvector $x_{i}$ by $(\lambda_{i})^{k}$. Now we have $\Lambda^{k}X^{-1}u_{0}$.

3. Add up the pieces $c_{i}(\lambda_{i})^{k}x_{i}$ to find the solution $u_{k}=A^{k}u_{0}$. This is $X\Lambda^{k}X^{-1}u_{0}$.

$$
\text{Solution for }u_{k+1}=Au_{k}\quad u_{k}=A^{k}u_{0}=c_{1}(\lambda_{1})^{k}x_{1}+\cdots+c_{n}(\lambda_{n})^{k}x_{n}.\tag{11}
$$

In matrix language $A^{k}$ equals $(X\Lambda X^{-1})^{k}$ which is $X$ times $\Lambda^{k}$ times $X^{-1}$. In Step 1, the eigenvectors in $X$ lead to the $c$'s in the combination $\boldsymbol{u}_{0}=c_{1}\boldsymbol{x}_{1}+\cdots+c_{n}\boldsymbol{x}_{n}$:

$$
\text{Step 1 was}\quad u_{0}=\left[x_{1}\quad\cdots\quad x_{n}\right]\left[\begin{array}{c}c_{1}\\\vdots\\c_{n}\end{array}\right].\quad\text{This says that}\quad\boxed{u_{0}=Xc}.\tag{12}
$$

The coefficients in Step 1 are $c=X^{-1}u_{0}$. Then Step 2 multiplies by $\Lambda^{k}$. The final result $u_{k}=\sum c_{i}(\lambda_{i})^{k}x_{i}$ in Step 3 is the product of $X$ and $\Lambda^{k}$ and $X^{-1}u_{0}$:

$$
A^{k}\boldsymbol{u}_{0}=X\Lambda^{k}X^{-1}\boldsymbol{u}_{0}=X\Lambda^{k}\boldsymbol{c}=\begin{bmatrix}\boldsymbol{x}_{1}&\ldots&\boldsymbol{x}_{n}\end{bmatrix}\begin{bmatrix}(\boldsymbol{\lambda}_{1})^{\boldsymbol{k}}&&\\&\ddots&\\&&(\boldsymbol{\lambda}_{n})^{\boldsymbol{k}}\end{bmatrix}\begin{bmatrix}\boldsymbol{c}_{1}\\\vdots\\\boldsymbol{c}_{n}\end{bmatrix}.\tag{13}
$$

This result is exactly $u_{k}=c_{1}(\lambda_{1})^{k}x_{1}+\cdots+c_{n}(\lambda_{n})^{k}x_{n}$. It solves $u_{k+1}=Au_{k}$.

Example 3 Start from $u_{0}=(1,0)$. Compute $A^{k}u_{0}$ for this faster Fibonacci:

$$
A=\begin{bmatrix}1&2\\1&0\end{bmatrix}\quad\text{has}\quad\lambda_{1}=2\quad\text{and}\quad\boldsymbol{x}_{1}=\begin{bmatrix}2\\1\end{bmatrix},\quad\lambda_{2}=-1\quad\text{and}\quad\boldsymbol{x}_{2}=\begin{bmatrix}1\\-1\end{bmatrix}.
$$

This matrix is like Fibonacci except the rule is changed to $F_{k+2}=F_{k+1}+2F_{k}$. The new numbers start with 0, 1, 1, 3. Then $\lambda_{1}=2$ makes these $F_{k}$ grow faster.

<!-- page 250 -->

Find $u_{k}=A^{k}u_{0}$ in 3 steps $u_{0}=c_{1}x_{1}+c_{2}x_{2}$ and $u_{k}=c_{1}(\lambda_{1})^{k}x_{1}+c_{2}(\lambda_{2})^{k}x_{2}$

Step 1

$$
\boldsymbol{u}_{0}=\begin{bmatrix}1\\0\end{bmatrix}=\frac{1}{3}\begin{bmatrix}2\\1\end{bmatrix}+\frac{1}{3}\begin{bmatrix}1\\-1\end{bmatrix}\quad\text{so}\quad c_{1}=c_{2}=\frac{1}{3}
$$

Step 2 Multiply the two parts by $(\lambda_{1})^{k}=2^{k}$ and $(\lambda_{2})^{k}=(-1)^{k}$

Step 3 Combine eigenvectors $c_{1}(\lambda_{1})^{k}\boldsymbol{x}_{1}$ and $c_{2}(\lambda_{2})^{k}\boldsymbol{x}_{2}$ into $\boldsymbol{u}_{k}$:

$$
\boldsymbol{u}_{\boldsymbol{k}}=\boldsymbol{A}^{\boldsymbol{k}}\boldsymbol{u}_{\boldsymbol{0}}\qquad\boldsymbol{u}_{k}=\frac{1}{3}2^{k}\begin{bmatrix}2\\1\end{bmatrix}+\frac{1}{3}(-1)^{k}\begin{bmatrix}1\\-1\end{bmatrix}=\begin{bmatrix}F_{k+1}\\F_{k}\end{bmatrix}.
$$

The new $F_{k}$ is $(2^{k}-(-1)^{k})/3$, starting with 0, 1, 1, 3. Now $F_{100}\approx2^{100}/3$.

Behind these numerical examples lies a fundamental idea: Follow the eigenvectors. In Section 6.5 this is the crucial link from linear algebra to differential equations: $\lambda^{k}$ will become $e^{\lambda t}$. Chapter 8 sees the same idea as “transforming to an eigenvector basis.” The best example of all is a Fourier series, built from the eigenvectors $e^{ikx}$.

# Nondiagonalizable Matrices (Optional)

Suppose $\lambda$ is an eigenvalue of $A$. We discover that fact in two ways :

1. Eigenvectors (geometric) There are nonzero solutions to $Ax=\lambda x$.

2. Eigenvalues (algebraic) The determinant of $A-\lambda I$ is zero.

The number $\lambda$ may be a simple eigenvalue or a multiple eigenvalue, and we want to know its multiplicity. Most eigenvalues have multiplicity $M=1$ (simple eigenvalues). Then there is a single line of eigenvectors, and $\det(A-\lambda I)$ does not have a double factor.

For exceptional matrices, an eigenvalue can be repeated. Then there are two different ways to count its multiplicity. Always GM $\leq$ AM for each $\lambda$:

1. (Geometric Multiplicity = GM) Count the independent eigenvectors for $\lambda$. Then GM is the dimension of the nullspace of $A-\lambda I$.

2. (Algebraic Multiplicity = AM) AM counts the repetitions of $\lambda$ among the eigenvalues. Look at the $n$ roots of $\det(A-\lambda I)=0$.

If $A$ has $\lambda=4,4,4$, then that eigenvalue has AM = 3 and GM = 1, 2, or 3.

The following matrix $A$ is the standard example of trouble. Its eigenvalue $\lambda=0$ is repeated. It is a double eigenvalue (AM = 2) with only one eigenvector (GM = 1).

$$
\begin{array}{l}\mathbf{AM}=2\\\mathbf{GM}=1\end{array}\quad A=\begin{bmatrix}0&1\\0&0\end{bmatrix}\;\;\mathrm{has}\;\;\det(A-\lambda I)=\begin{vmatrix}-\lambda&1\\0&-\lambda\end{vmatrix}=\lambda^{2}.\quad\begin{array}{l}\boldsymbol{\lambda}=\mathbf{0},\mathbf{0}\;\mathbf{but}\\\mathbf{1}\;\mathbf{eigenvector}\end{array}\quad\begin{bmatrix}1\\\mathbf{0}\end{bmatrix}
$$

<!-- page 251 -->

There “should” be two eigenvectors, because $\lambda^{2}=0$ has a double root. The double factor $\lambda^{2}$ makes AM = 2. But there is only one eigenvector $x=(1,0)$ and GM = 1. This shortage of eigenvectors when GM is below AM means that A is not diagonalizable.

The next three matrices all have the same shortage of eigenvectors. Their repeated eigenvalue is $\lambda=5$. Traces are 5 plus 5 = 10 and determinants are 5 times 5 = 25:

$$
A=\begin{bmatrix}5&1\\0&5\end{bmatrix}\text{ and }A=\begin{bmatrix}6&-1\\1&4\end{bmatrix}\text{ and }A=\begin{bmatrix}7&2\\-2&3\end{bmatrix}.
$$

Those all have $\det(A-\lambda I)=(\lambda-5)^{2}$. The algebraic multiplicity is AM = 2. But each $A-5I$ has rank $r=1$. The geometric multiplicity is GM = 1. There is only one line of eigenvectors for $\lambda=5$, and these matrices are not diagonalizable.

# REVIEW OF THE KEY IDEAS

1. If $A$ has $n$ independent eigenvectors $x_{1},\ldots,x_{n}$, they go into the columns of $X$.
A is diagonalized by X $X^{-1}AX=\Lambda$ and $A=X\Lambda X^{-1}$.

2. The powers of $A$ are $A^{k}=X\Lambda^{k}X^{-1}$. The eigenvectors in $X$ are unchanged.

3. The eigenvalues of $A^{k}$ are $(\lambda_{1})^{k},\ldots,(\lambda_{n})^{k}$ in the matrix $\Lambda^{k}$.

4. The solution to $u_{k+1}=Au_{k}$ starting from $u_{0}$ is $u_{k}=A^{k}u_{0}=X\Lambda^{k}X^{-1}u_{0}$:

$$
\boxed{u_{k}=c_{1}(\lambda_{1})^{k}x_{1}+\cdots+c_{n}(\lambda_{n})^{k}x_{n}\quad\text{provided}\quad u_{0}=c_{1}x_{1}+\cdots+c_{n}x_{n}.}
$$

5. A is diagonalizable if every eigenvalue has enough eigenvectors (GM = AM).

# ■ WORKED EXAMPLES

6.2 A The Lucas numbers are like the Fibonacci numbers except they start with $L_{1}=1$ and $L_{2}=3$. Using the same rule $L_{k+2}=L_{k+1}+L_{k}$, the next Lucas numbers are 4, 7, 11, 18. Show that the Lucas number $L_{100}$ is $\lambda_{1}^{100}+\lambda_{2}^{100}$.

Solution $u_{k+1}=\begin{bmatrix}1&1\\1&0\end{bmatrix}u_{k}$ is the same as for Fibonacci, because $L_{k+2}=L_{k+1}+L_{k}$ is the same rule (with different starting values). The equation becomes a 2 by 2 system:

$$
Let\boldsymbol{u}_{k}=\begin{bmatrix}L_{k+1}\\L_{k}\end{bmatrix}.Therule\begin{array}{l}L_{k+2}=L_{k+1}+L_{k}\\L_{k+1}=L_{k+1}\end{array}is\boldsymbol{u}_{k+1}=\begin{bmatrix}1&1\\1&0\end{bmatrix}\boldsymbol{u}_{k}.
$$

The eigenvalues and eigenvectors of $A=\begin{bmatrix}1&1\\1&0\end{bmatrix}$ still come from $\lambda^{2}=\lambda+1$:

$$
\lambda_{1}=\frac{1+\sqrt{5}}{2}\quad\text{and}\quad\boldsymbol{x}_{1}=\begin{bmatrix}\lambda_{1}\\1\end{bmatrix}
$$

$$
\lambda_{2}=\frac{1-\sqrt{5}}{2}\quad\text{and}\quad\boldsymbol{x}_{2}=\begin{bmatrix}\lambda_{2}\\1\end{bmatrix}.
$$

<!-- page 252 -->

6.2. Diagonalizing a Matrix

Now solve $c_{1}x_{1}+c_{2}x_{2}=u_{1}=(3,1)$. The solution is $c_{1}=\lambda_{1}$ and $c_{2}=\lambda_{2}$. Check:

$$
\lambda_{1}x_{1}+\lambda_{2}x_{2}=\left[\begin{array}{l}\lambda_{1}^{2}+\lambda_{2}^{2}\\\lambda_{1}+\lambda_{2}\end{array}\right]=\left[\begin{array}{l}\text{trace of }A^{2}\\\text{trace of }A\end{array}\right]=\left[\begin{array}{l}3\\1\end{array}\right]=u_{1}
$$

$\boldsymbol{u}_{100}=A^{99}\boldsymbol{u}_{1}$ tells us the Lucas numbers $(L_{101},L_{100})$. The second components of the eigenvectors $\boldsymbol{x}_{1}$ and $\boldsymbol{x}_{2}$ are 1, so the second component of $\boldsymbol{u}_{100}$ is the answer we want:

$$
\text{Lucas number}\qquad L_{100}=c_{1}\lambda_{1}^{99}+c_{2}\lambda_{2}^{99}=\lambda_{1}^{100}+\lambda_{2}^{100}.
$$

Lucas starts faster than Fibonacci, and ends up larger by a factor near $\sqrt{5}$.

6.2 B Find the inverse and the eigenvalues and the determinant of this matrix A:

$$
A=5I-ones(4)=\begin{bmatrix}4&-1&-1&-1\\-1&4&-1&-1\\-1&-1&4&-1\\-1&-1&-1&4\end{bmatrix}.
$$

Describe an orthogonal eigenvector matrix $Q$ that diagonalizes $Q^{-1}AQ=\Lambda$.

Solution What are the eigenvalues of the 4 by 4 all-ones matrix? Its rank is 1, so three eigenvalues are $\lambda=0,0,0$. Its trace is 4, so the other eigenvalue is $\lambda=4$. Subtract this all-ones matrix from 5I to get our matrix A above.

Subtract the eigenvalues 4, 0, 0, 0 from 5, 5, 5, 5. The eigenvalues of $A$ are 1, 5, 5, 5. The determinant of $A$ is 125, the product of those four eigenvalues. The eigenvector for $\lambda=1$ is $x=(1,1,1,1)$ or $(c,c,c,c)$. The other eigenvectors are perpendicular to $x$ (since $A$ is symmetric). The nicest eigenvector matrix $Q$ is the symmetric orthogonal Hadamard matrix $H$. The factor $\frac{1}{2}$ produces unit column vectors.

$$
\text{Orthonormal eigenvectors}\quad Q=H=\frac{1}{2}\left[\begin{array}{rrrr}1&1&1&1\\1&-1&1&-1\\1&1&-1&-1\\1&-1&-1&1\end{array}\right]=H^{\text{T}}=H^{-1}.
$$

The eigenvalues of $A^{-1}$ are $1,\frac{1}{5},\frac{1}{5},\frac{1}{5}$. The eigenvectors are the same as for $A$. So $A^{-1}=H\Lambda^{-1}H^{-1}$. The inverse matrix is surprisingly neat:

$$
A^{-1}=\frac{1}{5}*(I+\text{ones}(4))=\frac{1}{5}\left[\begin{array}{cccc}2&1&1&1\\1&2&1&1\\1&1&2&1\\1&1&1&2\end{array}\right]
$$

A = 5I - ones(4) is a rank-one change from 5I. So $A^{-1}$ is a rank-one change from I/5.
In a complete graph with 5 nodes, the determinant 125 counts the “spanning trees” (trees that touch all nodes). Trees have no loops (graphs and trees are on pages 134–135).
With 6 nodes, the matrix 6I - ones(5) has the five eigenvalues 1, 6, 6, 6, 6.

<!-- page 253 -->

# Problem Set 6.2

1 (a) Factor these two matrices into $A=X\Lambda X^{-1}$:

$$
A=\begin{bmatrix}1&2\\0&3\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&1\\3&3\end{bmatrix}.
$$

(b) If $A=X\Lambda X^{-1}$ then $A^{3}=( )($ )($)$ and $A^{-1}=( )($ )($)$.

2 If $A$ has $\lambda_{1}=2$ with eigenvector $x_{1}=\begin{bmatrix}1\\0\end{bmatrix}$ and $\lambda_{2}=5$ with $x_{2}=\begin{bmatrix}1\\1\end{bmatrix}$, use $X\Lambda X^{-1}$ to find $A$. No other matrix has the same $\lambda$'s and $x$'s.
3 Suppose $A=X\Lambda X^{-1}$. What is the eigenvalue matrix for $A+2I$? What is the eigenvector matrix? Check that $A+2I=( ) ( ) ( )^{-1}$.
4 True or false: If the columns of $X$ (eigenvectors of $A$) are linearly independent, then
(a) $A$ is invertible (b) $A$ is diagonalizable
(c) $X$ is invertible (d) $X$ is diagonalizable.
5 If the eigenvectors of $A$ are the columns of $I$, then $A$ is a _____ matrix. If the eigenvector matrix $X$ is triangular, then $X^{-1}$ is triangular. Prove that $A$ is also triangular.
6 Describe all matrices $X$ that diagonalize this matrix $A$ (find all eigenvectors of $A$):
$
A = \begin{bmatrix} 4 & 0 \\ 1 & 2 \end{bmatrix}.
$ Then describe all matrices that diagonalize $A^{-1}$.

5 If the eigenvectors of $A$ are the columns of $I$, then $A$ is a _____ matrix. If the eigenvector matrix $X$ is triangular, then $X^{-1}$ is triangular. Prove that $A$ is also triangular.
6 Describe all matrices $X$ that diagonalize this matrix $A$ (find all eigenvectors of $A$):
$
A = \begin{bmatrix} 4 & 0 \\ 1 & 2 \end{bmatrix}.
$ Then describe all matrices that diagonalize $A^{-1}$.

7 Write down the most general matrix that has eigenvectors $\begin{bmatrix}\frac{1}{2}\end{bmatrix}$ and $\begin{bmatrix}\frac{1}{-1}\end{bmatrix}$.

# Questions 8–10 are about Fibonacci and Gibonacci numbers.

8 Diagonalize the Fibonacci matrix by completing $X^{-1}$:

$$
\begin{bmatrix}1&1\\1&0\end{bmatrix}=\begin{bmatrix}\lambda_{1}&\lambda_{2}\\1&1\end{bmatrix}\begin{bmatrix}\lambda_{1}&0\\0&\lambda_{2}\end{bmatrix}\begin{bmatrix}&&\end{bmatrix}.
$$

Do the multiplication $X\Lambda^{k}X^{-1}\left[\frac{1}{0}\right]$ to find its second component. This is the $k$th Fibonacci number $F_{k}=(\lambda_{1}^{k}-\lambda_{2}^{k})/(\lambda_{1}-\lambda_{2})$.

9 Suppose $G_{k+2}$ is the average of the two previous numbers $G_{k+1}$ and $G_{k}$:

$$
\begin{array}{l}G_{k+2}=\frac{1}{2}G_{k+1}+\frac{1}{2}G_{k}\\G_{k+1}=G_{k+1}\end{array}\qquad\text{is}\qquad\begin{bmatrix}G_{k+2}\\G_{k+1}\end{bmatrix}=\begin{bmatrix}&A\end{bmatrix}\begin{bmatrix}G_{k+1}\\G_{k}\end{bmatrix}.
$$

(a) Find the eigenvalues and eigenvectors of $A$.
(b) Find the limit as $n\to\infty$ of the matrices $A^{n}=X\Lambda^{n}X^{-1}$.
(c) If $G_{0}=0$ and $G_{1}=1$ show that the Gibonacci numbers approach $\frac{2}{3}$.

<!-- page 254 -->

10 Prove that every third Fibonacci number in 0, 1, 1, 2, 3, … is even.

# Questions 11–14 are about diagonalizability.

11 True or false: If the eigenvalues of $A$ are 2, 2, 5 then the matrix is certainly

12 True or false: If the only eigenvectors of $A$ are multiples of $(1,4)$ then $A$ has
(a) no inverse
(b) a repeated eigenvalue
(c) no diagonalization $X\Lambda X^{-1}$.

13 Complete these matrices so that $\det A=25$. Then check that $\lambda=5$ is repeated—the trace is 10 so the determinant of $A-\lambda I$ is $(\lambda-5)^{2}$. Find an eigenvector with $Ax=5x$. These matrices are not diagonalizable—no second line of eigenvectors.

$$
A=\begin{bmatrix}8&\\&2\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}9&4\\&1\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}10&5\\-5\end{bmatrix}
$$

14 The matrix $A=\begin{bmatrix}3&1\\0&3\end{bmatrix}$ is not diagonalizable because the rank of $A-3I$ is _____. Change one entry to make $A$ diagonalizable. Which entries could you change?

# Questions 15–19 are about powers of matrices.

15 $A^{k}=X\Lambda^{k}X^{-1}$ approaches the zero matrix as $k\to\infty$ if and only if every $\lambda$ has absolute value less than _____. Which of these matrices has $A^{k}\to0$?

$$
A_{1}=\begin{bmatrix}.6&.9\\.4&.1\end{bmatrix}\quad\text{and}\quad A_{2}=\begin{bmatrix}.6&.9\\.1&.6\end{bmatrix}.
$$

16 (Recommended) Find $\Lambda$ and $X$ to diagonalize $A_{1}$ in Problem 15. What is the limit of $\Lambda^{k}$ as $k\to\infty$? What is the limit of $X\Lambda^{k}X^{-1}$? In the columns of this limiting matrix you see the _____.

17 Find $\Lambda$ and $X$ to diagonalize $A_{2}$ in Problem 15. What is $(A_{2})^{10}u_{0}$ for these $u_{0}$?

$$
\boldsymbol{u}_{0}=\begin{bmatrix}3\\1\end{bmatrix}\quad\text{and}\quad\boldsymbol{u}_{0}=\begin{bmatrix}3\\-1\end{bmatrix}\quad\text{and}\quad\boldsymbol{u}_{0}=\begin{bmatrix}6\\0\end{bmatrix}.
$$

18 Diagonalize $A$ and compute $X\Lambda^{k}X^{-1}$ to prove this formula for $A^{k}$:

$$
A=\begin{bmatrix}2&-1\\-1&2\end{bmatrix}\quad\text{has}\quad A^{k}=\frac{1}{2}\begin{bmatrix}1+3^{k}&1-3^{k}\\1-3^{k}&1+3^{k}\end{bmatrix}.
$$

19 Diagonalize $B$ and compute $X\Lambda^{k}X^{-1}$ to prove this formula for $B^{k}$:

$$
B=\begin{bmatrix}5&1\\0&4\end{bmatrix}
$$

has

$$
B^{k}=\begin{bmatrix}5^{k}&5^{k}-4^{k}\\0&4^{k}\end{bmatrix}.
$$

<!-- page 255 -->

20 Suppose $A=X\Lambda X^{-1}$. Take determinants to prove $\det A=\det\Lambda=\lambda_{1}\lambda_{2}\cdots\lambda_{n}$. This quick proof only works when A can be _____.

21 Show that trace $XY=\text{trace }YX$, by adding the diagonal entries of $XY$ and $YX$:

$$
X=\begin{bmatrix}a&b\\c&d\end{bmatrix}\quad\text{and}\quad Y=\begin{bmatrix}q&r\\s&t\end{bmatrix}.
$$

Now choose $Y$ to be $\Lambda X^{-1}$. Then $X\Lambda X^{-1}$ has the same trace as $\Lambda X^{-1}X=\Lambda$. This proves that the trace of $A$ equals the trace of $\Lambda$ = the sum of the eigenvalues. $AB-BA=I$ is impossible since the left side has trace = _____.

22 If $A=X\Lambda X^{-1}$, diagonalize the block matrix $B=\begin{bmatrix}A&0\\0&2A\end{bmatrix}$. Find its eigenvalue and eigenvector (block) matrices.

23 Consider all 4 by 4 matrices $A$ that are diagonalized by the same fixed eigenvector matrix $X$. Show that the $A$'s form a subspace ($cA$ and $A_{1}+A_{2}$ have this same $X$). What is this subspace when $X=I$? What is its dimension?

24 Suppose $A^{2}=A$. On the left side A multiplies each column of A. Which of our four subspaces contains eigenvectors with $\lambda=1$? Which subspace contains eigenvectors with $\lambda=0$? From the dimensions of those subspaces, A has a full set of independent eigenvectors. So a matrix with $A^{2}=A$ can be diagonalized.

25 (Recommended) Suppose $Ax=\lambda x$. If $\lambda=0$ then $x$ is in the nullspace. If $\lambda\neq0$ then $x$ is in the column space. Those spaces have dimensions $(n-r)+r=n$. So why doesn't every square matrix have $n$ linearly independent eigenvectors?

26 The eigenvalues of $A$ are 1 and 9. The eigenvalues of $B$ are -1 and 9. Find a matrix square root $\sqrt{A}=X\sqrt{\Lambda}X^{-1}$. Why is there no real matrix $\sqrt{B}$?

$$
A=\begin{bmatrix}5&4\\4&5\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}4&5\\5&4\end{bmatrix}.
$$

If $A$ and $B$ have the same $\lambda$'s with the same independent eigenvectors, their factorizations into _____ are the same. So $A=B$.

Suppose the same $X$ diagonalizes both $A$ and $B$. They have the same eigenvectors in $A=X\Lambda_{1}X^{-1}$ and $B=X\Lambda_{2}X^{-1}$. Prove that $AB=BA$.

29 (a) If $A=\begin{bmatrix}a&b\\0&d\end{bmatrix}$ then the determinant of $A-\lambda I$ is $(\lambda-a)(\lambda-d)$. Check the “Cayley-Hamilton Theorem” that $(A-aI)(A-dI)=zero$ matrix.

(b) Test the Cayley-Hamilton Theorem on Fibonacci's $A=\begin{bmatrix}\frac{1}{2}\\\frac{1}{2}\end{bmatrix}$. The theorem predicts that $A^{2}-A-I=0$, since the polynomial $\det(A-\lambda I)$ is $\lambda^{2}-\lambda-1$.

30 Substitute $A=X\Lambda X^{-1}$ into the product $(A-\lambda_{1}I)(A-\lambda_{2}I)\cdots(A-\lambda_{n}I)$ and explain why this produces the zero matrix. We are substituting the matrix A for the number $\lambda$ in the polynomial $p(\lambda)=\det(A-\lambda I)$. The Cayley-Hamilton Theorem says that this product is always $p(A)=zero$ matrix, even if A is not diagonalizable.

<!-- page 256 -->

31 If $A=\begin{bmatrix}1&0\\0&2\end{bmatrix}$ and $AB=BA$, show that $B=\begin{bmatrix}a&b\\c&d\end{bmatrix}$ is also a diagonal matrix. $B$ has the same eigen _____ as $A$ but different eigen _____. These diagonal matrices $B$ form a two-dimensional subspace of matrix space. $AB-BA=0$ gives four equations for the unknowns $a,b,c,d$—find the rank of the 4 by 4 matrix.

32 The powers $A^{k}$ blow up if any $|\lambda_{i}|>1$ and $D^{k}$ approaches zero if all $|\lambda_{i}|<1$. Peter Lax gives these striking examples in his book Linear Algebra. Show $B^{4}=I$ and $C^{3}=-I$.

$$
A=\begin{bmatrix}3&2\\1&4\end{bmatrix}\qquad B=\begin{bmatrix}3&2\\-5&-3\end{bmatrix}\quad C=\begin{bmatrix}5&7\\-3&-4\end{bmatrix}\quad D=\begin{bmatrix}5&6.9\\-3&-4\end{bmatrix}
$$

$$
\|A^{1024}\|>10^{700}\quad B^{1024}=I\quad C^{1024}=-C\quad\|D^{1024}\|<10^{-78}
$$

# Challenge Problems

33 The nth power of rotation through $\theta$ is rotation through $n\theta$:

$$
A^{n}=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}^{n}=\begin{bmatrix}\cos n\theta&-\sin n\theta\\\sin n\theta&\cos n\theta\end{bmatrix}.
$$

Prove that neat formula by diagonalizing $A=X\Lambda X^{-1}$. The eigenvectors (columns of $X$) are $(1,i)$ and $(i,1)$. You need to know Euler's formula $e^{i\theta}=\cos\theta+i\sin\theta$.

34 The transpose of $A=X\Lambda X^{-1}$ is $A^{\mathrm{T}}=(X^{-1})^{\mathrm{T}}\Lambda X^{\mathrm{T}}$. The eigenvectors in $A^{\mathrm{T}}\boldsymbol{y}=\lambda\boldsymbol{y}$ are the columns of that matrix $(X^{-1})^{\mathrm{T}}$. They are often called left eigenvectors of $\boldsymbol{A}$, because $\boldsymbol{y}^{\mathrm{T}}A=\lambda\boldsymbol{y}^{\mathrm{T}}$. How do you multiply matrices to find this formula for $A?$

Sum of rank-1 matrices $A=X\Lambda X^{-1}=\lambda_{1}x_{1}y_{1}^{T}+\cdots+\lambda_{n}x_{n}y_{n}^{T}.$

The inverse of $A=\mathbf{eye}(n)+\mathbf{ones}(n)$ is $A^{-1}=\mathbf{eye}(n)+C*\mathbf{ones}(n)$. Multiply $AA^{-1}$ to find that number $C$ (depending on $n$).

Suppose $A_{1}$ and $A_{2}$ are $n$ by $n$ invertible matrices. What matrix $B$ shows that $A_{2}A_{1}=B(A_{1}A_{2})B^{-1}$? Then $A_{2}A_{1}$ is similar to $A_{1}A_{2}$: same eigenvalues.

# 37 When is a matrix A similar to its eigenvalue matrix $\Lambda$?

A and $\Lambda$ always have the same eigenvalues. But similarity requires a matrix $B$ with $A=B\Lambda B^{-1}$. Then $B$ is the _____ matrix and $A$ must have $n$ independent _____.

38 (Pavel Grinfeld) Without writing down any calculations, can you find the eigenvalues of this matrix? Can you find the power $A^{2023}$?

$$
A=\left[\begin{array}{l l l}{110}&{55}&{-164}\\ {42}&{21}&{-62}\\ {88}&{44}&{-131}\end{array}\right].
$$

<!-- page 257 -->

# 6.3 Symmetric Positive Definite Matrices

A symmetric matrix $S$ has $n$ real eigenvalues $\lambda_{i}$ and $n$ orthonormal eigenvectors $q_{i}$.

2 $S$ is diagonalized by an orthogonal eigenvector matrix $Q$ $S=Q\Lambda Q^{-1}=Q\Lambda Q^{T}$

3A Positive definite $S$: all $\lambda>0$ and all pivots $>0$ and all upper left determinants $>0$.

3B The energy test is $x^{\mathrm{T}}Sx>0$ for all $x\neq0$. Then $S=A^{\mathrm{T}}A$ with independent columns in $A$.

4 Positive semidefinite allows $\lambda=0$, pivot = 0, determinant = 0, energy $x^{\mathrm{T}}Sx=0$, any A.

Symmetric matrices $S=S^{\mathrm{T}}$ deserve all the attention they get. Looking at their eigenvalues and eigenvectors, you see why they are special :

1 All $n$ eigenvalues $\lambda$ of a symmetric matrix $S$ are real numbers.

2 The $n$ eigenvectors $q$ can be chosen orthogonal (perpendicular to each other).

The identity matrix $S=I$ is an extreme case. All its eigenvalues are $\lambda=1$. Every nonzero vector $x$ is an eigenvector: $Ix=1x$. This shows why we wrote “can be chosen” in Property 2 above. Repeated eigenvalues like $\lambda_{1}=\lambda_{2}=1$ give a choice of eigenvectors. We can choose them to be orthogonal. We can rescale them to be unit vectors (length 1).

Then those eigenvectors $q_{1},\ldots,q_{n}$ are not just orthogonal, they are orthonormal. The eigenvector matrix for $SQ=Q\Lambda$ has $Q^{T}Q=I$.

$$
q_{i}^{\mathrm{T}}q_{j}=\begin{cases}0&i\neq j\\1&i=j\end{cases}\quad\text{leads to }\left[\begin{array}{c|c c c}—&q_{1}^{\mathrm{T}}&—\\:&\\—&q_{n}^{\mathrm{T}}&—\end{array}\right]\left[\begin{array}{c|c c c}1&0&\cdot&0\\0&1&0&\cdot\\\cdot&0&1&0\\0&\cdot&0&1\end{array}\right]=\left[\begin{array}{c c c c}1&0&\cdot&0\\0&1&0&\cdot\\\cdot&0&1&0\\0&\cdot&0&1\end{array}\right]
$$

We write $Q$ instead of $X$ for the eigenvector matrix of $S$, to emphasize that these eigenvectors are orthonormal: $Q^{\mathrm{T}}Q=I$ and $Q^{\mathrm{T}}=Q^{-1}$. This eigenvector matrix is an orthogonal matrix. The usual $A=X\Lambda X^{-1}$ becomes $S=Q\Lambda Q^{\mathrm{T}}$:

Spectral Theorem Every real symmetric matrix $S$ has the form $S=Q\Lambda Q^{\mathrm{T}}$.

Every matrix of that form is symmetric : Transpose $Q\Lambda Q^{\mathrm{T}}$ to get $Q^{\mathrm{TT}}\Lambda^{\mathrm{T}}Q^{\mathrm{T}}=Q\Lambda Q^{\mathrm{T}}$.

# Quick Proofs : Orthogonal Eigenvectors and Real Eigenvalues

Suppose first that $Sx=\lambda x$ and $Sy=0y$. The symmetric matrix $S$ has a nonzero eigenvalue $\lambda$ and a zero eigenvalue. Then $y$ is in the nullspace of $S$ and $x$ is in the column space of $S$ ($x=Sx/\lambda$ is a combination of the columns of $S$). But $S$ is symmetric: column space = row space ! Since the row space and nullspace are always orthogonal, we have proved that the eigenvector $x$ is orthogonal to the eigenvector $y$.

<!-- page 258 -->

When that second eigenvalue is not zero, we have $S\boldsymbol{y}=\alpha\boldsymbol{y}$. In this case we look at the matrix $S-\alpha I$. Then $(S-\alpha I)\boldsymbol{y}=0\boldsymbol{y}$ and $(S-\alpha I)\boldsymbol{x}=(\lambda-\alpha)\boldsymbol{x}$ with $\lambda-\alpha\neq0$. Now $\boldsymbol{y}$ is in the nullspace and $\boldsymbol{x}$ is in the column space (= row space!) of $S-\alpha I$. So $\boldsymbol{y}^{\mathrm{T}}\boldsymbol{x}=0$: Orthogonal eigenvectors of $S$ whenever the eigenvalues are different.

Note on complex numbers That proof of orthogonality assumed real eigenvalues and eigenvectors of $S$. To prove this, suppose they could involve complex numbers. Multiply $Sx=\lambda x$ by the complex conjugate vector $\overline{x}^{\mathrm{T}}$ (every $i$ changes to $-i$). That gives $\overline{x}^{\mathrm{T}}Sx=\lambda\overline{x}^{\mathrm{T}}x$. When we show that $\overline{x}^{\mathrm{T}}x$ and $\overline{x}^{\mathrm{T}}Sx$ are real, we see that $\lambda$ is real.

I would like to leave complex numbers and complex matrices for the next section 6.4. The rules and the matrices are important. But positive definite matrices are so beautiful, and they connect to so many ideas in linear algebra, that they deserve to come first.

# Positive Definite Matrices

We are working with real symmetric matrices $S=S^{\mathrm{T}}$. All their eigenvalues are real. Some of those symmetric matrices (not all) have an additional powerful property. Here is that important property, which puts $S$ at the center of applied mathematics.

# Test 1

# A positive definite matrix $S$ has all positive eigenvalues

We would like to check for positive eigenvalues without computing those numbers $\lambda$. You will see four more tests for positive definite matrices, after these five examples.

1 $S=\begin{bmatrix}2&0\\0&6\end{bmatrix}$ is positive definite. Its eigenvalues 2 and 6 are both positive
2 $S=Q\begin{bmatrix}2&0\\0&6\end{bmatrix}Q^{T}$ is positive definite if $Q^{T}=Q^{-1}$: same $\lambda=2$ and 6
3 $S=C\begin{bmatrix}2&0\\0&6\end{bmatrix}C^{T}$ is positive definite if C is invertible (energy test)
4 $S=\begin{bmatrix}a&b\\b&c\end{bmatrix}$ is positive definite when $a>0$ and $ac>b^{2}$ (det test)
5 $S=\begin{bmatrix}2&0\\0&0\end{bmatrix}$ is only positive semidefinite. It has all $\lambda\geq0$ but not $\lambda>0$
Try Test 1 on these examples: No, No, Yes. The other four tests may give faster answers.

$$
S=\left[\begin{array}{l l}1&2\\2&1\end{array}\right]
$$

$$
S=\boldsymbol{v}\boldsymbol{v}^{\mathrm{T}}(\mathrm{rank~1})
$$

$$
S=\left[\begin{array}{l l l}2&1&0\\1&2&1\\0&1&2\end{array}\right]
$$

$$
\lambda=3and-1
$$

$$
\lambda=||\boldsymbol{v}||^{2}\text{ and }0
$$

$$
\lambda=2,2-\sqrt{2},2+\sqrt{2}
$$

<!-- page 259 -->

# The Energy-based Definition : Test 2

May I bring forward the most important idea about positive definite matrices? This new approach doesn't directly involve eigenvalues, but it turns out to be a perfect test for $\lambda>0$. This is a good definition of positive definite matrices: Test 2 is the energy test.

$S$ is positive definite if the energy $x^{\mathrm{T}}Sx$ is positive for all vectors $x\neq0$

(1)

Of course $S=I$ is positive definite: All $\lambda_{i}=1$. The energy $x^{\mathrm{T}}Ix=x^{\mathrm{T}}x$ is positive if $x\neq0$. Let me show you the energy in a 2 by 2 matrix. It depends on $x=(x_{1},x_{2})$.

Energy $\boldsymbol{x}^{\mathrm{T}}\boldsymbol{S}\boldsymbol{x}=\left[x_{1}\quad x_{2}\right]\left[2\quad4\quad4\quad9\right]\left[x_{1}\quad x_{2}\right]=2\boldsymbol{x}_{1}^{2}+8\boldsymbol{x}_{1}\boldsymbol{x}_{2}+9\boldsymbol{x}_{2}^{2}$

Is this positive for every $\boldsymbol{x}=(x_{1},x_{2})$ except $(0,0)$? Yes, it is a sum of two squares:

$$
\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}=2x_{1}^{2}+8x_{1}x_{2}+9x_{2}^{2}=2(x_{1}+2x_{2})^{2}+x_{2}^{2}=\text{positive energy.}
$$

We must connect positive energy $\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}>0$ to positive eigenvalues $\lambda>0$:

If $Sx=\lambda x$ then $x^{\mathrm{T}}Sx=\lambda x^{\mathrm{T}}x$. So $\lambda>0$ leads to energy $x^{\mathrm{T}}Sx>0$.

That line tested $x^{\mathrm{T}}Sx$ for each separate eigenvector $x$. But more is true. If every eigenvector has positive energy, then all nonzero vectors $x$ have positive energy:
If $x^{\mathrm{T}}Sx>0$ for the eigenvectors of $S$, then $x^{\mathrm{T}}Sx>0$ for every nonzero vector $x$.
Here is the reason. Every $x$ is a combination $c_{1}x_{1}+\cdots+c_{n}x_{n}$ of the eigenvectors. Those eigenvectors can be chosen orthogonal because $S$ is symmetric. We will now show: $x^{\mathrm{T}}Sx$ is a positive combination of the energies $\lambda_{k}x_{k}^{\mathrm{T}}x_{k}>0$ in the separate eigenvectors.

$$
\begin{aligned}\boldsymbol{x}^{\text{T}}S\boldsymbol{x}&=(c_{1}\boldsymbol{x}_{1}^{\text{T}}+\cdots+c_{n}\boldsymbol{x}_{n}^{\text{T}})S(c_{1}\boldsymbol{x}_{1}+\cdots+c_{n}\boldsymbol{x}_{n})\\&=(c_{1}\boldsymbol{x}_{1}^{\text{T}}+\cdots+c_{n}\boldsymbol{x}_{n}^{\text{T}})(c_{1}\lambda_{1}\boldsymbol{x}_{1}+\cdots+c_{n}\lambda_{n}\boldsymbol{x}_{n})\\&=c_{1}^{2}\boldsymbol{\lambda}_{1}\boldsymbol{x}_{1}^{\text{T}}\boldsymbol{x}_{1}+\cdots+c_{n}^{2}\boldsymbol{\lambda}_{n}\boldsymbol{x}_{n}^{\text{T}}\boldsymbol{x}_{n}>\boldsymbol{0}\text{ if every }\boldsymbol{\lambda}_{i}>\boldsymbol{0}.\end{aligned}
$$

From line 2 to line 3 we used the orthogonality of the eigenvectors of $S$: $\boldsymbol{x}_{i}^{\mathrm{T}}\boldsymbol{x}_{j}=0$. Here is a typical use for the energy test, without knowing any eigenvalues or eigenvectors.

If $S_{1}$ and $S_{2}$ are symmetric positive definite, so is $S_{1}+S_{2}$

Proof by adding energies : $\boldsymbol{x}^{\mathrm{T}}(S_{1}+S_{2})\boldsymbol{x}=\boldsymbol{x}^{\mathrm{T}}S_{1}\boldsymbol{x}+\boldsymbol{x}^{\mathrm{T}}S_{2}\boldsymbol{x}>\boldsymbol{0}+\boldsymbol{0}$

Proof by adding energies : $x^{\mathrm{T}}(S_{1}+S_{2})x=x^{\mathrm{T}}S_{1}x+x^{\mathrm{T}}S_{2}x>0+0$
The eigenvalues and eigenvectors of $S_{1}+S_{2}$ are not easy to find. The energies just add.

<!-- page 260 -->

# Three More Equivalent Tests

So far we have tests 1 and 2: positive eigenvalues and positive energy. That energy test quickly produces three more useful tests (and probably others, but we stop with three):

Test 3 $S=A^{T}A$ for some matrix $A$ with independent columns
Test 4 All the leading determinants $D_{1},D_{2},\ldots,D_{n}$ of $S$ are positive
Test 5 All the pivots of $S$ (coming from elimination) are positive

Test 3 applies to $S=A^{T}A$. That matrix is symmetric: $(A^{T}A)^{T}=A^{T}A^{TT}=A^{T}A$. Why must columns of $A$ be independent in this test? Connect $A^{T}A$ to the energy test:

$$
S=A^{\mathrm{T}}A\quad\quad\mathbf{Energy}=x^{\mathrm{T}}Sx=x^{\mathrm{T}}A^{\mathrm{T}}Ax=(Ax)^{\mathrm{T}}(Ax)=||Ax||^{2}.\tag{2}
$$

The energy is the length squared of the vector $Ax$. This energy is positive provided $Ax$ is not the zero vector. To assure $Ax\neq0$ when $x\neq0$, the columns of $A$ must be independent. In this 2 by 3 example, $A$ has dependent columns. Now $S=A^{T}A$ has rank 2, not 3.

$$
S=A^{T}A=\begin{bmatrix}1&1\\1&2\\1&3\end{bmatrix}\begin{bmatrix}1&1&1\\1&2&3\end{bmatrix}=\begin{bmatrix}2&3&4\\3&5&7\\4&7&10\end{bmatrix}\begin{array}{l}S\text{ is not positive definite.}\\\text{It is positive semi}\\\text{definite.}\\\boldsymbol{x}^{\text{T}}S\boldsymbol{x}=||A\boldsymbol{x}||^{2}\geq0\end{array}
$$

This $A$ has column $1+\text{column }3=2$ (column 2). Then $\boldsymbol{x}=(1,-2,1)$ has zero energy. It is an eigenvector of $A^{\text{T}}A$ with $\lambda=0$. This $S=A^{\text{T}}A$ is only positive semidefinite, because the energy $\boldsymbol{x}^{\text{T}}S\boldsymbol{x}$ and the eigenvalues of $S$ touch zero.

Equation (2) says that $S=A^{T}A$ is at least semidefinite: $x^{T}Sx=||Ax||^{2}$ is never negative. Semidefinite allows energy / eigenvalues / determinants / pivots of $S$ to be zero.

# Determinant Test and Pivot Test

The determinant test is the fastest for a small matrix. I will mark the four “leading determinants” $D_{1}$, $D_{2}$, $D_{3}$, $D_{4}$ in this 4 by 4 symmetric second difference matrix.

Test 4 $S=\left[\begin{array}{rrr|r|r|r|r}\underline{2}&-1&&&\\-1&2&-1&&&\\\underline{-1}&2&-1&\\\hline&-1&2&\end{array}\right]$ has 1st determinant $D_{1}=2>0$ 2nd determinant $D_{2}=3>0$ 3rd determinant $D_{3}=4>0$ 4th determinant $D_{4}=5>0$

The determinant test is here passed ! The energy $x^{\mathrm{T}}Sx$ must be positive. Eigenvalues too. Leading determinants are closely related to pivots (the numbers on the diagonal after elimination). Here the first pivot is 2. The second pivot $\frac{3}{2}$ appears when $\frac{1}{2}$(row 1) is added to row 2. The third pivot $\frac{4}{3}$ appears when $\frac{2}{3}$(new row 2) is added to row 3. Those fractions $\frac{2}{1},\frac{3}{2},\frac{4}{3}$ are ratios of determinants ! The last pivot is $\frac{5}{4}$. Always a ratio.

The $k$th pivot equals the ratio $\frac{D_{k}}{D_{k-1}}$ of the leading determinants (sizes $k$ and $k-1$)

So Test 5 is passed (next page) exactly when Test 4 is passed. The pivots are positive.

<!-- page 261 -->

# Test 4 The leading determinants are all positive Test 5 The pivots are positive

I can quickly connect these tests 4 and 5 to the third test $S=A^{T}A$. In fact elimination on $S$ produces an important choice of $A$. Remember that elimination = triangular factorization ($S=LU$). Up to now $L$ has had 1's on its diagonal and $U$ contained the pivots. But with symmetric matrices we can balance $S$ as $LDL^{T}$:

$$
\left[\begin{array}{r r r}2&-1&0\\-1&2&-1\\0&-1&2\end{array}\right]=\left[\begin{array}{r r r}1&&\\-\frac{1}{2}&1&\\0&-\frac{2}{3}&1\end{array}\right]\left[\begin{array}{r r r}2&-1&0\\&\frac{3}{2}&-1\\&&\frac{4}{3}\end{array}\right]\quad\text{This is }S=LU\tag{3}
$$

Put pivots into $D$ for Test 5 $\left[\begin{array}{ccc}1&&\\-\frac{1}{2}&1&\\0&-\frac{2}{3}&1\end{array}\right]\left[\begin{array}{ccc}2&&\\&\frac{3}{2}&\\&&\frac{4}{3}\end{array}\right]\left[\begin{array}{ccc}1&-\frac{1}{2}&0\\&1&-\frac{2}{3}\\&&1\end{array}\right]\quad S=LDL^{T}$ (4)

Share those pivots between $A^{T}$ and $A$ for Test 3 $\left[\begin{array}{ccc}\sqrt{2} & & \\-\sqrt{\frac{1}{2}} & \sqrt{\frac{3}{2}} & \\0 & -\sqrt{\frac{2}{3}} & \sqrt{\frac{4}{3}}\end{array}\right]\left[\begin{array}{ccc}\sqrt{2} & -\sqrt{\frac{1}{2}} & 0 \\& \sqrt{\frac{3}{2}} & -\sqrt{\frac{2}{3}} \\& & \sqrt{\frac{4}{3}}\end{array}\right]=A^{T}A$ (5)

I am sorry about those square roots—but the pattern $S=A^{T}A$ is a success: $A=\sqrt{D}L^{T}$.

Elimination factors every positive definite $S$ into $A^{T}A$ ($A$ is upper triangular)

(5) is the Cholesky factorization $S=A^{\mathrm{T}}A$ with $\sqrt{\mathrm{pivots}}$ on the main diagonal of $A$.

To apply the $S=A^{T}A$ test when $S$ is positive definite, we must find at least one possible $A$. There are many choices for $A$, including (1) symmetric and (2) triangular.

1 If $S=Q\Lambda Q^{\mathrm{T}}$, take square roots of those eigenvalues. $A=Q\sqrt{\Lambda}Q^{\mathrm{T}}=A^{\mathrm{T}}$ has $S=A^{\mathrm{T}}A$.

2 If $S=LU=LDL^{\mathrm{T}}$ with positive pivots in $D$, then $S=(L\sqrt{D})(\sqrt{D}L^{\mathrm{T}})=A^{\mathrm{T}}A$.

Summary The 5 tests for positive definiteness of $S=S^{T}$ involve 5 different parts of linear algebra—pivots, determinants, eigenvalues, $S=A^{T}A$, and energy. Each test gives a complete answer by itself: positive definite or semidefinite or neither.

Positive energy $x^{\text{T}}Sx>0$ is the best definition. It connects them all.

When $S$ is a symmetric positive definite 2 by 2 matrix, here are four of the tests :

$$
S=\begin{bmatrix}a&b\\b&c\end{bmatrix}\quad\text{determinants }a>0,ac-b^{2}>0\quad\text{pivots }a>0,(ac-b^{2})/a>0\quad\text{eigenvalues }\lambda_{1}>0,\lambda_{2}>0\quad\text{energy }ax^{2}+2bxy+cy^{2}>0
$$

<!-- page 262 -->

![](../images/dddbe893a4a2c2cca983a71e.png)

This page analyzes two examples : $S$ is definite, $T$ is semidefinite.

$S=\begin{bmatrix}9&3\\3&3\end{bmatrix}$ Positive Definite Review

Determinants 9 and 18

Pivots 9 and 2 (invertible matrix)

$$
\text{Energy }9x^{2}+6xy+3y^{2}=(3x+y)^{2}+2y^{2}
$$

Trace 12, Det 18, $\lambda^{2}-12\lambda+18=0$

Eigenvalues $\lambda_{1}=6+3\sqrt{2}$ and $\lambda_{2}=6-3\sqrt{2}$

Eigenvectors $\left[\begin{array}{c}1\\\sqrt{2}-1\end{array}\right]$ and $\left[-1\\\sqrt{2}+1\right]$

$$
\begin{aligned}S=LDL^{\text{T}}&=\begin{bmatrix}1&0\\\frac{1}{3}&1\end{bmatrix}\begin{bmatrix}9&0\\0&2\end{bmatrix}\begin{bmatrix}1&\frac{1}{3}\\0&1\end{bmatrix}\\&=\begin{bmatrix}3&0\\1&\sqrt{2}\end{bmatrix}\begin{bmatrix}3&1\\0&\sqrt{2}\end{bmatrix}=A^{\text{T}}A\end{aligned}
$$

The graph of energy $E(x,y)$ is a bowl $E(x,y)$ is a strictly convex function Cross-section $E=1$ is an ellipse

Axes of the ellipse along eigenvectors of $S$

Energy $E$ has its minimum at a point

![](../images/6fc15f24d09123a07ab85d1c.png)

$T=\begin{bmatrix}9&3\\3&1\end{bmatrix}$ Positive Semidefinite

Determinants 9 and 0

Pivots 9 and 0 (no inverse)

$$
\text{Energy }9x^{2}+6xy+y^{2}=(3x+y)^{2}\geq0
$$

Trace 10, Det 0, $\lambda^{2}-10\lambda=0$

Eigenvalues $\lambda_{1}=10$ and $\lambda_{2}=0$

Eigenvectors $\begin{bmatrix}3\\1\end{bmatrix}$ and $\begin{bmatrix}-1\\3\end{bmatrix}$

$$
\begin{array}{r}{\boldsymbol{T}=\boldsymbol{L}\boldsymbol{D}\boldsymbol{L}^{\mathbf{T}}=\left[\begin{array}{ll}{1}&{0}\\ {\frac{1}{3}}&{1}\end{array}\right]\left[\begin{array}{ll}{\boldsymbol{9}}&{0}\\ {0}&{\boldsymbol{0}}\end{array}\right]\left[\begin{array}{ll}{1}&{\frac{1}{3}}\\ {0}&{0}\end{array}\right]\\ {=\left[\begin{array}{ll}{3}&{0}\\ {1}&{0}\end{array}\right]\left[\begin{array}{ll}{3}&{1}\\ {0}&{0}\end{array}\right]=\boldsymbol{A}^{\mathbf{T}}\boldsymbol{A}}\end{array}
$$

The graph of energy $E(x,y)$ is a valley $E(x,y)$ is a convex function

Cross-section $E=1$ is a band $3x+y=\pm1$

Axes of the band along eigenvectors of $T$

![](../images/5bab0eb035e3121687755b7c.png)

<!-- page 263 -->

# Positive Definite Matrices and Minimum Problems

This page is about functions of a vector $x$. Start with the energy $E$:

Energy $E=x^{\mathrm{T}}Sx$

$$
\left[\begin{array}{l l}x&y\end{array}\right]\left[\begin{array}{l l}5&4\\4&5\end{array}\right]\left[\begin{array}{l}x\\y\end{array}\right]=5x^{2}+8xy+5y^{2}>0
$$

The graph of that energy function $E(x,y)$ is a bowl opening upwards. The bottom point of the bowl has energy $E=0$ when $x=y=0$. This connects minimum problems in calculus with positive definite matrices in linear algebra.

For the best minimization problems, the function $f(\boldsymbol{x})$ is strictly convex—the bowl curves upwards. The matrix of second derivatives (partial derivatives) is positive definite at all points. We are in 3 or more dimensions, but linear algebra identifies the crucial properties of the second derivative matrix $S$.

![](../images/15562049bea898cae82cd058.png)

The second derivatives of the

For an ordinary function $f(x)$ of one variable $x$, the test for a minimum at $x_{0}$ is famous :

Minimum at $x_{0}$ First derivative is zero $\frac{df}{dx}=0$ Second derivative is positive is positive $\frac{d^{2}f}{dx^{2}}>0$

For $f(x,y)$ with two variables, the second derivatives go into a matrix : positive definite !

Minimum $\frac{\partial f}{\partial x}=\frac{\partial f}{\partial y}=0$ and $S=\begin{bmatrix}\partial^{2}f/\partial x^{2}&\partial^{2}f/\partial x\partial y\\\partial^{2}f/\partial x\partial y&\partial^{2}f/\partial y^{2}\end{bmatrix}$ is positive definite at $x_{0},y_{0}$

The graph of $z=f(x,y)$ is flat at that point $x_{0},y_{0}$ because $\partial f/\partial x=\partial f/\partial y=0$. The graph goes upwards because the second derivative matrix S is positive definite. So we have a minimum point of the function $f(x,y)$. Similarly for $f(x,y,z)$.

Example We know that $E=x^{2}+y^{2}$ has its minimum at $x=y=0$. What about $f=e^{x^2+y^2}$?

$$
\begin{array}{l}\partial f/\partial x=2xe^{x^2+y^2}\\\partial f/\partial y=2ye^{x^2+y^2}\end{array}\qquad S=\begin{array}{l}\text{second}\\\text{derivatives}\end{array}\begin{bmatrix}f_{xx}&f_{xy}\\f_{yx}&f_{yy}\end{bmatrix}=\begin{bmatrix}2+4x^{2}&4xy\\4xy&2+4y^{2}\end{bmatrix}e^{x^2+y^2}
$$

That matrix $S$ is positive definite for every $x$ and $y$ ! Such a function $f$ is strictly convex.

<!-- page 264 -->

# Positive Semidefinite Matrices

Often we are at the edge of positive definiteness. The determinant is zero. The smallest eigenvalue is $\lambda=0$. The energy in its eigenvector is $x^{\mathrm{T}}Sx=x^{\mathrm{T}}0x=0$. These matrices on the edge are “positive semidefinite”. Here are two examples (not invertible):

$S=\begin{bmatrix}1&2\\2&4\end{bmatrix}$ and $T=\begin{bmatrix}2&-1&-1\\-1&2&-1\\-1&-1&2\end{bmatrix}$ are positive semidefinite but not positive definite

S has eigenvalues 5 and 0. Its trace is $1+4=5$. Its upper left determinants are 1 and 0. The rank of S is only 1. This matrix S factors into $A^{T}A$ with dependent columns in A :

Dependent columns in A Positive semidefinite S

$$
\begin{bmatrix}1&2\\2&4\end{bmatrix}=\begin{bmatrix}1&0\\2&0\end{bmatrix}\begin{bmatrix}1&2\\0&0\end{bmatrix}=A^{\text{T}}A.
$$

If 4 is increased by any small number, the matrix $S$ will become positive definite.

The cyclic $T$ also has zero determinant. The eigenvector $\boldsymbol{x}=(1,1,1)$ has $T\boldsymbol{x}=\boldsymbol{0}$ and energy $\boldsymbol{x}^{\mathrm{T}}T\boldsymbol{x}=0$. Vectors $\boldsymbol{x}$ in all other directions do give positive energy.

$$
\begin{bmatrix}2&-1&-1\\-1&2&-1\\-1&-1&2\end{bmatrix}=\begin{bmatrix}1&-1&0\\0&1&-1\\-1&0&1\end{bmatrix}\begin{bmatrix}1&0&-1\\-1&1&0\\0&-1&1\end{bmatrix}.
$$

Positive semidefinite matrices have all $\lambda\geq0$ and all $x^{\mathrm{T}}Sx\geq0$. Those weak inequalities ($\geq$ instead of $>$) include positive definite $S$ along with the singular matrices at the edge. If $S$ is positive semidefinite, so is every matrix $A^{\mathrm{T}}SA$:

If $x^{\mathrm{T}}Sx\geq0$ for every vector $x$, then $(Ax)^{\mathrm{T}}S(Ax)\geq0$ for every $x$.

We can tighten this proof to show when $A^{\mathrm{T}}SA$ is actually positive definite. But we have to guarantee that $Ax$ is not the zero vector—to be sure that $(Ax)^{\mathrm{T}}S(Ax)$ is not zero.

Suppose $\boldsymbol{x}^{\top}S\boldsymbol{x}>0$ and $A\boldsymbol{x}\neq0$ whenever $\boldsymbol{x}$ is not zero. Then $A^{\top}SA$ is positive definite.

Again we use the energy test. For every $x\neq0$ we have $Ax\neq0$. The energy in $Ax$ is strictly positive: $(Ax)^{\mathrm{T}}S(Ax)>0$. The matrix $A^{\mathrm{T}}SA$ is called “congruent” to $S$.

$A^{T}SA$ is important in applied mathematics. We want to be sure it is positive definite (not just semidefinite). Then the equations $A^{T}SAx=f$ in engineering can be solved.

Here is an extension called the Law of Inertia.

[^17]: If $S^{\mathrm{T}}=S$ has $P$ positive eigenvalues and $N$ negative eigenvalues and $Z$ zero eigenvalues, then the same is true for $A^{\mathrm{T}}SA$—provided $A$ is invertible.

<!-- page 265 -->

The Ellipse $ax^{2}+2bxy+cy^{2}=1$

Think of a tilted ellipse $x^{\mathrm{T}}Sx=1$. Its center is $(0,0)$, as in Figure 6.3a. Turn it to line up with the coordinate axes ($X$ and $Y$ axes). That is Figure 6.3b. These two pictures show the geometry behind the eigenvalues in $\Lambda$ and the eigenvectors of $S$ in $Q$. The eigenvector matrix $Q$ lines up with the ellipse.

The tilted ellipse has $\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}=1$. The lined-up ellipse has $\boldsymbol{X}^{\mathrm{T}}\boldsymbol{\Lambda}\boldsymbol{X}=1$ with $\boldsymbol{X}=Q^{\mathrm{T}}\boldsymbol{x}$.

Example 1 Find the axes of this tilted ellipse $5x^{2}+8xy+5y^{2}=1$.

Solution Start with the positive definite matrix $S$ that matches this equation:

The equation is $\begin{bmatrix}x&y\end{bmatrix}\begin{bmatrix}5&4\\4&5\end{bmatrix}\begin{bmatrix}x\\y\end{bmatrix}=1$. The matrix is $S=\begin{bmatrix}5&4\\4&5\end{bmatrix}$.

The eigenvectors are $\begin{bmatrix}1\\1\end{bmatrix}$ and $\begin{bmatrix}1\\-1\end{bmatrix}$. Divide by $\sqrt{2}$ for unit vectors. Then $S=Q\Lambda Q^{\mathrm{T}}$:

Eigenvectors in $Q$ Eigenvalues 9 and 1
$\begin{bmatrix}5&4\\4&5\end{bmatrix}=\frac{1}{\sqrt{2}}\begin{bmatrix}1&1\\1&-1\end{bmatrix}\begin{bmatrix}9&0\\0&1\end{bmatrix}\frac{1}{\sqrt{2}}\begin{bmatrix}1&1\\1&-1\end{bmatrix}.$

Now multiply by $\begin{bmatrix}x&y\end{bmatrix}$ on the left and $\begin{bmatrix}x\\y\end{bmatrix}$ on the right to get $\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}=(\boldsymbol{x}^{\mathrm{T}}Q)\Lambda(Q^{\mathrm{T}}\boldsymbol{x})$:

$$
x^{\mathrm{T}}Sx=\text{sum of squares}\quad5x^{2}+8xy+5y^{2}=9\left(\frac{x+y}{\sqrt{2}}\right)^{2}+1\left(\frac{x-y}{\sqrt{2}}\right)^{2}.\tag{6}
$$

The coefficients are the eigenvalues 9 and 1 from $\Lambda$. Inside the squares are the eigenvectors $q_{1}=(1,1)/\sqrt{2}$ and $q_{2}=(1,-1)/\sqrt{2}$.

The axes of the tilted ellipse point along those eigenvectors. This explains why $S=Q\Lambda Q^{\mathrm{T}}$ is called the “principal axis theorem”—it displays the axes. Not only the axis directions (from the eigenvectors) but also the axis lengths (from the eigenvalues).

To see it all, use capital letters for the new coordinates that line up the ellipse :

Lined up $\frac{x+y}{\sqrt{2}}=X$ and $\frac{x-y}{\sqrt{2}}=Y$ and $9X^{2}+Y^{2}=1$.

The largest value of $X^{2}$ is 1/9. The endpoint of the shorter axis has X = 1/3 and Y = 0. Notice: The bigger eigenvalue $\lambda_{1}$ gives the shorter axis, of half-length $1/\sqrt{\lambda_{1}}=1/3$. The smaller eigenvalue $\lambda_{2}=1$ gives the greater length $1/\sqrt{\lambda_{2}}=1$.

In the $xy$ system, the axes are along the eigenvectors of $S$. In the $XY$ system, the axes are along the eigenvectors of $\Lambda$—the coordinate axes. All comes from $S=Q\Lambda Q^{\mathrm{T}}$.

<!-- page 266 -->

![](../images/2dc0d125320b80b8f3966d9c.png)

*Figure 6.3: The ellipse $x^{\mathrm{T}}Sx=5x^{2}+8xy+5y^{2}=1$. Lined up it is $9X^{2}+Y^{2}=1$.*

# Optimization and Machine Learning

This book will explain gradient descent to minimize $f(\boldsymbol{x})$. Each step to $\boldsymbol{x}_{k+1}$ takes the steepest direction at the current point $\boldsymbol{x}_{k}$. But that steepest direction changes as we descend. This is where calculus meets linear algebra, at the minimum point $\boldsymbol{x}^{*}$.

<table><tr><td>Calculus</td><td>The partial derivatives of $f$ are all zero at $x^{*}$: $\frac{\partial f}{\partial x_{i}}=0$</td></tr><tr><td>Linear algebra</td><td>The matrix $S$ of second derivatives $\frac{\partial^{2}f}{\partial x_{i}\partial x_{j}}$ is positive definite</td></tr></table>

If $S$ is positive definite (or semidefinite) at all points $x=(x_{1},\ldots,x_{n})$, then the function $f(x)$ is convex. If the eigenvalues of $S$ stay above some positive number $\delta$, then $f(x)$ is strictly convex. These are the best functions to optimize. They have only one minimum, and gradient descent will find it. Please see Chapter 9.

Machine learning produces “loss functions” with hundreds of thousands of variables. They measure the error—which we minimize. But computing all the second derivatives is barely possible. We use first derivatives to tell us a direction to move—the error drops fastest in the steepest direction. Then we take another descent step in a new direction. This is the central computation in least squares and neural nets and deep learning.

The key to the great success of deep learning is the special form of the learning function $F(x,v)$. That is described in Chapter 10. The “training data” is in the vector $v$. The weights that decide the importance of that training data go into $x$. If the training is well done, then $F$ can identify new data $V$ that it has never seen.

<!-- page 267 -->

# All Symmetric Matrices are Diagonalizable

This section ends by returning to the proof of the (real) spectral theorem $S=Q\Lambda Q^{\mathrm{T}}$. Every real symmetric matrix $S$ can be diagonalized by a real orthogonal matrix $Q$.

When no eigenvalues of $A$ are repeated, the eigenvectors are sure to be independent. Then $A$ can be diagonalized. But a repeated eigenvalue can produce a shortage of eigenvectors. This sometimes happens for nonsymmetric matrices. It never happens for symmetric matrices. There are always enough eigenvectors to diagonalize $S=S^{T}$.

The proof comes from Schur's Theorem: Every real square matrix factors into $A=QTQ^{-1}=QTQ^{T}$ for some triangular matrix $T$. If $A$ is symmetric, then $T=Q^{T}AQ$ is also symmetric. But a symmetric triangular matrix $T$ is actually diagonal.

Thus Schur has found the diagonal matrix we want. Schur's theorem is proved on the website math.mit.edu/linearalgebra. Here we just note that if $A$ can be diagonalized ($A=X\Lambda X^{-1}$) then we can see that triangular matrix $T$. Use Gram-Schmidt from Section 4.4 to factor $X$ into $QR$: $R$ is triangular. Then

$$
A=X\Lambda X^{-1}=QR\Lambda R^{-1}Q^{-1}=QTQ^{-1}\quad\text{with triangular }T=R\Lambda R^{-1}.
$$

# WORKED EXAMPLES

6.3 A Test these symmetric matrices S and T for positive definiteness :

$$
S=\begin{bmatrix}2&-1&0\\-1&2&-1\\0&-1&2\end{bmatrix}\quad\text{and}\quad T=\begin{bmatrix}2&-1&c\\-1&2&-1\\c&-1&2\end{bmatrix}.
$$

Solution The pivots of $S$ are 2 and $\frac{3}{2}$ and $\frac{4}{3}$, all positive. Its upper left determinants are 2 and 3 and 4, all positive. The eigenvalues of $S$ are $2-\sqrt{2}$ and 2 and $2+\sqrt{2}$, all positive. That completes three tests. Any one test is decisive!

Eigenvalues give the symmetric choice $A=Q\sqrt{\Lambda}Q^{T}$. This succeeds because $A^{T}A=Q\Lambda Q^{T}=S$. This also shows that the $-1,2,-1$ matrix $S$ is positive definite.

Three choices $A_{1}$, $A_{2}$, $A_{3}$ give three different ways to separate $S$ into $A^{T}A$:

$$
x^{\mathrm{T}}Sx=2x_{1}^{2}-2x_{1}x_{2}+2x_{2}^{2}-2x_{2}x_{3}+2x_{3}^{2}\quad\text{Rewrite with squares}
$$

$$
||A_{1}\boldsymbol{x}||^{2}=x_{1}^{2}+(x_{2}-x_{1})^{2}+(x_{3}-x_{2})^{2}+x_{3}^{2}\qquad\boldsymbol{S}=\boldsymbol{A_{1}^{T}}\boldsymbol{A_{1}}
$$

$$
||A_{2}\boldsymbol{x}||^{2}=2\big(x_{1}-\frac{1}{2}x_{2}\big)^{2}+\frac{3}{2}\big(x_{2}-\frac{2}{3}x_{3}\big)^{2}+\frac{4}{3}x_{3}^{2}\quad\boldsymbol{S}=\boldsymbol{L}\boldsymbol{D}\boldsymbol{L}^{\mathrm{T}}=\boldsymbol{A}_{2}^{\mathrm{T}}\boldsymbol{A}_{2}
$$

$$
||A_{3}\boldsymbol{x}||^{2}=\lambda_{1}(\boldsymbol{q}_{1}^{\mathrm{T}}\boldsymbol{x})^{2}+\lambda_{2}(\boldsymbol{q}_{2}^{\mathrm{T}}\boldsymbol{x})^{2}+\lambda_{3}(\boldsymbol{q}_{3}^{\mathrm{T}}\boldsymbol{x})^{2}\quad\boldsymbol{S}=\boldsymbol{Q}\boldsymbol{\Lambda}\boldsymbol{Q}^{\mathrm{T}}=\boldsymbol{A}_{3}^{\mathrm{T}}\boldsymbol{A}_{3}
$$

The determinant of $T$ reveals when that matrix is positive definite :

Test on $T$ $\det T=4+2c-2c^{2}=(1+c)(4-2c)$ must be positive.

At $c=-1$ and $c=2$ we get $\det T=0$. Between $c=-1$ and $c=2$ this matrix $T$ is positive definite. The corner entry $c=0$ in $S$ was safely between $-1$ and $2$.

<!-- page 268 -->

# Problem Set 6.3

1 Suppose $S=S^{T}$. When is $ASB$ also symmetric with the same eigenvalues as $S$?
(a) Transpose $ASB$ to see that it stays symmetric when $B=$ _____.
(b) $ASB$ is similar to $S$ (same eigenvalues) when $B=$ _____.
Put (a) and (b) together. The symmetric matrices similar to $S$ look like $(\_)S(\_)$.

2 For $S$ and $T$, find the eigenvalues and eigenvectors and the factors for $Q\Lambda Q^{T}$:

$$
S=\begin{bmatrix}2&2&2\\2&0&0\\2&0&0\end{bmatrix}\quad\text{and}\quad T=\begin{bmatrix}1&0&2\\0&-1&-2\\2&-2&0\end{bmatrix}.
$$

3 Find all orthogonal matrices that diagonalize $S=\begin{bmatrix}9&12\\12&16\end{bmatrix}$.

4 (a) Find a symmetric matrix $\begin{bmatrix}1&b\\b&1\end{bmatrix}$ that has a negative eigenvalue.
(b) How do you know it must have a negative pivot?
(c) How do you know it can’t have two negative eigenvalues?

5 If $C$ is symmetric prove that $A^{T}CA$ is also symmetric. (Transpose it.) When $A$ is 6 by 3, what are the shapes of $C$ and $A^{T}CA$?

6 Find an orthogonal matrix $Q$ that diagonalizes $S=\begin{bmatrix}-2&6\\6&7\end{bmatrix}$. What is $\Lambda$?
If $A^{3}=0$ then the eigenvalues of $A$ must be _____ . Give an example that has $A\neq0$. But if $A$ is symmetric, diagonalize it to prove that $A$ must be a zero matrix.

7 Write $S$ and $T$ in the form $\lambda_{1}x_{1}x_{1}^{T}+\lambda_{2}x_{2}x_{2}^{T}$ of the spectral theorem $Q\Lambda Q^{T}$:

$$
S=\begin{bmatrix}3&1\\1&3\end{bmatrix}\quad T=\begin{bmatrix}9&12\\12&16\end{bmatrix}\quad(\text{keep }\|\boldsymbol{x}_{1}\|=\|\boldsymbol{x}_{2}\|=1).
$$

8 Every 2 by 2 symmetric matrix is $\lambda_{1}x_{1}x_{1}^{\mathrm{T}}+\lambda_{2}x_{2}x_{2}^{\mathrm{T}}=\lambda_{1}P_{1}+\lambda_{2}P_{2}$. Explain $P_{1}+P_{2}=x_{1}x_{1}^{\mathrm{T}}+x_{2}x_{2}^{\mathrm{T}}=I$ from columns times rows of $Q$. Why is $P_{1}P_{2}=0$?
9 What are the eigenvalues of $A=\begin{bmatrix}0&b\\-b&0\end{bmatrix}$? Create a 4 by 4 antisymmetric matrix ($A^{\mathrm{T}}=-A$) and verify that all its eigenvalues are imaginary.

10 (Recommended) This matrix $M$ is antisymmetric and also _____. Then all its eigenvalues are pure imaginary and they also have $|\lambda|=1$. ($\|Mx\|=\|x\|$ for every $x$ so $\|\lambda x\|=\|x\|$ for eigenvectors.) Find all four eigenvalues from the trace of $M$:

$$
M=\frac{1}{\sqrt{3}}\begin{bmatrix}0&1&1&1\\-1&0&-1&1\\-1&1&0&-1\\-1&-1&1&0\end{bmatrix}\quad\text{can only have eigenvalues }i\text{ or }-i.
$$

<!-- page 269 -->

11 Show that this $A$ (symmetric but complex) has only one line of eigenvectors:

$$
A=\begin{bmatrix}i&1\\1&-i\end{bmatrix}$ is not even diagonalizable: eigenvalues $\lambda=0,0.
$$

$A^{T}=A$ is not such a special property for complex matrices. The good property is $\overline{A}^{T}=A$. Then all $\lambda$'s are real and the eigenvectors are orthogonal.

12 Find the eigenvector matrices $Q$ for $S$ and $X$ for $B$. Show that $X$ doesn't collapse at $d=1$, even though $\lambda=1$ is repeated. Are those eigenvectors perpendicular?

$$
S=\begin{bmatrix}0&d&0\\d&0&0\\0&0&1\end{bmatrix}\quad B=\begin{bmatrix}-d&0&1\\0&1&0\\0&0&d\end{bmatrix}\quad\text{have}\quad\lambda=1,d,-d.
$$

13 Write a 2 by 2 complex matrix with $\overline{S}^{\mathrm{T}}=S$ (a “Hermitian matrix”). Find $\lambda_{1}$ and $\lambda_{2}$ for your complex matrix. Check that $\overline{x}_{1}^{\mathrm{T}}x_{2}=0$ (this is complex orthogonality).

14 True (with reason) or false (with example).

(a) A matrix with $n$ real eigenvalues and $n$ real eigenvectors is symmetric.

(b) A matrix with $n$ real eigenvalues and $n$ orthonormal eigenvectors is symmetric.

(c) The inverse of an invertible symmetric matrix is symmetric.

(d) The eigenvector matrix $Q$ of a symmetric matrix is symmetric.

(e) The main diagonal of a positive definite matrix is all positive.

15 (A paradox for instructors) If $AA^{T}=A^{T}A$ then $A$ and $A^{T}$ share the same eigenvectors (true). $A$ and $A^{T}$ always share the same eigenvalues. Find the flaw in this conclusion: $A$ and $A^{T}$ must have the same $X$ and same $\Lambda$. Therefore $A$ equals $A^{T}$.

16 Are A and B invertible, orthogonal, projections, permutations, diagonalizable?

Which of these factorizations are possible : $LU$, $QR$, $X\Lambda X^{-1}$, $Q\Lambda Q^{T}$ ?

$$
A=\begin{bmatrix}0&0&1\\0&1&0\\1&0&0\end{bmatrix}\qquad B=\frac{1}{3}\begin{bmatrix}1&1&1\\1&1&1\\1&1&1\end{bmatrix}.
$$

17 What number $b$ in $A=\begin{bmatrix}2&b\\1&0\end{bmatrix}$ makes $A=Q\Lambda Q^{\mathrm{T}}$ possible? What number will make it impossible to diagonalize $A$? What number makes $A$ singular?

18 Find all 2 by 2 matrices that are orthogonal and also symmetric. Which two numbers can be eigenvalues of those two matrices?

19 This $A$ is nearly symmetric. But what is the angle between the eigenvectors?

$$
A=\begin{bmatrix}1&10^{-15}\\0&1+10^{-15}\end{bmatrix}\text{ has eigenvectors }\begin{bmatrix}1\\0\end{bmatrix}\text{ and }\begin{bmatrix}?\end{bmatrix}
$$

<!-- page 270 -->

If $\lambda_{\max}$ is the largest eigenvalue of a symmetric matrix $S$, no diagonal entry can be larger than $\lambda_{\max}$. What is the first entry $a_{11}$ of $S=Q\Lambda Q^{\mathrm{T}}$? Show why $a_{11}\leq\lambda_{\max}$.

21 Suppose $A^{T}=-A$ (real antisymmetric matrix). Explain these facts about A:

(a) $\boldsymbol{x}^{\mathrm{T}}A\boldsymbol{x}=0$ for every real vector $\boldsymbol{x}$.

(b) The eigenvalues of $A$ are pure imaginary.

(c) The determinant of $A$ is positive or zero (not negative).

For (a), multiply out an example of $x^{\mathrm{T}}Ax$ and watch terms cancel. Or reverse $x^{\mathrm{T}}(Ax)$ to $-(Ax)^{\mathrm{T}}x$. For (b), $Az=\lambda z$ leads to $\overline{z}^{\mathrm{T}}Az=\lambda\overline{z}^{\mathrm{T}}z=\lambda\|z\|^{2}$. Part (a) shows that $\overline{z}^{\mathrm{T}}Az=(x-iy)^{\mathrm{T}}A(x+iy)$ has zero real part. Then (b) helps with (c).

If $S$ is symmetric and all its eigenvalues are $\lambda=2$, how do you know that $S$ must be $2I$? Key point: Symmetry guarantees that $S=Q\Lambda Q^{\mathrm{T}}$. What is that $\Lambda$?

23 Which symmetric matrices $S$ are also orthogonal? Show why $S^{2}=I$. What are the possible eigenvalues $\lambda$? Then $S$ must be $Q\Lambda Q^{\mathrm{T}}$ for which $\Lambda$?

# Problems 24–49 are about tests for positive definiteness.

Suppose the 2 by 2 tests $a>0$ and $ac-b^{2}>0$ are passed by $S=\begin{bmatrix}a&b\\c&d\end{bmatrix}$.

(i) $\lambda_{1}$ and $\lambda_{2}$ have the same sign because their product $\lambda_{1}\lambda_{2}$ equals _____.

(i) That sign is positive because $\lambda_{1}+\lambda_{2}$ equals _____. So $\lambda_{1}>0$ and $\lambda_{2}>0$.

25 Which of $S_{1}$, $S_{2}$, $S_{3}$, $S_{4}$ has two positive eigenvalues? Use a test, don't compute $\lambda$'s. Also find an $\boldsymbol{x}$ so that $\boldsymbol{x}^{\mathrm{T}}S_{1}\boldsymbol{x}<0$, so $S_{1}$ is not positive definite.

$$
S_{1}=\begin{bmatrix}5&6\\6&7\end{bmatrix}\quad S_{2}=\begin{bmatrix}-1&-2\\-2&-5\end{bmatrix}\quad S_{3}=\begin{bmatrix}1&10\\10&100\end{bmatrix}\quad S_{4}=\begin{bmatrix}1&10\\10&101\end{bmatrix}.
$$

26 For which numbers $b$ and $c$ is positive definite? Factor $S$ into $LDL^{T}$.

$$
S=\begin{bmatrix}1&b\\b&9\end{bmatrix}\qquad S=\begin{bmatrix}2&4\\4&c\end{bmatrix}\qquad S=\begin{bmatrix}c&b\\b&c\end{bmatrix}.
$$

Write $f(x,y)=x^{2}+4xy+3y^{2}$ as a difference of squares and find a point $(x,y)$ where $f$ is negative. No minimum at $(0,0)$ even though $f$ has positive coefficients.

The function $f(x,y)=2xy$ certainly has a saddle point and not a minimum at $(0,0)$. What symmetric matrix $S$ produces $\begin{bmatrix}x&y\end{bmatrix}S\begin{bmatrix}x\\y\end{bmatrix}=2xy$? What are its eigenvalues?

29 Test to see if $A^{T}A$ is positive definite in each case: $A$ needs independent columns.

$$
A=\begin{bmatrix}1&2\\0&3\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&1\\1&2\\2&1\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&1&2\\1&2&1\end{bmatrix}.
$$

<!-- page 271 -->

30 Which 3 by 3 symmetric matrices $S$ and $T$ produce these quadratics?

$$
\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}=2(x_{1}^{2}+x_{2}^{2}+x_{3}^{2}-x_{1}x_{2}-x_{2}x_{3}).\quad\text{Why is }S\text{ positive definite?}
$$

$$
\boldsymbol{x}^{\text{T}}T\boldsymbol{x}=2(x_{1}^{2}+x_{2}^{2}+x_{3}^{2}-x_{1}x_{2}-x_{1}x_{3}-x_{2}x_{3}).\quad\text{Why is }T\text{ semidefinite?}
$$

31 Compute the three upper left determinants of $S$ to establish positive definiteness. Verify that their ratios give the second and third pivots in elimination.

$$
\mathbf{Pivots}=\mathbf{ratios\ of\ determinants}\qquad S=\begin{bmatrix}2&2&0\\2&5&3\\0&3&8\end{bmatrix}.
$$

32 For what numbers $c$ and $d$ are $S$ and $T$ positive definite? Test their 3 determinants:

$$
S=\begin{bmatrix}c&1&1\\1&c&1\\1&1&c\end{bmatrix}\quad\text{and}\quad T=\begin{bmatrix}1&2&3\\2&d&4\\3&4&5\end{bmatrix}.
$$

Find a matrix with $a>0$ and $c>0$ and $a+c>2b$ that has a negative eigenvalue.

If $S$ is positive definite then $S^{-1}$ is positive definite. Best proof: The eigenvalues of $S^{-1}$ are positive because _____. Can you use another test?

35 A positive definite matrix cannot have a zero (or even worse, a negative number) on its main diagonal. Show that this matrix fails the energy test $x^{\mathrm{T}}Sx>0$:

$$
\begin{bmatrix}x_{1}&x_{2}&x_{3}\end{bmatrix}\begin{bmatrix}4&1&1\\1&0&2\\1&2&5\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}\text{ is not positive when }\left(x_{1},x_{2},x_{3}\right)=\left(\quad,\quad,\quad\right).
$$

36 A diagonal entry $s_{jj}$ of a symmetric matrix cannot be smaller than all the $\lambda$'s. If it were, then $S-s_{jj}I$ would have _____ eigenvalues and would be positive definite. But $S-s_{jj}I$ has a _____ on the main diagonal.

37 Give a quick reason why each of these statements is true:

(a) Every positive definite matrix is invertible.

(b) The only positive definite projection matrix is $P=I$.

(c) A diagonal matrix with positive diagonal entries is positive definite.

(d) A symmetric matrix with a positive determinant might not be positive definite!

For which $s$ and $t$ do $S$ and $T$ have all $\lambda>0$ (therefore positive definite)?

$$
S=\begin{bmatrix}s&-4&-4\\-4&s&-4\\-4&-4&s\end{bmatrix}\quad\text{and}\quad T=\begin{bmatrix}t&3&0\\3&t&4\\0&4&t\end{bmatrix}.
$$

39 From $S=Q\Lambda Q^{\mathrm{T}}$ compute the positive definite symmetric square root $Q\sqrt{\Lambda}Q^{\mathrm{T}}$ of each matrix. Check that this square root gives $A^{\mathrm{T}}A=S$:

$$
S=\begin{bmatrix}5&4\\4&5\end{bmatrix}\quad\text{and}\quad S=\begin{bmatrix}10&6\\6&10\end{bmatrix}.
$$

<!-- page 272 -->

40 Draw the tilted ellipse $x^{2}+xy+y^{2}=1$ and find the half-lengths of its axes from the eigenvalues of the corresponding matrix $S$.

41 With positive pivots in $D$, the factorization $S=LDL^{\mathrm{T}}$ becomes $L\sqrt{D}\sqrt{D}L^{\mathrm{T}}$. (Square roots of the pivots give $D=\sqrt{D}\sqrt{D}$.) Then $C=\sqrt{D}L^{\mathrm{T}}$ yields the Cholesky factorization $S=C^{\mathrm{T}}C$ which is “symmetrized $LU$”:

From $C=\begin{bmatrix}3&1\\0&2\end{bmatrix}$ find $S$. From $S=\begin{bmatrix}4&8\\8&25\end{bmatrix}$ find $C=\text{chol}(S)$.

42 In the Cholesky factorization $S=C^{T}C$, with $C=\sqrt{D}L^{T}$, the square roots of the pivots are on the diagonal of $C$. Find $C$ (upper triangular) for

$$
S=\begin{bmatrix}9&0&0\\0&1&2\\0&2&8\end{bmatrix}\quad\text{and}\quad S=\begin{bmatrix}1&1&1\\1&2&2\\1&2&7\end{bmatrix}.
$$

43 Without multiplying $S=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\begin{bmatrix}2&0\\0&5\end{bmatrix}\begin{bmatrix}\cos\theta&\sin\theta\\-\sin\theta&\cos\theta\end{bmatrix}$, find

(a) the determinant of $S$ (b) the eigenvalues of $S$

(c) the eigenvectors of $S$ (d) a reason why $S$ is symmetric positive definite.

44 The graph of $z=x^{2}+y^{2}$ is a bowl opening upward. The graph of $z=x^{2}-y^{2}$ is a saddle. The graph of $z=-x^{2}-y^{2}$ is a bowl opening downward. What is a test on $a,b,c$ for $z=ax^{2}+2bxy+cy^{2}$ to have a saddle point at $(x,y)=(0,0)$?

45 Which values of $c$ give a bowl and which $c$ give a saddle point for the graph of $z=4x^{2}+12xy+cy^{2}$? Describe this graph at the borderline value of $c$.

46 When $S$ and $T$ are symmetric positive definite, $ST$ might not even be symmetric. But start from $STx=\lambda x$ and take dot products with $Tx$. Then prove $\lambda>0$.

47 Suppose $C$ is positive definite (so $y^{\mathrm{T}}Cy>0$ whenever $y\neq0$) and $A$ has independent columns (so $Ax\neq0$ whenever $x\neq0$). Apply the energy test to $x^{\mathrm{T}}A^{\mathrm{T}}CAx$ to show that $S=A^{\mathrm{T}}CA$ is positive definite: the crucial matrix in engineering.

48 Important! Suppose $S$ is positive definite with eigenvalues $\lambda_{1}\geq\lambda_{2}\geq\ldots\geq\lambda_{n}$.

(a) What are the eigenvalues of the matrix $\lambda_{1}I-S$? Is it positive semidefinite?

(b) How does it follow that $\lambda_{1}\boldsymbol{x}^{\mathrm{T}}\boldsymbol{x}\geq\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}$ for every $\boldsymbol{x}$?

(c) Draw this conclusion : The maximum value of $x^{\mathrm{T}}Sx/x^{\mathrm{T}}x$ is _____.

49 For which $a$ and $c$ is this matrix positive definite? For which $a$ and $c$ is it positive semidefinite (this includes definite)?

$$
S=\begin{bmatrix}a&a&a\\a&a+c&a-c\\a&a-c&a+c\end{bmatrix}\quad\begin{array}{l}\text{All 5 tests are possible.}\\\text{The energy }\boldsymbol{x}^{\text{T}}S\boldsymbol{x}\text{ equals}\\a(x_{1}+x_{2}+x_{3})^{2}+c(x_{2}-x_{3})^{2}.\end{array}
$$

<!-- page 273 -->

# 6.4 Complex Numbers and Vectors and Matrices

Everything begins with $x=i$. By definition it solves $x^{2}=-1$. From there we discover the roots $x_{1}$ and $x_{2}$ of any quadratic $ax^{2}+bx+c=0$. Then in one big step we allow any polynomial $c_{0}x^{n}+c_{1}x^{n-1}+\cdots+c_{n}=0$. Those coefficients $c_{0}$ to $c_{n}$ can be complex numbers $c=a+bi$. The loop is closed: All complex polynomials of degree $n$ have $n$ complex roots $x_{1}$ to $x_{n}$. This was proved by Gauss, the greatest mathematician.

Example 1 $ax^{2}+bx+c=0$ for $x=\frac{-b\pm\sqrt{b^{2}-4ac}}{2a}=\frac{-b\pm i\sqrt{4ac-b^{2}}}{2a}$:

Always two roots, real or complex (or one double root when $b^{2}=4ac$). For the roots of polynomials of degree $n=3$ and $n=4$, there are complicated formulas—not often used. A formula for the roots is not possible for $n\geq5$.

Complex numbers: Addition and multiplication and division (five rules).

$$
z_{1}+z_{2}=(a+ib)+(x+iy)=(a+x)+i(b+y)
$$

$$
z_{1}z_{2}=(a+ib)(x+iy)=(ax-by)+i(bx+ay):\text{Notice }(ib)(iy)=-by
$$

$$
\overline{z}=\overline{x+iy}=x-iy=\text{“Complex conjugate of }z=x+iy\text{”}
$$

$$
|z|^{2}=z\text{ times }\overline{z}=(x+iy)(x-iy)=x^{2}+y^{2}=r^{2}
$$

$$
\frac{z_{1}}{z_{2}}=\frac{(a+ib)}{(x+iy)}=\frac{(a+ib)(x-iy)}{(x+iy)(x-iy)}=\frac{(ax+by)+i(bx-ay)}{x^{2}+y^{2}}
$$

You see why division is a little awkward: for $\frac{1}{z}$ the best we can do is $\frac{\overline{z}}{|z|^{2}}$.

Or use the polar form $z=|z|e^{i\theta}=re^{i\theta}$ with Euler's formula $e^{i\theta}=\cos\theta+i\sin\theta$

Comparing $x+iy$ with $re^{i\theta}=r\cos\theta+ir\sin\theta$ tells us that $x=r\cos\theta$ and $y=r\sin\theta$. The polar form is ideal for multiplying complex numbers: Add angles and multiply $r$'s.

$$
z_{1}z_{2}=|z_{1}||z_{2}|e^{i(\theta_1+\theta_2)}\qquad z^{n}=r^{n}e^{in\theta}\qquad\frac{z_{1}}{z_{2}}=\frac{|z_{1}|}{|z_{2}|}e^{i(\theta_1-\theta_2)}
$$

![](../images/fd2cbbd469a1fd7bfb512bb1.png)

![](../images/91bd82b3c484b64e54f2dd35.png)

![](../images/3342bf5fe985f3d965742a79.png)

*Figure 6.4: Complex plane coordinates: $x+iy$ or $re^{i\theta}=r\cos\theta+ir\sin\theta$ (polar)*

The next two pages give the rules for complex vectors and matrices. Then we explain the Fourier matrix: the most important complex matrix of all.

<!-- page 274 -->

One final point about the eigenvalues of a real $n$ by $n$ matrix. The determinant of $A-\lambda I$ is a polynomial $P(\lambda)$ of degree $n$. Then $P(\lambda)=\lambda^{2}-(\text{trace of }A)\lambda+(\det\text{of }A)$ for a 2 by 2 matrix. The coefficients of that polynomial are real. We know that real polynomials $P(\lambda)$ can produce complex roots, as in $\lambda^{2}+1=0$ with $\lambda=+i,-i$. Here is the point: The complex roots of a real polynomial $P(\lambda)$ come in conjugate pairs $\lambda=a\pm bi$.

Another example is $(\lambda-1)^{2}+1=0$ which produces $\lambda=1+i$ and $1-i$.

The quadratic formula involves $\pm\sqrt{b^{2}-4ac}$. If $b^{2}<4ac$, the two square roots are a conjugate pair. In general we know:

$$
\begin{array}{c}\text{If }P(x+iy)=a_{n}(x+iy)^{n}+\cdots+a_{0}=0\text{ with real coefficients }a_{n}\text{ to }a_{0},\\\text{then also }P(x-iy)=0.\end{array}
$$

For real $A$, the eigenvectors for $\lambda$ and $\overline{\lambda}$ are $v$ and $\overline{v}$ because $Av=\lambda v$ gives $A\overline{v}=\overline{\lambda}\overline{v}$.

Complex Vectors : Lengths ||v|| and Inner Products $\overline{v}^{\mathrm{T}}w$

Length $||v||^{2}=\overline{v}^{\mathrm{T}}v=|v_{1}|^{2}+\cdots+|v_{n}|^{2}\geq0$ Notice $\overline{v}^{\mathrm{T}}v$ and not $v^{\mathrm{T}}v$

Dot product $=\overline{v}^{\T}w=\overline{v}_{1}w_{1}+\cdots+\overline{v}_{n}w_{n}$ Notice $\overline{v}^{\T}w$ and not $v^{\T}w$

The length of $v=(1,i)$ is $\|v\|=\sqrt{2}$. The length of $w=(1+i,0)$ is also $\|w\|=\sqrt{2}$

# Complex Matrices $A$ and Complex Transpose $\overline{A}^{T}$

The key point is to replace $A^{\mathrm{T}}$ or $A^{\mathrm{T}}A$ or $AA^{\mathrm{T}}$ by $\overline{A}^{\mathrm{T}}$ or $\overline{A}^{\mathrm{T}}A$ or $A\overline{A}^{\mathrm{T}}$. In the same way, the test $Q^{\mathrm{T}}Q=I$ for an orthogonal matrix becomes $\overline{Q}^{\mathrm{T}}Q=I$. When a complex matrix is transposed, replace each entry $x+iy$ in the transpose by $x-iy$. Many computer systems do this automatically.

<table><tr><td>Real symmetric matrices $S^{T}=S$Orthogonal eigenvectors</td><td>Complex Hermitian matrices $\overline{S}^{T}=S$Real eigenvalues</td></tr><tr><td>Real orthogonal matrices $Q^{T}=Q^{-1}$Orthogonal eigenvectors</td><td>Complex unitary matrices $\overline{Q}^{T}=Q^{-1}$Eigenvalues $|\lambda|=1$ ($\lambda=e^{i\theta}$)</td></tr></table>

If $A$ has an eigenvalue $\lambda$ then $\overline{A}^{\mathrm{T}}$ has an eigenvalue $\overline{\lambda}$. Eigenvalues are real if $\overline{A}^{\mathrm{T}}=A$. The Hermitian matrices $\overline{A}^{\mathrm{T}}A$ and $A\overline{A}^{\mathrm{T}}$ have real eigenvalues $\geq0$: positive semidefinite Eigenvectors of Hermitian matrices $S=\overline{S}^{\mathrm{T}}$ have $\overline{x}^{\mathrm{T}}y=0$: orthogonal eigenvectors.

$S=\overline{S}^{\mathrm{T}}=\begin{bmatrix}2&3&-3i\\3+3i&5\end{bmatrix}$ is a typical Hermitian matrix with $\lambda=8$ and $\lambda=-1$ (real $\lambda$).

Its eigenvectors $\boldsymbol{x}=\begin{bmatrix}1\\1+i\end{bmatrix}$ and $\boldsymbol{y}=\begin{bmatrix}1-i\\-1\end{bmatrix}$ are complex and orthogonal: $\overline{\boldsymbol{x}}^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{0}$.

<!-- page 275 -->

# The Four Fundamental Subspaces of a Complex Matrix A

Suppose $A$ is a complex matrix. Its columns span the column space $\mathbf{C}(A)$. The solutions $x$ to $Ax=0$ span the nullspace $\mathbf{N}(A)$. But the other two spaces naturally change from $\mathbf{C}(A^{T})$ and $\mathbf{N}(A^{T})$ to $\mathbf{C}(\overline{A}^{T})$ and $\mathbf{N}(\overline{A}^{T})$. Then we do again have orthogonality between the complex row space $\mathbf{C}(\overline{A}^{T})$ and nullspace $\mathbf{N}(A)$. And also orthogonality between the column space $\mathbf{C}(A)$ and the left nullspace $\mathbf{N}(\overline{A}^{T})$.

Complex matrices fit perfectly into linear algebra when $\overline{A}^{\mathrm{T}}$ replaces $A^{\mathrm{T}}$.

We want the two pairs of subspaces to remain orthogonal in complex $n$-dimensional space $\mathbf{C}^{n}$. But the definition of orthogonality for complex vectors is $\overline{\mathbf{x}}^{\mathrm{T}}\mathbf{y}=\mathbf{0}$. So we must redefine two of the four fundamental subspaces, when complex numbers appear.

The row space $\mathbf{C}(A^{\mathrm{T}})$ becomes $\mathbf{C}(\overline{A}^{\mathrm{T}})$. The left nullspace $\mathbf{N}(A^{\mathrm{T}})$ becomes $\mathbf{N}(\overline{A}^{\mathrm{T}})$. The rank $r$ and the dimensions of these subspaces stay the same.

Let me add the complex inner product in function space—an integral of $\overline{x}(t)y(t)dt$ instead of a sum of $\overline{x}_{k}y_{k}$. Please notice the most important complex basis—all the functions $e^{inx}$ for $-\infty<n<\infty$ and $0\leq x\leq2\pi$. Those give the Fourier basis in Hilbert space: a complete orthogonal basis with these zero inner products between $e^{inx}$ and $e^{ikx}$:

$$
\int_{0}^{2\pi}e^{ikx}e^{-inx}dx=\int_{0}^{2\pi}e^{i(k-n)x}dx=\left.\frac{e^{i(k-n)x}}{i(k-n)}\right]_{x=0}^{x=2\pi}=0\text{if}k\neq n.
$$

# $\overline{S}^{\mathrm{T}}=S:\text{Real Eigenvalues and Orthogonal Eigenvectors}$

Now we can complete the important steps at the beginning of Section 6.3: Real symmetric matrices $S=S^{T}$ have real eigenvalues. And we can extend that statement to include complex Hermitian matrices $S=\overline{S}^{T}$. Their eigenvalues are also real.

Proof: If $S\boldsymbol{x}=\lambda\boldsymbol{x}$ then $\overline{\boldsymbol{x}}^{\mathrm{T}}S\boldsymbol{x}=\lambda\overline{\boldsymbol{x}}^{\mathrm{T}}\boldsymbol{x}$. The number $\overline{\boldsymbol{x}}^{\mathrm{T}}\boldsymbol{x}=||\boldsymbol{x}||^{2}$ is positive. The number $\overline{\boldsymbol{x}}^{\mathrm{T}}S\boldsymbol{x}$ is real because it equals its complex conjugate $\overline{\boldsymbol{x}}^{\mathrm{T}}\overline{\boldsymbol{S}}^{\mathrm{T}}\boldsymbol{x}$. Then the ratio is

$$
\lambda=\frac{\overline{\boldsymbol{x}}^{\mathrm{T}}S\boldsymbol{x}}{\overline{\boldsymbol{x}}^{\mathrm{T}}\boldsymbol{x}}=\mathbf{real\ number}\tag{1}
$$

Maximizing that “Rayleigh quotient” in (1) produces the largest eigenvalue of S. The best x will be the eigenvector for $Sx=\lambda_{\max}x$. Minimizing the Rayleigh quotient produces $\lambda_{\min}$. The in-between eigenvalues of S are “saddle points” of the ratio in (1). First derivatives are zero and second derivatives of the quotient in (1) have mixed signs.
Finally we establish that S has orthogonal eigenvectors, so that $S=Q\Lambda Q^{-1}=Q\Lambda\overline{Q}^{T}$. This requires two steps, to a triangular T and then a diagonal $\Lambda$.

1. Schur's theorem proves that every square matrix $A=QT\overline{Q}^{T}$ for a triangular $T$.

2. If $A=S=\overline{S}^{\mathrm{T}}$ then $T$ is the diagonal eigenvalue matrix $\Lambda$ and $S=Q\Lambda\overline{Q}^{\mathrm{T}}$.

1 is proved on the website math.mit.edu/linearalgebra. 2 is proved in the Problem Set.

<!-- page 276 -->

# Complex Eigenvalues and Eigenvectors of a Permutation $P$

P is an important real matrix. It has complex eigenvalues $\lambda$ and eigenvectors x.

$$
P\boldsymbol{x}=\left[\begin{array}{l l l l}0&\mathbf{1}&0&0\\0&0&\mathbf{1}&0\\0&0&0&\mathbf{1}\\\mathbf{1}&0&0&0\end{array}\right]\left[\begin{array}{l}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{array}\right]=\left[\begin{array}{l}x_{2}\\x_{3}\\x_{4}\\x_{1}\end{array}\right]=\lambda\left[\begin{array}{l}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{array}\right].\tag{2}
$$

To find $\lambda$ and $x$, start with $x_{1}=1$ (first component). Then $x_{2}=\lambda x_{1}=\lambda$ and $x_{3}=\lambda x_{2}=\lambda^{2}$ and $x_{4}=\lambda x_{3}=\lambda^{3}$. The final equation $x_{1}=\lambda x_{4}$ becomes $1=\lambda^{4}$. This equation has four solutions! They are the eigenvalues of $P$, all with $|\lambda|=1$.

The determinant of $P-\lambda I$ is $\lambda^{4}-1$. The eigenvalues are $\lambda=1,i,i^{2}=-1,i^{3}=-i$.

Those eigenvalues add to 0 = trace of P. The imaginary roots i and -i of the real polynomial $\lambda^{4}-1$ are a conjugate pair, as expected. Here is the Fourier matrix F with columns of F = eigenvectors of P. The key equation is $F^{-1}PF=\Lambda$ or PF = F$\Lambda$.

$$
PF=\left[\begin{array}{l l l l}0&1&0&0\\0&0&1&0\\0&0&0&1\\1&0&0&0\end{array}\right]\left[\begin{array}{l l l l}1&1&1&1\\\mathbf{1}&\mathbf{i}&\mathbf{i}^{2}&\mathbf{i}^{3}\\\mathbf{1}&\mathbf{i}^{2}&\mathbf{i}^{4}&\mathbf{i}^{6}\\\mathbf{1}&\mathbf{i}^{3}&\mathbf{i}^{6}&\mathbf{i}^{9}\end{array}\right]=\left[\begin{array}{l l l l}1&1&1&1\\1&i&i^{2}&i^{3}\\1&i^{2}&i^{4}&i^{6}\\1&i^{3}&i^{6}&i^{9}\end{array}\right]\left[\begin{array}{l l l l}1&\\\mathrm{i}&\\\mathrm{i}^{2}&\\\mathrm{i}^{3}&\end{array}\right]=F\Lambda\tag{3}
$$

When $P$ is $N$ by $N$, the same reasoning leads from $P^{N}=I$ to $\lambda^{N}=1$. The $N$ eigenvalues of $P$ are again equally spaced around the circle. Now they are powers of the complex number $w=e^{2\pi i/N}$ at $360/N$ degrees $=2\pi/N$ radians.

The solutions to $\lambda^{N}=1$ are $\lambda=w,w^{2},\ldots,w^{N-1},1$ with $w=e^{2\pi i/N}$. (4)

In the complex plane, the first eigenvalue is $e^{i\theta}=\cos\theta+i\sin\theta$ and the angle $\theta$ is $2\pi/N$. The angles for the other eigenvalues are $2\theta,3\theta,\ldots,N\theta$. Since $\theta$ is $2\pi/N$, that last angle is $N\theta=2\pi$ and that eigenvalue is $\lambda=e^{2\pi i}$ which is $\cos2\pi+i\sin2\pi=1$.

![](../images/5a932884ff2483a9a47f25d9.png)

*Figure 6.5: Eigenvalues of $P_{8}$: The 8 powers of $w=e^{2\pi i/8}$ add to zero (pair them off).*

<!-- page 277 -->

The Fourier matrix $F_{8}$ is 8 by 8. It contains the eigenvectors of the permutation $P_{8}$. If we count rows and columns from 0 to 7 (starting at 0 the way engineers do), then the eigenvalues $\lambda_{k}=w^{k}$ of the 8 by 8 permutation are $\lambda_{0}$ to $\lambda_{7}$. The Fourier matrix $F_{N}$ (the eigenvector matrix for $P_{N}$) has $w^{jk}$ in row $j$, column $k$.

The columns of $F_{N}=\text{eigenvectors of }P_{N}$ are orthogonal: $\overline{F}_{N}^{\mathrm{T}}F_{N}=NI$

First proof: The permutation $P_{N}$ is an orthogonal matrix $\Rightarrow$ orthogonal eigenvectors.

$$
(1,\overline{w}^{j},\overline{w}^{2j},\ldots,\overline{w}^{(N-1)j})\cdot(1,w^{k},w^{2k},\ldots,w^{(N-1)k})=1+a+a^{2}+\cdots+a^{N-1}=\frac{a^{N}-1}{a-1}
$$

Here $a=\overline{w}^{j}w^{k}$. If j=k then a=1. The dot product of every column of F with itself (the length squared) is N. If $j\neq k$ then $a^{N}$ is $\overline{w}^{Nj}w^{Nk}=1$ times 1. So the sum above is $0/(a-1)=0$. The Fourier matrix $F_{N}$ has orthogonal columns.

# All Circulant Matrices C Share the Fourier Eigenvectors

If $Px=\lambda x$ then $P^{2}x=\lambda Px=\lambda^{2}x$. Eigenvectors of $P$ are eigenvectors of $P^{2}$. Multiply again by $P$ to find $P^{3}x=\lambda^{2}Px=\lambda^{3}x$. Then $P^{3}$ also has the same eigenvectors $x$. Every power of $P$ will have $P^{n}x=\lambda^{n}x$, where $x$ is a column of the Fourier matrix $F$.

More than that, every combination $C=c_{0}I+c_{1}P+c_{2}P^{2}+c_{3}P^{3}$ has $Cx=(c_{0}+c_{1}\lambda+c_{2}\lambda^{2}+c_{3}\lambda^{3})x$. These matrices $C$ are called circulants, and you have to see how they look. Here is the eigenvector of $P$ with $Px=\lambda x=ix$. The same $x$ is also an eigenvector of the circulant $C$! The columns of $F$ are eigenvectors of $P$ and also of $C$.

$$
C\boldsymbol{x}=\left[\begin{array}{c c c c}c_{0}&\boldsymbol{c_{1}}&c_{2}&c_{3}\\c_{3}&c_{0}&\boldsymbol{c_{1}}&c_{2}\\c_{2}&c_{3}&c_{0}&\boldsymbol{c_{1}}\\\boldsymbol{c_{1}}&c_{2}&c_{3}&c_{0}\end{array}\right]\left[\begin{array}{c}1\\i\\i^{2}\\i^{3}\end{array}\right]=\begin{array}{c}(c_{0}+c_{1}i+c_{2}i^{2}+c_{3}i^{3})\\\text{eigenvalue of }C\end{array}\left[\begin{array}{c}1\\i\\i^{2}\\i^{3}\end{array}\right]\tag{5}
$$

The name “circulant matrix” expresses the pattern inside C. The main diagonal is $c_{0}I$. The diagonal above is $c_{1}P$. That diagonal circles around into the bottom corner, like P. The c’s on every upper diagonal circle around to end on a lower diagonal.

All circulants C have the same eigenvectors: They are the columns of F. This means that $CF=F\Lambda$. All circulant matrices are diagonalized by the same Fourier matrix. The diagonal eigenvalue matrix $\Lambda$ contains the four eigenvalues of C. Those are the four complex numbers $c_{0}+c_{1}\lambda+c_{2}\lambda^{2}+c_{3}\lambda^{3}$ with $\lambda=1$ and i and $i^{2}$ and $i^{3}$.

<!-- page 278 -->

# The Fast Fourier Transform

The discrete Fourier transform (DFT) of a vector $x$ is the vector $\overline{F}x$. The signal is $x$. In frequency space it is $\overline{F}x$. That step uses the Fast Fourier Transform (FFT). This is the fast multiplication that makes modern signal processing possible.

The key to the FFT is a factorization of $F_{N}$. The middle factor has two copies of $F_{N/2}$. That cuts the work almost in half—because the first factor only has diagonal matrices, and the third factor is just a permutation. Here is one step in the FFT:

$$
\text{Three factors}\quad\boldsymbol{F}_{\boldsymbol{N}}=\left[\begin{array}{cc}\boldsymbol{I}&\boldsymbol{B}\\\boldsymbol{I}&-\boldsymbol{B}\end{array}\right]\left[\begin{array}{cc}\boldsymbol{F}_{\boldsymbol{N/2}}&0\\0&\boldsymbol{F}_{\boldsymbol{N/2}}\end{array}\right]\left[\begin{array}{c}\text{even }0,2,\ldots\\\text{odd }1,3,\ldots\end{array}\right]\tag{6}
$$

This is simplest to see for $N=4$. Here are $F_{4}$ and two copies of $F_{2}$ and $B$:

$$
\left[\begin{array}{c c c c}1&1&1&1\\1&i&i^{2}&i^{3}\\1&i^{2}&i^{4}&i^{6}\\1&i^{3}&i^{6}&i^{9}\end{array}\right]=\left[\begin{array}{c c c c}1&0&1&0\\0&1&0&i\\1&0&-1&0\\0&1&0&-i\end{array}\right]\left[\begin{array}{c c c c}1&1&&\\1&-1&&\\&&1&1\\&&1&-1\end{array}\right]\left[\begin{array}{c c c c}1&0&0&0\\0&0&1&0\\0&1&0&0\\0&0&0&1\end{array}\right]\tag{7}
$$

Suppose we apply this idea to $F_{1024}x$. Normal matrix-vector multiplication needs $(1024)^{2}$ steps—more than a million. The first factor in (6) needs only $N$ steps from $B$. The third factor has no multiplications. The middle factor with $F$'s is destined to be reduced to four diagonal copies of $F_{256}$ and then eight copies of $F_{128}$. This is recursion.

In the end there are the diagonal $B$'s—10 matrices because $1024=2^{10}$. The FFT costs about $10(1024)=N\log_{2}N$ complex multiplications instead of $N^{2}$.

A million steps have been reduced by a factor near to 100. You may need to adjust $F$ and $x$, to start with $N=$ power of 2. Wikipedia provides a more careful count of multiplies and adds. The FFT has many variations—from special and beautiful patterns inside $F$.

# Multiplying Two Circulant Matrices $CD=DC$

Multiplying $C=2I+P+3P^{3}$ times $D=3I+P+P^{2}+4P^{3}$ is like third grade multiplication of 3012 times 4113, with the important difference that $P^{4}=I$:

$$
\begin{array}{cccccccc}&\mathbf{3}&\mathbf{0}&\mathbf{1}&\mathbf{2}&\mathbf{CD=6I+5P+3P^{2}+18P^{3}+7P^{4}+3P^{5}+12P^{6}}\\&\mathbf{4}&\mathbf{1}&\mathbf{1}&\mathbf{3}&\\&\hline9&0&3&6\\&3&0&1&2\\&3&0&1&2\\\hline12&0&4&8\\\hline\mathbf{12}&\mathbf{3}&\mathbf{7}&\mathbf{18}&\mathbf{3}&\mathbf{5}&\mathbf{6}\end{array}=(6+7)I+(5+3)P+(3+12)P^{2}+18P^{3}=13I+8P+15P^{2}+18P^{3}\text{ since }P^{4}=I\begin{array}{c}\\\end{array}\mathbf{Multiply CD=Convolve top rows c\otimes d}
$$

Two key points: We don’t carry part of 18 into the next column. And we replace $P^{4},P^{5},P^{6}$ by $I,P,P^{2}$. This “multiplication of vectors” is called cyclic convolution:

$$
\boxed{c\circledast d=(2,1,0,3)\circledast(3,1,1,4)=(13,8,15,18)=d\circledast c}
$$

We multiply powers of $P$ with $P^{4}=I$. The answer would be the same for $D$ times $C$.

<!-- page 279 -->

But there is no need to keep writing $P$'s when they are understood. It is the coefficients $13,8,15,18$ that go into the circulant matrices $CD=DC$.

$$
CD=\left[\begin{array}{cccc}2&1&0&3\\3&2&1&0\\0&3&2&1\\1&0&3&2\end{array}\right]\left[\begin{array}{cccc}3&1&1&4\\4&3&1&1\\1&4&3&1\\1&1&4&3\end{array}\right]=\left[\begin{array}{cccc}13&8&15&18\\18&13&8&15\\15&18&13&8\\8&15&18&13\end{array}\right]=DC.\tag{9}
$$

Ordinary convolution is $c*d=(2,1,0,3)*(3,1,1,4)=(6,5,3,18,7,3,12)$. Multiply polynomials $c$ and $d$ of degree $3$ (4 coefficients) to get a 6th degree polynomial (7 coefficients). Then $c*d$ changes to $c\circledast d=(13,8,15,18)$ by using $P^{4}=I$.

# The Convolution Rule in Signal Processing

Start with the formula $Fc$ for the eigenvalues $\lambda_{0}$ to $\lambda_{N-1}$ of any circulant matrix $C$. From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1: From $CF=F\Lambda$, the top row of $C$ multiplies each eigenvector $q_{k}$ in $F$ to give $\lambda_{k}$ times 1:

$$
\begin{bmatrix}\lambda_{0}\\\lambda_{1}\\\cdot\\\lambda_{N-1}\end{bmatrix}=\begin{bmatrix}c_{0}+c_{1}+\cdots+c_{N-1}\\c_{0}+c_{1}w+\cdots+c_{N-1}w^{N-1}\\\cdot\cdot\cdot\cdot\cdot\cdot\cdot\\c_{0}+c_{1}w^{N-1}+\cdots+c_{N-1}w^{(N-1)(N-1)}\end{bmatrix}=F\begin{bmatrix}c_{0}\\c_{1}\\\cdot\\c_{N-1}\end{bmatrix}=Fc\tag{10}
$$

Example for $N=2$ with $w=e^{2\pi i/N}=-1$ in the Fourier matrix (eigenvector matrix) $F$:

$$
F=\begin{bmatrix}1&1\\1&-1\end{bmatrix}\quad C=\begin{bmatrix}c_{0}&c_{1}\\c_{1}&c_{0}\end{bmatrix}\quad\begin{bmatrix}\lambda_{0}(C)\\\lambda_{1}(C)\end{bmatrix}=\begin{bmatrix}c_{0}+c_{1}\\c_{0}-c_{1}\end{bmatrix}=\begin{bmatrix}1&1\\1&-1\end{bmatrix}\begin{bmatrix}c_{0}\\c_{1}\end{bmatrix}=Fc\tag{11}
$$

The other fact we need is that all the circulant matrices $C$ and $D$ and $CD$ have the same eigenvectors $q_{0}$ to $q_{N-1}$ (the columns of $F$). Then the eigenvalues just multiply $CDq_{i}=C\lambda_{i}(D)q_{i}=\lambda_{i}(C)\lambda_{i}(D)q_{i}$. This is the second fact and the symbol $*$ is a way to express it :

$$
\left[\begin{array}{c}\lambda_{0}(CD)\\\lambda_{1}(CD)\\\vdots\end{array}\right]=\left[\begin{array}{c}\lambda_{0}(C)\lambda_{0}(D)\\\lambda_{1}(C)\lambda_{1}(D)\\\vdots\end{array}\right]=\left[\begin{array}{c}\lambda_{0}(C)\\\lambda_{1}(C)\\\vdots\end{array}\right].*\left[\begin{array}{c}\lambda_{0}(D)\\\lambda_{1}(D)\\\vdots\end{array}\right]\tag{12}
$$

That Hadamard product .* multiplies vectors component by component. Now we use (10) to substitute $Fc$ and $Fd$ for the last two vectors in (12). The left side becomes $F(c\circledast d)$, when we remember from (9) that the top row of $CD$ contains the cyclic convolution $c\circledast d$. Here is the beautiful result that simplifies signal processing:

Convolving vectors is multiplying transforms

$$
\text{Convolution Rule}\quad F(c\circledast d)=(Fc).\ast(Fd)\tag{13}
$$

$CD$ for circulant matrices is $c\circledast d$ for top rows and $(Fc).\circledast(Fd)$ for eigenvalues.

<!-- page 280 -->

# Problem Set 6.4

$$
C=\left[\begin{array}{rrrr}2&-1&0&-1\\-1&2&-1&0\\0&-1&2&-1\\-1&0&-1&2\end{array}\right]=2I-P-P^{3}
$$

1 For the complex number $z=1-i$, find $\overline{z}$ and $r=|z|$ and $1/z$ and the angle $\theta$.
2 Find the eigenvalues and eigenvectors of the Hermitian matrix $S=\begin{bmatrix}1&1+i\\1-i&2\end{bmatrix}$.
3 If $\overline{Q}^{\mathrm{T}}Q=I$ (unitary matrix = complex orthogonal) and $Qx=\lambda x$, show that $|\lambda|=1$.
4 Find the Fourier matrix $F_{3}$ with orthogonal columns = eigenvectors of $\begin{bmatrix}0&1&0\\0&0&1\\1&0&0\end{bmatrix}$.
5 (Challenge) Extend equation (7) to the 6 by 6 matrix identity that connects $F_{6}$ to $F_{3}$.
6 As in equation (9), multiply the 3 by 3 circulant matrices $C$ and $D$ with top rows 1, 1, 1 and 1, 2, 1. Separately find the cyclic convolution of those two vectors by multiplying 111 times 121 and then reducing 5 numbers to 3 numbers based on $P^{3}=I$.
7 Check the Convolution Rule in equation (13) that connects those vectors $c=(1,1,1)$ and $d=(1,2,1)$ through the 3 by 3 Fourier matrix $F_{3}$ with $w^{3}=1$.
8 Verify Euler's great formula $e^{i\theta}=\cos\theta+i\sin\theta$ using these first terms for
$e^{i\theta}\approx1+i\theta+\frac{1}{2}(i\theta)^{2}+\frac{1}{6}(i\theta)^{3}\quad\cos\theta\approx1-\frac{1}{2}\theta^{2}\quad\sin\theta\approx\theta-\frac{1}{6}\theta^{3}$.
9 Find $\cos2\theta$ and $\sin2\theta$ from $\cos\theta$ and $\sin\theta$ using $e^{i\theta}$ (Euler) and $(e^{i\theta})(e^{i\theta})=e^{2i\theta}$.
10 What test decides if a circulant matrix $C$ is invertible? Is $C^{-1}$ also a circulant? Why?
11 Which circulant matrices are the squares of circulant matrices?
12 When would a circulant be Hermitian ($\overline{C}^{\mathrm{T}}=C$) or unitary ($\overline{C}^{\mathrm{T}}=C^{-1}$)?
13 Find the discrete Fourier transform $Fx$ of $x=(1,0,1,0)$ and $x=(0,1,0,1)$.
14 If $w=e^{2\pi i/64}$ then $w^{2}$ and $\sqrt{w}$ are among the _____ and _____ roots of 1.
15 Find the eigenvalues of the circulant second difference matrix $C$.

<!-- page 281 -->

# 6.5 Solving Linear Differential Equations

1 If $A\boldsymbol{x}=\lambda\boldsymbol{x}$ then $\boldsymbol{u}(t)=\boldsymbol{e}^{\lambda t}\boldsymbol{x}$ will solve $\frac{d\boldsymbol{u}}{dt}=\boldsymbol{A}\boldsymbol{u}$. Each $\lambda$ and $\boldsymbol{x}$ give a solution $\boldsymbol{e}^{\lambda t}\boldsymbol{x}$.

$$
2\text{ If }A=X\Lambda X^{-1}\text{ then }\boxed{u(t)=e^{At}u(0)=Xe^{\Lambda t}X^{-1}u(0)=c_{1}e^{\lambda_1t}x_{1}+\cdots+c_{n}e^{\lambda_nt}x_{n}}.
$$

3 Matrix exponential $e^{At}=I+At+\cdots+(At)^{n}/n!+\cdots=Xe^{\Lambda t}X^{-1}$ if $A=X\Lambda X^{-1}$.

4 A is stable and $u(t)\to0$ and $e^{At}\to0$ when all eigenvalues of A have real part < 0.

5 Second order eqn First order system $u''+Bu'+Cu=0$ means $\begin{bmatrix}u\\u'\end{bmatrix}'=\begin{bmatrix}0&1\\-C&-B\end{bmatrix}\begin{bmatrix}u\\u'\end{bmatrix}$.

Eigenvalues and eigenvectors and $A=X\Lambda X^{-1}$ are perfect for matrix powers $A^{k}$. They are also perfect for differential equations $du/dt=Au$. This section is mostly linear algebra, but to read it you need one fact from calculus: The derivative of $e^{\lambda t}$ is $\lambda e^{\lambda t}$. The whole point of the section is this: Constant coefficient differential equations can be converted into linear algebra. Single equations in (1) and systems $du/dt=Au$ in (2).

The ordinary equations $\frac{du}{dt}=u$ and $\frac{du}{dt}=\lambda u$ are solved by exponentials:

$$
\frac{du}{dt}=u\text{ produces }u(t)=Ce^{t}\quad\frac{du}{dt}=\lambda u\text{ produces }u(t)=Ce^{\lambda t}\tag{1}
$$

At time $t=0$ those solutions start from $u(0)=C$ because $e^{0}=1$. This "initial value" tells us $C$. The solutions $u(t)=u(0)e^{t}$ and $u(t)=u(0)e^{\lambda t}$ start from $u(0)$.

We just solved a 1 by 1 problem. Linear algebra moves to n by n. The unknown is $\boldsymbol{u}(t)$, a vector changing with time t. It starts from $\boldsymbol{u}(0)$. The n equations contain a square matrix A. We combine n solutions $\boldsymbol{u}(t)=e^{\lambda t}\boldsymbol{x}$ from n eigenvalues $A\boldsymbol{x}=\lambda\boldsymbol{x}$:

System of $n$ equations
$\boxed{\frac{du}{dt}=Au}$ starting from the vector $\boldsymbol{u}(0)=\begin{bmatrix}u_{1}(0)\\\cdots\\u_{n}(0)\end{bmatrix}$ at $t=0$. (2)

These differential equations are linear. If $\boldsymbol{u}(t)$ and $\boldsymbol{v}(t)$ are solutions, so is $C\boldsymbol{u}(t)+D\boldsymbol{v}(t)$. We will need $n$ constants like $C$ and $D$ to match the $n$ components of $\boldsymbol{u}(0)$ at time zero. Our first job is to find $n$ "pure exponential solutions" $\boldsymbol{u}=e^{\lambda t}\boldsymbol{x}$ by using $A\boldsymbol{x}=\lambda\boldsymbol{x}$. Notice that $A$ is a constant matrix. In other linear equations, $A$ changes as $t$ changes. In nonlinear equations, $A$ changes as $\boldsymbol{u}$ changes. We don't have those difficulties, $d\boldsymbol{u}/dt=A\boldsymbol{u}$ is "linear with constant coefficients". Those and only those are the differential equations that we will convert directly to linear algebra.

Solve linear constant coefficient equations by exponentials $u=e^{\lambda t}x$ when $Ax=\lambda x$.

<!-- page 282 -->

# Solution of du/dt = Au

Our pure exponential solution will be $e^{\lambda t}$ times a fixed vector $x$. You may guess that $\lambda$ is an eigenvalue of $A$, and $x$ is the eigenvector. Substitute $u(t)=e^{\lambda t}x$ into the equation $du/dt=Au$ to prove you are right. The factor $e^{\lambda t}$ will cancel to leave $\lambda x=Ax$:

$$
\begin{array}{r}{\textbf{Choose }u=e^{\lambda t}x}\\ {\textbf{when }Ax=\lambda x}\end{array}\boxed{\frac{du}{dt}=\lambda e^{\lambda t}x}\quad\textbf{agrees with}\quad\boxed{Au=Ae^{\lambda t}x}\tag{3}
$$

All components of this special solution $u=e^{\lambda t}x$ share the same $e^{\lambda t}$. The solution grows when $\lambda>0$. It decays when $\lambda<0$. If $\lambda$ is a complex number, its real part decides growth or decay. The imaginary part $\omega$ gives oscillation $e^{i\omega t}$ like a sine wave.

Example 1 Solve $\frac{du}{dt}=Au=\begin{bmatrix}0&1\\1&0\end{bmatrix}u$ starting from $u(0)=\begin{bmatrix}4\\2\end{bmatrix}.$

This is a vector equation for $\boldsymbol{u}$. It contains two scalar equations for the components $y$ and $z$. They are “coupled together” because the matrix $A$ is not diagonal:

$$
\frac{d\boldsymbol{u}}{dt}=A\boldsymbol{u}\quad\frac{d}{dt}\begin{bmatrix}y\\z\end{bmatrix}=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}y\\z\end{bmatrix}\text{ means that }\frac{d\boldsymbol{y}}{dt}=\boldsymbol{z}\text{ and }\frac{d\boldsymbol{z}}{dt}=\boldsymbol{y}.
$$

The idea of eigenvectors is to combine those equations in a way that gets back to 1 by 1 problems. The combinations $y+z$ and $y-z$ will do it. Add and subtract equations :

$$
\frac{d}{dt}(y+z)=z+y\quad\text{and}\quad\frac{d}{dt}(y-z)=-(y-z).
$$

The combination $y+z$ grows like $e^{t}$, because it has $\lambda=1$. The combination $y-z$ decays like $e^{-t}$, because it has $\lambda=-1$. Here is the point: We don't have to juggle the original equations $du/dt=Au$, looking for these special combinations. The eigenvectors and eigenvalues of $A$ will do it for us.

This matrix $A$ has eigenvalues $1$ and $-1$. The eigenvectors $x$ are $(1,1)$ and $(1,-1)$. The pure exponential solutions $u_{1}$ and $u_{2}$ take the form $e^{\lambda t}x$ with $\lambda_{1}=1$ and $\lambda_{2}=-1$:

$$
\boxed{u_{1}(t)=e^{\lambda_1t}x_{1}=e^{t}\begin{bmatrix}1\\1\end{bmatrix}}\quad\text{and}\quad\boxed{u_{2}(t)=e^{\lambda_2t}x_{2}=e^{-t}\begin{bmatrix}1\\-1\end{bmatrix}}.\tag{4}
$$

Complete solution $u(t)$ Combine $u_{1}$ and $u_{2}$

$$
\boldsymbol{u}(t)=C\boldsymbol{e}^{t}\begin{bmatrix}\boldsymbol{1}\\\boldsymbol{1}\end{bmatrix}+D\boldsymbol{e}^{-t}\begin{bmatrix}\boldsymbol{1}\\-\boldsymbol{1}\end{bmatrix}=\begin{bmatrix}C\boldsymbol{e}^{t}+D\boldsymbol{e}^{-t}\\C\boldsymbol{e}^{t}-D\boldsymbol{e}^{-t}\end{bmatrix}.\tag{5}
$$

With these two constants $C$ and $D$, we can match any starting vector $\boldsymbol{u}(0)=(u_{1}(0),u_{2}(0))$. Set $t=0$ and $e^{0}=1$. Example 1 asked for the initial value to be $\boldsymbol{u}(0)=(4,2)$:

$u(0)$ decides $C$ and $D$

$$
C\begin{bmatrix}1\\1\end{bmatrix}+D\begin{bmatrix}1\\-1\end{bmatrix}=\begin{bmatrix}4\\2\end{bmatrix}\text{ yields }C=3\text{ and }D=1.
$$

With $C=3$ and $D=1$ in the solution (5), the initial value problem is completely solved.

<!-- page 283 -->

For $n$ by $n$ matrices we look for $n$ eigenvectors. The numbers $C$ and $D$ become $c_{1}$ to $c_{n}$.

1. Write $u(0)$ as a combination $c_{1}x_{1}+\cdots+c_{n}x_{n}$ of the eigenvectors of $A$.

2. Multiply each eigenvector $x_{i}$ by its growth factor $e^{\lambda_it}$.

3. The solution to $du/dt=Au$ is the same combination of those pure solutions $e^{\lambda t}x$:

$$
u(t)=c_{1}e^{\lambda_1t}x_{1}+\cdots+c_{n}e^{\lambda_nt}x_{n}.\tag{6}
$$

Not included: If two $\lambda$'s are equal, with only one eigenvector, another solution is needed. (It will be $te^{\lambda t}\boldsymbol{x}$.) Step 1 needs a basis of $n$ eigenvectors to diagonalize $A=X\Lambda X^{-1}$.

Example 2 Solve $du/dt=Au$ knowing the eigenvalues $\lambda=1,2,3$ of $A$:

Example of $du/dt=Au$
Equation for $u(t)$ $\quad\frac{du}{dt}=\begin{bmatrix}1&1&1\\0&2&1\\0&0&3\end{bmatrix}u$ starting from $u(0)=\begin{bmatrix}9\\7\\4\end{bmatrix}$.
Initial condition $u(0)$

The eigenvector matrix $X$ has $\boldsymbol{x}_{1}=(1,0,0)$ and $\boldsymbol{x}_{2}=(1,1,0)$ and $\boldsymbol{x}_{3}=(1,1,1)$.

Step 1 The vector $\boldsymbol{u}(0)=(9,7,4)$ is $2\boldsymbol{x}_{1}+3\boldsymbol{x}_{2}+4\boldsymbol{x}_{3}$. Then $(c_{1},c_{2},c_{3})=(2,3,4)$.
Step 2 The factors $e^{\lambda t}$ give exponential solutions $\boldsymbol{u}=e^{t}\boldsymbol{x}_{1}$ and $e^{2t}\boldsymbol{x}_{2}$ and $e^{3t}\boldsymbol{x}_{3}$.
Step 3 The combination that starts from $\boldsymbol{u}(0)$ is $\boldsymbol{u}(t)=2e^{t}\boldsymbol{x}_{1}+3e^{2t}\boldsymbol{x}_{2}+4e^{3t}\boldsymbol{x}_{3}$.

The coefficients $2,3,4$ came from solving the linear equation $c_{1}x_{1}+c_{2}x_{2}+c_{3}x_{3}=u(0)$:

$$
\begin{bmatrix}x_{1}&x_{2}&x_{3}\end{bmatrix}\begin{bmatrix}c_{1}\\c_{2}\\c_{3}\end{bmatrix}=\begin{bmatrix}1&1&1\\0&1&1\\0&0&1\end{bmatrix}\begin{bmatrix}2\\3\\4\end{bmatrix}=\begin{bmatrix}9\\7\\4\end{bmatrix}\quad\text{which is}\quad Xc=u(0).\tag{7}
$$

You now have the basic idea—how to solve $du/dt=Au$. The rest of this section goes further. We solve equations that contain second derivatives, because they arise so often in applications. We also decide whether $u(t)$ approaches zero or blows up or just oscillates.

At the end comes the matrix exponential $e^{At}$. The short formula $e^{At}u(0)$ solves the equation $du/dt=Au$ in the same way that $A^{k}u_{0}$ solves the equation $u_{k+1}=Au_{k}$. Example 3 will show how "difference equations" help to solve differential equations.

All these steps use the $\lambda$'s and the $x$'s. This section solves the constant coefficient problems that turn into linear algebra. Those are the simplest but most important differential equations—whose solution is completely based on growth factors $e^{\lambda t}$.

# Second Order Equations

The most important equation in mechanics is $my''+by'+ky=0$. The first term is the mass $m$ times the acceleration $a=y''$. Then $by'$ is damping and $ky$ is force.

<!-- page 284 -->

The unknown $y(t)$ is the position of the mass $m$ at the end of the spring. This is a second-order equation (it is Newton's Law $F=ma$). It contains the second derivative $y''=d^{2}y/dt^{2}$. It is still linear with constant coefficients $m,b,k$.

In a differential equations course, the method of solution is to substitute $y=e^{\lambda t}$. Each derivative of $y$ brings a factor $\lambda$. We want $y=e^{\lambda t}$ to solve the spring equation:

$$
m\frac{d^{2}y}{dt^{2}}+b\frac{dy}{dt}+ky=0\quad\text{becomes }(m\lambda^{2}+b\lambda+k)e^{\lambda t}=0.\tag{8}
$$

Everything depends on $m\lambda^{2}+b\lambda+k=0$. This equation (8) for $\lambda$ has two roots $\lambda_{1}$ and $\lambda_{2}$. Then the equation for $y$ has two pure solutions $y_{1}=e^{\lambda_1t}$ and $y_{2}=e^{\lambda_2t}$. Their combinations $c_{1}y_{1}+c_{2}y_{2}$ give the complete solution. This is not true if $\lambda_{1}=\lambda_{2}$.

In a linear algebra course we expect matrices and eigenvalues. Therefore we turn the scalar equation (8) (with $y''$) into a vector equation for $y$ and $y'$: First derivative only! Suppose the mass is $m=1$. Two equations for $\boldsymbol{u}=(y,y')$ give $d\boldsymbol{u}/dt=A\boldsymbol{u}$:

$$
\begin{array}{l l}dy/dt=y'\\dy'/dt=-ky-by'\end{array}\quad\text{converts to}\quad\frac{d}{dt}\begin{bmatrix}y\\y'\end{bmatrix}=\begin{bmatrix}\mathbf{0}&\mathbf{1}\\-\mathbf{k}&-\mathbf{b}\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}=Au.\tag{9}
$$

The first equation $dy/dt=y'$ is trivial (but true). The second is equation (8) connecting $y''$ to $y'$ and $y$. Together they connect $u'$ to $u$. Now we solve $u'=Au$ by eigenvalues of $A$:

$$
A-\lambda I=\begin{bmatrix}-\lambda&1\\-k&-b-\lambda\end{bmatrix}\quad\text{has determinant}\quad\lambda^{2}+b\lambda+k=0.
$$

The equation for the $\lambda$'s is the same as (8)! It is still $\lambda^{2}+b\lambda+k=0$, since $m=1$.

The roots $\lambda_{1}$ and $\lambda_{2}$ are now eigenvalues of $A$. The eigenvectors and the solution are

$$
\boldsymbol{x}_{1}=\begin{bmatrix}1\\\lambda_{1}\end{bmatrix}\quad\boldsymbol{x}_{2}=\begin{bmatrix}1\\\lambda_{2}\end{bmatrix}\quad\boldsymbol{u}(t)=c_{1}e^{\lambda_1t}\begin{bmatrix}1\\\lambda_{1}\end{bmatrix}+c_{2}e^{\lambda_2t}\begin{bmatrix}1\\\lambda_{2}\end{bmatrix}.
$$

The first component of $\boldsymbol{u}(t)$ has $y=c_{1}e^{\lambda_1t}+c_{2}e^{\lambda_2t}$—the same solution as before. It can't be anything else. In the second component of $\boldsymbol{u}(t)$ you see the velocity $dy/dt$. The 2 by 2 matrix $A$ in (9) is called a companion matrix—a companion to the equation (8).

Example 3 Undamped oscillation with $y''+y=0$ and $y=\cos t$

This is our master equation with mass $m=1$ and stiffness $k=1$ and $d=0$: no damping. Substitute $y=e^{\lambda t}$ into $y''+y=0$ to reach $\lambda^{2}+1=0$. The roots are $\lambda=i$ and $\lambda=-i$. Then half of $e^{it}+e^{-it}$ gives the solution $y=\cos t$.

As a first-order system, the initial values $y(0)=1$, $y'(0)=0$ go into $\boldsymbol{u}(0)=(1,0)$:

$$
\mathbf{Use}\boldsymbol{y}^{\prime\prime}=-\boldsymbol{y}\qquad\frac{d\boldsymbol{u}}{dt}=\frac{d}{dt}\begin{bmatrix}y\\y'\end{bmatrix}=\begin{bmatrix}\boldsymbol{0}&\boldsymbol{1}\\-\boldsymbol{1}&\boldsymbol{0}\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}=A\boldsymbol{u}.\tag{10}
$$

The eigenvalues of $A$ are again the same $\lambda=i$ and $\lambda=-i$ (no surprise). As $y=\cos t$ oscillates down and up, the vector $(y(t),y'(t))(\cos t,-\sin t)$ goes around a circle.

<!-- page 285 -->

A is anti-symmetric with eigenvectors $x_{1}=(1,i)$ and $x_{2}=(1,-i)$. The combination that matches $u(0)=(1,0)$ is $\frac{1}{2}(x_{1}+x_{2})$. Step 2 multiplies the x's by $e^{it}$ and $e^{-it}$. Step 3 combines the pure oscillations $e^{it}$ and $e^{-it}$ to find $y=\cos t$ as expected: All good. The circular path of $u=(\cos t,-\sin t)$ is drawn in Figure 6.6. The radius is 1 because $\cos^{2}t+\sin^{2}t=1$. The “period” $2\pi$ is the time for a full circle.

![](../images/5621545cdf7ff4eccbfb1be9.png)

*Figure 6.6: The exact solution $\boldsymbol{u}=(\cos t,-\sin t)$ stays on a circle, completed at $t=2\pi$. Forward differences $\boldsymbol{Y}_{1},\boldsymbol{Y}_{2},\ldots$ in (11 F) spiral out in 32 steps, overshooting $y(2\pi)=1$.*

# Difference Equations

To display a circle on a screen, replace $y''=-y$ by a difference equation. Here are three choices using $Y(t+\Delta t)-2Y(t)+Y(t-\Delta t)$. Divide by $(\Delta t)^{2}$ to approximate $d^{2}y/dt^{2}$.

F Forward from time $n-1$

C Centered at time n

B Backward from time $n+1$

$$
\frac{\boldsymbol{Y}_{n+1}-2\boldsymbol{Y}_{n}+\boldsymbol{Y}_{n-1}}{(\Delta t)^{2}}=\begin{array}{l l}-\boldsymbol{Y}_{n-1}&(11\ \text{F})\\-\boldsymbol{Y}_{n}&(11\ \text{C})\\-\boldsymbol{Y}_{n+1}&(11\ \text{B})\end{array}
$$

<table><tr><td rowspan="3">\(\frac{Y_{n+1}-2Y_{n}+Y_{n-1}}{(\Delta t)^{2}}=\)</td><td>\(-Y_{n-1}\)</td><td>(11 F)</td></tr><tr><td>\(-Y_{n}\)</td><td>(11 C)</td></tr><tr><td>\(-Y_{n+1}\)</td><td>(11 B)</td></tr></table>

Figure 6.6 shows the exact $y(t)=\cos t$ completing a circle at $t=2\pi$. The three difference methods don't complete a perfect circle in 32 time steps of length $\Delta t=2\pi/32$. The spirals in those pictures will be explained by eigenvalues $\lambda$ for 11 F, 11 B, 11 C.

Forward $|\lambda|>1$ (spiral out) Centered $|\lambda|=1$ (best) Backward $|\lambda|<1$ (spiral in)
The 2-step equations (11) reduce to 1-step systems $U_{n+1}=AU_{n}$. To replace $u=(y,y')$ the unknown is $U_{n}=(Y_{n},Z_{n})$. We take n time steps of size $\Delta t$ starting from $U_{0}$:

Forward $Y_{n+1}=Y_{n}+\Delta tZ_{n}$ becomes $U_{n+1}=\begin{bmatrix}1&\Delta t\\-\Delta t&1\end{bmatrix}\begin{bmatrix}Y_{n}\\Z_{n}\end{bmatrix}=AU_{n}$ (12)

Those are like $Y'=Z$ and $Z'=-Y$. They are first order equations, so we have a matrix in $U_{n+1}=AU_{n}$. Eliminating $Z$ would recover the second order equation (11 F) for $Y$.

<!-- page 286 -->

My question is simple. Do the points $(Y_{n},Z_{n})$ stay on the circle $Y^{2}+Z^{2}=1$? No, they are growing to infinity in Figure 6.6. We are taking powers $A^{n}$ and not $e^{At}$, so we test the magnitude $|\lambda|=\sqrt{1+(\Delta t)^{2}}$ of the eigenvalues $\lambda$ of $A$ in (12):

Eigenvalues of $A$ $\lambda=1\pm i\Delta t$ Then $|\lambda|>1$ and $(Y_{n},Z_{n})$ spirals out

The backward choice in (11 B) will do the opposite in Figure 6.7. Notice the new matrix :

Backward Difference $Y_{n+1}-Y_{n}=\Delta tZ_{n+1}$ is $\begin{bmatrix}1&-\Delta t\\\Delta t&1\end{bmatrix}\begin{bmatrix}Y_{n+1}\\Z_{n+1}\end{bmatrix}=\begin{bmatrix}Y_{n}\\Z_{n}\end{bmatrix}=U_{n}.$ (13)

That matrix has eigenvalues $1\pm i\Delta t$. But we invert it to reach $U_{n+1}$ from $U_{n}$. $|\lambda|<1$ explains why the solution spirals inward (left figure) for backward differences.

![](../images/65acc693f1ab130c46df44cb.png)

*Figure 6.7: Backward differences (11B) spiral in. Leapfrog (11C) stays near the circle.*

The second figure shows 32 steps with the centered choice (11 C). Now the solution stays close to the circle (Problem 28) if $\Delta t<2$. This is the leapfrog method, constantly used. The second difference $Y_{n+1}-2Y_{n}+Y_{n-1}$ “leaps over” the value $Y_{n}$ in (11 C).

This is the way a chemist follows the motion of molecules (molecular dynamics leads to giant computations). Computational science is lively because one differential equation can be replaced by many difference equations—some unstable, some stable, some neutral. Problem 26 has a fourth (very good) method that exactly completes the circle.

Real engineering and real physics deal with systems of equations (not just a single mass at one point). The unknown $\boldsymbol{y}$ is a vector. The coefficient of $\boldsymbol{y}''$ is a *mass matrix* $M$: $n$ masses on the main diagonal. The coefficient of $\boldsymbol{y}$ is a *stiffness matrix* $K$, not a number $k$. The coefficient of $\boldsymbol{y}'$ is a damping matrix which might be zero.

The vector equation $My''+Ky=f$ is a major part of computational mechanics.

<!-- page 287 -->

# Stability of 2 by 2 Matrices

For the solution of $d\boldsymbol{u}/dt=A\boldsymbol{u}$, there is a fundamental question. Does the solution approach $\boldsymbol{u}=\boldsymbol{0}$ as $t\to\infty$? Is the problem stable? Does energy dissipate? A solution that includes $e^{t}$ is unstable. Stability depends on the eigenvalues of $A$.

The complete solution $\boldsymbol{u}(t)$ is built from pure solutions $e^{\lambda t}\boldsymbol{x}$. If the eigenvalue $\lambda$ is real, we know exactly when $e^{\lambda t}$ will approach zero: The number $\lambda$ must be negative. If the eigenvalue is a complex number $\lambda=r+is$, the real part $r$ must be negative. When $e^{\lambda t}$ splits into $e^{rt}e^{ist}$, the factor $e^{ist}$ has absolute value fixed at 1:

Euler's formula $e^{ist}=\cos st+i\sin st$ has $|e^{ist}|^{2}=\cos^{2}st+\sin^{2}st=1$.

Then $|e^{\lambda t}|=e^{rt}$ and the real part of $\lambda$ controls the growth ($r>0$) or the decay ($r<0$). The question is: Which matrices have negative eigenvalues? More accurately, when are the real parts of the $\lambda$'s all negative? 2 by 2 matrices must pass two tests.

$A$ is stable and $u(t)\to0$ when all eigenvalues $\lambda$ of $A$ have negative real parts.

For any 2 by 2 matrix $A=\begin{bmatrix}a&b\\c&d\end{bmatrix}$ here are the two tests:

$\lambda_{1}+\lambda_{2}<0$ The trace $T=a+d=\lambda_{1}+\lambda_{2}$ must be negative. (14T)

$\lambda_{1}\lambda_{2}>0$ The determinant $D=ad-bc=\lambda_{1}\lambda_{2}$ must be positive. (14D)

Reason If the $\lambda$'s are real and negative, their sum is negative. This is the trace $T=a+d$. Their product is positive. This is the determinant $D$. The argument also goes in reverse.

If $D=\lambda_{1}\lambda_{2}$ is positive, then $\lambda_{1}$ and $\lambda_{2}$ have the same sign.

If $T=\lambda_{1}+\lambda_{2}$ is negative, that sign will be negative.

When $\lambda_{1}$ and $\lambda_{2}$ are complex numbers, they must have the form $r+is$ and $r-is$. Otherwise $T$ and $D$ will not be real. The determinant $D$ is automatically positive, since $(r+is)(r-is)=r^{2}+s^{2}$. The trace $T$ is $r+is+r-is=2r$. So a negative trace $T$ means that $r<0$ and the matrix is stable. The two tests in (14) are correct.

# The Exponential of a Matrix

We want to write the solution $u(t)$ in a new form $e^{At}u(0)$. Here is $e^{At}$ for matrices !

(15)

Matrix exponential $e^{At}$ $e^{At}=I+At+\frac{1}{2}(At)^{2}+\frac{1}{6}(At)^{3}+\cdots$ (15)

Its $t$ derivative is $Ae^{At}$ $A+A^{2}t+\frac{1}{2}A^{3}t^{2}+\cdots=Ae^{At}$

Its eigenvalues are $e^{\lambda t}$ $(I+At+\frac{1}{2}(At)^{2}+\cdots)x=(1+\lambda t+\frac{1}{2}(\lambda t)^{2}+\cdots)x$

Then $u(t)=e^{At}u(0)$ solves $\frac{du}{dt}=Ae^{At}u(0)=Au(t)$,

<!-- page 288 -->

The number that divides $(At)^{n}$ is “$n$ factorial”. This is $n!=(1)(2)\cdots(n-1)(n)$. The factorials after 1, 2, 6 are $4!=24$ and $5!=120$. They grow quickly. The series always converges and its derivative is always $Ae^{At}$. Therefore $e^{At}u(0)$ solves the differential equation with one quick formula—even if there is a shortage of eigenvectors.

This chapter emphasizes how to find $\boldsymbol{u}(t)=e^{A t}\boldsymbol{u}(0)$ by diagonalization. Assume $A$ does have $n$ independent eigenvectors, so we can substitute $A=X\Lambda X^{-1}$ into the series for $e^{A t}$. Whenever $X\Lambda X^{-1}X\Lambda X^{-1}$ appears, cancel $X^{-1}X$ in the middle :

Use the series $e^{At}=I+X\Lambda X^{-1}t+\frac{1}{2}(X\Lambda X^{-1}t)(X\Lambda X^{-1}t)+\cdots$
Factor out $X$ and $X^{-1}=X[I+\Lambda t+\frac{1}{2}(\Lambda t)^{2}+\cdots]X^{-1}$

$e^{At}$ is diagonalized !

$$
e^{At}=Xe^{\Lambda t}X^{-1}.
$$

$e^{At}$ has the same eigenvector matrix $X$ as $A$. Then $\Lambda$ is a diagonal matrix and so is $e^{\Lambda t}$. The numbers $e^{\lambda_it}$ are on the diagonal. Multiply $Xe^{\Lambda t}X^{-1}u(0)$ to recognize $u(t)$:

$$
e^{At}\boldsymbol{u}(0)=Xe^{\Lambda t}X^{-1}\boldsymbol{u}(0)=\left[\boldsymbol{x}_{1}~\cdots~\boldsymbol{x}_{n}\right]\left[\begin{array}{ccc}e^{\lambda_1t}&&\\&\ddots&\\&&e^{\lambda_nt}\end{array}\right]\left[\begin{array}{c}c_{1}\\\vdots\\c_{n}\end{array}\right].\tag{16}
$$

This solution $e^{At}u(0)$ is the same answer that came in equation (6) from three steps :

1. $u(0)=c_{1}x_{1}+\cdots+c_{n}x_{n}=Xc$. Here we need n independent eigenvectors.

2. Multiply each $x_{i}$ by its growth factor $e^{\lambda_it}$ to follow it forward in time.

3. The best form of $u(t)=e^{At}u(0)$ is $u(t)=c_{1}e^{\lambda_1t}x_{1}+\cdots+c_{n}e^{\lambda_nt}x_{n}$. (17)

Example 4 Use the infinite series to find $e^{At}$ for $A=\begin{bmatrix}0&1\\-1&0\end{bmatrix}$. Notice that $A^{4}=I$:

$$
A=\begin{bmatrix}&1\\-1&\end{bmatrix}\quad A^{2}=\begin{bmatrix}-1&\\&-1\end{bmatrix}\quad A^{3}=\begin{bmatrix}&-1\\1&\end{bmatrix}\quad A^{4}=\begin{bmatrix}1&\\&1\end{bmatrix}.
$$

$A^{5},A^{6},A^{7},A^{8}$ will be a repeat of $A,A^{2},A^{3},A^{4}$. The top right corner has 1, 0, -1, 0 repeating over and over in powers of A. Then $t-\frac{1}{6}t^{3}$ starts the infinite series for e At in that top right corner, and $1-\frac{1}{2}t^{2}$ starts the top left corner:

$$
e^{At}=I+At+\frac{1}{2}(At)^{2}+\frac{1}{6}(At)^{3}+\cdots=\begin{bmatrix}1-\frac{1}{2}t^{2}+\cdots&t-\frac{1}{6}t^{3}+\cdots\\-t+\frac{1}{6}t^{3}-\cdots&1-\frac{1}{2}t^{2}+\cdots\end{bmatrix}.
$$

That matrix $e^{At}$ shows the infinite series for $\cos t$ and $\sin t$: perfect.

$$
A=\begin{bmatrix}0&1\\-1&0\end{bmatrix}
$$

$$
e^{A t}=\begin{bmatrix}\cos t&\sin t\\-\sin t&\cos t\end{bmatrix}.\tag{18}
$$

<!-- page 289 -->

This $A$ is antisymmetric ($\boldsymbol{A}^{\mathrm{T}}=-\boldsymbol{A}$). Its exponential $e^{At}$ is an orthogonal matrix. The eigenvalues of $A$ are $i$ and $-i$. Then the eigenvalues of $e^{At}$ are $e^{it}$ and $e^{-it}$.

1 The inverse of $e^{At}$ is always $e^{-At}$.

2 The eigenvalues of $e^{At}$ are always $e^{\lambda t}$.

3 When $A$ is antisymmetric, $e^{At}$ is orthogonal. Inverse = transpose = $e^{-At}$.

Antisymmetric is the same as skew-symmetric: $A^{T}=-A$. Now $A$ has pure imaginary eigenvalues like $i$ and $-i$. Then $e^{At}$ has eigenvalues like $e^{it}$ and $e^{-it}$. Their absolute value is $|\lambda|=1$: neutral stability, pure oscillation, energy is conserved. So $||u(t)||=||u(0)||$.

If $A$ is triangular, the eigenvector matrix $X$ is also triangular. So are $X^{-1}$ and $e^{At}$. The solution $\boldsymbol{u}(t)$ is a combination of eigenvectors. Its short form is $e^{At}\boldsymbol{u}(0)$.

Example 5 Solve $\frac{du}{dt}=Au=\begin{bmatrix}1&1\\0&2\end{bmatrix}u$ starting from $u(0)=\begin{bmatrix}2\\1\end{bmatrix}$ at t = 0.

Solution The eigenvalues 1 and 2 are on the diagonal of $A$ (since $A$ is triangular). The eigenvectors are $(1,0)$ and $(1,1)$. Then $e^{At}$ produces $u(t)$ for every $u(0)$:

$$
\boldsymbol{u}(t)=Xe^{\Lambda t}X^{-1}\boldsymbol{u}(0)\text{ is }\begin{bmatrix}1&1\\0&1\end{bmatrix}\begin{bmatrix}e^{t}&\\&e^{2t}\end{bmatrix}\begin{bmatrix}1&-1\\0&1\end{bmatrix}\boldsymbol{u}(0)=\begin{bmatrix}e^{t}&e^{2t}-e^{t}\\0&e^{2t}\end{bmatrix}\boldsymbol{u}(0).
$$

That last matrix is $e^{At}$. It is nice because $A$ is triangular. The situation is the same as for $Ax=b$ and inverses. We don't need $A^{-1}$ to find $x$, and we don't need $e^{At}$ to solve $du/dt=Au$. But as quick formulas for the answers, $A^{-1}b$ and $e^{At}u(0)$ are unbeatable.

Example 6 Solve $y''+4y'+3y=0$ by substituting $e^{\lambda t}$ and also by linear algebra.

Solution Substituting $y=e^{\lambda t}$ yields $(\lambda^{2}+4\lambda+3)e^{\lambda t}=0$. That quadratic factors into $\lambda^{2}+4\lambda+3=(\lambda+1)(\lambda+3)=0$. Therefore $\lambda_{1}=-1$ and $\lambda_{2}=-3$. The pure solutions are $y_{1}=e^{-t}$ and $y_{2}=e^{-3t}$. The complete solution $y=c_{1}y_{1}+c_{2}y_{2}$ approaches zero.

To use linear algebra we set $\boldsymbol{u}=(y,y')$. Then the vector equation is $\boldsymbol{u}'=A\boldsymbol{u}$:

$$
\begin{array}{c}dy/dt=y'\\dy'/dt=-3y-4y'\end{array}\text{ converts to }\quad\frac{du}{dt}=\begin{bmatrix}0&1\\-3&-4\end{bmatrix}\boldsymbol{u}.
$$

This $A$ is a "companion matrix" and its eigenvalues are again $\lambda_{1}=-1$ and $\lambda_{2}=-3$.

Same quadratic

$\det(A-\lambda I)=\begin{vmatrix}-\lambda&1\\-3&-4-\lambda\end{vmatrix}=\lambda^{2}+4\lambda+3=0.$

The eigenvectors of $A$ are $(1,\lambda_{1})$ and $(1,\lambda_{2})$. Either way, the decay in $y(t)$ comes from $e^{-t}$ and $e^{-3t}$. With constant coefficients, calculus leads to linear algebra $Ax=\lambda x$.

Example 7 Substituting $y=e^{\lambda t}$ into $y''-2y'+y=0$ gives an equation with repeated roots: $\lambda^{2}-2\lambda+1=0$ is $(\lambda-1)^{2}=0$ with $\lambda=1,1$. A differential equations course would propose $e^{t}$ and $te^{t}$ as two independent solutions. Here we discover why.

<!-- page 290 -->

Linear algebra reduces $y''=2y'-y$ to a vector equation for $\boldsymbol{u}=(y,y')$:

$$
\frac{d}{dt}\left[\begin{array}{c}y\\y'\end{array}\right]=\left[\begin{array}{c}y'\\2y'-y\end{array}\right]\quad\text{is}\quad\frac{d\boldsymbol{u}}{dt}=A\boldsymbol{u}=\left[\begin{array}{cc}-\boldsymbol{1}&\boldsymbol{2}\end{array}\right]\boldsymbol{u}.\tag{20}
$$

A has a repeated eigenvalue $\lambda=1,1$ with trace = 2 and det A = 1. The only eigenvectors are multiples of $x=(1,1)$. Diagonalization is not possible. This matrix A has only one line of eigenvectors. So we compute $e^{At}$ from its definition as a series :

Short series

$$
\boldsymbol{e}^{\boldsymbol{A}\boldsymbol{t}}=e^{I\boldsymbol{t}}e^{(A-I)\boldsymbol{t}}=\boldsymbol{e}^{\boldsymbol{t}}[\boldsymbol{I}+(\boldsymbol{A}-\boldsymbol{I})\boldsymbol{t}].\tag{21}
$$

That “infinite” series for $e^{(A-I)t}$ ended quickly because $(A-I)^{2}$ is the zero matrix. You can see $te^{t}$ in equation (21). The first component of $e^{At}u(0)$ is our answer $y(t)$:

$$
\begin{bmatrix}y\\y'\end{bmatrix}=e^{t}\left[I+\left[\begin{array}{cc}-1&1\\-1&1\end{array}\right]t\right]\left[\begin{array}{c}y(0)\\y'(0)\end{array}\right]\qquad y(t)=e^{t}y(0)-te^{t}y(0)+te^{t}y'(0).
$$

Our last examples are really pushing the limits of a linear algebra course! The ordinary differential equation $du/dt=Au$ changes to the heat equation and the wave equation. These are partial differential equations $\partial u/\partial t=\partial^{2}u/\partial x^{2}$ and $\partial^{2}u/\partial t^{2}=\partial^{2}u/\partial x^{2}$.

Heat equation In Figure 6.8a, the temperature at the center starts at $2\sqrt{2}$. Heat diffuses into the neighboring boxes: $du/dt=Au$ (outside boxes frozen at $0^{\circ}$). The rate of heat flow between boxes is the temperature difference. From box 0, heat flows right and left at the rate $u_{1}-u_{0}$ and $u_{-1}-u_{0}$. So the flow out is $u_{1}-2u_{0}+u_{-1}$ in the second row of Au.

Wave equation $d^{2}\boldsymbol{u}/dt^{2}=A\boldsymbol{u}$ has the same eigenvectors $\boldsymbol{x}$. But now eigenvalues $\lambda<0$ lead to oscillations $e^{i\omega t}\boldsymbol{x}$ and $e^{-i\omega t}\boldsymbol{x}$. The frequencies come from $\omega^{2}=-\lambda$:

$$
\frac{d^{2}}{dt^{2}}(e^{i\omega t}\boldsymbol{x})=A(e^{i\omega t}\boldsymbol{x})\quad\text{ becomes }\quad(i\omega)^{2}e^{i\omega t}\boldsymbol{x}=\lambda e^{i\omega t}\boldsymbol{x}\quad\text{and}\quad\boldsymbol{\omega}^{2}=-\lambda.
$$

There are two square roots of $-\lambda$, so we have $e^{i\omega t}x$ and $e^{-i\omega t}x$. With three eigenvectors this makes six solutions to $u''=Au$. A combination will match the six components of $u(0)$ and $u'(0)$. Since $u'=0$ in this problem, $e^{i\omega t}x$ and $e^{-i\omega t}x$ produce $2\cos\omega tx$.

![](../images/b06d82d9ba28480dd35cc4ec.png)

*Figure 6.8: (Heat equation) Spike at t=0 diffuses away. (Wave equation) Waves on a string.*

<!-- page 291 -->

# Problem Set 6.5

1 Find two $\lambda$'s and $x$'s so that $u=e^{\lambda t}x$ solves $\frac{du}{dt}=\begin{bmatrix}4&3\\0&1\end{bmatrix}u$.

What combination $\boldsymbol{u}=c_{1}e^{\lambda_1t}\boldsymbol{x}_{1}+c_{2}e^{\lambda_2t}\boldsymbol{x}_{2}$ starts from $u(0)=(5,-2)$?

2 Solve Problem 1 for $\boldsymbol{u}=(y,z)$ by back substitution, $z$ before $y$:

Solve $\frac{dz}{dt}=z$ from $z(0)=-2$. Then solve $\frac{dy}{dt}=4y+3z$ from $y(0)=5$.

The solution for $y$ will be a combination of $e^{4t}$ and $e^{t}$. The $\lambda$'s are 4 and 1.

(a) If every column of $A$ adds to zero, why is $\lambda=0$ an eigenvalue?

(b) With negative diagonal and positive off-diagonal adding to zero, $u'=Au$ will be a “continuous” Markov equation. Find the eigenvalues and eigenvectors, and the steady state as $t\to\infty$

$$
\text{Solve}\quad\frac{d\boldsymbol{u}}{dt}=\begin{bmatrix}-2&3\\2&-3\end{bmatrix}\boldsymbol{u}\quad\text{with}\quad\boldsymbol{u}(0)=\begin{bmatrix}4\\1\end{bmatrix}.\quad\text{What is }\boldsymbol{u}(\infty)?
$$

4 A door is opened between rooms that hold $v(0)=30$ people and $w(0)=10$ people. The movement between rooms is proportional to the difference v - w:

$$
\frac{dv}{dt}=w-v\quad\text{and}\quad\frac{dw}{dt}=v-w.
$$

Show that the total $v+w$ is constant (40 people). Find the matrix in $d\boldsymbol{u}/dt=A\boldsymbol{u}$ and its eigenvalues and eigenvectors. What are $v$ and $w$ at $t=1$ and $t=\infty$?

5 Reverse the diffusion of people in Problem 4 to $d\boldsymbol{u}/dt=-A\boldsymbol{u}$:

$$
\frac{dv}{dt}=v-w\quad\text{and}\quad\frac{dw}{dt}=w-v.
$$

The total $v+w$ still remains constant. How are the $\lambda$'s changed now that $A$ is changed to $-A$? But show that $v(t)$ grows to infinity from $v(0)=30$.

6 $A=\begin{bmatrix}a&1\\1&a\end{bmatrix}$ has real eigenvalues but $B=\begin{bmatrix}b&-1\\1&b\end{bmatrix}$ has complex eigenvalues:
Find the conditions on $a$ and $b$ (real) so that all solutions of $du/dt = Au$ and $dv/dt = Bv$ approach zero as $t\to\infty$: Re $\lambda<0$ for all eigenvalues.

7 Suppose $P$ is the projection matrix onto the $45^{\circ}$ line $y=x$ in $\mathbf{R}^{2}$. What are its eigenvalues? If $d\boldsymbol{u}/dt=-P\boldsymbol{u}$ (notice minus sign) can you find the limit of $\boldsymbol{u}(t)$ at $t=\infty$ starting from $\boldsymbol{u}(0)=(3,1)$?

<!-- page 292 -->

8 The rabbit population shows fast growth (from $6r$) but loss to wolves (from $-2w$). The wolf population always grows in this model ($-w^{2}$ would control wolves):

$$
\frac{dr}{dt}=6r-2w\quad\text{and}\quad\frac{dw}{dt}=2r+w.
$$

Find the eigenvalues and eigenvectors. If $r(0)=w(0)=30$ what are the populations at time $t$? After a long time, what is the ratio of rabbits to wolves?

9 (a) Write $(4,0)$ as a combination $c_{1}x_{1}+c_{2}x_{2}$ of these two eigenvectors of $A$:

$$
\begin{bmatrix}0&1\\-1&0\end{bmatrix}\begin{bmatrix}1\\i\end{bmatrix}=i\begin{bmatrix}1\\i\end{bmatrix}\qquad\begin{bmatrix}0&1\\-1&0\end{bmatrix}\begin{bmatrix}1\\-i\end{bmatrix}=-i\begin{bmatrix}1\\-i\end{bmatrix}.
$$

(b) The solution to $d\boldsymbol{u}/dt=A\boldsymbol{u}$ starting from $(4,0)$ is $c_{1}e^{it}\boldsymbol{x}_{1}+c_{2}e^{-it}\boldsymbol{x}_{2}$. Substitute $e^{it}=\cos t+i\sin t$ and $e^{-it}=\cos t-i\sin t$ to find $\boldsymbol{u}(t)$.

10 Find $A$ to change $y''=5y'+4y$ into a vector equation for $u=(y,y')$:

$$
\frac{d\boldsymbol{u}}{dt}=\begin{bmatrix}y'\\y''\end{bmatrix}=\begin{bmatrix}&\\\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}=A\boldsymbol{u}.
$$

What are the eigenvalues of $A$? Find them also from $y''=5y'+4y$ with $y=e^{\lambda t}$.

11 The solution to $y''=0$ is a straight line $y=C+Dt$. Convert to a matrix equation:

$$
\frac{d}{dt}\begin{bmatrix}y\\y'\end{bmatrix}=\begin{bmatrix}0&1\\0&0\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}\text{ has the solution }\begin{bmatrix}y\\y'\end{bmatrix}=e^{At}\begin{bmatrix}y(0)\\y'(0)\end{bmatrix}.
$$

This matrix $A$ has $\lambda=0,0$ and it cannot be diagonalized. Find $A^{2}$ and compute $e^{At}=I+At+\frac{1}{2}A^{2}t^{2}+\cdots$. Multiply your $e^{At}$ times $(y(0),y'(0))$ to check the straight line $y(t)=y(0)+y'(0)t$.

12 Substitute $y=e^{\lambda t}$ into $y''=6y'-9y$ to show that $\lambda=3$ is a repeated root. This is trouble; we need a second solution after $e^{3t}$. The matrix equation is

$$
\frac{d}{dt}\begin{bmatrix}y\\y'\end{bmatrix}=\begin{bmatrix}0&1\\-9&6\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}.
$$

Show that this matrix has $\lambda=3,3$ and only one line of eigenvectors. Trouble here too. Check that $y=te^{3t}$ is a second solution to $y''=6y'-9y$.

Note In linear algebra the serious danger is a shortage of eigenvectors. Our eigenvectors $(1,\lambda_{1})$ and $(1,\lambda_{2})$ are the same if $\lambda_{1}=\lambda_{2}$. Then we can't diagonalize A. In this case we don't yet have two independent solutions to $du/dt=Au$.

In differential equations the danger is also a repeated $\lambda$. After $y=e^{\lambda t}$, a second solution has to be found. It turns out to be $y=te^{\lambda t}$. This “impure” solution (with an extra $t$) appears in the matrix exponential $e^{At}$. Example 7 showed how.

<!-- page 293 -->

13 (a) Write down two familiar functions that solve the equation $d^{2}y/dt^{2}=-9y$. Which one starts with $y(0)=3$ and $y'(0)=0$?

(b) This second-order equation $y''=-9y$ produces a vector equation $u'=Au$:

$$
\boldsymbol{u}=\begin{bmatrix}y\\y'\end{bmatrix}\qquad\frac{d\boldsymbol{u}}{dt}=\begin{bmatrix}y'\\y''\end{bmatrix}=\begin{bmatrix}0&1\\-9&0\end{bmatrix}\begin{bmatrix}y\\y'\end{bmatrix}=A\boldsymbol{u}.
$$

Find $\boldsymbol{u}(t)$ by using the eigenvalues and eigenvectors of $A$: $\boldsymbol{u}(0)=(3,0)$.

14 The matrix in this question is skew-symmetric ($A^{T}=-A$):

$$
\frac{d\boldsymbol{u}}{dt}=\begin{bmatrix}0&c&-b\\-c&0&a\\b&-a&0\end{bmatrix}\boldsymbol{u}\quad\text{ or }\quad\begin{array}{l}u_{1}^{\prime}=cu_{2}-bu_{3}\\u_{2}^{\prime}=au_{3}-cu_{1}\\u_{3}^{\prime}=bu_{1}-au_{2}.\end{array}
$$

(a) The derivative of $\|\boldsymbol{u}(t)\|^{2}=u_{1}^{2}+u_{2}^{2}+u_{3}^{2}$ is $2u_{1}u_{1}^{\prime}+2u_{2}u_{2}^{\prime}+2u_{3}u_{3}^{\prime}$. Substitute $u_{1}^{\prime},u_{2}^{\prime},u_{3}^{\prime}$ to get zero. Then $\|\boldsymbol{u}(t)\|^{2}$ stays equal to $\|\boldsymbol{u}(0)\|^{2}$.

(b) $A^{\mathrm{T}}=-A$ makes $Q=e^{At}$ orthogonal. Prove $Q^{\mathrm{T}}=e^{-At}$ from the series for $Q$.

15 A particular solution to $d\boldsymbol{u}/dt=A\boldsymbol{u}-\boldsymbol{b}$ is $\boldsymbol{u}_{p}=A^{-1}\boldsymbol{b}$, if $A$ is invertible. The usual solutions to $d\boldsymbol{u}/dt=A\boldsymbol{u}$ give $\boldsymbol{u}_{n}$. Find the complete solution $\boldsymbol{u}=\boldsymbol{u}_{p}+\boldsymbol{u}_{n}$:

(a) $\frac{du}{dt}=u-4$

(b) $\frac{d\boldsymbol{u}}{dt}=\begin{bmatrix}1&0\\1&1\end{bmatrix}\boldsymbol{u}-\begin{bmatrix}4\\6\end{bmatrix}.$

Questions 16–22 are about the matrix exponential $e^{At}$.

16 Write five terms of the infinite series for $e^{At}$. Take the t derivative of each term. Show that you have four terms of $Ae^{At}$. Conclusion: $e^{At}u_{0}$ solves $u'=Au$.
17 The matrix $B=\begin{bmatrix}0&-4\\0&0\end{bmatrix}$ has $B^{2}=0$. Find $e^{Bt}$ from a (short) infinite series. Check that the derivative of $e^{Bt}$ is $Be^{Bt}$.
18 Starting from $u(0)$ the solution at time T is $e^{AT}u(0)$. Go an additional time t to reach $e^{At}$ $e^{AT}u(0)$. This solution at time t + T can also be written as ___. Conclusion: $e^{At}$ times $e^{AT}$ equals _____.
19 If $A^{2}=A$ show that the infinite series produces $e^{At}=I+(e^{t}-1)A$.
20 Generally $e^{A}e^{B}\neq e^{B}e^{A}$. They are both different from $e^{A}+B$. Check this for

$$
A=\begin{bmatrix}1&4\\0&0\end{bmatrix}\quad B=\begin{bmatrix}0&-4\\0&0\end{bmatrix}\quad A+B=\begin{bmatrix}1&0\\0&0\end{bmatrix}.
$$

<!-- page 294 -->

21 Put $A=\begin{bmatrix}1&3\\0&0\end{bmatrix}$ into the infinite series to find $e^{At}$. First compute $A^{2}$ and $A^{n}$:

$$
e^{At}=\begin{bmatrix}1&0\\0&1\end{bmatrix}+\begin{bmatrix}t&3t\\0&0\end{bmatrix}+\frac{1}{2}\begin{bmatrix}&\\\end{bmatrix}+\cdots=\begin{bmatrix}e^{t}&\\0&\end{bmatrix}.
$$

(Recommended) Give two reasons why the matrix exponential $e^{At}$ is never singular:
(a) Write down its inverse. (b) Why are its eigenvalues $e^{\lambda t}$ nonzero?

23 $Y_{n+1}-2Y_{n}+Y_{n-1}=-(\Delta t)^{2}Y_{n}$ can be written as a one-step difference equation:

$$
Y_{n+1}=Y_{n}+\Delta tZ_{n}
$$

$$
Z_{n+1}=Z_{n}-\Delta tY_{n+1}
$$

$$
\left[\begin{array}{l l}1&0\\\Delta t&1\end{array}\right]\left[\begin{array}{l l}Y_{n+1}\\Z_{n+1}\end{array}\right]=\left[\begin{array}{l l}1&\Delta t\\0&1\end{array}\right]\left[\begin{array}{l l}Y_{n}\\Z_{n}\end{array}\right]
$$

Invert the matrix on the left side to write this as $U_{n+1}=AU_{n}$. Show that $\det A=1$. Choose the large time step $\Delta t=1$ and find the eigenvalues $\lambda_{1}$ and $\lambda_{2}=\overline{\lambda}_{1}$ of $A$:

$$
A=\begin{bmatrix}1&1\\-1&0\end{bmatrix}\text{ has }|\lambda_{1}|=|\lambda_{2}|=1.\text{ Show that }A^{6}=I\text{ so }u_{6}=u_{0}\text{ exactly.}
$$

24 That leapfrog method in Problem 23 is very successful for small time steps $\Delta t$. But find the eigenvalues of $A$ for $\Delta t=\sqrt{2}$ and 2. Any time step $\Delta t>2$ will lead to $|\lambda|>1$, and the powers in $U_{n}=A^{n}U_{0}$ will explode.

$$
A=\begin{bmatrix}1&\sqrt{2}\\-\sqrt{2}&-1\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&2\\-2&-3\end{bmatrix}\quad\begin{array}{l}\textbf{borderline}\\\textbf{unstable}\end{array}
$$

25 A very good idea for $y''=-y$ is the trapezoidal method (half forward/half back). This may be the best way to keep $(Y_{n},Z_{n})$ exactly on a circle.

Trapezoidal $\left[\begin{array}{cc}1&-\Delta t/2\\\Delta t/2&1\end{array}\right]\left[\begin{array}{c}Y_{n+1}\\Z_{n+1}\end{array}\right]=\left[\begin{array}{cc}1&\Delta t/2\\-\Delta t/2&1\end{array}\right]\left[\begin{array}{c}Y_{n}\\Z_{n}\end{array}\right].$

(a) Invert the left matrix to write this equation as $U_{n+1}=AU_{n}$. Show that $A$ is an orthogonal matrix: $A^{T}A=I$. These points $U_{n}$ never leave the circle. $A=(I-B)^{-1}(I+B)$ is always an orthogonal matrix if $B^{T}=-B$.

(b) (Optional MATLAB) Take 32 steps from $\boldsymbol{U}_{0}=(1,0)$ to $\boldsymbol{U}_{32}$ with $\Delta t=2\pi/32$. Is $\boldsymbol{U}_{32}=\boldsymbol{U}_{0}$? I think there is a small error.

26 Explain one of these three proofs that the square of $e^{A}$ is $e^{2A}$.

1. Solving with $e^{A}$ from $t=0$ to 1 and then 1 to 2 agrees with $e^{2A}$ from 0 to 2.

2. The squared series $(I+A+\frac{A^{2}}{2}+\cdots)^{2}$ matches $I+2A+\frac{(2A)^{2}}{2}+\cdots=e^{2A}$.

3. If $A$ can be diagonalized then $(Xe^{\Lambda}X^{-1})(Xe^{\Lambda}X^{-1})=Xe^{2\Lambda}X^{-1}.$

<!-- page 295 -->

# Computing the Eigenvalues : The QR Algorithm

This page is about a very remarkable algorithm that finds the eigenvalues of $A$. The steps are easy to understand. Starting from $A$, we take a big step to a similar matrix $A_{0}=B^{-1}AB$ (remember that similar matrices have the same eigenvalues). If $A_{0}$ were a triangular matrix, then its eigenvalues would be along its main diagonal and the problem would be solved.

This first step to $A_{0}$ can get close to triangular, but we have to allow one extra nonzero diagonal. This is Step 1 and we omit the details of $B$:

$$
A_{0}=B^{-1}AB=\begin{bmatrix}a_{11}&a_{12}&\cdot&\cdot&a_{1n}\\\boldsymbol{a_{21}}&a_{22}&\cdot&\cdot&a_{2n}\\0&\boldsymbol{a_{32}}&\cdot&\cdot&a_{3n}\\0&0&\cdot&\cdot&\cdot\\0&0&\cdot&a_{n\,n-1}&a_{nn}\end{bmatrix}
$$

$A_{0}$ is a Hessenberg matrix: one nonzero subdiagonal. All the steps to $A_{1},A_{2},\ldots$ will produce Hessenberg matrices. The magic is to make that subdiagonal smaller and smaller. Then the diagonal entries of the matrices $A_{1},A_{2},\ldots$ approach the eigenvalues of $A$. Every step has the form $A_{k+1}=B_{k}^{-1}A_{k}B_{k}$, so all the $A$'s are similar matrices—which guarantees no change in the eigenvalues.

The most beautiful and important matrices $A$ are symmetric. In that case every step preserves the symmetry, provided $B$ is an orthogonal matrix with $Q^{-1}=Q^{T}$:

$$
\text{If }A^{\text{T}}=A\text{ then }A_{0}^{\text{T}}=(Q^{-1}AQ)^{\text{T}}=(Q^{\text{T}}AQ)^{\text{T}}=Q^{\text{T}}AQ=Q^{-1}AQ=A_{0}.\tag{22}
$$

Symmetry tells us : If there is only one nonzero subdiagonal, then there is only one nonzero superdiagonal. In other words, every step to $A_{k+1}=B_{k}^{-1}A_{k}B_{k}=Q_{k}^{-1}A_{k}Q_{k}$ will have only three nonzero diagonals. The computations are fast and so is the convergence.

Now we are ready to explain the step from $A_{k}$ to $A_{k+1}=B_{k}^{-1}A_{k}B_{k}$. It begins with a Gram-Schmidt orthogonalization $A_{k}=Q_{k}R_{k}$. Remember from Section 4.4 that $Q_{k}$ is orthogonal and $R_{k}$ is upper triangular. To find $A_{k+1}$ we reverse those factors:

$$
QR\ algorithm\qquad A_{k+1}=R_{k}Q_{k}=Q_{k}^{-1}A_{k}Q_{k}\tag{23}
$$

$A_{k+1}$ has the same eigenvalues as $A_{k}$ (similar matrices). By equation (22), $A_{k+1}$ is symmetric if $A_{k}$ is symmetric—because $Q_{k}$ is orthogonal. The magic (that we will justify only by an example) is that the subdiagonals of $A_{1},A_{2},\ldots$ become smaller and smaller. The $A$'s all have the same eigenvalues, which begin to appear quickly on the main diagonal.

Example

$$
A_{0}=\left[\begin{array}{cc}\cos\theta&\sin\theta\\\sin\theta&0\end{array}\right]=QR=\left[\begin{array}{cc}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{array}\right]\left[\begin{array}{cc}1&\cos\theta\sin\theta\\0&-\sin^{2}\theta\end{array}\right]
$$

Reversing the factors to $RQ$ produces $A_{1}$, with the same eigenvalues as $A_{0}$. But look how the off-diagonal entries have dropped from $\sin\theta$ to $-\sin^{3}\theta$:

$$
A_{1}=RQ=\left[\begin{array}{rr}1&\cos\theta\sin\theta\\0&-\sin^{2}\theta\end{array}\right]\left[\begin{array}{rr}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{array}\right]=\left[\begin{array}{rr}\cos\theta(1+\sin^{2}\theta)&-\sin^{3}\theta\\-\sin^{3}\theta&-\sin^{2}\theta\cos\theta\end{array}\right]
$$

<!-- page 296 -->

Check: The trace is still $\cos\theta$ as in $A_{0}$. The determinant is still $-\sin^{2}\theta$, But the off-diagonal term has dropped from $\sin\theta$ in $A_{0}$ to $-\sin^{3}\theta$ in $A_{1}$. We are seeing cubic convergence (very rare)! The new matrix $A_{1}$ is nearly diagonal, and its last entry $-\sin^{2}\theta\cos\theta$ is very close to a true eigenvalue of $A_{0}$ and $A_{1}$.

It helped that the $(2,2)$ entry of $A_{0}$ was zero. If not, we can always shift $A_{0}$ by a matrix $cI$ to achieve $(A_{0})_{22}=0$, and shift back at the end of the step. The “$QR$ algorithm with shifts” is a numerical success—very far from the original bad idea of computing the characteristic polynomial $\det(A-\lambda I)$ and finding its roots. That is a failure.

Computational linear algebra is a well-developed subject with excellent textbooks of its own. We mention two books here, and many more on the website.

Numerical Linear Algebra, SIAM, 1997, L.N. Trefethen and David Bau

And a comprehensive textbook of 756 valuable pages is

Matrix Computations, 4th Ed., Gene Golub and Charles van Loan, Johns Hopkins.

# Thoughts about Differential Equations

Constant coefficient linear equations are the simplest to solve. This Section 6.5 shows you part of a differential equations course, but there is more. Here are two highlights:

1. The second order equation $mu''+bu'+ku=0$ has major importance in applications. The exponents $\lambda$ in the solutions $u=e^{\lambda t}$ solve $m\lambda^{2}+b\lambda+k=0$. Underdamping $b^{2}<4mk$ Critical damping $b^{2}=4mk$ Overdamping $b^{2}>4mk$ This decides whether $\lambda_{1}$ and $\lambda_{2}$ are real roots or repeated roots or complex roots. With complex $\lambda=a+i\omega$ the solution $u(t)$ oscillates from $e^{i\omega t}$ as it decays from $e^{at}$.

2. Our equations had no forcing term $f(t)$. We were finding the “nullspace solution”. To $u_{n}(t)$ we need to add a particular solution $u_{p}(t)$ that balances the force $f(t)$. This solution can also be discovered and studied by Laplace transform:

Input $f(s)$ at time $s$

Growth factor $e^{A(t-s)}$

Add up outputs at time t

$$
\boldsymbol{u}_{\text{particular}}=\int_{0}^{t}e^{A(t-s)}f(s)ds.
$$

In real applications, nonlinear differential equations are solved numerically. A method with good accuracy is “Runge-Kutta”. The constant solutions to $du/dt=f(u)$ are $u(t)=Y$ with $f(Y)=0$. Then $du/dt=0$: no movement. Far from Y, the computer takes over.

This basic course is the subject of my textbook (a companion to this one) on Differential Equations and Linear Algebra. The website is math.mit.edu/dela.

The individual sections of that book are described in a series of short videos, and a parallel series about numerical solutions was prepared by Cleve Moler:

ocw.mit.edu/resources/res-18-009-learn-differential-equations-up-close-with-gilbert-strang-and-cleve-moler-fall-2015/

www.mathworks.com/academia/courseware/learn-differential-equations.html
