<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 567-593 | Chapter 24. Credit risk -->

<!-- page 567 -->

# Credit Risk

Most of the derivatives considered so far in this book have been concerned with market risk. In this chapter we consider another important risk for financial institutions: credit risk. Most financial institutions devote considerable resources to the measurement and management of credit risk. Regulators have for many years required banks to keep capital to reflect the credit risks they are bearing.

Credit risk arises from the possibility that borrowers and counterparties in derivatives transactions may default. This chapter discusses a number of different approaches to estimating the probability that a company will default and explains the key difference between risk-neutral and real-world probabilities of default. It examines the nature of the credit risk in over-the-counter derivatives transactions and discusses the clauses derivatives dealers write into their contracts to reduce credit risk. It also covers default correlation, Gaussian copula models, and the estimation of credit value at risk.

Chapter 25 will discuss credit derivatives and show how ideas introduced in this chapter can be used to value these instruments.

# 24.1 CREDIT RATINGS

Rating agencies, such as Moody’s, S&P, and Fitch, are in the business of providing ratings describing the creditworthiness of corporate bonds. The best rating assigned by Moody’s is Aaa. Bonds with this rating are considered to have almost no chance of defaulting. The next best rating is Aa. Following that comes A, Baa, Ba, B, Caa, Ca, and C. Only bonds with ratings of Baa or above are considered to be investment grade. The S&P and Fitch ratings corresponding to Moody’s Aaa, Aa, A, Baa, Ba, B, Caa, Ca, and C are AAA, AA, A, BBB, BB, B, CCC, CC, and C, respectively. To create finer rating measures, Moody’s divides its Aa rating category into Aa1, Aa2, and Aa3, its A category into A1, A2, and A3, and so on. Similarly, S&P and Fitch divide their AA rating category into AA+, AA, and AA-, their A rating category into A+, A, and A-, and so on. Moody’s Aaa category and the S&P/Fitch AAA category are not subdivided, nor usually are the two lowest rating categories.
<!-- page 568 -->

# 24.2 HISTORICAL DEFAULT PROBABILITIES

Table 24.1 is typical of the data produced by rating agencies. It shows the default experience during a 20-year period of bonds that had a particular rating at the beginning of the period. For example, a bond with a credit rating of Baa has a 0.177% chance of defaulting by the end of the first year, a 0.495% chance of defaulting by the end of the second year, and so on. The probability of a bond defaulting during a particular year can be calculated from the table. For example, the probability that a bond initially rated Baa will default during the second year is $0.495 - 0.177 = \dot{0}.318\%.$ .

Table 24.1 shows that, for investment-grade bonds, the probability of default in a year tends to be an increasing function of time (e.g., the probabilities of an A-rated bond defaulting during years 0–5, 5–10, 10–15, and 15–20 are 0.870%, 1.610%, 1.775%, and 2.586%, respectively). This is because the bond issuer is initially considered to be creditworthy, and the more time that elapses, the greater the possibility that its financial health will decline. For bonds with a poor credit rating, the probability of default is often a decreasing function of time (e.g., the probabilities that a B-rated bond will default during years 0–5, 5–10, 10–15, and 15–20 are 24.613%, 17.334%, 10.270%, and 5.867%, respectively). The reason here is that, for a bond with a poor credit rating, the next year or two may be critical. The longer the issuer survives, the greater the chance that its financial health improves.

# Hazard Rates

From Table 24.1 we can calculate the probability of a bond rated Caa or below defaulting during the third year as $36.908 - 27.867 = 9.041\%$ . We will refer to this as the unconditional default probability. It is the probability of default during the third year as seen today. The probability that the bond will survive until the end of year 2 is $100-27.867=72.1\bar{3}3\%$ . The probability that it will default during the third year conditional on no earlier default is therefore 0:09041=0:72133, or 12.53%.

The 12.53% we have just calculated is a conditional probability for a 1-year time period. Suppose instead that we consider a short time period of length ∆t. The hazard rate λ(t) at time t is defined so that λ(t) ∆t is the probability of default between time t and t þ ∆t conditional on no earlier default.

If VðtÞ is the cumulative probability of the company surviving to time t (i.e., no default by time t), the conditional probability of default between time t and $t + \Delta t$ is

Table 24.1 Average cumulative default rates (%), 1970–2012, from Moody’s.

<table><tbody><tr><td>Term (years):</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>7</td><td>10</td><td>15</td><td>20</td></tr><tr><td>Aaa</td><td>0.000</td><td>0.013</td><td>0.013</td><td>0.037</td><td>0.106</td><td>0.247</td><td>0.503</td><td>0.935</td><td>1.104</td></tr><tr><td>Aa</td><td>0.022</td><td>0.069</td><td>0.139</td><td>0.256</td><td>0.383</td><td>0.621</td><td>0.922</td><td>1.756</td><td>3.135</td></tr><tr><td>A</td><td>0.063</td><td>0.203</td><td>0.414</td><td>0.625</td><td>0.870</td><td>1.441</td><td>2.480</td><td>4.255</td><td>6.841</td></tr><tr><td>Baa</td><td>0.177</td><td>0.495</td><td>0.894</td><td>1.369</td><td>1.877</td><td>2.927</td><td>4.740</td><td>8.628</td><td>12.483</td></tr><tr><td>Ba</td><td>1.112</td><td>3.083</td><td>5.424</td><td>7.934</td><td>10.189</td><td>14.117</td><td>19.708</td><td>29.172</td><td>36.321</td></tr><tr><td>B</td><td>4.051</td><td>9.608</td><td>15.216</td><td>20.134</td><td>24.613</td><td>32.747</td><td>41.947</td><td>52.217</td><td>58.084</td></tr><tr><td>Caa-C</td><td>16.448</td><td>27.867</td><td>36.908</td><td>44.128</td><td>50.366</td><td>58.302</td><td>69.483</td><td>79.178</td><td>81.248</td></tr></tbody></table>
<!-- page 569 -->

$[ V ( t ) - V ( t + \Delta t ) ] / V ( t )$ . Since this equals $\lambda ( t )   \Delta t ,$ it follows that

$$
V ( t + \Delta t ) - V ( t ) = - \lambda ( t ) V ( t )   \Delta t
$$

Taking limits

$$
\cfrac { d V ( t ) } { d t } = - \lambda ( t ) V ( t )
$$

from which

$$
V ( t ) = e ^ { - \int _ { 0 } ^ { t } \lambda ( \tau ) d \tau }
$$

Defining $Q ( t )$ as the probability of default by time $t ,$ so that $Q ( t ) = 1 - V ( t )$ , gives

or

$$
\begin{aligned} &Q(t) = 1 - e^{-\int_{0}^{t} \lambda(\tau)d\tau}\\ &\quad Q(t) = 1 - e^{-\bar{\lambda}(t)t}\\ \end{aligned}\tag{ð24:1Þ}
$$

where $\bar { \lambda } ( t )$ is the average hazard rate between time $0$ and time t. Another term used for the hazard rate is default intensity.

# 24.3 RECOVERY RATES

When a company goes bankrupt, those that are owed money by the company file claims against the assets of the company.1 Sometimes there is a reorganization in which these creditors agree to a partial payment of their claims. In other cases the assets are sold by the liquidator and the proceeds are used to meet the claims as far as possible. Some claims typically have priority over other claims and are met more fully.

The recovery rate for a bond is normally defined as the bond’s market value a few days after a default, as a percent of its face value. Table 24.2 provides historical data on average recovery rates for different categories of bonds. The average recovery rate ranges from 51.6% for bonds that are both senior to other lenders and secured to 24.7% for bonds that rank after other lenders with a security interest that is subordinate to other lenders.

Table 24.2 Recovery rates on corporate bonds as a percentage of face value, 1982–2012, from Moody’s.

<table><tbody><tr><td>Class</td><td>Average recovery rate (%)</td></tr><tr><td>Senior secured bond</td><td>51.6</td></tr><tr><td>Senior unsecured bond</td><td>37.0</td></tr><tr><td>Senior subordinated bond</td><td>30.9</td></tr><tr><td>Subordinated bond</td><td>31.5</td></tr><tr><td>Junior subordinated bond</td><td>24.7</td></tr></tbody></table>
<!-- page 570 -->

# The Dependence of Recovery Rates on Default Rates

In Chapter 8, we saw that one of the lessons from the credit crisis of 2007 is that the average recovery rate on mortgages is negatively related to the mortgage default rate. As the mortgage default rate increases, foreclosures lead to more houses being offered for sale and a decline in house prices. This in turn results in a decline in recovery rates.

The average recovery rate on corporate bonds exhibits a similar negative dependence on default rates.2 In a year when the number of bonds defaulting is low, economic conditions are usually good and the average recovery rate on those bonds that do default might be as high as 60%; in a year when the default rate on corporate bonds is high, economic conditions are usually poor and the average recovery rate on the defaulting bonds might be as low as 30%. The result of the negative dependence is that a bad year for defaults is doubly bad for a lender because it is usually accompanied by a low recovery rate.

# 24.4 ESTIMATING DEFAULT PROBABILITIES FROM BOND YIELD SPREADS

Tables such as Table 24.1 provide one way of estimating default probabilities. Another approach is to look at bond yield spreads. A bond’s yield spread is the excess of the promised yield on the bond over the risk-free rate. The usual assumption is that the excess yield is compensation for the possibility of default.3

