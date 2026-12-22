<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 344-376 | Chapter 15. The Black–Scholes–Merton model -->

<!-- page 344 -->

# The Black– Scholes–Merton Model

In the early 1970s, Fischer Black, Myron Scholes, and Robert Merton achieved a major breakthrough in the pricing of European stock options.1 This was the development of what has become known as the Black–Scholes–Merton (or Black–Scholes) model. The model has had a huge influence on the way that traders price and hedge derivatives. In 1997, the importance of the model was recognized when Robert Merton and Myron Scholes were awarded the Nobel prize for economics. Sadly, Fischer Black died in 1995; otherwise he too would undoubtedly have been one of the recipients of this prize.

How did Black, Scholes, and Merton make their breakthrough? Previous researchers had made the similar assumptions and had correctly calculated the expected payoff from a European option. However, as explained in Section 13.2, it is difficult to know the correct discount rate to use for this payoff. Black and Scholes used the capital asset pricing model (see the appendix to Chapter 3) to determine a relationship between the market’s required return on the option and the required return on the stock. This was not easy because the relationship depends on both the stock price and time. Merton’s approach was different from that of Black and Scholes. It involved setting up a riskless portfolio consisting of the option and the underlying stock and arguing that the return on the portfolio over a short period of time must be the risk-free return. This is similar to what we did in Section 13.1—but more complicated because the portfolio changes continuously through time. Merton’s approach was more general than that of Black and Scholes because it did not rely on the assumptions of the capital asset pricing model.

This chapter covers Merton’s approach to deriving the Black–Scholes–Merton model. It explains how volatility can be either estimated from historical data or implied from option prices using the model. It shows how the risk-neutral valuation argument introduced in Chapter 13 can be used. It also shows how the Black–Scholes–Merton model can be extended to deal with European call and put options on dividend-paying stocks and presents some results on the pricing of American call options on dividendpaying stocks.
<!-- page 345 -->

# 15.1 LOGNORMAL PROPERTY OF STOCK PRICES

The model of stock price behavior used by Black, Scholes, and Merton is the model we developed in Chapter 14. It assumes that percentage changes in the stock price in a very short period of time are normally distributed. Define

$\mu ;$ Expected return on stock per year

$\sigma ;$ Volatility of the stock price per year.

The mean and standard deviation of the return in time $\Delta t$ are approximately $\mu \: \Delta t$ and $\sigma \sqrt { \Delta t } ,$ , so that

$$
\cfrac { \Delta S } { S } \sim \phi ( \mu \; \Delta t , \; \sigma ^ { 2 } \Delta t )\tag{15.1}
$$

where $\Delta S$ is the change in the stock price S in time $\Delta t ,$ and $\phi ( m , v )$ denotes a normal distribution with mean m and variance v. (This is equation (14.9).)

As shown in Section 14.7, the model implies that

$$
\ln S _ { T } - \ln S _ { 0 } \sim \phi \left[ \left( \mu - \frac { \sigma ^ { 2 } } { 2 } \right) T ,   \sigma ^ { 2 } T \right]
$$

so that

$$
\ln \frac{S_{T}}{S_{0}} \sim \phi \left[ \left( \mu - \frac{\sigma^{2}}{2} \right) T ,   \sigma^{2} T \right]\tag{15.2}
$$

and

$$
\ln S _ { T } \sim \phi \left[ \ln S _ { 0 } + \left( \mu - \frac { \sigma ^ { 2 } } { 2 } \right) T ,   \sigma ^ { 2 } T \right]\tag{15.3}
$$

where $S _ { T }$ is the stock price at a future time $T$ and $S _ { 0 }$ is the stock price at time 0. There is no approximation here. The variable ln $S _ { T }$ is normally distributed, so that $S _ { T }$ has a lognormal distribution. The mean of ln $S _ { T }$ is ln $S _ { 0 } + \dot { ( \mu - \sigma ^ { 2 } / 2 ) } T$ and the standard deviation of ln $S _ { T }$ is $\sigma { \sqrt { T } }$

# Example 15.1

Consider a stock with an initial price of $40, an expected return of $1 6 \%$ per annum, and a volatility of 20% per annum. From equation (15.3), the probability distribution of the stock price $S _ { T }$ in 6 months’ time is given by

$$
\ln S _ { T } \sim \phi [ \ln 4 0 + ( 0 . 1 6 - 0 . 2 ^ { 2 } / 2 ) \times 0 . 5 , \; 0 . 2 ^ { 2 } \times 0 . 5 ]
$$

$$
\ln S _ { T } \sim \phi ( 3 . 7 5 9 ,   0 . 0 2 )
$$

There is a $9 5 \%$ probability that a normally distributed variable has a value within 1.96 standard deviations of its mean. In this case, the standard deviation is $\sqrt { 0 . 0 2 } = 0 . 1$ 41. Hence, with 95% confidence,

$$
3 . 7 5 9 - 1 . 9 6 \times 0 . 1 4 1 < \ln S _ { T } < 3 . 7 5 9 + 1 . 9 6 \times 0 . 1 4 1
$$

This can be written

$$
e ^ { 3 . 7 5 9 - 1 . 9 6 \times 0 . 1 4 1 } < S _ { T } < e ^ { 3 . 7 5 9 + 1 . 9 6 \times 0 . 1 4 1 }
$$

or

$$
3 2 . 5 5 < S _ { T } < 5 6 . 5 6
$$

Thus, there is a 95% probability that the stock price in 6 months will lie between 32.55 and 56.56.
<!-- page 346 -->

Figure 15.1 Lognormal distribution.

![](../images/ee5ebfb471399a50783ff0846468875f51c1f70f1909858d274fae89172945a1.png)

A variable that has a lognormal distribution can take any value between zero and infinity. Figure 15.1 illustrates the shape of a lognormal distribution. Unlike the normal distribution, it is skewed so that the mean, median, and mode are all different. From equation (15.3) and the properties of the lognormal distribution, it can be shown that the expected value $E ( S _ { T } )$ of $S _ { T }$ is given by

$$
E ( S _ { T } ) = S _ { 0 } e ^ { \mu T }
$$

ð15:4Þ

This fits in with the definition of $\Gamma _ { \mu }$ as the expected rate of return. The variance var $\mathbf { \bar { \mathbf { \mathit { c } } } } ( S _ { T } )$ of $S _ { T } ,$ , can be shown to be given $\mathrm { b y } ^ { 2 }$

$$
\mathrm { v a r } ( S _ { T } ) = S _ { 0 } ^ { 2 } e ^ { 2 \mu T } ( e ^ { \sigma ^ { 2 } T } - 1 )\tag{15:5Þ}
$$

# Example 15.2

Consider a stock where the current price is $20, the expected return is 20% per annum, and the volatility is $4 0 \%$ per annum. The expected stock price, $E ( S _ { T } )$ , and the variance of the stock price, var $\mathfrak { r } ( S _ { T } ) ,$ , in 1 year are given by

$$
E(S_{T}) = 20e^{0.2 \times 1} = 24.43 \quad  and  \quad  var (S_{T}) = 400e^{2 \times 0.2 \times 1}(e^{0.4^2 \times 1} - 1) = 103.54
$$

p103:54 , or 10.18.

The standard deviation of the stock price in 1 year is ffiffiffiffiffiffiffiffiffiffiffiffiffi

# 15.2 THE DISTRIBUTION OF THE RATE OF RETURN

The lognormal property of stock prices can be used to provide information on the probability distribution of the continuously compounded rate of return earned on a stock between times 0 and T. If we define the continuously compounded rate of return
<!-- page 347 -->

per annum realized between times 0 and $T$ as $x ,$ then

$$
S _ { T } = S _ { 0 } e ^ { x T }
$$

so that

$$
x   =   \frac { 1 } { T } \mathrm { l n }   \frac { S _ { T } } { S _ { 0 } }\tag{ð15:6Þ}
$$

From equation (15.2), it follows that

$$
x \sim \phi \biggl ( \mu - \frac { \sigma ^ { 2 } } { 2 } ,   \frac { \sigma ^ { 2 } } { T } \biggr )\tag{ð15:7Þ}
$$

deviationThus, the cwithmean ${ \mathrm { ~ o f ~ } } x$ $\mu - \sigma ^ { 2 } / 2$ declines. To understand the reason for , consider two cases:ly compounded rate of retandstandarddeviation $\sigma / { \sqrt { T } } .$ r ann.Asthis $T$ m is normally distributedincreases,thestandard $T = 1$ and $T = 2 0$ . We are more certain about the average return per year over 20 years than we are about the return in any one year.

# Example 15.3

Consider a stock with an expected return of $1 7 \%$ per annum and a volatility of 20% per annum. The probability distribution for the average rate of return (continuously compounded) realized over 3 years is normal, with mean

$$
0 . 1 7   -   \frac { 0 . 2 ^ { 2 } } { 2 }   =   0 . 1 5
$$

or $1 5 \%$ per annum, and standard deviation

$$
\sqrt { \frac { 0 . 2 ^ { 2 } } { 3 } }   = 0 . 1 1 5 5
$$

or 11.55% per annum. Because there is $a ~ 9 5 \%$ chance that a normally distributed variable will lie within 1.96 standard deviations of its mean, we can be $9 5 \%$ confident that the average return realized over $3$ years will be between $15-1.96\times11.55=-7.6\%$ and $15+1.96 \times 11.55=+37.6\%$ per annum.

# 15.3 THE EXPECTED RETURN

The expected return, $\mu ,$ required by investors from a stock depends on the riskiness of the stock. The higher the risk, the higher the expected return. It also depends on the level of interest rates in the economy. The higher the level of interest rates, the higher the expected return required on any given stock. Fortunately, we do not have to concern ourselves with the determinants of $\cdot _ { \mu }$ in any detail. It turns out that the value of a stock option, when expressed in terms of the value of the underlying stock, does not depend on $\mu$ at all. Nevertheless, there is one aspect of the expected return from a stock that frequently causes confusion and needs to be explained.

Our model of stock price behavior implies that, in a very short period of time, the mean return is $\mu   \Delta t .$ . It is natural to assume from this that $\mu$ is the expected continuously compounded return on the stock. However, this is not the case. The continuously compounded return, $x ,$ actually realized over a period of time of length $T$
<!-- page 348 -->

is given by equation (15.6) as

$$
x   =   \frac { 1 } { T } \mathrm { l n }   \frac { S _ { T } } { S _ { 0 } }
$$

and, as indicated in equation (15.7), the expected value $E ( x )$ of $\mathrm { ~ \bf ~ } ^ { * } x$ is $\mu - \sigma ^ { 2 } / 2 .$ .

