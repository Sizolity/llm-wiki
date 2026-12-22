<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 815-828 | Chapter 35. Real options -->

<!-- page 815 -->

# Real Options

Up to now we have been almost entirely concerned with the valuation of financial assets. In this chapter we explore how the ideas we have developed can be extended to assess capital investment opportunities in real assets such as land, buildings, plant, and equipment. Often there are options embedded in these investment opportunities (the option to expand the investment, the option to abandon the investment, the option to defer the investment, and so on.) These options are very difficult to value using traditional capital investment appraisal techniques. The approach known as real options attempts to deal with this problem using option pricing theory.

The chapter starts by explaining the traditional approach to evaluating investments in real assets and shows how difficult it is to correctly value embedded options when this approach is used. It then explains how the risk-neutral valuation approach can be extended to handle the valuation of real assets and presents a number of examples illustrating the application of the approach in different situations.

# 35.1 CAPITAL INVESTMENT APPRAISAL

The traditional approach to valuing a potential capital investment project is the ‘‘net present value’’ (NPV) approach. The NPV of a project is the present value of its expected future incremental cash flows. The discount rate used to calculate the present value is a ‘‘risk-adjusted’’ discount rate, chosen to reflect the risk of the project. As the riskiness of the project increases, the discount rate also increases.

As an example, consider an investment that costs $100 million and will last 5 years. The expected cash inflow in each year (in the real world) is estimated to be $25 million. If the risk-adjusted discount rate is 12% (with continuous compounding), the net present value of the investment is (in millions of dollars)

$$
-100+25e^{-0.12\times 1}+25e^{-0.12\times 2}+25e^{-0.12\times 3}+25e^{-0.12\times 4}+25e^{-0.12\times 5}=-11.53
$$

A negative NPV, such as the one we have just calculated, indicates that the project will reduce the value of the company to its shareholders and should not be undertaken. A positive NPV would indicate that the project should be undertaken because it will increase shareholder wealth.
<!-- page 816 -->

The risk-adjusted discount rate should be the return required by the company, or the company’s shareholders, on the investment. This can be calculated in a number of ways. One approach often recommended involves the capital asset pricing model (see the appendix to Chapter 3). The steps are as follows:

1. Take a sample of companies whose main line of business is the same as that of the project being contemplated.

2. Calculate the betas of the companies and average them to obtain a proxy beta for the project.

3. Set the required rate of return equal to the risk-free rate plus the proxy beta times the excess return of the market portfolio over the risk-free rate.

One problem with the traditional NPV approach is that many projects contain embedded options. Consider, for example, a company that is considering building a plant to manufacture a new product. Often the company has the option to abandon the project if things do not work out well. It may also have the option to expand the plant if demand for the output exceeds expectations. These options usually have quite different risk characteristics from the base project and require different discount rates.

To understand the problem here, return to the example at the beginning of Chapter 13. This involved a stock whose current price is $20. In three months the price will be either $22 or $18. Risk-neutral valuation shows that the value of a three-month call option on the stock with a strike price of 21 is 0.633. Footnote 1 of Chapter 13 shows that if the expected return required by investors on the stock in the real world is 16% then the expected return required on the call option is 42.6%. A similar analysis shows that if the option is a put rather than a call the expected return required on the option is -52.5%. These analyses mean that if the traditional NPV approach were used to value the call option the correct discount rate would be 42.6%, and if it were used to value a put option the correct discount rate would be —52.5%. There is no easy way of estimating these discount rates. (We know them only because we are able to value the options another way.) Similarly, there is no easy way of estimating the risk-adjusted discount rates appropriate for cash flows when they arise from abandonment, expansion, and other options. This is the motivation for exploring whether the risk-neutral valuation principle can be applied to options on real assets as well as to options on financial assets.

Another problem with the traditional NPV approach lies in the estimation of the appropriate risk-adjusted discount rate for the base project (i.e., the project without embedded options). The companies that are used to estimate a proxy beta for the project in the three-step procedure above have expansion options and abandonment options of their own. Their betas reflect these options and may not therefore be appropriate for estimating a beta for the base project.

