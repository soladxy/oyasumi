package controller

// AMapTileRequest 瓦片请求参数，支持路径参数或查询参数。
type AMapTileRequest struct {
	// Style 瓦片样式。
	Style string `uri:"style" query:"style"`
	// Z 缩放级别。
	Z string `uri:"z" query:"z"`
	// X 瓦片横坐标。
	X string `uri:"x" query:"x"`
	// Y 瓦片纵坐标。
	Y string `uri:"y" query:"y"`
}
