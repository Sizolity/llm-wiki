<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 47-71 | Chapter 2. Mechanics of futures markets | engine: OXR API -->

<!-- page 47 -->

![](../images/c0113ed1a9c513107b8b3cee.png)

# Mechanics of Futures Markets

In Chapter 1 we explained that both futures and forward contracts are agreements to buy or sell an asset at a future time for a certain price. A futures contract is traded on an exchange, and the contract terms are standardized by that exchange. A forward contract is traded in the over-the-counter market and can be customized if necessary.
This chapter covers the details of how futures markets work. We examine issues such as the specification of contracts, the operation of margin accounts, the organization of exchanges, the regulation of markets, the way in which quotes are made, and the treatment of futures transactions for accounting and tax purposes. We explain how some of the ideas pioneered by futures exchanges are now being adopted by over-the-counter markets.

# 2.1 BACKGROUND

As we saw in Chapter 1, futures contracts are now traded actively all over the world. The Chicago Board of Trade, the Chicago Mercantile Exchange, and the New York Mercantile Exchange have merged to form the CME Group (www.cmegroup.com). Other large exchanges include the InterContinental Exchange (www.theice.com) which is acquiring NYSE Euronext (www.euronext.com), Eurex (www.eurexchange.com), BM&F BOVESPA (www.bmfbovespa.com.br), and the Tokyo Financial Exchange (www.tfx.co.jp). A table at the end of this book provides a more complete list of exchanges.

We examine how a futures contract comes into existence by considering the corn futures contract traded by the CME Group. On June 5 a trader in New York might call a broker with instructions to buy 5,000 bushels of corn for delivery in September of the same year. The broker would immediately issue instructions to a trader to buy (i.e., take a long position in) one September corn contract. (Each corn contract is for the delivery of exactly 5,000 bushels.) At about the same time, another trader in Kansas might instruct a broker to sell 5,000 bushels of corn for September delivery. This broker would then issue instructions to sell (i.e., take a short position in) one corn contract. A price would be determined and the deal would be done. Under the traditional open outcry system, floor traders representing each party would physically meet to determine the price. With electronic trading, a computer would match the traders.

<!-- page 48 -->

# Business Snapshot 2.1 The Unanticipated Delivery of a Futures Contract

This story (which may well be apocryphal) was told to the author of this book a long time ago by a senior executive of a financial institution. It concerns a new employee of the financial institution who had not previously worked in the financial sector. One of the clients of the financial institution regularly entered into a long futures contract on live cattle for hedging purposes and issued instructions to close out the position on the last day of trading. (Live cattle futures contracts are traded by the CME Group and each contract is on 40,000 pounds of cattle.) The new employee was given responsibility for handling the account.

When the time came to close out a contract the employee noted that the client was long one contract and instructed a trader at the exchange to buy (not sell) one contract. The result of this mistake was that the financial institution ended up with a long position in two live cattle futures contracts. By the time the mistake was spotted trading in the contract had ceased.

The financial institution (not the client) was responsible for the mistake. As a result, it started to look into the details of the delivery arrangements for live cattle futures contracts—something it had never done before. Under the terms of the contract, cattle could be delivered by the party with the short position to a number of different locations in the United States during the delivery month. Because it was long, the financial institution could do nothing but wait for a party with a short position to issue a notice of intention to deliver to the exchange and for the exchange to assign that notice to the financial institution.

It eventually received a notice from the exchange and found that it would receive live cattle at a location 2,000 miles away the following Tuesday. The new employee was sent to the location to handle things. It turned out that the location had a cattle auction every Tuesday. The party with the short position that was making delivery bought cattle at the auction and then immediately delivered them. Unfortunately the cattle could not be resold until the next cattle auction the following Tuesday. The employee was therefore faced with the problem of making arrangements for the cattle to be housed and fed for a week. This was a great start to a first job in the financial sector!

The trader in New York who agreed to buy has a long futures position in one contract; the trader in Kansas who agreed to sell has a short futures position in one contract. The price agreed to is the current futures price for September corn, say 600 cents per bushel. This price, like any other price, is determined by the laws of supply and demand. If, at a particular time, more traders wish to sell rather than buy September corn, the price will go down. New buyers then enter the market so that a balance between buyers and sellers is maintained. If more traders wish to buy rather than sell September corn, the price goes up. New sellers then enter the market and a balance between buyers and sellers is maintained.

# Closing Out Positions

The vast majority of futures contracts do not lead to delivery. The reason is that most traders choose to close out their positions prior to the delivery period specified in the

<!-- page 49 -->

contract. Closing out a position means entering into the opposite trade to the original one. For example, the New York trader who bought a September corn futures contract on June 5 can close out the position by selling (i.e., shorting) one September corn futures contract on, say, July 20. The Kansas trader who sold (i.e., shorted) a September contract on June 5 can close out the position by buying one September contract on, say, August 25. In each case, the trader’s total gain or loss is determined by the change in the futures price between June 5 and the day when the contract is closed out.

Delivery is so unusual that traders sometimes forget how the delivery process works (see Business Snapshot 2.1). Nevertheless, we will review delivery procedures later in this chapter. This is because it is the possibility of final delivery that ties the futures price to the spot price.$^{1}$

# 2.2 SPECIFICATION OF A FUTURES CONTRACT

When developing a new contract, the exchange must specify in some detail the exact nature of the agreement between the two parties. In particular, it must specify the asset, the contract size (exactly how much of the asset will be delivered under one contract), where delivery can be made, and when delivery can be made.

Sometimes alternatives are specified for the grade of the asset that will be delivered or for the delivery locations. As a general rule, it is the party with the short position (the party that has agreed to sell the asset) that chooses what will happen when alternatives are specified by the exchange.$^{2}$ When the party with the short position is ready to deliver, it files a notice of intention to deliver with the exchange. This notice indicates any selections it has made with respect to the grade of asset that will be delivered and the delivery location.

# The Asset

When the asset is a commodity, there may be quite a variation in the quality of what is available in the marketplace. When the asset is specified, it is therefore important that the exchange stipulate the grade or grades of the commodity that are acceptable. The IntercontinentalExchange (ICE) has specified the asset in its orange juice futures contract as frozen concentrates that are US Grade A with Brix value of not less than 62.5 degrees.

For some commodities a range of grades can be delivered, but the price received depends on the grade chosen. For example, in the CME Group's corn futures contract, the standard grade is "No. 2 Yellow," but substitutions are allowed with the price being adjusted in a way established by the exchange. No. 1 Yellow is deliverable for 1.5 cents per bushel more than No. 2 Yellow. No. 3 Yellow is deliverable for 1.5 cents per bushel less than No. 2 Yellow.

The financial assets in futures contracts are generally well defined and unambiguous. For example, there is no need to specify the grade of a Japanese yen. However, there are

[^9]: $^{1}$ As mentioned in Chapter 1, the spot price is the price for almost immediate delivery.

[^10]: $^{2}$ There are exceptions. As pointed out by J. E. Newsome, G. H. F. Wang, M. E. Boyd, and M. J. Fuller in “Contract Modifications and the Basic Behavior of Live Cattle Futures,” Journal of Futures Markets, 24, 6 (2004), 557–90, the CME gave the buyer some delivery options in live cattle futures in 1995.

<!-- page 50 -->

some interesting features of the Treasury bond and Treasury note futures contracts traded on the Chicago Board of Trade. The underlying asset in the Treasury bond contract is any US Treasury bond that has a maturity between 15 and 25 years. In the Treasury note futures contract, the underlying asset is any Treasury note with a maturity of between 6.5 and 10 years. In both cases, the exchange has a formula for adjusting the price received according to the coupon and maturity date of the bond delivered. This is discussed in Chapter 6.

# The Contract Size

The contract size specifies the amount of the asset that has to be delivered under one contract. This is an important decision for the exchange. If the contract size is too large, many investors who wish to hedge relatively small exposures or who wish to take relatively small speculative positions will be unable to use the exchange. On the other hand, if the contract size is too small, trading may be expensive as there is a cost associated with each contract traded.

The correct size for a contract clearly depends on the likely user. Whereas the value of what is delivered under a futures contract on an agricultural product might be $10,000 to $20,000, it is much higher for some financial futures. For example, under the Treasury bond futures contract traded by the CME Group, instruments with a face value of $100,000 are delivered.

