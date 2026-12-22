<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 716-728 | Chapter 30. Convexity, timing, and quanto adjustments | engine: OXR API -->

<!-- page 716 -->

![](../images/a9e627fe39273208d61e0974.png)

# Convexity, Timing, and Quanto Adjustments

A popular two-step procedure for valuing a European-style derivative is:

1. Calculate the expected payoff by assuming that the expected value of each underlying variable equals its forward value

2. Discount the expected payoff at the risk-free rate applicable for the time period between the valuation date and the payoff date.

We first used this procedure when valuing FRAs and swaps. Chapter 4 shows that an FRA can be valued by calculating the payoff on the assumption that the forward interest rate will be realized and then discounting the payoff at the risk-free rate. Similarly, Chapter 7 extends this, showing that swaps can be valued by calculating cash flows on the assumption that forward rates will be realized and discounting the cash flows at risk-free rates. Chapters 18 and 28 show that Black’s model provides a general approach to valuing a wide range of European options—and Black’s model is an application of the two-step procedure. The models presented in Chapter 29 for bond options, caps/floors, and swap options are all examples of the two-step procedure.

This raises the issue of whether it is always correct to value European-style interest rate derivatives by using the two-step procedure. The answer is no! For nonstandard interest rate derivatives, it is sometimes necessary to modify the two-step procedure so that an adjustment is made to the forward value of the variable in the first step. This chapter considers three types of adjustments: convexity adjustments, timing adjustments, and quanto adjustments.

# 30.1 CONVEXITY ADJUSTMENTS

Consider first an instrument that provides a payoff dependent on a bond yield observed at the time of the payoff.

Usually the forward value of a variable $S$ is calculated with reference to a forward contract that pays off $S_{T}-K$ at time $T$. It is the value of $K$ that causes the contract to have zero value. As discussed in Section 28.4, forward interest rates and forward yields

<!-- page 717 -->

are defined differently. A forward interest rate is the rate implied by a forward zero-coupon bond. More generally, a forward bond yield is the yield implied by the forward bond price.

Suppose that $B_{T}$ is the price of a bond at time $T$, $y_{T}$ is its yield, and the (bond pricing) relationship between $B_{T}$ and $y_{T}$ is

$$
B_{T}=G(y_{T})
$$

Define $F_{0}$ as the forward bond price at time zero for a transaction maturing at time $T$ and $y_{0}$ as the forward bond yield at time zero. The definition of a forward bond yield means that

$$
F_{0}=G(y_{0})
$$

The function $G$ is nonlinear. This means that, when the expected future bond price equals the forward bond price (so that we are in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $T$), the expected future bond yield does not equal the forward bond yield.

This is illustrated in Figure 30.1, which shows the relationship between bond prices and bond yields at time $T$. For simplicity, suppose that there are only three possible bond prices, $B_{1}$, $B_{2}$, and $B_{3}$ and that they are equally likely in a world that is forward risk neutral with respect to $P(t,T)$. Assume that the bond prices are equally spaced, so that $B_{2}-B_{1}=B_{3}-B_{2}$. The forward bond price is the expected bond price $B_{2}$. The bond prices translate into three equally likely bond yields: $y_{1}$, $y_{2}$, and $y_{3}$. These are not equally spaced. The variable $y_{2}$ is the forward bond yield because it is the yield corresponding to the forward bond price. The expected bond yield is the average of $y_{1}$, $y_{2}$, and $y_{3}$ and is clearly greater than $y_{2}$.

Consider a derivative that provides a payoff dependent on the bond yield at time $T$. From equation (28.20), it can be valued by (a) calculating the expected payoff in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $T$ and (b) discounting at the current risk-free rate for maturity $T$. We know that the expected bond price equals the forward price in the world being considered. We therefore need to

*Figure 30.1 Relationship between bond prices and bond yields at time $T$.*

![](../images/502c84c6e59c38bf82d47275.png)

<!-- page 718 -->

know the value of the expected bond yield when the expected bond price equals the forward bond price. The analysis in the appendix at the end of this chapter shows that an approximate expression for the required expected bond yield is

