package check

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// fnmatch entspricht Pythons fnmatch.fnmatch unter POSIX: „*“ passt auch auf
// „/“, Groß-/Kleinschreibung zählt. Ungültige Bereiche wie [z-a] behandelt sie
// wie Python (leerer Bereich passt nie); ein Muster, das sich trotzdem nicht
// übersetzen lässt, passt auf nichts – es gibt keinen Abbruch.
func fnmatch(name, pattern string) bool {
	re := compile(pattern)
	return re != nil && re.MatchString(name)
}

var cache sync.Map

func compile(pattern string) *regexp.Regexp {
	if re, ok := cache.Load(pattern); ok {
		return re.(*regexp.Regexp)
	}
	re, err := regexp.Compile(`(?s)\A(?:` + translate(pattern) + `)\z`)
	if err != nil {
		re = nil
	}
	cache.Store(pattern, re)
	return re
}

// lit schreibt ein Zeichen so, dass es in jeder Regex und Zeichenklasse wörtlich gilt.
func lit(r rune) string { return fmt.Sprintf(`\x{%x}`, r) }

// translate folgt fnmatch._translate aus Python 3.14.
func translate(pat string) string {
	p := []rune(pat)
	n := len(p)
	var res strings.Builder
	i := 0
	for i < n {
		c := p[i]
		i++
		switch c {
		case '*':
			for i < n && p[i] == '*' {
				i++
			}
			res.WriteString(".*")
		case '?':
			res.WriteString(".")
		case '[':
			j := i
			if j < n && p[j] == '!' {
				j++
			}
			if j < n && p[j] == ']' {
				j++
			}
			for j < n && p[j] != ']' {
				j++
			}
			if j >= n {
				res.WriteString(`\[`)
				continue
			}
			res.WriteString(bracket(p, i, j))
			i = j + 1
		default:
			res.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return res.String()
}

// bracket übersetzt den Inhalt p[i:j] einer Klammer wie Python.
func bracket(p []rune, i, j int) string {
	// Python bildet „Chunks“ zwischen Bereichs-Bindestrichen.
	var chunks [][]rune
	hasDash := false
	for _, r := range p[i:j] {
		if r == '-' {
			hasDash = true
		}
	}
	if hasDash {
		k := i + 1
		if p[i] == '!' {
			k = i + 2
		}
		for {
			idx := -1
			for x := k; x < j; x++ {
				if p[x] == '-' {
					idx = x
					break
				}
			}
			if idx < 0 {
				break
			}
			chunks = append(chunks, append([]rune(nil), p[i:idx]...))
			i = idx + 1
			k = idx + 3
		}
		if chunk := p[i:j]; len(chunk) > 0 {
			chunks = append(chunks, append([]rune(nil), chunk...))
		} else {
			chunks[len(chunks)-1] = append(chunks[len(chunks)-1], '-')
		}
		// Leere Bereiche entfernen (wie Python).
		for k := len(chunks) - 1; k > 0; k-- {
			prev, cur := chunks[k-1], chunks[k]
			if len(prev) > 0 && len(cur) > 0 && prev[len(prev)-1] > cur[0] {
				chunks[k-1] = append(append([]rune(nil), prev[:len(prev)-1]...), cur[1:]...)
				chunks = append(chunks[:k], chunks[k+1:]...)
			}
		}
	} else {
		chunks = [][]rune{append([]rune(nil), p[i:j]...)}
	}
	// Leerer Inhalt passt nie, „!“ allein passt auf jedes Zeichen.
	total := 0
	for _, ch := range chunks {
		total += len(ch)
	}
	total += len(chunks) - 1
	if total <= 0 {
		return `[^\x00-\x{10FFFF}]`
	}
	if total == 1 && len(chunks[0]) == 1 && chunks[0][0] == '!' {
		return "."
	}
	neg := len(chunks[0]) > 0 && chunks[0][0] == '!'
	if neg {
		chunks[0] = chunks[0][1:]
	}
	// Chunks wörtlich, zwischen ihnen ein Bereichs-Bindestrich.
	var b strings.Builder
	b.WriteByte('[')
	if neg {
		b.WriteByte('^')
	}
	for k, ch := range chunks {
		if k > 0 {
			b.WriteByte('-')
		}
		for _, r := range ch {
			b.WriteString(lit(r))
		}
	}
	b.WriteByte(']')
	return b.String()
}
