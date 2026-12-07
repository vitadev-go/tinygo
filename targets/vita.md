# PlayStation Vita target

Set `VITASDK` to the VitaSDK installation directory, then build a Go program
into an ARMv7-A ELF. The SDK stubs are linked through TinyGo's normal linker
flags:

```sh
vita_link_flags="-L${VITASDK}/arm-vita-eabi/lib -u sceIoWrite -u sceIoRead -u sceKernelGetProcessTimeWide -u sceKernelDelayThread -u sceKernelExitProcess -u sceKernelAllocMemBlock -u sceKernelGetMemBlockBase -u sceKernelFreeMemBlock -u sceKernelGetThreadId -u sceKernelGetThreadInfo -u memcpy -u memmove -u memset -u sceSysmoduleLoadModule -lSceIofilemgr_stub -lSceLibKernel_stub -lSceKernelThreadMgr_stub -lSceSysmem_stub -lSceLibc_stub -lSceSysmodule_stub -lSceNet_stub -lSceNetCtl_stub -lm"
tinygo build -target=vita \
  -ldflags="'-extldflags=$vita_link_flags'" \
  -o app.elf .
```

Convert the ELF into the Vita executable format with VitaSDK:

```sh
vita-elf-create app.elf app.velf
vita-make-fself app.velf eboot.bin
```

This target uses the conservative garbage collector. Runtime output and timing
use VitaSDK kernel and I/O imports.

The Vita `net` package registers a netdev that supports IPv4 sockets and DNS
for TCP and UDP. Before making requests, the application must load
`SCE_SYSMODULE_NET`, initialize SceNet with a persistent aligned 1 MiB buffer,
initialize SceNetCtl, and confirm that the interface is connected. The
`vitasdk-go` module provides bindings for these calls. TLS sockets and IPv6 are
not implemented yet.