In some cases exchanges have introduced “mini” contracts to attract smaller investors. For example, the CME Group’s Mini Nasdaq 100 contract is on 20 times the Nasdaq 100 index, whereas the regular contract is on 100 times the index. (We will cover futures on indices more fully in Chapter 3.)

# Delivery Arrangements

The place where delivery will be made must be specified by the exchange. This is particularly important for commodities that involve significant transportation costs. In the case of the ICE frozen concentrate orange juice contract, delivery is to exchange-licensed warehouses in Florida, New Jersey, or Delaware.

When alternative delivery locations are specified, the price received by the party with the short position is sometimes adjusted according to the location chosen by that party. The price tends to be higher for delivery locations that are relatively far from the main sources of the commodity.

# Delivery Months

A futures contract is referred to by its delivery month. The exchange must specify the precise period during the month when delivery can be made. For many futures contracts, the delivery period is the whole month.

The delivery months vary from contract to contract and are chosen by the exchange to meet the needs of market participants. For example, corn futures traded by the CME Group have delivery months of March, May, July, September, and December. At any given time, contracts trade for the closest delivery month and a number of subsequent delivery months. The exchange specifies when trading in a particular month's contract will begin. The exchange also specifies the last day on which trading can take place for a

<!-- page 51 -->

given contract. Trading generally ceases a few days before the last day on which delivery can be made.

# Price Quotes

The exchange defines how prices will be quoted. For example, in the US crude oil futures contract, prices are quoted in dollars and cents. Treasury bond and Treasury note futures prices are quoted in dollars and thirty-seconds of a dollar.

# Price Limits and Position Limits

For most contracts, daily price movement limits are specified by the exchange. If in a day the price moves down from the previous day's close by an amount equal to the daily price limit, the contract is said to be limit down. If it moves up by the limit, it is said to be limit up. A limit move is a move in either direction equal to the daily price limit. Normally, trading ceases for the day once the contract is limit up or limit down. However, in some instances the exchange has the authority to step in and change the limits.

The purpose of daily price limits is to prevent large price movements from occurring because of speculative excesses. However, limits can become an artificial barrier to trading when the price of the underlying commodity is advancing or declining rapidly. Whether price limits are, on balance, good for futures markets is controversial.

Position limits are the maximum number of contracts that a speculator may hold. The purpose of these limits is to prevent speculators from exercising undue influence on the market.

# 2.3 CONVERGENCE OF FUTURES PRICE TO SPOT PRICE

As the delivery period for a futures contract is approached, the futures price converges to the spot price of the underlying asset. When the delivery period is reached, the futures price equals—or is very close to—the spot price.

To see why this is so, we first suppose that the futures price is above the spot price during the delivery period. Traders then have a clear arbitrage opportunity:

1. Sell (i.e., short) a futures contract

2. Buy the asset

3. Make delivery.

These steps are certain to lead to a profit equal to the amount by which the futures price exceeds the spot price. As traders exploit this arbitrage opportunity, the futures price will fall. Suppose next that the futures price is below the spot price during the delivery period. Companies interested in acquiring the asset will find it attractive to enter into a long futures contract and then wait for delivery to be made. As they do so, the futures price will tend to rise.

The result is that the futures price is very close to the spot price during the delivery period. Figure 2.1 illustrates the convergence of the futures price to the spot price. In Figure 2.1a the futures price is above the spot price prior to the delivery period. In

<!-- page 52 -->

*Figure 2.1 Relationship between futures price and spot price as the delivery period is approached: (a) Futures price above spot price; (b) futures price below spot price.*

![](../images/0784236ecc997797177405a1.png)

*Figure 2.1b the futures price is below the spot price prior to the delivery period. The circumstances under which these two patterns are observed are discussed in Chapter 5.*

# 2.4 THE OPERATION OF MARGIN ACCOUNTS

If two investors get in touch with each other directly and agree to trade an asset in the future for a certain price, there are obvious risks. One of the investors may regret the deal and try to back out. Alternatively, the investor simply may not have the financial resources to honor the agreement. One of the key roles of the exchange is to organize trading so that contract defaults are avoided. This is where margin accounts come in.

# Daily Settlement

To illustrate how margin accounts work, we consider an investor who contacts his or her broker to buy two December gold futures contracts on the COMEX division of the New York Mercantile Exchange (NYMEX), which is part of the CME Group. We suppose that the current futures price is $1,450 per ounce. Because the contract size is 100 ounces, the investor has contracted to buy a total of 200 ounces at this price. The broker will require the investor to deposit funds in a margin account. The amount that must be deposited at the time the contract is entered into is known as the initial margin. We suppose this is $6,000 per contract, or $12,000 in total. At the end of each trading day, the margin account is adjusted to reflect the investor’s gain or loss. This practice is referred to as daily settlement or marking to market.

Suppose, for example, that by the end of the first day the futures price has dropped by $9 from $1,450 to $1,441. The investor has a loss of $1,800 (= 200 × $9), because the 200 ounces of December gold, which the investor contracted to buy at $1,450, can now be sold for only $1,441. The balance in the margin account would therefore be reduced by $1,800 to $10,200. Similarly, if the price of December gold rose to $1,459 by the end of

<!-- page 53 -->

the first day, the balance in the margin account would be increased by $1,800 to $13,800. A trade is first settled at the close of the day on which it takes place. It is then settled at the close of trading on each subsequent day.

Note that daily settlement is not merely an arrangement between broker and client. When there is a decrease in the futures price so that the margin account of an investor with a long position is reduced by $1,800, the investor's broker has to pay the exchange clearing house $1,800 and this money is passed on to the broker of an investor with a short position. Similarly, when there is an increase in the futures price, brokers for parties with short positions pay money to the exchange clearing house and brokers for parties with long positions receive money from the exchange clearing house. Later we will examine in more detail the mechanism by which this happens.

The investor is entitled to withdraw any balance in the margin account in excess of the initial margin. To ensure that the balance in the margin account never becomes negative a maintenance margin, which is somewhat lower than the initial margin, is set. If the balance in the margin account falls below the maintenance margin, the investor receives a margin call and is expected to top up the margin account to the initial margin level by the end of the next day. The extra funds deposited are known as a variation margin. If the investor does not provide the variation margin, the broker closes out the position. In the case of the investor considered earlier, closing out the position would involve neutralizing the existing contract by selling 200 ounces of gold for delivery in December.

*Table 2.1 Operation of margin account for a long position in two gold futures contracts. The initial margin is $6,000 per contract, or $12,000 in total; the maintenance margin is $4,500 per contract, or $9,000 in total. The contract is entered into on Day 1 at $1,450 and closed out on Day 16 at $1,426.90.*

<table><tr><td>Day</td><td>Trade price ($)</td><td>Settlement price ($)</td><td>Daily gain ($)</td><td>Cumulative gain ($)</td><td>Margin account balance ($)</td><td>Margin call ($)</td></tr><tr><td>1</td><td>1,450.00</td><td></td><td></td><td></td><td>12,000</td><td></td></tr><tr><td>1</td><td></td><td>1,441.00</td><td>-1,800</td><td>-1,800</td><td>10,200</td><td></td></tr><tr><td>2</td><td></td><td>1,438.30</td><td>-540</td><td>-2,340</td><td>9,660</td><td></td></tr><tr><td>3</td><td></td><td>1,444.60</td><td>1,260</td><td>-1,080</td><td>10,920</td><td></td></tr><tr><td>4</td><td></td><td>1,441.30</td><td>-660</td><td>-1,740</td><td>10,260</td><td></td></tr><tr><td>5</td><td></td><td>1,440.10</td><td>-240</td><td>-1,980</td><td>10,020</td><td></td></tr><tr><td>6</td><td></td><td>1,436.20</td><td>-780</td><td>-2,760</td><td>9,240</td><td></td></tr><tr><td>7</td><td></td><td>1,429.90</td><td>-1,260</td><td>-4,020</td><td>7,980</td><td>4,020</td></tr><tr><td>8</td><td></td><td>1,430.80</td><td>180</td><td>-3,840</td><td>12,180</td><td></td></tr><tr><td>9</td><td></td><td>1,425.40</td><td>-1,080</td><td>-4,920</td><td>11,100</td><td></td></tr><tr><td>10</td><td></td><td>1,428.10</td><td>540</td><td>-4,380</td><td>11,640</td><td></td></tr><tr><td>11</td><td></td><td>1,411.00</td><td>-3,420</td><td>-7,800</td><td>8,220</td><td>3,780</td></tr><tr><td>12</td><td></td><td>1,411.00</td><td>0</td><td>-7,800</td><td>12,000</td><td></td></tr><tr><td>13</td><td></td><td>1,414.30</td><td>660</td><td>-7,140</td><td>12,660</td><td></td></tr><tr><td>14</td><td></td><td>1,416.10</td><td>360</td><td>-6,780</td><td>13,020</td><td></td></tr><tr><td>15</td><td></td><td>1,423.00</td><td>1,380</td><td>-5,400</td><td>14,400</td><td></td></tr><tr><td>16</td><td>1,426.90</td><td></td><td>780</td><td>-4,620</td><td>15,180</td><td></td></tr></table>

