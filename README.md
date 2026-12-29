<p align="center"><img src="docs/cover.png" alt="Connect: two bad internets, one good one"></p>

<p align="center">
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Windows-1.56.exe"><img src="https://img.shields.io/badge/Windows-download-2f81c7?style=for-the-badge" alt="Download for Windows"></a>
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Android-2.45.apk"><img src="https://img.shields.io/badge/Android_and_TV-download-2f9e6e?style=for-the-badge" alt="Download for Android and Android TV"></a>
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56/connect-vpn_1.3_amd64.deb"><img src="https://img.shields.io/badge/Ubuntu-download-b5562b?style=for-the-badge" alt="Download for Ubuntu"></a>
</p>
<p align="center">Free. No account. No ads. Nothing is sent to me. · <a href="README.ru.md">По-русски</a></p>

# Your provider blocks your VPN? This one fights back

Most VPN apps have one plan: connect. If the network cuts the connection, you get an endless spinner.

Connect was built on networks that hunt for VPNs. When the usual connection is cut, it sends the same first packet again, sliced in a different way, until the filter stops recognising it. Your server needs no changes, and you do not press anything.

> **Measured on a mobile network that cuts connections to foreign servers:**
> usual connection **0 of 3**, with Connect **10 of 10**, in about 0.4 seconds.
>
> <sub>Works on Windows, Android and Linux. Test of the Connect core with a real VPN server, one operator.</sub>

<p align="center"><img src="docs/demo.gif" width="820" alt="Connecting, then adding a phone and a cable, then pulling the cable out"></p>
<p align="center"><sub>Real interface, made-up servers and speeds.</sub></p>

## Six things you will not want to give up

### 1. It throws every internet you have into one pot

Weak hotel Wi-Fi, a phone on USB and a neighbour's cable? Tick all three. Connect loads them together, and when one dies, the rest go on.

<img align="right" src="docs/windows-lines.png" width="330" alt="Choosing several network interfaces">

Torrents, updates, browsers and everything that opens many connections get faster right away.

With my server part even **a single download** is split between the lines:

| Lines | Together |
|---|---|
| cable 300 + Wi-Fi 45 Mbit/s | **336 Mbit/s** |
| cable 300 + bad Wi-Fi 15 Mbit/s | **309 Mbit/s** |
| two mobile lines of about 20 | **34–40 Mbit/s** |

<sub>Measured in a virtual machine. The server part is not in this release yet: here different connections go to different lines. Need the full version? <a href="https://t.me/kotik3528">Write to me</a>.</sub>

<br clear="right">

### 2. It opens blocked sites with the VPN turned off

No server, no subscription, no speed loss. The second tab, Zapret, changes the first packets of a connection right on your device so that the filter lets them through. Your traffic goes straight to the site.

- **Finds the working recipe for your provider** and checks sites with it and without it.
- **Notices blocked sites by itself** and adds them to the list.
- YouTube, Discord with voice, Telegram, Instagram, X, plus any address you type in.
- On Android it needs **no root**.

<p align="center"><img src="docs/windows-zapret.png" width="760" alt="Sites without Zapret and with it"></p>

### 3. Your TV and your console get a VPN without installing anything

Turn on the hotspot, choose a server for it, connect the TV. Done. It works over Wi-Fi or a free Ethernet port, and the server for guests can differ from your own.

You see every device: speed, traffic, first visit. Give it a name or block it. **If the VPN drops, guests lose the internet instead of leaking past it.**

<p align="center"><img src="docs/windows-hotspot.png" width="760" alt="Hotspot with devices"></p>

### 4. It eats any link you throw at it

Paste whatever your provider or your panel gives you. Connect works out the format.

| | |
|---|---|
| **Protocols** | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, WireGuard, SOCKS5, HTTP |
| **Disguise and transport** | REALITY, Vision, TLS with a browser fingerprint, XHTTP, WebSocket, gRPC, HTTPUpgrade, mKCP, Salamander |
| **Subscriptions** | plain and base64 lists, **Clash and Mihomo** (YAML), **sing-box** (JSON), **Xray** (JSON) |
| **Groups** | `url-test`, `fallback` and `load-balance` become one entry that keeps the fastest server |

