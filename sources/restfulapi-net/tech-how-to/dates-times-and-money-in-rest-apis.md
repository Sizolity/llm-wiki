<!-- 来源: https://restfulapi.net/dates-times-and-money-in-rest-apis/ | 分类: Tech – How To | 原站标题: Handling Dates, Times and Money in REST APIs | 发布: 2026-09-30 | 更新: 2026-10-03 -->

# Handling Dates, Times and Money in REST APIs

Handling dates, times and money in a REST API means choosing one exact, documented format for every field of these kinds, so that every client reads the same value in the same way. These fields fail more often than any other, because a value such as *10/30/2026* or *1234.5* looks clear to the person who wrote it but can mean different things to a client in another country, time zone or currency. The fix is to decide what a field means first, and then pick the format that carries that meaning: a UTC timestamp for a moment, a plain date for a calendar day, a decimal string or whole number for money, always with its currency code.

In this guide we take dates and times first and money second. For each one we list the problems that show up in real APIs, and then we solve them one by one, with JSON examples, Java and JavaScript code, and a JSON Schema that checks the formats for us.

Near the end, an invoice brings every rule together, and a table maps common symptoms to their cause. These choices fit the general advice in our [REST API best practices](https://restfulapi.net/rest-api-best-practices/), and they matter again when you add date ranges to [pagination, sorting and filtering](https://restfulapi.net/api-pagination-sorting-filtering/).

## 1. Dates and Times

A date or time field can describe four different things: an exact moment, a day on the calendar, a planned local event, or a length of time. Most bugs come from sending one of these as if it were another, so we start by naming the problems and then give each kind its own format.

### 1.1. How Date and Time Fields Break

All of the problems below share one root cause. The API sends a value without saying exactly what it means, so each client has to guess, and different clients guess differently.

- Locale-style text such as *10/30/2026* or *30.10.2026* depends on the reader. A client that expects day first, as many European clients do, sees a 30th month and rejects the value.

- A timestamp without an offset, such as *2026-09-30T14:05:12*, lets each client apply its own time zone. Two clients can then disagree by several hours about the same moment.

- A calendar day sent as a timestamp, such as a due date of *2026-10-30T00:00:00Z*, gets converted to local time. A customer in Los Angeles then sees October 29, one day too early.

- A future event stored only as a UTC instant moves when daylight saving time (DST) starts or ends. DST is the practice of moving clocks forward in spring and back in autumn.

- Some local times around a DST change are missing or doubled. In New York, 02:30 on March 8, 2026 never happens, and 01:30 on November 1, 2026 happens twice, first at -04:00 and then at -05:00.

- A duration sent as a bare number, such as *30*, hides its unit. The reader cannot tell seconds from minutes or days.

- An epoch number counts seconds or milliseconds since January 1, 1970 UTC, but the value does not say which. A signed 32-bit count of seconds also runs out on January 19, 2038.

- HTTP headers and JSON bodies use different date formats. Copying one format into the other place produces values that parsers reject.

### 1.2. Exact Moments as RFC 3339 Timestamps in UTC

An exact moment is something that happened, or will happen, at one instant for the whole world, such as the time an invoice was created or a payment cleared. For these fields we use the timestamp format of [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339). It is a strict subset of the international ISO 8601 standard (see the [ISO 8601 overview](https://en.wikipedia.org/wiki/ISO_8601)), and JSON Schema calls it *date-time*.

![The parts of an RFC 3339 timestamp: date, T separator, time, optional fraction and the Z for UTC](../images/1fe505bf4a-rfc-3339-timestamp-anatomy.png)

Every part of the timestamp is fixed, and the final Z or offset is what removes all guessing about the time zone.

Four rules keep these timestamps safe for every client.

- End every timestamp with *Z*, which means UTC, or with an explicit offset such as *+05:30*. Without one, the client has to guess.

- Store and send instants in UTC. The [Zalando RESTful API Guidelines](https://opensource.zalando.com/restful-api-guidelines/) ask for the same, because teams often confuse an offset with a time zone.

- Write the letters *T* and *Z* in upper case. RFC 3339 also allows lower case and a space instead of *T*, but many parsers do not, and Zalando makes upper case mandatory.

- Pick one precision for fractions of a second, such as milliseconds, and state it in the documentation.

The table pairs the most common wrong values with the form that replaces them.

| Wrong value | Why it causes trouble | Right value |
| --- | --- | --- |
| “2026-09-30 10:05” | It has no zone and a space instead of T. | “2026-09-30T14:05:12Z” |
| “created”: 1790000000 | The unit, seconds or milliseconds, is unknown. | An RFC 3339 string |
| “10/30/2026” | The order of day and month depends on the reader. | “2026-10-30” for a calendar day |

### 1.3. Calendar Days Without a Time

Some values are not moments at all. A due date, a birthday or a public holiday names a box on the calendar, and that box is the same for everyone, wherever they live.

For these fields we send only the date part of RFC 3339, such as *2026-10-30*, which JSON Schema calls *date*. A plain date has no time and no zone, so no client can shift it by accident. A customer in Los Angeles and a customer in Tokyo both see October 30. If the business rule is really “due by midnight in the merchant’s zone”, say that in the documentation, or send a separate timestamp for the deadline.

### 1.4. Future Local Events with a Time Zone Name

To solve the meeting problem, we first need two terms. An offset, such as *-04:00*, is a fixed number of hours from UTC. A time zone is a set of rules that decides which offset applies on which date: New York uses *-05:00* in winter and *-04:00* in summer.

Time zones have names in the IANA time zone database, written as Area/Location, for example *America/New_York* or *Asia/Kolkata*. The [IANA time zones page](https://www.iana.org/time-zones) publishes this database, and it gets updated several times in a typical year because governments change their rules.

For something in the past, a UTC instant is enough, because its offset can no longer change. For a future event at a local clock time, such as a weekly meeting at 09:00, the API should store the local time and the zone name. A date library then works out the UTC instant only when it is needed, using the rules that are current at that point.

![Four steps showing why a future local event needs a local time and a zone name instead of a stored UTC time](../images/322ed1a97e-dst-future-local-event.png)

A meeting saved as 14:00 UTC moves to 10:00 local time after the March clock change, while a local time plus a zone name stays at 09:00.

```text
{
  "title": "Weekly review",
  "starts_at_local": "2027-03-14T09:00:00",
  "time_zone": "America/New_York"
}
```

[RFC 9557](https://www.rfc-editor.org/rfc/rfc9557.html), published in 2024, offers a compact alternative. It adds the zone name in square brackets after an RFC 3339 timestamp, as in *2027-03-14T09:00:00-04:00[America/New_York]*. Check that your clients can parse the bracket form before you adopt it, because many older libraries cannot. Two separate fields work everywhere.

Two edge cases need a written rule. If a user picks a local time that does not exist, such as 02:30 on a spring-forward night, decide whether you move it forward or reject it. If the time happens twice in autumn, decide whether you take the earlier or the later offset. Java’s *ZonedDateTime*, for example, moves a missing time forward and picks the earlier offset for a doubled one.

### 1.5. Lengths of Time as ISO 8601 Durations

A length of time, such as a payment term or a timeout, belongs in an ISO 8601 duration. A duration starts with *P*, for period, and a *T* separates the date part from the time part. *PT30M* is thirty minutes, *P30D* is thirty days, and *P1DT3H* is one day and three hours. JSON Schema has a *duration* format for these strings.

Calendar units are not fixed lengths. A day can have 23 or 25 hours on a DST change, and a month has 28 to 31 days. When an API needs an exact length, such as a token lifetime, it should use hours, minutes and seconds. Days, months and years fit only when the field really means calendar time, such as “payable within 30 days”.

### 1.6. Epoch Numbers and Their Units

Some well-known APIs, Stripe among them, send times as Unix epoch numbers, the count of seconds since 1970-01-01 UTC. Epoch numbers are compact and fast to compare, but people misread them. For current dates, a 10-digit number holds seconds and a 13-digit number holds milliseconds. A client that mixes them up lands in January 1970 or tens of thousands of years in the future.

Old systems that keep seconds in a signed 32-bit integer also overflow at 03:14:07 UTC on January 19, 2038, as described in the article on the [Year 2038 problem](https://en.wikipedia.org/wiki/Year_2038_problem). For a new API we prefer readable RFC 3339 strings. If you must use numbers, put the unit in the field name, as in *created_at_ms*, and store them in 64-bit integers.

### 1.7. The Separate Date Format of HTTP Headers

HTTP headers have their own date format, and it does not match the one we use in JSON. The headers *Date*, *Last-Modified*, *Expires* and *Retry-After* use the HTTP-date format from [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html), which looks like *Sun, 06 Nov 1994 08:49:37 GMT* and is always in GMT. *Retry-After* may also hold a number of seconds instead of a date.

So the rule has two halves: HTTP-date in headers, RFC 3339 in bodies. Most frameworks write header dates for you, so the usual bug is a developer copying a header value into a JSON field by hand.

### 1.8. Reading and Writing Dates in Java and JavaScript

In Java, the *java.time* package has one class for each kind of value from this section. *Instant* holds a moment, *LocalDate* holds a calendar day, *Duration* and *Period* hold lengths of time, and *ZonedDateTime* holds a local time together with its zone. Avoid the old *java.util.Date* and *SimpleDateFormat* classes in new code.

```text
Instant issuedAt   = Instant.parse("2026-09-30T14:05:12Z");
LocalDate dueDate  = LocalDate.parse("2026-10-30");
Duration terms     = Duration.parse("PT48H");
ZonedDateTime meet = ZonedDateTime.of(
    LocalDateTime.parse("2027-03-14T09:00:00"), ZoneId.of("America/New_York"));
```

In JavaScript, the built-in [Date object](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date) has three traps. A date-only string is read as UTC, a date-time string without an offset is read as local time, and months count from zero. The snippets in this guide are short sketches that we have not executed, so try them in a test project before you rely on them.

```text
// Risky: the same API value is read in two different ways
new Date("2026-10-30");           // date only: read as midnight UTC
new Date("2026-10-30T09:00:00");  // no offset: read as local time
new Date(2026, 9, 30);            // months count from 0, so 9 means October

// Safer: send instants as UTC strings, keep calendar days as plain text
const issuedAt = new Date().toISOString();  // ends with Z
const dueDate = "2026-10-30";               // display it, do not convert it
```

The newer [Temporal API](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Temporal) has separate types for instants, plain dates and zoned date-times, much like *java.time*. When we checked MDN on October 2, 2026, it still marked Temporal as limited availability, so web clients need a polyfill for now.

## 2. Money

Money fields break for a different reason than dates, but the pattern is familiar: the API leaves out the precision, the currency or the rounding rule, and each client fills the gap in its own way. Again we list the problems first and then fix them.

### 2.1. How Money Fields Break

Each of these mistakes looks harmless in a single test call. They show up later, in monthly totals, in another currency or in an audit.

- Floating point numbers, the default number type in JSON parsers and in JavaScript, cannot store most decimal fractions exactly. In JavaScript, *0.1 + 0.2* gives *0.30000000000000004*, and sums of thousands of prices drift away from the accounting system.

- Currencies have different numbers of decimal places. The Japanese yen has none, the US dollar has two and the Kuwaiti dinar has three. A client that always divides by 100 shows 1,500 yen as 15.00 yen.

- An amount without a currency code, such as *“amount”: 1234.50*, does not say whether the customer owes dollars, euros or rupees.

- A formatted string such as *“$1,234.50”* mixes the value with one locale’s display rules. A client in another locale cannot parse it reliably.

- Rounding at every step, or with different rules in different services, leaves the invoice, the payment provider and the ledger one cent apart.

- A converted amount without its exchange rate and the rate’s time cannot be checked later, because rates change many times a day.

### 2.2. Why Floating Point Is the Wrong Type for Money

Computers store floating point numbers in binary. The decimal 0.1 has no exact binary form, in the same way that one third has no exact decimal form, so the computer keeps a close approximation. One error is tiny. Money, however, gets added, multiplied and compared millions of times, and finance teams expect results that match to the cent.

So an API should never send money as a JSON floating point number, and server code should never calculate with *float* or *double*. JSON itself does allow exact decimals in the text, but most parsers turn them into floats the moment they read them, so the safety depends on every client. A string or an integer removes that risk.

![Why floating point is wrong for money, and two safe options: integer minor units or a decimal string](../images/6e0f530309-floating-point-vs-minor-units.png)

A double drifts by tiny amounts, while integer minor units and decimal strings keep every cent exact.

### 2.3. Integer Minor Units or Decimal Strings

Minor units are the smallest unit of a currency, such as cents for the US dollar. There are two safe ways to send an amount, and both put the currency code right next to it.

| Format | Example | Strength | What to watch |
| --- | --- | --- | --- |
| Integer minor units plus a currency code | “amount”: 8900, “currency”: “USD” | Exact, and simple to add and compare. Stripe and Paddle send amounts in the smallest currency unit. | Clients must know how many decimals each currency has. |
| Decimal string plus a currency code | “value”: “89.00”, “currency”: “USD” | Readable without extra knowledge. Zalando recommends a decimal amount with an ISO 4217 code. | Clients must parse it into a decimal type, never into a float. |

Pick one format for the whole API and document it once. Send the currency code with every amount, even when your business uses only one currency today. Leave display formatting, such as symbols and thousands separators, to the client, because it depends on the user’s locale.

### 2.4. Decimal Places for Each Currency

With minor units, the client needs to know the number of decimal places of each currency. The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) standard defines the three-letter currency codes and this number, called the minor unit exponent. Code should look the exponent up from the currency code instead of assuming a factor of 100. Stripe’s [currency documentation](https://docs.stripe.com/currencies) lists further special cases.

| Currency | Exponent | What 8900 in minor units means |
| --- | --- | --- |
| USD | 2 | 89.00 US dollars |
| JPY | 0 | 8,900 yen |
| KWD | 3 | 8.900 Kuwaiti dinars |

A payment provider may also use its own exponent for a currency. Stripe, for instance, documents a few currencies where its rules differ from ISO 4217, so read the provider’s table when you pass amounts to it.

### 2.5. One Rounding Rule, Applied at Agreed Points

Rounding errors add up when each service rounds on its own schedule. The cure is to keep full precision inside a calculation and to round only at points the API documents, such as the tax on one invoice line or the invoice total.

Choose one rounding mode and publish it. Rounding half up turns 2.345 into 2.35, while rounding half to even, also called banker’s rounding, turns it into 2.34. Both are valid, but every system that touches the amount must use the same one, or totals will differ by a cent.

### 2.6. Conversions That Carry Their Exchange Rate

When an API converts an amount between currencies, the response should hold four things: the original amount, the converted amount, the rate used and the time that rate was valid. With these four values, anyone can check the conversion later and get the same answer.

```text
{
  "amount":    { "value": "100.00", "currency": "EUR" },
  "converted": { "value": "108.20", "currency": "USD" },
  "rate": "1.0820",
  "rate_as_of": "2026-09-30T12:00:00Z"
}
```

The numbers in this example show the shape of the response. They are not real exchange rates.

### 2.7. Exact Amounts in Java and JavaScript

In Java, money belongs in a *BigDecimal* created from a string. The [BigDecimal documentation](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/math/BigDecimal.html) shows that *new BigDecimal(0.1)* holds 0.1000000000000000055511151231257827021181583404541015625, while *new BigDecimal(“0.1”)* holds exactly 0.1. Set the scale, meaning the number of decimal places, and the rounding mode explicitly.

```text
BigDecimal price = new BigDecimal("89.00");
BigDecimal tax   = price.multiply(new BigDecimal("0.0825"))
                        .setScale(2, RoundingMode.HALF_UP);   // 7.34
BigDecimal total = price.add(tax);                            // 96.34
```

Compare two *BigDecimal* values with *compareTo*, not *equals*, because *equals* treats 1.0 and 1.00 as different. Libraries such as Joda-Money and the JSR 354 money API add a currency type, but a small class that holds an amount and a currency code is often enough.

In JavaScript, keep amounts as integers or strings until the moment you show them, and use *Intl.NumberFormat* for display. For calculations on decimal strings, a decimal library is safer than *Number*.

```text
0.1 + 0.2;   // 0.30000000000000004, so never add prices as floats

// Keep the amount as integer minor units (or a string) until display
const total = { amount: 8900, currency: "USD" };

// Format only at the edge, for the reader's locale
const fmt = new Intl.NumberFormat("en-US", { style: "currency", currency: total.currency });
fmt.format(total.amount / 100);   // "$89.00"; the divisor depends on the currency
```

## 3. One Invoice That Follows Every Rule

When we add a new field, the first question is what the value means. The meaning then picks the format, as the overview shows.

![Five kinds of values and the format to use: moment, calendar day, future local event, duration and price](../images/d1dee4ae4c-choose-date-time-money-format.png)

Five meanings lead to five formats: a UTC timestamp, a plain date, a local time with a zone, a duration and an amount with its currency.

The invoice below applies every rule from the two sections above, so each field tells the client what it means through its format.

```text
{
  "id": "inv_1001",
  "issued_at": "2026-09-30T14:05:12Z",
  "due_date": "2026-10-30",
  "payment_terms": "P30D",
  "total": { "value": "1234.50", "currency": "USD" },
  "reminder": {
    "starts_at_local": "2026-10-23T09:00:00",
    "time_zone": "America/New_York"
  }
}
```

The moment of issue is a UTC timestamp, the due date is a calendar day, and the payment terms are a duration. The total is a decimal string with a currency code, and the reminder keeps a local time with its zone name.

A [JSON Schema](https://json-schema.org/understanding-json-schema/reference/string) lets us write these rules down and check requests against them. Keep in mind that many validators treat *format* as a note rather than a rule, unless you switch format checking on, so test that a wrong date really fails.

```text
{
  "type": "object",
  "properties": {
    "issued_at":     { "type": "string", "format": "date-time" },
    "due_date":      { "type": "string", "format": "date" },
    "payment_terms": { "type": "string", "format": "duration" },
    "total": {
      "type": "object",
      "required": ["value", "currency"],
      "properties": {
        "value":    { "type": "string", "pattern": "^-?[0-9]+([.][0-9]+)?$" },
        "currency": { "type": "string", "pattern": "^[A-Z]{3}$" }
      }
    }
  }
}
```

## 4. Date, Time and Money Bugs by Symptom

These bugs usually reach the team as a customer complaint, not as an error message. The table starts from what people report and points to the likely cause.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| A due date shows one day early for some customers. | The calendar day was sent as a midnight UTC timestamp. | Send a plain date such as “2026-10-30”. |
| Meetings move by one hour twice a year. | A future local event was stored as a UTC instant. | Store the local time and the IANA zone name. |
| Dates come back in 1970 or far in the future. | Seconds and milliseconds were mixed up. | Use RFC 3339 strings, or name the unit in the field. |
| Monthly totals are a cent or two off. | Amounts were added as floating point numbers, or rounded at different steps. | Use minor units or decimal types, and round once by a published rule. |
| A yen price shows as a tiny amount. | The client divided by 100 for every currency. | Read the exponent from the ISO 4217 code. |
| A client rejects some dates as invalid. | The API sent locale text such as 10/30/2026, or a space instead of T. | Send RFC 3339, and reject other formats with HTTP 400 and a clear message. |

## 5. Common Questions About Dates and Money in APIs

These questions come up often when teams settle their API conventions.

### 5.1. What Is the Best Date Format for a REST API?

Use RFC 3339, which is a strict form of ISO 8601. Send moments as UTC timestamps such as *2026-09-30T14:05:12Z* and calendar days as plain dates such as *2026-10-30*. Both sort correctly as text and parse in every mainstream language.

### 5.2. Should an API Store Money in Cents?

Integer minor units, such as cents, are a safe choice and many payment APIs use them. They only work if every client knows each currency’s exponent. If you prefer readable values, a decimal string with a currency code is equally safe. What matters is that you never use a float.

### 5.3. Should Every Timestamp Be in UTC?

Every moment should be stored and sent in UTC, and clients convert to local time for display. The exception is a future event at a local clock time, which needs the local time and the zone name instead.

## 6. Conclusion

Dates, times and money break when an API does not say what a value means. Give each field the format that matches its meaning: an RFC 3339 timestamp in UTC for a moment, a plain date for a calendar day, a local time plus an IANA zone name for a future local event, an ISO 8601 duration for a length of time, and integer minor units or a decimal string with an ISO 4217 code for money. Document these choices once, use them on every endpoint, and test with a customer whose time zone and currency differ from yours.

## 7. References

The standards and documentation below define the formats and behavior described in this guide.

- [RFC 3339: Date and Time on the Internet: Timestamps](https://www.rfc-editor.org/rfc/rfc3339)

- [RFC 9557: Date and Time on the Internet: Timestamps with Additional Information](https://www.rfc-editor.org/rfc/rfc9557.html)

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

- [JSON Schema: string formats](https://json-schema.org/understanding-json-schema/reference/string)

- [Zalando RESTful API Guidelines](https://opensource.zalando.com/restful-api-guidelines/)

- [ISO 8601 overview](https://en.wikipedia.org/wiki/ISO_8601)

- [ISO 4217 overview](https://en.wikipedia.org/wiki/ISO_4217)

- [Stripe: Supported currencies](https://docs.stripe.com/currencies)

- [IANA: Time zone database](https://www.iana.org/time-zones)

- [Year 2038 problem](https://en.wikipedia.org/wiki/Year_2038_problem)

- [Java BigDecimal documentation](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/math/BigDecimal.html)

- [MDN: JavaScript Date](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date)

- [MDN: Temporal](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Temporal)

Happy Learning !!
