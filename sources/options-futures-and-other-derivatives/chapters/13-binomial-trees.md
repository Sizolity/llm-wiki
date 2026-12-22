<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 297-324 | Chapter 13. Binomial trees -->

<!-- page 297 -->

# Binomial Trees

A useful and very popular technique for pricing an option involves constructing a binomial tree. This is a diagram representing different possible paths that might be followed by the stock price over the life of an option. The underlying assumption is that the stock price follows a random walk. In each time step, it has a certain probability of moving up by a certain percentage amount and a certain probability of moving down by a certain percentage amount. In the limit, as the time step becomes smaller, this model is the same as the Black–Scholes–Merton model we will be discussing in Chapter 15. Indeed, in the appendix to this chapter, we show that the European option price given by the binomial tree converges to the Black–Scholes–Merton price as the time step becomes smaller.

The material in this chapter is important for a number of reasons. First, it explains the nature of the no-arbitrage arguments that are used for valuing options. Second, it explains the binomial tree numerical procedure that is widely used for valuing American options and other derivatives. Third, it introduces a very important principle known as risk-neutral valuation.

The general approach to constructing trees in this chapter is the one used in an important paper published by Cox, Ross, and Rubinstein in 1979. More details on numerical procedures using binomial trees are given in Chapter 21.

# 13.1 A ONE-STEP BINOMIAL MODEL AND A NO-ARBITRAGE ARGUMENT

We start by considering a very simple situation. A stock price is currently $20, and it is known that at the end of 3 months it will be either $22 or $18. We are interested in valuing a European call option to buy the stock for $21 in 3 months. This option will have one of two values at the end of the 3 months. If the stock price turns out to be $22, the value of the option will be $1; if the stock price turns out to be $18, the value of the option will be zero. The situation is illustrated in Figure 13.1.

It turns out that a relatively simple argument can be used to price the option in this example. The only assumption needed is that arbitrage opportunities do not exist. We set up a portfolio of the stock and the option in such a way that there is no uncertainty
<!-- page 298 -->

Figure 13.1 Stock price movements for numerical example in Section 13.1.

![](../images/1a872d98786d8ec8825b75797740e0c416a1253c4efdf028e6667d7eaeb0620e.png)

about the value of the portfolio at the end of the 3 months. We then argue that, because the portfolio has no risk, the return it earns must equal the risk-free interest rate. This enables us to work out the cost of setting up the portfolio and therefore the option’s price. Because there are two securities (the stock and the stock option) and only two possible outcomes, it is always possible to set up the riskless portfolio.

Consider a portfolio consisting of a long position in  shares of the stock and a short position in one call option (∆ is the Greek capital letter ‘‘delta’’ ). We calculate the value of  that makes the portfolio riskless. If the stock price moves up from $20 to $22, the value of the shares is 22∆ and the value of the option is 1, so that the total value of the portfolio is 22∆ 一 1. If the stock price moves down from $20 to $18, the value of the shares is 18∆ and the value of the option is zero, so that the total value of the portfolio is 18∆. The portfolio is riskless if the value of  is chosen so that the final value of the portfolio is the same for both alternatives. This means that

$$
2 2 \Delta - 1 = 1 8 \Delta
$$

or

$$
\Delta = 0 . 2 5
$$

A riskless portfolio is therefore

Long: 0.25 shares

Short: 1 option.

If the stock price moves up to $22, the value of the portfolio is

$$
22 \times 0.25 - 1 = 4.5
$$

If the stock price moves down to $18, the value of the portfolio is

$$
1 8 \times 0 . 2 5 = 4 . 5
$$

Regardless of whether the stock price moves up or down, the value of the portfolio is always 4.5 at the end of the life of the option.

Riskless portfolios must, in the absence of arbitrage opportunities, earn the risk-free rate of interest. Suppose that, in this case, the risk-free rate is 12% per annum. It follows that the value of the portfolio today must be the present value of 4.5, or

$$
4.5e^{-0.12 \times 3/12} = 4.367
$$
<!-- page 299 -->

The value of the stock price today is known to be $20. Suppose the option price is denoted by $f .$ The value of the portfolio today is

$$
20 \times 0.25 - f = 5 - f
$$

It follows that

$$
5 - f = 4.367
$$

or

$$
f = 0 . 6 3 3
$$

This shows that, in the absence of arbitrage opportunities, the current value of the option must be 0.633. If the value of the option were more than 0.633, the portfolio would cost less than 4.367 to set up and would earn more than the risk-free rate. If the value of the option were less than 0.633, shorting the portfolio would provide a way of borrowing money at less than the risk-free rate.

Trading 0.25 shares is, of course, not possible. However, the argument is the same if we imagine selling 400 options and buying 100 shares. In general, it is necessary to buy $\Delta$ shares for each option sold to form a riskless portfolio. The parameter $\Delta \dot { ( \mathrm { d e l t a } ) }$ is important in the hedging of options. It is discussed further later in this chapter and in Chapter 19.

# A Generalization

We can generalize the no-arbitrage argument just presented by considering a stock whose price is $S _ { 0 }$ and an option on the stock (or any derivative dependent on the stock) whose current price is $f .$ We suppose that the option lasts for time $T$ and that during the life of the option the stock price can either move up from $S _ { 0 }$ to a new level, $S _ { 0 } u ,$ where $u > 1$ , or down from $S _ { 0 }$ to a new level, $S _ { 0 } d ,$ where $d < 1$ . The percentage increase in the stock price when there is an up movement is $u - 1;$ the percentage decrease when there is a down movement is $1 - d .$ If the stock price moves up to $S _ { 0 } u ,$ , we suppose that the payoff from the option is $f _ { u } ;$ if the stock price moves down to $S _ { 0 } d ,$ we suppose the payoff from the option is $f _ { d } .$ The situation is illustrated in Figure 13.2.

As before, we imagine a portfolio consisting of a long position in $\Delta$ shares and a short position in one option. We calculate the value of $\Delta$ that makes the portfolio riskless. If there is an up movement in the stock price, the value of the portfolio at the end of the life of the option is

$$
S _ { 0 } u \Delta - f _ { u }
$$

Figure 13.2 Stock and option prices in a general one-step tree.

![](../images/23f927c296a4a1762fd67fe69c813b6ed0aace4facff9d204416b34ddfa0e022.png)
<!-- page 300 -->

If there is a down movement in the stock price, the value becomes

$$
S _ { 0 } d \Delta - f _ { d }
$$

The two are equal when

or

$$
\begin{aligned} &S_{0}u\Delta - f_{u} = S_{0}d\Delta - f_{d}\\ &\\ &\quad \Delta = \frac{f_{u} - f_{d}}{S_{0}u - S_{0}d}\\ \end{aligned}\tag{13.1}
$$

In this case, the portfolio is riskless and, for there to be no arbitrage opportunities, it must earn the risk-free interest rate. Equation (13.1) shows that $\Delta$ is the ratio of the change in the option price to the change in the stock price as we move between the nodes at time $T .$

If we denote the risk-free interest rate by $r _ { z }$ the present value of the portfolio is

$$
( S _ { 0 } u   \Delta - f _ { u } ) e ^ { - r T }
$$

The cost of setting up the portfolio is

$$
S _ { 0 } \Delta - f
$$

It follows that

$$
S _ { 0 } \Delta - f = ( S _ { 0 } u \Delta - f _ { u } ) e ^ { - r T }
$$

or

$$
f = S _ { 0 } \Delta ( 1 - u e ^ { - r T } ) + f _ { u } e ^ { - r T }
$$

Substituting from equation (13.1) for ∆, we obtain

$$
f = S _ { 0 } \bigg ( \frac { f _ { u } - f _ { d } } { S _ { 0 } u - S _ { 0 } d } \bigg ) ( 1 - u e ^ { - r T } ) + f _ { u } e ^ { - r T }
$$

or