# 35.2 EXTENSION OF THE RISK-NEUTRAL VALUATION FRAMEWORK

In Section 28.1 the market price of risk for a variable $\theta$ was defined as

$$
\lambda   =   \frac { \mu - r } { \sigma }
$$

 ð35:1Þ

where $r$ is the risk-free rate, $\mu$ is the return on a traded security dependent only on $\theta ,$
<!-- page 817 -->

and $\sigma$ is its volatility. As shown in Section 28.1, the market price of risk, λ, does not depend on the particular traded security chosen.

Suppose that a real asset depends on several variables $\theta _ { i } \; ( i = 1 , 2 , \dots )$ . Let $m _ { i }$ and $s _ { i }$ be the expected growth rate and volatility of $\theta _ { i }$ so that

$$
d \theta _ { i } / \theta _ { i } = m _ { i }   d t + s _ { i }   d z _ { i }
$$

where $z _ { i }$ is a Wiener process. Define $\lambda _ { i }$ as the market price of risk of $\theta _ { i } .$ . Risk-neutral valuation can be extended to show that any asset dependent on the $\theta _ { i }$ can be valued $\mathrm { b y ^ { 1 } }$

1. Reducing the expected growth rate of each $\theta _ { i }$ from $m _ { i }$ to $m _ { i } - \lambda _ { i } s _ { i }$

2. Discounting cash flows at the risk-free rate.

# Example 35.1

The cost of renting commercial real estate in a certain city is quoted as the amount that would be paid per square foot per year in a new 5-year rental agreement. The current cost is $30 per square foot. The expected growth rate of the cost is 12% per annum, the volatility of the cost is 20% per annum, and its market price of risk is 0.3. A company has the opportunity to pay $1 million now for the option to rent 100,000 square feet at $35 per square foot for a 5-year period starting in 2 years. The risk-free rate is 5% per annum (assumed constant). Define V as the quoted cost per square foot of office space in 2 years. Assume that rent is paid annually in advance. The payoff from the option is

$$
1 0 0 { , } 0 0 0 A \operatorname* { m a x } ( V - 3 5 , 0 )
$$

where A is an annuity factor given by

$$
A = 1 + 1 \times e^{- 0.05 \times 1} + 1 \times e^{- 0.05 \times 2} + 1 \times e^{- 0.05 \times 3} + 1 \times e^{- 0.05 \times 4} = 4.5355
$$

The expected payoff in a risk-neutral world is therefore

$$
1 0 0 { , } 0 0 0 \times 4 . 5 3 5 5 \times \hat { E } [ \operatorname* { m a x } ( V - 3 5 { , } 0 ) ] = 4 5 3 { , } 5 5 0 \times \hat { E } [ \operatorname* { m a x } ( V - 3 5 { , } 0 ) ]
$$

where $\hat { E }$ denotes expectations in a risk-neutral world. Using the result in equation (15A.1), this is

$$
4 5 3 , 5 5 0 [ \hat { E } ( V ) N ( d _ { 1 } ) - 3 5 N ( d _ { 2 } ) ]
$$

where

$$
d_{1}=\frac{\ln[\hat{E}(V)/35]+0.2^{2}\times2/2}{0.2\sqrt{2}} \quad \text { and } \quad d_{2}=\frac{\ln[\hat{E}(V)/35]-0.2^{2}\times2/2}{0.2\sqrt{2}}
$$

The expected growth rate in the cost of commercial real estate in a risk-neutral world is $m - \lambda s ,$ , where m is the real-world growth rate, s is the volatility, and λ is the market price of risk. In this case, $m = 0 . 1 2 ,   s = 0 . 2 ,$ and $\lambda = 0 . 3 ,$ , so that the expected risk-neutral growth rate is 0.06, or $6 \%$ , per year. It follows that $\hat{E}(V)=30e^{0.06 \times 2}=33.82$ . Substituting this in the expression above gives the expected payoff in a risk-neutral world as $1.5015 million. Discounting at the
<!-- page 818 -->

