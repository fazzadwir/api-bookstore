package main

// Mencocokkan API dengan docs/swagger/openapi.json: hak akses tiap endpoint, dan bentuk setiap
// balasan yang diterima test. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

type specOp struct {
	Security    *[]any `json:"security"` // [] = terbuka tanpa login
	RequestBody struct {
		Content map[string]struct {
			Example json.RawMessage `json:"example"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Ref     string `json:"$ref"`
		Content map[string]struct {
			Schema *specSchema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

type specSchema struct {
	Ref        string                 `json:"$ref"`
	Type       string                 `json:"type"`
	Nullable   bool                   `json:"nullable"`
	Enum       []string               `json:"enum"`
	Required   []string               `json:"required"`
	Properties map[string]*specSchema `json:"properties"`
	Items      *specSchema            `json:"items"`
	AllOf      []*specSchema          `json:"allOf"`
}

type apiSpec struct {
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		Schemas   map[string]*specSchema `json:"schemas"`
		Responses map[string]struct {
			Content map[string]struct {
				Schema *specSchema `json:"schema"`
			} `json:"content"`
		} `json:"responses"`
	} `json:"components"`

	ops map[string]specOp // "GET /books/{id}" -> isinya
}

var loadSpec = sync.OnceValue(func() *apiSpec {
	raw, err := os.ReadFile("docs/swagger/openapi.json")
	if err != nil {
		panic(err)
	}
	s := &apiSpec{ops: map[string]specOp{}}
	if err := json.Unmarshal(raw, s); err != nil {
		panic(err)
	}
	for path, ops := range s.Paths {
		for method, raw := range ops {
			if method == "parameters" {
				continue
			}
			var op specOp
			if err := json.Unmarshal(raw, &op); err != nil {
				panic(err)
			}
			s.ops[strings.ToUpper(method)+" "+path] = op
		}
	}
	return s
})

var (
	idPart   = regexp.MustCompile(`^(/(?:store/)?(?:books|categories|customers|users|orders))/[^/]+(/(?:cover|status|cancel))?$`)
	filePart = regexp.MustCompile(`^/covers/[^/]+$`)
)

// specRoute mengubah alamat menjadi nama route di openapi.json, misalnya "GET /books/{id}".
func specRoute(method, path string) string {
	path, _, _ = strings.Cut(path, "?")
	path = idPart.ReplaceAllString(path, "$1/{id}$2")
	return method + " " + filePart.ReplaceAllString(path, "/covers/{file}")
}

// checkContract gagal bila status atau bentuk balasan tidak tercatat di openapi.json.
// Dipanggil dari do dan doAs, jadi semua test ikut memeriksanya.
func checkContract(t testing.TB, method, path string, code int, contentType, body string) {
	t.Helper()
	s := loadSpec()
	op, ok := s.ops[specRoute(method, path)]
	if !ok || code/100 == 3 {
		return // alamat yang memang salah, halaman docs, atau pengalihan alamat seperti /covers/.
	}
	res, ok := op.Responses[fmt.Sprint(code)]
	if !ok {
		t.Errorf("%s %s: status %d belum tercatat di openapi.json. body: %.200s", method, path, code, body)
		return
	}
	content := res.Content
	if res.Ref != "" {
		content = s.Components.Responses[res.Ref[strings.LastIndex(res.Ref, "/")+1:]].Content
	}
	media, ok := content["application/json"]
	if !ok {
		if code == http.StatusNoContent && body != "" {
			t.Errorf("%s %s: 204 tidak boleh punya isi: %.200s", method, path, body)
		}
		return
	}
	if contentType != "application/json" {
		t.Errorf("%s %s: Content-Type %q", method, path, contentType)
	}
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Errorf("%s %s: bukan JSON: %.200s", method, path, body)
		return
	}
	if msg := s.mismatch(media.Schema, v, ""); msg != "" {
		t.Errorf("%s %s %d: %s. body: %.300s", method, path, code, msg, body)
	}
}

// mismatch membandingkan satu nilai dengan skemanya. Kosong berarti cocok.
func (s *apiSpec) mismatch(sc *specSchema, v any, at string) string {
	if sc.Ref != "" {
		// OpenAPI 3.0 mengabaikan nullable di samping $ref, jadi null ditentukan skema tujuannya.
		return s.mismatch(s.Components.Schemas[sc.Ref[strings.LastIndex(sc.Ref, "/")+1:]], v, at)
	}
	if v == nil {
		if sc.Nullable {
			return ""
		}
		return at + " tidak boleh null"
	}
	for _, sub := range sc.AllOf {
		if msg := s.mismatch(sub, v, at); msg != "" {
			return msg
		}
	}
	ok := true
	switch sc.Type {
	case "object":
		obj, isObj := v.(map[string]any)
		if !isObj {
			return at + " bukan object"
		}
		for _, k := range sc.Required {
			if _, has := obj[k]; !has {
				return at + "." + k + " tidak ada"
			}
		}
		for _, k := range slices.Sorted(maps.Keys(obj)) {
			if sc.Properties[k] == nil {
				return at + "." + k + " tidak tercatat"
			}
			if msg := s.mismatch(sc.Properties[k], obj[k], at+"."+k); msg != "" {
				return msg
			}
		}
	case "array":
		var list []any
		if list, ok = v.([]any); ok {
			for i, item := range list {
				if msg := s.mismatch(sc.Items, item, fmt.Sprintf("%s[%d]", at, i)); msg != "" {
					return msg
				}
			}
		}
	case "string":
		var str string
		str, ok = v.(string)
		if ok && len(sc.Enum) > 0 && !slices.Contains(sc.Enum, str) {
			return fmt.Sprintf("%s = %q tidak ada di enum", at, str)
		}
	case "integer":
		var n float64
		n, ok = v.(float64)
		ok = ok && n == float64(int64(n))
	case "boolean":
		_, ok = v.(bool)
	}
	if !ok {
		return at + " bukan " + sc.Type
	}
	return ""
}

const seedPassword = "password-server-uji"

// fixture mengisi database dengan data contoh, lalu login sebagai admin, staff, dan pembeli.
type fixture struct {
	api                 http.Handler
	admin, staff, buyer string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	t.Setenv("ALLOW_RESET", "true")
	t.Setenv("SEED_PASSWORD", seedPassword)
	h, db := setup(t)
	expect(t, h, "POST", "/reset", "", 200)
	api := newAPI(db)
	return fixture{
		api:   api,
		admin: login(t, api, "andi@toko.id", seedPassword),
		staff: login(t, api, "budi@toko.id", seedPassword),
		buyer: buyerLogin(t, api, "siti@mail.com", seedPassword),
	}
}

func buyerLogin(t *testing.T, api http.Handler, email, password string) string {
	t.Helper()
	return decode[AccountResult](t, expect(t, api, "POST", "/store/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password), 200)).Token
}

// token memilih token yang diterima endpoint itu: pembeli untuk /store/, admin untuk lainnya.
func (f fixture) token(route string) string {
	if strings.Contains(route, " /store/") {
		return f.buyer
	}
	return f.admin
}

func (op specOp) public() bool { return op.Security != nil && len(*op.Security) == 0 }

// Setiap endpoint yang terkunci dicoba dengan tiga jenis token.
func TestRoleMatrix(t *testing.T) {
	f := newFixture(t)
	locked := 0
	for _, route := range slices.Sorted(maps.Keys(loadSpec().ops)) {
		if loadSpec().ops[route].public() || route == "POST /auth/logout" || route == "POST /store/auth/logout" {
			continue
		}
		locked++
		method, path, _ := strings.Cut(route, " ")
		path = strings.Replace(path, "{id}", "987654321", 1) // tidak ada, jadi tidak ada yang berubah
		store := strings.HasPrefix(path, "/store/")

		if code, _ := doAs(t, f.api, f.buyer, method, path, "{}"); (code == 401) == store {
			t.Errorf("%s dengan token pembeli: %d", route, code)
		}
		code, _ := doAs(t, f.api, f.staff, method, path, "{}")
		wantForbidden := path == "/reset" || (method != "GET" && strings.HasPrefix(path, "/users"))
		if (code == 401) != store || (code == 403) != wantForbidden {
			t.Errorf("%s dengan token staff: %d", route, code)
		}
		if method != "POST" || path != "/reset" { // reset berhasil akan mematikan token yang lain
			if code, _ := doAs(t, f.api, f.admin, method, path, "{}"); (code == 401) != store || code == 403 {
				t.Errorf("%s dengan token admin: %d", route, code)
			}
		}
	}
	if locked != 35 {
		t.Errorf("endpoint terkunci = %d, want 35", locked)
	}
}
