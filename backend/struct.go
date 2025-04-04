package hello

type SearchResult struct {
	Id    int `json:"id"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type relatio struct {
	Id        int                 `json:"id"`
	Locations map[string][]string `json:"datesLocations"`
}

type relation struct {
	Index []relatio `json:"index"`
}

type locations struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type locationResponse struct {
	Index []locations `json:"index"`
}

type dates struct {
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type dateshrar struct {
	Index []dates `json:"index"`
}

type artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	Creationdate int      `json:"creationDate"`
	Image        string   `json:"image"`
	FirstAlbum   string   `json:"firstAlbum"`
}

type datas struct {
	Artist    artist
	Relation  relatio
	Locations locations
	Dates     dates
}

type errorPage struct {
	ErrorMessage string
}