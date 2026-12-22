<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 155-174 | Chapter 6. Interest rate futures -->

<!-- page 155 -->

# Interest Rate Futures

So far we have covered futures contracts on commodities, stock indices, and foreign currencies. We have seen how they work, how they are used for hedging, and how futures prices are determined. We now move on to consider interest rate futures.

This chapter explains the popular Treasury bond and Eurodollar futures contracts that trade in the United States. Many of the other interest rate futures contracts throughout the world have been modeled on these contracts. The chapter also shows how interest rate futures contracts, when used in conjunction with the duration measure introduced in Chapter 4, can be used to hedge a company’s exposure to interest rate movements.

# 6.1 DAY COUNT AND QUOTATION CONVENTIONS

As a preliminary to the material in this chapter, we consider the day count and quotation conventions that apply to bonds and other instruments dependent on the interest rate.

# Day Counts

The day count defines the way in which interest accrues over time. Generally, we know the interest earned over some reference period (e.g., the time between coupon payments on a bond), and we are interested in calculating the interest earned over some other period.

The day count convention is usually expressed as X=Y. When we are calculating the interest earned between two dates, X defines the way in which the number of days between the two dates is calculated, and Y defines the way in which the total number of days in the reference period is measured. The interest earned between the two dates is

$$
\frac { \mathrm { N u m b e r ~ o f ~ d a y s ~ b e t w e e n ~ d a t e s } } { \mathrm { N u m b e r ~ o f ~ d a y s ~ i n ~ r e f e r e n c e ~ p e r i o d } } \times \mathrm { I n t e r e s t ~ e a r n e d ~ i n ~ r e f e r e n c e ~ p e r i o d }
$$

Three day count conventions that are commonly used in the United States are:

1. Actual/actual (in period)

2. 30/360

3. Actual/360
<!-- page 156 -->

# Business Snapshot 6.1 Day Counts Can Be Deceptive

Between February 28 and March 1, 2015, you have a choice between owning a US government bond and a US corporate bond. They pay the same coupon and have the same quoted price. Assuming no risk of default, which would you prefer?

It sounds as though you should be indifferent, but in fact you should have a marked preference for the corporate bond. Under the 30/360 day count convention used for corporate bonds, there are 3 days between February 28, 2015, and March 1, 2015. Under the actual/actual (in period) day count convention used for government bonds, there is only 1 day. You would earn approximately three times as much interest by holding the corporate bond!

The actual/actual (in period) day count is used for Treasury bonds in the United States. This means that the interest earned between two dates is based on the ratio of the actual days elapsed to the actual number of days in the period between coupon payments. Assume that the bond principal is $100, coupon payment dates are March 1 and September 1, and the coupon rate is 8% per annum. (This means that $4 of interest is paid on each of March 1 and September 1.) Suppose that we wish to calculate the interest earned between March 1 and July 3. The reference period is from March 1 to September 1. There are 184 (actual) days in the reference period, and interest of $4 is earned during the period. There are 124 (actual) days between March 1 and July 3. The interest earned between March 1 and July 3 is therefore

$$
\frac { 1 2 4 } { 1 8 4 } \times 4 = 2 . 6 9 5 7
$$

The 30/360 day count is used for corporate and municipal bonds in the United States. This means that we assume 30 days per month and 360 days per year when carrying out calculations. With the 30/360 day count, the total number of days between March 1 and September 1 is 180. The total number of days between March 1 and July 3 is $(4 \times 30) + 2 = 122$ . In a corporate bond with the same terms as the Treasury bond just considered, the interest earned between March 1 and July 3 would therefore be

$$
\frac{122}{180} \times 4 = 2.7111
$$

As shown in Business Snapshot 6.1, sometimes the 30/360 day count convention has surprising consequences.

The actual/360 day count is used for money market instruments in the United States. This indicates that the reference period is 360 days. The interest earned during part of a year is calculated by dividing the actual number of elapsed days by 360 and multiplying by the rate. The interest earned in 90 days is therefore exactly one-fourth of the quoted rate, and the interest earned in a whole year of 365 days is 365/360 times the quoted rate.

Conventions vary from country to country and from instrument to instrument. For example, money market instruments are quoted on an actual/365 basis in Australia, Canada, and New Zealand. LIBOR is quoted on an actual/360 for all currencies except sterling, for which it is quoted on an actual/365 basis. Euro-denominated and sterling bonds are usually quoted on an actual/actual basis.
<!-- page 157 -->

# Price Quotations of US Treasury Bills

The prices of money market instruments are sometimes quoted using a discount rate. This is the interest earned as a percentage of the final face value rather than as a percentage of the initial price paid for the instrument. An example is Treasury bills in the United States. If the price of a 91-day Treasury bill is quoted as 8, this means that the rate of interest earned is $8 \%$ of the face value per 360 days. Suppose that the face value is $100. Interest of $\S 2 . 0 2 2 2 ~ ( = \S 1 0 0 \times 0 . 0 8 \stackrel { \sim } { \times } 9 1 / 3 6 0 )$ is earned over the 91-day life. This corresponds to a true rate of interest of $2.0222/(100-2.0222)=2.064\%$ for the 91-day period. In general, the relationship between the cash price per $100 of face value and the quoted price of a Treasury bill in the United States is

$$
P=\frac{360}{n}(100-Y)
$$

where P is the quoted price, Y is the cash price, and n is the remaining life of the Treasury bill measured in calendar days. For example, when the cash price of a 90-day Treasury bill is 99, the quoted price is 4.

# Price Quotations of US Treasury Bonds

Treasury bond prices in the United States are quoted in dollars and thirty-seconds of a dollar. The quoted price is for a bond with a face value of $100. Thus, a quote of 90-05 or $9 0   \frac { 5 } { 3 2 }$ indicates that the quoted price for a bond with a face value of $100,000 is $90,156.25.

The quoted price, which traders refer to as the clean price, is not the same as the cash price paid by the purchaser of the bond, which is referred to by traders as the dirty price. In general,

$$
\mathsf { C a s h ~ p r i c e } = \mathsf { Q u o t e d ~ p r i c e } + \mathsf { A c c r u e d ~ i n t e r e s t ~ s i n c e ~ l a s t ~ c o u p o n ~ d a t e }
$$

To illustrate this formula, suppose that it is March 5, 2015, and the bond under consideration is an 11% coupon bond maturing on July 10, 2038, with a quoted price of 95-16 or $95.50. Because coupons are paid semiannually on government bonds (and the final coupon is at maturity), the most recent coupon date is January 10, 2015, and the next coupon date is July 10, 2015. The (actual) number of days between January 10, 2015, and March 5, 2015, is 54, whereas the (actual) number of days between January 10, 2015, and July 10, 2015, is 181. On a bond with $100 face value, the coupon payment is $5.50 on January 10 and July 10. The accrued interest on March 5, 2015, is the share of the July 10 coupon accruing to the bondholder on March 5, 2015. Because actual/actual in period is used for Treasury bonds in the United States, this is

