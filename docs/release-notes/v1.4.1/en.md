### Fixed: static Linux binaries
In v1.4.0, the Linux binaries (`codepic-linux-amd64`, `codepic-linux-amd64-cjk`) and the `.deb`/`.rpm` packages were dynamically linked against **glibc 2.34**. On distributions with older glibc — most notably **ALT Linux 10** (glibc 2.32) — CodePic failed to start with:

/lib64/libc.so.6: version `GLIBC_2.34' not found (required by codepic)


This is now fixed: Linux builds are compiled against **musl** and are fully **static**, with no dependency on the system's glibc. All Linux artifacts — the plain binary and both packages — now run on any distribution, regardless of glibc version.

```bash
# verify the binary is static
ldd codepic-linux-amd64
# → not a dynamic executable
```

What changed under the hood
- Linux GUI is now built in a golang:alpine container with CGO_ENABLED=1 and -linkmode external -extldflags=-static.
- The CI pipeline fails early if the resulting binary is not statically linked, so this regression cannot slip through again.
- Windows builds are unchanged — mingw output does not depend on glibc.

Note: if you downloaded v1.4.0 and it worked on your system, nothing breaks — this release just makes the same binaries portable to more distributions. Windows and CLI artifacts are identical.

Full history: [CHANGELOG.md](/CHANGELOG.md)