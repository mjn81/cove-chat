package linkpreview

import (
	"io"
	"strings"

	"golang.org/x/net/html"
)

// Meta is what ParseHead found in a page's <head>.
type Meta struct {
	Title        string
	Description  string
	SiteName     string
	Image        string
	CanonicalURL string
}

// ParseHead reads r only up to the end of <head> (or the first <body>) and extracts OpenGraph, Twitter card,
// <title> and description metadata. Precedence: og:* over twitter:* over <title> / meta description. The tokenizer
// never builds a tree, so hostile markup costs time linear in the bytes read.
func ParseHead(r io.Reader) Meta {
	var og, tw, plain Meta
	z := html.NewTokenizer(r)
	inTitle := false
	var titleText strings.Builder
loop:
	for {
		switch z.Next() {
		case html.ErrorToken:
			break loop
		case html.TextToken:
			if inTitle && titleText.Len() < 4096 {
				titleText.Write(z.Text())
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "title":
				if inTitle {
					plain.Title = strings.TrimSpace(titleText.String())
				}
				inTitle = false
			case "head":
				break loop
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			switch string(name) {
			case "body":
				break loop
			case "title":
				if plain.Title == "" {
					inTitle = true
					titleText.Reset()
				}
			case "meta":
				if !hasAttr {
					continue
				}
				var key, content string
				for {
					k, v, more := z.TagAttr()
					switch string(k) {
					case "property", "name":
						if key == "" {
							key = strings.ToLower(strings.TrimSpace(string(v)))
						}
					case "content":
						content = strings.TrimSpace(string(v))
					}
					if !more {
						break
					}
				}
				setMeta(&og, &tw, &plain, key, content)
			}
		}
	}
	if inTitle && plain.Title == "" { // unterminated <title>
		plain.Title = strings.TrimSpace(titleText.String())
	}
	return Meta{
		Title:        first(og.Title, tw.Title, plain.Title),
		Description:  first(og.Description, tw.Description, plain.Description),
		SiteName:     og.SiteName,
		Image:        first(og.Image, tw.Image),
		CanonicalURL: og.CanonicalURL,
	}
}

func setMeta(og, tw, plain *Meta, key, content string) {
	if content == "" {
		return
	}
	set := func(dst *string) {
		if *dst == "" {
			*dst = content
		}
	}
	switch key {
	case "og:title":
		set(&og.Title)
	case "og:description":
		set(&og.Description)
	case "og:site_name":
		set(&og.SiteName)
	case "og:image", "og:image:url":
		set(&og.Image)
	case "og:url":
		set(&og.CanonicalURL)
	case "twitter:title":
		set(&tw.Title)
	case "twitter:description":
		set(&tw.Description)
	case "twitter:image", "twitter:image:src":
		set(&tw.Image)
	case "description":
		set(&plain.Description)
	}
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