Suppose that the bond yield spread for a T-year bond is sðTÞ per annum. This means that the average loss rate on the bond between time 0 and time T should be approximately $s ( T )$ per annum. Suppose that the average hazard rate during this time is $\left[ \bar { \lambda } ( T ) \right.$ . Another expression for the average loss rate is $\bar { \lambda } ( T ) ( 1 - R )$ , where R is the estimated recovery rate. This means that it is approximately true that

$$
\bar { \lambda } ( T ) ( 1 - R ) = s ( T )
$$

or

$$
\bar { \lambda } ( T ) = \frac { s ( T ) } { 1 - R }\tag{ð24:2Þ}
$$

The approximation works very well in a wide range of situations.

# Example 24.1

Suppose that 1-year, 2-year, and 3-year bonds issued by a corporation yield 150, 180, and 195 basis points more than the risk-free rate, respectively. If the recovery rate is estimated at 40%, the average hazard rate for year 1 given by equation (24.2) is $:0.0150/(1-0.4)=0.025$ or 2.5% per annum. Similarly, the average hazard rate for years 1 and 2 is 0:0180=ð1 一 0:4Þ¼ 0:030 or 3.0% per annum, and the average hazard rate for all three years is $0.\dot{0}195/(1-0.4)=0.\dot{0}325$ or 3.25%. These results imply that the average hazard rate for the second year is
<!-- page 571 -->

$2 \times 0.03 - 1 \times 0.025 = 0.035   or   3.5\%$ and that the average hazard rate for the third year is $3 \times 0.0325 - 2 \times 0.03 = 0.0375 \; \text{。 }$ or 3.75%.

# Matching Bond Prices

For a more precise calculation we can choose hazard rates so that they match bond prices. The approach is similar to the bootstrap method for calculating a zero-coupon yield curve described in Section 4.5. Suppose that bonds with maturities $t _ { i }$ are used, where $t _ { 1 } < t _ { 2 } < t _ { 3 } \cdots$ . The shortest maturity bond is used to calculate the hazard rate out to time $t _ { 1 } .$ . The next shortest maturity bond is used to calculate the hazard between times $t _ { 1 }$ and $t _ { 2 } ,$ and so on.

# Example 24.2

Suppose that the risk-free rate is 5% per annum (continuously compounded) for all maturities and 1-year, 2-year, and 3-year bonds have yields of 6.5%, 6.8%, and 6.95%, respectively (also continuously compounded). (This is consistent with the data in Example 24.1.) We suppose that each bond has a face value of $100 and provides semiannual coupons at the rate of 8% per year (with a coupon having just been paid). The values of the bonds can be calculated from their yields as $101.33, $101.99, and $102.47. If the bonds were risk-free the bond values (obtained by discounting cash flows at 5%) would be $102.83, $105.52, and $108.08, respectively. This means that the present value of expected default losses on the 1-year bond must be $\S 1 0 2 . 8 3 \stackrel { \cdot } { - } \S 1 0 1 . 3 3 = \S 1 . 5 0$ . Similarly, the present value of expected default losses on the 2-year and 3-year bonds must be $3.53 and $5.61. Suppose that the hazard rate in year i is $\lambda_{i} (1 \leqslant i \leqslant 3)$ and the recovery rate is 40%.

Consider the 1-year bond. The probability of a default in the first 6 months is $1 - e ^ { - 0 . 5 \lambda _ { 1 } }$ and the probability of a default during the following 6 months is $e ^ { - 0 . 5 \lambda _ { 1 } } - e ^ { - \lambda _ { 1 } }$ . We assume that defaults can happen only at the midpoints of these 6-month intervals. The possible default times are therefore in 3 months and 9 months. The (forward) risk-free value of the bond at the 3-month point is

$$
4 e ^ { - 0 . 0 5 \times 0 . 2 5 } + 1 0 4 e ^ { - 0 . 0 5 \times 0 . 7 5 } = \mathbb { S } 1 0 4 . 1 2
$$

Given the definition of recovery rate in the previous section, if there is a default the bond will be worth $40. The present value of the loss if there is a default at the 3-month point is therefore

$$
(104.12 - 40)e^{-0.05 \times 0.25} = \$63.33
$$

The risk-free value of the bond at the 9-month point is $1 0 4 e ^ { - 0 . 0 5 \times 0 . 2 5 } = \mathbb { S } 1 0 2 . 7 1$ . If there is a default, the bond will be worth $40. The present value of a loss if there is a default at the 9-month point is therefore

$$
( 1 0 2 . 7 1 - 4 0 ) e ^ { - 0 . 0 5 \times 0 . 7 5 } = \mathbb { S } 6 0 . 4 0
$$

The hazard rate $\lambda _ { 1 }$ must therefore satisfy

$$
( 1 - e ^ { - 0 . 5 \lambda _ { 1 } } ) \times 6 3 . 3 3 + ( e ^ { - 0 . 5 \lambda _ { 1 } } - e ^ { - \lambda _ { 1 } } ) \times 6 0 . 4 0 = 1 . 5 0
$$

The solution to this (e.g., by using Solver in Excel) is $\lambda_{1} = 2.46\%$ .
<!-- page 572 -->

The 2-year bond is considered next. Its default probabilities at times 3 months and 9 months are known from the analysis of the 1-year bond. The hazard rate for the second year is calculated so that the present value of the expected loss on the bond is $3.53. The 3-year bond is treated similarly. The hazard rate for the second and third years prove to be 3.48% and 3.74%. (Note that the three estimated hazard rates are very similar to those calculated in Example 24.1 using equation (24.2)) A worksheet showing the calculations is on the author’s website.

# The Risk-Free Rate

The methods we have just presented for calculating default probabilities are critically dependent on the choice of a risk-free rate. The spreads in Example 24.1 are differences between bond yields and risk-free rates. The calculation of the expected losses from default implied by bond prices in Example 24.2 depends on calculating the prices of risk-free bonds. The benchmark risk-free rate used by bond traders is usually a Treasury rate. For example, a bond trader might quote the yield on a bond as being a spread of 250 basis points over Treasuries. However, as discussed in Section 9.1, Treasury rates are too low to be useful proxies for risk-free rates.

Credit default swap (CDS) spreads, which were briefly explained in Section 7.11 and will be discussed in more detail in Chapter 25, provide a credit spread estimate that does not depend on the risk-free rate. A number of researchers have attempted to imply riskfree rates by comparing bond yields to CDS spreads. The evidence is that the implied risk-free rate is close to the corresponding LIBOR/swap rate. For example, one estimate puts implied risk-free rates at about 10 basis points below LIBOR/swap rates.4

# Asset Swap Spreads

In practice, the LIBOR/swap rate is often used as the risk-free benchmark when credit calculations are carried out. Asset swap spreads provide a useful direct estimate of the spread of bond yields over the LIBOR/swap curve.

To explain how asset swaps work, consider the situation where an asset swap spread for a particular bond is quoted as 150 basis points. There are three possible situations:

1. The bond sells for its par value of 100. The swap then involves one side (company A) paying the coupon on the bond and the other side (company B) paying LIBOR plus 150 basis points. Note that it is the promised coupons that are exchanged. The exchanges take place regardless of whether the bond defaults.

2. The bond sells below its par value, say, for 95. The swap is then structured so that, in addition to the coupons, company A pays $5 per $100 of notional principal at the outset. Company B pays LIBOR plus 150 basis points.

3. The underlying bond sells above par, say, for 108. The swap is then structured so that, in addition to LIBOR plus 150 basis points, company B makes a payment of $8 per $100 of principal at the outset. Company A pays the coupons.

The effect of all this is that the present value of the asset swap spread is the amount by which the price of the corporate bond is exceeded by the price of a similar risk-free
<!-- page 573 -->

bond where the risk-free rate is assumed to be given by the LIBOR/swap curve (see Problem 24.20). This result is useful for calculations such as those in Example 24.2.

# 24.5 COMPARISON OF DEFAULT PROBABILITY ESTIMATES

The default probabilities estimated from historical data are usually much less than those derived from bond yield spreads. The difference between the two was particularly large during the credit crisis which started in mid-2007. This is because there was what is termed a ‘‘flight to quality’’ during the crisis, where all investors wanted to hold safe securities such as Treasury bonds. The prices of corporate bonds declined, thereby increasing their yields. The credit spread on these bonds increased and calculations such as the one in equation (24.2) gave very high default probability estimates.

Table 24.3 shows the difference between default probability estimates calculated from historical data and those implied from credit spreads. To avoid results being heavily influenced by the crisis period, it uses only pre-crisis data in calculating estimates from bond yield spreads.

The second column of Table 24.3 is based on the 7-year column of Table 24.1. (We use the 7-year column because the bonds we will look at later have a life of about 7 years.) To explain the calculations, note that equation (24.1) gives

$$
\bar { \lambda } ( 7 ) = - { \textstyle \frac { 1 } { 7 } } \mathrm { l n } [ 1 - Q ( 7 ) ]
$$

where $\bar { \lambda } ( t )$ is the average hazard rate by time t and $Q ( t )$ is the cumulative probability of default by time t. The values of $Q ( 7 )$ for different rating categories are in Table 24.1. For example, for an A-rated company, Qð7Þ is 0.01441. The average 7-year hazard rate is therefore

$$
\bar { \lambda } ( 7 ) = - { \textstyle \frac { 1 } { 7 } } \mathrm { l n } ( 1 - 0 . 0 1 4 4 1 ) = 0 . 0 0 2 1
$$

or 0.21%.

To calculate average hazard rates from bond yields in the third column of Table 24.3, we use equation (24.2) and bond yields published by Merrill Lynch. The results shown are averages between December 1996 and June 2007. The recovery rate is assumed to be 40%. The Merrill Lynch bonds have a life of about seven years. (This explains why we focused on the 7-year column in Table 24.1 when calculating historical default

Table 24.3 Seven-year average hazard rates (% per annum).

<table><tbody><tr><td>Rating</td><td>Historical hazard rate</td><td>Hazard rate from bonds</td><td>Ratio</td><td>Difference</td></tr><tr><td>Aaa</td><td>0.04</td><td>0.60</td><td>17.0</td><td>0.56</td></tr><tr><td>Aa</td><td>0.09</td><td>0.73</td><td>8.2</td><td>0.64</td></tr><tr><td>A</td><td>0.21</td><td>1.15</td><td>5.5</td><td>0.94</td></tr><tr><td>Baa</td><td>0.42</td><td>2.13</td><td>5.0</td><td>1.71</td></tr><tr><td>Ba</td><td>2.27</td><td>4.67</td><td>2.1</td><td>2.50</td></tr><tr><td>B</td><td>5.67</td><td>8.02</td><td>1.4</td><td>2.35</td></tr><tr><td>Caa and lower</td><td>12.50</td><td>18.39</td><td>1.5</td><td>5.89</td></tr></tbody></table>
<!-- page 574 -->

Table 24.4 Expected excess return on bonds (basis points).

<table><tbody><tr><td>Rating</td><td>Bond yield spread over Treasuries</td><td>Spread ofrisk-free rate over Treasuries</td><td>Spreadfor historical defaults</td><td>Excess return</td></tr><tr><td>Aaa</td><td>78</td><td>42</td><td>2</td><td>34</td></tr><tr><td>Aa</td><td>86</td><td>42</td><td>5</td><td>39</td></tr><tr><td>A</td><td>111</td><td>42</td><td>12</td><td>57</td></tr><tr><td>Baa</td><td>169</td><td>42</td><td>25</td><td>102</td></tr><tr><td>Ba</td><td>322</td><td>42</td><td>130</td><td>150</td></tr><tr><td>B</td><td>523</td><td>42</td><td>340</td><td>141</td></tr><tr><td>Caa</td><td>1146</td><td>42</td><td>750</td><td>354</td></tr></tbody></table>

probabilities.) To calculate the bond yield spread, we assume, as discussed in the previous section, that the risk-free interest rate is the 7-year swap rate minus 10 basis points. For example, for A-rated bonds, the average Merrill Lynch yield was 5.995%. The average 7-year swap rate was 5.408%, so that the average risk-free rate was 5.308%. This gives the average 7-year hazard rate as

$$
\frac{0.05995 - 0.05308}{1 - 0.4} = 0.0115
$$

or 1.15%.

Table 24.3 shows that the ratio of the hazard rate backed out from bond prices to the hazard rate calculated from historical data is very high for investment-grade companies and tends to decline as a company’s credit rating declines.5 The difference between the two hazard rates tends to increase as the credit rating declines.

Table 24.4 provides another way of looking at these results. It shows the excess return over the risk-free rate (still assumed to be the 7-year swap rate minus 10 basis points) earned by investors in bonds with different credit rating. Consider again an A-rated bond. The average spread over 7-year Treasuries is 111 basis points. Of this, 42 basis points are accounted for by the average spread between 7-year Treasuries and our proxy for the risk-free rate. A spread of 12 basis points is necessary to cover expected defaults. (This equals the historical hazard rate from Table 24.3 multiplied by 0.6 to allow for recoveries.) This leaves an excess return (after expected defaults have been taken into account) of 57 basis points.

Tables 24.3 and 24.4 show that a large percentage difference between default probability estimates translates into a small (but significant) excess return on the bond. For Aaa-rated bonds, the ratio of the two hazard rates is 17.0, but the expected excess return is only 34 basis points. The excess return tends to increase as credit quality declines.6

The excess return in Table 24.4 does not remain constant through time. Credit spreads, and therefore excess returns, were high in 2001, 2002, and the first half of 2003. After that they were fairly low until the credit crisis.
<!-- page 575 -->

# Real-World vs. Risk-Neutral Probabilities

The default probabilities or hazard rates implied from credit spreads are risk-neutral estimates. They can be used to calculate expected cash flows in a risk-neutral world when there is credit risk. The value of the cash flows is obtained using risk-neutral valuation by discounting the expected cash flows at a risk-free rate. Example 24.2 shows an application of this to the calculation of the cost of defaults. We will see more applications in the next chapter.

Default probabilities or hazard rates calculated from historical data are real-world (sometimes termed physical) default probabilities. Table 24.3 shows that risk-neutral default probabilities are much higher than real world default probabilities. The expected excess return in Table 24.4 arises directly from the difference between real-world and risk-neutral default probabilities. If there were no expected excess return, then the realworld and risk-neutral default probabilities would be the same, and vice versa.

Why do we see such big differences between real-world and risk-neutral default probabilities? As we have just argued, this is the same as asking why corporate bond traders earn more than the risk-free rate on average.

One reason often advanced for the results is that corporate bonds are relatively illiquid and the returns on bonds are higher than they would otherwise be to compensate for this. This is true, but research shows that it does not fully explain the results in Table 24.4.7 Another possible reason for the results is that the subjective default probabilities of bond traders may be much higher than the those given in Table 24.1. Bond traders may be allowing for depression scenarios much worse than anything seen during the period covered by historical data. However, it is difficult to see how this can explain a large part of the excess return that is observed.

By far the most important reason for the results in Tables 24.3 and 24.4 is that bonds do not default independently of each other. There are periods of time when default rates are very low and periods of time when they are very high. Evidence for this can be obtained by looking at the default rates in different years. Moody’s statistics show that since 1970 the default rate per year has ranged from a low of 0.09% in 1979 to highs of 3.97% and 5.35% in 2001 and 2009, respectively. The year-to-year variation in default rates gives rise to systematic risk (i.e., risk that cannot be diversified away) and bond traders earn an excess expected return for bearing the risk. (This is similar to the excess expected return earned by equity holders that is calculated by the capital asset pricing model—see the appendix to Chapter 3.) The variation in default rates from year to year may be because of overall economic conditions and it may be because a default by one company has a ripple effect resulting in defaults by other companies. (The latter is referred to by researchers as credit contagion.)

In addition to the systematic risk we have just talked about, there is nonsystematic (or idiosyncratic) risk associated with each bond. If we were talking about stocks, we would argue that investors can to a large extent diversify away the nonsystematic risk by choosing a portfolio of, say, 30 stocks. They should not therefore demand a risk premium for bearing nonsystematic risk. For bonds, the arguments are not so clear-cut. Bond returns are highly skewed with limited upside. (For example, on an individual bond, there
<!-- page 576 -->

might be a 99.75% chance of a 7% return in a year, and a 0.25% chance of a -60% return in the year, the first outcome corresponding to no default and the second to default.) This type of risk is difficult to ‘‘diversify away’’.8 It would require tens of thousands of different bonds. In practice, many bond portfolios are far from fully diversified. As a result, bond traders may earn an extra return for bearing nonsystematic risk as well as for bearing the systematic risk mentioned in the previous paragraph.

# Which Default Probability Estimate Should Be Used?

At this stage it is natural to ask whether we should use real-world or risk-neutral default probabilities in the analysis of credit risk. The answer depends on the purpose of the analysis. When valuing credit derivatives or estimating the impact of default risk on the pricing of instruments, risk-neutral default probabilities should be used. This is because the analysis calculates the present value of expected future cash flows and almost invariably (implicitly or explicitly) involves using risk-neutral valuation. When carrying out scenario analyses to calculate potential future losses from defaults, real-world default probabilities should be used.

# 24.6 USING EQUITY PRICES TO ESTIMATE DEFAULT PROBABILITIES

When we use a table such as Table 24.1 to estimate a company’s real-world probability of default, we are relying on the company’s credit rating. Unfortunately, credit ratings are revised relatively infrequently. This has led some analysts to argue that equity prices can provide more up-to-date information for estimating default probabilities.

In 1974, Merton proposed a model where a company’s equity is an option on the assets of the company.9 Suppose, for simplicity, that a firm has one zero-coupon bond outstanding and that the bond matures at time T. Define:

$V _ { 0 } ;$ : Value of company’s assets today

$V _ { T } !$ : Value of company’s assets at time $T$

$E _ { 0 } \colon$ Value of company’s equity today

$E _ { T } \colon$ Value of company’s equity at time $T$

$D ;$ Debt repayment due at time T

$\sigma _ { V } \colon$ Volatility of assets (assumed constant)

$\sigma _ { E } \colon$ Instantaneous volatility of equity.

If $V _ { T } < D ,$ , it is (at least in theory) rational for the company to default on the debt at time T. The value of the equity is then zero. If $V _ { T } > D ,$ , the company should make the debt repayment at time T and the value of the equity at this time is $\left[ V _ { T } - D \right.$ . Merton’s model, therefore, gives the value of the firm’s equity at time T as

$$
E _ { T } = \operatorname* { m a x } ( V _ { T } - D ,   0 )
$$

This shows that the equity is a call option on the value of the assets with a strike price
<!-- page 577 -->

equal to the repayment required on the debt. The Black–Scholes–Merton formula gives the value of the equity today as

$$
E _ { 0 } = V _ { 0 } N ( d _ { 1 } ) - D e ^ { - r T } N ( d _ { 2 } )\tag{24:3Þ}
$$

where

$$
d _ { 1 } = \frac { \ln ( V _ { 0 } / D ) + ( r + \sigma _ { V } ^ { 2 } / 2 ) T } { \sigma _ { V } \sqrt { T } } \quad \mathrm { a n d } \quad d _ { 2 } = d _ { 1 } - \sigma _ { V } \sqrt { T }
$$

The value of the debt today is $V _ { 0 } - E _ { 0 } .$ .

The risk-neutral probability that the company will default on the debt is $N ( - d _ { 2 } )$ . To calculate this, we require $V _ { 0 }$ and $\sigma _ { V } .$ . Neither of these are directly observable. However, if the company is publicly traded, we can observe $E _ { 0 } .$ . This means that equation (24.3) provides one condition that must be satisfied by $V _ { 0 }$ and $\sigma _ { V } .$ . We can also estimate $\sigma _ { E }$ from historical data or options. From Itoˆ ’s lemma,

$$
\sigma _ { E } E _ { 0 } = \frac { \partial E } { \partial V } \sigma _ { V } V _ { 0 } = N ( d _ { 1 } ) \sigma _ { V } V _ { 0 }
$$

@V V V0 ¼ Nðd1ÞV V0 ð24:4Þ

This provides another equation that must be satisfied by $V _ { 0 }$ and $\sigma _ { V } .$ . Equations $(24.3)$ and (24.4) provide a pair of simultaneous equations that can be solved for $V _ { 0 }$ and ${ \sigma _ { V } } . ^ { 1 0 }$

# Example 24.3

The value of a company’s equity is $3 million and the volatility of the equity is 80%. The debt that will have to be paid in 1 year is $10 million. The risk-free rate is $5 \%$ per annum. In this case $\sigma_{0}=3,\;\sigma_{E}=0.80,\;r=0.05,\;T=1,$ , and $D = 1 0$ . Solving equations (24.3) and $(24.4)$ yields $V _ { 0 } = 1 2 . 4 0$ and $\sigma _ { V } = 0 . 2 1 2 3$ . The parameter $d _ { 2 }$ is 1.1408, so that the probability of default is $N(-d_{2}) = 0.127,  or   12.7\%$ . The market value of the debt is $V _ { 0 } - E _ { 0 } ,$ or 9.40. The present value of the promised payment on the debt is $1 0 e ^ { - 0 . 0 5 \times \hat { 1 } } = 9 . 5 1$ . The expected loss on the debt is therefore $\dot { ( 9 . 5 1 - 9 . 4 0 ) } / 9 . 5 1$ , or about 1.2% of its no-default value. The expected loss (EL) equals the probability of default (PD) times one minus the recovery rate. It follows that the recovery rate equals one minus EL/PD. In this case, the recovery rate is $1 - 1 . 2 / 1 2 . 7$ , or about 91%, of the debt’s no-default value.

The basic Merton model we have just presented has been extended in a number of ways. For example, one version of the model assumes that a default occurs whenever the value of the assets falls below a barrier level. Another allows payments on debt instruments to be required at more than one time.

How well do the default probabilities produced by Merton’s model and its extensions correspond to actual default experience? The answer is that Merton’s model and its extensions produce a good ranking of default probabilities (risk-neutral or real-world). This means that a monotonic transformation can be used to convert the probability of default output from Merton’s model into a good estimate of either the real-world or risk-neutral default probability.11 It may seem strange to take a default probability
<!-- page 578 -->

$N ( - d _ { 2 } )$ that is in theory a risk-neutral default probability (because it is calculated from an option-pricing model) and use it to estimate a real-world default probability. Given the nature of the calibration process we have just described, the underlying assumption is that the ranking of the risk-neutral default probabilities of different companies is the same as the ranking of their real-world default probabilities.

# 24.7 CREDIT RISK IN DERIVATIVES TRANSACTIONS

In this section we consider how credit risk is quantified for bilaterally cleared derivatives transactions. Typically, bilaterally cleared derivatives between two companies are governed by an International Swaps and Derivatives Association (ISDA) Master Agreement. One important provision of this agreement is netting. This states that all outstanding transactions are treated as a single transaction for the purposes of (a) calculating claims in the event of a default and (b) calculating the collateral which must be posted.

The Master Agreement defines the circumstances when an event of default occurs. For example, when one side fails to make payments on outstanding derivatives transactions as required or fails to post collateral as required or declares bankruptcy, there is an event of default. The other side then has the right to terminate all outstanding transactions. There are two circumstances when this is likely to lead to a loss for the nondefaulting party:

1. The total value of the transactions to the nondefaulting party is positive and greater than the collateral (if any) posted by the defaulting party. The nondefaulting party is then an unsecured creditor for the uncollateralized value of the transactions.

2. The total value of the transactions is positive to the defaulting party and the collateral posted by the nondefaulting party is greater than this value. The nondefaulting party is then an unsecured creditor for the return of the excess collateral it has posted.

For the purposes of our discussion, we ignore the bid–offer spread costs incurred by the nondefaulting party when it replaces the transactions it had with the defaulting party.

# CVA and DVA

CVA and DVA were introduced in Chapter 9. A bank’s credit value adjustment (CVA) for a counterparty is the present value of the expected cost to the bank of a default by the counterparty. Its debit (or debt) value adjustment (DVA) is the present value of the cost to the counterparty of a default by the bank. The possibility of the bank defaulting is a benefit to the bank because it means that there is some possibility that the bank will not have to make payments as required on its derivatives. DVA, a cost to the counterparty, is therefore a benefit to the bank.

The no-default value of outstanding transactions is their value assuming neither side will default. (Derivatives pricing models such as Black–Scholes–Merton provide nodefault values.) If $f _ { \mathrm { n d } }$ is the no-default value to the bank of its outstanding derivatives transactions with the counterparty, the value the outstanding transactions when
<!-- page 579 -->

possible defaults are taken into account is

$$
f _ { \mathrm { n d } } - \mathrm { C V A } + \mathrm { D V A }
$$

Suppose that the life of the longest outstanding derivative between the bank and the counterparty is T years. As explained in Chapter 9, the interval between time 0 and time T is divided into N subintervals and CVA and DVA are estimated as

$$
\mathrm{CVA} = \sum_{i=1}^{N} q_i v_i, \quad \mathrm{DVA} = \sum_{i=1}^{N} q_i^* v_i^*.
$$

Here $q _ { i }$ is the risk-neutral probability of the counterparty defaulting during the ith interval, $v _ { i }$ is the present value of the expected loss to the bank $\mathrm { i f }$ the counterparty defaults at the midpoint of the ith interval, $q _ { i } ^ { * }$ is the risk-neutral probability of the bank defaulting during the ith interval, and $v _ { i } ^ { * }$ is the present value of the expected loss to the counterparty (gain to the bank) if the bank defaults at the midpoint of the ith interval.

Consider first the calculation of $q _ { i } .$ . Note that $q _ { i }$ should be a risk-neutral default probability because we are valuing future cash flows and (implicitly) using risk-neutral valuation (see Section 24.5). Suppose that $t _ { i }$ is the end point of the ith interval, so that $q _ { i }$ is the risk-neutral probability of a counterparty default between times $t _ { i - 1 }$ and $t _ { i } .$ . We first estimate credit spreads for the counterparty for a number of different maturities. Using interpolation, we then obtain an estimate, $s ( t _ { i } )$ , of the counterparty’s credit spread for maturity $t _ { i } ( 1 \leqslant i \leqslant N )$ . From equation (24.2), an estimate of the counterparty’s average hazard rate between times $0$ and $t _ { i }$ is $s ( t _ { i } ) / ( 1 - R )$ , where R is the recovery rate expected in the event of a counterparty default. From equation (24.1), the probability that the counterparty will not default by time $t _ { i }$ is

$$
\exp \biggl ( - \frac { s ( t _ { i } ) t _ { i } } { 1 - R } \biggr )
$$

This means that

$$
q_{i} = \exp \left( - \frac{s(t_{i-1})t_{i-1}}{1-R} \right) - \exp \left( - \frac{s(t_{i})t_{i}}{1-R} \right)
$$

is the probability of the counterparty defaulting during the ith interval. The probability $q _ { i } ^ { * }$ is similarly calculated from the bank’s credit spreads.

Consider next the calculation of the $v _ { i }$ assuming that no collateral is posted. This usually requires a computationally very time consuming Monte Carlo simulation. The market variables determining the no-default value of the outstanding transactions between the dealer and the counterparty are simulated in a risk-neutral world between time 0 and time T. On each simulation trial, the exposure of the bank to the counterparty at the midpoint of each interval is calculated. The exposure is equal to max $( V , 0 )$ , where V is the total value of the transactions to the bank. (If the transactions in total have a negative value to the bank, there is no exposure; if they have a positive value, the exposure is equal to this positive value.) The variable $v _ { i }$ is set equal to the present value of the average exposure across all simulation trials multiplied by one minus the recovery rate. The variable $v _ { i } ^ { * }$ is calculated similarly from the counterparty’s exposure to the bank.

When there is a collateral agreement between the bank and the counterparty, the calculation of $\ ^ { \circ } v _ { i }$ is more complicated. It is necessary to estimate on each simulation trial the amount of collateral held by each side at the midpoint of the ith interval in the event
<!-- page 580 -->

of a default. In this calculation, it is usually assumed that the counterparty stops posting collateral and stops returning any excess collateral held c days before a default. The parameter $c _ { \flat }$ which is typically 10 or 20 days, is referred to as the cure period or margin period of risk. In order to know what collateral is held at the midpoint of an interval in the event of a default, it is necessary to calculate the value of transactions c days earlier. The way exposure is calculated is illustrated with the following example. The present value of the expected loss $v _ { i }$ is calculated from the average exposure across all simulation trials as in the no-collateral case. A similar analysis of the average exposure of the counterparty to the bank leads to $v _ { i } ^ { * } .$ .

# Example 24.4

There is a two-way zero-threshold collateral agreement between a bank and its counterparty. This means that each side is required to post collateral worth maxðV; 0Þ with the other side, where V is the value of the outstanding transactions to the other side. The cure period is 20 days. Suppose that time  is the midpoint of one of the intervals used in the bank’s CVA calculation.

1. On a particular simulation trial, the value of outstanding transactions to the bank at time  is 50 and their value 20 days earlier is 45. In this case, the calculation assumes that the bank has collateral worth 45 in the event of a default at time τ. The bank's exposure is the uncollateralized value it has in the derivatives transactions, or 5.

2. On a particular simulation trial the value of outstanding transactions to the bank at time  is 50 and their value 20 days earlier is 55. In this case, it is assumed that the bank will have adequate collateral and its exposure is zero.

3. On a particular simulation trial the value of outstanding transactions to the bank at time  is —50 and the value 20 days earlier is —45. In this case, the bank is assumed to have posted less than 50 of collateral in the event of a default at time  and its exposure is zero.

4. On a particular simulation trial the value of outstanding transactions to the bank at time  is —50 and the value 20 days earlier is —55. In this case, it is assumed that 55 of collateral is held by the counterparty 20 days before time  and, in the event of a default at time τ, none of it is returned. The bank's exposure is therefore 5, the excess collateral it has posted.

In addition to calculating CVA, banks usually calculate peak exposure at the midpoint of each interval. This is a high percentile of the exposures given by the Monte Carlo simulation trials. For example, if the percentile is 97.5% and there are 10,000 Monte Carlo trials, the peak exposure at a particular midpoint is the 250th highest exposure at that point. The maximum peak exposure is the maximum of the peak exposures at all midpoints.12

Banks usually store all the paths sampled for all market variables and all the valuations calculated on each path. This enables the impact of a new transaction on CVA and DVA to be calculated relatively quickly. Only the value of the new transaction for each sample path needs to be calculated in order to determine its incremental effect
<!-- page 581 -->

on CVA and DVA. If the value of the new transaction is positively correlated to existing transactions, it is likely to increase CVA and DVA. If it is negatively correlated to existing transactions (e.g., because it is wholly or partially unwinding those transactions), it is likely to decrease CVA and DVA.

The method for calculating CVA that we have presented assumes that the probability of default by the counterparty is independent of the bank’s exposure. This is a reasonable assumption in many situations. Traders use the term wrong-way risk to describe the situation where the probability of default is positively correlated with exposure and the term right-way risk to describe the situation where the probability of default is negatively correlated with exposure. More complicated models than those we describe have been developed to describe dependence between default probability and exposure.

A bank has one CVA and one DVA for each of its counterparties. The CVAs and DVAs can be regarded as derivatives which change in value as market variables change, counterparty credit spreads change, and bank credit spreads change. Often the risks in CVA and DVA are managed in the same way as the risks in other derivatives using Greek letter calculations, scenario analyses, etc.

# Credit Risk Mitigation

There are a number of ways banks try to reduce credit risk in bilaterally cleared transactions. One, which we have already mentioned, is netting. Suppose a bank has three uncollateralized transactions with a counterparty worth þ$10 million, þ$30 million, and —$25 million. If they are regarded as independent transactions, the bank's exposure on the transactions is $10 million, $30 million, and $0 for a total exposure of $40 million. With netting, the transactions are regarded as a single transaction worth $15 million and the exposure is reduced from $40 million to $15 million.

Collateral agreements are an important way of reducing credit risk. Collateral can be either cash (which earns interest) or marketable securities. The market value of the latter may be reduced by a certain percentage to calculate their cash-equivalent for collateral purposes. The reduction is referred to as a haircut. Derivatives transactions receive favorable treatment in the event of a default. The nondefaulting party is entitled to keep any collateral posted by the other side. Expensive and time-consuming legal proceedings are not usually necessary.

Another credit risk mitigation technique used by financial institutions is known as a downgrade trigger. This is a clause in the Master Agreement stating that if the credit rating of the counterparty falls below a certain level, say BBB, the bank has the option to close out all outstanding derivatives transactions at market value. Downgrade triggers do not provide protection against a relatively big jump in a counterparty’s credit rating (e.g., from A to default). Moreover, they work well only if relatively little use is made of them. If a company has many downgrade triggers with its counterparties, they are likely to provide little protection to those counterparties (see Business Snapshot 24.1).

# Special Cases

In this section we consider two special cases where CVA can be calculated without Monte Carlo simulation.

The first special case is where the portfolio between the bank and the counterparty consists of a single uncollateralized derivative that provides a payoff to the bank at
<!-- page 582 -->

# Business Snapshot 24.1 Downgrade Triggers and Enron’s Bankruptcy

In December 2001, Enron, one of the largest companies in the United States, went bankrupt. Right up to the last few days, it had an investment-grade credit rating. The Moody's rating immediately prior to default was Baa3 and the S&P rating was BBB—. The default was, however, anticipated to some extent by the stock market because Enron’s stock price fell sharply in the period leading up to the bankruptcy. The probability of default estimated by models such as the one described in Section 24.6 increased sharply during this period.

Enron had entered into a huge number of derivatives transactions with downgrade triggers. The downgrade triggers stated that, if its credit rating fell below investment grade (i.e., below Baa3/BBB–), its counterparties would have the option of closing out the transactions. Suppose that Enron had been downgraded to below investment grade in, say, October 2001. The transactions that counterparties would choose to close out would be those with negative values to Enron (and positive values to the counterparties). So, Enron would have been required to make huge cash payments to its counterparties. It would not have been able to do this and immediate bankruptcy would have resulted.

This example illustrates that downgrade triggers provide protection only when relatively little use is made of them. When a company enters into a large number of contracts with downgrade triggers, they may actually cause a company to go bankrupt prematurely. In Enron’s case, we could argue that it was going to go bankrupt anyway and accelerating the event by two months would not have done any harm. In fact, Enron did have a chance of survival in October 2001. Attempts were being made to work out a deal with another energy company, Dynergy, and so forcing bankruptcy in October 2001 was not in the interests of either creditors or shareholders.

The credit rating companies found themselves in a difficult position. If they downgraded Enron to recognize its deteriorating financial position, they were signing its death warrant. If they did not do so, there was a chance of Enron surviving.

time T. (The bank could for instance have bought a European option with remaining life T from the counterparty.) The bank’s exposure at a future time is the no-default value of the derivative at that time. The present value of the exposure is therefore the present value of the derivative’s future value. This is the no-default value of the derivative today. Hence

$$
v _ { i } = f _ { \mathrm { n d } } ( 1 - R )
$$

for all $i ,$ where $f _ { \mathrm { n d } }$ is the no-default value of the derivative today and R is the recovery rate. This implies

$$
\mathrm { C V A } = ( 1 - R ) f _ { \mathrm { n d } } \sum _ { i = 1 } ^ { n } q _ { i }
$$

In this case $\mathbf { D V } \mathbf { A } = 0 ,$ , so that the value $f$ of the derivative today after allowing for credit risk is

$$
f = f _ { \mathrm { n d } } - ( 1 - R ) f _ { \mathrm { n d } } \sum _ { i = 1 } ^ { n } q _ { i }\tag{ð24:5Þ}
$$
<!-- page 583 -->

One particular derivative of the type we are considering is a T-year zero-coupon bond issued by the counterparty. Assuming recoveries on the bond and the derivative are the same, the value of the bond, B, is

$$
B = B _ { \mathrm { n d } } - ( 1 - R ) B _ { \mathrm { n d } } \sum _ { i = 1 } ^ { n } q _ { i } .\tag{ð24:6Þ}
$$

where $B _ { \mathrm { n d } }$ is the no-default value of the bond. From equations (24.5) and (24.6),

$$
\frac { f } { f _ { \mathrm { n d } } }   =   \frac { B } { B _ { \mathrm { n d } } }
$$

If $y$ is the yield on the T-year bond issued by the counterparty and $y _ { \mathrm { n d } }$ is the yield on a similar riskless bond, $\stackrel { \cdot } { B = e ^ { - y T } }$ and $B _ { \mathrm { n d } } = e ^ { - y _ { \mathrm { n d } } T }$ , so that this equation gives

$$
f = f _ { \mathrm { n d } } e ^ { - ( y - y _ { \mathrm { n d } } ) T }
$$

This shows that the derivative can be valued by increasing the discount rate that is applied to the expected payoff in a risk-neutral world by the counterparty’s T-year credit spread.

# Example 24.5

The Black–Scholes–Merton price of a 2-year uncollateralized option is $3. Twoyear zero-coupon bonds issued by the company selling the option have a yield 1.5% greater than the risk-free rate. The value of the option after default risk is considered is $3 e ^ { - 0 . 0 1 5 \times 2 } = \S 2 . 9 1$ . (This assumes that the option stands alone and is not netted with other derivatives in the event of default.)

For the second special case, we consider a bank that has entered into an uncollateralized forward transaction with a counterparty where it has agreed to buy an asset for price K at time $T .$ Define $F _ { t }$ as the forward price at time t for delivery of the asset at time T. The value of the transaction at time t is, from Section 5.7,

$$
( F _ { t } - K ) e ^ { - r ( T - t ) }
$$

where $r$ is the risk-free interest rate (assumed constant).

The bank’s exposure at time t is therefore

$$
\operatorname* { m a x } [ ( F _ { t } - K ) e ^ { - r ( T - t ) } ,   0 ] = e ^ { - r ( T - t ) } \operatorname* { m a x } [ F _ { t } - K ,   0 ]
$$

The expected value of $F _ { t }$ in a risk-neutral world is $F _ { 0 } .$ . The standard deviation of ln $F _ { t }$ is $\sigma { \sqrt { t } } ,$ , where tisth $\sigma$ is the volatility of $F _ { t } .$ . From equation (15A.1) the expected exposure at time erefore

$$
w ( t ) = e ^ { - r ( T - t ) } [ F _ { 0 } N ( d _ { 1 } ( t ) ) - K N ( d _ { 2 } ( t ) ) ]
$$

where

$$
d _ { 1 } ( t ) = \frac { \ln ( F _ { 0 } / K ) + \sigma ^ { 2 } t / 2 ) } { \sigma \sqrt { t } } , \quad d _ { 2 } ( t ) = d _ { 1 } ( t ) - \sigma \sqrt { t } ,
$$

It follows that

$$
v _ { i } = w ( t _ { i } ) e ^ { - r t _ { i } } ( 1 - R )
$$
<!-- page 584 -->

# Example 24.6

A bank has entered into a forward contract to buy 1 million ounces of gold from a mining company in 2 years for $1,500 per ounce. The current 2-year forward price is $1,600 per ounce. We suppose that only two intervals each 1-year long are considered in the calculation of CVA. The probability of the company defaulting during the first year is 2% and the probability that it will default during the second year is 3%. The risk-free rate is 5% per annum. A 30% recovery in the event of default is anticipated. The volatility of the forward price of gold is 20%.

In this case, $q _ { 1 } = 0 . 0 2 , \; q _ { 2 } = 0 . 0 3 , \; F _ { 0 } = 1 , 6 0 0 , \; K = 1 , 5 0 0 , \; \sigma = 0 . 2 , \; r = 0 . 0 5 ,$ $R = 0 . 3 ,   t _ { 1 } = 0 . 5 ,$ , and $t _ { 2 } = 1 . 5$ .

$$
d_{1}(t_{1}) = \frac{\ln(1600 / 1500) + 0.2^{2} \times 0.5}{0.2\sqrt{0.5}} = 0.5271
$$

$$
d _ { 2 } ( t _ { 1 } ) = d _ { 1 } - 0 . 2 \sqrt { 0 . 5 } = 0 . 3 8 5 6
$$

so that

$$
w(t_{1}) = e^{-0.05 \times 1.5}[1600N(0.5271) - 1500N(0.3856)] = 135.73
$$

and

$$
v_{1}=w(t_{1})e^{-0.05 \times 0.5} \times (1-0.3)=92.67
$$

Similarly $w ( t _ { 2 } ) = 2 0 1 . 1 8$ and $v _ { 2 } = 1 3 0 . 6 5$ .

The expected cost of defaults is

$$
q_{1}v_{1} + q_{2}v_{2} = 0.02 \times 92.67 + 0.03 \times 130.65 = 5.77
$$

The no-default value of the forward contract is $( 1 { , } 6 0 0 - 1 { , } 5 0 0 ) e ^ { - 0 . 0 5 \times 2 } = 9 0 . 4 8 .$ . When counterparty defaults are considered, the value drops to $90.48 - 5.77 =$ 84:71. The calculation can be extended to allow the times when the mining company can default to be more frequent (see Problem 24.29). DVA, which increases the value of the derivative, can be calculated in a similar way to CVA (see Problem 24.30).

# 24.8 DEFAULT CORRELATION

The term default correlation is used to describe the tendency for two companies to default at about the same time. There are a number of reasons why default correlation exists. Companies in the same industry or the same geographic region tend to be affected similarly by external events and as a result may experience financial difficulties at the same time. Economic conditions generally cause average default rates to be higher in some years than in other years. A default by one company may cause a default by another— the credit contagion effect. Default correlation means that credit risk cannot be completely diversified away and is the major reason why risk-neutral default probabilities are greater than real-world default probabilities (see Section 24.5).

Default correlation is important in the determination of probability distributions for default losses from a portfolio of exposures to different counterparties.13 Two types of
<!-- page 585 -->

default correlation models that have been suggested by researchers are referred to as reduced form models and structural models.

Reduced form models assume that the hazard rates for different companies follow stochastic processes and are correlated with macroeconomic variables. When the hazard rate for company A is high there is a tendency for the hazard rate for company B to be high. This induces a default correlation between the two companies.

Reduced form models are mathematically attractive and reflect the tendency for economic cycles to generate default correlations. Their main disadvantage is that the range of default correlations that can be achieved is limited. Even when there is a perfect correlation between the hazard rates of the two companies, the probability that they will both default during the same short period of time is usually very low. This is liable to be a problem in some circumstances. For example, when two companies operate in the same industry and the same country or when the financial health of one company is for some reason heavily dependent on the financial health of another company, a relatively high default correlation may be warranted. One approach to solving this problem is by extending the model so that the hazard rate exhibits large jumps.

Structural models are based on a model similar to Merton’s model (see Section 24.6). A company defaults if the value of its assets is below a certain level. Default correlation between companies A and B is introduced into the model by assuming that the stochastic process followed by the assets of company A is correlated with the stochastic process followed by the assets of company B. Structural models have the advantage over reduced form models that the correlation can be made as high as desired. Their main disadvantage is that they are liable to be computationally quite slow.

# The Gaussian Copula Model for Time to Default

A model that has become a popular practical tool is the Gaussian copula model for the time to default. It can be shown to be similar to Merton’s structural model. It assumes that all companies will default eventually and attempts to quantify the correlation between the probability distributions of the times to default for two or more different companies.

The model can be used in conjunction with either real-world or risk-neutral default probabilities. The left tail of the real-world probability distribution for the time to default of a company can be estimated from data produced by rating agencies such as that in Table 24.1. The left tail of the risk-neutral probability distribution of the time to default can be estimated from bond prices using the approach in Section 24.4.

Define $t _ { 1 }$ as the time to default of company 1 and $t _ { 2 }$ as the time to default of company 2. If the probability distributions of $t _ { 1 }$ and $t _ { 2 }$ were normal, we could assume that the joint probability distribution of $\lceil t _ { 1 }$ and $t _ { 2 }$ is bivariate normal. As it happens, the probability distribution of a company’s time to default is not even approximately normal. This is where a Gaussian copula model comes in. We transform $t _ { 1 }$ and $t _ { 2 }$ into new variables $x _ { 1 }$ and $x _ { 2 }$ using

$$
x _ { 1 } = N ^ { - 1 } [ Q _ { 1 } ( t _ { 1 } ) ] , \qquad x _ { 2 } = N ^ { - 1 } [ Q _ { 2 } ( t _ { 2 } ) ]
$$

where $Q _ { 1 }$ and $Q _ { 2 }$ are the cumulative probability distributions for $t _ { 1 }$ and $t _ { 2 } ,$ , and $N ^ { - 1 }$ is the inverse of the cumulative normal distribution $( u = N ^ { - 1 } ( v )$ when $v = N ( u ) )$ . These are ‘‘percentile-to-percentile’’ transformations. The 5-percentile point in the probability distribution for $t _ { 1 }$ is transformed to $x _ { 1 } = - 1 . 6 4 5$ , which is the 5-percentile point in the standard normal distribution; the 10-percentile point in the probability distribution for $\cdot t _ { 1 }$
<!-- page 586 -->

is transformed to $x _ { 1 } = - 1 . 2 8 2$ , which is the 10-percentile point in the standard normal distribution; and so on. The $t_{2} -to -x_{2}$ transformation is similar.

By construction, $x _ { 1 }$ and $x _ { 2 }$ have normal distributions with mean zero and unit standard deviation. The model assumes that the joint distribution of $x _ { 1 }$ and $x _ { 2 }$ is bivariate normal. This assumption is referred to as using a Gaussian copula. The assumption is convenient because it means that the joint probability distribution of $t _ { 1 }$ and $t _ { 2 }$ is fully defined by the cumulative default probability distributions $Q _ { 1 }$ and $Q _ { 2 }$ for $t _ { 1 }$ and $t _ { 2 } ,$ together with a single correlation parameter.

The attraction of the Gaussian copula model is that it can be extended to many companies. Suppose that we are considering n companies and that $t _ { i }$ is the time to default of the ith company. We transform each $t _ { i }$ into a new variable, $x _ { i } ,$ that has a standard normal distribution. The transformation is the percentile-to-percentile transformation

$$
x _ { i } = N ^ { - 1 } [ Q _ { i } ( t _ { i } ) ]
$$

where $Q _ { i }$ is the cumulative probability distribution for $t _ { i } .$ It is then assumed that the $x _ { i }$ are multivariate normal. The default correlation between $t _ { i }$ and $t _ { j }$ is measured as the correlation between $x _ { i }$ and $x _ { j } .$ This is referred to as the copula correlation.14

The Gaussian copula is a useful way of representing the correlation structure between variables that are not normally distributed. It allows the correlation structure of the variables to be estimated separately from their marginal (unconditional) distributions. Although the variables themselves are not multivariate normal, the approach assumes that after a transformation is applied to each variable they are multivariate normal.

# Example 24.6

Suppose that we wish to simulate defaults during the next 5 years in 10 companies. The copula default correlations between each pair of companies is 0.2. For each company the cumulative probability of a default during the next 1, 2, 3, 4, 5 years is 1%, 3%, 6%, 10%, 15%, respectively. When a Gaussian copula is used we sample from a multivariate normal distribution to obtain the $x_{i} (1 \leqslant i \leqslant 10)$ ) with the pairwise correlation between the $x _ { i }$ being 0.2. We then convert the $x _ { i }$ to $t _ { i } ,$ a time to default. When the sample from the normal distribution is less than $\boldsymbol { N } ^ { - 1 } ( 0 . 0 1 ) = - 2 . 3 3$ , a default takes place within the first year; when the sample is between $- 2 . 3 3$ and $N ^ { - 1 } ( 0 . 0 3 ) = - \dot { 1 } . 8 8 ,$ , a default takes place during the second year; when the sample is between –1.88 and $N ^ { - 1 } ( 0 . 0 6 ) \stackrel { \cdot } { = } - 1 . 5 5 ,$ , a default takes place during the third year; when the sample is between $- 1 . 5 5$ and $N ^ { - 1 } ( 0 . 1 0 ) =$ $- 1 . 2 8 ,$ a default takes place during the fourth year; when the sample is between $- 1 . 2 8$ and $\boldsymbol { N } ^ { - 1 } ( 0 . 1 5 ) \stackrel { \cdot } { = } - 1 . 0 4$ , a default takes place during the fifth year. When the sample is greater than —1.04, there is no default during the 5 years.

