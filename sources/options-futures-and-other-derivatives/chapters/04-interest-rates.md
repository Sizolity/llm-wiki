<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 100-126 | Chapter 4. Interest rates -->

<!-- page 100 -->

# Interest Rates

Interest rates are a factor in the valuation of virtually all derivatives and will feature prominently in much of the material that will be presented in the rest of this book. This chapter deals with some fundamental issues concerned with the way interest rates are measured and analyzed. It explains the compounding frequency used to define an interest rate and the meaning of continuously compounded interest rates, which are used extensively in the analysis of derivatives. It covers zero rates, par yields, and yield curves, discusses bond pricing, and outlines a ‘‘bootstrap’’ procedure commonly used by a derivatives trading desk to calculate zero-coupon Treasury interest rates. It also covers forward rates and forward rate agreements and reviews different theories of the term structure of interest rates. Finally, it explains the use of duration and convexity measures to determine the sensitivity of bond prices to interest rate changes.

Chapter 6 will cover interest rate futures and show how the duration measure can be used when interest rate exposures are hedged. For ease of exposition, day count conventions will be ignored throughout this chapter. The nature of these conventions and their impact on calculations will be discussed in Chapters 6 and 7.

# 4.1 TYPES OF RATES

An interest rate in a particular situation defines the amount of money a borrower promises to pay the lender. For any given currency, many different types of interest rates are regularly quoted. These include mortgage rates, deposit rates, prime borrowing rates, and so on. The interest rate applicable in a situation depends on the credit risk. This is the risk that there will be a default by the borrower of funds, so that the interest and principal are not paid to the lender as promised. The higher the credit risk, the higher the interest rate that is promised by the borrower.

Interest rates are often expressed in basis points. One basis point is 0.01% per annum.

# Treasury Rates

Treasury rates are the rates an investor earns on Treasury bills and Treasury bonds. These are the instruments used by a government to borrow in its own currency. Japanese Treasury rates are the rates at which the Japanese government borrows in
<!-- page 101 -->

yen; US Treasury rates are the rates at which the US government borrows in US dollars; and so on. It is usually assumed that there is no chance that a government will default on an obligation denominated in its own currency. Treasury rates are therefore totally risk-free rates in the sense that an investor who buys a Treasury bill or Treasury bond is certain that interest and principal payments will be made as promised.

# LIBOR

LIBOR is short for London Interbank Offered Rate. It is an unsecured short-term borrowing rate between banks. LIBOR rates have traditionally been calculated each business day for 10 currencies and 15 borrowing periods. The borrowing periods range from one day to one year. LIBOR rates are used as reference rates for hundreds of trillions of dollars of transactions throughout the world. One popular derivatives transaction that uses LIBOR as a reference interest rate is an interest rate swap (see Chapter 7). LIBOR rates are published by the British Bankers Association (BBA) at 11:30 a.m. (UK time). The BBA asks a number of different banks to provide quotes estimating the rate of interest at which they could borrow funds just prior to 11:00 a.m. (UK time). The top quarter and bottom quarter of the quotes for each currency/ borrowing-period combination are discarded and the remaining ones are averaged to determine the LIBOR fixings for a day. Typically the banks submitting quotes have a AA credit rating.1 LIBOR is therefore usually considered to be an estimate of the shortterm unsecured borrowing rate for a AA-rated financial institution.

In recent years there have been suggestions that some banks may have manipulated their LIBOR quotes. Two reasons have been suggested for manipulation. One is to make the banks’ borrowing costs seem lower than they actually are, so that they appear healthier. Another is to profit from transactions such as interest rate swaps whose cash flows depend on LIBOR fixings. The underlying problem is that there is not enough interbank borrowing for banks to make accurate estimates of their borrowing rates for all the different currency/borrowing-period combinations that are used. It seems likely that over time the large number of LIBOR quotes that have been provided each day will be replaced by a smaller number of quotes based on actual transactions in a more liquid market.

# The Fed Funds Rate

In the United States, financial institutions are required to maintain a certain amount of cash (known as reserves) with the Federal Reserve. The reserve requirement for a bank at any time depends on its outstanding assets and liabilities. At the end of a day, some financial institutions typically have surplus funds in their accounts with the Federal Reserve while others have requirements for funds. This leads to borrowing and lending overnight. In the United States, the overnight rate is called the federal funds rate.A broker usually matches borrowers and lenders. The weighted average of the rates in brokered transactions (with weights being determined by the size of the transaction) is termed the effective federal funds rate. This overnight rate is monitored by the central bank, which may intervene with its own transactions in an attempt to raise or lower it. Other countries have similar systems to the US. For example, in the UK the average of
<!-- page 102 -->

brokered overnight rates is termed the sterling overnight index average (SONIA) and, in the euro zone, it is termed the euro overnight index average (EONIA).

Both LIBOR and the federal funds rate are unsecured borrowing rates. On average, overnight LIBOR has been about 6 basis points (0.06%) higher than the effective federal funds rate except for the tumultuous period from August 2007 to December 2008. The observed differences between the rates can be attributed to timing effects, the composition of the pool of borrowers in London as compared to New York, and differences between the settlement mechanisms in London and New York.2

# Repo Rates

Unlike LIBOR and federal funds rates, repo rates are secured borrowing rates. In a repo (or repurchase agreement), a financial institution that owns securities agrees to sell the securities for a certain price and buy them back at a later time for a slightly higher price. The financial institution is obtaining a loan and the interest it pays is the difference between the price at which the securities are sold and the price at which they are repurchased. The interest rate is referred to as the repo rate.

If structured carefully, a repo involves very little credit risk. If the borrower does not honor the agreement, the lending company simply keeps the securities. If the lending company does not keep to its side of the agreement, the original owner of the securities keeps the cash provided by the lending company. The most common type of repo is an overnight repo which may be rolled over day to day. However, longer term arrangements, known as term repos, are sometimes used. Because they are secured rates, a repo rate is generally slightly below the corresponding fed funds rate.

# The ‘‘Risk-Free’’ Rate

Derivatives are usually valued by setting up a riskless portfolio and arguing that the return on the portfolio should be the risk-free interest rate. The risk-free interest rate therefore plays a key role in the valuation of derivatives. For most of this book we will refer to the ‘‘risk-free’’ rate without explicitly defining which rate we are referring to. This is because derivatives practitioners use a number of different proxies for the riskfree rate. Traditionally LIBOR has been used as the risk-free rate—even though LIBOR is not risk-free because there is some small chance that a AA-rated financial institution will default on a short-term loan. However, this is changing. In Chapter 9, we will discuss the issues that practitioners currently consider when they choose the ‘‘risk-free’’ rate and some of the theoretical arguments that can be advanced.

# 4.2 MEASURING INTEREST RATES

A statement by a bank that the interest rate on one-year deposits is 10% per annum sounds straightforward and unambiguous. In fact, its precise meaning depends on the way the interest rate is measured.
<!-- page 103 -->

Table 4.1 Effect of the compounding frequency on the value of $100 at the end of 1 year when the interest rate is 10% per annum.

<table><tbody><tr><td>Compounding frequency</td><td>Value of$100 at end ofyear ($)</td></tr><tr><td>Annually (m ¼ 1)</td><td>110.00</td></tr><tr><td>Semiannually (m ¼ 2)</td><td>110.25</td></tr><tr><td>Quarterly (m ¼ 4)</td><td>110.38</td></tr><tr><td>Monthly (m ¼ 12)</td><td>110.47</td></tr><tr><td>Weekly (m ¼ 52)</td><td>110.51</td></tr><tr><td>Daily (m ¼ 365)</td><td>110.52</td></tr></tbody></table>

If the interest rate is measured with annual compounding, the bank’s statement that the interest rate is 10% means that $100 grows to

$$
\S 1 0 0 \times 1 . 1 = \S 1 1 0
$$

at the end of 1 year. When the interest rate is measured with semiannual compounding, it means that 5% is earned every 6 months, with the interest being reinvested. In this case, $100 grows to

$$
\S 1 0 0 \times 1 . 0 5 \times 1 . 0 5 = \S 1 1 0 . 2 5
$$

at the end of $1$ year. When the interest rate is measured with quarterly compounding, the bank’s statement means that 2.5% is earned every 3 months, with the interest being reinvested. The $100 then grows to

$$
\S 1 0 0 \times 1 . 0 2 5 ^ { 4 } = \S 1 1 0 . 3 8
$$

at the end of 1 year. Table 4.1 shows the effect of increasing the compounding frequency further.

The compounding frequency defines the units in which an interest rate is measured. A rate expressed with one compounding frequency can be converted into an equivalent rate with a different compounding frequency. For example, from Table 4.1 we see that 10.25% with annual compounding is equivalent to 10% with semiannual compounding. We can think of the difference between one compounding frequency and another to be analogous to the difference between kilometers and miles. They are two different units of measurement.

