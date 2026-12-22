<!-- 来源: options-futures-and-other-derivatives.pdf | PDF 页: 1-23 | Front Matter | engine: OXR API -->

<!-- page 1 -->

![](../images/8f44e6ed07d5c0107a8a5605.png)

![](../images/de075d49bd4108aa3ee948d1.png)

# Options, Futures, and Other Derivatives

NINTH EDITION

John C. Hull

![](../images/902383a20013835c6b9b4018.png)

Pearson

<!-- page 2 -->

# NINTH EDITION
GLOBAL EDITION

# OPTIONS, FUTURES, AND OTHER DERIVATIVES

<!-- page 3 -->

This page intentionally left blank

<!-- page 4 -->

# NINTH EDITION
GLOBAL EDITION

# OPTIONS, FUTURES, AND OTHER DERIVATIVES

John C. Hull

Maple Financial Group Professor of Derivatives and Risk Management
Joseph L. Rotman School of Management

University of Toronto

![](../images/b20852545afd3c6b0715de79.png)

Pearson

Harlow, England London New York Boston San Francisco Toronto Sydney Dubai

Singapore Hong Kong Tokyo Seoul Taipei New Delhi Cape Town São Paulo

Mexico City Madrid Amsterdam Munich Paris Milan

<!-- page 5 -->

Editor in Chief: Donna Battista

Editorial Project Manager: Erin McDonagh

Editorial Assistant: Elissa Senra-Sargent

Managing Editor: Jeff Holcomb

Editor, Global Edition: Punita Kaur Mann

Assistant Editor, Global Edition: Arka Basu

Managing Editor, Global Edition: Yajnaseni Das

Project Manager: Alison Kalil

Managing Content Producer, Global Edition: Vamanan Namboodiri

Senior Manufacturing Controller, Global Edition: Trudy Kimber

Senior Manufacturing Buyer: Carol Melville

Associate Project Manager, Permissions: Samantha Graham

Art Director: Jayne Conte

Cover Art: Ivan Opacak, 123RF

Executive Media Producer: Melissa Honig

Pearson Education Limited

Edinburgh Gate

Harlow

Essex CM20 2JE

England

and Associated Companies throughout the world

Visit us on the World Wide Web at:

http://www.pearsonglobaleditions.com/

© Pearson Education Limited 2018

The rights of John C. Hull to be identified as the author of this work have been asserted by him in accordance with the Copyright, Designs and Patents Act, 1988.

Authorized adaptation from the United States edition, entitled Options, Futures, and Other Derivatives, 9th Edition, ISBN 978-0-133-45631-8, by John C. Hull, published by Pearson Education © 2015.

All rights reserved. No part of this publication may be reproduced, stored in a retrieval system, or transmitted in any form or by any means, electronic, mechanical, photocopying, recording or otherwise, without either the prior written permission of the publisher or a licence permitting restricted copying in the United Kingdom issued by the Copyright Licensing Agency Ltd, Saffron House, 6–10 Kirby Street, London EC1N 8TS.

All trademarks used herein are the property of their respective owners. The use of any trademark in this text does not vest in the author or publisher any trademark ownership rights in such trademarks, nor does the use of such trademarks imply any affiliation with or endorsement of this book by such owners.

ISBN-10: 1-292-21289-6

ISBN-13: 978-1-292-21289-0

British Library Cataloguing-in-Publication Data

A catalogue record for this book is available from the British Library

10 9 8 7 6 5 4 3 2 1

Typeset in the UK by The Geometric Press

Printed and bound in Vivar, Malaysia

<!-- page 6 -->

To Michelle

<!-- page 7 -->

# CONTENTS IN BRIEF

