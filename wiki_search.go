package main

import (
	"sort"
	"strings"
	"unicode"
)

type scoredPage struct {
	page  wikiPage
	score int
}

func (s *wikiStore) searchPages(query string, limit int) ([]wikiPage, error) {
	pages, err := s.listPages()
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 20 {
		limit = 8
	}
	terms := searchTerms(query)
	if len(terms) == 0 {
		return []wikiPage{}, nil
	}
	scored := make([]scoredPage, 0, len(pages))
	for _, page := range pages {
		titleTerms := tokenCounts(page.Title)
		bodyTerms := tokenCounts(page.Body)
		score := 0
		for term := range terms {
			score += titleTerms[term]*4 + bodyTerms[term]
		}
		if score > 0 {
			scored = append(scored, scoredPage{page: page, score: score})
		}
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return strings.ToLower(scored[i].page.Title) < strings.ToLower(scored[j].page.Title)
	})
	if len(scored) > limit {
		scored = scored[:limit]
	}
	result := make([]wikiPage, 0, len(scored))
	for _, item := range scored {
		result = append(result, item.page)
	}
	return result, nil
}

func searchTerms(text string) map[string]bool {
	const maxTerms = 60
	stopWords := map[string]bool{
		"the": true, "and": true, "for": true, "with": true, "from": true,
		"that": true, "this": true, "have": true, "has": true, "are": true,
		"was": true, "were": true, "will": true, "into": true, "about": true,
		"的": true, "了": true, "和": true, "是": true, "在": true, "与": true,
		"对": true, "为": true, "及": true, "或": true, "这": true, "将": true,
	}
	counts := tokenCounts(text)
	ordered := make([]string, 0, len(counts))
	for term := range counts {
		if len([]rune(term)) < 2 || stopWords[term] {
			continue
		}
		ordered = append(ordered, term)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if counts[ordered[i]] != counts[ordered[j]] {
			return counts[ordered[i]] > counts[ordered[j]]
		}
		return ordered[i] < ordered[j]
	})
	terms := make(map[string]bool)
	for _, term := range ordered {
		terms[term] = true
		if len(terms) == maxTerms {
			break
		}
	}
	return terms
}

func tokenCounts(text string) map[string]int {
	counts := make(map[string]int)
	var run []rune
	flush := func() {
		if len(run) == 0 {
			return
		}
		isHan := unicode.In(run[0], unicode.Han)
		if isHan {
			if len(run) == 1 {
				counts[string(run)]++
			} else {
				for i := 0; i+1 < len(run); i++ {
					counts[string(run[i:i+2])]++
				}
			}
		} else {
			counts[string(run)]++
		}
		run = run[:0]
	}
	for _, r := range strings.ToLower(text) {
		wordRune := unicode.IsLetter(r) || unicode.IsNumber(r)
		if wordRune && (len(run) == 0 || unicode.In(run[0], unicode.Han) == unicode.In(r, unicode.Han)) {
			run = append(run, r)
			continue
		}
		flush()
		if wordRune {
			run = append(run, r)
		}
	}
	flush()
	return counts
}