$$
f = \frac{f_{u}(1 - de^{- rT}) + f_{d}(ue^{- rT} - 1)}{u - d}
$$

or

$$
f = e ^ { - r T } [ p f _ { u } + ( 1 - p ) f _ { d } ]\tag{13.2}
$$

where

$$
p = \frac { e ^ { r T } - d } { u - d }\tag{13.3}
$$

Equations (13.2) and (13.3) enable an option to be priced when stock price movements are given by a one-step binomial tree. The only assumption needed for the equation is that there are no arbitrage opportunities in the market.

In the numerical example considered previously (see Figure 13.1), $u = 1 . 1 ,   d = 0 . 9$ $r = 0 . 1 2 , \: T = 0 . 2 5 , \: f _ { u } = \bar { 1 } ,$ , and $f _ { d } = 0$ . From equation (13.3), we have

$$
p = \frac{e^{0.12 \times 3/12} - 0.9}{1.1 - 0.9} = 0.6523
$$

and, from equation (13.2), we have

$$
f = e^{-0.12 \times 0.25}(0.6523 \times 1 + 0.3477 \times 0) = 0.633
$$

The result agrees with the answer obtained earlier in this section.
<!-- page 301 -->

# Irrelevance of the Stock’s Expected Return

The option pricing formula in equation (13.2) does not involve the probabilities of the stock price moving up or down. For example, we get the same option price when the probability of an upward movement is 0.5 as we do when it is 0.9. This is surprising and seems counterintuitive. It is natural to assume that, as the probability of an upward movement in the stock price increases, the value of a call option on the stock increases and the value of a put option on the stock decreases. This is not the case.

The key reason is that we are not valuing the option in absolute terms. We are calculating its value in terms of the price of the underlying stock. The probabilities of future up or down movements are already incorporated into the stock price: we do not need to take them into account again when valuing the option in terms of the stock price.

# 13.2 RISK-NEUTRAL VALUATION

We are now in a position to introduce a very important principle in the pricing of derivatives known as risk-neutral valuation. This states that, when valuing a derivative, we can make the assumption that investors are risk-neutral. This assumption means investors do not increase the expected return they require from an investment to compensate for increased risk. A world where investors are risk-neutral is referred to as a risk-neutral world. The world we live in is, of course, not a risk-neutral world. The higher the risks investors take, the higher the expected returns they require. However, it turns out that assuming a risk-neutral world gives us the right option price for the world we live in, as well as for a risk-neutral world. Almost miraculously, it finesses the problem that we know hardly anything about the risk aversion of the buyers and sellers of options.

Risk-neutral valuation seems a surprising result when it is first encountered. Options are risky investments. Should not a person’s risk preferences affect how they are priced? The answer is that, when we are pricing an option in terms of the price of the underlying stock, risk preferences are unimportant. As investors become more riskaverse, stock prices decline, but the formulas relating option prices to stock prices remain the same.

A risk-neutral world has two features that simplify the pricing of derivatives:

1. The expected return on a stock (or any other investment) is the risk-free rate.

2. The discount rate used for the expected payoff on an option (or any other instrument) is the risk-free rate.

Returning to equation (13.2), the parameter p should be interpreted as the probability of an up movement in a risk-neutral world, so that $1 - p$ is the probability of a down movement in this world. We assume $u > e ^ { \overset { \overset { \cdot } { r } T } { } }$ , so that $0 < p < 1$ . The expression

$$
p f _ { u } + ( 1 - p ) f _ { d }
$$

is the expected future payoff from the option in a risk-neutral world and equation (13.2) states that the value of the option today is its expected future payoff in a risk-neutral world discounted at the risk-free rate. This is an application of risk-neutral valuation.
<!-- page 302 -->

To prove the validity of our interpretation of $p ,$ we note that, when $p$ is the probability of an up movement, the expected stock price $E ( S _ { T } )$ at time $T$ is given by

$$
E ( S _ { T } ) = p S _ { 0 } u + ( 1 - p ) S _ { 0 } d
$$

or

$$
E ( S _ { T } ) = p S _ { 0 } ( u - d ) + S _ { 0 } d
$$

Substituting from equation (13.3) for $p$ gives

$$
E ( S _ { T } ) = S _ { 0 } e ^ { r T }\tag{ð13:4Þ}
$$

This shows that the stock price grows, on average, at the risk-free rate when $p$ is the probability of an up movement. In other words, the stock price behaves exactly as we would expect it to behave in a risk-neutral world when $p$ is the probability of an up movement.

Risk-neutral valuation is a very important general result in the pricing of derivatives. It states that, when we assume the world is risk-neutral, we get the right price for a derivative in all worlds, not just in a risk-neutral one. We have shown that risk-neutral valuation is correct when a simple binomial model is assumed for how the price of the the stock evolves. It can be shown that the result is true regardless of the assumptions we make about the evolution of the stock price.

To apply risk-neutral valuation to the pricing of a derivative, we first calculate what the probabilities of different outcomes would be if the world were risk-neutral. We then calculate the expected payoff from the derivative and discount that expected payoff at the risk-free rate of interest.

# The One-Step Binomial Example Revisited

We now return to the example in Figure 13.1 and illustrate that risk-neutral valuation gives the same answer as no-arbitrage arguments. In Figure 13.1, the stock price is currently $20 and will move either up to $22 or down to $18 at the end of 3 months. The option considered is a European call option with a strike price of $21 and an expiration date in 3 months. The risk-free interest rate is 12% per annum.

We define $p$ as the probability of an upward movement in the stock price in a riskneutral world. We can calculate $p$ from equation (13.3). Alternatively, we can argue that the expected return on the stock in a risk-neutral world must be the risk-free rate of 12%. This means that $p$ must satisfy

$$
2 2 p + 1 8 ( 1 - p ) = 2 0 e ^ { 0 . 1 2 \times 3 / 1 2 }
$$

or

$$
4p = 20e^{0.12 \times 3/12} - 18
$$

That is, $p$ must be 0.6523.

At the end of the 3 months, the call option has a 0.6523 probability of being worth 1 and a 0.3477 probability of being worth zero. Its expected value is therefore

$$
0.6523 \times 1 + 0.3477 \times 0 = 0.6523
$$

In a risk-neutral world this should be discounted at the risk-free rate. The value of the option today is therefore

$$
0 . 6 5 2 3 e ^ { - 0 . 1 2 \times 3 / 1 2 }
$$
<!-- page 303 -->

or $0.633. This is the same as the value obtained earlier, demonstrating that noarbitrage arguments and risk-neutral valuation give the same answer.

# Real World vs. Risk-Neutral World

It should be emphasized that p is the probability of an up movement in a risk-neutral world. In general, this is not the same as the probability of an up movement in the real world. In our example $p = 0 . 6 5 2 3$ . When the probability of an up movement is 0.6523, the expected return on both the stock and the option is the risk-free rate of $1 2 \%$ . Suppose that, in the real world, the expected return on the stock is $1 6 \%$ and $p ^ { * }$ is the probability of an up movement in this world. It follows that

$$
2 2 p ^ { * } + 1 8 ( 1 - p ^ { * } ) = 2 0 e ^ { 0 . 1 6 \times 3 / 1 2 }
$$

so that $p ^ { * } = 0 . 7 0 4 1$ .

The expected payoff from the option in the real world is then given by

$$
p ^ { * } \times 1 + ( 1 - p ^ { * } ) \times 0
$$

or 0.7041. Unfortunately, it is not easy to know the correct discount rate to apply to the expected payoff in the real world. The return the market requires on the stock is 16% and this is the discount rate that would be used for the expected cash flows from an investment in the stock. A position in a call option is riskier than a position in the stock. As a result the discount rate to be applied to the payoff from a call option is greater than 16%, but we do not know how much greater than 16% it should be.1 Using risk-neutral valuation solves this problem because we know that in a risk-neutral world the expected return on all assets (and therefore the discount rate to use for all expected payoffs) is the risk-free rate.

