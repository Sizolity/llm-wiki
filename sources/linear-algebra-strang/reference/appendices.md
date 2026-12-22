<!-- 来源: linear-algebra-strang.pdf | PDF 页: 411-429 | 附录 1–10（印刷页 400–418） | engine: OXR API -->

<!-- page 411 -->

# A1 The Ranks of AB and A + B

From Chapters 1 to 3, we know that rank of $A=\text{rank of }A^{\text{T}}$. This page establishes more key facts about ranks: When we multiply matrices, the rank cannot increase. You will see this by looking at column spaces and row spaces. 3 shows one special situation $B=A^{\text{T}}$ when the rank stays the same. Then you know the rank of $A^{\text{T}}A$. Statement 4 becomes important when data science factors $A$ into $U\Sigma V^{\text{T}}$ or $CR$.
Here are five key facts in one place. The most important fact is rank of $A=\text{rank of }A^{\text{T}}$.

1 Rank of $AB\leq$ rank of $A$ Rank of $AB\leq$ rank of $B$

2 Rank of $A+B\leq(\text{rank of }A)+(\text{rank of }B)$

3 Rank of $A^{T}A=$ rank of $AA^{T}=$ rank of $A=$ rank of $A^{T}$

4 If $A$ is $m$ by $r$ and $B$ is $r$ by $n$—both with rank $r$—then $AB$ also has rank $r$

Statement 1 involves the column space of $AB$ and the row space of $AB$:

$\mathbf{C}(AB)$ is contained in $\mathbf{C}(A)$ so the dimension of $\mathbf{C}(AB)$ cannot be larger

Every column of $AB$ is a combination of the columns of $A$ (matrix multiplication) Every row of $AB$ is a combination of the rows of $B$ (matrix multiplication)

Remember from Section 1.4 that row rank = column rank. We can use rows or columns. The rank cannot grow when we multiply AB. Statement 1 in the box is frequently used.

Statement 2 Each column of $A+B$ is the sum of (column of A) + (column of B). $\text{rank}(A+B)\leq\text{rank}(A)+\text{rank}(B)$ is true. Bases for $\mathbf{C}(A)$ and $\mathbf{C}(B)$ span $\mathbf{C}(A+B)$. $\text{rank}(A+B)=\text{rank}(A)+\text{rank}(B)$ is not always true. It is certainly false if $A=B=I$.

Statement 4 We are told that $A$ and $B$ have rank $r$. By Statement 3, $A^{T}A$ and $BB^{T}$ have rank $r$. Those are $r$ by $r$ matrices so they are invertible. So is their product $A^{T}ABB^{T}$. Then

$r=$ rank of $(A^{T}ABB^{T})\leq$ rank of $(AB)\leq$ rank of $A=r$. So $AB$ has rank $r$.

Note This does not mean that every product of rank $r$ matrices will have rank $r$. Statement 4 assumes that $A$ has exactly $r$ columns and $B$ has $r$ rows. $BA$ can easily fail.

$$
A=\left[\begin{array}{l}1\\1\\1\end{array}\right]\qquad B=\left[\begin{array}{l l l}1&2&-3\end{array}\right]\qquad AB\text{ has rank 1}\qquad\text{But BA is zero!}
$$

<!-- page 412 -->

# A2 Matrix Factorizations

1. $A=CR=$ (basis for column space of $A$) (basis for row space of $A$)

Requirements: $C$ is $m$ by $r$ and $R$ is $r$ by $n$. Columns of $A$ go into $C$ if they are not combinations of earlier columns of $A$. $R$ contains the nonzero rows of the reduced row echelon form $R_{0}=rref(A)$. Those rows begin with an $r$ by $r$ identity matrix so $A=CR=[\begin{matrix}C&CF\end{matrix}]P=[\begin{matrix}\text{indep columns}&\text{dep columns}\end{matrix}]$ permute columns.

2. $A=CW^{-1}B\begin{pmatrix}C=\text{first }r\\\text{independent columns}\end{pmatrix}\begin{pmatrix}W=\text{first }r\\\text{by }r\\\text{invertible submatrix}\end{pmatrix}\begin{pmatrix}B=\text{first }r\\\text{independent rows}\end{pmatrix}$
Requirements: C and B contain r columns and r rows of A. Those columns meet those rows in the square invertible matrix W (Section 3.2). Then $W^{-1}B=R$.

