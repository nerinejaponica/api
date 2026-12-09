package tag_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/literature"
	"github.com/nerinejaponica/api/internal/tag"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

const validContentBody = `{"tag_ids":[5,6]}`

func newContent(t *testing.T) (tag.Content, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return literature.NewService(querier).Tags, querier
}

func TestContentRequestValidate_EmptyListIsValid(t *testing.T) {
	errs := tag.ContentRequest{TagIDs: []int64{}}.Validate()

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none because an empty list clears the tags", errs)
	}
}

func TestContentRequestValidate_ListLeftOutIsRequired(t *testing.T) {
	errs := tag.ContentRequest{}.Validate()

	if errs["tag_ids"] != constant.MsgFieldRequired {
		t.Errorf("errs = %v, want tag_ids required", errs)
	}
}

func TestContentRequestValidate_RepeatedAndInvalidIDsAreRefused(t *testing.T) {
	repeated := tag.ContentRequest{TagIDs: []int64{1, 1}}.Validate()
	invalid := tag.ContentRequest{TagIDs: []int64{0}}.Validate()
	tooMany := tag.ContentRequest{TagIDs: make([]int64, 51)}.Validate()

	if repeated["tag_ids"] != constant.MsgIDDuplicate || invalid["tag_ids"] != constant.MsgIDInvalid || tooMany["tag_ids"] == "" {
		t.Errorf("repeated = %v, invalid = %v, tooMany = %v, want one error each", repeated, invalid, tooMany)
	}
}

func TestContentUpdate_SendsTheListAndReturnsTheTagsAfterTheChange(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), db.ReplaceLiteratureTagsParams{LiteratureID: 7, TagIds: []int64{5, 6}}).Return(int64(7), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(7)).Return([]db.Tag{{ID: 5, Slug: "sedih", Name: "Sedih"}}, nil)

	got, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{5, 6}})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Tags) != 1 || got.Tags[0].Slug != "sedih" {
		t.Errorf("got %+v, want the tag that was read", got)
	}
}

func TestContentUpdate_NoTagsIsEmptyListNotNull(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(7)).Return(nil, nil)

	got, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{}})

	if err != nil || got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("got %+v, err = %v, want an empty non-nil list", got, err)
	}
}

func TestContentUpdate_MissingContentWithNoRowToWriteIsNotFound(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), pgx.ErrNoRows)

	_, err := c.Update(context.Background(), 999999, tag.ContentRequest{TagIDs: []int64{}})

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want literature.ErrNotFound", err)
	}
}

func TestContentUpdate_UnknownTagWithExistingContentIsUnknown(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7}, nil)

	_, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{999999}})

	if !errors.Is(err, tag.ErrUnknown) {
		t.Errorf("err = %v, want tag.ErrUnknown", err)
	}
}

func TestContentUpdate_UnknownTagWithMissingContentIsNotFound(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{}, pgx.ErrNoRows)

	_, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{999999}})

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want literature.ErrNotFound", err)
	}
}

func TestContentUpdate_DatabaseErrorWhileCheckingTheContentIsWrapped(t *testing.T) {
	c, querier := newContent(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{}, boom)

	_, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{1}})

	if !errors.Is(err, boom) || errors.Is(err, tag.ErrUnknown) || errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want the database error and no known error", err)
	}
}

func TestContentUpdate_DatabaseErrorOnReplaceIsWrapped(t *testing.T) {
	c, querier := newContent(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), boom)

	_, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{1}})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestContentUpdate_DatabaseErrorWhileReadingTagsIsWrapped(t *testing.T) {
	c, querier := newContent(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(7)).Return(nil, boom)

	_, err := c.Update(context.Background(), 7, tag.ContentRequest{TagIDs: []int64{1}})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestContentHandler_ReturnsTheTagsAfterTheChange(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(5), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(5)).Return([]db.Tag{{ID: 5, Slug: "sedih", Name: "Sedih"}}, nil)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/5", validContentBody)

	got := fixture.Decode[tag.ContentResponse](t, rec)
	if rec.Code != http.StatusOK || len(got.Tags) != 1 || got.Tags[0].Name != "Sedih" {
		t.Errorf("status = %d, got = %+v, want 200 with the tag", rec.Code, got)
	}
}

func TestContentHandler_EmptyListAnswersEmptyArray(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(5), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(5)).Return(nil, nil)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/5", `{"tag_ids":[]}`)

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"tags":[]}` {
		t.Errorf("status = %d, body = %s, want 200 with an empty list", rec.Code, rec.Body.String())
	}
}

func TestContentHandler_ListLeftOutIsUnprocessable(t *testing.T) {
	c, _ := newContent(t)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/5", `{}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Details["tag_ids"] != constant.MsgFieldRequired {
		t.Errorf("status = %d, error = %+v, want 422 with tag_ids required", rec.Code, body.Error)
	}
}

func TestContentHandler_UnknownFieldIsBadRequest(t *testing.T) {
	c, _ := newContent(t)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/5", `{"tag_ids":[],"status":"published"}`)

	if rec.Code != http.StatusBadRequest || fixture.DecodeError(t, rec).Error.Code != constant.CodeInvalidJSON {
		t.Errorf("status = %d, body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestContentHandler_MissingContentIsNotFound(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), pgx.ErrNoRows)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/999999", `{"tag_ids":[]}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusNotFound || body.Error.Code != constant.CodeNotFound || body.Error.Message != constant.MsgLiteratureNotFound {
		t.Errorf("status = %d, error = %+v, want 404 with the literature message", rec.Code, body.Error)
	}
}

func TestContentHandler_UnknownTagIsUnprocessable(t *testing.T) {
	c, querier := newContent(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(5)).Return(db.Literature{ID: 5}, nil)

	rec := fixture.Send(chiWithID(c), http.MethodPut, "/5", `{"tag_ids":[999999]}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Code != constant.CodeValidationFailed || body.Error.Message != constant.MsgTagUnknownClient {
		t.Errorf("status = %d, error = %+v, want 422 validation_failed with the unknown tag message", rec.Code, body.Error)
	}
}
