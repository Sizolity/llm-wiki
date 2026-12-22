<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 678-695 | Chapter 28. Martingales and measures -->

<!-- page 678 -->

# Martingales and Measures

Up to now interest rates have been assumed to be constant when valuing options. In this chapter, this assumption is relaxed in preparation for valuing interest rate derivatives in Chapters 29 to 33.

The risk-neutral valuation principle states that a derivative can be valued by (a) calculating the expected payoff on the assumption that the expected return from the underlying asset equals the risk-free interest rate and (b) discounting the expected payoff at the risk-free interest rate. When interest rates are constant, risk-neutral valuation provides a well-defined and unambiguous valuation tool. When interest rates are stochastic, it is less clear-cut. What does it mean to assume that the expected return on the underlying asset equals to the risk-free rate? Does it mean (a) that each day the expected return is the one-day risk-free rate, or (b) that each year the expected return is the 1-year risk-free rate, or (c) that over a 5-year period the expected return is the 5-year rate at the beginning of the period? What does it mean to discount expected payoffs at the risk-free rate? Can we, for example, discount an expected payoff realized in year 5 at today’s 5-year risk-free rate?

In this chapter we explain the theoretical underpinnings of risk-neutral valuation when interest rates are stochastic and show that there are many different risk-neutral worlds that can be assumed in any given situation. We first define a parameter known as the market price of risk and show that the excess return over the risk-free interest rate earned by any derivative in a short period of time is linearly related to the market prices of risk of the underlying stochastic variables. What we will refer to as the traditional risk-neutral world assumes that all market prices of risk are zero, but we will find that other assumptions about the market price of risk are useful in some situations.

Martingales and measures are critical to a full understanding of risk neutral valuation. A martingale is a zero-drift stochastic process. A measure is the unit in which we value security prices. A key result in this chapter will be the equivalent martingale measure result. This states that if we use the price of a traded security as the unit of measurement then there is a market price of risk for which all security prices follow martingales.

This chapter illustrates the power of the equivalent martingale measure result by using it to extend Black’s model (see Section 18.8) to the situation where interest rates are stochastic and to value options to exchange one asset for another. Chapter 29 uses the result to understand the standard market models for valuing interest rate derivatives,
<!-- page 679 -->

Chapter 30 uses it to value some nonstandard derivatives, and Chapter 32 uses it to develop the LIBOR market model.

# 28.1 THE MARKET PRICE OF RISK

We start by considering the properties of derivatives dependent on the value of a single variable θ. Assume that the process followed by $\theta$ is

 ¼ m dt þ s dz ð28:1Þ

$$
{ \frac { d \theta } { \theta } }   =   m   d t + s   d z
$$

where $d z$ is a Wiener process. The parameters m and s are the expected growth rate in $\theta$ and the volatility of $\theta ,$ respectively. We assume that they depend only on $\theta$ and time $t .$ The variable $\theta$ need not be the price of an investment asset. It could be something as far removed from financial markets as the temperature in the center of New Orleans.

Suppose that $f _ { 1 }$ and $f _ { 2 }$ are the prices of two derivatives dependent only on $\theta$ and $t .$ These can be options or other instruments that provide a payoff equal to some function of $\theta$ at some future time. Assume that during the time period under consideration $f _ { 1 }$ and $f _ { 2 }$ provide no income.1

Suppose that the processes followed by $f _ { 1 }$ and $f _ { 2 }$ are

$$
\cfrac { d f _ { 1 } } { f _ { 1 } } = \mu _ { 1 }   d t + \sigma _ { 1 }   d z ,
$$

and

$$
\cfrac { d f _ { 2 } } { f _ { 2 } } = \mu _ { 2 }   d t + \sigma _ { 2 }   d z .
$$

where $\mu _ { 1 } ,   \mu _ { 2 } ,   \sigma _ { 1 }$ , and $\sigma _ { 2 }$ are functions of $^ \ast \theta$ and $t .$ The ${ } ^ { \circ } d z ^ { \flat }$ in these processes must be the same dz as in equation (28.1) because it is the only source of the uncertainty in the prices of $f _ { 1 }$ and $f _ { 2 }$ .

The prices $f _ { 1 }$ and $f _ { 2 }$ can be related using an analysis similar to the Black–Scholes analysis described in Section 15.6. The discrete versions of the processes for $f _ { 1 }$ and $f _ { 2 }$ are

ð28:2Þ $\Delta f _ { 2 } = \mu _ { 2 }   f _ { 2 }   \Delta t + \sigma _ { 2 }   f _ { 2 }   \Delta z$ ð28:3Þ

$$
\Delta f _ { 1 } = \mu _ { 1 }   f _ { 1 }   \Delta t + \sigma _ { 1 }   f _ { 1 }   \Delta z
$$

We can eliminate the $\Delta z$ by forming an instantaneously riskless portfolio consisting of $\sigma _ { 2 } f _ { 2 }$ of the first derivative and $- \sigma _ { 1 } f _ { 1 }$ of the second derivative. If ∏ is the value of the portfolio, then

$$
\Pi = ( \sigma _ { 2 } f _ { 2 } ) f _ { 1 } - ( \sigma _ { 1 } f _ { 1 } ) f _ { 2 }\tag{ð28:4Þ}
$$

and

$$
\Delta \Pi = \sigma _ { 2 }   f _ { 2 }   \Delta f _ { 1 } - \sigma _ { 1 }   f _ { 1 }   \Delta f _ { 2 }
$$

Substituting from equations (28.2) and (28.3), this becomes

$$
\Delta \Pi = ( \mu _ { 1 } \sigma _ { 2 } f _ { 1 } f _ { 2 } - \mu _ { 2 } \sigma _ { 1 } f _ { 1 } f _ { 2 } ) \Delta t\tag{ð28:5Þ}
$$
<!-- page 680 -->

Because the portfolio is instantaneously riskless, it must earn the risk-free rate. Hence,

$$
\Delta \Pi = r \Pi   \Delta t
$$

Substituting into this equation from equations (28.4) and (28.5) gives

$$
\mu _ { 1 } \sigma _ { 2 } - \mu _ { 2 } \sigma _ { 1 } = r \sigma _ { 2 } - r \sigma _ { 1 }
$$

or

$$
\frac { \mu _ { 1 } - r } { \sigma _ { 1 } }   =   \frac { \mu _ { 2 } - r } { \sigma _ { 2 } }\tag{ð28:6Þ}
$$

Note that the left-hand side of equation (28.6) depends only on the parameters of the process followed by $f _ { 1 }$ and the right-hand side depends only on the parameters of the process followed by $f _ { 2 } .$ . Define λ as the value of each side in equation (28.6), so that

