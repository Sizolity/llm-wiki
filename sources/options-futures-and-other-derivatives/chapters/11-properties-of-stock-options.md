<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 257-276 | Chapter 11. Properties of stock options -->

<!-- page 257 -->

# Properties of Stock Options

In this chapter, we look at the factors affecting stock option prices. We use a number of different arbitrage arguments to explore the relationships between European option prices, American option prices, and the underlying stock price. The most important of these relationships is put–call parity, which is a relationship between the price of a European call option, the price of a European put option, and the underlying stock price.

The chapter examines whether American options should be exercised early. It shows that it is never optimal to exercise an American call option on a non-dividend-paying stock prior to the option’s expiration, but that under some circumstances the early exercise of an American put option on such a stock is optimal. When there are dividends, it can be optimal to exercise either calls or puts early.

# 11.1 FACTORS AFFECTING OPTION PRICES

There are six factors affecting the price of a stock option:

1. The current stock price, S0

2. The strike price, K

3. The time to expiration, T

4. The volatility of the stock price, σ

5. The risk-free interest rate, r

6. The dividends that are expected to be paid.

In this section, we consider what happens to option prices when there is a change to one of these factors, with all the other factors remaining fixed. The results are summarized in Table 11.1.

Figures 11.1 and 11.2 show how European call and put prices depend on the first five factors in the situation where $S_{0}=50,\ K=50,\ r=5\%$ per annum, $\sigma = 3 0 \%$ per annum, $T = 1$ year, and there are no dividends. In this case the call price is 7:116 and the put price is 4:677.
<!-- page 258 -->

Table 11.1 Summary of the effect on the price of a stock option of increasing one variable while keeping all others fixed.

<table><tbody><tr><td>Variable</td><td>European call</td><td>European put</td><td>American call</td><td>American put</td></tr><tr><td>Current stock price</td><td>þ</td><td>-</td><td>þ</td><td>-</td></tr><tr><td>Strike price</td><td>-</td><td>þ</td><td>-</td><td>þ</td></tr><tr><td>Time to expiration</td><td>?</td><td>?</td><td>þ</td><td>þ</td></tr><tr><td>Volatility</td><td>þ</td><td>þ</td><td>þ</td><td>þ</td></tr><tr><td>Risk-free rate</td><td>þ</td><td>-</td><td>þ</td><td>-</td></tr><tr><td>Amount of future dividends</td><td>-</td><td>þ</td><td>-</td><td>þ</td></tr></tbody></table>

þ indicates that an increase in the variable causes the option price to increase or stay the same;  
一 indicates that an increase in the variable causes the option price to decrease or stay the same;  
? indicates that the relationship is uncertain.

# Stock Price and Strike Price

If a call option is exercised at some future time, the payoff will be the amount by which the stock price exceeds the strike price. Call options therefore become more valuable as the stock price increases and less valuable as the strike price increases. For a put option, the payoff on exercise is the amount by which the strike price exceeds the stock price. Put options therefore behave in the opposite way from call options: they become less valuable as the stock price increases and more valuable as the strike price increases. Figure 11.1a–d illustrate the way in which put and call prices depend on the stock price and strike price.

# Time to Expiration

Now consider the effect of the expiration date. Both put and call American options become more valuable (or at least do not decrease in value) as the time to expiration increases. Consider two American options that differ only as far as the expiration date is concerned. The owner of the long-life option has all the exercise opportunities open to the owner of the short-life option—and more. The long-life option must therefore always be worth at least as much as the short-life option.

Although European put and call options usually become more valuable as the time to expiration increases (see Figure 11.1e, f), this is not always the case. Consider two European call options on a stock: one with an expiration date in 1 month, the other with an expiration date in 2 months. Suppose that a very large dividend is expected in 6 weeks. The dividend will cause the stock price to decline, so that the short-life option could be worth more than the long-life option.1

# Volatility

The precise way in which volatility is defined is discussed in Chapter 15. Roughly speaking, the volatility of a stock price is a measure of how uncertain we are about
<!-- page 259 -->

future stock price movements. As volatility increases, the chance that the stock will do very well or very poorly increases. For the owner of a stock, these two outcomes tend to offset each other. However, this is not so for the owner of a call or put. The owner of a call benefits from price increases but has limited downside risk in the event of price decreases because the most the owner can lose is the price of the option. Similarly, the owner of a put benefits from price decreases, but has limited downside risk in the event of price increases. The values of both calls and puts therefore increase as volatility increases (see Figure 11.2a, b).

Figure 11.1 Effect of changes in stock price, strike price, and expiration date on option prices when $S_{0}=50, K=50, r=5\%, \sigma=30\%$ , and $T = 1$ .

![](../images/e889a8ec9bbb0814421bff4e74b6a000cba5e9842998093ad7616a97db46ec18.png)

(a)

![](../images/a98a8d45546916921f89f0be54cba18b2af00a44a40ad78c5d3b1e238dae74d8.png)

(b)

![](../images/258cee6ce7d7c8d6487c75ca01992f7aa89a19185937ca302e34d777bf8dc878.png)

(c)

![](../images/d48160bc00c51390aa4e3babfb171ba9a489399997c73303a5d5f128f9276600.png)

(d)

![](../images/661a4e394beaf5e88d1fbacc177bf4a7a0167635d1447f0f118141e41ee556d8.png)

(e)

![](../images/f64e700eeeb9d1f0af327dd3310e86cfad014ffe9d98be9bef40f3882c157b8f.png)

(f)
<!-- page 260 -->

Figure 11.2 Effect of changes in volatility and risk-free interest rate on option prices when $S_{0}=50, K=50, r=5\%, \sigma=30\%,  and  T=1$ .

![](../images/da2f8736837ccac9d1d881c909781bc89664c754fb0bf27b8c2c4e329e82057b.png)

(a)

![](../images/c8e0677146d4ede6727a41799558e257ba56848825bb6e04e66f01e1674df64e.png)