risk-free rate the value of the option is $1 . 5 0 1 5 e ^ { - 0 . 0 5 \times 2 } = \S 1 . 3 5 8 6$ million. This shows that it is worth paying $1 million for the option.

# 35.3 ESTIMATING THE MARKET PRICE OF RISK

The real-options approach to evaluating an investment avoids the need to estimate riskadjusted discount rates in the way described in Section 35.1, but it does require market price of risk parameters for all stochastic variables. When historical data are available for a particular variable, its market price of risk can be estimated using the capital asset pricing model. To show how this is done, we consider an investment asset dependent solely on the variable and define:

$\mu ;$ Expected return of the investment asset

σ: Volatility of the return of the investment asset

λ: Market price of risk of the variable

$\rho ;$ Instantaneous correlation between the percentage changes in the variable and returns on a broad index of stock market prices

$\mu _ { m } :$ : Expected return on broad index of stock market prices

$\sigma _ { m }$ : Volatility of return on the broad index of stock market prices

$r ;$ Short-term risk-free rate

Because the investment asset is dependent solely on the market variable, the instantaneous correlation between its return and the broad index of stock market prices is also $\rho .$ From a continuous-time version of the capital asset pricing model, which is presented in the appendix to Chapter 3,2

$$
\mu - r = \frac { \rho \sigma } { \sigma _ { m } } ( \mu _ { m } - r )
$$

From equation (35.1), another expression for $\mu - r$ is

It follows that

$$
\begin{aligned}\mu - r &= \lambda \sigma \\\lambda = & \frac{\rho}{\sigma_m} (\mu_m - r)\end{aligned}\tag{35:2Þ}
$$

This equation can be used to estimate $\lambda .$

# Example 35.2

A historical analysis of company’s sales, quarter by quarter, show that percentage changes in sales have a correlation of 0.3 with returns on the S&P 500 index. The volatility of the S&P 500 is 20% per annum and based on historical data the expected excess return of the S&P 500 over the risk-free rate is 5%. Equation (35.2) estimates the market price of risk for the company’s sales as

$$
\cfrac { 0 . 3 } { 0 . 2 } \times 0 . 0 5 = 0 . 0 7 5
$$
<!-- page 819 -->

When no historical data are available for the particular variable under consideration, other similar variables can sometimes be used as proxies. For example, if a plant is being constructed to manufacture a new product, data can be collected on the sales of other similar products. The correlation of the new product with the market index can then be assumed to be the same as that of these other products. In some cases, the estimate of ρ in equation (35.2) must be based on subjective judgment. If an analyst is convinced that a particular variable is unrelated to the performance of a market index, its market price of risk should be set to zero.

For some variables, it is not necessary to estimate the market price of risk because the process followed by a variable in a risk-neutral world can be estimated directly. For example, if the variable is the price of an investment asset, its total return in a riskneutral world is the risk-free rate. If the variable is the short-term interest rate r, Chapter 31 shows how a risk-neutral process can be estimated from the initial term structure of interest rates.

For commodities, futures prices can be used to estimate the risk-neutral process, as discussed in Chapter 34. Example 34.2 provides a simple application of the real options approach by using futures prices to evaluate an investment involving the breeding of cattle.

# 35.4 APPLICATION TO THE VALUATION OF A BUSINESS

Traditional methods of business valuation, such as applying a price/earnings multiplier to current earnings, do not work well for new businesses. Typically a company’s earnings are negative during its early years as it attempts to gain market share and establish relationships with customers. The company must be valued by estimating future earnings and cash flows under different scenarios.

The real options approach can be useful in this situation. A model relating the company’s future cash flows to variables such as the sales growth rates, variable costs as a percent of sales, fixed costs, and so on, is developed. For key variables, a risk-neutral stochastic process is estimated as outlined in the previous two sections. A Monte Carlo simulation is then carried out to generate alternative scenarios for the net cash flows per year in a risk-neutral world. It is likely that under some of these scenarios the company does very well and under others it becomes bankrupt and ceases operations. (The simulation must have a built in rule for determining when bankruptcy happens.) The value of the company is the present value of the expected cash flow in each year using the risk-free rate for discounting. Business Snapshot 35.1 gives an example of the application of the approach to Amazon.com.

