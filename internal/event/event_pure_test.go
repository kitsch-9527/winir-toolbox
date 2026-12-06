package event

import (
	"strings"
	"testing"
	"time"
)

// ── BuildTimeFilter ───────────────────────────────────────────────

func TestBuildTimeFilter_ZeroDays(t *testing.T) {
	got := BuildTimeFilter(0, time.Now())
	if got != "*" {
		t.Errorf("BuildTimeFilter(0) = %q, want '*'", got)
	}
}

func TestBuildTimeFilter_NegativeDays(t *testing.T) {
	got := BuildTimeFilter(-1, time.Now())
	if got != "*" {
		t.Errorf("BuildTimeFilter(-1) = %q, want '*'", got)
	}
}

func TestBuildTimeFilter_PositiveDays(t *testing.T) {
	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	got := BuildTimeFilter(1, now)
	if !strings.Contains(got, "TimeCreated") {
		t.Errorf("BuildTimeFilter should contain TimeCreated: %q", got)
	}
	if !strings.Contains(got, "2026-05-14") {
		t.Errorf("BuildTimeFilter(1, 2026-05-15) should filter from 2026-05-14, got: %q", got)
	}
}

func TestBuildTimeFilter_Format(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	got := BuildTimeFilter(7, now)
	expectedPrefix := "*[System[TimeCreated[@SystemTime >= '"
	if !strings.HasPrefix(got, expectedPrefix) {
		t.Errorf("BuildTimeFilter format mismatch:\ngot:      %q\nexpected prefix: %q", got, expectedPrefix)
	}
	if !strings.HasSuffix(got, "']]]") {
		t.Errorf("BuildTimeFilter should end with ']]]: %q", got)
	}
}

// ── BuildQueryXML ─────────────────────────────────────────────────

func TestBuildQueryXML_ContainsChannel(t *testing.T) {
	got := BuildQueryXML("System", "*")
	if !strings.Contains(got, "System") {
		t.Errorf("BuildQueryXML should contain channel: %q", got)
	}
}

func TestBuildQueryXML_ContainsSelect(t *testing.T) {
	got := BuildQueryXML("Application", "*[System[EventID=100]]")
	if !strings.Contains(got, "EventID=100") {
		t.Errorf("BuildQueryXML should contain select clause: %q", got)
	}
}

func TestBuildQueryXML_XMLStructure(t *testing.T) {
	got := BuildQueryXML("Security", "*")
	if !strings.Contains(got, "<QueryList>") || !strings.Contains(got, "</QueryList>") {
		t.Errorf("BuildQueryXML missing QueryList tags: %q", got)
	}
	if !strings.Contains(got, "<Query") || !strings.Contains(got, "</Query>") {
		t.Errorf("BuildQueryXML missing Query tags: %q", got)
	}
	if !strings.Contains(got, "<Select") || !strings.Contains(got, "</Select>") {
		t.Errorf("BuildQueryXML missing Select tags: %q", got)
	}
}

func TestBuildQueryXML_ChannelInBothPathAttributes(t *testing.T) {
	got := BuildQueryXML("ForwardedEvents", "*")
	// Path attribute should appear twice (on Query and Select)
	if strings.Count(got, `Path="ForwardedEvents"`) != 2 {
		t.Errorf("BuildQueryXML should have Path=channel on both Query and Select, got: %q", got)
	}
}

// ── EvtTypeMap ────────────────────────────────────────────────────

func TestEvtTypeMap_HasSystem(t *testing.T) {
	if EvtTypeMap[1] != EvtTypeSystem {
		t.Errorf("EvtTypeMap[1] = %q, want %q", EvtTypeMap[1], EvtTypeSystem)
	}
}

func TestEvtTypeMap_HasApplication(t *testing.T) {
	if EvtTypeMap[2] != EvtTypeApplication {
		t.Errorf("EvtTypeMap[2] = %q, want %q", EvtTypeMap[2], EvtTypeApplication)
	}
}

func TestEvtTypeMap_HasSecurity(t *testing.T) {
	if EvtTypeMap[3] != EvtTypeSecurity {
		t.Errorf("EvtTypeMap[3] = %q, want %q", EvtTypeMap[3], EvtTypeSecurity)
	}
}

func TestEvtTypeMap_AllFive(t *testing.T) {
	if len(EvtTypeMap) != 5 {
		t.Errorf("EvtTypeMap length = %d, want 5", len(EvtTypeMap))
	}
}
