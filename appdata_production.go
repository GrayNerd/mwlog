//go:build production

package main

// appDataScopeName is the per-user data directory used by production builds.
// Production builds are compiled with the "production" build tag.
func appDataScopeName() string {
	return "mwlog"
}