# 35.5 EVALUATING OPTIONS IN AN INVESTMENT OPPORTUNITY

As already mentioned, most investment projects involve options. These options can add considerable value to the project and are often either ignored or valued incorrectly. Examples of the options embedded in projects are:

1. Abandonment options. This is an option to sell or close down a project. It is an American put option on the project’s value. The strike price of the option is the
<!-- page 820 -->

# Business Snapshot 35.1 Valuing Amazon.com

One of the earliest published attempts to value a company using the real options approach was Schwartz and Moon (2000), who considered Amazon.com at the end of 1999. They assumed the following stochastic processes for the company’s sales revenue R and its revenue growth rate $\mu ;$

$$
\frac { d R } { R } = \mu   d t + \sigma ( t )   d z _ { 1 }
$$

$$
d \mu = \kappa ( \bar { \mu } - \mu )   d t + \eta ( t )   d z _ { 2 }
$$

They assumed that the two Wiener processes $d z _ { 1 }$ and $d z _ { 2 }$ were uncorrelated and made reasonable assumptions about $\sigma ( t ) ,$ η(t), κ, and $\bar { \mu }$ based on available data.

They assumed the cost of goods sold would be 75% of sales, other variable expenses would be 19% of sales, and fixed expenses would be $75 million per quarter. The initial sales level was $356 million, the initial tax loss carry forward was $559 million, and the tax rate was assumed to be 35%. The market price of risk for R was estimated from historical data using the approach described in the previous section. The market price of risk for $\mu$ was assumed to be zero.

The time horizon for the analysis was 25 years and the terminal value of the company was assumed to be ten times pretax operating profit. The initial cash position was $906 million and the company was assumed to go bankrupt if the cash balance became negative.

Different future scenarios were generated in a risk-neutral world using Monte Carlo simulation. The evaluation of the scenarios involved taking account of the possible exercise of convertible bonds and the possible exercise of employee stock options. The value of the company to the share holders was calculated as the present value of the net cash flows discounted at the risk-free rate.

Using these assumptions, Schwartz and Moon provided an estimate of the value of Amazon. com’s shares at the end of 1999 equal to $12.42. The market price at the time was $76.125 (although it declined sharply in 2000). One of the key advantages of the real-options approach is that it identifies the key assumptions. Schwartz and Moon found that the estimated share value was very sensitive to $\eta ( t ) ,$ , the volatility of the growth rate. This was an important source of optionality. A small increase in $\eta ( t )$ leads to more optionality and a big increase in the value of Amazon.com shares.

liquidation (or resale) value of the project less any closing-down costs. When the liquidation value is low, the strike price can be negative. Abandonment options mitigate the impact of very poor investment outcomes and increase the initial valuation of a project.

2. Expansion options. This is the option to make further investments and increase the output if conditions are favorable. It is an American call option on the value of additional capacity. The strike price of the call option is the cost of creating this additional capacity discounted to the time of option exercise. The strike price often depends on the initial investment. If management initially choose to build capacity in excess of the expected level of output, the strike price can be relatively small.
<!-- page 821 -->

3. Contraction options. This is the option to reduce the scale of a project’s operation. It is an American put option on the value of the lost capacity. The strike price is the present value of the future expenditures saved as seen at the time of exercise of the option.

4. Options to defer. One of the most important options open to a manager is the option to defer a project. This is an American call option on the value of the project.

5. Options to extend life. Sometimes it is possible to extend the life of an asset by paying a fixed amount. This is a European call option on the asset’s future value.

# Illustration

As an example of the evaluation of an investment with embedded options, consider a company that has to decide whether to invest $15 million to extract 6 million units of a commodity from a certain source at the rate of 2 million units per year for 3 years. The fixed costs of operating the equipment are $6 million per year and the variable costs are $17 per unit of the commodity extracted. We assume that the risk-free interest rate is 10% per annum for all maturities, that the spot price of the commodity is $20, and that the 1-, 2-, and 3-year futures prices are $22, $23, and $24, respectively.

