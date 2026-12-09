//go:build vita

package machine

const deviceName = "PlayStation Vita"

const (
	PinInput PinMode = iota
	PinOutput
	PinInputPullup
	PinInputPulldown
)

func (Pin) Configure(PinConfig) {}

func (Pin) Set(bool) {}

func (Pin) Get() bool { return false }
