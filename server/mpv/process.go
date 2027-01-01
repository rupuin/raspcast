package mpv

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
)

type process struct {
	mpv     *os.Process
	done    chan struct{}
	state   *os.ProcessState
	waitErr error
}

func startProcess(socketPath string) (*process, error) {
	p := &process{done: make(chan struct{})}
	args := buildArgs(socketPath)
	cmd := exec.Command("mpv", args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p.mpv = cmd.Process
	go p.observeExit()

	return p, nil
}

func (p *process) observeExit() {
	p.state, p.waitErr = p.mpv.Wait()
	close(p.done) // like resolving completion promise

	if p.waitErr != nil {
		slog.Error("wait for mpv", "wait_err", p.waitErr, "pid", p.mpv.Pid)
	}

	slog.Info("mpv exited",
		"pid", p.mpv.Pid,
		"state", p.state.String(),
		"exit_code", p.state.ExitCode())
}

func (p *process) terminate() error {
	err := p.mpv.Kill()
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("kill mpv: %w", err)
	}

	<-p.done // like await done
	if p.waitErr != nil {
		return fmt.Errorf("wait for mpv after termination: %w", p.waitErr)
	}
	return nil
}

func (p *process) requestExit() error {
	return p.mpv.Signal(syscall.SIGTERM)
}

func buildArgs(socketPath string) []string {
	return []string{
		"--fullscreen",
		"--input-ipc-server=" + socketPath,
		"--volume=80",
		"--idle=yes",
		"--quiet",
		"--reset-on-next-file=pause",

		// PERFORMANCE - the default profile drops frames at 60fps on RPi5
		"--profile=fast",

		// HARDWARE ACCELERATION - RPi5 has none for H.264, may help with HEVC files
		"--hwdec=auto-safe",

		// CACHING - pause if buffer runs low instead of slow-mo
		"--cache-pause-initial=yes",
		"--cache-pause-wait=3",

		// NETWORK
		"--network-timeout=30",
		"--force-seekable=yes",

		// YOUTUBE: Prefer H.264 (cheap to decode in software), then any codec up to 1080p
		"--ytdl-format=bestvideo[height<=1080][vcodec^=avc1]+bestaudio/bestvideo[height<=1080]+bestaudio/best[height<=1080]/best",
	}
}
