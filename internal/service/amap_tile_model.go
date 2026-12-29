package service

// TileStyle 表示瓦片样式（各图层的组合方式）。
type TileStyle string

const (
	// TileStyleStd 标准底图 + 路网 + 路况。
	TileStyleStd TileStyle = "std"
	// TileStyleSat 卫星底图 + 路网 + 路况。
	TileStyleSat TileStyle = "sat"
	// TileStyleWebRD 仅标准底图。
	TileStyleWebRD TileStyle = "webrd"
	// TileStyleWebST 仅卫星底图。
	TileStyleWebST TileStyle = "webst"
	// TileStyleRoad 仅路网图层。
	TileStyleRoad TileStyle = "road"
	// TileStyleTraffic 仅路况图层。
	TileStyleTraffic TileStyle = "traffic"
)

// TileLayer 表示高德瓦片图层。
type TileLayer string

const (
	// TileLayerWebRD 标准底图图层。
	TileLayerWebRD TileLayer = "webrd"
	// TileLayerWebST 卫星底图图层。
	TileLayerWebST TileLayer = "webst"
	// TileLayerRoad 路网图层。
	TileLayerRoad TileLayer = "road"
	// TileLayerTraffic 路况图层。
	TileLayerTraffic TileLayer = "traffic"
)

type TileResult struct {
	Data   []byte
	MaxAge int
}
