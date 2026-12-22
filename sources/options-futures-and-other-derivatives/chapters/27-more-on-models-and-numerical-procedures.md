<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 647-677 | Chapter 27. More on models and numerical procedures | engine: OXR API -->

<!-- page 647 -->

![](../images/5c7bb8b55b88d54be6659dd0.png)

![](../images/6fbe78160fd715441c260ce2.png)

# More on Models and Numerical Procedures

Up to now the models we have used to value options have been based on the geometric Brownian motion model of asset price behavior that underlies the Black–Scholes–Merton formulas and the numerical procedures we have used have been relatively straightforward. In this chapter we introduce a number of new models and explain how the numerical procedures can be adapted to cope with particular situations.

Chapter 20 explained how traders overcome the weaknesses in the geometric Brownian motion model by using volatility surfaces. A volatility surface determines an appropriate volatility to substitute into Black–Scholes–Merton when pricing plain vanilla options. Unfortunately it says little about the volatility that should be used for exotic options when the pricing formulas of Chapter 26 are used. Suppose the volatility surface shows that the correct volatility to use when pricing a one-year plain vanilla option with a strike price of $40 is 27%. This is liable to be totally inappropriate for pricing a barrier option (or some other exotic option) that has a strike price of $40 and a life of one year.

The first part of this chapter discusses a number of alternatives to geometric Brownian motion that are designed to deal with the problem of pricing exotic options consistently with plain vanilla options. These alternative asset price processes fit the market prices of plain vanilla options better than geometric Brownian motion. As a result, we can have more confidence in using them to value exotic options.

The second part of the chapter extends the discussion of numerical procedures. It explains how convertible bonds and some types of path-dependent derivatives can be valued using trees. It discusses the special problems associated with valuing barrier options numerically and how these problems can be handled. Finally, it outlines alternative ways of constructing trees for two correlated variables and shows how Monte Carlo simulation can be used to value derivatives when there are early exercise opportunities.

As in earlier chapters, results are presented for derivatives dependent on an asset providing a yield at rate $q$. For an option on a stock index, $q$ should be set equal to the dividend yield on the index; for an option on a currency, it should be set equal to the foreign risk-free rate; for an option on a futures contract, it should be set equal to the domestic risk-free rate.

<!-- page 648 -->

# 27.1 ALTERNATIVES TO BLACK–SCHOLES–MERTON

The Black–Scholes–Merton model assumes that an asset’s price changes continuously in a way that produces a lognormal distribution for the price at any future time. There are many alternative processes that can be assumed. One possibility is to retain the property that the asset price changes continuously, but assume a process other than geometric Brownian motion. Another alternative is to overlay continuous asset price changes with jumps. Yet another alternative is to assume a process where all the asset price changes that take place are jumps. We will consider examples of all three types of processes in this section. In particular, we will consider the constant elasticity of variance model, Merton’s mixed jump–diffusion model, and the variance-gamma model. All three models are implemented in DerivaGem version 3.00. The types of processes we consider in this section are known collectively as Levy processes.$^{1}$

# The Constant Elasticity of Variance Model

One alternative to Black–Scholes–Merton is the constant elasticity of variance (CEV) model. This is a diffusion model where the risk-neutral process for a stock price $S$ is

$$
dS=(r-q)Sdt+\sigma S^{\alpha}dz
$$

where $r$ is the risk-free rate, $q$ is the dividend yield, $dz$ is a Wiener process, $\sigma$ is a volatility parameter, and $\alpha$ is a positive constant.$^{2}$

When $\alpha=1$, the CEV model is the geometric Brownian motion model we have been using up to now. When $\alpha<1$, the volatility increases as the stock price decreases. This creates a probability distribution similar to that observed for equities with a heavy left tail and less heavy right tail (see Figure 20.4).$^{3}$ When $\alpha>1$, the volatility increases as the stock price increases. This creates a probability distribution with a heavy right tail and a less heavy left tail. This corresponds to a volatility smile where the implied volatility is an increasing function of the strike price. This type of volatility smile is sometimes observed for options on futures.

The valuation formulas for European call and put options under the CEV model are

$$
c=S_{0}e^{-qT}[1-\chi^{2}(a,b+2,c)]-Ke^{-rT}\chi^{2}(c,b,a)
$$

$$
p=Ke^{-rT}[1-\chi^{2}(c,b,a)]-S_{0}e^{-qT}\chi^{2}(a,b+2,c)
$$

when $0<\alpha<1$, and

$$
c=S_{0}e^{-qT}[1-\chi^{2}(c,-b,a)]-Ke^{-rT}\chi^{2}(a,2-b,c)
$$

$$
p=Ke^{-rT}[1-\chi^{2}(a,2-b,c)]-S_{0}e^{-qT}\chi^{2}(c,-b,a)
$$

[^13]: $^{1}$ Roughly speaking, a Levy process is a continuous-time stochastic process with stationary independent increments.

[^14]: $^{2}$ See J. C. Cox and S. A. Ross, “The Valuation of Options for Alternative Stochastic Processes,” Journal of Financial Economics, 3 (March 1976): 145–66.

[^16]: $^{3}$ The reason is as follows. As the stock price decreases, the volatility increases making even lower stock price more likely; when the stock price increases, the volatility decreases making higher stock prices less likely.

<!-- page 649 -->

when $\alpha>1$, with

$$
a=\frac{[Ke^{-(r-q)T}]^{2(1-\alpha)}}{(1-\alpha)^{2}v},\quad b=\frac{1}{1-\alpha},\quad c=\frac{S^{2(1-\alpha)}}{(1-\alpha)^{2}v}
$$

where

$$
v=\frac{\sigma^{2}}{2(r-q)(\alpha-1)}[e^{2(r-q)(\alpha-1)T}-1]
$$

and $\chi^{2}(z,k,v)$ is the cumulative probability that a variable with a noncentral $\chi^{2}$ distribution with noncentrality parameter $v$ and $k$ degrees of freedom is less than $z$. A procedure for computing $\chi^{2}(z,k,v)$ is provided in Technical Note 12 on the author's website: www.rotman.utoronto.ca/~hull/TechnicalNotes.

The CEV model is useful for valuing exotic equity options. The parameters of the model can be chosen to fit the prices of plain vanilla options as closely as possible by minimizing the sum of the squared differences between model prices and market prices.

# Merton's Mixed Jump-Diffusion Model

Merton has suggested a model where jumps are combined with continuous changes.$^{4}$ Define:

$\lambda$: Average number of jumps per year

$k$: Average jump size, measured as a percentage of the asset price

The percentage jump size is assumed to be drawn from a probability distribution in the model.

The probability of a jump in time $\Delta t$ is $\lambda\Delta t$. The average growth rate in the asset price from the jumps is therefore $\lambda k$. The risk-neutral process for the asset price is

$$
\frac{dS}{S}=(r-q-\lambda k)dt+\sigma dz+dp
$$

where $dz$ is a Wiener process, $dp$ is the Poisson process generating the jumps, and $\sigma$ is the volatility of the geometric Brownian motion. The processes $dz$ and $dp$ are assumed to be independent.

An important particular case of Merton’s model is where the logarithm of one plus the size of the percentage jump is normal. Assume that the standard deviation of the normal distribution is $s$. Merton shows that a European option price can then be written

$$
\sum_{n=0}^{\infty}\frac{e^{-\lambda'T}(\lambda'T)^{n}}{n!}f_{n}
$$

where $\lambda^{\prime}=\lambda(1+k)$. The variable $f_{n}$ is the Black–Scholes–Merton option price when the dividend yield is $q$, the variance rate is

$$
\sigma^{2}+\frac{ns^{2}}{T}
$$

[^19]: $^{4}$ See R.C. Merton, “Option Pricing When Underlying Stock Returns Are Discontinuous,” Journal of Financial Economics, 3 (March 1976): 125–44.

<!-- page 650 -->

and the risk-free rate is

$$
r-\lambda k+\frac{n\gamma}{T}
$$

where $\gamma=\ln(1+k)$.

This model gives rise to heavier left and heavier right tails than Black–Scholes–Merton. It can be used for pricing currency options. As in the case of the CEV model, the model parameters are chosen by minimizing the sum of the squared differences between model prices and market prices.

Models such as Merton’s that involve jumps can be implemented with Monte Carlo simulation. When jumps are generated by a Poisson process, the probability of exactly $m$ jumps in time $t$ is

$$
\frac{e^{-\lambda t}(\lambda t)^{m}}{m!}
$$

where $\lambda$ is the average number of jumps per year. Equivalently, $\lambda t$ is the average number of jumps in time $t$.

Suppose that on average 0.5 jumps happen per year. The probability of $m$ jumps in $2$ years is

$$
\frac{e^{-0.5\times2}(0.5\times2)^{m}}{m!}
$$

Table 27.1 gives the probability and cumulative probability of 0, 1, 2, 3, 4, 5, 6, 7, and 8 jumps in 2 years. (The numbers in a table such as this can be calculated using the POISSON function in Excel.)

To simulate a process following jumps over 2 years, it is necessary to determine on each simulation trial:

1. The number of jumps

2. The size of each jump.

To determine the number of jumps, on each simulation trial we sample a random number between 0 and 1 and use Table 27.1 as a look-up table. If the random number is between 0 and 0.3679, no jumps occur; if the random number is between 0.3679 and 0.7358, one jump occurs; if the random number is between 0.7358 and 0.9197, two jumps

*Table 27.1 Probabilities for number of jumps in 2 years.*

<table><tr><td>Number of jumps, m</td><td>Probability of exactly m jumps</td><td>Probability of m jumps or less</td></tr><tr><td>0</td><td>0.3679</td><td>0.3679</td></tr><tr><td>1</td><td>0.3679</td><td>0.7358</td></tr><tr><td>2</td><td>0.1839</td><td>0.9197</td></tr><tr><td>3</td><td>0.0613</td><td>0.9810</td></tr><tr><td>4</td><td>0.0153</td><td>0.9963</td></tr><tr><td>5</td><td>0.0031</td><td>0.9994</td></tr><tr><td>6</td><td>0.0005</td><td>0.9999</td></tr><tr><td>7</td><td>0.0001</td><td>1.0000</td></tr><tr><td>8</td><td>0.0000</td><td>1.0000</td></tr></table>

<!-- page 651 -->

occur; and so on. To determine the size of each jump, it is necessary on each simulation trial to sample from the probability distribution for the jump size once for each jump that occurs. Once the number of jumps and the jump sizes have been determined, the final value of the variable being simulated is known for the simulation trial.