# 13.3 TWO-STEP BINOMIAL TREES

We can extend the analysis to a two-step binomial tree such as that shown in Figure 13.3. Here the stock price starts at $20 and in each of two time steps may go up by 10% or down by 10%. Each time step is 3 months long and the risk-free interest rate is 12% per annum. We consider a 6-month option with a strike price of $21.

The objective of the analysis is to calculate the option price at the initial node of the tree. This can be done by repeatedly applying the principles established earlier in the chapter. Figure 13.4 shows the same tree as Figure 13.3, but with both the stock price and the option price at each node. (The stock price is the upper number and the option price is the lower number.) The option prices at the final nodes of the tree are easily calculated. They are the payoffs from the option. At node D the stock price is 24.2 and the option price is $24.2 - 21 = 3.2;$ ; at nodes E and F the option is out of the money and its value is zero.

At node C the option price is zero, because node C leads to either node E or node F and at both of those nodes the option price is zero. We calculate the option price at node B by focusing our attention on the part of the tree shown in Figure 13.5. Using the
<!-- page 304 -->

Figure 13.3 Stock prices in a two-step tree.

![](../images/17aeb082680065e80d681fc75b49142e8d3ed9b846cae5b1790eb13dd214bbf0.png)

notation introduced earlier in the chapter, $u = 1 . 1 ,   d = 0 . 9 ,   r = 0 . 1 2 ,   \mathrm { a n d }   T = 0 . 2 5 ,   \mathrm { s }$ o that $p = 0 . 6 5 2 3$ , and equation (13.2) gives the value of the option at node B as

$$
e^{-0.12 \times 3 / 12}(0.6523 \times 3.2 + 0.3477 \times 0) = 2.0257
$$

It remains for us to calculate the option price at the initial node A. We do so by focusing on the first step of the tree. We know that the value of the option at node B is 2.0257 and

Figure 13.4 Stock and option prices in a two-step tree. The upper number at each node is the stock price and the lower number is the option price.

![](../images/3db95f0e67be33d8791359975f27a73326bf6e537b1ce9d9d34c3431d831649d.png)
<!-- page 305 -->

Figure 13.5 Evaluation of option price at node B of Figure 13.4.

![](../images/a3694ada08c3607f2dd5da935f12c98d6b1ac47bebc0f3715625712b58843478.png)

that at node C it is zero. Equation (13.2) therefore gives the value at node A as

$$
e^{-0.12 \times 3 / 12}(0.6523 \times 2.0257 + 0.3477 \times 0) = 1.2823
$$

The value of the option is $1.2823.

Note that this example was constructed so that u and d (the proportional up and down movements) were the same at each node of the tree and so that the time steps were of the same length. As a result, the risk-neutral probability, $p ,$ as calculated by equation (13.3) is the same at each node.

# A Generalization

We can generalize the case of two time steps by considering the situation in Figure 13.6. The stock price is initially $S _ { 0 } .$ . During each time step, it either moves up to u times its initial value or moves down to $d$ times its initial value. The notation for the value of the option is shown on the tree. (For example, after two up movements the value of the option is $f _ { u u } . )$ We suppose that the risk-free interest rate is $r$ and the length of the time step is $\Delta t$ years.

Because the length of a time step is now ∆t rather than T, equations (13.2) and (13.3) become

½pfu þð1  pÞfdð13:5Þ u  d ð13:6Þ

$$
f = e ^ { - r \Delta t } [ p f _ { u } + ( 1 - p ) f _ { d } ]
$$

$$
p = \frac { e ^ { r \Delta t } - d } { u - d }
$$

Repeated application of equation (13.5) gives

$$
f _ { u } = e ^ { - r \Delta t } [ p f _ { u u } + ( 1 - p ) f _ { u d } ]
$$

$$
f _ { d } = e ^ { - r \Delta t } [ p f _ { u d } + ( 1 - p ) f _ { d d } ]
$$

$$
f = e ^ { - r \Delta t } [ p f _ { u } + ( 1 - p ) f _ { d } ]
$$

½pfuu þð1  pÞfudð13:7Þ ½pfud þð1  pÞfddð13:8Þ ½pfu þð1  pÞfdð13:9Þ

Substituting from equations (13.7) and (13.8) into (13.9), we get

$$
f = e ^ { - 2 r \Delta t } [ p ^ { 2 } f _ { u u } + 2 p ( 1 - p ) f _ { u d } + ( 1 - p ) ^ { 2 } f _ { d d } ]\tag{13:10Þ}
$$

This is consistent with the principle of risk-neutral valuation mentioned earlier. The
<!-- page 306 -->

Figure 13.6 Stock and option prices in general two-step tree.

![](../images/ff292d6a59742e7aad0aaf3f8700fc71ad2153c53c78a4c5a37a02f41afee704.png)

variables $p ^ { 2 } ,   2 p ( 1 - p ) ,$ , and $( 1 - p ) ^ { 2 }$ are the probabilities that the upper, middle, and lower final nodes will be reached. The option price is equal to its expected payoff in a risk-neutral world discounted at the risk-free interest rate.

As we add more steps to the binomial tree, the risk-neutral valuation principle continues to hold. The option price is always equal to its expected payoff in a riskneutral world discounted at the risk-free interest rate.

# 13.4 A PUT EXAMPLE

The procedures described in this chapter can be used to price puts as well as calls. Consider a 2-year European put with a strike price of $52 on a stock whose current price is $50. We suppose that there are two time steps of 1 year, and in each time step the stock price either moves up by 20% or moves down by 20%. We also suppose that the risk-free interest rate is $5 \% .$ .

The tree is shown in Figure 13.7. In this case $u = 1 . 2 ,   d = 0 . 8   ,   \Delta t = 1 ,   \mathrm { a n d }   r = 0 . 0 5 .$ . From equation (13.6) the value of the risk-neutral probability, p, is given by

$$
p = \frac{e^{0.05 \times 1} - 0.8}{1.2 - 0.8} = 0.6282
$$

The possible final stock prices are: $72, $48, and $32. In this case, $f _ { u u } = 0 , \; f _ { u d } = 4 ,$ , and $f _ { d d } = 2 0$ . From equation (13.10),

$$
f = e^{-2 \times 0.05 \times 1}(0.6282^2 \times 0 + 2 \times 0.6282 \times 0.3718 \times 4 + 0.3718^2 \times 20) = 4.1923
$$

The value of the put is $4.1923. This result can also be obtained using equation (13.5)
<!-- page 307 -->

Figure 13.7 Using a two-step tree to value a European put option. At each node, the upper number is the stock price and the lower number is the option price.

![](../images/937398c9e8f1dec2ad144d3e9a2a7db14fcd5cc1123008d247bf8bbaa31a1188.png)

and working back through the tree one step at a time. Figure 13.7 shows the intermediate option prices that are calculated.

# 13.5 AMERICAN OPTIONS

Up to now all the options we have considered have been European. We now move on to consider how American options can be valued using a binomial tree such as that in Figure 13.4 or 13.7. The procedure is to work back through the tree from the end to the beginning, testing at each node to see whether early exercise is optimal. The value of the option at the final nodes is the same as for the European option. At earlier nodes the value of the option is the greater of

1. The value given by equation (13.5)

2. The payoff from early exercise.

Figure 13.8 shows how Figure 13.7 is affected if the option under consideration is American rather than European. The stock prices and their probabilities are unchanged. The values for the option at the final nodes are also unchanged. At node B, equation (13.5) gives the value of the option as 1.4147, whereas the payoff from early exercise is negative (= —8). Clearly early exercise is not optimal at node B, and the value of the option at this node is 1.4147. At node C, equation (13.5) gives the value of the option as 9.4636, whereas the payoff from early exercise is 12. In this case, early exercise is optimal and the value of the option at the node is 12. At the initial node A, the value given by equation (13.5) is

