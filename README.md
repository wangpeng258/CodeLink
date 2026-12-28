# CodeLink（码达）

[![Windows 构建](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml/badge.svg)](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-006d64)](LICENSE)

**手机验证码，电脑即刻复制。** CodeLink 是一个 Windows 托盘工具。iPhone 快捷指令将选定的短信发送到 ntfy，电脑通过 SSE 订阅消息。识别到验证码后，CodeLink 可以自动复制并显示桌面通知。

![CodeLink 浅色主界面，使用模拟数据](docs/home.png)

## 下载与启动

打开 [GitHub Actions](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)，进入最近一次成功的构建，在页面下方的 **Artifacts** 下载对应的压缩包并解压。下载 Actions 产物需要登录 GitHub，产物保留 30 天。带版本标签的正式构建会出现在 [Releases](https://github.com/wangpeng258/CodeLink/releases)。

| Windows 设备 | 可执行文件 |
| --- | --- |
| Intel / AMD 64 位电脑 | `CodeLink-windows-amd64.exe` |
| ARM64 电脑，例如搭载骁龙处理器的设备 | `CodeLink-windows-arm64.exe` |

1. 将 EXE 放进固定目录，双击运行。无需安装 Go、WebView、数据库或额外 GUI 运行库，无需管理员权限。
2. 首次启动进入 **订阅管理**。填写与手机端一致的 Topic，按需修改服务地址和 Bearer Token。令牌输入框只填令牌值。
3. 保存后查看左下角的连接状态。连接成功后，先用下面的模拟消息验证流程。
4. 关闭窗口或最小化会隐藏到系统托盘。点击托盘图标可打开主界面，右键菜单可暂停、重连、切换语言或退出。已有订阅时，正常启动直接进入托盘。

> **先保护好订阅。** 使用有访问控制的私有 Topic，或使用自己的 HTTPS ntfy 服务。公开可读写的 Topic 可能让其他人看到验证码或发来伪造消息。手机使用发布权限，电脑使用订阅权限。不要把真实 Topic、Token、短信或本地配置贴进 Issue、截图或提交记录。

## iPhone 快捷指令

先在「快捷指令」中创建一条可手动运行的测试指令。

1. 添加「文本」，填写 `【示例】您的验证码是 012345，请勿泄露。`。
2. 添加「获取 URL 内容」，URL 为 `https://<你的服务>/<你的私有Topic>`，方法选择 `POST`。将请求体设置为「文件」，内容选择上一步的文本，按 UTF-8 纯文本发送。手机端发布地址末尾没有 `/sse`。
3. 按下表设置标头。运行指令后，已连接的电脑应显示 `012345`。默认自动复制会替换剪贴板当前内容。
4. 验证成功后，在「自动化」中使用「信息」触发器，限制为需要的发送人或包含验证码关键词的短信。用自动化输入中的信息内容替换测试文本。根据 iOS 版本选择可用的立即运行选项。

| HTTP 标头 | 值 | 用途 |
| --- | --- | --- |
| `Content-Type` | `text/plain; charset=utf-8` | 发送短信文本 |
| `Authorization` | `Bearer <手机端发布令牌>` | 需要鉴权时使用 |
| `X-Cache` | `no` | 要求 ntfy 不缓存这条消息 |
| `X-Firebase` | `no` | 要求 ntfy 不通过 Firebase 转发 |

关闭缓存后，电脑离线时可能错过消息。客户端只监听实时数据，不主动回放旧验证码。详见 [ntfy 发布说明](https://docs.ntfy.sh/publish/) 和 [SSE 订阅说明](https://docs.ntfy.sh/subscribe/api/#subscribe-as-sse-stream)。

需要明确来源时，可把下面的 JSON 序列化为文本发送到同一 Topic。建议用快捷指令「词典」组织内容后转换成 JSON，避免短信里的引号、换行破坏格式。

```json
{
  "type": "sms",
  "sender": "Example",
  "content": "Your verification code is 012345.",
  "timestamp": 1798423740
}
```

结构化消息只处理 `type=sms`。纯文本可以在正文前加 `【来源】` 或 `[Source]`。接收时间以电脑本地时间为准。

## 日常操作

| 页面 | 操作 |
| --- | --- |
| 验证码 | 查看最新验证码和最近四条记录。按按钮再次复制，双击记录也可复制 |
| 历史记录 | 搜索来源、数字、日期或时间。选择后复制，清空需要确认 |
| 订阅管理 | 新增、修改、删除服务和 Topic，每个订阅独立显示状态。最多同时启用 16 个订阅 |
| 识别规则 | 编辑来源白名单、来源别名、提取规则以及正文包含和排除条件 |
| 偏好设置 | 保存后立即应用语言、深浅主题、自动复制、开机启动、通知时长和快捷键等选项 |
| 关于 | 手动检查更新或打开 GitHub 发布页 |

### 识别与过滤

内置规则识别中英文验证码关键词附近的 4–8 位连续数字，保留前导零。规则会避开长号码、常见金额、订单号及日期。仅有数字且未命中自定义规则时不复制。识别属于启发式判断，建议用模拟短信检查自己的格式。

- **来源白名单**使用逗号分隔原始来源，忽略英文大小写。留空允许全部，启用后无来源消息会被过滤。来源由发布端提供，无法证明发布者身份。
- **来源别名**每行一项，例如 `10600=示例银行`。别名用于历史和通知。
- **正文过滤**支持 [Go 正则表达式](https://pkg.go.dev/regexp/syntax)。例如必须匹配 `登录|sign in`，排除 `广告|促销`。两个框均可留空。
- **优先提取**每行一个表达式，按顺序执行，最多 16 条，每条恰好包含一个捕获组。例如 `(?i)PIN[: ]+([0-9]{4,8})`。捕获结果必须为 4–8 位完整数字。没有匹配时继续使用内置规则。

### 默认设置

| 设置 | 默认值 | 行为 |
| --- | --- | --- |
| 服务地址 | `https://ntfy.sh` | Topic 必填。普通 HTTP 仅允许无令牌的本机回环调试 |
| 心跳 / 重试 | 30 秒 / 5 秒 | 超过两个心跳周期无 SSE 行才断开，含注释的心跳也计入活动 |
| 最大重试 | 10 次 | 首次连接失败后最多再试 10 次，成功重置计数。暂停后可手动重连 |
| 历史 | 50 条 | **验证码在本机明文保存**。设为 0 会清空并停止持久化，只在当前会话显示最新码 |
| 去重 | 60 秒 | 同一来源和验证码在窗口内只处理一次。设为 0 可关闭，消息 ID 仍会去重 |
| 自动复制 / 定时清空 | 开 / 0 秒 | 0 关闭计时。启用后只清空仍由本程序持有且未被改写的剪贴板 |
| 全局快捷键 | 关 | 启用 `Ctrl + Alt + V` 可复制最新验证码 |
| 语言 / 主题 | 简体中文 / 浅色 | 支持 English、繁體中文和暗黑模式 |
| 开机启动 / 长通知 | 关 / 关 | 开机启动使用当前用户注册表。通知可选短或长，实际时长由 Windows 控制 |
| 自动检查更新 | 关 | 开启后在启动时及每 24 小时读取本仓库最新正式版本，不自动下载安装 |

## 隐私与文件

- `%APPDATA%\CodeLink\config.json` 存放配置。Topic 和地址是明文，Token 通过 Windows DPAPI 绑定当前用户。更换服务器需重新填写或移除原令牌。
- `%APPDATA%\CodeLink\history.json` 只存 ID、来源、验证码、接收时间、是否复制。配置和历史均通过同目录临时文件替换写入。损坏的配置会回退到默认设置。
- `%APPDATA%\CodeLink\logs\app.log` 只写固定事件描述。单个日志约 256 KiB，另保留一份轮转文件。程序没有遥测。
- 短信正文会经过你选择的 ntfy 服务器。Windows 通知中心、剪贴板历史、云同步或其他剪贴板工具可能另有副本。清空 CodeLink 历史无法删除这些副本。
- 桌面提醒优先使用 WinRT Toast。点击通知通过专用协议打开主界面。WinRT 调用失败时回退到托盘气泡。系统专注模式或通知设置可能阻止横幅显示。

### 移除

在偏好设置关闭开机启动，从托盘退出，再删除 EXE。需要删除本地记录时，先确认不再需要配置与历史，再移除 `%APPDATA%\CodeLink`。通知注册位于 `HKCU\Software\Classes\AppUserModelId\Wangpeng258.CodeLink` 和 `HKCU\Software\Classes\codelink-wp258`，开机启动值为 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\CodeLink`。

## 从源码构建

开发环境使用 `go.mod` 指定版本的 Go 和 PowerShell。运行时只使用 Go 标准库、`golang.org/x/sys/windows` 及系统 API。脚本用 Go 生成两套资源对象，嵌入图标、DPI 清单与 Common Controls 清单，不需要 GCC 或 Windows SDK。

```powershell
./scripts/build.ps1 -Verify
```

输出位于 `dist`。可加 `-Arch amd64` 或 `-Arch arm64`。构建关闭 CGO，使用 `-trimpath` 和 Windows GUI 子系统。

[构建工作流](.github/workflows/build.yml) 在 main 推送、面向 main 的 PR 和手动触发时运行。两个架构分别在 GitHub 托管 Windows 运行器上执行依赖校验、`go vet`、`go test`、编译和 PE 检查。真实剪贴板测试仅在指定的托管运行器上启用。

推送 `v` 开头的标签将触发独立的 [发布工作流](.github/workflows/release.yml)。请使用 `v主版本.次版本.修订号`，并先同步源码与清单版本。工作流复用构建任务，只有发布任务可写入 Release。产物包含两个版本化 EXE 及 `SHA256SUMS.txt`。

[变更记录](CHANGELOG.md) · [验证清单](docs/testing.md) · [MIT 许可证](LICENSE)