<sub>Not supported: TUIC, AnyTLS, ShadowsocksR, Snell, AmneziaWG, servers that ask to skip certificate checks. WireGuard comes from subscriptions, not from <code>.conf</code> files.</sub>

### 5. Other apps cannot spy on it

Many VPN apps open a proxy on `127.0.0.1`. Any app on the phone can find that door, use it, and learn your server's address. **Connect has no such door.** It reads packets straight from the network adapter of the system.

On Android it also works with the system kill switch and always-on mode. Lists of sites you open are never written down.

### 6. A dead server is not your problem

On Android a watchdog checks that the VPN really passes traffic, not just that it is "on". No answer: it restarts the core, then takes a spare server, and returns to yours when it is back.

## And the small things that add up

<p align="center">
<img src="docs/android-home.png" width="225" alt="Android, servers"> <img src="docs/android-zapret.png" width="225" alt="Android, Zapret"> <img src="docs/windows-settings.png" width="225" alt="Settings"> <img src="docs/windows-stats.png" width="225" alt="Traffic statistics">
</p>

- **Apps that go around the VPN**: banks, games, anything you pick, on Windows and Android.
- **"Open without VPN"** on Android: turns the VPN off first, then starts the app that hates it.
- **Android TV** screen made for a remote control.
- **Latency** of all servers in one tap, sorting, pinned subscriptions, your own names, automatic refresh.
- **Traffic** by day and by server, 30 days back.
- **True black** for AMOLED, your own themes with any colours, and a cat instead of the power button.
- **Quick settings tile**, tray icon, autostart, connecting at launch.
- **English and Russian.**

## Get it

