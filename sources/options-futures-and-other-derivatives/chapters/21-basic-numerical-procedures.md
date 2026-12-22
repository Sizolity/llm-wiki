<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 473-516 | Chapter 21. Basic numerical procedures -->

<!-- page 473 -->

# Basic Numerical Procedures

This chapter discusses three numerical procedures for valuing derivatives when analytic results such as the Black–Scholes–Merton formulas do not exist. The first represents the asset price movements in the form of a tree and was introduced in Chapter 13. The second is Monte Carlo simulation, which we encountered briefly in Chapter 14 when stochastic processes were explained. The third involves finite difference methods.

Monte Carlo simulation is usually used for derivatives where the payoff is dependent on the history of the underlying variable or where there are several underlying variables. Trees and finite difference methods are usually used for American options and other derivatives where the holder has decisions to make prior to maturity. In addition to valuing a derivative, all the procedures can be used to calculate Greek letters such as delta, gamma, and vega.

The basic procedures discussed in this chapter can be used to handle most of the derivatives valuation problems encountered in practice. However, sometimes they have to be adapted to cope with particular situations, as will be explained in Chapter 27.

# 21.1 BINOMIAL TREES

Binomial trees were introduced in Chapter 13. They can be used to value either European or American options. The Black–Scholes–Merton formulas and their extensions that were presented in Chapters 15, 17, and 18 provide analytic valuations for European options.1 There are no analytic valuations for American options. Binomial trees are therefore most useful for valuing these types of options.2

As explained in Chapter 13, the binomial tree valuation approach involves dividing the life of the option into a large number of small time intervals of length ∆t. It assumes that in each time interval the price of the underlying asset moves from its initial value of S to one of two new values, Su and Sd. The approach is illustrated in Figure 21.1. In
<!-- page 474 -->

Figure 21.1 Asset price movements in time $\Delta t$ under the binomial model.

![](../images/3d8f090808f08651582ece584790b2270439d22136dd39675434b5ef446206d7.png)

general, $u > 1$ and $d < 1$ . The movement from S to Su, therefore, is an ‘‘up’’ movement and the movement from $S$ to $S d$ is a ‘‘down’’ movement. The probability of an up movement will be denoted by $p .$ The probability of a down movement is $1 - p .$ .

# Risk-Neutral Valuation

The risk-neutral valuation principle, explained in Chapters 13 and 15, states that an option (or other derivative) can be valued on the assumption that the world is risk neutral. This means that for valuation purposes we can use the following procedure:

1. Assume that the expected return from all traded assets is the risk-free interest rate.

2. Value payoffs from the derivative by calculating their expected values and discounting at the risk-free interest rate.

This principle underlies the way trees are used.

# Determination of p, u, and d

The parameters p, u, and d must give correct values for the mean and variance of asset price changes during a time interval of length ∆t. Because we are working in a riskneutral world, the expected return from the asset is the risk-free interest rate, $r .$ Suppose that the asset provides a yield of $^ * { } q .$ The expected return in the form of capital gains must be $r - q .$ . This means that the expected value of the asset price at the end of a time interval of length ∆t must be $S e ^ { ( r - q ) \Delta t }$ t, where S is the asset price at the beginning of the time interval. To match the mean return with the tree, we therefore need

or

$$
\begin{aligned} &\delta e^{(r - q)\Delta t} = p\mathcal{S}u + (1 - p)\mathcal{S}d\\ &\quad e^{(r - q)\Delta t} = pu + (1 - p)d\\ \end{aligned}\tag{ð21:1Þ}
$$

The variance of a variable $Q$ is defined as $E ( Q ^ { 2 } ) - \left[ E ( Q ) \right] ^ { 2 }$ . Defining R as the percentage change in the asset price in time $\Delta t ,$ there is a probability $p$ that $1 + R$ is u and a probability $1 - p$ that it is $d .$ Using equation (21.1), it follows that the variance of $1 + R$ is

$$
p u ^ { 2 } + ( 1 - p ) d ^ { 2 } - e ^ { 2 ( r - q ) \Delta t }
$$

Since adding a constant to a variable makes no difference to its variance, the variance of $1 + R$ is the same as the variance of R. As explained in Section 15.4, this is $\sigma ^ { 2 }   \Delta t$ .
<!-- page 475 -->

Hence,

$$
p u ^ { 2 } + ( 1 - p ) d ^ { 2 } - e ^ { 2 ( r - q ) \Delta t } = \sigma ^ { 2 } \Delta t
$$

From equation (21.1), $e ^ { ( r - q ) \Delta t } ( u + d ) = p u ^ { 2 } + ( 1 - p ) d ^ { 2 } + u d ,$ so that

$$
e ^ { ( r - q ) \Delta t } ( u + d ) - u d - e ^ { 2 ( r - q ) \Delta t } = \sigma ^ { 2 } \Delta t\tag{ð21:2Þ}
$$

Equations (21.1) and (21.2) impose two conditions on $p ,   u ,$ and $d .$ A third condition used by Cox, Ross, and Rubinstein (1979) $\mathrm { i s } ^ { 3 }$

$$
u = 1 / d
$$

ð21:3Þ

A solution to equations (21.1) to (21.3), when terms of higher order than $\Delta t$ are ignored, $\mathrm { i s } ^ { 4 }$

$$
p =   \frac { a - d } { u - d }\tag{ð21:4Þ}
$$

$$
u = e ^ { \sigma { \sqrt { \Delta t } } }\tag{ð21:5Þ}
$$

$$
d = e ^ { - \sigma { \sqrt { \Delta t } } }\tag{ð21:6Þ}
$$

where

$$
a = e ^ { ( r - q ) \Delta t }\tag{ð21:7Þ}
$$

The variable $a$ is sometimes referred to as the growth factor. Equations (21.4) to (21.7) are consistent with the formulas in Sections 13.8 and 13.11.

# Tree of Asset Prices

Figure 21.2 shows the complete tree of asset prices that is considered when the binomial model is used with four time steps. At time zero, the asset price, $S _ { 0 } ,$ is known. At time $\Delta t ,$ there are two possible asset prices, $S _ { 0 } u$ and $S _ { 0 } d ;$ at time $2 \Delta t ,$ there are three possible asset prices, $S _ { 0 } u ^ { 2 } ,   S _ { 0 } ,$ and $S _ { 0 } d ^ { 2 } ;$ and so on. In general, at time $i   \Delta t ,$ , we consider $i + 1$ asset prices. These are

$$
S _ { 0 } u ^ { j } d ^ { i - j } , \quad j = 0 , 1 , \ldots , i
$$

Note that the relationship $u = 1 / d$ is used in computing the asset price at each node of the tree in Figure 21.2. For example, the asset price when $j = 2$ and $i = 3$ is $S _ { 0 } u ^ { 2 } d = S _ { 0 } u$ S0u. Note also that the tree recombines in the sense that an up movement followed by a down movement leads to the same asset price as a down movement followed by an up movement.

# Working Backward through the Tree

Options are evaluated by starting at the end of the tree (time T) and working backward. The value of the option is known at time T. For example, a put option is worth max $\mathtt { k } ( K - S _ { T } ,   0 )$ and a call option is worth max $\mathtt { k } ( S _ { T } - K ,   0 ) ,$ , where $S _ { T }$ is the asset price at
<!-- page 476 -->

Figure 21.2 Tree used to value an option.

![](../images/f7e6bc257c78a0131baca8ed45640a007ab420a5adff4db33bf21c10ce73f53f.png)

time T and $K$ is the strike price. Because a risk-neutral world is being assumed, the value at each node at time $T - \Delta t$ can be calculated as the expected value at time $T$ discounted at rate $r$ for a time period $\Delta t .$ Similarly, the value at each node at time $T - 2 \Delta t$ can be calculated as the expected value at time $T - \Delta t$ discounted for a time period $\Delta t$ at rate $r ,$ and so on. If the option is American, it is necessary to check at each node to see whether early exercise is preferable to holding the option for a further time period ∆t. Eventually, by working back through all the nodes, we are able to obtain the value of the option at time zero.

# Example 21.1

Consider a 5-month American put option on a non-dividend-paying stock when the stock price is $50, the strike price is $50, the risk-free interest rate is $1 0 \%$ per annum, and the volatility is $4 0 \%$ per annum. With our usual notation, this means that $S_{0}=50, K=50, r=0.10, \sigma=0.40, T=0.4167,$ , and $q = 0$ . Suppose that we divide the life of the option into five intervals of length 1 month $( = 0 . 0 8 3 3$ year) for the purposes of constructing a binomial tree. Then $\Delta t = 0 . 0 8 3 3$ and using equations $(21.4)$ to (21.7) gives

$$
u = e ^ { \sigma { \sqrt { \Delta t } } } = 1 . 1 2 2 4 , \qquad d = e ^ { - \sigma { \sqrt { \Delta t } } } = 0 . 8 9 0 9 , \qquad a = e ^ { r \Delta t } = 1 . 0 0 8 4
$$

$$
p = \frac{a - d}{u - d} = 0.5073, \quad 1 - p = 0.4927
$$

Figure 21.3 shows the binomial tree produced by DerivaGem. At each node there are two numbers. The top one shows the stock price at the node; the lower one shows the value of the option at the node. The probability of an up movement is always 0.5073; the probability of a down movement is always 0.4927.
<!-- page 477 -->

Figure 21.3 Binomial tree from DerivaGem for American put on non-dividendpaying stock (Example 21.1).

At each node:  
Upper value = Underlying Asset Price  
Lower value = Option Price  
Shading indicates where option is exercised

![](../images/78b78cf0b3ad88addda92591794f80ec2d5218657854292643256991a394983f.png)

The stock price at the jth node $( j = 0 , 1 , \ldots , i )$ at time 1 $i \; \Delta t \; ( i = 0 , 1 , \ldots , 5 )$ is calculated as $\stackrel { \star } { S _ { 0 } u ^ { j } } d ^ { i - j }$ . For example, the stock price at node $\mathrm { A }   ( i = 4 ,   j = 1 )   ( \mathrm { i . e . }$ ., the second node up at the end of the fourth time step) is $50 \times 1.1224 \times 0.8909^{3} =$ $39:69. The option prices at the final nodes are calculated as max $( K - S _ { T } ,$ ; 0Þ. For example, the option price at node G is $50.00 - 35.36 = 14.64.$ . The option prices at the penultimate nodes are calculated from the option prices at the final nodes. First, we assume no exercise of the option at the nodes. This means that the option price is calculated as the present value of the expected option price one time step later. For example, at node $\mathrm { E } ,$ the option price is calculated as

$$
(0.5073 \times 0 + 0.4927 \times 5.45)e^{-0.10 \times 0.0833} = 2.66
$$

whereas at node A it is calculated as

$$
( 0 . 5 0 7 3 \times 5 . 4 5 + 0 . 4 9 2 7 \times 1 4 . 6 4 ) e ^ { - 0 . 1 0 \times 0 . 0 8 3 3 } = 9 . 9 0
$$
<!-- page 478 -->

We then check to see if early exercise is preferable to waiting. At node E, early exercise would give a value for the option of zero because both the stock price and strike price are $50. Clearly it is best to wait. The correct value for the option at node E is therefore $2.66. At node A, it is a different story. If the option is exercised, it is worth $50:00 一 $39:69, or $10.31. This is more than $9.90. If node A is reached, then the option should be exercised and the correct value for the option at node A is $10.31.

Option prices at earlier nodes are calculated in a similar way. Note that it is not always best to exercise an option early when it is in the money. Consider node B. If the option is exercised, it is worth $50:00 一 $39:69, or $10.31. However, if it is not exercised, it is worth

$$
( 0 . 5 0 7 3 \times 6 . 3 8 + 0 . 4 9 2 7 \times 1 4 . 6 4 ) e ^ { - 0 . 1 0 \times 0 . 0 8 3 3 } = 1 0 . 3 6
$$

The option should, therefore, not be exercised at this node, and the correct option value at the node is $10.36.

Working back through the tree, the value of the option at the initial node is $4.49. This is our numerical estimate for the option’s current value. In practice, a smaller value of $\Delta t ,$ and many more nodes, would be used. DerivaGem shows that with 30, 50, 100, and 500 time steps we get values for the option of 4.263, 4.272, 4.278, and 4.283.

# Expressing the Approach Algebraically

Suppose that the life of an American option is divided into N subintervals of length $\Delta t .$ We will refer to the jth node at time $i   \Delta t$ as the $( i , j )$ node, where $0 \leqslant i \leqslant N$ and $0 \leqslant j \leqslant i )$ . This means that the lowest node at time i ∆t is ði; 0Þ, the next lowest is $( i , 1 ) ,$ , and so on. Define $f _ { i , j }$ as the value of the option at the $( i , j )$ node. The price of the underlying asset at the $( i , j )$ node is $S _ { 0 } u ^ { j } d ^ { i - j }$ . If the option is a call, its value at time T (the expiration date) is max $\mathfrak { c } ( S _ { T } - K , 0 )$ , so that

$$
f _ { N , j } = \operatorname* { m a x } ( S _ { 0 } u ^ { j } d ^ { N - j } - K ,   0 ) , \quad j = 0 , 1 , \ldots , N
$$

If the option is a put, its value at time T is m $\operatorname { t a x } ( K - S _ { T } ,   0 )$ , so that

$$
f _ { N , j } = \operatorname* { m a x } ( K - S _ { 0 } u ^ { j } d ^ { N - j } , \; 0 ) , \quad j = 0 , 1 , \ldots , N
$$

There is a probability p of moving from the $( i , j )$ node at time $i   \Delta t$ to the $( i + 1 , j + 1 )$ node at time $\left( i + 1 \right) \Delta t ,$ and a probability $1 - p$ of moving from the $( i , j )$ node at time $i   \Delta t$ to the $( i + 1 , j )$ node at time $( i + 1 )   \Delta t$ . Assuming no early exercise, risk-neutral valuation gives

