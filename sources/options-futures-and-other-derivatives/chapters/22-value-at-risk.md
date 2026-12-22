<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 517-543 | Chapter 22. Value at risk -->

<!-- page 517 -->

# Value at Risk

Chapter 19 examined measures such as delta, gamma, and vega for describing different aspects of the risk in a portfolio of derivatives. A financial institution usually calculates each of these measures each day for every market variable to which it is exposed. Often there are hundreds, or even thousands, of these market variables. A delta–gamma–vega analysis, therefore, leads to a very large number of different risk measures being produced each day. These risk measures provide valuable information for the financial institution’s traders. However, they do not provide a way of measuring the total risk to which the financial institution is exposed.

Value at Risk (VaR) is an attempt to provide a single number summarizing the total risk in a portfolio of financial assets. It has become widely used by corporate treasurers and fund managers as well as by financial institutions. Bank regulators have traditionally used VaR in determining the capital a bank is required to keep for the risks it is bearing.

This chapter explains the VaR measure and describes the two main approaches for calculating it. These are known as the historical simulation approach and the modelbuilding approach.

# 22.1 THE VaR MEASURE

When using the value-at-risk measure, an analyst is interested in making a statement of the following form:

I am X percent certain there will not be a loss of more than V dollars in the next N days.

The variable V is the VaR of the portfolio. It is a function of two parameters: the time horizon (N days) and the confidence level (X%). It is the loss level over N days that has a probability of only ð100 一 XÞ% of being exceeded. Bank regulators require banks to calculate VaR for market risk with N ¼ 10 and X ¼ 99 (see the discussion in Business Snapshot 22.1).

When N days is the time horizon and X% is the confidence level, VaR is the loss corresponding to the ð100 一 XÞth percentile of the distribution of the gain in the value of the portfolio over the next N days. (Note that, when we look at the probability distribution of the gain, a loss is a negative gain and VaR is concerned with the left
<!-- page 518 -->

# Business Snapshot 22.1 How Bank Regulators Use VaR

The Basel Committee on Bank Supervision is a committee of the world’s bank regulators that meets regularly in Basel, Switzerland. In 1988 it published what has become known as Basel I. This is an agreement between the regulators on how the capital a bank is required to hold for credit risk should be calculated. Later the Basel Committee published The 1996 Amendment which was implemented in 1998 and required banks to hold capital for market risk as well as credit risk. The Amendment distinguishes between a bank’s trading book and its banking book. The banking book consists primarily of loans and is not usually revalued on a regular basis for managerial and accounting purposes. The trading book consists of the myriad of different instruments that are traded by the bank (stocks, bonds, swaps, forward contracts, options, etc.) and is normally revalued daily.

The 1996 Amendment calculates capital for the trading book using the VaR measure with N ¼ 10 and X ¼ 99. This means that it focuses on the revaluation loss over a 10-day period that is expected to be exceeded only 1% of the time. The capital the bank is required to hold is k times this VaR measure (with an adjustment for what are termed specific risks). The multiplier k is chosen on a bank-by-bank basis by the regulators and must be at least 3.0. For a bank with excellent well-tested VaR estimation procedures, it is likely that k will be set equal to the minimum value of 3.0. For other banks it may be higher.

Basel I has been followed by Basel II, Basel II.5, and Basel III. Basel II (which was implemented in most parts of the world in about 2007) uses VaR with a one-year time horizon and a 99.9% confidence level for calculating capital for credit risk and operational risk. Basel II.5 (which was implemented in 2012) revised the way market risk capital is calculated. One of the changes involves what is known as stressed VaR. This is a VaR measure based on how market variables have moved during a particularly adverse time period. Basel III is increasing the amount of capital that banks are required to hold and the proportion of that capital that must be equity.

Interestingly, in May 2012, the Basel committee issued a discussion paper indicating that it is considering switching from VaR to expected shortfall for market risk.

tail of the distribution. When we look at the probability distribution of the loss, a gain is a negative loss and VaR is concerned with the right tail of the distribution.) For example, when N ¼ 5 and X ¼ 97, VaR is the third percentile of the distribution of gain in the value of the portfolio over the next 5 days. VaR is illustrated in Figures 22.1 and 22.2.

VaR is an attractive measure because it is easy to understand. In essence, it asks the simple question ‘‘How bad can things get?’’ This is the question all senior managers want answered. They are very comfortable with the idea of compressing all the Greek letters for all the market variables underlying a portfolio into a single number.

If we accept that it is useful to have a single number to describe the risk of a portfolio, an interesting question is whether VaR is the best alternative. Some researchers have argued that VaR may tempt traders to choose a portfolio with a return distribution similar to that in Figure 22.2. The portfolios in Figures 22.1 and 22.2 have the same VaR, but the portfolio in Figure 22.2 is much riskier because potential losses are much larger.
<!-- page 519 -->

Figure 22.1 Calculation of VaR from the probability distribution of the change in the portfolio value; confidence level is $X \%$ . Gains in portfolio value are positive; losses are negative.

![](../images/f78987d69a83b9d7c41471e6ca8964070ed2ab7b180b411b92db29b28a1bfdf6.png)

Figure 22.2 Alternative situation to Figure 22.1. VaR is the same, but the potential loss is larger.

![](../images/ecc4d61c86b8b717dcf43df719ce43a183cd621ce7bbf1dc6cfa5eb9ccada4f4.png)

A measure that deals with the problem we have just mentioned is expected shortfall.1 Whereas VaR asks the question ‘‘How bad can things $\mathtt { g e t ? }$ , expected shortfall asks ‘‘If things do get bad, how much can the company expect to lose?’’ Expected shortfall is the expected loss during an N-day period conditional on the loss being worse than the VaR loss. For example, with $X = 9 9$ and $N = 1 0 ,$ , the expected shortfall is the average amount the company loses over a 10-day period when the loss is worse than the 10-day 99% VaR.

# The Time Horizon

VaR has two parameters: the time horizon N, measured in days, and the confidence level X. In practice, analysts almost invariably set $N = 1$ in the first instance when VaR is estimated for market risk. This is because there is not usually enough data available to estimate directly the behavior of market variables over periods of time longer than 1 day. The usual assumption is

$$
N -day VaR  =  1-day VaR  \times \sqrt{N}
$$
<!-- page 520 -->

This formula is exactly true when the changes in the value of the portfolio on successive days have independent identical normal distributions with mean zero. In other cases it is an approximation.

# 22.2 HISTORICAL SIMULATION

Historical simulation is one popular way of estimating VaR. It involves using past data as a guide to what will happen in the future. Suppose that we want to calculate VaR for a portfolio using a one-day time horizon, a 99% confidence level, and 501 days of data. (The time horizon and confidence level are those typically used for a market risk VaR calculation; 501 is a popular choice for the number of days of data used because, as we shall see, it leads to 500 scenarios being created.) The first step is to identify the market variables affecting the portfolio. These will typically be interest rates, equity prices, commodity prices, and so on. All prices are measured in the domestic currency. For example, one market variable for a German bank is likely to be the S&P 500 measured in euros.

Data are collected on movements in the market variables over the most recent 501 days. This provides 500 alternative scenarios for what can happen between today and tomorrow. Denote the first day for which we have data as Day 0, the second day as Day 1, and so on. Scenario 1 is where the percentage changes in the values of all variables are the same as they were between Day 0 and Day 1, Scenario 2 is where they are the same as between Day 1 and Day 2, and so on. For each scenario, the dollar change in the value of the portfolio between today and tomorrow is calculated. This defines a probability distribution for daily loss (gains are negative losses) in the value of our portfolio. The 99th percentile of the distribution can be estimated as the fifthhighest loss.2 The estimate of VaR is the loss when we are at this 99th percentile point. We are 99% certain that we will not take a loss greater than the VaR estimate if the changes in market variables in the last 501 days are representative of what will happen between today and tomorrow.

To express the approach algebraically, define $v _ { i }$ as the value of a market variable on Day i and suppose that today is Day n. The ith scenario in the historical simulation approach assumes that the value of the market variable tomorrow will be

$$
 Value under  i  th scenario  = v_{n} \frac{v_{i}}{v_{i-1}}
$$

# Illustration: Investment in Four Stock Indices

To illustrate the calculations underlying the approach, suppose that an investor in the United States owns, on September 25, 2008, a portfolio worth $10 million consisting of investments in four stock indices: the Dow Jones Industrial Average (DJIA) in the US, the FTSE 100 in the UK, the CAC 40 in France, and the Nikkei 225 in Japan. The value of the investment in each index on September 25, 2008, is shown in Table 22.1. An Excel spreadsheet containing 501 days of historical data on the closing prices of the
<!-- page 521 -->

Table 22.1 Investment portfolio used for VaR calculations.

