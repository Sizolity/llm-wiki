<!-- 来源: linear-algebra-strang.pdf | PDF 页: 50-94 | 第 2 章 求解线性方程组 Ax=b（印刷页 39–83） | engine: OXR API -->

<!-- page 50 -->

# 2 Solving Linear Equations Ax = b

2.1 Elimination and Back Substitution

2.2 Elimination Matrices and Inverse Matrices

2.3 Matrix Computations and $A=LU$

2.4 Permutations and Transposes

2.5 Derivatives and Finite Difference Matrices

The matrices in this chapter are square: $n$ by $n$. $Ax=b$ gives $n$ equations (one from each row of $A$). Those equations have $n$ unknowns in the vector $x$. Often but not always there is one solution $x$ for each $b$. In this case $A$ has an inverse $A^{-1}$ with $A^{-1}A=I$ and $AA^{-1}=I$. Multiplying $Ax=b$ by $A^{-1}$ produces the symbolic solution $x=A^{-1}b$.

This chapter aims to find that solution $x$. But we don't compute $A^{-1}$. (That would solve $Ax=b$ for every possible $b$.) We go forward column by column, assuming that $A$ has independent columns. We only stop if this proves wrong. At the end $Ax=b$ has changed to a triangular system $Ux=c$, and now the solution $x$ is easy to find.

![](../images/0e82a34418853948989091b5.png)

Here is an idea that goes back thousands of years (to China). Each step of “elimination” produces a zero in the matrix. The original $A$ changes slowly into an upper triangular $U$. We may need row exchanges. This is not exciting, it is just the natural way to simplify $A$.

To describe all the steps we need matrices. This is the point of linear algebra! A simple elimination matrix $E_{ij}$ produces a zero where row $i$ meets column $j$ ($i>j$). Overall, an elimination matrix $E$ multiplies $A$ to give $EA=U$. And we multiply $U$ by an inverse matrix $L=E^{-1}$ to come back to $A$. Here are key matrices in this chapter:

<table><tr><td>Coefficient matrix A</td><td>Upper triangular U</td><td>Lower triangular L</td></tr><tr><td>Elimination matrix $E_{ij}$</td><td>Overall elimination E</td><td>Inverse matrix $A^{-1}$</td></tr><tr><td>Permutation matrix P</td><td>Transpose matrix $A^{T}$</td><td>Symmetric matrix $S=S^{T}$</td></tr></table>

Our goal is to explain all the steps from $A$ to $EA=U$ to $A=E^{-1}U=LU$ to $x$. (If the steps fail, this signals that $Ax=b$ has no solution for most $b$.) Every computer system has a code to find the triangular $U$ and then the solution $x$. Those codes are used so often that elimination adds up to the greatest cost in all of scientific computing.

But the codes are highly engineered and we don't know a better way to solve $Ax=b$. Section 2.5 introduces difference matrices from Computational Science and Engineering.

<!-- page 51 -->

# 2.1 Elimination and Back Substitution

1 Elimination subtracts $\ell_{ij}$ times row $j$ from row $i$, leave a zero in row $i$.

2 $Ax=b$ becomes $Ux=c$ (or else $Ax=b$ is proved to have no solution).

3 Then $Ux=c$ is solved by back substitution because $U$ is upper triangular.

This chapter explains a systematic way to solve $Ax=b:n$ equations for $n$ unknowns. The $n$ by $n$ matrix $A$ is given and the $n$ by 1 column vector $b$ is given. There may be no vector $x=(x_{1},x_{2},\ldots,x_{n})$ that solves $Ax=b$, or there may be exactly one solution, or there may be infinitely many solution vectors $x$. Our job is to decide among these three possibilities and to find all solutions. Here are the possibilities with $n=2$.

1 Exactly one solution to $Ax=b$. In this case $A$ has independent columns. The rank of $A$ is 2. The only solution to $Ax=0$ is $x=0$. $A$ has an inverse matrix $A^{-1}$.

Example with one solution $(x,y)=(1,1)$ Independent columns $(2,4)$ and $(3,2)$

$$
2x+3y=54x+2y=6
$$

$$
\left[\begin{array}{ll}2&3\\4&2\end{array}\right]
$$

2 No solution to Ax = b. In this case b is not a combination of the columns of A. In other words b is not in the column space of A. The rank of A is 1.

Example with no solution

$$
2x+3y=6
$$

$$
\left[\begin{array}{i2}2&3\\4&6\end{array}\right]
$$

Dependent columns (2, 4) and (3, 6)

Subtract 2 times the first equation from the second to get 0 = 3. No solution.

3 There will be infinitely many solutions to $AX=0$ when the columns of $A$ are not independent. This is the meaning of dependent columns—many ways to produce the zero vector $b=0$. We can multiply $X$ by any number $\alpha$.

If there is one solution to $Ax=b$ then we can add any solution to $AX=0$. All the vectors $x+\alpha X$ solve the same equations, so we have many solutions.

$$
A(\boldsymbol{x}+\alpha\boldsymbol{X})=A\boldsymbol{x}+\alpha A\boldsymbol{X}=\boldsymbol{b}+\boldsymbol{0}=\boldsymbol{b}.\tag{1}
$$

Example with infinitely many solutions
$A$ has dependent columns: $b$ is in $\mathbf{C}(A)$
$\begin{align*}
2x + 3y &= 6 \\
4x + 6y &= 12
\end{align*}
\left[ \begin{array}{cc} 2 & 3 \\ 4 & 6 \end{array} \right]$

Those equations $Ax=b$ are solved by $x=0$, $y=2$. But there are more solutions because $X=(3,-2)$ solves $AX=0$. Then $2X=(6,-4)$ also solves $A(2X)=0$. All vectors $\alpha X$ can be added to the particular solution $x=(0,2)$ to produce more solutions:

$x+\alpha X=(0+3\alpha,2-2\alpha)$ is a line of solutions to our two equations $Ax=b$.

This chapter will start with $Ux=c$: one solution, easy to find. Then we explain how $Ax=b$ leads to $Ux=c$. When this fails, a row exchange may save it. When row exchanges also fail, $A$ has no inverse matrix $A^{-1}$. Its columns are dependent (cases 2 - 3).

<!-- page 52 -->

# Back Substitution to Solve $Ux=c$

This chapter will give a systematic way to decide between those possibilities 1,2,3: One solution, no solution, infinitely many solutions. This system is called elimination. It simplifies the matrix $A$ without changing any solution $x$ to the equation $Ax=b$. We do the same operations to both sides of the equation, and those operations are reversible. Elimination keeps all solutions $x$ and creates no new ones.

Let me show you the ideal result. Elimination produces an upper triangular matrix. That matrix is called $U$. Then $Ax=b$ leads to $Ux=c$, which we easily solve :

Apply elimination to Ax = b (next page)

The result is $Ux=c$ (here)

Back substitution now finds x

$$
Ux=c\text{ is }\begin{bmatrix}2&3&4\\0&5&6\\0&0&7\end{bmatrix}\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}=\begin{bmatrix}19\\17\\14\end{bmatrix}
$$

That letter $U$ stands for upper triangular. The matrix has all zeros below its diagonal. Highly important: The “pivots” 2, 5, 7 on that main diagonal of $U$ are not zero. Then we can solve the equations by going from bottom to top: find $x_{3}$ then $x_{2}$ then $x_{1}$.

<table><tr><td>Back substitution</td><td>The last equation $7x_{3}=14$ gives $x_{3}=2$</td></tr><tr><td>Work upwards</td><td>The next equation $5x_{2}+6(2)=17$ gives $x_{2}=1$</td></tr><tr><td>Upwards again</td><td>The first equation $2x_{1}+3(1)+4(2)=19$ gives $x_{1}=4$</td></tr><tr><td>Conclusion</td><td>The only solution to this example Ux = c is $\boxed{x=(4,1,2)}$.</td></tr><tr><td>Special note</td><td>In solving for $x_{1},x_{2},x_{3}$ we needed to divide by the pivots 2, 5, 7.</td></tr></table>

These pivots were probably not on the diagonal of the original matrix $A$ (which we haven’t seen). The pivots $2,5,7$ were discovered when “elimination” produced the lower triangular zeros in $U$. This crucial step from $A$ to $U$ is still to be explained! We have displayed the final back substitution step, next we explain elimination.

Equations Ax=b Elimination to Ux=c Back substitution to $x=U^{-1}c=A^{-1}b$

Note We would not allow the number zero to be a pivot. That would destroy our plan because an equation like $0x_{1}=2$ or $0x_{2}=5$ or $0x_{3}=8$ has no solution. Back substitution will break down with a zero in any pivot position (on the diagonal of $U$). The test for independent columns in $A$ is $n$ nonzero pivots in $U$ (after possible row exchanges).

Every square matrix $A$ with independent columns (full rank) can be reduced to a triangular matrix $U$ with nonzero pivots. This is our job. It is possible that we may need to put the equations $Ax=b$ in a different order. We start with the usual case when elimination goes from $A$ to $U$. Then back substitution as above finds the solution vector $x$ to $Ax=b$.

<!-- page 53 -->

# From $A$ to $U$ and $b$ to $c$: Elimination in Each Column

First comes a matrix $A$ (independent columns) that will require no row exchanges. We will apply elimination matrices $E_{21}$ then $E_{31}$ then $E_{32}$. $A$ and $b$ will change to $U$ and $c$.

The starting matrix is $A$

The first pivot is 2

The right side is $b$

$$
A=\left[\begin{array}{l l l}{2}&{3}&{4}\\ {4}&{11}&{14}\\ {2}&{8}&{17}\end{array}\right]\qquad b=\left[\begin{array}{l}{19}\\ {55}\\ {50}\end{array}\right]\tag{2}
$$

$E_{21}$ multiplies equation 1 by 2 and subtracts from equation 2. You see the new zero.

$$
E_{21}=\left[\begin{array}{c c c}{1}&{0}&{0}\\ {-2}&{1}&{0}\\ {0}&{0}&{1}\end{array}\right]
$$

$$
E_{21}A=\left[\begin{array}{i}2&3&4\\0&5&6\\2&8&17\end{array}\right]\quad E_{21}b=\left[\begin{array}{c}19\\17\\50\end{array}\right]\tag{3}
$$

This produced the desired zero in column 1. It changed equation 2. To produce another zero, we subtract row 1 from row 3 using $E_{31}$. This completes elimination in column 1:

$$
E_{31}=\begin{bmatrix}1&0&0\\0&1&0\\-1&0&1\end{bmatrix}\quad E_{31}E_{21}A=\begin{bmatrix}2&3&4\\0&5&6\\0&5&13\end{bmatrix}\quad\begin{bmatrix}19\\17\\31\end{bmatrix}\tag{4}
$$

Move now to column 2 and row 2 (the second pivot row). The pivot is 5, on the diagonal. To eliminate the 5 below it, multiply row 2 by the number 1 and subtract from row 3.

$$
E_{32}=\left[\begin{array}{r r r}1&0&0\\0&1&0\\0&-1&1\end{array}\right]\qquad U=\left[\begin{array}{r r r}2&3&4\\0&5&6\\0&0&7\end{array}\right]\qquad c=\left[\begin{array}{r r r}19\\17\\14\end{array}\right]\tag{5}
$$

$E_{32}E_{31}E_{21}A=U$ is triangular. $x=(4,1,2)$ solved $Ux=c$ on page 41 and $x=(4,1,2)$ solves $Ax=b$ here. Since $U$ has $2,5,7$ on its diagonal we know that back substitution will succeed. The columns of $U$ are independent (and therefore the columns of the original $A$ were independent, as we will see). The matrices $A$ and $U$ have full rank.

We can summarize the elimination steps when no row exchanges are involved.

Use the first equation to produce zeros in column 1 below the first pivot.
Use the new second equation to clear out column 2 below pivot 2 in row 2.
Continue to column 3. The expected result is an upper triangular matrix U.

Elimination on $A$ produces $U$. The same steps were applied to the right hand side $b$. Those steps produce a new right hand side $c$. The new equations $Ux=c$ (equivalent to the old equations $Ax=b$) are solved by back substitution (previous page): $x=(4,1,2)$.

<!-- page 54 -->

# Possible Breakdown of Elimination

Elimination might fail. Zero can appear in a pivot position. Subtracting that zero from lower rows will not clear out the column below the unwanted zero. Here is an example:

Zero in pivot 2 from elimination in column 1
$A=\begin{bmatrix}2&3&4\\4&6&14\\2&8&17\end{bmatrix}\to\begin{bmatrix}2&3&4\\0&0&6\\0&5&13\end{bmatrix}=B$

The cure is simple if it works. Exchange row 2 with the zero for row 3 with the 5. Then the second pivot is 5 and we can clear out the second column below that pivot. Elimination continues to $U$ as normal after the row exchange by the matrix $P$.

Row exchange
Successful $PB=\begin{bmatrix}1&0&0\\0&0&1\\0&1&0\end{bmatrix}\begin{bmatrix}2&3&4\\0&0&6\\0&5&13\end{bmatrix}=\begin{bmatrix}2&3&4\\0&5&13\\0&0&6\end{bmatrix}$

For this small example, the row exchange is all we need. It produced $U$ with nonzero pivots $2,5,6$. Normally there are more columns and rows to work on, before we reach $U$.

Caution! That row exchange was a success. This is what we hope for, to reach $U$ with no zeros on its main diagonal. (The pivots 2, 5, 6 are on the diagonal.) But a slightly different matrix $A^{*}$ would lead to a bad situation: no pivot is available in column 2.

$$
\begin{array}{r}{\text{Dependent columns}}\\ {{\boldsymbol{U}}^{*}\text{ is not invertible}}\\ {{{\boldsymbol{A}}^{*}\text{ is not invertible}}}\end{array}\xrightarrow{}{{\boldsymbol{A}}^{*}}=\begin{bmatrix}2&3&4\\4&6&14\\2&3&17\end{bmatrix}\xrightarrow{}\begin{bmatrix}2&3&4\\0&0&6\\0&0&13\end{bmatrix}={\boldsymbol{U}}^{*}\tag{6}
$$

At this point elimination is helpless in column 2. No second pivot. This misfortune tells us that the matrix $A^{*}$ did not have full rank. Column 2 of $U^{*}$ is in the same direction as column 1 of $U^{*}$. Column 2 of $A^{*}$ is in the same direction as column 1 of $A^{*}$.

You see how dependent columns are systematically identified by elimination. They can't escape a zero in the pivot. Then there will be nonzero solutions $X$ to $A^{*}X=0$. The columns of $U^{*}$ (and $A^{*}$) are not independent.

This example has column $2=\frac{3}{2}$ column 1. The solution vector $\boldsymbol{X}$ is $(3,-2,0)$. The equation $A^{*}\boldsymbol{x}=\boldsymbol{b}$ may or may not be solvable, depending on $\boldsymbol{b}$: probably not.

# Dependent or Independent Columns

This $A^{*}$ looks like a failure of elimination: No second pivot. But it was a success because the problem was identified: dependent columns. The beauty of aiming for a triangular matrix $U$ or $U^{*}$ is that the diagonal entries tell us everything.

A triangular matrix $U$ has full rank exactly when its main diagonal has no zeros.

In that case (square matrix with nonzero pivots) the columns of $U$ are independent. Also the rows are independent. We can see this directly because elimination has simplified the original $A$ to the triangular $U$.

How do we know that a zero on the diagonal of $U^{*}$ leads to dependent columns?

<!-- page 55 -->

$U^{*}=\begin{bmatrix}*&*&*&*\\0&*&*&*\\0&0&0&*\\0&0&0&*\end{bmatrix}=\begin{array}{l}\text{Upper triangular with an extra zero on its diagonal}\\\text{This matrix is singular (not full rank 4) (no inverse)}\\\text{The first three columns are dependent}\\\text{The last two rows are dependent}\end{array}$

# The Row Picture and the Column Picture

The next pictures will show the three possibilities for $Ax=b$: No solution or a line of solutions or one solution. There are two ways to see this. We start with the rows of $A$ and we graph the two equations: the row picture. We have trouble if the lines don't meet.

![](../images/8af7d1c7ef70ae8c72d10507.png)

*Figure 2.1: Parallel lines mean no solution. One line twice means a line of solutions.*

![](../images/387b0882c3bd9b9c33960664.png)

*Intersecting lines give one solution. The solution is where the lines meet.*

If we had three equations for $x$, $y$, and $z$, those two lines would change to three planes. The three planes meet at a single point in 3-dimensional space. This row picture becomes hard to draw. The column picture is much easier in three or more dimensions.

The column picture just shows column vectors: columns of $A$ and also the vector $b$. We are not looking for points where these vectors meet. The goal of $Ax=b$ is to combine the columns of $A$ so as to produce the vector $b$.

This is always possible when the columns of $A$ ($n$ vectors in $n$-dimensional space) are independent. Then the column space of $A$ contains all vectors $b$ in $\mathbf{R}^{n}$. There is exactly one combination $Ax$ of the columns that equals $b$. Elimination finds that solution $x$.

![](../images/7112ab59741096ce6c238e48.png)

*Figure 2.2: Column picture. The vector b is a combination Ax of the columns of A.*

The columns of $A$ are independent
Column $1$ + Column $2=b$

Then the solution is $x_{1}=1,x_{2}=1$
Construct b from the columns !
The bottom point is (0,0)

<!-- page 56 -->

# Examples of Elimination and Permutation

This chapter will go on to express the whole process using matrices. An elimination matrix $E$ will act on $Ax=b$. In case zero appears in a pivot position, use a permutation matrix $P$. The final result is an upper triangular $U$ and a new right hand side $c$. Then $Ux=c$ is solved by back substitution.

In reality a computer takes those steps ($\boldsymbol{x}=A\backslash\boldsymbol{b}$ in MATLAB). But it is good to solve a few examples—not too many—by hand. You see the steps to $U\boldsymbol{x}=\boldsymbol{c}$ and then to the solution $\boldsymbol{x}$. This page contains a variety of examples, hopefully to show the way.

