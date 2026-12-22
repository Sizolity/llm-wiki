<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 696-715 | Chapter 29. Interest rate derivatives: The standard market models -->

<!-- page 696 -->

# Interest Rate Derivatives: The Standard Market Models

Interest rate derivatives are instruments whose payoffs are dependent in some way on the level of interest rates. In the 1980s and 1990s, the volume of trading in interest rate derivatives in both the over-the-counter and exchange-traded markets increased rapidly. Many new products were developed to meet particular needs of end users. A key challenge for derivatives traders was to find good, robust procedures for pricing and hedging these products. Interest rate derivatives are more difficult to value than equity and foreign exchange derivatives for the following reasons:

1. The behavior of an individual interest rate is more complicated than that of a stock price or an exchange rate.

2. For the valuation of many products it is necessary to develop a model describing the behavior of the entire zero-coupon yield curve.

3. The volatilities of different points on the yield curve are different.

4. Interest rates are used for discounting the derivative as well as defining its payoff.

This chapter considers the three most popular over-the-counter interest rate option products: bond options, interest rate caps/floors, and swap options. It explains how the products work and the standard market models used to value them.

# 29.1 BOND OPTIONS

A bond option is an option to buy or sell a particular bond by a particular date for a particular price. In addition to trading in the over-the-counter market, bond options are frequently embedded in bonds when they are issued to make them more attractive to either the issuer or potential purchasers.

# Embedded Bond Options

One example of a bond with an embedded bond option is a callable bond. This is a bond that contains provisions allowing the issuing firm to buy back the bond at a
<!-- page 697 -->

predetermined price at certain times in the future. The holder of such a bond has sold a call option to the issuer. The strike price or call price in the option is the predetermined price that must be paid by the issuer to the holder. Callable bonds cannot usually be called for the first few years of their life. (This is known as the lockout period.) After that, the call price is usually a decreasing function of time. For example, in a 10-year callable bond, there might be no call privileges for the first 2 years. After that, the issuer might have the right to buy the bond back at a price of 110 in years 3 and 4 of its life, at a price of 107.5 in years 5 and 6, at a price of 106 in years 7 and 8, and at a price of 103 in years 9 and 10. The value of the call option is reflected in the quoted yields on bonds. Bonds with call features generally offer higher yields than bonds with no call features.

Another type of bond with an embedded option is a puttable bond. This contains provisions that allow the holder to demand early redemption at a predetermined price at certain times in the future. The holder of such a bond has purchased a put option on the bond as well as the bond itself. Because the put option increases the value of the bond to the holder, bonds with put features provide lower yields than bonds with no put features. A simple example of a puttable bond is a 10-year bond where the holder has the right to be repaid at the end of 5 years. (This is sometimes referred to as a retractable bond.)

Loan and deposit instruments also often contain embedded bond options. For example, a 5-year fixed-rate deposit with a financial institution that can be redeemed without penalty at any time contains an American put option on a bond. (The deposit instrument is a bond that the investor has the right to put back to the financial institution at its face value at any time.) Prepayment privileges on loans and mortgages are similarly call options on bonds.

Finally, a loan commitment made by a bank or other financial institution is a put option on a bond. Consider, for example, the situation where a bank quotes a 5-year interest rate of 5% per annum to a potential borrower and states that the rate is good for the next 2 months. The client has, in effect, obtained the right to sell a 5-year bond with a 5% coupon to the financial institution for its face value any time within the next 2 months. The option will be exercised if rates increase.

# European Bond Options

Many over-the-counter bond options and some embedded bond options are European. The assumption made in the standard market model for valuing European bond options is that the forward bond price has a volatility $\sigma _ { B } .$ This allows Black’s model in Section 28.6 to be used. In equations (28.28) and (28.29), $\sigma _ { F }$ is set equal to $\sigma _ { B }$ and $F _ { 0 }$ is set equal to the forward bond price $F _ { B } ,$ so that

$$
c = P ( 0 , T ) [ F _ { B } N ( d _ { 1 } ) - K N ( d _ { 2 } ) ]\tag{ð29:1Þ}
$$

$$
p = P ( 0 , T ) [ K N ( - d _ { 2 } ) - F _ { B } N ( - d _ { 1 } ) ]\tag{ð29:2Þ}
$$

where

$$
d _ { 1 } = \frac { \ln ( F _ { B } / K ) + \sigma _ { B } ^ { 2 } T / 2 } { \sigma _ { B } \sqrt { T } } \quad \mathrm { a n d } \quad d _ { 2 } = d _ { 1 } - \sigma _ { B } \sqrt { T }
$$

In these equations, K is the strike price of the bond option, $T$ is its time to maturity, and Pð0; TÞ is the (risk-free) discount factor for maturity T.
<!-- page 698 -->

From Section 5.5, $F _ { B }$ can be calculated using the formula

$$
F _ { B } = \frac { B _ { 0 } - I } { P ( 0 , T ) }\tag{ð29:3Þ}
$$

where $B _ { 0 }$ is the bond price at time zero and I is the present value of the coupons that will be paid during the life of the option. In this formula, both the spot bond price and the forward bond price are cash prices rather than quoted prices. The relationship between cash and quoted bond prices is explained in Section 6.1.

The strike price K in equations (29.1) and (29.2) should be the cash strike price. In choosing the correct value for K, the precise terms of the option are therefore important. If the strike price is defined as the cash amount that is exchanged for the bond when the option is exercised, K should be set equal to this strike price. If, as is more common, the strike price is the quoted price applicable when the option is exercised, K should be set equal to the strike price plus accrued interest at the expiration date of the option. Traders refer to the quoted price of a bond as the clean price and the cash price as the dirty price.

# Example 29.1

Consider a 10-month European call option on a 9.75-year bond with a face value of $1,000. (When the option matures, the bond will have 8 years and 11 months remaining.) Suppose that the current cash bond price is $960, the strike price is $l,000, the 10-month risk-free interest rate is 10% per annum, and the volatility of the forward bond price for a contract maturing in 10 months is $9 \%$ per annum. The bond pays a coupon of $1 0 \%$ per year (with payments made semiannually). Coupon payments of $50 are expected in 3 months and 9 months. (This means that the accrued interest is $25 and the quoted bond price is $935.) We suppose that the 3-month and 9-month risk-free interest rates are 9.0% and 9.5% per annum, respectively. The present value of the coupon payments is, therefore,

$$
50e^{-0.25 \times 0.09} + 50e^{-0.75 \times 0.095} = 95.45
$$

or $95.45. The bond forward price is from equation (29.3) given by

$$
F_{B}=(960-95.45)e^{0.1\times0.8333}=939.68
$$

(a) If the strike price is the cash price that would be paid for the bond on exercise, the parameters for equation (29.1) are $F_{B}=\bar{939.68},\quad K=1000,\quad P(0,T)=$ $e^{-0.1 \times (10/12)} = 0.9200, \sigma_B = 0.09, \mathrm{and} T = \overset{B}{10/12}.$ . The price of the call option is $9.49.

(b) If the strike price is the quoted price that would be paid for the bond on exercise, 1 month’s accrued interest must be added to K because the maturity of the option is 1 month after a coupon date. This produces a value for K of

$$
 1,000+100\times 0.08333= 1,008.33
$$

