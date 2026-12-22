<!-- 来源: linear-algebra-strang.pdf | PDF 页: 154-208 | 第 4 章 正交性（印刷页 143–197） | engine: OXR API -->

<!-- page 154 -->

# 4 Orthogonality

4.1 Orthogonality of Vectors and Subspaces

4.2 Projections onto Lines and Subspaces

4.3 Least Squares Approximations

4.4 Orthogonal Matrices and Gram-Schmidt

# 4.5 The Pseudoinverse of a Matrix

Two vectors are orthogonal when their dot product is zero: $v\cdot w=v^{\mathrm{T}}w=0$. This chapter moves to orthogonal subspaces and orthogonal bases and orthogonal matrices. The vectors in two subspaces, and the vectors in a basis, and the column vectors in $Q$, all pairs will be orthogonal. Think of $a^{2}+b^{2}=c^{2}$ for a right triangle with sides $v$ and $w$.

<table><tr><td>Orthogonal vectors</td><td>$v^{\mathrm{T}}w=0$ and $\|v\|^{2}+\|w\|^{2}=\|v+w\|^{2}$.</td></tr></table>

The right side is $(\boldsymbol{v}+\boldsymbol{w})^{\mathrm{T}}(\boldsymbol{v}+\boldsymbol{w})$. This equals $\boldsymbol{v}^{\mathrm{T}}\boldsymbol{v}+\boldsymbol{w}^{\mathrm{T}}\boldsymbol{w}$ when $\boldsymbol{v}^{\mathrm{T}}\boldsymbol{w}=\boldsymbol{w}^{\mathrm{T}}\boldsymbol{v}=0$.

Subspaces entered Chapter 3 to throw light on $Ax=b$. Right away we needed the column space and the nullspace. Then the light turned onto $A^{T}$, uncovering two more subspaces. Those four fundamental subspaces reveal what a matrix really does.

A matrix multiplies a vector: A times x. At the first level this is only numbers. At the second level Ax is a combination of column vectors. The third level shows subspaces. But I don't think you have seen the whole picture until you study Figure 4.1. Those fundamental subspaces are orthogonal:

The nullspace $\mathbf{N}(A)$ contains all vectors orthogonal to the row space $\mathbf{C}(A^{\mathrm{T}})$.
The nullspace $\mathbf{N}(A^{\mathrm{T}})$ contains all vectors orthogonal to the column space $\mathbf{C}(A)$.

$A\boldsymbol{x}=\boldsymbol{0}$ makes $\boldsymbol{x}$ orthogonal to each row. $A^{T}\boldsymbol{y}=\boldsymbol{0}$ makes $\boldsymbol{y}$ orthogonal to each column.

A key idea in this chapter is projection: If $b$ is outside the column space of $A$, find the closest point $p$ that is inside. The line from $b$ to $p$ shows the error $e$. That line is perpendicular to the column space. The least squares equation $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$ produces the closest $p=A\widehat{x}$ and smallest possible error $e$. It gives the best $\widehat{x}$ when $Ax=b$ is unsolvable. That best $\widehat{x}$ makes $\|A\widehat{x}-b\|^{2}$ as small as possible: Least squares.

The equation $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$ is easy when $A^{\mathrm{T}}A=I$. Then $A$ has orthonormal columns: perpendicular unit vectors. That won't happen by accident but we can make it happen. Orthogonalizing the columns $a_{1}$ to $a_{n}$ in 4.4 produces $q_{1}$ to $q_{n}$ with $q_{i}^{\mathrm{T}}q_{j}=0$. The matrix $Q$ has $Q^{\mathrm{T}}Q=I$ and $QR=A$. This $R$ is upper triangular.

Orthogonal matrices are perfect for computations. $Q_{1}$ times $Q_{2}$ is still orthogonal. In many ways $A=QR$ is better than $A=LU$, and this chapter shows why.

<!-- page 155 -->

# 4.1 Orthogonality of Vectors and Subspaces

1 Orthogonal vectors have $v^{\mathrm{T}}w=0$. Then $||v||^{2}+||w||^{2}=||v+w||^{2}$ as in $a^{2}+b^{2}=c^{2}$.
2 Subspaces V and W are orthogonal when $v^{\mathrm{T}}w=0$ for every $v$ in V and every $w$ in W.
3 The row space of A is orthogonal to the nullspace. The column space is orthogonal to $\mathbf{N}(A^{\mathrm{T}})$.
4 The dimensions add to $r+(n-r)=n$ and $r+(m-r)=m$: Orthogonal complements.
5 If $n$ vectors in $\mathbf{R}^{n}$ are independent, they span $\mathbf{R}^{n}$. If $n$ vectors span $\mathbf{R}^{n}$, they are independent.

Chapter 1 connected dot products $v^{\mathrm{T}}w$ to the angle between $v$ and $w$. For $90^{\circ}$ angles we have $v^{\mathrm{T}}w=0$. The vectors $v$, $w$ and $v+w$ produce a right triangle. The side lengths $a$, $b$, $c$ or $||v||$, $||w||$, $||v+w||$ satisfy the famous rule $a^{2}+b^{2}=c^{2}$ of Pythagoras :

$$
\textbf{Orthogonal vectors}\quad\boldsymbol{v}^{\mathrm{T}}\boldsymbol{w}=0\text{ and }||\boldsymbol{v}||^{2}+||\boldsymbol{w}||^{2}=||\boldsymbol{v}+\boldsymbol{w}||^{2}
$$

The right side is $(\boldsymbol{v}+\boldsymbol{w})^{\mathrm{T}}(\boldsymbol{v}+\boldsymbol{w})=\boldsymbol{v}^{\mathrm{T}}\boldsymbol{v}+\boldsymbol{w}^{\mathrm{T}}\boldsymbol{w}+\boldsymbol{v}^{\mathrm{T}}\boldsymbol{w}+\boldsymbol{w}^{\mathrm{T}}\boldsymbol{v}=\boldsymbol{v}^{\mathrm{T}}\boldsymbol{v}+\boldsymbol{w}^{\mathrm{T}}\boldsymbol{w}+\boldsymbol{0}+\boldsymbol{0}$. These vectors can be in a plane or in $n$-dimensional space $\mathbf{R}^{n}$. We still see a right triangle, and orthogonal means perpendicular.

A line (1-dimensional subspace) is perpendicular to a plane (2-dimensional subspace) when every vector on the line is perpendicular to every vector in the plane. Now we are in 3 or more dimensions. The test for perpendicular subspaces is passed by the row space and nullspace of any matrix $A$:

The nullspace of $A$ is orthogonal to the row space of $A$. Look at $Ax=0$.

$$
A\boldsymbol{x}=\begin{bmatrix}\boldsymbol{\operatorname{row 1 of A}}\\\vdots\\\boldsymbol{\operatorname{row m of A}}\end{bmatrix}\begin{bmatrix}x\\\end{bmatrix}=\begin{bmatrix}0\\\vdots\\0\end{bmatrix}\begin{array}{l}\longleftarrow\\\longleftarrow\\\longleftarrow\end{array}(\boldsymbol{\operatorname{row 1}}\cdot\boldsymbol{x}\text{ is zero})\tag{1}
$$

This says : Every row has a zero dot product with $x$. Then every combination of the rows is perpendicular to $x$. The whole row space $\mathbf{C}(A^{\mathrm{T}})$ is orthogonal to the whole nullspace.

Remember our convention—to stay with column vectors. The rows of $A$ become the columns of $A^{\mathrm{T}}$. The vectors in the row space become combinations $A^{\mathrm{T}}\boldsymbol{y}$ of those columns. Then here is the official short proof of perpendicular subspaces :

$x$ in nullspace orthogonal to $A^{T}y$ in row space $x^{T}(A^{T}y)=(Ax)^{T}y=0^{T}y=0.$ (2)

We like the first proof in (1). You can see each row of $A$ multiplying $x$ to give zero. Then all linear combinations of the rows multiply $x$ to give zero.

<!-- page 156 -->

Important There is another pair of fundamental subspaces: The column space $\mathbf{C}(A)$ and $\mathbf{N}(A^{\mathrm{T}})=\text{nullspace of }A^{\mathrm{T}}$. Those are perpendicular inside $m$-dimensional space $\mathbf{R}^{m}$.
We could just apply the original proof to $A^{\mathrm{T}}$ instead of $A$. The row space of $A^{\mathrm{T}}$ is the column space of $A$. Then row space perpendicular to nullspace (applied to $A^{\mathrm{T}}$) becomes column space $\mathbf{C}(A)$ perpendicular to $\mathbf{N}(A^{\mathrm{T}})$.

Example 1 The two rows of $A$ are perpendicular to $x$ in the nullspace of $A$:

row space

nullspace

$A\boldsymbol{x}=\left[\begin{array}{rrr}1&-2&1\\1&0&-1\end{array}\right]\left[\begin{array}{c}1\\1\\1\end{array}\right]=\left[\begin{array}{c}0\\0\end{array}\right]$

Dot product $1-2+1=0$

Dot product $1+0-1=0$

And the three columns of $A$ (rows of $A^{T}$) are perpendicular to $y=0$ in $\mathbf{N}(A^{T})$:

column space left nullspace $A^{\mathrm{T}}\boldsymbol{y}=\left[\begin{array}{cc}1&1\\-2&0\\1&-1\end{array}\right]\left[\begin{array}{c}0\\0\end{array}\right]=\left[\begin{array}{c}0\\0\\0\end{array}\right]$

That was an extreme case with $\mathbf{C}(A)=$ all of $\mathbf{R}^{2}$ and nullspace of $A^{T}=$ zero vector. The row space - nullspace part had dimensions $2+1=3$. Those subspaces accounted for all vectors in $\mathbf{R}^{3}=\mathbf{R}^{n}$. The column space - left nullspace part had dimensions $2+0=2$. Those subspaces accounted for all vectors in $\mathbf{R}^{2}=\mathbf{R}^{m}$.

There is a very important restriction on the dimensions of any two orthogonal subspaces :

If $\boldsymbol{V}$ and $\boldsymbol{W}$ are orthogonal subspaces in $\mathbf{R}^{n}$ then $\dim\boldsymbol{V}+\dim\boldsymbol{W}\leq n$.

That seems so clear and natural. But look what it tells us about a wall of your room and the floor of your room. Those are 2-dimensional subspaces in $\mathbf{R}^{3}$. They can't be orthogonal subspaces! $2+2$ is more than 3. Some vector must lie in both the wall and the floor. Yes, the line where wall meets floor is in both subspaces.

Two orthogonal subspaces that account for the whole space have a special name: orthogonal complements. The orthogonal complement $V^{\perp}$ of $V$ contains all vectors orthogonal to $V$. So the two pairs of subspaces in the big picture of linear algebra are actually orthogonal complements:

Orthogonal

Row space and nullspace $r+(n-r)=n$

complements

Column space and left nullspace $r+(m-r)=m$

Any vector $x$ in $\mathbf{R}^{n}$ is the sum $x=x_{\mathrm{row}}+x_{\mathrm{null}}$ of its row space component and its nullspace component. Any vector $y$ in $\mathbf{R}^{m}$ is the sum $y=y_{\mathrm{col}}+y_{\mathrm{null}}$ of its column space component and its component in $\mathbf{N}(A^{\mathrm{T}})$.

<!-- page 157 -->

<table><tr><td>Fundamental Theorem of Linear Algebra, Part 2N(A) is the orthogonal complement of the row space C(A^T) (in R^n).N(A^T) is the orthogonal complement of the column space C(A) (in R^m).</td></tr></table>

Fundamental Theorem of Linear Algebra, Part 2
$N(A)$ is the orthogonal complement of the row space $C(A^{T})$ (in $R^{n}$).
$N(A^{T})$ is the orthogonal complement of the column space $C(A)$ (in $R^{m}$).

Part 1 gave the dimensions of the subspaces. Part 2 gives the $90^{\circ}$ angles between them. Every $x$ can be split into a row space component $x_{r}$ and a nullspace component $x_{n}$. When $A$ multiplies $x=x_{r}+x_{n}$, Figure 4.1 shows $Ax_{n}=0$ and $Ax_{r}=Ax$.

![](../images/0cc634c4aee1c18511f3ae2f.png)

*Figure 4.1: $Ax_{r}=b$ is in the column space and $Ax_{n}=0$. The complete solution to $Ax=b$ is $x=\text{one }x_{r}+\text{any }x_{n}$. Then $\|x\|^{2}=\|x_{r}\|^{2}+\|x_{n}\|^{2}$ and the minimum norm solution to $Ax=b$ is $x=x_{r}$ in the row space plus $x_{n}=0$ from $N(A)$.*

Every vector $A\boldsymbol{x}$ is in the column space ! Multiplying by $A$ cannot do anything else. More than that: Every vector $\boldsymbol{b}$ in the column space comes from exactly one vector $\boldsymbol{x}_{r}$ in the row space. Proof: If $A\boldsymbol{x}_{r}=A\boldsymbol{x}_{r}'$, the difference $\boldsymbol{x}_{r}-\boldsymbol{x}_{r}'$ is in the nullspace. It is also in the row space, where $\boldsymbol{x}_{r}$ and $\boldsymbol{x}_{r}'$ came from. This difference must be the zero vector, because the nullspace and row space are perpendicular. Therefore $\boldsymbol{x}_{r}=\boldsymbol{x}_{r}'$.

There is an $r$ by $r$ invertible matrix hiding inside $A$, if we throw away the two nullspaces. $A$ is invertible from row space to column space. The pseudoinverse $A^{+}$ in Section 4.5 will invert that part of $A$: column space back to row space.

Example 2 Every matrix of rank $r$ has an $r$ by $r$ invertible submatrix. $A$ has rank 2 :

$A=\begin{bmatrix}1&2&3&4&5\\1&2&4&5&6\\1&2&4&5&6\end{bmatrix}$ contains $\begin{bmatrix}1&3\\1&4\end{bmatrix}$ in the pivot rows and pivot columns.

Proof for any $A$: Its submatrix $C$ has $r$ independent columns (Chapter 1). Then $C$ and $C^{T}$ have rank $r$. So $C^{T}$ has $r$ independent columns—in other words $C$ has $r$ independent rows. This locates an $r$ by $r$ invertible submatrix of $A$.

<!-- page 158 -->

Let me repeat : The only vector in two orthogonal subspaces is the zero vector.

# Combining Bases from Subspaces

A basis contains linearly independent vectors that span the space. Normally we have to check both properties of a basis. When the count is right, one property implies the other: Every vector is a combination of the basis vectors in exactly one way.

Any $n$ independent vectors in $\mathbf{R}^{n}$ must span $\mathbf{R}^{n}$. So they are a basis. Any $n$ vectors that span $\mathbf{R}^{n}$ must be independent. So they are a basis.

This is true in any vector space, but we care most about $\mathbf{R}^{n}$. When the vectors go into the columns of an $n$ by $n$ square matrix $A$, here are the same two facts:

If the $n$ columns of $A$ are independent, they span $\mathbf{R}^{n}$. So $Ax=b$ is solvable. If the $n$ columns span $\mathbf{R}^{n}$, they are independent. So $Ax=b$ has only one solution. If $AB=I$ for square matrices $A$ and $B$, then also $BA=I$.

Uniqueness implies existence and existence implies uniqueness. Then $A$ is invertible. If there are no free variables, the solution $x$ is unique. There must be $n$ pivot columns. Then back substitution solves $Ax=b$ (the solution exists).

Starting in the opposite direction, suppose that $Ax=b$ can be solved for every $b$ (existence of solutions). Then elimination produced no zero rows. There are $n$ pivots and no free variables. The nullspace contains only $x=0$ (uniqueness of solutions).

With bases for the row space and the nullspace, we have $r+(n-r)=n$ vectors. This is the right number. Those $n$ vectors are independent.$^{1}$ Therefore they span $\mathbf{R}^{n}$.

Each $x$ is the sum $x_{r}+x_{n}$ of a row space vector $x_{r}$ and a nullspace vector $x_{n}$. The splitting $x_{r}+x_{n}$ in Figure 4.1 shows the key point of orthogonal complements—the dimensions add to $n$ and all vectors are fully accounted for.

Example 3 For $A=\begin{bmatrix}1&2\\3&6\end{bmatrix}$ split $x=\begin{bmatrix}4\\3\end{bmatrix}$ into $x_{r}+x_{n}=\begin{bmatrix}2\\4\end{bmatrix}+\begin{bmatrix}2\\-1\end{bmatrix}$.

The vector $(2,4)$ is in the row space. The orthogonal vector $(2,-1)$ is in the nullspace. The next section will compute this splitting by a projection matrix $P$.

# Example 4 Suppose S is a six-dimensional subspace of nine-dimensional space $R^{9}$.

(a) What are the possible dimensions of subspaces orthogonal to $\mathbf{S}$ ? $\mathbf{0},\mathbf{1},\mathbf{2},\mathbf{3}$
(b) What are the possible dimensions of the orthogonal complement $\mathbf{S}^{\perp}$ of $\mathbf{S}$ ? $\mathbf{3}$
(c) What is the smallest possible size of a matrix $A$ that has row space $\mathbf{S}$ ? $\mathbf{6}$ by $\mathbf{9}$
(d) What is the smallest possible size of a matrix $B$ that has nullspace $\mathbf{S}^{\perp}$ ? $\mathbf{6}$ by $\mathbf{9}$

[^14]: $^{1}$ If a combination of all $n$ vectors gives $\boldsymbol{x}_{r}+\boldsymbol{x}_{n}=\boldsymbol{0}$, then $\boldsymbol{x}_{r}=-\boldsymbol{x}_{n}$ is in both subspaces. So $\boldsymbol{x}_{r}=\boldsymbol{x}_{n}=\boldsymbol{0}$. All coefficients of the row space basis and of the nullspace basis must be zero. This proves independence of the $n$ vectors together.

<!-- page 159 -->

# Problem Set 4.1

1 Construct any 2 by 3 matrix of rank one. Copy Figure 4.1 and put one vector in each subspace (and put two in the nullspace). Which vectors are orthogonal?
2 Redraw Figure 4.1 for a 3 by 2 matrix of rank $r=2$. Which subspace is $Z$ (zero vector only)? The nullspace part of any vector $x$ in $\mathbf{R}^{2}$ is $x_{n}=\underline{\hspace{2.5em}}$.
3 Construct a matrix with the required property or say why that is impossible:

(a) Column space contains $\begin{bmatrix}1\\2\\-3\end{bmatrix}$ and $\begin{bmatrix}2\\-3\\5\end{bmatrix}$, nullspace contains $\begin{bmatrix}1\\1\\1\end{bmatrix}$

(b) Row space contains $\begin{bmatrix}1\\2\\-3\end{bmatrix}$ and $\begin{bmatrix}2\\-3\\5\end{bmatrix}$, nullspace contains $\begin{bmatrix}1\\1\\1\end{bmatrix}$

(c) $A\boldsymbol{x}=\begin{bmatrix}1\\1\\1\end{bmatrix}$ has a solution and $A^{T}\begin{bmatrix}1\\0\\0\end{bmatrix}=\begin{bmatrix}0\\0\\0\end{bmatrix}$

(d) Every row is orthogonal to every column ($A$ is not the zero matrix)

(e) Columns add up to a column of zeros, rows add to a row of 1's.

If $AB=0$ then the columns of $B$ are in the _____ of $A$. The rows of $A$ are in the _____ of $B$. With $AB=0$, why can't $A$ and $B$ be 3 by 3 matrices of rank 2?

5 (a) If $A\boldsymbol{x}=\boldsymbol{b}$ has a solution and $A^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{0}$, is $(\boldsymbol{y}^{\mathrm{T}}\boldsymbol{x}=0)$ or $(\boldsymbol{y}^{\mathrm{T}}\boldsymbol{b}=0)$?
(b) If $A^{\mathrm{T}}\boldsymbol{y}=(1,1,1)$ has a solution and $A\boldsymbol{x}=\boldsymbol{0}$, then ___.

6 Any system of equations $Ax=b$ with no solution can be combined into 0 = 1.

$$
x+2y+2z=5
$$

$$
2x+2y+3z=5
$$

$$
3x+4y+5z=9
$$

Find numbers $y_{1},y_{2},y_{3}$ to multiply the equations so they add to 0 = 1. You have found a vector $\boldsymbol{y}$ in which subspace? Its dot product $\boldsymbol{y}^{\mathrm{T}}\boldsymbol{b}$ is 1, so no solution $\boldsymbol{x}$.

7 Every system $Ax=b$ with no solution is like the one in Problem 6. There are numbers $y_{1},\ldots,y_{m}$ that multiply the m equations so they add up to 0 = 1. This is called Fredholm's Alternative: If b is not in C(A), then part of b is in N(A^T).

Exactly one problem has a solution: $Ax=b$ OR $A^{T}y=0$ with $y^{T}b=1$. Multiply the equations $x_{1}-x_{2}=1$ and $x_{2}-x_{3}=1$ and $x_{1}-x_{3}=1$ by numbers $y_{1},y_{2},y_{3}$ chosen so the equations add up to 0 = 1. The equations are unsolvable.

8 In Figure 4.1, how do we know that $Ax_{r}$ is equal to $Ax$? How do we know that this vector $Ax$ is in the column space? If $A=[\frac{1}{1}\frac{1}{1}]$ and $x=[\frac{1}{0}]$ what is $x_{r}$?

<!-- page 160 -->

9 If $A^{T}Ax=0$ then $Ax=0$. Reason: $Ax$ is in the nullspace of $A^{T}$ and also in the _____ of $A$ and those spaces are _____. Conclusion: $Ax=0$ and therefore $A^{T}A$ has the same nullspace as $A$. This key fact will be repeated when we need it.

10 Suppose $A$ is a symmetric matrix ($A^{T}=A$).

(a) Why is its column space perpendicular to its nullspace?

(b) If $Ax=0$ and $Az=5z$, which subspaces contain these “eigenvectors” $x$ and $z$? Symmetric matrices have perpendicular eigenvectors $x^{\mathrm{T}}z=0$.

11 Draw Figure 4.1 to show each subspace correctly for $A=\begin{bmatrix}1&2\\3&6\end{bmatrix}$ and $B=\begin{bmatrix}1&0\\3&0\end{bmatrix}$.

12 Find $x_{r}$ and $x_{n}$ and draw Figure 4.1 properly if $A=\begin{bmatrix}1&-1\\0&0\end{bmatrix}$ and $x=\begin{bmatrix}2\\0\end{bmatrix}$.

# Questions 13–23 are about orthogonal subspaces.

13 Put bases for the subspaces V and W into the columns of matrices V and W. Explain why the test for orthogonal subspaces can be written $V^{\mathrm{T}}W=\text{zero matrix}$. This matches $v^{\mathrm{T}}w=0$ for orthogonal vectors.

14 The floor V and the wall W are not orthogonal subspaces, because they share a nonzero vector (along the line where they meet). No planes V and W in R³ can be orthogonal! Find a vector in the column spaces of both matrices:

$$
A=\begin{bmatrix}1&2\\1&3\\1&2\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}5&4\\6&3\\5&1\end{bmatrix}
$$

This will be a vector $A\boldsymbol{x}$ and also $B\widehat{\boldsymbol{x}}$. Think 3 by 4 with the matrix $[A\ B]$.

15 Extend Problem 14 to a $p$-dimensional subspace $\mathbf{V}$ and a $q$-dimensional subspace $\mathbf{W}$ of $\mathbf{R}^{n}$. What inequality on $p+q$ guarantees that $\mathbf{V}$ intersects $\mathbf{W}$ in a nonzero vector? These subspaces cannot be orthogonal.

16 Prove that every $y$ in $\mathbf{N}(A^{\mathrm{T}})$ is perpendicular to every $Ax$ in the column space, using the matrix shorthand of equation (2). Start from $A^{\mathrm{T}}y=0$.

