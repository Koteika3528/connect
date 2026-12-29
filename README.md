<h1 align="center">Connect</h1>
<p align="center">A VPN client for Windows, Android, Android TV and Linux that can use several internet lines at once.</p>
<p align="center">
<a href="https://github.com/Koteika3528/connect/releases/latest"><b>Download</b></a> · <a href="#what-it-does">Features</a> · <a href="#how-it-is-built">How it is built</a> · <a href="#the-hard-parts">The hard parts</a> · <a href="README.ru.md">По-русски</a>
</p>

<p align="center"><img src="docs/windows-home.png" width="760" alt="Main screen on Windows"></p>

You bring your own server or subscription link, Connect does the rest: checks latency, connects, watches the link, shares it with a TV or a console. No account, no ads, no statistics sent to anyone.

I wrote it alone, from the packet level to the interface. People use it every day.

## Download

| System | File | Notes |
|---|---|---|
| Windows 10, 11 (64-bit) | [Connect-Windows-1.53.exe](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Windows-1.53.exe) | Installs, or just runs without installing. Asks for administrator rights: it creates a network adapter |
| Android 8+, Android TV | [Connect-Android-2.44.apk](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Android-2.44.apk) | One file for all phones. [arm64 only](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Android-2.44-arm64.apk) is half the size |
| Ubuntu 24.04+ | [connect-vpn_1.0_amd64.deb](https://github.com/Koteika3528/connect/releases/download/v1.53/connect-vpn_1.0_amd64.deb) | `sudo apt install ./connect-vpn_1.0_amd64.deb` |

The APK is signed with my key, SHA-256 of the certificate `43b2e19b79563bb472247a29cf5fcb90aa18e7fdcefc879329e03eb396dde709`, and asks for no access to files, contacts, location or messages. On x86 TV boxes take `Connect-Android-2.44-x86_64.apk` from the release. Google may still offer to scan an app that did not come from its store.

The Windows file is not signed with a paid certificate, so SmartScreen asks once: *More info*, *Run anyway*. Checksums are in `SHA256SUMS` of the release.

Then press **+** and paste a subscription link, a `vless://` link or a JSON config.

## What it does

<table>
<tr>
<td width="50%"><img src="docs/windows-lines.png" alt="Choosing network interfaces"></td>
<td>

### Several lines at once
Tick cable, Wi-Fi and a phone on USB, and Connect spreads traffic over all of them. One breaks, the others go on without a reconnect.

With my own server part even a single download is split between the lines. Measured in a virtual machine:

| Lines | Together |
|---|---|
| cable 300 + Wi-Fi 45 Mbit/s | 336 Mbit/s |
| cable 300 + bad Wi-Fi 15 Mbit/s | 309 Mbit/s |
| two mobile lines, 20 each | 34–40 Mbit/s |

The server part is not in this release: there the split goes by connections.

</td>
</tr>
<tr>
<td>

### Sharing with a TV, a box, a console
Hotspot over Wi-Fi or a free Ethernet port. Devices get the VPN without any app on them. Speed and traffic of each device, names, blocking.

</td>
<td width="50%"><img src="docs/windows-hotspot.png" alt="Hotspot"></td>
</tr>
<tr>
<td width="50%"><img src="docs/windows-zapret.png" alt="Zapret"></td>
<td>

### A mode without any server
Some providers break connections to certain sites by their first packets. The second tab changes these packets on the device itself and finds the working recipe for the provider. Windows and Linux use [zapret](https://github.com/bol-van/zapret2), Android has my own implementation without root.

</td>
</tr>
</table>

**Also**

- VLESS (TCP, XHTTP, WebSocket, gRPC, REALITY), VMess, Trojan, Shadowsocks, Hysteria2. Subscriptions in Clash/Mihomo, sing-box and plain formats.
- Apps that go around the VPN, on Windows and Android.
- A watchdog on Android: the server is silent, so the core restarts, then a spare server takes over, and later Connect returns to the chosen one.
- An Android TV screen for a remote control.
- Traffic by day and by server. Sites are never recorded.
- True black theme for AMOLED, your own themes, English and Russian.

<p align="center">
<img src="docs/android-home.png" width="230" alt="Android">
<img src="docs/windows-settings.png" width="230" alt="Settings">
<img src="docs/windows-stats.png" width="230" alt="Traffic statistics">
</p>
<p align="center"><sub>Servers and devices in the pictures are made up.</sub></p>

## How it is built

About 27 thousand lines of Go and 3.4 thousand of Kotlin, only my own code, and 67 automated tests. The network part is written once, every system has its own app around it.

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

## What has been tested

| | Tested | Not tested |
|---|---|---|
| Windows | this exact file on Windows 10 in a virtual machine: installing, VPN, the mode without a server. The app itself runs on users' computers | separate tests on Windows 11 |
| Android | the app on real phones and boxes, this public build in an Android 16 emulator | sharing with root on a phone |
| Linux | the mode without a server on one laptop | VPN and joining lines on many distributions |
| Sharing | Ethernet on a real laptop | some Wi-Fi adapters |

## Source code

The full source is closed. This repository has the installers, a description of the project and [samples of the code](snippets). The installers are free for personal use, see [LICENSE](LICENSE).

Connections are handled by [Xray-core](https://github.com/XTLS/Xray-core) (MPL-2.0). My change to it is open: [patches/xray-connect.patch](patches/xray-connect.patch). Everything else that is inside is listed in [THIRD_PARTY.md](THIRD_PARTY.md).

## Contact

I take on work like this: network clients, VPN servers, gateways, apps for Android and Windows. Telegram [@kotik3528](https://t.me/kotik3528). Bugs go to [Issues](https://github.com/Koteika3528/connect/issues).

<sub>Written with the help of Claude.</sub>