# Evaluation with No Embedded Options

First consider the case where the project has no embedded options. The expected prices of the commodity in 1, 2, and 3 years’ time in a risk-neutral world are $22, $23, and $24, respectively. The expected payoff from the project (in millions of dollars) in a risk-neutral world can be calculated from the cost data as 4.0, 6.0, and 8.0 in years 1, 2, and 3, respectively. The value of the project is therefore

$$
-15.0+4.0e^{-0.1\times1}+6.0e^{-0.1\times2}+8.0e^{-0.1\times3}=-0.54
$$

This analysis indicates that the project should not be undertaken because it would reduce shareholder wealth by 0.54 million.

# Use of a Tree

We now assume that the spot price of the commodity follows the process

$$
d \ln S = [ \theta ( t ) - a \ln S ]   d t + \sigma   d z\tag{ð35:3Þ}
$$

where $a = 0 . 1$ and $\sigma = 0 . 2 .$ . In Section 34.4, we showed how a tree can be constructed for commodity prices using the same example as the one considered here. The tree is shown in Figure 35.1 (which is the same as Figure 34.2). The process represented by the tree is consistent with the process assumed for S, the assumed values of a and σ, and the assumed 1-, 2-, and 3-year futures prices.

We do not need to use a tree to value the project when there are no embedded options. (We have already shown that the base value of the project without options is $-0.54.)$ However, before we move on to consider options, it will be instructive, as well as useful for future calculations, for us to use the tree to value the project in the absence of embedded options and verify that we get the same answer as that obtained earlier.
<!-- page 822 -->

Figure 35.1 Tree for spot price of a commodity: $p _ { u } , p _ { m } ,$ , and $p _ { d }$ are the probabilities of ‘‘up $^ { \circ \circ } ,$ ‘‘middl $\mathsf { e } ^ { \flat \flat }$ , and ‘‘down’’ movements from a node.

![](../images/5dd38428e7b38fe13561f72d25febfe32068b819aa8f93ae5be0fe2cd6509d28.png)

<table><tr><td>Node:</td><td>A</td><td>B</td><td>C</td><td>D</td><td>E</td><td>F</td><td>G</td><td>H</td><td>I</td></tr><tr><td>$p _ { u } \colon$</td><td>0.1667</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.8867</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.0867</td></tr><tr><td>$p _ { m } \colon$ :</td><td>0.6666</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td></tr><tr><td>$p _ { d } ;$</td><td>0.1667</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.0867</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.8867</td></tr></table>

Figure 35.2 shows the value of the project at each node of Figure 35.1. Consider, for example, node H. There is a 0.2217 probability that the commodity price at the end of the third year is 22.85, so that the third-year profit is $2 \times 22.85 - 2 \times 17 - 6 = 5.70.$ . Similarly, there is a 0.6566 probability that the commodity price at the end of the third year is 16.16, so that the profit is $- 7 . 6 8$ and there is a 0.1217 probability that the commodity price at the end of the third year is 11.43, so that the profit is -17.14. The value of the project at node H in Figure 35.2 is therefore

$$
[0.2217 \times 5.70 + 0.6566 \times (-7.68) + 0.1217 \times (-17.14)]e^{-0.1 \times 1} = -5.31
$$

As another example, consider node C. There is a 0.1667 chance of moving to node F where the commodity price is 31.37. The second year cash flow is then

$$
2 \times 31.37 - 2 \times 17 - 6 = 22.74
$$

The value of subsequent cash flows at node F is 21.42. The total value of the project if we move to node F is therefore $21.42 + 22.74 = 44.16$ . Similarly the total value of the project if we move to nodes G and H are 10.35 and —13.93, respectively. The value of the project at node C is therefore

$$
[0.1667 \times 44.16 + 0.6666 \times 10.35 + 0.1667 \times (-13.93)]e^{-0.1 \times 1} = 10.80
$$

Figure 35.2 shows that the value of the project at the initial node A is 14.46. When the initial investment is taken into account the value of the project is therefore -0.54. This is in agreement with our earlier calculations.
<!-- page 823 -->