List of Business Snapshots …… 17
List of Technical Notes …… 18
Preface …… 19
1. Introduction …… 23
2. Mechanics of futures markets …… 46
3. Hedging strategies using futures …… 71
4. Interest rates …… 99
5. Determination of forward and futures prices …… 126
6. Interest rate futures …… 154
7. Swaps …… 174
8. Securitization and the credit crisis of 2007 …… 207
9. OIS discounting, credit issues, and funding costs …… 222
10. Mechanics of options markets …… 235
11. Properties of stock options …… 256
12. Trading strategies involving options …… 276
13. Binomial trees …… 296
14. Wiener processes and Itô's lemma …… 324
15. The Black–Scholes–Merton model …… 343
16. Employee stock options …… 376
17. Options on stock indices and currencies …… 389
18. Futures options …… 405
19. The Greek letters …… 421
20. Volatility smiles …… 453
21. Basic numerical procedures …… 472
22. Value at risk …… 516
23. Estimating volatilities and correlations …… 543
24. Credit risk …… 566
25. Credit derivatives …… 593
26. Exotic options …… 620
27. More on models and numerical procedures …… 646
28. Martingales and measures …… 677
29. Interest rate derivatives: The standard market models …… 695
30. Convexity, timing, and quanto adjustments …… 715
31. Interest rate derivatives: Models of the short rate …… 728
32. HJM, LMM, and multiple zero curves …… 762
33. Swaps Revisited …… 782
34. Energy and commodity derivatives …… 797
35. Real options …… 814
36. Derivatives mishaps and what we can learn from them …… 828
Glossary of terms …… 840
DerivaGem software …… 862
Major exchanges trading futures and options …… 867
Tables for $N(x)$ …… 868
Author index …… 870
Subject index …… 874

<!-- page 8 -->

# Contents

List of Business Snapshots...17
List of Technical Notes...18
Preface ...19
Chapter 1. Introduction...23
1.1 Exchange-traded markets...24
1.2 Over-the-counter markets...25
1.3 Forward contracts...28
1.4 Futures contracts...30
1.5 Options...30
1.6 Types of traders...33
1.7 Hedgers...33
1.8 Speculators...36
1.9 Arbitrageurs...38
1.10 Dangers...39
Summary...40
Further reading...41
Practice questions...41
Further questions...43
Chapter 2. Mechanics of futures markets...46
2.1 Background...46
2.2 Specification of a futures contract...48
2.3 Convergence of futures price to spot price...50
2.4 The operation of margin accounts...51
2.5 OTC markets...54
2.6 Market quotes...57
2.7 Delivery...60
2.8 Types of traders and types of orders...61
2.9 Regulation...62
2.10 Accounting and tax...63
2.11 Forward vs. futures contracts...65
Summary...66
Further reading...67
Practice questions...67
Further questions...69
Chapter 3. Hedging strategies using futures...71
3.1 Basic principles...71
3.2 Arguments for and against hedging...73
3.3 Basis risk...76
3.4 Cross hedging...80

<!-- page 9 -->

3.5 Stock index futures... 84
3.6 Stack and roll... 90
Summary... 92
Further reading... 92
Practice questions... 93
Further questions... 95
Appendix: Capital asset pricing model ... 97
Chapter 4. Interest rates... 99
4.1 Types of rates... 99
4.2 Measuring interest rates ... 101
4.3 Zero rates... 104
4.4 Bond pricing... 104
4.5 Determining Treasury zero rates... 106
4.6 Forward rates... 108
4.7 Forward rate agreements... 110
4.8 Duration... 113
4.9 Convexity... 117
4.10 Theories of the term structure of interest rates... 118
Summary... 120
Further reading... 121
Practice questions... 121
Further questions... 124
Chapter 5. Determination of forward and futures prices... 126
5.1 Investment assets vs. consumption assets ... 126
5.2 Short selling... 127
5.3 Assumptions and notation... 128
5.4 Forward price for an investment asset ... 129
5.5 Known income... 132
5.6 Known yield... 134
5.7 Valuing forward contracts... 134
5.8 Are forward prices and futures prices equal? ... 136
5.9 Futures prices of stock indices... 137
5.10 Forward and futures contracts on currencies ... 139
5.11 Futures on commodities... 142
5.12 The cost of carry... 145
5.13 Delivery options... 146
5.14 Futures prices and expected future spot prices ... 146
Summary... 148
Further reading... 150
Practice questions... 150
Further questions... 152
Chapter 6. Interest rate futures... 154
6.1 Day count and quotation conventions ... 154
6.2 Treasury bond futures... 157
6.3 Eurodollar futures... 162
6.4 Duration-based hedging strategies using futures ... 167
6.5 Hedging portfolios of assets and liabilities ... 169
Summary... 169
Further reading... 170
Practice questions... 170
Further questions... 172

