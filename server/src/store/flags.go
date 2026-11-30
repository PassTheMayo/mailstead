package store

import (
	"strings"

	"github.com/emersion/go-imap/v2"
)

// FlagOperation is how a flag change applies to a message's flags
type FlagOperation int

const (
	FlagsSet FlagOperation = iota
	FlagsAdd
	FlagsRemove
)

// CanonicalFlag is the form a flag is stored in. Flags are case-insensitive: system flags keep their usual
// capitalization, and keywords are lowercased so the same keyword is never stored twice.
func CanonicalFlag(flag string) string {
	switch strings.ToLower(flag) {
	case strings.ToLower(string(imap.FlagSeen)):
		return string(imap.FlagSeen)
	case strings.ToLower(string(imap.FlagAnswered)):
		return string(imap.FlagAnswered)
	case strings.ToLower(string(imap.FlagFlagged)):
		return string(imap.FlagFlagged)
	case strings.ToLower(string(imap.FlagDeleted)):
		return string(imap.FlagDeleted)
	case strings.ToLower(string(imap.FlagDraft)):
		return string(imap.FlagDraft)
	default:
		return strings.ToLower(flag)
	}
}

// CanonicalFlags returns the canonical forms of flags without duplicates, leaving out \Recent, which cannot be stored
func CanonicalFlags(flags []string) []string {
	result := make([]string, 0, len(flags))
	seen := make(map[string]bool, len(flags))

	for _, flag := range flags {
		flag = CanonicalFlag(flag)

		if seen[flag] || flag == `\recent` || len(flag) < 1 {
			continue
		}

		seen[flag] = true
		result = append(result, flag)
	}

	return result
}

// HasFlag reports whether a message's flags include flag
func HasFlag(flags []string, flag string) bool {
	flag = CanonicalFlag(flag)

	for _, existing := range flags {
		if existing == flag {
			return true
		}
	}

	return false
}

// applyFlags returns the flags a message has after a change
func applyFlags(current []string, operation FlagOperation, flags []string) []string {
	switch operation {
	case FlagsSet:
		return CanonicalFlags(flags)
	case FlagsAdd:
		return CanonicalFlags(append(append([]string{}, current...), flags...))
	default:
		remove := make(map[string]bool, len(flags))

		for _, flag := range CanonicalFlags(flags) {
			remove[flag] = true
		}

		result := make([]string, 0, len(current))

		for _, flag := range current {
			if !remove[flag] {
				result = append(result, flag)
			}
		}

		return result
	}
}
