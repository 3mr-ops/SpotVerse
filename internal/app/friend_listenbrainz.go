package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	friendListenHost       = "api.listenbrainz.org"
	friendListenUserAgent  = "SpotVerse-ListenTimes/1.0 (https://github.com/3mr-ops/SpotVerse)"
	friendListenCount      = 5
	friendListenBodyLimit  = 64 << 10
	friendListenLookback   = 7 * 24 * time.Hour
	friendListenCallPeriod = time.Second
)

var (
	errFriendListenUnavailable = errors.New("public listen times unavailable")
	errFriendListenUnknown     = errors.New("ListenBrainz user not found")
	errFriendListenWait        = errors.New("ListenBrainz request rate limited")
)

// By design only timing is read into the app. A provider title, identity,
// artwork URL, explicit status, profile text, or note is never presented.
type friendPublicListenPayload struct {
	Payload *struct {
		UserID  string `json:"user_id"`
		Listens []struct {
			At int64 `json:"listened_at"`
		} `json:"listens"`
	} `json:"payload"`
}

type friendListenClient struct {
	http *http.Client
	now  func() time.Time
	mu   sync.Mutex
	next time.Time
}

var publicFriendListenClient = newFriendListenClient(nil, time.Now)

func newFriendListenClient(transport http.RoundTripper, now func() time.Time) *friendListenClient {
	return &friendListenClient{
		http: &http.Client{
			Transport: transport,
			Timeout:   6 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		now: now,
	}
}

func validListenBrainzUsername(name string) bool {
	return name != "" && name != "." && name != ".." && name == strings.TrimSpace(name) &&
		len(name) <= 128 && utf8.ValidString(name) && !strings.ContainsFunc(name, func(r rune) bool {
		switch r {
		case ' ', '.', '-', '_', '\'':
			return false
		}
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
}

func friendListenProfileURL(name string) string {
	if !validListenBrainzUsername(name) {
		return ""
	}
	return (&url.URL{Scheme: "https", Host: "listenbrainz.org", Path: "/user/" + name + "/"}).String()
}

func (c *friendListenClient) holdUntil(until time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if until.After(c.next) {
		c.next = until
	}
}

func (c *friendListenClient) reserve(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Before(c.next) {
		return false
	}
	c.next = now.Add(friendListenCallPeriod)
	return true
}

func (c *friendListenClient) respectRate(resp *http.Response) {
	now := c.now()
	until := now
	if resp.StatusCode == http.StatusTooManyRequests || strings.TrimSpace(resp.Header.Get("X-RateLimit-Remaining")) == "0" {
		if seconds, err := strconv.ParseInt(strings.TrimSpace(resp.Header.Get("X-RateLimit-Reset-In")), 10, 32); err == nil && seconds > 0 {
			until = now.Add(time.Duration(seconds) * time.Second)
		} else {
			until = now.Add(time.Minute)
		}
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		retry := strings.TrimSpace(resp.Header.Get("Retry-After"))
		if n, err := strconv.ParseInt(retry, 10, 32); err == nil && n > 0 {
			t := now.Add(time.Duration(n) * time.Second)
			if t.After(until) {
				until = t
			}
		} else if t, err := http.ParseTime(retry); err == nil && t.After(until) {
			until = t
		}
	}
	c.holdUntil(until)
}

func (c *friendListenClient) recent(ctx context.Context, name string) ([]time.Time, error) {
	if !validListenBrainzUsername(name) {
		return nil, errFriendListenUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	now := c.now()
	if !c.reserve(now) {
		return nil, errFriendListenWait
	}
	since := now.Add(-friendListenLookback).Unix()
	q := url.Values{
		"count":  {strconv.Itoa(friendListenCount)},
		"min_ts": {strconv.FormatInt(since, 10)},
	}
	u := &url.URL{
		Scheme: "https", Host: friendListenHost, Path: "/1/user/" + name + "/listens", RawQuery: q.Encode(),
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, errFriendListenUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", friendListenUserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, errFriendListenUnavailable
	}
	defer resp.Body.Close()
	c.respectRate(resp)
	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil, errFriendListenUnknown
	case http.StatusTooManyRequests:
		return nil, errFriendListenWait
	case http.StatusOK:
	default:
		return nil, errFriendListenUnavailable
	}
	if resp.ContentLength > friendListenBodyLimit {
		return nil, errFriendListenUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, friendListenBodyLimit+1))
	if err != nil || len(raw) > friendListenBodyLimit || !utf8.Valid(raw) {
		return nil, errFriendListenUnavailable
	}
	var data friendPublicListenPayload
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if decoder.Decode(&data) != nil || decoder.Decode(new(any)) != io.EOF ||
		data.Payload == nil || data.Payload.UserID != name || data.Payload.Listens == nil ||
		len(data.Payload.Listens) > friendListenCount {
		return nil, errFriendListenUnavailable
	}
	stamps := make([]time.Time, 0, len(data.Payload.Listens))
	for _, record := range data.Payload.Listens {
		if record.At <= since || record.At > now.Unix() || record.At <= 0 {
			continue
		}
		stamps = append(stamps, time.Unix(record.At, 0))
	}
	slices.SortFunc(stamps, func(a, b time.Time) int { return b.Compare(a) })
	return stamps, nil
}