In Merton’s mixed jump–diffusion model, jumps are superimposed upon the usual lognormal diffusion process that is assumed for stock prices. The process then has two components (the usual diffusion component and the jump component) and each must be sampled separately. The diffusion component is sampled as described in Sections 21.6 and 21.7 while the jump component is sampled as just described. When derivatives are valued, it is important to ensure that the overall expected return from the asset (from both components) is the risk-free rate. This means that the drift for the diffusion component in Merton’s model is $r-q-\lambda k$.

# The Variance-Gamma Model

An example of a pure jump model that is proving quite popular is the variance-gamma model.$^{5}$ Define a variable $g$ as the change over time $T$ in a variable that follows a gamma process with mean rate of 1 and variance rate of $v$. A gamma process is a pure jump process where small jumps occur very frequently and large jumps occur only occasionally. The probability density for $g$ is

$$
\frac{g^{T/v-1}e^{-g/v}}{v^{T/v}\Gamma(T/v)}
$$

where $\Gamma(\cdot)$ denotes the gamma function. This probability density can be computed in Excel using the GAMMADIST$(\cdot,\cdot,\cdot,\cdot)$ function. The first argument of the function is $g$, the second is $T/v$, the third is $v$, and the fourth is TRUE or FALSE, where TRUE returns the cumulative probability distribution function and FALSE returns the probability density function we have just given.

As usual, we define $S_{T}$ as the asset price at time $T$, $S_{0}$ as the asset price today, $r$ as the risk-free interest rate, and $q$ as the dividend yield. In a risk-neutral world $\ln S_{T}$, under the variance-gamma model, has a probability distribution that, conditional on $g$, is normal. The conditional mean is

$$
\ln S_{0}+(r-q)T+\omega+\theta g
$$

and the conditional standard deviation is

where

$$
\sigma\sqrt{g}
$$

$$
\omega=(T/v)\ln(1-\theta v-\sigma^{2}v/2)
$$

The variance-gamma model has three parameters: $v$, $\sigma$, and $\theta$. $^{6}$ The parameter $v$ is the variance rate of the gamma process, $\sigma$ is the volatility, and $\theta$ is a parameter defining skewness. When $\theta=0$, $\ln S_{T}$ is symmetric; when $\theta<0$, it is negatively skewed (as for equities); and when $\theta>0$, it is positively skewed.

[^15]: $^{5}$ See D. B. Madan, P. P. Carr, and E. C. Chang, “The Variance-Gamma Process and Option Pricing,” European Finance Review, 2 (1998): 79–105.
$^{6}$ Note that all these parameters are liable to change when we move from the real world to the risk-neutral world. This is in contrast to pure diffusion models where the volatility remains the same.

<!-- page 652 -->

Suppose that we are interested in using Excel to obtain 10,000 random samples of the change in an asset price between time $0$ and time $T$ using the variance-gamma model. As a preliminary, we could set cells E1, E2, E3, E4, E5, E6, and E7 equal to $T$, $v$, $\theta$, $\sigma$, $r$, $q$, and $S_{0}$, respectively. We could also set E8 equal to $\omega$ by defining it as

$$
$= $E$1 * LN(1 - $E$3 * $E$2 - $E$4 * $E$4 * $E$2/2)/$E$2
$$

We could then proceed as follows:

1. Sample values for $g$ using the GAMMAINV function. Set the contents of cells A1, A2, . . . , A10000 as
$= GAMMAINV(RAND(), $E1/$E2, $E2)

$$
=GAMMAINV(RAND(), \$E$1/\$E$2, \$E$2)
$$

2. For each value of $g$ we sample a value $z$ for a variable that is normally distributed with mean $\theta g$ and standard deviation $\sigma\sqrt{g}$. This can be done by defining cell B1 as
$= A1 * E$3 + SQRT(A1) * E$4 * NORMSINV(RAND())

$$
$=A1*$E$3+SQRT(A1)*$E$4*NORMSINV(RAND())
$$

and cells B2, B3, . . ., B10000 similarly.

3. The stock price $S_{T}$ is given by

$$
S_{T}=S_{0}\exp[(r-q)T+\omega+z]
$$

By defining C1 as

$$
=\$E\$7*\text{EXP}((\$E\$5-\$E\$6)*\$E\$1+B1+\$E\$8)
$$

and C2, C3, . . . , C10000 similarly, random samples from the distribution of $S_{T}$ are created in these cells.

*Figure 27.1 Distributions obtained with variance-gamma process and geometric Brownian motion.*

![](../images/7587fe7de19daf107da4a829.png)

<!-- page 653 -->

Figure 27.1 shows the probability distribution that is obtained using the variance-gamma model for $S_{T}$ when $S_{0}=100$, $T=0.5$, $v=0.5$, $\theta=0.1$, $\sigma=0.2$, and $r=q=0$. For comparison it also shows the distribution given by geometric Brownian motion when the volatility, $\sigma$ is 0.2 (or 20%). Although not clear in Figure 27.1, the variance-gamma distribution has heavier tails than the lognormal distribution given by geometric Brownian motion.

One way of characterizing the variance-gamma distribution is that $g$ defines the rate at which information arrives during time $T$. If $g$ is large, a great deal of information arrives and the sample we take from a normal distribution in step 2 above has a relatively large mean and variance. If $g$ is small, relatively little information arrives and the sample we take has a relatively small mean and variance. The parameter $T$ is the usual time measure, and $g$ is sometimes referred to as measuring economic time or time adjusted for the flow of information.

Semi-analytic European option valuation formulas are provided by Madan et al. (1998). The variance-gamma model tends to produce a U-shaped volatility smile. The smile is not necessarily symmetrical. It is very pronounced for short maturities and "dies away" for long maturities. The model can be fitted to either equity or foreign currency plain vanilla option prices.

# 27.2 STOCHASTIC VOLATILITY MODELS

The Black–Scholes–Merton model assumes that volatility is constant. In practice, as discussed in Chapter 23, volatility varies through time. The variance-gamma model reflects this with its $g$ variable. Low values of $g$ correspond to a low arrival rate for information and a low volatility; high values of $g$ correspond to a high arrival rate for information and a high volatility.

An alternative to the variance-gamma model is a model where the process followed by the volatility variable is specified explicitly. Suppose first that the volatility parameter in the geometric Brownian motion is a known function of time. The risk-neutral process followed by the asset price is then

$$
dS=(r-q)Sdt+\sigma(t)Sdz\tag{27.1}
$$

The Black–Scholes–Merton formulas are then correct provided that the variance rate is set equal to the average variance rate during the life of the option (see Problem 27.6). The variance rate is the square of the volatility. Suppose that during a 1-year period the volatility of a stock will be 20% during the first 6 months and 30% during the second 6 months. The average variance rate is

$$
0.5\times0.20^{2}+0.5\times0.30^{2}=0.065
$$

It is correct to use Black–Scholes–Merton with a variance rate of 0.065. This corresponds to a volatility of $\sqrt{0.065}=0.255$, or 25.5%.

Equation (27.1) assumes that the instantaneous volatility of an asset is perfectly predictable. In practice, volatility varies stochastically. This has led to the development of more complex models with two stochastic variables: the stock price and its volatility.

<!-- page 654 -->

One model that has been used by researchers is

$$
\frac{dS}{S}=(r-q)dt+\sqrt{V}dz_{S}\tag{27.2}
$$

$$
dV=a(V_{L}-V)dt+\xi V^{\alpha}dz_{V}\tag{27.3}
$$

where $a$, $V_{L}$, $\xi$, and $\alpha$ are constants, and $dz_{S}$ and $dz_{V}$ are Wiener processes. The variable $V$ in this model is the asset's variance rate. The variance rate has a drift that pulls it back to a level $V_{L}$ at rate $a$.

Hull and White show that, when volatility is stochastic but uncorrelated with the asset price, the price of a European option is the Black–Scholes–Merton price integrated over the probability distribution of the average variance rate during the life of the option.$^{7}$ Thus, a European call price is

$$
\int_{0}^{\infty}c(\bar{V})g(\bar{V})d\bar{V}
$$

where $\tilde{V}$ is the average value of the variance rate, $c$ is the Black–Scholes–Merton price expressed as a function of $\bar{V}$, and $g$ is the probability density function of $\bar{V}$ in a risk-neutral world. This result can be used to show that Black–Scholes–Merton overprices options that are at the money or close to the money, and underprices options that are deep-in- or deep-out-of-the-money. The model is consistent with the pattern of implied volatilities observed for currency options (see Section 20.2).

The case where the asset price and volatility are correlated is more complicated. Option prices can be obtained using Monte Carlo simulation. In the particular case where $\alpha=0.5$, Hull and White provide a series expansion and Heston provides an analytic result.$^{8}$ The pattern of implied volatilities obtained when the volatility is negatively correlated with the asset price is similar to that observed for equities (see Section 20.3).$^{9}$

Chapter 23 discusses exponentially weighted moving average (EWMA) and GARCH(1,1) models. These are alternative approaches to characterizing a stochastic volatility model. Duan shows that it is possible to use GARCH(1,1) as the basis for an internally consistent option pricing model.$^{10}$ (See Problem 23.14 for the equivalence of GARCH(1,1) and stochastic volatility models.)

Stochastic volatility models can be fitted to the prices of plain vanilla options and then used to price exotic options.$^{11}$ For options that last less than a year, the impact of a stochastic volatility on pricing is fairly small in absolute terms (although in percentage

[^17]: 7 See J. C. Hull and A. White, “The Pricing of Options on Assets with Stochastic Volatilities,” Journal of Finance, 42 (June 1987): 281–300. This result is independent of the process followed by the variance rate.
8 See J. C. Hull and A. White, “An Analysis of the Bias in Option Pricing Caused by a Stochastic Volatility,” Advances in Futures and Options Research, 3 (1988): 27–61; S. L. Heston, “A Closed Form Solution for Options with Stochastic Volatility with Applications to Bonds and Currency Options,” Review of Financial Studies, 6, 2 (1993): 327–43.
9 The reason is given in footnote 3.
10 See J.-C. Duan, “The GARCH Option Pricing Model,” Mathematical Finance, vol. 5 (1995), 13–32; and J.-C. Duan, “Cracking the Smile” RISK, vol. 9 (December 1996), 55-59.
11 For an example of this, see J. C. Hull and W. Suo, “A Methodology for the Assessment of Model Risk and its Application to the Implied Volatility Function Model,” Journal of Financial and Quantitative Analysis, 37, 2 (June 2002): 297–318.

<!-- page 655 -->

terms it can be quite large for deep-out-of-the-money options). It becomes progressively larger as the life of the option increases. The impact of a stochastic volatility on the performance of delta hedging is generally quite large. Traders recognize this and, as described in Chapter 19, monitor their exposure to volatility changes by calculating vega.

