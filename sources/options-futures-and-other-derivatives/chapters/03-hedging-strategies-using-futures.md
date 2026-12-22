<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 72-99 | Chapter 3. Hedging strategies using futures -->

<!-- page 72 -->

# Hedging Strategies Using Futures

Many of the participants in futures markets are hedgers. Their aim is to use futures markets to reduce a particular risk that they face. This risk might relate to fluctuations in the price of oil, a foreign exchange rate, the level of the stock market, or some other variable. A perfect hedge is one that completely eliminates the risk. Perfect hedges are rare. For the most part, therefore, a study of hedging using futures contracts is a study of the ways in which hedges can be constructed so that they perform as close to perfect as possible.

In this chapter we consider a number of general issues associated with the way hedges are set up. When is a short futures position appropriate? When is a long futures position appropriate? Which futures contract should be used? What is the optimal size of the futures position for reducing risk? At this stage, we restrict our attention to what might be termed hedge-and-forget strategies. We assume that no attempt is made to adjust the hedge once it has been put in place. The hedger simply takes a futures position at the beginning of the life of the hedge and closes out the position at the end of the life of the hedge. In Chapter 19 we will examine dynamic hedging strategies in which the hedge is monitored closely and frequent adjustments are made.

The chapter initially treats futures contracts as forward contracts (that is, it ignores daily settlement). Later it explains an adjustment known as ‘‘tailing’’ that takes account of the difference between futures and forwards.

# 3.1 BASIC PRINCIPLES

When an individual or company chooses to use futures markets to hedge a risk, the objective is usually to take a position that neutralizes the risk as far as possible. Consider a company that knows it will gain $10,000 for each 1 cent increase in the price of a commodity over the next 3 months and lose $10,000 for each 1 cent decrease in the price during the same period. To hedge, the company’s treasurer should take a short futures position that is designed to offset this risk. The futures position should lead to a loss of $10,000 for each 1 cent increase in the price of the commodity over the 3 months and a gain of $10,000 for each 1 cent decrease in the price during this period. If the price of the commodity goes down, the gain on the futures position offsets the loss on the rest of the company’s business. If the price of the commodity
<!-- page 73 -->

goes up, the loss on the futures position is offset by the gain on the rest of the company’s business.

# Short Hedges

A short hedge is a hedge, such as the one just described, that involves a short position in futures contracts. A short hedge is appropriate when the hedger already owns an asset and expects to sell it at some time in the future. For example, a short hedge could be used by a farmer who owns some hogs and knows that they will be ready for sale at the local market in two months. A short hedge can also be used when an asset is not owned right now but will be owned at some time in the future. Consider, for example, a US exporter who knows that he or she will receive euros in 3 months. The exporter will realize a gain if the euro increases in value relative to the US dollar and will sustain a loss if the euro decreases in value relative to the US dollar. A short futures position leads to a loss if the euro increases in value and a gain if it decreases in value. It has the effect of offsetting the exporter’s risk.

To provide a more detailed illustration of the operation of a short hedge in a specific situation, we assume that it is May 15 today and that an oil producer has just negotiated a contract to sell 1 million barrels of crude oil. It has been agreed that the price that will apply in the contract is the market price on August 15. The oil producer is therefore in the position where it will gain $10,000 for each 1 cent increase in the price of oil over the next 3 months and lose $10,000 for each 1 cent decrease in the price during this period. Suppose that on May 15 the spot price is $80 per barrel and the crude oil futures price for August delivery is $79 per barrel. Because each futures contract is for the delivery of 1,000 barrels, the company can hedge its exposure by shorting (i.e., selling) 1,000 futures contracts. If the oil producer closes out its position on August 15, the effect of the strategy should be to lock in a price close to $79 per barrel.

To illustrate what might happen, suppose that the spot price on August 15 proves to be $75 per barrel. The company realizes $75 million for the oil under its sales contract. Because August is the delivery month for the futures contract, the futures price on August 15 should be very close to the spot price of $75 on that date. The company therefore gains approximately

$$
\S 7 9 - \S 7 5 = \S 4
$$

per barrel, or $4 million in total from the short futures position. The total amount realized from both the futures position and the sales contract is therefore approximately $79 per barrel, or $79 million in total.

For an alternative outcome, suppose that the price of oil on August 15 proves to be $85 per barrel. The company realizes $85 per barrel for the oil and loses approximately

$$
\S 8 5 - \S 7 9 = \S 6
$$

per barrel on the short futures position. Again, the total amount realized is approximately $79 million. It is easy to see that in all cases the company ends up with approximately $79 million.

# Long Hedges

Hedges that involve taking a long position in a futures contract are known as long hedges. A long hedge is appropriate when a company knows it will have to purchase a certain asset in the future and wants to lock in a price now.
<!-- page 74 -->

Suppose that it is now January 15. A copper fabricator knows it will require 100,000 pounds of copper on May 15 to meet a certain contract. The spot price of copper is 340 cents per pound, and the futures price for May delivery is 320 cents per pound. The fabricator can hedge its position by taking a long position in four futures contracts offered by the COMEX division of the CME Group and closing its position on May 15. Each contract is for the delivery of 25,000 pounds of copper. The strategy has the effect of locking in the price of the required copper at close to 320 cents per pound.

Suppose that the spot price of copper on May 15 proves to be 325 cents per pound. Because May is the delivery month for the futures contract, this should be very close to the futures price. The fabricator therefore gains approximately

$$
^ { 1 0 0 , 0 0 0 } \times ( \mathbb { S } 3 . 2 5 - \mathbb { S } 3 . 2 0 ) = \mathbb { S } 5 { , } 0 0 0
$$

on the futures contracts. It pays 100,000 X $3:25 ¼ $325,000 for the copper, making the net cost approximately $325,000 一 $5,000 ¼ $320,000. For an alternative outcome, suppose that the spot price is 305 cents per pound on May 15. The fabricator then loses approximately

$$
^ { 1 0 0 , 0 0 0 } \times ( \mathtt { S } 3 . 2 0 - \mathtt { S } 3 . 0 5 ) = \mathtt { S } 1 5 \mathtt { , } 0 0 0
$$

on the futures contract and pays 100,000 X $3:05 ¼ $305,000 for the copper. Again, the net cost is approximately $320,000, or 320 cents per pound.

Note that, in this case, it is clearly better for the company to use futures contracts than to buy the copper on January 15 in the spot market. If it does the latter, it will pay 340 cents per pound instead of 320 cents per pound and will incur both interest costs and storage costs. For a company using copper on a regular basis, this disadvantage would be offset by the convenience of having the copper on hand.1 However, for a company that knows it will not require the copper until May 15, the futures contract alternative is likely to be preferred.

The examples we have looked at assume that the futures position is closed out in the delivery month. The hedge has the same basic effect if delivery is allowed to happen. However, making or taking delivery can be costly and inconvenient. For this reason, delivery is not usually made even when the hedger keeps the futures contract until the delivery month. As will be discussed later, hedgers with long positions usually avoid any possibility of having to take delivery by closing out their positions before the delivery period.

We have also assumed in the two examples that there is no daily settlement. In practice, daily settlement does have a small effect on the performance of a hedge. As explained in Chapter 2, it means that the payoff from the futures contract is realized day by day throughout the life of the hedge rather than all at the end.

# 3.2 ARGUMENTS FOR AND AGAINST HEDGING

The arguments in favor of hedging are so obvious that they hardly need to be stated. Most nonfinancial companies are in the business of manufacturing, or retailing or wholesaling, or providing a service. They have no particular skills or expertise in predicting variables such as interest rates, exchange rates, and commodity prices. It
<!-- page 75 -->

makes sense for them to hedge the risks associated with these variables as they become aware of them. The companies can then focus on their main activities—for which presumably they do have particular skills and expertise. By hedging, they avoid unpleasant surprises such as sharp rises in the price of a commodity that is being purchased.

In practice, many risks are left unhedged. In the rest of this section we will explore some of the reasons for this.

# Hedging and Shareholders

One argument sometimes put forward is that the shareholders can, if they wish, do the hedging themselves. They do not need the company to do it for them. This argument is, however, open to question. It assumes that shareholders have as much information as the company’s management about the risks faced by a company. In most instances, this is not the case. The argument also ignores commissions and other transactions costs. These are less expensive per dollar of hedging for large transactions than for small transactions. Hedging is therefore likely to be less expensive when carried out by the company than when it is carried out by individual shareholders. Indeed, the size of futures contracts makes hedging by individual shareholders impossible in many situations.

One thing that shareholders can do far more easily than a corporation is diversify risk. A shareholder with a well-diversified portfolio may be immune to many of the risks faced by a corporation. For example, in addition to holding shares in a company that uses copper, a well-diversified shareholder may hold shares in a copper producer, so that there is very little overall exposure to the price of copper. If companies are acting in the best interests of well-diversified shareholders, it can be argued that hedging is unnecessary in many situations. However, the extent to which managers are in practice influenced by this type of argument is open to question.

# Hedging and Competitors

If hedging is not the norm in a certain industry, it may not make sense for one particular company to choose to be different from all others. Competitive pressures within the industry may be such that the prices of the goods and services produced by the industry fluctuate to reflect raw material costs, interest rates, exchange rates, and so on. A company that does not hedge can expect its profit margins to be roughly constant. However, a company that does hedge can expect its profit margins to fluctuate!

