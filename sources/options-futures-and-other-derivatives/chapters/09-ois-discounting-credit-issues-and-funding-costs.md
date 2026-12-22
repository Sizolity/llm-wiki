<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 223-235 | Chapter 9. OIS discounting, credit issues, and funding costs | engine: OXR API -->

<!-- page 223 -->

![](../images/00f2e3febaeec70263d78e1e.png)

# CHAPTER

# OIS Discounting, Credit Issues, and Funding Costs

This chapter discusses a number of issues that have become important in derivatives markets since the credit crisis of 2007. The first of these concerns the choice of a risk-free discount rate. This is important because, as we will see in later chapters, the valuation of almost any derivative involves discounting expected cash flows at a risk-free rate. Prior to the credit crisis, market participants usually used LIBOR/swap rates as proxies for risk-free rates. They constructed a zero curve from LIBOR rates and LIBOR-for-fixed swap rates as described in Section 7.6 and used this to provide risk-free zero rates. Since the crisis, they have started to use other proxies in some circumstances.

The second part of the chapter discusses credit risk. This has become a progressively more important issue for derivatives markets. Exchanges have traditionally handled the credit risk in derivatives very well. (Chapter 2, for example, explains the way in which the trading of futures is designed to minimize credit risk.) Over-the-counter derivatives, as explained in Section 2.5, are either cleared bilaterally or centrally. Central clearing operates similarly to exchange clearing and, if managed prudently, should be equally effective in reducing credit risk. Bilateral clearing tends to involve more credit risk than central clearing and a key issue for derivatives market participants is how credit risk should be taken into account when bilaterally cleared derivatives are valued. This chapter takes a first look at this issue. More details are in Chapter 24.

The final topic considered in this chapter is funding costs. Should funding costs influence how derivatives are valued? This has become a controversial issue. Some analysts support making what is termed a “funding value adjustment” (FVA) when they price derivatives. Others argue that an FVA cannot be justified and leads to arbitrage opportunities.

# 9.1 THE RISK-FREE RATE

The standard procedure for valuing a derivative involves setting up a risk-free portfolio and arguing that in a no-arbitrage world it should earn the risk-free rate. Our valuation of FRAs in Section 4.7 and forward contracts in Section 5.7 provide a simple

<!-- page 224 -->

# Business Snapshot 9.1 What Is the Risk-Free Rate?

Derivatives dealers argue that the interest rates implied by Treasury bills and Treasury bonds are artificially low because:

1. Treasury bills and Treasury bonds must be purchased by financial institutions to fulfill a variety of regulatory requirements. This increases demand for these Treasury instruments driving the price up and the yield down.

2. The amount of capital a bank is required to hold to support an investment in Treasury bills and bonds is substantially smaller than the capital required to support a similar investment in other instruments with very low risk.

3. In the United States, Treasury instruments are given a favorable tax treatment compared with most other fixed-income investments because they are not taxed at the state level.

Traditionally derivatives dealers have assumed that LIBOR rates are risk-free and this is what we did when valuing swaps in Chapter 7. But LIBOR rates are not totally risk-free. Following the credit crisis that started in 2007, many dealers switched to using overnight indexed swap (OIS) rates as risk-free rates, at least for collateralized transactions. These rates and the ways they are used are explained in this chapter.

application of this idea. Swaps are portfolios of FRAs or forward contracts and so their valuations also rely on risk-free discounting. Indeed, as our understanding of derivatives develops, we will see that the valuation of almost any derivative requires risk-free discounting. This makes the choice of the risk-free rate important.

In the United States, the rates on Treasury bills, Treasury notes, and Treasury bonds might be thought to be natural candidates for risk-free rates. These instruments are issued by the US government and denominated in US dollars. Most analysts consider it extremely unlikely that the US government will ever default on the instruments as it always has the opportunity of increasing the money supply (which can be thought of as “printing more money”) in order to repay lenders. Similar arguments can be made for instruments issued by other governments in their own currencies.$^{1}$

In fact, derivatives market participants do not use treasury rates as risk-free rates. This is because treasury rates are generally considered to be artificially low. Some of the reasons for this are listed in Business Snapshot 9.1. Pre-2008, market participants used LIBOR rates and LIBOR-for-fixed swap rates as risk-free rates. LIBOR is, as described in Section 4.1, the short-term (1 year or less) rate of interest at which creditworthy banks (typically those rated AA or better) can borrow from other banks. Prior to the credit crisis that started in 2007, LIBOR was thought to be close to risk-free. The chance of a bank defaulting on a loan lasting 1 year or less, when the bank is rated AA at the time the loan is granted, was thought to very small.