# A Factor-Based Correlation Structure

To avoid defining a different correlation between $x _ { i }$ and $x _ { j }$ for each pair of companies i and j in the Gaussian copula model, a one-factor model is often used. The assumption
<!-- page 587 -->

is that

$$
x _ { i } = a _ { i } F + \sqrt { 1 - a _ { i } ^ { 2 } }   Z _ { i }\tag{ð24:7Þ}
$$

In this equation, F is a common factor affecting defaults for all companies and $Z _ { i }$ is a factor affecting only company i. The variable $F$ and the variables $Z _ { i }$ have independent standard normal distributions. The $a _ { i }$ are constant parameters between $- 1$ and $+ 1$ . The correlation between $x _ { i }$ and $x _ { j }$ is $a _ { i }   a _ { j } .$ .15

Suppose that the probability that company i will default by a particular time T is $Q _ { i } ( T )$ . Under the Gaussian copula model, a default happens by time $T$ when $N ( x _ { i } ) < Q _ { i } ( T )$ or $x _ { i } < N ^ { - 1 } [ Q _ { i } ( T ) ]$ . From equation (24.7), this condition is

$$
a _ { i } F + \sqrt { 1 - a _ { i } ^ { 2 } }   Z _ { i } < N ^ { - 1 } [ Q _ { i } ( T ) ]
$$

