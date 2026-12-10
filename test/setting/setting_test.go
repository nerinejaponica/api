package setting_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/setting"
	"github.com/nerinejaponica/api/test/mock"
)

func newService(t *testing.T) (setting.Service, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return setting.NewService(querier), querier
}

func TestSaveRequestNormalize_TrimsValues(t *testing.T) {
	req := setting.SaveRequest{Settings: map[string]string{"site_title": "  Nerine  "}}

	req.Normalize()

	if req.Settings["site_title"] != "Nerine" {
		t.Errorf("value = %q, want trimmed", req.Settings["site_title"])
	}
}

func TestSaveRequestValidate_ValidRequestHasNoError(t *testing.T) {
	errs := setting.SaveRequest{Settings: map[string]string{"site_title": "Nerine", "tagline_2": "x"}}.Validate()

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestSaveRequestValidate_LeftOutOrEmptyIsRequired(t *testing.T) {
	left := setting.SaveRequest{}.Validate()
	empty := setting.SaveRequest{Settings: map[string]string{}}.Validate()

	if left["settings"] != constant.MsgFieldRequired || empty["settings"] != constant.MsgFieldRequired {
		t.Errorf("left = %v, empty = %v, want settings required", left, empty)
	}
}

func TestSaveRequestValidate_MoreThanFiftyKeysIsRefused(t *testing.T) {
	settings := map[string]string{}
	for i := 0; i < 51; i++ {
		settings[strings.Repeat("k", i+1)] = "v"
	}

	errs := setting.SaveRequest{Settings: settings}.Validate()

	if errs["settings"] == "" {
		t.Errorf("errs = %v, want settings error", errs)
	}
}

func TestSaveRequestValidate_BadKeysAreRefused(t *testing.T) {
	errs := setting.SaveRequest{Settings: map[string]string{
		"Site-Title":            "x",
		"":                      "x",
		strings.Repeat("a", 65): "x",
	}}.Validate()

	if len(errs) != 3 {
		t.Fatalf("errs = %v, want 3 errors", errs)
	}
	if errs["settings.Site-Title"] != constant.MsgSettingKeyFormat || errs["settings."] != constant.MsgSettingKeyFormat {
		t.Errorf("errs = %v, want key format errors", errs)
	}
}

func TestSaveRequestValidate_EmptyAndLongValuesAreRefused(t *testing.T) {
	errs := setting.SaveRequest{Settings: map[string]string{
		"empty": "",
		"long":  strings.Repeat("a", 2001),
		"ok":    strings.Repeat("a", 2000),
	}}.Validate()

	if errs["settings.empty"] != constant.MsgFieldRequired || errs["settings.long"] == "" || len(errs) != 2 {
		t.Errorf("errs = %v, want empty required and long too long", errs)
	}
}

func TestSaveRequestValidate_JapaneseValueCountsCharacters(t *testing.T) {
	errs := setting.SaveRequest{Settings: map[string]string{"about": strings.Repeat("あ", 2000)}}.Validate()

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none because 2000 characters is the limit", errs)
	}
}

func TestServiceList_MapsRowsByKey(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return([]db.SiteSetting{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}, nil)

	res, err := svc.List(context.Background())

	if err != nil || len(res.Data) != 2 || res.Data["a"] != "1" || res.Data["b"] != "2" {
		t.Errorf("res = %v, err = %v, want a and b", res, err)
	}
}

func TestServiceList_EmptyIsNotNil(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return(nil, nil)

	res, err := svc.List(context.Background())

	if err != nil || res.Data == nil || len(res.Data) != 0 {
		t.Errorf("res = %#v, err = %v, want empty non-nil map", res, err)
	}
}

func TestServiceList_QueryErrorIsReturned(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("boom")
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return(nil, boom)

	_, err := svc.List(context.Background())

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

func TestServiceSave_SendsSortedKeysAndReturnsEverySetting(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().UpsertSiteSettings(gomock.Any(), db.UpsertSiteSettingsParams{Keys: []string{"a", "b"}, Values: []string{"1", "2"}}).Return(nil)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return([]db.SiteSetting{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}, {Key: "c", Value: "3"}}, nil)

	res, err := svc.Save(context.Background(), setting.SaveRequest{Settings: map[string]string{"b": "2", "a": "1"}})

	if err != nil || len(res.Data) != 3 || res.Data["c"] != "3" {
		t.Errorf("res = %v, err = %v, want the 3 settings", res, err)
	}
}

func TestServiceSave_UpsertErrorSkipsTheRead(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("boom")
	querier.EXPECT().UpsertSiteSettings(gomock.Any(), gomock.Any()).Return(boom)

	_, err := svc.Save(context.Background(), setting.SaveRequest{Settings: map[string]string{"a": "1"}})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}
