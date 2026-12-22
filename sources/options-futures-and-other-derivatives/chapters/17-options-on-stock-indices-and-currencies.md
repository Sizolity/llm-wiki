<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 390-405 | Chapter 17. Options on stock indices and currencies -->

<!-- page 390 -->

# Options on Stock Indices and Currencies

Options on stock indices and currencies were introduced in Chapter 10. This chapter discusses them in more detail. It explains how they work and reviews some of the ways they can be used. In the second half of the chapter, the valuation results in Chapter 15 are extended to cover European options on a stock paying a known dividend yield. It is then argued that both stock indices and currencies are analogous to stocks paying dividend yields. This enables the results for options on a stock paying a dividend yield to be applied to these types of options as well.

# 17.1 OPTIONS ON STOCK INDICES

Several exchanges trade options on stock indices. Some of the indices track the movement of the market as a whole. Others are based on the performance of a particular sector (e.g., computer technology, oil and gas, transportation, or telecoms). Among the index options traded on the Chicago Board Options Exchange (CBOE) are American and European options on the S&P 100 (OEX and XEO), European options on the S&P 500 (SPX), European options on the Dow Jones Industrial Average (DJX), and European options on the Nasdaq 100 (NDX). In Chapter 10, we explained that the CBOE trades LEAPS and flex options on individual stocks. It also offers these option products on indices.

One index option contract is on 100 times the index. (Note that the Dow Jones index used for index options is 0.01 times the usually quoted Dow Jones index.) Index options are settled in cash. This means that, on exercise of the option, the holder of a call option contract receives ðS 一 K) × 100 in cash and the writer of the option pays this amount in cash, where S is the value of the index at the close of trading on the day of the exercise and K is the strike price. Similarly, the holder of a put option contract receives ðK 一 S) × 100 in cash and the writer of the option pays this amount in cash.

# Portfolio Insurance

Portfolio managers can use index options to limit their downside risk. Suppose that the value of an index today is $S _ { 0 } .$ Consider a manager in charge of a well-diversified portfolio whose beta is 1.0. A beta of 1.0 implies that the returns from the portfolio mirror those
<!-- page 391 -->

from the index. Assuming the dividend yield from the portfolio is the same as the dividend yield from the index, the percentage changes in the value of the portfolio can be expected to be approximately the same as the percentage changes in the value of the index. Since each contract is on 100 times the index, it follows that the value of the portfolio is protected against the possibility of the index falling below K if, for each $1 0 0 S _ { 0 }$ dollars in the portfolio, the manager buys one put option contract with strike price K. Suppose that the manager’s portfolio is worth $500,000 and the value of the index is 1,000. The portfolio is worth 500 times the index. The manager can obtain insurance against the value of the portfolio dropping below $450,000 in the next three months by buying five three-month put option contracts on the index with a strike price of 900.

To illustrate how the insurance works, consider the situation where the index drops to 880 in three months. The portfolio will be worth about $440,000. The payoff from the options will be $5 \times ( 9 0 0 - 8 8 0 ) \times 1 0 0 = 5 1 0 { , } 0 0 0$ , bringing the total value of the portfolio up to the insured value of $450,000.

# When the Portfolio’s Beta Is Not 1.0

If the portfolio's beta (β) is not 1.0, $\beta$ put options must be purchased for each $1 0 0 S _ { 0 }$ dollars in the portfolio, where $S _ { 0 }$ is the current value of the index. Suppose that the $500,000 portfolio just considered has a beta of 2.0 instead of 1.0. We continue to assume that the index is 1,000. The number of put options required is

$$
2 . 0 \times \frac { 5 0 0 { , } 0 0 0 } { 1 { , } 0 0 0 \times 1 0 0 } = 1 0
$$

rather than 5 as before.

To calculate the appropriate strike price, the capital asset pricing model can be used (see the appendix to Chapter 3). Suppose that the risk free rate is 12%, the dividend yield on both the index and the portfolio is 4%, and protection is required against the value of the portfolio dropping below $450,000 in the next three months. Under the capital asset pricing model, the expected excess return of a portfolio over the risk-free

Table 17.1 Calculation of expected value of portfolio when the index is 1,040 in three months and $\beta = 2 . 0 .$

<table><tr><td>Value of index in three months:</td><td>1,040</td></tr><tr><td>Return from change in index:</td><td>$\stackrel{\cdot}{40/1,000,} or 4\%$ per three months</td></tr><tr><td>Dividends from index:</td><td>$0.25 \times 4 = 1\%$ per three months</td></tr><tr><td>Total return from index:</td><td>$4 + 1 = 5 \%$ per three months</td></tr><tr><td>Risk-free interest rate:</td><td>$0.25 \times 12 = \bar{3}\%$ per three months</td></tr><tr><td>Excess return from index over risk-free interest rate:</td><td>$5 - 3 = 2\%$ per three months</td></tr><tr><td>Expected excess return from portfolio over risk-free interest rate:</td><td>$2 \times 2 = 4\%$ per three months</td></tr><tr><td>Expected return from portfolio:</td><td>$3+4=7\%$ per three months</td></tr><tr><td>Dividends from portfolio:</td><td>$0.25 \times 4 = 1\%$ per three months</td></tr><tr><td>Expected increase in value of portfolio:</td><td>$7 - 1 = 6\%$ per three months</td></tr><tr><td>Expected value of portfolio:</td><td>$\S 5 0 0 { , } 0 0 0 \times 1 . 0 6 = \S 5 3 0 { , } 0 0 0$</td></tr></table>
<!-- page 392 -->

