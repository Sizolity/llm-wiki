<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 763-782 | Chapter 32. HJM, LMM, and multiple zero curves | engine: OXR API -->

<!-- page 763 -->

![](../images/a30b48f16cf3cf4204e6c2d9.png)

# CHAPTER 32

# HJM, LMM, and Multiple Zero Curves

The interest rate models discussed in Chapter 31 are widely used for pricing instruments when the simpler models in Chapter 29 are inappropriate. They are easy to implement and, if used carefully, can ensure that most nonstandard interest rate derivatives are priced consistently with actively traded instruments such as interest rate caps, European swap options, and European bond options. Two limitations of the models are:

1. Most involve only one factor (i.e., one source of uncertainty).

2. They do not give the user complete freedom in choosing the volatility structure.

By making the parameters $a$ and $\sigma$ functions of time, an analyst can use the models so that they fit the volatilities observed in the market today, but as mentioned in Section 31.8 the volatility term structure is then nonstationary. The volatility structure in the future is liable to be quite different from that observed in the market today.

This chapter discusses some general approaches to building term structure models that give the user more flexibility in specifying the volatility environment and allow several factors to be used. When OIS discounting is used, it is often necessary to develop a model describing the evolution of two (or more) yield curves (e.g., the LIBOR zero curve and the OIS zero curve). This chapter discusses how this can be done.

This chapter also covers the agency mortgage-backed security market in the United States and describes how some of the ideas presented in the chapter can be used to price instruments in that market.

# 32.1 THE HEATH, JARROW, AND MORTON MODEL

In 1990 David Heath, Bob Jarrow, and Andy Morton (HJM) published an important paper describing the no-arbitrage conditions that must be satisfied by a model of the yield curve.$^{1}$ To describe their model, we will use the following notation:

$P(t,T)$: Price at time $t$ of a risk-free zero-coupon bond with principal $1$ maturing at time $T$

[^12]: ¹ See D. Heath, R. A. Jarrow, and A. Morton, “Bond Pricing and the Term Structure of Interest Rates: A New Methodology,” Econometrica, 60, 1 (1992): 77–105.

<!-- page 764 -->

$\Omega_{t}$: Vector of past and present values of interest rates and bond prices at time $t$ that are relevant for determining bond price volatilities at that time

$v(t,T,\Omega_{t})$: Volatility of $P(t,T)$

$f(t,T_{1},T_{2})$ : Forward rate as seen at time $t$ for the period between time $T_{1}$ and time $T_{2}$

$F(t,T)$: Instantaneous forward rate as seen at time $t$ for a contract maturing at time $T$

$r(t)$: Short-term risk-free interest rate at time $t$

$dz(t)$: Wiener process driving term structure movements.

# Processes for Zero-Coupon Bond Prices and Forward Rates

We start by assuming there is just one factor and will use the traditional risk-neutral world. A zero-coupon bond is a traded security providing no income. Its return in the traditional risk-neutral world must therefore be $r$. This means that its stochastic process has the form

$$
dP(t,T)=r(t)P(t,T)dt+v(t,T,\Omega_{t})P(t,T)dz(t)\tag{32.1}
$$

As the argument $\Omega_{t}$ indicates, the zero-coupon bond's volatility $v$ can be, in the most general form of the model, any well-behaved function of past and present interest rates and bond prices. Because a bond's price volatility declines to zero at maturity, we must have$^{2}$

$$
v(t,t,\Omega_{t})=0
$$

From equation (4.5), the forward rate $f(t,T_{1},T_{2})$ can be related to zero-coupon bond prices as follows:

$$
f(t,T_{1},T_{2})=\frac{\ln[P(t,T_{1})]-\ln[P(t,T_{2})]}{T_{2}-T_{1}}\tag{32.2}
$$

From equation (32.1) and Itô's lemma,

$$
d\ln[P(t,T_{1})]=\left[r(t)-\frac{v(t,T_{1},\Omega_{t})^{2}}{2}\right]dt+v(t,T_{1},\Omega_{t})dz(t)
$$

and

$$
d\ln[P(t,T_{2})]=\left[r(t)-\frac{v(t,T_{2},\Omega_{t})^{2}}{2}\right]dt+v(t,T_{2},\Omega_{t})dz(t)
$$

so that from equation (32.2)

