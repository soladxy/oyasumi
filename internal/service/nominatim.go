package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/imroc/req/v3"
)

const (
	amapLicence = "Data © 高德地图 AutoNavi, translated by amap-nominatim proxy"
)

type NominatimService interface {
	Status() NominatimStatus
	Search(ctx context.Context, params NominatimSearchParams) ([]*NominatimPlace, error)
	// Reverse 未找到地址时返回 (nil, nil)。
	Reverse(ctx context.Context, lat, lon float64) (*NominatimPlace, error)
}

type nominatimService struct {
	client *req.Client
}

func NewNominatimService(client *req.Client) NominatimService {
	return &nominatimService{client: client}
}

func (s *nominatimService) Status() NominatimStatus {
	return NominatimStatus{
		Status:          0,
		Message:         "OK",
		DataUpdated:     "",
		SoftwareVersion: "oyasumi",
		DatabaseVersion: "",
	}
}

func (s *nominatimService) Search(ctx context.Context, params NominatimSearchParams) ([]*NominatimPlace, error) {
	q := params.Query
	out := make([]*NominatimPlace, 0)
	errMsg := ""
	fatal := false

	var placeResp amapAPIResponse
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"keywords":   q,
			"offset":     strconv.Itoa(min(25, max(params.Limit, 10))),
			"page":       "1",
			"extensions": "base",
		}).
		Get("/place/text")
	if err != nil {
		return nil, fmt.Errorf("place/text: %w", err)
	}
	if err := resp.UnmarshalJson(&placeResp); err != nil {
		return nil, fmt.Errorf("place/text: %w", err)
	}
	if string(placeResp.Status) != "1" {
		errMsg = fmt.Sprintf("place/text: %s (%s)", placeResp.Info, placeResp.Infocode)
		fatal = fatal || strings.HasPrefix(string(placeResp.Infocode), "10")
	}
	for i := range placeResp.Pois {
		item := poiToNominatim(&placeResp.Pois[i])
		if item == nil {
			continue
		}
		if !containsPlaceID(out, item.PlaceID) {
			out = append(out, item)
		}
	}

	var geoResp amapAPIResponse
	resp, err = s.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"address": q,
			"output":  "JSON",
		}).
		Get("/geocode/geo")
	if err != nil {
		return nil, fmt.Errorf("geocode/geo: %w", err)
	}
	if err := resp.UnmarshalJson(&geoResp); err != nil {
		return nil, fmt.Errorf("geocode/geo: %w", err)
	}
	if string(geoResp.Status) != "1" && len(out) == 0 {
		if errMsg == "" {
			errMsg = fmt.Sprintf("geocode/geo: %s (%s)", geoResp.Info, geoResp.Infocode)
		}
		fatal = fatal || strings.HasPrefix(string(geoResp.Infocode), "10")
	}
	for i := range geoResp.Geocodes {
		item := geocodeToNominatim(&geoResp.Geocodes[i])
		if item == nil {
			continue
		}
		dup := false
		for _, existing := range out {
			if math.Abs(parseNum(existing.Lat)-parseNum(item.Lat)) < 0.0005 &&
				math.Abs(parseNum(existing.Lon)-parseNum(item.Lon)) < 0.0005 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, item)
		}
	}

	final := out
	if params.Viewbox != nil {
		left, top, right, bottom := params.Viewbox.Left, params.Viewbox.Top, params.Viewbox.Right, params.Viewbox.Bottom
		if left > right {
			left, right = right, left
		}
		if bottom > top {
			bottom, top = top, bottom
		}
		cx := (left + right) / 2
		cy := (top + bottom) / 2
		if params.Bounded {
			filtered := make([]*NominatimPlace, 0, len(final))
			for _, item := range final {
				lon := parseNum(item.Lon)
				lat := parseNum(item.Lat)
				if lon >= left && lon <= right && lat >= bottom && lat <= top {
					filtered = append(filtered, item)
				}
			}
			final = filtered
		}
		sort.SliceStable(final, func(i, j int) bool {
			di := math.Hypot(parseNum(final[i].Lon)-cx, parseNum(final[i].Lat)-cy)
			dj := math.Hypot(parseNum(final[j].Lon)-cx, parseNum(final[j].Lat)-cy)
			return di < dj
		})
	}

	if fatal && len(final) == 0 {
		return nil, errors.New(errMsg)
	}
	if len(final) > params.Limit {
		final = final[:params.Limit]
	}
	return final, nil
}

