package downloader

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"JemDownloader/internal/platform"
)

var (
	// ErrAlreadyRunning is returned by Run when a download is already in
	// progress (spec section 39: "one download at a time in V1").
	ErrAlreadyRunning = errors.New("a download is already running")
	// ErrCancelled is returned by Run when the download was stopped via Cancel.
	ErrCancelled = errors.New("download cancelled")
	// ErrNotRunning is returned by Cancel when there is nothing to cancel.
	ErrNotRunning = errors.New("no active download")
)

// interruptGracePeriod is how long a cancelled process gets to shut down
// cleanly (SIGINT) before it's forcibly killed.
const interruptGracePeriod = 5 * time.Second

// Downloader manages a single, cancellable yt-dlp child process.
// Safe for concurrent use.
type Downloader struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
	active bool
}

func New() *Downloader {
	return &Downloader{}
}

// IsActive reports whether a download is currently running.
func (d *Downloader) IsActive() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.active
}

// Run executes ytDlpPath with args, streaming each line of combined
// stdout/stderr output to onLine as it arrives. It blocks until the process
// exits, is cancelled via Cancel, or ctx is done.
func (d *Downloader) Run(ctx context.Context, ytDlpPath string, args []string, onLine func(string)) error {
	d.mu.Lock()
	if d.active {
		d.mu.Unlock()
		return ErrAlreadyRunning
	}
	d.active = true
	d.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)

	cmd := exec.Command(ytDlpPath, args...)
	setProcAttrs(cmd)
	platform.ForceUTF8Env(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		d.finish()
		cancel()
		return fmt.Errorf("creating stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		d.finish()
		cancel()
		return fmt.Errorf("creating stderr pipe: %w", err)
	}

	d.mu.Lock()
	d.cmd = cmd
	d.cancel = cancel
	d.mu.Unlock()

	defer d.finish()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %s: %w", filepath.Base(ytDlpPath), err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go streamLines(stdout, onLine, &wg)
	go streamLines(stderr, onLine, &wg)

	// Watch for cancellation independently of cmd.Wait so we can escalate
	// from a graceful interrupt to a forced kill.
	waitDone := make(chan struct{})
	go func() {
		select {
		case <-runCtx.Done():
			interruptProcessTree(cmd)
			select {
			case <-waitDone:
			case <-time.After(interruptGracePeriod):
				killProcessTree(cmd)
			}
		case <-waitDone:
		}
	}()

	wg.Wait()
	waitErr := cmd.Wait()
	close(waitDone)

	if runCtx.Err() != nil {
		return ErrCancelled
	}
	if waitErr != nil {
		return fmt.Errorf("%s exited with error: %w", filepath.Base(ytDlpPath), waitErr)
	}

	return nil
}

// Cancel stops the currently running download, if any.
func (d *Downloader) Cancel() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.active || d.cancel == nil {
		return ErrNotRunning
	}

	d.cancel()
	return nil
}

func (d *Downloader) finish() {
	d.mu.Lock()
	d.active = false
	d.cmd = nil
	d.cancel = nil
	d.mu.Unlock()
}

func streamLines(r io.Reader, onLine func(string), wg *sync.WaitGroup) {
	defer wg.Done()
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if onLine != nil {
			onLine(scanner.Text())
		}
	}
}
