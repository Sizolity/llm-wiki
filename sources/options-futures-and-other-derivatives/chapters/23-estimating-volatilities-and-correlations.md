<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 544-566 | Chapter 23. Estimating volatilities and correlations -->

<!-- page 544 -->

# Estimating Volatilities and Correlations

In this chapter we explain how historical data can be used to produce estimates of the current and future levels of volatilities and correlations. The chapter is relevant both to the calculation of value at risk using the model-building approach and to the valuation of derivatives. When calculating value at risk, we are most interested in the current levels of volatilities and correlations because we are assessing possible changes in the value of a portfolio over a very short period of time. When valuing derivatives, forecasts of volatilities and correlations over the whole life of the derivative are usually required.

The chapter considers models with imposing names such as exponentially weighted moving average (EWMA), autoregressive conditional heteroscedasticity (ARCH), and generalized autoregressive conditional heteroscedasticity (GARCH). The distinctive feature of the models is that they recognize that volatilities and correlations are not constant. During some periods, a particular volatility or correlation may be relatively low, whereas during other periods it may be relatively high. The models attempt to keep track of the variations in the volatility or correlation through time.

# 23.1 ESTIMATING VOLATILITY

Define $\sigma _ { n }$ as the volatility of a market variable on day n, as estimated at the end of day $n - 1$ . The square of the volatility, $\sigma _ { n } ^ { 2 } ,$ on day n is the variance rate. We described the standard approach to estimating $\sigma _ { n }$ from historical data in Section 15.4. Suppose that the value of the market variable at the end of day i is $S _ { i } .$ . The variable $u _ { i }$ is defined as the continuously compounded return during day i (between the end of day i 一 1 and the end of day i):

$$
u _ { i } = \ln \frac { S _ { i } } { S _ { i - 1 } }
$$

An unbiased estimate of the variance rate per day, $\sigma _ { n } ^ { 2 } ,$ using the most recent m observations on the $u _ { i }$ is

$$
\sigma_{n}^{2}=\frac{1}{m-1}\sum_{i=1}^{m}(u_{n-i}-\bar{u})^{2}\tag{ð23:1Þ}
$$
<!-- page 545 -->

where $\bar { u }$ is the mean of the $u _ { i } \mathbf { S } \mathbf { : }$

$$
\bar { u } = \frac { 1 } { m } \sum _ { i = 1 } ^ { m } u _ { n - i } .
$$

For the purposes of monitoring daily volatility, the formula in equation (23.1) is usually changed in a number of ways:

1. $u _ { i }$ is defined as the percentage change in the market variable between the end of day $i - 1$ and the end of day i, so that:1

$$
u _ { i } = \frac { S _ { i } - S _ { i - 1 } } { S _ { i - 1 } }\tag{ð23:2Þ}
$$

2. $\bar { u }$ is assumed to be $\mathtt { z e r o . } ^ { 2 }$

3. $m - 1$ is replaced by ${ m ^ { 3 } }$ 3

These three changes make very little difference to the estimates that are calculated, but they allow us to simplify the formula for the variance rate to

$$
\sigma _ { n } ^ { 2 } = \frac { 1 } { m } \sum _ { i = 1 } ^ { m } u _ { n - i } ^ { 2 } .\tag{ð23:3Þ}
$$

where $u _ { i }$ is given by equation (23.2).4

# Weighting Schemes

Equation (23.3) gives equal weight to $u _ { n - 1 } ^ { 2 } , u _ { n - 2 } ^ { 2 } , \ldots , u _ { n - m } ^ { 2 }$ . Our objective is to estimate the current level of volatility, $\sigma _ { n }$ . It therefore makes sense to give more weight to recent data. A model that does this is

$$
\sigma _ { n } ^ { 2 } = \sum _ { i = 1 } ^ { m } \alpha _ { i }   u _ { n - i } ^ { 2 } .\tag{ð23:4Þ}
$$

The variable $\alpha _ { i }$ is the amount of weight given to the observation i days ago. The α's are positive. $\mathrm { I f }$ we choose them so that $\alpha _ { i } < \alpha _ { j }$ when $i > j ,$ less weight is given to older observations. The weights must sum to unity, so that

$$
\sum _ { i = 1 } ^ { m } \alpha _ { i } = 1
$$
<!-- page 546 -->

An extension of the idea in equation (23.4) is to assume that there is a long-run average variance rate and that this should be given some weight. This leads to the model that takes the form

$$
\sigma _ { n } ^ { 2 } = \gamma V _ { L } + \sum _ { i = 1 } ^ { m } \alpha _ { i }   u _ { n - i } ^ { 2 } ,\tag{23.5}
$$

where $V _ { L }$ is the long-run variance rate and $\gamma$ is the weight assigned to $V _ { L }$ . Since the weights must sum to unity, we have

$$
\gamma + \sum _ { i = 1 } ^ { m } \alpha _ { i } = 1
$$

This is known as an $\mathrm { A R C H } ( m )$ model. It was first suggested by Engle.⁵ The estimate of the variance is based on a long-run average variance and m observations. The older an observation, the less weight it is given. Defining $\omega = \gamma V _ { L }$ , the model in equation (23.5) can be written

$$
\sigma _ { n } ^ { 2 } = \omega + \sum _ { i = 1 } ^ { m } \alpha _ { i }   u _ { n - i } ^ { 2 } ,\tag{23.6}
$$

In the next two sections we discuss two important approaches to monitoring volatility using the ideas in equations (23.4) and (23.5).

# 23.2 THE EXPONENTIALLY WEIGHTED MOVING AVERAGE MODEL

The exponentially weighted moving average (EWMA) model is a particular case of the model in equation (23.4) where the weights $\alpha _ { i }$ decrease exponentially as we move back through time. Specifically, $\alpha _ { i + 1 } = \lambda \alpha _ { i }$ , where $\lambda$ is a constant between 0 and 1.

It turns out that this weighting scheme leads to a particularly simple formula for updating volatility estimates. The formula is

$$
\sigma _ { n } ^ { 2 } = \lambda \sigma _ { n - 1 } ^ { 2 } + ( 1 - \lambda ) u _ { n - 1 } ^ { 2 }\tag{23.7}
$$

The estimate, $\sigma _ { n } ,$ of the volatility of a variable for day $^ { \prime } n$ (made at the end of day $n - 1 )$ is calculated from $\sigma _ { n - 1 }$ (the estimate that was made at the end of day $n - 2$ of the volatility for day $n - 1 )$ and $u _ { n - 1 }$ (the most recent daily percentage change in the variable).

To understand why equation (23.7) corresponds to weights that decrease exponentially, we substitute for $\sigma _ { n - 1 } ^ { 2 }$ to get

$$
\sigma _ { n } ^ { 2 } = \lambda [ \lambda \sigma _ { n - 2 } ^ { 2 } + ( 1 - \lambda ) u _ { n - 2 } ^ { 2 } ] + ( 1 - \lambda ) u _ { n - 1 } ^ { 2 }
$$

or

$$
\sigma _ { n } ^ { 2 } = ( 1 - \lambda ) ( u _ { n - 1 } ^ { 2 } + \lambda u _ { n - 2 } ^ { 2 } ) + \lambda ^ { 2 } \sigma _ { n - 2 } ^ { 2 }
$$

Substituting in a similar way for $\sigma _ { n - 2 } ^ { 2 }$ gives

$$
\sigma_{n}^{2}=(1-\lambda)(u_{n-1}^{2}+\lambda u_{n-2}^{2}+\lambda^{2}u_{n-3}^{2})+\lambda^{3}\sigma_{n-3}^{2}
$$
<!-- page 547 -->

Continuing in this way gives

$$
\sigma _ { n } ^ { 2 } = ( 1 - \lambda ) \sum _ { i = 1 } ^ { m } \lambda ^ { i - 1 } u _ { n - i } ^ { 2 } + \lambda ^ { m } \sigma _ { n - m } ^ { 2 }
$$

For large $m ,$ the term $\lambda ^ { m } \sigma _ { n - m } ^ { 2 }$ is sufficiently small to be ignored, so that equation (23.7) is the same as equation (23.4) with $\alpha _ { i } = \dot { ( 1 - \lambda ) } \lambda ^ { i - 1 }$ . The weights for the $u _ { i }$ decline at rate λ as we move back through time. Each weight is λ times the previous weight.

# Example 23.1

