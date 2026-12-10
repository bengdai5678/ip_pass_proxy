// Package relay builds the chain that carries a connection to the upstream
// proxy.
//
// The workspace offers three relay modes:
//
//	direct  the connection reaches the upstream proxy directly
//	manual  the connection reaches the upstream proxy through the fixed
//	        relay node that the administrator chose
//	auto    the connection reaches the upstream proxy through the first
//	        healthy candidate of the preferred list
//
// A chain is two hops: the relay node is the first hop and the upstream
// proxy the second. The relay node itself is an upstream proxy, so the
// handshake with the upstream proxy simply runs over the connection that the
// relay node opened.
package relay

import (
	"context"
	"fmt"
	"strings"
	"time"

	"unicornproxy/internal/core"
	"unicornproxy/internal/store"
)

// Mode names the relay strategy.
type Mode = string

// The relay modes the workspace offers.
const (
	ModeDirect = "direct"
	ModeManual = "manual"
	ModeAuto   = "auto"
)

// Chain describes how a connection reaches the upstream proxy.
type Chain = core.Chain

// Resolver decides which relay node carries a connection.
type Resolver struct {
	store *store.Store
	// timeout bounds the handshake with the relay node.
	timeout time.Duration
}

// New builds a resolver that reads the relay settings from the store.
func New(st *store.Store, timeout time.Duration) *Resolver {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Resolver{store: st, timeout: timeout}
}

// Route returns the chain that a new connection has to take.
//
// The existing connections keep the node they were built with, so this is
// only asked for a connection that is being opened.
func (r *Resolver) Route(ctx context.Context) (*Chain, error) {
	settings, err := r.store.GetSettings()
	if err != nil {
		return nil, err
	}
	mode := strings.ToLower(settings.RelayMode)
	if mode == ModeDirect || mode == "" {
		return &Chain{}, nil
	}

	if mode == ModeManual {
		// A fixed node that was never chosen, or that is gone, means that no
		// relay node is configured. The connection then goes directly to the
		// upstream proxy, which is what the workspace did before a node was
		// picked.
		if settings.DefaultBridgeID == "" {
			return &Chain{}, nil
		}
		bridge, err := r.store.GetBridge(settings.DefaultBridgeID)
		if err != nil {
			return nil, err
		}
		if bridge == nil || !bridge.Enabled || !bridge.Supported {
			return &Chain{}, nil
		}
		return &Chain{Bridge: bridge}, nil
	}

	// The auto mode picks the first candidate that is enabled and healthy.
	bridges, err := r.store.ListBridges("", true)
	if err != nil {
		return nil, err
	}
	candidates := settings.RelayCandidateIDs
	if len(candidates) == 0 {
		// Without a candidate list the auto mode has nothing to choose
		// from, so the connection goes directly to the upstream proxy.
		return &Chain{}, nil
	}
	byID := map[string]*store.Bridge{}
	for _, bridge := range bridges {
		byID[bridge.ID] = bridge
	}
	for _, id := range candidates {
		bridge, ok := byID[id]
		if !ok || !bridge.Enabled || !bridge.Supported {
			continue
		}
		if bridge.Health != "healthy" {
			continue
		}
		return &Chain{Bridge: bridge}, nil
	}
	return nil, fmt.Errorf("没有可用的优选候选节点。")
}
