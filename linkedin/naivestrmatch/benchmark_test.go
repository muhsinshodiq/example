package naivestrmatch

import (
	"regexp"
	"strings"
	"testing"
)

var emailsToResult = map[string]bool{
	"user123@tiket.com":        true,
	"another.user@example.com": false,
	"random@tiket.com":         true,
	"notmatching@tiket.co":     false,
	"john.doe@tiket.co":        false,
}

var re = regexp.MustCompile(`@tiket\.com$`)

func BenchmarkRegex(b *testing.B) {
	for b.Loop() {
		for email, expectedResult := range emailsToResult {
			result := re.MatchString(email)
			if result != expectedResult {
				b.FailNow()
			}
		}
	}
}

func BenchmarkNaiveSuffix(b *testing.B) {
	for b.Loop() {
		for email, expectedResult := range emailsToResult {
			result := strings.HasSuffix(email, "tiket.com")
			if result != expectedResult {
				b.FailNow()
			}
		}
	}
}