The reason why the expected continuously compounded return is different from $\mu$ is subtle, but important. Suppose we consider a very large number of very short periods of time of length $\Delta t .$ Define $S _ { i }$ as the stock price at the end of the ith interval and $\Delta S _ { i }$ as $S _ { i + 1 } - S _ { i }$ . Under the assumptions we are making for stock price behavior, the average of the returns on the stock in each interval is close to $\mu .$ In other words, $\mu$ ∆t is close to the arithmetic mean of the $\Delta S _ { i } / S _ { i } .$ . However, the expected return over the whole period covered by the data, expressed with a compounding interval of $\Delta t ,$ is close to $\bar { \mu - \sigma ^ { 2 } / 2 }$ , not ${ \mu . } ^ { 3 }$ Business Snapshot 15.1 provides a numerical example concerning the mutual fund industry to illustrate why this is so.

For another explanation of what is going on, we start with equation (15.4):

$$
E ( S _ { T } ) = S _ { 0 } e ^ { \mu T }
$$

Taking logarithms, we get

$$
\ln \left[ E \left( S _ { T } \right) \right] = \ln \left( S _ { 0 } \right) + \mu T
$$

It is now tempting to set l $\ln \left[ E \left( S _ { T } \right) \right] = E \left[ \ln \left( S _ { T } \right) \right] ,$ , so that $E [ \ln ( S _ { T } ) ] - \ln ( S _ { 0 } ) = \mu T$ , or $E [ \ln ( S _ { T } / S _ { 0 } ) ] = \mu T$ , which leads to $E ( x ) = \mu$ . However, we cannot do this because ln is a nonlinear function. In fact, ln½ $[ E ( S _ { T } ) ] > E [ \ln ( S _ { T } ) ]$ , so that $E [ \ln ( S _ { T } / S _ { 0 } ) ] < \mu T$ , which leads to $E ( x ) < \mu$ . (As pointed out above, $E ( x ) = \mu - \sigma ^ { 2 } / 2 . )$

# 15.4 VOLATILITY

The volatility, $\sigma ,$ of a stock is a measure of our uncertainty about the returns provided by the stock. Stocks typically have a volatility between 15% and $6 0 \%$ .

From equation (15.7), the volatility of a stock price can be defined as the standard deviation of the return provided by the stock in 1 year when the return is expressed using continuous compounding.

When $\Delta t$ is small, equation (15.1) shows that $\sigma ^ { 2 } \Delta t$ is approximately equal to the variance of the percentage change in the stock price in time $\Delta t .$ This means that $\sigma \sqrt { \Delta t }$ is approximately equal to the standard deviation of the percentage change in the stock price in time $\Delta t .$ . Suppose that $\sigma = 0 . 3 ,$ , or $3 0 \%$ , per annum and the current stock price is $50. The standard deviation of the percentage change in the stock price in 1 week is approximately

$$
30 \times \sqrt{\frac{1}{52}} = 4.16\%
$$

A 1-standard-deviation move in the stock price in 1 week is therefore $50 \times 0.0416 = 2.08$ .

Uncertainty about a future stock price, as measured by its standard deviation, increases—at least approximately—with the square root of how far ahead we are looking. For example, the standard deviation of the stock price in 4 weeks is approximately twice the standard deviation in 1 week.
<!-- page 349 -->

# Business Snapshot 15.1 Mutual Fund Returns Can Be Misleading

The difference between $. ~ \mu$ and $\mu - \sigma ^ { 2 } / 2$ is closely related to an issue in the reporting of mutual fund returns. Suppose that the following is a sequence of returns per annum reported by a mutual fund manager over the last five years (measured using annual compounding): 15%, 20%, $30\%, -20\%$ , 25%.

The arithmetic mean of the returns, calculated by taking the sum of the returns and dividing by 5, is 14%. However, an investor would actually earn less than 14% per annum by leaving the money invested in the fund for 5 years. The dollar value of $100 at the end of the 5 years would be

$$
100 \times 1.15 \times 1.20 \times 1.30 \times 0.80 \times 1.25 = \$179.40
$$

By contrast, a 14% return with annual compounding would give

$$
1 0 0 \times 1 . 1 4 ^ { 5 } = \S 1 9 2 . 5 4
$$

The return that gives $179.40 at the end of five years is 12.4%. This is because

$$
100 \times (1.124)^{5} = 179.40
$$

What average return should the fund manager report? It is tempting for the manager to make a statement such as: ‘‘The average of the returns per year that we have realized in the last 5 years is 14%.’’ Although true, this is misleading. It is much less misleading to say: ‘‘The average return realized by someone who invested with us for the last 5 years is 12.4% per year.’’ In some jurisdictions, regulations require fund managers to report returns the second way.

This phenomenon is an example of a result that is well known in mathematics. The geometric mean of a set of numbers is always less than the arithmetic mean. In our example, the return multipliers each year are 1.15, 1.20, 1.30, 0.80, and 1.25. The arithmetic mean of these numbers is 1.140, but the geometric mean is only 1.124 and it is the geometric mean that equals 1 plus the return realized over the 5 years.

# Estimating Volatility from Historical Data

To estimate the volatility of a stock price empirically, the stock price is usually observed at fixed intervals of time (e.g., every day, week, or month). Define:

$n + 1 ;$ Number of observations

$S _ { i } ;$ Stock price at end of ith interval, with $i = 0 , 1 , \ldots , n$

$\tau ;$ Length of time interval in years

and let

$$
u _ { i } = \ln \left( \frac { S _ { i } } { S _ { i - 1 } } \right) \quad \mathrm { f o r } \quad i = 1 , 2 , \ldots , n
$$

The usual estimate, $S _ { \mathfrak { p } }$ of the standard deviation of the $u _ { i }$ is given by

$$
s = \sqrt { \frac { 1 } { n - 1 } \sum _ { i = 1 } ^ { n } ( u _ { i } - \bar { u }   ) ^ { 2 } }
$$
<!-- page 350 -->

or

$$
s = { \sqrt { \frac { 1 } { n - 1 } \sum _ { i = 1 } ^ { n } u _ { i } ^ { 2 } - { \frac { 1 } { n ( n - 1 ) } } { \left( \sum _ { i = 1 } ^ { n } u _ { i } \right) } ^ { 2 } } }
$$

where $\bar { u }$ is the mean of the ${ u _ { i } } ^ { \mathrm { ~ \scriptsize ~ 4 ~ } }$

From equation (15.2), the standard deviation of the $u _ { i }$ is $\sigma { \sqrt { \tau } } .$ . Theedas ariable where $s$ is therefore an estimate of $\sigma { \sqrt { \tau } } .$ It follows that $\sigma$ itself can be estimat $\hat { \sigma } ,$

$$
\hat { \sigma } = \frac { s } { \sqrt { \tau } }
$$

ffiffi

The standard error of this estimate can ${ \hat { \sigma } } / { \sqrt { 2 n } } .$

Choosing an appropriate value for n be shown to be approximately isnoteasy.Moredatageneral to more accuracy, but σ does change over time and data that are too old may not be relevant for predicting the future volatility. A compromise that seems to work reasonably well is to use closing prices from daily data over the most recent 90 to 180 days. Alternatively, as a rule of thumb, n can be set equal to the number of days to which the volatility is to be applied. Thus, if the volatility estimate is to be used to value a 2-year option, daily data for the last 2 years are used. More sophisticated approaches to estimating volatility involving GARCH models are discussed in Chapter 23.

# Example 15.4

Table 15.1 shows a possible sequence of stock prices during 21 consecutive trading days. In this case, $n = 2 0$ , so that

$$
\sum_{i = 1}^{n}u_{i} = 0.09531 \quad  and  \quad \sum_{i = 1}^{n}u_{i}^{2} = 0.00326
$$

and the estimate of the standard deviation of the daily return is

$$
\sqrt{\frac{0.00326}{19}-\frac{0.09531^{2}}{20\times19}}=0.01216
$$

or 1.216%. Assuming that there are 252 trading days per year, $\tau = 1 / 2 5 2$ and the data give an estimate for the volatility per annum of $\dot{0.01216}\sqrt{252}=0.193$ ; or 19.3%. The standard error of this estimate is

$$
\cfrac { 0 . 1 9 3 } { \sqrt { 2 \times 2 0 } } = 0 . 0 3 1
$$

or 3.1% per annum.

ffiffiffiffiffiffiffiffiffiffiffiffiffi

The foregoing analysis assumes that the stock pays no dividends, but it can be adapted to accommodate dividend-paying stocks. The return, $u _ { i } ,$ during a time interval that includes an ex-dividend day is given by

$$
u _ { i } = \ln \frac { S _ { i } + D } { S _ { i - 1 } }
$$

where D is the amount of the dividend. The return in other time intervals is still

$$
u _ { i } = \ln \frac { S _ { i } } { S _ { i - 1 } }
$$
<!-- page 351 -->

Table 15.1 Computation of volatility.

<table><tr><td>$D a y$ $i$ (do</td><td>Closing stock price llars), $S _ { i }$</td><td>Price relati $S _ { i } / S _ { i - 1 }$</td><td>e Daily return $u _ { i } = \dot { \ln ( { S _ { i } } / { S _ { i - 1 } } ) }$</td></tr><tr><td>0</td><td>20.00</td><td></td><td></td></tr><tr><td>1</td><td>20.10</td><td>1.00500</td><td>0.00499</td></tr><tr><td>2</td><td>19.90</td><td>0.99005</td><td>0.01000</td></tr><tr><td>3</td><td>20.00</td><td>1.00503</td><td>0.00501</td></tr><tr><td>4</td><td>20.50</td><td>1.02500</td><td>0.02469</td></tr><tr><td>5</td><td>20.25</td><td>0.98780</td><td>0.01227</td></tr><tr><td>6</td><td>20.90</td><td>1.03210</td><td>0.03159</td></tr><tr><td>7</td><td>20.90</td><td>1.00000</td><td>0.00000</td></tr><tr><td>8</td><td>20.90</td><td>1.00000</td><td>0.00000</td></tr><tr><td>9</td><td>20.75</td><td>0.99282</td><td>0.00720</td></tr><tr><td>10</td><td>20.75</td><td>1.00000</td><td>0.00000</td></tr><tr><td>11</td><td>21.00</td><td>1.01205</td><td>0.01198</td></tr><tr><td>12</td><td>21.10</td><td>1.00476</td><td>0.00475</td></tr><tr><td>13</td><td>20.90</td><td>0.99052</td><td>0.00952</td></tr><tr><td>14</td><td>20.90</td><td>1.00000</td><td>0.00000</td></tr><tr><td>15</td><td>21.25</td><td>1.01675</td><td>0.01661</td></tr><tr><td>16</td><td>21.40</td><td>1.00706</td><td>0.00703</td></tr><tr><td>17</td><td>21.40</td><td>1.00000</td><td>0.00000</td></tr><tr><td>18</td><td>21.25</td><td>0.99299</td><td>0.00703</td></tr><tr><td>19</td><td>21.75</td><td>1.02353</td><td>0.02326</td></tr><tr><td>20</td><td>22.00</td><td>1.01149</td><td>0.01143</td></tr></table>