$$
e^{-0.05 \times 1}(0.6282 \times 1.4147 + 0.3718 \times 12.0) = 5.0894
$$
<!-- page 308 -->

Figure 13.8 Using a two-step tree to value an American put option. At each node, the upper number is the stock price and the lower number is the option price.

![](../images/f61668fde897e0b012908d8852c8a587682d70a918f6c84205e5009d26fd948f.png)

and the payoff from early exercise is 2. In this case early exercise is not optimal. The value of the option is therefore $5.0894.

# 13.6 DELTA

At this stage, it is appropriate to introduce delta, an important parameter (sometimes referred to as $\mathbf { a }$ ‘‘Greek letter’’ or simply a ‘‘Greek’’) in the pricing and hedging of options.

The delta (∆) of a stock option is the ratio of the change in the price of the stock option to the change in the price of the underlying stock. It is the number of units of the stock we should hold for each option shorted in order to create a riskless portfolio. It is the same as the $\Delta$ introduced earlier in this chapter. The construction of a riskless portfolio is sometimes referred to as delta hedging. The delta of a call option is positive, whereas the delta of a put option is negative.

From Figure 13.1, we can calculate the value of the delta of the call option being considered as

$$
\frac { 1 - 0 } { 2 2 - 1 8 }   = 0 . 2 5
$$

This is because when the stock price changes from $18 to $22, the option price changes from $0 to $1. (This is also the value of $\Delta$ calculated in Section 13.1.)

In Figure 13.4 the delta corresponding to stock price movements over the first time step is

$$
\frac{2.0257 - 0}{22 - 18} = 0.5064
$$
<!-- page 309 -->

The delta for stock price movements over the second time step is

$$
\cfrac { 3 . 2 - 0 } { 2 4 . 2 - 1 9 . 8 } = 0 . 7 2 7 3
$$

if there is an upward movement over the first time step, and

$$
\frac { 0 - 0 } { 1 9 . 8 - 1 6 . 2 }   = 0
$$

if there is a downward movement over the first time step.

From Figure 13.7, delta is

$$
\frac{1.4147 - 9.4636}{60 - 40} = - 0.4024
$$

at the end of the first time step, and either

$$
\frac{0 - 4}{72 - 48} = - 0.1667 \quad  or  \quad \frac{4 - 20}{48 - 32} = - 1.0000
$$

at the end of the second time step.

The two-step examples show that delta changes over time. (In Figure 13.4, delta changes from 0.5064 to either 0.7273 or 0; and, in Figure 13.7, it changes from -0.4024 to either -0.1667 or —1.0000.) Thus, in order to maintain a riskless hedge using an option and the underlying stock, we need to adjust our holdings in the stock periodically. We will return to this feature of options in Chapter 19.

# 13.7 MATCHING VOLATILITY WITH u AND d

The three parameters necessary to construct a binomial tree with time step $\Delta t$ are $u , d ,$ and $p .$ Once u and d have been specified, $p$ must be chosen so that the expected return is the risk-free rate $r .$ We have already shown that

$$
p = \frac { e ^ { r \Delta t } - d } { u - d }\tag{ð13:11Þ}
$$

