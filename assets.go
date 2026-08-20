package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"net/http"
	"net/url"
	"time"
)

//go:embed assets/icon.png
var embeddedIcon []byte

func loadAppIcon(customURL string, useFavicon bool) []byte {
	if useFavicon {
		if icon := fetchFavicon(customURL); len(icon) > 0 {
			return icon
		}
	}
	return embeddedIcon
}

func fetchFavicon(value string) []byte {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil
	}
	client := http.Client{Timeout: 5 * time.Second}
	request, err := http.NewRequest(http.MethodGet, parsed.Scheme+"://"+parsed.Host+"/favicon.ico", nil)
	if err != nil {
		return nil
	}
	response, err := client.Do(request)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil
	}
	decoded, _, err := image.Decode(response.Body)
	if err != nil {
		return nil
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, decoded); err != nil {
		return nil
	}
	return encoded.Bytes()
}
