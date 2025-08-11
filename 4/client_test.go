package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// код писать тут

func TestSearchServer(t *testing.T) {
	type Case struct {
		req       SearchRequest
		isValidFn func(res *SearchResponse, err error) bool
	}
	cases := map[string]Case{
		"ok_limit": {req: SearchRequest{Query: "ty", Limit: 1}, isValidFn: func(res *SearchResponse, err error) bool {
			return (res != nil && len(res.Users) == 1)
		}},
		"less_zero_limit": {req: SearchRequest{Limit: -1}, isValidFn: func(res *SearchResponse, err error) bool {
			return err != nil
		}},
		"less_zero_offset": {req: SearchRequest{Offset: -1}, isValidFn: func(res *SearchResponse, err error) bool {
			return err != nil
		}},
		"30_limit": {req: SearchRequest{Limit: 30}, isValidFn: func(res *SearchResponse, err error) bool {
			return (res != nil && len(res.Users) == 25)
		}},
		"ok_query": {req: SearchRequest{Query: "Hilda", Limit: 1}, isValidFn: func(res *SearchResponse, err error) bool {
			return strings.Contains(res.Users[0].Name, "Hilda")
		}},
		"order_asc_id": {req: SearchRequest{Limit: 5, OrderBy: OrderByAsc, OrderField: "Id"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Id <= res.Users[1].Id
		}},
		"order_desc_id": {req: SearchRequest{Limit: 5, OrderBy: OrderByDesc, OrderField: "Id"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Id >= res.Users[1].Id
		}},
		"order_asc_name": {req: SearchRequest{Limit: 5, OrderBy: OrderByAsc, OrderField: "name"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Name <= res.Users[1].Name
		}},
		"order_desc_name": {req: SearchRequest{Limit: 5, OrderBy: OrderByDesc, OrderField: "name"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Name >= res.Users[1].Name
		}},
		"order_asc_age": {req: SearchRequest{Limit: 5, OrderBy: OrderByAsc, OrderField: "Age"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Age <= res.Users[1].Age
		}},
		"order_desc_age": {req: SearchRequest{Limit: 5, OrderBy: OrderByDesc, OrderField: "Age"}, isValidFn: func(res *SearchResponse, err error) bool {
			return res.Users[0].Age >= res.Users[1].Age
		}},
	}

	server := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer server.Close()

	for k := range cases {
		t.Run(k, func(t *testing.T) {
			client := SearchClient{AccessToken: "token1", URL: server.URL}
			res, err := client.FindUsers(cases[k].req)

			if !cases[k].isValidFn(res, err) {
				t.Fatal(k, err)
			}
		})
	}

	t.Run("invalid token", func(t *testing.T) {
		client := SearchClient{AccessToken: "", URL: server.URL}
		_, err := client.FindUsers(SearchRequest{})
		if err == nil {
			t.Fatal(err)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		t.Parallel()
		withTimeout := func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
			SearchServer(w, r)
		}
		server = httptest.NewServer(http.HandlerFunc(withTimeout))
		client := SearchClient{AccessToken: "token1", URL: server.URL}
		_, err := client.FindUsers(SearchRequest{Query: "Hilda", Limit: 1})
		if err == nil {
			t.Fatal("timeout_2s", err)
		}
		server.Close()
	})
}
