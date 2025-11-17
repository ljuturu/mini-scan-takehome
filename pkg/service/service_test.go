package service

import (
	"testing"
	"encoding/json"
	
	"github.com/censys/scan-takehome/pkg/scanning"
)

func TestGetRespStr(t *testing.T) {
	var scan scanning.Scan
	jsonData := []byte(`{"ip": "1.1.1.130", "port": 18495, "service": "HTTP", "timestamp": 1763361846, "data_version": 1, "data":{"response_bytes_utf8":"c2VydmljZSByZXNwb25zZTogNTg="} }`)
	json.Unmarshal(jsonData, &scan)
	result, _ := GetRespStr(scan)
	expected := "service response: 58"

	if result != expected {
		t.Errorf("GetRespStr should return - %s instead of - %s", result, expected)
	}

	jsonData = []byte(`{"ip": "1.1.1.130", "port": 18495, "service": "HTTP", "timestamp": 1763361846, "data_version": 2, "data":{"response_str":"service response: 58"} }`)
	json.Unmarshal(jsonData, &scan)
	result, _ = GetRespStr(scan)

	if result != expected {
		t.Errorf("GetRespStr should return - %s instead of - %s", result, expected)
	}
}