To illustrate this point, consider two manufacturers of gold jewelry, SafeandSure Company and TakeaChance Company. We assume that most companies in the industry do not hedge against movements in the price of gold and that TakeaChance Company is no exception. However, SafeandSure Company has decided to be different from its competitors and to use futures contracts to hedge its purchase of gold over the next 18 months. If the price of gold goes up, economic pressures will tend to lead to a corresponding increase in the wholesale price of jewelry, so that TakeaChance Company’s gross profit margin is unaffected. By contrast, SafeandSure Company’s profit margin will increase after the effects of the hedge have been taken into account. If the price of gold goes down, economic pressures will tend to lead to a corresponding decrease in the wholesale price of jewelry. Again, TakeaChance Company’s profit margin is unaffected. However, SafeandSure Company’s profit margin goes down. In extreme conditions,
<!-- page 76 -->

Table 3.1 Danger in hedging when competitors do not hedge.

<table><tbody><tr><td>Change in</td><td>Effect on price of</td><td>Effect on profits of</td><td>Effect on profits of</td></tr><tr><td>gold price</td><td>goldjewelry</td><td>TakeaChance Co.</td><td>SafeandSure Co.</td></tr><tr><td>Increase</td><td>Increase</td><td>None</td><td>Increase</td></tr><tr><td>Decrease</td><td>Decrease</td><td>None</td><td>Decrease</td></tr></tbody></table>

SafeandSure Company’s profit margin could become negative as a result of the ‘‘hedging’’ carried out! The situation is summarized in Table 3.1.

This example emphasizes the importance of looking at the big picture when hedging. All the implications of price changes on a company’s profitability should be taken into account in the design of a hedging strategy to protect against the price changes.

# Hedging Can Lead to a Worse Outcome

It is important to realize that a hedge using futures contracts can result in a decrease or an increase in a company’s profits relative to the position it would be in with no hedging. In the example involving the oil producer considered earlier, if the price of oil goes down, the company loses money on its sale of 1 million barrels of oil, and the futures position leads to an offsetting gain. The treasurer can be congratulated for having had the foresight to put the hedge in place. Clearly, the company is better off than it would be with no hedging. Other executives in the organization, it is hoped, will appreciate the contribution made by the treasurer. If the price of oil goes up, the company gains from its sale of the oil, and the futures position leads to an offsetting loss. The company is in a worse position than it would be with no hedging. Although the hedging decision was perfectly logical, the treasurer may in practice have a difficult time justifying it. Suppose that the price of oil at the end of the hedge is $89, so that the company loses $10 per barrel on the futures contract. We can imagine a conversation such as the following between the treasurer and the president:

President: This is terrible. We’ve lost $10 million in the futures market in the space of three months. How could it happen? I want a full explanation.

Treasurer: The purpose of the futures contracts was to hedge our exposure to the price of oil, not to make a profit. Don’t forget we made $10 million from the favorable effect of the oil price increases on our business.

President: What’s that got to do with it? That’s like saying that we do not need to worry when our sales are down in California because they are up in New York.

Treasurer: If the price of oil had gone down . . .

President: I don’t care what would have happened if the price of oil had gone down. The fact is that it went up. I really do not know what you were doing playing the futures markets like this. Our shareholders will expect us to have done particularly well this quarter. I’m going to have to explain to them that your actions reduced profits by $10 million. I’m afraid this is going to mean no bonus for you this year.
<!-- page 77 -->

# Business Snapshot 3.1 Hedging by Gold Mining Companies

It is natural for a gold mining company to consider hedging against changes in the price of gold. Typically it takes several years to extract all the gold from a mine. Once a gold mining company decides to go ahead with production at a particular mine, it has a big exposure to the price of gold. Indeed a mine that looks profitable at the outset could become unprofitable if the price of gold plunges.

Gold mining companies are careful to explain their hedging strategies to potential shareholders. Some gold mining companies do not hedge. They tend to attract shareholders who buy gold stocks because they want to benefit when the price of gold increases and are prepared to accept the risk of a loss from a decrease in the price of gold. Other companies choose to hedge. They estimate the number of ounces of gold they will produce each month for the next few years and enter into short futures or forward contracts to lock in the price for all or part of this.

Suppose you are Goldman Sachs and are approached by a gold mining company that wants to sell you a large amount of gold in 1 year at a fixed price. How do you set the price and then hedge your risk? The answer is that you can hedge by borrowing the gold from a central bank, selling it immediately in the spot market, and investing the proceeds at the risk-free rate. At the end of the year, you buy the gold from the gold mining company and use it to repay the central bank. The fixed forward price you set for the gold reflects the risk-free rate you can earn and the lease rate you pay the central bank for borrowing the gold.

Treasurer: That’s unfair. I was only . . .

President: Unfair! You are lucky not to be fired. You lost $10 million.

Treasurer: It all depends on how you look at it . . .

It is easy to see why many treasurers are reluctant to hedge! Hedging reduces risk for the company. However, it may increase risk for the treasurer if others do not fully understand what is being done. The only real solution to this problem involves ensuring that all senior executives within the organization fully understand the nature of hedging before a hedging program is put in place. Ideally, hedging strategies are set by a company’s board of directors and are clearly communicated to both the company’s management and the shareholders. (See Business Snapshot 3.1 for a discussion of hedging by gold mining companies.)

# 3.3 BASIS RISK

The hedges in the examples considered so far have been almost too good to be true. The hedger was able to identify the precise date in the future when an asset would be bought or sold. The hedger was then able to use futures contracts to remove almost all the risk arising from the price of the asset on that date. In practice, hedging is often not quite as straightforward as this. Some of the reasons are as follows:

1. The asset whose price is to be hedged may not be exactly the same as the asset underlying the futures contract.
<!-- page 78 -->

2. The hedger may be uncertain as to the exact date when the asset will be bought or sold.

3. The hedge may require the futures contract to be closed out before its delivery month.

These problems give rise to what is termed basis risk. This concept will now be explained.

# The Basis

The basis in a hedging situation is as follows:2

Basis ¼ Spot price of asset to be hedged 一 Futures price of contract used

If the asset to be hedged and the asset underlying the futures contract are the same, the basis should be zero at the expiration of the futures contract. Prior to expiration, the basis may be positive or negative. From Table 2.2, we see that, on May 14, 2013, the basis was negative for gold and positive for short maturity contracts on corn and soybeans.

As time passes, the spot price and the futures price for a particular month do not necessarily change by the same amount. As a result, the basis changes. An increase in the basis is referred to as a strengthening of the basis; a decrease in the basis is referred to as a weakening of the basis. Figure 3.1 illustrates how a basis might change over time in a situation where the basis is positive prior to expiration of the futures contract.

To examine the nature of basis risk, we will use the following notation:

$S _ { 1 } ;$ Spot price at time $t _ { 1 }$

$S _ { 2 } ;$ : Spot price at time $t _ { 2 }$

$F _ { 1 } ;$ : Futures price at time $t _ { 1 }$

$F _ { 2 } ;$ Futures price at time $t _ { 2 }$

$b _ { 1 } ;$ : Basis at time $t _ { 1 }$

$b _ { 2 } ;$ Basis at time $t _ { 2 } .$ .

Figure 3.1 Variation of basis over time.

![](../images/2c4945f7aaaa8ee0e0813f14d4da91792b3cd3c051cfd73b3018bf08dd37e26b.png)
<!-- page 79 -->

We will assume that a hedge is put in place at time $t _ { 1 }$ and closed out at time $t _ { 2 } .$ As an example, we will consider the case where the spot and futures prices at the time the hedge is initiated are $2.50 and $2.20, respectively, and that at the time the hedge is closed out they are $2.00 and $1.90, respectively. This means that $S_{1} = 2.50,   F_{1} = \dot{2}.20,$ , $S _ { 2 } = 2 . 0 0 ,$ , and $F _ { 2 } = 1 . 9 0$ .

From the definition of the basis, we have

$$
b _ { 1 } = S _ { 1 } - F _ { 1 } \quad \mathrm { a n d } \quad b _ { 2 } = S _ { 2 } - F _ { 2 }
$$

so that, in our example, $b _ { 1 } = 0 . 3 0$ and $b _ { 2 } = 0 . 1 0$ .

Consider first the situation of a hedger who knows that the asset will be sold at time $t _ { 2 }$ and takes a short futures position at time $t _ { 1 } .$ . The price realized for the asset is $S _ { 2 }$ and the profit on the futures position is $F _ { 1 } - F _ { 2 } .$ . The effective price that is obtained for the asset with hedging is therefore

$$
S _ { 2 } + F _ { 1 } - F _ { 2 } = F _ { 1 } + b _ { 2 }
$$

In our example, this is $2.30. The value of $F _ { 1 }$ is known at time $t _ { 1 } .$ . If $b _ { 2 }$ were also known at this time, a perfect hedge would result. The hedging risk is the uncertainty associated with $b _ { 2 }$ and is known as basis $r i s k$ . Consider next a situation where a company knows it will buy the asset at time $t _ { 2 }$ and initiates a long hedge at time $t _ { 1 } .$ . The price paid for the asset is $S _ { 2 }$ and the loss on the hedge is $F _ { 1 } - F _ { 2 }$ . The effective price that is paid with hedging is therefore

$$
S_{2}+F_{1}-F_{2}=F_{1}+b_{2}
$$

