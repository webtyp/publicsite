//go:build !wasm

package tests

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"webtyp.com/cloudflareapi"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/backend"
)

// fakeWorkerHost answers like the Cloudflare API for one Worker and remembers who published it last.
type fakeWorkerHost struct {
	mu            sync.Mutex
	publishedFrom string // "" = the Worker does not exist yet
	uploads       int
	domains       []string
}

func (f *fakeWorkerHost) start(t *testing.T) *httptest.Server {
	t.Helper()
	answer := func(w http.ResponseWriter, result string) {
		_, _ = io.WriteString(w, `{"success":true,"errors":[],"result":`+result+`}`)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/settings"):
			if f.publishedFrom == "" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"success":false,"errors":[{"code":10007,"message":"not found"}],"result":null}`)
				return
			}
			answer(w, `{"bindings":[{"type":"plain_text","name":"`+backend.PublishedFromBinding+`","text":"`+f.publishedFrom+`"}]}`)
		case strings.HasSuffix(r.URL.Path, "/assets-upload-session"):
			answer(w, `{"jwt":"done","buckets":[]}`)
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/accounts/acc/workers/scripts/"):
			f.uploads++
			_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			mr := multipart.NewReader(r.Body, params["boundary"])
			for {
				p, err := mr.NextPart()
				if err != nil {
					break
				}
				if p.FormName() != "metadata" {
					continue
				}
				var meta struct {
					Bindings []struct{ Name, Text string } `json:"bindings"`
				}
				body, _ := io.ReadAll(p)
				_ = json.Unmarshal(body, &meta)
				for _, b := range meta.Bindings {
					if b.Name == backend.PublishedFromBinding {
						f.publishedFrom = b.Text
					}
				}
			}
			answer(w, `{}`)
		case r.Method == http.MethodGet && r.URL.Path == "/zones":
			answer(w, `[{"id":"z","name":"`+r.URL.Query().Get("name")+`"}]`)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/settings/always_use_https"):
			answer(w, `{"value":"on"}`)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/settings/min_tls_version"):
			answer(w, `{"value":"1.2"}`)
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/workers/domains"):
			var d map[string]string
			_ = json.NewDecoder(r.Body).Decode(&d)
			f.domains = append(f.domains, d["hostname"])
			answer(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func sitePublisher(srv *httptest.Server, copyName string) backend.WorkerPublisher {
	return backend.WorkerPublisher{
		Client:     cloudflareapi.New("token").WithBaseURL(srv.URL),
		AccountID:  "acc",
		WorkerName: "clinic-site",
		Domains:    []string{"clinic.example"},
		CopyName:   copyName,
	}
}

var siteArtifacts = []publicsite.Artifact{{Path: "index.html", Content: []byte("<h1>Clinic</h1>")}}

func TestWorkerPublisher_TheFirstCopyThatPublishesOwnsTheSite(t *testing.T) {
	host := &fakeWorkerHost{}
	srv := host.start(t)

	pub, err := sitePublisher(srv, "office-server").Publish(siteArtifacts, "first")
	if err != nil {
		t.Fatalf("first publish: %v", err)
	}
	if pub.Destination != "https://clinic.example" || pub.PublishedFrom != "office-server" || host.publishedFrom != "office-server" {
		t.Fatalf("publication %+v, worker owner %q", pub, host.publishedFrom)
	}
	if len(host.domains) != 1 || host.domains[0] != "clinic.example" {
		t.Fatalf("domains attached: %v", host.domains)
	}
	if _, err := sitePublisher(srv, "office-server").Publish(siteArtifacts, "again"); err != nil {
		t.Fatalf("the owner publishes again: %v", err)
	}
}

func TestWorkerPublisher_AnotherCopyIsRefusedUntilItTakesTheSiteOver(t *testing.T) {
	host := &fakeWorkerHost{publishedFrom: "office-server"}
	srv := host.start(t)

	demo := sitePublisher(srv, "demo-vps")
	if _, err := demo.Publish(siteArtifacts, "demo data"); !errors.Is(err, publicsite.ErrSiteOwnedByAnotherCopy) {
		t.Fatalf("err = %v, want ErrSiteOwnedByAnotherCopy", err)
	}
	if host.uploads != 0 || host.publishedFrom != "office-server" {
		t.Fatalf("a refused copy changed the site: uploads %d, owner %q", host.uploads, host.publishedFrom)
	}

	demo.TakesOverFrom = "office-server"
	if _, err := demo.Publish(siteArtifacts, "taken over"); err != nil {
		t.Fatalf("take over: %v", err)
	}
	if host.publishedFrom != "demo-vps" {
		t.Fatalf("owner after take over = %q", host.publishedFrom)
	}
}

func TestWorkerPublisher_NeedsAClientAndACopyName(t *testing.T) {
	if _, err := (backend.WorkerPublisher{CopyName: "x"}).Publish(siteArtifacts, ""); !errors.Is(err, backend.ErrNoCloudflareClient) {
		t.Fatalf("no client: %v", err)
	}
	if _, err := (backend.WorkerPublisher{Client: cloudflareapi.New("t")}).Publish(siteArtifacts, ""); !errors.Is(err, backend.ErrNoCopyName) {
		t.Fatalf("no copy name: %v", err)
	}
}