<table><tbody><tr><td>Index</td><td>Portfolio value ($000s)</td></tr><tr><td>DJIA</td><td>4,000</td></tr><tr><td>FTSE 100</td><td>3,000</td></tr><tr><td>CAC 40</td><td>1,000</td></tr><tr><td>Nikkei 225</td><td>2,000</td></tr><tr><td>Total</td><td>10,000</td></tr></tbody></table>

four indices, together with exchange rates and a complete set of VaR calculations are on the author’s website:3

# www.rotman.utoronto.ca/\~hull/OFOD/VaRExample

Because we are considering a US investor, the value of the FTSE 100, CAC 40, and Nikkei 225 must be measured in US dollars. For example, the FTSE 100 was 5,823.40 on August 10, 2008, when the exchange rate was 1.8918 USD per GBP. This means that, measured in US dollars, it was $5 , \stackrel { \omega } { 8 2 3 } . 4 0 \times 1 . 8 9 1 0 = 1 1 , 0 1 6 . \stackrel { 1 } { 7 1 }$ . An extract from the data with all indices measured in US dollars is in Table 22.2.

September 25, 2008, is an interesting date to choose in evaluating an equity investment. The turmoil in credit markets, which started in August 2007, was over a year old. Equity prices had been declining for several months. Volatilities were increasing. Lehman Brothers had filed for bankruptcy ten days earlier. The Treasury Secretary’s $700 billion Troubled Asset Relief Program (TARP) had not yet been passed by the United States Congress.

Table 22.3 shows the values of the indices (measured in US dollars) on September 26, 2008, for the scenarios considered. Scenario 1 (the first row in Table 22.3) shows the values of indices on September 26, 2008, assuming that their percentage changes between September 25 and September 26, 2008, are the same as they were between August 7 and August 8, 2006; Scenario 2 (the second row in Table 22.3) shows the values of market variables on September 26, 2008, assuming these percentage changes

Table 22.2 US dollar equivalent of stock indices for historical simulation (equals index value multiplied by exchange rate).

<table><tbody><tr><td>Day</td><td>Date</td><td>DJIA</td><td>FTSE 100</td><td>CAC 40</td><td>Nikkei 225</td></tr><tr><td>0</td><td>Aug. 7, 2006</td><td>11,219.38</td><td>11,131.84</td><td>6,373.89</td><td>131.77</td></tr><tr><td>1</td><td>Aug. 8, 2006</td><td>11,173.59</td><td>11,096.28</td><td>6,378.16</td><td>134.38</td></tr><tr><td>2</td><td>Aug. 9, 2006</td><td>11,076.18</td><td>11,185.35</td><td>6,474.04</td><td>135.94</td></tr><tr><td>3</td><td>Aug. 10, 2006</td><td>11,124.37</td><td>11,016.71</td><td>6,357.49</td><td>135.44</td></tr><tr><td>...</td><td>...</td><td>...</td><td>...</td><td>...</td><td>...</td></tr><tr><td>499</td><td>Sept. 24, 2008</td><td>10,825.17</td><td>9,438.58</td><td>6,033.93</td><td>114.26</td></tr><tr><td>500</td><td>Sept. 25, 2008</td><td>11,022.06</td><td>9,599.90</td><td>6,200.40</td><td>112.82</td></tr></tbody></table>
<!-- page 522 -->

Table 22.3 Scenarios generated for September 26, 2008, using data in Table 22.2.

<table><tbody><tr><td>Scenario number</td><td>DJIA</td><td>FTSE 100</td><td>CAC 40</td><td>Nikkei 225</td><td>Portfolio value ($000s)</td><td>Loss ($000s)</td></tr><tr><td>1</td><td>10,977.08</td><td>9,569.23</td><td>6,204.55</td><td>115.05</td><td>10,014.334</td><td>-14.334</td></tr><tr><td>2</td><td>10,925.97</td><td>9,676.96</td><td>6,293.60</td><td>114.13</td><td>10,027.481</td><td>-27.481</td></tr><tr><td>3</td><td>11,070.01</td><td>9,455.16</td><td>6,088.77</td><td>112.40</td><td>9,946.736</td><td>53.264</td></tr><tr><td>...</td><td>...</td><td>...</td><td>...</td><td>...</td><td>...</td><td></td></tr><tr><td>499</td><td>10,831.43</td><td>9,383.49</td><td>6,051.94</td><td>113.85</td><td>9,857.465</td><td>142.535</td></tr><tr><td>500</td><td>11,222.53</td><td>9,763.97</td><td>6,371.45</td><td>111.40</td><td>10,126.439</td><td>-126.439</td></tr></tbody></table>

are the same as those between August 8 and August 9, 2006; and so on. In general, Scenario i assumes that the percentage changes in the indices between September 25 and September 26 are the same as they were between Day $i - 1$ and Day i for $1 \leqslant i \leqslant 500.$ . The 500 rows in Table 22.3 are the 500 scenarios considered.

The DJIA was 11,022.06 on September 25, 2008. On August 8, 2006, it was 11,173.59, down from 11,219.38 on August 7, 2006. Therefore the value of the DJIA under Scenario 1 is

$$
11,022.06 \times \frac{11,173.59}{11,219.38} = 10,977.08
$$

Similarly, the values of the FTSE 100, the CAC 40, and the Nikkei 225 are 9,569.23, 6,204.55, and 115.05, respectively. Therefore the value of the portfolio under Scenario 1 is (in $000s)

$$
\begin{aligned}4,000 \times \frac{10,977.08}{11,022.06} + 3,000 \times \frac{9,569.23}{9,599.90} \\ + 1,000 \times \frac{6,204.55}{6,200.40} + 2,000 \times \frac{115.05}{112.82} = 10,014.334.\end{aligned}
$$

The portfolio therefore has a gain of $14,334 under Scenario 1. A similar calculation is carried out for the other scenarios. A histogram for the losses is shown in Figure 22.3 (with gains being recorded as negative losses). The bars on the histogram represent losses ($000s) in the ranges 450 to 550, 350 to 450, 250 to 350, and so on.

The losses for the 500 different scenarios are then ranked. An extract from the results of doing this is shown in Table 22.4. The worst scenario is number 494 (where indices are assumed to change in the same way that they did at the time of the bankruptcy of Lehman Brothers). The one-day 99% value at risk can be estimated as the fifth-worst loss. This is $253,385.

As explained in Section 22.1, the ten-day 99% VaR is usually calculated as $\sqrt { 1 0 }$ times the one-day 99% VaR. In this case the ten-day VaR would therefore be

$$
{ \sqrt { 1 0 } } \times 2 5 3 { , } 3 8 5 = 8 0 1 { , } 2 7 4
$$

or $801,274.

ffiffiffiffiffi

Each day the VaR estimate in our example would be updated using the most recent 501 days of data. Consider, for example, what happens on September 26, 2008 (Day 501). We find out new values for all the market variables and are able to calculate a new value for our portfolio. We then go through the procedure we have outlined to
<!-- page 523 -->

Figure 22.3 Histogram of losses for the scenarios considered between September 25 and September 26, 2008.

![](../images/40c51fa70dd7d54adb80a9c6f1fac60c7b82be42e7abec525a9770df37eed598.png)

Table 22.4 Losses ranked from highest to lowest for 500 scenarios.

<table><tbody><tr><td>Scenario number</td><td>Loss ($000s)</td></tr><tr><td>494</td><td>477.841</td></tr><tr><td>339</td><td>345.435</td></tr><tr><td>349</td><td>282.204</td></tr><tr><td>329</td><td>277.041</td></tr><tr><td>487</td><td>253.385</td></tr><tr><td>227</td><td>217.974</td></tr><tr><td>131</td><td>202.256</td></tr><tr><td>238</td><td>201.389</td></tr><tr><td>473</td><td>191.269</td></tr><tr><td>306</td><td>191.050</td></tr><tr><td>477</td><td>185.127</td></tr><tr><td>495</td><td>184.450</td></tr><tr><td>376</td><td>182.707</td></tr><tr><td>237</td><td>180.105</td></tr><tr><td>365</td><td>172.224</td></tr><tr><td>...</td><td>...</td></tr></tbody></table>
<!-- page 524 -->

calculate a new VaR. Data on the market variables from August 8, 2006, to September 26, 2008 (Day 1 to Day 501) are used in the calculation. (This gives us the required 500 observations on the percentage changes in market variables; the August 7, 2006, Day 0, values of the market variables are no longer used.) Similarly, on the next trading day September 29, 2008 (Day 502), data from August 9, 2006, to September 29, 2008 (Day 2 to Day 502) are used to determine VaR, and so on.

