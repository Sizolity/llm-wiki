<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 277-296 | Chapter 12. Trading strategies involving options -->

<!-- page 277 -->

# Trading Strategies Involving Options

We discussed the profit pattern from an investment in a single option in Chapter 10. In this chapter we look at what can be achieved when an option is traded in conjunction with other assets. In particular, we examine the properties of portfolios consisting of (a) an option and a zero-coupon bond, (b) an option and the asset underlying the option, and (c) two or more options on the same asset.

A natural question is why a trader would want the profit patterns discussed here. The answer is that the choices a trader makes depend on the trader’s judgment about how prices will move and the trader’s willingness to take risks. Principal-protected notes, discussed in Section 12.1 appeal to individuals who are risk-averse. They do not want to risk losing their principal, but have an opinion about whether a particular asset will increase or decrease in value and are prepared to let the return on principal depend on whether they are right. If a trader is willing to take rather more risk than this, he or she could choose a bull or bear spread, discussed in Section 12.3. Yet more risk would be taken with a straightforward long position in a call or put option.

Suppose that a trader feels there will be a big move in price of an asset, but does not know whether this will be up or down. There are a number of alternative trading strategies. A risk-averse trader might choose a reverse butterfly spread, discussed in Section 12.3, where there will be a small gain if the trader’s hunch is correct and a small loss if it is not. A more aggressive investor might choose a straddle or strangle, discussed in Section 12.4, where potential gains and losses are larger.

Further trading strategies involving options are considered in later chapters. For example, Chapter 17 shows how options on stock indices can be used to manage the risks in a stock portfolio and explains how range forward contracts can be used to hedge a foreign exchange exposure; Chapter 19 covers the way in which Greek letters are used to manage the risks when derivatives are traded; Chapter 26 covers exotic options and what is known as static options replication.

# 12.1 PRINCIPAL-PROTECTED NOTES

Options are often used to create what are termed principal-protected notes for the retail market. These are products that appeal to conservative investors. The return earned by the investor depends on the performance of a stock, a stock index, or other risky asset,
<!-- page 278 -->

but the initial principal amount invested is not at risk. An example will illustrate how a simple principal-protected note can be created.

# Example 12.1

Suppose that the 3-year interest rate is 6% with continuous compounding. This means that $1 { , } 0 0 0 e ^ { - { \stackrel { \circ } { 0 . 0 6 } } \times 3 } = \mathbb { S } 8 3 5 . 2 7$ will grow to $1,000 in 3 years. The difference between $1,000 and $835.27 is $164.73. Suppose that a stock portfolio is worth $1,000 and provides a dividend yield of 1.5% per annum. Suppose further that a 3-year at-the-money European call option on the stock portfolio can be purchased for less than $164.73. (From DerivaGem, it can be verified that this will be the case if the volatility of the value of the portfolio is less than about 15%.) A bank can offer clients a $1,000 investment opportunity consisting of:

1. A 3-year zero-coupon bond with a principal of $1,000

2. A 3-year at-the-money European call option on the stock portfolio.

If the value of the porfolio increases the investor gets whatever $1,000 invested in the portfolio would have grown to. (This is because the zero-coupon bond pays off $1,000 and this equals the strike price of the option.) If the value of the portfolio goes down, the option has no value, but payoff from the zero-coupon bond ensures that the investor receives the original $1,000 principal invested.

The attraction of a principal-protected note is that an investor is able to take a risky position without risking any principal. The worst that can happen is that the investor loses the chance to earn interest, or other income such as dividends, on the initial investment for the life of the note.

There are many variations on the product we have described. An investor who thinks that the price of an asset will decline can buy a principal-protected note consisting of a zero-coupon bond plus a put option. The investor’s payoff in 3 years is then $1,000 plus the payoff (if any) from the put option.

Is a principal-protected note a good deal from the retail investor’s perspective? A bank will always build in a profit for itself when it creates a principal-protected note. This means that, in Example 12.1, the zero-coupon bond plus the call option will always cost the bank less than $1,000. In addition, investors are taking the risk that the bank will not be in a position to make the payoff on the principal-protected note at maturity. (Some retail investors lost money on principal-protected notes created by Lehman Brothers when it failed in 2008.) In some situations, therefore, an investor will be better off if he or she buys the underlying option in the usual way and invests the remaining principal in a risk-free investment. However, this is not always the case. The investor is likely to face wider bid–offer spreads on the option than the bank and is likely to earn lower interest rates than the bank. It is therefore possible that the bank can add value for the investor while making a profit itself.

Now let us look at the principal-protected notes from the perspective of the bank. The economic viability of the structure in Example 12.1 depends critically on the level of interest rates and the volatility of the portfolio. If the interest rate is 3% instead of 6%, the bank has only $1 { , } 0 0 0 - 1 { , } \overbrace { 0 0 0 e ^ { - 0 . 0 3 \times 3 } } = \mathbb { S } 8 6 . 0 7$ with which to buy the call option. If interest rates are 6%, but the volatility is 25% instead of 15%, the price of the option would be about $221. In either of these circumstances, the product described in Example 12.1 cannot be profitably created by the bank. However, there are a number
<!-- page 279 -->

of ways the bank can still create a viable 3-year product. For example, the strike price of the option can be increased so that the value of the portfolio has to rise by, say, 15% before the investor makes a gain; the investor’s return could be capped; the return of the investor could depend on the average price of the asset instead of the final price; a knockout barrier could be specified. The derivatives involved in some of these alternatives will be discussed later in the book. (Capping the option corresponds to the creation of a bull spread for the investor and will be discussed later in this chapter.)

