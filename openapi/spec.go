package openapi

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"time"
)

// Info is the document metadata.
type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

// RouteDef describes a single REST endpoint for the generator.
type RouteDef struct {
	Method      string
	Path        string
	Summary     string
	Description string
	Tags        []string
	Request     any // sample value of the request body type, or nil
	Response    any // sample value of the success response, or nil
	Status      int // success status code; defaults to 200/201
}

// Document is the OpenAPI 3.1 root.
type Document struct {
	OpenAPI    string              `json:"openapi"`
	Info       Info                `json:"info"`
	Servers    []Server            `json:"servers,omitempty"`
	Paths      map[string]PathItem `json:"paths"`
	Components Components          `json:"components,omitempty"`
}

// Server is a base URL for the API.
type Server struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// PathItem maps each HTTP method (lower-case) to the corresponding Operation.
type PathItem map[string]Operation

// Operation is a single endpoint description.
type Operation struct {
	Summary     string              `json:"summary,omitempty"`
	Description string              `json:"description,omitempty"`
	Tags        []string            `json:"tags,omitempty"`
	RequestBody *RequestBody        `json:"requestBody,omitempty"`
	Responses   map[string]Response `json:"responses"`
}

// RequestBody is the OAS request body wrapper.
type RequestBody struct {
	Required bool                 `json:"required,omitempty"`
	Content  map[string]MediaType `json:"content"`
}

// Response is the OAS response wrapper.
type Response struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

// MediaType wraps a Schema reference.
type MediaType struct {
	Schema map[string]any `json:"schema"`
}

// Components holds reusable schemas referenced from operations.
type Components struct {
	Schemas map[string]map[string]any `json:"schemas,omitempty"`
}

// Builder accumulates routes, then renders the document via [Build].
type Builder struct {
	Info    Info
	Servers []Server
	routes  []RouteDef
}

// New returns a Builder with the given info.
func New(info Info) *Builder { return &Builder{Info: info} }

// AddServer appends an OpenAPI server entry.
func (b *Builder) AddServer(s Server) *Builder { b.Servers = append(b.Servers, s); return b }

// Add registers a route descriptor.
func (b *Builder) Add(r RouteDef) *Builder { b.routes = append(b.routes, r); return b }

// Build assembles the [Document].
func (b *Builder) Build() Document {
	doc := Document{
		OpenAPI: "3.1.0",
		Info:    b.Info,
		Servers: b.Servers,
		Paths:   make(map[string]PathItem),
		Components: Components{
			Schemas: make(map[string]map[string]any),
		},
	}
	for _, r := range b.routes {
		path, present := doc.Paths[r.Path]
		if !present {
			path = PathItem{}
		}
		op := Operation{
			Summary:     r.Summary,
			Description: r.Description,
			Tags:        r.Tags,
			Responses:   make(map[string]Response),
		}
		if r.Request != nil {
			schema := schemaFor(r.Request, doc.Components.Schemas)
			op.RequestBody = &RequestBody{
				Required: true,
				Content:  map[string]MediaType{"application/json": {Schema: schema}},
			}
		}
		status := r.Status
		if status == 0 {
			if strings.EqualFold(r.Method, http.MethodPost) {
				status = http.StatusCreated
			} else {
				status = http.StatusOK
			}
		}
		resp := Response{Description: http.StatusText(status)}
		if r.Response != nil {
			schema := schemaFor(r.Response, doc.Components.Schemas)
			resp.Content = map[string]MediaType{"application/json": {Schema: schema}}
		}
		op.Responses[itoa(status)] = resp
		op.Responses["default"] = Response{
			Description: "Problem details",
			Content: map[string]MediaType{"application/problem+json": {
				Schema: map[string]any{"$ref": "#/components/schemas/ProblemDetail"},
			}},
		}
		path[strings.ToLower(r.Method)] = op
		doc.Paths[r.Path] = path
	}
	doc.Components.Schemas["ProblemDetail"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"type":     map[string]any{"type": "string"},
			"title":    map[string]any{"type": "string"},
			"status":   map[string]any{"type": "integer"},
			"detail":   map[string]any{"type": "string"},
			"instance": map[string]any{"type": "string"},
		},
	}
	return doc
}

// Handler returns an http.Handler serving /openapi.json (and /openapi/ui
// — a minimal Swagger-UI HTML page).
func (b *Builder) Handler() http.Handler {
	doc := b.Build()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(doc)
	})
	mux.HandleFunc("GET /openapi/ui", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(swaggerUIPage))
	})
	return mux
}

const swaggerUIPage = `<!doctype html>
<html><head><meta charset="utf-8"><title>API · Firefly</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head>
<body><div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
window.onload = () => SwaggerUIBundle({ url: "/openapi.json", dom_id: "#swagger-ui" });
</script></body></html>`

// ----- Reflection-based schema -----

func schemaFor(v any, components map[string]map[string]any) map[string]any {
	if v == nil {
		return map[string]any{"type": "object"}
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer", "format": "int64"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": schemaFor(reflect.New(t.Elem()).Elem().Interface(), components)}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": true}
	case reflect.Struct:
		if t == reflect.TypeOf(time.Time{}) {
			return map[string]any{"type": "string", "format": "date-time"}
		}
		name := t.Name()
		if name == "" || components == nil {
			return objectSchema(t, components)
		}
		if _, ok := components[name]; !ok {
			components[name] = map[string]any{} // placeholder to break recursion
			components[name] = objectSchema(t, components)
		}
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	return map[string]any{"type": "object"}
}

func objectSchema(t reflect.Type, components map[string]map[string]any) map[string]any {
	props := make(map[string]any)
	required := make([]string, 0)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		name := f.Name
		omit := false
		if tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				name = parts[0]
			}
			for _, p := range parts[1:] {
				if p == "omitempty" {
					omit = true
				}
			}
		}
		if name == "-" {
			continue
		}
		props[name] = schemaFor(reflect.New(f.Type).Elem().Interface(), components)
		if !omit {
			required = append(required, name)
		}
	}
	out := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
