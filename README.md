<p align="center"><img src="docs/cover.png" alt="Connect: two bad internets, one good one"></p>

<p align="center">
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Windows-1.56.exe"><img src="https://img.shields.io/badge/Windows-download-2f81c7?style=for-the-badge" alt="Download for Windows"></a>
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Android-2.45.1.apk"><img src="https://img.shields.io/badge/Android_and_TV-download-2f9e6e?style=for-the-badge" alt="Download for Android and Android TV"></a>
<a href="https://github.com/Koteika3528/connect/releases/download/v1.56.1/connect-vpn_1.3_amd64.deb"><img src="https://img.shields.io/badge/Ubuntu-download-b5562b?style=for-the-badge" alt="Download for Ubuntu"></a>
</p>
<p align="center">Free. No account. No ads. Nothing is sent to me. · <a href="README.ru.md">По-русски</a></p>

# Your provider blocks your VPN? This one fights back

Connect is a VPN client for Windows, Android, Android TV and Ubuntu. **It has no servers inside:** you add a link from your VPN provider or from your own server. No server at all? It can still open many blocked sites, see [below](#2-it-opens-blocked-sites-with-the-vpn-off).

Most VPN apps have one plan: connect. If the network cuts the connection, you get an endless spinner. Connect sends the same first packet again, sliced in a different way, until the filter stops recognising it. The server needs no changes, and you press nothing.

> **On a mobile network that cuts connections to foreign servers:**
> the usual way **0 of 3**, with Connect **10 of 10**, in about 0.4 seconds.
>
> <sub>One operator, a real VPN server, the core that all versions share.</sub>

<p align="center"><img src="docs/demo.gif" width="820" alt="Connecting, then adding a phone and a cable, then pulling the cable out"></p>
<p align="center"><sub>Real interface, made-up servers and speeds.</sub></p>

## New in this release

**Point the camera, get a server.** On Android the QR button sits next to **+**. Scan a code with the camera or pick a picture from the gallery: a subscription or a single server is added at once.

**One list for single servers.** Everything you add by a separate link now lives in one list, **Servers**, on all systems. Paste several links in one go. Each server has its own menu: check latency, copy the link, see the configuration, rename, delete.

**Swipes on Android.** Pull a server in **Servers** sideways:

| Swipe | What appears |
|---|---|
| right | check latency, share |
| left | rename, delete |

<p align="center"><img src="docs/android-servers.png" width="680" alt="The list of servers, a swiped server, a QR code to share"></p>

Swipe the heading of a subscription the same way to check, refresh or delete all of it. Servers that came with a subscription have only the latency check, because the subscription decides the rest. Prefer buttons? The **⋮** next to a server, or a long press, opens the same things as a menu.

**Hand a server to another phone.** *Share* shows a QR code, or copies the link or the JSON. A server that was added as JSON has no link, so it is shared as JSON only.

<sub>A link or a QR code is a key to the server. Show it only to people you would let in.</sub>

## Why keep it

### 1. It uses every internet you have at once

Weak hotel Wi-Fi, a phone on USB and a cable? Tick all three. While the VPN is on, Connect loads them together, and when one dies, the rest go on. Windows and Linux.

<img align="right" src="docs/windows-lines.png" width="330" alt="Choosing several network interfaces">

Torrents, updates, browsers and everything else that opens many connections spread over the lines.

With my server part even **a single download** is split:

| Lines | Together |
|---|---|
| cable 300 + Wi-Fi 45 Mbit/s | **336 Mbit/s** |
| cable 300 + bad Wi-Fi 15 Mbit/s | **309 Mbit/s** |
| two unsteady mobile lines, 27 and 14 Mbit/s | **34 to 40 Mbit/s** |

<sub>Measured in a virtual machine. The server part is not in this release: here one download goes over one line, and different connections go over different lines. Need the full version? <a href="https://t.me/kotik3528">Write to me</a>.</sub>

<br clear="right">

### 2. It opens blocked sites with the VPN off

No server and no subscription. The tab is called **Zapret**, Russian for "ban". It changes the first packets of a connection right on your device so that the filter lets them through, and your traffic goes straight to the site.

- **Looks for a recipe that works with your provider.** The *Check* button shows what opens without Zapret and with it.
- **Notices blocked sites by itself** and adds them to the list.
- Made for YouTube, Discord with voice, Telegram, Instagram and X, plus any address you type in.
- On Android it needs **no root**.

It is not magic. A site that is blocked by its address, not by its name, needs a VPN, and on some phones and networks a few sites still freeze.

<p align="center"><img src="docs/windows-zapret.png" width="760" alt="Sites without Zapret and with it"></p>

### 3. A VPN for the TV and the console, with nothing to install on them

Turn on the hotspot, choose a server for it, connect the TV. It works over Wi-Fi or a free Ethernet port, and the server for guests can differ from your own. Windows; on Android it needs root. The hotspot is still in beta.

You see every device: speed, traffic, first visit. Give it a name or block it. **If the VPN drops, guests lose the internet instead of leaking past it.**

<p align="center"><img src="docs/windows-hotspot.png" width="760" alt="Hotspot with devices"></p>

### 4. It understands almost any link

Paste what your provider or your panel gives you, "add to app" links made for other VPN clients included. Connect works out the format.

| | |
|---|---|
| **Protocols** | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, WireGuard, SOCKS5, HTTP |
| **Disguise and transport** | REALITY, Vision, TLS with a browser fingerprint, XHTTP, WebSocket, gRPC, HTTPUpgrade, mKCP, Salamander |
| **Subscriptions** | plain and base64 lists, **Clash and Mihomo** (YAML), **sing-box** (JSON), **Xray** (JSON) |
| **Groups** | `url-test`, `fallback` and `load-balance` become one entry that keeps the fastest server |

<sub>Not supported: TUIC, AnyTLS, ShadowsocksR, Snell, AmneziaWG, servers that ask to skip certificate checks, links encrypted for one particular app. WireGuard comes from subscriptions, not from <code>.conf</code> files.</sub>

### 5. No open door on your phone

Many VPN apps open a proxy on `127.0.0.1`. Any app on the phone can find that door, use it, and learn your server's address. **Connect has no such door.** It reads packets straight from the network adapter of the system.

On Android it also works with the system kill switch and always-on mode. It keeps no history of the sites you open. The one list it saves is the blocked sites that Zapret has found, and it stays on your device.

### 6. A dead server is not your problem

On Android a watchdog checks that the VPN really passes traffic, not just that it is "on". No answer: it restarts the core, then takes a spare server, and returns to yours when it is back.

## And the small things

<p align="center">
<img src="docs/android-home.png" width="225" alt="Android, servers"> <img src="docs/android-zapret.png" width="225" alt="Android, Zapret"> <img src="docs/windows-settings.png" width="225" alt="Settings"> <img src="docs/windows-stats.png" width="225" alt="Traffic statistics">
</p>

- **Apps outside the VPN**: banks, games, anything you pick, on Windows and Android.
- **"Open an app without VPN"** on Android: turns the VPN off first, then starts the app that hates it.
- **Android TV**: a screen made for a remote control.
- **Latency** of all servers in one tap, sorting, pinned subscriptions, your own names, automatic refresh.
- **Traffic** by day and by server, 30 days back.
- **True black** for AMOLED, your own themes, and a cat instead of the power button.
- **Quick settings tile**, tray icon, autostart, connecting at launch.
- **English and Russian.**

## Get it

Version numbers differ by system: this release is **1.56** on Windows, **2.45.1** on Android and **1.3** on Linux.

| System | File | Size |
|---|---|---|
| Windows 10, 11 (64-bit) | [Connect-Windows-1.56.exe](https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Windows-1.56.exe), one file: install it or run it as is | 42 MB |
| Android 8+, Android TV | [Connect-Android-2.45.1.apk](https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Android-2.45.1.apk), if you are not sure which one to take | 27 MB |
| | [Connect-Android-2.45.1-arm64.apk](https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Android-2.45.1-arm64.apk), for most phones | 14 MB |
| | [Connect-Android-2.45.1-x86_64.apk](https://github.com/Koteika3528/connect/releases/download/v1.56.1/Connect-Android-2.45.1-x86_64.apk), for TV boxes with an Intel processor | 15 MB |
| Ubuntu 24.04+ (64-bit) | [connect-vpn_1.3_amd64.deb](https://github.com/Koteika3528/connect/releases/download/v1.56.1/connect-vpn_1.3_amd64.deb) | 11 MB |

1. Install it. On Ubuntu: `sudo apt install ./connect-vpn_1.3_amd64.deb`
2. Press **+** and paste your link, or scan a QR code on Android.
3. Press the big button.

On a TV: if the home screen does not show Connect, open it from the list of apps in the settings.

New versions come out here, on GitHub, and the app checks for them itself. Something does not work? [Open an issue](https://github.com/Koteika3528/connect/issues) or write to [@kotik3528](https://t.me/kotik3528).

<details>
<summary><b>Why does Windows or Google warn me?</b></summary>
<br>

The Windows file is not signed with a paid certificate, so SmartScreen asks once: *More info*, *Run anyway*. Google may offer to scan an app that did not come from its store. Administrator rights on Windows are needed to create a network adapter.

The APK is signed with my key, SHA-256 of the certificate: `43b2e19b79563bb472247a29cf5fcb90aa18e7fdcefc879329e03eb396dde709`. Checksums of all files are in `SHA256SUMS` of the [release](https://github.com/Koteika3528/connect/releases/latest).
</details>

<details>
<summary><b>What does the Android app ask for?</b></summary>
<br>

- **Camera**: only to scan a QR code. Say no and everything else works, a picture from the gallery included.
- **List of installed apps**: to let you choose which of them go around the VPN.
- **VPN, notifications, work in the background**: to stay connected.

No access to files, contacts, location or messages.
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
| One list of single servers, several links at once | ✓ | ✓ | ✓ |
| QR codes and swipes | no | ✓ | no |
| Several lines at once | ✓ | no | ✓ |
| Hotspot, beta | ✓ | with root | no |
| Apps outside the VPN | ✓ | ✓ | no |
| Watchdog with a spare server | no | ✓ | no |

There is no version for iPhone or Mac.
</details>

<details>
<summary><b>What has been tested?</b></summary>
<br>

- **Android:** the app on real phones and boxes. QR codes, swipes and the new menus of 2.45 in an emulator with a real server. Hotspot with root was not tried on a real phone.
- **Windows:** VPN in 1.56, this exact file, and sites in 1.54, on Windows 10 in a virtual machine. Slicing: a filter in front of that machine threw away every packet with the server's name in it. Version 1.53 could not connect, 1.54 connected and kept about 300 Mbit/s on a 300 Mbit/s line. No separate tests on Windows 11.
- **Linux:** sites without a VPN on one laptop, with an earlier version. Build 1.3 was not tried on a live Ubuntu yet.
- **Hotspot:** Ethernet on a real laptop. Some Wi-Fi adapters may refuse.
- **Subscriptions:** every format above is checked by automated tests against the real core.
</details>

## For developers

About 27 thousand lines of Go and more than 3 thousand of Kotlin, only my own code, with automated tests. The network part is written once, every system has its own app around it.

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

<details>
<summary><b>The hard parts</b></summary>
<br>

**One download over two providers.** Numbered chunks go to the line that will deliver them first, the other side puts them in order. Cutting was easy, choosing was not: a slow line easily holds a fast one back, so sometimes it is better to wait. Unplug one line in the middle of a download and the file still arrives whole. Code: [choosing a line](snippets/line_choice.go), [reassembly](snippets/reorder.go), [a fake line for tests](snippets/virtual_line_test.go).

**Sharing without Windows ICS.** The built-in connection sharing decides on its own where traffic goes and does not get along with a VPN. On Ethernet Connect does it all itself: gives out addresses, answers DNS, counts the traffic of each device. If the computer loses power while sharing, the settings of the card are put back on the next start.

**The ghost adapter.** After a crash Windows holds on to the old virtual adapter for fifteen seconds or so, and a new one with the same id cannot be created. People saw a "connecting" that never ended. Now the program takes the next id and connects at once.

**Two locks facing each other.** Connecting sometimes hung forever, with no error and no load. One part held a shared lock during a network request, another took the same two locks in the opposite order. The fix took a few lines, finding it took much longer.
</details>

## Source code

Connect is free, but it is not open source: the full source is closed, all rights reserved. This repository has the installers, this description and [samples of the code](snippets). The installers are free for personal use, see [LICENSE](LICENSE).

Connections are handled by [Xray-core](https://github.com/XTLS/Xray-core) (MPL-2.0), my change to it is open: [patches/xray-connect.patch](patches/xray-connect.patch). Sites without a VPN on Windows and Linux are opened with [zapret2](https://github.com/bol-van/zapret2). Everything that is inside is listed in [THIRD_PARTY.md](THIRD_PARTY.md).

## Need something like this?

I build network clients, VPN servers, gateways and apps for Android and Windows. koteika3528, Telegram [@kotik3528](https://t.me/kotik3528).

If Connect helped you, a ⭐ helps others find it.

<sub>Written with the help of Claude.</sub>