In practice, a financial institution’s portfolio is, of course, considerably more complicated than the one we have considered here. It is likely to consist of thousands or tens of thousands of positions. Some of the bank’s positions are typically in forward contracts, options, and other derivatives. Also, the portfolio itself is likely to change from day to day. If a bank’s trading leads to a riskier porfolio, VaR typically increases; if it leads to a less risky porfolio, VaR typically decreases. The VaR is calculated on any given day on the assumption that the portfolio will remain unchanged over the next business day.

It is often necessary to consider hundreds or even thousands of market variables in a VaR calculation. In the case of interest rates, a bank typically needs several term structures of zero-coupon interest rates in a number of different currencies in order to value its portfolio. The market variables that are considered are the ones from which these term structures are calculated (see Chapter 4 for the calculation of the term structure of zero rates). There might be as many as ten market variables for each zero curve to which the bank is exposed.

# 22.3 MODEL-BUILDING APPROACH

The main alternative to historical simulation is the model-building approach. Before getting into the details of the approach, it is appropriate to mention one issue concerned with the units for measuring volatility.

# Daily Volatilities

In option pricing, time is usually measured in years, and the volatility of an asset is usually quoted as a ‘‘volatility per year’’. When using the model-building approach to calculate VaR for market risk, time is usually measured in days and the volatility of an asset is usually quoted as a ‘‘volatility per day.’’

What is the relationship between the volatility per year used in option pricing and the volatility per day used in VaR calculations? Let us define $\sigma _ { \mathrm { y e a r } }$ as the volatility per year of a certain asset and $\sigma _ { \mathrm { d a y } }$ as the equivalent volatility per day of the asset. Assuming 252 trading days in a year, equation (15.2) gives the standard devcompoundedreturnontheassetin1yearaseither-or $\sigma _ { \mathrm { d a y } } \sqrt { 2 5 2 }$ the continuously.Itfollowsthat. It follos  that

$$
\sigma _ { \mathrm { y e a r } } = \sigma _ { \mathrm { d a y } } \sqrt { 2 5 2 }
$$

or

$$
\sigma _ { \mathrm { d a y } } = \frac { \sigma _ { \mathrm { y e a r } } } { \sqrt { 2 5 2 } }
$$

so that daily volatility is about $6 \%$ of annual volatility.

As pointed out in Section 15.4, $\sigma _ { \mathrm { d a y } }$ is approximately equal to the standard deviation of the percentage change in the asset price in one day. For the purposes of calculating
<!-- page 525 -->

VaR we assume exact equality. The daily volatility of an asset price (or any other variable) is therefore defined as equal to the standard deviation of the percentage change in one day.

Our discussion in the next few sections assumes that estimates of daily volatilities and correlations are available. Chapter 23 discusses how the estimates can be produced.

# Single-Asset Case

Consider how VaR is calculated using the model-building approach in a very simple situation where the portfolio consists of a position in a single stock: $10 million in shares of Microsoft. We suppose that $N = 1 0$ and $X = 9 9$ , so that we are interested in the loss level over 10 days that we are 99% confident will not be exceeded. Initially, we consider a 1-day time horizon.

Assume that the volatility of Microsoft is 2% per day (corresponding to about 32% per year). Because the size of the position is $10 million, the standard deviation of daily changes in the value of the position is 2% of $10 million, or $200,000.

It is customary in the model-building approach to assume that the expected change in a market variable over the time period considered is zero. This is not strictly true, but it is a reasonable assumption. The expected change in the price of a market variable over a short time period is generally small when compared with the standard deviation of the change. Suppose, for example, that Microsoft has an expected return of $2 0 \%$ per annum. Over a 1-day period, the expected return is 0:20=252, or about 0.08%, whereas $0 . 0 8 \times 1 0 ,$ about 6.3%.ard deviation of the return is 2%. Over a 10-day period, the expecte,orabout0.8%,whereasthestandarddeviationofthereturnis $2 { \sqrt { 1 0 } } ,$ n is,oror

So far, we have established that the change in the value of the portfolio of Microsoft shares over a 1-day period has a standard deviation of $200,000 and (at least approximately) a mean of zero. We assume that the change is normally distributed.4 From the Excel NORMSINV function, $N ^ { - 1 } ( 0 . 0 1 ) = 2 . 3 2 6$ . This means that there is a 1% probability that a normally distributed variable will decrease in value by more than 2.326 standard deviations. Equivalently, it means that we are $9 9 \%$ certain that a normally distributed variable will not decrease in value by more than 2.326 standard deviations. The 1-day 99% VaR for our portfolio consisting of a $10 million position in Microsoft is therefore

$$
2 . 3 2 6 \times 2 0 0 { , } 0 0 0 = \S 4 6 5 { , } 3 0 0
$$

As discussed earlier, the N-day VaR is calculated as $\sqrt { N }$ times the 1-day VaR. The 10-day 99% VaR for Microsoft is therefore

$$
4 6 5 { , } 3 0 0 \times { \sqrt { 1 0 } } = 5 1 { , } 4 7 1 { , } 3 0 0
$$

Consider next a portfolio consisting of a $5 million position in AT&T, and suppose the daily volatility of AT&T is 1% (approximately 16% per year). A similar calculation
<!-- page 526 -->

to that for Microsoft shows that the standard deviation of the change in the value of the portfolio in 1 day is

$$
5 { , } 0 0 0 { , } 0 0 0 \times 0 . 0 1 = 5 0 { , } 0 0 0
$$

Assuming the change is normally distributed, the 1-day 99% VaR is

$$
5 0 { , } 0 0 0 \times 2 . 3 2 6 = \S 1 1 6 { , } 3 0 0
$$

and the 10-day 99% VaR is

$$
1 1 6 { , } 3 0 0 \times { \sqrt { 1 0 } } = \S 3 6 7 { , } 8 0 0
$$

# Two-Asset Case

Now consider a portfolio consisting of both $10 million of Microsoft shares and $5 million of AT&T shares. We suppose that the returns on the two shares have a bivariate normal distribution with a correlation of 0.3. A standard result in statistics tells us that, if two variables X and Y have standard deviations equal to $\sigma _ { X }$ and $\sigma _ { Y }$ with the coefficient of correlation between them equal to $\rho ,$ the standard deviation of $X + Y$ is given by

$$
\sigma _ { X + Y } = \sqrt { \sigma _ { X } ^ { 2 } + \sigma _ { Y } ^ { 2 } + 2 \rho \sigma _ { X } \sigma _ { Y } }
$$

To apply this result, we set X equal to the change in the value of the position in Microsoft over a 1-day period and Y equal to the change in the value of the position in AT&T over a 1-day period, so that

$$
\sigma _ { X } = 2 0 0 { , } 0 0 0 \quad \mathrm { a n d } \quad \sigma _ { Y } = 5 0 { , } 0 0 0
$$

The standard deviation of the change in the value of the portfolio consisting of both stocks over a 1-day period is therefore

$$
\sqrt { 2 0 0 { , } 0 0 0 ^ { 2 } + 5 0 { , } 0 0 0 ^ { 2 } + 2 \times 0 . 3 \times 2 0 0 { , } 0 0 0 \times 5 0 { , } 0 0 0 } = 2 2 0 { , } 2 0 0
$$

The mean change is assumed to be zero and the change is normally distributed. So the 1-day 99% VaR is therefore

$$
^ { 2 2 0 , 2 0 0 } \times 2 . 3 2 6 = \S 5 1 2 ,   3 0 0
$$

The 10-day 99% VaR is $\sqrt { 1 0 }$ times this, or $1,620,100.

# The Benefits of Diversification

In the example we have just considered:

1. The 10-day 99% VaR for the portfolio of Microsoft shares is $1,471,300.

2. The 10-day 99% VaR for the portfolio of AT&T shares is $367,800.

3. The 10-day 99% VaR for the portfolio of both Microsoft and AT&T shares is $1,620,100.

The amount

$$
( 1 { , } 4 7 1 { , } 3 0 0 + 3 6 7 { , } 8 0 0 ) - 1 { , } 6 2 0 { , } 1 0 0 = 8 2 1 9 { , } 0 0 0
$$
<!-- page 527 -->

represents the benefits of diversification. If Microsoft and AT&T were perfectly correlated, the VaR for the portfolio of both Microsoft and AT&T would equal the VaR for the Microsoft portfolio plus the VaR for the AT&T portfolio. Less than perfect correlation leads to some of the risk being ‘‘diversified away.’’5

# 22.4 THE LINEAR MODEL

The examples we have just considered are simple illustrations of the use of the linear model for calculating VaR. Suppose that we have a portfolio worth $P$ consisting of n assets with an amount $\alpha _ { i }$ being invested in asset i $: ( 1 \leqslant i \leqslant n )$ . Define $\Delta x _ { i }$ as the return on asset i in one day. The dollar change in the value of our investment in asset i in one day is $\alpha _ { i }   \Delta x _ { i }$ and

