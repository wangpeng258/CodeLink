<p align="center"><img src="resources/logo.png" width="96" height="96" alt="码达"></p>

# CodeLink（码达）

**手机验证码，电脑即刻复制。** 在 iPhone 上用快捷指令转发含「码」的整条短信，Windows 客户端负责提取验证码、复制和提醒。选中一条记录就能查看短信原文。

简体中文 · [English](README.en.md) · [下载正式版](https://github.com/wangpeng258/CodeLink/releases) · [构建与发布](#github-actions-构建与发布) · [变更记录](CHANGELOG.md)

[![Windows 构建](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml/badge.svg)](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)

![CodeLink 浅色主界面，验证码与短信均为模拟数据](docs/home.png)

## 工作原理

1. iOS 的「信息」自动化检测新收到的短信。如果正文包含简体字 **码**，快捷指令就经 HTTPS 把**这一条短信的完整正文**发送到指定的 ntfy Topic。
2. CodeLink 通过 [ntfy SSE](https://docs.ntfy.sh/subscribe/api/#subscribe-as-sse-stream) 保持长连接，在电脑上完成来源过滤、文本匹配和验证码识别。手机端无需写正则。
3. 通过过滤的短信进入本机历史。识别到新验证码时，程序默认只把验证码写入剪贴板，并显示 Windows 桌面通知。未识别到验证码的短信仍可查看原文，剪贴板和最新验证码保持不变。

> **先配置私有 Topic，再开启自动化。** 「码」也会匹配会员码、取件码等短信。完整正文会经过所选的 ntfy 服务，服务端能读取内容。请使用有读写权限控制的 HTTPS 服务，给手机发布权限、电脑订阅权限。公开 Topic 存在被旁观或被他人注入消息的风险。电脑端过滤发生在转发之后，若要限制上传范围，请在手机端限制发送人。

## 快速开始

### 1. 在 Windows 上接收

从 [Releases](https://github.com/wangpeng258/CodeLink/releases) 下载与设备匹配的 EXE。正式版尚未发布时，可登录 GitHub，打开 [Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)，从最近一次成功运行的 **Artifacts** 下载对应压缩包并解压。构建产物保留 30 天。

| 设备 | 选择的文件名后缀 |
| --- | --- |
| Intel 或 AMD 64 位电脑 | `windows-amd64.exe` |
| Windows on ARM 设备 | `windows-arm64.exe` |

1. 把 EXE 放进自己可写的固定目录，双击启动。无需管理员权限、Go 环境或额外界面运行库。
2. 在 **订阅管理** 填写服务地址、Topic 和订阅令牌。服务地址例如 `https://ntfy.example.com`，Topic 单独填写，令牌框只填令牌值。请将示例替换成自己的配置。
3. 保存后等左下角显示 **已连接**。关闭或最小化窗口会隐藏到托盘，右键托盘图标可暂停、重连、检查更新或退出。

### 2. 在 iPhone 上转发整条短信

1. 打开 **快捷指令 → 自动化 → 新建自动化 → 信息**，在 **信息包含** 填一个字 `码`。按需要限制发件人，并在系统提供该选项时选择 **立即运行**。[Apple 信息触发条件](https://support.apple.com/zh-cn/guide/shortcuts/apdd711f9dff/ios)
2. 添加 **文本** 操作。点变量选择 **快捷指令输入** 里的信息正文（内容），只放这个变量，保留整条短信。不要在手机上截取数字。
3. 添加 **获取 URL 内容**，地址填 `https://<服务域名>/<私有Topic>`，方法选 `POST`。请求体选 **文件**，值选上一步的文本。发布地址结尾不加 `/sse`。[Apple 请求体说明](https://support.apple.com/zh-cn/guide/shortcuts/apd58d46713f/ios)
4. 设置下面的标头并保存。需要接收繁体或英文短信时，可另建包含 `碼`、`verification code` 或 `OTP` 的自动化。

| HTTP 标头 | 值 | 用途 |
| --- | --- | --- |
| `Content-Type` | `text/plain; charset=utf-8` | 发送原始文本 |
| `Authorization` | `Bearer <手机发布令牌>` | 服务要求鉴权时使用 |
| `X-Cache` | `no` | 建议关闭此消息的服务端缓存 |
| `X-Firebase` | `no` | 建议关闭此消息的 Firebase 转发 |

客户端仅监听实时消息。关闭缓存后，电脑离线时可能错过短信。详见 [ntfy 发布参数](https://docs.ntfy.sh/publish/)。

### 3. 用模拟短信验证

可先在手动快捷指令中把「文本」变量临时换成下列内容，逐条运行。确认后再使用自动化输入。

| 测试正文 | 电脑端预期结果 |
| --- | --- |
| `【示例】您的验证码是 012345，5 分钟内有效。` | 显示和复制 `012345`，保留前导零和整条原文 |
| `【书店】到店请出示会员码。` | 显示「未识别验证码」，可读原文，不触发复制或验证码提醒 |

如需明确发送方，可把下列 JSON 序列化为文本发送到同一 Topic。用字典生成 JSON，可保留正文中的引号和换行。结构化输入只接受 `type=sms`，`content` 是完整原文，接收时间由电脑记录。

```json
{"type":"sms","sender":"Example","content":"Your verification code is 012345."}
```

## 阅读短信与调整识别

- **验证码** 页面显示最新验证码和最近三条短信。单击条目阅读下方原文，双击有验证码的记录再次复制。**历史记录** 可搜索原文、来源、数字、日期和时间。
- **识别规则** 优先执行自定义提取规则，再匹配中英文关键词附近的 4–8 位数字。内置规则尽量排除电话、金额、日期和订单号，识别结果仍需核对。纯数字默认不会触发复制。
- **来源白名单** 用逗号分隔，留空允许全部。来源取自 JSON 的 `sender` 或纯文本开头的 `【来源】`、`[Source]`。别名每行一条，例如 `10600=示例银行`。来源标签无法验证发布者身份。
- **提取规则** 每行一个 [Go 正则表达式](https://pkg.go.dev/regexp/syntax)，最多 16 条，每条只含一个捕获组，例如 `(?i)PIN[: ]+([0-9]{4,8})`。可另设正文必须匹配和排除条件，未通过过滤的消息不入库。
- **订阅管理** 最多同时启用 16 个 Topic，各自连接和重试。默认心跳周期为 30 秒，连续两个周期没有 SSE 活动才断开，每 5 秒重试，最多 10 次。达到上限后可手动重连。
- **偏好设置** 支持简体中文、繁體中文和 English，可调整深浅主题、开机启动、通知时长、自动复制、剪贴板清理计时和 `Ctrl + Alt + V` 复制最新验证码。定时清理只处理程序写入且之后未改变的内容。
- 同一来源的相同验证码默认在 60 秒内只复制、提醒一次。不同事件的原文仍会保留。同一订阅重复送达的相同消息 ID 会被忽略。

## 检查更新与自动更新

| 选择 | 操作与行为 |
| --- | --- |
| 手动更新 | 在 **关于与更新** 或托盘菜单点击 **检查更新**。找到可安装版本后，点击 **更新并重启** 并确认 |
| 只接收提醒 | 在 **偏好设置** 开启 **自动检查更新**，保存后、启动时及每 24 小时检查正式版 |
| 自动更新 | 再开启 **自动安装正式版更新**。下载并校验后，程序等窗口隐藏到托盘才重启。暂停监听、设置未保存或剪贴板待清理时会暂缓 |

两个自动选项默认关闭。更新器仅查询本仓库 [最新正式 Release](https://github.com/wangpeng258/CodeLink/releases/latest)，跳过预发布版本和普通 Actions 构建。它会核对当前架构、[GitHub 提供的 SHA-256 摘要](https://docs.github.com/en/rest/releases/releases)、`SHA256SUMS.txt`、Go 程序路径和内嵌版本。缺少校验资料时请查看发布页。校验依赖 GitHub 仓库与 HTTPS，程序没有独立的代码签名。

安装时旧程序保留为 `原文件名.exe.previous`。若无法启动新进程，程序会尝试恢复旧文件。目录不可写时，可退出托盘程序后手动替换 EXE。版本回退前请备份数据，旧版可能无法读取新的加密历史。

## 隐私与本机文件

文件位于 `%APPDATA%\CodeLink`。

| 文件 | 内容及保留方式 |
| --- | --- |
| `config.json` | 地址和 Topic 为明文，订阅令牌使用当前 Windows 账户的 [DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) 保护 |
| `history.json` | 每条短信的来源、原文、验证码、时间和复制状态一起加密。默认保留 50 条，上限 1,000 条，密文总量约 16 MiB，先移除最旧记录 |
| `logs\app.log` | 仅写固定事件，约 256 KiB 轮转，额外保留一份。日志不写入原文、验证码、Topic 或令牌 |

首次读取旧版历史时会加密迁移，旧记录无法补回原文。文件损坏或当前用户无法解密时会暂停写入。将 **保存数量** 设为 `0` 会清空历史并停止保存，此时仅在当前会话保留最新验证码。

本机加密无法阻止当前账户下的程序读取数据。通知中心、剪贴板历史和跨设备同步可能另有副本。清空 CodeLink 历史不会删除这些副本。移除程序前请关闭开机启动，从托盘退出，删除 EXE 和备份。确认不再需要数据后再删除配置目录。

## 技术与本地构建

CodeLink 使用 Go 标准库和 `golang.org/x/sys/windows`，通过 Win32、GDI、DWM 和系统托盘 API 实现界面。通知优先使用 WinRT Toast，失败时回退到托盘气泡。网络层使用 `net/http` 和可取消的 SSE 订阅。无需数据库、WebView 或额外的 CodeLink 后端。

在 Windows 上安装 [go.mod](go.mod) 指定的 Go 和 PowerShell 7，在项目根目录运行下列命令。

```powershell
./scripts/build.ps1 -Verify
./scripts/package.ps1
```

构建脚本校验依赖，运行 `go vet` 和测试，由 [Logo](resources/logo.png) 生成多尺寸图标并嵌入清单，关闭 CGO，输出两个 Windows GUI 程序到 `dist`。可用 `-Arch amd64` 或 `-Arch arm64` 单独构建。第二条命令需要两个架构的文件，只在本地生成 `release` 目录和校验清单。

## GitHub Actions 构建与发布

进入 [Actions → Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)，点击 **Run workflow**，选择分支和操作后运行。

| 下拉选项 | 完成后的结果 |
| --- | --- |
| **仅构建**（默认） | 在 x64 与 ARM64 Windows 运行器分别测试和编译，上传两个 Artifacts |
| **构建并发布** | 两个架构都成功后，从同一次运行取出 EXE，校验版本，为本次提交创建标签及正式 Release，附两个带版本号的 EXE 和 `SHA256SUMS.txt` |

普通 `main` 推送和面向 `main` 的 PR 仅构建。推送 `v*` 标签也可触发发布。发版前请同步 [应用版本](internal/app/update.go) 和 [清单版本](resources/manifest.xml)，例如 `1.3.0` 与 `1.3.0.0` 会生成 `v1.3.0`。版本不一致或标签已指向其他提交时会停止发布。只有[发布任务](.github/workflows/release.yml)申请仓库写权限。

[验证清单](docs/testing.md) · [MIT 许可证](LICENSE)

如有任何意见或报错，请访问项目网址 [https://github.com/wangpeng258/CodeLink](https://github.com/wangpeng258/CodeLink)。反馈时请附 Windows 版本、程序版本和模拟复现步骤，并隐去所有短信、验证码、Topic 和令牌。
