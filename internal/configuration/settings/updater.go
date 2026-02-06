package settings

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/qdm12/gluetun/internal/constants/providers"
	"github.com/qdm12/gosettings"
	"github.com/qdm12/gosettings/reader"
	"github.com/qdm12/gosettings/validate"
	"github.com/qdm12/gotree"
)

// Updater contains settings to configure the VPN
// server information updater.
type Updater struct {
	// Period is the period for which the updater
	// should run. It can be set to 0 to disable the
	// updater. It cannot be nil in the internal state.
	// TODO change to value and add Enabled field.
	Period *time.Duration
	// DNSAddress is the DNS server address to use
	// to resolve VPN server hostnames to IP addresses.
	// It cannot be the empty string in the internal state.
	DNSAddress string
	// MinRatio is the minimum ratio of servers to
	// find per provider, compared to the total current
	// number of servers. It defaults to 0.8.
	MinRatio float64
	// Providers is the list of VPN service providers
	// to update server information for.
	Providers []string
	// ProtonVPNCookies is the full Cookie header value for the Proton VPN API
	// (e.g. from browser dev tools when calling account.protonvpn.com/api/vpn/logicals).
	ProtonVPNCookies *string
	// ProtonVPNUID is the x-pm-uid header value (e.g. ktbna3hsdgja6c4mi6e2anmpsrz5rlzi).
	ProtonVPNUID *string
	// ProtonVPNAppVersion is the x-pm-appversion header value (e.g. linux-vpn@4.14.0).
	ProtonVPNAppVersion *string
}

func (u Updater) Validate() (err error) {
	const minPeriod = time.Minute
	if *u.Period > 0 && *u.Period < minPeriod {
		return fmt.Errorf("%w: %d must be larger than %s",
			ErrUpdaterPeriodTooSmall, *u.Period, minPeriod)
	}

	if u.MinRatio <= 0 || u.MinRatio > 1 {
		return fmt.Errorf("%w: %.2f must be between 0+ and 1",
			ErrMinRatioNotValid, u.MinRatio)
	}

	validProviders := providers.All()
	for _, provider := range u.Providers {
		err = validate.IsOneOf(provider, validProviders...)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrVPNProviderNameNotValid, err)
		}

		if provider == providers.Protonvpn {
			if *u.ProtonVPNCookies == "" {
				return fmt.Errorf("%w", ErrUpdaterProtonVPNCookiesMissing)
			}
		}
	}

	return nil
}

func (u *Updater) copy() (copied Updater) {
	return Updater{
		Period:              gosettings.CopyPointer(u.Period),
		DNSAddress:          u.DNSAddress,
		MinRatio:            u.MinRatio,
		Providers:           gosettings.CopySlice(u.Providers),
		ProtonVPNCookies:    gosettings.CopyPointer(u.ProtonVPNCookies),
		ProtonVPNUID:        gosettings.CopyPointer(u.ProtonVPNUID),
		ProtonVPNAppVersion: gosettings.CopyPointer(u.ProtonVPNAppVersion),
	}
}

// overrideWith overrides fields of the receiver
// settings object with any field set in the other
// settings.
func (u *Updater) overrideWith(other Updater) {
	u.Period = gosettings.OverrideWithPointer(u.Period, other.Period)
	u.DNSAddress = gosettings.OverrideWithComparable(u.DNSAddress, other.DNSAddress)
	u.MinRatio = gosettings.OverrideWithComparable(u.MinRatio, other.MinRatio)
	u.Providers = gosettings.OverrideWithSlice(u.Providers, other.Providers)
	u.ProtonVPNCookies = gosettings.OverrideWithPointer(u.ProtonVPNCookies, other.ProtonVPNCookies)
	u.ProtonVPNUID = gosettings.OverrideWithPointer(u.ProtonVPNUID, other.ProtonVPNUID)
	u.ProtonVPNAppVersion = gosettings.OverrideWithPointer(u.ProtonVPNAppVersion, other.ProtonVPNAppVersion)
}

func (u *Updater) SetDefaults(vpnProvider string) {
	u.Period = gosettings.DefaultPointer(u.Period, 0)
	u.DNSAddress = gosettings.DefaultComparable(u.DNSAddress, "1.1.1.1:53")

	if u.MinRatio == 0 {
		const defaultMinRatio = 0.8
		u.MinRatio = defaultMinRatio
	}

	if len(u.Providers) == 0 && vpnProvider != providers.Custom {
		u.Providers = []string{vpnProvider}
	}

	// Set these to avoid nil panics
	u.ProtonVPNCookies = gosettings.DefaultPointer(u.ProtonVPNCookies, "")
	u.ProtonVPNUID = gosettings.DefaultPointer(u.ProtonVPNUID, "")
	u.ProtonVPNAppVersion = gosettings.DefaultPointer(u.ProtonVPNAppVersion, "")
}

func (u Updater) String() string {
	return u.toLinesNode().String()
}

func (u Updater) toLinesNode() (node *gotree.Node) {
	if *u.Period == 0 || len(u.Providers) == 0 {
		return nil
	}

	node = gotree.New("Server data updater settings:")
	node.Appendf("Update period: %s", *u.Period)
	node.Appendf("DNS address: %s", u.DNSAddress)
	node.Appendf("Minimum ratio: %.1f", u.MinRatio)
	node.Appendf("Providers to update: %s", strings.Join(u.Providers, ", "))
	if slices.Contains(u.Providers, providers.Protonvpn) {
		node.Appendf("Proton VPN API cookies: %s", gosettings.ObfuscateKey(*u.ProtonVPNCookies))
		node.Appendf("Proton VPN API x-pm-uid: %s", gosettings.ObfuscateKey(*u.ProtonVPNUID))
		node.Appendf("Proton VPN API x-pm-appversion: %s", *u.ProtonVPNAppVersion)
	}

	return node
}

func (u *Updater) read(r *reader.Reader) (err error) {
	u.Period, err = r.DurationPtr("UPDATER_PERIOD")
	if err != nil {
		return err
	}

	u.DNSAddress, err = readUpdaterDNSAddress()
	if err != nil {
		return err
	}

	u.MinRatio, err = r.Float64("UPDATER_MIN_RATIO")
	if err != nil {
		return err
	}

	u.Providers = r.CSV("UPDATER_VPN_SERVICE_PROVIDERS")

	u.ProtonVPNCookies = r.Get("UPDATER_PROTONVPN_COOKIES")
	u.ProtonVPNUID = r.Get("UPDATER_PROTONVPN_UID")
	u.ProtonVPNAppVersion = r.Get("UPDATER_PROTONVPN_APPVERSION")

	return nil
}

func readUpdaterDNSAddress() (address string, err error) {
	// TODO this is currently using Cloudflare in
	// plaintext to not be blocked by DNS over TLS by default.
	// If a plaintext address is set in the DNS settings, this one will be used.
	// use custom future encrypted DNS written in Go without blocking
	// as it's too much trouble to start another parallel unbound instance for now.
	return "", nil
}