$$
\Delta P = \sum _ { i = 1 } ^ { n } \alpha _ { i }   \Delta x _ { i } .\tag{ð22:1Þ}
$$

where $\Delta P$ is the dollar change in the value of the whole portfolio in one day.

In the example considered in the previous section, $10 million was invested in the first asset (Microsoft) and $5 million was invested in the second asset (AT&T), so that (in millions of dollars) $\alpha _ { 1 } = 1 0 ,   \alpha _ { 2 } = 5$ , and

$$
\Delta P = 1 0 \Delta x _ { 1 } + 5 \Delta x _ { 2 }
$$

If we assume that the $\Delta x _ { i }$ in equation (22.1) are multivariate normal, then $\Delta P$ is normally distributed. To calculate VaR, we therefore need to calculate only the mean and standard deviation of $\Delta P .$ We assume, as discussed in the previous section, that the expected value of each $\Delta x _ { i }$ is zero. This implies that the mean of $\Delta P$ is zero.

To calculate the standard deviation of $\Delta P ,$ we define $\sigma _ { i }$ as the daily volatility of the ith asset and $\rho _ { i j }$ as the coefficient of correlation between returns on asset i and asset $j .$ This means that $\sigma _ { i }$ is the standard deviation of $\Delta x _ { i } ,$ and $\rho _ { i j }$ is the coefficient of correlation between $\Delta x _ { i }$ and $\Delta x _ { j } ,$ . The variance of $\Delta P ,$ , which we will denote by $\sigma _ { P } ^ { 2 } ,$ is given by

$$
\sigma _ { P } ^ { 2 } = \sum _ { i = 1 } ^ { n } \sum _ { j = 1 } ^ { n } \rho _ { i j }   \alpha _ { i }   \alpha _ { j }   \sigma _ { i }   \sigma _ { j } .\tag{ð22:2Þ}
$$

This equation can also be written as

$$
\sigma _ { P } ^ { 2 } = \sum _ { i = 1 } ^ { n } \alpha _ { i } ^ { 2 } \sigma _ { i } ^ { 2 } + 2 \sum _ { i = 1 } ^ { n } \sum _ { j < i } \rho _ { i j }   \alpha _ { i }   \alpha _ { j }   \sigma _ { i }   \sigma _ { j } .
$$

The standard deviation of the change over $N$ days is $\sigma _ { P } \sqrt { N }$ , and the 99% VaR for an N-day time horizon is $2 . 3 2 6 \sigma _ { P } \sqrt { N }$ .
<!-- page 528 -->

The portfolio return in one day is $\Delta P / P .$ . From equation (22.2), the variance of this is

$$
\sum _ { i = 1 } ^ { n } \sum _ { j = 1 } ^ { n } \rho _ { i j }   w _ { i }   w _ { j }   \sigma _ { i }   \sigma _ { j }
$$

where $w _ { i } = \alpha _ { i } / P$ is the weight of the ith investment in the portfolio. This version of equation (22.2) is the one usually used by portfolio managers.

In the example considered in the previous section, $\sigma _ { 1 } = 0 . 0 2 , \quad \sigma _ { 2 } = 0 . 0 1$ , and $\rho _ { 1 2 } = 0 . 3 .$ As already noted, $\alpha _ { 1 } = 1 0$ and $\alpha _ { 2 } = 5 ,$ so that

$$
\sigma_{P}^{2}=10^{2}\times0.02^{2}+5^{2}\times0.01^{2}+2\times10\times5\times0.3\times0.02\times0.01=0.0485
$$

and $\sigma _ { P } = 0 . 2 2 0 2$ . This is the standard deviation of the change sofdollars).Theten-day99%VaRis $2.326 \times 0.2202 \times \sqrt{10} =$ $1:62 million. This agrees with the calculation in the previous section.

# Correlation and Covariance Matrices

A correlation matrix is a matrix where the entry in the ith row and jth column is the correlation $\rho _ { i j }$ between variable $i$ and $j .$ It is shown in Table 22.5. Since a variable is always perfectly correlated with itself, the diagonal elements of the correlation matrix are 1. Furthermore, because $\rho _ { i j } = \rho _ { j i }$ , the correlation matrix is symmetric. The correlation matrix, together with the daily standard deviations of the variables, enables the portfolio variance to be calculated using equation (22.2).

Instead of working with correlations and volatilities, analysts often use variances and covariances. The daily variance $\mathrm { V a r } _ { i }$ of variable i is the square of its daily volatility:

$$
\mathbf { v a r } _ { i } = \sigma _ { i } ^ { 2 }
$$

The covariance $\mathsf { c o v } _ { i j }$ between variable i and variable $j$ is the product of the daily volatility of variable $i ,$ the daily volatility of variable $j ,$ and the correlation between $i$ and $j ;$

$$
\mathtt { c o v } _ { i j } = \sigma _ { i }   \sigma _ { j }   \rho _ { i j }
$$

The equation for the variance of the portfolio in equation (22.2) can be written

$$
\sigma _ { P } ^ { 2 } = \sum _ { i = 1 } ^ { n } \sum _ { j = 1 } ^ { n } \operatorname { c o v } _ { i j }   \alpha _ { i }   \alpha _ { j } .\tag{ð22:3Þ}
$$

Table 22.5 A correlation matrix: $\rho _ { i j }$ is the correlation between variable i and variable j.

$$
\left[ \begin{array} { c c c c c } 1 & \rho _ { 1 2 } & \rho _ { 1 3 } & \cdots & \rho _ { 1 n } \\ \rho _ { 2 1 } & 1 & \rho _ { 2 3 } & \cdots & \rho _ { 2 n } \\ \rho _ { 3 1 } & \rho _ { 3 2 } & 1 & \cdots & \rho _ { 3 n } \\ \vdots & \vdots & \vdots & \vdots & \vdots \\ \rho _ { n 1 } & \rho _ { n 2 } & \rho _ { n 3 } & \cdots & 1 \end{array} \right]
$$
<!-- page 529 -->

Table 22.6 A variance–covariance matrix: $\mathsf { c o v } _ { i j }$ is the covariance between variable i and variable $j .$ Diagonal entries are variance: $\mathtt { c o v } _ { i i } = \mathtt { v a r } _ { i }$

$$
\begin{bmatrix} \mathrm{var}_{1} & \mathrm{cov}_{12} & \mathrm{cov}_{13} & \ldots & \mathrm{cov}_{1n} \\ \mathrm{cov}_{21} & \mathrm{var}_{2} & \mathrm{cov}_{23} & \ldots & \mathrm{cov}_{2n} \\ \mathrm{cov}_{31} & \mathrm{cov}_{32} & \mathrm{var}_{3} & \ldots & \mathrm{cov}_{3n} \\ \vdots & \vdots & \vdots & \vdots & \vdots \\ \mathrm{cov}_{n1} & \mathrm{cov}_{n2} & \mathrm{cov}_{n3} & \ldots & \mathrm{var}_{n} \end{bmatrix}
$$

In a covariance matrix, the entry in the ith row and jth column is the covariance between variable i and variable j. As just mentioned, the covariance between a variable and itself is its variance. The diagonal entries in the matrix are therefore variances (see Table 22.6). For this reason, the covariance matrix is sometimes called the variance–covariance matrix. (Like the correlation matrix, it is symmetric.) Using matrix notation, the equation for the variance of the portfolio just given becomes

$$
\sigma _ { P } ^ { 2 } = { \pmb \alpha } ^ { \mathsf { T } } C { \pmb \alpha }
$$

where $\alpha$ is the (column) vector whose ith element is $\alpha _ { i } ,$ C is the variance–covariance matrix, and $\alpha ^ { \top }$ is the transpose of $\alpha .$

The variances and covariances are generally calculated from historical data. We will illustrate this in Section 23.8 for the four-index example introduced in Section 22.2.

# Handling Interest Rates

It is out of the question in the model-building approach to define a separate market variable for every single bond price or interest rate to which a company is exposed. Some simplifications are necessary when the model-building approach is used. One possibility is to assume that only parallel shifts in the yield curve occur. It is then necessary to define only one market variable: the size of the parallel shift. The changes in the value of a bond portfolio can then be calculated using the duration relationship

$$
\Delta P = - D P \Delta y
$$

where P is the value of the portfolio, $\Delta P$ is the change in P in one day, $D$ is the modified duration of the portfolio, and $\Delta y$ is the parallel shift in 1 day.

