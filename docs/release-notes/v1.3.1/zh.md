### 修复：v1.3.0 中缺少 Windows 归档
v1.3.0 缺少 `codepic-windows-amd64.zip` 和 `codepic-windows-amd64-cjk.zip` —— CI 中收集产物的步骤没有显式检查文件是否存在，而 `fyne-cross` 在此 runner 上产生的输出与预期名称不匹配。Windows 的 GUI 仍可通过 CLI 可执行文件获取，但独立归档缺失。

此版本包含两个版本的 Windows GUI 归档。没有代码更改 —— 仅修复 CI 打包。