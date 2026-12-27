package app

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const latestRelease = "https://api.github.com/repos/omegaatt36/dub/releases/latest"

type BuildInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

type release struct {
	Tag        string `json:"tag_name"`
	Notes      string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func stableTag(tag string) bool {
	return semver.IsValid(tag) && semver.Prerelease(tag) == "" && semver.Canonical(tag) == tag
}

func UpdateHandler(info BuildInfo, openURL func(string) error) http.Handler {
	client := &http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return updateRoutes(info, openURL, client)
}

func updateRoutes(info BuildInfo, openURL func(string) error, client *http.Client) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/update/about", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(info)
	})
	mux.HandleFunc("POST /api/update/check", func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, latestRelease, nil)
		if err != nil {
			http.Error(w, "Cannot create update request", http.StatusInternalServerError)
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "Cannot reach GitHub Releases", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		const limit = 2 << 20
		var latest release
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if resp.StatusCode != http.StatusOK || err != nil || len(body) > limit || json.Unmarshal(body, &latest) != nil ||
			latest.Draft || latest.Prerelease || !stableTag(latest.Tag) {
			http.Error(w, "Cannot read the latest stable release", http.StatusBadGateway)
			return
		}
		current := "v" + strings.TrimPrefix(info.Version, "v")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			Tag        string `json:"tag"`
			Notes      string `json:"notes"`
			Newer      bool   `json:"newer"`
			Comparable bool   `json:"comparable"`
		}{latest.Tag, latest.Notes, semver.IsValid(current) && semver.Compare(latest.Tag, current) > 0, semver.IsValid(current)})
	})
	mux.HandleFunc("POST /api/update/open", func(w http.ResponseWriter, r *http.Request) {
		tag := r.URL.Query().Get("tag")
		if !stableTag(tag) {
			http.Error(w, "Invalid release tag", http.StatusBadRequest)
			return
		}
		if err := openURL("https://github.com/omegaatt36/dub/releases/tag/" + tag); err != nil {
			http.Error(w, "Cannot open release page", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
