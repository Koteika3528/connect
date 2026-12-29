# Connect

[Русский](README.ru.md)

Connect is a network client for Android, Windows, Linux and TVs. It sends traffic through a server you choose, shares the connection with other devices, joins two internet providers together and keeps an eye on the link by itself. People use it on real phones and computers.

**This is not the source code but a description of the project**: what it does, how it is built, which problems were hard, and a few short [code samples](snippets). The program can't be built from this repository, [all rights reserved](LICENSE).

<p>
<img src="docs/windows-home.png" width="640" alt="Main screen on Windows">
<img src="docs/android-home.png" width="205" alt="Main screen on Android">
</p>

Servers, subscriptions and devices in the screenshots are made up.

## Size

About 27 thousand lines of Go and 3.4 thousand of Kotlin, counting only my own code and no libraries. 67 automated tests. The networking part is written once and runs on every system, with a separate app around it for each.

## What it does

**Shared**
- Subscriptions and single servers, including Clash/Mihomo, sing-box and Shadowsocks formats.
- Latency checks, choosing a server, showing the route traffic really takes.
- A second mode without a server: packets are processed on the device itself. Computers use zapret, Android has its own implementation that needs no root.
- Updates with signature checks and resuming. Devices in the same home network pass them to each other.
- Traffic statistics by day and server. The sites you open are not recorded.
- Mesh, still in beta: devices find each other nearby and share a connection with one that has none.

**Android**
- Apps outside the VPN, from a list or picked by hand.
- A watchdog: if the server stops answering, the core restarts, then a spare server takes over, and later Connect returns to the chosen one.
- Quick settings tile, custom themes and a black AMOLED theme, Russian and English.
- Sharing the connection through the VPN, on rooted devices.

**Windows**
- Sharing over Wi-Fi or a free Ethernet port, with a list of devices, their traffic and blocking.
- Choosing a network card and joining two providers. Even a single download is split, not only separate connections.
- Programs outside the VPN, tray icon, its own installer and autostart.

**Linux** (version 1.0): a service with a window, .deb package. No sharing or automatic updates yet.

**TV**: a separate screen for a remote control, automatic connection. The home network and chosen apps go directly.

<p>
<img src="docs/windows-hotspot.png" width="420" alt="Sharing the connection">
<img src="docs/windows-settings.png" width="420" alt="Settings">
</p>

## How it is built

```mermaid
flowchart TB
    subgraph apps["Apps"]
        A["Android and TV<br>Kotlin, Compose"]
        W["Windows<br>Go, Wails"]
        L["Linux<br>service and window"]
    end
    subgraph core["Shared core in Go"]
        S["Subscriptions and<br>server choice"]
        T["Tunnel: Xray-core reads packets<br>straight from the system"]
        P["Packet processing<br>without a server"]
        M["Mesh"]
        J["Joining lines"]
        U["Updates"]
    end
    A --> core
    W --> core
    L --> core
    T --> N(("Network"))
    P --> N
    J --> N
    M <--> D["Nearby devices"]
    U <--> D
```

The core doesn't know where it runs. Everything that depends on the system (adapters, rules, permissions, sharing) lives in the app and reaches the core through a small set of functions.

## The hard parts

**One download over two providers.** Two lines are usually shared between connections: one goes here, another there, and a big file downloads no faster. Here the connection itself is split. Numbered chunks go to the line that will deliver them first, and the other side puts them in order. Cutting was easy, choosing was not: a slow line easily holds back a fast one, so sometimes it is better to wait. In a virtual machine with two 20 Mbit/s lines this gives 33–36. Unplug one in the middle of a download and the file still arrives whole. Code: [choosing a line](snippets/line_choice.go), [reassembly](snippets/reorder.go), [a fake line for tests](snippets/virtual_line_test.go).

**A tunnel without a local port.** Programs of this kind often open a port on 127.0.0.1, where any app on the phone can find it and get around the rules. Connect has no such port: the core reads packets directly from the network adapter that the system provides.

**Sharing without Windows ICS.** The built-in connection sharing decides on its own where traffic goes and doesn't get along with a VPN. On Ethernet, Connect does everything itself: hands out addresses, answers DNS, counts traffic for each device. If the computer is switched off while sharing, the card's settings are put back on the next start.

**Trust without internet.** Mesh devices meet where there is no server to ask. A shared key inside the program won't do, since it can be extracted from the installer. So each device has its own key and a signed credential without a name or number, and the list of revoked ones travels between neighbours. Code: [checking a credential](snippets/credential.go).

**The ghost adapter.** After a crash or a shutdown Windows holds on to the old virtual adapter for another fifteen seconds or so, and a new one with the same id can't be created. People saw a "connecting" that never ended. Now the program takes the next id and connects right away.

**Two locks facing each other.** Connecting sometimes hung forever, with no error and no load. One part of the program held a shared lock during a network request, another took the same two locks in the opposite order. The fix took a few lines, finding it took much longer. Now the request runs without the lock.

## What has been tested

| | Tested | Not tested |
|---|---|---|
| Android | real phones and an Android 16 emulator | sharing with root on a real phone |
| Windows | Windows 10 in a virtual machine, users' computers | no separate tests on Windows 11 |
| Joining lines | a virtual machine with two lines | long use on an ordinary computer, sleep and wake |
| Sharing | Ethernet on a real laptop | some Wi-Fi adapters |
| Mesh | a test bench of five networks and emulators | two real phones side by side |
| Linux | the mode without a server on one laptop | VPN, joining lines and Mesh |

## Third-party work

Connections to servers are handled by [Xray-core](https://github.com/XTLS/Xray-core), packet processing on Windows and Linux builds on [zapret](https://github.com/bol-van/zapret2). The full list with authors and licences is in [THIRD_PARTY.md](THIRD_PARTY.md).

All rights reserved, the code is for viewing only: [LICENSE](LICENSE). Written with the help of Claude.

Author: Kotik, Telegram [@kotik3528](https://t.me/kotik3528).