(b)

![](../images/0b3a0f61c4eca2adb684bca43132abb29f086b00e7cd789826a0a35c846da818.png)

![](../images/1048275bbabc8ec12404047b947c4d5de81f277cd3e179d007a7ddc0e7f70d6e.png)

(d)

# Risk-Free Interest Rate

The risk-free interest rate affects the price of an option in a less clear-cut way. As interest rates in the economy increase, the expected return required by investors from the stock tends to increase. In addition, the present value of any future cash flow received by the holder of the option decreases. The combined impact of these two effects is to increase the value of call options and decrease the value of put options (see Figure 11.2c, d).

It is important to emphasize that we are assuming that interest rates change while all other variables stay the same. In particular we are assuming in Table 11.1 that interest rates change while the stock price remains the same. In practice, when interest rates rise (fall), stock prices tend to fall (rise). The combined effect of an interest rate increase and the accompanying stock price decrease can be to decrease the value of a call option and increase the value of a put option. Similarly, the combined effect of an interest rate decrease and the accompanying stock price increase can be to increase the value of a call option and decrease the value of a put option.

# Amount of Future Dividends

Dividends have the effect of reducing the stock price on the ex-dividend date. This is bad news for the value of call options and good news for the value of put options.
<!-- page 261 -->

Consider a dividend whose ex-dividend date is during the life of an option. The value of the option is negatively related to the size of the dividend if the option is a call and positively related to the size of the dividend if the option is a put.

# 11.2 ASSUMPTIONS AND NOTATION

In this chapter, we will make assumptions similar to those made when deriving forward and futures prices in Chapter 5. We assume that there are some market participants, such as large investment banks, for which the following statements are true:

1. There are no transaction costs.

2. All trading profits (net of trading losses) are subject to the same tax rate.

3. Borrowing and lending are possible at the risk-free interest rate.

We assume that these market participants are prepared to take advantage of arbitrage opportunities as they arise. As discussed in Chapters 1 and 5, this means that any available arbitrage opportunities disappear very quickly. For the purposes of our analysis, it is therefore reasonable to assume that there are no arbitrage opportunities.

We will use the following notation:

$S _ { 0 } ;$ Current stock price

K: Strike price of option

T: Time to expiration of option

$S _ { T } \colon$ Stock price on the expiration date

r: Continuously compounded risk-free rate of interest for an investment maturing in time T

C: Value of American call option to buy one share

P: Value of American put option to sell one share

c: Value of European call option to buy one share

p: Value of European put option to sell one share

It should be noted that r is the nominal rate of interest, not the real rate of interest. We can assume that $r > 0 .$ . Otherwise, a risk-free investment would provide no advantages over cash. (Indeed, if $\verb | r < 0$ , cash would be preferable to a risk-free investment.)

# 11.3 UPPER AND LOWER BOUNDS FOR OPTION PRICES

In this section, we derive upper and lower bounds for option prices. These bounds do not depend on any particular assumptions about the factors mentioned in Section 11.1 (except $r > 0 )$ . If an option price is above the upper bound or below the lower bound, then there are profitable opportunities for arbitrageurs.

# Upper Bounds

An American or European call option gives the holder the right to buy one share of a stock for a certain price. No matter what happens, the option can never be worth more
<!-- page 262 -->

than the stock. Hence, the stock price is an upper bound to the option price:

ð11:1Þ

$$
c \leqslant S _ { 0 } \quad \mathrm { a n d } \quad C \leqslant S _ { 0 }
$$

If these relationships were not true, an arbitrageur could easily make a riskless profit by buying the stock and selling the call option.

An American put option gives the holder the right to sell one share of a stock for K. No matter how low the stock price becomes, the option can never be worth more than K. Hence,

ð11:2Þ

$$
P \leqslant K
$$

For European options, we know that at maturity the option cannot be worth more than K. It follows that it cannot be worth more than the present value of K today:

$$
p \leqslant K e ^ { - r T }
$$

rT ð11:3Þ

If this were not true, an arbitrageur could make a riskless profit by writing the option and investing the proceeds of the sale at the risk-free interest rate.

# Lower Bound for Calls on Non-Dividend-Paying Stocks

A lower bound for the price of a European call option on a non-dividend-paying stock is

$$
S _ { 0 } - K e ^ { - r T }
$$

We first look at a numerical example and then consider a more formal argument.

Suppose that $S _ { 0 } = \mathbb { S } 2 0 ,   K = \mathbb { S } 1 8 ,   r = 1 0 \%$ per annum, and $T = 1$ year. In this case,

$$
S_{0}-Ke^{-rT}=20-18e^{-0.1}=3.71
$$

or $3.71. Consider the situation where the European call price is $3.00, which is less than the theoretical minimum of $3.71. An arbitrageur can short the stock and buy the call to provide a cash inflow of $\S 20.00 - \S 3.00 = \widetilde{\S}17.00$ . If invested for 1 year at 10% per annum, the $17.00 grows to $1 7 e ^ { 0 . 1 } = \mathbb { S } 1 8 . 7 9$ . At the end of the year, the option expires. If the stock price is greater than $18.00, the arbitrageur exercises the option for $18.00, closes out the short position, and makes a profit of

$$
\S 1 8 . 7 9 - \S 1 8 . 0 0 = \S 0 . 7 9
$$

If the stock price is less than $18.00, the stock is bought in the market and the short position is closed out. The arbitrageur then makes an even greater profit. For example, if the stock price is $17.00, the arbitrageur’s profit is

$$
\S 1 8 . 7 9 - \S 1 7 . 0 0 = \S 1 . 7 9
$$

For a more formal argument, we consider the following two portfolios:

Portfolio $A ;$ one European call option plus a zero-coupon bond that provides a payoff of K at time $T$

Portfolio $B ;$ one share of the stock.
<!-- page 263 -->

