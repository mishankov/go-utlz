package pipe_test

import (
	"testing"

	"github.com/mishankov/go-utlz/pipe"
)

func TestPipe(t *testing.T) {
	p := pipe.New(3)

	res := p.
		Pipe(func(i int) any { return i * 2 }).
		Pipe(func(a any) any { return a })

	if res.Unwrap().(int) != 6 {
		t.Fatal("res must be 6")
	}
}
