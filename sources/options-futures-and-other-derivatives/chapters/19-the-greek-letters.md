<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 422-453 | Chapter 19. The Greek letters | engine: OXR API -->

<!-- page 422 -->

# CHAPTER 19

![](../images/fb9bdb507582749e3dfc4ebc.png)

# The Greek Letters

A financial institution that sells an option to a client in the over-the-counter markets is faced with the problem of managing its risk. If the option happens to be the same as one that is traded on an exchange, the financial institution can neutralize its exposure by buying on the exchange the same option as it has sold. But when the option has been tailored to the needs of a client and does not correspond to the standardized products traded by exchanges, hedging the exposure is far more difficult.

In this chapter we discuss some of the alternative approaches to this problem. We cover what are commonly referred to as the “Greek letters”, or simply the “Greeks”. Each Greek letter measures a different dimension to the risk in an option position and the aim of a trader is to manage the Greeks so that all risks are acceptable. The analysis presented in this chapter is applicable to market makers in options on an exchange as well as to traders working in the over-the-counter market for financial institutions.

Toward the end of the chapter, we will consider the creation of options synthetically. This turns out to be very closely related to the hedging of options. Creating an option position synthetically is essentially the same task as hedging the opposite option position. For example, creating a long call option synthetically is the same as hedging a short position in the call option.

# 19.1 ILLUSTRATION

In the next few sections we use as an example the position of a financial institution that has sold for $300,000 a European call option on 100,000 shares of a non-dividend-paying stock. We assume that the stock price is $49, the strike price is $50, the risk-free interest rate is 5% per annum, the stock price volatility is 20% per annum, the time to maturity is 20 weeks (0.3846 years), and the expected return from the stock is 13% per annum.$^{1}$ With our usual notation, this means that

$$
S_{0}=49,\quad K=50,\quad r=0.05,\quad\sigma=0.20,\quad T=0.3846,\quad\mu=0.13
$$

The Black–Scholes–Merton price of the option is about $240,000. (This is because the

[^10]: $^{1}$ As shown in Chapters 13 and 15, the expected return is irrelevant to the pricing of an option. It is given here because it can have some bearing on the effectiveness of a hedging scheme.

<!-- page 423 -->

value of an option to buy one share is $2.40.) The financial institution has therefore sold a product for $60,000 more than its theoretical value. But it is faced with the problem of hedging the risks.$^{2}$

# 19.2 NAKED AND COVERED POSITIONS

One strategy open to the financial institution is to do nothing. This is sometimes referred to as a naked position. It is a strategy that works well if the stock price is below $50 at the end of the 20 weeks. The option then costs the financial institution nothing and it makes a profit of $300,000. A naked position works less well if the call is exercised because the financial institution then has to buy 100,000 shares at the market price prevailing in 20 weeks to cover the call. The cost to the financial institution is 100,000 times the amount by which the stock price exceeds the strike price. For example, if after 20 weeks the stock price is $60, the option costs the financial institution $1,000,000. This is considerably greater than the $300,000 charged for the option.

As an alternative to a naked position, the financial institution can adopt a covered position. This involves buying 100,000 shares as soon as the option has been sold. If the option is exercised, this strategy works well, but in other circumstances it could lead to a significant loss. For example, if the stock price drops to $40, the financial institution loses $900,000 on its stock position. This is considerably greater than the $300,000 charged for the option.$^{3}$

Neither a naked position nor a covered position provides a good hedge. If the assumptions underlying the Black–Scholes–Merton formula hold, the cost to the financial institution should always be $240,000 on average for both approaches.$^{4}$ But on any one occasion the cost is liable to range from zero to over $1,000,000. A good hedge would ensure that the cost is always close to $240,000.

# 19.3 A STOP-LOSS STRATEGY

One interesting hedging procedure that is sometimes proposed involves a stop-loss strategy. To illustrate the basic idea, consider an institution that has written a call option with strike price $K$ to buy one unit of a stock. The hedging procedure involves buying one unit of the stock as soon as its price rises above $K$ and selling it as soon as its price falls below $K$. The objective is to hold a naked position whenever the stock price is less than $K$ and a covered position whenever the stock price is greater than $K$. The procedure is designed to ensure that at time $T$ the institution owns the stock if the option closes in the money and does not own it if the option closes out of the money. In the situation illustrated in Figure 19.1, it involves buying the stock at time $t_{1}$, selling it at time $t_{2}$, buying it at time $t_{3}$, selling it at time $t_{4}$, buying it at time $t_{5}$, and delivering it at time $T$.

[^7]: $^{2}$ A call option on a non-dividend-paying stock is a convenient example with which to develop our ideas. The points that will be made apply to other types of options and to other derivatives.

[^8]: $^{3}$ Put-call parity shows that the exposure from writing a covered call is the same as the exposure from writing a naked put.

[^9]: $^{4}$ More precisely, the present value of the expected cost is $240,000 for both approaches assuming that appropriate risk-adjusted discount rates are used.

<!-- page 424 -->

*Figure 19.1 A stop-loss strategy.*

![](../images/d90d15e4f2bb6bbf3183abaf.png)

As usual, we denote the initial stock price by $S_{0}$. The cost of setting up the hedge initially is $S_{0}$ if $S_{0}>K$ and zero otherwise. It seems as though the total cost, $Q$, of writing and hedging the option is the option's initial intrinsic value:

$$
Q=\max(S_{0}-K,0)\tag{19.1}
$$

This is because all purchases and sales subsequent to time 0 are made at price $K$. If this were in fact correct, the hedging procedure would work perfectly in the absence of transaction costs. Furthermore, the cost of hedging the option would always be less than its Black–Scholes–Merton price. Thus, an investor could earn riskless profits by writing options and hedging them.

There are two key reasons why equation (19.1) is incorrect. The first is that the cash flows to the hedger occur at different times and must be discounted. The second is that purchases and sales cannot be made at exactly the same price $K$. This second point is critical. If we assume a risk-neutral world with zero interest rates, we can justify ignoring the time value of money. But we cannot legitimately assume that both purchases and sales are made at the same price. If markets are efficient, the hedger cannot know whether, when the stock price equals $K$, it will continue above or below $K$.

As a practical matter, purchases must be made at a price $K+\epsilon$ and sales must be made at a price $K-\epsilon$, for some small positive number $\epsilon$. Thus, every purchase and subsequent sale involves a cost (apart from transaction costs) of $2\epsilon$. A natural response on the part of the hedger is to monitor price movements more closely, so that $\epsilon$ is reduced. Assuming that stock prices change continuously, $\epsilon$ can be made arbitrarily small by monitoring the stock prices closely. But as $\epsilon$ is made smaller, trades tend to occur more frequently. Thus, the lower cost per trade is offset by the increased frequency of trading. As $\epsilon\to0$, the expected number of trades tends to infinity.$^{5}$

[^8]: $^{5}$ As mentioned in Section 14.2, the expected number of times a Wiener process equals any particular value in a given time interval is infinite.

<!-- page 425 -->

*Table 19.1 Performance of stop-loss strategy. The performance measure is the ratio of the standard deviation of the cost of writing the option and hedging it to the theoretical price of the option.*

<table><tr><td>Δ t (weeks)</td><td>5</td><td>4</td><td>2</td><td>1</td><td>0.5</td><td>0.25</td></tr><tr><td>Hedge performance</td><td>0.98</td><td>0.93</td><td>0.83</td><td>0.79</td><td>0.77</td><td>0.76</td></tr></table>

A stop-loss strategy, although superficially attractive, does not work particularly well as a hedging procedure. Consider its use for an out-of-the-money option. If the stock price never reaches the strike price $K$, the hedging procedure costs nothing. If the path of the stock price crosses the strike price level many times, the procedure is quite expensive. Monte Carlo simulation can be used to assess the overall performance of stop-loss hedging. This involves randomly sampling paths for the stock price and observing the results of using the procedure. Table 19.1 shows the results for the option considered in Section 19.1. It assumes that the stock price is observed at the end of time intervals of length $\Delta t$.$^{6}$ The hedge performance measure in Table 19.1 is the ratio of the standard deviation of the cost of hedging the option to the Black–Scholes–Merton price. (The cost of hedging was calculated as the cumulative cost excluding the impact of interest payments and discounting.) Each result is based on one million sample paths for the stock price. An effective hedging scheme should have a hedge performance measure close to zero. In this case, it seems to stay above 0.7 regardless of how small $\Delta t$ is. This emphasizes that the stop-loss strategy is not a good hedging procedure.

# 19.4 DELTA HEDGING

Most traders use more sophisticated hedging procedures than those mentioned so far. These involve calculating measures such as delta, gamma, and vega. In this section we consider the role played by delta.

The delta ($\Delta$) of an option was introduced in Chapter 13. It is defined as the rate of change of the option price with respect to the price of the underlying asset. It is the slope of the curve that relates the option price to the underlying asset price. Suppose that the delta of a call option on a stock is 0.6. This means that when the stock price changes by a small amount, the option price changes by about 60% of that amount. Figure 19.2 shows the relationship between a call price and the underlying stock price. When the stock price corresponds to point A, the option price corresponds to point B, and $\Delta$ is the slope of the line indicated. In general,

$$
\Delta=\frac{\partial c}{\partial S}
$$

where $c$ is the price of the call option and $S$ is the stock price.

Suppose that, in Figure 19.2, the stock price is $100 and the option price is $10. Imagine an investor who has sold call options to buy 2,000 shares of a stock (i.e., he or

[^9]: $^{6}$ The precise hedging rule used was as follows. If the stock price moves from below $K$ to above $K$ in a time interval of length $\Delta t$, it is bought at the end of the interval. If it moves from above $K$ to below $K$ in the time interval, it is sold at the end of the interval; otherwise, no action is taken.

<!-- page 426 -->

*Figure 19.2 Calculation of delta.*

![](../images/5f452a0ac23057cea94b86ff.png)

she has sold 20 call option contracts). The investor's position could be hedged by buying $0.6\times2,000=1,200$ shares. The gain (loss) on the stock position would then tend to offset the loss (gain) on the option position. For example, if the stock price goes up by $1 (producing a gain of $1,200 on the shares purchased), the option price will tend to go up by $0.6\times1=\$0.60 (producing a loss of \$1,200 on the options written); if the stock price goes down by $1 (producing a loss of \$1,200 on the shares purchased), the option price will tend to go down by \$0.60 (producing a gain of \$1,200 on the options written).