func (s *nominatimService) Reverse(ctx context.Context, lat, lon float64) (*NominatimPlace, error) {
	location := fmt.Sprintf("%.6f,%.6f", lon, lat)
	var r amapAPIResponse
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"location":   location,
			"extensions": "base",
			"output":     "JSON",
		}).
		Get("/geocode/regeo")
	if err != nil {
		return nil, fmt.Errorf("regeo: %w", err)
	}
	if err := resp.UnmarshalJson(&r); err != nil {
		return nil, fmt.Errorf("regeo: %w", err)
	}
	if string(r.Status) != "1" {
		return nil, fmt.Errorf("regeo: %s (%s)", r.Info, r.Infocode)
	}

	var rg *amapRegeocode
	if r.Regeocode != nil {
		rg = r.Regeocode
	}
	addr := ""
	var comp *amapAddressComponent
	if rg != nil {
		addr = string(rg.FormattedAddress)
		comp = rg.AddressComponent
	}
	if addr == "" {
		return nil, nil
	}

	province, city, district, township := "", "", "", ""
	if comp != nil {
		province = string(comp.Province)
		city = string(comp.City)
		district = string(comp.District)
		township = string(comp.Township)
	}
	if city == "" {
		city = province
	}
	name := township
	if name == "" {
		name = district
	}
	if name == "" {
		name = city
	}

	p := placeID("regeo", location)
	return &NominatimPlace{
		PlaceID:     p,
		Licence:     amapLicence,
		OSMType:     "node",
		OSMID:       p % 1000000000,
		BoundingBox: bbox(lon, lat, 0.002),
		Lat:         strconv.FormatFloat(lat, 'f', 6, 64),
		Lon:         strconv.FormatFloat(lon, 'f', 6, 64),
		DisplayName: addr,
		Name:        name,
		Class:       "place",
		Type:        "address",
		Importance:  0.4,
		AddressType: "place",
		Address: reverseAddress{
			Name:        name,
			Suburb:      district,
			Town:        township,
			City:        city,
			State:       province,
			Country:     "中国",
			CountryCode: "cn",
		},
		Source:           "amap_regeo",
		CoordinateSystem: "GCJ-02",
	}, nil
}

func containsPlaceID(items []*NominatimPlace, id int64) bool {
	for _, item := range items {
		if item.PlaceID == id {
			return true
		}
	}
	return false
}

func parseNum(s string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return n
}

var levelMap = map[string]levelClass{
	"国家":     {"boundary", "administrative", 0.9},
	"省":      {"boundary", "administrative", 0.8},
	"市":      {"place", "city", 0.75},
	"区县":     {"place", "county", 0.7},
	"开发区":    {"place", "locality", 0.6},
	"乡镇":     {"place", "town", 0.6},
	"村庄":     {"place", "village", 0.5},
	"兴趣点":    {"amenity", "point_of_interest", 0.5},
	"门牌号":    {"place", "house_number", 0.4},
	"道路":     {"highway", "road", 0.5},
	"道路交叉路口": {"highway", "crossing", 0.4},
	"公交站台":   {"highway", "bus_stop", 0.4},
	"地铁站":    {"railway", "subway", 0.5},
	"未知":     {"place", "unknown", 0.3},
}

func placeID(parts ...string) int64 {
	sum := md5.Sum([]byte(strings.Join(parts, "|")))
	h := hex.EncodeToString(sum[:])[:12]
	n, _ := strconv.ParseInt(h, 16, 64)
	return n
}

func bbox(lon, lat, d float64) []string {
	return []string{
		strconv.FormatFloat(lat-d, 'f', 6, 64),
		strconv.FormatFloat(lat+d, 'f', 6, 64),
		strconv.FormatFloat(lon-d, 'f', 6, 64),
		strconv.FormatFloat(lon+d, 'f', 6, 64),
	}
}