17 If $\mathbf{S}$ is the subspace of $\mathbf{R}^{3}$ containing only the zero vector, what is $\mathbf{S}^{\perp}$? If $\mathbf{S}$ is spanned by $(1,1,1)$, what is $\mathbf{S}^{\perp}$? If $\mathbf{S}$ is spanned by $(1,1,1)$ and $(1,1,-1)$, what is a basis for $\mathbf{S}^{\perp}$?

18 Suppose $\mathbf{S}$ only contains two vectors $(1,5,1)$ and $(2,2,2)$ (not a subspace). Then $\mathbf{S}^{\perp}$ is the nullspace of the matrix $A=____$. $\mathbf{S}^{\perp}$ is a subspace even if $\mathbf{S}$ is not.

19 Suppose $\mathbf{L}$ is a one-dimensional subspace (a line) in $\mathbf{R}^{3}$. Its orthogonal complement $\mathbf{L}^{\perp}$ is the _____ perpendicular to $\mathbf{L}$. Then $(\mathbf{L}^{\perp})^{\perp}$ is a _____ perpendicular to $\mathbf{L}^{\perp}$. In fact $(\mathbf{L}^{\perp})^{\perp}$ is the same as _____.

<!-- page 161 -->

20 Suppose V is the whole space $R^{4}$. Then $V^{\perp}$ contains only the vector $\underline{\hspace{2cm}}$. Then $(V^{\perp})^{\perp}$ is $\underline{\hspace{2cm}}$. So $(V^{\perp})^{\perp}$ is the same as $\underline{\hspace{2cm}}$.
21 Suppose S is spanned by the vectors $(1,2,2,3)$ and $(1,3,3,2)$. Find two vectors that span $S^{\perp}$. This is the same as solving Ax = 0 for which A?
22 If P is the plane of vectors in $R^{4}$ satisfying $x_{1}+x_{2}+x_{3}+x_{4}=0$, write a basis for $P^{\perp}$. Construct a matrix that has P as its nullspace.
23 If a subspace S is contained in a subspace V, explain why $S^{\perp}$ contains $V^{\perp}$.
Questions 24-28 are about perpendicular columns and rows.
24 Suppose an n by n matrix is invertible: $AA^{-1}=I$. Then the first column of $A^{-1}$ is orthogonal to the space spanned by which rows of A?
25 Find $A^{T}A$ if the columns of A are unit vectors, perpendicular to each other.
26 Construct a 3 by 3 matrix A with no zero entries whose columns are mutually perpendicular. Compute $A^{T}A$. Why is it a diagonal matrix?
27 The lines $3x+y=b_{1}$ and $6x+2y=b_{2}$ are $\underline{\hspace{2cm}}$. They are the same line if $\underline{\hspace{2cm}}$. In that case $(b_{1},b_{2})$ is perpendicular to the vector $\underline{\hspace{2cm}}$. The nullspace of the matrix is the line $3x+y=\underline{\hspace{2cm}}$. One particular vector in that nullspace is $\underline{\hspace{2cm}}$.
28 Why is each of these statements false?
(a) $(1,1,1)$ is perpendicular to $(1,1,-2)$ so the planes $x+y+z=0$ and $x+y-2z=0$ are orthogonal subspaces.
(b) The subspace spanned by $(1,1,0,0,0)$ and $(0,0,0,1,1)$ is the orthogonal complement of the subspace spanned by $(1,-1,0,0,0)$ and $(2,-2,3,4,-4)$.
(c) Two subspaces that meet only in the zero vector are orthogonal.

29 Find a matrix A with $v=(1,2,3)$ in the row space and column space. Find B with v in the nullspace and column space. Which pairs of subspaces can't share v?
30 Suppose A is 3 by 4 and B is 4 by 5 and AB = 0. So $\mathbf{N}(A)$ contains $\mathbf{C}(B)$. Prove from the dimensions of $\mathbf{N}(A)$ and $\mathbf{C}(B)$ that $\text{rank}(A)+\text{rank}(B)\leq4$.
31 Suppose the command $\mathbf{N}=\text{null}(A)$ will produce a basis for the nullspace of A. Then the command $\mathbf{B}=\text{null}(N^{T})$ will produce a basis for the _____ of A.
32 What are the conditions for nonzero vectors $r,n,c,l$ in $R^{2}$ to be bases for the four fundamental subspaces $\mathbf{C}(A^{T}),\mathbf{N}(A),\mathbf{C}(A),\mathbf{N}(A^{T})$ of a 2 by 2 matrix?
33 When can the 8 vectors $r_{1},r_{2},n_{1},n_{2},c_{1},c_{2},l_{1},l_{2}$ in $R^{4}$ be bases for the four fundamental subspaces of a 4 by 4 matrix? What is one possible matrix A?

<!-- page 162 -->

# 4.2 Projections onto Lines and Subspaces

1 The projection of $b$ onto the line through $a$ is the closest point to $b$: $p=a(a^{T}b/a^{T}a)$.
2 The error $e=b-p$ is perpendicular to $a$: Right triangle $bpe$ has $||p||^{2}+||e||^{2}=||b||^{2}$.
3 The projection of $b$ onto a subspace $S$ is the closest vector $p$ in $S$; $b-p$ is orthogonal to $S$.
4 $A^{T}A$ is invertible (and symmetric) when $A$ has independent columns: $N(A^{T}A)=N(A)$.
5 Then the projection of $b$ onto the column space of $C(A)$ is the vector $p=A(A^{T}A)^{-1}A^{T}b$.
6 The projection matrix onto $C(A)$ is $\boxed{P=A(A^{T}A)^{-1}A^{T}}$. It has $p=Pb$ and $P^{2}=P=P^{T}$.

Projections on a subspace $S$ are easy to visualize: Each vector $b$ goes to the closest point $p$ in $S$. Then the error vector $e=b-p$ is perpendicular to the subspace. If $A$ has independent columns, the projection of $b$ onto $C(A)$ is $p=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}b$. That projection matrix $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ is symmetric. Its special property is $P^{2}=P$—a second projection changes nothing, because $p$ projects to $p$.

For specially nice subspaces you can see their projection matrices $P$:

1 What are the projections of $b=(2,3,4)$ onto the $z$ axis and the $xy$ plane?

2 What matrices $P_{1}$ and $P_{2}$ produce those projections onto a line and a plane?

When $b$ is projected onto a line, its projection $p$ is the part of $b$ along that line. If $b$ is projected onto a plane, $p$ is the part in that plane. The projection $p$ is $Pb$.

The projection onto the $z$ axis we call $\boldsymbol{p}_{1}$. The projection $p_{2}$ drops straight down to the $xy$ plane. Start with $\boldsymbol{b}=(2,3,4)$. The projection across gives $\boldsymbol{p}_{1}=(0,0,4)$. The projection down gives $\boldsymbol{p}_{2}=(2,3,0)$. Those are the parts of $\boldsymbol{b}$ along the $z$ axis and in the $xy$ plane (Figure 4.2).

The projection matrices $P_{1}$ and $P_{2}$ are 3 by 3. They multiply $b$ with 3 components to produce $p$ with 3 components. Projection onto a line comes from a rank one matrix. Projection onto a plane comes from a rank two matrix:

$$
P_{1}=\left[\begin{array}{l l l}0&0&0\\0&0&0\\0&0&1\end{array}\right]
$$

$P_{1}$ picks out the $z$ component of every vector. $P_{2}$ picks out the $x$ and $y$ components. To find the projections $p_{1}$ and $p_{2}$ of $b$, multiply $b$ by $P_{1}$ and $P_{2}$ (small $p$ for the vector, capital $P$ for the matrix that produces it):

$$
\boldsymbol{p}_{1}=P_{1}\boldsymbol{b}=\begin{bmatrix}0&0&0\\0&0&0\\0&0&1\end{bmatrix}\begin{bmatrix}x\\y\\z\end{bmatrix}=\begin{bmatrix}\boldsymbol{0}\\\boldsymbol{0}\\\boldsymbol{z}\end{bmatrix}\quad\boldsymbol{p}_{2}=P_{2}\boldsymbol{b}=\begin{bmatrix}1&0&0\\0&1&0\\0&0&0\end{bmatrix}\begin{bmatrix}x\\y\\z\end{bmatrix}=\begin{bmatrix}\boldsymbol{x}\\\boldsymbol{y}\\\boldsymbol{0}\end{bmatrix}.
$$

<!-- page 163 -->

In this case the projections $p_{1}$ and $p_{2}$ are perpendicular. The $xy$ plane and the $z$ axis are orthogonal subspaces, like the floor of a room and the line straight upward.

![](../images/b510b476cf2a9033a6929ce5.png)

*Figure 4.2: Projections $p_{1}=P_{1}b$ and $p_{2}=P_{2}b$ with $P_{1}+P_{2}=I$ and $P_{1}P_{2}=0$.*

More than just orthogonal, the line and plane are orthogonal complements. Their dimensions add to $1+2=3$. Every vector $b$ in the whole space is the sum of its parts in the two subspaces. The projections $(0,0,z)$ and $(x,y,0)$ are exactly those two parts of $b$:

The vectors give $p_{1}+p_{2}=b$. The matrices give $P_{1}+P_{2}=I$ and $P_{1}P_{2}=0.$ (1)

This is perfect. Our goal is reached—for this example. We have the same goal for any line and any plane and any $n$-dimensional subspace in $m$ dimensions. The object is to find the part $p$ in each subspace, and the projection matrix $P$ that produces that part $p=Pb$. Every subspace of $\mathbf{R}^{m}$ has its own $m$ by $m$ projection matrix $P$.

The best description of a subspace is a basis. We put the basis vectors into the columns of $A$. Now we are projecting onto the column space of $A$! Certainly the $z$ axis is the column space of the 3 by 1 matrix $A_{1}$. The $xy$ plane is the column space of $A_{2}$. That plane is also the column space of $A_{3}$ (a subspace has many bases). So $p_{2}=p_{3}$ and $P_{2}=P_{3}$.

$$
A_{1}=\begin{bmatrix}0\\0\\1\end{bmatrix}\quad\text{and}\quad A_{2}=\begin{bmatrix}1&0\\0&1\\0&0\end{bmatrix}\quad\text{and}\quad A_{3}=\begin{bmatrix}1&2\\2&3\\0&0\end{bmatrix}.
$$

Our problem is to project any b onto the column space of any m by n matrix. Start with a line (dimension n = 1). The matrix A will have only one column. Call it a.

# Projection Onto a Line

A line goes through the origin in the direction of $a=(a_{1},\ldots,a_{m})$. Along that line, we want the point $p$ closest to $b=(b_{1},\ldots,b_{m})$. The key to projection is orthogonality: The line from $b$ to $p$ is perpendicular to the vector $a$. This is the dotted line marked $e=b-p$ for the error on the left side of Figure 4.3. We now compute $p$ by algebra.

<!-- page 164 -->

The projection $p$ will be some multiple of $a$. Call it $p=\widehat{x}a$ = “$x$ hat” times $a$. Computing this number $\widehat{x}$ will give the vector $p$. Then from the formula for $p$, we will read off the projection matrix $P$. These three steps will lead to all projection matrices: First find $\widehat{x}$, then find the vector $p$, then find the matrix $P$.

The dashed line $b-p$ is the “error” $e=b-\widehat{x}a$. It is perpendicular to $a$—this will determine $\widehat{x}$. Use the fact that $b-\widehat{x}a$ is perpendicular to $a$: their dot product is zero.

$$
\begin{array}{l}\text{Projecting }b\text{ onto }a\text{ with error }e=b-\widehat{x}a\\a\cdot(b-\widehat{x}a)=0\quad\text{or}\quad a\cdot b-\widehat{x}a\cdot a=0\end{array}\qquad\widehat{x}=\frac{a\cdot b}{a\cdot a}=\frac{a^{\mathrm{T}}b}{a^{\mathrm{T}}a}.\tag{2}
$$

The multiplication $a^{\mathrm{T}}b$ is the same as $a\cdot b$. Using the transpose is better, because it applies also to matrices. Our formula $\widehat{\boldsymbol{x}}=a^{\mathrm{T}}b/a^{\mathrm{T}}a$ gives the projection $\boldsymbol{p}=\widehat{\boldsymbol{x}}a$.

![](../images/ff91bfb8345be6ee27934806.png)

![](../images/77f65a7bfd74c57c41f50106.png)

*Figure 4.3: The projection $\boldsymbol{p}$ of a vector $\boldsymbol{b}$ onto a line and onto $\boldsymbol{S}$ = column space of $A$.*

The projection of $b$ onto the line through $a$ is the vector $p=\widehat{x}a=\frac{a^{T}b}{a^{T}a}a$.
Special case 1: If $b=a$ then $\widehat{x}=1$. The projection of $a$ onto $a$ is itself. $Pa=a$.
Special case 2: If $b$ is perpendicular to $a$ then $a^{T}b=0$. The projection is $p=0$.

Example 1 Project $b=\begin{bmatrix}1\\1\\1\end{bmatrix}$ onto $a=\begin{bmatrix}1\\2\\2\end{bmatrix}$ to find $p=\widehat{x}a$ in Figure 4.3.

Solution The number $\widehat{\boldsymbol{x}}$ is the ratio of $\boldsymbol{a}^{\mathrm{T}}\boldsymbol{b}=5$ to $\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}=9$. So the projection is $\boldsymbol{p}=\frac{5}{9}\boldsymbol{a}$.
The error vector between $b$ and $p$ is $e=b-p$. Those vectors $p$ and $e$ will add to $b=(1,1,1)$:

$$
p=\frac{5}{9}a=\left(\frac{5}{9},\frac{10}{9},\frac{10}{9}\right)\quad\text{and}\quad e=b-p=\left(\frac{4}{9},-\frac{1}{9},-\frac{1}{9}\right).
$$

The error $e$ should be perpendicular to $a=(1,2,2)$ and it is: $e^{\mathrm{T}}a=\frac{4}{9}-\frac{2}{9}-\frac{2}{9}=0$.

<!-- page 165 -->

Look at the right triangle of $b$, $p$, and $e$. The vector $b$ is split into two parts—its component along the line is $p$, its perpendicular part is $e$. Those two sides $p$ and $e$ have length $\|p\|=\|b\|\cos\theta$ and $\|e\|=\|b\|\sin\theta$. Trigonometry matches the dot product:

$$
p=\frac{a^{\mathrm{T}}b}{a^{\mathrm{T}}a}a\quad\text{has length}\quad\|p\|=\frac{\|a\|\|b\|\cos\theta}{\|a\|^{2}}\|a\|=\boxed{\|b\|\cos\theta}.\tag{3}
$$

The dot product is a lot simpler than getting involved with $\cos\theta$ and the length of $b$. The example has square roots in $\cos\theta=5/3\sqrt{3}$ and $\|b\|=\sqrt{3}$. There are no square roots in the projection $p=5a/9$. The good way to 5/9 is $a^{\mathrm{T}}b/a^{\mathrm{T}}a$.

Now comes the projection matrix. In the formula for $p$, what matrix is multiplying $b$ ? You can see the matrix better if the number $\widehat{x}$ is on the right side of $a$:

$P$ is a column times a row! The column is $a$, the row is $a^{\mathrm{T}}$. Then divide by the number $a^{\mathrm{T}}a$. The projection matrix $P$ is $m$ by $m$, but its rank is one. We are projecting onto a one-dimensional subspace, the line through $a$. That line is the column space of $P$.

Example 2 Find the projection matrix $P=\frac{aa^{T}}{a^{T}a}$ onto the line through $a=\begin{bmatrix}1\\2\\2\end{bmatrix}$.

Solution Multiply column $a$ times row $a^{\mathrm{T}}$ and divide by $a^{\mathrm{T}}a=9$:

Projection matrix $P=\frac{aa^{T}}{a^{T}a}=\frac{1}{9}\begin{bmatrix}1\\2\\2\end{bmatrix}\begin{bmatrix}1&2&2\end{bmatrix}=\frac{1}{9}\begin{bmatrix}1&2&2\\2&4&4\\2&4&4\end{bmatrix}.$

This matrix projects any vector $b$ onto $a$. Check $p=Pb$ for $b=(1,1,1)$ in Example 1:

$$
\boldsymbol{p}=P\boldsymbol{b}=\frac{1}{9}\begin{bmatrix}1&2&2\\2&4&4\\2&4&4\end{bmatrix}\begin{bmatrix}1\\1\\1\end{bmatrix}=\frac{1}{9}\begin{bmatrix}5\\\mathbf{10}\\\mathbf{10}\end{bmatrix}\quad\text{with error }\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}=\begin{bmatrix}1\\1\\1\end{bmatrix}-\frac{1}{9}\begin{bmatrix}5\\10\\10\end{bmatrix}=\frac{1}{9}\begin{bmatrix}4\\-\mathbf{1}\\-\mathbf{1}\end{bmatrix}.
$$

If the vector $a$ is doubled, the matrix $P$ stays the same ! It still projects onto the same line. If the matrix is squared, $P^{2}$ equals $P$. Projecting a second time doesn't change anything, so $P^{2}=P$. The diagonal entries of $P$ add up to $\frac{1}{9}(1+4+4)=1$. And $e^{T}p=0$.

The matrix $I-P$ should be a projection too. It produces the other side $e$ of the triangle.

When $P$ projects onto one subspace, $I-P$ projects onto the perpendicular subspace. Then $I-P$ projects onto the plane perpendicular to $a$—the orthogonal complement.

Now we move beyond projection onto a line. Projecting onto an $n$-dimensional subspace of $\mathbf{R}^{m}$ takes more effort. The crucial formulas will be collected in equations (5)–(6)–(7). Basically you need to remember those three equations.

<!-- page 166 -->

# Projection Onto a Subspace

Start with $n$ vectors $a_{1},\ldots,a_{n}$ in $\mathbf{R}^{m}$. Assume that these $a$'s are linearly independent.

Problem: Find the combination $p=\widehat{x}_{1}a_{1}+\cdots+\widehat{x}_{n}a_{n}$ closest to a given vector b. We are projecting each b in $\mathbf{R}^{m}$ onto the n-dimensional subspace spanned by the a's.
With n = 1 (one vector $a_{1}$) this is projection onto a line. The line is the column space of A, which has just one column. In general the matrix A has n columns $a_{1},\ldots,a_{n}$.

The combinations in $\mathbf{R}^{m}$ are the vectors $A\boldsymbol{x}$ in the column space. We are looking for the particular combination $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$ (the projection) that is closest to $\boldsymbol{b}$. The hat over $\widehat{\boldsymbol{x}}$ indicates the best choice $\widehat{\boldsymbol{x}}$, to give the closest vector in the column space. That choice is $\widehat{\boldsymbol{x}}=\boldsymbol{a}^{\mathrm{T}}\boldsymbol{b}/\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}$ when $n=1$. For $n>1$, the best $\widehat{\boldsymbol{x}}=(\widehat{x}_{1},\ldots,\widehat{x}_{n})$ is to be found now.

We compute projections onto $n$-dimensional subspaces in three steps as before: Find the vector $\widehat{\mathbf{x}}$ in ($S$), the projection $\mathbf{p}=A\widehat{\mathbf{x}}$ in ($C$), and the projection matrix $P$ in ($T$).

The key is in the geometry ! The dotted line in Figure 4.3 went from $b$ to the nearest point $A\widehat{x}$ in the subspace. This error vector $b-A\widehat{x}$ is perpendicular to the subspace. The error $b-A\widehat{x}$ makes a right angle with all the vectors $a_{1},\ldots,a_{n}$ in the subspace. Those $n$ right angles give $n$ equations for $\widehat{x}$ :

$$
\begin{array}{l}a_{1}^{\mathrm{T}}(\boldsymbol{b}-A\widehat{\boldsymbol{x}})=0\\\vdots\\\boldsymbol{a}_{n}^{\mathrm{T}}(\boldsymbol{b}-A\widehat{\boldsymbol{x}})=0\end{array}\quad\text{or}\quad\left[\begin{array}{c}-\boldsymbol{a}_{1}^{\mathrm{T}}-\\\vdots\\-\boldsymbol{a}_{n}^{\mathrm{T}}-\end{array}\right]\left[\boldsymbol{b}-A\widehat{\boldsymbol{x}}\right]=\left[\boldsymbol{0}\right]\quad\text{or}\quad A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}.\quad(4)
$$

The next three equations (5), (6), (7) are the keys to projection.

The combination $p=\widehat{x}_{1}a_{1}+\cdots+\widehat{x}_{n}a_{n}=A\widehat{x}$ that is closest to $b$ comes from $\widehat{x}$:

$$
\text{Find }\widehat{\boldsymbol{x}}(n\times1)\quad A^{\mathrm{T}}(\boldsymbol{b}-A\widehat{\boldsymbol{x}})=\boldsymbol{0}\quad\text{or}\quad A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}.\tag{5}
$$

This symmetric matrix $A^{\text{T}}A$ is $n$ by $n$. It is invertible if the $a$'s are independent. The solution is $\widehat{x}=(A^{\text{T}}A)^{-1}A^{\text{T}}b$. The projection of $b$ onto the subspace is $p$:

$$
\textbf{Find }\boldsymbol{p}(m\times1)\quad\boldsymbol{p}=A\widehat{\boldsymbol{x}}=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}\boldsymbol{b}.\tag{6}
$$

The projection matrix $P$ is multiplying $b$ in (6). It has four $A$'s :

$$
\text{Find }P(m\times m)\qquad P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}.\tag{7}
$$

Compare with projection onto a line, when $A$ has only one column: $A^{T}A=a^{T}a$ is 1 by 1.

<!-- page 167 -->

For $n=1$

$$
\widehat{\boldsymbol{x}}=\frac{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{b}}{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}}\quad\text{and}\quad\boldsymbol{p}=\boldsymbol{a}\frac{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{b}}{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}}\quad\text{and}\quad P=\frac{\boldsymbol{a}\boldsymbol{a}^{\mathrm{T}}}{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}}.\tag{8}
$$

Those formulas are identical with (5) and (6) and (7). The number $a^{\mathrm{T}}a$ becomes the matrix $A^{\mathrm{T}}A$. When it is a number, we divide by it. When it is a matrix, we invert it. The linear independence of the columns $a_{1},\ldots,a_{n}$ guarantees that $A^{\mathrm{T}}A$ is invertible.

The key step was $A^{\mathrm{T}}(\boldsymbol{b}-A\widehat{\boldsymbol{x}})=\boldsymbol{0}$. We used geometry ($\boldsymbol{e}$ is orthogonal to each $\boldsymbol{a}$). Linear algebra gives this “normal equation” too, in a very quick and beautiful way:

1. Our subspace $\mathbf{C}(A)$ is the column space of $A$.

2. The error $e=b-A\widehat{x}$ is in the perpendicular subspace $\mathbf{N}(A^{\mathrm{T}})$.

This means $A^{T}(b-A\widehat{x})=0$. The left nullspace $\mathbf{N}(A^{T})$ is important in projections. That nullspace contains the error vector $e=b-A\widehat{x}$. The vector $b$ is split into the projection $p$ and the error $e=b-p$. Projection produces a right triangle with sides $p$, $e$, and $b$.

Example 3 If $A=\begin{bmatrix}1&0\\1&1\\1&2\end{bmatrix}$ and $\boldsymbol{b}=\begin{bmatrix}6\\0\\0\end{bmatrix}$ find $\widehat{\boldsymbol{x}}$ and $\boldsymbol{p}$ and $P$.

Solution Compute the square matrix $A^{T}A$ and also the vector $A^{T}b$:

$$
A^{\text{T}}A=\begin{bmatrix}1&1&1\\0&1&2\end{bmatrix}\begin{bmatrix}1&0\\1&1\\1&2\end{bmatrix}=\begin{bmatrix}3&3\\3&5\end{bmatrix}\text{ and }A^{\text{T}}\boldsymbol{b}=\begin{bmatrix}1&1&1\\0&1&2\end{bmatrix}\begin{bmatrix}6\\0\\0\end{bmatrix}=\begin{bmatrix}6\\0\end{bmatrix}.
$$

Now solve the normal equation $A^{\text{T}}A\widehat{\boldsymbol{x}}=A^{\text{T}}\boldsymbol{b}$ to find $\widehat{\boldsymbol{x}}$:

$$
\begin{bmatrix}3&3\\3&5\end{bmatrix}\begin{bmatrix}\widehat{x}_{1}\\\widehat{x}_{2}\end{bmatrix}=\begin{bmatrix}6\\0\end{bmatrix}\text{ gives }\widehat{\boldsymbol{x}}=\begin{bmatrix}\widehat{x}_{1}\\\widehat{x}_{2}\end{bmatrix}=\begin{bmatrix}5\\-3\end{bmatrix}.\tag{9}
$$

The combination $p=A\widehat{x}$ is the projection of $b$ onto the column space of $A$:

$$
\boldsymbol{p}=\boldsymbol{5}\begin{bmatrix}1\\1\\1\end{bmatrix}-\boldsymbol{3}\begin{bmatrix}0\\1\\2\end{bmatrix}=\begin{bmatrix}5\\2\\-1\end{bmatrix}.\quad\text{The error is}\quad\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}=\begin{bmatrix}1\\-2\\1\end{bmatrix}.\tag{10}
$$

Two checks on the calculation. First, the error $e=(1,-2,1)$ is perpendicular to both columns $(1,1,1)$ and $(0,1,2)$. Second, the matrix $P$ times $b=(6,0,0)$ correctly gives $p=(5,2,-1)$. That solves the problem for one particular $b$, as soon as we find $P$.

The projection matrix is $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$. The determinant of $A^{\mathrm{T}}A$ is $15-9=6$; then its $2$ by $2$ inverse is easy. Multiply $A$ times $(A^{\mathrm{T}}A)^{-1}$ times $A^{\mathrm{T}}$ to reach $P$:

$$
(A^{\text{T}}A)^{-1}=\frac{1}{6}\begin{bmatrix}5&-3\\-3&3\end{bmatrix}\quad\text{and}\quad P=\frac{1}{6}\begin{bmatrix}5&2&-1\\2&2&2\\-1&2&5\end{bmatrix}.\tag{11}
$$

We must have $P^{2}=P$, because a second projection doesn't change the first projection.

<!-- page 168 -->

Warning The matrix $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ is deceptive. You might try to split $(A^{\mathrm{T}}A)^{-1}$ into $A^{-1}$ times $(A^{\mathrm{T}})^{-1}$. If you make that mistake, and substitute it into P, you will find $P=AA^{-1}(A^{\mathrm{T}})^{-1}A^{\mathrm{T}}$. Apparently everything cancels to produce P = I. We want to say why this is wrong.

The matrix $A$ is rectangular. It has no inverse matrix. We cannot split $(A^{\mathrm{T}}A)^{-1}$ into $A^{-1}$ times $(A^{\mathrm{T}})^{-1}$ because there is no $A^{-1}$ in the first place, when $m>n$.

In our experience, a problem that involves a rectangular matrix almost always leads to $A^{\mathrm{T}}A$. When $A$ ($m$ by $n$) has independent columns, $A^{\mathrm{T}}A$ is invertible. This fact is so crucial that we state it and prove it again (Section 3.5 proved it first).

# $A^{T}A$ is invertible if and only if $A$ has linearly independent columns.

Proof $A^{T}A$ is a square matrix ($n$ by $n$). For every matrix $A$, we will now show that $A^{T}A$ has the same nullspace as $A$. When the columns of $A$ are linearly independent, its nullspace contains only the zero vector. Then $A^{T}A$, with this same nullspace, is invertible.
Let $A$ be any matrix. If $x$ is in its nullspace, then $Ax=0$. Multiplying by $A^{T}$ gives $A^{T}Ax=0$. So $x$ is also in the nullspace of $A^{T}A$.

Now start with the nullspace of $A^{\mathrm{T}}A$. From $A^{\mathrm{T}}Ax=0$ we must prove $Ax=0$. We can't multiply by $(A^{\mathrm{T}})^{-1}$, which generally doesn't exist. Just multiply by $x^{\mathrm{T}}$:

$$
(\boldsymbol{x}^{\mathrm{T}})A^{\mathrm{T}}Ax=0\quad\text{or}\quad(A\boldsymbol{x})^{\mathrm{T}}(Ax)=0\quad\text{or}\quad\|Ax\|^{2}=0.\tag{12}
$$

We have shown: If $A^{\mathrm{T}}Ax=0$ then $Ax$ has length zero. Therefore $Ax=0$. Every vector $x$ in one nullspace is in the other nullspace. If $A^{\mathrm{T}}A$ has dependent columns, so has $A$. If $A^{\mathrm{T}}A$ has independent columns, so has $A$. This is the good case: $A^{\mathrm{T}}A$ is invertible.

When $A$ has independent columns, $A^{T}A$ is square, symmetric, and invertible.

To repeat for emphasis: $A^{\mathrm{T}}A$ is ($n$ by $m$) times ($m$ by $n$). Then $A^{\mathrm{T}}A$ is square ($n$ by $n$). It is symmetric, because its transpose is $(A^{\mathrm{T}}A)^{\mathrm{T}}=A^{\mathrm{T}}(A^{\mathrm{T}})^{\mathrm{T}}$ which equals $A^{\mathrm{T}}A$. We just proved that $A^{\mathrm{T}}A$ is invertible—provided $A$ has independent columns. Watch the difference between dependent and independent columns:

$$
A^{\mathrm{T}}A\begin{bmatrix}1&1&0\\2&2&0\end{bmatrix}\begin{bmatrix}1&2\\1&2\\0&0\end{bmatrix}=\begin{bmatrix}2&4\\4&8\end{bmatrix}\mathrm{dependent}\quad\mathrm{singular}\qquad A^{\mathrm{T}}A\begin{bmatrix}1&1&0\\2&2&1\end{bmatrix}\begin{bmatrix}1&2\\1&2\\0&1\end{bmatrix}=A^{\mathrm{T}}A\mathrm{indep.}\quad\mathrm{invertible}
$$

Very brief summary To find the projection $p=\widehat{x}_{1}a_{1}+\cdots+\widehat{x}_{n}a_{n}$, solve $A^{T}A\widehat{x}=A^{T}b$. This gives $\widehat{x}$. The projection is $p=A\widehat{x}$ and the error is $e=b-p=b-A\widehat{x}$. The projection matrix $P=A(A^{T}A)^{-1}A^{T}$ gives $p=Pb$. $P$ is invertible only if $P=I$.

This matrix satisfies $P^{2}=P$. The distance from $b$ to the subspace $\mathbf{C}(A)$ is $\|e\|$.

<!-- page 169 -->

# ■ REVIEW OF THE KEY IDEAS

1. The projection of $b$ onto the line through $a$ is $p=a\hat{x}=a(a^{\mathrm{T}}b/a^{\mathrm{T}}a)$.

2. The rank one projection matrix $P=aa^{T}/a^{T}a$ multiplies b to produce p.

3. Projecting b onto a subspace leaves e = b - p perpendicular to the subspace.

4. When $A$ has full rank $n$, the equation $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$ leads to $\widehat{\boldsymbol{x}}$ and $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$.

5. The projection matrix $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ has $P^{\mathrm{T}}=P$ and $P^{2}=P$ and $Pb=p$.

# ■ WORKED EXAMPLES

4.2 A Project the vector $b=(3,4,4)$ onto the line through $a=(2,2,1)$ and then onto the plane that also contains $a^{*}=(1,0,0)$. Check that the first error vector $b-p$ is perpendicular to $a$, and the second error vector $e^{*}=b-p^{*}$ is also perpendicular to $a^{*}$.
Find the 3 by 3 projection matrix $P$ onto that plane of $a$ and $a^{*}$. Find a vector whose projection onto the plane is $p=0$.

Solution The projection of $b=(3,4,4)$ onto the line through $a=(2,2,1)$ is $p=2a$:

Onto a line

$$
\boldsymbol{p}=\frac{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{b}}{\boldsymbol{a}^{\mathrm{T}}\boldsymbol{a}}\boldsymbol{a}=\frac{18}{9}(2,2,1)=(4,4,2)=2\boldsymbol{a}.
$$

The error vector $\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}=(-1,0,2)$ is perpendicular to $\boldsymbol{a}=(2,2,1)$. So $\boldsymbol{p}$ is correct.

The plane of $\boldsymbol{a}=(2,2,1)$ and $\boldsymbol{a}^{*}=(1,0,0)$ is the column space of $A=[\boldsymbol{a}\boldsymbol{a}^{*}]$:

$$
A=\begin{bmatrix}2&1\\2&0\\1&0\end{bmatrix}\quad A^{\text{T}}A=\begin{bmatrix}9&2\\2&1\end{bmatrix}\quad(A^{\text{T}}A)^{-1}=\frac{1}{5}\begin{bmatrix}1&-2\\-2&9\end{bmatrix}\quad P=\begin{bmatrix}1&0&0\\0&.8&.4\\0&.4&.2\end{bmatrix}
$$

Now $p^{*}=Pb=(3,4.8,2.4)$. The error $e^{*}=b-p^{*}=(0,-.8,1.6)$ is perpendicular to $a$ and $a^{*}$. This $e^{*}$ is in the nullspace of $P$. Its projection is zero! Note $P^{2}=P=P^{T}$.

4.2 B Suppose your pulse is measured at 70 beats per minute, then at x = 80, then at x = 120. Those three equations Ax = b in one unknown have $A^{T}=[1\ 1\ 1]$ and $b=(70,80,120)$. The best $\widehat{x}$ is the _____ of 70, 80, 120. Use calculus and projection:

1. Minimize $E=(x-70)^{2}+(x-80)^{2}+(x-120)^{2}$ by solving $dE/dx=0$.

2. Project $b=(70,80,120)$ onto $a=(1,1,1)$ to find $\widehat{x}=\text{average}=90$.

4.2 C Suppose you know the average $\widehat{x}_{old}$ of $b_{1},b_{2},\ldots,b_{999}$. When $b_{1000}$ arrives, check that the new average is a combination of $\widehat{x}_{old}$ and the mismatch $b_{1000}-\widehat{x}_{old}$:

$$
\widehat{\boldsymbol{x}}_{\text{new}}=\frac{b_{1}+\cdots+b_{1000}}{1000}=\frac{b_{1}+\cdots+b_{999}}{999}+\frac{1}{1000}\left(b_{1000}-\frac{b_{1}+\cdots+b_{999}}{999}\right).
$$

This is a “Kalman filter” $\widehat{x}_{\text{new}}=\widehat{x}_{\text{old}}+\frac{1}{1000}(b_{1000}-\widehat{x}_{\text{old}})$ with gain matrix $\frac{1}{1000}$.

<!-- page 170 -->

# Problem Set 4.2

0 A projection satisfies $P^{2}=P$. The extra symmetry condition $P^{T}=P$ makes it an “orthogonal projection”. Examples will show the meaning of those words.

$$
(a)\quad\text{Verify }P^{2}=P\text{ and }(I-P)^{2}=I-P\text{ for }P=\begin{bmatrix}0&1\\0&1\end{bmatrix}\text{ and }I-P=\begin{bmatrix}1&-1\\0&0\end{bmatrix}.
$$

(b) Find vectors v and w in the column spaces of P and I - P. Are those spaces orthogonal?

(c) Show that if $P^{2}=P$ and $P^{\mathrm{T}}=P$ then the dot product of $P\boldsymbol{v}$ with $(I-P)\boldsymbol{w}$ is zero: $\boldsymbol{v}^{\mathrm{T}}P^{\mathrm{T}}(I-P)\boldsymbol{w}=0$. Now the projection is orthogonal.

Summary For the projection $p=Pb$ to be perpendicular to the error $e=b-p$, we need $P^{2}=P=P^{T}$.

# Questions 1–9 ask for projections $p$ onto lines. Also errors $e=b-p$ and matrices $P$.

1 Project the vector b onto the line through a. Check that e is perpendicular to a:

(a) $\boldsymbol{b}=\begin{bmatrix}1\\2\\2\end{bmatrix}$ and $\boldsymbol{a}=\begin{bmatrix}1\\1\\1\end{bmatrix}$

(b) $b=\begin{bmatrix}1\\3\\1\end{bmatrix}$ and $a=\begin{bmatrix}-1\\-3\\-1\end{bmatrix}$.

2 Draw the projection of b onto a and also compute it from $p=\widehat{x}a$:

(a) $\boldsymbol{b}=\begin{bmatrix}\cos\theta\\\sin\theta\end{bmatrix}$ and $\boldsymbol{a}=\begin{bmatrix}1\\0\end{bmatrix}$

$$
(b)\quad\boldsymbol{b}=\begin{bmatrix}1\\1\end{bmatrix}\quad\text{and}\quad\boldsymbol{a}=\begin{bmatrix}1\\-1\end{bmatrix}.
$$

3 In Problem 1, find the projection matrix $P=aa^{T}/a^{T}a$ onto the line through each vector $a$. Verify in both cases that $P^{2}=P$. Multiply $Pb$ in each case to compute the projection $p$.

4 Construct the projection matrices $P_{1}$ and $P_{2}$ onto the lines through the $a$'s in Problem 2. Is it true that $(P_{1}+P_{2})^{2}=P_{1}+P_{2}$? This would be true if $P_{1}P_{2}=0$.

5 Compute the projection matrices $aa^{\mathrm{T}}/a^{\mathrm{T}}a$ onto the lines through $a_{1}=(-1,2,2)$ and $a_{2}=(2,2,-1)$. Multiply those projection matrices and explain why their product $P_{1}P_{2}$ is what it is.

6 Project $b=(1,0,0)$ onto the lines through $a_{1}$ and $a_{2}$ in Problem 5 and also onto $a_{3}=(2,-1,2)$. Add up the three projections $p_{1}+p_{2}+p_{3}$.

7 Continuing Problems 5–6, find the projection matrix $P_{3}$ onto $a_{3}=(2,-1,2)$. Verify that $P_{1}+P_{2}+P_{3}=I$. This is because the basis $a_{1},a_{2},a_{3}$ is orthogonal!

8 Project the vector $b=(1,1)$ onto the lines through $a_{1}=(1,0)$ and $a_{2}=(1,2)$. Draw the projections $p_{1}$ and $p_{2}$ and add $p_{1}+p_{2}$. The projections do not add to $b$ because the $a$'s are not orthogonal.

<!-- page 171 -->

![](../images/50757931a1484fbff4b356f7.png)

*Questions 5–6–7: orthogonal a's*

![](../images/2f3e912f34d1b020eb218d5d.png)

*Questions 8–9–10: not orthogonal*

In Problem 8, the projection of $b$ onto the plane of $a_{1}$ and $a_{2}$ will equal $b$. Find $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ for $A=\begin{bmatrix}a_{1}&a_{2}\end{bmatrix}=\begin{bmatrix}\frac{1}{0}&\frac{1}{2}\end{bmatrix}=$ invertible matrix.

10 Project $a_{1}=(1,0)$ onto $a_{2}=(1,2)$. Then project the result back onto $a_{1}$. Draw these projections and multiply the projection matrices $P_{1}P_{2}$: Is this a projection?

# Questions 11–21 ask for projections, and projection matrices, onto subspaces.

11 If $P$ ($m$ by $n$) projects $\mathbf{R}^{m}$ onto a subspace $\mathbf{S}$, what are the four fundamental subspaces for the matrix $P$?

12 Project $b$ onto the column space of $A$ by solving $A^{T}A\widehat{x}=A^{T}b$ and $p=A\widehat{x}$:

(a) $A=\begin{bmatrix}1&1\\0&1\\0&0\end{bmatrix}$ and $\boldsymbol{b}=\begin{bmatrix}2\\3\\4\end{bmatrix}$

(b)

(b) $A=\begin{bmatrix}1&1\\1&1\\0&1\end{bmatrix}$ and $\boldsymbol{b}=\begin{bmatrix}4\\4\\6\end{bmatrix}$.

Find $e=b-p$. It should be perpendicular to the columns of A.

13 Compute the projection matrices $P_{1}$ and $P_{2}$ onto the column spaces in Problem 12. Verify that $P_{1}b$ gives the first projection $p_{1}$. Also verify $P_{2}^{2}=P_{2}$.

14 (Quick and Recommended) Suppose $A$ is the 4 by 4 identity matrix with its last column removed. $A$ is 4 by 3. Project $b=(1,2,3,4)$ onto the column space of $A$. What shape is the projection matrix $P$ and what is $P$?

15 Suppose $b$ equals 2 times the first column of $A$. What is the projection of $b$ onto the column space of $A$? Is $P=I$ for sure in this case? Compute $p$ and $P$ when $b=(0,2,4)$ and the columns of $A$ are $(0,1,2)$ and $(1,2,0)$.

16 If $A$ is doubled, then $P=2A(4A^{\mathrm{T}}A)^{-1}2A^{\mathrm{T}}$. This is the same as $A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$. The column space of $2A$ is the same as $\underline{\hspace{2cm}}$. Is $\widehat{x}$ the same for $A$ and $2A$?

<!-- page 172 -->

4.2. Projections onto Lines and Subspaces

17 What linear combination of $(1,2,-1)$ and $(1,0,1)$ is closest to $b=(2,1,1)$?
18 (Important) If $P^{2}=P$ show that $(I-P)^{2}=I-P$. When $P$ projects onto the column space of $A$, $I-P$ projects onto the _____.
19 (a) If $P$ is the 2 by 2 projection matrix onto the line through $(1,1)$, then $I-P$ is the projection matrix onto _____.
(b) If $P$ is the 3 by 3 projection matrix onto the line through $(1,1,1)$, then $I-P$ is the projection matrix onto _____.
20 To find the projection matrix onto the plane $x-y-2z=0$, choose two vectors in that plane and make them the columns of $A$. The plane will be the column space of $A!$ Then compute $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$.
21 To find the projection matrix $P$ onto the same plane $x-y-2z=0$, write down a vector $e$ that is perpendicular to that plane. Compute the projection $Q=ee^{\mathrm{T}}/e^{\mathrm{T}}e$ and then $P=I-Q$.
Questions 22–27 show that projection matrices satisfy $P^{2}=P$ and $P^{\mathrm{T}}=P$.
22 Multiply the matrix $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ by itself. Cancel to prove that $P^{2}=P$. Explain why $P(Pb)=p$ projection of $Pb$ always equals $Pb$.
23 Prove that $P=A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ is symmetric by computing $P^{\mathrm{T}}$. Remember that the inverse of a symmetric matrix is symmetric.
24 If $A$ is square and invertible, the warning against splitting $(A^{\mathrm{T}}A)^{-1}$ does not apply. It becomes true that $AA^{-1}(A^{\mathrm{T}})^{-1}A^{\mathrm{T}}=I$. When $A$ is invertible, why is $P=I$? What is the error $e$?
25 The nullspace of $A^{\mathrm{T}}$ is _____ to the column space $\mathbf{C}(A)$. So if $A^{\mathrm{T}}b=0$, the projection of $b$ onto $\mathbf{C}(A)$ should be $p=_____$. Check that $A(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}b=p$.
26 The projection matrix $P$ onto an $n$-dimensional subspace of $\mathbf{R}^{m}$ has rank $r=n$. Reason: The projections $Pb$ fill the subspace $S$. So $S$ is the _____ of $P$.
27 If an $m$ by $m$ matrix has $A^{2}=A$ and its rank is $m$, how do you know that $A=I$?
28 The important fact that ends the section is this: If $A^{\mathrm{T}}Ax=0$ then $Ax=0$. New Proof: The vector $Ax$ is in the nullspace of _____. $Ax$ is always in the column space of _____. To be in both of those perpendicular spaces, $Ax$ must be zero.
29 Use $P^{\mathrm{T}}=P$ and $P^{2}=P$ to prove that the length squared of column 2 of $P$ always equals the diagonal entry $P_{22}$. Give an example.
30 If $B$ has rank $m$ (full row rank, independent rows) show that $BB^{\mathrm{T}}$ is invertible.

<!-- page 173 -->

# Challenge Problems

31 (a) Find the projection matrix $P_{C}$ onto the column space of this matrix $A$:

$$
A=\left[\begin{array}{ccc}3&6&6\\4&8&8\end{array}\right]
$$

(b) Find the 3 by 3 projection matrix $P_{R}$ onto the row space of $A$. Multiply $B=P_{C}AP_{R}$. Your answer $B$ should be a little surprising—can you explain it?

2 In $\mathbf{R}^{m}$, suppose I give you $b$ and also a combination $p$ of $a_{1},\ldots,a_{n}$. How would you test to see if $p$ is the projection of $b$ onto the subspace spanned by the $a$'s?

33 Suppose $P_{1}$ is the projection matrix onto the 1-dimensional subspace spanned by the first column of $A$. Suppose $P_{2}$ is the projection matrix onto the 2-dimensional column space of $A$. After thinking a little, compute the product $P_{2}P_{1}$.

$$
A=\begin{bmatrix}1&0\\2&1\\0&1\end{bmatrix}.
$$

34 Suppose $P_{1}$ and $P_{2}$ are projection matrices ($P_{i}^{2}=P_{i}=P_{i}^{\mathrm{T}}$). Prove this fact:

$P_{1}P_{2}$ is a projection matrix if and only if $P_{1}P_{2}=P_{2}P_{1}$.

<!-- page 174 -->

# 4.3 Least Squares Approximations

1 Solving $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$ gives the projection $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$ of $\boldsymbol{b}$ onto the column space of $A$.

2 When $Ax=b$ has no solution, $\widehat{x}$ is the “least-squares solution”: $||A\widehat{x}-b||^{2}=$ minimum.

3 Setting derivatives of $E=||A\boldsymbol{x}-\boldsymbol{b}||^{2}$ to zero $\left(\frac{\partial E}{\partial x_{i}}=0\right)$ also produces $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

4 To fit points $(t_{1},b_{1}),\ldots,(t_{m},b_{m})$ by a straight line, A has columns $(1,\ldots,1)$ and $(t_{1},\ldots,t_{m})$.

5 In that case $A^{T}A$ is the 2 by 2 matrix $\left[\begin{array}{ll}m&\Sigma t_{i}\\\Sigma t_{i}&\Sigma t_{i}^{2}\end{array}\right]$ and $A^{T}b$ is the vector $\left[\begin{array}{l}\Sigma b_{i}\\\Sigma t_{i}b_{i}\end{array}\right]$.

It often happens that $Ax=b$ has no solution. The usual reason is: too many equations. The matrix $A$ has more rows than columns. There are more equations than unknowns ($m$ is greater than $n$). The $n$ columns span a small part of $m$-dimensional space. Unless all measurements are perfect, $b$ is outside that column space of $A$. Elimination reaches an impossible equation and stops. But we can’t just stop when measurements include noise!

To repeat: We cannot always get the error $e=b-Ax$ down to zero. When $e$ is zero, $x$ is an exact solution to $Ax=b$. When the length of $e$ is as small as possible, so that $\|b-A\widehat{x}\|^{2}$ reaches its minimum, then $\widehat{x}$ is a least squares solution. Our goal in this section is to compute $\widehat{x}$ and use it. These are real problems and they need an answer.

The previous section emphasized $p$ (the projection). This section emphasizes $\widehat{x}$ (the least squares solution). They are connected by $p=A\widehat{x}$. The fundamental equation is still $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$. Here is a short unofficial way to reach this “normal equation”:

When $Ax=b$ has no solution, multiply by $A^{T}$ and solve $A^{T}A\widehat{x}=A^{T}b$.