To generalize our results, suppose that an amount A is invested for n years at an interest rate of R per annum. If the rate is compounded once per annum, the terminal value of the investment is

$$
A ( 1 + R ) ^ { n }
$$

If the rate is compounded m times per annum, the terminal value of the investment is

$$
A \left( 1   +   { \frac { R } { m } } \right) ^ { m n }\tag{ð4:1Þ}
$$

When m ¼ 1, the rate is sometimes referred to as the equivalent annual interest rate.
<!-- page 104 -->

# Continuous Compounding

The limit as the compounding frequency, $m ,$ tends to infinity is known as continuous compounding.3 With continuous compounding, it can be shown that an amount A invested for n years at rate R grows to

ð4:2Þ

$$
A e ^ { R n }
$$

where e is approximately 2.71828. The exponential function, $e ^ { x } ,$ , is built into most calculators, so the computation of the expression in equation (4.2) presents no problems. In the example in Table 4.1, $A = 1 0 0 , n = 1$ , and $R = 0 . 1$ , so that the value to which A grows with continuous compounding is

$$
1 0 0 e ^ { 0 . 1 } = \mathbb { S } 1 1 0 . 5 2
$$

This is (to two decimal places) the same as the value with daily compounding. For most practical purposes, continuous compounding can be thought of as being equivalent to daily compounding. Compounding a sum of money at a continuously compounded rate R for n years involves multiplying it by $e ^ { R n }$ . Discounting it at a continuously compounded rate R for n years involves multiplying by $e ^ { - R n }$ .

In this book, interest rates will be measured with continuous compounding except where stated otherwise. Readers used to working with interest rates that are measured with annual, semiannual, or some other compounding frequency may find this a little strange at first. However, continuously compounded interest rates are used to such a great extent in pricing derivatives that it makes sense to get used to working with them now.

Suppose that $R _ { c }$ is a rate of interest with continuous compounding and $R _ { m }$ is the equivalent rate with compounding m times per annum. From the results in equations (4.1) and (4.2), we have

$$
A e ^ { R _ { c } n } = A \left( 1 + \frac { R _ { m } } { m } \right) ^ { m n }
$$

or

$$
e ^ { R _ { c } } = \left( 1 + \frac { R _ { m } } { m } \right) ^ { m }
$$

This means that

$$
R _ { c } = m \ln \left( 1 + \frac { R _ { m } } { m } \right)\tag{ð4:3Þ}
$$

and

$$
R _ { m } = m ( e ^ { R _ { c } / m } - 1 )\tag{4:4Þ}
$$

These equations can be used to convert a rate with a compounding frequency of m times per annum to a continuously compounded rate and vice versa. The natural logarithm function ln $x ,$ which is built into most calculators, is the inverse of the exponential function, so that, if $y = \ln x ,$ then $x = e ^ { y }$ .

# Example 4.1

Consider an interest rate that is quoted as 10% per annum with semiannual compounding. From equation (4.3) with $m = 2$ and $R _ { m } = 0 . 1$ , the equivalent rate
<!-- page 105 -->

with continuous compounding is

$$
2\ln\left(1+\frac{0.1}{2}\right)=0.09758
$$

or 9.758% per annum.

# Example 4.2

Suppose that a lender quotes the interest rate on loans as $8 \%$ per annum with continuous compounding, and that interest is actually paid quarterly. From equation (4.4) with $m = 4$ and $R _ { c } = 0 . 0 8$ , the equivalent rate with quarterly compounding is

$$
4 \times ( e ^ { 0 . 0 8 / 4 } - 1 ) = 0 . 0 8 0 8
$$

or 8.08% per annum. This means that on a $1,000 loan, interest payments of $20.20 would be required each quarter.

# 4.3 ZERO RATES

The n-year zero-coupon interest rate is the rate of interest earned on an investment that starts today and lasts for n years. All the interest and principal is realized at the end of n years. There are no intermediate payments. The n-year zero-coupon interest rate is sometimes also referred to as the n-year spot rate, the n-year zero rate, or just the n-year zero. Suppose a 5-year zero rate with continuous compounding is quoted as 5% per annum. This means that $100, if invested for 5 years, grows to

$$
1 0 0 \times e ^ { 0 . 0 5 \times 5 } = 1 2 8 . 4 0
$$

Most of the interest rates we observe directly in the market are not pure zero rates. Consider a $5 -$ year government bond that provides a $6 \%$ coupon. The price of this bond does not by itself determine the 5-year Treasury zero rate because some of the return on the bond is realized in the form of coupons prior to the end of year 5. Later in this chapter we will discuss how we can determine Treasury zero rates from the market prices of coupon-bearing bonds.

# 4.4 BOND PRICING

Most bonds pay coupons to the holder periodically. The bond’s principal (which is also known as its par value or face value) is paid at the end of its life. The theoretical price of a bond can be calculated as the present value of all the cash flows that will be received by the owner of the bond. Sometimes bond traders use the same discount rate for all the cash flows underlying a bond, but a more accurate approach is to use a different zero rate for each cash flow.

To illustrate this, consider the situation where Treasury zero rates, measured with continuous compounding, are as in Table 4.2. (We explain later how these can be calculated.) Suppose that a 2-year Treasury bond with a principal of $100 provides coupons at the rate of 6% per annum semiannually. To calculate the present value of the first coupon of $3, we discount it at 5.0% for 6 months; to calculate the present
<!-- page 106 -->

Table 4.2 Treasury zero rates.

<table><tbody><tr><td>Maturity (years)</td><td>Zero rate (%) (continuously compounded)</td></tr><tr><td>0.5</td><td>5.0</td></tr><tr><td>1.0</td><td>5.8</td></tr><tr><td>1.5</td><td>6.4</td></tr><tr><td>2.0</td><td>6.8</td></tr></tbody></table>

value of the second coupon of $\mathbb { S } 3 ,$ we discount it at 5.8% for 1 year; and so on. Therefore, the theoretical price of the bond is

$$
3e^{-0.05 \times 0.5} + 3e^{-0.058 \times 1.0} + 3e^{-0.064 \times 1.5} + 103e^{-0.068 \times 2.0} = 98.39
$$

or $98.39.

# Bond Yield

A bond’s yield is the single discount rate that, when applied to all cash flows, gives a bond price equal to its market price. Suppose that the theoretical price of the bond we have been considering, $98.39, is also its market value (i.e., the market’s price of the bond is in exact agreement with the data in Table 4.2). If y is the yield on the bond, expressed with continuous compounding, it must be true that

$$
3e^{-y \times 0.5} + 3e^{-y \times 1.0} + 3e^{-y \times 1.5} + 103e^{-y \times 2.0} = 98.39
$$

This equation can be solved using an iterative (‘‘trial and error’’) procedure to give $y = 6 . 7 6 \%$ .4

# Par Yield

The par yield for a certain bond maturity is the coupon rate that causes the bond price to equal its par value. (The par value is the same as the principal value.) Usually the bond is assumed to provide semiannual coupons. Suppose that the coupon on a 2-year bond in our example is $c$ per annum (or ${ \frac { 1 } { 2 } } c$ per 6 months). Using the zero rates in Table 4.2, the value of the bond is equal to its par value of 100 when

$$
\frac{c}{2}e^{-0.05 \times 0.5} + \frac{c}{2}e^{-0.058 \times 1.0} + \frac{c}{2}e^{-0.064 \times 1.5} + \left(100 + \frac{c}{2}\right)e^{-0.068 \times 2.0} = 100
$$

This equation can be solved in a straightforward way to give $c = 6 . 8 7$ . The 2-year par yield is therefore 6.87% per annum. This has semiannual compounding because payments are assumed to be made every 6 months. With continuous compounding, the rate is 6.75% per annum.

More generally, if d is the present value of $1 received at the maturity of the bond, A is the value of an annuity that pays one dollar on each coupon payment date, and m
<!-- page 107 -->

is the number of coupon payments per year, then the par yield c must satisfy

$$
1 0 0 = A \cfrac { c } { m } + 1 0 0 d .
$$

so that

$$
c = { \frac { ( 1 0 0 - 1 0 0 d ) m } { A } }
$$

In our example, 1 $m = 2,   d = e^{-0.068 \times 2} = 0.87284,$ , and

$$
A = e^{-0.05 \times 0.5} + e^{-0.058 \times 1.0} + e^{-0.064 \times 1.5} + e^{-0.068 \times 2.0} = 3.70027
$$

The formula confirms that the par yield is 6.87% per annum.

# 4.5 DETERMINING TREASURY ZERO RATES

One way of determining Treasury zero rates such as those in Table 4.2 is to observe the yields on ‘‘strips.’’ These are zero-coupon bonds that are synthetically created by traders when they sell coupons on a Treasury bond separately from the principal.