$$
\frac{\mu_{1}-r}{\sigma_{1}}=\frac{\mu_{2}-r}{\sigma_{2}}=\lambda
$$

Dropping subscripts, equation (28.6) shows that if $\cdot f$ is the price of a derivative dependent only on $\theta$ and t with

$$
{ \frac { d f } { f } } = \mu   d t + \sigma   d z
$$

then

f ¼  dt þ  dz ð28:7Þ ${ \frac { \mu - r } { \sigma } } = \lambda$  ¼  ð28:8Þ

The parameter λ is known as the market price of risk of $\theta .$ (In the context of portfolio performance measurement, it is known as the Sharpe ratio.) It can be dependent on both $\theta$ and $t ,$ but it is not dependent on the nature of the derivative $f .$ Our analysis shows that, for no arbitrage, $( \mu - r ) / \sigma$ must at any given time be the same for all derivatives that are dependent only on $\theta$ and $t .$

The market price of risk of $^ { \circ } \theta$ measures the trade-offs between risk and return that are made for securities dependent on $\theta .$ Equation (28.8) can be written

r ¼  ð28:9Þ

$$
\mu - r = \lambda \sigma
$$

The variable $\sigma$ can be loosely interpreted as the quantity of θ-risk present in $f .$ On the right-hand side of the equation, the quantity of θ-risk is multiplied by the price of θ-risk. The left-hand side is the expected return, in excess of the risk-free interest rate, that is required to compensate for this risk. Equation (28.9) is analogous to the capital asset pricing model, which relates the expected excess return on a stock to its risk. This chapter will not be concerned with the measurement of the market price of risk. This will be discussed in Chapter 35 when the evaluation of real options is considered.

It is natural to assume that $\sigma ,$ the coefficient of dz, in equation (28.7) is the volatility of $f .$ In fact, $\sigma$ can be negative. This will be the case when $f$ is negatively related to $\theta$ (so that $\partial f / \partial \theta$ is negative). It is the absolute value $| \sigma |$ of σ that is the volatility of $f .$ One way of understanding this is to note that the process for $f$ has the same statistical properties when we replace $d z$ by $- d z .$ .

Chapter 5 distinguished between investment assets and consumption assets. An investment asset is an asset that is bought or sold purely for investment purposes by some investors. Consumption assets are held primarily for consumption. Equation (28.8)
<!-- page 681 -->

is true for all investment assets that provide no income and depend only on $\theta .$ If the variable $\theta$ itself happens to be such an asset, then

$$
\frac { m - r } { s }   =   \lambda
$$

But, in other circumstances, this relationship is not necessarily true.

# Example 28.1

Consider a derivative whose price is positively related to the price of oil and depends on no other stochastic variables. Suppose that it provides an expected return of $1 2 \%$ per annum and has a volatility of $\dot { \cdot } 2 0 \%$ per annum. Assume that the risk-free interest rate is $8 \%$ per annum. It follows that the market price of risk of oil is

$$
\frac { 0 . 1 2 - 0 . 0 8 } { 0 . 2 }   =   0 . 2
$$

Note that oil is a consumption asset rather than an investment asset, so its market price of risk cannot be calculated from equation (28.8) by setting  equal to the expected return from an investment in oil and σ equal to the volatility of oil prices.

# Example 28.2

Consider two securities, both of which are positively dependent on the 90-day interest rate. Suppose that the first one has an expected return of $3 \%$ per annum and a volatility of $\colon 2 0 \%$ per annum, and the second one has a volatility of 30% per annum. Assume that the instantaneous risk-free rate of interest is $6 \%$ per annum. The market price of interest rate risk is, using the expected return and volatility for the first security,

$$
\cfrac { 0 . 0 3 - 0 . 0 6 } { 0 . 2 } = - 0 . 1 5
$$

From a rearrangement of equation (28.9), the expected return from the second security is, therefore,

$$
0.06 - 0.15 \times 0.3 = 0.015
$$

or 1.5% per annum.

# Alternative Worlds

The process followed by derivative price $f$ is

$$
d f = \mu f   d t + \sigma f   d z
$$

The value of $\mu$ depends on the risk preferences of investors. In a world where the market price of risk is zero, $\lambda$ equals zero. From equation (28.9) $\mu = r ,$ , so that the process followed by $f \mathrm { ~ i ~ }$ is

$$
d f = r f   d t + \sigma f   d z
$$

We will refer to this as the traditional risk-neutral world.

Other assumptions about the market price of risk, $\lambda ,$ enable other worlds that are internally consistent to be defined. From equation (28.9),

$$
\mu = r + \lambda \sigma
$$
<!-- page 682 -->

so that

$$
d f = ( r + \lambda \sigma ) f   d t + \sigma f   d z\tag{ð28:10Þ}
$$

The market price of risk of a variable determines the growth rates of all securities dependent on the variable. As we move from one market price of risk to another, the expected growth rates of security prices change, but their volatilities remain the same. This is Girsanov’s theorem, which we illustrated for the binomial model in Section 13.7. Choosing a particular market price of risk is also referred to as defining the probability measure. Some value of the market price of risk corresponds to the ‘‘real world’’ and the growth rates of security prices that are observed in practice.

# 28.2 SEVERAL STATE VARIABLES

Suppose that n variables, $\theta _ { 1 } ,   \theta _ { 2 } , \ldots ,   \theta _ { n } ,$ , follow stochastic processes of the form

$$
\frac { d \theta _ { i } } { \theta _ { i } }   =   m _ { i }   d t + s _ { i }   d z _ { i }\tag{ð28:11Þ}
$$

for $i = 1 , 2 , \ldots , n ,$ , where the $d z _ { i }$ are Wiener processes. The parameters $m _ { i }$ and $s _ { i }$ are expected growth rates and volatilities and may be functions of the $\theta _ { i }$ and time. Equation (14A.10) in the appendix to Chapter 14 provides a version of $\mathrm { I t } \hat { \mathrm { o } }   ^ { \prime } \mathrm { s }$ lemma that covers functions of several variables. It shows that the process for the price $f$ of a security that is dependent on the $\theta _ { i }$ has n stochastic components. It can be written

$$
{ \cfrac { d f } { f } } = \mu   d t + \sum _ { i = 1 } ^ { n } \sigma _ { i }   d z _ { i } .\tag{ð28:12Þ}
$$

In this equation, $\mu$ is the expected return from the security and $\sigma _ { i }   d z _ { i }$ is the component of the risk of this return attributable to $\theta _ { i }$ . Both $\mu$ and the $\sigma _ { i }$ are potentially dependent on the $\theta _ { i }$ and time.