# 27.3 THE IVF MODEL

The parameters of the models we have discussed so far can be chosen so that they provide an approximate fit to the prices of plain vanilla options on any given day. Financial institutions sometimes want to go one stage further and use a model that provides an exact fit to the prices of these options.$^{12}$ In 1994 Derman and Kani, Dupire, and Rubinstein developed a model that is designed to do this. It has become known as the implied volatility function (IVF) model or the implied tree model.$^{13}$ It provides an exact fit to the European option prices observed on any given day, regardless of the shape of the volatility surface.

The risk-neutral process for the asset price in the model has the form

$$
dS=[r(t)-q(t)]Sdt+\sigma(S,t)Sdz
$$

where $r(t)$ is the instantaneous forward interest rate for a contract maturing at time $t$ and $q(t)$ is the dividend yield as a function of time. The volatility $\sigma(S,t)$ is a function of both $S$ and $t$ and is chosen so that the model prices all European options consistently with the market. It is shown both by Dupire and by Andersen and Brotherton-Ratcliffe that $\sigma(S,t)$ can be calculated analytically:$^{14}$

$$
[\sigma(K,T)]^{2}=2\frac{\partial c_{\text{mkt}}/\partial T+q(T)c_{\text{mkt}}+K[r(T)-q(T)]\partial c_{\text{mkt}}/\partial K}{K^{2}(\partial^{2}c_{\text{mkt}}/\partial K^{2})}\tag{27.4}
$$

where $c_{mkt}(K,T)$ is the market price of a European call option with strike price $K$ and maturity $T$. If a sufficiently large number of European call prices are available in the market, this equation can be used to estimate the $\sigma(S,t)$ function.$^{15}$

Andersen and Brotherton-Ratcliffe implement the model by using equation (27.4) together with the implicit finite difference method. An alternative approach, the implied tree methodology suggested by Derman and Kani and Rubinstein, involves constructing a tree for the asset price that is consistent with option prices in the market.

When it is used in practice the IVF model is recalibrated daily to the prices of plain vanilla options. It is a tool to price exotic options consistently with plain vanilla options. As discussed in Chapter 20 plain vanilla options define the risk-neutral

[^11]: $^{12}$ There is a practical reason for this. If the bank does not use a model with this property, there is a danger that traders working for the bank will spend their time arbitraging the bank's internal models.

[^12]: $^{13}$ See B. Dupire, “Pricing with a Smile,” Risk, February (1994): 18–20; E. Derman and I. Kani, “Riding on a Smile,” Risk, February (1994): 32–39; M. Rubinstein, “Implied Binomial Trees” Journal of Finance, 49, 3 (July 1994), 771–818.

[^13]: $^{14}$ See B. Dupire, “Pricing with a Smile,” Risk, February (1994), 18–20; L. B. G. Andersen and R. Brotherton-Ratcliffe “The Equity Option Volatility Smile: An Implicit Finite Difference Approach,” Journal of Computation Finance 1, No. 2 (Winter 1997/98): 5–37. Dupire considers the case where r and q are zero; Andersen and Brotherton-Ratcliffe consider the more general situation.

[^14]: $^{15}$ Some smoothing of the observed volatility surface is typically necessary.

<!-- page 656 -->

probability distribution of the asset price at all future times. It follows that the IVF model gets the risk-neutral probability distribution of the asset price at all future times correct. This means that options providing payoffs at just one time (e.g., all-or-nothing and asset-or-nothing options) are priced correctly by the IVF model. However, the model does not necessarily get the joint distribution of the asset price at two or more times correct. This means that exotic options such as compound options and barrier options may be priced incorrectly.$^{16}$

# 27.4 CONVERTIBLE BONDS

We now move on to discuss how the numerical procedures presented in Chapter 21 can be modified to handle particular valuation problems. We start by considering convertible bonds.

Convertible bonds are bonds issued by a company where the holder has the option to exchange the bonds for the company’s stock at certain times in the future. The conversion ratio is the number of shares of stock obtained for one bond (this can be a function of time). The bonds are almost always callable (i.e., the issuer has the right to buy them back at certain times at a predetermined prices). The holder always has the right to convert the bond once it has been called. The call feature is therefore usually a way of forcing conversion earlier than the holder would otherwise choose. Sometimes the holder’s call option is conditional on the price of the company’s stock being above a certain level.

Credit risk plays an important role in the valuation of convertibles. If credit risk is ignored, poor prices are obtained because the coupons and principal payments on the bond are overvalued. Ingersoll provides a way of valuing convertibles using a model similar to Merton's (1974) model discussed in Section 24.6.$^{17}$ He assumes geometric Brownian motion for the issuer's total assets and models the company's equity, its convertible debt, and its other debt as claims contingent on the value of the assets. Credit risk is taken into account because the debt holders get repaid in full only if the value of the assets exceeds the amount owing to them.

A simpler model that is widely used in practice involves modeling the issuer's stock price. It is assumed that the stock follows geometric Brownian motion except that there is a probability $\lambda\Delta t$ that there will be a default in each short period of time $\Delta t$. In the event of a default the stock price falls to zero and there is a recovery on the bond. The variable $\lambda$ is the risk-neutral hazard rate defined in Section 24.2.

The stock price process can be represented by varying the usual binomial tree so that at each node there is:

1. A probability $p_{u}$ of a percentage up movement of size $u$ over the next time period of length $\Delta t$

[^8]: $^{16}$ Hull and Suo test the IVF model by assuming that all derivative prices are determined by a stochastic volatility model. They found that the model works reasonably well for compound options, but sometimes gives serious errors for barrier options. See J. C. Hull and W. Suo, “A Methodology for the Assessment of Model Risk and its Application to the Implied Volatility Function Model,” Journal of Financial and Quantitative Analysis, 37, 2 (June 2002): 297–318

[^9]: $^{17}$ See J. E. Ingersoll, “A Contingent Claims Valuation of Convertible Securities,” Journal of Financial Economics, 4, (May 1977), 289–322.

<!-- page 657 -->

2. A probability $p_{d}$ of a percentage down movement of size $d$ over the next time period of length $\Delta t$

3. A probability $\lambda\Delta t$, or more accurately $1-e^{-\lambda\Delta t}$, that there will be a default with the stock price moving to zero over the next time period of length $\Delta t$

Parameter values, chosen to match the first two moments of the stock price distribution, are:

$$
p_{u}=\frac{a-de^{-\lambda\Delta t}}{u-d},\quad p_{d}=\frac{ue^{-\lambda\Delta t}-a}{u-d},\quad u=e^{\sqrt{(\sigma^2-\lambda)\Delta t}},\quad d=\frac{1}{u}
$$

where $a=e^{(r-q)\Delta t}$, $r$ is the risk-free rate, and $q$ is the dividend yield on the stock.
The life of the tree is set equal to the life of the convertible bond. The value of the convertible at the final nodes of the tree is calculated based on any conversion options that the holder has at that time. We then roll back through the tree. At nodes where the terms of the instrument allow conversion we test whether conversion is optimal. We also test whether the position of the issuer can be improved by calling the bonds. If so, we assume that the bonds are called and retest whether conversion is optimal. This is equivalent to setting the value at a node equal to

$$
\max[\min(Q_{1},Q_{2}),Q_{3}]
$$

where $Q_{1}$ is the value given by the rollback (assuming that the bond is neither converted nor called at the node), $Q_{2}$ is the call price, and $Q_{3}$ is the value if conversion takes place.

# Example 27.1

Consider a 9-month zero-coupon bond issued by company XYZ with a face value of $100. Suppose that it can be exchanged for two shares of company XYZ’s stock at any time during the 9 months. Assume also that it is callable for $113 at any time. The initial stock price is $50, its volatility is 30% per annum, and there are no dividends. The hazard rate $\lambda$ is 1% per year, and all risk-free rates for all maturities are 5%. Suppose that in the event of a default the bond is worth $40 (i.e., the recovery rate, as it is usually defined, is 40%).

Figure 27.2 shows the stock price tree that can be used to value the convertible when there are three time steps ($\Delta t=0.25$). The upper number at each node is the stock price; the lower number is the price of the convertible bond. The tree parameters are:

$$
u=e^{\sqrt{(0.09-0.01)\times0.25}}=1.1519,\quad d=1/u=0.8681
$$

$$
a=e^{0.05\times0.25}=1.0126,\quad p_{u}=0.5167,\quad p_{d}=0.4808
$$

The probability of a default (i.e., of moving to the lowest nodes on the tree is $1-e^{-0.01\times0.25}=0.002497$). At the three default nodes the stock price is zero and the bond price is 40.

Consider first the final nodes. At nodes $G$ and $H$ the bond should be converted and is worth twice the stock price. At nodes $I$ and $J$ the bond should not be converted and is worth 100.

Moving back through the tree enables the value to be calculated at earlier nodes. Consider, for example, node E. The value, if the bond is converted, is $2\times50=\$100$. If it is not converted, then there is (a) a probability 0.5167 that it will move to node H, where the bond is worth 115.19, (b) a 0.4808 probability

<!-- page 658 -->

*Figure 27.2 Tree for valuing convertible. Upper number at each node is stock price; lower number is convertible bond price.*

![](../images/a231017217841e8f2a5358ae.png)

that it will move down to node $I$, where the bond is worth $100$, and (c) a $0.002497$ probability that it will default and be worth $40$. The value of the bond if it is not converted is therefore

$$
(0.5167\times115.19+0.4808\times100+0.002497\times40)\times e^{-0.05\times0.25}=106.36
$$

This is more than the value of 100 that it would have if converted. We deduce that it is not worth converting the bond at node E. Finally, we note that the bond issuer would not call the bond at node E because this would be offering 113 for a bond worth 106.36.

As another example consider node B. The value of the bond if it is converted is $2\times57.596=115.19$. If it is not converted a similar calculation to that just given for node E gives its value as 118.31. The convertible bond holder will therefore choose not to convert. However, at this stage the bond issuer will call the bond for 113 and the bond holder will then decide that converting is better than being called. The value of the bond at node B is therefore 115.19. A similar argument is used to arrive at the value at node D. With no conversion the value is 132.79. However, the bond is called, forcing conversion and reducing the value at the node to 132.69.