Suppose that λ is 0.90, the volatility estimated for a market variable for day $n - 1$ is $1 \%$ per day, and during day $n - 1$ the market variable increased by 2%. This means that $\sigma _ { n - 1 } ^ { 2 } = 0 . 0 1 ^ { 2 } \stackrel { \sigma } { = } 0 . 0 0 0 1$ and $u _ { n - 1 } ^ { 2 } = 0 . 0 2 ^ { 2 } = 0 . 0 0 0 4$ . Equation (23.7) gives

$$
\sigma_{n}^{2}=0.9 \times 0.0001+0.1 \times 0.0004=0.00013
$$

The estimate of the volatility, $\sigma _ { n } ,$ for day n is therefore $\sqrt{0.00013},$ orise $1 . 1 4 \% ,$ , per,the day. Note that the expected value of $\mid u _ { n - 1 } ^ { 2 }$ is $\sigma _ { n - 1 ; } ^ { 2 }$ , or 0.0001. In th xample realized value of ${ u _ { n - 1 } ^ { 2 } } ^ { \star }$ is greater than the expected value, and as a result our volatility estimate increases. If the realized value of $u _ { n - 1 } ^ { 2 }$ had been less than its expected value, our estimate of the volatility would have decreased.

The EWMA approach has the attractive feature that relatively little data need be stored. At any given time, only the current estimate of the variance rate and the most recent observation on the value of the market variable need be remembered. When a new observation on the market variable is obtained, a new daily percentage change is calculated and equation (23.7) is used to update the estimate of the variance rate. The old estimate of the variance rate and the old value of the market variable can then be discarded.

