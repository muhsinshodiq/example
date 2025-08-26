package regex_test

import (
	"regexp"
	"testing"
)

var blacklistedWords = regexp.MustCompile(`(tiket|tiket\.com|tiketcom|tiketdotcom|tkt)`)

func compileRegexOnce(word string) bool {
	return blacklistedWords.MatchString(word)
}

func BenchmarkInitOnce(b *testing.B) {
	for b.Loop() {
		compileRegexOnce("mengandung_tiket_com")
	}
}

func compileRegexEachProcess(word string) bool {
	reg := regexp.MustCompile(`(tiket|tiket\.com|tiketcom|tiketdotcom|tkt)`)
	return reg.MatchString(word)
}

func BenchmarkEachProcess(b *testing.B) {
	for b.Loop() {
		compileRegexEachProcess("mengandung_tiket_com")
	}
}
