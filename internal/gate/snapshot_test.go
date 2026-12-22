package gate

import (
	"errors"
	"testing"
)

func TestValidateComment(t *testing.T) {
	current := FileSnapshot{
		Path:     "internal/acp/client.go",
		Digest:   "sha256:abc123",
		Revision: 3,
	}

	tests := []struct {
		name    string
		comment ReviewComment
		wantErr error
	}{
		{
			name: "valid single line comment",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          12,
				EndLine:            12,
				Body:               "Handle EOF cleanly on unix socket disconnect.",
				Rationale:          "Avoids dangling session state.",
			},
			wantErr: nil,
		},
		{
			name: "valid multi line range comment",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          10,
				EndLine:            24,
				Body:               "Extract timeout handling into helper.",
			},
			wantErr: nil,
		},
		{
			name: "stale snapshot digest",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:old999",
				StartLine:          1,
				EndLine:            5,
				Body:               "Outdated comment.",
			},
			wantErr: ErrStaleSnapshot,
		},
		{
			name: "empty snapshot digest",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "",
				StartLine:          1,
				EndLine:            1,
				Body:               "Missing digest.",
			},
			wantErr: ErrStaleSnapshot,
		},
		{
			name: "mismatched file path",
			comment: ReviewComment{
				Path:               "internal/other/file.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          1,
				EndLine:            2,
				Body:               "Wrong file.",
			},
			wantErr: ErrStaleSnapshot,
		},
		{
			name: "invalid zero start line",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          0,
				EndLine:            3,
				Body:               "Zero start.",
			},
			wantErr: ErrInvalidRange,
		},
		{
			name: "invalid negative start line",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          -2,
				EndLine:            3,
				Body:               "Negative start.",
			},
			wantErr: ErrInvalidRange,
		},
		{
			name: "invalid reversed range",
			comment: ReviewComment{
				Path:               "internal/acp/client.go",
				BaseSnapshotDigest: "sha256:abc123",
				StartLine:          20,
				EndLine:            15,
				Body:               "End before start.",
			},
			wantErr: ErrInvalidRange,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateComment(current, tc.comment)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateComment() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
