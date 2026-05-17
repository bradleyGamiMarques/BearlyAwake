// Package required exposes Env, a required-env-var reader with TrimSpace
// and a per-variable error. Centralizes the read-at-cold-start contract
// that every Lambda's options package needs.
package required