$$
\frac { 5 4 } { 1 8 1 } \times \mathbb { S } 5 . 5 0 = \mathbb { S } 1 . 6 4
$$

The cash price per $100 face value for the bond is therefore

$$
\S 9 5 . 5 0 + \S 1 . 6 4 = \S 9 7 . 1 4
$$

Thus, the cash price of a $100,000 bond is $97,140.
<!-- page 158 -->

# 6.2 TREASURY BOND FUTURES

Table 6.1 shows interest rate futures quotes on May 14, 2013. One of the most popular long-term interest rate futures contracts is the Treasury bond futures contract traded by the CME Group. In this contract, any government bond that has between 15 and 25 years to maturity on the first day of the delivery month can be delivered. A contract which the CME Group started trading 2010 is the ultra T-bond contract, where any bond with maturity over 25 years can be delivered.

The 10-year, 5-year, and 2-year Treasury note futures contract in the United States are also very popular. In the 10-year Treasury note futures contract, any government bond (or note) with a maturity between $6 \frac { 1 } { 2 }$ and 10 years can be delivered. In the 5-year and 2-year Treasury note futures contracts, the note delivered has a remaining life of about 5 years and 2 years, respectively (and the original life must be less than 5.25 years).

As will be explained later in this section, the exchange has developed a procedure for adjusting the price received by the party with the short position according to the particular bond or note it chooses to deliver. The remaining discussion in this section

Table 6.1 Futures quotes for a selection of CME Group contracts on interest rates on May 14, 2013.

<table><tr><td></td><td>Open</td><td>High</td><td>Low</td><td>Prior settlement</td><td>Last trade</td><td>Change</td><td>Volume</td></tr><tr><td>Ultra T-Bond, $100,000</td><td colspan="2">d, $100,000</td><td></td><td></td><td colspan="3"></td></tr><tr><td>June 2013</td><td>158-08</td><td>158-31</td><td>156-31</td><td>158-08</td><td>157-00</td><td>1-08</td><td>45,040</td></tr><tr><td>Sept. 2013</td><td>157-12</td><td>157-15</td><td>155-16</td><td>156-24</td><td>155-18</td><td>1-06</td><td>176</td></tr><tr><td>Treasury Bo</td><td>Treasury Bonds, $100,000</td><td>,000</td><td></td><td></td><td></td><td></td><td></td></tr><tr><td>June 2013</td><td>144-22</td><td>145-04</td><td>143-26</td><td>144-20</td><td>143-28</td><td>0-24</td><td>346,878</td></tr><tr><td>Sept. 2013</td><td>143-28</td><td>144-08</td><td>142-30</td><td>143-24</td><td>142-31</td><td>0-25</td><td>2,455</td></tr><tr><td>10-Year Tre</td><td colspan="7">10-Year Treasury Notes, $100,000</td></tr><tr><td>June 2013</td><td>131-315</td><td>132-050</td><td>131-205</td><td>131-310</td><td>131-210</td><td>0-100</td><td>1,151,825</td></tr><tr><td>Sept. 2013</td><td>131-040</td><td>131-080</td><td>130-240</td><td>131-025</td><td>130-240</td><td>0-105</td><td>20,564</td></tr><tr><td>5-Year Trea</td><td>5-Year Treasury Notes, $100,000</td><td>es, $100,0</td><td colspan="2">00</td><td></td><td></td><td></td></tr><tr><td>June 2013</td><td>123-310</td><td>124-015</td><td>123-267</td><td>123-307</td><td>123-267</td><td>0-040</td><td>478,993</td></tr><tr><td>Sept. 2013</td><td>123-177</td><td>123-192</td><td>123-122</td><td>123-165</td><td>123-122</td><td>0-042</td><td>4,808</td></tr><tr><td colspan="8">2-Year Treasury Notes, $200,000</td></tr><tr><td>June 2013</td><td>110-080</td><td>110-085</td><td>110-075</td><td>110-080</td><td>110-075</td><td>0-005</td><td>98,142</td></tr><tr><td>Sept. 2013</td><td>110-067</td><td>110-072</td><td>110-067</td><td>110-070</td><td>110-067</td><td>0-002</td><td>13,103</td></tr><tr><td>30-Day Fed</td><td>30-Day Fed Funds Rate, $5,000,000</td><td colspan="2">te, $5,000,000</td><td></td><td></td><td></td><td></td></tr><tr><td>Sept. 2013</td><td>99.875</td><td>99.880</td><td>99.875</td><td>99.875</td><td>99.875</td><td>0.000</td><td>956</td></tr><tr><td>July 2014</td><td>99.830</td><td>99.835</td><td>99.830</td><td>99.830</td><td>99.830</td><td>0.000</td><td>1,030</td></tr><tr><td>Eurodollar, $1,000,000</td><td colspan="4">$1,000,000</td><td colspan="2"></td><td></td></tr><tr><td>June 2013</td><td>99.720</td><td>99.725</td><td>99.720</td><td>99.725</td><td>99.720</td><td>0.005</td><td>107,167</td></tr><tr><td>Sept. 2013</td><td>99.700</td><td>99.710</td><td>99.700</td><td>99.705</td><td>99.700</td><td>0.005</td><td>114,055</td></tr><tr><td>Dec. 2013</td><td>99.675</td><td>99.685</td><td>99.670</td><td>99.675</td><td>99.670</td><td>0.005</td><td>144,213</td></tr><tr><td>Dec. 2015</td><td>99.105</td><td>99.125</td><td>99.080</td><td>99.100</td><td>99.080</td><td>0.020</td><td>96,933</td></tr><tr><td>Dec. 2017</td><td>97.745</td><td>97.770</td><td>97.675</td><td>97.730</td><td>97.680</td><td>0.050</td><td>14,040</td></tr><tr><td>Dec. 2019</td><td>96.710</td><td>96.775</td><td>96.690</td><td>96.760</td><td>96.690</td><td>0.070</td><td>23</td></tr></table>
<!-- page 159 -->

focuses on the Treasury bond futures. Many other contracts traded in the United States and the rest of the world are designed in a similar way to the Treasury bond futures, so that many of the points we will make are applicable to these contracts as well.

# Quotes

Ultra T-bond futures and Treasury bond futures contracts are quoted in dollars and thirty-seconds of a dollar per $100 face value. This is similar to the way the bonds are quoted in the spot market. In Table 6.1, the settlement price of the June 2013 Treasury bond futures contract is specified as 144-20. This means $\begin{array} { r } { 1 4 4 \frac { 2 0 } { 3 2 } , } \end{array}$ or 144.625. The settlement price of the 10-year Treasury note futures contract is quoted to the nearest half of a thirty-second. Thus the settlement price of 131-025 for the September 2013 contract should be interpreted as 13 ${ 1 \over { 2 2 } } ,$ or 131.078125. The 5-year and 2-year Treasury note contracts are quoted even more precisely, to the nearest quarter of a thirty-second. Thus the settlement price of 123-307 for the June $5 - y \cot 1$ r Treasury note contract should be interpreted as $\begin{array} { r } { 1 2 \dot { 3 } \frac { 3 0 . 7 5 } { 3 2 } , } \end{array}$ or 123.9609375. Similarly, the trade price of 123-122 for the September contract should be interpreted as $1 2 3 \frac { 1 2 . 2 5 } { 3 2 }$ or 123.3828125.

