package main

import "net/http"
import "encoding/json"
import "strings"
import "strconv"
import "errors"
import "slices"


	func writeError(w http.ResponseWriter, err string, statusCode int) {
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err})
	}
	
var MyApiInst = NewMyApi()

func (s *MyApi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	
	mux.HandleFunc("/user/profile", handleMyApiProfile)
	
	mux.HandleFunc("/user/create", handleMyApiCreate)
	
	mux.HandleFunc("/", func (w http.ResponseWriter, r *http.Request) {
		writeError(w, "unknown method", http.StatusNotFound)
	})
	mux.ServeHTTP(w, r)
}

func handleMyApiProfile(w http.ResponseWriter, r *http.Request) {
	
	
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()
	err := r.ParseForm()
	if err != nil {
		writeError(w, "invalid params", http.StatusBadRequest)
		return
	}

	payload, err := validateMyApiProfile(r)
	if err != nil || payload == nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := MyApiInst.Profile(r.Context(), *payload)
	if err != nil {
		if e, ok := err.(ApiError); ok {
			writeError(w, err.Error(), e.HTTPStatus)
			return
		}
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(map[string]interface{}{"error": "", "response": res}); err != nil {
		writeError(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
}


func validateMyApiProfile(r *http.Request) (*ProfileParams, error) {
	res := &ProfileParams{}

	
	
	
	
	
	
	Login := r.Form.Get("login")
	

	
	res.Login = Login
	

	

	
	
	if Login == "" {
		return nil, errors.New("login must me not empty")
	}
	
	

	

	

	

	

	return res, nil
}

func handleMyApiCreate(w http.ResponseWriter, r *http.Request) {
	
	if r.Method != "POST" {
		writeError(w, "bad method", http.StatusNotAcceptable)
		return
	}
	
	
	if r.Header.Get("X-Auth") != "100500" {
		writeError(w, "unauthorized", http.StatusForbidden)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()
	err := r.ParseForm()
	if err != nil {
		writeError(w, "invalid params", http.StatusBadRequest)
		return
	}

	payload, err := validateMyApiCreate(r)
	if err != nil || payload == nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := MyApiInst.Create(r.Context(), *payload)
	if err != nil {
		if e, ok := err.(ApiError); ok {
			writeError(w, err.Error(), e.HTTPStatus)
			return
		}
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(map[string]interface{}{"error": "", "response": res}); err != nil {
		writeError(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
}


func validateMyApiCreate(r *http.Request) (*CreateParams, error) {
	res := &CreateParams{}

	
	
	
	
	
	
	Login := r.Form.Get("login")
	

	
	res.Login = Login
	

	

	
	
	if Login == "" {
		return nil, errors.New("login must me not empty")
	}
	
	

	

	
	
	if 10 > len(res.Login) {
		return nil, errors.New("login len must be >= 10")
	}
	
	

	

	
	
	
	
	
	
	Name := r.Form.Get("full_name")
	

	
	res.Name = Name
	

	

	

	

	

	

	
	
	
	
	
	
	Status := r.Form.Get("status")
	

	
	res.Status = Status
	

	
	if Status == "" {
		Status = "user"
	}
	

	

	
	tagsArr := strings.Split("user|moderator|admin", "|")
	if !slices.Contains(tagsArr, Status) {
		return nil, errors.New("status must be one of [user, moderator, admin]")
	}
	

	

	

	
	
	
	
	
	
	Age := r.Form.Get("age")
	

	
	intAge, err := strconv.Atoi(Age)
	if err != nil {
		return nil, errors.New("age must be int")
	}
	res.Age = intAge
	

	

	

	

	
	
	if 0 > res.Age {
		return nil, errors.New("age must be >= 0")
	}
	
	

	
	
	if res.Age > 128 {
		return nil, errors.New("age must be <= 128")
	}
	
	

	

	return res, nil
}

var OtherApiInst = NewOtherApi()

func (s *OtherApi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	
	mux.HandleFunc("/user/create", handleOtherApiCreate)
	
	mux.HandleFunc("/", func (w http.ResponseWriter, r *http.Request) {
		writeError(w, "unknown method", http.StatusNotFound)
	})
	mux.ServeHTTP(w, r)
}

func handleOtherApiCreate(w http.ResponseWriter, r *http.Request) {
	
	if r.Method != "POST" {
		writeError(w, "bad method", http.StatusNotAcceptable)
		return
	}
	
	
	if r.Header.Get("X-Auth") != "100500" {
		writeError(w, "unauthorized", http.StatusForbidden)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()
	err := r.ParseForm()
	if err != nil {
		writeError(w, "invalid params", http.StatusBadRequest)
		return
	}

	payload, err := validateOtherApiCreate(r)
	if err != nil || payload == nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := OtherApiInst.Create(r.Context(), *payload)
	if err != nil {
		if e, ok := err.(ApiError); ok {
			writeError(w, err.Error(), e.HTTPStatus)
			return
		}
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(map[string]interface{}{"error": "", "response": res}); err != nil {
		writeError(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
}


func validateOtherApiCreate(r *http.Request) (*OtherCreateParams, error) {
	res := &OtherCreateParams{}

	
	
	
	
	
	
	Username := r.Form.Get("username")
	

	
	res.Username = Username
	

	

	
	
	if Username == "" {
		return nil, errors.New("username must me not empty")
	}
	
	

	

	
	
	if 3 > len(res.Username) {
		return nil, errors.New("username len must be >= 3")
	}
	
	

	

	
	
	
	
	
	
	Name := r.Form.Get("account_name")
	

	
	res.Name = Name
	

	

	

	

	

	

	
	
	
	
	
	
	Class := r.Form.Get("class")
	

	
	res.Class = Class
	

	
	if Class == "" {
		Class = "warrior"
	}
	

	

	
	tagsArr := strings.Split("warrior|sorcerer|rouge", "|")
	if !slices.Contains(tagsArr, Class) {
		return nil, errors.New("class must be one of [warrior, sorcerer, rouge]")
	}
	

	

	

	
	
	
	
	
	
	Level := r.Form.Get("level")
	

	
	intLevel, err := strconv.Atoi(Level)
	if err != nil {
		return nil, errors.New("level must be int")
	}
	res.Level = intLevel
	

	

	

	

	
	
	if 1 > res.Level {
		return nil, errors.New("level must be >= 1")
	}
	
	

	
	
	if res.Level > 50 {
		return nil, errors.New("level must be <= 50")
	}
	
	

	

	return res, nil
}