However, as tax factors play a part in determining returns around an ex-dividend date, it is probably best to discard altogether data for intervals that include an ex-dividend date.

# Trading Days vs. Calendar Days

An important issue is whether time should be measured in calendar days or trading days when volatility parameters are being estimated and used. As shown in Business Snapshot 15.2, research shows that volatility is much higher when the exchange is open for trading than when it is closed. As a result, practitioners tend to ignore days when the exchange is closed when estimating volatility from historical data and when calculating the life of an option. The volatility per annum is calculated from the volatility per trading day using the formula

$$
\mathrm{Volatility} = \mathrm{Volatility} \times \sqrt{\mathrm{Number\ of\ trading\ days}}
$$

This is what we did in Example 15.4 when calculating volatility from the data in Table 15.1. The number of trading days in a year is usually assumed to be 252 for stocks.
<!-- page 352 -->

# Business Snapshot 15.2 What Causes Volatility?

It is natural to assume that the volatility of a stock is caused by new information reaching the market. This new information causes people to revise their opinions about the value of the stock. The price of the stock changes and volatility results. This view of what causes volatility is not supported by research. With several years of daily stock price data, researchers can calculate:

1. The variance of stock price returns between the close of trading on one day and the close of trading on the next day when there are no intervening nontrading days

2. The variance of the stock price returns between the close of trading on Friday and the close of trading on Monday

The second of these is the variance of returns over a 3-day period. The first is a variance over a 1-day period. We might reasonably expect the second variance to be three times as great as the first variance. Fama (1965), French (1980), and French and Roll (1986) show that this is not the case. These three research studies estimate the second variance to be, respectively, 22%, 19%, and 10.7% higher than the first variance.

At this stage one might be tempted to argue that these results are explained by more news reaching the market when the market is open for trading. But research by Roll (1984) does not support this explanation. Roll looked at the prices of orange juice futures. By far the most important news for orange juice futures prices is news about the weather and this is equally likely to arrive at any time. When Roll did a similar analysis to that just described for stocks, he found that the second (Friday-to-Monday) variance for orange juice futures is only 1.54 times the first variance.

The only reasonable conclusion from all this is that volatility is to a large extent caused by trading itself. (Traders usually have no difficulty accepting this conclusion!)

The life of an option is also usually measured using trading days rather than calendar days. It is calculated as T years, where

Number of trading days until option maturity T ¼

252

# 15.5 THE IDEA UNDERLYING THE BLACK–SCHOLES–MERTON DIFFERENTIAL EQUATION

The Black–Scholes–Merton differential equation is an equation that must be satisfied by the price of any derivative dependent on a non-dividend-paying stock. The equation is derived in the next section. Here we consider the nature of the arguments we will use.

These are similar to the no-arbitrage arguments we used to value stock options in Chapter 13 for the situation where stock price movements were assumed to be binomial. They involve setting up a riskless portfolio consisting of a position in the derivative and a position in the stock. In the absence of arbitrage opportunities, the return from the portfolio must be the risk-free interest rate, r. This leads to the Black-Scholes-Merton differential equation.
<!-- page 353 -->

Figure 15.2 Relationship between call price and stock price. Current stock price is $S _ { 0 } .$ .

![](../images/1ce4af12a388baf6a78dbd75254c4ac704e137f69f88b1058d407a7addacc506.png)

The reason a riskless portfolio can be set up is that the stock price and the derivative price are both affected by the same underlying source of uncertainty: stock price movements. In any short period of time, the price of the derivative is perfectly correlated with the price of the underlying stock. When an appropriate portfolio of the stock and the derivative is established, the gain or loss from the stock position always offsets the gain or loss from the derivative position so that the overall value of the portfolio at the end of the short period of time is known with certainty.

Suppose, for example, that at a particular point in time the relationship between a small change ∆S in the stock price and the resultant small change $\Delta c$ in the price of a European call option is given by

$$
\Delta c = 0 . 4   \Delta S
$$

This means that the slope of the line representing the relationship between $c$ and S is 0.4, as indicated in Figure 15.2. A riskless portfolio would consist of:

1. A long position in 40 shares

2. A short position in 100 call options.

Suppose, for example, that the stock price increases by 10 cents. The option price will increase by 4 cents and the $4 0 \times 0 . 1 = \S 4$ gain on the shares is equal to the $100 \times 0.04 =$ $4 loss on the short option position.

There is one important difference between the Black–Scholes–Merton analysis and our analysis using a binomial model in Chapter 13. In Black–Scholes–Merton, the position in the stock and the derivative is riskless for only a very short period of time. (Theoretically, it remains riskless only for an instantaneously short period of time.) To remain riskless, it must be adjusted, or rebalanced, frequently.5 For example, the relationship between $\Delta c$ and $\Delta S$ in our example might change from $\Delta c = 0 . 4   \Delta S$ today to $\Delta c = 0 . 5   \Delta S$ tomorrow. This would mean that, in order to maintain the riskless position, an extra 10 shares would have to be purchased for each 100 call options sold. It is nevertheless true that the return from the riskless portfolio in any very short period of time must be the risk-free interest rate. This is the key element in the Black–Scholes– Merton analysis and leads to their pricing formulas.
<!-- page 354 -->

# Assumptions

The assumptions we use to derive the Black–Scholes–Merton differential equation are as follows:

1. The stock price follows the process developed in Chapter 14 with $\mu$ and σ constant.

2. The short selling of securities with full use of proceeds is permitted.

3. There are no transaction costs or taxes. All securities are perfectly divisible.

4. There are no dividends during the life of the derivative.

5. There are no riskless arbitrage opportunities.

6. Security trading is continuous.

7. The risk-free rate of interest, $r ,$ is constant and the same for all maturities.

As we discuss in later chapters, some of these assumptions can be relaxed. For example,  and r can be known functions of t. We can even allow interest rates to be stochastic provided that the stock price distribution at maturity of the option is still lognormal.

# 15.6 DERIVATION OF THE BLACK–SCHOLES–MERTON DIFFERENTIAL EQUATION

In this section, the notation is different from elsewhere in the book. We consider a derivative’s price at a general time t (not at time zero). If T is the maturity date, the time to maturity is $T - t .$

The stock price process we are assuming is the one we developed in Section 14.3:

ð15:8Þ

$$
d S = \mu S   d t + \sigma S   d z
$$

Suppose that $f$ is the price of a call option or other derivative contingent on S. The variable $f$ must be some function of $s ^ { - }$ and t. Hence, from equation (14.14),

$$
d f = \left( \frac { \partial f } { \partial S } \mu S + \frac { \partial f } { \partial t } + \frac { 1 } { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } \sigma ^ { 2 } S ^ { 2 } \right) d t + \frac { \partial f } { \partial S } \sigma S   d z\tag{ð15:9Þ}
$$

The discrete versions of equations (15.8) and (15.9) are

$$
\Delta S = \mu S   \Delta t + \sigma S   \Delta z\tag{ð15:10Þ}
$$

and

$$
\Delta f = \left( \frac { \partial f } { \partial S } \mu S + \frac { \partial f } { \partial t } + \frac { 1 } { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } \sigma ^ { 2 } S ^ { 2 } \right) \Delta t + \frac { \partial f } { \partial S } \sigma S \Delta z\tag{ð15:11Þ}
$$