# Conversion Factors

As mentioned, the Treasury bond futures contract allows the party with the short position to choose to deliver any bond that has a maturity between 15 and 25 years. When a particular bond is delivered, a parameter known as its conversion factor defines the price received for the bond by the party with the short position. The applicable quoted price for the bond delivered is the product of the conversion factor and the most recent settlement price for the futures contract. Taking accrued interest into account (see Section 6.1), the cash received for each $100 face value of the bond delivered is

# ðMost recent settlement price X Conversion factor) þ Accrued interest

Each contract is for the delivery of $100,000 face value of bonds. Suppose that the most recent settlement price is 90-00, the conversion factor for the bond delivered is 1.3800, and the accrued interest on this bond at the time of delivery is $3 per $100 face value. The cash received by the party with the short position (and paid by the party with the long position) is then

$$
( 1 . 3 8 0 0 \times 9 0 . 0 0 ) + 3 . 0 0 = \S 1 2 7 . 2 0
$$

per $100 face value. A party with the short position in one contract would deliver bonds with a face value of $100,000 and receive $127,200.

The conversion factor for a bond is set equal to the quoted price the bond would have per dollar of principal on the first day of the delivery month on the assumption that the interest rate for all maturities equals 6% per annum (with semiannual compounding). The bond maturity and the times to the coupon payment dates are rounded down to the nearest 3 months for the purposes of the calculation. The practice enables the exchange to produce comprehensive tables. If, after rounding, the bond lasts for an exact number of 6-month periods, the first coupon is assumed to be paid in 6 months. If, after rounding, the bond does not last for an exact number of 6-month periods (i.e., there are an extra 3 months), the first coupon is assumed to be paid after 3 months and accrued interest is subtracted.
<!-- page 160 -->

As a first example of these rules, consider a 10% coupon bond with 20 years and 2 months to maturity. For the purposes of calculating the conversion factor, the bond is assumed to have exactly 20 years to maturity. The first coupon payment is assumed to be made after 6 months. Coupon payments are then assumed to be made at 6-month intervals until the end of the 20 years when the principal payment is made. Assume that the face value is $100. When the discount rate is 6% per annum with semiannual compounding (or 3% per 6 months), the value of the bond is

$$
\sum_{i = 1}^{40} \frac{5}{1.03^{i}} + \frac{100}{1.03^{40}} = 5146.23
$$

Dividing by the face value gives a conversion factor of 1.4623.

As a second example of the rules, consider an 8% coupon bond with 18 years and 4 months to maturity. For the purposes of calculating the conversion factor, the bond is assumed to have exactly 18 years and 3 months to maturity. Discounting all the payments back to a point in time 3 months from today at $6 \%$ per annum (compounded semi-annually) gives a value of

$$
4 + \sum_{i = 1}^{36} \frac{4}{1.03^{i}} + \frac{100}{1.03^{36}} = 5125.83
$$

The interest rate for a 3-month period is ${ \sqrt { 1 . 0 3 } } - 1 ,$ , or 1.4889%. Hence, discounting back to the present gives the bond’s value as 125:83=1:014889 ¼ $123:99. Subtracting the accrued interest of 2.0, this becomes $121.99. The conversion factor is therefore 1.2199.

# Cheapest-to-Deliver Bond

At any given time during the delivery month, there are many bonds that can be delivered in the Treasury bond futures contract. These vary widely as far as coupon and maturity are concerned. The party with the short position can choose which of the available bonds is ‘‘cheapest’’ to deliver. Because the party with the short position receives

$$
( \mathrm { M o s t ~ r e c e n t ~ s e t t l e m e n t ~ p r i c e } \times \mathrm { C o n v e r s i o n ~ f a c t o r } ) + \mathrm { A c c r u e d ~ i n t e r e s t }
$$

and the cost of purchasing a bond is

$$
{ \mathsf { Q u o t e d ~ b o n d ~ p r i c e } } + { \mathsf { A c c r u e d ~ i n t e r e s t } }
$$

the cheapest-to-deliver bond is the one for which

$$
\mathsf { Q u o t e d ~ b o n d ~ p r i c e - ( M o s t ~ r e c e n t ~ s e t l e m e n t ~ p r i c e \times C o n v e r s i o n ~ f a c t o r ) }
$$

is least. Once the party with the short position has decided to deliver, it can determine the cheapest-to-deliver bond by examining each of the deliverable bonds in turn.

# Example 6.1

The party with the short position has decided to deliver and is trying to choose between the three bonds in the table below. Assume the most recent settlement price is 93-08, or 93.25.
<!-- page 161 -->

<table><tbody><tr><td>Bond</td><td>Quoted bond price ($)</td><td>Conversion factor</td></tr><tr><td>1</td><td>99.50</td><td>1.0382</td></tr><tr><td>2</td><td>143.50</td><td>1.5188</td></tr><tr><td>3</td><td>119.75</td><td>1.2615</td></tr></tbody></table>

The cost of delivering each of the bonds is as follows:

$$
\mathbf{Bond}\ 1:\ 99.50-(93.25\times1.0382)=\$2.69
$$

$$
\mathbf{B}\mathbf{o}\mathbf{n}\mathbf{d}\ 2:143.50-(93.25\times1.5188)=\$1.87
$$

$$
\mathbf{B}\mathbf{on}\ 3:119.75-(93.25\times1.2615)=\$2.12
$$

The cheapest-to-deliver bond is Bond 2.

A number of factors determine the cheapest-to-deliver bond. When bond yields are in excess of 6%, the conversion factor system tends to favor the delivery of low-coupon long-maturity bonds. When yields are less than 6%, the system tends to favor the delivery of high-coupon short-maturity bonds. Also, when the yield curve is upwardsloping, there is a tendency for bonds with a long time to maturity to be favored, whereas when it is downward-sloping, there is a tendency for bonds with a short time to maturity to be delivered.

In addition to the cheapest-to-deliver bond option, the party with a short position has an option known as the wild card play. This is described in Business Snapshot 6.2.

# Determining the Futures Price

An exact theoretical futures price for the Treasury bond contract is difficult to determine because the short party’s options concerned with the timing of delivery and choice of the bond that is delivered cannot easily be valued. However, if we assume that both the cheapest-to-deliver bond and the delivery date are known, the Treasury bond futures contract is a futures contract on a traded security (the bond) that provides the holder with known income.1 Equation (5.2) then shows that the futures price, $F _ { 0 } ,$ is related to the spot price, $S _ { 0 } ,$ by

$$
F _ { 0 } = ( S _ { 0 } - I ) e ^ { r T }
$$

rT ð6:1Þ