The value of the convertible is its value at the initial node A, or 106.93.

When interest is paid on the debt, it must be taken into account. At each node, when valuing the bond on the assumption that it is not converted, the present value of any interest payable on the bond in the next time step should be included. The risk-neutral hazard rate $\lambda$ can be estimated from either bond prices or credit default swap spreads. In a more general implementation, $\lambda$, $\sigma$, and $r$ are functions of time. This can be handled using a trinomial rather than a binomial tree (see Section 21.4).

<!-- page 659 -->

One disadvantage of the model we have presented is that the probability of default is independent of the stock price. This has led some researchers to suggest an implicit finite difference method implementation of the model where the hazard rate $\lambda$ is a function of the stock price as well as time.$^{18}$

# 27.5 PATH-DEPENDENT DERIVATIVES

A path-dependent derivative (or history-dependent derivative) is a derivative where the payoff depends on the path followed by the price of the underlying asset, not just its final value. Asian options and lookback options are examples of path-dependent derivatives. As explained in Chapter 26, the payoff from an Asian option depends on the average price of the underlying asset; the payoff from a lookback option depends on its maximum or minimum price. One approach to valuing path-dependent options when analytic results are not available is Monte Carlo simulation, as discussed in Chapter 21. A sample value of the derivative can be calculated by sampling a random path for the underlying asset in a risk-neutral world, calculating the payoff, and discounting the payoff at the risk-free interest rate. An estimate of the value of the derivative is found by obtaining many sample values of the derivative in this way and calculating their mean.

The main problem with Monte Carlo simulation is that the computation time necessary to achieve the required level of accuracy can be unacceptably high. Also, American-style path-dependent derivatives (i.e., path-dependent derivatives where one side has exercise opportunities or other decisions to make) cannot easily be handled. In this section, we show how the binomial tree methods presented in Chapter 21 can be extended to cope with some path-dependent derivatives.$^{19}$ The procedure can handle American-style path-dependent derivatives and is computationally more efficient than Monte Carlo simulation for European-style path-dependent derivatives.

For the procedure to work, two conditions must be satisfied:

1. The payoff from the derivative must depend on a single function, $F$, of the path followed by the underlying asset.

2. It must be possible to calculate the value of $F$ at time $\tau+\Delta t$ from the value of $F$ at time $\tau$ and the value of the underlying asset at time $\tau+\Delta t$.

# Illustration Using Lookback Options

As a first illustration of the procedure, consider an American floating lookback put option on a non-dividend-paying stock.$^{20}$ If exercised at time $\tau$, this pays off the amount by which the maximum stock price between time $0$ and time $\tau$ exceeds the current stock

[^9]: $^{18}$ See, e.g., L. Andersen and D. Buffum, “Calibration and Implementation of Convertible Bond Models,” Journal of Computational Finance, 7, 1 (Winter 2003/04), 1–34. These authors suggest assuming that the hazard rate is inversely proportional to $S^{\alpha}$, where $S$ is the stock price and $\alpha$ is a positive constant.

[^10]: 19 This approach was suggested in J. Hull and A. White, “Efficient Procedures for Valuing European and American Path-Dependent Options,” Journal of Derivatives, 1, 1 (Fall 1993): 21–31.

[^11]: $^{20}$ This example is used as a first illustration of the general procedure for handling path dependence. For a more efficient approach to valuing American-style lookback options, see Technical Note 13 at:

[^12]: www.rotman.utoronto.ca/~hull/TechnicalNotes.

<!-- page 660 -->

*Figure 27.3 Tree for valuing an American lookback option.*

![](../images/45686c732c2789be9552ea04.png)

price. Suppose that the initial stock price is $50, the stock price volatility is $40\%$ per annum, the risk-free interest rate is $10\%$ per annum, the total life of the option is three months, and that stock price movements are represented by a three-step binomial tree. With our usual notation this means that $S_{0}=50$, $\sigma=0.4$, $r=0.10$, $\Delta t=0.08333$, $u=1.1224$, $d=0.8909$, $a=1.0084$, and $p=0.5073$.

The tree is shown in Figure 27.3. In this case, the path function $F$ is the maximum stock price so far. The top number at each node is the stock price. The next level of numbers at each node shows the possible maximum stock prices achievable on paths leading to the node. The final level of numbers shows the values of the derivative corresponding to each of the possible maximum stock prices.

The values of the derivative at the final nodes of the tree are calculated as the maximum stock price minus the actual stock price. To illustrate the rollback procedure, suppose that we are at node A, where the stock price is $50. The maximum stock price achieved thus far is either 56.12 or 50. Consider first the situation where it is equal to 50. If there is an up movement, the maximum stock price becomes 56.12 and the value of the derivative is zero. If there is a down movement, the maximum stock price stays at 50 and the value of the derivative is 5.45. Assuming no early exercise, the value of the derivative at A when the maximum achieved so far is 50 is, therefore,

$$
(0\times0.5073+5.45\times0.4927)e^{-0.1\times0.08333}=2.66
$$

Clearly, it is not worth exercising at node A in these circumstances because the payoff

<!-- page 661 -->

from doing so is zero. A similar calculation for the situation where the maximum value at node $A$ is 56.12 gives the value of the derivative at node $A$, without early exercise, to be

$$
(0\times0.5073+11.57\times0.4927)e^{-0.1\times0.08333}=5.65
$$

In this case, early exercise gives a value of 6.12 and is the optimal strategy. Rolling back through the tree in the way we have indicated gives the value of the American lookback as $5.47.

# Generalization

The approach just described is computationally feasible when the number of alternative values of the path function, $F$, at each node does not grow too fast as the number of time steps is increased. The example we used, a lookback option, presents no problems because the number of alternative values for the maximum asset price at a node in a binomial tree with $n$ time steps is never greater than $n$.

Luckily, the approach can be extended to cope with situations where there are a very large number of different possible values of the path function at each node. The basic idea is as follows. Calculations are carried out at each node for a small number of representative values of $F$. When the value of the derivative is required for other values of the path function, it is calculated from the known values using interpolation.

The first stage is to work forward through the tree establishing the maximum and minimum values of the path function at each node. Assuming the value of the path function at time $\tau+\Delta t$ depends only on the value of the path function at time $\tau$ and the value of the underlying variable at time $\tau+\Delta t$, the maximum and minimum values of the path function for the nodes at time $\tau+\Delta t$ can be calculated in a straightforward way from those for the nodes at time $\tau$. The second stage is to choose representative values of the path function at each node. There are a number of approaches. A simple rule is to choose the representative values as the maximum value, the minimum value, and a number of other values that are equally spaced between the maximum and the minimum. As we roll back through the tree, we value the derivative for each of the representative values of the path function.

To illustrate the nature of the calculation, consider the problem of valuing the average price call option in Example 26.3 of Section 26.13 when the payoff depends on the arithmetic average stock price. The initial stock price is 50, the strike price is 50, the risk-free interest rate is 10%, the stock price volatility is 40%, and the time to maturity is 1 year. For 20 time steps, the binomial tree parameters are $\Delta t=0.05$, $u=1.0936$, $d=0.9144$, $p=0.5056$, and $1-p=0.4944$. The path function is the arithmetic average of the stock price.

Figure 27.4 shows the calculations that are carried out in one small part of the tree. Node X is the central node at time 0.2 year (at the end of the fourth time step). Nodes Y and Z are the two nodes at time 0.25 year that are reachable from node X. The stock price at node X is 50. Forward induction shows that the maximum average stock price that is achievable in reaching node X is 53.83. The minimum is 46.65. (The initial and final stock prices are included when calculating the average.) From node X, the tree branches to one of the two nodes Y and Z. At node Y, the stock price is 54.68 and the bounds for the average are 47.99 and 57.39. At node Z, the stock price is 45.72 and the bounds for the average stock price are 43.88 and 52.48.

<!-- page 662 -->

*Figure 27.4 Part of tree for valuing option on the arithmetic average.*

![](../images/f033fa69a679eb53d5c2d526.png)

Suppose that the representative values of the average are chosen to be four equally spaced values at each node. This means that, at node X, averages of 46.65, 49.04, 51.44, and 53.83 are considered. At node Y, the averages 47.99, 51.12, 54.26, and 57.39 are considered. At node Z, the averages 43.88, 46.75, 49.61, and 52.48 are considered. Assume that backward induction has already been used to calculate the value of the option for each of the alternative values of the average at nodes Y and Z. Values are shown in Figure 27.4 (e.g., at node Y when the average is 51.12, the value of the option is 8.101).

Consider the calculations at node $X$ for the case where the average is 51.44. If the stock price moves up to node $Y$, the new average will be

$$
\frac{5\times51.44+54.68}{6}=51.98
$$

The value of the derivative at node $Y$ for this average can be found by interpolating between the values when the average is 51.12 and when it is 54.26. It is

$$
\frac{(51.98-51.12)\times8.635+(54.26-51.98)\times8.101}{54.26-51.12}=8.247
$$

Similarly, if the stock price moves down to node $Z$, the new average will be

$$
\frac{5\times51.44+45.72}{6}=50.49
$$

and by interpolation the value of the derivative is 4.182.

The value of the derivative at node $X$ when the average is 51.44 is, therefore,

$$
(0.5056\times8.247+0.4944\times4.182)e^{-0.1\times0.05}=6.206
$$

The other values at node $X$ are calculated similarly. Once the values at all nodes at time 0.2 year have been calculated, the nodes at time 0.15 year can be considered.

<!-- page 663 -->

The value given by the full tree for the option at time zero is 7.17. As the number of time steps and the number of averages considered at each node is increased, the value of the option converges to the correct answer. With 60 time steps and 100 averages at each node, the value of the option is 5.58. The analytic approximation for the value of the option, as calculated in Example 26.3, with continuous averaging is 5.62.

A key advantage of the method described here is that it can handle American options. The calculations are as we have described them except that we test for early exercise at each node for each of the alternative values of the path function at the node. (In practice, the early exercise decision is liable to depend on both the value of the path function and the value of the underlying asset.) Consider the American version of the average price call considered here. The value calculated using the 20-step tree and four averages at each node is 7.77; with 60 time steps and 100 averages, the value is 6.17.

The approach just described can be used in a wide range of different situations. The two conditions that must be satisfied were listed at the beginning of this section. Efficiency is improved somewhat if quadratic rather than linear interpolation is used at each node.

