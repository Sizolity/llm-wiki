<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 236-256 | Chapter 10. Mechanics of options markets -->

<!-- page 236 -->

# Mechanics of Options Markets

We introduced options in Chapter 1. This chapter explains how options markets are organized, what terminology is used, how the contracts are traded, how margin requirements are set, and so on. Later chapters will examine such topics as trading strategies involving options, the determination of option prices, and the ways in which portfolios of options can be hedged. This chapter is concerned primarily with stock options. It also presents some introductory material on currency options, index options, and futures options. More details concerning these instruments can be found in Chapters 17 and 18.

Options are fundamentally different from forward and futures contracts. An option gives the holder of the option the right to do something, but the holder does not have to exercise this right. By contrast, in a forward or futures contract, the two parties have committed themselves to some action. It costs a trader nothing (except for the margin/ collateral requirements) to enter into a forward or futures contract, whereas the purchase of an option requires an up-front payment.

When charts showing the gain or loss from options trading are produced, the usual practice is to ignore the time value of money, so that the profit is the final payoff minus the initial cost. This chapter follows this practice.

# 10.1 TYPES OF OPTIONS

As mentioned in Chapter 1, there are two types of options. A call option gives the holder of the option the right to buy an asset by a certain date for a certain price. A put option gives the holder the right to sell an asset by a certain date for a certain price. The date specified in the contract is known as the expiration date or the maturity date. The price specified in the contract is known as the exercise price or the strike price.

Options can be either American or European, a distinction that has nothing to do with geographical location. American options can be exercised at any time up to the expiration date, whereas European options can be exercised only on the expiration date itself. Most of the options that are traded on exchanges are American. However, European options are generally easier to analyze than American options, and some of the properties of an American option are frequently deduced from those of its European counterpart.
<!-- page 237 -->

Figure 10.1 Profit from buying a European call option on one share of a stock. Option price ¼ $5; strike price ¼ $100.

![](../images/3afd1464f6e5c891eea48ecb32d3506e2435392bf6480489052d4573361144a4.png)

# Call Options

Consider the situation of an investor who buys a European call option with a strike price of $100 to purchase 100 shares of a certain stock. Suppose that the current stock price is $98, the expiration date of the option is in 4 months, and the price of an option to purchase one share is $5. The initial investment is $500. Because the option is European, the investor can exercise only on the expiration date. If the stock price on this date is less than $100, the investor will clearly choose not to exercise. (There is no point in buying for $100 a share that has a market value of less than $100.) In these circumstances, the investor loses the whole of the initial investment of $500. If the stock price is above $100 on the expiration date, the option will be exercised. Suppose, for example, that the stock price is $115. By exercising the option, the investor is able to buy 100 shares for $100 per share. If the shares are sold immediately, the investor makes a gain of $15 per share, or $1,500, ignoring transaction costs. When the initial cost of the option is taken into account, the net profit to the investor is $1,000.

Figure 10.1 shows how the investor’s net profit or loss on an option to purchase one share varies with the final stock price in the example. For example, when the final stock price is $120, the profit from an option to purchase one share is $15. It is important to realize that an investor sometimes exercises an option and makes a loss overall. Suppose that, in the example, the stock price is $102 at the expiration of the option. The investor would exercise for a gain of $102 一 $100 ¼ $2 and realize a loss overall of $3 when the initial cost of the option is taken into account. It is tempting to argue that the investor should not exercise the option in these circumstances. However, not exercising would lead to a loss of $5, which is worse than the $3 loss when the investor exercises. In general, call options should always be exercised at the expiration date if the stock price is above the strike price.

# Put Options

Whereas the purchaser of a call option is hoping that the stock price will increase, the purchaser of a put option is hoping that it will decrease. Consider an investor who
<!-- page 238 -->

Figure 10.2 Profit from buying a European put option on one share of a stock. Option price ¼ $7; strike price = $70.

![](../images/f51312b39882e7201823066c7856652a1ed9a605d5fc87d7277cdc529879f1d3.png)

buys a European put option with a strike price of $70 to sell 100 shares of a certain stock. Suppose that the current stock price is $65, the expiration date of the option is in 3 months, and the price of an option to sell one share is $7. The initial investment is $700. Because the option is European, it will be exercised only if the stock price is below $70 on the expiration date. Suppose that the stock price is $55 on this date. The investor can buy 100 shares for $55 per share and, under the terms of the put option, sell the same shares for $70 to realize a gain of $15 per share, or $1,500. (Again, transaction costs are ignored.) When the $700 initial cost of the option is taken into account, the investor’s net profit is $800. There is no guarantee that the investor will make a gain. If the final stock price is above $70, the put option expires worthless, and the investor loses $700. Figure 10.2 shows the way in which the investor’s profit or loss on an option to sell one share varies with the terminal stock price in this example.

# Early Exercise

As mentioned earlier, exchange-traded stock options are usually American rather than European. This means that the investor in the foregoing examples would not have to wait until the expiration date before exercising the option. We will see later that there are some circumstances when it is optimal to exercise American options before the expiration date.

# 10.2 OPTION POSITIONS

There are two sides to every option contract. On one side is the investor who has taken the long position (i.e., has bought the option). On the other side is the investor who has taken a short position (i.e., has sold or written the option). The writer of an option receives cash up front, but has potential liabilities later. The writer’s profit or loss is the reverse of that for the purchaser of the option. Figures 10.3 and 10.4 show the variation of the profit or loss with the final stock price for writers of the options considered in Figures 10.1 and 10.2.
<!-- page 239 -->

Figure 10.3 Profit from writing a European call option on one share of a stock. Option price $\mathfrak { c } = \S \S ;$ strike price $\mathfrak { e } = \S 1 0 0 .$ .

![](../images/25f3168d6af37fc70c6c247810e8f3e99b5288cd9c5a1cb82b15afbc7ad4ed28.png)

There are four types of option positions:

1. A long position in a call option

2. A long position in a put option

3. A short position in a call option

4. A short position in a put option.

It is often useful to characterize a European option in terms of its payoff to the purchaser of the option. The initial cost of the option is then not included in the calculation. If K is the strike price and $S _ { T }$ is the final price of the underlying asset, the

Figure 10.4 Profit from writing a European put option on one share of a stock. Option price ¼ $7; strike price ¼ $70.

![](../images/90f2942fe98b1ab60ba9978cea5344d36fe9dad60cb91cf76be8100fa3331e77.png)
<!-- page 240 -->

Figure 10.5 Payoffs from positions in European options: (a) long call; (b) short call; (c) long put; (d) short put. Strike pric ${ \mathfrak { e } } = K ;$ ; price of asset at maturity $\iota = S _ { T }$ .

![](../images/fa0ba8257572e76780d9959878cf898ee58bbeb7db0ac9014aad4595a4a824ba.png)

![](../images/2147c62f9971777d166a0de9159bdb89b0f605ce46546932a4376b7d1d71821e.png)

![](../images/9fc489d96140b1fe6ee67c986b3ed850cbd0c99b8cb3c7618d0929604dd4b4cd.png)

![](../images/ad42dd78818e26ac7147b7fac1c3d14498273f0f9bd5932b10bd0ba226598ac6.png)

payoff from a long position in a European call option is

$$
\operatorname* { m a x } ( S _ { T } - K ,   0 )
$$

This reflects the fact that the option will be exercised if $S _ { T } > K$ and will not be exercised if $S _ { T } \leqslant K$ . The payoff to the holder of a short position in the European call option is

$$
- \max(S_T - K, 0) = \min(K - S_T, 0)
$$

The payoff to the holder of a long position in a European put option is

$$
\operatorname* { m a x } ( K - S _ { T } ,   0 )
$$

and the payoff from a short position in a European put option is

$$
- \max(K - S_{T}, 0) = \min(S_{T} - K, 0)
$$

Figure 10.5 illustrates these payoffs.

# 10.3 UNDERLYING ASSETS

This section provides a first look at how options on stocks, currencies, stock indices, and futures are traded on exchanges.
<!-- page 241 -->

# Stock Options

Most trading in stock options is on exchanges. In the United States, the exchanges include the Chicago Board Options Exchange (www.cboe.com), NYSE Euronext (www.euronext.com), which acquired the American Stock Exchange in 2008, the International Securities Exchange (www.iseoptions.com), and the Boston Options Exchange (www.bostonoptions.com). Options trade on several thousand different stocks. One contract gives the holder the right to buy or sell 100 shares at the specified strike price. This contract size is convenient because the shares themselves are normally traded in lots of 100.

# Foreign Currency Options

Most currency options trading is now in the over-the-counter market, but there is some exchange trading. Exchanges trading foreign currency options in the United States include NASDAQ OMX (www.nasdaqtrader.com), which acquired the Philadelphia Stock Exchange in 2008. This exchange offers European-style contracts on a variety of different currencies. One contract is to buy or sell 10,000 units of a foreign currency (1,000,000 units in the case of the Japanese yen) for US dollars. Foreign currency options contracts are discussed further in Chapter 17.

# Index Options

Many different index options currently trade throughout the world in both the over-the-counter market and the exchange-traded market. The most popular exchange-traded contracts in the United States are those on the S&P 500 Index (SPX), the S&P 100 Index (OEX), the Nasdaq-100 Index (NDX), and the Dow Jones Industrial Index (DJX). All of these trade on the Chicago Board Options Exchange. Most of the contracts are European. An exception is the OEX contract on the S&P 100, which is American. One contract is usually to buy or sell 100 times the index at the specified strike price. Settlement is always in cash, rather than by delivering the portfolio underlying the index. Consider, for example, one call contract on an index with a strike price of 980. If it is exercised when the value of the index is 992, the writer of the contract pays the holder ð992 一 980) × 100 ¼ $1,200. Index options are discussed further in Chapter 17.

# Futures Options

When an exchange trades a particular futures contract, it often also trades American options on that contract. The life of a futures option normally ends a short period of time before the expiration of trading in the underlying futures contract. When a call option is exercised, the holder’s gain equals the excess of the futures price over the strike price. When a put option is exercised, the holder’s gain equals the excess of the strike price over the futures price. Futures options contracts are discussed further in Chapter 18.

# 10.4 SPECIFICATION OF STOCK OPTIONS

In the rest of this chapter, we will focus on stock options. As already mentioned, a standard exchange-traded stock option in the United States is an American-style option
<!-- page 242 -->

contract to buy or sell 100 shares of the stock. Details of the contract (the expiration date, the strike price, what happens when dividends are declared, how large a position investors can hold, and so on) are specified by the exchange.

# Expiration Dates

One of the items used to describe a stock option is the month in which the expiration date occurs. Thus, a January call trading on IBM is a call option on IBM with an expiration date in January. The precise expiration date is the Saturday immediately following the third Friday of the expiration month. The last day on which options trade is the third Friday of the expiration month. An investor with a long position in an option normally has until 4:30 p.m. Central Time on that Friday to instruct a broker to exercise the option. The broker then has until 10:59 p.m. the next day to complete the paperwork notifying the exchange that exercise is to take place.

Stock options in the United States are on a January, February, or March cycle. The January cycle consists of the months of January, April, July, and October. The February cycle consists of the months of February, May, August, and November. The March cycle consists of the months of March, June, September, and December. If the expiration date for the current month has not yet been reached, options trade with expiration dates in the current month, the following month, and the next two months in the cycle. If the expiration date of the current month has passed, options trade with expiration dates in the next month, the next-but-one month, and the next two months of the expiration cycle. For example, IBM is on a January cycle. At the beginning of January, options are traded with expiration dates in January, February, April, and July; at the end of January, they are traded with expiration dates in February, March, April, and July; at the beginning of May, they are traded with expiration dates in May, June, July, and October; and so on. When one option reaches expiration, trading in another is started. Longer-term options, known as LEAPS (long-term equity anticipation securities), also trade on many stocks in the United States. These have expiration dates up to 39 months into the future. The expiration dates for LEAPS on stocks are always in January.