where I is the present value of the coupons during the life of the futures contract, T is the time until the futures contract matures, and r is the risk-free interest rate applicable to a time period of length T.

# Example 6.2

Suppose that, in a Treasury bond futures contract, it is known that the cheapestto-deliver bond will be a 12% coupon bond with a conversion factor of 1.6000. Suppose also that it is known that delivery will take place in 270 days. Coupons are payable semiannually on the bond. As illustrated in Figure 6.1, the last coupon date was 60 days ago, the next coupon date is in 122 days, and the coupon date thereafter is in 305 days. The term structure is flat, and the rate of interest (with
<!-- page 162 -->

# Business Snapshot 6.2 The Wild Card Play

The settlement price in the CME Group’s Treasury bond futures contract is the price at 2:00 p.m. Chicago time. However, Treasury bonds continue trading in the spot market beyond this time and a trader with a short position can issue to the clearing house a notice of intention to deliver later in the day. If the notice is issued, the invoice price is calculated on the basis of the settlement price that day, that is, the price at 2:00 p.m.

This practice gives rise to an option known as the wild card play. If bond prices decline after 2:00 p.m. on the first day of the delivery month, the party with the short position can issue a notice of intention to deliver at, say, 3:45 p.m. and proceed to buy bonds in the spot market for delivery at a price calculated from the 2:00 p.m. futures price. If the bond price does not decline, the party with the short position keeps the position open and waits until the next day when the same strategy can be used.

As with the other options open to the party with the short position, the wild card play is not free. Its value is reflected in the futures price, which is lower than it would be without the option.

continuous compounding) is 10% per annum. Assume that the current quoted bond price is $115. The cash price of the bond is obtained by adding to this quoted price the proportion of the next coupon payment that accrues to the holder. The cash price is therefore

$$
115+\frac{60}{60+122}\times6=116.978
$$

A coupon of $\cdot 8 6$ will be received after 122 days (¼ 0:3342 years). The present value of this is

$$
6e^{-0.1 \times 0.3342} = 5.803
$$

The futures contract lasts for 270 days (¼ 0:7397 years). The cash futures price, if the contract were written on the 12% bond, would therefore be

$$
(116.978 - 5.803)e^{0.1 \times 0.7397} = 119.711
$$

At delivery, there are 148 days of accrued interest. The quoted futures price, if the contract were written on the 12% bond, is calculated by subtracting the accrued

Figure 6.1 Time chart for Example 6.2.

<table><tr><td>Coupon payment</td><td colspan="2">Current time</td><td>Coupon payment</td><td></td><td>Maturity of futures contract</td><td>Coupon payment</td></tr><tr><td></td><td>60</td><td></td><td>122</td><td>148</td><td>35</td><td>5</td></tr><tr><td></td><td>days</td><td></td><td>days</td><td>days</td><td>day</td><td>S</td></tr></table>
<!-- page 163 -->

interest

$$
119.711 - 6 \times \frac{148}{148 + 35} = 114.859
$$

From the definition of the conversion factor, 1.6000 standard bonds are considered equivalent to each 12% bond. The quoted futures price should therefore be

$$
\frac { 1 1 4 . 8 5 9 } { 1 . 6 0 0 0 }   =   7 1 . 7 9
$$

# 6.3 EURODOLLAR FUTURES

The most popular interest rate futures contract in the United States is the three-month Eurodollar futures contract traded by the CME Group. A Eurodollar is a dollar deposited in a US or foreign bank outside the United States. The Eurodollar interest rate is the rate of interest earned on Eurodollars deposited by one bank with another bank. It is essentially the same as the London Interbank Offered Rate (LIBOR) introduced in Chapter 4.

A three-month Eurodollar futures contract is a futures contract on the interest that will be paid (by someone who borrows at the Eurodollar interest rate) on $1 million for a future three-month period. It allows a trader to speculate on a future three-month interest rate or to hedge an exposure to a future three-month interest rate. Eurodollar futures contracts have maturities in March, June, September, and December for up to 10 years into the future. This means that in 2014 a trader can use Eurodollar futures to take a position on what interest rates will be as far into the future as 2024. Short-maturity contracts trade for months other than March, June, September, and December.

To understand how Eurodollar futures contracts work, consider the June 2013 contract in Table 6.1. The settlement price on May 13, 2013, is 99.725. The last trading day is two days before the third Wednesday of the delivery month, which in the case of this contract is June 17, 2013. The contract is settled daily in the usual way until the last trading day. At 11 a.m. on the last trading day, there is a final settlement equal to 100 一 R, where R is the three-month LIBOR fixing on that day, expressed with quarterly compounding and an actual/360 day count convention. Thus, if the three-month Eurodollar interest rate on June 17, 2013, turned out to be 0.75% (actual/360 with quarterly compounding), the final settlement price would be 99.250. Once a final settlement has taken place, all contracts are declared closed.

The contract is designed so that a one-basis-point (¼ 0:01) move in the futures quote corresponds to a gain or loss of $25 per contract. When a Eurodollar futures quote increases by one basis point, a trader who is long one contract gains $25 and a trader who is short one contract loses $25. Similarly, when the quote decreases by one basis point a trader who is long one contract loses $25 and a trader who is short one contract gains $25. Suppose, for example, a settlement price changes from 99.725 to 99.685. Traders with long positions lose 4 X 25 ¼ $100 per contract; traders with short positions gain $100 per contract. A one-basis-point change in the futures quote corresponds to a 0.01% change in the underlying interest rate. This in turn leads to a

$$
1 { , } 0 0 0 { , } 0 0 0 \times 0 . 0 0 0 1 \times 0 . 2 5 = 2 5
$$
<!-- page 164 -->

Table 6.2 Possible sequence of prices for June 2013 Eurodollar futures contract.

<table><tbody><tr><td>Date</td><td>Settlement futures price</td><td>Change</td><td>Gain per contract ($)</td></tr><tr><td>May 13, 2013</td><td>99.725</td><td></td><td></td></tr><tr><td>May 14, 2013</td><td>99.720</td><td>0.005</td><td>12.50</td></tr><tr><td>May 15, 2013</td><td>99.670</td><td>0.050</td><td>125.00</td></tr><tr><td>...</td><td>...</td><td>...</td><td>...</td></tr><tr><td>June 17, 2013</td><td>99.615</td><td>þ0.010</td><td>þ25.00</td></tr><tr><td>Total</td><td></td><td>0.110</td><td>275.00</td></tr></tbody></table>

or $25 change in the interest that will be earned on $1 million in three months. The $25 per basis point rule is therefore consistent with the point made earlier that the contract locks in an interest rate on $1 million for three months.

The futures quote is 100 minus the futures interest rate. An investor who is long gains when interest rates fall and one who is short gains when interest rates rise. Table 6.2 shows a possible set of outcomes for the June 2013 contract in Table 6.1 for a trader who takes a long position at the May 13, 2013, settlement price.

The contract price is defined as

$$
1 0 { , } 0 0 0 \times [ 1 0 0 - 0 . 2 5 \times ( 1 0 0 - Q ) ]\tag{ð6:2Þ}
$$

