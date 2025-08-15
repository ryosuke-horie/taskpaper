package main

import (
	"os"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func TestMain(m *testing.M) {
	os.Exit(testscript.RunMain(m, map[string]func() int{
		"tp": MainForTest,
	}))
}

func MainForTest() int {
	os.Args = append([]string{"tp"}, os.Args[1:]...)
	main()
	return 0
}

func TestE2E(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir:           "testdata",
		WorkdirRoot:   t.TempDir(),
		RequireExplicitExec: true,
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"tp": func(ts *testscript.TestScript, neg bool, args []string) {
				ts.Exec("tp", args...)
			},
		},
	})
}