In this example, the delta of the trader's short position in 2,000 options is

$$
0.6\times(-2,000)=-1,200
$$

This means that the trader loses $1,200\Delta S$ on the option position when the stock price increases by $\Delta S$. The delta of one share of the stock is $1.0$, so that the long position in $1,200$ shares has a delta of $+1,200$. The delta of the trader's overall position is, therefore, zero. The delta of the stock position offsets the delta of the option position. A position with a delta of zero is referred to as delta neutral.

It is important to realize that, since the delta of an option does not remain constant, the trader’s position remains delta hedged (or delta neutral) for only a relatively short period of time. The hedge has to be adjusted periodically. This is known as rebalancing. In our example, by the end of 1 day the stock price might have increased to \$110. As indicated by Figure 19.2, an increase in the stock price leads to an increase in delta. Suppose that delta rises from 0.60 to 0.65. An extra $0.05\times2,000=100$ shares would then have to be purchased to maintain the hedge. A procedure such as this, where the hedge is adjusted on a regular basis, is referred to as dynamic hedging. It can be contrasted with static hedging, where a hedge is set up initially and never adjusted. Static hedging is sometimes also referred to as “hedge-and-forget.”

Delta is closely related to the Black–Scholes–Merton analysis. As explained in Chapter 15, the Black–Scholes–Merton differential equation can be derived by setting up a riskless portfolio consisting of a position in an option on a stock and a position in

<!-- page 427 -->

the stock. Expressed in terms of $\Delta$, the portfolio is

-1: option

$+\Delta$: shares of the stock.

Using our new terminology, we can say that options can be valued by setting up a delta-neutral position and arguing that the return on the position should (instantaneously) be the risk-free interest rate.

# Delta of European Stock Options

For a European call option on a non-dividend-paying stock, it can be shown (see Problem 15.17) that

$$
\Delta(\text{call})=N(d_{1})
$$

where $d_{1}$ is defined as in equation (15.20) and $N(x)$ is the cumulative distribution function for a standard normal distribution. The formula gives the delta of a long position in one call option. The delta of a short position in one call option is $-N(d_{1})$. Using delta hedging for a short position in a European call option involves maintaining a long position of $N(d_{1})$ for each option sold. Similarly, using delta hedging for a long position in a European call option involves maintaining a short position of $N(d_{1})$ shares for each option purchased.

For a European put option on a non-dividend-paying stock, delta is given by

$$
\Delta(\text{put})=N(d_{1})-1
$$

Delta is negative, which means that a long position in a put option should be hedged with a long position in the underlying stock, and a short position in a put option should be hedged with a short position in the underlying stock. Figure 19.3 shows the variation of the delta of a call option and a put option with the stock price. Figure 19.4 shows the variation of delta with the time to maturity for in-the-money, at-the-money, and out-of-the-money call options.

*Figure 19.3 Variation of delta with stock price for (a) a call option and (b) a put option on a non-dividend-paying stock.*

![](../images/ecebb53f4536c8fde95c7f69.png)

*(a)*

![](../images/b48c1f11659ae63bccb3ce1b.png)

*(b)*

<!-- page 428 -->

*Figure 19.4 Typical patterns for variation of delta with time to maturity for a call option.*

![](../images/7c4d277674e8badd281a477e.png)

# Example 19.1

Consider again the call option on a non-dividend-paying stock in Section 19.1 where the stock price is $49, the strike price is $50, the risk-free rate is $5\%$, the time to maturity is 20 weeks ($=0.3846$ years), and the volatility is $20\%$. In this case,

$$
d_{1}=\frac{\ln(49/50)+(0.05+0.2^{2}/2)\times0.3846}{0.2\times\sqrt{0.3846}}=0.0542
$$

Delta is $N(d_{1})$, or 0.522. When the stock price changes by $\Delta S$, the option price changes by $0.522\Delta S$.

# Dynamic Aspects of Delta Hedging

Tables 19.2 and 19.3 provide two examples of the operation of delta hedging for the example in Section 19.1, where 100,000 call options are sold. The hedge is assumed to be adjusted or rebalanced weekly. The initial value of delta for a single option is calculated in Example 19.1 as 0.522. This means that the delta of the option position is initially $-100,000\times0.522$, or $-52,200$. As soon as the option is written, $2,557,800 must be borrowed to buy 52,200 shares at a price of $49$ to create a delta-neutral position. The rate of interest is 5%. An interest cost of approximately $2,500 is therefore incurred in the first week.

In Table 19.2, the stock price falls by the end of the first week to $48.12. The delta of the option declines to 0.458, so that the new delta of the option position is -45,800. This means that 6,400 of the shares initially purchased are sold to maintain the delta-neutral hedge. The strategy realizes $308,000 in cash, and the cumulative borrowings at the end of Week 1 are reduced to $2,252,300. During the second week, the stock price

<!-- page 429 -->

*Table 19.2 Simulation of delta hedging. Option closes in the money and cost of hedging is $263,300.*

<table><tr><td>Week</td><td>Stock price</td><td>Delta</td><td>Shares purchased</td><td>Cost of shares purchased ($000)</td><td>Cumulative cost including interest ($000)</td><td>Interest cost ($000)</td></tr><tr><td>0</td><td>49.00</td><td>0.522</td><td>52,200</td><td>2,557.8</td><td>2,557.8</td><td>2.5</td></tr><tr><td>1</td><td>48.12</td><td>0.458</td><td>(6,400)</td><td>(308.0)</td><td>2,252.3</td><td>2.2</td></tr><tr><td>2</td><td>47.37</td><td>0.400</td><td>(5,800)</td><td>(274.7)</td><td>1,979.8</td><td>1.9</td></tr><tr><td>3</td><td>50.25</td><td>0.596</td><td>19,600</td><td>984.9</td><td>2,966.6</td><td>2.9</td></tr><tr><td>4</td><td>51.75</td><td>0.693</td><td>9,700</td><td>502.0</td><td>3,471.5</td><td>3.3</td></tr><tr><td>5</td><td>53.12</td><td>0.774</td><td>8,100</td><td>430.3</td><td>3,905.1</td><td>3.8</td></tr><tr><td>6</td><td>53.00</td><td>0.771</td><td>(300)</td><td>(15.9)</td><td>3,893.0</td><td>3.7</td></tr><tr><td>7</td><td>51.87</td><td>0.706</td><td>(6,500)</td><td>(337.2)</td><td>3,559.5</td><td>3.4</td></tr><tr><td>8</td><td>51.38</td><td>0.674</td><td>(3,200)</td><td>(164.4)</td><td>3,398.5</td><td>3.3</td></tr><tr><td>9</td><td>53.00</td><td>0.787</td><td>11,300</td><td>598.9</td><td>4,000.7</td><td>3.8</td></tr><tr><td>10</td><td>49.88</td><td>0.550</td><td>(23,700)</td><td>(1,182.2)</td><td>2,822.3</td><td>2.7</td></tr><tr><td>11</td><td>48.50</td><td>0.413</td><td>(13,700)</td><td>(664.4)</td><td>2,160.6</td><td>2.1</td></tr><tr><td>12</td><td>49.88</td><td>0.542</td><td>12,900</td><td>643.5</td><td>2,806.2</td><td>2.7</td></tr><tr><td>13</td><td>50.37</td><td>0.591</td><td>4,900</td><td>246.8</td><td>3,055.7</td><td>2.9</td></tr><tr><td>14</td><td>52.13</td><td>0.768</td><td>17,700</td><td>922.7</td><td>3,981.3</td><td>3.8</td></tr><tr><td>15</td><td>51.88</td><td>0.759</td><td>(900)</td><td>(46.7)</td><td>3,938.4</td><td>3.8</td></tr><tr><td>16</td><td>52.87</td><td>0.865</td><td>10,600</td><td>560.4</td><td>4,502.6</td><td>4.3</td></tr><tr><td>17</td><td>54.87</td><td>0.978</td><td>11,300</td><td>620.0</td><td>5,126.9</td><td>4.9</td></tr><tr><td>18</td><td>54.62</td><td>0.990</td><td>1,200</td><td>65.5</td><td>5,197.3</td><td>5.0</td></tr><tr><td>19</td><td>55.87</td><td>1.000</td><td>1,000</td><td>55.9</td><td>5,258.2</td><td>5.1</td></tr><tr><td>20</td><td>57.25</td><td>1.000</td><td>0</td><td>0.0</td><td>5,263.3</td><td></td></tr></table>

reduces to $47.37, delta declines again, and so on. Toward the end of the life of the option, it becomes apparent that the option will be exercised and the delta of the option approaches 1.0. By Week 20, therefore, the hedger has a fully covered position. The hedger receives $5 million for the stock held, so that the total cost of writing the option and hedging it is $263,300.

Table 19.3 illustrates an alternative sequence of events such that the option closes out of the money. As it becomes clear that the option will not be exercised, delta approaches zero. By Week 20 the hedger has a naked position and has incurred costs totaling $256,600.

In Tables 19.2 and 19.3, the costs of hedging the option, when discounted to the beginning of the period, are close to but not exactly the same as the Black–Scholes–Merton price of $240,000. If the hedging worked perfectly, the cost of hedging would, after discounting, be exactly equal to the Black–Scholes–Merton price for every simulated stock price path. The reason for the variation in the cost of hedging is that the hedge is rebalanced only once a week. As rebalancing takes place more frequently, the variation in the cost of hedging is reduced. Of course, the examples in Tables 19.2 and 19.3 are idealized in that they assume that the volatility is constant and there are no transaction costs.

