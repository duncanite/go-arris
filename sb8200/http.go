package sb8200

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.farcloser.world/xhttp"
)

// HTTPClient returns a client for Login to the modem at baseURL, the scheme
// and host of its page, with timeout bounding each call. The modem's
// certificate is self-signed, and its server does TLS 1.2 with RSA key
// exchange and nothing else, which xhttp offers to a pinned server alone:
// fingerprint, the certificate's SHA-256 in hex, is the modem, and the
// client reaches no other host. There is no client without one;
// xhttp.UnverifiedFingerprint reads it off a modem the first time.
//
// A server that has a better exchange is not given the modem's: crypto/tls
// ranks RSA key exchange below every other.
func HTTPClient(baseURL, fingerprint string, timeout time.Duration) (*http.Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrURL, baseURL)
	}

	if fingerprint == "" {
		return nil, fmt.Errorf("%w: none given, and the modem is reached pinned or not at all", ErrFingerprint)
	}

	pin, err := xhttp.NewPin(base.Host, fingerprint)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFingerprint, err)
	}

	client := xhttp.NewClient(xhttp.Config{TLS: xhttp.Obsolete, Certificates: xhttp.AnyKeys, Pin: pin})
	client.Timeout = timeout

	return client, nil
}
