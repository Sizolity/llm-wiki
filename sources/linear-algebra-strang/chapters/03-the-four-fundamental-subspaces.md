<!-- 来源: linear-algebra-strang.pdf | PDF 页: 95-153 | 第 3 章 四个基本子空间（印刷页 84–142） | engine: OXR API -->

<!-- page 95 -->

# 3 The Four Fundamental Subspaces

3.1 Vector Spaces and Subspaces

3.2 The Nullspace of $A$: Solving $Ax=0$

3.3 The Complete Solution to Ax = b

3.4 Independence, Basis, and Dimension

3.5 Dimensions of the Four Subspaces

Section 3.1 opens with a pure algebra question. How do we define a “vector space”? Looking at $\mathbf{R}^{3}$, the key operations are $\boldsymbol{v}+\boldsymbol{w}$ and $c\boldsymbol{v}$. They are connected by simple laws like $c(\boldsymbol{v}+\boldsymbol{w})=c\boldsymbol{v}+c\boldsymbol{w}$. We must be able to add $\boldsymbol{v}+\boldsymbol{w}$, and multiply by $c$. Section 3.1 will give eight rules that the vectors $\boldsymbol{v}$ and the scalars $c$ must satisfy.

Notice that $v$ and $w$ could be matrices ! We can add matrices and we can add functions (and multiply by $c$). So we can have matrix spaces and function spaces. And inside $R^{n}$, we could allow only vectors $x$ that satisfy $Ax=0$. That produces the “nullspace of $A$”. All combinations of solutions to $Ax=0$ are also solutions : The nullspace is a subspace.

Linear algebra gives us a way to solve $Ax=0$. The best system is elimination: Simplify $Ax=0$ to $Rx=0$. Then $A=CR$ tells us how each dependent column of $A$ is a combination of the first $r$ independent columns in $C$. One column is a combination of other columns! Right there we have a special solution to $Ax=0$.

Finally comes the idea of a basis : A set of vectors that perfectly describes the space. Their combinations give one and only one way to produce every vector in the space. The $r$ independent columns of $A$ are a basis for $\mathbf{C}(A)$. The $n-r$ special solutions to $Ax=0$ are a basis for $\mathbf{N}(A)$. Those subspaces $\mathbf{C}$ and $\mathbf{N}$ have “dimensions” $r$ and $n-r$.

Chapter 2 was about square invertible matrices. All four of the matrices in $PA=LU$ had full rank $r=m=n$. The column space and row space of $A$ were the full space $\mathbf{R}^{n}$. The nullspaces of $A$ and $A^{\mathrm{T}}$ contained only the zero vector.

Chapter 3 moves to a higher level! It may be the most important chapter in the book. Every $m$ by $n$ matrix is allowed, and there will surely be nonzero solutions to $Ax=0$ if $n>m$. Notice that this nullspace of $A$ is not like the column space and row space. The nullspace starts with equations $Ax=0$, not with columns or rows from $A$.

The prime goal of this chapter is the “Fundamental Theorem of Linear Algebra”. In Section 3.5 this connects the four subspaces and their dimensions $r,r,n-r,m-r$.

Column space of $A$, row space of $A$, nullspace of $A$, nullspace of $A^{T}$.
I hope the picture that goes with it makes the Fundamental Theorem easy to remember.

<!-- page 96 -->

# 3.1 Vector Spaces and Subspaces

1 Requirement: All linear combinations $cv+dw$ must stay in the vector space.

2 The row space of $A$ is “spanned” by the rows of $A$. The columns of $A$ span $\mathbf{C}(A)$.

3 Matrices $M_{1}$ to $M_{N}$ and functions $f_{1}$ to $f_{N}$ span matrix spaces and function spaces.

Start with the vector spaces $\mathbf{R}^{1}$, $\mathbf{R}^{2}$, $\mathbf{R}^{3}$, $\ldots$. The space $\mathbf{R}^{n}$ contains all column vectors $\boldsymbol{v}$ of length $n$. The components $v_{1}$ to $v_{n}$ are real numbers. When complex numbers like $v_{1}=2+3i$ are allowed, the spaces become $\mathbf{C}^{1}$, $\mathbf{C}^{2}$, $\mathbf{C}^{3}$, $\ldots$. We know how to add vectors $\boldsymbol{v}$ and $\boldsymbol{w}$ in $\mathbf{R}^{n}$. We know how to multiply a vector by a number $c$ or $d$ to get $c\boldsymbol{v}$ or $d\boldsymbol{w}$. So we can find linear combinations $c\boldsymbol{v}+d\boldsymbol{w}$ in the vector space $\mathbf{R}^{n}$.

This operation of “linear combinations” is fundamental for any vector space. It must satisfy eight rules. Those eight rules are listed at the start of Problem Set 3.1 — they begin with $v+w=w+v$ and they are easy to check in $R^{n}$. They don’t need to be memorized!

One important requirement : All linear combinations $cv+dw$ stay in the vector space. The set of all positive vectors $(v_{1},\ldots,v_{n})$ with every $v_{i}>0$ is not a vector space. The set of solutions to $Ax=(1,1,\ldots,1)$ is not a vector space. A line in $\mathbf{R}^{n}$ is not a vector space unless it goes through the center point $(0,0,\ldots,0)$.

If the line does go through $\mathbf{O}$, we can multiply points on the line by any number $c$. And we can add points on the line—without leaving the line. That line through $\mathbf{O}$ in $\mathbf{R}^{n}$ shows the idea of a subspace: A vector space inside another vector space.

# Examples of Vector Spaces

This book is mainly about the vector spaces $\mathbf{R}^{n}$ and their subspaces like lines and planes. The space $\mathbf{Z}$ that only contains the zero vector $\mathbf{0}=(0,0,\ldots,0)$ counts as a subspace! Combinations $c\mathbf{0}+d\mathbf{0}$ are still $\mathbf{0}$ (inside the subspace). $\mathbf{Z}$ is the smallest vector space. We often see $\mathbf{Z}$ as the nullspace of an invertible matrix: If the only solution to $A\mathbf{x}=\mathbf{0}$ is the zero vector $\mathbf{x}=\mathbf{0}$, then the columns are independent and the nullspace of $A$ is $\mathbf{Z}$.

We can certainly accept vector spaces of matrices. The space $\mathbf{R}^{3\times3}$ contains all 3 by 3 matrices. We can take combinations $cA+dB$ of those matrices. They easily satisfy the eight rules. One subspace would be the 3 by 3 matrices with all 9 entries equal—a “line of matrices”. $\mathbf{S}=$ all symmetric 3 by 3 matrices is also a subspace: $A+B$ stays symmetric. But the invertible matrices are not a subspace. Why not?

We can also accept vector spaces of functions. The line of functions $y=ce^{x}$ (any $c$) would be a “line in function space”. That line contains all the solutions to the differential equation $dy/dx=y$. Another function space contains all quadratics $y=a+bx+cx^{2}$. Those are the solutions to $d^{3}y/dx^{3}=0$. You see how linear differential equations replace linear algebraic equations $Ax=0$ when we move into function space.

In some way the space of all 3 by 3 matrices is essentially the same space as $\mathbf{R}^{9}$. The space of functions $f(x)=a+bx+cx^{2}$ is essentially the same as $\mathbf{R}^{3}$.

<!-- page 97 -->

Linear combinations of the matrices and functions are safely in those spaces. This book will stay almost entirely with ordinary column vectors and not functions.
To repeat: The word “space” means that all linear combinations of the vectors or matrices or functions stay inside the space.

# Subspaces of Vector Spaces

At different times, we will ask you to think of matrices and functions as vectors. But at all times, the vectors that we need most are ordinary column vectors. They are vectors with $n$ components—but maybe not all of the vectors with $n$ components. There are important vector spaces inside $\mathbf{R}^{n}$. Those are subspaces of $\mathbf{R}^{n}$.

Start with the usual three-dimensional space $\mathbf{R}^{3}$. Choose a plane through the origin $(0,0,0)$. That plane is a vector space in its own right. If we add two vectors in the plane, their sum is in the plane. If we multiply an in-plane vector by 2 or $-5$, it stays in the plane. A plane in three-dimensional space is not $\mathbf{R}^{2}$ (even if it looks like $\mathbf{R}^{2}$). The vectors have three components and they belong to $\mathbf{R}^{3}$. The plane is a vector space inside $\mathbf{R}^{3}$.

This illustrates one of the most fundamental ideas in linear algebra. The plane going through $(0,0,0)$ is a subspace of the full vector space $\mathbf{R}^{3}$.

DEFINITION A subspace of a vector space is a set of vectors (including 0) that satisfies two requirements: If v and w are vectors in the subspace and c is any scalar, then

(i) $v+w$ is in the subspace (ii) $cv$ is in the subspace

In other words, the set of vectors is “closed” under addition $v+w$ and multiplication $cv$ (and $dw$). Those operations leave us in the subspace. We can also subtract, because $-w$ is in the subspace and its sum with $v$ is $v-w$. All linear combinations stay in the subspace.

These operations follow the rules of the host space, so the eight required conditions are automatic. We just have to check that $cv+dw$ stays in the subspace.

First fact : Every subspace contains the zero vector. The plane in $\mathbf{R}^{3}$ has to go through $(0,0,0)$. We mention this separately, for extra emphasis, but it follows directly from rule (ii). Choose $c=0$, and that rule requires $0v$ to be in the subspace.

Planes that don't contain the origin fail those tests. Those planes are not subspaces.

Lines through the origin are also subspaces. When we multiply by 5, or add two vectors on the line, then we do stay on the line. But the line must go through $(0,0,0)$.

Another subspace is all of $\mathbf{R}^{3}$. The whole space is a subspace (of itself). Here is a list of all the possible subspaces of $\mathbf{R}^{3}$:

```
(L) Any line through $(0,0,0)$
(R$^{3}$) The whole space
(P) Any plane through $(0,0,0)$
(Z) The single vector $(0,0,0)$
```

(L) Any line through $(0,0,0)$ $(\mathbf{R}^{3})$ The whole space
(P) Any plane through $(0,0,0)$ $(\mathbf{Z})$ The single vector $(0,0,0)$

If we try to keep only part of a plane or line, the requirements for a subspace don't hold. Look at these examples in $\mathbf{R}^{2}$—they are not subspaces.

<!-- page 98 -->

Example 1 Keep only the vectors $(x,y)$ whose components are positive or zero (this is a quarter-plane). The vector $(2,3)$ is included but $(-2,-3)$ is not. So rule (ii) is violated when we try to multiply by $c=-1$. The quarter-plane is not a subspace.

Example 2 Include also the vectors whose components are both negative. Now we have two quarter-planes. Requirement (ii) is satisfied; we can multiply by any $c$. But rule (i) now fails. The sum of $v=(2,3)$ and $w=(-3,-2)$ is $(-1,1)$, which is outside both quarter-planes. Two quarter-planes don't make a subspace.

Rules (i) and (ii) involve vector addition $\boldsymbol{v}+\boldsymbol{w}$ and multiplication by scalars $c$ and $d$. The rules can be combined into a single requirement—the rule for subspaces:

A subspace containing v and w must contain all linear combinations $cv+dw$.

Example 3 Inside the vector space M of all 2 by 2 matrices, here are two subspaces:

(U) All upper triangular matrices $\begin{bmatrix}a&b\\0&d\end{bmatrix}$ (D) All diagonal matrices $\begin{bmatrix}a&0\\0&d\end{bmatrix}$.

Add any upper triangular matrices in U, and the sum is in U. Add diagonal matrices, and the sum is diagonal. In this case D is also a subspace of U! Of course the zero matrix is in these subspaces, when a, b, and d all equal zero. Z is always a subspace with one vector.
Multiples of the identity matrix also form a subspace of M. Those matrices cI form a “line of matrices” inside M. It is also inside U and D.

Is the matrix $I$ a subspace by itself? Certainly not. Only the zero matrix is. Your mind will invent more subspaces of 2 by 2 matrices—write them down for Problem 5.

# The Column Space of A

The most important subspaces are tied directly to a matrix $A$. We are trying to solve $Ax=b$. We want to describe the good right sides $b$—the vectors that can be written as $A$ times some vector $x$. Those $b$'s form the “column space” of $A$.

Remember that $Ax$ is a combination of the columns of $A$. To get every possible $b$, we use every possible $x$. Start with the columns of $A$ and take all their linear combinations. This produces the column space of $A$. It is a vector space made up of column vectors.

DEFINITION The column space consists of all linear combinations of the columns. Those combinations are all possible vectors $Ax$. They fill the column space $\mathbf{C}(A)$.

This column space is crucial to the whole book, and here is why. To solve $Ax=b$ is to express $b$ as a combination of the columns. The right side $b$ has to be in the column space produced by $A$, or $Ax=b$ has no solution!

The equations $Ax=b$ are solvable if and only if $b$ is in the column space of $A$.

When $b$ is in the column space $\mathbf{C}(A)$, it is a combination of the columns of $A$. The coefficients in that combination will solve $Ax=b$. The word “space” is justified by taking all combinations of the columns. This includes the zero vector in $\mathbf{R}^{m}$.

<!-- page 99 -->

Caution: The columns of $A$ do not form a subspace! The invertible matrices do not form a subspace. The singular matrices do not form a subspace. You have to include all linear combinations. The columns of $A$ “span” a subspace when we take their combinations.

# The Row Space of A

The rows of $A$ are the columns of $A^{T}$, the $n$ by $m$ transpose matrix. Since we prefer to work with column vectors, we welcome $A^{T}$—it contains rows of $A$.

# The row space of $A$ is the column space C($A^{\text{T}}$) of the transpose matrix $A^{\text{T}}$

This row space is a subspace of $\mathbf{R}^{n}$. It contains $m$ column vectors from $A^{T}$ and all their combinations. The equations $A^{T}\mathbf{y}=\mathbf{c}$ are solvable exactly when the vector $\mathbf{c}$ is in the subspace $\mathbf{C}(A^{T})=$ row space of $A$.

Chapter 1 explained why $\mathbf{C}(A)$ and $\mathbf{C}(A^{\mathrm{T}})$ both contain $r$ independent vectors and no more. Then $r=\text{rank of }A=\text{rank of }A^{\mathrm{T}}$. A new proof is in Section 3.5.

Example The row space of the rank 1 matrix $A=uv^{\mathrm{T}}$ is the line of all column vectors $cv$. This is because every column of $A^{\mathrm{T}}=vu^{\mathrm{T}}$ is a multiple of $v$. One vector $v$ spans the row space of $A$, one vector $u$ spans the column space. Those spaces are lines through 0.

# The Columns of $A$ Span the Vector Space $C(A)$

One useful new word: “Span”. Suppose we start with a set $S$ of vectors in $\mathbf{R}^{m}$. If $S$ contains only $N$ vectors, it is certainly not a subspace. But if we include all combinations of the vectors in $S$, then we have a vector space $\mathbf{V}$. In this case the set $S$ spans $\mathbf{V}$. In fact $\mathbf{V}$ is the smallest vector space containing $S$ (because we are forced to include all combinations to produce a vector space).

This is exactly what we did for the columns of $A$. Those $n$ columns span the column space $\mathbf{C}(A)=$ all combinations of the columns. Independence is not required by the word $span$. In the same way, the $m$ columns of $A^{\mathrm{T}}$ span the row space $\mathbf{C}(A^{\mathrm{T}})$.

Test question. Show that the invertible 2 by 2 matrices span $\mathbf{R}^{2\times2}=\mathbf{all}\mathbf{2}$ by $\mathbf{2}'\mathbf{s}$.

Examples If the $n$ by $n$ matrix $A$ is invertible, then its columns span $\mathbf{R}^{n}$.

The invertible 3 by 3 matrices span the whole matrix space $\mathbf{R}^{3\times3}$.

The singular (not invertible) 3 by 3 matrices also span $\mathbf{R}^{3\times3}$.

Next comes the nullspace $\mathbf{N}(A)$ and that requires new ideas. We start with $Ax=0$ (m equations and not n vectors). The solutions $x$ to those equations give the nullspace. It is a vector space because $Ax=0$ and $Ay=0$ lead to $A(cx+dy)=0$. But we have to work to find those solutions $x$ and $y$.

Test question: When do ten vectors span $\mathbf{R}^{5}$? This is very possible. But not any ten.

<!-- page 100 -->

# Problem Set 3.1

The first problems 1–7 are about vector spaces in general. The vectors in those spaces are not necessarily column vectors. In the definition of a vector space, vector addition $x+y$ and scalar multiplication $cx$ must obey the following eight rules :

(1) $x+y=y+x$

(2) $x+(y+z)=(x+y)+z$

(3) There is a unique “zero vector” such that $x+0=x$ for all $x$

(4) For each $x$ there is a unique vector $-x$ such that $x+(-x)=0$

(5) 1 times $x$ equals $x$

(6) $(c_{1}c_{2})\boldsymbol{x}=c_{1}(c_{2}\boldsymbol{x})$

rules (1) to (4) are about $x+y$

(7) $c(x+y)=cx+cy$

rules (5) to (6) are about $cx$

(8) $(c_{1}+c_{2})x=c_{1}x+c_{2}x.$

rules (7) to (8) connect them

1 Suppose $(x_{1},x_{2})+(y_{1},y_{2})$ is defined to be $(x_{1}+y_{2},x_{2}+y_{1})$. With the usual multiplication $cx=(cx_{1},cx_{2})$, which of the eight conditions are not satisfied?

2 Suppose the multiplication $cx$ is defined to produce $(cx_{1},0)$ instead of $(cx_{1},cx_{2})$. With the usual addition in $\mathbf{R}^{2}$, are the eight conditions satisfied ?

3 (a) Which rules are broken if we keep only the positive numbers $x>0$ in $\mathbf{R}^{1}$? Every $c$ must be allowed. This half-line is not a subspace.

(b) The positive numbers with $x+y$ and $cx$ redefined to equal the usual $xy$ and $x^{c}$ do satisfy the eight rules. Test rule 7 when c = 3, x = 2, y = 1. (Then $x+y=2$ and $cx=8$.) Which number acts as the “zero vector” in this space?

4 The matrix $A=\begin{bmatrix}2&-2\\2&-2\end{bmatrix}$ is a “vector” in the space M of all 2 by 2 matrices. Write down the zero vector in this space, the vector $\frac{1}{2}A$, and the vector -A. What matrices are in the smallest subspace containing A (the subspace spanned by A)?

5 (a) Describe a subspace of M that contains $A=\begin{bmatrix}1&0\\0&0\end{bmatrix}$ but not $B=\begin{bmatrix}0&0\\0&-1\end{bmatrix}$.
(b) If a subspace of M does contain A and B, must it contain the identity matrix?
(c) Describe a subspace of M that contains no nonzero diagonal matrices.

<!-- page 101 -->

6 The functions $f(x)=x^{2}$ and $g(x)=5x$ are “vectors” in F. This is the vector space of all real functions. (The functions are defined for $-\infty<x<\infty$.) The combination $3f(x)-4g(x)$ is the function $h(x)=$ ___.

7 Which rule is broken if multiplying $f(x)$ by $c$ gives the function $f(cx)$? Keep the usual addition $f(x)+g(x)$.

Questions 8–15 are about the “subspace requirements”: $x+y$ and $cx$ (and then all linear combinations $cx+dy$) stay in the subspace.

8 One subspace requirement can be met while the other fails. Show this by finding

(a) A set of vectors in $\mathbf{R}^{2}$ for which $x+y$ stays in the set but $\frac{1}{2}x$ may be outside.

(b) A set of vectors in $\mathbf{R}^{2}$ (other than two quarter-planes) for which every $c\boldsymbol{x}$ stays in the set but $\boldsymbol{x}+\boldsymbol{y}$ may be outside.

9 Which of these subsets of $\mathbf{R}^{3}$ are actually subspaces? They all span subspaces!

(a) The plane of vectors $(b_{1},b_{2},b_{3})$ with $b_{1}=b_{2}$.

(b) The plane of vectors with $b_{1}=1$.

(c) The vectors with $b_{1}b_{2}b_{3}=0$.

(d) All linear combinations of $v=(1,4,0)$ and $w=(2,2,2)$.

(e) All vectors that satisfy $b_{1}+b_{2}+b_{3}=0$.

(f) All vectors with $b_{1}\leq b_{2}\leq b_{3}$.

10 Describe the smallest subspace of the matrix space M that contains

(a) $\begin{bmatrix}1&0\\0&0\end{bmatrix}$ and $\begin{bmatrix}0&1\\0&0\end{bmatrix}$

(b)$\begin{bmatrix}1&1\\0&0\end{bmatrix}$

(c)$\begin{bmatrix}1&1\\1&1\end{bmatrix}$ and $\begin{bmatrix}1&0\\0&1\end{bmatrix}$.

11 Let $P$ be the plane in $\mathbf{R}^{3}$ with equation $x+y-2z=4$. The origin $(0,0,0)$ is not in $P$! Find two vectors in $P$ and check that their sum is not in $P$.

12 Let $\mathbf{P}_{0}$ be the plane through $(0,0,0)$ parallel to the previous plane $P$. What is the equation for $\mathbf{P}_{0}$? Find two vectors in $\mathbf{P}_{0}$ and check that their sum is in $\mathbf{P}_{0}$.

13 Suppose P is a plane through $(0,0,0)$ and L is a line through $(0,0,0)$. The smallest vector space containing both P and L is either _____ or _____.

14 (a) Show that the set of invertible matrices in M is not a subspace.

(b) Show that the set of singular matrices in M is not a subspace.

<!-- page 102 -->

15 True or false (check addition in each case by an example):

(a) The symmetric matrices in $\mathbf{M}$ (with $A^{\mathrm{T}}=A$) form a subspace.

(b) The skew-symmetric matrices in $\mathbf{M}$ (with $A^{\mathrm{T}}=-A$) form a subspace.

(c) The unsymmetric matrices in $\mathbf{M}$ (with $A^{\mathrm{T}}\neq A$) span a subspace.

# Questions 16–26 are about column spaces $C(A)$ and the equation $Ax=b$.

16 Describe the column spaces (lines or planes) of these particular matrices:

$$
A=\begin{bmatrix}1&2\\0&0\\0&0\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}1&0\\0&2\\0&0\end{bmatrix}\quad\text{and}\quad C=\begin{bmatrix}1&0\\2&0\\0&0\end{bmatrix}.
$$

17 For which right sides (find a condition on $b_{1},b_{2},b_{3}$) are these systems solvable?

