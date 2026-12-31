package caretakerd

import (
	"github.com/echocat/caretakerd/service"
	"github.com/echocat/caretakerd/sync"
	"github.com/echocat/caretakerd/values"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestServiceProcess(t *testing.T) {
	ready := os.Getenv("CARETAKERD_TEST_READY")
	if ready == "" {
		return
	}
	if _, err := os.MkdirTemp(ready, "start-"); err != nil {
		t.Fatal(err)
	}
	// Bound the lifetime of the child even if the parent test fails.
	time.Sleep(10 * time.Second)
}

func TestServiceRestart(t *testing.T) {
	for _, test := range []struct {
		name  string
		stop  func(*Execution, *service.Service) error
		start func(*Execution, *service.Service) error
	}{
		{"start after stop", (*Execution).Stop, (*Execution).Start},
		{"start after kill", (*Execution).Kill, (*Execution).Start},
		{"restart after stop", (*Execution).Stop, (*Execution).Restart},
		{"restart after kill", (*Execution).Kill, (*Execution).Restart},
		{"restart while running", nil, (*Execution).Restart},
	} {
		t.Run(test.name, func(t *testing.T) {
			ready := t.TempDir()
			conf := NewConfigFor(runtime.GOOS)
			sidecar := service.NewConfig().WithCommand(values.String(os.Args[0]), "-test.run=^TestServiceProcess$")
			sidecar.Environment["CARETAKERD_TEST_READY"] = ready
			sidecar.AutoRestart = values.Never
			sidecar.StopSignal = values.KILL
			sidecar.StopSignalTarget = values.Process
			conf.Services["sidecar"] = sidecar
			daemon, err := NewCaretakerd(&conf, sync.NewGroup())
			if err != nil {
				t.Fatal(err)
			}
			defer daemon.Close()
			execution := NewExecution(daemon)
			target := daemon.Services().Get("sidecar")
			defer func() {
				_ = execution.Kill(target)
				execution.wg.Wait()
			}()

			waitForStart := func(want int) {
				t.Helper()
				for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
					starts, err := os.ReadDir(ready)
					if err != nil {
						t.Fatal(err)
					}
					if len(starts) == want {
						return
					}
					if execution.GetCountOfActiveExecutions() == 0 {
						t.Fatal("execution ended without starting the service")
					}
					time.Sleep(10 * time.Millisecond)
				}
				t.Fatal("timed out waiting for the service to start")
			}
			if err := execution.Start(target); err != nil {
				t.Fatal(err)
			}
			waitForStart(1)
			if test.stop != nil {
				if err := test.stop(execution, target); err != nil {
					t.Fatal(err)
				}
			}
			if err := test.start(execution, target); err != nil {
				t.Fatal(err)
			}
			waitForStart(2)
		})
	}
}