The parameters u and $d$ should be chosen to match volatility. The volatility of stock (or any other asset), $\sigma ,$ fined so that the standard deviation of its return in a short(seeChapter15forafurtherdiscussionofthis).Equivalently period of time $\Delta t$ is $\sigma \sqrt { \Delta t }$ the variance of the return in time $\Delta t$ is $\sigma ^ { 2 } \Delta t$ . The variance of a variable X is defined as $E ( \boldsymbol { X } ^ { 2 } ) - \left[ E ( \boldsymbol { X } ) \right] ^ { 2 }$ , where $E$ denotes expected value. During a time step of length $\Delta t ,$ there is a probability $p$ that the stock will provide a return of $u - 1$ and a probability $1 - p$ that it will provide a return of $\left[ d - 1 \right.$ . It follows that volatility is matched if

$$
p ( u - 1 ) ^ { 2 } + ( 1 - p ) ( d - 1 ) ^ { 2 } - [ p ( u - 1 ) + ( 1 - p ) ( d - 1 ) ] ^ { 2 } = \sigma ^ { 2 } \Delta t\tag{ð13:12Þ}
$$

Substituting for $p$ from equation (13.11), this simplifies to

$$
e ^ { r \Delta t } ( u + d ) - u d - e ^ { 2 r \Delta t } = \sigma ^ { 2 } \Delta t\tag{ð13:13Þ}
$$
<!-- page 310 -->

Figure 13.9 Change in stock price in time $\Delta t$ in (a) the real world and (b) the riskneutral world.

![](../images/9bfc902a0a07b386886104aed0c8bad9c889383dd273881fab4362ac5227ffd0.png)

When terms in $\Delta t ^ { 2 }$ and higher powers of $\lfloor \Delta t \rfloor$ are ignored, a solution to equation $(13.13)    is ^2$

$$
u = e ^ { \sigma { \sqrt { \Delta t } } } \quad { \mathrm { a n d } } \quad d = e ^ { - \sigma { \sqrt { \Delta t } } }
$$

These are the values of $\Gamma _ { u }$ and $d$ used by Cox, Ross, and Rubinstein (1979).

In the analysis just given we chose $u$ and $d$ to match volatility in the risk-neutral world. What happens if instead we match volatility in the real world? As we will now show, the formulas for u and $d$ are the same.

Suppose that $p ^ { * }$ is the probability of an up-movement in the real world while $p$ is as before the probability of an up-movement in a risk-neutral world. This is illustrated in Figure 13.9. Define $\mu$ as the expected return in the real world. We must have

or

$$
\begin{aligned}p^{*}u + & (1 - p^{*})d = e^{\mu \Delta t} \\p^{*} = & \frac{e^{\mu \Delta t} - d}{u - d}\end{aligned}\tag{ð13:14Þ}
$$

Suppose that $\sigma$ is the volatility in the real world. The equation matching the variance is the same as equation (13.12) except that $p$ is replaced by $p ^ { * }$ . When this equation is combined with equation (13.14), we obtain

$$
e ^ { \mu \Delta t } ( u + d ) - u d - e ^ { 2 \mu \Delta t } = \sigma ^ { 2 } \Delta t
$$

This is the same as equation (13.13) except the $r$ is replaced by $\mu .$ When terms in $\Delta t ^ { 2 }$ and higher powers of ∆t are ignored, it has the same solution as equation (13.13):

$$
u = e ^ { \sigma { \sqrt { \Delta t } } } \quad { \mathrm { a n d } } \quad d = e ^ { - \sigma { \sqrt { \Delta t } } }
$$

# Girsanov’s Theorem

The results we have just produced are closely related to an important result known as Girsanov’s theorem. When we move from the risk-neutral world to the real world, the expected return from the stock price changes, but its volatility remains the same. More

$$
e^{x}=1+x+\frac{x^{2}}{2!}+\frac{x^{3}}{3!}+\cdots
$$
<!-- page 311 -->

generally, when we move from a world with one set of risk preferences to a world with another set of risk preferences, the expected growth rates in variables change, but their volatilities remain the same. We will examine the impact of risk preferences on the behavior of market variables in more detail in Chapter 28. Moving from one set of risk preferences to another is sometimes referred to as changing the measure. The real-world measure is sometimes referred to as the P-measure, while the risk-neutral world measure is referred to as the Q-measure.3

# 13.8 THE BINOMIAL TREE FORMULAS

The analysis in the previous section shows that, when the length of the time step on a binomial tree is $\Delta t ,$ we should match volatility by setting

$$
u = e ^ { \sigma { \sqrt { \Delta t } } }\tag{ð13:15Þ}
$$

and

$$
d = e ^ { - \sigma { \sqrt { \Delta t } } }\tag{ð13:16Þ}
$$

Also, from equation (13.6),

$$
p   =   \frac { a - d } { u - d }
$$

where

u  d ð13:17Þ $a = e ^ { r \Delta t }$ rt ð13:18Þ

Equations (13.15) to (13.18) define the tree.

Consider again the American put option in Figure 13.8, where the stock price is $50, the strike price is $52, the risk-free rate is 5%, the life of the option is 2 years, and there are two time steps. In this case, $\Delta t = 1$ . Suppose that the volatility $\sigma$ is 30%. Then, from equations (13.15) to (13.18), we have

$$
u = e^{0.3 \times 1} = 1.3499, \quad d = \frac{1}{1.3499} = 0.7408, \quad a = e^{0.05 \times 1} = 1.0513
$$

and

$$
p = \frac{1.053 - 0.7408}{1.3499 - 0.7408} = 0.5097
$$

The tree is shown in Figure 13.10. The value of the put option is 7.43. (This is different from the value obtained in Figure 13.8 by assuming $u = 1 . 2$ and $d = 0 . 8 . )$ Note that the option is exercised at the end of the first time step if the lower node is reached.

# 13.9 INCREASING THE NUMBER OF STEPS

The binomial model presented above is unrealistically simple. Clearly, an analyst can expect to obtain only a very rough approximation to an option price by assuming that
<!-- page 312 -->

Figure 13.10 Two-step tree to value a $2 - y$ ear American put option when the stock price is 50, strike price is $5 2 ,$ , risk-free rate is $5 \% ,$ , and volatility is $3 0 \%$ .

![](../images/8b9d0a4caa873af088b6d0cbf098a0c4cf9bd87b78be158fddf3c6eef7ba9ef5.png)

stock price movements during the life of the option consist of one or two binomial steps.

When binomial trees are used in practice, the life of the option is typically divided into 30 or more time steps. In each time step there is a binomial stock price movement. With 30 time steps there are 31 terminal stock prices and $2 ^ { 3 0 }$ , or about 1 billion, possible stock price paths are implicitly considered.

The equations defining the tree are equations (13.15) to (13.18), regardless of the number of time steps. Suppose, for example, that there are five steps instead of two in $r = 0 . 0 5 ,   \mathrm { a n d }   \sigma = 0 . 3 .$ the example we considered in Figure 13.10. The parameters would be pThese values give $u = e^{0.3 \times \sqrt[3]{0.4}} = 1.2089,   d = 1/1.2089 \stackrel{\cdot}{=} 0.8272,$ $\Delta t = 2 / 5 = 0 . 4 ,$ , $a = e ^ { 0 . 0 5 \times 0 . 4 } = 1 . 0 2 0 2 ,$ , and $p = ( 1 . 0 2 0 2 - 0 . 8 2 7 2 ) / ( 1 . 2 0 8 9 - 0 . 8 2 7 2 ) = 0 . 5 0 5 6 .$ .

As the number of time steps is increased (so that $\Delta t$ becomes smaller), the binomial tree model makes the same assumptions about stock price behavior as the Black– Scholes–Merton model, which will be presented in Chapter 15. When the binomial tree is used to price a European option, the price converges to the Black–Scholes–Merton price, as expected, as the number of time steps is increased. This is proved in the appendix to this chapter.

# 13.10 USING DerivaGem

The software accompanying this book, DerivaGem 3.00, is a useful tool for becoming comfortable with binomial trees. After loading the software in the way described at the end of this book, go to the Equity_FX_Indx_Fut_Opts_Calc worksheet. Choose Equity as the Underlying Type and select Binomial American as the Option Type.
<!-- page 313 -->

Enter the stock price, volatility, risk-free rate, time to expiration, exercise price, and tree steps, as 50, 30%, 5%, 2, 52, and 2, respectively. Click on the Put button and then on Calculate. The price of the option is shown as 7.428 in the box labeled Price. Now click on Display Tree and you will see the equivalent of Figure 13.10. (The red numbers in the software indicate the nodes where the option is exercised.)

Return to the Equity_FX_Indx_Fut_Opts_Calc worksheet and change the number of time steps to 5. Hit Enter and click on Calculate. You will find that the value of the option changes to 7.671. By clicking on Display Tree the five-step tree is displayed, together with the values of u, d, a, and p calculated above.

DerivaGem can display trees that have up to 10 steps, but the calculations can be done for up to 500 steps. In our example, 500 steps gives the option price (to two decimal places) as 7.47. This is an accurate answer. By changing the Option Type to Binomial European, we can use the tree to value a European option. Using 500 time steps, the value of a European option with the same parameters as the American option is 6.76. (By changing the Option Type to Black–Scholes European, we can display the value of the option using the Black–Scholes–Merton formula that will be presented in Chapter 15. This is also 6.76.)

By changing the Underlying Type, we can consider options on assets other than stocks. These will now be discussed.

# 13.11 OPTIONS ON OTHER ASSETS

We introduced options on indices, currencies, and futures contracts in Chapter 10 and will cover them in more detail in Chapters 17 and 18. It turns out that we can construct and use binomial trees for these options in exactly the same way as for options on stocks except that the equations for $p$ change. As in the case of options on stocks, equation (13.2) applies so that the value at a node (before the possibility of early exercise is considered) is $p$ times the value if there is an up movement plus $1 - p$ times the value if there is a down movement, discounted at the risk-free rate.

# Options on Stocks Paying a Continuous Dividend Yield

Consider a stock paying a known dividend yield at rate $q .$ The total return from dividends and capital gains in a risk-neutral world is $r .$ The dividends provide a return of $q .$ Capital gains must therefore provide a return of $r - q .$ If the stock starts at $S _ { 0 } ,$ its expected value after one time step of length $\Delta t$ must be $\bar { S } _ { 0 } e ^ { ( r - q ) \Delta t }$ . This means that

$$
p S _ { 0 } u + ( 1 - p ) S _ { 0 } d = S _ { 0 } e ^ { ( r - q ) \Delta t }
$$

so that

$$
p = \frac { e ^ { ( r - q ) \Delta t } - d } { u - d }
$$

As in the case of options on non-dividend-paying stocks, we match volatility by settingtp and . This means that we can use equations (13.15) to (13.18), except that we set $a = e ^ { ( r - q ) \Delta t }$ instead of $a = e ^ { r \Delta t }$ .
<!-- page 314 -->

# Options on Stock Indices

When calculating a futures price for a stock index in Chapter 5 we assumed that the stocks underlying the index provided a dividend yield at rate q. We make a similar assumption here. The valuation of an option on a stock index is therefore very similar to the valuation of an option on a stock paying a known dividend yield.

# Example 13.1

A stock index is currently 810 and has a volatility of $2 0 \%$ and a dividend yield of 2%. The risk-free rate is 5%. Figure 13.11 shows the output from DerivaGem for valuing a European 6-month call option with a strike price of 800 using a two-step tree. In this case,

$$
\Delta t = 0 . 2 5 , \qquad u = e ^ { 0 . 2 0 \times \sqrt { 0 . 2 5 } } = 1 . 1 0 5 2 ,
$$

$$
d = 1 / u = 0 . 9 0 4 8 , \qquad a = e ^ { ( 0 . 0 5 - 0 . 0 2 ) \times 0 . 2 5 } = 1 . 0 0 7 5
$$

$$
p = ( 1 . 0 0 7 5 - 0 . 9 0 4 8 ) / ( 1 . 1 0 5 2 - 0 . 9 0 4 8 ) = 0 . 5 1 2 6
$$

The value of the option is 53.39.

<table><tr><td rowspan="2">Figure 13.11 Two-step tree to value a European 6-month call option on an index when the index level is 810, strike price is 800, risk-free rate is 5%, volatility is 20%, and dividend yield is 2% (DerivaGem output).</td></tr><tr></tr><tr><td>At each node:</td></tr><tr><td>Upper value = Underlying Asset Price</td></tr><tr><td>Lower value = Option Price</td></tr><tr><td>Shading indicates where option is exercised</td></tr><tr><td>Strike price = 800</td></tr><tr><td>Discount factor per step = 0.9876</td></tr><tr><td>Time step, dt = 0.2500 years, 91.25 days</td></tr><tr><td>Growth factor per step, a = 1.0075</td></tr><tr><td>Probability of up move, p = 0.5126</td></tr><tr><td rowspan="2">Up step size, u = 1.1052 Down step size, d = 0.9048 <img src="options-futures-and-other-derivatives-images/2a77f37c002b0e27171597fcca16ed6d53ee843f5f316a58700257b0ba90e619.png" alt="Image" /></td></tr><tr></tr></table>
<!-- page 315 -->

# Options on Currencies

As pointed out in Section 5.10, a foreign currency can be regarded as an asset providing a yield at the foreign risk-free rate of interest, $r _ { f } .$ . By analogy with the stock index case we can construct a tree for options on a currency by using equations (13.15) to (13.18) and setting $a = e ^ { ( r - r _ { f } ) \Delta t }$ .

# Example 13.2

The Australian dollar is currently worth 0.6100 US dollars and this exchange rate has a volatility of 12%. The Australian risk-free rate is $7 \%$ and the US risk-free rate is 5%. Figure 13.12 shows the output from DerivaGem for valuing a 3-month American call option with a strike price of 0.6000 using a three-step tree. In this case,

$$
\Delta t = 0.08333, \quad u = e^{0.12 \times \sqrt{0.08333}} = 1.0352
$$

$$
d = 1 / u = 0.9660, \quad a = e^{(0.05 - 0.07) \times 0.08333} = 0.9983
$$

$$
p = ( 0 . 9 9 8 3 - 0 . 9 6 6 0 ) / ( 1 . 0 3 5 2 - 0 . 9 6 6 0 ) = 0 . 4 6 7 3
$$

The value of the option is 0.019.

Figure 13.12 Three-step tree to value an American 3-month call option on a currency when the value of the currency is 0.6100, strike price is 0.6000, risk-free rate is 5%, volatility is 12%, and foreign risk-free rate is $7 \%$ (DerivaGem output).

![](../images/bc6d9d2cbb1b20ebab5cbb762b5e5caa87d960a42a3a5a99078965990410aeb9.png)
<!-- page 316 -->

# Options on Futures

It costs nothing to take a long or a short position in a futures contract. It follows that in a risk-neutral world a futures price should have an expected growth rate of zero. (We discuss this point in more detail in Section 18.7.) As above, we define $p$ as the probability of an up movement in the futures price, u as the percentage up movement, and d as the percentage down movement. If $F _ { 0 }$ is the initial futures price, the expected futures price at the end of one time step of length ∆t should also be $F _ { 0 } .$ . This means that

$$
p F _ { 0 } u + ( 1 - p ) F _ { 0 } d = F _ { 0 }
$$

so that

$$
p   =   \frac { 1 - d } { u - d }
$$

and we can use equations (13.15) to (13.18) with $a = 1 .$ .

# Example 13.3

A futures price is currently 31 and has a volatility of 30%. The risk-free rate is 5%. Figure 13.13 shows the output from DerivaGem for valuing a 9-month American put option with a strike price of 30 using a three-step tree. In this case,

$$
\Delta t = 0.25, \quad u = e^{0.3\sqrt{0.25}} = 1.1618
$$

$$
d = 1 / u = 1 / 1 . 1 6 1 8 = 0 . 8 6 0 7 , \quad a = 1 ,
$$

$$
p = ( 1 - 0 . 8 6 0 7 ) / ( 1 . 1 6 1 8 - 0 . 8 6 0 7 ) = 0 . 4 6 2 6
$$

The value of the option is 2.84.

# SUMMARY

This chapter has provided a first look at the valuation of options on stocks and other assets using trees. In the simple situation where movements in the price of a stock during the life of an option are governed by a one-step binomial tree, it is possible to set up a riskless portfolio consisting of a position in the stock option and a position in the stock. In a world with no arbitrage opportunities, riskless portfolios must earn the riskfree interest. This enables the stock option to be priced in terms of the stock. It is interesting to note that no assumptions are required about the probabilities of up and down movements in the stock price at each node of the tree.

When stock price movements are governed by a multistep binomial tree, we can treat each binomial step separately and work back from the end of the life of the option to the beginning to obtain the current value of the option. Again only no-arbitrage arguments are used, and no assumptions are required about the probabilities of up and down movements in the stock price at each node.

A very important principle states that we can assume the world is risk-neutral when valuing an option. This chapter has shown, through both numerical examples and algebra, that no-arbitrage arguments and risk-neutral valuation are equivalent and lead to the same option prices.

The delta of a stock option, $\Delta ,$ , considers the effect of a small change in the underlying stock price on the change in the option price. It is the ratio of the change in the option
<!-- page 317 -->

Figure 13.13 Three-step tree to value an American 9-month put option on a futures contract when the futures price is 31, strike price is 30, risk-free rate is 5%, and volatility is 30% (DerivaGem output).

![](../images/8ab976ffe65964669e6b5a3e761216699ffa7f983ec59d72bec6b7ab29ccb234.png)

price to the change in the stock price. For a riskless position, an investor should buy  shares for each option sold. An inspection of a typical binomial tree shows that delta changes during the life of an option. This means that to hedge a particular option position, we must change our holding in the underlying stock periodically.

Constructing binomial trees for valuing options on stock indices, currencies, and futures contracts is very similar to doing so for valuing options on stocks. In Chapter 21, we will return to binomial trees and provide more details on how they are used in practice.

# FURTHER READING

Coval, J. E. and T. Shumway. ‘‘Expected Option Returns,’’ Journal of Finance, 56, 3 (2001): 983–1009.

Cox, J. C., S. A. Ross, and M. Rubinstein. ‘‘Option Pricing: A Simplified Approach,’’ Journal of Financial Economics 7 (October 1979): 229–64.

Rendleman, R., and B. Bartter. ‘‘Two State Option Pricing,’’ Journal of Finance 34 (1979): 1092–1110.

Shreve, S. E. Stochastic Calculus for Finance I: The Binomial Asset Pricing Model. New York: Springer, 2005.
<!-- page 318 -->

# Practice Questions (Answers in Solutions Manual)

13.1. A stock price is currently $40. It is known that at the end of 1 month it will be either $42 or $38. The risk-free interest rate is 8% per annum with continuous compounding. What is the value of a 1-month European call option with a strike price of $39?

13.2. Explain the no-arbitrage and risk-neutral valuation approaches to valuing a European option using a one-step binomial tree.

13.3. What is meant by the ‘‘delta’’ of a stock option?

13.4. A stock price is currently $50. It is known that at the end of 6 months it will be either $45 or $55. The risk-free interest rate is 10% per annum with continuous compounding. What is the value of a 6-month European put option with a strike price of $50?

13.5. A stock price is currently $100. Over each of the next two 6-month periods it is expected to go up by 10% or down by 10%. The risk-free interest rate is 8% per annum with continuous compounding. What is the value of a 1-year European call option with a strike price of $100?

13.6. For the situation considered in Problem 13.5, what is the value of a 1-year European put option with a strike price of $100? Verify that the European call and European put prices satisfy put–call parity.

13.7. What are the formulas for u and d in terms of volatility?

13.8. Consider the situation in which stock price movements during the life of a European option are governed by a two-step binomial tree. Explain why it is not possible to set up a position in the stock and the option that remains riskless for the whole of the life of the option.

13.9. A stock price is currently $50. It is known that at the end of 2 months it will be either $53 or $48. The risk-free interest rate is 10% per annum with continuous compounding. What is the value of a 2-month European call option with a strike price of $49? Use noarbitrage arguments.

13.10. A stock price is currently $80. It is known that at the end of 4 months it will be either $75 or $85. The risk-free interest rate is 5% per annum with continuous compounding. What is the value of a 4-month European put option with a strike price of $80? Use noarbitrage arguments.

13.11. A stock price is currently $40. It is known that at the end of 3 months it will be either $45 or $35. The risk-free rate of interest with quarterly compounding is 8% per annum. Calculate the value of a 3-month European put option on the stock with an exercise price of $40. Verify that no-arbitrage arguments and risk-neutral valuation arguments give the same answers.

13.12. A stock price is currently $50. Over each of the next two 3-month periods it is expected to go up by 6% or down by 5%. The risk-free interest rate is 5% per annum with continuous compounding. What is the value of a 6-month European call option with a strike price of $51?

13.13. For the situation considered in Problem 13.12, what is the value of a 6-month European put option with a strike price of $51? Verify that the European call and European put prices satisfy put–call parity. If the put option were American, would it ever be optimal to exercise it early at any of the nodes on the tree?
<!-- page 319 -->

13.14. A stock price is currently $25. It is known that at the end of 2 months it will be either $23 or $27. The risk-free interest rate is 10% per annum with continuous compounding. Suppose $S _ { T }$ is the stock price at the end of 2 months. What is the value of a derivative that pays off $\mid S _ { T } ^ { 2 }$ at this time?

13.15. Calculate u, d, and p when a binomial tree is constructed to value an option on a foreign currency. The tree step size is 1 month, the domestic interest rate is 5% per annum, the foreign interest rate is 8% per annum, and the volatility is 12% per annum.

13.16. The volatility of a non-dividend-paying stock whose price is $78, is 30%. The risk-free rate is 3% per annum (continuously compounded) for all maturities. Calculate values for u, d, and p when a 2-month time step is used. What is the value a 4-month European call option with a strike price of $80 given by a two-step binomial tree. Suppose a trader sells 1,000 options (10 contracts). What position in the stock is necessary to hedge the trader’s position at the time of the trade?

13.17. A stock index is currently 1,500. Its volatility is 18%. The risk-free rate is 4% per annum (continuously compounded) for all maturities and the dividend yield on the index is 2.5%. Calculate values for u, d, and p when a 6-month time step is used. What is the value a 12-month American put option with a strike price of 1,480 given by a two-step binomial tree.

13.18. The futures price of a commodity is $90. Use a three-step tree to value (a) a 9-month American call option with strike price $93 and (b) a 9-month American put option with strike price $93. The volatility is 28% and the risk-free rate (all maturities) is 3% with continuous compounding.

# Further Questions

13.19. The current price of a non-dividend-paying biotech stock is $140 with a volatility of 25%. The risk-free rate is 4%. For a 3-month time step:

(a) What is the percentage up movement?

(b) What is the percentage down movement?

(c) What is the probability of an up movement in a risk-neutral world?

(d) What is the probability of a down movement in a risk-neutral world?

Use a two-step tree to value a 6-month European call option and a 6-month European put option. In both cases the strike price is $150.

13.20. In Problem 13.19, suppose a trader sells 10,000 European call options and the two-step tree describes the behavior of the stock. How many shares of the stock are needed to hedge the 6-month European call for the first and second 3-month period? For the second time period, consider both the case where the stock price moves up during the first period and the case where it moves down during the first period.

13.21. A stock price is currently $50. It is known that at the end of 6 months it will be either $60 or $42. The risk-free rate of interest with continuous compounding is 12% per annum. Calculate the value of a 6-month European call option on the stock with an exercise price of $48. Verify that no-arbitrage arguments and risk-neutral valuation arguments give the same answers.

13.22. A stock price is currently $40. Over each of the next two 3-month periods it is expected to go up by 10% or down by 10%. The risk-free interest rate is 12% per annum with
<!-- page 320 -->

continuous compounding. (a) What is the value of a 6-month European put option with a strike price of $42? (b) What is the value of a 6-month American put option with a strike price of $42?

13.23. Using a ‘‘trial-and-error’’ approach, estimate how high the strike price has to be in Problem 13.22 for it to be optimal to exercise the option immediately.

13.24. A stock price is currently $30. During each 2-month period for the next 4 months it will increase by 8% or reduce by 10%. The risk-free interest rate is $5 \%$ . Use a two-step tree to calculate the value of a derivative that pays off ½max $\mathrm { k } ( 3 0 - S _ { T } ,   0 ) ] ^ { 2 } ,$ , where $S _ { T }$ is the stock price in 4 months. If the derivative is American-style, should it be exercised early?