The values for the other parameters in equation (29.1) are unchanged $( \mathbf { i . e . } ,$ $F _ { B } = 9 3 9 . 6 8 ,   P ( 0 , T ) = 0 . 9 2 0 0 ,   \sigma _ { B } = 0 . 0 9$ , and $T = 0 . 8 3 3 3 )$ . The price of the option is $7.97.

Figure 29.1 shows how the standard deviation of the logarithm of a bond’s price
<!-- page 699 -->

Figure 29.1 Standard deviation of logarithm of bond price at future times.

![](../images/c014cc2c244c03375110a2be94520f61000f4a94f02c0b5de9b9183b34ca8b23.png)

changes as we look further ahead. The standard deviation is zero today because there is no uncertainty about the bond’s price today. It is also zero at the bond’s maturity because we know that the bond’s price will equal its face value at maturity. Between today and the maturity of the bond, the standard deviation first increases and then decreases.

The volatility $\sigma _ { B }$ that should be used when a European option on the bond is valued is

Standard deviation of logarithm of bond price at maturity of option ffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiffiTime to maturity of option p

What happens when, for a particular underlying bond, the life of the option is increased? Figure 29.2 shows a typical pattern for $\sigma _ { B }$ as a function of the life of the option, with $\sigma _ { B }$ declining as the life of the option increases.

Figure 29.2 Variation of forward bond price volatility $\sigma _ { B }$ with life of option when bond is kept fixed.

![](../images/33ef8cfbb2b13d6c0021b467bfa0fe7f2e4b88dc69f7d8d1fba7c1d244835051.png)
<!-- page 700 -->

# Yield Volatilities

The volatilities that are quoted for bond options are often yield volatilities rather than price volatilities. The duration concept, introduced in Chapter 4, is used by the market to convert a quoted yield volatility into a price volatility. Suppose that D is the modified duration of the bond underlying the option at the option maturity, as defined in Chapter 4. The relationship between the change $\Delta F _ { B }$ in the forward bond price $F _ { B }$ and the change $\Delta y _ { F }$ in the forward yield $y _ { F }$ is

$$
\frac { \Delta F _ { B } } { F _ { B } }   \approx - D \Delta y _ { F }
$$

or

$$
\frac { \Delta F _ { B } } { F _ { B } }   \approx - D y _ { F } \frac { \Delta y _ { F } } { y _ { F } }
$$

Volatility is a measure of the standard deviation of percentage changes in the value of a variable. This equation therefore suggests that the volatility of the forward bond price $\sigma _ { B }$ used in Black’s model can be approximately related to the volatility of the forward bond yield $\sigma _ { y }$ by

ð29:4Þ

$$
\sigma _ { B } = D y _ { 0 } \sigma _ { y }
$$

where $y _ { 0 }$ is the initial value of $y _ { F } .$ . When a yield volatility is quoted for a European bond option, the implicit assumption is usually that it will be converted to a price volatility using equation (29.4), and that this volatility will then be used in conjunction with equation (29.1) or (29.2) to obtain the option’s price. Suppose that the bond underlying a call option will have a modified duration of 5 years at option maturity, the forward yield is 8%, and the forward yield volatility quoted by a broker is 20%. This means that the market price of the option corresponding to the broker quote is the price given by equation (29.1) when the volatility variable $\sigma _ { B }$ is

$$
5 \times 0.08 \times 0.2 = 0.08
$$

or $8   \%$ per annum. Figure 29.2 shows that forward bond volatilities depend on the option considered. Forward yield volatilities as we have just defined them are more constant. This is why traders prefer them.

The Bond_Options worksheet of the software DerivaGem accompanying this book can be used to price European bond options using Black’s model by selecting Black-European as the Pricing Model. The user inputs a yield volatility, which is handled in the way just described. The strike price can be the cash or quoted strike price.

# Example 29.2

Consider a European put option on a 10-year bond with a principal of 100. The coupon is 8% per year payable semiannually. The life of the option is 2.25 years and the strike price of the option is 115. The forward yield volatility is 20%. The zero curve is flat at 5% with continuous compounding. The DerivaGem software accompanying this book shows that the quoted price of the bond is 122.82. The price of the option when the strike price is a quoted price is $2.36. When the strike price is a cash price, the price of the option is $1.74. (See Problem 29.16 for the manual calculation.)
<!-- page 701 -->

# 29.2 INTEREST RATE CAPS AND FLOORS

A popular interest rate option offered by financial institutions in the over-the-counter market is an interest rate cap. Interest rate caps can best be understood by first considering a floating-rate note where the interest rate is reset periodically equal to LIBOR. The time between resets is known as the tenor. Suppose the tenor is 3 months. The interest rate on the note for the first 3 months is the initial 3-month LIBOR rate; the interest rate for the next 3 months is set equal to the 3-month LIBOR rate prevailing in the market at the 3-month point; and so on.

An interest rate cap is designed to provide insurance against the rate of interest on the floating-rate note rising above a certain level. This level is known as the cap rate. Suppose that the principal amount is $10 million, the tenor is 3 months, the life of the cap is 5 years, and the cap rate is 4%. (Because the payments are made quarterly, this cap rate is expressed with quarterly compounding.) The cap provides insurance against the interest on the floating rate note rising above 4%.

For the moment we ignore day count issues and assume that there is exactly 0.25 year between each payment date. (We will cover day count issues at the end of this section.) Suppose that on a particular reset date the 3-month LIBOR interest rate is 5%. The floating rate note would require

$$
0 . 2 5 \times 0 . 0 5 \times \mathtt { S } 1 0 \mathtt { , } 0 0 0 \mathtt { , } 0 0 0 = \mathtt { S } 1 2 5 \mathtt { , } 0 0 0
$$

of interest to be paid 3 months later. With a 3-month LIBOR rate of 4% the interest payment would be

$$
0 . 2 5 \times 0 . 0 4 \times \mathtt { S } 1 0 \mathtt { , } 0 0 0 \mathtt { , } 0 0 0 = \mathtt { S } 1 0 0 \mathtt { , } 0 0 0
$$

The cap therefore provides a payoff of $25,000. The payoff does not occur on the reset date when the $5 \%$ is observed: it occurs 3 months later. This reflects the usual time lag between an interest rate being observed and the corresponding payment being required.

At each reset date during the life of the cap, LIBOR is observed. If LIBOR is less than 4%, there is no payoff from the cap three months later. If LIBOR is greater than 4%, the payoff is one quarter of the excess applied to the principal of $10 million. Note that caps are usually defined so that the initial LIBOR rate, even if it is greater than the cap rate, does not lead to a payoff on the first reset date. In our example, the cap lasts for 5 years. There are, therefore, a total of 19 reset dates (at times 0.25, 0.50, 0.75, . . . , 4.75 years) and 19 potential payoffs from the caps (at times 0.50, 0.75, 1.00, ..., 5.00 years).

# The Cap as a Portfolio of Interest Rate Options

Consider a cap with a total life of T, a principal of L, and a cap rate of $R _ { K } .$ . Suppose that the reset dates are $t _ { 1 } , t _ { 2 } , \ldots , t _ { n }$ and define $t _ { n + 1 } = T$ . Define $R _ { k }$ as the LIBOR interest rate for the period between time $t _ { k }$ and $t _ { k + 1 }$ observed at time $t_{k} \left( 1 \leqslant k \leqslant n \right)$ . The cap leads to a payoff at time $t _ { k + 1 } \; ( k = 1 , 2 , \ldots , n )$ of