This approach does not usually give enough accuracy. The procedure usually followed is to choose as market variables the prices of zero-coupon bonds with standard maturities: 1 month, 3 months, 6 months, 1 year, 2 years, 5 years, 7 years, 10 years, and 30 years. For the purposes of calculating VaR, the cash flows from instruments in the portfolio are mapped into cash flows occurring on the standard maturity dates. Consider a $1 million position in a Treasury bond lasting 1.2 years that pays a coupon of 6% semiannually. Coupons are paid in 0.2, 0.7, and 1.2 years, and the principal is paid in 1.2 years. This bond is, therefore, in the first instance regarded as a $30,000 position in 0.2-year zero-coupon bond plus a $30,000 position in a 0.7- year zero-coupon bond plus a $1.03 million position in a 1.2-year zero-coupon bond.
<!-- page 530 -->

The position in the 0.2-year bond is then replaced by an approximately equivalent position in 1-month and 3-month zero-coupon bonds; the position in the 0.7-year bond is replaced by an approximately equivalent position in 6-month and 1-year zerocoupon bonds; and the position in the 1.2-year bond is replaced by an approximately equivalent position in 1-year and 2-year zero-coupon bonds. The result is that the position in the 1.2-year coupon-bearing bond is for VaR purposes regarded as a position in zero-coupon bonds having maturities of 1 month, 3 months, 6 months, 1 year, and 2 years.

This procedure is known as cash-flow mapping. One way of doing it is explained in Technical Note 25 at www.rotman.utoronto.ca/\~hull/TechnicalNotes. Note that cash-flow mapping is not necessary when the historical simulation approach is used. This is because the complete term structure of interest rates can be calculated from the variables that are considered for each of the scenarios generated.

# Applications of the Linear Model

The simplest application of the linear model is to a portfolio with no derivatives consisting of positions in stocks and bonds. Cash-flow mapping converts the bonds to zero-coupon bonds with standard maturities. The change in the value of the portfolio is linearly dependent on the returns on the stocks and these zero-coupon bonds.

An example of a derivative that can be handled by the linear model is a forward contract to buy a foreign currency. Suppose the contract matures at time T. It can be regarded as the exchange of a foreign zero-coupon bond maturing at time T for a domestic zero-coupon bond maturing at time T. For the purposes of calculating VaR, the forward contract is therefore treated as a long position in the foreign bond combined with a short position in the domestic bond. Each bond can be handled using a cash-flow mapping procedure.

Consider next an interest rate swap. As explained in Chapter 7, this can be regarded as the exchange of a floating-rate bond for a fixed-rate bond. The fixed-rate bond is a regular coupon-bearing bond. The floating-rate bond is worth par just after the next payment date. It can be regarded as a zero-coupon bond with a maturity date equal to the next payment date. The interest rate swap therefore reduces to a portfolio of long and short positions in bonds and can be handled using a cash-flow mapping procedure.

# The Linear Model and Options

We now consider how we might try to use the linear model when there are options. Consider first a portfolio consisting of options on a single stock whose current price is S. Suppose that the delta of the position (calculated in the way described in Chapter 19) is $\delta ^ { \frac { 1 } { 6 } }$ Since $\delta$ is the rate of change of the value of the portfolio with S, it is approximately true that

$$
\delta =   \frac { \Delta P } { \Delta S }
$$
<!-- page 531 -->

or

$$
\Delta P = \delta   \Delta S\tag{ð22:4Þ}
$$

where ∆S is the dollar change in the stock price in 1 day and $\Delta P$ is, as usual, the dollar change in the portfolio in 1 day. Define $\Delta x$ as the percentage change in the stock price in 1 day, so that

$$
\Delta x = { \frac { \Delta S } { S } }
$$

It follows that an approximate relationship between $\Delta P$ and $\Delta x$ is

$$
\Delta P = S \delta   \Delta x
$$

When we have a position in several underlying market variables that includes options, we can derive an approximate linear relationship between $\Delta P$ and the $\Delta x _ { i }$ similarly. This relationship is

$$
\Delta P = \sum _ { i = 1 } ^ { n } S _ { i } \delta _ { i }   \Delta x _ { i } .\tag{ð22:5Þ}
$$

where $S _ { i }$ is the value of the ith market variable and $\delta _ { i }$ is the delta of the portfolio with respect to the ith market variable. This corresponds to equation (22.1):

$$
\Delta P = \sum _ { i = 1 } ^ { n } \alpha _ { i }   \Delta x _ { i } .
$$

with $\alpha _ { i } = S _ { i } \delta _ { i }$ . Equation (22.2) or (22.3) can therefore be used to calculate the standard deviation of $\Delta P$ .

# Example 22.1

A portfolio consists of options on Microsoft and AT&T. The options on Microsoft have a delta of 1,000, and the options on AT&T have a delta of 20,000. The Microsoft share price is $120, and the AT&T share price is $30. From equation (22.5), it is approximately true that

$$
\Delta P = 1 2 0 \times 1 { , } 0 0 0 \times \Delta x _ { 1 } + 3 0 \times 2 0 { , } 0 0 0 \times \Delta x _ { 2 }
$$

or

$$
\Delta P = 1 2 0 { , } 0 0 0 \Delta x _ { 1 } + 6 0 0 { , } 0 0 0 \Delta x _ { 2 }
$$

where $\Delta x _ { 1 }$ and $\Delta x _ { 2 }$ are the returns from Microsoft and AT&T in 1 day and $\Delta P$ is the resultant change in the value of the portfolio. (The portfolio is assumed to be equivalent to an investment of $120,000 in Microsoft and $600,000 in AT&T.) Assuming that the daily volatility of Microsoft is 2% and the daily volatility of AT&T is $1 \%$ and the correlation between the daily changes is 0.3, the standard deviation of $\Delta P$ (in thousands of dollars) is

$$
\sqrt{ \left( 120 \times 0.02 \right)^{2} + \left( 600 \times 0.01 \right)^{2} + 2 \times 120 \times 0.02 \times 600 \times 0.01 \times 0.3 } = 7.099
$$

Since $N ( - 1 . 6 4 5 ) = 0 . 0 5 ,$ , the 5-day 95% VaR is $1.645 \times \sqrt{5} \times 7  ,  099 = 526  ,  110$ .
<!-- page 532 -->

# 22.5 THE QUADRATIC MODEL

When a portfolio includes options, the linear model is an approximation. It does not take account of the gamma of the portfolio. As discussed in Chapter 19, delta is defined as the rate of change of the portfolio value with respect to an underlying market variable and gamma is defined as the rate of change of the delta with respect to the market variable. Gamma measures the curvature of the relationship between the portfolio value and an underlying market variable.

Figure 22.4 shows the impact of a nonzero gamma on the probability distribution of the value of the portfolio. When gamma is positive, the probability distribution tends to be positively skewed; when gamma is negative, it tends to be negatively skewed. Figures 22.5 and 22.6 illustrate the reason for this result. Figure 22.5 shows the relationship between the value of a long call option and the price of the underlying asset. A long call is an example of an option position with positive gamma. The figure shows that, when the probability distribution for the price of the underlying asset at the end of 1 day is normal, the probability distribution for the option price is positively skewed.7 Figure 22.6 shows the relationship between the value of a short call position and the price of the underlying asset. A short call position has a negative gamma. In this case, we see that a normal distribution for the price of the underlying asset at the end of 1 day gets mapped into a negatively skewed distribution for the value of the option position.

The VaR for a portfolio is critically dependent on the left tail of the probability distribution of the portfolio value. For example, when the confidence level used is 99%, the VaR is the value in the left tail below which there is only 1% of the distribution. As indicated in Figures 22.4a and 22.5, a positive gamma portfolio tends to have a less heavy left tail than the normal distribution. If the distribution of ∆P is normal, the calculated VaR tends to be too high. Similarly, as indicated in Figures 22.4b and 22.6, a negative gamma portfolio tends to have a heavier left tail than the normal distribution. If the distribution of $\Delta P$ is normal, the calculated VaR tends to be too low.

For a more accurate estimate of VaR than that given by the linear model, both delta and gamma measures can be used to relate $\Delta P$ to the $\Delta x _ { i } .$ Consider a portfolio dependent on a single asset whose price is S. Suppose $\delta$ and $\gamma$ are the delta and gamma

Figure 22.4 Probability distribution for value of portfolio: (a) positive gamma; (b) negative gamma.

![](../images/ab894e9492adec10e7951ab9b32f36ee9029997d92373531e6636fb263f498fe.png)
<!-- page 533 -->

Figure 22.5 Translation of normal probability distribution for asset into probability distribution for value of a long call on asset.

![](../images/f1b8f7a4e676317cd3b1fe3c36555dee573ad1592647cce69162a947e2081eed.png)

Figure 22.6 Translation of normal probability distribution for asset into probability distribution for value of a short call on asset.

![](../images/86303c372d18679432f4ce2b7807dc387ccb540f230c186d5eb0903de5edd416.png)
<!-- page 534 -->

of the portfolio. From the appendix to Chapter 19, the equation