# 27.6 BARRIER OPTIONS

Chapter 26 presented analytic results for standard barrier options. This section considers numerical procedures that can be used for barrier options when there are no analytic results.

In principle, many barrier options can be valued using the binomial and trinomial trees discussed in Chapter 21. Consider an up-and-out option. A simple approach is to value this in the same way as a regular option except that, when a node above the barrier is encountered, the value of the option is set equal to zero.

Trinomial trees work better than binomial trees, but even for them convergence is very slow when the simple approach is used. A large number of time steps are required to obtain a reasonably accurate result. The reason for this is that the barrier being assumed by the tree is different from the true barrier.$^{21}$ Define the inner barrier as the barrier formed by nodes just on the inside of the true barrier (i.e., closer to the center of the tree) and the outer barrier as the barrier formed by nodes just outside the true barrier (i.e., farther away from the center of the tree). Figure 27.5 shows the inner and outer barrier for a trinomial tree on the assumption that the true barrier is horizontal. The usual tree calculations implicitly assume that the outer barrier is the true barrier because the barrier conditions are first used at nodes on this barrier. When the time step is $\Delta t$, the vertical spacing between the nodes is of order $\sqrt{\Delta t}$. This means that errors created by the difference between the true barrier and the outer barrier also tend to be of order $\sqrt{\Delta t}$.

One approach to overcoming this problem is to:

1. Calculate the price of the derivative on the assumption that the inner barrier is the true barrier.

[^9]: $^{21}$ For a discussion of this, see P. P. Boyle and S. H. Lau, “Bumping Up Against the Barrier with the Binomial Method,” Journal of Derivatives, 1, 4 (Summer 1994): 6–14.

<!-- page 664 -->

*Figure 27.5 Barriers assumed by trinomial trees.*

![](../images/c4c62f547bdf42c2d7ac1654.png)

2. Calculate the value of the derivative on the assumption that the outer barrier is the true barrier.

3. Interpolate between the two prices.

Another approach is to ensure that nodes lie on the barrier. Suppose that the initial stock price is $S_{0}$ and that the barrier is at $H$. In a trinomial tree, there are three possible movements in the asset's price at each node: up by a proportional amount $u$; stay the same; and down by a proportional amount $d$, where $d=1/u$. We can always choose $u$ so that nodes lie on the barrier. The condition that must be satisfied by $u$ is

$$
H=S_{0}u^{N}
$$

or

$$
\ln H=\ln S_{0}+N\ln u
$$

for some positive or negative $N$.

When discussing trinomial trees in Section 21.4, the value suggested for $u$ was $e^{\sigma\sqrt{3\Delta t}}$, so that $\ln u=\sigma\sqrt{3\Delta t}$. In the situation considered here, a good rule is to choose $\ln u$ as close as possible to this value, consistent with the condition given above. This means that

$$
\ln u=\frac{\ln H-\ln S_{0}}{N}
$$

<!-- page 665 -->

*Figure 27.6 Tree with nodes lying on barrier.*

![](../images/527a09d428ee960675906ce4.png)

where

$$
N=\text{int}\left[\frac{\ln H-\ln S_{0}}{\sigma\sqrt{3\Delta t}}+0.5\right]
$$

and $\text{int}(x)$ is the integral part of $x$.

This leads to a tree of the form shown in Figure 27.6. The probabilities $p_{u}$, $p_{m}$, and $p_{d}$ on the upper, middle, and lower branches of the tree are chosen to match the first two moments of the return, so that

$$
p_{d}=-\frac{(r-q-\sigma^{2}/2)\Delta t}{2\ln u}+\frac{\sigma^{2}\Delta t}{2(\ln u)^{2}},p_{m}=1-\frac{\sigma^{2}\Delta t}{(\ln u)^{2}},p_{u}=\frac{(r-q-\sigma^{2}/2)\Delta t}{2\ln u}+\frac{\sigma^{2}\Delta t}{2(\ln u)^{2}}
$$

# The Adaptive Mesh Model

The methods presented so far work reasonably well when the initial asset price is not close to the barrier. When the initial asset price is close to a barrier, the adaptive mesh model, which was introduced in Section 21.4, can be used.$^{22}$ The idea behind the model is that computational efficiency can be improved by grafting a fine tree onto a coarse tree to achieve a more detailed modeling of the asset price in the regions of the tree where it is needed most.

[^9]: 22 See S. Figlewski and B. Gao, “The Adaptive Mesh Model: A New Approach to Efficient Option Pricing,” Journal of Financial Economics, 53 (1999): 313–51.

<!-- page 666 -->

*Figure 27.7 The adaptive mesh model used to value barrier options.*

![](../images/c9d43e99b296c02491ac0b20.png)

To value a barrier option, it is useful to have a fine tree close to barriers. Figure 27.7 illustrates the design of the tree. The geometry of the tree is arranged so that nodes lie on the barriers. The probabilities on branches are chosen, as usual, to match the first two moments of the process followed by the underlying asset. The heavy lines in Figure 27.7 are the branches of the coarse tree. The light solid line are the fine tree. We first roll back through the coarse tree in the usual way. We then calculate the value at additional nodes using the branches indicated by the dotted lines. Finally we roll back through the fine tree.

# 27.7 OPTIONS ON TWO CORRELATED ASSETS

Another tricky numerical problem is that of valuing American options dependent on two assets whose prices are correlated. A number of alternative approaches have been suggested. This section will explain three of these.

# Transforming Variables

It is relatively easy to construct a tree in three dimensions to represent the movements of two uncorrelated variables. The procedure is as follows. First, construct a two-dimensional tree for each variable, and then combine these trees into a single three-

<!-- page 667 -->

dimensional tree. The probabilities on the branches of the three-dimensional tree are the product of the corresponding probabilities on the two-dimensional trees. Suppose, for example, that the variables are stock prices, $S_{1}$ and $S_{2}$. Each can be represented in two dimensions by a Cox, Ross, and Rubinstein binomial tree. Assume that $S_{1}$ has a probability $p_{1}$ of moving up by a proportional amount $u_{1}$ and a probability $1-p_{1}$ of moving down by a proportional amount $d_{1}$. Suppose further that $S_{2}$ has a probability $p_{2}$ of moving up by a proportional amount $u_{2}$ and a probability $1-p_{2}$ of moving down by a proportional amount $d_{2}$. In the three-dimensional tree there are four branches emanating from each node. The probabilities are:

$p_{1}p_{2}$: $S_{1}$ increases; $S_{2}$ increases

$p_{1}(1-p_{2})$: $S_{1}$ increases; $S_{2}$ decreases

$(1-p_{1})p_{2}$: $S_{1}$ decreases; $S_{2}$ increases

$(1-p_{1})(1-p_{2})$: $S_{1}$ decreases; $S_{2}$ decreases

Consider next the situation where $S_{1}$ and $S_{2}$ are correlated. Suppose that the risk-neutral processes are:

$$
dS_{1}=(r-q_{1})S_{1}dt+\sigma_{1}S_{1}dz_{1}
$$

$$
dS_{2}=(r-q_{2})S_{2}dt+\sigma_{2}S_{2}dz_{2}
$$

and the instantaneous correlation between the Wiener processes, $dz_{1}$ and $dz_{2}$, is $\rho$. This means that

$$
d\ln S_{1}=(r-q_{1}-\sigma_{1}^{2}/2)dt+\sigma_{1}dz_{1}
$$

$$
d\ln S_{2}=(r-q_{2}-\sigma_{2}^{2}/2)dt+\sigma_{2}dz_{2}
$$

Two new uncorrelated variables can be defined:$^{23}$

$$
x_{1}=\sigma_{2}\ln S_{1}+\sigma_{1}\ln S_{2}
$$

$$
x_{2}=\sigma_{2}\ln S_{1}-\sigma_{1}\ln S_{2}
$$

These variables follow the processes

$$
dx_{1}=[\sigma_{2}(r-q_{1}-\sigma_{1}^{2}/2)+\sigma_{1}(r-q_{2}-\sigma_{2}^{2}/2)]dt+\sigma_{1}\sigma_{2}\sqrt{2(1+\rho)}dz_{A}
$$

$$
dx_{2}=[\sigma_{2}(r-q_{1}-\sigma_{1}^{2}/2)-\sigma_{1}(r-q_{2}-\sigma_{2}^{2}/2)]dt+\sigma_{1}\sigma_{2}\sqrt{2(1-\rho)}dz_{B}
$$

where $dz_{A}$ and $dz_{B}$ are uncorrelated Wiener processes.

The variables $x_{1}$ and $x_{2}$ can be modeled using two separate binomial trees. In time $\Delta t$, $x_{i}$ has a probability $p_{i}$ of increasing by $h_{i}$ and a probability $1-p_{i}$ of decreasing by $h_{i}$. The variables $h_{i}$ and $p_{i}$ are chosen so that the tree gives correct values for the first two moments of the distribution of $x_{1}$ and $x_{2}$. Because they are uncorrelated, the two trees can be combined into a single three-dimensional tree, as already described. At each node of the tree, $S_{1}$ and $S_{2}$ can be calculated from $x_{1}$ and $x_{2}$ using the inverse

[^20]: $^{23}$ This idea was suggested in J. Hull and A. White, “Valuing Derivative Securities Using the Explicit Finite Difference Method,” Journal of Financial and Quantitative Analysis, 25 (1990): 87–100.

<!-- page 668 -->

relationships

$$
S_{1}=\exp\left[\frac{x_{1}+x_{2}}{2\sigma_{2}}\right]\text{ and }S_{2}=\exp\left[\frac{x_{1}-x_{2}}{2\sigma_{1}}\right]
$$

The procedure for rolling back through a three-dimensional tree to value a derivative is analogous to that for a two-dimensional tree.

# Using a Nonrectangular Tree

Rubinstein has suggested a way of building a three-dimensional tree for two correlated stock prices by using a nonrectangular arrangement of the nodes.$^{24}$ From a node $(S_{1},S_{2})$, where the first stock price is $S_{1}$ and the second stock price is $S_{2}$, there is a 0.25 chance of moving to each of the following:

$$
(S_{1}u_{1},S_{2}A),(S_{1}u_{1},S_{2}B),(S_{1}d_{1},S_{2}C),(S_{2}d_{1},S_{2}D)
$$

where

$$
u_{1}=\exp[(r-q_{1}-\sigma_{1}^{2}/2)\Delta t+\sigma_{1}\sqrt{\Delta t}]
$$