$$
(a)\begin{bmatrix}1&4&2\\2&8&4\\-1&-4&-2\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}
$$

(b) $\begin{pmatrix}1&4\\2&9\\-1&-4\end{pmatrix}\begin{bmatrix}x_{1}\\x_{2}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}.$

18 Adding row 1 of A to row 2 produces B. Adding column 1 to column 2 produces C. A combination of the columns of (B or C?) is also a combination of the columns of A. Which two matrices have the same column _____?

$$
A=\begin{bmatrix}1&2\\2&4\end{bmatrix}\text{ and }B=\begin{bmatrix}1&2\\3&6\end{bmatrix}\text{ and }C=\begin{bmatrix}1&3\\2&6\end{bmatrix}.
$$

19 For which $(b_{1},b_{2},b_{3})$ do these systems have a solution? Then $b$ is in $\mathbf{C}(A)$.

$$
\begin{bmatrix}1&1&1\\0&1&1\\0&0&1\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}1&1&1\\0&1&1\\0&0&0\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}1&1&1\\0&0&1\\0&0&1\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}.
$$

20 (Recommended) If we add an extra column b to a matrix A, then the column space gets larger unless _____. Give an example where the column space gets larger and an example where it doesn't. Why is Ax = b solvable exactly when the column space doesn't get larger? Then that space is the same for A and [A b].

21 The columns of $AB$ are combinations of the columns of $A$. This means: The column space of $AB$ is contained in (possibly equal to) the column space of $A$. Give an example where the column spaces of $A$ and $AB$ are not equal.

<!-- page 103 -->

22 Suppose $Ax=b$ and $Ay=b^{*}$ are both solvable. Then $Az=b+b^{*}$ is solvable. What is $z$? This translates into: If $b$ and $b^{*}$ are in the column space $\mathbf{C}(A)$, then $b+b^{*}$ is in $\mathbf{C}(A)$. That is a requirement for a vector space.

23 If $A$ is any 5 by 5 invertible matrix, then its column space is _____. Why?

24 True or false (with a counterexample if false):

(a) The vectors $\boldsymbol{b}$ that are not in the column space $\mathbf{C}(A)$ form a subspace.

(b) If $\mathbf{C}(A)$ contains only the zero vector, then $A$ is the zero matrix.

(c) The column space of $2A$ equals the column space of $A$.

(d) The column space of A - I equals the column space of A (test this).

25 Construct a 3 by 3 matrix whose column space contains $(1,1,0)$ and $(1,0,1)$ but not $(1,1,1)$. Construct a 3 by 3 matrix whose column space is only a line.

26 If the 9 by 12 system $Ax=b$ is solvable for every $b$, then $\mathbf{C}(A)=$ ___.

# Challenge Problems

27 Suppose $\mathbf{S}$ and $\mathbf{T}$ are two subspaces of a vector space V.

(a) Definition: The sum $S+T$ contains all sums $s+t$ of a vector $s$ in $S$ and a vector $t$ in $T$. Show that $S+T$ satisfies the requirements for a vector space. Addition and scalar multiplication stay inside $S+T$.

(b) If $\mathbf{S}$ and $\mathbf{T}$ are lines in $\mathbf{R}^{m}$, what is the difference between $\mathbf{S}+\mathbf{T}$ and $\mathbf{S}\cup\mathbf{T}$? That union contains all vectors from $\mathbf{S}$ or $\mathbf{T}$ or both. Explain this statement: The span of $\mathbf{S}\cup\mathbf{T}$ is $\mathbf{S}+\mathbf{T}$. (Section 3.4 returns to this word “span”.)

28 If S is the column space of A and T is C(B), then $S+T$ is the column space of what matrix M? The columns of A and B and M are all in $R^{m}$. I don't think $A+B$ is always a correct M. We want the columns of M to span $S+T$.

29 Show that the matrices $A$ and $\begin{bmatrix}A&AB\end{bmatrix}$ (with extra columns) have the same column space. But find a square matrix with $\mathbf{C}(A^{2})$ smaller than $\mathbf{C}(A)$. Important point:
An $n$ by $n$ matrix has $\mathbf{C}(A)=\mathbf{R}^{n}$ exactly when $A$ is an _____ matrix.

30 Find another independent solution (after $y=e^{x}$) to the second order differential equation $d^{2}y/dx^{2}=y$. Find two independent solutions to $d^{2}y/dx^{2}=-y$.
Then the 2-dimensional solution space contains all linear combinations $y=$ ___.

31 Suppose $V$ and $W$ are two subspaces of $\mathbf{R}^{n}$. Their “intersection” $V\cap W$ contains the vectors that are in both subspaces. (Notice that the zero vector is in $V$ and $W$.) Show that $V\cap W$ is a subspace by testing the requirement: If $x$ and $y$ are in $V\cap W$, why is $cx+dy$ in $V\cap W$?

<!-- page 104 -->

# 3.2 Computing the Nullspace by Elimination: $A=CR$

1 The nullspace $\mathbf{N}(A)$ in $\mathbf{R}^{n}$ contains all solutions $x$ to $Ax=0$. This includes $x=0$.

2 Elimination from $A$ to $R_{0}$ to $R$ does not change the nullspace: $\mathbf{N}(A)=\mathbf{N}(R_{0})=\mathbf{N}(R)$.

3 The reduced row echelon form $R_{0}=r\mathbf{e}\mathbf{f}(A)$ has I in r columns and F in n-r columns.

4 If column $j$ is dependent on previous columns, $Ax=0$ has a “special solution” with $x_{j}=1$.

5 The $n-r$ special solutions to $Ax=0$ contain $-F$ and $I$ (page 97).

6 Every short wide matrix with $m<n$ has nonzero solutions to $Ax=0$ in its nullspace.

This section finds all solutions to $Ax=0$. When $A$ is a square invertible matrix (in this case its rank is $r=n$), the only solution is $x=0$. Then the nullspace only contains the zero vector: the columns of $A$ are independent. But in general $A$ has $r$ independent columns ($r=$ rank). The other $n-r$ columns of $A$ are combinations of those independent columns. We will find $n-r$ vectors in the nullspace of $A$—special solutions to $Ax=0$.

With square invertible matrices, Chapter 2 simplified $A$ to an upper triangular $U$. For matrices of all shapes, elimination will simplify $Ax=0$ to an “echelon form” $Rx=0$. (Actually $R=I$ when $A$ is invertible, so elimination is now going further than $L$ and $U$: as far as it can.) We begin with two examples of $R$, to show where we are going.

Here is a matrix $R$ of rank $r=2$. It has $n=4$ columns so we look for $n-r=4-2=2$ independent solutions to $Rx=0$. The nullspace $\mathbf{N}(R)$ will have dimension 2.

Example 1 $R=\begin{bmatrix}I&F\end{bmatrix}P=\begin{bmatrix}1&0&3&5\\0&1&4&6\end{bmatrix}$ $Rx=0$ is $x_{1}+3x_{3}+5x_{4}=0$ $x_{2}+4x_{3}+6x_{4}=0$

Two “special solutions” are easy to find, when $x_{3}$ and $x_{4}$ are $1$ and $0$ or $0$ and $1$.

Set $x_{3}=1$ and $x_{4}=0$. Equation 1 gives $x_{1}=-3$. Equation 2 gives $x_{2}=-4$.

Set $x_{3}=0$ and $x_{4}=1$. Equation 1 gives $x_{3}=-5$. Equation 2 gives $x_{2}=-6$.

These two special solutions $s_{1}=(-3,-4,1,0)$ and $s_{2}=(-5,-6,0,1)$ are in the nullspace of $R$. They give $Rs_{1}=0$ and $Rs_{2}=0$. Any combination of those two solutions will also be in the nullspace. The matrix $R$ times the vector $x=c_{1}s_{1}+c_{2}s_{2}$ produces zero. Soon we will call those special solutions $s_{1}$ and $s_{2}$ a basis for the nullspace.

That matrix $R$ was easy to work with. Its first two columns contained the identity matrix ($P$ was just $I$). $R$ is an example of a matrix in “reduced row echelon form”. We will give one more example to show a variation $R_{0}$ that is still in reduced row echelon form and still simple. The subscript in $R_{0}$ indicates that there can also be rows of zeros.

<!-- page 105 -->

Example 2

$$
R_{0}=\left[\begin{array}{c c c c}{\mathbf{1}}&{7}&{\mathbf{0}}&{8}\\ {\mathbf{0}}&{0}&{\mathbf{1}}&{9}\\ {\mathbf{0}}&{0}&{\mathbf{0}}&{0}\end{array}\right]
$$

$$
R_{0}\boldsymbol{x}=\boldsymbol{0}\text{ is }\begin{aligned}x_{1}+7x_{2}+0x_{3}+8x_{4}&=0\\x_{3}+9x_{4}&=0\\0&=0\end{aligned}
$$

Now the identity matrix is inside columns 1 and 3. And row 3 is all zero. This still counts as a reduced row echelon form—elimination can’t make it simpler. The 1’s in the identity matrix are still the first nonzeros in their rows. The word “echelon” refers to the “staircase” of 1’s. Any zero rows always come last in $R_{0}$.

The special solutions still have 1 and 0 for the “free variables”—which are $x_{2}$ and $x_{4}$.

$$
\text{Set }x_{2}=1\text{ and }x_{4}=0.\quad\text{Equation 1 gives }x_{1}=-7.\quad\text{Equation 2 gives }x_{3}=0.
$$

$$
\text{Set }x_{2}=0\text{ and }x_{4}=1.\quad\text{Equation 1 gives }x_{1}=-8.\quad\text{Equation 2 gives }x_{3}=-9.
$$

Those special solutions are now $s_{1}=(-7,1,0,0)$ and $s_{2}=(-8,0,-9,1)$. For the free variables $x_{2}$ and $x_{4}$, we freely choose 1, 0 and then 0, 1. Then the equations $R_{0}x=0$ tell us $x_{1}$ and $x_{3}$. If we want to keep I in columns 1 and 2, we need a permutation P.

Here is the plan for this section of the book. We start with any $m$ by $n$ matrix $A$. We apply elimination (to be explained). That changes $A$ into its reduced row echelon form $R_{0}=\text{rref}(A)$. Our two examples showed the simplest form $R_{0}=R$, and then the most general form when $R_{0}$ may have zero rows. Removing all zero rows of $R_{0}$ leaves $R$.

<table><tr><td>r,m,n=2,2,4</td><td>Simplest case</td><td>R = [ I &amp; F ]</td><td>as in</td><td>[ 1 0 3 5 0 1 4 6 ]</td></tr><tr><td>r,m,n=2,3,4</td><td>General case</td><td>R0 = [ I &amp; F 0 &amp; 0 ] P</td><td>as in</td><td>[ 1 7 0 8 0 0 1 9 0 0 0 0 ]</td></tr></table>

$$
\begin{array}{l}r,m,n=2,2,4\\\text{ }r,m,n=2,3,4\end{array}\text{ }\boxed{\begin{array}{l}\text{ Simplest case }\quad R=\left[\begin{array}{cccc}I&F\end{array}\right]\quad\quad\text{ as in }\left[\begin{array}{cccc}1&0&3&5\\0&1&4&6\end{array}\right]}\text{ }\\\text{ }r,m,n=2,3,4\text{ }\boxed{\begin{array}{l}\text{ General case }\quad R_{0}=\left[\begin{array}{cccc}I&F\\0&0\end{array}\right]P\quad\text{ as in }\left[\begin{array}{cccc}1&7&0&8\\0&0&1&9\\0&0&0&0\end{array}\right]\end{array}}
$$

$I$ and $F$ have $r$ rows. The reduced matrix $R_{0}$ and the original $A$ have $m$ rows. So $R_{0}$ has $m-r$ rows of zeros. When we remove those zero rows, we have $\boldsymbol{R}=\left[\begin{array}{cc}I&F\end{array}\right]\boldsymbol{P}$.
Summary In Chapter 2, $A$ was square and invertible. Elimination on $A\boldsymbol{x}=\boldsymbol{b}$ stopped at $U\boldsymbol{x}=\boldsymbol{c}$ (upper triangular $U$). Then back-substitution solved for $\boldsymbol{x}$.