Table 17.2 Relationship between value of index and value of portfolio for $\beta = 2 . 0 .$ .

<table><tbody><tr><td>Value ofindex</td><td>Value ofportfolio</td></tr><tr><td>in three months</td><td>in three months ($)</td></tr><tr><td>1,080</td><td>570,000</td></tr><tr><td>1,040</td><td>530,000</td></tr><tr><td>1,000</td><td>490,000</td></tr><tr><td>960</td><td>450,000</td></tr><tr><td>920</td><td>410,000</td></tr><tr><td>880</td><td>370,000</td></tr></tbody></table>

rate is assumed to equal beta times the excess return of the index portfolio over the riskfree rate. The model enables the expected value of the portfolio to be calculated for different values of the index at the end of three months. Table 17.1 shows the calculations for the case where the index is 1,040. In this case, the expected value of the portfolio at the end of the three months is $530,000. Similar calculations can be carried out for other values of the index at the end of the three months. The results are shown in Table 17.2. The strike price for the options that are purchased should be the index level corresponding to the protection level required on the portfolio. In this case, the protection level is $450,000 and so the correct strike price for the 10 put option contracts that are purchased is 960.1

To illustrate how the insurance works, consider what happens if the value of the index falls to 880. As shown in Table 17.2, the value of the portfolio is then about $370,000. The put options pay off $( 9 6 0 - 8 8 0 ) \times 1 0 \times 1 0 0 = 5 8 \bar { 0 , } 0 0 0$ , and this is exactly what is necessary to move the total value of the portfolio manager’s position up from $370,000 to the required level of $450,000.

The examples in this section show that there are two reasons why the cost of hedging increases as the beta of a portfolio increases. More put options are required and they have a higher strike price.

# 17.2 CURRENCY OPTIONS

Currency options are primarily traded in the over-the-counter market. The advantage of this market is that large trades are possible, with strike prices, expiration dates, and other features tailored to meet the needs of corporate treasurers. Although currency options do trade on NASDAQ OMX in the United States, the exchange-traded market for these options is much smaller than the over-the-counter market.

An example of a European call option is a contract that gives the holder the right to buy one million euros with US dollars at an exchange rate of 1.3000 US dollars per euro. If the actual exchange rate at the maturity of the option is 1.3500, the payoff is
<!-- page 393 -->

$^ { 1 , 0 0 0 , 0 0 0 } \times ( 1 . 3 5 0 0 - 1 . 3 0 0 0 ) = \S 5 0 { , } 0 0 0$ . Similarly, an example of a European put option is a contract that gives the holder the right to sell ten million Australian dollars for US dollars at an exchange rate of 0.9000 US dollars per Australian dollar. If the actual exchange rate at the maturity of the option is 0.8700, the payoff is ${ 1 0 , } 0 0 0 { , } 0 0 0 \times ( 0 . 9 0 0 0 \stackrel { \circ } { - } 0 . 8 7 0 0 ) = \S { 3 0 0 , } 0 0 0$ .

For a corporation wishing to hedge a foreign exchange exposure, foreign currency options are an alternative to forward contracts. A US company due to receive sterling at a known time in the future can hedge its risk by buying put options on sterling that mature at that time. The hedging strategy guarantees that the exchange rate applicable to the sterling will not be less than the strike price, while allowing the company to benefit from any favorable exchange-rate movements. Similarly, a US company due to pay sterling at a known time in the future can hedge by buying calls on sterling that mature at that time. This hedging strategy guarantees that the cost of the sterling will not be greater than a certain amount while allowing the company to benefit from favorable exchange-rate movements. Whereas a forward contract locks in the exchange rate for a future transaction, an option provides a type of insurance. This is not free. It costs nothing to enter into a forward transaction, but options require a premium to be paid up front.

# Range Forwards

A range forward contract is a variation on a standard forward contract for hedging foreign exchange risk. Consider a US company that knows it will receive one million pounds sterling in three months. Suppose that the three-month forward exchange rate is 1.5200 dollars per pound. The company could lock in this exchange rate for the dollars it receives by entering into a short forward contract to sell one million pounds sterling in three months. This would ensure that the amount received for the one million pounds is $1,520,000.

An alternative is to buy a European put option with a strike price of $K _ { 1 }$ and sell a European call option with a strike price $K _ { 2 } ,$ , where $K _ { 1 } < 1 . 5 2 0 0 < K _ { 2 } .$ . This is known as a short position in a range forward contract. The payoff is shown in Figure 17.1a. In both cases, the options are on one million pounds. If the exchange rate in three months proves to be less than $K _ { 1 } ,$ , the put option is exercised and as a result the company is able to sell

Figure 17.1 Payoffs from (a) short and (b) long range forward contract.

![](../images/b1885ba21b8ef5482b844b37f6417cb394605fcc6b503d32330952f427e0f13c.png)

(a)

![](../images/95b755cfbe19ef0f04d4f23011f04749b64bb6f626e235eccfe3cefe0f87c7a5.png)

(b)
<!-- page 394 -->

Figure 17.2 Exchange rate realized when a range forward contract is used to hedge either a future foreign currency inflow or a future foreign currency outflow.

![](../images/2b5987b63d8fc143004389441ba9ec1cde04dcec59219feb0365f09e72361984.png)

the one million pounds at an exchange rate of $K _ { 1 }$ . If the exchange rate is between $K _ { 1 }$ and $K _ { 2 } ,$ neither option is exercised and the company gets the current exchange rate for the one million pounds. If the exchange rate is greater than $K _ { 2 } ,$ the call option is exercised against the company and the one million pounds is sold at an exchange rate of $K _ { 2 }$ . The exchange rate realized for the one million pounds is shown in Figure 17.2.