$$
A=\left[\begin{array}{ccc}2&4&-2\\4&9&-3\\-2&-3&7\end{array}\right]\xrightarrow{E_{21}}\left[\begin{array}{ccc}2&4&-2\\\mathbf{0}&1&1\\-2&-3&7\end{array}\right]\xrightarrow{E_{31}}\left[\begin{array}{ccc}2&4&-2\\\mathbf{0}&1&1\\\mathbf{0}&1&5\end{array}\right]\xrightarrow{E_{32}}\left[\begin{array}{ccc}2&4&-2\\\mathbf{0}&1&1\\\mathbf{0}&\mathbf{0}&4\end{array}\right]=U
$$

Those elimination steps $E_{21}$ and $E_{31}$ and $E_{32}$ produced zeros in positions $(2,1)$ and $(3,1)$ and $(3,2)$. The matrices $E$ have $-2$ and $+1$ and $-1$ in those positions. The same steps $E_{21}$, $E_{31}$, $E_{32}$ must be applied to the right hand side $b$, to keep the equations correct.

$$
\boldsymbol{b}=\left[\begin{array}{l}2\\8\\10\end{array}\right]\to E_{21}\boldsymbol{b}=\left[\begin{array}{l}2\\4\\10\end{array}\right]\to E_{31}E_{21}\boldsymbol{b}=\left[\begin{array}{l}2\\4\\12\end{array}\right]\to E_{32}E_{31}E_{21}\boldsymbol{b}=E\boldsymbol{b}=\boldsymbol{c}=\left[\begin{array}{l}2\\4\\8\end{array}\right].
$$

There is a simple way to make sure that operations on the matrix $A$ (left side of equations) are also executed on $b$ (right side of equations). The good way is to include $b$ as an extra column with $A$. The combination $[A\ b]$ is called an augmented matrix.

$$
\left[\begin{array}{c c}A&b\end{array}\right]=\left[\begin{array}{c c c c}2&4&-2&2\\4&9&-3&8\\-2&-3&7&10\end{array}\right]\xrightarrow{E}\left[\begin{array}{c c c c}2&4&-2&2\\0&1&1&4\\0&0&4&8\end{array}\right]=\left[\begin{array}{c c}U&c\end{array}\right].\tag{7}
$$

Now we include an example that requires a permutation matrix $P$. It will exchange equations and avoid zero in the pivot. The new matrix $A$ needs $P$ to improve column 2.

$$
\begin{array}{r}{\textbf{Exchange}}\\ {\textbf{rows 2 and 3}}\end{array}\qquad A=\left[\begin{array}{ccc}1&1&1\\2&2&3\\0&4&5\end{array}\right]\xrightarrow{E}\left[\begin{array}{ccc}1&1&1\\0&\mathbf{0}&1\\0&\mathbf{4}&5\end{array}\right]\xrightarrow{\mathbf{P}}\left[\begin{array}{ccc}1&1&1\\0&\mathbf{4}&5\\0&\mathbf{0}&1\end{array}\right]=U
$$

That permutation $P_{23}$ exchanged rows 2 and 3 when it was needed to avoid a zero pivot. But we could have exchanged rows 2 and 3 at the start. Then $E_{21}$ and $E_{31}$ change places.

In the final description $PA=LU$ of elimination on $A$, all the $E$'s will be moved to the right side. Each matrix in $E_{32}E_{31}E_{21}$ is inverted. Those inverses come in reverse order $L=E_{21}^{-1}E_{31}^{-1}E_{32}^{-1}$. The overall equation is $PA=LU$. Often no permutations are needed and elimination produces $A=LU$: the best equation of all, in Section 2.2.

Section 2.4 will return to understand all the possible permutations of $n$ rows. There are $n!$ permutation matrices $P$, including $P=I$ for no row exchanges.

<!-- page 57 -->

# Problem Set 2.1

# Problems 1–10 are about elimination on 2 by 2 systems.

1 What multiple $\ell_{21}$ of equation 1 should be subtracted from equation 2?

$$
2x+3y=1
$$

$$
10x+9y=11.
$$

After elimination, write down the upper triangular system and circle the two pivots. Use back substitution to find x and y (and check that solution).

2 If equation 1 is added to equation 2, which of these are changed: the lines in the row picture, the vectors in the column picture, the coefficient matrix, the solution ?

3 What multiple of equation 1 should be subtracted from equation 2?

$$
2x-4y=6
$$

$$
-x+5y=0.
$$

After this elimination step, solve the triangular system. If the right side changes to $(-6,0)$, what is the new solution?

4 What multiple $\ell$ of equation 1 should be subtracted from equation 2 to remove c?

$$
ax+by=f
$$

$$
cx+dy=g.
$$

The first pivot is $a$ (assumed nonzero). Elimination produces what formula for the second pivot? What is $y$? The second pivot is missing when $ad=bc$: singular.

5 Choose a right side which gives no solution and another right side which gives infinitely many solutions. What are two of those solutions?

Singular system

$$
3x+2y=10\quad\text{and}\quad6x+4y=?
$$

6 Choose a coefficient $b$ that makes this system singular. Then choose a right side $g$ that makes it solvable. Find two solutions in that singular but solvable case.

$$
2x+by=16
$$

$$
4x+8y=g.
$$

7 For which numbers $a$ does elimination break down (1) permanently (2) temporarily? Solve for $x$ and $y$ after fixing the temporary breakdown by a row exchange.

$$
ax+3y=-3
$$

$$
4x+6y=6.
$$

8 For which three numbers $k$ does elimination break down? Which is fixed by a row exchange? Is the number of solutions 0 or 1 or $\infty$? Draw the 3 row pictures.

3 pictures from

$$
kx+3y=6
$$

3 particular $k$'s

$$
3x+ky=-6.
$$

<!-- page 58 -->

9 What test on $b_{1}$ and $b_{2}$ decides whether these two equations allow a solution? How many solutions will they have? Draw the column pictures for $b=(1,2)$ and $(1,0)$.

$$
3x-2y=b_{1}
$$

$$
6x-4y=b_{2}.
$$

10 Draw the lines $x+y=5$ and $x+2y=6$ and the equation $y=\_\_\_$ that comes from elimination. Which line $5x-4y=c$ goes through the solution of these equations ?

# Problems 11–20 study elimination on 3 by 3 systems (and possible failure).

11 (Recommended) A system of linear equations can't have exactly two solutions.

(a) If $(x,y,z)$ and $(X,Y,Z)$ are two solutions, what is another solution?

(b) If 25 planes meet at two points, where else do they meet?

12 Reduce to upper triangular form by row operations. Then find $x,y,z$.

$$
2x+3y+z=8
$$

$$
2x-3y=3
$$

$$
4x+7y+5z=20
$$

$$
4x-5y+z=7
$$

$$
-2y+2z=0
$$

$$
2x-y-3z=5
$$

13 Which number $d$ forces a row exchange, and what is the triangular system (not singular) for that $d$? Which $d$ makes this system singular (no third pivot)?

$$
2x+5y+z=0
$$

$$
4x+dy+z=2
$$

$$
y-z=3.
$$

14 Which number $b$ leads later to a row exchange? Which $b$ leads to a missing pivot? In that singular case find a nonzero solution $x,y,z$.

$$
x+by=0
$$

$$
x-2y-z=0
$$

$$
y+z=0.
$$

(a) Construct a 3 by 3 system that needs 2 row exchanges to become triangular.
(b) Construct a system that needs a row exchange and breaks down later.

16 If rows 1 and 2 are the same, how far can you get with elimination (allowing row exchange)? If columns 1 and 2 are the same, which pivot is missing?

$$
Equal\quad2x-y+z=0
$$

$$
rows\quad2x-y+z=0
$$

$$
4x+y+z=2
$$

$2x+2y+z=0$ Equal

$4x+4y+z=0$ columns

$$
6x+6y+z=2.
$$

17 Construct a 3 by 3 example that has 9 different coefficients on the left side, but rows 2 and 3 become zero in elimination. How many solutions to your system with $b=(1,10,100)$ and how many with $b=(0,0,0)$?

<!-- page 59 -->

18 Which number $q$ makes this system singular and which right side $t$ gives it infinitely many solutions? Find the solution that has $z=1$.

$$
x+4y-2z=1
$$

$$
x+7y-6z=6
$$

$$
3y+qz=t.
$$

For which two numbers $a$ will elimination fail on $A=\left[\begin{array}{cc}a&2\\a&a\end{array}\right]$?

20 For which three numbers $a$ will elimination fail to give three pivots?

$$
A=\begin{bmatrix}a&2&3\\a&a&4\\a&a&a\end{bmatrix}issingularforthreevaluesofa.
$$

21 Look for a matrix that has row sums 4 and 8, and column sums 2 and $s$: The four equations below are solvable only if $s=$ ___. Find two matrices with the correct row and column sums. Write down the 4 by 4 system $Ax=b$ with $x=(a,b,c,d)$ and make $A$ triangular by elimination.

Matrix $\begin{bmatrix}a&b\\c&d\end{bmatrix}$

Create a MATLAB command A(2, : ) = ... for the new row 2, to subtract 3 times row 1 from the existing row 2 if the 3 by 3 matrix A is already known.

Find experimentally the average 1st and 2nd and 3rd pivot sizes from MATLAB's $[L,U]=$ lu(rand(3)) with random entries between 0 and 1. The average of $U(1,1)$ is above $\frac{1}{2}$ because lu picks the largest pivot in column 1.

If the last corner entry is $A(5,5)=11$ and the last pivot of $A$ is $U(5,5)=4$, what different entry $A(5,5)$ would have made $A$ singular?

25 Suppose elimination takes $A$ to $U$ without row exchanges. Then row $j$ of $U$ is a combination of which rows of $A$? If $Ax=0$, is $Ux=0$? If $Ax=b$, is $Ux=b$? If $A$ starts out lower triangular, what is the upper triangular $U$?

26 Start with 100 equations $Ax=0$ for 100 unknowns $x=(x_{1},\ldots,x_{100})$. Suppose elimination reduces the 100th equation to 0 = 0, so the system is “singular”.

(a) Singular systems $Ax=0$ have infinitely many solutions. This means that some linear combination of the 100 columns of $A$ is _____.

(b) Invent a 100 by 100 singular matrix with no zero entries.

(c) Describe in words the row picture and column picture of your $Ax=0$.

<!-- page 60 -->

# 2.2 Elimination Matrices and Inverse Matrices

1 Elimination multiplies $A$ by $E_{21},\ldots,E_{n1}$ then $E_{32},\ldots,E_{n2}$ as $A$ becomes $EA=U$.
2 In reverse order, the inverses of the $E$'s multiply $U$ to recover $A=E^{-1}U$. This is $A=LU$.
3 $A^{-1}A=I$ and $(LU)^{-1}=U^{-1}L^{-1}$. Then $Ax=b$ becomes $x=A^{-1}b=U^{-1}L^{-1}b$.

All the steps of elimination can be done with matrices. Those steps can also be undone (inverted) with matrices. For a 3 by 3 matrix we can write out each step in detail—almost word for word. But for real applications, matrices are a much better way.

The basic elimination step subtracts a multiple $\ell_{ij}$ of equation $j$ from equation $i$. We always speak about subtractions as elimination proceeds. If the first pivot is $a_{11}=3$ and below it is $a_{21}=-3$, we could just add equation 1 to equation 2. That produces zero. But we stay with subtraction: subtract $\ell_{21}=-1$ times equation 1 from equation 2. Same result. The inverse step is addition. Equation (10) to (11) at the end shows it all. Here is the matrix that subtracts 2 times row 1 from row 3: Rows 1 and 2 stay the same.

Elimination matrix $E_{ij}=E_{31}$
Row 3, column 1, multiplier 2

$$
E_{31}=\begin{bmatrix}\mathbf{1}&0&0\\0&\mathbf{1}&0\\-\mathbf{2}&0&\mathbf{1}\end{bmatrix}
$$

If no row exchanges are needed, then three elimination matrices $E_{21}$ and $E_{31}$ and $E_{32}$ will produce three zeros below the diagonal. This changes $A$ to the triangular $U$:

$$
E=E_{32}E_{31}E_{21}\quad EA=U\text{ is upper triangular}\tag{1}
$$

The number $\ell_{32}$ is affected by the $\ell_{21}$ and $\ell_{31}$ that came first. We subtract $\ell_{32}$ times row 2 of $U$ (the final second row, not the original second row of $A$). This is the $E_{32}$ step that produces zero in row 3, column 2 of $U$. $E_{32}$ gives the last step of 3 by 3 elimination.

Example 1 $E_{21}$ and then $E_{31}$ subtract multiples of row 1 from rows 2 and 3 of A :

$$
E_{31}E_{21}A=\begin{bmatrix}1&0&0\\0&1&0\\-2&0&1\end{bmatrix}\begin{bmatrix}1&0&0\\\mathbf{1}&1&0\\0&0&1\end{bmatrix}\begin{bmatrix}\mathbf{3}&1&0\\-\mathbf{3}&1&1\\\mathbf{6}&8&4\end{bmatrix}=\begin{bmatrix}\mathbf{3}&1&0\\\mathbf{0}&2&1\\\mathbf{0}&6&4\end{bmatrix}\begin{array}{l}\text{two new}\\\text{zeros in}\\\text{column 1}\end{array}\tag{2}
$$

To produce a zero in column 2, $E_{32}$ subtracts $\ell_{32}=3$ times the new row 2 from row 3:

$$
(E_{32})(E_{31}E_{21}A)=\begin{bmatrix}1&0&0\\0&1&0\\0&-3&1\end{bmatrix}\begin{bmatrix}3&1&0\\0&2&1\\0&6&4\end{bmatrix}=\begin{bmatrix}3&1&0\\\mathbf{0}&2&1\\\mathbf{0}&\mathbf{0}&\mathbf{1}\end{bmatrix}=U\quad\begin{array}{l}U\text{ has zeros}\\\text{below the }\quad(3)\\\text{main diagonal}\end{array}
$$

Notice again: $E_{32}$ is subtracting 3 times the row 0, 2, 1 and not the original row of $A$. At the end, the pivots 3, 2, 1 are on the main diagonal of $U$: zeros below that diagonal.
The inverse of each matrix $E_{ij}$ adds back $\ell_{ij}(\text{row }j)$ to row $i$. This leads to the inverse of their product $E=E_{32}E_{31}E_{21}$. That inverse of $E$ is special. We call it $L$.

<!-- page 61 -->

# The Facts About Inverse Matrices

Suppose $A$ is a square matrix. We look for an “inverse matrix” $A^{-1}$ of the same size, so that $A^{-1}$ times $A$ equals $I$. Whatever $A$ does, $A^{-1}$ undoes. Their product is the identity matrix—which does nothing to a vector, so $A^{-1}Ax=x$. But $A^{-1}$ might not exist.

The $n$ by $n$ matrix $A$ needs $n$ independent columns to be invertible. Then $A^{-1}A=I$.

What a matrix mostly does is to multiply a vector. Multiplying $Ax=b$ by $A^{-1}$ gives $A^{-1}Ax=A^{-1}b$. This is $x=A^{-1}b$. The product $A^{-1}A$ is like multiplying by a number and then dividing by that number. Numbers have inverses if they are not zero. Matrices are more complicated and interesting. The matrix $A^{-1}$ is called “A inverse”.

DEFINITION The matrix $A$ is invertible if there exists a matrix $A^{-1}$ that "inverts" $A$: Two-sided inverse $A^{-1}A=I$ and $AA^{-1}=I$. (4)

Not all matrices have inverses. This is the first question we ask about a square matrix: Is $A$ invertible? Its columns must be independent. We don't mean that we actually calculate $A^{-1}$. In most problems we never compute it! Here are seven “notes” about $A^{-1}$.

Note 1 The inverse exists if and only if elimination produces n pivots (row exchanges are allowed). Elimination solves $Ax=b$ without explicitly using the matrix $A^{-1}$.

Note 2 The matrix $A$ cannot have two different inverses. Suppose $BA=I$ and also $AC=I$. Then $B=C$, according to this “proof by parentheses” = associative law.

$$
B(AC)=(BA)C\quad\text{gives}\quad BI=IC\quad\text{or}\quad\boldsymbol{B}=\boldsymbol{C}.\tag{5}
$$

This shows that a left inverse $B$ (multiplying $A$ from the left) and a right inverse $C$ (multiplying $A$ from the right to give $AC=I$) must be the same matrix.

Note 3 If $A$ is invertible, the one and only solution to $Ax=b$ is $x=A^{-1}b$:

$$
\begin{array}{|l|l|l|l|l|l|l|l|l|}\text{\bf Multiply}&Ax=b&\text{\bf by}&\boldsymbol{A}^{-1}.&\text{\bf Then}&x=A^{-1}Ax=\boldsymbol{A}^{-1}b.\end{array}
$$

Note 4 (Important) Suppose there is a nonzero vector $x$ such that $Ax=0$. Then $A$ has dependent columns. It cannot have an inverse. No matrix can bring 0 back to $x$.

If $A$ is invertible, then $Ax=0$ only has the zero solution $x=A^{-1}0=0$.

Note 5 A square matrix is invertible if and only if its columns are independent.

Note 6 A 2 by 2 matrix is invertible if and only if the number $ad-bc$ is not zero:

$$
2\text{ by }2\text{ Inverse }\begin{pmatrix}a&b\\c&d\end{pmatrix}^{-1}=\frac{1}{ad-bc}\begin{pmatrix}d&-b\\-c&a\end{pmatrix}.\tag{6}
$$

This number $ad-bc$ is the determinant of $A$. A matrix is invertible if its determinant is not zero (Chapter 5). The test for $n$ pivots is usually decided before the determinant appears.

<!-- page 62 -->

Note 7 A triangular matrix has an inverse provided no diagonal entries $d_{i}$ are zero:

$$
\text{If}\quad A=\left[\begin{array}{c c c c}d_{1}&\times&\times&\times\\0&\bullet&\times&\times\\0&0&\bullet&\times\\0&0&0&d_{n}\end{array}\right]\quad\text{then}\quad A^{-1}=\left[\begin{array}{c c c c}1/d_{1}&\times&\times&\times\\0&\bullet&\times&\times\\0&0&\bullet&\times\\0&0&0&1/d_{n}\end{array}\right]
$$

