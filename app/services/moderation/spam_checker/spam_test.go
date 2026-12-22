package spam_checker

import (
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetector_Detect(t *testing.T) {
	d := New()

	check := func(name string, r io.Reader, spam bool) {
		t.Run(name, func(t *testing.T) {
			got, err := d.Detect(t.Context(), r)
			require.NoError(t, err)
			require.Equal(t, spam, got)
		})
	}

	for i := 1; i <= 10; i++ {
		name := fmt.Sprintf("post%02d", i)
		spam := i == 1 || i >= 9
		if spam {
			name += "_spam"
		}
		f, err := os.Open(name + ".txt")
		require.NoError(t, err)
		t.Cleanup(func() { f.Close() })
		check(name, f, spam)
	}

	for _, size := range []int{1_000, 35_000, 60_000, 200_000} {
		check(fmt.Sprintf("long_text_%d", size), strings.NewReader(prose(size)), false)
	}

	for _, count := range []int{1_000, 20_000, 500_000} {
		check(fmt.Sprintf("repeated_letter_%d", count), strings.NewReader(strings.Repeat("a", count)), true)
	}

	check("repeated_phrase", strings.NewReader(strings.Repeat("jetzt kaufen! ", 200)), true)
	check("short_laughter", strings.NewReader(strings.Repeat("haha", 20)), false)
	check("empty", strings.NewReader(""), false)
}

func prose(size int) string {
	rnd := rand.New(rand.NewSource(1))
	vocabulary := make([]string, 3000)
	for i := range vocabulary {
		word := make([]byte, 3+rnd.Intn(9))
		for j := range word {
			word[j] = byte('a' + rnd.Intn(26))
		}
		vocabulary[i] = string(word)
	}
	frequency := rand.NewZipf(rnd, 1.1, 5, uint64(len(vocabulary)-1))

	var sb strings.Builder
	for sb.Len() < size {
		sb.WriteString(vocabulary[frequency.Uint64()] + " ")
	}
	return sb.String()
}
