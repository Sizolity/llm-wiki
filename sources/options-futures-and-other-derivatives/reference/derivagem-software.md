<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 863-867 | DerivaGem Software -->

<!-- page 863 -->

# DerivaGem Software

DerivaGem 3.00 incorporates a number of new features for readers of Options, Futures, and Other Derivatives, 9th edition. European options can be valued using the CEV, Merton mixed jump–diffusion, and variance-gamma models, which are discussed in Chapter 27. Monte Carlo experiments can be run. LIBOR and OIS zero curves can be calculated from market data. Swaps and bonds can be valued. When swaps, caps, and swaptions are valued, either OIS or LIBOR discounting can be used.

# Getting Started

The most difficult part of using any software is getting started. Here is a step-by-step guide to getting started with DerivaGem 3.00.

1. Use the access card that comes with this book to load DG300.xls, DG300 functions.xls, and DG300 applications.xls on to your computer. Open Excel file DG300.xls.

2. You will need to make sure that macros are enabled. If Enable Editing and Enable Macros appear at the top of the worksheet click on them. For some versions of Windows and Office, you may need to make sure that security for macros is set at medium or low.

3. Click on the Equity_FX_Indx_Fut_Opts_Calc worksheet at the bottom of the page.

4. Choose Currency as the Underlying Type and Binomial American as the Option Type. Click on the Put button. Leave Imply Volatility unchecked.

5. You are now all set to value an American put option on a currency. There are seven inputs: exchange rate, volatility, domestic risk-free rate, foreign risk-free rate rate, time to expiration (years), exercise price, and time steps. Input these in cells D5, D6, D7, D8, D13, D14, and D15 as 1.61, 12%, 8%, 9%, 1.0, 1.60, and 4, respectively.

6. Hit Enter on your keyboard and click on Calculate. You will see the price of the option in cell D20 as 0.07099 and the Greek letters in cells D21 to D25. The screen you should have produced is shown on the following page.

7. Click on Display Tree. You will see the binomial tree used to calculate the option. This is Figure 21.6 in Chapter 21.
<!-- page 864 -->

![](../images/5e40855de8f781d98ff11c8040f8e0778804747981561f2518434b15ac4846bd.png)

# Next Steps

You should now have no difficulty valuing other types of option on other underlyings with this worksheet. To imply a volatility, check the Imply Volatility box and input the option price in cell D20. Hit Enter and click on Calculate. The implied volatility is displayed in cell D6.

Many different charts can be displayed in the next worksheet. To display a chart, you must first choose the variable you require on the vertical axis, the variable you require on the horizontal axis, and the range of values to be considered on the horizontal axis. Following that, you should hit Enter on your keyboard and click on Draw Graph.

Other points to note about the Equity_FX_Indx_Fut_Opts_Calc worksheet are:

1. For European and American equity options, up to 7 dividends on the underlying stock can be input in a table that pops up. Enter the time of each dividend (measured in years from today) in the first column and the amount of the dividend in the second column.

2. Up to 500 time steps can be used for the valuation of American options, but only a maximum of 10 time steps can be displayed.

3. Greek letters for all options other than standard calls and puts are calculated by perturbing the inputs, not by using analytic formulas.

4. For an Asian option the Current Average is the average price since inception. For a new deal (with zero time to inception), the current average is irrelevant.
<!-- page 865 -->

5. In the case of a lookback option, Minimum to Date is used when a call is valued and Maximum to Date is used when a put is valued. For a new deal, these should be set equal to the current price of the underlying asset.

6. Interest rates are continuously compounded with an Actual/Actual day count.

The Alternative Models worksheet operates like the Equity_FX_Indx_Fut_Opts_Calc worksheet. Options can be valued using CEV, Merton mixed jump–diffusion model, and the variance-gamma model. Charts are shown on the same worksheet. Implied volatility can be chosen for the y-axis and strike price for the x-axis, so that volatility smiles are displayed.

# Monte Carlo Simulation

In the Monte Carlo worksheet, users can see how a number of different types of options are valued using the lognormal, Merton mixed jump–diffusion, and variance-gamma models. Full results from ten simulation trials are displayed. When the Do AntiThetic box is checked, these are averaged in pairs to produce five sample values. When it is not checked, there are ten sample values. Standard errors from both the full simulation and the ten displayed trials are shown.

# Zero Curve

The LIBOR zero curve is calculated from LIBOR deposit rates and LIBOR-for-fixed swap rates. The OIS zero curve is calculated from OIS rates. For pedagogical reasons, a simplified version of the real world is assumed where accrual periods are exact fractions of a year (e.g., 1.0 years, 0.5 years, 0.25 year, etc.) and daycounts are Actual/Actual. The LIBOR zero curve can be calculated with LIBOR discounting or with OIS discounting, as described in Chapter 9. The worksheet can therefore be used to examine the impact on the LIBOR zero curve of switching from LIBOR discounting to OIS discounting.

# Bonds and Swaps

The Bond_and_Swap_Price worksheet works similarly to earlier worksheets. Swaps can be valued using either LIBOR or OIS discounting. For OIS discounting, it is necessary to input an OIS zero curve as well as a LIBOR zero curve. The LIBOR zero curve will usually be determined from the Zero Curve worksheet.