$$
\begin{array} { r } { \Delta P = \delta   \Delta S + \frac { 1 } { 2 } { \gamma ( \Delta S ) } ^ { 2 } } \end{array}
$$

is an improvement over the approximation in equation (22.4).8 Setting

reduces this to

$$
\begin{array} { c } { { \displaystyle \Delta x = \frac { \Delta S } { S } } } \\ { { } } \\ { { \displaystyle \Delta P = S \delta   \Delta x + \frac { 1 } { 2 } S ^ { 2 } \gamma ( \Delta x ) ^ { 2 } } } \end{array}\tag{ð22:6Þ}
$$

More generally for a portfolio with n underlying market variables, with each instrument in the portfolio being dependent on only one of the market variables, equation (22.6) becomes

$$
\Delta P = \sum_{i = 1}^{n} S_{i} \delta_{i}   \Delta x_{i} + \sum_{i = 1}^{n} {}_{2}^{1} S_{i}^{2} \gamma_{i} \left( \Delta x_{i} \right)^{2}
$$

where $S _ { i }$ is the value of the ith market variable, and $\delta _ { i }$ and $\gamma _ { i }$ are the delta and gamma of the portfolio with respect to the ith market variable. When individual instruments in the portfolio may be dependent on more than one market variable, this equation takes the more general form

$$
\Delta P = \sum _ { i = 1 } ^ { n } S _ { i } \delta _ { i }   \Delta x _ { i } + \sum _ { i = 1 } ^ { n } \sum _ { j = 1 } ^ { n } \frac { 1 } { 2 } S _ { i } S _ { j } \gamma _ { i j }   \Delta x _ { i }   \Delta x _ { j } ,\tag{ð22:7Þ}
$$

where $\gamma _ { i j }$ is $\mathbf { a }$ ‘‘cross gamma’’ defined as

$$
\gamma _ { i j }   =   \frac { \partial ^ { 2 } P } { \partial S _ { i }   \partial S _ { j } }
$$

Equation (22.7) is not as easy to work with as equation (22.1), but it can be used to calculate moments for $\Delta P .$ A result in statistics known as the Cornish–Fisher expansion can be used to estimate percentiles of the probability distribution from the moments.9

# 22.6 MONTE CARLO SIMULATION

As an alternative to the procedure described so far, the model-building approach can be implemented using Monte Carlo simulation to generate the probability distribution

$$
\begin{array} { r } { \Delta P = \Theta   \Delta t + \delta   \Delta S + \frac { 1 } { 2 } \gamma ( \Delta S ) ^ { 2 } } \end{array}
$$
<!-- page 535 -->

for ∆P. Suppose we wish to calculate a 1-day VaR for a portfolio. The procedure is as follows:

1. Value the portfolio today in the usual way using the current values of market variables.

2. Sample once from the multivariate normal probability distribution of the $\Delta x _ { i } . ^ { \mathrm { ~ l ~ } }$ 10

3. Use the values of the $\Delta x _ { i }$ that are sampled to determine the value of each market variable at the end of one day.

4. Revalue the portfolio at the end of the day in the usual way.

5. Subtract the value calculated in Step 1 from the value in Step 4 to determine a sample $\Delta P .$

6. Repeat Steps 2 to 5 many times to build up a probability distribution for $\Delta P .$

The VaR is calculated as the appropriate percentile of the probability distribution of $\Delta P .$ Suppose, for example, that we calculate 5,000 different sample values of $\Delta P$ in the way just described. The 1-day 99% VaR is the value of $\Delta P$ for the 50th worst outcome; the 1-day VaR 95% is the value of $\Delta P$ for the 250th worst outcome; and so on.11 The N $\sqrt { N } . ]$

day VaR is usually assumed to be the 1-day VaR multiplied by ThedrawbackofMonteCarlosimulationisthatittendsto owbecausea company’s complete portfolio (which might consist of hundreds of thousands of different instruments) has to be revalued many times.13 One way of speeding things up is to assume that equation (22.7) describes the relationship between ∆P and the ∆xi. We can then jump straight from Step 2 to Step 5 in the Monte Carlo simulation and avoid the need for a complete revaluation of the portfolio. This is sometimes referred to as the partial simulation approach. A similar approach is sometimes used when implementing historical simulation.

# 22.7 COMPARISON OF APPROACHES

We have discussed two methods for estimating VaR: the historical simulation approach and the model-building approach. The advantages of the model-building approach are that results can be produced very quickly and it can easily be used in conjunction with volatility updating schemes such as those we will describe in the next chapter. The main disadvantage of the model-building approach is that it assumes that the market variables have a multivariate normal distribution. In practice, daily changes in market variables often have distributions with tails that are quite different from the normal distribution. This is illustrated in Table 20.1.

The historical simulation approach has the advantage that historical data determine the joint probability distribution of the market variables. It also avoids the need for
<!-- page 536 -->

cash-flow mapping. The main disadvantages of historical simulation are that it is computationally slow and does not easily allow volatility updating schemes to be used.14

One disadvantage of the model-building approach is that it tends to give poor results for low-delta portfolios (see Problem 22.21).

# 22.8 STRESS TESTING AND BACK TESTING

In addition to calculating VaR, many companies carry out what is known as stress testing. This involves estimating how a company’s portfolio would have performed under some of the most extreme market moves seen in the last 10 to 20 years.

For example, to test the impact of an extreme movement in US equity prices, a company might set the percentage changes in all market variables equal to those on October 19, 1987 (when the S&P 500 moved by 22.3 standard deviations). If this is considered to be too extreme, the company might choose January 8, 1988 (when the S&P 500 moved by 6.8 standard deviations). To test the effect of extreme movements in UK interest rates, the company might set the percentage changes in all market variables equal to those on April 10, 1992 (when 10-year bond yields moved by 7.7 standard deviations).

The scenarios used in stress testing are also sometimes generated by senior management. One technique sometimes used is to ask senior management to meet periodically and ‘‘brainstorm’’ to develop extreme scenarios that might occur given the current economic environment and global uncertainties.

Stress testing can be considered as a way of taking into account extreme events that do occur from time to time but are virtually impossible according to the probability distributions assumed for market variables. A 5-standard-deviation daily move in a market variable is one such extreme event. Under the assumption of a normal distribution, it happens about once every 7,000 years, but, in practice, it is not uncommon to see a 5-standard-deviation daily move once or twice every 10 years.

Following the credit crisis of 2007 and 2008, regulators have proposed the calculation of stressed VaR. This is VaR based on a historical simulation of how market variables moved during a period of stressed market conditions (such as those in 2008).

Whatever the method used for calculating VaR, an important reality check is back testing. It involves testing how well the VaR estimates would have performed in the past. Suppose that we are calculating a 1-day 99% VaR. Back testing would involve looking at how often the loss in a day exceeded the 1-day 99% VaR that would have been calculated for that day. If this happened on about 1% of the days, we can feel reasonably comfortable with the methodology for calculating VaR. If it happened on, say, 7% of days, the methodology is suspect.

# 22.9 PRINCIPAL COMPONENTS ANALYSIS

One approach to handling the risk arising from groups of highly correlated market variables is principal components analysis. This is a standard statistical tool with many
<!-- page 537 -->

Table 22.7 Factor loadings for swap data.

<table><tbody><tr><td></td><td>PC1</td><td>PC2</td><td>PC3</td><td>PC4</td><td>PC5</td><td>PC6</td><td>PC7</td><td>PC8</td></tr><tr><td>1y</td><td>0.216</td><td>-0.501</td><td>0.627</td><td>-0.487</td><td>0.122</td><td>0.237</td><td>0.011</td><td>-0.034</td></tr><tr><td>2y</td><td>0.331</td><td>-0.429</td><td>0.129</td><td>0.354</td><td>-0.212</td><td>-0.674</td><td>-0.100</td><td>0.236</td></tr><tr><td>3y</td><td>0.372</td><td>-0.267</td><td>-0.157</td><td>0.414</td><td>-0.096</td><td>0.311</td><td>0.413</td><td>-0.564</td></tr><tr><td>4y</td><td>0.392</td><td>-0.110</td><td>-0.256</td><td>0.174</td><td>-0.019</td><td>0.551</td><td>-0.416</td><td>0.512</td></tr><tr><td>5y</td><td>0.404</td><td>0.019</td><td>-0.355</td><td>-0.269</td><td>0.595</td><td>-0.278</td><td>-0.316</td><td>-0.327</td></tr><tr><td>7y</td><td>0.394</td><td>0.194</td><td>-0.195</td><td>-0.336</td><td>0.007</td><td>-0.100</td><td>0.685</td><td>0.422</td></tr><tr><td>10y</td><td>0.376</td><td>0.371</td><td>0.068</td><td>-0.305</td><td>-0.684</td><td>-0.039</td><td>-0.278</td><td>-0.279</td></tr><tr><td>30y</td><td>0.305</td><td>0.554</td><td>0.575</td><td>0.398</td><td>0.331</td><td>0.022</td><td>0.007</td><td>0.032</td></tr></tbody></table>

