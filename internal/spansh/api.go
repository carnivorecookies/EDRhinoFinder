package spansh

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
)

/* Searching Spansh is a 3 step process.
 * 1. Send a POST request to the save URL. The save URL will cache the results of your search on the server, and return a reference.
 * 2. Send a GET request to the recall URL, with the reference given in the last request appended to that url; if the recall URL
 * is `spansh.co.uk/foo/recall` and the reference is `ABCDEFG`, make a GET request to `spansh.co.uk/foo/recall/ABCDEFG`.
 * 3. Paginate through and send more GET requests, appending `/0`, `/1`, etc. until you have all the results. Each page is
 *    a maximum of 500 items long, so looping can be necessary in many cases.
 */

type sort []struct {
	Distance struct {
		Direction string `json:"direction"`
	} `json:"distance"`
}

// Returns a new sort by distance (ascending). In the context of this app, there's no reason to sort by anything else;
// the powerplay bubble is closer to Sol, so the closer the body, the better.
func makeSort() sort {
	s := make(sort, 1)
	s[0].Distance.Direction = "asc"

	return s
}

type value[T any] struct {
	// i hate this api with a burning passion

	Value T `json:"value"`
}

type saveResponse struct {
	SearchReference string `json:"search_reference"`
}

// parseableFromPage is a type representing spansh page data, with a function allowing
// parsing it into a list of Go structs,
type parseableFromPage[Data any] interface {
	numResults() int
	pageSize() int

	// parseFromPage will parse the JSON data stored inside the type implementing this interface,
	// and turn it into a Go data type for later usage.
	parseFromPage() []Data
}

// Sends the request to the spansh save api
func save[Request any](r Request, saveUrl string) (resp saveResponse, err error) {
	// see api.go for details on how the spansh API works
	requestJson, err := json.Marshal(r)
	if err != nil {
		return saveResponse{}, err
	}

	fmt.Println(string(requestJson))

	httpResp, err := http.Post(saveUrl, "application/json", bytes.NewReader(requestJson))
	if err != nil {
		return saveResponse{}, err
	}
	defer func() { _ = httpResp.Body.Close() }()

	if err := json.UnmarshalRead(httpResp.Body, &resp); err != nil {
		return saveResponse{}, err
	}

	return resp, nil
}

// Response is the datatype that the JSON returned by the recall will be unmarshalled into.
// Data is the Go type you want the Response to be formatted into.
func recall[Response parseableFromPage[Data], Data any](saveResp saveResponse, recallUrl string) ([]Data, error) {
	// since you need to paginate, small helper function to recall a certain page
	recallAt := func(page int) (resp Response, err error) {
		// would be better as sprintf but since this is ran a *lot* im just using concat for perf purposes
		httpResp, err := http.Get(recallUrl + "/" + saveResp.SearchReference + "/" + strconv.Itoa(page))
		if err != nil {
			return resp, err
		}
		defer func() { _ = httpResp.Body.Close() }()

		if err := json.UnmarshalRead(httpResp.Body, &resp); err != nil {
			return resp, err
		}

		return resp, nil
	}

	resp, err := recallAt(0)
	if err != nil {
		return nil, err
	}
	bodies := make([]Data, 0, resp.numResults())
	bodies = append(bodies, resp.parseFromPage()...)

	numPages := resp.numResults() / resp.pageSize()
	if resp.numResults()%resp.pageSize() != 0 {
		numPages++
	}
	fmt.Println(numPages)

	for page := 1; page < numPages; page++ {
		resp, err := recallAt(page)
		if err != nil {
			return nil, err
		}
		bodies = append(bodies, resp.parseFromPage()...)
	}

	return bodies, nil
}