Example 1 A crucial application of least squares is fitting a straight line to $m$ points. Start with three points: Find the closest line to the points $(0,6)$, $(1,0)$, and $(2,0)$.

No straight line $b=C+Dt$ goes through those three points. We are asking for two numbers $C$ and $D$ that satisfy three equations: $n=2$ and $m=3$. Here are the three equations at $t=0,1,2$ to match the given values $b=6,0,0$:

$t=0$ The first point is on the line $b=C+Dt$ if $C+D\cdot0=6$

$t=1$ The second point is on the line $b=C+Dt$ if $C+D\cdot1=0$

$t=2$ The third point is on the line $b=C+Dt$ if $C+D\cdot2=0$.

<!-- page 175 -->

This 3 by 2 system has no solution: $\boldsymbol{b}=(6,0,0)$ is not a combination of the columns $(1,1,1)$ and $(0,1,2)$. Read off $A$, $\boldsymbol{x}$, and $\boldsymbol{b}$ from those equations:

$$
A=\begin{bmatrix}1&0\\1&1\\1&2\end{bmatrix}\quad\boldsymbol{x}=\begin{bmatrix}C\\D\end{bmatrix}\quad\boldsymbol{b}=\begin{bmatrix}6\\0\\0\end{bmatrix}\quad A\boldsymbol{x}=\boldsymbol{b}\text{ is not solvable.}
$$

The same numbers were in Example 3 in the last section. We computed $\widehat{\boldsymbol{x}}=(5,-3)$. Those numbers are the best $\boldsymbol{C}$ and $\boldsymbol{D}$, so $5-3t$ will be the best line for the 3 points. We must connect projections to least squares, by explaining why $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

In practical problems, there could easily be $m=100$ points instead of $m=3$. They don’t exactly match any straight line $C+Dt$. Our numbers $6,0,0$ exaggerate the error so you can see $e_{1}$, $e_{2}$, and $e_{3}$ in Figure 4.6.

# Minimizing the Error

How do we make the error $e=b-Ax$ as small as possible? This is an important question with a beautiful answer. The best $x$ (called $\widehat{x}$) can be found by geometry (the error $e$ meets the column space of $A$ at $90^{\circ}$). The key comes from algebra: $A^{T}A\widehat{x}=A^{T}b$. Calculus gives the same $\widehat{x}$: the derivative of the error $\|Ax-b\|^{2}$ is zero at $\widehat{x}$.

By geometry Every $Ax$ lies in the plane of the columns $(1,1,1)$ and $(0,1,2)$. In that plane, we look for the point closest to $b$. The nearest point is the projection $p$.

The best choice for $A\widehat{x}$ is $p$. The smallest possible error is $e=b-p$, perpendicular to the columns of $A$. The three points at heights $(p_{1},p_{2},p_{3})$ do lie on a line, because $p$ is in the column space of $A$. In fitting a straight line, $\widehat{x}=(C,D)$ is the best choice.

By algebra Every vector $b$ splits into two parts. The part in the column space is $p$. The perpendicular part is $e$. There is an equation we cannot solve ($Ax=b$). There is an equation $A\widehat{x}=p$ we can and do solve (by removing $e$ and solving $A^{T}A\widehat{x}=A^{T}b$):

The solution to $A\widehat{\boldsymbol{x}}=\boldsymbol{p}$ leaves the least possible error (which is $\boldsymbol{e}$):

Squared error for any $x$

$$
\|A\boldsymbol{x}-\boldsymbol{b}\|^{2}=\|A\boldsymbol{x}-\boldsymbol{p}\|^{2}+\|\boldsymbol{e}\|^{2}.\tag{2}
$$

This is the law $c^{2}=a^{2}+b^{2}$ for a right triangle. The vector $Ax-p$ in the column space is perpendicular to $e$ in the left nullspace. We reduce $Ax-p$ to zero by choosing $x=\widehat{x}$. That leaves the smallest possible error $e=(e_{1},e_{2},e_{3})$ which we can't reduce.

Notice what “smallest” means. The squared length of $Ax-b$ is minimized:

The least squares solution $\widehat{x}$ makes $E=\|Ax-b\|^{2}$ as small as possible.

Figure 4.6a shows the closest line. It misses by distances $e_{1},e_{2},e_{3}=1,-2,1$. Those are vertical distances. That least squares line minimizes $E=e_{1}^{2}+e_{2}^{2}+e_{3}^{2}$.

<!-- page 176 -->

Figure 4.6b shows the same problem in 3-dimensional space ($b\,p\,e$ space). The vector $b$ is not in the column space of $A$. That is why we could not solve $Ax=b$. No line goes through the three points. The smallest possible error is the perpendicular vector $e$. This is $e=b-A\widehat{x}$, the vector of errors $(1,-2,1)$ in the three equations. Those are the distances from the best line. Behind both figures is the fundamental equation $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$.

![](../images/5bed1d40e0e850bb8fcac0a9.png)

*Figure 4.6: Best line and projection: Two pictures, same problem. The line has heights $p=(5,2,-1)$ with errors $e=(1,-2,1)$. The equations $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$ give $\widehat{\boldsymbol{x}}=(5,-3)$. Same answer! The best line is $b=5-3t$ and the closest point is $p=5a_{1}-3a_{2}$.*

Notice that the errors 1, -2, 1 add to zero. Reason: The error $e=(e_{1},e_{2},e_{3})$ is perpendicular to the first column (1, 1, 1) in A. The dot product gives $e_{1}+e_{2}+e_{3}=0$.

By calculus Most functions are minimized by calculus! The graph bottoms out and the derivative in every direction is zero. Here the error $E$ to be minimized is a sum of squares $e_{1}^{2}+e_{2}^{2}+e_{3}^{2}$ (the squares of the errors in three equations):

$$
\mathbf{E}=\|A\mathbf{x}-\mathbf{b}\|^{2}=(C+D\cdot0-6)^{2}+(C+D\cdot1)^{2}+(C+D\cdot2)^{2}.\tag{3}
$$

The unknowns are $C$ and $D$. With two unknowns there are two derivatives—both zero at the minimum. They are “partial derivatives” because $\partial E/\partial C$ treats $D$ as constant and $\partial E/\partial D$ treats $C$ as constant. Here are the derivatives of $E$ in (3):

$$
\partial E/\partial C=2(C+D\cdot0-6)\quad+2(C+D\cdot1)\quad+2(C+D\cdot2)=0
$$

$$
\partial\mathbf{E}/\partial\mathbf{D}=2(C+D\cdot0-6)(\mathbf{0})+2(C+D\cdot1)(\mathbf{1})+2(C+D\cdot2)(\mathbf{2})=0.
$$

$\partial E/\partial D$ contains the extra factors 0, 1, 2 from the chain rule. (The last derivative from $(C+2D)^{2}$ was 2 times $C+2D$ times that extra 2.) Those factors are not in $\partial E/\partial C$.

<!-- page 177 -->

It is no accident that those factors 1, 1, 1 and 0, 1, 2 in the derivatives of $\|Ax-b\|^{2}$ are the columns of $A$. Now cancel 2 from every term and collect all $C$'s and all $D$'s:

$$
\begin{array}{l}\text{The }C\text{ derivative is zero:}\quad3C+3D=6\\\text{The }D\text{ derivative is zero:}\quad3C+5D=0\end{array}\quad\text{This matrix }\left[\begin{array}{cc}3&3\\3&5\end{array}\right]\text{ is }A^{\text{T}}A\tag{4}
$$

Those two equations are $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$. The best $C$ and $D$ are the components of $\widehat{\boldsymbol{x}}$. The equations from calculus are the same as the “normal equations” from linear algebra. These are the equations to minimize $\|A\boldsymbol{x}-\boldsymbol{b}\|^{2}=\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}A\boldsymbol{x}-2\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}\boldsymbol{b}+\boldsymbol{b}^{\mathrm{T}}\boldsymbol{b}$:

The partial derivatives of $\|Ax-b\|^{2}$ are zero when $A^{T}A\widehat{x}=A^{T}b$.

The solution is $C=5$ and $D=-3$. Therefore $b=5-3t$ is the best line—it comes closest to the three points. At $t=0$, 1, 2 this line goes through $p=5$, 2, -1. It could not go through $b=6$, 0, 0. The errors are 1, -2, 1. This is the vector $e$!

# The Big Picture for Least Squares

The key figure of this book shows the four subspaces and the true action of a matrix $A$. The vector $x$ on the left side of Figure 4.1 went to $b=Ax$ on the right side. In that figure every $x$ was split into $x_{r}+x_{n}$. There were many solutions to $Ax=b$.

In this section the situation is just the opposite. There are no solutions to $Ax=b$. Instead of splitting up $x$ we are splitting up $b=p+e$. Figure 4.7 shows the big picture for least squares. Instead of $Ax=b$ we solve $A\widehat{x}=p$. The error $e=b-p$ is unavoidable.

![](../images/738e59fd1855b375c366f636.png)

*Figure 4.7: The projection $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$ is closest to $\boldsymbol{b}$, so $\widehat{\boldsymbol{x}}$ minimizes $E=\|\boldsymbol{b}-A\boldsymbol{x}\|^{2}$.*

Notice how the nullspace $\mathbf{N}(A)$ is very small—just one point. With independent columns, the only solution to $Ax=0$ is $x=0$. Then $A^{\mathrm{T}}A$ is invertible. The equation $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}b$ fully determines the best vector $\widehat{\boldsymbol{x}}$. The error $e=b-p$ has $A^{\mathrm{T}}e=0$.

<!-- page 178 -->

Chapter 7 will have the complete picture—all four subspaces included. Every $x$ splits into $x_{r}+x_{n}$, and every $b$ splits into $p+e$. The best solution is $\widehat{x}=\widehat{x}_{r}$ in the row space. We can’t help $e$ and we don’t want $x_{n}$ from the nullspace. This leaves $A\widehat{x}=p$.

# Fitting a Straight Line

Fitting a line is the clearest application of least squares. It starts with $m>2$ points, hopefully near a straight line. At times $t_{1},\ldots,t_{m}$ those $m$ points are at heights $b_{1},\ldots,b_{m}$. The best line $C+Dt$ misses the points by vertical distances $e_{1},\ldots,e_{m}$. No line is perfect, and the least squares line minimizes $E=e_{1}^{2}+\cdots+e_{m}^{2}$.

The first example in this section had three points in Figure 4.6. Now we allow $m$ points (and $m$ can be large). The two components of $\widehat{\boldsymbol{x}}$ are still $C$ and $D$.

A line goes through the $m$ points when we exactly solve $Ax=b$. Generally we can't do it. Two unknowns $C$ and $D$ determine a line, so $A$ has only $n=2$ columns. To fit the $m$ points, we are trying to solve $m$ equations (and we only have two unknowns !).

$$
A\boldsymbol{x}=\boldsymbol{b}\quad\text{is}\quad\begin{array}{c}C+Dt_{1}=b_{1}\\C+Dt_{2}=b_{2}\\\vdots\\C+Dt_{m}=b_{m}\end{array}\quad\text{with}\quad\begin{array}{c}A=\begin{bmatrix}1&t_{1}\\1&t_{2}\\\vdots&\vdots\\1&t_{m}\end{bmatrix}.\end{array}\tag{5}
$$

The column space is so thin that almost certainly $b$ is outside of it. When $b$ happens to lie in the column space, the points happen to lie on a line. In that case $b=p$. Then $Ax=b$ is solvable and the errors are $e=(0,\ldots,0)$.

The closest line $C+Dt$ has heights $p_{1},\ldots,p_{m}$ with errors $e_{1},\ldots,e_{m}$.

Solve $A^{T}A\widehat{x}=A^{T}b$ for $\widehat{x}=(C,D)$. The errors are $e_{i}=b_{i}-C-Dt_{i}$.

Fitting points by a straight line is so important that we give the two equations $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$, once and for all. The two columns of $A$ are independent (unless all times $t_{i}$ are the same). So we turn to least squares and solve $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

Dot-product matrix $A^{T}A=\begin{bmatrix}1&\cdots&1\\t_{1}&\cdots&t_{m}\end{bmatrix}\begin{bmatrix}1&t_{1}\\\vdots&\vdots\\1&t_{m}\end{bmatrix}=\begin{bmatrix}m&\sum t_{i}\\\sum t_{i}&\sum t_{i}^{2}\end{bmatrix}.$ (6)

(6)

On the right side of the normal equation is the 2 by 1 vector $A^{T}b$:

$$
A^{\text{T}}A\begin{bmatrix}C\\D\end{bmatrix}=A^{\text{T}}A\widehat{\boldsymbol{x}}=A^{\text{T}}\boldsymbol{b}=\begin{bmatrix}1&\cdots&1\\t_{1}&\cdots&t_{m}\end{bmatrix}\begin{bmatrix}b_{1}\\\vdots\\b_{m}\end{bmatrix}=\begin{bmatrix}\sum b_{i}\\\sum t_{i}b_{i}\end{bmatrix}.\tag{7}
$$

In a specific problem, these numbers are given. The best $\widehat{\boldsymbol{x}}=(C,D)$ is $(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}\boldsymbol{b}$.

<!-- page 179 -->

The line $C+Dt$ minimizes $e_{1}^{2}+\cdots+e_{m}^{2}=\|Ax-b\|^{2}$ when $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$:

$$
A^{\text{T}}A\widehat{\boldsymbol{x}}=A^{\text{T}}\boldsymbol{b}\quad\begin{bmatrix}m&\sum t_{i}\\\sum t_{i}&\sum t_{i}^{2}\end{bmatrix}\begin{bmatrix}C\\D\end{bmatrix}=\begin{bmatrix}\sum b_{i}\\\sum t_{i}b_{i}\end{bmatrix}.\tag{8}
$$

The vertical errors at the $m$ points on the line are the components of $\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}$. This error vector (the residual $\boldsymbol{b}-A\widehat{\boldsymbol{x}}$) is perpendicular to the columns of $A$ (geometry). The error is in the nullspace of $A^{T}$ (linear algebra). The best $\widehat{\boldsymbol{x}}=(C,D)$ minimizes the total error $E$, the sum of squares (calculus):

$$
E(\boldsymbol{x})=\|A\boldsymbol{x}-\boldsymbol{b}\|^{2}=(C+Dt_{1}-b_{1})^{2}+\cdots+(C+Dt_{m}-b_{m})^{2}.
$$

Calculus sets the derivatives $\partial E/\partial C$ and $\partial E/\partial D$ to zero, and recovers $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

Other least squares problems have more than two unknowns. Fitting by the best parabola has $n=3$ coefficients $C,D,E$ (see below). In general we are fitting $m$ data points by $n$ parameters $x_{1},\ldots,x_{n}$. The matrix $A$ has $n$ columns and $n<m$. The derivatives of $\|Ax-b\|^{2}$ give the $n$ equations $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$. The derivative of a square is linear. This is one reason why the method of least squares is so popular.

Example 2 $A$ has orthogonal columns when the measurement times $t_{i}$ add to zero.

Suppose $b=1,2,4$ at times $t=-2,0,2$. Those times add to zero. The columns of $A$ have zero dot product: $(1,1,1)$ is orthogonal to $(-2,0,2)$:

$$
\begin{array}{l}C+D(-2)=1\\C+\quad D(0)=2\\C+\quad D(2)=4\end{array}\qquad\text{or}\qquad A\boldsymbol{x}=\begin{bmatrix}1&-2\\1&0\\1&2\end{bmatrix}\begin{bmatrix}C\\D\end{bmatrix}=\begin{bmatrix}1\\2\\4\end{bmatrix}.
$$

When the columns of $A$ are orthogonal, $A^{\mathrm{T}}A$ will be a diagonal matrix :

$$
A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}\quad\mathrm{is}\quad\begin{bmatrix}3&\mathbf{0}\\\mathbf{0}&8\end{bmatrix}\begin{bmatrix}C\\D\end{bmatrix}=\begin{bmatrix}7\\6\end{bmatrix}.\tag{9}
$$

Main point: Since $A^{T}A$ is diagonal, we can solve separately for $C=\frac{7}{3}$ and $D=\frac{6}{8}$. The zeros in $A^{T}A$ are dot products of perpendicular columns in $A$. The diagonal matrix $A^{T}A$, with entries $m=3$ and $t_{1}^{2}+t_{2}^{2}+t_{3}^{2}=8$, is virtually as simple as the identity matrix.

Orthogonal columns are so helpful that it can be worth shifting the times by subtracting the average time $\widehat{t}=(t_{1}+\cdots+t_{m})/m$. If the original times were 1, 3, 5 then their average is $\widehat{t}=3$. The shifted times $T=t-\widehat{t}=t-3$ add up to zero!

$$
T_{1}=1-3=-2
$$

$$
T_{2}=3-3=0
$$

$$
T_{3}=5-3=2
$$

$$
A_{\text{new}}=\begin{bmatrix}1&T_{1}\\1&T_{2}\\1&T_{3}\end{bmatrix}
$$

$$
A_{\text{new}}^{\text{T}}A_{\text{new}}=\begin{bmatrix}3&\mathbf{0}\\\mathbf{0}&8\end{bmatrix}.
$$

Now $C$ and $D$ come from the easy equation (9). Then the best straight line uses $C+DT$ which is $C+D(t-\widehat{t})=C+D(t-3)$. Problem 30 even gives a formula for $C$ and $D$.

<!-- page 180 -->

That was a perfect example of the “Gram-Schmidt idea” coming in the next section: Make the columns orthogonal in advance. Then $A_{\text{new}}^{\text{T}}A_{\text{new}}$ is diagonal and $\widehat{x}_{\text{new}}$ is easy.

# Dependent Columns in $A$: What is $\widehat{x}$ ?

From the start, this chapter has assumed independent columns in $A$. Then $A^{\text{T}}A$ is invertible. Then $A^{\text{T}}A\widehat{\boldsymbol{x}}=A^{\text{T}}\boldsymbol{b}$ produces the least squares solution $\widehat{\boldsymbol{x}}$ to $A\boldsymbol{x}=\boldsymbol{b}$.

Which $\widehat{x}$ is best if $A$ has dependent columns? Here is a specific example.

![](../images/d2e76c1b1d052e5a148b6f4a.png)

$$
\left[\begin{array}{l l}1&1\\1&1\end{array}\right]\left[\begin{array}{l}x_{1}\\x_{2}\end{array}\right]=\left[\begin{array}{l}3\\1\end{array}\right]=\boldsymbol{b}
$$

$$
\left[\begin{array}{l l}1&1\\1&1\end{array}\right]\left[\begin{array}{l}\widehat{x}_{1}\\\widehat{x}_{2}\end{array}\right]=\left[\begin{array}{l}2\\2\end{array}\right]=p
$$

$$
Ax=b
$$

$$
A\widehat{\boldsymbol{x}}=\boldsymbol{p}
$$

![](../images/e196deb06a848b2ff12bd096.png)

The measurements $b_{1}=3$ and $b_{2}=1$ are at the same time $T$. A straight line $C+Dt$ cannot go through both points. I think we are right to project $b=(3,1)$ to $p=(2,2)$ in the column space of $A$. That changes the equation $Ax=b$ to the equation $A\widehat{x}=p$. An equation with no solution has become an equation with infinitely many solutions. The problem is that $A$ has dependent columns and $(1,-1)$ is in its nullspace.

Which solution $\widehat{\boldsymbol{x}}$ should we choose? All the dashed lines in the figure have the same two errors 1 and $-1$ at time $T$. Those errors $(1,-1)=\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}$ are as small as possible. But this doesn't tell us which dashed line is best.

My instinct is to go for the horizontal line at height 2. If the equation for the best line is $b=C+Dt$, then my choice will have $\widehat{\boldsymbol{x}}_{1}=C=2$ and $\widehat{\boldsymbol{x}}_{2}=D=0$. But what if the line had been written as $b=ct+d?$ This is equally correct (just reversing C and D). Now the horizontal line has $\widehat{\boldsymbol{x}}_{1}=c=0$ and $\widehat{\boldsymbol{x}}_{2}=d=2$. I don't see any way out.

In Section 4.5, the “pseudoinverse” of $A$ finds the shortest solution to $A\widehat{\boldsymbol{x}}=\boldsymbol{p}$. Here, that shortest solution will be $\boldsymbol{x}^{+}=(1,1)$. This is the particular solution in the row space of $A$, and $\boldsymbol{x}^{+}$ has length $\sqrt{2}$. (Both solutions $\widehat{\boldsymbol{x}}=(2,0)$ and $(0,2)$ have length 2.) We are choosing the nullspace component of the solution $\boldsymbol{x}^{+}$ to be zero.

If $A$ has independent columns, the $\boldsymbol{x}^{+}$ pseudoinverse is our usual left inverse $(A^{T}A)^{-1}A^{T}$. When I write it that way, the pseudoinverse sounds like the best way to choose $\widehat{\boldsymbol{x}}$.

Comment MATLAB experiments with singular matrices produced either Inf or NaN (Not a Number) or $10^{16}$ (a bad number). There is a warning in every case! I believe that Inf and NaN and $10^{16}$ come from the possibilities $0x=b$ and $0x=0$ and $10^{-16}x=1$.

Those are three small examples of three big difficulties: singular with no solution, singular with many solutions, and very very close to singular.

<!-- page 181 -->

# Fitting by a Parabola

If we throw a ball, it would be crazy to fit the path by a straight line. A parabola $b=C+Dt+Et^{2}$ allows the ball to go up and come down again (b is the height at time t). The actual path is not a perfect parabola, but the whole theory of projectiles starts with that approximation.

When Galileo dropped a stone from the Leaning Tower of Pisa, it accelerated. The distance contains a quadratic term $\frac{1}{2}gt^{2}$. (Galileo’s point was that the stone’s mass is not involved.) Without that $t^{2}$ term we could never send a satellite into its orbit. But even with a nonlinear function like $t^{2}$, the unknowns $C,D,E$ still appear linearly! Fitting points by the best parabola is still a problem in linear algebra.

Problem Try to fit heights $b_{1},\ldots,b_{m}$ at times $t_{1},\ldots,t_{m}$ by a parabola $C+Dt+Et^{2}$.

Solution With $m>3$ points, the $m$ equations for an exact fit are generally unsolvable:

$$
\begin{array}{c}C+Dt_{1}+Et_{1}^{2}=b_{1}\\\vdots\\C+Dt_{m}+Et_{m}^{2}=b_{m}\end{array}\quad\begin{array}{c}\text{is }Ax=b\text{ with}\\\text{the }m\text{ by 3 matrix}\end{array}\quad A=\begin{bmatrix}1&t_{1}&t_{1}^{2}\\\vdots&\vdots&\vdots\\1&t_{m}&t_{m}^{2}\end{bmatrix}.\tag{10}
$$

Least squares The closest parabola $C+Dt+Et^{2}$ chooses $\widehat{\boldsymbol{x}}=(C,D,E)$ to satisfy the three normal equations $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

May I ask you to convert this to a problem of projection? The column space of $A$ has dimension _____. The projection of $\boldsymbol{b}$ is $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$, which combines the three columns using the coefficients $C,D,E$. The error at the first data point is $e_{1}=b_{1}-C-Dt_{1}-Et_{1}^{2}$. If you prefer to minimize by calculus, take the partial derivatives of $e_{1}^{2}+\cdots+e_{m}^{2}$ with respect to _____, _____, _____. These three derivatives will be zero when $\widehat{\boldsymbol{x}}=(C,D,E)$ solves the 3 by 3 system of equations $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

Fourier series is least squares in infinite dimensions—approximating functions instead of vectors. The function to be minimized changes from a sum of squared errors to an integral of the squared error.

Example 3 For a parabola $b=C+Dt+Et^{2}$ to go through the three heights b = 6, 0, 0 when t = 0, 1, 2, the equations for C, D, E are

