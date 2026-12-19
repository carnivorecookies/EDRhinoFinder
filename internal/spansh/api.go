package spansh

/* Searching Spansh is a 3 step process.
 * 1. Send a POST request to the save URL. The save URL will cache the results of your search on the server, and return a reference.
 * 2. Send a GET request to the recall URL, with the reference given in the last request appended to that url; if the recall URL
 * is `spansh.co.uk/foo/recall` and the reference is `ABCDEFG`, make a GET request to `spansh.co.uk/foo/recall/ABCDEFG`.
 * 3. Paginate through and send more GET requests, appending `/0`, `/1`, etc. until you have all the results. Each page is
 *    a maximum of 500 items long, so looping can be necessary in many cases.
 */

type sort []struct {
	SystemName struct {
		Distance string `json:"distance"`
	} `json:"system_name"`
}

// Returns a new sort by distance (ascending). In the context of this app, there's no reason to sort by anything else;
// the powerplay bubble is closer to Sol, so the closer the body, the better.
func sortByDistance() sort {
	s := make(sort, 1)
	s[0].SystemName.Distance = "asc"

	return s
}

type value[T any] struct {
	// i hate this api with a burning passion

	Value T `json:"value"`
}

type saveResponse struct {
	SearchReference string `json:"search_reference"`
}
