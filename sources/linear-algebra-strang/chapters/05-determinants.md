<!-- 来源: linear-algebra-strang.pdf | PDF 页: 209-226 | 第 5 章 行列式（印刷页 198–215） | engine: OXR API -->

<!-- page 209 -->

# 5 Determinants

5.1 3 by 3 Determinants and Cofactors

5.2 Computing and Using Determinants

# 5.3 Areas and Volumes by Determinants

The determinant of a square matrix is an astonishing number. If $\det A=0$, this signals that the column vectors are dependent and $A$ is not invertible. If $\det A$ is not zero, the formula for $A^{-1}$ will have a division by the determinant. Section 5.1 will find 3 by 3 determinants and then the “cofactor formulas” for $\det A$ and the inverse matrix.

There are three useful formulas for det A. After elimination we can multiply the pivots from the triangular matrix U in $PA=LU$. Always det P=1 or -1 and det L=1. So the product of pivots in U gives det A or $-$ det A. This is usually the fastest way. A second formula uses determinants of size $n-1$: the “cofactors” of A. They give the best formula for $A^{-1}$. The $i,j$ entry of $A^{-1}$ is the $j,i$ cofactor divided by det A.

The big formula for det $A$ adds up $n$! terms—one for every path down the matrix. Each path chooses one entry from every row and column, and we multiply the $n$ entries on the path. Reverse the sign if the path has an odd permutation of column numbers. A 3 by 3 matrix has six paths and the big formula has six terms—one for every 3 by 3 permutation.

Section 5.2 begins with key properties like $\det AB=(\det A)(\det B)$. To prove that great fact, we begin with three simple properties that lead to every determinant. From those three, everything else follows—including the famous Cramer’s Rule to solve linear equations $Ax=b$.

Section 5.3 moves to geometry: The volume of a tilted box in $n$ dimensions. The column vectors in the edge matrix $E$ give $n$ edges going out from the corner at $(0,\ldots,0)$. Then the volume of the box is $|\det E|$. This connects geometry to linear algebra.

This chapter could easily become full of formulas! When an $n$ by $n$ matrix multiplies all points in an $n$-dimensional shape, it produces another shape. A cube goes to a tilted box. A circle goes to an ellipse, and a sphere goes to an ellipsoid. The ratio of the output volume to the input volume is always $|\det A|$.

Determinants could tell us everything, if only they were not so hard to compute.

<!-- page 210 -->

# 5.1 3 by 3 Determinants and Cofactors

1 The determinant of $A=\begin{bmatrix}a&b\\c&d\end{bmatrix}$ is $ad-bc$. The singular matrix $\begin{bmatrix}a&2a\\c&2c\end{bmatrix}$ has det = 0.

2 Row exchange reverses signs $PA=\begin{bmatrix}0&1\\1&0\end{bmatrix}\begin{bmatrix}a&b\\c&d\end{bmatrix}=\begin{bmatrix}c&d\\a&b\end{bmatrix}$ has det $PA=bc-ad=-\det A$.

3 The determinant of $\begin{bmatrix}xa+yA&xb+yB\\c&d\end{bmatrix}$ is $x(ad-bc)+y(Ad-Bc)$. Det is linear in row 1 by itself.

4 3 by 3 determinants have $3!=6$ terms in equation (1). They are separated into 3 terms using cofactors in equation (4). Those cofactors divided by $\det A$ produce $A^{-1}$ in equation (7).

Determinants lead to beautiful formulas. But often they are not practical for computing. This section will focus on 3 by 3 matrices, to see how determinants produce the matrix $A^{-1}$. (This formula for $A^{-1}$ was not seen in Chapters 1 to 4.) First come 2 by 2 matrices:

$$
\det\begin{bmatrix}1&0\\0&1\end{bmatrix}=\mathbf{1}\quad\det\begin{bmatrix}0&1\\1&0\end{bmatrix}=-\mathbf{1}\quad\det\begin{bmatrix}a&b\\c&d\end{bmatrix}=\mathbf{a}\mathbf{d}-\mathbf{b}\mathbf{c}\quad\det\begin{bmatrix}c&d\\a&b\end{bmatrix}=\mathbf{b}\mathbf{c}-\mathbf{a}\mathbf{d}
$$

Those examples show an important rule. Determinants reverse sign when two rows are exchanged (or two columns are exchanged). This rule becomes a key to determinants of all sizes. The matrix has no inverse when its determinant is zero.

For 2 by 2 matrices, det $A=0$ means $a/c=b/d$. The columns are parallel. For $n$ by $n$ matrices, det $A=0$ means that the columns of $A$ are not independent. Then a combination of columns gives the zero vector: $Ax=0$ with $x\neq0$. $A$ is not invertible.

These properties and more will follow after we define the determinant.

# 3 by 3 Determinants

2 by 2 matrices are easy: $ad-bc$. 4 by 4 matrices are hard. Better to use elimination (or a laptop). For 3 by 3 matrices, the determinant has $3!=6$ terms, and often you can compute it by hand. We will show how. Every permutation has determinant 1 or $-1$.

Start with the identity matrix (det $I=1$) and exchange two rows (then det = -1). Exchanging again brings back det = +1. You quickly have all six permutation matrices. Each row exchange will reverse the sign of the determinant (+1 to -1 or else -1 to +1):

$$
\begin{bmatrix}1&&\\&1&\\&&1\end{bmatrix}\begin{bmatrix}&1&\\1&&\\&&1\end{bmatrix}\begin{bmatrix}&1&\\&&1\\1&&\end{bmatrix}\begin{bmatrix}&&1&\\&1&\\1&&\end{bmatrix}\begin{bmatrix}&&1&\\1&&\\&1&\end{bmatrix}\begin{bmatrix}1&&\\&&1&\\&1&\end{bmatrix}det=+1\qquad-1\qquad+1\qquad-1\qquad+1\qquad-1
$$

If I exchange two rows of A—say rows 1 and 2—then its determinant changes sign. This will carry over to all determinants: Row exchange multiplies det A by -1.

<!-- page 211 -->

When you multiply a row by a number, this multiplies the determinant by that number. Suppose the three rows are $a$ $b$ $c$ and $p$ $q$ $r$ and $x$ $y$ $z$. Those nine numbers multiply $\pm1$.

$$
\det=+aqz-bpz+brx-cqx+cpy-ary
$$

Finally we use the most powerful property we have. The determinant of $A$ is linear in each row separately. As equation (4) will show, we can add those six determinants. To remember the plus and minus signs, I follow the arrows in this picture of the matrix.

Combine those 6 simple determinants into det $A=\underline{+aqz+brx+cpy-ary-bpz-cqx}$ (1)

Notice ! Those six terms all have one entry from each row of the matrix. They also have one entry from each column. There are 6 = 3 ! terms in det A because there are six 3 × 3 permutation matrices. A 4 × 4 determinant will have 4! = 4 × 3 × 2 × 1 = 24 terms.

Let me jump in with examples of sizes 1, 2, 3, 4. This is pretty sudden but you can see their determinants. My favorite matrices have 2's on the main diagonal and -1's on the diagonals above and below. Here are sizes $n=1,2,3$:

$$
A_{1}=\begin{bmatrix}2\end{bmatrix}A_{2}=\begin{bmatrix}2&-1\\-1&2\end{bmatrix}A_{3}=\begin{bmatrix}2&-1&0\\-1&2&-1\\0&-1&2\end{bmatrix}\det A_{1}=2\det A_{2}=4-1=3\det A_{3}=8-2-2=4
$$

What are the six terms for $\det A_{3}=4$? The diagonal gives $(2)(2)(2)=8$. Five more:

$$
\begin{array}{l}\text{Other}\\\text{five}\\\text{terms}\end{array}\begin{bmatrix}2&&\\&&-1\\&-1\end{bmatrix}\begin{bmatrix}&-1\\-1&&\\&&2\end{bmatrix}\begin{bmatrix}&-1\\&&-1\\0&&\end{bmatrix}\begin{bmatrix}&&0\\-1&&\\&-1\end{bmatrix}\begin{bmatrix}&&0\\&2&&\\0&&\end{bmatrix}\begin{array}{l}\text{determinants}\\-\mathbf{2},-\mathbf{2},\mathbf{0},\mathbf{0},\mathbf{0}\end{array}
$$

So the six terms add to $8-2-2=4$ and this will be det $A_{3}$. Please watch the pattern : Each of the $n!=3!=6$ terms involves one number from every row and every column. When any of these numbers is zero, that whole term is zero. Computing det $A$ is much easier when the matrix has many zeros.

Now we move to the $4\times4$ matrix $A_{4}$ with 24 terms. Here is the key simplification and it will teach us a lot. The $4\times4$ determinant comes from two $3\times3$ determinants !

<!-- page 212 -->

$$
A_{4}=\begin{bmatrix}2&-1\\-\mathbf{1}&\begin{array}{ccc}2&-1\\-1&2&-1\\\end{array}\\\begin{array}{c|ccc}2&-1\\-\mathbf{1}&\begin{array}{ccc}2&-1\\-1&2&-1\\-1&2\end{array}\end{array}\end{bmatrix}\quad\det A_{4}=2\det\begin{bmatrix}2&-1\\-1&2&-1\\-1&2\end{bmatrix}-(-1)\det\begin{bmatrix}-1&-1&0\\0&2&-1\\0&-1&2\end{bmatrix}
$$

Those $3\times3$'s from rows 2, 3, 4 are the cofactors of 2 and -1 in row 1. (2)

Notice : 2 in the top row of $A$ is multiplying a 3 by 3 from the other rows. One number from each row and each column ! The 2 came from row 1, column 1. So 2 multiplies the $3\times3$ determinant in rows and columns 2, 3, 4. That $3\times3$ matrix is $A_{3}$ with det = 4.

The final 3 by 3 matrix in equation (2) also uses rows 2, 3, 4 of $A$. The bold $-1$ comes from row 1, column 2. So the 3 by 3 matrix must use columns 1, 3, 4. The determinant of that 3 by 3 is $-3$ (please check this). Finally the overall determinant of $A_{4}$ is $8-3=5$.

One more thing to learn about that last 3 by 3 from columns 1, 3, 4. In equation (2) it is multiplied by the -1 from row 1, column 2 of $A_{4}$. But equation (2) has another mysterious -1! Where does that minus come from? It is there because row 1, column 2 is a “minus position”. $1+2$ is an odd number! The sign pattern was already set for $2\times2$.

$$
\det\left[\begin{array}{cc}a&b\\c&d\end{array}\right]=\det\left[\begin{array}{cc}a&\\&d\end{array}\right]+\det\left[\begin{array}{cc}&b\\c&\end{array}\right]=a\text{ times }d\mathbf{minus}b\text{ times }c.\tag{3}
$$

Finally $A_{1},A_{2},A_{3},A_{4}$ have determinants $2,3,4,5$. You can guess that $\det A_{5}=6$. Same idea as before $\det A_{5}=2\det A_{4}-\det A_{3}=2(5)-4=6$. We will explain.

# Cofactors and a Formula for $A^{-1}$

For $3\times3$ determinants with 6 terms like $aqz$, I can explain the “cofactor formulas” for the determinant and the inverse matrix. The idea is to reduce from $3\times3$ to $2\times2$. Two of the six terms in $\det A$ start with $a$ and with $b$ and with $c$ from row 1.

# Cofactor formula

$3\times3$ matrix

$$
\det A=a(qz-ry)+b(rx-pz)+c(py-qx).\tag{4}
$$

We separated the factors $a,b,c$ in row 1 from their “cofactors”. Each cofactor is a 2 by 2 determinant. The factor $a$ in the 1, 1 position takes its cofactor from row and column 2 and 3. Every row and column is used once ! Notice that $b$ in row 1, column 2 has cofactor $rx-pz$. There we see the other rows 2, 3 and columns 1, 3. But the actual 2 by 2 determinant would be $pz-rx$. The cofactor $C_{12}$ reversed those $\pm$ signs: $1+2$ is odd. Here is the definition of cofactors $C_{ij}$ and the $(-1)^{i+j}$ rule for their plus and minus signs.

```
For the $i, j$ cofactor $C_{ij}$, remove row $i$ and column $j$ from the matrix $A$.
$C_{ij}$ equals $(-1)^{i+j}$ times the determinant of the remaining matrix (size $n-1$).
The cofactor formula along row $i$ is $\det A = a_{i1}C_{i1} + \cdots + a_{in}C_{in}$ (5)
```

<!-- page 213 -->

Key point: The cofactor $C_{ij}$ just collects all the terms in det A that are multiplied by $a_{ij}$. Thus the cofactors of a 2 by 2 matrix involve 1 by 1 determinants $d,c,b,a$ times $(-1)^{i+j}$.

$$
The\ cofactors\ of\ A=\left[\begin{array}{rr}a&b\\c&d\end{array}\right]are\ in\ the\ cofactor\ matrix\ C=\left[\begin{array}{rr}d&-c\\-b&a\end{array}\right].
$$

Now notice something wonderful. If $A$ multiplies $C^{T}$ (not $C$) we get det $A$ times $I$:

$$
AC^{\mathrm{T}}=\left[\begin{array}{cc}ad-bc&0\\0&ad-bc\end{array}\right]=\left[\begin{array}{cc}\det A&0\\0&\det A\end{array}\right]=(\det A)I.\tag{6}
$$

Dividing by $\det A$, cofactors give our first and best formula for the inverse matrix $A^{-1}$.

$$
\text{Inverse matrix formula}\quad A^{-1}=C^{\mathrm{T}}/\det A\tag{7}
$$

This formula shows why the determinant of an invertible matrix cannot be zero. We need to divide the matrix $C^{\mathrm{T}}$ by the number $\det A$. Every entry in the inverse matrix $A^{-1}$ is a ratio of two determinants (size $n-1$ for the cofactor in $C^{\mathrm{T}}$ divided by size $n$ for $\det A$).

