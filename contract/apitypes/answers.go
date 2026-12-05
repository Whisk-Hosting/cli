package apitypes

type PageURL struct {
	URL string `json:"url"`
}

type GithubInstallURL struct {
	InstallURL string `json:"install_url"`
}

type SyncQueued struct {
	Queued bool `json:"queued"`
}

type LogDestinationTest struct {
	ID      string `json:"id"`
	Message string `json:"message"`
	Sent    bool   `json:"sent"`
}

type ErrorStatusSet struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type CustomerSignupSet struct {
	Signup bool `json:"signup"`
}

type ClientErrorReceipt struct {
	Received bool `json:"received"`
}

type EventQueued struct {
	ID string `json:"id"`
}

var _ = more.addWire(PageURL{}, GithubInstallURL{}, SyncQueued{}, LogDestinationTest{}, ErrorStatusSet{}, CustomerSignupSet{}, ClientErrorReceipt{}, EventQueued{})
