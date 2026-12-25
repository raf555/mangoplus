package mangoplus

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/raf555/mangoplus/internal/proto"
	"github.com/raf555/mangoplus/internal/slicex"
	"github.com/raf555/mangoplus/internal/timex"
)

// TitleListService wraps Title list related APIs.
type TitleListService service

type AllTitlesViewV2 struct {
	AllTitlesGroup []AllTitlesGroupV2
}

func allTitlesViewV2FromProto(pb *proto.AllTitlesViewV2) AllTitlesViewV2 {
	return AllTitlesViewV2{
		AllTitlesGroup: slicex.Map(pb.GetAllTitlesGroup(), allTitlesGroupV2FromProto),
	}
}

type AllTitlesGroupV2 struct {
	TheTitle                  string
	Titles                    []Title
	Tags                      []Tag
	Label                     Label
	NextChapterStartTimestamp time.Time
}

func allTitlesGroupV2FromProto(pb *proto.LocalizedTitleContainer) AllTitlesGroupV2 {
	return AllTitlesGroupV2{
		TheTitle:                  pb.GetContainerName(),
		Titles:                    slicex.Map(pb.GetTitles(), titleFromProto),
		Tags:                      slicex.Map(pb.GetTags(), tagFromProto),
		Label:                     labelFromProto(pb.GetLabel()),
		NextChapterStartTimestamp: timex.Unix(int64(pb.GetNextChapterStartTimestamp())),
	}
}

func (t *TitleListService) AllV2(ctx context.Context) (AllTitlesViewV2, error) {
	u := t.client.baseURL.JoinPath("/title_list/allV2")

	req, err := t.client.NewRequest(ctx, http.MethodGet, u.String())
	if err != nil {
		return AllTitlesViewV2{}, err
	}

	res, err := t.client.protoDo(req)
	if err != nil {
		return AllTitlesViewV2{}, err
	}

	v := res.GetAllTitlesViewV2()
	if v == nil {
		return AllTitlesViewV2{}, errors.New("mangoplus: unexpected nil all titles view")
	}

	return allTitlesViewV2FromProto(v), nil
}

type TitleListType string

const (
	TitleListTypeSerializing TitleListType = "serializing"
	TitleListTypeCompleted   TitleListType = "completed"
	TitleListTypeOneShot     TitleListType = "one-shot"
)

func (t *TitleListService) AllV3(ctx context.Context, typ TitleListType) (SearchView, error) {
	u := t.client.baseURL.JoinPath("/title_list/all_v3")

	uParams := englishParams()
	uParams.Set("type", string(typ))
	u.RawQuery = uParams.Encode()

	return t.searchView(ctx, u)
}

func (t *TitleListService) Search(ctx context.Context, lang Language) (SearchView, error) {
	clang, ok := LanguageToLang(lang)
	if !ok {
		return SearchView{}, fmt.Errorf("mangoplus: unsupported language %q", lang)
	}

	u := t.client.baseURL.JoinPath("/title_list/search")

	uParams := englishParams()
	uParams.Set("clang", string(clang))
	u.RawQuery = uParams.Encode()

	return t.searchView(ctx, u)
}

func (t *TitleListService) searchView(ctx context.Context, u *url.URL) (SearchView, error) {
	req, err := t.client.NewRequest(ctx, http.MethodGet, u.String())
	if err != nil {
		return SearchView{}, err
	}

	res, err := t.client.protoDo(req)
	if err != nil {
		return SearchView{}, err
	}

	v := res.GetBrowseHomeData()
	if v == nil {
		return SearchView{}, errors.New("mangoplus: unexpected nil search view")
	}

	return searchViewFromProto(v), nil
}

type RankingType string

const (
	RankingTypeHottest   RankingType = "hottest"
	RankingTypeTrending  RankingType = "trending"
	RankingTypeCompleted RankingType = "completed"
)

func rankingTypeFromProto(pb proto.RankingTabType) RankingType {
	val, ok := proto.RankingTabType_name[int32(pb)]
	if !ok {
		return ""
	}
	return RankingType(strings.ToLower(val))
}

type TitleRankingViewV2 struct {
	Banners      []Banner
	UpdatedAt    time.Time
	RankedTitles []TitleRankingGroup
}

