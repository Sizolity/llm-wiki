<!-- 来源: linear-algebra-strang.pdf | PDF 页: 297-318 | 第 7 章 奇异值分解（印刷页 286–307） | engine: OXR API -->

<!-- page 297 -->

# 7 The Singular Value Decomposition (SVD)

7.1 Singular Values and Singular Vectors

7.2 Image Processing by Linear Algebra

7.3 Principal Component Analysis (PCA by the SVD)

This chapter develops one idea. That idea applies to every matrix, square or rectangular. It is an extension of eigenvectors. But now we need two sets of orthonormal vectors: input vectors $v_{1}$ to $v_{n}$ and output vectors $u_{1}$ to $u_{m}$. This is completely natural for an $m$ by $n$ matrix. The vectors $v_{1}$ to $v_{r}$ are a basis for the row space; $u_{1}$ to $u_{r}$ are a basis for the column space. Then we recover $A$ from $r$ pieces of rank one, with $r=\text{rank}(A)$ and positive singular values $\sigma_{1}\geq\sigma_{2}\geq\cdots\geq\sigma_{r}>0$ in the diagonal matrix $\Sigma$.

$$
\begin{array}{|c|}\mathbf{SVD}\\\ A=\boldsymbol{U}\boldsymbol{\Sigma}\boldsymbol{V}^{\mathrm{T}}=\sigma_{1}\boldsymbol{u}_{1}\boldsymbol{v}_{1}^{\mathrm{T}}+\sigma_{2}\boldsymbol{u}_{2}\boldsymbol{v}_{2}^{\mathrm{T}}+\cdots+\sigma_{r}\boldsymbol{u}_{r}\boldsymbol{v}_{r}^{\mathrm{T}}.\end{array}
$$

The right singular vectors $v_{i}$ are eigenvectors of $A^{\mathrm{T}}A$. They give bases for the row space and nullspace of $A$. The left singular vectors $u_{i}$ are eigenvectors of $AA^{\mathrm{T}}$. They give bases for the column space and left nullspace of $A$. Then $Av_{i}$ equals $\sigma_{i}u_{i}$ for $i\leq r$. The matrix $A$ is diagonalized by these two orthogonal bases: $AV=U\Sigma$.

Note that the nonzero columns of $U\Sigma$ are $\sigma_{1}u_{1},\ldots,\sigma_{r}u_{r}$. Then $U\Sigma$ times $V^{\mathrm{T}}$ in the box above is a column times row multiplication—parallel to $S=Q\Lambda Q^{\mathrm{T}}$ for symmetric $S$.

Each $u_{i}=v_{i}$ when $A$ is a symmetric positive definite matrix $S$. Those singular vectors will be the eigenvectors $q_{i}$. And the singular values $\sigma_{i}$ become the eigenvalues of $S$. If $A$ is not square or not symmetric, then we need $A=U\Sigma V^{\mathrm{T}}$ instead of $S=Q\Lambda Q^{\mathrm{T}}$. Figure 7.1 will show how each step from $x$ to $V^{\mathrm{T}}x=\Sigma V^{\mathrm{T}}x$ to $U\Sigma V^{\mathrm{T}}x=Ax$ acts on a circle of unit vectors $x$. They stretch the circle into an ellipse of vectors $Ax$.

The SVD is a valuable way to understand a matrix of data. In that case $AA^{\mathrm{T}}$ is the sample covariance matrix, after centering the data and dividing by $n-1$ (Section 7.3). Its eigenvalues are $\sigma_{1}^{2}$ to $\sigma_{r}^{2}$. Its eigenvectors are the $\boldsymbol{u}$'s in the SVD. Principal Component Analysis (PCA) is totally based on the singular vectors of the data matrix $A$.

The SVD allows wonderful projects, by separating a photograph = matrix of pixels into its rank-one components. Each time you include one more piece $\sigma_{i}\boldsymbol{u}_{i}\boldsymbol{v}_{i}^{\mathrm{T}}$, the picture becomes clearer. Section 7.2 shows examples and a link to an excellent website. Section 7.3 describes PCA and its connection to the covariance matrix in statistics.

<!-- page 298 -->

# 7.1 Singular Values and Singular Vectors

1 The Singular Value Decomposition of any matrix is $A=U\Sigma V^{T}$ or $AV=U\Sigma$.

2 Singular vectors $\boldsymbol{v}_{i},\boldsymbol{u}_{i}$ in $A\boldsymbol{v}_{i}=\sigma_{i}\boldsymbol{u}_{i}$ are orthonormal: $\boldsymbol{V}^{\mathrm{T}}\boldsymbol{V}=I$ and $\boldsymbol{U}^{\mathrm{T}}\boldsymbol{U}=I$.

3 The diagonal matrix $\Sigma$ contains the singular values $\sigma_{1}\geq\sigma_{2}\geq\cdots\geq\sigma_{r}>0$.

4 The squares $\sigma_{i}^{2}$ of those singular values are eigenvalues $\lambda_{i}$ of $A^{\mathrm{T}}A$ and $AA^{\mathrm{T}}$.

The eigenvectors of symmetric matrices are orthogonal. We want to go beyond symmetric matrices to all matrices—without giving up orthogonality. To make this possible for every $m$ by $n$ matrix we need one set of $n$ orthonormal vectors $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{n}$ in $\mathbf{R}^{n}$ and a second orthonormal set $\boldsymbol{u}_{1},\ldots,\boldsymbol{u}_{m}$ in $\mathbf{R}^{m}$. Instead of $S\boldsymbol{x}=\lambda\boldsymbol{x}$ we want $A\boldsymbol{v}=\sigma\boldsymbol{u}$.

This unsymmetric matrix $A$ has orthogonal inputs $v_{1},v_{2}=(1,1)$ and $(-1,1)$:

$$
\left[\begin{array}{rr}5&4\\0&3\end{array}\right]\left[\begin{array}{rr}1\\1\end{array}\right]=\left[\begin{array}{rr}9\\3\end{array}\right]\quad\text{and}\quad\left[\begin{array}{rr}5&4\\0&3\end{array}\right]\left[\begin{array}{rr}-1\\1\end{array}\right]=\left[\begin{array}{rr}-1\\3\end{array}\right].\tag{1}
$$

The outputs $(9,3)$ and $(-1,3)$ are also orthogonal ! Those v's and u's are not unit vectors but that is easily fixed. $(1,1)$ and $(-1,1)$ need to be divided by $\sqrt{2}$. $(3,1)$ and $(-1,3)$ need to be divided by $\sqrt{10}$ to give $u_{1}$ and $u_{2}$. The singular values $\sigma_{1},\sigma_{2}$ are $3\sqrt{5}$ and $\sqrt{5}$:

$$
\boxed{Av=\sigma u}\quad\left[\begin{array}{cc}5&4\\0&3\end{array}\right]v_{1}=3\sqrt{5}u_{1}\quad\mathrm{and}\quad\left[\begin{array}{cc}5&4\\0&3\end{array}\right]v_{2}=\sqrt{5}u_{2}.\tag{2}
$$

We can move from these two vector formulas to one matrix formula $AV=U\Sigma$. The inputs $v_{1}$ and $v_{2}$ go into $V$. The outputs $\sigma_{1}u_{1}$ and $\sigma_{2}u_{2}$ are in $U\Sigma$, with $\frac{\sqrt{5}}{\sqrt{10}}=\frac{1}{\sqrt{2}}$.

$$
AV=\begin{bmatrix}5&4\\0&3\end{bmatrix}\begin{bmatrix}1&-1\\1&1\end{bmatrix}=\begin{bmatrix}3&-1\\1&3\end{bmatrix}\begin{bmatrix}3\sqrt{5}&0\\0&\sqrt{5}\end{bmatrix}=U\Sigma.$
$\mathbf{A}\qquad\sqrt{2}\qquad\sqrt{10}\qquad\mathbf{\Sigma}\tag{3}
$$

V and U are orthogonal matrices ! If we multiply $AV=U\Sigma$ by $V^{\mathrm{T}}$, A will be alone :

$$
A V=U\Sigma\quad\text{becomes}\quad\boxed{A=U\Sigma V^{\mathrm{T}}}.~\mathrm{This~splits~into~}A=\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\sigma_{2}u_{2}v_{2}^{\mathrm{T}}\tag{4}
$$

Those SVD equations say everything except how to find the orthogonal $v$'s and $u$'s.

Every matrix $A$ is diagonalized by two sets of singular vectors, not one set of eigenvectors. In this 2 by 2 example, the first piece is more important than the second piece because $\sigma_{1}=3\sqrt{5}$ is greater than $\sigma_{2}=\sqrt{5}$. To recover $A$, add the pieces $\sigma_{1}u_{1}v_{1}^{T}+\sigma_{2}u_{2}v_{2}^{T}$:

$$
\frac{3\sqrt{5}}{\sqrt{10}\sqrt{2}}\left[\begin{array}{c}3\\1\end{array}\right]\left[\begin{array}{cc}1&1\end{array}\right]+\frac{\sqrt{5}}{\sqrt{10}\sqrt{2}}\left[\begin{array}{cc}-1\\3\end{array}\right]\left[\begin{array}{cc}-1&1\end{array}\right]=\frac{3}{2}\left[\begin{array}{cc}3&3\\1&1\end{array}\right]+\frac{1}{2}\left[\begin{array}{cc}1&-1\\-3&3\end{array}\right]=\left[\begin{array}{cc}5&4\\0&3\end{array}\right]
$$

<!-- page 299 -->

# The Geometry of the SVD

The SVD separates a matrix into $A=U\Sigma V^{T}$: (orthogonal) $\times$ (diagonal) $\times$ (orthogonal). In two dimensions we can draw those steps. The orthogonal matrices $U$ and $V$ rotate the plane. The diagonal matrix $\Sigma$ stretches it along the axes. Figure 7.1 shows rotation times stretching times rotation. Vectors $v$ on the circle go to $Av=\sigma u$ on an ellipse.

![](../images/800e9c630f71ff4d1745e027.png)

*Figure 7.1: $U$ and $V$ are rotations and possible reflections. $\Sigma$ stretches circle to ellipse.*