<!-- page 10 -->

# Contents

Chapter 7. Swaps...174
7.1 Mechanics of interest rate swaps ...175
7.2 Day count issues...180
7.3 Confirmations ...181
7.4 The comparative-advantage argument ...181
7.5 The nature of swap rates...185
7.6 Determining LIBOR/swap zero rates ...186
7.7 Valuation of interest rate swaps ...186
7.8 Term structure effects ...190
7.9 Fixed-for-fixed currency swaps ...190
7.10 Valuation of fixed-for-fixed currency swaps ...194
7.11 Other currency swaps ...197
7.12 Credit risk ...198
7.13 Other types of swaps ...200
Summary ...202
Further reading ...203
Practice questions ...203
Further questions ...205
Chapter 8. Securitization and the credit crisis of 2007 ...207
8.1 Securitization ...207
8.2 The US housing market ...211
8.3 What went wrong? ...215
8.4 The aftermath ...217
Summary ...218
Further reading ...219
Practice questions ...220
Further questions ...220
Chapter 9. OIS discounting, credit issues, and funding costs ...222
9.1 The risk-free rate ...222
9.2 The OIS rate ...224
9.3 Valuing swaps and FRAs with OIS discounting ...227
9.4 OIS vs. LIBOR: Which is correct? ...228
9.5 Credit risk: CVA and DVA ...229
9.6 Funding costs ...231
Summary ...232
Further reading ...233
Practice questions ...233
Further questions ...234
Chapter 10. Mechanics of options markets ...235
10.1 Types of options ...235
10.2 Option positions ...237
10.3 Underlying assets ...239
10.4 Specification of stock options ...240
10.5 Trading ...245
10.6 Commissions ...245
10.7 Margin requirements ...246
10.8 The options clearing corporation ...248
10.9 Regulation ...249
10.10 Taxation ...249
10.11 Warrants, employee stock options, and convertibles ...251
10.12 Over-the-counter options markets ...251

<!-- page 11 -->

Chapter 11. Properties of stock options...256
11.1 Factors affecting option prices...256
11.2 Assumptions and notation...260
11.3 Upper and lower bounds for option prices...260
11.4 Put-call parity...263
11.5 Calls on a non-dividend-paying stock...267
11.6 Puts on a non-dividend-paying stock...268
11.7 Effect of dividends ...271
Summary...272
Further reading...273
Practice questions...273
Further questions...275
Chapter 12. Trading strategies involving options...276
12.1 Principal-protected notes...276
12.2 Trading an option and the underlying asset...278
12.3 Spreads...280
12.4 Combinations...288
12.5 Other payoffs...291
Summary...292
Further reading...293
Practice questions...293
Further questions...294
Chapter 13. Binomial trees...296
13.1 A one-step binomial model and a no-arbitrage argument...296
13.2 Risk-neutral valuation...300
13.3 Two-step binomial trees...302
13.4 A put example...305
13.5 American options...306
13.6 Delta...307
13.7 Matching volatility with $u$ and $d$...308
13.8 The binomial tree formulas...310
13.9 Increasing the number of steps...310
13.10 Using DerivaGem...311
13.11 Options on other assets...312
Summary...315
Further reading...316
Practice questions...317
Further questions...318
Appendix: Derivation of the Black–Scholes–Merton option-pricing formula from a binomial tree...320
Chapter 14. Wiener processes and Itô’s lemma...324
14.1 The Markov property...324
14.2 Continuous-time stochastic processes...325
14.3 The process for a stock price...330
14.4 The parameters...333
14.5 Correlated processes...334
14.6 Itô’s lemma...335

<!-- page 12 -->