This is the same expression as before and is $2.30 in the example. The value of $F _ { 1 }$ is known at time $t _ { 1 } ,$ and the term $b _ { 2 }$ represents basis risk.

Note that basis changes can lead to an improvement or a worsening of a hedger’s position. Consider a company that uses a short hedge because it plans to sell the underlying asset. If the basis strengthens (i.e., increases) unexpectedly, the company’s position improves because it will get a higher price for the asset after futures gains or losses are considered; if the basis weakens (i.e., decreases) unexpectedly, the company’s position worsens. For a company using a long hedge because it plans to buy the asset, the reverse holds. If the basis strengthens unexpectedly, the company’s position worsens because it will pay a higher price for the asset after futures gains or losses are considered; if the basis weakens unexpectedly, the company’s position improves.

The asset that gives rise to the hedger’s exposure is sometimes different from the asset underlying the futures contract that is used for hedging. This is known as cross hedging and is discussed in the next section. It leads to an increase in basis risk. Define $S _ { 2 } ^ { * }$ as the price of the asset underlying the futures contract at time $t _ { 2 } .$ As before, $S _ { 2 }$ is the price of the asset being hedged at time $t _ { 2 } .$ . By hedging, a company ensures that the price that will be paid (or received) for the asset is

$$
S _ { 2 } + F _ { 1 } - F _ { 2 }
$$

This can be written as

$$
F _ { 1 } + ( S _ { 2 } ^ { * } - F _ { 2 } ) + ( S _ { 2 } - S _ { 2 } ^ { * } )
$$

The terms $S _ { 2 } ^ { * } - F _ { 2 }$ and $S _ { 2 } - S _ { 2 } ^ { * }$ represent the two components of the basis. The $S _ { 2 } ^ { * } - F _ { 2 }$ term is the basis that would exist if the asset being hedged were the same as the asset underlying the futures contract. The $S _ { 2 } - S _ { 2 } ^ { * }$ term is the basis arising from the difference between the two assets.
<!-- page 80 -->

# Choice of Contract

One key factor affecting basis risk is the choice of the futures contract to be used for hedging. This choice has two components:

1. The choice of the asset underlying the futures contract

2. The choice of the delivery month.

If the asset being hedged exactly matches an asset underlying a futures contract, the first choice is generally fairly easy. In other circumstances, it is necessary to carry out a careful analysis to determine which of the available futures contracts has futures prices that are most closely correlated with the price of the asset being hedged.

The choice of the delivery month is likely to be influenced by several factors. In the examples given earlier in this chapter, we assumed that, when the expiration of the hedge corresponds to a delivery month, the contract with that delivery month is chosen. In fact, a contract with a later delivery month is usually chosen in these circumstances. The reason is that futures prices are in some instances quite erratic during the delivery month. Moreover, a long hedger runs the risk of having to take delivery of the physical asset if the contract is held during the delivery month. Taking delivery can be expensive and inconvenient. (Long hedgers normally prefer to close out the futures contract and buy the asset from their usual suppliers.)

In general, basis risk increases as the time difference between the hedge expiration and the delivery month increases. A good rule of thumb is therefore to choose a delivery month that is as close as possible to, but later than, the expiration of the hedge. Suppose delivery months are March, June, September, and December for a futures contract on a particular asset. For hedge expirations in December, January, and February, the March contract will be chosen; for hedge expirations in March, April, and May, the June contract will be chosen; and so on. This rule of thumb assumes that there is sufficient liquidity in all contracts to meet the hedger’s requirements. In practice, liquidity tends to be greatest in short-maturity futures contracts. Therefore, in some situations, the hedger may be inclined to use shortmaturity contracts and roll them forward. This strategy is discussed later in the chapter.

# Example 3.1

It is March 1. A US company expects to receive 50 million Japanese yen at the end of July. Yen futures contracts on the CME Group have delivery months of March, June, September, and December. One contract is for the delivery of 12.5 million yen. The company therefore shorts four September yen futures contracts on March 1. When the yen are received at the end of July, the company closes out its position. We suppose that the futures price on March 1 in cents per yen is 0.9800 and that the spot and futures prices when the contract is closed out are 0.9200 and 0.9250, respectively.

The gain on the futures contract is 0:9 $800-0.9250=0.0550$ cents per yen. The basis is $0.9200-0.9250=-0.005$ 0 cents per yen when the contract is closed out. The effective price obtained in cents per yen is the final spot price plus the gain on the futures:

$$
0.9200+0.0550=0.9750
$$
<!-- page 81 -->

This can also be written as the initial futures price plus the final basis:

$$
0 . 9 8 0 0 + ( - 0 . 0 0 5 0 ) = 0 . 9 7 5 0
$$

The total amount received by the company for the 50 million yen is 50 X 0:00975 million dollars, or $487,500.

# Example 3.2

It is June 8 and a company knows that it will need to purchase 20,000 barrels of crude oil at some time in October or November. Oil futures contracts are currently traded for delivery every month on the NYMEX division of the CME Group and the contract size is 1,000 barrels. The company therefore decides to use the December contract for hedging and takes a long position in 20 December contracts. The futures price on June 8 is $88.00 per barrel. The company finds that it is ready to purchase the crude oil on November 10. It therefore closes out its futures contract on that date. The spot price and futures price on November 10 are $90.00 per barrel and $89.10 per barrel.

The gain on the futures contract is 89:10 一 88:00 ¼ $1:10 per barrel. The basis when the contract is closed out is 90:00 一 89:10 ¼ $0:90 per barrel. The effective price paid (in dollars per barrel) is the final spot price less the gain on the futures, or

$$
9 0 . 0 0 - 1 . 1 0 = 8 8 . 9 0
$$

This can also be calculated as the initial futures price plus the final basis,

$$
8 8 . 0 0 + 0 . 9 0 = 8 8 . 9 0
$$

The total price paid is $8 8 . 9 0 \times 2 0 { , } 0 0 0 = 5 1 { , } 7 7 8 { , } 0 0 0 .$ .

# 3.4 CROSS HEDGING

In Examples 3.1 and 3.2, the asset underlying the futures contract was the same as the asset whose price is being hedged. Cross hedging occurs when the two assets are different. Consider, for example, an airline that is concerned about the future price of jet fuel. Because jet fuel futures are not actively traded, it might choose to use heating oil futures contracts to hedge its exposure.

The hedge ratio is the ratio of the size of the position taken in futures contracts to the size of the exposure. When the asset underlying the futures contract is the same as the asset being hedged, it is natural to use a hedge ratio of 1.0. This is the hedge ratio we have used in the examples considered so far. For instance, in Example 3.2, the hedger’s exposure was on 20,000 barrels of oil, and futures contracts were entered into for the delivery of exactly this amount of oil.

When cross hedging is used, setting the hedge ratio equal to 1.0 is not always optimal. The hedger should choose a value for the hedge ratio that minimizes the variance of the value of the hedged position. We now consider how the hedger can do this.
<!-- page 82 -->

# Calculating the Minimum Variance Hedge Ratio

The minimum variance hedge ratio depends on the relationship between changes in the spot price and changes in the futures price. Define:

∆S: Change in spot price, S, during a period of time equal to the life of the hedge

∆F: Change in futures price, F, during a period of time equal to the life of the hedge.

We will denote the minimum variance hedge ratio by $h ^ { * } .$ . It can be shown that $h ^ { * }$ is the slope of the best-fit line from a linear regression of $\Delta S$ against $\Delta F$ (see Figure 3.2). This result is intuitively reasonable. We would expect $h ^ { * }$ to be the ratio of the average change in S for a particular change in $F .$ .

The formula for $h ^ { * }$ is:

$$
h ^ { * } = \rho \frac { \sigma _ { S } } { \sigma _ { F } }\tag{ð3:1Þ}
$$

where $\sigma _ { S }$ is the standard deviation of $\Delta S ,   \sigma _ { F }$ is the standard deviation of $\Delta F ,$ and $\rho$ is the coefficient of correlation between the two.

Equation (3.1) shows that the optimal hedge ratio is the product of the coefficient of correlation between ∆S and $\Delta F$ and the ratio of the standard deviation of $\Delta S$ to the standard deviation of $\Delta F .$ . Figure 3.3 shows how the variance of the value of the hedger’s position depends on the hedge ratio chosen.

$\operatorname { I f } \rho = 1$ and $\sigma _ { F } = \sigma _ { S } ,$ , the hedge ratio, $h ^ { * }$ , is 1.0. This result is to be expected, because in this case the futures price mirrors the spot price perfectly. If $\mathrm { ~ i ~ } \rho = 1$ and $\sigma _ { F } = 2 \sigma _ { S } ,$ the

Figure 3.2 Regression of change in spot price against change in futures price.

![](../images/76bb93435bd504b9519ad89267691879188323530fd9a17740dad5c0c562fc60.png)
<!-- page 83 -->

Figure 3.3 Dependence of variance of hedger’s position on hedge ratio.

![](../images/6c4921efad41fbb73cf4db5940487920a4caba0bc11ef54d3532461bcd8aff29.png)

hedge ratio $h ^ { * }$ is $0 . 5 .$ This result is also as expected, because in this case the futures price always changes by twice as much as the spot price. The hedge effectiveness can be defined as the proportion of the variance that is eliminated by hedging. This is the $R ^ { 2 }$ from the regression of $\Delta S$ against $\Delta F$ and equals $\rho ^ { 2 }$ .

