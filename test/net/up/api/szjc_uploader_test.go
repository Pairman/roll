package api_tests

import (
	"testing"

	"pnxlr.eu.org/roll/net/up/api"
)

func TestSzjcUploader(t *testing.T) {
	uploader := api.NewSzjcUploader()

	raw := `{"success":true,"objectid":"deadbabedeadbabedeadbabedeadbabe"}`
	data, err := uploader.Json([]byte(raw))
	if err != nil {
		t.Errorf("Json() error: %v", err)
	}
	if !uploader.Success(data) {
		t.Errorf("Success() error: expected %v, got %v", true, false)
	}
	if eid, id := "deadbabedeadbabedeadbabedeadbabe", uploader.ObjectID(data); id != eid {
		t.Errorf("ObjectID() error: expected %v, got %v", eid, id)
	}

	raw = `{"success":false,"mes":"文件格式不正确"}`
	data, err = uploader.Json([]byte(raw))
	if err != nil {
		t.Errorf("Json() error: %v", err)
	}
	if uploader.Success(data) {
		t.Errorf("Success() error: expected %v, got %v", false, true)
	}
}
