package apitypes

type CdnPurgeRequest struct {
	Paths []string `json:"paths"`
}

type CdnPurge struct {
	On   bool     `json:"on"`
	All  bool     `json:"all"`
	Urls []string `json:"urls"`
}
