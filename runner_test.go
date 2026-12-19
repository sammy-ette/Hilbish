package main

import (
	"testing"

	"github.com/sammy-ette/hilbish/moonlight"
)

func commandExitResult(t *testing.T, runnerBody string) (*moonlight.Table, error) {
	t.Helper()
	initTestRuntime(t)

	v, err := l.DoString(`
		local seen
		bait.catch('command.exit', function(code, cmd)
			seen = { code = code, cmd = cmd }
		end)

		hilbish.runner.add('testrunner', {
			run = function() ` + runnerBody + ` end,
			validate = function() return true end,
		})
		hilbish.runner.setCurrent('testrunner')

		hilbish.runner.run('echo hi')
		return seen
	`)
	if err != nil {
		return nil, err
	}

	return moonlight.ToTable(v), nil
}

func assertCommandExit(t *testing.T, tbl *moonlight.Table, wantCode int, wantCmd string) {
	t.Helper()

	code, ok := tbl.Get(moonlight.StringValue("code")).TryInt()
	if !ok || int(code) != wantCode {
		t.Errorf("command.exit code = %v (ok=%v), want %d", code, ok, wantCode)
	}
	cmd, ok := tbl.Get(moonlight.StringValue("cmd")).TryString()
	if !ok || cmd != wantCmd {
		t.Errorf("command.exit cmd = %q (ok=%v), want %q", cmd, ok, wantCmd)
	}
}

func TestRunnerThrowingTableDoesNotKillShell(t *testing.T) {
	tbl, err := commandExitResult(t, `error({ message = 'kaboom' })`)
	if err != nil {
		t.Fatalf("runner.run propagated an error: %v", err)
	}

	assertCommandExit(t, tbl, 124, "echo hi")
}

func TestRunnerThrowingStringStillReportsCommand(t *testing.T) {
	tbl, err := commandExitResult(t, `error('kaboom')`)
	if err != nil {
		t.Fatalf("runner.run propagated an error: %v", err)
	}

	assertCommandExit(t, tbl, 124, "echo hi")
}

func TestRunnerNonTableResultIsRejected(t *testing.T) {
	tbl, err := commandExitResult(t, `return nil`)
	if err != nil {
		t.Fatalf("runner.run propagated an error: %v", err)
	}

	assertCommandExit(t, tbl, 124, "echo hi")
}