<!-- page 54 -->

Table 2.1 illustrates the operation of the margin account for one possible sequence of futures prices in the case of the investor considered earlier. The maintenance margin is assumed to be \$4,500 per contract, or \$9,000 in total. On Day 7, the balance in the margin account falls \$1,020 below the maintenance margin level. This drop triggers a margin call from the broker for an additional \$4,020 to bring the account balance up to the initial margin level of \$12,000. It is assumed that the investor provides this margin by the close of trading on Day 8. On Day 11, the balance in the margin account again falls below the maintenance margin level, and a margin call for \$3,780 is sent out. The investor provides this margin by the close of trading on Day 12. On Day 16, the investor decides to close out the position by selling two contracts. The futures price on that day is \$1,226.90, and the investor has a cumulative loss of \$4,620. Note that the investor has excess margin on Days 8, 13, 14, and 15. It is assumed that the excess is not withdrawn.

# Further Details

Most brokers pay investors interest on the balance in a margin account. The balance in the account does not, therefore, represent a true cost, provided that the interest rate is competitive with what could be earned elsewhere. To satisfy the initial margin requirements, but not subsequent margin calls, an investor can usually deposit securities with the broker. Treasury bills are usually accepted in lieu of cash at about 90% of their face value. Shares are also sometimes accepted in lieu of cash, but at about 50% of their market value.

Whereas a forward contract is settled at the end of its life, a futures contract is, as we have seen, settled daily. At the end of each day, the investor's gain (loss) is added to (subtracted from) the margin account, bringing the value of the contract back to zero. A futures contract is in effect closed out and rewritten at a new price each day.

Minimum levels for the initial and maintenance margin are set by the exchange clearing house. Individual brokers may require greater margins from their clients than the minimum levels specified by the exchange clearing house. Minimum margin levels are determined by the variability of the price of the underlying asset and are revised when necessary. The higher the variability, the higher the margin levels. The maintenance margin is usually about 75% of the initial margin.

Margin requirements may depend on the objectives of the trader. A bona fide hedger, such as a company that produces the commodity on which the futures contract is written, is often subject to lower margin requirements than a speculator. The reason is that there is deemed to be less risk of default. Day trades and spread transactions often give rise to lower margin requirements than do hedge transactions. In a day trade the trader announces to the broker an intent to close out the position in the same day. In a spread transaction the trader simultaneously buys (i.e., takes a long position in) a contract on an asset for one maturity month and sells (i.e., takes a short position in) a contract on the same asset for another maturity month.

Note that margin requirements are the same on short futures positions as they are on long futures positions. It is just as easy to take a short futures position as it is to take a long one. The spot market does not have this symmetry. Taking a long position in the spot market involves buying the asset for immediate delivery and presents no problems. Taking a short position involves selling an asset that you do not own. This is a more complex transaction that may or may not be possible in a particular market. It is discussed further in Chapter 5.

<!-- page 55 -->

# The Clearing House and Its Members

A clearing house acts as an intermediary in futures transactions. It guarantees the performance of the parties to each transaction. The clearing house has a number of members. Brokers who are not members themselves must channel their business through a member and post margin with the member. The main task of the clearing house is to keep track of all the transactions that take place during a day, so that it can calculate the net position of each of its members.

The clearing house member is required to provide initial margin (sometimes referred to as clearing margin) reflecting the total number of contracts that are being cleared. There is no maintenance margin applicable to the clearing house member. Each day the transactions being handled by the clearing house member are settled through the clearing house. If in total the transactions have lost money, the member is required to provide variation margin to the exchange clearing house; if there has been a gain on the transactions, the member receives variation margin from the clearing house.

In determining initial margin, the number of contracts outstanding is usually calculated on a net basis. This means that short positions the clearing house member is handling for clients are offset against long positions. Suppose, for example, that the clearing house member has two clients: one with a long position in 20 contracts, the other with a short position in 15 contracts. The initial margin would be calculated on the basis of 5 contracts. Clearing house members are required to contribute to a guaranty fund. This may be used by the clearing house in the event that a member fails to provide variation margin when required to do so, and there are losses when the member's positions are closed out.

# Credit Risk

The whole purpose of the margining system is to ensure that funds are available to pay traders when they make a profit. Overall the system has been very successful. Traders entering into contracts at major exchanges have always had their contracts honored. Futures markets were tested on October 19, 1987, when the S&P 500 index declined by over 20% and traders with long positions in S&P 500 futures found they had negative margin balances. Traders who did not meet margin calls were closed out but still owed their brokers money. Some did not pay and as a result some brokers went bankrupt because, without their clients’ money, they were unable to meet margin calls on contracts they entered into on behalf of their clients. However, the clearing houses had sufficient funds to ensure that everyone who had a short futures position on the S&P 500 got paid off.

# 2.5 OTC MARKETS

Over-the-counter (OTC) markets, introduced in Chapter 1, are markets where companies agree to derivatives transactions without involving an exchange. Credit risk has traditionally been a feature of OTC derivatives markets. Consider two companies, A and B, that have entered into a number of derivatives transactions. If A defaults when the net value of the outstanding transactions to B is positive, a loss is likely to be taken by B. Similarly, if B defaults when the net value of outstanding transactions to A is

<!-- page 56 -->

positive, a loss is likely to be taken by company A. In an attempt to reduce credit risk, the OTC market has borrowed some ideas from exchange-traded markets. We now discuss this.

# Central Counterparties

We briefly mentioned CCPs in Section 1.2. These are clearing houses for standard OTC transactions that perform much the same role as exchange clearing houses. Members of the CCP, similarly to members of an exchange clearing house, have to provide both initial margin and daily variation margin. Like members of an exchange clearing house, they are also required to contribute to a guaranty fund.

Once an OTC derivative transaction has been agreed between two parties A and B, it can be presented to a CCP. Assuming the CCP accepts the transaction, it becomes the counterparty to both A and B. (This is similar to the way the clearing house for a futures exchange becomes the counterparty to the two sides of a futures trade.) For example, if the transaction is a forward contract where A has agreed to buy an asset from B in one year for a certain price, the clearing house agrees to

1. Buy the asset from B in one year for the agreed price, and

2. Sell the asset to A in one year for the agreed price.

It takes on the credit risk of both A and B.

All members of the CCP are required to provide initial margin to the CCP. Transactions are valued daily and there are daily variation margin payments to or from the member. If an OTC market participant is not itself a member of a CCP, it can arrange to clear its trades through a CCP member. It will then have to provide margin to the CCP. Its relationship with the CCP member is similar to the relationship between a broker and a futures exchange clearing house member.

Following the credit crisis that started in 2007, regulators have become more concerned about systemic risk (see Business Snapshot 1.2). One result of this, mentioned in Section 1.2, has been legislation requiring that most standard OTC transactions between financial institutions be handled by CCPs.

# Bilateral Clearing

Those OTC transactions that are not cleared through CCPs are cleared bilaterally. In the bilaterally-cleared OTC market, two companies A and B usually enter into a master agreement covering all their trades.$^{3}$ This agreement often includes an annex, referred to as the credit support annex or CSA, requiring A or B, or both, to provide collateral. The collateral is similar to the margin required by exchange clearing houses or CCPs from their members.