14.7 The lognormal property... 336
Summary... 337
Further reading... 338
Practice questions... 338
Further questions... 339
Appendix: Derivation of Itô's lemma... 341
Chapter 15. The Black–Scholes–Merton model... 343
15.1 Lognormal property of stock prices... 344
15.2 The distribution of the rate of return... 345
15.3 The expected return... 346
15.4 Volatility... 347
15.5 The idea underlying the Black–Scholes–Merton differential equation... 351
15.6 Derivation of the Black–Scholes–Merton differential equation... 353
15.7 Risk-neutral valuation... 356
15.8 Black–Scholes–Merton pricing formulas... 357
15.9 Cumulative normal distribution function... 360
15.10 Warrants and employee stock options... 361
15.11 Implied volatilities... 363
15.12 Dividends... 365
Summary... 368
Further reading... 369
Practice questions... 370
Further questions... 372
Appendix: Proof of Black–Scholes–Merton formula using risk-neutral valuation... 374
Chapter 16. Employee stock options... 376
16.1 Contractual arrangements... 376
16.2 Do options align the interests of shareholders and managers?... 378
16.3 Accounting issues... 379
16.4 Valuation... 380
16.5 Backdating scandals... 385
Summary... 386
Further reading... 387
Practice questions... 387
Further questions... 388
Chapter 17. Options on stock indices and currencies... 389
17.1 Options on stock indices... 389
17.2 Currency options... 391
17.3 Options on stocks paying known dividend yields... 394
17.4 Valuation of European stock index options... 396
17.5 Valuation of European currency options... 399
17.6 American options... 400
Summary... 401
Further reading... 401
Practice questions... 402
Further questions... 404
Chapter 18. Futures options... 405
18.1 Nature of futures options... 405
18.2 Reasons for the popularity of futures options... 408
18.3 European spot and futures options... 408
18.4 Put–call parity... 409

<!-- page 13 -->

18.5 Bounds for futures options...410
18.6 Valuation of futures options using binomial trees...411
18.7 Drift of a futures price in a risk-neutral world...413
18.8 Black's model for valuing futures options...414
18.9 American futures options vs. American spot options...416
18.10 Futures-style options...416
Summary...417
Further reading...418
Practice questions...418
Further questions...419
Chapter 19. The Greek letters...421
19.1 Illustration...421
19.2 Naked and covered positions...422
19.3 A stop-loss strategy...422
19.4 Delta hedging...424
19.5 Theta...431
19.6 Gamma...433
19.7 Relationship between delta, theta, and gamma...436
19.8 Vega...437
19.9 Rho...439
19.10 The realities of hedging...440
19.11 Scenario analysis...441
19.12 Extension of formulas...441
19.13 Portfolio insurance...444
19.14 Stock market volatility...446
Summary...446
Further reading...448
Practice questions...448
Further questions...450
Appendix: Taylor series expansions and hedge parameters...452
Chapter 20. Volatility smiles...453
20.1 Why the volatility smile is the same for calls and puts...453
20.2 Foreign currency options...455
20.3 Equity options...458
20.4 Alternative ways of characterizing the volatility smile...459
20.5 The volatility term structure and volatility surfaces...460
20.6 Greek letters...461
20.7 The role of the model...462
20.8 When a single large jump is anticipated...462
Summary...464
Further reading...465
Practice questions...465
Further questions...467
Appendix: Determining implied risk-neutral distributions from volatility smiles...469
Chapter 21. Basic numerical procedures...472
21.1 Binomial trees...472
21.2 Using the binomial tree for options on indices, currencies, and futures contracts...480
21.3 Binomial model for a dividend-paying stock...482
21.4 Alternative procedures for constructing trees...487

<!-- page 14 -->

21.5 Time-dependent parameters...490
21.6 Monte Carlo simulation...491
21.7 Variance reduction procedures...497
21.8 Finite difference methods...500
Summary...510
Further reading...511
Practice questions...512
Further questions...514
Chapter 22. Value at risk...516
22.1 The VaR measure...516
22.2 Historical simulation...519
22.3 Model-building approach...523
22.4 The linear model...526
22.5 The quadratic model...531
22.6 Monte Carlo simulation...533
22.7 Comparison of approaches...534
22.8 Stress testing and back testing...535
22.9 Principal components analysis...535
Summary...539
Further reading...539
Practice questions...540
Further questions...541
Chapter 23. Estimating volatilities and correlations...543
23.1 Estimating volatility...543
23.2 The exponentially weighted moving average model...545
23.3 The GARCH (1,1) model...547
23.4 Choosing between the models...548
23.5 Maximum likelihood methods...549
23.6 Using GARCH (1,1) to forecast future volatility...554
23.7 Correlations...557
23.8 Application of EWMA to four-index example...560
Summary...562
Further reading...562
Practice questions...562
Further questions...564
Chapter 24. Credit risk...566
24.1 Credit ratings...566
24.2 Historical default probabilities...567
24.3 Recovery rates...568
24.4 Estimating default probabilities from bond yield spreads...569
24.5 Comparison of default probability estimates...572
24.6 Using equity prices to estimate default probabilities...575
24.7 Credit risk in derivatives transactions...577
24.8 Default correlation...583
24.9 Credit VaR...586
Summary...589
Further reading...589
Practice questions...590
Further questions...591

