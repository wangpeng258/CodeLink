<p align="center"><img src="resources/logo.png" width="88" height="88" alt="码达"></p>

# CodeLink 码达

**手机收到验证码，电脑直接粘贴。** iPhone 的快捷指令把含「码」的整条短信发到你指定的 ntfy 频道（Topic）。CodeLink 在 Windows 上实时接收，提取并复制验证码。你可以在电脑上核对短信原文。

简体中文 · [English](README.en.md) · [下载正式版](https://github.com/wangpeng258/CodeLink/releases/latest) · [1.4.2 构建](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) · [常见问题](#常见问题)

![码达主界面，点击最近短信可查看原文。图中为模拟数据](docs/home.png)

## 第一步　下载并打开

1. 在 [Releases](https://github.com/wangpeng258/CodeLink/releases/latest) 的 **Assets** 下下载一个 EXE。大多数 Intel、AMD 电脑选 `windows-amd64.exe`，Windows ARM 电脑选 `windows-arm64.exe`。不确定时看 **Windows 设置 → 系统 → 系统信息（关于）→ 系统类型**。
2. 把 EXE 放进自己可写的固定文件夹，双击打开。首次运行会进入 **订阅管理**。
3. 如果正式版尚未包含 1.4.2，可登录 GitHub，进入 [Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) 最近一次成功构建，在 **Artifacts** 下载对应架构并解压。

## 第二步　让电脑连接 ntfy

把 Topic 理解成手机和电脑约好的频道。准备一个只有你能发布和订阅的[私有 ntfy Topic](https://docs.ntfy.sh/config/#access-control)。可以使用支持访问控制的托管服务或自建服务。

> 短信全文会经过 ntfy 服务器。请使用可信的 HTTPS 服务和有权限控制的私有频道。下表是虚构示例，请换成自己的信息。不要把真实短信发到公开 Topic。

| 订阅管理中的字段 | 怎么填 |
| --- | --- |
| 标题 | 自己起名，如 `工作手机` 或 `个人手机`。只在电脑上显示，留空时显示服务器名称 |
| Topic | 只填频道名，如 `demo-work-8921`。这里不要填完整网址 |
| ntfy 服务地址 | 只填服务根地址，如 `https://ntfy.example.com`，末尾不加 Topic 和 `/sse` |
| Bearer Token | 需要鉴权时填电脑的订阅令牌，不加 `Bearer` 前缀 |

点击 **保存**。左下角显示 **已连接** 就可以开始测试了。接收多部手机的短信时，点 **新增订阅**，给每部手机设置不同的标题和 Topic。

![订阅管理，工作手机和个人手机有各自的连接状态与最近心跳](docs/subscriptions.png)

**最近心跳时间** 记录本次运行中电脑收到该频道心跳的本地时间。刚连上时显示「等待心跳」。暂停或断线后仍保留上次时间，请同时看「连接状态」。

## 第三步　在 iPhone 上先发一条测试短信

先用模拟内容测试，方便判断问题出在转发还是识别。

1. 打开 **快捷指令**，点右上角 **＋**，添加 **文本**，输入 `【示例】您的登录验证码是 012345，5 分钟内有效。`
2. 添加 **获取 URL 内容**。网址填「服务地址 + / + Topic」，按上表示例就是 `https://ntfy.example.com/demo-work-8921`。
3. 展开操作，方法选 **POST**，请求体选 **文件**，文件变量选第 1 步的 **文本**。按下表添加标头。[Apple 请求设置说明](https://support.apple.com/zh-cn/guide/shortcuts/apd58d46713f/ios)
4. 点运行。电脑应该显示 **012345**。打开记事本按 `Ctrl + V`，确认前导零也在。点最近短信可以查看整条原文。

| 标头 | 值 |
| --- | --- |
| `Content-Type` | `text/plain; charset=utf-8` |
| `Authorization` | 需要鉴权时填 `Bearer <手机的发布令牌>`，Bearer 后有一个空格 |
| `X-Cache` | 建议填 `no`，要求服务端不缓存这条消息 |
| `X-Firebase` | 建议填 `no`，要求服务端不经 Firebase 转发 |

## 第四步　收到短信时自动转发

1. 进入 **快捷指令 → 自动化 → 新建自动化 → 信息**。在 **信息包含** 中只填一个字 `码`，按需限制发件人，选择 **立即运行**（如果有此选项）。[Apple 信息触发条件](https://support.apple.com/zh-cn/guide/shortcuts/apdd711f9dff/ios)
2. 在自动化中添加与上一步相同的「文本」和「获取 URL 内容」操作。把模拟短信换成变量 **快捷指令输入 → 信息内容**，让「文本」只包含收到的整条正文。手机端无需提取数字。
3. 保存自动化，让可信联系人发一条含「码」的模拟短信验证。需要接收繁体或英文短信时，可另外设置 `碼`、`OTP` 或 `verification code` 触发条件。

「码」也会匹配会员码、取件码。没有识别出验证码时，电脑会保留通过过滤的短信原文，剪贴板保持不变。要限制哪些短信离开手机，请在 iPhone 上限制发送人。电脑的识别规则在转发之后才生效。

## 识别规则怎么填

**第一次使用，所有规则都可以留空。** 内置规则会在中英文验证码关键词附近寻找 4–8 位数字。如果结果不对，先在 **识别规则 → 测试短信** 输入模拟内容。右侧会即时显示结果。试填内容不会保存、复制或发出通知。

![识别规则页，用模拟短信预览提取结果](docs/rules.png)

| 想达到的效果 | 填写方法 |
| --- | --- |
| 只收「示例」和「银行」的短信 | 在「来源白名单」填 `示例,银行`。来源取自正文开头的 `【示例】` 或 `[示例]`。开启后没有来源的短信也会被过滤 |
| 把 `10600` 显示成「示例银行」 | 在「来源别名」填 `10600=示例银行`，一行一条。白名单仍填原始来源 |
| 从 `PIN: 0006` 里提取 `0006` | 在「优先提取规则」填 `PIN: ([0-9]{4,8})`。括号圈出要复制的数字，未命中时继续用内置规则 |
| 只保留登录或注册短信 | 在「正文须包含」填 `登录\|注册`。竖线表示「或」 |
| 忽略广告和促销 | 在「忽略含这些词的短信」填 `广告\|促销`。被过滤的短信不会保存或复制 |

确认预览符合预期再点 **保存**。例如测试 `【示例】您的登录验证码是 012345` 时，在排除框里填 `登录` 会看到「已过滤」。清空这个框，结果就会恢复为 `012345`。

## 日常使用

- **重新复制**　点击首页「复制验证码」，或双击带验证码的历史记录。可按原文、来源、验证码或日期搜索。
- **外观和语言**　在「偏好设置」中，勾选标记表示当前选择。外观默认跟随 Windows，也可以点「浅色」或「深色」即时预览。界面语言可选简体中文、English 或繁體中文。点击 **保存** 应用设置，点击 **取消** 恢复原设置。
- **后台运行**　关闭或最小化窗口后，程序会隐藏到系统托盘。右键托盘图标可以暂停、重连或退出。希望登录后自动接收，可开启「开机自动启动」。
- **隐私**　默认加密保留最近 50 条记录。把保存数量设为 `0` 并保存会清空并停用历史。Windows 剪贴板历史、云同步和通知中心可能另有副本。可开启定时清空剪贴板。
- **更新**　在「关于与更新」点击「检查更新」。也可在「偏好设置」开启每日检查和自动安装。两项默认关闭。自动安装会等待窗口隐藏到托盘后重启，只跟踪正式 Release。

<details>
<summary>查看偏好设置截图</summary>

![外观、语言、历史保留和更新选项](docs/preferences.png)

</details>

## 更新下载中断怎么办

**旧版提示「下载或校验失败」时**，可以从 [Releases](https://github.com/wangpeng258/CodeLink/releases/latest) 手动下载对应架构的新版。退出托盘中的 CodeLink，备份旧 EXE，把新版放在原目录并沿用原文件名，然后启动。配置和历史在 `%APPDATA%\CodeLink`，无需删除。已开启开机启动的用户也建议保留原路径。

从 1.4.1 起，「关于与更新」显示下载百分比和已接收大小。网络中断时，程序尝试从断点继续，备用地址也只使用 GitHub 官方服务。点击「取消下载」会丢弃本次下载进度。再次下载时会重新开始。

如果出现 **SHA-256 校验失败** 或 **架构、版本不符**，请保留当前版本。核对发布页的 `SHA256SUMS.txt` 和实际文件摘要，发现不一致时停止安装。可在下载目录运行 `Get-FileHash -Algorithm SHA256 .\CodeLink-*.exe`。

## 常见问题

| 遇到的情况 | 先这样检查 |
| --- | --- |
| 连不上或重试已暂停 | 检查服务地址、Topic 和订阅令牌的读取权限，再点「重新连接」 |
| 已连接但收不到 | 手动运行第 3 步。核对手机 POST 网址和发布权限，确认请求体是文本，电脑端先清空过滤条件 |
| 手动测试成功，自动化不工作 | 检查短信是否含触发字、是否允许立即运行，以及「文本」中是否选择了实际信息正文 |
| 能看到短信却没有复制 | 检查自动复制是否开启，用测试框检查识别结果。同一来源的相同验证码默认 60 秒内只提醒和自动复制一次 |
| 离线期间的短信没有补发 | CodeLink 只监听实时消息。恢复连接后重新请求验证码 |

<details>
<summary>高级用法与构建发布</summary>

- 可向同一 Topic 发布序列化后的 JSON 文本，例如 `{"type":"sms","sender":"Example","content":"Your login code is 012345."}`。详见 [ntfy 发布参数](https://docs.ntfy.sh/publish/)和 [SSE 订阅](https://docs.ntfy.sh/subscribe/api/#subscribe-as-sse-stream)。
- 自定义提取规则支持最多 16 条 [Go 正则表达式](https://pkg.go.dev/regexp/syntax)，一行一条，每条只用一个捕获组。
- 数据在 `%APPDATA%\CodeLink`。令牌和历史用当前 Windows 账户的 [DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) 保护，标题、服务地址和 Topic 为明文。
- 程序使用 Go、Win32 和 WinRT。安装 [go.mod](go.mod) 指定的 Go 与 PowerShell 7 后运行 `./scripts/build.ps1 -Verify`，两个架构的 EXE 位于 `dist`。
- [Actions → Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) 中点 **Run workflow**，可选 **仅构建** 或 **构建并发布**。发布需同步 [源码版本](internal/app/update.go) 和 [清单版本](resources/manifest.xml)。双架构测试通过后生成两个 EXE 和 `SHA256SUMS.txt`。普通 main 推送与 PR 仅构建，推送 `v*` 标签也会触发发布。

</details>

如有任何意见或报错，请访问项目网址 [https://github.com/wangpeng258/CodeLink](https://github.com/wangpeng258/CodeLink)。反馈时请使用模拟数据并隐藏真实短信、验证码、Topic 和令牌。

[变更记录](CHANGELOG.md) · [验证清单](docs/testing.md) · [MIT 许可证](LICENSE)