In portfolio A, the zero-coupon bond will be worth K at time T. If $S _ { T } > K$ , the call option is exercised at maturity and portfolio $\mathbf { A }$ is worth $S _ { T }$ . If $S _ { T } < K$ , the call option expires worthless and the portfolio is worth K. Hence, at time $T ,$ portfolio A is worth

$$
\operatorname* { m a x } ( S _ { T } , \; K )
$$

Portfolio B is worth $S _ { T }$ at time T. Hence, portfolio A is always worth as much as, and can be worth more than, portfolio B at the option’s maturity. It follows that in the absence of arbitrage opportunities this must also be true today. The zero-coupon bond is worth $K e ^ { - r T }$ today. Hence,

$$
c + K e ^ { - r T } \geqslant S _ { 0 }
$$

or

$$
c \geqslant S _ { 0 } - K e ^ { - r T }
$$

Because the worst that can happen to a call option is that it expires worthless, its value cannot be negative. This means that $c \geqslant 0$ and therefore

$$
c \geqslant \operatorname* { m a x } ( S _ { 0 } - K e ^ { - r T } ,   0 )\tag{11:4Þ}
$$

# Example 11.1

Consider a European call option on a non-dividend-paying stock when the stock price is $51, the strike price is $50, the time to maturity is 6 months, and the risk-free interest rate is 12% per annum. In this case, $S _ { 0 } = 5 1 , \dot { K } = 5 0 , T = 0 . 5 ,$ and $r = 0 . 1 2$ . From equation (11.4), a lower bound for the option price is $S _ { 0 } - K e ^ { - r T }$ , or

$$
51 - 50e^{-0.12 \times 0.5} = \$3.91
$$

# Lower Bound for European Puts on Non-Dividend-Paying Stocks

For a European put option on a non-dividend-paying stock, a lower bound for the price is

$$
K e ^ { - r T } - S _ { 0 }
$$

Again, we first consider a numerical example and then look at a more formal argument. Suppose that $S_{0}=\mathbb{S}37, K=\mathbb{S}40, r=5\%$ per annum, and $T = 0 . 5$ years. In this case,

$$
K e ^ { - r T } - S _ { 0 } = 4 0 e ^ { - 0 . 0 5 \times 0 . 5 } - 3 7 = \Im 2 . 0 1
$$

Consider the situation where the European put price is $1.00, which is less than the theoretical minimum of $2.01. An arbitrageur can borrow $38.00 for 6 months to buy both the put and the stock. At the end of the 6 months, the arbitrageur will be required to repay $\overset { \mathbf { r } } { 3 8 } e ^ { 0 . 0 5 \times 0 . 5 } = \mathbb { S } 3 8 . 9 6$ . If the stock price is below $40.00, the arbitrageur exercises the option to sell the stock for $40.00, repays the loan, and makes a profit of

$$
\S 4 0 . 0 0 - \S 3 8 . 9 6 = \S 1 . 0 4
$$

If the stock price is greater than $40.00, the arbitrageur discards the option, sells the stock, and repays the loan for an even greater profit. For example, if the stock price is $42.00, the arbitrageur’s profit is

$$
\S 42.00 - \S 38.96 = \S 3.04
$$
<!-- page 264 -->

For a more formal argument, we consider the following two portfolios:

Portfolio C: one European put option plus one share

Portfolio D: a zero-coupon bond paying off K at time T.

If $S _ { T } < K ,$ , then the option in portfolio C is exercised at option maturity and the portfolio becomes worth K. I $\bar { \textbf { f } S _ { T } } > K ,$ , then the put option expires worthless and the portfolio is worth $S _ { T }$ at this time. Hence, portfolio C is worth

$$
\operatorname* { m a x } ( S _ { T } , \; K )
$$

in time T. Portfolio D is worth K in time T. Hence, portfolio C is always worth as much as, and can sometimes be worth more than, portfolio D in time T. It follows that in the absence of arbitrage opportunities portfolio C must be worth at least as much as portfolio D today. Hence,

$$
p + S _ { 0 } \geqslant K e ^ { - r T }
$$

or

$$
p \geqslant K e ^ { - r T } - S _ { 0 }
$$

Because the worst that can happen to a put option is that it expires worthless, its value cannot be negative. This means that

$$
p \geqslant \operatorname* { m a x } ( K e ^ { - r T } - S _ { 0 } ,   0 )\tag{11:5Þ}
$$

# Example 11.2

Consider a European put option on a non-dividend-paying stock when the stock price is $38, the strike price is $40, the time to maturity is 3 months, and the risk-free rate of interest is $1 0 \%$ per annum. In this case $S _ { 0 } = 3 8 , K = 4 0 ,$ , $T = 0 . 2 5 ,$ , and $r = 0 . 1 0 .$ . From equation (11.5), a lower bound for the option price is $\stackrel { \cdot } { K }   e ^ { - r T } - S _ { 0 } ,$ , or

$$
4 0 e ^ { - 0 . 1 \times 0 . 2 5 } - 3 8 = \S 1 . 0 1
$$

# 11.4 PUT–CALL PARITY

We now derive an important relationship between the prices of European put and call options that have the same strike price and time to maturity. Consider the following two portfolios that were used in the previous section:

Portfolio A : one European call option plus a zero-coupon bond that provides a payoff of K at time T

Portfolio C : one European put option plus one share of the stock.

We continue to assume that the stock pays no dividends. The call and put options have the same strike price K and the same time to maturity T.

As discussed in the previous section, the zero-coupon bond in portfolio A will be worth K at time $T .$ If the stock price $S _ { T }$ at time T proves to be above K, then the call option in portfolio A will be exercised. This means that portfolio A is worth $( S _ { T } - K ) + K = S _ { T }$ at time T in these circumstances. If $S _ { T }$ proves to be less than K, then the call option in portfolio A will expire worthless and the portfolio will be worth K at time T.
<!-- page 265 -->

