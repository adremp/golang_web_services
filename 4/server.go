package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Root struct {
	XMLName xml.Name `xml:"root"`
	Rows    []Row    `xml:"row"`
}

type Row struct {
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Abount    string `xml:"about"`
	Id        int    `xml:"id"`
	Age       int    `xml:"age"`
	Gender    string `xml:"gender"`
}

var MarshallingErr = errors.New("marshalling err")

const token = "token1"

func SearchServer(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("AccessToken") != token {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(""))
	}

	err := r.ParseForm()
	q := r.Form.Get
	defer r.Body.Close()

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid query"))
	}

	file, err := os.Open("./dataset.xml")
	if err != nil {
		log.Fatal("err Open")
	}
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Fatal("err ReadAll")
	}

	fileData := new(Root)
	err = xml.Unmarshal(fileBytes, fileData)
	if err != nil {
		log.Fatal("unmarshal error")
	}

	Offset, e := strconv.Atoi(q("offset"))
	Limit, e := strconv.Atoi(q("limit"))
	if e != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid offset or limit"))
	}

	res := make([]Row, 0)
	for _, row := range fileData.Rows {
		if strings.Contains(row.FirstName+" "+row.LastName, q("query")) {
			res = append(res, row)
		}
		if len(res) >= Limit {
			break
		}
	}

	sort.Slice(res, func(a, b int) bool {
		if q("order_by") == strconv.Itoa(OrderByAsc) {
			if strings.ToLower(q("order_field")) == "name" {
				return res[a].FirstName+" "+res[a].LastName < res[b].FirstName+" "+res[b].FirstName
			}
			if strings.ToLower(q("order_field")) == "id" {
				return res[a].Id < res[b].Id
			}
			if strings.ToLower(q("order_field")) == "age" {
				return res[a].Age < res[b].Age
			}
		}
		if q("order_by") == strconv.Itoa(OrderByDesc) {
			if strings.ToLower(q("order_field")) == "name" {
				return res[a].FirstName+" "+res[a].LastName > res[b].FirstName+" "+res[b].FirstName
			}
			if strings.ToLower(q("order_field")) == "id" {
				return res[a].Id > res[b].Id
			}
			if strings.ToLower(q("order_field")) == "age" {
				return res[a].Age > res[b].Age
			}
		}
		return false
	})

	preparedData := make([]*User, len(res[Offset:]))
	for i, el := range res[Offset:] {
		preparedData[i] = &User{Id: el.Id, Name: el.FirstName + " " + el.LastName, Age: el.Age, About: el.Abount, Gender: el.Gender}
	}

	data, err := json.Marshal(preparedData)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(MarshallingErr.Error()))
	}
	// log.Printf("data %s", data)
	w.Write(data)
}