Collateral agreements in CSAs usually require transactions to be valued each day. A simple two-way agreement between companies A and B might work as follows. If, from one day to the next, the transactions between A and B increase in value to A by X (and therefore decrease in value to B by X), B is required to provide collateral worth X to A. If the reverse happens and the transactions increase in value to B by X (and decrease in value to A by X), A is required to provide collateral worth X to B. (To use the

[^12]: $^{3}$ The most common such agreement is an International Swaps and Derivatives Association (ISDA) Master Agreement.

<!-- page 57 -->

# Business Snapshot 2.2 Long-Term Capital Management's Big Loss

Long-Term Capital Management (LTCM), a hedge fund formed in the mid-1990s, always collateralized its bilaterally cleared transactions. The hedge fund’s investment strategy was known as convergence arbitrage. A very simple example of what it might do is the following. It would find two bonds, X and Y, issued by the same company that promised the same payoffs, with X being less liquid (i.e., less actively traded) than Y. The market places a value on liquidity. As a result the price of X would be less than the price of Y. LTCM would buy X, short Y, and wait, expecting the prices of the two bonds to converge at some future time.

When interest rates increased, the company expected both bonds to move down in price by about the same amount, so that the collateral it paid on bond X would be about the same as the collateral it received on bond Y. Similarly, when interest rates decreased, LTCM expected both bonds to move up in price by about the same amount, so that the collateral it received on bond X would be about the same as the collateral it paid on bond Y. It therefore expected that there would be no significant outflow of funds as a result of its collateralization agreements.

In August 1998, Russia defaulted on its debt and this led to what is termed a “flight to quality” in capital markets. One result was that investors valued liquid instruments more highly than usual and the spreads between the prices of the liquid and illiquid instruments in LTCM’s portfolio increased dramatically. The prices of the bonds LTCM had bought went down and the prices of those it had shorted increased. It was required to post collateral on both. The company experienced difficulties because it was highly leveraged. Positions had to be closed out and LTCM lost about $4 billion. If the company had been less highly leveraged, it would probably have been able to survive the flight to quality and could have waited for the prices of the liquid and illiquid bonds to move back closer to each other.

terminology of exchange-traded markets, X is the variation margin provided.) Collateral agreements and the way counterparty credit risk is assessed for bilaterally cleared transactions is discussed further in Chapter 24.

It has traditionally been relatively rare for a CSA to require initial margin. This is changing. New regulations introduced in 2012 require both initial margin and variation margin to be provided for bilaterally cleared transactions between financial institutions.$^{4}$ The initial margin will typically be segregated from other funds and posted with a third party.

Collateral significantly reduces credit risk in the bilaterally cleared OTC market (and will do so even more when the new rules requiring initial margin for transactions between financial institutions come into force). Collateral agreements were used by hedge fund Long-Term Capital Management (LTCM) for its bilaterally cleared derivatives 1990s. The agreements allowed LTCM to be highly levered. They did provide credit protection, but as described in Business Snapshot 2.2, the high leverage left the hedge fund exposed to other risks.

[^7]: $^{4}$ For both this regulation and the regulation requiring standard transactions between financial institutions to be cleared through CCPs, “financial institutions” include banks, insurance companies, pension funds, and hedge funds. Transactions with non-financial institutions and some foreign exchange transactions are exempt from the regulations.

<!-- page 58 -->

*Figure 2.2 (a) The traditional way in which OTC markets have operated: a series of bilateral agreements between market participants; (b) how OTC markets would operate with a single central counterparty (CCP) acting as a clearing house.*

![](../images/f062ec6d57d94750a774df42.png)

*Figure 2.2 illustrates the way bilateral and central clearing work. (It makes the simplifying assumption that there are only eight market participants and one CCP). Under bilateral clearing there are many different agreements between market participants, as indicated in Figure 2.2a. If all OTC contracts were cleared through a single CCP, we would move to the situation shown in Figure 2.2b. In practice, because not all OTC transactions are routed through CCPs and there is more than one CCP, the market has elements of both Figure 2.2a and Figure 2.2b.$^{5}$*

# Futures Trades vs. OTC Trades

Regardless of how transactions are cleared, initial margin when provided in the form of cash usually earns interest. The daily variation margin provided by clearing house members for futures contracts does not earn interest. This is because the variation margin constitutes the daily settlement. Transactions in the OTC market, whether cleared through CCPs or cleared bilaterally, are usually not settled daily. For this reason, the daily variation margin that is provided by the member of a CCP or, as a result of a CSA, earns interest when it is in the form of cash.

Securities can be often be used to satisfy margin/collateral requirements.$^{6}$ The market value of the securities is reduced by a certain amount to determine their value for margin purposes. This reduction is known as a haircut.

# 2.6 MARKET QUOTES

Futures quotes are available from exchanges and several online sources. Table 2.2 is constructed from quotes provided by the CME Group for a number of different commodities at about noon on May 14, 2013. Similar quotes for index, currency, and interest rate futures are given in Chapters 3, 5, and 6, respectively.

The asset underlying the futures contract, the contract size, and the way the price is

[^9]: $^{5}$ The impact of CCPs on credit risk depends on the number of CCPs and proportions of all trades that are cleared through them. See D. Duffie and H. Zhu, “Does a Central Clearing Counterparty Reduce Counterparty Risk,” Review of Asset Pricing Studies, 1 (2011): 74–95.

[^10]: $^{6}$ As already mentioned, the variation margin for futures contracts must be provided in the form of cash.

<!-- page 59 -->

*Table 2.2 Futures quotes for a selection of CME Group contracts on commodities on May 14, 2013.*