Table 11.2 Values of Portfolio A and Portfolio C at time T.

<table><tr><td></td><td></td><td>$S _ { T } &gt; K$</td><td>$S _ { T } &lt; K$</td></tr><tr><td rowspan="3">Portfolio A</td><td>Call option</td><td>$S _ { T } - K$</td><td>0</td></tr><tr><td>Zero-coupon bond</td><td>K</td><td>K</td></tr><tr><td>Total</td><td>$S _ { T }$</td><td>K</td></tr><tr><td rowspan="3">Portfolio C</td><td>Put Option</td><td>0</td><td>$K - S _ { T }$</td></tr><tr><td>Share</td><td>$S _ { T }$</td><td>$S _ { T }$</td></tr><tr><td>Total</td><td>$S _ { T }$</td><td>K</td></tr></table>

In portfolio C, the share will be worth $S _ { T }$ at time T. If $\mid S _ { T }$ proves to be below $K ,$ then the put option in portfolio C will be exercised. This means that portfolio C is worth $( K - S _ { T } ) + S _ { T } = K$ at time T in these circumstances. If $S _ { T }$ proves to be greater than K, then the put option in portfolio C will expire worthless and the portfolio will be worth $S _ { T }$ at time $T .$ .

The situation is summarized in Table 11.2. If $\begin{array} { r } { \dot { \mid S _ { T } > K , } } \end{array}$ , both portfolios are worth $S _ { T }$ at time $T ; \mathrm { i f } \; S _ { T } < K ,$ , both portfolios are worth $K$ at time T. In other words, both are worth

$$
\operatorname* { m a x } ( S _ { T } , K )
$$

when the options expire at time $T .$ Because they are European, the options cannot be exercised prior to time T. Since the portfolios have identical values at time T, they must have identical values today. If this were not the case, an arbitrageur could buy the less expensive portfolio and sell the more expensive one. Because the portfolios are guaranteed to cancel each other out at time T, this trading strategy would lock in an arbitrage profit equal to the difference in the values of the two portfolios.

The components of portfolio A are worth $c$ and $K e ^ { - r T }$ today, and the components of portfolio C are worth $p$ and $S _ { 0 }$ today. Hence,

rT ¼ p þ S0 ð11:6Þ

$$
c + K e ^ { - r T } = p + S _ { 0 }
$$

This relationship is known as put–call parity. It shows that the value of a European call with a certain exercise price and exercise date can be deduced from the value of a European put with the same exercise price and exercise date, and vice versa.

To illustrate the arbitrage opportunities when equation (11.6) does not hold, suppose that the stock price is $31, the exercise price is $30, the risk-free interest rate is 10% per annum, the price of a three-month European call option is $3, and the price of a 3-month European put option is $2.25. In this case,

$$
\begin{aligned} &c + Ke^{-rT} = 3 + 30e^{-0.1 \times 3/12} = \$32.26\\ &p + S_0 = 2.25 + 31 = \$33.25\\ \end{aligned}
$$

Portfolio C is overpriced relative to portfolio A. An arbitrageur can buy the securities in portfolio A and short the securities in portfolio C. The strategy involves buying the call and shorting both the put and the stock, generating a positive cash flow of

$$
-3+2.25+31=530.25
$$
<!-- page 266 -->

up front. When invested at the risk-free interest rate, this amount grows to

$$
3 0 . 2 5 e ^ { 0 . 1 \times 0 . 2 5 } = \S 3 1 . 0 2
$$

in three months. If the stock price at expiration of the option is greater than $30, the call will be exercised. If it is less than $30, the put will be exercised. In either case, the arbitrageur ends up buying one share for $30. This share can be used to close out the short position. The net profit is therefore

$$
\S 3 1 . 0 2 - \S 3 0 . 0 0 = \S 1 . 0 2
$$

For an alternative situation, suppose that the call price is $3 and the put price is $1. In this case,

$$
c + Ke^{-rT} = 3 + 30e^{-0.1 \times 3/12} = 532.26
$$

$$
p + S _ { 0 } = 1 + 3 1 = \mathbb { S } 3 2 . 0 0
$$

Portfolio A is overpriced relative to portfolio C. An arbitrageur can short the securities in portfolio A and buy the securities in portfolio C to lock in a profit. The strategy involves shorting the call and buying both the put and the stock with an initial investment of

$$
\S 3 1 + \S 1 - \S 3 = \S 2 9
$$

When the investment is financed at the risk-free interest rate, a repayment of $2 9 e ^ { 0 . 1 \times 0 . 2 5 } = \mathbb { S } 2 9 . 7 3$ is required at the end of the three months. As in the previous case, either the call or the put will be exercised. The short call and long put option position therefore leads to the stock being sold for $30.00. The net profit is therefore

$$
\S 30.00 - \S 29.73 = \S 0.27
$$

These examples are illustrated in Table 11.3. Business Snapshot 11.1 shows how options

Table 11.3 Arbitrage opportunities when put–call parity does not hold. Stock price $\mathfrak{t} = \$31;$ interest rat $\mathtt { c } = 1 0 \% ;$ call ${ \mathrm { p r i c e } } = { \mathrm { { \mathbb { S } } } } { \mathrm { { \mathbb { S } } } }$ . Both put and call have strike price of $30 and three months to maturity.