$$
\begin{array}{l}C+D\cdot0+E\cdot0^{2}=6\\C+D\cdot1+E\cdot1^{2}=0\\C+D\cdot2+E\cdot2^{2}=0.\end{array}\tag{11}
$$

This is $Ax=b$. We can solve it exactly. Three data points give three equations and a square matrix. The solution is $x=(C,D,E)=(6,-9,3)$. The parabola through the three points is $b=6-9t+3t^{2}$.

<!-- page 182 -->

# WORKED EXAMPLES

4.3 A Start with nine measurements $b_{1}$ to $b_{9}$, all zero, at times $t=1,\ldots,9$. The tenth measurement $b_{10}=40$ is an outlier. Find the best horizontal line $y=C$ to fit the ten points $(1,0),(2,0),\ldots,(9,0),(10,40)$ using three options for the error E:
(1) Least squares $E_{2}=e_{1}^{2}+\cdots+e_{10}^{2}$ (then the normal equation for C is linear)
(2) Least maximum error $E_{\infty}=|e_{\max}|$
(3) Least sum of errors $E_{1}=|e_{1}|+\cdots+|e_{10}|$.

Solution (1) The least squares fit to $0,0,\ldots,0,40$ by a horizontal line is $C=4$:

$$
A=\text{column of 1's}\quad A^{\text{T}}A=10\quad A^{\text{T}}b=\text{sum of }b_{i}=40.\quad\text{So }10C=40.\tag{2}
$$ The least maximum error requires $C=20$, halfway between 0 and 40.

(3) The least sum requires $C=0$ (!!). The sum of errors $9|C|+|40-C|$ would increase if $C$ moves up from zero.

The least sum comes from the median measurement (the median of 0, . . . , 0, 40 is zero). Many statisticians feel that the least squares solution is too heavily influenced by outliers like $b_{10}=40$, and they prefer least sum. But the equations become nonlinear.

Now find the least squares line $C+Dt$ through those ten points $(1,0)$ to $(10,40)$:

$$
A^{\text{T}}A=\begin{bmatrix}10&\sum t_{i}\\\sum t_{i}&\sum t_{i}^{2}\end{bmatrix}=\begin{bmatrix}10&55\\55&385\end{bmatrix}
$$

$$
A^{\text{T}}\mathbf{b}=\begin{bmatrix}\sum b_{i}\\\sum t_{i}b_{i}\end{bmatrix}=\begin{bmatrix}40\\400\end{bmatrix}
$$

Those come from equation (8). Then $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$ gives $C=-8$ and $D=24/11$.

What happens to $C$ and $D$ if you multiply $\boldsymbol{b}=(0,0,\ldots,40)$ by 3 and then add 30 to get $\boldsymbol{b}_{\text{new}}=(30,30,\ldots,150)$? Linearity allows us to rescale $\boldsymbol{b}$. Multiplying $\boldsymbol{b}$ by 3 will multiply $C$ and $D$ by 3. Adding 30 to all $b_{i}$ will add 30 to $C$.

4.3 B Find the parabola $C+Dt+Et^{2}$ that comes closest (least squares error) to the values $b=(0,0,1,0,0)$ at the times $t=-2,-1,0,1,2$. First write down the five equations $A\boldsymbol{x}=\boldsymbol{b}$ in three unknowns $\boldsymbol{x}=(C,D,E)$ for a parabola to go through the five points. No solution because no such parabola exists. Solve $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$.

I would predict $D=0$. Why should the best parabola be symmetric around $t=0$? In $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$, equation 2 for $D$ should uncouple from equations 1 and 3.

Solution The five equations $Ax=b$ have a rectangular Vandermonde matrix $A$:

$$
\begin{array}{l}C+D(-2)+E(-2)^{2}=0\\C+D(-1)+E(-1)^{2}=0\\C+D(0)+E(0)^{2}=1\\C+D(1)+E(1)^{2}=0\\C+D(2)+E(2)^{2}=0\end{array}A=\begin{bmatrix}1&-2&4\\1&-1&1\\1&0&0\\1&1&1\\1&2&4\end{bmatrix}A^{\text{T}}A=\begin{bmatrix}5&\mathbf{0}&10\\\mathbf{0}&10&\mathbf{0}\\10&\mathbf{0}&34\end{bmatrix}
$$

<!-- page 183 -->

Those zeros in $A^{\mathrm{T}}A$ mean that column 2 of $A$ is orthogonal to columns 1 and 3. We see this directly in $A$ (the times $-2,-1,0,1,2$ are symmetric). The best $C,D,E$ in the parabola $C+Dt+Et^{2}$ come from $A^{\mathrm{T}}A\widehat{\mathbf{x}}=A^{\mathrm{T}}\mathbf{b}$, and $D$ is uncoupled from $C$ and $E$:

$\begin{bmatrix}5&0&10\\0&10&0\\10&0&34\end{bmatrix}\begin{bmatrix}C\\D\\E\end{bmatrix}=\begin{bmatrix}1\\0\\0\end{bmatrix}$ leads to $\begin{array}{l}C=34/70\\D=0\text{ as predicted}\\E=-10/70\end{array}$

# Problem Set 4.3

Problems 1–11 use four data points $b=(0,8,8,20)$ to bring out the key ideas.

![](../images/6a57ba301e6109f468484c5a.png)

*Figure 4.8: Problems 1–11: The closest line $C+Dt$ matches $Ca_{1}+Da_{2}$ in $\mathbf{R}^{4}$.*

1 With $b=0,8,8,20$ at $t=0,1,3,4$, set up and solve the normal equations $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}\boldsymbol{b}$. For the best straight line in Figure 4.9a, find its four heights $p_{i}$ and four errors $e_{i}$. What is the minimum value $E=e_{1}^{2}+e_{2}^{2}+e_{3}^{2}+e_{4}^{2}$?

2 (Line $C+Dt$ does go through $p$'s) With $b=0,8,8,20$ at times $t=0,1,3,4$, write down the four equations $Ax=b$ (unsolvable). Change the measurements to $p=1,5,13,17$ and find an exact solution to $A\widehat{x}=p$.

3 Check that $e=b-p=(-1,3,-5,3)$ is perpendicular to both columns of the same matrix A. What is the shortest distance $\|e\|$ from b to the column space of A?

4 (By calculus) Write down $E=\|Ax-b\|^{2}$ as a sum of four squares—the last one is $(C+4D-20)^{2}$. Find the derivative equations $\partial E/\partial C=0$ and $\partial E/\partial D=0$. Divide by 2 to obtain the normal equations $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$.

<!-- page 184 -->

4.3. Least Squares Approximations

5 Find the height $C$ of the best horizontal line to fit $b=(0,8,8,20)$. An exact fit would solve the unsolvable equations $C=0$, $C=8$, $C=8$, $C=20$. Find the 4 by 1 matrix $A$ in these equations and solve $A^{T}A\widehat{x}=A^{T}b$. Draw the horizontal line at height $\widehat{x}=C$ and the four errors in $e$.

6 Project $b=(0,8,8,20)$ onto the line through $a=(1,1,1,1)$. Find $\widehat{x}=a^{\mathrm{T}}b/a^{\mathrm{T}}a$ and the projection $p=\widehat{x}a$. Check that $e=b-p$ is perpendicular to $a$, and find the shortest distance $\|e\|$ from $b$ to the line through $a$.

7 Find the closest line $b=Dt$, through the origin, to the same four points. An exact fit would solve $D\cdot0=0$, $D\cdot1=8$, $D\cdot3=8$, $D\cdot4=20$. Find the 4 by 1 matrix and solve $A^{T}A\widehat{x}=A^{T}b$. Redraw Figure 4.9a showing the best line $b=Dt$ and the $e$'s.

8 Project $b=(0,8,8,20)$ onto the line through $a=(0,1,3,4)$. Find $\widehat{x}=D$ and $p=\widehat{x}a$. The best $C$ in Problems 5–6 and the best $D$ in Problems 7–8 do not agree with the best $(C,D)$ in Problems 1–4. That is because $(1,1,1,1)$ and $(0,1,3,4)$ are _____ perpendicular.

9 For the closest parabola $b=C+Dt+Et^{2}$ to the same four points, write down the unsolvable equations $Ax=b$ in three unknowns $x=(C,D,E)$. Set up the three normal equations $A^{T}A\widehat{x}=A^{T}b$ (solution not required). In Figure 4.9a you are now fitting a parabola to 4 points—what is happening in Figure 4.9b?

10 For the closest cubic $b=C+Dt+Et^{2}+Ft^{3}$ to the same four points, write down the four equations $Ax=b$. Solve them by elimination. In Figure 4.9a this cubic now goes exactly through the points. What are $p$ and $e?$

11 The average of the four times is $\widehat{t}=\frac{1}{4}(0+1+3+4)=2$. The average of the four b's is $\widehat{b}=\frac{1}{4}(0+8+8+20)=9$.

(a) Verify that the best line goes through the center point $(\widehat{t},\widehat{b})=(2,9)$.

(b) Explain why $C+D\widehat{t}=\widehat{b}$ comes from the first equation in $A^{\mathrm{T}}A\widehat{x}=A^{\mathrm{T}}b$.

Questions 12–16 introduce basic ideas of statistics—the foundation for least squares.

12 (Recommended) This problem projects $\boldsymbol{b}=(b_{1},\ldots,b_{m})$ onto the line through $\boldsymbol{a}=(1,\ldots,1)$. We solve $m$ equations $\boldsymbol{a}x=\boldsymbol{b}$ in 1 unknown (by least squares).

(a) Solve $a^{T}a\widehat{x}=a^{T}b$ to show that $\widehat{x}$ is the mean (the average) of the $b$'s.

(b) Find $e=b-a\widehat{x}$ and the variance $\|e\|^{2}$ and the standard deviation $\|e\|$.

(c) The horizontal line $\widehat{\boldsymbol{b}}=3$ is closest to $\boldsymbol{b}=(1,2,6)$. Check that $\boldsymbol{p}=(3,3,3)$ is perpendicular to $\boldsymbol{e}$ and find the 3 by 3 projection matrix $P$.

13 First assumption behind least squares: $Ax=b-(noise\ e\ with\ mean\ zero)$. Multiply the error vectors $e=b-Ax$ by $(A^{T}A)^{-1}A^{T}$ to get $\widehat{x}-x$ on the right. The estimation errors $\widehat{x}-x$ also average to zero. The estimate $\widehat{x}$ is unbiased.

<!-- page 185 -->

14 Second assumption behind least squares: The $m$ errors $e_{i}$ are independent with variance $\sigma^{2}$, so the average of $(b-Ax)(b-Ax)^{\mathrm{T}}$ is $\sigma^{2}I$. Multiply on the left by $(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ and on the right by $A(A^{\mathrm{T}}A)^{-1}$ to show that the average matrix $(\widehat{x}-x)(\widehat{x}-x)^{\mathrm{T}}$ is $\sigma^{2}(A^{\mathrm{T}}A)^{-1}$. This is the covariance matrix $W$ in Section 10.2.

15 A doctor takes 4 readings of your heart rate. The best solution to $x=b_{1},\ldots,x=b_{4}$ is the average $\widehat{x}$ of $b_{1},\ldots,b_{4}$. The matrix $A$ is a column of 1's. Problem 14 gives the expected error $(\widehat{x}-x)^{2}$ as $\sigma^{2}(A^{\mathrm{T}}A)^{-1}=\underline{\hspace{2cm}}$. By averaging, the variance drops from $\sigma^{2}$ to $\sigma^{2}/4$.

16 If you know the average $\widehat{x}_{9}$ of 9 numbers $b_{1},\ldots,b_{9}$, how can you quickly find the average $\widehat{x}_{10}$ with one more number $b_{10}$? The idea of recursive least squares is to avoid adding 10 numbers. What number multiplies $\widehat{x}_{9}$ in computing $\widehat{x}_{10}$?

$$
\widehat{x}_{10}=\frac{1}{10}b_{10}+\underline{\hspace{2cm}}\widehat{x}_{9}=\frac{1}{10}(b_{1}+\cdots+b_{10})\quad\text{as in Worked Example 4.2 C.}
$$

# Questions 17–24 give more practice with $\widehat{x}$ and $p$ and $e$.

17 Write down three equations for the line $b=C+Dt$ to go through $b=7$ at $t=-1$, $b=7$ at $t=1$, and $b=21$ at $t=2$. Find the least squares solution $\widehat{\boldsymbol{x}}=(C,D)$ and draw the closest line.

18 Find the projection $p=A\widehat{x}$ in Problem 17. This gives the three heights of the closest line. Show that the error vector is $e=(2,-6,4)$. Why is $Pe=0$?

19 Suppose the measurements at $t=-1,1,2$ are the errors $2,-6,4$ in Problem 18. Compute $\widehat{\boldsymbol{x}}$ and the closest line to these new measurements. Explain the answer: $\boldsymbol{b}=(2,-6,4)$ is perpendicular to _____ so the projection is $\boldsymbol{p}=\boldsymbol{0}$.

20 Suppose the measurements at $t=-1,1,2$ are $\boldsymbol{b}=(5,13,17)$. Compute $\widehat{\boldsymbol{x}}$ and the closest line and $\boldsymbol{e}$. The error is $\boldsymbol{e}=\boldsymbol{0}$ because this $\boldsymbol{b}$ is _____.

21 Which of the four subspaces contains the error vector $e$? Which contains $p$? Which contains $\widehat{x}$? What is the nullspace of $A$?

22 Find the best line $C+Dt$ to fit $b=4,2,-1,0,0$ at times $t=-2,-1,0,1,2$.

23 Is the error vector $e$ orthogonal to $b$ or $p$ or $e$ or $\widehat{x}$? Show that $\|e\|^{2}$ equals $e^{\mathrm{T}}b$ which equals $b^{\mathrm{T}}b-p^{\mathrm{T}}b$. This is the smallest total error $E$.

24 The partial derivatives of $\|Ax\|^{2}$ with respect to $x_{1},\ldots,x_{n}$ fill the vector $2A^{T}Ax$. The derivatives of $2b^{T}Ax$ fill the vector $2A^{T}b$. So the derivatives of $\|Ax-b\|^{2}$ are zero when ___.

<!-- page 186 -->

# Challenge Problems

25 What condition on $(t_{1},b_{1}),(t_{2},b_{2}),(t_{3},b_{3})$ puts those three points onto a straight line? A column space answer is: $(b_{1},b_{2},b_{3})$ must be a combination of $(1,1,1)$ and $(t_{1},t_{2},t_{3})$. Try to reach a specific equation connecting the $t$'s and $b$'s. I should have thought of this question sooner!

26 Find the plane that gives the best fit to the 4 values $b=(0,1,3,4)$ at the corners $(1,0)$ and $(0,1)$ and $(-1,0)$ and $(0,-1)$ of a square. The equations $C+Dx+Ey=b$ at those 4 points are $Ax=b$ with 3 unknowns $x=(C,D,E)$. What is A? At the center $(0,0)$ of the square, show that $C+Dx+Ey=$ average of the b's.

27 (Distance between lines) The points $P=(x,x,x)$ and $Q=(y,3y,-1)$ are on two lines in space that don't meet. Choose x and y to minimize the squared distance $\|P-Q\|^{2}$. The line connecting the closest P and Q is perpendicular to _____.

28 Suppose the columns of $A$ are not independent. How could you find a matrix $B$ so that $P=B(B^{\mathrm{T}}B)^{-1}B^{\mathrm{T}}$ does give the projection onto the column space of $A$? (The usual formula will fail when $A^{\mathrm{T}}A$ is not invertible.)

29 Usually there will be exactly one hyperplane in $\mathbf{R}^{n}$ that contains the $n$ given points $x=0,a_{1},\ldots,a_{n-1}$. (Example for $n=3$: There will be one plane containing $0,a_{1},a_{2}$ unless ____.) What is the test to have exactly one plane in $\mathbf{R}^{n}$?

30 Example 2 shifted the times $t_{i}$ to make them add to zero. We subtracted away the average time $\widehat{t}=(t_{1}+\cdots+t_{m})/m$ to get $T_{i}=t_{i}-\widehat{t}$. Those $T_{i}$ add to zero.
With the columns $(1,\ldots,1)$ and $(T_{1},\ldots,T_{m})$ now orthogonal, $A^{T}A$ is diagonal. Its entries are $m$ and $T_{1}^{2}+\cdots+T_{m}^{2}$. Show that the best $C$ and $D$ have direct formulas:

$$
T\text{ is }t-\widehat{t}\qquad C=\frac{b_{1}+\cdots+b_{m}}{m}\qquad\text{and}\qquad D=\frac{b_{1}T_{1}+\cdots+b_{m}T_{m}}{T_{1}^{2}+\cdots+T_{m}^{2}}.
$$

The best line is $C+DT$ or $C+D(t-\widehat{t})$. The time shift that makes $A^{T}A$ diagonal is an example of the Gram-Schmidt process: orthogonalize the columns of $A$ in advance. This is the subject of the next Section 4.4.

# REVIEW OF THE KEY IDEAS

1. The least squares solution $\widehat{\boldsymbol{x}}$ minimizes $\|A\boldsymbol{x}-\boldsymbol{b}\|^{2}=\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}A\boldsymbol{x}-2\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}\boldsymbol{b}+\boldsymbol{b}^{\mathrm{T}}\boldsymbol{b}$. This is $E$, the sum of squares of the errors $e_{1}$ to $e_{m}$ in the $m$ equations $(m>n)$.

2. The best $\widehat{\boldsymbol{x}}$ comes from the normal equations $A^{T}A\widehat{\boldsymbol{x}}=A^{T}\boldsymbol{b}$. $E$ is a minimum.

3. To fit $m$ points by a line $b=C+Dt$, the normal equations give $C$ and $D$.

4. The heights of the best line are $p=(p_{1},\ldots,p_{m})$. The vertical distances to the data points are the errors $e=(e_{1},\ldots,e_{m})$. A key equation is $A^{T}e=0$.

5. If we try to fit $m$ points by a combination of $n<m$ functions, the $m$ equations $Ax=b$ are generally unsolvable. The $n$ equations $A^{T}A\widehat{x}=A^{T}b$ give the least squares solution—the combination with smallest MSE (mean square error).

<!-- page 187 -->

# 4.4 Orthonormal Bases and Gram-Schmidt

1 The columns $q_{1},\ldots,q_{n}$ are orthonormal if $\boldsymbol{q}_{i}^{\mathrm{T}}\boldsymbol{q}_{j}=\left\{\begin{array}{l}\boldsymbol{0}\text{ for }i\neq j\\\boldsymbol{1}\text{ for }i=j\end{array}\right\}$. Then $\boxed{\boldsymbol{Q}^{\mathrm{T}}\boldsymbol{Q}=\boldsymbol{I}}$.
2 If $Q$ is also square, then $QQ^{\mathrm{T}}=I$ and $\boxed{\boldsymbol{Q}^{\mathrm{T}}=\boldsymbol{Q}^{-1}}$. Now $Q$ is an “orthogonal matrix”.
3 The least squares solution to $Q\boldsymbol{x}=\boldsymbol{b}$ is $\widehat{\boldsymbol{x}}=Q^{\mathrm{T}}\boldsymbol{b}$. Projection of $\boldsymbol{b}$: $\boldsymbol{p}=QQ^{\mathrm{T}}\boldsymbol{b}=P\boldsymbol{b}$.
4 The Gram-Schmidt process takes independent $a_{i}$ to orthonormal $q_{i}$. Start with $q_{1}=a_{1}/||a_{1}||$.
5 $q_{i}$ is $(a_{i}-\text{ its projection }p_{i})/||a_{i}-p_{i}||$; projection $p_{i}=(a_{i}^{\mathrm{T}}\boldsymbol{q}_{1})\boldsymbol{q}_{1}+\cdots+(a_{i}^{\mathrm{T}}\boldsymbol{q}_{i-1})\boldsymbol{q}_{i-1}$.
6 Each $a_{i}$ will be a combination of $q_{1}$ to $q_{i}$. Then $A=QR$: orthogonal $Q$ and triangular $R$.

This section has two goals, why and how. The first is to see why orthogonal columns in $A$ are good. Dot products are zero, so $A^{\mathrm{T}}A$ will be diagonal. It becomes so easy to find $\widehat{\boldsymbol{x}}$ and $\boldsymbol{p}=A\widehat{\boldsymbol{x}}$. The second goal is to construct orthogonal vectors $\boldsymbol{q}_{i}$. You will see how Gram-Schmidt combines the original basis vectors $\boldsymbol{a}_{i}$ to produce right angles for the $\boldsymbol{q}_{i}$. Those $\boldsymbol{a}_{i}$ are the columns of $A$, probably not orthogonal. The orthonormal basis vectors $\boldsymbol{q}_{i}$ will be the columns of a new matrix $Q$.

From Chapter 3, a basis consists of independent vectors that span the space. The basis vectors could meet at any angle (except $0^{\circ}$ and $180^{\circ}$). But every time we visualize axes, they are perpendicular. In our imagination, the coordinate axes are practically always orthogonal. This simplifies the picture and it greatly simplifies the computations.

The vectors $q_{1},\ldots,q_{n}$ are orthogonal when their dot products $q_{i}\cdot q_{j}$ are zero. More exactly $q_{i}^{\mathrm{T}}q_{j}=0$ whenever $i\neq j$. With one more step—just divide each vector by its length—the vectors become orthogonal unit vectors. Their lengths are all 1 (normal). Then the basis is called orthonormal.

DEFINITION The $n$ vectors $\boldsymbol{q}_{1},\ldots,\boldsymbol{q}_{n}$ are orthonormal if

$$
q_{i}^{\mathrm{T}}q_{j}=\begin{cases}0&\text{when }i\neq j\quad(orthogonal\ vectors)\\1&\text{when }i=j\quad(unit\ vectors:\|q_{i}\|=1)\end{cases}
$$

A matrix $Q$ with orthonormal columns has $Q^{\mathrm{T}}Q=I$. Typically $m>n$.

The matrix $Q$ is easy to work with because $Q^{\mathrm{T}}Q=I$. This repeats in matrix language that the columns $q_{1},\ldots,q_{n}$ are orthonormal. $Q$ is not required to be square: $QQ^{\mathrm{T}}\neq I$.

<!-- page 188 -->

A matrix $Q$ with orthonormal columns satisfies $Q^{\mathrm{T}}Q=I$:

$$
Q^{\mathrm{T}}Q=\left[\begin{array}{c}-q_{1}^{\mathrm{T}}-\\-q_{2}^{\mathrm{T}}-\\-q_{n}^{\mathrm{T}}-\end{array}\right]\left[\begin{array}{c|c|c}|&|&|\\q_{1}&q_{2}&q_{n}\\|&|&|\end{array}\right]=\left[\begin{array}{cccc}1&0&\cdots&0\\0&1&\cdots&0\\\vdots&\vdots&\ddots&\vdots\\0&0&\cdots&1\end{array}\right]=I.\tag{1}
$$

When row $i$ of $Q^{\mathrm{T}}$ multiplies column $j$ of $Q$, the dot product is $q_{i}^{\mathrm{T}}q_{j}$. Off the diagonal ($i\neq j$) that dot product is zero by orthogonality. On the diagonal ($i=j$) the unit vectors give $q_{i}^{\mathrm{T}}q_{i}=\|q_{i}\|^{2}=1$. Often $Q$ is rectangular ($m>n$). Sometimes $m=n$.

When $Q$ is square, $Q^{\mathrm{T}}Q=I$ means that $Q^{\mathrm{T}}=Q^{-1}$: transpose = inverse.

If the columns are only orthogonal (not unit vectors), dot products still give a diagonal matrix (not the identity matrix). This diagonal matrix is almost as good as $I$. The important thing is orthogonality—then it is easy to produce unit vectors.