During the credit crisis, LIBOR rates soared because banks were reluctant to lend to each other. As mentioned in Chapter 8, the TED spread, which is the excess of 3-month Eurodollar deposit rate (which like 3-month LIBOR is an interbank borrowing rate)

[^10]: $^{1}$ Note that the argument does not apply to eurozone countries, that is, countries which use the euro as their currency. This is because any one eurozone country, such as Italy or Spain, does not have control over the European Central Bank.

<!-- page 225 -->

over the 3-month US Treasury bill rate, is less than 50 basis points in normal market conditions. Between October 2007 and May 2009, it was rarely lower than 100 basis points and peaked at over 450 basis points in October 2008. Clearly banks did not regard loans to other banks as close to risk-free during this period!

It might be thought that their experience during the credit crisis would lead to practitioners looking for a better proxy for the risk-free rate when valuing derivatives. However, this is not exactly what has happened. Following the credit crisis, most banks have changed their risk-free discount rates for collateralized transactions from LIBOR to what are known as overnight indexed swap (OIS) rates (see next section). But for non-collateralized transactions they continue to use LIBOR, or an even higher discount rate. (See Section 2.5 for a discussion of collateralization.) This reflects a belief that the discount rate used by a bank for a derivative should represent its average funding costs, not a true risk-free rate. The average funding costs for a non-collateralized derivative is considered to be at least as high as LIBOR. Collateralized derivatives are funded by the collateral, and OIS rates, as we shall see, provide an estimate of the funding cost for these transactions.

# 9.2 THE OIS RATE

As explained in Section 4.1, the fed funds rate is an overnight unsecured borrowing rate of interest between financial institutions in the US. A broker usually matches borrowers and lenders. The weighted average of the rates in brokered transactions (with weights proportional to transaction size) is termed the effective federal funds rate. Other countries have similar systems to the US. For example, in the UK the average of brokered overnight rates is termed the sterling overnight index average (SONIA) and, in the eurozone, it is termed the euro overnight index average (EONIA). The overnight rate in a country is monitored by the central bank, which may intervene with its own transactions in an attempt to raise or lower it.

An overnight indexed swap (OIS) is a swap where a fixed rate for a period (e.g., 1 month or 3 months) is exchanged for the geometric average of the overnight rates during the period. (The overnight rates are the average of the rates in brokered transactions as just described.) If, during a certain period, a bank borrows funds at the overnight rate (rolling the interest and principal forward each day), the interest rate it pays for the period is the geometric average of the overnight interest rates. Similarly, if it lends money at the overnight interest rate every day (rolling the interest and principal forward each day), the interest it earns for the period is also the geometric average of the overnight interest rates. An OIS therefore allows overnight borrowing or lending for a period to be swapped for borrowing or lending at a fixed rate for the period. The fixed rate in an OIS is referred to as the OIS rate. If the geometric average of daily rates for the period proves to be less than the fixed rate, there is a payment from the fixed-rate payer to the floating-rate payer at the end of the period; otherwise, there is a payment from the floating-rate payer to the fixed-rate payer at the end of the period.

# Example 9.1

Suppose that in a US 3-month OIS the notional principal is $100 million and the fixed rate (i.e., the OIS rate) is $3\%$ per annum. If the geometric average of overnight

<!-- page 226 -->

effective federal funds rates during the 3 months proves to be 2.8% per annum, the fixed-rate payer has to pay $0.25\times(0.030-0.028)\times$100,000,000 or $50,000 to the floating-rate payer. (This calculation does not take account of the impact of day count conventions.)

Overnight indexed swaps tend to have relatively short lives (often 3 months or less). However, transactions that last as long as 5 to 10 years are becoming more common. An OIS lasting longer than 1 year is typically divided into 3-month subperiods. At the end of each subperiod the geometric average of the overnight rates during the subperiod is exchanged for the OIS rate. In Section 7.5, we explained that the swap rate in a plain vanilla LIBOR-for-fixed swap is a continually refreshed LIBOR rate (i.e., the rate that can be earned on a series of short-term loans to AA-rated financial institutions). Similarly, the OIS rate is a continually refreshed overnight rate (i.e., it is the rate that can be earned by a financial institution from a series of overnight loans to other financial institutions).

Suppose that Bank A engages in the following transactions:

1. Borrow $100 million in the overnight market for 3 months, rolling the interest and principal on the loan forward each night.

2. Lend the $100 million for 3 months at LIBOR to another bank, Bank B.

3. Use an OIS to exchange the overnight borrowings for borrowings at the 3-month OIS rate.

This will lead to Bank A receiving the 3-month LIBOR rate and (assuming its creditworthiness remains acceptable to the overnight market) paying the 3-month overnight indexed swap rate. We might therefore expect the 3-month overnight indexed swap rate to equal the 3-month LIBOR rate. However, it is generally lower. This is because Bank A requires some compensation for the risk it is taking that Bank B will default on the 3-month LIBOR loan. The overnight lenders to Bank A bear much less risk than Bank A does when it lends to Bank B for 3 months. This is because they have the option of ceasing to lend to Bank A if Bank A’s credit quality declines.

The excess of the 3-month LIBOR rate over the 3-month overnight indexed swap rate is known as the 3-month LIBOR-OIS spread. It is often used as a measure of stress in financial markets. Its values between 2002 and 2013 are shown in Figure 9.1. In normal market conditions, it is about 10 basis points. However, it rose sharply during the 2007–2009 credit crisis because banks became less willing to lend to each other for 3-month periods. In October 2008, the spread spiked to an all time high of 364 basis points. By a year later it had returned to more normal levels. But it has since increased in response to stresses and uncertainties in financial markets. For example, it rose to about 50 basis points at the end of December 2011 as a result of concerns about the economies of European countries such as Greece.

The OIS rate is a good proxy for the risk-free rate. The OIS rate is not totally risk-free, but it is very close to risk-free. Two sources of risk can be identified, both very small. The first is that there might be a default on an overnight loan between two financial institutions. The chance of this is very small because any hint of an imminent credit problem is likely to lead to a financial institution being excluded from the overnight market. The second is that there might be a default on the OIS swap itself.

<!-- page 227 -->

*Figure 9.1 The LIBOR–OIS Spread from January 2002 to May 2013.*

![](../images/d71b9dfcd6047f718e1ab788.png)

However, the adjustment to an OIS swap rate to reflect default possibilities is generally very small (particularly if the OIS is collateralized).

# Determining the OIS Zero Curve

In Section 7.6, we described how the bootstrap method can be used to calculate the LIBOR/swap zero curve. We saw that LIBOR-for-fixed swap rates define a series of par yield bonds. A key point here is that, for the swap rates to define a series of par yield bonds, it is necessary for the rates being bootstrapped to be the same as the rates being used for discounting.

The procedure for constructing the OIS zero curve when OIS rates are used for discounting is similar to that used to construct the LIBOR zero curve when LIBOR rates are used for discounting. The 1-month OIS rate defines the 1-month zero rate, the 3-month OIS rate defines the 3-month zero rate, and so on. When there are periodic settlements in the OIS contract, the OIS rate defines a par yield bond. Suppose, for example, that the 5-year OIS rate is 3.5% with quarterly settlements. (This means that at the end of each quarter $0.25\times3.5\%=0.875\%$ is exchanged for the geometric average of the overnight rates during the quarter.) A 5-year bond paying a quarterly coupon at a rate of 3.5% per annum would be assumed to sell for par.

Although OIS swaps are becoming more liquid, they do not trade for maturities that are as long as the more common LIBOR-for-fixed interest rate swaps. If the OIS zero curve is required for long maturities, a natural approach is to assume that the spread between an OIS rate and the corresponding LIBOR/swap rates is the same at the long end as it is for the longest OIS maturity for which there is reliable data. Suppose, for example, that there are no reliable data on OIS swaps for maturities longer than 5 years. If the 5-year OIS rate is 4.7% and the 5-year LIBOR-for-fixed swap rate is 4.9%, OIS rates could be assumed to be 20 basis points less than the corresponding LIBOR/swap rates for all maturities beyond 5 years. An alternative approach for extending the OIS zero curve is to use basis swaps where 3-month LIBOR is exchanged

<!-- page 228 -->

for the average federal funds rate. These swaps have maturities as long as 30 years in the US.$^{2}$

# 9.3 VALUING SWAPS AND FRAS WITH OIS DISCOUNTING

Once the OIS zero curve has been determined, many types of derivatives can be valued using OIS rates as the risk-free discount rates. For example, the value of a forward contract on an asset can be calculated using equation (5.4) with $r$ equal to the OIS zero rate for a maturity of $T$ years.$^{3}$ To value swaps and FRAs we have a little more work to do. It is first necessary to calculate forward LIBOR in a way that is consistent with OIS discounting.