$$
d_{1}=\exp[(r-q_{1}-\sigma_{1}^{2}/2)\Delta t-\sigma_{1}\sqrt{\Delta t}]
$$

and

$$
A=\exp[(r-q_{2}-\sigma_{2}^{2}/2)\Delta t+\sigma_{2}\sqrt{\Delta t}(\rho+\sqrt{1-\rho^{2}})]
$$

$$
B=\exp[(r-q_{2}-\sigma_{2}^{2}/2)\Delta t+\sigma_{2}\sqrt{\Delta t}(\rho-\sqrt{1-\rho^{2}})]
$$

$$
C=\exp[(r-q_{2}-\sigma_{2}^{2}/2)\Delta t-\sigma_{2}\sqrt{\Delta t}(\rho-\sqrt{1-\rho^{2}})]
$$

$$
D=\exp[(r-q_{2}-\sigma_{2}^{2}/2)\Delta t-\sigma_{2}\sqrt{\Delta t}(\rho+\sqrt{1-\rho^{2}})]
$$

When the correlation is zero, this method is equivalent to constructing separate trees for $S_{1}$ and $S_{2}$ using the alternative binomial tree construction method in Section 21.4.

# Adjusting the Probabilities

A third approach to building a three-dimensional tree for $S_{1}$ and $S_{2}$ involves first assuming no correlation and then adjusting the probabilities at each node to reflect the correlation.$^{25}$ The alternative binomial tree construction method for each of $S_{1}$ and $S_{2}$ in Section 21.4 is used. This method has the property that all probabilities are 0.5. When the

*Table 27.2 Combination of binomials assuming no correlation.*

<table><tr><td>$S_{2}$-move</td><td colspan="2">$S_{1}$-move</td></tr><tr><td></td><td>Down</td><td>Up</td></tr><tr><td>Up</td><td>0.25</td><td>0.25</td></tr><tr><td>Down</td><td>0.25</td><td>0.25</td></tr></table>

[^20]: $^{24}$ See M. Rubinstein, “Return to Oz,” Risk, November (1994): 67–70.

[^22]: $^{25}$ This approach was suggested in the context of interest rate trees in J. Hull and A. White, “Numerical Procedures for Implementing Term Structure Models II: Two-Factor Models,” Journal of Derivatives, Winter (1994): 37–48.

<!-- page 669 -->

*Table 27.3 Combination of binomials assuming correlation of $\rho$.*

<table><tr><td>$S_{2}$-move</td><td colspan="2">$S_{1}$-move</td></tr><tr><td></td><td>Down</td><td>Up</td></tr><tr><td>Up</td><td>0.25(1-ρ)</td><td>0.25(1+ρ)</td></tr><tr><td>Down</td><td>0.25(1+ρ)</td><td>0.25(1-ρ)</td></tr></table>

two binomial trees are combined on the assumption that there is no correlation, the probabilities are as shown in Table 27.2. When the probabilities are adjusted to reflect the correlation, they become those shown in Table 27.3.

# 27.8 MONTE CARLO SIMULATION AND AMERICAN OPTIONS

Monte Carlo simulation is well suited to valuing path-dependent options and options where there are many stochastic variables. Trees and finite difference methods are well suited to valuing American-style options. What happens if an option is both path dependent and American? What happens if an American option depends on several stochastic variables? Section 27.5 explained a way in which the binomial tree approach can be modified to value path-dependent options in some situations. A number of researchers have adopted a different approach by searching for a way in which Monte Carlo simulation can be used to value American-style options.$^{26}$ This section explains two alternative ways of proceeding.

# The Least-Squares Approach

In order to value an American-style option it is necessary to choose between exercising and continuing at each early exercise point. The value of exercising is normally easy to determine. A number of researchers including Longstaff and Schwartz provide a way of determining the value of continuing when Monte Carlo simulation is used.$^{27}$ Their approach involves using a least-squares analysis to determine the best-fit relationship between the value of continuing and the values of relevant variables at each time an early exercise decision has to be made. The approach is best illustrated with a numerical example. We use the one in the Longstaff–Schwartz paper.

Consider a 3-year American put option on a non-dividend-paying stock that can be exercised at the end of year 1, the end of year 2, and the end of year 3. The risk-free rate is 6% per annum (continuously compounded). The current stock price is 1.00 and the strike price is 1.10. Assume that the eight paths shown in Table 27.4 are sampled for the stock price. (This example is for illustration only; in practice many more paths would be sampled.) If the option can be exercised only at the 3-year point, it provides a cash flow equal to its intrinsic value at that point. This is shown in the last column of Table 27.5.

[^8]: $^{26}$ Tilley was the first researcher to publish a solution to the problem. See J. A. Tilley, “Valuing American Options in a Path Simulation Model,” Transactions of the Society of Actuaries, 45 (1993): 83–104.

[^9]: $^{27}$ See F. A. Longstaff and E. S. Schwartz, “Valuing American Options by Simulation: A Simple Least-Squares Approach,” Review of Financial Studies, 14, 1 (Spring 2001): 113–47.

<!-- page 670 -->

*Table 27.4 Sample paths for put option example.*

<table><tr><td>Path</td><td>t = 0</td><td>t = 1</td><td>t = 2</td><td>t = 3</td></tr><tr><td>1</td><td>1.00</td><td>1.09</td><td>1.08</td><td>1.34</td></tr><tr><td>2</td><td>1.00</td><td>1.16</td><td>1.26</td><td>1.54</td></tr><tr><td>3</td><td>1.00</td><td>1.22</td><td>1.07</td><td>1.03</td></tr><tr><td>4</td><td>1.00</td><td>0.93</td><td>0.97</td><td>0.92</td></tr><tr><td>5</td><td>1.00</td><td>1.11</td><td>1.56</td><td>1.52</td></tr><tr><td>6</td><td>1.00</td><td>0.76</td><td>0.77</td><td>0.90</td></tr><tr><td>7</td><td>1.00</td><td>0.92</td><td>0.84</td><td>1.01</td></tr><tr><td>8</td><td>1.00</td><td>0.88</td><td>1.22</td><td>1.34</td></tr></table>

If the put option is in the money at the 2-year point, the option holder must decide whether to exercise. Table 27.4 shows that the option is in the money at the 2-year point for paths 1, 3, 4, 6, and 7. For these paths, we assume an approximate relationship:

$$
V=a+bS+cS^{2}
$$

where $S$ is the stock price at the 2-year point and $V$ is the value of continuing, discounted back to the 2-year point. Our five observations on $S$ are: 1.08, 1.07, 0.97, 0.77, and 0.84. From Table 27.5 the corresponding values for $V$ are: 0.00, $0.07e^{-0.06\times1}$, $0.18e^{-0.06\times1}$, $0.20e^{-0.06\times1}$, and $0.09e^{-0.06\times1}$. The values of $a$, $b$, and $c$ that minimize

$$
\sum_{i=1}^{5}(V_{i}-a-bS_{i}-cS_{i}^{2})^{2}
$$

where $S_{i}$ and $V_{i}$ are the $i$th observation on $S$ and $V$, respectively, are $a=-1.070$, $b=2.983$ and $c=-1.813$, so that the best-fit relationship is

$$
V=-1.070+2.983S-1.813S^{2}
$$

This gives the value at the 2-year point of continuing for paths 1, 3, 4, 6, and 7 of 0.0369, 0.0461, 0.1176, 0.1520, and 0.1565, respectively. From Table 27.4 the value of exercising

*Table 27.5 Cash flows if exercise only possible at 3-year point.*

<table><tr><td>Path</td><td>t = 1</td><td>t = 2</td><td>t = 3</td></tr><tr><td>1</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>2</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>3</td><td>0.00</td><td>0.00</td><td>0.07</td></tr><tr><td>4</td><td>0.00</td><td>0.00</td><td>0.18</td></tr><tr><td>5</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>6</td><td>0.00</td><td>0.00</td><td>0.20</td></tr><tr><td>7</td><td>0.00</td><td>0.00</td><td>0.09</td></tr><tr><td>8</td><td>0.00</td><td>0.00</td><td>0.00</td></tr></table>

<!-- page 671 -->

*Table 27.6 Cash flows if exercise only possible at 2- and 3-year point.*

<table><tr><td>Path</td><td>t = 1</td><td>t = 2</td><td>t = 3</td></tr><tr><td>1</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>2</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>3</td><td>0.00</td><td>0.00</td><td>0.07</td></tr><tr><td>4</td><td>0.00</td><td>0.13</td><td>0.00</td></tr><tr><td>5</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>6</td><td>0.00</td><td>0.33</td><td>0.00</td></tr><tr><td>7</td><td>0.00</td><td>0.26</td><td>0.00</td></tr><tr><td>8</td><td>0.00</td><td>0.00</td><td>0.00</td></tr></table>

is 0.02, 0.03, 0.13, 0.33, and 0.26. This means that we should exercise at the 2-year point for paths 4, 6, and 7. Table 27.6 summarizes the cash flows assuming exercise at either the 2-year point or the 3-year point for the eight paths.

Consider next the paths that are in the money at the 1-year point. These are paths 1, 4, 6, 7, and 8. From Table 27.4 the values of $S$ for the paths are 1.09, 0.93, 0.76, 0.92, and 0.88, respectively. From Table 27.6, the corresponding continuation values discounted back to $t=1$ are 0.00, $0.13e^{-0.06\times1}$, $0.33e^{-0.06\times1}$, $0.26e^{-0.06\times1}$, and 0.00, respectively. The least-squares relationship is

$$
V=2.038-3.335S+1.356S^{2}
$$

This gives the value of continuing at the 1-year point for paths 1, 4, 6, 7, 8 as 0.0139, 0.1092, 0.2866, 0.1175, and 0.1533, respectively. From Table 27.4 the value of exercising is 0.01, 0.17, 0.34, 0.18, and 0.22, respectively. This means that we should exercise at the 1-year point for paths 4, 6, 7, and 8. Table 27.7 summarizes the cash flows assuming that early exercise is possible at all three times. The value of the option is determined by discounting each cash flow back to time zero at the risk-free rate and calculating the mean of the results. It is

$$
\frac{1}{8}(0.07e^{-0.06\times3}+0.17e^{-0.06\times1}+0.34e^{-0.06\times1}+0.18e^{-0.06\times1}+0.22e^{-0.06\times1})=0.1144
$$

Since this is greater than 0.10, it is not optimal to exercise the option immediately.

*Table 27.7 Cash flows from option.*

