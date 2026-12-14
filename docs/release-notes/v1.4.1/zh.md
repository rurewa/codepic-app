### 修复：静态 Linux 二进制文件
在 `v1.4.0` 中，Linux 二进制文件（`codepic-linux-amd64`、`codepic-linux-amd64-cjk`）以及 `.deb`/`.rpm` 包是动态链接到 **glibc 2.34** 的。在 glibc 较旧的发行版上 —— 尤其是 **ALT Linux 10**（glibc 2.32）—— CodePic 无法启动：

/lib64/libc.so.6: version `GLIBC_2.34' not found (required by codepic)


现已修复：Linux 构建使用 **musl** 编译，完全**静态**，不依赖系统的 glibc。所有 Linux 产物 —— 普通二进制文件和两个包 —— 现在可在任何发行版上运行，无论 glibc 版本如何。

```bash
# 验证二进制文件是否为静态
ldd codepic-linux-amd64
# → not a dynamic executable
```

底层变更
- Linux GUI 现在在 golang:alpine 容器中使用 CGO_ENABLED=1 和 -linkmode external -extldflags=-static 构建。-
如果生成的二进制文件不是静态的，CI 会立即失败 —— 此类回归不会再出现。-
- Windows 构建不变 —— mingw 输出不依赖 glibc。-
- 注意： 如果您下载了 v1.4.0 且它在您的系统上- 正常工作，不会有什么被破坏 —— 此版本只是让相同的二进制文件可移植到更多发行版。Windows 和 CLI 产物完全相同。

完整历史：[CHANGELOG.md](/CHANGELOG.md)