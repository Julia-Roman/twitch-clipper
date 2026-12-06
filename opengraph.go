package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

var openGraphPage = template.Must(template.New("og").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta property="og:title" content="{{ .Title }}">
	<meta property="og:description" content="{{ .Description }}">
	<meta property="og:image" content="{{ .Image }}">
</head>
</html>
`))

type clipInfo struct {
	Platform string `json:"platform"`
	Channel  struct {
		DisplayName       string `json:"displayName"`
		Slug              string `json:"slug"`
		BroadcastSettings struct {
			Title string `json:"title"`
		} `json:"broadcastSettings"`
		User struct {
			Username string `json:"username"`
		} `json:"user"`
		Livestream struct {
			SessionTitle string `json:"session_title"`
		} `json:"livestream"`
	} `json:"channel"`
}

// anything that isn't a twitch or kick clip, where channel is a plain string
type mediaInfo struct {
	Channel     string `json:"channel"`
	Uploader    string `json:"uploader"`
	Description string `json:"description"`
	Title       string `json:"title"`
}

func coalesce(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// serveOpenGraph answers link previewers asking for /og/<channel>/<id>.mp4 with
// the clip's title and description, read from the .info.json next to it. The
// proxy in front passes the clip's own URL in X-Original-URI.
func serveOpenGraph(w http.ResponseWriter, r *http.Request) {
	rel := filepath.Clean("/" + strings.TrimPrefix(r.URL.Path, "/og/"))
	base, _, _ := strings.Cut(rel, ".")
	data, err := os.ReadFile(filepath.Join(clipsDir, base+".info.json"))
	if err != nil {
		http.Error(w, "clip not found", http.StatusInternalServerError)
		return
	}

	var info clipInfo
	_ = json.Unmarshal(data, &info)

	var title, description string
	switch info.Platform {
	case "twitch":
		title = info.Channel.DisplayName
		description = info.Channel.BroadcastSettings.Title
	case "kick":
		title = coalesce(info.Channel.User.Username, info.Channel.Slug)
		description = info.Channel.Livestream.SessionTitle
	default:
		var media mediaInfo
		_ = json.Unmarshal(data, &media)
		title = coalesce(media.Channel, media.Uploader)
		description = coalesce(media.Description, media.Title)
	}

	clipURL := "https://" + r.Host + coalesce(r.Header.Get("X-Original-URI"), rel)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	openGraphPage.Execute(w, map[string]string{
		"Title":       title,
		"Description": description,
		"Image":       "https://probe.supa.codes/t/?url=" + url.QueryEscape(clipURL) + "&webp=true",
	})
}
