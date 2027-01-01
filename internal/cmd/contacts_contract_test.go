package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintContactStats_ShowsTheFieldsTheAPISends(t *testing.T) {
	buffer := &bytes.Buffer{}

	printContactStats(buffer, map[string]int64{"total": 40, "newCount": 11, "engaged": 12, "silent": 13, "dormant": 14, "optedOut": 15})

	for _, want := range []string{"40", "11", "12", "13", "14", "15"} {
		if !strings.Contains(buffer.String(), want) {
			t.Errorf("missing %s in:\n%s", want, buffer.String())
		}
	}
}
