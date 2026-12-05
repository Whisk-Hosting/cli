package apitypes

type AppListing struct {
	Description string         `json:"description"`
	Category    string         `json:"category"`
	Hidden      bool           `json:"hidden"`
	FromYAML    *ListingValues `json:"from_yaml,omitempty"`
	Owned       []string       `json:"owned,omitempty"`
}

type ListingValues struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

type AppAccess struct {
	Everyone bool     `json:"everyone"`
	Public   bool     `json:"public"`
	Groups   []string `json:"groups"`
	People   []string `json:"people"`
}

type HomeLayout struct {
	Categories []string  `json:"categories"`
	Apps       []HomeApp `json:"apps"`
}

type HomeApp struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Hidden      bool   `json:"hidden"`
}

type ValidationListing struct {
	Categories []string       `json:"categories"`
	Shown      *ListingValues `json:"shown,omitempty"`
	Owned      []string       `json:"owned"`
}
