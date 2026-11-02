# PlayStation Vita target

Set `VITASDK` to the VitaSDK installation directory, then build a Go program
into an ARMv7-A ELF. The SDK stubs are linked through TinyGo's normal linker
flags:

```sh
vita_link_flags="-L${VITASDK}/arm-vita-eabi/lib -u sceIoWrite -u sceIoRead -u sceKernelGetProcessTimeWide -u sceKernelDelayThread -u sceKernelExitProcess -lSceIofilemgr_stub -lSceLibKernel_stub -lSceKernelThreadMgr_stub"
tinygo build -target=vita \
  -ldflags="'-extldflags=$vita_link_flags'" \
  -o app.elf .
```

Convert the ELF into the Vita executable format with VitaSDK:

```sh
vita-elf-create app.elf app.velf
vita-make-fself app.velf eboot.bin
```

This target currently uses the `none` garbage collector. Runtime output and
timing use VitaSDK kernel and I/O imports.