To repeat: $Q^{\mathrm{T}}Q=I$ even when $Q$ is rectangular. Then $Q^{\mathrm{T}}$ is a 1-sided inverse from the left. For square matrices we also have $QQ^{\mathrm{T}}=I$. Then $Q^{\mathrm{T}}$ is the two-sided inverse of $Q$. The rows of a square $Q$ are orthonormal like the columns. The inverse is the transpose $Q^{\mathrm{T}}$. In this square case we call $Q$ an orthogonal matrix.$^{1}$

Here are three examples of orthogonal matrices—rotation and permutation and reflection. Those are important matrices ! The quickest test is to check $Q^{T}Q=I$.

Example 1 (Rotation) $Q$ rotates every vector in the plane by the angle $\theta$:

$$
Q=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\quad\text{and}\quad Q^{\mathrm{T}}=Q^{-1}=\begin{bmatrix}\cos\theta&\sin\theta\\-\sin\theta&\cos\theta\end{bmatrix}.
$$

The columns of $Q$ are orthogonal (take their dot product). They are unit vectors because $\sin^{2}\theta+\cos^{2}\theta=1$. Those columns give an orthonormal basis for the plane $\mathbf{R}^{2}$.

The standard basis vectors $i$ and $j$ are rotated through $\theta$ in Figure 4.10a. Then $Q^{-1}$ rotates vectors back through $-\theta$. It agrees with $Q^{\mathrm{T}}$, because the cosine of $-\theta$ equals the cosine of $\theta$, and $\sin(-\theta)=-\sin\theta$. We have $Q^{\mathrm{T}}Q=I$ and $QQ^{\mathrm{T}}=I$.

Example 2 (Permutation) These matrices change the order to $(y,z,x)$ and $(y,x)$:

$$
\begin{bmatrix}0&1&0\\0&0&1\\1&0&0\end{bmatrix}\begin{bmatrix}x\\y\\z\end{bmatrix}=\begin{bmatrix}y\\z\\x\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}x\\y\end{bmatrix}=\begin{bmatrix}y\\x\end{bmatrix}.
$$

[^14]: 1 “Orthonormal matrix” would have been a better name for $Q$, but it’s not used. Any matrix with orthonormal columns has the letter $Q$. But we only call it an orthogonal matrix when it is square.

<!-- page 189 -->

All columns of these $Q$'s are unit vectors (their lengths are obviously 1). They are also orthogonal (the 1's appear in different places). The inverse of a permutation matrix is its transpose: $Q^{-1}=Q^{T}$. The inverse puts the components back into their original order:

Inverse = transpose: $\begin{bmatrix}0&0&1\\1&0&0\\0&1&0\end{bmatrix}\begin{bmatrix}y\\z\\x\end{bmatrix}=\begin{bmatrix}x\\y\\z\end{bmatrix}$ and $\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}y\\x\end{bmatrix}=\begin{bmatrix}x\\y\end{bmatrix}$.

Every permutation matrix is an orthogonal matrix.

Example 3 (Reflection) If $u$ is any unit vector, set $Q=I-2uu^{\mathrm{T}}$. Notice that $uu^{\mathrm{T}}$ is a matrix while $u^{\mathrm{T}}u$ is the number $\|u\|^{2}=1$. Then $Q^{\mathrm{T}}$ and $Q^{-1}$ both equal $Q$:

$$
\boxed{Q^{\mathrm{T}}=I-2\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}}=Q}\quad\text{and}\quad Q^{\mathrm{T}}Q=I-4\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}}+4\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}}\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}}=I.\tag{2}
$$

Reflection matrices $I-2uu^{\mathrm{T}}$ are symmetric and also orthogonal. If you square them, you get the identity matrix: $Q^{2}=Q^{\mathrm{T}}Q=I$. Reflecting twice through a mirror brings back the original, like $(-1)^{2}=1$. Notice $u^{\mathrm{T}}u=1$ inside $4uu^{\mathrm{T}}uu^{\mathrm{T}}$ in equation (2).

![](../images/d5f767b432df877119abdc13.png)

Figure 4.9: Rotation by $Q=\begin{bmatrix}c-s\\s&c\end{bmatrix}$ and reflection across $45^{\circ}$ by $Q=\begin{bmatrix}0&1\\1&0\end{bmatrix}$.

As example choose the direction $\boldsymbol{u}=(-1/\sqrt{2},1/\sqrt{2})$. Compute $2\boldsymbol{u}\boldsymbol{u}^{\mathrm{T}}$ (column times row) and subtract from $I$ to get the reflection matrix $Q$:

Reflection $Q=I-2\begin{bmatrix}.5&-.5\\-.5&.5\end{bmatrix}=\begin{bmatrix}0&1\\1&0\end{bmatrix}$ and $\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}x\\y\end{bmatrix}=\begin{bmatrix}y\\x\end{bmatrix}$.

When $(x,y)$ goes to $(y,x)$, a vector like $(3,3)$ doesn't move. It is on the mirror line.
Rotations preserve the length of every vector. So do reflections. So do permutations. So does multiplication by any orthogonal matrix $Q$—lengths and angles don't change.

Proof $\|Qx\|^{2}$ equals $\|x\|^{2}$ because $(Qx)^{\mathrm{T}}(Qx)=x^{\mathrm{T}}Q^{\mathrm{T}}Qx=x^{\mathrm{T}}Ix=x^{\mathrm{T}}x.$

If $Q$ has orthonormal columns ($Q^{\mathrm{T}}Q=I$), it leaves lengths unchanged:

Same length for $Qx$ $\|Qx\|=\|x\|$ for every vector $x$ (3)

$Q$ also preserves dot products: $(Qx)^{\mathrm{T}}(Qy)=x^{\mathrm{T}}Q^{\mathrm{T}}Qy=x^{\mathrm{T}}y$. Just use $Q^{\mathrm{T}}Q=I!$

<!-- page 190 -->

# Projections $QQ^{T}$ Using Orthonormal Bases: Q Replaces A

Orthogonal matrices are excellent for computations—numbers can never grow too large when lengths of vectors are fixed. Stable computer codes use $Q$'s as much as possible.
For projections onto subspaces, all formulas involve $A^{\mathrm{T}}A$. The entries of $A^{\mathrm{T}}A$ are the dot products $a_{i}^{\mathrm{T}}a_{j}$ of the basis vectors $a_{1},\ldots,a_{n}$.

Suppose the basis vectors are actually orthonormal. The $a$'s become the $q$'s. Then $A^{T}A$ simplifies to $Q^{T}Q=I$. Look at the improvements in $\widehat{x}$ and $p$ and $P$.

$$
\widehat{\boldsymbol{x}}=Q^{\mathrm{T}}\boldsymbol{b}\quad\text{and}\quad\boldsymbol{p}=Q\widehat{\boldsymbol{x}}\quad\text{and}\quad P=QQ^{\mathrm{T}}.\tag{4}
$$

The least squares solution of $Qx=b$ is $\widehat{x}=Q^{\mathrm{T}}b$. The projection matrix is $QQ^{\mathrm{T}}$.

There are no matrices to invert. This is the point of an orthonormal basis. The best $\widehat{\boldsymbol{x}}=Q^{T}\boldsymbol{b}$ just has dot products of $q_{1},\ldots,q_{n}$ with b. We have 1-dimensional projections! The “coupling matrix” or “correlation matrix” $A^{T}A$ is now $Q^{T}Q=I$. There is no coupling. When A is Q, with orthonormal columns, here is $p=Q\widehat{\boldsymbol{x}}=QQ^{T}\boldsymbol{b}$:

$$
\text{Projection }p=\begin{bmatrix}|&|\\q_{1}&\cdots&q_{n}\\|&|\end{bmatrix}\begin{bmatrix}q_{1}^{\mathrm{T}}b\\\vdots\\q_{n}^{\mathrm{T}}b\end{bmatrix}=q_{1}(q_{1}^{\mathrm{T}}b)+\cdots+q_{n}(q_{n}^{\mathrm{T}}b).\tag{5}
$$

Important case: When $Q$ is square and $m=n$, the subspace is the whole space. Then $Q^{T}=Q^{-1}$ and $\widehat{\boldsymbol{x}}=Q^{T}\boldsymbol{b}$ is the same as $\boldsymbol{x}=Q^{-1}\boldsymbol{b}$. The solution is exact! The projection of $\boldsymbol{b}$ onto the whole space is $\boldsymbol{b}$ itself. In this case $\boldsymbol{p}=\boldsymbol{b}$ and $P=QQ^{T}=I$.

You may think that projection onto the whole space is not worth mentioning. But when $p=b$, our formula assembles $b$ out of its 1-dimensional projections. If $q_{1},\ldots,q_{n}$ is an orthonormal basis for the whole space, then $Q$ is square. Every $b=QQ^{T}b$ is the sum of its components along the $q$'s:

$$
\mathbf{b}=\mathbf{q}_{1}(\mathbf{q}_{1}^{\mathrm{T}}\mathbf{b})+\mathbf{q}_{2}(\mathbf{q}_{2}^{\mathrm{T}}\mathbf{b})+\cdots+\mathbf{q}_{n}(\mathbf{q}_{n}^{\mathrm{T}}\mathbf{b}).\tag{6}
$$

Transforms $QQ^{T}=I$ is the foundation of Fourier series and all the great “transforms” of applied mathematics. They break vectors b or functions $f(x)$ into perpendicular pieces. Then by adding the pieces in (6), the inverse transform puts b and $f(x)$ back together.

Example 4 The columns of this orthogonal $Q$ are orthonormal vectors $q_{1},q_{2},q_{3}$:

$$
m=n=3\qquad Q=\frac{1}{3}\begin{bmatrix}-1&2&2\\2&-1&2\\2&2&-1\end{bmatrix}\quad\text{has}\quad Q^{\text{T}}Q=QQ^{\text{T}}=I.
$$

The separate projections of $b=(0,0,1)$ onto $q_{1}$ and $q_{2}$ and $q_{3}$ are $p_{1}$ and $p_{2}$ and $p_{3}$:

$$
q_{1}(q_{1}^{\mathrm{T}}b)=\frac{2}{3}q_{1}\quad\text{and}\quad q_{2}(q_{2}^{\mathrm{T}}b)=\frac{2}{3}q_{2}\quad\text{and}\quad q_{3}(q_{3}^{\mathrm{T}}b)=-\frac{1}{3}q_{3}.
$$

<!-- page 191 -->

The sum of the first two is the projection of $b$ onto the plane of $q_{1}$ and $q_{2}$. The sum of all three is the projection of $b$ onto the whole space—which is $p_{1}+p_{2}+p_{3}=b$ itself:

$$
\mathbf{Re}\mathbf{on}struct\mathbf{b}\mathbf{b}=p_{1}+p_{2}+p_{3}\qquad\frac{2}{3}q_{1}+\frac{2}{3}q_{2}-\frac{1}{3}q_{3}=\frac{1}{9}\begin{bmatrix}-2+4-2\\4-2-2\\4+4+1\end{bmatrix}=\begin{bmatrix}0\\0\\1\end{bmatrix}=\mathbf{b}.
$$

# The Gram-Schmidt Process

The point of this section is that “orthogonal is good”. Projections and least squares always involve $A^{T}A$. When this matrix becomes $Q^{T}Q=I$, the inverse is no problem. The one-dimensional projections are uncoupled. The best $\widehat{\boldsymbol{x}}$ is $Q^{T}\boldsymbol{b}$ (just $n$ separate dot products). For this to be true, we had to say “If the vectors are orthonormal”. Now we explain the “Gram-Schmidt way” to create orthonormal vectors.

Start with three independent vectors $a,b,c$. We intend to construct three orthogonal vectors $A,B,C$. Then (at the end or as we go) we divide $A,B,C$ by their lengths. That produces three orthonormal vectors $q_{1}=A/\|A\|$, $q_{2}=B/\|B\|$, $q_{3}=C/\|C\|$.

Gram-Schmidt Begin by choosing $A=a$. This first direction is accepted as it comes. The next direction $B$ must be perpendicular to $A$. Start with $b$ and subtract its projection along $A$. This leaves the perpendicular part, which is the orthogonal vector $B$:

First Gram-Schmidt step
B is perpendicular to A

$$
B=b-\frac{A^{\mathrm{T}}b}{A^{\mathrm{T}}A}A.\tag{7}
$$

$A$ and $B$ are orthogonal in Figure 4.11. Multiply equation (7) by $A^{\mathrm{T}}$ to verify that $A^{\mathrm{T}}B=A^{\mathrm{T}}b-A^{\mathrm{T}}b=0$. This vector $B$ is what we have called the error vector $e$, perpendicular to $A$. Notice that $B$ in equation (7) is not zero (otherwise $a$ and $b$ would be dependent). The directions $A$ and $B$ are now set.

The third direction starts with $c$. This is not a combination of $A$ and $B$ (because $c$ is not a combination of $a$ and $b$). But most likely $c$ is not perpendicular to $A$ and $B$. So subtract off its components in those two directions to get a perpendicular direction $C$:

# Next Gram-Schmidt step
C is perpendicular to A and B

$$
C=c-\frac{A^{\mathrm{T}}c}{A^{\mathrm{T}}A}A-\frac{B^{\mathrm{T}}c}{B^{\mathrm{T}}B}B.\tag{8}
$$

This is the one and only idea of the Gram-Schmidt process. Subtract from every new vector its projections in the directions already set. That idea is repeated at every step.$^{2}$ If we had a fourth vector $d$, we would subtract three projections onto $A$, $B$, $C$ to get $D$. At the end, or immediately when each one is found, divide the orthogonal vectors $A$, $B$, $C$, $D$ by their lengths. The resulting vectors $q_{1}$, $q_{2}$, $q_{3}$, $q_{4}$ are orthonormal.

[^15]: $^{2}$ I think Gram had the idea. I don't really know where Schmidt came in.

<!-- page 192 -->

![](../images/b64368ec8f0a6a1c9878d6c8.png)

*Figure 4.10: First project $b$ onto the line through $a$ and find the orthogonal $B=b-p$. Then project $c$ to $p$ on the $AB$ plane and find $C=c-p$. Divide by $\|A\|$, $\|B\|$, $\|C\|$.*

Example of Gram-Schmidt Suppose the independent non-orthogonal vectors $a$, $b$, $c$ are

$$
\boldsymbol{a}=\begin{bmatrix}\boldsymbol{1}\\-\boldsymbol{1}\\\boldsymbol{0}\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}2\\0\\-2\end{bmatrix}\quad\text{and}\quad\boldsymbol{c}=\begin{bmatrix}3\\-3\\3\end{bmatrix}.
$$

Then $A=a$ has $A^{\mathrm{T}}A=2$ and $A^{\mathrm{T}}b=2$. Subtract from $b$ its projection $p$ along $A$:

First step

$$
\boldsymbol{B}=\boldsymbol{b}-\frac{\boldsymbol{A}^{\mathrm{T}}\boldsymbol{b}}{\boldsymbol{A}^{\mathrm{T}}\boldsymbol{A}}\boldsymbol{A}=\boldsymbol{b}-\frac{2}{2}\boldsymbol{A}=\begin{bmatrix}\mathbf{1}\\\mathbf{1}\\-\mathbf{2}\end{bmatrix}.
$$

Check: $A^{T}B=0$ as required. Now subtract the projections of $c$ on $A$ and $B$ to get $C$:
Two projections to subtract for $C$.

Next step

$$
C=c-\frac{A^{\mathrm{T}}c}{A^{\mathrm{T}}A}A-\frac{B^{\mathrm{T}}c}{B^{\mathrm{T}}B}B=c-\frac{6}{2}A+\frac{6}{6}B=\begin{bmatrix}1\\1\\1\end{bmatrix}.
$$

Check: $C=(1,1,1)$ is perpendicular to both $A$ and $B$. Finally convert $A$, $B$, $C$ to unit vectors (length 1, orthonormal). The lengths of $A$, $B$, $C$ are $\sqrt{2}$ and $\sqrt{6}$ and $\sqrt{3}$. Divide by those lengths, for an orthonormal basis $q_{1}$, $q_{2}$, $q_{3}$.

$$
q_{1}=\frac{1}{\sqrt{2}}\begin{bmatrix}1\\-1\\0\end{bmatrix}\quad\text{and}\quad q_{2}=\frac{1}{\sqrt{6}}\begin{bmatrix}1\\1\\-2\end{bmatrix}\quad\text{and}\quad q_{3}=\frac{1}{\sqrt{3}}\begin{bmatrix}1\\1\\1\end{bmatrix}.
$$

Usually $A,B,C$ contain fractions. Almost always $q_{1},q_{2},q_{3}$ will contain square roots. That is the price we pay for unit vectors and $Q^{\mathrm{T}}Q=I$.

<!-- page 193 -->

# The Factorization $A=QR$

We started with a matrix $A$, whose columns were $\boldsymbol{a},\boldsymbol{b},\boldsymbol{c}$. We ended with a matrix $Q$, whose columns are $\boldsymbol{q}_{1},\boldsymbol{q}_{2},\boldsymbol{q}_{3}$. How are those matrices related? Since the vectors $\boldsymbol{a},\boldsymbol{b},\boldsymbol{c}$ are combinations of the $\boldsymbol{q}$'s (and vice versa), there must be a third matrix connecting $A$ to $Q$. This third matrix is the triangular $R$ in $A=QR$. (Not the $R$ of Chapter 1.)
The first step was $\boldsymbol{q}_{1}=\boldsymbol{a}/\|\boldsymbol{a}\|$ (other vectors not involved). The second step was equation (7), where $\boldsymbol{b}$ is a combination of $\boldsymbol{A}$ and $\boldsymbol{B}$. At that stage $C$ and $\boldsymbol{q}_{3}$ were not involved. This non-involvement of later vectors is the key point of Gram-Schmidt:

• The vectors $\boldsymbol{a}$ and $\boldsymbol{A}$ and $q_{1}$ are all along a single line.

• The vectors $a$, $b$ and $A$, $B$ and $q_{1}$, $q_{2}$ are all in the same plane.

• The vectors $a$, $b$, $c$ and $A$, $B$, $C$ and $q_{1}$, $q_{2}$, $q_{3}$ are in one subspace (dimension 3).

At every step $a_{1},\ldots,a_{k}$ are combinations of $q_{1},\ldots,q_{k}$. Later $q$'s are not involved. The connecting matrix $R$ is triangular, and we have $A=Q$ times $R$.

$$
\left[\begin{array}{c c c}a&b&c\end{array}\right]=\left[\begin{array}{c c c}q_{1}&q_{2}&q_{3}\end{array}\right]\left[\begin{array}{c c c}q_{1}^{\mathrm{T}}a&q_{1}^{\mathrm{T}}b&q_{1}^{\mathrm{T}}c\\&q_{2}^{\mathrm{T}}b&q_{2}^{\mathrm{T}}c\\&&q_{3}^{\mathrm{T}}c\end{array}\right]\quad\text{or}\quad A=QR.\tag{9}
$$

$A=QR$ is Gram-Schmidt in a nutshell. Multiply by $Q^{\mathrm{T}}$ to see $R=Q^{\mathrm{T}}A$ in (9).

(Gram-Schmidt) From independent vectors $a_{1},\ldots,a_{n}$, Gram-Schmidt constructs orthonormal vectors $q_{1},\ldots,q_{n}$. The matrices with these columns satisfy $A=QR$. Then $R=Q^{T}A$ is upper triangular because later $q$'s are orthogonal to earlier $a$'s.

Here are the original $a$'s and the final $q$'s from the example. The $i,j$ entry of $R=Q^{T}A$ is row $i$ of $Q^{T}$ times column $j$ of $A$. The dot products $q_{i}^{T}a_{j}$ go into $R$. Then $A=QR$:

$$
A=\begin{bmatrix}1&2&3\\-1&0&-3\\0&-2&3\end{bmatrix}=\begin{bmatrix}1/\sqrt{2}&1/\sqrt{6}&1/\sqrt{3}\\-1/\sqrt{2}&1/\sqrt{6}&1/\sqrt{3}\\0&-2/\sqrt{6}&1/\sqrt{3}\end{bmatrix}\begin{bmatrix}\sqrt{2}&\sqrt{2}&\sqrt{18}\\\mathbf{0}&\sqrt{6}&-\sqrt{6}\\\mathbf{0}&\mathbf{0}&\sqrt{3}\end{bmatrix}=QR.
$$

Look closely at $Q$ and $R$. The lengths of $A$, $B$, $C$ are $\sqrt{2}$, $\sqrt{6}$, $\sqrt{3}$ on the diagonal of $R$. The columns of $Q$ are orthonormal. Because of the square roots, $QR$ might look harder than $LU$. Both factorizations are absolutely central to calculations in linear algebra.

Any $m$ by $n$ matrix $A$ with independent columns can be factored into $A=QR$. The $m$ by $n$ matrix $Q$ has orthonormal columns, and the square matrix $R$ is upper triangular with positive diagonal. We must not forget why this is useful for least squares:

$$
$A^{\text{T}}A=(QR)^{\text{T}}QR=R^{\text{T}}Q^{\text{T}}QR=R^{\text{T}}R.$ Then $A^{\text{T}}A\widehat{x}=A^{\text{T}}b$ simplifies to
$$

$$
$R^{\mathrm{T}}R\widehat{\boldsymbol{x}}=R^{\mathrm{T}}Q^{\mathrm{T}}\boldsymbol{b}.$ Finally $R\widehat{\boldsymbol{x}}=Q^{\mathrm{T}}\boldsymbol{b}$ with triangular $R$.
$$

<!-- page 194 -->

$$
\text{Least squares }R^{\mathrm{T}}R\widehat{\boldsymbol{x}}=R^{\mathrm{T}}Q^{\mathrm{T}}\boldsymbol{b}\text{ or }R\widehat{\boldsymbol{x}}=Q^{\mathrm{T}}\boldsymbol{b}\text{ or }\widehat{\boldsymbol{x}}=R^{-1}Q^{\mathrm{T}}\boldsymbol{b}\tag{10}
$$

Instead of solving $A\boldsymbol{x}=\boldsymbol{b}$, which is impossible, we solve $R\widehat{\boldsymbol{x}}=Q^{\mathrm{T}}\boldsymbol{b}$ by back substitution—which is very fast. The real cost is the $mn^{2}$ multiplications for Gram-Schmidt, which are needed to construct the orthogonal $Q$ and the triangular $R$ with $A=QR$.

Below is an informal code. It executes equations (11) for $j=1$ then $j=2$ and eventually $j=n$. The important lines 4-5 subtract from $v=a_{j}$ its projection onto each $q_{i},i<j$. The last line of that code normalizes $v$ (divides by $r_{jj}=||v||$) to get the unit vector $q_{j}$:

$$
\boldsymbol{r}_{\boldsymbol{k}\boldsymbol{j}}=\sum_{i=1}^{m}q_{ik}v_{ij}\quad\text{and}\quad\boldsymbol{v}_{\boldsymbol{i}\boldsymbol{j}}=v_{ij}-q_{ik}r_{kj}\quad\text{and}\quad\boldsymbol{r}_{\boldsymbol{j}\boldsymbol{j}}=\left(\sum_{i=1}^{m}v_{ij}^{2}\right)^{1/2}\quad\text{and}\quad\boldsymbol{q}_{\boldsymbol{i}\boldsymbol{j}}=\frac{v_{ij}}{r_{jj}}.\tag{11}
$$

Starting from $a,b,c=a_{1},a_{2},a_{3}$ this code will construct $q_{1}$, then $B$, $q_{2}$, then $C$, $q_{3}$:

$$
\boldsymbol{q}_{1}=\boldsymbol{a}_{1}/\|\boldsymbol{a}_{1}\|\qquad\boldsymbol{B}=\boldsymbol{a}_{2}-(\boldsymbol{q}_{1}^{\mathrm{T}}\boldsymbol{a}_{2})\boldsymbol{q}_{1}\qquad\boldsymbol{q}_{2}=\boldsymbol{B}/\|\boldsymbol{B}\|
$$

