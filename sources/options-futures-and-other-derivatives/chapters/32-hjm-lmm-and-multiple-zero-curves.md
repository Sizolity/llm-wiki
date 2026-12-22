<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 763-782 | Chapter 32. HJM, LMM, and multiple zero curves -->

<!-- page 763 -->

# HJM, LMM, and Multiple Zero Curves

The interest rate models discussed in Chapter 31 are widely used for pricing instruments when the simpler models in Chapter 29 are inappropriate. They are easy to implement and, if used carefully, can ensure that most nonstandard interest rate derivatives are priced consistently with actively traded instruments such as interest rate caps, European swap options, and European bond options. Two limitations of the models are:

1. Most involve only one factor (i.e., one source of uncertainty).

2. They do not give the user complete freedom in choosing the volatility structure.

By making the parameters a and σ functions of time, an analyst can use the models so that they fit the volatilities observed in the market today, but as mentioned in Section 31.8 the volatility term structure is then nonstationary. The volatility structure in the future is liable to be quite different from that observed in the market today.

This chapter discusses some general approaches to building term structure models that give the user more flexibility in specifying the volatility environment and allow several factors to be used. When OIS discounting is used, it is often necessary to develop a model describing the evolution of two (or more) yield curves (e.g., the LIBOR zero curve and the OIS zero curve). This chapter discusses how this can be done.

This chapter also covers the agency mortgage-backed security market in the United States and describes how some of the ideas presented in the chapter can be used to price instruments in that market.

# 32.1 THE HEATH, JARROW, AND MORTON MODEL

In 1990 David Heath, Bob Jarrow, and Andy Morton (HJM) published an important paper describing the no-arbitrage conditions that must be satisfied by a model of the yield curve.1 To describe their model, we will use the following notation:

Pðt; TÞ: Price at time t of a risk-free zero-coupon bond with principal $1 maturing at time T
<!-- page 764 -->

$\Omega _ { t } ;$ : Vector of past and present values of interest rates and bond prices at time t that are relevant for determining bond price volatilities at that time

$v ( t , T , \Omega _ { t } ) ;$ : Volatility of Pðt; TÞ

$f ( t , T _ { 1 } , T _ { 2 } )$ : Forward rate as seen at time t for the period between time $T _ { 1 }$ and time $T _ { 2 }$

Fðt; TÞ: Instantaneous forward rate as seen at time t for a contract maturing at time $T$

rðtÞ: Short-term risk-free interest rate at time t

dzðtÞ: Wiener process driving term structure movements.

# Processes for Zero-Coupon Bond Prices and Forward Rates

We start by assuming there is just one factor and will use the traditional risk-neutral world. $\mathbf { A }$ zero-coupon bond is a traded security providing no income. Its return in the traditional risk-neutral world must therefore be $r .$ This means that its stochastic process has the form

$$
d P ( t , T ) = r ( t ) P ( t , T )   d t + v ( t , T , \Omega _ { t } ) P ( t , T )   d z ( t )\tag{32:1Þ}
$$

As the argument $\Omega _ { t }$ indicates, the zero-coupon bond’s volatility v can be, in the most general form of the model, any well-behaved function of past and present interest rates and bond prices. Because a bond’s price volatility declines to zero at maturity, we must $\mathrm { h a v e } ^ { 2 }$

$$
v ( t , t , \Omega _ { t } ) = 0
$$

From equation (4.5), the forward rate $f ( t , T _ { 1 } , T _ { 2 } )$ can be related to zero-coupon bond prices as follows:

$$
f ( t , T _ { 1 } , T _ { 2 } ) = \frac { \ln [ P ( t , T _ { 1 } ) ] - \ln [ P ( t , T _ { 2 } ) ] } { T _ { 2 } - T _ { 1 } }\tag{ð32:2Þ}
$$

From equation (32.1) and $\mathrm { I t } \hat { \mathrm { o } }   ^ { \prime } \mathrm { s }$ lemma,

$$
d \ln [ P ( t , T _ { 1 } ) ] = \left[ r ( t ) - \frac { v ( t , T _ { 1 } , \Omega _ { t } ) ^ { 2 } } { 2 } \right] d t + v ( t , T _ { 1 } , \Omega _ { t } )   d z ( t ) .
$$

and

$$
d \ln [ P ( t , T _ { 2 } ) ] = \left[ r ( t ) - \frac { v ( t , T _ { 2 } , \Omega _ { t } ) ^ { 2 } } { 2 } \right] d t + v ( t , T _ { 2 } , \Omega _ { t } )   d z ( t ) .
$$

so that from equation (32.2)

$$
d f ( t , T _ { 1 } , T _ { 2 } ) = \frac { v ( t , T _ { 2 } , \Omega _ { t } ) ^ { 2 } - v ( t , T _ { 1 } , \Omega _ { t } ) ^ { 2 } } { 2 ( T _ { 2 } - T _ { 1 } ) }   d t + \frac { v ( t , T _ { 1 } , \Omega _ { t } ) - v ( t , T _ { 2 } , \Omega _ { t } ) } { T _ { 2 } - T _ { 1 } }   d z ( t )\tag{32:3Þ}
$$

Equation (32.3) shows that the risk-neutral process for $f$ depends solely on the $v ^ { \flat } \mathbf { S }$ . It depends on $r$ and the $P ^ { \flat } \mathbf { s }$ only to the extent that the $v ^ { \flat } \mathbf { S }$ themselves depend on these variables.
<!-- page 765 -->

When we put $T _ { 1 } = T$ and $T _ { 2 } = T + \Delta T$ in equation (32.3) and then take limits as $\Delta T$ tends to zero, $f ( t , T _ { 1 } , T _ { 2 } )$ becomes $F ( t , T )$ , the coefficient of $d z ( t )$ becomes $- v _ { T } ( t , T , \Omega _ { t } )$ , and the coefficient of dt becomes

$$
\frac { 1 } { 2 } \frac { \partial [ v ( t , T , \Omega _ { t } ) ^ { 2 } ] } { \partial T }   =   v ( t , T , \Omega _ { t } )   v _ { T } ( t , T , \Omega _ { t } )
$$

where the subscript to v denotes a partial derivative. It follows that

$$
d F ( t , T ) = v ( t , T , \Omega _ { t } )   v _ { T } ( t , T , \Omega _ { t } )   d t - v _ { T } ( t , T , \Omega _ { t } )   d z ( t )\tag{32:4Þ}
$$