<table><tr><td></td><td>Open</td><td>High</td><td>Low</td><td>Prior settlement</td><td>Last trade</td><td>Change</td><td>Volume</td></tr><tr><td colspan="8">Gold 100 oz, $ per oz</td></tr><tr><td>June 2013</td><td>1429.5</td><td>1444.9</td><td>1419.7</td><td>1434.3</td><td>1425.3</td><td>-9.0</td><td>147,943</td></tr><tr><td>Aug. 2013</td><td>1431.5</td><td>1446.0</td><td>1421.3</td><td>1435.6</td><td>1426.7</td><td>-8.9</td><td>13,469</td></tr><tr><td>Oct. 2013</td><td>1440.0</td><td>1443.3</td><td>1424.9</td><td>1436.6</td><td>1427.8</td><td>-8.8</td><td>3,522</td></tr><tr><td>Dec. 2013</td><td>1439.9</td><td>1447.1</td><td>1423.6</td><td>1437.7</td><td>1429.5</td><td>-8.2</td><td>4,353</td></tr><tr><td>June 2014</td><td>1441.9</td><td>1441.9</td><td>1441.9</td><td>1440.9</td><td>1441.9</td><td>+1.0</td><td>291</td></tr><tr><td colspan="8">Crude Oil 1000 barrels, $ per barrel</td></tr><tr><td>June 2013</td><td>94.93</td><td>95.66</td><td>94.50</td><td>95.17</td><td>94.72</td><td>-0.45</td><td>162,901</td></tr><tr><td>Aug. 2013</td><td>95.24</td><td>95.92</td><td>94.81</td><td>95.43</td><td>95.01</td><td>-0.42</td><td>37,830</td></tr><tr><td>Dec. 2013</td><td>93.77</td><td>94.37</td><td>93.39</td><td>93.89</td><td>93.60</td><td>-0.29</td><td>27,179</td></tr><tr><td>Dec. 2014</td><td>89.98</td><td>90.09</td><td>89.40</td><td>89.71</td><td>89.62</td><td>-0.09</td><td>9,606</td></tr><tr><td>Dec. 2015</td><td>86.99</td><td>87.33</td><td>86.94</td><td>86.99</td><td>86.94</td><td>-0.05</td><td>2,181</td></tr><tr><td colspan="8">Corn 5000 bushels, cents per bushel</td></tr><tr><td>July 2013</td><td>655.00</td><td>657.75</td><td>646.50</td><td>655.50</td><td>652.50</td><td>-3.00</td><td>48,615</td></tr><tr><td>Sept. 2013</td><td>568.50</td><td>573.25</td><td>564.75</td><td>568.50</td><td>570.00</td><td>+1.50</td><td>19,388</td></tr><tr><td>Dec. 2013</td><td>540.00</td><td>544.00</td><td>535.25</td><td>539.25</td><td>539.50</td><td>+0.25</td><td>43,290</td></tr><tr><td>Mar. 2014</td><td>549.25</td><td>553.50</td><td>545.50</td><td>549.25</td><td>549.25</td><td>0.00</td><td>2,638</td></tr><tr><td>May 2014</td><td>557.00</td><td>561.25</td><td>553.50</td><td>557.00</td><td>557.00</td><td>0.00</td><td>1,980</td></tr><tr><td>July 2014</td><td>565.00</td><td>568.50</td><td>560.25</td><td>564.25</td><td>563.50</td><td>-0.75</td><td>1,086</td></tr><tr><td colspan="8">Soybeans 5000 bushel, cents per bushel</td></tr><tr><td>July 2013</td><td>1418.75</td><td>1426.00</td><td>1405.00</td><td>1419.25</td><td>1418.00</td><td>-1.25</td><td>56,425</td></tr><tr><td>Aug. 2013</td><td>1345.00</td><td>1351.25</td><td>1332.25</td><td>1345.00</td><td>1345.75</td><td>+0.75</td><td>4,232</td></tr><tr><td>Sept. 2013</td><td>1263.75</td><td>1270.00</td><td>1255.50</td><td>1263.00</td><td>1268.00</td><td>+5.00</td><td>1,478</td></tr><tr><td>Nov. 2013</td><td>1209.75</td><td>1218.00</td><td>1203.25</td><td>1209.75</td><td>1216.75</td><td>+7.00</td><td>29,890</td></tr><tr><td>Jan 2014</td><td>1217.50</td><td>1225.00</td><td>1210.75</td><td>1217.50</td><td>1224.25</td><td>+6.75</td><td>4,488</td></tr><tr><td>Mar. 2014</td><td>1227.50</td><td>1230.75</td><td>1216.75</td><td>1223.50</td><td>1230.25</td><td>+6.75</td><td>1,107</td></tr><tr><td colspan="8">Wheat 5000 bushel, cents per bushel</td></tr><tr><td>July 2013</td><td>710.00</td><td>716.75</td><td>706.75</td><td>709.75</td><td>710.00</td><td>+0.25</td><td>30,994</td></tr><tr><td>Sept. 2013</td><td>718.00</td><td>724.75</td><td>715.50</td><td>718.00</td><td>718.50</td><td>+0.50</td><td>10,608</td></tr><tr><td>Dec. 2013</td><td>735.00</td><td>741.25</td><td>732.25</td><td>735.00</td><td>735.00</td><td>0.00</td><td>11,305</td></tr><tr><td>Mar. 2014</td><td>752.50</td><td>757.50</td><td>749.50</td><td>752.50</td><td>752.50</td><td>0.00</td><td>1,321</td></tr><tr><td colspan="8">Live Cattle 40,000 lbs, cents per lb</td></tr><tr><td>June 2012</td><td>120.550</td><td>121.175</td><td>120.400</td><td>120.575</td><td>120.875</td><td>+0.300</td><td>17,628</td></tr><tr><td>Aug. 2012</td><td>120.700</td><td>121.250</td><td>120.200</td><td>120.875</td><td>120.500</td><td>-0.375</td><td>13,922</td></tr><tr><td>Oct. 2012</td><td>124.100</td><td>124.400</td><td>123.375</td><td>124.125</td><td>123.800</td><td>-0.325</td><td>2,704</td></tr><tr><td>Dec. 2013</td><td>125.500</td><td>126.025</td><td>125.050</td><td>125.650</td><td>125.475</td><td>-0.175</td><td>1,107</td></tr></table>

<!-- page 60 -->

quoted are shown at the top of each section of Table 2.2. The first asset is gold. The contract size is 100 ounces and the price is quoted as dollars per ounce. The maturity month of the contract is indicated in the first column of the table.

# Prices

The first three numbers in each row of Table 2.2 show the opening price, the highest price in trading so far during the day, and the lowest price in trading so far during the day. The opening price is representative of the prices at which contracts were trading immediately after the start of trading on May 14, 2013. For the June 2013 gold contract, the opening price on May 14, 2013, was $1,429.5 per ounce. The highest price during the day was $1,444.9 per ounce and the lowest price during the day was $1,419.7 per ounce.

# Settlement Price

The settlement price is the price used for calculating daily gains and losses and margin requirements. It is usually calculated as the price at which the contract traded immediately before the end of a day’s trading session. The fourth number in Table 2.2 shows the settlement price the previous day (i.e., May 13, 2013). The fifth number shows the most recent trading price, and the sixth number shows the price change from the previous day’s settlement price. In the case of the June 2013 gold contract, the previous day’s settlement price was \$1,434.3. The most recent trade was at \$1,425.3, \$9.0 lower than the previous day’s settlement price. If \$1,425.3 proved to be the settlement price on May 14, 2013, the margin account of a trader with a long position in one contract would lose \$900 on May 14 and the margin account of a trader with a short position would gain this amount on May 14.

# Trading Volume and Open Interest

The final column of Table 2.2 shows the trading volume. The trading volume is the number of contracts traded in a day. It can be contrasted with the open interest, which is the number of contracts outstanding, that is, the number of long positions or, equivalently, the number of short positions.

If there is a large amount of trading by day traders (i.e, traders who enter into a position and close it out on the same day), the volume of trading in a day can be greater than either the beginning-of-day or end-of-day open interest.

# Patterns of Futures

Futures prices can show a number of different patterns. In Table 2.2, gold, wheat, and live cattle settlement futures prices are an increasing function of the maturity of the contract. This is known as a normal market. The situation where settlement futures prices decline with maturity is referred as an inverted market.$^{7}$ Commodities such as crude oil, corn, and soybeans showed patterns that were partly normal and partly inverted on May 14, 2013.

[^10]: 7 The term contango is sometimes used to describe the situation where the futures price is an increasing function of maturity and the term backwardation is sometimes used to describe the situation where the futures price is a decreasing function of the maturity of the contract. Strictly speaking, as will be explained in Chapter 5, these terms refer to whether the price of the underlying asset is expected to increase or decrease over time.

<!-- page 61 -->

# 2.7 DELIVERY

As mentioned earlier in this chapter, very few of the futures contracts that are entered into lead to delivery of the underlying asset. Most are closed out early. Nevertheless, it is the possibility of eventual delivery that determines the futures price. An understanding of delivery procedures is therefore important.

The period during which delivery can be made is defined by the exchange and varies from contract to contract. The decision on when to deliver is made by the party with the short position, whom we shall refer to as investor A. When investor A decides to deliver, investor A's broker issues a notice of intention to deliver to the exchange clearing house. This notice states how many contracts will be delivered and, in the case of commodities, also specifies where delivery will be made and what grade will be delivered. The exchange then chooses a party with a long position to accept delivery.

Suppose that the party on the other side of investor A’s futures contract when it was entered into was investor B. It is important to realize that there is no reason to expect that it will be investor B who takes delivery. Investor B may well have closed out his or her position by trading with investor C, investor C may have closed out his or her position by trading with investor D, and so on. The usual rule chosen by the exchange is to pass the notice of intention to deliver on to the party with the oldest outstanding long position. Parties with long positions must accept delivery notices. However, if the notices are transferable, long investors have a short period of time, usually half an hour, to find another party with a long position that is prepared to take delivery in place of them.

In the case of a commodity, taking delivery usually means accepting a warehouse receipt in return for immediate payment. The party taking delivery is then responsible for all warehousing costs. In the case of livestock futures, there may be costs associated with feeding and looking after the animals (see Business Snapshot 2.1). In the case of financial futures, delivery is usually made by wire transfer. For all contracts, the price paid is usually the most recent settlement price. If specified by the exchange, this price is adjusted for grade, location of delivery, and so on. The whole delivery procedure from the issuance of the notice of intention to deliver to the delivery itself generally takes about two to three days.

There are three critical days for a contract. These are the first notice day, the last notice day, and the last trading day. The first notice day is the first day on which a notice of intention to make delivery can be submitted to the exchange. The last notice day is the last such day. The last trading day is generally a few days before the last notice day. To avoid the risk of having to take delivery, an investor with a long position should close out his or her contracts prior to the first notice day.

# Cash Settlement