Another way to determine Treasury zero rates is from Treasury bills and couponbearing bonds. The most popular approach is known as the bootstrap method. To illustrate the nature of the method, consider the data in Table 4.3 on the prices of five bonds. Because the first three bonds pay no coupons, the zero rates corresponding to the maturities of these bonds can easily be calculated. The 3-month bond has the effect of turning an investment of 97.5 into 100 in 3 months. The continuously compounded 3-month rate R is therefore given by solving

$$
1 0 0 = 9 7 . 5 e ^ { R \times 0 . 2 5 }
$$

It is $1 0 . 1 2 7 \%$ per annum. The 6-month continuously compounded rate is similarly given by solving

$$
1 0 0 = 9 4 . 9 e ^ { R \times 0 . 5 }
$$

It is 10.469% per annum. Similarly, the 1-year rate with continuous compounding is given by solving

$$
1 0 0 = 9 0 e ^ { R \times 1 . 0 }
$$

It is 10.536% per annum.

Table 4.3 Data for bootstrap method.

<table><tr><td>Bond principal ($)</td><td>Time to maturity $( y e a r s )$</td><td>Annualcoupon ($)</td><td>Bond price ($)</td></tr><tr><td>100</td><td>0.25</td><td>0</td><td>97.5</td></tr><tr><td>100</td><td>0.50</td><td>0</td><td>94.9</td></tr><tr><td>100</td><td>1.00</td><td>0</td><td>90.0</td></tr><tr><td>100</td><td>1.50</td><td>8</td><td>96.0</td></tr><tr><td>100</td><td>2.00</td><td>12</td><td>101.6</td></tr></table>

\* Half the stated coupon is assumed to be paid every 6 months.
<!-- page 108 -->

The fourth bond lasts 1.5 years. The payments are as follows:

6 months: $4

1 year: $4

1.5 years: $104.

From our earlier calculations, we know that the discount rate for the payment at the end of 6 months is 10.469% and that the discount rate for the payment at the end of 1 year is 10.536%. We also know that the bond’s price, $96, must equal the present value of all the payments received by the bondholder. Suppose the 1.5-year zero rate is denoted by R. It follows that

$$
4e^{-0.10469 \times 0.5} + 4e^{-0.10536 \times 1.0} + 104e^{-R \times 1.5} = 96
$$

This reduces to

$$
e ^ { - 1 . 5 R } = 0 . 8 5 1 9 6
$$

or

$$
R = - \frac{\ln(0.85196)}{1.5} = 0.10681
$$

The 1.5-year zero rate is therefore 10.681%. This is the only zero rate that is consistent with the 6-month rate, 1-year rate, and the data in Table 4.3.

The 2-year zero rate can be calculated similarly from the 6-month, 1-year, and 1.5-year zero rates, and the information on the last bond in Table 4.3. If R is the 2-year zero rate, then

$$
6e^{-0.10469 \times 0.5} + 6e^{-0.10536 \times 1.0} + 6e^{-0.10681 \times 1.5} + 106e^{-R \times 2.0} = 101.6
$$

This gives $R = 0 . 1 0 8 0 8 , \mathrm { o r } 1 0 . 8 0 8 \% .$ .

The rates we have calculated are summarized in Table 4.4. A chart showing the zero rate as a function of maturity is known as the zero curve. A common assumption is that the zero curve is linear between the points determined using the bootstrap method. (This means that the 1.25-year zero rate is $0.5 \times 10.536 + 0.5 \times 10.681 = 10.6085\%$ in our example.) It is also usually assumed that the zero curve is horizontal prior to the first point and horizontal beyond the last point. Figure 4.1 shows the zero curve for our data using these assumptions. By using longer maturity bonds, the zero curve would be more accurately determined beyond 2 years.

In practice, we do not usually have bonds with maturities equal to exactly 1.5 years, 2 years, 2.5 years, and so on. The approach often used by analysts is to interpolate

Table 4.4 Continuously compounded zero rates determined from data in Table 4.3.

<table><tbody><tr><td>Maturity</td><td>Zero rate (%)</td></tr><tr><td>(years)</td><td>(continuously compounded)</td></tr><tr><td>0.25</td><td>10.127</td></tr><tr><td>0.50</td><td>10.469</td></tr><tr><td>1.00</td><td>10.536</td></tr><tr><td>1.50</td><td>10.681</td></tr><tr><td>2.00</td><td>10.808</td></tr></tbody></table>
<!-- page 109 -->

Figure 4.1 Zero rates given by the bootstrap method.

![](../images/644d5f7214662db5725b5fc488a1035b55986414fdf24cf2ac08c444fbf611c1.png)

between the bond price data before it is used to calculate the zero curve. For example, if it is known that a 2.3-year bond with a coupon of $6 \%$ sells for 98 and a 2.7-year bond with a coupon of 6.5% sells for 99, it might be assumed that a 2.5-year bond with a coupon of 6.25% would sell for 98.5.

# 4.6 FORWARD RATES

Forward interest rates are the future rates of interest implied by current zero rates for periods of time in the future. To illustrate how they are calculated, we suppose that zero rates are as shown in the second column of Table 4.5. The rates are assumed to be continuously compounded. Thus, the $3 \%$ per annum rate for 1 year means that, in return for an investment of $100 today, an amount $1 0 0 e ^ { 0 . 0 3 \times 1 } = \check { \mathtt { S } } \check { 1 } 0 3 . 0 5$ is received in 1 year; the $4 \%$ per annum rate for 2 years means that, in return for an investment of $100 today, an amount $1 0 0 e ^ { 0 . 0 4 \times 2 } = \mathring { \mathtt { S } 1 } 0 8 . 3 3$ is received in 2 years; and so on.

The forward interest rate in Table 4.5 for year 2 is 5% per annum. This is the rate of interest that is implied by the zero rates for the period of time between the end of the first year and the end of the second year. It can be calculated from the 1-year zero interest rate of 3% per annum and the 2-year zero interest rate of 4% per annum. It is the rate of interest for year 2 that, when combined with 3% per annum for year 1, gives $4 \%$ overall for the 2 years. To show that the correct answer is 5% per annum, suppose that $100 is invested. A rate of 3% for the first year and 5% for the second year gives

$$
1 0 0 e ^ { 0 . 0 3 \times 1 } e ^ { 0 . 0 5 \times 1 } = \mathbb { S } 1 0 8 . 3 3
$$

at the end of the second year. A rate of $4 \%$ per annum for 2 years gives

$$
1 0 0 e ^ { 0 . 0 4 \times 2 }
$$

which is also $108.33. This example illustrates the general result that when interest rates are continuously compounded and rates in successive time periods are combined, the overall equivalent rate is simply the average rate during the whole period. In our example, 3% for the first year and 5% for the second year average to 4% over
<!-- page 110 -->

the 2 years. The result is only approximately true when the rates are not continuously compounded.

The forward rate for year 3 is the rate of interest that is implied by a $. 4 \%$ per annum 2-year zero rate and a 4.6% per annum 3-year zero rate. It is 5.8% per annum. The reason is that an investment for 2 years at 4% per annum combined with an investment for one year at 5.8% per annum gives an overall average return for the three years of $4 . 6 \%$ per annum. The other forward rates can be calculated similarly and are shown in the third column of the table. In general, if $R _ { 1 }$ and $R _ { 2 }$ are the zero rates for maturities $T _ { 1 }$ and $T _ { 2 } ,$ , respectively, and $R _ { F }$ is the forward interest rate for the period of time between $T _ { 1 }$ and $T _ { 2 } ,$ then

$$
R _ { F } = \frac { R _ { 2 } T _ { 2 } - R _ { 1 } T _ { 1 } } { T _ { 2 } - T _ { 1 } }\tag{ð4:5Þ}
$$

To illustrate this formula, consider the calculation of the year-4 forward rate from the data in Table 4.5: $T_{1}=3,\;T_{2}=4,\;R_{1}=0.046$ , and $R _ { 2 } = 0 . 0 5$ , and the formula gives $R _ { F } = 0 . 0 6 2 .$ .

Equation (4.5) can be written as

$$
R _ { F } = R _ { 2 } + ( R _ { 2 } - R _ { 1 } ) \frac { T _ { 1 } } { T _ { 2 } - T _ { 1 } }\tag{ð4:6Þ}
$$

This shows that, if the zero curve is upward sloping between $T _ { 1 }$ and $T _ { 2 }$ so that $R _ { 2 } > R _ { 1 } ,$ then $R _ { F } > R _ { 2 }$ (i.e., the forward rate for a period of time ending at $T _ { 2 }$ is greater than the $T _ { 2 }$ zero rate). Similarly, if the zero curve is downward sloping with $R _ { 2 } < R _ { 1 } ,$ , then $R _ { F } < R _ { 2 }$ (i.e., the forward rate is less than the $T _ { 2 }$ zero rate). Taking limits as $T _ { 2 }$ approaches $T _ { 1 }$ in equation (4.6) and letting the common value of the two be T, we obtain