$$
L \delta _ { k }   \mathrm { m a x } ( R _ { k } - R _ { K } ,   0 )
$$

RK; 0Þð29:5Þ

where $\delta _ { k } = { t _ { k + 1 } } - { t _ { k } } . ^ { 1 }$ 1 Both $R _ { k }$ and $R _ { K }$ are expressed with a compounding frequency equal to the frequency of resets.
<!-- page 702 -->

Expression (29.5) is the payoff from a call option on the LIBOR rate observed at time $t _ { k }$ with the payoff occurring at time $t _ { k + 1 }$ . The cap is a portfolio of n such options. LIBOR rates are observed at times $t _ { 1 } , t _ { 2 } , t _ { 3 } , \ldots , t _ { n }$ and the corresponding payoffs occur at times $t _ { 2 } , t _ { 3 } , t _ { 4 } , \ldots , t _ { n + 1 }$ . The n call options underlying the cap are known as caplets.

# A Cap as a Portfolio of Bond Options

An interest rate cap can also be characterized as a portfolio of put options on zerocoupon bonds with payoffs on the puts occurring at the time they are calculated. The payoff in expression (29.5) at time $t _ { k + 1 }$ is equivalent to

$$
\frac{L\delta_{k}}{1 + R_{k}\delta_{k}}\mathrm{max}(R_{k} - R_{K}, 0)
$$

at time $t _ { k } , \mathrm { ~ A ~ }$ few lines of algebra show that this reduces to

$$
\begin{aligned} &\max\Biggl[L-\frac{L(1+R_{K}\delta_{k})}{1+R_{k}\delta_{k}},   0\Biggr]\\ &\quad \frac{L(1+R_{K}\delta_{k})}{1+R_{k}\delta_{k}}\\ \end{aligned}\tag{ð29:6Þ}
$$

The expression

is the value at time $t _ { k }$ of a zero-coupon bond that pays off $L ( 1 + R _ { K } \delta _ { k } )$ at time $t _ { k + 1 }$ . The expression in (29.6) is therefore the payoff from a put option with maturity $t _ { k }$ on a zerocoupon bond with maturity $t _ { k + 1 }$ when the face value of the bond is $L ( 1 + R _ { K } \delta _ { k } )$ and the strike price is L. It follows that an interest rate cap can be regarded as a portfolio of European put options on zero-coupon bonds.

# Floors and Collars

Interest rate floors and interest rate collars (sometimes called floor–ceiling agreements) are defined analogously to caps. Afloor provides a payoff when the interest rate on the underlying floating-rate note falls below a certain rate. With the notation already introduced, a floor provides a payoff at time $t _ { k + 1 } ( k = 1 , 2 , \ldots , n )$ of

$$
L \delta _ { k } \operatorname* { m a x } ( R _ { K } - R _ { k } ,   0 )
$$

Analogously to an interest rate cap, an interest rate floor is a portfolio of put options on interest rates or a portfolio of call options on zero-coupon bonds. Each of the individual options comprising a floor is known as a floorlet.A collar is an instrument designed to guarantee that the interest rate on the underlying LIBOR floating-rate note always lies between two levels. A collar is a combination of a long position in a cap and a short position in a floor. It is usually constructed so that the price of the cap is initially equal to the price of the floor. The cost of entering into the collar is then zero.

Business Snapshot 29.1 gives the put–call parity relationship between caps and floors.

# Valuation of Caps and Floors

As shown in equation (29.5), the caplet corresponding to the rate observed at time $t _ { k }$ provides a payoff at time $t _ { k + 1 }$ of

$$
L \delta _ { k } \operatorname* { m a x } ( R _ { k } - R _ { K } ,   0 )
$$
<!-- page 703 -->

<table><tr><td>Business Snapshot 29.1 Put–Call Parity for Caps and Floors</td></tr><tr><td>There is a put–call parity relationship between the prices of caps and floors. This is Value of cap ¼ Value of floor þ Value of swap</td></tr><tr><td rowspan="2">In this relationship, the cap and floor have the same strike price, $R _ { K } .$ . The swap is an agreement to receive LIBOR and pay a fixed rate of $R _ { K }$ with no exchange of payments on the first reset date. All three instruments have the same life and the same frequency of payments. To see that the result is true, consider a long position in the cap combined with a short position in the floor. The cap provides a cash flow of $\mathrm { L I B O R } - R _ { K }$ for periods when LIBOR is greater than $R _ { K } .$ . The short floor provides a cash flow of $- ( R _ { K } - \mathrm { L I B O R } ) = \mathrm { L I B O R } - R _ { K }$ for periods when LIBOR is less than $R _ { K } .$ . There is therefore a cash flow of $\mathrm { L I B O R } - R _ { K }$ in all circumstances. This is the cash flow on the swap. It follows that the value of the cap minus the value of the floor must equal the value of the swap. Note that swaps are usually structured so that LIBOR at time zero determines a payment on the first reset date. Caps and floors are usually structured so that there is no payoff on the first reset date. This is why put–call parity involves a nonstandard swap where there is no payment on the first reset date.</td></tr><tr></tr></table>

Under the standard market model, the value of the caplet is

$$
L \delta _ { k } P ( 0 , t _ { k + 1 } ) [ F _ { k } N ( d _ { 1 } ) - R _ { K } N ( d _ { 2 } ) ]\tag{ð29:7Þ}
$$

where

$$
\begin{aligned}d_{1} = & \frac{\ln(F_{k} / R_{K}) + \sigma_{k}^{2}t_{k} / 2}{\sigma_{k}\sqrt{t_{k}}} \\d_{2} = & \frac{\ln(F_{k} / R_{K}) - \sigma_{k}^{2}t_{k} / 2}{\sigma_{k}\sqrt{t_{k}}} = d_{1} - \sigma_{k}\sqrt{t_{k}}\end{aligned}
$$

Here, $F _ { k }$ is the forward interest rate at time 0 for the period between time $t _ { k }$ and $t _ { k + 1 } ,$ , and $\sigma _ { k }$ is the volatility of this forward interest rate. This is a natural extension of Black’s model. The volatility $\sigma _ { k }$ is multiplied by $\sqrt { t _ { k } }$ because the interest rate $R _ { k }$ is observed at time $t _ { k } ,$ but the risk-free discount factor $P ( 0 , t _ { k + 1 } )$ refects the fact that the payoff is at time $t _ { k + 1 }$ , not time $t _ { k } .$ . The value of the corresponding floorlet is

$$
L \delta _ { k } P ( 0 , t _ { k + 1 } ) [ R _ { K } N ( - d _ { 2 } ) - F _ { k } N ( - d _ { 1 } ) ]\tag{ð29:8Þ}
$$

# Example 29.3

Consider a contract that caps the LIBOR interest rate on $10 million at 8% per annum (with quarterly compounding) for 3 months starting in 1 year. This is a caplet and could be one element of a cap. Assume that LIBOR/swap rates are used as risk-free discount rates and the LIBOR/swap zero curve is flat at 7% per annum with quarterly compounding, with the volatility of the 3-month forward rate underlying the caplet being 20% per annum. The continuously compounded zero rate for all maturities is 6.9395%. In equation (29.7), $F _ { k } = 0 . 0 7 ,   \delta _ { k } = 0 . 2 5 ,$ , $L = 10, R_{K} = 0.08, t_{k} = 1.0, t_{k+1} = 1.25, P(0, t_{k+1}) = e^{-0.069395 \times 1.25} = 0.9169,$ ,
<!-- page 704 -->