Example 2 The 2 by 2 matrix $A=\begin{bmatrix}1&2\\1&2\end{bmatrix}$ is not invertible. It fails the test in Note 6, because $ad=bc$. It also fails the test in Note 4, because $Ax=0$ when $x=(2,-1)$. It fails to have two pivots as required by Note 1. Its columns are clearly dependent.
Elimination turns the second row of this matrix $A$ into a zero row. No pivot.

Elimination turns the second row of this matrix $A$ into a zero row. No pivot.

Example 3 Three of these matrices are invertible, and three are singular. Find the inverse when it exists. Give reasons for noninvertibility (zero determinant, too few pivots, nonzero solution to $Ax=0$) for the other three. The matrices are in the order $A,B,C,D,S,T$:

$$
\left[\begin{array}{l l l}4&3\\8&6\end{array}\right]\quad\left[\begin{array}{l l l}4&3\\8&7\end{array}\right]\quad\left[\begin{array}{l l l}6&6\\6&0\end{array}\right]\quad\left[\begin{array}{l l l}6&6\\6&6\end{array}\right]\quad\left[\begin{array}{l l l}1&0&0\\1&1&0\\1&1&1\end{array}\right]\quad\left[\begin{array}{l l l}1&1&1\\1&1&0\\1&1&1\end{array}\right]
$$

Solution The three matrices with inverses are $B,C,S$:

$$
B^{-1}=\frac{1}{4}\left[\begin{array}{rrr}7&-3\\-8&4\end{array}\right]\quad C^{-1}=\frac{1}{36}\left[\begin{array}{rrr}0&6\\6&-6\end{array}\right]\quad S^{-1}=\left[\begin{array}{rrr}1&0&0\\-1&1&0\\0&-1&1\end{array}\right]
$$

A is not invertible because its determinant is $4\cdot6-3\cdot8=24-24=0$. D is not invertible because it has only one pivot; row 2 becomes zero when row 1 is subtracted. T has two equal rows (and the second column minus the first column is zero). In other words, $Tx=0$ has the nonzero solution $x=(-1,1,0)$. Not invertible.

# The Inverse of a Product AB

For two nonzero numbers $a$ and $b$, the sum $a+b$ might or might not be invertible. The numbers $a=3$ and $b=-3$ have inverses $\frac{1}{3}$ and $-\frac{1}{3}$. Their sum $a+b=0$ has no inverse. But the product $ab=-9$ does have an inverse, which is $\frac{1}{3}$ times $-\frac{1}{3}$.

For matrices $A$ and $B$, the situation is similar. Their product $AB$ has an inverse if and only if $A$ and $B$ are separately invertible (and the same size). The important point is that $A^{-1}$ and $B^{-1}$ come in reverse order:

If $A$ and $B$ are invertible (same size) then the inverse of $AB$ is $B^{-1}A^{-1}$.

$$
(AB)^{-1}=B^{-1}A^{-1}\quad(AB)(B^{-1}A^{-1})=AIA^{-1}=AA^{-1}=I\tag{7}
$$

<!-- page 63 -->

We moved parentheses to multiply $BB^{-1}$ first. Similarly $B^{-1}A^{-1}$ times $AB$ equals $I$.

$B^{-1}A^{-1}$ illustrates a basic rule of mathematics: Inverses come in reverse order. It is also common sense: If you put on socks and then shoes, the first to be taken off are the _____. The same reverse order applies to three or more matrices:

$$
\text{Reverse order}\qquad(ABC)^{-1}=C^{-1}B^{-1}A^{-1}\tag{8}
$$

Example 4 Inverse of an elimination matrix. If $E$ subtracts 5 times row 1 from row 2, then $E^{-1}$ adds 5 times row 1 to row 2:

$$
E\text{ subtracts}E^{-1}\text{ adds}$ $E=\begin{bmatrix}1&0&0\\-5&1&0\\0&0&1\end{bmatrix}\quad\text{and}\quad E^{-1}=\begin{bmatrix}1&0&0\\5&1&0\\0&0&1\end{bmatrix}
$$

Multiply $EE^{-1}$ to get the identity matrix $I$. Also multiply $E^{-1}E$ to get $I$. We are adding and subtracting the same 5 times row 1. If $AC=I$ then for square matrices $CA=I$.

For square matrices, an inverse on one side is automatically an inverse on the other side.

Example 5 Suppose $F$ subtracts 4 times row 2 from row 3, and $F^{-1}$ adds it back :

$$
F=\begin{bmatrix}1&0&0\\0&1&0\\0&-4&1\end{bmatrix}\quad\text{and}\quad F^{-1}=\begin{bmatrix}1&0&0\\0&1&0\\0&4&1\end{bmatrix}.
$$

Now multiply $F$ by the matrix $E$ in Example 4 to find $FE$. Also multiply $E^{-1}$ times $F^{-1}$ to find $(FE)^{-1}$. Notice the orders $FE$ and $E^{-1}F^{-1}$!

$$
FE=\begin{bmatrix}1&0&0\\-5&1&0\\20&-4&1\end{bmatrix}\quad\text{is inverted by}\quad E^{-1}F^{-1}=\begin{bmatrix}1&0&0\\5&1&0\\0&4&1\end{bmatrix}.\tag{9}
$$

The result is beautiful and correct. The product $FE$ contains “20” but its inverse doesn’t. $E$ subtracts 5 times row 1 from row 2. Then $F$ subtracts 4 times the new row 2 (changed by row 1) from row 3. In this order $FE$, row 3 feels an effect of size 20 from row 1.

In the order $E^{-1}F^{-1}$, that effect does not happen. First $F^{-1}$ adds 4 times row 2 to row 3. After that, $E^{-1}$ adds 5 times row 1 to row 2. There is no 20, because row 3 doesn't change again. In this order $E^{-1}F^{-1}$, row 3 feels no effect from row 1.

This is why we choose $A=LU$, to go back from the triangular $U$ to the original $A$. The multipliers fall into place perfectly in the lower triangular $L$: Equation (11) below.

The elimination order is $FE$. The inverse order is $L=E^{-1}F^{-1}$.
The multipliers 5 and 4 fall into place below the diagonal of 1's in $L$.

```
The elimination order is $FE$. The inverse order is $L = E^{-1}F^{-1}$.
The multipliers 5 and 4 fall into place below the diagonal of 1's in $L$.
```

<!-- page 64 -->

# L is the Inverse of E

$E$ is the product of all the elimination matrices $E_{ij}$, taking $A$ into its upper triangular form $EA=U$. We are assuming for now that no row exchanges are involved ($P=I$). The difficulty with $E$ is that multiplying all the separate elimination steps $E_{ij}$ does not produce a good formula. But the inverse matrix $E^{-1}$ becomes beautiful when we multiply the inverse steps $E_{ij}^{-1}$. Remember that those steps come in the opposite order.

With $n=3$, the complication for $E=E_{32}E_{31}E_{21}$ is in the bottom left corner:

$$
E=\begin{bmatrix}1&&\\0&1&\\0&-\ell_{32}&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\-\ell_{31}&0&1\end{bmatrix}\begin{bmatrix}1&&\\-\ell_{21}&1&\\0&0&1\end{bmatrix}=\begin{bmatrix}1&&\\-\ell_{21}&1&\\ (\ell_{32}\ell_{21}-\ell_{31})&-\ell_{32}&1\end{bmatrix},(10)
$$

Watch how that confusion disappears for $E^{-1}=L$. Reverse order is the good way:

$$
\boldsymbol{E}^{-\mathbf{1}}=\begin{bmatrix}1&&\\\ell_{21}&1&\\0&0&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\\ell_{31}&0&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\0&\ell_{32}&1\end{bmatrix}=\begin{bmatrix}1&&\\\ell_{2\mathbf{1}}&1&\\\ell_{3\mathbf{1}}&\ell_{3\mathbf{2}}&1\end{bmatrix}=\boldsymbol{L}\tag{11}
$$

All the multipliers $\ell_{ij}$ appear in their correct positions in $L$. The next section will show that this remains true for all matrix sizes. Then $EA=U$ becomes $A=LU$.

Equation (11) is the key to this chapter : Each $\ell_{ij}$ is in its place for $E^{-1}=L$.

# Problem Set 2.2

# (more questions than needed)

0 If you exchange columns 1 and 2 of an invertible matrix $A$, what is the effect on $A^{-1}$?

Problems 1–11 are about elimination matrices.

1 Write down the 3 by 3 matrices that produce these elimination steps:

(a) $E_{21}$ subtracts 5 times row 1 from row 2.

(b) $E_{32}$ subtracts $-7$ times row 2 from row 3.

(c) P exchanges rows 1 and 2, then rows 2 and 3.

2 In Problem 1, applying $E_{21}$ and then $E_{32}$ to $\boldsymbol{b}=(1,0,0)$ gives $E_{32}E_{21}\boldsymbol{b}=$ ___. Applying $E_{32}$ before $E_{21}$ gives $E_{21}E_{32}\boldsymbol{b}=$ ___. When $E_{32}$ comes first, row ___ feels no effect from row ___.

3 Which three matrices $E_{21}$, $E_{31}$, $E_{32}$ put A into triangular form U?

$$
A=\begin{bmatrix}1&1&0\\4&6&1\\-2&2&0\end{bmatrix}\text{ and }E_{32}E_{31}E_{21}A=EA=U.
$$

Multiply those $E$'s to get one elimination matrix $E$. What is $E^{-1}=L$?

<!-- page 65 -->

(b) If $A=\begin{bmatrix}1&1\\1&1\end{bmatrix}$, find two different matrices such that $AB=AC$.

4 Include $\boldsymbol{b}=(1,0,0)$ as a fourth column in Problem 3 to produce $[A\boldsymbol{b}]$. Carry out the elimination steps on this augmented matrix to solve $A\boldsymbol{x}=\boldsymbol{b}$.
5 Suppose $a_{33}=7$ and the third pivot is 5. If you change $a_{33}$ to 11, the third pivot is _____. If you change $a_{33}$ to ___, there is no third pivot.
6 If every column of $A$ is a multiple of $(1,1,1)$, then $A\boldsymbol{x}$ is always a multiple of $(1,1,1)$. Do a 3 by 3 example. How many pivots are produced by elimination?
7 Suppose $E$ subtracts 7 times row 1 from row 3.
(a) To invert that step you should _____ 7 times row _____ to row _____.
(b) What “inverse matrix” $E^{-1}$ takes that reverse step (so $E^{-1}E=I$)?
(c) If the reverse step is applied first (and then $E$) show that $EE^{-1}=I$.
8 The determinant of $M=[\begin{matrix}a&b\\\mathbf{c}&d\end{matrix}]$ is det $M=ad-bc$. Subtract $\ell$ times row 1 from row 2 to produce a new $M^{*}$. Show that $\det M^{*}=\det M$ for every $\ell$. When $\ell=c/a$, the product of pivots equals the determinant: $(a)(d-\ell b)$ equals $ad-bc$.
9 (a) $E_{21}$ subtracts row 1 from row 2 and then $P_{23}$ exchanges rows 2 and 3. What matrix $M=P_{23}E_{21}$ does both steps at once?
(b) $P_{23}$ exchanges rows 2 and 3 and then $E_{31}$ subtracts row 1 from row 3. What matrix $M=E_{31}P_{23}$ does both steps at once? Explain why the $M$'s are the same but the $E$'s are different.
10 (a) What matrix adds row 1 to row 3 and at the same time row 3 to row 1?
(b) What matrix adds row 1 to row 3 and then adds row 3 to row 1?
11 Create a matrix that has $a_{11}=a_{22}=a_{33}=1$ but elimination produces two negative pivots without row exchanges. (The first pivot is 1.)
12 For these “permutation matrices” find $P^{-1}$ by trial and error (with 1's and 0's):
$
P = \begin{bmatrix} 0 & 0 & 1 \\ 0 & 1 & 0 \\ 1 & 0 & 0 \end{bmatrix} \quad \text{and} \quad P = \begin{bmatrix} 0 & 1 & 0 \\ 0 & 0 & 1 \\ 1 & 0 & 0 \end{bmatrix}.
$
13 Solve for the first column $(x,y)$ and second column $(t,z)$ of $A^{-1}$. Check $AA^{-1}$.
$
A = \begin{bmatrix} 10 & 20 \\ 20 & 50 \end{bmatrix} \quad \begin{bmatrix} 10 & 20 \\ 20 & 50 \end{bmatrix} \begin{bmatrix} x \\ y \end{bmatrix} = \begin{bmatrix} 1 \\ 0 \end{bmatrix} \quad \text{and} \quad \begin{bmatrix} 10 & 20 \\ 20 & 50 \end{bmatrix} \begin{bmatrix} t \\ z \end{bmatrix} = \begin{bmatrix} 0 \\ 1 \end{bmatrix}.
$
14 Find an upper triangular $U$ (not diagonal) with $U^{2}=I$. Then $U^{-1}=U$.
15 (a) If $A$ is invertible and $AB=AC$, prove quickly that $B=C$.
(b) If $A=[\begin{bmatrix}1&1\end{bmatrix}]$ find two different matrices such that $AB=AC$.

<!-- page 66 -->

2.2. Elimination Matrices and Inverse Matrices

16 (Important) If $A$ has row $1+row2=row3$, show that $A$ is not invertible:
(a) Explain why $Ax=(0,0,1)$ cannot have a solution. Add eqn 1 + eqn 2.
(b) Which right sides $(b_{1},b_{2},b_{3})$ might allow a solution to $Ax=b$?
(c) In the elimination process, what happens to equation 3?
17 If $A$ has column 1 + column 2 = column 3, show that $A$ is not invertible:
(a) Find a nonzero solution $x$ to $Ax=0$. The matrix is 3 by 3.
(b) Elimination keeps columns $1+2=3$. Explain why there is no third pivot.
18 Suppose $A$ is invertible and you exchange its first two rows to reach $B$. Is the new matrix $B$ invertible? How would you find $B^{-1}$ from $A^{-1}$?
19 (a) Find invertible matrices $A$ and $B$ such that $A+B$ is not invertible.
(b) Find singular matrices $A$ and $B$ such that $A+B$ is invertible.
20 If the product $C=AB$ is invertible (A and B are square), then $A$ itself is invertible. Find a formula for $A^{-1}$ that involves $C^{-1}$ and $B$.
21 If the product $M=ABC$ of three square matrices is invertible, then $B$ is invertible. (So are $A$ and $C$.) Find a formula for $B^{-1}$ that involves $M^{-1}$ and $A$ and $C$.
22 If you add row 1 of $A$ to row 2 to get $B$, how do you find $B^{-1}$ from $A^{-1}$?
23 Prove that a matrix with a column of zeros cannot have an inverse.
24 Multiply $\begin{bmatrix}a&b\\c&d\end{bmatrix}$ times $\begin{bmatrix}d&-b\\-c&a\end{bmatrix}$. What is the inverse of each matrix if $ad\neq bc$?
25 (a) What 3 by 3 matrix $E$ has the same effect as these three steps? Subtract row 1 from row 2, subtract row 1 from row 3, then subtract row 2 from row 3.
(b) What single matrix $L$ has the same effect as these three reverse steps? Add row 2 to row 3, add row 1 to row 3, then add row 1 to row 2.
26 If $B$ is the inverse of $A^{2}$, show that $AB$ is the inverse of $A$.
27 Show that $A=4*eye(4)$ – ones $(4,4)$ is not invertible: Multiply $A*ones(4,1)$.
28 There are sixteen 2 by 2 matrices whose entries are $1$'s and $0$'s. How many of them are invertible?
29 Change $I$ into $A^{-1}$ as elimination reduces $A$ to $I$ (the Gauss-Jordan idea).
$\begin{bmatrix}A&I\end{bmatrix}=\begin{bmatrix}1&3&1&0\\2&7&0&1\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}A&I\end{bmatrix}=\begin{bmatrix}1&4&1&0\\3&9&0&1\end{bmatrix}$
30 Could a 4 by 4 matrix $A$ be invertible if every row contains the numbers $0,1,2,3$ in some order? What if every row of $B$ contains $0,1,2,-3$ in some order?

<!-- page 67 -->

31 Find $A^{-1}$ and $B^{-1}$ (if they exist) by elimination on $[A\ I]$ and $[B\ I]$:

$$
A=\begin{bmatrix}2&1&1\\1&2&1\\1&1&2\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}2&-1&-1\\-1&2&-1\\-1&-1&2\end{bmatrix}.
$$

32 Gauss-Jordan elimination acts on $[\boldsymbol{U}\cdot\boldsymbol{I}]$ to find the matrix $[\boldsymbol{I}\cdot\boldsymbol{U}^{-1}]$:

$$
\text{If }U=\begin{bmatrix}1&a&b\\0&1&c\\0&0&1\end{bmatrix}\text{ then }U^{-1}=\begin{bmatrix}\cdots\end{bmatrix}.
$$

33 True or false (with a counterexample if false and a reason if true): A is square.

(a) A $4$ by $4$ matrix with a row of zeros is not invertible.

(b) Every matrix with 1's down the main diagonal is invertible.

(c) If $A$ is invertible then $A^{-1}$ and $A^{2}$ are invertible.

34 (Recommended) Prove that $A$ is invertible if $a\neq0$ and $a\neq b$ (find the pivots or $A^{-1}$). Then find three numbers $c$ so that $C$ is not invertible:

$$
A=\left[\begin{array}{l l l}a&b&b\\a&a&b\\a&a&a\end{array}\right]\qquad C=\left[\begin{array}{l l l}2&c&c\\c&c&c\\8&7&c\end{array}\right].
$$

35 This matrix has a remarkable inverse. Find $A^{-1}$ by elimination on $[A\ I]$. Extend to a 5 by 5 “alternating matrix” and guess its inverse; then multiply to confirm.

$$
\text{Invert }A=\begin{bmatrix}1&-1&1&-1\\0&1&-1&1\\0&0&1&-1\\0&0&0&1\end{bmatrix}\text{ and solve }Ax=\begin{bmatrix}1\\1\\1\\1\end{bmatrix}.
$$

36 Suppose the matrices $P$ and $Q$ have the same rows as $I$ but in any order. They are “permutation matrices”. Show that $P-Q$ is singular by solving $(P-Q)x=0$.

37 Find and check the inverses (assuming they exist) of these block matrices:

$$
\begin{bmatrix}I&0\\C&I\end{bmatrix}\quad\begin{bmatrix}A&0\\C&D\end{bmatrix}\quad\begin{bmatrix}0&I\\I&D\end{bmatrix}.
$$

38

How does elimination from $A$ to $U$ on a 3 by 3 matrix tell you if $A$ is invertible?

If $A=I-uv^{\mathrm{T}}$ then $A^{-1}=I+uv^{\mathrm{T}}(1-v^{\mathrm{T}}u)^{-1}$. Show that $AA^{-1}=I$ except $Au=0$ when $v^{\mathrm{T}}u=1$.

<!-- page 68 -->

# 2.3 Matrix Computations and $A=LU$

1 The elimination steps from $A$ to $U$ cost $\frac{1}{3}n^{3}$ multiplications and subtractions.

2 Each right side $b$ costs only $n^{2}$: forward to $Ux=c$, then back-substitution for $x$.

3 Elimination without row exchanges factors $A$ into $LU$ (two proofs of $A=LU$).

How would you compute the inverse of an $n$ by $n$ matrix $A$? Before answering that question I have to ask: Do you really want to know $A^{-1}$? It is true that the solution to $Ax=b$ (which we do want) is given by $x=A^{-1}b$. Computing $A^{-1}$ and multiplying $A^{-1}b$ is a very slow way to find $x$. We should understand $A^{-1}$ even if we don't use it.

Here is a simple idea for $A^{-1}$. That matrix is the solution to $AA^{-1}=I$. The identity matrix has $n$ columns $e_{1},e_{2},\ldots,e_{n}$. Then $AA^{-1}=I$ is really $n$ equations $Ax_{1}=e_{1}$ to $Ax_{n}=e_{n}$ for the $n$ columns $x_{k}$ of $A^{-1}$. Three equations if the matrices are 3 by 3:

$$
AA^{-1}=I\quad A\left[x_{1}\cdots x_{n}\right]=\left[e_{1}\cdots e_{n}\right]\quad A\left[x_{1}\quad x_{2}\quad x_{3}\right]=\left[\begin{array}{ccc}1&0&0\\0&1&0\\0&0&1\end{array}\right].\tag{1}
$$

We are solving $n$ equations and they have the same coefficient matrix $A$. So we can solve them together. This is called “Gauss-Jordan elimination”. Instead of a matrix $[A\quad b]$ augmented by one right hand side $b$, we have a matrix $[A\quad I]$ augmented by $n$ right hand sides (the columns of $I$). Then as $A$ changes to $I$, elimination produces $[I\quad A^{-1}]$.

$$
\begin{bmatrix}A&I\end{bmatrix}=\begin{bmatrix}1&0&0&1&0&0\\-1&1&0&0&1&0\\0&-1&1&0&0&1\end{bmatrix}\to\begin{bmatrix}1&0&0&1&0&0\\0&1&0&1&1&0\\0&-1&1&0&0&1\end{bmatrix}
$$

$$
\begin{array}{l}\textbf{Gauss-Jordan elimination}\\\text{Solve }AX=I\Rightarrow X=A^{-1}\\\text{Slower than solving }Ax=b\end{array}\qquad\to\left[\begin{array}{ccc|ccc}1&0&0&1&0&0\\\mathbf{0}&1&0&1&1&0\\\mathbf{0}&\mathbf{0}&1&1&1&1\end{array}\right]=\left[I\quad A^{-1}\right]
$$

The key point is that the elimination steps on $A$ only have to be done once. The same steps are applied to the right hand side—but now $AA^{-1}=I$ has $n$ right hand sides. The $n$ solutions $\boldsymbol{x}_{i}$ to $A\boldsymbol{x}_{i}=\boldsymbol{e}_{i}$ go into the $n$ columns of $A^{-1}$. Then Gauss-Jordan takes $\begin{bmatrix}A&I\end{bmatrix}$ into $\begin{bmatrix}I&A^{-1}\end{bmatrix}$. Here elimination is equivalent to multiplication by $A^{-1}$.

In this example $A$ subtracts rows and $A^{-1}$ adds. $AA^{-1}=I$ is linear algebra's version of the Fundamental Theorem of Calculus: Derivative of integral of $f(x)$ equals $f(x)$.

# The Cost of Elimination

A very practical question is cost—or computing time. We can solve 1000 equations on a PC. What if $n=100,000$? (Is A dense or sparse?) Large systems come up all the time in scientific computing, where a three-dimensional problem can easily lead to a million unknowns. We can let the calculation run overnight, but we can’t leave it for 100 years.

<!-- page 69 -->

Reducing $A$ to $U$ The first stage of elimination produces zeros below the first pivot in column 1. To find each of the new entries below row 1 requires one multiplication and one subtraction. We will count this first stage as $n^{2}$ multiplications and $n^{2}$ subtractions. The count is actually $n^{2}-n$, because row 1 does not change.

The next stage clears out the second column below the second pivot. The working matrix is now of size $n-1$. Estimate this stage by $(n-1)^{2}$ multiplications and subtractions. The matrices are getting smaller as elimination goes forward. The rough count to reach $U$ is the sum of squares $n^{2}+(n-1)^{2}+\cdots+2^{2}+1^{2}$.

There is an exact formula $\frac{1}{3}n\left(n+\frac{1}{2}\right)(n+1)$ for this sum of squares. When $n$ is large, the $\frac{1}{2}$ and the 1 are not important. The number that matters is $\frac{1}{3}n^{3}$. The sum of squares is like the integral of $x^{2}$! The integral from 0 to $n$ is $\frac{1}{3}n^{3}$:

Reducing $A$ to $U$ requires about $\frac{1}{3}n^{3}$ multiplications and $\frac{1}{3}n^{3}$ subtractions.

What about the right side b? Going forward, we subtract multiples of $b_{1}$ from the lower components $b_{2},\ldots,b_{n}$. This is n-1 steps. The second stage takes only n-2 steps, because $b_{1}$ is not involved. The last stage of forward elimination (b to c) takes one step.

Now start back substitution. Computing $x_{n}$ uses one step (divide by the last pivot). The next unknown uses two steps. When we reach $x_{1}$ it will require $n$ steps ($n-1$ substitutions of the other unknowns, then division by the first pivot). The total count on the right side, from $b$ to $c$ to $x$ — forward to the bottom and back to the top — is exactly $n^{2}$:

$$
[(n-1)+(n-2)+\cdots+1]+[1+2+\cdots+(n-1)+n]=n^{2}.\tag{2}
$$

To see that sum, pair off $(n-1)$ with 1 and $(n-2)$ with 2. The pairings leave n terms, each equal to n. That makes $n^{2}$. Going from b to c to x costs a lot less than the left side!

Back substitution Each right side needs $n^{2}$ multiplications and $n^{2}$ subtractions.

How long does it take to solve Ax = b? For a random matrix of order $n=1000$, a typical time on a PC is 1 second. The time is multiplied by about 8 when $n$ is multiplied by 2. For professional codes go to netlib.org.

According to this $n^{3}$ rule, matrices that are 10 times as large (order 10,000) will take a thousand seconds. Matrices of order 100,000 will take a million seconds. This is too expensive without a supercomputer, but remember that these matrices are full. Most large matrices in practice are sparse (many zero entries). In that case $A=LU$ is much faster. Please see “Computing Time” on the website math.mit.edu/linearalgebra.

# Proving $A=LU$

Elimination is expressed by $EA=U$ and inverted by $LU=A$. Equation (11) in Section 2.2 showed how the multipliers $\ell_{ij}$ fall exactly into the right positions in $E^{-1}$ which is $L$.
Why should we want to find a proof for every size $n$? The reason is: A proof means that we have not just seen that pattern and believed it and liked it, but understood it.

<!-- page 70 -->

# The Great Factorization $A=LU$

Let me review the forward steps of elimination. They start with a matrix $A$ and they end with an upper triangular matrix $U$. Every elimination step $E_{ij}$ produces a lower triangular zero. Those steps $E_{ij}$ subtract $\ell_{ij}$ times equation $j$ from equation $i$ below it. Row exchanges (permutations) are coming soon but not yet.

To invert one elimination step $E_{ij}$, we add instead of subtracting :

$$
E_{31}=\begin{bmatrix}1&&\\0&1&\\-\ell_{31}&0&1\end{bmatrix}\quad\text{and}\quad L_{31}=\text{inverse of }E_{31}=\begin{bmatrix}1&&\\0&1&\\\ell_{31}&0&1\end{bmatrix}.
$$

Equation (10) in Section 2.2 multiplied $E_{32}E_{31}E_{21}$ with a messy result :

$$
E=\begin{bmatrix}1&&\\0&1&\\0&-\ell_{32}&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\-\ell_{31}&0&1\end{bmatrix}\begin{bmatrix}1&&\\-\ell_{21}&1&\\0&0&1\end{bmatrix}=\begin{bmatrix}1&&\\-\ell_{21}&1&\\ (\ell_{32}\ell_{21}-\ell_{31})&-\ell_{32}&1\end{bmatrix}.
$$

Equation (11) showed how inverses in reverse order $E_{21}^{-1}E_{31}^{-1}E_{32}^{-1}$ produced perfection :

$$
E^{-1}=\begin{bmatrix}1&&\\\ell_{21}&1&\\0&0&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\\ell_{31}&0&1\end{bmatrix}\begin{bmatrix}1&&\\0&1&\\0&\ell_{32}&1\end{bmatrix}=\begin{bmatrix}1&&\\\ell_{21}&1&\\\ell_{31}&\ell_{32}&1\end{bmatrix}=L
$$

Then elimination $EA=U$ becomes $A=E^{-1}U=LU$ if we run it backward from $U$ to $A$. These pages aim to show the same result for any matrix size $n$. The formula $A=LU$ is one of the great matrix factorizations in linear algebra.

Here is one way to understand why $L$ has all the $\ell_{ij}$ in position, with no mix-up.

The key reason why A equals LU: Ask yourself about the pivot rows that are subtracted from lower rows. Are they the original rows of A? No, elimination probably changed them. Are they rows of U? Yes, the pivot rows never change again. When computing the third row of U, we subtract multiples of earlier rows of U (not rows of the original A):

$$
\text{Row 3 of }U=(\text{Row 3 of }A)-\ell_{31}(\text{Row 1 of }U)-\ell_{32}(\text{Row 2 of }U).\tag{3}
$$

Rewrite this equation to see that the row $[\ell_{31}\ \ell_{32}\ 1]$ is multiplying the matrix $U$:

$$
\text{Row 3 of }A=\ell_{31}(\text{Row 1 of }U)+\ell_{32}(\text{Row 2 of }U)+1(\text{Row 3 of }U).\tag{4}
$$

This is exactly row 3 of $A=LU$. That row of $L$ holds $\ell_{31}$, $\ell_{32}$, 1. All rows look like this, whatever the size of $A$. With no row exchanges, we have $A=LU$.

<!-- page 71 -->

# Second Proof of $A=LU$: Multiply Columns Times Rows

I would like to present another proof of $A=LU$. The idea is to see elimination as removing one column of $L$ times one row of $U$ from $A$. The problem becomes one size smaller. Elimination begins with pivot row = row 1 of $A$. We multiply that pivot row by the numbers $\ell_{21}$ and $\ell_{31}$ and eventually $\ell_{n1}$. Then we subtract from row 2 and row 3 and eventually row $n$ of $A$. By choosing $\ell_{21}=a_{21}/a_{11}$ and $\ell_{31}=a_{31}/a_{11}$ and eventually $\ell_{n1}=a_{n1}/a_{11}$, the subtraction leaves zeros in column 1.

$$
\text{Step 1 removes }\left[\begin{array}{c}1\text{ (row 1)}\\\ell_{21}\text{(row 1)}\\\ell_{31}\text{(row 1)}\\\ell_{41}\text{(row 1)}\end{array}\right]\text{ from }A\text{ to leave }A_{2}=\left[\begin{array}{c c c c}0&0&0&0\\0&\times&\times&\times\\0&\times&\times&\times\\0&\times&\times&\times\end{array}\right].
$$

Key point: We removed a rank one matrix: column times row. It was the column $\ell_{1}=(1,\ell_{21},\ell_{31},\ell_{41})$ times row 1 of A—the first pivot row $u_{1}$.

Now we face a similar problem for $A_{2}$. And we take a similar step to reach $A_{3}$:

$$
\text{Step 2 removes }\left[\begin{array}{c}0\text{ (row 2 of }A_{2})\\1\text{ (row 2 of }A_{2})\\\ell_{32}(\text{row 2 of }A_{2})\\\ell_{42}(\text{row 2 of }A_{2})\end{array}\right]\text{ from }A_{2}\text{ to leave }\mathbf{A_{3}}=\left[\begin{array}{cccc}0&0&0&0\\0&0&0&0\\0&0&\times&\times\\0&0&\times&\times\end{array}\right].
$$

Row 2 of $A_{2}$ was the second pivot row = second row $u_{2}$ of $U$. We removed a column $\ell_{2}=(0,1,\ell_{32},\ell_{42})$ times that second pivot row. Continuing in the same way, every step removes a column $\ell_{j}$ of $L$ times a pivot row $u_{j}$ of $U$. Now add those pieces back together:

$$
A=\ell_{1}u_{1}+\ell_{2}u_{2}+\cdots+\ell_{n}u_{n}=[\ell_{1}\cdots\ell_{n}]\begin{bmatrix}u_{1}\\\vdots\\u_{n}\end{bmatrix}=LU\tag{5}
$$

That last crucial step was column-row multiplication of $L$ times $U$. This was introduced at the very end of Chapter 1. The Problem Set for this section will review this important way to multiply $LU$—by adding up rank-one matrices (columns of $L$ times rows of $U$).

Notice that $U$ is upper triangular. The pivot row $u_{k}$ begins with $k-1$ zeros. And $L$ is lower triangular with 1's on its main diagonal. Column $\ell_{k}$ also begins with $k-1$ zeros.

<!-- page 72 -->

# Elimination Without Row Exchanges

The next section is going to allow row exchanges $P_{ij}$. They are necessary to move zeros out of the pivot positions. Before we go there, we can answer this basic question: When is $A=LU$ possible with no row exchanges and no zeros in the pivots?

Answer All upper left k by k submatrices of A must be invertible (sizes k = 1 to n).
The reason is that elimination is also factoring every one of those k by k corners of A. Those corner matrices $A_{k}$ agree with $L_{k}U_{k}$ (k by k corners of L and U are invertible).

$$
\begin{bmatrix}A_{k}&*\\ *&*\end{bmatrix}=\begin{bmatrix}L_{k}&0\\ *&*\end{bmatrix}\begin{bmatrix}U_{k}&*\\0&*\end{bmatrix}\text{ tells us that }A_{k}=L_{k}U_{k}.\tag{6}
$$

So each corner matrix $A_{k}$ must be invertible to reach the final form $A=LU$.

# Problem Set 2.3

Problems 1–8 compute the factorization $A=LU$ (and also $A=LDU$).

1 (Important) Forward elimination changes $\left[\begin{array}{cc}1&1\\1&2\end{array}\right]x=b$ to a triangular $\left[\begin{array}{cc}1&1\\0&1\end{array}\right]x=c$:

$$
\begin{array}{c}x+y=5\\x+2y=7\end{array}\quad\longrightarrow\quad\begin{array}{c}x+y=5\\y=2\end{array}\quad\begin{array}{c}\begin{bmatrix}1&1&5\\1&2&7\end{bmatrix}\quad\longrightarrow\quad\begin{bmatrix}1&1&5\\0&1&2\end{bmatrix}\end{array}
$$

That step subtracted $\ell_{21}=$ _____ times row 1 from row 2. The reverse step adds $\ell_{21}$ times row 1 to row 2. The matrix for that reverse step is L = _____. Multiply this L times the triangular system $\begin{bmatrix}1&1\\0&1\end{bmatrix}x_{1}=\begin{bmatrix}5\\2\end{bmatrix}$ to get _____ = _____. In letters, L multiplies $Ux=c$ to give _____.

2 Write down the 2 by 2 triangular systems $Lc=b$ and $Ux=c$ from Problem 1. Check that $c=(5,2)$ solves the first one. Find $x$ that solves the second one.

3 What matrix $E$ puts $A$ into triangular form $EA=U$? Multiply by $E^{-1}=L$ to factor $A$ into $LU$:

$$
A=\begin{bmatrix}2&1&0\\0&4&2\\6&3&5\end{bmatrix}.
$$

4 What two elimination matrices $E_{21}$ and $E_{32}$ put $A$ into upper triangular form $E_{32}E_{21}A=U$? Multiply by $E_{32}^{-1}$ and $E_{21}^{-1}$ to factor $A$ into $LU=E_{21}^{-1}E_{32}^{-1}U$:

$$
A=\begin{bmatrix}1&1&1\\2&4&5\\0&4&0\end{bmatrix}.
$$

<!-- page 73 -->

5 What three elimination matrices $E_{21}$, $E_{31}$, $E_{32}$ put A into its upper triangular form $E_{32}E_{31}E_{21}A=U$? Multiply by $E_{32}^{-1}$, $E_{31}^{-1}$ and $E_{21}^{-1}$ to factor A into L times U:

$$
A=\begin{bmatrix}1&0&1\\2&2&2\\3&4&5\end{bmatrix}\quad\text{and}\quad L=E_{21}^{-1}E_{31}^{-1}E_{32}^{-1}.
$$

6 A and B are symmetric across the diagonal (because 4 = 4). Find their triple factorizations $LDU$ and say how $U$ is related to $L$ for these symmetric matrices:

Symmetric

$$
A=\begin{bmatrix}2&4\\4&11\end{bmatrix}\text{ and }B=\begin{bmatrix}1&4&0\\4&12&4\\0&4&0\end{bmatrix}.
$$

7 (Recommended) Compute $L$ and $U$ for the symmetric matrix $A$:

$$
A=\begin{bmatrix}a&a&a&a\\a&b&b&b\\a&b&c&c\\a&b&c&d\end{bmatrix}.
$$

Find four conditions on $a,b,c,d$ to get $A=LU$ with four pivots.

8 This nonsymmetric matrix will have the same $L$ as in Problem 7:

Find $L$ and $U$ for

$$
A=\begin{bmatrix}a&r&r&r\\a&b&s&s\\a&b&c&t\\a&b&c&d\end{bmatrix}.
$$