13.25. Consider a European call option on a non-dividend-paying stock where the stock price is $40, the strike price is $40, the risk-free rate is 4% per annum, the volatility is 30% per annum, and the time to maturity is 6 months.

(a) Calculate u, d, and $p$ for a two-step tree.

(b) Value the option using a two-step tree.

(c) Verify that DerivaGem gives the same answer.

(d) Use DerivaGem to value the option with 5, 50, 100, and 500 time steps.

13.26. Repeat Problem 13.25 for an American put option on a futures contract. The strike price and the futures price are $50, the risk-free rate is 10%, the time to maturity is 6 months, and the volatility is $4 0 \%$ per annum.

13.27. Footnote 1 shows that the correct discount rate to use for the real-world expected payoff in the case of the call option considered in Figure 13.1 is 42.6%. Show that if the option is a put rather than a call the discount rate is —52.5%. Explain why the two real-world discount rates are so different.

13.28. A stock index is currently 990, the risk-free rate is 5%, and the dividend yield on the index is 2%. Use a three-step tree to value an 18-month American put option with a strike price of 1,000 when the volatility is 20% per annum. How much does the option holder gain by being able to exercise early? When is the gain made?

13.29. Calculate the value of 9-month American call option to buy 1 million units of a foreign currency using a three-step binomial tree. The current exchange rate is 0.79 and the strike price is 0.80 (both expressed as dollars per unit of the foreign currency). The volatility of the exchange rate is 12% per annum. The domestic and foreign risk-free rates are 2% and 5%, respectively. What position in the foreign currency is initially necessary to hedge the risk?
<!-- page 321 -->