| System | File |
|---|---|
| Windows 10, 11 (64-bit) | [Connect-Windows-1.56.exe](https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Windows-1.56.exe), installs or just runs |
| Android 8+, Android TV | [Connect-Android-2.45.apk](https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Android-2.45.apk), or [arm64](https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Android-2.45-arm64.apk) at half the size, or [x86_64](https://github.com/Koteika3528/connect/releases/download/v1.56/Connect-Android-2.45-x86_64.apk) for Intel boxes |
| Ubuntu 24.04+ | [connect-vpn_1.3_amd64.deb](https://github.com/Koteika3528/connect/releases/download/v1.56/connect-vpn_1.3_amd64.deb), `sudo apt install ./connect-vpn_1.3_amd64.deb` |

1. Install it.
2. Press **+** and paste your link. There is no server inside: bring your own or one from your provider.
3. Press the big button.

<details>
<summary><b>Why does Windows or Google warn me?</b></summary>
<br>

The Windows file is not signed with a paid certificate, so SmartScreen asks once: *More info*, *Run anyway*. Google may offer to scan an app that did not come from its store. Administrator rights on Windows are needed to create a network adapter.

The APK asks for no access to files, contacts, location or messages. It is signed with my key, SHA-256 of the certificate: `43b2e19b79563bb472247a29cf5fcb90aa18e7fdcefc879329e03eb396dde709`. Checksums of all files are in `SHA256SUMS` of the [release](https://github.com/Koteika3528/connect/releases/latest).
</details>

<details>
<summary><b>Will it work in my country?</b></summary>
<br>

It was made and hardened on Russian networks, where filters cut VPNs by protocol, by server name and by size of the first answer. Recipes are looked for on your own network, so nothing is tied to one country. But I have not tested it in Iran, China, Turkey or Pakistan, and I will not promise what I have not seen. Tried it there? [Tell me what happened](https://github.com/Koteika3528/connect/issues), good or bad.

Check the law where you live: in some countries tools like this are restricted.
</details>

<details>
<summary><b>What works where?</b></summary>
<br>

| | Windows | Android | Linux |
|---|---|---|---|
| VPN, all protocols | ✓ | ✓ | ✓ |
| Slicing the first packets of the VPN | ✓ | ✓ | ✓ |
| Blocked sites without a VPN | ✓ | ✓ | ✓ |
| Several lines at once | ✓ | | ✓ |
| Hotspot | ✓ | with root | |
| Apps outside the VPN | ✓ | ✓ | |
| Watchdog with a spare server | | ✓ | |
</details>

<details>
<summary><b>What has been tested?</b></summary>
<br>

- **Windows:** this exact file on Windows 10 in a virtual machine: VPN, sites. Installing and the mode without a VPN were checked on 1.53, that part has not changed. Slicing: a filter in front of that machine threw away every packet with the server's name in it. Version 1.53 could not connect, 1.54 connected and kept 280 to 300 Mbit/s on a 300 Mbit/s line. The app itself runs on users' computers. No separate tests on Windows 11.
- **Android:** the app on real phones and boxes, this public build in an Android 16 emulator. Hotspot with root was not tried on a real phone.
- **Linux:** sites without a VPN on one laptop. VPN and joining lines were not tested on many distributions.
- **Hotspot:** Ethernet on a real laptop. Some Wi-Fi adapters may refuse.
- **Subscriptions:** every format above is checked by automated tests against the real core.
</details>

## For developers

About 27 thousand lines of Go and 3.4 thousand of Kotlin, only my own code, and 69 automated tests. The network part is written once, every system has its own app around it.

```mermaid
flowchart LR
    subgraph apps["Apps"]
        A["Android, TV<br>Kotlin, Compose"]
        W["Windows<br>Go, Wails"]
        L["Linux<br>service + window"]
    end
    subgraph core["Core, Go"]
        S["Subscriptions,<br>server choice"]
        T["Tunnel<br>Xray-core on system packets"]
        J["Joining lines"]
        P["Packets without a server"]
    end
    A --> core
    W --> core
    L --> core
    core --> N(("Internet"))
```

The core does not know where it runs. Everything that depends on the system (adapters, rules, permissions, sharing) lives in the app and reaches the core through a small set of functions.

## The hard parts

**One download over two providers.** Numbered chunks go to the line that will deliver them first, the other side puts them in order. Cutting was easy, choosing was not: a slow line easily holds a fast one back, so sometimes it is better to wait. Unplug one line in the middle of a download and the file still arrives whole. Code: [choosing a line](snippets/line_choice.go), [reassembly](snippets/reorder.go), [a fake line for tests](snippets/virtual_line_test.go).

**A tunnel without a local port.** Programs of this kind often open a port on 127.0.0.1, where any app on the phone can find it and get around the rules. Connect has no such port: the core reads packets straight from the network adapter of the system.

**Sharing without Windows ICS.** The built-in connection sharing decides on its own where traffic goes and does not get along with a VPN. On Ethernet Connect does it all itself: gives out addresses, answers DNS, counts traffic of each device. If the computer loses power while sharing, the settings of the card are put back on the next start.

**The ghost adapter.** After a crash Windows holds on to the old virtual adapter for fifteen seconds or so, and a new one with the same id cannot be created. People saw a "connecting" that never ended. Now the program takes the next id and connects at once.

**Two locks facing each other.** Connecting sometimes hung forever, with no error and no load. One part held a shared lock during a network request, another took the same two locks in the opposite order. The fix took a few lines, finding it took much longer.

## Source code

The full source is closed. This repository has the installers, a description of the project and [samples of the code](snippets). The installers are free for personal use, see [LICENSE](LICENSE).

Connections are handled by [Xray-core](https://github.com/XTLS/Xray-core) (MPL-2.0), my change to it is open: [patches/xray-connect.patch](patches/xray-connect.patch). Sites without a VPN on Windows and Linux are opened with [zapret](https://github.com/bol-van/zapret2). Everything that is inside is listed in [THIRD_PARTY.md](THIRD_PARTY.md).

## Need something like this?

I build network clients, VPN servers, gateways and apps for Android and Windows. Telegram [@kotik3528](https://t.me/kotik3528).

If Connect helped you, a ⭐ helps others find it.

<sub>Written with the help of Claude.</sub>