Here we allow any matrix $A$ of rank $r$. Elimination continues until we reach an $r$ by $r$ identity matrix $I$, as in Chapter 1. (We didn't know about elimination then, but we somehow produced the first $r$ independent columns of $A$ in $C$.) Now we go from $A$ to $C$ and $R$.

Key question for each new column: Is it dependent on the previous columns?
In this section, $Ax=0$ becomes $Rx=0$ and we find the nullspace. In Section 3.3, $Ax=b$ becomes $Rx=d$ and we find all solutions. Our examples showed $R$ after elimination has done all it can to simplify $A$. We will soon see those steps to $R$.

Appendix 9 summarizes $rref(A)$ as the key step to $A=CR$ and solving $Ax=0$.

<!-- page 106 -->

# Elimination from $A$ to $\operatorname{rref}(A)$ : Reduced Row Echelon Form

How does elimination work? In any order, we may execute these three different steps :

1. Subtract a multiple of one row from another row (above or below!)

2. Multiply a row by any nonzero number

3. Exchange any rows.

Let me stay with Examples 1 and 2, the simplest case $R$ and the general case $R_{0}$. Here is a 2 by 4 matrix $A$ that elimination reduces to our 2 by 4 example $R=\begin{bmatrix}I&F\end{bmatrix}$.

$$
A=\left[\begin{array}{c c c c}1&2&11&17\\3&7&37&57\end{array}\right]\to\left[\begin{array}{c c c c}1&2&11&17\\0&1&4&6\end{array}\right]\to\left[\begin{array}{c c c c}1&0&3&5\\0&1&4&6\end{array}\right]=R
$$

Elimination starts with column 1. It subtracts 3 times row 1 from row 2. That produces the zero in the middle matrix. Now column 1 is set (the corner pivot was $A_{11}=1$ which is what we want). Moving to column 2, we subtract 2 times the new row 2 from row 1. Upward elimination produces the second zero in $R$. Now $R$ starts with the $r$ by $r$ identity matrix $I$. The rank is $r=2$ and elimination on this matrix $A$ is complete.

What did elimination actually do? It inverted the leading 2 by 2 matrix $W=\begin{bmatrix}1&2\\3&7\end{bmatrix}$. The matrix $W$ at the start of $A$ became $I$ at the start of $R$:

Multiply $W^{-1}A=W^{-1}\begin{bmatrix}W&H\end{bmatrix}$ to produce $R=\begin{bmatrix}I&W^{-1}H\end{bmatrix}=\begin{bmatrix}I&F\end{bmatrix}$.

We always knew that the dependent columns of $A$ (in $H$) would be some combination of the independent columns (in $W$). Now we see that $H=WF$. The matrix $F$ is telling us how to combine the independent columns of $A$ to produce the dependent columns. We can understand the echelon form $R$ and the role of $F$!

$$
\textbf{Dependent columns}\quad\boldsymbol{H}=\left[\begin{array}{cc}11&17\\37&57\end{array}\right]=\boldsymbol{W}\boldsymbol{F}=\left[\begin{array}{cc}1&2\\3&7\end{array}\right]\text{ times }\left[\begin{array}{cc}3&5\\4&6\end{array}\right].
$$

However you compute $R$ from $A$, you always reach the same $R$. $R$ is completely determined by $A$ (even if there are different elimination steps that lead from $A$ to $R$).

1 The first $r$ independent columns of $A$ locate the columns of $R$ containing $I$ The permutation $P$ puts those columns into their correct places in $A$.

2 The remaining columns $F$ in $R$ are determined by the equation $H=WF$: $(\text{Dependent columns of }A)=(\text{Independent columns of }A)$ times $F$

3 The last $m-r$ rows of $R_{0}$ are rows of zeros.

Example 2 Come back to the matrix $A$ that leads to our second reduced echelon form $R_{0}$. Both $A$ and $R_{0}$ are 3 by 4 matrices of rank $r=2$. Watch each step of elimination:

$$
A=\left[\begin{array}{l l 1&7&3&35\\2&14&6&70\\2&14&9&97\end{array}\right]\to\left[\begin{array}{l l 1&7&3&35\\\mathbf{0}&\mathbf{0}&\mathbf{0}&\mathbf{0}\\\mathbf{0}&\mathbf{0}&\mathbf{3}&27\end{array}\right]\to\left[\begin{array}{l l 1&7&\mathbf{0}&\mathbf{8}\\0&0&0&0\\0&0&3&27\end{array}\right]\to\left[\begin{array}{l l 1&7&\mathbf{0}&8\\\mathbf{0}&0&\mathbf{1}&9\\0&0&0&0\end{array}\right]=R_{\mathbf{0}}
$$

<!-- page 107 -->

# Elimination Column by Column : The Steps from $A$ to $R_{0}$

After those examples, here is an algorithm ! Elimination goes a column at a time, from left to right. After $k$ columns, that part of the matrix is in its own rref form and we are ready for column $k+1$. This new column has an upper part $u$ and a lower part $\ell$.

$$
\textbf{First}\boldsymbol{k}+\boldsymbol{1}\textbf{ columns}\qquad\left[\begin{array}{cc}I_{k}&F_{k}\\0&0\end{array}\right]P_{k}\quad\text{followed by}\quad\left[\begin{array}{c}\boldsymbol{u}\\\ell\end{array}\right].
$$

The big question is: Does this new column $k+1$ join with $I_{k}$ or $F_{k}$?

If $\ell$ is all zeros, the new column is dependent on the first $k$ columns. Then $u$ joins with $F_{k}$ to produce $F_{k+1}$ in the next step to column $k+2$.

If $\ell$ is not all zero, the new column is independent of the first $k$ columns. Pick any nonzero in $\ell$ (preferably the largest) as the pivot. Move that row of $A$ up into row $k+1$. Then subtract multiples of that pivot row to zero out (by standard elimination) all the rest of column $k+1$. (That step is expected to change the columns after $k+1$.) Column $k+1$ joins with $I_{k}$ to produce $I_{k+1}$. We are ready for column $k+2$.

At the end of elimination, we have a most desirable list of column numbers. They tell us the first $r$ independent columns of $A$. Those are the columns of $C$. They led to the identity matrix $I_{r\text{ by }r}$ in the row factor $R$ of $A=CR$.

Example 2 showed the three allowed row operations in elimination from $A$ to $R_{0}$ :

1) Subtract a multiple of one row from another row (below or above)
2) Divide a row like $\begin{bmatrix}0&0&3&27\end{bmatrix}$ by its first nonzero entry (to reach pivot = 1)
3) Exchange rows (to move all zero rows to the bottom of $R_{0}$)

A different series of steps could reach the same $R_{0}$. But that result $R_{0}=\text{rref}(A)$ can't change. The pieces of $R_{0}$ are all fully determined by the original matrix $A$.

$R_{0}$ had a zero row in Example 2 because $A$ has rank $r=2$

I is in columns 1 and 3 of $R_{0}$ because those are the first independent columns of A

F in columns 2, 4 of R combines columns 1, 3 of A to give its dependent columns 2, 4

$$
C\times F=\left[\begin{array}{cc}1&3\\2&6\\2&9\end{array}\right]\left[\begin{array}{cc}7&8\\0&9\end{array}\right]=\left[\begin{array}{cc}7&35\\14&70\\14&97\end{array}\right]=\begin{array}{l}\textbf{dependent}\\\textbf{columns}\\\textbf{2 and 4 of A}\end{array}
$$

We could never have seen in Chapter 1 that $(35,70,97)$ combines columns 1 and 3 of $A$.
Please remember how the matrix $R$ shows us the nullspace of $A$. To solve $Ax=0$ we just have to solve $Rx=0$. This is easy because of the identity matrix inside $R$.

<!-- page 108 -->

# The Matrix Factorization $A=CR$ and the Nullspace

This is our chance to complete Chapter 1. That chapter introduced the factorization $A=CR$ by small examples: We learned the meaning of independent columns, but we had no systematic way to find them. Now we have a way: Apply elimination to reduce $A$ to $R_{0}$. Then $I$ in $R_{0}$ locates the matrix $C$ of independent columns in $A$. And removing any zero rows from $R_{0}$ produces the row matrix $R$ in $A=CR$.

We find two special solutions $s_{1}$ and $s_{2}$—one solution for every column of $F$ in $R$.

# Example 2 again

$$
Rs_{1}=0\quad\left[\begin{array}{c c c c}1&7&0&8\\0&0&1&9\end{array}\right]\left[\begin{array}{c}-7\\1\\0\\0\end{array}\right]=\left[\begin{array}{c}0\\0\end{array}\right]\quad\begin{array}{c}\text{Put 1 and 0}\\\text{in positions 2 and 4}\end{array}
$$

$$
Rs_{2}=0\quad\left[\begin{array}{c c c c}1&7&0&8\\0&0&1&9\end{array}\right]\left[\begin{array}{c}-8\\0\\-9\\1\end{array}\right]=\left[\begin{array}{c}0\\0\end{array}\right]\quad\text{Put 0 and 1 in positions 2 and 4}
$$

I think $s_{1}$ and $s_{2}$ are easiest to see using the matrices $-F$ and $I$ and $P^{T}$.

The two special solutions to $\begin{bmatrix}I&F\end{bmatrix}\boldsymbol{x}=\boldsymbol{0}$ are the columns of $\begin{bmatrix}-F\\I\end{bmatrix}$ in Example 1
The special solutions to $\begin{bmatrix}I&F\end{bmatrix}P\boldsymbol{x}=\boldsymbol{0}$ are the columns of $P^{T}\begin{bmatrix}-F\\I\end{bmatrix}$ in Example 2

The first one is easy because the permutation is $P=I$. The second one is correct because $PP^{\mathrm{T}}$ is the identity matrix for any permutation matrix $P$:

$$
Rx=0\quad\left[\begin{array}{cc}I&F\end{array}\right]P\text{ times }P^{\text{T}}\left[\begin{array}{c}-F\\I\end{array}\right]\text{ reduces to }\left[\begin{array}{cc}I&F\end{array}\right]\left[\begin{array}{c}-F\\I\end{array}\right]=\left[\begin{array}{c}0\end{array}\right]
$$

Review Suppose the $m$ by $n$ matrix $A$ has rank $r$. To find the $n-r$ special solutions to $Ax=0$, compute the reduced row echelon form $R_{0}$ of $A$. Remove the $m-r$ zero rows of $R_{0}$ to produce $R=\begin{bmatrix}I&F\end{bmatrix}P$ and $A=CR$. Then the special solutions to $Ax=0$ are the $n-r$ columns of $P^{T}\begin{bmatrix}-F\\I\end{bmatrix}$. Please see the last page of Chapter 3.

Example 3 Elimination on $A$ gives $R_{0}$ and $R$. Then $R$ reveals the nullspace of $A$.

$$
A=\left[\begin{array}{l l l}1&2&1\\2&4&5\\3&6&9\end{array}\right]\to\left[\begin{array}{l l l}1&2&1\\0&0&3\\0&0&6\end{array}\right]\to\left[\begin{array}{l l l}1&2&0\\0&0&1\\0&0&0\end{array}\right]=R_{0}\text{ with rank 2}
$$

Then $R=\begin{bmatrix}1&2&0\\0&0&1\end{bmatrix}$ and the independent columns of $A$ and $R_{0}$ and $R$ are 1 and 3.

<!-- page 109 -->

To solve $A\boldsymbol{x}=\boldsymbol{0}$ and $R\boldsymbol{x}=\boldsymbol{0}$, set $x_{2}=1$. Solve for $x_{1}=-2$ and $x_{3}=0$. Special solution $\boldsymbol{s}=(-2,1,0)$. All solutions $\boldsymbol{x}=(-2c,c,0)$. And here is $A=CR$.

$$
A=\left[\begin{array}{l l l}1&2&1\\2&4&5\\3&6&9\end{array}\right]=CR=\left[\begin{array}{l l l}1&1\\2&5\\3&9\end{array}\right]\left[\begin{array}{l l l}1&2&0\\0&0&1\end{array}\right]=\begin{array}{l l l}\text{(column basis)}&\text{(row basis)}\\\text{in }C&\text{in }R\end{array}
$$

Can you write each row of $A$ as a combination of the rows of $R$? Yes. Just use $A=CR$. The three rows of $A$ are the three rows of $C$ times the two rows of $R$.

For many matrices, the only solution to $Ax=0$ is $x=0$. The columns of $A$ are independent. The nullspace $\mathbf{N}(A)$ contains only the zero vector: no special solutions. The only combination of the columns that produces $Ax=0$ is the zero combination $x=0$.

This case of a zero nullspace $\mathbf{Z}$ is of the greatest importance. It says that the columns of $A$ are independent. No combination of columns gives the zero vector (except $x=0$). But this can't happen if $n>m$. We can't have $n$ independent columns in $\mathbf{R}^{m}$.

Important Suppose $A$ has more columns than rows. With $n>m$ there is at least one free variable. The system $Ax=0$ has at least one nonzero solution.

Suppose $Ax=0$ has more unknowns than equations $(n>m)$. There must be at least $n-m$ free columns. $Ax=0$ must have nonzero solutions in $\mathbf{N}(A)$.

The nullspace is a subspace. Its “dimension” is the number of free variables. This central idea—the dimension of a subspace—is explained in Section 3.5 of this chapter.

Example 4 Find the nullspaces of $A,B,M$ and the two special solutions to $Mx=0$.

$$
A=\begin{bmatrix}1&2\\3&8\end{bmatrix}\quad B=\begin{bmatrix}A\\2A\end{bmatrix}=\begin{bmatrix}1&2\\3&8\\2&4\\6&16\end{bmatrix}\quad M=\begin{bmatrix}A&2A\end{bmatrix}=\begin{bmatrix}1&2&2&4\\3&8&6&16\end{bmatrix}.
$$

Solution The equation $Ax=0$ has only the zero solution $x=0$. The nullspace is $Z$. It contains only the single point $x=0$ in $R^{2}$. This fact comes from elimination:

$$
A\boldsymbol{x}=\begin{bmatrix}1&2\\3&8\end{bmatrix}\to\begin{bmatrix}1&2\\0&2\end{bmatrix}\to\begin{bmatrix}1&0\\0&1\end{bmatrix}=R=I\quad\text{No free variables, no }F
$$

$A$ is invertible. There are no special solutions. Both columns of this matrix have pivots.
The rectangular matrix $B$ has the same nullspace $\mathbf{Z}$. The first two equations in $Bx=0$ again require $x=0$. The last two equations would also force $x=0$. When we add extra equations (giving extra rows), the nullspace certainly cannot become larger. Extra rows impose more conditions on the vectors $x$ in the nullspace.

The rectangular matrix $M$ is different. It has extra columns instead of extra rows. The solution vector $x$ has four components. Elimination will produce pivots in the first two columns of $M$. The last two columns of $M$ are “free”. They don’t have pivots.

<!-- page 110 -->

3.2. Computing the Nullspace by Elimination: $A=CR$

$$
M=\left[\begin{array}{l l l l}1&2&2&4\\3&8&6&16\end{array}\right]
$$

$$
R=\begin{bmatrix}1&0&2&0\\0&1&0&2\end{bmatrix}=\begin{bmatrix}I&F\end{bmatrix}
$$

For the free variables $x_{3}$ and $x_{4}$, we make special choices of ones and zeros. First $x_{3}=1$, $x_{4}=0$ and second $x_{3}=0$, $x_{4}=1$. The pivot variables $x_{1}$ and $x_{2}$ are determined by the equation $Rx=0$. We get two special solutions in the nullspace of $M$. This is also the nullspace of $R$: elimination doesn't change solutions.

Special solutions to Mx = 0
$R=\begin{bmatrix}1&0&2&0\\0&1&0&2\end{bmatrix}$ $s_{1}=\begin{bmatrix}-2\\0\\1\\0\end{bmatrix}$ and $s_{2}=\begin{bmatrix}0\\-2\\0\\1\end{bmatrix}$ $\leftarrow$ 2 pivot
$\leftarrow$ variables
$\leftarrow$ 2 free
$\leftarrow$ variables

# Block Elimination in Three Steps: Final Thoughts

The special value of matrix notation is to show the big picture. So far we have described elimination as it is usually executed, a column at a time. But if we work with blocks of the original $A$, then block elimination can be described in three quick steps. $A$ has rank $r$.
Step 1 Exchange columns of $A$ by $P_{C}$ and exchange rows of $A$ by $P_{R}$ to put the $r$ independent columns first and $r$ independent rows first in $P_{R}AP_{C}$.

$$
P_{R}AP_{C}=\left[\begin{array}{cc}W&H\\J&K\end{array}\right]\qquad C=\left[\begin{array}{cc}W\\J\end{array}\right]\mathrm{~and~}B=\left[\begin{array}{cc}W&H\end{array}\right]\mathrm{~have~full~rank~}r
$$

Step 2 Multiply the $r$ top rows by $W^{-1}$ to produce $W^{-1}B=\begin{bmatrix}I&W^{-1}H\end{bmatrix}=\begin{bmatrix}I&F\end{bmatrix}$
Step 3 Subtract $J\begin{bmatrix}I&W^{-1}H\end{bmatrix}$ from the $m-r$ lower rows $\begin{bmatrix}J&K\end{bmatrix}$ to produce $\begin{bmatrix}0&0\end{bmatrix}$
The result of Steps 1, 2, 3 is the reduced row echelon form $R_{0}$

$$
P_{R}AP_{C}=\left[\begin{array}{cc}W&H\\J&K\end{array}\right]\to\left[\begin{array}{cc}I&W^{-1}H\\J&K\end{array}\right]\to\left[\begin{array}{cc}I&W^{-1}H\\0&0\end{array}\right]=R_{0}\tag{1}
$$

There are two facts that need explanation. They led to Step 2 and Step 3:

# 1. The $r$ by $r$ matrix $W$ is invertible

2. The blocks satisfy $JW^{-1}H=K$.

1. For the invertibility of $W$, we look back to the factorization $A=CR$. Focusing on the $r$ independent rows of $A$ that go into $B$, this is $B=WR$. Since $B$ and $R$ have rank $r$ and $W$ is $r$ by $r$, $W$ must have rank $r$ and must be invertible.

2. We know that the first $r$ rows $[I\ W^{-1}H]$ are linearly independent. Since $A$ has rank $r$, the lower rows $[J\ K]$ must be combinations of those upper rows. The combinations must be given by $J$ to get the first $r$ columns correct: $JI=J$. Then $J$ times $W^{-1}H$ must equal $K$ to make the last columns correct.

The conclusion is that $P_{R}AP_{C}=\left[\begin{array}{c}W\\J\end{array}\right]W^{-1}\left[\begin{array}{cc}W&H\end{array}\right]=CW^{-1}B$

We need that middle factor $W^{-1}$ because the columns $C$ and the rows $B$ both contain $W$.

<!-- page 111 -->

# Problem Set 3.2

1 Why do A and R = EA have the same nullspace? We know that E is invertible.

2 Find the row reduced form $R$ and the rank $r$ of $A$ and $B$ (those depend on $c$). Which are the pivot columns? Find the special solutions to $Ax=0$ and $Bx=0$.

Find special solutions

$$
A=\begin{bmatrix}1&2&1\\3&6&3\\4&8&c\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}c&c\\c&c\end{bmatrix}.
$$

3 Create a 2 by 4 matrix $R$ whose special solutions to $Rx=0$ are $s_{1}$ and $s_{2}$:

$$
s_{1}=\left[\begin{array}{c}-3\\1\\0\\0\end{array}\right]\quad\text{and}\quad s_{2}=\left[\begin{array}{c}-2\\0\\-6\\1\end{array}\right]\quad\text{pivot columns 1 and 3}\\text{free variables }x_{2}\text{ and }x_{4}\\x_{2}\text{ and }x_{4}\text{ are 1, 0 and 0, 1}
$$

Describe all 2 by 4 matrices with this nullspace $\mathbf{N}(A)$ spanned by $s_{1}$ and $s_{2}$.

4 Reduce A and B to their echelon forms R. Factor A and B into C times R.

(a) $A=\begin{bmatrix}1&2&2&4&6\\1&2&3&6&9\\0&0&1&2&3\end{bmatrix}$

$$
(b)\quad B=\begin{bmatrix}2&4&2\\0&4&4\\0&8&8\end{bmatrix}.
$$

5 For the matrix $A$ in Problem 4, find a special solution to $Rx=0$ for each free variable. Set the free variable to 1. Set the other free variables to zero. Solve $Rx=0$.

6 True or false (with reason if true or example to show it is false):

(a) A square matrix has no free variables (its columns are independent).
(b) An invertible matrix has no free variables.
(c) An $m$ by $n$ matrix has no more than $n$ pivot variables.
(d) An $m$ by $n$ matrix has no more than $m$ pivot variables.

7 C is an r by r invertible matrix and $A=[\begin{bmatrix}C&C\end{bmatrix}$. Factor A into CR and find r independent solutions to Ax=0: a basis for the nullspace of A.
8 Put as many 1's as possible in a 4 by 8 reduced echelon matrix R so that the free columns (dependent on previous columns) are (a) 2, 4, 5, 6 or (b) 1, 3, 6, 7, 8.
9 Suppose column 4 of a 3 by 5 matrix is all zero. Then $x_{4}$ is certainly a _____ variable. The special solution for this variable is the vector $\boldsymbol{x}=\underline{\hspace{2cm}}$.
10 Suppose the first and last columns of a 3 by 4 matrix are the same (not zero). Then _____ is a free variable. Find the special solution for this free variable.
11 The nullspace of a 5 by 5 matrix contains only $\boldsymbol{x}=0$ when the matrix has _____ pivots. In that case the column space is $\mathbf{R}^{5}$. Explain why.

<!-- page 112 -->

12 Suppose an $m$ by $n$ matrix has $r$ pivots. The number of special solutions is _____ by the Counting Theorem. The nullspace contains only $x=0$ when $r=$ _____. The column space is all of $R^{m}$ when the rank is $r=$ _____.

13 (Recommended) The plane $x-3y-z=12$ is parallel to $x-3y-z=0$. One particular point on this plane is $(12,0,0)$. All points on the plane have the form

$$
\begin{bmatrix}x\\y\\z\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}+y\begin{bmatrix}1\\0\end{bmatrix}+z\begin{bmatrix}0\\1\end{bmatrix}.
$$

14 Suppose column $1+\text{column }3+\text{column }5=0$ in a 4 by 5 matrix with four pivots. Which column has no pivot? What is the special solution? Describe $\mathbf{N}(A)$.

# Questions 15–20 ask for matrices (if possible) with specific properties.

Construct a matrix for which $\mathbf{N}(A)=$ all combinations of $(2,2,1,0)$ and $(3,1,0,1)$.

Construct $A$ so that $\mathbf{N}(A)=$ all multiples of $(4,3,2,1)$. Its rank is _____.

Construct a matrix whose column space contains $(1,1,5)$ and $(0,3,1)$ and whose nullspace contains $(1,1,2)$.

Construct a matrix whose column space contains $(1,1,0)$ and $(0,1,1)$ and whose nullspace contains $(1,0,1)$.

Construct a 2 by 2 matrix whose nullspace equals its column space. This is possible.

Why does no 3 by 3 matrix have a nullspace that equals its column space?

If $AB=0$ then the column space of $B$ is contained in the _____ of $A$. Why?

The reduced form $R$ of a 3 by 3 matrix with randomly chosen entries is almost sure to be _____. What $R$ is virtually certain if the random $A$ is 4 by 3?

If $\mathbf{N}(A)=$ all multiples of $x=(2,1,0,1)$, what is $R$ and what is its rank?

24 If the special solutions to $Rx=0$ are in the columns of these nullspace matrices $N$, go backward to find the nonzero rows of the reduced matrices $R$:

$$
N=\begin{bmatrix}2&3\\1&0\\0&1\end{bmatrix}\quad\text{and}\quad N=\begin{bmatrix}0\\0\\1\end{bmatrix}\quad\text{and}\quad N=\begin{bmatrix}\end{bmatrix}\quad(\text{empty 3 by 1}).
$$

25 (a) What are the five 2 by 2 reduced matrices $R$ whose entries are all 0's and 1's?
(b) What are the eight 1 by 3 matrices containing only 0's and 1's? Are all eight of them reduced echelon matrices $R$?

26 If $A$ is 4 by 4 and invertible, describe the nullspace of the 4 by 8 matrix $B=[A\ A]$. Explain why $A$ and $-A$ always have the same reduced echelon form $R$.

<!-- page 113 -->

27 How is the nullspace $\mathbf{N}(C)$ related to the spaces $\mathbf{N}(A)$ and $\mathbf{N}(B)$, if $C=\begin{bmatrix}A\\B\end{bmatrix}$?

28 Find the reduced $R_{0}$ and $R$ for each of these matrices :

$$
A=\begin{bmatrix}0&0&0\\2&4&6\end{bmatrix}
$$

$$
B=\begin{bmatrix}A&A\\0&A\end{bmatrix}
$$

$$
C=\begin{bmatrix}A&A\\A&0\end{bmatrix}
$$

Suppose the 2 pivot variables come last instead of first. Describe the reduced matrix $R$ (3 columns) and the nullspace matrix $N$ containing the special solutions.

If $A$ has $r$ pivot columns, how do you know that $A^{T}$ has $r$ pivot columns? Give a 3 by 3 example with different pivot column numbers for $A$ and $A^{T}$.

31 Fill out these matrices so that they have rank 1 :

$$
A=\begin{bmatrix}a&b&c\\d&&\\g&&\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}&9\\1&&\\2&6&-3\end{bmatrix}\quad\text{and}\quad M=\begin{bmatrix}a&b\\c&\end{bmatrix}.
$$

32 If $A$ is a rank one matrix, the second row of $R$ is _____. Do an example.

33 If A has rank r, then it has an r by r submatrix S that is invertible. Remove m - r rows and n - r columns to find an invertible submatrix S inside A, B, and C. You could keep the pivot rows and pivot columns:

$$
A=\begin{bmatrix}1&2&3\\1&2&4\end{bmatrix}
$$

$$
B=\begin{bmatrix}1&2&3\\2&4&6\end{bmatrix}\qquad C=\begin{bmatrix}0&1&0\\0&0&0\\0&0&1\end{bmatrix}.
$$

34 Suppose $A$ and $B$ have the same reduced row echelon form $R$.
(a) Show that $A$ and $B$ have the same nullspace and the same row space.
(b) We know $E_{1}A=R$ and $E_{2}B=R$. So $A$ equals an _____ matrix times $B$.

35 Kirchhoff's Current Law $A^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{0}$ says that current in = current out at every node. At node 1 this is $y_{3}=y_{1}+y_{4}$ (arrows show the positive direction of currents). Reduce $A^{\mathrm{T}}$ to R (3 rows) and find three special solutions in the nullspace of $A^{\mathrm{T}}$.

![](../images/8e1ed8f195f60157b0977fc1.png)

$$
A^{\mathrm{T}}=\begin{bmatrix}-1&0&1&-1&0&0\\1&-1&0&0&-1&0\\0&1&-1&0&0&1\\0&0&0&1&1&1\end{bmatrix}
$$

<!-- page 114 -->

36 C contains the r pivot columns of A. Find the r pivot columns of $C^{T}$ (r by m). Transpose back to find an r by r invertible submatrix S inside A:

$$
ForA=\begin{bmatrix}1&2&3\\2&4&6\\2&4&7\end{bmatrix}findC(3by2)andthentheinvertibleS(2by2).
$$

Why is the column space $\mathbf{C}(AB)$ a subspace of $\mathbf{C}(A)$? Then $\operatorname{rank}(AB)\leq\operatorname{rank}(A)$.

Suppose column $j$ of $B$ is a combination of previous columns of $B$. Show that column $j$ of $AB$ is the same combination of previous columns of $AB$. Then $AB$ cannot have new pivot columns, so $\text{rank}(AB)\leq\text{rank}(B)$.

(Important) Suppose $A$ and $B$ are $n$ by $n$ matrices, and $AB=I$. Prove from $\text{rank}(AB)\leq\text{rank}(A)$ that the rank of $A$ is $n$. So $A$ is invertible and $B$ must be its inverse. Therefore $BA=I$ (which is not so obvious!).

If $A$ is 2 by 3 and $B$ is 3 by 2 and $AB=I$, show from its rank that $BA\neq I$. Give an example of $A$ and $B$ with $AB=I$. For $m<n$, a right inverse is not a left inverse.

1 What is the nullspace matrix $N$ (containing the special solutions) for $A,B,C?$?

$$
2\text{ by }2\text{ blocks}\quad A=\begin{bmatrix}I&I\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}I&I\\0&0\end{bmatrix}\quad\text{and}\quad C=\begin{bmatrix}I&I&I\end{bmatrix}.
$$

2 Suppose $A$ is an $m$ by $n$ matrix of rank $r$. Its reduced echelon form (including any zero rows) is $R_{0}$. Describe exactly the matrix $Z$ (its shape and all its entries) that comes from transposing the reduced row echelon form of $R_{0}^{T}$: $Z=(rref(A^{T}))^{T}$.

43 (Recommended) Suppose $R_{0}=\begin{bmatrix}I&F\\0&0\end{bmatrix}$ is m by n of rank r. Pivot columns first :

(a) What are the shapes of those four blocks, based on $m$ and $n$ and $r$?

(b) Find a right inverse $B$ with $R_{0}B=I$ if $r=m$. The zero blocks are gone.

(c) Find a left inverse $C$ with $CR_{0}=I$ if $r=n$. The $F$ and $0$ column is gone.

(d) What is the reduced row echelon form of $R_{0}^{\mathrm{T}}$ (with shapes)?

(e) What is the reduced row echelon form of $R_{0}^{\mathrm{T}}R_{0}$ (with shapes)?

4 Suppose you allow elementary column operations on $A$ as well as elementary row operations (which get to $R_{0}$). What is the “row-and-column reduced form” for an $m$ by $n$ matrix $A$ of rank $r$?

5 Find the factorizations $A=CR=CW^{-1}B$ for

$$
A=\left[\begin{array}{l l l}1&4&7\\2&5&8\\3&6&9\end{array}\right]
$$

46 What multiple of block row 1 will equal block row 2 of this matrix?

$$
\left[\begin{array}{c}W\\J\end{array}\right]\left[\begin{array}{c}W^{-1}\end{array}\right]\left[\begin{array}{c}W\\H\end{array}\right]=\left[\begin{array}{cc}W&H\\J&JW^{-1}H\end{array}\right]
$$

<!-- page 115 -->

# 3.3 The Complete Solution to Ax = b

1 Complete solution to Ax = b: x = (one particular solution $x_{p}$) + (any $x_{n}$ in the nullspace).
2 Elimination on Ax = b leads to $R_{0}x=d$: Solvable when zero rows of $R_{0}$ have zeros in d.
3 When $R_{0}x=d$ is solvable, one very particular solution $x_{p}$ has all free variables equal to zero.
4 A has full column rank r = n when its nullspace $\mathbf{N}(A)=$ zero vector: no free variables.
5 A has full row rank r = m when its column space $\mathbf{C}(A)$ is $\mathbf{R}^{m}$: Ax = b is always solvable.

The last section totally solved $Ax=0$. Elimination converted the problem to $R_{0}x=0$. The free variables were given special values (one and zero). Then the pivot variables were found by back substitution. We paid no attention to the right side $b$ because it stayed at zero. Then zero rows in $R_{0}$ were no problem.

Now $b$ is not zero. Row operations on the left side must act also on the right side. $Ax=b$ is reduced to a simpler system $R_{0}x=d$ with the same solutions (if any). One way to organize that is to add $b$ as an extra column of the matrix. I will “augment” $A$ with the right side $(b_{1},b_{2},b_{3})=(1,6,7)$ to produce the augmented matrix $[A\ b]$:

$$
\begin{bmatrix}1&3&0&2\\0&0&1&4\\1&3&1&6\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{bmatrix}=\begin{bmatrix}1\\\mathbf{6}\\\mathbf{7}\end{bmatrix}\quad\begin{array}{l}\text{has the}\\\text{augmented}\\\text{matrix}\end{array}\quad\begin{bmatrix}1&3&0&2&\mathbf{1}\\0&0&1&4&\mathbf{6}\\1&3&1&6&\mathbf{7}\end{bmatrix}=\begin{bmatrix}A&\mathbf{b}\end{bmatrix}.
$$

When we apply the usual elimination steps to $A$, reaching $R_{0}$, $b$ turns into $d$.
In this example we subtract row 1 and row 2 from row 3. Elimination produces a row of zeros in $R_{0}$, and it changes $b=(1,6,7)$ to a new right side $d=(1,6,0)$:

$$
\begin{bmatrix}1&3&0&2\\0&0&1&4\\0&0&0&0\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{bmatrix}=\begin{bmatrix}1\\6\\0\end{bmatrix}\begin{array}{l}\text{has the}\\\text{augmented}\\\text{matrix}\end{array}\boxed{\begin{bmatrix}1&3&0&2&1\\0&0&1&4&6\\0&0&0&0&0\end{bmatrix}=\begin{bmatrix}R_{0}&d\end{bmatrix}}.
$$

That very last row is crucial. The third equation has become 0 = 0. So the equations can be solved. In the original matrix A, the first row plus the second row equals the third row. To solve Ax = b, we need $b_{1}+b_{2}=b_{3}$ on the right side too. The all-important property of b was $1+6=7$. That led to 0 = 0 in the third equation. This was essential.

Here are the same augmented matrices for a general $\mathbf{b}=(b_{1},b_{2},b_{3})$:

$$
\begin{bmatrix}A&\boldsymbol{b}\end{bmatrix}=\begin{bmatrix}1&3&0&2&\boldsymbol{b}_{1}\\0&0&1&4&\boldsymbol{b}_{2}\\1&3&1&6&\boldsymbol{b}_{3}\end{bmatrix}\longrightarrow\begin{bmatrix}1&3&0&2&\boldsymbol{b}_{1}\\0&0&1&4&\boldsymbol{b}_{2}\\0&0&0&0&\boldsymbol{b}_{3}-\boldsymbol{b}_{1}-\boldsymbol{b}_{2}\end{bmatrix}=\begin{bmatrix}R_{0}&\boldsymbol{d}\end{bmatrix}
$$

Now we get 0 = 0 in the third equation only if $b_{3}-b_{1}-b_{2}=0$. This is $b_{1}+b_{2}=b_{3}$.

<!-- page 116 -->

3.3. The Complete Solution to Ax = b

# One Particular Solution $Ax_{p}=b$

For an easy solution $x_{p}$, choose the free variables to be zero: $x_{2}=x_{4}=0$. Then the two nonzero equations give the two pivot variables $x_{1}=1$ and $x_{3}=6$. Our particular solution to $Ax=b$ (and also $R_{0}x=d$) is $x_{p}=(1,0,6,0)$. This particular solution is my favorite: free variables = zero, pivot variables from d.

For a solution to exist, zero rows in $R_{0}$ must also be zero in $d$. Since $I$ is in the pivot rows and pivot columns of $R_{0}$, the pivot variables in $x_{\text{particular}}$ come from $d$:

$$
R_{0}\boldsymbol{x}_{p}=\left[\begin{array}{c c c c}\boldsymbol{1}&3&\boldsymbol{0}&2\\\boldsymbol{0}&0&\boldsymbol{1}&4\\0&0&0&0\end{array}\right]\left[\begin{array}{c}\boldsymbol{1}\\0\\\boldsymbol{6}\\0\end{array}\right]=\left[\begin{array}{c}\boldsymbol{1}\\\boldsymbol{6}\\0\end{array}\right]=\boldsymbol{d}
$$

Pivot variables 1, 6

Free variables 0, 0

$x_{\text{particular}}=(1,0,6,0).$

Notice how we choose the free variables (as zero) and then solve for the pivot variables. After the row reduction to $R_{0}$, those steps are quick. When the free variables are zero, the pivot variables for $x_{p}$ are already seen in the right side vector d.

One $x_{\text{particular}}$ The particular solution solves $Ax_{p}=b$ All $x_{\text{nullspace}}$ The $n-r$ special solutions solve $Ax_{n}=0$

That particular solution is $(1,0,6,0)$. The $4-2$ special (nullspace) solutions came in Section 3.2 from the two free columns of $R_{0}$, by reversing signs of $3,2$, and $4$. Please notice how the complete solution $x_{p}+x_{n}$ to $Ax=b$ includes all $x_{n}$:

Complete solution
one $x_{p}+manyx_{n}$
particular $x_{p}$
nullspace vectors $x_{n}$
$$\mathbf{x} = x_p + x_n = \begin{bmatrix} 1 \\ 0 \\ 6 \\ 0 \end{bmatrix} + \mathbf{x}_2 \begin{bmatrix} -3 \\ 1 \\ 0 \\ 0 \end{bmatrix} + \mathbf{x}_4 \begin{bmatrix} -2 \\ 0 \\ -4 \\ 1 \end{bmatrix}.$$

Question Suppose $A$ is a square invertible matrix, $m=n=r$. What are $x_{p}$ and $x_{n}$?
Answer The particular solution is the one and only solution $x_{p}=A^{-1}b$. There are no special solutions or free variables. $R_{0}=I$ has no zero rows. The only vector in the nullspace is $x_{n}=0$. The complete solution is $x=x_{p}+x_{n}=A^{-1}b+0$.

We didn't mention the nullspace in Chapter 2, because $A$ was invertible. $A$ was reduced all the way to $I$. $[A\quad b]$ went to $[I\quad A^{-1}b]$. Then $Ax=b$ became $x=A^{-1}b$ which is $d$. This is a special case here, but square invertible matrices are the best. So they got their own chapter before this one.

For small examples we can reduce $[A\ b]$ to $[R_{0}\ d]$. For a large matrix, MATLAB does it better. One particular solution (not necessarily ours) is $x=A\backslash b$ from backslash. Here is an example with full column rank. Both columns have pivots.

Example 1 Find the condition on $(b_{1},b_{2},b_{3})$ for $Ax=b$ to be solvable, if

$$
A=\begin{bmatrix}1&1\\1&2\\-2&-3\end{bmatrix}\text{ and }\quad\boldsymbol{b}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}.
$$

<!-- page 117 -->

Solution Elimination uses the augmented matrix $[A\ b]$ with its extra column $b$. Subtract row 1 of $[A\ b]$ from row 2. Then add 2 times row 1 to row 3 to reach $[R_{0}\ d]$:

$$
\begin{bmatrix}1&1&b_{1}\\1&2&b_{2}\\-2&-3&b_{3}\end{bmatrix}\to\begin{bmatrix}1&1&b_{1}\\0&1&b_{2}-b_{1}\\0&-1&b_{3}+2b_{1}\end{bmatrix}\to\begin{bmatrix}1&0&2b_{1}-b_{2}\\0&1&b_{2}-b_{1}\\0&0&\mathbf{b_{3}}+\mathbf{b_{1}}+\mathbf{b_{2}}\end{bmatrix}=\begin{bmatrix}R_{0}&\mathbf{d}\end{bmatrix}
$$

Equation 3 is 0 = 0 provided $b_{3}+b_{1}+b_{2}=0$. This is the condition to put $b$ in the column space. Then $Ax=b$ will be solvable. The rows of $A$ add to the zero row. So for consistency (these are equations!) the entries of $b$ must also add to zero.

This example has no free variables since $n-r=2-2$. Therefore no special solutions. The nullspace solution is $x_{n}=0$. The particular solution to $Ax=b$ and $R_{0}x=d$ is at the top of the final column $d$:

$$
r=n\quad\text{One solution to }Ax=b\quad x=x_{p}+x_{n}=\begin{bmatrix}2b_{1}-b_{2}\\b_{2}-b_{1}\end{bmatrix}+\begin{bmatrix}0\\0\end{bmatrix}.
$$

If $b_{3}+b_{1}+b_{2}$ is not zero, there is no solution to $Ax=b$ ($x_{p}$ and $x$ don't exist).

This example is typical of an extremely important case: A has full column rank. Every column has a pivot. The rank is $r=n$. The matrix is tall and thin ($m\geq n$). Row reduction puts $R=I$ at the top, when A is reduced to $R_{0}$ with rank $n$:

$$
\text{Full column rank }r=n\quad R_{0}=\begin{bmatrix}I\\0\end{bmatrix}=\begin{bmatrix}n\text{ by }n\text{ identity matrix}\\m-n\text{ rows of zeros}\end{bmatrix}\tag{1}
$$

This matrix $A$ has independent columns. The nullspace of $A$ is $\mathbf{Z}=\{\text{zero vector}\}$. We will collect together the different ways of recognizing this type of matrix.

Every matrix $A$ with full column rank ($r=n$) has all these properties:

<table><tr><td>Every matrix A with full column rank (r = n) has all these properties:1. All columns of A are pivot columns (independent). No free variables.2. The nullspace N(A) contains only the zero vector x = 0.3. If Ax = b has a solution (it might not) then it has only one solution.</td></tr></table>

$Ax=0$ only happens when $x=0$. Later we will add one more fact to the list above: The square matrix $A^{T}A$ is invertible when the rank of $A$ is $n$. $A$ may have many rows.

In this case the nullspace of $A$ has shrunk to the zero vector. The solution to $Ax=b$ is unique (if there is a solution). There will be $m-n$ zero rows in $R_{0}$. So there are $m-n$ conditions on $b$ in order to have $0=0$ in those rows, and $b$ in the column space. With full column rank, $Ax=b$ will have one solution or no solution.

<!-- page 118 -->

3.3. The Complete Solution to Ax = b

# Full Row Rank and the Complete Solution

The other extreme case is full row rank. Now $Ax=b$ has one or infinitely many solutions. In this case $A$ must be short and wide ($m\leq n$). A matrix has full row rank if $r=m$. “The rows are independent.” Every row has a pivot, and here is an example.

Example 2 This system $Ax=b$ has $n=3$ unknowns but only $m=2$ equations:

Full row rank

$$
\begin{array}{l}x+y+z=3\\x+2y-z=4\end{array}\quad(\text{rank }r=m=2)
$$

These are two planes in xyz space. The planes are not parallel so they intersect in a line. This line of solutions is exactly what elimination will find. The particular solution will be one point on the line. Adding the nullspace vectors $x_{n}$ will move us along the line in Figure 3.1. Then $x=x_{p}+$ all $x_{n}$ gives the whole line of solutions.

![](../images/374784749dc55a0d67e63f9c.png)

*Figure 3.1: Complete solution $x=one$ particular solution $x_{p}+all$ nullspace solutions $x_{n}$.*

We find $x_{p}$ and $x_{n}$ by elimination downwards and then upwards on $[A\quad b]$.

$$
\begin{bmatrix}1&1&1&3\\1&2&-1&4\end{bmatrix}\to\begin{bmatrix}1&1&1&3\\\mathbf{0}&1&-2&\mathbf{1}\end{bmatrix}\to\begin{bmatrix}1&\mathbf{0}&3&\mathbf{2}\\0&1&-2&\mathbf{1}\end{bmatrix}=\begin{bmatrix}R&\mathbf{d}\end{bmatrix}.
$$

The particular solution $(2,1,0)$ has free variable $x_{3}=0$. It comes directly from d. The special solution s has $x_{3}=1$. Then $-x_{1}$ and $-x_{2}$ come from the free column of R.

It is wise to check that $x_{p}$ and $s$ satisfy the original equations $A x_{p}=b$ and $A s=0$:

$$
2+1=3
$$

$$
-3+2+1=0
$$

$$
2+2=4
$$

$$
-3+4-1=0
$$

The nullspace solution $x_{n}$ is any multiple of $s$. It moves along the line of solutions, starting at $x_{\text{particular}}$. Please notice again how to write the answer:

Complete solution
Particular + nullspace

$$
\boldsymbol{x}=\boldsymbol{x}_{p}+\boldsymbol{x}_{n}=\begin{bmatrix}2\\1\\0\end{bmatrix}+x_{3}\begin{bmatrix}-3\\2\\1\end{bmatrix}.
$$

This line of solutions is drawn in Figure 3.1. Any point on the line could have been chosen as the particular solution. We chose $x_{p}$ as the point with $x_{3}=0$.

The particular solution is not multiplied by an arbitrary constant !

<!-- page 119 -->

Every matrix $A$ with full row rank ($r=m$) has all these properties :

1. All rows have pivots, and $R_{0}$ has no zero rows: $R_{0}=R$.

2. $Ax=b$ has a solution for every right side $b$.

3. The column space of $A$ is the whole space $\mathbf{R}^{m}$.

4. If $m<n$ the equation $Ax=b$ is underdetermined (many solutions).

In this case with $m$ pivots, the $m$ rows are linearly independent. So the columns of $A^{T}$ are linearly independent. The nullspace of $A^{T}$ contains only the zero vector.

The four possibilities for linear equations depend on the rank r

$r=m$ and $r=n$ Square and invertible $Ax=b$ has 1 solution

$r=m$ and $r<n$ Short and wide $Ax=b$ has $\infty$ solutions

$r<m$ and $r=n$ Tall and thin $Ax=b$ has 0 or 1 solution

$r<m$ and $r<n$ Not full rank $Ax=b$ has $0$ or $\infty$ solutions

<table><tr><td>r = m</td><td>and</td><td>r = n</td><td>Square and invertible</td><td>Ax = b</td><td>has 1 solution</td></tr><tr><td>r = m</td><td>and</td><td>r < n</td><td>Short and wide</td><td>Ax = b</td><td>has \(\infty\) solutions</td></tr><tr><td>r < m</td><td>and</td><td>r = n</td><td>Tall and thin</td><td>Ax = b</td><td>has 0 or 1 solution</td></tr><tr><td>r < m</td><td>and</td><td>r < n</td><td>Not full rank</td><td>Ax = b</td><td>has 0 or \(\infty\) solutions</td></tr></table>

The reduced $R_{0}$ will fall in the same category as the matrix $A$. In case the pivot columns happen to come first, we can display these four possibilities. For $R_{0}x=d$ and $Ax=b$ to be solvable, $d$ must end in $m-r$ zeros. $F$ is the free part of $R_{0}$.

Cases 1 and 2 have full row rank $r=m$. Cases 1 and 3 have full column rank $r=n$.

To end this important section of the book, here is a note about computational linear algebra. Linear equations $Ax=b$ are obviously fundamental. In practice, the steps of elimination are reordered for the sake of speed and numerical stability. We can solve systems of order 1000 on a laptop (allowing roundoff errors in single precision or double precision). Supercomputers can solve much larger systems. But there is a limit on the matrix size. What to do beyond that limit?

The surprising answer is randomized linear algebra. We sample the columns of $A$. We accept the errors involved. In practice matrices are not completely random, and the final results are remarkably good. Often the approximation to $A$ is expressed in the 3-factor form $A\approx CUR$. $C$ comes from sampling the columns of $A$ and $R$ comes from the rows of $A$. The smaller mixing matrix $U$ is constructed as we go. With high probability, the approximate solution is surprisingly accurate.

Linear algebra is alive. The demands of computation (speed and accuracy) lead to new ideas. The same will be true for eigenvalues and singular values—later in this book.

<!-- page 120 -->

# WORKED EXAMPLES

3.3 A This question connects elimination (pivot columns and back substitution) to column space-nullspace-rank-solvability (the higher level picture). A has rank 2:

$$
Ax=b\quad\text{is}\quad\begin{array}{l}x_{1}+2x_{2}+3x_{3}+5x_{4}=b_{1}\\2x_{1}+4x_{2}+8x_{3}+12x_{4}=b_{2}\\3x_{1}+6x_{2}+7x_{3}+13x_{4}=b_{3}\end{array}\quad A=\begin{bmatrix}1&2&3&5\\2&4&8&12\\3&6&7&13\end{bmatrix}
$$

1. Reduce $[A\quad b]$ to $[U\quad c]$, so that $Ax=b$ becomes a triangular system $Ux=c$.

2. Find the condition on $b_{1},b_{2},b_{3}$ for $Ax=b$ to have a solution.

3. Describe the column space of $A$. Which plane in $\mathbf{R}^{3}$ ?

4. Describe the nullspace of A. Which special solutions in $\mathbf{R}^{4}$?

5. Reduce $[U\ c]$ to $[R_{0}\ d]$: Special solutions from $R_{0}$, particular solution from $d$.

6. Find a particular solution to $Ax=(0,6,-6)$ and then the complete solution.

# Solution

1. The multipliers in elimination are 2 and 3 and -1. They take $[A\quad b]$ into $[U\quad c]$.

$$
\left[\begin{array}{l l l l l}1&2&3&5&\mathbf{b}_{1}\\2&4&8&12&\mathbf{b}_{2}\\3&6&7&13&\mathbf{b}_{3}\end{array}\right]\to\left[\begin{array}{l l l l l}1&2&3&5&\mathbf{b}_{1}\\0&0&2&2&\mathbf{b}_{2}-2\mathbf{b}_{1}\\0&0&-2&-2&\mathbf{b}_{3}-3\mathbf{b}_{1}\end{array}\right]\to\left[\begin{array}{l l l l l}1&2&3&5&\mathbf{b}_{1}\\0&0&2&2&\mathbf{b}_{2}-2\mathbf{b}_{1}\\0&0&0&0&\mathbf{b}_{3}+\mathbf{b}_{2}-5\mathbf{b}_{1}\end{array}\right]
$$

2. The last equation shows the solvability condition $b_{3}+b_{2}-5b_{1}=0$. Then 0 = 0.

3. First description: The column space is the plane containing all combinations of $A$'s pivot columns $(1,2,3)$ and $(3,8,7)$. The pivots are in columns 1 and 3. Second description: The column space contains all vectors with $b_{3}+b_{2}-5b_{1}=0$. That makes $Ax=b$ solvable, so $b$ is in the column space. All columns of $A$ pass this test $b_{3}+b_{2}-5b_{1}=0$. This is the equation for the plane in the first description!

4. The special solutions have free variables $x_{2}=1,x_{4}=0$ and then $x_{2}=0,x_{4}=1$:

Special solutions to $Ax=0$

Back substitution in $Ux=0$

or change signs of $2,2,1$ in $R$

$$
s_{1}=\begin{bmatrix}-2\\\mathbf{1}\\0\\\mathbf{0}\end{bmatrix}\quad s_{2}=\begin{bmatrix}-2\\\mathbf{0}\\-1\\\mathbf{1}\end{bmatrix}
$$

The nullspace $\mathbf{N}(A)$ in $\mathbf{R}^{4}$ contains all $\boldsymbol{x}_{n}=c_{1}\boldsymbol{s}_{1}+c_{2}\boldsymbol{s}_{2}$.

5. In the reduced form $R_{0}$, the third column changes from $(3,2,0)$ in $U$ to $(0,1,0)$. The right side $c=(0,6,0)$ becomes $d=(-9,3,0)$ showing $-9$ and $3$ in $x_{p}$:

$$
[U\quad c]=\left[\begin{array}{l l l l l}1&2&3&5&\mathbf{0}\\0&0&2&2&\mathbf{6}\\0&0&0&0&\mathbf{0}\end{array}\right]\longrightarrow[R_{0}\quad d]=\left[\begin{array}{l l l l l}1&2&0&2&-\mathbf{9}\\0&0&1&1&\mathbf{3}\\0&0&0&0&\mathbf{0}\end{array}\right]
$$

6. $x_{p}=(-9,0,3,0)$ is the very particular solution with free variables $x_{2}=x_{4}=0$.

The complete solution to $Ax=(0,6,-6)$ is $x=x_{p}+x_{n}=x_{p}+c_{1}s_{1}+c_{2}s_{2}$.

<!-- page 121 -->

3.3 B Suppose you have this information about the solutions to $Ax=b$ for a specific b. What does that tell you about m and n and r (and A itself)? And possibly about b.

1. There is exactly one solution.

2. All solutions to $Ax=b$ have the form $x=\begin{bmatrix}2\\1\end{bmatrix}+c\begin{bmatrix}1\\1\end{bmatrix}$.

3. There are no solutions.

4. All solutions to $Ax=b$ have the form $x=\begin{bmatrix}1\\1\\0\end{bmatrix}+c\begin{bmatrix}1\\0\\1\end{bmatrix}$

Solution In case 1, with exactly one solution, $A$ must have full column rank $r=n$. The nullspace of $A$ contains only the zero vector. And $b$ is in the column space.

In case 2, $A$ must have $n=2$ columns (and $m$ is arbitrary). With $\left[\frac{1}{1}\right]$ in the nullspace of $A$, column 2 is the negative of column 1. Also $A\neq0$: the rank is 1. With $\boldsymbol{x}=\left[\frac{2}{1}\right]$ as a solution, $\boldsymbol{b}=2$(column 1) + (column 2). My choice for $\boldsymbol{x}_{p}$ would be $(1,0)$.

In case 3 we only know that $b$ is not in the column space of $A$. The rank of $A$ must be less than $m$. I guess we know $b\neq0$, otherwise $x=0$ would be a solution.

In case 4, $A$ must have $n=3$ columns. With $(1,0,1)$ in the nullspace of $A$, column 3 of $A$ is $-(\text{column 1})$. The rank is $3-1=2$ and $\boldsymbol{b}$ is column 1 + column 2.

3.3 C Find the complete solution $x=x_{p}+x_{n}$ by forward elimination on $[A\ b]$ : Solution Elimination leads us to $R_{0}x=d$

$$
\left[\begin{array}{c c c c c}1&2&1&0&4\\2&4&4&8&2\\4&8&6&8&10\end{array}\right]\longrightarrow\left[\begin{array}{c c c c c}1&2&1&0&4\\0&0&2&8&-6\\0&0&0&0&0\end{array}\right]\longrightarrow\left[\begin{array}{c c c c c}1&2&0&-4&7\\0&0&1&4&-3\\0&0&0&0&0\end{array}\right].
$$

For the nullspace part $x_{n}$ with $b=0$, set the free variables $x_{2},x_{4}$ to 1, 0 and also 0, 1:

Special solutions $s_{1}=(-2,1,0,0)$ and $s_{2}=(4,0,-4,1)$ Particular $x_{p}=(7,0,-3,0)$

Then the complete solution to $Ax=b$ is $x_{\text{complete}}=xp+c_{1}s_{1}+c_{2}s_{2}$.

The rows of $A$ produced the zero row from $2(\text{row 1})+(\text{row 2})-(\text{row 3})=(0,0,0,0)$. The same combination for $b=(4,2,10)$ gives $2(4)+(2)-(10)=0$.

If a combination of the rows of $A$ (on the left side) gives the zero row, then the same combination must give zero on the right side. Of course! Otherwise no solution.

We could say this again in different words: If every column of $A$ is perpendicular to $\boldsymbol{y}=(2,1,-1)$, then any combination $\boldsymbol{b}$ of those columns must also be perpendicular to $\boldsymbol{y}$. Otherwise $\boldsymbol{b}$ is not in the column space and $A\boldsymbol{x}=\boldsymbol{b}$ is not solvable.

And again: If $\boldsymbol{y}$ is in the nullspace of $A^{\mathrm{T}}$ then $\boldsymbol{y}$ must be perpendicular to every $\boldsymbol{b}$ in the column space of $A$.

<!-- page 122 -->

# Problem Set 3.3

1 (Recommended) Execute the six steps of Worked Example 3.3 A to describe the column space and nullspace of A and the complete solution to Ax = b:

$$
A=\begin{bmatrix}2&4&6&4\\2&5&7&6\\2&3&5&2\end{bmatrix}\qquad\boldsymbol{b}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\end{bmatrix}=\begin{bmatrix}4\\3\\5\end{bmatrix}
$$

2 Carry out the same six steps for this matrix A with rank one. You will find two conditions on $b_{1},b_{2},b_{3}$ for Ax = b to be solvable. Together these two conditions put b into the _____ space (two planes give a line):

$$
A=\left[\begin{array}{l}1\\3\\2\end{array}\right]\left[2\quad1\quad3\right]=\left[\begin{array}{l}2\quad1\quad3\\6\quad3\quad9\\4\quad2\quad6\end{array}\right]\qquad\boldsymbol{b}=\left[\begin{array}{l}b_{1}\\b_{2}\\b_{3}\end{array}\right]=\left[\begin{array}{l}10\\30\\20\end{array}\right]
$$

Questions 3–15 are about the solution of Ax = b. Follow the steps in the text to $x_{p}$ and $x_{n}$. Start from the augmented matrix with last column b.

3 Write the complete solution as $x_{p}$ plus any multiple of $s$ in the nullspace:

$$
\begin{array}{r}x+3y=7\\2x+6y=14\end{array}\qquad\begin{array}{r}x+3y+3z=1\\2x+6y+9z=5\\-x-3y+3z=5\end{array}
$$

4 Find the complete solution $x=x_{p}+$ any $x_{n}$ (also called the general solution) to

$$
\left[\begin{array}{l l l l}1&3&1&2\\2&6&4&8\\0&0&2&4\end{array}\right]\left[\begin{array}{l}x\\y\\z\\t\end{array}\right]=\left[\begin{array}{l}1\\3\\1\end{array}\right].
$$

5 Under what conditions on $b_{1}$, $b_{2}$, $b_{3}$ are these systems solvable? Include $b$ as a fourth column in elimination. Find all solutions when that condition holds:

$$
2x+5y-4z=b_{2}\qquad4x+4y=b_{2}
$$

6 What conditions on $b_{1},b_{2},b_{3},b_{4}$ make each system solvable? Find $x$ in that case:

$$
\begin{bmatrix}1&2\\2&4\\2&5\\3&9\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\\b_{4}\end{bmatrix}\qquad\begin{bmatrix}1&2&3\\2&4&6\\2&5&7\\3&9&12\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}b_{1}\\b_{2}\\b_{3}\\b_{4}\end{bmatrix}.
$$

