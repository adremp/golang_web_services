package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"regexp"
	"slices"
	"strings"
	"text/template"
)

// код писать тут

const CODEGEN_PREFIX = "// apigen:api"

var tagRegExp = regexp.MustCompile(`apivalidator:"(.+?)"`)

type CodegenParams struct {
	Url    string
	Auth   bool
	Method string
}

type Inst struct {
	ParentStruct string
}

var TInst = template.Must(template.New("inst").Parse(`
var {{.ParentStruct}}Inst = New{{.ParentStruct}}()
`))

type ServeHTTP struct {
	Handlers     []*Handler
	ParentStruct string
}

var TServeHTTP = template.Must(template.New("serveHTTP").Parse(`
func (s *{{.ParentStruct}}) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	{{range .Handlers}}
	mux.HandleFunc("{{.Params.Url}}", handle{{.StructName}}{{.HandlerName}})
	{{end}}
	mux.HandleFunc("/", func (w http.ResponseWriter, r *http.Request) {
		writeError(w, "unknown method", http.StatusNotFound)
	})
	mux.ServeHTTP(w, r)
}
`))

type PayloadField struct {
	Name  string
	Tags  map[string]string
	IsInt bool
}

type Payload struct {
	Name   string
	Fields []PayloadField
}

type Handler struct {
	HandlerName string
	StructName  string
	Params      *CodegenParams
	Payload     *Payload
}

var THandler = template.Must(template.New("handler").Parse(`
func handle{{.StructName}}{{.HandlerName}}(w http.ResponseWriter, r *http.Request) {
	{{if eq .Params.Method ""}}{{else}}
	if r.Method != "{{.Params.Method}}" {
		writeError(w, "bad method", http.StatusNotAcceptable)
		return
	}
	{{end}}
	{{if .Params.Auth}}
	if r.Header.Get("X-Auth") != "100500" {
		writeError(w, "unauthorized", http.StatusForbidden)
		return
	}
	{{end}}
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()
	err := r.ParseForm()
	if err != nil {
		writeError(w, "invalid params", http.StatusBadRequest)
		return
	}

	payload, err := validate{{.StructName}}{{.HandlerName}}(r)
	if err != nil || payload == nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := {{.StructName}}Inst.{{.HandlerName}}(r.Context(), *payload)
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
`))

type Validate struct {
	Name string
	Payload
}

var TValidate = template.Must(template.New("validate").Funcs(template.FuncMap{
	"toLower": strings.ToLower,
	"replace": strings.ReplaceAll,
	"isset": func(m map[string]string, key string) bool {
		_, ok := m[key]
		return ok
	},
}).Parse(`
func validate{{.Name}}(r *http.Request) (*{{.Payload.Name}}, error) {
	res := &{{.Payload.Name}}{}

	{{range .Payload.Fields}}
	{{$Name := .Name}}
	{{$name := .Name | toLower}}
	{{$isInt := .IsInt}}
	
	{{if .Tags.paramname}}
	{{$Name}} := r.Form.Get("{{.Tags.paramname}}")
	{{else}}
	{{$Name}} := r.Form.Get("{{$name}}")
	{{end}}

	{{ if .IsInt }}
	int{{.Name}}, err := strconv.Atoi({{.Name}})
	if err != nil {
		return nil, errors.New("{{.Name | toLower}} must be int")
	}
	res.{{.Name}} = int{{.Name}}
	{{else}}
	res.{{.Name}} = {{.Name}}
	{{end}}

	{{if $tagVal := .Tags.default}}
	if {{$Name}} == "" {
		{{$Name}} = "{{$tagVal}}"
	}
	{{end}}

	{{if isset .Tags "required"}}
	{{if $isInt}}
	if {{$Name}} == 0 {
		return nil, errors.New("{{$name}} must me not empty")
	}
	{{else}}
	if {{$Name}} == "" {
		return nil, errors.New("{{$name}} must me not empty")
	}
	{{end}}
	{{end}}

	{{if $tagVal := .Tags.enum}}
	tagsArr := strings.Split("{{$tagVal}}", "|")
	if !slices.Contains(tagsArr, {{$Name}}) {
		return nil, errors.New("{{$name}} must be one of [{{replace $tagVal "|" ", "}}]")
	}
	{{end}}

	{{if $tagVal := .Tags.min}}
	{{if $isInt}}
	if {{$tagVal}} > res.{{$Name}} {
		return nil, errors.New("{{$name}} must be >= {{$tagVal}}")
	}
	{{else}}
	if {{$tagVal}} > len(res.{{$Name}}) {
		return nil, errors.New("{{$name}} len must be >= {{$tagVal}}")
	}
	{{end}}
	{{end}}

	{{if $tagVal := .Tags.max}}
	{{if $isInt}}
	if res.{{$Name}} > {{$tagVal}} {
		return nil, errors.New("{{$name}} must be <= {{$tagVal}}")
	}
	{{else}}
	if len(res.{{$Name}}) > {{$tagVal}} {
		return nil, errors.New("{{$name}} len must be <= {{$tagVal}}")
	}
	{{end}}
	{{end}}

	{{end}}

	return res, nil
}
`))