and $\sigma _ { k } = 0 . 2 0 . ~ \mathrm { A l s o } ,$

$$
d_{1}=\frac{\ln(0.07/0.08)+0.2^{2}\times1/2}{0.20\times1}=-0.5677
$$

$$
d _ { 2 } = d _ { 1 } - 0 . 2 0 = - 0 . 7 6 7 7
$$

so that the caplet price (in $ millions) is

$$
0 . 2 5 \times 1 0 \times 0 . 9 1 6 9 [ 0 . 0 7 N ( - 0 . 5 6 7 7 ) - 0 . 0 8 N ( - 0 . 7 6 7 7 ) ] = 5 0 . 0 0 5 1 6 2
$$

It is $5,162. This result can also be obtained using the DerivaGem software accompanying this book.

Each caplet of a cap must be valued separately using equation (29.7). Similarly, each floorlet of a floor must be valued separately using equation (29.8). One approach is to use a different volatility for each caplet (or floorlet). The volatilities are then referred to as spot volatilities. An alternative approach is to use the same volatility for all the caplets (floorlets) comprising any particular cap (floor) but to vary this volatility according to the life of the cap (floor). The volatilities used are then referred to asflat volatilities.2 The volatilities quoted in the market are usually flat volatilities. However, many traders like to estimate spot volatilities because this allows them to identify underpriced and overpriced caplets (floorlets). The put (call) options on Eurodollar futures are very similar to caplets (floorlets) and the spot volatilities used for caplets and floorlets on 3-month LIBOR are frequently compared with those calculated from the prices of Eurodollar futures options.

# Spot Volatilities vs. Flat Volatilities

Figure 29.3 shows a typical pattern for spot volatilities and flat volatilities as a function of maturity. (In the case of a spot volatility, the maturity is the maturity of a caplet or floorlet; in the case of a flat volatility, it is the maturity of a cap or floor.) The flat

Figure 29.3 The volatility hump.

![](../images/2c548c3d080278449ce2664f606ae03a00ad51c7a1a5aad46b230634e5b72842.png)
<!-- page 705 -->

Table 29.1 Typical broker implied flat volatility quotes for US dollar caps and floors (% per annum).

<table><tr><td>$L i f e$</td><td>Cap bid</td><td>Cap offer</td><td>Floor bid</td><td>Floor offer</td></tr><tr><td>1 year</td><td>18.00</td><td>20.00</td><td>18.00</td><td>20.00</td></tr><tr><td>2 years</td><td>23.25</td><td>24.25</td><td>23.75</td><td>24.75</td></tr><tr><td>3 years</td><td>24.00</td><td>25.00</td><td>24.50</td><td>25.50</td></tr><tr><td>4 years</td><td>23.75</td><td>24.75</td><td>24.25</td><td>25.25</td></tr><tr><td>5 years</td><td>23.50</td><td>24.50</td><td>24.00</td><td>25.00</td></tr><tr><td>7 years</td><td>21.75</td><td>22.75</td><td>22.00</td><td>23.00</td></tr><tr><td>10 years</td><td>20.00</td><td>21.00</td><td>20.25</td><td>21.25</td></tr></table>

volatilities are akin to cumulative averages of the spot volatilities and therefore exhibit less variability. As indicated by Figure 29.3, a ‘‘hump’’ in the volatilities is usually observed. The peak of the hump is at about the 2- to 3-year point. This hump is observed both when the volatilities are implied from option prices and when they are calculated from historical data. There is no general agreement on the reason for the existence of the hump. One possible explanation is as follows. Rates at the short end of the zero curve are controlled by central banks. By contrast, 2- and 3-year interest rates are determined to a large extent by the activities of traders. These traders may be overreacting to the changes observed in the short rate and causing the volatility of these rates to be higher than the volatlity of short rates. For maturities beyond 2 to 3 years, the mean reversion of interest rates, which is discussed in Chapter 31, causes volatilities to decline.

Interdealer brokers provide tables of implied flat volatilities for caps and floors. The instruments underlying the quotes are usually ‘‘at the money’’. This is defined as the situation where the cap/floor rate equals the swap rate for a swap that has the same payment dates as the cap. Table 29.1 shows typical broker quotes for the US dollar market. The tenor of the cap is 3 months and the cap life varies from 1 to 10 years. The data exhibits the type of ‘‘hump’’ shown in Figure 29.3.

# Theoretical Justification for the Model

The extension of Black’s model used to value a caplet can be shown to be internally consistent by considering a world that is forward risk neutral with respect to a risk-free zero-coupon bond maturing at time $t _ { k + 1 }$ . Section 28.4 shows that:

1. The current value of any security is its expected value at time $t _ { k + 1 }$ in this world multiplied by the price of a zero-coupon bond maturing at time $t _ { k + 1 }$ (see equation (28.20)).

2. The expected value of a risk-free interest rate lasting between times $t _ { k }$ and $t _ { k + 1 }$ equals the forward interest rate in this world (see equation (28.22)).

The first of these results shows that, with the notation introduced earlier, the price of a caplet that provides a payoff at time $t _ { k + 1 }$ is

$$
L \delta _ { k } P ( 0 , t _ { k + 1 } ) E _ { k + 1 } [ \operatorname* { m a x } ( R _ { k } - R _ { K } , 0 ) ]\tag{ð29:9Þ}
$$
<!-- page 706 -->

where $E _ { k + 1 }$ denotes expected value in a world that is forward risk neutral with respect to a zero-coupon bond maturing at time $t _ { k + 1 }$ . When the forward interest rate underlying the cap (initially $F _ { k } )$ is assumed to have a constant volatility $\sigma _ { k } ,   R _ { k }$ is lognormal in the world we are considering, with the standard deviation of ln $( R _ { k } )$ equal to $\sigma _ { k } \sqrt { t _ { k } } .$ . From equation (15A.1), equation (29.9) becomes

$$
L \delta _ { k } P ( 0 , t _ { k + 1 } ) [ E _ { k + 1 } ( R _ { k } ) N ( d _ { 1 } ) - R _ { K } N ( d _ { 2 } ) ]
$$

where

$$
d_{1}=\frac{\ln[E_{k+1}(R_{k})/R_{K}]+\sigma_{k}^{2}t_{k}/2}{\sigma_{k}\sqrt{t_{k}}}
$$

$$
d_{2}=\frac{\ln[E_{k+1}(R_{k})/R_{K}]-\sigma_{k}^{2}t_{k}/2}{\sigma_{k}\sqrt{t_{k}}}=d_{1}-\sigma\sqrt{t_{k}}
$$

The second result implies that

ffiffiffiffiffiffiffiffi

$$
E _ { k + 1 } ( R _ { k } ) = F _ { k }
$$

This result is true if LIBOR is used as the risk-free discount rate from equation (28.22). In Section 29.4, we show that it is true for OIS discounting provided that forward LIBOR rates are determined in a way consistent with OIS discounting. Together the results lead to the cap pricing model in equation (29.7). They show that we can discount at the $t _ { k + 1 } \mathrm { - m a t u r i t y }$ interest rate observed in the market today providing we set the expected interest rate equal to the forward interest rate.

