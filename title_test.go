package mangoplus_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/raf555/mangoplus"
	"github.com/raf555/mangoplus/internal/proto"
)

// testGetTitleDetailV3 serves view from the title detail endpoint and returns
// what Title.GetTitleDetailV3 makes of it.
func testGetTitleDetailV3(t *testing.T, view *proto.TitleDetailData) mangoplus.TitleDetailView {
	t.Helper()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_detailV3", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_TitleDetailData{TitleDetailData: view},
		})
	})

	got, err := client.Title.GetTitleDetailV3(t.Context(), 1)
	if err != nil {
		t.Fatalf("Title.GetTitleDetailV3 returned error: %v", err)
	}
	return got
}

func TestTitleService_GetTitleDetailV3_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	const (
		startTS = 1_700_000_000
		endTS   = 1_700_100_000
		nextTS  = 1_700_200_000
	)

	mux.HandleFunc("/title_detailV3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"title_id": "42",
			"secret":   "s",
			"os":       "android",
			"os_ver":   mangoplus.DefaultOSVersion,
			"app_ver":  mangoplus.DefaultAppVersion,
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_TitleDetailData{
				TitleDetailData: &proto.TitleDetailData{
					Title: &proto.Title{
						TitleId:    42,
						TitleName:  "The Title",
						AuthorName: "Someone",
						Language:   proto.Language_INDONESIAN,
					},
					ThumbnailUrl:       "https://img/title",
					TitleDescription:   "overview text",
					BackgroundImageUrl: "https://img/bg",
					NextReleaseTime:    nextTS,
					IsSimulReleased:    true,
					Rating:             proto.TitleDetailData_TEEN_PLUS,
					ViewCount:          123,
					TitleLanguageVariants: []*proto.TitleLanguageVariant{
						{TitleId: 42, Language: proto.Language_ENGLISH},
						{TitleId: 100, Language: proto.Language_INDONESIAN},
					},
					Tags: []*proto.Tag{
						{TagName: "Action", Slug: "action"},
						{TagName: "Comedy", Slug: "comedy"},
					},
					PublicationPolicy: &proto.TitleDetailData_PublicationPolicy{
						ReleaseSchedule: proto.TitleDetailData_PublicationPolicy_WEEKLY,
						IsSimulpub:      true,
					},
					Label: &proto.Label{
						Label:       proto.Label_WJ,
						Description: "Weekly Jump",
					},
					ChapterListGroup: []*proto.TitleDetailData_ChapterGroup{
						{
							ChapterNumbers: "1-10",
							FirstChapterList: []*proto.Chapter{
								{
									TitleId:        42,
									ChapterId:      1,
									Name:           "Chapter 1",
									SubTitle:       "Beginnings",
									ThumbnailUrl:   "https://img/thumb",
									StartTimeStamp: startTS,
									EndTimeStamp:   endTS,
									ChapterType:    proto.ChapterType_FREE,
									ViewCount:      1000,
								},
							},
							MidChapterList: []*proto.Chapter{
								{ChapterId: 5, ChapterType: proto.ChapterType_STANDARD},
							},
							LastChapterList: []*proto.Chapter{
								{ChapterId: 10, ChapterType: proto.ChapterType_DELUXE},
							},
						},
					},
					ChapterListV2: []*proto.Chapter{
						{ChapterId: 1, ChapterType: proto.ChapterType_FREE},
						{ChapterId: 10, ChapterType: proto.ChapterType_LOCKED_AFTER_FREE_READ},
					},
				},
			},
		})
	})

	got, err := client.Title.GetTitleDetailV3(t.Context(), 42)
	if err != nil {
		t.Fatalf("Title.GetTitleDetailV3 returned error: %v", err)
	}

	want := mangoplus.TitleDetailView{
		Title: mangoplus.Title{
			TitleID:      42,
			Name:         "The Title",
			Author:       "Someone",
			Language:     mangoplus.LanguageIndonesian,
			UpdateStatus: mangoplus.TitleUpdateStatusNone,
		},
		ImageURL:           "https://img/title",
		Overview:           "overview text",
		BackgroundImageURL: "https://img/bg",
		TitleImageURL:      "https://img/title",
		NextTimestamp:      time.Unix(nextTS, 0),
		IsSimulRelease:     true,
		Rating:             mangoplus.RatingTeenPlus,
		NumberOfViews:      123,
		Languages: []mangoplus.TitleLanguage{
			{TitleID: 42, Language: mangoplus.LanguageEnglish},
			{TitleID: 100, Language: mangoplus.LanguageIndonesian},
		},
		Tags: []mangoplus.Tag{
			{Name: "Action", Slug: "action"},
			{Name: "Comedy", Slug: "comedy"},
		},
		Labels: mangoplus.TitleLabels{
			ReleaseSchedule: mangoplus.ReleaseScheduleWeekly,
			IsSimulpub:      true,
		},
		Label: mangoplus.Label{
			Code:        mangoplus.LabelCodeWJ,
			Description: "Weekly Jump",
		},
		ChapterListGroup: []mangoplus.ChapterGroup{
			{
				ChapterNumbers: "1-10",
				FirstChapterList: []mangoplus.Chapter{
					{
						TitleID:        42,
						ChapterID:      1,
						Name:           "Chapter 1",
						SubTitle:       "Beginnings",
						ThumbnailURL:   "https://img/thumb",
						StartTimestamp: time.Unix(startTS, 0),
						EndTimestamp:   time.Unix(endTS, 0),
						ChapterType:    mangoplus.ChapterTypeFree,
						ViewCount:      1000,
					},
				},
				MidChapterList: []mangoplus.Chapter{
					{ChapterID: 5, ChapterType: mangoplus.ChapterTypeStandard},
				},
				LastChapterList: []mangoplus.Chapter{
					{ChapterID: 10, ChapterType: mangoplus.ChapterTypeDeluxe},
				},
			},
		},
		ChapterListV2: []mangoplus.Chapter{
			{ChapterID: 1, ChapterType: mangoplus.ChapterTypeFree},
			{ChapterID: 10, ChapterType: mangoplus.ChapterTypeLockedAfterFreeRead},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Title.GetTitleDetailV3 mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleService_GetTitleDetailV3_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "Title.GetTitleDetailV3", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.Title.GetTitleDetailV3(ctx, 42)
		return err
	})
}

