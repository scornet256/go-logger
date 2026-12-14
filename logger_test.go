package logger

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func resetState(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		SetDebug(false)
		log.SetOutput(os.Stderr)
		SetAppName("MyApp")
	})
}

func TestPrintWhenDebugDisabled(t *testing.T) {
	resetState(t)
	SetDebug(false)

	var buf bytes.Buffer
	log.SetOutput(&buf)

	Print("hidden message", nil)
	Print("hidden message", errors.New("hidden error"))

	if buf.Len() != 0 {
		t.Fatalf("expected no output with debug off, got %q", buf.String())
	}
}

func TestPrintWhenDebugEnabled(t *testing.T) {
	resetState(t)
	SetAppName("todo-app")
	SetDebug(true)

	var buf bytes.Buffer
	log.SetOutput(&buf)

	Print("simple log message", nil)
	Print("message with error", errors.New("kaboom"))

	got := buf.String()
	for _, want := range []string{
		"todo-app | LOG: simple log message\n",
		"todo-app | LOG: message with error\n",
		"todo-app | ERROR: kaboom\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q; got:\n%s", want, got)
		}
	}
}

func TestSetDebugRestoresOutput(t *testing.T) {
	resetState(t)

	SetDebug(false)
	if log.Writer() != io.Discard {
		t.Fatalf("expected output to be discarded when debug is off, got %T", log.Writer())
	}

	SetDebug(true)
	if log.Writer() == io.Discard {
		t.Fatal("expected output to be restored when debug is re-enabled")
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	Print("after restore", nil)
	if !strings.Contains(buf.String(), "| LOG: after restore\n") {
		t.Fatalf("expected Print output after restoring debug, got %q", buf.String())
	}
}

func TestApplicationName(t *testing.T) {
	resetState(t)
	SetAppName("todo-app")
	if got := GetAppName(); got != "todo-app" {
		t.Fatalf("GetAppName() = %q, want %q", got, "todo-app")
	}
}

func TestGetDebug(t *testing.T) {
	resetState(t)
	SetDebug(true)
	if !GetDebug() {
		t.Fatal("GetDebug() = false, want true")
	}
	SetDebug(false)
	if GetDebug() {
		t.Fatal("GetDebug() = true, want false")
	}
}

func TestFatalOutput(t *testing.T) {
	if os.Getenv("LOGGER_TEST_FATAL") != "" {
		SetAppName("TestApp")
		if os.Getenv("LOGGER_TEST_FATAL") == "debug-off" {
			SetDebug(false)
			Fatal("fatal message", errors.New("fatal error"))
		}
		if os.Getenv("LOGGER_TEST_FATAL") == "with-error" {
			Fatal("fatal message", errors.New("fatal error"))
		}
		Fatal("fatal message", nil)
		return
	}

	tests := []struct {
		name    string
		mode    string
		want    []string
		notWant string
	}{
		{
			name: "with error",
			mode: "with-error",
			want: []string{
				"TestApp | FATAL: fatal message\n",
				"TestApp | ERROR: fatal error\n",
			},
		},
		{
			name:    "without error",
			mode:    "no-error",
			want:    []string{"TestApp | FATAL: fatal message\n"},
			notWant: " | ERROR: ",
		},
		{
			name: "debug off",
			mode: "debug-off",
			want: []string{
				"TestApp | FATAL: fatal message\n",
				"TestApp | ERROR: fatal error\n",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=TestFatalOutput")
			cmd.Env = append(os.Environ(), "LOGGER_TEST_FATAL="+tc.mode)

			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("expected exit error, got %v (stderr: %s)", err, stderr.String())
			}
			if exitErr.ExitCode() != 1 {
				t.Fatalf("exit code = %d, want 1", exitErr.ExitCode())
			}

			got := stderr.String()
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("stderr missing %q; got:\n%s", want, got)
				}
			}
			if tc.notWant != "" && strings.Contains(got, tc.notWant) {
				t.Errorf("stderr should not contain %q; got:\n%s", tc.notWant, got)
			}
			if tc.mode == "with-error" {
				fatalIdx := strings.Index(got, "| FATAL: ")
				errorIdx := strings.Index(got, "| ERROR: ")
				if fatalIdx == -1 || errorIdx == -1 || fatalIdx > errorIdx {
					t.Errorf("expected FATAL line before ERROR line; got:\n%s", got)
				}
			}
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	mu.Lock()
	prevOutput := defaultOutput
	defaultOutput = io.Discard
	mu.Unlock()

	t.Cleanup(func() {
		mu.Lock()
		defaultOutput = prevOutput
		mu.Unlock()
		SetDebug(false)
		log.SetOutput(os.Stderr)
		SetAppName("MyApp")
	})

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				SetDebug(j%2 == 0)
				_ = GetDebug()
				SetAppName("app")
				_ = GetAppName()
				Print("message", errors.New("err"))
			}
		}(i)
	}
	wg.Wait()
}