Find the four conditions on $a,b,c,d,r,s,t$ to get $A=LU$ with four pivots.

9 Solve the triangular system $Lc=b$ to find $c$. Then solve $Ux=c$ to find $x$:

$$
L=\begin{bmatrix}1&0\\4&1\end{bmatrix}\text{ and }U=\begin{bmatrix}2&4\\0&1\end{bmatrix}\text{ and }\mathbf{b}=\begin{bmatrix}2\\11\end{bmatrix}.
$$

For safety multiply $LU$ and solve $Ax=b$ as usual. Circle $c$ when you see it.

10 Solve $Lc=b$ to find $c$. Then solve $Ux=c$ to find $x$. What was $A$?

$$
L=\begin{bmatrix}1&0&0\\1&1&0\\1&1&1\end{bmatrix}\quad\text{and}\quad U=\begin{bmatrix}1&1&1\\0&1&1\\0&0&1\end{bmatrix}\quad\text{and}\quad\boldsymbol{b}=\begin{bmatrix}4\\5\\6\end{bmatrix}.
$$

<!-- page 74 -->

11 (a) When you apply the usual elimination steps to $L$, what matrix do you reach?

$$
L=\begin{bmatrix}1&0&0\\\ell_{21}&1&0\\\ell_{31}&\ell_{32}&1\end{bmatrix}.
$$

(b) When you apply the same steps to $I$, what matrix do you get?

(c) When you apply the same steps to LU, what matrix do you get?

12 If $A=LDU$ and also $A=L_{1}D_{1}U_{1}$ with all factors invertible, then $L=L_{1}$ and $D=D_{1}$ and $U=U_{1}$. “The three factors are unique.”

Derive the equation $L_{1}^{-1}LD=D_{1}U_{1}U^{-1}$. Are the two sides triangular or diagonal? Deduce $L=L_{1}$ and $U=U_{1}$ (they all have diagonal 1's). Then $D=D_{1}$.

13 Tridiagonal matrices have zero entries except on the main diagonal and the two adjacent diagonals. Factor these into $A=LU$ and $A=LDL^{T}$:

$$
A=\begin{bmatrix}1&1&0\\1&2&1\\0&1&2\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}a&a&0\\a&a+b&b\\0&b&b+c\end{bmatrix}.
$$

14 If $A$ and $B$ have nonzeros in the positions marked by $x$, which zeros (marked by 0) stay zero in their factors $L$ and $U$.?

$$
A=\begin{bmatrix}x&x&x&x\\x&x&x&0\\0&x&x&x\\0&0&x&x\end{bmatrix}\qquad B=\begin{bmatrix}x&x&x&0\\x&x&0&x\\x&0&x&x\\0&x&x&x\end{bmatrix}.
$$

15 Easy but important. If A has pivots 5, 9, 3 with no row exchanges, what are the pivots for the upper left 2 by 2 submatrix $A_{2}$ (without row 3 and column 3 of A)?

16 The second proof of $A=LU$ removes which three rank 1 matrices adding to $A?$

$$
A=\begin{bmatrix}1&2&0\\1&5&1\\0&6&4\end{bmatrix}=\ell_{1}\boldsymbol{u}_{1}+\ell_{2}\boldsymbol{u}_{2}+\ell_{3}\boldsymbol{u}_{3}=LU!\quad\text{Columns multiply rows}
$$

17 Multiply $L^{T}L$ and $LL^{T}$ by columns times rows when the 3 by 3 lower triangular $L$ has six 1's.

<!-- page 75 -->

# 2.4 Permutations and Transposes

1 A permutation matrix $P$ has the same rows as $I$ (in any order). There are $n!$ different orders.

2 Then P times x puts the components $x_{1}$ to $x_{n}$ in that new order. And $P^{T}$ equals $P^{-1}$.
3 Columns of A are rows of $A^{T}$. The transposes of Ax and AB are $x^{T}A^{T}$ and $B^{T}A^{T}$.
4 The idea behind $A^{T}$ is that $Ax\cdot y=x\cdot A^{T}y$ because $(Ax)^{T}y=x^{T}A^{T}y=x^{T}(A^{T}y)$.
5 A symmetric matrix has $S^{T}=S$. The products $A^{T}A$ and $AA^{T}$ are always symmetric.

# Permutations

Permutation matrices have a 1 in every row and a 1 in every column. All other entries are zero. When this matrix $P$ multiplies a vector, it changes the order of its components:

P has the rows of I

$$
P\boldsymbol{x}=\left[\begin{array}{c c c}0&0&\mathbf{1}\\\mathbf{1}&0&0\\0&\mathbf{1}&0\end{array}\right]\left[\begin{array}{c}x_{1}\\x_{2}\\x_{3}\end{array}\right]=\left[\begin{array}{c}\boldsymbol{x_{3}}\\\boldsymbol{x_{1}}\\\boldsymbol{x_{2}}\end{array}\right]
$$

For this example, $P$ shifts $x_{1}$ to second position. If we repeat, $P^{2}$ shifts $x_{1}$ to third position. Then $P^{3}=I$ and we recover the order $x_{1},x_{2},x_{3}$. $P$, $P^{2}$, and $I$ are permutations.

Shuffling a deck of cards would be a permutation of size $n=52$. Persi Diaconis proved that a new deck is well shuffled after 7 random permutations.

There are $3!=6$ permutation matrices of size 3, and $4!=24$ permutations of size 4. Here are specific tasks for these 4 by 4 permutations, when they multiply a vector $x$:

<table><tr><td>Px reverses the order to x_4, x_3, x_2, x_1</td><td>\(\begin{bmatrix} 0 & 0 & 0 & 1 0 & 0 & 1 & 0 0 & 1 & 0 & 0 1 & 0 & 0 & 0 \end{bmatrix}\)</td><td>\(x_4\) stays fixed Input x_1, x_2, x_3, x_4 output x_3, x_1, x_2, x_4</td><td>\(\begin{bmatrix} 0 & 0 & 1 & 0 1 & 0 & 0 & 0 0 & 1 & 0 & 0 0 & 0 & 0 & 1 \end{bmatrix}\)</td></tr><tr><td>\(P^2 = I\)</td><td>\(P^3 = I\)</td><td>\(P^3 = I\)</td><td>\(P^3 = I\)</td></tr><tr><td>Circular shift Input x_1, x_2, x_3, x_4 output x_4, x_1, x_2, x_3</td><td>\(\begin{bmatrix} 0 & 0 & 0 & 1 1 & 0 & 0 & 0 0 & 1 & 0 & 0 0 & 0 & 1 & 0 \end{bmatrix}\)</td><td>Evens before odds \(x_0, x_2\) before \(x_1, x_3\) Fast Fourier Transform Number from 0 to 3</td><td>\(\begin{bmatrix} 1 & 0 & 0 & 0 0 & 0 & 1 & 0 0 & 1 & 0 & 0 0 & 0 & 0 & 1 \end{bmatrix}\)</td></tr><tr><td>\(P^4 = I\)</td><td>\(P^4 = I\)</td><td>\(P^4 = I\)</td><td>\(P^4 = I\)</td></tr></table>

Circular shift Input $x_{1},x_{2},x_{3},x_{4}$ output $x_{4},x_{1},x_{2},x_{3}$ $P^{4}=I$ $\left[\begin{array}{l l l l}0&0&0&1\\1&0&0&0\\0&1&0&0\\0&0&1&0\end{array}\right]$ Evens before odds $x_{0},x_{2}$ before $x_{1},x_{3}$ Fast Fourier Transform Number from 0 to 3

Half of the $n!$ permutations of size $n$ are “even” and half are “odd”. An even permutation needs an even number of simple row exchanges to reach the matrix $I$. The last example (1 exchange) was odd. The first example (exchange 1 and 4, exchange 2 and 3) was even.

$$
\begin{array}{l}\textbf{The rows of any }P\textbf{ are}\\\textbf{the columns of }P^{-1}=P^{\mathbf{T}}\\P^{\mathbf{T}}=\textbf{“ transpose of }P\textbf{”}\end{array}\quad P^{\mathbf{T}}P=\begin{bmatrix}0&1&0\\0&0&1\\1&0&0\end{bmatrix}\begin{bmatrix}0&0&1\\1&0&0\\0&1&0\end{bmatrix}=\begin{bmatrix}1&&\\&1&\\&&1\end{bmatrix}=I
$$

<!-- page 76 -->

# Properties of Permutation Matrices

1. The $n$ 1's appear in $n$ different rows and $n$ different columns of $P$.

2. The columns of $P$ are orthogonal: dot products between columns are all zero.

3. The product $P_{1}P_{2}$ of permutations is a permutation. So is the inverse of P.

4. If $A$ is invertible, there is a permutation $P$ to order its rows in advance, so that elimination on $PA$ meets no zeros in the pivot positions. Then $PA=LU$.

# The $PA=LU$ Factorization : Row Exchanges from $P$

An example will show how elimination can often succeed, even when a zero appears in the pivot position. Suppose elimination starts with 1 as the first pivot. Subtracting 2 times row 1 produces 0 as an unacceptable second pivot:

$$
A=\left[\begin{array}{l l l}1&2&a\\2&4&b\\3&7&c\end{array}\right]\xrightarrow{\boldsymbol{E}}\left[\begin{array}{l l l}1&2&a\\0&\boldsymbol{0}&b-2a\\0&\boldsymbol{1}&c-3a\end{array}\right]\xrightarrow{\boldsymbol{P}}\left[\begin{array}{l l l}1&2&a\\0&\boldsymbol{1}&c-3a\\0&\boldsymbol{0}&b-2a\end{array}\right]=\boldsymbol{U}
$$

In spite of that zero, this $A$ can be invertible. To rescue elimination, $P$ exchanged row 2 with row 3. That brings 1 into the second pivot as shown. So we can continue.
$A$ is invertible if and only if $b-2a$ is not zero in the third pivot. If $b=2a$, then row 2 of $A$ equals 2 (row 1 of $A$). In that case, $A$ is surely not invertible.

We can exchange rows 2 and 3 first to get $PA$. Then $LU$ factorization becomes $PA=LU$. The matrix $PA$ sails through elimination without seeing that zero pivot.

$$
\begin{array}{c}\left[\begin{array}{ccc}1&0&0\\0&0&1\\0&1&0\end{array}\right]\left[\begin{array}{ccc}1&2&a\\2&4&b\\3&7&c\end{array}\right]=\left[\begin{array}{ccc}1&2&a\\3&7&c\\2&4&b\end{array}\right]=\left[\begin{array}{ccc}1&0&0\\3&1&0\\2&0&1\end{array}\right]\left[\begin{array}{ccc}1&2&a\\0&1&c-3a\\0&0&b-2a\end{array}\right]\\P\qquad A\qquad PA\qquad L\qquad U\end{array}
$$

In principle we might need several row exchanges. Then the overall permutation $P$ includes them all, and still produces $PA=LU$. Daniel Drucker showed me a neat way to keep track of $P$, by adding a special 1 2 3 column to the matrix $A$. That column tracks the original row numbers, as rows are exchanged. Here the final permutation $P$ is 1 3 2.

$$
\left[\begin{array}{l l l l}1&2&a&\mathbf{1}\\2&4&b&\mathbf{2}\\3&7&c&\mathbf{3}\end{array}\right]\xrightarrow{}\left[\begin{array}{l l l l}1&2&a&\mathbf{1}\\0&\mathbf{0}&b-2a&\mathbf{2}\\0&\mathbf{1}&c-3a&\mathbf{3}\end{array}\right]\xrightarrow{}\left[\begin{array}{l l l l}1&2&a&\mathbf{1}\\0&\mathbf{1}&c-3a&\mathbf{3}\\0&\mathbf{0}&b-2a&\mathbf{2}\end{array}\right].P_{\mathbf{132}}\text{ is }\left[\begin{array}{l l l l}\mathbf{1}&0&0\\0&0&\mathbf{1}\\0&\mathbf{1}&0\end{array}\right]
$$

<!-- page 77 -->

# "Partial Pivoting" to Reduce Roundoff Errors

Every good code for elimination allows for extra row exchanges that add safety. Small pivots are unsafe! The code does not blindly accept a small pivot when a larger number appears below it (in the same column). The computation is more stable if we exchange those rows, to produce the largest possible number in the pivot.

This example has first pivot equal to 1, but column 1 offers larger numbers 2 and 3. The code will choose the largest number 3 as the first pivot: exchange rows 1 and 3. The order of rows is tracked by the last column * which is not part of the matrix.

$$
\begin{array}{c}\left[\begin{array}{cccc}1&2&a&1\\2&4&b&2\\3&7&c&3\end{array}\right]\xrightarrow{\boldsymbol{P}}\left[\begin{array}{cccc}3&7&c&3\\2&4&b&2\\1&2&a&1\end{array}\right]\to\left[\begin{array}{cccc}3&7&c&3\\0&-\frac{2}{3}&b-\frac{2}{3}c&2\\0&-\frac{1}{3}&a-\frac{1}{3}c&1\end{array}\right]\to\left[\begin{array}{cccc}3&7&c&3\\0&-\frac{2}{3}&b-\frac{2}{3}c&2\\0&0&a-\frac{1}{2}b&1\end{array}\right]\\A*\quad U*\quad\text{This example has }P=\left[\begin{array}{cccc}0&0&1\\0&1&0\\1&0&0\end{array}\right]\text{ and }L=\left[\begin{array}{cccc}1&0&0\\\frac{2}{3}&1&0\\\frac{1}{3}&\frac{1}{2}&1\end{array}\right]\text{ with }PA=LU.\end{array}
$$

All entries of $L$ are $\leq1$ when we make each pivot larger than all the numbers below it.

# PAQ Has Row Permutation P and Column Permutation Q

Start with a 3 by 3 matrix $A$. Reorder its rows $1,2,3$ by $P$ in the new order $2,3,1$:

$$
P=\left[\begin{array}{l l l}0&1&0\\0&0&1\\\mathbf{1}&0&0\end{array}\right]\quad PA=\left[\begin{array}{l l l}a_{21}&a_{22}&a_{23}\\a_{31}&a_{32}&a_{33}\\a_{11}&a_{12}&a_{13}\end{array}\right]\tag{1}
$$

The column indices are still in their original order 1, 2, 3. Now reorder those columns by $Q$ in the order 3, 2, 1. For column permutations $Q$ follows $PA$ to give $PAQ$:

$$
Q=\left[\begin{array}{l l 0\quad0\quad1\\0\quad1\quad0\\\mathbf{1}\quad0\quad0\end{array}\right]\qquad PAQ=\left[\begin{array}{l l l}a_{23}\quad a_{22}\quad a_{21}\\a_{33}\quad a_{32}\quad a_{31}\\a_{13}\quad a_{12}\quad a_{11}\end{array}\right]\tag{2}
$$

Please notice $PAQ$. It has row subscripts 2, 3, 1 and column subscripts 3, 2, 1. We had 6 row orders $P$ to choose from and 6 column orders $Q$. That makes 36 different matrices $PAQ$.

Question: Are those all the possible permutations of the 9 numbers in A? Absolutely not. Nine numbers have 9! = 362,880 possible orders. Our matrices $PAQ$ are very special, because the first index 2 or 3 or 1 is constant on each row. And the second index 3 or 2 or 1 is constant down each column. For the column spaces, does $\mathbf{C}(PAQ)$ equal $\mathbf{C}(A)$?

<!-- page 78 -->

# The Transpose of A

We need one more matrix, and fortunately it is much simpler than the inverse. It is the “transpose” of $A$, which is denoted by $A^{T}$. The columns of $A^{T}$ are the rows of $A$.
When $A$ is an $m$ by $n$ matrix, the transpose is $n$ by $m$. Then 2 by 3 becomes 3 by 2.

When $A$ is an $m$ by $n$ matrix, the transpose is $n$ by $m$. Then 2 by 3 becomes 3 by 2.

Transpose

$$
\text{If}\quad\boldsymbol{A}=\begin{bmatrix}\boldsymbol{1}&\boldsymbol{2}&\boldsymbol{3}\\0&0&4\end{bmatrix}\quad\text{then}\quad\boldsymbol{A}^{\text{T}}=\begin{bmatrix}\boldsymbol{1}&0\\\boldsymbol{2}&0\\\boldsymbol{3}&4\end{bmatrix}.
$$

You can write the rows of $A$ into the columns of $A^{\mathrm{T}}$. Or you can write the columns of $A$ into the rows of $A^{\mathrm{T}}$. The matrix “flips over” its main diagonal. The entry in row $i$, column $j$ of $A^{\mathrm{T}}$ comes from row $j$, column $i$ of the original $A$:

Rows of $A$ become columns of $A^{\mathrm{T}}$

$$
(A^{\mathrm{T}})_{ij}=A_{ji}
$$

The transpose of a lower triangular matrix is upper triangular. The transpose of $A^{T}$ is $A$. Note MATLAB's symbol for $A^{T}$ is $A'$. Typing $[1\ 2\ 3]$ gives a row vector and the column vector is $v=[1\ 2\ 3]'$. The matrix $M$ with second column $w=[4\ 5\ 6]'$ is $M=[v\ w]$. Quicker to enter by rows and transpose: $M=[1\ 2\ 3;\ 4\ 5\ 6]'$.

The rules for transposes are very direct. We can transpose $A+B$ to get $(A+B)^{\mathrm{T}}$. Or we can transpose $A$ and $B$ separately, and then add $A^{\mathrm{T}}+B^{\mathrm{T}}$—with the same result.

The serious questions are about the transposes of a product $AB$ and an inverse $A^{-1}$:

<table><tr><td>Sum</td><td>The transpose of</td><td>A + B</td><td>is</td><td>$A^{T}+B^{T}$.</td><td>(1)</td></tr><tr><td>Product</td><td>The transpose of</td><td>AB</td><td>is</td><td>$(AB)^{T}=B^{T}A^{T}$.</td><td>(2)</td></tr><tr><td>Inverse</td><td>The transpose of</td><td>$A^{-1}$</td><td>is</td><td>$(A^{-1})^{T}=(A^{T})^{-1}$.</td><td>(3)</td></tr></table>

Notice especially how $B^{\mathrm{T}}A^{\mathrm{T}}$ comes in reverse order. For inverses, this reverse order was quick to check: $B^{-1}A^{-1}$ times $AB$ produces $I$ because $A^{-1}A=B^{-1}B=I$. To understand $(AB)^{\mathrm{T}}=B^{\mathrm{T}}A^{\mathrm{T}}$, start with $(A\boldsymbol{x})^{\mathrm{T}}=\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}$ when $B$ is just a vector:

$A_{\boldsymbol{x}}$ combines the columns of $A$ while $\boldsymbol{x}^{\mathrm{T}}A^{\mathrm{T}}$ combines the rows of $A^{\mathrm{T}}$.

It is the same combination of the same vectors! In $A$ they are columns, in $A^{T}$ they are rows. So the transpose of the column $Ax$ is the row $x^{T}A^{T}$. That fits our formula $(Ax)^{T}=x^{T}A^{T}$. Now we can prove $(AB)^{T}=B^{T}A^{T}$, when $B$ has several columns.

If $B$ has two columns $x_{1}$ and $x_{2}$, apply the same idea to each column. The columns of $AB$ are $Ax_{1}$ and $Ax_{2}$. Their transposes $x^{\mathrm{T}}A^{\mathrm{T}}$ appear correctly in the rows of $B^{\mathrm{T}}A^{\mathrm{T}}$:

Transposing $AB=\begin{bmatrix}A\boldsymbol{x}_{1}&A\boldsymbol{x}_{2}&\cdots\end{bmatrix}$ gives $\begin{bmatrix}\boldsymbol{x}_{1}^{\mathrm{T}}A^{\mathrm{T}}\\\boldsymbol{x}_{2}^{\mathrm{T}}A^{\mathrm{T}}\\\vdots\end{bmatrix}$ which is $B^{\mathrm{T}}A^{\mathrm{T}}$. (6)

<!-- page 79 -->

The right answer $B^{T}A^{T}$ comes out a row at a time. Here are numbers in $(AB)^{T}=B^{T}A^{T}$:

$$
AB=\begin{bmatrix}1&0\\1&1\end{bmatrix}\begin{bmatrix}5&0\\4&1\end{bmatrix}=\begin{bmatrix}5&0\\9&1\end{bmatrix}\quad\text{and}\quad B^{T}A^{T}=\begin{bmatrix}5&4\\0&1\end{bmatrix}\begin{bmatrix}1&1\\0&1\end{bmatrix}=\begin{bmatrix}5&9\\0&1\end{bmatrix}.
$$

The reverse order rule extends to three or more factors: $(ABC)^{\mathrm{T}}$ equals $C^{\mathrm{T}}B^{\mathrm{T}}A^{\mathrm{T}}$.

Now apply this product rule by transposing both sides of $A^{-1}A=I$. On one side, $I^{\mathrm{T}}$ is $I$. We confirm the rule that $(A^{-1})^{\mathrm{T}}$ is the inverse of $A^{\mathrm{T}}$.

Transpose of inverse $A^{-1}A=I$ is transposed to $A^{T}(A^{-1})^{T}=I.$ (7)

Similarly $AA^{-1}=I$ leads to $(A^{-1})^{T}A^{T}=I$. We can invert the transpose or we can transpose the inverse. Notice especially: $A^{T}$ is invertible exactly when $A$ is invertible.

The inverse of $A=\begin{bmatrix}1&0\\6&1\end{bmatrix}$ is $A^{-1}=\begin{bmatrix}1&0\\-6&1\end{bmatrix}$. The transpose is $A^{T}=\begin{bmatrix}1&6\\0&1\end{bmatrix}$. $(A^{-1})^{T}$ and $(A^{T})^{-1}$ are both equal to $\begin{bmatrix}1&-6\\0&1\end{bmatrix}$.

# The Meaning of Inner Products

The dot product (inner product) of $x$ and $y$ is the sum of numbers $x_{i}y_{i}$. Now we have a better way to write $x\cdot y$, without using that unprofessional dot. Use matrix notation $x^{\mathrm{T}}y$:

$^{T}$ is inside The dot product or inner product is $x^{T}y$ $(1\times n)(n\times1)=1\times1$

$^{T}$ is outside The rank one product or outer product is $xy^{T}$ $(n\times1)(1\times n)=n\times n$
$x^{T}y$ is a number, $xy^{T}$ is a matrix. Quantum mechanics would write those as $<x|y>$ (inner) and $|x><y|$ (outer). Possibly our universe is governed by linear algebra? Here are three more examples where the inner product has meaning:

From mechanics $\text{Work}=(\text{Movements})\,(\text{Forces})=\boldsymbol{x}^{\text{T}}\boldsymbol{f}$

From circuits Heat loss = (Voltage drops) (Currents) = $e^{T}y$

From economics $Income=(Quantities)(Prices)=q^{T}p$

We are really close to the heart of applied mathematics, and there is one more point to emphasize. It is the deeper connection between inner products and the transpose of $A$.

We defined $A^{\mathrm{T}}$ by flipping the matrix across its main diagonal. That's not mathematics. There is a better definition. $A^{\mathrm{T}}$ is the matrix that makes these inner products equal:

$(Ax)^{\mathrm{T}}y=x^{\mathrm{T}}(A^{\mathrm{T}}y)$ Inner product of Ax with $y$ = Inner product of $x$ with $A^{\mathrm{T}}y$

<!-- page 80 -->

Example 1 Start with $A=\begin{bmatrix}-1&1&0\\0&-1&1\end{bmatrix}$ $x=\begin{bmatrix}x_{1}\\x_{2}\\x_{3}\end{bmatrix}$ $y=\begin{bmatrix}y_{1}\\y_{2}\end{bmatrix}$

On one side we have $A\boldsymbol{x}$ multiplying $\boldsymbol{y}$ to produce $(x_{2}-x_{1})y_{1}+(x_{3}-x_{2})y_{2}$ That is the same as $x_{1}(-y_{1})+x_{2}(y_{1}-y_{2})+x_{3}(y_{2})$. Now $\boldsymbol{x}$ is multiplying $A^{\mathrm{T}}\boldsymbol{y}$.

$$
A^{\text{T}}y=\left[\begin{array}{c c}{-1}&{0}\\ {1}&{-1}\\ {0}&{1}\end{array}\right]\left[\begin{array}{c}{y_{1}}\\ {y_{2}}\end{array}\right]=\left[\begin{array}{c}{-y_{1}}\\ {y_{1}-y_{2}}\\ {y_{2}}\end{array}\right]\begin{array}{c}(Ax)^{\text{T}}y\\=\\x^{\text{T}}(A^{\text{T}}y)\end{array}
$$

Example 2 Will you allow a little calculus? It is important or I wouldn't leave linear algebra. (This is linear algebra for functions.) Change the matrix to a derivative: $A=d/dt$. The transpose of $d/dt$ comes from the rule that $(Ax)^{\mathrm{T}}y=x^{\mathrm{T}}(A^{\mathrm{T}}y)$. First, the dot product $x^{\mathrm{T}}y$ changes from $x_{1}y_{1}+\cdots+x_{n}y_{n}$ to an integral of $x(t)y(t)$.

Inner product of functions $x$ and $y$

$$
x^{\text{T}}y=\int_{-\infty}^{\infty}x(t)y(t)dt\text{ by definition }\tag{8}
$$

$$
\text{\bf Transpose rule for functions}(A\boldsymbol{x})^{\mathrm{T}}\boldsymbol{y}=\boldsymbol{x}^{\mathrm{T}}(A^{\mathrm{T}}\boldsymbol{y})
$$

$$
\int_{-\infty}^{\infty}\frac{dx}{dt}y(t)dt=\int_{-\infty}^{\infty}x(t)\left(-\frac{dy}{dt}\right)dt\tag{9}
$$

I hope you recognize “integration by parts”. The derivative $A$ moves from the first function $x(t)$ to the second function $y(t)$. During that move, a minus sign appears. This tells us that the transpose of $A=d/dt$ is $A^{T}=-A=-d/dt$.

The derivative is anti-symmetric. Symmetric matrices have $A^{\mathrm{T}}=A$, anti-symmetric matrices have $A^{\mathrm{T}}=-A$. In some way, the 2 by 3 difference matrix in Example 1 followed this pattern. The 3 by 2 matrix $A^{\mathrm{T}}$ was minus a difference matrix. It produced $y_{1}-y_{2}$ in the middle component of $A^{\mathrm{T}}\mathbf{y}$ instead of the difference $y_{2}-y_{1}$.

Integration by parts is deceptively important and not just a trick. I left out boundary conditions by assuming that $x(-\infty)$ and $x(+\infty)$ are zero.

# Symmetric Matrices

For a symmetric matrix, transposing $A$ to $A^{T}$ produces no change. In this case $A^{T}$ equals $A$. Its $(j,i)$ entry across the main diagonal equals its $(i,j)$ entry. In my opinion, these are the most important matrices of all. We give symmetric matrices the special letter $S$.

A symmetric matrix has $S^{T}=S$. This means that every $s_{ji}=s_{ij}$.

Symmetric matrices

$$
S=\begin{bmatrix}1&2\\2&5\end{bmatrix}=S^{T}\quad\text{and}\quad D=\begin{bmatrix}1&0\\0&10\end{bmatrix}=D^{T}.
$$

The inverse of a symmetric matrix is a symmetric matrix. The transpose of $S^{-1}$ is $(S^{-1})^{T}=(S^{T})^{-1}=S^{-1}$. When $S$ is invertible, this says that $S^{-1}$ is symmetric.

<!-- page 81 -->

Symmetric inverses

$$
S^{-1}=\begin{bmatrix}5&-2\\-2&1\end{bmatrix}\quad\text{and}\quad D^{-1}=\begin{bmatrix}1&0\\0&0.1\end{bmatrix}.
$$

Next we will produce a symmetric matrix $S$ by multiplying any matrix $A$ by $A^{T}$.

# Symmetric Products $A^{T}A$ and $AA^{T}$ and $LDL^{T}$

Choose any matrix $A$, probably rectangular. Multiply $A^{T}$ times $A$. Then the product $S=A^{T}A$ is automatically a square symmetric matrix :

The transpose of $A^{T}A$ is $A^{T}(A^{T})^{T}$ which is $A^{T}A$ again. (10)

The matrix $AA^{\mathrm{T}}$ is also symmetric. (The shapes of $A$ and $A^{\mathrm{T}}$ allow multiplication.) But $AA^{\mathrm{T}}$ is a different matrix from $A^{\mathrm{T}}A$. In our experience, most scientific problems that start with a rectangular matrix $A$ end up with $A^{\mathrm{T}}A$ or $AA^{\mathrm{T}}$ or both. As in least squares.

Example 3 Multiply $A=\begin{bmatrix}-1&1&0\\0&-1&1\end{bmatrix}$ times $A^{T}=\begin{bmatrix}-1&0\\1&-1\\0&1\end{bmatrix}$ in both orders.

$AA^{T}=\begin{bmatrix}2&-1\\-1&2\end{bmatrix}$ and $A^{T}A=\begin{bmatrix}1&-1&0\\-1&2&-1\\0&-1&1\end{bmatrix}$ are both symmetric matrices.

The product $AA^{\mathrm{T}}$ is $m$ by $m$. In the opposite order, $A^{\mathrm{T}}A$ is $n$ by $n$. Both are symmetric, with positive diagonal (why ?). But even if $m=n$, it is very likely that $A^{\mathrm{T}}A\neq AA^{\mathrm{T}}$.

Symmetric matrices in elimination $S^{T}=S$ makes elimination twice as fast. We can work with half the matrix (plus the diagonal). The symmetry is in the triple product $S=LDL^{T}$. The diagonal matrix $D$ of pivots can be divided out, to leave $U=L^{T}$.

$$
\begin{bmatrix}1&2\\2&7\end{bmatrix}=\begin{bmatrix}1&0\\2&1\end{bmatrix}\begin{bmatrix}1&2\\0&3\end{bmatrix}
$$

L U misses the symmetry of S

Divide the pivots 1, 3 out of $U$

$$
\begin{bmatrix}1&2\\2&7\end{bmatrix}=\begin{bmatrix}\mathbf{1}&0\\\mathbf{2}&\mathbf{1}\end{bmatrix}\begin{bmatrix}1&0\\0&3\end{bmatrix}\begin{bmatrix}\mathbf{1}&\mathbf{2}\\0&\mathbf{1}\end{bmatrix}
$$

$S=LDL^{T}$ captures the symmetry
Pivots in $D$. Now $U$ is the transpose of $L$

Example 4 For a rectangular A, this saddle-point matrix S is symmetric and important:

Block matrix
from least squares

$$
S=\begin{bmatrix}I&A\\A^{\mathrm{T}}&0\end{bmatrix}=S^{\mathrm{T}}\text{ has size }m+n.
$$

Apply block elimination to find a block factorization $S=LDL^{T}$. Then test invertibility :

Block elimination
Subtract $A^{T}(row1)$ $S=\begin{bmatrix}I&A\\A^{T}&0\end{bmatrix}$ goes to $\begin{bmatrix}I&A\\0&-A^{T}A\end{bmatrix}$. This is U.

The block pivot matrix $D$ contains $I$ and $-A^{T}A$. Then $L$ and $L^{T}$ contain $A^{T}$ and $A$:

Block factorization $S=LDL^{T}=\begin{bmatrix}I&0\\A^{T}&I\end{bmatrix}\begin{bmatrix}I&0\\0&-A^{T}A\end{bmatrix}\begin{bmatrix}I&A\\0&I\end{bmatrix}$.

$S$ is invertible $\iff A^{T}A$ is invertible $\iff Ax\neq0$ whenever $x\neq0$

<!-- page 82 -->

# Problem Set 2.4

Questions 1–7 are about the rules for transpose matrices.

1 Find $A^{T}$ and $A^{-1}$ and $(A^{-1})^{T}$ and $(A^{T})^{-1}$ for $A=\begin{bmatrix}1&0\\9&3\end{bmatrix}$ and $\begin{bmatrix}1&c\\c&0\end{bmatrix}$.

2 Verify that $(AB)^{\mathrm{T}}$ equals $B^{\mathrm{T}}A^{\mathrm{T}}$ but those are different from $A^{\mathrm{T}}B^{\mathrm{T}}$:

$A=\begin{bmatrix}1&0\\2&1\end{bmatrix}\quad B=\begin{bmatrix}1&3\\0&1\end{bmatrix}\quad AB=\begin{bmatrix}1&3\\2&7\end{bmatrix}.$

Show also that $AA^{\mathrm{T}}$ is different from $A^{\mathrm{T}}A$. But both of those matrices are _____.

3 (a) The matrix $((AB)^{-1})^{T}$ comes from $(A^{-1})^{T}$ and $(B^{-1})^{T}$. In what order?
(b) If $U$ is upper triangular then $(U^{-1})^{T}$ is _____ triangular.

4 Show that $A^{2}=0$ is possible but $A^{T}A=0$ is not possible (unless $A$ = zero matrix).

5 (a) Compute the number $x^{T}Ay=\begin{bmatrix}0&1\end{bmatrix}\begin{bmatrix}1&2&3\\4&5&6\end{bmatrix}\begin{bmatrix}0\\1\\0\end{bmatrix}=$ ___.

(b) This is the row $x^{\mathrm{T}}A=\_$ times the column $y=(0,1,0)$.

(c) This is the row $x^{T}=[0\ 1]$ times the column $Ay=$ ___.

6 The transpose of a block matrix $M=\begin{bmatrix}A&B\\C&D\end{bmatrix}$ is $M^{T}=\underline{\hspace{2.5em}}$ if A, D are square. Under what conditions on A, B, C, D is this block matrix symmetric?

7 True or false :

(a) The block matrix $\begin{bmatrix}0&A\\A&0\end{bmatrix}$ is automatically symmetric.
(b) If $A$ and $B$ are symmetric then their product $AB$ is symmetric.
(c) If $A$ is not symmetric then $A^{-1}$ is not symmetric.
(d) When $A$, $B$, $C$ are symmetric, the transpose of $ABC$ is $CBA$.

# Questions 8–15 are about permutation matrices.

8 Why are there $n!$ permutation matrices of order $n$?

9 If $P_{1}$ and $P_{2}$ are permutation matrices, so is $P_{1}P_{2}$. This still has the rows of $I$ in some order. Give examples with $P_{1}P_{2}\neq P_{2}P_{1}$ and $P_{3}P_{4}=P_{4}P_{3}$.

10 There are 12 “even” permutations of $(1,2,3,4)$, with an even number of exchanges. Two of them are $(1,2,3,4)$ with zero exchanges and $(4,3,2,1)$ with 2 exchanges. List the other ten. Instead of writing each 4 by 4 matrix, just order the numbers.

11 If $P$ has 1's on the antidiagonal from $(1,n)$ to $(n,1)$, describe $PAP$. Note $P=P^{T}$.

<!-- page 83 -->

12 Explain why the dot product of $x$ and $y$ equals the dot product of $Px$ and $Py$. Then $(Px)^{\mathrm{T}}(Py)=x^{\mathrm{T}}y$ tells us that $P^{T}P=I$ for any permutation. With $x=(1,2,3)$ and $y=(1,4,2)$ choose $P$ to show that $Px\cdot y$ is not always $x\cdot Py$.

13 Which permutation makes $PA$ upper triangular? Which permutations make $P_{1}AP_{2}$ lower triangular? Multiplying A on the right by $P_{2}$ exchanges the _____ of A.

$$
A=\left[\begin{array}{l l l}{0}&{0}&{6}\\ {1}&{2}&{3}\\ {0}&{4}&{5}\end{array}\right].
$$

14 Find a 3 by 3 permutation matrix with $P^{3}=I$ (but not $P=I$). Why can't $P$ simply exchange two rows? Find a 4 by 4 permutation $\widehat{P}$ with $\widehat{P}^{4}\neq I$.

15 All row exchange matrices are symmetric: $P^{T}=P$. Then $P^{T}P=I$ becomes $P^{2}=I$. Other permutation matrices may or may not be symmetric.

(a) If $P$ sends row 1 to row 4, then $P^{T}$ sends row _____ to row _____. When $P^{T}=P$ the row exchanges come in pairs with no overlap.