# Strike Prices

The exchange normally chooses the strike prices at which options can be written so that they are spaced $2.50, $5, or $10 apart. Typically the spacing is $2.50 when the stock price is between $5 and $25, $5 when the stock price is between $25 and $200, and $10 for stock prices above $200. As will be explained shortly, stock splits and stock dividends can lead to nonstandard strike prices.

When a new expiration date is introduced, the two or three strike prices closest to the current stock price are usually selected by the exchange. If the stock price moves outside the range defined by the highest and lowest strike price, trading is usually introduced in an option with a new strike price. To illustrate these rules, suppose that the stock price is $84 when trading begins in the October options. Call and put options would probably first be offered with strike prices of $80, $85, and $90. If the stock price rose above $90, it is likely that a strike price of $95 would be offered; if it fell below $80, it is likely that a strike price of $75 would be offered; and so on.
<!-- page 243 -->

# Terminology

For any given asset at any given time, many different option contracts may be trading. Suppose there are four expiration dates and five strike prices for options on a particular stock. If call and put options trade with every expiration date and every strike price, there are a total of 40 different contracts. All options of the same type (calls or puts) on a stock are referred to as an option class. For example, IBM calls are one class, whereas IBM puts are another class. An option series consists of all the options of a given class with the same expiration date and strike price. In other words, it refers to a particular contract that is traded. For example, IBM 200 October 2014 calls would constitute an option series.

Options are referred to as in the money, at the money, or out of the money. If S is the stock price and K is the strike price, a call option is in the money when $S > K ,$ , at the money when $S = K$ , and out of the money when $S < K .$ A put option is in the money when $S < K ,$ , at the money when $S = K ,$ and out of the money when $S > K .$ Clearly, an option will be exercised only when it is in the money. In the absence of transaction costs, an in-the-money option will always be exercised on the expiration date if it has not been exercised previously.1