applications in risk management. It takes historical data on movements in the market variables and attempts to define a set of components or factors that explain the movements.

The approach is best illustrated with an example. The market variables we will consider are swap rates with maturities 1 year, 2 years 3 years, 4 years, 5 years, 7 years, 10 years, and 30 years. Tables 22.7 and 22.8 show results produced for these market variables using 2,780 daily observations between 2000 and 2011. The first column in Table 22.7 shows the maturities of the rates that were considered. The remaining eight columns in the table show the eight factors (or principal components) describing the rate moves. The first factor, shown in the column labeled PC1, corresponds to a roughly parallel shift in the yield curve. When we have one unit of that factor, the 1-year rate increases by 0.216 basis points, the 2-year rate increases by 0.331 basis points, and so on. The second factor is shown in the column labeled PC2. It corresponds to a ‘‘twist’’ or change of slope of the yield curve. Rates between 1 year and 4 years move in one direction; rates between 5 years and 30 years move in the other direction. The third factor corresponds to a ‘‘bowing’’ of the yield curve. Relatively short rates (1 year and 2 year) and relatively long rates (10 year and 30 year) move in one direction; the intermediate rates move in the other direction. The interest rate move for a particular factor is known as factor loading. In our example, the first factor’s loading for the 1-year rate is 0.216.15

Because there are eight rates and eight factors, the interest rate changes observed on any given day can always be expressed as a linear sum of the factors by solving a set of eight simultaneous equations. The quantity of a particular factor in the interest rate changes on a particular day is known as the factor score for that day.

The importance of a factor is measured by the standard deviation of its factor score. The standard deviations of the factor scores in our example are shown in Table 22.8 and the factors are listed in order of their importance. The numbers in Table 22.8 are measured in basis points. A quantity of the first factor equal to 1 standard deviation, therefore, corresponds to the 1-year rate moving by $0.21\overline{6} \times 17.55 = 3.78$ basis points, the 2-year rate moving by $0.33\dot{1} \times 17.55 = 5.81.$ basis points, and so on.

Software for carrying out the calculations underlying Tables 22.7 and 22.8 is on the
<!-- page 538 -->

Table 22.8 Standard deviation of factor scores (basis points).

<table><tbody><tr><td>PC1</td><td>PC2</td><td>PC3</td><td>PC4</td><td>PC5</td><td>PC6</td><td>PC7</td><td>PC8</td></tr><tr><td>17.55</td><td>4.77</td><td>2.08</td><td>1.29</td><td>0.91</td><td>0.73</td><td>0.56</td><td>0.53</td></tr></tbody></table>

author’s website. The factors have the property that the factor scores are uncorrelated across the data. For instance, in our example, the first factor score (amount of parallel shift) is uncorrelated with the second factor score (amount of twist) across the 2,780 days. The variances of the factor scores have the property that they add up to the total variance of the data. From Table 22.8, the total variance of the original data (that is, sum of the variance of the observations on the 1-year rate, the variance of the observations on the 2-year rate, and so on) is

$$
17.55^{2}+4.77^{2}+2.08^{2}+\cdots+0.53^{2}=338.8
$$

From this it can be seen that the first factor accounts for $17.55^{2}/338.8=90.9\%$ of the variance in the original data; the first two factors account for

$$
(17.55^{2}+4.77^{2})/338.8=97.7\%
$$

of the variance in the data; the third factor accounts for a further 1.3% of the variance. This shows that most of the risk in interest rate moves is accounted for by the first two or three factors. It suggests that we can relate the risks in a portfolio of interest rate

Figure 22.7 The three most important factors driving movements in swap rates.

![](../images/105085a2e1cf6e8dfb21901dbe6c9391ccb76aeb9acb9e5155a13963b13f77df.png)
<!-- page 539 -->

dependent instruments to movements in these factors instead of considering all eight interest rates.

The three most important factors from Table 22.7 are plotted in Figure 22.7.16

# Using Principal Components Analysis to Calculate VaR

To illustrate how a principal components analysis can be used to calculate VaR, consider a portfolio with the exposures to interest rate moves shown in Table 22.9. A 1-basis-point change in the 3-year rate causes the portfolio value to increase by $10 million, a 1-basispoint change in the 4-year rate causes it to increase by $4 million, and so on. Suppose the first two factors are used to model rate moves. (As mentioned above, this captures 97.7% of the variance in rate moves.) Using the data in Table 22.7, the exposure to the first factor (measured in millions of dollars per factor score basis point) is

$$
10 \times 0.372 + 4 \times 0.392 - 8 \times 0.404 - 7 \times 0.394 + 2 \times 0.376 = -0.05
$$

and the exposure to the second factor is

$$
10 \times (-0.267) + 4 \times (-0.110) - 8 \times 0.019 - 7 \times 0.194 + 2 \times 0.371 = -3.87
$$

Suppose that $f _ { 1 }$ and $f _ { 2 }$ are the factor scores (measured in basis points). The change in the portfolio value is, to a good approximation, given by

$$
\Delta P = - 0 . 0 5 f _ { 1 } - 3 . 8 7 f _ { 2 }
$$

The factor scores are uncorrelated and have the standard deviations given in Table 22.8. The standard deviation of $\Delta P$ is therefore

$$
\sqrt{0.05^{2} \times 17.55^{2} + 3.87^{2} \times 4.77^{2}} = 18.48
$$

Hence, the 1-day 99% VaR is $18.48 \times 2.326 = 42.99$ . Note that the data in Table 22.9 are such that there is very little exposure to the first factor and significant exposure to the second factor. Using only one factor would significantly understate VaR (see Problem 22.11). The duration-based method for handling interest rates, mentioned in Section 22.4, would also significantly understate VaR as it considers only parallel shifts in the yield curve.

A principal components analysis can in theory be used for market variables other than interest rates. Suppose that a financial institution has exposures to a number of

Table 22.9 Change in portfolio value for a 1-basis-point rate move ($ millions).

<table><tr><td>$3 – y e a r$</td><td>$\scriptstyle { 4 - y e a r }$</td><td>$5 { \textminus } y e a r$</td><td>$7 – y e a r$</td><td>$I 0 – y e a r$</td></tr><tr><td>rate</td><td>rate</td><td>rate</td><td>rate</td><td>rate</td></tr><tr><td>$+ 1 0$</td><td>$+ 4$</td><td>-8</td><td>$^ { - 7 }$</td><td>$+ 2$</td></tr></table>
<!-- page 540 -->

different stock indices. A principal components analysis can be used to identify factors describing movements in the indices and the most important of these can be used to replace the market indices in a VaR analysis. How effective a principal components analysis is for a group of market variables depends on how closely correlated they are.

As explained earlier in the chapter, VaR is usually calculated by relating the actual changes in a portfolio to percentage changes in market variables (the ∆x). For a VaR calculation, it may therefore be most appropriate to carry out a principal components analysis on percentage changes in market variables rather than actual changes.

# SUMMARY

A value at risk (VaR) calculation is aimed at making a statement of the form: ‘‘We are X percent certain that we will not lose more than V dollars in the next N days.’’ The variable V is the VaR, X% is the confidence level, and N days is the time horizon.

One approach to calculating VaR is historical simulation. This involves creating a database consisting of the daily movements in all market variables over a period of time. The first simulation trial assumes that the percentage changes in each market variable are the same as those on the first day covered by the database; the second simulation trial assumes that the percentage changes are the same as those on the second day; and so on. The change in the portfolio value, ∆P, is calculated for each simulation trial, and the VaR is calculated as the appropriate percentile of the probability distribution of ∆P.

An alternative is the model-building approach. This is relatively straightforward if two assumptions can be made:

1. The change in the value of the portfolio (∆P) is linearly dependent on percentage changes in market variables.

2. The percentage changes in market variables are multivariate normally distributed.

The probability distribution of ∆P is then normal, and there are analytic formulas for relating the standard deviation of ∆P to the volatilities and correlations of the underlying market variables. The VaR can be calculated from well-known properties of the normal distribution.

When a portfolio includes options, ∆P is not linearly related to the percentage changes in market variables. From knowledge of the gamma of the portfolio, we can derive an approximate quadratic relationship between ∆P and percentage changes in market variables. Monte Carlo simulation can then be used to estimate VaR.

In the next chapter we discuss how volatilities and correlations can be estimated and monitored.

# FURTHER READING

