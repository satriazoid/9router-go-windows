package chat

import (
	"strings"
	"time"
)

// Jarvis is a supervised fallback/round-robin hybrid strategy:
// - Every new turn the rotation pointer advances, so no member is pinned; the
//   turn is served by the next healthy member in the list.
// - Members whose provider has no usable connection (model-locked) are moved to
//   the end, so they are tried only after healthy members are exhausted.
// - Every non-final attempt gets a hard deadline. A model that does not answer
//   inside it is abandoned mid-attempt and the next member takes the turn (rotate).
// - The operator never has to hand-tune which provider is currently stable; the
//   runtime health state demotes unavailable models automatically.

const (
	// jarvisDefaultAttemptTimeoutMs bounds one non-final attempt when the
	// combo configures no firstTokenTimeoutMs. 30s is long enough for a slow
	// reasoning model to start streaming and short enough that a hung
	// connection does not consume the caller's whole budget.
	jarvisDefaultAttemptTimeoutMs = 30_000
)

// jarvisIntent reports whether a strategy string selects the Jarvis engine.
func jarvisIntent(strategy string) bool {
	return strings.EqualFold(strings.TrimSpace(strategy), "jarvis")
}

// jarvisRankModels orders combo members so healthy (available) models are tried
// first, and unavailable models are pushed to the end. The partition is stable:
// among healthy models the original relative order is preserved, and likewise
// for unavailable models. The rotation pointer already advanced this turn, so
// preserving the healthy order keeps the rotation moving instead of pinning one
// model permanently.
//
// Unavailable models (no active connection / model-locked) are moved after all
// healthy models, so they are naturally avoided without operator action.
func (h *ChatHandler) jarvisRankModels(models []string) []string {
	if len(models) < 2 || h.Repo == nil {
		return models
	}
	healthy := make([]string, 0, len(models))
	unhealthy := make([]string, 0, len(models))
	for _, m := range models {
		provider, mod, _ := strings.Cut(m, "/")
		if h.Repo.IsProviderAvailable(provider, mod) {
			healthy = append(healthy, m)
		} else {
			unhealthy = append(unhealthy, m)
		}
	}
	out := make([]string, 0, len(healthy)+len(unhealthy))
	out = append(out, healthy...)
	out = append(out, unhealthy...)
	return out
}

// jarvisAttemptTimeout resolves the deadline for one non-final attempt. The
// combo's own firstTokenTimeoutMs wins when set; otherwise Jarvis applies its
// own default so a hung member cannot hold the turn.
func (h *ChatHandler) jarvisAttemptTimeout(comboName string) time.Duration {
	if ms := h.comboFirstTokenTimeoutMs(comboName); ms > 0 {
		return time.Duration(ms) * time.Millisecond
	}
	return jarvisDefaultAttemptTimeoutMs * time.Millisecond
}
