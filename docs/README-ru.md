<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca" target="_blank" rel="noopener noreferrer">
    <img width="160" height="160" src="../dashboard/src/assets/logo.svg" alt="Rebecca logo">
  </a>
</p>

<h1 align="center">Rebecca</h1>

<p align="center">
  Self-hosted панель для прокси- и VPN-сервиса на базе <a href="https://github.com/XTLS/Xray-core">Xray</a>
</p>

<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/rebeccapanel/Rebecca/build.yml?style=flat-square" alt="Build status"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/rebeccapanel/Rebecca?style=flat-square" alt="License"></a>
  <a href="https://t.me/rebeccapanel_rebecca"><img src="https://img.shields.io/badge/telegram-channel-blue?style=flat-square&logo=telegram" alt="Telegram channel"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> /
  <a href="./README-fa.md">فارسی</a> /
  <a href="./README-zh-cn.md">简体中文</a> /
  <a href="./README-ru.md">Русский</a>
</p>

## Что такое Rebecca?

Вести прокси-сервис вручную — значит править конфигурацию сервера для каждого аккаунта, самому следить за лимитами и сроками и повторять это на каждом сервере. Rebecca делает всё это из одной веб-панели: входящие подключения настраиваются один раз, объединяются в сервисы, а каждому пользователю задаются свои лимиты. Пользователь получает одну ссылку подписки, которая обновляется при изменении серверов.

Бэкенд написан на Go, панель — на React.

## Возможности

- **Протоколы:** VLESS (TLS, REALITY, Vision), VMess, Trojan, Shadowsocks, Hysteria2, MASQUE, WireGuard, AmneziaWG, OpenVPN, IKEv2, L2TP/IPsec, SSTP, AnyConnect, SSH и другие. Полный список и ограничения — в [руководстве по входящим](../tutorials/content/docs/admin/inbounds.md).
- **Узлы:** запуск входящих на нескольких серверах под управлением одной панели.
- **Лимиты пользователей:** трафик, срок действия, периодический сброс, активация при первом подключении, лимит устройств (IP) и скорости.
- **Подписки:** ссылки, QR-коды, Clash, Clash Meta, sing-box, Outline и JSON для Xray/V2Ray.
- **Администраторы:** роли и права, отдельные квоты, двухфакторная аутентификация и API-ключи.
- **Эксплуатация:** статистика, диагностика, логи, резервные копии и уведомления в Telegram, вебхуки, общие порты через HAProxy.
- **Автоматизация:** REST API, утилита командной строки и MCP-сервер для ИИ-ассистентов.
- **Языки панели:** английский, персидский, русский и китайский.

Отдельная редакция Premium добавляет кошельки администраторов, реселлеров, собственную логику панели и автоматическую установку узлов. Всё остальное из списка есть в этой открытой редакции.

## Требования

- Linux-сервер с systemd и правами root (amd64, 386, arm64, armv5/6/7 или s390x).
- Домен и SSL-сертификат, чтобы открывать панель извне.
- SQLite, MySQL или MariaDB.

## Установка

Установщик создаёт службу systemd и скачивает релиз под вашу архитектуру:

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/master/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install
```

Канал dev (самые новые изменения, меньше тестов):

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/dev/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install --dev
```

Запускайте скрипт через `sudo bash -s --`, как показано. Вариант `sudo bash -c "$(curl ...)"` может завершиться ошибкой `Argument list too long`.

