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

func TestTitleListService_AllV2_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/allV2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_AllTitlesViewV2{
				AllTitlesViewV2: &proto.AllTitlesViewV2{
					AllTitlesGroup: []*proto.LocalizedTitleContainer{
						{
							ContainerName: "A",
							Titles: []*proto.Title{
								{
									TitleId:           1,
									TitleName:         "Alpha",
									AuthorName:        "Author A",
									ImageUrl:          "https://img/portrait",
									LandscapeImageUrl: "https://img/landscape",
									Language:          proto.Language_ENGLISH,
								},
							},
							Tags: []*proto.Tag{
								{
									TagName: "Comedy",
									Slug:    "comedy",
								},
							},
							Label:                     &proto.Label{Label: proto.Label_J_PLUS},
							NextChapterStartTimestamp: 1_700_000_000,
						},
						{
							ContainerName: "B",
							Titles: []*proto.Title{
								{TitleId: 2, TitleName: "Beta", Language: proto.Language_FRENCH},
								{TitleId: 3, TitleName: "Gamma", Language: proto.Language_SPANISH},
							},
							Label: &proto.Label{Label: proto.Label_WJ},
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.AllV2(t.Context())
	if err != nil {
		t.Fatalf("TitleList.AllV2 returned error: %v", err)
	}

	want := mangoplus.AllTitlesViewV2{
		AllTitlesGroup: []mangoplus.AllTitlesGroupV2{
			{
				TheTitle: "A",
				Titles: []mangoplus.Title{
					{
						TitleID:           1,
						Name:              "Alpha",
						Author:            "Author A",
						PortraitImageURL:  "https://img/portrait",
						LandscapeImageURL: "https://img/landscape",
						Language:          mangoplus.LanguageEnglish,
						UpdateStatus:      mangoplus.TitleUpdateStatusNone,
					},
				},
				Tags: []mangoplus.Tag{
					{
						Name: "Comedy",
						Slug: "comedy",
					},
				},
				Label:                     mangoplus.Label{Code: mangoplus.LabelCodeJPlus},
				NextChapterStartTimestamp: time.Unix(1_700_000_000, 0),
			},
			{
				TheTitle: "B",
				Titles: []mangoplus.Title{
					{
						TitleID:      2,
						Name:         "Beta",
						Language:     mangoplus.LanguageFrench,
						UpdateStatus: mangoplus.TitleUpdateStatusNone,
					},
					{
						TitleID:      3,
						Name:         "Gamma",
						Language:     mangoplus.LanguageSpanish,
						UpdateStatus: mangoplus.TitleUpdateStatusNone,
					},
				},
				Label: mangoplus.Label{Code: mangoplus.LabelCodeWJ},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.AllV2 mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_AllV2_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "TitleList.AllV2", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.TitleList.AllV2(ctx)
		return err
	})
}

func TestTitleListService_AllV2_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/allV2", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.TitleList.AllV2(t.Context()); err == nil {
		t.Error("TitleList.AllV2 returned nil error for empty success body, want error")
	}
}

func TestTitleListService_AllV2_ProtoError(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/allV2", func(w http.ResponseWriter, r *http.Request) {
		testWriteError(t, w, &proto.ErrorResult{
			Popup: &proto.Popup_DefaultPopup{Subject: "Not Found", Body: "nope"},
		})
	})

	_, err := client.TitleList.AllV2(t.Context())
	if !errors.Is(err, mangoplus.ErrNotFound) {
		t.Errorf("TitleList.AllV2 error = %v, want ErrNotFound", err)
	}
}

