package runner

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"rules_itest/svclib"
)

const helperProcessEnv = "RUNNER_TEST_HELPER_PROCESS"

func TestMain(m *testing.M) {
	if os.Getenv(helperProcessEnv) != "" {
		// Stand in for a service that runs until it is stopped.
		time.Sleep(time.Hour)
		return
	}
	os.Exit(m.Run())
}

func TestStartAllSkipsAlreadyRunningServices(t *testing.T) {
	service := &ServiceInstance{
		VersionedServiceSpec: svclib.VersionedServiceSpec{
			ServiceSpec: svclib.ServiceSpec{
				Type:  "service",
				Label: "//:unchanged",
			},
		},
		cmd: &exec.Cmd{
			Args:    []string{"unchanged"},
			Process: &os.Process{Pid: 1},
		},
	}
	runner := &Runner{
		ctx: context.Background(),
		serviceInstances: map[string]*ServiceInstance{
			service.Label: service,
		},
	}

	if _, err := runner.StartAll(make(chan error, 1)); err != nil {
		t.Fatalf("StartAll() returned an error for an already-running service: %v", err)
	}
}

func TestUpdateSpecsAndRestartRemovesGroup(t *testing.T) {
	service := svclib.ServiceSpec{Type: "service", Label: "//:service", Exe: os.Args[0]}
	group := svclib.ServiceSpec{Type: "group", Label: "//:group", Deps: []string{service.Label}}
	r, err := New(context.Background(), ServiceSpecs{
		service.Label: {ServiceSpec: service},
		group.Label:   {ServiceSpec: group},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := r.UpdateSpecsAndRestart(ServiceSpecs{}, make(chan error, 1), nil); err != nil {
		t.Fatal(err)
	}
	if instance := r.GetInstance(group.Label); instance != nil {
		t.Fatalf("GetInstance(%q) = %v, want nil", group.Label, instance)
	}
}

func TestStopAllStopsOnlyStartedDeferredServices(t *testing.T) {
	started := svclib.ServiceSpec{
		Type:     "service",
		Label:    "//:started",
		Exe:      os.Args[0],
		Env:      map[string]string{helperProcessEnv: "1"},
		Deferred: true,
	}
	neverStarted := svclib.ServiceSpec{Type: "service", Label: "//:never_started", Exe: os.Args[0], Deferred: true}
	r, err := New(context.Background(), ServiceSpecs{
		started.Label:      {ServiceSpec: started},
		neverStarted.Label: {ServiceSpec: neverStarted},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Mirror what svcctl does when a client starts a deferred service.
	instance := r.GetInstance(started.Label)
	if err := instance.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { instance.cmd.Process.Kill() })
	go instance.Wait()

	states, err := r.StopAll()
	if err != nil {
		t.Fatal(err)
	}
	if !instance.Killed() {
		t.Errorf("StopAll() did not stop the started deferred service")
	}
	if states[started.Label] == nil {
		t.Errorf("StopAll() returned no process state for the started deferred service")
	}
	if state, ok := states[neverStarted.Label]; ok {
		t.Errorf("StopAll() returned process state %v for a deferred service that was never started", state)
	}
}