# Determining Forward LIBOR Rates with OIS Discounting

LIBOR-for-fixed swaps can be valued assuming that forward LIBOR rates are realized. LIBOR-for-fixed swaps, if transacted at today's mid-market swap rates, are worth zero. This provides a way of determining LIBOR forward rates. The LIBOR forward rates given by OIS discounting are different from those given by LIBOR discounting. We will illustrate this for a simple situation. Example 9.2 calculates a forward LIBOR rate assuming that LIBOR rates are used for discounting. Example 9.3 calculates the same forward LIBOR rate assuming that OIS rates are used for discounting.

# Example 9.2

Suppose that the 1-year LIBOR rate is 5% and the 2-year LIBOR-for-fixed swap rate with annual payments is 6%. Both rates are annually compounded. A bank uses LIBOR rates for discounting. Suppose that $R$ is the 2-year LIBOR/swap zero rate. Because a bond providing a coupon of 6% is a par yield bond (see Section 7.6) we must have

$$
\frac{6}{1.05}+\frac{106}{(1+R)^{2}}=100
$$

Solving this gives $R=6.030\%$. Suppose that $F$ is the forward LIBOR rate for the 1-year period beginning in 1 year. We can calculate it from the zero rates:

$$
F=\frac{1.06030^{2}}{1.05}-1=7.0707\%
$$

As a check of this result, we can calculate $F$ so that it makes the value of the swap zero. The exchange in 1 year to the party receiving fixed is worth $+1$ per 100 of

[^12]: ² If the swap rate for a 30-year LIBOR interest rate swap is 5% and LIBOR is swapped for the average federal funds rate plus 20 basis points, it might be assumed that the 30-year OIS rate is 4.8% (assuming appropriate adjustments have been made for day counts). Unfortunately, this would involve an approximation as a swap of fed funds for LIBOR involves the arithmetic average (not geometric average) of overnight rates during a period being swapped for the LIBOR rate applicable to the period. A “convexity adjustment” is in theory necessary. See, for example, K. Takada, “Valuation of Arithmetic Average of Fed Funds Rates and Construction of the US Dollar Swap Yield Curve,” 2011, SSRN-id981668.

[^13]: $^{3}$ To apply equation (5.4), the forward price $F_{0}$ for maturity $T$ is required. Typically, this is obtained by interpolating between forward prices observed in the market.

<!-- page 229 -->

principal. (This is because the party receives 6 and pays 5.) Assuming forward rates are realized, the exchange in 2 years is $6-100F$ per 100 of principal. The value of the swap is

$$
\frac{1}{1.05}+\frac{6-100F}{1.06030^{2}}
$$

per 100 of principal. Setting this equal to zero and solving for $F$, we see that $F=7.0707\%$ as before.

# Example 9.3

As in Example 9.2, suppose that the 1-year LIBOR rate is 5% and the 2-year swap rate with annual payments is 6%. (Both rates are annually compounded.) A bank uses OIS rates for discounting. Assume that the OIS zero curve has been calculated as described in Section 9.2 and the 1- and 2-year OIS zero rates are 4.5% and 5.5% with annual compounding. (In this situation, OIS zero rates are therefore about 50 basis points lower than LIBOR zero rates.) Suppose that $F$ is the forward LIBOR rate for the 1-year period beginning in 1 year. Swaps can be valued assuming that forward LIBOR rates are realized. Because a swap where 6% is received and LIBOR is paid is worth zero, we must have

$$
\frac{1}{1.045}+\frac{6-100F}{1.055^{2}}=0
$$

Solving this gives $F=7.0651\%$.

In Examples 9.2 and 9.3, when we switch from LIBOR discounting to OIS discounting, the forward LIBOR changes from 7.0707% to 7.0651%. The change is a little more than half a basis point. It is small, but is something that traders would not want to ignore. In practice, the impact of the switch depends on the steepness of the zero curve and the maturity of the forward rate (see DerivaGem 3.00).

Calculations of the sort we have given in Example 9.3 enable a forward LIBOR curve to be constructed when OIS rates are used as risk-free discount rates. Using a series of swaps where exchanges are made every 3 months enables the 3-month forward rates as a function of maturity (i.e., as a function of the start of the 3-month period) to be constructed; using swaps where exchanges are made every 6 months enables the 6-month forward rate as a function of maturity to be constructed; and so on.$^{4}$ (Interpolation between calculated forward rates is used to determine complete forward LIBOR curves.)
When a swap is valued using OIS discounting, the forward rates corresponding to the swap’s cash flows are obtained from the appropriate forward LIBOR curves. Cash flows on the swap are then calculated assuming these forward rates will occur and the cash flows are discounted at the appropriate OIS zero rates.