One way in which a bank can sometimes create a profitable principal-protected note when interest rates are low or volatilities are high is by increasing its life. Consider the situation in Example 12.1 when (a) the interest rate is 3% rather than 6% and (b) the stock portfolio has a volatility of 15% and provides a dividend yield of 1.5%. DerivaGem shows that a 3-year at-the-money European option costs about $119. This is more than the funds available to purchase it $\stackrel { \star } { ( 1 , 0 0 0 - 1 , 0 0 0 e ^ { - 0 . 0 3 \times 3 } = 5 8 6 . 0 7 ) }$ . A 10-year at-the-money option costs about $217. This is less than the funds available to purchase it $( 1 { , } 0 0 0 - 1 { , } 0 0 0 e ^ { - 0 . 0 3 \times 1 0 } = \mathbb { S } 2 5 9 . 1 8 )$ , making the structure profitable. When the life is increased to 20 years, the option cost is about $281, which is much less than the funds available to purchase it $(1, \stackrel{1}{000} - 1, 000e^{-0.03 \times 20} = \stackrel{2}{\mathbb{S}} \stackrel{1}{451} .19)$ , so that the structure is even more profitable.

A critical variable for the bank in our example is the dividend yield. The higher it is, the more profitable the product is for the bank. If the dividend yield were zero, the principal-protected note in Example 12.1 cannot be profitable for the bank no matter how long it lasts. (This follows from equation (11.4).)

# 12.2 TRADING AN OPTION AND THE UNDERLYING ASSET

For convenience, we will assume that the asset underlying the options considered in the rest of the chapter is a stock. (Similar trading strategies can be developed for other underlying assets.) We will also follow the usual practice of calculating the profit from a trading strategy as the final payoff minus the initial cost without any discounting.

There are a number of different trading strategies involving a single option on a stock and the stock itself. The profits from these are illustrated in Figure 12.1. In this figure and in other figures throughout this chapter, the dashed line shows the relationship between profit and the stock price for the individual securities constituting the portfolio, whereas the solid line shows the relationship between profit and the stock price for the whole portfolio.

In Figure 12.1a, the portfolio consists of a long position in a stock plus a short position in a European call option. This is known as writing a covered call. The long stock position ‘‘covers’’ or protects the investor from the payoff on the short call that becomes necessary if there is a sharp rise in the stock price. In Figure 12.1b, a short position in a stock is combined with a long position in a call option. This is the reverse of writing a covered call. In Figure 12.1c, the investment strategy involves buying a European put option on a stock and the stock itself. This is referred to as a protective put strategy. In Figure 12.1d, a short position in a put option is combined with a short position in the stock. This is the reverse of a protective put.

The profit patterns in Figures 12.1a, b, c, d have the same general shape as the profit patterns discussed in Chapter 10 for short put, long put, long call, and short call,
<!-- page 280 -->

Figure 12 .1 Profit patterns (a) long position in a stock combined with short position in a call; (b) short position in a stock combined with long position in a call; (c) long position in a put combined with long position in a stock; (d) short position in a put combined with short position in a stock.

![](../images/c6e98457e89a0c4647545026652779b346aad48a76711c116c81d09ab82acf22.png)

(a)

![](../images/599b79a9511f31742d07a55b83e2afb01ac69ce2ba8296dfd93964d44759f59c.png)

(b)

![](../images/facfb4087871c33f298654cde197102d8d05a24ef43efd34b61ac87e2fc5f817.png)

![](../images/ad207c5d20bfc145abe718dcc6705dc5c4e3c7c8e4e49ef643a427324dfeab14.png)

respectively. Put–call parity provides a way of understanding why this is so. From Chapter 11, the put–call parity relationship is

ð12:1Þ

$$
p + S _ { 0 } = c + K e ^ { - r T } + D
$$

where $p$ is the price of a European put, $S _ { 0 }$ is the stock price, c is the price of a European call, K is the strike price of both call and put, r is the risk-free interest rate, T is the time to maturity of both call and put, and D is the present value of the dividends anticipated during the life of the options.
<!-- page 281 -->

Equation (12.1) shows that a long position in a European put combined with a long position in the stock is equivalent to a long European call position plus a certain amount $( = K e ^ { - r T } + D )$ of cash. This explains why the profit pattern in Figure 12.1c is similar to the profit pattern from a long call position. The position in Figure 12.1d is the reverse of that in Figure 12.1c and therefore leads to a profit pattern similar to that from a short call position.

Equation (12.1) can be rearranged to become

$$
S _ { 0 } - c = K e ^ { - r T } + D - p
$$

This shows that a long position in a stock combined with a short position in a European call is equivalent to a short European put position plus a certain amount $( = K e ^ { - r T } + D )$ of cash. This equality explains why the profit pattern in Figure 12.1a is similar to the profit pattern from a short put position. The position in Figure 12.1b is the reverse of that in Figure 12.1a and therefore leads to a profit pattern similar to that from a long put position.

# 12.3 SPREADS

A spread trading strategy involves taking a position in two or more options of the same type (i.e., two or more calls or two or more puts).

# Bull Spreads

One of the most popular types of spreads is a bull spread. This can be created by buying a European call option on a stock with a certain strike price and selling a European call option on the same stock with a higher strike price. Both options have the same expiration date. The strategy is illustrated in Figure 12.2. The profits from the two option positions taken separately are shown by the dashed lines. The profit from the whole strategy is the sum of the profits given by the dashed lines and is indicated by the solid line. Because a call price always decreases as the strike price increases, the value of the option sold is always less than the value of the option bought. A bull spread, when created from calls, therefore requires an initial investment.

Suppose that $K _ { 1 }$ is the strike price of the call option bought, $K _ { 2 }$ is the strike price of

Figure 12.2 Profit from bull spread created using call options.

![](../images/139aeb6163f3b71d809f32d145bb0c0785a59ffa315699bc6aa6f25ec2283bde.png)
<!-- page 282 -->

Table 12.1 Payoff from a bull spread created using calls.

