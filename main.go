package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
)

// SparkleのAppcast構造体
type RSS struct {
	Channel struct {
		Items []Item `xml:"item"`
	} `xml:"channel"`
}

type Item struct {
	Enclosure struct {
		URL string `xml:"url,attr"`
	} `xml:"enclosure"`
	// Sparkleのネームスペースに対応
	ShortVersion string `xml:"shortVersionString"`
	Version      string `xml:"version"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: sparkle-paser <url>")
		os.Exit(1)
	}

	resp, err := http.Get(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fetch error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var rss RSS
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		fmt.Fprintf(os.Stderr, "XML decode error: %v\n", err)
		os.Exit(1)
	}

	if len(rss.Channel.Items) == 0 {
		fmt.Fprintln(os.Stderr, "No items found in feed")
		os.Exit(1)
	}

	// 最新のItemを取得
	item := rss.Channel.Items[0]
	version := item.ShortVersion
	if version == "" {
		version = item.Version
	}

	// nvfetcher用のJSONを出力
	result := map[string]string{
		"version": version,
		"url":     item.Enclosure.URL,
	}

	json.NewEncoder(os.Stdout).Encode(result)
}