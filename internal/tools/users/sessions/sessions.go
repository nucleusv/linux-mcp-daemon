// Package sessions reports the login sessions registered with systemd-logind.
package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

const login1 = "org.freedesktop.login1"

type sessionRef struct {
	ID   string
	UID  uint32
	User string
	Seat string
	Path dbus.ObjectPath
}

type session struct {
	ID               string     `json:"id"`
	UID              uint32     `json:"uid"`
	User             string     `json:"user"`
	Seat             string     `json:"seat,omitempty"`
	TTY              string     `json:"tty,omitempty"`
	State            string     `json:"state,omitempty"`
	LoginAt          *time.Time `json:"login_at,omitempty"`
	Remote           *bool      `json:"remote,omitempty"`
	RemoteHost       string     `json:"remote_host,omitempty"`
	Service          string     `json:"service,omitempty"`
	DetailsAvailable bool       `json:"details_available"`
}

func List(_ []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return "", fmt.Errorf("connect to the system D-Bus for login sessions: %w", err)
	}
	defer conn.Close()
	var refs []sessionRef
	err = conn.Object(login1, "/org/freedesktop/login1").CallWithContext(ctx, login1+".Manager.ListSessions", 0).Store(&refs)
	if err != nil {
		return "", fmt.Errorf("list sessions through systemd-logind: %w", err)
	}
	result := make([]session, 0, len(refs))
	for _, ref := range refs {
		row := session{ID: ref.ID, UID: ref.UID, User: ref.User, Seat: ref.Seat}
		if ctx.Err() == nil {
			var attrs map[string]dbus.Variant
			err := conn.Object(login1, ref.Path).CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, login1+".Session").Store(&attrs)
			if err == nil {
				row.loadDetails(attrs)
			}
		}
		result = append(result, row)
	}
	data, err := json.Marshal(result)
	return string(data), err
}

func (row *session) loadDetails(attrs map[string]dbus.Variant) {
	row.DetailsAvailable = true
	row.TTY, _ = attrs["TTY"].Value().(string)
	row.State, _ = attrs["State"].Value().(string)
	row.Service, _ = attrs["Service"].Value().(string)
	row.RemoteHost, _ = attrs["RemoteHost"].Value().(string)
	if remote, ok := attrs["Remote"].Value().(bool); ok {
		row.Remote = &remote
	}
	if microseconds, ok := attrs["Timestamp"].Value().(uint64); ok && microseconds > 0 && microseconds <= 1<<63-1 {
		stamp := time.UnixMicro(int64(microseconds)).UTC()
		row.LoginAt = &stamp
	}
}
