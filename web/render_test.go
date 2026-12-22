package main

import (
	"strings"
	"testing"
)

func TestRenderMarkdownRewritesLinksAndStructure(t *testing.T) {
	md := []byte(`# 示例页面

> 摘要说明。

这是导言，引用[1]，见 [其他页面][p-other] 和 [外部站点][u-site] 以及 [章节][a-section]。

## 概述

正文内容，行内代码 ` + "`[1]`" + ` 不处理。

` + "```go" + `
fmt.Println("[1]")
` + "```" + `

![标识][i-logo]

## 参考

1. [来源说明][c-src]

## 外部链接

- [外部站点][u-site]

[p-other]: ./other.md
[u-site]: https://example.com
[a-section]: #概述
[i-logo]: ../assets/logo.svg
[c-src]: ../sources/src.md#sec
`)

	info, html, err := RenderMarkdown("wiki/sample.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if info.Title != "示例页面" {
		t.Fatalf("title = %q", info.Title)
	}
	if len(info.OutPages) != 1 || info.OutPages[0] != "other" {
		t.Fatalf("out pages = %#v", info.OutPages)
	}

	wants := []string{
		`<h1 id="示例页面">`,
		`<h2 id="概述">`,
		`href="/wiki/other"`,
		`hx-get="/wiki/other"`,
		`href="#%E6%A6%82%E8%BF%B0"`,
		`href="https://example.com"`,
		`class="external"`,
		`rel="noopener noreferrer"`,
		`target="_blank"`,
		`src="/assets/logo.svg"`,
		`alt="标识"`,
		`loading="lazy"`,
		`href="/sources/src.md#sec"`,
		`<sup class="cite">[1]</sup>`,
	}
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q\n%s", want, html)
		}
	}
	if strings.Count(html, `<sup class="cite">[1]</sup>`) != 1 {
		t.Errorf("citations should only wrap prose text, got:\n%s", html)
	}
	if !strings.Contains(html, "<code>[1]</code>") {
		t.Errorf("inline code [1] should be preserved:\n%s", html)
	}
	if !strings.Contains(html, `fmt.Println(&quot;[1]&quot;)`) {
		t.Errorf("code block should be preserved:\n%s", html)
	}
	if strings.Contains(html, "hx-get=\"#") {
		t.Errorf("anchor links should not use htmx:\n%s", html)
	}
}

func TestRenderMarkdownBlocksUnsafeLinksAndRawHTML(t *testing.T) {
	md := []byte(`# 安全

<script>alert(1)</script>

[坏链接](javascript:alert(1)) 和 [越界](../../etc/passwd) 和 [正常](https://ok.example)。
`)
	_, html, err := RenderMarkdown("wiki/safe.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if strings.Contains(html, "<script") {
		t.Fatalf("raw HTML leaked:\n%s", html)
	}
	if strings.Contains(strings.ToLower(html), "javascript:") {
		t.Fatalf("dangerous scheme leaked:\n%s", html)
	}
	if strings.Contains(html, "etc/passwd") {
		t.Fatalf("traversal link leaked:\n%s", html)
	}
	if !strings.Contains(html, `class="blocked-link"`) {
		t.Fatalf("blocked link not marked:\n%s", html)
	}
	if !strings.Contains(html, `href="https://ok.example"`) {
		t.Fatalf("valid link missing:\n%s", html)
	}
}

func TestRenderMarkdownDeduplicatesHeadingIDs(t *testing.T) {
	md := []byte("# 页面\n\n## 概述\n\n一。\n\n## 概述\n\n二。\n")
	info, html, err := RenderMarkdown("wiki/dup.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if len(info.Headings) != 3 {
		t.Fatalf("headings = %#v", info.Headings)
	}
	if info.Headings[1].ID != "概述" || info.Headings[2].ID != "概述-2" {
		t.Fatalf("heading ids = %#v", info.Headings)
	}
	if !strings.Contains(html, `id="概述"`) || !strings.Contains(html, `id="概述-2"`) {
		t.Fatalf("html missing deduped ids:\n%s", html)
	}
}