<!-- page 123 -->

7 Show by elimination that $(b_{1},b_{2},b_{3})$ is in the column space if $b_{3}-2b_{2}+4b_{1}=0$. The rank is $r=2$. What combination of the rows of $A$ gives the zero row?

$$
A=\begin{bmatrix}1&3&1\\3&8&2\\2&4&0\end{bmatrix}.
$$

8 Which vectors $(b_{1},b_{2},b_{3})$ are in the column space of $A$? Which combinations of the rows of $A$ give zero?

(a) $A=\begin{bmatrix}1&2&1\\2&6&3\\0&2&5\end{bmatrix}$

(b) $A=\begin{bmatrix}1&1&1\\1&2&4\\2&4&8\end{bmatrix}.$

9 Find the complete solution in the form $x_{p}+x_{n}$ to these full rank systems:

(a) $x+y+z=4$

(b) $x+y+z=4$
$x-y+z=4.$

Construct a 2 by 3 system $Ax=b$ with particular solution $x_{p}=(2,4,0)$ and homogeneous solution $x_{n}=$ any multiple of $(1,1,1)$.

Why can't a 1 by 3 system have $x_{p}=(2,4,0)$ and $x_{n}=$ any multiple of $(1,1,1)$?

(a) If $Ax=b$ has two solutions $x_{1}$ and $x_{2}$, find two solutions to $Ax=0$.

(b) Then find another solution to $Ax=0$ and another solution to $Ax=b$.

13 Explain why these are all false:

(a) The complete solution is any linear combination of $x_{p}$ and $x_{n}$.
(b) A system $Ax=b$ has at most one particular solution. This is true if $A$ is _____.
(c) The solution $x_{p}$ with all free variables zero is the shortest solution (minimum length $\|x\|$). Find a 2 by 2 counterexample.
(d) If $A$ is invertible there is no solution $x_{n}$ in the nullspace.

14 Suppose column 5 of $U$ has no pivot. Then $x_{5}$ is a _____ variable. The zero vector (is) (is not) the only solution to $Ax=0$. If $Ax=b$ has a solution, then it has _____ solutions.

15 Suppose row 3 of $U$ has no pivot. Then that row is _____. The equation $Ux=c$ is only solvable provided _____. The equation $Ax=b(is)(isnot)(mightnotbe)$ solvable.

<!-- page 124 -->

3.3. The Complete Solution to $Ax=b$

16 The largest possible rank of a 3 by 5 matrix is _____. Then there is a pivot in every _____ of $U$ and $R$. The solution to $Ax=b$ (always exists) (is unique). The column space of $A$ is _____. An example is $A=$ _____.

17 The largest possible rank of a 6 by 4 matrix is _____. Then there is a pivot in every _____ of $U$ and $R$. The solution to $Ax=b$ (always exists) (is unique). The nullspace of $A$ is _____. An example is $A=$ _____.

18 Find by elimination the rank of $A$ and also the rank of $A^{T}$:

$$
A=\begin{bmatrix}1&4&0\\2&11&5\\-1&2&10\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&0&1\\1&1&2\\1&1&q\end{bmatrix}\text{ (rank depends on }q\text{).}
$$

19 If $Ax=b$ has infinitely many solutions, why is it impossible for $Ax=B$ (new right side) to have only one solution? Could $Ax=B$ have no solution?

20 Choose the number q so that (if possible) the ranks are (a) 1 (b) 2 (c) 3:

$$
A=\begin{bmatrix}6&4&2\\-3&-2&-1\\9&6&q\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}3&1&3\\q&2&q\end{bmatrix}.
$$

21 Give examples of matrices $A$ for which the number of solutions to $Ax=b$ is

(a) 0 or 1, depending on $b$ (b) $\infty$, regardless of $b$ (c) 0 or $\infty$, depending on $b$ (d) 1, regardless of $b$.

22 Write down all known relations between $r$ and $m$ and $n$ if $Ax=b$ has

(a) no solution for some $b$ (b) one solution for some $b$, no solution for other $b$ (c) infinitely many solutions for every $b$ (d) exactly one solution for every $b$.

# Questions 23–27 are about the reduced echelon matrices $R_{0}$ and $R$.

23 Divide rows by pivots. Then produce zeros above those pivots to reach $R_{0}$ and $R$.

$$
U=\begin{bmatrix}2&4&4\\0&3&6\\0&0&0\end{bmatrix}\quad\text{and}\quad U=\begin{bmatrix}2&4&4\\0&3&6\\0&0&5\end{bmatrix}\quad\text{and}\quad U=\begin{bmatrix}0&0&4\\0&1&0\end{bmatrix}.
$$

24 If $A$ is a triangular matrix, when is $R_{0}=r\operatorname{ref}(A)$ equal to $I$?

25 Apply elimination to $Ux=0$ and $Ux=c$. Reach $R_{0}x=0$ and $R_{0}x=d$:

$$
[U\ 0]=\begin{bmatrix}1&2&3&0\\0&0&4&0\end{bmatrix}\quad\text{and}\quad[U\ c]=\begin{bmatrix}1&2&3&5\\0&0&4&8\end{bmatrix}.
$$

Solve $R_{0}x=0$ to find $x_{n}$ with $x_{2}=1$. Solve $R_{0}x=d$ to find $x_{p}$ with $x_{2}=0$.

<!-- page 125 -->

26 Reduce $Ux=0$ and $Ux=c$ to $R_{0}x=0$ and $R_{0}x=d$. What are the solutions to $R_{0}x=d$?

$$
\begin{bmatrix}U&0\end{bmatrix}=\begin{bmatrix}3&0&6&\mathbf{0}\\0&0&0&\mathbf{0}\\0&0&2&\mathbf{0}\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}U&\mathbf{c}\end{bmatrix}=\begin{bmatrix}3&0&6&\mathbf{9}\\0&0&0&\mathbf{4}\\0&0&2&\mathbf{5}\end{bmatrix}.
$$

27 Reduce to $U\boldsymbol{x}=\boldsymbol{c}$ (Gaussian elimination) and then $R_{0}\boldsymbol{x}=\boldsymbol{d}$. Find a particular solution $\boldsymbol{x}_{p}$ and all homogeneous solutions $\boldsymbol{x}_{n}$.

$$
A\boldsymbol{x}=\begin{bmatrix}1&0&2&3\\1&3&2&0\\2&0&4&9\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\\x_{4}\end{bmatrix}=\begin{bmatrix}2\\5\\10\end{bmatrix}=\boldsymbol{b}.
$$

28 Find matrices $A$ and $B$ with the given property or explain why you can't:

(a) The only solution of $A\boldsymbol{x}=\begin{bmatrix}1\\2\\3\end{bmatrix}$ is $\boldsymbol{x}=\begin{bmatrix}0\\1\end{bmatrix}$.

(b) The only solution of $Bx=\begin{bmatrix}0\\1\end{bmatrix}$ is $x=\begin{bmatrix}1\\2\\3\end{bmatrix}$.

29 Find the LU factorization of $A$ and all solutions to $Ax=b$:

$$
A=\begin{bmatrix}1&3&1\\1&2&3\\2&4&6\\1&1&5\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}1\\3\\6\\5\end{bmatrix}\quad\text{and then}\quad\boldsymbol{b}=\begin{bmatrix}1\\0\\0\\0\end{bmatrix}.
$$

30 The complete solution to $Ax=\begin{bmatrix}1\\3\end{bmatrix}$ is $x=\begin{bmatrix}1\\0\end{bmatrix}+c\begin{bmatrix}0\\1\end{bmatrix}$. Find A.
31 (Recommended!) Suppose you know that the 3 by 4 matrix A has the vector $s=(2,3,1,0)$ as the only special solution to $Ax=0$.
(a) What is the rank of A and the complete solution to Ax = 0?
(b) What is the exact row reduced echelon form $R_{0}$ of A?
(c) How do you know that Ax = b can be solved for all b?

32 Suppose $Ax=b$ and $Cx=b$ have the same (complete) solutions for every $b$. Is it true that $A$ equals $C$?

33 Describe the column space of a reduced row echelon matrix $R_{0}$ with rank $r$. Removing any zero rows, describe the column space of $R$.

<!-- page 126 -->

# 3.4 Independence, Basis, and Dimension

1 Independent vectors: The only zero combination $c_{1}v_{1}+\cdots+c_{k}v_{k}=0$ has all $c$'s = 0.

2 The vectors $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{k}$ span the space S if S = all combinations of the v's.

3 The vectors $v_{1},\ldots,v_{k}$ are a basis for S if (1) they are independent and (2) they span S.

4 The dimension of a vector space S is the number k of vectors in every basis for S.

This important section is about the true size of a subspace. There are $n$ columns in an $m$ by $n$ matrix. But the true “dimension” of the column space is not necessarily $n$. The dimension of $\mathbf{C}(A)$ is measured by counting independent columns. We will see again that the true dimension of the column space is the rank $r$. This is partly review.

The idea of independence applies to any vectors $v_{1},\ldots,v_{n}$ in any vector space. Most of this section concentrates on the subspaces that we know and use—especially the column space and the nullspace of $A$. In the last part we also study “vectors” that are not column vectors. They can be matrices and functions; they can be linearly independent or dependent. First come the key examples using column vectors.

The goal is to understand a basis : independent vectors that "span the space".

Every vector in the space is a unique combination of the basis vectors.

We are at the heart of our subject, and we cannot go on without a basis. The four essential ideas in this section (with first hints at their meaning) are :

1. Independent vectors (no extra vectors)

2. Spanning a space (enough vectors to produce the rest)

3. Basis for a space (not too many and not too few)

4. Dimension of a space (the number of vectors in every basis)

# Linear Independence

Our first definition of independence is not so conventional, but you are ready for it.

DEFINITION The columns of $A$ are linearly independent when the only solution to $Ax=0$ is $x=0$. No other combination $Ax$ of the columns gives the zero vector.

The columns are independent when the nullspace $\mathbf{N}(A)$ contains only the zero vector. Let me illustrate linear independence (and dependence) with three vectors in $\mathbf{R}^{3}$.

<!-- page 127 -->

1. If three vectors in $\mathbf{R}^{3}$ are not in the same plane, those vectors are independent. No combination of $v_{1},v_{2},v_{3}$ in Figure 3.2 gives zero except $0v_{1}+0v_{2}+0v_{3}$.

2. If three vectors $w_{1},w_{2},w_{3}$ are in the same plane in $\mathbf{R}^{3}$, they are dependent.

![](../images/c53b09d5a5f4e02468fdbaef.png)

![](../images/7f1444db385bc0de06840ad0.png)

*Figure 3.2: Independent : Only $0\boldsymbol{v}_{1}+0\boldsymbol{v}_{2}+0\boldsymbol{v}_{3}$ gives 0. Dependent : $\boldsymbol{w}_{1}-\boldsymbol{w}_{2}+\boldsymbol{w}_{3}=\boldsymbol{0}$.*

This idea of independence applies to 7 vectors in 12-dimensional space. If they are the columns of $A$, and independent, the nullspace of the 12 by 7 matrix only contains $x=0$. None of the column vectors is a combination of the other six vectors.

Now we choose different words to express the same idea in any vector space.

DEFINITION The sequence of vectors $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ is linearly independent if the only combination that gives the zero vector is $0\boldsymbol{v}_{1}+0\boldsymbol{v}_{2}+\cdots+0\boldsymbol{v}_{n}$.

Linear independence
$x_{1}v_{1}+x_{2}v_{2}+\cdots+x_{n}v_{n}=0$ only happens when all x's are zero.

If a combination gives 0, when the $x$'s are not all zero, the vectors are dependent.

Correct language: “The sequence of vectors is linearly independent.” Acceptable shortcut: “The vectors are independent.” Unacceptable: “The matrix is independent.”