This picture applies to a 2 by 2 invertible matrix with $\sigma_{1}>0$ and $\sigma_{2}>0$. First is a rotation of any $x$ to $V^{\mathrm{T}}x$. Then $\Sigma$ stretches that vector to $\Sigma V^{\mathrm{T}}x$. Then $U$ rotates to $U\Sigma V^{\mathrm{T}}x$. We kept all determinants positive to avoid reflections. The four numbers $a,b,c,d$ in the matrix connect to two rotation angles $\theta$, $\phi$ and two numbers $\sigma_{1},\sigma_{2}$ in $\Sigma$.

$$
A=\begin{bmatrix}a&b\\c&d\end{bmatrix}=\begin{bmatrix}\cos\theta&-\sin\theta\\\sin\theta&\cos\theta\end{bmatrix}\begin{bmatrix}\sigma_{1}&\\&\sigma_{2}\end{bmatrix}\begin{bmatrix}\cos\phi&\sin\phi\\-\sin\phi&\cos\phi\end{bmatrix}.\tag{5}
$$

Question 1 If the matrix is symmetric then $b=c$. Now $A$ has 3 (not 4) parameters. How do the 4 numbers $\theta,\phi,\sigma_{1},\sigma_{2}$ reduce to 3 numbers for a symmetric matrix?
Question 2 If $\theta=30^{\circ}$ and $\sigma_{1}=2$ and $\sigma_{2}=1$ and $\phi=60^{\circ}$, what is $A$? Check $\det=2$.

$$
A=\left[\begin{array}{rr}\sqrt{3}/2&-1/2\\1/2&\sqrt{3}/2\end{array}\right]\left[\begin{array}{rr}2&\\&1\end{array}\right]\left[\begin{array}{rr}1/2&\sqrt{3}/2\\-\sqrt{3}/2&1/2\end{array}\right]=\frac{1}{4}\left[\begin{array}{rr}3\sqrt{3}&5\\-1&3\sqrt{3}\end{array}\right]\tag{6}
$$

Question 3 If A is 3 by 3 (9 parameters) then $\Sigma$ has 3 singular values. $U$ and $V$ have 3 rotations each to make $3+3+3=9$ numbers. What are those 3 rotations for a pilot? Answer: An airplane can “pitch” and “roll” and “yaw”. (See Wolfram EulerAngles).

Question 4 If $S=Q\Lambda Q^{T}$ is symmetric positive definite, what is its SVD?

Answer: The SVD is exactly $U\Sigma V^{\mathrm{T}}=Q\Lambda Q^{\mathrm{T}}$. The matrix $U=V=Q$ is orthogonal. And the diagonal eigenvalue matrix $\Lambda$ becomes the singular value matrix $\Sigma$.

Question 5 If $S=Q\Lambda Q^{T}$ has a negative eigenvalue ($Sx=-\alpha x$), what is the singular value $\sigma$ and what are the vectors $v$ and $u$?

Answer: The singular value will be $\sigma=+\alpha$ (positive). One singular vector (either u or v) must be $-x$ (reverse the sign). Then $Sx=-\alpha x$ is the same as $Sv=\sigma u$. The two sign changes cancel.

<!-- page 300 -->

# The Full Size Form of the SVD

The full picture includes basis vectors for the nullspaces of $A$ and $A^{\mathrm{T}}$. Those vectors $\boldsymbol{v}_{r+1}$ to $\boldsymbol{v}_{n}$ and $\boldsymbol{u}_{r+1}$ to $\boldsymbol{u}_{m}$ complete the orthogonal matrices $V$ ($n$ by $n$) and $U$ ($m$ by $m$). Then the matrix $\Sigma$ is ($m$ by $n$) like $A$. But $\Sigma$ is all zero except for the $r$ singular values $\sigma_{1}\geq\sigma_{2}\geq\cdots\geq\sigma_{r}>0$ on its main diagonal. Those $\sigma$'s multiply the vectors $\boldsymbol{u}_{1}$ to $\boldsymbol{u}_{r}$.

$$
\boxed{\begin{aligned}&\textbf{Full size SVD}\\&\mathbf{A}\mathbf{V}=\mathbf{U}\mathbf{\Sigma}\\ (m\times n)\,(n\times n)=&\mathbf{A}\\ (m\times m)\,(m\times n)&\mathbf{V}^{\mathrm{T}}=\mathbf{V}^{-1}\,\ \mathbf{U}^{\mathrm{T}}=\mathbf{U}^{-1}\end{aligned}}\left[v_{1}\cdots v_{r}\,\ v_{r+1}\cdots v_{n}\right]=\left[u_{1}\cdots u_{r}\,\ u_{r+1}\cdots u_{m}\right]\begin{bmatrix}\sigma_{1}&0\\\ddots&\\\sigma_{r}&0\\0&0&0\end{bmatrix}
$$

When we multiply on the right by $V^{\mathrm{T}}=V^{-1}$, this equation $AV=U\Sigma$ turns into the most famous form $A=U\Sigma V^{\mathrm{T}}$ of the Singular Value Decomposition. The matrices $V$ and $U$ are square—with bases for row space + nullspace, column space + $\mathbf{N}(A^{\mathrm{T}})$.

# The Reduced Form of the SVD

That full form $AV=U\Sigma$ can have a lot of zeros in $\Sigma$ when the rank of $A$ is small and the nullspace of $A$ is large. Those zeros contribute nothing to matrix multiplication. The heart of the SVD is in the first $r$ $v$'s and $u$'s and $\sigma$'s. We can change $AV=U\Sigma$ to $AV_{r}=U_{r}\Sigma_{r}$ by removing the parts that are sure to produce zeros. This leaves the reduced SVD where $\Sigma_{r}$ is now square: $(m\times n)(n\times r)=(m\times r)(r\times r)$.

$$
\begin{array}{c}\text{Reduced SVD}\\AV_{r}=U_{r}\Sigma_{r}\\Av_{i}=\sigma_{i}u_{i}\end{array}\quad A\left[\begin{array}{c}v_{1}\ldots v_{r}\\\text{row space}\end{array}\right]=\left[\begin{array}{c}u_{1}\ldots u_{r}\\\text{column space}\end{array}\right]\left[\begin{array}{ccc}\sigma_{1}&&\\&\ddots&\\&&\sigma_{r}\end{array}\right]\quad(7)
$$

We still have $V_{r}^{\mathrm{T}}V_{r}=I_{r}$ and $U_{r}^{\mathrm{T}}U_{r}=I_{r}$ from those orthogonal unit vectors v's and u's. When $V_{r}$ and $U_{r}$ are not square, we can't have full inverses: $V_{r}V_{r}^{\mathrm{T}}\neq I$ and $U_{r}U_{r}^{\mathrm{T}}\neq I$. But $A=U_{r}\Sigma_{r}V_{r}^{\mathrm{T}}=u_{1}\sigma_{1}v_{1}^{\mathrm{T}}+\cdots+u_{r}\sigma_{r}v_{r}^{\mathrm{T}}$ is true. I prefer this reduced form, because the other multiplications in the full size form $A=U\Sigma V^{\mathrm{T}}$ give only zeros.

Example 1 Our 2 by 2 matrix had $r=m=n$. The reduced form was the full form.

Example 2 $A=[1\ 2\ 2]=[1][3][1\ 2\ 2]/3=U_{r}\Sigma_{r}V_{r}^{T}$ has $r=1$ and $\sigma_{1}=3$.

The rest of $U\Sigma V^{\mathrm{T}}$ contributes nothing to $A$, because of all the zeros in $\Sigma$. The key separation of $A$ into $\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\cdots+\sigma_{r}u_{r}v_{r}^{\mathrm{T}}$ stops at $\sigma_{1}u_{1}v_{1}^{\mathrm{T}}$ because the rank is 1.

<!-- page 301 -->

# Proof of the SVD

The goal is $A=U\Sigma V^{\text{T}}$. We want to identify the two sets of singular vectors, the $u$'s and the $v$'s. One way to find those vectors is to form the symmetric matrices $A^{\text{T}}A$ and $AA^{\text{T}}$:

$$
\mathbf{A}^{\text{T}}\mathbf{A}=(V\Sigma^{\text{T}}U^{\text{T}})(U\Sigma V^{\text{T}})=\mathbf{V}\mathbf{\Sigma}^{\text{T}}\mathbf{\Sigma}\mathbf{V}^{\text{T}}\quad(\text{because }U^{\text{T}}U=I)\tag{8}
$$

$$
\mathbf{A}\mathbf{A}^{\mathrm{T}}=(U\Sigma V^{\mathrm{T}})(V\Sigma^{\mathrm{T}}U^{\mathrm{T}})=\mathbf{U}\mathbf{\Sigma}\mathbf{\Sigma}^{\mathrm{T}}\mathbf{U}^{\mathrm{T}}\quad(\text{because }V^{\mathrm{T}}V=I)\tag{9}
$$

Both (8) and (9) produced symmetric matrices. Usually $A^{\mathrm{T}}A$ and $AA^{\mathrm{T}}$ are different. Both right hand sides have the special form $Q\Lambda Q^{\mathrm{T}}$. Eigenvectors of $A^{\mathrm{T}}A$ and $AA^{\mathrm{T}}$ are the singular vectors in $V$ and $U$. So we know from (8) and (9) how the three pieces of $A=U\Sigma V^{\mathrm{T}}$ connect to those symmetric matrices $A^{\mathrm{T}}A$ and $AA^{\mathrm{T}}$.

V contains orthonormal eigenvectors of $A^{T}A$
U contains orthonormal eigenvectors of $AA^{T}$
$\sigma_{1}^{2}$ to $\sigma_{r}^{2}$ are the nonzero eigenvalues of both $A^{T}A$ and $AA^{T}$

We are not quite finished, for this reason. The SVD requires that $Av_{k}=\sigma_{k}u_{k}$. It connects each right singular vector $v_{k}$ to a left singular vector $u_{k}$, for $k=1,\ldots,r$. When I choose the $v$'s, that choice will decide the signs of the $u$'s. If $Su=\lambda u$ then also $S(-u)=\lambda(-u)$ and I have to know the sign to choose. More than that, there is a whole plane of eigenvectors when $\lambda$ is a double eigenvalue. When I choose two $v$'s in that plane, then $Av=\sigma u$ will tell me both $u$'s.

The plan is to start with the $v$'s. Choose orthonormal eigenvectors $v_{1},\ldots,v_{r}$ of $A^{T}A$. Then choose $\sigma_{k}=\sqrt{\lambda_{k}}$. To determine the $u$'s we require that $Av=\sigma u$:

