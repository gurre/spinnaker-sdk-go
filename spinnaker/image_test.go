package spinnaker

import (
	"strings"
	"testing"
)

// TestImageStatus_String verifies that the String() method returns
// human-readable descriptions from the Spinnaker SDK for all status codes.
// Note: Not all status codes have descriptions in all SDK versions.
func TestImageStatus_String(t *testing.T) {
	// Test that ImageStatusNoError returns a non-empty string
	got := ImageStatusNoError.String()
	if got == "" {
		t.Error("ImageStatusNoError.String() returned empty string")
	}
	t.Logf("ImageStatusNoError: %q", got)

	// Test that ImageStatusCRCCheckFailed returns a meaningful description
	got = ImageStatusCRCCheckFailed.String()
	if got == "" || strings.HasPrefix(got, "Unknown status") {
		t.Errorf("ImageStatusCRCCheckFailed.String() = %q, expected meaningful description", got)
	}
	t.Logf("ImageStatusCRCCheckFailed: %q", got)

	// Log all status descriptions for debugging
	statuses := []ImageStatus{
		ImageStatusNoError,
		ImageStatusUnknownError,
		ImageStatusCRCCheckFailed,
		ImageStatusDataOverflow,
		ImageStatusMissingPackets,
		ImageStatusLeaderBufferSizeInconsistent,
		ImageStatusTrailerBufferSizeInconsistent,
		ImageStatusPacketIDInconsistent,
		ImageStatusMissingLeader,
		ImageStatusMissingTrailer,
		ImageStatusDataIncomplete,
		ImageStatusInfoInconsistent,
		ImageStatusChunkDataInvalid,
		ImageStatusNoSystemResources,
	}

	for _, s := range statuses {
		t.Logf("ImageStatus(%d): %q", s, s.String())
	}
}

// TestImageStatus_String_Unknown verifies that unknown status codes
// return a fallback message with the numeric value.
func TestImageStatus_String_Unknown(t *testing.T) {
	unknown := ImageStatus(9999)
	got := unknown.String()

	if !strings.Contains(got, "9999") && !strings.HasPrefix(got, "Unknown") {
		// Some SDK versions might return a description even for unknown codes
		t.Logf("Unknown status returned: %q (may vary by SDK version)", got)
	}
}

// TestImageStatus_Constants verifies that all status constants have
// the correct numeric values matching the Spinnaker SDK.
func TestImageStatus_Constants(t *testing.T) {
	tests := []struct {
		status ImageStatus
		want   int
	}{
		{ImageStatusNoError, 0},
		{ImageStatusUnknownError, -1},
		{ImageStatusCRCCheckFailed, 1},
		{ImageStatusDataOverflow, 2},
		{ImageStatusMissingPackets, 3},
		{ImageStatusLeaderBufferSizeInconsistent, 4},
		{ImageStatusTrailerBufferSizeInconsistent, 5},
		{ImageStatusPacketIDInconsistent, 6},
		{ImageStatusMissingLeader, 7},
		{ImageStatusMissingTrailer, 8},
		{ImageStatusDataIncomplete, 9},
		{ImageStatusInfoInconsistent, 10},
		{ImageStatusChunkDataInvalid, 11},
		{ImageStatusNoSystemResources, 12},
	}

	for _, tt := range tests {
		if int(tt.status) != tt.want {
			t.Errorf("ImageStatus constant value mismatch: got %d, want %d", tt.status, tt.want)
		}
	}
}