<table><tr><td>Path</td><td>t = 1</td><td>t = 2</td><td>t = 3</td></tr><tr><td>1</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>2</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>3</td><td>0.00</td><td>0.00</td><td>0.07</td></tr><tr><td>4</td><td>0.17</td><td>0.00</td><td>0.00</td></tr><tr><td>5</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>6</td><td>0.34</td><td>0.00</td><td>0.00</td></tr><tr><td>7</td><td>0.18</td><td>0.00</td><td>0.00</td></tr><tr><td>8</td><td>0.22</td><td>0.00</td><td>0.00</td></tr></table>

<!-- page 672 -->

This method can be extended in a number of ways. If the option can be exercised at any time we can approximate its value by considering a large number of exercise points (just as a binomial tree does). The relationship between $V$ and $S$ can be assumed to be more complicated. For example we could assume that $V$ is a cubic rather than a quadratic function of $S$. The method can be used where the early exercise decision depends on several state variables. A functional form for the relationship between $V$ and the variables is assumed and the parameters are estimated using the least-squares approach, as in the example just considered.

# The Exercise Boundary Parameterization Approach

A number of researchers, such as Andersen, have proposed an alternative approach where the early exercise boundary is parameterized and the optimal values of the parameters are determined iteratively by starting at the end of the life of the option and working backward.$^{28}$ To illustrate the approach, we continue with the put option example and assume that the eight paths shown in Table 27.4 have been sampled. In this case, the early exercise boundary at time $t$ can be parameterized by a critical value of $S$, $S^{*}(t)$. If the asset price at time $t$ is below $S^{*}(t)$ we exercise at time $t$; if it is above $S^{*}(t)$ we do not exercise at time $t$. The value of $S^{*}(3)$ is 1.10. If the stock price is above 1.10 when $t=3$ (the end of the option’s life) we do not exercise; if it is below 1.10 we exercise. We now consider the determination of $S^{*}(2)$.

Suppose that we choose a value of $S^{*}(2)$ less than 0.77. The option is not exercised at the 2-year point for any of the paths. The value of the option at the 2-year point for the eight paths is then 0.00, 0.00, $0.07e^{-0.06\times1}$, $0.18e^{-0.06\times1}$, 0.00, $0.20e^{-0.06\times1}$, $0.09e^{-0.06\times1}$, and 0.00, respectively. The average of these is 0.0636. Suppose next that $S^{*}(2)=0.77$. The value of the option at the 2-year point for the eight paths is then 0.00, 0.00, $0.07e^{-0.06\times1}$, $0.18e^{-0.06\times1}$, 0.00, 0.33, $0.09e^{-0.06\times1}$, and 0.00, respectively. The average of these is 0.0813. Similarly when $S^{*}(2)$ equals 0.84, 0.97, 1.07, and 1.08, the average value of the option at the 2-year point is 0.1032, 0.0982, 0.0938, and 0.0963, respectively. This analysis shows that the optimal value of $S^{*}(2)$ (i.e., the one that maximizes the average value of the option) is 0.84. (More precisely, it is optimal to choose $0.84\leqslant S^{*}(2)<0.97$.) When we choose this optimal value for $S^{*}(2)$, the value of the option at the 2-year point for the eight paths is 0.00, 0.00, 0.0659, 0.1695, 0.00, 0.33, 0.26, and 0.00, respectively. The average value is 0.1032.

We now move on to calculate $S^{*}(1)$. If $S^{*}(1)<0.76$ the option is not exercised at the 1-year point for any of the paths and the value at the option at the 1-year point is $0.1032e^{-0.06\times1}=0.0972$. If $S^{*}(1)=0.76$, the value of the option for each of the eight paths at the 1-year point is 0.00, 0.00, $0.0659e^{-0.06\times1}$, $0.1695e^{-0.06\times1}$, 0.0, 0.34, $0.26e^{-0.06\times1}$, and 0.00, respectively. The average value of the option is 0.1008. Similarly when $S^{*}(1)$ equals 0.88, 0.92, 0.93, and 1.09 the average value of the option is 0.1283, 0.1202, 0.1215, and 0.1228, respectively. The analysis therefore shows that the optimal value of $S^{*}(1)$ is 0.88. (More precisely, it is optimal to choose $0.88\leq S^{*}(1)<0.92$.) The value of the option at time zero with no early exercise is $0.1283e^{-0.06\times1}=0.1208$. This is greater than the value of 0.10 obtained by exercising at time zero.
As noted, the choice of the paths and the value at the option is not exercised at the 1-year point for any of the paths and the value at the option at the 1-year point is 0.00, 0.00, $0.0659e^{-0.06\times1}$, $0.1695e^{-0.06\times1}$, 0.0, 0.34, $0.26e^{-0.06\times1}$, and 0.00, respectively. The average value of the option is 0.1008. Similarly when $S^{*}(1)$ equals 0.88, 0.92, 0.93, and 1.09 the average value of the option is 0.1283, 0.1202, 0.1215, and 0.1228, respectively. The analysis therefore shows that the optimal value of $S^{*}(1)$ is 0.88. (More precisely, it is optimal to choose $0.88\leq S^{*}(1)<0.92$.) The value of the option at time zero with no early exercise is $0.1283e^{-0.06\times1}=0.1208$. This is greater than the value of 0.10 obtained by exercising at time zero.

In practice, tens of thousands of simulations are carried out to determine the early exercise boundary in the way we have described. Once the early exercise boundary has

[^6]: 28 See L. Andersen, “A Simple Approach to the Pricing of Bermudan Swaptions in the Multifactor LIBOR Market Model,” Journal of Computational Finance, 3, 2 (Winter 2000): 1–32.

<!-- page 673 -->

been obtained, the paths for the variables are discarded and a new Monte Carlo simulation using the early exercise boundary is carried out to value the option. Our American put option example is simple in that we know that the early exercise boundary at a time can be defined entirely in terms of the value of the stock price at that time. In more complicated situations it is necessary to make assumptions about how the early exercise boundary should be parameterized.

# Upper Bounds

The two approaches we have outlined tend to underprice American-style options because they assume a suboptimal early exercise boundary. This has led Andersen and Broadie to propose a procedure that provides an upper bound to the price.$^{29}$ This procedure can be used in conjunction with any algorithm that generates a lower bound and pinpoints the true value of an American-style option more precisely than the algorithm does by itself.

# SUMMARY

A number of models have been developed to fit the volatility smiles that are observed in practice. The constant elasticity of variance model leads to a volatility smile similar to that observed for equity options. The jump-diffusion model leads to a volatility smile similar to that observed for currency options. Variance-gamma and stochastic volatility models are more flexible in that they can lead to either the type of volatility smile observed for equity options or the type of volatility smile observed for currency options. The implied volatility function model provides even more flexibility than this. It is designed to provide an exact fit to any pattern of European option prices observed in the market.

The natural technique to use for valuing path-dependent options is Monte Carlo simulation. This has the disadvantage that it is fairly slow and unable to handle American-style derivatives easily. Luckily, trees can be used to value many types of path-dependent derivatives. The approach is to choose representative values for the underlying path function at each node of the tree and calculate the value of the derivative for each of these values as we roll back through the tree.

The binomial tree methodology can be extended to value convertible bonds. Extra branches corresponding to a default by the company are added to the tree. The roll-back calculations then reflect the holder's option to convert and the issuer's option to call.

Trees can be used to value many types of barrier options, but the convergence of the option value to the correct value as the number of time steps is increased tends to be slow. One approach for improving convergence is to arrange the geometry of the tree so that nodes always lie on the barriers. Another is to use an interpolation scheme to adjust for the fact that the barrier being assumed by the tree is different from the true barrier. A third is to design the tree so that it provides a finer representation of movements in the underlying asset price near the barrier.

One way of valuing options dependent on the prices of two correlated assets is to apply a transformation to the asset price to create two new uncorrelated variables.

[^9]: 29 See L. Andersen and M. Broadie, “A Primal-Dual Simulation Algorithm for Pricing Multi-Dimensional American Options,” Management Science, 50, 9 (2004), 1222–34.

<!-- page 674 -->

These two variables are each modeled with trees and the trees are then combined to form a single three-dimensional tree. At each node of the tree, the inverse of the transformation gives the asset prices. A second approach is to arrange the positions of nodes on the three-dimensional tree to reflect the correlation. A third approach is to start with a tree that assumes no correlation between the variables and then adjust the probabilities on the tree to reflect the correlation.

Monte Carlo simulation is not naturally suited to valuing American-style options, but there are two ways it can be adapted to handle them. The first uses a least-squares analysis to relate the value of continuing (i.e, not exercising) to the values of relevant variables. The second involves parameterizing the early exercise boundary and determining it iteratively by working back from the end of the life of the option to the beginning.

# FURTHER READING

Andersen, L., “A Simple Approach to the Pricing of Bermudan Swaptions in the Multifactor LIBOR Market Model,” Journal of Computational Finance, 3, 2 (Winter 2000): 1–32.
Andersen, L. B. G., and R. Brotherton-Ratcliffe, “The Equity Option Volatility Smile: An Implicit Finite Difference Approach,” Journal of Computational Finance, 1, 2 (Winter 1997/98): 3–37.
Bodurtha, J. N., and M. Jermakyan, “Non-Parametric Estimation of an Implied Volatility Surface,” Journal of Computational Finance, 2, 4 (Summer 1999): 29–61.
Boyle, P. P., and S. H. Lau, “Bumping Up Against the Barrier with the Binomial Method,” Journal of Derivatives, 1, 4 (Summer 1994): 6–14.
Cox, J. C. and S. A. Ross, “The Valuation of Options for Alternative Stochastic Processes,” Journal of Financial Economics, 3 (March 1976), 145–66.
Derman, E., and I. Kani, “Riding on a Smile,” Risk, February (1994): 32–39.
Duan, J.-C., “The GARCH Option Pricing Model,” Mathematical Finance, 5 (1995): 13–32.
Duan, J.-C., “Cracking the Smile,” Risk, December (1996): 55–59.
Dupire, B., “Pricing with a Smile,” Risk, February (1994): 18–20.
Figlewski, S., and B. Gao, “The Adaptive Mesh Model: A New Approach to Efficient Option Pricing,” Journal of Financial Economics, 53 (1999): 313–51.
Heston, S. L., “A Closed Form Solution for Options with Stochastic Volatility with Applications to Bonds and Currency Options,” Review of Financial Studies, 6, 2 (1993): 327–43.
Hull, J., and A. White, “Efficient Procedures for Valuing European and American Path-Dependent Options,” Journal of Derivatives, 1, 1 (Fall 1993): 21–31.
Hull J. C., and A. White, “The Pricing of Options on Assets with Stochastic Volatilities,” Journal of Finance, 42 (June 1987): 281–300.
Hull, J. C. and W. Suo, “A Methodology for the Assessment of Model Risk and its Application to the Implied Volatility Function Model,” Journal of Financial and Quantitative Analysis, 37, 2 (2002): 297–318.
Longstaff, F. A. and E. S. Schwartz, “Valuing American Options by Simulation: A Simple Least-Squares Approach,” Review of Financial Studies, 14, 1 (Spring 2001): 113–47.
Madan D. B., P. P. Carr, and E. C. Chang, “The Variance-Gamma Process and Option Pricing” European Finance Review, 2 (1998): 79–105.
Merton, R. C., “Option Pricing When Underlying Stock Returns Are Discontinuous,” Journal of Financial Economics, 3 (March 1976): 125–44.
Rebonato, R., ‘Volatility and Correlation: The Perfect Hedger and the Fox, 2nd edn. Chichester: Wiley, 2004.

