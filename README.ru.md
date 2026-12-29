<p align="center"><img src="docs/cover.png" alt="Connect"></p>
<p align="center"><a href="https://github.com/Koteika3528/connect/releases/latest"><b>Скачать</b></a> · <a href="README.md">English</a></p>

# Провайдер режет VPN? Этот пробивается сам

Обычный VPN умеет одно: подключаться. Сеть оборвала, и крутится вечное «подключение». Connect в таком случае отправляет тот же первый пакет заново, нарезанный по-другому, пока фильтр не перестанет его узнавать. На сервере менять ничего не надо.

> **Замер на мобильной сети, которая обрывает подключения к зарубежным серверам:** обычным способом 0 из 3, через Connect 10 из 10, примерно за 0,4 секунды. Работает на Windows, Android и Linux.

<p align="center"><img src="docs/demo.gif" width="820" alt="Подключение, вторая и третья линия, обрыв кабеля"></p>
<p align="center"><sub>Интерфейс настоящий, серверы и скорости выдуманы.</sub></p>

## Что умеет

- **Все интернеты сразу** (Windows, Linux). Кабель, Wi-Fi и телефон по USB работают вместе, один отвалился, остальные продолжают. С моей серверной частью делится даже одна загрузка: кабель 300 и Wi-Fi 45 дают 336 Мбит/с. В этом выпуске серверной части нет, по линиям расходятся разные соединения.
- **Сайты без VPN.** Вкладка Zapret сама подбирает способ под провайдера и сама замечает закрытые сайты. YouTube, Discord с голосом, Telegram и любые свои адреса. На Android без root.
- **VPN для телевизора и приставки** без установки на них: раздача по Wi-Fi или Ethernet, свой сервер для гостей, скорость и трафик каждого устройства, блокировка. VPN упал, значит, гости без интернета, а не мимо.
- **Почти любые ссылки.** VLESS, VMess, Trojan, Shadowsocks, Hysteria2, WireGuard, SOCKS5, HTTP. REALITY, Vision, XHTTP, WebSocket, gRPC, HTTPUpgrade, mKCP. Подписки списком и в base64, Clash и Mihomo, sing-box, Xray JSON. Группы `url-test`, `fallback` и `load-balance` держат самый быстрый сервер. Нет TUIC, AnyTLS, SSR, Snell и AmneziaWG.
- **Без лазейки на 127.0.0.1.** Локального прокси нет, другие приложения не найдут его и не узнают адрес сервера.
- **Сторож на Android.** Сервер замолчал: перезапуск, потом запасной сервер, потом возврат на выбранный.
- Программы мимо VPN, запуск приложения без VPN, экран для пульта на телевизоре, статистика за 30 дней, чёрная тема для AMOLED, свои темы и котик вместо кнопки.

<p align="center"><img src="docs/windows-zapret.png" width="400" alt="Zapret"> <img src="docs/windows-hotspot.png" width="400" alt="Раздача"></p>
<p align="center"><img src="docs/android-home.png" width="220" alt="Android"> <img src="docs/android-zapret.png" width="220" alt="Zapret на Android"> <img src="docs/windows-lines.png" width="220" alt="Несколько линий"></p>

## Установка

- **Windows 10, 11:** [Connect-Windows-1.54.exe](https://github.com/Koteika3528/connect/releases/download/v1.54/Connect-Windows-1.54.exe). SmartScreen один раз спросит: «Подробнее», «Выполнить в любом случае».
- **Android 8+, Android TV:** [Connect-Android-2.44.apk](https://github.com/Koteika3528/connect/releases/download/v1.54/Connect-Android-2.44.apk), для большинства телефонов хватит [arm64](https://github.com/Koteika3528/connect/releases/download/v1.54/Connect-Android-2.44-arm64.apk), для приставок на Intel [x86_64](https://github.com/Koteika3528/connect/releases/download/v1.54/Connect-Android-2.44-x86_64.apk).
- **Ubuntu 24.04+:** [connect-vpn_1.1_amd64.deb](https://github.com/Koteika3528/connect/releases/download/v1.54/connect-vpn_1.1_amd64.deb), `sudo apt install ./connect-vpn_1.1_amd64.deb`.

Нажмите **+** и вставьте свою ссылку. Серверов внутри нет. Учётных записей, рекламы и отправки данных тоже.

Что проверено, как устроено и что было трудным, подробно написано в [английской версии](README.md). Полный исходный код закрыт, здесь установщики и [фрагменты](snippets), условия в [LICENSE](LICENSE).

Берусь за такую работу: сетевые программы, VPN-серверы, шлюзы, приложения для Android и Windows. Telegram [@kotik3528](https://t.me/kotik3528).

<sub>Написано с помощью Claude.</sub>