Technical Note 30 at www.rotman.utoronto.ca/\~hull/TechnicalNotes shows that

$$
\mu - r = \sum _ { i = 1 } ^ { n } \lambda _ { i } \sigma _ { i }\tag{ð28:13Þ}
$$

where $\lambda _ { i }$ is the market price of risk for $\theta _ { i } .$ . This equation relates the expected excess return that investors require on the security to the $\lambda _ { i }$ and $\sigma _ { i } .$ . Equation (28.9) is the particular case of this equation when $n = 1 .$ . The term $\lambda _ { i } \sigma _ { i }$ on the right-hand side measures the extent that the excess return required by investors on a security is affected by the dependence of the security on $\theta _ { i } .$ . If $: \lambda _ { i } \sigma _ { i } = 0$ , there is no effect; if $\lambda _ { i } \sigma _ { i } > 0 ,$ , investors require a higher return to compensate them for the risk arising from $\theta _ { i } ;$ i $\mathrm { ~ f ~ } \lambda _ { i } \sigma _ { i } < 0$ , the dependence of the security on $\theta _ { i }$ causes investors to require a lower return than would otherwise be the case. The $\lambda _ { i } \sigma _ { i } < 0$ situation occurs when the variable has the effect of reducing rather than increasing the risks in the portfolio of a typical investor.

# Example 28.3

A stock price depends on three underlying variables: the price of oil, the price of gold, and the performance of a stock index. Suppose that the market prices of risk for these variables are 0.2, —0.1, and 0.4, respectively. Suppose also that the $\sigma _ { i }$ in
<!-- page 683 -->

equation (28.12) corresponding to the three variables have been estimated as 0.05, 0.1, and 0.15, respectively. The excess return on the stock over the risk-free rate is

$$
0.2 \times 0.05 - 0.1 \times 0.1 + 0.4 \times 0.15 = 0.06
$$

or 6.0% per annum. If variables other than those considered affect the stock price, this result is still true provided that the market price of risk for each of these other variables is zero.

Equation (28.13) is closely related to arbitrage pricing theory, developed by Stephen Ross in $\dot { 1 9 7 6 . ^ { 2 } }$ The continuous-time version of the capital asset pricing model (CAPM) can be regarded as a particular case of the equation. CAPM (see appendix to Chapter 3) argues that an investor requires excess returns to compensate for any risk that is correlated to the risk in the return from the stock market, but requires no excess return for other risks. Risks that are correlated with the return from the stock market are referred to as systematic; other risks are referred to as nonsystematic. If CAPM is true, then $\lambda _ { i }$ is proportional to the correlation between changes in $\theta _ { i }$ and the return from the market. When $\theta _ { i }$ is uncorrelated with the return from the market, $\lambda _ { i }$ is zero.

# 28.3 MARTINGALES

A martingale is a zero-drift stochastic process.3 A variable $\theta$ follows a martingale if its process has the form

$$
d \theta = \sigma   d z
$$

where dz is a Wiener process. The variable $\sigma$ may itself be stochastic. It can depend on $\theta$ and other stochastic variables. A martingale has the convenient property that its expected value at any future time is equal to its value today. This means that

$$
E ( \theta _ { T } ) = \theta _ { 0 }
$$

where $\theta _ { 0 }$ and $\theta _ { T }$ denote the values of $\cdot _ { \theta }$ at times zero and $T ,$ respectively. To understand this result, note that over a very small time interval the change in $\theta$ is normally distributed with zero mean. The expected change in $\theta$ over any very small time interval is therefore zero. The change in $\theta$ between time 0 and time $T$ is the sum of its changes over many small time intervals. It follows that the expected change in $\theta$ between time 0 and time T must also be zero.

# The Equivalent Martingale Measure Result

Suppose that f and $g$ are the prices of traded securities dependent on a single source of uncertainty. Assume that the securities provide no income during the time period under consideration and define $\phi = f / g . ^ { 4 }$ The variable $\phi$ is the relative price of $f$ with respect to $g .$ It can be thought of as measuring the price of f in units of $g$ rather than dollars. The security price $g$ is referred to as the numeraire.
<!-- page 684 -->

The equivalent martingale measure result shows that, when there are no arbitrage opportunities, $\phi$ is a martingale for some choice of the market price of risk. What is more, for a given numeraire security $g ,$ the same choice of the market price of risk makes $\phi$ a martingale for all securities $f .$ This choice of the market price of risk is the volatility of $\stackrel { \circ } { \cdot } g .$ . In other words, when the market price of risk is set equal to the volatility of $g ,$ the ratio $f / g$ is a martingale for all security prices $f .$ (Note that the market price of risk has the same dimension as volatility. Both are ‘‘per square root of time.’’ Setting the market price of risk equal to a volatility is therefore dimensionally valid.)

To prove this result, suppose that the volatilities of $f$ and $g$ are $\sigma _ { f }$ and $\sigma _ { g } .$ From equation (28.10), in a world where the market price of risk is $\sigma _ { g } ,$

$$
d f = ( r + \sigma _ { g } \sigma _ { f } ) f   d t + \sigma _ { f } f   d z
$$

$$
d g = ( r + \sigma _ { g } ^ { 2 } ) g   d t + \sigma _ { g } g   d z
$$

Using $\mathrm { I t } \hat { \mathrm { o } }   ^ { \prime } \mathrm { s }$ lemma gives

$$
d \ln f = ( r + \sigma _ { g } \sigma _ { f } - \sigma _ { f } ^ { 2 } / 2 )   d t + \sigma _ { f }   d z
$$

$$
d \ln g = ( r + \sigma _ { g } ^ { 2 } / 2 )   d t + \sigma _ { g }   d z
$$

so that

$$
d ( \ln f - \ln g ) = ( \sigma _ { g } \sigma _ { f } - \sigma _ { f } ^ { 2 } / 2 - \sigma _ { g } ^ { 2 } / 2 )   d t + ( \sigma _ { f } - \sigma _ { g } )   d z
$$

or

$$
d \biggl ( \ln { \frac { f } { g } } \biggr ) = - { \frac { ( \sigma _ { f } - \sigma _ { g } ) ^ { 2 } } { 2 } }   d t + ( \sigma _ { f } - \sigma _ { g } )   d z .
$$

Itoˆ $^ { \circ } \mathrm { s }$ lemma can be used to determine the process for $f / g$ from the process for $\ln ( f / g )$ :

$$
d \biggl ( \frac { f } { g } \biggr ) = ( \sigma _ { f } - \sigma _ { g } ) \frac { f } { g }   d z\tag{ð28:14Þ}
$$

