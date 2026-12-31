package clw_test

import (
	"context"
	"fmt"
	clw "github.com/cloudlabworks/clw-go"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }
func TestLookup(t *testing.T) {
	const doc = `{"cloud":"gcp","role":"nodes-sa","lists":{"optional":[],"permissions":["read"]},"count":1,"source":{"url":"https://example.org/guide"}}`
	for _, c := range []struct {
		code int
		body string
		ok   bool
	}{{200, doc, true}, {404, doc, false}, {429, doc, false}, {200, "{", false}, {200, strings.Replace(doc, "nodes-sa", "console-sa", 1), false}, {200, strings.Replace(doc, "1", "2", 1), false}, {200, doc + strings.Repeat(" ", 1<<20), false}, {200, strings.Replace(doc, "[]", "null", 1), false}} {
		cli := clw.Client{HTTP: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
			if req.Method != "GET" || req.URL.String() != "https://api.cloudlabworks.dev/v1/nc2/permissions/gcp/nodes-sa" {
				t.Fatal(req.URL)
			}
			return &http.Response{StatusCode: c.code, Body: io.NopCloser(strings.NewReader(c.body))}, nil
		})}}
		r, err := cli.Lookup(context.Background(), "gcp", "nodes-sa")
		if (err == nil) != c.ok || c.ok && r.Count != 1 {
			t.Fatalf("HTTP %d, success wanted %v, got %v", c.code, c.ok, err)
		}
	}
}
func TestBadName(t *testing.T) {
	for _, name := range []string{"", "../nodes-sa", "a/b", "?role=x"} {
		if _, err := (clw.Client{}).Lookup(context.Background(), "gcp", name); err == nil {
			t.Error(name)
		}
	}
}
func TestCompare(t *testing.T) {
	left := clw.Role{Lists: map[string][]string{"required": {"write", "read", "read"}, "optional": {"x"}}}
	right := clw.Role{Lists: map[string][]string{"required": {"x", "admin", "read"}}}
	expected := []clw.Difference{{List: "optional", OnlyLeft: []string{"x"}, Both: []string{}, OnlyRight: []string{}}, {List: "required", OnlyLeft: []string{"write"}, Both: []string{"read"}, OnlyRight: []string{"admin", "x"}}}
	if got := clw.Compare(left, right); !reflect.DeepEqual(got, expected) {
		t.Fatal(got)
	}
}
func ExampleCompare() {
	a := clw.Role{Lists: map[string][]string{"permissions": {"read", "write"}}}
	b := clw.Role{Lists: map[string][]string{"permissions": {"read"}}}
	fmt.Println(clw.Compare(a, b)[0].OnlyLeft)
	// Output: [write]
}