The intrinsic value of an option is defined as the value it would have if there were no time to maturity, so that the exercise decision had to be made immediately. For a call option, the intrinsic value is therefore max $( S - K ,$ 0Þ. For a put option, it is max $( K - S ,   0 )$ . An in-the-money American option must be worth at least as much as its intrinsic value because the holder has the right to exercise it immediately. Often it is optimal for the holder of an in-the-money American option to wait rather than exercise immediately. The option is then said to have time value. The total value of an option can be thought of as the sum of its intrinsic value and its time value.

# FLEX Options

The Chicago Board Options Exchange offers FLEX (short for flexible) options on equities and equity indices. These are options where the traders agree to nonstandard terms. These nonstandard terms can involve a strike price or an expiration date that is different from what is usually offered by the exchange. They can also involve the option being European rather than American. FLEX options are an attempt by option exchanges to regain business from the over-the-counter markets. The exchange specifies a minimum size (e.g., 100 contracts) for FLEX option trades.

# Other Nonstandard Products

In addition to flex options, the CBOE trades a number of other nonstandard products. Examples are:

1. Options on exchange-traded funds.2

2. Weeklys. These are options that are created on a Thursday and expire on Friday of the following week.
<!-- page 244 -->

3. Binary options. These are options that provide a fixed payoff of $100 if the strike price is reached. For example, a binary call with a strike price of $50 provides a payoff of $100 if the price of the underlying stock exceeds $50 on the expiry date; a binary put with a strike price of $50 provides a payoff of $100 if the price of the stock is below $50 on the expiry date. Binary options are discussed further in Chapter 26.

4. Credit event binary options (CEBOs). These are options that provide a fixed payoff if a particular company (known as the reference entity) suffers a ‘‘credit event’’ by the maturity date. Credit events are defined as bankruptcy, failure to pay interest or principal on debt, and a restructuring of debt. Maturity dates are in December of a particular year and payoffs, if any, are made on the maturity date. A CEBO is a type of credit default swap (see Section 7.12 for an introduction to credit default swaps and Chapter 25 for more details).

5. DOOM options. These are deep-out-of-the-money put options. Because they have a low strike price, they cost very little. They provide a payoff only if the price of the underlying asset plunges. DOOM options provide the same sort of protection as credit default swaps.

# Dividends and Stock Splits

The early over-the-counter options were dividend protected. If a company declared a cash dividend, the strike price for options on the company’s stock was reduced on the ex-dividend day by the amount of the dividend. Exchange-traded options are not usually adjusted for cash dividends. In other words, when a cash dividend occurs, there are no adjustments to the terms of the option contract. An exception is sometimes made for large cash dividends (see Business Snapshot 10.1).

Exchange-traded options are adjusted for stock splits. A stock split occurs when the existing shares are ‘‘split’’ into more shares. For example, in a 3-for-1 stock split, three new shares are issued to replace each existing share. Because a stock split does not change the assets or the earning ability of a company, we should not expect it to have any effect on the wealth of the company’s shareholders. All else being equal, the 3-for-1 stock split should cause the stock price to go down to one-third of its previous value. In general, an n-for-m stock split should cause the stock price to go down to m=n of its previous value. The terms of option contracts are adjusted to reflect expected changes in a stock price arising from a stock split. After an n-for-m stock split, the strike price is reduced to m=n of its previous value, and the number of shares covered by one contract is increased to n=m of its previous value. If the stock price declines in the way expected, the positions of both the writer and the purchaser of a contract remain unchanged.

# Example 10.1

Consider a call option to buy 100 shares of a company for $30 per share. Suppose the company makes a 2-for-1 stock split. The terms of the option contract are then changed so that it gives the holder the right to purchase 200 shares for $15 per share.

Stock options are adjusted for stock dividends. A stock dividend involves a company issuing more shares to its existing shareholders. For example, a 20% stock dividend means that investors receive one new share for each five already owned. A stock dividend, like a stock split, has no effect on either the assets or the earning power of
<!-- page 245 -->

# Business Snapshot 10.1 Gucci Group’s Large Dividend

When there is a large cash dividend (typically one that is more than 10% of the stock price), a committee of the Options Clearing Corporation (OCC) at the Chicago Board Options Exchange can decide to adjust the terms of options traded on the exchange.

On May 28, 2003, Gucci Group NV (GUC) declared a cash dividend of 13.50 euros (approximately $15.88) per common share and this was approved at the annual shareholders’ meeting on July 16, 2003. The dividend was about 16% of the share price at the time it was declared. In this case, the OCC committee decided to adjust the terms of options. The result was that the holder of a call contract paid 100 times the strike price on exercise and received $1,588 of cash in addition to 100 shares; the holder of a put contract received 100 times the strike price on exercise and delivered $1,588 of cash in addition to 100 shares. These adjustments had the effect of reducing the strike price by $15.88.

Adjustments for large dividends are not always made. For example, Deutsche Terminbo«rse chose not to adjust the terms of options traded on that exchange when Daimler-Benz surprised the market on March 10, 1998, with a dividend equal to about 12% of its stock price.

a company. The stock price can be expected to go down as a result of a stock dividend. The 20% stock dividend referred to is essentially the same as a 6-for-5 stock split. All else being equal, it should cause the stock price to decline to 5/6 of its previous value. The terms of an option are adjusted to reflect the expected price decline arising from a stock dividend in the same way as they are for that arising from a stock split.

# Example 10.2

Consider a put option to sell 100 shares of a company for $15 per share. Suppose the company declares a 25% stock dividend. This is equivalent to a 5-for-4 stock split. The terms of the option contract are changed so that it gives the holder the right to sell 125 shares for $12.

Adjustments are also made for rights issues. The basic procedure is to calculate the theoretical price of the rights and then to reduce the strike price by this amount.

# Position Limits and Exercise Limits

The Chicago Board Options Exchange often specifies a position limit for option contracts. This defines the maximum number of option contracts that an investor can hold on one side of the market. For this purpose, long calls and short puts are considered to be on the same side of the market. Also considered to be on the same side are short calls and long puts. The exercise limit usually equals the position limit. It defines the maximum number of contracts that can be exercised by any individual (or group of individuals acting together) in any period of five consecutive business days. Options on the largest and most frequently traded stocks have positions limits of 250,000 contracts. Smaller capitalization stocks have position limits of 200,000, 75,000, 50,000, or 25,000 contracts.

Position limits and exercise limits are designed to prevent the market from being unduly influenced by the activities of an individual investor or group of investors. However, whether the limits are really necessary is a controversial issue.
<!-- page 246 -->

# 10.5 TRADING

Traditionally, exchanges have had to provide a large open area for individuals to meet and trade options. This has changed. Most derivatives exchanges are fully electronic, so traders do not have to physically meet. The International Securities Exchange (www.iseoptions.com) launched the first all-electronic options market for equities in the United States in May 2000. Over 95% of the orders at the Chicago Board Options Exchange are handled electronically. The remainder are mostly large or complex institutional orders that require the skills of traders.

# Market Makers

Most options exchanges use market makers to facilitate trading. A market maker for a certain option is an individual who, when asked to do so, will quote both a bid and an offer price on the option. The bid is the price at which the market maker is prepared to buy, and the offer or asked is the price at which the market maker is prepared to sell. At the time the bid and offer prices are quoted, the market maker does not know whether the trader who asked for the quotes wants to buy or sell the option. The offer is always higher than the bid, and the amount by which the offer exceeds the bid is referred to as the bid–offer spread. The exchange sets upper limits for the bid–offer spread. For example, it might specify that the spread be no more than $0.25 for options priced at less than $0.50, $0.50 for options priced between $0.50 and $10, $0.75 for options priced between $10 and $20, and $1 for options priced over $20.

The existence of the market maker ensures that buy and sell orders can always be executed at some price without any delays. Market makers therefore add liquidity to the market. The market makers themselves make their profits from the bid–offer spread. They use methods such as those that will be discussed in Chapter 19 to hedge their risks.

# Offsetting Orders

An investor who has purchased options can close out the position by issuing an offsetting order to sell the same number of options. Similarly, an investor who has written options can close out the position by issuing an offsetting order to buy the same number of options. (In this respect options markets are similar to futures markets.) If, when an option contract is traded, neither investor is closing an existing position, the open interest increases by one contract. If one investor is closing an existing position and the other is not, the open interest stays the same. If both investors are closing existing positions, the open interest goes down by one contract.

# 10.6 COMMISSIONS

The types of orders that can be placed with a broker for options trading are similar to those for futures trading (see Section 2.8). A market order is executed immediately, a limit order specifies the least favorable price at which the order can be executed, and so on.

For a retail investor, commissions vary significantly from broker to broker. Discount brokers generally charge lower commissions than full-service brokers. The actual
<!-- page 247 -->

Table 10.1 Sample commission schedule for a discount broker.

<table><tr><td>Dollar amount of trade</td><td>Commission</td></tr><tr><td>&lt; $2,500 $2,500 to $10,000 $\scriptstyle &gt;   \S 1 0 , 0 0 0$</td><td>$\S 2 0 \pm 2 \%$ of dollar amount $\S 4 5 \pm 1 \%$ of dollar amount $\S 120   +   0.25\%$ of dollar amount</td></tr><tr><td>contract.</td><td> Maximumcommissionis$30percontractforthefirstfivecontractsplus $20 per contract for each additional contract. Minimum commission is $30 per contract for the first contract plus $2 per contract for each additional</td></tr></table>

amount charged is often calculated as a fixed cost plus a proportion of the dollar amount of the trade. Table 10.1 shows the sort of schedule that might be offered by a discount broker. Using this schedule, the purchase of eight contracts when the option price is $3 would cost $\S 2 0 + ( 0 . 0 2 \times \S 2 { , } 4 0 0 ) = \S 6 8$ in commissions.

If an option position is closed out by entering into an offsetting trade, the commission must be paid again. If the option is exercised, the commission is the same as it would be if the investor placed an order to buy or sell the underlying stock.

Consider an investor who buys one call contract with a strike price of $50 when the stock price is $49. We suppose the option price is $4.50, so that the cost of the contract is $450. Under the schedule in Table 10.1, the purchase or sale of one contract always costs $30 (both the maximum and minimum commission is $30 for the first contract). Suppose that the stock price rises and the option is exercised when the stock reaches $60. Assuming that the investor pays 0.75% commission to exercise the option and a further 0.75% commission to sell the stock, there is an additional cost of

$$
2 \times 0 . 0 0 7 5 \times \mathbb { S } 6 0 \times 1 0 0 = \mathbb { S } 9 0
$$

The total commission paid is therefore $120, and the net profit to the investor is

$$
\S 1 { , } 0 0 0 - \S 4 5 0 - \S 1 2 0 = \S 4 3 0
$$

Note that selling the option for $10 instead of exercising it would save the investor $60 in commissions. (The commission payable when an option is sold is only $30 in our example.) As this example indicates, the commission system can push retail investors in the direction of selling options rather than exercising them.

A hidden cost in option trading (and in stock trading) is the market maker’s bid–offer spread. Suppose that, in the example just considered, the bid price was $4.00 and the offer price was $4.50 at the time the option was purchased. We can reasonably assume that a ‘‘fair’’ price for the option is halfway between the bid and the offer price, or $4.25. The cost to the buyer and to the seller of the market maker system is the difference between the fair price and the price paid. This is $0.25 per option, or $25 per contract.

# 10.7 MARGIN REQUIREMENTS

When shares are purchased in the United States, an investor can borrow up to 50% of the price from the broker. This is known as buying on margin. If the share price declines
<!-- page 248 -->

so that the loan is substantially more than 50% of the stock’s current value, there is a ‘‘margin call’’, where the broker requests that cash be deposited by the investor. If the margin call is not met, the broker sells the stock.

When call and put options with maturities less than 9 months are purchased, the option price must be paid in full. Investors are not allowed to buy these options on margin because options already contain substantial leverage and buying on margin would raise this leverage to an unacceptable level. For options with maturities greater than 9 months investors can buy on margin, borrowing up to 25% of the option value.

A trader who writes options is required to maintain funds in a margin account. Both the trader’s broker and the exchange want to be satisfied that the trader will not default if the option is exercised. The amount of margin required depends on the trader’s position.

# Writing Naked Options

A naked option is an option that is not combined with an offsetting position in the underlying stock. The initial and maintenance margin required by the CBOE for a written naked call option is the greater of the following two calculations:

1. A total of 100% of the proceeds of the sale plus 20% of the underlying share price less the amount, if any, by which the option is out of the money

2. A total of 100% of the option proceeds plus 10% of the underlying share price.

For a written naked put option, it is the greater of

1. A total of 100% of the proceeds of the sale plus 20% of the underlying share price less the amount, if any, by which the option is out of the money

2. A total of 100% of the option proceeds plus 10% of the exercise price.

The 20% in the preceding calculations is replaced by 15% for options on a broadly based stock index because a stock index is usually less volatile than the price of an individual stock.

# Example 10.3

An investor writes four naked call option contracts on a stock. The option price is $5, the strike price is $40, and the stock price is $38. Because the option is $2 out of the money, the first calculation gives

$$
400 \times (5 + 0.2 \times 38 - 2) = \$4,240
$$

The second calculation gives

$$
4 0 0 \times ( 5 + 0 . 1 \times 3 8 ) = \S 3 , 5 2 0
$$

The initial margin requirement is therefore $4,240. Note that, if the option had been a put, it would be $2 in the money and the margin requirement would be

$$
4 0 0 \times ( 5 + 0 . 2 \times 3 8 ) = \S 5 { , } 0 4 0
$$

In both cases, the proceeds of the sale can be used to form part of the margin account.
<!-- page 249 -->

A calculation similar to the initial margin calculation (but with the current market price of the contract replacing the proceeds of sale) is repeated every day. Funds can be withdrawn from the margin account when the calculation indicates that the margin required is less than the current balance in the margin account. When the calculation indicates that a greater margin is required, a margin call will be made.

# Other Rules

In Chapter 12, we will examine option trading strategies such as covered calls, protective puts, spreads, combinations, straddles, and strangles. The CBOE has special rules for determining the margin requirements when these trading strategies are used. These are described in the CBOE Margin Manual, which is available on the CBOE website (www.cboe. com).

As an example of the rules, consider an investor who writes a covered call. This is a written call option when the shares that might have to be delivered are already owned. Covered calls are far less risky than naked calls, because the worst that can happen is that the investor is required to sell shares already owned at below their market value. No margin is required on the written option. However, the investor can borrow an amount equal to 0:5 minðS; KÞ, rather than the usual 0:5S, on the stock position.

# 10.8 THE OPTIONS CLEARING CORPORATION

The Options Clearing Corporation (OCC) performs much the same function for options markets as the clearing house does for futures markets (see Chapter 2). It guarantees that options writers will fulfill their obligations under the terms of options contracts and keeps a record of all long and short positions. The OCC has a number of members, and all option trades must be cleared through a member. If a broker is not itself a member of an exchange’s OCC, it must arrange to clear its trades with a member. Members are required to have a certain minimum amount of capital and to contribute to a special fund that can be used if any member defaults on an option obligation.

The funds used to purchase an option must be deposited with the OCC by the morning of the business day following the trade. The writer of the option maintains a margin account with a broker, as described earlier.3 The broker maintains a margin account with the OCC member that clears its trades. The OCC member in turn maintains a margin account with the OCC.

# Exercising an Option

When an investor instructs a broker to exercise an option, the broker notifies the OCC member that clears its trades. This member then places an exercise order with the OCC. The OCC randomly selects a member with an outstanding short position in the same option. The member, using a procedure established in advance, selects a particular investor who has written the option. If the option is a call, this investor is required to sell stock at the strike price. If it is a put, the investor is required to buy stock at the
<!-- page 250 -->

strike price. The investor is said to be assigned. The buy/sell transaction takes place on the third business day following the exercise order. When an option is exercised, the open interest goes down by one.

At the expiration of the option, all in-the-money options should be exercised unless the transaction costs are so high as to wipe out the payoff from the option. Some brokers will automatically exercise options for a client at expiration when it is in their client’s interest to do so. Many exchanges also have rules for exercising options that are in the money at expiration.

# 10.9 REGULATION

Options markets are regulated in a number of different ways. Both the exchange and Options Clearing Corporations have rules governing the behavior of traders. In addition, there are both federal and state regulatory authorities. In general, options markets have demonstrated a willingness to regulate themselves. There have been no major scandals or defaults by OCC members. Investors can have a high level of confidence in the way the market is run.

The Securities and Exchange Commission is responsible for regulating options markets in stocks, stock indices, currencies, and bonds at the federal level. The Commodity Futures Trading Commission is responsible for regulating markets for options on futures. The major options markets are in the states of Illinois and New York. These states actively enforce their own laws on unacceptable trading practices.

# 10.10 TAXATION

Determining the tax implications of option trading strategies can be tricky, and an investor who is in doubt about this should consult a tax specialist. In the United States, the general rule is that (unless the taxpayer is a professional trader) gains and losses from the trading of stock options are taxed as capital gains or losses. The way that capital gains and losses are taxed in the United States was discussed in Section 2.10. For both the holder and the writer of a stock option, a gain or loss is recognized when (a) the option expires unexercised or (b) the option position is closed out. If the option is exercised, the gain or loss from the option is rolled into the position taken in the stock and recognized when the stock position is closed out. For example, when a call option is exercised, the party with a long position is deemed to have purchased the stock at the strike price plus the call price. This is then used as a basis for calculating this party’s gain or loss when the stock is eventually sold. Similarly, the party with the short call position is deemed to have sold the stock at the strike price plus the call price. When a put option is exercised, the seller of the option is deemed to have bought the stock for the strike price less the original put price and the purchaser of the option is deemed to have sold the stock for the strike price less the original put price.

# Wash Sale Rule

One tax consideration in option trading in the United States is the wash sale rule. To understand this rule, imagine an investor who buys a stock when the price is $60 and
<!-- page 251 -->

# Business Snapshot 10.2 Tax Planning Using Options

As a simple example of a possible tax planning strategy using options, suppose that Country A has a tax regime where the tax is low on interest and dividends and high on capital gains, while Country B has a tax regime where tax is high on interest and dividends and low on capital gains. It is advantageous for a company to receive the income from a security in Country A and the capital gain, if there is one, in Country B. The company would like to keep capital losses in Country A, where they can be used to offset capital gains on other items. All of this can be accomplished by arranging for a subsidiary company in Country A to have legal ownership of the security and for a subsidiary company in Country B to buy a call option on the security from the company in Country A, with the strike price of the option equal to the current value of the security. During the life of the option, income from the security is earned in Country A. If the security price rises sharply, the option will be exercised and the capital gain will be realized in Country B. If it falls sharply, the option will not be exercised and the capital loss will be realized in Country A.

plans to keep it for the long term. If the stock price drops to $40, the investor might be tempted to sell the stock and then immediately repurchase it, so that the $20 loss is realized for tax purposes. To prevent this practice, the tax authorities have ruled that when the repurchase is within 30 days of the sale (i.e., between 30 days before the sale and 30 days after the sale), any loss on the sale is not deductible. The disallowance also applies where, within the 61-day period, the taxpayer enters into an option or similar contract to acquire the stock. Thus, selling a stock at a loss and buying a call option within a 30-day period will lead to the loss being disallowed.

# Constructive Sales

Prior to 1997, if a United States taxpayer shorted a security while holding a long position in a substantially identical security, no gain or loss was recognized until the short position was closed out. This means that short positions could be used to defer recognition of a gain for tax purposes. The situation was changed by the Tax Relief Act of 1997. An appreciated property is now treated as ‘‘constructively sold’’ when the owner does one of the following:

1. Enters into a short sale of the same or substantially identical property

2. Enters into a futures or forward contract to deliver the same or substantially identical property

3. Enters into one or more positions that eliminate substantially all of the loss and opportunity for gain.

It should be noted that transactions reducing only the risk of loss or only the opportunity for gain should not result in constructive sales. Therefore an investor holding a long position in a stock can buy in-the-money put options on the stock without triggering a constructive sale.

Tax practitioners sometimes use options to minimize tax costs or maximize tax benefits (see Business Snapshot 10.2). Tax authorities in many jurisdictions have proposed legislation designed to combat the use of derivatives for tax purposes. Before
<!-- page 252 -->

entering into any tax-motivated transaction, a corporate treasurer or private individual should explore in detail how the structure could be unwound in the event of legislative change and how costly this process could be.

# 10.11 WARRANTS, EMPLOYEE STOCK OPTIONS, AND CONVERTIBLES

Warrants are options issued by a financial institution or nonfinancial corporation. For example, a financial institution might issue put warrants on one million ounces of gold and then proceed to create a market for the warrants. To exercise the warrant, the holder would contact the financial institution. A common use of warrants by a nonfinancial corporation is at the time of a bond issue. The corporation issues call warrants on its own stock and then attaches them to the bond issue to make it more attractive to investors.

Employee stock options are call options issued to employees by their company to motivate them to act in the best interests of the company’s shareholders (see Chapter 16). They are usually at the money at the time of issue. They are now a cost on the income statement of the company in most countries.

Convertible bonds, often referred to as convertibles, are bonds issued by a company that can be converted into equity at certain times using a predetermined exchange ratio. They are therefore bonds with an embedded call option on the company’s stock.

One feature of warrants, employee stock options, and convertibles is that a predetermined number of options are issued. By contrast, the number of options on a particular stock that trade on the CBOE or another exchange is not predetermined. As people take positions in a particular option series, the number of options outstanding increases; as people close out positions, it declines. Warrants issued by a company on its own stock, employee stock options, and convertibles are different from exchange-traded options in another important way. When these instruments are exercised, the company issues more shares of its own stock and sells them to the option holder for the strike price. The exercise of the instruments therefore leads to an increase in the number of shares of the company’s stock that are outstanding. By contrast, when an exchange-traded call option is exercised, the party with the short position buys in the market shares that have already been issued and sells them to the party with the long position for the strike price. The company whose stock underlies the option is not involved in any way.

# 10.12 OVER-THE-COUNTER OPTIONS MARKETS

Most of this chapter has focused on exchange-traded options markets. The over-the-counter market for options has become increasingly important since the early 1980s and is now larger than the exchange-traded market. As explained in Chapter 1, the main participants in over-the-counter markets are financial institutions, corporate treasurers, and fund managers. There is a wide range of assets underlying the options. Over-the-counter options on foreign exchange and interest rates are particularly popular. The chief potential disadvantage of the over-the-counter market is that the option writer may default. This means that the purchaser is subject to some credit risk. In an attempt to overcome this disadvantage, market participants (and regulators) often require counterparties to post collateral. This was discussed in Section 2.5.
<!-- page 253 -->

The instruments traded in the over-the-counter market are often structured by financial institutions to meet the precise needs of their clients. Sometimes this involves choosing exercise dates, strike prices, and contract sizes that are different from those offered by an exchange. In other cases the structure of the option is different from standard calls and puts. The option is then referred to as an exotic option. Chapter 26 describes a number of different types of exotic options.

# SUMMARY

There are two types of options: calls and puts. A call option gives the holder the right to buy the underlying asset for a certain price by a certain date. A put option gives the holder the right to sell the underlying asset by a certain date for a certain price. There are four possible positions in options markets: a long position in a call, a short position in a call, a long position in a put, and a short position in a put. Taking a short position in an option is known as writing it. Options are currently traded on stocks, stock indices, foreign currencies, futures contracts, and other assets.

An exchange must specify the terms of the option contracts it trades. In particular, it must specify the size of the contract, the precise expiration time, and the strike price. In the United States one stock option contract gives the holder the right to buy or sell 100 shares. The expiration of a stock option contract is 10:59 p.m. Central Time on the Saturday immediately following the third Friday of the expiration month. Options with several different expiration months trade at any given time. Strike prices are at $2 12, $5, or $10 intervals, depending on the stock price. The strike price is generally fairly close to the stock price when trading in an option begins.

The terms of a stock option are not normally adjusted for cash dividends. However, they are adjusted for stock dividends, stock splits, and rights issues. The aim of the adjustment is to keep the positions of both the writer and the buyer of a contract unchanged.

Most option exchanges use market makers. A market maker is an individual who is prepared to quote both a bid price (at which he or she is prepared to buy) and an offer price (at which he or she is prepared to sell). Market makers improve the liquidity of the market and ensure that there is never any delay in executing market orders. They themselves make a profit from the difference between their bid and offer prices (known as their bid–offer spread). The exchange has rules specifying upper limits for the bid–offer spread.

Writers of options have potential liabilities and are required to maintain a margin account with their brokers. If it is not a member of the Options Clearing Corporation, the broker will maintain a margin account with a firm that is a member. This firm will in turn maintain a margin account with the Options Clearing Corporation. The Options Clearing Corporation is responsible for keeping a record of all outstanding contracts, handling exercise orders, and so on.

Not all options are traded on exchanges. Many options are traded in the over-the-counter (OTC) market. An advantage of over-the-counter options is that they can be tailored by a financial institution to meet the particular needs of a corporate treasurer or fund manager.
<!-- page 254 -->

# FURTHER READING

Chicago Board Options Exchange. Characteristics and Risks of Standardized Options. Available online at www.optionsclearing.com/about/publications/character-risks.jsp. First published 1994; last updated 2012.

Chicago Board Options Exchange. Margin Manual. Available online at www.cboe.com/LearnCenter/workbench/pdfs/MarginManual2000.pdf. 2000.

# Practice Questions (Answers in Solutions Manual)

10.1. An investor buys a European put on a share for $3. The stock price is $42 and the strike price is $40. Under what circumstances does the investor make a profit? Under what circumstances will the option be exercised? Draw a diagram showing the variation of the investor’s profit with the stock price at the maturity of the option.

10.2. An investor sells a European call on a share for $4. The stock price is $47 and the strike price is $50. Under what circumstances does the investor make a profit? Under what circumstances will the option be exercised? Draw a diagram showing the variation of the investor’s profit with the stock price at the maturity of the option.

10.3. An investor sells a European call option with strike price of K and maturity T and buys a put with the same strike price and maturity. Describe the investor’s position.

10.4. Explain why margin accounts are required when clients write options but not when they buy options.

10.5. A stock option is on a February, May, August, and November cycle. What options trade on (a) April 1 and (b) May 30?

10.6. A company declares a 2-for-1 stock split. Explain how the terms change for a call option with a strike price of $60.

10.7. ‘‘Employee stock options issued by a company are different from regular exchangetraded call options on the company’s stock because they can affect the capital structure of the company.’’ Explain this statement.

10.8. A corporate treasurer is designing a hedging program involving foreign currency options. What are the pros and cons of using (a) NASDAQ OMX and (b) the over-the-counter market for trading?

10.9. Suppose that a European call option to buy a share for $100.00 costs $5.00 and is held until maturity. Under what circumstances will the holder of the option make a profit? Under what circumstances will the option be exercised? Draw a diagram illustrating how the profit from a long position in the option depends on the stock price at maturity of the option.

10.10. Suppose that a European put option to sell a share for $60 costs $8 and is held until maturity. Under what circumstances will the seller of the option (the party with the short position) make a profit? Under what circumstances will the option be exercised? Draw a diagram illustrating how the profit from a short position in the option depends on the stock price at maturity of the option.
<!-- page 255 -->

10.11. Describe the terminal value of the following portfolio: a newly entered-into long forward contract on an asset and a long position in a European put option on the asset with the same maturity as the forward contract and a strike price that is equal to the forward price of the asset at the time the portfolio is set up. Show that the European put option has the same value as a European call option with the same strike price and maturity.

10.12. A trader buys a call option with a strike price of $45 and a put option with a strike price of $40. Both options have the same maturity. The call costs $3 and the put costs $4. Draw a diagram showing the variation of the trader’s profit with the asset price.

10.13. Explain why an American option is always worth at least as much as a European option on the same asset with the same strike price and exercise date.

10.14. Explain why an American option is always worth at least as much as its intrinsic value.

10.15. Explain carefully the difference between writing a put option and buying a call option.

10.16. The treasurer of a corporation is trying to choose between options and forward contracts to hedge the corporation’s foreign exchange risk. Discuss the advantages and disadvantages of each.

10.17. Consider an exchange-traded call option contract to buy 500 shares with a strike price of $40 and maturity in 4 months. Explain how the terms of the option contract change when there is: (a) a 10% stock dividend; (b) a 10% cash dividend; and (c) a 4-for-1 stock split.

10.18. ‘‘If most of the call options on a stock are in the money, it is likely that the stock price has risen rapidly in the last few months.’’ Discuss this statement.

10.19. What is the effect of an unexpected cash dividend on (a) a call option price and (b) a put option price?

10.20. Options on General Motors stock are on a March, June, September, and December cycle. What options trade on (a) March 1, (b) June 30, and (c) August 5?

10.21. Explain why the market maker’s bid–offer spread represents a real cost to options investors.

10.22. A United States investor writes five naked call option contracts. The option price is $3.50, the strike price is $60.00, and the stock price is $57.00. What is the initial margin requirement?

# Further Questions

10.23. Calculate the intrinsic value and time value from the mid market (average of bid and offer) prices the September 2013 call options in Table 1.2. Do the same for the September 2013 put options in Table 1.3. Assume in each case that the current mid market stock price is $871.30.

10.24. A trader has a put option contract to sell 100 shares of a stock for a strike price of $60. What is the effect on the terms of the contract of

(a) A $2 dividend being declared

(b) A $2 dividend being paid

(c) A 5-for-2 stock split

(d) A 5% stock dividend being paid.
<!-- page 256 -->

10.25. A trader writes 5 naked put option contracts with each contract being on 100 shares. The option price is $10, the time to maturity is 6 months, and the strike price is $64.

(a) What is the margin requirement if the stock price is $58?

(b) How would the answer to (a) change if the rules for index options applied?

(c) How would the answer to (a) change if the stock price were $70?

(d) How would the answer to (a) change if the trader is buying instead of selling the options?

10.26. The price of a stock is $40. The price of a 1-year European put option on the stock with a strike price of $30 is quoted as $7 and the price of a 1-year European call option on the stock with a strike price of $50 is quoted as $5. Suppose that an investor buys 100 shares, shorts 100 call options, and buys 100 put options. Draw a diagram illustrating how the investor’s profit or loss varies with the stock price over the next year. How does your answer change if the investor buys 100 shares, shorts 200 call options, and buys 200 put options?

10.27. ‘‘If a company does not do better than its competitors but the stock market goes up, executives do very well from their stock options. This makes no sense.’’ Discuss this viewpoint. Can you think of alternatives to the usual employee stock option plan that take the viewpoint into account.

10.28. Use DerivaGem to calculate the value of an American put option on a non-dividendpaying stock when the stock price is $30, the strike price is $32, the risk-free rate is 5%, the volatility is 30%, and the time to maturity is 1.5 years. (Choose ‘‘Binomial American’’ for the ‘‘option type’’ and 50 time steps.)

(a) What is the option’s intrinsic value?

(b) What is the option’s time value?

(c) What would a time value of zero indicate? What is the value of an option with zero time value?

(d) Using a trial and error approach, calculate how low the stock price would have to be for the time value of the option to be zero.

10.29. On July 20, 2004, Microsoft surprised the market by announcing a $3 dividend. The exdividend date was November 17, 2004, and the payment date was December 2, 2004. Its stock price at the time was about $28. It also changed the terms of its employee stock options so that each exercise price was adjusted downward to

$$
\mathrm { P r e d i v i d e n d ~ e x e r c i s e ~ p r i c e } \times { \frac { \mathrm { C l o s i n g ~ p r i c e } - \mathrm { \tt S 3 . 0 0 } } { \mathrm { C l o s i n g ~ p r i c e } } }
$$

The number of shares covered by each stock option outstanding was adjusted upward to

$$
\mathrm { N u m b e r ~ o f ~ s h a r e s ~ p r e d i v i d e n d } \times \frac { \mathrm { C l o s i n g ~ p r i c e } } { \mathrm { C l o s i n g ~ p r i c e } - \mathrm { S 3 . 0 0 } }
$$

‘‘Closing Price’’ means the official NASDAQ closing price of a share of Microsoft common stock on the last trading day before the ex-dividend date. Evaluate this adjustment. Compare it with the system used by exchanges to adjust for extraordinary dividends (see Business Snapshot 10.1).