# Use of DerivaGem

The software DerivaGem accompanying this book can be used to price interest rate caps and floors using Black’s model. In the Cap_and_Swap_Option worksheet select Cap/Floor as the Underlying Type and Black-European as the Pricing Model. The LIBOR/swap zero curve is input using continuously compounded rates. (For OIS discounting, the OIS zero curve must also be input.) The inputs include the start and end date of the period covered by the cap, the flat volatility, and the cap settlement frequency (i.e., the tenor). The software calculates the payment dates by working back from the end of period covered by the cap to the beginning. The initial caplet/floorlet is assumed to cover a period of length between 0.5 and 1.5 times a regular period. Suppose, for example, that the period covered by the cap is 1.22 years to 2.80 years and the settlement frequency is quarterly. There are six caplets covering the periods 2.55 to 2.80 years, 2.30 to 2.55 years, 2.05 to 2.30 years, 1.80 to 2.05 years, 1.55 to 1.80 years, and 1.22 to 1.55 years.

# The Impact of Day Count Conventions

The formulas we have presented so far in this section do not reflect day count conventions (see Section 6.1 for an explanation of day count conventions). Suppose that the cap rate $R _ { K }$ is expressed with an actual/360 day count (as would be normal in the United States). This means that the time interval $\delta _ { k }$ in the formulas should be replaced by $a _ { k } ,$ the accrual fraction for the time period between $t _ { k }$ and $t _ { k + 1 }$ . Suppose, for example, that $t _ { k }$ is May 1 and $t _ { k + 1 }$ is August 1. Under actual/360 there are 92 days
<!-- page 707 -->

between these payment dates so that $a _ { k } = 9 2 / 3 6 0 = 0 . 2 5 5 6$ . The forward rate $F _ { k }$ must be expressed with an actual/360 day count. This means that we must set it by solving

$$
1 + a_{k}F_{k} = \frac{P(0,t_{k})}{P(0,t_{k+1})}
$$

The impact of all this is much the same as calculating $\delta _ { k }$ on an actual/actual basis converting $R _ { K }$ from actual/360 to actual/actual, and calculating $F _ { k }$ on an actual/actual basis by solving

$$
1 + \delta_{k}F_{k} = \frac{P(0,t_{k})}{P(0,t_{k+1})}
$$

# 29.3 EUROPEAN SWAP OPTIONS

Swap options, or swaptions, are options on interest rate swaps and are another popular type of interest rate option. They give the holder the right to enter into a certain interest rate swap at a certain time in the future. (The holder does not, of course, have to exercise this right.) Many large financial institutions that offer interest rate swap contracts to their corporate clients are also prepared to sell them swaptions or buy swaptions from them. As shown in Business Snapshot 29.2, a swaption can be viewed as a type of bond option.

To give an example of how a swaption might be used, consider a company that knows that in 6 months it will enter into a 5-year floating-rate loan agreement and knows that it will wish to swap the floating interest payments for fixed interest payments to convert the loan into a fixed-rate loan (see Chapter 7 for a discussion of how swaps can be used in this way). At a cost, the company could enter into a swaption giving it the right to receive 6-month LIBOR and pay a certain fixed rate of interest, say 3% per annum, for a 5-year period starting in 6 months. If the fixed rate exchanged for floating on a regular 5-year swap in 6 months turns out to be less than 3% per annum, the company will choose not to exercise the swaption and will enter into a swap agreement in the usual way. However, if it turns out to be greater than 3% per annum, the company will choose to exercise the swaption and will obtain a swap at more favorable terms than those available in the market.

Swaptions, when used in the way just described, provide companies with a guarantee that the fixed rate of interest they will pay on a loan at some future time will not exceed some level. They are an alternative to forward swaps (sometimes called deferred swaps). Forward swaps involve no up-front cost but have the disadvantage of obligating the company to enter into a swap agreement. With a swaption, the company is able to benefit from favorable interest rate movements while acquiring protection from unfavorable interest rate movements. The difference between a swaption and a forward swap is analogous to the difference between an option on a foreign currency and a forward contract on the currency.

# Valuation of European Swaptions

As explained in Chapter 7 the swap rate for a particular maturity at a particular time is the (mid-market) fixed rate that would be exchanged for LIBOR in a newly issued swap with that maturity. The model usually used to value a European option on a swap assumes that the underlying swap rate at the maturity of the option is lognormal.
<!-- page 708 -->

# Business Snapshot 29.2 Swaptions and Bond Options

As explained in Chapter 7, an interest rate swap can be regarded as an agreement to exchange a fixed-rate bond for a floating-rate bond. At the start of a swap, the value of the floating-rate bond always equals the principal amount of the swap. A swaption can therefore be regarded as an option to exchange a fixed-rate bond for the principal amount of the swap— that is, a type of bond option.

If a swaption gives the holder the right to pay fixed and receive floating, it is a put option on the fixed-rate bond with strike price equal to the principal. If a swaption gives the holder the right to pay floating and receive fixed, it is a call option on the fixed-rate bond with a strike price equal to the principal.

Consider a swaption where the holder has the right to pay a rate $s _ { K }$ and receive LIBOR on a swap that will last n years starting in $T$ years. We suppose that there are m payments per year under the swap and that the notional principal is $L$ .

Chapter 7 showed that day count conventions may lead to the fixed payments under a swap being slightly different on each payment date. For now we will ignore the effect of day count conventions and assume that each fixed payment on the swap is the fixed rate times $L / m$ . The impact of day count conventions is considered at the end of this section.

Suppose that the swap rate for an n-year swap starting at time $T$ proves to be $s _ { T } .$ . By comparing the cash flows on a swap where the fixed rate is $s _ { T }$ to the cash flows on a swap where the fixed rate is $s _ { K } ,$ it can be seen that the payoff from the swaption consists of a series of cash flows equal to

$$
\frac { L } { m } \mathrm { m a x } ( s _ { T } - s _ { K } ,   0 )
$$

The cash flows are received m times per year for the n years of the life of the swap. Suppose that the swap payment dates are $T _ { 1 } ,   T _ { 2 } , \ldots ,   T _ { m n } ,$ , measured in years from today. (It is approximately true that $T _ { i } = T + i / m . )$ Each cash flow is the payoff from a call option on $s _ { T }$ with strike price $s _ { K } .$ .

Whereas a cap is a portfolio of options on interest rates, a swaption is a single option on the swap rate with repeated payoffs. The standard market model gives the value of a swaption where the holder has the right to pay $s _ { K }$ as

$$
\sum _ { i = 1 } ^ { m n } \frac { L } { m }   P ( 0 , T _ { i } ) [ s _ { 0 } N ( d _ { 1 } ) - s _ { K } N ( d _ { 2 } ) ]
$$

where

$$
d_{1}=\frac{\ln(s_{0}/s_{K})+\sigma^{2}T/2}{\sigma\sqrt{T}}
$$

$$
d_{2}=\frac{\ln(s_{0}/s_{K})-\sigma^{2}T/2}{\sigma\sqrt{T}}=d_{1}-\sigma\sqrt{T}
$$

 ffiffiffi  ffiffiffi