If the company knew it was due to pay rather than receive one million pounds in three months, it could sell a European put option with strike price $K _ { 1 }$ and buy a European call option with strike price $K _ { 2 }$ . This is a long position in a range forward contract and the payoff is shown in Figure 17.1b. If the exchange rate in three months proves to be less than $K _ { 1 } ,$ the put option is exercised against the company and as a result the company buys the one million pounds it needs at an exchange rate of $K _ { 1 } .$ . If the exchange rate is between $K _ { 1 }$ and $K _ { 2 } ,$ , neither option is exercised and the company buys the one million pounds at the current exchange rate. If the exchange rate is greater than $K _ { 2 } ,$ , the call option is exercised and the company is able to buy the one million pounds at an exchange rate of $K _ { 2 } .$ . The exchange rate paid for the one million pounds is the same as that received for the one million pounds in the earlier example and is shown in Figure 17.2.

In practice, a range forward contract is set up so that the price of the put option equals the price of the call option. This means that it costs nothing to set up the range forward contract, just as it costs nothing to set up a regular forward contract. Suppose that the US and British interest rates are both 5%, so that the spot exchange rate is 1.5200 (the same as the forward exchange rate). Suppose further that the exchange rate volatility is $1 4 \%$ . We can use DerivaGem to show that a European put with strike price 1.5000 to sell one pound has the same price as a European call option with a strike price of 1.5413 to buy one pound. (Both are worth 0.03250.) Setting $K _ { 1 } = 1 . 5 0 0 0$ and $K _ { 2 } = 1 . 5 4 1 3$ therefore leads to a contract with zero cost in our example.
<!-- page 395 -->

As the strike prices of the call and put options in a range forward contract are moved together, the range forward contract becomes a regular forward contract. The (short) range forward contract in Figure 17.1a becomes a short forward contract and the (long) range forward contract in Figure 17.1b becomes a long forward contract.

# 17.3 OPTIONS ON STOCKS PAYING KNOWN DIVIDEND YIELDS

In this section we produce a simple rule that enables valuation results for European options on a non-dividend-paying stock to be extended so that they apply to European options on a stock paying a known dividend yield. Later we show how this enables us to value options on stock indices and currencies.

Dividends cause stock prices to reduce on the ex-dividend date by the amount of the dividend payment. The payment of a dividend yield at rate $q$ therefore causes the growth rate in the stock price to be less than it would otherwise be by an amount $q .$ If, with a dividend yield of $q ,$ the stock price grows from $S _ { 0 }$ today to $S _ { T }$ at time $T ,$ then in the absence of dividends it would grow from $S _ { 0 }$ today to $S _ { T } e ^ { q T }$ at time $T .$ Alternatively, in the absence of dividends it would grow from $S _ { 0 } e ^ { - q T }$ today to $S _ { T }$ at time $T .$

This argument shows that we get the same probability distribution for the stock price at time $\bar { T } ^ { \dagger }$ in each of the following two cases:

1. The stock starts at price $S _ { 0 }$ and provides a dividend yield at rate $q .$

2. The stock starts at price $S _ { 0 } e ^ { - q T }$ and pays no dividends.

This leads to a simple rule. When valuing a European option lasting for time $T$ on a stock paying a known dividend yield at rate $q ,$ we reduce the current stock price from $S _ { 0 }$ to $S _ { 0 } e ^ { \stackrel { \star } { - q T } }$ and then value the option as though the stock pays no dividends.2

# Lower Bounds for Option Prices

As a first application of this rule, consider the problem of determining bounds for the price of a European option on a stock paying a dividend yield at rate $q .$ Substituting $\stackrel { \star } { S _ { 0 } }   e ^ { - q T }$ for $S _ { 0 }$ in equation (11.4), we see that a lower bound for the European call option price, $c _ { \flat }$ is given by

$$
c \geqslant \operatorname* { m a x } \bigl ( S _ { 0 } e ^ { - q T } - K e ^ { - r T } , \; 0 \bigr )
$$

 ð17:1Þ

We can also prove this directly by considering the following two portfolios:

Portfolio A : one European call option plus an amount of cash equal to $K e ^ { - r T }$

Portfolio B : $e ^ { - q T }$ shares with dividends being reinvested in additional shares.

To obtain a lower bound for a European put option, we can similarly replace $S _ { 0 }$ by $S _ { 0 } e ^ { - q T }$ in equation (11.5) to get

$$
p \geqslant \operatorname* { m a x } \bigl ( K e ^ { - r T } - S _ { 0 } e ^ { - q T } , \: 0 \bigr )\tag{ð17:2Þ}
$$
<!-- page 396 -->

This result can also be proved directly by considering the following portfolios:

Portfolio $C ;$ : one European put option plus $e ^ { - q T }$ shares with dividends on the shares being reinvested in additional shares

Portfolio D : an amount of cash equal to $K e ^ { - r T }$ .

# Put–Call Parity

Replacing $S _ { 0 }$ by $S _ { 0 } e ^ { - q T }$ in equation (11.6) we obtain put–call parity for an option on a stock paying a dividend yield at rate q:

$$
c + K e ^ { - r T } = p + S _ { 0 } e ^ { - q T }
$$

qT ð17:3Þ

This result can also be proved directly by considering the following two portfolios:

Portfolio A : one European call option plus an amount of cash equal to $K e ^ { - r T }$

Portfolio C : one European put option plus $e ^ { - q T }$ shares with dividends on the shares being reinvested in additional shares.