Once the function $v ( t , T , \Omega _ { t } )$ has been specified, the risk-neutral processes for the $F ( t , T ) \mathrm { { ' s } }$ are known.

Equation (32.4) shows that there is a link between the drift and standard deviation of an instantaneous forward rate. This is the key HJM result. Integrating $v _ { \tau } ( t , \tau , \Omega _ { t } )$ between $\tau = t$ and $\tau = T$ leads to

$$
v ( t , T , \Omega _ { t } ) - v ( t , t , \Omega _ { t } ) = \int _ { t } ^ { T }   v _ { \tau } ( t , \tau , \Omega _ { t } )   d \tau .
$$

Because $v ( t , t , \Omega _ { t } ) = 0 ,$ this becomes

$$
v ( t , T , \Omega _ { t } ) = \int _ { t } ^ { T } v _ { \tau } ( t , \tau , \Omega _ { t } )   d \tau .
$$

If $m ( t , T , \Omega _ { t } )$ and $s ( t , T , \Omega _ { t } )$ are the instantaneous drift and standard deviation of $F ( t , T ) ,$ , so that

$$
d F ( t , T ) = m ( t , T , \Omega _ { t } )   d t + s ( t , T , \Omega _ { t } )   d z
$$

then it follows from equation (32.4) that

$$
m ( t , T , \Omega _ { t } ) = s ( t , T , \Omega _ { t } ) \int _ { t } ^ { T }   s ( t , \tau , \Omega _ { t } )   d \tau .\tag{ð32:5Þ}
$$

This is the HJM result.

The process for the short rate r in the general HJM model is non-Markov. This means that the process for $r$ at a future time t depends on the path followed by r between now and time $t$ as well as on the the value of $r$ at time $\stackrel { - } { t . ^ { 3 } }$ This is the key problem in implementing a general HJM model. Monte Carlo simulation has to be used. It is difficult to use a tree to represent term structure movements because the tree is usually nonrecombining. Assuming the model has one factor and the tree is binomial as in Figure 32.1, there are $2 ^ { n }$ nodes after n time steps (when $n = 3 0 ,   2 ^ { n }$ is about 1 billion).

The HJM model in equation (32.4) is deceptively complex. A particular forward rate $F ( t , T )$ is Markov in most applications of the model and can be represented by a recombining tree. However, the same tree cannot be used for all forward rates. Setting $s ( t , T , \Omega _ { t } )$ equal to a constant, $\sigma ,$ leads to the Ho–Lee model (see Problem 32.3); setting $s ( t , T , \Omega _ { t } ) = \sigma e ^ { - a ( T - t ) }$ leads to the Hull–White model (see Problem 32.4). These are particular Markov cases of HJM where the same recombining tree can be used to represent the short rate, $r ,$ and all forward rates.
<!-- page 766 -->

Figure 32.1 A nonrecombining tree such as that arising from the general HJM model.

![](../images/6a3b10b21cb4ae94b5cc514376bc95b4a308f200b0b0547385cd5b55a36c8086.png)

# Extension to Several Factors

The HJM result can be extended to the situation where there are several independent factors. Suppose

$$
d F ( t , T ) = m ( t , T , \Omega _ { t } )   d t + \sum _ { k } s _ { k } ( t , T , \Omega _ { t } )   d z _ { k }
$$

A similar analysis to that just given (see Problem 32.2) shows that

$$
m ( t , T , \Omega _ { t } ) = \sum _ { k } s _ { k } ( t , T , \Omega _ { t } ) \int _ { t } ^ { T }   s _ { k } ( t , \tau , \Omega _ { t } )   d \tau ,\tag{ð32:6Þ}
$$

# 32.2 THE LIBOR MARKET MODEL

One drawback of the HJM model is that it is expressed in terms of instantaneous forward rates and these are not directly observable in the market. Another related drawback is that it is difficult to calibrate the model to prices of actively traded instruments. This has led Brace, Gatarek, and Musiela (BGM), Jamshidian, and Miltersen, Sandmann, and Sondermann to propose an alternative.4 It is known as the LIBOR market model (LMM) or the BGM model and it is expressed in terms of the forward rates that traders use in conjunction with LIBOR discounting.
<!-- page 767 -->

# The Model

Define $t _ { 0 } = 0$ and let $t _ { 1 } , t _ { 2 } , \ldots$ . be the reset times for caps that trade in the market today. In the United States, the most popular caps have quarterly resets, so that it is approximately true that $t_{1} = 0.25, t_{2} = 0.5, t_{3} = 0.75$ , and so on. Define $\delta _ { k } = t _ { k + 1 } - t _ { k }$ , and

$F _ { k } ( t ) \colon$ : Forward rate between times $t _ { k }$ and $t _ { k + 1 }$ as seen at time $t ,$ expressed with a compounding period of $\delta _ { k }$ and an actual/actual day count

$m ( t ) \colon$ : Index for the next reset date at time $t ;$ this means that $m ( t )$ is the smallest integer such that $t \leqslant t _ { m ( t ) }$

$\zeta _ { k } ( t )$ : Volatility of $F _ { k } ( t )$ at time t.

Initially, we will assume that there is only one factor.

As shown in Section 28.4, in a world that is forward risk neutral with respect to $P ( t , t _ { k + 1 } ) , \; F _ { k } ( t )$ is a martingale and follows the process

$$
d F _ { k } ( t ) = \zeta _ { k } ( t ) F _ { k } ( t )   d z\tag{ð32:7Þ}
$$

where dz is a Wiener process.

The process for $P ( t , t _ { k } )$ has the form

$$
\frac { d P ( t , t _ { k } ) } { P ( t , t _ { k } ) } = \cdots + v _ { k } ( t )   d z
$$

where $v _ { k } ( t )$ is negative because bond prices and interest rates are negatively related.

In practice, it is often most convenient to value interest rate derivatives by working in a world that is always forward risk neutral with respect to a bond maturing at the next reset date. We refer to this as a rolling forward risk-neutral $w o r l d . ^ { 5 }$ In this world we can discount from time $t _ { k + 1 }$ to time $t _ { k }$ using the zero rate observed at time $t _ { k }$ for a maturity $t _ { k + 1 }$ . We do not have to worry about what happens to interest rates between times $t _ { k }$ and $t _ { k + 1 }$ .

At time t the rolling forward risk-neutral world is a world that is forward risk neutral with respect to the bond price, $P ( t , t _ { m ( t ) } )$ . Equation (32.7) gives the process followed by $F _ { k } ( t )$ in a world that is forward risk neutral with respect to $P ( t , t _ { k + 1 } )$ . From Section 28.8, it follows that the process followed by $F _ { k } ( t )$ in the rolling forward risk-neutral world is

$$
d F _ { k } ( t ) = \zeta _ { k } ( t ) [ v _ { m ( t ) } ( t ) - v _ { k + 1 } ( t ) ] F _ { k } ( t )   d t + \zeta _ { k } ( t ) F _ { k } ( t )   d z\tag{ð32:8Þ}
$$

The relationship between forward rates and bond prices is

$$
\frac { P ( t , t _ { i } ) } { P ( t , t _ { i + 1 } ) } = 1 + \delta _ { i } F _ { i } ( t )
$$

or

$$
\ln P(t,t_{i}) - \ln P(t,t_{i+1}) = \ln[1 + \delta_{i}F_{i}(t)]
$$

Itoˆ ’s lemma can be used to calculate the process followed by both the left-hand side and
<!-- page 768 -->

the right-hand side of this equation. Equating the coefficients of $d z$ gives6

$$
v _ { i } ( t ) - v _ { i + 1 } ( t ) = \frac { \delta _ { i } F _ { i } ( t ) \zeta _ { i } ( t ) } { 1 + \delta _ { i } F _ { i } ( t ) }\tag{ð32:9Þ}
$$

so that from equation (32.8) the process followed by $F _ { k } ( t )$ in the rolling forward riskneutral world is

$$
\frac{dF_{k}(t)}{F_{k}(t)} = \sum_{i = m(t)}^{k} \frac{\delta_{i} F_{i}(t) \zeta_{i}(t) \zeta_{k}(t)}{1 + \delta_{i} F_{i}(t)}   dt + \zeta_{k}(t)   dz\tag{ð32:10Þ}
$$

The HJM result in equation (32.4) is the limiting case of this as the $\delta _ { i }$ tend to zero (see Problem 32.7).

# Forward Rate Volatilities

The model can be simplified by assuming that $\zeta _ { k } ( t )$ is a function only of the number of whole accrual periods between the next reset date and time $t _ { k } .$ Define $\Lambda _ { i }$ as the value of $\zeta _ { k } ( t )$ when there are i such accrual periods. This means that $\zeta _ { k } ( t ) = \Lambda _ { k - m ( t ) }$ is a step function.

The $\Lambda _ { i }$ can (at least in theory) be estimated from the volatilities used to value caplets in Black $\mathbf { \Gamma } ^ { \flat } \mathbf { S }$ model $( \mathbf { i . e . }$ , from the spot volatilities in Figure 29.3).7 Suppose that $\sigma _ { k }$ is the Black volatility for the caplet that corresponds to the period between times $t _ { k }$ and $t _ { k + 1 }$ . Equating variances, we must have

$$
\sigma _ { k } ^ { 2 } t _ { k } = \sum _ { i = 1 } ^ { k } \Lambda _ { k - i } ^ { 2 }   \delta _ { i - 1 }\tag{ð32:11Þ}
$$

This equation can be used to obtain the $\Lambda ^ { \flat } \mathbf { s }$ iteratively.

# Example 32.1

Assume that the $\delta _ { i }$ are all equal and the Black caplet spot volatilities for the first three caplets are 24%, 22%, and 20%. This means that $\Lambda _ { 0 } = 2 4 \%$ . Since

$$
\Lambda _ { 0 } ^ { 2 } + \Lambda _ { 1 } ^ { 2 } = 2 \times 0 . 2 2 ^ { 2 }
$$

$\Lambda _ { 1 }$ is 19.80%. Also, since

$$
\Lambda _ { 0 } ^ { 2 } + \Lambda _ { 1 } ^ { 2 } + \Lambda _ { 2 } ^ { 2 } = 3 \times 0 . 2 0 ^ { 2 }
$$

$\Lambda _ { 2 }$ is 15.23%.

# Example 32.2

Consider the data in Table 32.1 on caplet volatilities $\sigma _ { k } .$ . These exhibit the hump discussed in Section 29.2. The Λ's are shown in the second row. Notice that the hump in the $\Lambda ^ { \flat } \mathbf { s }$ is more pronounced than the hump in the $\sigma ^ { \prime } \mathbf { S }$ .
<!-- page 769 -->

Table 32.1 Volatility data; accrual period $= 1$ year.

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\sigma _ { k } ~ ( \% ) :$</td><td>15.50</td><td>18.25</td><td>17.91</td><td>17.74</td><td>17.27</td><td>16.79</td><td>16.30</td><td>16.01</td><td>15.76</td><td>15.54</td></tr><tr><td>$\Lambda _ { k - 1 } ~ ( \% )$ :</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.22</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>

# Implementation of the Model

The LIBOR market model can be implemented using Monte Carlo simulation. Expressed in terms of the $\Lambda _ { i } ^ {   ^ { \prime } }$ s, equation (32.10) is

$$
\frac{dF_{k}(t)}{F_{k}(t)} = \sum_{i = m(t)}^{k} \frac{\delta_{i} F_{i}(t) \Lambda_{i - m(t)} \Lambda_{k - m(t)}}{1 + \delta_{i} F_{i}(t)}   dt + \Lambda_{k - m(t)}   dz\tag{32.12}
$$

so that from Itô's lemma

$$
d \ln F _ { k } ( t ) = \left[ \sum _ { i = m ( t ) } ^ { k } \frac { \delta _ { i } F _ { i } ( t ) \Lambda _ { i - m ( t ) } \Lambda _ { k - m ( t ) } } { 1 + \delta _ { i } F _ { i } ( t ) } - \frac { \left( \Lambda _ { k - m ( t ) } \right) ^ { 2 } } { 2 } \right] d t + \Lambda _ { k - m ( t ) }   d z\tag{32.13}
$$

If, as an approximation, we assume in the calculation of the drift of ln $F _ { k } ( t )$ that $F _ { i } ( t ) = F _ { i } ( t _ { j } )$ for $t _ { j } < t < t _ { j + 1 }$ , then

$$
F _ { k } ( t _ { j + 1 } ) = F _ { k } ( t _ { j } ) \exp \left[ \left( \sum _ { i = j + 1 } ^ { k } \frac { \delta _ { i } F _ { i } ( t _ { j } ) \Lambda _ { i - j - 1 } \Lambda _ { k - j - 1 } } { 1 + \delta _ { i } F _ { i } ( t _ { j } ) } - \frac { \Lambda _ { k - j - 1 } ^ { 2 } } { 2 } \right) \delta _ { j } + \Lambda _ { k - j - 1 } \epsilon \sqrt { \delta _ { j } } \right]\tag{32.14}
$$

where ε is a random sample from a normal distribution with mean equal to zero and standard deviation equal to one. In the Monte Carlo simulation, this equation is used to calculate forward rates at time $t _ { 1 }$ from those at time zero; it is then used to calculate forward rates at time $t _ { 2 }$ from those at time $t _ { 1 } ;$ and so on.

# Extension to Several Factors

The LIBOR market model can be extended to incorporate several independent factors. Suppose that there are $p$ factors and $\zeta _ { k , q }$ is the component of the volatility of $F _ { k } ( t )$ attributable to the qth factor. Equation (32.10) becomes (see Problem 32.11)

$$
\frac{dF_{k}(t)}{F_{k}(t)} = \sum_{i = m(t)}^{k} \frac{\delta_{i} F_{i}(t) \sum_{q = 1}^{p} \xi_{i, q}(t) \zeta_{k, q}(t)}{1 + \delta_{i} F_{i}(t)}   dt + \sum_{q = 1}^{p} \zeta_{k, q}(t)   dz_{q}\tag{32.15}
$$

Define $\lambda _ { i , q }$ as the qth component of the volatility when there are i accrual periods between the next reset date and the maturity of the forward contract. Equation (32.14)
<!-- page 770 -->

then becomes

$$
\begin{aligned} &F_{k}(t_{j+1}) = F_{k}(t_{j}) \\&\quad \times \exp \Biggl[ \Biggl( \sum_{i=j+1}^{k} \frac{\delta_{i}F_{i}(t_{j}) \sum_{q=1}^{p} \lambda_{i-j-1,q}\lambda_{k-j-1,q}}{1 + \delta_{i}F_{i}(t_{j})} - \frac{\sum_{q=1}^{p} \lambda_{k-j-1,q}^{2}}{2} \Biggr)   \delta_{j} + \sum_{q=1}^{p} \lambda_{k-j-1,q}   \epsilon_{q} \sqrt{\delta_{j}} \Biggr]\\ \end{aligned}\tag{ð32:16Þ}
$$

where the $\epsilon _ { q }$ are random samples from a normal distribution with mean equal to zero and standard deviation equal to one.

The approximation that the drift of a forward rate remains constant within each accrual period allows us to jump from one reset date to the next in the simulation. This is convenient because as already mentioned the rolling forward risk-neutral world allows us to discount from one reset date to the next. Suppose that we wish to simulate a zero curve for N accrual periods. On each trial we start with the forward rates at time zero. These are $F _ { 0 } ( 0 ) ,   F _ { 1 } ( 0 ) , \ldots ,   F _ { N - 1 } ( 0 )$ and are calculated from the initial zero curve. Equation (32.16) is used to calculate $F _ { 1 } ( t _ { 1 } ) , ~ F _ { 2 } ( t _ { 1 } ) , \ldots , ~ F _ { N - 1 } ( t _ { 1 } )$ . Equation (32.16) is then used again to calculate $F _ { 2 } ( t _ { 2 } ) ,   F _ { 3 } ( t _ { 2 } ) , \ldots ,   F _ { N - 1 } ( t _ { 2 } ) ,$ , and so on, until $F _ { N - 1 } ( t _ { N - 1 } )$ is obtained. Note that as we move through time the zero curve gets shorter and shorter. For example, suppose each accrual period is 3 months and $N = 4 0$ . We start with a 10-year zero curve. At the 6-year point (at time $t _ { 2 4 } ) ,$ , the simulation gives us information on a 4-year zero curve.

The drift approximation that we have used (i.e., $F _ { i } ( t ) = F _ { i } ( t _ { j } )$ for $t _ { j } < t < t _ { j + 1 } )$ can be tested by valuing caplets using equation (32.16) and comparing the prices to those given by Black’s model. The value of $F _ { k } ( t _ { k } )$ is the realized rate for the time period between $t _ { k }$ and $t _ { k + 1 }$ and enables the caplet payoff at time $t _ { k + 1 }$ to be calculated. This payoff is discounted back to time zero, one accrual period at a time. The caplet value is the average of the discounted payoffs. The results of this type of analysis show that the cap values from Monte Carlo simulation are not significantly different from those given by Black’s model. This is true even when the accrual periods are 1 year in length and a very large number of trials is used.8 This suggests that the drift approximation is innocuous in most situations.

# Ratchet Caps, Sticky Caps, and Flexi Caps

The LIBOR market model can be used to value some types of nonstandard caps. Consider ratchet caps and sticky caps. These incorporate rules for determining how the cap rate for each caplet is set. In a ratchet cap it equals the LIBOR rate at the previous reset date plus a spread. In a sticky cap it equals the previous capped rate plus a spread. Suppose that the cap rate at time $t _ { j }$ is $K _ { j } ,$ , the LIBOR rate at time $t _ { j }$ is $R _ { j } ,$ , and the spread is s. In a ratchet cap, $K _ { j + 1 } \stackrel { \circ } { = } R _ { j } + \stackrel { \circ } { s }$ . In a sticky cap, $K _ { j + 1 } = \operatorname* { m i n } ( R _ { j } , K _ { j } ) + s .$ Tables 32.2 and 32.3 provide valuations of a ratchet cap and sticky cap using the LIBOR market model with one, two, and three factors, and LIBOR discounting. The principal is $100. The term structure is assumed to be flat at 5% per annum con-
<!-- page 771 -->

Table 32.2 Valuation of ratchet caplets.

<table><tbody><tr><td>Caplet start</td><td>One</td><td>Two</td><td>Three</td></tr><tr><td>time (years)</td><td>factor</td><td>factors</td><td>factors</td></tr><tr><td>1</td><td>0.196</td><td>0.194</td><td>0.195</td></tr><tr><td>2</td><td>0.207</td><td>0.207</td><td>0.209</td></tr><tr><td>3</td><td>0.201</td><td>0.205</td><td>0.210</td></tr><tr><td>4</td><td>0.194</td><td>0.198</td><td>0.205</td></tr><tr><td>5</td><td>0.187</td><td>0.193</td><td>0.201</td></tr><tr><td>6</td><td>0.180</td><td>0.189</td><td>0.193</td></tr><tr><td>7</td><td>0.172</td><td>0.180</td><td>0.188</td></tr><tr><td>8</td><td>0.167</td><td>0.174</td><td>0.182</td></tr><tr><td>9</td><td>0.160</td><td>0.168</td><td>0.175</td></tr><tr><td>10</td><td>0.153</td><td>0.162</td><td>0.169</td></tr></tbody></table>

as in Table 32.1. The interest rate is reset annually. The spread is 25 basis points applied to the annually compounded rate. Tables 32.4 and 32.5 show how the volatility was split into components when two- and three-factor models were used. The results are based on 100,000 Monte Carlo simulations incorporating the antithetic variable technique described in Section 21.7. The standard error of each price is about 0.001.

A third type of nonstandard cap is a flexi cap. This is like a regular cap except that there is a limit on the total number of caplets that can be exercised. Consider an annualpay flexi cap when the principal is $100, the term structure is flat at 5%, and the cap volatilities are as in Tables 32.1, 32.4, and 32.5. Suppose that all in-the-money caplets are exercised up to a maximum of five. With one, two, and three factors, the LIBOR market model gives the price of the instrument as 3.43, 3.58, and 3.61, respectively (see Problem 32.15 for other types of flexi caps).

Table 32.3 Valuation of sticky caplets.

<table><tbody><tr><td>Caplet start</td><td>One</td><td>Two</td><td>Three</td></tr><tr><td>time (years)</td><td>factor</td><td>factors</td><td>factors</td></tr><tr><td>1</td><td>0.196</td><td>0.194</td><td>0.195</td></tr><tr><td>2</td><td>0.336</td><td>0.334</td><td>0.336</td></tr><tr><td>3</td><td>0.412</td><td>0.413</td><td>0.418</td></tr><tr><td>4</td><td>0.458</td><td>0.462</td><td>0.472</td></tr><tr><td>5</td><td>0.484</td><td>0.492</td><td>0.506</td></tr><tr><td>6</td><td>0.498</td><td>0.512</td><td>0.524</td></tr><tr><td>7</td><td>0.502</td><td>0.520</td><td>0.533</td></tr><tr><td>8</td><td>0.501</td><td>0.523</td><td>0.537</td></tr><tr><td>9</td><td>0.497</td><td>0.523</td><td>0.537</td></tr><tr><td>10</td><td>0.488</td><td>0.519</td><td>0.534</td></tr></tbody></table>
<!-- page 772 -->

Table 32.4 Volatility components in two-factor model.

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\lambda_{k - 1,1} (\%) :$</td><td>14.10</td><td>19.52</td><td>16.78</td><td>17.11</td><td>15.25</td><td>14.06</td><td>12.65</td><td>13.06</td><td>12.36</td><td>11.63</td></tr><tr><td>$\lambda_{k - 1,2} (\%) :$</td><td>6.45</td><td>6.70</td><td>3.84</td><td>1.96</td><td>0.00</td><td>1.61</td><td>2.89</td><td>4.48</td><td>5.65</td><td>6.65</td></tr><tr><td>Total volatility (%):</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.2 2</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>

The pricing of a plain vanilla cap depends only on the total volatility and is independent of the number of factors. This is because the price of a plain vanilla caplet depends on the behavior of only one forward rate. The prices of caplets in the nonstandard instruments we have looked at are different in that they depend on the joint probability distribution of several different forward rates. As a result they do depend on the number of factors.

# Valuing European Swap Options

There is an analytic approximation for valuing European swap options in the LIBOR market model.9 Assume that LIBOR discounting is used. Let $T _ { 0 }$ be the maturity of the swap option and assume that the payment dates for the swap are $T _ { 1 } ,   T _ { 2 } , \ldots ,   T _ { N }$ . Define $\tau _ { i } = T _ { i + 1 } - T _ { i }$ . From equation (28.23), the swap rate at time t is given by

$$
s ( t ) = \frac { P ( t , T _ { 0 } ) - P ( t , T _ { N } ) } { \sum _ { i = 0 } ^ { N - 1 } \tau _ { i } P ( t , T _ { i + 1 } ) }
$$

It is also true that

$$
\frac { P ( t , T _ { i } ) } { P ( t , T _ { 0 } ) } = \prod _ { j = 0 } ^ { i - 1 } \frac { 1 } { 1 + \tau _ { j } G _ { j } ( t ) }
$$

Table 32.5 Volatility components in a three-factor model.

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\lambda_{k - 1,1} (\%) :$</td><td>13.65</td><td>19.28</td><td>16.72</td><td>16.98</td><td>14.85</td><td>13.95</td><td>12.61</td><td>12.90</td><td>11.97</td><td>10.97</td></tr><tr><td>$\lambda_{k - 1,2} (\%) :$</td><td>6.62</td><td>7.02</td><td>4.06</td><td>2.06</td><td>0.00</td><td>1.69</td><td>3.06</td><td>4.70</td><td>5.81</td><td>6.66</td></tr><tr><td>$\lambda_{k - 1,3} (\%) :$</td><td>3.19</td><td>2.25</td><td>0.00</td><td>1.98</td><td>3.47</td><td>1.63</td><td>0.00</td><td>1.51</td><td>2.80</td><td>3.84</td></tr><tr><td>Total volatility (%):</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.22</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>
<!-- page 773 -->

for $1 \leqslant i \leqslant N ,$ , where $G _ { j } ( t )$ is the forward rate at time t for the period between $T _ { j }$ and $T _ { j + 1 }$ . These two equations together define a relationship between $s ( t )$ and the $G _ { j } ( t ) \dot { }$ . Applying Itoˆ ’s lemma (see Problem 32.12), the variance $V ( t )$ of the swap rate $s ( t )$ is given by

$$
V(t) = \sum_{q = 1}^{p} \left[ \sum_{k = 0}^{N - 1} \frac{\tau_{k} \beta_{k, q}(t) G_{k}(t) \gamma_{k}(t)}{1 + \tau_{k} G_{k}(t)} \right]^{2}\tag{ð32:17Þ}
$$

where

$$
\gamma_{k}(t)=\frac{\prod_{j = 0}^{N - 1}[1 + \tau_{j}G_{j}(t)]}{\prod_{j = 0}^{N - 1}[1 + \tau_{j}G_{j}(t)] - 1} - \frac{\sum_{i = 0}^{k - 1}\tau_{i}\prod_{j = i + 1}^{N - 1}[1 + \tau_{j}G_{j}(t)]}{\sum_{i = 0}^{N - 1}\tau_{i}\prod_{j = i + 1}^{N}[1 + \tau_{j}G_{j}(t)]}
$$

and $\beta _ { j , q } ( t )$ is the qth component of the volatility of $G _ { j } ( t )$ . We approximate VðtÞ by setting $\dot { \boldsymbol { G } } _ { j } ( t ) = \boldsymbol { G } _ { j } ( 0 )$ for all $j$ and t. The swap volatility that is substituted into the standard market model for valuing a swaption is then

$$
\sqrt { \frac { 1 } { T _ { 0 } } \int _ { t = 0 } ^ { T _ { 0 } }   V ( t )   d t }
$$

or

$$
\sqrt{\frac{1}{T_{0}}\int_{t = 0}^{T_{0}}\sum_{q = 1}^{p}\left\lbrack \sum_{k = 0}^{N - 1}\frac{\tau_{k}\beta_{k,q}(t)G_{k}(0)\gamma_{k}(0)}{1 + \tau_{k}G_{k}(0)} \right\rbrack^{2}dt}\tag{ð32:18Þ}
$$

In the situation where the length of the accrual period for the swap underlying the swaption is the same as the length of the accrual period for a cap, $\beta _ { k , q } ( t )$ is the qth component of volatility of a cap forward rate when the time to maturity is $T _ { k } - t .$ . This can be looked up in a table such as Table 32.5

The accrual periods for the swaps underlying broker quotes for European swap options do not always match the accrual periods for the caps and floors underlying broker quotes. For example, in the United States, the benchmark caps and floors have quarterly resets, while the swaps underlying the benchmark European swap options have semiannual resets. Fortunately, the valuation result for European swap options can be extended to the situation where each swap accrual period includes M subperiods that could be accrual periods in a typical cap. Define $\tau _ { j , m }$ as the length of the mth subperiod in the jth accrual period so that

$$
\tau _ { j } = \sum _ { m = 1 } ^ { M } \tau _ { j , m }
$$

Define $G _ { j , m } ( t )$ as the forward rate observed at time t for the $\tau _ { j , m }$ accrual period. Because

$$
1 + \tau _ { j } G _ { j } ( t ) = \prod _ { m = 1 } ^ { M } [ 1 + \tau _ { j , m } G _ { j , m } ( t ) ]
$$

the analysis leading to equation (32.18) can be modified so that the volatility of $s ( t )$ is obtained in terms of the volatilities of the $G _ { j , m } ( t )$ rather than the volatilities of the $G _ { j } ( t )$ .
<!-- page 774 -->

The swap volatility to be substituted into the standard market model for valuing a swap option proves to be (see Problem 32.13)

$$
\sqrt{\frac{1}{T_{0}}\int_{t=0}^{T_{0}}\sum_{q=1}^{p}\left[\sum_{k=n}^{N-1}\sum_{m=1}^{M}\frac{\tau_{k,m}\beta_{k,m,q}(t)G_{k,m}(0)\gamma_{k}(0)}{1+\tau_{k,m}G_{k,m}(0)}\right]^{2}dt}\tag{ð32:19Þ}
$$

Here $\beta _ { j , m , q } ( t )$ is the qth component of the volatility of $G _ { j , m } ( t )$ . It is the qth component of the volatility of a cap forward rate when the time to maturity is from t to the beginning of the mth subperiod in the $( T _ { j } , T _ { j + 1 } )$ swap accrual period.

The expressions (32.18) and (32.19) for the swap volatility do involve the approximations that $G _ { j } ( t ) = G _ { j } ( 0 )$ and $G _ { j , m } ( t ) = G _ { j , m } ( 0 )$ . Hull and White compared the prices of European swap options calculated using equations (32.18) and (32.19) with the prices calculated from a Monte Carlo simulation and found the two to be very close. Once the LIBOR market model has been calibrated, equations (32.18) and (32.19) therefore provide a quick way of valuing European swap options. Analysts can determine whether European swap options are overpriced or underpriced relative to caps. As we shall see shortly, they can also use the results to calibrate the model to the market prices of swap options. The analysis can be extended to cover OIS discounting.

# Calibrating the Model

The variable $\Lambda _ { j }$ is the volatility at time t of the forward rate $F _ { j }$ for the period between $t _ { k }$ and $t _ { k + 1 }$ when there are $j$ whole accrual periods between t and $t _ { k } .$ To calibrate the LIBOR market model, it is necessary to determine the $\Lambda _ { j }$ and how they are split into $\lambda _ { j , q } .$ . The $\Lambda ^ { \flat } \mathfrak { s }$ s are usually determined from current market data, whereas the split into $\lambda ^ { \prime } s$ is determined from historical data.

Consider first the determination of the $\lambda ^ { \prime } s$ from the $\Lambda ^ { \prime } \mathbf { s }$ . A principal components analysis (see Section 22.9) on forward rate data can be used. The model is

$$
\Delta F _ { j } = \sum _ { q = 1 } ^ { M } \alpha _ { j , q } x _ { q } ,
$$

where $M$ is the total number of factors (which equals the number of different forward rates), $\Delta F _ { j }$ is the change in the jth forward rate $F _ { j } , \alpha _ { j , q }$ is the factor loading for the jth forward rate and the qth factor, $x _ { q }$ is the factor score for the qth factor. Define $s _ { q }$ as the standard deviation of the $q \mathrm { t h }$ factor score. If the number of factors used in the LIBOR market model, $p ,$ is equal to the total number of factors, M, it is correct to set

$$
\lambda _ { j , q } = \alpha _ { j , q }   s _ { q }
$$

for $1 \leqslant j , q \leqslant M$ . When, as is usual, $p < M$ , the $\lambda _ { j , q }$ must be scaled so that

$$
\Lambda _ { j } = \sqrt { \sum _ { q = 1 } ^ { p } \lambda _ { j , q } ^ { 2 } }
$$

This involves setting

$$
\lambda _ { j , q } = \frac { \Lambda _ { j }   s _ { q }   \alpha _ { j , q } } { \sqrt { \sum _ { q = 1 } ^ { p } s _ { q } ^ { 2 }   \alpha _ { j , q } ^ { 2 } } }\tag{ð32:20Þ}
$$
<!-- page 775 -->

Consider next the estimation of the $\Lambda ^ { \flat } \mathbf { s } .$ . Equation (32.11) provides one way that they can be theoretically determined so that they are consistent with caplet prices. In practice, this is not usually used because it often leads to wild swings in the $\Lambda ^ { \flat } \mathbf { s }$ and sometimes there is no set of $\Lambda ^ { \flat } \mathbf { s }$ exactly consistent with cap quotes. A commonly used calibration procedure is similar to that described in Section 31.8. Suppose that $U _ { i }$ is the market price of the ith calibrating instrument (typically a cap or European swaption) and $V _ { i }$ is the model price. The Λ's are chosen to minimize

$$
\sum _ { i } ( U _ { i } - V _ { i } ) ^ { 2 } + P _ { i }
$$

where $P$ is a penalty function chosen to ensure that the $\Lambda ^ { \flat } \mathbf { s }$ are ‘‘well behaved.’’ Similarly to Section 31.8, P might have the form

$$
P = \sum _ { i } w _ { 1 , i } ( \Lambda _ { i + 1 } - \Lambda _ { i } ) ^ { 2 } + \sum _ { i } w _ { 2 , i } ( \Lambda _ { i + 1 } + \Lambda _ { i - 1 } - 2 \Lambda _ { i } ) ^ { 2 }
$$

When the calibrating instrument is a European swaption, formulas (32.18) and (32.19) make the minimization feasible using the Levenberg–Marquardt procedure. Equation (32.20) is used to determine the $\lambda \mathbf { s }$ from the $\Lambda ^ { \flat } \mathbf { s }$ .

# Volatility Skews

Brokers provide quotes on caps that are not at the money as well as on caps that are at the money. In some markets a volatility skew is observed, that is, the quoted (Black) volatility for a cap or a floor is a declining function of the strike price. This can be handled using the CEV model. (See Section 27.1 for the application of the CEV model to equities.) The model is

$$
d F _ { i } ( t ) = \cdots + \sum _ { q = 1 } ^ { p } \zeta _ { i , q } ( t ) F _ { i } ( t ) ^ { \alpha }   d z _ { q } ,\tag{ð32:21Þ}
$$

where $\alpha$ is a constant $( 0 < \alpha < 1 )$ . It turns out that this model can be handled very similarly to the lognormal model. Caps and floors can be valued analytically using the cumulative noncentral $\chi ^ { 2 }$ distribution. There are similar analytic approximations to those given above for the prices of European swap options.10

# Bermudan Swap Options

A popular interest rate derivative is a Bermudan swap option. This is a swap option that can be exercised on some or all of the payment dates of the underlying swap. Bermudan swap options are difficult to value using the LIBOR market model because the LIBOR market model relies on Monte Carlo simulation and it is difficult to evaluate early exercise decisions when Monte Carlo simulation is used. Fortunately, the procedures described in Section 27.8 can be used. Longstaff and Schwartz apply the least-squares approach when there are a large number of factors. The value of not exercising on a particular payment date is assumed to be a polynomial function of the
<!-- page 776 -->

values of the factors.11 Andersen shows that the optimal early exercise boundary approach can be used. He experiments with a number of ways of parameterizing the early exercise boundary and finds that good results are obtained when the early exercise decision is assumed to depend only on the intrinsic value of the option.12. Most traders value Bermudan options using one of the one-factor no-arbitrage models discussed in Chapter 31. However, the accuracy of one-factor models for pricing Bermudan swap options has been a controversial issue.13

# 32.3 HANDLING MULTIPLE ZERO CURVES

The models in Chapters 29 to 31 and those considered so far in this chapter assume that only one yield curve is required to value an interest rate derivative. Prior to the credit crisis that started in 2007, this was often the case. For many derivatives, both the payoffs and the discount factors were calculated from the LIBOR/swap zero curve. As explained in Chapter 9, it is now usual to use the OIS zero curve as the risk-free zero curve for discounting—at least when collateralized transactions are being valued. This means that more than one zero curve must be modeled for derivatives such as swaps, interest rate caps, and swaptions whose payoffs depend on LIBOR. A LIBOR zero curve is necessary to calculate the payoffs; the OIS zero curve is necessary for discounting.

If we model both the OIS zero curve and the LIBOR/swap zero curve, and assume that banks can risklessly borrow or lend at the rates given by either curve, it is not possible to assume, as we have done up to now, that there is no arbitrage in financial markets. Banks can borrow at the OIS rate and lend at LIBOR to lock in a profit. The alternative is to model credit risk and liquidity risk so that the spread between LIBOR and OIS is explained. Unfortunately, this adds a huge layer of complexity and makes models very difficult to use. Practitioners have therefore decided to model LIBOR and OIS separately, without explicitly considering default risk and liquidity risk, and ignoring the arbitrage opportunities created by the use of more than one zero curve.

It might be thought that there is a single LIBOR curve. If we knew what the process for the instantaneous LIBOR short rate was, we would, as explained in Chapter 31, know the complete LIBOR zero curve. Prior to the credit crisis, this was a reasonable assumption. Since the crisis, as mentioned in Section 9.3, practitioners calculate separate zero curves from instruments dependent on 1-month, 3-month, 6-month, and 12-month LIBOR rates. These zero curves are not the same.14 This means that in practice at least five different zero curves are used by derivatives desks for LIBOR-based products.
<!-- page 777 -->

Modeling the OIS zero curve is in principle straightforward. Either the model-of-short-rate approach in Chapter 31 or the HJM/LMM framework discussed in this chapter can be used. (The ‘‘LIBOR market model’’ then becomes the ‘‘OIS market model.’’) In Section 9.3, we explained that forward LIBOR rates calculated when OIS discounting is used are not the same as forward LIBOR rates when LIBOR discounting is used. This is an important point, sometimes overlooked by practitioners. Define $F _ { \mathrm { L D } } ( t , t _ { 1 } , t _ { 2 } )$ as the forward LIBOR at time t for the period between $t _ { 1 }$ and $t _ { 2 }$ when LIBOR discounting is used and $F _ { \mathrm { O D } } ( t , t _ { 1 } , t _ { 2 } )$ as the same when OIS discounting is used. Examples 9.2 and 9.3 indicate how the $F _ { \mathrm { L D } } ( t , t _ { 1 } , t _ { 2 } )$ and $F _ { \mathrm { O D } } ( t , t _ { 1 } , t _ { 2 } )$ can be bootstrapped from LIBOR-for-fixed swap quotes.15 Define $P _ { \mathrm { L D } } ( t , T )$ as the price at time t of a zero-coupon bond maturing at time T when LIBOR discounting is used and $P _ { \mathrm { O D } } ( t , T )$ as the same when OIS discounting is used. From Section 28.4, $F _ { \mathrm { L D } } ( t , t _ { 1 } , t _ { 2 } )$ is a martingale in a world that is forward risk-neutral with respect to $P _ { \mathrm { L D } } ( t , t _ { 2 } ) ,$ so that it equals the expected LIBOR rate between $t _ { 1 }$ and $t _ { 2 }$ in this world. We have used this result to value caplets under LIBOR discounting (see Section 29.2). However, $F _ { \mathrm { L D } } ( t , t _ { 1 } , t _ { 2 } )$ is not in general a martingale in a world that is forward risk-neutral with respect to $P _ { \mathrm { O D } } ( t , t _ { 2 } )$ . When using OIS discounting it is necessary to work with $F _ { \mathrm { O D } } ( t , t _ { 1 } , t _ { 2 } )$ , not $F _ { \mathrm { L D } } ( t , t _ { 1 } , t _ { 2 } )$ . This is because $F _ { \mathrm { O D } } ( t , t _ { 1 } , t _ { 2 } )$ is a martingale in a world that is forward risk-neutral with respect to $P _ { \mathrm { O D } } ( t , t _ { 2 } )$ , so that it equals the expected LIBOR rate between $t _ { 1 }$ and $t _ { 2 }$ in this world.

As explained in Chapter 9, to value a swap under OIS discounting we assume that the forward rates, $F _ { \mathrm { O D } } ( t , t _ { 1 } , t _ { 2 } )$ , are realized and discount at OIS rates. To value caplets and floorlets, we can use equations (29.7) and (29.8), but, as explained in Section 29.4, we have to be careful to define variables appropriately. The variable $F _ { k }$ in these equations is $F _ { \mathrm { O D } } ( 0 , t _ { k } , t _ { k + 1 } )$ and the variable $P ( 0 , t _ { k + 1 } )$ in the equations is $P _ { \mathrm { O D } } ( 0 , t _ { k + 1 } )$ . The volatility $\sigma _ { k } ,$ which is usually implied from market prices, may depend on whether LIBOR or OIS discounting is used.

Similar arguments can be used to value swaptions under OIS discounting. Equations (29.10) and (29.11) can be used provided that we set

$$
A = \frac { 1 } { m } \sum _ { i = 1 } ^ { m n } P _ { \mathrm { O D } } ( 0 , T _ { i } ) ,
$$

and calculate the forward swap rate from the ${ F _ { \mathrm { O D } } } ^ { \mathrm { { ' } } } \mathrm { { s } }$ rather than the $F _ { \mathrm { L D } } { } ^ { \flat } \mathrm { s } .$ . Again implied volatilities may depend on whether LIBOR or OIS discounting is used.

DerivaGem 3.00 values swaps, caps/floors, and swaptions with either LIBOR or OIS discounting.

To value more complex products, it is often necessary to model the LIBOR and OIS zero curves simultaneously. A number of researchers have suggested ways this can be done. One approach is to model the evolution of the two curves separately, e.g., by assuming that LIBOR and OIS short rates follow correlated stochastic processes. This has the disadvantage that OIS rates can exceed the corresponding LIBOR rates. A better idea is to use either the model-of-short-rate approach in Chapter 31 or the HJM/LMM framework discussed in this chapter to model OIS rates. The term structure of the spread of LIBOR over OIS can then be modeled separately as a nonnegative variable. The
<!-- page 778 -->

simplest approach is to assume that the spread equals the forward spread. For a stochastic spread model, we know that the forward LIBOR, $F _ { \mathrm { O D } } ( t , t _ { i } , t _ { i + 1 } )$ , is a martingale in a world that is forward risk-neutral with respect to $P _ { \mathrm { O D } } ( t , t _ { i + 1 } )$ . The forward OIS between $t _ { i }$ and $t _ { i + 1 }$ is also a martingale in this world. The spread (i.e., difference between the two) is therefore a martingale in the world.

The model for forward spreads can be based on one or more factors similarly to the models in equations (32.10) and (32.15) for forward interest rates, so that16

$$
\cfrac { d F _ { k } ( t ) } { F _ { k } ( t ) } = \cdots + \sum _ { q = 1 } ^ { p } \zeta _ { k , q } ( t ) d z _ { q } ,
$$

where, for the purposes of this equation, we define $F _ { k } ( t )$ as the forward spread between times $t _ { k }$ and $t _ { k + 1 }$ as seen at time t and $\zeta _ { k , q }$ as the qth component of the volatility of this forward spread. All the results given in Section 32.2 for calculating the process followed by interest rates under the rolling forward risk-neutral measure then apply to spreads.

# 32.4 AGENCY MORTGAGE-BACKED SECURITIES

One application of the models presented in this chapter is to the agency mortgagebacked security (agency MBS) market in the United States.

An agency MBS is similar to the ABS considered in Chapter 8 except that payments are guaranteed by a government-related agency such as the Government National Mortgage Association (GNMA) or the Federal National Mortgage Association (FNMA) so that investors are protected against defaults. This makes an agency MBS sound like a regular fixed-income security issued by the government. In fact, there is a critical difference between an agency MBS and a regular fixed-income investment. This difference is that the mortgages in an agency MBS pool have prepayment privileges. These prepayment privileges can be quite valuable to the householder. In the United States, mortgages typically last for 30 years and can be prepaid at any time. This means that the householder has a 30-year American-style option to put the mortgage back to the lender at its face value.

Prepayments on mortgages occur for a variety of reasons. Sometimes interest rates fall and the owner of the house decides to refinance at a lower rate. On other occasions, a mortgage is prepaid simply because the house is being sold. A critical element in valuing an agency MBS is the determination of what is known as the prepayment function. This is a function describing expected prepayments on the underlying pool of mortgages at a time t in terms of the yield curve at time t and other relevant variables.

A prepayment function is very unreliable as a predictor of actual prepayment experience for an individual mortgage. When many similar mortgage loans are combined in the same pool, there is a ‘‘law of large numbers’’ effect at work and prepayments can be predicted more accurately from an analysis of historical data. As mentioned, prepayments are not always motivated by pure interest rate considerations. Nevertheless, there is a tendency for prepayments to be more likely when interest rates are low than when they are high. This means that investors require a higher rate of interest on an agency MBS than on other fixed-income securities to compensate for the prepayment options they have written.
<!-- page 779 -->

# Collateralized Mortgage Obligations

The simplest type of agency MBS is referred to as a pass-through. All investors receive the same return and bear the same prepayment risk. Not all mortgage-backed securities work in this way. In a collateralized mortgage obligation (CMO) the investors are divided into a number of classes and rules are developed for determining how principal repayments are channeled to different classes. A CMO creates classes of securities that bear different amounts of prepayment risk in the same way that the ABS considered in Chapter 8 creates classes of securities bearing different amounts of credit risk.

As an example of a CMO, consider an agency MBS where investors are divided into three classes: class A, class B, and class C. All the principal repayments (both those that are scheduled and those that are prepayments) are channeled to class A investors until investors in this class have been completely paid off. Principal repayments are then channeled to class B investors until these investors have been completely paid off. Finally, principal repayments are channeled to class C investors. In this situation, class A investors bear the most prepayment risk. The class A securities can be expected to last for a shorter time than the class B securities, and these, in turn, can be expected to last less long than the class C securities.

The objective of this type of structure is to create classes of securities that are more attractive to institutional investors than those created by a simpler pass-through MBS. The prepayment risks assumed by the different classes depend on the par value in each class. For example, class C bears very little prepayment risk if the par values in classes A, B, and C are 400, 300, and 100, respectively. Class C bears rather more prepayment risk in the situation where the par values in the classes are 100, 200, and 500.

The creators of mortgage-backed securities have created many more exotic structures than the one we have just described. Business Snapshot 32.1 gives an example.

# Valuing Agency Mortgage-Backed Securities

Agency MBSs are usually valued by modeling the behavior of Treasury rates using Monte Carlo simulation. The HJM/LMM approach can be used. Consider what happens on one simulation trial. Each month, expected prepayments are calculated from the current yield curve and the history of yield curve movements. These prepayments determine the expected cash flows to the holder of the agency MBS and the cash flows are discounted at the Treasury rate plus a spread to time zero to obtain a sample value for the agency MBS. An estimate of the value of the agency MBS is the average of the sample values over many simulation trials.

# Option-Adjusted Spread

In addition to calculating theoretical prices for mortgage-backed securities and other bonds with embedded options, traders also like to compute what is known as the option-adjusted spread (OAS). This is a measure of the spread over the yields on government Treasury bonds provided by the instrument when all options have been taken into account.

To calculate an OAS for an instrument, it is priced as described above using Treasury rates plus a spread for discounting. The price of the instrument given by the model is
<!-- page 780 -->

# Business Snapshot 32.1 IOs and POs

In what is known as a stripped MBS, principal payments are separated from interest payments. All principal payments are channeled to one class of security, known as a principal only (PO). All interest payments are channeled to another class of security known as an interest only (IO). Both IOs and POs are risky investments. As prepayment rates increase, a PO becomes more valuable and an IO becomes less valuable. As prepayment rates decrease, the reverse happens. In a PO, a fixed amount of principal is returned to the investor, but the timing is uncertain. A high rate of prepayments on the underlying pool leads to the principal being received early (which is, of course, good news for the holder of the PO). A low rate of prepayments on the underlying pool delays the return of the principal and reduces the yield provided by the PO. In the case of an IO, the total of the cash flows received by the investor is uncertain. The higher the rate of prepayments, the lower the total cash flows received by the investor, and vice versa.

compared to the price in the market. A series of iterations is then used to determine the value of the spread that causes the model price to be equal to the market price. This spread is the OAS.

# SUMMARY

The HJM and LMM models provide approaches to valuing interest rate derivatives that give the user complete freedom in choosing the volatility term structure. The LMM model has two key advantages over the HJM model. First, it is developed in terms of the forward rates that determine the pricing of caps, rather than in terms of instantaneous forward rates. Second, it is relatively easy to calibrate to the price of caps or European swap options. The HJM and LMM models both have the disadvantage that they cannot be represented as recombining trees. In practice, this means that they must usually be implemented using Monte Carlo simulation and require much more computation time than the models in Chapter 31.

Since the credit crisis that started in 2007, the OIS rate has been used as the risk-free discount rate for collateralized derivatives. This means that the valuation procedures for interest rates swaps, caps/floors, and swaptions must be adjusted so that OIS rates are used as discount rates and forward interest rates and swap rates are calculated using the appropriate forward risk-neutral measures. For more complicated instruments, it is necessary to model the joint evolution of the OIS zero curve and the LIBOR zero curve.

The agency mortgage-backed security market in the United States has given birth to many exotic interest rate derivatives: CMOs, IOs, POs, and so on. These instruments provide cash flows to the holder that depend on the prepayments on a pool of mortgages. These prepayments depend on, among other things, the level of interest rates. Because they are heavily path dependent, agency mortgage-backed securities usually have to be valued using Monte Carlo simulation. These are, therefore, ideal candidates for applications of the HJM and LMM models.
<!-- page 781 -->

# FURTHER READING

Andersen, L., ‘‘A Simple Approach to the Pricing of Bermudan Swaption in the Multi-Factor LIBOR Market Model,’’ The Journal of Computational Finance, 3, 2 (2000): 5–32.

Andersen, L., and J. Andreasen, ‘‘Volatility Skews and Extensions of the LIBOR Market Model,’’ Applied Mathematical Finance, 7, 1 (March 2000): 1–32.

Andersen, L., and V. Piterbarg, Interest Rate Modeling, Vols. I–III. New York: Atlantic Financial Press, 2010.

Brace A., D. Gatarek, and M. Musiela ‘‘The Market Model of Interest Rate Dynamics,’’ Mathematical Finance, 7, 2 (1997): 127–55.

Duffie, D. and R. Kan, ‘‘A Yield-Factor Model of Interest Rates,’’ Mathematical Finance 6, 4 (1996), 379–406.

Heath, D., R. Jarrow, and A. Morton, ‘‘Bond Pricing and the Term Structure of Interest Rates: A Discrete Time Approximation,’’ Journal of Financial and Quantitative Analysis, 25, 4 (December 1990): 419–40.

Heath, D., R. Jarrow, and A. Morton, ‘‘Bond Pricing and the Term Structure of the Interest Rates: A New Methodology,’’ Econometrica, 60, 1 (1992): 77–105.

Hull, J., and A. White, ‘‘Forward Rate Volatilities, Swap Rate Volatilities, and the Implementation of the LIBOR Market Model,’’ Journal of Fixed Income, 10, 2 (September 2000): 46–62.

Jamshidian, F., ‘‘LIBOR and Swap Market Models and Measures,’’ Finance and Stochastics, 1 (1997): 293–330.

Jarrow, R. A., and S.M. Turnbull, ‘‘Delta, Gamma, and Bucket Hedging of Interest Rate Derivatives,’’ Applied Mathematical Finance, 1 (1994): 21–48.

Mercurio, F., and Z. Xie, ‘‘The Basis Goes Stochastic,’’ Risk, 25, 12 (December 2012): 78–83.

Miltersen, K., K. Sandmann, and D. Sondermann, ‘‘Closed Form Solutions for Term Structure Derivatives with Lognormal Interest Rates,’’ Journal of Finance, 52, 1 (March 1997): 409–30.

Rebonato, R., Modern Pricing of Interest Rate Derivatives: The LIBOR Market Model and Beyond. Princeton Umiversity Press, 2002.

# Practice Questions (Answers in Solutions Manual)

32.1. Explain the difference between a Markov and a non-Markov model of the short rate.

32.2. Prove the relationship between the drift and volatility of the forward rate for the multifactor version of HJM in equation (32.6).

32.3. ‘‘When the forward rate volatility sðt; TÞ in HJM is constant, the Ho–Lee model results.’’ Verify that this is true by showing that HJM gives a process for bond prices that is consistent with the Ho–Lee model in Chapter 31.

32.4. ‘‘When the forward rate volatility, sðt; TÞ, in HJM is $\sigma e ^ { - a ( T - t ) }$ , the Hull–White model results.’’ Verify that this is true by showing that HJM gives a process for bond prices that is consistent with the Hull–White model in Chapter 31.

32.5. What is the advantage of LMM over HJM?

32.6. Provide an intuitive explanation of why a ratchet cap increases in value as the number of factors increase.

32.7. Show that equation (32.10) reduces to (32.4) as the $\delta _ { i }$ tend to zero.

32.8. Explain why a sticky cap is more expensive than a similar ratchet cap.
<!-- page 782 -->

32.9. Explain why IOs and POs have opposite sensitivities to the rate of prepayments.

32.10. ‘‘An option adjusted spread is analogous to the yield on a bond.’’ Explain this statement.

32.11. Prove equation (32.15).

32.12. Prove the formula for the variance VðTÞ of the swap rate in equation (32.17).

32.13. Prove equation (32.19).

# Further Questions

32.14. In an annual-pay cap, the Black volatilities for at-the-money caplets which start in 1, 2, 3, and 5 years and end 1 year later are 18%, 20%, 22%, and 20%, respectively. Estimate the volatility of a 1-year forward rate in the LIBOR Market Model when the time to maturity is (a) 0 to 1 year, (b) 1 to 2 years, (c) 2 to 3 years, and (d) 3 to 5 years. Assume that the zero curve is flat at 5% per annum (annually compounded). Use DerivaGem with LIBOR discounting to estimate flat volatilities for 2-, 3-, 4-, 5-, and 6-year at-the-money caps.

32.15. In the flexi cap considered in Section 32.2 the holder is obligated to exercise the first N in-the-money caplets. After that no further caplets can be exercised. (In the example, N ¼ 5.) Two other ways that flexi caps are sometimes defined are:

(a) The holder can choose whether any caplet is exercised, but there is a limit of N on the total number of caplets that can be exercised.

(b) Once the holder chooses to exercise a caplet all subsequent in-the-money caplets must be exercised up to a maximum of N.

Discuss the problems in valuing these types of flexi caps. Of the three types of flexi caps, which would you expect to be most expensive? Which would you expect to be least expensive?