func classifyFromType(typeStr string) (string, string, float64) {
	raw := strings.Split(typeStr, ";")
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "place", "poi", 0.4
	}
	importance := 0.5
	if len(parts) >= 3 {
		importance = 0.55
	}
	return "poi", parts[len(parts)-1], importance
}

func poiToNominatim(poi *amapPOI) *NominatimPlace {
	loc := string(poi.Location)
	if !strings.Contains(loc, ",") {
		return nil
	}
	parts := strings.Split(loc, ",")
	lon := parseNum(parts[0])
	lat := parseNum(parts[1])
	name := string(poi.Name)
	addr := string(poi.Address)
	district := string(poi.Adname)
	city := string(poi.Cityname)
	prov := string(poi.Pname)
	bits := []string{name}
	for _, b := range []string{addr, district, city, prov} {
		if b == "" {
			continue
		}
		found := false
		for _, existing := range bits {
			if existing == b {
				found = true
				break
			}
		}
		if !found {
			bits = append(bits, b)
		}
	}
	displayBits := make([]string, 0, len(bits))
	for _, b := range bits {
		if b != "" {
			displayBits = append(displayBits, b)
		}
	}

	cls, typ, importance := classifyFromType(string(poi.Type))
	if cls == "poi" {
		cls = "amenity"
	}
	pid := string(poi.ID)
	if pid == "" {
		pid = formatNumber(lon) + "," + formatNumber(lat)
	}
	p := placeID("poi", pid)
	return &NominatimPlace{
		PlaceID:     p,
		Licence:     amapLicence,
		OSMType:     "node",
		OSMID:       p % 1000000000,
		BoundingBox: bbox(lon, lat, 0.0015),
		Lat:         strconv.FormatFloat(lat, 'f', 6, 64),
		Lon:         strconv.FormatFloat(lon, 'f', 6, 64),
		DisplayName: strings.Join(displayBits, ", "),
		Name:        name,
		Class:       cls,
		Type:        typ,
		Importance:  importance,
		AddressType: typ,
		Address: poiAddress{
			Name:        name,
			Road:        addr,
			Suburb:      district,
			City:        city,
			State:       prov,
			Country:     "中国",
			CountryCode: "cn",
		},
		Source:           "amap_poi",
		CoordinateSystem: "GCJ-02",
	}
}

func geocodeToNominatim(g *amapGeocode) *NominatimPlace {
	loc := string(g.Location)
	if !strings.Contains(loc, ",") {
		return nil
	}
	parts := strings.Split(loc, ",")
	lon := parseNum(parts[0])
	lat := parseNum(parts[1])
	formatted := string(g.FormattedAddress)
	district := string(g.District)
	city := string(g.City)
	if city == "" {
		city = string(g.CityCode)
	}
	prov := string(g.Province)
	level := string(g.Level)
	if level == "" {
		level = "未知"
	}
	lc, ok := levelMap[level]
	if !ok {
		lc = levelMap["未知"]
	}
	name := district
	if formatted != "" {
		name = strings.SplitN(formatted, ",", 2)[0]
	}
	displayName := formatted
	if displayName == "" {
		bits := make([]string, 0, 4)
		for _, b := range []string{name, district, city, prov} {
			if b != "" {
				bits = append(bits, b)
			}
		}
		displayName = strings.Join(bits, ", ")
	}
	p := placeID("geo", formatNumber(lon)+","+formatNumber(lat))
	return &NominatimPlace{
		PlaceID:     p,
		Licence:     amapLicence,
		OSMType:     "node",
		OSMID:       p % 1000000000,
		BoundingBox: bbox(lon, lat, 0.004),
		Lat:         strconv.FormatFloat(lat, 'f', 6, 64),
		Lon:         strconv.FormatFloat(lon, 'f', 6, 64),
		DisplayName: displayName,
		Name:        name,
		Class:       lc.Class,
		Type:        lc.Type,
		Importance:  lc.Importance,
		AddressType: lc.Type,
		Address: geocodeAddress{
			Name:        name,
			Suburb:      district,
			City:        city,
			State:       prov,
			Country:     "中国",
			CountryCode: "cn",
		},
		Source:           "amap_geocode",
		CoordinateSystem: "GCJ-02",
	}
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