Figure 35.2 Valuation of base project with no embedded options: $p _ { u } ,   p _ { m } ,$ and $p _ { d }$ are the probabilities of $ \text{" } \mathrm{up} \text{" },$ , ‘‘middle’’, and ‘‘down’’ movements from a node.

![](../images/78dadf546dfe76b53dfbdb6ff7aa6f03ebb7439b382cd58b037cc44efce7a57d.png)

<table><tr><td>Node:</td><td>A</td><td>B</td><td>C</td><td>D</td><td>E</td><td>F</td><td>G</td><td>H</td><td>I</td></tr><tr><td>$p _ { u } \colon$</td><td>0.1667</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.8867</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.0867</td></tr><tr><td>$p _ { m } \colon$</td><td>0.6666</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td></tr><tr><td>$p _ { d } ;$</td><td>0.1667</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.0867</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.8867</td></tr></table>

# Option to Abandon

Suppose now that the company has the option to abandon the project at any time. We suppose that there is no salvage value and no further payments are required once the project has been abandoned. Abandonment is an American put option with a strike price of zero and is valued in Figure 35.3. The put option should not be exercised at nodes E, F, and G because the value of the project is positive at these nodes. It should be exercised at nodes H and I. The value of the put option is 5.31 and 13.49 at nodes H and I, respectively. Rolling back through the tree, the value of the abandonment put option at node D if it is not exercised is

$$
(0.1217 \times 13.49 + 0.6566 \times 5.31 + 0.2217 \times 0)e^{-0.1 \times 1} = 4.64
$$

The value of exercising the put option at node D is 9.65. This is greater than 4.64, and so the put should be exercised at node D. The value of the put option at node $\mathrm { ~ C ~ i s ~ }$

$$
[ 0 . 1 6 6 7 \times 0 + 0 . 6 6 6 6 \times 0 + 0 . 1 6 6 7 \times ( 5 . 3 1 ) ] e ^ { - 0 . 1 \times 1 } = 0 . 8 0
$$

and the value at node A is

$$
(0.1667 \times 0 + 0.6666 \times 0.80 + 0.1667 \times 9.65)e^{-0.1 \times 1} = 1.94
$$

The abandonment option is therefore worth $1.94 million. It increases the value of the project from —$0.54 million $\mathrm { t o } \pm \S 1 . 4 0$ million. A project that was previously unattractive now has a positive value to shareholders.
<!-- page 824 -->

Figure 35.3 Valuation of option to abandon the project: $p _ { u } , p _ { m } ,$ and $p _ { d }$ are the probabilities of $ \text{" }  up  \text{" },$ ‘‘middle’’, and ‘‘down’’ movements from a node.

![](../images/4f46db8f7f2799000dee8222b4d1a33c0eb04efd759939c1266f131632e890b1.png)

<table><tr><td>Node:</td><td>A</td><td>B</td><td>C</td><td>D</td><td>E</td><td>F</td><td>G</td><td>H</td><td>I</td></tr><tr><td>$p _ { u } \colon$</td><td>0.1667</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.8867</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.0867</td></tr><tr><td>$p _ { m } \colon$</td><td>0.6666</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td></tr><tr><td>$p _ { d } ;$</td><td>0.1667</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.0867</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.8867</td></tr></table>

# Option to Expand

Suppose next that the company has no abandonment option. Instead it has the option at any time to increase the scale of the project by 20%. The cost of doing this is $2 million. Production increases from 2.0 to 2.4 million units per year. Variable costs remain $17 per unit and fixed costs increase by 20% from $6.0 million to $7.2 million. This is an American call option to buy 20% of the base project in Figure 35.2 for $2 million. The option is valued in Figure 35.4. At node E, the option should be exercised. The payoff is $0.2 \times 42.24 - 2 = \bar{6}.45$ . At node F, it should also be exercised for a payoff of $\widehat{0.2} \times 21.42 - 2 = 2.28$ . At nodes G, H, and I, the option should not be exercised. At node B, exercising is worth more than waiting and the option is worth $0.2 \times 38.32 - 2 =$ 5:66. At node C, if the option is not exercised, it is worth