func titleRankingViewV2FromProto(pb *proto.RankingData) TitleRankingViewV2 {
	return TitleRankingViewV2{
		Banners:      slicex.Map(pb.GetRankingBanners(), bannerFromProto),
		UpdatedAt:    timex.Unix(int64(pb.GetTimestamp())),
		RankedTitles: slicex.Map(pb.GetRankingItems(), titleRankingGroupFromProto),
	}
}

type TitleRankingGroup struct {
	OriginalTitleID int
	Titles          []Title
	Score           int
}

func titleRankingGroupFromProto(pb *proto.RankingItem) TitleRankingGroup {
	return TitleRankingGroup{
		OriginalTitleID: int(pb.GetTitleId()),
		Titles:          slicex.Map(pb.GetTitles(), titleFromProto),
		Score:           int(pb.GetViewCount()),
	}
}

func (t *TitleListService) RankingV2(ctx context.Context, typ RankingType, lang Language) (TitleRankingViewV2, error) {
	clang, ok := LanguageToLang(lang)
	if !ok {
		return TitleRankingViewV2{}, fmt.Errorf("mangoplus: unsupported language %q", lang)
	}

	u := t.client.baseURL.JoinPath("/title_list/rankingV2")

	uParams := englishParams()
	uParams.Set("clang", string(clang))
	uParams.Set("type", string(typ))
	u.RawQuery = uParams.Encode()

	req, err := t.client.NewRequest(ctx, http.MethodGet, u.String())
	if err != nil {
		return TitleRankingViewV2{}, err
	}

	res, err := t.client.protoDo(req)
	if err != nil {
		return TitleRankingViewV2{}, err
	}

	v := res.GetRankingData()
	if v == nil {
		return TitleRankingViewV2{}, errors.New("mangoplus: unexpected nil title ranking view")
	}

	return titleRankingViewV2FromProto(v), nil
}

// Favorites returns the titles the account has favorited, most recently added first.
func (t *TitleListService) Favorites(ctx context.Context) ([]Title, error) {
	req, err := t.client.NewRequest(ctx, http.MethodGet, "/title_list/bookmark")
	if err != nil {
		return nil, err
	}

	res, err := t.client.protoDo(req)
	if err != nil {
		return nil, err
	}

	v := res.GetFavoritesData()
	if v == nil {
		return nil, errors.New("mangoplus: unexpected nil favorites")
	}

	return slicex.Map(v.GetTitles(), titleFromProto), nil
}

// AddFavorite adds a title to the account's favorites. MangaPlus also reports
// success for a title that is already a favorite or does not exist.
func (t *TitleListService) AddFavorite(ctx context.Context, titleID int) error {
	return t.updateFavorite(ctx, http.MethodPut, titleID)
}

// RemoveFavorite removes a title from the account's favorites. MangaPlus also
// reports success for a title that is not a favorite.
func (t *TitleListService) RemoveFavorite(ctx context.Context, titleID int) error {
	return t.updateFavorite(ctx, http.MethodDelete, titleID)
}

func (t *TitleListService) updateFavorite(ctx context.Context, method string, titleID int) error {
	u := t.client.baseURL.JoinPath("/title_list/bookmark")

	uParams := url.Values{}
	uParams.Set("title_id", strconv.Itoa(titleID))
	u.RawQuery = uParams.Encode()

	req, err := t.client.NewRequest(ctx, method, u.String())
	if err != nil {
		return err
	}

	_, err = t.client.protoDo(req)
	return err
}

// History returns the titles the account has read, in every language, most
// recently read first. MangaPlus records a title when [MangaService.ViewChapter]
// is called for one of its chapters.
func (t *TitleListService) History(ctx context.Context) ([]Title, error) {
	u := t.client.baseURL.JoinPath("/title_list/history")
	u.RawQuery = englishParams().Encode()

	req, err := t.client.NewRequest(ctx, http.MethodGet, u.String())
	if err != nil {
		return nil, err
	}

	res, err := t.client.protoDo(req)
	if err != nil {
		return nil, err
	}

	v := res.GetHistoryData()
	if v == nil {
		return nil, errors.New("mangoplus: unexpected nil history")
	}

	return slicex.Map(v.GetTitles(), titleFromProto), nil
}
