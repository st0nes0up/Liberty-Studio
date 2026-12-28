package main

import (
	"syscall"
	"testing"
)

func TestInterruptedIO(t *testing.T) {
	for _, tc := range []struct {
		n     int
		e     error
		calls int
	}{{-1, syscall.EINTR, 2}, {0, syscall.EINTR, 2}, {1, syscall.EINTR, 1}, {0, syscall.EIO, 1}, {2, nil, 1}} {
		count := 0
		retryInterrupted(func() (int, error) {
			count++
			if count == 1 {
				return tc.n, tc.e
			}
			return 1, nil
		})
		if count != tc.calls {
			t.Fatal(tc, count)
		}
	}
}
