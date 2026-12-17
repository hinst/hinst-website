package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/hinst/hinst-website/server/base"
	"github.com/hinst/hinst-website/server/db_objects"
)

func TestStaticIndexes(t *testing.T) {
	t.Chdir("..")
	const origin = "https://example.org"
	t.Setenv("PUBLIC_URL", origin)
	formatter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		w.Write(body)
	}))
	defer formatter.Close()
	t.Setenv("PRETTIER_SERVER_URL", formatter.URL)

	dir := t.TempDir()
	var site webStaticGoals
	site.init(nil, dir)
	goals := []db_objects.GoalRow{{Id: 42, Title: []string{"Записи", "Entries", "Einträge"}}}
	for _, lang := range base.SupportedLanguages {
		site.generateIndexes(lang, goals)
	}
	builder := siteMapBuilder{webPath: origin, newFilesPath: dir, oldFilesPath: t.TempDir()}
	builder.run()
	check := func(file string, parts ...string) {
		t.Helper()
		data, err := os.ReadFile(dir + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s missing %q", file, part)
			}
		}
		if strings.Contains(string(data), "ZgotmplZ") {
			t.Errorf("%s contains an unsafe template URL", file)
		}
	}
	for _, lang := range base.SupportedLanguages {
		root := site.getLanguagePath(lang) + "/"
		check(root+"index.html", `<html lang="`+lang.String()+`">`, "<h1>Alexander Savinykh</h1>",
			`href="`+root+`diary/"`, `id="projects"`, `id="contact"`,
			"github.com/hinst/hinst-website", "github.com/hinst/orange-pi-kubernetes",
			`rel="canonical" href="`+origin+root+`"`)
		check(root+"diary/index.html", goals[0].GetTranslatedTitle(lang),
			`href="`+root+`personal-goals/42.html"`, `href="`+root+`#projects"`,
			`href="/de/diary/"`, `href="/ru/diary/"`, `href="/diary/"`, `href="/dynamic/#/"`)
		check("/sitemap.xml", "<loc>"+origin+root+"</loc>", "<loc>"+origin+root+"diary/</loc>")
	}
}
