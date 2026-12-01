package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Meldingen skal sendes som et vanlig skjema-svar med riktige felt-ID-er.
// (Testen bruker en falsk server, så ingenting sendes til det ekte skjemaet.)
func TestSendFeedback(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("metode %s", r.Method)
		}
		r.ParseForm()
		got = r.PostForm
	}))
	defer srv.Close()

	err := SendFeedback(context.Background(), srv.URL, "  Hei! Fant en feil & æøå\nlinje 2 ", " meg@example.com ", "Yggdrasill PDF 1.6 · Windows 10 · Norsk (nb)")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"entry.817282060":  "Hei! Fant en feil & æøå\nlinje 2",
		"entry.841593020":  "meg@example.com",
		"entry.1856839765": "Yggdrasill PDF 1.6 · Windows 10 · Norsk (nb)",
	}
	for k, v := range want {
		if got.Get(k) != v {
			t.Errorf("%s = %q, ville ha %q", k, got.Get(k), v)
		}
	}
}

func TestSendFeedbackErrors(t *testing.T) {
	defer SetLanguage("nb")
	SetLanguage("en")
	// Tom melding sendes ikke.
	if err := SendFeedback(context.Background(), "http://127.0.0.1:1", "   ", "", ""); err == nil ||
		FriendlyError(err) != "Write a message first." {
		t.Errorf("fikk %v", err)
	}
	// Skjemaet svarer med feil.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	if err := SendFeedback(context.Background(), srv.URL, "hei", "", ""); err == nil {
		t.Error("ventet feil ved 400")
	}
	// Ingen forbindelse (som uten nett).
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	addr := srv2.URL
	srv2.Close()
	if err := SendFeedback(context.Background(), addr, "hei", "", ""); err == nil {
		t.Error("ventet feil uten forbindelse")
	}
}

// Det ekte skjemaet skal være Tor sitt, og sendes med https.
func TestFeedbackFormURL(t *testing.T) {
	if !strings.HasPrefix(FeedbackFormURL, "https://docs.google.com/forms/d/e/") ||
		!strings.HasSuffix(FeedbackFormURL, "/formResponse") {
		t.Errorf("rar adresse: %s", FeedbackFormURL)
	}
}

func TestProgramInfo(t *testing.T) {
	defer SetLanguage("nb")
	SetLanguage("de")
	if got := ProgramInfo("10.0.26100"); got != "Yggdrasill PDF "+AppVersion+" · Windows 10.0.26100 · Deutsch (de)" {
		t.Errorf("fikk %q", got)
	}
}

// Reserve uten nett: e-post med meldingen fylt inn.
func TestMailtoURL(t *testing.T) {
	body := FeedbackMailBody(" Linje 1\nLinje 2: æøå & mer ", "meg@example.com", "Yggdrasill PDF 1.6")
	link := MailtoURL(FeedbackAddress, "Hei & hå", body)
	if !strings.HasPrefix(link, "mailto:yggdrasillsoftware@gmail.com?subject=") {
		t.Fatalf("feil start: %s", link)
	}
	if strings.Contains(link, "+") || strings.Contains(link, " ") {
		t.Errorf("mellomrom skal være %%20: %s", link)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("subject") != "Hei & hå" {
		t.Errorf("emne: %q", q.Get("subject"))
	}
	if q.Get("body") != "Linje 1\r\nLinje 2: æøå & mer\r\n\r\n---\r\nYggdrasill PDF 1.6\r\nmeg@example.com" {
		t.Errorf("tekst: %q", q.Get("body"))
	}
}

func TestFeedbackTranslations(t *testing.T) {
	defer SetLanguage("nb")
	for _, l := range languages {
		SetLanguage(l.Code)
		if !strings.Contains(T("fb.failed", FeedbackAddress), FeedbackAddress) {
			t.Errorf("%s: reserveadressen vises ikke", l.Code)
		}
		if T("fb.send") == T("fb.cancel") {
			t.Errorf("%s: Send og Avbryt har lik tekst", l.Code)
		}
	}
}

// Versjonen som sendes skal være den samme som i exe-fila (winres.json).
func TestAppVersionMatchesWinres(t *testing.T) {
	b, err := os.ReadFile("winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"ProductVersion": "([^"]+)"`).FindSubmatch(b)
	if m == nil || string(m[1]) != AppVersion {
		t.Errorf("winres.json har %q, AppVersion er %q", m, AppVersion)
	}
}
