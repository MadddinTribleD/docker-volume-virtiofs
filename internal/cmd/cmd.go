package cmd

import (
	"bytes"
	"os/exec"
)

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

func (e ExecResult) Success() bool {
	return e.ExitCode == 0
}

func ExecAndCaptureOutput(bin string, args ...string) (result ExecResult, err error) {
	cmd := exec.Command(bin, args...)

	bufErr := bytes.Buffer{}
	bufOut := bytes.Buffer{}

	cmd.Stderr = &bufErr
	cmd.Stdout = &bufOut

	err = cmd.Run()

	result = ExecResult{
		Stdout:   bufOut.String(),
		Stderr:   bufErr.String(),
		ExitCode: 0,
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
		err = nil
		return
	}

	if err != nil {
		result.ExitCode = -1
		return
	}

	return
}