# APPENDIX

# DERIVATION OF THE BLACK–SCHOLES–MERTON OPTION-PRICING FORMULA FROM A BINOMIAL TREE

One way of deriving the famous Black–Scholes–Merton result for valuing a European option on a non-dividend-paying stock is by allowing the number of time steps in a binomial tree to approach infinity.

Suppose that a tree with n time steps is used to value a European call option with strike price K and life T. Each step is of length $T / n .$ . If there have been j upward movements and $n - j$ downward movements on the tree, the final stock price is $S _ { 0 } u ^ { j } d ^ { n - j }$ , where u is the proportional up movement, $d$ is the proportional down movement, and $S _ { 0 }$ is the initial stock price. The payoff from a European call option is then

$$
\operatorname* { m a x } ( S _ { 0 } u ^ { j } d ^ { n - j } - K ,   0 )
$$

From the properties of the binomial distribution, the probability of exactly j upward and $n - j$ downward movements is given by

$$
\frac { n ! } { ( n - j ) !   j ! }   p ^ { j } ( 1 - p ) ^ { n - j }
$$

It follows that the expected payoff from the call option is

$$
\sum _ { j = 0 } ^ { n } \frac { n ! } { ( n - j ) !   j ! }   p ^ { j } ( 1 - p ) ^ { n - j } \operatorname* { m a x } ( S _ { 0 } u ^ { j } d ^ { n - j } - K ,   0 ) .
$$

As the tree represents movements in a risk-neutral world, we can discount this at the risk-free rate r to obtain the option price:

$$
c = e ^ { - r T } \sum _ { j = 0 } ^ { n } \frac { n ! } { ( n - j ) !   j ! }   p ^ { j } ( 1 - p ) ^ { n - j } \operatorname* { m a x } ( S _ { 0 } u ^ { j } d ^ { n - j } - K ,   0 ) .\tag{13A:1Þ}
$$

The terms in equation (13A.1) are nonzero when the final stock price is greater than the strike price, that is, when