func TestTitleService_GetTitleDetailV3_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_detailV3", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.Title.GetTitleDetailV3(t.Context(), 1); err == nil {
		t.Error("Title.GetTitleDetailV3 returned nil error for empty success body, want error")
	}
}

func TestTitleService_GetTitleDetailV3_ProtoError(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_detailV3", func(w http.ResponseWriter, r *http.Request) {
		testWriteError(t, w, &proto.ErrorResult{
			Popup: &proto.Popup_DefaultPopup{Subject: "Invalid Parameter", Body: "bad id"},
		})
	})

	_, err := client.Title.GetTitleDetailV3(t.Context(), 0)
	if !errors.Is(err, mangoplus.ErrInvalidParameter) {
		t.Errorf("Title.GetTitleDetailV3 error = %v, want ErrInvalidParameter", err)
	}
}

func TestTitleService_GetTitleDetailV3_Rating(t *testing.T) {
	t.Parallel()
	tests := []struct {
		pb   proto.TitleDetailData_Rating
		want mangoplus.Rating
	}{
		{proto.TitleDetailData_ALL_AGE, mangoplus.RatingAllAge},
		{proto.TitleDetailData_TEEN, mangoplus.RatingTeen},
		{proto.TitleDetailData_TEEN_PLUS, mangoplus.RatingTeenPlus},
		{proto.TitleDetailData_MATURE, mangoplus.RatingMature},
		{proto.TitleDetailData_Rating(-1), ""},
	}

	for _, tt := range tests {
		t.Run(tt.pb.String(), func(t *testing.T) {
			t.Parallel()
			got := testGetTitleDetailV3(t, &proto.TitleDetailData{Rating: tt.pb})
			if got.Rating != tt.want {
				t.Errorf("Rating is %q, want %q", got.Rating, tt.want)
			}
		})
	}
}