$s _ { 0 }$ is the forward swap rate at time zero calculated as indicated in equation (28.23), and $\sigma$ $\sigma { \sqrt { T } }$ dard deviation of ln $s _ { T } )$ .

the volatility of the forward swap rate (so that ThisisanaturalextensionofBlack’smodel. is the stanvolatility $\sigma$ is multiplied by $\sqrt { T }$ The $\textstyle \sum _ { i = 1 } ^ { m n } P ( 0 , T _ { i } )$ term is the discount factor for the mn payoffs. Defining $A$ as the value
<!-- page 709 -->

of a contract that pays $1 / m$ at times $T_{i} \left( 1 \leqslant i \leqslant mn \right)$ , the value of the swaption becomes

$$
L A [ s _ { 0 } N ( d _ { 1 } ) - s _ { K } N ( d _ { 2 } ) ]\tag{ð29:10Þ}
$$

where

$$
A = \frac { 1 } { m } \sum _ { i = 1 } ^ { m n } P ( 0 , T _ { i } ) .
$$

If the swaption gives the holder the right to receive a fixed rate of $s _ { K }$ instead of paying it, the payoff from the swaption is

$$
\frac { L } { m } \mathrm { m a x } ( s _ { K } - s _ { T } ,   0 )
$$

This is a put option on $s _ { T } .$ As before, the payoffs are received at times $T_{i} (1 \leqslant i \leqslant mn)$ . The standard market model gives the value of the swaption as

d1Þ ð29:11Þ

$$
L A [ s _ { K } N ( - d _ { 2 } ) - s _ { 0 } N ( - d _ { 1 } ) ]
$$

DerivaGem can be used to value swaptions using Black’s model. In the Cap_and_ Swap_Options worksheet, select Swap Options as the Underlying Type and Black-European as the pricing model. The LIBOR/swap zero curve and, where necessary, the OIS zero curve are input using continuously compounded rates.

# Example 29.4

Suppose that the LIBOR yield curve (which we assume is used for discounting) is flat at $6 \%$ per annum with continuous compounding. Consider a swaption that gives the holder the right to pay 6.2% in a 3-year swap starting in 5 years. The volatility of the forward swap rate is 20%. Payments are made semiannually and the principal is $100 million. In this case,

$$
\begin{array} { r } { A = \frac { 1 } { 2 } ( e ^ { - 0 . 0 6 \times 5 . 5 } + e ^ { - 0 . 0 6 \times 6 } + e ^ { - 0 . 0 6 \times 6 . 5 } + e ^ { - 0 . 0 6 \times 7 } + e ^ { - 0 . 0 6 \times 7 . 5 } + e ^ { - 0 . 0 6 \times 8 } ) = 2 . 0 0 3 5 } \end{array}
$$

A rate of $6 \%$ per annum with continuous compounding translates into 6.09% with semiannual compounding. It follows that, in this example, $s _ { 0 } = 0 . 0 6 0 9 ,$ ,

Table 29.2 Typical broker quotes for US European swaptions (mid-market volatilities percent per annum).

<table><tr><td rowspan="2">Expiration</td><td colspan="7">Swap length (years)</td></tr><tr><td>1</td><td>2</td><td>3</td><td>4</td><td>$5$</td><td>7</td><td>10</td></tr><tr><td>1 month</td><td>17.75</td><td>17.75</td><td>17.75</td><td>17.50</td><td>17.00</td><td>17.00</td><td>16.00</td></tr><tr><td>3 months</td><td>19.50</td><td>19.00</td><td>19.00</td><td>18.00</td><td>17.50</td><td>17.00</td><td>16.00</td></tr><tr><td>6 months</td><td>20.00</td><td>20.00</td><td>19.25</td><td>18.50</td><td>18.75</td><td>17.75</td><td>16.75</td></tr><tr><td>1 year</td><td>22.50</td><td>21.75</td><td>20.50</td><td>20.00</td><td>19.50</td><td>18.25</td><td>16.75</td></tr><tr><td>2 years</td><td>22.00</td><td>22.00</td><td>20.75</td><td>19.50</td><td>19.75</td><td>18.25</td><td>16.75</td></tr><tr><td>3 years</td><td>21.50</td><td>21.00</td><td>20.00</td><td>19.25</td><td>19.00</td><td>17.75</td><td>16.50</td></tr><tr><td>4 years</td><td>20.75</td><td>20.25</td><td>19.25</td><td>18.50</td><td>18.25</td><td>17.50</td><td>16.00</td></tr><tr><td>5 years</td><td>20.00</td><td>19.50</td><td>18.50</td><td>17.75</td><td>17.50</td><td>17.00</td><td>15.50</td></tr></table>
<!-- page 710 -->

$s _ { K } = 0 . 0 6 2 ,   T = 5 ,$ and $\sigma = 0 . 2$ , so that

$$
d_{1}=\frac{\ln(0.0609/0.062)+0.2^{2}\times5/2}{0.2\sqrt{5}}=0.1836\quad and\quad d_{2}=d_{1}-0.2\sqrt{5}=-0.2636
$$

0:2 ffiffiffi

From equation (29.10), the value of the swaption (in $ millions) is

$$
1 0 0 \times 2 . 0 0 3 5 \times [ 0 . 0 6 0 9 \times N ( 0 . 1 8 3 6 ) - 0 . 0 6 2 \times N ( - 0 . 2 6 3 6 ) ] = 2 . 0 7
$$

or $2.07. (This is in agreement with the price given by DerivaGem.)

# Broker Quotes

Interdealer brokers provide tables of implied volatilities for European swaptions (i.e., values of σ implied by market prices when equations (29.10) and (29.11) are used). The instruments underlying the quotes are usually ‘‘at the money’’ in the sense that the strike swap rate equals the forward swap rate. Table 29.2 shows typical broker quotes provided for the US dollar market. The life of the option is shown on the vertical scale. This varies from 1 month to 5 years. The life of the underlying swap at the maturity of the option is shown on the horizontal scale. This varies from 1 to 10 years. The volatilities in the 1-year column of the table exhibit a hump similar to that discussed for caps earlier. As we move to the columns corresponding to options on longer-lived swaps, the hump persists but it becomes less pronounced.

# Theoretical Justification for the Swaption Model

The extension of Black’s model used for swaptions can be shown to be internally consistent by considering a world that is forward risk neutral with respect to the annuity A. The analysis in Section 28.4 shows that:

1. The current value of any security is the current value of the annuity multiplied by the expected value of

$$
\frac{ Sccurity price at time   T}{ Value of the anunity at time   T}
$$

in this world (see equation (28.25)).

2. The expected value of the swap rate at time T in this world equals the forward swap rate (see equation (28.24)).

The first result shows that the value of the swaption is

$$
L A E _ { A } [ \operatorname* { m a x } ( s _ { T } - s _ { K } ,   0 ) ]
$$

From equation (15A.1), this is

$$
L A [ E _ { A } ( s _ { T } ) N ( d _ { 1 } ) - s _ { K } N ( d _ { 2 } ) ]
$$

where

$$
d_{1} = \frac{\ln[E_{A}(s_{T})/s_{K}] + \sigma^{2}T/2}{\sigma\sqrt{T}}
$$

 ffiffiffi  ffiffiffi

$$
d_{2}=\frac{\ln[E_{A}(s_{T})/s_{K}]-\sigma^{2}T/2}{\sigma\sqrt{T}}=d_{1}-\sigma\sqrt{T}
$$

The second result shows that $E _ { A } ( s _ { T } )$ equals $s _ { 0 } .$ (This is true if LIBOR is used as the
<!-- page 711 -->

risk-free discount rate from equation (28.24). In Section 29.4, we show that it is true for OIS discounting provided that forward swap rates are determined in a way consistent with OIS discounting.) Taken together, the results lead to the swap option pricing formula in equation (29.10). They show that interest rates can be treated as constant for the purposes of discounting provided that the expected swap rate is set equal to the forward swap rate.

# The Impact of Day Count Conventions

The above formulas can be made more precise by considering day count conventions. The fixed rate for the swap underlying the swap option is expressed with a day count convention such as actual/365 or 30/360. Suppose that $T _ { 0 } = T$ and that, for the applicable day count convention, the accrual fraction corresponding to the time period between $T _ { i - 1 }$ and $T _ { i }$ is $a _ { i } .$ (For example, if $T _ { i - 1 }$ corresponds to March 1 and $T _ { i }$ corresponds to September 1 and the day count is actual/365, $a _ { i } = 1 8 4 / 3 6 5 = 0 . 5 0 4 1 . )$ The formulas that have been presented are then correct with the annuity factor A being defined as

$$
A = \sum _ { i = 1 } ^ { m n } a _ { i } P ( 0 , T _ { i } )
$$

For LIBOR discounting, forward swap rates can be calculated using equation (28.23).

# 29.4 OIS DISCOUNTING

The cap/floor and swaption arguments we have made so far in this chapter have assumed that LIBOR is used not only to determine cash flows but also to determine risk-free discount rates. When OIS discounting is used, the approach outlined in Section 9.3 can be used to determine forward LIBOR rates. The forward LIBOR rate for the period between $t _ { k }$ and $t _ { k + 1 }$ is then $E _ { k + 1 } ( R _ { k } )$ , where $R _ { k }$ is the realized LIBOR rate for this period and $E _ { k + 1 }$ denotes expectations in a world that is forward risk-neutral with respect to a risk-free (OIS) zero-coupon bond maturing at time $t _ { k + 1 } .$ .

For the valuation of caps, equation (29.9) is still correct. It leads to equation (29.7) if $F _ { k }$ is defined as $E _ { k + 1 } ( R _ { k } )$ and $P ( 0 , t _ { k + 1 } )$ is calculated from the OIS zero curve.

Arguments concerning the valuation of swaptions are similar. When OIS discounting is used, equations (29.10) and (29.11) are correct. The annuity factor A is calculated from the OIS zero curve. The forward swap rate $s _ { 0 }$ is calculated from the forward LIBOR rates so that the forward swap is worth zero when OIS discounting is used.

These points are discussed further in Section 32.3.

# 29.5 HEDGING INTEREST RATE DERIVATIVES

This section discusses how the material on Greek letters in Chapter 19 can be extended to cover interest rate derivatives.

In the context of interest rate derivatives, delta risk is the risk associated with a shift
<!-- page 712 -->

in the zero curve. Because there are many ways in which the zero curve can shift, many deltas can be calculated. Some alternatives are:

1. Calculate the impact of a 1-basis-point parallel shift in the zero curve. This is sometimes termed a DV01.

2. Calculate the impact of small changes in the quotes for each of the instruments used to construct the zero curve.

3. Divide the zero curve (or the forward curve) into a number of sections (or buckets). Calculate the impact of shifting the rates in one bucket by 1 basis point, keeping the rest of the initial term structure unchanged. (This is described in Business Snapshot 6.3.)

4. Carry out a principal components analysis as outlined in Section 22.9. Calculate a delta with respect to the changes in each of the first few factors. The first delta then measures the impact of a small, approximately parallel, shift in the zero curve; the second delta measures the impact of a small twist in the zero curve; and so on.

In practice, traders tend to prefer the second approach. They argue that the only way the zero curve can change is if the quote for one of the instruments used to compute the zero curve changes. They therefore feel that it makes sense to focus on the exposures arising from changes in the prices of these instruments.

When several delta measures are calculated, there are many possible gamma measures. Suppose that 10 instruments are used to compute the zero curve and that deltas are calculated by considering the impact of changes in the quotes for each of these. Gamma is a second partial derivative of the form $\tilde { \partial ^ { 2 } \Pi } / \partial x _ { i }   \partial x _ { j }$ , where ∏ is the portfolio value. There are 10 choices for $x _ { i }$ and 10 choices for $x _ { j }$ and a total of 55 different gamma measures. This may be ‘‘information overload’’. One approach is ignore cross-gammas and focus on the 10 partial derivatives where $i = j .$ Another is to calculate a single gamma measure as the second partial derivative of the value of the portfolio with respect to a parallel shift in the zero curve. A further possibility is to calculate gammas with respect to the first two factors in a principal components analysis.

The vega of a portfolio of interest rate derivatives measures its exposure to volatility changes. One approach is to calculate the impact on the portfolio of making the same small change to the Black volatilities of all caps and European swap options. However, this assumes that one factor drives all volatilities and may be too simplistic. A better idea is to carry out a principal components analysis on the volatilities of caps and swap options and calculate vega measures corresponding to the first 2 or 3 factors.

# SUMMARY

Black’s model and its extensions provide a popular approach for valuing Europeanstyle interest rate options. The essence of Black’s model is that the value of the variable underlying the option is assumed to be lognormal at the maturity of the option. In the case of a European bond option, Black’s model assumes that the underlying bond price is lognormal at the option’s maturity. For a cap, the model assumes that the interest rates underlying each of the constituent caplets are lognormally distributed. In the case of a swap option, the model assumes that the underlying swap rate is lognormally distributed.
<!-- page 713 -->

Each of the models we have presented in this chapter is internally consistent, but the models are not consistent with each other. For example, when future bond prices are lognormal, future interest rates and swap rates are not lognormal; when future interest rates are lognormal, future bond prices and swap rates are not lognormal. The models cannot easily be extended to value instruments such as American swap options. Chapters 31 and 32 present more general interest rate models, which, although more complex, can be used for a much wider range of products.

Black’s model involves calculating the expected payoff based on the assumption that the expected value of a variable equals its forward value and then discounting the expected payoff at the zero rate observed in the market today. This is the correct procedure for the ‘‘plain vanilla’’ instruments we have considered in this chapter. However, as we shall see in the next chapter, it is not correct in all situations.

# FURTHER READING

Black, F. ‘‘The Pricing of Commodity Contracts,’’ Journal of Financial Economics, 3 (March 1976): 167–79.

Hull, J., and A. White. ‘‘OIS Discounting and the Pricing of Interest Rate Derivatives,’’ Working Paper, University of Toronto, 2013.

# Practice Questions (Answers in Solutions Manual)

29.1. A company caps 3-month LIBOR at 10% per annum. The principal amount is $20 million. On a reset date, 3-month LIBOR is 12% per annum. What payment would this lead to under the cap? When would the payment be made?

29.2. Explain why a swap option can be regarded as a type of bond option.

29.3. Use the Black’s model to value a 1-year European put option on a 10-year bond. Assume that the current cash price of the bond is $125, the strike price is $110, the 1-year risk-free interest rate is 10% per annum, the bond’s forward price volatility is 8% per annum, and the present value of the coupons to be paid during the life of the option is $10.

29.4. Explain carefully how you would use (a) spot volatilities and (b) flat volatilities to value a 5-year cap.

29.5. Calculate the price of an option that caps the 3-month rate, starting in 15 months’ time, at 13% (quoted with quarterly compounding) on a principal amount of $1,000. The forward interest rate for the period in question is 12% per annum (quoted with quarterly compounding), the 18-month risk-free interest rate (continuously compounded) is 11.5% per annum, and the volatility of the forward rate is 12% per annum.

29.6. A bank uses Black’s model to price European bond options. Suppose that an implied price volatility for a 5-year option on a bond maturing in 10 years is used to price a 9-year option on the bond. Would you expect the resultant price to be too high or too low? Explain.

29.7. Calculate the value of a 4-year European call option on bond that will mature 5 years from today using Black’s model. The 5-year cash bond price is $105, the cash price of a 4-year bond with the same coupon is $102, the strike price is $100, the 4-year risk-free
<!-- page 714 -->

interest rate is 10% per annum with continuous compounding, and the volatility for the bond price in 4 years is 2% per annum.

29.8. If the yield volatility for a 5-year put option on a bond maturing in 10 years time is specified as 22%, how should the option be valued? Assume that, based on today’s interest rates the modified duration of the bond at the maturity of the option will be 4.2 years and the forward yield on the bond is 7%.

29.9. What other instrument is the same as a 5-year zero-cost collar where the strike price of the cap equals the strike price of the floor? What does the common strike price equal?

29.10. Derive a put–call parity relationship for European bond options.

29.11. Derive a put–call parity relationship for European swap options.

29.12. Explain why there is an arbitrage opportunity if the implied Black (flat) volatility of a cap is different from that of a floor. Do the broker quotes in Table 29.1 present an arbitrage opportunity?

29.13. When a bond’s price is lognormal can the bond’s yield be negative? Explain your answer.

29.14. What is the value of a European swap option that gives the holder the right to enter into a 3-year annual-pay swap in 4 years where a fixed rate of 5% is paid and LIBOR is received? The swap principal is $10 million. Assume that the LIBOR/swap yield curve is used for discounting and is flat at 5% per annum with annual compounding and that the volatility of the swap rate is 20%. Compare your answer with that given by DerivaGem. Now suppose that all swap rates are are 5% and all OIS rates are 4.7%. Use DerivaGem to calculate the LIBOR zero curve and the swap option value.

29.15. Suppose that the yield R on a zero-coupon bond follows the process

$$
d R = \mu   d t + \sigma   d z
$$

where $\mu$ and $\sigma$ are functions of R and $t ,$ and dz is a Wiener process. Use Itoˆ ’s lemma to show that the volatility of the zero-coupon bond price declines to zero as it approaches maturity.

29.16. Carry out a manual calculation to verify the option prices in Example 29.2.

29.17. Suppose that the 1-year, 2-year, 3-year, 4-year, and 5-year LIBOR-for-fixed swap rates for swaps with semiannual payments are 6%, 6.4%, 6.7%, 6.9%, and 7%. The price of a 5-year semiannual cap with a principal of $100 and a cap rate of 8% is $3. Use DerivaGem to determine:

(a) The 5-year flat volatility for caps and floors with LIBOR discounting (b) The floor rate in a zero-cost 5-year collar when the cap rate is 8% and LIBOR discounting is used.

(c) Answer (a) and (b) if OIS discounting is used and OIS swap rates are 100 basis points below LIBOR swap rates.

29.18. Show that $V _ { 1 } + f = V _ { 2 } ,$ , where $V _ { 1 }$ is the value of a swaption to pay a fixed rate of $s _ { K }$ and receive LIBOR between times $T _ { 1 }$ and $T _ { 2 } ,$ f is the value of a forward swap to receive a fixed rate of $s _ { K }$ and pay LIBOR between times $T _ { 1 }$ and $T _ { 2 } ,$ and $V _ { 2 }$ is the value of a swaption to receive a fixed rate of $\lceil s _ { K }$ between times $T _ { 1 }$ and $T _ { 2 } .$ Deduce that $V _ { 1 } = V _ { 2 }$ when $s _ { K }$ equals the current forward swap rate.

29.19. Suppose that LIBOR zero rates are as in Problem 29.17. Use DerivaGem to determine the value of an option to pay a fixed rate of 6% and receive LIBOR on a 5-year swap
<!-- page 715 -->

starting in 1 year. Assume that the principal is $100 million, payments are exchanged semiannually, and the swap rate volatility is 21%. Use LIBOR discounting.

29.20. Describe how you would (a) calculate cap flat volatilities from cap spot volatilities and (b) calculate cap spot volatilities from cap flat volatilities.

# Further Questions

29.21. Consider an 8-month European put option on a Treasury bond that currently has 14.25 years to maturity. The current cash bond price is $910, the exercise price is $900, and the volatility for the bond price is 10% per annum. A coupon of $35 will be paid by the bond in 3 months. The risk-free interest rate is 8% for all maturities up to 1 year. Use Black’s model to determine the price of the option. Consider both the case where the strike price corresponds to the cash price of the bond and the case where it corresponds to the quoted price.

29.22. Calculate the price of a cap on the 90-day LIBOR rate in 9 months’ time when the principal amount is $1,000. Use Black’s model with LIBOR discounting and the following information:

(a) The quoted 9-month Eurodollar futures price ¼ 92. (Ignore differences between futures and forward rates.)

(b) The interest rate volatility implied by a 9-month Eurodollar option ¼ 15% per annum.

(c) The current 12-month risk-free interest rate with continuous compounding ¼ 7.5% per annum.

(d) The cap rate ¼ 8% per annum. (Assume an actual/360 day count.)

29.23. Suppose that the LIBOR yield curve is flat at 8% with annual compounding. A swaption gives the holder the right to receive 7.6% in a 5-year swap starting in 4 years. Payments are made annually. The volatility of the forward swap rate is 25% per annum and the principal is $1 million. Use Black’s model to price the swaption with LIBOR discounting. Compare your answer with that given by DerivaGem.

29.24. Use the DerivaGem software to value a 5-year collar that guarantees that the maximum and minimum interest rates on a LIBOR-based loan (with quarterly resets) are 7% and 5%, respectively. The LIBOR and OIS zero curves are currently flat at 6% and 5.8%, respectively (with continuous compounding). Use a flat volatility of 20%. Assume that the principal is $100. Use OIS discounting.

29.25. Use the DerivaGem software to value a European swaption that gives you the right in 2 years to enter into a 5-year swap in which you pay a fixed rate of 6% and receive floating. Cash flows are exchanged semiannually on the swap. The 1-year, 2-year, 5-year, and 10-year zero-coupon LIBOR-for-fixed swap rates where payments are exchanged semiannually are 5%, 6%, 6.5%, and 7%, respectively. Assume a principal of $100 and a volatility of 15% per annum.

(a) Use LIBOR discounting.

(b) Use OIS discounting assuming that OIS swap rates are 80 basis points below LIBOR swap rates.

(c) Use the incorrect approach where OIS discounting is applied to swap rates calculated with LIBOR discounting. What is the error from using this incorrect approach?
