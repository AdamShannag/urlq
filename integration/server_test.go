package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5"
	"github.com/gofiber/fiber/v2"
	"github.com/labstack/echo/v4"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqhuma"
)

type result struct {
	IDs   []int64 `json:"ids"`
	Error string  `json:"error,omitempty"`
}

func postgresDB() *database { return databases[0] }

func handle(ctx context.Context, ormName, raw string) (int, result) {
	i := slices.IndexFunc(orms, func(o orm) bool { return o.name == ormName })
	if i < 0 {
		return http.StatusNotFound, result{Error: "no such orm"}
	}
	d := postgresDB()
	q, err := d.schema.Parse(raw)
	if err != nil {
		return http.StatusBadRequest, result{Error: err.Error()}
	}
	ids, _, err := d.ids(ctx, orms[i], q)
	if err != nil {
		return http.StatusInternalServerError, result{Error: err.Error()}
	}
	return http.StatusOK, result{IDs: ids}
}

type server struct {
	name      string
	badStatus int
	start     func(t *testing.T) string
}

var servers = []server{
	{"net/http", http.StatusBadRequest, startStdlib},
	{"chi", http.StatusBadRequest, startChi},
	{"echo", http.StatusBadRequest, startEcho},
	{"gin", http.StatusBadRequest, startGin},
	{"fiber", http.StatusBadRequest, startFiber},
	{"huma", http.StatusUnprocessableEntity, startHuma},
}

func serve(t *testing.T, h http.Handler) string {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func startStdlib(t *testing.T) string {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{orm}/posts", func(w http.ResponseWriter, r *http.Request) {
		code, res := handle(r.Context(), r.PathValue("orm"), r.URL.RawQuery)
		writeJSON(w, code, res)
	})
	return serve(t, mux)
}

func startChi(t *testing.T) string {
	r := chi.NewRouter()
	r.Get("/{orm}/posts", func(w http.ResponseWriter, r *http.Request) {
		code, res := handle(r.Context(), chi.URLParam(r, "orm"), r.URL.RawQuery)
		writeJSON(w, code, res)
	})
	return serve(t, r)
}

func startEcho(t *testing.T) string {
	e := echo.New()
	e.GET("/:orm/posts", func(c echo.Context) error {
		code, res := handle(c.Request().Context(), c.Param("orm"), c.Request().URL.RawQuery)
		return c.JSON(code, res)
	})
	return serve(t, e)
}

func startGin(t *testing.T) string {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.GET("/:orm/posts", func(c *gin.Context) {
		code, res := handle(c.Request.Context(), c.Param("orm"), c.Request.URL.RawQuery)
		c.JSON(code, res)
	})
	return serve(t, r)
}

func startFiber(t *testing.T) string {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/:orm/posts", func(c *fiber.Ctx) error {
		code, res := handle(c.UserContext(), c.Params("orm"), string(c.Request().URI().QueryString()))
		return c.Status(code).JSON(res)
	})
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if err := app.Listener(ln); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Error(err)
		}
	}()
	t.Cleanup(func() { _ = app.Shutdown() })
	//goland:noinspection HttpUrlsUsage
	return "http://" + ln.Addr().String()
}

type postgresSchema struct{}

func (postgresSchema) Schema() *urlq.Schema { return postgresDB().schema }

type listInput struct {
	urlqhuma.Filter[postgresSchema]
}

type listOutput struct {
	Body result
}

func startHuma(t *testing.T) string {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("urlq", "1.0.0"))
	for _, o := range orms {
		huma.Register(api, huma.Operation{
			OperationID: "list-posts-" + o.name,
			Method:      http.MethodGet,
			Path:        "/" + o.name + "/posts",
			Parameters:  urlqhuma.Params(postgresDB().schema),
		}, func(ctx context.Context, in *listInput) (*listOutput, error) {
			ids, _, err := postgresDB().ids(ctx, o, in.Query)
			if err != nil {
				return nil, huma.Error500InternalServerError(err.Error())
			}
			return &listOutput{Body: result{IDs: ids}}, nil
		})
	}
	return serve(t, mux)
}

func get(t *testing.T, url string) (int, result) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var res result
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			t.Fatal(err)
		}
	}
	return resp.StatusCode, res
}

func TestServers(t *testing.T) {
	type tc struct {
		raw  string
		want []int64
	}
	var cases []tc
	for _, n := range namedQueries {
		cases = append(cases, tc{n.raw, n.want})
	}
	g := newGen(uint64(envInt("URLQ_SEED", 1)) + 1)
	for range envInt("URLQ_SERVER_QUERIES", 150) {
		raw := g.query()
		q, err := postgresDB().schema.Parse(raw)
		if err != nil {
			t.Fatalf("generated query does not parse: %v\n%s", err, raw)
		}
		cases = append(cases, tc{raw, expect(q, postgresDB().nullsFirst)})
	}

	for _, s := range servers {
		t.Run(s.name, func(t *testing.T) {
			base := s.start(t)
			for _, o := range orms {
				failures := 0
				for _, c := range cases {
					code, res := get(t, base+"/"+o.name+"/posts?"+c.raw)
					if code == http.StatusOK && slices.Equal(res.IDs, c.want) {
						continue
					}
					failures++
					if failures <= 5 {
						t.Errorf("%s: %s\nstatus %d, got %v, want %v", o.name, c.raw, code, res.IDs, c.want)
					}
				}
			}

			for _, raw := range []string{"nope=1", "views[contains]=1", "(status=draft", "limit=1000"} {
				if code, _ := get(t, base+"/goqu/posts?"+raw); code != s.badStatus {
					t.Errorf("%s: status %d, want %d", raw, code, s.badStatus)
				}
			}
		})
	}
}
