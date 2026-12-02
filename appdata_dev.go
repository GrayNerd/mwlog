//go:build !production

package main

// appDataScopeName is the per-user data directory used by development builds.
// `wails3 build` and `wails3 dev` compile without the "production" build tag.
func appDataScopeName() string {
	return "mwlog-dev"
}