The example below has determinant 1, so $A^{-1}$ is exactly $C^{T}=adjugate\ matrix$. Notice how $C_{32}$ removes row 3 and column 2. That leaves a 2 by 2 matrix with determinant 1. Since $(-1)^{2+3}=-1$, this becomes $-1$ in $C^{T}$. It goes into row 2, column 3.

$$
\begin{array}{l}\textbf{Example of }A^{-1}\\\text{Determinant }=1\\\text{Cofactors in }C^{\mathbf{T}}\end{array}\quad A^{-1}=\begin{bmatrix}1&1&1\\0&1&1\\0&0&1\end{bmatrix}^{-1}=\begin{bmatrix}1&-1&0\\0&1&-1\\0&0&1\end{bmatrix}=\frac{C^{\mathbf{T}}}{1}\quad(8)
$$

The diagonal entries of $AC^{T}$ are always det $A$. That is the cofactor formula (5). Problem 18 will show why the off-diagonal entries of $AC^{T}$ are always zero. Those numbers turn out to be determinants of matrices with two equal rows. Automatically zero.

A typical cofactor $C_{31}$ removes row 3 and column 1. In our 3 by 3 example, that leaves a 2 by 2 matrix of 1's, with determinant = 0. This is the bold zero in $A^{-1}$: 1, 3 position. If we change to 2A, the determinant is multiplied by (2) (2) (2) = 8. All cofactors in C are multiplied by (2) (2) = 4. Then $(2A)^{-1}=4C^{T}/8$ det A is $A^{-1}$ divided by 2. Right !

# Example: The $-1,2,-1$ Tridiagonal Matrix

The cofactor formula reduces $n$ by $n$ determinants to their cofactors of size $n-1$. The $-1,2,-1$ matrix is a great example because row 1 has only two nonzeros 2 and -1. So we only need two cofactors of row 1—and they will lead us to $A_{n-1}$ and $A_{n-2}$. Watch how this happens for the determinant of the $-1,2,-1$ matrix $A_{n}$:

$$
\det\left[\begin{array}{c c c c}{2}&{-1}&{0}&{0}\\ {-1}&{2}&{-1}&{0}\\ {0}&{-1}&{2}&{-1}\\.&.&.&.\end{array}\right]={2}(-1)^{1+1}\det\left[\begin{array}{c c c c}{2}&{-1}&{0}\\ {-1}&{2}&{-1}\\.&.&.\end{array}\right]-{1}(-1)^{1+2}\det\left[\begin{array}{c c c c}{-1}&{-1}&{0}\\ {0}&{2}&{-1}\\.&.&.\end{array}\right]
$$

On the right hand side, the first matrix gives $2\det A_{n-1}$. The last term has $-1$ from the $1,2$ entry of $A_{n}$. It also has $(-1)^{1+2}=-1$ from the sign $(-1)^{i+j}$ that goes with every cofactor. And that last cofactor itself has $-1$ in the top left entry, with makes three $-1$'s.

<!-- page 214 -->

That last cofactor of $A_{n}$ is showing its own cofactor of size $n-2$. That matrix is $A_{n-2}$!

$$
\det A_{n}=2\det A_{n-1}-\det A_{n-2}.\tag{9}
$$

Working directly we found $\det A_{n}=2,3,4,5$ for n = 1, 2, 3, 4. All those fit with equation (9), as in $\det A_{4}=5=2(4)-3$. But now we have found $\det A_{n}=n+1$ for every n. This fits the formula (9) because $n+1=2(n)-(n-1)$.

The cofactor formula is most useful when the matrix entries are mostly zero. Then we have few cofactors to find. And the entries of those cofactors are also mostly zero. For a dense matrix full of nonzeros, we look next for a better way to find its determinant. The better way brings back elimination, to produce easy determinants of $L$ and $U$.

# Problem Set 5.1

Questions 1–5 are about the rules for determinants.

1 If a 4 by 4 matrix has $\det A=\frac{1}{2}$, find $\det(2A)$ and $\det(-A)$ and $\det(A^{2})$ and $\det(A^{-1})$.

2 If a 3 by 3 matrix has $\det A=-1$, find $\det\left(\frac{1}{2}A\right)$ and $\det(-A)$ and $\det(A^{2})$ and $\det(A^{-1})$. What are those four answers if $\det A=0$?

3 True or false, with a reason if true or a counterexample if false :

(a) The determinant of $I+A$ is $1+\det A$.

(b) The determinant of $4A$ is 4 times the determinant of $A$.

(c) The determinant of $AB-BA$ is zero. Try an example with $A=\begin{bmatrix}0&0\\0&1\end{bmatrix}$.

4 Exchanging rows reverses the sign of $\det A$. Which row exchanges show that these “reverse identity matrices” $J_{3}$ and $J_{4}$ have $|J_{3}|=-1$ but $|J_{4}|=+1$?

$$
\det\begin{bmatrix}0&0&1\\0&1&0\\1&0&0\end{bmatrix}=-1\quad\text{but}\quad\det\begin{bmatrix}0&0&0&1\\0&0&1&0\\0&1&0&0\\1&0&0&0\end{bmatrix}=+1.
$$

5 For $n=5,6,7$, count the row exchanges to permute the reverse identity $J_{n}$ to the identity matrix $I_{n}$. Propose a rule for every $\det J_{n}$ and predict whether $J_{101}$ has determinant $+1$ or $-1$.

6 Find the six terms in equation (1) like $+aqz$ (the main diagonal) and $-cqx$ (the anti-diagonal). Combine those six terms into the determinants of $A,B,C$.

$$
A=\begin{bmatrix}1&-1&0\\-1&1&-1\\0&-1&1\end{bmatrix}\qquad B=\begin{bmatrix}2&1&4\\4&2&8\\6&3&12\end{bmatrix}\qquad C=\begin{bmatrix}1&2&3\\4&5&6\\7&8&9\end{bmatrix}
$$

<!-- page 215 -->

7 If you add row 1 = $[a\quad b\quad c]$ to row 2 = $[p\quad q\quad r]$ to get $[p+a\quad q+b\quad r+c]$ in row 2, show from formula (1) for det A that the 3 by 3 determinant does not change. Here is another approach to the rule for adding two rows :

$$
\det\left[\begin{array}{c}\text{row 1}\\\text{row 1}+\text{row 2}\\\text{row 3}\end{array}\right]=\det\left[\begin{array}{c}\text{row 1}\\\text{row 1}\\\text{row 3}\end{array}\right]+\det\left[\begin{array}{c}\text{row 1}\\\text{row 2}\\\text{row 3}\end{array}\right]=\mathbf{0}+\det\left[\begin{array}{c}\text{row 1}\\\text{row 2}\\\text{row 3}\end{array}\right]
$$

8 Show that $\det A^{T}=\det A$ because both of those 3 by 3 determinants come from the same six terms like $brx$. This means $\det P^{T}=\det P$ for every permutation $P$.

9 Do these matrices have determinant 0, 1, 2, or 3?

$$
A=\begin{bmatrix}0&0&1\\1&0&0\\0&1&0\end{bmatrix}\quad B=\begin{bmatrix}0&1&1\\1&0&1\\1&1&0\end{bmatrix}\quad C=\begin{bmatrix}1&1&1\\1&1&1\\1&1&1\end{bmatrix}\quad D=\begin{bmatrix}1&1&1\\0&1&0\\1&1&1\end{bmatrix}.
$$

