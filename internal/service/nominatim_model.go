package service

import "encoding/json"

type NominatimSearchParams struct {
	Query   string
	Limit   int
	Viewbox *NominatimViewbox
	Bounded bool
}

type NominatimViewbox struct {
	Left   float64
	Top    float64
	Right  float64
	Bottom float64
}

type NominatimStatus struct {
	Status          int    `json:"status"`
	Message         string `json:"message"`
	DataUpdated     string `json:"data_updated"`
	SoftwareVersion string `json:"software_version"`
	DatabaseVersion string `json:"database_version"`
}

type NominatimPlace struct {
	PlaceID          int64            `json:"place_id"`
	Licence          string           `json:"licence"`
	OSMType          string           `json:"osm_type"`
	OSMID            int64            `json:"osm_id"`
	BoundingBox      []string         `json:"boundingbox"`
	Lat              string           `json:"lat"`
	Lon              string           `json:"lon"`
	DisplayName      string           `json:"display_name"`
	Name             string           `json:"name"`
	Class            string           `json:"class"`
	Type             string           `json:"type"`
	Importance       float64          `json:"importance"`
	AddressType      string           `json:"addresstype"`
	Address          NominatimAddress `json:"address"`
	Source           string           `json:"source"`
	CoordinateSystem string           `json:"coordinate_system"`
}

// NominatimAddress 是地址详情的封闭接口，仅由本包内的三种地址结构实现。
type NominatimAddress interface {
	isNominatimAddress()
}

type poiAddress struct {
	Name        string `json:"name"`
	Road        string `json:"road"`
	Suburb      string `json:"suburb"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}

func (poiAddress) isNominatimAddress() {}

type geocodeAddress struct {
	Name        string `json:"name"`
	Suburb      string `json:"suburb"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}

func (geocodeAddress) isNominatimAddress() {}

type reverseAddress struct {
	Name        string `json:"name"`
	Suburb      string `json:"suburb"`
	Town        string `json:"town"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}

func (reverseAddress) isNominatimAddress() {}

type levelClass struct {
	Class      string
	Type       string
	Importance float64
}

type amapStatus struct {
	Status   flexString `json:"status"`
	Info     flexString `json:"info"`
	Infocode flexString `json:"infocode"`
}

func (s amapStatus) isOK() bool {
	return s.Status == "1"
}

type amapPlaceTextResponse struct {
	amapStatus
	Pois []amapPOI `json:"pois"`
}

type amapGeocodeResponse struct {
	amapStatus
	Geocodes []amapGeocode `json:"geocodes"`
}

type amapRegeoResponse struct {
	amapStatus
	Regeocode *amapRegeocode `json:"regeocode"`
}

type amapPOI struct {
	ID       flexString `json:"id"`
	Name     flexString `json:"name"`
	Type     flexString `json:"type"`
	Address  flexString `json:"address"`
	Location flexString `json:"location"`
	Adname   flexString `json:"adname"`
	Cityname flexString `json:"cityname"`
	Pname    flexString `json:"pname"`
}

type amapGeocode struct {
	FormattedAddress flexString `json:"formatted_address"`
	Province         flexString `json:"province"`
	City             flexString `json:"city"`
	CityCode         flexString `json:"citycode"`
	District         flexString `json:"district"`
	Location         flexString `json:"location"`
	Level            flexString `json:"level"`
}

type amapRegeocode struct {
	FormattedAddress flexString            `json:"formatted_address"`
	AddressComponent *amapAddressComponent `json:"addressComponent"`
}

type amapAddressComponent struct {
	Province flexString `json:"province"`
	City     flexString `json:"city"`
	District flexString `json:"district"`
	Township flexString `json:"township"`
}

// flexString 兼容高德返回字符串、数组或带 name 字段对象的情况。
type flexString string

func (s flexString) String() string {
	return string(s)
}

func (s *flexString) UnmarshalJSON(data []byte) error {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*s = flexString(cleanValue(v))
	return nil
}

func cleanValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []any:
		if len(val) == 0 {
			return ""
		}
		return cleanValue(val[0])
	case map[string]any:
		if name, ok := val["name"].(string); ok {
			return name
		}
		return ""
	default:
		return ""
	}
}
