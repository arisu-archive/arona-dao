package stage

import (
	"encoding/json"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type GroundCommandChangeGroundNodeType struct {
	GroundCommandBase
	ShapeType                    AreaShapeType           `json:"ShapeType"`
	Position                     Vector3                 `json:"Position"`
	Rect                         *RectData               `json:"Rect"`
	Circle                       *CircleData             `json:"Circle"`
	GroundNodeTypeToChange       flatdata.GroundNodeType `json:"GroundNodeTypeToChange"`
	IsResetToOriginal            bool                    `json:"IsResetToOriginal"`
	IsRecalculateGroundNodeLayer bool                    `json:"IsRecalculateGroundNodeLayer"`
}

func (*GroundCommandChangeGroundNodeType) isGroundCommand() {}

func (v GroundCommandChangeGroundNodeType) MarshalJSON() ([]byte, error) {
	type alias GroundCommandChangeGroundNodeType
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandChangeGroundNodeType",
		alias:              alias(v),
	})
}