10 If the entries in every row of $A$ add to zero, solve $Ax=0$ to prove $\det A=0$. If those entries add to one, show that $\det(A-I)=0$. Does this mean $\det A=1$?

11 Why does $\det(P_{1}P_{2})=(\det P_{1})$ times $(\det P_{2})$ for permutations? If $P_{1}$ needs 2 row exchanges and $P_{2}$ needs 3 row exchanges to reach $I$, why does $P_{1}P_{2}$ reach $I$ from $2+3$ exchanges? Then their determinants will be $(-1)^{5}=(-1)^{2}(-1)^{3}$.

12 Explain why half of all 5 by 5 permutations are even (with det $P=1$).

13 Find the determinants of a rank one matrix A and a skew-symmetric matrix B.

$$
A=\begin{bmatrix}1\\2\\3\end{bmatrix}\begin{bmatrix}1&-4&5\end{bmatrix}\quad\text{and}\quad B=\begin{bmatrix}0&1&3\\-1&0&4\\-3&-4&0\end{bmatrix}.
$$

14 If the $i,j$ entry of $A$ is $i$ times $j$, show that $\det A=0$. (Exception when $A=[1]$.) If the $i,j$ entry of $A$ is $i+j$, show that $\det A=0$. (Exception when $n=1$ or $2$.)

15 Place the smallest number of zeros in a 4 by 4 matrix that will guarantee det A = 0. Place as many zeros as possible while still allowing det A ≠ 0.

16 If all the cofactors are zero, how do you know that $A$ has no inverse? If none of the cofactors are zero, is $A$ sure to be invertible?

17 Cofactor formula when two rows are equal. Write out the 6 terms in det A when a 3 by 3 matrix has row 1 = row 2 = a, b, c. The determinant should be zero.

18 Why is a matrix that has two equal rows always singular? Then det A = 0. If we combine the cofactors from one row with the numbers in another row, we will be computing det $A^{*}$ when $A^{*}$ has equal rows. Then det $A^{*}$ equals 0. This is what produces the off-diagonal zeros in $AC^{T}=(detA)I$.

19 From the cofactor formula $AC^{T}=(\det A)I$ show that $\det C=(\det A)^{n-1}$.

20 Suppose $\det A=1$ and you know all the cofactors of $A$. How can you find $A$?

<!-- page 216 -->

# 5.2 Computing and Using Determinants

1 Useful facts: $\det A^{T}=\det A$ and $\det AB=(\det A)(\det B)$ and $|\det Q|=1$.

2 Elimination matrices have $\det E=1$ so $\det EA=\det A$ is unchanged.

3 Cramer's Rule finds $x=A^{-1}b$ from ratios of determinants (a slow way).

4 det A = ± product of the pivots in $A=LU$ (a much faster way).

5 The big formula for det A has $n!$ terms from $n!$ permutations (very slow if $n>3$).

The determinant of a square matrix tells us a lot. First of all, an invertible matrix has det $A\neq0$. A singular matrix has det $A=0$. When we come to eigenvalues $\lambda$ and eigenvectors $x$ with $Ax=\lambda x$, we will write that eigenvalue equation as $(A-\lambda I)x=0$. This means that $A-\lambda I$ is singular and $\det(A-\lambda I)=0$. We have an equation for $\lambda$.

Overall, the formulas are useful for small matrices and also for special matrices. And the properties of determinants can make those formulas simpler. If the matrix is triangular or diagonal, we just multiply the diagonal entries to find the determinant:

Triangular matrix Diagonal matrix
$\det\left[\begin{array}{ccc}a&b&c\\&q&r\\&&z\end{array}\right]=\det\left[\begin{array}{ccc}a&&\\&q&\\&&z\end{array}\right]=aqz$ (1)

(1)

If we transpose $A$, the determinant formula gives the same result :

Transpose the matrix

$$
\det(A^{\mathrm{T}})=\det(A)\tag{2}
$$

If we multiply $AB$, we just multiply determinants (this is a wonderful fact):

$$
\text{Multiply two matrices}\qquad\det(AB)=(\det A)(\det B)\tag{3}
$$

A proof by algebra can get complicated. We will give a simple proof of (3) by geometry.
When we add matrices, we do not just add determinants! (See this from $I+I$. The determinant is $2^{n}$ not 2.) Here are two good consequences of equations (2) and (3):

Orthogonal matrices $Q$ have determinant 1 or -1

We know that $Q^{T}Q=I$. Then $(\det Q)^{2}=(\det Q^{T})(\det Q)=1$. Therefore $\det Q$ is $\pm1$.

$$
\text{Invertible matrices have det }A=\pm\text{(product of the pivots)}\tag{4}
$$

If $A=LU$ then $\det A=(\det L)(\det U)=\det U$. Triangular $U$: Multiply the pivots.
If $PA=LU$ because of row exchanges, then $\det P=1$ or $-1$. Permutation matrix !

Multiplying the pivots $U_{11}$ $U_{22}$ $\ldots$ $U_{nn}$ on the diagonal reveals the determinant of A. Elimination is how determinants are computed by virtually all computer systems for linear algebra. The cost to find U in Chapter 2 was $n^{3}/3$ multiplications.

<!-- page 217 -->

# Proving those Properties (1) to (4)

The proofs of (1) to (4) can begin with three simple properties of determinants.

1. The $n$ by $n$ identity matrix has $\det I=1$.

2. Exchanging two rows of $A$ reverses $\det A$ to $-\det A$.

3. If row 1 of $A$ is a combination $cv+dw$, then add 2 determinants:

$$
\det\left[\begin{array}{c}cv+d\boldsymbol{w}\\\text{row 2}\\\cdot\cdot\cdot\\\text{row }n\end{array}\right]=c\det\left[\begin{array}{c}\boldsymbol{v}\\\text{row 2}\\\cdot\cdot\cdot\\\text{row }n\end{array}\right]+d\det\left[\begin{array}{c}\boldsymbol{w}\\\text{row 2}\\\cdot\cdot\cdot\\\text{row }n\end{array}\right]\tag{5}
$$

In other words “the determinant is linear with respect to row 1.” Then Property 2 leads us further: det A is linear with respect to every row separately. We can exchange rows and exchange back. So nothing is special about row 1.

Property 2 also leads to this simple fact. If $A$ has two equal rows, its determinant is zero. Exchanging the rows has no effect on $A$. Then $\det A=-\det A$ forces $\det A=0$.

Now use rule 3: Subtracting d times row i from row j leaves det A unchanged.

$$
\det\left[\begin{array}{c}\text{row 1}\\\text{row 2}-d\text{ row 1}\\\text{row }n\end{array}\right]=\det\left[\begin{array}{c}\text{row 1}\\\text{row 2}\\\text{row }n\end{array}\right]-d\left[\begin{array}{c}\mathbf{row 1}\\\mathbf{row 1}\\\mathbf{row }n\end{array}\right]=\det A\tag{6}
$$

