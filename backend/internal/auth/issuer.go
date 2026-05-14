package auth

import (
	"fmt"
	"net/url"
)

func parseIssuerURL(issuerURL string) (*url.URL, error) {
	u, err := url.Parse(issuerURL)
	if err != nil {
		return nil, fmt.Errorf("parse issuer url: %w", err)
	}
	return u, nil
}