$$
f _ { i , j } = e ^ { - r \Delta t } [ p f _ { i + 1 , j + 1 } + ( 1 - p ) f _ { i + 1 , j } ]
$$

for $0 \leqslant i \leqslant N - 1$ and $0 \leqslant j \leqslant i$ . When early exercise is possible, this value for $f _ { i , j }$ must be compared with the option’s intrinsic value, so that for a call

$$
f _ { i , j } = \max \{ S _ { 0 } u ^ { j } d ^ { i - j } - K , e ^ { - r \Delta t } [ p f _ { i + 1 , j + 1 } + ( 1 - p ) f _ { i + 1 , j } ] \}
$$

and for a put

$$
f _ { i , j } = \operatorname* { m a x } \{ K - S _ { 0 } u ^ { j } d ^ { i - j } ,   e ^ { - r \Delta t } [ p f _ { i + 1 , j + 1 } + ( 1 - p ) f _ { i + 1 , j } ] \}
$$

Note that, because the calculations start at time T and work backward, the value at
<!-- page 479 -->

Figure 21.4 Convergence of the price of the option in Example 21.1 calculated from the DerivaGem Application Builder functions.

![](../images/cc47d17fb3ed2fc61b6b783952958722f1e1bb84186394dba6691b609b786324.png)

time $i   \Delta t$ captures not only the effect of early exercise possibilities at time $i   \Delta t ,$ but also the effect of early exercise at subsequent times.

In the limit as ∆t tends to zero, an exact value for the American put is obtained. In practice, $N = 3 0$ usually gives reasonable results. Figure 21.4 shows the convergence of the option price in Example 21.1. This figure was calculated using the Application Builder functions provided with the DerivaGem software (see Sample Application A).

# Estimating Delta and Other Greek Letters

It will be recalled that the delta (∆) of an option is the rate of change of its price with respect to the underlying stock price. It can be calculated as

<table><tr><td>$\Delta f$</td></tr><tr><td>$\Delta S$</td></tr></table>

where $\Delta S$ is a small change in the asset price and $\Delta f$ is the corresponding small change in the option price. At time $\Delta t ,$ we have an estimate $f _ { 1 , 1 }$ 1 for the option price when the asset price is $S _ { 0 } u$ and an estimate $f _ { 1 , 0 }$ for the option price when the asset price is $S _ { 0 } d .$ This means that, when $\Delta S = S _ { 0 } u \stackrel { \prime } { - } S _ { 0 } d , \Delta f = f _ { 1 , 1 } - f _ { 1 , 0 }$ . Therefore an estimate of delta at time $\Delta t$ is

$$
\Delta =   \frac { f _ { 1 , 1 } - f _ { 1 , 0 } } { S _ { 0 } u - S _ { 0 } d }
$$

S0u  S0d ð21:8Þ

To determine gamma (Γ), note that we have two estimates of $\Delta$ at time 2∆t. When $S = ( S _ { 0 } \overline { { u ^ { 2 } } } + S _ { 0 } ) / \overline { { 2 } }$ (halfway between the second and third node), delta is $(f_{2,2} - f_{2,1}) / (S_0 u^2 - S_0);$ when $\stackrel { \leftrightarrow } { S = } ( S _ { 0 } + S _ { 0 } d ^ { 2 } ) / 2$ (halfway between the first and second node), delta is $( f _ { 2 , 1 } - f _ { 2 , 0 } ) / ( S _ { 0 } - S _ { 0 } d ^ { 2 } )$ . The difference between the two values of S is h, where

$$
h = 0 . 5 ( S _ { 0 } u ^ { 2 } - S _ { 0 } d ^ { 2 } )
$$
<!-- page 480 -->

Gamma is the change in delta divided by $h ;$

$$
\Gamma = \frac{\left[ \left( f_{2,2} - f_{2,1} \right) / \left( S_0 u^2 - S_0 \right) \right] - \left[ \left( f_{2,1} - f_{2,0} \right) / \left( S_0 - S_0 d^2 \right) \right]}{h}\tag{ð21:9Þ}
$$

These procedures provide estimates of delta at time ∆t and of gamma at time 2∆t. In practice, they are usually used as estimates of delta and gamma at time zero as well. $5$

A further hedge parameter that can be obtained directly from the tree is theta (Θ). This is the rate of change of the option price with time when all else is kept constant. The value of the option at time zero is $f _ { 0 , 0 }$ and at time $2 \Delta t$ it is $f _ { 2 , 1 }$ . An estimate of theta is therefore

$$
\Theta = \frac { f _ { 2 , 1 } - f _ { 0 , 0 } } { 2 \Delta t }
$$

2t ð21:10Þ

Vega can be calculated by making a small change, $\Delta \sigma ,$ in the volatility and constructing a new tree to obtain a new value of the option. (The number of time steps should be kept the same.) The estimate of vega is

$$
\mathcal { V }   =   \frac { f ^ { * } - f } { \Delta \sigma }
$$

where $f$ and $f ^ { * }$ are the estimates of the option price from the original and the new tree, respectively. Rho can be calculated similarly.

# Example 21.2

Consider again Example 21.1. From Figure 21.3, $f _ { 1 , 0 } = 6 . 9 6$ and $f _ { 1 , 1 } = 2 . 1 6$ . Equation (21.8) gives an estimate for delta of

$$
\cfrac { 2 . 1 6 - 6 . 9 6 } { 5 6 . 1 2 - 4 4 . 5 5 } = - 0 . 4 1
$$

From equation (21.9), an estimate of the gamma of the option can be obtained from the values at nodes B, C, and F as

$$
\frac{[(0.64 - 3.77)/(62.99 - 50.00)] - [(3.77 - 10.36)/(50.00 - 39.69)]}{11.65} = 0.03
$$

From equation (21.10), an estimate of the theta of the option can be obtained from the values at nodes D and C as

$$
\frac { 3 . 7 7 - 4 . 4 9 } { 0 . 1 6 6 7 }   = - 4 . 3 \quad \mathrm { p e r y e a r }
$$

or —0.012 per calendar day. These are only rough estimates. They become progressively better as the number of time steps on the tree is increased. Using 50 time steps, DerivaGem provides estimates of –0.415, 0.034, and -0.0117 for delta, gamma, and theta, respectively. By making small changes to parameters and recomputing values, vega and rho are estimated as 0.123 and —0.072, respectively.
<!-- page 481 -->

# 21.2 USING THE BINOMIAL TREE FOR OPTIONS ON INDICES, CURRENCIES, AND FUTURES CONTRACTS

As explained in Chapters 13, 17 and 18, stock indices, currencies, and futures contracts can, for the purposes of option valuation, be considered as assets providing known yields. For a stock index, the relevant yield is the dividend yield on the stock portfolio underlying the index; in the case of a currency, it is the foreign risk-free interest rate; in the case of a futures contract, it is the domestic risk-free interest rate. The binomial tree approach can therefore be used to value options on stock indices, currencies, and futures contracts provided that q in equation (21.7) is interpreted appropriately.

# Example 21.3

Consider a 4-month American call option on index futures where the current futures price is 300, the exercise price is 300, the risk-free interest rate is 8% per

Figure 21.5 Binomial tree produced by DerivaGem for American call option on

![](../images/c20ceb04240d56c86e00c7d6fc0404229d8c6ffa4e4f763a26c270abaf1a5412.png)
<!-- page 482 -->

annum, and the volatility of the index is 30% per annum. The life of the option is divided into four 1-month periods for the purposes of constructing the tree. In this case, $F _ { 0 } = 3 0 0 ,   K = 3 0 0 ,   r = 0 . 0 8 ,   \sigma = 0 . 3 ,   T = 0 . 3 3 3 3 ,$ , and $\tilde { \Delta t = 0 . 0 8 3 3 }$ . Because a futures contract is analogous to a stock paying dividends at a rate $r , q$ should be set equal to $r$ in equation (21.7). This gives $a = 1$ . The other parameters necessary to construct the tree are

$$
\begin{array} { c c } { { u = e ^ { \sigma \sqrt { \Delta t } } = 1 . 0 9 0 5 , \quad } } & { { d = 1 / u = 0 . 9 1 7 0 , } } \\ { { p = \cfrac { a - d } { u - d } = 0 . 4 7 8 4 , \quad } } & { { 1 - p = 0 . 5 2 1 6 } } \end{array}
$$

The tree, as produced by DerivaGem, is shown in Figure 21.5. (The upper number is the futures price; the lower number is the option price.) The estimated value of the option is 19.16. More accuracy is obtained using more steps. With 50 time steps, DerivaGem gives a value of 20.18; with 100 time steps it gives 20.22.

Figure 21.6 Binomial tree produced by DerivaGem for American put option on a currency (Example 21.4).

![](../images/3f0bdae0dfcb2979cd5cae93fe00e6bd89de636bb0f5dca17764d042d0a16888.png)
<!-- page 483 -->

# Example 21.4

Consider a 1-year American put option on the British pound (GBP). The current exchange rate (USD per GBP) is 1.6100, the strike price is 1.6000, the US risk-free interest rate is 8% per annum, the sterling risk-free interest rate is $9 \%$ per annum, and the volatility of the sterling exchange rate is 12% per annum. In this case, $S_{0}=1.61,\;K=\dot{1}.60,\;r=0.08,\;\tilde{r}_{f}=0.09,\;\sigma=0.12,\; and \;\dot{T}=1.0$ . The life of the option is divided into four 3-month periods for the purposes of constructing the tree, so that $\Delta t = 0 . 2 5$ . In this case, $q = r _ { f }$ and equation (21.7) gives

$$
a = e^{(0.08 - 0.09) \times 0.25} = 0.9975
$$

The other parameters necessary to construct the tree are

$$
u = e ^ { \sigma \sqrt { \Delta t } } = 1 . 0 6 1 8 , \quad d = 1 / u = 0 . 9 4 1 8 \quad p = \cfrac { a - d } { u - d } = 0 . 4 6 4 2 , \quad 1 - p = 0 . 5 3 5 8
$$

The tree, as produced by DerivaGem, is shown in Figure 21.6. (The upper number is the exchange rate; the lower number is the option price.) The estimated value of the option is $0.0710. (Using 50 time steps, DerivaGem gives the value of the option as 0.0738; with 100 time steps it also gives 0.0738.)

# 21.3 BINOMIAL MODEL FOR A DIVIDEND-PAYING STOCK

We now move on to the more tricky issue of how the binomial model can be used for a dividend-paying stock. As in Chapter 15, the word ‘‘dividend’’ will, for the purposes of our discussion, be used to refer to the reduction in the stock price on the ex-dividend date as a result of the dividend.

# Known Dividend Yield

For long-life stock options, it is sometimes assumed for convenience that there is a known continuous dividend yield of $\Gamma q$ on the stock. The options can then be valued in the same way as options on a stock index.

For more accuracy, known dividend yields can be assumed to be paid discretely. Suppose that there is a single dividend, and the dividend yield $( \mathbf { i . e . }$ , the dividend as a percentage of the stock price) is known. The parameters u, $, d ,$ and $p$ can be calculated as though no dividends are expected. If the time $i   \Delta t$ is prior to the stock going exdividend, the nodes on the tree correspond to stock prices

$$
S _ { 0 } u ^ { j } d ^ { i - j } , \quad j = 0 , 1 , \ldots , i
$$

If the time $i   \Delta t$ is after the stock goes ex-dividend, the nodes correspond to stock prices

$$
S _ { 0 } ( 1 - \delta ) u ^ { j } d ^ { i - j } , \quad j = 0 , 1 , \ldots , i
$$