<!-- page 15 -->

Chapter 25. Credit derivatives ……593
25.1 Credit default swaps ……594
25.2 Valuation of credit default swaps ……597
25.3 Credit indices ……601
25.4 The use of fixed coupons ……602
25.5 CDS forwards and options ……603
25.6 Basket credit default swaps ……603
25.7 Total return swaps ……603
25.8 Collateralized debt obligations ……605
25.9 Role of correlation in a basket CDS and CDO ……607
25.10 Valuation of a synthetic CDO ……607
25.11 Alternatives to the standard market model ……614
Summary ……616
Further reading ……616
Practice questions ……617
Further questions ……618
Chapter 26. Exotic options ……620
26.1 Packages ……620
26.2 Perpetual American call and put options ……621
26.3 Nonstandard American options ……622
26.4 Gap options ……623
26.5 Forward start options ……624
26.6 Cliquet options ……624
26.7 Compound options ……624
26.8 Chooser options ……625
26.9 Barrier options ……626
26.10 Binary options ……628
26.11 Lookback options ……629
26.12 Shout options ……631
26.13 Asian options ……631
26.14 Options to exchange one asset for another ……633
26.15 Options involving several assets ……634
26.16 Volatility and variance swaps ……635
26.17 Static options replication ……638
Summary ……640
Further reading ……641
Practice questions ……641
Further questions ……643
Chapter 27. More on models and numerical procedures ……646
27.1 Alternatives to Black–Scholes–Merton ……647
27.2 Stochastic volatility models ……652
27.3 The IVF model ……654
27.4 Convertible bonds ……655
27.5 Path-dependent derivatives ……658
27.6 Barrier options ……662
27.7 Options on two correlated assets ……665
27.8 Monte Carlo simulation and American options ……668
Summary ……672
Further reading ……673
Practice questions ……674
Further questions ……675

<!-- page 16 -->

Chapter 28. Martingales and measures ...677
28.1 The market price of risk ...678
28.2 Several state variables ...681
28.3 Martingales ...682
28.4 Alternative choices for the numeraire ...683
28.5 Extension to several factors ...687
28.6 Black's model revisited ...688
28.7 Option to exchange one asset for another ...689
28.8 Change of numeraire ...690
Summary ...691
Further reading ...692
Practice questions ...692
Further questions ...694
Chapter 29. Interest rate derivatives: The standard market models ...695
29.1 Bond options ...695
29.2 Interest rate caps and floors ...700
29.3 European swap options ...706
29.4 OIS discounting ...710
29.5 Hedging interest rate derivatives ...710
Summary ...711
Further reading ...712
Practice questions ...712
Further questions ...714
Chapter 30. Convexity, timing, and quanto adjustments ...715
30.1 Convexity adjustments ...715
30.2 Timing adjustments ...719
30.3 Quantos ...721
Summary ...724
Further reading ...724
Practice questions ...724
Further questions ...726
Appendix: Proof of the convexity adjustment formula ...727
Chapter 31. Interest rate derivatives: Models of the short rate ...728
31.1 Background ...728
31.2 Equilibrium models ...729
31.3 No-arbitrage models ...736
31.4 Options on bonds ...741
31.5 Volatility structures ...742
31.6 Interest rate trees ...743
31.7 A general tree-building procedure ...745
31.8 Calibration ...754
31.9 Hedging using a one-factor model ...756
Summary ...757
Further reading ...757
Practice questions ...758
Further questions ...760
Chapter 32. HJM, LMM, and multiple zero curves ...762
32.1 The Heath, Jarrow, and Morton model ...762
32.2 The LIBOR market model ...765
32.3 Handling multiple zero curves ...775
32.4 Agency mortgage-backed securities ...777

