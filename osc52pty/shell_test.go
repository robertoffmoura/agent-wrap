package main

import (
	"io"
	"io/ioutil"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
)

func TestShell(t *testing.T) {
	var s shell
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	err := s.Open(shellOptions{
		CmdLine: []string{"head", "-1"},
		Stdin:   stdinR,
		Stdout:  stdoutW,
	})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	defer s.Close()
	_, err = stdinW.Write([]byte("hello world\n"))
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	exitCode, err := s.Wait()
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	if !assert.Equal(t, 0, exitCode) {
		t.FailNow()
	}
	output, err := ioutil.ReadAll(stdoutR)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	if !assert.Equal(t, "hello world\r\nhello world\r\n", string(output)) {
		t.FailNow()
	}
}

func TestShellSigwinchAfterClose(t *testing.T) {
	// Stdin must be a terminal for the SIGWINCH handler to be installed.
	ptmx, tty, err := pty.Open()
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	defer ptmx.Close()
	var s shell
	err = s.Open(shellOptions{
		CmdLine: []string{"true"},
		Stdin:   tty,
	})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	_, err = s.Wait()
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	s.Close()
	// A resize during shutdown must not panic with "send on closed channel".
	err = syscall.Kill(syscall.Getpid(), syscall.SIGWINCH)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	time.Sleep(100 * time.Millisecond)
}
