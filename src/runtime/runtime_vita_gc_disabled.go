//go:build vita && !gc.conservative && !gc.precise && !gc.leaking

package runtime

func initVitaGC() bool {
	return true
}