This shows that $f / g$ is a martingale and proves the equivalent martingale measure result. $\mathbf { W } \mathbf { e }$ will refer to a world where the market price of risk is the volatility $\sigma _ { g }$ of $^ { \prime } g$ as a world that is forward risk neutral with respect to $g .$

Because $f / g$ is a martingale in a world that is forward risk neutral with respect to $g ,$ it follows from the result at the beginning of this section that

$$
\cfrac { f _ { 0 } } { g _ { 0 } } = E _ { g } \bigg ( \cfrac { f _ { T } } { g _ { T } } \bigg )
$$

or

$$
f _ { 0 } = g _ { 0 } E _ { g } \bigg ( \cfrac { f _ { T } } { g _ { T } } \bigg )\tag{ð28:15Þ}
$$

where $E _ { g }$ denotes the expected value in a world that is forward risk neutral with respect to $g .$

# 28.4 ALTERNATIVE CHOICES FOR THE NUMERAIRE

We now present a number of examples of the equivalent martingale measure result. The first example shows that it is consistent with the traditional risk-neutral valuation result
<!-- page 685 -->

used in earlier chapters. The other examples prepare the way for the valuation of bond options, interest rate caps, and swap options in Chapter 29.

# Money Market Account as the Numeraire

The dollar money market account is a security that is worth $1 at time zero and earns the instantaneous risk-free rate $r$ at any given time.5 The variable $\textit { i r }$ may be stochastic. If we set $g$ equal to the money market account, it grows at rate $r$ so that

ð28:16Þ

$$
d g = r g   d t
$$

The drift of $g$ is stochastic, but the volatility of $\ulcorner _ { g }$ is zero. It follows from the results in Section 28.3 that $f / g$ is a martingale in a world where the market price of risk is zero. This is the world we defined earlier as the traditional risk-neutral world. From equation (28.15),

$$
f _ { 0 } = g _ { 0 } \hat { E } \bigg ( \cfrac { f _ { T } } { g _ { T } } \bigg )\tag{ð28:17Þ}
$$

where $\hat { E }$ denotes expectations in the traditional risk-neutral world.

In this case, $g _ { 0 } = 1$ and

$$
g _ { T } = e ^ { \int _ { 0 } ^ { T } r d t }
$$

so that equation (28.17) reduces to

$$
f _ { 0 } = \hat { E } \big ( e ^ { - \int _ { 0 } ^ { T } r   d t } f _ { T } \big )
$$

or

$$
f _ { 0 } = \hat { E } \big ( e ^ { - \bar { r } T } f _ { T } \big )
$$

 ð28:18Þ  ð28:19Þ

where $\bar { r }$ is the average value of $r$ between time $0$ and time $T .$ This equation shows that one way of valuing an interest rate derivative is to simulate the short-term interest rate r in the traditional risk-neutral world. On each trial the payoff is calculated and discounted at the average value of the short rate on the sampled path.

When the short-term interest rate $r$ is assumed to be constant, equation (28.19) reduces to

$$
f _ { 0 } = e ^ { - r T } \hat { E } ( f _ { T } )
$$

or the risk-neutral valuation relationship used in earlier chapters.

# Zero-Coupon Bond Price as the Numeraire

Define Pðt; TÞ as the price at time t of a risk-free zero-coupon bond that pays off $\lfloor \S 1 \rfloor$ at time T. We now explore the implications of setting $g$ equal to $P ( t , T )$ . Let $E _ { T }$ denote expectations in a world that is forward risk neutral with respect to $P ( t , T )$ . Because $g _ { T } = P ( T , T ) = 1$ and $g _ { 0 } = P ( 0 , T )$ , equation (28.15) gives

$$
f _ { 0 } = P ( 0 , T ) E _ { T } ( f _ { T } )\tag{28:20Þ}
$$
<!-- page 686 -->

Notice the difference between equations (28.20) and (28.19). In equation (28.19), the discounting is inside the expectations operator. In equation (28.20) the discounting, as represented by the $P ( 0 , T )$ term, is outside the expectations operator. The use of $P ( t , T )$ as the numeraire therefore considerably simplifies things for a security that provides a payoff solely at time $T .$ .

