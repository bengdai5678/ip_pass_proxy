// Package store defines the persisted domain model and the SQLite access layer.
package store

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

// NewID returns a random RFC 4122 version 4 UUID.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// User is an account that owns proxies and can sign in to the workspace.
type User struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Email              string     `json:"email"`
	PasswordHash       string     `json:"-"`
	Role               string     `json:"role"`
	Enabled            bool       `json:"enabled"`
	CreatedAt          time.Time  `json:"createdAt"`
	TrafficBytes       int64      `json:"trafficBytes"`
	ProxyCount         int        `json:"proxyCount"`
	InvitationID       string     `json:"invitationId"`
	InvitationName     string     `json:"invitationName"`
	InvitationValid    bool       `json:"invitationValid"`
	InvitationRequired bool       `json:"invitationRequired"`
	AccessEnabled      bool       `json:"accessEnabled"`
	AccessState        string     `json:"accessState"`
	AccessExpiresAt    *time.Time `json:"accessExpiresAt"`
	AccessPermanent    bool       `json:"accessPermanent"`
	ActivatedAt        *time.Time `json:"activatedAt"`
	RemainingSeconds   int64      `json:"remainingSeconds"`
	DisabledReason     string     `json:"disabledReason"`
}

// Proxy is one imported upstream proxy plus the endpoint credentials that
// clients use to reach it through this server.
type Proxy struct {
	ID               string     `json:"id"`
	UserID           string     `json:"userId"`
	Name             string     `json:"name"`
	Type             string     `json:"type"`
	Server           string     `json:"server"`
	Port             int        `json:"port"`
	Username         string     `json:"username"`
	Password         string     `json:"-"`
	Enabled          bool       `json:"enabled"`
	LocalPort        *int       `json:"localPort"`
	EndpointUsername string     `json:"endpointUsername"`
	EndpointPassword string     `json:"-"`
	Status           string     `json:"status"`
	LastError        string     `json:"lastError"`
	LastCheckedAt    *time.Time `json:"lastCheckedAt"`
	LatencyMs        int        `json:"latencyMs"`
	ExitIP           string     `json:"exitIp"`
	TrafficBytes     int64      `json:"trafficBytes"`
	CreatedAt        time.Time  `json:"createdAt"`
	EndpointMode     string     `json:"endpointMode"`
	PortAllocatedAt  *time.Time `json:"portAllocatedAt"`
	PortLastUsedAt   *time.Time `json:"portLastUsedAt"`
	PortReleasedAt   *time.Time `json:"portReleasedAt"`
	PortError        string     `json:"portError"`
	FixedPort        bool       `json:"fixedPort"`
	// UserName and UserEmail name the owner of the record. They are filled
	// in by the workspace, where the admin sees who owns what.
	UserName  string `json:"userName,omitempty"`
	UserEmail string `json:"userEmail,omitempty"`
}

