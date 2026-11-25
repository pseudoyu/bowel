# Mobile UI parity

What the phone shows and does in the Flutter app (0.4.7, `mobile/flutter`), and what the desktop app does in its place when MyGo builds it for Android and its window is as narrow as a phone's. Every screen and every phone feature of the Flutter app has a row.

This is a proof of concept on a local branch. Nothing here has shipped.

## How it was checked

- Both apps ran on one Android emulator (1080×2400, 420 dpi, arm64), side by side as two packages: the Flutter 0.4.7 build and this branch built with `go tool mygo build -platform android/arm64`.
- Each picture below is the Flutter app on the left and this build on the right, the same screen in the same state where the two have one. Three rows say so where the right half is not from the same run.
- Traffic went through a real mihomo core in the app, out through a node that is a proxy on the host, whose log is the second witness.
- **Not run**: a real phone, a reboot, a Chinese input method, a long session, the screen off, iOS.

## How the phone layout is made

One app, one set of components and one state. Nothing was copied for the phone.

- A window narrower than 600 points is a phone's (`narrow`, set once a frame in `ui.go`). Wider windows take none of the paths below, and the desktop's pictures are unchanged (see Verification).
- The pages are the desktop's own functions. Where a page has two columns, the phone has them one under the other or as two pages; where a row is too wide, it wraps or scrolls sideways. The margins are `gutter()`: 16 on a phone, 26 on the desktop.
- What only a phone has is in `ui_phone.go`: the bar of tabs (the toolkit's `mobile.BottomBar`), the settings as a list with pages pushed over it (`ui.Router`, `mobile.TopBar`, `mobile.ListRow`), the state pill over the map, and 分应用代理.
- What the system gives only on Android (the VPN, its notification, the tile, the list of apps) is a native module, `internal/droidvpn`, behind `phoneAPI`.
- `onPhone()` leaves out what a phone has no use for: the menu bar icon, the developer tools, the ports for other programs, 开机启动.

Following the desktop and the toolkit comes before looking like the Flutter app. The information architecture, the features, the words and what each control is for are aligned; the controls and the look are MyGo's and the desktop's.

## Screens

Status is one of **Aligned**, **Different on purpose** (with the reason) or **Cannot** (with the reason).

| Screen | Flutter 0.4.7 | This build | Status | Picture |
| --- | --- | --- | --- | --- |
| First run, step 1 | Title, a field for a subscription, node link or config, 扫描二维码, 选择文件, 继续 | The desktop's first run in one column: the same field, 扫码, 选择文件, 添加, and 稍后再添加 | Aligned. Different on purpose: the desktop's headline and its one card, not a full-width button | [01](mobile-ui-parity/01-setup.jpg) |
| First run with the keyboard up | The field stays above the keyboard, 继续 rides on it | The field and the step line stay above the keyboard; the card scrolls into view when the field takes the focus | Aligned | [02](mobile-ui-parity/02-setup-keyboard.jpg) |
| First run, step 2 | 接管流量: three lines of what the VPN does, 允许并接管, 先跳过 | The desktop's choice of entry with one entry, VPN; 暂不接管，先进入主界面 | Aligned. Different on purpose: the desktop's step, which on a phone has only the VPN to offer | [03](mobile-ui-parity/03-setup-takeover.jpg) |
| VPN consent | The system's dialog | The system's dialog | Aligned. The right half is from an earlier build of this branch: the consent was already given when the last one ran | [04](mobile-ui-parity/04-vpn-consent.jpg) |
| Notification permission | The system's dialog, after the VPN is on | The same, at the same moment | Aligned | [05](mobile-ui-parity/05-notification-permission.jpg) |
| 代理 (home) | Map with the state, speed, who is using it, routes, mode, the exit with its delay and the VPN switch | The desktop's board in a phone's order: map with the state pill, speed and 谁在用 side by side, 分流, 模式 and 接管 side by side, the exit | Aligned. Different on purpose: the switch sits in its own 接管 cell, as on the desktop, not on the exit | [06](mobile-ui-parity/06-home.jpg) |
| Map, opened | The map fills the screen | The map opens, with a card per route under it | Aligned | [10](mobile-ui-parity/10-home-map.jpg) |
| Speed, opened | Rates, a chart, the share of each route, today's and the month's totals | The same, from the desktop's cell | Aligned | [11](mobile-ui-parity/11-home-speed.jpg) |
| Who is using it, opened | Apps or hosts by rate | The same; 在活动中查看 goes to the connections | Aligned | [12](mobile-ui-parity/12-home-apps.jpg) |
| Routes, opened | A route to a row, with its exit and delay | The same, with each route's share; 管理路由组 goes to 路由组 | Aligned | [13](mobile-ui-parity/13-home-routes.jpg) |
| Mode, opened | 规则, 全局, 直连 with a line each | The same, with 依赖源. The developer tools' section is left out on a phone | Aligned | [14](mobile-ui-parity/14-home-mode.jpg) |
| Exit, opened | The nodes, by region, with search and 测速; 关闭 VPN at the foot | The desktop's exit picker: 走节点, 直接连接, 出口锁定, filters by region, source and node, search, 全部测速 | Aligned. Different on purpose: no 关闭 VPN here, the switch is one cell away | [15](mobile-ui-parity/15-home-exit.jpg) |
| Changing a route's node | The picker, for the route tapped | The same picker, for the route tapped | Aligned | [16](mobile-ui-parity/16-switch-node.jpg) |
| 活动 (connections) | Rows of host, route, node, rate; filters and search at the foot | 日志 › 连接: the desktop's rows on two lines, search and filters at the top, the filters scrolling sideways | Aligned. Different on purpose: the tab is named 日志 as on the desktop, and the search is at the top where the desktop has it | [20](mobile-ui-parity/20-activity.jpg) |
| A connection, opened | Target, rule, route, traffic, 让它走…, related log lines | Process, target, rule, chain, exit, traffic; 断开, 让它走…, 复制域名, 相关日志 | Aligned. The right half is the layout drawn off the device (`TestPhoneShots`): no connection stayed open long enough on the emulator | [21](mobile-ui-parity/21-activity-row.jpg) |
| Logs | The core's lines, 全部 and 警告, 复制日志 | 日志 › 内核日志: the levels the desktop has (调试, 信息, 警告, 错误), search, 暂停; 设备 beside it | Aligned | [22](mobile-ui-parity/22-core-log.jpg) |
| Provider | Sources with their nodes by region, 更新, 更多; the field at the foot | 提供商: the desktop's sources, usage and health; the field with 扫码 and 选择文件 at the top | Aligned. Different on purpose: named 提供商, the desktop's word in Chinese | [30](mobile-ui-parity/30-providers.jpg) |
| A source, opened | Regions, then nodes; 测速 | The desktop's rows: node, place, delay, remove; 自动更新, 复制订阅链接, 二维码, 重命名, 停用, 删除 | Aligned. Different on purpose: the actions are in the row, as on the desktop, not behind 更多 | [31](mobile-ui-parity/31-provider-open.jpg) |
| 设置 | One long list: 接管, 外观, 路由与规则, 通用 | A list of the desktop's sections under 接管, 路由与规则 and 选项, each a page | Aligned. Different on purpose: the desktop's sections are kept whole rather than flattened into one list | [40](mobile-ui-parity/40-settings.jpg), [41](mobile-ui-parity/41-settings-more.jpg) |
| 分应用代理 | Apps with a switch each, search, import and export by the clipboard | The same; the count shows on the row in 设置 | Aligned | [42](mobile-ui-parity/42-per-app.jpg) |
| 始终开启 VPN | Opens the system's VPN settings | The same | Aligned | [43](mobile-ui-parity/43-always-on.jpg) |
| Tailscale | A page that reaches the tailnet without the Tailscale app | Not there | Cannot yet: see Features | — |
| Appearance: skin, light or dark, borders, accent | In the list, with sheets for the choices | 设置 › 通用: language, skins, 外观, 边框, 主题色 on one page, with the desktop's segmented controls | Aligned. Different on purpose: the desktop's controls on the page, no sheets | [45](mobile-ui-parity/45-appearance.jpg), [46](mobile-ui-parity/46-accent.jpg) |
| 路由组 | Groups, each with its policy and delay; a field to test an address | 设置 › 路由组: the desktop's list, 测试一个地址, drag to reorder, 新建路由组 | Aligned | [50](mobile-ui-parity/50-routes.jpg) |
| A route group | 走节点 or 直接连接, 出口锁定, policy, regions, services with a switch each, test addresses | The desktop's group page, pushed over the list: the same choices, services, 导入规则集, 新建服务, 删除路由组 | Aligned | [51](mobile-ui-parity/51-route-group.jpg), [52](mobile-ui-parity/52-route-group-more.jpg) |
| 我的规则 | A page of its own | 我添加的 in each group, and 让它走… on a connection | Different on purpose: the desktop keeps a rule with the group it sends to | — |
| Language | A sheet | 设置 › 通用, first row | Aligned | [45](mobile-ui-parity/45-appearance.jpg) |
| 内核选项 | One page | 内核, DNS, 嗅探, TUN and GeoData, the desktop's sections | Aligned | [55](mobile-ui-parity/55-core-options.jpg) |
| 关于 | Version, core, licences | The same, with 软件更新, 恢复默认 and the configuration's export and import | Aligned. [58] is this build alone: 软件更新 before the check, after it, and the release page it opens | [57](mobile-ui-parity/57-about.jpg), [58](mobile-ui-parity/58-check-for-updates.jpg) |
| Notification | bowel, what it is doing, Disconnect | bowel, the proxy and direct rates, Disconnect | Aligned | [07](mobile-ui-parity/07-notification.jpg) |
| Quick Settings | A bowel tile | A bowel tile (the first of the two in the right half; the other is the Flutter app's) | Aligned | [08](mobile-ui-parity/08-quick-settings.jpg) |

## Features

Status is one of **Already aligned** (the desktop app has it and it came along), **Added this time**, **Different on purpose** or **Cannot**.

| Feature | Flutter 0.4.7 | This build | Status |
| --- | --- | --- | --- |
| Takeover by the system's VPN | yes | yes, the desktop's TUN entry as `VpnService` | Already aligned |
| A real core, routes, rule sets, providers, nodes, delay tests | yes | the desktop's own | Already aligned |
| Connections, their detail, 让它走…, the core's log | yes | the desktop's own | Already aligned |
| Skins, accent, light and dark, four languages | yes | the desktop's own | Already aligned |
| Export and import of the configuration | no | yes | Already aligned |
| A phone layout | yes | yes, the desktop's pages in a narrow window | Added this time |
| The keyboard does not cover a field | yes | yes: the window ends where the keyboard begins, and the first run's card scrolls into view | Added this time |
| Back | pops a page, then leaves | pops a page of 设置, closes what is open, goes to 代理 from another tab, leaves the app from 代理 | Added this time |
| Persistent notification with Disconnect | yes | yes, with the proxy and direct rates, in Chinese, Japanese and English | Added this time |
| Quick Settings tile | yes | yes; without the consent it opens the app | Added this time |
| No core while takeover is off | yes | yes: no core process, no port open | Added this time |
| 分应用代理 | yes | yes: the VPN leaves the app's uid out | Added this time |
| 始终开启 VPN | yes | yes: the row opens the system's settings, and the system starts the VPN without the window | Added this time |
| Start at boot | by 始终开启 VPN | by 始终开启 VPN. No `BOOT_COMPLETED` receiver, on purpose: Android starts an always-on VPN itself, and a receiver would start one the user had turned off | Different on purpose |
| Scan a QR code with the camera | yes | no. 扫码 reads a code from an image | Cannot: MyGo's camera plugin gives no frames to read and no barcode detection |
| Tailscale without its app | yes (#146) | no | Cannot yet: the desktop's 我的内网 reads the system's routes and other tunnels, which an Android VPN app cannot see, and Android runs one VPN at a time. It needs the tailnet inside bowel's core, as the Flutter app has it; not attempted |
| Check for updates | yes | 关于 › 软件更新: 检查更新 asks GitHub for the newest release; a newer one shows as 新版本 with 打开发布页, here and on the line over the page, which opens its release page in the browser; otherwise 已是最新版本. Nothing is downloaded or replaced ([58](mobile-ui-parity/58-check-for-updates.jpg)) | Added this time. Only when asked: the Flutter app also looks every few hours, and the desktop's own looking goes with its updater, which is off on Android. The request goes out directly, as the app's other downloads do on a phone, not through the core |
| Menu bar icon, panel, rates beside the icon | — | left out on a phone | Different on purpose: the notification is a phone's |
| Developer tools, ports for other programs, MCP, 我的内网, 开机启动, 静默启动 | — | left out on a phone | Different on purpose: a phone has no terminal, no other program to point at a port, no login |

## The phone's essentials

| | How it was checked | Result |
| --- | --- | --- |
| The keyboard | The first run's field and 测试一个地址 in 路由组, with Gboard up | The field and what is under it stay in view |
| Notification | Pulled down with the VPN on | bowel, both rates, Disconnect |
| Tile | Tapped twice from the shade, reading the VPN's owner, the tun interface and the core's process each time | on → off (no interface, no core) → on |
| No core while off | `ps` with the switch off | no mihomo process; the app alone, 103.5 MB |
| 分应用代理 | Chrome switched off in the list, reading the uids the VPN covers (`dumpsys connectivity`) | Chrome's uid, 10145, leaves the VPN's ranges and comes back when switched on |
| 始终开启 VPN | The row; earlier in this branch, the system starting the VPN with no window | The system's page opens; the VPN came up in about a second |
| Back | The key and the gesture, on a page of 设置, on a tab's first page, on 代理 | a page back; to 代理; out of the app |

## Verification

- **Traffic**: with the VPN on, `toybox nc` on the phone asks `connectivitycheck.gstatic.com` for `/generate_204` and gets `HTTP/1.1 204 No Content`; the host's proxy logs the same host at the same second. Repeated after the first run from cleared data and after the last build.
- **Check for updates**: on the emulator, this build (0.4.7) found 0.4.8; 打开发布页, on the row and on the line, sent Android a link that Chrome opened at `https://github.com/21stware/bowel/releases/tag/v0.4.8` (the address in `dumpsys activity`). `TestPhoneUpdateRow`, `TestPhoneUpdateOpensReleasePage` and `TestLatestReleasePage` hold it.
- **Tests**: `go test ./...` passes. `TestPhoneSettingsPagesComeAndGo` and `TestPhoneBack` (`ui_phone_test.go`) hold the two faults the emulator found: a route group's page crashed while it came in over the list, and back on a page of 设置 went to 代理.
- **The desktop is unchanged**: 134 pictures of the desktop's states (three window sizes, light and dark, every settings section, the panel, the changelog) drawn from the commit before the layout and from this one, with the clock held still: 128 are the same byte for byte. The other 6 are one connection's detail, which shows how long it has been open by the wall clock, and differ as much between two runs of the old code, in the same 54×19 pixels.
- **Start and memory**, on the emulator, each app once:

| | This build | Flutter 0.4.7 |
| --- | --- | --- |
| Cold start (`am start -W`, 5 runs, VPN off) | 609, 778, 801, 803, 951 ms | 480, 555, 714, 752, 1174 ms |
| Memory, VPN off (PSS) | 103.5 MB, no core | 140.9 MB |
| Memory, VPN on (PSS) | 122 to 127 MB, and the core's 93 MB | not measured |
| Package | 51.9 MB, arm64 only | 68.6 MB, three ABIs |

The starts overlap: an earlier round on the same emulator had this build ahead (median 499 ms to 847 ms), this one has it behind, and neither is a real phone.

To draw the phone's screens without a device: `BOWEL_PHONE_SHOTS=/tmp/phone CGO_ENABLED=0 go test -run PhoneShots .`

## What MyGo lacks

Found on the way. Each could be a pull request upstream; none has been filed.

1. **Android's back comes twice.** The host sends Escape, then the Back key. When nothing takes the Escape and a `Router` takes the Back, the Escape is still delivered a frame later, when the page it came from is gone. The bar of tabs waits 300 ms after a page closes before a back leaves the tab (`phoneBackGrace`).
2. **The camera plugin has no frames and no barcode detection**, so a QR code cannot be scanned.
3. **`ui.Tester` cannot hold its clock still.** A drawing that reads `Painter.Now` differs between two runs, so pictures cannot be compared byte for byte without reaching into the tester.
4. **`mygo build` has no debuggable Android build**; only `mygo dev` makes one.
5. **v0.10.0's Gradle template sets `useLegacyPackaging=false`**, which keeps the core's library from being run as a program. Already fixed on MyGo's main.

## Rough edges

- On the map, the exit's name and 你 overlap when the exit is in the city the phone is in. The desktop draws them the same way.
- A cell opened on 代理 leaves the cell beside it a narrow column, as the desktop's board does.
- 外观's line says 电脑 on a phone.
- The settings' list scrolls under its heading without a line between them.
