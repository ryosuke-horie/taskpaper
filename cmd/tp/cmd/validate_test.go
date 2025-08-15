package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	tests := []struct {
		name     string
		testDir  string
		wantErr  bool
		wantFile string
	}{
		{
			name:    "valid tasks",
			testDir: "../../../testdata/min",
			wantErr: false,
		},
		{
			name:     "invalid tasks",
			testDir:  "../../../testdata/invalid",
			wantErr:  true,
			wantFile: "want.txt",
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

			// 新しいコマンドインスタンスを作成（グローバル変数を避ける）
			rootCmd := createTestRootCommand()
			
			var buf bytes.Buffer
			rootCmd.SetOut(&buf)
			rootCmd.SetErr(&buf)
			rootCmd.SetArgs([]string{"validate", "--in", "tasks.txt"})
			
			// os.Exitを避けるため、エラーをキャプチャ
			cmdErr := rootCmd.Execute()

			if tt.wantErr {
				// エラーケースの場合、出力を検証
				if tt.wantFile != "" {
					wantBytes, err := os.ReadFile(tt.wantFile)
					if err != nil {
						t.Fatalf("failed to read want file: %v", err)
					}
					
					got := buf.String()
					want := string(wantBytes)
					
					// 各エラー行を個別に検証（より厳密な検証）
					wantLines := strings.Split(strings.TrimSpace(want), "\n")
					for _, wantLine := range wantLines {
						if !strings.Contains(got, wantLine) {
							t.Errorf("expected error line not found:\nwant: %s\ngot:\n%s", wantLine, got)
						}
					}
				}
			} else {
				// 成功ケース
				if cmdErr != nil {
					t.Errorf("expected no error, got: %v", cmdErr)
				}
				if !strings.Contains(buf.String(), "Validation passed") {
					t.Errorf("expected 'Validation passed' in output, got: %s", buf.String())
				}
			}
		})
	}
}