# 9.4 OIS vs. LIBOR: WHICH IS CORRECT?

As already mentioned, most derivatives dealers now use discount rates based on OIS rates when valuing collateralized derivatives (i.e., derivatives where there is a collateral

[^13]: $^{4}$ Basis swaps where, for example, 1-month LIBOR is exchanged for 6-month LIBOR, provide extra information to assist in the compilation of a complete set of LIBOR forward curves corresponding to different accrual periods.

<!-- page 230 -->

agreement similar to that outlined in Section 2.5) and discount rates based on LIBOR when valuing non-collateralized derivatives.$^{5}$ The reason most commonly given for this concerns funding costs. Collateralized derivatives are funded by the collateral and the federal funds rate (which, as we have explained, is linked to the OIS rate) is the overnight interest rate most commonly paid on collateral. In the case of non-collateralized transactions, it is argued that funding costs are higher and the discount rate should reflect this.

As explained later, arguments based on funding costs are questionable because it is a long-established principle in finance that the evaluation of an investment should not depend on the way it is funded. It is the risk of the investment and its expected cash flows that are important. Finance theory leads to the conclusion that we should always use the best proxy available for the risk-free rate when discounting in situations where riskless portfolios have been set up. Arguably the OIS zero curve is as close to risk-free as we can get. It should therefore be used for discounting regardless of whether the transaction is collateralized.$^{6}$

# 9.5 CREDIT RISK: CVA AND DVA

It should be emphasized that the discount rate is not used as a way of allowing for credit risk when a derivative is valued. The purpose of the valuations we have described so far (whether OIS or LIBOR is used for discounting) is to calculate the value of the derivative assuming that neither side will default. (We refer to this as the “no-default value” of the derivative.) Credit risk is generally taken into account by a separate calculation. We now describe the nature of that calculation. More details are in Chapter 24.

Suppose that a bank and a counterparty have entered into a portfolio of derivatives transactions which are cleared bilaterally. The first point to note is that the agreement between the bank and the counterparty will almost certainly state that netting applies. This means that all outstanding derivatives are considered as a single derivative in the event of a default. When one party declares bankruptcy, fails to post collateral as required, or fails to perform as promised in some other way, the other party will declare an event of default. This will lead to an early termination of the portfolio of outstanding derivatives transactions.

Suppose first that no collateral posted. If the early termination happens when the derivatives portfolio has a positive value to the bank and a negative value to the counterparty, the bank will be an unsecured creditor for an amount equal to the value of the portfolio and is likely to incur a loss because it will fail to recover the full value of the derivatives portfolio. In the opposite situation, where the portfolio has a negative value to the bank and a positive value to the counterparty, the bank makes a settlement payment to the counterparty (or to the counterparty’s liquidators) and there is no loss.
The credit value adjustment (CVA) is the bank’s estimate of the present value of the

[^6]: $^{5}$ LCH.Clearnet is a large CCP that was clearing interest rate swap transactions with a total notional principal of over $350 trillion in 2013. Its transactions are collateralized with initial margin and variation margin. Following the practice of dealers, it now uses OIS discounting rather than LIBOR discounting.

[^7]: $^{6}$ For further discussion of this, see J. Hull and A. White, “LIBOR vs. OIS: The Derivatives Discounting Dilemma,” Journal of Investment Management, 11, 3 (2013), 14–27.

<!-- page 231 -->

expected cost to the bank of a counterparty default. Suppose that the life of the longest outstanding derivatives transaction between the bank and the counterparty is $T$ years. To calculate CVA, the bank divides the next $T$ years into a number of intervals. For each interval, it calculates

1. The probability of an early termination during the interval arising from a counterparty default, $q_{i}$

2. The present value of the expected loss of the derivatives portfolio if there is an early termination at the midpoint of the interval, $v_{i}$.

CVA is calculated as

$$
\text{CVA}=\sum_{i=1}^{N}q_{i}v_{i}
$$

when $N$ is the number of intervals. This formula is deceptively simple but the calculation procedures, particularly those for determining the $v_{i}$, are actually quite complicated. They will be explained in Chapter 24.

