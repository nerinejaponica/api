package literature_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
)

func TestGetByID_ReturnsTheTagsOfTheLiterature(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{ID: 4, Slug: "draft", Status: "draft"}, nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(4)).Return([]db.Tag{{ID: 5, Slug: "novel", Name: "Novel"}, {ID: 6, Slug: "poem", Name: "Poem"}}, nil)

	got, err := svc.GetByID(context.Background(), 4)

	if err != nil || len(got.Tags) != 2 || got.Tags[0].Slug != "novel" || got.Tags[1].Name != "Poem" {
		t.Errorf("got %+v, err %v, want the two tags that were read", got.Tags, err)
	}
}

func TestGetPublishedBySlug_ReturnsTheTagsOfTheLiterature(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{ID: 1, Slug: "ningen-shikkaku", Status: "published"}, nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(1)).Return([]db.Tag{{ID: 5, Slug: "novel", Name: "Novel"}}, nil)

	got, err := svc.GetPublishedBySlug(context.Background(), "ningen-shikkaku")

	if err != nil || len(got.Tags) != 1 || got.Tags[0].ID != 5 {
		t.Errorf("got %+v, err %v, want the tag that was read", got.Tags, err)
	}
}

func TestGetByID_NoTagsIsAnEmptyListNotNull(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{ID: 4, Status: "draft"}, nil)

	got, err := svc.GetByID(context.Background(), 4)

	raw, _ := json.Marshal(got)
	var body map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &body) != nil || string(body["tags"]) != "[]" {
		t.Errorf("tags = %s, err %v, want []", body["tags"], err)
	}
}

func TestGetByID_TagsErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{ID: 4}, nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(4)).Return(nil, dbErr)

	_, err := svc.GetByID(context.Background(), 4)

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap the database error", err)
	}
}

func TestUpdate_ReturnsTheTagsTheLiteratureHas(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(7)).Return([]db.Tag{{ID: 5, Slug: "novel", Name: "Novel"}}, nil)

	got, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil || len(got.Tags) != 1 || got.Tags[0].Slug != "novel" {
		t.Errorf("got %+v, err %v, want the tag the literature already has", got.Tags, err)
	}
}

func TestCreate_NewLiteratureHasEmptyTagsAndReadsNone(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	got, err := svc.Create(context.Background(), validRequest())

	if err != nil || got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("tags = %#v, err %v, want an empty non-nil list", got.Tags, err)
	}
}

func TestHandlerDetail_ShowsTagsInTheBody(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{ID: 1, Slug: "ningen-shikkaku", Status: "published"}, nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(1)).Return([]db.Tag{{ID: 5, Slug: "novel", Name: "Novel"}}, nil)

	rec := get(h, "/ningen-shikkaku")

	var body struct {
		Tags []struct {
			ID   int64  `json:"id"`
			Slug string `json:"slug"`
			Name string `json:"name"`
		} `json:"tags"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body.Tags) != 1 || body.Tags[0].Slug != "novel" {
		t.Errorf("status = %d, body = %s, want 200 with the tag novel", rec.Code, rec.Body.String())
	}
}

func TestHandlerDetail_TagsErrorIsInternalServerError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{ID: 1, Status: "published"}, nil)
	querier.EXPECT().ListLiteratureTags(gomock.Any(), int64(1)).Return(nil, errors.New("connection lost"))

	rec := get(h, "/ningen-shikkaku")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
