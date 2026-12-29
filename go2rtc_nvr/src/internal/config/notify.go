package config

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Notify describes the messages sent to a topic of ntfy when motion starts.
type Notify struct {
	Enabled bool     `json:"enabled"`
	URL     string   `json:"url"`             // server and topic, e.g. https://ntfy.sh/my-topic
	Token   string   `json:"token,omitempty"` // access token, or "user:password"
	Pause   int      `json:"pause_minutes"`   // between two messages about one camera
	Muted   []string `json:"muted,omitempty"` // cameras without messages
	Only    []string `json:"only,omitempty"`  // things that a message is sent for, see vision; none = every motion
	Link    string   `json:"link,omitempty"`  // address of this NVR, opened by a tap
	Lang    string   `json:"lang,omitempty"`
}

const (
	defaultNotifyPause = 5
	maxNotifyPause     = 24 * 60
)

// Notify returns the current settings of the messages.
func (c *Config) Notify() Notify {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.Notify.clone()
}

func (n Notify) clone() Notify {
	n.Muted, n.Only = slices.Clone(n.Muted), slices.Clone(n.Only)
	return n
}

// Validate cleans the values and reports what cannot work.
func (n *Notify) Validate() error {
	n.URL, n.Token, n.Link = strings.TrimSpace(n.URL), strings.TrimSpace(n.Token), strings.TrimSpace(n.Link)
	n.Pause = min(max(n.Pause, 0), maxNotifyPause)
	n.Only = slices.DeleteFunc(n.Only, func(s string) bool { return s != "person" && s != "animal" && s != "vehicle" })
	if n.URL == "" && !n.Enabled {
		return nil
	}
	u, err := url.Parse(n.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.Trim(u.Path, "/") == "" || u.User != nil || u.RawQuery != "" {
		// The address is not repeated here: whoever knows it can read the messages.
		return fmt.Errorf("the topic must look like https://ntfy.sh/my-topic: %w", ErrInvalid)
	}
	n.URL = strings.TrimRight(n.URL, "/")
	if n.Link != "" {
		if u, err := url.Parse(n.Link); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("the address of the NVR must start with http:// or https://: %w", ErrInvalid)
		}
	}
	if strings.ContainsAny(n.Token+n.Link, "\r\n") {
		return ErrInvalid
	}
	return nil
}