$$
\boldsymbol{C}^{*}=\boldsymbol{a}_{3}-(\boldsymbol{q}_{1}^{\mathrm{T}}\boldsymbol{a}_{3})\boldsymbol{q}_{1}\quad\boldsymbol{C}=\boldsymbol{C}^{*}-(\boldsymbol{q}_{2}^{\mathrm{T}}\boldsymbol{C}^{*})\boldsymbol{q}_{2}\quad\boldsymbol{q}_{3}=\boldsymbol{C}/\|\boldsymbol{C}\|
$$

Equation (11) subtracts one projection at a time as in $C^{*}$ and $C$. That change is called modified Gram-Schmidt. This code is numerically more stable than equation (8) which subtracts all projections at once. We are using MATLAB notation.

```
for $j = 1: n$ % modified Gram-Schmidt in $n$ loops
$v = A(:, j);$ % $v$ begins as column $j$ of the original $A$
for $i = 1: j-1$ % columns $q_1$ to $q_{j-1}$ are already settled in $Q$
$R(i, j) = Q(:, i)' * v;$ % compute $R_{ij} = q_i^T a_j$ which is $q_i^T v$
$v = v - R(i, j) * Q(:, i);$ % subtract the projection $(q_i^T v)q_i$
end % $v$ is now perpendicular to all of $q_1, \dots, q_{j-1}$
$R(j, j) = \text{norm}(v);$ % the diagonal entries $R_{jj}$ in $R$ are lengths
$Q(:, j) = v / R(j, j);$ % divide $v$ by its length to get the next $q_j$
end % for $j = 1: n$ produces all of the $q_j$
```

To recover column $j$ of $A$, undo the last step and the middle steps of the code:

$$
R(j,j)\boldsymbol{q}_{j}=(\boldsymbol{v}\minus\text{its projections})=.\text{(column }j\text{ of }A)-\sum_{i=1}^{j-1}R(i,j)\boldsymbol{q}_{i}.\tag{12}
$$

Moving the sum to the far left, equation (12) is column j in the multiplication QR = A.

<!-- page 195 -->

Confession Good software like LAPACK, used in good systems like MATLAB and Julia and Python, might not use this Gram-Schmidt code. There is now another way. “Householder reflections” act on $A$ to produce the upper triangular $R$. This happens one column at a time in the same way that elimination produces the upper triangular $U$ in $LU$.
If $A$ is tridiagonal we can simplify even more to use 2 by 2 rotations. The result is always $A=QR$ and the MATLAB command to orthogonalize $A$ is $[Q,R]=qr(A)$. Gram-Schmidt is still the good process to understand, and the most stable codes look for and use the largest vector $a_{j}$ at each new step.

# REVIEW OF THE KEY IDEAS

1. If the orthonormal vectors $\boldsymbol{q}_{1},\ldots,\boldsymbol{q}_{n}$ are the columns of $Q$, then $\boldsymbol{q}_{i}^{\mathrm{T}}\boldsymbol{q}_{j}=0$ and $\boldsymbol{q}_{i}^{\mathrm{T}}\boldsymbol{q}_{i}=1$ translate into the matrix multiplication $Q^{\mathrm{T}}Q=I$.

2. If $Q$ is square (an orthogonal matrix) then $Q^{\mathrm{T}}=Q^{-1}$: transpose = inverse.

3. The length of $Qx$ equals the length of $x$: $\|Qx\|=\|x\|$.

4. The projection onto the column space of $Q$ spanned by the $q$'s is $P=QQ^{T}$.

5. If $Q$ is square then $P=QQ^{\mathrm{T}}=I$ and every $b=q_{1}(q_{1}^{\mathrm{T}}b)+\cdots+q_{n}(q_{n}^{\mathrm{T}}b)$.

6. Gram-Schmidt produces orthonormal vectors $q_{1},q_{2},q_{3}$ from independent $a,b,c$. In matrix form this is the factorization $A=(orthogonalQ)(triangularR)$.

# WORKED EXAMPLES

4.4 A Add two more columns with all entries 1 or -1, so the columns of this 4 by 4 “Hadamard matrix” are orthogonal. How do you turn $H_{4}$ into an orthogonal matrix Q?

$$
H_{2}=\begin{bmatrix}1&1\\1&-1\end{bmatrix}\qquad H_{4}=\begin{bmatrix}1&1&x&x\\1&-1&x&x\\1&1&x&x\\1&-1&x&x\end{bmatrix}\qquad\text{and}\qquad Q_{4}=\begin{bmatrix}\end{bmatrix}
$$

The block matrix $H_{8}=\begin{bmatrix}H_{4}&H_{4}\\H_{4}&-H_{4}\end{bmatrix}$ is the next Hadamard matrix with 1's and -1's. What is the product $H_{8}^{\mathrm{T}}H_{8}$?

The projection of $\boldsymbol{b}=(6,0,0,2)$ onto the first column of $H_{4}$ is $\boldsymbol{p}_{1}=(2,2,2,2)$. The projection onto the second column is $\boldsymbol{p}_{2}=(1,-1,1,-1)$. What is the projection $\boldsymbol{p}_{1,2}$ of $\boldsymbol{b}$ onto the 2-dimensional space spanned by the first two columns?

<!-- page 196 -->

Solution $H_{4}$ can be built from $H_{2}$ just as $H_{8}$ is built from $H_{4}$:

$$
H_{4}=\begin{bmatrix}H_{2}&H_{2}\\H_{2}&-H_{2}\end{bmatrix}=\begin{bmatrix}1&1&1&1\\1&-1&1&-1\\1&1&-1&-1\\1&-1&-1&1\end{bmatrix}\text{ has orthogonal columns.}
$$

Then $Q=H/2$ has orthonormal columns. Dividing by 2 gives unit vectors in $Q$. A 5 by 5 Hadamard matrix is impossible because the dot product of columns would have five 1's and/or -1's and could not add to zero. $H_{8}$ has orthogonal columns of length $\sqrt{8}$.

$$
H_{8}^{\text{T}}H_{8}=\begin{bmatrix}H^{\text{T}}&H^{\text{T}}\\H^{\text{T}}&-H^{\text{T}}\end{bmatrix}\begin{bmatrix}H&H\\H&-H\end{bmatrix}=\begin{bmatrix}2H^{\text{T}}H&0\\0&2H^{\text{T}}H\end{bmatrix}=\begin{bmatrix}8I&0\\0&8I\end{bmatrix}\cdot Q_{8}=\frac{H_{8}}{\sqrt{8}}
$$

4.4 B What is the key point of orthogonal columns? Answer: $Q^{T}Q$ is diagonal and easy to invert. We can project onto lines and just add. The axes are orthogonal.

# Orthogonal Matrices $Q$ and Orthogonal Projections $P$

A has n independent columns in $\mathbf{R}^{m}$

$$
(m\times n)\quad\boldsymbol{A}=\begin{bmatrix}a_{1}&\cdots&a_{n}\end{bmatrix}
$$

$A^{T}A$ is symmetric and invertible

Projection matrix $P$ onto the column space

$$
P=A(A^{\text{T}}A)^{-1}A^{\text{T}}
$$

Least squares solution to Ax = b

$$
A^{\text{T}}A\widehat{x}=A^{\text{T}}b
$$

Gram-Schmidt orthogonalization

$$
A=QR
$$

$$
\left[\begin{array}{c c c c}{\boldsymbol{a}}_{1}&{\cdot}&{\cdot}&{\boldsymbol{a}}_{n}\\&&&\\&&&\end{array}\right]=\left[\begin{array}{c c c c}{\boldsymbol{q}}_{1}&{\cdot}\\&&&\\&&&\end{array}\right]
$$

Pseudoinverse $A^{+}$ of $A=QR$

$$
A^{+}=R^{+}Q^{+}=R^{-1}Q^{\mathrm{T}}
$$

Pseudoinverse $A^{+}$ of $A=CR$ in 4.5

Q has $n$ orthonormal columns in $\mathbf{R}^{m}$

$$
Q=\begin{bmatrix}q_{1}&\cdots&q_{n}\end{bmatrix}
$$

$$
Q^{\mathrm{T}}Q=I
$$

$$
Pb=nearestpointtob
$$

$$
P=QQ^{\text{T}}
$$

$$
Least squares solution to Qx=b
$$

$$
\widehat{\boldsymbol{x}}=\boldsymbol{Q}^{\mathrm{T}}\boldsymbol{b}
$$

Independent columns $a_{j}$
Orthonormal columns $q_{j}$

$$
\boldsymbol{q}_{n}\left]\left[\begin{array}{c c c c}\boldsymbol{r_{11}}&\boldsymbol{r_{12}}&\cdot&\boldsymbol{r_{1n}}\\0&\boldsymbol{r_{22}}&\cdot&\boldsymbol{r_{2n}}\\0&0&\cdot&\cdot\\0&0&0&\boldsymbol{r_{nn}}\end{array}\right]
$$

Pseudoinverse $Q^{+}$ of $Q$

$$
Q^{+}=Q^{\mathrm{T}}
$$

$$
A^{+}=R^{+}C^{+}=R^{\mathrm{T}}(C^{\mathrm{T}}AR^{\mathrm{T}})^{-1}C^{\mathrm{T}}
$$

<!-- page 197 -->

# Problem Set 4.4

# Problems 1–12 are about orthogonal vectors and orthogonal matrices.

1 Are these pairs of vectors orthonormal or only orthogonal or only independent?

(a)$\begin{bmatrix}1\\0\end{bmatrix}$ and $\begin{bmatrix}-1\\1\end{bmatrix}$

(b)

$\begin{bmatrix}.6\\.8\end{bmatrix}$ and $\begin{bmatrix}.4\\-.3\end{bmatrix}$

(c)

$\begin{bmatrix}\cos\theta\\\sin\theta\end{bmatrix}\text{ and }\begin{bmatrix}-\sin\theta\\\cos\theta\end{bmatrix}.$

Change the second vector when necessary to produce orthonormal vectors.

2 The vectors $(2,2,-1)$ and $(-1,2,2)$ are orthogonal. Divide them by their lengths to find orthonormal vectors $q_{1}$ and $q_{2}$. Put those into the columns of $Q$ and multiply $Q^{T}Q$ and $QQ^{T}$.

3 (a) If $A$ has three orthogonal columns each of length 4, what is $A^{T}A$?
(b) If $A$ has three orthogonal columns of lengths 1, 2, 3, what is $A^{T}A$?

4 Give an example of each of the following:

(b) Two orthogonal vectors that are not linearly independent.

(c) An orthonormal basis for $\mathbf{R}^{3}$, including the vector $q_{1}=(1,1,1)/\sqrt{3}$.

5 Find two orthogonal vectors in the plane $x+y+2z=0$. Make them orthonormal.

6 If $Q_{1}$ and $Q_{2}$ are orthogonal matrices, show that their product $Q_{1}Q_{2}$ is also an orthogonal matrix. (Use $Q^{T}Q=I$.)

7 If $Q$ has orthonormal columns, what is the least squares solution $\widehat{\boldsymbol{x}}$ to $Q\boldsymbol{x}=\boldsymbol{b}$?

8 If $q_{1}$ and $q_{2}$ are orthonormal vectors in $\mathbf{R}^{5}$, what combination _____ $q_{1}$ + _____ $q_{2}$ is closest to a given vector $b$?

9 (a) Compute $P=QQ^{T}$ when $q_{1}=(.8,.6,0)$ and $q_{2}=(-.6,.8,0)$. Verify that $P^{2}=P$.

(b) Prove that always $(QQ^{\mathrm{T}})^{2}=QQ^{\mathrm{T}}$ by using $Q^{\mathrm{T}}Q=I$. Then $P=QQ^{\mathrm{T}}$ is the projection matrix onto the column space of $Q$.

10 Orthonormal vectors are automatically linearly independent.

(a) Vector proof: When $c_{1}q_{1}+c_{2}q_{2}+c_{3}q_{3}=0$, what dot product leads to $c_{1}=0$?
Similarly $c_{2}=0$ and $c_{3}=0$. Thus the $q$'s are independent.

(b) Matrix proof: Show that $Qx=0$ leads to $x=0$. Since $Q$ may be rectangular, you can use $Q^{T}$ but not $Q^{-1}$.

11 (a) Gram-Schmidt: Find orthonormal vectors $q_{1}$ and $q_{2}$ in the plane spanned by $a=(1,3,4,5,7)$ and $b=(-6,6,8,0,8)$.
(b) Which vector in this plane is closest to $(1,0,0,0,0)$?

<!-- page 198 -->

12 If $\boldsymbol{a}_{1},\boldsymbol{a}_{2},\boldsymbol{a}_{3}$ is an orthogonal basis for $\mathbf{R}^{3}$, show that $x_{1}=\boldsymbol{a}_{1}^{\mathrm{T}}\boldsymbol{b}/\boldsymbol{a}_{1}^{\mathrm{T}}\boldsymbol{a}_{1}$.

$$
\boldsymbol{b}=x_{1}\boldsymbol{a}_{1}+x_{2}\boldsymbol{a}_{2}+x_{3}\boldsymbol{a}_{3}\quad\text{or}\quad\left[\boldsymbol{a}_{1}\quad\boldsymbol{a}_{2}\quad\boldsymbol{a}_{3}\right]\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\boldsymbol{b}.
$$

What multiple of $a=\begin{bmatrix}1\\1\end{bmatrix}$ should be subtracted from $b=\begin{bmatrix}4\\0\end{bmatrix}$ to make the result $B$ orthogonal to $a$ ? Sketch a figure to show $a$, $b$, and $B$.

14 Complete the Gram-Schmidt process in Problem 13 by computing $q_{1}=a/\|a\|$ and $q_{2}=B/\|B\|$ and factoring into QR:

$$
\begin{bmatrix}1&4\\1&0\end{bmatrix}=\begin{bmatrix}\boldsymbol{q}_{1}&\boldsymbol{q}_{2}\end{bmatrix}\begin{bmatrix}\|\boldsymbol{a}\|&?\\0&\|\boldsymbol{B}\|\end{bmatrix}.
$$

(a) Find orthonormal vectors $q_{1},q_{2},q_{3}$ such that $q_{1},q_{2}$ span the column space of

$$
A=\begin{bmatrix}1&1\\2&-1\\-2&4\end{bmatrix}.
$$

6 What multiple of $a=(4,5,2,2)$ is closest to $b=(1,2,0,0)$? Find orthonormal vectors $q_{1}$ and $q_{2}$ in the plane of $a$ and $b$.

17 Find the projection of $b$ onto the line through $a$:

$$
\boldsymbol{a}=\begin{bmatrix}1\\1\\1\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}1\\3\\5\end{bmatrix}\quad\text{and}\quad\boldsymbol{p}=?\quad\text{and}\quad\boldsymbol{e}=\boldsymbol{b}-\boldsymbol{p}=?
$$

Compute the orthonormal vectors $q_{1}=a/\|a\|$ and $q_{2}=e/\|e\|$.

18 (Recommended) Find orthogonal vectors $A,B,C$ by Gram-Schmidt from $a,b,c$:

$$
\boldsymbol{a}=(1,-1,0,0)\quad\boldsymbol{b}=(0,1,-1,0)\quad\boldsymbol{c}=(0,0,1,-1).
$$

A, B, C and a, b, c are bases for the vectors perpendicular to d = (1, 1, 1, 1).

If $A=QR$ then $A^{\mathrm{T}}A=R^{\mathrm{T}}R=$ _____ triangular times _____ triangular. Gram-Schmidt on $A$ corresponds to elimination on $A^{\mathrm{T}}A$. The pivots for $A^{\mathrm{T}}A$ must be the squares of diagonal entries of $R$. Find $Q$ and $R$ by Gram-Schmidt for this $A$:

$$
A=\begin{bmatrix}-1&1\\2&1\\2&4\end{bmatrix}\quad\text{and}\quad A^{\text{T}}A=\begin{bmatrix}9&9\\9&18\end{bmatrix}=\begin{bmatrix}1&0\\1&1\end{bmatrix}\begin{bmatrix}9&\\&9\end{bmatrix}\begin{bmatrix}1&1\\0&1\end{bmatrix}.
$$

20 True or false (give an example in either case):

(a) $Q^{-1}$ is an orthogonal matrix when $Q$ is an orthogonal matrix.

(b) If $Q$ (3 by 2) has orthonormal columns then $\|Qx\|$ always equals $\|x\|$.

<!-- page 199 -->

21 Find an orthonormal basis for the column space of $A$ and project $b$ onto $C(A)$.

$$
A=\begin{bmatrix}1&-2\\1&0\\1&1\\1&3\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}-4\\-3\\3\\0\end{bmatrix}.
$$

22 Find orthogonal vectors A, B, C by Gram-Schmidt from

$$
\boldsymbol{a}=\begin{bmatrix}1\\1\\2\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}1\\-1\\0\end{bmatrix}\quad\text{and}\quad\boldsymbol{c}=\begin{bmatrix}1\\0\\4\end{bmatrix}.
$$

23 Find $q_{1},q_{2},q_{3}$ (orthonormal) as combinations of $a,b,c$ (independent columns). Then write $A$ as $QR$:

$$
A=\begin{bmatrix}1&2&4\\0&0&5\\0&3&6\end{bmatrix}.
$$

24 (a) Find a basis for the subspace $S$ in $\mathbf{R}^{4}$ spanned by all solutions of

$$
x_{1}+x_{2}+x_{3}-x_{4}=0.
$$

(b) Find a basis for the orthogonal complement $S^{\perp}$.

(c) Find $\boldsymbol{b}_{1}$ in $S$ and $\boldsymbol{b}_{2}$ in $S^{\perp}$ so that $\boldsymbol{b}_{1}+\boldsymbol{b}_{2}=\boldsymbol{b}=(1,1,1,1)$.

25 If $ad-bc>0$, the entries in $A=QR$ are

$$
\begin{bmatrix}a&b\\c&d\end{bmatrix}=\frac{\begin{bmatrix}a&-c\\c&a\end{bmatrix}}{\sqrt{a^{2}+c^{2}}}\frac{\begin{bmatrix}a^{2}+c^{2}&ab+cd\\0&ad-bc\end{bmatrix}}{\sqrt{a^{2}+c^{2}}}.
$$

Write $A=QR$ when $a,b,c,d=2,1,1,1$ and also $1,1,1,1$. Which entry of $R$ becomes zero when the columns are dependent and Gram-Schmidt breaks down?

Problems 26–29 use the QR code in equation (11). It executes Gram-Schmidt.

26 Show why $C$ (found via $C^{*}$ in the steps after (11)) is equal to $C$ in equation (8).
27 Equation (8) subtracts from $c$ its components along $A$ and $B$. Why not subtract the components along $a$ and along $b$?
28 Where are the $mn^{2}$ multiplications in equation (11)?
29 Apply the MATLAB qr code to $a=(2,2,-1)$, $b=(0,-3,3)$, $c=(1,0,0)$. What are the $q$'s?
30

<!-- page 200 -->

# Problems 30–35 involve orthogonal matrices that are special.

30 The first four wavelets are in the columns of this wavelet matrix $W$:

$$
W=\frac{1}{2}\begin{bmatrix}1&1&\sqrt{2}&0\\1&1&-\sqrt{2}&0\\1&-1&0&\sqrt{2}\\1&-1&0&-\sqrt{2}\end{bmatrix}.
$$

What is special about the columns? Find the inverse wavelet transform $W^{-1}$.

31 Choose c so that Q is an orthogonal matrix :

$$
Q=c\begin{bmatrix}1&-1&-1&-1\\-1&1&-1&-1\\-1&-1&1&-1\\-1&-1&-1&1\end{bmatrix}.
$$

Project $\boldsymbol{b}=(1,1,1,1)$ onto the first column. Then project $\boldsymbol{b}$ onto the plane of the first two columns.

32 If $u$ is a unit vector, then $Q=I-2uu^{\mathrm{T}}$ is a reflection matrix (Example 3). Find $Q_{1}$ from $u=(0,1)$ and $Q_{2}$ from $u=(0,\sqrt{2}/2,\sqrt{2}/2)$. Draw the reflections when $Q_{1}$ and $Q_{2}$ multiply the vectors $(1,2)$ and $(1,1,1)$.

33 Find all matrices that are both orthogonal and lower triangular.

34 $Q=I-2uu^{\mathrm{T}}$ is a reflection matrix when $u^{\mathrm{T}}u=1$. Two reflections give $Q^{2}=I$.

(a) Show that $Qu=-u$. The mirror is perpendicular to u.

(b) Find $Qv$ when $u^{\mathrm{T}}v=0$. The mirror contains $v$. It reflects to itself.

# Challenge Problems

35 (MATLAB) Factor $[Q,R]=\mathbf{qr}(A)$ for $A=\mathbf{eye}(4)-\mathbf{diag}([1\ 1\ 1],-1)$. You are orthogonalizing the columns $(1,-1,0,0)$ and $(0,1,-1,0)$ and $(0,0,1,-1)$ and $(0,0,0,1)$ of $A$. Can you scale the orthogonal columns of $Q$ to get nice integer components?

36 If $A$ is $m$ by $n$ with rank $n$, $\mathbf{qr}(A)$ produces a square $Q$ and zeros below $R$:

The factors from MATLAB are $(m\text{ by }m)(m\text{ by }n)$ $A=[Q_{1}\ Q_{2}]\begin{bmatrix}R\\0\end{bmatrix}$.

The $n$ columns of $Q_{1}$ are an orthonormal basis for which fundamental subspace? The $m-n$ columns of $Q_{2}$ are an orthonormal basis for which fundamental subspace?

37 We know that $P=QQ^{T}$ is the projection onto the column space of $Q(m$ by $n)$. Now add another column $a$ to produce $A=[Q\ a]$. Gram-Schmidt replaces $a$ by what vector $q$? Start with $a$, subtract ___, divide by _____ to find $q$.

<!-- page 201 -->

# 4.5 The Pseudoinverse of a Matrix

$$
Rank\quad r=m=n=2
$$

$$
I=\left[\begin{array}{l l}{\mathbf{1}}&{0}\\ {0}&{\mathbf{1}}\end{array}\right]
$$

$$
(I)(I)=I
$$

$$
r=m<n=3
$$

$$
I_{L}=\left[\begin{array}{c c c}{\mathbf{1}}&{0}&{0}\\ {0}&{\mathbf{1}}&{0}\end{array}\right]
$$

$$
r=n<m=3
$$

$$
I_{R}=\begin{bmatrix}1&0\\0&1\\0&0\end{bmatrix}
$$

$$
(I_{L})(I_{R})=I
$$

$$
(I_{R})(I_{L})\neq I
$$

Only the first matrix $I$ is truly invertible. $I_{L}$ and $I_{R}$ have one-sided inverses but not true inverses. Every matrix $A$ has a pseudoinverse $A^{+}$. That word includes inverses and left inverses and right inverses. We will start with a summary of one-sided inverses.

A has independent columns

A can be tall and thin: rank $r=n$

A has a right inverse : $AA^{+}=I$
A has independent rows
A can be short and wide : rank $r=m$
Ax=b has 1 solution or many solutions
The left nullspace $\mathbf{N}(A^{T})=\text{zero vector}$
$AA^{T}$ is $m\times m$ and invertible
The right inverse is $A^{+}=A^{T}(AA^{T})^{-1}$

The left column with $A^{+}A=I$ describes the matrices in this least squares chapter. The rank is $r=n<m$ and the $m$ equations $Ax=b$ may be unsolvable: too many equations. Then $\widehat{x}=A^{+}b$ is the vector that solves $A^{T}A\widehat{x}=A^{T}b$ and makes the error $e=b-A\widehat{x}$ as small as possible: this is least squares.

