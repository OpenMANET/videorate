//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// Exercise the installed CLI with iw-compatible counters on an ordinary Wi-Fi
// interface. The HTTP server records what the encoder would actually receive.
func TestStandaloneLinuxCamera(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "videorate")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	const station = `#!/bin/sh
test "$*" = "dev wlan0 station dump" || exit 1
n=1
if test -f counter; then read -r old <counter; n=$((old+1)); fi
echo "$n" >counter
failed=0
if test "$n" -gt 2; then failed=$((3*(n-2))); fi
printf 'Station 02:00:00:00:00:01 (on wlan0)\n tx packets: %d\n tx failed: %d\n' "$((100*n))" "$failed"
`
	if err := os.WriteFile(filepath.Join(dir, "iw"), []byte(station), 0755); err != nil {
		t.Fatal(err)
	}
	var bitrate atomic.Int64
	bitrate.Store(1200000)
	applied := make(chan int64, 32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/config/paths/get/camera":
			fmt.Fprintf(w, `{"source":"rpiCamera","rpiCameraBitrate":%d}`, bitrate.Load())
		case "PATCH /v3/config/paths/patch/camera":
			var patch struct {
				Rate int64 `json:"rpiCameraBitrate"`
			}
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			bitrate.Store(patch.Rate)
			applied <- patch.Rate
		default:
			fmt.Fprint(w, `{"items":[],"readers":[]}`)
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-iface", "wlan0", "-rpicamera", "-managed-camera", "-no-queue-check", "-api", strings.TrimPrefix(server.URL, "http://"), "-path", "camera", "-viewer-poll", "0.02", "-interval", "0.05", "-status", filepath.Join(dir, "status.json"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	}()
	for _, want := range []int64{500000, 350000} {
		select {
		case got := <-applied:
			if got != want {
				t.Fatalf("encoder bitrate %d, want %d", got, want)
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for encoder bitrate")
		}
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("shutdown: %v\n%s", err, logs.String())
	}
	if got := bitrate.Load(); got != 1200000 {
		t.Fatalf("shutdown left camera at %d bit/s", got)
	}
}
