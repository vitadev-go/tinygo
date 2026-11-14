//go:build vita

package runtime

import "unsafe"

const zeroSizeAllocPtr uintptr = 16

//go:linkname sceIoWrite sceIoWrite
//go:noescape
func sceIoWrite(fd int32, buf unsafe.Pointer, size uint32) int32

//go:linkname sceIoRead sceIoRead
//go:noescape
func sceIoRead(fd int32, buf unsafe.Pointer, size uint32) int32

//go:linkname sceKernelGetProcessTimeWide sceKernelGetProcessTimeWide
func sceKernelGetProcessTimeWide() uint64

//go:linkname sceKernelDelayThread sceKernelDelayThread
func sceKernelDelayThread(delay uint32) int32

//go:linkname sceKernelExitProcess sceKernelExitProcess
func sceKernelExitProcess(code int32) int32

func putchar(c byte) {
	sceIoWrite(1, unsafe.Pointer(&c), 1)
}

func getchar() byte {
	var c byte
	if sceIoRead(0, unsafe.Pointer(&c), 1) == 1 {
		return c
	}
	return 0
}

func buffered() int {
	return 0
}

//export module_start
func moduleStart(args uintptr, argp unsafe.Pointer) int32 {
	if !initVitaGC() {
		println("TinyGo: failed to initialize Vita memory")
		sceKernelExitProcess(1)
		return 1
	}
	run()
	return 0
}

func ticksToNanoseconds(ticks timeUnit) int64 {
	return int64(ticks) * 1000
}

func nanosecondsToTicks(ns int64) timeUnit {
	ticks := ns / 1000
	if ns > 0 && ns%1000 != 0 {
		ticks++
	}
	return timeUnit(ticks)
}

func ticks() timeUnit {
	return timeUnit(sceKernelGetProcessTimeWide())
}

func sleepTicks(d timeUnit) {
	if d <= 0 {
		return
	}
	if d > timeUnit(^uint32(0)) {
		d = timeUnit(^uint32(0))
	}
	sceKernelDelayThread(uint32(d))
}

func exit(code int) {
	sceKernelExitProcess(int32(code))
	abort()
}

func abort() {
	sceKernelExitProcess(1)
	for {
	}
}
