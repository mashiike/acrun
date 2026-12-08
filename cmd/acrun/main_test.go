package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/mashiike/acrun"
	"github.com/stretchr/testify/require"
)

func TestReportError(t *testing.T) {
	t.Parallel()
	cases := []struct {
		Name         string
		Err          error
		ExpectCode   int
		ExpectOutput string
	}{
		{
			Name:         "diff found differences: exit 2 without output",
			Err:          acrun.ErrDiff,
			ExpectCode:   2,
			ExpectOutput: "",
		},
		{
			Name:         "exit error with a cause prints the cause",
			Err:          &acrun.ExitError{Code: 3, Err: errors.New("boom")},
			ExpectCode:   3,
			ExpectOutput: "error: boom\n",
		},
		{
			Name:         "wrapped exit error keeps its code",
			Err:          fmt.Errorf("run: %w", &acrun.ExitError{Code: 3, Err: errors.New("boom")}),
			ExpectCode:   3,
			ExpectOutput: "error: run: boom\n",
		},
		{
			Name:         "other error: exit 1 with output",
			Err:          errors.New("load failed"),
			ExpectCode:   1,
			ExpectOutput: "error: load failed\n",
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			require.Equal(t, c.ExpectCode, reportError(&out, c.Err))
			require.Equal(t, c.ExpectOutput, out.String())
		})
	}
}
