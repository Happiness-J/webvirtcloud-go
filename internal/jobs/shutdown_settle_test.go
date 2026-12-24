package jobs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/store"
)

func TestGuestShutdownDoesNotSucceedWhileDomainKeepsRunning(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
while [ "${1#-}" != "$1" ]; do
  case "$1" in
    --connect) shift 2 ;;
    *) shift ;;
  esac
done
case "$1" in
  shutdown)
    printf 'Domain %s is being shutdown\n' "$2"
    exit 0
    ;;
  dominfo)
    printf 'State: running\n'
    exit 0
    ;;
esac
exit 1
`)
	target := sessionTarget(t)
	w := &Worker{runner: runner}
	previousFor, previousPoll := shutdownSettleFor, shutdownSettlePoll
	shutdownSettleFor, shutdownSettlePoll = 40*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		shutdownSettleFor, shutdownSettlePoll = previousFor, previousPoll
	})
	note := w.settleGuestShutdown(context.Background(), &store.Job{Tool: "virsh"}, target, []string{"shutdown", "guest"})
	if !strings.Contains(note, "仍为running") || !strings.Contains(note, "强制断电") {
		t.Fatalf("note = %q", note)
	}
}

func TestGuestShutdownSucceedsWhenDomainStops(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
while [ "${1#-}" != "$1" ]; do
  case "$1" in
    --connect) shift 2 ;;
    *) shift ;;
  esac
done
printf 'State: shut off\n'
exit 0
`)
	target := sessionTarget(t)
	w := &Worker{runner: runner}
	note := w.settleGuestShutdown(context.Background(), &store.Job{Tool: "virsh"}, target, []string{"shutdown", "guest"})
	if note != "" {
		t.Fatalf("stopped domain note = %q", note)
	}
	if got := w.settleGuestShutdown(context.Background(), &store.Job{Tool: "virsh"}, target, []string{"reboot", "guest"}); got != "" {
		t.Fatalf("reboot note = %q", got)
	}
	if got := w.settleGuestShutdown(context.Background(), &store.Job{Tool: "qemu-img"}, target, []string{"shutdown", "guest"}); got != "" {
		t.Fatalf("other tool note = %q", got)
	}
}

func TestGuestShutdownReportsUnreadableState(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
exit 1
`)
	target := sessionTarget(t)
	w := &Worker{runner: runner}
	previousFor, previousPoll := shutdownSettleFor, shutdownSettlePoll
	shutdownSettleFor, shutdownSettlePoll = 20*time.Millisecond, 5*time.Millisecond
	t.Cleanup(func() {
		shutdownSettleFor, shutdownSettlePoll = previousFor, previousPoll
	})
	note := w.settleGuestShutdown(context.Background(), &store.Job{Tool: "virsh"}, target, []string{"shutdown", "guest"})
	if !strings.Contains(note, "无法读取") || !strings.Contains(note, "dominfo") {
		t.Fatalf("note = %q", note)
	}
}

func TestLiveMemoryDoesNotSucceedWhenBalloonStaysPut(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
while [ "${1#-}" != "$1" ]; do
  case "$1" in
    --connect) shift 2 ;;
    *) shift ;;
  esac
done
printf 'Used memory: 524288 KiB\n'
exit 0
`)
	w := &Worker{runner: runner}
	note := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "196608", "--live", "--config"})
	if !strings.Contains(note, "512 MiB") || !strings.Contains(note, "192 MiB") || !strings.Contains(note, "balloon") {
		t.Fatalf("note = %q", note)
	}
	if got := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "196608", "--config"}); got != "" {
		t.Fatalf("config-only note = %q", got)
	}
}

func TestLiveMemoryExplainsCapWhenNoBalloonHoldsMaximum(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
printf 'Max memory: 393216 KiB\nUsed memory: 393216 KiB\n'
exit 0
`)
	w := &Worker{runner: runner}
	note := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "327680", "--live", "--config"})
	if !strings.Contains(note, "384 MiB") || !strings.Contains(note, "320 MiB") || !strings.Contains(note, "停在最大内存") || !strings.Contains(note, "没有可用的 balloon") {
		t.Fatalf("note = %q", note)
	}
	if strings.Contains(note, "没有响应 balloon") || strings.Contains(note, "抬到最大内存") {
		t.Fatalf("cap note reused the old wording: %q", note)
	}
	same := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "393216", "--live", "--config"})
	if same != "" {
		t.Fatalf("request already at the maximum note = %q", same)
	}
}

func TestLiveMemoryKeepsBalloonNoteWhenUsedIsBelowMaximum(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
printf 'Max memory: 524288 KiB\nUsed memory: 393216 KiB\n'
exit 0
`)
	w := &Worker{runner: runner}
	note := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "327680", "--live", "--config"})
	if !strings.Contains(note, "384 MiB") || !strings.Contains(note, "320 MiB") || !strings.Contains(note, "没有响应 balloon") {
		t.Fatalf("note = %q", note)
	}
	if strings.Contains(note, "停在最大内存") {
		t.Fatalf("below-cap balloon miss used the cap note: %q", note)
	}
}

func TestLiveMemorySucceedsWhenUsedMemoryMatches(t *testing.T) {
	runner := shutdownProbeRunner(t, `#!/bin/sh
printf 'Used memory: 196608 KiB\n'
exit 0
`)
	w := &Worker{runner: runner}
	if got := w.settleLiveMemory(context.Background(), &store.Job{Tool: "virsh"}, sessionTarget(t), []string{"setmem", "guest", "196608", "--live", "--config"}); got != "" {
		t.Fatalf("matched note = %q", got)
	}
}

func TestGuestPoweredOffStates(t *testing.T) {
	for _, state := range []string{"shut off", "crashed", " Shut Off "} {
		if !guestPoweredOff(state) {
			t.Fatalf("%q should count as powered off", state)
		}
	}
	if guestPoweredOff("shutdown") {
		t.Fatal("in-progress ACPI shutdown was treated as powered off")
	}
	for _, state := range []string{"running", "paused", "blocked", "pmsuspended", ""} {
		if guestPoweredOff(state) {
			t.Fatalf("%q should stay unsettled", state)
		}
	}
}

func shutdownProbeRunner(t *testing.T, body string) *command.Runner {
	t.Helper()
	script := filepath.Join(t.TempDir(), "virsh")
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	runner := command.NewRunner(config.Config{
		VirshBin: script, QemuImgBin: "missing-qemu-img", QemuIOBin: "missing-qemu-io",
		QemuNbdBin: "missing-qemu-nbd", SSHBin: "missing-ssh", RemotePATH: "/usr/bin:/bin",
		MaxOutputBytes: 4096, MaxArgs: 32, MaxStdinBytes: 1024,
		CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
	})
	return runner
}

func sessionTarget(t *testing.T) command.Target {
	t.Helper()
	target, err := command.ResolveTarget("qemu:///session")
	if err != nil {
		t.Fatal(err)
	}
	return target
}