<!-- page 17 -->

Chapter 33. Swaps Revisited ……………………………782
33.1 Variations on the vanilla deal ………………………782
33.2 Compounding swaps ………………………784
33.3 Currency swaps ………………………785
33.4 More complex swaps ………………………786
33.5 Equity swaps ………………………789
33.6 Swaps with embedded options ………………………791
33.7 Other swaps ……………………………………………793
Summary ………………………………………………………794
Further reading ……………………………………………795
Practice questions ……………………………………………795
Further questions ……………………………………………796
Chapter 34. Energy and commodity derivatives ………………………797
34.1 Agricultural commodities ………………………797
34.2 Metals ………………………………………………………798
34.3 Energy products …………………………………799
34.4 Modeling commodity prices ………………………801
34.5 Weather derivatives …………………………………807
34.6 Insurance derivatives …………………………………808
34.7 Pricing weather and insurance derivatives ……………808
34.8 How an energy producer can hedge risks ………………………810
Summary ………………………………………………………811
Further reading ………………………………………………………811
Practice questions ………………………………………………………812
Further questions ………………………………………………………813
Chapter 35. Real options ……………………………………………814
35.1 Capital investment appraisal ………………………814
35.2 Extension of the risk-neutral valuation framework ……………815
35.3 Estimating the market price of risk ………………………817
35.4 Application to the valuation of a business ………………………818
35.5 Evaluating options in an investment opportunity ……………818
Summary ………………………………………………………825
Further reading ………………………………………………………825
Practice questions ………………………………………………………826
Further questions ………………………………………………………826
Chapter 36. Derivatives mishaps and what we can learn from them ………………………828
36.1 Lessons for all users of derivatives ………………………828
36.2 Lessons for financial institutions ………………………832
36.3 Lessons for nonfinancial corporations ………………………837
Summary ………………………………………………………839
Further reading ………………………………………………………839
Glossary of terms ………………………………………………………840
DerivaGem software ………………………………………………………862
Major exchanges trading futures and options ………………………867
Tables for $N(x)$ ………………………………………………………868
Author index ………………………………………………………870
Subject index ………………………………………………………874

<!-- page 18 -->

# BUSINESS SNAPSHOTS

1.1 The Lehman Bankruptcy ... 26
1.2 Systemic Risk ... 27
1.3 Hedge Funds ... 34
1.4 SocGen's Big Loss in 2008... 40
2.1 The Unanticipated Delivery of a Futures Contract. ... 47
2.2 Long-Term Capital Management's Big Loss ... 56
3.1 Hedging by Gold Mining Companies ... 76
3.2 Metallgesellschaft: Hedging Gone Awry ... 91
4.1 Orange County's Yield Curve Plays ... 111
4.2 Liquidity and the 2007-2009 Financial Crisis ... 120
5.1 Kidder Peabody's Embarrassing Mistake. ... 131
5.2 A Systems Error?... 136
5.3 The CME Nikkei 225 Futures Contract ... 138
5.4 Index Arbitrage in October 1987. ... 139
6.1 Day Counts Can Be Deceptive ... 155
6.2 The Wild Card Play ... 161
6.3 Asset-Liability Management by Banks. ... 169
7.1 Extract from Hypothetical Swap Confirmation. ... 182
7.2 The Hammersmith and Fulham Story ... 199
8.1 The Basel Committee ... 218
9.1 What Is the Risk-Free Rate? ... 223
10.1 Gucci Group's Large Dividend. ... 244
10.2 Tax Planning Using Options ... 250
11.1 Put-Call Parity and Capital Structure ... 266
12.1 Losing Money with Box Spreads ... 285
12.2 How to Make Money from Trading Straddles. ... 290
15.1 Mutual Fund Returns Can be Misleading ... 348
15.2 What Causes Volatility? ... 351
15.3 Warrants, Employee Stock Options, and Dilution ... 362
17.1 Can We Guarantee that Stocks Will Beat Bonds in the Long Run? ... 398
19.1 Dynamic Hedging in Practice ... 440
19.2 Was Portfolio Insurance to Blame for the Crash of 1987? ... 447
20.1 Making Money from Foreign Currency Options. ... 457
20.2 Crashophobia ... 460
21.1 Calculating Pi with Monte Carlo Simulation ... 491
21.2 Checking Black-Scholes-Merton in Excel ... 494
22.1 How Bank Regulators Use VaR ... 517
24.1 Downgrade Triggers and Enron's Bankruptcy. ... 581
25.1 Who Bears the Credit Risk? ... 594
25.2 The CDS Market ... 596
26.1 Is Delta Hedging Easier or More Difficult for Exotics? ... 639
29.1 Put-Call Parity for Caps and Floors ... 702
29.2 Swaptions and Bond Options ... 707
30.1 Siegel's Paradox ... 723
32.1 IOs and POs ... 779
33.1 Hypothetical Confirmation for Nonstandard Swap ... 783
33.2 Hypothetical Confirmation for Compounding Swap ... 784
33.3 Hypothetical Confirmation for an Equity Swap ... 790
33.4 Procter and Gamble's Bizarre Deal ... 794
35.1 Valuing Amazon.com ... 819
36.1 Big Losses by Financial Institutions ... 829
36.2 Big Losses by Nonfinancial Organizations ... 830

