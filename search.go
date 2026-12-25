package mangoplus

import (
	"github.com/raf555/mangoplus/internal/proto"
	"github.com/raf555/mangoplus/internal/slicex"
)

type SearchView struct {
	TopBanners     []Banner
	AllTags        []Tag
	AllTitlesGroup []AllTitlesGroupV2
	Contents       []SearchViewContents
}

func searchViewFromProto(pb *proto.BrowseHomeData) SearchView {
	return SearchView{
		TopBanners:     slicex.Map(pb.GetBanners(), bannerFromProto),
		AllTags:        slicex.Map(pb.GetTags(), tagFromProto),
		AllTitlesGroup: slicex.Map(pb.GetLocalizedTitleContainers(), allTitlesGroupV2FromProto),
		Contents:       slicex.Map(pb.GetBrowseContents(), searchViewContentsFromProto),
	}
}

type SearchViewContents struct {
	Banner          *Banner
	TitleList       *TitleList
	ChapterPageList *ChapterPageList
}

func searchViewContentsFromProto(pb *proto.BrowseHomeData_BrowseContent) SearchViewContents {
	c := SearchViewContents{}
	if b := pb.GetBanner(); b != nil {
		c.Banner = new(bannerFromProto(b))
	}
	if tl := pb.GetTitleListSection(); tl != nil {
		c.TitleList = new(titleListFromProto(tl))
	}
	if cpl := pb.GetChapterPreviewSection(); cpl != nil {
		c.ChapterPageList = new(chapterPageListFromProto(cpl))
	}
	return c
}

type TitleList struct {
	ListName       string
	FeaturedTitles []Title
}

func titleListFromProto(pb *proto.TitleListSection) TitleList {
	return TitleList{
		ListName:       pb.GetSectionName(),
		FeaturedTitles: slicex.Map(pb.GetTitles(), titleFromProto),
	}
}

type ChapterPageList struct {
	ListName     string
	ChapterPages []ChapterPages
}

func chapterPageListFromProto(pb *proto.ChapterPreviewSection) ChapterPageList {
	return ChapterPageList{
		ListName:     pb.GetSectionName(),
		ChapterPages: slicex.Map(pb.GetChapterPreviewTitles(), chapterPagesFromProto),
	}
}

type ChapterPages struct {
	ChapterID        int
	TitleID          int
	Name             string
	Author           string
	FavoriteImageURL string
	Pages            []MangaPage
}

func chapterPagesFromProto(pb *proto.ChapterPreviewTitle) ChapterPages {
	pages := make([]MangaPage, 0, len(pb.GetPages()))
	for _, p := range pb.GetPages() {
		if mp := p.GetMagaPage(); mp != nil {
			pages = append(pages, mangaPageFromProto(mp))
		}
	}

	return ChapterPages{
		ChapterID:        int(pb.GetChapterId()),
		TitleID:          int(pb.GetTitleId()),
		Name:             pb.GetTitleName(),
		Author:           pb.GetAuthorName(),
		FavoriteImageURL: pb.GetThumbnailUrl(),
		Pages:            pages,
	}
}
