package updater

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"strings"
)

const protonVPNLogicalServersURL = "https://account.protonvpn.com/api/vpn/logicals"

var protonVPNUserAgents = [...]string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:147.0) Gecko/20100101 Firefox/147.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:147.0) Gecko/20100101 Firefox/147.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:147.0) Gecko/20100101 Firefox/147.0",
}

func pickProtonVPNUserAgent() string {
	var seed [32]byte
	_, _ = crand.Read(seed[:])
	rng := rand.NewChaCha8(seed)
	return protonVPNUserAgents[rng.Uint64()%uint64(len(protonVPNUserAgents))]
}

func setProtonVPNRequestHeaders(req *http.Request, cookies, uid, appVersion string) {
	req.Header.Set("Accept", "application/vnd.protonmail.v1+json")
	req.Header.Set("Accept-Language", "en-US;q=0.9,en;q=0.8")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Cookie", cookies)
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Priority", "u=4")
	req.Header.Set("Referer", "https://account.protonvpn.com/account-password")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("User-Agent", pickProtonVPNUserAgent())
	if uid != "" {
		req.Header.Set("x-pm-uid", uid)
	} else {
		req.Header.Set("x-pm-uid", "ktbna3hsdgja6c4mi6e2anmpsrz5rlzi")
	}
	if appVersion != "" {
		req.Header.Set("x-pm-appversion", appVersion)
	} else {
		req.Header.Set("x-pm-appversion", "linux-vpn@4.14.0")
	}
}

func fetchServersWithRawAuth(ctx context.Context, httpClient *http.Client,
	cookies, uid, appVersion string,
) (data apiData, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, protonVPNLogicalServersURL, nil)
	if err != nil {
		return data, err
	}
	setProtonVPNRequestHeaders(request, cookies, uid, appVersion)

	response, err := httpClient.Do(request)
	if err != nil {
		return data, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(response.Body)
		return data, buildError(response.StatusCode, b)
	}
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&data); err != nil {
		return data, fmt.Errorf("decoding response body: %w", err)
	}
	return data, nil
}

type apiData struct {
	LogicalServers []logicalServer `json:"LogicalServers"`
}

type logicalServer struct {
	Name        string           `json:"Name"`
	ExitCountry string           `json:"ExitCountry"`
	Region      *string          `json:"Region"`
	City        *string          `json:"City"`
	Servers     []physicalServer `json:"Servers"`
	Features    uint16           `json:"Features"`
	Tier        *uint8           `json:"Tier,omitempty"`
}

type physicalServer struct {
	EntryIP         netip.Addr `json:"EntryIP"`
	ExitIP          netip.Addr `json:"ExitIP"`
	Domain          string     `json:"Domain"`
	Status          uint8      `json:"Status"`
	X25519PublicKey string     `json:"X25519PublicKey"`
}

var ErrHTTPStatusCodeNotOK = errors.New("HTTP status code not OK")

func buildError(httpCode int, body []byte) error {
	prettyCode := http.StatusText(httpCode)
	var protonError struct {
		Code    *int              `json:"Code,omitempty"`
		Error   *string           `json:"Error,omitempty"`
		Details map[string]string `json:"Details"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&protonError)
	if err != nil || protonError.Error == nil || protonError.Code == nil {
		return fmt.Errorf("%w: %s: %s",
			ErrHTTPStatusCodeNotOK, prettyCode, body)
	}
	details := make([]string, 0, len(protonError.Details))
	for key, value := range protonError.Details {
		details = append(details, fmt.Sprintf("%s: %s", key, value))
	}
	return fmt.Errorf("%w: %s: %s (code %d with details: %s)",
		ErrHTTPStatusCodeNotOK, prettyCode, *protonError.Error, *protonError.Code, strings.Join(details, ", "))
}
