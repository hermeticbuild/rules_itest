package main

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// output passes svcinit's output through and reports when it contains marker,
// unless marker is empty.
type output struct {
	seen   bytes.Buffer
	marker []byte
	found  chan struct{}
	once   sync.Once
}

func (o *output) Write(p []byte) (int, error) {
	os.Stdout.Write(p)
	o.seen.Write(p)
	if len(o.marker) > 0 && bytes.Contains(o.seen.Bytes(), o.marker) {
		o.once.Do(func() { close(o.found) })
	}
	return len(p), nil
}

func main() {
	log.SetFlags(0)
	r, err := runfiles.New()
	if err != nil {
		log.Fatal(err)
	}
	target, err := r.Rlocation(os.Getenv("TARGET_TO_RUN"))
	if err != nil {
		log.Fatal(err)
	}
	expectedExitCode, err := strconv.Atoi(os.Getenv("EXPECTED_EXIT_CODE"))
	if err != nil {
		log.Fatal(err)
	}
	expectedOutput := os.Getenv("EXPECTED_OUTPUT")
	interruptOn := os.Getenv("INTERRUPT_ON")

	cmd := exec.Command(target)
	for _, kv := range append(os.Environ(), r.Env()...) {
		// svcinit takes TEST_TARGET to mean that it is running a test.
		if !strings.HasPrefix(kv, "TEST_TARGET=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	out := &output{marker: []byte(interruptOn), found: make(chan struct{})}
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	if interruptOn != "" {
		go func() {
			<-out.found
			// Leave svcinit time to exit on its own, which it is expected not to do.
			time.Sleep(time.Second)
			cmd.Process.Signal(os.Interrupt)
		}()
	}

	exitCode := 0
	if err := cmd.Wait(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			log.Fatal(err)
		}
		exitCode = exitErr.ExitCode()
	}
	if exitCode != expectedExitCode {
		log.Fatalf("%s exited with code %d, expected %d", target, exitCode, expectedExitCode)
	}
	if !bytes.Contains(out.seen.Bytes(), []byte(expectedOutput)) {
		log.Fatalf("%s did not output %q", target, expectedOutput)
	}
}
