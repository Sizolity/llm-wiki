<!-- 来源: https://restfulapi.net/jq-cheat-sheet/ | 分类: Resources | 原站标题: jq Cheat Sheet for REST API Responses | 发布: 2026-10-23 | 更新: 2026-10-23 -->

# jq Cheat Sheet for REST API Responses

*jq* is a widely used command-line utility for processing JSON data. **jq filters JSON input to produce modified JSON output, much as AWK, sed or grep process text.** In jq, programs consist of filters that can be combined in pipelines to extract fields, select records and transform their values.

Tasks that would otherwise require a script in Python, Ruby or JavaScript can often be handled with a single jq command. This makes jq useful for working with API responses and JSON configuration files in shell scripts and automated workflows.

For example, the following command reads a user’s JSON response and returns the `city` inside the `address` object:

```bash
curl -sS https://jsonplaceholder.typicode.com/users/1 | jq '.address.city'
# "Gwenborough"
```

We can install *jq* from the [official download page](https://jqlang.org/download/) and check the version with `jq --version`.

## 1. jq at a Glance

A jq filter describes what to keep or change in the input. Even `.` is a complete filter: it returns the value it receives. More involved expressions connect filters with pipes, passing each result from one stage to the next.

Run a filter against a file with `jq 'FILTER' response.json`, or omit the filename to read standard input. The reference image groups the main operations; the commands below show a few simple results before we work with a sample API response.

![jq reference covering navigation, arrays, filtering, transformation, aggregation, defaults, output formats and command-line options](../images/b0fca5add3-jq-rest-api-reference.svg)

```bash
jq --version
# jq-1.8.2

jq -n '2 + 3'
# 5

jq -nr '"hello" | ascii_upcase'
# HELLO
```

Commands below use Linux/macOS shell quoting. Windows users can run them in WSL; in PowerShell, use `jq.exe` and check quoting for your version. Saving a complex filter in `filter.jq` and running `jq -f filter.jq response.json` avoids nested shell quotes.

Save this example as `response.json`. The reference uses the same three records throughout:

```json
{
  "data": [
    {"id": 1, "name": "Ada", "active": true, "team": "api", "score": 8, "tags": ["rest", "json"]},
    {"id": 2, "name": "Lin", "active": false, "team": "web", "score": 3, "tags": []},
    {"id": 3, "name": "Sam", "active": true, "team": "api", "score": 5, "tags": ["json"]}
  ],
  "meta": {"total": 3, "next": null}
}
```

## 2. Inspect and Navigate JSON

A JSON response may contain an object, an array or a mixture of both. Start by finding out what is at the root and which keys it contains. From there, dot notation lets you move through objects, while indexes let you pick elements from arrays.

For the sample response, `.meta.total` reads a nested value and `.data[-1]` picks the last record. Keys containing punctuation need bracket notation, such as `.["content-type"]`, so jq treats the whole key as a name.

| Filter | Purpose |
| --- | --- |
| `.` | Return the input value; pretty-print with default output settings. |
| `type` | Report `object`, `array`, `string`, `number`, `boolean` or `null`. |
| `keys` | List an object’s keys in sorted order, or an array’s indexes. |
| `.meta.total` | Read a nested field. |
| `.data[0]` / `.data[-1]` | Read the first or last array element. |
| `.data[0:2]` | Slice an array; the end index is excluded. |
| `.["content-type"]` | Read a key containing punctuation. |
| `length` | Count array elements or object keys; for a string, count Unicode code points. |
| `has("data")` | Test whether an object contains a key. |

```bash
jq 'type' response.json
# "object"

jq -c 'keys' response.json
# ["data","meta"]

jq '.meta.total' response.json
# 3

jq -r '.data[-1].name' response.json
# Sam
```

Check the response shape before choosing a filter. A root array uses `.[]`; this response wraps its records in `.data`, so iteration starts with `.data[]`. Also, `.meta.total` is a server-provided total, while `.data | length` counts only this response’s records. Those counts can differ with [API pagination](https://restfulapi.net/api-pagination-sorting-filtering/).

## 3. Iterate, Collect and Reshape

Often, an API returns more fields than you need. jq can extract a list of names, build smaller objects or rename fields for another program. The important choice is whether the result should be one array or a series of separate values.

The iterator `.[]` produces one result for each array element. Surrounding a filter with brackets collects its results into an array; `map(...)` offers a convenient way to transform an array’s elements. This is why `.data[].name` and `[.data[].name]` contain the same names but have different output shapes.

| Filter | Purpose |
| --- | --- |
| `.data[]` | Emit each record as a separate value. |
| `.data[].name` | Emit each name separately. |
| `[.data[].name]` | Collect the names into one array. |
| `.data \| map(.name)` | Transform every record and return an array. |
| `.data[] \| {id, name}` | Emit smaller objects containing selected fields. |
| `.data \| map({id, label: .name})` | Select fields and rename a field. |
| `.data \| map(del(.tags))` | Return records without the `tags` field. |
| `.meta, .data[0]` | Emit two results from the same input. |

```bash
jq -r '.data[].name' response.json
# Ada
# Lin
# Sam

jq -c '[.data[].name]' response.json
# ["Ada","Lin","Sam"]

jq -c '.data | map({id, label: .name})' response.json
# [{"id":1,"label":"Ada"},{"id":2,"label":"Lin"},{"id":3,"label":"Sam"}]
```

Use the form your next program expects: three JSON strings are different from one JSON array containing three strings. These transformations write a result; they do not update the saved file or the API.

## 4. Filter Records and Test Conditions

To find particular records, describe the condition with `select(...)`. A matching record passes through unchanged; a record that does not match produces no output. You can combine conditions with `and` or `or`, or test the contents of a nested array.

Sometimes you need an answer rather than a list of records. For example, “does any user have an active account?” returns one boolean with `any(...)`. Use `all(...)` when every record must meet a condition.

| Filter | Purpose |
| --- | --- |
| `.data[] \| select(.active == true)` | Emit active records. |
| `.data \| map(select(.score >= 5))` | Keep matching records in an array. |
| `select(.team == "api" and .active == true)` | Require both conditions. |
| `select(.score < 5 or .team == "web")` | Accept either condition. |
| `select(.tags \| index("json"))` | Keep records whose tags contain `json`. |
| `.data \| any(.active == true)` | Test whether at least one record is active. |
| `.data \| all(has("id"))` | Test whether every record has an ID field. |
| `select(.name \| startswith("A"))` | Match a string prefix. |

```bash
jq -r '.data[] | select(.active == true) | .name' response.json
# Ada
# Sam

jq -c '.data | map(select(.score >= 5)) | map(.id)' response.json
# [1,3]

jq -c '.data | map(select(.tags | index("json"))) | map(.name)' response.json
# ["Ada","Sam"]

jq '.data | all(has("id"))' response.json
# true
```

`select(.active)` tests truthiness, not field existence. A legitimate `false` is discarded. Use `has("active")` when the question is whether the key exists. In jq, only `false` and `null` are falsey; `0`, `""` and `[]` are truthy. On an empty array, `all(...)` is true and `any(...)` is false.

## 5. Sort, Group and Aggregate

Once you have the records you need, jq can arrange them into a useful summary. You might rank users by score, find the highest value or count how many records belong to each team. These operations work on an array, so begin with `.data` rather than emitting its records with `.data[]`.

`sort_by(...)` chooses the ordering field, while `group_by(...)` builds an array of groups. For totals, `add` combines an array of numbers. A `reduce` expression gives you more control by starting with an initial value and updating it for each record.

| Filter on an array | Purpose |
| --- | --- |
| `sort` | Sort values using jq’s ordering rules. |
| `sort_by(.score)` | Sort records by score. |
| `sort_by(.score) \| reverse` | Sort in descending order. |
| `min_by(.score)` / `max_by(.score)` | Find the record with the lowest or highest score. |
| `group_by(.team)` | Return an array of groups sharing the same team. |
| `unique` / `unique_by(.team)` | Remove duplicate values or keep one record per team. |
| `map(.score) \| add` | Add the scores. An empty input array produces `null`. |
| `reduce .[] as $r (0; . + $r.score)` | Sum scores with an explicit initial value of zero. |

```bash
jq -c '.data | sort_by(.score) | map(.name)' response.json
# ["Lin","Sam","Ada"]

jq -c '.data | max_by(.score) | {name, score}' response.json
# {"name":"Ada","score":8}

jq '.data | map(.score) | add' response.json
# 16

jq -c '.data | group_by(.team) | map({team: .[0].team, count: length})' response.json
# [{"team":"api","count":2},{"team":"web","count":1}]
```

Strings and numbers sort differently. If an API returns numeric strings, convert deliberately with `tonumber` before sorting. `sort_by` and `group_by` require the array in memory; they do not aggregate records across pages you have not fetched.

## 6. Missing Fields, Null, False and Empty Output

An absent field, an explicit `null` and a boolean `false` can mean different things in an API. For example, `active: false` may describe a disabled account, while a missing `active` field may mean the response does not include account status. Reading the field alone is not enough to distinguish every case.

jq provides presence checks, fallback values and optional access, but they solve different problems. In particular, `//` replaces both `null` and `false`. Choose a null-only condition when a valid false value must survive the transformation.

| Expression | Behavior |
| --- | --- |
| `.missing` | Produces `null` when the key is absent from an object. |
| `has("missing")` | Distinguishes an absent key from a present key whose value is `null`. |
| `.meta.next // "end"` | Uses the fallback for `null` or `false`. |
| `if . == null then true else . end` | Replaces only `null`, preserving `false`. |
| `.items[]?` | Suppresses errors during optional iteration; it can produce no values. |
| `empty` | Produces no value, rather than JSON `null` or `[]`. |
| `try tonumber catch null` | Converts a value or returns `null` when conversion fails. |

```bash
jq '.meta.next // "end"' response.json
# "end"

jq '.data[1].active // true' response.json
# true

jq '.data[1].active | if . == null then true else . end' response.json
# false

jq '.meta | [has("next"), has("previous")]' -c response.json
# [true,false]
```

The second command replaces an existing `false`, which can change the meaning of a feature flag. Use defaults and optional operators when absence is allowed. Applying them everywhere can conceal a changed response structure or malformed data.

## 7. Strings, Numbers and Updates

Response values sometimes need a small conversion before you can use them. A score might arrive as a string, a label might need uppercase letters or a field might contain JSON encoded inside a string. jq has filters for these conversions as well as string matching and replacement.

You can also assign or update fields in the generated result. For example, `.score += 1` adds one, and `.name |= ascii_upcase` applies a filter to the current name. The input file stays unchanged unless you separately save and replace it.

| Filter | Purpose |
| --- | --- |
| `ascii_upcase` / `ascii_downcase` | Change the case of ASCII letters. |
| `split(",")` / `join(",")` | Split a string or join an array of strings. |
| `test("^A")` | Test a regular expression. |
| `gsub("old"; "new")` | Replace all regex matches. |
| `tonumber` / `tostring` | Convert a value to a number or string. |
| `fromjson` / `tojson` | Parse JSON text or encode a value as JSON text. |
| `.score += 1` | Add one to a field in the output. |
| `.name \|= ascii_upcase` | Transform a field using its current value. |
| `del(.tags)` | Remove a field from the output. |

```bash
jq -c '.data | map(.name | ascii_upcase)' response.json
# ["ADA","LIN","SAM"]

jq -c '.data[0].tags | join(",")' response.json
# "rest,json"

jq -c '.data[0] | {id, score} | .score += 1' response.json
# {"id":1,"score":9}

jq -n '"42" | tonumber'
# 42
```

Update operators change the generated output, not the source file. Never redirect a transformation back into its input file with `jq ... response.json > response.json`: the shell can truncate the file before jq reads it. Use a separate output file.

## 8. Output Formats and Command-Line Options

The same filter can produce output for a person, another JSON processor or a spreadsheet. jq normally prints formatted JSON, including quotes around strings. Use raw output for plain text, compact output for one JSON value per line and CSV or TSV encoding for rows of fields.

Some command-line options change how jq reads data instead. `-R` reads text lines, `-s` collects input values into an array and `-n` runs a filter without reading input. Changing the input mode can change what your filter receives.

| Option or filter | Purpose |
| --- | --- |
| `-r` / `--raw-output` | Print result strings without JSON quotes. Other types remain JSON. |
| `-c` / `--compact-output` | Print each JSON result on one line. |
| `-S` / `--sort-keys` | Sort object keys in output. |
| `-M` / `--monochrome-output` | Disable color codes. |
| `-n` / `--null-input` | Run the filter without reading input. |
| `-R` / `--raw-input` | Read each input line as a string. |
| `-s` / `--slurp` | Collect all input JSON values into an array before filtering. |
| `-f filter.jq` | Read the filter from a file. |
| `@csv` / `@tsv` | Encode an array as a CSV or TSV row. Use `-r` for text output. |
| `@uri` | Percent-encode a string as a URI component. |
| `--unbuffered` | Flush after each output JSON value. |

```bash
jq -r '(["id","name","score"], (.data[] | [.id,.name,.score])) | @csv' response.json
# "id","name","score"
# 1,"Ada",8
# 2,"Lin",3
# 3,"Sam",5

jq -n -c '[1,2] | .[]'
# 1
# 2

jq -n -r '"red shoes" | @uri'
# red%20shoes
```

Use `@csv` rather than joining fields with commas: quoting and embedded commas need proper escaping. CSV escaping does not prevent spreadsheet formulas in untrusted cell values. Also, `-s` loads all input values into memory. jq’s `--stream` parses path/value events instead and requires filters written for that event format.

## 9. Variables, Arguments and Multiple Inputs

A reusable filter should accept values such as a team name or minimum score without needing its source text edited. `--arg` and `--argjson` pass those values into named variables. The former always supplies a string; the latter parses a JSON value, so it can preserve numbers, booleans, arrays and objects.

Within a filter, `as $name` stores a value for use later in the expression. For larger jobs, jq can read additional files, process several inputs and load a filter from a `.jq` file. These features help keep a growing transformation readable instead of turning it into a long shell command.

| Feature | Purpose |
| --- | --- |
| `--arg team api` | Bind `$team` to the string `"api"`. |
| `--argjson minimum 5` | Bind `$minimum` to the JSON number `5`. |
| `.meta.total as $total` | Save a value while retaining the current input. |
| `--slurpfile extra extra.json` | Read JSON values from a file into the array `$extra`. |
| `--rawfile text notes.txt` | Read a file’s complete text into `$text`. |
| `jq FILTER one.json two.json` | Apply the filter to input values from both files. |
| `jq -s 'add' one.json two.json` | Collect inputs, then combine compatible arrays or objects. |
| `def names: map(.name);` | Define a reusable filter inside a jq program. |

```bash
jq -c --arg team api '.data | map(select(.team == $team)) | map(.id)' response.json
# [1,3]

jq -c --argjson minimum 5 '.data | map(select(.score >= $minimum)) | map(.id)' response.json
# [1,3]

jq -nc --arg count 3 '{count: $count}'
# {"count":"3"}

jq -nc --argjson count 3 '{count: $count}'
# {"count":3}
```

Pass shell values through `--arg` or `--argjson` rather than inserting them into the filter text. This keeps quotes and other characters from becoming jq syntax. `--argjson` requires valid JSON; an arbitrary word such as `api` is not JSON unless quoted as a JSON string.

## 10. curl Pipelines and Script Checks

When jq runs in a script, printing a result may not be enough. The script also needs to know whether a condition passed. The `-e` option makes jq’s exit status depend on its last output value, allowing a shell script to branch or stop when a check fails.

Treat fetching and checking as separate steps. curl reports whether the HTTP transfer succeeded; jq parses the received JSON and evaluates your condition. A valid JSON error response can still come from a failed API request, so successful parsing alone does not establish success.

| Pattern | Purpose |
| --- | --- |
| `curl -sS URL \| jq '.'` | Format a JSON response. Check HTTP failures separately. |
| `jq -e FILTER response.json` | Set the exit code from the last produced value. |
| `.data \| length > 0` | Test for at least one record, rather than array truthiness. |
| `.data \| all(.score >= 0)` | Check a condition on every record. |
| `jq empty response.json` | Parse the input without printing it. This does not validate an API schema. |

```bash
jq -e '.data | length > 0' response.json
# true

jq -e '.data | all(.score >= 0)' response.json
# true

jq -ne 'false'
# false
# Exit code: 1

jq -ne 'empty'
# No standard output.
# Exit code: 4
```

With `-e`, jq returns zero when its last result is neither `false` nor `null`, one when the last result is `false` or `null`, and four when it produces no result. An empty array is truthy, so `jq -e '.data'` is not a nonempty check. When checking many records, `all(...)` produces one overall result; emitting separate booleans lets the final boolean determine the exit status.

In a Bash pipeline, use `set -o pipefail` if failure from curl must fail the pipeline. Alternatively, fetch to a file, check curl’s exit status and then run jq. Keep response headers out of the JSON body: `curl -i` mixes them into stdout. An HTML error page or an empty HTTP 204 response needs different handling before parsing. The [curl cheat sheet](https://restfulapi.net/curl-cheat-sheet/) covers these transfer options, and the [Content-Type reference](https://restfulapi.net/mime-types-cheat-sheet/) explains JSON and streaming media types.

## 11. Common jq Mix-ups

Small changes in a jq command can change both the type and number of results. Capitalization matters for options such as `-r` and `-R`, and brackets determine whether values remain separate or become an array. These differences are especially important when another command consumes the output.

Use this comparison when a filter runs successfully but returns an unexpected result. The examples below also show that `empty` contributes no value at all, whereas `null` and `[]` each contribute one value.

| Pair | Difference |
| --- | --- |
| `.data[]` and `[.data[]]` | Separate results versus one collected array. |
| `select(...)` and `map(select(...))` | Keep or discard a value versus filter elements and return an array. |
| `-r` and `-R` | Write strings as text versus read input lines as strings. |
| `-s` and `-c` | Collect input values versus compact the output. |
| `--arg` and `--argjson` | Bind a string versus parse a JSON value. |
| `.field // x` and a null-only check | The fallback also replaces `false`. |
| `has("field")` and `.field != null` | Presence versus a non-null value. |
| `empty`, `null` and `[]` | No result, one null result and one empty-array result. |
| `-e` and schema validation | Output-based exit status versus checking a full API contract. |

```bash
jq -nc '[false, null, 0, "", []] | map(. // "fallback")'
# ["fallback","fallback",0,"",[]]

jq -nc '{value:null} | [has("value"), .value != null]'
# [true,false]

jq -nc '[empty, null, []]'
# [null,[]]
```

## 12. Conclusion

Most jq commands begin with the same question: which part of this JSON do I need? From there, you can select records, reshape their fields and choose a format for the result. Pay particular attention to whether a filter emits one value or several, and whether a fallback could replace meaningful data.

As a command grows, move its filter into a `.jq` file and keep a small response example alongside it. That makes the transformation easier to read, check and reuse. The [jq manual](https://jqlang.org/manual/) documents the complete language and command-line options.

Happy Learning!
