package gate

import "errors"

var (
	// ErrStaleSnapshot indicates a review comment targets a different path or outdated content digest.
	ErrStaleSnapshot = errors.New("gate: review comment targets a stale file snapshot")
	// ErrInvalidRange indicates a review comment carries an invalid line range.
	ErrInvalidRange = errors.New("gate: review comment has an invalid line range")
)

// FileSnapshot captures the exact reviewed version of a file at gate evaluation time.
type FileSnapshot struct {
	Path     string
	Digest   string
	Revision int
}

// ReviewComment represents a human annotation anchored to a specific file snapshot and line range.
type ReviewComment struct {
	Path               string
	BaseSnapshotDigest string
	StartLine          int
	EndLine            int
	Body               string
	Rationale          string
}

// ValidateComment rejects comments aimed at stale file snapshots or invalid line ranges.
func ValidateComment(current FileSnapshot, c ReviewComment) error {
	if c.Path != current.Path || c.BaseSnapshotDigest == "" || c.BaseSnapshotDigest != current.Digest {
		return ErrStaleSnapshot
	}
	if c.StartLine <= 0 || c.EndLine < c.StartLine {
		return ErrInvalidRange
	}
	return nil
}
