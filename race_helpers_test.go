package clistats

import (
	"strings"
	"testing"
	"time"
)

func timeAfter(t *testing.T) <-chan time.Time {
	t.Helper()
	return time.After(5 * time.Second)
}

func contains(haystack, needle string) bool { return strings.Contains(haystack, needle) }