func TestTitleService_GetTitleDetailV3_ReleaseSchedule(t *testing.T) {
	t.Parallel()
	tests := []struct {
		pb   proto.TitleDetailData_PublicationPolicy_ReleaseSchedule
		want mangoplus.ReleaseSchedule
	}{
		{proto.TitleDetailData_PublicationPolicy_DISABLED, mangoplus.ReleaseScheduleDisabled},
		{proto.TitleDetailData_PublicationPolicy_EVERYDAY, mangoplus.ReleaseScheduleEveryday},
		{proto.TitleDetailData_PublicationPolicy_WEEKLY, mangoplus.ReleaseScheduleWeekly},
		{proto.TitleDetailData_PublicationPolicy_BIWEEKLY, mangoplus.ReleaseScheduleBiweekly},
		{proto.TitleDetailData_PublicationPolicy_MONTHLY, mangoplus.ReleaseScheduleMonthly},
		{proto.TitleDetailData_PublicationPolicy_BIMONTHLY, mangoplus.ReleaseScheduleBiMonthly},
		{proto.TitleDetailData_PublicationPolicy_TRIMONTHLY, mangoplus.ReleaseScheduleTriMonthly},
		{proto.TitleDetailData_PublicationPolicy_OTHER, mangoplus.ReleaseScheduleOther},
		{proto.TitleDetailData_PublicationPolicy_COMPLETED, mangoplus.ReleaseScheduleCompleted},
		{proto.TitleDetailData_PublicationPolicy_ONE_SHOT, mangoplus.ReleaseScheduleOneShot},
		{proto.TitleDetailData_PublicationPolicy_HIATUS, mangoplus.ReleaseScheduleHiatus},
		{proto.TitleDetailData_PublicationPolicy_ReleaseSchedule(-1), ""},
	}

	for _, tt := range tests {
		t.Run(tt.pb.String(), func(t *testing.T) {
			t.Parallel()
			got := testGetTitleDetailV3(t, &proto.TitleDetailData{
				PublicationPolicy: &proto.TitleDetailData_PublicationPolicy{ReleaseSchedule: tt.pb},
			})
			if got.Labels.ReleaseSchedule != tt.want {
				t.Errorf("Labels.ReleaseSchedule is %q, want %q", got.Labels.ReleaseSchedule, tt.want)
			}
		})
	}
}

func TestTitleService_GetTitleDetailV3_LabelCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		pb   proto.Label_LabelCodes
		want mangoplus.LabelCode
	}{
		{proto.Label_WJ, mangoplus.LabelCodeWJ},
		{proto.Label_SQ, mangoplus.LabelCodeSQ},
		{proto.Label_VJ, mangoplus.LabelCodeVJ},
		{proto.Label_YJ, mangoplus.LabelCodeYJ},
		{proto.Label_J_PLUS, mangoplus.LabelCodeJPlus},
		{proto.Label_REVIVAL, mangoplus.LabelCodeRevival},
		{proto.Label_CREATORS, mangoplus.LabelCodeCreators},
		{proto.Label_MEE, mangoplus.LabelCodeMEE},
		{proto.Label_TYJ, mangoplus.LabelCodeTYJ},
		{proto.Label_OTHERS, mangoplus.LabelCodeOthers},
		{proto.Label_SKJ, mangoplus.LabelCodeSKJ},
		{proto.Label_GIGA, mangoplus.LabelCodeGiga},
		{proto.Label_UJ, mangoplus.LabelCodeUJ},
		{proto.Label_DX, mangoplus.LabelCodeDX},
		{proto.Label_LabelCodes(-1), ""},
	}

	for _, tt := range tests {
		t.Run(tt.pb.String(), func(t *testing.T) {
			t.Parallel()
			got := testGetTitleDetailV3(t, &proto.TitleDetailData{Label: &proto.Label{Label: tt.pb}})
			if got.Label.Code != tt.want {
				t.Errorf("Label.Code is %q, want %q", got.Label.Code, tt.want)
			}
		})
	}
}

func TestTitleService_GetTitleDetailV3_ChapterType(t *testing.T) {
	t.Parallel()
	got := testGetTitleDetailV3(t, &proto.TitleDetailData{
		ChapterListV2: []*proto.Chapter{
			{ChapterType: proto.ChapterType_FREE},
			{ChapterType: proto.ChapterType_FREE_FOR_FIRST_TIME},
			{ChapterType: proto.ChapterType_STANDARD},
			{ChapterType: proto.ChapterType_DELUXE},
			{ChapterType: proto.ChapterType_LOCKED_AFTER_FREE_READ},
			{ChapterType: proto.ChapterType(-1)},
		},
	})

	want := []mangoplus.ChapterType{
		mangoplus.ChapterTypeFree,
		mangoplus.ChapterTypeFreeForFirstTime,
		mangoplus.ChapterTypeStandard,
		mangoplus.ChapterTypeDeluxe,
		mangoplus.ChapterTypeLockedAfterFreeRead,
		"",
	}
	var gotTypes []mangoplus.ChapterType
	for _, c := range got.ChapterListV2 {
		gotTypes = append(gotTypes, c.ChapterType)
	}
	if diff := cmp.Diff(want, gotTypes); diff != "" {
		t.Errorf("ChapterListV2 chapter types mismatch (-want +got):\n%s", diff)
	}
}