Установщик спросит, какую базу использовать. Чтобы пропустить вопрос, укажите `--database sqlite`, `--database mysql` или `--database mariadb`. Чтобы добавить сервер, установите на него [узел Rebecca](https://github.com/rebeccapanel/rebecca-node).

## Первый вход

Приложение находится в `/opt/rebecca`, настройки — в `/opt/rebecca/.env`, данные — в `/var/lib/rebecca`. Создайте администратора с полным доступом:

```bash
rebecca cli admin create --role full_access
```

Затем направьте домен на сервер, получите сертификат и откройте `https://YOUR_DOMAIN:8000/dashboard/`. По IP-адресу панель недоступна.

Для проверки без домена откройте SSH-туннель и, пока он открыт, зайдите на `http://localhost:8000/dashboard/`:

```bash
ssh -L 8000:localhost:8000 user@server
```

## Использование

Рабочий аккаунт создаётся за пять шагов:

1. **Входящее подключение:** протокол и порт, который слушает сервер.
2. **Хост:** адрес, к которому подключаются клиенты.
3. **Сервис:** объединение хостов в тариф.
4. **Пользователь:** аккаунт с лимитом трафика и сроком.
5. **Ссылка:** передайте пользователю ссылку подписки или QR-код.

Подробно — в [быстром старте](../tutorials/content/docs/quick-start.md).

Повседневные команды на сервере:

```bash
rebecca status
rebecca logs
rebecca restart
rebecca backup
rebecca update
rebecca ssl
rebecca --help
```

## Настройка

Настройки берутся из `/opt/rebecca/.env` или переменных окружения. Все переменные и значения по умолчанию — в [`.env.example`](../.env.example). Обычно меняют только эти:

| Переменная | Описание |
| --- | --- |
| `SQLALCHEMY_DATABASE_URL` | Адрес базы данных. Обязательна. Имя сохранено для совместимости. |
| `UVICORN_HOST` | Адрес, который слушает панель. По умолчанию `0.0.0.0`. |
| `UVICORN_PORT` | Порт панели. По умолчанию `8000`. |
| `UVICORN_SSL_CERTFILE`, `UVICORN_SSL_KEYFILE` | TLS-сертификат и ключ панели. |
| `USERS_AUTODELETE_DAYS` | Удалять истёкших пользователей через это число дней. `-1` (по умолчанию) — выключено. |
| `USER_AUTODELETE_INCLUDE_LIMITED_ACCOUNTS` | Удалять автоматически и ограниченные аккаунты. |

## Документация

Те же руководства доступны внутри панели (ссылки ниже ведут на английские версии).

- [Обзор](../tutorials/content/docs/_index.md)
- [Установка](../tutorials/content/docs/installation.md)
- [Быстрый старт](../tutorials/content/docs/quick-start.md)
- [Администрирование](../tutorials/content/docs/admin/_index.md)
- [Узлы](../tutorials/content/docs/admin/nodes.md)
- [Резервное копирование](../tutorials/content/docs/backup-restore.md)
- [Безопасность](../tutorials/content/docs/security.md)
- [Решение проблем](../tutorials/content/docs/troubleshooting.md)
- [Управляющие соединения узлов](../docs/node-control-transport.md)

<details>
<summary>Ручная установка из исходников (для опытных)</summary>

1. Установите Xray-core через [Xray-install](https://github.com/XTLS/Xray-install).
2. Клонируйте проект и соберите панель и Go-бинарники:

```bash
git clone https://github.com/rebeccapanel/Rebecca.git
cd Rebecca/dashboard
npm ci
VITE_BASE_API=/api/ npm run build -- --outDir=build --assetsDir=statics
cp ./build/index.html ./build/404.html
cd ..
bash scripts/build_binary.sh
```

3. Создайте и отредактируйте файл настроек: `cp .env.example .env`.
4. Выполните миграции базы. Откат не поддерживается, поэтому перед обновлением существующей базы проверьте `./dist/rebecca-cli migrate status`:

```bash
./dist/rebecca-cli migrate up
```

5. Запустите сервер. Для службы systemd используйте этот юнит, поправив пути:

```ini
[Unit]
Description=Rebecca
After=network.target

[Service]
WorkingDirectory=/opt/rebecca
EnvironmentFile=/opt/rebecca/.env
ExecStart=/opt/rebecca/dist/rebecca-server
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Затем выполните `sudo systemctl daemon-reload && sudo systemctl enable --now rebecca`.

</details>

## Участие в разработке

Pull request и issue приветствуются. Прочитайте [руководство](CONTRIBUTING.md), создавайте ветку от `dev` и открывайте PR в `dev`. Перед отправкой запустите проверки:

```bash
go test ./...
cd dashboard && npm ci && npm test && npm run build
```

Сообщая об ошибке, укажите в [issue](https://github.com/rebeccapanel/Rebecca/issues) версию, тип базы, версии узла и Xray и нужные логи, удалив секреты. Вопросы задавайте в [Telegram-канале](https://t.me/rebeccapanel_rebecca).

## Безопасность

Не сообщайте об уязвимостях в открытых issue. Используйте [приватный отчёт об уязвимости](https://github.com/rebeccapanel/Rebecca/security/advisories/new).

## Поддержать проект

Если Rebecca вам полезна, вы можете поддержать разработку:

- TRON (TRC20): `TGftLESDAeRncE7yMAHrTUCsixuUwPc6qp`
- ETH, BNB, MATIC (ERC20, BEP20): `0x413eb47C430a3eb0E4262f267C1AE020E0C7F84D`
- TON: `UQDNpA3SlFMorlrCJJcqQjix93ijJfhAwIxnbTwZTLiHZ0Xa`

## Лицензия

Распространяется по лицензии [AGPL-3.0](../LICENSE).
