package main

import (
	"fmt"
	"net/http"
	"sync"
)

var REQUEST_COUNT = 10

func call_api(i int) {
	r, err := http.Get("http://localhost:8080/rate")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Result from request", i, ":", r.StatusCode)
}

func main() {
	var wg sync.WaitGroup

	for i := range REQUEST_COUNT {
		wg.Go(func() {
			call_api(i)
		})
	}

	wg.Wait()
}