where ∆f and ∆S are the changes in f and S in a small time interval ∆t. Recall from the discussion of Itoˆ ’s lemma in SectionandSarethesame.Inotherwords,the e Wiener processes underlying inequations(15.10)and(15.1 f $\Delta z \; ( = \epsilon \sqrt { \Delta t }   )$ are the same. It follows that a portfolio of the stock and the derivative can be constructed so that the Wiener process is eliminated. The portfolio is
<!-- page 355 -->

The holder of this portfolio is short one derivative and long an amount $\partial f / \partial S$ of shares. Define  as the value of the portfolio. By definition

$$
\Pi = - f   +   \frac { \partial f } { \partial S } S
$$

@S S ð15:12Þ

The change $\Delta \Pi$ in the value of the portfolio in the time interval ∆t is given by

$$
\Delta \Pi = - \Delta f   +   \frac { \partial f } { \partial S } \Delta S\tag{ð15:13Þ}
$$

Substituting equations (15.10) and (15.11) into equation (15.13) yields

$$
\Delta \Pi = \biggl ( - \cfrac { \partial f } { \partial t } - { \textstyle \frac { 1 } { 2 } } \cfrac { \partial ^ { 2 } f } { \partial S ^ { 2 } } \sigma ^ { 2 } S ^ { 2 } \biggr ) \Delta t .\tag{ð15:14Þ}
$$

Because this equation does not involve $\Delta z ,$ the portfolio must be riskless during time $\Delta t .$ . The assumptions listed in the preceding section imply that the portfolio must instantaneously earn the same rate of return as other short-term risk-free securities. If it earned more than this return, arbitrageurs could make a riskless profit by borrowing money to buy the portfolio; if it earned less, they could make a riskless profit by shorting the portfolio and buying risk-free securities. It follows that

$$
\Delta \Pi = r \Pi   \Delta t\tag{ð15:15Þ}
$$

where r is the risk-free interest rate. Substituting from equations (15.12) and (15.14) into (15.15), we obtain

$$
\left( \frac { \partial f } { \partial t } + \frac { 1 } { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } \sigma ^ { 2 } S ^ { 2 } \right) \Delta t = r \left( f - \frac { \partial f } { \partial S } S \right) \Delta t .
$$

so that

$$
\frac { \partial f } { \partial t } + r S \frac { \partial f } { \partial S } + \frac { 1 } { 2 } \sigma ^ { 2 } S ^ { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } = r f ,\tag{ð15:16Þ}
$$

Equation (15.16) is the Black–Scholes–Merton differential equation. It has many solutions, corresponding to all the different derivatives that can be defined with S as the underlying variable. The particular derivative that is obtained when the equation is solved depends on the boundary conditions that are used. These specify the values of the derivative at the boundaries of possible values of S and t. In the case of a European call option, the key boundary condition is

$$
f = \max(S - K, 0) \quad  when   t = T
$$

In the case of a European put option, it is

$$
f = \max(K - S, 0) \quad  when   t = T
$$

# Example 15.5

A forward contract on a non-dividend-paying stock is a derivative dependent on the stock. As such, it should satisfy equation (15.16). From equation (5.5), we know that the value of the forward contract, $f ,$ at a general time t is given in terms
<!-- page 356 -->

of the stock price S at this time by

$$
f = S - K e ^ { - r ( T - t ) }
$$

where K is the delivery price. This means that

$$
\cfrac { \partial f } { \partial t } = - r K e ^ { - r ( T - t ) } , \qquad \cfrac { \partial f } { \partial S } = 1 , \qquad \cfrac { \partial ^ { 2 } f } { \partial S ^ { 2 } } = 0 .
$$

When these are substituted into the left-hand side of equation (15.16), we obtain

$$
- r K e ^ { - r ( T - t ) } + r S
$$

This equals $r f ,$ showing that equation (15.16) is indeed satisfied.

# A Perpetual Derivative

Consider a perpetual derivative that pays off a fixed amount $Q$ when the stock price equals H for the first time. In this case, the value of the derivative for a particular S has no dependence on $t ,$ so the $\partial f / \partial t$ term vanishes and the partial differential equation (15.16) becomes an ordinary differential equation.

Suppose first that $S < H .$ . The boundary conditions for the derivatives are $f = 0$ when $S = 0$ and $f = Q$ when $S = H .$ . The simple solution $f = Q S / H$ satisfies both the boundary conditions and the differential equation. It must therefore be the value of the derivative.

Suppose next that $S > H$ . The boundary conditions are now $f = 0$ as $S$ tends to infinity and $f = Q$ when $S = H$ . The derivative price

$$
f = \mathcal { Q } \left( \cfrac { S } { H } \right) ^ { - \alpha }
$$

where $\alpha$ is positive, satisfies the boundary conditions. It also satisfies the differential equation when

$$
\begin{array} { r } { - r \alpha + \frac { 1 } { 2 } \sigma ^ { 2 } \alpha ( \alpha + 1 ) - r = 0 . } \end{array}
$$

or $\alpha = 2 r / \sigma ^ { 2 } .$ . The value of the derivative is therefore

$$
f = Q \left( { \frac { S } { H } } \right) ^ { - 2 r / \sigma ^ { 2 } }\tag{ð15:17Þ}
$$

Problem 15.23 shows how equation (15.17) can be used to price a perpetual American put option. Section 26.2 extends the analysis to show how perpetual American call and put options can be priced when the underlying asset provides a yield at rate $q .$ .

# The Prices of Tradeable Derivatives

Any function $f ( S , t )$ that is a solution of the differential equation (15.16) is the theoretical price of a derivative that could be traded. If a derivative with that price existed, it would not create any arbitrage opportunities. Conversely, if a function $\bar { f } ( S , t )$ does not satisfy the differential equation (15.16), it cannot be the price of a derivative without creating arbitrage opportunities for traders.
<!-- page 357 -->

To illustrate this point, consider first the function $e ^ { S } .$ . This does not satisfy the differential equation (15.16). It is therefore not a candidate for being the price of a derivative dependent on the stock price. If an instrument whose price was always $e ^ { S }$ existed, there would be an arbitrage opportunity. As a second example, consider the function

$$
\frac { e ^ { ( \sigma ^ { 2 } - 2 r ) ( T - t ) } } { S }
$$

This does satisfy the differential equation, and so is, in theory, the price of a tradeable security. (It is the price of a derivative that pays off $1 / S _ { T }$ at time $T . )$ For other examples of tradeable derivatives, see Problems 15.11, 15.12, 15.23, and 15.28.

# 15.7 RISK-NEUTRAL VALUATION

We introduced risk-neutral valuation in connection with the binomial model in Chapter 13. It is without doubt the single most important tool for the analysis of derivatives. It arises from one key property of the Black–Scholes–Merton differential equation (15.16). This property is that the equation does not involve any variables that are affected by the risk preferences of investors. The variables that do appear in the equation are the current stock price, time, stock price volatility, and the risk-free rate of interest. All are independent of risk preferences.

The Black–Scholes–Merton differential equation would not be independent of risk preferences if it involved the expected return, $\mu ,$ on the stock. This is because the value of $\mu$ does depend on risk preferences. The higher the level of risk aversion by investors, the higher $\mu$ will be for any given stock. It is fortunate that $\mu$ happens to drop out in the derivation of the differential equation.

Because the Black–Scholes–Merton differential equation is independent of risk preferences, an ingenious argument can be used. If risk preferences do not enter the equation, they cannot affect its solution. Any set of risk preferences can, therefore, be used when evaluating $f .$ In particular, the very simple assumption that all investors are risk neutral can be made.

In a world where investors are risk neutral, the expected return on all investment assets is the risk-free rate of interest, r. The reason is that risk-neutral investors do not require a premium to induce them to take risks. It is also true that the present value of any cash flow in a risk-neutral world can be obtained by discounting its expected value at the risk-free rate. The assumption that the world is risk neutral does, therefore, considerably simplify the analysis of derivatives.

Consider a derivative that provides a payoff at one particular time. It can be valued using risk-neutral valuation by using the following procedure:

1. Assume that the expected return from the underlying asset is the risk-free interest rate, $r ( \mathbf { \dot { i } . e . }$ , assume $\mu = r )$ .

2. Calculate the expected payoff from the derivative.

3. Discount the expected payoff at the risk-free interest rate.

It is important to appreciate that risk-neutral valuation (or the assumption that all investors are risk neutral) is merely an artificial device for obtaining solutions to the
<!-- page 358 -->

Black–Scholes–Merton differential equation. The solutions that are obtained are valid in all worlds, not just those where investors are risk neutral. When we move from a riskneutral world to a risk-averse world, two things happen. The expected growth rate in the stock price changes and the discount rate that must be used for any payoffs from the derivative changes. It happens that these two changes always offset each other exactly.

# Application to Forward Contracts on a Stock

We valued forward contracts on a non-dividend-paying stock in Section 5.7. In Example 15.5, we verified that the pricing formula satisfies the Black–Scholes–Merton differential equation. In this section we derive the pricing formula from risk-neutral valuation. We make the assumption that interest rates are constant and equal to r. This is somewhat more restrictive than the assumption in Chapter 5.

Consider a long forward contract that matures at time T with delivery price, K. As indicated in Figure 1.2, the value of the contract at maturity is

$$
S _ { T } - K
$$

where $S _ { T }$ is the stock price at time T. From the risk-neutral valuation argument, the value of the forward contract at time 0 is its expected value at time $T$ in a risk-neutral world discounted at the risk-free rate of interest. Denoting the value of the forward contract at time zero by $f ,$ this means that

$$
f = e ^ { - r T } \hat { E } ( S _ { T } - K )
$$

where $\hat { E }$ denotes the expected value in a risk-neutral world. Since K is a constant, this equation becomes

rTE^ðST Þ KerT ð15:18Þ

$$
f = e ^ { - r T } \hat { E } ( S _ { T } ) - K e ^ { - r T }
$$

The expected return $\mu$ on the stock becomes r in a risk-neutral world. Hence, from equation (15.4), we have

$$
\hat { E } ( S _ { T } ) = S _ { 0 } e ^ { r T }\tag{ð15:19Þ}
$$

Substituting equation (15.19) into equation (15.18) gives

$$
f = S _ { 0 } - K e ^ { - r T }
$$

This is in agreement with equation (5.5).

# 15.8 BLACK–SCHOLES–MERTON PRICING FORMULAS

The most famous solutions to the differential equation (15.16) are the Black–Scholes– Merton formulas for the prices of European call and put options. These formulas are:

$$
c = S _ { 0 } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )\tag{15:20Þ}
$$

and

$$
p = K e ^ { - r T } N ( - d _ { 2 } ) - S _ { 0 } N ( - d _ { 1 } )\tag{15:21Þ}
$$
<!-- page 359 -->

Figure 15.3 Shaded area represents $N ( x )$ .

![](../images/4cb02b4ed2bfb840cfdc9abf39f15abecf7337601570e14b221d03c2a249401d.png)

where

$$
\begin{aligned}d_{1} = & \frac{\ln\left( S_{0} / K \right) + (r + \sigma^{2} / 2)T}{\sigma\sqrt{T}} \\d_{2} = & \frac{\ln\left( S_{0} / K \right) + (r - \sigma^{2} / 2)T}{\sigma\sqrt{T}} = d_{1} - \sigma\sqrt{T}\end{aligned}
$$

The function $N ( x )$ is the cumulative probability distribution function for a variable with a standard normal distribution. In other words, it is the probability that a variable with a standard normal distribution will be less than $x .$ It is illustrated in Figure 15.3. The remaining variables should be familiar. The variables $, c$ and $p$ are the European call and European put price, $S _ { 0 }$ is the stock price at time zero, $K$ is the strike price, $r$ is the continuously compounded risk-free rate, $\sigma$ is the stock price volatility, and $T$ is the time to maturity of the option.

One way of deriving the Black–Scholes–Merton formulas is by solving the differential equation (15.16) subject to the boundary condition mentioned in Section 15.6.6 (See Problem 15.17 to prove that the call price in equation (15.20) satisfies the differential equation.) Another approach is to use risk-neutral valuation. Consider a European call option. The expected value of the option at maturity in a risk-neutral world is

$$
\hat { E } [ \operatorname* { m a x } ( S _ { T } - K ,   0 ) ]
$$

where, as before, $\hat { E }$ denotes the expected value in a risk-neutral world. From the riskneutral valuation argument, the European call option price $c$ is this expected value discounted at the risk-free rate of interest, that is,

$$
c = e ^ { - r T } \hat { E } [ \operatorname* { m a x } ( S _ { T } - K ,   0 ) ]\tag{ð15:22Þ}
$$

$$
d_{1}=\frac{\ln \left ( S/K \right ) +\left ( r+\sigma ^{2} /2 \right ) \left ( T-t \right ) }{\sigma \sqrt{T-t} }
$$
<!-- page 360 -->

The appendix at the end of this chapter shows that this equation leads to the result in equation (15.20).

Since it is never optimal to exercise early an American call option on a non-dividendpaying stock (see Section 11.5), equation (15.20) is the value of an American call option on a non-dividend-paying stock. Unfortunately, no exact analytic formula for the value of an American put option on a non-dividend-paying stock has been produced. Numerical procedures for calculating American put values are discussed in Chapter 21.

When the Black–Scholes–Merton formula is used in practice the interest rate r is set equal to the zero-coupon risk-free interest rate for a maturity T. As we show in later chapters, this is theoretically correct when r is a known function of time. It is also theoretically correct when the interest rate is stochastic provided that the stock price at time T is lognormal and the volatility parameter is chosen appropriately. As mentioned earlier, time is normally measured as the number of trading days left in the life of the option divided by the number of trading days in 1 year.

# Understanding Nðd1Þ and Nðd2Þ

The term $N ( d _ { 2 } )$ in equation (15.20) has a fairly simple interpretation. It is the probability that a call option will be exercised in a risk-neutral world. The $N ( d _ { 1 } )$ term is not quite so easy to interpret. The expression $S _ { 0 } N ( d _ { 1 } ) e ^ { r T }$ is the expected stock price at time T in a risk-neutral world when stock prices less than the strike price are counted as zero. The strike price is only paid if the stock price is greater than K and as just mentioned this has a probability of $N ( d _ { 2 } )$ . The expected payoff in a risk-neutral world is therefore