func TestRenderMarkdownMathPreservesLatexAndSkipsCode(t *testing.T) {
	md := []byte(`# 公式 $x_1$ 测试

行内 $a_*b* + c_{1}$，金额 $5 和 $10 与 $100。

$$
\begin{aligned}
a_{1} &= b \\
c &= d\tag{1.1}
\end{aligned}
$$

行内代码 ` + "`$not_math$`" + ` 保留。

` + "```" + `
$not_math_block$
` + "```" + `
`)
	info, html, err := RenderMarkdown("wiki/math.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if info.Title != "公式 x_1 测试" {
		t.Fatalf("title = %q", info.Title)
	}
	if strings.Contains(info.PlainText, "WXMATHPH") {
		t.Fatalf("plain text leaked placeholder: %q", info.PlainText)
	}
	wants := []string{
		`class="math-inline" data-math-display="0" data-math-tex="a_*b* + c_{1}"`,
		`class="math-display" data-math-display="1"`,
		`\begin{aligned}`,
		`a_{1} &amp;= b \\`,
		`\tag{1.1}`,
		`<code>$not_math$</code>`,
		`$not_math_block$`,
		`$5 和 $10 与 $100`,
	}
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q\n%s", want, html)
		}
	}
	if strings.Contains(html, `data-math-tex="5`) {
		t.Errorf("currency should not be parsed as math:\n%s", html)
	}
	if strings.Count(html, `data-math-tex=`) != 3 {
		t.Errorf("expected exactly 3 math spans:\n%s", html)
	}
}

func TestAnalyzeMarkdownExpandsMath(t *testing.T) {
	info := AnalyzeMarkdown("wiki/math.md", []byte("## 定义 $a_{1}+b_{2}$\n\n正文 $x$。\n"))
	if len(info.Headings) != 1 || info.Headings[0].Text != "定义 a_{1}+b_{2}" {
		t.Fatalf("headings = %#v", info.Headings)
	}
	if strings.Contains(info.PlainText, "WXMATHPH") || !strings.Contains(info.PlainText, "a_{1}+b_{2}") {
		t.Fatalf("plain text = %q", info.PlainText)
	}
}

func TestRenderMarkdownFootnotes(t *testing.T) {
	md := []byte("正文脚注[^1]，公式 $x_1$。\n\n[^1]: 脚注内容 $y_2$。\n")
	_, html, err := RenderMarkdown("wiki/fn.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	wants := []string{
		`<sup id="fnref:1"><a href="#fn:1" class="footnote-ref" role="doc-noteref">1</a></sup>`,
		`<li id="fn:1">`,
		`class="footnote-backref"`,
		`脚注内容 `,
		`data-math-tex="y_2"`,
	}
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q\n%s", want, html)
		}
	}
}

func TestRenderMarkdownRawTablesSanitized(t *testing.T) {
	md := []byte("# 表\n\n*Table 21.1 Sample.*\n\n<table><tr><td rowspan=\"2\">A &amp; B</td><td>1 &lt; 2</td></tr><tr><td>$x_1$</td><td onclick=\"alert(1)\">ok</td></tr></table>\n\n<script>alert(1)</script>\n\n<table><tr><td><img src=x onerror=alert(1)>文字</td></tr></table>\n")
	_, html, err := RenderMarkdown("sources/book/ch01.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	wants := []string{
		"<table>",
		`rowspan="2"`,
		"A &amp; B",
		"1 &lt; 2",
		`data-math-tex="x_1"`,
		"<td>ok</td>",
		"文字",
	}
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q\n%s", want, html)
		}
	}
	for _, bad := range []string{"<script", "onerror", "onclick", "<img"} {
		if strings.Contains(html, bad) {
			t.Errorf("unsafe markup leaked %q:/n%s", bad, html)
		}
	}
	if strings.Contains(html, "WXTABLEPH") {
		t.Errorf("table placeholder leaked:/n%s", html)
	}
}

func TestRenderMarkdownIgnoresPseudoMathSpan(t *testing.T) {
	md := []byte("$$\\text{ok}\n\n这是一段正文，不应被当成公式。$$\n")
	_, html, err := RenderMarkdown("sources/book/ch.md", md)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if strings.Contains(html, "data-math-tex") {
		t.Errorf("blank-line span should not be parsed as math:/n%s", html)
	}
	if !strings.Contains(html, "不应被当成公式") {
		t.Errorf("prose missing from html:/n%s", html)
	}
}
