package mangoplus

import "github.com/raf555/mangoplus/internal/proto"

type Label struct {
	Code        LabelCode
	Description string
}

func labelFromProto(pb *proto.Label) Label {
	return Label{
		Code:        labelCodeFromProto(pb.GetLabel()),
		Description: pb.GetDescription(),
	}
}

type LabelCode string

const (
	LabelCodeWJ       LabelCode = "WJ"
	LabelCodeSQ       LabelCode = "SQ"
	LabelCodeVJ       LabelCode = "VJ"
	LabelCodeYJ       LabelCode = "YJ"
	LabelCodeJPlus    LabelCode = "J_PLUS"
	LabelCodeRevival  LabelCode = "REVIVAL"
	LabelCodeCreators LabelCode = "CREATORS"
	LabelCodeMEE      LabelCode = "MEE"
	LabelCodeTYJ      LabelCode = "TYJ"
	LabelCodeOthers   LabelCode = "OTHERS"
	LabelCodeSKJ      LabelCode = "SKJ"
	LabelCodeGiga     LabelCode = "GIGA"
	LabelCodeUJ       LabelCode = "UJ"
	LabelCodeDX       LabelCode = "DX"
)

func labelCodeFromProto(pb proto.Label_LabelCodes) LabelCode {
	val, ok := proto.Label_LabelCodes_name[int32(pb)]
	if !ok {
		return ""
	}
	return LabelCode(val)
}

type LabelV2 struct {
	ID       int
	ImageURL string
}

func labelV2FromProto(pb *proto.TitleLabel) LabelV2 {
	return LabelV2{
		ID:       int(pb.GetLabelId()),
		ImageURL: pb.GetImageUrl(),
	}
}
