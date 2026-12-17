package service

import (
	"net/http"

	"github.com/clubapp8/ClubWizard/internal/accounts"
)

// HealthView is the short answer of GET /api/health, for an app or a
// watchdog that only needs to know whether the core is serving.
type HealthView struct {
	// OK is set when the proxy is running and listening.
	OK bool `json:"ok"`
	// Phase and Code are the engine state (State in /api/status).
	Phase string `json:"phase"`
	Code  string `json:"code,omitempty"`
	// ProxyListening: the proxy has a listener.
	ProxyListening bool `json:"proxy_listening"`
	// ActiveAccount: an account is supplying the proxy pass.
	ActiveAccount bool `json:"active_account"`
	// AccountsUsable counts the enabled accounts that are ready.
	AccountsUsable int    `json:"accounts_usable"`
	Version        string `json:"version"`
}

// FailoverView says how the accounts take over from each other: when the
// active account reaches the switch threshold, the next usable account (by
// priority order) becomes active. It only adds to /api/status.
type FailoverView struct {
	// ThresholdPercent is accounts.switch_threshold_percent.
	ThresholdPercent float64 `json:"threshold_percent"`
	// UsableCount counts the enabled accounts that are ready.
	UsableCount int `json:"usable_count"`
	// ActiveUsedPercent is how much of its quota the active account used.
	ActiveUsedPercent float64 `json:"active_used_percent"`
	// ActiveRemainingToThreshold is how many percent of the quota the
	// active account may still use before the next account takes over; 0 when
	// no account is active or the threshold is reached.
	ActiveRemainingToThreshold float64 `json:"active_remaining_to_threshold_percent"`
	// Next is the account that would take over now, if there is one.
	Next *FailoverNext `json:"next,omitempty"`
}

// FailoverNext names the account that would take over.
type FailoverNext struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// failoverFor builds the failover summary from the accounts in priority order.
func failoverFor(list []AccountView, threshold float64) *FailoverView {
	view := &FailoverView{ThresholdPercent: threshold}
	for i := range list {
		acc := &list[i]
		if !acc.Enabled || acc.Status != string(accounts.StatusReady) {
			continue
		}
		view.UsableCount++
		if acc.Active {
			view.ActiveUsedPercent = acc.UsedPercent
			if left := threshold - acc.UsedPercent; left > 0 {
				view.ActiveRemainingToThreshold = left
			}
			continue
		}
		if view.Next == nil {
			view.Next = &FailoverNext{ID: acc.ID, Name: acc.Name, Position: acc.Position}
		}
	}
	return view
}

// healthFrom derives the health answer from the status view.
func healthFrom(view StatusView) HealthView {
	h := HealthView{
		Phase:          view.State.Phase,
		Code:           view.State.Code,
		ProxyListening: view.Proxy != nil,
		ActiveAccount:  view.ActiveAccount != nil,
		AccountsUsable: view.Accounts[string(accounts.StatusReady)],
		Version:        view.Version,
	}
	h.OK = h.Phase == PhaseRunning && h.ProxyListening
	return h
}

// handleHealth answers 200 whenever the API itself answers, with "ok" saying
// whether the proxy is serving. With ?ready=1 the status code follows "ok":
// 503 while the proxy is not serving, for tools that only read the code.
func (s *dashboardServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	view, err := s.d.StatusView()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h := healthFrom(view)
	status := http.StatusOK
	if r.URL.Query().Get("ready") == "1" && !h.OK {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, h)
}