where $Q$ is the quote. Thus, the settlement price of 99.725 for the June 2013 contract in Table 6.1 corresponds to a contract price of

$$
1 0 { , } 0 0 0 \times [ 1 0 0 - 0 . 2 5 \times ( 1 0 0 - 9 9 . 7 2 5 ) ] = \$ 9 9 9 { , } 3 1 2 . 5
$$

In Table 6.2, the final contract price is

$$
1 0 { , } 0 0 0 \times [ 1 0 0 - 0 . 2 5 \times ( 1 0 0 - 9 9 . 6 1 5 ) ] = 5 9 9 9 { , } 0 3 7 . 5
$$

and the difference between the initial and final contract price is $275, This is consistent with the loss calculated in Table 6.2 using the ‘‘$25 per one-basis-point move’’ rule.

# Example 6.3

An investor wants to lock in the interest rate for a three-month period beginning two days before the third Wednesday of September, on a principal of $100 million. We suppose that the September Eurodollar futures quote is 96.50, indicating that the investor can lock in an interest rate of 100 一 96:5 or 3.5% per annum. The investor hedges by buying 100 contracts. Suppose that, two days before the third Wednesday of September, the three-month Eurodollar rate turns out to be 2.6%. The final settlement in the contract is then at a price of 97.40. The investor gains

$$
1 0 0 \times 2 5 \times ( 9 { , } 7 4 0 - 9 { , } 6 5 0 ) = 2 2 5 { , } 0 0 0
$$

or $225,000 on the Eurodollar futures contracts. The interest earned on the threemonth investment is

$$
^ { 1 0 0 , 0 0 0 , 0 0 0 } \times 0 . 2 5 \times 0 . 0 2 6 = 6 5 0 { , } 0 0 0
$$
<!-- page 165 -->

or $650,000. The gain on the Eurodollar futures brings this up to $875,000, which is what the interest would be at 3.5% $( 1 0 0 { , } 0 0 0 { , } 0 0 0 \times 0 . 2 5 \times 0 . 0 3 5 =$ 875,000).

It appears that the futures trade has the effect of exactly locking an interest rate of 3.5% in all circumstances. In fact, the hedge is less than perfect because (a) futures contracts are settled daily (not all at the end) and (b) the final settlement in the futures contract happens at contract maturity, whereas the interest payment on the investment is three months later. One approximate adjustment for the second point is to reduce the size of the hedge to reflect the difference between funds received in September, and funds received three months later. In this case, we would assume an interest rate of 3.5% for the three-month period and multiply the number of contracts by $1 / ( 1 + 0 . 0 3 5 \times 0 . 2 5 ) = 0 . 9 9 1 3$ . This would lead to 99 rather than 100 contracts being purchased.

Table 6.1 shows that the interest rate term structure in the US was upward sloping in May 2013. Using the ‘‘Prior Settlement’’ column, the futures rates for three-month periods beginning June 17, 2013, September 16, 2013, December 16, 2013, December 14, 2015, December 18, 2017, and December 16, 2019, were 0.275%, 0.295%, 0.325%, 0.900%, 2.270%, and 3.324%, respectively.

Example 6.3 shows how Eurodollar futures contracts can be used by an investor who wants to hedge the interest that will be earned during a future three-month period. Note that the timing of the cash flows from the hedge does not line up exactly with the timing of the interest cash flows. This is because the futures contract is settled daily. Also, the final settlement is in September, whereas interest payments on the investment are received three months later in December. As indicated in the example, a small adjustment can be made to the hedge position to approximately allow for this second point.

Other contracts similar to the CME Group’s Eurodollar futures contracts trade on interest rates in other countries. The CME Group trades Euroyen contracts. The London International Financial Futures and Options Exchange (part of Euronext) trades threemonth Euribor contracts (i.e., contracts on the three-month rate for euro deposits between euro zone banks) and three-month Euroswiss futures.

# Forward vs. Futures Interest Rates

The Eurodollar futures contract is similar to a forward rate agreement (FRA: see Section 4.7) in that it locks in an interest rate for a future period. For short maturities (up to a year or so), the Eurodollar futures interest rate can be assumed to be the same as the corresponding forward interest rate. For longer-dated contracts, differences between the contracts become important. Compare a Eurodollar futures contract on an interest rate for the period between times $T _ { 1 }$ and $T _ { 2 }$ with an FRA for the same period. The Eurodollar futures contract is settled daily. The final settlement is at time $T _ { 1 }$ and reflects the realized interest rate for the period between times $T _ { 1 }$ and $T _ { 2 } .$ . By contrast the FRA is not settled daily and the final settlement reflecting the realized interest rate between times $T _ { 1 }$ and $T _ { 2 }$ is made at time $T _ { 2 } .$ 2

There are therefore two differences between a Eurodollar futures contract and an
<!-- page 166 -->

# FRA. These are:

1. The difference between a Eurodollar futures contract and a similar contract where there is no daily settlement. The latter is a hypothetical forward contract where a payoff equal to the difference between the forward interest rate and the realized interest rate is paid at time $T _ { 1 }$ .

2. The difference between the hypothetical forward contract where there is settlement at time $T _ { 1 }$ and a true forward contract where there is settlement at time $T _ { 2 }$ equal to the difference between the forward interest rate and the realized interest rate.

These two components to the difference between the contracts cause some confusion in practice. Both decrease the forward rate relative to the futures rate, but for long-dated contracts the reduction caused by the second difference is much smaller than that caused by the first. The reason why the first difference (daily settlement) decreases the forward rate follows from the arguments in Section 5.8. Suppose you have a contract where the payoff is $R _ { M } - R _ { F }$ at time $T _ { 1 }$ , where $R _ { F }$ is a predetermined rate for the period between $T _ { 1 }$ and $T _ { 2 }$ and $R _ { M }$ is the realized rate for this period, and you have the option to switch to daily settlement. In this case daily settlement tends to lead to cash inflows when rates are high and cash outflows when rates are low. You would therefore find switching to daily settlement to be attractive because you tend to have more money in your margin account when rates are high. As a result the market would therefore set $R _ { F }$ higher for the daily settlement alternative (reducing your cumulative expected payoff ). To put this the other way round, switching from daily settlement to settlement at time $T _ { 1 }$ reduces $R _ { F } .$ .

To understand the reason why the second difference reduces the forward rate, suppose that the payoff of $R _ { M } - R _ { F }$ is at time $T _ { 2 }$ instead of $T _ { 1 }$ (as it is for a regular $\mathrm { F R A ) }$ . If $R _ { M }$ is high, the payoff is positive. Because rates are high, the cost to you of having the payoff that you receive at time $T _ { 2 }$ rather than time $T _ { 1 }$ is relatively high. If $R _ { M }$ is low, the payoff is negative. Because rates are low, the benefit to you of having the payoff you make at time $T _ { 2 }$ rather than time $T _ { 1 }$ is relatively low. Overall you would rather have the payoff at time $T _ { 1 } .$ If it is at time $T _ { 2 }$ rather than $T _ { 1 } ,$ , you must be compensated by a reduction in $R _ { F } .$ .3