Consider any variable $\theta$ that is not an interest rate. $\boldsymbol { \Gamma } ^ { 6 }$ A forward contract on $\theta$ with maturity T is defined as a contract that pays off $[ \theta _ { T } - K$ at time $T ,$ , where $\theta _ { T }$ is the value $\theta$ at time $T .$ Define $f$ as the value of this forward contract. From equation (28.20),

$$
f _ { 0 } = P ( 0 , T ) [ E _ { T } ( \theta _ { T } ) - K ]
$$

The forward price, $F ,$ of $\theta$ is the value of K for which $f _ { 0 }$ equals zero. It therefore follows that

or

$$
\begin{array} { c } { { P ( 0 , T ) [ E _ { T } ( \theta _ { T } ) - F ] = 0 , } } \\ { { } } \\ { { F = E _ { T } ( \theta _ { T } ) } } \end{array}\tag{28:21Þ}
$$

Equation (28.21) shows that the forward price of any variable (except an interest rate) is its expected future spot price in a world that is forward risk neutral with respect to $P ( t , T )$ . Note the difference here between forward prices and futures prices. The argument in Section 18.7 shows that the futures price of a variable is the expected future spot price in the traditional risk-neutral world.

Equation (28.20) shows that any security that provides a payoff at time T can be valued by calculating its expected payoff in a world that is forward risk neutral with respect to a bond maturing at time T and discounting at the risk-free rate for maturity T. Equation (28.21) shows that it is correct to assume that the expected value of the underlying variables equal their forward values when computing the expected payoff.

# Interest Rates When Zero-Coupon Bond Price is the Numeraire

For the next result, define $R ( t , T , T ^ { * } )$ as the forward interest rate as seen at time t for the period between $T$ and $T ^ { * }$ expressed with a compounding period of $T ^ { * } - T$ . (For example, if $T ^ { * } - T = 0 . 5 ,$ , the interest rate is expressed with semiannual compounding; if $\bar { T ^ { * } - T } = 0 . 2 5 .$ , it is expressed with quarterly compounding; and so on.) The forward price, as seen at time $t ,$ of a zero-coupon bond lasting between times $T$ and $T ^ { * }$ is

$$
\frac { P ( t , T ^ { * } ) } { P ( t , T ) }
$$

A forward interest rate is defined differently from the forward value of most variables. A forward risk-free interest rate is the interest rate implied by the prices of risk-free zerocoupon bonds. The relationship is

$$
\frac { 1 } { [ 1 + ( T ^ { * } - T ) R ( t , T , T ^ { * } ) ] } = \frac { P ( t , T ^ { * } ) } { P ( t , T ) }
$$

so that

$$
R ( t , T , T ^ { * } ) = \frac { 1 } { T ^ { * } - T } \left[ \frac { P ( t , T ) } { P ( t , T ^ { * } ) } - 1 \right]
$$
<!-- page 687 -->

or

$$
R(t,T,T^*)=\frac{1}{T^*-T}\left[\frac{P(t,T)-P(t,T^*)}{P(t,T^*)}\right]
$$

Setting

$$
f   =   \frac { 1 } { T ^ { * } - T } [ P ( t , T ) - P ( t , T ^ { * } ) ]
$$

and $g = P ( t , T ^ { * } )$ , the equivalent martingale measure result shows that $R ( t , T , T ^ { * } )$ is a martingale in a world that is forward risk neutral with respect to $P ( t , T ^ { * } )$ . This means that

Þ ð28:22Þ

$$
R ( 0 , T , T ^ { * } ) = E _ { T ^ { * } } [ R ( T , T , T ^ { * } ) ]
$$

where $E _ { T ^ { * } }$ denotes expectations in a world that is forward risk neutral with respect to $P ( t , T ^ { * } )$ .

The variable $R ( 0 , T , T ^ { * } )$ is the forward interest rate between times $T$ and $T ^ { * }$ as seen at time $0 ,$ whereas $R ( T , T , T ^ { * } )$ is the realized interest rate between times $T$ and $T ^ { * }$ . Equation (28.22) therefore shows that the forward interest rate between times $T$ and $T ^ { * }$ equals the expected future interest rate in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $T ^ { * }$ . This result, when combined with that in equation (28.20), will be critical to an understanding of the standard market model for interest rate caps in the next chapter.

# Annuity Factor as the Numeraire

For the next application of equivalent martingale measure arguments, consider a LIBOR-for-fixed swap starting at a future time $T$ with payment dates at times $T _ { 1 }$ , $T _ { 2 } ,   \ldots ,   T _ { N } .$ . In the swap, a fixed rate of interest is exchanged for the LIBOR floating rate. Define $T _ { 0 } = T$ . Assume that the notional principal is $1. Suppose that the forward swap rate (i.e., the interest rate on the fixed side that makes the swap have a value of zero) is $s ( t )$ at time $t ( t \leqslant T )$ . The value of the fixed side of the swap is

$$
s ( t ) A ( t )
$$

where

$$
A ( t ) = \sum _ { i = 0 } ^ { N - 1 } ( T _ { i + 1 } - T _ { i } ) P ( t , T _ { i + 1 } )
$$

Assume that we are using LIBOR discounting. When the principal is added to the payment on the last payment date of a swap, the value of the floating side of the swap on the initiation date equals the underlying principal. (This is because the floating side is then a LIBOR floating rate note and discounting is at LIBOR. It will be recalled that this type of argument leads to the procedure in Section 7.7 for valuing a swap in terms of bonds.) It follows that if $1 is added at time $T _ { N } ,$ the floating side is worth $1 at time $T _ { 0 } .$ . The value of $1 received at time $T _ { N }$ is $P ( t , T _ { N } )$ . The value of $1 at time $T _ { 0 }$ is $P ( t , T _ { 0 } )$ . The value of the floating side at time t is, therefore,

$$
P ( t , T _ { 0 } ) - P ( t , T _ { N } )
$$

Equating the values of the fixed and floating sides gives

$$
s ( t ) A ( t ) = P ( t , T _ { 0 } ) - P ( t , T _ { N } )
$$
<!-- page 688 -->

or

$$
s(t) = \frac{P(t, T_0) - P(t, T_N)}{A(t)}\tag{ð28:23Þ}
$$

The equivalent martingale measure result can be applied by setting $f$ equal to $\bar { P ( t , T _ { 0 } ) - P ( t , T _ { N } ) }$ and $g$ equal to $A ( t )$ . This leads to

ð28:24Þ

$$
s ( t ) = E _ { A } [ s ( T ) ]
$$

where $E _ { A }$ denotes expectations in a world that is forward risk neutral with respect to $A ( t )$ . Therefore, in a world that is forward risk neutral with respect to $A ( t ) ,$ , the expected future swap rate is the current swap rate.

For any security, $f ,$ the result in equation (28.15) shows that

$$
f _ { 0 } = A ( 0 ) E _ { A } \bigg [ \frac { f _ { T } } { A ( T ) } \bigg ]\tag{ð28:25Þ}
$$

This result, when combined with the result in equation (28.24), will be critical to an understanding of the standard market model for European swap options in the next chapter. As we shall see, it can be extended to cover OIS discounting.

# 28.5 EXTENSION TO SEVERAL FACTORS

The results presented in Sections 28.3 and 28.4 can be extended to cover the situation when there are many independent factors.7 Assume that there are $n$ independent factors and that the processes for $f$ and $g$ in the traditional risk-neutral world are

$$
d f = r f   d t + \sum _ { i = 1 } ^ { n } \sigma _ { f , i }   f   d z _ { i }
$$

and

$$
d g = r g   d t + \sum _ { i = 1 } ^ { n } \sigma _ { g , i } g   d z _ { i } .
$$

It follows from Section 28.2 that other internally consistent worlds can be defined by setting

$$
df = \left[ r + \sum_{i=1}^{n} \lambda_i \sigma_{f,i} \right] f   dt + \sum_{i=1}^{n} \sigma_{f,i} f   dz_i
$$

and

$$
d g = \left[ r + \sum _ { i = 1 } ^ { n } \lambda _ { i } \sigma _ { g , i } \right] g   d t + \sum _ { i = 1 } ^ { n } \sigma _ { g , i } g   d z _ { i } ,
$$

where the $\lambda_{i} \left( 1 \leqslant i \leqslant n \right)$ are the n market prices of risk. One of these other worlds is the real world.

The definition of forward risk neutrality can be extended so that a world is forward risk neutral with respect to $g ,$ where $\lambda _ { i } = \sigma _ { g , i }$ for all $i .$ It can be shown from $\mathrm { I t } \hat { \mathrm { o } }   ^ { \prime } \mathrm { s }$ lemma, using the fact that the $d z _ { i }$ are uncorrelated, that the process followed by $f / g$ in
<!-- page 689 -->

this world has zero drift (see Problem 28.12). The rest of the results in the last two sections (from equation (28.15) onward) are therefore still true.

# 28.6 BLACK’S MODEL REVISITED

Section 18.8 explained that Black’s model is a popular tool for pricing European options in terms of the forward or futures price of the underlying asset when interest rates are constant. We are now in a position to relax the constant interest rate assumption and show that Black’s model can be used to price European options in terms of the forward price of the underlying asset when interest rates are stochastic.

Consider a European call option on an asset with strike price K that lasts until time T. From equation (28.20), the option’s price is given by

K; 0Þ ð28:26Þ

$$
c = P ( 0 , T ) E _ { T } [ \operatorname* { m a x } ( S _ { T } - K ,   0 ) ]
$$

where $S _ { T }$ is the asset price at time $T$ and $E _ { T }$ denotes expectations in a world that is forward risk neutral with respect to $P ( t , T )$ . Define $F _ { 0 }$ and $F _ { T }$ as the forward price of the asset at time 0 and time T for a contract maturing at time T. Because $S _ { T } = F _ { T } ,$ ,

$$
c = P ( 0 , T ) E _ { T } [ \operatorname* { m a x } ( F _ { T } - K ,   0 ) ]
$$

Assume thatof ln $\iota ( F _ { T } )$ equal $F _ { T }$ is to $\sigma _ { F } \sqrt { T }$ mal in the world being considered, with the standard deviation.ThiscouldbebecausetheforwardpricefollowsastochasticEquation(15A.1)showsthat process with volatility $\sigma _ { F } .$

$$
E _ { T } [ \operatorname* { m a x } ( F _ { T } - K , 0 ) ] = E _ { T } ( F _ { T } ) N ( d _ { 1 } ) - K N ( d _ { 2 } )\tag{28:27Þ}
$$

where

$$
\begin{aligned}d_{1} &= \frac{\ln[E_{T}(F_{T})/K] + \sigma_{F}^{2}T/2}{\sigma_{F}\sqrt{T}} \\d_{2} &= \frac{\ln[E_{T}(F_{T})/K] - \sigma_{F}^{2}T/2}{\sigma_{F}\sqrt{T}}\end{aligned}
$$

From equation (28.21), $E _ { T } ( F _ { T } ) = E _ { T } ( S _ { T } ) = F _ { 0 } .$ . Hence,

$$
c = P ( 0 , T ) [ F _ { 0 } N ( d _ { 1 } ) - K N ( d _ { 2 } ) ]\tag{ð28:28Þ}
$$

where

$$
\begin{aligned}d_{1} = & \frac{\ln[F_{0}/K] + \sigma_{F}^{2}T/2}{\sigma_{F}\sqrt{T}}, \\d_{2} = & \frac{\ln[F_{0}/K] - \sigma_{F}^{2}T/2}{\sigma_{F}\sqrt{T}}.\end{aligned}
$$

Similarly,

$$
p = P ( 0 , T ) [ K N ( - d _ { 2 } ) - F _ { 0 } N ( - d _ { 1 } ) ]\tag{ð28:29Þ}
$$

where $p$ is the price of a European put option on the asset with strike price K and time to maturity T. This is Black’s model. It applies to both investment and consumption assets and, as we have just shown, is true when interest rates are stochastic provided that $F _ { 0 }$ is the forward asset price. The variable $\sigma _ { F }$ can be interpreted as the volatility of the forward asset price.
<!-- page 690 -->

# 28.7 OPTION TO EXCHANGE ONE ASSET FOR ANOTHER

Consider next an option to exchange an investment asset worth U for an investment asset worth V. This has already been discussed in Section 26.14. Suppose that the volatilities of U and $V$ are $\sigma _ { U }$ and $\sigma _ { V }$ and the coefficient of correlation between them is $\rho .$

Assume first that the assets provide no income and choose the numeraire security $g$ to be $U .$ . Setting $f = V$ in equation (28.15) gives

$$
V _ { 0 } = U _ { 0 } E _ { U } \biggl ( \cfrac { V _ { T } } { U _ { T } } \biggr )\tag{ð28:30Þ}
$$

where $E _ { U }$ denotes expectations in a world that is forward risk neutral with respect to $U .$ .

The variable $f$ in equation (28.15) can be set equal to the value of the option under consideration, so that $f _ { T } = \operatorname* { m a x } ( V _ { T } - U _ { T } ,   0 )$ . It follows that

or

$$
\begin{array} { r } { f _ { 0 } = U _ { 0 }   E _ { U } \bigg [ \cfrac { \operatorname* { m a x } ( V _ { T } - U _ { T } , \: 0 ) } { U _ { T } } \bigg ] , } \\ { } \\ { f _ { 0 } = U _ { 0 }   E _ { U } \bigg [ \operatorname* { m a x } \biggl ( \cfrac { V _ { T } } { U _ { T } } - 1 , \: 0 \biggr ) \bigg ] . } \end{array}\tag{ð28:31Þ}
$$

The volatility of $V / U$ is $\hat { \sigma }$ (see Problem 28.13), where

$$
\hat { \sigma } ^ { 2 } = \sigma _ { U } ^ { 2 } + \sigma _ { V } ^ { 2 } - 2 \rho \sigma _ { U } \sigma _ { V }
$$

From equation(15A.1), equation (28.31) becomes

$$
f _ { 0 } = U _ { 0 } \left[ E _ { U } \left( \frac { V _ { T } } { U _ { T } } \right) N ( d _ { 1 } ) - N ( d _ { 2 } ) \right]
$$

where

$$
d _ { 1 } = \frac { \ln ( V _ { 0 } / U _ { 0 } ) + \hat { \sigma } ^ { 2 } T / 2 } { \hat { \sigma } \sqrt { T } } \quad \mathrm { a n d } \quad d _ { 2 } = d _ { 1 } - \hat { \sigma } \sqrt { T }
$$

Substituting from equation (28.30) gives

$$
f _ { 0 } = V _ { 0 } N ( d _ { 1 } ) - U _ { 0 } N ( d _ { 2 } )\tag{28:32Þ}
$$

This is the value of an option to exchange one asset for another when the assets provide no income.

Problem 28.8 shows that, when f and $g$ provide income at rate $q _ { f }$ and $q _ { g } ,$ equation (28.15) becomes

$$
f _ { 0 } = g _ { 0 } e ^ { ( q _ { f } - q _ { g } ) T } E _ { g } \bigg ( \frac { f _ { T } } { g _ { T } } \bigg )
$$

This means that equations (28.30) and (28.31) become

$$
E _ { U } \bigg ( \cfrac { V _ { T } } { U _ { T } } \bigg ) = e ^ { ( q _ { U } - q _ { V } ) T } \cfrac { V _ { 0 } } { U _ { 0 } }
$$
<!-- page 691 -->

and

$$
f_{0} = e^{-q_{U}T}U_{0}E_{U}\left[ \max\left( \frac{V_{T}}{U_{T}} - 1, 0 \right) \right]
$$

and equation (28.32) becomes

$$
f _ { 0 } = e ^ { - q _ { V } T } V _ { 0 } N ( d _ { 1 } ) - e ^ { - q _ { U } T } U _ { 0 } N ( d _ { 2 } )
$$

with $d _ { 1 }$ and $d _ { 2 }$ being redefined as

$$
d_{1}=\frac{\ln(V_{0}/U_{0})+(q_{U}-q_{V}+\hat{\sigma}^{2}/2)T}{\hat{\sigma}\sqrt{T}} \quad \text { and } \quad d_{2}=d_{1}-\hat{\sigma}\sqrt{T}
$$

This is the result given in equation (26.5) for the value of an option to exchange one asset for another.

# 28.8 CHANGE OF NUMERAIRE

In this section, we consider the impact of a change in numeraire on the process followed by a market variable. Suppose first that the variable is the price of a traded security, $f .$ In a world where the market price of $d z _ { i }$ risk is $\lambda _ { i } ,$

$$
df = \left[ r + \sum_{i = 1}^{n} \lambda_{i} \sigma_{f,i} \right] f   dt + \sum_{i = 1}^{n} \sigma_{f,i} f   dz_{i}
$$

Similarly, when it is $\lambda _ { i } ^ { * } ,$ ,

$$
df = \left[ r + \sum_{i=1}^{n} \lambda_{i}^{*} \sigma_{f,i} \right] f   dt + \sum_{i=1}^{n} \sigma_{f,i} f   dz_{i}
$$

The effect of moving from the first world to the second is therefore to increase the expected growth rate of the price of any traded security $f$ by

$$
\sum _ { i = 1 } ^ { n } ( \lambda _ { i } ^ { * } - \lambda _ { i } ) \sigma _ { f , i } .
$$

Consider next a variable v that is not the price of a traded security. As shown in Technical Note 20 at www.rotman.utoronto.ca/\~hull/TechnicalNotes, the expected growth rate of v responds to a change in the market price of risk in the same way as the expected growth rate of the prices of traded securities. It increases by

$$
\alpha _ { v } = \sum _ { i = 1 } ^ { n } ( \lambda _ { i } ^ { * } - \lambda _ { i } ) \sigma _ { v , i } .\tag{ð28:33Þ}
$$

where $\sigma _ { v , i }$ is the ith component of the volatility of $v .$
<!-- page 692 -->

When we move from a numeraire of $g$ to a numeraire of 1 $h ,   \lambda _ { i } = \sigma _ { g , i }$ and $\lambda _ { i } ^ { * } = \sigma _ { h , i } .$ Define $w = h / g$ and $\sigma _ { w , i }$ as the ith component of the volatility of w. From $\mathrm { I t } \hat { \mathrm { o } }   ^ { \prime } \mathrm { s }$ lemma (see Problem 28.13),

$$
\sigma _ { w , i } = \sigma _ { h , i } - \sigma _ { g , i }
$$

so that equation (28.33) becomes

$$
\alpha _ { v } = \sum _ { i = 1 } ^ { n } \sigma _ { w , i }   \sigma _ { v , i } .\tag{ð28:34Þ}
$$

We will refer to w as the numeraire ratio. Equation (28.34) is equivalent to

ð28:35Þ

$$
\alpha _ { v } = \rho \sigma _ { v } \sigma _ { w }
$$

where $\sigma _ { v }$ is the total volatility of $v , ~ \sigma _ { w }$ is the total volatility of $w ,$ and $\rho$ is the instantaneous correlation between changes in v and $w _ { \cdot } ^ { \dagger }$ 8

This is a surprisingly simple result. The adjustment to the expected growth rate of a variable $v$ when we change from one numeraire to another is the instantaneous covariance between the percentage change in $v$ and the percentage change in the numeraire ratio. This result will be used when timing and quanto adjustments are considered in Chapter 30.

A particular case of the results in this section is when we move from the real world to the traditional risk-neutral world (where all the market prices of risk are zero). From equation (28.33), the growth rate of v changes b $\begin{array} { r } { \mathrm { y } - \sum _ { i = 1 } ^ { n } \bar { \lambda } _ { i } \sigma _ { v , i } . } \end{array}$ . This corresponds to the result in equation (28.13) when v is the price of a traded security. We have shown that it is also true when v is not the price of a traded security. In general, the way that we move from one world to another for variables that are not the prices of traded securities is the same as for those that are.

# SUMMARY

The market price of risk of a variable defines the trade-offs between risk and return for traded securities dependent on the variable. When there is one underlying variable, a derivative’s excess return over the risk-free rate equals the market price of risk multiplied by the derivative’s volatility. When there are many underlying variables, the excess return is the sum of the market price of risk multiplied by the volatility for each variable.

A powerful tool in the valuation of derivatives is risk-neutral valuation. This was introduced in Chapters 13 and 15. The principle of risk-neutral valuation shows that, if we assume that the world is risk neutral when valuing derivatives, we get the right answer—not just in a risk-neutral world, but in all other worlds as well. In the

$$
\Delta w = \dots + \sum \sigma _ { w , i }   w \epsilon _ { i } \sqrt { \Delta t }
$$

$$
\rho \sigma _ { v } \sigma _ { w } = \sum \sigma _ { w , i }   \sigma _ { v , i }
$$
<!-- page 693 -->

traditional risk-neutral world, the market price of risk of all variables is zero. This chapter has extended the principle of risk-neutral valuation. It has shown that, when interest rates are stochastic, there are many interesting and useful alternatives to the traditional risk-neutral world.

A martingale is a zero drift stochastic process. Any variable following a martingale has the simplifying property that its expected value at any future time equals its value today. The equivalent martingale measure result shows that, if $\textsf { c } _ { g }$ is a security price, there is a world in which the ratio $f / g$ is a martingale for all security prices $f .$ It turns out that, by appropriately choosing the numeraire security $g ,$ the valuation of many interest rate dependent derivatives can be simplified.

This chapter has used the equivalent martingale measure result to extend Black’s model to the situation where interest rates are stochastic and to value an option to exchange one asset for another. In Chapters 29 to 33, it will be useful in valuing interest rate derivatives.

# FURTHER READING

Baxter, M., and A. Rennie, Financial Calculus. Cambridge University Press, 1996.

Cox, J. C., J. E. Ingersoll, and S. A. Ross, ‘‘An Intertemporal General Equilibrium Model of Asset Prices,’’ Econometrica, 53 (1985): 363–84.

Duffie, D., Dynamic Asset Pricing Theory, 3rd edn. Princeton University Press, 2001.

Harrison, J. M., and D. M. Kreps, ‘‘Martingales and Arbitrage in Multiperiod Securities Markets,’’ Journal of Economic Theory, 20 (1979): 381–408.

Harrison, J. M., and S. R. Pliska, ‘‘Martingales and Stochastic Integrals in the Theory of Continuous Trading,’’ Stochastic Processes and Their Applications, 11 (1981): 215–60.

# Practice Questions (Answers in the Solutions Manual)

28.1. How is the market price of risk defined for a variable that is not the price of an investment asset?

28.2. Suppose that the market price of risk for gold is zero. If the storage costs are 1% per annum and the risk-free rate of interest is 6% per annum, what is the expected growth rate in the price of gold? Assume that gold provides no income.

28.3. Consider two securities both of which are dependent on the same market variable. The expected returns from the securities are 8% and 12%. The volatility of the first security is 15%. The instantaneous risk-free rate is 4%. What is the volatility of the second security?

28.4. An oil company is set up solely for the purpose of exploring for oil in a certain small area of Texas. Its value depends primarily on two stochastic variables: the price of oil and the quantity of proven oil reserves. Discuss whether the market price of risk for the second of these two variables is likely to be positive, negative, or zero.

28.5. Deduce the differential equation for a derivative dependent on the prices of two non-dividend-paying traded securities by forming a riskless portfolio consisting of the derivative and the two traded securities.
<!-- page 694 -->

28.6. Suppose that an interest rate x follows the process

$$
dx = a(x_0 - x)   dt + c \sqrt{x}   dz
$$

xÞ dt þ c ffiffiffi

where $a ,   x _ { 0 } ,$ and $c$ are positive constants. Suppose further that the market price of risk for x is λ. What is the process for x in the traditional risk-neutral world?

28.7. Prove that, when the security f provides income at rate $q ,$ equation (28.9) becomes $\mu + q - r = \lambda \sigma$ . (Hint: Form a new security $f ^ { * }$ that provides no income by assuming that all the income from $f$ is reinvested in $f . )$

28.8. Show that when $f$ and g provide income at rates $q _ { f }$ and $q _ { g } ,$ respectively, equation (28.15) becomes

$$
f _ { 0 } = g _ { 0 } e ^ { ( q _ { f } - q _ { g } ) T } E _ { g } \bigg ( \frac { f _ { T } } { g _ { T } } \bigg )
$$

(Hint: Form new securities $f ^ { * }$ and $g ^ { * }$ that provide no income by assuming that all the income from $f$ is reinvested in $f$ and all the income in $g$ is reinvested in $g . )$

28.9. ‘‘The expected future value of an interest rate in a risk-neutral world is greater than it is in the real world.’’ What does this statement imply about the market price of risk for (a) an interest rate and (b) a bond price. Do you think the statement is likely to be true? Give reasons.

28.10. The variable S is an investment asset providing income at rate q measured in currency A. It follows the process $d S = \mu _ { S } S   d t + \sigma _ { S } S   d z$

in the real world. Defining new variables as necessary, give the process followed by S, and the corresponding market price of risk, in:

(a) A world that is the traditional risk-neutral world for currency A

(b) A world that is the traditional risk-neutral world for currency B

(c) A world that is forward risk neutral with respect to a zero-coupon currency A bond maturing at time T

(d) A world that is forward risk neutral with respect to a zero coupon currency B bond maturing at time T.

28.11. Explain the difference between the way a forward interest rate is defined and the way the forward values of other variables such as stock prices, commodity prices, and exchange rates are defined.

28.12. Prove the result in Section 28.5 that when

$$
df = \left[ r + \sum_{i = 1}^{n} \lambda_{i} \sigma_{f,i} \right] f   dt + \sum_{i = 1}^{n} \sigma_{f,i} f   dz_{i}
$$

and

$$
d g = \left[ r + \sum _ { i = 1 } ^ { n } \lambda _ { i } \sigma _ { g , i } \right] g   d t + \sum _ { i = 1 } ^ { n } \sigma _ { g , i } g   d z _ { i }
$$

with the $d z _ { i }$ uncorrelated, $f / g$ is a martingale for $\lambda _ { i } = \sigma _ { g , i } .$ . (Hint: Start by using equation $(14 A .11)$ to get the processes for ln $f$ and ln $g . )$

28.13. Show that when $w = h / g$ and h and g are each dependent on n Wiener processes, the ith component of the volatility of $w$ is the ith component of the volatility of h minus the ith component of the volatility of $g .$ (Hint: Start by using equation (14A.11) to get the processes for ln $1   g$ and ln h.)

28.14. ‘‘If X is the expected value of a variable, X follows a martingale.’’ Explain this statement.
<!-- page 695 -->

# Further Questions

28.15. A security’s price is positively dependent on two variables: the price of copper and the yen/dollar exchange rate. Suppose that the market price of risk for these variables is 0.5 and 0.1, respectively. If the price of copper were held fixed, the volatility of the security would be 8% per annum; if the yen/dollar exchange rate were held fixed, the volatility of the security would be 12% per annum. The risk-free interest rate is 7% per annum. What is the expected rate of return from the security? If the two variables are uncorrelated with each other, what is the volatility of the security?

28.16. Suppose that the price of a zero-coupon bond maturing at time T follows the process

$$
d P ( t , T ) = \mu _ { P } P ( t , T )   d t + \sigma _ { P } P ( t , T )   d z
$$

and the price of a derivative dependent on the bond follows the process

$$
d f = \mu _ { f } f   d t + \sigma _ { f } f   d z
$$

Assume only one source of uncertainty and that f provides no income.

(a) What is the forward price F of f for a contract maturing at time T?

(b) What is the process followed by F in a world that is forward risk neutral with respect to Pðt; TÞ?

(c) What is the process followed by F in the traditional risk-neutral world?

(d) What is the process followed by f in a world that is forward risk neutral with respect to a bond maturing at time $T ^ { * }$ , where $T ^ { * } / { = T ? }$ Assume that $\sigma _ { P } ^ { * }$ is the volatility of this bond.

28.17. Consider a variable that is not an interest rate:

(a) In what world is the futures price of the variable a martingale?

(b) In what world is the forward price of the variable a martingale?

(c) Defining variables as necessary, derive an expression for the difference between the drift of the futures price and the drift of the forward price in the traditional riskneutral world.

(d) Show that your result is consistent with the points made in Section 5.8 about the circumstances when the futures price is above the forward price.
