package api

import (
	"encoding/json"
	"net/http"

	netUtil "pnxlr.eu.org/roll/net/util"
)

// SzjcUploader stolen from "https://cxszjc.mh.chaoxing.com".
//
// Accepts: PNG, JPG, JPEG, GIF.
//
// Limits: Up to 512MiB. Validates file extension only.
type SzjcUploader struct {
	URL    string
	Header http.Header
}

type SzjcUploadJson struct {
	Success  bool   `json:"success"`
	Mes      string `json:"mes"`
	ObjectID string `json:"objectid"`
}

func NewSzjcUploader() *SzjcUploader {
	headers := netUtil.GlobalHeader.Clone()
	headers.Set("Cookie", "UID=1")
	return &SzjcUploader{
		URL:    "https://cv-p.chaoxing.com/personalSpace/uploadFile",
		Header: headers,
	}
}

func (uploader *SzjcUploader) Json(raw []byte) (*SzjcUploadJson, error) {
	data := &SzjcUploadJson{}
	return data, json.Unmarshal(raw, data)
}

func (uploader *SzjcUploader) Success(data *SzjcUploadJson) bool {
	return data.Success
}

func (uploader *SzjcUploader) ObjectID(data *SzjcUploadJson) string {
	return data.ObjectID
}
