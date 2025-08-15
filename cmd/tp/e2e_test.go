package main

import (
	"os"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"tp": MainForTest,
	})
}

func MainForTest() {
	os.Args = append([]string{"tp"}, os.Args[1:]...)
	main()
}

func TestE2E(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir:                 "testdata",
		WorkdirRoot:         t.TempDir(),
		RequireExplicitExec: true,
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"tp": func(ts *testscript.TestScript, neg bool, args []string) {
				if err := ts.Exec("tp", args...); err != nil && !neg {
					ts.Fatalf("tp command failed: %v", err)
				}
			},
		},
	})
}
