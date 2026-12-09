package song

import "github.com/nerinejaponica/api/internal/validate"

// RelationsRequest IS THE BODY OF THE RELATIONS ENDPOINT, EACH LIST IS THE FULL SET THE SONG ENDS WITH, SO A LIST LEFT OUT IS AN ERROR AND NEVER MEANS "EMPTY IT"
type RelationsRequest struct {
	ArtistIDs []int64 `json:"artist_ids"`
	SourceIDs []int64 `json:"source_ids"`
	TagIDs    []int64 `json:"tag_ids"`
}

// Normalize HAS NOTHING TO CLEAN, IT EXISTS BECAUSE EVERY BODY OF A SAVE ENDPOINT HAS IT
func (req *RelationsRequest) Normalize() {}

func (req RelationsRequest) Validate() map[string]string {
	errs := map[string]string{}
	validate.IDs(errs, "artist_ids", req.ArtistIDs, relationMaxItems)
	validate.IDs(errs, "source_ids", req.SourceIDs, relationMaxItems)
	validate.IDs(errs, "tag_ids", req.TagIDs, relationMaxItems)
	return errs
}