(b) Find a $4$ by $4$ example with $P^{T}=P$ that moves all four rows.

# Questions 16–18 are about symmetric matrices and their factorizations.

16 If $A=A^{\mathrm{T}}$ and $B=B^{\mathrm{T}}$, which of these matrices are certainly symmetric?

(a) $A^{2}-B^{2}$

(b) $(A+B)(A-B)$

(c) $ABA$

(d) $ABAB$.

17 (a) How many entries of $S$ can be chosen independently, if $S=S^{T}$ is 5 by 5?
(b) How do $L$ and $D$ (still 5 by 5) give the same number of choices in $LDL^{T}$?
(c) How many entries can be chosen if $A$ is skew-symmetric? ($A^{T}=-A$).
(d) Why does $A^{T}A$ have no negative numbers on its diagonal?

18 Factor these symmetric matrices into $S=LDL^{T}$. The pivot matrix $D$ is diagonal:

$$
S=\begin{bmatrix}1&3\\3&2\end{bmatrix}\quad\text{and}\quad S=\begin{bmatrix}1&b\\b&c\end{bmatrix}\quad\text{and}\quad S=\begin{bmatrix}2&-1&0\\-1&2&-1\\0&-1&2\end{bmatrix}.
$$

19 Find the $PA=LU$ factorizations (and check them) for

$$
A=\begin{bmatrix}0&1&1\\1&0&1\\2&3&4\end{bmatrix}\quad\text{and}\quad A=\begin{bmatrix}1&2&0\\2&4&1\\1&1&1\end{bmatrix}.
$$

20 Find a 4 by 4 permutation matrix (call it A) that needs 3 row exchanges to reach the end of elimination. For this matrix, what are its factors P, L, and U?

<!-- page 84 -->

21 Prove that the identity matrix cannot be the product of three row exchanges (or five). It can be the product of two exchanges (or four).

22 If every row of a 4 by 4 matrix contains the numbers 0, 1, 2, 3 in some order, can the matrix be symmetric?

23 Start with 9 entries in a 3 by 3 matrix $A$. Prove that no reordering of rows and reordering of columns can produce $A^{T}$. (Watch the diagonal entries.)

24 Wires go between Boston, Chicago, and Seattle. Those cities are at voltages $x_{B}$, $x_{C}$, $x_{S}$. With unit resistances between cities, the currents between cities are in y:

$$
\boldsymbol{y}=A\boldsymbol{x}\quad\text{is}\quad\begin{bmatrix}y_{BC}\\y_{CS}\\y_{BS}\end{bmatrix}=\begin{bmatrix}1&-1&0\\0&1&-1\\1&0&-1\end{bmatrix}\begin{bmatrix}x_{B}\\x_{C}\\x_{S}\end{bmatrix}.
$$

(a) Find the total currents $A^{\mathrm{T}}\boldsymbol{y}$ out of the three cities.

(b) Verify that $(Ax)^{\mathrm{T}}y$ agrees with $x^{\mathrm{T}}(A^{\mathrm{T}}y)$—six terms in both.

25 The matrix $P$ that multiplies $(x,y,z)$ to give $(z,x,y)$ is also a rotation matrix. Find $P$ and $P^{3}$. The rotation axis $\boldsymbol{a}=(1,1,1)$ doesn't move, it equals $P\boldsymbol{a}$. What is the angle of rotation from $\boldsymbol{v}=(2,3,-5)$ to $P\boldsymbol{v}=(-5,2,3)$?

26 Here is a new factorization $A=LS=triangular\ times\ symmetric$:

Start from $A=LDU$. Then $A$ equals $L(U^{\mathrm{T}})^{-1}$ times $S=U^{\mathrm{T}}DU$.

Why is $L(U^{\mathrm{T}})^{-1}$ triangular? Why is $U^{\mathrm{T}}DU$ symmetric?

27 In algebra, a group of matrices includes $AB$ and $A^{-1}$ if it includes $A$ and $B$. “Products and inverses stay in the group.” Which of these sets are groups?
Lower triangular matrices $L$ with $1$’s on the diagonal, symmetric matrices $S$, positive matrices $M$, diagonal invertible matrices $D$, permutation matrices $P$, orthogonal matrices with $Q^{T}=Q^{-1}$. Invent two more matrix groups.

# Challenge Problems

If you take powers of a permutation matrix, why is some $P^{k}$ eventually equal to $I$?
Find a 5 by 5 permutation $P$ so that the smallest power to equal $I$ is $P^{6}$.

(a) Write down any 3 by 3 matrix $M$. Split $M$ into $S+A$ where $S=S^{\mathrm{T}}$ is symmetric and $A=-A^{\mathrm{T}}$ is anti-symmetric.

(b) Find formulas for $S$ and $A$ involving $M$ and $M^{T}$. We want $M=S+A$.

30 Suppose $Q^{T}$ equals $Q^{-1}$, so $Q^{T}Q=I$. Then Q is called an orthogonal matrix.

(a) Show that the columns $q_{1},\ldots,q_{n}$ are unit vectors: $\|q_{i}\|^{2}=1$.

(b) Show that every two columns of $Q$ are perpendicular: $q_{1}^{\mathrm{T}}q_{2}=0$.

(c) Find a 2 by 2 example with first entry $q_{11}=\cos\theta$.

<!-- page 85 -->

# 2.5 Derivatives and Finite Difference Matrices

This section aims to connect key points of calculus and linear algebra. The matrices imitate derivatives (as nearly as possible). Derivatives tell us what is happening at one point $x$ of space or at one moment $t$ in time :

$\frac{dy}{dx}>0$: The graph of $y$ goes upward $\frac{du}{dt}>0$: The function $u$ is increasing $\frac{d^{2}y}{dx^{2}}>0$: The graph of $y$ bends upward $\frac{d^{2}u}{dt^{2}}>0$: The growth rate $\frac{du}{dt}$ is increasing

<table><tr><td>$\frac{dy}{dx}&gt;0$: The graph of y goes upward</td><td>$\frac{du}{dt}&gt;0$: The function u is increasing</td></tr><tr><td>$\frac{d^{2}y}{dx^{2}}&gt;0$: The graph of y bends upward</td><td>$\frac{d^{2}u}{dt^{2}}&gt;0$: The growth rate $\frac{du}{dt}$ is increasing</td></tr></table>

It would be hard to write down ideas about $y(x)$ and $u(t)$ more important than those. Increasing or decreasing is different from bending up (accelerating) or bending down.

The parabola $y=x^{2}$ has derivatives $dy/dx=2x$ and $d^{2}y/dx^{2}=2$. Its graph goes downward (decreasing) when $x$ is negative and upward when $x$ is positive. Everywhere the graph of $x^{2}$ is bending up. Its second derivative is positive $(+2)$ so its first derivative $2x$ is increasing. Increasing the slope makes the graph bend upwards.

Now come differences instead of derivatives: $y$ at two points and $u$ at two times. The two points are $x$ and $x+h$. Previously we looked at derivatives (one point only). Now we look at differences between those points. Here are three important statements:

1. The difference $\Delta y=y(x+h)-y(x)$ is approximately h times the slope $\frac{dy}{dx}$ at x

2. A better approximation to $\Delta y$ adds on $\frac{1}{2}h^{2}$ times the second derivative $\frac{d^{2}y}{dx^{2}}$ at x

3. The exact $\Delta y$ is $y(x+h)-y(x)=$ the integral of $\frac{dy}{dx}$ from $x$ to $x+h$

Statements 1 and 2 are connecting the change $y(x+h)-y(x)$ to the derivatives of y at one point. The first derivative gives “first order” approximation—good but not great. By including the second derivative (times $\frac{1}{2}h^{2}$) we get a “second order” approximation—much better. Compare those options for $y=x^{2}$ with $dy/dx=2x$ and $d^{2}y/dx^{2}=2$. The exact $\Delta y=(x+h)^{2}-x^{2}$ is $x^{2}+2hx+h^{2}-x^{2}$.

$$
\Delta y=2hx+h^{2}=h\frac{dy}{dx}+\frac{1}{2}h^{2}\frac{d^{2}y}{dx^{2}}\text{ first order second order tangent line parabola}
$$

The derivative $dy/dx$ multiplied the step length $h=\Delta x$. That first approximation follows the tangent line to the graph. The second derivative multiplies $\frac{1}{2}h^{2}$ to give a valuable correction. The second order approximation produces the tangent parabola.

<!-- page 86 -->

For the special example $y=x^{2}$, the tangent parabola is the actual parabola. If we want to estimate the error from the tangent parabola, we can go onward to the function $y=x^{3}$. The graphs of $y=x^{2}$ and $y=x^{3}$ from $x=1$ to $x=1+h=2$ show how the tangent parabola improves on the tangent line.

The formula for $y(x+h)-y(x)$ that includes all the derivatives of y is the Taylor Series. It starts with h times dy/dx and $\frac{1}{2}h^{2}$ times the second derivative $d^{2}y/dx^{2}$. The next term is $\frac{1}{6}h^{3}$ times the third derivative. Every term is $h^{n}/n!$ times the nth derivative.

Here are two popular ways to write the Taylor series. First, we use derivatives at $x=0$ to predict $y(x)$ at other points $x$. Second, we use derivatives at a point $x$ to predict $y(x+h)$ at a different point $x+h$.

Taylor series for $y(x)$

$$
y(0)+x\frac{dy}{dx}(0)+\frac{1}{2}x^{2}\frac{d^{2}y}{dx^{2}}(0)+\cdots+\frac{1}{n!}x^{n}\frac{d^{n}y}{dx^{n}}(0)+\cdots
$$

Taylor series for $y(x+h)$ $y(x)+hy'(x)+\frac{1}{2}h^{2}y''(x)+\cdots+\frac{1}{n!}h^{n}\frac{d^{n}y}{dx^{n}}(x)+\cdots$

These are infinite series! For famous functions like $y(x)=e^{x}$, the series converges at all points. (That makes $e^{x}$ an entire analytic function.) For the function $y(x)=1/(1-x)$, the series $1+x+x^{2}+\cdots$ will only converge for $|x|<1$. So $1/(1-x)$ is analytic up to that point but x = 1 is a “singularity” called a “pole” of $1/(1-x)$.

# Turning the Formulas Around : Derivatives from Differences

Our starting point is still the important approximation by a tangent parabola:

$$
y(x+h)\approx y(x)+h\frac{dy}{dx}(x)+\frac{1}{2}h^{2}\frac{d^{2}y}{dx^{2}}(x)\tag{1}
$$

Our questions are now in the opposite direction. If we know $y(x)$ and $y(x+h)$, how do we estimate $dy/dx$? If we also know $y(x-h)$, how do we estimate $dy/dx$ (improved!) and also $d^{2}y/dx^{2}$? With three values $y(x-h)$, $y(x)$, $y(x+h)$ we can get the most important approximations in scientific computing. We must do this, and it is not difficult. Write the approximation (1) at $x+h$ and then write it again at $x-h$ (change $h$ to $-h$):

$$
y(x+h)-y(x)\approx h\frac{dy}{dx}+\frac{1}{2}h^{2}\frac{d^{2}y}{dx^{2}}\tag{2a}
$$

$$
y(x-h)-y(x)\approx-h\frac{dy}{dx}+\frac{1}{2}h^{2}\frac{d^{2}y}{dx^{2}}\tag{2b}
$$

Subtract (2b) from (2a) and divide by $2h$. This gives an improved approximation to $dy/dx$:

$$
\text{Centered difference}\qquad\frac{y(x+h)-y(x-h)}{2h}\approx\frac{dy}{dx}\tag{3}
$$

<!-- page 87 -->

Add (2b) to (2a) and divide by $h^{2}$ for an excellent approximation to the second derivative !

$$
\text{Second difference}\qquad\frac{y(x+h)-2y(x)+y(x-h)}{h^{2}}\approx\frac{d^{2}y}{dx^{2}}\tag{4}
$$

Those are the two formulas we need for the big step we can now take—approximating a differential equation. Many important differential equations are “second order”. They include first and second derivatives as in

$$
\frac{d^{2}y}{dx^{2}}+a\frac{dy}{dx}+by=f(x)\tag{5}
$$

At a typical point $x$, a good finite difference approximation is

$$
\boxed{\frac{y(x+h)-2y(x)+y(x-h)}{h^{2}}+a\frac{y(x+h)-y(x-h)}{2h}+by(x)=f(x)}\tag{6}
$$

That step went from derivatives in (5) to differences in (6), using the approximations (3) and (4). You can compare (3) with these uncentered differences, only first order accurate :

$$
\begin{array}{l}\text{Forward difference}\quad\frac{dy}{dx}=\frac{y(x+h)-y(x)}{h}+O(h)\text{ error}\\\text{Backward difference}\quad\frac{dy}{dx}=\frac{y(x)-y(x-h)}{h}+O(h)\text{ error}\end{array}\tag{7}
$$

When we average forward and backward in (7), we get centered in (3). The leading $O(h)$ error term cancels out. In that way the centered difference has second order accuracy.

# Second Difference Matrices $K,T,B$

This section introduces three important second difference matrices $K,T,B$. They all have the 1, -2, 1 pattern that equation (4) found in approximating $d^{2}y/dx^{2}$ (bending of a graph and acceleration of motion).

The actual numbers in those matrices will reverse signs to $-1,2,-1$. Now we are approximating $-d^{2}y/dx^{2}$. By extending the pattern from a second difference at one point to second differences at many points, this section takes the step to matrices—crucially important.

The big step is to approximate a differential equation by $N$ difference equations at $N$ meshpoints. We normally use equally spaced points $x_{1}=h,x_{2}=2h,\ldots,x_{N}=Nh$. The spacing $h$ is the meshwidth. The boundary points are $x_{0}=0$ and $x_{N+1}=1$. Thus $(N+1)h$ equals the total length 1. The meshwidth is $h=1/(N+1)$. That number $h$ will appear in first differences, and $h^{2}$ appears in second differences.

Start with the equation $-d^{2}u/dx^{2}=f(x)$. Suppose the boundary points x = 0 and x = 1 are both fixed at zero. This means $u(0)=0$ and also $u(1)=0$. For the difference

<!-- page 88 -->

equation those boundary conditions translate into $u_{0}=0$ and $u_{N+1}=0$. The unknown numbers $u_{1},u_{2},\ldots,u_{N}$ will be approximations to the values $u(h),u(2h),\ldots,u(Nh)$ of the exact solution of the differential equation between x = 0 and x = 1.

Our unknown is the vector $U=(u_{1},\ldots,u_{N})$. We need $N$ difference equations, one at each meshpoint. We plan to express those $N$ equations as one matrix equation. Here is that matrix equation $(1/h^{2})KU=F$ for $N=4$ and $h=\frac{1}{5}$:

$$
\begin{array}{l}-\frac{d^{2}u}{dx^{2}}=f(x)\\\text{ becomes }KU/h^{2}=F\end{array}\qquad\frac{1}{h^{2}}\begin{bmatrix}\mathbf{2}&-\mathbf{1}&0&0\\-\mathbf{1}&\mathbf{2}&-\mathbf{1}&0\\0&-\mathbf{1}&\mathbf{2}&-\mathbf{1}\\0&0&-\mathbf{1}&\mathbf{2}\end{bmatrix}\begin{bmatrix}u_{1}\\u_{2}\\u_{3}\\u_{4}\end{bmatrix}=\begin{bmatrix}f(h)\\f(2h)\\f(3h)\\f(4h)\end{bmatrix}.
$$

Equation (4) said that $d^{2}u/dx^{2}$ is close to $u(x+h)-2u(x)+u(x-h)$ divided by $h^{2}$. This matrix $K$ gives a natural approximation to $-d^{2}u/dx^{2}$ with fixed-fixed boundary conditions $u_{0}=0$ and $u_{N+1}=0$.

The key point is : $N=4$ equations went into an $N$ by $N$ matrix. The usual row times column rule for multiplying $KU$ reproduces our $N$ difference equations. Row 1 times $U$ is $2u_{1}-u_{2}=$ dot product of the row $(2,-1,0,0)$ and the column $(u_{1},u_{2},u_{3},u_{4})$. For this first row—and also for the last row—the matrix $K$ has built in the fixed boundary conditions $u_{0}=0$ and $u_{5}=0$. A typical row is $(-u_{1}+2u_{2}-u_{3})/h^{2}=f(h)$.

The division by $h^{2}$ makes $K/h^{2}$ a second difference matrix, replacing $-d^{2}u/dx^{2}$.

# Properties of K

At this point I would like to ask : What are the important patterns in the matrix $K$ ? When I ask my class that question, I usually get three answers—sometimes four. Let me put those answers in the order that many students have given. Here is the matrix $K$ for $N=4$.

$$
K_{4}=\left[\begin{array}{r r r r}{2}&{-1}&{0}&{0}\\ {-1}&{2}&{-1}&{0}\\ {0}&{-1}&{2}&{-1}\\ {0}&{0}&{-1}&{2}\end{array}\right]\tag{8}
$$

1. $K$ is symmetric. The number in row $i$, column $j$ is also in row $j$, column $i$. Thus $K_{ij}=K_{ji}$, on opposite sides of the main diagonal. “$K$ transpose equals $K$.” So the matrix $K$ is symmetric across the diagonal.

The simplest way to express symmetry will be $K^{T}=K$. That transpose puts the rows of any matrix $A$ into the columns of $A^{T}$. In our case $K^{T}$ stays the same as $K$.

$$
A=\begin{bmatrix}1&2\\3&4\\5&6\end{bmatrix}\text{ has }A^{\text{T}}=\begin{bmatrix}1&3&5\\2&4&6\end{bmatrix}\text{ and }(A^{\text{T}})^{\text{T}}=A\text{ and }(A^{\text{T}}A)^{\text{T}}=A^{\text{T}}A.
$$

<!-- page 89 -->

2. $K$ is banded. All the nonzeros in $K$ lie in a “band” around the main diagonal. The band has only three diagonals, so $K$ is a tridiagonal matrix. This means that $KU/h^{2}=F$ can be quickly solved. Elimination is easy and fast.

