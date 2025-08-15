package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/r-horie/taskpaper/internal/testhelper"
)

func TestValidateCommand(t *testing.T) {
	tests := []struct {
		name     string
		testDir  string
		wantFile string
		wantErr  bool
	}{
		{
			name:    "valid tasks",
			testDir: "../../../testdata/min",
			wantErr: false,
		},
		{
			name:     "invalid tasks",
			testDir:  "../../../testdata/invalid",
			wantFile: "want.txt",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 作業ディレクトリを保存
			oldDir, _ := os.Getwd()
			defer func() {
				_ = os.Chdir(oldDir)
			}()

			// testdataの絶対パスを取得
			absTestDir, _ := filepath.Abs(tt.testDir)
			if err := os.Chdir(absTestDir); err != nil {
				t.Fatalf("failed to change directory: %v", err)
			}

			// kinds.txtをコピー
			kindsPath := filepath.Join(absTestDir, "../common/kinds.txt")
			kindsContent, err := os.ReadFile(kindsPath)
			if err != nil {
				t.Fatalf("failed to read kinds.txt: %v", err)
			}
			if err := os.WriteFile("kinds.txt", kindsContent, 0600); err != nil {
				t.Fatalf("failed to write kinds.txt: %v", err)
			}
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
					got := buf.String()
					// エラー出力から "Validation errors found:" で始まる部分を抽出
					lines := strings.Split(got, "\n")
					var errorLines []string
					inErrors := false
					for _, line := range lines {
						if strings.HasPrefix(line, "Validation errors found:") {
							inErrors = true
							errorLines = append(errorLines, line)
						} else if inErrors {
							// Error: で始まる行が来たら終了（この行は含めない）
							if strings.HasPrefix(line, "Error:") {
								break
							}
							// 空行が2つ連続したら終了
							if line == "" && len(errorLines) > 0 && errorLines[len(errorLines)-1] == "" {
								break
							}
							errorLines = append(errorLines, line)
						}
					}
					// 末尾の空行を削除
					for len(errorLines) > 0 && errorLines[len(errorLines)-1] == "" {
						errorLines = errorLines[:len(errorLines)-1]
					}
					extractedOutput := strings.Join(errorLines, "\n")
					testhelper.CompareStringWithGolden(t, tt.wantFile, extractedOutput)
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
