package mpv

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

type process struct {
	mpv     *os.Process
	done    chan struct{}
	state   *os.ProcessState
	waitErr error
}

func newProcess(socketPath string) (*process, error) {
	p := &process{done: make(chan struct{})}
	if err := p.start(socketPath); err != nil {
		return nil, err
	}

	go p.observeExit()

	return p, nil
}

func (p *process) start(socketPath string) error {
	args := buildArgs(socketPath)
	cmd := exec.Command("mpv", args...)

	if err := cmd.Start(); err != nil {
		return err
	}

	p.mpv = cmd.Process
	return nil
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

func (p *process) cleanup() error {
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

func buildArgs(socketPath string) []string {
	return []string{
		"--fullscreen",
		"--input-ipc-server=" + socketPath,
		"--ytdl",
		"--volume=80",
		"--idle=yes",

		// HARDWARE ACCELERATION (RPi5)
		"--hwdec=auto-safe",

		// CACHING - pause if buffer runs low instead of slow-mo
		"--cache=yes",
		"--cache-secs=60",
		"--cache-pause-initial=yes",
		"--cache-pause-wait=3",
		"--demuxer-max-bytes=300MiB",
		"--demuxer-max-back-bytes=150MiB",
		"--demuxer-readahead-secs=60",

		// PERFORMANCE
		"--framedrop=vo",

		// AUDIO
		// "--audio-buffer=1",

		// NETWORK
		"--network-timeout=30",
		"--force-seekable=yes",

		// YOUTUBE: Prefer H.264 (hardware decoded) over VP9/AV1
		"--ytdl-format=bestvideo[height<=1080][vcodec^=avc1]+bestaudio[acodec^=mp4a]/bestvideo[height<=1080][vcodec^=avc1]+bestaudio/best[height<=1080]",
	}
}