$$
R _ { F } = R + T { \frac { \partial R } { \partial T } }
$$

where R is the zero rate for a maturity of $T .$ The value of $R _ { F }$ obtained in this way is known as the instantaneous forward rate for a maturity of T. This is the forward rate that is applicable to a very short future time period that begins at time T. Define $P ( 0 , T )$ as the price of a zero-coupon bond maturing at time T. Because $P ( 0 , T ) = e ^ { - R T }$ , the

Table 4.5 Calculation of forward rates.

<table><tbody><tr><td>Year ðnÞ</td><td>Zero rate for an n-year investment (% per annum)</td><td>Forward rate for nth year (% per annum)</td></tr><tr><td>1</td><td>3.0</td><td></td></tr><tr><td>2</td><td>4.0</td><td>5.0</td></tr><tr><td>3</td><td>4.6</td><td>5.8</td></tr><tr><td>4</td><td>5.0</td><td>6.2</td></tr><tr><td>5</td><td>5.3</td><td>6.5</td></tr></tbody></table>
<!-- page 111 -->

equation for the instantaneous forward rate can also be written as

$$
R _ { F } = - \frac { \partial } { \partial T } \mathrm { l n } \: P ( 0 , T )
$$

If a large financial institution can borrow or lend at the rates in Table 4.5, it can lock in the forward rates. For example, it can borrow $100 at 3% for 1 year and invest the money at 4% for 2 years, the result is a cash outflow of $100e^{0.03 \times 1} = \bar{\mathbb{S}}103.05$ at the end of year 1 and an inflow of $100e^{0.04 \times 2} = 5108.33  a$ at the end of year 2. Since $108.33 =$ $1 0 \dot { 3 } . 0 5 e ^ { 0 . 0 5 }$ , a return equal to the forward rate (5%) is earned on $103.05 during the second year. Alternatively, it can borrow $100 for four years at 5% and invest it for three years at 4.6%. The result is a cash inflow of $1 0 0 e ^ { 0 . 0 4 6 \times 3 } = \S 1 1 4 . 8 0$ at the end of the third year and a cash outflow of $1 0 0 e ^ { 0 . 0 5 \times 4 } = \mathbb { S } 1 2 2 . 1 4$ at the end of the fourth year. Since $\tilde{1}22.14 = 114.80e^{0.062}$ , money is being borrowed for the fourth year at the forward rate of 6.2%.

If a large investor thinks that rates in the future will be different from today’s forward rates, there are many trading strategies that the investor will find attractive (see Business Snapshot 4.1). One of these involves entering into a contract known as a forward rate agreement. We will now discuss how this contract works and how it is valued.

# 4.7 FORWARD RATE AGREEMENTS

A forward rate agreement (FRA) is an over-the-counter transaction designed to fix the interest rate that will apply to either borrowing or lending a certain principal during a specified future period of time. The usual assumption underlying the contract is that the borrowing or lending would normally be done at LIBOR.

If the agreed fixed rate is greater than the actual LIBOR rate for the period, the borrower pays the lender the difference between the two applied to the principal. If the reverse is true, the lender pays the borrower the difference applied to the principal. Because interest is paid in arrears, the payment of the interest rate differential is due at the end of the specified period of time. Usually, however, the present value of the payment is made at the beginning of the specified period, as illustrated in Example 4.3.

# Example 4.3

Suppose that a company enters into an FRA that is designed to ensure it will receive a fixed rate of 4% on a principal of $100 million for a 3-month period starting in 3 years. The FRA is an exchange where LIBOR is paid and 4% is received for the 3-month period. If 3-month LIBOR proves to be 4.5% for the 3-month period, the cash flow to the lender will be

$$
{ 1 0 0 , } 0 0 0 { , } 0 0 0 \times ( 0 . 0 4 - 0 . 0 4 5 ) \times 0 . 2 5 = - \mathtt { S } { 1 2 5 , } 0 0 0
$$

at the 3.25-year point. This is equivalent to a cash flow of

$$
-\frac{125,000}{1+0.045\times0.25}=-5123,609
$$

at the 3-year point. The cash flow to the party on the opposite side of the trans-
<!-- page 112 -->

# Business Snapshot 4.1 Orange County’s Yield Curve Plays

Suppose a large investor can borrow or lend at the rates given in Table 4.5 and thinks that 1-year interest rates will not change much over the next 5 years. The investor can borrow 1-year funds and invest for 5-years. The 1-year borrowings can be rolled over for further 1-year periods at the end of the first, second, third, and fourth years. If interest rates do stay about the same, this strategy will yield a profit of about 2.3% per year, because interest will be received at 5.3% and paid at 3%. This type of trading strategy is known as a yield curve play. The investor is speculating that rates in the future will be quite different from the forward rates observed in the market today. (In our example, forward rates observed in the market today for future 1-year periods are 5%, 5.8%, 6.2%, and 6.5%.)

Robert Citron, the Treasurer at Orange County, used yield curve plays similar to the one we have just described very successfully in 1992 and 1993. The profit from Mr. Citron’s trades became an important contributor to Orange County’s budget and he was re-elected. (No one listened to his opponent in the election, who said his trading strategy was too risky.)

In 1994 Mr. Citron expanded his yield curve plays. He invested heavily in inverse floaters. These pay a rate of interest equal to a fixed rate of interest minus a floating rate. He also leveraged his position by borrowing in the repo market. If short-term interest rates had remained the same or declined he would have continued to do well. As it happened, interest rates rose sharply during 1994. On December 1, 1994, Orange County announced that its investment portfolio had lost $1.5 billion and several days later it filed for bankruptcy protection.

action will be þ$125,000 at the 3.25-year point or þ$123,609 at the 3-year point. (All interest rates in this example are expressed with quarterly compounding.)

Consider an FRA where company X is agreeing to lend money to company Y for the period of time between $T _ { 1 }$ and $T _ { 2 } .$ . Define:

$R _ { K } \colon$ The fixed rate of interest agreed to in the FRA

$R _ { F } \colon$ The forward LIBOR interest rate for the period between times $T _ { 1 }$ and $T _ { 2 } ,$ calculated today5

$R _ { M } \colon$ : The actual LIBOR interest rate observed in the market at time $T _ { 1 }$ for the period between times $T _ { 1 }$ and $T _ { 2 }$

L: The principal underlying the contract.

We will depart from our usual assumption of continuous compounding and assume that the rates $R _ { K } , ~ R _ { F } ,$ , and $R _ { M }$ are all measured with a compounding frequency reflecting the length of the period to which they apply. This means that if $T _ { 2 } - T _ { 1 } = 0 . 5 ,$ , they are expressed with semiannual compounding; if $T _ { 2 } - T _ { 1 } = 0 . 2 5 ,$ , they are expressed with quarterly compounding; and so on. (This assumption corresponds to the usual market practice for FRAs.)

Normally company X would earn $R _ { M }$ from the LIBOR loan. The FRA means that it will earn $R _ { K }$ . The extra interest rate (which may be negative) that it earns as a result of
<!-- page 113 -->

entering into the FRA is $R _ { K } - R _ { M }$ . The interest rate is set at time $T _ { 1 }$ and paid at time $T _ { 2 } .$ . The extra interest rate therefore leads to a cash flow to company X at time $T _ { 2 }$ of

$$
L ( R _ { K } - R _ { M } ) ( T _ { 2 } - T _ { 1 } )\tag{4:7Þ}
$$

Similarly there is a cash flow to company Y at time $T _ { 2 }$ of

$$
L ( R _ { M } - R _ { K } ) ( T _ { 2 } - T _ { 1 } )\tag{4:8Þ}
$$

From equations (4.7) and (4.8), we see that there is another interpretation of the FRA. It is an agreement where company X will receive interest on the principal between $T _ { 1 }$ and $T _ { 2 }$ at the fixed rate of $R _ { K }$ and pay interest at the realized LIBOR rate of $R _ { M } .$ Company Y will pay interest on the principal between $T _ { 1 }$ and $T _ { 2 }$ at the fixed rate of $R _ { K }$ and receive interest at $R _ { M } .$ . This interpretation of an FRA will be important when we consider interest rate swaps in Chapter 7.

As mentioned, FRAs are usually settled at time $T _ { 1 }$ rather than $T _ { 2 } .$ . The payoff must then be discounted from time $T _ { 2 }$ to $T _ { 1 }$ . For company $\mathbf { X } ,$ the payoff at time $T _ { 1 }$ is

$$
\frac { L ( R _ { K } - R _ { M } ) ( T _ { 2 } - T _ { 1 } ) } { 1 + R _ { M } ( T _ { 2 } - T _ { 1 } ) }
$$

and, for company Y, the payoff at time $T _ { 1 }$ is