or

$$
Z _ { i } < \frac { N ^ { - 1 } [ Q _ { i } ( T ) ] - a _ { i } F } { \sqrt { 1 - a _ { i } ^ { 2 } } }
$$

Conditional on the value of the factor F, the probability of default is therefore

$$
Q _ { i } ( T \mid F ) = N \cfrac { N ^ { - 1 } [ Q _ { i } ( T ) ] - a _ { i } F } { \sqrt { 1 - a _ { i } ^ { 2 } } } ,\tag{ð24:8Þ}
$$

A particular case of the one-factor Gaussian copula model is where the probability distributions of default are the same for all i and the correlation between $x _ { i }$ and $x _ { j }$ is the same for all $i$ and $j .$ Suppose that $Q _ { i } ( T ) = Q ( T )$ for all $i$ and that the common correlation is $\rho ,$ so that $a _ { i } = \sqrt { \rho }$ for all i. Equation (24.8) becomes

$$
Q ( T \mid F ) = N { \bigg ( } { \frac { N ^ { - 1 } [ Q ( T ) ] - { \sqrt { \rho } }   F } { \sqrt { 1 - \rho } } } { \bigg ) }\tag{ð24:9Þ}
$$

# 24.9 CREDIT VaR

Credit value at risk can be defined analogously to the way value at risk is defined for market risks (see Chapter 22). For example, a credit VaR with a confidence level of 99.9% and a 1-year time horizon is the credit loss that we are 99.9% confident will not be exceeded over 1 year.