$$
S _ { 0 } N ( d _ { 1 } ) e ^ { r T } - K N ( d _ { 2 } )
$$

Present-valuing this from time T to time zero gives the Black–Scholes–Merton equation for a European call option:

$$
c = S _ { 0 } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )
$$

For another interpretation, note that the Black–Scholes–Merton equation for the value of a European call option can be written as

$$
c = e ^ { - r T } N ( d _ { 2 } ) [ S _ { 0 } e ^ { r T } N ( d _ { 1 } ) / N ( d _ { 2 } ) - K ]
$$

The terms here have the following interpretation:

$e ^ { - r T }$ : Present value factor

$N ( d _ { 2 } )$ : Probability of exercise

$e ^ { r T } N ( d _ { 1 } ) / N ( d _ { 2 } )$ : Expected percentage increase in stock price in a risk-neutral world if option is exercised

K: Strike price paid if option is exercised.

# Properties of the Black–Scholes–Merton Formulas

We now show that the Black–Scholes–Merton formulas have the right general properties by considering what happens when some of the parameters take extreme values.

When the stock price, $S _ { 0 } ,$ becomes very large, a call option is almost certain to be exercised. It then becomes very similar to a forward contract with delivery price K.
<!-- page 361 -->

From equation (5.5), we expect the call price to be

$$
S _ { 0 } - K e ^ { - r T }
$$

This is, in fact, the call price given by equation (15.20) because, when $S _ { 0 }$ becomes very large, both $d _ { 1 }$ and $d _ { 2 }$ become very large, and $N ( d _ { 1 } )$ and $N ( d _ { 2 } )$ become close to 1.0. When the stock price becomes very large, the price of a European put option, $p ,$ approaches zero. This is consistent with equation (15.21) because $N ( - d _ { 1 } )$ and $N ( - d _ { 2 } )$ are both close to zero in this case.

Consider next what happens when the volatility σ approaches zero. Because the stock is virtually riskless, its price will grow at rate r to $S _ { 0 } e ^ { \bar { r T } }$ at time T and the payoff from a call option is

$$
\operatorname* { m a x } ( S _ { 0 } e ^ { r T } - K , \: 0 )
$$

Discounting at rate r, the value of the call today is

$$
e^{-rT}\max(S_0e^{rT}-K, 0)=\max(S_0-Ke^{-rT}, 0)
$$

To show that this is consistent with equation (15.20), consider first the case where $S _ { 0 } > K e ^ { - r T }$ . This implies that ln $( S _ { 0 } / K ) + r T > 0$ . As $\sigma$ tends to zero, $d _ { 1 }$ and $d _ { 2 }$ tend to $+ \infty ,$ , so that $N ( d _ { 1 } )$ and $N ( d _ { 2 } )$ tend to 1.0 and equation (15.20) becomes

$$
c = S _ { 0 } - K e ^ { - r T }
$$