3. $A=LU=\left(\begin{array}{c}\text{lower triangular }L\\1\text{'s on the diagonal}\end{array}\right)\left(\begin{array}{c}\text{upper triangular }U\\\text{pivots on the diagonal}\end{array}\right)$

Requirements : No row exchanges as Gaussian elimination reduces square $A$ to $U$.

4. $A=LDU=\begin{pmatrix}\text{lower triangular }L\\1\text{'s on the diagonal}\end{pmatrix}\begin{pmatrix}\text{pivot matrix}\\D\text{'is diagonal}\end{pmatrix}\begin{pmatrix}\text{upper triangular }U\\1\text{'s on the diagonal}\end{pmatrix}$ Requirements: No row exchanges. The pivots in $D$ are divided out from rows of $U$ to leave $1\text{'s on the diagonal of }U$. If $A$ is symmetric then $U$ is $L^{T}$ and $A=LDL^{T}$.

5. $PA=LU$ (permutation matrix $P$ to avoid zeros in the pivot positions).
Requirements: $A$ is invertible. Then $P,L,U$ are invertible. $P$ does all of the row exchanges on $A$ in advance, to allow normal $LU$. Alternative: $A=L_{1}P_{1}U_{1}$.

6. $S=C^{T}C$ = (lower triangular) (upper triangular) with $\sqrt{D}$ on both diagonals
Requirements: $S$ is symmetric and positive definite (all $n$ pivots in $D$ are positive). This Cholesky factorization $C=\text{chol}(S)$ has $C^{T}=L\sqrt{D}$, so $S=C^{T}C=LDL^{T}$.

7. $A=QR=(\text{orthonormal columns in }Q)$ (upper triangular matrix $R$). Requirements: $A$ has independent columns. Those are orthogonalized in $Q$ by the Gram-Schmidt or Householder process. If $A$ is square then $Q^{-1}=Q^{T}$.

8. $A=X\Lambda X^{-1}=(\text{eigenvectors in }X)(\text{eigenvalues in }\Lambda)(\text{eigenvectors of }A^{T}\text{ in }X^{-1})$.
Requirements: A must have n linearly independent eigenvectors in $X:AX=X\Lambda$.

9. $S=Q\Lambda Q^{T}=(orthogonalmatrixQ)(realeigenvaluematrix\Lambda)$ ($Q^{T}$ is $Q^{-1}$). Requirements: $S$ is real and symmetric: $S^{T}=S$. This is the Spectral Theorem.

<!-- page 413 -->

10. $A=BJB^{-1}=(\text{generalized eigenvectors of }A\text{ in }B)$ (Jordan blocks in }J)(B^{-1}).\
\text{Requirements: }A\text{ is square. This Jordan form }J\text{ has a block for each linearly independent eigenvector of }A.\text{ Every block has only one eigenvalue: }Appendix\ A5.\

11. $A=U\Sigma V^{T}=\begin{pmatrix}\text{orthogonal}\\U\text{ is }m\times m\end{pmatrix}\begin{pmatrix}m\times n\text{ singular value matrix}\\\sigma_{1},\ldots,\sigma_{r}\text{ on its diagonal}\end{pmatrix}\begin{pmatrix}\text{orthogonal}\\V\text{ is }n\times n\end{pmatrix}.$
Every A is included. This Singular Value Decomposition (SVD) has eigenvectors of $AA^{T}$ in U and eigenvectors of $A^{T}A$ in V; $\sigma_{i}=\sqrt{\lambda_{i}(A^{T}A)}=\sqrt{\lambda_{i}(AA^{T})}$. Those singular values are $\sigma_{1}\geq\sigma_{2}\geq\cdots\geq\sigma_{r}>0$. By column-row multiplication

$$
A=U\Sigma V^{\mathrm{T}}=\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\cdots+\sigma_{r}u_{r}v_{r}^{\mathrm{T}}=\text{ sum of }r\text{ matrices of rank 1.}
$$

If $S$ is symmetric positive definite then $U=V=Q$ and $\Sigma=\Lambda$ and $S=Q\Lambda Q^{\mathrm{T}}$.

12. $A^{+}=V\Sigma+U^{\mathrm{T}}=\left(\begin{array}{l}\text { orthogonal }\\V\text { is }n\times n\end{array}\right)\left(\begin{array}{l}n\times m\text { pseudoinverse of }\Sigma\\1/\sigma_{1},\ldots,1/\sigma_{r}\text { on diagonal }\end{array}\right)\left(\begin{array}{l}\text { orthogonal }\\U\text { is }m\times m\end{array}\right).$

Requirements: None. The pseudoinverse $A^{+}$ has $A^{+}A=$ projection onto row space of $A$ and $AA^{+}=$ projection onto column space. $A^{+}=A^{-1}$ if $A$ is invertible. The shortest least-squares solution to $Ax=b$ is $x^{+}=A^{+}b$. This solves $A^{T}Ax^{+}=A^{T}b$.

13. $A=QS=(orthogonal matrix Q)$ (symmetric positive definite matrix $S$).

Requirements: $A$ is invertible. This polar decomposition has $S^{2}=A^{T}A$. The factor $S$ is semidefinite if $A$ is singular. The reverse polar decomposition $A=KQ$ has $K^{2}=AA^{T}$. Both have $Q=UV^{T}$ from the SVD.

14. $A=U\Lambda U^{-1}=(unitaryU)(eigenvalue matrix\Lambda)(U^{-1}whichis\overline{U}^{T}).$

Requirements: $A$ is normal: $\overline{A}^{\mathrm{T}}A=A\overline{A}^{\mathrm{T}}$. Its orthonormal (possibly complex) eigenvectors are columns of $U$. Complex $\Lambda$ unless $A=\overline{A}^{\mathrm{T}}$ = Hermitian matrix.

15. $A=QTQ^{-1}=(\text{unitary }Q)(\text{triangular }T\text{ with }\lambda\text{'s on diagonal})$ ($Q^{-1}=\overline{Q}^{\mathrm{T}}$).

15. $A=QTQ^{-1}=(unitaryQ)(triangularTwith\lambda$'s on diagonal) $(Q^{-1}=\overline{Q}^{T})$.
Requirements: Schur triangularization of any square $A$. There is a matrix $Q$ with orthonormal columns that makes $Q^{-1}AQ$ triangular: Section 6.4.

$$
\text{16. }F_{n}=\begin{bmatrix}I&D\\I&-D\end{bmatrix}\begin{bmatrix}F_{n/2}&\\&F_{n/2}\end{bmatrix}\begin{bmatrix}\text{even-odd}\\\text{permutation}\end{bmatrix}=\begin{bmatrix}\text{one FFT step in its}\\\text{matrix form: }n\text{ to }n/2=m\end{bmatrix}
$$

Requirements: $F_{n}=Fouriermatrix$ with entries $w^{jk}$ where $w^{n}=1$: $F_{n}\overline{F}_{n}=nI$. $D$ has $1,w,\ldots,w^{n/2-1}$ on its diagonal. For $n=2^{\ell}$ the Fast Fourier Transform will compute $F_{n}x$ with only $\frac{1}{2}n\ell=\frac{1}{2}n\log_{2}n$ multiplications from $\ell$ stages of $D$'s.

The FFT combines the $\frac{1}{2}$-size transforms $y'=F_{m}c'$ and $y''=F_{m}c''$ into $y=F_{n}c$.

$$
y_{j}=y'_{j}+(w_{n})^{j}y''_{j}\quad\text{and}\quad y_{j+m}=y'_{j}-(w_{n})^{j}y''_{j}\quad\text{for}\quad j=0,\ldots,m-1
$$

<!-- page 414 -->

# A3 Counting Parameters in the Basic Factorizations

$A=LU$ $A=QR$ $S=Q\Lambda Q^{\mathrm{T}}$ $A=X\Lambda X^{-1}$ $A=QS$ $A=U\Sigma V^{\mathrm{T}}$

This is a review of key ideas in linear algebra. The ideas are expressed by those factorizations and our plan is simple: Count the parameters in each matrix. We hope to see that in each equation like $A=LU$, the two sides have the same number of parameters.

For $A=LU$, both sides have $n^{2}$ free parameters from $\frac{1}{2}n(n-1)+\frac{1}{2}n(n+1)=n^{2}$.

$L$: Triangular $n\times n$ matrix with 1's on the diagonal $\frac{1}{2}n(n-1)$ in $L$

$U$: Triangular $n\times n$ matrix with free diagonal $\frac{1}{2}n(n+1)$ in $U$

$Q$: Orthogonal $n\times n$ matrix $\frac{1}{2}n(n-1)$ in $Q$

$S$: Symmetric $n\times n$ matrix $\frac{1}{2}n(n+1)$ in $S$

$\Lambda$ : Diagonal $n\times n$ matrix $\quad n$ in $\Lambda$

$X:n\times n$ matrix of independent eigenvectors $n^{2}-n$ in $X$

Comments are needed for $Q$. Its first column $q_{1}$ is a unit vector. The requirement $\|q_{1}\|=1$ has used up one of the $n$ parameters in $q_{1}$. Then $q_{2}$ has $n-2$ parameters—it is a unit vector and it is orthogonal to $q_{1}$. The sum $(n-1)+(n-2)+\cdots+1$ equals $\frac{1}{2}n(n-1)$ free parameters in $Q$: $n$ columns averaging $(n-1)/2$ free parameters.

The eigenvector matrix $X$ has only $n^{2}-n$ parameters, not $n^{2}$. If $x$ is an eigenvector then so is $cx$ for any $c\neq0$. We could require the largest component of every $x$ to be 1. This leaves $n-1$ parameters for each eigenvector (and no free parameters for $X^{-1}$). The count for the two sides now agrees for the first five factorizations in line 1 above.

For the SVD, use the reduced form $A_{m\times n}=U_{m\times r}\Sigma_{r\times r}V_{r\times n}^{T}$ (known zeros are not free parameters !) Suppose that $m\leq n$ and $A$ is a full rank matrix with $r=m$. The parameter count for $A$ is $mn$. The total count for $U,\Sigma,V$ is also $mn$. The reasoning for orthonormal columns in $U$ and $V$ is the same as it was above for the columns of $Q$.

$U$ has $\frac{1}{2}m(m-1)$ $\Sigma$ has $m$ $V$ has $(n-1)+\cdots+(n-m)=mn-\frac{1}{2}m(m+1)$

Finally, suppose that $A$ is an $m$ by $n$ matrix of rank $r$. How many free parameters in a rank $r$ matrix? We can count again for $U_{m\times r}\Sigma_{r\times r}V_{r\times n}^{\mathrm{T}}$:

$U$ has $(m-1)+\cdots+(m-r)=mr-\frac{1}{2}r(r+1)$ $V$ has $nr-\frac{1}{2}r(r+1)$ $\Sigma$ has $r$ The total parameter count for a matrix $A$ of rank $r$ is $mr+nr-r^{2}=(m+n-r)r$.

We reach the same total for $A=CR$ in Section 1.4. The $r$ columns of $C$ were taken directly from $A$. The row matrix $R$ includes an $r$ by $r$ identity matrix (fixed not free !). Then the count for $A=CR$ agrees with the previous count for $A=U\Sigma V^{T}$, when the rank is $r$:

$C$ has $mr$ parameters $R$ has $nr-r^{2}$ parameters Total $mr+nr-r^{2}$.

<!-- page 415 -->

# A4 Codes and Algorithms for Numerical Linear Algebra

LAPACK is the first choice for dense linear algebra codes.

ScaLAPACK achieves high performance for very large problems.

COIN/OR provides high quality codes for the optimization problems of operations research.

Here are sources for specific algorithms.

<table><tr><td colspan="2">Direct solution of linear systems</td></tr><tr><td>Basic matrix-vector operations</td><td>BLAS</td></tr><tr><td>Elimination with row exchanges</td><td>LAPACK</td></tr><tr><td>Sparse direct solvers (UMFPACK)</td><td>SuiteSparse, SuperLU</td></tr><tr><td>QR by Gram-Schmidt and Householder</td><td>LAPACK</td></tr><tr><td colspan="2">Eigenvalues and singular values</td></tr><tr><td>Shifted QR method for eigenvalues</td><td>LAPACK</td></tr><tr><td>Golub-Kahan method for the SVD</td><td>LAPACK</td></tr><tr><td colspan="2">Iterative solutions</td></tr><tr><td>Preconditioned conjugate gradients for Sx = b</td><td>Trilinos</td></tr><tr><td>Preconditioned GMRES for Ax = b</td><td>Trilinos</td></tr><tr><td>Krylov-Arnoldi for Ax = λx</td><td>ARPACK, Trilinos, SLEPc</td></tr><tr><td>Extreme eigenvalues of S</td><td>see also BLOPEX</td></tr><tr><td colspan="2">Optimization</td></tr><tr><td>Linear programming</td><td>CLP in COIN/OR</td></tr><tr><td>Semidefinite programming</td><td>CSDP in COIN/OR</td></tr><tr><td>Interior point methods</td><td>IPOPT in COIN/OR</td></tr><tr><td>Convex Optimization</td><td>CVX, CVXR</td></tr><tr><td colspan="2">Randomized linear algebra</td></tr><tr><td>Randomized factorizations via pivoted QR</td><td>users.ices.utexas.edu/</td></tr><tr><td>A = CMR columns/mixing/rows</td><td>~pgm/main_codes.html</td></tr><tr><td>Fast Fourier Transform</td><td>FFTW.org</td></tr><tr><td>Repositories of high quality codes</td><td>GAMS and Netlib.org</td></tr><tr><td>ACM Transactions on Mathematical Software</td><td>TOMS</td></tr><tr><td colspan="2">Deep learning software</td></tr><tr><td>Deep learning in Julia</td><td>Fluxml.ai/Flux.jl/stable</td></tr><tr><td>Deep learning in MATLAB</td><td>Mathworks.com/learn/tutorials/deep-learning-onramp.html</td></tr><tr><td>Deep learning in Python and JavaScript</td><td>Tensorflow.org, Tensorflow.js</td></tr><tr><td>Deep learning in R</td><td>Keras, KerasR</td></tr></table>

<!-- page 416 -->

# A5 The Jordan Form of a Square Matrix

Some square matrices $A$ with repeated eigenvalues don't have $n$ independent eigenvectors. Therefore they can't be diagonalized by $X^{-1}AX=\Lambda$: $X$ is not invertible. Jordan established a nearly diagonal form $J=BAB^{-1}$ for every matrix $A$. The “Jordan form” $J$ has $k$ Jordan blocks $J_{1},\ldots J_{k}$ when $A$ has $k$ independent eigenvectors. $J$ has the same eigenvalues as $A$.

$$
J=BAB^{-1}=\left[\begin{array}{ccc}J_{1}&&\\&.&&\\&&.&\\&&&J_{k}\end{array}\right]\text{ has Jordan blocks }J_{i}=\left[\begin{array}{cccc}\lambda_{i}&1&0&0\\&\lambda_{i}&1&0\\&&.&1\\&&&\lambda_{i}\end{array}\right]
$$

If $A$ can be diagonalized, then $k=n$ and $B=X$. So $J$ is the eigenvalue matrix $\Lambda$ (all $n$ blocks $J_{1}$ to $J_{n}$ are 1 by 1). If $A$ can't be diagonalized, then one or more blocks will be larger. Each block $J_{i}$ of size $n_{i}$ has only one true eigenvector $\boldsymbol{x}_{i}=(1,0,\ldots,0)$ and one eigenvalue $\lambda_{i}$. The matrix $B$ contains eigenvectors of $A$ along with “generalized eigenvectors” of $A$. Here is an example rather than a proof.

Example $J=\begin{bmatrix}3&1&0\\0&3&0\\\hline0&0&3\end{bmatrix}$ has $\lambda=3,3,3$ with only two genuine eigenvectors $\begin{bmatrix}1\\0\\0\end{bmatrix}$ and $\begin{bmatrix}0\\0\\1\end{bmatrix}$ and $A=B^{-1}JB$.

This Jordan form makes $A^{N}=B^{-1}J^{N}B$ and $e^{tA}=B^{-1}e^{tJ}B$ as simple as possible. For powers of $J$, we just compute the powers of each Jordan block :

$$
\left[\begin{array}{l l}{3}&{1}\\ {0}&{3}\end{array}\right]^{N}=\left[\begin{array}{l l}{3^{N}}&{N3^{N-1}}\\ {0}&{3^{N}}\end{array}\right]\qquad\exp\left(\left[\begin{array}{l l}{3}&{1}\\ {0}&{3}\end{array}\right]t\right)=\left[\begin{array}{l l}{e^{3t}}&{te^{3t}}\\ {0}&{e^{3t}}\end{array}\right]
$$

That exponential formula is telling us the missing solution to the differential equation $dU/dt=JU$ (and also $du/dt=Au$). The usual solution has $e^{3t}$. We can't just use that twice, when $\lambda=3$ is repeated. The missing solution is $te^{3t}$. And a triple eigenvalue $\lambda=3$ with only one eigenvector (and one Jordan block) would also involve $t^{2}e^{3t}$.

# The Cayley-Hamilton Theorem $p(A)=\text{Zero Matrix}$

“Every matrix $A$ satisfies its own characteristic equation $p(A)=0$.” The determinant of $A-\lambda I$ is a polynomial $p(\lambda)$. The $n$ solutions to $p(\lambda)=0$ are the eigenvalues of $A$. Our example above has $p(\lambda)=(\lambda-3)^{3}$ with a triple eigenvalue $\lambda=3,3,3$. Then Cayley-Hamilton says that $p(A)=(A-3I)^{3}$ has to be the zero matrix. Jordan makes this easy, because $(A-3I)^{3}=B(J-3I)^{3}B^{-1}$ and $(J-3I)^{3}$ is certainly the zero matrix:

$$
Example\quad(J-3I)^{3}=\left[\begin{array}{l l l}0&1&0\\0&0&0\\0&0&0\end{array}\right]^{3}=\left[\begin{array}{l l l}0&0&0\\0&0&0\\0&0&0\end{array}\right]Then(A-3I)^{3}=0.
$$

<!-- page 417 -->

# A6 Tensors

In linear algebra, a tensor is a multidimensional array. (To Einstein, a tensor was a function that followed certain transformation rules.) An ordinary matrix is a 2-way tensor. A 3-way tensor $T$ is a stack of matrices. Its elements $T_{ijk}$ have three indices : row number $i$ and column number $j$ and “tube number” $k$.

An example is a color image. It has 3 slices corresponding to red-green-blue. The slices $T_{1}$, $T_{2}$, $T_{3}$ show the density of one of those primary colors RGB ($k=1$ to 3), at each pixel $(i,j)$ in the image.

![](../images/586b8823ce38053dbf7b6a57.png)

Another example is a joint probability tensor. Now $p_{ijk}$ is the probability that a random individual has (for example) age $i$ and height $j$ and weight $k$. The sum of all those numbers $p_{ijk}$ will be 1. For $i=9$, the sum of all $p_{9jk}$ would be the fraction of individuals that have age 9—the sum over one slice of the tensor.

A fundamental problem—with tensors as with matrices—is to decompose the tensor $T$ into simpler pieces. For a matrix $A$ that was accomplished by the SVD. The pieces that add to $A$ are matrices (we should now say 2-tensors), with the special property that each piece is a rank-one matrix $\boldsymbol{u}\sigma\boldsymbol{v}^{T}$. Linear algebra allowed us to require that the $\boldsymbol{u}$'s from different pieces were orthogonal, and the $\boldsymbol{v}$'s were also orthogonal and that there were only $r$ pieces ($r\leq m$ and $r\leq n$).

Sad to say, this SVD format is not possible for a 3-way tensor. We can still ask for $R$ rank-one pieces that approximately add to $T$:

$$
CP\ DecompositionT\approx a_{1}\circ b_{1}\circ c_{1}+\cdots+a_{R}\circ b_{R}\circ c_{R}.\tag{1}
$$

Orthogonality of the $a$'s and of the $b$'s and of the $c$'s is generally impossible. The number of pieces is not set by $T$ (its “rank” is not well defined). But an approximate decomposition of this kind is still useful in computations with tensors. One option is to solve alternately for the $a_{i}$ (with fixed $b_{i}$ and $c_{i}$) and then for the $b_{i}$ (fixed $a_{i}$ and $c_{i}$) and then for the $c_{i}$ (fixed $a_{i}$ and $b_{i}$). Those subproblems can be reduced to least squares. Other approximate decompositions of $T$ are possible.

The theory of tensor decompositions (multilinear algebra) is driven by applications. We must be able to compute with $T$. So the algorithms for multiway tensors are steadily improving, even without the orthogonality properties of an SVD.

<!-- page 418 -->

# A7 The Condition Number of a Matrix Problem

The condition number measures the ratio of (change in solution) to (change in data). The most common problem is to solve $n$ linear equations $Ax=b$ in $n$ unknowns $x$. In this case the data is $b$ and the solution is $x=A^{-1}b$. The matrix $A$ is fixed. The change in the data is $\Delta b$ and the change in the solution is $\Delta x=A^{-1}\Delta b$.

We have to decide the meaning of “change”. Do we compute the absolute change $\|\Delta b\|$ or the relative change $\|\Delta b\|/\|b\|$? That decision for the data $b$ will bring a similar decision for the condition number of $A$.

$\text{Absolute condition}=\max_{b,\Delta b}\frac{||\Delta x||}{||\Delta b||}=\max\frac{||A^{-1}\Delta b||}{||\Delta b||}$ $\text{Relative condition}=\max_{b,\Delta b}\frac{||\Delta x||/||x||}{||\Delta b||/||b||}$ (1)

The absolute choice looks good but it has a problem. If we divide the matrix $A$ by 10, we are multiplying $A^{-1}$ by 10. The absolute condition goes up by 10. But solving $Ax=b$ did not become 10 times harder. The relative condition number is the right choice.

$$
\text{cond}(A)=\max_{\boldsymbol{b},\Delta\boldsymbol{b}}\frac{||A^{-1}\Delta\boldsymbol{b}||}{||\Delta\boldsymbol{b}||}\frac{||A\boldsymbol{x}||}{||\boldsymbol{x}||}=||\boldsymbol{A}^{-1}||||\boldsymbol{A}||=\frac{\sigma_{\max}}{\sigma_{\min}}\tag{2}
$$

If $A$ is the simple diagonal matrix $\Sigma$ with entries $\sigma_{1}\geq\cdots\geq\sigma_{r}=\sigma_{\min}$, then its norm is $\sigma_{\max}=\sigma_{1}$. The norm of $A^{-1}$ is $1/\sigma_{\min}$. The orthogonal matrices $U$ and $V$ in the SVD leave the norms unchanged. So the ratio $\sigma_{\max}/\sigma_{\min}$ is $\text{cond}(A)$. We are using the usual measure of length $\|\boldsymbol{x}\|^{2}=x_{1}^{2}+\cdots+x_{n}^{2}$.

Notice that $\sigma_{\min}$ ($not\lambda_{\min}$) measures the distance from $A$ to the nearest singular matrix. At first we might expect to see $A-\lambda_{\min}I$, bringing the smallest eigenvalue to zero. Wrong. The nearest singular matrix to $A=U\Sigma V^{\mathrm{T}}$ is $U(\Sigma-\sigma_{\min}I)V^{\mathrm{T}}$ because the orthogonal matrices $U$ and $V^{\mathrm{T}}$ don't affect the norm. Bring the smallest singular value to zero.

Each eigenvalue of $A$ also has a condition number. Suppose $\lambda$ is a simple root (not a repeated root) of the equation $\det(A-\lambda I)=0$. Then $Ax=\lambda x$ and $A^{\mathrm{T}}y=\lambda y$ for unit eigenvectors $\|x\|=\|y\|=1$. The condition number of $\lambda$ is $1/|y^{\mathrm{T}}x|$. In other words it is $1/|\cos\theta|$, where $\theta$ is the angle between the right eigenvector $x$ and the left eigenvector $y$. (The name left comes from the equation $y^{\mathrm{T}}A=\lambda y^{\mathrm{T}}$, with $y^{\mathrm{T}}$ on the left side of $A$.)

Notice that a symmetric matrix $A$ will have $y=x$ with $\cos\theta=1$. The eigenvalue problem is perfectly conditioned for symmetric matrices just as $Qx=b$ is perfectly conditioned for orthogonal matrices with $\|Q\|\|Q^{-1}\|=1=conditionnumberofQ$. The formula $1/|y^{T}x|$ comes from the change $\Delta\lambda\approx(y^{T}\Delta A x)/y^{T}x$ in the eigenvalue created by a small change $\Delta A$ in the matrix.

<!-- page 419 -->

# A8 Markov Matrices and Perron-Frobenius

This appendix is about positive matrices (all $a_{ij}>0$) and nonnegative matrices (all $a_{ij}\geq0$). Markov matrices $M$ are important examples, when every column of $M$ adds to 1. Positive numbers adding to 1 makes you think of probabilities.

A useful fact about any Markov matrix $M$: The largest eigenvalue is always $\lambda=1$. We know that every column of $M-I$ adds to zero. So the rows of $M-I$ add to a row of zeros, and $M-I$ is not invertible: $\lambda=1$ is an eigenvalue of $M$. Here are two examples:

$A=\begin{bmatrix}0.8&0.3\\0.2&0.7\end{bmatrix}$ has eigenvalues 1 and $\frac{1}{2}$ $B=\begin{bmatrix}0&1\\1&0\end{bmatrix}$ has eigenvalues 1 and -1

That matrix $A$ is typical of Markov. The eigenvectors are $x_{1}=(0.6,0.4)$ and $x_{2}=(1,-1)$:

$\left[\begin{array}{ll}0.8&0.3\\0.2&0.7\end{array}\right]\left[\begin{array}{l}0.6\\0.4\end{array}\right]=1\left[\begin{array}{l}0.6\\0.4\end{array}\right]$ is a steady state $\quad A>0\quad\lambda_{\max}>0$ Eigenvector $>0$

$\left[\begin{array}{rr}0.8&0.3\\0.2&0.7\end{array}\right]\left[\begin{array}{r}1\\-1\end{array}\right]=\frac{1}{2}\left[\begin{array}{r}1\\-1\end{array}\right]$ is a “transient” that disappears

Our favorite example is based on rental cars in Chicago and Denver. We start with 100 cars in Chicago and no cars in Denver: $y_{0}=(100,0)$. Every month we multiply the current vector $y_{n}$ by $A$ to find $y_{n+1}$: the number in Chicago and Denver after $n+1$ months:

$$
\mathbf{y}_{0}=\left[\begin{array}{c}100\\0\end{array}\right]\quad\mathbf{y}_{1}=\left[\begin{array}{c}80\\20\end{array}\right]\quad\mathbf{y}_{2}=\left[\begin{array}{c}70\\30\end{array}\right]\quad\mathbf{y}_{3}=\left[\begin{array}{c}65\\35\end{array}\right]\ldots\quad\mathbf{y}_{\infty}=\left[\begin{array}{c}60\\40\end{array}\right].
$$

That steady state (60, 40) is an eigenvector of $A$ for $\lambda=1$. If we had started with $y_{0}=(60,40)$ then we would have stayed there forever. Starting at $(100,0)$ we needed to get 40 cars to Denver. You see that number 40 at time zero reduced to 20 at time 1, 10 at time 2, and 5 at time 3. That is the effect of the other eigenvalue $\lambda=\frac{1}{2}$, dividing its eigenvector by 2 at every step:

$$
\boldsymbol{y}_{0}=\left[\begin{array}{c}60\\40\end{array}\right]+\left[\begin{array}{c}40\\-40\end{array}\right]\quad\boldsymbol{y}_{1}=\left[\begin{array}{c}60\\40\end{array}\right]+\left[\begin{array}{c}20\\-20\end{array}\right]\cdots\boldsymbol{y}_{n}=\left[\begin{array}{c}60\\40\end{array}\right]+\left(\frac{1}{2}\right)^{n}\left[\begin{array}{c}40\\-40\end{array}\right].
$$

This is $\mathbf{y}_{n}=A^{n}\mathbf{y}_{0}$ coming from the single step equation $\mathbf{y}_{n+1}=A\mathbf{y}_{n}$. In matrix notation, $A^{n}$ approaches rank one !

$$
A^{n}=(X\Lambda X^{-1})^{n}=X\Lambda^{n}X^{-1}=\begin{bmatrix}0.6&1\\0.4&-1\end{bmatrix}\begin{bmatrix}1\\&(\frac{1}{2})^{n}\end{bmatrix}\begin{bmatrix}1&1\\0.4&-0.6\end{bmatrix}\to A^{\infty}=\begin{bmatrix}0.6&0.4\\0.4&0.4\end{bmatrix}
$$

You have now seen a typical Markov matrix with $\lambda_{\max}=1$. Its eigenvector $(0.6,0.4)$ is the survivor as time goes forward. All small eigenvalues have $\lambda^{n}\to0$. But our second Markov example has a second eigenvalue $\lambda=-1$. Now we don't approach a steady state:

$$
B=\begin{bmatrix}0&1\\1&0\end{bmatrix}\text{ has eigenvalue }\lambda_{1}=1\text{ with }x_{1}=\begin{bmatrix}1\\1\end{bmatrix}\text{ and }\lambda_{2}=-1\text{ with }x_{2}=\begin{bmatrix}1\\-1\end{bmatrix}.
$$

<!-- page 420 -->

The zeros in $B$ allow that second eigenvalue $\lambda_{2}=-1$ to have the same size as $\lambda_{1}=1$. All cars switch cities every month (Chicago to Denver and Denver to Chicago). If we start at $y_{0}=(60,40)$ then the next month reverses to $y_{1}=By_{0}=(40,60)$:

$$
y_{0}=\begin{bmatrix}60\\40\end{bmatrix}=\begin{bmatrix}50\\50\end{bmatrix}+\begin{bmatrix}10\\-10\end{bmatrix}\quad y_{1}=\begin{bmatrix}40\\60\end{bmatrix}=\begin{bmatrix}50\\50\end{bmatrix}-\begin{bmatrix}10\\-10\end{bmatrix}\quad y_{2}=y_{0}\quad y_{3}=y_{1}\ldots
$$

No steady state because $\lambda_{2}=-1$ also has size $|\lambda_{2}|=1$. This will not happen when the Markov matrix $A$ has all $a_{ij}>0$. $|\lambda_{1}|=|\lambda_{2}|$ might happen when $B$ has some $B_{ij}=0$.
Perron found the proof in the first case $A_{ij}>0$. Then Frobenius allowed $B_{ij}=0$. In this short appendix we stay with Perron. Every positive matrix $A$ is allowed.

# Theorem (Perron) All numbers in $Ax=\lambda_{\max}x$ are strictly positive.

Proof Start with $A>0$. The key idea is to look at all numbers $t$ such that $Ax\geq tx$ for some nonnegative vector $x$ (other than $x=0$). We are allowing inequality in $Ax\geq tx$ in order to have many small positive candidates $t$. For the largest value $t_{\max}$ (which is attained), we will show that equality holds: $Ax=t_{\max}x$. Then $t_{\max}$ is our eigenvalue $\lambda_{\max}$ and $x$ is the positive eigenvector—which we now prove.

If $Ax\geq t_{\max}x$ is not an equality, multiply both sides by $A$. Because $A>0$, that produces a strict inequality $A^{2}x>t_{\max}Ax$. Therefore the positive vector $y=Ax$ satisfies $Ay>t_{\max}y$. This means that $t_{\max}$ could be increased. This contradiction forces the equality $Ax=t_{\max}x$, and we have an eigenvalue. Its eigenvector $x$ is positive because on the left side of that equality, $Ax$ is sure to be positive.

To see that no eigenvalue can be larger than $t_{\max}$, suppose $Az=\lambda z$. Since $\lambda$ and $z$ may involve negative or complex numbers, we take absolute values: $|\lambda||z|=|Az|\leq A|z|$ by the “triangle inequality.” This $|z|$ is a nonnegative vector, so this $|\lambda|$ is one of the possible candidates $t$. Therefore $|\lambda|$ cannot exceed $t_{\max}$—which must be $\lambda_{\max}$.

Many Markov examples start with a zero in the matrix (Frobenius) but then $A^{2}$ or some higher power $A^{m}$ is strictly positive (Perron). So we can apply Perron. These “primitive matrices” also have one steady state eigenvector from the eigenvalue $\lambda=1$.

The big example is the Google matrix $G$ that is the basis for the PageRank algorithm. (A major company survives entirely on linear algebra.) The matrix starts with $A_{ij}=1$ when page $j$ has a link to page $i$. Then divide each column $j$ of $A$ by the number of outgoing links: now column sums = 1. Finally $G_{ij}=\alpha A_{ij}+(1-\alpha)/N$ is Google’s choice so that every $G_{ij}>0$ (Perron). See Wikipedia and the book by Amy Langville and Carl Meyer (which is quickly found using Google).

# Reference

Amy Langville and Carl Meyer, Google’s Page Rank and Beyond: The Science of Search Engine Rankings, Princeton University Press (2011).

<!-- page 421 -->

# A9 Elimination and Factorization

If a matrix $A$ has rank $r$, then its row echelon form (from elimination) contains the identity matrix in its first $r$ independent columns. How do we interpret the matrix $F$ that appears in the remaining columns of that echelon form? $F$ multiplies those first $r$ independent columns of $A$ to give its $n-r$ dependent columns. Then $F$ reveals bases for the row space and the nullspace of the original matrix $A$. And $F$ is the key to the column-row factorization $A=CR$.

1. Elimination must be just about the oldest algorithm in linear algebra. By systematically producing zeros in a matrix, it simplifies the solution of $m$ equations $Ax=b$. We take as example this 3 by 4 matrix $A$, with row $1+\text{row }2=\text{row }3$. Then its rank is $r=2$, and we execute the familiar elimination steps to find its reduced row echelon form $Z$:

$$
A=\left[\begin{array}{l l l l}1&2&11&17\\3&7&37&57\\4&9&48&74\end{array}\right]\to Z=\left[\begin{array}{l l l l}1&0&3&5\\0&1&4&6\\0&0&0&0\end{array}\right].
$$

At this point, we pause the algorithm to ask a question: How is $Z$ related to $A$? One answer comes from the fundamental subspaces associated with $A$:

1) The two nonzero rows of $Z$ (call them $R$) are a basis for the row space of $A$.

2) The first two columns of $A$ (call them $C$) are a basis for the column space of $A$.

3) The nullspace of $Z$ equals the nullspace of $A$ (orthogonal to the same row space).

Those were our reasons for elimination in the first place. “Simplify the matrix $A$ without losing the information it contains.” By applying the same steps to the right hand side of $Ax=b$, we reach $Zx=d$—with the same solutions $x$ and the simpler matrix $Z$.

The object of this short note is to express the result of elimination in a different way. This factorization cannot be new, but it deserves new emphasis.

Elimination factors $A$ into $C$ times $R=(m\times r)$ times $(r\times n)$

$$
A=\left[\begin{array}{c c c c}1&2&11&17\\3&7&37&57\\4&9&48&74\end{array}\right]=\left[\begin{array}{c c c}1&2\\3&7\\4&9\end{array}\right]\left[\begin{array}{c c c}1&0&3&5\\0&1&4&6\end{array}\right]=CR
$$

C has full column rank $r=2$ and $R$ has full row rank $r=2$. When we establish that $A=CR$ is true for every matrix $A$, this factorization brings with it a proof of the first great theorem in linear algebra: Column rank equals row rank.

<!-- page 422 -->

2. Here is a description of $C$ and $R$ that is independent of the algorithm (row operations) that computes them.

Suppose the first $r$ independent columns of $A$ go into $C$. Then the other $n-r$ columns of $A$ must be combinations $CF$ of those independent columns in $C$. That key matrix $F$ is part of the row factor $R=\begin{bmatrix}I&F\end{bmatrix}P$, with $r$ independent rows. Then right away we have $A=CR$:

$$
A=CR=[\begin{matrix}C&CF\end{matrix}]P=[\begin{matrix}\text{Indep cols}&\text{Dep cols}\end{matrix}]\text{Permute cols}\tag{1}
$$

If the $r$ independent columns come first in $A$, that permutation matrix will be $P=I$. Otherwise we need $P$ to permute the $n$ columns of $C$ and $CF$ into correct position in $A$. Here is an example of $A=C\begin{bmatrix}I&F\end{bmatrix}P$ in which $P$ exchanges columns 2 and 3:

$$
A=\begin{bmatrix}1&2&3&4\\1&2&4&5\end{bmatrix}=\begin{bmatrix}1&3\\1&4\end{bmatrix}\begin{bmatrix}1&2&0&1\\0&0&1&1\end{bmatrix}=\begin{bmatrix}1&3\\1&4\end{bmatrix}\begin{bmatrix}1&0&2&1\\0&1&0&1\end{bmatrix}P=CR.\tag{2}
$$

The essential information in $\mathbf{rref}(A)$ is the list of $r$ independent columns of $A$, and the matrix $F$ ($r$ by $n-r$) that combines those independent columns to give the $n-r$ dependent columns $CF$ in $A$. This uniquely defines $\mathbf{rref}(A)$.

3. The factorization $A=CR$ is confirmed. But how do we determine the first $r$ independent columns in $A$ (going into $C$) and the dependencies of the remaining $n-r$ columns $CF$? This is the moment for row operations on $A$. Three operations are allowed, all invertible, to put $A$ into its reduced row echelon form $Z=r\mathbf{ref}(A)$:

(a) Subtract a multiple of one row from another row (below or above)

(b) Exchange two rows

(c) Divide a row by its first nonzero entry

All linear algebra teachers and a positive fraction of students know those steps and their outcome $rref(A)$. It contains an $r$ by $r$ identity matrix $I$ (only zeros can precede those 1's). The position of $I$ reveals the first $r$ independent columns of $A$. And equation (1) above reveals the meaning of $F$ ! It tells us how the $n-r$ dependent columns $CF$ of $A$ come from the independent columns in $C$. The remaining $m-r$ dependent rows of $A$ must become zero rows in $Z$:

$$
Elimination\ reduces\ A\ to\ Z=rref(A)=\begin{bmatrix}I&F\\0&0\end{bmatrix}P\tag{3}
$$

This is Gauss-Jordan elimination : operating on rows above the pivot row as well as below. But the matrix that reduces $A$ to this echelon form is less important than the factorization $A=CR$ that it uncovers in equation (1).

<!-- page 423 -->

4. Before we apply $A=CR$ to solving $Ax=0$, we want to give a column by column (left to right) construction of $\mathbf{rref}(A)$ from $A$. After elimination on $k$ columns, that part of the matrix is in its own $\mathbf{rref}$ form. We are ready for elimination on the current column $k+1$. This new column has an upper part $u$ and a lower part $\ell$:

$$
\textbf{First}\boldsymbol{k}+\boldsymbol{1}\textbf{ columns}\quad\left[\begin{array}{cc}I_{k}&F_{k}\\0&0\end{array}\right]P_{k}\text{ followed by }\left[\begin{array}{c}\boldsymbol{u}\\\ell\end{array}\right].\tag{4}
$$

The big question is: Does this new column $k+1$ join with $I_{k}$ or $F_{k}$?

If $\ell$ is all zeros, the new column is dependent on the first $k$ columns. Then $u$ joins with $F_{k}$ to produce $F_{k+1}$ in the next step to column $k+2$.

If $\ell$ is not all zero, the new column is independent of the first $k$ columns. Pick any nonzero in $\ell$ (preferably the largest) as the pivot. Move that row of $A$ to the top of $\ell$. Then use that pivot row to zero out (by standard elimination) all the rest of column $k+1$. (That step is expected to change the columns after $k+1$.) Column $k+1$ joins with $I_{k}$ to produce $I_{k+1}$. We adjust $P_{k}$ and we are ready for column $k+2$.

At the end of elimination, we have a most desirable list of column numbers. They tell us the first $r$ independent columns of $A$. Those are the columns of $C$. They led to the identity matrix $I_{r\text{ by }r}$ in the row factor $R$ of $A=CR$.

5. What is achieved by reducing $A$ to $\mathbf{rref}(A)$? The row space is not changed! Then its orthogonal complement (the nullspace of $A$) is not changed. Each column of $CF$ tells us how a dependent column of $A$ is a combination of the independent columns in $C$. Effectively, the columns of $F$ are telling us $n-r$ solutions to $Ax=0$.

This is easiest to see by the example in Section 1:

$$
\begin{array}{c}x_{1}+2x_{2}+11x_{3}+17x_{4}=0\\3x_{1}+7x_{2}+37x_{3}+57x_{4}=0\end{array}\text{ reduces to }\begin{array}{c}x_{1}+3x_{3}+5x_{4}=0\\x_{2}+4x_{3}+6x_{4}=0\end{array}
$$

The solution with $x_{3}=1$ and $x_{4}=0$ is $\boldsymbol{x}=\begin{bmatrix}-3&-4&1&0\end{bmatrix}^{\mathrm{T}}$. Notice 3 and 4 from $F$. The second solution with $x_{3}=0$ and $x_{4}=1$ is $\boldsymbol{x}=\begin{bmatrix}-5&-6&0&1\end{bmatrix}^{\mathrm{T}}$. Those solutions are the two columns of $\boldsymbol{X}$ in $\boldsymbol{AX}=0$. (This example has $P=I$.) The $n-r$ columns of $\boldsymbol{X}$ are a natural basis for the nullspace of $\boldsymbol{A}$:
解法1：

$$
A=C\begin{bmatrix}I&F\end{bmatrix}P\text{ multiplies }X=P^{\text{T}}\begin{bmatrix}-F\\I_{n-r}\end{bmatrix}\text{ to give}
$$

$$
AX=-CF+CF=0.\tag{5}
$$

Each column of $X$ solves $Ax=0$ (note that $PP^{T}=I$). Those $n-r$ solutions in $X$ tell us what we know: Each dependent column of $A$ is a combination of the independent columns in $C$. In the example, column 3 = 3 (column 1) + 4 (column 2).

<!-- page 424 -->

Gauss-Jordan elimination leading to $A=CR$ is less efficient than the Gauss process that directly solves $Ax=b$. The latter stops at a triangular system $Ux=c$: back substitution produces $x$. Gauss-Jordan has the extra cost of eliminating upwards. If we only want to solve $n$ by $n$ equations, stopping at a triangular factorization is faster.

6. Block elimination The row operations that reduce $A$ to its echelon form produce one zero at a time. A key part of that echelon form is an $r$ by $r$ identity matrix. If we think on a larger scale—instead of one row at a time—that output $I$ tells us that some $r$ by $r$ matrix has been inverted. Following that lead brings a “matrix understanding” of elimination.

Suppose that the matrix $W$ in the first $r$ rows and columns of $A$ is invertible. Then elimination takes all its instructions from $W$! One entry at a time—or all at once by “block elimination”—$W$ will change to $I$. In other words, the first $r$ rows of $A$ will yield $I$ and $F$. This identifies $F$ as $W^{-1}H$. And the last $m-r$ rows will become zero rows.

$$
\text{Block elimination}\quad\boldsymbol{A}=\left[\begin{array}{cc}\boldsymbol{W}&\boldsymbol{H}\\\boldsymbol{J}&\boldsymbol{K}\end{array}\right]\text{ reduces to }\left[\begin{array}{cc}\boldsymbol{I}&\boldsymbol{F}\\\boldsymbol{0}&\boldsymbol{0}\end{array}\right]=\text{rref}(\boldsymbol{A}).\tag{6}
$$

That just expresses the facts of linear algebra: If $A$ begins with $r$ independent rows and its rank is $r$, then the remaining $m-r$ rows are combinations of those first $r$ rows : $[J\quad K]=JW^{-1}[W\quad H]$. Those $m-r$ rows become zero rows in elimination.

In general that first $r$ by $r$ block might not be invertible. But elimination will find $W$. We can move $W$ to the upper left corner by row and column permutations $P_{r}$ and $P_{c}$. Then the full expression of block elimination to reduced row echelon form is

$$
PrAP_{c}=\left[\begin{array}{cc}W&H\\J&K\end{array}\right]\to\left[\begin{array}{cc}I&W^{-1}H\\0&0\end{array}\right]\tag{7}
$$

7. This raises an interesting point. Since $A$ has rank $r$, we know that it has $r$ independent rows and $r$ independent columns. Suppose those rows are in a submatrix $B$ and those columns are in a submatrix $C$. Is it always true that the $r$ by $r$ “intersection” $W$ of those rows with those columns will be invertible? (Everyone agrees that somewhere in $A$ there is an $r$ by $r$ invertible submatrix. The question is whether $B\cap C$ can be counted on to provide such a submatrix.) Is $W$ automatically full rank?

The answer is yes. The intersection of $r$ independent rows of $A$ with $r$ independent columns does produce a matrix $W$ of rank $r$. $W$ is invertible.

Proof: Every column of $A$ is a combination of the $r$ columns of $C$.

Every column of the $r$ by $n$ matrix $B$ is the same combination of the $r$ columns of $W$. Since $B$ has rank $r$, its column space is all of $\mathbf{R}^{r}$.

Then the column space of $W$ is also $\mathbf{R}^{r}$ and the square submatrix $W$ has rank $r$.

<!-- page 425 -->

# A10 Computer Graphics

Computer graphics deals with images. The images are moved around. Their scale is changed. Three dimensions are projected onto two dimensions. All the main operations are done by matrices—but the shape of these matrices is surprising.

The transformations of three-dimensional space are done with 4 by 4 matrices. You would expect 3 by 3. The reason for the change is that one of the four key operations cannot be done with a 3 by 3 matrix multiplication. Here are the four operations:

Translation (shift the origin to another point $P_{0}=(x_{0},y_{0},z_{0})$)

Rescaling. (by $c$ in all directions or by different factors $c_{1},c_{2},c_{3}$)

Rotation (around an axis through the origin or an axis through $P_{0}$)

Projection (onto a plane through the origin or a plane through $P_{0}$).

Translation is the easiest—just add $(x_{0},y_{0},z_{0})$ to every point. But this is not linear! No 3 by 3 matrix can move the origin. So we change the coordinates of the origin to $(0,0,0,1)$. This is why the matrices are 4 by 4. The “homogeneous coordinates” of the point $(x,y,z)$ are $(x,y,z,1)$ and we now show how they work.

1. Translation Shift the whole three-dimensional space along the vector $v_{0}$. The origin moves to $(x_{0},y_{0},z_{0})$. This vector $v_{0}$ is added to every point $v$ in $\mathbf{R}^{3}$. Using homogeneous coordinates, the 4 by 4 matrix $T$ shifts the whole space by $v_{0}$:

![](../images/c99468edb26cd06fc0a477b7.png)

Important: Computer graphics works with row vectors. We have row times matrix instead of matrix times column. You can quickly check that $[0001]T=[x_{0}y_{0}z_{0}1]$.

To move the points $(0,0,0)$ and $(x,y,z)$ by $v_{0}$, change to homogeneous coordinates $(0,0,0,1)$ and $(x,y,z,1)$. Then multiply by $T$. A row vector times $T$ gives a row vector. Every $v$ moves to $v+v_{0}$: $[x\ y\ z\ 1]T=[x+x_{0}\ y+y_{0}\ z+z_{0}\ 1]$.

The output tells where any $v$ will move. (It goes to $v+v_{0}$.) Translation is now achieved by a matrix, which was impossible in $\mathbf{R}^{3}$.

2. Scaling To make a picture fit a page, we change its width and height. A copier will rescale a figure by 90%. In linear algebra, we multiply by .9 times the identity matrix. That matrix is normally 2 by 2 for a plane and 3 by 3 for a solid. In computer graphics, with homogeneous coordinates, the matrix is one size larger:

$$
Rescale\ the\ plane:\quad S=\begin{bmatrix}.9&&\\&.9&\\&&1\end{bmatrix}\quadRescale\ a\ solid:\quad S=\begin{bmatrix}c&0&0&0\\0&c&0&0\\0&0&c&0\\0&0&0&1\end{bmatrix}.
$$

<!-- page 426 -->

Important: $S$ is not $cI$. We keep the “1” in the lower corner. Then $[x,y,1]$ times $S$ is the correct answer in homogeneous coordinates. The origin stays in its normal position because $[001]S=[001]$.

If we change that 1 to c, the result is strange. The point $(cx,cy,cz,c)$ is the same as $(x,y,z,1)$. The special property of homogeneous coordinates is that multiplying by $cI$ does not move the point. The origin in $\mathbf{R}^{3}$ has homogeneous coordinates $(0,0,0,1)$ and $(0,0,0,c)$ for every nonzero c. This is the idea behind the word “homogeneous.”

Scaling can be different in different directions. To fit a full-page picture onto a half-page, scale the $y$ direction by $\frac{1}{2}$. To create a margin, scale the $x$ direction by $\frac{3}{4}$. The graphics matrix is diagonal but not 2 by 2. It is 3 by 3 to rescale a plane and 4 by 4 to rescale a space :

Scaling matrices $S=\begin{bmatrix}\frac{3}{4}&&\\&\frac{1}{2}&\\&&1\end{bmatrix}$ and $S=\begin{bmatrix}c_{1}&&\\&c_{2}&\\&&c_{3}&\\&&&1\end{bmatrix}$.

That last matrix $S$ rescales the $x,y,z$ directions by positive numbers $c_{1},c_{2},c_{3}$. The extra column in all these matrices leaves the extra 1 at the end of every vector.

Summary The scaling matrix $S$ is the same size as the translation matrix $T$. They can be multiplied. To translate and then rescale, multiply $vTS$. To rescale and then translate, multiply $vST$. Are those different? Yes.

The point $(x,y,z)$ in $\mathbf{R}^{3}$ has homogeneous coordinates $(x,y,z,1)$ in $\mathbf{P}^{3}$. This “projective space” is not the same as $\mathbf{R}^{4}$. It is still three-dimensional. To achieve such a thing, $(cx,cy,cz,c)$ is the same point as $(x,y,z,1)$. Those points of projective space $\mathbf{P}^{3}$ are really lines through the origin in $\mathbf{R}^{4}$.

Computer graphics uses affine transformations, linear plus shift. An affine transformation $T$ is executed on $\mathbf{P}^{3}$ by a 4 by 4 matrix with a special fourth column:

$$
A=\begin{bmatrix}a_{11}&a_{12}&a_{13}&0\\a_{21}&a_{22}&a_{23}&0\\a_{31}&a_{32}&a_{33}&0\\a_{41}&a_{42}&a_{43}&1\end{bmatrix}=\begin{bmatrix}T(1,0,0)&0\\T(0,1,0)&0\\T(0,0,1)&0\\T(0,0,0)&1\end{bmatrix}.
$$

The usual 3 by 3 matrix tells us three outputs, this tells four. The usual outputs come from the inputs $(1,0,0)$ and $(0,1,0)$ and $(0,0,1)$. When the transformation is linear, three outputs reveal everything. When the transformation is affine, the matrix also contains the output from $(0,0,0)$. Then we know the shift.

3. Rotation A rotation in $\mathbf{R}^{2}$ or $\mathbf{R}^{3}$ is achieved by an orthogonal matrix $Q$. The determinant is +1. (With determinant -1 we get an extra reflection through a mirror.) Include the extra column when you use homogeneous coordinates!

$$
Q=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\quad\text{becomes}\quad R=\begin{bmatrix}\cos\theta&-\sin\theta&0\\\sin\theta&\cos\theta&0\\0&0&1\end{bmatrix}.
$$

Plane rotation

<!-- page 427 -->

This matrix rotates the plane around the origin. How would we rotate around a different point $(4,5)$? The answer brings out the beauty of homogeneous coordinates. Translate $(4,5)$ to $(0,0)$, then rotate by $\theta$, then translate $(0,0)$ back to $(4,5)$:

$$
\boldsymbol{v}T_{-}RT_{+}=\begin{bmatrix}x&y&1\end{bmatrix}\begin{bmatrix}1&0&0\\0&1&0\\-4&-5&1\end{bmatrix}\begin{bmatrix}\cos\theta&-\sin\theta&0\\\sin\theta&\cos\theta&0\\0&0&1\end{bmatrix}\begin{bmatrix}1&0&0\\0&1&0\\4&5&1\end{bmatrix}.
$$

I won’t multiply. The point is to apply the matrices one at a time: $v$ translates to $vT_{-}$, then rotates to $vT_{-}R$, and translates back to $vT_{-}RT_{+}$. Because each point $[x\ y\ 1]$ is a row vector, $T_{-}$ acts first. The center of rotation $(4,5)$—otherwise known as $(4,5,1)$—moves first to $(0,0,1)$. Rotation doesn’t change it. Then $T_{+}$ moves it back to $(4,5,1)$. All as it should be. The point $(4,6,1)$ moves to $(0,1,1)$, then turns by $\theta$ and moves back.

In three dimensions, every rotation $Q$ turns around an axis. The axis doesn’t move—it is a line of eigenvectors with $\lambda=1$. Suppose the axis is in the $z$ direction. The 1 in $Q$ is to leave the $z$ axis alone, the extra 1 in $R$ is to leave the origin alone:

$$
Q=\begin{bmatrix}\cos\theta&-\sin\theta&0\\\sin\theta&\cos\theta&0\\0&0&1\end{bmatrix}\quad\text{and}\quad R=\begin{bmatrix}&&&0\\&Q&&0\\&&&0\\0&0&0&1\end{bmatrix}.
$$

Now suppose the rotation is around the unit vector $\boldsymbol{a}=(a_{1},a_{2},a_{3})$. With this axis $\boldsymbol{a}$, the rotation matrix $Q$ which fits into $R$ has three parts:

$$
Q=(\cos\theta)I+(1-\cos\theta)\begin{bmatrix}a_{1}^{2}&a_{1}a_{2}&a_{1}a_{3}\\a_{1}a_{2}&a_{2}^{2}&a_{2}a_{3}\\a_{1}a_{3}&a_{2}a_{3}&a_{3}^{2}\end{bmatrix}-\sin\theta\begin{bmatrix}0&a_{3}&-a_{2}\\-a_{3}&0&a_{1}\\a_{2}&-a_{1}&0\end{bmatrix}.\tag{1}
$$

The axis doesn't move because $aQ=a$. When $a=(0,0,1)$ is in the $z$ direction, this $Q$ becomes the previous $Q$—for rotation around the $z$ axis.

The linear transformation $Q$ always goes in the upper left block of $R$. Below it we see zeros, because rotation leaves the origin in place. When those are not zeros, the transformation is affine and the origin moves.

4. Projection In a linear algebra course, most planes go through the origin. In real life, most don't. A plane through the origin is a vector space. The other planes are affine spaces, sometimes called “flats.” An affine space is what comes from translating a vector space.

We want to project three-dimensional vectors onto planes. Start with a plane through the origin, whose unit normal vector is $n$. (We will keep $n$ as a column vector.) The vectors in the plane satisfy $n^{\mathrm{T}}v=0$. The usual projection onto the plane is the matrix $I-nn^{\mathrm{T}}$. To project a vector, multiply by this matrix. The vector $n$ is projected to zero, and the in-plane vectors $v$ are projected onto themselves:

$$
(I-nn^{\mathrm{T}})n=n-n(n^{\mathrm{T}}n)=0\quad\text{and}\quad(I-nn^{\mathrm{T}})v=v-n(n^{\mathrm{T}}v)=v.
$$

<!-- page 428 -->

In homogeneous coordinates the projection matrix becomes 4 by 4 (but the origin doesn't move):

Projection onto the plane $n^{\mathrm{T}}v=0$ $P=\begin{bmatrix}0\\I-nn^{\mathrm{T}}&0\\0\\0&0&0&1\end{bmatrix}$.

Now project onto a plane $n^{\mathrm{T}}(v-v_{0})=0$ that does not go through the origin. One point on the plane is $v_{0}$. This is an affine space (or a flat). It is like the solutions to $Av=b$ when the right side is not zero. One particular solution $v_{0}$ is added to the nullspace—to produce a flat.

The projection onto the flat has three steps. Translate $v_{0}$ to the origin by $T_{-}$. Project along the $n$ direction, and translate back along the row vector $v_{0}$:

$$
Projection onto a flat\qquad T_{-}PT_{+}=\begin{bmatrix}I&0\\-v_{0}&1\end{bmatrix}\begin{bmatrix}I-nn^{\mathrm{T}}&0\\0&1\end{bmatrix}\begin{bmatrix}I&0\\v_{0}&1\end{bmatrix}.
$$

I can’t help noticing that $T_{-}$ and $T_{+}$ are inverse matrices: translate and translate back. They are like the elementary matrices of Chapter 2.

The exercises will include reflection matrices, also known as mirror matrices. These are the fifth type needed in computer graphics. A reflection moves each point twice as far as a projection—the reflection goes through the plane and out the other side. So change the projection $I-nn^{T}$ to $I-2nn^{T}$ for a mirror matrix.

The matrix $P$ gave a “parallel” projection. All points move parallel to $n$, until they reach the plane. The other choice in computer graphics is a “perspective” projection. This is more popular because it includes foreshortening. With perspective, an object looks larger as it moves closer. Instead of staying parallel to $n$ (and parallel to each other), the lines of projection come toward the eye—the center of projection. This is how we perceive depth in a two-dimensional photograph.

The basic problem of computer graphics starts with a scene and a viewing position. Ideally, the image on the screen is what the viewer would see. The simplest image assigns just one bit to every small picture element—called a pixel. It is light or dark. This gives a black and white picture with no shading. You would not approve. In practice, we assign shading levels between 0 and $2^{8}$ for three colors like red, green, and blue. That means $8\times3=24$ bits for each pixel. Multiply by the number of pixels, and a lot of memory is needed!

Physically, a raster frame buffer directs the electron beam. It scans like a television set. The quality is controlled by the number of pixels and the number of bits per pixel. In this area, the standard text is Computer Graphics: Principles and Practice by Hughes, Van Dam, McGuire, Skylar, Foley, Feiner, and Akeley (3rd edition, Addison-Wesley, 2014). Notes by Ronald Goldman and by Tony DeRose were excellent references.

<!-- page 429 -->

# REVIEW OF THE KEY IDEAS

1. Computer graphics needs shift operations $T(\boldsymbol{v})=\boldsymbol{v}+\boldsymbol{v}_{0}$ as well as linear operations $T(\boldsymbol{v})=A\boldsymbol{v}$.

2. A shift in $\mathbf{R}^{n}$ can be executed by a matrix of order $n+1$, using homogeneous coordinates.

3. The extra component 1 in $[xyz1]$ is preserved when all matrices have the numbers 0, 0, 0, 1 as last column.

# Problem Set A10

1 A typical point in $\mathbf{R}^{3}$ is $xi+yj+zk$. The coordinate vectors $i$, $j$, and $k$ are $(1,0,0)$, $(0,1,0)$, $(0,0,1)$. The coordinates of the point are $(x,y,z)$.
This point in computer graphics is $xi+yj+zk+origin$. Its homogeneous coordinates are $(,$ , $,$ ). Other coordinates for the same point are $(,$ , $,$ ).
2 A linear transformation $T$ is determined when we know $T(i)$, $T(j)$, $T(k)$. For an affine transformation we also need $T($____). The input point $(x,y,z,1)$ is transformed to $xT(i)+yT(j)+zT(k)+$____.
3 Multiply the 4 by 4 matrix $T$ for translation along $(1,4,3)$ and the matrix $T_{1}$ for translation along $(0,2,5)$. The product $TT_{1}$ is translation along _____.
4 Write down the 4 by 4 matrix $S$ that scales by a constant $c$. Multiply $ST$ and also $TS$, where $T$ is translation by $(1,4,3)$. To blow up the picture around the center point $(1,4,3)$, would you use $vST$ or $vTS$?
5 What scaling matrix $S$ (in homogeneous coordinates, so 3 by 3) would produce a 1 by 1 square page from a standard 8.5 by 11 page?
6 What 4 by 4 matrix would move a corner of a cube to the origin and then multiply all lengths by 2? The corner of the cube is originally at $(1,1,2)$.
7 When the three matrices in equation 1 multiply the unit vector $a$, show that they give $(\cos\theta)a$ and $(1-\cos\theta)a$ and 0. Addition gives $aQ=a$ and the rotation axis is not moved.
8 If $b$ is perpendicular to $a$, multiply by the three matrices in 1 to get $(\cos\theta)b$ and 0 and a vector perpendicular to $b$. So $Qb$ makes an angle $\theta$ with $b$. This is rotation.
9 What is the 3 by 3 projection matrix $I-nn^{\mathrm{T}}$ onto the plane $\frac{2}{3}x+\frac{2}{3}y+\frac{1}{3}z=0$? In homogeneous coordinates add $0,0,0,1$ as an extra row and column in $P$.
