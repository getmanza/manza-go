package manza

import (
	"errors"
	"testing"
)

// Only the stream_url's escaped path and query are kept, on the base URL: its
// own scheme, userinfo, host, port and fragment never reach the request.
func TestStreamTargetKeepsOnlyThePathAndQuery(t *testing.T) {
	client, err := New(WithAPIKey("test"), WithBaseURL("https://api.example/"))
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	cases := map[string]string{
		"/api/s/tok?token=t": "https://api.example/api/s/tok?token=t",
		"api/s/tok":          "https://api.example/api/s/tok",
		"https://staging.zazu.ma/api/s/a%2Fb?t=1#f": "https://api.example/api/s/a%2Fb?t=1",
		"https://api.example:8443/s":                "https://api.example/s",
		"http://user:pw@evil.example//s":            "https://api.example/s",
		"/s?token=a%2Bb&x=%7e":                      "https://api.example/s?token=a%2Bb&x=%7e",
	}
	for streamURL, want := range cases {
		if target, err := client.streamTarget(streamURL); err != nil || target != want {
			t.Errorf("%s: target %q, err %v; want %q", streamURL, target, err, want)
		}
	}
}

func TestStreamTargetRefusesAURLWithoutAPath(t *testing.T) {
	client, err := New(WithAPIKey("test"), WithBaseURL("https://api.example"))
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	for _, streamURL := range []string{"", "://bad", "https://other.example", "https://other.example/?token=t", "/s?a b", "/s?a\nb", "/s?a|b", "/s?token=%ZZ", "/s?token=%4"} {
		_, err := client.streamTarget(streamURL)
		var argErr *ArgumentError
		if !errors.As(err, &argErr) {
			t.Errorf("%q: err = %v, want *ArgumentError", streamURL, err)
		}
	}
}
