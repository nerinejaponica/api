package song_test

import (
	"testing"

	"github.com/nerinejaponica/api/internal/song"
)

func TestRelationsRequestValidate_EmptyListsAreValid(t *testing.T) {
	req := song.RelationsRequest{ArtistIDs: []int64{}, SourceIDs: []int64{}, TagIDs: []int64{}}

	errs := req.Validate()

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none because empty lists clear the relations", errs)
	}
}

func TestRelationsRequestValidate_ListLeftOutIsRequired(t *testing.T) {
	req := song.RelationsRequest{ArtistIDs: []int64{1}, TagIDs: []int64{}}

	errs := req.Validate()

	if len(errs) != 1 || errs["source_ids"] == "" {
		t.Errorf("errs = %v, want only source_ids", errs)
	}
}

func TestRelationsRequestValidate_EachListIsCheckedUnderItsOwnField(t *testing.T) {
	req := song.RelationsRequest{ArtistIDs: []int64{0}, SourceIDs: []int64{2, 2}, TagIDs: make([]int64, 51)}

	errs := req.Validate()

	for _, field := range []string{"artist_ids", "source_ids", "tag_ids"} {
		if errs[field] == "" {
			t.Errorf("errs = %v, want an error for %s", errs, field)
		}
	}
}