This was “linearity in row 2 with row 1 fixed”. It means (again) that our elimination steps from the original matrix $A$ to an upper triangular $U$ do not change the determinant. Then elimination (without row exchanges) is the way to simplify $A$ and its determinant.

$$
\textbf{No row exchange}\quad\boxed{\textbf{det }A=\textbf{det }U=U_{11}U_{22}\ldots U_{nn}=\textbf{product of the pivots}}\tag{7}
$$

Here is a proof that $\det AB=(\det A)(\det B)$. Assume $\det B\neq0$. We will show that $D(A)=\det AB/\det B$ has properties 1, 2, 3 above. Then $D(A)$ must be the same as $\det A$. Here are those three properties confirmed for $D(A)$.

1. If $A=I$ then $D(I)=\det B/\det B$ correctly gives the answer $D(I)=1$.

2. Exchanging rows of $A$ will exchange rows of $AB$. Then $D(A)$ changes sign !

3. Multiplying row 1 of A by c will multiply $D(A)$ by c. If row 1 of A is $v+w$, then row 1 of AB is $vB+wB$. Equation (5) separates $\det(AB)$ into two determinants. So $D(A)$ also follows equation (5). From 1, 2, 3, $\det(AB)/\det B$ must be det A.

<!-- page 218 -->

# Cramer's Rule to Solve $Ax=b$

A neat idea gives the first component $x_{1}$ of the solution vector $x$ to $Ax=b$. Replace the first column of $I$ by $x$. This triangular $M_{1}$ has determinant $x_{1}$. When you multiply by $A$, the first column becomes $Ax$ which is $b$. The other columns of $B_{1}$ are copied from $A$.

$$
\textbf{Key idea }AM_{1}=B_{1}\left[\begin{array}{c}A\end{array}\right]\begin{bmatrix}x_{1}&0&0\\x_{2}&1&0\\x_{3}&0&1\end{bmatrix}=\begin{bmatrix}b_{1}&a_{12}&a_{13}\\b_{2}&a_{22}&a_{23}\\b_{3}&a_{32}&a_{33}\end{bmatrix}=B_{1}.\tag{8}
$$

We multiplied a column at a time. Take determinants of the three matrices to find $x_{1}$:

Product rule

This is the first component of $x$ in Cramer's Rule. Changing a column of $A$ gave $B_{1}$. To find $x_{2}$ and $B_{2}$, put the vectors $x$ and $b$ into the second columns of $I$ and $A$:

$$
$\textbf{Same idea}$ $\left[\boldsymbol{a}_{1}\quad\boldsymbol{a}_{2}\quad\boldsymbol{a}_{3}\right]\begin{bmatrix}1&x_{1}&0\\0&x_{2}&0\\0&x_{3}&1\end{bmatrix}=\left[\boldsymbol{a}_{1}\quad\boldsymbol{b}\quad\boldsymbol{a}_{3}\right]=B_{2}.$ (10)
$$

Take determinants to find $(\det A)(x_{2})=\det B_{2}$. This gives $x_{2}=(\det B_{2})/(\det A)$.

Example 1 Solving $3x_{1}+4x_{2}=2$ and $5x_{1}+6x_{2}=4$ needs three determinants:

$$
2\text{ and }4\text{ to each }B\qquad\det A=\begin{vmatrix}3&4\\5&6\end{vmatrix}\quad\det B_{1}=\begin{vmatrix}2&4\\4&6\end{vmatrix}\quad\det B_{2}=\begin{vmatrix}3&2\\5&4\end{vmatrix}
$$

The determinants of $B_{1}$ and $B_{2}$ are $-4$ and $2$. Those are divided by $\det A=-2$:

$$
\text{Find }x=A^{-1}b\quad x_{1}=\frac{-4}{-2}=2\quad x_{2}=\frac{2}{-2}=-1\quad\text{Check }\begin{bmatrix}3&4\\5&6\end{bmatrix}\begin{bmatrix}2\\-1\end{bmatrix}=\begin{bmatrix}2\\4\end{bmatrix}
$$

CRAMER's RULE If det A is not zero, Ax = b is solved by determinants :

$$
x_{1}=\frac{\det B_{1}}{\det A}\quad x_{2}=\frac{\det B_{2}}{\det A}\quad\ldots\quad x_{n}=\frac{\det B_{n}}{\det A}\tag{11}
$$

The matrix $B_{j}$ has the $j$th column of $A$ replaced by the vector $b$.

To solve an $n$ by $n$ system, Cramer's Rule evaluates $n+1$ determinants (of $A$ and the $n$ different $B$'s). When each one is the sum of $n!$ terms—applying the “big formula” with all permutations—this makes a total of $(n+1)!$ terms. It would be crazy to solve equations that way. But we do finally have an explicit formula for the solution to $Ax=b$.

Example 2 Cramer's Rule is not efficient for numbers but it is well suited to letters. For $n=2$, find the two columns $x$ and $y$ of $A^{-1}$ by solving $AA^{-1}=A[x-y]=I$.

<!-- page 219 -->

$$
A\boldsymbol{x}=\left[\begin{array}{l l}a&b\\c&d\end{array}\right]\left[\begin{array}{l}x_{1}\\x_{2}\end{array}\right]=\left[\begin{array}{l}\mathbf{1}\\\mathbf{0}\end{array}\right]\qquad A\boldsymbol{y}=\left[\begin{array}{l l}a&b\\c&d\end{array}\right]\left[\begin{array}{l}y_{1}\\y_{2}\end{array}\right]=\left[\begin{array}{l}\mathbf{0}\\\mathbf{1}\end{array}\right]
$$

Those share the same matrix $A$. We need $|A|$ and four determinants for $x_{1}$, $x_{2}$, $y_{1}$, $y_{2}$:

$$
|A|=\begin{vmatrix}a&b\\c&d\end{vmatrix}\quad\text{and}\quad\begin{vmatrix}\mathbf{1}&b\\\mathbf{0}&\mathbf{d}\end{vmatrix}\quad\begin{vmatrix}a&\mathbf{1}\\c&\mathbf{0}\end{vmatrix}\quad\begin{vmatrix}\mathbf{0}&\mathbf{b}\\\mathbf{1}&d\end{vmatrix}\quad\begin{vmatrix}\mathbf{a}&\mathbf{0}\\c&\mathbf{1}\end{vmatrix}
$$

The last four determinants are $d,-c,-b$, and $a$. (They are the cofactors!) Here is $A^{-1}$:

$$
x_{1}=\frac{d}{|A|},x_{2}=\frac{-c}{|A|},y_{1}=\frac{-b}{|A|},y_{2}=\frac{a}{|A|}\text{ and }\boldsymbol{A}^{-1}=\frac{1}{\boldsymbol{a}\boldsymbol{d}-\boldsymbol{b}\boldsymbol{c}}\begin{bmatrix}\boldsymbol{d}&-\boldsymbol{b}\\-\boldsymbol{c}&\boldsymbol{a}\end{bmatrix}.
$$

