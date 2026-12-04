package cli

import (
	"strings"
	"testing"
)

// A file that isn't there is said to be missing by the name that it was given,
// in the same words on every system, which each say it in words of their own.
func TestMissingFile(t *testing.T) {
	e := exploreEnv(t)
	for _, args := range [][]string{
		{"explore", "import", "none.json"},
		{"icons", "set", "codex", "none.json", "--as", "human/alice"},
	} {
		if r := e.run(args...); r.code != 1 || r.err != "agora: none.json: no such file\n" {
			t.Errorf("agora %s: exit %d, %q; want exit 1, %q", strings.Join(args, " "), r.code, r.err, "agora: none.json: no such file\n")
		}
	}
}