Artzner P., F. Delbaen, J.-M. Eber, and D. Heath. ‘‘Coherent Measures of Risk,’’ Mathematical Finance, 9 (1999): 203–28.

Basak, S., and A. Shapiro. ‘‘Value-at-Risk-Based Risk Management: Optimal Policies and Asset Prices,’’ Review of Financial Studies, 14, 2 (2001): 371–405.
<!-- page 541 -->

Boudoukh, J., M. Richardson, and R. Whitelaw. ‘‘The Best of Both Worlds,’’ Risk, May 1998: 64–67.

Dowd, K. Beyond Value at Risk: The New Science of Risk Management. New York: Wiley, 1998.

Duffie, D., and J. Pan. ‘‘An Overview of Value at Risk,’’ Journal of Derivatives, 4, 3 (Spring 1997): 7–49.

Embrechts, P., C. Kluppelberg, and T. Mikosch. Modeling Extremal Events for Insurance and Finance. New York: Springer, 1997.

Hull, J. C., and A. White. ‘‘Value at Risk When Daily Changes in Market Variables Are Not Normally Distributed,’’ Journal of Derivatives, 5 (Spring 1998): 9–19.

Hull, J. C., and A. White. ‘‘Incorporating Volatility Updating into the Historical Simulation Method for Value at Risk,’’ Journal of Risk, 1, 1 (1998): 5–19.

Jackson, P., D. J. Maude, and W. Perraudin. ‘‘Bank Capital and Value at Risk.’’ Journal of Derivatives, 4, 3 (Spring 1997): 73–90.

Jamshidian, F., and Y. Zhu. ‘‘Scenario Simulation Model: Theory and Methodology,’’ Finance and Stochastics, 1 (1997): 43–67.

Jorion, P. Value at Risk, 3rd edn. McGraw-Hill, 2007.

Longin, F. M. ‘‘Beyond the VaR,’’ Journal of Derivatives, 8, 4 (Summer 2001): 36–48.

Marshall, C., and M. Siegel. ‘‘Value at Risk: Implementing a Risk Measurement Standard,’’ Journal of Derivatives 4, 3 (Spring 1997): 91–111.

Neftci, S. ‘‘Value at Risk Calculations, Extreme Events and Tail Estimation,’’ Journal of Derivatives, 7, 3 (Spring 2000): 23–38.

Rich, D. ‘‘Second Generation VaR and Risk-Adjusted Return on Capital,’’ Journal of Derivatives, 10, 4 (Summer 2003): 51–61.

# Practice Questions (Answers in Solutions Manual)

22.1. Consider a position consisting of a $100,000 investment in asset A and a $100,000 investment in asset B. Assume that the daily volatilities of both assets are 1% and that the coefficient of correlation between their returns is 0.3. What is the 5-day 99% VaR for the portfolio?

22.2. Describe three ways of handling instruments that are dependent on interest rates when the model-building approach is used to calculate VaR. How would you handle these instruments when historical simulation is used to calculate VaR?

22.3. A financial institution owns a portfolio of options on the US dollar–sterling exchange rate. The delta of the portfolio is 56.0. The current exchange rate is 1.5000. Derive an approximate linear relationship between the change in the portfolio value and the percentage change in the exchange rate. If the daily volatility of the exchange rate is 0.7%, estimate the 10-day 99% VaR.

22.4. Suppose you know that the gamma of the portfolio in the previous question is 16.2. How does this change your estimate of the relationship between the change in the portfolio value and the percentage change in the exchange rate?

22.5. Suppose that the daily change in the value of a portfolio is, to a good approximation, linearly dependent on two factors, calculated from a principal components analysis. The delta of a portfolio with respect to the first factor is 6 and the delta with respect to the second factor is —4. The standard deviations of the factors are 20 and 8, respectively. What is the 5-day 90% VaR?
<!-- page 542 -->

22.6. Suppose that a company has a portfolio consisting of positions in stocks and bonds. Assume that there are no derivatives. Explain the assumptions underlying (a) the linear model and (b) the historical simulation model for calculating VaR.

22.7. Explain how an interest rate swap is mapped into a portfolio of zero-coupon bonds with standard maturities for the purposes of a VaR calculation.

22.8. Explain the difference between value at risk and expected shortfall.

22.9. Explain why the linear model can provide only approximate estimates of VaR for a portfolio containing options.

22.10. Some time ago a company entered into a forward contract to buy £1 million for $1.5 million. The contract now has 6 months to maturity. The daily volatility of a 6-month zero-coupon sterling bond (when its price is translated to dollars) is 0.06% and the daily volatility of a 6-month zero-coupon dollar bond is 0.05%. The correlation between returns from the two bonds is 0.8. The current exchange rate is 1.53. Calculate the standard deviation of the change in the dollar value of the forward contract in 1 day. What is the 10-day 99% VaR? Assume that the 6-month interest rate in both sterling and dollars is 5% per annum with continuous compounding.

22.11. The text calculates a VaR estimate for the example in Table 22.9 assuming two factors. How does the estimate change if you assume (a) one factor and (b) three factors.

22.12. A bank has a portfolio of options on an asset. The delta of the options is –30 and the gamma is —5. Explain how these numbers can be interpreted. The asset price is 20 and its volatility is 1% per day. Adapt Sample Application E in the DerivaGem Application Builder software to calculate VaR.

22.13. Suppose that in Problem 22.12 the vega of the portfolio is -2 per 1% change in the annual volatility. Derive a model relating the change in the portfolio value in 1 day to delta, gamma, and vega. Explain without doing detailed calculations how you would use the model to calculate a VaR estimate.

22.14. The one-day 99% VaR is calculated for the four-index example in Section 22.2 as $253,385. Look at the underlying spreadsheets on the author’s website and calculate: (a) the one-day 95% VaR and (b) the one-day 97% VaR.

22.15. Use the spreadsheets on the author’s website to calculate the one-day 99% VaR, using the basic methodology in Section 22.2, if the four-index portfolio considered in Section 22.2 is equally divided between the four indices.

# Further Questions

22.16. A company has a position in bonds worth $6 million. The modified duration of the portfolio is 5.2 years. Assume that only parallel shifts in the yield curve can take place and that the standard deviation of the daily yield change (when yield is measured in percent) is 0.09. Use the duration model to estimate the 20-day 90% VaR for the portfolio. Explain carefully the weaknesses of this approach to calculating VaR. Explain two alternatives that give more accuracy.

22.17. Consider a position consisting of a $300,000 investment in gold and a $500,000 investment in silver. Suppose that the daily volatilities of these two assets are 1.8% and 1.2%, respectively, and that the coefficient of correlation between their returns is 0.6.
<!-- page 543 -->

What is the 10-day 97.5% VaR for the portfolio? By how much does diversification reduce the VaR?

22.18. Consider a portfolio of options on a single asset. Suppose that the delta of the portfolio is 12, the value of the asset is $10, and the daily volatility of the asset is 2%. Estimate the 1-day 95% VaR for the portfolio from the delta. Suppose next that the gamma of the portfolio is —2.6. Derive a quadratic relationship between the change in the portfolio value and the percentage change in the underlying asset price in one day. How would you use this in a Monte Carlo simulation?

22.19. A company has a long position in a 2-year bond and a 3-year bond, as well as a short position in a 5-year bond. Each bond has a principal of $100 and pays a 5% coupon annually. Calculate the company’s exposure to the 1-year, 2-year, 3-year, 4-year, and 5-year rates. Use the data in Tables 22.7 and 22.8 to calculate a 20-day 95% VaR on the assumption that rate changes are explained by (a) one factor, (b) two factors, and (c) three factors. Assume that the zero-coupon yield curve is flat at 5%.

22.20. A bank has written a call option on one stock and a put option on another stock. For the first option the stock price is 50, the strike price is 51, the volatility is 28% per annum, and the time to maturity is 9 months. For the second option the stock price is 20, the strike price is 19, the volatility is 25% per annum, and the time to maturity is 1 year. Neither stock pays a dividend, the risk-free rate is 6% per annum, and the correlation between stock price returns is 0.4. Calculate a 10-day 99% VaR:

(a) Using only deltas

(b) Using the partial simulation approach

(c) Using the full simulation approach.

22.21. A common complaint of risk managers is that the model-building approach (either linear or quadratic) does not work well when delta is close to zero. Test what happens when delta is close to zero by using Sample Application E in the DerivaGem Applications. (You can do this by experimenting with different option positions and adjusting the position in the underlying to give a delta of zero.) Explain the results you get.

22.22. Suppose that the portfolio considered in Section 22.2 has (in $000s) 3,000 in DJIA, 3,000 in FTSE, 1,000 in CAC 40 and 3,000 in Nikkei 225. Use the spreadsheet on the author’s website to calculate what difference this makes to the one-day 99% VaR that is calculated in Section 22.2.
