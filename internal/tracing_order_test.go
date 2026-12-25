package internal

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed wire_gen.go
var wired string

func TestTracingIsBuiltFirstSoItIsFlushedLast(t *testing.T) {
	for _, name := range []string{"InitApp", "InitWorker", "InitGateway"} {
		_, body, found := strings.Cut(wired, "func "+name+"(")
		if !found {
			t.Fatalf("%s is not wired", name)
		}

		body, _, _ = strings.Cut(body, "\n}\n")

		_, first, found := strings.Cut(body, "cleanup, err := ")
		if !found || !strings.HasPrefix(first, "tracing.New(") {
			t.Errorf("%s builds something it must close before it builds tracing", name)
		}
	}
}
