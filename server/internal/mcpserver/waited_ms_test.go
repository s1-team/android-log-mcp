package mcpserver

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s1crab/android-log-mcp/server/internal/device"
	"github.com/s1crab/android-log-mcp/server/internal/model"
	"github.com/s1crab/android-log-mcp/server/internal/store"
)

const waitedMsBudget = 8000

// waitedMsFixture is a tiny offline store plus a writer handle so a test
// can append while logcat_search is in its wait loop.
func waitedMsFixture(t *testing.T) (*Tools, *store.Store, string) {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(base, "emu-1", store.Config{})
	if err != nil {
		t.Fatal(err)
	}
	st.UpdateMeta(func(m *store.Meta) {
		m.Serial, m.TZ = "emu-1", "UTC"
		m.Sessions = append(m.Sessions, store.Session{BootID: "b1-full", Boot: "b1", FirstSeq: 1})
		m.LastBootID = "b1-full"
	})
	if err := st.Append([]*model.Record{{
		TimeNs: time.Now().Add(-time.Minute).UnixNano(),
		PID:    100, TID: 100, Level: 'I', Tag: "Seed", Msg: "seed", Boot: "b1",
	}}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	m := device.NewManager(base, store.Config{})
	m.NoADB = true
	m.Start(context.Background())
	t.Cleanup(m.Close)
	tl := &Tools{M: m}
	w, err := store.Open(base, "emu-1", store.Config{})
	if err != nil || !w.IsWriter() {
		t.Fatalf("reopen writer: err=%v writer=%v", err, w != nil && w.IsWriter())
	}
	t.Cleanup(func() { w.Close() })
	out, isErr := call(t, tl, "logcat_search", `{"limit":1}`)
	if isErr {
		t.Fatal(out)
	}
	i := strings.Index(out, "newer: ")
	if i < 0 {
		t.Fatalf("no newer cursor in:\n%s", out)
	}
	cur := kvOf(out[i:])["after"]
	if cur == "" {
		t.Fatalf("empty after cursor in:\n%s", out)
	}
	return tl, w, cur
}

func waitedMsOf(t *testing.T, out string) int {
	t.Helper()
	v := kvOf(firstLine(out))["waited_ms"]
	if v == "" {
		t.Fatalf("header missing waited_ms:\n%s", out)
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("waited_ms=%q: %v\n%s", v, err, out)
	}
	return n
}

func checkElapsedWaitedMs(t *testing.T, out string, elapsed time.Duration, budget int) int {
	t.Helper()
	got := waitedMsOf(t, out)
	if got == budget {
		t.Fatalf("waited_ms=%d equals the requested budget %d (want elapsed time):\n%s", got, budget, out)
	}
	el := elapsed.Milliseconds()
	// waited_ms covers only the wait loop; wall time also includes setup/render.
	lo, hi := el-200, el+200
	if lo < 1 {
		lo = 1
	}
	if int64(got) < lo || int64(got) > hi {
		t.Fatalf("waited_ms=%d not close to elapsed %d ms (want %d..%d):\n%s", got, el, lo, hi, out)
	}
	if got >= budget {
		t.Fatalf("waited_ms=%d is not less than the budget %d:\n%s", got, budget, out)
	}
	return got
}

// Empty-after-wait: cancel before the wait_ms budget so elapsed cannot
// equal the requested budget (the previous header used wait_ms itself).
func TestWaitedMsEmptyIsElapsedNotBudget(t *testing.T) {
	t.Parallel()
	tl, _, cur := waitedMsFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(300*time.Millisecond, cancel)
	start := time.Now()
	out, isErr := tl.Call(ctx, "logcat_search", json.RawMessage(`{"after":`+strconv.Quote(cur)+`,"wait_ms":`+strconv.Itoa(waitedMsBudget)+`}`))
	elapsed := time.Since(start)
	if isErr {
		t.Fatalf("unexpected error:\n%s", out)
	}
	if strings.Fields(firstLine(out))[0] != "empty" {
		t.Fatalf("want empty after cancelled wait, got:\n%s", out)
	}
	checkElapsedWaitedMs(t, out, elapsed, waitedMsBudget)
}

// Success-after-wait: a match arrives mid-wait; waited_ms is elapsed, not
// the requested budget, and the match is returned.
func TestWaitedMsSuccessAfterWaitIsElapsed(t *testing.T) {
	t.Parallel()
	tl, w, cur := waitedMsFixture(t)
	type result struct {
		out   string
		isErr bool
		took  time.Duration
	}
	ch := make(chan result, 1)
	go func() {
		start := time.Now()
		out, isErr := tl.Call(context.Background(), "logcat_search", json.RawMessage(`{"after":`+strconv.Quote(cur)+`,"wait_ms":`+strconv.Itoa(waitedMsBudget)+`}`))
		ch <- result{out, isErr, time.Since(start)}
	}()
	time.Sleep(300 * time.Millisecond)
	if err := w.Append([]*model.Record{{
		TimeNs: time.Now().UnixNano(),
		PID:    101, TID: 101, Level: 'I', Tag: "WaitProbe", Msg: "waited-ms-success", Boot: "b1",
	}}); err != nil {
		t.Fatal(err)
	}
	var got result
	select {
	case got = <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("search did not return after a mid-wait append")
	}
	if got.isErr {
		t.Fatalf("unexpected error:\n%s", got.out)
	}
	if strings.Fields(firstLine(got.out))[0] != "ok" {
		t.Fatalf("want ok after a mid-wait match, got:\n%s", got.out)
	}
	if !strings.Contains(got.out, "waited-ms-success") {
		t.Fatalf("missing mid-wait match in:\n%s", got.out)
	}
	checkElapsedWaitedMs(t, got.out, got.took, waitedMsBudget)
}