<!-- page 430 -->

*Table 19.3 Simulation of delta hedging. Option closes out of the money and cost of hedging is $256,600.*

<table><tr><td>Week</td><td>Stock price</td><td>Delta</td><td>Shares purchased</td><td>Cost of shares purchased ($000)</td><td>Cumulative cost including interest ($000)</td><td>Interest cost ($000)</td></tr><tr><td>0</td><td>49.00</td><td>0.522</td><td>52,200</td><td>2,557.8</td><td>2,557.8</td><td>2.5</td></tr><tr><td>1</td><td>49.75</td><td>0.568</td><td>4,600</td><td>228.9</td><td>2,789.2</td><td>2.7</td></tr><tr><td>2</td><td>52.00</td><td>0.705</td><td>13,700</td><td>712.4</td><td>3,504.3</td><td>3.4</td></tr><tr><td>3</td><td>50.00</td><td>0.579</td><td>(12,600)</td><td>(630.0)</td><td>2,877.7</td><td>2.8</td></tr><tr><td>4</td><td>48.38</td><td>0.459</td><td>(12,000)</td><td>(580.6)</td><td>2,299.9</td><td>2.2</td></tr><tr><td>5</td><td>48.25</td><td>0.443</td><td>(1,600)</td><td>(77.2)</td><td>2,224.9</td><td>2.1</td></tr><tr><td>6</td><td>48.75</td><td>0.475</td><td>3,200</td><td>156.0</td><td>2,383.0</td><td>2.3</td></tr><tr><td>7</td><td>49.63</td><td>0.540</td><td>6,500</td><td>322.6</td><td>2,707.9</td><td>2.6</td></tr><tr><td>8</td><td>48.25</td><td>0.420</td><td>(12,000)</td><td>(579.0)</td><td>2,131.5</td><td>2.1</td></tr><tr><td>9</td><td>48.25</td><td>0.410</td><td>(1,000)</td><td>(48.2)</td><td>2,085.4</td><td>2.0</td></tr><tr><td>10</td><td>51.12</td><td>0.658</td><td>24,800</td><td>1,267.8</td><td>3,355.2</td><td>3.2</td></tr><tr><td>11</td><td>51.50</td><td>0.692</td><td>3,400</td><td>175.1</td><td>3,533.5</td><td>3.4</td></tr><tr><td>12</td><td>49.88</td><td>0.542</td><td>(15,000)</td><td>(748.2)</td><td>2,788.7</td><td>2.7</td></tr><tr><td>13</td><td>49.88</td><td>0.538</td><td>(400)</td><td>(20.0)</td><td>2,771.4</td><td>2.7</td></tr><tr><td>14</td><td>48.75</td><td>0.400</td><td>(13,800)</td><td>(672.7)</td><td>2,101.4</td><td>2.0</td></tr><tr><td>15</td><td>47.50</td><td>0.236</td><td>(16,400)</td><td>(779.0)</td><td>1,324.4</td><td>1.3</td></tr><tr><td>16</td><td>48.00</td><td>0.261</td><td>2,500</td><td>120.0</td><td>1,445.7</td><td>1.4</td></tr><tr><td>17</td><td>46.25</td><td>0.062</td><td>(19,900)</td><td>(920.4)</td><td>526.7</td><td>0.5</td></tr><tr><td>18</td><td>48.13</td><td>0.183</td><td>12,100</td><td>582.4</td><td>1,109.6</td><td>1.1</td></tr><tr><td>19</td><td>46.63</td><td>0.007</td><td>(17,600)</td><td>(820.7)</td><td>290.0</td><td>0.3</td></tr><tr><td>20</td><td>48.12</td><td>0.000</td><td>(700)</td><td>(33.7)</td><td>256.6</td><td></td></tr></table>

Table 19.4 shows statistics on the performance of delta hedging obtained from one million random stock price paths in our example. The performance measure is calculated similarly to Table 19.1 as the ratio of the standard deviation of the cost of hedging the option to the Black–Scholes–Merton price of the option. It is clear that delta hedging is a great improvement over a stop-loss strategy. Unlike a stop-loss strategy, the performance of a delta-hedging strategy gets steadily better as the hedge is monitored more frequently.

*Table 19.4 Performance of delta hedging. The performance measure is the ratio of the standard deviation of the cost of writing the option and hedging it to the theoretical price of the option.*

<table><tr><td>Time between hedge rebalancing (weeks):</td><td>5</td><td>4</td><td>2</td><td>1</td><td>0.5</td><td>0.25</td></tr><tr><td>Performance measure:</td><td>0.42</td><td>0.38</td><td>0.28</td><td>0.21</td><td>0.16</td><td>0.13</td></tr></table>

<!-- page 431 -->

Delta hedging aims to keep the value of the financial institution's position as close to unchanged as possible. Initially, the value of the written option is $240,000. In the situation depicted in Table 19.2, the value of the option can be calculated as $414,500 in Week 9. Thus, the financial institution has lost $174,500 on its short option position. Its cash position, as measured by the cumulative cost, is $1,442,900 worse in Week 9 than in Week 0. The value of the shares held has increased from $2,557,800 to $4,171,100. The net effect of all this is that the value of the financial institution's position has changed by only $4,100 between Week 0 and Week 9.

# Where the Cost Comes From

The delta-hedging procedure in Tables 19.2 and 19.3 creates the equivalent of a long position in the option. This neutralizes the short position the financial institution created by writing the option. As the tables illustrate, delta hedging a short position generally involves selling stock just after the price has gone down and buying stock just after the price has gone up. It might be termed a buy-high, sell-low trading strategy! The average cost of \$240,000 comes from the present value of the difference between the price at which stock is purchased and the price at which it is sold.

# Delta of a Portfolio

The delta of a portfolio of options or other derivatives dependent on a single asset whose price is $S$ is

$$
\frac{\partial\Pi}{\partial S}
$$

where $\Pi$ is the value of the portfolio.

The delta of the portfolio can be calculated from the deltas of the individual options in the portfolio. If a portfolio consists of a quantity $w_{i}$ of option $i$ ($1\leq i\leq n$), the delta of the portfolio is given by

$$
\Delta=\sum_{i=1}^{n}w_{i}\Delta_{i}
$$

where $\Delta_{i}$ is the delta of the $i$th option. The formula can be used to calculate the position in the underlying asset necessary to make the delta of the portfolio zero. When this position has been taken, the portfolio is referred to as being delta neutral.
Suppose a financial institution has the following three positions in options on a stock:

1. A long position in 100,000 call options with strike price $55 and an expiration date in 3 months. The delta of each option is 0.533.

2. A short position in 200,000 call options with strike price $56 and an expiration date in 5 months. The delta of each option is 0.468.

3. A short position in 50,000 put options with strike price $56 and an expiration date in 2 months. The delta of each option is $-0.508.

The delta of the whole portfolio is

$$
100,000\times0.533-200,000\times0.468-50,000\times(-0.508)=-14,900
$$

This means that the portfolio can be made delta neutral by buying 14,900 shares.

<!-- page 432 -->

# Transaction Costs

Derivatives dealers usually rebalance their positions once a day to maintain delta neutrality. When the dealer has a small number of options on a particular asset, this is liable to be prohibitively expensive because of the bid–offer spreads the dealer is subject to on trades. For a large portfolio of options, it is more feasible. Only one trade in the underlying asset is necessary to zero out delta for the whole portfolio. The bid–offer spread transaction costs are absorbed by the profits on many different trades.

# 19.5 THETA

The theta ($\Theta$) of a portfolio of options is the rate of change of the value of the portfolio with respect to the passage of time with all else remaining the same. Theta is sometimes referred to as the time decay of the portfolio. For a European call option on a non-dividend-paying stock, it can be shown from the Black–Scholes–Merton formula (see Problem 15.17) that

