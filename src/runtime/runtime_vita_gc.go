//go:build vita && (gc.conservative || gc.precise || gc.leaking)

package runtime

import "unsafe"

const (
	vitaHeapSize             = 16 * 1024 * 1024
	vitaMemBlockTypeUserMain = 0x0C20D060
)

var (
	heapStart uintptr
	heapEnd   uintptr
	stackTop  uintptr
	heapName  = [12]byte{'t', 'i', 'n', 'y', 'g', 'o', '-', 'h', 'e', 'a', 'p', 0}
)

type vitaThreadInfo struct {
	Size                 uint32
	ProcessID            int32
	Name                 [32]byte
	Attr                 uint32
	Status               uint32
	Entry                unsafe.Pointer
	Stack                unsafe.Pointer
	StackSize            int32
	InitPriority         int32
	CurrentPriority      int32
	InitCPUAffinityMask  int32
	CurrentCPUAffinity   int32
	CurrentCPU           int32
	LastExecutedCPU      int32
	WaitType             uint32
	WaitID               int32
	ExitStatus           int32
	RunClocks            uint64
	InterruptPreemptions uint32
	ThreadPreemptions    uint32
	ThreadReleases       uint32
	ChangeCPUCount       int32
	NotifyCallback       int32
	Reserved             int32
}

var (
	_ [0x80 - unsafe.Sizeof(vitaThreadInfo{})]byte
	_ [unsafe.Sizeof(vitaThreadInfo{}) - 0x80]byte
)

//go:linkname sceKernelAllocMemBlock sceKernelAllocMemBlock
func sceKernelAllocMemBlock(name *byte, blockType uint32, size uint32, options unsafe.Pointer) int32

//go:linkname sceKernelGetMemBlockBase sceKernelGetMemBlockBase
//go:noescape
func sceKernelGetMemBlockBase(uid int32, base *unsafe.Pointer) int32

//go:linkname sceKernelFreeMemBlock sceKernelFreeMemBlock
func sceKernelFreeMemBlock(uid int32) int32

//go:linkname sceKernelGetThreadId sceKernelGetThreadId
func sceKernelGetThreadId() int32

//go:linkname sceKernelGetThreadInfo sceKernelGetThreadInfo
//go:noescape
func sceKernelGetThreadInfo(threadID int32, info *vitaThreadInfo) int32

func initVitaGC() bool {
	blockID := sceKernelAllocMemBlock(&heapName[0], vitaMemBlockTypeUserMain, vitaHeapSize, nil)
	if blockID < 0 {
		return false
	}

	var base unsafe.Pointer
	if sceKernelGetMemBlockBase(blockID, &base) < 0 || base == nil {
		sceKernelFreeMemBlock(blockID)
		return false
	}

	var info vitaThreadInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if sceKernelGetThreadInfo(sceKernelGetThreadId(), &info) < 0 || info.Stack == nil || info.StackSize <= 0 {
		sceKernelFreeMemBlock(blockID)
		return false
	}

	heapStart = uintptr(base)
	heapEnd = heapStart + vitaHeapSize
	stackTop = uintptr(info.Stack) + uintptr(info.StackSize)
	return true
}

func growHeap() bool {
	return false
}
