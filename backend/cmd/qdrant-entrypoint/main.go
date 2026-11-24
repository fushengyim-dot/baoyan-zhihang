package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

const (
	defaultInitFile    = ".qdrant-initialized"
	recoveryModeEnv    = "QDRANT__STORAGE__RECOVERY_MODE"
	recoveryModeNotice = "Qdrant was killed during initialization. Most likely it's Out-of-Memory. Please check memory consumption, increase memory limit or remove some collections and restart"
)

func main() {
	code := runWithRecovery(
		os.Args[1:],
		os.Environ(),
		os.Getenv("QDRANT_ALLOW_RECOVERY_MODE") == "true",
		initMarkerExists,
		runQdrant,
	)
	os.Exit(code)
}

func runWithRecovery(args, environment []string, allowRecovery bool, markerExists func() bool, run func([]string, []string) int) int {
	code := run(args, environment)
	if !allowRecovery || code != 137 || markerExists() {
		return code
	}
	recoveryEnvironment := setEnvironment(environment, recoveryModeEnv, recoveryModeNotice)
	return run(args, recoveryEnvironment)
}

func initMarkerExists() bool {
	path := os.Getenv("QDRANT_INIT_FILE_PATH")
	if path == "" {
		path = defaultInitFile
	}
	_, err := os.Stat(path)
	return err == nil
}

func setEnvironment(environment []string, key, value string) []string {
	prefix := key + "="
	result := make([]string, 0, len(environment)+1)
	for _, entry := range environment {
		if !strings.HasPrefix(entry, prefix) {
			result = append(result, entry)
		}
	}
	return append(result, prefix+value)
}

func runQdrant(args, environment []string) int {
	command := exec.Command("./qdrant", args...)
	command.Env = environment
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin

	if err := command.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "start qdrant: %v\n", err)
		return 127
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)

	wait := make(chan error, 1)
	go func() { wait <- command.Wait() }()
	for {
		select {
		case received := <-signals:
			if command.Process != nil {
				_ = command.Process.Signal(received)
			}
		case err := <-wait:
			return exitCode(err)
		}
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		fmt.Fprintf(os.Stderr, "wait for qdrant: %v\n", err)
		return 1
	}
	if status, ok := exitError.ProcessState.Sys().(syscall.WaitStatus); ok {
		if status.Signaled() {
			return 128 + int(status.Signal())
		}
		if status.Exited() {
			return status.ExitStatus()
		}
	}
	code := exitError.ExitCode()
	if code >= 0 {
		return code
	}
	return 1
}