The parameters $\rho ,$ $\sigma _ { F } ,$ , and $\sigma _ { S }$ in equation (3.1) are usually estimated from historical data on $\Delta S$ and $\Delta F$ . (The implicit assumption is that the future will in some sense be like the past.) $\mathbf { A }$ number of equal nonoverlapping time intervals are chosen, and the values of ∆S and $\Delta F$ for each of the intervals are observed. Ideally, the length of each time interval is the same as the length of the time interval for which the hedge is in effect. In practice, this sometimes severely limits the number of observations that are available, and a shorter time interval is used.

# Optimal Number of Contracts

To calculate the number of contracts that should be used in hedging, define:

$Q _ { A } \colon$ Size of position being hedged (units)

$Q _ { F } \colon$ Size of one futures contract (units)

$N ^ { * }$ : Optimal number of futures contracts for hedging.

The futures contracts should be on $h ^ { * } Q _ { A }$ units of the asset. The number of futures contracts required is therefore given by

$$
N ^ { * }   =   \frac { h ^ { * } Q _ { A } } { Q _ { F } }\tag{ð3:2Þ}
$$

Example 3.3 shows how the results in this section can be used by an airline hedging the purchase of jet fuel.3
<!-- page 84 -->

# Example 3.3

An airline expects to purchase 2 million gallons of jet fuel in 1 month and decides to use heating oil futures for hedging. We suppose that Table 3.2 gives, for 15 successive months, data on the change, $\Delta S ,$ in the jet fuel price per gallon and the corresponding change, $\Delta F ,$ in the futures price for the contract on heating oil that would be used for hedging price changes during the month. In this case, the usual formulas for calculating standard deviations and correlations give $\sigma _ { F } = 0 . 0 3 1 3 ,   \sigma _ { S } = 0 . 0 2 6 3 ,$ , and $\rho = 0 . 9 2 8$ :

From equation (3.1), the minimum variance hedge ratio, $h ^ { * } ,$ is therefore

$$
0 . 9 2 8 \times \cfrac { 0 . 0 2 6 3 } { 0 . 0 3 1 3 } = 0 . 7 8
$$

Each heating oil contract traded by the CME Group is on 42,000 gallons of heating oil. From equation (3.2), the optimal number of contracts is

$$
\frac { 0 . 7 8 \times 2 { , } 0 0 0 { , } 0 0 0 } { 4 2 { , } 0 0 0 }
$$

which is 37 when rounded to the nearest whole number.

Table 3.2 Data to calculate minimum variance hedge ratio when heating oil futures contract is used to hedge purchase of jet fuel.

<table><tr><td>Month i</td><td>Change in heating oil futures price per gallon $( = \Delta F )$</td><td>Change in jet fuel price per gallon $( = \Delta S )$</td></tr><tr><td>1</td><td>0.021</td><td>0.029</td></tr><tr><td>2</td><td>0.035</td><td>0.020</td></tr><tr><td>3</td><td>0.046</td><td>0.044</td></tr><tr><td>4</td><td>0.001</td><td>0.008</td></tr><tr><td>5</td><td>0.044</td><td>0.026</td></tr><tr><td>6</td><td>0.029</td><td>0.019</td></tr><tr><td>7</td><td>0.026</td><td>0.010</td></tr><tr><td>8</td><td>0.029</td><td>0.007</td></tr><tr><td>9</td><td>0.048</td><td>0.043</td></tr><tr><td>10</td><td>0.006</td><td>0.011</td></tr><tr><td>11</td><td>0.036</td><td>0.036</td></tr><tr><td>12</td><td>0.011</td><td>0.018</td></tr><tr><td>13</td><td>0.019</td><td>0.009</td></tr><tr><td>14</td><td>0.027</td><td>0.032</td></tr><tr><td>15</td><td>0.029</td><td>0.023</td></tr></table>
<!-- page 85 -->

# Tailing the Hedge

The analysis we have given so far is correct if we are using forward contracts to hedge. This is because in that case we are interested in how closely correlated the change in the forward price is with the change in the spot price over the life of the hedge.

When futures contracts are used for hedging, there is daily settlement and series of one-day hedges. To reflect this, analysts sometimes calculate the correlation between percentage one-day changes in the futures and spot prices. We will denote this correlation by $\hat { \rho } ,$ and define $\hat { \sigma } _ { S }$ and $\hat { \sigma } _ { F }$ as the standard deviations of percentage oneday changes in spot and futures prices.

If S and F are the current spot and futures prices, the standard deviations of one-day price changes are $\hat { S \sigma _ { S } }$ and $F \hat { \sigma } _ { F }$ and from equation (3.1) the one-day hedge ratio is

$$
\hat { \rho } \frac { S \hat { \sigma } _ { S } } { F \hat { \sigma } _ { F } }
$$

From equation (3.2), the number of contracts needed to hedge over the next day is

$$
N ^ { * } = \hat { \rho } \frac { S \hat { \sigma } _ { S } Q _ { A } } { F \hat { \sigma } _ { F } Q _ { F } }
$$

Using this result is sometimes referred to as tailing the hedge.4 We can write the result as

$$
N ^ { * } = \hat { h } \frac { V _ { A } } { V _ { F } }\tag{ð3:3Þ}
$$

where $V _ { A }$ is the dollar value of the position being hedged $( = S Q _ { A } ) ,$ , $V _ { F }$ is the dollar value of one futures contract $( = F Q _ { F } )$ and $\hat { h }$ is defined similarly to $h ^ { * }$ as

$$
\hat { h } = \hat { \rho } \frac { \hat { \sigma } _ { S } } { \hat { \sigma } _ { F } }
$$

In theory this result suggests that we should change the futures position every day to reflect the latest values of $V _ { A }$ and $V _ { F } .$ In practice, day-to-day changes in the hedge are very small and usually ignored.

# 3.5 STOCK INDEX FUTURES

We now move on to consider stock index futures and how they are used to hedge or manage exposures to equity prices.

A stock index tracks changes in the value of a hypothetical portfolio of stocks. The weight of a stock in the portfolio at a particular time equals the proportion of the hypothetical portfolio invested in the stock at that time. The percentage increase in the stock index over a small interval of time is set equal to the percentage increase in the value of the hypothetical portfolio. Dividends are usually not included in the calculation so that the index tracks the capital gain/loss from investing in the portfolio.5
<!-- page 86 -->

If the hypothetical portfolio of stocks remains fixed, the weights assigned to individual stocks in the portfolio do not remain fixed. When the price of one particular stock in the portfolio rises more sharply than others, more weight is automatically given to that stock. Sometimes indices are constructed from a hypothetical portfolio consisting of one of each of a number of stocks. The weights assigned to the stocks are then proportional to their market prices, with adjustments being made when there are stock splits. Other indices are constructed so that weights are proportional to market capitalization (stock price X number of shares outstanding). The underlying portfolio is then automatically adjusted to reflect stock splits, stock dividends, and new equity issues.

# Stock Indices

Table 3.3 shows futures prices for contracts on three different stock indices on May 14, 2013.

The Dow Jones Industrial Average is based on a portfolio consisting of 30 blue-chip stocks in the United States. The weights given to the stocks are proportional to their prices. The CME Group trades two futures contracts on the index. One is on $10 times the index. The other (the Mini DJ Industrial Average) is on $5 times the index. The Mini contract trades most actively.

The Standard & Poor’s 500 (S&P 500) Index is based on a portfolio of 500 different stocks: 400 industrials, 40 utilities, 20 transportation companies, and 40 financial institutions. The weights of the stocks in the portfolio at any given time are proportional to their market capitalizations. The stocks are those of large publicly held companies that trade on NYSE Euronext or Nasdaq OMX. The CME Group trades two futures contracts on the S&P 500. One is on $250 times the index; the other (the Mini S&P 500 contract) is on $50 times the index. The Mini contract trades most actively.

The Nasdaq-100 is based on 100 stocks using the National Association of Securities Dealers Automatic Quotations Service. The CME Group trades two futures contracts.

Table 3.3 Index futures quotes as reported by the CME Group on May 14, 2013.

<table><tr><td></td><td>Open</td><td>High</td><td>Low</td><td>Prior settlement</td><td>Last trade</td><td>Change</td><td>Volume</td></tr><tr><td>Mini Dow</td><td colspan="2">Mini Dow Jones Industrial Average, $5 times index</td><td colspan="2">ge, $5 times index</td><td colspan="3"></td></tr><tr><td>June 2013</td><td>15055</td><td>15159</td><td>15013</td><td>15057</td><td>15152</td><td>þ95</td><td>88,510</td></tr><tr><td>Sept. 2013</td><td>14982</td><td>15089</td><td>14947</td><td>14989</td><td>15081</td><td>þ92</td><td>34</td></tr><tr><td>Mini S&amp;P</td><td colspan="2">Mini S&amp;P 500, $50 times index</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>June 2013</td><td>1630.75</td><td>1647.50</td><td>1626.50</td><td>1630.75</td><td>1646.00</td><td>þ15.25</td><td>1,397,446</td></tr><tr><td>Sept. 2013</td><td>1625.00</td><td>1641.50</td><td>1620.50</td><td>1625.00</td><td>1640.00</td><td>þ15.00</td><td>4,360</td></tr><tr><td>Dec. 2013</td><td>1619.75</td><td>1635.00</td><td>1615.75</td><td>1618.50</td><td>1633.75</td><td>þ15.25</td><td>143</td></tr><tr><td>Mini NASI</td><td colspan="2">Mini NASDAQ-100, $20 times index</td><td>ndex</td><td></td><td colspan="3"></td></tr><tr><td>June 2013</td><td>2981.25</td><td>3005.00</td><td>2971.25</td><td>2981.00</td><td>2998.00</td><td>þ17.00</td><td>126,821</td></tr><tr><td>Sept. 2013</td><td>2979.50</td><td>2998.00</td><td>2968.00</td><td>2975.50</td><td>2993.00</td><td>þ17.50</td><td>337</td></tr></table>
<!-- page 87 -->