$v$'s then $u$'s $A^{T}Av_{k}=\sigma_{k}^{2}v_{k}$ and then $u_{k}=\frac{Av_{k}}{\sigma_{k}}$ for $k=1,\ldots,r$ (10)

This produces the SVD! Let me check that those vectors $\boldsymbol{u}_{1}$ to $\boldsymbol{u}_{r}$ are eigenvectors of $AA^{\mathrm{T}}$.

$$
\boldsymbol{A}\boldsymbol{A}^{\mathrm{T}}\boldsymbol{u}_{k}=AA^{\mathrm{T}}\left(\frac{A\boldsymbol{v}_{k}}{\sigma_{k}}\right)=A\left(\frac{A^{\mathrm{T}}A\boldsymbol{v}_{k}}{\sigma_{k}}\right)=A\frac{\sigma_{k}^{2}\boldsymbol{v}_{k}}{\sigma_{k}}=\boldsymbol{\sigma}_{k}^{2}\boldsymbol{u}_{k}\tag{11}
$$

The $v$'s were chosen to be orthonormal. I must check that the $u$'s are also orthonormal:

$$
\boldsymbol{u}_{j}^{\mathrm{T}}\boldsymbol{u}_{k}=\left(\frac{A\boldsymbol{v}_{j}}{\sigma_{j}}\right)^{\mathrm{T}}\left(\frac{A\boldsymbol{v}_{k}}{\sigma_{k}}\right)=\frac{\boldsymbol{v}_{j}^{\mathrm{T}}(A^{\mathrm{T}}A\boldsymbol{v}_{k})}{\sigma_{j}\sigma_{k}}=\frac{\sigma_{k}}{\sigma_{j}}\boldsymbol{v}_{j}^{\mathrm{T}}\boldsymbol{v}_{k}=\left\{\begin{array}{ll}1&\text{ if }\ j=k\\0&\text{ if }\ j\neq k\end{array}\right.\tag{12}
$$

Notice that $(AA^{\mathrm{T}})A=A(A^{\mathrm{T}}A)$ was the key to equation (11). The law $(AB)C=A(BC)$ is the key to a great many proofs in linear algebra. Moving those parentheses is a powerful idea. It is permitted by the associative law. It completes the proof.

<!-- page 302 -->

Example 1 (completing now) Find $U$ and $\Sigma$ and $V$ for our original $A=\begin{bmatrix}5&4\\0&3\end{bmatrix}$. With rank 2, this $A$ has two positive singular values $\sigma_{1}$ and $\sigma_{2}$. We will see that $\sigma_{1}$ is larger than $\lambda_{\max}=5$, and $\sigma_{2}$ is smaller than $\lambda_{\min}=3$. Begin with $A^{\mathrm{T}}A$ and $AA^{\mathrm{T}}$:

$$
A^{\text{T}}A=\begin{bmatrix}25&20\\20&25\end{bmatrix}
$$

$$
AA^{\mathrm{T}}=\left[\begin{array}{rr}41&12\\12&9\end{array}\right]
$$

Those have the same trace $\lambda_{1}+\lambda_{2}=50$ and the same eigenvalues $\lambda_{1}=\sigma_{1}^{2}=45$ and $\lambda_{2}=\sigma_{2}^{2}=5$. The square roots are $\sigma_{1}=\sqrt{45}=3\sqrt{5}$ and $\sigma_{2}=\sqrt{5}$. Then $\sigma_{1}$ times $\sigma_{2}$ equals 15, and this is the determinant of A. The next step is to find V.

The key to $V$ is to find the eigenvectors of $A^{\mathrm{T}}A$ (with eigenvalues 45 and 5):

$$
\left[\begin{array}{l l}{25}&{20}\\ {20}&{25}\end{array}\right]\left[\begin{array}{l}{\mathbf{1}}\\ {\mathbf{1}}\end{array}\right]=\mathbf{45}\left[\begin{array}{l}{\mathbf{1}}\\ {\mathbf{1}}\end{array}\right]
$$

$$
\left[\begin{array}{rr}25&20\\20&25\end{array}\right]\left[\begin{array}{r}-1\\1\end{array}\right]=5\left[\begin{array}{r}-1\\1\end{array}\right]
$$

Then $v_{1}$ and $v_{2}$ are those orthogonal eigenvectors rescaled to length 1. Divide by $\sqrt{2}$.

Right singular vectors $v_{1}=\frac{1}{\sqrt{2}}\begin{bmatrix}1\\1\end{bmatrix}$ and $v_{2}=\frac{1}{\sqrt{2}}\begin{bmatrix}-1\\1\end{bmatrix}$ (as predicted)

The left singular vectors are $\boldsymbol{u}_{1}=A\boldsymbol{v}_{1}/\sigma_{1}$ and $\boldsymbol{u}_{2}=A\boldsymbol{v}_{2}/\sigma_{2}$. Multiply $\boldsymbol{v}_{1}$, $\boldsymbol{v}_{2}$ by A:

$$
Av_{1}=\frac{3}{\sqrt{2}}\begin{bmatrix}3\\1\end{bmatrix}=\sqrt{45}\frac{\mathbf{1}}{\sqrt{\mathbf{10}}}\begin{bmatrix}3\\\mathbf{1}\end{bmatrix}=\sigma_{1}\mathbf{u}_{1}
$$

$$
Av_{2}=\frac{1}{\sqrt{2}}\begin{bmatrix}-1\\3\end{bmatrix}=\sqrt{5}\frac{\mathbf{1}}{\sqrt{\mathbf{10}}}\begin{bmatrix}-\mathbf{1}\\\mathbf{3}\end{bmatrix}=\sigma_{2}\mathbf{u}_{2}
$$

The division by $\sqrt{10}$ makes $\boldsymbol{u}_{1}$ and $\boldsymbol{u}_{2}$ unit vectors. Then $\sigma_{1}=\sqrt{45}$ and $\sigma_{2}=\sqrt{5}$ as expected. The Singular Value Decomposition of $A$ is $\boldsymbol{U}$ times $\boldsymbol{\Sigma}$ times $\boldsymbol{V}^{\mathrm{T}}$. (Not $\boldsymbol{V}$.)

$$
\boxed{U=\frac{1}{\sqrt{10}}\begin{bmatrix}3&-1\\1&3\end{bmatrix}\quad\Sigma=\begin{bmatrix}\sqrt{45}&\\&\sqrt{5}\end{bmatrix}\quad V^{T}=\frac{1}{\sqrt{2}}\begin{bmatrix}1&1\\-1&1\end{bmatrix}}\tag{13}
$$

Finally we have to choose the last $n-r$ vectors $v_{r+1}$ to $v_{n}$ and the last $m-r$ vectors $u_{r+1}$ to $u_{m}$. This is easy. These $v$'s and $u$'s are in the nullspaces of $A$ and $A^{\mathrm{T}}$. We can choose any orthonormal bases for those nullspaces. They will automatically be orthogonal to the first $v$'s in the row space of $A$ and the first $u$'s in the column space. This is because the whole spaces are orthogonal: $\mathbf{N}(A)\perp\mathbf{C}(A^{\mathrm{T}})$ and $\mathbf{N}(A^{\mathrm{T}})\perp\mathbf{C}(A)$. The proof of the SVD is complete by that Fundamental Theorem of Linear Algebra.

To say again: Good codes do not start with $A^{T}A$ and $AA^{T}$. Instead we first produce zeros in $A$ by rotations that leave only two diagonals (and don't affect the $\sigma$'s). The last page of this section describes a successful way to compute the SVD.

<!-- page 303 -->

Now we have $U$ and $V$ and $\Sigma$ in the full size SVD of equation (1): $m$ $\boldsymbol{u}$'s and $n$ $\boldsymbol{v}$'s. You may have noticed that the eigenvalues of $A^{\mathrm{T}}A$ are in $\Sigma^{\mathrm{T}}\Sigma$, and the same numbers $\sigma_{1}^{2}$ to $\sigma_{r}^{2}$ are also eigenvalues of $AA^{\mathrm{T}}$ in $\Sigma\Sigma^{\mathrm{T}}$. An amazing fact: $BA$ always has the same nonzero eigenvalues as $AB$. $BA$ is $n$ by $n$ and $AB$ is $m$ by $m$.

# $AB$ and $BA$: Equal Nonzero Eigenvalues

If $A$ is $m$ by $n$ and $B$ is $n$ by $m$, $AB$ and $BA$ have the same nonzero eigenvalues.

Start with $AB\boldsymbol{x}=\lambda\boldsymbol{x}$ and $\lambda\neq0$. Multiply both sides by $B$, to get $BAB\boldsymbol{x}=\lambda B\boldsymbol{x}$. This says that $B\boldsymbol{x}$ is an eigenvector of $BA$ with the same eigenvalue $\lambda$—exactly what we wanted. We needed $\lambda\neq0$ to be sure that $B\boldsymbol{x}$ is truly a nonzero eigenvector of $BA$.

Notice that if $B$ is square and invertible, then $B^{-1}(BA)B=AB$. This says that $BA$ is similar to $AB$: same eigenvalues. But our first proof allows $A$ and $B$ to be $m$ by $n$ and $n$ by $m$. This covers the important example of the SVD when $B=A^{T}$. In that case $A^{T}A$ and $AA^{T}$ both lead to the $r$ nonzero singular values of $A$.
1. 等式化知识
2. 如果 $P$ 是 $Q^{T}R$，则 $R$ 和 $Q$ 有正则条件
3. 如果 $P$ 是 $A^{T}R$，则 $R$ 和 $Q$ 有正则条件
4. 如果 $P$ 是 $A^{T}R^{T}$，则 $R$ 和 $Q$ 有正则条件

If $m$ is larger than $n$, then $AB$ has $m-n$ extra zero eigenvalues compared to $BA$.

# Singular Vectors for 2 by 2 Matrices

Here is a picture proof of the 2 by 2 SVD. We look for perpendicular vectors $v$ and $w$ so that $Av$ and $Aw$ are also perpendicular. In our first guess $V=(1,0)$ and $W=(0,1)$ the angle $\theta$ from $AV$ to $AW$ is too small (below $90^{\circ}$ in the first figure). Then the angle $180-\theta$ between $AW$ and $-AV$ is too large (above $90^{\circ}$ in the second figure). Therefore there must be a $v$ between $V$ and $W$ that is just right. The angle from $Av$ to $Aw$ is exactly $90^{\circ}$ and the SVD is proved: Orthogonal inputs $v\perp w$, orthogonal outputs $Av\perp Aw$.

![](../images/299c5eefc7e000dcf6dd05e8.png)

*Figure 7.2: Angle $\theta$ from $AV$ to $AW$ is below $90^{\circ}$. Angle $180-\theta$ from $AW$ to $-AV$ is above $90^{\circ}$. Somewhere in between, as $v$ moves from $V$ toward $W$, the angle from $Av$ to $Aw$ is exactly $90^{\circ}$. The pictures don't show vector lengths.*

The next page will establish a new way to look at $v_{1}$. The previous pages chose the $v$'s as eigenvectors of $A^{T}A$. Certainly that remains true. But there is a valuable way to understand these singular vectors one at a time instead of all at once.

<!-- page 304 -->

# The First Singular Vector $v_{1}$

Maximize the ratio $\frac{||Ax||}{||x||}$. The maximum is $\sigma_{1}$ at the vector $x=v_{1}$. (14)

The ellipse in Figure 7.1 showed why the maximizing $x$ is $v_{1}$. When you follow $v_{1}$ across the page, it ends at $Av_{1}=\sigma_{1}u_{1}$. The longer axis of the ellipse has length $\|Av_{1}\|=\sigma_{1}$.

But we aim for an independent approach to the SVD! We are not assuming that we already know $U$ or $\Sigma$ or $V$. How do we recognize that the ratio $\|Ax\|/\|x\|$ is a maximum when $x=v_{1}$? One easy way is to square our function and work with $S=A^{T}A$:

Problem: Find the maximum value $\lambda$ of $\frac{||Ax||^{2}}{||x||^{2}}=\frac{x^{\mathrm{T}}A^{\mathrm{T}}Ax}{x^{\mathrm{T}}x}=\frac{x^{\mathrm{T}}Sx}{x^{\mathrm{T}}x}$. (15)

To maximize this “Rayleigh quotient”, write any $x$ as $c_{1}x+\cdots+c_{n}x_{n}$ with $Sx_{i}=\lambda_{i}x_{i}$:

$$
\frac{\boldsymbol{x}^{\mathrm{T}}S\boldsymbol{x}}{\boldsymbol{x}^{\mathrm{T}}\boldsymbol{x}}=\frac{c_{1}^{2}\lambda_{1}+\cdots+c_{n}^{2}\lambda_{n}}{c_{1}^{2}+\cdots+c_{n}^{2}}\leq\lambda_{1}=\text{ largest eigenvalue of }S.\tag{16}
$$

Then the best $x$ to maximize the ratio in (15) is an eigenvector of $S$!

$Sx=\lambda x$ and the maximum of $\frac{x^{\mathrm{T}}Sx}{x^{\mathrm{T}}x}=\frac{||Ax||^{2}}{||x||^{2}}$ is $\lambda_{1}(S)=\sigma_{1}^{2}(A)$.

For the full SVD, we need all the singular vectors and singular values. To find $\boldsymbol{v}_{2}$ and $\sigma_{2}$, we adjust the maximum problem so it looks only at vectors $\boldsymbol{x}$ orthogonal to $\boldsymbol{v}_{1}$.

Maximize $\frac{||Ax||}{||x||}$ under the condition $v_{1}^{\mathrm{T}}x=0$. The maximum is $\sigma_{2}$ at $x=v_{2}$.

```
Maximize $\frac{||Ax||}{||x||}$ under the condition $v_{1}^{\text{T}}x=0$. The maximum is $\sigma_{2}$ at $x=v_{2}$.
```

“Lagrange multipliers” were invented to deal with constraints on $\boldsymbol{x}$ like $\boldsymbol{v}_{1}^{\mathrm{T}}\boldsymbol{x}=0$. And Problem 9 gives a simple direct way to work with this condition $\boldsymbol{v}_{1}^{\mathrm{T}}\boldsymbol{x}=0$.

Every singular vector $\boldsymbol{v}_{k+1}$ gives the maximum ratio $\|A\boldsymbol{x}\|/\|\boldsymbol{x}\|$ over all vectors $\boldsymbol{x}$ that are perpendicular to the first $\boldsymbol{v}_{1},\ldots,\boldsymbol{v}_{k}$. We are finding the axes of an ellipsoid and the eigenvectors of symmetric matrices $A^{\mathrm{T}}A$ or $AA^{\mathrm{T}}$: all at once or separately.

Question: Why are all eigenvalues of a square matrix $A$ less than or equal to $\sigma_{1}$?

Answer: Multiplying by orthogonal matrices $U$ and $V^{\mathrm{T}}$ does not change vector lengths:

$$
||A\boldsymbol{x}||=||U\Sigma V^{\mathrm{T}}\boldsymbol{x}||=||\Sigma V^{\mathrm{T}}\boldsymbol{x}||\leq\sigma_{1}||V^{\mathrm{T}}\boldsymbol{x}||=\sigma_{1}||\boldsymbol{x}||\quad\text{for all }\boldsymbol{x}.\tag{17}
$$

An eigenvector has $||A\boldsymbol{x}||=|\lambda|||\boldsymbol{x}||$. Then (17) gives $|\lambda|||\boldsymbol{x}||\leq\sigma_{1}||\boldsymbol{x}||$ and $|\lambda|\leq\sigma_{1}$.

<!-- page 305 -->

Question: If $A=xy^{\mathrm{T}}$ has rank 1, what are $u_{1}$ and $v_{1}$ and $\sigma_{1}$? Check that $|\lambda_{1}|\leq\sigma_{1}$. Answer: The singular vectors $u_{1}=x/||x||$ and $v_{1}=y/||y||$ have length 1. Then $\sigma_{1}=||x||||y||$ is the only nonzero number in the singular value matrix $\Sigma$. Here is the SVD:

$$
\textbf{Rank 1 matrix}\quad A=xy^{\mathrm{T}}=\frac{x}{||x||}\left(||x||||y||\right)\frac{y^{\mathrm{T}}}{||y||}=u_{1}\sigma_{1}v_{1}^{\mathrm{T}}.\tag{18}
$$

Observation The only nonzero eigenvalue of $A=\boldsymbol{x}\boldsymbol{y}^{\mathrm{T}}$ is $\lambda_{1}=\boldsymbol{y}^{\mathrm{T}}\boldsymbol{x}$. The eigenvector is $\boldsymbol{x}$ because $A\boldsymbol{x}=(\boldsymbol{x}\boldsymbol{y}^{\mathrm{T}})\boldsymbol{x}=\boldsymbol{x}(\boldsymbol{y}^{\mathrm{T}}\boldsymbol{x})=\lambda_{1}\boldsymbol{x}$. Then the inequality $|\lambda_{1}|\leq\sigma_{1}$ becomes exactly the Schwarz inequality $|\boldsymbol{y}^{\mathrm{T}}\boldsymbol{x}|\leq||\boldsymbol{x}||||\boldsymbol{y}||$.

# Computing Eigenvalues and Singular Values

What is the main difference between the symmetric eigenvalue problem $Sx=\lambda x$ and $Av=\sigma u$? How much can we simplify $S$ and $A$ before computing $\lambda$'s and $\sigma$'s?

Eigenvalues are the same for $S$ and $Q^{-1}SQ=Q^{\mathrm{T}}SQ$ when $Q$ is orthogonal.

So we have limited freedom to create zeros in $Q^{-1}SQ$ (which stays symmetric). If we try for too many zeros in $Q^{-1}S$, the final $Q$ will destroy them. The good $Q^{-1}SQ$ will be tridiagonal: we can reduce $S$ to three nonzero diagonals. Singular values are the same for $A$ and $Q_{1}^{-1}AQ_{2}$ even if $Q_{1}$ is different from $Q_{2}$.

We have more freedom to create zeros in $Q_{1}^{-1}AQ_{2}$. With the right $Q$'s, this will be bidiagonal (two nonzero diagonals). We can quickly find $Q$ and $Q_{1}$ and $Q_{2}$ so that

$$
Q^{-1}SQ=\begin{bmatrix}a_{1}&b_{1}&&\\b_{1}&a_{2}&b_{2}&\\&b_{2}&.&.\\&&.&a_{n}\end{bmatrix}\leftarrow\text{for }\lambda\text{'s}Q_{1}^{-1}AQ_{2}=\begin{bmatrix}c_{1}&d_{1}&&\\0&c_{2}&d_{2}&\\&0&.&.\\&&0&c_{n}\end{bmatrix}(19)
$$

The reader will know that the singular values of $A$ are the square roots of the eigenvalues of $S=A^{T}A$. And the singular values of $Q_{1}^{-1}AQ_{2}$ are the same as the singular values of $A$. Multiply (bidiagonal)$^{T}$(bidiagonal) to see tridiagonal.

This offers an option that we should not take. Don’t multiply $A^{T}A$ and find its eigenvalues. This is unnecessary work and the condition of the problem will be unnecessarily squared. The Golub-Kahan algorithm for the SVD works directly on $A$, in two steps:

1. Find $Q_{1}$ and $Q_{2}$ so that $A^{*}=Q_{1}^{-1}AQ_{2}$ is bidiagonal as in (19): same $\sigma$'s

2. Adjust the shifted QR algorithm (Section 6.5, page 284) to preserve singular values of $A^{*}$

2. Adjust the shifted QR algorithm (Section 6.5, page 284) to preserve singular values of $A^{*}$
Step 1 requires $O(mn^{2})$ multiplications to put an m by n matrix A into bidiagonal form. Then later steps will work only with bidiagonal matrices. Normally it then takes $O(n^{2})$ multiplications to find singular values (correct to nearly machine precision). The full algorithm is described on pages 489–492 in the 4th edition of Golub-Van Loan : the bible.
When A is truly large, we turn to random sampling. With very high probability, randomized linear algebra gives accurate results. Most gamblers would say that a good outcome from careful random sampling is certain.

<!-- page 306 -->

# Problem Set 7.1

1 Find $A^{T}A$ and $AA^{T}$ and the singular vectors $v_{1},v_{2},u_{1},u_{2}$ for A :

$A=\begin{bmatrix}0&1&0\\0&0&8\\0&0&0\end{bmatrix}$ has rank $r=2$. The eigenvalues are 0, 0, 0.

Check the equations $A\boldsymbol{v}_{1}=\sigma_{1}\boldsymbol{u}_{1}$ and $A\boldsymbol{v}_{2}=\sigma_{2}\boldsymbol{u}_{2}$ and $A=\sigma_{1}\boldsymbol{u}_{1}\boldsymbol{v}_{1}^{\mathrm{T}}+\sigma_{2}\boldsymbol{u}_{2}\boldsymbol{v}_{2}^{\mathrm{T}}$. If you remove row 3 of $A$ (all zeros), show that $\sigma_{1}$ and $\sigma_{2}$ don't change.

2 Find the singular values and also the eigenvalues of $B$:

$$
B=\begin{bmatrix}0&1&0\\0&0&8\\\frac{1}{1000}&0&0\end{bmatrix}\quad\text{has rank }r=3\text{ and determinant }\frac{8}{1000}.
$$

Compared to $A$ above, eigenvalues have changed much more than singular values.

3 The SVD connects $v$'s in the row space to $u$'s in the column space. Transpose $A=U\Sigma V^{\mathrm{T}}$ to see that $A^{\mathrm{T}}=V\Sigma^{\mathrm{T}}U^{\mathrm{T}}$ goes the opposite way, from $u$'s to $v$'s:

$$
A^{\text{T}}u_{k}=\sigma_{k}v_{k}\text{ for }k=1,\ldots,r\quad A^{\text{T}}u_{k}=0\text{ for }k=r+1,\ldots,m
$$

What are the left singular vectors $\boldsymbol{u}$ and right singular vectors $\boldsymbol{v}$ for the transpose [5 0 ; 4 3] of our example matrix?

4 When $A\boldsymbol{v}_{k}=\sigma_{k}\boldsymbol{u}_{k}$ and $A^{\mathrm{T}}\boldsymbol{u}_{k}=\sigma_{k}\boldsymbol{v}_{k}$, show that $S$ has eigenvalues $\sigma_{k}$ and $-\sigma_{k}$:

$$
S=\begin{bmatrix}0&A\\A^{\mathrm{T}}&0\end{bmatrix}\quad\text{has eigenvectors }\quad\begin{bmatrix}\boldsymbol{u}_{k}\\\boldsymbol{v}_{k}\end{bmatrix}\quad\text{and }\quad\begin{bmatrix}-\boldsymbol{u}_{k}\\\boldsymbol{v}_{k}\end{bmatrix}\quad\text{and trace}=0.
$$

The eigenvectors of this symmetric matrix $S$ tell us the singular vectors of $A$.

5 Find the eigenvalues and the singular values of this 2 by 2 matrix A.

$$
A=\begin{bmatrix}2&1\\4&2\end{bmatrix}\quad\text{with}\quad A^{\text{T}}A=\begin{bmatrix}20&10\\10&5\end{bmatrix}\quad\text{and}\quad AA^{\text{T}}=\begin{bmatrix}5&10\\10&20\end{bmatrix}.
$$

The eigenvectors $(1,2)$ and $(1,-2)$ of $A$ are not orthogonal. How do you know the eigenvectors $v_{1},v_{2}$ of $A^{T}A$ will be orthogonal? Notice that $A^{T}A$ and $AA^{T}$ have the same eigenvalues $\lambda_{1}=25$ and $\lambda_{2}=0$.

6 Find the SVD factors $U$ and $\Sigma$ and $V^{T}$ for $A_{1}=\begin{bmatrix}1&0\\1&1\end{bmatrix}$ and $A_{2}=\begin{bmatrix}1&0&1&0\\1&1&1&1\end{bmatrix}$.

7 The MATLAB commands $A=\text{rand}(20,40)$ and $B=\text{randn}(20,40)$ produce 20 by 40 random matrices. The entries of $A$ are between 0 and 1 with uniform probability. The entries of $B$ have a normal “bell-shaped” probability distribution. Using an svd command, find and graph their singular values $\sigma_{1}$ to $\sigma_{20}$. Why do they have $20\sigma$'s?

<!-- page 307 -->

8 Why doesn't the SVD for $A+I$ use $\Sigma+I$? If $A=\sum\sigma_{i}u_{i}v_{i}^{T}$ why is $A^{+}=\sum v_{i}u_{i}^{T}/\sigma_{i}$?

9 If $A=Q$ is an orthogonal matrix, why does every singular value of $Q$ equal 1?

10 A symmetric matrix $S=A^{T}A$ has eigenvalues $\lambda_{1}\geq0$ to $\lambda_{n}\geq0$. Its eigenvectors $v_{1}$ to $v_{n}$ are orthonormal. Then any vector has the form $x=c_{1}v_{1}+\cdots+c_{n}v_{n}$.

$$
R(\boldsymbol{x})=\frac{\boldsymbol{x}^{\text{T}}S\boldsymbol{x}}{\boldsymbol{x}^{\text{T}}\boldsymbol{x}}=\frac{\lambda_{1}c_{1}^{2}+\cdots+\lambda_{n}c_{n}^{2}}{c_{1}^{2}+\cdots+c_{n}^{2}}.
$$

Which vector $x$ gives the maximum of $R$? What are the numbers $c_{1}$ to $c_{n}$ for that maximizing vector $x$? Which $x$ gives the minimum of $R$?

11 To find $\sigma_{2}$ and $\boldsymbol{v}_{2}$ from maximizing that ratio $R(\boldsymbol{x})$, we must rule out the first singular vector $\boldsymbol{v}_{1}$ by requiring $\boldsymbol{x}^{\mathrm{T}}\boldsymbol{v}_{1}=0$. What does this mean for $c_{1}$? Which $c$'s give the new maximum $\sigma_{2}$ of $R(\boldsymbol{x})$ at the second eigenvector $\boldsymbol{x}=\boldsymbol{v}_{2}$?

12 Find $A^{T}A$ and the singular vectors in $Av_{1}=\sigma_{1}u_{1}$ and $Av_{2}=\sigma_{2}u_{2}$:

$$
A=\begin{bmatrix}2&2\\-1&1\end{bmatrix}\text{ and }A=\begin{bmatrix}3&3\\4&4\end{bmatrix}.
$$

13 For this rectangular matrix find $v_{1},v_{2},v_{3}$ and $u_{1},u_{2}$ and $\sigma_{1},\sigma_{2}$. Then write the SVD for $A$ as $U\Sigma V^{\mathrm{T}}=(2\times2)(2\times3)(3\times3)$.

$$
A=\left[\begin{array}{ccc}1&1&0\\0&1&1\end{array}\right]
$$

14 If $(A^{\mathrm{T}}A)v=\sigma^{2}v$, multiply by A. Move the parentheses to get $(AA^{\mathrm{T}})Av=\sigma^{2}(Av)$.
If v is an eigenvector of $A^{T}A$, then _____ is an eigenvector of $AA^{T}$.

15 Find the eigenvalues and unit eigenvectors $v_{1},v_{2}$ of $A^{T}A$. Then find $u_{1}=Av_{1}/\sigma_{1}$:

$$
A=\begin{bmatrix}1&2\\3&6\end{bmatrix}\text{ and }A^{\text{T}}A=\begin{bmatrix}10&20\\20&40\end{bmatrix}\text{ and }AA^{\text{T}}=\begin{bmatrix}5&15\\15&45\end{bmatrix}.
$$

Verify that $u_{1}$ is a unit eigenvector of $AA^{\text{T}}$. Complete the matrices $U$, $\Sigma$, $V$.

$$
\mathbf{SVD}\quad\left[\begin{array}{cc}1&2\\3&6\end{array}\right]=\left[\begin{array}{cc}u_{1}&u_{2}\end{array}\right]\left[\begin{array}{cc}\sigma_{1}&\\&0\end{array}\right]\left[\begin{array}{cc}v_{1}&v_{2}\end{array}\right]^{\mathbf{T}}.
$$

16 (a) Why is the trace of $A^{\mathrm{T}}A$ equal to the sum of all $a_{ij}^{2}$?

(b) For every rank-one matrix, why is $\sigma_{1}^{2}=\text{sum of all }a_{ij}^{2}$?

17 If $A=U\Sigma V^{T}$ is a square invertible matrix then $A^{-1}=$ _____ _____ _____. The largest singular value of $A^{-1}$ is therefore $1/\sigma_{\min}(A)$. The largest eigenvalue has size $1/|\lambda(A)|_{\min}$. Then equation (17) says that $\sigma_{\min}(A)\leq|\lambda(A)|_{\min}$.

18 Suppose $A=U\Sigma V^{T}$ is 2 by 2 with $\sigma_{1}>\sigma_{2}>0$. Change A by as small a matrix as possible to produce a singular matrix $A_{0}$. Hint: U and V do not change.

<!-- page 308 -->

# 7.2 Image Processing by Linear Algebra

1 An image is a large matrix of grayscale values, one for each pixel and color.

2 When nearby pixels are correlated (not random) the image can be compressed.

3 Flags often give simple images. Photographs can be compressed by the SVD.

Image processing and compression are major consumers of linear algebra. Recognizing images often uses convolutional neural nets in deep learning. These topics in Chapters 7-8 represent part of the enormous intersection of computational engineering and mathematics.

This section will begin with stylized images like flags: often with low complexity. Then we move to photographs with many more pixels. In all cases we want efficient ways to process and transmit signals. The image is effectively a large matrix (!) that can represent light/dark and red/green/blue for every small pixel.

The SVD offers one approach to matrix approximation: Replace $A$ by $A_{k}$. The sum $A$ of $r$ rank one matrices $\sigma_{j}\boldsymbol{u}_{j}\boldsymbol{v}_{j}^{\mathrm{T}}$ can be reduced to the sum $A_{k}$ of the first $k$ terms. This section (plus online help) will consider the effect on an image such as a flag or a photograph. Section 7.3 will explore more examples in which we need to approximate and understand a matrix of data.

Start with flags. More than 30 countries chose flags with three stripes. Those flags have a particularly simple form: easy to compress. I found a book called “Flags of the World” and the pictures range from one solid color (Libya’s flag was entirely green during the Gaddafi years) to very complicated images. How would those pictures be compressed with minimum loss?

The linear algebra answer is : Use the SVD. Notice that 3 stripes still produce rank 1. France has blue-white-red vertical stripes and $b$ $w$ $r$ in its columns. By coincidence the German flag is nearly its transpose with the colors Black-Red-Yellow :

$$
\begin{bmatrix}b\,b\,w\,w\,r\,r\\b\,b\,w\,w\,r\,r\\b\,b\,w\,w\,r\,r\\b\,b\,w\,w\,r\,r\\b\,b\,w\,w\,r\,r\\b\,b\,w\,w\,r\,r\end{bmatrix}=\begin{bmatrix}1\\1\\1\\1\\1\\1\end{bmatrix}\begin{bmatrix}b\,b\,w\,w\,r\,r\\1\\\begin{array}{c}France\\\end{array}\\1\end{bmatrix}\quad\begin{bmatrix}B\,B\,B\,B\,B\,B\\B\,B\,B\,B\,B\,B\\R\,R\,R\,R\,R\,R\\R\,R\,R\,R\,R\,R\\Y\,Y\,Y\,Y\,Y\,Y\\Y\,Y\,Y\,Y\,Y\,Y\end{array}\end{bmatrix}=\begin{bmatrix}B\\B\\R\\Y\\Y\end{bmatrix}\begin{bmatrix}1\ 1\ 1\ 1\ 1\\1\ 1\ 1\ 1\ 1\\1\ 1\ 1\ 1\ 1\\1\ 1\ 1\ 1\ 1\\1\ 1\ 1\ 1\ 1\\1\ 1\ 1\ 1\ 1\ 1\end{bmatrix}\\\text{Germany}
$$

Each matrix reduces to two vectors. To transmit those images we can replace $N^{2}$ pixels by $2N$ pixels. Similarly, Italy is green-white-red and Ireland is green-white-orange. But many many countries make the problem infinitely more difficult by adding a small badge on top of those stripes. Japan has a red sun on a white background and the Maldives have an elegant white moon on a green rectangle on a white rectangle. Those curved images have infinite rank—compression is still possible and necessary, but not to rank one.

<!-- page 309 -->

A few flags stay with finite rank but they add a cross to increase the rank. Here are two flags (Greece and Tonga) with rank 3 and rank 4.

![](../images/9a9923ac48cbb1d2e2a67b2b.png)

![](../images/43bf36ab7c969decb9d4c194.png)

I see four different rows in the Greek flag, but only three columns. Mistakenly, I thought the rank was 4. But now I think that row 2 + row 3 = row 1 and the rank of Greece is 3.

On the other hand, Tonga’s flag does seem to have rank 4. The left half has four rows: all white-short red-longer red-all red. We can’t produce any row from a linear combination of the other rows. The island kingdom of Tonga has the champion flag of finite rank!

# Singular Values with Diagonals

Three countries have flags with only two diagonal lines: Bahamas, Czech Republic, and Kuwait. Many countries have added in stars and multiple diagonals. From my book I can’t be sure whether Canada also has small curves. It is interesting to find the SVD of this matrix with lower triangular 1’s—including the main diagonal—and upper triangular 0’s.

$$
\mathbf{Flag\ with\ a\ triangle}\qquad A=\left[\begin{array}{c c c c}{\mathbf{1}}&{0}&{0}&{0}\\ {\mathbf{1}}&{\mathbf{1}}&{0}&{0}\\ {\mathbf{1}}&{\mathbf{1}}&{\mathbf{1}}&{0}\\ {\mathbf{1}}&{\mathbf{1}}&{\mathbf{1}}&{\mathbf{1}}\end{array}\right]\quad\mathrm{has}\quad A^{-1}=\left[\begin{array}{c c c c}{\mathbf{1}}&{0}&{0}&{0}\\ {-\mathbf{1}}&{\mathbf{1}}&{0}&{0}\\ {0}&{-\mathbf{1}}&{\mathbf{1}}&{0}\\ {0}&{0}&{-\mathbf{1}}&{\mathbf{1}}\end{array}\right].
$$

A has full rank $r=N$. All eigenvalues are 1, on the main diagonal. Then A has N singular values (all positive, but not equal to 1). The SVD will produce n pieces $\sigma_{i}u_{i}v_{i}^{T}$ of rank one. Perfect reproduction needs all n pieces.

In compression the small $\sigma$'s can be discarded with no serious loss in image quality. We want to understand the singular values for $n=4$ and also to plot all $\sigma$'s for large $n$. The graph on the next page will decide if $A$ is greatly compressed by the SVD (no).

Working by hand, we begin with $AA^{T}$ (a computer would proceed differently):

$$
AA^{\mathrm{T}}=\begin{bmatrix}1&1&1&1\\1&2&2&2\\1&2&3&3\\1&2&3&4\end{bmatrix}\quad\mathrm{and}\quad(AA^{\mathrm{T}})^{-1}=(A^{-1})^{\mathrm{T}}A^{-1}=\begin{bmatrix}2&-1&0&0\\-1&2&-1&0\\0&-1&2&-1\\0&0&-1&1\end{bmatrix}.(1)
$$

That $-1,2,-1$ inverse matrix is included because all its eigenvalues have the form $2-2\cos\theta$. We know those eigenvalues ! So we know the singular values of $A$.

<!-- page 310 -->

7.2. Image Processing by Linear Algebra

$$
\lambda(AA^{\mathrm{T}})=\frac{1}{2-2\cos\theta}=\frac{1}{4\sin^{2}(\theta/2)}\quad\text{gives}\quad\sigma(A)=\sqrt{\lambda}=\frac{1}{2\sin(\theta/2)}.\tag{2}
$$

The $n$ different angles $\theta$ are equally spaced, which makes this example so exceptional:

$$
\theta=\frac{\pi}{2n+1},\frac{3\pi}{2n+1},\ldots,\frac{(2n-1)\pi}{2n+1}\quad\left(n=4\text{ includes }\theta=\frac{3\pi}{9}\text{ with }2\sin\frac{\theta}{2}=1\right).
$$

The important point is to graph the $n$ singular values of $A$. Those numbers drop off (unlike the eigenvalues of $A$, which are all 1). But the dropoff is not steep. So the SVD gives only moderate compression of this triangular flag. Great compression for Hilbert.

![](../images/530d9820527cc41e056378cd.png)

*Figure 7.3: Singular values of the 40 by 40 triangle of 1's (it is not compressible). The evil Hilbert matrix $H(i,j)=(i+j-1)^{-1}$ has low effective rank: we must compress it.*

The striking point about the graph is that the singular values for the triangular matrix never go below $\frac{1}{2}$. Working with Alex Townsend, we have seen this phenomenon for 0-1 matrices with the 1's in other shapes (such as circular). This has not yet been explained.

# Image Compression by the SVD

Compressing photographs and images is an exceptional way to see the SVD in action. The action comes by varying the number of rank one pieces $\sigma uv^{\mathrm{T}}$ in the display. By keeping more terms the image improves.

We hoped to find a website that would show this improvement. By good fortune, Tim Baumann has achieved exactly what we hoped for. He has given all of us permission to use his work : https://timbaumann.info/svd-image-compression-demo/

The next page shows an earlier version of his website.

<!-- page 311 -->

![](../images/21bfcacd2f75955149e7c6b3.png)

Uncompressed image. Slider at 300.

IMAGE SIZE 600 × 600
#PIXELS = 360000

UNCOMPRESSED SIZE proportional to number of pixels

# COMPRESSED SIZE

approximately proportional to $600\times300+300+300\times600=360300$

COMPRESSION RATIO 360000/360300 = 1.00

Show singular values

![](../images/93013306abc5a13729ce07c0.png)

Compressed image. Slider at 20.

IMAGE SIZE 600 × 600
#PIXELS = 360000

UNCOMPRESSED SIZE proportional to number of pixels

approximately proportional to $600\times20+20+20\times600=24020$

COMPRESSION RATIO 360000/24020 = 14.99

Show singular values

![](../images/f97fcdb79f69c61ca307a10e.png)

<table><tr><td colspan="11">Ⅱ</td></tr><tr><td></td><td>10</td><td>20</td><td>100</td><td>200</td><td>300</td><td>400</td><td>500</td><td>600</td><td></td><td></td></tr></table>

*Change the number of singular values using the slider. Click on one of these images to compress it :*

![](../images/b4a5568d27afe008155812d7.png)

*You can compress your own images by using the file picker or by dropping them on this page.*

<!-- page 312 -->

This is one of the five images directly available. The position of the slider determines the compression ratio. The best ratio depends on the complexity of the image—the girl and the Mondrian painting are less complex and allow higher compression than the city or the tree or the cats. When the computation of compressed size adds $600\times80+80+80\times600$, we have 80 terms $\sigma uv^{\mathrm{T}}$ with vectors $u$ and $v$ of dimension 600. The slider is set at 80.

You can compress your own images by using the “file picker” button below the six sample images provided on the site, or by dropping them directly onto the page.

One beautiful feature of Tim Baumann's site is that it operates in the browser, with instant results. This book's website math.mit.edu/linearalgebra can include ideas from readers. Please see that edited site for questions and comments and suggestions.

# Problem Set 7.2

1 We usually think that the identity matrix $I$ is as simple as possible. But why is $I$ difficult to compress? Create the matrix for a rank 2 flag with a horizontal-vertical cross. This is highly compressible.

2 These flags have rank 2. Write $A$ and $B$ in any way as $u_{1}v_{1}^{\mathrm{T}}+u_{2}v_{2}^{\mathrm{T}}$.

$$
A_{\text{Sweden}}=A_{\text{Finland}}=\left[\begin{array}{l l l l}1&2&1&1\\2&2&2&2\\1&2&1&1\end{array}\right]\qquad B_{\text{Benin}}=\left[\begin{array}{l l l l}1&2&2\\1&3&3\end{array}\right]
$$

3 Now find the trace and determinant of $BB^{\mathrm{T}}$ and also $B^{\mathrm{T}}B$ in Problem 2. The singular values of $B$ are close to $\sigma_{1}^{2}=28-\frac{1}{14}$ and $\sigma_{2}^{2}=\frac{1}{14}$. Is $B$ compressible or not?

4 Use $[U,S,V]=\operatorname{svd}(A)$ to find two orthogonal pieces $\sigma\boldsymbol{u}\boldsymbol{v}^{\mathrm{T}}$ of $\boldsymbol{A}_{\text{Sweden}}$.

5 A matrix for the Japanese flag has a circle of ones surrounded by all zeros. Suppose the center line of the circle (the diameter) has $2N$ ones. Then the circle will contain about $\pi N^{2}$ ones. We think of the flag as a 1-0 matrix. Its rank will be approximately $CN$, proportional to $N$. What is that number $C$?

Hint: Remove a big square submatrix of ones, with corners at $\pm45^{\circ}$ and $\pm135^{\circ}$. The rows above the square and the columns to the right of the square are independent. Draw a picture and estimate the number $cN$ of those rows. Then $C=2c$.

6 Here is one way to start with a function $F(x,y)$ and construct a matrix $A$. Set $A_{ij}=F(i/N,j/N)$. (The indices $i$ and $j$ go from 0 to $N$ or from $-N$ to $N$.) The rank of $A$ as $N$ increases should reflect the simplicity or complexity of $F$. Find the ranks of the matrices for the functions $F_{1}=xy$ and $F_{2}=x+y$ and $F_{3}=x^{2}+y^{2}$. Then find three singular values and singular vectors for $F_{3}$.

7 In Problem 6, what conditions on $F(x,y)$ will produce a symmetric matrix $S$? An antisymmetric matrix $A$? A singular matrix $M$? A matrix of rank 2?

<!-- page 313 -->

# 7.3 Principal Component Analysis (PCA by the SVD)

The “principal components” of $A$ are its singular vectors, the orthogonal columns $u_{j}$ and $v_{j}$ of the matrices $U$ and $V$. This section aims to apply the Singular Value Decomposition $A=U\Sigma V^{T}$. Principal Component Analysis (PCA) uses the largest $\sigma$'s connected to the first $u$'s and $v$'s to understand the information in a matrix of data.

We are given a matrix $A$, and we extract its most important part $A_{k}$ (largest $\sigma$'s):

$$
A_{k}=\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\cdots+\sigma_{k}u_{k}v_{k}^{\mathrm{T}}\quad\text{with rank }(A_{k})=k.
$$

$A_{k}$ solves a matrix optimization problem—and we start there. The closest rank $k$ matrix to $A$ is $A_{k}$. In statistics we are identifying the rank one pieces of $A$ with largest variance. This puts the SVD at the center of data science.

In that world, PCA is “unsupervised” learning. Our only instructor is linear algebra—the SVD tells us to choose $A_{k}$. When the learning is supervised, we have a big set of training data. Deep Learning constructs a (nonlinear!) function $F$ to correctly classify most of that data. Then we apply this $F$ to new data, as you will see in Chapter 10.

Principal Component Analysis is based on matrix approximation by $A_{k}$. The proof that $A_{k}$ is the best choice was begun by Schmidt (1907). He wrote about operators in function space; his ideas extend directly to matrices. Eckart and Young gave a new proof (using the Frobenius norm to measure $A-A_{k}$). Then Mirsky allowed any norm $\|A\|$ that depends only on the singular values—as in the definitions (2), (3), and (4) below.

Here is that key property of the special rank $k$ matrix $A_{k}=\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\cdots+\sigma_{k}u_{k}v_{k}^{\mathrm{T}}$:

$$
$A_{k}$ is closest to A If $B$ has rank $k$ then $||A-A_{k}||\leq||A-B||.$ (1)
$$

Three choices for the matrix norm $\|A\|$ have special importance and their own names :

Spectral norm

$$
||A||_{2}=\max\frac{||Ax||}{||x||}=\sigma_{1}\quad(\text{often called the }\ell^{2}\text{ norm})\quad(2)
$$

Frobenius norm

$$
$||A||_{F}=\sqrt{\sigma_{1}^{2}+\cdots+\sigma_{r}^{2}}$ also defines $||A||_{F}$ (3)\tag{7}
$$

Nuclear norm

$$
||A||_{N}=\sigma_{1}+\sigma_{2}+\cdots+\sigma_{r}\quad\text{(the trace norm)}\tag{4}
$$

These norms have different values already for the $n$ by $n$ identity matrix :

$$
||I||_{2}=1\qquad||I||_{F}=\sqrt{n}\qquad||I||_{N}=n.\tag{5}
$$

Replace $I$ by any orthogonal matrix $Q$ and the norms stay the same (because all $\sigma_{i}=1$):

$$
||Q||_{2}=1\qquad||Q||_{F}=\sqrt{n}\qquad||Q||_{N}=n.\tag{6}
$$

More than this, the spectral and Frobenius and nuclear norms of any matrix stay the same when $A$ is multiplied (on either side) by an orthogonal matrix. So the norm of $A=U\Sigma V^{\mathrm{T}}$ equals the norm of $\Sigma:||A||=||\Sigma||$ because $U$ and $V$ are orthogonal matrices.

<!-- page 314 -->

# Norm of a Matrix

We need a way to measure the size of a vector or a matrix. For a vector, the most important norm is the usual length $\|\boldsymbol{v}\|$. For a matrix, Frobenius extended the sum of squares idea to include all the entries in $A$. This norm $\|A\|_{F}$ is also named Hilbert-Schmidt.

$$
||\boldsymbol{v}||^{2}=v_{1}^{2}+\cdots+v_{n}^{2}\qquad||A||_{F}^{2}=a_{11}^{2}+\cdots+a_{1n}^{2}+\cdots+a_{m1}^{2}+\cdots+a_{mn}^{2}\tag{7}
$$

Clearly $||\boldsymbol{v}||\geq0$ and $||c\boldsymbol{v}||=|c|$ $||\boldsymbol{v}||$. Similarly $||A||_{F}\geq0$ and $||cA||_{F}=|c|$ $||A||_{F}$. Equally essential is the triangle inequality for $\boldsymbol{v}+\boldsymbol{w}$ and $A+B$:

Triangle inequalities $||v+w||\leq||v||+||w||$ and $||A+B||_{F}\leq||A||_{F}+||B||_{F}$ (8)

We use one more fact when we meet dot products $v^{T}w$ or matrix products $AB$ :

Schwarz inequalities $|v^{T}w|\leq||v||||w||$ and $||AB||_{F}\leq||A||_{F}||B||_{F}$ (9)

That Frobenius matrix inequality comes directly from the Schwarz vector inequality:

$$
|(AB)_{ij}|^{2}\leq||\text{row }i\text{ of }A||^{2}||\text{column }j\text{ of }B||^{2}.\text{ Add for all }i\text{ and }j\text{ to see }||AB||_{F}^{2}.
$$

This suggests that there could be a dot product of matrices. It is $A\cdot B=\text{trace}(A^{T}B)$.

This suggests that there could be a dot product of matrices. It is $A\cdot B=\text{trace}(A^{T}B)$.
Note. The largest size $|\lambda|$ of the eigenvalues of $A$ is not an acceptable norm! We know that a nonzero matrix could have all zero eigenvalues—but its norm $\|A\|$ cannot be zero. In this respect singular values are superior to eigenvalues: $\sigma_{1}=\|A\|_{2}$.

# The Eckart-Young Theorem

The theorem was in equation (1): If $B$ has rank $k$ then $\|A-A_{k}\|\leq\|A-B\|$. In all three norms $\|A\|$ and $\|A\|_{F}$ and $\|A\|_{N}$, we come closest to $A$ by cutting off the SVD after $k$ terms. The closest matrix is $A_{k}=\sigma_{1}u_{1}v_{1}^{\mathrm{T}}+\cdots+\sigma_{k}u_{k}v_{k}^{\mathrm{T}}$. This is the fact to use in approximating $A$ by a low rank matrix!

We need an example and it can look extremely simple : a diagonal matrix A.

The rank 2 matrix closest to $A=\left[\begin{array}{cccc}4&0&0&0\\0&3&0&0\\0&0&2&0\\0&0&0&1\end{array}\right]$ is $A_{2}=\left[\begin{array}{cccc}4&0&0&0\\0&3&0&0\\0&0&0&0\\0&0&0&0\end{array}\right]$

The difference $A-A_{2}$ is all zero except for the 2 and 1. Then $||A-A_{2}||_{F}=\sqrt{2^{2}+1^{2}}$. How could any other rank 2 matrix be closer to $A$ than this $A_{2}$?

Please realize that this deceptively simple example includes all matrices of the form $Q_{1}AQ_{2}$. The norms and the rank are not changed by the orthogonal matrices $Q_{1}$, $Q_{2}$. So this example includes all matrices with singular values $4,3,2,1$. The best approximation $A_{2}$ keeps $4$ and $3$. Several proofs are collected in Linear Algebra and Learning from Data (Wellesley-Cambridge Press). Chi-Kwong Li has simplified Mirsky's proof that $A_{k}$ is closest to $A$ for all norms like $\|A\|_{2}$ and $\|A\|_{F}$ that depend only on the $\sigma$'s.

<!-- page 315 -->

# Principal Component Analysis

Now we start using the SVD. The matrix $A$ is full of data. We have $n$ samples. For each sample we measure $m$ variables (like height and weight). The data matrix $A_{0}$ has $n$ columns and $m$ rows. In many applications it is a very large matrix.

The first step is to find the average (the sample mean) along each row of $A_{0}$. Subtract that mean from all $m$ entries in the row. Now each row of the centered matrix $A$ has mean zero. The columns of $A$ are $n$ points in $\mathbf{R}^{m}$. Because of centering, the sum of the $n$ column vectors is zero. So the average column is the zero vector.

Often those $n$ points are clustered near a line or a plane or another low-dimensional subspace of $\mathbf{R}^{m}$. Figure 7.3 shows a typical set of data points clustered along a line in $\mathbf{R}^{2}$ (after centering $A_{0}$ to shift the points left-right and up-down to have mean $(0,0)$ in $A$).

How will linear algebra find that closest line through $(0,0)$? It is in the direction of the first singular vector $u_{1}$ of $A$. This is the key point of PCA!

![](../images/3435cc362209e77cb73ead96.png)

![](../images/bbaf314bac2de359a837547a.png)

*Figure 7.4: Data points (columns of $A$) are often close to a line in $\mathbf{R}^{2}$ or a subspace in $\mathbf{R}^{m}$.*

# The Geometry Behind PCA

The best line in Figure 7.4 solves a problem in perpendicular least squares. This is also called orthogonal regression. It is different from the standard least squares fit to $n$ data points, or the least squares solution to a linear system $Ax=b$. That classical problem in Section 4.3 minimizes $\|Ax-b\|^{2}$. It measures distances up and down to the best line. Our problem minimizes perpendicular distances. The older problem leads to a linear equation $A^{T}A\widehat{x}=A^{T}b$ for the best $\widehat{x}$. Our problem leads to singular vectors $u_{i}$ (eigenvectors of $AA^{T}$). Those are the two sides of linear algebra: not the same side.

The sum of squared distances from the data points to the $u_{1}$ line is a minimum.

To see this, separate each column $a_{j}$ of $A$ into its components along $u_{1}$ and $u_{2}$:

$$
\sum_{1}^{n}||\boldsymbol{a}_{j}||^{2}=\sum_{1}^{n}|\boldsymbol{a}_{j}^{\mathrm{T}}\boldsymbol{u}_{1}|^{2}+\sum_{1}^{n}|\boldsymbol{a}_{j}^{\mathrm{T}}\boldsymbol{u}_{2}|^{2}.\tag{10}
$$

The sum on the left is fixed by the data. The first sum on the right has terms $\boldsymbol{u}_{1}^{\mathrm{T}}\boldsymbol{a}_{j}\boldsymbol{a}_{j}^{\mathrm{T}}\boldsymbol{u}_{1}$. It adds to $\boldsymbol{u}_{1}^{\mathrm{T}}(AA^{\mathrm{T}})\boldsymbol{u}_{1}$. So when we maximize that sum in PCA by choosing the top eigenvector $\boldsymbol{u}_{1}$ of $AA^{\mathrm{T}}$, we minimize the second sum. That second sum of squared distances from data points to the best line (or best subspace) is the smallest possible.

<!-- page 316 -->

# The Geometric Meaning of Eckart-Young

Figure 7.4 was in two dimensions and it led to the closest line. Now suppose our data matrix $A_{0}$ is 3 by $n$: Three measurements like age, height, weight for each of $n$ samples. Again we center each row of the matrix, so all the rows of $A$ add to zero. And the points move into three dimensions.

We can still look for the nearest line. It will be revealed by the first singular vector $u_{1}$ of $A$. The best line will go through $(0,0,0)$. But if the data points fan out compared to Figure 7.4, we really need to look for the best plane. The meaning of “best” is still this: The sum of perpendicular distances squared to the best plane is a minimum.

That plane will be spanned by the singular vectors $u_{1}$ and $u_{2}$. This is the meaning of Eckart-Young. It leads to a neat conclusion: The best plane contains the best line.

# The Statistics Behind PCA

The key numbers in probability and statistics are the mean and variance. The “mean” is an average of the data (in each row of $A_{0}$). Subtracting those means from each row of $A_{0}$ produced the centered $A$. The crucial quantities are the “variances” and “covariances”. The variances are sums of squares of distances from the mean—along each row of $A$.

# The variances are the diagonal entries of the matrix $AA^{T}$.

Suppose the columns of $A$ correspond to a child’s age on the $x$-axis and its height on the $y$-axis. (Those ages and heights are measured from the average age and height.) We are looking for the straight line that stays closest to the data points in the figure. And we have to account for the joint age-height distribution of the data.

# The covariances are the off-diagonal entries of the matrix $AA^{T}$.

Those are dot products (row $i$ of $A$) $\cdot$ (row $j$ of $A$). High covariance means that increased height goes with increased age. (Negative covariance means that one variable increases when the other decreases.) Our first example has only two rows from age and height: the symmetric matrix $AA^{\mathrm{T}}$ is 2 by 2. As the number $n$ of sample children increases, we divide by $n-1$ to give $AA^{\mathrm{T}}$ its statistically correct scale.

The sample covariance matrix is defined by $S=\frac{AA^{T}}{n-1}.$

The factor is $n-1$ because one degree of freedom has already been used for mean $=0$. This example with six ages and heights is already centered to make each row add to zero :

Example

$$
A=\begin{bmatrix}3&-4&7&1&-4&-3\\7&-6&8&-1&-1&-7\end{bmatrix}
$$

For this data, the sample covariance matrix $S$ is easily computed. It is positive definite.

Variances and covariances

$$
S=\frac{1}{6-1}AA^{\mathrm{T}}=\left[\begin{array}{ll}20&25\\25&40\end{array}\right].
$$

<!-- page 317 -->

The two orthogonal eigenvectors of $S$ are $\boldsymbol{u}_{1}$ and $\boldsymbol{u}_{2}$. Those are the left singular vectors (often called the principal components) of $A$. The Eckart-Young theorem says that the vector $\boldsymbol{u}_{1}$ points along the closest line in Figure 7.4.

The second singular vector $u_{2}$ will be perpendicular to that closest line.

Important note PCA can be described using the symmetric $S=AA^{\mathrm{T}}/(n-1)$ or the rectangular $A$. No doubt $S$ is the nicer matrix. But given the data in $A$, computing $S$ can be a computational mistake. For large matrices, a direct SVD of $A$ is faster and more accurate. By going to $AA^{\mathrm{T}}$ we square $\sigma_{1}$ and $\sigma_{r}$ and the condition number $\sigma_{1}/\sigma_{r}$.

In the example, $S$ has eigenvalues near 57 and 3. Their sum is $20+40=60$, the trace of $S$. The first rank one piece $\sqrt{57}\boldsymbol{u}_{1}\boldsymbol{v}_{1}^{\mathrm{T}}$ is much larger than the second piece $\sqrt{3}\boldsymbol{u}_{2}\boldsymbol{v}_{2}^{\mathrm{T}}$. The leading eigenvector $\boldsymbol{u}_{1}\approx(0.6,0.8)$ tells us that the closest line in the scatter plot has slope near 8/6. The direction in the graph nearly produces a $6-8-10$ right triangle.

# The Linear Algebra Behind PCA

Principal Component Analysis is a way to understand $n$ sample points $\boldsymbol{a}_{1},\ldots,\boldsymbol{a}_{n}$ in $m$-dimensional space—the data. That data plot is centered: all rows of $A$ add to zero. The crucial connection to linear algebra is in the singular values and the left singular vectors $\boldsymbol{u}_{i}$ of $A$. Those come from the eigenvalues $\lambda_{i}=\sigma_{i}^{2}$ and the eigenvectors of the sample covariance matrix $S=AA^{\mathrm{T}}/(n-1)$.

The total variance in the data comes from the squared Frobenius norm of $A$:

$$
\text{Total variance }T=||A||_{F}^{2}/(n-1)=(||a_{1}||^{2}+\cdots+||a_{n}||^{2})/(n-1).\tag{11}
$$

This is the trace of $S$—the sum down the diagonal. Linear algebra tells us that the trace equals the sum of the eigenvalues of the sample covariance matrix $S$.

The SVD is producing orthogonal singular vectors $u_{i}$ that separate the data into uncorrelated pieces (with zero covariance). They come in order of decreasing variance, and the first pieces tell us what we need to know.

The trace of $S$ connects the total variance to the sum of variances of the principal components $\boldsymbol{u}_{1},\ldots,\boldsymbol{u}_{r}$:

$$
\text{Total variance}T=\sigma_{1}^{2}+\cdots+\sigma_{r}^{2}.\tag{12}
$$

The first principal component $u_{1}$ accounts for (or “explains”) a fraction $\sigma_{1}^{2}/T$ of the total variance. The next singular vector $u_{2}$ of $A$ explains the next largest fraction $\sigma_{2}^{2}/T$. Each singular vector is doing its best to capture the meaning in a matrix—and all together they succeed.

The point of the Eckart-Young Theorem is that $k$ singular vectors (acting together) explain more of the data than any other set of $k$ vectors. So we are justified in choosing $\boldsymbol{u}_{1}$ to $\boldsymbol{u}_{k}$ as a basis for the $k$-dimensional subspace closest to the $n$ data points.

The “effective rank” of $A$ and $S$ is the number of singular values above the point where noise drowns the true signal in the data. Often this point is visible on a “scree plot” showing the dropoff in the singular values (or their squares $\sigma_{i}^{2}$). Look for the “elbow” in the scree plot (Figure 7.2) where the signal ends and noise takes over.

<!-- page 318 -->

# Problem Set 7.3

1 Suppose $A_{0}$ holds these 2 measurements of 5 samples :

$$
A_{0}=\left[\begin{array}{rrrrr}5&4&3&2&1\\-1&1&0&1&-1\end{array}\right]
$$

Find the average of each row and subtract it to produce the centered matrix $A$. Compute the sample covariance matrix $S=AA^{T}/(n-1)$ and find its eigenvalues $\lambda_{1}$ and $\lambda_{2}$. What line through the origin is closest to the 5 samples in columns of $A$?

2 Take the steps of Problem 1 for this 2 by 6 matrix $A_{0}$:

$$
A_{0}=\left[\begin{array}{c c c c c c}1&0&1&0&1&0\\1&2&3&3&2&1\end{array}\right]
$$

3 The sample variances $s_{1}^{2},s_{2}^{2}$ and the sample covariance $s_{12}$ are the entries of $S$. Find $S$ after subtracting row averages from $A_{0}=\begin{bmatrix}1&2&3\\5&2&2\end{bmatrix}$. What is $\sigma_{1}$?

4 From the eigenvectors of $S=AA^{T}$, find the line (the $u_{1}$ direction through the center point) and then the plane ($u_{1}$ and $u_{2}$ directions) closest to these four points in three-dimensional space:

$$
A=\left[\begin{array}{l l l l}{1}&{-1}&{0}&{0}\\ {0}&{0}&{2}&{-2}\\ {1}&{1}&{-1}&{-1}\end{array}\right].
$$

5 Compare ordinary least squares (Section 4.3) with PCA (perpendicular least squares). They both give a closest line $C+Dt$ to the symmetric data $b=-1,0,1$ at times $t=-3,1,2$.

$A=\begin{bmatrix}1&-3\\1&1\\1&2\end{bmatrix}\quad b=\begin{bmatrix}-1\\0\\1\end{bmatrix}$ Least squares : $A^{\mathrm{T}}A\widehat{\boldsymbol{x}}=A^{\mathrm{T}}b$
PCA : eigenvector of $AA^{\mathrm{T}}$
(singular vector $\boldsymbol{u}_{1}$ of $A$)

6 The idea of eigenfaces begins with $N$ images: same size and alignment. Subtract the average image from each of the $N$ images. Create the sample covariance matrix $S=\Sigma A_{i}A_{i}^{\mathrm{T}}/N-1$ and find the eigenvectors (= eigenfaces) with largest eigenvalues. They don't look like faces but their combinations come close to faces. Wikipedia gives a code for this dimension reduction pioneered by Turk and Pentland.

7 What are the singular values of $A-A_{3}$ if $A$ has singular values 5, 4, 3, 2, 1 and $A_{3}$ is the closest matrix of rank 3 to $A$?

8 If $A$ has $\sigma_{1}=9$ and $B$ has $\sigma_{1}=4$, what are upper and lower bounds to $\sigma_{1}$ for $A+B$? Why is this true?
