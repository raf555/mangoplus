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

func TestHomeService_ViewV6_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/home_v6", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":      "s",
			"os":          "android",
			"os_ver":      mangoplus.DefaultOSVersion,
			"app_ver":     mangoplus.DefaultAppVersion,
			"lang":        "eng",
			"clang":       "eng",
			"viewer_mode": "horizontal",
		})

		groupPb := &proto.UpdatedChapterDetailContainer{
			ContainerName:       "Alpha",
			ChapterNumberString: "#012",
			UpdatedChapters: []*proto.UpdatedChapterData{
				{
					Title: &proto.Title{
						TitleId:   1,
						TitleName: "Alpha",
					},
					ChapterId:       10,
					ChapterName:     "#012",
					ChapterSubTitle: "Chapter 12",
					IsLatest:        true,
				},
			},
			ViewCount:        1234,
			TitleBadge:       proto.TitleUpdateStatus_UP,
			ChapterStartTime: 1_700_000_000,
		}

		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_HomeData{
				HomeData: &proto.HomeData{
					HomeSections: []*proto.HomeData_HomeSectionContainer{
						{
							HomeSection: &proto.HomeData_HomeSectionContainer_WeeklySection{
								WeeklySection: &proto.HomeData_HomeWeeklySection{
									Contents: []*proto.HomeData_HomeWeeklySection_WeeklyContent{
										{
											IsUpdated:        true,
											UpdatedTimeStamp: 1_700_000_000,
											WeeklyContentItems: []*proto.HomeData_HomeWeeklySection_WeeklyContentItemContainer{
												{
													WeeklyContentItem: &proto.HomeData_HomeWeeklySection_WeeklyContentItemContainer_UpdatedWideChapter{
														UpdatedWideChapter: &proto.HomeData_HomeWeeklySection_UpdatedWideChapterContent{
															ImageUrl:  "https://img/mv",
															Container: groupPb,
														},
													},
												},
												{
													WeeklyContentItem: &proto.HomeData_HomeWeeklySection_WeeklyContentItemContainer_UpdatedChapter{
														UpdatedChapter: &proto.HomeData_HomeWeeklySection_UpdatedChapterContent{
															Container: []*proto.UpdatedChapterDetailContainer{groupPb},
														},
													},
												},
												{
													WeeklyContentItem: &proto.HomeData_HomeWeeklySection_WeeklyContentItemContainer_CarouselBanner{
														CarouselBanner: &proto.HomeData_HomeWeeklySection_CarouselBannerContent{
															Banners: []*proto.Banner{
																{
																	BannerId: 7,
																	ImageUrl: "https://img/carousel",
																	Destination: &proto.Destination{
																		Url: "mangaplus://open/detail?id=1",
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
						{
							HomeSection: &proto.HomeData_HomeSectionContainer_RankingSection{
								RankingSection: &proto.HomeData_HomeRankingSection{
									RankingTabs: []*proto.HomeData_HomeRankingSection_RankingTab{
										{
											RankingType: proto.RankingTabType_TRENDING,
											RankingItems: []*proto.RankingItem{
												{
													TitleId: 100,
													Titles: []*proto.Title{
														{
															TitleId:   1,
															TitleName: "Alpha",
														},
													},
													ViewCount: 999,
												},
											},
										},
									},
								},
							},
						},
						{
							HomeSection: &proto.HomeData_HomeSectionContainer_BannerSection{
								BannerSection: &proto.HomeData_HomeBannerSection{
									Banners: []*proto.Banner{
										{
											BannerId: 8,
											ImageUrl: "https://img/banner",
											Width:    1000,
											Height:   300,
											Destination: &proto.Destination{
												Method: proto.Destination_EXTERNAL,
												Url:    "https://example.com",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		})
	})

	got, err := client.Home.ViewV6(t.Context())
	if err != nil {
		t.Fatalf("Home.ViewV6 returned error: %v", err)
	}

	group := mangoplus.OriginalTitleGroup{
		TheTitle:      "Alpha",
		ChapterNumber: "#012",
		Titles: []mangoplus.UpdatedTitle{
			{
				Title: mangoplus.Title{
					TitleID:      1,
					Name:         "Alpha",
					Language:     mangoplus.LanguageEnglish,
					UpdateStatus: mangoplus.TitleUpdateStatusNone,
				},
				ChapterID:       10,
				ChapterName:     "#012",
				ChapterSubTitle: "Chapter 12",
				IsLatest:        true,
			},
		},
		ViewCount:        1234,
		UpdateStatus:     mangoplus.TitleUpdateStatusUp,
		ChapterStartTime: time.Unix(1_700_000_000, 0),
	}
	want := mangoplus.HomeViewV6{
		Sections: []mangoplus.HomeSection{
			{
				Weekly: &mangoplus.WeeklySection{
					Contents: []mangoplus.WeeklyContent{
						{
							IsUpdated: true,
							UpdatedAt: time.Unix(1_700_000_000, 0),
							Items: []mangoplus.WeeklyContentItem{
								{
									MVBanner: &mangoplus.MVBanner{
										ImageURL:   "https://img/mv",
										TitleGroup: group,
									},
								},
								{
									TitleGroups: []mangoplus.OriginalTitleGroup{group},
								},
								{
									CarouselBanners: []mangoplus.Banner{
										{
											ID:        7,
											ImageURL:  "https://img/carousel",
											ActionURL: "mangaplus://open/detail?id=1",
										},
									},
								},
							},
						},
					},
				},
			},
			{
				Ranking: &mangoplus.RankingSection{
					Tabs: []mangoplus.RankingTab{
						{
							Type: mangoplus.RankingTypeTrending,
							RankedTitles: []mangoplus.TitleRankingGroup{
								{
									OriginalTitleID: 100,
									Titles: []mangoplus.Title{
										{
											TitleID:      1,
											Name:         "Alpha",
											Language:     mangoplus.LanguageEnglish,
											UpdateStatus: mangoplus.TitleUpdateStatusNone,
										},
									},
									Score: 999,
								},
							},
						},
					},
				},
			},
			{
				Banners: &mangoplus.BannerSection{
					Banners: []mangoplus.Banner{
						{
							ID:        8,
							ImageURL:  "https://img/banner",
							Width:     1000,
							Height:    300,
							ActionURL: "https://example.com",
						},
					},
				},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Home.ViewV6 mismatch (-want +got):\n%s", diff)
	}
}

func TestHomeService_ViewV6_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "Home.ViewV6", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.Home.ViewV6(ctx)
		return err
	})
}

func TestHomeService_ViewV6_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/home_v6", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.Home.ViewV6(t.Context()); err == nil {
		t.Error("Home.ViewV6 returned nil error for empty success body, want error")
	}
}

func TestHomeService_ViewV6_ProtoError(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/home_v6", func(w http.ResponseWriter, r *http.Request) {
		testWriteError(t, w, &proto.ErrorResult{
			Popup: &proto.Popup_DefaultPopup{
				Subject: "Not Found",
				Body:    "nope",
			},
		})
	})

	_, err := client.Home.ViewV6(t.Context())
	if !errors.Is(err, mangoplus.ErrNotFound) {
		t.Errorf("Home.ViewV6 error = %v, want ErrNotFound", err)
	}
}

func TestHomeService_PreviewV2_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/preview_v2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":      "s",
			"os":          "android",
			"os_ver":      mangoplus.DefaultOSVersion,
			"app_ver":     mangoplus.DefaultAppVersion,
			"lang":        "eng",
			"clang":       "ind",
			"viewer_mode": "horizontal",
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_HomeChapterPreviewData{
				HomeChapterPreviewData: &proto.HomeChapterPreviewData{
					ChapterPreviewSections: []*proto.HomeChapterPreviewData_HomeChapterPreviewSectionData{
						{
							SectionId:   1,
							SectionName: "Updates Preview",
							SectionType: proto.HomeChapterPreviewData_HomeChapterPreviewSectionData_UPDATE,
							PreviewTabItems: []*proto.HomeChapterPreviewData_HomeChapterPreviewTab{
								{
									Language: proto.Language_INDONESIAN,
									Titles: []*proto.HomeChapterPreviewData_HomeChapterPreviewTitle{
										{
											ChapterId:    10,
											TitleName:    "Alpha",
											AuthorName:   "Author A",
											ThumbnailUrl: "https://img/thumb",
											Pages: []*proto.HomeChapterPreviewData_HomeChapterPreviewPage{
												{
													ImageUrl: "https://img/1",
													Width:    739,
													Height:   1080,
												},
											},
										},
									},
								},
							},
						},
						{
							SectionId:   2,
							SectionName: "Chapter 1 Preview",
							SectionType: proto.HomeChapterPreviewData_HomeChapterPreviewSectionData_CHAPTER,
						},
					},
				},
			},
		})
	})

	got, err := client.Home.PreviewV2(t.Context(), mangoplus.LanguageIndonesian)
	if err != nil {
		t.Fatalf("Home.PreviewV2 returned error: %v", err)
	}

	want := mangoplus.HomePreviewViewV2{
		Sections: []mangoplus.PreviewSection{
			{
				ID:   1,
				Name: "Updates Preview",
				Type: mangoplus.PreviewSectionTypeUpdate,
				Tabs: []mangoplus.PreviewTab{
					{
						Language: mangoplus.LanguageIndonesian,
						Titles: []mangoplus.PreviewTitle{
							{
								ChapterID:    10,
								TitleName:    "Alpha",
								Author:       "Author A",
								ThumbnailURL: "https://img/thumb",
								Pages: []mangoplus.PreviewPage{
									{
										ImageURL: "https://img/1",
										Width:    739,
										Height:   1080,
									},
								},
							},
						},
					},
				},
			},
			{
				ID:   2,
				Name: "Chapter 1 Preview",
				Type: mangoplus.PreviewSectionTypeChapter,
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Home.PreviewV2 mismatch (-want +got):\n%s", diff)
	}
}

func TestHomeService_PreviewV2_UnsupportedLanguage(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	if _, err := client.Home.PreviewV2(t.Context(), "KLINGON"); err == nil {
		t.Error("Home.PreviewV2 returned nil error for an unsupported language, want error")
	}
}

func TestHomeService_PreviewV2_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "Home.PreviewV2", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.Home.PreviewV2(ctx, mangoplus.LanguageEnglish)
		return err
	})
}

func TestHomeService_PreviewV2_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/preview_v2", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.Home.PreviewV2(t.Context(), mangoplus.LanguageEnglish); err == nil {
		t.Error("Home.PreviewV2 returned nil error for empty success body, want error")
	}
}