$$
\Theta(\text{call})=-\frac{S_{0}N'(d_{1})\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_{2})
$$

where $d_{1}$ and $d_{2}$ are defined as in equation (15.20) and

$$
N'(x)=\frac{1}{\sqrt{2\pi}}e^{-x^2/2}\tag{19.2}
$$

is the probability density function for a standard normal distribution.

For a European put option on the stock,

$$
\Theta(\text{put})=-\frac{S_{0}N'(d_{1})\sigma}{2\sqrt{T}}+rKe^{-rT}N(-d_{2})
$$

Because $N(-d_{2})=1-N(d_{2})$, the theta of a put exceeds the theta of the corresponding call by $rKe^{-rT}$.

In these formulas, time is measured in years. Usually, when theta is quoted, time is measured in days, so that theta is the change in the portfolio value when 1 day passes with all else remaining the same. We can measure theta either “per calendar day” or “per trading day”. To obtain the theta per calendar day, the formula for theta must be divided by 365; to obtain theta per trading day, it must be divided by 252. (DerivaGem measures theta per calendar day.)

# Example 19.2

As in Example 19.1, consider a call option on a non-dividend-paying stock where the stock price is $49, the strike price is $50, the risk-free rate is $5\%,$ the time to maturity is $20$ weeks ($=0.3846$ years), and the volatility is $20\%$. In this case, $S_{0}=49$, $K=50$, $r=0.05$, $\sigma=0.2$, and $T=0.3846$.

The option's theta is

$$
-\frac{S_{0}N'(d_{1})\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_{2})=-4.31
$$

The theta is $-4.31/365=-0.0118$ per calendar day, or $-4.31/252=-0.0171$ per trading day.

<!-- page 433 -->

*Figure 19.5 Variation of theta of a European call option with stock price.*

![](../images/7d7a22eb59d64136463d5748.png)

Theta is usually negative for an option.$^{7}$ This is because, as time passes with all else remaining the same, the option tends to become less valuable. The variation of $\Theta$ with stock price for a call option on a stock is shown in Figure 19.5. When the stock price is very low, theta is close to zero. For an at-the-money call option, theta is large and negative. As the stock price becomes larger, theta tends to $-rKe^{-rT}$. Figure 19.6 shows typical patterns for the variation of $\Theta$ with the time to maturity for in-the-money, at-the-money, and out-of-the-money call options.

*Figure 19.6 Typical patterns for variation of theta of a European call option with time to maturity.*

![](../images/13660708b4c00ac9b6763dc5.png)

[^5]: $^{7}$ An exception to this could be an in-the-money European put option on a non-dividend-paying stock or an in-the-money European call option on a currency with a very high interest rate.

<!-- page 434 -->

Theta is not the same type of hedge parameter as delta. There is uncertainty about the future stock price, but there is no uncertainty about the passage of time. It makes sense to hedge against changes in the price of the underlying asset, but it does not make any sense to hedge against the passage of time. In spite of this, many traders regard theta as a useful descriptive statistic for a portfolio. This is because, as we shall see later, in a delta-neutral portfolio theta is a proxy for gamma.

# 19.6 GAMMA

The gamma ($\Gamma$) of a portfolio of options on an underlying asset is the rate of change of the portfolio's delta with respect to the price of the underlying asset. It is the second partial derivative of the portfolio with respect to asset price:

$$
\Gamma=\frac{\partial^{2}\Pi}{\partial S^{2}}
$$

If gamma is small, delta changes slowly, and adjustments to keep a portfolio delta neutral need to be made only relatively infrequently. However, if gamma is highly negative or highly positive, delta is very sensitive to the price of the underlying asset. It is then quite risky to leave a delta-neutral portfolio unchanged for any length of time. Figure 19.7 illustrates this point. When the stock price moves from $S$ to $S'$, delta hedging assumes that the option price moves from $C$ to $C'$, when in fact it moves from $C$ to $C''$. The difference between $C'$ and $C''$ leads to a hedging error. The size of the error depends on the curvature of the relationship between the option price and the stock price. Gamma measures this curvature.

Suppose that $\Delta S$ is the price change of an underlying asset during a small interval of time, $\Delta t$, and $\Delta\Pi$ is the corresponding price change in the portfolio. The appendix at the end of this chapter shows that, if terms of order higher than $\Delta t$ are ignored,

$$
\Delta\Pi=\Theta\Delta t+\frac{1}{2}\Gamma\Delta S^{2}\tag{19.3}
$$

for a delta-neutral portfolio, where $\Theta$ is the theta of the portfolio. Figure 19.8 shows the

*Figure 19.7 Hedging error introduced by nonlinearity.*

![](../images/7eda8eefda93e07329a525f2.png)

<!-- page 435 -->

*Figure 19.8 Relationship between $\Delta\Pi$ and $\Delta S$ in time $\Delta t$ for a delta-neutral portfolio with (a) slightly positive gamma, (b) large positive gamma, (c) slightly negative gamma, and (d) large negative gamma.*

![](../images/0196ddd488957f8934a2172d.png)

*(a)*

![](../images/94a045f1dbdeaf366e24ff13.png)

*(b)*

![](../images/205217e893406d545d457904.png)

*(c)*

![](../images/62a983fd81afae573c7d5e01.png)

*(d)*

nature of this relationship between $\Delta\Pi$ and $\Delta S$. When gamma is positive, theta tends to be negative. The portfolio declines in value if there is no change in $S$, but increases in value if there is a large positive or negative change in $S$. When gamma is negative, theta tends to be positive and the reverse is true: the portfolio increases in value if there is no change in $S$ but decreases in value if there is a large positive or negative change in $S$. As the absolute value of gamma increases, the sensitivity of the value of the portfolio to $S$ increases.

# Example 19.3

Suppose that the gamma of a delta-neutral portfolio of options on an asset is $-10,000$. Equation (19.3) shows that, if a change of $+2$ or $-2$ in the price of the asset occurs over a short period of time, there is an unexpected decrease in the value of the portfolio of approximately $0.5\times10,000\times2^{2}=\$20,000$.

# Making a Portfolio Gamma Neutral

A position in the underlying asset has zero gamma and cannot be used to change the gamma of a portfolio. What is required is a position in an instrument such as an option that is not linearly dependent on the underlying asset.

<!-- page 436 -->

Suppose that a delta-neutral portfolio has a gamma equal to $\Gamma$, and a traded option has a gamma equal to $\Gamma_{T}$. If the number of traded options added to the portfolio is $w_{T}$, the gamma of the portfolio is

$$
w_{T}\Gamma_{T}+\Gamma
$$

Hence, the position in the traded option necessary to make the portfolio gamma neutral is $-\Gamma/\Gamma_{T}$. Including the traded option is likely to change the delta of the portfolio, so the position in the underlying asset then has to be changed to maintain delta neutrality. Note that the portfolio is gamma neutral only for a short period of time. As time passes, gamma neutrality can be maintained only if the position in the traded option is adjusted so that it is always equal to $-\Gamma/\Gamma_{T}$.

Making a portfolio gamma neutral as well as delta-neutral can be regarded as a correction for the hedging error illustrated in Figure 19.7. Delta neutrality provides protection against relatively small stock price moves between rebalancing. Gamma neutrality provides protection against larger movements in this stock price between hedge rebalancing. Suppose that a portfolio is delta neutral and has a gamma of $-3,000$. The delta and gamma of a particular traded call option are 0.62 and 1.50, respectively. The portfolio can be made gamma neutral by including in the portfolio a long position of

$$
\frac{3,000}{1.5}=2,000
$$

in the call option. However, the delta of the portfolio will then change from zero to $2,000\times0.62=1,240$. Therefore 1,240 units of the underlying asset must be sold from the portfolio to keep it delta neutral.

# Calculation of Gamma

For a European call or put option on a non-dividend-paying stock, the gamma is given by

$$
\Gamma=\frac{N'(d_{1})}{S_{0}\sigma\sqrt{T}}
$$

*Figure 19.9 Variation of gamma with stock price for an option.*

![](../images/26238127cdf8f5a303ee615d.png)

<!-- page 437 -->

*Figure 19.10 Variation of gamma with time to maturity for a stock option.*

![](../images/77ca50bf431fa9497a26af92.png)

where $d_{1}$ is defined as in equation (15.20) and $N'(x)$ is as given by equation (19.2). The gamma of a long position is always positive and varies with $S_{0}$ in the way indicated in Figure 19.9. The variation of gamma with time to maturity for out-of-the-money, at-the-money, and in-the-money options is shown in Figure 19.10. For an at-the-money option, gamma increases as the time to maturity decreases. Short-life at-the-money options have very high gammas, which means that the value of the option holder's position is highly sensitive to jumps in the stock price.

# Example 19.4

As in Example 19.1, consider a call option on a non-dividend-paying stock where the stock price is $49, the strike price is $50, the risk-free rate is $5\%,$ the time to maturity is $20$ weeks ($=0.3846$ years), and the volatility is $20\%$. In this case, $S_{0}=49$, $K=50$, $r=0.05$, $\sigma=0.2$, and $T=0.3846$.

The option's gamma is

$$
\frac{N'(d_{1})}{S_{0}\sigma\sqrt{T}}=0.066
$$

When the stock price changes by $\Delta S$, the delta of the option changes by $0.066\Delta S$.

# 19.7 RELATIONSHIP BETWEEN DELTA, THETA, AND GAMMA

The price of a single derivative dependent on a non-dividend-paying stock must satisfy the differential equation (15.16). It follows that the value of $\Pi$ of a portfolio of such

<!-- page 438 -->

derivatives also satisfies the differential equation

$$
\frac{\partial\Pi}{\partial t}+rS\frac{\partial\Pi}{\partial S}+\frac{1}{2}\sigma^{2}S^{2}\frac{\partial^{2}\Pi}{\partial S^{2}}=r\Pi
$$

Since

$$
\Theta=\frac{\partial\Pi}{\partial t},\qquad\Delta=\frac{\partial\Pi}{\partial S},\qquad\Gamma=\frac{\partial^{2}\Pi}{\partial S^{2}}
$$

it follows that

$$
\Theta+rS\Delta+\frac{1}{2}\sigma^{2}S^{2}\Gamma=r\Pi\tag{19.4}
$$

Similar results can be produced for other underlying assets (see Problem 19.19).
For a delta-neutral portfolio, $\Delta=0$ and

$$
\Theta+\frac{1}{2}\sigma^{2}S^{2}\Gamma=r\Pi
$$

This shows that, when $\Theta$ is large and positive, gamma of a portfolio tends to be large and negative, and vice versa. This is consistent with the way in which Figure 19.8 has been drawn and explains why theta can to some extent be regarded as a proxy for gamma in a delta-neutral portfolio.

# 19.8 VEGA

Up to now we have implicitly assumed that the volatility of the asset underlying a derivative is constant. In practice, volatilities change over time. This means that the value of a derivative is liable to change because of movements in volatility as well as because of changes in the asset price and the passage of time.

The vega of a portfolio of derivatives, $\mathcal{V}$, is the rate of change of the value of the portfolio with respect to the volatility of the underlying asset.$^{8}$

$$
\mathcal{V}=\frac{\partial\Pi}{\partial\sigma}
$$

If vega is highly positive or highly negative, the portfolio's value is very sensitive to small changes in volatility. If it is close to zero, volatility changes have relatively little impact on the value of the portfolio.

A position in the underlying asset has zero vega. However, the vega of a portfolio can be changed, similarly to the way gamma can be changed, by adding a position in a traded option. If $\mathcal{V}$ is the vega of the portfolio and $\mathcal{V}_{T}$ is the vega of a traded option, a position of $-\mathcal{V}/\mathcal{V}_{T}$ in the traded option makes the portfolio instantaneously vega neutral. Unfortunately, a portfolio that is gamma neutral will not in general be vega neutral, and vice versa. If a hedger requires a portfolio to be both gamma and vega neutral, at least two traded derivatives dependent on the underlying asset must usually be used.

# Example 19.5

Consider a portfolio that is delta neutral, with a gamma of $-5,000$ and a vega of $-8,000$. The options shown in the following table can be traded. The portfolio can

[^19]: ^{8} Vega is the name given to one of the “Greek letters” in option pricing, but it is not one of the letters in the Greek alphabet.

<!-- page 439 -->

be made vega neutral by including a long position in 4,000 of Option 1. This would increase delta to 2,400 and require that 2,400 units of the asset be sold to maintain delta neutrality. The gamma of the portfolio would change from $-5,000$ to $-3,000$.

<table><tr><td></td><td>Delta</td><td>Gamma</td><td>Vega</td></tr><tr><td>Portfolio</td><td>0</td><td>-5000</td><td>-8000</td></tr><tr><td>Option 1</td><td>0.6</td><td>0.5</td><td>2.0</td></tr><tr><td>Option 2</td><td>0.5</td><td>0.8</td><td>1.2</td></tr></table>

To make the portfolio gamma and vega neutral, both Option 1 and Option 2 can be used. If $w_{1}$ and $w_{2}$ are the quantities of Option 1 and Option 2 that are added to the portfolio, we require that

$$
-5,000+0.5w_{1}+0.8w_{2}=0
$$

and

$$
-8,000+2.0w_{1}+1.2w_{2}=0
$$

The solution to these equations is $w_{1}=400$, $w_{2}=6,000$. The portfolio can therefore be made gamma and vega neutral by including 400 of Option 1 and 6,000 of Option 2. The delta of the portfolio, after the addition of the positions in the two traded options, is $400\times0.6+6,000\times0.5=3,240$. Hence, 3,240 units of the asset would have to be sold to maintain delta neutrality.

For a European call or put option on a non-dividend-paying stock, vega is given by

$$
\mathcal{V}=S_{0}\sqrt{T}N'(d_{1})
$$

where $d_{1}$ is defined as in equation (15.20). The formula for $N'(x)$ is given in equation (19.2). The vega of a long position in a European or American option is always positive. The general way in which vega varies with $S_{0}$ is shown in Figure 19.11.

# Example 19.6

As in Example 19.1, consider a call option on a non-dividend-paying stock where the stock price is $49, the strike price is $50, the risk-free rate is $5\%$, the time to maturity is $20$ weeks ($=0.3846$ years), and the volatility is $20\%$. In this case, $S_{0}=49$, $K=50$, $r=0.05$, $\sigma=0.2$, and $T=0.3846$.

The option's vega is

$$
S_{0}\sqrt{T}N'(d_{1})=12.1
$$

Thus a 1% (0.01) increase in the volatility from (20% to 21%) increases the value of the option by approximately $0.01\times12.1=0.121$.

Calculating vega from the Black–Scholes–Merton model and its extensions may seem strange because one of the assumptions underlying the model is that volatility is constant. It would be theoretically more correct to calculate vega from a model in which volatility is assumed to be stochastic. However, it turns out that the vega calculated from a stochastic volatility model is very similar to the Black–Scholes–Merton vega, so the practice of calculating vega from a model in which volatility is constant works reasonably well.$^{9}$

[^17]: $^{9}$ See J. C. Hull and A. White, “The Pricing of Options on Assets with Stochastic Volatilities,” Journal of Finance 42 (June 1987): 281–300; J. C. Hull and A. White, “An Analysis of the Bias in Option Pricing Caused by a Stochastic Volatility,” Advances in Futures and Options Research 3 (1988): 27–61.

<!-- page 440 -->

*Figure 19.11 Variation of vega with stock price for an option.*

![](../images/b12a3ec9b307d2a4b2581b87.png)

Gamma neutrality protects against large changes in the price of the underlying asset between hedge rebalancing. Vega neutrality protects against a variable $\sigma$. As might be expected, whether it is best to use an available traded option for vega or gamma hedging depends on the time between hedge rebalancing and the volatility of the volatility.$^{10}$

When volatilities change, the implied volatilities of short-dated options tend to change by more than the implied volatilities of long-dated options. The vega of a portfolio is therefore often calculated by changing the volatilities of long-dated options by less than that of short-dated options. One way of doing this is discussed in Section 23.6.

# 19.9 RHO

The rho of a portfolio of options is the rate of change of the value of the portfolio with respect to the interest rate:

$$
\frac{\partial\Pi}{\partial r}
$$

It measures the sensitivity of the value of a portfolio to a change in the interest rate when all else remains the same. For a European call option on a non-dividend-paying stock,

$$
\text{rho (call)}=KTe^{-rT}N(d_{2})
$$

where $d_{2}$ is defined as in equation (15.20). For a European put option,

$$
\text{rho (put)}=-KTe^{-rT}N(-d_{2})
$$

# Example 19.7

As in Example 19.1, consider a call option on a non-dividend-paying stock where the stock price is $49, the strike price is $50, the risk-free rate is $5\%$, the time to maturity is $20$ weeks ($=0.3846$ years), and the volatility is $20\%$. In this case, $S_{0}=49$, $K=50$, $r=0.05$, $\sigma=0.2$, and $T=0.3846$.

[^13]: $^{10}$ For a discussion of this issue, see J.C. Hull and A. White, “Hedging the Risks from Writing Foreign Currency Options,” Journal of International Money and Finance 6 (June 1987): 131–52.

<!-- page 441 -->

# Business Snapshot 19.1 Dynamic Hedging in Practice

In a typical arrangement at a financial institution, the responsibility for a portfolio of derivatives dependent on a particular underlying asset is assigned to one trader or to a group of traders working together. For example, one trader at Goldman Sachs might be assigned responsibility for all derivatives dependent on the value of the Australian dollar. A computer system calculates the value of the portfolio and Greek letters for the portfolio. Limits are defined for each Greek letter and special permission is required if a trader wants to exceed a limit at the end of a trading day.

The delta limit is often expressed as the equivalent maximum position in the underlying asset. For example, the delta limit of Goldman Sachs for a stock might be $1 million. If the stock price is $50, this means that the absolute value of delta as we have calculated it can be no more than 20,000. The vega limit is usually expressed as a maximum dollar exposure per 1% change in the volatility.

As a matter of course, options traders make themselves delta neutral—or close to delta neutral—at the end of each day. Gamma and vega are monitored, but are not usually managed on a daily basis. Financial institutions often find that their business with clients involves writing options and that as a result they accumulate negative gamma and vega. They are then always looking out for opportunities to manage their gamma and vega risks by buying options at competitive prices.

There is one aspect of an options portfolio that mitigates problems of managing gamma and vega somewhat. Options are often close to the money when they are first sold, so that they have relatively high gammas and vegas. But after some time has elapsed, the underlying asset price has often changed enough for them to become deep out of the money or deep in the money. Their gammas and vegas are then very small and of little consequence. A nightmare scenario for an options trader is where written options remain very close to the money as the maturity date is approached.

The option's rho is

$$
KTe^{-rT}N(d_{2})=8.91
$$

This means that a 1% (0.01) increase in the risk-free rate (from 5% to 6%) increases the value of the option by approximately $0.01\times8.91=0.0891$.

# 19.10 THE REALITIES OF HEDGING

In an ideal world, traders working for financial institutions would be able to rebalance their portfolios very frequently in order to maintain all Greeks equal to zero. In practice, this is not possible. When managing a large portfolio dependent on a single underlying asset, traders usually make delta zero, or close to zero, at least once a day by trading the underlying asset. Unfortunately, a zero gamma and a zero vega are less easy to achieve because it is difficult to find options or other nonlinear derivatives that can be traded in the volume required at competitive prices. Business Snapshot 19.1 provides a discussion of how dynamic hedging is organized at financial institutions.

As already mentioned, there are big economies of scale in trading derivatives. Maintaining delta neutrality for a small number of options on an asset by trading

<!-- page 442 -->

daily is usually not economically feasible because of trading costs.$^{11}$ But when a derivatives dealer maintains delta neutrality for a large portfolio of options on an asset, the trading costs per option hedged are likely to be much more reasonable.

# 19.11 SCENARIO ANALYSIS

In addition to monitoring risks such as delta, gamma, and vega, option traders often also carry out a scenario analysis. The analysis involves calculating the gain or loss on their portfolio over a specified period under a variety of different scenarios. The time period chosen is likely to depend on the liquidity of the instruments. The scenarios can be either chosen by management or generated by a model.

Consider a bank with a portfolio of options on a foreign currency. There are two main variables on which the value of the portfolio depends. These are the exchange rate and the exchange-rate volatility. Suppose that the exchange rate is currently 1.0000 and its volatility is 10% per annum. The bank could calculate a table such as Table 19.5 showing the profit or loss experienced during a 2-week period under different scenarios. This table considers seven different exchange rates and three different volatilities. Because a one-standard-deviation move in the exchange rate during a 2-week period is about 0.02, the exchange rate moves considered are approximately zero, one, two, and three standard deviations.

In Table 19.5, the greatest loss is in the lower right corner of the table. The loss corresponds to the volatility increasing to 12% and the exchange rate moving up to 1.06. Usually the greatest loss in a table such as Table 19.5 occurs at one of the corners, but this is not always so. Consider, for example, the situation where a bank's portfolio consists of a short position in a butterfly spread (see Section 12.3). The greatest loss will be experienced if the exchange rate stays where it is.

# 19.12 EXTENSION OF FORMULAS

The formulas produced so far for delta, theta, gamma, vega, and rho have been for a European option on a non-dividend-paying stock. Table 19.6 shows how they change

*Table 19.5 Profit or loss realized in 2 weeks under different scenarios ($ million).*

<table><tr><td rowspan="2">Volatility</td><td colspan="7">Exchange rate</td></tr><tr><td>0.94</td><td>0.96</td><td>0.98</td><td>1.00</td><td>1.02</td><td>1.04</td><td>1.06</td></tr><tr><td>8%</td><td>+102</td><td>+55</td><td>+25</td><td>+6</td><td>-10</td><td>-34</td><td>-80</td></tr><tr><td>10%</td><td>+80</td><td>+40</td><td>+17</td><td>+2</td><td>-14</td><td>-38</td><td>-85</td></tr><tr><td>12%</td><td>+60</td><td>+25</td><td>+9</td><td>-2</td><td>-18</td><td>-42</td><td>-90</td></tr></table>

[^10]: $^{11}$ The trading costs arise from the fact that each day the hedger buys some of the underlying asset at the offer price or sells some of the underlying asset at the bid price.

<!-- page 443 -->

*Table 19.6 Greek letters for European options on an asset that provides a yield at rate q.*

<table><tr><td>Greek letter</td><td>Call option</td><td>Put option</td></tr><tr><td>Delta</td><td>$e^{-qT}N(d_{1})$</td><td>$e^{-qT}[N(d_{1})-1]$</td></tr><tr><td>Gamma</td><td>$\frac{N'(d_{1})e^{-qT}}{S_{0}\sigma\sqrt{T}}$</td><td>$\frac{N'(d_{1})e^{-qT}}{S_{0}\sigma\sqrt{T}}$</td></tr><tr><td>Theta</td><td>$-S_{0}N'(d_{1})\sigma e^{-qT}/(2\sqrt{T})$ $+qS_{0}N(d_{1})e^{-qT}-rKe^{-rT}N(d_{2})$</td><td>$-S_{0}N'(d_{1})\sigma e^{-qT}/(2\sqrt{T})$ $-qS_{0}N(-d_{1})e^{-qT}+rKe^{-rT}N(-d_{2})$</td></tr><tr><td>Vega</td><td>$S_{0}\sqrt{T}N'(d_{1})e^{-qT}$</td><td>$S_{0}\sqrt{T}N'(d_{1})e^{-qT}$</td></tr><tr><td>Rho</td><td>$KTe^{-rT}N(d_{2})$</td><td>$-KTe^{-rT}N(-d_{2})$</td></tr></table>

when the stock pays a continuous dividend yield at rate $q$. The expressions for $d_{1}$ and $d_{2}$ are as for equations (17.4) and (17.5). By setting $q$ equal to the dividend yield on an index, we obtain the Greek letters for European options on indices. By setting $q$ equal to the foreign risk-free rate, we obtain the Greek letters for European options on a currency. By setting $q=r$, we obtain delta, gamma, theta, and vega for European options on a futures contract. The rho for a call futures option is $-cT$ and the rho for a European put futures option is $-pT$.

In the case of currency options, there are two rhos corresponding to the two interest rates. The rho corresponding to the domestic interest rate is given by the formula in Table 19.6 (with $d_{2}$ as in equation (17.11)). The rho corresponding to the foreign interest rate for a European call on a currency is

$$
\text{rho}(\text{call, foreign rate})=-Te^{-r_fT}S_{0}N(d_{1})
$$

For a European put, it is

$$
\text{rho}(\text{put, foreign rate})=Te^{-r_fT}S_{0}N(-d_{1})
$$

with $d_{1}$ as in equation (17.11).

The calculation of Greek letters for American options is discussed in Chapter 21.

# Delta of Forward Contracts

The concept of delta can be applied to financial instruments other than options. Consider a forward contract on a non-dividend-paying stock. Equation (5.5) shows that the value of a forward contract is $S_{0}-Ke^{-rT}$, where $K$ is the delivery price and $T$ is the forward contract's time to maturity. When the price of the stock changes by $\Delta S$, with all else remaining the same, the value of a forward contract on the stock also changes by $\Delta S$. The delta of a long forward contract on one share of the stock is therefore always 1.0. This

<!-- page 444 -->

means that a long forward contract on one share can be hedged by shorting one share; a short forward contract on one share can be hedged by purchasing one share.$^{12}$

For an asset providing a dividend yield at rate $q$, equation (5.7) shows that the forward contract's delta is $e^{-qT}$. For the delta of a forward contract on a stock index, $q$ is set equal to the dividend yield on the index in this expression. For the delta of a forward foreign exchange contract, it is set equal to the foreign risk-free rate, $r_{f}$.

# Delta of a Futures Contract

From equation (5.1), the futures price for a contract on a non-dividend-paying stock is $S_{0}e^{rT}$, where $T$ is the time to maturity of the futures contract. This shows that when the price of the stock changes by $\Delta S$, with all else remaining the same, the futures price changes by $\Delta Se^{rT}$. Since futures contracts are settled daily, the holder of a long futures position makes an almost immediate gain of this amount. The delta of a futures contract is therefore $e^{rT}$. For a futures position on an asset providing a dividend yield at rate $q$, equation (5.3) shows similarly that delta is $e^{(r-q)T}$.

It is interesting that daily settlement makes the deltas of futures and forward contracts slightly different. This is true even when interest rates are constant and the forward price equals the futures price. (A related point is made in Business Snapshot 5.2.)

Sometimes a futures contract is used to achieve a delta-neutral position. Define:

$T$: Maturity of futures contract

$H_{A}$: Required position in asset for delta hedging

$H_{F}$: Alternative required position in futures contracts for delta hedging

If the underlying asset is a non-dividend-paying stock, the analysis we have just given shows that

$$
H_{F}=e^{-rT}H_{A}\tag{19.5}
$$

When the underlying asset pays a dividend yield $q$,

$$
H_{F}=e^{-(r-q)T}H_{A}\tag{19.6}
$$

For a stock index, we set $q$ equal to the dividend yield on the index; for a currency, we set it equal to the foreign risk-free rate, $r_{f}$, so that

$$
H_{F}=e^{-(r-r_f)T}H_{A}\tag{19.7}
$$

# Example 19.8

Suppose that a portfolio of currency options held by a US bank can be made delta neutral with a short position of 458,000 pounds sterling. Risk-free rates are 4% in the US and 7% in the UK. From equation (19.7), hedging using 9-month currency futures requires a short futures position

$$
e^{-(0.04-0.07)\times9/12}\times458,000
$$

or £468,442. Since each futures contract is for the purchase or sale of £62,500, seven contracts would be shorted. (Seven is the nearest whole number to 468,442/62,500.)

[^23]: 12 These are hedge-and-forget schemes. Since delta is always 1.0, no changes need to be made to the position in the stock during the life of the contract.

<!-- page 445 -->

# 19.13 PORTFOLIO INSURANCE

A portfolio manager is often interested in acquiring a put option on his or her portfolio. This provides protection against market declines while preserving the potential for a gain if the market does well. One approach (discussed in Section 17.1) is to buy put options on a market index such as the S&P 500. An alternative is to create the options synthetically.

Creating an option synthetically involves maintaining a position in the underlying asset (or futures on the underlying asset) so that the delta of the position is equal to the delta of the required option. The position necessary to create an option synthetically is the reverse of that necessary to hedge it. This is because the procedure for hedging an option involves the creation of an equal and opposite option synthetically.

There are two reasons why it may be more attractive for the portfolio manager to create the required put option synthetically than to buy it in the market. First, option markets do not always have the liquidity to absorb the trades required by managers of large funds. Second, fund managers often require strike prices and exercise dates that are different from those available in exchange-traded options markets.

The synthetic option can be created from trading the portfolio or from trading in index futures contracts. We first examine the creation of a put option by trading the portfolio. From Table 19.6, the delta of a European put on the portfolio is

$$
\Delta=e^{-qT}[N(d_{1})-1]\tag{19.8}
$$

where, with our usual notation,

$$
d_{1}=\frac{\ln(S_{0}/K)+(r-q+\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

The other variables are defined as usual: $S_{0}$ is the value of the portfolio, $K$ is the strike price, $r$ is the risk-free rate, $q$ is the dividend yield on the portfolio, $\sigma$ is the volatility of the portfolio, and $T$ is the life of the option. The volatility of the portfolio can usually be assumed to be its beta times the volatility of a well-diversified market index.

To create the put option synthetically, the fund manager should ensure that at any given time a proportion

$$
e^{-qT}[1-N(d_{1})]
$$

of the stocks in the original portfolio has been sold and the proceeds invested in riskless assets. As the value of the original portfolio declines, the delta of the put given by equation (19.8) becomes more negative and the proportion of the original portfolio sold must be increased. As the value of the original portfolio increases, the delta of the put becomes less negative and the proportion of the original portfolio sold must be decreased (i.e., some of the original portfolio must be repurchased).

Using this strategy to create portfolio insurance means that at any given time funds are divided between the stock portfolio on which insurance is required and riskless assets. As the value of the stock portfolio increases, riskless assets are sold and the position in the stock portfolio is increased. As the value of the stock portfolio declines, the position in the stock portfolio is decreased and riskless assets are purchased. The cost of the insurance arises from the fact that the portfolio manager is always selling after a decline in the market and buying after a rise in the market.

<!-- page 446 -->

# Example 19.9

A portfolio is worth $90 million. To protect against market downturns the managers of the portfolio require a 6-month European put option on the portfolio with a strike price of $87 million. The risk-free rate is 9% per annum, the dividend yield is 3% per annum, and the volatility of the portfolio is 25% per annum. The S&P 500 index stands at 900. As the portfolio is considered to mimic the S&P 500 fairly closely, one alternative, discussed in Section 17.1, is to buy 1,000 put option contracts on the S&P 500 with a strike price of 870. Another alternative is to create the required option synthetically. In this case, $S_{0}=90$ million, $K=87$ million, $r=0.09$, $q=0.03$, $\sigma=0.25$, and $T=0.5$, so that

$$
d_{1}=\frac{\ln(90/87)+(0.09-0.03+0.25^{2}/2)0.5}{0.25\sqrt{0.5}}=0.4499
$$

and the delta of the required option is

$$
e^{-qT}[N(d_{1})-1]=-0.3215
$$

This shows that 32.15% of the portfolio should be sold initially and invested in risk-free assets to match the delta of the required option. The amount of the portfolio sold must be monitored frequently. For example, if the value of the portfolio reduces to $88 million after 1 day, the delta of the required option changes to 0.3679 and a further 4.64% of the original portfolio should be sold and invested in risk-free assets. If the value of the portfolio increases to $92 million, the delta of the required option changes to -0.2787 and 4.28% of the original portfolio should be repurchased.

# Use of Index Futures

Using index futures to create options synthetically can be preferable to using the underlying stocks because the transaction costs associated with trades in index futures are generally lower than those associated with the corresponding trades in the underlying stocks. The dollar amount of the futures contracts shorted as a proportion of the value of the portfolio should from equations (19.6) and (19.8) be

$$
e^{-qT}e^{-(r-q)T^*}[1-N(d_{1})]=e^{q(T^*-T)}e^{-rT^*}[1-N(d_{1})]
$$

where $T^{*}$ is the maturity of the futures contract. If the portfolio is worth $A_{1}$ times the index and each index futures contract is on $A_{2}$ times the index, the number of futures contracts shorted at any given time should be

$$
e^{q(T^*-T)}e^{-rT^*}[1-N(d_{1})]A_{1}/A_{2}
$$

# Example 19.10

Suppose that in the previous example futures contracts on the S&P 500 maturing in 9 months are used to create the option synthetically. In this case initially $T=0.5$, $T^{*}=0.75$, $A_{1}=100,000$, and $d_{1}=0.4499$. Each index futures contract is on 250 times the index, so that $A_{2}=250$. The number of futures contracts shorted should be

$$
e^{q(T^*-T)}e^{-rT^*}[1-N(d_{1})]A_{1}/A_{2}=122.96
$$

<!-- page 447 -->

or 123, rounding to the nearest whole number. As time passes and the index changes, the position in futures contracts must be adjusted.

This analysis assumes that the portfolio mirrors the index. When this is not the case, it is necessary to (a) calculate the portfolio's beta, (b) find the position in options on the index that gives the required protection, and (c) choose a position in index futures to create the options synthetically. As discussed in Section 17.1, the strike price for the options should be the expected level of the market index when the portfolio reaches its insured value. The number of options required is beta times the number that would be required if the portfolio had a beta of 1.0.

# 19.14 STOCK MARKET VOLATILITY

We discussed in Chapter 15 the issue of whether volatility is caused solely by the arrival of new information or whether trading itself generates volatility. Portfolio insurance strategies such as those just described have the potential to increase volatility. When the market declines, they cause portfolio managers either to sell stock or to sell index futures contracts. Either action may accentuate the decline (see Business Snapshot 19.2). The sale of stock is liable to drive down the market index further in a direct way. The sale of index futures contracts is liable to drive down futures prices. This creates selling pressure on stocks via the mechanism of index arbitrage (see Chapter 5), so that the market index is liable to be driven down in this case as well. Similarly, when the market rises, the portfolio insurance strategies cause portfolio managers either to buy stock or to buy futures contracts. This may accentuate the rise.

In addition to formal portfolio trading strategies, we can speculate that many investors consciously or subconsciously follow portfolio insurance rules of their own. For example, an investor may choose to sell when the market is falling to limit the downside risk.

Whether portfolio insurance trading strategies (formal or informal) affect volatility depends on how easily the market can absorb the trades that are generated by portfolio insurance. If portfolio insurance trades are a very small fraction of all trades, there is likely to be no effect. But if portfolio insurance becomes very popular, it is liable to have a destabilizing effect on the market, as it did in 1987.

# SUMMARY

Financial institutions offer a variety of option products to their clients. Often the options do not correspond to the standardized products traded by exchanges. The financial institutions are then faced with the problem of hedging their exposure. Naked and covered positions leave them subject to an unacceptable level of risk. One course of action that is sometimes proposed is a stop-loss strategy. This involves holding a naked position when an option is out of the money and converting it to a covered position as soon as the option moves into the money. Although superficially attractive, the strategy does not provide a good hedge.

The delta ($\Delta$) of an option is the rate of change of its price with respect to the price of the underlying asset. Delta hedging involves creating a position with zero delta (sometimes referred to as a delta-neutral position). Because the delta of the underlying asset

<!-- page 448 -->

*Business Snapshot 19.2 Was Portfolio Insurance to Blame for the Crash of 1987?*

On Monday, October 19, 1987, the Dow Jones Industrial Average dropped by more than 20%. Many people feel that portfolio insurance played a major role in this crash. In October 1987 between $60 billion and $90 billion of equity assets were subject to portfolio insurance trading rules where put options were created synthetically in the way discussed in Section 19.13. During the period Wednesday, October 14, 1987, to Friday, October 16, 1987, the market declined by about 10%, with much of this decline taking place on Friday afternoon. The portfolio trading rules should have generated at least $12 billion of equity or index futures sales as a result of this decline. In fact, portfolio insurers had time to sell only $4 billion and they approached the following week with huge amounts of selling already dictated by their models. It is estimated that on Monday, October 19, sell programs by three portfolio insurers accounted for almost 10% of the sales on the New York Stock Exchange, and that portfolio insurance sales amounted to 21.3% of all sales in index futures markets. It is likely that the decline in equity prices was exacerbated by investors other than portfolio insurers selling heavily because they anticipated the actions of portfolio insurers.

Because the market declined so fast and the stock exchange systems were overloaded, many portfolio insurers were unable to execute the trades generated by their models and failed to obtain the protection they required. Needless to say, the popularity of portfolio insurance schemes has declined significantly since 1987. One of the morals of this story is that it is dangerous to follow a particular trading strategy—even a hedging strategy—when many other market participants are doing the same thing.

is 1.0, one way of hedging is to take a position of $-\Delta$ in the underlying asset for each long option being hedged. The delta of an option changes over time. This means that the position in the underlying asset has to be frequently adjusted.

Once an option position has been made delta neutral, the next stage is often to look at its gamma ($\Gamma$). The gamma of an option is the rate of change of its delta with respect to the price of the underlying asset. It is a measure of the curvature of the relationship between the option price and the asset price. The impact of this curvature on the performance of delta hedging can be reduced by making an option position gamma neutral. If $\Gamma$ is the gamma of the position being hedged, this reduction is usually achieved by taking a position in a traded option that has a gamma of $-\Gamma$.

Delta and gamma hedging are both based on the assumption that the volatility of the underlying asset is constant. In practice, volatilities do change over time. The vega of an option or an option portfolio measures the rate of change of its value with respect to volatility. A trader who wishes to hedge an option position against volatility changes can make the position vega neutral. As with the procedure for creating gamma neutrality, this usually involves taking an offsetting position in a traded option. If the trader wishes to achieve both gamma and vega neutrality, two traded options are usually required.

Two other measures of the risk of an option position are theta and rho. Theta measures the rate of change of the value of the position with respect to the passage of time, with all else remaining constant. Rho measures the rate of change of the value of the position with respect to the interest rate, with all else remaining constant.

<!-- page 449 -->

In practice, option traders usually rebalance their portfolios at least once a day to maintain delta neutrality. It is usually not feasible to maintain gamma and vega neutrality on a regular basis. Typically a trader monitors these measures. If they get too large, either corrective action is taken or trading is curtailed.

Portfolio managers are sometimes interested in creating put options synthetically for the purposes of insuring an equity portfolio. They can do so either by trading the portfolio or by trading index futures on the portfolio. Trading the portfolio involves splitting the portfolio between equities and risk-free securities. As the market declines, more is invested in risk-free securities. As the market increases, more is invested in equities. Trading index futures involves keeping the equity portfolio intact and selling index futures. As the market declines, more index futures are sold; as it rises, fewer are sold. This type of portfolio insurance works well in normal market conditions. On Monday, October 19, 1987, when the Dow Jones Industrial Average dropped very sharply, it worked badly. Portfolio insurers were unable to sell either stocks or index futures fast enough to protect their positions.

# FURTHER READING

Passarelli, D. Trading Option Greeks: How Time, Volatility, and Other Factors Drive Profits, 2nd edn. Hoboken, NJ: Wiley, 2012.

Taleb, N. N., Dynamic Hedging: Managing Vanilla and Exotic Options. New York: Wiley, 1996.

# Practice Questions (Answers in Solutions Manual)

19.1. Explain how a stop-loss trading rule can be implemented for the writer of an out-of-the-money call option. Why does it provide a relatively poor hedge?

19.2. What does it mean to assert that the delta of a call option is 0.7? How can a short position in 1,000 options be made delta neutral when the delta of each option is 0.7?

19.3. Calculate the delta of an at-the-money six-month European call option on a non-dividend-paying stock when the risk-free interest rate is 10% per annum and the stock price volatility is 25% per annum.

19.4. What does it mean to assert that the theta of an option position is $-0.1$ when time is measured in years? If a trader feels that neither a stock price nor its implied volatility will change, what type of option position is appropriate?

19.5. What is meant by the gamma of an option position? What are the risks in the situation where the gamma of a position is highly negative and the delta is zero?

19.6. “The procedure for creating an option position synthetically is the reverse of the procedure for hedging the option position.” Explain this statement.

19.7. Why did portfolio insurance not work well on October 19, 1987?

19.8. The Black–Scholes–Merton price of an out-of-the-money call option with an exercise price of \$40 is \$4. A trader who has written the option plans to use a stop-loss strategy. The trader’s plan is to buy at \$40.10 and to sell at \$39.90. Estimate the expected number of times the stock will be bought or sold.

<!-- page 450 -->

19.9. Suppose that a stock price is currently \$20 and that a call option with an exercise price of \$25 is created synthetically using a continually changing position in the stock. Consider the following two scenarios: (a) Stock price increases steadily from \$20 to \$35 during the life of the option; (b) Stock price oscillates wildly, ending up at \$35. Which scenario would make the synthetically created option more expensive? Explain your answer.

19.10. What is the delta of a short position in 1,000 European call options on silver futures? The options mature in 8 months, and the futures contract underlying the option matures in 9 months. The current 9-month futures price is $8 per ounce, the exercise price of the options is $8, the risk-free interest rate is 12% per annum, and the volatility of silver futures prices is 18% per annum.

19.11. In Problem 19.10, what initial position in 9-month silver futures is necessary for delta hedging? If silver itself is used, what is the initial position? If 1-year silver futures are used, what is the initial position? Assume no storage costs for silver.

19.12. A company uses delta hedging to hedge a portfolio of long positions in put and call options on a currency. Which of the following would give the most favorable result?
(a) A virtually constant spot rate
(b) Wild movements in the spot rate
Explain your answer.

19.13. Repeat Problem 19.12 for a financial institution with a portfolio of short positions in put and call options on a currency.

19.14. A financial institution has just sold 1,000 7-month European call options on the Japanese yen. Suppose that the spot exchange rate is 0.80 cent per yen, the exercise price is 0.81 cent per yen, the risk-free interest rate in the United States is 8% per annum, the risk-free interest rate in Japan is 5% per annum, and the volatility of the yen is 15% per annum. Calculate the delta, gamma, vega, theta, and rho of the financial institution's position. Interpret each number.

19.15. Under what circumstances is it possible to make a European option on a stock index both gamma neutral and vega neutral by adding a position in one other European option?

19.16. A fund manager has a well-diversified portfolio that mirrors the performance of the S&P 500 and is worth $360 million. The value of the S&P 500 is 1,200, and the portfolio manager would like to buy insurance against a reduction of more than 5% in the value of the portfolio over the next 6 months. The risk-free interest rate is 6% per annum. The dividend yield on both the portfolio and the S&P 500 is 3%, and the volatility of the index is 30% per annum.

(a) If the fund manager buys traded European put options, how much would the insurance cost?

(b) Explain carefully alternative strategies open to the fund manager involving traded European call options, and show that they lead to the same result.

(c) If the fund manager decides to provide insurance by keeping part of the portfolio in risk-free securities, what should the initial position be?

(d) If the fund manager decides to provide insurance by using 9-month index futures, what should the initial position be?

19.17. Repeat Problem 19.16 on the assumption that the portfolio has a beta of 1.5. Assume that the dividend yield on the portfolio is 4% per annum.

<!-- page 451 -->

19.18. Show by substituting for the various terms in equation (19.4) that the equation is true for:

(a) A single European call option on a non-dividend-paying stock

(b) A single European put option on a non-dividend-paying stock

(c) Any portfolio of European put and call options on a non-dividend-paying stock.

19.19. What is the equation corresponding to equation (19.4) for (a) a portfolio of derivatives on a currency and (b) a portfolio of derivatives on a futures price?

19.20. Suppose that $70 billion of equity assets are the subject of portfolio insurance schemes. Assume that the schemes are designed to provide insurance against the value of the assets declining by more than 5% within 1 year. Making whatever estimates you find necessary, use the DerivaGem software to calculate the value of the stock or futures contracts that the administrators of the portfolio insurance schemes will attempt to sell if the market falls by 23% in a single day.

19.21. Does a forward contract on a stock index have the same delta as the corresponding futures contract? Explain your answer.

19.22. A bank's position in options on the dollar/euro exchange rate has a delta of 30,000 and a gamma of -80,000. Explain how these numbers can be interpreted. The exchange rate (dollars per euro) is 0.90. What position would you take to make the position delta neutral? After a short period of time, the exchange rate moves to 0.93. Estimate the new delta. What additional trade is necessary to keep the position delta neutral? Assuming the bank did set up a delta-neutral position originally, has it gained or lost money from the exchange-rate movement?

19.23. Use the put–call parity relationship to derive, for a non-dividend-paying stock, the relationship between:

(a) The delta of a European call and the delta of a European put

(b) The gamma of a European call and the gamma of a European put

(c) The vega of a European call and the vega of a European put

(d) The theta of a European call and the theta of a European put.

# Further Questions

19.24. A financial institution has the following portfolio of over-the-counter options on sterling:

<table><tr><td>Type</td><td>Position</td><td>Delta of option</td><td>Gamma of option</td><td>Vega of option</td></tr><tr><td>Call</td><td>-1,000</td><td>0.50</td><td>2.2</td><td>1.8</td></tr><tr><td>Call</td><td>-500</td><td>0.80</td><td>0.6</td><td>0.2</td></tr><tr><td>Put</td><td>-2,000</td><td>-0.40</td><td>1.3</td><td>0.7</td></tr><tr><td>Call</td><td>-500</td><td>0.70</td><td>1.8</td><td>1.4</td></tr></table>

A traded option is available with a delta of 0.6, a gamma of 1.5, and a vega of 0.8.

(a) What position in the traded option and in sterling would make the portfolio both gamma neutral and delta neutral?

(b) What position in the traded option and in sterling would make the portfolio both vega neutral and delta neutral?

<!-- page 452 -->

19.25. Consider again the situation in Problem 19.24. Suppose that a second traded option with a delta of 0.1, a gamma of 0.5, and a vega of 0.6 is available. How could the portfolio be made delta, gamma, and vega neutral?

19.26. Consider a 1-year European call option on a stock when the stock price is $30, the strike price is $30, the risk-free rate is 5%, and the volatility is 25% per annum. Use the DerivaGem software to calculate the price, delta, gamma, vega, theta, and rho of the option. Verify that delta is correct by changing the stock price to $30.1 and recomputing the option price. Verify that gamma is correct by recomputing the delta for the situation where the stock price is $30.1. Carry out similar calculations to verify that vega, theta, and rho are correct. Use the DerivaGem Applications Builder functions to plot the option price, delta, gamma, vega, theta, and rho against the stock price for the stock option.

19.27. A deposit instrument offered by a bank guarantees that investors will receive a return during a 6-month period that is the greater of (a) zero and (b) 40% of the return provided by a market index. An investor is planning to put \$100,000 in the instrument. Describe the payoff as an option on the index. Assuming that the risk-free rate of interest is 8% per annum, the dividend yield on the index is 3% per annum, and the volatility of the index is 25% per annum, is the product a good deal for the investor?

19.28. The formula for the price $c$ of a European call futures option in terms of the futures price $F_{0}$ is given in Chapter 18 as

$$
c=e^{-rT}[F_{0}N(d_{1})-KN(d_{2})]
$$

where

$$
d_{1}=\frac{\ln(F_{0}/K)+\sigma^{2}T/2}{\sigma\sqrt{T}}\quad\text{and}\quad d_{2}=d_{1}-\sigma\sqrt{T}
$$

and $K$, $r$, $T$, and $\sigma$ are the strike price, interest rate, time to maturity, and volatility, respectively.

(a) Prove that $F_{0}N'(d_{1})=KN'(d_{2})$.

(b) Prove that the delta of the call price with respect to the futures price is $e^{-rT}N(d_{1})$.

(c) Prove that the vega of the call price is $F_{0}\sqrt{T}N'(d_{1})e^{-rT}$.

(d) Prove the formula for the rho of a call futures option given in Section 19.12.

The delta, gamma, theta, and vega of a call futures option are the same as those for a call option on a stock paying dividends at rate $q$, with $q$ replaced by $r$ and $S_{0}$ replaced by $F_{0}$. Explain why the same is not true of the rho of a call futures option.

19.29. Use DerivaGem to check that equation (19.4) is satisfied for the option considered in Section 19.1. (Note: DerivaGem produces a value of theta “per calendar day.” The theta in equation (19.4) is “per year.”)

19.30. Use the DerivaGem Application Builder functions to reproduce Table 19.2. (In Table 19.2 the stock position is rounded to the nearest 100 shares.) Calculate the gamma and theta of the position each week. Calculate the change in the value of the portfolio each week and check whether equation (19.3) is approximately satisfied. (Note: DerivaGem produces a value of theta “per calendar day.” The theta in equation (19.3) is “per year.”)

<!-- page 453 -->

# APPENDIX

# TAYLOR SERIES EXPANSIONS AND HEDGE PARAMETERS

A Taylor series expansion of the change in the portfolio value in a short period of time shows the role played by different Greek letters. If the volatility of the underlying asset is assumed to be constant, the value $\Pi$ of the portfolio is a function of the asset price $S$, and time $t$. The Taylor series expansion gives

$$
\Delta\Pi=\frac{\partial\Pi}{\partial S}\Delta S+\frac{\partial\Pi}{\partial t}\Delta t+\frac{1}{2}\frac{\partial^{2}\Pi}{\partial S^{2}}\Delta S^{2}+\frac{1}{2}\frac{\partial^{2}\Pi}{\partial t^{2}}\Delta t^{2}+\frac{\partial^{2}\Pi}{\partial S\partial t}\Delta S\Delta t+\cdots\tag{19A.1}
$$

where $\Delta\Pi$ and $\Delta S$ are the change in $\Pi$ and $S$ in a small time interval $\Delta t$. Delta hedging eliminates the first term on the right-hand side. The second term is nonstochastic. The third term (which is of order $\Delta t$) can be made zero by ensuring that the portfolio is gamma neutral as well as delta neutral. Other terms are of order higher than $\Delta t$.

For a delta-neutral portfolio, the first term on the right-hand side of equation (19A.1) is zero, so that

$$
\Delta\Pi=\Theta\Delta t+\frac{1}{2}\Gamma\Delta S^{2}
$$

when terms of order higher than $\Delta t$ are ignored. This is equation (19.3).

When the volatility of the underlying asset is uncertain, $\Pi$ is a function of $\sigma$, $S$, and $t$. Equation (19A.1) then becomes

$$
\Delta\Pi=\frac{\partial\Pi}{\partial S}\Delta S+\frac{\partial\Pi}{\partial\sigma}\Delta\sigma+\frac{\partial\Pi}{\partial t}\Delta t+\frac{1}{2}\frac{\partial^{2}\Pi}{\partial S^{2}}\Delta S^{2}+\frac{1}{2}\frac{\partial^{2}\Pi}{\partial\sigma^{2}}\Delta\sigma^{2}+\cdots
$$

where $\Delta\sigma$ is the change in $\sigma$ in time $\Delta t$. In this case, delta hedging eliminates the first term on the right-hand side. The second term is eliminated by making the portfolio vega neutral. The third term is nonstochastic. The fourth term is eliminated by making the portfolio gamma neutral. Traders sometimes define other Greek letters to correspond to later terms in the expansion.