$$
df(t,T_{1},T_{2})=\frac{v(t,T_{2},\Omega_{t})^{2}-v(t,T_{1},\Omega_{t})^{2}}{2(T_{2}-T_{1})dt+\frac{v(t,T_{1},\Omega_{t})-v(t,T_{2},\Omega_{t})}{T_{2}-T_{1}}dz(t)\tag{32.3}
$$

Equation (32.3) shows that the risk-neutral process for $f$ depends solely on the $v$'s. It depends on $r$ and the $P$'s only to the extent that the $v$'s themselves depend on these variables.

[^24]: $^{2}$ The $v(t,t,\Omega_{t})=0$ condition is equivalent to the assumption that all discount bonds have finite drifts at all times. If the volatility of the bond does not decline to zero at maturity, an infinite drift may be necessary to ensure that the bond's price equals its face value at maturity.

<!-- page 765 -->

When we put $T_{1}=T$ and $T_{2}=T+\Delta T$ in equation (32.3) and then take limits as $\Delta T$ tends to zero, $f(t,T_{1},T_{2})$ becomes $F(t,T)$, the coefficient of $dz(t)$ becomes $-v_{T}(t,T,\Omega_{t})$, and the coefficient of $dt$ becomes

$$
\frac{1}{2}\frac{\partial[v(t,T,\Omega_{t})^{2}]}{\partial T}=v(t,T,\Omega_{t})v_{T}(t,T,\Omega_{t})
$$

where the subscript to $v$ denotes a partial derivative. It follows that

$$
dF(t,T)=v(t,T,\Omega_{t})v_{T}(t,T,\Omega_{t})dt-v_{T}(t,T,\Omega_{t})dz(t)\tag{32.4}
$$

Once the function $v(t,T,\Omega_{t})$ has been specified, the risk-neutral processes for the $F(t,T)$'s are known.

Equation (32.4) shows that there is a link between the drift and standard deviation of an instantaneous forward rate. This is the key HJM result. Integrating $v_{\tau}(t,\tau,\Omega_{t})$ between $\tau=t$ and $\tau=T$ leads to

$$
v(t,T,\Omega_{t})-v(t,t,\Omega_{t})=\int_{t}^{T}v_{\tau}(t,\tau,\Omega_{t})d\tau
$$

Because $v(t,t,\Omega_{t})=0$, this becomes

$$
v(t,T,\Omega_{t})=\int_{t}^{T}v_{\tau}(t,\tau,\Omega_{t})d\tau
$$

If $m(t,T,\Omega_{t})$ and $s(t,T,\Omega_{t})$ are the instantaneous drift and standard deviation of $F(t,T)$, so that

$$
dF(t,T)=m(t,T,\Omega_{t})dt+s(t,T,\Omega_{t})dz
$$

then it follows from equation (32.4) that

$$
m(t,T,\Omega_{t})=s(t,T,\Omega_{t})\int_{t}^{T}s(t,\tau,\Omega_{t})d\tau\tag{32.5}
$$

This is the HJM result.

The process for the short rate $r$ in the general HJM model is non-Markov. This means that the process for $r$ at a future time $t$ depends on the path followed by $r$ between now and time $t$ as well as on the the value of $r$ at time $t$.$^{3}$ This is the key problem in implementing a general HJM model. Monte Carlo simulation has to be used. It is difficult to use a tree to represent term structure movements because the tree is usually nonrecombining. Assuming the model has one factor and the tree is binomial as in Figure 32.1, there are $2^{n}$ nodes after $n$ time steps (when $n=30$, $2^{n}$ is about 1 billion).

The HJM model in equation (32.4) is deceptively complex. A particular forward rate $F(t,T)$ is Markov in most applications of the model and can be represented by a recombining tree. However, the same tree cannot be used for all forward rates. Setting $s(t,T,\Omega_{t})$ equal to a constant, $\sigma$, leads to the Ho–Lee model (see Problem 32.3); setting $s(t,T,\Omega_{t})=\sigma e^{-a(T-t)}$ leads to the Hull–White model (see Problem 32.4). These are particular Markov cases of HJM where the same recombining tree can be used to represent the short rate, $r$, and all forward rates.

[^19]: $^{3}$ For more details, see Technical Note 17 at www.rotman.utoronto.ca/~hull/TechnicalNotes.

<!-- page 766 -->

*Figure 32.1 A nonrecombining tree such as that arising from the general HJM model.*

![](../images/bd4816ec2f23ae9c712c27bc.png)

# Extension to Several Factors

The HJM result can be extended to the situation where there are several independent factors. Suppose

$$
dF(t,T)=m(t,T,\Omega_{t})dt+\sum_{k}s_{k}(t,T,\Omega_{t})dz_{k}
$$

A similar analysis to that just given (see Problem 32.2) shows that

$$
m(t,T,\Omega_{t})=\sum_{k}s_{k}(t,T,\Omega_{t})\int_{t}^{T}s_{k}(t,\tau,\Omega_{t})d\tau\tag{32.6}
$$

# 32.2 THE LIBOR MARKET MODEL

One drawback of the HJM model is that it is expressed in terms of instantaneous forward rates and these are not directly observable in the market. Another related drawback is that it is difficult to calibrate the model to prices of actively traded instruments. This has led Brace, Gatarek, and Musiela (BGM), Jamshidian, and Miltersen, Sandmann, and Sondermann to propose an alternative.$^{4}$ It is known as the LIBOR market model (LMM) or the BGM model and it is expressed in terms of the forward rates that traders use in conjunction with LIBOR discounting.

[^11]: $^{4}$ See A. Brace, D. Gatarek, and M. Musiela “The Market Model of Interest Rate Dynamics,” Mathematical Finance 7, 2 (1997): 127–55; F. Jamshidian, “LIBOR and Swap Market Models and Measures,” Finance and Stochastics, 1 (1997): 293–330; and K. Miltersen, K. Sandmann, and D. Sondermann, “Closed Form Solutions for Term Structure Derivatives with LogNormal Interest Rate,” Journal of Finance, 52, 1 (March 1997): 409–30.

<!-- page 767 -->

# The Model

Define $t_{0}=0$ and let $t_{1},t_{2},\ldots$ be the reset times for caps that trade in the market today. In the United States, the most popular caps have quarterly resets, so that it is approximately true that $t_{1}=0.25$, $t_{2}=0.5$, $t_{3}=0.75$, and so on. Define $\delta_{k}=t_{k+1}-t_{k}$, and

$F_{k}(t)$: Forward rate between times $t_{k}$ and $t_{k+1}$ as seen at time $t$, expressed with a compounding period of $\delta_{k}$ and an actual/actual day count

$m(t)$: Index for the next reset date at time $t$; this means that $m(t)$ is the smallest integer such that $t\leq t_{m(t)}$

$\zeta_{k}(t)$: Volatility of $F_{k}(t)$ at time $t$.

Initially, we will assume that there is only one factor.

As shown in Section 28.4, in a world that is forward risk neutral with respect to $P(t,t_{k+1})$, $F_{k}(t)$ is a martingale and follows the process

$$
dF_{k}(t)=\zeta_{k}(t)F_{k}(t)dz\tag{32.7}
$$

where $dz$ is a Wiener process.

The process for $P(t,t_{k})$ has the form

$$
\frac{dP(t,t_{k})}{P(t,t_{k})}=\cdots+v_{k}(t)dz
$$

where $v_{k}(t)$ is negative because bond prices and interest rates are negatively related.
In practice, it is often most convenient to value interest rate derivatives by working in a world that is always forward risk neutral with respect to a bond maturing at the next reset date. We refer to this as a rolling forward risk-neutral world.$^{5}$ In this world we can discount from time $t_{k+1}$ to time $t_{k}$ using the zero rate observed at time $t_{k}$ for a maturity $t_{k+1}$. We do not have to worry about what happens to interest rates between times $t_{k}$ and $t_{k+1}$.

At time $t$ the rolling forward risk-neutral world is a world that is forward risk neutral with respect to the bond price, $P(t,t_{m(t)})$. Equation (32.7) gives the process followed by $F_{k}(t)$ in a world that is forward risk neutral with respect to $P(t,t_{k+1})$. From Section 28.8, it follows that the process followed by $F_{k}(t)$ in the rolling forward risk-neutral world is

$$
dF_{k}(t)=\zeta_{k}(t)[v_{m(t)}(t)-v_{k+1}(t)]F_{k}(t)dt+\zeta_{k}(t)F_{k}(t)dz\tag{32.8}
$$

The relationship between forward rates and bond prices is

$$
\frac{P(t,t_{i})}{P(t,t_{i+1})}=1+\delta_{i}F_{i}(t)
$$

or

$$
\ln P(t,t_{i})-\ln P(t,t_{i+1})=\ln[1+\delta_{i}F_{i}(t)]
$$

Itô's lemma can be used to calculate the process followed by both the left-hand side and

[^22]: $^{5}$ In the terminology of Section 28.4, this world corresponds to using a “rolling CD” as the numeraire. A rolling CD (certificate of deposit) is one where we start with $1$, buy a bond maturing at time $t_{1}$, reinvest the proceeds at time $t_{1}$ in a bond maturing at time $t_{2}$, reinvest the proceeds at time $t_{2}$ in a bond maturing at time $t_{3}$, and so on. (Strictly speaking, the interest rate trees we constructed in Chapter 31 are in a rolling forward risk-neutral world rather than the traditional risk-neutral world.) The numeraire is a CD rolled over at the end of each time step.

<!-- page 768 -->

the right-hand side of this equation. Equating the coefficients of $dz$ gives$^{6}$

$$
v_{i}(t)-v_{i+1}(t)=\frac{\delta_{i}F_{i}(t)\zeta_{i}(t)}{1+\delta_{i}F_{i}(t)}\tag{32.9}
$$

so that from equation (32.8) the process followed by $F_{k}(t)$ in the rolling forward risk-neutral world is

$$
\frac{dF_{k}(t)}{F_{k}(t)}=\sum_{i=m(t)}^{k}\frac{\delta_{i}F_{i}(t)\zeta_{i}(t)\zeta_{k}(t)}{1+\delta_{i}F_{i}(t)}dt+\zeta_{k}(t)dz\tag{32.10}
$$

The HJM result in equation (32.4) is the limiting case of this as the $\delta_{i}$ tend to zero (see Problem 32.7).

# Forward Rate Volatilities

The model can be simplified by assuming that $\zeta_{k}(t)$ is a function only of the number of whole accrual periods between the next reset date and time $t_{k}$. Define $\Lambda_{i}$ as the value of $\zeta_{k}(t)$ when there are $i$ such accrual periods. This means that $\zeta_{k}(t)=\Lambda_{k-m(t)}$ is a step function.

The $\Lambda_{i}$ can (at least in theory) be estimated from the volatilities used to value caplets in Black’s model (i.e., from the spot volatilities in Figure 29.3).$^{7}$ Suppose that $\sigma_{k}$ is the Black volatility for the caplet that corresponds to the period between times $t_{k}$ and $t_{k+1}$. Equating variances, we must have

$$
\sigma_{k}^{2}t_{k}=\sum_{i=1}^{k}\Lambda_{k-i}^{2}\delta_{i-1}\tag{32.11}
$$

This equation can be used to obtain the $\Lambda$'s iteratively.

# Example 32.1

Assume that the $\delta_{i}$ are all equal and the Black caplet spot volatilities for the first three caplets are 24%, 22%, and 20%. This means that $\Lambda_{0}=24\%$. Since

$$
\Lambda_{0}^{2}+\Lambda_{1}^{2}=2\times0.22^{2}
$$

$\Lambda_{1}$ is 19.80%. Also, since

$$
\Lambda_{0}^{2}+\Lambda_{1}^{2}+\Lambda_{2}^{2}=3\times0.20^{2}
$$

$\Lambda_{2}$ is 15.23%.

# Example 32.2

Consider the data in Table 32.1 on caplet volatilities $\sigma_{k}$. These exhibit the hump discussed in Section 29.2. The $\Lambda$'s are shown in the second row. Notice that the hump in the $\Lambda$'s is more pronounced than the hump in the $\sigma$'s.

[^21]: $^{6}$ Since the $v$'s and $\zeta$'s have opposite signs, the bond price volatility becomes larger (in absolute terms) as the time to maturity increases. This is as expected.

[^22]: $^{7}$ In practice the $\Lambda$'s are determined using a least-squares calibration, as we will discuss later.

<!-- page 769 -->

*Table 32.1 Volatility data; accrual period = 1 year.*

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\sigma_{k}$ (%):</td><td>15.50</td><td>18.25</td><td>17.91</td><td>17.74</td><td>17.27</td><td>16.79</td><td>16.30</td><td>16.01</td><td>15.76</td><td>15.54</td></tr><tr><td>$\Lambda_{k-1}$ (%):</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.22</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>

# Implementation of the Model

The LIBOR market model can be implemented using Monte Carlo simulation. Expressed in terms of the $\Lambda_{i}$'s, equation (32.10) is

$$
\frac{dF_{k}(t)}{F_{k}(t)}=\sum_{i=m(t)}^{k}\frac{\delta_{i}F_{i}(t)\Lambda_{i-m(t)}\Lambda_{k-m(t)}}{1+\delta_{i}F_{i}(t)}dt+\Lambda_{k-m(t)}dz\tag{32.12}
$$

so that from Itô's lemma

$$
d\ln F_{k}(t)=\left[\sum_{i=m(t)}^{k}\frac{\delta_{i}F_{i}(t)\Lambda_{i-m(t)}\Lambda_{k-m(t)}}{1+\delta_{i}F_{i}(t)}-\frac{(\Lambda_{k-m(t)})^{2}}{2}\right]dt+\Lambda_{k-m(t)}dz\tag{32.13}
$$

If, as an approximation, we assume in the calculation of the drift of $\ln F_{k}(t)$ that $F_{i}(t)=F_{i}(t_{j})$ for $t_{j}<t<t_{j+1}$, then

$$
F_{k}(t_{j+1})=F_{k}(t_{j})\exp\left[\left(\sum_{i=j+1}^{k}\frac{\delta_{i}F_{i}(t_{j})\Lambda_{i-j-1}\Lambda_{k-j-1}}{1+\delta_{i}F_{i}(t_{j})}-\frac{\Lambda_{k-j-1}^{2}}{2}\right)\delta_{j}+\Lambda_{k-j-1}\epsilon\sqrt{\delta_{j}}\right]\tag{32.14}
$$

where $\epsilon$ is a random sample from a normal distribution with mean equal to zero and standard deviation equal to one. In the Monte Carlo simulation, this equation is used to calculate forward rates at time $t_{1}$ from those at time zero; it is then used to calculate forward rates at time $t_{2}$ from those at time $t_{1}$; and so on.

# Extension to Several Factors

The LIBOR market model can be extended to incorporate several independent factors. Suppose that there are $p$ factors and $\zeta_{k,q}$ is the component of the volatility of $F_{k}(t)$ attributable to the $q$th factor. Equation (32.10) becomes (see Problem 32.11)

$$
\frac{dF_{k}(t)}{F_{k}(t)}=\sum_{i=m(t)}^{k}\frac{\delta_{i}F_{i}(t)\sum_{q=1}^{p}\zeta_{i,q}(t)\zeta_{k,q}(t)}{1+\delta_{i}F_{i}(t)}dt+\sum_{q=1}^{p}\zeta_{k,q}(t)dz_{q}\tag{32.15}
$$

Define $\lambda_{i,q}$ as the $q$th component of the volatility when there are $i$ accrual periods between the next reset date and the maturity of the forward contract. Equation (32.14)

<!-- page 770 -->

then becomes

$$
\begin{array}{l}F_{k}(t_{j+1})=F_{k}(t_{j})\\\quad\times\exp\left[\left(\sum_{i=j+1}^{k}\frac{\delta_{i}F_{i}(t_{j})\sum_{q=1}^{p}\lambda_{i-j-1,q}\lambda_{k-j-1,q}}{1+\delta_{i}F_{i}(t_{j})}-\frac{\sum_{q=1}^{p}\lambda_{k-j-1,q}^{2}}{2}\right)\delta_{j}+\sum_{q=1}^{p}\lambda_{k-j-1,q}\epsilon_{q}\sqrt{\delta_{j}}\right]\\\quad\text{(32.16)}\end{array}
$$

where the $\epsilon_{q}$ are random samples from a normal distribution with mean equal to zero and standard deviation equal to one.

The approximation that the drift of a forward rate remains constant within each accrual period allows us to jump from one reset date to the next in the simulation. This is convenient because as already mentioned the rolling forward risk-neutral world allows us to discount from one reset date to the next. Suppose that we wish to simulate a zero curve for $N$ accrual periods. On each trial we start with the forward rates at time zero. These are $F_{0}(0)$, $F_{1}(0)$, $\ldots$, $F_{N-1}(0)$ and are calculated from the initial zero curve. Equation (32.16) is used to calculate $F_{1}(t_{1})$, $F_{2}(t_{1})$, $\ldots$, $F_{N-1}(t_{1})$. Equation (32.16) is then used again to calculate $F_{2}(t_{2})$, $F_{3}(t_{2})$, $\ldots$, $F_{N-1}(t_{2})$, and so on, until $F_{N-1}(t_{N-1})$ is obtained. Note that as we move through time the zero curve gets shorter and shorter. For example, suppose each accrual period is 3 months and $N=40$. We start with a 10-year zero curve. At the 6-year point (at time $t_{24}$), the simulation gives us information on a 4-year zero curve.

The drift approximation that we have used (i.e., $F_{i}(t)=F_{i}(t_{j})$ for $t_{j}<t<t_{j+1}$) can be tested by valuing caplets using equation (32.16) and comparing the prices to those given by Black's model. The value of $F_{k}(t_{k})$ is the realized rate for the time period between $t_{k}$ and $t_{k+1}$ and enables the caplet payoff at time $t_{k+1}$ to be calculated. This payoff is discounted back to time zero, one accrual period at a time. The caplet value is the average of the discounted payoffs. The results of this type of analysis show that the cap values from Monte Carlo simulation are not significantly different from those given by Black's model. This is true even when the accrual periods are 1 year in length and a very large number of trials is used.$^{8}$ This suggests that the drift approximation is innocuous in most situations.

# Ratchet Caps, Sticky Caps, and Flexi Caps

The LIBOR market model can be used to value some types of nonstandard caps. Consider ratchet caps and sticky caps. These incorporate rules for determining how the cap rate for each caplet is set. In a ratchet cap it equals the LIBOR rate at the previous reset date plus a spread. In a sticky cap it equals the previous capped rate plus a spread. Suppose that the cap rate at time $t_{j}$ is $K_{j}$, the LIBOR rate at time $t_{j}$ is $R_{j}$, and the spread is $s$. In a ratchet cap, $K_{j+1}=R_{j}+s$. In a sticky cap, $K_{j+1}=\min(R_{j},K_{j})+s$.

Tables 32.2 and 32.3 provide valuations of a ratchet cap and sticky cap using the LIBOR market model with one, two, and three factors, and LIBOR discounting. The principal is $100. The term structure is assumed to be flat at 5% per annum continuously compounded, or 5.127% annually compounded, and the caplet volatilities are

[^8]: $^{8}$ See J. C. Hull and A. White, “Forward Rate Volatilities, Swap Rate Volatilities, and the Implementation of the LIBOR Market Model,” Journal of Fixed Income, 10, 2 (September 2000): 46–62. The only exception is when the cap volatilities are very high.

<!-- page 771 -->

*Table 32.2 Valuation of ratchet caplets.*

<table><tr><td>Caplet start time (years)</td><td>One factor</td><td>Two factors</td><td>Three factors</td></tr><tr><td>1</td><td>0.196</td><td>0.194</td><td>0.195</td></tr><tr><td>2</td><td>0.207</td><td>0.207</td><td>0.209</td></tr><tr><td>3</td><td>0.201</td><td>0.205</td><td>0.210</td></tr><tr><td>4</td><td>0.194</td><td>0.198</td><td>0.205</td></tr><tr><td>5</td><td>0.187</td><td>0.193</td><td>0.201</td></tr><tr><td>6</td><td>0.180</td><td>0.189</td><td>0.193</td></tr><tr><td>7</td><td>0.172</td><td>0.180</td><td>0.188</td></tr><tr><td>8</td><td>0.167</td><td>0.174</td><td>0.182</td></tr><tr><td>9</td><td>0.160</td><td>0.168</td><td>0.175</td></tr><tr><td>10</td><td>0.153</td><td>0.162</td><td>0.169</td></tr></table>

as in Table 32.1. The interest rate is reset annually. The spread is 25 basis points applied to the annually compounded rate. Tables 32.4 and 32.5 show how the volatility was split into components when two- and three-factor models were used. The results are based on 100,000 Monte Carlo simulations incorporating the antithetic variable technique described in Section 21.7. The standard error of each price is about 0.001.

A third type of nonstandard cap is a flexi cap. This is like a regular cap except that there is a limit on the total number of caplets that can be exercised. Consider an annual-pay flexi cap when the principal is $100, the term structure is flat at 5%, and the cap volatilities are as in Tables 32.1, 32.4, and 32.5. Suppose that all in-the-money caplets are exercised up to a maximum of five. With one, two, and three factors, the LIBOR market model gives the price of the instrument as 3.43, 3.58, and 3.61, respectively (see Problem 32.15 for other types of flexi caps).

*Table 32.3 Valuation of sticky caplets.*

<table><tr><td>Caplet start time (years)</td><td>One factor</td><td>Two factors</td><td>Three factors</td></tr><tr><td>1</td><td>0.196</td><td>0.194</td><td>0.195</td></tr><tr><td>2</td><td>0.336</td><td>0.334</td><td>0.336</td></tr><tr><td>3</td><td>0.412</td><td>0.413</td><td>0.418</td></tr><tr><td>4</td><td>0.458</td><td>0.462</td><td>0.472</td></tr><tr><td>5</td><td>0.484</td><td>0.492</td><td>0.506</td></tr><tr><td>6</td><td>0.498</td><td>0.512</td><td>0.524</td></tr><tr><td>7</td><td>0.502</td><td>0.520</td><td>0.533</td></tr><tr><td>8</td><td>0.501</td><td>0.523</td><td>0.537</td></tr><tr><td>9</td><td>0.497</td><td>0.523</td><td>0.537</td></tr><tr><td>10</td><td>0.488</td><td>0.519</td><td>0.534</td></tr></table>

<!-- page 772 -->

*Table 32.4 Volatility components in two-factor model.*

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\lambda_{k-1,1}$ (%):</td><td>14.10</td><td>19.52</td><td>16.78</td><td>17.11</td><td>15.25</td><td>14.06</td><td>12.65</td><td>13.06</td><td>12.36</td><td>11.63</td></tr><tr><td>$\lambda_{k-1,2}$ (%):</td><td>-6.45</td><td>-6.70</td><td>-3.84</td><td>-1.96</td><td>0.00</td><td>1.61</td><td>2.89</td><td>4.48</td><td>5.65</td><td>6.65</td></tr><tr><td>Total volatility (%):</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.22</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>

The pricing of a plain vanilla cap depends only on the total volatility and is independent of the number of factors. This is because the price of a plain vanilla caplet depends on the behavior of only one forward rate. The prices of caplets in the nonstandard instruments we have looked at are different in that they depend on the joint probability distribution of several different forward rates. As a result they do depend on the number of factors.

# Valuing European Swap Options

There is an analytic approximation for valuing European swap options in the LIBOR market model.$^{9}$ Assume that LIBOR discounting is used. Let $T_{0}$ be the maturity of the swap option and assume that the payment dates for the swap are $T_{1},T_{2},\ldots,T_{N}$. Define $\tau_{i}=T_{i+1}-T_{i}$. From equation (28.23), the swap rate at time $t$ is given by

$$
s(t)=\frac{P(t,T_{0})-P(t,T_{N})}{\sum_{i=0}^{N-1}\tau_{i}P(t,T_{i+1})}
$$

It is also true that

$$
\frac{P(t,T_{i})}{P(t,T_{0})}=\prod_{j=0}^{i-1}\frac{1}{1+\tau_{j}G_{j}(t)}
$$

*Table 32.5 Volatility components in a three-factor model.*

<table><tr><td>Year, k:</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>7</td><td>8</td><td>9</td><td>10</td></tr><tr><td>$\lambda_{k-1,1}$ (%):</td><td>13.65</td><td>19.28</td><td>16.72</td><td>16.98</td><td>14.85</td><td>13.95</td><td>12.61</td><td>12.90</td><td>11.97</td><td>10.97</td></tr><tr><td>$\lambda_{k-1,2}$ (%):</td><td>-6.62</td><td>-7.02</td><td>-4.06</td><td>-2.06</td><td>0.00</td><td>1.69</td><td>3.06</td><td>4.70</td><td>5.81</td><td>6.66</td></tr><tr><td>$\lambda_{k-1,3}$ (%):</td><td>3.19</td><td>2.25</td><td>0.00</td><td>-1.98</td><td>-3.47</td><td>-1.63</td><td>0.00</td><td>1.51</td><td>2.80</td><td>3.84</td></tr><tr><td>Total volatility (%):</td><td>15.50</td><td>20.64</td><td>17.21</td><td>17.22</td><td>15.25</td><td>14.15</td><td>12.98</td><td>13.81</td><td>13.60</td><td>13.40</td></tr></table>

[^11]: $^{9}$ See J. C. Hull and A. White, “Forward Rate Volatilities, Swap Rate Volatilities, and the Implementation of the LIBOR Market Model,” Journal of Fixed Income, 10, 2 (September 2000): 46–62. Other analytic approximations have been suggested by A. Brace, D. Gatarek, and M. Musiela “The Market Model of Interest Rate Dynamics,” Mathematical Finance, 7, 2 (1997): 127–55 and L. Andersen and J. Andreasen, “Volatility Skews and Extensions of the LIBOR Market Model,” Applied Mathematical Finance, 7, 1 (March 2000), 1–32.

<!-- page 773 -->

for $1\leq i\leq N$, where $G_{j}(t)$ is the forward rate at time $t$ for the period between $T_{j}$ and $T_{j+1}$. These two equations together define a relationship between $s(t)$ and the $G_{j}(t)$. Applying Itô's lemma (see Problem 32.12), the variance $V(t)$ of the swap rate $s(t)$ is given by

$$
V(t)=\sum_{q=1}^{p}\left[\sum_{k=0}^{N-1}\frac{\tau_{k}\beta_{k,q}(t)G_{k}(t)\gamma_{k}(t)}{1+\tau_{k}G_{k}(t)}\right]^{2}\tag{32.17}
$$

where

$$
\gamma_{k}(t)=\frac{\prod_{j=0}^{N-1}[1+\tau_{j}G_{j}(t)]}{\prod_{j=0}^{N-1}[1+\tau_{j}G_{j}(t)]-1}-\frac{\sum_{i=0}^{k-1}\tau_{i}\prod_{j=i+1}^{N-1}[1+\tau_{j}G_{j}(t)]}{\sum_{i=0}^{N-1}\tau_{i}\prod_{j=i+1}^{N}[1+\tau_{j}G_{j}(t)]}
$$

and $\beta_{j,q}(t)$ is the $q$th component of the volatility of $G_{j}(t)$. We approximate $V(t)$ by setting $G_{j}(t)=G_{j}(0)$ for all $j$ and $t$. The swap volatility that is substituted into the standard market model for valuing a swaption is then

$$
\sqrt{\frac{1}{T_{0}}\int_{t=0}^{T_0}V(t)dt}
$$

or

$$
\sqrt{\frac{1}{T_{0}}\int_{t=0}^{T_0}\sum_{q=1}^{p}\left[\sum_{k=0}^{N-1}\frac{\tau_{k}\beta_{k,q}(t)G_{k}(0)\gamma_{k}(0)}{1+\tau_{k}G_{k}(0)}\right]^{2}dt}\tag{32.18}
$$

In the situation where the length of the accrual period for the swap underlying the swaption is the same as the length of the accrual period for a cap, $\beta_{k,q}(t)$ is the $q$th component of volatility of a cap forward rate when the time to maturity is $T_{k}-t$. This can be looked up in a table such as Table 32.5

The accrual periods for the swaps underlying broker quotes for European swap options do not always match the accrual periods for the caps and floors underlying broker quotes. For example, in the United States, the benchmark caps and floors have quarterly resets, while the swaps underlying the benchmark European swap options have semiannual resets. Fortunately, the valuation result for European swap options can be extended to the situation where each swap accrual period includes $M$ subperiods that could be accrual periods in a typical cap. Define $\tau_{j,m}$ as the length of the $m$th subperiod in the $j$th accrual period so that

$$
\tau_{j}=\sum_{m=1}^{M}\tau_{j,m}
$$

Define $G_{j,m}(t)$ as the forward rate observed at time $t$ for the $\tau_{j,m}$ accrual period. Because

$$
1+\tau_{j}G_{j}(t)=\prod_{m=1}^{M}[1+\tau_{j,m}G_{j,m}(t)]
$$

the analysis leading to equation (32.18) can be modified so that the volatility of $s(t)$ is obtained in terms of the volatilities of the $G_{j,m}(t)$ rather than the volatilities of the $G_{j}(t)$.

<!-- page 774 -->

The swap volatility to be substituted into the standard market model for valuing a swap option proves to be (see Problem 32.13)

$$
\sqrt{\frac{1}{T_{0}}\int_{t=0}^{T_0}\sum_{q=1}^{p}\left[\sum_{k=n}^{N-1}\sum_{m=1}^{M}\frac{\tau_{k,m}\beta_{k,m,q}(t)G_{k,m}(0)\gamma_{k}(0)}{1+\tau_{k,m}G_{k,m}(0)}\right]^{2}dt}\tag{32.19}
$$

Here $\beta_{j,m,q}(t)$ is the $q$th component of the volatility of $G_{j,m}(t)$. It is the $q$th component of the volatility of a cap forward rate when the time to maturity is from $t$ to the beginning of the $m$th subperiod in the $(T_{j},T_{j+1})$ swap accrual period.

The expressions (32.18) and (32.19) for the swap volatility do involve the approximations that $G_{j}(t)=G_{j}(0)$ and $G_{j,m}(t)=G_{j,m}(0)$. Hull and White compared the prices of European swap options calculated using equations (32.18) and (32.19) with the prices calculated from a Monte Carlo simulation and found the two to be very close. Once the LIBOR market model has been calibrated, equations (32.18) and (32.19) therefore provide a quick way of valuing European swap options. Analysts can determine whether European swap options are overpriced or underpriced relative to caps. As we shall see shortly, they can also use the results to calibrate the model to the market prices of swap options. The analysis can be extended to cover OIS discounting.

# Calibrating the Model

The variable $\Lambda_{j}$ is the volatility at time $t$ of the forward rate $F_{j}$ for the period between $t_{k}$ and $t_{k+1}$ when there are $j$ whole accrual periods between $t$ and $t_{k}$. To calibrate the LIBOR market model, it is necessary to determine the $\Lambda_{j}$ and how they are split into $\lambda_{j,q}$. The $\Lambda$'s are usually determined from current market data, whereas the split into $\lambda$'s is determined from historical data.

Consider first the determination of the $\lambda$'s from the $\Lambda$'s. A principal components analysis (see Section 22.9) on forward rate data can be used. The model is

$$
\Delta F_{j}=\sum_{q=1}^{M}\alpha_{j,q}x_{q}
$$

where $M$ is the total number of factors (which equals the number of different forward rates), $\Delta F_{j}$ is the change in the $j$th forward rate $F_{j}$, $\alpha_{j,q}$ is the factor loading for the $j$th forward rate and the $q$th factor, $x_{q}$ is the factor score for the $q$th factor. Define $s_{q}$ as the standard deviation of the $q$th factor score. If the number of factors used in the LIBOR market model, $p$, is equal to the total number of factors, $M$, it is correct to set

$$
\lambda_{j,q}=\alpha_{j,q}s_{q}
$$

for $1\leq j,q\leq M$. When, as is usual, $p<M$, the $\lambda_{j,q}$ must be scaled so that

$$
\Lambda_{j}=\sqrt{\sum_{q=1}^{p}\lambda_{j,q}^{2}}
$$

This involves setting

$$
\lambda_{j,q}=\frac{\Lambda_{j}s_{q}\alpha_{j,q}}{\sqrt{\sum_{q=1}^{p}s_{q}^{2}\alpha_{j,q}^{2}}}\tag{32.20}
$$

<!-- page 775 -->

Consider next the estimation of the $\Lambda$'s. Equation (32.11) provides one way that they can be theoretically determined so that they are consistent with caplet prices. In practice, this is not usually used because it often leads to wild swings in the $\Lambda$'s and sometimes there is no set of $\Lambda$'s exactly consistent with cap quotes. A commonly used calibration procedure is similar to that described in Section 31.8. Suppose that $U_{i}$ is the market price of the $i$th calibrating instrument (typically a cap or European swaption) and $V_{i}$ is the model price. The $\Lambda$'s are chosen to minimize

$$
\sum_{i}(U_{i}-V_{i})^{2}+P
$$

where $P$ is a penalty function chosen to ensure that the $\Lambda$'s are "well behaved."
Similarly to Section 31.8, $P$ might have the form

$$
P=\sum_{i}w_{1,i}(\Lambda_{i+1}-\Lambda_{i})^{2}+\sum_{i}w_{2,i}(\Lambda_{i+1}+\Lambda_{i-1}-2\Lambda_{i})^{2}
$$

When the calibrating instrument is a European swaption, formulas (32.18) and (32.19) make the minimization feasible using the Levenberg–Marquardt procedure. Equation (32.20) is used to determine the $\lambda$'s from the $\Lambda$'s.

# Volatility Skews

Brokers provide quotes on caps that are not at the money as well as on caps that are at the money. In some markets a volatility skew is observed, that is, the quoted (Black) volatility for a cap or a floor is a declining function of the strike price. This can be handled using the CEV model. (See Section 27.1 for the application of the CEV model to equities.) The model is

$$
dF_{i}(t)=\cdots+\sum_{q=1}^{p}\zeta_{i,q}(t)F_{i}(t)^{\alpha}dz_{q}\tag{32.21}
$$

where $\alpha$ is a constant ($0<\alpha<1$). It turns out that this model can be handled very similarly to the lognormal model. Caps and floors can be valued analytically using the cumulative noncentral $\chi^{2}$ distribution. There are similar analytic approximations to those given above for the prices of European swap options.$^{10}$

# Bermudan Swap Options

A popular interest rate derivative is a Bermudan swap option. This is a swap option that can be exercised on some or all of the payment dates of the underlying swap. Bermudan swap options are difficult to value using the LIBOR market model because the LIBOR market model relies on Monte Carlo simulation and it is difficult to evaluate early exercise decisions when Monte Carlo simulation is used. Fortunately, the procedures described in Section 27.8 can be used. Longstaff and Schwartz apply the least-squares approach when there are a large number of factors. The value of not exercising on a particular payment date is assumed to be a polynomial function of the

[^12]: $^{10}$ For details, see L. Andersen and J. Andreasen, “Volatility Skews and Extensions of the LIBOR Market Model,” Applied Mathematical Finance, 7, 1 (2000): 1–32; J.C. Hull and A. White, “Forward Rate Volatilities, Swap Rate Volatilities, and the Implementation of the LIBOR Market Model,” Journal of Fixed Income, 10, 2 (September 2000): 46–62.

<!-- page 776 -->

values of the factors.$^{11}$ Andersen shows that the optimal early exercise boundary approach can be used. He experiments with a number of ways of parameterizing the early exercise boundary and finds that good results are obtained when the early exercise decision is assumed to depend only on the intrinsic value of the option.$^{12}$ Most traders value Bermudan options using one of the one-factor no-arbitrage models discussed in Chapter 31. However, the accuracy of one-factor models for pricing Bermudan swap options has been a controversial issue.$^{13}$

# 32.3 HANDLING MULTIPLE ZERO CURVES

The models in Chapters 29 to 31 and those considered so far in this chapter assume that only one yield curve is required to value an interest rate derivative. Prior to the credit crisis that started in 2007, this was often the case. For many derivatives, both the payoffs and the discount factors were calculated from the LIBOR/swap zero curve. As explained in Chapter 9, it is now usual to use the OIS zero curve as the risk-free zero curve for discounting—at least when collateralized transactions are being valued. This means that more than one zero curve must be modeled for derivatives such as swaps, interest rate caps, and swaptions whose payoffs depend on LIBOR. A LIBOR zero curve is necessary to calculate the payoffs; the OIS zero curve is necessary for discounting.

If we model both the OIS zero curve and the LIBOR/swap zero curve, and assume that banks can risklessly borrow or lend at the rates given by either curve, it is not possible to assume, as we have done up to now, that there is no arbitrage in financial markets. Banks can borrow at the OIS rate and lend at LIBOR to lock in a profit. The alternative is to model credit risk and liquidity risk so that the spread between LIBOR and OIS is explained. Unfortunately, this adds a huge layer of complexity and makes models very difficult to use. Practitioners have therefore decided to model LIBOR and OIS separately, without explicitly considering default risk and liquidity risk, and ignoring the arbitrage opportunities created by the use of more than one zero curve.

It might be thought that there is a single LIBOR curve. If we knew what the process for the instantaneous LIBOR short rate was, we would, as explained in Chapter 31, know the complete LIBOR zero curve. Prior to the credit crisis, this was a reasonable assumption. Since the crisis, as mentioned in Section 9.3, practitioners calculate separate zero curves from instruments dependent on 1-month, 3-month, 6-month, and 12-month LIBOR rates. These zero curves are not the same.$^{14}$ This means that in practice at least five different zero curves are used by derivatives desks for LIBOR-based products.

[^5]: $^{11}$ See F.A. Longstaff and E.S. Schwartz, “Valuing American Options by Simulation: A Simple Least Squares Approach,” Review of Financial Studies, 14, 1 (2001): 113–47.

[^6]: $^{12}$ L. Andersen, “A Simple Approach to the Pricing of Bermudan Swaptions in the Multifactor LIBOR Market Model,” Journal of Computational Finance, 3, 2 (Winter 2000): 5–32.

[^7]: $^{13}$ For opposing viewpoints, see “Factor Dependence of Bermudan Swaptions: Fact or Fiction,” by L. Andersen and J. Andreasen, and “Throwing Away a Billion Dollars: The Cost of Suboptimal Exercise Strategies in the Swaption Market,” by F. A. Longstaff, P. Santa-Clara, and E. S. Schwartz. Both articles are in Journal of Financial Economics, 62, 1 (October 2001).

[^8]: $^{14}$ For a discussion of this and illustration of the differences, see, for example, M. Bianchetti, “Two Curves, One Price,” Risk, 23, 8 (August 2010): 66–72. The use of multiple LIBOR zero curves reflects credit risk. A 12-month LIBOR loan has more risk than 12 continually refreshed 1-month LIBOR loans.

<!-- page 777 -->

Modeling the OIS zero curve is in principle straightforward. Either the model-of-short-rate approach in Chapter 31 or the HJM/LMM framework discussed in this chapter can be used. (The “LIBOR market model” then becomes the “OIS market model.”) In Section 9.3, we explained that forward LIBOR rates calculated when OIS discounting is used are not the same as forward LIBOR rates when LIBOR discounting is used. This is an important point, sometimes overlooked by practitioners. Define $F_{\text{LD}}(t,t_{1},t_{2})$ as the forward LIBOR at time $t$ for the period between $t_{1}$ and $t_{2}$ when LIBOR discounting is used and $F_{\text{OD}}(t,t_{1},t_{2})$ as the same when OIS discounting is used. Examples 9.2 and 9.3 indicate how the $F_{\text{LD}}(t,t_{1},t_{2})$ and $F_{\text{OD}}(t,t_{1},t_{2})$ can be bootstrapped from LIBOR-for-fixed swap quotes.$^{15}$ Define $P_{\text{LD}}(t,T)$ as the price at time $t$ of a zero-coupon bond maturing at time $T$ when LIBOR discounting is used and $P_{\text{OD}}(t,T)$ as the same when OIS discounting is used. From Section 28.4, $F_{\text{LD}}(t,t_{1},t_{2})$ is a martingale in a world that is forward risk-neutral with respect to $P_{\text{LD}}(t,t_{2})$, so that it equals the expected LIBOR rate between $t_{1}$ and $t_{2}$ in this world. We have used this result to value caplets under LIBOR discounting (see Section 29.2). However, $F_{\text{LD}}(t,t_{1},t_{2})$ is not in general a martingale in a world that is forward risk-neutral with respect to $P_{\text{OD}}(t,t_{2})$. When using OIS discounting it is necessary to work with $F_{\text{OD}}(t,t_{1},t_{2})$, not $F_{\text{LD}}(t,t_{1},t_{2})$. This is because $F_{\text{OD}}(t,t_{1},t_{2})$ is a martingale in a world that is forward risk-neutral with respect to $P_{\text{OD}}(t,t_{2})$, so that it equals the expected LIBOR rate between $t_{1}$ and $t_{2}$ in this world.

As explained in Chapter 9, to value a swap under OIS discounting we assume that the forward rates, $F_{OD}(t,t_{1},t_{2})$, are realized and discount at OIS rates. To value caplets and floorlets, we can use equations (29.7) and (29.8), but, as explained in Section 29.4, we have to be careful to define variables appropriately. The variable $F_{k}$ in these equations is $F_{OD}(0,t_{k},t_{k+1})$ and the variable $P(0,t_{k+1})$ in the equations is $P_{OD}(0,t_{k+1})$. The volatility $\sigma_{k}$, which is usually implied from market prices, may depend on whether LIBOR or OIS discounting is used.

Similar arguments can be used to value swaptions under OIS discounting. Equations (29.10) and (29.11) can be used provided that we set

$$
A=\frac{1}{m}\sum_{i=1}^{mn}P_{\text{OD}}(0,T_{i})
$$

and calculate the forward swap rate from the $F_{OD}$'s rather than the $F_{LD}$'s. Again implied volatilities may depend on whether LIBOR or OIS discounting is used.
DerivaGem 3.00 values swaps, caps/floors, and swaptions with either LIBOR or OIS discounting.

To value more complex products, it is often necessary to model the LIBOR and OIS zero curves simultaneously. A number of researchers have suggested ways this can be done. One approach is to model the evolution of the two curves separately, e.g., by assuming that LIBOR and OIS short rates follow correlated stochastic processes. This has the disadvantage that OIS rates can exceed the corresponding LIBOR rates. A better idea is to use either the model-of-short-rate approach in Chapter 31 or the HJM/LMM framework discussed in this chapter to model OIS rates. The term structure of the spread of LIBOR over OIS can then be modeled separately as a nonnegative variable. The

[^9]: $^{15}$ As already explained, several LIBOR zero curves are now used in practice. In what follows, we assume that the LIBOR curve used corresponds to the tenor of the LIBOR rate being considered.

<!-- page 778 -->

simplest approach is to assume that the spread equals the forward spread. For a stochastic spread model, we know that the forward LIBOR, $F_{OD}(t,t_{i},t_{i+1})$, is a martingale in a world that is forward risk-neutral with respect to $P_{OD}(t,t_{i+1})$. The forward OIS between $t_{i}$ and $t_{i+1}$ is also a martingale in this world. The spread (i.e., difference between the two) is therefore a martingale in the world.

The model for forward spreads can be based on one or more factors similarly to the models in equations (32.10) and (32.15) for forward interest rates, so that$^{16}$

$$
\frac{dF_{k}(t)}{F_{k}(t)}=\cdots+\sum_{q=1}^{p}\zeta_{k,q}(t)dz_{q}
$$

where, for the purposes of this equation, we define $F_{k}(t)$ as the forward spread between times $t_{k}$ and $t_{k+1}$ as seen at time $t$ and $\zeta_{k,q}$ as the $q$th component of the volatility of this forward spread. All the results given in Section 32.2 for calculating the process followed by interest rates under the rolling forward risk-neutral measure then apply to spreads.

# 32.4 AGENCY MORTGAGE-BACKED SECURITIES

One application of the models presented in this chapter is to the agency mortgage-backed security (agency MBS) market in the United States.

An agency MBS is similar to the ABS considered in Chapter 8 except that payments are guaranteed by a government-related agency such as the Government National Mortgage Association (GNMA) or the Federal National Mortgage Association (FNMA) so that investors are protected against defaults. This makes an agency MBS sound like a regular fixed-income security issued by the government. In fact, there is a critical difference between an agency MBS and a regular fixed-income investment. This difference is that the mortgages in an agency MBS pool have prepayment privileges. These prepayment privileges can be quite valuable to the householder. In the United States, mortgages typically last for 30 years and can be prepaid at any time. This means that the householder has a 30-year American-style option to put the mortgage back to the lender at its face value.

Prepayments on mortgages occur for a variety of reasons. Sometimes interest rates fall and the owner of the house decides to refinance at a lower rate. On other occasions, a mortgage is prepaid simply because the house is being sold. A critical element in valuing an agency MBS is the determination of what is known as the prepayment function. This is a function describing expected prepayments on the underlying pool of mortgages at a time $t$ in terms of the yield curve at time $t$ and other relevant variables.

A prepayment function is very unreliable as a predictor of actual prepayment experience for an individual mortgage. When many similar mortgage loans are combined in the same pool, there is a “law of large numbers” effect at work and prepayments can be predicted more accurately from an analysis of historical data. As mentioned, prepayments are not always motivated by pure interest rate considerations. Nevertheless, there is a tendency for prepayments to be more likely when interest rates are low than when they are high. This means that investors require a higher rate of interest on an agency MBS than on other fixed-income securities to compensate for the prepayment options they have written.

[^9]: $^{16}$ See, for example, F. Mercurio and Z. Xie, “The Basis Goes Stochastic,” Risk, 25, 12 (December 2012): 78–83.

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

Andersen, L., “A Simple Approach to the Pricing of Bermudan Swaption in the Multi-Factor LIBOR Market Model,” The Journal of Computational Finance, 3, 2 (2000): 5-32.
Andersen, L., and J. Andreasen, “Volatility Skews and Extensions of the LIBOR Market Model,” Applied Mathematical Finance, 7, 1 (March 2000): 1-32.
Andersen, L., and V. Piterbarg, Interest Rate Modeling, Vols. I-III. New York: Atlantic Financial Press, 2010.
Brace A., D. Gatarek, and M. Musiela “The Market Model of Interest Rate Dynamics,” Mathematical Finance, 7, 2 (1997): 127-55.
Duffie, D. and R. Kan, “A Yield-Factor Model of Interest Rates,” Mathematical Finance 6, 4 (1996), 379-406.
Heath, D., R. Jarrow, and A. Morton, “Bond Pricing and the Term Structure of Interest Rates: A Discrete Time Approximation,” Journal of Financial and Quantitative Analysis, 25, 4 (December 1990): 419-40.
Heath, D., R. Jarrow, and A. Morton, “Bond Pricing and the Term Structure of the Interest Rates: A New Methodology,” Econometrica, 60, 1 (1992): 77-105.
Hull, J., and A. White, “Forward Rate Volatilities, Swap Rate Volatilities, and the Implementation of the LIBOR Market Model,” Journal of Fixed Income, 10, 2 (September 2000): 46-62.
Jamshidian, F., “LIBOR and Swap Market Models and Measures,” Finance and Stochastics, 1 (1997): 293-330.
Jarrow, R. A., and S. M. Turnbull, “Delta, Gamma, and Bucket Hedging of Interest Rate Derivatives,” Applied Mathematical Finance, 1 (1994): 21-48.
Mercurio, F., and Z. Xie, “The Basis Goes Stochastic,” Risk, 25, 12 (December 2012): 78-83.
Miltersen, K., K. Sandmann, and D. Sondermann, “Closed Form Solutions for Term Structure Derivatives with Lognormal Interest Rates,” Journal of Finance, 52, 1 (March 1997): 409-30.
Rebonato, R., Modern Pricing of Interest Rate Derivatives: The LIBOR Market Model and Beyond. Princeton University Press, 2002.

# Practice Questions (Answers in Solutions Manual)

32.1. Explain the difference between a Markov and a non-Markov model of the short rate.
32.2. Prove the relationship between the drift and volatility of the forward rate for the multifactor version of HJM in equation (32.6).
32.3. “When the forward rate volatility $s(t,T)$ in HJM is constant, the Ho–Lee model results.” Verify that this is true by showing that HJM gives a process for bond prices that is consistent with the Ho–Lee model in Chapter 31.
32.4. “When the forward rate volatility, $s(t,T)$, in HJM is $\sigma e^{-a(T-t)}$, the Hull–White model results.” Verify that this is true by showing that HJM gives a process for bond prices that is consistent with the Hull–White model in Chapter 31.
32.5. What is the advantage of LMM over HJM?
32.6. Provide an intuitive explanation of why a ratchet cap increases in value as the number of factors increase.
32.7. Show that equation (32.10) reduces to (32.4) as the $\delta_{i}$ tend to zero.
32.8. Explain why a sticky cap is more expensive than a similar ratchet cap.

<!-- page 782 -->

32.9. Explain why IOs and POs have opposite sensitivities to the rate of prepayments.

32.10. “An option adjusted spread is analogous to the yield on a bond.” Explain this statement.

32.11. Prove equation (32.15).

32.12. Prove the formula for the variance $V(T)$ of the swap rate in equation (32.17).

32.13. Prove equation (32.19).

# Further Questions

32.14. In an annual-pay cap, the Black volatilities for at-the-money caplets which start in 1, 2, 3, and 5 years and end 1 year later are 18%, 20%, 22%, and 20%, respectively. Estimate the volatility of a 1-year forward rate in the LIBOR Market Model when the time to maturity is (a) 0 to 1 year, (b) 1 to 2 years, (c) 2 to 3 years, and (d) 3 to 5 years. Assume that the zero curve is flat at 5% per annum (annually compounded). Use DerivaGem with LIBOR discounting to estimate flat volatilities for 2-, 3-, 4-, 5-, and 6-year at-the-money caps.

32.15. In the flexi cap considered in Section 32.2 the holder is obligated to exercise the first $N$ in-the-money caplets. After that no further caplets can be exercised. (In the example, $N=5$.) Two other ways that flexi caps are sometimes defined are:

(a) The holder can choose whether any caplet is exercised, but there is a limit of $N$ on the total number of caplets that can be exercised.

(b) Once the holder chooses to exercise a caplet all subsequent in-the-money caplets must be exercised up to a maximum of $N$.

Discuss the problems in valuing these types of flexi caps. Of the three types of flexi caps, which would you expect to be most expensive? Which would you expect to be least expensive?