func main() {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, os.Args[1], nil, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}

	out, _ := os.Create(os.Args[2])

	fmt.Fprintln(out, `package `+node.Name.Name)
	fmt.Fprintln(out) // empty line
	fmt.Fprintln(out, `import "net/http"`)
	fmt.Fprintln(out, `import "encoding/json"`)
	fmt.Fprintln(out, `import "strings"`)
	fmt.Fprintln(out, `import "strconv"`)
	fmt.Fprintln(out, `import "errors"`)
	fmt.Fprintln(out, `import "slices"`)
	fmt.Fprintln(out) // empty line

	structsHandlers := map[string][]*Handler{}
	// payload := map[string]*Payload{}

	for _, dec := range node.Decls {
		fnDec, isFnDec := dec.(*ast.FuncDecl)
		if !isFnDec || fnDec.Doc == nil {
			continue
		}

		commentIdx := slices.IndexFunc(fnDec.Doc.List, func(el *ast.Comment) bool {
			return strings.HasPrefix(el.Text, CODEGEN_PREFIX)
		})
		if commentIdx == -1 {
			continue
		}
		comment := fnDec.Doc.List[commentIdx].Text

		paramsIdx := strings.Index(comment, "{")
		params := new(CodegenParams)
		err := json.Unmarshal([]byte(comment[paramsIdx:]), params)
		if err != nil {
			log.Fatal("err Unmarshal")
		}

		recvStructName, ok := fnDec.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident)
		if !ok {
			continue
		}

		paramsList := fnDec.Type.Params.List
		var payload *Payload
		if len(paramsList) > 1 {
			if obj, ok := paramsList[1].Type.(*ast.Ident).Obj.Decl.(*ast.TypeSpec); ok {
				payload = getPayload(obj)
			}
		}

		structsHandlers[recvStructName.Name] = append(structsHandlers[recvStructName.Name], &Handler{HandlerName: fnDec.Name.Name, StructName: recvStructName.Name, Params: params, Payload: payload})
	}

	out.WriteString(`
	func writeError(w http.ResponseWriter, err string, statusCode int) {
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err})
	}
	`)
	for str, handlers := range structsHandlers {
		TInst.Execute(out, &Inst{ParentStruct: str})
		TServeHTTP.Execute(out, &ServeHTTP{Handlers: handlers, ParentStruct: str})
		for _, handler := range handlers {
			THandler.Execute(out, handler)
			fmt.Fprintln(out) // empty line

			str, _ := json.Marshal(handler)
			log.Printf("%s", str)

			err := TValidate.Execute(out, &Validate{Name: handler.StructName + handler.HandlerName, Payload: *handler.Payload})
			if err != nil {
				log.Fatal(err)
			}
		}
	}
}

func getPayload(t *ast.TypeSpec) *Payload {
	str, ok := t.Type.(*ast.StructType)
	if !ok {
		log.Fatal("getPayload err: %T", t)
	}

	p := &Payload{
		Name:   t.Name.Name,
		Fields: []PayloadField{},
	}
	for _, f := range str.Fields.List {
		payloadField := PayloadField{Name: f.Names[0].Name, Tags: make(map[string]string), IsInt: isIntegerType(f.Type)}

		matches := tagRegExp.FindStringSubmatch(f.Tag.Value)
		if len(matches) < 2 {
			log.Println("matches not found")
			continue
		}

		for _, t := range strings.Split(matches[1], ",") {
			tags := strings.Split(t, "=")
			if len(tags) == 2 {
				payloadField.Tags[tags[0]] = tags[1]
			} else {
				payloadField.Tags[tags[0]] = ""
			}
		}
		p.Fields = append(p.Fields, payloadField)
	}
	return p
}

func isIntegerType(expr ast.Expr) bool {
	// Проверяем, является ли тип идентификатором
	if ident, ok := expr.(*ast.Ident); ok {
		// Проверяем имя типа
		switch ident.Name {
		case "int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr":
			return true
		}
	}
	return false
}
