package day01_test

import (
	"fmt"
	"os"
	"testing"
)

func TestProbeOutput(t *testing.T) {
	fmt.Println("PROBE-STDOUT")
	fmt.Fprintln(os.Stderr, "PROBE-STDERR")
	t.Log("PROBE-TLOG")
}
