package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/imroc/req/v3"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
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

// placeCandidate 是搜索过程中的内部条目，缓存数值坐标避免反复解析字符串。
type placeCandidate struct {
	place *NominatimPlace
	lat   float64
	lon   float64
}

func logAMapStatus(ctx context.Context, endpoint string, status amapStatus) {
	logger.WithContext(ctx).Warnf(
		"amap %s failed: %s (%s)",
		endpoint,
		status.Info.String(),
		status.Infocode.String(),
	)
}

func (s *nominatimService) Search(ctx context.Context, params NominatimSearchParams) ([]*NominatimPlace, error) {
	poiCandidates, err := s.searchPOIs(ctx, params.Query, params.Limit)
	if err != nil {
		return nil, err
	}

	geoCandidates, err := s.searchGeocodes(ctx, params.Query)
	if err != nil {
		return nil, err
	}

	candidates := mergeCandidates(poiCandidates, geoCandidates)
	if params.Viewbox != nil {
		candidates = applyViewbox(candidates, *params.Viewbox, params.Bounded)
	}
	if len(candidates) > params.Limit {
		candidates = candidates[:params.Limit]
	}
	return placesFromCandidates(candidates), nil
}

func mergeCandidates(pois, geocodes []placeCandidate) []placeCandidate {
	merged := make([]placeCandidate, 0, len(pois)+len(geocodes))
	seenIDs := make(map[int64]struct{}, len(pois))
	for _, candidate := range pois {
		if _, exists := seenIDs[candidate.place.PlaceID]; exists {
			continue
		}
		seenIDs[candidate.place.PlaceID] = struct{}{}
		merged = append(merged, candidate)
	}
	for _, candidate := range geocodes {
		if hasNearbyCandidate(merged, candidate.lat, candidate.lon) {
			continue
		}
		merged = append(merged, candidate)
	}
	return merged
}

func applyViewbox(candidates []placeCandidate, vb NominatimViewbox, bounded bool) []placeCandidate {
	left, top, right, bottom := normalizeViewbox(vb)
	if bounded {
		filtered := make([]placeCandidate, 0, len(candidates))
		for _, candidate := range candidates {
			if candidate.lon >= left && candidate.lon <= right &&
				candidate.lat >= bottom && candidate.lat <= top {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	cx := (left + right) / 2
	cy := (top + bottom) / 2
	sort.SliceStable(candidates, func(i, j int) bool {
		di := math.Hypot(candidates[i].lon-cx, candidates[i].lat-cy)
		dj := math.Hypot(candidates[j].lon-cx, candidates[j].lat-cy)
		return di < dj
	})
	return candidates
}

func placesFromCandidates(candidates []placeCandidate) []*NominatimPlace {
	places := make([]*NominatimPlace, len(candidates))
	for i, candidate := range candidates {
		places[i] = candidate.place
	}
	return places
}

func (s *nominatimService) searchPOIs(ctx context.Context, q string, limit int) ([]placeCandidate, error) {
	var data amapPlaceTextResponse
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"keywords":   q,
			"offset":     strconv.Itoa(min(25, max(limit, 10))),
			"page":       "1",
			"extensions": "base",
		}).
		Get("/place/text")
	if err != nil {
		return nil, fmt.Errorf("place/text: %w", err)
	}
	if err := resp.UnmarshalJson(&data); err != nil {
		return nil, fmt.Errorf("place/text: %w", err)
	}
	if !data.isOK() {
		logAMapStatus(ctx, "place/text", data.amapStatus)
		return nil, nil
	}

	candidates := make([]placeCandidate, 0, len(data.Pois))
	for i := range data.Pois {
		if candidate := poiToNominatim(&data.Pois[i]); candidate != nil {
			candidates = append(candidates, *candidate)
		}
	}
	return candidates, nil
}

func (s *nominatimService) searchGeocodes(ctx context.Context, q string) ([]placeCandidate, error) {
	var data amapGeocodeResponse
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"address": q,
			"output":  "JSON",
		}).
		Get("/geocode/geo")
	if err != nil {
		return nil, fmt.Errorf("geocode/geo: %w", err)
	}
	if err := resp.UnmarshalJson(&data); err != nil {
		return nil, fmt.Errorf("geocode/geo: %w", err)
	}
	if !data.isOK() {
		logAMapStatus(ctx, "geocode/geo", data.amapStatus)
		return nil, nil
	}

	candidates := make([]placeCandidate, 0, len(data.Geocodes))
	for i := range data.Geocodes {
		if candidate := geocodeToNominatim(&data.Geocodes[i]); candidate != nil {
			candidates = append(candidates, *candidate)
		}
	}
	return candidates, nil
}

func normalizeViewbox(vb NominatimViewbox) (left, top, right, bottom float64) {
	left, top, right, bottom = vb.Left, vb.Top, vb.Right, vb.Bottom
	if left > right {
		left, right = right, left
	}
	if bottom > top {
		bottom, top = top, bottom
	}
	return left, top, right, bottom
}

func hasNearbyCandidate(candidates []placeCandidate, lat, lon float64) bool {
	for _, candidate := range candidates {
		if math.Abs(candidate.lat-lat) < 0.0005 && math.Abs(candidate.lon-lon) < 0.0005 {
			return true
		}
	}
	return false
}

