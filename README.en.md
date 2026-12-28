<p align="center"><img src="resources/logo.png" width="96" height="96" alt="CodeLink"></p>

# CodeLink (码达)

**Copy a verification code from your iPhone to your Windows clipboard.** An iOS automation forwards each matching message in full. CodeLink extracts the code on your PC, shows a notification and keeps the original text available for review.

[简体中文](README.md) · English · [Releases](https://github.com/wangpeng258/CodeLink/releases) · [Build and publish](#build-and-publish-with-github-actions) · [Changelog](CHANGELOG.md)

[![Windows build](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml/badge.svg)](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml)

![CodeLink in dark mode with fictional messages and codes](docs/home-en.png)

## How it works

1. An iPhone Shortcuts automation checks each new message for the simplified Chinese character **码**. It sends the **full text of that matching message** over HTTPS to a private ntfy topic. You can choose a different phrase for English messages.
2. CodeLink maintains an [ntfy SSE connection](https://docs.ntfy.sh/subscribe/api/#subscribe-as-sse-stream). The Windows client filters messages and extracts verification codes locally.
3. Accepted messages appear in history. By default, a new code goes to the clipboard and triggers a Windows notification. If a message has no recognizable code, you can still read the original. The clipboard and the latest code stay unchanged.

> **Set up a private topic before enabling the automation.** The character 码 can also match membership and pickup messages. Your ntfy server can read the entire forwarded text. Use a trusted HTTPS server with access controls, a publish-only credential on your phone and a read-only credential on your PC. A public topic could let someone else read or inject messages. Limit senders on the phone to control what leaves your device. Desktop filters run after forwarding.

## Quick start

### 1. Set up Windows

Download the matching EXE from [Releases](https://github.com/wangpeng258/CodeLink/releases). If there is no release yet, sign in to GitHub, open a successful [Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) run, then download and unzip the appropriate **Artifact**. Artifacts expire after 30 days.

| Device | Filename ending |
| --- | --- |
| Intel or AMD 64-bit PC | `windows-amd64.exe` |
| Windows on ARM | `windows-arm64.exe` |

1. Put the EXE in a permanent folder you can write to and open it. No administrator privileges, Go installation or GUI runtime are required.
2. To switch from Simplified Chinese, open **偏好设置 → English → 保存**. Under **Subscriptions**, enter your server URL, topic and read token. For example, use `https://ntfy.example.com` as the base URL and put the topic in its own field. Enter just the token value.
3. Save and wait for **Connected** in the lower left. Closing or minimizing the window sends it to the tray. Right-click the icon to pause, reconnect, check for updates or quit.

### 2. Forward the entire message from iPhone

1. Open **Shortcuts → Automation → New Automation → Message**. Set **Message Contains** to `码`. Optionally restrict senders. Select **Run Immediately** if offered. For English or Traditional Chinese, set up additional triggers such as `verification code`, `OTP` or `碼`. [Apple’s message triggers](https://support.apple.com/guide/shortcuts/apdd711f9dff/ios)
2. Add a **Text** action. Insert the message content from **Shortcut Input** as the only variable. Keep the whole body, including line breaks. CodeLink handles number extraction.
3. Add **Get Contents of URL**. Set the URL to `https://<your-server>/<private-topic>`, method to `POST` and request body to **File**. Choose the Text output from step 2. Omit `/sse` from this publishing URL. [Apple’s request body guide](https://support.apple.com/en-au/guide/shortcuts/apd58d46713f/ios)
4. Add the headers below and save the automation.

| Header | Value | Purpose |
| --- | --- | --- |
| `Content-Type` | `text/plain; charset=utf-8` | Send plain text |
| `Authorization` | `Bearer <phone-publish-token>` | Authenticate when required |
| `X-Cache` | `no` | Ask ntfy to skip caching this message |
| `X-Firebase` | `no` | Ask ntfy to skip Firebase forwarding |

CodeLink listens for live events only. With caching disabled, messages sent while the PC is offline can be lost. See [ntfy publishing options](https://docs.ntfy.sh/publish/).

### 3. Try sample messages

For a manual test, use a regular shortcut with each sample in the Text action before connecting it to the automation input.

| Sample | Expected result |
| --- | --- |
| `【示例】您的验证码是 012345，5 分钟内有效。` | Displays and copies `012345` with the leading zero and shows the entire message |
| `【书店】到店请出示会员码。` | Displays “No code” and the full text. No clipboard write or code notification |
| `[Example] Your verification code is 012345.` | Extracts `012345` when sent manually or through an English trigger |

For explicit sender information, serialize a dictionary like this one to text and send it to the same topic. Use a JSON encoder to preserve quotes and line breaks. CodeLink accepts structured messages with `type=sms`, treats `content` as the original body and records the PC’s local receipt time.

```json
{"type":"sms","sender":"Example","content":"Your verification code is 012345."}
```

## Reading messages and tuning recognition

- **Codes** shows the latest code and the three most recent messages. Select a row to read the original message. Double-click a row with a code to copy it again. Search **History** by text, sender, code, date or time.
- **Rules** runs custom patterns first. Built-in recognition looks for 4–8 digits close to English or Chinese verification phrases and tries to skip phone numbers, amounts, dates and order IDs. Check the original when in doubt. Bare numbers alone do not trigger copying by default.
- Separate allowed sender names with commas. An empty allowlist accepts all senders. A sender comes from a JSON `sender` field or a leading `【name】` or `[name]`. Add one alias per line, such as `10600=Example Bank`. Sender labels do not authenticate the publisher.
- Define up to 16 [Go regular expressions](https://pkg.go.dev/regexp/syntax), one per line, with one capture group each, such as `(?i)PIN[: ]+([0-9]{4,8})`. Use required and excluded patterns to filter message bodies before storage.
- **Subscriptions** supports up to 16 simultaneous topics with independent connections. By default, two idle 30-second heartbeat intervals trigger a reconnect. CodeLink retries every five seconds up to ten times. You can then reconnect manually.
- **Preferences** includes Simplified Chinese, Traditional Chinese and English, light and dark themes, startup at sign-in, notification duration, automatic copying, timed clipboard clearing and an optional `Ctrl + Alt + V` shortcut to copy the latest code. Timed clearing only affects unchanged clipboard content owned by CodeLink.
- The same code from the same sender triggers copying and notification once per 60 seconds by default. Distinct events retain their full text. Replayed message IDs on a subscription are ignored.

## Checking and installing updates

| Mode | Behavior |
| --- | --- |
| Manual | Select **About → Check now** or check from the tray. Select **Update and restart** and confirm when an installable version is available |
| Notify only | Enable **Check for updates daily** in **Preferences**. CodeLink checks after you enable it, at startup and every 24 hours |
| Automatic | Also enable **Install stable updates and restart when hidden in the tray**. After verification, CodeLink waits until the window is hidden. Paused listening, unsaved edits and pending clipboard cleanup delay the restart |

Both automatic options default to off. The updater reads the repository’s [latest stable Release](https://github.com/wangpeng258/CodeLink/releases/latest). It ignores prereleases and ordinary Actions builds. It verifies the architecture, [GitHub asset digests](https://docs.github.com/en/rest/releases/releases), `SHA256SUMS.txt`, Go command path and embedded version. If verification data is missing, check the release page. These checks depend on GitHub and HTTPS. The executable has no independent code signature.

The previous program is kept as `filename.exe.previous`. If the new process cannot start, CodeLink attempts to restore the old file. If the folder is read-only, quit from the tray and replace the EXE manually. Back up your data before downgrading. Older clients may be unable to read encrypted history.

## Privacy and local files

CodeLink stores its files under `%APPDATA%\CodeLink`.

| File | Contents and retention |
| --- | --- |
| `config.json` | Server and topic in plain text. Subscription tokens are protected by [Windows DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) for the current user |
| `history.json` | Each record protects the sender, original body, code, time and copy status together. The default is 50 records, with a maximum of 1,000 and a protected data budget of about 16 MiB. The oldest records expire first |
| `logs\app.log` | Fixed event descriptions only. Rotates at about 256 KiB with one backup. No message bodies, codes, topics or tokens |

CodeLink encrypts legacy history on first read. Earlier records have no original text to recover. A damaged or unreadable history file pauses new writes. Setting the history limit to `0` clears saved messages and disables history. Only the latest code remains in the current session.

Programs running under your Windows account can still access your data. Windows notifications, clipboard history and cloud sync may retain separate copies after CodeLink history is cleared. To uninstall, disable startup, quit from the tray and remove the EXE and its backup. Delete the data directory only if you no longer need it.

## Implementation and local builds

The application uses the Go standard library and `golang.org/x/sys/windows`. Win32, GDI, DWM and shell APIs provide the window and tray icon. WinRT Toast notifications fall back to tray balloons. The network layer uses `net/http` with cancellable SSE subscriptions. There is no database, WebView or separate CodeLink backend.

Install the Go version in [go.mod](go.mod) and PowerShell 7 on Windows. From the project root run the following commands.

```powershell
./scripts/build.ps1 -Verify
./scripts/package.ps1
```

The build script verifies modules, runs `go vet` and tests, generates multi-size icons from the [logo](resources/logo.png), embeds the manifest and builds two Windows GUI executables in `dist` with CGO disabled. Use `-Arch amd64` or `-Arch arm64` for a single target. Packaging needs both architectures and writes versioned files and checksums locally to `release`.

## Build and publish with GitHub Actions

Open [Actions → Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml), select **Run workflow**, choose a branch and pick an operation.

| Menu option | Result |
| --- | --- |
| **仅构建** (Build only, default) | Tests and compiles on native x64 and ARM64 Windows runners and uploads two artifacts |
| **构建并发布** (Build and publish) | After both builds pass, checks versions and publishes a tag and stable Release for the tested commit using the same run’s two executables and `SHA256SUMS.txt` |

Pushes to `main` and pull requests targeting `main` only build. Pushing a `v*` tag also requests publication. Keep the [application version](internal/app/update.go) and [manifest](resources/manifest.xml) in sync. For example, `1.3.0` and `1.3.0.0` produce `v1.3.0`. Publication stops if versions disagree or the tag points to a different commit. Only the [release job](.github/workflows/release.yml) requests repository write access.

[Test checklist](docs/testing.md) · [MIT license](LICENSE)

For feedback and error reports, visit [https://github.com/wangpeng258/CodeLink](https://github.com/wangpeng258/CodeLink). Include your Windows and CodeLink versions and steps to reproduce with fictional data. Redact all messages, codes, topics and tokens.