The EWMA approach is designed to track changes in the volatility. Suppose there is a big move in the market variable on day $n - 1 ,$ so that $\overline { { u _ { n - 1 } ^ { 2 } } }$ is large. From equation (23.7) this causes the estimate of the current volatility to move upward. The value of $\lambda$ governs how responsive the estimate of the daily volatility is to the most recent daily percentage change. A low value of $\mathrm { ~ \lambda ~ }$ leads to a great deal of weight being given to the $\left[ u _ { n - 1 } ^ { 2 } \right.$ when $\sigma _ { n }$ is calculated. In this case, the estimates produced for the volatility on successive days are themselves highly volatile. A high value of λ (i.e., a value close to 1.0) produces estimates of the daily volatility that respond relatively slowly to new information provided by the daily percentage change.

The RiskMetrics database, which was originally created by JPMorgan and made publicly available in 1994, used the EWMA model with $\lambda = 0 . 9 4$ for updating daily volatility estimates. This is because the company found that, across a range of different market variables, this value of λ gives forecasts of the variance rate that come closest to the realized variance rate. $1 ^ { 6 }$ The realized variance rate on a particular day was calculated as an equally weighted average of the $u _ { i } ^ { 2 }$ on the subsequent 25 days (see Problem 23.19).
<!-- page 548 -->

# 23.3 THE GARCH(1,1) MODEL

We now move on to discuss what is known as the GARCH(1,1) model, proposed by Bollerslev in 1986.7 The difference between the GARCH(1,1) model and the EWMA model is analogous to the difference between equation (23.4) and equation (23.5). In $\mathrm { G A R C H } ( 1 , 1 ) , \stackrel { \mathrm { c } } { \sigma _ { n } ^ { 2 } }$ is calculated from a long-run average variance rate, $V _ { L } ,$ , as well as from $\sigma _ { n - 1 }$ and $u _ { n - 1 }$ . The equation for GARCH(1,1) is

$$
\sigma _ { n } ^ { 2 } = \gamma V _ { L } + \alpha u _ { n - 1 } ^ { 2 } + \beta \sigma _ { n - 1 } ^ { 2 }
$$

n1 ð23:8Þ

where $\gamma$ is the weight assigned to $V _ { L } , c$ x is the weight assigned to $u _ { n - 1 } ^ { 2 }$ , and $\beta$ is the weight assigned to $\sigma _ { n - 1 } ^ { 2 }$ . Since the weights must sum to unity, it follows that

$$
\gamma + \alpha + \beta = 1
$$

The EWMA model is a particular case of GARCH(1,1) where $\gamma = 0 , \alpha = 1 - \lambda$ , and $\beta = \lambda$ .

The $ \text{" }(1,1) \text{" }$ in GARCH(1,1) indicates that $\sigma _ { n } ^ { 2 }$ is based on the most recent observation of $u ^ { 2 }$ and the most recent estimate of the variance rate. The more general $\mathbf { G A R C H } ( p , q )$ model calculates $\sigma _ { n } ^ { 2 }$ from the most recent $p$ observations on $\overline { { u } } ^ { 2 }$ and the most recent $q$ estimates of the variance rate.8 GARCH(1,1) is by far the most popular of the GARCH models.

Setting $\omega = \gamma V _ { L } ,$ , the $\mathrm { G A R C H } ( 1 , 1 )$ model can also be written

$$
\sigma _ { n } ^ { 2 } = \omega + \alpha u _ { n - 1 } ^ { 2 } + \beta \sigma _ { n - 1 } ^ { 2 }\tag{ð23:9Þ}
$$

This is the form of the model that is usually used for the purposes of estimating the parameters. Once !, $\alpha ,$ and $\beta$ have been estimated, we can calculate $\gamma$ as $1 - \alpha - \beta .$ The long-term variance $V _ { L }$ can then be calculated as $\omega / \gamma .$ . For a stable GARCH(1,1) process we require $\alpha + \beta < 1$ . Otherwise the weight applied to the long-term variance is negative.

# Example 23.2

Suppose that a GARCH(1,1) model is estimated from daily data as

$$
\sigma_{n}^{2}=0.000002+0.13u_{n-1}^{2}+0.86\sigma_{n-1}^{2}
$$

This corresponds to $\alpha = 0 . 1 3 , \quad \beta = 0 . 8 6 ,$ , and $\omega = 0 . 0 0 0 0 0 2 .$ . Because $\gamma = 1 - \alpha - \beta ,$ , it follows that $\gamma = 0 . 0 1$ . Because $\omega = \gamma V _ { L }$ , it follows that $V _ { L } = 0 . 0 0 0 2$ . In other words, the long-run average v0.0002.Thiscorrespondstoavolatilityof $\sqrt{0.000\dot{2}} = 0.014,  or  1.4\%$ y, per day.
<!-- page 549 -->

Suppose that the estimate of the volatility on day $n - 1$ is $1 . 6 \%$ per day, so that $\sigma _ { n - 1 } ^ { 2 } \stackrel { \mathrm { ~ r ~ r ~ } } { = } 0 . 0 1 6 ^ { 2 } = \underset { \bullet } { 0 . 0 0 0 2 5 6 }$ , and that on day $n - 1$ the market variable decreased by $1 \% ,$ , so that $u _ { n - 1 } ^ { 2 } = 0 . \dot { 0 } 1 ^ { 2 } = 0 . 0 0 0 1$ . Then

$$
\sigma_{n}^{2}=0.000002+0.13 \times 0.0001+0.86 \times 0.000256=0.00023516
$$

The new estimate of the volatility is therefore ${ \sqrt { 0 . 0 0 0 2 3 5 1 6 } } = 0 . 0 1 5 3 ,$ or 1.53%, per day.

# The Weights

Substituting for $\sigma _ { n - 1 } ^ { 2 }$ in equation (23.9) gives

$$
\sigma _ { n } ^ { 2 } = \omega + \alpha u _ { n - 1 } ^ { 2 } + \beta ( \omega + \alpha u _ { n - 2 } ^ { 2 } + \beta \sigma _ { n - 2 } ^ { 2 } )
$$

or

$$
\sigma _ { n } ^ { 2 } = \omega + \beta \omega + \alpha u _ { n - 1 } ^ { 2 } + \alpha \beta u _ { n - 2 } ^ { 2 } + \beta ^ { 2 } \sigma _ { n - 2 } ^ { 2 }
$$

Substituting for $\sigma _ { n - 2 } ^ { 2 }$ gives

$$
\sigma_{n}^{2}=\omega+\beta\omega+\beta^{2}\omega+\alpha u_{n-1}^{2}+\alpha\beta u_{n-2}^{2}+\alpha\beta^{2}u_{n-3}^{2}+\beta^{3}\sigma_{n-3}^{2}
$$

Continuing in this way, we see that the weight applied to $u _ { n - i } ^ { 2 }$ is $\alpha \beta ^ { i - 1 }$ . The weights decline exponentially at rate $\beta .$ The parameter $\beta$ can be interpreted as a “decay rat $\mathsf { { [ e ^ { \flat } } ^ { \flat } }$ . It is similar to λ in the EWMA model. It defines the relative importance of the observations on the $u ^ { \flat } \mathbf { S }$ in determining the curren variance rate. For example, if $\beta = 0 . 9$ , then $u _ { n - 2 } ^ { 2 }$ is only 90% as important as $u _ { n - 1 } ^ { 2 } ;   u _ { n - 3 } ^ { 2 }$ is $8 1 \%$ as important as $\dot { u _ { n - 1 } ^ { 2 } , }$ and so on. The GARCH(1,1) model is similar to the EWMA model except that, in addition to assigning weights that decline exponentially to past $u ^ { 2 } ,$ , it also assigns some weight to the long-run average volatility.

# Mean Reversion

The GARCH (1,1) model recognizes that over time the variance tends to get pulled back to a long-run average level of $V _ { L }$ . The amount of weight assigned to $V _ { L }$ is $\gamma =$ $1 - \alpha - \beta .$ . The GARCH(1, 1) is equivalent to a model where the variance V follows the stochastic process

$$
d V = a ( V _ { L } - V )   d t + \xi V   d z
$$

where time is measured in days, $a = 1 - \alpha - \beta ,$ and $\xi = \alpha \sqrt { 2 }$ (see Problem 23.14). This is a mean-reverting model. The variance has a drift that pulls it back to $V _ { L }$ at rate $^ { a . }$ When $V > V _ { L }$ , the variance has a negative drift; when $V < V _ { L }$ , it has a positive drift. Superimposed on the drift is a volatility $\xi .$ Chapter 27 discusses this type of model further.

# 23.4 CHOOSING BETWEEN THE MODELS

In practice, variance rates do tend to be mean reverting. The GARCH(1,1) model incorporates mean reversion, whereas the EWMA model does not. GARCH (1,1) is therefore theoretically more appealing than the EWMA model.
<!-- page 550 -->

In the next section, we will discuss how best-fit parameters $\omega , \alpha ,$ and $\beta$ in GARCH(1,1) can be estimated. When the parameter ! is zero, the GARCH(1,1) reduces to EWMA. In circumstances where the best-fit value of $\omega$ turns out to be negative, the GARCH(1,1) model is not stable and it makes sense to switch to the EWMA model.

# 23.5 MAXIMUM LIKELIHOOD METHODS

It is now appropriate to discuss how the parameters in the models we have been considering are estimated from historical data. The approach used is known as the maximum likelihood method. It involves choosing values for the parameters that maximize the chance (or likelihood) of the data occurring.

To illustrate the method, we start with a very simple example. Suppose that we sample 10 stocks at random on a certain day and find that the price of one of them declined on that day and the prices of the other nine either remained the same or increased. What is the best estimate of the probability of a stock’s price declining on the day? The natural answer is 0.1. Let us see if this is what the maximum likelihood method gives.

Suppose that the probability of $\mathbf { a }$ price decline is $p .$ The probability that one particular stock declines in price and the other nine do not is $\stackrel { \star } { p } ( 1 - p ) ^ { 9 }$ . Using the maximum likelihood approach, the best estimate of $p$ is the one that maximizes $p ( 1 - p ) ^ { 9 }$ . Differentiating this expression with respect to $p$ and setting the result equal to zero, we find that $p = 0 . 1$ maximizes the expression. This shows that the maximum likelihood estimate of $p$ is 0.1, as expected.

# Estimating a Constant Variance

Our next example of maximum likelihood methods considers the problem of estimating the variance of a variable X from m observations on $X$ when the underlying distribution is normal with zero mean. Assume that the observations are $u _ { 1 } , u _ { 2 } , \ldots , u _ { m } .$ . Denote the variance by v. The likelihood of $u _ { i }$ being observed is defined as the probability density function for X when $X = u _ { i }$ . This is

$$
\frac { 1 } { \sqrt { 2 \pi v } } \exp \left( \frac { - u _ { i } ^ { 2 } } { 2 v } \right)
$$

The likelihood of m observations occurring in the order in which they are observed is

 ð23:10Þ

ffiffiffiffiffiffiffiffi ffiffiffiffiffiffiffiffi

$$
\prod_{i = 1}^{m} \left[ \frac{1}{\sqrt{2 \pi v}} \exp \left( \frac{- u_{i}^{2}}{2 v} \right) \right]
$$

Using the maximum likelihood method, the best estimate of $v$ is the value that maximizes this expression.

Maximizing an expression is equivalent to maximizing the logarithm of the expression. Taking logarithms of the expression in equation (23.10) and ignoring constant multiplicative factors, it can be seen that we wish to maximize

$$
\sum _ { i = 1 } ^ { m } \biggl [ - \ln ( v ) - \frac { u _ { i } ^ { 2 } } { v } \biggr ]\tag{ð23:11Þ}
$$
<!-- page 551 -->

or

$$
- m \ln ( v ) - \sum _ { i = 1 } ^ { m } { \frac { u _ { i } ^ { 2 } } { v } }
$$

Differentiating this expression with respect to v and setting the resulting equation to zero, we see that the maximum likelihood estimator of $v \; \mathrm { i s } ^ { \widetilde { 9 } }$

$$
\frac { 1 } { m } \sum _ { i = 1 } ^ { m } u _ { i } ^ { 2 }
$$

# Estimating EWMA or GARCH (1,1) Parameters

We now consider how the maximum likelihood method can be used to estimate the parameters when EWMA, GARCH (1,1), or some other volatility updating scheme is used. Define $v _ { i } = \sigma _ { i } ^ { 2 }$ as the variance estimated for day i. Assume that the probability distribution of $u _ { i }$ conditional on the variance is normal. A similar analysis to the one just given shows the best parameters are the ones that maximize

$$
\prod_{i = 1}^{m} \left[ \frac{1}{\sqrt{2 \pi v_{i}}} \exp \left( \frac{- u_{i}^{2}}{2 v_{i}} \right) \right]
$$

Taking logarithms, we see that this is equivalent to maximizing

$$
\sum _ { i = 1 } ^ { m } \biggl [ - \ln ( v _ { i } ) - \frac { u _ { i } ^ { 2 } } { v _ { i } } \biggr ]\tag{ð23:12Þ}
$$

This is the same as the expression in equation (23.11), except that v is replaced by $v _ { i } .$ It is necessary to search iteratively to find the parameters in the model that maximize the expression in equation (23.12).

The spreadsheet in Table 23.1 indicates how the calculations could be organized for the GARCH(1,1) model. The table analyzes data on the S&P 500 between July 18, 2005, and August 13, 2010.10 The first column in the table records the date. The second column counts the days. The third column shows the S&P 500, $S _ { i } ,$ at the end of day i. The fourth column shows the proportional change in the S&P 500 between the end of day $i - 1$ and the end of day i. This is $u _ { i } = ( S _ { i } - S _ { i - 1 } ) / S _ { i - 1 }$ . The fifth column shows the estimate of the variance rate, $v _ { i } = \sigma _ { i } ^ { 2 } ,$ , for day i made at the end of day $i - 1$ . On day 3, we start things off by setting the variance equal to $u _ { 2 } ^ { 2 } .$ . On subsequent days, equation (23.9) is used. The sixth column tabulates the likelihood measure, $- \ln ( v _ { i } ) - u _ { i } ^ { 2 } / v _ { i } .$ . The values in the fifth and sixth columns are based on the current trial estimates of $\omega , \; \alpha ,$ , and $\beta .$ We are interested in choosing $\omega ,$ $\mathrm { ~ , ~ } \alpha \mathrm { , ~ }$ and $\beta$ to maximize the sum of the numbers in the sixth column. This involves an iterative search procedure.11
<!-- page 552 -->

Table 23.1 Estimation of Parameters in GARCH(1,1) Model for S&P 500 between July 18, 2005, and August 13, 2010.

<table><tr><td>Date</td><td>Day i</td><td>$S _ { i }$</td><td>$u _ { i }$</td><td></td><td>$\begin{array} { r l } { v _ { i } = \sigma _ { i } ^ { 2 } } &amp; { { } - \ln ( v _ { i } ) - u _ { i } ^ { 2 } / v _ { i } } \end{array}$</td></tr><tr><td>18-Jul-2005</td><td>1</td><td>1221.13</td><td></td><td></td><td></td></tr><tr><td>19-Jul-2005</td><td>2</td><td>1229.35</td><td>0.006731</td><td></td><td></td></tr><tr><td>20-Jul-2005</td><td>3</td><td>1235.20</td><td>0.004759</td><td>0.00004531</td><td>9.5022</td></tr><tr><td>21-Jul-2005</td><td>4</td><td>1227.04</td><td>-0.006606</td><td>0.00004447</td><td>9.0393</td></tr><tr><td>22-Jul-2005</td><td>5</td><td>1233.68</td><td>0.005411</td><td>0.00004546</td><td>9.3545</td></tr><tr><td>25-Jul-2005</td><td>6</td><td>1229.03</td><td>-0.003769</td><td>0.00004517</td><td>9.6906</td></tr><tr><td></td><td>.</td><td></td><td></td><td></td><td></td></tr><tr><td>11-Aug-2010</td><td>1277</td><td>1089.47</td><td>-0.028179</td><td>0.00011834</td><td>2.3322</td></tr><tr><td>12-Aug-2010</td><td>1278</td><td>1083.61</td><td>-0.005379</td><td>0.00017527</td><td>8.4841</td></tr><tr><td>13-Aug-2010</td><td>1279</td><td>1079.25</td><td>-0.004024</td><td>0.00016327</td><td>8.6209</td></tr><tr><td></td><td></td><td></td><td></td><td></td><td>10,228.2349</td></tr></table>

Trial estimates of GARCH parameters

$$
\omega = 0 . 0 0 0 0 0 1 3 4 6 5 \alpha = 0 . 0 8 3 3 9 4 \beta = 0 . 9 1 0 1 1 6
$$

In our example, the optimal values of the parameters turn out to be

$$
\omega = 0 . 0 0 0 0 0 1 3 4 6 5 , \quad \alpha = 0 . 0 8 3 3 9 4 , \quad \beta = 0 . 9 1 0 1 1 6
$$

and the maximum value of the function in equation (23.12) is 10,228.2349. The numbers shown in Table 23.1 were calculated on the final iteration of the search for the optimal $\omega ,   \alpha ,$ , and $\beta .$

The long-term variance rate, $V _ { L }$ , in our example is

$$
\frac{\omega}{1 - \alpha - \beta} = \frac{0.0000013465}{0.006490} = 0.0002075
$$

$\sqrt { 0 . 0 0 0 2 0 7 5 }$ $1 . 4 4 0 4 \%$

e long-term volatility is Figures23.1and23.2sh , or500i , per day.itsGARCH(1,1)volatilityduring the 5-year period covered by the data. Most of the time, the volatility was less than 2% per day, but volatilities as high as $5 \%$ per day were experienced during the credit crisis. (Very high volatilities are also indicated by the VIX index—see Section 15.11.)

An alternative approach to estimating parameters in GARCH(1,1), which is sometimes more robust, is known as variance targeting.12 This involves setting the long-run average variance rate, $V _ { L } ,$ , equal to the sample variance calculated from the data (or to some other value that is believed to be reasonable). The value of! then equals $V _ { L } ( 1 - \alpha - \beta )$ and only two parameters have to be estimated. For the data in Table 23.1, the sample variance is 0.0002412, which gives a daily volatility of 1.5531%. Setting $V _ { L }$ equal to the sample variance, the values of $\cdot _ { \alpha }$ and $\beta$ that maximize the objective function in equation (23.12) are 0.08445 and 0.9101, respectively. The value of the objective function is 10,228.1941, only marginally below the value of 10,228.2349 obtained using the earlier procedure.
<!-- page 553 -->

Figure 23.1 S&P 500 index: July 18, 2005, to August 13, 2010.

![](../images/fb6af59c08571018cf6856914ee3d43f54b8fae1cd23ebaccffc9154897f3ea9.png)

When the EWMA model is used, the estimation procedure is relatively simple. We set $\omega = 0 , \alpha = 1 - \lambda$ , and $\beta = \lambda ,$ , and only one parameter has to be estimated. In the data in Table 23.1, the value of λ that maximizes the objective function in equation (23.12) is 0.9374 and the value of the objective function is 10,192.5104.

For both GARCH (1,1) and EWMA, we can use the Solver routine in Excel to search for the values of the parameters that maximize the likelihood function. The routine works well provided that the spreadsheet is structured so that the parameters being searched for have roughly equal values. For example, in GARCH (1,1) we could let cells

Figure 23.2 Daily volatility of S&P 500 index: July 18, 2005, to August 13, 2010.

![](../images/4d7fcea38f0a196000117fbcf1d77a1f7eb333bd0b7db092b7f06effe29100ed.png)
<!-- page 554 -->

A1, A2, and A3 contain $\omega \times 1 0 ^ { 5 } ,$ , 10α, and $\beta .$ We could then set $\mathrm{B1} = \mathrm{A1} / 100, 000$ , $\mathrm{B2} = \mathrm{A2} / 10$ , and $\mathbf { B } 3   =   \mathbf { A } 3$ . We would use B1, B2, and B3 to calculate the likelihood function. We would ask Solver to calculate the values of $[ \mathrm { A } 1 , \mathrm { A } 2 ,$ and A3 that maximize the likelihood function. Occasionally Solver gives a local maximum, so testing a number of different starting values for parameters is a good idea.

# How Good Is the Model?

The assumption underlying a GARCH model is that volatility changes with the passage of time. During some periods volatility is relatively high; during other periods it is relatively low. To put this another way, when $u _ { i } ^ { 2 }$ is high, there is a tendency for $u _ { i + 1 ; } ^ { 2 }$ , $u _ { i + 2 } ^ { 2 } , \ldots$ . to be high; when $u _ { i } ^ { 2 }$ is low, there is a tendency for $u _ { i + 1 } ^ { 2 } ,   u _ { i + 2 } ^ { 2 } , \ldots$ . to be low. We can test how true this is by examining the autocorrelation structure of the $u _ { i } ^ { 2 } .$ .

Let us assume the $u _ { i } ^ { 2 }$ do exhibit autocorrelation. If a GARCH model is working well, it should remove the autocorrelation. We can test whether it has done so by considering the autocorrelation structure for the variables $u _ { i } ^ { 2 } / \sigma _ { i } ^ { 2 }$ . If these show very little autocorrelation, our model for $\sigma _ { i }$ has succeeded in explaining autocorrelations in the $u _ { i } ^ { 2 } .$ .

Table 23.2 shows results for the S&P 500 data used above. The first column shows the lags considered when the autocorrelation is calculated. The second shows autocorrelations for $u _ { i } ^ { 2 } ;$ the third shows autocorrelations for $\widehat { u _ { i } ^ { 2 } } / \sigma _ { i } ^ { 2 } . ^ { \widehat { 1 3 } }$ The table shows that the autocorrelations are positive for $u _ { i } ^ { 2 }$ for all lags between 1 and 15. In the case of $u _ { i } ^ { 2 } / \sigma _ { i } ^ { 2 } ,$ , some of the autocorrelations are positive and some are negative. They are all much smaller in magnitude than the autocorrelations for $u _ { i } ^ { 2 }$ .

Table 23.2 Autocorrelations before and after the use of a GARCH model for S&P 500 data.

<table><tr><td>Time lag</td><td>Autocorrelation for $u _ { i } ^ { 2 }$</td><td>Autocorrelation fo $r u _ { i } ^ { 2 } / \sigma _ { i } ^ { 2 }$</td></tr><tr><td>1</td><td>0.183</td><td>0.063</td></tr><tr><td>2</td><td>0.385</td><td>0.004</td></tr><tr><td>3</td><td>0.160</td><td>0.007</td></tr><tr><td>4</td><td>0.301</td><td>0.022</td></tr><tr><td>5</td><td>0.339</td><td>0.014</td></tr><tr><td>6</td><td>0.308</td><td>0.011</td></tr><tr><td>7</td><td>0.329</td><td>0.026</td></tr><tr><td>8</td><td>0.207</td><td>0.038</td></tr><tr><td>9</td><td>0.324</td><td>0.041</td></tr><tr><td>10</td><td>0.269</td><td>0.083</td></tr><tr><td>11</td><td>0.431</td><td>0.007</td></tr><tr><td>12</td><td>0.286</td><td>0.006</td></tr><tr><td>13</td><td>0.224</td><td>0.001</td></tr><tr><td>14</td><td>0.121</td><td>0.017</td></tr><tr><td>15</td><td>0.222</td><td>0.031</td></tr></table>
<!-- page 555 -->

The GARCH model appears to have done a good job in explaining the data. For a more scientific test, we can use what is known as the Ljung-Box statistic.14 If a certain series has m observations the Ljung-Box statistic is

$$
m \sum _ { k = 1 } ^ { K } w _ { k }   \eta _ { k } ^ { 2 }
$$

where $\eta _ { k }$ is the autocorrelation for a lag of k, K is the number of lags considered, and

$$
w _ { k }   =   \frac { m + 2 } { m - k }
$$

For $K = 1 5 ,$ , zero autocorrelation can be rejected with 95% confidence when the Ljung– Box statistic is greater than 25.

From Table 23.2, the Ljung-Box statistic for the $u _ { i } ^ { 2 }$ series is about 1,566. This is strong evidence of autocorrelation. For the $u _ { i } ^ { 2 } / \sigma _ { i } ^ { 2 }$ series, the Ljung-Box statistic is 21.7, suggesting that the autocorrelation has been largely removed by the GARCH model.

# 23.6 USING GARCH(1,1) TO FORECAST FUTURE VOLATILITY

The variance rate estimated at the end of day $n - 1$ for day n, when GARCH(1, 1) is used, is

$$
\sigma _ { n } ^ { 2 } = ( 1 - \alpha - \beta ) V _ { L } + \alpha u _ { n - 1 } ^ { 2 } + \beta \sigma _ { n - 1 } ^ { 2 }
$$

so that

$$
\sigma _ { n } ^ { 2 } - V _ { L } = \alpha ( u _ { n - 1 } ^ { 2 } - V _ { L } ) + \beta ( \sigma _ { n - 1 } ^ { 2 } - V _ { L } )
$$

On day n + t in the future,

$$
\sigma _ { n + t } ^ { 2 } - V _ { L } = \alpha ( u _ { n + t - 1 } ^ { 2 } - V _ { L } ) + \beta ( \sigma _ { n + t - 1 } ^ { 2 } - V _ { L } )
$$

The expected value of $u _ { n + t - 1 } ^ { 2 }$ is $\sigma _ { n + t - 1 } ^ { 2 }$ . Hence,

$$
E [ \sigma _ { n + t } ^ { 2 } - V _ { L } ] = ( \alpha + \beta ) E [ \sigma _ { n + t - 1 } ^ { 2 } - V _ { L } ]
$$

where E denotes expected value. Using this equation repeatedly yields

$$
E [ \sigma _ { n + t } ^ { 2 } - V _ { L } ] = ( \alpha + \beta ) ^ { t } ( \sigma _ { n } ^ { 2 } - V _ { L } )
$$

or

$$
E [ \sigma _ { n + t } ^ { 2 } ] = V _ { L } + ( \alpha + \beta ) ^ { t } ( \sigma _ { n } ^ { 2 } - V _ { L } )\tag{23.13}
$$

This equation forecasts the volatility on day n + t using the information available at the end of day $n - 1$ . In the EWMA model, $\alpha + \beta = 1$ and equation (23.13) shows that the expected future variance rate equals the current variance rate. When $\alpha + \beta < 1$ , the final term in the equation becomes progressively smaller as t increases. Figure 23.3 shows the expected path followed by the variance rate for situations where the current variance rate is different from $V _ { L } .$ As mentioned earlier, the variance rate exhibits mean reversion with a reversion level of $V _ { L }$ and a reversion rate of $1 - \alpha - \beta .$ Our forecast of the future
<!-- page 556 -->

Figure 23.3 Expected path for the variance rate when (a) current variance rate is above long-term variance rate and (b) current variance rate is below long-term variance rate.

![](../images/08e6d84654df6e3c2c26a4514756e56c155b81ff8798149467327a4231fb33e9.png)

(a)

![](../images/adc0dd3a2f286b66648a4a5e5454167ea1d67ce09f12bc8644dd99226749fb47.png)

variance rate tends towards $V _ { L }$ as we look further and further ahead. This analysis emphasizes the point that we must have $\alpha + \beta < 1$ for a stable GARCH(1,1) process. When $\alpha + \beta > 1$ , the weight given to the long-term average variance is negative and the process is ‘‘mean fleeing’’ rather than ‘‘mean reverting’’.

For the S&P 500 data considered earlier, $\alpha + \beta = 0 . 9 9 3 5$ and $V _ { L } = 0 . 0 0 0 2 0 7 5$ . Suppose that the estimate of the current variance rate per day is 0.0003. (This corresponds to a volatility of 1.732% per day.) In 10 days, the expected variance rate is

$$
0 . 0 0 0 2 0 7 5 + 0 . 9 9 3 5 ^ { 1 0 } ( 0 . 0 0 0 3 - 0 . 0 0 0 2 0 7 5 ) = 0 . 0 0 0 2 9 4 2
$$

The expected volatility per day is 1.72%, still well above the long-term volatility of 1.44% per day. However, the expected variance rate in 500 days is

$$
0 . 0 0 0 2 0 7 5 + 0 . 9 9 3 5 ^ { 5 0 0 } ( 0 . 0 0 0 3 - 0 . 0 0 0 2 0 7 5 ) = 0 . 0 0 0 2 1 1 0
$$

and the expected volatility per day is 1.45%, very close to the long-term volatility.

# Volatility Term Structures

Suppose it is day n. Define:

$$
V ( t ) = E ( \sigma _ { n + t } ^ { 2 } )
$$

and

$$
a = \ln { \frac { 1 } { \alpha + \beta } }
$$

so that equation (23.13) becomes

$$
V ( t ) = V _ { L } + e ^ { - a t } [ V ( 0 ) - V _ { L } ]
$$

Here, VðtÞ is an estimate of the instantaneous variance rate in t days. The average
<!-- page 557 -->

Table 23.3 S&P 500 volatility term structure predicted from GARCH(1,1).

<table><tr><td>Option life (days)</td><td>10</td><td>30</td><td>50</td><td>100</td><td>500</td></tr><tr><td>Option volatility $( \%$ per</td><td>annum) 27.36</td><td>27.10</td><td>26.87</td><td>26.35</td><td>24.32</td></tr></table>

variance rate per day between today and time T is given by

$$
\frac { 1 } { T } \int _ { 0 } ^ { T } V ( t )   d t = V _ { L } + \frac { 1 - e ^ { - a T } } { a T } [ V ( 0 ) - V _ { L } ] ,
$$

The larger $T$ is, the closer this is to $V _ { L }$ . Define $\sigma ( T )$ as the volatility per annum that should be used to price a $T -$ day option under GARCH(1,1). Assuming 252 days per year, $\sigma ( T ) ^ { 2 }$ is 252 times the average variance rate per day, so that

$$
\sigma ( T ) ^ { 2 } = 2 5 2 \biggl ( V _ { L } + \frac { 1 - e ^ { - a T } } { a T } [ V ( 0 ) - V _ { L } ] \biggr )\tag{ð23:14Þ}
$$

As discussed in Chapter 20, the market prices of different options on the same asset are often used to calculate a volatility term structure. This is the relationship between the implied volatilities of the options and their maturities. Equation (23.14) can be used to estimate a volatility term structure based on the GARCH(1,1) model. The estimated volatility term structure is not usually the same as the implied volatility term structure. However, as we will show, it is often used to predict the way that the implied volatility term structure will respond to volatility changes.

When the current volatility is above the long-term volatility, the GARCH(1,1) model estimates a downward-sloping volatility term structure. When the current volatility is below the long-term volatility, it estimates an upward-sloping volatility term structure. In the case of the S&P 500 data, $a = \ln(1/0.99351) = 0.006511$ and $V _ { L } = 0 . 0 0 0 2 0 7 5$ . Suppose that the current variance rate per day, Vð0Þ, is estimated as 0.0003 per day. It follows from equation (23.14) that

$$
\sigma ( T ) ^ { 2 } = 2 5 2 \left( 0 . 0 0 0 2 0 7 5 + \frac { 1 - e ^ { - 0 . 0 0 6 5 1 1 T } } { 0 . 0 0 6 5 1 1 T } ( 0 . 0 0 0 3 - 0 . 0 0 0 2 0 7 5 ) \right)
$$

where $T$ is measured in days. Table 23.3 shows the volatility per year for different values of $T .$ .

# Impact of Volatility Changes

Equation (23.14) can be written

$$
\sigma ( T ) ^ { 2 } = 2 5 2 \left[ V _ { L } + \frac { 1 - e ^ { - a T } } { a T } \left( \frac { \sigma ( 0 ) ^ { 2 } } { 2 5 2 } - V _ { L } \right) \right]
$$

When $\sigma ( 0 )$ changes by $\Delta \sigma ( 0 ) ,   \sigma ( T )$ changes by approximately

$$
\frac { 1 - e ^ { - a T } } { a T }   \frac { \sigma ( 0 ) } { \sigma ( T ) }   \Delta \sigma ( 0 ) .\tag{23:15Þ}
$$
<!-- page 558 -->

Table 23.4 Impact of 1% change in the instantaneous volatility predicted from GARCH(1,1).

<table><tbody><tr><td>Option life (days)</td><td>10</td><td>30</td><td>50</td><td>100</td><td>500</td></tr><tr><td>Increase in volatility (%)</td><td>0.97</td><td>0.92</td><td>0.87</td><td>0.77</td><td>0.33</td></tr></tbody></table>

Table 23.4 shows the effect of a volatility change on options of varying maturities for the S&P 500 data considered above. We assume as before that $V(0) = 0.0003$ , so that $\sigma(0)=\sqrt{252}\times\sqrt{0.0003}=27.50\%$ . The table considers a 100-basis-point change in the instantaneous volatility from 27.50% per year to 28.50% per year. This means that $\Delta \sigma ( 0 ) = 0 . 0 1$ , or 1%.

Many financial institutions use analyses such as this when determining the exposure of their books to volatility changes. Rather than consider an across-the-board increase of $1 \%$ in implied volatilities when calculating vega, they relate the size of the volatility increase that is considered to the maturity of the option. Based on Table 23.4, a 0.97% volatility increase would be considered for a 10-day option, a 0.92% increase for a 30-day option, a 0.87% increase for a 50-day option, and so on.

# 23.7 CORRELATIONS

The discussion so far has centered on the estimation and forecasting of volatility. As explained in Chapter 22, correlations also play a key role in the calculation of VaR. In this section, we show how correlation estimates can be updated in a similar way to volatility estimates.

The correlation between two variables X and Y can be defined as

$$
\frac { \mathrm { c o v } ( X , Y ) } { \sigma _ { X } \sigma _ { Y } }
$$

where $\sigma _ { X }$ and $\sigma _ { Y }$ are the standard deviations of X and Y and covðX; YÞ is the covariance between X and Y. The covariance between X and Y is defined as

$$
E [ ( X - \mu _ { X } ) ( Y - \mu _ { Y } ) ]
$$

where $\mu _ { X }$ and $\mu _ { Y }$ are the means of X and Y, and E denotes the expected value. Although it is easier to develop intuition about the meaning of a correlation than it is for a covariance, it is covariances that are the fundamental variables of our analysis.15

Define $x _ { i }$ and $y _ { i }$ as the percentage changes in X and Y between the end of day i 一 1 and the end of day i:

$$
x_{i}=\frac{X_{i}-X_{i-1}}{X_{i-1}}, \qquad y_{i}=\frac{Y_{i}-Y_{i-1}}{Y_{i-1}}
$$

where $X _ { i }$ and $Y _ { i }$ are the values of X and $Y$ at the end of day i. We also define the
<!-- page 559 -->

following:

$\sigma _ { x , n } :$ : Daily volatility of variable X, estimated for day n

$\sigma _ { y , n }$ : Daily volatility of variable Y, estimated for day n

$\mathsf { c o V } _ { n } \colon$ : Estimate of covariance between daily changes in X and Y, calculated on day n.

The estimate of the correlation between X and Y on day n is

$$
\frac { \mathbf { c o v } _ { n } } { \sigma _ { x , n }   \sigma _ { y , n } }
$$

Using equal weighting and assuming that the means of $\cdot _ { x _ { i } }$ and $y _ { i }$ are zero, equation (23.3) shows that the variance rates of X and Y can be estimated from the most recent m observations as

$$
\sigma_{x,n}^{2} = \frac{1}{m} \sum_{i=1}^{m} x_{n-i}^{2}, \quad \sigma_{y,n}^{2} = \frac{1}{m} \sum_{i=1}^{m} y_{n-i}^{2}
$$

A similar estimate for the covariance between X and $Y$ is

$$
\mathrm{cov}_{n}=\frac{1}{m} \sum_{i=1}^{m} x_{n-i} y_{n-i}\tag{ð23:16Þ}
$$

One alternative for updating covariances is an EWMA model similar to equation (23.7). The formula for updating the covariance estimate is then

$$
\mathrm{cov}_{n}=\lambda \mathrm{cov}_{n-1}+(1-\lambda) x_{n-1} y_{n-1}
$$

A similar analysis to that presented for the EWMA volatility model shows that the weights given to observations on the $x _ { i }   y _ { i }$ decline as we move back through time. The lower the value of $\lambda ,$ the greater the weight that is given to recent observations.

# Example 23.3

Suppose that $\lambda = 0 . 9 5$ and that the estimate of the correlation between two variables X and Y on day $n - 1$ is 0.6. Suppose further that the estimate of the volatilities for the X and Y on day $n - 1$ are $1 \%$ and $2 \%$ , respectively. From the relationship between correlation and covariance, the estimate of the covariance between the $X$ and Y on day $n - 1$ is

$$
0.6 \times 0.01 \times 0.02 = 0.00012
$$

Suppose that the percentage changes in X and Y on day $n - 1$ are $0 . 5 \%$ and 2.5%, respectively. The variance and covariance for day n would be updated as follows:

$$
\sigma _ { x , n } ^ { 2 } = 0 . 9 5 \times 0 . 0 1 ^ { 2 } + 0 . 0 5 \times 0 . 0 0 5 ^ { 2 } = 0 . 0 0 0 0 9 6 2 5
$$

$$
\sigma _ { y , n } ^ { 2 } = 0 . 9 5 \times 0 . 0 2 ^ { 2 } + 0 . 0 5 \times 0 . 0 2 5 ^ { 2 } = 0 . 0 0 0 4 1 1 2 5
$$

$$
\mathrm{cov}_{n}=0.95 \times 0.00012+0.05 \times 0.005 \times 0.025=0.00012025
$$

The new volatility of X is $\sqrt{0.00009625}=0.981\%$ and the new volatility of Y is $\sqrt{0.00041125} = \dot{2}.028\%$ . The new coefficient of correlation between X and Y is

$$
\frac{0.00012025}{0.00981 \times 0.02028} = 0.6044
$$
<!-- page 560 -->

GARCH models can also be used for updating covariance estimates and forecasting the future level of covariances. For example, the GARCH(1,1) model for updating a covariance is

$$
\operatorname { c o v } _ { n } = \omega + \alpha x _ { n - 1 }   y _ { n - 1 } + \beta \operatorname { c o v } _ { n - 1 }
$$

and the long-term average covariance is $\omega / ( 1 - \alpha - \beta )$ . Formulas similar to those in equations (23.13) and (23.14) can be developed for forecasting future covariances and calculating the average covariance during the life of an option.16

# Consistency Condition for Covariances

Once all the variances and covariances have been calculated, a variance–covariance matrix can be constructed. As explained in Section 22.4, when 1 $i \not = j ,$ , the $( i ,$ jÞth element of this matrix shows the covariance between variable i and variable $j .$ When $i = j ,$ it shows the variance of variable $i .$

Not all variance–covariance matrices are internally consistent. The condition for an $N \times N$ variance–covariance matrix Ω to be internally consistent is

$$
\boldsymbol { w } ^ { \mathsf { T } } \boldsymbol { \Omega } \boldsymbol { w } \geqslant 0
$$

ð23:17Þ

for all $N \times 1$ vectors w, where $w ^ { \top }$ is the transpose of $w .$ A matrix that satisfies this property is known as positive-semidefinite.

To understand why the condition in equation (23.17) must hold, suppose that $w ^ { \top }$ is $[ w _ { 1 } , w _ { 2 } , \ldots , w _ { n } ]$ . The expression $w ^ { \top }$ Ωw is the variance of $w _ { 1 } x _ { 1 } + w _ { 2 } x _ { 2 } + \cdots + w _ { n } x _ { n } ,$ where $x _ { i }$ is the value of variable i. As such, it cannot be negative.

To ensure that a positive-semidefinite matrix is produced, variances and covariances should be calculated consistently. For example, if variances are calculated by giving equal weight to the last m data items, the same should be done for covariances. If variances are updated using an EWMA model with $\lambda = 0 . 9 4 ,$ , the same should be done for covariances.

An example of a variance–covariance matrix that is not internally consistent is

$$
\begin{bmatrix} 1 & 0 & 0.9 \\ 0 & 1 & 0.9 \\ 0.9 & 0.9 & 1 \end{bmatrix}
$$

The variance of each variable is 1.0, and so the covariances are also coefficients of correlation. The first variable is highly correlated with the third variable and the second variable is highly correlated with the third variable. However, there is no correlation at all between the first and second variables. This seems strange. When w is set equal to ð1; 1; —1), the condition in equation (23.17) is not satisfied, proving that the matrix is not positive-semidefinite.17

$$
\rho _ { 1 2 } ^ { 2 } + \rho _ { 1 3 } ^ { 2 } + \rho _ { 2 3 } ^ { 2 } - 2 \rho _ { 1 2 }   \rho _ { 1 3 }   \rho _ { 2 3 } \leqslant 1
$$
<!-- page 561 -->

# 23.8 APPLICATION OF EWMA TO FOUR-INDEX EXAMPLE

We now return to the example considered in Section 22.2. This involved a portfolio on September 25, 2008, consisting of a $4 million investment in the Dow Jones Industrial Average, a $3 million investment in the FTSE 100, a $1 million investment in the CAC 40, and a $2 million investment in the Nikkei 225. Daily returns were collected over 500 days ending on September 25, 2008. Data and all calculations presented here can be found at: www.rotman.utoronto.ca/\~hull/OFOD/VaRExample.

The correlation matrix that would be calculated on September 25, 2008, by giving equal weight to the last 500 returns is shown in Table 23.5. The FTSE 100 and CAC 40 are very highly correlated. The Dow Jones Industrial Average is moderately highly correlated with both the FTSE 100 and the CAC 40. The correlation of the Nikkei 225 with other indices is less high.

The covariance matrix for the equal-weight case is shown in Table 23.6. From equation (22.3), this matrix gives the variance of the portfolio losses ($000s) as 8,761.833. The standard deviation is the square root of this, or 93.60. The one-day 99% VaR in $000s is therefore $2.33 \times 9\dot{3}.60 = 217.757$ . This is $217,757, which compares with $253,385, calculated using the historical simulation approach in Section 22.2.

Instead of calculating variances and covariances by giving equal weight to all observed returns, we now use the exponentially weighted moving average method with $\lambda = 0 . 9 4$ . This gives the variance–covariance matrix in Table 23.7.18 From equation (22.3), the

Table 23.5 Correlation matrix on September 25, 2008, calculated by giving equal weight to the last 500 daily returns: variable 1 is DJIA; variable 2 is FTSE 100; variable 3 is CAC 40; variable 4 is Nikkei 225.

$$
\begin{bmatrix} 1 & 0.489 & 0.496 & -0.062 \\ 0.489 & 1 & 0.918 & 0.201 \\ 0.496 & 0.918 & 1 & 0.211 \\ -0.062 & 0.201 & 0.211 & 1 \end{bmatrix}
$$

Table 23.6 Covariance matrix on September 25, 2008, calculated by giving equal weight to the last 500 daily returns: variable 1 is DJIA; variable 2 is FTSE 100; variable 3 is CAC 40; variable 4 is Nikkei 225.

<table><tr><td>0:0001227</td><td>0:0000768</td><td>0:0000767</td><td>0:0000095</td></tr><tr><td>0:0000768</td><td>0:0002010</td><td>0:0001817</td><td>0:0000394</td></tr><tr><td>0:0000767</td><td>0:0001817</td><td>0:0001950</td><td>0:0000407</td></tr><tr><td>0:0000095</td><td>0:0000394</td><td>0:0000407</td><td>0:0001909</td></tr></table>
<!-- page 562 -->

Table 23.7 Covariance matrix on September 25, 2008, calculated using the EWMA method with $\lambda = 0 . 9 4 ;$ : variable 1 is DJIA; variable 2 is FTSE 100; variable 3 is CAC 40; variable 4 is Nikkei 225.

<table><tr><td>0:0004801</td><td>0:0004303</td><td>0:0004257</td><td>0:0000396</td></tr><tr><td>0:0004303</td><td>0:0010314</td><td>0:0009630</td><td>0:0002095</td></tr><tr><td>0:0004257</td><td>0:0009630</td><td>0:0009535</td><td>0:0001681</td></tr><tr><td>0:0000396</td><td>0:0002095</td><td>0:0001681</td><td>0:0002541</td></tr></table>

variance of portfolio losses ($000s) is 40,995.765. The standard deviation is the square root of this, or 202.474. The one-day 99% VaR is therefore

$$
2.33 \times 202.474 = 471.025
$$

This is $471,025, over twice as high as the value given when returns are equally weighted. Tables 23.8 and 23.9 show the reasons. The standard deviation of a portfolio consisting of long positions in securities increases with the standard deviations of security returns and also with the correlations between security returns. Table 23.8 shows that the estimated daily standard deviations are much higher when EWMA is used than when data are equally weighted. This is because volatilities were much higher during the period immediately preceding September 25, 2008, than during the rest of the 500 days covered by the data. Comparing Table 23.9 with Table 23.5, we see that correlations had also increased.19

Table 23.8 Volatilities (% per day) using equal weighting and EWMA.

<table><tbody><tr><td colspan="2">DJIA</td><td>FTSE 100</td><td>CAC 40</td><td>Nikkei 225</td></tr><tr><td>Equal weighting:</td><td>1.11</td><td>1.42</td><td>1.40</td><td>1.38</td></tr><tr><td>EWMA:</td><td>2.19</td><td>3.21</td><td>3.09</td><td>1.59</td></tr></tbody></table>

Table 23.9 Correlation matrix on September 25, 2008, calculated using the EWMA method: variable 1 is DJIA; variable 2 is FTSE 100; variable 3 is CAC 40; variable 4 is Nikkei 225.

$$
\begin{aligned} &\begin{bmatrix}\\ &1 & 0.611 & 0.629 & -0.113 \\&0.611 & 1 & 0.971 & 0.409 \\&0.629 & 0.971 & 1 & 0.342 \\&-0.113 & 0.409 & 0.342 & 1\\ &\end{bmatrix}\\ \end{aligned}
$$
<!-- page 563 -->

# SUMMARY

Most popular option pricing models, such as Black–Scholes–Merton, assume that the volatility of the underlying asset is constant. This assumption is far from perfect. In practice, the volatility of an asset, like the asset’s price, is a stochastic variable. Unlike the asset price, it is not directly observable. This chapter has discussed procedures for attempting to keep track of the current level of volatility.

We define $u _ { i }$ as the percentage change in a market variable between the end of day $i - 1$ and the end of day $i .$ The variance rate of the market variable (that is, the square of its volatility) is calculated as a weighted average of the $u _ { i } ^ { 2 } .$ . The key feature of the procedures that have been discussed here is that they do not give equal weight to the observations on the $u _ { i } ^ { 2 } .$ . The more recent an observation, the greater the weight assigned to it. In the EWMA and the GARCH(1,1) models, the weights assigned to observations decrease exponentially as the observations become older. The GARCH(1,1) model differs from the EWMA model in that some weight is also assigned to the long-run average variance rate. It has a structure that enables forecasts of the future level of variance rate to be produced relatively easily.

Maximum likelihood methods are usually used to estimate parameters from historical data in the EWMA, GARCH(1,1), and similar models. These methods involve using an iterative procedure to determine the parameter values that maximize the chance or likelihood that the historical data will occur. Once its parameters have been determined, a GARCH(1,1) model can be judged by how well it removes autocorrelation from the $u _ { i } ^ { 2 } .$ .

For every model that is developed to track variances, there is a corresponding model that can be developed to track covariances. The procedures described here can therefore be used to update the complete variance–covariance matrix used in value at risk calculations.

# FURTHER READING

Bollerslev, T. ‘‘Generalized Autoregressive Conditional Heteroscedasticity,’’ Journal of Econometrics, 31 (1986): 307–27.

Cumby, R., S. Figlewski, and J. Hasbrook. ‘‘Forecasting Volatilities and Correlations with EGARCH Models,’’ Journal of Derivatives, 1, 2 (Winter 1993): 51–63.

Engle, R. F. ‘‘Autoregressive Conditional Heteroscedasticity with Estimates of the Variance of UK Inflation,’’ Econometrica 50 (1982): 987–1008.

Engle R. F., and J. Mezrich. ‘‘Grappling with GARCH,’’ Risk, September 1995: 112–117.

Engle, R. F., and J. Mezrich, ‘‘GARCH for Groups,’’ Risk, August 1996: 36–40.

Engle, R. F., and V. Ng, ‘‘Measuring and Testing the Impact of News on Volatility,’’ Journal of Finance, 48 (1993): 1749–78.

Noh, J., R. F. Engle, and A. Kane. ‘‘Forecasting Volatility and Option Prices of the S&P 500 Index,’’ Journal of Derivatives, 2 (1994): 17–30.

# Practice Questions (Answers in Solutions Manual)

23.1. Explain the exponentially weighted moving average (EWMA) model for estimating volatility from historical data.
<!-- page 564 -->

23.2. What is the difference between the exponentially weighted moving average model and the GARCH(1,1) model for updating volatilities?

23.3. The most recent estimate of the daily volatility of an asset is 1.5% and the price of the asset at the close of trading yesterday was $30.00. The parameter λ in the EWMA model is 0.94. Suppose that the price of the asset at the close of trading today is $30.50. How will this cause the volatility to be updated by the EWMA model?

23.4. A company uses an EWMA model for forecasting volatility. It decides to change the parameter λ from 0.95 to 0.85. Explain the likely impact on the forecasts.

23.5. The volatility of a certain market variable is 30% per annum. Calculate a 99% confidence interval for the size of the percentage daily change in the variable.

23.6. A company uses the GARCH(1,1) model for updating volatility. The three parameters are !, α, and β. Describe the impact of making a small increase in each of the parameters while keeping the others fixed.

23.7. The most recent estimate of the daily volatility of the US dollar/sterling exchange rate is 0.6% and the exchange rate at 4 p.m. yesterday was 1.5000. The parameter λ in the EWMA model is 0.9. Suppose that the exchange rate at 4 p.m. today proves to be 1.4950. How would the estimate of the daily volatility be updated?

23.8. Assume that S&P 500 at close of trading yesterday was 1,040 and the daily volatility of the index was estimated as 1% per day at that time. The parameters in a GARCH(1,1) model are $\omega = 0 . 0 0 0 0 0 2$ , $\alpha = \bar { 0 . 0 6 } ,$ and $\beta = 0 . 9 2$ . If the level of the index at close of trading today is 1,060, what is the new volatility estimate?

23.9. Suppose that the daily volatilities of asset A and asset B, calculated at the close of trading yesterday, are 1.6% and 2.5%, respectively. The prices of the assets at close of trading yesterday were $20 and $40 and the estimate of the coefficient of correlation between the returns on the two assets was 0.25. The parameter λ used in the EWMA model is 0.95. (a) Calculate the current estimate of the covariance between the assets.

(b) On the assumption that the prices of the assets at close of trading today are $20.5 and $40.5, update the correlation estimate.

23.10. The parameters of a GARCH(1,1) model are estimated as ! ¼ 0:000004, $\alpha = 0 . 0 5 ,$ and $\beta = 0 . 9 2 .$ . What is the long-run average volatility and what is the equation describing the way that the variance rate reverts to its long-run average? If the current volatility is 20% per year, what is the expected volatility in 20 days?

23.11. Suppose that the current daily volatilities of asset X and asset Y are 1.0% and 1.2%, respectively. The prices of the assets at close of trading yesterday were $30 and $50 and the estimate of the coefficient of correlation between the returns on the two assets made at this time was 0.50. Correlations and volatilities are updated using a GARCH(1,1) model. The estimates of the model’s parameters are $\alpha = 0 . 0 4$ and $\beta = 0 . 9 4 .$ . For the correlation $\omega = 0 . 0 0 0 0 0 1$ , and for the volatilities $\omega = 0 . 0 0 0 0 0 3 .$ If the prices of the two assets at close of trading today are $31 and $51, how is the correlation estimate updated?

23.12. Suppose that the daily volatility of the FTSE 100 stock index (measured in pounds sterling) is 1.8% and the daily volatility of the dollar/sterling exchange rate is 0.9%. Suppose further that the correlation between the FTSE 100 and the dollar/sterling exchange rate is 0.4. What is the volatility of the FTSE 100 when it is translated to US dollars? Assume that the dollar/sterling exchange rate is expressed as the number of
<!-- page 565 -->

US dollars per pound sterling. (Hint: When $Z = X Y ,$ , the percentage daily change in Z is approximately equal to the percentage daily change in X plus the percentage daily change in Y.)

23.13. Suppose that in Problem 23.12 the correlation between the S&P 500 Index (measured in dollars) and the FTSE 100 Index (measured in sterling) is 0.7, the correlation between the S&P 500 Index (measured in dollars) and the dollar/sterling exchange rate is 0.3, and the daily volatility of the S&P 500 index is 1.6%. What is the correlation between the S&P 500 index (measured in dollars) and the FTSE 100 index when it is translated to dollars? (Hint: For three variables X, Y, and Z, the covariance between X þ Y and Z equals the covariance between X and Z plus the covariance between Y and Z.)

23.14. Show that the GARCH (1,1) model $\sigma _ { n } ^ { 2 } = \omega + \alpha u _ { n - 1 } ^ { 2 } + \beta \sigma _ { n - 1 } ^ { 2 }$ 1 in equation (23.9) is equivalent to the stochastic volatility model $d V = a ( V _ { L } - V )   d t + \xi V   d z$ , where time is measured in days, V is the square of the volatility of the asset price, and

$$
a = 1 - \alpha - \beta , \qquad V _ { L } = \frac { \omega } { 1 - \alpha - \beta } , \qquad \xi = \alpha \sqrt { 2 } .
$$

What is the stochastic volatility model when time is measured in years? (Hint: The variable $u _ { n - 1 }$ is the return on the asset price in time ∆t. It can be assumed to be normally distributed with mean zero and standard deviation $\sigma _ { n - 1 }$ . It follows from the moments of the normal distribution that the mean and variance of $u _ { n - 1 } ^ { 2 }$ are $\sigma _ { n - 1 } ^ { 2 }$ and $2 \sigma _ { n - 1 } ^ { 4 } ,$ , respectively.)

23.15. At the end of Section 23.8, the VaR for the four-index example was calculated using the model-building approach. How does the VaR calculated change if the investment is $2.5 million in each index? Carry out calculations when (a) volatilities and correlations are estimated using the equally weighted model and (b) when they are estimated using the EWMA model with $\lambda = 0 . 9 4$ . Use the spreadsheets on the author’s website.

23.16. What is the effect of changing λ from 0.94 to 0.97 in the EWMA calculations in the fourindex example at the end of Section 23.8. Use the spreadsheets on the author’s website.

# Further Questions

23.17. Suppose that the price of gold at close of trading yesterday was $600 and its volatility was estimated as 1.3% per day. The price at the close of trading today is $596. Update the volatility estimate using

(a) The EWMA model with $\lambda = 0 . 9 4$

(b) The GARCH(1,1) model with $\omega = 0 . 0 0 0 0 0 2 ,   \alpha = 0 . 0 4 ,$ and $\beta = 0 . 9 4$ .

23.18. Suppose that in Problem 23.17 the price of silver at the close of trading yesterday was $16, its volatility was estimated as 1.5% per day, and its correlation with gold was estimated as 0.8. The price of silver at the close of trading today is unchanged at $16. Update the volatility of silver and the correlation between silver and gold using the two models in Problem 23.17. In practice, is the ! parameter likely to be the same for gold and silver?

23.19. An Excel spreadsheet containing over 900 days of daily data on a number of different exchange rates and stock indices can be downloaded from the author’s website:

www.rotman.utoronto.ca/\~hull/data.

Choose one exchange rate and one stock index. Estimate the value of λ in the EWMA
<!-- page 566 -->

model that minimizes the value of Piðvi  iÞ, where isthevariancecalculated $v _ { i }$ is the variance forecaomdatabetweenday the end of day $i - 1$ and $\beta _ { i }$ i and day $i + 2 5$ . Use the Solver tool in Excel. Set the variance forecast at the end of the first day equal to the square of the return on that day to start the EWMA calculations.

23.20. Suppose that the parameters in a GARCH (1,1) model are $\alpha = 0 . 0 3 , \beta = 0 . 9 5 ,$ , and! ¼ 0:000002.

(a) What is the long-run average volatility?

(b) If the current volatility is 1.5% per day, what is your estimate of the volatility in 20, 40, and 60 days?

(c) What volatility should be used to price 20-, 40-, and 60-day options?

(d) Suppose that there is an event that increases the current volatility by 0.5% to 2% per day. Estimate the effect on the volatility in 20, 40, and 60 days.

(e) Estimate by how much the event increases the volatilities used to price 20-, 40-, and 60-day options?

23.21. The calculations for the four-index example at the end of Section 23.8 assume that the investments in the DJIA, FTSE 100, CAC 40, and Nikkei 225 are $4 million, $3 million, $1 million, and $2 million, respectively. How does the VaR calculated change if the investments are $3 million, $3 million, $1 million, and $3 million, respectively? Carry out calculations when (a) volatilities and correlations are estimated using the equally weighted model and (b) when they are estimated using the EWMA model. What is the effect of changing λ from 0.94 to 0.90 in the EWMA calculations? Use the spreadsheets on the author’s website.

23.22. Estimate parameters for EWMA and GARCH(1, 1) from data on the euro–USD exchange rate between July 27, 2005, and July 27, 2010. This data can be found on the author’s website:

www.rotman.utoronto.ca/\~hull/data.
