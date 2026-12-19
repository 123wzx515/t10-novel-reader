package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	readerPidFile     = "reader.pid"
	supervisorPidFile = "supervisor.pid"
	stockFrameFile    = "stock_fb.bin"
)

func pidPath(dir, name string) string { return filepath.Join(dir, name) }

// findRobotPID scans /proc for the stock application. robot_run is started by
// /etc/init.d/robotd; its argv[0] is ./robot_run (or an absolute path).
func findRobotPID() int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	self := os.Getpid()
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == self || pid <= 1 {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err != nil || len(b) == 0 {
			continue
		}
		args := strings.Split(string(b), "\x00")
		base := filepath.Base(args[0])
		if !strings.HasPrefix(base, "robot_run") {
			continue
		}
		if st, err := procState(pid); err != nil || st == 'Z' {
			continue
		}
		return pid
	}
	return 0
}

func procState(pid int) (byte, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	s := string(b)
	i := strings.LastIndex(s, ")")
	if i < 0 || i+2 >= len(s) {
		return 0, errors.New("bad /proc stat")
	}
	return s[i+2], nil
}

func readStockFrame() ([]byte, error) {
	f, err := os.Open("/dev/fb0")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	buf := make([]byte, fbPageSize)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func writeFBFrame(frame []byte) error {
	if len(frame) != fbPageSize {
		return fmt.Errorf("stock frame size %d, want %d", len(frame), fbPageSize)
	}
	f, err := os.OpenFile("/dev/fb0", os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteAt(frame, 0); err != nil {
		return err
	}
	if _, err := f.WriteAt(frame, fbPageSize); err != nil {
		return err
	}
	return nil
}

// restoreRobotIfStopped is the emergency path used when no supervisor remains:
// if robot_run is still frozen, put the saved stock frame back and resume it.
func restoreRobotIfStopped(dir string) {
	robot := findRobotPID()
	if robot == 0 {
		return
	}
	st, err := procState(robot)
	if err != nil || (st != 'T' && st != 't') {
		return
	}
	if frame, err := os.ReadFile(pidPath(dir, stockFrameFile)); err == nil {
		_ = writeFBFrame(frame)
	}
	_ = syscall.Kill(robot, syscall.SIGCONT)
}

// stopExisting stops any running reader and restores the stock app. It is
// idempotent and also handles the case where the reader died without cleanup.
func stopExisting(dir string) {
	pfile := pidPath(dir, readerPidFile)
	if b, err := os.ReadFile(pfile); err == nil {
		pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGTERM)
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				if _, err := os.Stat(pfile); os.IsNotExist(err) {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			if _, err := os.Stat(pfile); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
				time.Sleep(150 * time.Millisecond)
				_ = os.Remove(pfile)
			}
		} else {
			_ = os.Remove(pfile)
		}
	}
	restoreRobotIfStopped(dir)
	_ = os.Remove(pidPath(dir, supervisorPidFile))
}

// daemonize launches a detached supervisor and waits briefly for it to report
// the child reader PID. It returns an exit code for the ADB shell.
func daemonize(dir, bookID string, debug bool) int {
	_ = os.MkdirAll(dir, 0755)
	stopExisting(dir)

	logPath := pidPath(dir, "reader.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open log:", err)
		return 1
	}
	self, err := os.Executable()
	if err != nil || self == "" {
		self = "/mnt/app/novel/reader"
	}
	args := []string{"--supervise", "--dir", dir}
	if debug {
		args = append(args, "--debug")
	}
	if bookID != "" {
		args = append(args, bookID)
	}
	cmd := exec.Command(self, args...)
	cmd.Stdin = nil
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start supervisor:", err)
		_ = logFile.Close()
		return 1
	}
	_ = cmd.Process.Release()
	_ = logFile.Close()

	// Wait for the supervisor to publish the reader PID. This makes the ADB
	// command report failure when robot_run is missing or the supervisor
	// cannot start, while still returning promptly.
	pfile := pidPath(dir, readerPidFile)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if st, err := os.Stat(pfile); err == nil && st.Size() > 0 {
			return 0
		}
		time.Sleep(50 * time.Millisecond)
	}
	return 1
}

// supervise freezes robot_run, starts the UI child, and restores the stock
// screen and process when the child exits for any reason.
func superviseRun(dir, bookID string, debug bool) int {
	_ = os.MkdirAll(dir, 0755)
	robot := findRobotPID()
	if robot == 0 {
		log.Printf("supervise: robot_run not found")
		return 1
	}

	var frame []byte
	if f, err := readStockFrame(); err == nil {
		frame = f
		_ = os.WriteFile(pidPath(dir, stockFrameFile), f, 0644)
	} else {
		log.Printf("supervise: capture framebuffer failed: %v", err)
		if f, err := os.ReadFile(pidPath(dir, stockFrameFile)); err == nil {
			frame = f
		}
	}

	if err := syscall.Kill(robot, syscall.SIGSTOP); err != nil {
		log.Printf("supervise: SIGSTOP robot %d: %v", robot, err)
		return 1
	}
	time.Sleep(80 * time.Millisecond)

	self, err := os.Executable()
	if err != nil || self == "" {
		self = "/mnt/app/novel/reader"
	}
	args := []string{"--run", "--dir", dir}
	if debug {
		args = append(args, "--debug")
	}
	if bookID != "" {
		args = append(args, bookID)
	}
	cmd := exec.Command(self, args...)
	cmd.Stdin = nil
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Printf("supervise: start child: %v", err)
		if frame != nil {
			_ = writeFBFrame(frame)
		}
		_ = syscall.Kill(robot, syscall.SIGCONT)
		return 1
	}
	childPID := cmd.Process.Pid
	_ = os.WriteFile(pidPath(dir, readerPidFile), []byte(strconv.Itoa(childPID)), 0644)
	_ = os.WriteFile(pidPath(dir, supervisorPidFile), []byte(strconv.Itoa(os.Getpid())), 0644)
	log.Printf("supervise: robot=%d reader=%d book=%q", robot, childPID, bookID)

	// Forward termination requests to the child; Wait below then performs the
	// cleanup in one place.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	done := make(chan struct{})
	go func() {
		select {
		case s := <-sigCh:
			_ = cmd.Process.Signal(s)
		case <-done:
		}
	}()
	err = cmd.Wait()
	close(done)

	log.Printf("supervise: reader exited (%v), restoring", err)
	if frame != nil {
		if e := writeFBFrame(frame); e != nil {
			log.Printf("supervise: restore framebuffer: %v", e)
		}
	} else if f, e := os.ReadFile(pidPath(dir, stockFrameFile)); e == nil {
		_ = writeFBFrame(f)
	}
	if e := syscall.Kill(robot, syscall.SIGCONT); e != nil {
		log.Printf("supervise: SIGCONT robot %d: %v", robot, e)
	}
	_ = os.Remove(pidPath(dir, readerPidFile))
	_ = os.Remove(pidPath(dir, supervisorPidFile))
	return 0
}
