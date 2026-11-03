// Package server implements the secure static file server. It binds to
// 127.0.0.1 only, serves GET/HEAD, and defends against path traversal and
// symlink escapes.
package server