$$
(0.1667 \times 2.28 + 0.6666 \times 0.00 + 0.1667 \times 0.00)e^{-0.1 \times 1} = 0.34
$$

If the option is exercised, it is worth $0.2 \times 10.80 - 2 = 0.16.$ . The option should therefore not be exercised at node C. At node A, if not exercised, the option is worth

$$
(0.1667 \times 5.66 + 0.6666 \times 0.34 + 0.1667 \times 0.00)e^{-0.1 \times 1} = 1.06
$$

If the option is exercised it is worth $0.2 \times 14.46 - 2 = 0.89$ . Early exercise is therefore not optimal at node A. In this case, the option increases the value of the project from $-0.5\bar{4}  to +0.52.$ . Again we find that a project that previously had a negative value now has a positive value.
<!-- page 825 -->

Figure 35.4 Valuation of option to expand the project: $p _ { u } ,$ , $p _ { m } ,$ , and $p _ { d }$ are the probabilities of ‘‘up’’, ‘‘middle’’, and ‘‘down’’ movements from a node.

![](../images/c47243067b6567384d8350e2dbdbbfd63a231802829b10ae7136889501d11ac9.png)

<table><tr><td>Node:</td><td>A</td><td>B</td><td>C</td><td>D</td><td>E</td><td>F</td><td>G</td><td>H</td><td>I</td></tr><tr><td>$p _ { u } \colon$</td><td>0.1667</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.8867</td><td>0.1217</td><td>0.1667</td><td>0.2217</td><td>0.0867</td></tr><tr><td>$p _ { m } \colon$</td><td>0.6666</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td><td>0.6566</td><td>0.6666</td><td>0.6566</td><td>0.0266</td></tr><tr><td>$p _ { d } \colon$</td><td>0.1667</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.0867</td><td>0.2217</td><td>0.1667</td><td>0.1217</td><td>0.8867</td></tr></table>

The expansion option in Figure 35.4 is relatively easy to value because, once the option has been exercised, all subsequent cash inflows and outflows increase by 20%. In the case where fixed costs remain the same or increase by less than 20%, it is necessary to keep track of more information at the nodes of Figure 35.4. Specifically, we need to record the following in order to calculate the payoff from exercising the option:

1. The present value of subsequent fixed costs

2. The present value of subsequent revenues net of variable costs.

# Multiple Options

When a project has two or more options, they are typically not independent. The value of having both option A and option B, for example, is generally not the sum of the values of the two options. To illustrate this, suppose that the company we have been considering has both abandonment and expansion options. The project cannot be expanded if it has already been abandoned. Moreover, the value of the put option to abandon depends on whether the project has been expanded.3

These interactions between the options in our example can be handled by defining four states at each node:

1. Not already abandoned; not already expanded

2. Not already abandoned; already expanded
<!-- page 826 -->

3. Already abandoned; not already expanded

4. Already abandoned; already expanded.

When we roll back through the tree we calculate the combined value of the options at each node for all four alternatives. This approach to valuing path-dependent options is discussed in more detail in Section 27.5.

# Several Stochastic Variables

When there are several stochastic variables, the value of the base project is usually determined by Monte Carlo simulation. The valuation of the project’s embedded options is then more difficult because a Monte Carlo simulation works from the beginning to the end of a project. When we reach a certain point, we do not have information on the present value of the project’s future cash flows. However, the techniques mentioned in Section 27.8 for valuing American options using Monte Carlo simulation can sometimes be used.

As an illustration of this point, Schwartz and Moon (2000) explain how their Amazon.com analysis outlined in Business Snapshot 35.1 could be extended to take account of the option to abandon (i.e. the option to declare bankruptcy) when the value of future cash flows is negative.4 At each time step, a polynomial relationship between the value of not abandoning and variables such as the current revenue, revenue growth rate, volatilities, cash balances, and loss carry forwards is assumed. Each simulation trial provides an observation for obtaining a least-squares estimate of the relationship at each time. This is the Longstaff and Schwartz approach of Section 27.8.5

# SUMMARY