# Convexity Adjustment

Analysts make what is known as a convexity adjustment to account for the total difference between the two rates. One popular adjustment $\mathrm { i s } ^ { 4 }$

$$
\mathrm { F o r w a r d ~ r a t e } = \mathrm { F u t u r e s ~ r a t e } - { \textstyle { \frac { 1 } { 2 } } } \sigma ^ { 2 } T _ { 1 } T _ { 2 }\tag{ð6:3Þ}
$$

where, as above, $T _ { 1 }$ is the time to maturity of the futures contract and $T _ { 2 }$ is the time to the maturity of the rate underlying the futures contract. The variable $\sigma$ is the standard deviation of the change in the short-term interest rate in 1 year. Both rates are expressed with continuous compounding.5
<!-- page 167 -->

# Example 6.4

Consider the situation where $\sigma = 0 . 0 1 2$ and we wish to calculate the forward rate when the 8-year Eurodollar futures price quote is $9 4 .$ In this case $T _ { 1 } = 8 ,$ , $T _ { 2 } = 8 . 2 5 ,$ , and the convexity adjustment is

$$
\textstyle { \frac { 1 } { 2 } } \times 0 . 0 1 2 ^ { 2 } \times 8 \times 8 . 2 5 = 0 . 0 0 4 7 5
$$

or 0.475% (47.5 basis points). The futures rate is $6 \%$ per annum on an actual/360 basis with quarterly compounding. This corresponds to 1.5% per 90 days or an annual rate of ð365=90Þ ln $1.015 = 6.038\%$ with continuous compounding and an actual/365 day count. The estimate of the forward rate given by equation (6.3), therefore, is $6.038 - 0.475 = 5.563\%$ per annum with continuous compounding.

The table below shows how the size of the adjustment increases with the time to maturity.

<table><tbody><tr><td>Maturity offutures</td><td>Convexity adjustments</td></tr><tr><td>(years)</td><td>(basis points)</td></tr><tr><td>2</td><td>3.2</td></tr><tr><td>4</td><td>12.2</td></tr><tr><td>6</td><td>27.0</td></tr><tr><td>8</td><td>47.5</td></tr><tr><td>10</td><td>73.8</td></tr></tbody></table>

We can see from this table that the size of the adjustment is roughly proportional to the square of the time to maturity of the futures contract. For example, when the maturity doubles from 2 to 4 years, the size of the convexity approximately quadruples.

# Using Eurodollar Futures to Extend the LIBOR Zero Curve

The LIBOR zero curve out to 1 year is determined by the 1-month, 3-month, 6-month, and 12-month LIBOR rates. Once the convexity adjustment just described has been made, Eurodollar futures are often used to extend the zero curve. Suppose that the ith Eurodollar futures contract matures at time $T _ { i } \; ( i = 1 , 2 , \dots )$ . It is usually assumed that the forward interest rate calculated from the ith futures contract applies to the period $T _ { i }$ to $T _ { i + 1 }$ . (In practice this is close to true.) This enables a bootstrap procedure to be used to determine zero rates. Suppose that $F _ { i }$ is the forward rate calculated from the ith Eurodollar futures contract and $R _ { i }$ is the zero rate for a maturity $T _ { i } .$ From equation (4.5),

$$
F _ { i } = \frac { R _ { i + 1 } T _ { i + 1 } - R _ { i } T _ { i } } { T _ { i + 1 } - T _ { i } }
$$

so that

$$
R _ { i + 1 } = \frac { F _ { i } ( T _ { i + 1 } - T _ { i } ) + R _ { i } T _ { i } } { T _ { i + 1 } }\tag{ð6:4Þ}
$$

Other Euro rates such as Euroswiss, Euroyen, and Euribor are used in a similar way.
<!-- page 168 -->

# Example 6.5

The 400-day LIBOR zero rate has been calculated as 4.80% with continuous compounding and, from Eurodollar futures quotes, it has been calculated that (a) the forward rate for a 90-day period beginning in 400 days is 5.30% with continuous compounding, (b) the forward rate for a 90-day period beginning in 491 days is 5.50% with continuous compounding, and (c) the forward rate for a 90-day period beginning in 589 days is 5.60% with continuous compounding. We can use equation (6.4) to obtain the 491-day rate as

$$
\frac{0.053 \times 91 + 0.048 \times 400}{491} = 0.04893
$$

or 4.893%. Similarly we can use the second forward rate to obtain the 589-day rate as

$$
\frac{0.055 \times 98 + 0.04893 \times 491}{589} = 0.04994
$$

or 4.994%. The next forward rate of 5.60% would be used to determine the zero curve out to the maturity of the next Eurodollar futures contract. (Note that, even though the rate underlying the Eurodollar futures contract is a 90-day rate, it is assumed to apply to the 91 or 98 days elapsing between Eurodollar contract maturities.)

# 6.4 DURATION-BASED HEDGING STRATEGIES USING FUTURES

We discussed duration in Section 4.8. Consider the situation where a position in an asset that is interest rate dependent, such as a bond portfolio or a money market security, is being hedged using an interest rate futures contract. Define:

$V _ { F } \colon$ Contract price for one interest rate futures contract

$D _ { F }$ : Duration of the asset underlying the futures contract at the maturity of the futures contract

P: Forward value of the portfolio being hedged at the maturity of the hedge (in practice, this is usually assumed to be the same as the value of the portfolio today)

$D _ { P }$ : Duration of the portfolio at the maturity of the hedge

If we assume that the change in the yield, $\Delta y ,$ is the same for all maturities, which means that only parallel shifts in the yield curve can occur, it is approximately true that

$$
\Delta P = - P D _ { P }   \Delta y
$$

It is also approximately true that

$$
\Delta V _ { F } = - V _ { F } D _ { F }   \Delta y
$$

The number of contracts required to hedge against an uncertain $\Delta y ,$ therefore, is

$$
{ \boldsymbol { N } } ^ { * } = { \frac { P D _ { P } } { V _ { F } D _ { F } } }\tag{ð6:5Þ}
$$
<!-- page 169 -->

This is the duration-based hedge ratio. It is sometimes also called the price sensitivity hedge ratio.6 Using it has the effect of making the duration of the entire position zero.

When the hedging instrument is a Treasury bond futures contract, the hedger must base $D _ { F }$ on an assumption that one particular bond will be delivered. This means that the hedger must estimate which of the available bonds is likely to be cheapest to deliver at the time the hedge is put in place. If, subsequently, the interest rate environment changes so that it looks as though a different bond will be cheapest to deliver, then the hedge has to be adjusted and as a result its performance may be worse than anticipated.

When hedges are constructed using interest rate futures, it is important to bear in mind that interest rates and futures prices move in opposite directions. When interest rates go up, an interest rate futures price goes down. When interest rates go down, the reverse happens, and the interest rate futures price goes up. Thus, a company in a position to lose money if interest rates drop should hedge by taking a long futures position. Similarly, a company in a position to lose money if interest rates rise should hedge by taking a short futures position.

