package spansh

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
)

const bodySaveURL = "https://www.spansh.co.uk/api/bodies/search/save"
const bodyRecallURL = "https://www.spansh.co.uk/api/bodies/search/recall"

type VolcanismType int

const (
	// TODO: add more. for now this is just built for monazite
	MetallicMagma VolcanismType = iota
	RockyMagma
)

func (vt VolcanismType) String() string {
	return volcanismTypeNames[vt]
}

func ParseVolcanismType(vt string) (VolcanismType, error) {
	return findInMap(vt, volcanismTypeNames)
}

var volcanismTypeNames = map[VolcanismType]string{
	MetallicMagma: "Metallic Magma",
	RockyMagma:    "Rocky Magma",
}

type Body struct {
	Name    string
	Gravity float64
	System  struct {
		Name    string
		X, Y, Z float64
	}
	NumPlanetaryMiningLocations int
}

type bodiesResponse struct {
	// The total number of bodies returned.
	NumBodies int `json:"count"`

	Results []struct {
		Gravity float64 `json:"gravity"`
		Name    string  `json:"name"`
		Signals []struct {
			Count int    `json:"count"`
			Name  string `json:"name"`
		} `json:"signals"`
		SystemName    string  `json:"system_name"`
		SystemX       float64 `json:"system_x"`
		SystemY       float64 `json:"system_y"`
		SystemZ       float64 `json:"system_z"`
		VolcanismType string  `json:"volcanism_type"`
	} `json:"results"`

	// The max size of each page; if the request was made with size=500, this will be 500 regardless of how many bodies
	// are on the current page.
	PageSize int `json:"size"`
}

func (r bodiesResponse) parseBodies() []Body {
	bodies := make([]Body, len(r.Results))

	for i, body := range r.Results {
		bodies[i] = Body{
			Name:    body.Name,
			Gravity: body.Gravity,
			System: struct {
				Name string
				X    float64
				Y    float64
				Z    float64
			}{
				Name: body.Name,
				X:    body.SystemX, Y: body.SystemY, Z: body.SystemZ,
			},
		}

		for _, signal := range body.Signals {
			if signal.Name == "Planetary Mining Location" {
				bodies[i].NumPlanetaryMiningLocations = signal.Count
				break
			}
		}
	}

	return bodies
}

type bodiesRequest struct {
	Filters struct {
		IsLandable             value[bool]     `json:"is_landable,omitempty"`
		Subtype                value[[]string] `json:"subtype,omitempty"`
		SystemPowerState       value[[]string] `json:"system_power_state,omitempty"`
		SystemControllingPower value[[]string] `json:"system_controlling_power,omitempty"`
	} `json:"filters"`

	Sort sort `json:"sort"`
	// size of each page. max of 500
	PageSize   int `json:"size"`
	PageNumber int `json:"page"`
}

func NewBodiesRequest(power Power, powerStates []PowerState) *bodiesRequest {
	powStateStrs := make([]string, len(powerStates))
	for i, ps := range powerStates {
		powStateStrs[i] = ps.String()
	}

	req := new(bodiesRequest)
	req.Filters.IsLandable.Value = true
	// TODO: update for non-monazite stuff
	req.Filters.SystemControllingPower.Value = []string{power.String()}
	req.Filters.Subtype.Value = []string{"Rocky body"}
	req.Filters.SystemPowerState.Value = powStateStrs
	req.Sort = sortByDistance()

	// max page size. we want to minimize the number of requests made to Spansh
	req.PageSize = 500
	req.PageNumber = 0

	return req
}

// Sends the request to the spansh save api
func (r bodiesRequest) save() (resp saveResponse, err error) {
	// see api.go for details on how the spansh API works
	requestJson, err := json.Marshal(r)
	if err != nil {
		return saveResponse{}, err
	}

	httpResp, err := http.Post(bodySaveURL, "application/json", bytes.NewReader(requestJson))
	if err != nil {
		return saveResponse{}, err
	}
	defer func() { _ = httpResp.Body.Close() }()

	if err := json.UnmarshalRead(httpResp.Body, &resp); err != nil {
		return saveResponse{}, err
	}

	return resp, nil
}

func recall(saveResp saveResponse) ([]Body, error) {
	// TODO: move to api.go when implementing station search?

	// since you need to paginate, small helper function to recall a certain page
	recallAt := func(page int) (bodiesResponse, error) {
		httpResp, err := http.Get(bodyRecallURL + "/" + saveResp.SearchReference + "/1")
		if err != nil {
			return bodiesResponse{}, err
		}
		defer func() { _ = httpResp.Body.Close() }()

		var resp bodiesResponse
		if err := json.UnmarshalRead(httpResp.Body, &resp); err != nil {
			return bodiesResponse{}, err
		}

		return resp, nil
	}

	resp, err := recallAt(1)
	if err != nil {
		return nil, err
	}
	bodies := make([]Body, 0, resp.NumBodies)
	bodies = append(bodies, resp.parseBodies()...)

	numPages := resp.NumBodies / resp.PageSize
	if resp.NumBodies%resp.PageSize != 0 {
		numPages++
	}

	for page := 2; page <= numPages; page++ {
		resp, err := recallAt(page)
		if err != nil {
			return nil, err
		}
		bodies = append(bodies, resp.parseBodies()...)
	}

	return bodies, nil
}

func (r bodiesRequest) Search() ([]Body, error) {
	saveResp, err := r.save()
	if err != nil {
		return nil, err
	}

	return recall(saveResp)
}
