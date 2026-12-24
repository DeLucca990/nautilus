package whisper

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTranscribe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "segredo" {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"detail":"Invalid or missing API key"}`)
			return
		}
		f, _, err := r.FormFile("audio_file")
		if err != nil {
			t.Errorf("the audio: %v", err)
			return
		}
		sent, _ := io.ReadAll(f)
		if r.Method != http.MethodPost || r.URL.Path != "/asr" || r.URL.RawQuery != "language=pt&output=txt" || string(sent) != "OggS" {
			t.Errorf("%s %s with %q", r.Method, r.URL, sent)
		}
		io.WriteString(w, "Almoço 35,90\nno pix.\n")
	}))
	defer srv.Close()
	address := srv.URL + "/asr?language=pt&output=txt"

	if got, err := New(address, "segredo").Transcribe(context.Background(), []byte("OggS")); err != nil || got != "Almoço 35,90 no pix." {
		t.Errorf("%q, %v", got, err)
	}
	_, err := New(address, "").Transcribe(context.Background(), []byte("OggS"))
	var refused *Error
	if !errors.As(err, &refused) || refused.Status != http.StatusUnauthorized || !strings.Contains(err.Error(), "missing API key") {
		t.Errorf("without the key: %v", err)
	}
}

func TestDetailOfAValidationError(t *testing.T) {
	if got := detail([]byte(`{"detail":[{"loc":["query","language"]}]}`)); !strings.Contains(got, "language") {
		t.Errorf("%q", got)
	}
	if got := detail([]byte("Bad Gateway")); got != "" {
		t.Errorf("not JSON: %q", got)
	}
}

func TestCheckURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"http://whisper:9000/asr?language=pt&output=txt": true,
		"https://whisper.example/asr":                    true,
		"http://whisper:9000":                            false,
		"http://whisper:9000/":                           false,
		"whisper:9000/asr":                               false,
		"/asr?language=pt&output=txt":                    false,
		"http://whisper:9000/asr?output=json":            false,
	} {
		if err := CheckURL(raw); (err == nil) != ok {
			t.Errorf("%s: %v", raw, err)
		}
	}
}
