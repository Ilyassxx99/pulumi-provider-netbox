package api

type CreateRegionResponse struct {
	ID         int    `json:"id"`
	Url        string `json:"url"`
	DisplayUrl string `json:"display_url"`
	Display    string `json:"display"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
}

type CreateRegionRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type DeleteRegionUnit struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	ID   int    `json:"id"`
}