<table><tr><td>Three-month put price ¼ $2.25</td><td>Three-month put p $r i c e = \S I$</td></tr><tr><td>Action now:</td><td>Action now:</td></tr><tr><td>Buy call for $3 Short put to realize $2.25</td><td>Borrow $29 for 3 months Short call to realize $3</td></tr><tr><td>Short the stock to realize $31</td><td>Buy put for $1</td></tr><tr><td>Invest $30.25 for 3 months</td><td>Buy the stock for $31</td></tr><tr><td>Action in 3 months $\textit { i f } S _ { T } &gt; 3 0 :$ Receive $31.02 from investment</td><td>Action in 3 months $\mathit { i f } \: S _ { T } &gt; 3 0 { : }$ Call exercised: sell stock for $30</td></tr><tr><td>Exercise call to buy stock for $30 Net profi $\mathrm { t } = \S 1 . 0 2$</td><td>Use $29.73 to repay loan Net profit $i = \S 0 . 2 7$</td></tr><tr><td>Action in 3 months if $^ { \circ } S _ { T } &lt; 3 0 :$</td><td>Action in 3 months if $S _ { T } &lt; 3 0 :$</td></tr><tr><td>Receive $31.02 from investment</td><td>Exercise put to sell stock for $30</td></tr><tr><td>Put exercised: buy stock for $30</td><td>Use $29.73 to repay loan</td></tr><tr><td>Net profi $\mathrm { t } = \mathrm { \mathfrak { H } } . \dot { 0 2 }$</td><td>Net profit ¼ $0.27</td></tr></table>
<!-- page 267 -->

# Business Snapshot 11.1 Put–Call Parity and Capital Structure

Fischer Black, Myron Scholes, and Robert Merton were the pioneers of option pricing. In the early 1970s, they also showed that options can be used to characterize the capital structure of a company. Today this analysis is widely used by financial institutions to assess a company’s credit risk.

To illustrate the analysis, consider a company that has assets that are financed with zero-coupon bonds and equity. Suppose that the bonds mature in five years at which time a principal payment of $\textit {  } {  } K$ is required. The company pays no dividends. If the assets are worth more than K in five years, the equity holders choose to repay the bond holders. If the assets are worth less than K, the equity holders choose to declare bankruptcy and the bond holders end up owning the company.

The value of the equity in five years is therefore max $( A _ { T } - K ,   0 )$ ; where $A _ { T }$ is the value of the company’s assets at that time. This shows that the equity holders have a five-year European call option on the assets of the company with a strike price of $K .$ What about the bondholders? They get $\operatorname* { m i n } ( A _ { T } , \; K )$ in five years. This is the same as $K - \operatorname* { m a x } ( K - A _ { T } ,   0 )$ Þ. This shows that today the bonds are worth the present value of K minus the value of a five-year European put option on the assets with a strike price of $K .$

To summarize, if $\cdot _ { c }$ and $p$ are the values, respectively, of the call and put options on the company’s assets, then

$$
 Value of company's equity  = c
$$