A sequence of vectors is either dependent or independent. They can be combined to give the zero vector (with nonzero $x$'s) or they can't. So the key question is: Which combinations of the vectors give zero? We begin with some small examples in $\mathbf{R}^{2}$:

(a) The vectors $(1,0)$ and $(1,0.00001)$ are independent.

(b) The vectors $(1,1)$ and $(-1,-1)$ are dependent.

(c) The vectors $(1,1)$ and $(0,0)$ are dependent because of the zero vector.

(d) In $\mathbf{R}^{2}$, any three vectors $(a,b)$ and $(c,d)$ and $(e,f)$ are dependent.

Dependent columns $x\neq0$ in the nullspace

$$
\begin{bmatrix}1&-1\\1&-1\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\end{bmatrix}=\begin{bmatrix}0\\0\end{bmatrix}\text{ for }x_{1}=1\text{ and }x_{2}=1.
$$

Three vectors in $\mathbf{R}^{2}$ cannot be independent! One way to see this: the matrix $A$ with those three columns must have a free variable and then a special solution to $Ax=0$.

Now move to three vectors in $\mathbf{R}^{3}$. If one of them is a multiple of another one, these vectors are dependent. But the complete test involves all three vectors at once. We put them in a matrix and try to solve $Ax=0$.

<!-- page 128 -->

Example 1 The columns of this $A$ are dependent. $Ax=0$ has a nonzero solution :

$$
A\boldsymbol{x}=\begin{bmatrix}1&0&3\\2&1&5\\1&0&3\end{bmatrix}\begin{bmatrix}-3\\1\\1\end{bmatrix}\text{is}-3\begin{bmatrix}1\\2\\1\end{bmatrix}+1\begin{bmatrix}0\\1\\0\end{bmatrix}+1\begin{bmatrix}3\\5\\3\end{bmatrix}=\begin{bmatrix}\mathbf{0}\\\mathbf{0}\\\mathbf{0}\end{bmatrix}.
$$

The rank is only $r=2$. Independent columns produce full column rank $r=n=3$. For a square matrix, dependent columns imply dependent rows and vice versa.

Question How to find that solution to $Ax=0$? The systematic way is elimination.

$$
A=\begin{bmatrix}1&0&3\\2&1&5\\1&0&3\end{bmatrix}\text{ reduces to }R_{0}=\begin{bmatrix}1&0&3\\0&1&-1\\0&0&0\end{bmatrix}.\text{ Then }F=\begin{bmatrix}3\\-1\end{bmatrix}\text{ and }\boldsymbol{x}=\begin{bmatrix}-3\\1\\1\end{bmatrix}.
$$

Full column rank The columns of $A$ are independent exactly when the rank is $r=n$. There are $n$ pivots and no free variables and $A=C$. Only $x=0$ is in the nullspace.

One case is of special importance because it is clear from the start. Suppose seven columns have five components each ($\boldsymbol{m}=5$ is less than $\boldsymbol{n}=7$). Then the columns must be dependent. Any seven vectors from $\mathbf{R}^{5}$ are dependent. The rank of $A$ cannot be larger than 5. There cannot be more than five pivots in five rows. $A\boldsymbol{x}=\boldsymbol{0}$ has at least $7-5=2$ free variables, so it has nonzero solutions—which means that the columns are dependent.

Any set of $n$ vectors in $\mathbf{R}^{m}$ must be linearly dependent if $n>m$.

```
Any set of $n$ vectors in $\mathbf{R}^{m}$ must be linearly dependent if $n > m$.
```

This type of matrix has more columns than rows—it is short and wide. The columns are certainly dependent if $n>m$, because $Ax=0$ has a nonzero solution.

The columns might be dependent or might be independent if $n\leq m$. Elimination will reveal the $r$ pivot columns. It is those $r$ pivot columns that are independent in $C$.

Note Another way to describe linear dependence is this: “One vector is a combination of the other vectors.” That sounds clear. Why don’t we say this from the start? Our definition was longer: “Some combination gives the zero vector, other than the trivial combination with every $x=0$.” We must rule out the easy way to get the zero vector.

The point is, our definition doesn’t pick out one particular vector as guilty. All columns of $A$ are treated the same. We look at $Ax=0$, and it has a nonzero solution or it hasn’t.

<!-- page 129 -->

# Vectors that Span a Subspace

The first subspace in this book was the column space. Starting with columns $v_{1},\ldots,v_{n}$, $\mathbf{C}(A)$ includes all combinations $x_{1}v_{1}+\cdots+x_{n}v_{n}$. The column space consists of all combinations $Ax$ of the columns. The single word “span” describes $\mathbf{C}(A)$.

The columns of a matrix span its column space. They might be dependent.

Example 2 Describe the column space and the row space of A.

$$
\begin{array}{l}m=3\\n=2\end{array}\qquad A=\begin{bmatrix}1&4\\2&7\\3&5\end{bmatrix}\text{ and }A^{\text{T}}=\begin{bmatrix}1&2&3\\4&7&5\end{bmatrix}.
$$

The column space of $A$ is the plane in $\mathbf{R}^{3}$ spanned by the two columns of $A$. The row space of $A$ is spanned by the three rows of $A$ (which are columns of $A^{T}$). This row space is all of $\mathbf{R}^{2}$. Remember: The rows are in $\mathbf{R}^{n}$ spanning the row space. The columns are in $\mathbf{R}^{m}$ spanning the column space. Same numbers, different vectors, different spaces.

# A Basis for a Vector Space

Two vectors can’t span all of $\mathbf{R}^{3}$, even if they are independent. Four vectors can’t be independent, even if they span $\mathbf{R}^{3}$. We want enough independent vectors to span the space (and not more). A “basis” is just right.

DEFINITION A basis for a vector space is a sequence of vectors with two properties:

The basis vectors are linearly independent and they span the space.

This combination of properties is fundamental to linear algebra. Every vector $v$ in the space is a combination of the basis vectors, because they span the space. More than that, the combination that produces $v$ is unique, because the basis vectors $v_{1},\ldots,v_{n}$ are independent:

There is one and only one way to write $v$ as a combination of the basis vectors.

Reason: Suppose $v=a_{1}v_{1}+\cdots+a_{n}v_{n}$ and also $v=b_{1}v_{1}+\cdots+b_{n}v_{n}$. By subtraction $(a_{1}-b_{1})v_{1}+\cdots+(a_{n}-b_{n})v_{n}$ is the zero vector. From the independence of the $v$'s, each $a_{i}-b_{i}=0$. Hence $a_{i}=b_{i}$, and there are not two ways to produce $v$.

Example 3 The columns of $I=\begin{bmatrix}1&0\\0&1\end{bmatrix}$ produce the “standard basis” for $\mathbf{R}^{2}$.

The basis vectors $i=\begin{bmatrix}1\\0\end{bmatrix}$ and $j=\begin{bmatrix}0\\1\end{bmatrix}$ are independent. They span $\mathbf{R}^{2}$.

Everybody thinks of this basis first. The vector $i$ goes across and $j$ goes straight up. The columns of the $n$ by $n$ identity matrix give the “standard basis” for $\mathbf{R}^{n}$.

<!-- page 130 -->

Now we find many other bases (infinitely many). The basis is not unique!

Example 4 (Important) The columns of every invertible $n$ by $n$ matrix give a basis for $\mathbf{R}^{n}$:

Invertible matrix
Independent columns
Column space = $R^{3}$

$$
A=\begin{bmatrix}1&0&0\\1&1&0\\1&1&1\end{bmatrix}
$$

Singular matrix
Dependent columns
Column space $\neq R^{3}$

$$
B=\left[\begin{array}{l l l}1&0&1\\1&1&2\\1&1&2\end{array}\right].
$$

The only solution to $Ax=0$ is $x=A^{-1}0=0$. The columns are independent. They span the whole space $\mathbf{R}^{n}$—because every vector $b$ is a combination of the columns. $Ax=b$ can always be solved by $x=A^{-1}b$. Do you see how everything comes together for invertible matrices? Here it is in one sentence :

The vectors $v_{1},\ldots,v_{n}$ are a basis for $\mathbf{R}^{n}$ exactly when they are the columns of an $n$ by $n$ invertible matrix. $\mathbf{R}^{n}$ has infinitely many different bases.

When the columns are dependent, we keep only the pivot columns—the first two columns of $B$ above. Those two columns are independent and they span the column space.

Every set of independent vectors can be extended to a basis. Every spanning set of vectors can be reduced to a basis.

Example 5 This matrix is not invertible. Its columns are not a basis for anything!

One pivot column
One pivot row $(r=1)$ $A=\begin{bmatrix}2&4\\3&6\end{bmatrix}$ reduces to $R_{0}=\begin{bmatrix}1&2\\0&0\end{bmatrix}$.

Example 6 Find bases for the column and row spaces of this rank two matrix :

$$
R_{0}=\begin{bmatrix}1&2&0&3\\0&0&1&4\\0&0&0&0\end{bmatrix}.
$$

Columns 1 and 3 are the pivot columns. They are a basis for the column space of $R_{0}$. The column space is the “$xy$ plane” inside $xyz$ space $\mathbf{R}^{3}$. That plane is not $\mathbf{R}^{2}$, it is a subspace of $\mathbf{R}^{3}$. Columns 2 and 3 are also a basis for the same column space. Which pair of columns of $R_{0}$ is not a basis for its column space?

The row space is a subspace of $\mathbf{R}^{4}$. The simplest basis for that row space is the two nonzero rows of $R_{0}$. The zero vector is never in a basis.

Question Given five vectors in $\mathbf{R}^{7}$, how do you find a basis for the space they span?

First answer Make them the rows of A, and eliminate to find the nonzero rows in R.
Second answer Put the five vectors into the columns of A. Eliminate to find the pivot columns. Those pivot columns in C are a basis for the column space.

Could another basis have more vectors, or fewer? This is a crucial question with a good answer: No. All bases for a vector space contain the same number of vectors.

The number of vectors in any and every basis is the “dimension” of the space.

<!-- page 131 -->

# Dimension of a Vector Space

We have to prove what was just stated. There are many choices for the basis vectors, but the number of basis vectors doesn't change.

If $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{m}$ and $\boldsymbol{w}_{1},\ldots,\boldsymbol{w}_{n}$ are both bases for the same vector space, then $\boldsymbol{m}=\boldsymbol{n}$.

Proof Suppose that there are more $w$'s than $v$'s. From $n>m$ we want to reach a contradiction. The $v$'s are a basis, so each $w$ must be a combination of the $v$'s. If $w_{1}$ equals $a_{11}v_{1}+\cdots+a_{m1}v_{m}$, this is the first column of a matrix multiplication $VA=W$:

$$
\text{Each }w\text{ is a }\\\text{combination}\\\text{of the }v\text{'s}\quad W=\left[w_{1}\ w_{2}\ \ldots\ w_{n}\right]=\left[v_{1}\ \ldots\ v_{m}\right]\left[\begin{array}{cc}a_{11}&a_{1n}\\\vdots&\vdots\\a_{m1}&a_{mn}\end{array}\right]=VA.
$$

We don’t know each $a_{ij}$, but we know the shape of $A$ (it is $m$ by $n$). The second vector $w_{2}$ is also a combination of the $v$’s. The coefficients in that combination fill the second column of $A$. The key is that $A$ has a row for every $v$ and a column for every $w$. $A$ is a short wide matrix, since we assumed $n>m$. So $Ax=0$ has a nonzero solution.

$Ax=0$ gives $VAx=0$ which is $Wx=0$. A combination of the $w$'s gives zero! Then the $w$'s could not be a basis—our assumption $n>m$ is not possible for two bases.
If $m>n$ we exchange the $v$'s and $w$'s and repeat the same steps. The only way to avoid a contradiction is to have $m=n$. This completes the proof that $m=n$.
The number of basis vectors is the dimension. So the dimension of $R^{n}$ is $n$. We now define the important word dimension.

# DEFINITION The dimension of a space is the number of vectors in every basis.

The dimension matches our intuition. The line through $\boldsymbol{v}=(1,5,2)$ has dimension one. It is a subspace with this one vector $\boldsymbol{v}$ in its basis. Perpendicular to that line is the plane $x+5y+2z=0$. This plane has dimension 2. To prove it, we find a basis $(-5,1,0)$ and $(-2,0,1)$. The dimension is 2 because the basis contains two vectors.

The plane is the nullspace of the matrix $A=\begin{bmatrix}1&5&2\end{bmatrix}$, which has two free variables. Our basis vectors $(-5,1,0)$ and $(-2,0,1)$ are the “special solutions” to $Ax=0$. The $n-r$ special solutions always give a basis for the nullspace: dimension $n-r$.

Note about the language of linear algebra We would never say “the rank of a space” or “the dimension of a basis” or “the basis of a matrix”. Those terms have no meaning. It is the dimension of the column space that equals the rank of the matrix.

The row space has dimension $r$

The nullspace has dimension $n-r$

The column space has dimension r

$\mathbf{N}(A^{\mathrm{T}})$ has dimension $m-r$

<!-- page 132 -->

# Bases for Matrix Spaces and Function Spaces

The words “independence” and “basis” and “dimension” are not limited to column vectors. We can ask whether three matrices $A_{1}$, $A_{2}$, $A_{3}$ are independent. When they are 3 by 4 matrices, some combination might give the zero matrix. We can also ask the dimension of the full 3 by 4 matrix space. (That dimension is 12. Twelve matrices in every basis.)
In differential equations, $d^{2}y/dx^{2}=y$ has a space of solutions. One basis is $y=e^{x}$ and $y=e^{-x}$. Counting the basis functions gives the dimension 2 for this solution space. (The dimension is 2 because the linear equation starts with the second derivative.)

Matrix spaces The vector space M contains all 2 by 2 matrices. Its dimension is 4.

One basis is $A_{1},A_{2},A_{3},A_{4}=\begin{bmatrix}1&0\\0&0\end{bmatrix},\begin{bmatrix}0&1\\0&0\end{bmatrix},\begin{bmatrix}0&0\\1&0\end{bmatrix},\begin{bmatrix}0&0\\0&1\end{bmatrix}.$

Those matrices are linearly independent. We are not looking at their columns, but at the whole matrix. Combinations of those four matrices can produce any matrix in M.

Every $A$ combines the basis matrices

$$
c_{1}A_{1}+c_{2}A_{2}+c_{3}A_{3}+c_{4}A_{4}=\begin{bmatrix}c_{1}&c_{2}\\c_{3}&c_{4}\end{bmatrix}=A.
$$

A is zero only if the c's are all zero—this proves independence of $A_{1}$, $A_{2}$, $A_{3}$, $A_{4}$.

The three matrices $A_{1}$, $A_{2}$, $A_{4}$ are a basis for a subspace—the upper triangular matrices. Its dimension is 3. $A_{1}$ and $A_{4}$ are a basis for the diagonal matrices. What is a basis for the symmetric matrices? Keep $A_{1}$ and $A_{4}$, and throw in $A_{2}+A_{3}$.

The dimension of the whole $n$ by $n$ matrix space is $n^{2}$.

The dimension of the subspace of upper triangular matrices is $\frac{1}{2}n^{2}+\frac{1}{2}n$.

The dimension of the subspace of diagonal matrices is n.

The dimension of the subspace of symmetric matrices is $\frac{1}{2}n^{2}+\frac{1}{2}n$ (why ?).

Function spaces The equations $d^{2}y/dx^{2}=0$ and $d^{2}y/dx^{2}=-y$ and $d^{2}y/dx^{2}=y$ involve the second derivative. In calculus we solve to find the functions $y(x)$ :

$y''=0$ is solved by any linear function $y=cx+d$

$y''=-y$ is solved by any combination $y=c\sin x+d\cos x$

$y''=y$ is solved by any combination $y=ce^{x}+de^{-x}$.

That solution space for $y''=-y$ has two basis functions: $\sin x$ and $\cos x$. The space for $y''=0$ has $x$ and $1$. It is the “nullspace” of the second derivative! The dimension is $2$ in each case (these are second-order equations).

The solutions of $y''=2$ don't form a subspace—the right side $b=2$ is not zero. A particular solution is $y(x)=x^{2}$. The complete solution is $y(x)=x^{2}+cx+d$. All those functions satisfy $y''=2$. Notice the particular solution plus any function $cx+d$ in the nullspace. A linear differential equation is like a linear matrix equation $Ax=b$.

We end here with the space $\mathbf{Z}$ that contains only the zero vector. The dimension of this space is zero. The empty set (containing no vectors) is a basis for $\mathbf{Z}$. We can never allow the zero vector into a basis, because then linear independence is lost.

<!-- page 133 -->

The key words in this section were independence, span, basis, dimension.

1. The columns of $A$ are independent if $x=0$ is the only solution to $Ax=0$.

2. The vectors $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{r}$ span a space if their combinations fill that space.

3. A basis consists of linearly independent vectors that span the space. Every vector in the space is a unique combination of the basis vectors.

4. All bases for a space have the same number of vectors. This number of vectors in a basis is the dimension of the space.

5. The pivot columns are one basis for the column space. The dimension of $\mathbf{C}(A)$ is $r$.

# ■ WORKED EXAMPLES

3.4 A (Important example) Suppose $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ is a basis for $\mathbf{R}^{n}$ and the $n$ by $n$ matrix $A$ is invertible. Show that $A\boldsymbol{v}_{1},\ldots,A\boldsymbol{v}_{n}$ is also a basis for $\mathbf{R}^{n}$.

Solution In matrix language: Put the basis vectors $v_{1},\ldots,v_{n}$ in the columns of an invertible (!) matrix $V$. Then $Av_{1},\ldots,Av_{n}$ are the columns of $AV$. Since $A$ is invertible, so is $AV$. Its columns give a basis.

In vector language: Suppose $c_{1}Av_{1}+\cdots+c_{n}Av_{n}=0$. This is $Av=0$ with $v=c_{1}v_{1}+\cdots+c_{n}v_{n}$. Multiply by $A^{-1}$ to reach v=0. By linear independence of the v's, all $c_{i}=0$. This shows that the Av's are independent.

To show that the $Av$'s span $\mathbf{R}^{n}$, solve $c_{1}Av_{1}+\cdots+c_{n}Av_{n}=b$ which is the same as $c_{1}v_{1}+\cdots+c_{n}v_{n}=A^{-1}b$. Since the $v$'s are a basis, this must be solvable.

3.4 B Start with the vectors $\boldsymbol{v}_{1}=(1,2,0)$ and $\boldsymbol{v}_{2}=(2,3,0)$. (a) Are they linearly independent? (b) Are they a basis for any space $\boldsymbol{V}$? (c) What is the dimension of $\boldsymbol{V}$? (d) Which matrices $A$ have $\boldsymbol{V}$ as their column space? (e) Which matrices have $\boldsymbol{V}$ as their nullspace? (f) Describe all vectors $\boldsymbol{v}_{3}$ that complete a basis $\boldsymbol{v}_{1},\boldsymbol{v}_{2},\boldsymbol{v}_{3}$ for $\mathbf{R}^{3}$.

# Solution

(a) $v_{1}$ and $v_{2}$ are independent—the only combination to give $0$ is $0v_{1}+0v_{2}$.

(b) Yes, they are a basis for the space $\mathbf{V}$ that they span : All vectors $(x,y,0)$.

(c) The dimension of V is 2 since the basis contains two vectors.

(d) This $\mathbf{V}$ is the column space of any 3 by $n$ matrix $A$ of rank 2, if every column is a combination of $v_{1}$ and $v_{2}$. In particular $A$ could just have columns $v_{1}$ and $v_{2}$.

(e) This $\mathbf{V}$ is the nullspace of any $m$ by 3 matrix $B$ of rank 1, if every row is a multiple of $(0,0,1)$. In particular take $B=[0\ 0\ 1]$. Then $Bv_{1}=0$ and $Bv_{2}=0$.

(f) Any third vector $\boldsymbol{v}_{3}=(a,b,c)$ will complete a basis for $\mathbf{R}^{3}$ provided $c\neq0$.

<!-- page 134 -->

![](../images/c111ef02674c223bef3b92b0.png)

*Figure 3.3: $Ax_{r}=b$ is in the column space of $A$ and $Ax_{n}=0$. The complete solution to $Ax=b$ is $x=$ one $x_{r}+$ any $x_{n}$.*

Change of basis Start with independent vectors $w_{1},w_{2},w_{3}$. Take combinations of those vectors to produce $v_{1},v_{2},v_{3}$. Write the combinations in matrix form as $V=WB$:

$$
\begin{array}{l}\boldsymbol{v}_{1}=\boldsymbol{w}_{1}+\boldsymbol{w}_{2}\\\boldsymbol{v}_{2}=\boldsymbol{w}_{1}+2\boldsymbol{w}_{2}+\boldsymbol{w}_{3}\\\boldsymbol{v}_{3}=\boldsymbol{w}_{2}+\boldsymbol{c}\boldsymbol{w}_{3}\end{array}\quad\text{which is}\quad\left[\boldsymbol{v}_{1}\ \boldsymbol{v}_{2}\ \boldsymbol{v}_{3}\right]=\left[\boldsymbol{w}_{1}\ \boldsymbol{w}_{2}\ \boldsymbol{w}_{3}\right]\left[\begin{array}{ccc}1&1&0\\1&2&1\\0&1&\boldsymbol{c}\end{array}\right].
$$

What is the test on $B$ to see if $V=WB$ has independent columns? If $c\neq1$ show that $v_{1},v_{2},v_{3}$ are linearly independent. If $c=1$ show that the $v$'s are linearly dependent.

Solution For independent columns, the nullspace of $V$ must contain only the zero vector.
$Vx=0$ requires $x=(0,0,0)$.

If $c=1$ in our problem, we can see dependence in two ways. First, $v_{1}+v_{3}$ will be the same as $v_{2}$. Then $v_{1}-v_{2}+v_{3}=0$—which says that the $v$'s are dependent.

The other way is to look at the nullspace of $B$. If $c=1$, the vector $\boldsymbol{x}=(1,-1,1)$ is in that nullspace, and $B\boldsymbol{x}=\boldsymbol{0}$. Then certainly $WB\boldsymbol{x}=\boldsymbol{0}$ which is the same as $V\boldsymbol{x}=0$. So the $v$'s are dependent: $v_{1}-v_{2}+v_{3}=\boldsymbol{0}$. If $c\neq1$ then $B$ is invertible.

The general rule is “independent $v$’s from independent $w$’s when $B$ is invertible”. And if these vectors are in $\mathbf{R}^{3}$, they are not only independent—they are a basis for $\mathbf{R}^{3}$. “Basis of $v$’s from basis of $w$’s when the change of basis matrix $B$ is invertible.”

<!-- page 135 -->

# Problem Set 3.4

# Questions 1–10 are about linear independence and linear dependence.

1 Show that $v_{1}$, $v_{2}$, $v_{3}$ are independent but $v_{1}$, $v_{2}$, $v_{3}$, $v_{4}$ are dependent:

$$
\boldsymbol{v}_{1}=\begin{bmatrix}1\\0\\0\end{bmatrix}\quad\boldsymbol{v}_{2}=\begin{bmatrix}1\\1\\0\end{bmatrix}\quad\boldsymbol{v}_{3}=\begin{bmatrix}1\\1\\1\end{bmatrix}\quad\boldsymbol{v}_{4}=\begin{bmatrix}2\\3\\4\end{bmatrix}.
$$

Solve $c_{1}v_{1}+c_{2}v_{2}+c_{3}v_{3}+c_{4}v_{4}=0$ or $Ax=0$. The $v$'s go in the columns of $A$.

2 (Recommended) Find the largest possible number of independent vectors among

$$
\boldsymbol{v}_{1}=\begin{bmatrix}1\\-1\\0\\0\end{bmatrix}\quad\boldsymbol{v}_{2}=\begin{bmatrix}1\\0\\-1\\0\end{bmatrix}\quad\boldsymbol{v}_{3}=\begin{bmatrix}1\\0\\0\\-1\end{bmatrix}\quad\boldsymbol{v}_{4}=\begin{bmatrix}0\\1\\-1\\0\end{bmatrix}\quad\boldsymbol{v}_{5}=\begin{bmatrix}0\\1\\0\\-1\end{bmatrix}\quad\boldsymbol{v}_{6}=\begin{bmatrix}0\\0\\1\\-1\end{bmatrix}
$$

3 Prove that if $a=0$ or $d=0$ or $f=0$ (3 cases), the columns of $U$ are dependent:

$$
U=\begin{bmatrix}a&b&c\\0&d&e\\0&0&f\end{bmatrix}.
$$

4 If $a,d,f$ in Question 3 are nonzero, show that the only solution to $Ux=0$ is $x=0$. An upper triangular $U$ with no diagonal zeros has independent columns.

5 Decide the dependence or independence of

(a) the vectors $(1,3,2)$ and $(2,1,3)$ and $(3,2,1)$

(b) the vectors $(1,-3,2)$ and $(2,1,-3)$ and $(-3,2,1)$.

6 Choose three independent columns of $U$. Then make two other choices. Do the same for $A$.

$$
U=\begin{bmatrix}2&3&4&1\\0&6&7&0\\0&0&0&9\\0&0&0&0\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}2&3&4&1\\0&6&7&0\\0&0&0&9\\4&6&8&2\end{bmatrix}.
$$

7 If $w_{1},w_{2},w_{3}$ are independent vectors, show that the differences $v_{1}=w_{2}-w_{3}$ and $v_{2}=w_{1}-w_{3}$ and $v_{3}=w_{1}-w_{2}$ are dependent. Find a combination of the v's that gives zero. Which matrix A in $[v_{1}v_{2}v_{3}]=[w_{1}w_{2}w_{3}]$ A is singular?

8 If $w_{1},w_{2},w_{3}$ are independent vectors, show that the sums $v_{1}=w_{2}+w_{3}$ and $v_{2}=w_{1}+w_{3}$ and $v_{3}=w_{1}+w_{2}$ are independent. (Write $c_{1}v_{1}+c_{2}v_{2}+c_{3}v_{3}=0$ in terms of the w's. Find and solve equations for the c's, to show they are zero.)

<!-- page 136 -->

9 Suppose $\boldsymbol{v}_{1}$, $\boldsymbol{v}_{2}$, $\boldsymbol{v}_{3}$, $\boldsymbol{v}_{4}$ are vectors in $\mathbf{R}^{3}$.

(a) These four vectors are dependent because _____.

(b) The two vectors $v_{1}$ and $v_{2}$ will be dependent if _____ .

(c) The vectors $v_{1}$ and $(0,0,0)$ are dependent because _____.

10 Find two independent vectors on the plane $x+2y-3z-t=0$ in $\mathbf{R}^{4}$. Then find three independent vectors. Why not four? This plane is the nullspace of what matrix?

# Questions 11–14 are about the space spanned by a set of vectors. Take all linear combinations of the vectors.

11 Describe the subspace of $\mathbf{R}^{3}$ (is it a line or plane or $\mathbf{R}^{3}$?) spanned by

(a) the two vectors $(1,1,-1)$ and $(-1,-1,1)$

(b) the three vectors $(0,1,1)$ and $(1,1,0)$ and $(0,0,0)$

(c) all vectors in $\mathbf{R}^{3}$ with whole number components

(d) all vectors with positive components.

12 The vector b is in the subspace spanned by the columns of A when _____ has a solution. The vector c is in the row space of A when _____ has a solution.
True or false: If the zero vector is in the row space, the rows are dependent.

13 Find the dimensions of these 4 spaces. Which two of the spaces are the same? (a) column space of A, (b) column space of U, (c) row space of A, (d) row space of U:

$$
A=\begin{bmatrix}1&1&0\\1&3&1\\3&1&-1\end{bmatrix}\text{ and }U=\begin{bmatrix}1&1&0\\0&2&1\\0&0&0\end{bmatrix}.
$$

14 $v+w$ and $v-w$ are combinations of $v$ and $w$. Write $v$ and $w$ as combinations of $v+w$ and $v-w$. The two pairs of vectors _____ the same space. When are they a basis for the same space?

Questions 15–25 are about the requirements for a basis.

15 If $v_{1},\ldots,v_{n}$ are linearly independent, the space they span has dimension _____. These vectors are a _____ for that space. If the vectors are the columns of an $m$ by $n$ matrix, then $m$ is _____ than $n$. If $m=n$, that matrix is _____.

16 Find a basis for each of these subspaces of $\mathbf{R}^{4}$:

(a) All vectors whose components are equal.

(b) All vectors whose components add to zero.

(c) All vectors that are perpendicular to $(1,1,0,0)$ and $(1,0,1,1)$.

(d) The column space and the nullspace of $I$ (4 by 4).

<!-- page 137 -->

17 Find three different bases for the column space of $U=\begin{bmatrix}1&0&1&0&1\\0&1&0&1&0\end{bmatrix}$. Then find two different bases for the row space of $U$.

18 Suppose $\boldsymbol{v}_{1},\boldsymbol{v}_{2},\ldots,\boldsymbol{v}_{6}$ are six vectors in $\mathbf{R}^{4}$.

(a) Those vectors (do)(do not)(might not) span $\mathbf{R}^{4}$.
(b) Those vectors (are)(are not)(might be) linearly independent.
(c) Any four of those vectors (are)(are not)(might be) a basis for $\mathbf{R}^{4}$.

19 The columns of $A$ are $n$ vectors from $\mathbf{R}^{m}$. If they are linearly independent, what is the rank of $A$? If they span $\mathbf{R}^{m}$, what is the rank? If they are a basis for $\mathbf{R}^{m}$, what then? Looking ahead: The rank $r$ counts the number of _____ columns.

20 Find a basis for the plane $x-2y+3z=0$ in $\mathbb{R}^{3}$. Then find a basis for the intersection of that plane with the $xy$ plane. Then find a basis for all vectors perpendicular to the plane.

21 Suppose the columns of a 5 by 5 matrix $A$ are a basis for $\mathbf{R}^{5}$.

21 Suppose the columns of a 5 by 5 matrix $A$ are a basis for $\mathbf{R}^{5}$.
(a) The equation $Ax=0$ has only the solution $x=0$ because _____.
(b) If $b$ is in $\mathbf{R}^{5}$ then $Ax=b$ is solvable because the basis vectors _____ $\mathbf{R}^{5}$.
Conclusion: $A$ is invertible. Its rank is 5. Its rows are also a basis for $\mathbf{R}^{5}$.

22 Suppose $\mathbf{S}$ is a 5-dimensional subspace of $\mathbf{R}^{6}$. True or false (example if false):
(a) Every basis for $\mathbf{S}$ can be extended to a basis for $\mathbf{R}^{6}$ by adding one more vector.
(b) Every basis for $\mathbf{R}^{6}$ can be reduced to a basis for $\mathbf{S}$ by removing one vector.

23 $U$ comes from $A$ by subtracting row 1 from row 3:

$$
A=\begin{bmatrix}1&3&2\\0&1&1\\1&3&2\end{bmatrix}\quad\text{and}\quad U=\begin{bmatrix}1&3&2\\0&1&1\\0&0&0\end{bmatrix}.
$$

Find bases for the two column spaces. Find bases for the two row spaces. Find bases for the two nullspaces. Which spaces stay fixed in elimination?

24 True or false (give a good reason):

(a) If the columns of a matrix are dependent, so are the rows.
(b) The column space of a 2 by 2 matrix is the same as its row space.
(c) The column space of a 2 by 2 matrix has the same dimension as its row space.
(d) The columns of a matrix are a basis for the column space.

25 Suppose $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{k}$ span $\mathbf{R}^{n}$. How would you reduce this set to a basis? Suppose $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{j}$ are independent in $\mathbf{R}^{n}$. How would you add vectors to reach a basis?

<!-- page 138 -->

3.4. Independence, Basis, and Dimension

26 For which numbers c and d do these matrices have rank 2?

$$
A=\begin{bmatrix}1&2&5&0&5\\0&0&c&2&2\\0&0&0&d&2\end{bmatrix}\text{ and }B=\begin{bmatrix}c&d\\d&c\end{bmatrix}.
$$

Questions 27–31 are about spaces where the “vectors” are matrices.

27 Find a basis (and the dimension) for each of these subspaces of 3 by 3 matrices:

(a) All diagonal matrices.

(b) All symmetric matrices $(A^{\mathrm{T}}=A)$.

(c) All skew-symmetric matrices $(A^{T}=-A)$.

28 Construct six linearly independent 3 by 3 echelon matrices $U_{1},\ldots,U_{6}$.

29 Find a basis for the space of all 2 by 3 matrices whose columns add to zero. Find a basis for the subspace whose rows also add to zero.

30 What subspace of 3 by 3 matrices is spanned (take all combinations) by

(a) the invertible matrices?

(b) the rank one matrices?

(c) the identity matrix?

31 Find a basis for the space of 2 by 3 matrices whose nullspace contains $(2,1,1)$.

Questions 32–36 are about spaces where the “vectors” are functions.

32 (a) Find all functions that satisfy $\frac{dy}{dx}=0$.

(b) Choose a particular function that satisfies $\frac{dy}{dx}=3$.

(c) Find all functions that satisfy $\frac{dy}{dx}=3$.

33 The cosine space $\mathbf{F}_{3}$ contains all combinations $y(x)=A\cos x+B\cos2x+C\cos3x$. Find a basis for the subspace with $y(0)=0$.

34 Find a basis for the space of functions that satisfy

(a) $\frac{dy}{dx}-2y=0$

(b) $\frac{dy}{dx}-\frac{y}{x}=0.$

35 Suppose $y_{1}(x)$, $y_{2}(x)$, $y_{3}(x)$ are three different functions of x. The vector space they span could have dimension 1, 2, or 3. Give an example of $y_{1}$, $y_{2}$, $y_{3}$ to show each possibility.

36 Find a basis for the space of polynomials $p(x)$ of degree $\leq3$. Find a basis for the subspace with $p(1)=0$.

37 Find a basis for the space $\mathbf{S}$ of vectors $(a,b,c,d)$ with $a+c+d=0$ and also for the space $\mathbf{T}$ with $a+b=0$ and $c=2d$. What is the dimension of the intersection $\mathbf{S}\cap\mathbf{T}$?

<!-- page 139 -->

38 Suppose $A$ is 5 by 4 with rank 4. Show that $Ax=b$ has no solution when the 5 by 5 matrix $[A\ b]$ is invertible. Show that $Ax=b$ is solvable when $[A\ b]$ is singular.

39 Find bases for all solutions to $d^{2}y/dx^{2}=y(x)$ and then $d^{2}y/dx^{2}=-y(x)$.

# Challenge Problems

40 Write the 3 by 3 identity matrix as a combination of the other five permutation matrices! Then show that those five matrices are linearly independent. This is a basis for the subspace of 3 by 3 matrices with row and column sums all equal.

41 Choose $x=(x_{1},x_{2},x_{3},x_{4})$ in $\mathbf{R}^{4}$. It has 24 rearrangements like $(x_{2},x_{1},x_{3},x_{4})$ and $(x_{4},x_{3},x_{1},x_{2})$. Those 24 vectors, including $x$ itself, span a subspace $\mathbf{S}$. Find specific vectors $x$ so that the dimension of $\mathbf{S}$ is: (a) zero, (b) one, (c) three, (d) four.

42 Intersections and sums have $\dim(\mathbf{V})+\dim(\mathbf{W})=\dim(\mathbf{V}\cap\mathbf{W})+\dim(\mathbf{V}+\mathbf{W})$. Start with a basis $u_{1},\ldots,u_{r}$ for the intersection $\mathbf{V}\cap\mathbf{W}$. Extend with $v_{1},\ldots,v_{s}$ to a basis for $\mathbf{V}$, and separately $w_{1},\ldots,w_{t}$ to a basis for $\mathbf{W}$. Prove that the $u$'s, $v$'s and $w$'s together are independent: dimensions $(r+s)+(r+t)=(r)+(r+s+t)$.

43 Inside $\mathbf{R}^{n}$, suppose dimension $(\mathbf{V})+\text{dimension}(\mathbf{W})>n$. Show that some nonzero vector is in both $\mathbf{V}$ and $\mathbf{W}$. Hint: Put a basis for $V$ and a basis for $W$ into the columns of a matrix $A$, and solve $Ax=0$.

44 Suppose $A$ is 10 by 10 and $A^{2}=0$ (zero matrix). So $A$ multiplies each column of $A$ to give the zero vector. Then the column space of $A$ is contained in the ___. If $A$ has rank $r$, those subspaces have dimension $r\leq10-r$. So the rank is $r\leq5$.

<!-- page 140 -->

# 3.5 Dimensions of the Four Subspaces

1 The column space $\mathbf{C}(A)$ and the row space $\mathbf{C}(A^{T})$ both have dimension $r$ (the rank of $A$).
2 The nullspace $\mathbf{N}(A)$ has dimension $n-r$. The left nullspace $\mathbf{N}(A^{T})$ has dimension $m-r$.
3 Elimination from $A$ to $R_{0}$ changes $\mathbf{C}(A)$ and $\mathbf{N}(A^{T})$ (but their dimensions don't change).

The main theorem in this chapter connects rank and dimension. The rank of a matrix counts independent columns. The dimension of a subspace is the number of vectors in a basis. We can count pivots or basis vectors. The rank of A reveals the dimensions of all four fundamental subspaces. Here are the subspaces, including the new one.

Two subspaces come directly from $A$, and the other two come from $A^{T}$.

<table><tr><td>Four Fundamental Subspaces</td><td>Dimensions</td></tr><tr><td>1. The row space is $C(A^{T})$, a subspace of $R^{n}$.</td><td>r</td></tr><tr><td>2. The column space is $C(A)$, a subspace of $R^{m}$.</td><td>r</td></tr><tr><td>3. The nullspace is $N(A)$, a subspace of $R^{n}$.</td><td>n - r</td></tr><tr><td>4. The left nullspace is $N(A^{T})$, a subspace of $R^{m}$.</td><td>m - r</td></tr></table>

We know $\mathbf{C}(A)$ and $\mathbf{N}(A)$ pretty well. Now $\mathbf{C}(A^{\mathrm{T}})$ and $\mathbf{N}(A^{\mathrm{T}})$ come forward. The row space contains all combinations of the rows. This row space is the column space of $A^{\mathrm{T}}$.

For the left nullspace we solve $A^{\text{T}}\boldsymbol{y}=0$—that system is $n$ by $m$. In Example 2 this produces one of the great equations of applied mathematics—Kirchhoff’s Current Law. The currents flow around a network, and they can’t pile up at the nodes. The matrix $A$ is the incidence matrix of a graph. Its four subspaces come from nodes and edges and loops and trees. Those subspaces are connected in an absolutely beautiful way.

Part 1 of the Fundamental Theorem finds the dimensions of the four subspaces. One fact stands out: The row space and column space have the same dimension $r$. This number $r$ is the rank of $A$ (Chapter 1). The other important fact involves the two nullspaces:

$\mathbf{N}(A)$ and $\mathbf{N}(A^{\mathrm{T}})$ have dimensions $n-r$ and $m-r$, to make up the full $n$ and $m$.

Part 2 of the Fundamental Theorem will describe how the four subspaces fit together: Nullspace perpendicular to row space, and $\mathbf{N}(A^{\mathrm{T}})$ perpendicular to $\mathbf{C}(A)$. That completes the “right way” to understand $Ax=b$. Stay with it—you are doing real mathematics.

<!-- page 141 -->

# The Four Subspaces for $R_{0}$

Suppose $A$ is reduced to its row echelon form $R_{0}$. For that special form, the four subspaces are easy to identify. We will find a basis for each subspace and check its dimension. Then we watch how the subspaces change (two of them don't change!) as we look back at $A$. The main point is that the four dimensions are the same for $A$ and $R_{0}$.

For $A$ and $R$, one of the four subspaces can have different dimensions—because zero rows are removed in $R$, which changes $m$.

As a specific 3 by 5 example, look at the four subspaces for this echelon matrix $R_{0}$:

$$
\begin{array}{r}\boldsymbol{m}=\boldsymbol{3}\\\boldsymbol{n}=\boldsymbol{5}\\\boldsymbol{r}=\boldsymbol{2}\end{array}\qquad\boldsymbol{R_{0}}=\begin{bmatrix}\boldsymbol{1}&\boldsymbol{3}&\boldsymbol{5}&0&\boldsymbol{7}\\0&0&0&\boldsymbol{1}&\boldsymbol{2}\\0&0&0&0&0\end{bmatrix}
$$

pivot rows 1 and 2

pivot columns 1 and 4

The rank of this matrix is $r=2$ (two pivots). Take the four subspaces in order.

1. The row space has dimension 2, matching the rank.

Reason: The first two rows are a basis. The row space contains combinations of all three rows, but the third row (the zero row) adds nothing to the row space.

The pivot rows 1 and 2 are independent. That is obvious for this example, and it is always true. If we look only at the pivot columns, we see the $r$ by $r$ identity matrix. There is no way to combine its rows to give the zero row (except by the combination with all coefficients zero). So the $r$ pivot rows (the rows of $R$) are a basis for the row space.

The dimension of the row space is the rank $r$. The nonzero rows of $R_{0}$ form a basis.

2. The column space of $R_{0}$ also has dimension $r=2$.

Reason: The pivot columns 1 and 4 form a basis. They are independent because they contain the $r$ by $r$ identity matrix. No combination of those pivot columns can give the zero column (except the combination with all coefficients zero). And they also span the column space. Every other (free) column is a combination of the pivot columns. Actually the combinations we need are the three special solutions!

Column 2 is 3 (column 1). The special solution is $(-3,1,0,0,0)$.

Column 3 is 5 (column 1). The special solution is $(-5,0,1,0,0,)$

Column 5 is 7 (column 1) + 2 (column 4). That solution is $(-7,0,0,-2,1)$.

The pivot columns are independent, and they span $\mathbf{C}(R_{0})$, so they are a basis for $\mathbf{C}(R_{0})$.

The dimension of the column space is the rank r. The pivot columns form a basis.

<!-- page 142 -->

3. The nullspace of $R_{0}$ has dimension $n-r=5-2$. The 3 free variables give 3 special solutions to $R_{0}x=0$. Set the free variables to 1 and 0 and 0.

$$
\boldsymbol{s}_{2}=\begin{bmatrix}-3\\\mathbf{1}\\\mathbf{0}\\0\\\mathbf{0}\end{bmatrix}\quad\boldsymbol{s}_{3}=\begin{bmatrix}-5\\\mathbf{0}\\\mathbf{1}\\0\\\mathbf{0}\end{bmatrix}\quad\boldsymbol{s}_{5}=\begin{bmatrix}-7\\\mathbf{0}\\\mathbf{0}\\-2\\\mathbf{1}\end{bmatrix}\quad\begin{array}{l}R_{0}\boldsymbol{x}=\mathbf{0}\text{ has the }\\\text{complete solution}\\\boldsymbol{x}=x_{2}\boldsymbol{s}_{2}+x_{3}\boldsymbol{s}_{3}+x_{5}\boldsymbol{s}_{5}\\\text{The nullspace has dimension 3.}\end{array}
$$

Reason: There is a special solution for each free variable. With $n$ variables and $r$ pivots, that leaves $n-r$ free variables and special solutions. The special solutions are independent, because you can see the identity matrix in rows 2, 3, 5.

The nullspace $\mathbf{N}(A)$ has dimension $n-r$. The special solutions form a basis.

4. The nullspace of $R_{0}^{\mathrm{T}}$ (left nullspace of $R_{0}$) has dimension $m-r=3-2$.

Reason : $R_{0}$ has $r$ independent rows and $m-r$ zero rows. Then $R_{0}^{T}$ has $r$ independent columns and $m-r$ zero columns. So $y$ in the nullspace of $R_{0}^{T}$ can have nonzeros in its last $m-r$ entries. The example has $m-r=1$ zero column in $R_{0}^{T}$ and 1 nonzero in $y$.

$$
R_{0}^{\mathbf{T}}\boldsymbol{y}=\left[\begin{array}{i i i}\mathbf{1}&0&0\\\mathbf{3}&0&0\\\mathbf{5}&0&0\\0&\mathbf{1}&0\\\mathbf{7}&\mathbf{2}&0\end{array}\right]\left[\begin{array}{i}y_{1}\\y_{2}\\y_{3}\end{array}\right]=\left[\begin{array}{i}0\\0\\0\\0\\0\end{array}\right]\quad\mathrm{is~solved~by~}\boldsymbol{y}=\left[\begin{array}{i}0\\0\\y_{3}\end{array}\right].\tag{1}
$$

Because of zero rows in $R_{0}$ and zero columns in $R_{0}^{\mathrm{T}}$, it is easy to see the dimension (and even a basis) for this fourth fundamental subspace :

If $R_{0}$ has $m-r$ zero rows, its left nullspace has dimension $m-r$.

Why is this a “left nullspace”? Because we can transpose $R_{0}^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{0}$ to $\boldsymbol{y}^{\mathrm{T}}R_{0}=\boldsymbol{0}^{\mathrm{T}}$. Now $\boldsymbol{y}^{\mathrm{T}}$ is a row vector to the left of $R$. This subspace came fourth, and some linear algebra books omit it—but that misses the beauty of the whole subject.

In $R^{n}$ the row space and nullspace have dimensions $r$ and $n-r$ (adding to $n$).

In $\mathbf{R}^{m}$ the column space and left nullspace have dimensions $r$ and $m-r$ (total $m$).

We have a job still to do. The four subspace dimensions for $A$ are the same as for $R_{0}$. The job is to explain why. $A$ is now any matrix that reduces to $R_{0}=rref(A)$.

This $A$ reduces to $R_{0}$

$$
A=\left[\begin{array}{c c c c c}1&3&5&0&7\\0&0&0&1&2\\\mathbf{1}&\mathbf{3}&\mathbf{5}&\mathbf{1}&\mathbf{9}\end{array}\right]
$$

Same row space as $R_{0}$
Different column space
But same dimension !

<!-- page 143 -->

![](../images/d4953496412b1080e246c00d.png)

*Figure 3.4: The dimensions of the Four Fundamental Subspaces (for $R_{0}$ and for $A$).*

# The Four Subspaces for A

1 A has the same row space as $R_{0}$ and R. Same dimension r and same basis.

Reason: Every row of $A$ is a combination of the rows of $R_{0}$. Also every row of $R_{0}$ is a combination of the rows of $A$. Elimination changes rows, but not row spaces.

Since $A$ has the same row space as $R_{0}$, the first $r$ rows of $R_{0}$ are still a basis. Or we could choose $r$ suitable rows of the original $A$. They might not always be the first $r$ rows of $A$, because those could be dependent. The good $r$ rows of $A$ are the ones that end up as pivot rows in $R_{0}$ and $R$.

2 The column space of A has dimension r. The column rank equals the row rank.

The number of independent columns = the number of independent rows.

Wrong reason: “$A$ and $R_{0}$ have the same column space.” This is false. The columns of $R_{0}$ often end in zeros. The columns of $A$ don’t often end in zeros. Then $\mathbf{C}(A)$ is not $\mathbf{C}(R_{0})$.

Right reason: The same combinations of the columns are zero (or not) for $A$ and $R_{0}$. Dependent in $A\Leftrightarrow$ dependent in $R_{0}$. Say that another way: $Ax=0$ exactly when $R_{0}x=0$. The column spaces are different, but their dimensions are the same—equal to the rank $r$.

Conclusion The $r$ pivot columns of $A$ are a basis for its column space $\mathbf{C}(A)$.

<!-- page 144 -->

# 3 A has the same nullspace as $R_{0}$. Same dimension $n-r$ and same basis.

Reason: Elimination doesn't change the solutions to Ax = 0. The special solutions are a basis for this nullspace (as we always knew). There are n - r free variables, so the nullspace dimension is n - r. This is the Counting Theorem: $r+(n-r)$ equals n.

$(\text{dimension of column space})+(\text{dimension of nullspace})=\text{dimension of R}^{n}.$

# 4 The left nullspace of $A$ (the nullspace of $A^{T}$) has dimension $m-r$.

Reason: $A^{T}$ is just as good a matrix as $A$. When we know the dimensions for every $A$, we also know them for $A^{T}$. Its column space was proved to have dimension $r$. Since $A^{T}$ is $n$ by $m$, the “whole space” is now $\mathbf{R}^{m}$. The counting rule for $A$ was $r+(n-r)=n$. The counting rule for $A^{T}$ is $r+(m-r)=m$. We have all details of a big theorem :

Fundamental Theorem of Linear Algebra, Part 1

The column space and row space both have dimension $r$.

The nullspaces have dimensions $n-r$ and $m-r$.

By concentrating on spaces of vectors, not on individual numbers or vectors, we get these clean rules. You will soon take them for granted—eventually they begin to look obvious. But if you write down an 11 by 17 matrix with 187 nonzero entries, I don’t think most people would see why these facts are true:

Two key facts dimension of $\mathbf{C}(A)=\text{dimension of }\mathbf{C}(A^{\mathrm{T}})=\text{rank of }A$ dimension of $\mathbf{C}(A)+\text{dimension of }\mathbf{N}(A)=17$.

Every vector $Ax=b$ in the column space comes from exactly one $x$ in the row space! (If we also have $Ay=b$ then $A(x-y)=b-b=0$. So $x-y$ is in the nullspace as well as the row space, which forces $x=y$.) From its row space to its column space, $A$ is like an $r$ by $r$ invertible matrix.

It is the nullspaces that force us to define a “pseudoinverse of $A$” in Section 4.5.

Example 1 $A=\begin{bmatrix}1&2&3\\2&4&6\end{bmatrix}$ has m = 2 with n = 3. The rank is r = 1.

The row space is the line through $(1,2,3)$. The nullspace is the plane $x_{1}+2x_{2}+3x_{3}=0$. The line and plane dimensions still add to $1+2=3$. The column space and left nullspace are perpendicular lines in $\mathbf{R}^{2}$. Dimensions $1+1=2$.

Column space = line through $\begin{bmatrix}1\\2\end{bmatrix}$ Left nullspace = line through $\begin{bmatrix}2\\-1\end{bmatrix}$.

Final point: The y's in the left nullspace combine the rows of A to give the zero row.

<!-- page 145 -->

Example 2 You have nearly finished three chapters with made-up equations, and this can't continue forever. Here is a better example of five equations (one equation for every edge in Figure 3.4). The five equations have four unknowns (one for every node). The important matrix in $Ax=b$ is an incidence matrix. It has 1 and -1 on every row.

```
```
Differences $Ax = b$
across edges 1, 2, 3, 4, 5
between nodes 1, 2, 3, 4
$m = 5$ and $n = 4$
$\begin{boxed{
\begin{array}{lllll}
-x_1 & +x_2 & & & = b_1 \\
-x_1 & & +x_3 & & = b_2 \\
& -x_2 & +x_3 & & = b_3 \\
& -x_2 & & +x_4 & = b_4 \\
& & -x_3 & +x_4 & = b_5
\end{array}
\end{boxed}$
(2)
```

If you understand the four fundamental subspaces for this matrix (the column spaces and the nullspaces for $A$ and $A^{T}$) you have captured a central idea of linear algebra.

![](../images/c5332d966f45d21e3b184a28.png)

*Figure 3.5: A “graph” with 5 edges and 4 nodes. A is its 5 by 4 incidence matrix.*

The nullspace $\mathbf{N}(A)$ To find the nullspace we set $b=0$. Then the first equation says $x_{1}=x_{2}$. The second equation is $x_{3}=x_{1}$. Equation 4 is $x_{2}=x_{4}$. All four unknowns $x_{1},x_{2},x_{3},x_{4}$ have the same value c. The vectors $\boldsymbol{x}=(c,c,c,c)$ fill the nullspace of A.

That nullspace is a line in $\mathbf{R}^{4}$. The special solution $x=(1,1,1,1)$ is a basis for $\mathbf{N}(A)$. The dimension of $\mathbf{N}(A)$ is 1 (one vector in the basis). The rank of $A$ must be 3, since $n-r=4-3=1$. We now know the dimensions of all four subspaces.

The column space $\mathbf{C}(A)$ There must be $r=3$ independent columns. The fast way is to look at the first 3 columns of $A$. The systematic way is to find $R_{0}=\text{rref}(A)$.

```
Columns $-1, 1, 0$
1, 0, 1
0, -1, 1
0, -1, 0
0, 0, -1
-1, 0, 1
R_0 = echelon form of A
reduced row $[1, 0, 0, -1]$
0, 1, 0, -1
0, 0, 1, -1
0, 0, 0, 0
0, 0, 0, 0
```

From $R_{0}$ we see again the special solution $\boldsymbol{x}=(1,1,1,1)$. The first 3 columns are basic, the fourth column is free. To produce a basis for $\mathbf{C}(A)$ and not $\mathbf{C}(R_{0})$, we must go back to columns 1, 2, 3 of $A$. The column space has dimension $r=3$.

<!-- page 146 -->

The row space $\mathbf{C}(A^{T})$ The dimension must again be $r=3$. But the first 3 rows of $A$ are not independent: row 3 = row 2 - row 1. So row 3 became zero in elimination, and row 3 was exchanged with row 4. The first three independent rows are rows 1, 2, 4. Those three rows are a basis (one possible basis) for the row space.

<table><tr><td>Edges 1, 2, 3 form a loop in the graph:</td><td>Dependent rows 1, 2, 3.</td></tr><tr><td>Edges 1, 2, 4 form a tree. Trees have no loops!</td><td>Independent rows 1, 2, 4.</td></tr></table>

The left nullspace $\mathbf{N}(A^{T})$ Now we solve $A^{T}\boldsymbol{y}=\boldsymbol{0}$. Combinations of the rows give zero. We already noticed that row 3 = row 2 - row 1, so one solution is $\boldsymbol{y}=(1,-1,1,0,0)$. I would say: That $\boldsymbol{y}$ comes from following the upper loop in the graph. Another $\boldsymbol{y}$ comes from going around the lower loop and it is $\boldsymbol{y}=(0,0,-1,1,-1)$: row 3 = row 4 - row 5. Those two $\boldsymbol{y}$'s are independent, they solve $A^{T}\boldsymbol{y}=\boldsymbol{0}$, and the dimension of $\mathbf{N}(A^{T})$ is $\boldsymbol{m}-\boldsymbol{r}=5-3=2$. So we have a basis for the left nullspace.

You may ask how “loops” and “trees” got into this problem. That didn’t have to happen. We could have used elimination to solve $A^{\mathrm{T}}\boldsymbol{y}=0$. The 4 by 5 matrix $A^{\mathrm{T}}$ would have three pivot columns 1, 2, 4 and two free columns 3, 5. There are two special solutions and the nullspace of $A^{\mathrm{T}}$ has dimension two: $m-r=5-3=2$. But loops and trees identify dependent rows and independent rows in a beautiful way for every incidence matrix.

The equations $Ax=b$ give “voltages” $x_{1},x_{2},x_{3},x_{4}$ at the four nodes. The equations $A^{\mathrm{T}}y=0$ give “currents” $y_{1},y_{2},y_{3},y_{4},y_{5}$ on the five edges. These two equations are Kirchhoff’s Voltage Law and Kirchhoff’s Current Law. Those laws apply to an electrical network. But the ideas behind the words apply all over engineering and science and economics and business. Linear algebra connects the laws to the four subspaces.

Graphs are the most important model in discrete applied mathematics. You see graphs everywhere: roads, pipelines, blood flow, the brain, the Web, the economy of a country or the world. We can understand their matrices $A$ and $A^{T}$. Here is a summary.

The incidence matrix $A$ comes from a connected graph with $n$ nodes and $m$ edges. The row space and column space have dimensions $r=n-1$. The nullspaces of $A$ and $A^{\mathrm{T}}$ have dimensions 1 and $m-n+1$:

$\mathbf{N}(A)$ The constant vectors $(c,c,\ldots,c)$ make up the nullspace of $A:\dim=1$.

$\mathbf{C}(A^{T})$ The edges of any tree give $r$ independent rows of $A:r=n-1$.

C(A) Voltage Law: The components of Ax add to zero around all loops: $\dim=n-1$.

$\mathbf{N}(A^{\mathrm{T}})$ Current Law: $A^{\mathrm{T}}\mathbf{y}=(\text{flow in})-(\text{flow out})=\mathbf{0}$ is solved by loop currents.

There are $m-r=m-n+1$ independent small loops in the graph.

For every graph in a plane, linear algebra yields Euler's formula: Theorem 1 in topology !

$$
(nodes)-(edges)+(small\ loops)=(n)-(m)+(m-n+1)=1
$$

<!-- page 147 -->

# Rank Two Matrices = Rank One plus Rank One

Rank one matrices have the form $uv^{T}$. Here is a matrix $A$ of rank $r=2$. We can't see $r$ immediately from $A$. So we reduce the matrix by row operations to $R_{0}$. $R_{0}$ has the same row space as $A$. Throw away its zero row to find $R$—also with the same row space.

Rank two $A=\begin{bmatrix}1&0&3\\1&1&7\\4&2&20\end{bmatrix}=\begin{bmatrix}1&0\\1&1\\4&2\end{bmatrix}\begin{bmatrix}1&0&3\\0&1&4\end{bmatrix}=CR$ (3)

(3)

Now look at columns. The pivot columns of $R$ are clearly $(1,0)$ and $(0,1)$. Then the pivot columns of $A$ are also in columns 1 and 2: $u_{1}=(1,1,4)$ and $u_{2}=(0,1,2)$. Notice that $C$ has those same first two columns! That was guaranteed since multiplying by two columns of the identity matrix (in $R$) won't change the pivot columns $u_{1}$ and $u_{2}$. When you put in letters for the columns and rows, you see rank 2 = rank 1 + rank 1.

$$
Matrix\ A\ Rank\ two\quad A=\left[\begin{array}{ccc}u_{1}&u_{2}&u_{3}\end{array}\right]\left[\begin{array}{c}v_{1}^{\mathrm{T}}\\v_{2}^{\mathrm{T}}\\zero\ row\end{array}\right]=u_{1}v_{1}^{\mathrm{T}}+u_{2}v_{2}^{\mathrm{T}}
$$

Columns of C times rows of R. Every rank r matrix is a sum of r rank one matrices

# ■ WORKED EXAMPLES

3.5 A Put four 1's into a 5 by 6 matrix of zeros, keeping the dimension of its row space as small as possible. Describe all the ways to make the dimension of its column space as small as possible. Then describe all the ways to make the dimension of its nullspace as small as possible. How to make the sum of the dimensions of all four subspaces small?

Solution The rank is 1 if the four 1's go into the same row, or into the same column. They can also go into two rows and two columns (so $a_{ii}=a_{ij}=a_{ji}=a_{jj}=1$). Since the column space and row space always have the same dimensions, this answers the first two questions: Dimension 1.

The nullspace has its smallest possible dimension $6-4=2$ when the rank is $r=4$. To achieve rank $4$, the $1$'s must go into four different rows and four different columns.

You can't do anything about the sum $r+(n-r)+r+(m-r)=n+m$. It will be $6+5=11$ no matter how the 1's are placed. The sum is 11 even if there aren't any 1's...

If all the other entries of $A$ are 2's instead of 0's, how do these answers change?

<!-- page 148 -->

3.5 B All the rows of $AB$ are combinations of the rows of $B$. So the row space of $AB$ is contained in (possibly equal to) the row space of $B$. $\text{Rank}(AB)\leq\text{rank}(B)$.

Appendix 1 collects the key facts about the ranks of matrices.

# Problem Set 3.5

1 (a) If a 7 by 9 matrix has rank 5, what are the dimensions of the four subspaces? What is the sum of all four dimensions?
(b) If a 3 by 4 matrix has rank 3, what are its column space and left nullspace?

2 Find bases and dimensions for the four subspaces associated with A and B:

$$
A=\begin{bmatrix}1&2&4\\2&4&8\end{bmatrix}\text{ and }B=\begin{bmatrix}1&2&4\\2&5&8\end{bmatrix}.
$$

3 Find a basis for each of the four subspaces associated with A:

$$
A=\begin{bmatrix}0&1&2&3&4\\0&1&2&4&6\\0&0&0&1&2\end{bmatrix}=\begin{bmatrix}1&0&0\\1&1&0\\0&1&1\end{bmatrix}\begin{bmatrix}0&1&2&3&4\\0&0&0&1&2\\0&0&0&0&0\end{bmatrix}.
$$

4 Construct a matrix with the required property or explain why this is impossible:

(a) Column space contains $\begin{bmatrix}1\\1\\0\end{bmatrix},\begin{bmatrix}0\\0\\1\end{bmatrix}$, row space contains $\begin{bmatrix}\frac{1}{2}\\\end{bmatrix},\begin{bmatrix}2\\5\end{bmatrix}$.

(b) Column space has basis $\begin{bmatrix}1\\ \frac{1}{3}\end{bmatrix}$, nullspace has basis $\begin{bmatrix}3\\ 1\\ 1\end{bmatrix}$.

(c) Dimension of nullspace = 1 + dimension of left nullspace.

(d) Nullspace contains $[\frac{1}{3}]$, column space contains $[\frac{3}{1}]$.

(e) Row space = column space, nullspace $\neq$ left nullspace.

5 If $\mathbf{V}$ is the subspace spanned by $(1,1,1)$ and $(2,1,0)$, find a matrix $A$ that has $\mathbf{V}$ as its row space. Find a matrix $B$ that has $\mathbf{V}$ as its nullspace. Multiply $AB$.

6 Without using elimination, find dimensions and bases for the four subspaces for

$$
A=\begin{bmatrix}0&3&3&3\\0&0&0&0\\0&1&0&1\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}1\\4\\5\end{bmatrix}.
$$

7 Suppose the 3 by 3 matrix $A$ is invertible. Write down bases for the four subspaces for $A$, and also for the 3 by 6 matrix $B=[A\ A]$. (The basis for $Z$ is empty.)

<!-- page 149 -->

8 What are the dimensions of the four subspaces for A, B, and C, if I is the 3 by 3 identity matrix and 0 is the 3 by 2 zero matrix?

$$
A=\begin{bmatrix}I&0\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}I&I\\0^{\mathrm{T}}&0^{\mathrm{T}}\end{bmatrix}\quad\text{and}\quad C=\begin{bmatrix}0\end{bmatrix}.
$$

9 Which subspaces are the same for these matrices of different sizes?

(a) $[A]$ and $\begin{bmatrix}A\\A\end{bmatrix}$

(b)$\begin{bmatrix}A\\A\end{bmatrix}$ and $\begin{bmatrix}A&A\\A&A\end{bmatrix}$.

Prove that all three of those matrices have the same rank $r$.

10 If the entries of a 3 by 3 matrix are chosen randomly between 0 and 1, what are the most likely dimensions of the four subspaces? What if the random matrix is 3 by 5?

11 (Important) $A$ is an $m$ by $n$ matrix of rank $r$. Suppose there are right sides $b$ for which $Ax=b$ has no solution.

(a) What are all inequalities ($<$ or $\leq$) that must be true between $m$, $n$, and $r$?

(b) How do you know that $A^{T}y=0$ has solutions other than $y=0$?

12 Construct a matrix with $(1,0,1)$ and $(1,2,0)$ as a basis for its row space and its column space. Why can't this be a basis for the row space and nullspace?

13 True or false (with a reason or a counterexample):

(a) If $m=n$ then the row space of $A$ equals the column space.

(b) The matrices $A$ and $-A$ share the same four subspaces.

(c) If $A$ and $B$ share the same four subspaces then $A$ is a multiple of $B$.

14 Without computing $A$, find bases for its four fundamental subspaces:

$$
A=\left[\begin{array}{l l l l}1&0&0\\6&1&0\\9&8&1\end{array}\right]\left[\begin{array}{l l l l}1&2&3&4\\0&1&2&3\\0&0&1&2\end{array}\right].
$$

15 If you exchange the first two rows of A, which of the four subspaces stay the same? If $v=(1,2,3,4)$ is in the left nullspace of A, write down a vector in the left nullspace of the new matrix after the row exchange.

16 Explain why $\boldsymbol{v}=(1,0,-1)$ cannot be a row of $A$ and also in the nullspace of $A$.

17 Describe the four subspaces of $\mathbf{R}^{3}$ associated with

$$
A=\begin{bmatrix}0&1&0\\0&0&1\\0&0&0\end{bmatrix}\quad\text{and}\quad I+A=\begin{bmatrix}1&1&0\\0&1&1\\0&0&1\end{bmatrix}.
$$

18 Can tic-tac-toe be completed (5 ones and 4 zeros in A) so that rank $(A)=2$ but neither side passed up a winning move?

<!-- page 150 -->

19 (Left nullspace) Add the extra column b and reduce A to echelon form:

$$
\begin{bmatrix}A&b\end{bmatrix}=\begin{bmatrix}1&2&3&b_{1}\\4&5&6&b_{2}\\7&8&9&b_{3}\end{bmatrix}\to\begin{bmatrix}1&2&3&b_{1}\\0&-3&-6&b_{2}-4b_{1}\\0&0&0&b_{3}-2b_{2}+b_{1}\end{bmatrix}.
$$

A combination of the rows of $A$ has produced the zero row. What combination is it? (Look at $b_{3}-2b_{2}+b_{1}$ on the right side.) Which vectors are in the nullspace of $A^{T}$ and which vectors are in the nullspace of $A$?

# 20
21

(Patience needed) Describe the row operations that reduce a matrix $A$ to its echelon form $R_{0}$.

21 Suppose $A$ is the sum of two matrices of rank one: $A=uv^{\mathrm{T}}+wz^{\mathrm{T}}$.

(a) Which vectors span the column space of $A$?

(b) Which vectors span the row space of $A$?

(c) The rank is less than 2 if _____ or if _____.

(d) Compute $A$ and its rank if $\boldsymbol{u}=\boldsymbol{z}=(1,0,0)$ and $\boldsymbol{v}=\boldsymbol{w}=(0,0,1)$.

# 22
23

Construct $A=\boldsymbol{u}\boldsymbol{v}^{\mathrm{T}}+\boldsymbol{w}\boldsymbol{z}^{\mathrm{T}}$ whose column space has basis $(1,2,4)$, $(2,2,1)$ and whose row space has basis $(1,0)$, $(1,1)$. Write $A$ as (3 by 2) times (2 by 2).

23 Without multiplying matrices, find bases for the row and column spaces of A:

$$
A=\left[\begin{array}{l l l}1&2\\4&5\\2&7\end{array}\right]\left[\begin{array}{l l l}3&0&3\\1&1&2\end{array}\right].
$$

How do you know from these shapes that $A$ cannot be invertible?

# 24
25

(Important) $A^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{d}$ is solvable when $\boldsymbol{d}$ is in which of the four subspaces? The solution $\boldsymbol{y}$ is unique when the _____ contains only the zero vector.

25 True or false (with a reason or a counterexample):

(a) $A$ and $A^{T}$ have the same number of pivots.
(b) $A$ and $A^{T}$ have the same left nullspace.
(c) If the row space equals the column space then $A^{T}=A$.
(d) If $A^{T}=-A$ then the row space of $A$ equals the column space.

26 If $a,b,c$ are given with $a\neq0$, how would you choose $d$ so that $\begin{bmatrix}a&b\\c&d\end{bmatrix}$ has rank 1? Find a basis for the row space and nullspace. Show they are perpendicular!

<!-- page 151 -->

# Challenge Problems

27 Find the ranks of the 8 by 8 checkerboard matrix $B$ and the chess matrix $C$:

$$
B=\begin{bmatrix}1&0&1&0&1&0&1&0\\0&1&0&1&0&1&0&1\\1&0&1&0&1&0&1&0\\\cdot&\cdot&\cdot&\cdot&\cdot&\cdot&\cdot&\cdot\\0&1&0&1&0&1&0&1\end{bmatrix}\quad\text{and}\quad C=\begin{bmatrix}r&n&b&q&k&b&n&r\\p&p&p&p&p&p&p&p\\&\text{four zero rows}&&&&\\p&p&p&p&p&p&p&p\\r&n&b&q&k&b&n&r\end{bmatrix}
$$

The numbers $r,n,b,q,k,p$ are all different. Find bases for the row space and left nullspace of $B$ and $C$. Find a basis for the nullspace of $C$.

If $A=uv^{T}$ is a 2 by 2 matrix of rank 1, redraw Figure 3.5 to show clearly the Four Fundamental Subspaces. If $B$ produces those same four subspaces, what is the exact relation of $B$ to $A$?

29 M is the space of 3 by 3 matrices. Multiply every matrix $X$ in M by $A$:

$$
A=\begin{bmatrix}1&0&-1\\-1&1&0\\0&-1&1\end{bmatrix}.\quad\text{Notice: }A\begin{bmatrix}1\\1\\1\end{bmatrix}=\begin{bmatrix}0\\0\\0\end{bmatrix}.
$$

(a) Which matrices $X$ lead to $AX=$ zero matrix?

(b) Which matrices have the form AX for some matrix X?

(a) finds the “nullspace” of that operation AX and (b) finds the “column space”. What are the dimensions of those two subspaces of M? Why do they add to 9?

Suppose the $m$ by $n$ matrices $A$ and $B$ have the same four subspaces. If they are both in row reduced echelon form, is it true that $F$ must equal $G$?

$$
A=\left[\begin{array}{l l}I&F\\0&0\end{array}\right]
$$

$$
B=\begin{bmatrix}I&G\\0&0\end{bmatrix}.
$$

31 Find the incidence matrix and its rank and one vector in each subspace for this complete graph—all six edges included.

![](../images/9b78235d7cca58f007883078.png)

(Review) (a) Is $\mathbf{N}(AB)$ or $\mathbf{N}(BA)$ contained in $\mathbf{N}(A)$?

(b) Is $\mathbf{C}(AB)$ or $\mathbf{C}(BA)$ contained in $\mathbf{C}(A)$?

Suppose $A$ is $m$ by $n$ and $B$ is $M$ by $n$ and $T=\begin{bmatrix}A\\B\end{bmatrix}$.

(a) What are the relations between the nullspaces of $A$ and $B$ and $T$?
(b) What are the relations between the row spaces of $A$ and $B$ and $T$?

Suppose $A$ is $m$ by $n$. What can you say about each of the four fundamental subspaces for the matrices $A$ and $W=\begin{bmatrix}A&A\end{bmatrix}$?

If $A$ and $B$ are $n$ by $n$, is it always true that $\operatorname{rank}\left[\begin{array}{c}A\\B\end{array}\right]=\operatorname{rank}\left[\begin{array}{cc}A&B\end{array}\right]$?

<!-- page 152 -->

# Thoughts on Chapter 3: The Big Picture of Elimination

This page explains elimination at the vector level and subspace level, when $A$ is reduced to $R$. You know the steps and I won't repeat them. Elimination starts with the first pivot. It moves a column at a time (left to right) and a row at a time (top to bottom) for $U$. Continuing elimination upward produces $R_{0}$ and $R$. Elimination answers two questions:

Question 1 Is this column a combination of previous columns?

If the column contains a pivot, the answer is no. Pivot columns are “independent” of previous columns. If column 4 has no pivot, it is a combination of columns 1, 2, 3.

Question 2 Is this row a combination of previous rows?

If the row contains a pivot, the answer is no. Pivot rows are independent of previous rows, and their first nonzero is 1 from $I$. Rows that are all zero in $R_{0}$ were not and are not independent. Those zero rows disappear in $R$. That matrix is $r$ by $n$.

It is amazing to me that one pass through the matrix answers both questions 1 and 2. Elimination acts on the rows but the result tells us about the columns! The identity matrix in $R$ locates the first $r$ independent columns in $A$. Then the free columns $F$ in $R$ tell us the combinations of those independent columns that produce the dependent columns in $A$. This is easy to miss without seeing the factorization $A=CR$.

$R$ tells us the special solutions to $Ax=0$. We could reach $R$ from $A$ by different row exchanges and elimination steps, but it will always be the same $R$. (This is because the special solutions are fully decided by $A$. The formula comes before Problem Set 3.2.) In the language coming soon, $R$ reveals a “basis” for three of the fundamental subspaces :

The column space of $A$—choose the $r$ columns of $A$ that produce pivots in $R$.

The row space of $A$—choose the $r$ rows of $R$ as a basis.

The nullspace of $A$—choose the $n-r$ special solutions to $Rx=0$ (and $Ax=0$).

For the left nullspace $\mathbf{N}(A^{\mathrm{T}})$, we look at the elimination step $EA=R_{0}$. The last $m-r$ rows of $R_{0}$ are zero. The last $m-r$ rows of $E$ are a basis for the left nullspace! In reducing the extended matrix $[A\ I]$ to $[R_{0}\ E]$, the matrix $E$ keeps a record of elimination that is otherwise lost.

Suppose we fix $C$ and $B$ ($m$ by $r$ and $r$ by $n$, both rank $r$). Choose any invertible $r$ by $r$ mixing matrix $M$. All the matrices $CMB$ (and only those) have the same four fundamental subspaces.

Note This is the first textbook to express the result of elimination in its matrix form $A=CR=C\begin{bmatrix}I&F\end{bmatrix}P$. Elimination reveals $C$ and $F$ and $P$ and $A=\begin{bmatrix}C&CF\end{bmatrix}P$.

$A=[\text{Independent columns in }C\quad\text{Dependent columns in }CF]$ Permute columns

<!-- page 153 -->

# Row Operations on an m by n Matrix A : Review

(i) Subtract a multiple of one row from another row

(ii) Exchange two rows

(iii) Multiply a row by any nonzero constant

The important point is: Those row operations are reversible (invertible).

(i) Add back the multiple of one row to the other row

(ii) Exchange the rows again

(iii) Divide the row by that nonzero constant

Total effect of those row operations: An $m$ by $m$ invertible matrix $E$ multiplies $A$.

The nullspace is not changed by $E:Ax=0\Rightarrow EAx=0\Rightarrow Ax=0$.

A and EA have different rows but the same row space and nullspace.

Reduced Row Echelon Form: $E$ can produce $EA=R_{0}=\begin{bmatrix}I&F\\0&0\end{bmatrix}P=\mathbf{rref}(A)$

The identity $I$ is $r$ by $r$, $F$ is $r$ by $n-r$, $P$ puts the $n$ columns in correct order.

Factorization: $A=CR=[\text{First }r\text{ independent columns}]\begin{bmatrix}I&F\end{bmatrix}P$

$A=\begin{bmatrix}C&CF\end{bmatrix}P=\begin{bmatrix}\text{Independent cols}&\text{Dependent cols}\end{bmatrix}\text{Reorder columns}$

Nullspace of $A$: Each column of $F$ leads to one of the $n-r$ "special solutions" to $Ax=0$:

Special solution
page 88, Example I

$$
\mathbf{s}_{k}=P^{\text{T}}\left[\begin{array}{l}-\text{column }k\text{ of }F(r\text{ by }n-r)\\+\text{column }k\text{ of }I(n-r\text{ by }n-r)\end{array}\right]
$$

That permutation $P^{T}$ puts the $n$ components of the solution $s_{k}$ in the right order.

Example Special solution $s_{1}$ to $Ax=0$ and $Rx=0$ with $P=I$ and rank $r=3$