func (s *nominatimService) Reverse(ctx context.Context, lat, lon float64) (*NominatimPlace, error) {
	location := fmt.Sprintf("%.6f,%.6f", lon, lat)
	var data amapRegeoResponse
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
	if err := resp.UnmarshalJson(&data); err != nil {
		return nil, fmt.Errorf("regeo: %w", err)
	}
	if !data.isOK() {
		return nil, fmt.Errorf("regeo: %s (%s)", data.Info, data.Infocode)
	}

	var addr string
	var comp *amapAddressComponent
	if rg := data.Regeocode; rg != nil {
		addr = rg.FormattedAddress.String()
		comp = rg.AddressComponent
	}
	if addr == "" {
		return nil, nil
	}

	province, city, district, township := "", "", "", ""
	if comp != nil {
		province = comp.Province.String()
		city = comp.City.String()
		district = comp.District.String()
		township = comp.Township.String()
	}
	city = firstNonEmpty(city, province)
	name := firstNonEmpty(township, district, city)

	p := placeID("regeo", location)
	return &NominatimPlace{
		PlaceID:     p,
		Licence:     amapLicence,
		OSMType:     "node",
		OSMID:       p % 1000000000,
		BoundingBox: bbox(lon, lat, 0.002),
		Lat:         formatCoord(lat),
		Lon:         formatCoord(lon),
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func parseLocation(location string) (lon, lat float64, ok bool) {
	parts := strings.Split(location, ",")
	if len(parts) < 2 {
		return 0, 0, false
	}
	lon, ok = parseFiniteNumber(parts[0])
	if !ok {
		return 0, 0, false
	}
	lat, ok = parseFiniteNumber(parts[1])
	if !ok {
		return 0, 0, false
	}
	return lon, lat, true
}

func parseFiniteNumber(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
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

var unknownLevelClass = levelClass{Class: "place", Type: "unknown", Importance: 0.3}

func levelClassFor(level string) levelClass {
	if lc, ok := levelMap[level]; ok {
		return lc
	}
	return unknownLevelClass
}

func placeID(parts ...string) int64 {
	sum := md5.Sum([]byte(strings.Join(parts, "|")))
	h := hex.EncodeToString(sum[:])[:12]
	n, err := strconv.ParseInt(h, 16, 64)
	if err != nil {
		panic(fmt.Sprintf("invalid place id hash %q: %v", h, err))
	}
	return n
}

func bbox(lon, lat, d float64) []string {
	return []string{
		formatCoord(lat - d),
		formatCoord(lat + d),
		formatCoord(lon - d),
		formatCoord(lon + d),
	}
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func classifyPOIType(typeStr string) (class, typ string, importance float64) {
	rawParts := strings.Split(typeStr, ";")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "place", "poi", 0.4
	}
	importance = 0.5
	if len(parts) >= 3 {
		importance = 0.55
	}
	return "amenity", parts[len(parts)-1], importance
}

func dedupeNonEmpty(values ...string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

func joinNonEmpty(sep string, values ...string) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, sep)
}

func poiToNominatim(poi *amapPOI) *placeCandidate {
	lon, lat, ok := parseLocation(poi.Location.String())
	if !ok {
		return nil
	}
	name := poi.Name.String()
	addr := poi.Address.String()
	district := poi.Adname.String()
	city := poi.Cityname.String()
	prov := poi.Pname.String()

	cls, typ, importance := classifyPOIType(poi.Type.String())
	pid := poi.ID.String()
	if pid == "" {
		pid = formatNumber(lon) + "," + formatNumber(lat)
	}
	p := placeID("poi", pid)
	return &placeCandidate{
		lat: lat,
		lon: lon,
		place: &NominatimPlace{
			PlaceID:     p,
			Licence:     amapLicence,
			OSMType:     "node",
			OSMID:       p % 1000000000,
			BoundingBox: bbox(lon, lat, 0.0015),
			Lat:         formatCoord(lat),
			Lon:         formatCoord(lon),
			DisplayName: strings.Join(dedupeNonEmpty(name, addr, district, city, prov), ", "),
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
		},
	}
}

func geocodeToNominatim(g *amapGeocode) *placeCandidate {
	lon, lat, ok := parseLocation(g.Location.String())
	if !ok {
		return nil
	}
	formatted := g.FormattedAddress.String()
	district := g.District.String()
	city := firstNonEmpty(g.City.String(), g.CityCode.String())
	prov := g.Province.String()
	lc := levelClassFor(g.Level.String())

	name := district
	if formatted != "" {
		name = strings.SplitN(formatted, ",", 2)[0]
	}
	displayName := formatted
	if displayName == "" {
		displayName = joinNonEmpty(", ", name, district, city, prov)
	}

	p := placeID("geo", formatNumber(lon)+","+formatNumber(lat))
	return &placeCandidate{
		lat: lat,
		lon: lon,
		place: &NominatimPlace{
			PlaceID:     p,
			Licence:     amapLicence,
			OSMType:     "node",
			OSMID:       p % 1000000000,
			BoundingBox: bbox(lon, lat, 0.004),
			Lat:         formatCoord(lat),
			Lon:         formatCoord(lon),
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
		},
	}
}