// Invitation is an activation code that grants access time to a user.
type Invitation struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Code      string     `json:"-"`
	Enabled   bool       `json:"enabled"`
	Duration  int        `json:"durationSeconds"`
	Permanent bool       `json:"permanent"`
	Used      bool       `json:"used"`
	UsedBy    string     `json:"usedBy"`
	UsedAt    *time.Time `json:"usedAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

// Bridge is an upstream relay node used to reach the imported proxies.
type Bridge struct {
	ID            string     `json:"id"`
	UserID        string     `json:"userId"`
	SourceID      string     `json:"sourceId"`
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	Server        string     `json:"server"`
	Port          int        `json:"port"`
	Username      string     `json:"username"`
	Password      string     `json:"-"`
	Enabled       bool       `json:"enabled"`
	Health        string     `json:"health"`
	LatencyMs     int        `json:"latencyMs"`
	ExitIP        string     `json:"exitIp"`
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	LastError     string     `json:"lastError"`
	// Supported reports whether the workspace can dial this node. A node of
	// a protocol the forwarder does not speak is kept in the list, but it is
	// shown as unsupported instead of as a working relay.
	Supported bool      `json:"supported"`
	CreatedAt time.Time `json:"createdAt"`
	// Subscriptions lists the subscription sources this node came from.
	//
	// The array is filled in by the API layer, because the relation is not
	// stored next to the node itself. A node that was added by hand has an
	// empty array, never a missing one.
	Subscriptions []BridgeSubscription `json:"subscriptions"`
	// SubscriptionIDs holds the identifiers of the same sources.
	SubscriptionIDs []string `json:"subscriptionIds"`
}

// BridgeSubscription names a subscription source of a relay node.
//
// The address of the source is masked, so that the key of the subscription
// never reaches the workspace.
type BridgeSubscription struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	URLDisplay string `json:"urlDisplay"`
}

// ServerNode is a deployed backend node that carries its own proxy set.
type ServerNode struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	IPv4              string     `json:"ipv4"`
	IPv6              string     `json:"ipv6"`
	Hostname          string     `json:"hostname"`
	Port              int        `json:"port"`
	ListenHost        string     `json:"listenHost"`
	EndpointUsername  string     `json:"endpointUsername"`
	EndpointPassword  string     `json:"-"`
	Enabled           bool       `json:"enabled"`
	Running           bool       `json:"running"`
	SubscriptionPath  string     `json:"subscriptionPath"`
	SubscriptionURL   string     `json:"subscriptionUrl"`
	Family            string     `json:"family"`
	SSEnabled         bool       `json:"ssEnabled"`
	SSPort            int        `json:"ssPort"`
	SSMethod          string     `json:"ssMethod"`
	SSPassword        string     `json:"ssPassword"`
	SSUDP             bool       `json:"ssUdp"`
	Status            string     `json:"status"`
	LastError         string     `json:"lastError"`
	PortError         string     `json:"portError"`
	ActiveConnections int64      `json:"activeConnections"`
	CreatedAt         time.Time  `json:"createdAt"`
	LastSeenAt        *time.Time `json:"lastSeenAt"`
}

// Subscription groups bridges imported from a remote provider.
type Subscription struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// NodeCount is the number of relay nodes that came from this source.
	NodeCount int `json:"nodeCount"`
	// URLDisplay is the address with the secret parts masked, so that the
	// list can be shown without leaking the subscription key.
	URLDisplay string `json:"urlDisplay"`
	// Kind tells a subscription that was imported from a URL from one that
	// was imported from a pasted configuration.
	Kind string `json:"kind"`
	// Nodes lists the relay nodes that came from this source.
	//
	// The array is filled in by the API layer, because the relation is not
	// stored next to the subscription itself. A source without nodes has an
	// empty array, never a missing one.
	Nodes []SubscriptionNode `json:"nodes"`
	// NodeIDs holds the identifiers of the same nodes.
	NodeIDs []string `json:"nodeIds"`
}

// SubscriptionNode names a relay node that belongs to a subscription.
type SubscriptionNode struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Server string `json:"server"`
	Port   int    `json:"port"`
}

// MaskSubscriptionURL hides the secret part of a subscription address.
//
// The host and the path stay readable, so that the list can still show
// which provider a subscription came from, while the token does not.
func MaskSubscriptionURL(raw string) string {
	if raw == "" {
		return ""
	}
	if idx := strings.Index(raw, "@"); idx > 0 {
		// "user:token@host" keeps the host and hides the token.
		rest := raw[idx+1:]
		if slash := strings.Index(rest, "/"); slash >= 0 {
			return rest[:slash+1] + "••••"
		}
		return rest + "/••••"
	}
	if slash := strings.Index(raw, "/"); slash >= 0 && slash < len(raw)-1 {
		head := raw[:slash+1]
		tail := raw[slash+1:]
		if len(tail) <= 4 {
			return head + "••••"
		}
		return head + tail[:2] + "••••"
	}
	return raw
}

// Settings holds the global, administrator-managed configuration.
type Settings struct {
	PublicHost string `json:"publicHost"`
	SharedPort int    `json:"sharedPort"`
	// SharedPortConfigured reports whether the workspace ever saved the
	// shared proxy port. Without it the default from the configuration
	// would overwrite an explicit choice on every restart, and a value that
	// was configured but never saved could not be told apart from the
	// built-in default.
	SharedPortConfigured       bool     `json:"sharedPortConfigured"`
	ProxyListenHost            string   `json:"proxyListenHost"`
	DefaultBridgeID            string   `json:"defaultBridgeId"`
	RelayMode                  string   `json:"relayMode"`
	RelayCandidateIDs          []string `json:"relayCandidateIds"`
	IndividualPortIdleMinutes  int      `json:"individualPortIdleMinutes"`
	IndividualPortLimitPerUser int      `json:"individualPortLimitPerUser"`
	IndividualPortTotalLimit   int      `json:"individualPortTotalLimit"`
	IndividualPortExcludedList string   `json:"individualPortExcludedRanges"`
	RegistrationEnabled        bool     `json:"registrationEnabled"`
	// RegistrationConfigured reports whether the workspace ever saved a
	// registration switch. Without it the default from the configuration
	// would overwrite an explicit choice on every restart.
	RegistrationConfigured  bool   `json:"registrationConfigured"`
	InvitationRequired      bool   `json:"invitationRequired"`
	ActivationRequired      bool   `json:"activationRequired"`
	CoreEnabled             bool   `json:"coreEnabled"`
	CorePort                int    `json:"corePort"`
	RelayCheckIntervalSec   int    `json:"relayCheckIntervalSec"`
	RelaySwitchThresholdPct int    `json:"relaySwitchThresholdPercent"`
	RelayFailureThreshold   int    `json:"relayFailureThreshold"`
	RelayMinHoldSec         int    `json:"relayMinHoldSec"`
	CheckURL                string `json:"checkUrl"`
	CorePath                string `json:"corePath"`
}

// Session is a logged-in browser session.
type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	CreatedAt time.Time
}
