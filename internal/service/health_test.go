package service

import (
	"net/http"
	"testing"
)

func TestFailoverPicksTheNextReadyAccountInPriorityOrder(t *testing.T) {
	list := []AccountView{
		{ID: "a", Name: "a", Position: 1, Enabled: true, Active: true, Status: "ready", UsedPercent: 60},
		{ID: "b", Name: "b", Position: 2, Enabled: true, Status: "reserved"},
		{ID: "c", Name: "c", Position: 3, Enabled: false, Status: "ready"},
		{ID: "d", Name: "d", Position: 4, Enabled: true, Status: "ready"},
		{ID: "e", Name: "e", Position: 5, Enabled: true, Status: "ready"},
	}
	got := failoverFor(list, 90)
	if got.UsableCount != 3 {
		t.Fatalf("usable %d, want 3 (a, d, e)", got.UsableCount)
	}
	if got.Next == nil || got.Next.ID != "d" || got.Next.Position != 4 {
		t.Fatalf("next %+v, want d", got.Next)
	}
	if got.ActiveUsedPercent != 60 || got.ActiveRemainingToThreshold != 30 {
		t.Fatalf("active %v used, %v left", got.ActiveUsedPercent, got.ActiveRemainingToThreshold)
	}
}

func TestFailoverWithoutActiveOrNextAccount(t *testing.T) {
	got := failoverFor(nil, 90)
	if got.UsableCount != 0 || got.Next != nil || got.ActiveRemainingToThreshold != 0 {
		t.Fatalf("unexpected %+v", got)
	}
	over := failoverFor([]AccountView{{ID: "a", Enabled: true, Active: true, Status: "ready", UsedPercent: 95}}, 90)
	if over.ActiveRemainingToThreshold != 0 || over.Next != nil {
		t.Fatalf("past the threshold: %+v", over)
	}
}

func TestHealthFromStatus(t *testing.T) {
	running := StatusView{
		State:         engineState{Phase: PhaseRunning},
		Proxy:         &proxyView{},
		ActiveAccount: &AccountView{ID: "a"},
		Accounts:      map[string]int{"total": 2, "ready": 1, "disabled": 1},
		Version:       "1.2.3",
	}
	h := healthFrom(running)
	if !h.OK || !h.ProxyListening || !h.ActiveAccount || h.AccountsUsable != 1 || h.Version != "1.2.3" {
		t.Fatalf("running: %+v", h)
	}
	for name, view := range map[string]StatusView{
		"off":      {State: engineState{Phase: PhaseOff}, Proxy: &proxyView{}},
		"waiting":  {State: engineState{Phase: PhaseWaiting, Code: CodeNoAccounts}},
		"no proxy": {State: engineState{Phase: PhaseRunning}},
	} {
		if healthFrom(view).OK {
			t.Fatalf("%s must not be ok", name)
		}
	}
	if got := healthFrom(StatusView{State: engineState{Phase: PhaseWaiting, Code: CodeNoAccounts}}); got.Code != CodeNoAccounts {
		t.Fatalf("code %q", got.Code)
	}
}

func TestHealthEndpointAndStatusFailover(t *testing.T) {
	d := newTestDaemon(t)
	addTestAccount(t, d, "one")
	addTestAccount(t, d, "two")
	c := newDashboardClient(t, d)

	// The engine is not running in this test, so the core is alive but not ok.
	rec := c.do(http.MethodGet, "/api/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d %s", rec.Code, rec.Body)
	}
	h := decodeBody[HealthView](t, rec)
	if h.OK || h.AccountsUsable != 2 {
		t.Fatalf("health %+v", h)
	}
	if rec := c.do(http.MethodGet, "/api/health?ready=1", nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("health?ready=1: %d, want 503", rec.Code)
	}

	st := decodeBody[StatusView](t, c.do(http.MethodGet, "/api/status", nil))
	if st.Failover == nil || st.Failover.UsableCount != 2 {
		t.Fatalf("status failover %+v", st.Failover)
	}
	// The old fields stay.
	if st.Accounts["total"] != 2 || st.Threshold == 0 {
		t.Fatalf("status accounts %v threshold %v", st.Accounts, st.Threshold)
	}
}