Define $f_{nd}$ as the no-default value of the derivatives portfolio to the bank. This is the value of the portfolio assuming that neither side will default. (Most of the formulas that have been developed for valuing derivatives, including those in this book, are concerned with calculating no-default values.) When the possibility of a counterparty default is taken into account, the value of the portfolio becomes

$$
f_{\mathrm{nd}}-\mathrm{CVA}
$$

But this is not the end of the story. The bank itself might default. This is liable to lead to a loss to the counterparty together with an equal and opposite gain to the bank. The debit (or debt) value adjustment (DVA) is the present value of the expected gain to the bank from its own default. It is calculated similarly to CVA:

$$
\text{DVA}=\sum_{i=1}^{N}q_{i}^{*}v_{i}^{*}
$$

where $q_{i}^{*}$ is the probability of a default by the bank during the $i$th interval and $v_{i}^{*}$ is the present value of the bank's gain (and the counterparty's loss) if the bank defaults at the midpoint of the interval. Taking both CVA and DVA into account, the value of the portfolio to the bank is

$$
f_{\text{nd}}-\text{CVA}+\text{DVA}
$$

# Collateral

When the agreement between the two parties requires collateral to be posted, calculations are more complicated for two reasons. First, the collateral affects the calculation of CVA and DVA. Second, the interest rate paid on cash collateral may influence valuations.

To calculate $v_{i}$ and $v_{i}^{*}$ it is necessary for the bank to calculate the collateral that would be provided by the bank or by the counterparty at the time of an early termination. This calculation is usually quite complicated because it is typically assumed that the defaulting party will stop posting collateral, and will stop returning excess collateral, several days before an early termination.

<!-- page 232 -->

Collateral can usually consist of cash or marketable securities. (The type of marketable securities that are acceptable and the applicable haircuts are specified in the collateral agreement.) Interest is normally paid on cash collateral. If this interest is the risk-free rate, no adjustment to the valuation needs to be made. If the interest is different from the risk-free rate, the present value of the expected excess of actual net interest paid on cash collateral over the net interest that would be paid if the interest rate equaled the risk-free rate must be estimated. This can be positive or negative and constitutes an adjustment which we will refer to as the collateral rate adjustment (CRA). Taking it into account, the value of the portfolio becomes

$$
f_{\mathrm{nd}}-\mathrm{CVA}+\mathrm{DVA}-\mathrm{CRA}
$$

As already mentioned, banks tend to assume that the OIS rate is the risk-free rate for collateralized transactions. If the effective federal funds rate (which as explained earlier underlies the OIS rate) is paid on overnight cash collateral balances (and this is often the case), no CRA adjustment is necessary.

# 9.6 FUNDING COSTS

Suppose the risk-free rate is $5\%$ and a bank's average funding cost is $7\%$. If a project comes along that is risk-free and provides a return of $6\%$, should the bank undertake it? The answer is that the project should be undertaken. The appropriate discount rate for the project's cash flows is $5\%$ and the project has a positive present value when this discount rate is used. It is not correct to argue that the bank is funding itself at $7\%$ and should therefore only undertake projects earning more than $7\%$. On average, the projects undertaken by a bank should earn more than $7\%$; otherwise the bank would be operating at a loss. But this does not mean that each individual project undertaken by the bank should do so.

To understand why the 7% funding cost is not relevant to the valuation of a project, consider what happens as the bank enters into projects that are risk-free. Its funding costs will come down in such a way that the incremental costs of funding a risk-free project is 5%, not 7%. We can illustrate how this happens by taking an extreme example. Suppose that the bank we are considering were to double in size by undertaking entirely risk-free projects. The bank’s funding cost will change to 6% (an average of 7% for the old projects and 5% for the new projects). The incremental funding cost for the new projects is then 5%.

In general, if a company uses its average funding cost as a hurdle rate for all projects, low-risk project will tend to seem unattractive and high-risk projects will tend to seem attractive. There will therefore be a tendency for the company to gravitate to higher-risk projects.

Not all derivatives practitioners would agree with these arguments. Indeed, as indicated earlier, current practice in many banks is to use OIS discounting for collateralized derivatives, while a higher discount rate is used for non-collateralized derivatives. The rationale usually given for this concerns funding costs (which we have argued should not be relevant). Collateralized derivatives are funded at the rate of interest paid on the collateral (often the federal funds rate). Non-collateralized derivatives are assumed to be funded at the bank's overall average funding cost.

<!-- page 233 -->