$$
S _ { 0 } u ^ { j } d ^ { n - j } > K
$$

or

$$
\ln ( S _ { 0 } / K ) > - j \ln ( u ) - ( n - j ) \ln ( d )
$$

Since $u = e ^ { \sigma { \sqrt { T / n } } }$ and $d = e ^ { - \sigma { \sqrt { T / n } } }$

$$
\ln ( S _ { 0 } / K ) > n \sigma \sqrt { T / n } - 2 j \sigma \sqrt { T / n }
$$

or

$$
j > \frac { n } { 2 } - \frac { \ln ( S _ { 0 } / K ) } { 2 \sigma \sqrt { T / n } }
$$

Equation (13A.1) can therefore be written

$$
c = e ^ { - r T } \sum _ { j > \alpha } \frac { n ! } { ( n - j ) !   j ! }   p ^ { j } ( 1 - p ) ^ { n - j } ( S _ { 0 } u ^ { j } d ^ { n - j } - K ) .
$$
<!-- page 322 -->

where

$$
\alpha = \frac { n } { 2 } - \frac { \ln ( S _ { 0 } / K ) } { 2 \sigma \sqrt { T / n } }
$$

For convenience, we define

$$
U _ { 1 } = { \sum _ { j > \alpha } } { \frac { n ! } { ( n - j ) !   j ! } } p ^ { j } ( 1 - p ) ^ { n - j } u ^ { j } d ^ { n - j } .\tag{ð13A:2Þ}
$$

and

$$
U _ { 2 } = { \sum _ { j > \alpha } } { \frac { n ! } { ( n - j ) !   j ! } }   p ^ { j } ( 1 - p ) ^ { n - j } .\tag{ð13A:3Þ}
$$

so that

$$
c = e ^ { - r T } ( S _ { 0 } U _ { 1 } - K U _ { 2 } )\tag{13A:4Þ}
$$

Consider first $U _ { 2 } .$ As is well known, the binomial distribution approaches a normal distribution as the number of trials approaches infinity. Specifically, when there are $n$ trials and $p$ is the probability of success, the probability distribution of the number of successes is approximately normal with mean $n p$ and standard deviation $\sqrt { n   p ( 1 - p ) }$ . The variable $U _ { 2 }$ in equation (13A.3) is the probability of the number of successes being more than α. From the properties of the normal distribution, it follows that, for large $n ,$

$$
U _ { 2 } = N \bigg ( \cfrac { n   p - \alpha } { \sqrt { n   p ( 1 - p ) } } \bigg ) .\tag{ð13A:5Þ}
$$

where N is the cumulative probability distribution function for a standard normal variable. Substituting for $\alpha ,$ we obtain

$$
U_{2}=N\left(\frac{\ln \left(S_{0}/K\right)}{2\sigma \sqrt{T}\sqrt{p\left(1-p\right)}}+\frac{\sqrt{n}\left(p-\frac{1}{2}\right)}{\sqrt{p\left(1-p\right)}}\right)\tag{ð13A:6Þ}
$$

From equations (13.15) to (13.18), we have

$$
p = \frac { e ^ { r T / n } - e ^ { - \sigma \sqrt { T / n } } } { e ^ { \sigma \sqrt { T / n } } - e ^ { - \sigma \sqrt { T / n } } } .
$$

By expanding the exponential functions in a series, we see that, as n tends to infinity, $p ( 1 - p )$ tends to $\frac { 1 } { 4 }$ and ${ \sqrt { n } } ( p - { \textstyle { \frac { 1 } { 2 } } } )$ tends to

$$
\frac { ( r - \sigma ^ { 2 } / 2 ) \sqrt { T } } { 2 \sigma }
$$

so that in the limit, as n tends to infinity, equation (13A.6) becomes

$$
U _ { 2 } = N \left( \frac { \ln ( S _ { 0 } / K ) + ( r - \sigma ^ { 2 } / 2 ) T } { \sigma \sqrt { T } } \right)\tag{ð13A:7Þ}
$$
<!-- page 323 -->

We now move on to evaluate $U _ { 1 } .$ From equation (13A.2), we have

$$
U _ { 1 } = { \sum _ { j > \alpha } } { \frac { n ! } { ( n - j ) ! \; j ! } } ( p u ) ^ { j } [ ( 1 - p ) d ] ^ { n - j }\tag{13A.8}
$$

Define

$$
p ^ { * } = \frac { p u } { p u + ( 1 - p ) d }\tag{13A.9}
$$

It then follows that

$$
1 - p ^ { * } = \frac { ( 1 - p ) d } { p u + ( 1 - p ) d }
$$

and we can write equation (13A.8) as

$$
U _ { 1 } = \left[ p u + ( 1 - p ) d \right] ^ { n } \sum _ { j > \alpha } \frac { n ! } { ( n - j ) ! j ! } \left( p ^ { * } \right) ^ { j } \left( 1 - p ^ { * } \right) ^ { n - j }
$$

Since the expected rate of return in the risk-neutral world is the risk-free rate $r _ { z }$ it follows that $\stackrel { \star } { p } u + ( 1 - p ) d = e ^ { r T / n }$ and

$$
U _ { 1 } = e ^ { r T } \sum _ { j > \alpha } \frac { n ! } { ( n - j ) !   j ! } ( p ^ { * } ) ^ { j } ( 1 - p ^ { * } ) ^ { n - j } .
$$

This shows that $U _ { 1 }$ involves a binomial distribution where the probability of an up movement is $p ^ { * }$ rather than $p .$ Approximating the binomial distribution with a normal distribution, we obtain, similarly to equation (13A.5),

$$
U _ { 1 } = e ^ { r T } N \bigg ( \cfrac { n   p ^ { * } - \alpha } { \sqrt { n   p ^ { * } ( 1 - p ^ { * } ) } } \bigg )
$$

and substituting for α gives, as with equation (13A.6),

$$
U_{1} = e^{rT} N \left( \frac{\ln(S_{0}/K)}{2\sigma \sqrt{T} \sqrt{p^{*}(1-p^{*})}} + \frac{\sqrt{n}(p^{*}-\frac{1}{2})}{\sqrt{p^{*}(1-p^{*})}} \right)
$$

Substituting for u and d in equation (13A.9) gives

$$
p ^ { * } = \left( \frac { e ^ { r T / n } - e ^ { - \sigma \sqrt { T / n } } } { e ^ { \sigma \sqrt { T / n } } - e ^ { - \sigma \sqrt { T / n } } } \right) \left( \frac { e ^ { \sigma \sqrt { T / n } } } { e ^ { r T / n } } \right)
$$

By expanding the exponential functions in a series we see that, as n tends to infinity, $\bar { p ^ { * } ( 1 - p ^ { * } ) }$ tends to $\frac { 1 } { 4 }$ and $\sqrt { n } ( p ^ { * } - { \textstyle { \frac { 1 } { 2 } } } )$ tends to

$$
\frac { ( r + \sigma ^ { 2 } / 2 ) \sqrt { T } } { 2 \sigma }
$$

with the result that

$$
U _ { 1 } = e ^ { r T } N \left( \frac { \ln ( S _ { 0 } / K ) + ( r + \sigma ^ { 2 } / 2 ) T } { \sigma \sqrt { T } } \right)\tag{13A.10}
$$
<!-- page 324 -->

From equations (13A.4), (13A.7), and (13A.10), we have

$$
c = S _ { 0 } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )
$$

where

$$
d_{1}=\frac{\ln(S_{0}/K)+(r+\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

and

$$
d_{2}=\frac{\ln(S_{0}/K)+(r-\sigma^{2}/2)T}{\sigma\sqrt{T}}=d_{1}-\sigma\sqrt{T}
$$

This is the Black–Scholes–Merton formula for the valuation of a European call option. It will be discussed in Chapter 15. An alternative derivation is given in the appendix to that chapter.
