<p align="center"><img src="resources/logo.png" width="88" height="88" alt="CodeLink"></p>

# CodeLink (码达)

**Receive a code on your iPhone and paste it on Windows.** An iOS shortcut sends each matching message in full to your private ntfy channel (topic). CodeLink listens on your PC, extracts the code and copies it. Select a message to read the original.

[简体中文](README.md) · English · [Download](https://github.com/wangpeng258/CodeLink/releases/latest) · [1.4.2 builds](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) · [Troubleshooting](#troubleshooting)

![CodeLink in dark mode showing fictional messages and a six-digit code](docs/home-en.png)

## 1. Download and open CodeLink

1. Under **Assets** on the [latest release](https://github.com/wangpeng258/CodeLink/releases/latest), choose a file ending in `windows-amd64.exe` for Intel/AMD PCs or `windows-arm64.exe` for Windows on ARM. To check, open **Windows Settings → System → About → System type**.
2. Put the EXE in a permanent folder you can write to and double-click it. To switch from Simplified Chinese, select **偏好设置 → English → 保存**, then open **Subscriptions**.
3. If 1.4.2 is not yet available on Releases, sign in to GitHub, open a successful [Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) run and unzip the matching download from **Artifacts**.

## 2. Connect your PC to ntfy

The phone and PC use the same channel. Set up a [private ntfy topic with access controls](https://docs.ntfy.sh/config/#access-control) on a trusted hosted service or your own server.

> The server receives the whole message. Use HTTPS and restrict who can read and publish. The examples below are fictional. Substitute your own details and keep real messages off public topics.

| Field | What to enter |
| --- | --- |
| Title | A label such as `Work phone`. The name stays on the PC. Leave it empty to show the server name |
| Topic | Just the channel name, e.g. `demo-work-8921` |
| ntfy server URL | The server base URL, e.g. `https://ntfy.example.com`. Omit the topic and `/sse` |
| Bearer token | Your PC’s read token if required. Enter only the token value |

Select **Save** and wait for **Connected** in the lower left. To connect another phone, choose **Add topic** and give it its own title and topic.

![Subscriptions showing the title, status and last heartbeat for two phones](docs/subscriptions-en.png)

**Last heartbeat** shows the local time when the PC last received a heartbeat for that topic during this session. It reads “Waiting” on a new connection until the first heartbeat arrives. Check the status too. A paused or disconnected topic retains its last time.

## 3. Send a test from your iPhone

1. Open **Shortcuts**, tap **+**, add a **Text** action and enter `[Example] Your login code is 012345.`
2. Add **Get Contents of URL**. Combine the server URL, a slash and the topic. The example above gives `https://ntfy.example.com/demo-work-8921`.
3. Expand the action, select **POST**, choose **File** for the request body and set the file variable to the **Text** output from step 1. Add the headers below. [Apple’s request body guide](https://support.apple.com/en-au/guide/shortcuts/apd58d46713f/ios)
4. Run the shortcut. Look for **012345** on your PC, then press `Ctrl + V` in Notepad to check the leading zero. Select the message in CodeLink to read the full text.

| Header | Value |
| --- | --- |
| `Content-Type` | `text/plain; charset=utf-8` |
| `Authorization` | If required, enter `Bearer <phone-publish-token>` with a space after Bearer |
| `X-Cache` | Use `no` to request that the server skip caching this message |
| `X-Firebase` | Use `no` to request that ntfy skip Firebase forwarding |

## 4. Forward matching messages automatically

1. Open **Shortcuts → Automation → New Automation → Message**. Set **Message Contains** to `login code` for the English example or `码` for Simplified Chinese. Optionally restrict senders. Select **Run Immediately** if available. [Apple’s message triggers](https://support.apple.com/guide/shortcuts/apdd711f9dff/ios)
2. Add the same **Text** and **Get Contents of URL** actions to the automation. Replace the sample text with **Shortcut Input → Message Content**. Insert the whole body as the only variable. CodeLink extracts the number on the PC.
3. Save the automation. Have a trusted contact send a fictional message with the trigger phrase. Create additional triggers for `OTP`, `verification code` or `碼` as needed.

A broad trigger can also match messages about memberships or pickups. If CodeLink finds no code, the accepted message remains readable and the clipboard stays unchanged. Restrict senders on your phone to limit what leaves it. Windows filtering happens after forwarding.

## Try the recognition rules

**Leave every rule empty to get started.** Built-in rules look for 4–8 digits near Chinese or English verification phrases. To try a change, edit **Rules → Test message** and watch the result on the right. The test never saves the sample, copies a code or sends a notification.

![Rules page showing an editable sample and the result](docs/rules-en.png)

| Goal | Setting |
| --- | --- |
| Only accept Example and Bank | Enter `Example,Bank` under **Allow senders**. A plain message can start with `[Example]` or `【Example】`. An active allowlist also drops messages without a sender |
| Display `10600` as “Example Bank” | Add `10600=Example Bank` under **Sender aliases**, one entry per line. Use the original sender for the allowlist |
| Extract `0006` from `PIN: 0006` | Add `PIN: ([0-9]{4,8})` under **Custom patterns**. Parentheses mark the digits to copy. Built-in rules still run if no custom pattern matches |
| Keep login or signup messages | Enter `login\|signup` under **Must match**. The vertical bar means “or” |
| Ignore ads and promotions | Enter `advertisement\|promotion` under **Skip matches**. Filtered messages are discarded |

Try adding `login` to **Skip matches** while the sample reads `[Example] Your login code is 012345.` The result becomes “Filtered”. Clear the field and the code returns. Select **Save** when the result looks right.

## Everyday use

- **Copy again** with **Copy code** or double-click a row with a code. Search **History** by text, sender, code or date.
- **Theme and language** are in **Preferences**. A check mark shows your selection. Auto follows Windows by default. Preview Light or Dark immediately, then choose Simplified Chinese, English or Traditional Chinese. Select **Save** to apply your choices or **Cancel** to restore your previous settings.
- **Run in the background** by minimizing or closing the window. Right-click the tray icon to pause, reconnect or quit. Enable **Start at sign-in** to launch automatically.
- **History** keeps 50 encrypted records by default. Set the size to `0` and save to erase and disable it. You can also set a clipboard timer. Windows clipboard history, cloud sync and notifications may retain separate copies.
- **Updates** are available under **About → Check now**. Daily checks and automatic installation are optional and off by default. Auto-install waits for the window to be hidden in the tray and only tracks stable Releases.

<details>
<summary>View the preferences screenshot</summary>

![Theme, language, history and update controls](docs/preferences-en.png)

</details>

## Interrupted updates

If an older client reports “Download or verification failed”, get the matching EXE from [Releases](https://github.com/wangpeng258/CodeLink/releases/latest). Quit CodeLink from the tray, back up the old EXE, then place the new EXE at the same path with the original filename and start it. This keeps the startup path valid. Leave `%APPDATA%\CodeLink` intact to preserve settings and history.

Starting in 1.4.1, **About** shows download progress. The updater can resume interrupted transfers during the same download using official GitHub endpoints. Canceling discards the partial transfer.

If the SHA-256, architecture or version check fails, stay on the current version. Compare `Get-FileHash -Algorithm SHA256 .\CodeLink-*.exe` in PowerShell with the Release’s `SHA256SUMS.txt`. Stop if the digests differ.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Connection fails or retries stop | Verify the server URL, topic and read permission. Select **Reconnect** |
| Connected but no messages | Run the manual test in step 3. Check the phone’s POST URL, publishing permission and text body. Try clearing desktop filters |
| The manual test passes but automation fails | Check the trigger phrase, run mode and message content variable |
| The message arrives without a copy | Check automatic copying and try the text under **Rules**. The same code from the same sender triggers only one automatic copy and alert in 60 seconds by default |
| Missed a message while offline | CodeLink listens for live messages only. Request a fresh code after reconnecting |

<details>
<summary>Advanced use and building from source</summary>

- You can post serialized JSON text to the same topic, e.g. `{"type":"sms","sender":"Example","content":"Your login code is 012345."}`. See [ntfy publishing](https://docs.ntfy.sh/publish/) and [SSE subscriptions](https://docs.ntfy.sh/subscribe/api/#subscribe-as-sse-stream).
- Custom extraction accepts up to 16 [Go regular expressions](https://pkg.go.dev/regexp/syntax), one per line with one capture group each.
- Files live in `%APPDATA%\CodeLink`. [Windows DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) protects tokens and history for the current user. Titles, server URLs and topics are plain text.
- The app uses Go, Win32 and WinRT. Install the Go version from [go.mod](go.mod) and PowerShell 7. Run `./scripts/build.ps1 -Verify` for both Windows architectures. Output goes to `dist`.
- Open [Actions → Build CodeLink](https://github.com/wangpeng258/CodeLink/actions/workflows/build.yml) and select **Run workflow**. Choose **仅构建** (build only) or **构建并发布** (build and publish). Sync the [app version](internal/app/update.go) and [manifest](resources/manifest.xml) before publishing. After both tests pass, the Release includes both EXEs and `SHA256SUMS.txt`. Normal main pushes and PRs only build. Pushing a `v*` tag also triggers publication.

</details>

For feedback and error reports, visit [https://github.com/wangpeng258/CodeLink](https://github.com/wangpeng258/CodeLink). Use fictional data and redact all messages, codes, topics and tokens.

[Changelog](CHANGELOG.md) · [Test checklist](docs/testing.md) · [MIT license](LICENSE)