Both portfolios are both worth max $( S _ { T } ,$ ; KÞ at time T. They must therefore be worth the same today, and the put–call parity result in equation (17.3) follows. For American options, the put–call parity relationship is (see Problem 17.12)

$$
S _ { 0 } e ^ { - q T } - K \leqslant C - P \leqslant S _ { 0 } - K e ^ { - r T }
$$

# Pricing Formulas

By replacing $S _ { 0 }$ by $S _ { 0 } e ^ { - q T }$ in the Black–Scholes–Merton formulas, equations (15.20) and (15.21), we obtain the price, $c _ { \flat }$ of a European call and the price, $p ,$ of a European put on a stock paying a dividend yield at rate $q$ as

$$
c = S _ { 0 } e ^ { - q T } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )\tag{17:4Þ}
$$

$$
p = K e ^ { - r T } N ( - d _ { 2 } ) - S _ { 0 } e ^ { - q T } N ( - d _ { 1 } )\tag{17:5Þ}
$$

Since

$$
\ln \frac{S_{0}e^{-qT}}{K} = \ln \frac{S_{0}}{K} - qT
$$

it follows that $d _ { 1 }$ and $d _ { 2 }$ are given by

$$
d_{1}=\frac{\ln(S_{0}/K)+(r-q+\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

$$
d_{2}=\frac{\ln \left ( S_{0}/K \right ) +\left ( r-q-\sigma ^{2}/2 \right )T}{\sigma \sqrt{T}}=d_{1}-\sigma \sqrt{T}
$$

 ffiffiffi  ffiffiffi

These results were first derived by Merton. $\cdot ^ { 3 }$ As discussed in Chapter 15, the word dividend should, for the purposes of option valuation, be defined as the reduction in the stock price on the ex-dividend date arising from any dividends declared. If the dividend yield rate is known but not constant during the life of the option, equations (17.4)
<!-- page 397 -->

and (17.5) are still true, with q equal to the average annualized dividend yield during the option’s life.

# Differential Equation and Risk-Neutral Valuation

To prove the results in equations (17.4) and (17.5) more formally, we can either solve the differential equation that the option price must satisfy or use risk-neutral valuation.

When we include a dividend yield of $^ { 1 } q$ in the analysis in Section 15.6, the differential equation (15.16) becomes4

$$
\frac { \partial f } { \partial t } + ( r - q ) S \frac { \partial f } { \partial S } + \frac { 1 } { 2 } \sigma ^ { 2 } S ^ { 2 } \frac { \partial ^ { 2 } f } { \partial S ^ { 2 } } = r f ,\tag{ð17:6Þ}
$$

Like equation (15.16), this does not involve any variable affected by risk preferences.  
Therefore the risk-neutral valuation procedure described in Section 15.7 can be used.

In a risk-neutral world, the total return from the stock must be $r .$ The dividends provide a return of $q .$ The expected growth rate in the stock price must therefore be $r - q .$ . It follows that the risk-neutral process for the stock price is

qÞS dt þ S dz ð17:7Þ

$$
d S = ( r - q ) S   d t + \sigma S   d z
$$

To value a derivative dependent on a stock that provides a dividend yield equal to $q ,$ we set the expected growth rate of the stock equal to $r - q$ and discount the expected payoff at rate $r .$ When the expected growth rate in the stock price is $r - q ,$ the expected stock price at time $T$ is $S _ { 0 } e ^ { ( r - q ) T }$ . A similar analysis to that in the appendix to Chapter 15 gives the expected payoff for a call option in a risk-neutral world as

$$
e ^ { ( r - q ) T } S _ { 0 } N ( d _ { 1 } ) - K N ( d _ { 2 } )
$$

where $d _ { 1 }$ and $d _ { 2 }$ are defined as above. Discounting at rate $r$ for time $T$ leads to equation (17.4).

# 17.4 VALUATION OF EUROPEAN STOCK INDEX OPTIONS

In valuing index futures in Chapter 5, we assumed that the index could be treated as an asset paying a known yield. In valuing index options, we make similar assumptions. This means that equations (17.1) and (17.2) provide a lower bound for European index options; equation (17.3) is the put–call parity result for European index options; equations (17.4) and (17.5) can be used to value European options on an index; and the binomial tree approach can be used for American options. In all cases, $S _ { 0 }$ is equal to the value of the index, $\sigma$ is equal to the volatility of the index, and $q$ is equal to the average annualized dividend yield on the index during the life of the option.

# Example 17.1

Consider a European call option on the S&P 500 that is two months from maturity. The current value of the index is 930, the exercise price is 900, the risk-free interest rate is 8% per annum, and the volatility of the index is $2 0 \%$ per annum. Dividend
<!-- page 398 -->

yields of 0.2% and 0.3% are expected in the first month and the second month, respectively. In this case $S _ { 0 } = 9 \dot { 3 0 } ,   K = 9 0 0 ,   r = 0 . 0 8 ,   \sigma = 0 . 2$ , and $T = 2 / 1 2$ . The total dividend yield during the option $^ \circ \mathrm { S }$ life is $0.2\% + 0.3\% = 0.5\%$ . This corresponds to $3 \%$ per annum. Hence, $q = 0 . 0 3$ and

$$
d_{1}=\frac{\ln(930/900)+(0.08-0.03+0.2^{2}/2)\times2/12}{0.2\sqrt{2/12}}=0.5444
$$

0:2 ffiffiffiffiffiffiffiffiffiffi  
0:2 ffiffiffiffiffiffiffiffiffiffi

$$
d_{2}=\frac{\ln(930/900)+(0.08-0.03-0.2^{2}/2)\times2/12}{0.2\sqrt{2/12}}=0.4628
$$

$$
N ( d _ { 1 } ) = 0 . 7 0 6 9 , \qquad N ( d _ { 2 } ) = 0 . 6 7 8 2
$$

so that the call price, $c _ { \flat }$ is given by equation (17.4) as

$$
c = 930 \times 0.7069e^{-0.03 \times 2/12} - 900 \times 0.6782e^{-0.08 \times 2/12} = 51.83
$$

One contract would cost $5,183.

The calculation of $q$ should include only dividends for which the ex-dividend dates occur during the life of the option. In the United States ex-dividend dates tend to occur during the first week of February, May, August, and November. At any given time the correct value of $q$ is therefore likely to depend on the life of the option. This is even more true for indices in other countries. In Japan, for example, all companies tend to use the same ex-dividend dates.

If the absolute amount of the dividend that will be paid on the stocks underlying the index (rather than the dividend yield) is assumed to be known, the basic Black– Scholes–Merton formulas can be used with the initial stock price being reduced by the present value of the dividends. This is the approach recommended in Chapter 15 for a stock paying known dividends. However, it may be difficult to implement for a broadly based stock index because it requires a knowledge of the dividends expected on every stock underlying the index.

It is sometimes argued that, in the long run, the return from investing a certain amount of money in a well-diversified stock portfolio is almost certain to beat the return from investing the same amount of money in a bond portfolio. If this were so, a long-dated put option allowing the stock portfolio to be sold for the value of the bond portfolio should not cost very much. In fact, as indicated by Business Snapshot 17.1, it is quite expensive.

# Forward Prices

Define $F _ { 0 }$ as the forward price of the index for a contract with maturity $T .$ As shown by equation (5.3), $F _ { 0 } = S _ { 0 } e ^ { ( r - q ) T }$ . This means that the equations for the European call price $c$ and the European put price $p$ in equations (17.4) and (17.5) can be written

rTNðd2Þð17:8Þ

$$
c = F _ { 0 } e ^ { - r T } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )
$$

$$
p = K e ^ { - r T } N ( - d _ { 2 } ) - F _ { 0 } e ^ { - r T } N ( - d _ { 1 } )
$$

where

d1Þð17:9Þ  ffiffiffi

$$
d_{1}=\frac{\ln(F_{0}/K)+\sigma^{2}T/2}{\sigma\sqrt{T}} \quad \text { and } \quad d_{2}=\frac{\ln(F_{0}/K)-\sigma^{2}T/2}{\sigma\sqrt{T}}
$$
<!-- page 399 -->

# Business Snapshot 17.1 Can We Guarantee that Stocks Will Beat Bonds in the Long Run?

It is often said that if you are a long-term investor you should buy stocks rather than bonds. Consider a US fund manager who is trying to persuade investors to buy, as a long-term investment, an equity fund that is expected to mirror the S&P 500. The manager might be tempted to offer purchasers of the fund a guarantee that their return will be at least as good as the return on risk-free bonds over the next 10 years. Historically stocks have outperformed bonds in the United States over almost any 10-year period. It appears that the fund manager would not be giving much away.

In fact, this type of guarantee is surprisingly expensive. Suppose that an equity index is 1,000 today, the dividend yield on the index is 1% per annum, the volatility of the index is 15% per annum, and the 10-year risk-free rate is $5 \%$ per annum. To outperform bonds, the stocks underlying the index must earn more than 5% per annum. The dividend yield will provide 1% per annum. The capital gains on the stocks must therefore provide $4 \%$ per annum. This means that we require the index level to be at least $1,\overset{\cdot}{000}e^{0.04 \times 10} = \overset{\cdot}{1},$ 492 in 10 years.

A guarantee that the return on $1,000 invested in the index will be greater than the return on $1,000 invested in bonds over the next 10 years is therefore equivalent to the right to sell the index for 1,492 in 10 years. This is a European put option on the index and can be valued from equation (17.5) with $S_{0}=1,000,\;K=1,492,\;r=5\%$ , $\sigma = 15\%,   T = 10,$ , and $q = 1 \%$ . The value of the put option is 169.7. This shows that the guarantee contemplated by the fund manager is worth about 17% of the fund— hardly something that should be given away!

The put–call parity relationship in equation (17.3) can be written

$$
c + K e ^ { - r T } = p + F _ { 0 } e ^ { - r T }
$$

or

$$
F _ { 0 } = K + ( c - p ) e ^ { r T }\tag{ð17:10Þ}
$$

If, as is not uncommon in the exchange-traded markets, pairs of puts and calls with the same strike price are traded actively for a particular maturity date, this equation can be used to estimate the forward price of the index for that maturity date. Once the forward prices of the index for a number of different maturity dates have been obtained, the term structure of forward prices can be estimated, and other options can be valued using equations (17.8) and (17.9). The advantage of this approach is that the dividend yield on the index does not have to be estimated explicitly.

# Implied Dividend Yields

If estimates of the dividend yield are required (e.g., because an American option is being valued), calls and puts with the same strike price and time to maturity can again be used. From equation (17.3),

$$
q = - \frac { 1 } { T } \mathrm { l n } \frac { c - p + K e ^ { - r T } } { S _ { 0 } }
$$
<!-- page 400 -->

For a particular strike price and time to maturity, the estimates of q calculated from this equation are liable to be unreliable. But when the results from many matched pairs of calls and puts are combined, a clearer picture of the term structure of dividend yields being assumed by the market emerges.

# 17.5 VALUATION OF EUROPEAN CURRENCY OPTIONS

To value currency options, we define $S _ { 0 }$ as the spot exchange rate. To be precise, $S _ { 0 }$ is the value of one unit of the foreign currency in US dollars. As explained in Section $5 . 1 0 ,$ a foreign currency is analogous to a stock paying a known dividend yield. The owner of foreign currency receives a yield equal to the risk-free interest rate, $r _ { f } ,$ in the foreign currency. Equations (17.1) and (17.2), with $q$ replaced by $r _ { f } ,$ provide bounds for the European call price, c, and the European put price, $p ;$

$$
\begin{aligned} &c \geqslant \max \left( S_{0}e^{-r_{f}T} - Ke^{-rT}, \; 0 \right) \\&p \geqslant \max \left( Ke^{-rT} - S_{0}e^{-r_{f}T}, \; 0 \right)\\ \end{aligned}
$$

Equation (17.3), with $q$ replaced by $r _ { f } ,$ provides the put–call parity result for European currency options:

$$
c + K e ^ { - r T } = p + S _ { 0 } e ^ { - r _ { f } T }
$$

Finally, equations (17.4) and (17.5) provide the pricing formulas for European currency options when $q$ is replaced by $r _ { f } \colon$

$$
c = S _ { 0 } e ^ { - r _ { f } T } N ( d _ { 1 } ) - K e ^ { - r T } N ( d _ { 2 } )\tag{17:11Þ}
$$

$$
p = K e ^ { - r T } N ( - d _ { 2 } ) - S _ { 0 } e ^ { - r _ { f } T } N ( - d _ { 1 } )\tag{17:12Þ}
$$

where

$$
d_{1}=\frac{\ln(S_{0}/K)+(r-r_{f}+\sigma^{2}/2)T}{\sigma\sqrt{T}}
$$

$$
d_{2}=\frac{\ln \left ( S_{0}/K \right ) +\left ( r-r_{f}-\sigma ^{2}/2 \right )T}{\sigma \sqrt{T}}=d_{1}-\sigma \sqrt{T}
$$

 ffiffiffi  ffiffiffi

Both the domestic interest rate, $r _ { z }$ and the foreign interest rate, $r _ { f } ,$ are the rates for a maturity $T .$ .

# Example 17.2

Consider a 4-month European call option on the British pound. Suppose that the current exchange rate is 1.6000, the exercise price is 1.6000, the risk-free interest rate in the United States is 8% per annum, the risk-free interest rate in Britain is 11% per annum, and the option price is 4.3 cents. In this case, $S _ { 0 } = 1 . 6 ,   K = 1 . 6 ,   r = \bar { 0 . 0 8 } ,$ , $r _ { f } = 0 . 1 1 ,   T = 0 . 3 3 3 3 ,$ , and $c = 0 . 0 4 3$ . The implied volatility can be calculated by trial and error. A volatility of 20% gives an option price of 0.0639; a volatility of 10% gives an option price of 0.0285; and so on. The implied volatility is 14.1%.

Put and call options on a currency are symmetrical in that a put option to sell one unit of currency A for currency B at strike price K is the same as a call option to buy K units of B with currency A at strike price $\bar { 1 } / K$ (see Problem 17.8).
<!-- page 401 -->

# Using Forward Exchange Rates

Because banks and other financial institutions trade forward contracts on foreign exchange rates actively, forward exchange rates are often used for valuing options.

From equation (5.9), the forward rate, $F _ { 0 } ,$ for a maturity T is given by

$$
F _ { 0 } = S _ { 0 } e ^ { ( r - r _ { f } ) T }
$$

This relationship allows equations (17.11) and (17.12) to be simplified to

$$
c = e ^ { - r T } [ F _ { 0 } N ( d _ { 1 } ) - K N ( d _ { 2 } ) ]\tag{ð17:13Þ}
$$

$$
p = e ^ { - r T } [ K N ( - d _ { 2 } ) - F _ { 0 } N ( - d _ { 1 } ) ]\tag{ð17:14Þ}
$$

where

$$
d_{1}=\frac{\ln(F_{0}/K)+\sigma^{2}T/2}{\sigma\sqrt{T}}
$$

 ffiffiffi  ffiffiffi

$$
d_{2}=\frac{\ln(F_{0}/K)-\sigma^{2}T/2}{\sigma\sqrt{T}}=d_{1}-\sigma\sqrt{T}
$$

Equations (17.13) and (17.14) are the same as equations (17.8) and (17.9). As we shall see in Chapter 18, a European option on the spot price of any asset can be valued in terms of the price of a forward or futures contract on the asset using equations (17.13) and (17.14). The maturity of the forward or futures contract must be the same as the maturity of the European option.

# 17.6 AMERICAN OPTIONS

As described in Chapter 13, binomial trees can be used to value American options on indices and currencies. As in the case of American options on a non-dividend-payingtp stock, the parameter determining the size of up movements, is set equal to , where $\sigma$ is the volatility and $\Delta t$ is the length of time steps. The parameter determiningtp the size of down movements, $d ,$ is set equal to or . For a non-dividendpaying stock, the probability of an up movement is

$$
p   =   \frac { a - d } { u - d }
$$

where $a = e ^ { r \Delta t }$ . For options on indices and currencies, the formula for $p$ is the same, but $a$ is defined differently. In the case of options on an index,

$$
a = e ^ { ( r - q ) \Delta t }
$$

t ð17:15Þ

where $q$ is the dividend yield on the index. In the case of options on a currency,

t ð17:16Þ

$$
a = e ^ { ( r - r _ { f } ) \Delta t }
$$

where $r _ { f }$ is the foreign risk-free rate. Example 13.1 in Section 13.11 shows how a two-step tree can be constructed to value an option on an index. Example 13.2 shows how a threestep tree can be constructed to value an option on a currency. Further examples of the use of binomial trees to value options on indices and currencies are given in Chapter 21.
<!-- page 402 -->

In some circumstances, it is optimal to exercise American currency and index options prior to maturity. Thus, American currency and index options are worth more than their European counterparts. In general, call options on high-interest currencies and put options on low-interest currencies are the most likely to be exercised prior to maturity. The reason is that a high-interest currency is expected to depreciate and a low-interest currency is expected to appreciate. Similarly, call options on indices with high-dividend yields and put options on indices with low-dividend yields are most likely to be exercised early.

# SUMMARY

The index options that trade on exchanges are settled in cash. On exercise of an index call option, the holder receives 100 times the amount by which the index exceeds the strike price. Similarly, on exercise of an index put option contract, the holder receives 100 times the amount by which the strike price exceeds the index. Index options can be used for portfolio insurance. If the value of the portfolio mirrors the index, it is appropriate to buy one put option contract for each $1 0 0 S _ { 0 }$ dollars in the portfolio, where $S _ { 0 }$ is the value $\mathrm { o f }$ the index. If the portfolio does not mirror the index, $\beta$ put option contracts should be purchased for each $1 0 0 S _ { 0 }$ dollars in the portfolio, where $\beta$ is the beta of the portfolio calculated using the capital asset pricing model. The strike price of the put options purchased should reflect the level of insurance required.

Most currency options are traded in the over-the-counter market. They can be used by corporate treasurers to hedge a foreign exchange exposure. For example, a US corporate treasurer who knows that the company will be receiving sterling at a certain time in the future can hedge by buying put options that mature at that time. Similarly, a US corporate treasurer who knows that the company will be paying sterling at a certain time in the future can hedge by buying call options that mature at that time. Currency options can also be used to create a range forward contract. This is a zero-cost contract that can be used to provide downside protection while giving up some of the upside for a company with a known foreign exchange exposure.

The Black–Scholes–Merton formula for valuing European options on a non-dividendpaying stock can be extended to cover European options on a stock paying a known dividend yield. The extension can be used to value European options on stock indices and currencies because:

1. A stock index is analogous to a stock paying a dividend yield. The dividend yield is the dividend yield on the stocks that make up the index.

2. A foreign currency is analogous to a stock paying a dividend yield. The foreign risk-free interest rate plays the role of the dividend yield.

Binomial trees can be used to value American options on stock indices and currencies.

# FURTHER READING

Biger, N., and J. C. Hull. ‘‘The Valuation of Currency Options,’’ Financial Management, 12 (Spring 1983): 24–28.
<!-- page 403 -->

Bodie, Z. ‘‘On the Risk of Stocks in the Long Run,’’ Financial Analysts Journal, 51, 3 (1995): 18–22.

Garman, M. B., and S. W. Kohlhagen. ‘‘Foreign Currency Option Values,’’ Journal of International Money and Finance, 2 (December 1983): 231–37.

Giddy, I. H., and G. Dufey. ‘‘Uses and Abuses of Currency Options,’’ Journal of Applied Corporate Finance, 8, 3 (1995): 49–57.

Grabbe, J. O. ‘‘The Pricing of Call and Put Options on Foreign Exchange,’’ Journal of International Money and Finance, 2 (December 1983): 239–53.

Merton, R. C. ‘‘Theory of Rational Option Pricing,’’ Bell Journal of Economics and Management Science, 4 (Spring 1973): 141–83.

# Practice Questions (Answers in Solutions Manual)

17.1. A portfolio is currently worth $10 million and has a beta of 1.0. An index is currently standing at 800. Explain how a put option on the index with a strike price of 700 can be used to provide portfolio insurance.

17.2. ‘‘Once we know how to value options on a stock paying a dividend yield, we know how to value options on stock indices and currencies.’’ Explain this statement.

17.3. A stock index is currently 300, the dividend yield on the index is 3% per annum, and the risk-free interest rate is 8% per annum. What is a lower bound for the price of a sixmonth European call option on the index when the strike price is 290?

17.4. A currency is currently worth $0.80 and has a volatility of 12%. The domestic and foreign risk-free interest rates are 6% and 8%, respectively. Use a two-step binomial tree to value (a) a European four-month call option with a strike price of 0.79 and (b) an American four-month call option with the same strike price.

17.5. Explain how corporations can use range forward contracts to hedge their foreign exchange risk when they are due to receive a certain amount of a foreign currency in the future.

17.6. Calculate the value of a three-month at-the-money European call option on a stock index when the index is at 250, the risk-free interest rate is 10% per annum, the volatility of the index is 18% per annum, and the dividend yield on the index is 3% per annum.

17.7. Calculate the value of an eight-month European put option on a currency with a strike price of 0.50. The current exchange rate is 0.52, the volatility of the exchange rate is 12%, the domestic risk-free interest rate is 4% per annum, and the foreign risk-free interest rate is 8% per annum.

17.8. Show that the formula in equation (17.12) for a put option to sell one unit of currency A for currency B at strike price K gives the same value as equation (17.11) for a call option to buy K units of currency B for currency A at strike price 1=K.

17.9. A foreign currency is currently worth $1.50. The domestic and foreign risk-free interest rates are 5% and 9%, respectively. Calculate a lower bound for the value of a six-month call option on the currency with a strike price of $1.40 if it is (a) European and (b) American.

17.10. Consider a stock index currently standing at 250. The dividend yield on the index is  
4% per annum, and the risk-free rate is 6% per annum. A three-month European call
<!-- page 404 -->

option on the index with a strike price of 245 is currently worth $10. What is the value of a three-month put option on the index with a strike price of 245?

17.11. An index currently stands at 696 and has a volatility of 30% per annum. The risk-free rate of interest is $7 \%$ per annum and the index provides a dividend yield of $4 \%$ per annum. Calculate the value of a three-month European put with an exercise price of 700.

17.12. Show that, if C is the price of an American call with exercise price K and maturity T on a stock paying a dividend yield of $\Gamma _ { q } ,$ and P is the price of an American put on the same stock with the same strike price and exercise date, then

$$
S _ { 0 } e ^ { - q T } - K < C - P < S _ { 0 } - K e ^ { - r T } ,
$$

where $S _ { 0 }$ is the stock price, r is the risk-free rate, and $r > 0 .$ .(Hint: To obtain the first half of the inequality, consider possible values of:

Portfolio A : a European call option plus an amount K invested at the risk-free rate Portfolio B : an American put option plus $e ^ { - q T }$ of stock with dividends being reinvested in the stock.

To obtain the second half of the inequality, consider possible values of:

Portfolio C : an American call option plus an amount $K e ^ { - r T }$ invested at the riskfree rate

Portfolio D : a European put option plus one stock with dividends being reinvested in the stock.)

17.13. Show that a European call option on a currency has the same price as the corresponding European put option on the currency when the forward price equals the strike price.

17.14. Would you expect the volatility of a stock index to be greater or less than the volatility of a typical stock? Explain your answer.

17.15. Does the cost of portfolio insurance increase or decrease as the beta of a portfolio increases? Explain your answer.

17.16. Suppose that a portfolio is worth $60 million and the S&P 500 is at 1,200. If the value of the portfolio mirrors the value of the index, what options should be purchased to provide protection against the value of the portfolio falling below $54 million in one year’s time?

17.17. Consider again the situation in Problem 17.16. Suppose that the portfolio has a beta of 2.0, the risk-free interest rate is 5% per annum, and the dividend yield on both the portfolio and the index is 3% per annum. What options should be purchased to provide protection against the value of the portfolio falling below $54 million in one year’s time?

17.18. An index currently stands at 1,500. European call and put options with a strike price of 1,400 and time to maturity of six months have market prices of 154.00 and 34.25, respectively. The six-month risk-free rate is 5%. What is the implied dividend yield?

17.19. A total return index tracks the return, including dividends, on a certain portfolio. Explain how you would value (a) forward contracts and (b) European options on the index.

17.20. What is the put–call parity relationship for European currency options?

17.21. Prove the results in equations (17.1), (17.2), and (17.3) using the portfolios indicated.

17.22. Can an option on the yen/euro exchange rate be created from two options, one on the dollar/euro exchange rate, and the other on the dollar/yen exchange rate? Explain your answer.
<!-- page 405 -->

# Further Questions

17.23. The Dow Jones Industrial Average on January 12, 2007, was 12,556 and the price of the March 126 call was $2.25. Use the DerivaGem software to calculate the implied volatility of this option. Assume the risk-free rate was 5.3% and the dividend yield was 3%. The option expires on March 20, 2007. Estimate the price of a March 126 put. What is the volatility implied by the price you estimate for this option? (Note that options are on the Dow Jones index divided by 100.)

17.24. A stock index currently stands at 300 and has a volatility of 20%. The risk-free interest rate is 8% and the dividend yield on the index is 3%. Use a three-step binomial tree to value a six-month put option on the index with a strike price of 300 if it is (a) European and (b) American?

17.25. Suppose that the spot price of the Canadian dollar is US $0.95 and that the Canadian dollar/US dollar exchange rate has a volatility of 8% per annum. The risk-free rates of interest in Canada and the United States are 4% and 5% per annum, respectively. Calculate the value of a European call option to buy one Canadian dollar for US $0.95 in nine months. Use put–call parity to calculate the price of a European put option to sell one Canadian dollar for US $0.95 in nine months. What is the price of a call option to buy US $0.95 with one Canadian dollar in nine months?

17.26. The spot price of an index is 1,000 and the risk-free rate is 4%. The prices of 3-month European call and put options when the strike price is 950 are 78 and 26. Estimate (a) the dividend yield and (b) the implied volatility.

17.27. Assume that the price of currency A expressed in terms of the price of currency B follows the process $d S = ( r _ { \mathrm { B } } - r _ { \mathrm { A } } ) S   d t + \sigma S   d z$ , where $r _ { \mathrm { A } }$ is the risk-free interest rate in currency A and $r _ { \mathrm { B } }$ is the risk-free interest rate in currency B. What is the process followed by the price of currency B expressed in terms of currency A?

17.28. The USD/euro exchange rate is 1.3000. The exchange rate volatility is 15%. A US company will receive 1 million euros in three months. The euro and USD risk-free rates are $5 \%$ and 4%, respectively. The company decides to use a range forward contract with the lower strike price equal to 1.2500.

(a) What should the higher strike price be to create a zero-cost contract?

(b) What position in calls and puts should the company take?

(c) Show that your answer to (a) does not depend on interest rates provided that the interest rate differential between the two currencies, $r - r _ { f } ,$ remains the same.

17.29. In Business Snapshot 17.1, what is the cost of a guarantee that the return on the fund will not be negative over the next 10 years?

17.30. The one-year forward price of the Mexican peso is $0.0750 pe MXN. The US risk-free rate is 1.25% and the Mexican risk-free rate is 4.5%. The exchange rate volatility is 13%. What are the values of one-year European and American put options with a strike price of 0.0800.
