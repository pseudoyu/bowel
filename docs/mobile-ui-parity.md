# Mobile UI parity

What the phone shows and does in three places: the Flutter app (0.4.9, `mobile/flutter`), the desktop app it would be replaced by (the same commit), and that desktop app built by MyGo for Android, whose window is as narrow as a phone's. Every screen and every phone feature of the Flutter app has a row, and so does every change of 0.4.8 and 0.4.9. The last part is moving a phone from the Flutter app to this build without losing anything.

This is a proof of concept on a local branch. Nothing here has shipped.

| | Pinned at |
| --- | --- |
| Bowel | `poc/mygo-mobile`, rebased on main at b04eb47 (0.4.9 and #290) |
| MyGo | main at da48a426 (2026-11-26 11:06 UTC): `github.com/egoist/mygo v0.10.1-0.20261126110640-da48a4269e63` |
| Flutter app | the 0.4.9 release (916f466), `bowel-0.4.9-android-arm64.apk`, versionCode 25 |

## How it was checked

- One Android emulator (1080×2400, 420 dpi, arm64). The Flutter 0.4.9 release, then this build installed over it, as the same package.
- Traffic went through the app's real mihomo core, out through a node that is a proxy on the host. A subscription of 300 nodes, served on the host, has that one node and 299 that do not answer.
- Data was read from the app's folder with the emulator's root, read only. Android's own state (consent, always-on VPN, tile, notification, launcher) was read with `dumpsys`, `settings` and the launcher's database.
- **Not run**: a real phone, the Flutter app's real signing key, a Tailscale node that is logged in, iOS.

## How the phone layout is made

One app, one set of components and one state. Nothing was copied for the phone.

- A window narrower than 600 points is a phone's (`narrow`, set once a frame in `ui.go`). Wider windows take none of the paths below, and the desktop's pictures are unchanged (see Verification).
- The pages are the desktop's own functions. Where a page has two columns, the phone has them one under the other or as two pages; where a row is too wide, it wraps or scrolls sideways. The margins are `gutter()`: 16 on a phone, 26 on the desktop.
- What only a phone has is in `ui_phone.go`: the bar of tabs (the toolkit's `mobile.BottomBar`), the settings as a list with pages pushed over it (`ui.Router`, `mobile.TopBar`, `mobile.ListRow`), the state pill over the map, and 不走 bowel 的 App.
- What the system gives only on Android (the VPN, its notification, the tile, the list of apps) is a native module, `internal/droidvpn`, behind `phoneAPI`.
- `onPhone()` leaves out what a phone has no use for: the menu bar icon, the developer tools, the ports for other programs, 开机启动.

Following the desktop and the toolkit comes before looking like the Flutter app. The information architecture, the features, the words and what each control is for are aligned; the controls and the look are MyGo's and the desktop's.

Status in the tables below:

- **一致**: the phone build has it as the Flutter app does, nothing to do.
- **已补**: a gap this branch filled.
- **补不了**: cannot be done now, with the reason.
- **不需要**: not needed on a phone, or different on purpose, with the reason.

## Screens

| Screen | Flutter 0.4.9 | Desktop (b04eb47) | This build | Status | Picture |
| --- | --- | --- | --- | --- | --- |
| First run, step 1 | Title, a field for a subscription, node link or config, 扫描二维码, 选择文件, 继续 | One card: the field, 扫码, 选择文件, 添加, 稍后再添加 | The desktop's card in one column | 不需要: the desktop's card, not a full-width button (decided 11-25) | [01](mobile-ui-parity/01-setup.jpg) |
| First run with the keyboard up | The field stays above the keyboard | — | The field and the step line stay above the keyboard; the card scrolls into view | 一致 | [02](mobile-ui-parity/02-setup-keyboard.jpg) |
| First run, step 2 | 接管流量, 允许并接管, 先跳过 | The choice of entry: system proxy, TUN | The desktop's step with one entry, VPN; 暂不接管 | 一致 | [03](mobile-ui-parity/03-setup-takeover.jpg) |
| VPN consent, notification permission | The system's dialogs | — | The same, at the same moments | 一致 | [04](mobile-ui-parity/04-vpn-consent.jpg), [05](mobile-ui-parity/05-notification-permission.jpg) |
| 代理 (home) | Map, speed, who is using it, routes, mode, the exit with the VPN switch | The board: map, speed, 谁在用, 分流, 模式, 接管, the exit | The desktop's board in a phone's order; the switch in its own 接管 cell | 一致. The switch's place is the desktop's | [06](mobile-ui-parity/06-home.jpg) |
| Map, speed, who, routes, mode, opened | One page each | One cell opened over the board | The desktop's cell, opened | 一致 | [10](mobile-ui-parity/10-home-map.jpg)–[14](mobile-ui-parity/14-home-mode.jpg) |
| Exit, opened | Nodes by region, search, 测速 | 走节点, 直接连接, 出口锁定, region, 来源 and node filters, 选法, search, 全部测速, 测下载 | The desktop's picker | 一致; 选法 and 测下载 are more than Flutter has (see Features) | [15](mobile-ui-parity/15-home-exit.jpg), [16](mobile-ui-parity/16-switch-node.jpg) |
| 活动 (connections) | Rows; filters and search at the foot | 日志 › 连接: search and filters at the top | The desktop's rows on two lines; the tab is 日志 | 不需要: named and laid out as on the desktop (decided 11-25) | [20](mobile-ui-parity/20-activity.jpg), [21](mobile-ui-parity/21-activity-row.jpg) |
| Logs | The core's lines, 全部 and 警告 | 日志 › 内核日志, four levels, search, 暂停 | The same | 一致 | [22](mobile-ui-parity/22-core-log.jpg) |
| Provider | Sources with nodes by region, 测速, 更新 | 提供商: sources, usage, health, 测速, drag to reorder | The desktop's page; drag by touch | 一致. Not grouped by region (decided 11-25) | [30](mobile-ui-parity/30-providers.jpg), [31](mobile-ui-parity/31-provider-open.jpg) |
| 设置 | One list: 接管 (VPN, 不走 bowel 的 App, 始终开启 VPN, Tailscale), 外观, 路由与规则 | Sections | The desktop's sections as pages under 接管, 路由与规则, 选项 | 一致 but Tailscale, see Features | [40](mobile-ui-parity/40-settings.jpg), [41](mobile-ui-parity/41-settings-more.jpg) |
| 不走 bowel 的 App | Apps with a switch each, search, clipboard import and export | — | The same words and controls | 一致 | [42](mobile-ui-parity/42-per-app.jpg) |
| 始终开启 VPN | Opens the system's VPN settings | — | The same | 一致 | [43](mobile-ui-parity/43-always-on.jpg) |
| Tailscale | A page: built-in node, device name, auth key, 登录 | 我的内网, which reads the system's routes | Not there | 补不了 yet: see Features | — |
| Appearance | Skin, light or dark, borders, accent, in sheets | 设置 › 通用 | The desktop's page | 一致 | [45](mobile-ui-parity/45-appearance.jpg), [46](mobile-ui-parity/46-accent.jpg) |
| 路由组 and a route group | Groups with 上移/下移; a group's policy, 出口锁定, services | The list with drag, 测试一个地址; the group page | The desktop's pages | 一致 | [50](mobile-ui-parity/50-routes.jpg)–[52](mobile-ui-parity/52-route-group-more.jpg) |
| 我的规则 | A page of its own | 我添加的 in each group, 让它走… on a connection | The desktop's | 不需要: the desktop keeps a rule with its group | — |
| 关于 | Version, core, licences, 检查更新 | The same with 软件更新, which replaces the app | 软件更新 opens the release page | 一致 | [57](mobile-ui-parity/57-about.jpg), [58](mobile-ui-parity/58-check-for-updates.jpg) |
| Notification, tile | bowel, rates, Disconnect; a tile | — | The same | 一致 | [07](mobile-ui-parity/07-notification.jpg), [08](mobile-ui-parity/08-quick-settings.jpg) |

## Features

The Flutter app's phone features, then every change of 0.4.8 and 0.4.9.

| Feature | Flutter 0.4.9 | Desktop (b04eb47) | This build | Status |
| --- | --- | --- | --- | --- |
| Takeover by the system's VPN | yes | TUN | TUN as `VpnService` | 一致 |
| Notification with the proxy and direct rates, Disconnect (0.4.8) | yes | — | yes | 一致 |
| Quick Settings tile | yes | — | yes, the same class name, so a tile the user added stays | 一致 |
| 不走 bowel 的 App, its 0.4.8 name and words | yes | — | yes | 一致 |
| 始终开启 VPN, start at boot through it | yes | — | yes; no boot receiver, as in Flutter | 一致 |
| No core while takeover is off | yes | — | yes | 一致 |
| Check for updates | yes, also on its own every few hours | the updater | 关于 › 软件更新, when asked, opens the release page | 一致 (decided 11-25: only when asked) |
| Scan a QR code with the camera | yes | — | 扫码 reads an image | 补不了: MyGo's camera plugin gives no frames to read and no barcode detection |
| Tailscale without its app (#146) | yes, a node inside the core | 我的内网: the system's own tunnels | no node | 补不了 yet: the desktop's 我的内网 reads routes an Android VPN app cannot see, and Android runs one VPN at a time. It needs the node in the core, as the Flutter app has it. The settings and the node's state are brought over already (see Migrating) |
| GeoSite and GeoIP rules (#286, 0.4.9) | yes | yes | yes, added from the phone and checked against the core's data | 一致 |
| Pinning a node in a ranged 自动最快 group no longer tests every node (#282) | — | yes | the desktop's list | 一致 |
| Back and reopen keeps the rates and connections (#281) | fixed in 0.4.9 | — | checked: after back and reopen, today's total went 181 → 264 KB and connections counted | 一致 |
| A Tailscale node's failed test is not 超时 | yes | yes | the desktop's | 一致 |
| 节点策略's region bar as wide as its card (#279), search keeps focus (#278) | — | yes | the desktop's | 一致 |
| System fonts instead of OPPO Sans (#276) | yes | the skins' bundled fonts | the skins' bundled fonts | 不需要: the phone follows the desktop's skins (decided 11-26, though users asked for system fonts on Android) |
| A node listed twice in an imported group (#274) | had no such fault | fixed | the desktop's | 一致 |
| Exclude sources in 自动最快 (#273) | yes | yes | yes | 一致 |
| Drag sources to reorder them (#273) | no | yes | yes, by touch; the order is saved | 一致, more than Flutter |
| 选法: 延迟 or 下载速度 (#267) | no | yes | yes | 一致, more than Flutter |
| 测下载 (#227, 0.4.8) | no | yes | yes | 一致, more than Flutter |
| AI 服务 tested against the APIs, more AI services (#260, 0.4.8) | yes | yes | yes, the same core config | 一致 |
| A locked group with no node says 没有可用节点, not REJECT (0.4.8) | yes | yes | yes | 一致 |
| The exit lock's state as it really holds (0.4.8) | — | yes, by TUN or by the system proxy | with the VPN off, the takeover cell said a Linux desktop has no system proxy (picture 67, left) | 已补: on Android the lock has no system proxy to hold it, so with the VPN off it says nothing, as Flutter's 已关闭 does (`platformNoSystemProxy`, `TestLockWithNoSystemProxy`) |
| 测速 on each provider's row (#256, 0.4.8) | yes | yes | yes | 一致 |
| 直连 and 拦截 can move (0.4.8) | yes | yes | yes | 一致 |
| Map labels merged where exits meet (0.4.8) | its own map | yes | the desktop's map | 一致 |
| Docker image, MCP over HTTP, Safari rules, window buttons (#290) | — | yes | — | 不需要: not on a phone |
| Menu bar icon, developer tools, ports for other programs, 开机启动 | — | yes | left out | 不需要: a phone has none of these |

## Migrating from the Flutter app

Installed over the Flutter app, this build is an update of it: the same package, `com.oboo.bowel`, the same signing key and a higher version (409 against 25). Android keeps the app's folder, its uid and everything it has granted the app. At the first start, before the settings are read, the app copies the Flutter app's data in once (`app_migrate_flutter.go`):

- from `files/core`, where the Flutter app's Go stores are: the settings, providers, rule sets, stats, locations, and the core's GeoSite, GeoIP, `cache.db` and Tailscale state;
- from `shared_prefs/bowel.xml`, what the Flutter app kept outside the settings: skin, accent, light or dark, borders, the apps left out of the VPN.

The settings are written last, so an update cut short tries again at the next start. The Flutter app's files stay where they are. The Flutter app keeps whether the VPN is on in its service, with `systemProxy` in the settings; this build turns that into TUN.

### The check

The Flutter 0.4.9 release was set up the way a user would: the subscription, sakura, dark, twisted borders, indigo, Chrome left out, Tailscale on as `bowel-migrate`, AI 服务 locked and pinned to one node, a service of its own with a GeoIP, a GeoSite and a domain rule, Groq turned off, always-on VPN, the tile and the icon on the home screen, the VPN on. Then `adb install -r` of this build, with nothing opened.

| | Flutter 0.4.9, before | This build, after | Kept |
| --- | --- | --- | --- |
| Install | — | `Success`, with the same key | yes |
| uid | u0_a209 | u0_a209 | yes |
| VPN consent | `ACTIVATE_VPN: allow` | `ACTIVATE_VPN: allow`, no dialog | yes |
| Always-on VPN | com.oboo.bowel | com.oboo.bowel; tun0 was back 1 s after the install, with no window | yes |
| Notification permission, channel | granted, `vpn` | granted, `vpn` | yes |
| Quick Settings tile | `custom(com.oboo.bowel/.BowelTileService)` | the same | yes |
| Icon on the home screen | screen 0, cell (0,4), `.MainActivity` | the same cell, now `dev.mygo.MyGoActivity` (Pixel Launcher) | yes |
| Skin, light or dark, borders, accent | sakura, dark, twisted, #4B3BF5 | the same | yes, but see the theme below |
| Apps left out | com.android.chrome | com.android.chrome | yes |
| Language, mode | zh, rule | zh, rule | yes |
| Route groups | AI 服务 pinned to 东京 Mini 实测, locked | the same; the core's AI 服务 selector is on that node | yes |
| Services, rules | MigrateTest with JP (GeoIP), wikimedia (GeoSite), *.example.com; Groq off | the same | yes |
| Tailscale | on, `bowel-migrate` | the same in the settings; no node runs | the setting, yes; the node, no |
| Providers | 300 nodes | `providers/index.json` the same byte for byte | yes |
| GeoSite, GeoIP, rule sets | | the same sha256 | yes |
| Stats | today 8.5 KB down | 19.2 KB, still counting | yes |
| CAMERA permission | declared | gone | no QR camera |
| Traffic | 204 | 204 through `tun0(fd=100)`; the first request, sent in the core's first second, failed once on DNS | yes |

Pictures, Flutter left, this build right: [60 home](mobile-ui-parity/60-migrate-home.jpg), [61 settings](mobile-ui-parity/61-migrate-settings.jpg), [62 the locked group and its service](mobile-ui-parity/62-migrate-route-group.jpg), [63 apps left out](mobile-ui-parity/63-migrate-per-app.jpg), [64 tile](mobile-ui-parity/64-migrate-quick-settings.jpg), [65 notification](mobile-ui-parity/65-migrate-notification.jpg), [66 home screen](mobile-ui-parity/66-migrate-launcher.jpg). An update of this build over itself afterwards kept everything and did not copy again.

### Fixed on the way

- **The TUN dropped on the always-on start.** The system starts the VPN with no window, and the app's own start applies a config at the same time. The second apply carried a config built before the core had the TUN's descriptor, so the core dropped the TUN and restarted 2 s later. The launcher now moves the descriptor to fd 100 at every start and the config always names 100.
- **The Tailscale node's state was not copied.** It is now, so a ported node keeps its name and login.
- **The exit lock said a Linux desktop has no system proxy** with the VPN off (picture [67](mobile-ui-parity/67-lock-vpn-off.jpg)). See Features.

### What is not seamless

| What | Effect | Plan |
| --- | --- | --- |
| Signing | Over the official Flutter build, a build signed with another key fails: `INSTALL_FAILED_UPDATE_INCOMPATIBLE` | The release signs this build with the Flutter app's release key: the Android job of `.github/workflows/release.yml` runs `scripts/build-android.sh` with the secrets the Flutter app's builds were signed with, and keeps the name the Flutter app's updater downloads, `bowel-<version>-android-arm64.apk`. Its steps were run here with the test key in place of the secrets (signed by it, v1 and v2, versionCode 409; by hand, the debug key); the job has not run on GitHub |
| Light or dark on the first start | The always-on VPN starts the new app with no window. Its first window is then light though dark was chosen (picture 60, right), for as long as that process lives, which with always-on can be days. Switching 外观 once fixes it; every later start is dark | MyGo: tell the app the theme changed when its night mode is set with no window, or when the first window comes. Nothing clean in Bowel |
| Tailscale | Users of #146 lose the tailnet until a node runs in this build. The setting and the node's state wait for it | Port the node into the core before switching (decided 11-26) |
| QR camera | 扫码 reads an image only; the CAMERA permission is gone | Accepted (11-26): the switch does not wait for it. The camera comes back once MyGo's camera plugin gives frames |
| Per-route traffic history | The Flutter app's `route-traffic.json` is not read; the desktop keeps it in memory only, so it starts from zero | Accept |
| The first second | The start's two applies reload the core once; a request in flight then can fail once | Small; one probe out of the run |
| The icon on other launchers | The launcher activity's name changes. Pixel Launcher moved the icon to the new one in place; others are not checked | Check on real phones; an `activity-alias` named `.MainActivity` would keep the old name |

## The phone's essentials

| | How it was checked | Result |
| --- | --- | --- |
| Screen off | The screen off with the VPN on, a request to `generate_204` through the VPN every minute | 20 of 20 answered 204; the app's and the core's processes kept their ids throughout |
| Doze | `dumpsys deviceidle force-idle` in the middle of the same run | Deep idle for 11 minutes (minutes 5 to 15): every request answered, `tun0` stayed up |
| Long run | 20 minutes of the above | As above; nothing restarted |
| Reboot | `adb reboot` with always-on set | `tun0` up 2 s after the boot finished, with no window opened, and 204 through it. Opened afterwards: dark, as chosen, 生效中. The first health check, run as the phone came up, failed on DNS and showed 降级 with 超时 for the other traffic's exit; the next one cleared it (正常, 4 ms; picture [69](mobile-ui-parity/69-reboot-health.jpg)) |
| Chinese input | Gboard 拼音 in the subscription field, with the candidates in Gboard's bar and with them inline in the field | Both: 你好 picked from the candidates lands in the field, a second word adds to it, Backspace takes off one character at a time; inline, the pinyin shows underlined in the field until a word is picked (picture [68](mobile-ui-parity/68-ime-pinyin.jpg)). The first Backspace after a pick only closes Gboard's suggestions (Gboard's own way, inferred) |
| The keyboard | The first run's field and 测试一个地址 with Gboard up | The field and what is under it stay in view |
| Tile, notification, apps left out, back | As in the earlier round of this branch | on and off by the tile; both rates; Chrome's uid leaves the VPN's ranges; back pops a page, then goes to 代理, then leaves |

## Verification

- **Tests**: see the table at the end of this part.
- **The desktop is unchanged**: 134 pictures of the desktop's states drawn from the commit before the layout and from this one, with the clock held still: 128 the same byte for byte; the other 6 differ as much between two runs of the old code. From the round before the rebase.
- **Start and memory**, on the emulator, after the migration, with the same subscription:

| | Flutter 0.4.9 | This build |
| --- | --- | --- |
| Cold start to the first frame (`am start -W`, 6 runs, VPN off) | 766, 615, 686, 671, 655, 745 ms (median 679) | 612, 531, 645, 801, 711, 666 ms (median 656) |
| Cold start to the content (screen recording at 60 fps, from leaving the home screen until the tab bar settles) | 1550, 1583, 1484, 1550, 1567 ms (median 1550) | 1583, 1000, 1517, 1567, 1133 ms (median 1517) |
| Memory, VPN off (PSS) | 116.5 MB | 109.5 MB, no core |
| Memory, VPN on, in the background (PSS) | app 128.6 MB, core 84.8 MB | app 162.5 MB, core 107.9 MB |
| Memory, VPN on, in front (PSS) | app 124.9 MB, core 84.6 MB | app 165.7 MB, core 108.0 MB |
| Package | 52.3 MB, arm64 | 52.2 MB, arm64 |

Both first frames are splashes: this build's own, and Android's with the Flutter app's icon. To the content both take about 1.5 s (the Flutter app's runs were on a fresh install with only the subscription; this build's carried the migrated rules). With the VPN on it uses about 60 MB more than the Flutter app, app and core together. The core's config is about the same size in both (321 lines of rules against 289); why the core is larger was not looked into, and is left for a real phone once the switch is decided (11-26).

To draw the phone's screens without a device: `BOWEL_PHONE_SHOTS=/tmp/phone CGO_ENABLED=0 go test -run PhoneShots .`

Tests, on this branch's last commit before these notes:

| Command | Result |
| --- | --- |
| `CGO_ENABLED=0 go test -count=1 ./...` | 27 of 28 packages ok. `internal/mcp`'s `TestCancel` failed once ("Serve did not end when its input did", after 5 s). It fails the same way on main: run alone 10 times, 2 failures here and 4 on main's copy of the package, which this branch does not change and which uses only the standard library. The machine's load was about 15. It passed in both full runs before |
| `go test -count=1 ./...` in `mobile/bridge` and in `mobile/android/owner` | ok, ok |
| `go test -count=1 -run 'Lock\|MigrateFlutter\|Guard\|Judge\|NoneAlive\|ProxyWanted' -v .` | 19 passed, none failed: the exit lock with and without a system proxy, and the move from the Flutter app (full, theme only, nothing to move) |
| `GOOS=linux GOARCH=arm64 go vet ./...` in `mobile/android/launcher` | ok |
| `GOOS=android GOARCH=arm64 CGO_ENABLED=1 go vet .` with NDK 28.2's clang | ok |
| The Flutter app's own tests | Not run: no Flutter SDK on these machines |

## On a real phone

What the emulator cannot answer, to check before switching:

1. Install over the Flutter app from the real release, signed with the real key; then open nothing and see the VPN come back.
2. The same on a phone from a maker that limits background apps (Xiaomi, OPPO, OnePlus, Huawei): always-on after the update, after a reboot, and overnight with the screen off on battery.
3. The icon on the home screen with Samsung's, Xiaomi's and a third-party launcher.
4. Sogou's and the maker's own Chinese input methods in the subscription field, the searches and a rule's field (Gboard 拼音 in the subscription field is checked on the emulator).
5. Light or dark on the first start, on a phone set to dark.
6. A user of #146 with a logged-in Tailscale node: the state is copied (it cannot run yet).
7. The fonts on a phone that is not OPPO or OnePlus (#276).
8. Start, memory and a day's battery against the Flutter app.

## What MyGo lacks

Found on the way. 1, 3, 6 and 7 go to MyGo with the rest of the MyGo work (decided 11-26); none has been filed yet.

1. **Android's back comes twice.** The host sends Escape, then the Back key. When nothing takes the Escape and a `Router` takes the Back, the Escape is still delivered a frame later, when the page it came from is gone. The bar of tabs waits 300 ms after a page closes before a back leaves the tab (`phoneBackGrace`).
2. **The camera plugin has no frames and no barcode detection**, so a QR code cannot be scanned.
3. **`ui.Tester` cannot hold its clock still.** A drawing that reads `Painter.Now` differs between two runs, so pictures cannot be compared byte for byte without reaching into the tester.
4. **`mygo build` has no debuggable Android build**; only `mygo dev` makes one.
5. **v0.10.0's Gradle template sets `useLegacyPackaging=false`**, which keeps the core's library from being run as a program. Fixed on MyGo's main.
6. **The theme is wrong in a process started with no window.** The backend keeps whether it is dark and changes it only on a theme event; `setAppearance` with no activity sets the app's night mode and sends none, and with no activity the host reads the theme from the Application. A process the VPN started draws its first window light.
7. **One identifier for every platform.** The Android package has to be the Flutter app's, so `scripts/build-android.sh` rewrites `mygo.json` for the build and puts it back.

## Rough edges

- The splash is light when the app is dark.
- On the map, the exit's name and 你 overlap when the exit is in the city the phone is in. The desktop draws them the same way.
- A cell opened on 代理 leaves the cell beside it a narrow column, as the desktop's board does.
- 外观's line says 电脑 on a phone.
- The settings' list scrolls under its heading without a line between them.