func TestTitleListService_AllV3_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/all_v3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
			"lang":    "eng",
			"clang":   "eng",
			"type":    "completed",
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_BrowseHomeData{
				BrowseHomeData: &proto.BrowseHomeData{
					Tags: []*proto.Tag{
						{
							TagName: "Comedy",
							Slug:    "comedy",
						},
						{
							TagName: "Romance",
							Slug:    "romance",
						},
					},
					LocalizedTitleContainers: []*proto.LocalizedTitleContainer{
						{
							ContainerName: "A",
							Titles: []*proto.Title{
								{
									TitleId:   1,
									TitleName: "Alpha",
								},
							},
							Tags: []*proto.Tag{
								{
									TagName: "Romance",
									Slug:    "romance",
								},
							},
							Label: &proto.Label{Label: proto.Label_J_PLUS},
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.AllV3(t.Context(), mangoplus.TitleListTypeCompleted)
	if err != nil {
		t.Fatalf("TitleList.AllV3 returned error: %v", err)
	}

	want := mangoplus.SearchView{
		AllTags: []mangoplus.Tag{
			{
				Name: "Comedy",
				Slug: "comedy",
			},
			{
				Name: "Romance",
				Slug: "romance",
			},
		},
		AllTitlesGroup: []mangoplus.AllTitlesGroupV2{
			{
				TheTitle: "A",
				Titles: []mangoplus.Title{
					{
						TitleID:      1,
						Name:         "Alpha",
						Language:     mangoplus.LanguageEnglish,
						UpdateStatus: mangoplus.TitleUpdateStatusNone,
					},
				},
				Tags: []mangoplus.Tag{
					{
						Name: "Romance",
						Slug: "romance",
					},
				},
				Label: mangoplus.Label{Code: mangoplus.LabelCodeJPlus},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.AllV3 mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_AllV3_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "TitleList.AllV3", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.TitleList.AllV3(ctx, mangoplus.TitleListTypeSerializing)
		return err
	})
}

func TestTitleListService_AllV3_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/all_v3", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.TitleList.AllV3(t.Context(), mangoplus.TitleListTypeSerializing); err == nil {
		t.Error("TitleList.AllV3 returned nil error for empty success body, want error")
	}
}

func TestTitleListService_AllV3_ProtoError(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/all_v3", func(w http.ResponseWriter, r *http.Request) {
		testWriteError(t, w, &proto.ErrorResult{
			Popup: &proto.Popup_DefaultPopup{
				Subject: "Not Found",
				Body:    "nope",
			},
		})
	})

	_, err := client.TitleList.AllV3(t.Context(), mangoplus.TitleListTypeOneShot)
	if !errors.Is(err, mangoplus.ErrNotFound) {
		t.Errorf("TitleList.AllV3 error = %v, want ErrNotFound", err)
	}
}

