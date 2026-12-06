package process

import (
	"os"
	"testing"
)

// ── ProcessCache.Get ───────────────────────────────────────────────────

func TestProcessCache_Get_ExistingPID(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	cp := cache.Get(pid)
	if cp == nil {
		t.Fatal("Get() returned nil for current process")
	}
	if cp.Basic == nil {
		t.Fatal("Get() returned CachedProcess with nil Basic")
	}
	if cp.Basic.Pid != pid {
		t.Errorf("Pid = %d, want %d", cp.Basic.Pid, pid)
	}
	if cp.Basic.Name == "" {
		t.Error("Name is empty")
	}
	if cp.Basic.Status != StatusAlive {
		t.Errorf("Status = %v, want StatusAlive", cp.Basic.Status)
	}
	if cp.Pid != pid {
		t.Errorf("CachedProcess.Pid = %d, want %d", cp.Pid, pid)
	}
	t.Logf("Process: Name=%q  Pid=%d  Ppid=%d  SessionId=%d  CreateTime=%q",
		cp.Basic.Name, cp.Basic.Pid, cp.Basic.Ppid, cp.Basic.SessionId, cp.Basic.CreateTime)
}

func TestProcessCache_Get_NonExistentPID(t *testing.T) {
	cache := NewProcessCache()

	// First trigger the full snapshot with an existing PID
	_ = cache.Get(uint32(os.Getpid()))

	// Then query a PID that should not exist
	const nonExistentPID uint32 = 99999999
	cp := cache.Get(nonExistentPID)
	if cp != nil {
		t.Fatalf("Get(%d) should return nil for non-existent PID, got %+v", nonExistentPID, cp)
	}
}

func TestProcessCache_Get_DoubleGet(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	cp1 := cache.Get(pid)
	if cp1 == nil {
		t.Fatal("First Get() returned nil")
	}

	cp2 := cache.Get(pid)
	if cp2 == nil {
		t.Fatal("Second Get() returned nil")
	}

	if cp1 != cp2 {
		t.Error("Double-get returned different pointers — expected the same CachedProcess instance")
	}
}

// ── ProcessCache.CheckPidReuse ─────────────────────────────────────────

func TestProcessCache_CheckPidReuse_UnknownCreateTime(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	// Trigger snapshot to populate cache
	_ = cache.Get(pid)

	// expected=0 表示快照未记录创建时间（XP List 回退）——未知不等于不匹配。
	if !cache.CheckPidReuse(pid, 0) {
		t.Error("CheckPidReuse with unknown createTime (0) should return true")
	}
	if cp := cache.Get(pid); cp == nil || cp.Basic == nil || cp.Basic.Status == StatusPidReused {
		t.Error("unknown createTime must not mark the process as PID-reused")
	}
}

func TestProcessCache_CheckPidReuse_WrongCreateTime(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	// Trigger snapshot to populate cache
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		t.Fatal("Get() returned nil for current process")
	}
	if cp.Basic.CreateTimeRaw == 0 {
		t.Skip("CreateTimeRaw is 0 (XP list fallback); cannot test a wrong non-zero create time")
	}

	// Wrong createTime should fail
	if cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw+3600) {
		t.Error("CheckPidReuse with a wrong createTime should return false")
	}

	// After failure, status should be StatusPidReused
	cp = cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		t.Fatal("CachedProcess disappeared after CheckPidReuse")
	}
	if cp.Basic.Status != StatusPidReused {
		t.Errorf("Status after CheckPidReuse failure = %v, want StatusPidReused", cp.Basic.Status)
	}
}

func TestProcessCache_CheckPidReuse_CorrectCreateTime(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	// Trigger snapshot to populate cache
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		t.Fatal("Get() returned nil for current process")
	}

	// Use the recorded CreateTimeRaw
	if cp.Basic.CreateTimeRaw == 0 {
		t.Skip("CreateTimeRaw is 0, cannot verify correct create time")
	}

	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		t.Error("CheckPidReuse with correct createTime should return true")
	}
}

// ── ProcessCache.GetConnections ────────────────────────────────────────

func TestProcessCache_GetConnections_CurrentProcess(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())

	// Trigger snapshot
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		t.Fatal("Get() returned nil for current process")
	}

	conns, err := cache.GetConnections(pid)
	if err != nil {
		t.Fatalf("GetConnections(%d) failed: %v", pid, err)
	}
	// The current process may or may not have connections — that's OK.
	// The test verifies the API call succeeds and returns the correct type.
	t.Logf("GetConnections(%d) returned %d entries", pid, len(conns))
	for _, c := range conns {
		if c.Protocol == "" {
			t.Error("ConnectionEntry has empty Protocol")
		}
		if c.LocalAddr == "" {
			t.Error("ConnectionEntry has empty LocalAddr")
		}
	}
}

func TestProcessCache_GetConnections_NonExistentPID(t *testing.T) {
	cache := NewProcessCache()
	_ = cache.Get(uint32(os.Getpid()))

	// Non-existent PID should return empty slice, not error
	conns, err := cache.GetConnections(99999999)
	if err != nil {
		t.Fatalf("GetConnections(non-existent) failed: %v", err)
	}
	if len(conns) != 0 {
		t.Errorf("GetConnections(non-existent) returned %d entries, want 0", len(conns))
	}
}

func TestProcessCache_GetConnections_Cached(t *testing.T) {
	cache := NewProcessCache()
	pid := uint32(os.Getpid())
	_ = cache.Get(pid)

	// First call triggers enumeration + caching
	conns1, _ := cache.GetConnections(pid)
	if !cache.connectionsCached {
		t.Fatal("connectionsCached should be true after first GetConnections")
	}

	// Second call should return same data from cache
	conns2, _ := cache.GetConnections(pid)
	if len(conns1) != len(conns2) {
		t.Errorf("Cached result length mismatch: %d vs %d", len(conns1), len(conns2))
	}
}

// ── ProcessCache snapshot ──────────────────────────────────────────────

func TestProcessCache_SnapshotOnlyOnce(t *testing.T) {
	cache := NewProcessCache()

	pid1 := uint32(os.Getpid())
	_ = cache.Get(pid1)

	// Verify snapshot happened
	if !cache.snapshotDone {
		t.Fatal("snapshotDone should be true after first Get")
	}

	// Get a non-existent PID
	cp := cache.Get(99999999)
	if cp != nil {
		t.Fatal("Non-existent PID should return nil after snapshot")
	}
}