One is on $100 times the index; the other (the Mini Nasdaq-100 contract) is on $20 times the index. The Mini contract trades most actively.

As mentioned in Chapter 2, futures contracts on stock indices are settled in cash, not by delivery of the underlying asset. All contracts are marked to market to either the opening price or the closing price of the index on the last trading day, and the positions are then deemed to be closed. For example, contracts on the S&P 500 are closed out at the opening price of the S&P 500 index on the third Friday of the delivery month.

# Hedging an Equity Portfolio

Stock index futures can be used to hedge a well-diversified equity portfolio. Define:

$V _ { A } \colon$ : Current value of the portfolio

$V _ { F } \colon$ Current value of one futures contract (the futures price times the contract size).

If the portfolio mirrors the index, the optimal hedge ratio can be assumed to be 1.0 and equation (3.3) shows that the number of futures contracts that should be shorted is

$$
N ^ { * } =   \frac { V _ { A } } { V _ { F } }\tag{ð3:4Þ}
$$

Suppose, for example, that a portfolio worth $5,050,000 mirrors the S&P 500. The index futures price is 1,010 and each futures contract is on $250 times the index. In this case $V _ { A } = 5 { , } 0 5 0 { , } 0 0 0$ and $V _ { F } = 1 { , } 0 1 0 \times 2 5 0 = 2 5 2 { , } 5 0 0$ , so that 20 contracts should be shorted to hedge the portfolio.

When the portfolio does not mirror the index, we can use the capital asset pricing model (see the appendix to this chapter). The parameter beta (β) from the capital asset pricing model is the slope of the best-fit line obtained when excess return on the portfolio over the risk-free rate is regressed against the excess return of the index over the risk-free rate. When $\beta = 1 . 0 ,$ , the return on the portfolio tends to mirror the return on the index; when $\beta = 2 . 0 ,$ , the excess return on the portfolio tends to be twice as great as the excess return on the index; when $\beta = 0 . 5 ,$ , it tends to be half as great; and so on.

A portfolio with a $\beta$ of 2.0 is twice as sensitive to movements in the index as a portfolio with a beta 1.0. It is therefore necessary to use twice as many contracts to hedge the portfolio. Similarly, a portfolio with a beta of 0.5 is half as sensitive to market movements as a portfolio with a beta of 1.0 and we should use half as many contracts to hedge it. In general,

$$
N ^ { * } = \beta \frac { V _ { A } } { V _ { F } }\tag{ð3:5Þ}
$$

This formula assumes that the maturity of the futures contract is close to the maturity of the hedge.

Comparing equation (3.5) with equation (3.3), we see that they imply ${ \hat { h } } = \beta .$ This is not surprising. The hedge ratio h^ is the slope of the best-fit line when percentage oneday changes in the portfolio are regressed against percentage one-day changes in the futures price of the index. Beta $( \beta )$ is the slope of the best-fit line when the return from the portfolio is regressed against the return for the index.
<!-- page 88 -->

We illustrate that this formula gives good results by extending our earlier example. Suppose that a futures contract with 4 months to maturity is used to hedge the value of a portfolio over the next 3 months in the following situation:

$$
\begin{aligned}& Value of  \$\&\mathrm{P} 500  index =1, \\&\$\&\mathrm{P} 500  future price =1, \\& Value of portfolio =\$5, 050, 000 \\&\$\&\mathrm{k} \& -free interest rate =4\%   per annum  \\&\$\mathrm{Dividend yield}   on index =1\%   per annum  \\&\$\mathrm{eta}   of portfolio =1.5\end{aligned}
$$

One futures contract is for delivery of $250 times the index. As before, $V _ { F } =$ $2 5 0 \times 1 { , } 0 1 0 = 2 5 2 { , } 5 0 0$ . From equation (3.5), the number of futures contracts that should be shorted to hedge the portfolio is

$$
1.5 \times \frac{5,050,000}{252,500} = 30
$$

Suppose the index turns out to be 900 in 3 months and the futures price is 902. The gain from the short futures position is then

$$
30 \times (1010 - 902) \times 250 = \$810{,}000
$$

The loss on the index is 10%. The index pays a dividend of $1 \%$ per annum, or 0.25% per 3 months. When dividends are taken into account, an investor in the index would therefore earn —9.75% over the 3-month period. Because the portfolio has a $\beta$ of 1.5, the capital asset pricing model gives

$$
\begin{aligned} { \mathsf { E x p e c t e d ~ r e t u r n ~ o n ~ p o r t f o l i o - R i s k - f r e e ~ i n t e r e s t ~ r a t e } } \\ { } & { { } = 1 . 5 \times ( \mathsf { R e t u r n ~ o n ~ i n d e x - R i s k - f r e e ~ i n t e r e s t ~ r a t e } ) } \\ \end{aligned}
$$

The risk-free interest rate is approximately 1% per 3 months. It follows that the expected return (%) on the portfolio during the 3 months when the 3-month return on the index

Table 3.4 Performance of stock index hedge.

<table><tr><td>Value of index in three months:</td><td>900</td><td>950</td><td>1,000</td><td>1,050</td><td>1,100</td></tr><tr><td>Futures price of index today:</td><td>1,010</td><td>1,010</td><td>1,010</td><td>1,010</td><td>1,010</td></tr><tr><td>Futures price of index in three months:</td><td>902</td><td>952</td><td>1,003</td><td>1,053</td><td>1,103</td></tr><tr><td>Gain on futures position ($):</td><td>810,000</td><td>435,000</td><td>52,500</td><td>-322,500</td><td>-697,500</td></tr><tr><td>Return on market:</td><td>9.750% 6</td><td>-4.750%</td><td>0.250%</td><td>5.250%</td><td>10.250%</td></tr><tr><td>Expected return on portfolio:</td><td>-15.125%</td><td>-7.625%</td><td>-0.125%</td><td>7.375%</td><td>14.875%</td></tr><tr><td>Expected portfolio value in three</td><td>months including dividends ($): 4,286,187 4,664,937 5,043,687 5,422,437 5,801,187</td><td>4,664,937</td><td>5,043,687</td><td>5,422,437</td><td>5,801,187</td></tr><tr><td>Total value of position in three months ($):</td><td>5,096,187</td><td>5,099,937</td><td>5,096,187</td><td>5,099,937</td><td>5,103,687</td></tr></table>
<!-- page 89 -->

$$
1.0+\left[1.5\times\left(-9.75-1.0\right)\right]=-15.125
$$

The expected value of the portfolio (inclusive of dividends) at the end of the 3 months is therefore

$$
\S 5 { , } 0 5 0 { , } 0 0 0 \times ( 1 - 0 . 1 5 1 2 5 ) = \S 4 { , } 2 8 6 { , } 1 8 7
$$

It follows that the expected value of the hedger’s position, including the gain on the hedge, is

$$
\S 4 , 2 8 6 , 1 8 7 + \S 8 1 0 , 0 0 0 = \S 5 , 0 9 6 , 1 8 7
$$

Table 3.4 summarizes these calculations together with similar calculations for other values of the index at maturity. It can be seen that the total expected value of the hedger’s position in 3 months is almost independent of the value of the index.

The only thing we have not covered in this example is the relationship between futures prices and spot prices. We will see in Chapter 5 that the 1,010 assumed for the futures price today is roughly what we would expect given the interest rate and dividend we are assuming. The same is true of the futures prices in 3 months shown in Table 3.4.6

# Reasons for Hedging an Equity Portfolio

Table 3.4 shows that the hedging procedure results in a value for the hedger’s position at the end of the 3-month period being about 1% higher than at the beginning of the 3-month period. There is no surprise here. The risk-free rate is 4% per annum, or 1% per 3 months. The hedge results in the investor’s position growing at the risk-free rate.

It is natural to ask why the hedger should go to the trouble of using futures contracts. To earn the risk-free interest rate, the hedger can simply sell the portfolio and invest the proceeds in a risk-free instrument.

One answer to this question is that hedging can be justified if the hedger feels that the stocks in the portfolio have been chosen well. In these circumstances, the hedger might be very uncertain about the performance of the market as a whole, but confident that the stocks in the portfolio will outperform the market (after appropriate adjustments have been made for the beta of the portfolio). A hedge using index futures removes the risk arising from market moves and leaves the hedger exposed only to the performance of the portfolio relative to the market. This will be discussed further shortly. Another reason for hedging may be that the hedger is planning to hold a portfolio for a long period of time and requires short-term protection in an uncertain market situation. The alternative strategy of selling the portfolio and buying it back later might involve unacceptably high transaction costs.