Consider a bank with a very large portfolio of similar loans. As an approximation, assume that the probability of default is the same for each loan and the correlation between each pair of loans is the same. When the Gaussian copula model for time to default is used, the right-hand side of equation (24.9) is to a good approximation equal to the percentage of defaults by time T as a function of $F .$ The factor F has a standard normal distribution. We are $X \%$ certain that its value will be greater than
<!-- page 588 -->

$\boldsymbol { N } ^ { - 1 } ( 1 - \boldsymbol { X } ) = - \boldsymbol { N } ^ { - 1 } ( \boldsymbol { X } )$ . We are therefore $X \%$ certain that the percentage of losses over $T$ years on a large portfolio will be less than VðX; TÞ, where

$$
V ( X , T ) = N \bigg ( \frac { N ^ { - 1 } [ Q ( T ) ] + \sqrt { \rho }   N ^ { - 1 } ( X ) } { \sqrt { 1 - \rho } } \bigg )\tag{ð24:10Þ}
$$

This result was first produced by Vasicek.16 As in equation (24.9), $Q ( T )$ is the probability of default by time $T$ and $\rho$ is the copula correlation between any pair of loans.

A rough estimate of the credit VaR when an $X \%$ confidence level is used and the time horizon is $T$ is therefore $L ( 1 - R ) V ( X , T )$ , where $L$ is the size of the loan portfolio and $R$ is the recovery rate. The contribution of a particular loan of size $L _ { i }$ to the credit VaR is $L _ { i } ( 1 - R ) V ( X , T ) _ { . . }$ . This model underlies some of the formulas that regulators use for credit risk capital.17