Some financial futures, such as those on stock indices discussed in Chapter 3, are settled in cash because it is inconvenient or impossible to deliver the underlying asset. In the case of the futures contract on the S&P 500, for example, delivering the underlying asset would involve delivering a portfolio of 500 stocks. When a contract is settled in cash, all outstanding contracts are declared closed on a predetermined day. The final settlement price is set equal to the spot price of the underlying asset at either the open or close of trading on that day. For example, in the S&P 500 futures contract traded by the CME

<!-- page 62 -->

Group, the predetermined day is the third Friday of the delivery month and final settlement is at the opening price.

# 2.8 TYPES OF TRADERS AND TYPES OF ORDERS

There are two main types of traders executing trades: futures commission merchants (FCMs) and locals. FCMs are following the instructions of their clients and charge a commission for doing so; locals are trading on their own account.

Individuals taking positions, whether locals or the clients of FCMs, can be categorized as hedgers, speculators, or arbitrageurs, as discussed in Chapter 1. Speculators can be classified as scalpers, day traders, or position traders. Scalpers are watching for very short-term trends and attempt to profit from small changes in the contract price. They usually hold their positions for only a few minutes. Day traders hold their positions for less than one trading day. They are unwilling to take the risk that adverse news will occur overnight. Position traders hold their positions for much longer periods of time. They hope to make significant profits from major movements in the markets.

# Orders

The simplest type of order placed with a broker is a market order. It is a request that a trade be carried out immediately at the best price available in the market. However, there are many other types of orders. We will consider those that are more commonly used.

A limit order specifies a particular price. The order can be executed only at this price or at one more favorable to the investor. Thus, if the limit price is $30 for an investor wanting to buy, the order will be executed only at a price of $30 or less. There is, of course, no guarantee that the order will be executed at all, because the limit price may never be reached.

A stop order or stop-loss order also specifies a particular price. The order is executed at the best available price once a bid or offer is made at that particular price or a less-favorable price. Suppose a stop order to sell at $30 is issued when the market price is $35. It becomes an order to sell when and if the price falls to $30. In effect, a stop order becomes a market order as soon as the specified price has been hit. The purpose of a stop order is usually to close out a position if unfavorable price movements take place. It limits the loss that can be incurred.

A stop-limit order is a combination of a stop order and a limit order. The order becomes a limit order as soon as a bid or offer is made at a price equal to or less favorable than the stop price. Two prices must be specified in a stop-limit order: the stop price and the limit price. Suppose that at the time the market price is $35, a stop-limit order to buy is issued with a stop price of $40 and a limit price of $41. As soon as there is a bid or offer at $40, the stop-limit becomes a limit order at $41. If the stop price and the limit price are the same, the order is sometimes called a stop-and-limit order.

A market-if-touched (MIT) order is executed at the best available price after a trade occurs at a specified price or at a price more favorable than the specified price. In effect, an MIT becomes a market order once the specified price has been hit. An MIT is also known as a board order. Consider an investor who has a long position in a futures contract and is issuing instructions that would lead to closing out the contract. A stop order is designed to place a limit on the loss that can occur in the event of unfavorable

<!-- page 63 -->

price movements. By contrast, a market-if-touched order is designed to ensure that profits are taken if sufficiently favorable price movements occur.

A discretionary order or market-not-held order is traded as a market order except that execution may be delayed at the broker's discretion in an attempt to get a better price.

Some orders specify time conditions. Unless otherwise stated, an order is a day order and expires at the end of the trading day. A time-of-day order specifies a particular period of time during the day when the order can be executed. An open order or a good-till-canceled order is in effect until executed or until the end of trading in the particular contract. A fill-or-kill order, as its name implies, must be executed immediately on receipt or not at all.

# 2.9 REGULATION

Futures markets in the United States are currently regulated federally by the Commodity Futures Trading Commission (CFTC; www.cftc.gov), which was established in 1974.

The CFTC looks after the public interest. It is responsible for ensuring that prices are communicated to the public and that futures traders report their outstanding positions if they are above certain levels. The CFTC also licenses all individuals who offer their services to the public in futures trading. The backgrounds of these individuals are investigated, and there are minimum capital requirements. The CFTC deals with complaints brought by the public and ensures that disciplinary action is taken against individuals when appropriate. It has the authority to force exchanges to take disciplinary action against members who are in violation of exchange rules.

With the formation of the National Futures Association (NFA; www.nfa.futures.org) in 1982, some of responsibilities of the CFTC were shifted to the futures industry itself. The NFA is an organization of individuals who participate in the futures industry. Its objective is to prevent fraud and to ensure that the market operates in the best interests of the general public. It is authorized to monitor trading and take disciplinary action when appropriate. The agency has set up an efficient system for arbitrating disputes between individuals and its members.

The Dodd–Frank act, signed into law by President Obama in 2010, expanded the role of the CFTC. It is now responsible for rules requiring that standard over-the-counter derivatives be traded on swap execution facilities and cleared through central counterparties.

# Trading Irregularities

Most of the time futures markets operate efficiently and in the public interest. However, from time to time, trading irregularities do come to light. One type of trading irregularity occurs when an investor group tries to “corner the market.”$^{8}$ The investor group takes a huge long futures position and also tries to exercise some control over the supply of the underlying commodity. As the maturity of the futures contracts is

[^10]: $^{8}$ Possibly the best known example of this was the attempt by the Hunt brothers to corner the silver market in 1979–80. Between the middle of 1979 and the beginning of 1980, their activities led to a price rise from $6 per ounce to $50 per ounce.

<!-- page 64 -->

approached, the investor group does not close out its position, so that the number of outstanding futures contracts may exceed the amount of the commodity available for delivery. The holders of short positions realize that they will find it difficult to deliver and become desperate to close out their positions. The result is a large rise in both futures and spot prices. Regulators usually deal with this type of abuse of the market by increasing margin requirements or imposing stricter position limits or prohibiting trades that increase a speculator's open position or requiring market participants to close out their positions.

Other types of trading irregularity can involve the traders on the floor of the exchange. These received some publicity early in 1989, when it was announced that the FBI had carried out a two-year investigation, using undercover agents, of trading on the Chicago Board of Trade and the Chicago Mercantile Exchange. The investigation was initiated because of complaints filed by a large agricultural concern. The alleged offenses included overcharging customers, not paying customers the full proceeds of sales, and traders using their knowledge of customer orders to trade first for themselves (an offence known as front running).

# 2.10 ACCOUNTING AND TAX

The full details of the accounting and tax treatment of futures contracts are beyond the scope of this book. A trader who wants detailed information on this should obtain professional advice. This section provides some general background information.

# Accounting

Accounting standards require changes in the market value of a futures contract to be recognized when they occur unless the contract qualifies as a hedge. If the contract does qualify as a hedge, gains or losses are generally recognized for accounting purposes in the same period in which the gains or losses from the item being hedged are recognized. The latter treatment is referred to as hedge accounting.

Consider a company with a December year end. In September 2014 it buys a March 2015 corn futures contract and closes out the position at the end of February 2015. Suppose that the futures prices are 650 cents per bushel when the contract is entered into, 670 cents per bushel at the end of 2014, and 680 cents per bushel when the contract is closed out. The contract is for the delivery of 5,000 bushels. If the contract does not qualify as a hedge, the gains for accounting purposes are

$$
5,000\times(6.70-6.50)= $1,000
$$

in 2014 and

$$
5,000\times(6.80-6.70)=$500
$$

in 2015. If the company is hedging the purchase of 5,000 bushels of corn in February 2015 so that the contract qualifies for hedge accounting, the entire gain of $1,500 is realized in 2015 for accounting purposes.

The treatment of hedging gains and losses is sensible. If the company is hedging the purchase of 5,000 bushels of corn in February 2015, the effect of the futures contract is to ensure that the price paid is close to 650 cents per bushel. The accounting treatment reflects that this price is paid in 2015.

<!-- page 65 -->

In June 1998, the Financial Accounting Standards Board issued Statement No. 133 (FAS 133), Accounting for Derivative Instruments and Hedging Activities. FAS 133 applies to all types of derivatives (including futures, forwards, swaps, and options). It requires all derivatives to be included on the balance sheet at fair market value.$^{9}$ It increases disclosure requirements. It also gives companies far less latitude than previously in using hedge accounting. For hedge accounting to be used, the hedging instrument must be highly effective in offsetting exposures and an assessment of this effectiveness is required every three months. A similar standard, IAS 39, has been issued by the International Accounting Standards Board.