$A^{-1}$ involves the cofactors of $A$. When the right side of $Ax=b$ is a column of $I$, as in $AA^{-1}=I$, the determinant of each $B_{j}$ in Cramer's Rule is a cofactor of $A$.

You can see those cofactors for $n=3$. Solve $A\boldsymbol{x}=(1,0,0)$ to find column $1$ of $A^{-1}$:

Determinants of $B$'s are Cofactors of $A$

That determinant of $B_{1}$ is the cofactor $C_{11}=a_{22}a_{33}-a_{23}a_{32}$. Notice that the correct minus sign appears in $\det B_{2}=-(a_{21}a_{33}-a_{23}a_{31})$. This cofactor $C_{12}$ goes into column 1 of $A^{-1}$. When we divide by $\det A$, we have computed the same $A^{-1}$ as before:

$$
\text{FORMULA FOR }A^{-1}\qquad(A^{-1})_{ij}=\frac{C_{ji}}{\det A}\qquad A^{-1}=\frac{C^{\text{T}}}{\det A}\tag{12}
$$

# The Big Formula for the Determinant : $n!$ Terms

So far we have found two formulas for det A. One was the cofactor formula, which reduces det A to a combination of smaller determinants. (This worked well when A had only 3 nonzero diagonals and lots of zeros.) The second was the pivot formula, coming from elimination and PA = LU. This worked well because L and U are triangular in Chapter 2. And det P = ±1. Our big formula is not so great, because it has all of the n! terms in det A.

