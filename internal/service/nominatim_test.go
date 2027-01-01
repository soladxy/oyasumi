package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/imroc/req/v3"
)

func newTestNominatimService(t *testing.T, mux *http.ServeMux) (*nominatimService, func()) {
	t.Helper()
	ts := httptest.NewServer(mux)
	svc := &nominatimService{client: req.C().SetBaseURL(ts.URL)}
	return svc, ts.Close
}

func TestNominatimServiceSearchMergeAndDedupe(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/place/text", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("keywords") != "西湖" || r.URL.Query().Get("offset") != "10" {
			http.Error(w, "unexpected query: "+r.URL.RawQuery, http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","pois":[
			{"id":"poi-1","name":"西湖","type":"风景名胜;风景名胜;国家级景点","address":"南山路","location":"120.150000,30.250000","adname":"西湖区","cityname":"杭州市","pname":"浙江省"},
			{"id":"poi-1","name":"重复西湖","type":"风景名胜","address":"南山路","location":"120.160000,30.260000","adname":"西湖区","cityname":"杭州市","pname":"浙江省"}
		]}`))
	})
	mux.HandleFunc("/geocode/geo", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("address") != "西湖" {
			http.Error(w, "unexpected address: "+r.URL.Query().Get("address"), http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","geocodes":[
			{"formatted_address":"浙江省杭州市西湖区","province":"浙江省","city":"杭州市","citycode":"0571","district":"西湖区","location":"120.150100,30.250100","level":"区县"},
			{"formatted_address":"浙江省杭州市上城区","province":"浙江省","city":"杭州市","citycode":"0571","district":"上城区","location":"120.200000,30.300000","level":"区县"}
		]}`))
	})
	svc, cleanup := newTestNominatimService(t, mux)
	defer cleanup()

	places, err := svc.Search(context.Background(), NominatimSearchParams{Query: "西湖", Limit: 10})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if len(places) != 2 {
		t.Fatalf("len(places) = %d, want 2", len(places))
	}

	poi := places[0]
	if poi.Source != "amap_poi" || poi.Name != "西湖" || poi.Class != "amenity" ||
		poi.Type != "国家级景点" || poi.Importance != 0.55 ||
		poi.DisplayName != "西湖, 南山路, 西湖区, 杭州市, 浙江省" {
		t.Fatalf("unexpected poi place: %+v", poi)
	}
	poiAddr, ok := poi.Address.(poiAddress)
	if !ok || poiAddr.Road != "南山路" || poiAddr.Suburb != "西湖区" {
		t.Fatalf("unexpected poi address: %#v", poi.Address)
	}

	geo := places[1]
	if geo.Source != "amap_geocode" || geo.Name != "浙江省杭州市上城区" ||
		geo.Class != "place" || geo.Type != "county" || geo.Importance != 0.7 {
		t.Fatalf("unexpected geocode place: %+v", geo)
	}
	geoAddr, ok := geo.Address.(geocodeAddress)
	if !ok || geoAddr.Suburb != "上城区" || geoAddr.City != "杭州市" {
		t.Fatalf("unexpected geocode address: %#v", geo.Address)
	}
}

func TestNominatimServiceSearchViewbox(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/place/text", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","pois":[
			{"id":"a","name":"A","type":"","address":"","location":"1,1","adname":"","cityname":"","pname":""},
			{"id":"b","name":"B","type":"","address":"","location":"8,8","adname":"","cityname":"","pname":""}
		]}`))
	})
	mux.HandleFunc("/geocode/geo", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","geocodes":[]}`))
	})
	svc, cleanup := newTestNominatimService(t, mux)
	defer cleanup()

	sorted, err := svc.Search(context.Background(), NominatimSearchParams{
		Query:   "test",
		Limit:   10,
		Viewbox: &NominatimViewbox{Left: 0, Top: 10, Right: 10, Bottom: 0},
	})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if len(sorted) != 2 || sorted[0].Name != "B" || sorted[1].Name != "A" {
		t.Fatalf("expected B then A sorted by distance, got %+v", sorted)
	}

	bounded, err := svc.Search(context.Background(), NominatimSearchParams{
		Query:   "test",
		Limit:   10,
		Viewbox: &NominatimViewbox{Left: 10, Top: 10, Right: 6, Bottom: 6},
		Bounded: true,
	})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if len(bounded) != 1 || bounded[0].Name != "B" {
		t.Fatalf("expected only B in bounded viewbox, got %+v", bounded)
	}
}

func TestNominatimServiceSearchStatusFailure(t *testing.T) {
	t.Run("status failure is logged and returns empty result", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/place/text", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"status":"0","info":"DAILY_QUERY_OVER_LIMIT","infocode":"10003","pois":[]}`))
		})
		mux.HandleFunc("/geocode/geo", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"status":"0","info":"INVALID_PARAMS","infocode":"20000","geocodes":[]}`))
		})
		svc, cleanup := newTestNominatimService(t, mux)
		defer cleanup()

		places, err := svc.Search(context.Background(), NominatimSearchParams{Query: "x", Limit: 10})
		if err != nil {
			t.Fatalf("Search() error: %v", err)
		}
		if places == nil || len(places) != 0 {
			t.Fatalf("Search() places = %#v, want non-nil empty slice", places)
		}
	})

	t.Run("one endpoint status failure still returns the other result", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/place/text", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"status":"0","info":"INVALID_PARAMS","infocode":"20000","pois":[]}`))
		})
		mux.HandleFunc("/geocode/geo", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","geocodes":[
				{"formatted_address":"浙江省杭州市西湖区","province":"浙江省","city":"杭州市","citycode":"0571","district":"西湖区","location":"120.150000,30.250000","level":"区县"}
			]}`))
		})
		svc, cleanup := newTestNominatimService(t, mux)
		defer cleanup()

		places, err := svc.Search(context.Background(), NominatimSearchParams{Query: "x", Limit: 10})
		if err != nil {
			t.Fatalf("Search() error: %v", err)
		}
		if len(places) != 1 || places[0].Source != "amap_geocode" {
			t.Fatalf("Search() places = %+v, want one geocode result", places)
		}
	})

	t.Run("request or decode error is returned", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/place/text", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`not json`))
		})
		svc, cleanup := newTestNominatimService(t, mux)
		defer cleanup()

		_, err := svc.Search(context.Background(), NominatimSearchParams{Query: "x", Limit: 10})
		if err == nil || !strings.Contains(err.Error(), "place/text") {
			t.Fatalf("Search() error = %v, want place/text decode error", err)
		}
	})
}

func TestNominatimServiceReverse(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/geocode/regeo", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("location") != "120.150000,30.250000" {
			http.Error(w, "unexpected location: "+r.URL.Query().Get("location"), http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","regeocode":{
			"formatted_address":"浙江省杭州市西湖区西湖街道",
			"addressComponent":{"province":"浙江省","city":[],"district":"西湖区","township":"西湖街道"}
		}}`))
	})
	svc, cleanup := newTestNominatimService(t, mux)
	defer cleanup()

	place, err := svc.Reverse(context.Background(), 30.25, 120.15)
	if err != nil {
		t.Fatalf("Reverse() error: %v", err)
	}
	if place == nil || place.Source != "amap_regeo" || place.Name != "西湖街道" {
		t.Fatalf("unexpected reverse place: %+v", place)
	}
	addr, ok := place.Address.(reverseAddress)
	if !ok || addr.City != "浙江省" || addr.Town != "西湖街道" || addr.Country != "中国" {
		t.Fatalf("unexpected reverse address: %#v", place.Address)
	}
}