# Tax

Under the US tax rules, two key issues are the nature of a taxable gain or loss and the timing of the recognition of the gain or loss. Gains or losses are either classified as capital gains or losses or alternatively as part of ordinary income.

For a corporate taxpayer, capital gains are taxed at the same rate as ordinary income, and the ability to deduct losses is restricted. Capital losses are deductible only to the extent of capital gains. A corporation may carry back a capital loss for three years and carry it forward for up to five years. For a noncorporate taxpayer, short-term capital gains are taxed at the same rate as ordinary income, but long-term capital gains are subject to a maximum capital gains tax rate of 15%. (Long-term capital gains are gains from the sale of a capital asset held for longer than one year; short-term capital gains are the gains from the sale of a capital asset held one year or less.) For a noncorporate taxpayer, capital losses are deductible to the extent of capital gains plus ordinary income up to $3,000 and can be carried forward indefinitely.

Generally, positions in futures contracts are treated as if they are closed out on the last day of the tax year. For the noncorporate taxpayer, this gives rise to capital gains and losses that are treated as if they were 60% long term and 40% short term without regard to the holding period. This is referred to as the “60/40” rule. A noncorporate taxpayer may elect to carry back for three years any net losses from the 60/40 rule to offset any gains recognized under the rule in the previous three years.

Hedging transactions are exempt from this rule. The definition of a hedge transaction for tax purposes is different from that for accounting purposes. The tax regulations define a hedging transaction as a transaction entered into in the normal course of business primarily for one of the following reasons:

1. To reduce the risk of price changes or currency fluctuations with respect to property that is held or to be held by the taxpayer for the purposes of producing ordinary income

2. To reduce the risk of price or interest rate changes or currency fluctuations with respect to borrowings made by the taxpayer.

A hedging transaction must be clearly identified in a timely manner in the company's records as a hedge. Gains or losses from hedging transactions are treated as ordinary income. The timing of the recognition of gains or losses from hedging transactions generally matches the timing of the recognition of income or expense associated with the transaction being hedged.

[^9]: $^{9}$ Previously the attraction of derivatives in some situations was that they were “off-balance-sheet” items.

<!-- page 66 -->

# 2.11 FORWARD vs. FUTURES CONTRACTS

The main differences between forward and futures contracts are summarized in Table 2.3. Both contracts are agreements to buy or sell an asset for a certain price at a certain future time. A forward contract is traded in the over-the-counter market and there is no standard contract size or standard delivery arrangements. A single delivery date is usually specified and the contract is usually held to the end of its life and then settled. A futures contract is a standardized contract traded on an exchange. A range of delivery dates is usually specified. It is settled daily and usually closed out prior to maturity.

# Profits from Forward and Futures Contracts

Suppose that the sterling exchange rate for a 90-day forward contract is 1.5000 and that this rate is also the futures price for a contract that will be delivered in exactly 90 days. What is the difference between the gains and losses under the two contracts?

Under the forward contract, the whole gain or loss is realized at the end of the life of the contract. Under the futures contract, the gain or loss is realized day by day because of the daily settlement procedures. Suppose that trader A is long £1 million in a 90-day forward contract and trader B is long £1 million in 90-day futures contracts. (Because each futures contract is for the purchase or sale of £62,500, trader B must purchase a total of 16 contracts.) Assume that the spot exchange rate in 90 days proves to be 1.7000 dollars per pound. Trader A makes a gain of $200,000 on the 90th day. Trader B makes the same gain—but spread out over the 90-day period. On some days trader B may realize a loss, whereas on other days he or she makes a gain. However, in total, when losses are netted against gains, there is a gain of $200,000 over the 90-day period.

# Foreign Exchange Quotes

Both forward and futures contracts trade actively on foreign currencies. However, there is sometimes a difference in the way exchange rates are quoted in the two markets. For example, futures prices where one currency is the US dollar are always quoted as the number of US dollars per unit of the foreign currency or as the number

*Table 2.3 Comparison of forward and futures contracts.*

<table><tr><td>Forward</td><td>Futures</td></tr><tr><td>Private contract between two parties</td><td>Traded on an exchange</td></tr><tr><td>Not standardized</td><td>Standardized contract</td></tr><tr><td>Usually one specified delivery date</td><td>Range of delivery dates</td></tr><tr><td>Settled at end of contract</td><td>Settled daily</td></tr><tr><td>Delivery or final cash settlement usually takes place</td><td>Contract is usually closed out prior to maturity</td></tr><tr><td>Some credit risk</td><td>Virtually no credit risk</td></tr></table>

<!-- page 67 -->

of US cents per unit of the foreign currency. Forward prices are always quoted in the same way as spot prices. This means that, for the British pound, the euro, the Australian dollar, and the New Zealand dollar, the forward quotes show the number of US dollars per unit of the foreign currency and are directly comparable with futures quotes. For other major currencies, forward quotes show the number of units of the foreign currency per US dollar (USD). Consider the Canadian dollar (CAD). A futures price quote of 0.9500 USD per CAD corresponds to a forward price quote of 1.0526 CAD per USD (1.0526 = 1/0.9500).

# SUMMARY

A very high proportion of the futures contracts that are traded do not lead to the delivery of the underlying asset. Traders usually enter into offsetting contracts to close out their positions before the delivery period is reached. However, it is the possibility of final delivery that drives the determination of the futures price. For each futures contract, there is a range of days during which delivery can be made and a well-defined delivery procedure. Some contracts, such as those on stock indices, are settled in cash rather than by delivery of the underlying asset.

The specification of contracts is an important activity for a futures exchange. The two sides to any contract must know what can be delivered, where delivery can take place, and when delivery can take place. They also need to know details on the trading hours, how prices will be quoted, maximum daily price movements, and so on. New contracts must be approved by the Commodity Futures Trading Commission before trading starts.

Margin accounts are an important aspect of futures markets. An investor keeps a margin account with his or her broker. The account is adjusted daily to reflect gains or losses, and from time to time the broker may require the account to be topped up if adverse price movements have taken place. The broker either must be a clearing house member or must maintain a margin account with a clearing house member. Each clearing house member maintains a margin account with the exchange clearing house. The balance in the account is adjusted daily to reflect gains and losses on the business for which the clearing house member is responsible.

In over-the-counter derivatives markets, transactions are cleared either bilaterally or centrally. When bilateral clearing is used, collateral frequently has to be posted by one or both parties to reduced credit risk. When central clearing is used, a central counterparty (CCP) stands between the two sides. It requires each side to provide margin and performs much the same function as an exchange clearing house.

Forward contracts differ from futures contracts in a number of ways. Forward contracts are private arrangements between two parties, whereas futures contracts are traded on exchanges. There is generally a single delivery date in a forward contract, whereas futures contracts frequently involve a range of such dates. Because they are not traded on exchanges, forward contracts do not need to be standardized. A forward contract is not usually settled until the end of its life, and most contracts do in fact lead to delivery of the underlying asset or a cash settlement at this time.

In the next few chapters we shall examine in more detail the ways in which forward and futures contracts can be used for hedging. We shall also look at how forward and futures prices are determined.

<!-- page 68 -->

# FURTHER READING

Duffie, D., and H. Zhu. “Does a Central Clearing Counterparty Reduce Counterparty Risk?” Review of Asset Pricing Studies, 1, 1 (2011): 74-95.
Gastineau, G.L., D.J. Smith, and R. Todd. Risk Management, Derivatives, and Financial Analysis under SFAS No. 133. The Research Foundation of AIMR and Blackwell Series in Finance, 2001.
Hull, J. “CCPs, Their Risks and How They Can Be Reduced,” Journal of Derivatives, 20, 1 (Fall 2012): 26-29.
Jorion, P. “Risk Management Lessons from Long-Term Capital Management,” European Financial Management, 6, 3 (September 2000): 277-300.
Kleinman, G. Trading Commodities and Financial Futures. Upper Saddle River, NJ: Pearson, 2013.
Lowenstein, R. When Genius Failed: The Rise and Fall of Long-Term Capital Management. New York: Random House, 2000.
Panaretou, A., M. B. Shackleton, and P. A. Taylor. “Corporate Risk Management and Hedge Accounting,” Contemporary Accounting Research, 30, 1 (Spring 2013): 116-139.

