// Package clock stellt die echte Uhr-Implementierung für production bereit.
package clock

import "time"

// SystemClock implementiert core.Clock mit der Systemzeit.
type SystemClock struct{}

// Now gibt die aktuelle Systemzeit zurück.
func (SystemClock) Now() time.Time { return time.Now() }