# Example 24.7

Suppose that a bank has a total of $100 million of retail exposures. The 1-year probability of default averages 2% and the recovery rate averages 60%. The copula correlation parameter is estimated as 0.1. In this case,

$$
V ( 0 . 9 9 9 , 1 ) = N \bigg ( \frac { N ^ { - 1 } ( 0 . 0 2 ) + \sqrt { 0 . 1 }   N ^ { - 1 } ( 0 . 9 9 9 ) } { \sqrt { 1 - 0 . 1 } } \bigg ) = 0 . 1 2 8
$$

showing that the 99.9% worst case default rate is 12.8%. The 1-year 99.9% credit VaR is therefore $1 0 0 \times 0 . 1 2 8 \times ( 1 - 0 . 6 )$ or $5.13 million.

# CreditMetrics

Many banks have developed other procedures for calculating credit VaR. One popular approach is known as CreditMetrics. This involves estimating a probability distribution of credit losses by carrying out a Monte Carlo simulation of the credit rating changes of all counterparties. Suppose we are interested in determining the probability distribution of losses over a 1-year period. On each simulation trial, we sample to determine the credit rating changes and defaults of all counterparties during the year. We then revalue our outstanding contracts to determine the total of credit losses for the year. After a large number of simulation trials, a probability distribution for credit losses is obtained. This can be used to calculate credit VaR.

