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
	PlaceID          int64    `json:"place_id"`
	Licence          string   `json:"licence"`
	OSMType          string   `json:"osm_type"`
	OSMID            int64    `json:"osm_id"`
	BoundingBox      []string `json:"boundingbox"`
	Lat              string   `json:"lat"`
	Lon              string   `json:"lon"`
	DisplayName      string   `json:"display_name"`
	Name             string   `json:"name"`
	Class            string   `json:"class"`
	Type             string   `json:"type"`
	Importance       float64  `json:"importance"`
	AddressType      string   `json:"addresstype"`
	Address          any      `json:"address"`
	Source           string   `json:"source"`
	CoordinateSystem string   `json:"coordinate_system"`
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

type geocodeAddress struct {
	Name        string `json:"name"`
	Suburb      string `json:"suburb"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}

type reverseAddress struct {
	Name        string `json:"name"`
	Suburb      string `json:"suburb"`
	Town        string `json:"town"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}

type levelClass struct {
	Class      string
	Type       string
	Importance float64
}

type amapAPIResponse struct {
	Status    flexString     `json:"status"`
	Info      flexString     `json:"info"`
	Infocode  flexString     `json:"infocode"`
	Pois      []amapPOI      `json:"pois"`
	Geocodes  []amapGeocode  `json:"geocodes"`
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
		if first, ok := val[0].(string); ok {
			return first
		}
		return ""
	case map[string]any:
		if name, ok := val["name"].(string); ok {
			return name
		}
		return ""
	default:
		return ""
	}
}