<!-- page 19 -->

# TECHNICAL NOTES

Available at www.pearsonglobaleditions.com/hull

1. Convexity Adjustments to Eurodollar Futures

2. Properties of the Lognormal Distribution

3. Warrant Valuation When Value of Equity plus Warrants Is Lognormal

4. Exact Procedure for Valuing American Calls on Stocks Paying a Single Dividend

5. Calculation of the Cumulative Probability in a Bivariate Normal Distribution

6. Differential Equation for Price of a Derivative on a Stock Paying a Known Dividend Yield

7. Differential Equation for Price of a Derivative on a Futures Price

8. Analytic Approximation for Valuing American Options

9. Generalized Tree-Building Procedure

10. The Cornish–Fisher Expansion to Estimate VaR

11. Manipulation of Credit Transition Matrices

12. Calculation of Cumulative Noncentral Chi-Square Distribution

13. Efficient Procedure for Valuing American-Style Lookback Options

14. The Hull–White Two-Factor Model

15. Valuing Options on Coupon-Bearing Bonds in a One-Factor Interest Rate Model

16. Construction of an Interest Rate Tree with Nonconstant Time Steps and Nonconstant Parameters

17. The Process for the Short Rate in an HJM Term Structure Model

18. Valuation of a Compounding Swap

19. Valuation of an Equity Swap

20. Changing the Market Price of Risk for Variables That Are Not the Prices of Traded Securities

21. Hermite Polynomials and Their Use for Integration

22. Valuation of a Variance Swap

23. The Black, Derman, Toy Model

24. Proof that Forward and Futures Prices are Equal When Interest Rates Are Constant

25. A Cash-Flow Mapping Procedure

26. A Binomial Measure of Credit Correlation

27. Calculation of Moments for Valuing Asian Options

28. Calculation of Moments for Valuing Basket Options

29. Proof of Extensions to Itô's Lemma

30. The Return of a Security Dependent on Multiple Sources of Uncertainty

31. Properties of Ho-Lee and Hull-White Interest Rate Models

<!-- page 20 -->

# Preface

It is sometimes hard for me to believe that the first edition of this book, published in 1988, was only 330 pages and 13 chapters long. The book has grown and been adapted to keep up with the fast pace of change in derivatives markets.

Like earlier editions, this book serves several markets. It is appropriate for graduate courses in business, economics, and financial engineering. It can be used on advanced undergraduate courses when students have good quantitative skills. Many practitioners who are involved in derivatives markets also find the book useful. I am delighted that half the purchasers of the book are analysts, traders, and other professionals who work in derivatives and risk management.

One of the key decisions that must be made by an author who is writing in the area of derivatives concerns the use of mathematics. If the level of mathematical sophistication is too high, the material is likely to be inaccessible to many students and practitioners. If it is too low, some important issues will inevitably be treated in a rather superficial way. I have tried to be particularly careful about the way I use both mathematics and notation in the book. Nonessential mathematical material has been either eliminated or included in end-of-chapter appendices and the technical notes on my website. Concepts that are likely to be new to many readers have been explained carefully and many numerical examples have been included.