# Changing the Beta of a Portfolio

In the example in Table 3.4, the beta of the hedger’s portfolio is reduced to zero so that the hedger’s expected return is almost independent of the performance of the index.
<!-- page 90 -->

Sometimes futures contracts are used to change the beta of a portfolio to some value other than zero. Continuing with our earlier example:

$$
\mathrm{S}\&\mathrm{P}\ 500\ \mathrm{index}=1,000
$$

$$
\mathrm { S \& P ~ 5 0 0 ~ f u t u r e s ~ p r i c e = 1 , } 0 1 0
$$

$$
\mathrm { V a l u e ~ o f ~ p o r t f o l i o } = \mathtt { S 5 , } 0 5 0 \mathtt { , } 0 0 0
$$

$$
\mathrm { B e t a ~ o f ~ p o r t f o l i o } = 1 . 5
$$

As before, $V _ { F } = 2 5 0 \times 1 { , } 0 1 0 = 2 5 2 { , } 5 0$ 00 and a complete hedge requires

$$
1.5 \times \frac{5,050,000}{252,500} = 30
$$

contracts to be shorted. To reduce the beta of the portfolio from 1.5 to 0.75, the number of contracts shorted should be 15 rather than 30; to increase the beta of the portfolio to 2.0, a long position in 10 contracts should be taken; and so on. In general, to change the beta of the portfolio from $\beta$ to $\beta ^ { * }$ , where $\boldsymbol { \beta } > \boldsymbol { \beta } ^ { * }$ , a short position in

$$
( \beta - \beta ^ { * } ) \frac { V _ { A } } { V _ { F } }
$$

contracts is required. When $\boldsymbol { \beta } < \boldsymbol { \beta } ^ { * }$ , a long position in

$$
( \beta ^ { * } - \beta ) \frac { V _ { A } } { V _ { F } }
$$

contracts is required.

# Locking in the Benefits of Stock Picking

Suppose you consider yourself to be good at picking stocks that will outperform the market. You own a single stock or a small portfolio of stocks. You do not know how well the market will perform over the next few months, but you are confident that your portfolio will do better than the market. What should you do?

You should short $\beta V _ { A } / V _ { F }$ index futures contracts, where $\beta$ is the beta of your portfolio, $V _ { A }$ is the total value of the portfolio, and $V _ { F }$ is the current value of one index futures contract. If your portfolio performs better than a well-diversified portfolio with the same beta, you will then make money.

Consider an investor who in April holds 20,000 shares of a company, each worth $100. The investor feels that the market will be very volatile over the next three months but that the company has a good chance of outperforming the market. The investor decides to use the August futures contract on the S&P 500 to hedge the market’s return during the threemonth period. The $\beta$ of the company’s stock is estimated at 1.1. Suppose that the current futures price for the August contract on the S&P 500 is 1,500. Each contract is for delivery of $250 times the index. In this case, $V_{A}=20,000\times100=2,000,000$ and $V_{F}=1,500\times250=375{,}000.$ . The number of contracts that should be shorted is therefore

$$
1.1 \times \frac{2,000,000}{375,000} = 5.87
$$

Rounding to the nearest integer, the investor shorts 6 contracts, closing out the position in July. Suppose the company’s stock price falls to $90 and the futures price
<!-- page 91 -->

of the S&P 500 falls to 1,300. The investor loses ${ 2 0 , } 0 0 0 \times ( \mathbb { S } 1 0 0 - \mathbb { S } 9 0 ) = \mathbb { S } 2 0 0 { , } 0 0 0$ on the stock, while gaining $6 \times 2 5 0 \times ( 1 { , } 5 0 0 - 1 { , } 3 0 0 ) = 5 3 0 0 { , } 0 0 0$ on the futures contracts.

The overall gain to the investor in this case is $100,000 because the company’s stock price did not go down by as much as a well-diversified portfolio with a $\beta$ of 1.1. If the market had gone up and the company’s stock price went up by more than a portfolio with a $\beta$ of 1.1 (as expected by the investor), then a profit would be made in this case as well.

# 3.6 STACK AND ROLL

Sometimes the expiration date of the hedge is later than the delivery dates of all the futures contracts that can be used. The hedger must then roll the hedge forward by closing out one futures contract and taking the same position in a futures contract with a later delivery date. Hedges can be rolled forward many times. The procedure is known as stack and roll. Consider a company that wishes to use a short hedge to reduce the risk associated with the price to be received for an asset at time T. If there are futures contracts 1, 2, 3, ..., n (not all necessarily in existence at the present time) with progressively later delivery dates, the company can use the following strategy:

Time $t _ { 1 } ;$ Short futures contract 1

Time $t _ { 2 } ;$ Close out futures contract 1

Short futures contract 2

Time $t _ { 3 } ;$ Close out futures contract 2

Short futures contract 3

Time $t _ { n } ;$ Close out futures contract $n - 1$

Short futures contract n

Time T: Close out futures contract n.

Suppose that in April 2014 a company realizes that it will have 100,000 barrels of oil to sell in June 2015 and decides to hedge its risk with a hedge ratio of 1.0. (In this example, we do not make the ‘‘tailing’’ adjustment described in Section 3.4.) The current spot price is $89. Although futures contracts are traded with maturities stretching several years into the future, we suppose that only the first six delivery months have sufficient liquidity to meet the company’s needs. The company therefore shorts 100 October 2014 contracts. In September 2014, it rolls the hedge forward into the March 2015 contract. In February 2015, it rolls the hedge forward again into the July 2015 contract.

Table 3.5 Data for the example on rolling oil hedge forward.

<table><tr><td>Date</td><td>$A p r$ . 2014</td><td>Sept. 2014</td><td>Feb. 2015</td><td>June 2015</td></tr><tr><td>Oct. 2014 futures price</td><td>88.20</td><td>87.40</td><td></td><td></td></tr><tr><td>Mar. 2015 futures price</td><td></td><td>87.00</td><td>86.50</td><td></td></tr><tr><td>July 2015 futures price</td><td></td><td></td><td>86.30</td><td>85.90</td></tr><tr><td>Spot price</td><td>89.00</td><td></td><td></td><td>86.00</td></tr></table>
<!-- page 92 -->

# Business Snapshot 3.2 Metallgesellschaft: Hedging Gone Awry

Sometimes rolling hedges forward can lead to cash flow pressures. The problem was illustrated dramatically by the activities of a German company, Metallgesellschaft (MG), in the early 1990s.

MG sold a huge volume of 5- to 10-year heating oil and gasoline fixed-price supply contracts to its customers at 6 to 8 cents above market prices. It hedged its exposure with long positions in short-dated futures contracts that were rolled forward. As it turned out, the price of oil fell and there were margin calls on the futures positions. Considerable short-term cash flow pressures were placed on MG. The members of MG who devised the hedging strategy argued that these short-term cash outflows were offset by positive cash flows that would ultimately be realized on the long-term fixed-price contracts. However, the company’s senior management and its bankers became concerned about the huge cash drain. As a result, the company closed out all the hedge positions and agreed with its customers that the fixed-price contracts would be abandoned. The outcome was a loss to MG of $1.33 billion.

One possible outcome is shown in Table 3.5. The October 2014 contract is shorted at $88.20 per barrel and closed out at $87.40 per barrel for a profit of $0.80 per barrel; the March 2015 contract is shorted at $87.00 per barrel and closed out at $86.50 per barrel for a profit of $0.50 per barrel. The July 2015 contract is shorted at $86.30 per barrel and closed out at $85.90 per barrel for a profit of $0.40 per barrel. The final spot price is $86.

The dollar gain per barrel of oil from the short futures contracts is

$$
( 8 8 . 2 0 - 8 7 . 4 0 ) + ( 8 7 . 0 0 - 8 6 . 5 0 ) + ( 8 6 . 3 0 - 8 5 . 9 0 ) = 1 . 7 0
$$

The oil price declined from $89 to $86. Receiving only $1.70 per barrel compensation for a price decline of $3.00 may appear unsatisfactory. However, we cannot expect total compensation for a price decline when futures prices are below spot prices. The best we can hope for is to lock in the futures price that would apply to a June 2015 contract if it were actively traded.

In practice, a company usually has an exposure every month to the underlying asset and uses a 1-month futures contract for hedging because it is the most liquid. Initially it enters into (‘‘stacks’’) sufficient contracts to cover its exposure to the end of its hedging horizon. One month later, it closes out all the contracts and ‘‘rolls’’ them into new 1-month contracts to cover its new exposure, and so on.

As described in Business Snapshot 3.2, a German company, Metallgesellschaft, followed this strategy in the early 1990s to hedge contracts it had entered into to supply commodities at a fixed price. It ran into difficulties because the prices of the commodities declined so that there were immediate cash outflows on the futures and the expectation of eventual gains on the contracts. This mismatch between the timing of the cash flows on hedge and the timing of the cash flows from the position being hedged led to liquidity problems that could not be handled. The moral of the story is that potential liquidity problems should always be considered when a hedging strategy is being planned.
<!-- page 93 -->

# SUMMARY

This chapter has discussed various ways in which a company can take a position in futures contracts to offset an exposure to the price of an asset. If the exposure is such that the company gains when the price of the asset increases and loses when the price of the asset decreases, a short hedge is appropriate. If the exposure is the other way round (i.e., the company gains when the price of the asset decreases and loses when the price of the asset increases), a long hedge is appropriate.