A matrix with a narrow band is sparse—mostly zeros. We don’t see this well for $N=4$ (small matrix). But we see it clearly for $N=100$. In that case $K$ has $100+99+99$ nonzeros out of $(100)^{2}=10000$ entries : less than 3% nonzeros. And $N=100$ is by no means a large matrix.

3. $K$ has constant diagonals. A diagonal of $-1$'s, then a diagonal of $2$'s, then a diagonal of $-1$'s. The matrix is “shift-invariant”. This is because the underlying differential equation had a constant coefficient $-1$. The approximation to $-d^{2}u/dx^{2}$ has the same numbers $-1,2,-1$ at every $x$. (Strictly speaking the shift-invariance fails at the boundaries—always an awkward problem.)

Right away that constant-diagonal property wakes up Fourier. The whole world of Fourier transforms is linked to constant-diagonal matrices. We also call them filters or convolution matrices. The mathematical name is Toeplitz matrix :

This $K$ is certainly one of the most important matrices in scientific computing.

The command $K=\text{toeplitz}[2,-1,0,0]$ constructs $K=K^{\text{T}}$ from its first row.

That completes three properties of $K$ that are directly visible: symmetry, sparsity, and shift-invariance. All the matrices $K_{n}$ have a fourth property that is equally important. But this fact is not directly obvious:

4. $K$ is invertible
It has an inverse matrix $K^{-1}$
Then $K^{-1}K=I$ and $KK^{-1}=I$
$K_{4}^{-1}=\frac{1}{5}\begin{bmatrix}4&3&2&1\\3&6&4&2\\2&4&6&3\\1&2&3&4\end{bmatrix}.$

This inverse matrix $K^{-1}$ is also symmetric, but it is not tridiagonal. It is a dense matrix (in fact no entries are zero). Numerically we don't need to know $K^{-1}$, but we do need to know that the inverse exists.

Invertibility is not easy to decide from a quick look at the matrix. Theoretically, we can compute the determinant. (Here it was 5.) Since we have to divide by it, the determinant must not be zero. Then the matrix has an inverse—but computing the determinant or $K^{-1}$ is almost never done in practice! It is a very poor way to find the solution vector $K^{-1}F$.

What we actually do is to go ahead with the elimination steps that solve $KU=F$. The nonzero pivots on the main diagonal of the triangular matrix show that $K$ is invertible. The backslash command $U=K\setminus F$ produces the fastest solution in MATLAB.

5. I am going to add one more property: The symmetric matrices $K_{n}$ are positive definite. A goal of Chapter 6 is to explain what this means. We plan to contrast $K$ and $T$ (positive definite) with the matrix $B$ (positive semidefinite).

<!-- page 90 -->

All depends on the difference between “positive” and “nonnegative”: $>0$ and $\geq0$.

Pivots An invertible matrix has $n$ nonzero pivots
A positive definite symmetric matrix has $n$ positive pivots
A positive semidefinite symmetric matrix has $n$ nonnegative pivots

# The Free-Fixed Matrices $T_{n}$

To complete this section, we will describe $T_{n}$ and $B_{n}$. They are variations on $K_{n}$. Those variations come from “changing the boundary conditions”. We are thinking of an elastic bar that is fixed at two ends or only one end or entirely free. This model problem will be described after we see the matrices.

The second difference matrices $T_{n}$ are symmetric and tridiagonal like $K_{n}$. But the $(1,1)$ entry in $T_{n}$ is changed from 2 to 1. The first row 1, -1 represents a free boundary condition $du/dx=0$, whose meaning we will soon understand.

$$
\begin{array}{c}\\\textbf{Free-fixed boundary conditions}\\\textbf{Still positive definite}\end{array}\quad T_{4}=\begin{bmatrix}1&-1&0&0\\-1&2&-1&0\\0&-1&2&-1\\0&0&-1&2\end{bmatrix}\tag{10}
$$

T is no longer Toeplitz, because its main diagonal is not constant. But it does have a simpler factorization than K (because every pivot of T equals 1).

$$
T=\left[\begin{array}{c c c c}1&&&\\-1&1&&\\0&-1&1&\\0&0&-1&1\end{array}\right]\left[\begin{array}{c c c c}1&-1&0&0\\&1&-1&0\\&&1&-1\\&&&1\end{array}\right]=LU\tag{11}
$$

$T$ comes from multiplying a backward difference $L$ times its transpose: $U=L^{T}$. Notice that $U$ is minus a forward difference. That gives the minus sign we need, because $T$ is minus a second difference.

That minus sign produces a positive definite matrix $T=LL^{\mathrm{T}}$! Please notice that $L,U$, and $T=LU$ all have beautiful inverses.

$$
\boldsymbol{U}^{-1}=\begin{bmatrix}1&1&1&1\\&1&1&1\\&&1&1\\&&&1\end{bmatrix}\quad\boldsymbol{L}^{-1}=\begin{bmatrix}1\\1&1\\1&1&1\\1&1&1&1\end{bmatrix}\quad\boldsymbol{T}^{-1}=U^{-1}L^{-1}=\begin{bmatrix}4&3&2&1\\3&3&2&1\\2&2&2&1\\1&1&1&1\end{bmatrix}.\tag{12}
$$

# The Free-Free Matrices $B_{n}$ are Singular

For a square matrix $B$, “singular” means “not invertible”. One test is determinant = zero. The inverse of $B$ includes a division by its determinant $D$, so we need $D\neq0$. A better test (since computing $D$ is not efficient) is to find a nonzero vector $x$ such that $Bx=0$.

<!-- page 91 -->

If $B$ multiplies a nonzero vector $x$ to produce $Bx=0$, then $B$ cannot be invertible. The inverse would give $B^{-1}Bx=x$. But this would mean $B^{-1}0\neq0$. Not possible.

Example The free-free matrix $B_{3}$ has 1 (not 2) in its $(1,1)$ and $(3,3)$ corners :

$$
B_{3}=\left[\begin{array}{c c c}{\mathbf{1}}&{-1}&{0}\\ {-1}&{2}&{-1}\\ {0}&{-1}&{\mathbf{1}}\end{array}\right]\quad\mathrm{has}\quad B_{3}\boldsymbol{x}=\left[\begin{array}{c c c}{1}&{-1}&{0}\\ {-1}&{2}&{-1}\\ {0}&{-1}&{1}\end{array}\right]\quad\left[\begin{array}{c}{\mathbf{1}}\\ {\mathbf{1}}\\ {\mathbf{1}}\end{array}\right]=\left[\begin{array}{c}{\mathbf{0}}\\ {\mathbf{0}}\\ {\mathbf{0}}\end{array}\right].\tag{13}
$$

The all-ones vector $\boldsymbol{x}=(1,1,1)$ solves $B_{3}\boldsymbol{x}=0$. That vector $\boldsymbol{x}$ is in the nullspace of $B_{3}$. Any constant vector $\boldsymbol{x}=(c,c,c)$ will be in that nullspace, with $B_{3}\boldsymbol{x}=\boldsymbol{0}$. This is because all the rows of $B_{3}$ add to zero. Such a matrix cannot be invertible.

To see why $B_{3}$ is singular when $K_{3}$ and $T_{3}$ are invertible, look at these models. They have three masses connected by springs. The differences are at the ends (the boundaries). For $K_{3}$, both ends are connected to fixed supports. For $B_{3}$, both of the ends are free: no supports. In between, $T_{3}$ is free at the top and fixed at the bottom.

![](../images/70be992cea8e4e8321945084.png)

*Figure 2.3: $K$ is fixed-fixed, $T$ is free-fixed, $B$ is free-free (singular, no inverse).*

If you add a weight $W$ in the middle box, the $B_{3}$ springs cannot adjust because they have no support. But the $K_{3}$ and $T_{3}$ springs will adjust to balance that weight :

$$
\begin{bmatrix}2&-1\\-1&2&-1\\&-1&2\end{bmatrix}\begin{bmatrix}W/2\\W\\W/2\end{bmatrix}=\begin{bmatrix}0\\W\\0\end{bmatrix}\quad\text{and}\quad\begin{bmatrix}1&-1\\-1&2&-1\\&-1&2\end{bmatrix}\begin{bmatrix}2W\\2W\\W\end{bmatrix}=\begin{bmatrix}0\\W\\0\end{bmatrix}.\tag{14}
$$

Masses and springs lead to matrices. Elastic bars lead to differential equations.

<!-- page 92 -->

# Problem Set 2.5

1 Find the first order and second order terms in $\Delta y$ (involving $h$ and $h^{2}$) for the function $y(x)=x^{3}$ with $\Delta y=(x+h)^{3}-x^{3}$. Multiply out $(x+h)^{3}$ and show that your answers match $h\,dy/dx$ and $\frac{1}{2}\,h^{2}\,d^{2}y/dx^{2}$.

2 For the function $y=e^{x}$, what is the slope of the tangent line at the point $x=0$, $y=1$? What is the equation $y=\cdots$ for that tangent line?

3 Continuing with $y=e^{x}$, what is the second derivative at $x=0$ and what is the equation for the tangent parabola? This is the second order approximation to $e^{h}$: $y(h)=y(0)+hdy/dx+\frac{1}{2}h^{2}d^{2}y/dx^{2}$.

4 Now find all the derivatives $d^{n}y/dx^{n}$ of $y(x)=e^{x}$ at x=0. Write the Taylor Series !

$$
y(h)=e^{h}=y(0)+h\frac{dy}{dx}(0)+\cdots+\frac{h^{n}}{n!}\frac{d^{n}y}{dx^{n}}(0)+\cdots
$$

I believe that this is the most important infinite series in mathematics.

5 For $y(x)=\sin x$, what order of accuracy is the approximation $\sin h\approx h$?

6 Euler's great formula $e^{ix}=\cos x+i\sin x$ can come by comparing Taylor series ! What are all the derivatives of $y=e^{ix}$ at x = 0 ?

$$
e^{ix}=1+ix+\frac{1}{2}(ix)^{2}+\frac{1}{6}(ix)^{3}+\cdots=\left(1-\frac{1}{2}x^{2}+\cdots\right)+i\left(x-\frac{1}{6}x^{3}+\cdots\right)
$$

7 For $y(x)=x^{3}$ and h = 1/10, compute these approximations to dy/dx at x = 0:

Centered $\frac{y(h)-y(-h)}{2h}$ Forward $\frac{y(h)-y(0)}{h}$ Backward $\frac{y(0)-y(-h)}{h}$

8 We know that $y(h)\approx y(0)+h\,dy/dx\,(0)+\frac{1}{2}h^{2}\,d^{2}y/dx^{2}\,(0)$. Substitute into the three formulas in the previous problem. Up to this second order $h^{2}$ term, which formula is exact? What are the errors in the other two formulas?

9 The derivative of $y=e^{x}$ at x=0 is $dy/dx=1$. Find the centered-forward-backward approximations to $dy/dx(0)$ using h = 1. Which is closest to 1?

10 For $y=e^{x}$ and $h=1$ how close is $(e-2+e^{-1})/1^{2}$ to the true second derivative of $e^{x}$ at $x=0$?

11 When a first difference has coefficients 1, -1 and a second difference has coefficients 1, -2, 1, what four numbers do you think appear in a third difference? (You would divide by $h^{3}$ to approximate $d^{3}y/dx^{3}$. Third differences are pretty rare, but try yours on the functions $y=x^{3}$ and $y=x^{4}$.)

<!-- page 93 -->

12 The transpose of the centered difference $\Delta_{0}$ is $-\Delta_{0}$ (antisymmetric). That is like the minus sign in integration by parts, when $f(x)g(x)$ drops to zero at $\pm\infty$:

Integration by parts

$$
\int_{-\infty}^{\infty}f(x)\frac{dg}{dx}dx=-\int_{-\infty}^{\infty}\frac{df}{dx}g(x)dx.
$$

Verify the summation by parts $\sum_{i=1}^{\infty}f_{i}(g_{i+1}-g_{i-1})=-\sum_{i=1}^{\infty}(f_{i+1}-f_{i-1})g_{i}$.

13 Show that four samples of $u$ can give fourth-order accuracy for $du/dx$ at the center:

$$
\frac{-u_{2}+8u_{1}-8u_{-1}+u_{-2}}{12h}=\frac{du}{dx}+bh^{4}\frac{d^{5}u}{dx^{5}}+\cdots\quad\begin{array}{l}\text{Test}\quad u=x^{2}\\\text{and}\quad u=x^{4}\end{array}
$$

14 The inverses of $K_{3}$ and $K_{4}$ have $\frac{1}{\text{determinant}}=\frac{1}{4}$ and $\frac{1}{5}$:

$$
K_{3}^{-1}=\frac{1}{4}\left[\begin{array}{c c c c}3&2&1\\2&4&2\\1&2&3\end{array}\right]\quad\text{and}\quad K_{4}^{-1}=\frac{1}{5}\left[\begin{array}{c c c c}4&3&2&1\\3&6&4&2\\2&4&6&3\\1&2&3&4\end{array}\right].
$$

First guess the determinant of $K=K_{5}$. Challenge: Guess the inverse of $K_{5}$. Then compute $\det(K)*\operatorname{inv}(K)$—any software is allowed.

15 The matrices $B,T,K$ come from $A_{0},A_{1},A_{2}$ with $0,1,2$ boundary conditions.

$$
A_{0}=\begin{bmatrix}-1&1&0&0\\0&-1&1&0\\0&0&-1&1\end{bmatrix}\quad A_{0}\text{is a forward difference matrix}\quad B=A_{0}^{\text{T}}A_{0}\text{is a second difference matrix}
$$

Which column of $A_{0}$ would you remove to produce $A_{1}$ with $T=A_{1}^{\mathrm{T}}A_{1}$? Which column would you remove next to produce $A_{2}$ with $K=A_{2}^{\mathrm{T}}A_{2}$?

16 Show that $D_{4}D_{4}^{\mathrm{T}}$ gives a second difference. Is $D_{4}$ invertible?

$$
D_{4}=\left[\begin{array}{r r r r}1&-1&0&0\\0&1&-1&0\\0&0&1&-1\\-1&0&0&1\end{array}\right]\text{ times }D_{4}^{\mathrm{T}}=\left[\begin{array}{r r r r}1&0&0&-1\\-1&1&0&0\\0&-1&1&0\\0&0&-1&1\end{array}\right]\text{ equals }C_{4}
$$

17 Solve $-u''=\cos4\pi x$ with fixed-fixed conditions $u(0)=u(1)=0$. Use $K_{4}$ and $K_{8}$ to compute $u_{1},\ldots,u_{n}$ and plot on the same graph with $u(x)$:

$$
u_{i+1}-2u_{i}+u_{i-1}=h^{2}\cos4\pi ih\quad\text{with}\quad u_{0}=u_{n+1}=0.
$$

18 The centered first difference matrix might not be invertible!

$$
\Delta_{3}=\left[\begin{array}{r r r}0&1&0\\-1&0&1\\0&-1&0\end{array}\right]\quad\text{and}\quad\Delta_{4}=\left[\begin{array}{r r r r}0&1&0&0\\-1&0&1&0\\0&-1&0&1\\0&0&-1&0\end{array}\right]
$$

Test

<!-- page 94 -->

# Thoughts on Chapter 2

I think of Chapter 2 as useful and practical. It solves $Ax=b$ for a square invertible matrix. The properties of $A^{-1}$ are important to know: $(AB)^{-1}=B^{-1}A^{-1}$ and $x=A^{-1}b$. But we seldom compute inverse matrices. It is expensive and unnecessary to find $A^{-1}$ and multiply $A^{-1}$ times b.

The solution is much easier for an upper triangular matrix $U$. All entries below the main diagonal are zero. Then the $n$th equation of $Ux=c$ is just $u_{nn}x_{n}=c_{n}$. Dividing by $u_{nn}$ produces $x_{n}$. Now the equation above is also easy: It tells us $x_{n-1}$. The whole problem $Ux=c$ is solved from last equation to first equation: this is back substitution.

The goal now is to change $Ax=b$ into $Ux=c$. In principle this is easy to do. For equations $i=2$ to $i=n$, subtract $a_{i1}/a_{11}$ times equation 1 from equation i. That leaves $n-1$ equations with unknowns $x_{2}$ to $x_{n}$. Repeat on those equations, to find $n-2$ equations with unknowns $x_{3}$ to $x_{n}$. After $n^{3}/3$ steps, you have $Ux=c$ with an upper triangular matrix $U$—ready for back substitution: $x=U^{-1}c=A^{-1}b$.

The beautiful formula is $A=LU$. $L$ is the lower triangular matrix of multipliers (like $\ell_{i1}=a_{i1}/a_{11}$ in the first column). $U$ is the upper triangular matrix that appears when elimination produces $Ux=c$.

The only unhappy note is when a diagonal entry $u_{ii}$ is zero or small—in which case a later number $\ell_{ij}$ will be infinite or large. Then we exchange equation $i$ with equation $j$ below it, to make the pivot $u_{ii}$ as large as possible.

# The Matrices in Chapter 2

We won’t see much more of $A=LU$ or $PA=LU$. The equations $Ax=b$ that they solve are the nice ones—and mathematics is not so much about “nice ones”. The fun is to work harder and climb higher.

What to do if $A$ is not invertible? What to do if $A$ is not square?

What to do if $A$ has very many columns and/or very many rows?

Those are real questions and the answers will fill this book. What we carry forward from Chapter 2 is the memory of useful matrices—and of ideas which Chapter 3 will organize and extend. Here are the “matrix ideas” from Chapter 2:

<table><tr><td>Inverse matrix</td><td>Singular matrix</td><td>Finite difference matrix</td></tr><tr><td>Upper triangular U</td><td>Lower triangular L</td><td>Centered, Forward, Backward</td></tr><tr><td>Elimination matrix E</td><td>Permutation matrix P</td><td>Second difference matrix</td></tr><tr><td>Transpose matrix $A^{T}$</td><td>Symmetric matrix $S=S^{T}$</td><td>K, T, B</td></tr><tr><td>Factorization A = LU</td><td>Factorization $S=LDL^{T}$</td><td>Fixed ends or free ends</td></tr></table>

Invertible $n$ by $n$ matrices have column space $\mathbf{R}^{n}$ and row space $\mathbf{R}^{n}$. The columns of $A$ are independent and the rows of $A$ are independent. Chapter 3 will allow every matrix, and it will need new ideas.
