package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCommandLine(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "day1.exe")
	build := exec.Command("go", "build", "-o", binary, "main.go")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, output)
	}

	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantText string
	}{
		{"valid input", []string{"tests/test_input.txt"}, 0, "Number of elements:  21"},
		{"invalid number", []string{"tests/invalid_number.txt"}, 1, `line 2: invalid number "abc"`},
		{"blank line", []string{"tests/blank_line.txt"}, 1, `line 2: invalid number ""`},
		{"line too long", []string{"tests/line_too_long.txt"}, 1, "bufio.Scanner: token too long"},
		{"too few distinct numbers", []string{"tests/too_few_distinct_numbers.txt"}, 1, "at least three distinct numbers"},
		{"missing file", []string{"tests/does_not_exist.txt"}, 1, "does_not_exist.txt"},
		{"too many arguments", []string{"tests/test_input.txt", "extra.txt"}, 2, "usage:"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binary, tt.args...)
			output, err := cmd.CombinedOutput()
			code := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("run failed: %v", err)
				}
				code = exitErr.ExitCode()
			}
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d; output: %s", code, tt.wantCode, output)
			}
			if !strings.Contains(string(output), tt.wantText) {
				t.Errorf("output %q does not contain %q", output, tt.wantText)
			}
			if tt.name == "valid input" {
				checkExpectedAnswers(t, string(output))
			}
		})
	}
}

func checkExpectedAnswers(t *testing.T, output string) {
	t.Helper()

	const label = "These three numbers multiplied together are:"
	var products []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, label) {
			products = append(products, strings.TrimSpace(strings.TrimPrefix(line, label)))
		}
	}
	if len(products) != 2 {
		t.Fatalf("found %d product lines, want 2; output: %s", len(products), output)
	}

	answerFiles := []string{"tests/test_answer_1.txt", "tests/test_answer_2.txt"}
	for i, path := range answerFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if want := strings.TrimSpace(string(data)); products[i] != want {
			t.Errorf("product %d = %s, want %s from %s", i+1, products[i], want, path)
		}
	}
}

func TestTieBreakers(t *testing.T) {
	freq := map[int]int{1: 2, 2: 2, 3: 2, 4: 1, 5: 1, 6: 1}
	if got, want := topThree(freq), []item{{3, 2}, {2, 2}, {1, 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("topThree() = %v, want %v", got, want)
	}
	if got, want := bottomThree(freq), []item{{4, 1}, {5, 1}, {6, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("bottomThree() = %v, want %v", got, want)
	}
}