<!-- page 675 -->

Ritchken, P, and R. Trevor, “Pricing Options Under Generalized GARCH and Stochastic Volatility Processes,” Journal of Finance 54, 1 (February 1999): 377–402

Rubinstein, M., “Implied Binomial Trees,” Journal of Finance, 49, 3 (July 1994): 771–818.

Rubinstein, M., “Return to Oz,” Risk, November (1994): 67–70.

Stutzer, M., “A Simple Nonparametric Approach to Derivative Security Valuation,” Journal of Finance, 51 (December 1996): 1633–52.

Tilley, J. A., “Valuing American Options in a Path Simulation Model,” Transactions of the Society of Actuaries, 45 (1993): 83–104.

# Practice Questions (Answers in Solutions Manual)

27.1. Confirm that the CEV model formulas satisfy put-call parity.

27.2. What is Merton's mixed jump-diffusion model price for a European call option when $r=0.05$, $q=0$, $\lambda=0.3$, $k=0.5$, $\sigma=0.25$, $S_{0}=30$, $K=30$, $s=0.5$, and $T=1$. Use DerivaGem to check your price.

27.3. Confirm that Merton's jump-diffusion model satisfies put-call parity when the jump size is lognormal.

27.4. Suppose that the volatility of an asset will be 20% from month 0 to month 6, 22% from month 6 to month 12, and 24% from month 12 to month 24. What volatility should be used in Black–Scholes–Merton to value a 2-year option?

27.5. Consider the case of Merton’s jump–diffusion model where jumps always reduce the asset price to zero. Assume that the average number of jumps per year is $\lambda$. Show that the price of a European call option is the same as in a world with no jumps except that the risk-free rate is $r+\lambda$ rather than $r$. Does the possibility of jumps increase or reduce the value of the call option in this case? (Hint: Value the option assuming no jumps and assuming one or more jumps. The probability of no jumps in time $T$ is $e^{-\lambda T}$).

27.6. At time $0$ the price of a non-dividend-paying stock is $S_{0}$. Suppose that the time interval between $0$ and $T$ is divided into two subintervals of length $t_{1}$ and $t_{2}$. During the first subinterval, the risk-free interest rate and volatility are $r_{1}$ and $\sigma_{1}$, respectively. During the second subinterval, they are $r_{2}$ and $\sigma_{2}$, respectively. Assume that the world is risk neutral.

(a) Use the results in Chapter 15 to determine the stock price distribution at time $T$ in terms of $r_{1}$, $r_{2}$, $\sigma_{1}$, $\sigma_{2}$, $t_{1}$, $t_{2}$, and $S_{0}$.

(b) Suppose that $\bar{r}$ is the average interest rate between time zero and $T$ and that $\bar{V}$ is the average variance rate between times zero and $T$. What is the stock price distribution as a function of $T$ in terms of $\bar{r}$, $\bar{V}$, $T$, and $S_{0}$?

(c) What are the results corresponding to (a) and (b) when there are three subintervals with different interest rates and volatilities?

(d) Show that if the risk-free rate, $r$, and the volatility, $\sigma$, are known functions of time, the stock price distribution at time $T$ in a risk-neutral world is

$$
\ln S_{T}\sim\phi[\ln S_{0}+(\bar{r}-\frac{1}{2}\bar{V})T,VT]
$$

where $\bar{r}$ is the average value of $r$, $\bar{V}$ is equal to the average value of $\sigma^{2}$, and $S_{0}$ is the stock price today and $\phi(m,v)$ is a normal distribution with mean $m$ and variance $v$.

27.7. Write down the equations for simulating the path followed by the asset price in the stochastic volatility model in equations (27.2) and (27.3).

<!-- page 676 -->

27.8. “The IVF model does not necessarily get the evolution of the volatility surface correct.” Explain this statement.

27.9. “When interest rates are constant the IVF model correctly values any derivative whose payoff depends on the value of the underlying asset at only one time.” Explain why.

27.10. Use a three-time-step tree to value an American floating lookback call option on a currency when the initial exchange rate is 1.6, the domestic risk-free rate is 5% per annum, the foreign risk-free interest rate is 8% per annum, the exchange rate volatility is 15%, and the time to maturity is 18 months. Use the approach in Section 27.5.

27.11. What happens to the variance-gamma model as the parameter $v$ tends to zero?

27.12. Use a three-time-step tree to value an American put option on the geometric average of the price of a non-dividend-paying stock when the stock price is $40, the strike price is $40, the risk-free interest rate is $10\%$ per annum, the volatility is $35\%$ per annum, and the time to maturity is three months. The geometric average is measured from today until the option matures.

27.13. Can the approach for valuing path-dependent options in Section 27.5 be used for a 2-year American-style option that provides a payoff equal to $\max(S_{ave}-K,0)$, where $S_{ave}$ is the average asset price over the three months preceding exercise? Explain your answer.

27.14. Verify that the 6.492 number in Figure 27.4 is correct.

27.15. Examine the early exercise policy for the eight paths considered in the example in Section 27.8. What is the difference between the early exercise policy given by the least squares approach and the exercise boundary parameterization approach? Which gives a higher option price for the paths sampled?

27.16. Consider a European put option on a non-dividend paying stock when the stock price is $100, the strike price is $110, the risk-free rate is 5% per annum, and the time to maturity is one year. Suppose that the average variance rate during the life of an option has a 0.20 probability of being 0.06, a 0.5 probability of being 0.09, and a 0.3 probability of being 0.12. The volatility is uncorrelated with the stock price. Estimate the value of the option. Use DerivaGem.

27.17. When there are two barriers how can a tree be designed so that nodes lie on both barriers?

27.18. Consider an 18-month zero-coupon bond with a face value of $100 that can be converted into five shares of the company's stock at any time during its life. Suppose that the current share price is $20, no dividends are paid on the stock, the risk-free rate for all maturities is 6% per annum with continuous compounding, and the share price volatility is 25% per annum. Assume that the hazard rate is 3% per year and the recovery rate is 35%. The bond is callable at $110. Use a three-time-step tree to calculate the value of the bond. What is the value of the conversion option (net of the issuer's call option)?

# Further Questions

27.19. A new European-style floating lookback call option on a stock index has a maturity of 9 months. The current level of the index is 400, the risk-free rate is 6% per annum, the dividend yield on the index is 4% per annum, and the volatility of the index is 20%. Use the approach in Section 27.5 to value the option and compare your answer to the result given by DerivaGem using the analytic valuation formula.

<!-- page 677 -->

27.20. Suppose that the volatilities used to price a 6-month currency option are as in Table 20.2. Assume that the domestic and foreign risk-free rates are 5% per annum and the current exchange rate is 1.00. Consider a bull spread that consists of a long position in a 6-month call option with strike price 1.05 and a short position in a 6-month call option with a strike price 1.10.

(a) What is the value of the spread?

(b) What single volatility if used for both options gives the correct value of the bull spread? (Use the DerivaGem Application Builder in conjunction with Goal Seek or Solver.)

(c) Does your answer support the assertion at the beginning of the chapter that the correct volatility to use when pricing exotic options can be counterintuitive?

(d) Does the IVF model give the correct price for the bull spread?

27.21. Repeat the analysis in Section 27.8 for the put option example on the assumption that the strike price is 1.13. Use both the least squares approach and the exercise boundary parameterization approach.

27.22. A European call option on a non-dividend-paying stock has a time to maturity of 6 months and a strike price of $100. The stock price is $100 and the risk-free rate is 5%. Use DerivaGem to answer the following questions:

(a) What is the Black–Scholes–Merton price of the option if the volatility is 30%?

(b) What is the CEV volatility parameter that gives the same price for the option as you calculated in (a) when $\alpha=0.5$?

(c) In Merton’s mixed jump-diffusion model, the average frequency of jumps is $1$ per year, the average percentage jump size is $2\%$, and the standard deviation of the logarithm of $1$ plus the percentage jump size is $20\%$. What is the volatility of the diffusion part of the process that gives the same price for the option as you calculated in (a)?

(d) In the variance-gamma model, $\theta=0$ and $v=40\%$. What value of the volatility gives the same price for the option as you calculated in (a)?

(e) For the models you have developed in (b), (c), and (d), calculate the volatility smile by considering European call options with strike prices between 80 and 120. Describe the nature of the probability distributions implied by the smiles.

27.23. A 3-year convertible bond with a face value of $100 has been issued by company ABC. It pays a coupon of $5 at the end of each year. It can be converted into ABC’s equity at the end of the first year or at the end of the second year. At the end of the first year, it can be exchanged for 3.6 shares immediately after the coupon date. At the end of the second year, it can be exchanged for 3.5 shares immediately after the coupon date. The current stock price is $25 and the stock price volatility is 25%. No dividends are paid on the stock. The risk-free interest rate is 5% with continuous compounding. The yield on bonds issued by ABC is 7% with continuous compounding and the recovery rate is 30%.

(a) Use a three-step tree to calculate the value of the bond.

(b) How much is the conversion option worth?

(c) What difference does it make to the value of the bond and the value of the conversion option if the bond is callable any time within the first 2 years for $115?

(d) Explain how your analysis would change if there were a dividend payment of $1 on the equity at the 6-month, 18-month, and 30-month points. Detailed calculations are not required.

(Hint: Use equation (24.2) to estimate the average hazard rate.)