<table><tr><td>Stock price range</td><td>Payofffrom long call option</td><td>Payofffrom short call option</td><td>Total $p a y o \mathcal { H }$</td></tr><tr><td>$S _ { T } \leqslant K _ { 1 }$</td><td>0</td><td>0</td><td>0</td></tr><tr><td>$K _ { 1 } &lt; S _ { T } &lt; K _ { 2 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>0</td><td>$S _ { T } - K _ { 1 }$</td></tr><tr><td>$S _ { T } \geqslant K _ { 2 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>$- ( S _ { T } - K _ { 2 } )$</td><td>$K _ { 2 } - K _ { 1 }$</td></tr></table>

the call option sold, and $S _ { T }$ is the stock price on the expiration date of the options. Table 12.1 shows the total payoff that will be realized from a bull spread in different circumstances. If the stock price does well and is greater than the higher strike price, the payoff is the difference between the two strike prices, or $K _ { 2 } - K _ { 1 }$ . If the stock price on the expiration date lies between the two strike prices, the payoff is $S _ { T } - K _ { 1 }$ . If the stock price on the expiration date is below the lower strike price, the payoff is zero. The profit in Figure 12.2 is calculated by subtracting the initial investment from the payoff.

A bull spread strategy limits the investor’s upside as well as downside risk. The strategy can be described by saying that the investor has a call option with a strike price equal to $K _ { 1 }$ and has chosen to give up some upside potential by selling a call option with strike price $K _ { 2 } \; ( K _ { 2 } > K _ { 1 } )$ . In return for giving up the upside potential, the investor gets the price of the option with strike price $K _ { 2 } .$ . Three types of bull spreads can be distinguished:

1. Both calls are initially out of the money.

2. One call is initially in the money; the other call is initially out of the money.

3. Both calls are initially in the money.

The most aggressive bull spreads are those of type 1. They cost very little to set up and have a small probability of giving a relatively high payoff $( = K _ { 2 } - K _ { 1 } )$ . As we move from type 1 to type 2 and from type 2 to type 3, the spreads become more conservative.

# Example 12.2

An investor buys for $3 a 3-month European call with a strike price of $30 and sells for $1 a 3-month European call with a strike price of $35. The payoff from this bull spread strategy is $5 if the stock price is above $35, and zero if it is below $30. If the stock price is between $30 and $35, the payoff is the amount by which the stock price exceeds $30. The cost of the strategy is $\S 3 - \S 1 = \S 2$ . So the profit is:

<table><tr><td>Stock price range</td><td>$P r o f t$</td></tr><tr><td>$S _ { T } \leqslant 3 0$</td><td>2</td></tr><tr><td>$3 0 &lt; S _ { T } &lt; 3 5$ $S _ { T } \geqslant 3 5$</td><td>$S _ { T } - 3 2$ 3</td></tr></table>

Bull spreads can also be created by buying a European put with a low strike price and selling a European put with a high strike price, as illustrated in Figure 12.3. Unlike bull spreads created from calls, those created from puts involve a positive up-front cash flow to the investor (ignoring margin requirements) and a payoff that is either negative or zero.
<!-- page 283 -->

Figure 12.3 Profit from bull spread created using put options.

![](../images/a9fdcda48beaaef1283724f1fb6f209b0b70273d5c8344a654abdf0c526e6e55.png)

# Bear Spreads

An investor who enters into a bull spread is hoping that the stock price will increase. By contrast, an investor who enters into a bear spread is hoping that the stock price will decline. Bear spreads can be created by buying a European put with one strike price and selling a European put with another strike price. The strike price of the option purchased is greater than the strike price of the option sold. (This is in contrast to a bull spread, where the strike price of the option purchased is always less than the strike price of the option sold.) In Figure 12.4, the profit from the spread is shown by the solid line. A bear spread created from puts involves an initial cash outflow because the price of the put sold is less than the price of the put purchased. In essence, the investor has bought a put with a certain strike price and chosen to give up some of the profit potential by selling a put with a lower strike price. In return for the profit given up, the investor gets the price of the option sold.

Assume that the strike prices are $K _ { 1 }$ and $K _ { 2 } ,$ with $K _ { 1 } < K _ { 2 } .$ . Table 12.2 shows the payoff that will be realized from a bear spread in different circumstances. If the stock

Figure 12.4 Profit from bear spread created using put options.

![](../images/0e26f0361d3e90479618e2899d9f308fc454388b33df283493cb61d913f99c68.png)
<!-- page 284 -->

Table 12.2 Payoff from a bear spread created with put options.

<table><tr><td>Stock price range</td><td>Payofffrom long put option</td><td>Payofffrom short put option</td><td>Total $p a y o \mathcal { H }$</td></tr><tr><td>$S _ { T } \leqslant K _ { 1 }$</td><td>$K _ { 2 } - S _ { T }$</td><td>$- ( K _ { 1 } - S _ { T } )$</td><td>$K _ { 2 } - K _ { 1 }$</td></tr><tr><td>$K _ { 1 } &lt; S _ { T } &lt; K _ { 2 }$</td><td>$K _ { 2 } - S _ { T }$</td><td>0</td><td>$K _ { 2 } - S _ { T }$</td></tr><tr><td>$S _ { T } \geqslant K _ { 2 }$</td><td>0</td><td>0</td><td>0</td></tr></table>

price is greater than $K _ { 2 } ,$ the payoff is zero. If the stock price is less than $K _ { 1 } ,$ , the payoff is $K _ { 2 } - K _ { 1 }$ . If the stock price is between $K _ { 1 }$ and $K _ { 2 } ,$ , the payoff is $K _ { 2 } - S _ { T }$ . The profit is calculated by subtracting the initial cost from the payoff.

# Example 12.3

An investor buys for $3 a 3-month European put with a strike price of $35 and sells for $1 a 3-month European put with a strike price of $30. The payoff from this bear spread strategy is zero if the stock price is above $35, and $5 if it is below $30. If the stock price is between $30 and $35, the payoff is $3 5 - S _ { T }$ . The options cost $\S 3 - \bar { \S 1 } = \S 2$ up front. So the profit is:

<table><tr><td>Stock price range</td><td>$P r o f t$</td></tr><tr><td>$S _ { T } \leqslant 3 0$</td><td>$+ 3$</td></tr><tr><td>$3 0 &lt; S _ { T } &lt; 3 5$</td><td>$3 3 - S _ { T }$</td></tr><tr><td>$S _ { T } \geqslant 3 5$</td><td>$^ { - 2 }$</td></tr></table>

Like bull spreads, bear spreads limit both the upside profit potential and the downside risk. Bear spreads can be created using calls instead of puts. The investor buys a call with a high strike price and sells a call with a low strike price, as illustrated in Figure 12.5. Bear spreads created with calls involve an initial cash inflow (ignoring margin requirements).

Figure 12.5 Profit from bear spread created using call options.

![](../images/3ea8f3a32503f459c761c9ff9cbcf0c9e887743114fe7b58845b8184814bcc85.png)
<!-- page 285 -->

Table 12.3 Payoff from a box spread.

<table><tr><td>Stock price range</td><td>Payofffrom bull call spread</td><td>Payofffrom bear put spread</td><td>Total $p a y o \mathcal { H }$</td></tr><tr><td>$S _ { T } \leqslant K _ { 1 }$</td><td>0</td><td>$K _ { 2 } - K _ { 1 }$</td><td>$K _ { 2 } - K _ { 1 }$</td></tr><tr><td>$K _ { 1 } &lt; S _ { T } &lt; K _ { 2 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>$K _ { 2 } - S _ { T }$</td><td>$K _ { 2 } - K _ { 1 }$</td></tr><tr><td>$S _ { T } \geqslant K _ { 2 }$</td><td>$K _ { 2 } - K _ { 1 }$</td><td>0</td><td>$K _ { 2 } - K _ { 1 }$</td></tr></table>

# Box Spreads

A box spread is a combination of a bull call spread with strike prices $K _ { 1 }$ and $K _ { 2 }$ and a bear put spread with the same two strike prices. As shown in Table 12.3, the payoff from a box spread is always $K _ { 2 } - K _ { 1 }$ . The value of a box spread is therefore always the present value of this payoff or $( K _ { 2 } - K _ { 1 } ) e ^ { - r T }$ . If it has a different value there is an arbitrage opportunity. If the market price of the box spread is too low, it is profitable to buy the box. This involves buying a call with strike price $K _ { 1 } ,$ , buying a put with strike price $K _ { 2 } ,$ selling a call with strike price $K _ { 2 } ,$ and selling a put with strike price $K _ { 1 } .$ . If the market price of the box spread is too high, it is profitable to sell the box. This involves buying a call with strike price $K _ { 2 } ,$ , buying a put with strike price $K _ { 1 } ,$ , selling a call with strike price $K _ { 1 } ,$ , and selling a put with strike price $K _ { 2 }$ .

It is important to realize that a box-spread arbitrage only works with European options. Many of the options that trade on exchanges are American. As shown in Business Snapshot 12.1, inexperienced traders who treat American options as European are liable to lose money.

# Butterfly Spreads

A butterfly spread involves positions in options with three different strike prices. It can be created by buying a European call option with a relatively low strike price $K _ { 1 } ,$

Figure 12.6 Profit from butterfly spread using call options.

![](../images/396eef355fc11b2310dd3161cc534b50e3092ee54e318a489a918094218eaafd.png)
<!-- page 286 -->

# Business Snapshot 12.1 Losing Money with Box Spreads

<table><tr><td>Suppose that a stock has a price of $50 and a volatility of 30%. No dividends are expected and the risk-free rate is 8%. A trader offers you the chance to sell on the CBOE a 2-month box spread where the strike prices are $55 and $60 for $5.10. Should you do the trade? The trade certainly sounds attractive. In this case $K_{1} = 55,   K_{2} = 60,$ and the payoff is certain to be $5 in 2 months. By selling the box spread for $5.10 and investing the funds for 2 months you would have more than enough funds to meet the $5 payoff in 2 months. The theoretical value of the box spread today is $5 \times e^{-0.08 \times 2 / 12} \stackrel{\cdot}{=} \mathring{\mathbb{S}} 4.93.$ Unfortunately there is a snag. CBOE stock options are American and the $5 payoff from the box spread is calculated on the assumption that the options comprising the box are European. Option prices for this example (calculated using DerivaGem) are shown in the table below. A bull call spread where the strike prices are $55 and $60 costs $0.96 - 0.26 = \$0.70.$ . (This is the same for both European and American options because, as we saw in Chapter 11, the price of a European call is the same as the price of an American call when there are no dividends.) A bear put spread with the same strike prices costs $9.46 - 5.23 = \$4.23\$$ if the options are European and $10.00 - 5.44 = \$4.56$ if they are American. The combined value of both spreads if they are created with European options is $0.70 + 4.23 = \$4.93$ This is the theoretical box spread price calculated above. The combined value of buying both spreads if they are American is $0.70 + 4.56 = \$5.26$ . Selling a box spread created with American options for $5.10 would not be a good trade. You would realize this almost immediately as the trade involves selling a $60 strike put and this would be exercised against you almost as soon as you sold it!</td></tr><tr><td>Option Strike European American</td></tr><tr><td>type price option price option price</td></tr><tr><td>Call 60 0.26 0.26</td></tr><tr><td>Call 55 0.96 0.96</td></tr><tr><td>Put 60 9.46 10.00</td></tr><tr><td>Put 55 5.23 5.44</td></tr></table>

Table 12.4 Payoff from a butterfly spread.

<table><tr><td>Stock price range</td><td>Payoff from first long call</td><td>Payoff from second long call</td><td>Payoff from short calls</td><td>Total $p a y o \mathcal { H } ^ { * }$</td></tr><tr><td>$S _ { T } \leqslant K _ { 1 }$</td><td>0</td><td>0</td><td>0</td><td>0</td></tr><tr><td>$K _ { 1 } &lt; S _ { T } \leqslant K _ { 2 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>0</td><td>0</td><td>$S _ { T } - K _ { 1 }$</td></tr><tr><td>$K _ { 2 } &lt; S _ { T } &lt; K _ { 3 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>0</td><td>$- 2 ( S _ { T } - K _ { 2 } )$</td><td>$K _ { 3 } - S _ { T }$</td></tr><tr><td>$S _ { T } \geqslant K _ { 3 }$</td><td>$S _ { T } - K _ { 1 }$</td><td>$S _ { T } - K _ { 3 }$</td><td>$- 2 ( S _ { T } - K _ { 2 } )$</td><td>0</td></tr></table>

\* These payoffs are calculated using the relationship $K_{2}=0.5(K_{1}+K_{3})$ .
<!-- page 287 -->

buying a European call option with a relatively high strike price $K _ { 3 } ,$ and selling two European call options with a strike price $K _ { 2 }$ that is halfway between $K _ { 1 }$ and $K _ { 3 }$ . Generally, $K _ { 2 }$ is close to the current stock price. The pattern of profits from the strategy is shown in Figure 12.6. A butterfly spread leads to a profit if the stock price stays close to $K _ { 2 } ,$ , but gives rise to a small loss if there is a significant stock price move in either direction. It is therefore an appropriate strategy for an investor who feels that large stock price moves are unlikely. The strategy requires a small investment initially. The payoff from a butterfly spread is shown in Table 12.4.

Suppose that a certain stock is currently worth $61. Consider an investor who feels that a significant price move in the next 6 months is unlikely. Suppose that the market prices of 6-month European calls are as follows:

<table><tbody><tr><td>Strike price ($ )</td><td>Call price ($)</td></tr><tr><td>55</td><td>10</td></tr><tr><td>60</td><td>7</td></tr><tr><td>65</td><td>5</td></tr></tbody></table>

The investor could create a butterfly spread by buying one call with a $55 strike price, buying one call with a $65 strike price, and selling two calls with a $60 strike price. It costs $\bar { \mathbb { S } } 1 0 + \mathbb { S } 5 - ( 2 \times \mathbb { S } 7 ) = \mathbb { S } 1$ to create the spread. If the stock price in 6 months is greater than $65 or less than $55, the total payoff is zero, and the investor incurs a net loss of $1. If the stock price is between $56 and $64, a profit is made. The maximum profit, $4, occurs when the stock price in 6 months is $60.

Butterfly spreads can be created using put options. The investor buys two European puts, one with a low strike price and one with a high strike price, and sells two European puts with an intermediate strike price, as illustrated in Figure 12.7. The butterfly spread in the example considered above would be created by buying one put with a strike price of $55, another with a strike price of $65, and selling two puts with a strike price of $60. The use of put options results in exactly the same spread as the use of call options. Put–call parity can be used to show that the initial investment is the same in both cases.

Figure 12.7 Profit from butterfly spread using put options.

![](../images/464ad4fb7d99d331a72884db1dc100aa632deffadfd4738c68d52de08b0b28ed.png)
<!-- page 288 -->

A butterfly spread can be sold or shorted by following the reverse strategy. Options are sold with strike prices of $K _ { 1 }$ and $K _ { 3 } ,$ , and two options with the middle strike price $K _ { 2 }$ are purchased. This strategy produces a modest profit if there is a significant movement in the stock price.

# Calendar Spreads

Up to now we have assumed that the options used to create a spread all expire at the same time. We now move on to calendar spreads in which the options have the same strike price and different expiration dates.

A calendar spread can be created by selling a European call option with a certain strike price and buying a longer-maturity Eurpean call option with the same strike price. The longer the maturity of an option, the more expensive it usually is. A calendar spread therefore usually requires an initial investment. Profit diagrams for calendar spreads are usually produced so that they show the profit when the short-maturity option expires on the assumption that the long-maturity option is closed out at that time. The profit pattern for a calendar spread produced from call options is shown in Figure 12.8. The pattern is similar to the profit from the butterfly spread in Figure 12.6. The investor makes a profit if the stock price at the expiration of the short-maturity option is close to the strike price of the short-maturity option. However, a loss is incurred when the stock price is significantly above or significantly below this strike price.

To understand the profit pattern from a calendar spread, first consider what happens if the stock price is very low when the short-maturity option expires. The short-maturity option is worthless and the value of the long-maturity option is close to zero. The investor therefore incurs a loss that is close to the cost of setting up the spread initially. Consider next what happens if the stock price, $S _ { T } ,$ , is very high when the short-maturity option expires. The short-maturity option costs the investor $S _ { T } - K$ , and the longmaturity option is worth close to $S _ { T } - K ,$ , where K is the strike price of the options. Again, the investor makes a net loss that is close to the cost of setting up the spread

Figure 12.8 Profit from calendar spread created using two call options, calculated at the time when the short-maturity call option expires.

![](../images/e327947a166374c20030d043985f12153cc284a1e8f04fb58b6e6801544607e7.png)
<!-- page 289 -->

Figure 12.9 Profit from calendar spread created using two put options, calculated at the time when the short-maturity put option expires.

![](../images/88addc4bbde4246dd0837ea8024f6100b73c81f20e03a6c654fde69cbcc895e1.png)

initially. If $S _ { T }$ is close to K, the short-maturity option costs the investor either a small amount or nothing at all. However, the long-maturity option is still quite valuable. In this case a significant net profit is made.

In a neutral calendar spread, a strike price close to the current stock price is chosen. A bullish calendar spread involves a higher strike price, whereas a bearish calendar spread involves a lower strike price.

Calendar spreads can be created with put options as well as call options. The investor buys a long-maturity put option and sells a short-maturity put option. As shown in Figure 12.9, the profit pattern is similar to that obtained from using calls.

A reverse calendar spread is the opposite to that in Figures 12.8 and 12.9. The investor buys a short-maturity option and sells a long-maturity option. A small profit arises if the stock price at the expiration of the short-maturity option is well above or well below the strike price of the short-maturity option. However, a loss results if it is close to the strike price.

# Diagonal Spreads

Bull, bear, and calendar spreads can all be created from a long position in one call and a short position in another call. In the case of bull and bear spreads, the calls have different strike prices and the same expiration date. In the case of calendar spreads, the calls have the same strike price and different expiration dates.

In a diagonal spread both the expiration date and the strike price of the calls are different. This increases the range of profit patterns that are possible.

# 12.4 COMBINATIONS

A combination is an option trading strategy that involves taking a position in both calls and puts on the same stock. We will consider straddles, strips, straps, and strangles.
<!-- page 290 -->

# Straddle

One popular combination is a straddle, which involves buying a European call and put with the same strike price and expiration date. The profit pattern is shown in Figure 12.10. The strike price is denoted by K. If the stock price is close to this strike price at expiration of the options, the straddle leads to a loss. However, if there is a sufficiently large move in either direction, a significant profit will result. The payoff from a straddle is calculated in Table 12.5.

A straddle is appropriate when an investor is expecting a large move in a stock price but does not know in which direction the move will be. Consider an investor who feels that the price of a certain stock, currently valued at $69 by the market, will move significantly in the next 3 months. The investor could create a straddle by buying both a put and a call with a strike price of $70 and an expiration date in 3 months. Suppose that the call costs $4 and the put costs $3. If the stock price stays at $69, it is easy to see that the strategy costs the investor $6. (An up-front investment of $7 is required, the call expires worthless, and the put expires worth $1.) If the stock price moves to $70, a loss of $7 is experienced. (This is the worst that can happen.) However, if the stock price jumps up to $90, a profit of $13 is made; if the stock moves down to $55, a profit of $8 is made; and so on. As discussed in Business Snapshot 12.2 an investor should carefully consider whether the jump that he or she anticipates is already reflected in option prices before putting on a straddle trade.

The straddle in Figure 12.10 is sometimes referred to as a bottom straddle or straddle purchase.A top straddle or straddle write is the reverse position. It is created by selling a call and a put with the same exercise price and expiration date. It is a highly risky strategy.

Figure 12.10 Profit from a straddle.

![](../images/1ee00cee6b17470d955f5c30168aa733b56eda855ea20e4c18ee029d0eaa07bc.png)

Table 12.5 Payoff from a straddle.

<table><tr><td>Range of stock price</td><td>$P a y o \mathcal { H }$ from call</td><td>$P a y o \mathcal { H }$ from put</td><td>$T o t a l$ $p a y o \mathcal { H }$</td></tr><tr><td>$S _ { T } \leqslant K$</td><td></td><td>$K - S _ { T }$</td><td>$K - S _ { T }$</td></tr><tr><td>$S _ { T } &gt; K$</td><td>$\stackrel { 0 } { S _ { T } - K }$</td><td>0</td><td>$S _ { T } - K$</td></tr></table>
<!-- page 291 -->

# Business Snapshot 12.2 How to Make Money from Trading Straddles

Suppose that a big move is expected in a company’s stock price because there is a takeover bid for the company or the outcome of a major lawsuit involving the company is about to be announced. Should you trade a straddle?

A straddle seems a natural trading strategy in this case. However, if your view of the company’s situation is much the same as that of other market participants, this view will be reflected in the prices of options. Options on the stock will be significantly more expensive than options on a similar stock for which no jump is expected. The V-shaped profit pattern from the straddle in Figure 12.10 will have moved downward, so that a bigger move in the stock price is necessary for you to make a profit.

For a straddle to be an effective strategy, you must believe that there are likely to be big movements in the stock price and these beliefs must be different from those of most other investors. Market prices incorporate the beliefs of market participants. To make money from any investment strategy, you must take a view that is different from most of the rest of the market—and you must be right!

If the stock price on the expiration date is close to the strike price, a profit results.  
However, the loss arising from a large move is unlimited.

# Strips and Straps

A strip consists of a long position in one European call and two European puts with the same strike price and expiration date. A strap consists of a long position in two European calls and one European put with the same strike price and expiration date. The profit patterns from strips and straps are shown in Figure 12.11. In a strip the investor is betting that there will be a big stock price move and considers a decrease in the stock price to be more likely than an increase. In a strap the investor is also betting that there will be a big stock price move. However, in this case, an increase in the stock price is considered to be more likely than a decrease.

Figure 12.11 Profit from a strip and a strap.

![](../images/8488e31a17a47e5688e88cf7054d2d27bebcb3098099cf8ed1e08e2b60aca289.png)

![](../images/7b2b7c4420e9c2094d8fea084fdf3956e8e7367ccfec7b6fd21b4a7c29aeed70.png)
<!-- page 292 -->

# Strangles

In a strangle, sometimes called a bottom vertical combination, an investor buys a European put and a European call with the same expiration date and different strike prices. The profit pattern is shown in Figure 12.12. The call strike price, $K _ { 2 } ,$ , is higher than the put strike price, $K _ { 1 } .$ . The payoff function for a strangle is calculated in Table 12.6.

A strangle is a similar strategy to a straddle. The investor is betting that there will be a large price move, but is uncertain whether it will be an increase or a decrease. Comparing Figures 12.12 and 12.10, we see that the stock price has to move farther in a strangle than in a straddle for the investor to make a profit. However, the downside risk if the stock price ends up at a central value is less with a strangle.

The profit pattern obtained with a strangle depends on how close together the strike prices are. The farther they are apart, the less the downside risk and the farther the stock price has to move for a profit to be realized.

The sale of a strangle is sometimes referred to as a top vertical combination. It can be appropriate for an investor who feels that large stock price moves are unlikely. However, as with sale of a straddle, it is a risky strategy involving unlimited potential loss to the investor.

# 12.5 OTHER PAYOFFS

This chapter has demonstrated just a few of the ways in which options can be used to produce an interesting relationship between profit and stock price. If European options

Figure 12.12 Profit from a strangle.

![](../images/716fc127e9fc3737bf98d584ee8a73ff4f3d6a64fc537a2e2db5f395fa6cedd3.png)

Table 12.6 Payoff from a strangle.

<table><tr><td>Range of stock price</td><td>$P a y o f ^ { \prime }$ from call</td><td>Payoff from put</td><td>$T o t a l$ $p a y o \mathcal { H }$</td></tr><tr><td>$S _ { T } \leqslant K _ { 1 }$</td><td>0</td><td>$K _ { 1 } - S _ { T }$</td><td>$K _ { 1 } - S _ { T }$</td></tr><tr><td>$K _ { 1 } &lt; S _ { T } &lt; K _ { 2 }$</td><td>0</td><td>0</td><td>0</td></tr><tr><td>$S _ { T } \geqslant K _ { 2 }$</td><td>$S _ { T } - K _ { 2 }$</td><td>0</td><td>$S _ { T } - K _ { 2 }$</td></tr></table>
<!-- page 293 -->

Figure 12.13 ‘‘Spike payoff’’ from a butterfly spread that can be used as a building block to create other payoffs.

![](../images/ac15dff76bd72d86b89e8db075e2bbd91c13a07b318924fd5c1e9c6d085ba9d9.png)

expiring at time T were available with every single possible strike price, any payoff function at time T could in theory be obtained. The easiest illustration of this involves butterfly spreads. Recall that a butterfly spread is created by buying options with strike prices $\dot { K } _ { 1 }$ and $K _ { 3 }$ and selling two options with strike price $\dot { K } _ { 2 } ,$ where $K _ { 1 } < K _ { 2 } < K _ { 3 }$ and $\begin{array} { r } { \widehat { K _ { 3 } - K _ { 2 } } = \widehat { K _ { 2 } - K _ { 1 } } } \end{array}$ . Figure 12.13 shows the payoff from a butterfly spread. The pattern could be described as a spike. As $K _ { 1 }$ and $K _ { 3 }$ move closer together, the spike becomes smaller. Through the judicious combination of a large number of very small spikes, any payoff function can be approximated as accurately as desired.

# SUMMARY

Principal-protected notes can be created from a zero-coupon bond and a European call option. They are attractive to some investors because the issuer of the product guarantees that the purchaser will receive his or her principal back regardless of the performance of the asset underlying the option.

A number of common trading strategies involve a single option and the underlying stock. For example, writing a covered call involves buying the stock and selling a call option on the stock; a protective put involves buying a put option and buying the stock. The former is similar to selling a put option; the latter is similar to buying a call option.

Spreads involve either taking a position in two or more calls or taking a position in two or more puts. A bull spread can be created by buying a call (put) with a low strike price and selling a call (put) with a high strike price. A bear spread can be created by buying a put (call) with a high strike price and selling a put (call) with a low strike price. A butterfly spread involves buying calls (puts) with a low and high strike price and selling two calls (puts) with some intermediate strike price. A calendar spread involves selling a call (put) with a short time to expiration and buying a call (put) with a longer time to expiration. A diagonal spread involves a long position in one option and a short position in another option such that both the strike price and the expiration date are different.

Combinations involve taking a position in both calls and puts on the same stock. A straddle combination involves taking a long position in a call and a long position in a put with the same strike price and expiration date. A strip consists of a long position in one call and two puts with the same strike price and expiration date. A strap consists of a long position in two calls and one put with the same strike price and expiration date. A strangle consists of a long position in a call and a put with different strike prices and the same expiration date. There are many other ways in which options can be used to
<!-- page 294 -->

produce interesting payoffs. It is not surprising that option trading has steadily increased in popularity and continues to fascinate investors.

# FURTHER READING

Bharadwaj, A. and J. B. Wiggins. ‘‘Box Spread and Put–Call Parity Tests for the S&P Index LEAPS Markets,’’ Journal of Derivatives, 8, 4 (Summer 2001): 62–71.

Chaput, J. S., and L. H. Ederington, ‘‘Option Spread and Combination Trading,’’ Journal of Derivatives, 10, 4 (Summer 2003): 70–88.

McMillan, L. G. Options as a Strategic Investment, 5th edn. Upper Saddle River, NJ: Prentice Hall, 2012.

Rendleman, R. J. ‘‘Covered Call Writing from an Expected Utility Perspective,’’ Journal of Derivatives, 8, 3 (Spring 2001): 63–75.

Ronn, A. G. and E. I. Ronn. ‘‘The Box–Spread Arbitrage Conditions,’’ Review of Financial Studies, 2, 1 (1989): 91–108.

# Practice Questions (Answers in Solutions Manual)

12.1. What is meant by a protective put? What position in call options is equivalent to a protective put?

12.2. Explain two ways in which a bear spread can be created.

12.3. When is it appropriate for an investor to purchase a butterfly spread?

12.4. Call options on a stock are available with strike prices of $15, $1712, and $20, and expiration dates in 3 months. Their prices are $4, $2, and $ 12, respectively. Explain how the options can be used to create a butterfly spread. Construct a table showing how profit varies with stock price for the butterfly spread.

12.5. What trading strategy creates a reverse calendar spread?

12.6. What is the difference between a strangle and a straddle?

12.7. A call option with a strike price of $50 costs $2. A put option with a strike price of $45 costs $3. Explain how a strangle can be created from these two options. What is the pattern of profits from the strangle?

12.8. Use put–call parity to relate the initial investment for a bull spread created using calls to the initial investment for a bull spread created using puts.

12.9. Explain how an aggressive bear spread can be created using put options.

12.10. Suppose that put options on a stock with strike prices $30 and $35 cost $4 and $7, respectively. How can the options be used to create (a) a bull spread and (b) a bear spread? Construct a table that shows the profit and payoff for both spreads.

12.11. Use put–call parity to show that the cost of a butterfly spread created from European puts is identical to the cost of a butterfly spread created from European calls.

12.12. A call with a strike price of $60 costs $6. A put with the same strike price and expiration date costs $4. Construct a table that shows the profit from a straddle. For what range of stock prices would the straddle lead to a loss?

12.13. Construct a table showing the payoff from a bull spread when puts with strike prices $K _ { 1 }$ and $K _ { 2 } ,$ with $K _ { 2 } > K _ { 1 } ,$ , are used.
<!-- page 295 -->

12.14. An investor believes that there will be a big jump in a stock price, but is uncertain as to the direction. Identify six different strategies the investor can follow and explain the differences among them.

12.15. How can a forward contract on a stock with a particular delivery price and delivery date be created from options?

12.16. ‘‘A box spread comprises four options. Two can be combined to create a long forward position and two can be combined to create a short forward position.’’ Explain this statement.

12.17. What is the result if the strike price of the put is higher than the strike price of the call in a strangle?

12.18. A foreign currency is currently worth $0.64. A 1-year butterfly spread is set up using European call options with strike prices of $0.60, $0.65, and $0.70. The risk-free interest rates in the United States and the foreign country are 5% and 4% respectively, and the volatility of the exchange rate is 15%. Use the DerivaGem software to calculate the cost of setting up the butterfly spread position. Show that the cost is the same if European put options are used instead of European call options.

12.19. An index provides a dividend yield of 1% and has a volatility of 20%. The risk-free interest rate is 4%. How long does a principal-protected note, created as in Example 12.1, have to last for it to be profitable for the bank issuing it? Use DerivaGem.

# Further Questions

12.20. A trader creates a bear spread by selling a 6-month put option with a $25 strike price for $2.15 and buying a 6-month put option with a $29 strike price for $4.75. What is the initial investment? What is the total payoff (excluding the initial investment) when the stock price in 6 months is (a) $23, (b) $28, and (c) $33.

12.21. A trader sells a strangle by selling a 6-month European call option with a strike price of $50 for $3 and selling a 6-month European put option with a strike price of $40 for $4. For what range of prices of the underlying asset in 6 months does the trader make a profit?

12.22. Three put options on a stock have the same expiration date and strike prices of $55, $60, and $65. The market prices are $3, $5, and $8, respectively. Explain how a butterfly spread can be created. Construct a table showing the profit from the strategy. For what range of stock prices would the butterfly spread lead to a loss?

12.23. A diagonal spread is created by buying a call with strike price $K _ { 2 }$ and exercise date $T _ { 2 }$ and selling a call with strike price $K _ { 1 }$ and exercise date $T _ { 1 } ,$ , where $T _ { 2 } > T _ { 1 }$ . Draw a diagram showing the profit at time $T _ { 1 }$ when (a) $K _ { 2 } > K _ { 1 }$ and (b) $K _ { 2 } < K _ { 1 }$ .

12.24. Draw a diagram showing the variation of an investor’s profit and loss with the terminal stock price for a portfolio consisting of :

(a) One share and a short position in one call option

(b) Two shares and a short position in one call option

(c) One share and a short position in two call options

(d) One share and a short position in four call options.

In each case, assume that the call option has an exercise price equal to the current stock price.
<!-- page 296 -->

12.25. Suppose that the price of a non-dividend-paying stock is $32, its volatility is 30%, and the risk-free rate for all maturities is 5% per annum. Use DerivaGem to calculate the cost of setting up the following positions:

(a) A bull spread using European call options with strike prices of $25 and $30 and a maturity of 6 months

(b) A bear spread using European put options with strike prices of $25 and $30 and a maturity of 6 months

(c) A butterfly spread using European call options with strike prices of $25, $30, and $35 and a maturity of 1 year

(d) A butterfly spread using European put options with strike prices of $25, $30, and $35 and a maturity of 1 year

(e) A straddle using options with a strike price of $30 and a 6-month maturity

(f ) A strangle using options with strike prices of $25 and $35 and a 6-month maturity.  
In each case provide a table showing the relationship between profit and final stock price.  
Ignore the impact of discounting.

12.26. What trading position is created from a long strangle and a short straddle when both have the same time to maturity? Assume that the strike price in the straddle is halfway between the two strike prices of the strangle.

12.27. Describe the trading position created in which a call option is bought with strike price $K _ { 2 }$ and a put option is sold with strike price $K _ { 1 }$ when both have the same time to maturity and $K _ { 2 } > K _ { 1 }$ . What does the position become when $K _ { 1 } = K _ { 2 } ?$

12.28. A bank decides to create a five-year principal-protected note on a non-dividend-paying stock by offering investors a zero-coupon bond plus a bull spread created from calls. The risk-free rate is 4% and the stock price volatility is 25%. The low-strike-price option in the bull spread is at the money. What is the maximum ratio of the high strike price to the low strike price in the bull spread. Use DerivaGem.