When $S _ { 0 } < K e ^ { - r T }$ , it follows that l $\mathrm { n } ( S _ { 0 } / K ) + r T < 0$ . As $\sigma$ tends to zero, $d _ { 1 }$ and $d _ { 2 }$ tend to $ \text{2 }) \text{1 }  一  \infty$ , so that $N ( d _ { 1 } )$ and $N ( d _ { 2 } )$ tend to zero and equation (15.20) gives a call price of zero. The call price is therefore always max $( S _ { 0 } - K e ^ { - r T }$ ; 0Þ as $\sigma$ tends to zero. Similarly, it can be shown that the put price is always max $\mathrm { i } ( K e ^ { - r T } - S _ { 0 } ,   0 )$ as $\sigma$ tends to zero.

# 15.9 CUMULATIVE NORMAL DISTRIBUTION FUNCTION

When implementing equations (15.20) and (15.21), it is necessary to evaluate the cumulative normal distribution function $N ( x )$ . Tables for $N ( x )$ are provided at the end of this book. The NORMSDIST function in Excel also provides a convenient way of calculating NðxÞ.

# Example 15.6

The stock price 6 months from the expiration of an option is $42, the exercise price of the option is $40, the risk-free interest rate is 10% per annum, and the volatility is $2 0 \%$ per annum. This means that $S_{0}=42, K=40, r=0.1, \sigma=0.2, T=0.5,$

$$
d_{1}=\frac{\ln(42/40)+(0.1+0.2^{2}/2)\times0.5}{0.2\sqrt{0.5}}=0.7693
$$

$$
d_{2}=\frac{\ln(42/40)+(0.1-0.2^{2}/2)\times0.5}{0.2\sqrt{0.5}}=0.6278
$$

and

0:2 ffiffiffiffiffiffi  
0:2 ffiffiffiffiffiffi

$$
K e ^ { - r T } = 4 0 e ^ { - 0 . 0 5 } = 3 8 . 0 4 9
$$
<!-- page 362 -->

Hence, if the option is a European call, its value c is given by

$$
c = 4 2 N ( 0 . 7 6 9 3 ) - 3 8 . 0 4 9 N ( 0 . 6 2 7 8 )
$$

If the option is a European put, its value $p$ is given by

$$
p = 3 8 . 0 4 9 N ( - 0 . 6 2 7 8 ) - 4 2 N ( - 0 . 7 6 9 3 )
$$

Using the NORMSDIST function in Excel gives

$$
N ( 0 . 7 6 9 3 ) = 0 . 7 7 9 1 , \qquad N ( - 0 . 7 6 9 3 ) = 0 . 2 2 0 9
$$

$$
N ( 0 . 6 2 7 8 ) = 0 . 7 3 4 9 , \qquad N ( - 0 . 6 2 7 8 ) = 0 . 2 6 5 1
$$

so that

$$
c = 4 . 7 6 , \qquad p = 0 . 8 1
$$

Ignoring the time value of money, the stock price has to rise by $2.76 for the purchaser of the call to break even. Similarly, the stock price has to fall by $2.81 for the purchaser of the put to break even.

# 15.10 WARRANTS AND EMPLOYEE STOCK OPTIONS

The exercise of a regular call option on a company has no effect on the number of the company’s shares outstanding. If the writer of the option does not own the company’s shares, he or she must buy them in the market in the usual way and then sell them to the option holder for the strike price. As explained in Chapter 10, warrants and employee stock options are different from regular call options in that exercise leads to the company issuing more shares and then selling them to the option holder for the strike price. As the strike price is less than the market price, this dilutes the interest of the existing shareholders.

How should potential dilution affect the way we value outstanding warrants and employee stock options? The answer is that it should not! Assuming markets are efficient the stock price will reflect potential dilution from all outstanding warrants and employee stock options. This is explained in Business Snapshot 15.3.7

Consider next the situation a company is in when it is contemplating a new issue of warrants (or employee stock options). We suppose that the company is interested in calculating the cost of the issue assuming that there are no compensating benefits. We assume that the company has N shares worth $S _ { 0 }$ each and the number of new options contemplated is $M ,$ with each option giving the holder the right to buy one share for K. The value of the company today is $N S _ { 0 } .$ . This value does not change as a result of the warrant issue. Suppose that without the warrant issue the share price will be $S _ { T }$ at the warrant’s maturity. This means that (with or without the warrant issue) the total value of the equity and the warrants at time $T$ will $N S _ { T }$ . If the warrants are exercised, there is a cash inflow from the strike price increasing this to $N S _ { T } + M K$ . This value is distributed
<!-- page 363 -->

# Business Snapshot 15.3 Warrants, Employee Stock Options, and Dilution

Consider a company with 100,000 shares each worth $50. It surprises the market with an announcement that it is granting 100,000 stock options to its employees with a strike price of $50. If the market sees little benefit to the shareholders from the employee stock options in the form of reduced salaries and more highly motivated managers, the stock price will decline immediately after the announcement of the employee stock options. If the stock price declines to $45, the dilution cost to the current shareholders is $5 per share or $500,000 in total.

Suppose that the company does well so that by the end of three years the share price is $100. Suppose further that all the options are exercised at this point. The payoff to the employees is $50 per option. It is tempting to argue that there will be further dilution in that 100,000 shares worth $100 per share are now merged with 100,000 shares for which only $50 is paid, so that (a) the share price reduces to $75 and (b) the payoff to the option holders is only $25 per option. However, this argument is flawed. The exercise of the options is anticipated by the market and already reflected in the share price. The payoff from each option exercised is $50.

This example illustrates the general point that when markets are efficient the impact of dilution from executive stock options or warrants is reflected in the stock price as soon as they are announced and does not need to be taken into account again when the options are valued.

among N þ M shares, so that the share price immediately after exercise becomes

$$
\frac { N S _ { T } + M K } { N + M }
$$

Therefore the payoff to an option holder if the option is exercised is

$$
\frac { N S _ { T } + M K } { N + M } - K
$$

or

$$
\frac { N } { N + M } ( S _ { T } - K )
$$

This shows that the value of each option is the value of

$$
\frac { N } { N + M }
$$

regular call options on the company’s stock. Therefore the total cost of the options is M times this. Since we are assuming that there are no benefits to the company from the warrant issue, the total value of the company’s equity will decline by the total cost of the options as soon as the decision to issue the warrants becomes generally known. This means that the reduction in the stock price is

$$
\frac { M } { N + M }
$$

times the value of a regular call option with strike price K and maturity T.
<!-- page 364 -->

# Example 15.7

A company with 1 million shares worth $40 each is considering issuing 200,000 warrants each giving the holder the right to buy one share with a strike price of $60 in 5 years. It wants to know the cost of this. The interest rate is 3% per annum, and the volatility is 30% per annum. The company pays no dividends. From equation (15.20), the value of a 5-year European call option on the stock is $7.04. In this case, $N = 1 { , } 0 0 0 { , } 0 0 0$ and M ¼ 200,000, so that the value of each warrant is

$$
\frac{1{,}000{,}000}{1{,}000{,}000+200{,}000}\times7.04=5.87
$$

or $5.87. The total cost of the warrant issue is $^ { 2 0 0 , 0 0 0 } \times 5 . 8 7 = \$ 1 . 1 7$ million. Assuming the market perceives no benefits from the warrant issue, we expect the stock price to decline by $1.17 to $38.83.

# 15.11 IMPLIED VOLATILITIES

The one parameter in the Black–Scholes–Merton pricing formulas that cannot be directly observed is the volatility of the stock price. In Section 15.4, we discussed how this can be estimated from a history of the stock price. In practice, traders usually work with what are known as implied volatilities. These are the volatilities implied by option prices observed in the market.8

To illustrate how implied volatilities are calculated, suppose that the value of a European call option on a non-dividend-paying stock is 1.875 when $S _ { 0 } = 2 1 , \; K = 2 0 ,$ , $r = 0 . 1$ , and $T = 0 . 2 5$ . The implied volatility is the value of $\sigma$ that, when substituted into equation (15.20), gives $c = 1 . 8 7 5 .$ Unfortunately, it is not possible to invert equation (15.20) so that $\sigma$ is expressed as a function of $S _ { 0 } , \; K , \; r , \; T ,$ , and $c .$ However, an iterative search procedure can be used to find the implied $\sigma .$ For example, we can start by trying $\sigma = 0 . 2 0$ . This gives a value of $c$ equal to 1.76, which is too low. Because c is an increasing function of $[ \sigma ,$ , a higher value of σ is required. We can next try a value of 0.30 for $\sigma .$ This gives a value of $c$ equal to 2.10, which is too high and means that σ must lie between 0.20 and 0.30. Next, a value of 0.25 can be tried for σ. This also proves to be too high, showing that $\sigma$ lies between 0.20 and 0.25. Proceeding in this way, we can halve the range for σ at each iteration and the correct value of σ can be calculated to any required accuracy.9 In this example, the implied volatility is 0.235, or 23.5%, per annum. A similar procedure can be used in conjunction with binomial trees to find implied volatilities for American options.

Implied volatilities are used to monitor the market’s opinion about the volatility of a particular stock. Whereas historical volatilities (see Section 15.4) are backward looking, implied volatilities are forward looking. Traders often quote the implied volatility of an option rather than its price. This is convenient because the implied volatility tends to be less variable than the option price. As will be explained in Chapter 20, the implied
<!-- page 365 -->

Figure 15.4 The VIX index, January 2004 to June 2013.

![](../images/d51a4c0646e3ef57d9a0e7cf5a7b6debfdb49d671b777ef937262e70521bcbe8.png)

volatilities of actively traded options are used by traders to estimate appropriate implied volatilities for other options.

# The VIX Index

The CBOE publishes indices of implied volatility. The most popular index, the SPX VIX, is an index of the implied volatility of 30-day options on the S&P 500 calculated from a wide range of calls and puts.10 It is sometimes referred to as the ‘‘fear factor.’’ An index value of 15 indicates that the implied volatility of 30-day options on the S&P 500 is estimated as 15%. Information on the way the index is calculated is in Section 26.15. Trading in futures on the VIX started in 2004 and trading in options on the VIX started in 2006. One contract is on 1,000 times the index.

# Example 15.8

Suppose that a trader buys an April futures contract on the VIX when the futures price is 18.5 (corresponding to a 30-day S&P 500 volatility of 18.5%) and closes out the contract when the futures price is 19.3 (corresponding to an S&P 500 volatility of 19.3%). The trader makes a gain of $800.

A trade involving futures or options on the S&P 500 is a bet on both the future level of the S&P 500 and the volatility of the S&P 500. By contrast, a futures or options contract on the VIX is a bet only on volatility. Figure 15.4 shows the VIX index between January 2004 and June 2013. Between 2004 and mid-2007 it tended to stay between 10 and 20. It reached 30 during the second half of 2007 and a record 80 in October and November 2008 after Lehman’s bankruptcy. By early 2010, it had declined to a more normal levels, but it spiked again in May 2010 and the second half of 2011 because of stresses and uncertainties in financial markets.
<!-- page 366 -->

# 15.12 DIVIDENDS

Up to now, we have assumed that the stock on which the option is written pays no dividends. In this section, we modify the Black–Scholes–Merton model to take account of dividends. We assume that the amount and timing of the dividends during the life of an option can be predicted with certainty. When options last for relatively short periods of time, this assumption is not too unreasonable. (For long-life options it is usual to assume that the dividend yield rather the dollar dividend payments are known. Options can then be valued as will be described in the Chapter 17.) The date on which the dividend is paid should be assumed to be the ex-dividend date. On this date the stock price declines by the amount of the dividend.11

# European Options

European options can be analyzed by assuming that the stock price is the sum of two components: a riskless component that corresponds to the known dividends during the life of the option and a risky component. The riskless component, at any given time, is the present value of all the dividends during the life of the option discounted from the ex-dividend dates to the present at the risk-free rate. By the time the option matures, the dividends will have been paid and the riskless component will no longer exist. The Black–Scholes–Merton formula is therefore correct if $S _ { 0 }$ is equal to the risky component of the stock price and $\sigma$ is the volatility of the process followed by the risky component.12

Operationally, this means that the Black–Scholes–Merton formulas can be used provided that the stock price is reduced by the present value of all the dividends during the life of the option, the discounting being done from the ex-dividend dates at the riskfree rate. As already mentioned, a dividend is counted as being during the life of the option only if its ex-dividend date occurs during the life of the option.

# Example 15.9

Consider a European call option on a stock when there are ex-dividend dates in two months and five months. The dividend on each ex-dividend date is expected to be $0.50. The current share price is $40, the exercise price is $40, the stock price volatility is 30% per annum, the risk-free rate of interest is 9% per annum, and the time to maturity is six months. The present value of the dividends is

$$
0.5e^{-0.09 \times 2 / 12} + 0.5e^{-0.09 \times 5 / 12} = 0.9742
$$

The option price can therefore be calculated from the Black–Scholes–Merton
<!-- page 367 -->

formula, with $S _ { 0 } = 4 0 - 0 . 9 7 4 2 = 3 9 . 0 2 5 8 , \quad K = 4 0 , \quad r = 0 . 0 9 , \quad \sigma = 0 . 3 ,$ and $T = 0 . 5 ;$

$$
d_{1}=\frac{\ln(39.0258/40)+(0.09+0.3^{2}/2)\times0.5}{0.3\sqrt{0.5}}=0.2020
$$

0:3 ffiffiffiffiffiffi  
0:3 ffiffiffiffiffiffi

$$
d_{2}=\frac{\ln(39.0258/40)+(0.09-0.3^{2}/2)\times0.5}{0.3\sqrt{0.5}}=-0.0102
$$

Using the NORMSDIST function in Excel gives

$$
N ( d _ { 1 } ) = 0 . 5 8 0 0 , \quad N ( d _ { 2 } ) = 0 . 4 9 5 9
$$

and, from equation (15.20), the call price is

$$
39.0258 \times 0.5800 - 40e^{-0.09 \times 0.5} \times 0.4959 = 3.67
$$

or $3.67.

Some researchers have criticized the approach just described for calculating the value of a European option on a dividend-paying stock. They argue that volatility should be applied to the stock price, not to the stock price less the present value of dividends. A number of different numerical procedures have been suggested for doing this.13 When volatility is calculated from historical data, it might make sense to use one of these procedures. However, in practice the volatility used to price an option is nearly always implied from the prices of other options using procedures we will outline in Chapter 20. If an analyst uses the same model for both implying and applying volatilities, the resulting prices should be accurate and not highly model dependent. Another important point is that in practice, as will be explained in Chapter 18, practitioners usually value a European option in terms of the forward price of the underlying asset. This avoids the need to estimate explicitly the income that is expected from the asset. The volatility of the forward stock price is the same as the volatility of the stock price minus the present value of dividends.

The model we have proposed where the stock price is divided into two components is internally consistent and widely used in practice. We will use the same model when valuing American options in Chapter 21.

# American Call Options

Consider next American call options. Chapter 11 showed that in the absence of dividends American options should never be exercised early. An extension to the argument shows that, when there are dividends, it can only be optimal to exercise at a time immediately before the stock goes ex-dividend. We assume that n ex-dividend dates are anticipated and that they are at times $t _ { 1 } , \; t _ { 2 } , \ldots , \; t _ { n } ,$ , with $t _ { 1 } < t _ { 2 } < \cdots < t _ { n } .$ The dividends corresponding to these times will be denoted by $D _ { 1 } , ~ D _ { 2 } , \ldots , ~ D _ { n } ,$ , respectively.

We start by considering the possibility of early exercise just prior to the final ex-dividend date (i.e., at time $t _ { n } )$ . If the option is exercised at time $t _ { n } ,$ the investor receives

$$
S ( t _ { n } ) - K
$$
<!-- page 368 -->

where SðtÞ denotes the stock price at time t. If the option is not exercised, the stock price drops to $S ( t _ { n } ) - D _ { n }$ . As shown by equation (11.4), the value of the option is then greater than

$$
S ( t _ { n } ) - D _ { n } - K e ^ { - r ( T - t _ { n } ) }
$$

It follows that, if

$$
S ( t _ { n } ) - D _ { n } - K e ^ { - r ( T - t _ { n } ) } \geqslant S ( t _ { n } ) - K
$$

that is,

$$
D _ { n } \leqslant K \big [ 1 - e ^ { - r ( T - t _ { n } ) } \big ]
$$

it cannot be optimal to exercise at time $t _ { n } .$ On the other hand, if

$$
D _ { n } > K \big [ 1 - e ^ { - r ( T - t _ { n } ) } \big ]
$$

 ð15:24Þ  ð15:25Þ

for any reasonable assumption about the stochastic process followed by the stock price, it can be shown that it is always optimal to exercise at time $t _ { n }$ for a sufficiently high value of $S ( t _ { n } )$ . The inequality in (15.25) will tend to be satisfied when the final exdividend date is fairly close to the maturity of the option (i.e., $T - t _ { n }$ is small) and the dividend is large.

Consider next time $t _ { n - 1 }$ , the penultimate ex-dividend date. If the option is exercised immediately prior to time $t _ { n - 1 } ,$ , the investor receives $S ( t _ { n - 1 } ) - K .$ . If the option is not exercised at time $t _ { n - 1 } ,$ , the stock price drops to $S ( t _ { n - 1 } ) - D _ { n - 1 }$ and the earliest subsequent time at which exercise could take place is $t _ { n } .$ . Hence, from equation (11.4), a lower bound to the option price if it is not exercised at time $t _ { n - 1 }$ is

$$
S ( t _ { n - 1 } ) - D _ { n - 1 } - K e ^ { - r ( t _ { n } - t _ { n - 1 } ) }
$$

It follows that if

$$
S ( t _ { n - 1 } ) - D _ { n - 1 } - K e ^ { - r ( t _ { n } - t _ { n - 1 } ) } \geqslant S ( t _ { n - 1 } ) - K
$$

or

$$
D _ { n - 1 } \leqslant K \big [ 1 - e ^ { - r ( t _ { n } - t _ { n - 1 } ) } \big ]
$$

it is not optimal to exercise immediately prior to time $t _ { n - 1 }$ . Similarly, for any $i < n ,$ if

$$
D_{i} \leqslant K\left[1 - e^{-r(t_{i+1}-t_{i})}\right]\tag{ð15:26Þ}
$$

it is not optimal to exercise immediately prior to time $t _ { i } .$

The inequality in (15.26) is approximately equivalent to

$$
D_{i} \leqslant K r(t_{i+1} - t_{i})
$$

Assuming that K is fairly close to the current stock price, this inequality is satisfied when the dividend yield on the stock is less than the risk-free rate of interest. This is often the case.

We can conclude from this analysis that, in many circumstances, the most likely time for the early exercise of an American call is immediately before the final exdividend date, $t _ { n } .$ Furthermore, if inequality (15.26) holds for $i = 1 , 2 , \ldots , n - 1$ and inequality (15.24) holds, we can be certain that early exercise is never optimal, and the American option can be treated as a European option.
<!-- page 369 -->

# Black’s Approximation

Black suggests an approximate procedure for taking account of early exercise in call options.14 This involves calculating, as described earlier in this section, the prices of European options that mature at times T and $t _ { n } ,$ and then setting the American price equal to the greater of the two.15 This is an approximation because it in effect assumes the option holder has to decide at time zero whether the option will be exercised at time $T$ or $t _ { n } .$ .

# SUMMARY

We started this chapter by examining the properties of the process for stock prices introduced in Chapter 14. The process implies that the price of a stock at some future time, given its price today, is lognormal. It also implies that the continuously compounded return from the stock in a period of time is normally distributed. Our uncertainty about future stock prices increases as we look further ahead. The standard deviation of the logarithm of the stock price is proportional to the square root of how far ahead we are looking.

To estimate the volatility σ of a stock price empirically, the stock price is observed at fixed intervals of time (e.g., every day, every week, or every month). For each time period, the natural logarithm of the ratio of the stock price at the end of the time period to the stock price at the beginning of the time period is calculated. The volatility is estimated as the standard deviation of these numbers divided by the square root of the length of the time period in years. Usually, days when the exchanges are closed are ignored in measuring time for the purposes of volatility calculations.

The differential equation for the price of any derivative dependent on a stock can be obtained by creating a riskless portfolio of the derivative and the stock. Because the derivative’s price and the stock price both depend on the same underlying source of uncertainty, this can always be done. The portfolio that is created remains riskless for only a very short period of time. However, the return on a riskless porfolio must always be the risk-free interest rate if there are to be no arbitrage opportunities.

The expected return on the stock does not enter into the Black–Scholes–Merton differential equation. This leads to an extremely useful result known as risk-neutral valuation. This result states that when valuing a derivative dependent on a stock price, we can assume that the world is risk neutral. This means that we can assume that the expected return from the stock is the risk-free interest rate, and then discount expected payoffs at the risk-free interest rate. The Black–Scholes–Merton equations for European call and put options can be derived by either solving their differential equation or by using risk-neutral valuation.

An implied volatility is the volatility that, when used in conjunction with the Black–
<!-- page 370 -->

Scholes–Merton option pricing formula, gives the market price of the option. Traders monitor implied volatilities. They often quote the implied volatility of an option rather than its price. They have developed procedures for using the volatilities implied by the prices of actively traded options to estimate volatilities for other options.

The Black–Scholes–Merton results can be extended to cover European call and put options on dividend-paying stocks. The procedure is to use the Black–Scholes–Merton formula with the stock price reduced by the present value of the dividends anticipated during the life of the option, and the volatility equal to the volatility of the stock price net of the present value of these dividends.

In theory, it can be optimal to exercise American call options immediately before any ex-dividend date. In practice, it is often only necessary to consider the final ex-dividend date. Fischer Black has suggested an approximation. This involves setting the American call option price equal to the greater of two European call option prices. The first European call option expires at the same time as the American call option; the second expires immediately prior to the final ex-dividend date.

# FURTHER READING

# On the Distribution of Stock Price Changes

Blattberg, R., and N. Gonedes, ‘‘A Comparison of the Stable and Student Distributions as Statistical Models for Stock Prices,’’ Journal of Business, 47 (April 1974): 244–80.

Fama, E. F., ‘‘The Behavior of Stock Market Prices,’’ Journal of Business, 38 (January 1965): 34–105.

Kon, S. J., ‘‘Models of Stock Returns—A Comparison,’’ Journal of Finance, 39 (March 1984): 147–65.

Richardson, M., and T. Smith, ‘‘A Test for Multivariate Normality in Stock Returns,’’ Journal of Business, 66 (1993): 295–321.

# On the Black–Scholes–Merton Analysis

Black, F. ‘‘Fact and Fantasy in the Use of Options and Corporate Liabilities,’’ Financial Analysts Journal, 31 (July/August 1975): 36–41, 61–72.

Black, F. ‘‘How We Came Up with the Option Pricing Formula,’’ Journal of Portfolio Management, 15, 2 (1989): 4–8.

Black, F., and M. Scholes, ‘‘The Pricing of Options and Corporate Liabilities,’’ Journal of Political Economy, 81 (May/June 1973): 637–59.

Merton, R. C., ‘‘Theory of Rational Option Pricing,’’ Bell Journal of Economics and Management Science, 4 (Spring 1973): 141–83.

# On Risk-Neutral Valuation

Cox, J. C., and S. A. Ross, ‘‘The Valuation of Options for Alternative Stochastic Processes,’’ Journal of Financial Economics, 3 (1976): 145–66.

Smith, C. W., ‘‘Option Pricing: A Review,’’ Journal of Financial Economics, 3 (1976): 3–54.

# On the Causes of Volatility

Fama, E. F. ‘‘The Behavior of StockMarket Prices.’’ Journal of Business, 38 (January 1965): 34–105.

French, K. R. ‘‘Stock Returns and the Weekend Effect.’’ Journal of Financial Economics,8 (March 1980): 55–69.

French, K. R., and R. Roll ‘‘Stock Return Variances: The Arrival of Information and the Reaction of Traders.’’ Journal of Financial Economics, 17 (September 1986): 5–26.

Roll R. ‘‘Orange Juice and Weather,’’ American Economic Review, 74, 5 (December 1984): 861–80.
<!-- page 371 -->

# Practice Questions (Answers in Solutions Manual)

15.1. What does the Black–Scholes–Merton stock option pricing model assume about the probability distribution of the stock price in one year? What does it assume about the probability distribution of the continuously compounded rate of return on the stock during the year?

15.2. The volatility of a stock price is 30% per annum. What is the standard deviation of the percentage price change in one trading day?

15.3. Explain the principle of risk-neutral valuation.

15.4. Calculate the price of a 3-month European put option on a non-dividend-paying stock with a strike price of $50 when the current stock price is $50, the risk-free interest rate is 10% per annum, and the volatility is 30% per annum.

15.5. What difference does it make to your calculations in Problem 15.4 if a dividend of $1.50 is expected in 2 months?

15.6. What is implied volatility ? How can it be calculated?

15.7. A stock price is currently $40. Assume that the expected return from the stock is 15% and that its volatility is 25%. What is the probability distribution for the rate of return (with continuous compounding) earned over a 2-year period?

15.8. A stock price follows geometric Brownian motion with an expected return of $1 6 \%$ and a volatility of 35%. The current price is $38.

(a) What is the probability that a European call option on the stock with an exercise price of $40 and a maturity date in 6 months will be exercised?

(b) What is the probability that a European put option on the stock with the same exercise price and maturity will be exercised?

15.9. Using the notation in this chapter, prove that a 95% confidence interval for 2TTp2TTp $S _ { T }$ is between and .

15.10. A portfolio manager announces that the average of the returns realized in each year of the last 10 years is 20% per annum. In what respect is this statement misleading?

15.11. Assume that a non-dividend-paying stock has an expected return of $\mu$ and a volatility of σ. An innovative financial institution has just announced that it will trade a security that pays off a dollar amount equal to ln $S _ { T }$ at time $T ,$ , where $S _ { T }$ denotes the value of the stock price at time $T .$

(a) Use risk-neutral valuation to calculate the price of the security at time t in terms of the stock price, S, at time t.

(b) Confirm that your price satisfies the differential equation (15.16).

15.12. Consider a derivative that pays off S nT at time T, where $S _ { T }$ is the stock price at that time. When the stock pays no dividends and its price follows geometric Brownian motion, it can be shown that its price at time $t \; ( t \leqslant T )$ has the form $\left[ h ( t , T ) S ^ { n } \right.$ , where S is the stock price at time t and h is a function only of t and T.

(a) By substituting into the Black–Scholes–Merton partial differential equation, derive an ordinary differential equation satisfied by hðt; TÞ.

(b) What is the boundary condition for the differential equation for hðt; TÞ?

(c) Show that $h ( t , T ) = e ^ { [ 0 . 5 \sigma ^ { 2 } n ( n - 1 ) + r ( n - 1 ) ] ( T - t ) }$ , where r is the risk-free interest rate and σ is the stock price volatility.
<!-- page 372 -->

15.13. What is the price of a European call option on a non-dividend-paying stock when the stock price is $52, the strike price is $50, the risk-free interest rate is 12% per annum, the volatility is 30% per annum, and the time to maturity is 3 months?

15.14. What is the price of a European put option on a non-dividend-paying stock when the stock price is $69, the strike price is $70, the risk-free interest rate is 5% per annum, the volatility is 35% per annum, and the time to maturity is 6 months?

15.15. Consider an American call option on a stock. The stock price is $70, the time to maturity is 8 months, the risk-free rate of interest is 10% per annum, the exercise price is $65, and the volatility is 32%. A dividend of $1 is expected after 3 months and again after 6 months. Show that it can never be optimal to exercise the option on either of the two dividend dates. Use DerivaGem to calculate the price of the option.

15.16. A call option on a non-dividend-paying stock has a market price of $21. The stock price 2 is $15, the exercise price is $13, the time to maturity is 3 months, and the risk-free interest rate is 5% per annum. What is the implied volatility?

15.17. With the notation used in this chapter:

(a) What is $N ^ { \prime } ( x ) ?$

(b) Show that $\widetilde { S N } ^ { \prime } ( d _ { 1 } ) = K e ^ { - r ( T - t ) } N ^ { \prime } ( d _ { 2 } )$ , where S is the stock price at time t and

$$
d_{1}=\frac{\ln(S / K)+(r+\sigma^{2} / 2)(T-t)}{\sigma \sqrt{T-t}}, \quad d_{2}=\frac{\ln(S / K)+(r-\sigma^{2} / 2)(T-t)}{\sigma \sqrt{T-t}}
$$

(c) Calculate $\partial d _ { 1 } / \partial S$ and $\partial d _ { 2 } / \partial S$ .

(d) Show that when $c = \bar { S N ( d _ { 1 } ) } - K e ^ { - r ( T - t ) } N ( d _ { 2 } )$ , it follows that

 ffiffiffiffiffiffiffiffiffiffiffi 2 ffiffiffiffiffiffiffiffiffiffiffi

$$
\cfrac { \partial c } { \partial t } = - r K e ^ { - r ( T - t ) } N ( d _ { 2 } ) - S N ^ { \prime } ( d _ { 1 } ) \cfrac { \sigma } { 2 \sqrt { T - t } }
$$

where c is the price of a call option on a non-dividend-paying stock.

(e) Show that $\partial c / \partial S = N ( d _ { 1 } ) .$ .

(f ) Show that c satisfies the Black–Scholes–Merton differential equation.

(g) Show that c satisfies the boundary condition for a European call option, i.e., that $c = \operatorname* { m a x } ( S - K ,   0 )$ as $t \rightarrow T$ .

15.18. Show that the Black–Scholes–Merton formulas for call and put options satisfy put–call parity.

15.19. A stock price is currently $50 and the risk-free interest rate is 5%. Use the DerivaGem software to translate the following table of European call options on the stock into a table of implied volatilities, assuming no dividends. Are the option prices consistent with the assumptions underlying Black–Scholes–Merton?

<table><tr><td></td><td colspan="3">Maturity (months)</td></tr><tr><td>Strike price ($)</td><td>3</td><td>6</td><td>12</td></tr><tr><td>45</td><td>7.0</td><td>8.3</td><td>10.5</td></tr><tr><td>50</td><td>3.7</td><td>5.2</td><td>7.5</td></tr><tr><td>55</td><td>1.6</td><td>2.9</td><td>5.1</td></tr></table>

15.20. Explain carefully why Black’s approach to evaluating an American call option on a dividend-paying stock may give an approximate answer even when only one dividend is anticipated. Does the answer given by Black’s approach understate or overstate the true option value? Explain your answer.
<!-- page 373 -->

15.21. Consider an American call option on a stock. The stock price is $50, the time to maturity is 15 months, the risk-free rate of interest is 8% per annum, the exercise price is $55, and the volatility is 25%. Dividends of $1.50 are expected in 4 months and 10 months. Show that it can never be optimal to exercise the option on either of the two dividend dates. Calculate the price of the option.

15.22. Show that the probability that a European call option will be exercised in a risk-neutral world is, with the notation introduced in this chapter, $N ( d _ { 2 } )$ . What is an expression for the value of a derivative that pays off $100 if the price of a stock at time T is greater than K ?

15.23. Use the result in equation (15.17) to determine the value of a perpetual American put option on a non-dividend-paying stock with strike price K if it is exercised when the stock price equals H where $\begin{array} { r } { \tilde { \dot { H } } < \tilde { K } . } \end{array}$ . Assume that the current stock price S is greater than H. What is the value of H that maximizes the option value? Deduce the value of a perpetual American put with strike price K.

15.24. A company has an issue of executive stock options outstanding. Should dilution be taken into account when the options are valued? Explain your answer.

15.25. A company’s stock price is $50 and 10 million shares are outstanding. The company is considering giving its employees 3 million at-the-money 5-year call options. Option exercises will be handled by issuing more shares. The stock price volatility is 25%, the 5-year risk-free rate is 5%, and the company does not pay dividends. Estimate the cost to the company of the employee stock option issue.

# Further Questions

15.26. If the volatility of a stock is 18% per annum, estimate the standard deviation of the percentage price change in (a) 1 day, (b) 1 week, and (c) 1 month.

15.27. A stock price is currently $50. Assume that the expected return from the stock is 18% and its volatility is 30%. What is the probability distribution for the stock price in 2 years? Calculate the mean and standard deviation of the distribution. Determine the 95% confidence interval.

15.28. Suppose that observations on a stock price (in dollars) at the end of each of 15 consecutive weeks are as follows: 30:2; 32:0; 31:1; 30:1; 30:2; 30:3; 30:6; 33:0; 32:9; 33:0; 33:5; 33:5; 33:7; 33:5; 33:2 Estimate the stock price volatility. What is the standard error of your estimate?

15.29. A financial institution plans to offer a security that pays off a dollar amount equal to $S _ { T } ^ { 2 }$ at time $T ,$ where $S _ { T }$ is the price at time T of a stock that pays no dividends.

(a) Use risk-neutral valuation to calculate the price of the security at time t in terms of the stock price S at time t. (Hint: The expected value of $S _ { T } ^ { 2 }$ can be calculated from the mean and variance of $S _ { T }$ given in Section 15.1.)

(b) Confirm that your price satisfies the differential equation (15.16).

15.30. Consider an option on a non-dividend-paying stock when the stock price is $30, the exercise price is $29, the risk-free interest rate is 5%, the volatility is 25% per annum, and the time to maturity is 4 months.

(a) What is the price of the option if it is a European call?

(b) What is the price of the option if it is an American call?
<!-- page 374 -->

(c) What is the price of the option if it is a European put?

(d) Verify that put–call parity holds.

15.31. Assume that the stock in Problem 15.30 is due to go ex-dividend in $1 { \frac { 1 } { 2 } }$ months. The expected dividend is 50 cents.

(a) What is the price of the option if it is a European call?

(b) What is the price of the option if it is a European put?

(c) If the option is an American call, are there any circumstances under which it will be exercised early?

15.32. Consider an American call option when the stock price is $18, the exercise price is $20, the time to maturity is 6 months, the volatility is 30% per annum, and the risk-free interest rate is 10% per annum. Two equal dividends are expected during the life of the option with ex-dividend dates at the end of 2 months and 5 months. Assume the dividends are 40 cents. Use Black’s approximation and the DerivaGem software to value the option. How high can the dividends be without the American option being worth more than the corresponding European option?
<!-- page 375 -->

# APPENDIX

# PROOF OF THE BLACK–SCHOLES–MERTON FORMULA USING RISK-NEUTRAL VALUATION

We will prove the Black–Scholes result by first proving another key result that will also be useful in future chapters.

# Key Result

If V is lognormally distributed and the standard deviation of ln V is $w ,$ then

$$
E [ \operatorname* { m a x } ( V - K , 0 ) ] = E ( V ) N ( d _ { 1 } ) - K N ( d _ { 2 } )\tag{15A:1Þ}
$$

where

$$
\begin{aligned}d_{1} &= \frac{\ln[E(V)/K] + w^{2}/2}{w}, \\d_{2} &= \frac{\ln[E(V)/K] - w^{2}/2}{w}.\end{aligned}
$$

and $E$ denotes the expected value.

# Proof of Key Result

Define $g ( V )$ as the probability density function of V. It follows that

$$
E [ \operatorname* { m a x } ( V - K , 0 ) ] = \int _ { K } ^ { \infty } ( V - K ) g ( V )   d V .\tag{ð15A:2Þ}
$$

The variable ln $V$ is normally distributed with standard deviation w. From the properties of the lognormal distribution, the mean of ln $V$ is $m ,$ , where16

$$
m = \ln [ E ( V ) ] - w ^ { 2 } / 2\tag{ð15A:3Þ}
$$

Define a new variable

$$
\mathcal { Q } = \frac { \ln V - m } { w }\tag{ð15A:4Þ}
$$

This variable is normally distributed with a mean of zero and a standard deviation of 1.0. Denote the density function for $Q$ by hðQÞ so that

$$
h ( Q ) = \frac { 1 } { \sqrt { 2 \pi } } e ^ { - Q ^ { 2 } / 2 }
$$

ffiffiffiffiffi

Using equation (15A.4) to convert the expression on the right-hand side of equation (15A.2) from an integral over V to an integral over $Q ,$ we get

$$
E [ \operatorname* { m a x } ( V - K , 0 ) ] = \int _ { ( \ln K - m ) / w } ^ { \infty } ( e ^ { Q w + m } - K )   h ( Q )   d Q .
$$

or

$$
E [ \operatorname* { m a x } ( V - K ,   0 ) ] = \int _ { ( \ln K - m ) / w } ^ { \infty } e ^ { Q w + m } h ( Q ) d Q - K \int _ { ( \ln K - m ) / w } ^ { \infty } h ( Q ) d Q .\tag{ð15A:5Þ}
$$
<!-- page 376 -->

Now

$$
\begin{align*}e^{Qw+m}h(Q) = & \frac{1}{\sqrt{2\pi}}e^{(-Q^2+2Qw+2m)/2} = \frac{1}{\sqrt{2\pi}}e^{[-(Q-w)^2+2m+w^2]/2} \\= & \frac{e^{m+w^2/2}}{\sqrt{2\pi}}e^{[-(Q-w)^2]/2} = e^{m+w^2/2}h(Q-w)\end{align*}
$$

This means that equation (15A.5) becomes

$$
E [ \operatorname* { m a x } ( V - K ,   0 ) ] = e ^ { m + w ^ { 2 } / 2 } \int _ { ( \ln K - m ) / w } ^ { \infty } h ( Q - w ) d Q - K \int _ { ( \ln K - m ) / w } ^ { \infty } h ( Q ) d Q .\tag{ð15A:6Þ}
$$

If we define $N ( x )$ as the probability that a variable with a mean of zero and a standard deviation of 1.0 is less than $x ,$ the first integral in equation (15A.6) is

$$
1 - N [ ( \ln K - m ) / w - w ] = N [ ( - \ln K + m ) / w + w ]
$$

Substituting for m from equation (15A.3) leads to

$$
N \bigg ( \frac { \ln [ E ( V ) / K ] + w ^ { 2 } / 2 } { w } \bigg ) = N ( d _ { 1 } ) .
$$

Similarly the second integral in equation (15A.6) is $N ( d _ { 2 } )$ . Equation (15A.6), therefore, becomes

$$
E [ \operatorname* { m a x } ( V - K , 0 ) ] = e ^ { m + w ^ { 2 } / 2 } N ( d _ { 1 } ) - K N ( d _ { 2 } )
$$

Substituting for $m$ from equation (15A.3) gives the key result.

# The Black–Scholes–Merton Result

We now consider a call option on a non-dividend-paying stock maturing at time $T .$ The strike price is $K ,$ the risk-free rate is $r _ { \ast }$ the current stock price is $S _ { 0 } ,$ and the volatility is $\sigma .$ As shown in equation (15.22), the call price $c$ is given by

15A:7Þ

$$
c = e ^ { - r T } \hat { E } [ \operatorname* { m a x } ( S _ { T } - K ,   0 ) ]
$$

where $S _ { T }$ is the stock price at time $T$ and $\hat { E }$ denotes the expectation in a risk-neutral world. Under the stochastic process assumed by Black–Scholes–Merton, $S _ { T }$ is lognormal. Also, from equations (15.3) and (15.4), $\hat { E } ( S _ { T } ) = S _ { 0 } e ^ { r T }$ and the standard deviation of ln $S _ { T }$ is $\sigma { \sqrt { T } }$ .

$$
c = e ^ { - r T } [ S _ { 0 } e ^ { r T } N ( d _ { 1 } ) - K N ( d _ { 2 } ) ] = S _ { 0 } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )
$$

where

$$
d_{1}=\frac{\ln[\hat{E}(S_{T})/K]+\sigma^{2}T/2}{\sigma\sqrt{T}}=\frac{\ln(S_{0}/K)+(r+\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

$$
d_{2}=\frac{\ln[\hat{E}(S_{T})/K]-\sigma^{2}T/2}{\sigma\sqrt{T}}=\frac{\ln(S_{0}/K)+(r-\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

This is the Black–Scholes–Merton result.
