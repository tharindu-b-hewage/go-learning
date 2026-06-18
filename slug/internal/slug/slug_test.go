package slug

import (
	"fmt"
	"strings"
	"testing"
)

func TestMake(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"simple", "Hello World", "hello-world"},
		{"punctuation", "Hello World!", "hello-world"},
		{"runs collapse", "a b---c", "a-b-c"},
		{"trim edges", " --Go--", "go"},
		{"unicode", "Café 世界", "café-世界"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Make(tt.in); got != tt.want {
				t.Errorf("Make(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// ExampleMake defines an example run of Make function that is testable.
func ExampleMake() {
	fmt.Println(Make("Hello, World!"))
	// Output: hello-world
}

// BenchmarkMake evaluates performance of the default Make function implementation.
func BenchmarkMake(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Make("The Quick Brown Fox, Jumps! Over 13 Lazy Dogs.")
	}
}

func FuzzMake(f *testing.F) {
	f.Add("Hello, World!")
	f.Add("  --Go--  ")
	f.Fuzz(func(t *testing.T, in string) {
		s := Make(in)

		if strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") {
			t.Errorf("Make(%q): %q, has a leading/trailing hyphen", in, s)
		}
		if strings.Contains(s, "--") {
			t.Errorf("Make(%q) = %q has a double hyphen", in, s)
		}
		// Invariant 3: idempotent — slugging a slug changes nothing.
		if got := Make(s); got != s {
			t.Errorf("not idempotent: Make(%q) = %q", s, got)
		}
	})
}