Every $n$ by $n$ permutation matrix $P$ ($n!$ $P$'s) produces a term $D_{P}$ in the big formula. Each matrix $P$ has $n$ $1$'s: a single 1 in each row and each column. We multiply the $n$ numbers $a_{1\alpha}a_{2\beta}\cdots a_{n\omega}$ in those positions, to find their contribution $D_{P}$ to the overall determinant of $A$. And we remember to include the factor $\det P=\pm1$ in $D_{P}$. This accounts for an even or odd permutation. Now add up all the terms like $D_{P}=ad$ or $aqz$.

# Big Formula $\det A=\text{Sum of all }D_{P}=n!$ terms from $n!$ permutations $P$ (13)

For $n=2$ this formula is exactly $ad-bc$ (2 permutations give $D_{P}=ad$ and $-bc$). For $n=3$ we have $3!=6$ permutations and 6 terms in equation (13).

$$
\det A=+aqz+brx+cpy-ary-bpz-cqx.
$$

<!-- page 220 -->

# Problem Set 5.2

1 If $\det A=2$, what are $\det A^{-1}$ and $\det A^{n}$ and $\det A^{T}$?

2 Compute the determinants of A, B, C, D. Are their columns independent?

$$
A=\begin{bmatrix}1&1&0\\1&0&1\\0&1&1\end{bmatrix}\quad B=\begin{bmatrix}1&2&3\\4&5&6\\7&8&9\end{bmatrix}\quad C=\begin{bmatrix}A&0\\0&A\end{bmatrix}\quad D=\begin{bmatrix}A&0\\0&B\end{bmatrix}.
$$

3 Show that $\det A=0$, regardless of the five numbers marked by $x$'s :

$$
A=\begin{bmatrix}x&x&x\\0&0&x\\0&0&x\end{bmatrix}.
$$

What are the cofactors of row 1?

What is the rank of A?

What are the 6 terms in det A?

4 (a) If $D_{n}=\det(A^{n})$, could $D_{n}$ grow toward infinity even if all $|A_{ij}|<1$?
(b) Could $D_{n}$ approach zero even if all $|A_{ij}|>1$?

# Problems 5–9 are about Cramer's Rule for $x=A^{-1}b$.

5 Solve these linear equations by Cramer's Rule $x_{j}=\det B_{j}/\det A$:

(a) $2x_{1}+5x_{2}=1$ $x_{1}+4x_{2}=2$

(b)

$$
\begin{array}{c}2x_{1}+x_{2}=1\\x_{1}+2x_{2}+x_{3}=0\\x_{2}+2x_{3}=0.\end{array}
$$

6 Use Cramer's Rule to solve for $y$ (only). Call the 3 by 3 determinant $D$:

(a) $ax+by=1$ $cx+dy=0$

$(b)\quad ax+by+cz=1\quad dx+ey+fz=0\quad gx+hy+iz=0.$

7 Cramer's Rule breaks down when $\det A=0$. Example (a) has no solution while (b) has infinitely many. What are the ratios $x_{j}=\det B_{j}/\det A$ in these two cases?
(a) $2x_{1}+3x_{2}=1$ (parallel lines) (b) $2x_{1}+3x_{2}=1$ (same line) $4x_{1}+6x_{2}=1$

8 Quick proof of Cramer's rule. The determinant is a linear function of column 1. It is zero if two columns are equal. When $b=Ax=x_{1}a_{1}+x_{2}a_{2}+x_{3}a_{3}$ goes into the first column of A, we have the matrix $B_{1}$ and Cramer's Rule $x_{1}=\det B_{1}/\det A$: $|b-a_{2}-a_{3}|=|x_{1}a_{1}+x_{2}a_{2}+x_{3}a_{3}-a_{2}-a_{3}|=x_{1}|a_{1}-a_{2}-a_{3}|=x_{1}\det A$.

What steps lead to the middle equation?

9 If the right side $b$ equals the first column of $A$, solve the 3 by 3 system $Ax=b$. How does each determinant in Cramer's Rule lead to this solution $x$?

<!-- page 221 -->

10 Suppose $E_{n}$ is the determinant of the $n$ by $n$ three-diagonal 1, 1, 1 matrix. By cofactors of row 1 show that $E_{n}=E_{n-1}-E_{n-2}$. Starting from $E_{1}=1$ and $E_{2}=0$ find $E_{3},E_{4},\ldots,E_{8}$. By noticing how the $E$'s repeat, find $E_{100}$.

$$
E_{1}=|1|\quad E_{2}=\begin{vmatrix}1&1\\1&1\end{vmatrix}\quad E_{3}=\begin{vmatrix}1&1&0\\1&1&1\\0&1&1\end{vmatrix}\quad E_{4}=\begin{vmatrix}1&1&0&0\\1&1&1&0\\0&1&1&1\\0&0&1&1\end{vmatrix}.
$$

11 If a 3 by 3 matrix has entries 1, 2, 3, 4, ..., 9, what is the maximum determinant? I would use a computer to decide. This problem does not seem easy.

12 True or false : The determinant of $ABC$ is $(\det A)(\det B)(\det C)$

13 Reduce $A$ to $U$ and find $\det A=$ product of the pivots :

$$
A=\begin{bmatrix}1&1&1\\1&2&2\\1&2&3\end{bmatrix}\qquad A=\begin{bmatrix}1&2&3\\2&2&3\\3&3&3\end{bmatrix}.
$$

14 By applying elimination to produce an upper triangular matrix $U$, compute

$$
\det\begin{bmatrix}1&2&3&0\\2&6&6&1\\-1&0&0&3\\0&2&0&7\end{bmatrix}\quad\text{and}\quad\det\begin{bmatrix}1&-1&0&0\\-1&2&-1&0\\0&-1&2&-1\\0&0&-1&2\end{bmatrix}.
$$

15 Use row operations to compute these determinants:

$$
\det\begin{bmatrix}101&201&301\\102&202&302\\103&203&303\end{bmatrix}\quad\text{and}\quad\det\begin{bmatrix}1&a&a^{2}\\1&b&b^{2}\\1&c&c^{2}\end{bmatrix}=\begin{array}{l}(b-a)(c-a)(c-b)\\\text{“Vandermonde determinant”}\end{array}
$$

16 In a 4 by 4 determinant, decide $\det P=1$ or -1 for these big formula terms :

$$
\pm a_{12}a_{21}a_{34}a_{43}\quad\pm a_{13}a_{22}a_{31}a_{44}\quad\pm a_{11}a_{22}a_{34}a_{43}
$$

(a) If $a_{11}=a_{22}=a_{33}=0$, how many of the six terms in $\det A$ will be zero?

(b) If $a_{11}=a_{22}=a_{33}=a_{44}=0$, how many of the 24 products $a_{1j}a_{2k}a_{3l}a_{4m}$ are sure to be zero?

18 The big formula has $n!$ terms. But if an entry of $A$ is zero, $(n-1)!$ terms disappear. If $A$ has only three nonzero diagonals (in the center of $A$), how many terms are left? For $n=1,2,3,4$ that tridiagonal determinant of $A$ has $1,2,3,5$ nonzero terms. Those are Fibonacci numbers! Show why a tridiagonal 5 by 5 determinant has $5+3=8$ nonzero terms (Fibonacci again). Use the cofactors of $a_{11}$ and $a_{12}$.

19 The Big Formula has 24 terms if $A$ is 4 by 4. How many terms include $a_{13}$ and $a_{22}$? It is a challenge to write down all 24 terms in $\det(A)$.

<!-- page 222 -->

# 5.3 Areas and Volumes by Determinants

1 A parallelogram in 2D starts from $(0,0)$ with sides $e_{1}=(a,b)$ and $e_{2}=(c,d)$.

2 Area of the parallelogram = |Determinant of the matrix $E=\begin{bmatrix}e_{1}&e_{2}\end{bmatrix}|=|ad-bc|.

3 A tilted box in 3D starts with three edges $e_{1}$, $e_{2}$, $e_{3}$ out from $(0,0,0)$.

4 Volume of a tilted box = | Determinant of the  $3\times3$ edge matrix E|.

Determinants lead to good formulas for areas and volumes. The regions have straight sides but they are not square. A typical region is a parallelogram—or half a parallelogram which is a triangle. The problem is: Find the area. For a triangle, the area is $\frac{1}{2}bh$: half the base times the height. A parallelogram contains two triangles with equal area, so we omit the $\frac{1}{2}$. Then parallelogram area = base times height.

Those formulas are simple to remember. But they don’t fit our problem, because we are not given the base and height. We only know the positions of the corners. For the triangle, suppose the corner points are $(0,0)$ and $(a,b)$ and $(c,d)$. For the parallelogram (twice as large) the fourth corner will be $(a+c,b+d)$. Knowing $a,b,c,d$, what is the area?

![](../images/da5d121feebc7d2346c9f382.png)

The base could be the lowest side and its length is $\sqrt{a^{2}+b^{2}}$. To find the height, we could create a line down from $(c,d)$ that is perpendicular to the baseline. The length $h$ of that perpendicular line would involve more square roots. But the area itself does not involve square roots! Its beautiful formula $ad-bc$ is simple for $a=d=1,b=c=0$ (a square).

Area of parallelogram = | Determinant of matrix | = $\pm$ | a c b d | = |ad - bc|. (1)

(1)

Our goal is to find that formula by linear algebra : no square roots or negative volumes. We took the absolute value $|ad-bc|$ to avoid a negative area.

We also have a more difficult goal. We need to move into 3 dimensions and eventually into $n$ dimensions. We start with four corners $0,0,0$ and $a,b,c$ and $p,q,r$ and $x,y,z$ of a box. (The box is tilted. Every side is a parallelogram. It will look lopsided.)

<!-- page 223 -->

If we use the area formula (1) as a guide, we could guess the correct volume formula:

$$
\text{Volume of box}=\left|\text{ Determinant of matrix}\right|=\pm\left|\begin{array}{ccc}a&p&x\\b&q&y\\c&r&z\end{array}\right|\tag{2}
$$

Our first effort stays in a plane. For this case we use geometry. Figure 5.1 shows how adding pieces to a parallelogram can produce a rectangle. When we subtract the areas of those six pieces, we arrive at the correct parallelogram area $ad-bc$ (no square roots). The picture is not very elegant, but in two dimensions it succeeds.

![](../images/6d8bb0120b83cf6295b0a086.png)

*Figure 5.1: Adding six simple pieces to a parallelogram produces a rectangle.*

Would a similar construction be possible in three dimensions? Following Figure 5.1, I believe we could add simple pieces to make a tilted box into a rectangular box—but it doesn’t look easy. And there is a much better way: Use linear algebra.

# Areas and Volumes by Linear Algebra

In working on this problem, I came to an understanding. If we do more algebra, then we need less geometry. Very often, linear algebra comes down to factoring a matrix. We will look there for ideas.

A box in $n$ dimensions has $n$ edges $e_{1},e_{2},\ldots,e_{n}$ going out from the origin. The parallelogram in two dimensions had two vectors $e_{1}=(a,b)$ and $e_{2}=(c,d)$. Those vectors $e$ give two corners or $n$ corners of the “box”. In the 2-dimensional picture, the fourth corner was $e_{1}+e_{2}$. In the $n$-dimensional picture, the other corners of the box would be sums of the $e$’s. The box is totally determined by the $n$ edges in the matrix $E$:

$$
\textbf{Edge matrix}\quad\boldsymbol{E}_{2}=\left[\begin{array}{cc}a&c\\b&d\end{array}\right]\quad\text{and}\quad\boldsymbol{E}_{n}=\left[\begin{array}{cc}|&|\\\boldsymbol{e}_{1}\cdots\boldsymbol{e}_{n}|&|\end{array}\right]\quad\textbf{Columns}=\textbf{Box edges}
$$

Our goal is to prove that the volume of the box is $|\det E|$. We considered three possible factorizations of $E$, to reach this goal. They are taken from Chapters 2 and 4 and 7.

<!-- page 224 -->

The third factorization is called the Singular Value Decomposition of $E$: the SVD.

<table><tr><td>Lower times upper triangular</td><td>E = LU</td></tr><tr><td>Orthogonal times upper triangular R</td><td>E = QR</td></tr><tr><td>Orthogonal-Diagonal-Orthogonal</td><td>$E=U\Sigma V^{T}$</td></tr></table>

Those factors of $E$ are square matrices because $E$ is square ($n$ by $n$). Remember that the determinant of $L$ is 1 (all ones on its diagonal). The determinant of any orthogonal matrix $Q$ is 1 or $-1$. Then $\det L=|\det Q|=|\det U|=|\det V|=1$. We will certainly depend on the multiplication rule $\det AB=(\det A)(\det B)$. Three options for $|\det E|$ :

$$
\text{Box volume}=\left|\det E\right|=\left|\det U\right|=\left|\det R\right|=\left|\det\Sigma\right|.\tag{3}
$$

The problem is to connect the volume of the box to one of those determinants—to connect geometry to linear algebra. Start with the geometry of an orthogonal matrix $Q$.

Key idea for any region in $\mathbf{R}^{n}$: Multiplying all points by an orthogonal matrix $Q$ does not change the volume. Let me understand this first and then use $E=QR$.

Multiply by any matrix : Straight lines stay straight, areas can change

Multiply by an orthogonal $Q:x^{\top}x$ and $x^{\top}y$ are the same as $(Qx)^{\top}(Qx)$ and $(Qx)^{\top}(Qy)$

Lengths and angles and box shapes and volumes are not changed by rotations $Q$.

This remains true for curved regions. We divide them into many small cubes plus thin curved pieces. The total volume of those curved pieces can approach zero. The volumes of the cubes are not changed by $Q$. The shapes for $R$ and for $E=QR$ have the same volume.

$R$ is a triangular matrix. Its box has a volume we can compute. For a parallelogram in the $xy$ plane, the base and height are the diagonal entries $u$ and $w$ of $R$ in $E=QR$:

$$
R=\begin{bmatrix}u&v\\0&w\end{bmatrix}\xrightarrow{(v,w)}\begin{array}{c}\text{base}=u,\text{height}=w\\|\text{area}|=|u\text{ times }w|=|\det R|\end{array}
$$

The key point is: The main diagonal of $R$ shows the height in each new dimension. When we multiply those numbers on the diagonal of $R$, we get the volume of the box and also the determinant of the triangular matrix $R$. The volume formula $|\det E|$ is now proved in all dimensions because $|\det Q|=1$ and $|\det E|=|\det R|$.

Final comment: The Singular Value Decomposition $E=U\Sigma V^{T}$ has two orthogonal matrices $U$ and $V$. The number $|\det E|$ is equal to $|\det\Sigma|$. And this matrix $\Sigma$ is diagonal. $\Sigma$ gives a perfectly normal rectangular box in $\mathbf{R}^{n}$. This SVD approach by $U\Sigma V^{T}$ looks simpler than $QR$, where the triangular matrix $R$ produced the tilted box above. But...

<!-- page 225 -->

But that tilted figure shows a clear geometric meaning for the diagonal entries $u$ and $w$: base and height. The geometry of the SVD will be seen in Chapter 7. It is beautifully clear for ellipses in $n$ dimensions. But the singular values are not so clear for boxes. $\Sigma$ gives the lengths of the axes of an ellipse but not the sides of a rectangular box. For a box with straight sides, $E=QR$ leads directly to volume of box $=|\det R|$.

Every shape has the growth factor $\det E$ when all points are multiplied by $E$.

# Problem Set 5.3

7 This Hadamard matrix $H$ has orthogonal rows. The box is a hypercube !

$$
\text{Compute}\quad|\det H|=\begin{vmatrix}1&1&1&1\\1&1&-1&-1\\1&-1&-1&1\\1&-1&1&-1\end{vmatrix}=\begin{vmatrix}\text{volume of a hypercube in }\mathbf{R}^{4}\\\text{The sides have length 2}\end{vmatrix}
$$

8 An $n$-dimensional cube has how many corners? How many edges? How many $(n-1)$-dimensional faces? The cube in $\mathbf{R}^{n}$ whose edges are the rows of $2I$ has volume _____. A hypercube computer has parallel processors at the corners with connections along the edges.

9 The triangle with corners $(0,0),(1,0),(0,1)$ has area $\frac{1}{2}$. The pyramid in $\mathbf{R}^{3}$ with four corners $(0,0,0),(1,0,0),(0,1,0),(0,0,1)$ has volume ___. What is the volume of a pyramid in $\mathbf{R}^{4}$ with five corners at $(0,0,0,0)$ and the four columns of $I$?

For a 3-dimensional cube with four corners at $(0,0,0),(1,0,0),(0,1,0),(0,0,1)$, what is the edge matrix E? For a tilted box with edges $e_{1},e_{2},e_{3}$ going out from $(0,0,0)$, what are the 8 corners of the box?
Suppose the edge vectors $e_{1},e_{2},e_{3}$ in 3 dimensions are perpendicular unit vectors. Describe the box and find its volume.
If the edge vectors have lengths $\|e_{1}\|=1,\|e_{2}\|=2,\|e_{3}\|=3$, guess the largest possible volume of the box. Describe the box that reaches this maximum volume.
Suppose an n by n matrix E has columns $e_{1},e_{2},\ldots,e_{n}$. Problem 3 becomes
|determinant of E| ≤ product of column lengths = $\|e_{1}\|\|e_{2}\|\cdots\|e_{n}\|$.
Hint: Why does the triangular R in E = QR have diagonals $R_{ii} ≤ \|e_{i}\|$?
5 (a) Find the area of the parallelogram with edges $v=(3,2)$ and $w=(1,4)$.
(b) Find the area of the triangle with sides v, w, and $v+w$. Draw it.
(c) Find the area of the triangle with sides v, w, and $w-v$. Draw it.
6 (a) The corners of a triangle are (2,1) and (3,4) and (0,5). What is the area?
(b) Add a corner at $(-1,0)$ to make a lopsided region (four sides). Find the area.
7 This Hedomard matrix H has orthogonal rows. The box is a hypercube!

<!-- page 226 -->

10 If the edge matrix $E$ is an orthogonal matrix, the box has volume _____.
If the edge matrix $E$ is a singular matrix, the box has volume _____.
If the volume in $\mathbf{R}^{n}$ is $V$, the box for $2E$ has volume _____.

11 Draw parallelograms for $\begin{bmatrix}2&1\\3&4\end{bmatrix}$ and $\begin{bmatrix}2&3\\1&4\end{bmatrix}$. Can you see any reason for equal areas?

12 Transposing the edge matrix $\begin{bmatrix}u&v\\0&w\end{bmatrix}$ gives a matrix with the same determinant and a new parallelogram with the same area. Can you draw it and recompute its area?

$$
\text{Its area is det}\left[\begin{array}{cc}a&c\\b&d\end{array}\right]=\det\left[\begin{array}{cc}a&0\\0&d\end{array}\right]+\det\left[\begin{array}{cc}0&c\\b&0\end{array}\right].
$$

Can you see how to produce the parallelogram $P$ from the rectangle with sides $a,d$ and the rectangle with sides $b,c$?

If the 5 by 5 matrix $A$ contains five 1's and twenty 2's, what is the largest possible determinant?

15 Suppose a 2 by 2 matrix $E$ has column vectors of length $\|e_{1}\|$ and $\|e_{2}\|$. Show that $|\det E|\leq\|e_{1}\|$ times $\|e_{2}\|$. This is Hadamard's inequality (2 by 2 case). It was the key idea in Problem 4. Parallelogram area $\leq$ | side 1 | times | side 2 |.
