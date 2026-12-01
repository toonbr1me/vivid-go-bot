package richhtml

import (
	"strings"
	"testing"
)

func TestUniversalScreenPreservesCodeNewlines(t *testing.T) {
	got := Screen("<b>Инструкция</b>\n\n<pre>one\ntwo</pre>\n\nСкопируйте код")
	if !strings.Contains(got, "<pre>one\ntwo</pre>") || strings.Contains(got, "<p><pre>") {
		t.Fatalf("испорчен код: %s", got)
	}
}