This chapter has investigated how the ideas developed earlier in the book can be applied to the valuation of real assets and options on real assets. It has shown how the risk-neutral valuation principle can be used to value a project dependent on any set of variables. The expected growth rate of each variable is adjusted to reflect its market price of risk. The value of the asset is then the present value of its expected cash flows discounted at the risk-free rate.

Risk-neutral valuation provides an internally consistent approach to capital investment appraisal. It also makes it possible to value the options that are embedded in many of the projects that are encountered in practice. This chapter has illustrated the approach by applying it to the valuation of Amazon.com at the end of 1999 and the valuation of a project involving the extraction of a commodity.

# FURTHER READING

Amran, M., and N. Kulatilaka, Real Options, Boston, MA: Harvard Business School Press, 1999.
<!-- page 827 -->

Copeland, T., and V. Antikarov, Real Options: A Practitioners Guide, New York: Texere, 2003.

Koller, T., M. Goedhard, and D. Wessels, Valuation: Measuring and Managing the Value of Companies, 5th edn. New York: Wiley, 2010.

Mun, J., Real Options Analysis, Hoboken, NJ: Wiley, 2006.

Schwartz, E. S., and M. Moon, ‘‘Rational Pricing of Internet Companies,’’ Financial Analysts Journal, May/June (2000): 62–75.

Trigeorgis, L., Real Options: Managerial Flexibility and Strategy in Resource Allocation, Cambridge, MA: MIT Press, 1996.

# Practice Questions (Answers in Solutions Manual)

35.1. Explain the difference between the net present value approach and the risk-neutral valuation approach for valuing a new capital investment opportunity. What are the advantages of the risk-neutral valuation approach for valuing real options?

35.2. The market price of risk for copper is 0.5, the volatility of copper prices is 20% per annum, the spot price is 80 cents per pound, and the 6-month futures price is 75 cents per pound. What is the expected percentage growth rate in copper prices over the next 6 months?

35.3. Show that if y is a commodity’s convenience yield and u is its storage cost, the commodity’s growth rate in the traditional risk-neutral world is r 一 y þ u, where r is the risk-free rate. Deduce the relationship between the market price of risk of the commodity, its real-world growth rate, its volatility, y, and u.

35.4. The correlation between a company’s gross revenue and the market index is 0.2. The excess return of the market over the risk-free rate is 6% and the volatility of the market index is 18%. What is the market price of risk for the company’s revenue?

35.5. A company can buy an option for the delivery of 1 million units of a commodity in 3 years at $25 per unit. The 3-year futures price is $24. The risk-free interest rate is 5% per annum with continuous compounding and the volatility of the futures price is 20% per annum. How much is the option worth?

35.6. A driver entering into a car lease agreement can obtain the right to buy the car in 4 years for $10,000. The current value of the car is $30,000. The value of the car, S, is expected to follow the process $d S = \mu S   d t + \sigma S   d z ,$ , where $\mu = - 0 . 2 5 , \; \sigma = 0 . 1 5 ,$ and dz is a Wiener process. The market price of risk for the car price is estimated to be —0.1. What is the value of the option? Assume that the risk-free rate for all maturities is 6%.

# Further Questions

35.7. Suppose that the spot price, 6-month futures price, and 12-month futures price for wheat are 250, 260, and 270 cents per bushel, respectively. Suppose that the price of wheat follows the process in equation (35.3) with $a = 0 . 0 5$ and $\sigma = 0 . 1 5$ . Construct a two-timestep tree for the price of wheat in a risk-neutral world.

A farmer has a project that involves an expenditure of $10,000 and a further expenditure of $90,000 in 6 months. It will increase wheat that is harvested and sold by 40,000 bushels in 1 year. What is the value of the project? Suppose that the farmer can abandon the project in 6 months and avoid paying the $90,000 cost at that time. What is
<!-- page 828 -->

the value of the abandonment option? Assume a risk-free rate of 5% with continuous compounding.

35.8. In the example considered in Section 35.5:

(a) What is the value of the abandonment option if it costs $3 million rather than zero?

(b) What is the value of the expansion option if it costs $5 million rather than $2 million?
