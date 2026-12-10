package tag

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/validate"
)

// ErrUnknown MEANS ONE OF THE TAG IDS OF A REQUEST DOES NOT EXIST
var ErrUnknown = errors.New(constant.MsgTagUnknown)

var unknownRule = httpx.ErrorRule{Err: ErrUnknown, Status: http.StatusUnprocessableEntity, Code: constant.CodeValidationFailed, Message: constant.MsgTagUnknownClient}

// ContentRequest IS THE BODY OF THE TAGS ENDPOINT, THE LIST IS THE FULL SET THE CONTENT ENDS WITH, SO A LIST LEFT OUT IS AN ERROR AND NEVER MEANS "EMPTY IT"
type ContentRequest struct {
	TagIDs []int64 `json:"tag_ids"`
}

// Normalize HAS NOTHING TO CLEAN, IT EXISTS BECAUSE EVERY BODY OF A SAVE ENDPOINT HAS IT
func (req *ContentRequest) Normalize() {}

func (req ContentRequest) Validate() map[string]string {
	errs := map[string]string{}
	validate.IDs(errs, "tag_ids", req.TagIDs, contentMaxItems)
	return errs
}

// ContentResponse IS THE TAGS A CONTENT HAS, THE LIST IS [] WHEN EMPTY
type ContentResponse struct {
	Tags []Response `json:"tags"`
}

// Content REPLACES THE TAGS OF ONE KIND OF CONTENT, THE KIND GIVES THE QUERIES AND ITS OWN NOT FOUND ANSWER
type Content struct {
	Replace  func(ctx context.Context, id int64, tagIDs []int64) (int64, error)
	Exists   func(ctx context.Context, id int64) error
	List     func(ctx context.Context, id int64) ([]db.Tag, error)
	NotFound httpx.ErrorRule
}

// Update REPLACES THE TAGS OF A CONTENT, THE LIST IS THE FULL SET THE CONTENT ENDS WITH
func (c Content) Update(ctx context.Context, id int64, req ContentRequest) (ContentResponse, error) {
	// REPLACE THE SET IN ONE STATEMENT, SO A FAILURE LEAVES THE CONTENT AS IT WAS, THE STATEMENT ENDS BY READING THE CONTENT, SO A MISSING CONTENT IS KNOWN EVEN WHEN THE LIST ADDS NO ROW
	_, err := c.Replace(ctx, id, req.TagIDs)
	// A REFUSED ROW MEANS THE CONTENT OR ONE OF THE IDS DOES NOT EXIST, THE CONTENT DECIDES WHICH
	if dbx.IsForeignKeyViolation(err) {
		return ContentResponse{}, c.missing(ctx, id)
	}
	err = dbx.Found("replace content tags", err, c.NotFound.Err)
	if err != nil {
		return ContentResponse{}, err
	}

	// READ THE TAGS THE CONTENT HAS NOW
	tags, err := c.Current(ctx, id)
	if err != nil {
		return ContentResponse{}, err
	}
	return ContentResponse{Tags: tags}, nil
}

// Current READS THE TAGS A CONTENT HAS, THE LIST IS [] WHEN EMPTY, DETAIL RESPONSES SHOW IT TOO
func (c Content) Current(ctx context.Context, id int64) ([]Response, error) {
	tags, err := c.List(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list content tags: %w", err)
	}
	return dbx.MapAll(tags, ToResponse), nil
}

// missing RETURNS NotFound WHEN THE CONTENT DOES NOT EXIST, AND ErrUnknown WHEN IT IS ONE OF THE TAG IDS
func (c Content) missing(ctx context.Context, id int64) error {
	err := dbx.Found("get content for tags", c.Exists(ctx, id), c.NotFound.Err)
	if err != nil {
		return err
	}
	return ErrUnknown
}

// Handler SERVES THE TAGS ENDPOINT OF THE CONTENT, IT EXPECTS THE ID IN THE PATH
func (c Content) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.ServeUpdate[ContentRequest](w, r, constant.MsgTagsInvalid, c.Update, func(ContentRequest) []httpx.ErrorRule {
			return []httpx.ErrorRule{c.NotFound, unknownRule}
		})
	}
}