This approach is liable to be computationally quite time intensive. However, it has the advantage that credit losses are defined as those arising from credit downgrades as well as defaults. Also the impact of credit mitigation clauses such as those described in Section 24.7 can be approximately incorporated into the analysis.

Table 24.5 is typical of the historical data provided by rating agencies on credit rating changes and could be used as a basis for a CreditMetrics Monte Carlo simulation. It shows the percentage probability of a bond moving from one rating
<!-- page 589 -->

Table 24.5 One-year ratings transition matrix, 1970–2012, with probabilities expressed as percentages and adjustments for transitions to the WR (without rating) category, calculated from Moody’s data.

Initial rating Rating at year-end

<table><tr><td>Initial rating</td><td>Aaa</td><td>Aa</td><td>A</td><td>Kal Baa</td><td>ing al ye Ba</td><td>ar-ena B</td><td>Caa</td><td>Ca–C</td><td>Default</td></tr><tr><td>Aaa</td><td>90.59</td><td>8.31</td><td>0.89</td><td>0.17</td><td>0.03</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td></tr><tr><td>Aa</td><td>1.25</td><td>89.48</td><td>8.05</td><td>0.90</td><td>0.20</td><td>0.04</td><td>0.01</td><td>0.01</td><td>0.08</td></tr><tr><td>A</td><td>0.08</td><td>2.97</td><td>89.80</td><td>6.08</td><td>0.79</td><td>0.13</td><td>0.03</td><td>0.01</td><td>0.10</td></tr><tr><td>Baa</td><td>0.04</td><td>0.30</td><td>4.58</td><td>88.43</td><td>5.35</td><td>0.84</td><td>0.14</td><td>0.02</td><td>0.30</td></tr><tr><td>Ba</td><td>0.01</td><td>0.09</td><td>0.52</td><td>6.61</td><td>82.88</td><td>7.72</td><td>0.67</td><td>0.07</td><td>1.43</td></tr><tr><td>B</td><td>0.01</td><td>0.05</td><td>0.16</td><td>0.65</td><td>6.39</td><td>81.69</td><td>6.40</td><td>0.57</td><td>4.08</td></tr><tr><td>Caa</td><td>0.00</td><td>0.02</td><td>0.03</td><td>0.19</td><td>0.81</td><td>9.49</td><td>72.06</td><td>4.11</td><td>13.29</td></tr><tr><td>$\mathbf { C a - } \mathbf { C }$</td><td>0.00</td><td>0.03</td><td>0.12</td><td>0.07</td><td>0.57</td><td>3.48</td><td>9.12</td><td>57.93</td><td>28.69</td></tr><tr><td>Default</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>0.00</td><td>100.00</td></tr></table>

category to another during a 1-year period. For example, a bond that starts with an A credit rating has a $9 0 . 9 1 \%$ chance of still having an A rating at the end of 1 year. It has a $. 0 . 0 5 \%$ chance of defaulting during the year, a 0.09% chance of dropping to B, and so on.18

In sampling to determine credit losses, the credit rating changes for different counterparties should not be assumed to be independent. A Gaussian copula model is typically used to construct a joint probability distribution of rating changes similarly to the way it is used in the model in the previous section to describe the joint probability distribution of times to default. The copula correlation between the rating transitions for two companies is usually set equal to the correlation between their equity returns using a factor model similar to that in Section 24.8.

As an illustration of the CreditMetrics approach suppose that we are simulating the rating change of a Aaa and a Baa company over a 1-year period using the transition matrix in Table 24.5. Suppose that the correlation between the equities of the two companies is 0.2. On each simulation trial, we would sample two variables $x _ { A }$ and $x _ { B }$ from normal distributions so that their correlation is 0.2. The variable $x _ { A }$ determines the new rating of the Aaa company and variable $x _ { B }$ determines the new rating of the Baa company. Since $N ^ { - 1 } ( 0 . 9 \dot { 0 } 5 9 ) = 1 . 3 1 5 9$ , the Aaa company stays Aaa if $x _ { A } < 1 . 3 1 5 9 ;$ since $\dot{N}^{-1}(0.9059 + 0.0831) = 2.2904$ , it becomes Aa if $1.3159 \leqslant x_{A} <$ 2:2904; since $N^{-1}(0.9059 + 0.0831 + 0.0089) = 2.8627$ , it becomes A if $2 . 2 9 0 4 \leqslant x _ { A } <$ 2:8627; and so on. Consider next the Baa company. Since $N ^ { - 1 } ( 0 . 0 0 0 4 ) = - 3 . 3 5 2 8 ,$ , the Baa company becomes Aaa if $x _ { B } < - 3 . 3 5 2 8$ ; since $N^{-1}(0.0004 + 0.0030) = -2.7065,$ it becomes Aa $\left[ \mathrm{if} -3.3528 \leqslant x_{B} < -2.7065 \right]$ ; since

$$
N ^ { - 1 } ( 0 . 0 0 0 4 + 0 . 0 0 3 0 + 0 . 0 4 5 8 ) = - 1 . 6 5 2 7
$$

it becomes $ A if  -2.7065 \leqslant x_{B} < -1.6527;$ ; and so on. The Aaa never defaults during the year. The Baa defaults when $x _ { B } > N ^ { - 1 } ( 0 . 9 9 7 0 )$ , that is when $x _ { B } > 2 . 7 4 7 8$ .
<!-- page 590 -->

# SUMMARY

The probability that a company will default during a particular period of time in the future can be estimated from historical data, bond prices, or equity prices. The default probabilities calculated from bond prices are risk-neutral probabilities, whereas those calculated from historical data are real-world probabilities. Real-world probabilities should be used for scenario analysis and the calculation of credit VaR. Risk-neutral probabilities should be used for valuing credit-sensitive instruments. Risk-neutral default probabilities are often significantly higher than real-world default probabilities.

