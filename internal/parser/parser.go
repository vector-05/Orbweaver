package parser

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Extract streams an HTML body and returns the page title and deduplicated absolute HTTP(S) links.
func Extract(body io.Reader, baseURL *url.URL) (title string, links []string, err error) {
	tokenizer := html.NewTokenizer(body)
	seen := make(map[string]struct{})
	var inTitle bool

	for {
		tokenType := tokenizer.Next()
		switch tokenType {
		case html.ErrorToken:
			if tokenizer.Err() == io.EOF {
				return strings.TrimSpace(title), links, nil
			}
			return strings.TrimSpace(title), links, tokenizer.Err()

		case html.StartTagToken:
			token := tokenizer.Token()
			if token.Data == "title" {
				inTitle = true
			} else if token.Data == "a" {
				for _, attr := range token.Attr {
					if attr.Key == "href" {
						if resolved, ok := normalizeURL(attr.Val, baseURL); ok {
							if _, exists := seen[resolved]; !exists {
								seen[resolved] = struct{}{}
								links = append(links, resolved)
							}
						}
					}
				}
			}

		case html.TextToken:
			if inTitle && title == "" {
				title = tokenizer.Token().Data
			}

		case html.EndTagToken:
			if tokenizer.Token().Data == "title" {
				inTitle = false
			}
		}
	}
}

// normalizeURL resolves relative links against baseURL, strips #fragments, and filters non-HTTP schemes.
func normalizeURL(rawHref string, base *url.URL) (string, bool) {
	rawHref = strings.TrimSpace(rawHref)
	if rawHref == "" || strings.HasPrefix(rawHref, "#") {
		return "", false
	}

	parsed, err := url.Parse(rawHref)
	if err != nil {
		return "", false
	}

	resolved := base.ResolveReference(parsed)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", false
	}

	resolved.Fragment = ""
	if resolved.Path == "" {
		resolved.Path = "/"
	}
	return resolved.String(), true
}