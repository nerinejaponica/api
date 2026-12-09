package literature_test

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/tag"
	"github.com/nerinejaponica/api/test/fixture"
)

func TestHandlerUpdateTags_ReturnsTheTagsAfterTheChange(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), db.ReplaceLiteratureTagsParams{LiteratureID: 5, TagIds: []int64{5, 6}}).Return(int64(5), nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(5)).Return([]db.Tag{{ID: 5, Slug: "sedih", Name: "Sedih"}}, nil)

	rec := fixture.Send(h, http.MethodPut, "/5/tags", `{"tag_ids":[5,6]}`)

	got := fixture.Decode[tag.ContentResponse](t, rec)
	if rec.Code != http.StatusOK || len(got.Tags) != 1 || got.Tags[0].Slug != "sedih" {
		t.Errorf("status = %d, got = %+v, want 200 with the tag", rec.Code, got)
	}
}

func TestHandlerUpdateTags_MissingParentIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPut, "/999999/tags", `{"tag_ids":[]}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusNotFound || body.Error.Message != constant.MsgLiteratureNotFound {
		t.Errorf("status = %d, error = %+v, want 404 with the literature message", rec.Code, body.Error)
	}
}

func TestHandlerUpdateTags_UnknownTagWithExistingParentIsUnprocessable(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(5)).Return(db.Literature{ID: 5}, nil)

	rec := fixture.Send(h, http.MethodPut, "/5/tags", `{"tag_ids":[999999]}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Message != constant.MsgTagUnknownClient {
		t.Errorf("status = %d, body = %s, want 422 with the unknown tag message", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdateTags_UnknownTagWithMissingParentIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceLiteratureTags(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(5)).Return(db.Literature{}, pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPut, "/5/tags", `{"tag_ids":[999999]}`)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, body = %s, want 404", rec.Code, rec.Body.String())
	}
}