$$
E_{T}(y_{T})=y_{0}-\frac{1}{2}y_{0}^{2}\sigma_{y}^{2}T\frac{G''(y_{0})}{G'(y_{0})}\tag{30.1}
$$

where $G'$ and $G''$ denote the first and second partial derivatives of $G$, $E_{T}$ denotes expectations in a world that is forward risk neutral with respect to $P(t,T)$, and $\sigma_{y}$ is the forward yield volatility. It follows that the expected payoff can be discounted at the current risk-free rate for maturity $T$ provided the expected bond yield is assumed to be

$$
y_{0}-\frac{1}{2}y_{0}^{2}\sigma_{y}^{2}T\frac{G''(y_{0})}{G'(y_{0})}
$$

rather than $y_{0}$. The difference between the expected bond yield and the forward bond yield

$$
-\frac{1}{2}y_{0}^{2}\sigma_{y}^{2}T\frac{G''(y_{0})}{G'(y_{0})}
$$

is known as a convexity adjustment. It corresponds to the difference between $y_{2}$ and the expected yield in Figure 30.1. (The convexity adjustment is positive because $G'(y_{0})<0$ and $G''(y_{0})>0$.)

# Application 1: Interest Rates

For a first application of equation (30.1), consider an instrument that provides a cash flow at time $T$ equal to the interest rate between times $T$ and $T^{*}$ applied to a principal of $L$. (This example will be useful when we consider LIBOR-in-arrears swaps in Chapter 33.)
Note that the interest rate applicable to the time period between times $T$ and $T^{*}$ is normally paid at time $T^{*}$; here it is assumed that it is paid early, at time $T$.

The cash flow at time $T$ is $LR_{T}\tau$, where $\tau=T^{*}-T$ and $R_{T}$ is the zero-coupon interest rate applicable to the period between $T$ and $T^{*}$ (expressed with a compounding period of $\tau$).$^{1}$ The variable $R_{T}$ can be viewed as the yield at time $T$ on a zero-coupon bond maturing at time $T^{*}$. The relationship between the price of this bond and its yield is

$$
G(y)=\frac{1}{1+y\tau}
$$

From equation (30.1),

$$
E_{T}(R_{T})=R_{0}-\frac{1}{2}R_{0}^{2}\sigma_{R}^{2}T\frac{G''(R_{0})}{G'(R_{0})}
$$

or

$$
E_{T}(R_{T})=R_{0}+\frac{R_{0}^{2}\sigma_{R}^{2}\tau T}{1+R_{0}\tau}\tag{30.2}
$$

where $R_{0}$ is the forward rate applicable to the period between $T$ and $T^{*}$ and $\sigma_{R}$ is the volatility of the forward rate.

[^19]: $^{1}$ As usual, for ease of exposition we assume actual/actual day counts in our examples.

<!-- page 719 -->

The value of the instrument is therefore

$$
P(0,T)L\tau\left[R_{0}+\frac{R_{0}^{2}\sigma_{R}^{2}\tau T}{1+R_{0}\tau}\right]
$$

# Example 30.1

Consider a derivative that provides a payoff in 3 years equal to the 1-year risk-free zero-coupon rate (annually compounded) at that time multiplied by $1000. Suppose that the risk-free zero rate for all maturities is 10% per annum with annual compounding and the volatility of the forward rate applicable to the time period between year 3 and year 4 is 20%. In this case, $R_{0}=0.10$, $\sigma_{R}=0.20$, $T=3$, $\tau=1$, and $P(0,3)=1/1.10^{3}=0.7513$. The value of the derivative is

$$
0.7513\times1000\times1\times\left[0.10+\frac{0.10^{2}\times0.20^{2}\times1\times3}{1+0.10\times1}\right]
$$

or $75.95. (This compares with a price of $75.13 when no convexity adjustment is made.)

# Application 2: Swap Rates

Consider next a derivative providing a payoff at time $T$ equal to a swap rate observed at that time. A swap rate is a par yield when LIBOR discounting is used. For the purposes of calculating a convexity adjustment we can make an approximation and assume that the $N$-year swap rate at time $T$ equals the yield at that time on an $N$-year bond with a coupon equal to today's forward swap rate. This enables equation (30.1) to be used.

# Example 30.2

Consider an instrument that provides a payoff in 3 years equal to the 3-year swap rate at that time multiplied by $100. Suppose that payments are made annually on the swap, the swap rate for all maturities is $12\%$ per annum with annual compounding, the volatility for the 3-year forward swap rate in 3 years (implied from swap option prices) is $22\%$, and the LIBOR/swap zero curve is used for discounting. When the swap rate is approximated as the yield on a $12\%$ bond, the relevant function $G(y)$ is

$$
G(y)=\frac{0.12}{1+y}+\frac{0.12}{(1+y)^{2}}+\frac{1.12}{(1+y)^{3}}
$$

$$
G'(y)=-\frac{0.12}{(1+y)^{2}}-\frac{0.24}{(1+y)^{3}}-\frac{3.36}{(1+y)^{4}}
$$

$$
G''(y)=\frac{0.24}{(1+y)^{3}}+\frac{0.72}{(1+y)^{4}}+\frac{13.44}{(1+y)^{5}}
$$

In this case the forward yield $y_{0}$ is 0.12, so that $G'(y_{0})=-2.4018$ and $G''(y_{0})=8.2546$. From equation (30.1),

$$
E_{T}(y_{T})=0.12+\frac{1}{2}\times0.12^{2}\times0.22^{2}\times3\times\frac{8.2546}{2.4018}=0.1236
$$

<!-- page 720 -->

A forward swap rate of 0.1236 (=12.36%) rather than 0.12 should therefore be assumed when valuing the instrument. The instrument is worth

$$
\frac{100\times0.1236}{1.12^{3}}=8.80
$$

or $8.80. (This compares with a price of 8.54 obtained without any convexity adjustment.)

# 30.2 TIMING ADJUSTMENTS

In this section consider the situation where a market variable $V$ is observed at time $T$ and its value is used to calculate a payoff that occurs at a later time $T^{*}$. Define:

$V_{T}$: Value of $V$ at time $T$

$E_{T}(V_{T})$: Expected value of $V_{T}$ in a world that is forward risk-neutral with respect to $P(t,T)$

$E_{T^*}(V_{T})$: Expected value of $V_{T}$ in a world that is forward risk-neutral with respect to $P(t,T^*)$.

The numeraire ratio when we move from the $P(t,T)$ numeraire to the $P(t,T^{*})$ numeraire (see Section 28.8) is

$$
W=\frac{P(t,T^{*})}{P(t,T)}
$$

This is the forward price of a zero-coupon bond lasting between times $T$ and $T^{*}$. Define:

$\sigma_{V}$: Volatility of $V$

$\sigma_{W}$: Volatility of $W$

$\rho_{VW}$: Correlation between $V$ and $W$.

From equation (28.35), the change of numeraire increases the growth rate of $V$ by $\alpha_{V}$, where

$$
\alpha_{V}=\rho_{VW}\sigma_{V}\sigma_{W}\tag{30.3}
$$

This result can be expressed in terms of the forward interest rate between times $T$ and $T^{*}$.
Define:

$R$: Forward interest rate for period between $T$ and $T^{*}$, expressed with a compound-ing frequency of $m$

$\sigma_{R}$: Volatility of $R$.

The relationship between $W$ and $R$ is

$$
W=\frac{1}{(1+R/m)^{m(T^*-T)}}
$$

The relationship between the volatility of $W$ and the volatility of $R$ can be calculated from Itô's lemma as

$$
\sigma_{W}W=\sigma_{R}R\frac{\partial W}{\partial R}=-\frac{\sigma_{R}R(T^{*}-T)}{(1+R/m)^{m(T^*-T)+1}}
$$

<!-- page 721 -->

so that

$$
\sigma_{W}=-\frac{\sigma_{R}R(T^{*}-T)}{1+R/m}
$$

Hence equation (30.3) becomes$^{2}$

$$
\alpha_{V}=-\frac{\rho_{VR}\sigma_{V}\sigma_{R}R(T^{*}-T)}{1+R/m}
$$

where $\rho_{VR}=-\rho_{VW}$ is the instantaneous correlation between $V$ and $R$. As an approximation, it can be assumed that $R$ remains constant at its initial value, $R_{0}$, and that the volatilities and correlation in this expression are constant to get, at time zero,

$$
E_{T^*}(V_{T})=E_{T}(V_{T})\exp\left[-\frac{\rho_{VR}\sigma_{V}\sigma_{R}R_{0}(T^{*}-T)}{1+R_{0}/m}T\right]\tag{30.4}
$$

# Example 30.3

Consider a derivative that provides a payoff in 6 years equal to the value of a stock index observed in 5 years. Suppose that 1,200 is the forward value of the stock index for a contract maturing in 5 years. Suppose that the volatility of the index is 20%, the volatility of the forward interest rate between years 5 and 6 is 18%, and the correlation between the two is -0.4. Suppose further that the risk-free zero curve is flat at 8% with annual compounding. The results just produced can be used with $V$ defined as the value of the index, $T=5$, $T^{*}=6$, $m=1$, $R_{0}=0.08$, $\rho_{VR}=-0.4$, $\sigma_{V}=0.20$, and $\sigma_{R}=0.18$, so that

$$
E_{T^*}(V_{T})=E_{T}(V_{T})\exp\left[-\frac{-0.4\times0.20\times0.18\times0.08\times1}{1+0.08}\times5\right]
$$

or $E_{T^*}(V_{T})=1.00535E_{T}(V_{T})$. From the arguments in Chapter 28, $E_{T}(V_{T})$ is the forward price of the index, or $1,200$. It follows that $E_{T^*}(V_{T})=1,200\times1.00535=1,206.42$. Using again the arguments in Chapter 28, it follows from equation (28.20) that the value of the derivative is $1,206.42\times P(0,6)$. In this case, $P(0,6)=1/1.08^{6}=0.6302$, so that the value of the derivative is $760.25$.

# Application 1 Revisited

The analysis just given provides a different way of producing the result in Application 1 of Section 30.1. Using the notation from that application, $R_{T}$ is the interest rate between $T$ and $T^{*}$ and $R_{0}$ as the forward rate for the period between time $T$ and $T^{*}$. From equation (28.22),

$$
E_{T^*}(R_{T})=R_{0}
$$

Applying equation (30.4) with $V$ equal to $R$ gives

$$
E_{T^*}(R_{T})=E_{T}(R_{T})\exp\left[-\frac{\sigma_{R}^{2}R_{0}\tau}{1+R_{0}\tau}T\right]
$$

[^17]: $^{2}$ Variables $R$ and $W$ are negatively correlated. We can reflect this by setting $\sigma_{W}=-\sigma_{R}R(T^{*}-T)/(1+R/m)$, which is a negative number, and setting $\rho_{VW}=\rho_{VR}$. Alternatively we can change the sign of $\sigma_{W}$ so that it is positive and set $\rho_{VW}=-\rho_{VR}$. In either case, we end up with the same formula for $\alpha_{V}$.

<!-- page 722 -->

where $\tau=T^{*}-T$ (note that $m=1/\tau$). It follows that

$$
R_{0}=E_{T}(R_{T})\exp\left[-\frac{\sigma_{R}^{2}R_{0}T\tau}{1+R_{0}\tau}\right]
$$

or

$$
E_{T}(R_{T})=R_{0}\exp\left[\frac{\sigma_{R}^{2}R_{0}T\tau}{1+R_{0}\tau}\right]
$$

Approximating the exponential function gives

$$
E_{T}(R_{T})=R_{0}+\frac{R_{0}^{2}\sigma_{R}^{2}\tau T}{1+R_{0}\tau}
$$

This is the same result as equation (30.2).

# 30.3 QUANTOS

A quanto or cross-currency derivative is an instrument where two currencies are involved. The payoff is defined in terms of a variable that is measured in one of the currencies and the payoff is made in the other currency. One example of a quanto is the CME futures contract on the Nikkei discussed in Business Snapshot 5.3. The market variable underlying this contract is the Nikkei 225 index (which is measured in yen), but the contract is settled in US dollars.

Consider a quanto that provides a payoff in currency $X$ at time $T$. Assume that the payoff depends on the value $V$ of a variable that is observed in currency $Y$ at time $T$.
Define:

$P_{X}(t,T)$: Value at time $t$ in currency $X$ of a zero-coupon bond paying off 1 unit of currency $X$ at time $T$

$P_{Y}(t,T)$: Value at time $t$ in currency $Y$ of a zero-coupon bond paying off 1 unit of currency $Y$ at time $T$
$V_{T}$: Value of $V$ at time $T$

$E_{X}(V_{T})$: Expected value of $V_{T}$ in a world that is forward risk neutral with respect to $P_{X}(t,T)$

$E_{Y}(V_{T})$: Expected value of $V_{T}$ in a world that is forward risk neutral with respect to $P_{Y}(t,T)$.

The numeraire ratio when we move from the $P_{Y}(t,T)$ numeraire to the $P_{X}(t,T)$ numeraire is

$$
W(t)=\frac{P_{X}(t,T)}{P_{Y}(t,T)}S(t)
$$

where $S(t)$ is the spot exchange rate (units of $Y$ per unit of $X$) at time $t$. It follows from this that the numeraire ratio $W(t)$ is the forward exchange rate (units of $Y$ per unit of $X$) for a contract maturing at time $T$. Define:

$\sigma_{W}$ Volatility of $W$

$\sigma_{V}$: Volatility of $V$

$\rho_{VW}$: Instantaneous correlation between $V$ and $W$.

<!-- page 723 -->

From equation (28.35), the change of numeraire increases the growth rate of $V$ by $\alpha_{V}$, where

$$
\alpha_{V}=\rho_{VW}\sigma_{V}\sigma_{W}\tag{30.5}
$$

If it is assumed that the volatilities and correlation are constant, this means that

$$
E_{X}(V_{T})=E_{Y}(V_{T})e^{\rho_{VW}\sigma_V\sigma_WT}
$$

or as an approximation

$$
E_{X}(V_{T})=E_{Y}(V_{T})(1+\rho_{VW}\sigma_{V}\sigma_{W}T)\tag{30.6}
$$

This equation will be used for the valuation of what are known as diff swaps in Chapter 33.

# Example 30.4

Suppose that the current value of the Nikkei stock index is 15,000 yen, the 1-year dollar risk-free rate is 5%, the 1-year yen risk-free rate is 2%, and the Nikkei dividend yield is 1%. The forward price of the Nikkei for a 1-year contract denominated in yen can be calculated in the usual way from equation (5.8) as

$$
15,000e^{(0.02-0.01)\times1}=15,150.75
$$

Suppose that the volatility of the index is $20\%$, the volatility of the $1$-year forward yen per dollar exchange rate is $12\%$, and the correlation between the two is $0.3$. In this case $E_{Y}(V_{T})=15,150.75$, $\sigma_{V}=0.20$, $\sigma_{W}=0.12$ and $\rho=0.3$. From equation (30.6), the expected value of the Nikkei in a world that is forward risk neutral with respect to a dollar bond maturing in $1$ year is

$$
15,150.75e^{0.3\times0.2\times0.12\times1}=15,260.23
$$

This is the forward price of the Nikkei for a contract that provides a payoff in dollars rather than yen. (As an approximation, it is also the futures price of such a contract.)

# Using Traditional Risk-Neutral Measures

The forward risk-neutral measure works well when payoffs occur at only one time. In other situations, it is often more appropriate to use the traditional risk-neutral measure. Suppose the process followed by a variable $V$ in the traditional currency-$Y$ risk-neutral world is known and we wish to estimate its process in the traditional currency-$X$ risk-neutral world. Define:

$S$: Spot exchange rate (units of $Y$ per unit of $X$)

$\sigma_{S}$: Volatility of $S$

$\sigma_{V}$: Volatility of $V$

$\rho$: Instantaneous correlation between $S$ and $V$.

In this case, the change of numeraire is from the money market account in currency $Y$ to the money market account in currency $X$ (with both money market accounts being denominated in currency $X$). Define $g_{X}$ as the value of the money market account in currency $X$ and $g_{Y}$ as the value of the money market account in currency $Y$. The numeraire ratio is

$$
g_{X}S/g_{Y}
$$

<!-- page 724 -->

# Business Snapshot 30.1 Siegel's Paradox

Consider two currencies, $X$ and $Y$. Suppose that the interest rates in the two currencies, $r_{X}$ and $r_{Y}$, are constant. Define $S$ as the number of units of currency $Y$ per unit of currency $X$. As explained in Chapter 5, a currency is an asset that provides a yield at the foreign risk-free rate. The traditional risk-neutral process for $S$ is therefore

$$
dS=(r_{Y}-r_{X})Sdt+\sigma_{S}Sdz
$$

From Itô's lemma, this implies that the process for $1/S$ is

$$
d(1/S)=(r_{X}-r_{Y}+\sigma_{S}^{2})(1/S)dt-\sigma_{S}(1/S)dz
$$

This leads to what is known as Siegel's paradox. Since the expected growth rate of $S$ is $r_{Y}-r_{X}$ in a risk-neutral world, symmetry suggests that the expected growth rate of $1/S$ should be $r_{X}-r_{Y}$ rather than $r_{X}-r_{Y}+\sigma_{S}^{2}$.

To understand Siegel's paradox it is necessary to appreciate that the process we have given for $S$ is the risk-neutral process for $S$ in a world where the numeraire is the money market account in currency $Y$. The process for $1/S$, because it is deduced from the process for $S$, therefore also assumes that this is the numeraire. Because $1/S$ is the number of units of $X$ per unit of $Y$, to be symmetrical we should measure the process for $1/S$ in a world where the numeraire is the money market account in currency $X$. Equation (30.7) shows that when we change the numeraire, from the money market account in currency $Y$ to the money market account in currency $X$, the growth rate of a variable $V$ increases by $\rho\sigma_{V}\sigma_{S}$, where $\rho$ is the correlation between $S$ and $V$. In this case, $V=1/S$, so that $\rho=-1$ and $\sigma_{V}=\sigma_{S}$. It follows that the change of numeraire causes the growth rate of $1/S$ to increase by $-\sigma_{S}^{2}$. This neutralizes the $+\sigma_{S}^{2}$ in the process given above for $1/S$. The process for $1/S$ in a world where the numeraire is the money market account in currency $X$ is therefore

$$
d(1/S)=(r_{X}-r_{Y})(1/S)dt-\sigma_{S}(1/S)dz
$$

This is symmetrical with the process we started with for $S$. The paradox is resolved!

The variables $g_{X}(t)$ and $g_{Y}(t)$ have a stochastic drift but zero volatility as explained in Section 28.4. From Itô's lemma it follows that the volatility of the numeraire ratio is $\sigma_{S}$. The change of numeraire therefore involves increasing the expected growth rate of $V$ by

$$
$\rho\sigma_{V}\sigma_{S}$ (30.7)
$$

The market price of risk changes from zero to $\rho\sigma_{S}$. This result enables what is known as Siegel's paradox to be understood (see Business Snapshot 30.1).

# Example 30.5

A 2-year American option provides a payoff of $S-K$ pounds sterling where $S$ is the level of the S&P 500 at the time of exercise and $K$ is the strike price. The current level of the S&P 500 is 1,200. The risk-free interest rates in sterling and dollars are both constant at 5% and 3%, respectively, the correlation between the dollars/sterling exchange rate and the S&P 500 is 0.2, the volatility of the S&P 500 is 25%, and the volatility of the exchange rate is 12%. The dividend yield on the S&P 500 is 1.5%.

<!-- page 725 -->

This option can be valued by constructing a binomial tree for the S&P 500 using as the numeraire the money market account in the UK (i.e., using the traditional risk-neutral world as seen from the perspective of a UK investor). From equation (30.7), the change in numeraire from the US to UK money market account leads to an increase in the expected growth rate in the S&P 500 of

$$
0.2\times0.25\times0.12=0.006
$$

or 0.6%. The growth rate of the S&P 500 using a US dollar numeraire is $3\%-1.5\%=1.5\%$. The growth rate using the sterling numeraire is therefore 2.1%. The risk-free interest rate in sterling is 5%. The S&P 500 therefore behaves like an asset providing a dividend yield of $5\%-2.1\%=2.9\%$ under the sterling numeraire. Using the parameter values of $S=1,200$, $K=1,200$, $r=0.05$, $q=0.029$, $\sigma=0.25$, and $T=2$ with 100 time steps, DerivaGem estimates the value of the option as £179.83.

# SUMMARY

When valuing a derivative providing a payoff at a particular future time it is natural to assume that the variables underlying the derivative equal their forward values and discount at the rate of interest applicable from the valuation date to the payoff date. This chapter has shown that this is not always the correct procedure.

When a payoff depends on a bond yield $y$ observed at time $T$ the expected yield should be assumed to be higher than the forward yield as indicated by equation (30.1). This result can be adapted for situations where a payoff depends on a swap rate. When a variable is observed at time $T$ but the payoff occurs at a later time $T^{*}$ the forward value of the variable should be adjusted as indicated by equation (30.4). When a variable is observed in one currency but leads to a payoff in another currency the forward value of the variable should also be adjusted. In this case the adjustment is shown in equation (30.6).

These results will be used when nonstandard swaps are considered in Chapter 33.

# FURTHER READING

Brotherton-Ratcliffe, R., and B. Iben, “Yield Curve Applications of Swap Products,” in Advanced Strategies in Financial Risk Management (R. Schwartz and C. Smith, eds.). New York Institute of Finance, 1993.

Jamshidian, F., “Corralling Quantos,” Risk, March (1994): 71–75.

Reiner, E., “Quanto Mechanics,” Risk, March (1992), 59–63.

# Practice Questions (Answers in Solutions Manual)

30.1. Explain how you would value a derivative that pays off $100R$ in 5 years, where $R$ is the 1-year interest rate (annually compounded) observed in 4 years. What difference would it make if the payoff were in (a) 4 years and (b) 6 years?

<!-- page 726 -->

30.2. Explain whether any convexity or timing adjustments are necessary when:

(a) We wish to value a spread option that pays off every quarter the excess (if any) of the 5-year swap rate over the 3-month LIBOR rate applied to a principal of $100. The payoff occurs 90 days after the rates are observed.

(b) We wish to value a derivative that pays off every quarter the 3-month LIBOR rate minus the 3-month Treasury bill rate. The payoff occurs 90 days after the rates are observed.

30.3. Suppose that in Example 29.3 of Section 29.2 the payoff occurs after 1 year (i.e., when the interest rate is observed) rather than in 15 months. What difference does this make to the inputs to Black's model?

30.4. The LIBOR/swap yield curve (used for discounting) is flat at 10% per annum with annual compounding. Calculate the value of an instrument where, in 5 years' time, the 2-year swap rate (with annual compounding) is received and a fixed rate of 10% is paid. Both are applied to a notional principal of $100. Assume that the volatility of the swap rate is 20% per annum. Explain why the value of the instrument is different from zero.

30.5. What difference does it make in Problem 30.4 if the swap rate is observed in 5 years, but the exchange of payments takes place in (a) 6 years, and (b) 7 years? Assume that the volatilities of all forward rates are 20%. Assume also that the forward swap rate for the period between years 5 and 7 has a correlation of 0.8 with the forward interest rate between years 5 and 6 and a correlation of 0.95 with the forward interest rate between years 5 and 7.

30.6. The price of a bond at time $T$, measured in terms of its yield, is $G(y_{T})$. Assume geometric Brownian motion for the forward bond yield $y$ in a world that is forward risk neutral with respect to a bond maturing at time $T$. Suppose that the growth rate of the forward bond yield is $\alpha$ and its volatility $\sigma_{y}$.

(a) Use Itô's lemma to calculate the process for the forward bond price in terms of $\alpha$, $\sigma_{y}$, $y$, and $G(y)$.

(b) The forward bond price should follow a martingale in the world considered. Use this fact to calculate an expression for $\alpha$.

(c) Show that the expression for $\alpha$ is, to a first approximation, consistent with equation (30.1).

30.7. The variable $S$ is an investment asset providing income at rate $q$ measured in currency A.
It follows the process

$$
dS=\mu_{S}Sdt+\sigma_{S}Sdz
$$

in the real world. Defining new variables as necessary, give the process followed by $S$, and the corresponding market price of risk, in:

(a) A world that is the traditional risk-neutral world for currency A

(b) A world that is the traditional risk-neutral world for currency B

(c) A world that is forward risk neutral with respect to a zero-coupon currency A bond maturing at time $T$

(d) A world that is forward risk neutral with respect to a zero-coupon currency B bond maturing at time $T$.

30.8. A call option provides a payoff at time $T$ of $\max(S_{T}-K,0)$ yen, where $S_{T}$ is the dollar price of gold at time $T$ and $K$ is the strike price. Assuming that the storage costs of gold are zero and defining other variables as necessary, calculate the value of the contract.

<!-- page 727 -->

30.9. A Canadian equity index is 400. The Canadian dollar is currently worth 0.70 US dollars. The risk-free interest rates in Canada and the US are constant at 6% and 4%, respectively. The dividend yield on the index is 3%. Define $Q$ as the number of Canadian dollars per U.S dollar and $S$ as the value of the index. The volatility of $S$ is 20%, the volatility of $Q$ is 6%, and the correlation between $S$ and $Q$ is 0.4. Use DerivaGem to determine the value of a 2-year American-style call option on the index if:

(a) It pays off in Canadian dollars the amount by which the index exceeds 400.

(b) It pays off in US dollars the amount by which the index exceeds 400.

# Further Questions

30.10. Consider an instrument that will pay off $S$ dollars in 2 years, where $S$ is the value of the Nikkei index. The index is currently 20,000. The yen/dollar exchange rate is 100 (yen per dollar). The correlation between the exchange rate and the index is 0.3 and the dividend yield on the index is 1% per annum. The volatility of the Nikkei index is 20% and the volatility of the yen/dollar exchange rate is 12%. The interest rates (assumed constant) in the US and Japan are 4% and 2%, respectively.

(a) What is the value of the instrument?

(b) Suppose that the exchange rate at some point during the life of the instrument is $Q$ and the level of the index is $S$. Show that a US investor can create a portfolio that changes in value by approximately $\Delta S$ dollar when the index changes in value by $\Delta S$ yen by investing $S$ dollars in the Nikkei and shorting $SQ$ yen.

(c) Confirm that this is correct by supposing that the index changes from 20,000 to 20,050 and the exchange rate changes from 100 to 99.7.

(d) How would you delta hedge the instrument under consideration?

30.11. Suppose that the LIBOR yield curve is flat at 8% (with continuous compounding). The payoff from a derivative occurs in 4 years. It is equal to the 5-year rate minus the 2-year rate at this time, applied to a principal of $100 with both rates being continuously compounded. (The payoff can be positive or negative.) Calculate the value of the derivative. Assume that the volatility for all rates is 25%. What difference does it make if the payoff occurs in 5 years instead of 4 years? Assume all rates are perfectly correlated. Use LIBOR discounting.

30.12. Suppose that the payoff from a derivative will occur in 10 years and will equal the 3-year US dollar swap rate for a semiannual-pay swap observed at that time applied to a certain principal. Assume that the swap yield curve (used for discounting) is flat at 8% (semiannually compounded) per annum in dollars and 3% (semiannually compounded) in yen. The forward swap rate volatility is 18%, the volatility of the 10-year “yen per dollar” forward exchange rate is 12%, and the correlation between this exchange rate and US dollar interest rates is 0.25. What is the value of the derivative if (a) the swap rate is applied to a principal of $100 with a dollar payoff and (b) it is applied to 100 million yen with a yen payoff?”

30.13. The payoff from a derivative will occur in 8 years. It will equal the average of the 1-year risk-free interest rates observed at times 5, 6, 7, and 8 years applied to a principal of $1,000. The risk-free yield curve is flat at 6% with annual compounding and the volatilities of all rates are 16%. Assume perfect correlation between all rates. What is the value of the derivative?

<!-- page 728 -->

# APPENDIX

# PROOF OF THE CONVEXITY ADJUSTMENT FORMULA

This appendix calculates a convexity adjustment for forward bond yields. Suppose that the payoff from a derivative at time $T$ depends on a bond yield observed at that time. Define:

$y_{0}$: Forward bond yield observed today for a forward contract with maturity $T$

$y_{T}$: Bond yield at time $T$

$B_{T}$: Price of the bond at time $T$

$\sigma_{y}$: Volatility of the forward bond yield.

Suppose that

$$
B_{T}=G(y_{T})
$$

Expanding $G(y_{T})$ in a Taylor series about $y_{T}=y_{0}$ yields the following approximation:

$$
B_{T}=G(y_{0})+(y_{T}-y_{0})G'(y_{0})+0.5(y_{T}-y_{0})^{2}G''(y_{0})
$$

where $G'$ and $G''$ are the first and second partial derivatives of $G$. Taking expectations in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $T$ gives

$$
E_{T}(B_{T})=G(y_{0})+E_{T}(y_{T}-y_{0})G'(y_{0})+\frac{1}{2}E_{T}[(y_{T}-y_{0})^{2}]G''(y_{0})
$$

where $E_{T}$ denotes expectations in this world. The expression $G(y_{0})$ is by definition the forward bond price. Also, because of the particular world we are working in, $E_{T}(B_{T})$ equals the forward bond price. Hence $E_{T}(B_{T})=G(y_{0})$, so that

$$
E_{T}(y_{T}-y_{0})G'(y_{0})+\frac{1}{2}E_{T}[(y_{T}-y_{0})^{2}]G''(y_{0})=0
$$

The expression $E_{T}[(y_{T}-y_{0})^{2}]$ is approximately $\sigma_{y}^{2}y_{0}^{2}T$. Hence it is approximately true that

$$
E_{T}(y_{T})=y_{0}-\frac{1}{2}y_{0}^{2}\sigma_{y}^{2}T\frac{G''(y_{0})}{G'(y_{0})}
$$

This shows that, to obtain the expected bond yield in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $T$, the term

$$
-\frac{1}{2}y_{0}^{2}\sigma_{y}^{2}T\frac{G''(y_{0})}{G'(y_{0})}
$$

should be added to the forward bond yield. This is the result in equation (30.1). For an alternative proof, see Problem 30.6.
