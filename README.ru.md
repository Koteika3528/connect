<h1 align="center">Connect</h1>
<p align="center">VPN-клиент для Windows, Android, телевизоров и Linux. Умеет пользоваться несколькими интернетами сразу.</p>
<p align="center">
<a href="https://github.com/Koteika3528/connect/releases/latest"><b>Скачать</b></a> · <a href="README.md">English</a>
</p>

<p align="center"><img src="docs/windows-home.png" width="760" alt="Главный экран в Windows"></p>

Сервер или ссылка на подписку ваши, остальное делает Connect: проверяет задержку, подключается, следит за связью, раздаёт её телевизору или приставке. Учётных записей, рекламы и отправки статистики нет.

## Скачать

| Система | Файл | |
|---|---|---|
| Windows 10, 11 (64 бита) | [Connect-Windows-1.53.exe](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Windows-1.53.exe) | Ставится или запускается без установки. Нужны права администратора: программа создаёт сетевой адаптер |
| Android 8+, Android TV | [Connect-Android-2.44.apk](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Android-2.44.apk) | Для всех устройств. [Только arm64](https://github.com/Koteika3528/connect/releases/download/v1.53/Connect-Android-2.44-arm64.apk) вдвое меньше |
| Ubuntu 24.04+ | [connect-vpn_1.0_amd64.deb](https://github.com/Koteika3528/connect/releases/download/v1.53/connect-vpn_1.0_amd64.deb) | `sudo apt install ./connect-vpn_1.0_amd64.deb` |

Файл для Windows не подписан платным сертификатом, поэтому SmartScreen один раз спросит: «Подробнее», «Выполнить в любом случае». Суммы лежат в `SHA256SUMS`.

Дальше нажмите **+** и вставьте ссылку на подписку, `vless://` или JSON.

## Что умеет

- **Несколько интернетов сразу.** Кабель, Wi-Fi и телефон по USB работают вместе, один отвалился, остальные продолжают. С моей серверной частью делится даже одна загрузка: кабель 300 и Wi-Fi 45 Мбит/с дают 336, кабель 300 и плохой Wi-Fi 15 дают 309 (проверено в виртуальной машине). В этом выпуске серверной части нет, поэтому по линиям расходятся разные соединения.
- **Раздача** по Wi-Fi или через свободный порт Ethernet: телевизор и приставка получают VPN без программы на них. Видно скорость и трафик каждого устройства.
- **Режим без сервера.** На компьютере работает [zapret](https://github.com/bol-van/zapret2), на Android своя реализация без root.
- VLESS (TCP, XHTTP, WebSocket, gRPC, REALITY), VMess, Trojan, Shadowsocks, Hysteria2, подписки Clash/Mihomo и sing-box.
- Программы мимо VPN, сторож с запасным сервером на Android, экран для пульта на телевизоре.
- Трафик по дням и серверам, сайты не записываются. Чёрная тема для AMOLED, свои темы, русский и английский.

<p align="center">
<img src="docs/windows-hotspot.png" width="400" alt="Раздача"> <img src="docs/windows-zapret.png" width="400" alt="Zapret">
</p>
<p align="center">
<img src="docs/android-home.png" width="220" alt="Android"> <img src="docs/windows-lines.png" width="220" alt="Выбор линий"> <img src="docs/windows-stats.png" width="220" alt="Статистика">
</p>
<p align="center"><sub>Серверы и устройства на снимках выдуманы.</sub></p>

Как устроено, что было трудным и что проверено, подробно написано в [английской версии](README.md).

## Исходники

Полный исходный код закрыт. Здесь установщики, рассказ о проекте и [фрагменты кода](snippets). Установщиками можно бесплатно пользоваться для себя, условия в [LICENSE](LICENSE). Соединения ведёт [Xray-core](https://github.com/XTLS/Xray-core) (MPL-2.0), моя правка к нему открыта: [patches/xray-connect.patch](patches/xray-connect.patch). Остальное перечислено в [THIRD_PARTY.md](THIRD_PARTY.md).

Берусь за такую работу: сетевые программы, VPN-серверы, шлюзы, приложения для Android и Windows. Telegram [@kotik3528](https://t.me/kotik3528).

<sub>Написано с помощью Claude.</sub>
