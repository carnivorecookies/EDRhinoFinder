package main

import (
	"fmt"

	"github.com/carnivorecookies/edrhinofinder/internal/spansh"
)

func main() {
	br := spansh.NewBodiesRequest(spansh.AislingDuval, []spansh.PowerState{spansh.Fortified, spansh.Stronghold})

	// req, err := json.Marshal(br)
	// if err != nil {
	// 	panic(err)
	// }

	// v := jsontext.Value(req)
	// if err := v.Indent(); err != nil {
	// 	panic(err)
	// }
	// fmt.Println(v)

	b, err := br.Search()
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", b)
}