Hedging is a way of reducing risk. As such, it should be welcomed by most executives. In reality, there are a number of theoretical and practical reasons why companies do not hedge. On a theoretical level, we can argue that shareholders, by holding well-diversified portfolios, can eliminate many of the risks faced by a company. They do not require the company to hedge these risks. On a practical level, a company may find that it is increasing rather than decreasing risk by hedging if none of its competitors does so. Also, a treasurer may fear criticism from other executives if the company makes a gain from movements in the price of the underlying asset and a loss on the hedge.

An important concept in hedging is basis risk. The basis is the difference between the spot price of an asset and its futures price. Basis risk arises from uncertainty as to what the basis will be at maturity of the hedge.

The hedge ratio is the ratio of the size of the position taken in futures contracts to the size of the exposure. It is not always optimal to use a hedge ratio of 1.0. If the hedger wishes to minimize the variance of a position, a hedge ratio different from 1.0 may be appropriate. The optimal hedge ratio is the slope of the best-fit line obtained when changes in the spot price are regressed against changes in the futures price.

Stock index futures can be used to hedge the systematic risk in an equity portfolio. The number of futures contracts required is the beta of the portfolio multiplied by the ratio of the value of the portfolio to the value of one futures contract. Stock index futures can also be used to change the beta of a portfolio without changing the stocks that make up the portfolio.

When there is no liquid futures contract that matures later than the expiration of the hedge, a strategy known as stack and roll may be appropriate. This involves entering into a sequence of futures contracts. When the first futures contract is near expiration, it is closed out and the hedger enters into a second contract with a later delivery month. When the second contract is close to expiration, it is closed out and the hedger enters into a third contract with a later delivery month; and so on. The result of all this is the creation of a long-dated futures contract by trading a series of short-dated contracts.

# FURTHER READING

Adam, T., S. Dasgupta, and S. Titman. ‘‘Financial Constraints, Competition, and Hedging in Industry Equilibrium,’’ Journal of Finance, 62, 5 (October 2007): 2445–73.

Adam, T. and C.S. Fernando. ‘‘Hedging, Speculation, and Shareholder Value,’’ Journal of Financial Economics, 81, 2 (August 2006): 283–309.

Allayannis, G., and J. Weston. ‘‘The Use of Foreign Currency Derivatives and Firm Market Value,’’ Review of Financial Studies, 14, 1 (Spring 2001): 243–76.
<!-- page 94 -->

Brown, G. W. ‘‘Managing Foreign Exchange Risk with Derivatives.’’ Journal of Financial Economics, 60 (2001): 401–48.

Campbell, J. Y., K. Serfaty-de Medeiros, and L.M. Viceira. ‘‘Global Currency Hedging,’’ Journal of Finance, 65, 1 (February 2010): 87–121.

Campello, M., C. Lin, Y. Ma, and H. Zou. ‘‘The Real and Financial Implications of Corporate Hedging,’’ Journal of Finance, 66, 5 (October 2011): 1615–47.

Cotter, J., and J. Hanly. ‘‘Hedging: Scaling and the Investor Horizon,’’ Journal of Risk, 12, 2 (Winter 2009/2010): 49–77.

Culp, C. and M. H. Miller. ‘‘Metallgesellschaft and the Economics of Synthetic Storage,’’ Journal of Applied Corporate Finance, 7, 4 (Winter 1995): 62–76.

Edwards, F. R. and M. S. Canter. ‘‘The Collapse of Metallgesellschaft: Unhedgeable Risks, Poor Hedging Strategy, or Just Bad Luck?’’ Journal of Applied Corporate Finance, 8, 1 (Spring 1995): 86–105.

Graham, J. R. and C.W. Smith, Jr. ‘‘Tax Incentives to Hedge,’’ Journal of Finance, 54, 6 (1999): 2241–62.

Haushalter, G. D. ‘‘Financing Policy, Basis Risk, and Corporate Hedging: Evidence from Oil and Gas Producers,’’ Journal of Finance, 55, 1 (2000): 107–52.

Jin, Y., and P. Jorion. ‘‘Firm Value and Hedging: Evidence from US Oil and Gas Producers,’’ Journal of Finance, 61, 2 (April 2006): 893–919.

Mello, A. S. and J. E. Parsons. ‘‘Hedging and Liquidity,’’ Review of Financial Studies, 13 (Spring 2000): 127–53.

Neuberger, A. J. ‘‘Hedging Long-Term Exposures with Multiple Short-Term Futures Contracts,’’ Review of Financial Studies, 12 (1999): 429–59.

Petersen, M. A. and S. R. Thiagarajan, ‘‘Risk Management and Hedging: With and Without Derivatives,’’ Financial Management, 29, 4 (Winter 2000): 5–30.

Rendleman, R. ‘‘A Reconciliation of Potentially Conflicting Approaches to Hedging with Futures,’’ Advances in Futures and Options, 6 (1993): 81–92.

Stulz, R. M. ‘‘Optimal Hedging Policies,’’ Journal of Financial and Quantitative Analysis, 19 (June 1984): 127–40.

Tufano, P. ‘‘Who Manages Risk? An Empirical Examination of Risk Management Practices in the Gold Mining Industry,’’ Journal of Finance, 51, 4 (1996): 1097–1138.

# Practice Questions (Answers in Solutions Manual)

3.1. Under what circumstances are (a) a short hedge and (b) a long hedge appropriate?

3.2. Explain what is meant by basis risk when futures contracts are used for hedging.

3.3. Explain what is meant by a perfect hedge. Does a perfect hedge always lead to a better outcome than an imperfect hedge? Explain your answer.

3.4. Under what circumstances does a minimum variance hedge portfolio lead to no hedging at all?

3.5. Give three reasons why the treasurer of a company might not hedge the company’s exposure to a particular risk.

3.6. Suppose that the standard deviation of quarterly changes in the prices of a commodity is $0.65, the standard deviation of quarterly changes in a futures price on the commodity is $0.81, and the coefficient of correlation between the two changes is 0.8. What is the optimal hedge ratio for a 3-month contract? What does it mean?
<!-- page 95 -->

3.7. A company has a $20 million portfolio with a beta of 1.2. It would like to use futures contracts on a stock index to hedge its risk. The index futures price is currently standing at 1080, and each contract is for delivery of $250 times the index. What is the hedge that minimizes risk? What should the company do if it wants to reduce the beta of the portfolio to 0.6?

3.8. In the corn futures contract traded on an exchange, the following delivery months are available: March, May, July, September, and December. Which of the available contracts should be used for hedging when the expiration of the hedge is in (a) June, (b) July, and (c) January.

3.9. Does a perfect hedge always succeed in locking in the current spot price of an asset for a future transaction? Explain your answer.

3.10. Explain why a short hedger’s position improves when the basis strengthens unexpectedly and worsens when the basis weakens unexpectedly.

3.11. Imagine you are the treasurer of a Japanese company exporting electronic equipment to the United States. Discuss how you would design a foreign exchange hedging strategy and the arguments you would use to sell the strategy to your fellow executives.

3.12. Suppose that in Example 3.2 of Section 3.3 the company decides to use a hedge ratio of 0.8. How does the decision affect the way in which the hedge is implemented and the result?

3.13. ‘‘If the minimum variance hedge ratio is calculated as 1.0, the hedge must be perfect.’’ Is this statement true? Explain your answer.

3.14. ‘‘If there is no basis risk, the minimum variance hedge ratio is always $1 . 0 . ^ { \circ }$ Is this statement true? Explain your answer.

3.15. ‘‘For an asset where futures prices are usually less than spot prices, long hedges are likely to be particularly attractive.’’ Explain this statement.

3.16. The standard deviation of monthly changes in the spot price of live cattle is (in cents per pound) 1.2. The standard deviation of monthly changes in the futures price of live cattle for the closest contract is 1.4. The correlation between the futures price changes and the spot price changes is 0.7. It is now October 15. A beef producer is committed to purchasing 200,000 pounds of live cattle on November 15. The producer wants to use the December live cattle futures contracts to hedge its risk. Each contract is for the delivery of 40,000 pounds of cattle. What strategy should the beef producer follow?

3.17. A corn farmer argues ‘‘I do not use futures contracts for hedging. My real risk is not the price of corn. It is that my whole crop gets wiped out by the weather.’’ Discuss this viewpoint. Should the farmer estimate his or her expected production of corn and hedge to try to lock in a price for expected production?

3.18. On July 1, an investor holds 50,000 shares of a certain stock. The market price is $30 per share. The investor is interested in hedging against movements in the market over the next month and decides to use the September Mini S&P 500 futures contract. The index futures price is currently 1,500 and one contract is for delivery of $50 times the index. The beta of the stock is 1.3. What strategy should the investor follow? Under what circumstances will it be profitable?

3.19. Suppose that in Table 3.5 the company decides to use a hedge ratio of 1.5. How does the decision affect the way the hedge is implemented and the result?
<!-- page 96 -->

3.20. A futures contract is used for hedging. Explain why the daily settlement of the contract can give rise to cash-flow problems.

3.21. An airline executive has argued: ‘‘There is no point in our using oil futures. There is just as much chance that the price of oil in the future will be less than the futures price as there is that it will be greater than this price.’’ Discuss the executive’s viewpoint.