# Practice Questions (Answers in Solutions Manual)

2.1. Distinguish between the terms open interest and trading volume.

2.2. What is the difference between a local and a futures commission merchant?

2.3. Suppose that you enter into a short futures contract to sell July silver for $17.20 per ounce. The size of the contract is 5,000 ounces. The initial margin is $4,000, and the maintenance margin is $3,000. What change in the futures price will lead to a margin call? What happens if you do not meet the margin call?

2.4. Suppose that in September 2015 a company takes a long position in a contract on May 2016 crude oil futures. It closes out its position in March 2016. The futures price (per barrel) is \$88.30 when it enters into the contract, \$90.50 when it closes out its position, and \$89.10 at the end of December 2015. One contract is for the delivery of 1,000 barrels. What is the company’s total profit? When is it realized? How is it taxed if it is (a) a hedger and (b) a speculator? Assume that the company has a December 31 year-end.

2.5. What does a stop order to sell at $2 mean? When might it be used? What does a limit order to sell at $2 mean? When might it be used?

2.6. What is the difference between the operation of the margin accounts administered by a clearing house and those administered by a broker?

2.7. What differences exist in the way prices are quoted in the foreign exchange futures market, the foreign exchange spot market, and the foreign exchange forward market?

2.8. The party with a short position in a futures contract sometimes has options as to the precise asset that will be delivered, where delivery will take place, when delivery will take place, and so on. Do these options increase or decrease the futures price? Explain your reasoning.

2.9. What are the most important aspects of the design of a new futures contract?

2.10. Explain how margin accounts protect investors against the possibility of default.

<!-- page 69 -->

2.11. A trader buys two July futures contracts on orange juice. Each contract is for the delivery of 15,000 pounds. The current futures price is 160 cents per pound, the initial margin is $6,000 per contract, and the maintenance margin is $4,500 per contract. What price change would lead to a margin call? Under what circumstances could $2,000 be withdrawn from the margin account?

2.12. Show that, if the futures price of a commodity is greater than the spot price during the delivery period, then there is an arbitrage opportunity. Does an arbitrage opportunity exist if the futures price is less than the spot price? Explain your answer.

2.13. Explain the difference between a market-if-touched order and a stop order.

2.14. Explain what a stop–limit order to sell at 20.30 with a limit of 20.10 means.

2.15. At the end of one day a clearing house member is long 100 contracts, and the settlement price is $50,000 per contract. The original margin is $2,000 per contract. On the following day the member becomes responsible for clearing an additional 20 long contracts, entered into at a price of $51,000 per contract. The settlement price at the end of this day is $50,200. How much does the member have to add to its margin account with the exchange clearing house?

2.16. Explain why collateral requirements will increase in the OTC market as a result of new regulations introduced since the 2008 credit crisis.

2.17. The forward price of the Swiss franc for delivery in 45 days is quoted as 1.1000. The futures price for a contract that will be delivered in 45 days is 0.9000. Explain these two quotes. Which is more favorable for an investor wanting to sell Swiss francs?

2.18. Suppose you call your broker and issue instructions to sell one July hogs contract. Describe what happens.

2.19. “Speculation in futures markets is pure gambling. It is not in the public interest to allow speculators to trade on a futures exchange.” Discuss this viewpoint.

2.20. Explain the difference between bilateral and central clearing for OTC derivatives.

2.21. What do you think would happen if an exchange started trading a contract in which the quality of the underlying asset was incompletely specified?

2.22. “When a futures contract is traded on the floor of the exchange, it may be the case that the open interest increases by one, stays the same, or decreases by one.” Explain this statement.

2.23. Suppose that, on October 24, 2015, a company sells one April 2016 live cattle futures contract. It closes out its position on January 21, 2016. The futures price (per pound) is 121.20 cents when it enters into the contract, 118.30 cents when it closes out its position, and 118.80 cents at the end of December 2015. One contract is for the delivery of 40,000 pounds of cattle. What is the total profit? How is it taxed if the company is (a) a hedger and (b) a speculator? Assume that the company has a December 31 year-end.

2.24. A cattle farmer expects to have 120,000 pounds of live cattle to sell in 3 months. The live cattle futures contract traded by the CME Group is for the delivery of 40,000 pounds of cattle. How can the farmer use the contract for hedging? From the farmer's viewpoint, what are the pros and cons of hedging?

2.25. It is July 2014. A mining company has just discovered a small deposit of gold. It will take 6 months to construct the mine. The gold will then be extracted on a more or less continuous basis for 1 year. Futures contracts on gold are available with delivery

<!-- page 70 -->

months every 2 months from August 2014 to December 2015. Each contract is for the delivery of 100 ounces. Discuss how the mining company might use futures markets for hedging.

2.26. Explain how CCPs work. What are the advantages to the financial system of requiring all standardized derivatives transactions to be cleared through CCPs?

# Further Questions

2.27. Trader A enters into futures contracts to buy 1 million euros for 1.3 million dollars in three months. Trader B enters in a forward contract to do the same thing. The exchange rate (dollars per euro) declines sharply during the first two months and then increases for the third month to close at 1.3300. Ignoring daily settlement, what is the total profit of each trader? When the impact of daily settlement is taken into account, which trader has done better?

2.28. Explain what is meant by open interest. Why does the open interest usually decline during the month preceding the delivery month? On a particular day, there were 2,000 trades in a particular futures contract. This means that there were 2,000 buyers (going long) and 2,000 sellers (going short). Of the 2,000 buyers, 1,400 were closing out positions and 600 were entering into new positions. Of the 2,000 sellers, 1,200 were closing out positions and 800 were entering into new positions. What is the impact of the day's trading on open interest?

2.29. One orange juice futures contract is on 15,000 pounds of frozen concentrate. Suppose that in September 2014 a company sells a March 2016 orange juice futures contract for 120 cents per pound. In December 2014, the futures price is 140 cents; in December 2015, it is 110 cents; and in February 2016, it is closed out at 125 cents. The company has a December year end. What is the company's profit or loss on the contract? How is it realized? What is the accounting and tax treatment of the transaction if the company is classified as (a) a hedger and (b) a speculator?

2.30. A company enters into a short futures contract to sell 5,000 bushels of wheat for 750 cents per bushel. The initial margin is $3,000 and the maintenance margin is $2,000. What price change would lead to a margin call? Under what circumstances could $1,500 be withdrawn from the margin account?

2.31. Suppose that there are no storage costs for crude oil and the interest rate for borrowing or lending is 5% per annum. How could you make money if the June and December futures contracts for a particular year trade at $80 and $86, respectively?

2.32. What position is equivalent to a long forward contract to buy an asset at $K$ on a certain date and a put option to sell it for $K$ on that date.

2.33. A company has derivatives transactions with Banks A, B, and C that are worth +\$20 million, –\$15 million, and –\$25 million, respectively, to the company. How much margin or collateral does the company have to provide in each of the following two situations?

(a) The transactions are cleared bilaterally and are subject to one-way collateral agreements where the company posts variation margin but no initial margin. The banks do not have to post collateral.

(b) The transactions are cleared centrally through the same CCP and the CCP requires a total initial margin of $10 million.

<!-- page 71 -->

2.34. A bank's derivatives transactions with a counterparty are worth +$10 million to the bank and are cleared bilaterally. The counterparty has posted $10 million of cash collateral. What credit exposure does the bank have?

2.35. The author's website (www.rotman.utoronto.ca/~hull/data) contains daily closing prices for crude oil and gold futures contracts. You are required to download the data for crude oil and answer the following:

(a) Assuming that daily price changes are normally distributed with zero mean, estimate the daily price movement that will not be exceeded with 99% confidence.

(b) Suppose that an exchange wants to set the maintenance margin for traders so that it is 99% certain that the margin will not be wiped out by a two-day price move. (It chooses two days because the margin calls are made at the end of a day and the trader has until the end of the next day to decide whether to provide more margin.) How high does the margin have to be when the normal distribution assumption is made?

(c) Suppose that the maintenance margin is as calculated in (b) and is 75% of the initial margin. How frequently would the margin have been wiped out by a two-day price movement in the period covered by the data for a trader with a long position? What do your results suggest about the appropriateness of the normal distribution assumption?