where δ is the dividend yield. The tree has the form shown in Figure 21.7. Several known dividend yields during the life of an option can be dealt with similarly. If $\mathrm { ~ ` ~ } \delta _ { i }$ is the total dividend yield associated with all ex-dividend dates between time zero and time $i   \Delta t ,$ the nodes at time i ∆t correspond to stock prices

$$
S _ { 0 } ( 1 - \delta _ { i } ) u ^ { j } d ^ { i - j }
$$
<!-- page 484 -->

Figure 21.7 Tree when stock pays a known dividend yield at one particular time.

![](../images/15895c7c26a75d678c413e91449c678905e6764fe37eddcb8d7a84408796ac7b.png)

# Known Dollar Dividend

In some situations, particularly when the life of the option is short, the most realistic assumption is that the dollar amount of the dividend rather than the dividend yield is known in advance. If the volatility of the stock, $\sigma ,$ is assumed constant, the tree then takes the form shown in Figure 21.8. It does not recombine, which means that the number of nodes that have to be evaluated is liable to become very large. Suppose that there is only one dividend, that the ex-dividend date, $\tau ,$ is between $k   \Delta t$ and $\left( k + 1 \right) \Delta t ,$ , and that the dollar amount of the dividend is $D .$ . When $i \leqslant k ,$ , the nodes on the tree at time $i   \Delta t$ correspond to stock prices

$$
S _ { 0 } u ^ { j } d ^ { i - j } , \quad j = 0 , 1 , 2 , \ldots , i
$$

as before. When $i = k + 1 ,$ , the nodes on the tree correspond to stock prices

$$
S _ { 0 } u ^ { j } d ^ { i - j } - D , \quad j = 0 , 1 , 2 , \ldots , i
$$

When $i = k + 2 ,$ , the nodes on the tree correspond to stock prices

$$
( S _ { 0 } u ^ { j } d ^ { i - 1 - j } - D ) u \quad \mathrm { a n d } \quad ( S _ { 0 } u ^ { j } d ^ { i - 1 - j } - D ) d
$$

for $j = 0 , 1 , 2 , \ldots , i - 1$ , so that there are $2 i$ rather than $i + 1$ nodes. When $i = k + m$ , there are $m ( k + 2 )$ rather than $k + m + 1$ nodes. The number of nodes expands even faster when there are several ex-dividend dates during the option’s life.
<!-- page 485 -->

Figure 21.8 Tree when dollar amount of dividend is assumed known and volatility is assumed constant.

![](../images/146c8d60c26da8e35c043364eb07d465b4598cc341e5684d0ca352bb1a691440.png)

Section 15.12 explained that European options on dividend-paying stocks are valued by assuming that the stock price has two components: a part that is uncertain and a part that is the present value of dividends paid during the life of the option. It outlined a number of reasons why practitioners find this a sensible assumption. American options clearly have to be valued using the same model as European options. (Otherwise the prices of American options that should never be exercised early will not be the same as the prices of European options.) American options on stocks paying known dividends are therefore in practice valued using the approach in Section 15.12. As it happens, this solves the node-proliferation problem in Figure 21.8.

Suppose that there is only one ex-dividend date, τ, during the life of the option and that k $\begin{array} { r } { \mathrm { ~  ~ \sf ~ \Delta ~ } t \leqslant \tau \leqslant \left( k + 1 \right) \Delta t . } \end{array}$ . The value $S ^ { * }$ of the uncertain component (i.e., the component not used to pay dividends) at time $i   \Delta t$ is given by

$$
S ^ { * } = S \quad \mathrm { w h e n } i \Delta t > \tau
$$

and

$$
S ^ { * } = S - D e ^ { - r ( \tau - i \Delta t ) } \quad \mathrm { w h e n } ~ i   \Delta t \leqslant \tau
$$

where $D$ is the dividend. Define $\sigma ^ { * }$ as the volatility of $S ^ { * }$ . The parameters $p , u ,$ and $d$ can be calculated from equations (21.4) to (21.7) with $\sigma$ replaced by $\sigma ^ { * }$ and a tree can be constructed in the usual way to model $S ^ { * } . ^ { \hat { 6 } }$ By adding to the stock price at each node, the present value of future dividends (if any), the tree can be converted into another tree
<!-- page 486 -->

that models S. Suppose that $S _ { 0 } ^ { * }$ is the value of $S ^ { * }$ at time zero. At time $i   \Delta t ,$ the nodes on this tree correspond to the stock prices

$$
S _ { 0 } ^ { * } u ^ { j } d ^ { i - j } + D e ^ { - r ( \tau - i   \Delta t ) } , \quad j = 0 , 1 , \ldots , i
$$

when $i   \Delta t < \tau$ and

$$
S _ { 0 } ^ { * } u ^ { j } d ^ { i - j } , \quad j = 0 , 1 , \ldots , i
$$

when $i   \Delta t > \tau .$ This approach, which leads to a situation where the tree recombines so that there are $i + 1$ nodes at time $i   \Delta t ,$ can be generalized in a straightforward way to deal with the situation where there are several dividends.

# Example 21.5

Consider a 5-month American put option on a stock that is expected to pay a single dividend of $2.06 during the life of the option. The initial stock price is $52, the strike price is $50, the risk-free interest rate is $1 0 \%$ per annum, the volatility is $4 0 \%$ per annum, and the ex-dividend date is in $3 \frac { 1 } { 2 }$ months. 2

We first construct a tree to model $S ^ { * }$ , the stock price less the present value of future dividends during the life of the option. At time zero, the present value of the dividend is

$$
2.06 \times e^{-0.2917 \times 0.1} = 2.00
$$

The initial value of $S ^ { * }$ is therefore 50.00. If we assume that the $4 0 \%$ per annum volatility refers to $S ^ { * } ,$ then Figure 21.3 provides a binomial tree for $S ^ { * }$ . (This is because $S ^ { * }$ has the same initial value and volatility as the stock price that Figure 21.3 was based upon.) Adding the present value of the dividend at each node leads to Figure 21.9, which is a binomial model for S. The probabilities at each node are, as in Figure 21.3, 0.5073 for an up movement and 0.4927 for a down movement. Working back through the tree in the usual way gives the option price as $4.44. (Using 50 time steps, DerivaGem gives a value for the option of 4.202; using 100 steps it gives 4.212.)

# Control Variate Technique

A technique known as the control variate technique can improve the accuracy of the pricing of an American option.7 This involves using the same tree to calculate the value of both the American option, $f _ { A } ,$ , and the corresponding European option, $f _ { E } .$ . The Black–Scholes–Merton price of the European option, $f _ { \mathrm { B S M } } ,$ , is also calculated. The error when the tree is used to price the European option, $f _ { \mathrm { B S M } } - f _ { E } ,$ is assumed equal to the error when the tree is used to price the American option. This gives the estimate of the price of the American option as

$$
f _ { A } + ( f _ { \mathrm { B S M } } - f _ { E } )
$$

To illustrate this approach, Figure 21.10 values the option in Figure 21.3 on the assumption that it is European. The price obtained, $f _ { E } ,$ is $4.32. From the Black– Scholes–Merton formula, the true European price of the option, $f _ { \mathrm { B S M } } ,$ , is $4.08. The
<!-- page 487 -->

Figure 21.9 Tree produced by DerivaGem for Example 21.5.

```txt
At each node:
 Upper value = Underlying Asset Price
 Lower value = Option Price
Shading indicates where option is exercised
```

![](../images/dde949f4923a76f82f82d36215151498325f6e0b63b630b0d3cfd2950a04df50.png)

estimate of the American price in Figure 21.3, $f _ { A } ,$ , is $4.49. The control variate estimate of the American price, therefore, is

$$
4.49+(4.08-4.32)=4.25
$$

A good estimate of the American price, calculated using 100 steps, is 4.278. The control variate approach does, therefore, produce a considerable improvement over the basic tree estimate of 4.49 in this case.

The control variate technique in effect involves using the tree to calculate the difference between the European and the American price rather than the American price itself. We give a further application of the control variate technique when we discuss Monte Carlo simulation later in the chapter.
<!-- page 488 -->

Figure 21.10 Tree, as produced by DerivaGem, for European version of option in Figure 21.3. At each node, the upper number is the stock price, and the lower number is the option price.

```txt
At each node:
 Upper value = Underlying Asset Price
 Lower value = Option Price
Shading indicates where option is exercised
```

![](../images/fbb529d640eeeee7ccc8d0e28b9d1420a1a8b39def52a93d13c5f32faed6d85e.png)

# 21.4 ALTERNATIVE PROCEDURES FOR CONSTRUCTING TREES

The Cox, Ross, and Rubinstein approach described so far is not the only way of building a binomial tree. The change in ln S in time $\Delta t$ in a risk-neutral world has mean $( r - q - \sigma ^ { 2 } / 2 ) \Delta t$ and standard deviation $\sigma \sqrt { \Delta t }$ .Thesecanbematchedbysetting $p = 0 . 5$ and

$$
u = e ^ { ( r - q - \sigma ^ { 2 } / 2 ) \Delta t + \sigma \sqrt { \Delta t } } , \qquad d = e ^ { ( r - q - \sigma ^ { 2 } / 2 ) \Delta t - \sigma \sqrt { \Delta t } }
$$

ffiffiffi

ffiffiffi

This alternative tree-building procedure has the advantage over the Cox, Ross, and
<!-- page 489 -->

Rubinstein approach that the probabilities are always 0.5 regardless of the value of σ or the number of time steps.8 Its disadvantage is that it is not quite as straightforward to calculate delta, gamma, and theta from the tree because the tree is no longer centered at the initial stock price.

# Example 21.6

Consider a 9-month American call option on a foreign currency. The foreign currency is worth 0.7900 when measured in the domestic currency, the strike price is 0.7950, the domestic risk-free interest rate is $6 \%$ per annum, the foreign risk-free interest rate is $1 0 \%$ per annum, and the volatility of the exchange rate is $, 4 \%$ per annum. In this case, $S_{0}=0.79,\ K=0.795,\ r=0.06,\ r_{f}=0.1\dot{0},\ \sigma=0.04,$ , and

Figure 21.11 Binomial tree for American call option on a foreign currency. At each node, upper number is spot exchange rate and lower number is option price. All probabilities are 0.5.

At each node:

Upper value = Underlying Asset Price

Lower value = Option Price

Shading indicates where option is exercised

Strike price = 0.795

Discount factor per s $\mathsf { t e p } = 0 . 9 8 5 1$

Time step, dt = 0.2500 years, 91.25 days

Probability of up move, p = 0.5000

![](../images/57e35f162234e63d726adfe628fba4dbabdb27d435acab503bc4bd1d0bfce321.png)
<!-- page 490 -->

$T = 0 . 7 5 .$ . Using the alternative tree-building procedure, we set $\Delta t = 0 . 2 5 \: ( 3$ steps) and the probabilities on each branch to $0 . 5 ,$ so that

$$
u = e^{(0.06 - 0.10 - 0.0016 / 2)0.25 + 0.04\sqrt{0.25}} = 1.0098
$$

$$
d = e^{(0.06 - 0.10 - 0.0016 / 2)0.25 - 0.04\sqrt{0.25}} = 0.9703
$$

The tree for the exchange rate is shown in Figure 21.11. The tree gives the value of the option as $0.0026.

# Trinomial Trees

Trinomial trees can be used as an alternative to binomial trees. The general form of the tree is as shown in Figure 21.12. Suppose that $p _ { u } , \; p _ { m } ,$ and $p _ { d }$ are the probabilities of up, middle, and down movements at each node and $\Delta t$ is the length of the time step. For an asset paying dividends at a rate $q ,$ parameter values that match the mean and standard deviation of changes in ln $S$ are

$$
u = e ^ { \sigma \sqrt { 3 \Delta t } } , \quad d = 1 / u
$$

$$
p _ { d } = - \sqrt { \frac { \Delta t } { 1 2 \sigma ^ { 2 } } } \left( r - q - \frac { \sigma ^ { 2 } } { 2 } \right) + \frac { 1 } { 6 } , \quad p _ { m } = \frac { 2 } { 3 } , \quad p _ { u } = \sqrt { \frac { \Delta t } { 1 2 \sigma ^ { 2 } } } \left( r - q - \frac { \sigma ^ { 2 } } { 2 } \right) + \frac { 1 } { 6 }
$$

Calculations for a trinomial tree are analogous to those for a binomial tree. We work from the end of the tree to the beginning. At each node we calculate the value of

![](../images/6ede67b7237f9365609ec418eae21a98069dafb939a64c0355cac794bd48fba2.png)
<!-- page 491 -->

exercising and the value of continuing. The value of continuing is

$$
e ^ { - r \Delta t } ( p _ { u } f _ { u } + p _ { m } f _ { m } + p _ { d } f _ { d } )
$$

where $f _ { u } , \; f _ { m }$ , and $f _ { d }$ are the values of the option at the subsequent up, middle, and down nodes, respectively. The trinomial tree approach proves to be equivalent to the explicit finite difference method, which will be described in Section 21.8.

Figlewski and Gao have proposed an enhancement of the trinomial tree method, which they call the adaptive mesh model. In this, a high-resolution (small-∆t) tree is grafted onto a low-resolution (large-∆t) tree.9 When valuing a regular American option, high resolution is most useful for the parts of the tree close to the strike price at the end of the life of the option.

# 21.5 TIME-DEPENDENT PARAMETERS

Up to now we have assumed that $r , \; q , \; r _ { f } ,$ and $\sigma$ are constants. In practice, they are usually assumed to be time dependent. The values of these variables between times t and $t + \Delta t$ are assumed to be equal to their forward values.10

To make $r$ and $q \; ( \mathrm { o r } \; r _ { f } )$ a function of time in a Cox–Ross–Rubinstein binomial tree, we set

½fðtÞgðtÞt ð21:11Þ

$$
a = e ^ { [ f ( t ) - g ( t ) ] \Delta t }
$$

for nodes at time $t ,$ where $f ( t )$ is the forward interest rate between times t and $t + \Delta t$ and $g ( t )$ is the forward value of $^ { 1 } q$ (or $r _ { f } )$ between these times. This does not change the geometry of the tree because $u$ and $\dot { d }$ do not depend on $^ { a . }$ The probabilities on the branches emanating from nodes at time $t$ are:11

$$
\begin{aligned}p = & \frac{e^{[f(t) - g(t)]\Delta t} - d}{u - d}, \\1 - p = & \frac{u - e^{[f(t) - g(t)]\Delta t}}{u - d}.\end{aligned}\tag{ð21:12Þ}
$$

The rest of the way that we use the tree is the same as before, except that when discounting between times t and $t + \Delta t$ we use $f ( t )$ .

Making the volatility, $\sigma ,$ a function of time in a binomial tree is more difficult. Suppose $\sigma ( t )$ is the volatility used to price an option with maturity t. One approach is to make the length of each time step inversely proportional to the average variance rate during the time step. The values of $\Gamma _ { u }$ and $d$ are then the same everywhere and the tree recombines. Define the $V = \sigma ( T ) ^ { 2 } T$ , where $T$ is the life of the tree, and define $t _ { i }$ as the en ith time step. For $N$ time steps, we choose $t _ { i }$ to satisfy $\dot { \sigma } ( t _ { i } ) ^ { 2 } t _ { i } = i V / \dot { N }$ $u = e ^ { \sqrt { V / N } }$ with $d = 1 / u$ . The parameter $p$ is defined in terms of $u ,   d ,   r ,$ and $q$ as for a constant volatility. This procedure can be combined with the procedure just mentioned for dealing
<!-- page 492 -->

Business Snapshot 21.1 Calculating Pi with Monte Carlo Simulation

Suppose the sides of the square in Figure 21.13 are one unit in length. Imagine that you fire darts randomly at the square and calculate the percentage that lie in the circle. What should you find? The square has an area of 1.0 and the circle has a radius o $\mathrm { ~ \textit ~ { ~ f ~ } ~ } 0 . 5$ The area of the circle is π times the radius squared or $\pi / 4 .$ . It follows that the proportion of darts that lie in the circle should be $\pi / 4 .$ We can estimate π by multiplying the proportion that lie in the circle by $4 .$  
We can use an Excel spreadsheet to simulate the dart throwing as illustrated in Table 21.1. We define both cell A1 and cell B1 as ¼RAND( ). A1 and B1 are random numbers between 0 and 1 and define how far to the right and how high up the dart lands in the square in Figure 21.13. We then define cell C1 as  
=IF((A1–0.5)^2+(B1–0.5)^2<0.5^2,4,0)  
This has the effect of setting C1 equal to 4 if the dart lies in the circle and 0 otherwise. Define the next 99 rows of the spreadsheet similarly to the first one. (This is a ‘‘select and drag’’ operation in Excel.) Define C102 as ¼AVERAGE(C1:C100) and C103 as ¼STDEV(C1:C100). C102 (which is 3.04 in Table 21.1) is an estimate of π calculated from 100 random trials. C103 is the standard deviation of our results and as we will see in Example 21.7 can be used to assess the accuracy of the estimate. Increasing the number of trials improves accuracy—but convergence to the correct value of 3.14159 is slow.

with nonconstant interest rates so that both interest rates and volatilities are timedependent.

# 21.6 MONTE CARLO SIMULATION

We now explain Monte Carlo simulation, a quite different approach for valuing derivatives from binomial trees. Business Snapshot 21.1 illustrates the random sampling idea underlying Monte Carlo simulation by showing how a simple Excel program can be constructed to estimate π.

When used to value an option, Monte Carlo simulation uses the risk-neutral valuation result. We sample paths to obtain the expected payoff in a risk-neutral world

Figure 21.13 Calculation of π by throwing darts.

![](../images/3e8076e37e60a4d9e9598ac292f2b8a0f242e084756b04574aef65ca83d7183d.png)
<!-- page 493 -->

Table 21.1 Sample spreadsheet calculations in Business Snapshot 21.1.

<table><tr><td></td><td>A</td><td>B</td><td>C</td></tr><tr><td>1</td><td>0.207</td><td>0.690</td><td>4</td></tr><tr><td>2</td><td>0.271</td><td>0.520</td><td>4</td></tr><tr><td>3</td><td>0.007</td><td rowspan="2">0.221 ..</td><td>0</td></tr><tr><td>..</td><td>..</td><td>..</td></tr><tr><td>100</td><td>0.198</td><td>0.403</td><td>4</td></tr><tr><td>101</td><td></td><td></td><td></td></tr><tr><td>102</td><td></td><td>Mean:</td><td>3.04</td></tr><tr><td>103</td><td></td><td>$\mathbf { S D } \colon$</td><td>1.69</td></tr></table>

and then discount this payoff at the risk-free rate. Consider a derivative dependent on a single market variable S that provides a payoff at time T. Assuming that interest rates are constant, we can value the derivative as follows:

1. Sample a random path for S in a risk-neutral world.

2. Calculate the payoff from the derivative.

3. Repeat steps 1 and 2 to get many sample values of the payoff from the derivative in a risk-neutral world.

4. Calculate the mean of the sample payoffs to get an estimate of the expected payoff in a risk-neutral world.

5. Discount this expected payoff at the risk-free rate to get an estimate of the value of the derivative.

This is illustrated by the Monte Carlo worksheet in DerivaGem 3.00.

Suppose that the process followed by the underlying market variable in a risk-neutral world is

S dz ð21:13Þ

$$
d S = \hat { \mu } S   d t + \sigma S   d z
$$

where dz is a Wiener process, $\hat { \mu }$ is the expected return in a risk-neutral world, and $\sigma$ is the volatility. $\mid ^ { 1 2 }$ To simulate the path followed by $S ,$ we can divide the life of the derivative into N short intervals of length $\Delta t$ and approximate equation (21.13) as

t p ð21:14Þ

$$
\mathbf { \mathit { S } } ( t + \Delta t ) - \mathbf { \mathit { S } } ( t ) = \hat { \mu } \mathbf { \mathit { S } } ( t )   \Delta t + \sigma \mathbf { \mathit { S } } ( t ) \epsilon \sqrt { \Delta t }
$$

where SðtÞ denotes the value of S at time $t , \epsilon$ is a random sample from a normal distribution with mean zero and standard deviation of 1.0. This enables the value of S at time $\Delta t$ to be calculated from the initial value of $S ,$ the value at time $2   \Delta t$ to be calculated from the value at time $\Delta t ,$ , and so on. An illustration of the procedure is in Section 14.3. One simulation trial involves constructing a complete path for S using N random samples from a normal distribution.
<!-- page 494 -->

In practice, it is usually more accurate to simulate ln S rather than S. From Itoˆ ’s lemma the process followed by ln S is

$$
d \ln S = \left( \hat { \mu } - \frac { \sigma ^ { 2 } } { 2 } \right) d t + \sigma   d z .\tag{ð21:15Þ}
$$

so that

$$
\ln S ( t + \Delta t ) - \ln S ( t ) = \left( \hat { \mu } - \frac { \sigma ^ { 2 } } { 2 } \right) \Delta t + \sigma \epsilon \sqrt { \Delta t } .
$$

or equivalently

$$
S ( t + \Delta t ) = S ( t ) \exp \left[ \left( \hat { \mu } - \frac { \sigma ^ { 2 } } { 2 } \right) \Delta t + \sigma \epsilon \sqrt { \Delta t } \right]\tag{ð21:16Þ}
$$

This equation is used to construct a path for S.

Working with ln S rather than S gives more accuracy. Also, if $\hat { \mu }$ and $\sigma$ are constant, then

$$
\ln S(T)-\ln S(0)=\left(\hat{\mu}-\frac{\sigma^{2}}{2}\right)T+\sigma\epsilon\sqrt{T}
$$

is true for all $T . ^ { 1 3 }$ It follows that

$$
S ( T ) = S ( 0 ) \exp \left[ \left( \hat { \mu } - \frac { \sigma ^ { 2 } } { 2 } \right) T + \sigma \epsilon \sqrt { T } \right]\tag{ð21:17Þ}
$$

This equation can be used to value derivatives that provide a nonstandard payoff at time T. As shown in Business Snapshot 21.2, it can also be used to check the Black– Scholes–Merton formulas.

The key advantage of Monte Carlo simulation is that it can be used when the payoff depends on the path followed by the underlying variable S as well as when it depends only on the final value of S. (For example, it can be used when payoffs depend on the average value of S between time 0 and time T.) Payoffs can occur at several times during the life of the derivative rather than all at the end. Any stochastic process for S can be accommodated. As will be shown shortly, the procedure can also be extended to accommodate situations where the payoff from the derivative depends on several underlying market variables. The drawbacks of Monte Carlo simulation are that it is computationally very time consuming and cannot easily handle situations where there are early exercise opportunities.14

# Derivatives Dependent on More than One Market Variable

We discussed correlated stochastic processes in Section 14.5. Consider the situation where the payoff from a derivative depends on n variables $\theta_{i} \left( 1 \leqslant i \leqslant n \right)$ . Define $s _ { i }$ as the volatility of $[ \theta _ { i } , \hat { m } _ { i }$ as the expected growth rate of $\left\{ \theta _ { i } \right.$ in a risk-neutral world, and $\rho _ { i k }$ as the correlation between the Wiener processes driving $\theta _ { i }$ and $\theta _ { k } . ^ { 1 5 } \mathrm { A s }$ in the single-variable case, the life of the derivative must be divided into $N$ subintervals of length $\Delta t .$ The
<!-- page 495 -->

# Business Snapshot 21.2 Checking Black–Scholes–Merton in Excel

The Black–Scholes–Merton formula for a European call option can be checked by using a binomial tree with a very large number of time steps. An alternative way of checking it is to use Monte Carlo simulation. Table 21.2 shows a spreadsheet that can be constructed. The cells C2, D2, E2, F2, and G2 contain $S _ { 0 } , K , r , \sigma ,$ , and $T ,$ respectively. Cells D4, E4, and F4 calculate $d _ { 1 } ,   d _ { 2 } ,$ and the Black–Scholes–Merton price, respectively. (The Black–Scholes–Merton price is 4.817 in the sample spreadsheet.)

NORMSINV is the inverse cumulative function for the standard normal distribution. It follows that NORMSINV(RAND())gives a random sample from a standard normal distribution. We set cell A1 as

$$
{ = } \mathsf { S C S 2 ^ { * } E X P ( ( S E S 2 { - } S F S 2 ^ { * } S F S 2 / 2 ) ^ { * } S G S 2 { + } S F S 2 ^ { * } N O R M S I N V ( R A N D ( \delta ) ) ^ { * } S Q R T ( S G S 2 ) ) }
$$

This corresponds to equation (21.17) and is a random sample from the set of all stock prices at time T. We set cell B1 as

$$
\mathrm{EXP(-SES2*SGS2)*MAX(A1-SDS2,0)}
$$

This is the present value of the payoff from a call option. We define the next 999 rows of the spreadsheet similarly to the first one. (This is a ‘‘select and drag’’ operation in Excel.) Define B1002 as AVERAGE(B1:B1000), which is 4.98 in the sample spreadsheet. This is an estimate of the value of the option and should be not too far from the Black–Scholes–Merton price. B1003 is defined as STDEV(B1:B1000). As we shall see in Example 21.8, it can be used to assess the accuracy of the estimate.

discrete version of the process for $\theta _ { i }$ is then

$$
\theta _ { i } ( t + \Delta t ) - \theta _ { i } ( t ) = \hat { m } _ { i } \theta _ { i } ( t )   \Delta t + s _ { i } \theta _ { i } ( t ) \epsilon _ { i } \sqrt { \Delta t }\tag{ð21:18Þ}
$$

where $\epsilon _ { i }$ is a random sample from a standard normal distribution. The coefficient of correlation between $\epsilon _ { i }$ and $\epsilon _ { k }$ is $\rho_{ik} \; (1 \leqslant i; k \leqslant n)$ . One simulation trial involves obtaining N samples of the $\epsilon _ { i } ( 1 \leqslant i \leqslant n )$ from a multivariate standardized normal distribution. These are substituted into equation (21.18) to produce simulated paths for each $\theta _ { i } ,$ , thereby enabling a sample value for the derivative to be calculated.

Table 21.2 Monte Carlo simulation to check Black–Scholes–Merton.

<table><tr><td></td><td>A</td><td>$B$</td><td>C</td><td>D</td><td>$E$</td><td>F</td><td>$G$</td></tr><tr><td>1</td><td>45.95</td><td>0</td><td>$S _ { 0 }$</td><td>K</td><td>r</td><td>-</td><td>T</td></tr><tr><td>2</td><td>54.49</td><td>4.38</td><td>50</td><td>50</td><td>0.05</td><td>0.3</td><td>0.5</td></tr><tr><td>3</td><td>50.09</td><td>0.09</td><td></td><td>d1</td><td>$d _ { 2 }$</td><td>BSM price</td><td></td></tr><tr><td>4</td><td>47.46</td><td>0</td><td></td><td>0.2239</td><td>0.0118</td><td>4.817</td><td></td></tr><tr><td>5</td><td>44.93</td><td>0</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>.</td><td>.</td><td>.</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>1000</td><td>68.27</td><td>17.82</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>1001</td><td></td><td></td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>1002</td><td>Mean:</td><td>4.98</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>1003</td><td>SD:</td><td>7.68</td><td></td><td></td><td></td><td></td><td></td></tr></table>
<!-- page 496 -->

# Generating the Random Samples from Normal Distributions

The instruction ¼NORMSINV(RAND( )) in Excel can be used to generate a random sample from a standard normal distribution, as in Business Snapshot 21.2. When two correlated samples $\epsilon _ { 1 }$ and $\epsilon _ { 2 }$ from standard normal distributions are required, an appropriate procedure is as follows. Independent samples $x _ { 1 }$ and $x _ { 2 }$ from a univariate standardized normal distribution are obtained as just described. The required samples $\epsilon _ { 1 }$ and $\epsilon _ { 2 }$ are then calculated as follows:

$$
\begin{aligned}\epsilon_{1} &= x_{1} \\\epsilon_{2} &= \rho x_{1} + x_{2} \sqrt{1 - \rho^{2}}\end{aligned}
$$

where $\rho$ is the coefficient of correlation.

More generally, consider the situation where we require $n$ correlated samples from normal distributions with the correlation between sample i and sample $j$ being $\rho _ { i j }$ . We first sample $n$ independent variables $x_{i} \ (1 \leqslant i \leqslant n) ;$ , from univariate standardized normal distributions. The required samples, $\epsilon _ { i } ( 1 \leqslant i \leqslant n )$ , are then defined as follows:

$$
\left. \begin{array} { l } { \epsilon _ { 1 } = \alpha _ { 1 1 } x _ { 1 } } \\ { \epsilon _ { 2 } = \alpha _ { 2 1 } x _ { 1 } + \alpha _ { 2 2 } x _ { 2 } } \\ { \epsilon _ { 3 } = \alpha _ { 3 1 } x _ { 1 } + \alpha _ { 3 2 } x _ { 2 } + \alpha _ { 3 3 } x _ { 3 } } \end{array} \right\} .\tag{ð21:19Þ}
$$

and so on. We choose the coefficients $\alpha _ { i j }$ so that the correlations and variances are correct. This can be done step by step as follows. Set $\alpha _ { 1 1 } = 1 ;$ choose $\alpha _ { 2 1 }$ so that $\alpha_{21} \alpha_{11} = \rho_{21};$ ; choose $\alpha _ { 2 2 }$ so that $\alpha _ { 2 1 } ^ { 2 } + \alpha _ { 2 2 } ^ { 2 } = 1 ;$ choose $\alpha _ { 3 1 }$ so that $\alpha_{31} \alpha_{11} = \rho_{31};$ choose $\alpha _ { 3 2 }$ so that $\alpha_{31}\alpha_{21} + \alpha_{32}\alpha_{22} = \rho_{32};$ choose $\alpha _ { 3 3 }$ so that $\alpha _ { 3 1 } ^ { 2 } + \alpha _ { 3 2 } ^ { 2 } + \alpha _ { 3 3 } ^ { 2 } = 1 ;$ and so on.16 This procedure is known as the Cholesky decomposition.

# Number of Trials

The accuracy of the result given by Monte Carlo simulation depends on the number of trials. It is usual to calculate the standard deviation as well as the mean of the discounted payoffs given by the simulation trials. Denote the mean by $\mu$ and the standard deviation by $\omega .$ The variable $\mu$ is the simulation’s estimate of the value of the derivative. The standard error of the estimate is

$$
\frac { \omega } { \sqrt { M } }
$$

ffiffiffiffiffi

where M is the number of trials. A 95% confidence interval for the price $f$ of the derivative is therefore given by

$$
\mu - \frac { 1 . 9 6 \omega } { \sqrt { M } } < f < \mu + \frac { 1 . 9 6 \omega } { \sqrt { M } }
$$

ffiffiffiffiffi

ffiffiffiffiffi

This shows that uncertainty about the value of the derivative is inversely proportional to the square root of the number of trials. To double the accuracy of a simulation, we
<!-- page 497 -->

must quadruple the number of trials; to increase the accuracy by a factor of 10, the number of trials must increase by a factor of 100; and so on.

# Example 21.7

In Table 21.1, π is calculated as the average of 100 numbers. The standard deviation of the numbers is 1.69. In thisthestandarderroroftheestimateis $\omega = 1 . 6 9$ and $M = 1 0 0 ,$ , so that $1.69 \dot{/} \sqrt{100} = 0.169$ . The spreadsheet therefore gives a 95% confidence interval for $\pi$ as $( 3 . 0 4 - 1 . 9 6 \times 0 . 1 6 9 )$ to $( 3 . 0 4 + 1 . 9 6 \times 0 . 1 6 9 )$ or 2.71 to 3.37. (The correct value of 3.14159 lies within this confidence interval.)

# Example 21.8

In Table 21.2, the value of the option is calculated as the average of 1000 numand $M = 1 0 0 0 .$ standard deviation of the numbers is 7.6.Thestandarderroroftheestimateis $7.68 / \sqrt{1000} = \stackrel{\cdot}{0.24}$ $\omega = 7 . 6$ . The8 spreadsheet therefore gives a 95% confidence interval for the option value as $\left( \dot{4}.98 - 1.96 \times 0.24 \right)  to  \left( 4.98 + 1.96 \times 0.24 \right)$ , or 4.51 to 5.45. (The Black–Scholes– Merton price, 4.817, lies within this confidence interval.)

# Sampling through a Tree

Instead of implementing Monte Carlo simulation by randomly sampling from the stochastic process for an underlying variable, we can use an N-step binomial tree and sample from the $2 ^ { N }$ paths that are possible. Suppose we have a binomial tree where the probability of an ‘‘up’’ movement is 0.6. The procedure for sampling a random path through the tree is as follows. At each node, we sample a random number between 0 and 1. If the number is less than 0.4, we take the down branch. If it is greater than 0.4, we take the up branch. Once we have a complete path from the initial node to the end of the tree, we can calculate a payoff. This completes the first trial. A similar procedure is used to complete more trials. The mean of the payoffs is discounted at the risk-free rate to get an estimate of the value of the derivative.17

# Example 21.9

Suppose that the tree in Figure 21.3 is used to value an option that pays off max $( S _ { \mathrm { a v e } } - 5 0 , 0 )$ , where $S _ { \mathrm { a v e } }$ is the average stock price during the 5 months (with the first and last stock price being included in the average). This is known as an Asian option. When ten simulation trials are used one possible result is shown in Table 21.3. The value of the option is calculated as the average payoff discounted at the risk-free rate. In this case, the average payoff is $7.08 and the risk-free rate is $1 0 \%$ and so the calculated value is $7.08e^{-0.1 \times 5 / 12} = 6.79$ . (This illustrates the methodology. In practice, we would have to use more time steps on the tree and many more simulation trials to get an accurate answer.)

# Calculating the Greek Letters

The Greek letters discussed in Chapter 19 can be calculated using Monte Carlo simulation. Suppose that we are interested in the partial derivative of f with respect
<!-- page 498 -->

Table 21.3 Monte Carlo simulation to value Asian option from the tree in Figure 21.3. Payoff is amount by which average stock price exceeds $50. U ¼ up movement; D ¼ down movement.

<table><tbody><tr><td>Trial</td><td>Path</td><td>Average stock price</td><td>Option payoff</td></tr><tr><td>1</td><td>UUUUD</td><td>64.98</td><td>14.98</td></tr><tr><td>2</td><td>UUUDD</td><td>59.82</td><td>9.82</td></tr><tr><td>3</td><td>DDDUU</td><td>42.31</td><td>0.00</td></tr><tr><td>4</td><td>UUUUU</td><td>68.04</td><td>18.04</td></tr><tr><td>5</td><td>UUDDU</td><td>55.22</td><td>5.22</td></tr><tr><td>6</td><td>UDUUD</td><td>55.22</td><td>5.22</td></tr><tr><td>7</td><td>DDUDD</td><td>42.31</td><td>0.00</td></tr><tr><td>8</td><td>UUDDU</td><td>55.22</td><td>5.22</td></tr><tr><td>9</td><td>UUUDU</td><td>62.25</td><td>12.25</td></tr><tr><td>10</td><td>DDUUD</td><td>45.56</td><td>0.00</td></tr><tr><td>Average</td><td></td><td></td><td>7.08</td></tr></tbody></table>

to $x ,$ where $f$ is the value of the derivative and $x$ is the value of an underlying variable or a parameter. First, Monte Carlo simulation is used in the usual way to calculate an estimate $\hat { f }$ for the value of the derivative. A small increase $\Delta x$ is then made in the value of $x ,$ and a new value for the derivative, $\hat { f } ^ { * }$ , is calculated in the same way as $\hat { f } .$ An estimate for the hedge parameter is given by

$$
\frac { | \hat { f } ^ { * } - \hat { f } | } { \Delta x }
$$

In order to minimize the standard error of the estimate, the number of time intervals, $N ,$ , the random samples that are used, and the number of trials, $M ,$ , should be the same for calculating both $\hat { f }$ and $\hat { f } ^ { * }$ .

# Applications

Monte Carlo simulation tends to be numerically more efficient than other procedures when there are three or more stochastic variables. This is because the time taken to carry out a Monte Carlo simulation increases approximately linearly with the number of variables, whereas the time taken for most other procedures increases exponentially with the number of variables. One advantage of Monte Carlo simulation is that it can provide a standard error for the estimates that it makes. Another is that it is an approach that can accommodate complex payoffs and complex stochastic processes. Also, it can be used when the payoff depends on some function of the whole path followed by a variable, not just its terminal value.

# 21.7 VARIANCE REDUCTION PROCEDURES

If the stochastic processes for the variables underlying a derivative are simulated as indicated in equations (21.13) to (21.18), a very large number of trials is usually
<!-- page 499 -->

necessary to estimate the value of the derivative with reasonable accuracy. This is very expensive in terms of computation time. In this section, we examine a number of variance reduction procedures that can lead to dramatic savings in computation time.

# Antithetic Variable Technique

In the antithetic variable technique, a simulation trial involves calculating two values of the derivative. The first value $f _ { 1 }$ is calculated in the usual way; the second value $f _ { 2 }$ is calculated by changing the sign of all the random samples from standard normal distributions. (If $\cdot _ { \epsilon }$ is a sample used to calculate $f _ { 1 } ,$ then -€ is the corresponding sample used to calculate $f _ { 2 } . )$ The sample value of the derivative calculated from a simulation trial is the average of $f _ { 1 }$ and $f _ { 2 } .$ . This works well because when one value is above the true value, the other tends to be below, and vice versa.

Denote $\bar { f }$ as the average of $f _ { 1 }$ and $f _ { 2 } ;$ :

$$
\bar { f }   =   \frac { f _ { 1 } + f _ { 2 } } { 2 }
$$

The final estimate of the value of the derivative is the average of the ${ \bar { f } } ^ { \prime } { \mathrm { s } } .$ . If $\bar { \omega }$ is the standard deviation of the ${ \bar { f } } ^ { \prime } \mathrm { s }$ , and M is the number of simulation trials (i.e., the number of pairs of values calculated), then the standard error of the estimate is

$$
\bar { \omega } / \sqrt { M }
$$

This is usually much less than the standard error calculated using 2M random trials.

# Control Variate Technique

We have already given one example of the control variate technique in connection with the use of trees to value American options (see Section 21.3). The control variate technique is applicable when there are two similar derivatives, A and B. Derivative A is the one being valued; derivative B is similar to derivative $\mathbf { A }$ and has an analytic solution available. Two simulations using the same random number streams and the same ∆t are carried out in parallel. The first is used to obtain an estimate $f _ { A } ^ { * }$ of the value of $\mathbf { A } ;$ the second is used to obtain an estimate $f _ { B } ^ { * } ,$ , of the value of B. A better estimate $f _ { A }$ of the value of A is then obtained using the formula

$$
f _ { A } = f _ { A } ^ { * } - f _ { B } ^ { * } + f _ { B }
$$

B þ fB ð21:20Þ

where $f _ { B }$ is the known true value of B calculated analytically. Hull and White provide an example of the use of the control variate technique when evaluating the effect of stochastic volatility on the price of a European call option.18 In this case, A is the option assuming stochastic volatility and B is the option assuming constant volatility.

# Importance Sampling

Importance sampling is best explained with an example. Suppose that we wish to calculate the price of a deep-out-of-the-money European call option with strike
<!-- page 500 -->

price K and maturity T. If we sample values for the underlying asset price at time T in the usual way, most of the paths will lead to zero payoff. This is a waste of computation time because the zero-payoff paths contribute very little to the determination of the value of the option. We therefore try to choose only important paths, that is, paths where the stock price is above K at maturity.

Suppose $F$ is the unconditional probability distribution function for the stock price at time $T$ and $q ,$ the probability of the stock price being greater than K at maturity, is known analytically. Then $G = F / q$ is the probability distribution of the stock price conditional on the stock price being greater than $K .$ To implement importance sampling, we sample from $G$ rather than $F .$ The estimate of the value of the option is the average discounted payoff multiplied by $q .$

# Stratified Sampling

Sampling representative values rather than random values from a probability distribution usually gives more accuracy. Stratified sampling is a way of doing this. Suppose we wish to take 1000 samples from a probability distribution. We would divide the distribution into 1000 equally likely intervals and choose a representative value (typically the mean or median) for each interval.

In the case of a standard normal distribution when there are n intervals, we can calculate the representative value for the ith interval as

$$
N ^ { - 1 } { \binom { i - 0 . 5 } { n } }
$$

where $N ^ { - 1 }$ is the inverse cumulative normal distribution. For example, when $n = 4$ the representative values corresponding to the four intervals are $N ^ { - 1 } ( \stackrel { 1 } { 0 . 1 2 5 } ) , \; N ^ { - 1 } ( 0 . 3 7 5 ) ,$ , $\stackrel { \bullet } { N } ^ { - 1 } ( 0 . 6 2 5 ) , \; N ^ { - 1 } ( 0 . 8 7 5 )$ . The function $N ^ { - 1 }$ can be calculated using the NORMSINV function in Excel.

# Moment Matching

Moment matching involves adjusting the samples taken from a standardized normal distribution so that the first, second, and possibly higher moments are matched. Suppose that we sample from a normal distribution with mean $0$ and standard deviation 1 to calculate the change in the value of a particular variable over a particular time period. Suppose that the samples are $\epsilon _ { i } \quad ( 1 \leqslant i \leqslant n )$ . To match the first two moments, we calculate the mean of the samples, $m ,$ , and the standard deviation of the samples, s. We then define adjusted samples $\epsilon_{i}^{*} (1 \leqslant i \leqslant n)$ as

$$
\epsilon _ { i } ^ { * } = \frac { \epsilon _ { i } - m } { s }
$$

These adjusted samples have the correct mean of 0 and the correct standard deviation of 1.0. We use the adjusted samples for all calculations.

Moment matching saves computation time, but can lead to memory problems because every number sampled must be stored until the end of the simulation. Moment matching is sometimes termed quadratic resampling. It is often used in conjunction with the antithetic variable technique. Because the latter automatically matches all odd
<!-- page 501 -->

moments, the goal of moment matching then becomes that of matching the second moment and, possibly, the fourth moment.

# Using Quasi-Random Sequences

A quasi-random sequence (also called a low-discrepancy sequence) is a sequence of representative samples from a probability distribution.19 Descriptions of the use of quasi-random sequences appear in Brotherton-Ratcliffe, and Press et $a l . ^ { 2 0 }$ Quasi-random sequences can have the desiraestimatebeingproportionalto $1 / \bar { M }$ roperty thatratherthan $1 / { \sqrt { M } } ,$ ead to the standard error of an,whereMisthesamplesize.

Quasi-randomsamplingiss rtostratifie ling.Theobjectiveistosample representative values for the underlying variables. In stratified sampling, it is assumed that we know in advance how many samples will be taken. A quasi-random sampling procedure is more flexible. The samples are taken in such a way that we are always ‘‘filling in’’ gaps between existing samples. At each stage of the simulation, the sampled points are roughly evenly spaced throughout the probability space.

Figure 21.14 shows points generated in two dimensions using a procedure by Sobol’.21 It can be seen that successive points do tend to fill in the gaps left by previous points.

# 21.8 FINITE DIFFERENCE METHODS

Finite difference methods value a derivative by solving the differential equation that the derivative satisfies. The differential equation is converted into a set of difference equations, and the difference equations are solved iteratively.

To illustrate the approach, we consider how it might be used to value an American put option on a stock paying a dividend yield of $q .$ The differential equation that the option must satisfy is, from equation (17.6),

$$
\frac { \partial f } { \partial t } + ( r - q ) S \frac { \partial f } { \partial S } + \frac { 1 } { 2 } \sigma ^ { 2 } S ^ { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } = r f ,\tag{ð21:21Þ}
$$

Suppose that the life of the option is $T .$ . We divide this into N equally spaced intervals of length $\Delta t = T / N$ . A total of $N + 1$ times are therefore considered

$$
0 , \quad \Delta t , \quad 2 \quad \Delta t , \quad \ldots , \quad T
$$

Suppose that $S _ { \mathrm { m a x } }$ is a stock price sufficiently high that, when it is reached, the put has virtually no value. We define $\Delta S = \dot { S _ { \mathrm { m a x } } } / \dot { M }$ and consider a total of $M + 1$ equally spaced stock prices:

$$
0 , \quad \Delta S , \quad 2   \Delta S , \quad \ldots , \quad S _ { \mathrm { m a x } }
$$

The level $S _ { \mathrm { m a x } }$ is chosen so that one of these is the current stock price.
<!-- page 502 -->

Figure 21.14 First 1,024 points of a Sobol’ sequence.

![](../images/d3e1343ffa4bf5aaa375f6a625d636f2723befbec6dbdbdc9c7fa9ebfb86f6e1.png)

![](../images/4494068ff3ff34441badbbe4f174ebebf868b57f3f50e98554f7e30e7d234584.png)

![](../images/08c8ba1bd6b0b7cca1bade7f788e2e37061662116f85e4e413800485f1643b4d.png)

![](../images/42355bb09e432becdbc9555c110cfafc031dec79e127aca362fea3b382f89771.png)

The time points and stock price points define a grid consisting of a total of $( M + 1 ) ( N + 1 )$ points, as shown in Figure 21.15. We define the $( i , j )$ point on the grid as the point that corresponds to time $i   \Delta t$ and stock price $j   \Delta S$ . We will use the variable $f _ { i , j }$ to denote the value of the option at the $( i , j )$ point.

# Implicit Finite Difference Method

For an interior point ði; jÞ on the grid, @f=@S can be approximated as

$$
\frac { \partial f } { \partial S }   =   \frac { f _ { i , j + 1 } - f _ { i , j } } { \Delta S }
$$

or as

S ð21:22Þ S ð21:23Þ

$$
\frac { \partial f } { \partial S }   =   \frac { f _ { i , j } - f _ { i , j - 1 } } { \Delta S }
$$

Equation (21.22) is known as the forward difference approximation; equation (21.23) is known as the backward difference approximation. We use a more symmetrical
<!-- page 503 -->

approximation by averaging the two:

$$
\frac { \partial f } { \partial S }   =   \frac { f _ { i , j + 1 } - f _ { i , j - 1 } } { 2   \Delta S }\tag{ð21:24Þ}
$$

For $\partial f / \partial t ,$ , we will use a forward difference approximation so that the value at time $i   \Delta t$ is related to the value at time $( i + 1 )   \Delta t$ :

$$
\frac { \partial f } { \partial t }   =   \frac { f _ { i + 1 , j } - f _ { i , j } } { \Delta t }
$$

t ð21:25Þ

Consider next $\partial ^ { 2 } f / d S ^ { 2 }$ . The backward difference approximation for $\partial f / \partial S$ at the $( i , j )$ point is given by equation (21.23). The backward difference at the ði; j þ 1Þ point is

$$
\frac { f _ { i , j + 1 } - f _ { i , j } } { \Delta S }
$$

Hence a finite difference approximation for $\partial ^ { 2 } f / \partial S ^ { 2 }$ at the $( i , j )$ point is

or

$$
\begin{aligned}\frac{\partial^{2} f}{\partial S^{2}} = & \left( \frac{f_{i, j+1} - f_{i, j}}{\Delta S} - \frac{f_{i, j} - f_{i, j-1}}{\Delta S} \right) \Bigg/ \Delta S \\& \frac{\partial^{2} f}{\partial S^{2}} = \frac{f_{i, j+1} + f_{i, j-1} - 2 f_{i, j}}{\Delta S^{2}}\end{aligned}\tag{ð21:26Þ}
$$

Figure 21.15 Grid for finite difference approach.

![](../images/86f16c462c1b68cc19ec4962ba5c21c97b6b2842435be783bf9c7999cfe3b100.png)
<!-- page 504 -->

Substituting equations (21.24), (21.25), and (21.26) into the differential equation (21.21) and noting that $S = j   \Delta S$ gives

$$
\frac { f _ { i + 1 , j } - f _ { i , j } } { \Delta t } + ( r - q ) j   \Delta S \frac { f _ { i , j + 1 } - f _ { i , j - 1 } } { 2   \Delta S } + \frac { _ 1 } { ^ 2 } \sigma ^ { 2 } j ^ { 2 } \Delta S ^ { 2 }   \frac { f _ { i , j + 1 } + f _ { i , j - 1 } - 2 f _ { i , j } } { \Delta S ^ { 2 } } = r f _ { i , j }
$$

for $j = 1 , 2 , \ldots , M - 1$ and $i = 0 , 1 , \ldots , N - 1$ . Rearranging terms, we obtain

where

$$
\begin{array} { r l } & { a _ { j } f _ { i , j - 1 } + b _ { j } f _ { i , j } + c _ { j } f _ { i , j + 1 } = f _ { i + 1 , j } , } \\ & { \quad a _ { j } = \frac { 1 } { 2 } ( r - q ) j   \Delta t - \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t } \\ & { \quad b _ { j } = 1 + \sigma ^ { 2 } j ^ { 2 } \Delta t + r   \Delta t } \\ & { \quad c _ { j } = - \frac { 1 } { 2 } ( r - q ) j   \Delta t - \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t } \end{array}\tag{ð21:27Þ}
$$

The value of the put at time T is max $\mathrm { k } ( K - S _ { T } ,   0 )$ , where $S _ { T }$ is the stock price at time $T .$ Hence,

$$
f _ { N , j } = \operatorname* { m a x } ( K - j   \Delta S ,   0 ) , \quad j = 0 , 1 , \ldots , M\tag{ð21:28Þ}
$$

The value of the put option when the stock price is zero is K. Hence,

$$
f _ { i , 0 } = K , \quad i = 0 , 1 , \ldots , N\tag{ð21:29Þ}
$$

We assume that the put option is worth zero when $S = S _ { \mathrm { m a x } } ,$ , so that

$$
f _ { i , M } = 0 , \quad i = 0 , 1 , \ldots , N\tag{ð21:30Þ}
$$

Equations (21.28), (21.29), and (21.30) define the value of the put option along the three edges of the grid in Figure 21.15, where $S = 0 ,   S = S _ { \operatorname* { m a x } }$ , and $t = T .$ It remains to use equation (21.27) to arrive at the value of f at all other points. First the points corresponding to time $T - \Delta t$ are tackled. Equation (21.27) with $i = N - 1$ gives

$$
a _ { j }   f _ { N - 1 , j - 1 } + b _ { j }   f _ { N - 1 , j } + c _ { j }   f _ { N - 1 , j + 1 } = f _ { N , j }\tag{ð21:31Þ}
$$

for $j = 1 , 2 , \ldots , M - 1$ . The right-hand sides of these equations are known from equation (21.28). Furthermore, from equations (21.29) and (21.30),

$$
f _ { N - 1 , 0 } = K
$$

ð21:32Þ $f _ { N - 1 , M } = 0$ ð21:33Þ

Equations (21.31) are therefore $M - 1$ simultaneous equations that can be solved for the $M - 1$ unknowns: $f _ { N - 1 , 1 } , \; f _ { N - 1 , 2 } , \ldots , \; { f _ { N - 1 , M - 1 } } . ^ { 2 2 }$ After this has been done, each value
<!-- page 505 -->

of $f _ { N - 1 , j }$ is compared with $K - j   \Delta S .$ If $f _ { N - 1 , j } < K - j   \Delta S ,$ , early exercise at time $T - \Delta t$ is optimal and $f _ { N - 1 , j }$ is set equal to $\stackrel { \leftrightarrow } { K - j } \Delta S .$ . The nodes corresponding to time $T - 2   \Delta t$ are handled in a similar way, and so on. Eventually, $f _ { 0 , 1 } , \; f _ { 0 , 2 } , \; f _ { 0 , 3 } , \ldots ,$ $f _ { 0 , M - 1 }$ are obtained. One of these is the option price of interest.

The control variate technique can be used in conjunction with finite difference methods. The same grid is used to value an option similar to the one under consideration but for which an analytic valuation is available. Equation (21.20) is then used.

# Example 21.10

Table 21.4 shows the result of using the implicit finite difference method as just described for pricing the American put option in Example 21.1. Values of 20, 10, and 5 were chosen for M, N, and ∆S, respectively. Thus, the option price is evaluated at $5 stock price intervals between $0 and $100 and at half-month time intervals throughout the life of the option. The option price given by the grid is $4.07. The same grid gives the price of the corresponding European option as $3.91. The true European price given by the Black–Scholes–Merton formula is $4.08. The control variate estimate of the American price is therefore

$$
4.07+(4.08-3.91)=\$4.24
$$

# Explicit Finite Difference Method

The implicit finite difference method has the advantage of being very robust. It always converges to the solution of the differential equation as ∆S and ∆t approach $\mathtt { z e r o . } ^ { 2 3 }$ One of the disadvantages of the implicit finite difference method is that $M - 1$ simultaneous equations have to be solved in order to calculate the $f _ { i , j }$ from the $f _ { i + 1 , j } .$ The method can be simplified if the values of $\partial f / \partial S$ and $\partial ^ { 2 } f / \partial S ^ { 2 }$ at point $( i , j )$ on the grid are assumed to be the same as at point ði þ 1; jÞ. Equations (21.24) and (21.26) then become

$$
\frac { \partial f } { \partial S } = \frac { f _ { i + 1 , j + 1 } - f _ { i + 1 , j - 1 } } { 2   \Delta S }
$$

$$
\frac{\partial^{2} f}{\partial S^{2}} = \frac{f_{i+1,j+1} + f_{i+1,j-1} - 2f_{i+1,j}}{\Delta S^{2}}
$$

The difference equation is

$$
\begin{aligned}\frac{f_{i+1,j}-f_{i,j}}{\Delta t}+\left(r-q\right)j\Delta S\ \frac{f_{i+1,j+1}-f_{i+1,j-1}}{2\Delta S} \\+\frac{1}{2}\sigma^{2}j^{2}\Delta S^{2}\ \frac{f_{i+1,j+1}+f_{i+1,j-1}-2f_{i+1,j}}{\Delta S^{2}}=rf_{i,j}.\end{aligned}
$$

or

$$
f _ { i , j } = a _ { j } ^ { * } \; f _ { i + 1 , j - 1 } + b _ { j } ^ { * } \; f _ { i + 1 , j } + c _ { j } ^ { * } \; f _ { i + 1 , j + 1 }\tag{ð21:34Þ}
$$
<!-- page 506 -->

Table 21.4 Grid to value American option in Example 21.1 using implicit finite difference methods.

Time to maturity (months)

<table><tr><td>Stock price (dollars) 5</td><td>4.5</td><td>4</td><td>1 ll 3.5</td><td>nic lo m 3</td><td>tiiiirtiy 2.5</td><td>2</td><td>1.5</td><td>1</td><td>0.5</td><td>0</td></tr><tr><td>100 0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>95 0.02</td><td>0.02</td><td>0.01</td><td>0.01</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>90 0.05</td><td>0.04</td><td>0.03</td><td>0.02</td><td>0.01</td><td>0.01</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>85 0.09</td><td>0.07</td><td>0.05</td><td>0.03</td><td>0.02</td><td>0.01</td><td>0.01</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>80 0.16</td><td>0.12</td><td>0.09</td><td>0.07</td><td>0.04</td><td>0.03</td><td>0.02</td><td>0.01</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>75 0.27</td><td>0.22</td><td>0.17</td><td>0.13</td><td>0.09</td><td>0.06</td><td>0.03</td><td>0.02</td><td>0.01</td><td>0.00</td><td>0.00</td></tr><tr><td>70 0.47</td><td>0.39</td><td>0.32</td><td>0.25</td><td>0.18</td><td>0.13</td><td>0.08</td><td>0.04</td><td>0.02</td><td>0.00</td><td>0.00</td></tr><tr><td>65 0.82</td><td>0.71</td><td>0.60</td><td>0.49</td><td>0.38</td><td>0.28</td><td>0.19</td><td>0.11</td><td>0.05</td><td>0.02</td><td>0.00</td></tr><tr><td>60 1.42</td><td>1.27</td><td>1.11</td><td>0.95</td><td>0.78</td><td>0.62</td><td>0.45</td><td>0.30</td><td>0.16</td><td>0.05</td><td>0.00</td></tr><tr><td>55 2.43</td><td>2.24</td><td>2.05</td><td>1.83</td><td>1.61</td><td>1.36</td><td>1.09</td><td>0.81</td><td>0.51</td><td>0.22</td><td>0.00</td></tr><tr><td>50 4.07</td><td>3.88</td><td>3.67</td><td>3.45</td><td>3.19</td><td>2.91</td><td>2.57</td><td>2.17</td><td>1.66</td><td>0.99</td><td>0.00</td></tr><tr><td>45 6.58</td><td>6.44</td><td>6.29</td><td>6.13</td><td>5.96</td><td>5.77</td><td>5.57</td><td>5.36</td><td>5.17</td><td>5.02</td><td>5.00</td></tr><tr><td>40 10.15</td><td>10.10</td><td>10.05</td><td>10.01</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td></tr><tr><td>35 15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td></tr><tr><td>30 20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td></tr><tr><td>25 25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td></tr><tr><td>20 30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td></tr><tr><td>15 35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td></tr><tr><td>10 40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td></tr><tr><td>5 45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td></tr><tr><td>0 50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td></tr></table>

where

$$
a _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } ( - \textstyle \frac { 1 } { 2 } ( r - q ) j   \Delta t + \textstyle \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t ) .
$$

$$
b _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } ( 1 - \sigma ^ { 2 } j ^ { 2 } \Delta t )
$$

$$
c _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } ( \textstyle \frac { 1 } { 2 } ( r - q )   j   \Delta t + \textstyle \frac { 1 } { 2 } \sigma ^ { 2 }   j ^ { 2 } \Delta t )
$$

This creates what is known as the explicit finite difference method. $\cdot ^ { 2 4 }$ Figure 21.16 shows the difference between the implicit and explicit methods. The implicit method leads to equation (21.27), which gives a relationship between three different values of the option at time $i   \Delta t$ (i.e., $f _ { i , j - 1 } , \; f _ { i , j } ,$ , and $f _ { i , j + 1 } )$ and one value of the option at time $( i + 1 )   \Delta t$ (i.e., $, f _ { i + 1 , j } )$ . The explicit method leads to equation (21.34), which gives a relationship
<!-- page 507 -->

Figure 21.16 Difference between implicit and explicit finite difference methods.

![](../images/35369b66c677b7682dad1366f6ef3b7c51f7093571452a91e0a3cc6947bcb5f0.png)

between one value of the option at time $i   \Delta t \; ( \mathrm { i . e . , } \; f _ { i , j } )$ and three different values of the option at time $( i + 1 )   \Delta t ( \mathrm { i . e . , } f _ { i + 1 , j - 1 } , f _ { i + 1 , j } , f _ { i + 1 , j + 1 } )$ .

# Example 21.11

Table 21.5 shows the result of using the explicit version of the finite difference method for pricing the American put option described in Example 21.1. As in Example 21.10, values of 20, 10, and 5 were chosen for $M ,   N ,$ and ∆S, respectively. The option price given by the grid is $4.26.25

# Change of Variable

When geometric Brownian motion is used for the underlying asset price, it is computationally more efficient to use finite difference methods with ln S rather than S as the underlying variable. Define $Z = \ln S$ . Equation (21.21) becomes

$$
\frac { \partial f } { \partial t } + \left( r - q - \frac { \sigma ^ { 2 } } { 2 } \right) \frac { \partial f } { \partial Z } + \frac { 1 } { 2 } \sigma ^ { 2 } \frac { \partial ^ { 2 } f } { \partial Z ^ { 2 } } = r f ,
$$

The grid then evaluates the derivative for equally spaced values of Z rather than for equally spaced values of S. The difference equation for the implicit method becomes

$$
\frac { f _ { i + 1 , j } - f _ { i , j } } { \Delta t } + ( r - q - \sigma ^ { 2 } / 2 ) \frac { f _ { i , j + 1 } - f _ { i , j - 1 } } { 2 \Delta Z } + \frac { 1 } { 2 } \sigma ^ { 2 } \frac { f _ { i , j + 1 } + f _ { i , j - 1 } - 2 f _ { i , j } } { \Delta Z ^ { 2 } } = r f _ { i , j }
$$

or

$$
\alpha _ { j }   f _ { i , j - 1 } + \beta _ { j }   f _ { i , j } + \gamma _ { j }   f _ { i , j + 1 } = f _ { i + 1 , j }\tag{ð21:35Þ}
$$
<!-- page 508 -->

Table 21.5 Grid to value American option in Example 21.1 using explicit finite difference methods.

<table><tbody><tr><td rowspan="2">Stock price</td><td></td><td></td><td></td><td>Tim</td><td>e to m</td><td>aturity</td><td>(month</td><td>s)</td><td></td><td></td><td></td></tr><tr><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>(dollars)</td><td>5</td><td>4.5</td><td>4</td><td>3.5</td><td>3</td><td>2.5</td><td>2</td><td>1.5</td><td>1</td><td>0.5</td><td>0</td></tr><tr><td>100</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>95</td><td>0.06</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>90</td><td>0.11</td><td>0.05</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>85</td><td>0.28</td><td>0.05</td><td>0.05</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>80</td><td>0.13</td><td>0.20</td><td>0.00</td><td>0.05</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>75</td><td>0.46</td><td>0.06</td><td>0.20</td><td>0.04</td><td>0.06</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>70</td><td>0.32</td><td>0.46</td><td>0.23</td><td>0.25</td><td>0.10</td><td>0.09</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>65</td><td>0.91</td><td>0.68</td><td>0.63</td><td>0.44</td><td>0.37</td><td>0.21</td><td>0.14</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>60</td><td>1.48</td><td>1.37</td><td>1.17</td><td>1.02</td><td>0.81</td><td>0.65</td><td>0.42</td><td>0.27</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>55</td><td>2.59</td><td>2.39</td><td>2.21</td><td>1.99</td><td>1.77</td><td>1.50</td><td>1.24</td><td>0.90</td><td>0.59</td><td>0.00</td><td>0.00</td></tr><tr><td>50</td><td>4.26</td><td>4.08</td><td>3.89</td><td>3.68</td><td>3.44</td><td>3.18</td><td>2.87</td><td>2.53</td><td>2.07</td><td>1.56</td><td>0.00</td></tr><tr><td>45</td><td>6.76</td><td>6.61</td><td>6.47</td><td>6.31</td><td>6.15</td><td>5.96</td><td>5.75</td><td>5.50</td><td>5.24</td><td>5.00</td><td>5.00</td></tr><tr><td>40</td><td>10.28</td><td>10.20</td><td>10.13</td><td>10.06</td><td>10.01</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td><td>10.00</td></tr><tr><td>35</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td><td>15.00</td></tr><tr><td>30</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td><td>20.00</td></tr><tr><td>25</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td><td>25.00</td></tr><tr><td>20</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td><td>30.00</td></tr><tr><td>15</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td><td>35.00</td></tr><tr><td>10</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td><td>40.00</td></tr><tr><td>5</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td><td>45.00</td></tr><tr><td>0</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td><td>50.00</td></tr></tbody></table>

where

$$
\alpha _ { j } = \frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) - \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 }
$$

$$
\beta _ { j } = 1 + \frac { \Delta t } { \Delta Z ^ { 2 } } \sigma ^ { 2 } + r   \Delta t ,
$$

$$
\gamma _ { j } = - \frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) - \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 }
$$

The difference equation for the explicit method becomes

$$
\begin{aligned} &\frac{f_{i+1,j}-f_{i,j}}{\Delta t}+(r-q-\sigma^{2}/2)\ \frac{f_{i+1,j+1}-f_{i+1,j-1}}{2\Delta Z}+\frac{1}{2}\sigma^{2}\ \frac{f_{i+1,j+1}+f_{i+1,j-1}-2f_{i+1,j}}{\Delta Z^{2}}=rf_{i,j}\\ &\\ &\mathrm{or}\ \quad\\ &\alpha_{j}^{*}\ f_{i+1,j-1}+\beta_{j}^{*}\ f_{i+1,j}+\gamma_{j}^{*}\ f_{i+1,j+1}=f_{i,j}\ \quad (21.36)\\ \end{aligned}
$$
<!-- page 509 -->

where

$$
\alpha _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } \biggl [ - \frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) + \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 } \biggr ]\tag{21.37}
$$

$$
\beta _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } \left( 1 - \frac { \Delta t } { \Delta Z ^ { 2 } } \sigma ^ { 2 } \right)\tag{21.38}
$$

$$
\gamma _ { j } ^ { * } = \frac { 1 } { 1 + r   \Delta t } \left[ \frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) + \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 } \right]\tag{21.39}
$$

The change of variable approach has the property that $\alpha _ { j } ,   \beta _ { j } ,$ , and $\gamma _ { j }$ as well as $\alpha _ { j } ^ { * } ,   \beta _ { j } ^ { * } ,$ 2 and $\gamma _ { j } ^ { * }$ are independent of $j .$ In most cases, a good choice for $\Delta Z$ is $\sigma \sqrt { 3 \Delta t }$

# Relation to Trinomial Tree Approaches

The explicit finite difference method is equivalent to the trinomial tree approach $\cdot ^ { 2 6 } \mathrm { ~ I n }$ the expressions for $a _ { j } ^ { * } ,   b _ { j } ^ { * }$ , and $c _ { j } ^ { * }$ in equation (21.34), we can interpret terms as follows:

$$
\begin{array} { r l } { - \frac { 1 } { 2 } ( r - q ) j   \Delta t + \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t \mathrm { : } } & { \mathrm { P r o b a b i l i t y ~ o f ~ s t o c k ~ p r i c e ~ d e c r e a s i n g ~ f r o m } } \\ & { j   \Delta S \mathrm { ~ t o ~ } ( j - 1 ) \Delta S \mathrm { ~ i n ~ i n i e c ~ } \Delta t . } \\ { 1 - \sigma ^ { 2 } j ^ { 2 } \Delta t \mathrm { : } } & { \mathrm { P r o b a b i l i t y ~ o f ~ s t o c k ~ p r i c e ~ r e m a i n i n g ~ u n c h a n g e d ~ a t } } \\ & { j   \Delta S \mathrm { ~ i n ~ i n i m e ~ } \Delta t . } \\ { \frac { 1 } { 2 } ( r - q ) j   \Delta t + \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t \mathrm { : } } & { \mathrm { P r o b a b i l i t y ~ o f ~ s t o c k ~ p r i c e ~ i n c r e a s i n g ~ f r o m } } \\ & { j   \Delta S \mathrm { ~ t o ~ } ( j + 1 ) \Delta S \mathrm { ~ i n ~ i n i m e ~ } \Delta t . } \end{array}
$$

This interpretation is illustrated in Figure 21.17. The three probabilities sum to unity. They give the expected increase in the stock price in time $\Delta t$ as $( r - q ) j   \Delta S   \Delta t =$ $( r - q ) S   \Delta t .$ This is the expected increase in a risk-neutral world. For small values

Figure 21.17 Interpretation of explicit finite difference method as a trinomial tree.

![](../images/e1b24db578063b9d2d2f4e7e34f666373e21f1897e491539054402946b772bee.png)
<!-- page 510 -->

of ∆t, they also give the variance of the change in the stock price in time $\Delta t$ as $\sigma ^ { 2 } j ^ { 2 } \Delta S ^ { 2 } \Delta t = \sigma ^ { 2 } \widetilde { S ^ { 2 } } \Delta t .$ . This corresponds to the stochastic process followed by S. The value of f at time $i   \Delta t$ is calculated as the expected value of f at time $( i + 1 )   \Delta t$ in a risk-neutral world discounted at the risk-free rate.

For the explicit version of the finite difference method to work well, the three ‘‘probabilities’’

$$
\begin{array} { r } { - \frac { 1 } { 2 } ( r - q ) j   \Delta t + \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t , } \end{array}
$$

$$
1 - \sigma ^ { 2 } j ^ { 2 } \Delta t
$$

$$
\begin{array} { r } { \frac { 1 } { 2 } ( r - q ) j   \Delta t + \frac { 1 } { 2 } \sigma ^ { 2 } j ^ { 2 } \Delta t } \end{array}
$$

should all be positive. In Example 21.11, $1 - \sigma ^ { 2 } j ^ { 2 } \Delta t$ is negative when $j \geqslant 1 3 \; ( \mathrm { i . e . }$ , when $S \geqslant 6 5 )$ . This explains the negative option prices and other inconsistencies in the top left-hand part of Table 21.5. This example illustrates the main problem associated with the explicit finite difference method. Because the probabilities in the associated tree may be negative, it does not necessarily produce results that converge to the solution of the differential equation.27

When the change-of-variable approach is used (see equations (21.36) to (21.39)), the probability that $Z = \ln S$ will decrease by $\Delta Z ,$ stay the same, and increase by $\Delta Z$ are

$$
- \frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) + \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 }
$$

$$
1 -   \frac { \Delta t } { \Delta z ^ { 2 } } \sigma ^ { 2 }
$$

$$
\frac { \Delta t } { 2 \Delta Z } ( r - q - \sigma ^ { 2 } / 2 ) + \frac { \Delta t } { 2 \Delta Z ^ { 2 } } \sigma ^ { 2 }
$$

respectively. These movements in Z correspond to the stock price changing from S to $S e ^ { ^ { - \Delta Z } }$ , bi $S ,$ and iesar $S e ^ { \Delta Z }$ , respectively. If we set nticaltothoseforthe $\Delta Z = \sigma { \sqrt { 3 \Delta t } } ,$ ,thenthetreeandtheapproachdiscussedin Section 21.4.

# Other Finite Difference Methods

Researchers have proposed other finite difference methods which are in many circumstances more computationally efficient than either the pure explicit or pure implicit method.

In what is known as the hopscotch method, we alternate between the explicit and implicit calculations as we move from node to node. This is illustrated in Figure 21.18. At each time, we first do all the calculations at the ‘‘explicit nodes’’ (E) in the usual way. The ‘‘implicit nodes’’ (I) can then be handled without solving a set of simultaneous equations because the values at the adjacent nodes have already been calculated.
<!-- page 511 -->

Figure 21.18 The hopscotch method. I indicates node at which implicit calculations are done; E indicates node at which explicit calculations are done.

![](../images/94ca3c9f6346237fc95f77dec6560884ff2d00f153139f680b4c5c7e2fa2acff.png)

In the Crank–Nicolson method, the estimate of

$$
\frac { f _ { i + 1 , j } - f _ { i , j } } { \Delta t }
$$

is set equal to an average of that given by the implicit and the explicit methods.

# Applications of Finite Difference Methods

Finite difference methods can be used for the same types of derivative pricing problems as tree approaches. They can handle American-style as well as European-style derivatives but cannot easily be used in situations where the payoff from a derivative depends on the past history of the underlying variable. Finite difference methods can, at the expense of a considerable increase in computer time, be used when there are several state variables. The grid in Figure 21.15 then becomes multidimensional.

The method for calculating Greek letters is similar to that used for trees. Delta, gamma, and theta can be calculated directly from the $f _ { i , j }$ values on the grid. For vega, it is necessary to make a small change to volatility and recalculate the value of the derivative using the same grid.

# SUMMARY

We have presented three different numerical procedures for valuing derivatives when no analytic solution is available. These involve the use of trees, Monte Carlo simulation, and finite difference methods.

Binomial trees assume that, in each short interval of time ∆t, a stock price either moves up by a multiplicative amount u or down by a multiplicative amount d. The sizes of u
<!-- page 512 -->

and d and their associated probabilities are chosen so that the change in the stock price has the correct mean and standard deviation in a risk-neutral world. Derivative prices are calculated by starting at the end of the tree and working backwards. For an American option, the value at a node is the greater of (a) the value if it is exercised immediately and (b) the discounted expected value if it is held for a further period of time ∆t.

Monte Carlo simulation involves using random numbers to sample many different paths that the variables underlying the derivative could follow in a risk-neutral world. For each path, the payoff is calculated and discounted at the risk-free interest rate. The arithmetic average of the discounted payoffs is the estimated value of the derivative.

Finite difference methods solve the underlying differential equation by converting it to a difference equation. They are similar to tree approaches in that the computations work back from the end of the life of the derivative to the beginning. The explicit finite difference method is functionally the same as using a trinomial tree. The implicit finite difference method is more complicated but has the advantage that the user does not have to take any special precautions to ensure convergence.

In practice, the method that is chosen is likely to depend on the characteristics of the derivative being evaluated and the accuracy required. Monte Carlo simulation works forward from the beginning to the end of the life of a derivative. It can be used for European-style derivatives and can cope with a great deal of complexity as far as the payoffs are concerned. It becomes relatively more efficient as the number of underlying variables increases. Tree approaches and finite difference methods work from the end of the life of a security to the beginning and can accommodate American-style as well as European-style derivatives. However, they are difficult to apply when the payoffs depend on the past history of the state variables as well as on their current values. Also, they are liable to become computationally very time consuming when three or more variables are involved.

# FURTHER READING

# General

Clewlow, L., and C. Strickland, Implementing Derivatives Models. Chichester: Wiley, 1998.

Press, W. H., S. A. Teukolsky, W. T. Vetterling, and B. P. Flannery, Numerical Recipes in C : The Art of Scientific Computing, 3rd edn. Cambridge University Press, 2007.

# On Tree Approaches

Cox, J. C, S. A. Ross, and M. Rubinstein. ‘‘Option Pricing: A Simplified Approach,’’ Journal of Financial Economics, 7 (October 1979): 229–64.

Figlewski, S., and B. Gao. ‘‘The Adaptive Mesh Model: A New Approach to Efficient Option Pricing,’’ Journal of Financial Economics, 53 (1999): 313–51.

Hull, J. C., and A. White, ‘‘The Use of the Control Variate Technique in Option Pricing,’’ Journal of Financial and Quantitative Analysis, 23 (September 1988): 237–51.

Rendleman, R., and B. Bartter, ‘‘Two State Option Pricing,’’ Journal of Finance, 34 (1979): 1092–1110.

# On Monte Carlo Simulation

Boyle, P. P., ‘‘Options: A Monte Carlo Approach,’’ Journal of Financial Economics, 4 (1977): 323–38.

Boyle, P. P., M. Broadie, and P. Glasserman. ‘‘Monte Carlo Methods for Security Pricing,’’ Journal of Economic Dynamics and Control, 21 (1997): 1267–1322.
<!-- page 513 -->

Broadie, M., P. Glasserman, and G. Jain. ‘‘Enhanced Monte Carlo Estimates for American Option Prices,’’ Journal of Derivatives, 5 (Fall 1997): 25–44.

# On Finite Difference Methods

Hull, J. C., and A. White, ‘‘Valuing Derivative Securities Using the Explicit Finite Difference Method,’’ Journal of Financial and Quantitative Analysis, 25 (March 1990): 87–100.

Wilmott, P., Derivatives : The Theory and Practice of Financial Engineering. Chichester: Wiley, 1998.

# Practice Questions (Answers in Solutions Manual)

21.1. Which of the following can be estimated for an American option by constructing a single binomial tree: delta, gamma, vega, theta, rho?

21.2. Calculate the price of a 3-month American put option on a non-dividend-paying stock when the stock price is $60, the strike price is $60, the risk-free interest rate is 10% per annum, and the volatility is 45% per annum. Use a binomial tree with a time interval of 1 month.

21.3. Explain how the control variate technique is implemented when a tree is used to value American options.

21.4. Calculate the price of a 9-month American call option on corn futures when the current futures price is 198 cents, the strike price is 200 cents, the risk-free interest rate is 8% per annum, and the volatility is 30% per annum. Use a binomial tree with a time interval of 3 months.

21.5. Consider an option that pays off the amount by which the final stock price exceeds the average stock price achieved during the life of the option. Can this be valued using the binomial tree approach? Explain your answer.

21.6. ‘‘For a dividend-paying stock, the tree for the stock price does not recombine; but the tree for the stock price less the present value of future dividends does recombine.’’ Explain this statement.

21.7. Show that the probabilities in a Cox, Ross, and Rubinstein binomial tree are negative when the condition in footnote 9 holds.

21.8. Use stratified sampling with 100 trials to improve the estimate of π in Business Snapshot 21.1 and Table 21.1.

21.9. Explain why the Monte Carlo simulation approach cannot easily be used for Americanstyle derivatives.

21.10. A 9-month American put option on a non-dividend-paying stock has a strike price of $49. The stock price is $50, the risk-free rate is 5% per annum, and the volatility is 30% per annum. Use a three-step binomial tree to calculate the option price.

21.11. Use a three-time-step tree to value a 9-month American call option on wheat futures. The current futures price is 400 cents, the strike price is 420 cents, the risk-free rate is 6%, and the volatility is 35% per annum. Estimate the delta of the option from your tree.

21.12. A 3-month American call option on a stock has a strike price of $20. The stock price is $20, the risk-free rate is 3% per annum, and the volatility is 25% per annum. A dividend of $2 is expected in 1.5 months. Use a three-step binomial tree to calculate the option price.
<!-- page 514 -->

21.13. A 1-year American put option on a non-dividend-paying stock has an exercise price of $18. The current stock price is $20, the risk-free interest rate is 15% per annum, and the volatility of the stock price is 40% per annum. Use the DerivaGem software with four 3-month time steps to estimate the value of the option. Display the tree and verify that the option prices at the final and penultimate nodes are correct. Use DerivaGem to value the European version of the option. Use the control variate technique to improve your estimate of the price of the American option.

21.14. A 2-month American put option on a stock index has an exercise price of 480. The current level of the index is 484, the risk-free interest rate is 10% per annum, the dividend yield on the index is 3% per annum, and the volatility of the index is 25% per annum. Divide the life of the option into four half-month periods and use the tree approach to estimate the value of the option.

21.15. How can the control variate approach improve the estimate of the delta of an American option when the tree approach is used?

21.16. Suppose that Monte Carlo simulation is being used to evaluate a European call option on a non-dividend-paying stock when the volatility is stochastic. How could the control variate and antithetic variable technique be used to improve numerical efficiency? Explain why it is necessary to calculate six values of the option in each simulation trial when both the control variate and the antithetic variable technique are used.

21.17. Explain how equations (21.27) to (21.30) change when the implicit finite difference method is being used to evaluate an American call option on a currency.

21.18. An American put option on a non-dividend-paying stock has 4 months to maturity. The exercise price is $21, the stock price is $20, the risk-free rate of interest is 10% per annum, and the volatility is 30% per annum. Use the explicit version of the finite difference approach to value the option. Use stock price intervals of $4 and time intervals of 1 month.

21.19. The spot price of copper is $0.60 per pound. Suppose that the futures prices (dollars per pound) are as follows:

<table><tbody><tr><td>3 months</td><td>0.59</td></tr><tr><td>6 months</td><td>0.57</td></tr><tr><td>9 months</td><td>0.54</td></tr><tr><td>12 months</td><td>0.50</td></tr></tbody></table>

The volatility of the price of copper is 40% per annum and the risk-free rate is 6% per annum. Use a binomial tree to value an American call option on copper with an exercise price of $0.60 and a time to maturity of 1 year. Divide the life of the option into four 3-month periods for the purposes of constructing the tree. (Hint: As explained in Section 18.7, the futures price of a variable is its expected future price in a riskneutral world.)

21.20. Use the binomial tree in Problem 21.19 to value a security that pays off $x ^ { 2 }$ in 1 year where x is the price of copper.

21.21. When do the boundary conditions for S ¼ 0 and S !1 affect the estimates of derivative prices in the explicit finite difference method?

21.22. How would you use the antithetic variable method to improve the estimate of the European option in Business Snapshot 21.2 and Table 21.2?
<!-- page 515 -->

21.23. A company has issued a 3-year convertible bond that has a face value of $25 and can be exchanged for two of the company’s shares at any time. The company can call the issue, forcing conversion, when the share price is greater than or equal to $18. Assuming that the company will force conversion at the earliest opportunity, what are the boundary conditions for the price of the convertible? Describe how you would use finite difference methods to value the convertible assuming constant interest rates. Assume there is no risk of the company defaulting.

21.24. Provide formulas that can be used for obtaining three random samples from standard normal distributions when the correlation between sample i and sample j is $\rho _ { i , j } .$

# Further Questions

21.25. An American put option to sell a Swiss franc for dollars has a strike price of $0.80 and a time to maturity of 1 year. The Swiss franc’s volatility is $1 0 \%$ , the dollar interest rate is 6%, the Swiss franc interest rate is 3%, and the current exchange rate is 0.81. Use a threestep binomial tree to value the option. Estimate the delta of the option from your tree.

21.26. A 1-year American call option on silver futures has an exercise price of $9.00. The current futures price is $8.50, the risk-free rate of interest is 12% per annum, and the volatility of the futures price is 25% per annum. Use the DerivaGem software with four 3-month time steps to estimate the value of the option. Display the tree and verify that the option prices at the final and penultimate nodes are correct. Use DerivaGem to value the European version of the option. Use the control variate technique to improve your estimate of the price of the American option.

21.27. A 6-month American call option on a stock is expected to pay dividends of $1 per share at the end of the second month and the fifth month. The current stock price is $30, the exercise price is $34, the risk-free interest rate is 10% per annum, and the volatility of the part of the stock price that will not be used to pay the dividends is 30% per annum. Use the DerivaGem software with the life of the option divided into six time steps to estimate the value of the option. Compare your answer with that given by Black’s approximation (see Section 15.12).

21.28. The current value of the British pound is $1.60 and the volatility of the pound/dollar exchange rate is 15% per annum. An American call option has an exercise price of $1.62 and a time to maturity of 1 year. The risk-free rates of interest in the United States and the United Kingdom are 6% per annum and 9% per annum, respectively. Use the explicit finite difference method to value the option. Consider exchange rates at intervals of 0.20 between 0.80 and 2.40 and time intervals of 3 months.

21.29. Answer the following questions concerned with the alternative procedures for constructing trees in Section 21.4:

(a) Show that the binomial model in Section 21.4 is exactly consistent with the mean and variance of the change in the logarithm of the stock price in time ∆t.

(b) Show that the trinomial model in Section 21.4 is consistent with the mean and variance of the change in the logarithm of the stock price in time $\Delta t$ when terms of order $\left( \Delta t \right) ^ { 2 }$ and higher are ignored.

(c) Construct an alternative to the trinomial model in Section 21.4 so that the probabilities are 1/6, 2/3, and $1 / 6$ on the upper, middle, and lower branches emanating
<!-- page 516 -->

from each node. Assume that the branching is from S to Su, Sm, or Sd with $m ^ { 2 } = u d .$ . Match the mean and variance of the change in the logarithm of the stock price exactly.

21.30. The DerivaGem Application Builder functions enable you to investigate how the prices of options calculated from a binomial tree converge to the correct value as the number of time steps increases. (See Figure 21.4 and Sample Application A in DerivaGem.) Consider a put option on a stock index where the index level is 900, the strike price is 900, the risk-free rate is 5%, the dividend yield is 2%, and the time to maturity is 2 years.

(a) Produce results similar to Sample Application A on convergence for the situation where the option is European and the volatility of the index is 20%.

(b) Produce results similar to Sample Application A on convergence for the situation where the option is American and the volatility of the index is 20%.

(c) Produce a chart showing the pricing of the American option when the volatility is 20% as a function of the number of time steps when the control variate technique is used.

(d) Suppose that the price of the American option in the market is 85.0. Produce a chart showing the implied volatility estimate as a function of the number of time steps.

21.31. Estimate delta, gamma, and theta from the tree in Example 21.3. Explain how each can be interpreted.

21.32. How much is gained from exercising early at the lowest node at the 9-month point in Example 21.4?

21.33. A four-step Cox–Ross–Rubinstein binomial tree is used to price a one-year American put option on an index when the index level is 500, the strike price is 500, the dividend yield is 2%, the risk-free rate is 5%, and the volatility is 25% per annum. What is the option price, delta, gamma, and theta? Explain how you would calculate vega and rho.
