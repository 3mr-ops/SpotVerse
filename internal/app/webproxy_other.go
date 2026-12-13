//go:build !darwin && !windows

package app

import "net/url"

const webProxyNote = "; sign-in pages still use the system proxy"

// webProxy leaves WebKitGTK's pages to the system's proxy.
var webProxy = func(*url.URL) {}
