package library

import (
	"path/filepath"
	"testing"
)

func TestExtractMetadataReadsOpusTags(t *testing.T) {
	track := ExtractMetadata(filepath.Join("testdata", "tagged.opus"))
	if track.Title != "Opus Test" || track.Artist != "GoPlayer" || track.Album != "Fixtures" {
		t.Fatalf("metadata = %q/%q/%q, want Opus Test/GoPlayer/Fixtures",
			track.Title, track.Artist, track.Album)
	}
}