The right column with $AA^{+}=I$ describes the opposite problem. Now the rank is $r=m<n$ and $Ax=b$ has infinitely many solutions. In this case $x^{+}=A^{+}b$ is the minimum length solution to $Ax=b$. That solution is in the row space of $A$ and all other solutions $x=x^{+}+x_{n}$ have a nullspace component $x_{n}$—which increases the length.

What would you expect when the rank of $A$ has $r<m$ and $r<n$? There is no one-sided inverse. The pseudoinverse $A^{+}$ (chosen next) will give the best $x^{+}=A^{+}b$. That vector $x^{+}$ minimizes the error $\|Ax-b\|^{2}$. Also, among all the vectors $x=x^{+}+x_{\text{nullspace}}$ that give the same $Ax$ and same error, the vector $x^{+}$ has minimum length:

$x^{+}$ is the “minimum norm least squares solution” to $Ax=b$.

Among all the vectors that minimize $||Ax-b||^{2}$, $x^{+}=A^{+}b$ also minimizes $||x||^{2}$. Key idea: $x^{+}$ has nullspace component = 0. If A has dependent columns, we need $A^{+}$. So this section is optional but the topic fits here. $A^{+}$ is explained using the four fundamental subspaces. It can be computed from A = CR or A = QR or the SVD.

<!-- page 202 -->

# The Pseudoinverse $A^{+}$ ($n\times m$) of a Matrix $A$ ($m\times n$)

1. Every vector $y$ in $m$ dimensions has two perpendicular parts $y=b+z$

1. Every vector $y$ in $m$ dimensions has two perpendicular parts $y=b+z$
2. $b$ is in the column space of $A$ and $z$ is in the nullspace of $A^{T}:A^{T}z=0$ and $A^{+}z=0$
3. $Ax=b$ for one vector $x$ in the row space of $A$. Invert this part to find $A^{+}b=x$

The pseudoinverse of $A$ has $A^{+}b=x$ $A^{+}z=0$ $A^{+}y=A^{+}b+A^{+}z=x$

Here is the big picture for $A^{+}$. Notice that $A^{+}$ shares the same four subspaces as $A^{T}$. The difference is that $A^{+}A$ brings $x$ in the row space back to the same $x$. In fact $A^{+}A$ is exactly the $n$ by $n$ projection matrix $P_{\text{row}}$ onto the row space of $A$. And symmetrically, $AA^{+}$ is exactly the $m$ by $m$ projection matrix $P_{\text{column}}$ onto the column space of $A$. $A^{+}$ inverts $A$ when it can: column space to row space.

![](../images/742f3ba79c817cc95b1cc601.png)

*Figure 4.11: $b=Ax$ in the column space of $A$ goes back to $x=A+b$ in the row space.*

Any $y=b+z$ also goes back to $x=A+b$ because $A+z=0$. Then $(A+A)^{2}=A^{+}A$. $A^{+}$ was proposed by Moore and again by Penrose (who won the 2020 Nobel Prize in Physics). It is the matrix that produces symmetric projections $P_{Row}$ and $P_{column}$:

$P_{\text{row}}=A^{+}A=(A^{+}A)^{2}=(A^{+}A)^{\text{T}}$ $P_{\text{column}}=AA^{+}=(AA^{+})^{2}=(AA^{+})^{\text{T}}$

<!-- page 203 -->

Those tests for $A^{+}$ will be useful when we compute $A^{+}$ from $A=CR$ or $A=QR$.

Example 1 $A=\begin{bmatrix}2&0\\0&0\end{bmatrix}$ $y=\begin{bmatrix}y_{1}\\0\end{bmatrix}+\begin{bmatrix}0\\y_{2}\end{bmatrix}=b+z$ $A+\begin{bmatrix}1/2&0\\0&0\end{bmatrix}$

$$
\boldsymbol{b}=\left[\begin{array}{c}y_{1}\\0\end{array}\right]\text{ is in the column space of }A\quad Ax=\boldsymbol{b}\text{ is }\left[\begin{array}{cc}2&0\\0&0\end{array}\right]\left[\begin{array}{c}y_{1}/2\\0\end{array}\right]=\left[\begin{array}{c}y_{1}\\0\end{array}\right]
$$

$$
\mathbf{z}=\begin{bmatrix}0\\y_{2}\end{bmatrix}\text{ is in the nullspace of }A^{\text{T}}\qquad A^{\text{T}}\mathbf{z}=\mathbf{0}\text{ is }\begin{bmatrix}2&0\\0&0\end{bmatrix}\begin{bmatrix}0\\y_{2}\end{bmatrix}\quad=\begin{bmatrix}0\\0\end{bmatrix}
$$

$$
A+y=A+b+A+z=x+0=\begin{bmatrix}y_{1}/2\\0\end{bmatrix}.\text{ Then }A+=\begin{bmatrix}1/2&0\\0&0\end{bmatrix}\text{ and }A+A=\begin{bmatrix}1&0\\0&0\end{bmatrix}
$$

This extends to an easy and useful case: a diagonal matrix $D$, square or rectangular:

$$
\mathbf{The\ pseudoinverse\ of}\ D=\left[\begin{array}{ccc}2&0&0\\0&3&0\\0&0&0\end{array}\right]\ \mathbf{is}\ D^{+}=\left[\begin{array}{ccc}1/2&0&0\\0&1/3&0\\0&0&0\end{array}\right]
$$

We invert where we can. But 1/0 is taken to be zero! If the diagonal matrix $D$ has additional zero rows (or zero columns) then $D^{+}$ has additional zero columns (or zero rows).

That example extends from a diagonal $D$ to any matrix $A=BDC$, if $B$ and $C$ are invertible. Then $A^{+}$ will be $C^{-1}D^{+}B^{-1}$. Again, we can invert $B$ and $C$ but we can't invert the zeros in $D$. So $D^{+}$ replaces $D^{-1}$ and $A^{+}$ replaces $A^{-1}$.

The pseudoinverse of $A=\begin{bmatrix}1\\1\end{bmatrix}$ is its left inverse $A^{+}=\frac{1}{2}\begin{bmatrix}1&1\end{bmatrix}$

The pseudoinverse of $A=\begin{bmatrix}1&1\end{bmatrix}$ is its right inverse $A^{+}=\frac{1}{2}\begin{bmatrix}1\\1\end{bmatrix}$

Many matrices don't have an inverse matrix $A^{-1}$ with $A^{-1}A=I$ and $AA^{-1}=I$. That honor is limited to square matrices with independent columns and independent rows. For a true $A^{-1}$, only the zero vector is in the nullspace of $A$ and the nullspace of $A^{T}$.

This chapter worked with tall thin matrices ($m>n$) with independent columns. The matrix has rank $r=n$. The zero vector is alone in the nullspace $\mathbf{N}(A)$. Then $A^{\mathrm{T}}A$ is invertible ($n$ by $n$). In this case $A^{+}=(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}$ is a left-inverse of $A$.

We have $A^{+}A=(A^{\mathrm{T}}A)^{-1}A^{\mathrm{T}}A=I$ but we do not have $AA^{+}=I$. (1)

The next possibility is a short wide matrix ($m<n$) with independent rows. The rank of $A$ is $m$ and the zero vector is alone in the left nullspace $\mathbf{N}(A^{\mathrm{T}})$. Then $AA^{\mathrm{T}}$ is invertible ($m$ by $m$). In this case $A^{+}=A^{\mathrm{T}}(AA^{\mathrm{T}})^{-1}$ is a right-inverse of $A$.

Now we have $AA^{+}=AA^{T}(AA^{T})^{-1}=I$ but we do not have $A^{+}A=I$. (2)

<!-- page 204 -->

# The Important Action of A is Row Space to Column Space

Here is an important point about the row space and column space of any matrix $A$. We know that they have the same dimension $r$ (the rank). That is part of the important point but not all of it. The other part is that two vectors $x$ and $X$ in the row space cannot go to the same vector $Ax=AX$ in the column space. Every vector $b=Ax$ in the column space comes from one and only one vector $x$ in the row space: Then $A^{+}b=x$.

We can easily prove that useful fact. Suppose $Ax=b$ and also $AX=b$ with $x$ and $X$ both in the row space. Then the difference $x-X$ is in the nullspace of $A$, because $A(x-X)=b-b=0$. But $x-X$ is also in the row space (subtraction leaves us in the space). Since the nullspace is always orthogonal to the row space, $x-X$ in both spaces is orthogonal to itself. Then $x-X$ must be the zero vector.

We can express the same idea in other nice ways. Suppose the vectors $x_{1}$ to $x_{r}$ are a basis for the row space of $A$. Then the vectors $Ax_{1}$ to $Ax_{r}$ are a basis for the column space of $A$. It helps that both spaces have dimension $r$—the great fact from Chapter 1. Actually the neat factorization $A=CR$ that we learned in Chapter 1 (and completed in Chapter 3 by elimination) will now pay off. $A=CR$ tells us the pseudoinverse $A^{+}$.

The matrix $C$ is $m$ by $r$ with $r$ independent columns coming directly from $A$. $R$ is $r$ by $n$ with $r$ independent rows coming from the reduced echelon form of $A$. Those led us to $A=CR$. Their pseudoinverses now lead us to $A^{+}=R^{+}C^{+}$.

# The Pseudoinverse $A^{+}=R^{+}C^{+}$ of $A=CR$

At this point we use the one-sided inverses of $C$ and $R$. Again, $C$ has $r$ independent columns and $R$ has $r$ independent rows. Then $C^{\mathrm{T}}C$ and $RR^{\mathrm{T}}$ are invertible $r$ by $r$ matrices. The pseudoinverses of $C$ and $R$ are one-sided inverses: $C^{+}C=I$ and $RR^{+}=I$.

$$
C^{+}=(C^{\mathrm{T}}C)^{-1}C^{\mathrm{T}}\quad\text{and}\quad R^{+}=R^{\mathrm{T}}(RR^{\mathrm{T}})^{-1}.\tag{3}
$$

By good fortune that left inverse of $C$ and right inverse of $R$ are in the order $R+C+I$ to tell us the pseudoinverse of $A=CR$. This is the key fact ! But see Problem 10.

$$
\begin{array}{r l r}&{\mathbf{Pseudoinverse}}&A^{+}=R^{+}C^{+}=R^{\mathrm{T}}(RR^{\mathrm{T}})^{-1}(C^{\mathrm{T}}C)^{-1}C^{\mathrm{T}}=\\&&R^{\mathrm{T}}(C^{\mathrm{T}}CRR^{\mathrm{T}})^{-1}C^{\mathrm{T}}=R^{\mathrm{T}}(C^{\mathrm{T}}AR^{\mathrm{T}})^{-1}C^{\mathrm{T}}\end{array}\tag{4}
$$

We feel bound to give outline proofs for these various facts that fit together so well. The key points are that $C^{T}C$ and $RR^{T}$ are invertible when $C$ has independent columns and $R$ has independent rows. Here we give examples that apply formula (4) for $A^{+}$.

That discussion will continue on this book's website math.mit.edu/linearalgebra.

<!-- page 205 -->

Remark We have explained $A^{+}$ based on the four fundamental subspaces of $A$. Moore and Penrose took a different approach. Penrose required these four conditions on the matrix $A^{+}$—and those conditions identify the same pseudoinverse:

$$
\boldsymbol{A}\boldsymbol{A}^{+}\boldsymbol{A}=\boldsymbol{A}\quad\boldsymbol{A}^{+}\boldsymbol{A}\boldsymbol{A}^{+}=\boldsymbol{A}^{+}\quad(\boldsymbol{A}^{+}\boldsymbol{A})^{T}=\boldsymbol{A}^{+}\boldsymbol{A}\quad(\boldsymbol{A}\boldsymbol{A}^{+})^{T}=\boldsymbol{A}\boldsymbol{A}^{+}\tag{5}
$$

Then $A^{+}A$ and $AA^{+}$ are projections onto the row space and column space of A.

Remark A lot of effort goes into choosing basis vectors with specially good properties. Among the very best properties is orthogonality: the basis vectors are perpendicular. The main point of Chapter 7 will be finding the famous “singular vectors” of $A$. Those are orthogonal unit vectors $v_{1}$ to $v_{r}$ in the row space and $Av_{1}$ to $Av_{r}$ are orthogonal in the column space. In applied linear algebra, that is perfection!

The same $A^{+}$ comes from $A=CR$ and $A=QR$ and the SVD: $A=U\Sigma V^{T}$.

# Example of $A^{+}$ from $A=IncidenceMatrixofaGraph$

The $m$ by $n$ incidence matrix in Section 3.5 has a row for every edge in the graph and a column for every node. The $i$th row has two nonzeros, $-1$ and $1$, to identify the leaving node and entering node for the $i$th edge. Flows can go with or against the arrows, which just set a positive direction on each edge.

![](../images/a969892f0642d750af65c1c8.png)

![](../images/f80b319b5ac5178558ccc5c0.png)

$$
A=\begin{bmatrix}-1&1&0&0\\-1&0&1&0\\0&-1&1&0\\-1&0&0&1\\0&-1&0&1\end{bmatrix}\begin{array}{c}\text{edge }a\\b\\c\\d\\e\end{array}
$$

This matrix $A$ has $m=5,n=4$ and rank $r=3$. Its first three columns are independent:

$$
A=CR=\left[\begin{array}{r r r}{-1}&{1}&{0}\\ {-1}&{0}&{1}\\ {0}&{-1}&{1}\\ {-1}&{0}&{0}\\ {0}&{-1}&{0}\end{array}\right]\left[\begin{array}{r r r}{\mathbf{1}}&{0}&{0}&{-\mathbf{1}}\\ {0}&{\mathbf{1}}&{0}&{-\mathbf{1}}\\ {0}&{0}&{\mathbf{1}}&{-\mathbf{1}}\end{array}\right]\tag{6}
$$

<!-- page 206 -->

Recall the basic facts about linear equations $Ax=b$. There is a solution when $b$ is a combination of the columns of $A$. The minimum norm solution $x_{0}$ is the only solution in the row space of $A$ (so $x_{0}$ is a combination of the rows). Other solutions $x=x_{0}+x_{n}$ with larger norm $\|x\|^{2}=\|x_{0}\|^{2}+\|x_{n}\|^{2}$ include a nullspace part with $Ax_{n}=0$.

Every $A$ is invertible from its row space to its column space : dimension $r$ to $r$.

<table><tr><td>$x_{0}$ in row space of A</td><td>$Ax_{0}=b_{0}$</td><td>$A+b_{0}=x_{0}$</td><td>$b_{0}$ in column space of A</td></tr><tr><td>$x_{n}$ in nullspace of A</td><td>$Ax_{n}=0$</td><td>$A+b_{n}=0$</td><td>$b_{n}$ in nullspace of $A^{T}$</td></tr></table>

```
$x_{0}$ in row space of $A$ $\xrightarrow{A x_0 = b_0}$ $\xleftarrow{A+b_0=x_0}$ $b_{0}$ in column space of $A$
$x_{n}$ in nullspace of $A$ $\xrightarrow{A x_n = 0}$ $\xleftarrow{A+b_n=0}$ $b_{n}$ in nullspace of $A^{\text{T}}$
```

How to compute $A^{+}$? The recommended formula is $A^{+}=V\Sigma^{+}U^{T}$ from the singular value decomposition $A=U\Sigma V^{T}$. Here $U$ and $V$ are square orthogonal matrices with $U^{-1}=U^{T}=U^{+}$ and $V^{-1}=V^{T}=V^{+}$. The $m$ by $n$ diagonal matrix $\Sigma$ has an $n$ by $m$ diagonal pseudoinverse $\Sigma^{+}$ (replace each $\sigma_{i}>0$ in $\Sigma$ by $1/\sigma_{i}$ in $\Sigma^{+}$). Each diagonal zero in $\Sigma$ remains a diagonal zero in $\Sigma^{+}$.

When $A$ is a small matrix of integers (like the incidence matrix), there is another way to compute $A^{+}$. Instead of the SVD, formula (6) showed $A=CR$. Then $A^{+}=R^{+}C^{+}$ in (4) involves fractions but not irrational numbers (those come from the SVD).

$$
PseudoinverseofA=CR\qquad A^{+}=R^{T}(C^{T}AR^{T})^{-1}C^{T}\tag{7}
$$

$A^{+}$ and $A^{T}$ have the same row space and the same column space. The difference is: $A^{+}A$ is a symmetric projection matrix onto that row space. We can check the four Penrose conditions in equation (5), and we can check $(A^{+}A)^{2}=A^{+}A$ from (7):

$$
(A^{+}A)^{2}=R^{\mathrm{T}}(C^{\mathrm{T}}AR^{\mathrm{T}})^{-1}C^{\mathrm{T}}AR^{\mathrm{T}}(C^{\mathrm{T}}AR^{\mathrm{T}})^{-1}C^{\mathrm{T}}A=A^{+}A\tag{8}
$$

Similarly $(AA^{+})^{2}$ equals $AA^{+}$. And if $A$ were invertible we would see that $A^{+}=A^{-1}$. For the graph incidence matrix above, the computation of $A^{+}$ in formula (7) is exact:

$$
C^{\text{T}}AR^{\text{T}}=\begin{bmatrix}4&0&0\\0&4&0\\-1&-1&2\end{bmatrix}\text{ and }A^{+}=\frac{1}{8}\begin{bmatrix}-2&-2&0&-2&0\\2&0&-2&0&-2\\0&3&3&-1&-1\\0&-1&-1&3&3\end{bmatrix}.\tag{9}
$$

The four subspaces for $A^{\mathrm{T}}$ are exactly the four subspaces for $A^{+}$. Check the nullspaces of $A^{\mathrm{T}}$ and $A^{+}$. Then the row spaces and the column spaces must agree by orthogonality.

Each row of $A$ adds to zero $\to$ Each column of $A^{+}$ adds to zero

$$
\text{Row 2 of }A=\text{Row 1 + Row 3}\to\text{Column 2 of }A^{+}=\text{Column 1 + Column 3}
$$

Row 1 of $A=\text{Row 4 - Row 5}\to\text{Column 1 of }A^{+}=\text{Column 4 - Column 5}$

The equation $A^{\text{T}}\boldsymbol{y}=\boldsymbol{0}$ is Kirchhoff's Current Law (flow in = flow out at each node). This is one of the great equations of circuit theory and computational engineering.

<!-- page 207 -->

# Problem Set 4.5

1 Find the pseudoinverses $A^{+}$ of these matrices:

$$
A_{1}=\begin{bmatrix}1&1\\1&1\end{bmatrix}\quad A_{2}=\begin{bmatrix}2&0\\0&4\\0&0\end{bmatrix}\quad A_{3}=\begin{bmatrix}2&0&0\\0&4&0\end{bmatrix}
$$

2 If $A$ has rank 1, then it has the simple form $A=cr^{T}$ = one column times one row. Show that $A^{+}=rc^{T}/(r^{T}r)(c^{T}c)$ satisfies the four Penrose conditions in eqn (5).

3 If you add a row of zeros to a matrix $A$, show that you add a column of zeros to $A^{+}$. Hint: Do the four Penrose tests stay correct with one extra row of zeros in $A$ and column of zeros in $A^{+}$?

4 What are the row space $\mathbf{C}(A^{\mathrm{T}})$ and column space $\mathbf{C}(A)$ for this matrix $A$? Find $A^{+}$ with the same four subspaces as $A^{\mathrm{T}}$:

$$
A=\left[\begin{array}{ccc}1&0&0\\0&1&0\end{array}\right]
$$

5 Find the pseudoinverses of $A=\begin{bmatrix}0&0&2\\1&0&0\end{bmatrix}$ and $A^{T}$. Explain $(A^{T})^{+}=(A^{+})^{T}$.

7 For any matrix $A=CR$, equation (8) verified that $(A+A)^{2}=A+A$. Verify similarly that $(AA^{+})^{2}=AA^{+}$.

8 For any matrix, multiply $A^{+}=R^{T}(C^{T}AR^{T})^{-1}C^{T}$ times $A=CR$ and simplify to show that $A^{+}A$ and $AA^{+}$ are symmetric. Combined with $(A^{+}A)^{2}=A^{+}A$ from Problem 7, this verifies that $A^{+}A$ and $AA^{+}$ are symmetric projections.

9 Suppose you remove node 4 and the two edges into it from the graph in this section (leaving a triangle graph). Write down the incidence matrix A and find $A^{+}$. Can you factor A = CR and recompute $A^{+}$ from equation (7)?

10 For $A=[1\ 0]$ and $B=[\begin{matrix}1\\1\end{matrix}]$ show that $(AB)^{+}$ is not $B^{+}A^{+}$ but $(BA)^{+}=A^{+}B^{+}$. The first factor needs independent columns, the second factor needs independent rows.

11 Why does the pseudoinverse of $A^{+}$ always equal $A?$

<!-- page 208 -->

# Thoughts on the Victory of Orthogonality

If I look back at the linear algebra in this book, orthogonal vectors and matrices have won. You could say that they deserved to win. Their success goes all the way back to Chapter 1 on lengths and dot products. Let me recall some of their victories and add new ones.

1 The length of $Qx$ equals the length of $x:(Qx)^{\mathrm{T}}(Qx)=x^{\mathrm{T}}Q^{\mathrm{T}}Qx=x^{\mathrm{T}}x=||x||^{2}$.

2 The dot product $(Qx)^{\mathrm{T}}(Qy)$ equals the dot product $x^{\mathrm{T}}y$: $x^{\mathrm{T}}Q^{\mathrm{T}}Qy=x^{\mathrm{T}}y$.

3 The projection matrix onto the column space of $Q$ ($m$ by $n$) is $P=QQ^{T}=(QQ^{T})^{2}$.

4 The least squares solution to $Qx=b$ ($m>n$) is $\widehat{x}=Q^{T}b=Q^{+}b$ (pseudoinverse). If we add that $Q$ is square, then $Q^{T}=Q^{-1}$. More is coming in Chapters 5, 6, 7.

5 All powers $Q^{N}$ and products $Q_{1}Q_{2}\ldots Q_{N}$ are orthogonal: | determinant | = 1.

6 The eigenvectors q of a symmetric matrix S can be chosen orthonormal.

7 The singular vectors of every matrix are orthonormal.

That list shows something important. The success of orthogonal matrices is tied to the sum of squares definition of length: $\|\boldsymbol{x}\|^{2}=\boldsymbol{x}^{\mathrm{T}}\boldsymbol{x}$. In least squares, the derivative of $\|A\boldsymbol{x}-\boldsymbol{b}\|^{2}$ leads to a symmetric matrix $S=A^{\mathrm{T}}A$. Then S is diagonalized by an orthogonal matrix Q (the eigenvectors will come in Chapter 6).

Every $A$ is diagonalized by two orthogonal matrices $Q_{1}$ and $Q_{2}$ (the singular vectors in Chapter 7). And here is more about orthogonal matrices: $A=QS$ and $A=QR$.

8 Every invertible matrix equals an orthogonal Q times a symmetric S.

$$
Example\qquad\boldsymbol{A}=\left[\begin{array}{cc}3&0\\4&5\end{array}\right]=\frac{1}{\sqrt{5}}\left[\begin{array}{cc}2&-1\\1&2\end{array}\right]\sqrt{5}\left[\begin{array}{cc}2&1\\1&2\end{array}\right]=\boldsymbol{Q}\boldsymbol{S}
$$

9 Every invertible matrix equals an orthogonal $Q$ times an upper triangular $R$.
Example $Q$ and $R$ come from the Gram-Schmidt algorithm in Section 4.4:

$$
A=\begin{bmatrix}3&0\\4&5\end{bmatrix}=\frac{1}{5}\begin{bmatrix}3&-4\\4&3\end{bmatrix}\begin{bmatrix}5&4\\0&3\end{bmatrix}=QR
$$