$$
\mathrm { V a l u e ~ o f ~ c o m p a n y ' s ~ d e b t } = \mathit { P V } ( \mathit { K } ) - p
$$

Denote the value of the assets of the company today by $A _ { 0 } .$ The value of the assets must equal the total value of the instruments used to finance the assets. This means that it must equal the sum of the value of the equity and the value of the debt, so that

$$
A _ { 0 } = c + [ P V ( K ) - p ]
$$

Rearranging this equation, we have

$$
c + P V ( K ) = p + A _ { 0 }
$$

This is the put–call parity result in equation (11.6) for call and put options on the assets of the company.

and put–call parity can help us understand the positions of the debt holders and equity holders in a company.

# American Options

Put–call parity holds only for European options. However, it is possible to derive some results for American option prices. It can be shown (see Problem 11.18) that, when there are no dividends,

$$
S _ { 0 } - K \leqslant C - P \leqslant S _ { 0 } - K e ^ { - r T }\tag{ð11:7Þ}
$$

# Example 11.3

An American call option on a non-dividend-paying stock with strike price $20.00 and maturity in 5 months is worth $1.50. Suppose that the current stock price is
<!-- page 268 -->

$19.00 and the risk-free interest rate is $1 0 \%$ per annum. From equation (11.7), we have

$$
19 - 20 \leqslant C - P \leqslant 19 - 20e^{-0.1 \times 5 / 12}
$$

or

$$
1 \geqslant P - C \geqslant 0.18
$$

showing that $P - C$ lies between $1.00 and $0.18. With $C$ at $1.50, P must lie between $1.68 and $2.50. In other words, upper and lower bounds for the price of an American put with the same strike price and expiration date as the American call are $2.50 and $1.68.

# 11.5 CALLS ON A NON-DIVIDEND-PAYING STOCK

In this section, we first show that it is never optimal to exercise an American call option on a non-dividend-paying stock before the expiration date.

To illustrate the general nature of the argument, consider an American call option on a non-dividend-paying stock with one month to expiration when the stock price is $70 and the strike price is $40. The option is deep in the money, and the investor who owns the option might well be tempted to exercise it immediately. However, if the investor plans to hold the stock obtained by exercising the option for more than one month, this is not the best strategy. A better course of action is to keep the option and exercise it at the end of the month. The $40 strike price is then paid out one month later than it would be if the option were exercised immediately, so that interest is earned on the $40 for one month. Because the stock pays no dividends, no income from the stock is sacrificed. A further advantage of waiting rather than exercising immediately is that there is some chance (however remote) that the stock price will fall below $40 in one month. In this case the investor will not exercise in one month and will be glad that the decision to exercise early was not taken!

This argument shows that there are no advantages to exercising early if the investor plans to keep the stock for the remaining life of the option (one month, in this case). What if the investor thinks the stock is currently overpriced and is wondering whether to exercise the option and sell the stock? In this case, the investor is better off selling the option than exercising $\mathrm { i t . } ^ { 2 }$ The option will be bought by another investor who does want to hold the stock. Such investors must exist. Otherwise the current stock price would not be $70. The price obtained for the option will be greater than its intrinsic value of $30, for the reasons mentioned earlier.

For a more formal argument, we can use equation (11.4):

$$
c \geqslant S _ { 0 } - K e ^ { - r T }
$$

Because the owner of an American call has all the exercise opportunities open to the owner of the corresponding European call, we must have $C \geqslant c .$ . Hence,

$$
C \geqslant S _ { 0 } - K e ^ { - r T }
$$

Given $r > 0 ,$ it follows that $C > S _ { 0 } - K$ when $T > 0$ . This means that C is always greater
<!-- page 269 -->

than the option’s intrinsic value prior to maturity. If it were optimal to exercise at a particular time prior to maturity, C would equal the option’s intrinsic value at that time. It follows that it can never be optimal to exercise early.

To summarize, there are two reasons an American call on a non-dividend-paying stock should not be exercised early. One relates to the insurance that it provides. A call option, when held instead of the stock itself, in effect insures the holder against the stock price falling below the strike price. Once the option has been exercised and the strike price has been exchanged for the stock price, this insurance vanishes. The other reason concerns the time value of money. From the perspective of the option holder, the later the strike price is paid out the better.

# Bounds

Because American call options are never exercised early when there are no dividends, they are equivalent to European call options, so that $C = c .$ . From equations (11.1) and (11.4), it follows that lower and upper bounds are given by

$$
\operatorname* { m a x } ( S _ { 0 } - K e ^ { - r T } , 0 ) \quad \mathrm { a n d } \quad S _ { 0 }
$$

respectively. These bounds are illustrated in Figure 11.3.

The general way in which the call price varies with the stock price, $S _ { 0 } ,$ is shown in Figure 11.4. As r or T or the stock price volatility increases, the line relating the call price to the stock price moves in the direction indicated by the arrows.

# 11.6 PUTS ON A NON-DIVIDEND-PAYING STOCK

It can be optimal to exercise an American put option on a non-dividend-paying stock early. Indeed, at any given time during its life, the put option should always be exercised early if it is sufficiently deep in the money.

To illustrate, consider an extreme situation. Suppose that the strike price is $10 and the stock price is virtually zero. By exercising immediately, an investor makes an immediate gain of $10. If the investor waits, the gain from exercise might be less than $10, but it cannot be more than $10, because negative stock prices are impossible.

Figure 11.3 Bounds for European and American call options when there are no dividends.

![](../images/c43bbc4a96ad75e150025421c13cce564a5585099f2cd9345b16b6252fa494a4.png)
<!-- page 270 -->

Figure 11.4 Variation of price of an American or European call option on a non-dividend-paying stock with the stock price. Curve moves in the direction of the arrows when there is an increase in the interest rate, time to maturity, or stock price volatility.

![](../images/17ba3d370b54fc1c3d9e358a61f40e2fc4cbed64a6d2d8299f75f8af259b4f8c.png)

Furthermore, receiving $10 now is preferable to receiving $10 in the future. It follows that the option should be exercised immediately.

Like a call option, a put option can be viewed as providing insurance. A put option, when held in conjunction with the stock, insures the holder against the stock price falling below a certain level. However, a put option is different from a call option in that it may be optimal for an investor to forgo this insurance and exercise early in order to realize the strike price immediately. In general, the early exercise of a put option becomes more attractive as $S _ { 0 }$ decreases, as r increases, and as the volatility decreases.

# Bounds

From equations (11.3) and (11.5), lower and upper bounds for a European put option when there are no dividends are given by

$$
\max(Ke^{-rT}-S_0, 0) \leqslant p \leqslant Ke^{-rT}
$$

For an American put option on a non-dividend-paying stock, the condition

$$
P \geqslant \operatorname* { m a x } ( K - S _ { 0 } , \; 0 )
$$

must apply because the option can be exercised at any time. This is a stronger condition than the one for a European put option in equation (11.5). Using the result in equation (11.2), bounds for an American put option on a non-dividend-paying stock are

$$
\max(K - S_{0}, 0) \leqslant P \leqslant K
$$

Figure 11.5 illustrates the bounds.

Figure 11.6 shows the general way in which the price of an American put option varies with $S _ { 0 } .$ . As we argued earlier, provided that $r > 0 .$ , it is always optimal to exercise an American put immediately when the stock price is sufficiently low. When early exercise is optimal, the value of the option is $K - S _ { 0 } .$ . The curve representing the value
<!-- page 271 -->

Figure 11.5 Bounds for European and American put options when there are no dividends.

![](../images/3feb8f8c3e65df3f619712b0290443df67d1a36f5b35f8896778036e27b4d7a1.png)

of the put therefore merges into the put’s intrinsic value, $K - S _ { 0 } ,$ for a sufficiently small value of $[ S _ { 0 } .$ In Figure 11.6, this value of $S _ { 0 }$ is shown as point A. The line relating the put price to the stock price moves in the direction indicated by the arrows when $r \; ,$ decreases, when the volatility increases, and when T increases.

Because there are some circumstances when it is desirable to exercise an American put option early, it follows that an American put option is always worth more than the corresponding European put option. Furthermore, because an American put is sometimes worth its intrinsic value (see Figure 11.6), it follows that a European put option must sometimes be worth less than its intrinsic value. This means that the curve representing the relationship between the put price and the stock price for a European option must be below the corresponding curve for an American option.

Figure 11.7 shows the variation of the European put price with the stock price. Note that point B in Figure 11.7, at which the price of the option is equal to its intrinsic value, must represent a higher value of the stock price than point A in Figure 11.6 because the curve in Figure 11.7 is below that in Figure 11.6. Point E in Figure 11.7 is where $S _ { 0 } = 0$ and the European put price is $K e ^ { - r T }$ .

Figure 11.6 Variation of price of an American put option with stock price. Curve moves in the direction of the arrows when the time to maturity or stock price volatility increases or when the interest rate decreases.

![](../images/fc89faa1fbfe7e2f375520698d7ec41506b0ddcd01aa7f6d41ff4df72171cc5b.png)
<!-- page 272 -->

Figure 11.7 Variation of price of a European put option with the stock price.

![](../images/fb2ff72d15d3185c90d205add8a3c1466e86e8b0d78c49f625fca71187ac0f01.png)

# 11.7 EFFECT OF DIVIDENDS

The results produced so far in this chapter have assumed that we are dealing with options on a non-dividend-paying stock. In this section, we examine the impact of dividends. We assume that the dividends that will be paid during the life of the option are known. Most exchange-traded stock options have a life of less than one year, so this assumption is often not too unreasonable. We will use D to denote the present value of the dividends during the life of the option. In the calculation of D, a dividend is assumed to occur at the time of its ex-dividend date.

# Lower Bound for Calls and Puts

We can redefine portfolios A and B as follows:

Portfolio A: one European call option plus an amount of cash equal to $D + K e ^ { - r T }$ Portfolio B: one share

A similar argument to the one used to derive equation (11.4) shows that

$$
c \geqslant \operatorname* { m a x } ( S _ { 0 } - D - K e ^ { - r T } ,   0 )\tag{11:8Þ}
$$

We can also redefine portfolios C and D as follows:

Portfolio C: one European put option plus one share

Portfolio D: an amount of cash equal to $D + K e ^ { - r T }$

A similar argument to the one used to derive equation (11.5) shows that

$$
p \geqslant \operatorname* { m a x } ( D + K e ^ { - r T } - S _ { 0 } ,   0 )\tag{11:9Þ}
$$
<!-- page 273 -->

# Early Exercise

When dividends are expected, we can no longer assert that an American call option will not be exercised early. Sometimes it is optimal to exercise an American call immediately prior to an ex-dividend date. It is never optimal to exercise a call at other times. This point is discussed further in Section 15.12.

# Put–Call Parity

Comparing the value at option maturity of the redefined portfolios A and C shows that, with dividends, the put–call parity result in equation (11.6) becomes

$$
c + D + K e ^ { - r T } = p + S _ { 0 }
$$

rT ¼ p þ S0 ð11:10Þ

Dividends cause equation (11.7) to be modified (see Problem 11.19) to

$$
S _ { 0 } - D - K \leqslant C - P \leqslant S _ { 0 } - K e ^ { - r T }\tag{ð11:11Þ}
$$

# SUMMARY

There are six factors affecting the value of a stock option: the current stock price, the strike price, the expiration date, the stock price volatility, the risk-free interest rate, and the dividends expected during the life of the option. The value of a call usually increases as the current stock price, the time to expiration, the volatility, and the risk-free interest rate increase. The value of a call decreases as the strike price and expected dividends increase. The value of a put usually increases as the strike price, the time to expiration, the volatility, and the expected dividends increase. The value of a put decreases as the current stock price and the risk-free interest rate increase.

It is possible to reach some conclusions about the value of stock options without making any assumptions about the volatility of stock prices. For example, the price of a call option on a stock must always be worth less than the price of the stock itself. Similarly, the price of a put option on a stock must always be worth less than the option’s strike price.

A European call option on a non-dividend-paying stock must be worth more than

$$
\operatorname* { m a x } ( S _ { 0 } - K e ^ { - r T } ,   0 )
$$

where $S _ { 0 }$ is the stock price, $K$ is the strike price, r is the risk-free interest rate, and $T$ is the time to expiration. $\mathbf { A }$ European put option on a non-dividend-paying stock must be worth more than

$$
\operatorname* { m a x } ( K e ^ { - r T } - S _ { 0 } ,   0 )
$$

When dividends with present value $D$ will be paid, the lower bound for a European call option becomes

$$
\operatorname* { m a x } ( S _ { 0 } - D - K e ^ { - r T } ,   0 )
$$

and the lower bound for a European put option becomes

$$
\operatorname* { m a x } ( K e ^ { - r T } + D - S _ { 0 } ,   0 )
$$
<!-- page 274 -->

Put–call parity is a relationship between the price, c, of a European call option on a stock and the price, p, of a European put option on a stock. For a non-dividend-paying stock, it is

$$
c + K e ^ { - r T } = p + S _ { 0 }
$$

For a dividend-paying stock, the put–call parity relationship is

$$
c + D + K e ^ { - r T } = p + S _ { 0 }
$$

Put–call parity does not hold for American options. However, it is possible to use arbitrage arguments to obtain upper and lower bounds for the difference between the price of an American call and the price of an American put.

In Chapter 15, we will carry the analyses in this chapter further by making specific assumptions about the probabilistic behavior of stock prices. The analysis will enable us to derive exact pricing formulas for European stock options. In Chapters 13 and 21, we will see how numerical procedures can be used to price American options.

# FURTHER READING

Broadie, M., and J. Detemple. ‘‘American Option Valuation: New Bounds, Approximations, and a Comparison of Existing Methods,’’ Review of Financial Studies, 9, 4 (1996): 1211–50.

Merton, R. C.. ‘‘On the Pricing of Corporate Debt: The Risk Structure of Interest Rates,’’ Journal of Finance, 29, 2 (1974): 449–70.

Merton, R. C. ‘‘The Relationship between Put and Call Prices: Comment,’’ Journal of Finance, 28 (March 1973): 183–84.

Stoll, H. R. ‘‘The Relationship between Put and Call Option Prices,’’ Journal of Finance, 24 (December 1969): 801–24.

# Practice Questions (Answers in Solutions Manual)

11.1. List the six factors that affect stock option prices.

11.2. What is a lower bound for the price of a 4-month call option on a non-dividend-paying stock when the stock price is $28, the strike price is $25, and the risk-free interest rate is 8% per annum?

11.3. What is a lower bound for the price of a 1-month European put option on a non-dividend-paying stock when the stock price is $12, the strike price is $15, and the riskfree interest rate is 6% per annum?

11.4. Give two reasons why the early exercise of an American call option on a non-dividendpaying stock is not optimal. The first reason should involve the time value of money. The second should apply even if interest rates are zero.

11.5. ‘‘The early exercise of an American put is a trade-off between the time value of money and the insurance value of a put.’’ Explain this statement.

11.6. Why is an American call option on a dividend-paying stock always worth at least as much as its intrinsic value. Is the same true of a European call option? Explain your answer.
<!-- page 275 -->

11.7. The price of a non-dividend-paying stock is $19 and the price of a 3-month European call option on the stock with a strike price of $20 is $1. The risk-free rate is 4% per annum. What is the price of a 3-month European put option with a strike price of $20?

11.8. Explain why the arguments leading to put–call parity for European options cannot be used to give a similar result for American options.

11.9. What is a lower bound for the price of a 6-month call option on a non-dividend-paying stock when the stock price is $80, the strike price is $75, and the risk-free interest rate is 10% per annum?

11.10. What is a lower bound for the price of a 2-month European put option on a non-dividend-paying stock when the stock price is $58, the strike price is $65, and the riskfree interest rate is 5% per annum?

11.11. A 4-month European call option on a dividend-paying stock is currently selling for $5. The stock price is $64, the strike price is $60, and a dividend of $0.80 is expected in 1 month. The risk-free interest rate is 12% per annum for all maturities. What opportunities are there for an arbitrageur?

11.12. A 1-month European put option on a non-dividend-paying stock is currently selling for $2:50. The stock price is $47, the strike price is $50, and the risk-free interest rate is 6% per annum. What opportunities are there for an arbitrageur?

11.13. Give an intuitive explanation of why the early exercise of an American put becomes more attractive as the risk-free rate increases and volatility decreases.

11.14. The price of a European call that expires in 6 months and has a strike price of $30 is $2. The underlying stock price is $29, and a dividend of $0.50 is expected in 2 months and again in 5 months. Interest rates (all maturities) are 10%. What is the price of a European put option that expires in 6 months and has a strike price of $30?

11.15. Explain the arbitrage opportunities in Problem 11.14 if the European put price is $3.

11.16. The price of an American call on a non-dividend-paying stock is $4. The stock price is $31, the strike price is $30, and the expiration date is in 3 months. The risk-free interest rate is 8%. Derive upper and lower bounds for the price of an American put on the same stock with the same strike price and expiration date.

11.17. Explain carefully the arbitrage opportunities in Problem 11.16 if the American put price is greater than the calculated upper bound.

11.18. Prove the result in equation (11.7). (Hint: For the first part of the relationship, consider (a) a portfolio consisting of a European call plus an amount of cash equal to K, and (b) a portfolio consisting of an American put option plus one share.)

11.19. Prove the result in equation (11.11). (Hint: For the first part of the relationship, consider (a) a portfolio consisting of a European call plus an amount of cash equal to D þ K, and (b) a portfolio consisting of an American put option plus one share.)

11.20. Consider a 5-year call option on a non-dividend-paying stock granted to employees. The option can be exercised at any time after the end of the first year. Unlike a regular exchange-traded call option, the employee stock option cannot be sold. What is the likely impact of this restriction on the early-exercise decision?

11.21. Use the software DerivaGem to verify that Figures 11.1 and 11.2 are correct.
<!-- page 276 -->

# Further Questions

11.22. Calls were traded on exchanges before puts. During the period of time when calls were traded but puts were not traded, how would you create a European put option on a non-dividend-paying stock synthetically.

11.23. The prices of European call and put options on a non-dividend-paying stock with an expiration date in 12 months and a strike price of $120 are $20 and $5, respectively. The current stock price is $130. What is the implied risk-free rate?

11.24. A European call option and put option on a stock both have a strike price of $20 and an expiration date in 3 months. Both sell for $3. The risk-free interest rate is 10% per annum, the current stock price is $19, and a $1 dividend is expected in 1 month. Identify the arbitrage opportunity open to a trader.

11.25. Suppose that $c _ { 1 } ,   c _ { 2 } ,$ , and $c _ { 3 }$ are the prices of European call options with strike prices $K _ { 1 } ,$ $K _ { 2 } ,$ , and $K _ { 3 } ,$ , respectively, where $K _ { 3 } > K _ { 2 } > K _ { 1 }$ and $K_{3}-K_{2}\stackrel{\frown}{=}K_{2}-K_{1}$ . All options have the same maturity. Show that

$$
c _ { 2 } \leqslant 0 . 5 ( c _ { 1 } + c _ { 3 } )
$$

(Hint: Consider a portfolio that is long one option with strike price $K _ { 1 } .$ , long one option with strike price $K _ { 3 } ,$ , and short two options with strike price $K _ { 2 \cdot } )$

11.26. What is the result corresponding to that in Problem 11.25 for European put options?

11.27. You are the manager and sole owner of a highly leveraged company. All the debt will mature in 1 year. If at that time the value of the company is greater than the face value of the debt, you will pay off the debt. If the value of the company is less than the face value of the debt, you will declare bankruptcy and the debt holders will own the company. (a) Express your position as an option on the value of the company.

(b) Express the position of the debt holders in terms of options on the value of the company.

(c) What can you do to increase the value of your position?

11.28. Consider an option on a stock when the stock price is $41, the strike price is $40, the risk-free rate is 6%, the volatility is 35%, and the time to maturity is 1 year. Assume that a dividend of $0.50 is expected after 6 months.

(a) Use DerivaGem to value the option assuming it is a European call.

(b) Use DerivaGem to value the option assuming it is a European put.

(c) Verify that put–call parity holds.

(d) Explore using DerivaGem what happens to the price of the options as the time to maturity becomes very large and there are no dividends. Explain your results.

11.29. Consider a put option on a non-dividend-paying stock when the stock price is $40, the strike price is $42, the risk-free interest rate is 2%, the volatility is 25% per annum, and the time to maturity is three months. Use DerivaGem to determine the following: (a) The price of the option if it is European (use Black–Scholes: European)

(b) The price of the option if it is American (use Binomial: American with 100 tree steps) (c) Point B in Figure 11.7.

11.30. Section 11.1 gives an example of a situation where the value of a European call option decreases as the time to maturity is increased. Give an example of a situation where the same thing happens for a European put option.
