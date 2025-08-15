package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGanttCommand(t *testing.T) {
	tests := []struct {
		name     string
		testDir  string
		args     []string
		wantFile string
	}{
		{
			name:     "minimal tasks",
			testDir:  "../../../testdata/min",
			args:     []string{"gantt", "--title", "Test"},
			wantFile: "want.mmd",
		},
		{
			name:     "representative tasks with status",
			testDir:  "../../../testdata/rep",
			args:     []string{"gantt", "--title", "Test"},
			wantFile: "want.mmd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 作業ディレクトリを保存
			oldDir, _ := os.Getwd()
			defer os.Chdir(oldDir)
			
			// testdataの絶対パスを取得
			absTestDir, _ := filepath.Abs(tt.testDir)
			os.Chdir(absTestDir)

			// kinds.txtをコピー
			kindsPath := filepath.Join(absTestDir, "../common/kinds.txt")
			kindsContent, err := os.ReadFile(kindsPath)
			if err != nil {
				t.Fatalf("failed to read kinds.txt: %v", err)
			}
			os.WriteFile("kinds.txt", kindsContent, 0644)
			defer os.Remove("kinds.txt")

			// コマンド実行
			// フラグをリセット（前のテストの影響を避ける）
			ganttInFile = "tasks.txt"
			ganttOutFile = "-"
			ganttTitle = ""
			ganttDateFormat = "YYYY-MM-DD"
			
			rootCmd := NewRootCommand()
			
			var buf bytes.Buffer
			rootCmd.SetOut(&buf)
			rootCmd.SetArgs(append(tt.args, "--in", "tasks.txt", "--out", "-"))
			
			if err := rootCmd.Execute(); err != nil {
				t.Fatalf("command failed: %v", err)
			}

			// 期待値を読み込み
			wantBytes, err := os.ReadFile(tt.wantFile)
			if err != nil {
				t.Fatalf("failed to read want file: %v", err)
			}

			got := buf.String()
			want := string(wantBytes)

			// 改行を正規化して比較
			got = strings.TrimSpace(got)
			want = strings.TrimSpace(want)

			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}