Options, Futures, and Other Derivatives can be used for a first course in derivatives or for a more advanced course. There are many different ways it can be used in the classroom. Instructors teaching a first course in derivatives are likely to want to spend most classroom time on the first half of the book. Instructors teaching a more advanced course will find that many different combinations of chapters in the second half of the book can be used. I find that the material in Chapter 36 works well at the end of either an introductory or an advanced course.

# What's New in the Ninth Edition?

Material has been updated and improved throughout the book. The changes in the ninth edition include:

1. New material at various points in the book on the industry's use of overnight indexed swap (OIS) rates for discounting.

2. A new chapter early in the book discussing discount rates, credit risk, and funding costs.

3. New material on the regulation of over-the-counter derivatives markets.

4. More discussion of central clearing, margin requirements, and swap execution facilities.

<!-- page 21 -->

5. Coverage of products such as DOOM options and CEBOs offered by the CBOE.

6. New nontechnical explanation of the terms in the Black–Scholes–Merton formulas.

7. Coverage of perpetual options and other perpetual derivatives.

8. Expansion and updating of the material on credit risk and credit derivatives with the key products and key issues being introduced early in the book.

9. More complete coverage of one-factor equilibrium models of the term structure

10. New release of DerivaGem with many new features (see below).

11. Improvements to the Test Bank, which is available to adopting instructors.

12. Many new end-of-chapter problems.

# DerivaGem Software

DerivaGem 3.00 is included with this book. This consists of two Excel applications: the Options Calculator and the Applications Builder. The Options Calculator consists of easy-to-use software for valuing a wide range of options. The Applications Builder consists of a number of Excel functions from which users can build their own applications. A number of sample applications enabling students to explore the properties of options and use different numerical procedures are included. The Applications Builder software allows more interesting assignments to be designed. Students have access to the code for the functions.

DerivaGem 3.00 includes many new features. European options can be valued using the CEV, Merton mixed-jump diffusion, and variance gamma models, which are discussed in Chapter 27. Monte Carlo experiments can be run. LIBOR and OIS zero curves can be calculated from market data. Swaps and bonds can be valued. When swaps, caps, and swaptions are valued, either OIS or LIBOR discounting can be used.

The software is described more fully at the end of the book. The software is available for download from www.pearsonhighered.com/hull.

# Slides

Several hundred PowerPoint slides can be downloaded from Pearson's Instructor Resource Center or from my website. Instructors who adopt the text are welcome to adapt the slides to meet their own needs.

# Instructor's Manual

The Instructor’s Manual is made available online to adopting instructors by Pearson. It contains solutions to all questions (both Further Questions and Practice Questions), notes on the teaching of each chapter, Test Bank questions, notes on course organization, and some relevant Excel worksheets.

# Technical Notes

Technical Notes are used to elaborate on points made in the text. They are referred to in the text and can be downloaded from:

www.pearsonglobaleditions.com/hull

By not including the Technical Notes in the book, I am able to streamline the presentation of material so that it is more student-friendly.

<!-- page 22 -->

# Acknowledgments

Many people have played a part in the development of successive editions of this book. Indeed, the list of people who have provided me with feedback on the book is now so long that it is not possible to mention everyone. I have benefited from the advice of many academics who have taught from the book and from the comments of many derivatives practitioners. I would like to thank the students on my courses at the University of Toronto who have made many suggestions on how the material can be improved. Eddie Mizzi from The Geometric Press did an excellent job editing the final manuscript and handling page composition. Emilio Barone from Luiss Guido Carli University in Rome provided many detailed comments.

Alan White, a colleague at the University of Toronto, deserves a special acknowledgment. Alan and I have been carrying out joint research and consulting in the areas of derivatives and risk management for about 30 years. During that time, we have spent many hours discussing key issues. Many of the new ideas in this book, and many of the new ways used to explain old ideas, are as much Alan's as mine. Alan has done most of the development work on the DerivaGem software.

Special thanks are due to many people at Pearson, particularly Donna Battista, Alison Kalil, and Erin McDonagh, for their enthusiasm, advice, and encouragement. I welcome comments on the book from readers. My e-mail address is:

hull@rotman.utoronto.ca

John Hull

Joseph L. Rotman School of Management

University of Toronto

<!-- page 23 -->

This page intentionally left blank