3.22. Suppose that the 1-year gold lease rate is 1.5% and the 1-year risk-free rate is 5.0%. Both rates are compounded annually. Use the discussion in Business Snapshot 3.1 to calculate the maximum 1-year gold forward price Goldman Sachs should quote to the gold-mining company when the spot price is $1,200.

3.23. The expected return on the S&P 500 is 12% and the risk-free rate is 5%. What is the expected return on an investment with a beta of (a) 0.2, (b) 0.5, and (c) 1.4?

# Further Questions

3.24. It is now June. A company knows that it will sell 5,000 barrels of crude oil in September. It uses the October CME Group futures contract to hedge the price it will receive. Each contract is on 1,000 barrels of ‘‘light sweet crude.’’ What position should it take? What price risks is it still exposed to after taking the position?

3.25. Sixty futures contracts are used to hedge an exposure to the price of silver. Each futures contract is on 5,000 ounces of silver. At the time the hedge is closed out, the basis is $0.20 per ounce. What is the effect of the basis on the hedger’s financial position if (a) the trader is hedging the purchase of silver and (b) the trader is hedging the sale of silver?

3.26. A trader owns 55,000 units of a particular asset and decides to hedge the value of her position with futures contracts on another related asset. Each futures contract is on 5,000 units. The spot price of the asset that is owned is $28 and the standard deviation of the change in this price over the life of the hedge is estimated to be $0.43. The futures price of the related asset is $27 and the standard deviation of the change in this over the life of the hedge is $0.40. The coefficient of correlation between the spot price change and futures price change is 0.95.

(a) What is the minimum variance hedge ratio?

(b) Should the hedger take a long or short futures position?

(c) What is the optimal number of futures contracts with no tailing of the hedge? (d) What is the optimal number of futures contracts with tailing of the hedge?

3.27. A company wishes to hedge its exposure to a new fuel whose price changes have a 0.6 correlation with gasoline futures price changes. The company will lose $1 million for each 1 cent increase in the price per gallon of the new fuel over the next three months. The new fuel’s price changes have a standard deviation that is 50% greater than price changes in gasoline futures prices. If gasoline futures are used to hedge the exposure, what should the hedge ratio be? What is the company’s exposure measured in gallons of the new fuel? What position, measured in gallons, should the company take in gasoline futures? How many gasoline futures contracts should be traded? Each contract is on 42,000 gallons.

3.28. A portfolio manager has maintained an actively managed portfolio with a beta of 0.2. During the last year, the risk-free rate was 5% and equities performed very badly providing a return of —30%. The portfolio manager produced a return of -10% and claims that in the circumstances it was a good performance. Discuss this claim.
<!-- page 97 -->

3.29. The following table gives data on monthly changes in the spot price and the futures price for a certain commodity. Use the data to calculate a minimum variance hedge ratio.

<table><tr><td>Spot price change Futures price change</td><td>þ0.50 þ0.56</td><td>þ0.61 þ0.63</td><td>0.22 0.12</td><td>0.35 0.44</td><td>þ0.79 þ0.60</td></tr><tr><td>Spot price change</td><td>þ0.04</td><td>þ0.15</td><td>þ0.70</td><td>0.51</td><td>0.41</td></tr><tr><td>Futures price change</td><td>0.06</td><td>þ0.01</td><td>þ0.80</td><td>0.56</td><td>0.46</td></tr></table>

3.30. It is July 16. A company has a portfolio of stocks worth $100 million. The beta of the portfolio is 1.2. The company would like to use the December futures contract on a stock index to change the beta of the portfolio to 0.5 during the period July 16 to November 16. The index futures price is currently 1,000 and each contract is on $250 times the index. (a) What position should the company take?

(b) Suppose that the company changes its mind and decides to increase the beta of the portfolio from 1.2 to 1.5. What position in futures contracts should it take?

3.31. A fund manager has a portfolio worth $50 million with a beta of 0.87. The manager is concerned about the performance of the market over the next 2 months and plans to use 3-month futures contracts on the S&P 500 to hedge the risk. The current level of the index is 1,250, one contract is on 250 times the index, the risk-free rate is 6% per annum, and the dividend yield on the index is 3% per annum. The current 3-month futures price is 1,259.

(a) What position should the fund manager take to hedge all exposure to the market over the next 2 months?

(b) Calculate the effect of your strategy on the fund manager’s returns if the index in 2 months is 1,000, 1,100, 1,200, 1,300, and 1,400. Assume that the 1-month futures price is 0.25% higher than the index level at this time.

3.32. It is now October 2014. A company anticipates that it will purchase 1 million pounds of copper in each of February 2015, August 2015, February 2016, and August 2016. The company has decided to use the futures contracts traded in the COMEX division of the CME Group to hedge its risk. One contract is for the delivery of 25,000 pounds of copper. The initial margin is $2,000 per contract and the maintenance margin is $1,500 per contract. The company’s policy is to hedge 80% of its exposure. Contracts with maturities up to 13 months into the future are considered to have sufficient liquidity to meet the company’s needs. Devise a hedging strategy for the company. (Do not make the ‘‘tailing’’ adjustment described in Section 3.4.)

Assume the market prices (in cents per pound) today and at future dates are as in the following table. What is the impact of the strategy you propose on the price the company pays for copper? What is the initial margin requirement in October 2014? Is the company subject to any margin calls?

<table><tr><td>Date</td><td>Oct. 2014</td><td>Feb. 2015</td><td>Aug. 2015</td><td>Feb. 2016</td><td>Aug. 2016</td></tr><tr><td>Spot price</td><td>372.00</td><td>369.00</td><td>365.00</td><td>377.00</td><td>388.00</td></tr><tr><td>Mar. 2014 futures price</td><td>372.30</td><td>369.10</td><td></td><td></td><td></td></tr><tr><td>Sept. 2014 futures price</td><td>372.80</td><td>370.20</td><td>364.80</td><td></td><td></td></tr><tr><td>Mar. 2015 futures price</td><td></td><td>370.70</td><td>364.30</td><td>376.70</td><td></td></tr><tr><td>Sept. 2015 futures price</td><td></td><td></td><td>364.20</td><td>376.50</td><td>388.20</td></tr></table>
<!-- page 98 -->

# APPENDIX

# CAPITAL ASSET PRICING MODEL

The capital asset pricing model (CAPM) is a model that can be used to relate the expected return from an asset to the risk of the return. The risk in the return from an asset is divided into two parts. Systematic risk is risk related to the return from the market as a whole and cannot be diversified away. Nonsystematic risk is risk that is unique to the asset and can be diversified away by choosing a large portfolio of different assets. CAPM argues that the return should depend only on systematic risk. The CAPM formula is7

$$
\mathrm { E x p e c t e d ~ r e t u r n ~ o n ~ a s s e t } = R _ { F } + \beta ( R _ { M } - R _ { F } )\tag{3A:1Þ}
$$

where $R _ { M }$ is the return on the portfolio of all available investments, $R _ { F }$ is the return on a risk-free investment, and $\beta$ (the Greek letter beta) is a parameter measuring systematic risk.

The return from the portfolio of all available investments, $R _ { M } ,$ is referred to as the return on the market and is usually approximated as the return on a well-diversified stock index such as the S&P 500. The beta (β) of an asset is a measure of the sensitivity of its returns to returns from the market. It can be estimated from historical data as the slope obtained when the excess return on the asset over the risk-free rate is regressed against the excess return on the market over the risk-free rate. When $\beta = 0 ,$ , an asset’s returns are not sensitive to returns from the market. In this case, it has no systematic risk and equation (3A.1) shows that its expected return is the risk-free rate; when $\beta = 0 . 5 ,$ the excess return on the asset over the risk-free rate is on average half of the excess return of the market over the risk-free rate; when $\beta = 1$ , the expected return on the asset equals to the return on the market; and so on.

Suppose that the risk-free rate $R _ { F }$ is $5 \%$ and the return on the market is 13%. Equation (3A.1) shows that, when the beta of an asset is zero, its expected return is 5%. When $\beta = 0 . 7 5 ,$ , its expected return is $0.05+0.75\times(0.13-0.05)=0.11,$ , or 11%.

The derivation of CAPM requires a number of assumptions.8 In particular:

1. Investors care only about the expected return and standard deviation of the return from an asset.

2. The returns from two assets are correlated with each other only because of their correlation with the return from the market. This is equivalent to assuming that there is only one factor driving returns.

3. Investors focus on returns over a single period and that period is the the same for all investors.

4. Investors can borrow and lend at the same risk-free rate.

5. Tax does not influence investment decisions.

6. All investors make the same estimates of expected returns, standard deviations of returns, and correlations betweeen returns.
<!-- page 99 -->

These assumptions are at best only approximately true. Nevertheless CAPM has proved to be a useful tool for portfolio managers and is often used as a benchmark for assessing their performance.

When the asset is an individual stock, the expected return given by equation (3A.1) is not a particularly good predictor of the actual return. But, when the asset is a welldiversified portfolio of stocks, it is a much better predictor. As a result, the equation

$$
 Return on diversityifid portfolio  = R_{F} + \beta(R_{M} - R_{F})
$$

can be used as a basis for hedging a diversified portfolio, as described in Section 3.5. The $\beta$ in the equation is the beta of the portfolio. It can be calculated as the weighted average of the betas of the stocks in the portfolio.