The credit value adjustment (CVA) is the amount by which a bank reduces the value of a derivatives portfolio with a counterparty because of the possibility of the counterparty defaulting. The debt (or debit) value adjustment is the amount by which it increases the value of a portfolio because it might itself default. The calculation of CVA and DVA involves a time-consuming Monte Carlo simulation to determine the expected future exposures of the two sides of the portfolio.

Credit VaR can be defined similarly to the way VaR is defined for market risk. One approach to calculating it is the Gaussian copula model of time to default. This is used by regulators in the calculation of capital for credit risk. Another popular approach for calculating credit VaR is CreditMetrics. This uses a Gaussian copula model for credit rating changes.

# FURTHER READING

Altman, E. I. ‘‘Measuring Corporate Bond Mortality and Performance,’’ Journal of Finance, 44 (1989): 902–22.

Altman, E. I., B. Brady, A. Resti, and A. Sironi. ‘‘The Link Between Default and Recovery Rates: Theory, Empirical Evidence, and Implications,’’ Journal of Business, 78, 6 (2005), 2203–28.

Duffie, D., and K. Singleton ‘‘Modeling Term Structures of Defaultable Bonds,’’ Review of Financial Studies, 12 (1999): 687–720.

Finger, C. C. ‘‘A Comparison of Stochastic Default Rate Models,’’ RiskMetrics Journal,1 (November 2000): 49–73.

Gregory, J. Counterparty Credit Risk and Credit Value Adjustment: A Continuing Challenge for Global Financial Markets, 2nd edn. Chichester, UK: Wiley, 2012.

Hull, J., M. Predescu, and A. White. ‘‘Relationship between Credit Default Swap Spreads, Bond Yields, and Credit Rating Announcements,’’ Journal of Banking and Finance, 28 (November 2004): 2789–2811.

Kealhofer, S. ‘‘Quantifying Credit Risk I: Default Prediction,’’ Financial Analysts Journal, 59, 1 (2003a): 30–44.

Kealhofer, S. ‘‘Quantifying Credit Risk II: Debt Valuation,’’ Financial Analysts Journal, 59, 3 (2003b): 78–92.

Li, D. X. ‘‘On Default Correlation: A Copula Approach,’’ Journal of Fixed Income, March 2000: 43–54.

Merton, R. C. ‘‘On the Pricing of Corporate Debt: The Risk Structure of Interest Rates,’’ Journal of Finance, 29 (1974): 449–70.

Vasicek, O. ‘‘Loan Portfolio Value,’’ Risk (December 2002), 160–62.
<!-- page 591 -->

# Practice Questions (Answers in the Solutions Manual)

24.1. The spread between the yield on a 3-year corporate bond and the yield on a similar riskfree bond is 50 basis points. The recovery rate is 30%. Estimate the average hazard rate per year over the 3-year period.

24.2. Suppose that in Problem 24.1 the spread between the yield on a 5-year bond issued by the same company and the yield on a similar risk-free bond is 60 basis points. Assume the same recovery rate of 30%. Estimate the average hazard rate per year over the 5-year period. What do your results indicate about the average hazard rate in years 4 and 5?

24.3. Should researchers use real-world or risk-neutral default probabilities for (a) calculating credit value at risk and (b) adjusting the price of a derivative for defaults?

24.4. How are recovery rates usually defined?

24.5. Explain the difference between an unconditional default probability density and a hazard rate.

24.6. Verify (a) that the numbers in the second column of Table 24.3 are consistent with the numbers in Table 24.1 and (b) that the numbers in the fourth column of Table 24.4 are consistent with the numbers in Table 24.3 and a recovery rate of 40%.

24.7. Describe how netting works. A bank already has one transaction with a counterparty on its books. Explain why a new transaction by a bank with a counterparty can have the effect of increasing or reducing the bank’s credit exposure to the counterparty.

24.8. ‘‘DVA can improve the bottom line when a bank is experiencing financial difficulties.’’ Explain why this statement is true.

24.9. Explain the difference between the Gaussian copula model for the time to default and CreditMetrics as far as the following are concerned: (a) the definition of a credit loss and (b) the way in which default correlation is modeled.

24.10. Suppose that the LIBOR/swap curve is flat at 6% with continuous compounding and a 5-year bond with a coupon of 5% (paid semiannually) sells for 90.00. How would an asset swap on the bond be structured? What is the asset swap spread that would be calculated in this situation?

24.11. Show that the value of a coupon-bearing corporate bond is the sum of the values of its constituent zero-coupon bonds when the amount claimed in the event of default is the no-default value of the bond, but that this is not so when the claim amount is the face value of the bond plus accrued interest.

24.12. A 4-year corporate bond provides a coupon of 4% per year payable semiannually and has a yield of 5% expressed with continuous compounding. The risk-free yield curve is flat at 3% with continuous compounding. Assume that defaults can take place at the end of each year (immediately before a coupon or principal payment) and that the recovery rate is 30%. Estimate the risk-neutral default probability on the assumption that it is the same each year.

24.13. A company has issued 3- and 5-year bonds with a coupon of 4% per annum payable annually. The yields on the bonds (expressed with continuous compounding) are 4.5% and 4.75%, respectively. Risk-free rates are 3.5% with continuous compounding for all maturities. The recovery rate is 40%. Defaults can take place halfway through each year.
<!-- page 592 -->

The risk-neutral default rates per year are $Q _ { 1 }$ for years 1 to 3 and $Q _ { 2 }$ for years 4 and 5.  
Estimate $Q _ { 1 }$ and $Q _ { 2 }$ .

24.14. Suppose that a financial institution has entered into a swap dependent on the sterling interest rate with counterparty X and an exactly offsetting swap with counterparty Y. Which of the following statements are true and which are false?

(a) The total present value of the cost of defaults is the sum of the present value of the cost of defaults on the contract with X plus the present value of the cost of defaults on the contract with Y.

(b) The expected exposure in 1 year on both contracts is the sum of the expected exposure on the contract with X and the expected exposure on the contract with Y.

(c) The 95% upper confidence limit for the exposure in 1 year on both contracts is the sum of the 95% upper confidence limit for the exposure in 1 year on the contract with X and the 95% upper confidence limit for the exposure in 1 year on the contract with Y.

Explain your answers.

24.15. ‘‘A long forward contract subject to credit risk is a combination of a short position in a no-default put and a long position in a call subject to credit risk.’’ Explain this statement.

24.16. Explain why the credit exposure on a matched pair of forward contracts resembles a straddle.

24.17. Explain why the impact of credit risk on a matched pair of interest rate swaps tends to be less than that on a matched pair of currency swaps.

24.18. ‘‘When a bank is negotiating currency swaps, it should try to ensure that it is receiving the lower interest rate currency from a company with a low credit risk.’’ Explain why.

24.19. Does put–call parity hold when there is default risk? Explain your answer.

24.20. Suppose that in an asset swap B is the market price of the bond per dollar of principal, $B ^ { * }$ is the default-free value of the bond per dollar of principal, and V is the present value of the asset swap spread per dollar of principal. Show that $V = B ^ { * } - B$ .

24.21. Show that under Merton’s model in Section 24.6 the credit spread on a T-year zerocoupon bond i $\mathrm { i s } - \ln [ N ( d _ { 2 } ) + N ( - d _ { 1 } ) / L ] / T$ , where $L = D e ^ { - r T } / \dot { V _ { 0 } }$ .

24.22. Suppose that the spread between the yield on a 3-year zero-coupon riskless bond and a 3-year zero-coupon bond issued by a corporation is 1%. By how much does Black– Scholes–Merton overstate the value of a 3-year European option sold by the corporation.

24.23. Give an example of (a) right-way risk and (b) wrong-way risk.

# Further Questions

24.24. Suppose a 3-year corporate bond provides a coupon of $7 \%$ per year payable semi-annually and has a yield of 5% (expressed with semiannual compounding). The yields for all maturities on risk-free bonds is 4% per annum (expressed with semiannual compounding). Assume that defaults can take place every 6 months (immediately before
<!-- page 593 -->

a coupon payment) and the recovery rate is 45%. Estimate the hazard rate (assumed constant) for the three years.

24.25. A company has 1- and 2-year bonds outstanding, each providing a coupon of 8% per year payable annually. The yields on the bonds (expressed with continuous compounding) are 6.0% and 6.6%, respectively. Risk-free rates are 4.5% for all maturities. The recovery rate is 35%. Defaults can take place halfway through each year. Estimate the risk-neutral default rate each year.

24.26. Explain carefully the distinction between real-world and risk-neutral default probabilities. Which is higher? A bank enters into a credit derivative where it agrees to pay $100 at the end of 1 year if a certain company’s credit rating falls from A to Baa or lower during the year. The 1-year risk-free rate is 5%. Using Table 24.5, estimate a value for the derivative. What assumptions are you making? Do they tend to overstate or understate the value of the derivative.

24.27. The value of a company’s equity is $4 million and the volatility of its equity is 60%. The debt that will have to be repaid in 2 years is $15 million. The risk-free interest rate is 6% per annum. Use Merton’s model to estimate the expected loss from default, the probability of default, and the recovery rate in the event of default. (Hint: The Solver function in Excel can be used for this question, as indicated in footnote 10.)

24.28. Suppose that a bank has a total of $10 million of exposures of a certain type. The 1-year probability of default averages 1% and the recovery rate averages 40%. The copula correlation parameter is 0.2. Estimate the 99.5% 1-year credit VaR.

24.29. Extend Example 24.5 to calculate CVA when default can happen in the middle of each month. Assume that the default probability per month during the first year is 0.001667 and the default probability per month during the second year is 0.0025.

24.30. Calculate DVA in Example 24.5. Assume that default can happen in the middle of each month. The default probability of the bank is 0.001 per month for the two years.