$$
\frac { L ( R _ { M } - R _ { K } ) ( T _ { 2 } - T _ { 1 } ) } { 1 + R _ { M } ( T _ { 2 } - T _ { 1 } ) }
$$

# Valuation

An FRA is worth zero when the fixed rate $R _ { K }$ equals the forward rate ${ R _ { F ^ { \cdot } } } ^ { 6 }$ When it is first entered into $R _ { K }$ is set equal to the current value of $R _ { F } ,$ , so that the value of the contract to each side is zero.7 As time passes, interest rates change, so that the value is no longer zero.

The market value of a derivative at a particular time is referred to as its mark-to-market, or MTM, value. To calculate the MTM value of an FRA where the fixed rate of interest is being received, we imagine a portfolio consisting of two FRAs. The first FRA states that $R _ { K }$ will be received on a principal of L between times $T _ { 1 }$ and $T _ { 2 }$ . The second FRA states that $R _ { F }$ will be paid on a principal of $\tau$ between times $T _ { 1 }$ and $T _ { 2 }$ . The payoff from the first FRA at time $T _ { 2 }$ is $L ( R _ { K } - R _ { M } ) ( T _ { 2 } - T _ { 1 } )$ and the payoff from the second FRA at time $T _ { 2 }$ is $L ( R _ { M } - R _ { F } ) ( T _ { 2 } - T _ { 1 } )$ . The total payoff is $L ( R _ { K } - R _ { F } ) ( T _ { 2 } - T _ { 1 } )$ and is
<!-- page 114 -->

known for certain today. The portfolio is therefore a risk-free investment and its value today is the payoff at time $T _ { 2 }$ discounted at the risk-free rate or

$$
L ( R _ { K } - R _ { F } ) ( T _ { 2 } - T _ { 1 } ) e ^ { - R _ { 2 } T _ { 2 } }
$$

where $R _ { 2 }$ is the continously compounded riskless zero rate for a maturity $T _ { 2 } . ^ { \mathrm { ~ 8 ~ } }$ Because the value of the second FRA, where $R _ { F }$ is paid, is zero, the value of the first FRA, where $R _ { K }$ is received, must be

$$
V _ { \mathrm { F R A } } = L ( R _ { K } - R _ { F } ) ( T _ { 2 } - T _ { 1 } ) e ^ { - R _ { 2 } T _ { 2 } }\tag{ð4:9Þ}
$$

Similarly, the value of an FRA where $R _ { K }$ is paid is

$$
V _ { \mathrm { F R A } } = L ( R _ { F } - R _ { K } ) ( T _ { 2 } - T _ { 1 } ) e ^ { - R _ { 2 } T _ { 2 } }\tag{ð4:10Þ}
$$

By comparing equations (4.7) and (4.9), or equations (4.8) and (4.10), we see that an FRA can be valued if we:

1. Calculate the payoff on the assumption that forward rates are realized (that is, on the assumption that $R _ { M } = R _ { F } )$ .

2. Discount this payoff at the risk-free rate.

We will use this result when we value swaps (which are porfolios of FRAs) in Chapter 7.

# Example 4.4

Suppose that the forward LIBOR rate for the period between time 1.5 years and time 2 years in the future is 5% (with semiannual compounding) and that some time ago a company entered into an FRA where it will receive 5.8% (with semi-annual compounding) and pay LIBOR on a principal of $100 million for the period. The 2-year risk-free rate is 4% (with continuous compounding). From equation (4.9), the value of the FRA is

$$
^ { 1 0 0 , 0 0 0 , 0 0 0 } \times ( 0 . 0 5 8 - 0 . 0 5 0 ) \times 0 . 5 e ^ { - 0 . 0 4 \times 2 } = \mathtt { S } 3 6 9 \mathtt { , } 2 0 0
$$

# 4.8 DURATION

The duration of a bond, as its name implies, is a measure of how long on average the holder of the bond has to wait before receiving cash payments. A zero-coupon bond that lasts n years has a duration of $n$ years. However, a coupon-bearing bond lasting n years has a duration of less than n years, because the holder receives some of the cash payments prior to year n.

Suppose that a bond provides the holder with cash flows $c _ { i }$ at time $t_{i} \; (1 \leqslant i \leqslant n)$ . The bond price B and bond yield y (continuously compounded) are related by

$$
B = \sum _ { i = 1 } ^ { n } c _ { i } e ^ { - y t _ { i } }\tag{ð4:11Þ}
$$
<!-- page 115 -->

The duration of the bond, D, is defined as

$$
D = \frac { \sum _ { i = 1 } ^ { n } t _ { i } c _ { i } e ^ { - y t _ { i } } } { B }\tag{ð4:12Þ}
$$

This can be written

$$
D = \sum _ { i = 1 } ^ { n } t _ { i } \biggl [ \frac { c _ { i } e ^ { - y t _ { i } } } { B } \biggr ]
$$

The term in square brackets is the ratio of the present value of the cash flow at time $t _ { i }$ to the bond price. The bond price is the present value of all payments. The duration is therefore a weighted average of the times when payments are made, with the weight applied to time $t _ { i }$ being equal to the proportion of the bond’s total present value provided by the cash flow at time $t _ { i } .$ The sum of the weights is 1.0. Note that, for the purposes of the definition of duration, all discounting is done at the bond yield rate of interest, $y .$ (We do not use a different zero rate for each cash flow in the way described in Section 4.4.)

When a small change $\Delta y$ in the yield is considered, it is approximately true that

$$
\Delta B =   \frac { d B } { d y }   \Delta y\tag{ð4:13Þ}
$$

From equation (4.11), this becomes

$$
\Delta B = - \Delta y \sum _ { i = 1 } ^ { n } c _ { i } t _ { i } e ^ { - y t _ { i } }\tag{ð4:14Þ}
$$

(Note that there is a negative relationship between B and y. When bond yields increase, bond prices decrease. When bond yields decrease, bond prices increase.) From equations (4.12) and (4.14), the key duration relationship is obtained:

$$
\Delta B = - B D   \Delta y\tag{ð4:15Þ}
$$

This can be written

$$
\frac { \Delta B } { B }   = - D   \Delta y\tag{ð4:16Þ}
$$

Equation (4.16) is an approximate relationship between percentage changes in a bond price and changes in its yield. It is easy to use and is the reason why duration, first suggested by Frederick Macaulay in 1938, has become such a popular measure.

Consider a 3-year 10% coupon bond with a face value of $100. Suppose that the yield on the bond is 12% per annum with continuous compounding. This means that $y = 0 . 1 2 .$ . Coupon payments of $5 are made every 6 months. Table 4.6 shows the calculations necessary to determine the bond’s duration. The present values of the bond’s cash flows, using the yield as the discount rate, are shown in column $3 ( \mathbf { e . g . } ,$ , the present value of the first cash flow is $5e^{-0.12 \times 0.5} = 4.709)$ . The sum of the numbers in column 3 gives the bond’s price as 94.213. The weights are calculated by dividing the numbers in column 3 by 94.213. The sum of the numbers in column $5$ gives the duration as 2.653 years.

DV01 is the price change from a 1-basis-point increase in all rates. Gamma is the change in DV01 from a 1-basis-point increase in all rates. The following example investigates the accuracy of the duration relationship in equation (4.15).
<!-- page 116 -->

Table 4.6 Calculation of duration.

<table><tbody><tr><td rowspan="2">Time (years)</td><td rowspan="2">Cashflow ($)</td><td rowspan="2">Present value</td><td rowspan="2">Weight</td><td rowspan="2">Timeweight</td></tr><tr></tr><tr><td>0.5</td><td>5</td><td>4.709</td><td>0.050</td><td>0.025</td></tr><tr><td>1.0</td><td>5</td><td>4.435</td><td>0.047</td><td>0.047</td></tr><tr><td>1.5</td><td>5</td><td>4.176</td><td>0.044</td><td>0.066</td></tr><tr><td>2.0</td><td>5</td><td>3.933</td><td>0.042</td><td>0.083</td></tr><tr><td>2.5</td><td>5</td><td>3.704</td><td>0.039</td><td>0.098</td></tr><tr><td>3.0</td><td>105</td><td>73.256</td><td>0.778</td><td>2.333</td></tr><tr><td>Total:</td><td>130</td><td>94.213</td><td>1.000</td><td>2.653</td></tr></tbody></table>

# Example 4.5

For the bond in Table 4.6, the bond price, B, is 94.213 and the duration, D, is 2.653, so that equation (4.15) gives

$$
\Delta B = - 9 4 . 2 1 3 \times 2 . 6 5 3 \times \Delta y
$$

or

$$
\Delta B = - 2 4 9 . 9 5 \times \Delta y
$$

