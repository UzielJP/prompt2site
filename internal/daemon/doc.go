// Package daemon implements the long-lived process that keeps published
// sites alive: a local HTTP API bound to 127.0.0.1 with a random token,
// site lifecycle and clean shutdown of child process trees.
package daemon