func TestTitleListService_Search_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/search", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
			"lang":    "eng",
			"clang":   "eng",
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_BrowseHomeData{
				BrowseHomeData: &proto.BrowseHomeData{
					Banners: []*proto.Banner{
						{
							BannerId: 3,
							ImageUrl: "https://img/top",
							Destination: &proto.Destination{
								Url: "mangaplus://open/detail?id=2",
							},
						},
					},
					BrowseContents: []*proto.BrowseHomeData_BrowseContent{
						{
							Banner: &proto.Banner{ImageUrl: "https://img/banner"},
						},
						{
							ChapterPreviewSection: &proto.ChapterPreviewSection{
								SectionName: "Manga Previews",
								ChapterPreviewTitles: []*proto.ChapterPreviewTitle{
									{
										ChapterId:    10,
										TitleId:      1,
										TitleName:    "Alpha",
										AuthorName:   "Author A",
										ThumbnailUrl: "https://img/fav",
										Pages: []*proto.Page{
											{
												PageContent: &proto.Page_MagaPage{
													MagaPage: &proto.Page_MangaPageItem{
														ImageUrl: "https://img/1",
														Width:    740,
														Height:   1080,
													},
												},
											},
											{
												PageContent: &proto.Page_LastPageItem_{LastPageItem: &proto.Page_LastPageItem{}},
											},
										},
									},
								},
							},
						},
						{
							TitleListSection: &proto.TitleListSection{
								SectionName: "JUMP PLUS",
								Titles: []*proto.Title{
									{
										TitleId:   2,
										TitleName: "Beta",
									},
								},
							},
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.Search(t.Context(), mangoplus.LanguageEnglish)
	if err != nil {
		t.Fatalf("TitleList.Search returned error: %v", err)
	}

	want := mangoplus.SearchView{
		TopBanners: []mangoplus.Banner{
			{
				ID:        3,
				ImageURL:  "https://img/top",
				ActionURL: "mangaplus://open/detail?id=2",
			},
		},
		Contents: []mangoplus.SearchViewContents{
			{
				Banner: &mangoplus.Banner{ImageURL: "https://img/banner"},
			},
			{
				ChapterPageList: &mangoplus.ChapterPageList{
					ListName: "Manga Previews",
					ChapterPages: []mangoplus.ChapterPages{
						{
							ChapterID:        10,
							TitleID:          1,
							Name:             "Alpha",
							Author:           "Author A",
							FavoriteImageURL: "https://img/fav",
							Pages: []mangoplus.MangaPage{
								{
									ImageURL: "https://img/1",
									Width:    740,
									Height:   1080,
									Type:     mangoplus.PageTypeSingle,
								},
							},
						},
					},
				},
			},
			{
				TitleList: &mangoplus.TitleList{
					ListName: "JUMP PLUS",
					FeaturedTitles: []mangoplus.Title{
						{
							TitleID:      2,
							Name:         "Beta",
							Language:     mangoplus.LanguageEnglish,
							UpdateStatus: mangoplus.TitleUpdateStatusNone,
						},
					},
				},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.Search mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_Search_UnsupportedLanguage(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	if _, err := client.TitleList.Search(t.Context(), "KLINGON"); err == nil {
		t.Error("TitleList.Search returned nil error for an unsupported language, want error")
	}
}

func TestTitleListService_Search_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "TitleList.Search", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.TitleList.Search(ctx, mangoplus.LanguageEnglish)
		return err
	})
}

func TestTitleListService_Search_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/search", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.TitleList.Search(t.Context(), mangoplus.LanguageEnglish); err == nil {
		t.Error("TitleList.Search returned nil error for empty success body, want error")
	}
}

func TestTitleListService_RankingV2_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/rankingV2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
			"lang":    "eng",
			"clang":   "ind",
			"type":    "trending",
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_RankingData{
				RankingData: &proto.RankingData{
					RankingBanners: []*proto.Banner{
						{
							BannerId: 5,
							ImageUrl: "https://img/ranking",
							Destination: &proto.Destination{
								Url: "mangaplus://open/detail?id=1",
							},
						},
					},
					Timestamp: 1_700_000_000,
					RankingItems: []*proto.RankingItem{
						{
							TitleId: 100,
							Titles: []*proto.Title{
								{
									TitleId:   1,
									TitleName: "Alpha",
									Language:  proto.Language_INDONESIAN,
								},
							},
							ViewCount: 4321,
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.RankingV2(t.Context(), mangoplus.RankingTypeTrending, mangoplus.LanguageIndonesian)
	if err != nil {
		t.Fatalf("TitleList.RankingV2 returned error: %v", err)
	}

	want := mangoplus.TitleRankingViewV2{
		Banners: []mangoplus.Banner{
			{
				ID:        5,
				ImageURL:  "https://img/ranking",
				ActionURL: "mangaplus://open/detail?id=1",
			},
		},
		UpdatedAt: time.Unix(1_700_000_000, 0),
		RankedTitles: []mangoplus.TitleRankingGroup{
			{
				OriginalTitleID: 100,
				Titles: []mangoplus.Title{
					{
						TitleID:      1,
						Name:         "Alpha",
						Language:     mangoplus.LanguageIndonesian,
						UpdateStatus: mangoplus.TitleUpdateStatusNone,
					},
				},
				Score: 4321,
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.RankingV2 mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_RankingV2_UnsupportedLanguage(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	if _, err := client.TitleList.RankingV2(t.Context(), mangoplus.RankingTypeHottest, "KLINGON"); err == nil {
		t.Error("TitleList.RankingV2 returned nil error for an unsupported language, want error")
	}
}

func TestTitleListService_RankingV2_RequestFailed(t *testing.T) {
	t.Parallel()
	testNewRequestAndDoFailure(t, "TitleList.RankingV2", func(ctx context.Context, client *mangoplus.Client) error {
		_, err := client.TitleList.RankingV2(ctx, mangoplus.RankingTypeHottest, mangoplus.LanguageEnglish)
		return err
	})
}

func TestTitleListService_RankingV2_NilView(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/title_list/rankingV2", func(w http.ResponseWriter, r *http.Request) {
		testWriteSuccess(t, w, &proto.SuccessResult{})
	})

	if _, err := client.TitleList.RankingV2(t.Context(), mangoplus.RankingTypeHottest, mangoplus.LanguageEnglish); err == nil {
		t.Error("TitleList.RankingV2 returned nil error for empty success body, want error")
	}
}

func TestTitleListService_Favorites_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/bookmark", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_FavoritesData{
				FavoritesData: &proto.FavoritesData{
					Titles: []*proto.Title{
						{
							TitleId:    2,
							TitleName:  "Beta",
							Language:   proto.Language_FRENCH,
							TitleBadge: proto.TitleUpdateStatus_UP,
						},
						{
							TitleId:   1,
							TitleName: "Alpha",
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.Favorites(t.Context())
	if err != nil {
		t.Fatalf("TitleList.Favorites returned error: %v", err)
	}

	want := []mangoplus.Title{
		{
			TitleID:      2,
			Name:         "Beta",
			Language:     mangoplus.LanguageFrench,
			UpdateStatus: mangoplus.TitleUpdateStatusUp,
		},
		{
			TitleID:      1,
			Name:         "Alpha",
			Language:     mangoplus.LanguageEnglish,
			UpdateStatus: mangoplus.TitleUpdateStatusNone,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.Favorites mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_UpdateFavorite_Success(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		call   func(client *mangoplus.Client) error
	}{
		{
			name:   "AddFavorite",
			method: http.MethodPut,
			call: func(client *mangoplus.Client) error {
				return client.TitleList.AddFavorite(t.Context(), 100020)
			},
		},
		{
			name:   "RemoveFavorite",
			method: http.MethodDelete,
			call: func(client *mangoplus.Client) error {
				return client.TitleList.RemoveFavorite(t.Context(), 100020)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, mux, _ := setup(t, mangoplus.WithSecret("s"))

			called := false
			mux.HandleFunc("/title_list/bookmark", func(w http.ResponseWriter, r *http.Request) {
				called = true
				testMethod(t, r, tt.method)
				testFormValues(t, r, values{
					"secret":   "s",
					"os":       "android",
					"os_ver":   mangoplus.DefaultOSVersion,
					"app_ver":  mangoplus.DefaultAppVersion,
					"title_id": "100020",
				})
				testWriteSuccess(t, w, &proto.SuccessResult{})
			})

			if err := tt.call(client); err != nil {
				t.Fatalf("TitleList.%s returned error: %v", tt.name, err)
			}
			if !called {
				t.Errorf("TitleList.%s sent no request", tt.name)
			}
		})
	}
}

func TestTitleListService_History_Success(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t, mangoplus.WithSecret("s"))

	mux.HandleFunc("/title_list/history", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"secret":  "s",
			"os":      "android",
			"os_ver":  mangoplus.DefaultOSVersion,
			"app_ver": mangoplus.DefaultAppVersion,
			"lang":    "eng",
			"clang":   "eng",
		})
		testWriteSuccess(t, w, &proto.SuccessResult{
			Success: &proto.SuccessResult_HistoryData{
				HistoryData: &proto.HistoryData{
					Titles: []*proto.Title{
						{
							TitleId:   1,
							TitleName: "Alpha",
						},
					},
				},
			},
		})
	})

	got, err := client.TitleList.History(t.Context())
	if err != nil {
		t.Fatalf("TitleList.History returned error: %v", err)
	}

	want := []mangoplus.Title{
		{
			TitleID:      1,
			Name:         "Alpha",
			Language:     mangoplus.LanguageEnglish,
			UpdateStatus: mangoplus.TitleUpdateStatusNone,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("TitleList.History mismatch (-want +got):\n%s", diff)
	}
}

func TestTitleListService_Shelf_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		path       string
		call       func(ctx context.Context, client *mangoplus.Client) error
		nilViewErr bool
	}{
		{
			name: "Favorites",
			path: "/title_list/bookmark",
			call: func(ctx context.Context, client *mangoplus.Client) error {
				_, err := client.TitleList.Favorites(ctx)
				return err
			},
			nilViewErr: true,
		},
		{
			name: "AddFavorite",
			path: "/title_list/bookmark",
			call: func(ctx context.Context, client *mangoplus.Client) error {
				return client.TitleList.AddFavorite(ctx, 1)
			},
		},
		{
			name: "RemoveFavorite",
			path: "/title_list/bookmark",
			call: func(ctx context.Context, client *mangoplus.Client) error {
				return client.TitleList.RemoveFavorite(ctx, 1)
			},
		},
		{
			name: "History",
			path: "/title_list/history",
			call: func(ctx context.Context, client *mangoplus.Client) error {
				_, err := client.TitleList.History(ctx)
				return err
			},
			nilViewErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+" request failed", func(t *testing.T) {
			testNewRequestAndDoFailure(t, "TitleList."+tt.name, tt.call)
		})

		t.Run(tt.name+" proto error", func(t *testing.T) {
			client, mux, _ := setup(t)
			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				testWriteError(t, w, &proto.ErrorResult{
					Popup: &proto.Popup_DefaultPopup{Subject: "Invalid Parameter"},
				})
			})

			if err := tt.call(t.Context(), client); !errors.Is(err, mangoplus.ErrInvalidParameter) {
				t.Errorf("TitleList.%s error = %v, want ErrInvalidParameter", tt.name, err)
			}
		})

		if tt.nilViewErr {
			t.Run(tt.name+" nil view", func(t *testing.T) {
				client, mux, _ := setup(t)
				mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
					testWriteSuccess(t, w, &proto.SuccessResult{})
				})

				if err := tt.call(t.Context(), client); err == nil {
					t.Errorf("TitleList.%s returned nil error for empty success body, want error", tt.name)
				}
			})
		}
	}
}