# Bond Options

The general operation of the Bond_Options worksheet is similar to that of earlier worksheets. The alternative models are Black’s model (see Section 29.1), the normal model of the short rate (see equation (31.13)), and the lognormal model of the short rate (see equation (31.18)). The first model can be applied only to European options. The other two can be applied to European or American options. The coupon is the rate paid per year and the frequency of payments can be selected as Quarterly, Semi-Annual or Annual. The zero-coupon yield curve is entered in the table labeled Term Structure. Enter maturities (measured in years) in the first column and the corresponding continuously compounded rates in the second column. DerivaGem assumes a piecewise
<!-- page 866 -->

linear zero curve similar to that in Figure 4.1. The strike price can be quoted (clean) or cash (dirty) (see Section 29.1). The quoted bond price, which is calculated by the software, and the strike price, which is input, are per $100 of principal.

# Caps and Swaptions

The general operation of the Caps_and Swap_Options worksheet is similar to that of other worksheets. The worksheet is used to value interest rate caps/floors and swap options. Black’s model for caps and floors is explained in Section 29.2 and Black’s model for European swap options is explained in Section 29.3. The normal and lognormal short-rate models are in equations (31.13) and (31.18), respectively. The term structure of interest rates is entered in the same way as for bond options. The frequency of payments can be selected as Monthly, Quarterly, Semi-Annual, or Annual. The software calculates payment dates by working backward from the end of the life of the instrument. The initial accrual period for a cap/floor may be a nonstandard length between 0.5 and 1.5 times a normal accrual period. Either LIBOR discounting or OIS discounting can be used.

# CDSs

The CDS worksheet is used to calculate hazard rates from CDS spreads and vice versa. Users must input a term structure of interest rates (continuously compounded) and either a term structure of CDS spreads or a term structure of hazard rates. The initial hazard rate applies from time zero to the time specified; the second hazard rate applies from the time corresponding to the first hazard rate to the time corresponding to the second hazard rate; and so on. The calculations are carried out assuming that default can occur only at points midway between payment dates. This corresponds to the calculations for the example in Section 25.2.

# CDOs

The CDO worksheet calculates quotes for the tranches of CDOs from tranche correlations input by the user. The attachment points and detachment points for tranches are input by the user. The quotes can be in basis points or involve an upfront payment. In the latter case, the spread in basis points is fixed and the upfront payment, as a percent of the tranche principal, is either input or implied. (For example, the fixed spread for the equity tranche of iTraxx Europe or CDX NA IG is 500 basis points.) The number of integration points (see equation (25.12)) defines the accuracy of calculations and can be left as 10 for most purposes (the maximum is 30). The software displays the expected loss as a percent of the tranche principal (ExpLoss) and the present value of expected payments (PVPmts) at the rate of 10,000 basis points per year. The spread and upfront payment are

$$
\mathrm{ExpLoss*10,000/PVPmts} \quad  and  \quad \mathrm{ExpLoss-(Spread*PVPmts/10,000)}
$$

respectively. The worksheet can be used to imply either tranche (compound) correlations or base correlations from quotes input by the user. For base correlations to be calculated, it is necessary for the first attachment point to be 0% and the detachment point for one tranche to be the attachment point for the next tranche.
<!-- page 867 -->

# How Greek Letters Are Defined

In the Equity_FX_Index_Futures worksheet, the Greek letters are defined as follows:

Delta: Change in option price per dollar increase in underlying asset

Gamma: Change in delta per dollar increase in underlying asset

Vega: Change in option price per 1% increase in volatility (e.g., volatility increases from 20% to 21%)

Rho: Change in option price per 1% increase in interest rate (e.g., interest increases from 5% to 6%)

Theta: Change in option price per calendar day passing.

For instruments dependent on interest rates, the Greek letters are defined as follows:

DV01: Change in option price per 1-basis-point upward parallel shift in the zero curve

Gamma: Change in DV01 for an upward parallel shift in the zero curve (Gamma is per % per %)

Vega: Change in option price when volatility parameter increases by 1% (e.g., volatility increases from 20% to 21%).

# The Applications Builder

Once you are familiar with the Options calculator (DG300.xls), you may want to start using the Application Builder (DG300 applications.xls). You can also develop your own applications with DG300 functions.xls. This contains the functions underlying Deriva-Gem with VBA source code. The applications included with the software are:

A. Binomial Convergence. This investigates the convergence of the binomial model in Chapters 13 and 21.

B. Greek Letters. This provides charts showing the Greek letters in Chapter 19.

C. Delta Hedge. This investigates the performance of delta hedging as in Tables 19.2 and 19.3.

D. Delta and Gamma Hedge. This investigates the performance of delta plus gamma hedging for a position in a binary option.

E. Value and Risk. This calculates Value at Risk for a portfolio using three different approaches.

F. Barrier Replication. This carries out calculations for static options replication (see Section 26.16).

G. Trinomial Convergence. This investigates the convergence of a trinomial tree model.