When the yield on the bond increases by 10 basis points $( = 0.1\% ) ,   \Delta y = + 0.001$ . The duration relationship predicts that $\Delta B = - 2 4 9 . 9 5 \times 0 . 0 0 1 = - 0 . 2 5 0 ,$ so that the bond price goes down to $94.213 - 0.250 = 93.963$ . How accurate is this? Valuing the bond in terms of its yield in the usual way, we find that, when the bond yield increases by 10 basis points to 12.1%, the bond price is

$$
\begin{aligned}5e^{-0.121 \times 0.5} + 5e^{-0.121 \times 1.0} + 5e^{-0.121 \times 1.5} &+ 5e^{-0.121 \times 2.0} \\&+ 5e^{-0.121 \times 2.5} + 105e^{-0.121 \times 3.0} = 93.963\end{aligned}
$$

which is (to three decimal places) the same as that predicted by the duration relationship.

# Modified Duration

The preceding analysis is based on the assumption that y is expressed with continuous compounding. If y is expressed with annual compounding, it can be shown that the approximate relationship in equation (4.15) becomes

$$
\Delta B = - \frac { B D   \Delta y } { 1 + y }
$$

More generally, if y is expressed with a compounding frequency of m times per year, then

$$
\Delta B = - \frac { B D   \Delta y } { 1 + y / m }
$$
<!-- page 117 -->

A variable $D ^ { * } ,$ , defined by

$$
\boldsymbol { D } ^ { * } = \frac { \boldsymbol { D } } { 1 + y / m }
$$

is sometimes referred to as the bond’s modified duration. It allows the duration relationship to be simplified to

y ð4:17Þ

$$
\Delta \boldsymbol{B} = - \boldsymbol{B} \boldsymbol{D}^* \Delta y
$$

when y is expressed with a compounding frequency of m times per year. The following example investigates the accuracy of the modified duration relationship.

# Example 4.6

The bond in Table 4.6 has a price of 94.213 and a duration of 2.653. The yield, expressed with semiannual compounding is 12.3673%. The modified duration, $D ^ { * } ,$ , is given by

$$
D^{*} = \frac{2.653}{1 + 0.123673/2} = 2.499
$$

From equation (4.17),

$$
\Delta B = - 9 4 . 2 1 3 \times 2 . 4 9 8 5 \times \Delta y
$$

or

$$
\Delta B = - 2 3 5 . 3 9 \times \Delta y
$$

When the yield (semiannually compounded) increases by 10 basis points $( = 0 . 1 \% ) ,$ , we have $\Delta y = + 0 . 0 0 1$ . The duration relationship predicts that we expect $\Delta B \; \mathrm { t }$ o be $-235.39 \times \dot{0}.001 = -0.235,$ , so that the bond price goes down to $94.\dot{2}13 - 0.235 =$ 93:978. How accurate is this? An exact calculation similar to that in the previous example shows that, when the bond yield (semiannually compounded) increases by 10 basis points to 12.4673%, the bond price becomes 93.978. This shows that the modified duration calculation gives good accuracy for small yield changes.

Another term that is sometimes used is dollar duration. This is the product of modified duration and bond price, so that $\Delta B = - D _ { \mathbb { S } } \Delta y$ , where $D _ { \mathfrak { S } }$ is dollar duration.

# Bond Portfolios

The duration, D, of a bond portfolio can be defined as a weighted average of the durations of the individual bonds in the portfolio, with the weights being proportional to the bond prices. Equations (4.15) to (4.17) then apply, with B being defined as the value of the bond portfolio. They estimate the change in the value of the bond portfolio for a small change $\Delta y$ in the yields of all the bonds.

It is important to realize that, when duration is used for bond portfolios, there is an implicit assumption that the yields of all bonds will change by approximately the same amount. When the bonds have widely differing maturities, this happens only when there is a parallel shift in the zero-coupon yield curve. We should therefore interpret equations (4.15) to (4.17) as providing estimates of the impact on the price of a bond portfolio of a small parallel shift, ∆y, in the zero curve.

By choosing a portfolio so that the duration of assets equals the duration of liabilities (i.e., the net duration is zero), a financial institution eliminates its exposure to small parallel shifts in the yield curve. But it is still exposed to shifts that are either large or nonparallel.
<!-- page 118 -->

# 4.9 CONVEXITY

The duration relationship applies only to small changes in yields. This is illustrated in Figure 4.2, which shows the relationship between the percentage change in value and change in yield for two bond portfolios having the same duration. The gradients of the two curves are the same at the origin. This means that both bond portfolios change in value by the same percentage for small yield changes and is consistent with equation (4.16). For large yield changes, the portfolios behave differently. Portfolio X has more curvature in its relationship with yields than portfolio Y. A factor known as convexity measures this curvature and can be used to improve the relationship in equation (4.16).

A measure of convexity is

$$
C = \frac { 1 } { B } \frac { d ^ { 2 } B } { d y ^ { 2 } } = \frac { \sum _ { i = 1 } ^ { n } c _ { i } t _ { i } ^ { 2 } e ^ { - y t _ { i } } } { B }
$$

From Taylor series expansions, we obtain a more accurate expression than equation (4.13), given by

$$
\begin{aligned} &\Delta B = \frac{dB}{dy} \Delta y + \frac{1}{2} \frac{d^2 B}{dy^2} \Delta y^2\\ &\\ &\frac{\Delta B}{B} = -D \Delta y + \frac{1}{2} C (\Delta y)^2\\ \end{aligned}\tag{ð4:18Þ}
$$

This leads to

For a portfolio with a particular duration, the convexity of a bond portfolio tends to be greatest when the portfolio provides payments evenly over a long period of time. It is least when the payments are concentrated around one particular point in time. By

Figure 4.2 Two bond portfolios with the same duration.

![](../images/3178efee3a304dd9a200e77afddde5226c1d1ed672a0e012c8da16505b05d94a.png)
<!-- page 119 -->

choosing a portfolio of assets and liabilities with a net duration of zero and a net convexity of zero, a financial institution can make itself immune to relatively large parallel shifts in the zero curve. However, it is still exposed to nonparallel shifts.

# 4.10 THEORIES OF THE TERM STRUCTURE OF INTEREST RATES

It is natural to ask what determines the shape of the zero curve. Why is it sometimes downward sloping, sometimes upward sloping, and sometimes partly upward sloping and partly downward sloping? A number of different theories have been proposed. The simplest is expectations theory, which conjectures that long-term interest rates should reflect expected future short-term interest rates. More precisely, it argues that a forward interest rate corresponding to a certain future period is equal to the expected future zero interest rate for that period. Another idea, market segmentation theory, conjectures that there need be no relationship between short-, medium-, and long-term interest rates. Under the theory, a major investor such as a large pension fund or an insurance company invests in bonds of a certain maturity and does not readily switch from one maturity to another. The short-term interest rate is determined by supply and demand in the short-term bond market; the medium-term interest rate is determined by supply and demand in the medium-term bond market; and so on.

The theory that is most appealing is liquidity preference theory. The basic assumption underlying the theory is that investors prefer to preserve their liquidity and invest funds for short periods of time. Borrowers, on the other hand, usually prefer to borrow at fixed rates for long periods of time. This leads to a situation in which forward rates are greater than expected future zero rates. The theory is also consistent with the empirical result that yield curves tend to be upward sloping more often than they are downward sloping.

# The Management of Net Interest Income

To understand liquidity preference theory, it is useful to consider the interest rate risk faced by banks when they take deposits and make loans. The net interest income of the bank is the excess of the interest received over the interest paid and needs to be carefully managed.

Consider a simple situation where a bank offers consumers a one-year and a five-year deposit rate as well as a one-year and five-year mortgage rate. The rates are shown in Table 4.7. We make the simplifying assumption that the expected one-year interest rate for future time periods to equal the one-year rates prevailing in the market today. Loosely speaking this means that the market considers interest rate increases to be just as likely as interest rate decreases. As a result, the rates in Table 4.7 are ‘‘fair’’ in that they reflect the market’s expectations (i.e., they correspond to expectations theory).

Table 4.7 Example of rates offered by a bank to its customers.

<table><tr><td>Maturity (years)</td><td>Deposit rate</td><td>Mortgage rate</td></tr><tr><td rowspan="2">1 5</td><td>3%</td><td>6%</td></tr><tr><td>3%</td><td>6%</td></tr></table>
<!-- page 120 -->

Investing money for one year and reinvesting for four further one-year periods give the same expected overall return as a single five-year investment. Similarly, borrowing money for one year and refinancing each year for the next four years leads to the same expected financing costs as a single five-year loan.

Suppose you have money to deposit and agree with the prevailing view that interest rate increases are just as likely as interest rate decreases. Would you choose to deposit your money for one year at 3% per annum or for five years at 3% per annum? The chances are that you would choose one year because this gives you more financial flexibility. It ties up your funds for a shorter period of time.