Those banks that consider funding costs to be relevant in derivatives valuation sometimes make what is termed a funding value adjustment (FVA) for non-collateralized derivatives. The purpose of an FVA is to change the value of a derivative to what it would be if the bank’s average funding cost were used as the “risk-free” discount rate. If the bank’s average funding cost is, say, 3.8% and the risk-free discount rate used by the bank is 3%, FVA captures the impact of increasing the discount rate by 80 basis points.$^{7}$

FVA adjustments are controversial. Whether they withstand the test of time remains to be seen. We have already made the point that funding costs should not influence how an investment is valued. It is the riskiness of the investment that is important. CVA and DVA adjustments should be made, but much of the debate surrounding FVA seems to arise from a confusion between FVA and DVA. High-funding-cost banks that make FVA adjustments will tend to provide competitive pricing for derivatives that generate funding (e.g., the sale of options); low-funding-cost banks that make FVA adjustments will tend to provide competitive pricing for derivatives that require funding. FVA can create arbitrage opportunities for end-users. They can buy options from high-funding-cost dealers and sell the same options to low-funding-cost dealers.$^{8}$

The traders working for banks should of course be free to use any procedures they like for determining the prices at which they are prepared to trade. However, transactions have to be valued daily for accounting and other purposes. (This is referred to as marking-to-market the transactions.) Accountants working for a bank aim to value a transaction at the “exit price.” This is the current market price at which the bank could enter into an offsetting transaction. At any given time the exit price should be a price that clears the market (i.e., balances supply and demand). It should not depend on the funding cost of the bank holding the derivative.

# SUMMARY

We saw in earlier chapters that the credit crisis that started in 2007 has led to the over-the-counter derivatives markets being regulated much more heavily than before. In this chapter, we have seen that it has also caused derivatives market participants to carefully review their practices. Prior to the credit crisis, LIBOR was assumed to be a reasonable proxy for the risk-free rate. (This was convenient. As indicated in Chapter 7, it made the valuation of an interest rate swap where LIBOR is exchanged for a fixed rate of interest relatively easy.) Since the credit crisis, practitioners have switched their risk-free proxy from the LIBOR rate to the OIS rate—at least for collateralized derivatives transactions.
The OIS rate is a rate swapped for the geometric average of the overnight federal funds rate. It is not perfectly risk-free because a default on an overnight loan or the swap is always possible. However, it is much closer to risk-free than LIBOR.

Using OIS rates rather than LIBOR rates for discounting changes estimates of forward LIBOR rates. When OIS discounting is used, forward LIBOR rates must be

[^6]: 7 As we shall see in later chapters, interest rates play two roles in the valuation of derivatives. They define the discount rate and they define the growth rate of the underlying asset in a risk-neutral world. We increase the interest rate when it is used for the first purpose but not the second. This is because the positions in the underlying asset that are used to hedge the derivative can be reposed and therefore funded at very close to the risk-free rate. Positions in derivatives cannot be reposed.

[^7]: $^{8}$ For further discussion of all these points, see J. Hull and A. White, “Valuing Derivatives: Funding Value Adjustments and Fair Value,” Financial Analysts Journal, forthcoming.

<!-- page 234 -->

estimated so that all LIBOR-for-fixed swaps if entered into today at the mid-market swap rate have zero value.

Banks and other derivatives dealers have for many years been concerned about counterparty credit risk. Two adjustments are currently made for bilaterally cleared transactions. The credit value adjustment (CVA) is an adjustment for the possibility that the counterparty will default and reduces the value of a derivatives portfolio. The debit (or debt) value adjustment (DVA) is an adjustment for the possibility that the bank will default and increases the value of a derivatives portfolio. In addition, for collateralized portfolios, a further adjustment can be necessary if the interest paid on cash collateral is different from the risk-free rate.

Finance theory shows that the way a project is funded should not influence its valuation. In spite of this, some banks do make what is termed a funding value adjustment (FVA) so that a derivatives portfolio which requires (generates) funding is charged with (given credit for) an amount reflecting the bank's average funding cost. FVAs are controversial and have the potential to lead to disagreements between accountants, analysts, and traders.

# FURTHER READING

Demiralp, S., B. Preslipsky, and W. Whitesell. “Overnight Interbank Loan Markets,” Manuscript, Board of Governors of the Federal Reserve, 2004.

Filipovic, D., and A. Trolle. “The Term Structure of Interbank Risk,” Journal of Financial Economics, 109, 3 (September 2013): 707–33.