The hedger tries to choose the futures contract so that the duration of the underlying asset is as close as possible to the duration of the asset being hedged. Eurodollar futures tend to be used for exposures to short-term interest rates, whereas ultra T-bond, Treasury bond, and Treasury note futures contracts are used for exposures to longerterm rates.

# Example 6.6

It is August 2 and a fund manager with $10 million invested in government bonds is concerned that interest rates are expected to be highly volatile over the next 3 months. The fund manager decides to use the December T-bond futures contract to hedge the value of the portfolio. The current futures price is 93-02, or 93.0625. Because each contract is for the delivery of $100,000 face value of bonds, the futures contract price is $93,062.50.

Suppose that the duration of the bond portfolio in 3 months will be 6.80 years. The cheapest-to-deliver bond in the T-bond contract is expected to be a 20-year 12% per annum coupon bond. The yield on this bond is currently 8.80% per annum, and the duration will be 9.20 years at maturity of the futures contract.

The fund manager requires a short position in T-bond futures to hedge the bond portfolio. If interest rates go up, a gain will be made on the short futures position, but a loss will be made on the bond portfolio. If interest rates decrease, a loss will be made on the short position, but there will be a gain on the bond portfolio. The number of bond futures contracts that should be shorted can be calculated from equation (6.5) as

$$
\frac{10,000,000}{93,062.50} \times \frac{6.80}{9.20} = 79.42
$$

To the nearest whole number, the portfolio manager should short 79 contracts.
<!-- page 170 -->

# Business Snapshot 6.3 Asset–Liability Management by Banks

The asset–liability management (ALM) committees of banks now monitor their exposure to interest rates very carefully. Matching the durations of assets and liabilities is sometimes a first step, but this does not protect a bank against non-parallel shifts in the yield curve. A popular approach is known as GAP management. This involves dividing the zero-coupon yield curve into segments, known as buckets. The first bucket might be 0 to 1 month, the second 1 to 3 months, and so on. The ALM committee then investigates the effect on the value of the bank’s portfolio of the zero rates corresponding to one bucket changing while those corresponding to all other buckets stay the same.

If there is a mismatch, corrective action is usually taken. This can involve changing deposit and lending rates in the way described in Section 4.10. Alternatively, tools such as swaps, FRAs, bond futures, Eurodollar futures, and other interest rate derivatives can be used.

# 6.5 HEDGING PORTFOLIOS OF ASSETS AND LIABILITIES

Financial institutions sometimes attempt to hedge themselves against interest rate risk by ensuring that the average duration of their assets equals the average duration of their liabilities. (The liabilities can be regarded as short positions in bonds.) This strategy is known as duration matching or portfolio immunization. When implemented, it ensures that a small parallel shift in interest rates will have little effect on the value of the portfolio of assets and liabilities. The gain (loss) on the assets should offset the loss (gain) on the liabilities.

Duration matching does not immunize a portfolio against nonparallel shifts in the zero curve. This is a weakness of the approach. In practice, short-term rates are usually more volatile than, and are not perfectly correlated with, long-term rates. Sometimes it even happens that short- and long-term rates move in opposite directions to each other. Duration matching is therefore only a first step and financial institutions have developed other tools to help them manage their interest rate exposure. See Business Snapshot 6.3.

# SUMMARY

Two very popular interest rate contracts are the Treasury bond and Eurodollar futures contracts that trade in the United States. In the Treasury bond futures contracts, the party with the short position has a number of interesting delivery options:

1. Delivery can be made on any day during the delivery month.

2. There are a number of alternative bonds that can be delivered.

3. On any day during the delivery month, the notice of intention to deliver at the 2:00 p.m. settlement price can be made later in the day.

These options all tend to reduce the futures price.
<!-- page 171 -->

The Eurodollar futures contract is a contract on the 3-month Eurodollar interest rate two days before the third Wednesday of the delivery month. Eurodollar futures are frequently used to estimate LIBOR forward rates for the purpose of constructing a LIBOR zero curve. When long-dated contracts are used in this way, it is important to make what is termed a convexity adjustment to allow for the difference between Eurodollar futures and FRAs.

The concept of duration is important in hedging interest rate risk. It enables a hedger to assess the sensitivity of a bond portfolio to small parallel shifts in the yield curve. It also enables the hedger to assess the sensitivity of an interest rate futures price to small changes in the yield curve. The number of futures contracts necessary to protect the bond portfolio against small parallel shifts in the yield curve can therefore be calculated.

The key assumption underlying duration-based hedging is that all interest rates change by the same amount. This means that only parallel shifts in the term structure are allowed for. In practice, short-term interest rates are generally more volatile than are long-term interest rates, and hedge performance is liable to be poor if the duration of the bond underlying the futures contract differs markedly from the duration of the asset being hedged.

# FURTHER READING

Burghardt, G., and W. Hoskins. ‘‘The Convexity Bias in Eurodollar Futures,’’ Risk, 8, 3 (1995): 63–70.

Grinblatt, M., and N. Jegadeesh. ‘‘The Relative Price of Eurodollar Futures and Forward Contracts,’’ Journal of Finance, 51, 4 (September 1996): 1499–1522.

# Practice Questions (Answers in Solutions Manual)

6.1. A US Treasury bond pays a 7% coupon on January 7 and July 7. How much interest accrues per $100 of principal to the bondholder between July 7, 2014, and August 8, 2014? How would your answer be different if it were a corporate bond?

6.2. It is January 9, 2015. The price of a Treasury bond with a 12% coupon that matures on October 12, 2030, is quoted as 102-07. What is the cash price?

6.3. How is the conversion factor of a bond calculated by the CME Group? How is it used?

6.4. A Eurodollar futures price changes from 96.76 to 96.82. What is the gain or loss to an investor who is long two contracts?

6.5. What is the purpose of the convexity adjustment made to Eurodollar futures rates? Why is the convexity adjustment necessary?

6.6. The 350-day LIBOR rate is 3% with continuous compounding and the forward rate calculated from a Eurodollar futures contract that matures in 350 days is 3.2% with continuous compounding. Estimate the 440-day zero rate.

6.7. It is January 30. You are managing a bond portfolio worth $6 million. The duration of the portfolio in 6 months will be 8.2 years. The September Treasury bond futures price is currently 108-15, and the cheapest-to-deliver bond will have a duration of 7.6 years in
<!-- page 172 -->

September. How should you hedge against changes in interest rates over the next 6 months?

6.8. The price of a 90-day Treasury bill is quoted as 10.00. What continuously compounded return (on an actual/365 basis) does an investor earn on the Treasury bill for the 90-day period?

6.9. It is May 5, 2014. The quoted price of a government bond with a 12% coupon that matures on July 27, 2024, is 110-17. What is the cash price?

6.10. Suppose that the Treasury bond futures price is 101-12. Which of the following four bonds is cheapest to deliver?