Now suppose that you want a mortgage. Again you agree with the prevailing view that interest rate increases are just as likely as interest rate decreases. Would you choose a one-year mortgage at 6% or a five-year mortgage at 6%? The chances are that you would choose a five-year mortgage because it fixes your borrowing rate for the next five years and subjects you to less refinancing risk.

When the bank posts the rates shown in Table 4.7, it is likely to find that the majority of its depositors opt for one-year deposits and the majority of its borrowers opt for fiveyear mortgages. This creates an asset/liability mismatch for the bank and subjects it to risks. There is no problem if interest rates fall. The bank will find itself financing the five-year 6% loans with deposits that cost less than 3% in the future and net interest income will increase. However, if rates rise, the deposits that are financing these 6% loans will cost more than 3% in the future and net interest income will decline. A 3% rise in interest rates would reduce the net interest income to zero.

It is the job of the asset/liability management group to ensure that the maturities of the assets on which interest is earned and the maturities of the liabilities on which interest is paid are matched. One way it can do this is by increasing the five-year rate on both deposits and mortgages. For example, it could move to the situation in Table 4.8 where the five-year deposit rate is 4% and the five-year mortgage rate 7%. This would make five-year deposits relatively more attractive and one-year mortgages relatively more attractive. Some customers who chose one-year deposits when the rates were as in Table 4.7 will switch to five-year deposits in the Table 4.8 situation. Some customers who chose five-year mortgages when the rates were as in Table 4.7 will choose one-year mortgages. This may lead to the maturities of assets and liabilities being matched. If there is still an imbalance with depositors tending to choose a one-year maturity and borrowers a five-year maturity, five-year deposit and mortgage rates could be increased even further. Eventually the imbalance will disappear.

The net result of all banks behaving in the way we have just described is liquidity preference theory. Long-term rates tend to be higher than those that would be predicted by expected future short-term rates. The yield curve is upward sloping most of the time. It is downward sloping only when the market expects a steep decline in short-term rates.

Table 4.8 Five-year rates are increased in an attempt to match maturities of assets and liabilities.

<table><tr><td>Maturity (years)</td><td>Deposit rate</td><td>Mortgage rate</td></tr><tr><td>1</td><td>3%</td><td>6%</td></tr><tr><td>5</td><td>4%</td><td>7%</td></tr></table>
<!-- page 121 -->

# Business Snapshot 4.2 Liquidity and the 2007–2009 Financial Crisis

During the credit crisis that started in July 2007 there was a ‘‘flight to quality,’’ where financial institutions and investors looked for safe investments and were less inclined than before to take credit risks. Financial institutions that relied on short-term funding experienced liquidity problems. One example is Northern Rock in the United Kingdom, which chose to finance much of its mortgage portfolio with wholesale deposits, some lasting only 3 months. Starting in September 2007, the depositors became nervous and refused to roll over the funding they were providing to Northern Rock, i.e., at the end of a 3-month period they would refuse to deposit their funds for a further 3-month period. As a result, Northern Rock was unable to finance its assets. It was taken over by the UK government in early 2008. In the US, financial institutions such as Bear Stearns and Lehman Brothers experienced similar liquidity problems because they had chosen to fund part of their operations with short-term funds.

Many banks now have sophisticated systems for monitoring the decisions being made by customers so that, when they detect small differences between the maturities of the assets and liabilities being chosen by customers they can fine tune the rates they offer. Sometimes derivatives such as interest rate swaps (which will be discussed in Chapter 7) are also used to manage their exposure. The result of all this is that net interest income is usually very stable. This has not always been the case. In the United States, the failure of Savings and Loan companies in the 1980s and the failure of Continental Illinois in 1984 were to a large extent a result of the fact that they did not match the maturities of assets and liabilities. Both failures proved to be very expensive for US taxpayers.

# Liquidity

In addition to creating problems in the way that has been described, a portfolio where maturities are mismatched can lead to liquidity problems. Consider a financial institution that funds 5-year fixed rate loans with wholesale deposits that last only 3 months. It might recognize its exposure to rising interest rates and hedge its interest rate risk. (One way of doing this is by using interest rate swaps, as mentioned earlier.) However, it still has a liquidity risk. Wholesale depositors may, for some reason, lose confidence in the financial institution and refuse to continue to provide the financial institution with short-term funding. The financial institution, even if it has adequate equity capital, will then experience a severe liquidity problem that could lead to its downfall. As described in Business Snapshot 4.2, these types of liquidity problems were the root cause of some of the failures of financial institutions during the crisis that started in 2007.

# SUMMARY

Two important interest rates for derivative traders are Treasury rates and LIBOR rates.  
Treasury rates are the rates paid by a government on borrowings in its own currency.  
LIBOR rates are short-term lending rates offered by banks in the interbank market.
<!-- page 122 -->

The compounding frequency used for an interest rate defines the units in which it is measured. The difference between an annually compounded rate and a quarterly compounded rate is analogous to the difference between a distance measured in miles and a distance measured in kilometers. Traders frequently use continuous compounding when analyzing the value of options and more complex derivatives.

Many different types of interest rates are quoted in financial markets and calculated by analysts. The n-year zero or spot rate is the rate applicable to an investment lasting for n years when all of the return is realized at the end. The par yield on a bond of a certain maturity is the coupon rate that causes the bond to sell for its par value. Forward rates are the rates applicable to future periods of time implied by today’s zero rates.

The method most commonly used to calculate zero rates is known as the bootstrap method. It involves starting with short-term instruments and moving progressively to longer-term instruments, making sure that the zero rates calculated at each stage are consistent with the prices of the instruments. It is used daily by trading desks to calculate a Treasury zero-rate curve.

A forward rate agreement (FRA) is an over-the-counter agreement that an interest rate (usually LIBOR) will be exchanged for a specified interest rate during a specified future period of time. An FRA can be valued by assuming that forward rates are realized and discounting the resulting payoff.

An important concept in interest rate markets is duration. Duration measures the sensitivity of the value of a bond portfolio to a small parallel shift in the zero-coupon yield curve. Specifically,

$$
\Delta B = - B D   \Delta y
$$

where B is the value of the bond portfolio, D is the duration of the portfolio, ∆y is the size of a small parallel shift in the zero curve, and ∆B is the resultant effect on the value of the bond portfolio.

Liquidity preference theory can be used to explain the interest rate term structures that are observed in practice. The theory argues that most entities like to borrow long and lend short. To match the maturities of borrowers and lenders, it is necessary for financial institutions to raise long-term rates so that forward interest rates are higher than expected future spot interest rates.

# FURTHER READING

Fabozzi, F. J. Bond Markets, Analysis, and Strategies, 8th edn. Upper Saddle River, NJ: Pearson, 2012.

Grinblatt, M., and F. A. Longstaff. ‘‘Financial Innovation and the Role of Derivatives Securities: An Empirical Analysis of the Treasury Strips Program,’’ Journal of Finance, 55, 3 (2000): 1415–36.

Jorion, P. Big Bets Gone Bad : Derivatives and Bankruptcy in Orange County. New York: Academic Press, 1995.

Stigum, M., and A. Crescenzi. Money Markets, 4th edn. New York: McGraw Hill, 2007.

# Practice Questions (Answers in Solutions Manual)

4.1. A bank quotes an interest rate of 14% per annum with quarterly compounding. What is the equivalent rate with (a) continuous compounding and (b) annual compounding?
<!-- page 123 -->

4.2. What is meant by LIBOR and LIBID. Which is higher?

4.3. The 6-month and 1-year zero rates are both $1 0 \%$ per annum. For a bond that has a life of 18 months and pays a coupon of $8 \%$ per annum (with semiannual payments and one having just been made), the yield is $1 0 . 4 \%$ per annum. What is the bond’s price? What is the 18-month zero rate? All rates are quoted with semiannual compounding.

4.4. An investor receives $1,100 in one year in return for an investment of $1,000 now. Calculate the percentage return per annum with: (a) Annual compounding (b) Semiannual compounding (c) Monthly compounding (d) Continuous compounding.

4.5. Suppose that zero interest rates with continuous compounding are as follows:

<table><tr><td>Maturity</td><td>$R a t e$</td></tr><tr><td>(months)</td><td>(% per annum)</td></tr><tr><td>3</td><td>8.0</td></tr><tr><td>6</td><td>8.2</td></tr><tr><td>9</td><td>8.4</td></tr><tr><td>12</td><td>8.5</td></tr><tr><td>15</td><td>8.6</td></tr><tr><td>18</td><td>8.7</td></tr></table>

Calculate forward interest rates for the second, third, fourth, fifth, and sixth quarters.

4.6. Assume that a bank can borrow or lend at the rates in Problem 4.5. What is the value of an FRA where it will earn 9.5% for a 3-month period starting in 1 year on a principal of $1,000,000? The interest rate is expressed with quarterly compounding.

4.7. The term structure of interest rates is upward-sloping. Put the following in order of magnitude:

(a) The 5-year zero rate

(b) The yield on a 5-year coupon-bearing bond (c) The forward rate corresponding to the period between 4.75 and 5 years in the future. What is the answer when the term structure of interest rates is downward-sloping?

4.8. What does duration tell you about the sensitivity of a bond portfolio to interest rates. What are the limitations of the duration measure?

4.9. What rate of interest with continuous compounding is equivalent to 15% per annum with monthly compounding?

4.10. A deposit account pays 12% per annum with continuous compounding, but interest is actually paid quarterly. How much interest will be paid each quarter on a $10,000 deposit?

4.11. Suppose that 6-month, 12-month, 18-month, 24-month, and 30-month zero rates are, respectively, 4%, 4.2%, 4.4%, 4.6%, and 4.8% per annum, with continuous compounding. Estimate the cash price of a bond with a face value of 100 that will mature in 30 months and pays a coupon of 4% per annum semiannually.

4.12. A 3-year bond provides a coupon of 8% semiannually and has a cash price of 104. What is the bond’s yield?
<!-- page 124 -->

4.13. Suppose that the 6-month, 12-month, 18-month, and 24-month zero rates are 5%, 6%, 6.5%, and 7%, respectively. What is the 2-year par yield?

4.14. Suppose that zero interest rates with continuous compounding are as follows:

<table><tbody><tr><td>Maturity</td><td>Rate</td></tr><tr><td>(years)</td><td>(% per annum)</td></tr><tr><td>1</td><td>2.0</td></tr><tr><td>2</td><td>3.0</td></tr><tr><td>3</td><td>3.7</td></tr><tr><td>4</td><td>4.2</td></tr><tr><td>5</td><td>4.5</td></tr></tbody></table>

Calculate forward interest rates for the second, third, fourth, and fifth years.

4.15. Suppose that 9-month and 12-month LIBOR rates are 2% and 2.3%, respectively. What is the forward LIBOR rate for the period between 9 months and 12 months? What is the value of an FRA where 3% is received and LIBOR is paid on $10 million for the period. All rates are quarterly compounded. Assume that LIBOR is used as the risk-free discount rate.

4.16. A 10-year 8% coupon bond currently sells for $90. A 10-year 4% coupon bond currently sells for $80. What is the 10-year zero rate? (Hint: Consider taking a long position in two of the 4% coupon bonds and a short position in one of the 8% coupon bonds.)

4.17. Explain carefully why liquidity preference theory is consistent with the observation that the term structure of interest rates tends to be upward-sloping more often than it is downward-sloping.

4.18. ‘‘When the zero curve is upward-sloping, the zero rate for a particular maturity is greater than the par yield for that maturity. When the zero curve is downward-sloping the reverse is true.’’ Explain why this is so.

4.19. Why are US Treasury rates significantly lower than other rates that are close to risk-free?

4.20. Why does a loan in the repo market involve very little credit risk?

4.21. Explain why an FRA is equivalent to the exchange of a floating rate of interest for a fixed rate of interest.

4.22. A 5-year bond with a yield of 11% (continuously compounded) pays an 8% coupon at the end of each year.

(a) What is the bond’s price?

(b) What is the bond’s duration?

(c) Use the duration to calculate the effect on the bond’s price of a 0.2% decrease in its yield.

(d) Recalculate the bond’s price on the basis of a 10.8% per annum yield and verify that the result is in agreement with your answer to (c).

4.23. The cash prices of 6-month and 1-year Treasury bills are 94.0 and 89.0. A 1.5-year bond that will pay coupons of $4 every 6 months currently sells for $94.84. A 2-year bond that will pay coupons of $5 every 6 months currently sells for $97.12. Calculate the 6-month, 1-year, 1.5-year, and 2-year zero rates.
<!-- page 125 -->

4.24. ‘‘An interest rate swap where 6-month LIBOR is exchanged for a fixed rate of 5% on a principal of $100 million for 5 years involves a known cash flow and a portfolio of nine FRAs.’’ Explain this statement.

# Further Questions

4.25. When compounded annually an interest rate is 11%. What is the rate when expressed with (a) semiannual compounding, (b) quarterly compounding, (c) monthly compounding, (d) weekly compounding, and (e) daily compounding.

4.26. The table below gives Treasury zero rates and cash flows on a Treasury bond. Zero rates are continuously compounded.

(a) What is the bond’s theoretical price?

(b) What is the bond’s yield?

<table><tbody><tr><td>Maturity</td><td>Zero</td><td>Coupon Principal</td></tr><tr><td>(years)</td><td>rate</td><td>payment</td></tr><tr><td>0.5</td><td>2.0%</td><td>$20</td></tr><tr><td>1.0</td><td>2.3%</td><td>$20</td></tr><tr><td>1.5</td><td>2.7%</td><td>$20</td></tr><tr><td>2.0</td><td>3.2%</td><td>$20 $1,000</td></tr></tbody></table>

4.27. A 5-year bond provides a coupon of 5% per annum payable semiannually. Its price is 104. What is the bond’s yield? You may find Excel’s Solver useful.

4.28. Suppose that LIBOR rates for maturities of 1, 2, 3, 4, 5, and 6 months are 2.6%, 2.9%, 3.1%, 3.2%, 3.25%, and 3.3% with continuous compounding. What are the forward rates for future 1-month periods?

4.29. A bank can borrow or lend at LIBOR. The 2-month LIBOR rate is 0.28% per annum with continuous compounding. Assuming that interest rates cannot be negative, what is the arbitrage opportunity if the 3-month LIBOR rate is 0.1% per year with continuous compounding. How low can the 3-month LIBOR rate become without an arbitrage opportunity being created?

4.30. A bank can borrow or lend at LIBOR. Suppose that the 6-month rate is 5% and the 9-month rate is 6%. The rate that can be locked in for the period between 6 months and 9 months using an FRA is 7%. What arbitrage opportunities are open to the bank? All rates are continuously compounded.

4.31. An interest rate is quoted as 5% per annum with semiannual compounding. What is the equivalent rate with (a) annual compounding, (b) monthly compounding, and (c) continuous compounding.

4.32. The 6-month, 12-month, 18-month, and 24-month zero rates are 4%, 4.5%, 4.75%, and 5%, with semiannual compounding.

(a) What are the rates with continuous compounding?

(b) What is the forward rate for the 6-month period beginning in 18 months?

(c) What is the value of an FRA that promises to pay you 6% (compounded semi-annually) on a principal of $1 million for the 6-month period starting in 18 months?
<!-- page 126 -->

4.33. What is the 2-year par yield when the zero rates are as in Problem 4.32? What is the yield on a 2-year bond that pays a coupon equal to the par yield?

4.34. The following table gives the prices of bonds:

<table><tbody><tr><td>Bond principal</td><td>Time to maturity</td><td>Annual coupon</td><td>Bond price</td></tr><tr><td>($)</td><td>(years)</td><td>($)</td><td>($)</td></tr><tr><td>100</td><td>0.50</td><td>0.0</td><td>98</td></tr><tr><td>100</td><td>1.00</td><td>0.0</td><td>95</td></tr><tr><td>100</td><td>1.50</td><td>6.2</td><td>101</td></tr><tr><td>100</td><td>2.00</td><td>8.0</td><td>104</td></tr></tbody></table>

\* Half the stated coupon is assumed to be paid every six months.

(a) Calculate zero rates for maturities of 6 months, 12 months, 18 months, and 24 months.

(b) What are the forward rates for the following periods: 6 months to 12 months, 12 months to 18 months, and 18 months to 24 months?

(c) What are the 6-month, 12-month, 18-month, and 24-month par yields for bonds that provide semiannual coupon payments?

(d) Estimate the price and yield of a 2-year bond providing a semiannual coupon of 7% per annum.

4.35. Portfolio A consists of a 1-year zero-coupon bond with a face value of $2,000 and a 10-year zero-coupon bond with a face value of $6,000. Portfolio B consists of a 5.95-year zero-coupon bond with a face value of $5,000. The current yield on all bonds is 10% per annum.

(a) Show that both portfolios have the same duration.

(b) Show that the percentage changes in the values of the two portfolios for a 0.1% per annum increase in yields are the same.

(c) What are the percentage changes in the values of the two portfolios for a 5% per annum increase in yields?

4.36. Verify that DerivaGem 3.00 agrees with the price of the bond in Section 4.4. Test how well DV01 predicts the effect of a 1-basis-point increase in all rates. Estimate the duration of the bond from DV01. Use DV01 and Gamma to predict the effect of a 200-basis-point increase in all rates. Use Gamma to estimate the bond’s convexity. (Hint: In DerivaGem, DV01 is $d B / d y ,$ , where B is the price of the bond and y is its yield measured in basis points, and Gamma is $\left[ d ^ { 2 } B / d y ^ { 2 } \right.$ , where y is measured in percent.)