Hull, J., and A. White. “The FVA Debate,” Risk, 25th anniversary edition (July 2012): 83–85.

Hull, J., and A. White. “LIBOR vs. OIS: The Derivatives Discounting Dilemma,”, Journal of Investment Management, 11, 3 (2013): 14–27.

Hull, J., and A. White. “OIS Discounting and the Pricing of Interest Rate Derivatives,” Working Paper, University of Toronto, 2013.

Smith, D. “Valuing Interest Rate Swaps Using OIS Discounting,” Journal of Derivatives, 20, 4 (Summer 2013): 49–59.

# Practice Questions (Answers in Solutions Manual)

9.1. Explain what is meant by (a) the 3-month LIBOR rate and (b) the 3-month OIS rate. Which is higher? Why?

9.2. “When banks become reluctant to lend to each other the 3-month LIBOR-OIS spread increases.” Explain this statement.

9.3. Suppose that in Example 9.2 where LIBOR discounting is used the 3-year LIBOR-for-fixed swap rate is 7% instead of 6%. What is the 3-year LIBOR/swap zero rate? What is the LIBOR forward rate for the period between 2 and 3 years?

9.4. Suppose that in Example 9.3 where OIS discounting is used the 3-year LIBOR-for-fixed swap rate is 7% instead of 6%. The 3-year OIS zero rate is 6.5% (annually compounded). What is the LIBOR forward rate for the period between 2 and 3 years?

9.5. Why do derivatives traders sometimes use more than one risk-free zero curve for discounting?

<!-- page 235 -->

9.6. Explain what CVA and DVA measure?

9.7. If the market considers that the default probability for a bank has increased, what happens to its DVA? What happens to the income it reports?

9.8. Explain the collateral rate adjustment. Under what circumstances is it nonzero?

9.9. The average funding cost for a company is 5% per annum when the risk-free rate is 3%. The company is currently undertaking projects worth $9 million. It plans to increase its size by undertaking $1 million of risk-free projects. What would you expect to happen to its average funding cost.

9.10. OIS rates have been estimated as 3.4% per annum for all maturities. The 3-month LIBOR rate is 3.5% per annum. For a 6-month swap where payments are exchanged every 3 months the swap rate is 3.6% per annum. All rates are expressed with quarterly compounding. What is the LIBOR forward rate for the 3- to 6-month period if OIS discounting is used?

9.11. Explain why CVA and DVA are calculated for the whole portfolio of transactions a bank has with a counterparty, not on a transaction-by-transaction basis.

# Further Questions

9.12. Suppose that the 1-year LIBOR rate is 4% and 2-year, 3-year, and 4-year LIBOR-for-fixed swap rates with annual payments are 4.2%, 4.4%, and 4.5%. All rates are annually compounded.

(a) If LIBOR is used for discounting, what are the LIBOR/swap zero rates for maturities of 2, 3, and 4 years?

(b) If LIBOR is used for discounting, what are the LIBOR forward rates for the second, third, and fourth years?

(c) If OIS zero rates for maturities of 1, 2, 3, and 4 years are 3.6%, 3.8%, 4%, and 4.1% per annum with annual compounding and OIS discounting is used, what are the LIBOR forward rates for the second, third, and fourth years?

9.13. The 1-year LIBOR zero rate is 3% per annum and the LIBOR forward rate for the 1- to 2-year period is 3.2%. The 3-year swap rate for a swap with annual payments is 3.2%. All rates are annually compounded. What is the LIBOR forward rate for the 2- to 3-year period if OIS discounting is used and the OIS zero rates for maturities of 1, 2, and 3 years are 2.5%, 2.7%, and 2.9%, respectively. What is the value of a 3-year swap where 4% is received and LIBOR is paid on a principal of $100 million?

9.14. Suppose the 1-year and 10-year LIBOR-for-fixed swap rates are 3% and $X\%$ (with annual payments). The 1-year and 10-year OIS swap rates are 50 basis points lower than the corresponding LIBOR-for-fixed swap rates. Use the zero curve worksheet in Deriva-Gem to investigate the difference between the 10-year LIBOR zero rate with OIS discounting and the 10-year LIBOR zero rate with LIBOR discounting. In particular, consider what happens as $X$ increases from 3 to 10.

9.15. Repeat Problem 7.27 assuming OIS discounting is used. Assume that the rates for determining the OIS zero curve are 40 basis points below the corresponding rates used to determine the LIBOR zero curve.
