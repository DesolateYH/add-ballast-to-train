package train

import (
	_ "embed"
	"time"
)

//go:embed station_short_name.json
var stationShortnameBytes []byte

func formatDate(rawDate time.Time) string {
	return rawDate.Format(time.DateOnly)
}