<table><tbody><tr><td>Bond</td><td>Price</td><td>Conversion factor</td></tr><tr><td>1</td><td>125-05</td><td>1.2131</td></tr><tr><td>2</td><td>142-15</td><td>1.3792</td></tr><tr><td>3</td><td>115-31</td><td>1.1149</td></tr><tr><td>4</td><td>144-02</td><td>1.4026</td></tr></tbody></table>

6.11. It is July 30, 2015. The cheapest-to-deliver bond in a September 2015 Treasury bond futures contract is a 13% coupon bond, and delivery is expected to be made on September 30, 2015. Coupon payments on the bond are made on February 4 and August 4 each year. The term structure is flat, and the rate of interest with semiannual compounding is 12% per annum. The conversion factor for the bond is 1.5. The current quoted bond price is $110. Calculate the quoted futures price for the contract.

6.12. An investor is looking for arbitrage opportunities in the Treasury bond futures market. What complications are created by the fact that the party with a short position can choose to deliver any bond with a maturity of over 15 years?

6.13. Suppose that the 9-month LIBOR interest rate is 8% per annum and the 6-month LIBOR interest rate is 7.5% per annum (both with actual/365 and continuous compounding). Estimate the 3-month Eurodollar futures price quote for a contract maturing in 6 months.

6.14. Suppose that the 300-day LIBOR zero rate is 4% and Eurodollar quotes for contracts maturing in 300, 398, and 489 days are 95.83, 95.62, and 95.48. Calculate 398-day and 489-day LIBOR zero rates. Assume no difference between forward and futures rates for the purposes of your calculations.

6.15. Suppose that a bond portfolio with a duration of 12 years is hedged using a futures contract in which the underlying asset has a duration of 4 years. What is likely to be the impact on the hedge of the fact that the 12-year rate is less volatile than the 4-year rate?

6.16. Suppose that it is February 20 and a treasurer realizes that on July 17 the company will have to issue $5 million of commercial paper with a maturity of 180 days. If the paper were issued today, the company would realize $4,820,000. (In other words, the company would receive $4,820,000 for its paper and have to redeem it at $5,000,000 in 180 days’ time.) The September Eurodollar futures price is quoted as 92.00. How should the treasurer hedge the company’s exposure?

6.17. On August 1, a portfolio manager has a bond portfolio worth $10 million. The duration of the portfolio in October will be 7.1 years. The December Treasury bond futures price is currently 91-12 and the cheapest-to-deliver bond will have a duration of 8.8 years at
<!-- page 173 -->

maturity. How should the portfolio manager immunize the portfolio against changes in interest rates over the next 2 months?

6.18. How can the portfolio manager change the duration of the portfolio to 3.0 years in Problem 6.17?

6.19. Between October 30, 2015, and November 1, 2015, you have a choice between owning a US government bond paying a 12% coupon and a US corporate bond paying a 12% coupon. Consider carefully the day count conventions discussed in this chapter and decide which of the two bonds you would prefer to own. Ignore the risk of default.

6.20. Suppose that a Eurodollar futures quote is 88 for a contract maturing in 60 days. What is the LIBOR forward rate for the 60- to 150-day period? Ignore the difference between futures and forwards for the purposes of this question.

6.21. The 3-month Eurodollar futures price for a contract maturing in 6 years is quoted as 95.20. The standard deviation of the change in the short-term interest rate in 1 year is 1.1%. Estimate the forward LIBOR interest rate for the period between 6.00 and 6.25 years in the future.

6.22. Explain why the forward interest rate is less than the corresponding futures interest rate calculated from a Eurodollar futures contract.

# Further Questions

6.23. It is April 7, 2014. The quoted price of a US government bond with a 6% per annum coupon (paid semiannually) is 120-00. The bond matures on July 27, 2023. What is the cash price? How does your answer change if it is a corporate bond?

6.24. A Treasury bond futures price is 103-12. The prices of three deliverable bonds are 115-06, 135-12, and 155-28. Their conversion factors are 1.0679, 1.2264, and 1.4169, respectively. Which bond is cheapest to deliver?

6.25. The December Eurodollar futures contract is quoted as 98.40 and a company plans to borrow $8 million for three months starting in December at LIBOR plus 0.5%.

(a) What rate can the company lock in by using the Eurodollar futures contract?

(b) What position should the company take in the contracts?

(c) If the actual three-month rate turns out to be 1.3%, what is the final settlement price on the futures contracts.

Explain why timing mismatches reduce the effectiveness of the hedge.

6.26. A Eurodollar futures quote for the period between 5.1 and 5.35 years in the future is 97.1. The standard deviation of the change in the short-term interest rate in one year is 1.4%. Estimate the forward interest rate in an FRA.

6.27. It is March 10, 2014. The cheapest-to-deliver bond in a December 2014 Treasury bond futures contract is an 8% coupon bond, and delivery is expected to be made on December 31, 2014. Coupon payments on the bond are made on March 1 and September 1 each year. The rate of interest with continuous compounding is 5% per annum for all maturities. The conversion factor for the bond is 1.2191. The current quoted bond price is $137. Calculate the quoted futures price for the contract.

6.28. Assume that a bank can borrow or lend money at the same interest rate in the LIBOR market. The 90-day rate is 10% per annum, and the 180-day rate is 10.2% per annum,
<!-- page 174 -->

both expressed with continuous compounding and actual/actual day count. The Eurodollar futures price for a contract maturing in 91 days is quoted as 89.5. What arbitrage opportunities are open to the bank?

6.29. A Canadian company wishes to create a Canadian LIBOR futures contract from a US Eurodollar futures contract and forward contracts on foreign exchange. Using an example, explain how the company should proceed. For the purposes of this problem, assume that a futures contract is the same as a forward contract.

6.30. On June 25, 2014, the futures price for the June 2014 bond futures contract is 118-23.

(a) Calculate the conversion factor for a bond maturing on January 1, 2030, paying a coupon of 10%.

(b) Calculate the conversion factor for a bond maturing on October 1, 2035, paying a coupon of 7%.

(c) Suppose that the quoted prices of the bonds in (a) and (b) are 169.00 and 136.00, respectively. Which bond is cheaper to deliver?

(d) Assuming that the cheapest-to-deliver bond is actually delivered on June 25, 2014, what is the cash price received for the bond?

6.31. A portfolio manager plans to use a Treasury bond futures contract to hedge a bond portfolio over the next 3 months. The portfolio is worth $100 million and will have a duration of 4.0 years in 3 months. The futures price is 122, and each futures contract is on $100,000 of bonds. The bond that is expected to be cheapest to deliver will have a duration of 9.0 years at the maturity of the futures contract. What position in futures contracts is required?

(a) What adjustments to the hedge are necessary if after 1 month the bond that is expected to be cheapest to deliver changes to one with a duration of 7 years?

(b) Suppose that all rates increase over the next 3 months, but long-term rates increase less than short-term and medium-term rates. What is the effect of this on the performance of the hedge?
