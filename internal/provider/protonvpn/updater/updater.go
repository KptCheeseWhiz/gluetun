package updater

import (
	"net/http"

	"github.com/qdm12/gluetun/internal/provider/common"
)

type Updater struct {
	client     *http.Client
	cookies    string
	uid        string // x-pm-uid header
	appVersion string // x-pm-appversion header (e.g. linux-vpn@4.14.0)
	warner     common.Warner
}

func New(client *http.Client, warner common.Warner, cookies, uid, appVersion string) *Updater {
	return &Updater{
		client:     client,
		cookies:    cookies,
		uid:        uid,
		appVersion: appVersion,
		warner:     warner,
	}
}
