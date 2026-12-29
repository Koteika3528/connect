# Third-party work / Чужие части

Connect is built on other people's work. The repository has only the list, the installers in the releases carry these parts inside. The sources are at the links, my change to Xray-core is in [patches](patches).

Connect стоит на работе других людей. В репозитории только список, сами части лежат внутри установщиков из выпусков. Исходники по ссылкам, моя правка к Xray-core в [patches](patches).

| Project | Author | What for / Для чего | Licence |
|---|---|---|---|
| [Xray-core](https://github.com/XTLS/Xray-core) | XTLS | connections to servers, with a small patch of ours / соединения с серверами, с небольшой нашей правкой | MPL-2.0 |
| [REALITY](https://github.com/XTLS/REALITY) | XTLS | part of Xray-core / часть Xray-core | MPL-2.0 |
| [zapret2](https://github.com/bol-van/zapret2), [zapret-win-bundle](https://github.com/bol-van/zapret-win-bundle) | bol-van | packet processing on Windows and Linux / обработка пакетов в Windows и Linux | MIT |
| [byedpi](https://github.com/hufrea/byedpi) | hufrea | ideas, no code / идеи, без кода | MIT |
| [tg-ws-proxy](https://github.com/Flowseal/tg-ws-proxy) | Flowseal | method, no code / метод, без кода | MIT |
| [WinDivert](https://github.com/basil00/WinDivert) | basil00 | packet capture on Windows / перехват пакетов в Windows | LGPL-3.0 or GPL-2.0 |
| [Wintun](https://www.wintun.net) | WireGuard LLC | virtual network adapter on Windows / виртуальный сетевой адаптер в Windows | own licence for the ready DLL |
| [Cygwin](https://www.cygwin.com) runtime | Cygwin authors | comes with the zapret bundle / идёт вместе с zapret | LGPL-3.0 or later |
| [Wails](https://github.com/wailsapp/wails) | Lea Anthony and contributors | desktop window / окно программы на компьютере | MIT |
| [flag-icons](https://github.com/lipis/flag-icons) | Panayiotis Lipiridis | flags / флаги | MIT |
| [juju/ratelimit](https://github.com/juju/ratelimit) | Canonical | speed limits inside Xray-core / ограничение скорости внутри Xray-core | LGPL-3.0 with a linking exception |
| Jetpack Compose | Google | Android interface / интерфейс на Android | Apache-2.0 |

The rest are Go modules under MIT, BSD, Apache-2.0 and ISC.
Остальное это модули Go под MIT, BSD, Apache-2.0 и ISC.

Windows, Android and other product names belong to their owners. The project is not affiliated with any of them.
