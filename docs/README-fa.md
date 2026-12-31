<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca" target="_blank" rel="noopener noreferrer">
    <img width="160" height="160" src="../dashboard/src/assets/logo.svg" alt="Rebecca logo">
  </a>
</p>

<h1 align="center">Rebecca</h1>

<p align="center">
  پنل خودمیزبان برای راه‌اندازی سرویس پروکسی و VPN، بر پایهٔ <a href="https://github.com/XTLS/Xray-core">Xray</a>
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

## رِبِکا چیست؟

اداره کردن دستی یک سرویس پروکسی یعنی برای هر اکانت کانفیگ سرور را ویرایش کنید، حجم و تاریخ انقضا را خودتان دنبال کنید و همین کار را روی هر سرور تکرار کنید. رِبِکا همهٔ این‌ها را از یک داشبورد وب انجام می‌دهد: اینباندها را یک بار تعریف می‌کنید، آن‌ها را در سرویس دسته‌بندی می‌کنید و برای هر کاربر محدودیت خودش را می‌گذارید. هر کاربر یک لینک اشتراک می‌گیرد که با تغییر سرورها به‌روز می‌ماند.

بک‌اند با Go و داشبورد با React نوشته شده است.

## امکانات

- **پروتکل‌ها:** VLESS (TLS، REALITY، Vision)، VMess، Trojan، Shadowsocks، Hysteria2، MASQUE، WireGuard، AmneziaWG، OpenVPN، IKEv2، L2TP/IPsec، SSTP، AnyConnect، SSH و غیره. فهرست کامل و محدودیت‌های هرکدام در [راهنمای اینباند](../tutorials/content/docs/admin/inbounds.fa.md).
- **نودها:** اجرای اینباندها روی چند سرور و مدیریت همه از یک پنل.
- **محدودیت کاربر:** حجم، تاریخ انقضا، ریست دوره‌ای، فعال‌سازی پس از اولین اتصال (On Hold)، محدودیت دستگاه (IP) و سرعت.
- **اشتراک:** لینک، کد QR و خروجی Clash، Clash Meta، sing-box، Outline و JSON برای Xray/V2Ray.
- **ادمین‌ها:** نقش و دسترسی، سهمیهٔ جدا برای هر ادمین، ورود دومرحله‌ای و کلید API.
- **نگهداری:** آمار مصرف، عیب‌یابی، لاگ، بکاپ و اعلان تلگرام، وبهوک و پورت مشترک با HAProxy.
- **خودکارسازی:** REST API، ابزار خط فرمان و سرور MCP برای دستیارهای هوش مصنوعی.
- **زبان داشبورد:** فارسی، انگلیسی، روسی و چینی.

نسخهٔ جداگانهٔ Premium کیف پول ادمین، فروشندگی (reseller)، منطق سفارشی پنل و نصب خودکار نود را اضافه می‌کند. بقیهٔ موارد بالا در همین نسخهٔ متن‌باز هست.

## پیش‌نیازها

- سرور لینوکسی با systemd و دسترسی root (معماری amd64، 386، arm64، armv5/6/7 یا s390x).
- دامنه و گواهی SSL برای باز کردن داشبورد از بیرون سرور.
- یکی از SQLite، MySQL یا MariaDB.

## نصب

نصب‌کننده یک سرویس systemd می‌سازد و نسخهٔ مناسب معماری سرور را دانلود می‌کند:

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/master/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install
```

برای کانال dev (جدیدترین تغییرات، کمتر تست‌شده):

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/dev/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install --dev
```

اسکریپت را دقیقاً مثل بالا با `sudo bash -s --` اجرا کنید. اجرای `sudo bash -c "$(curl ...)"` ممکن است با خطای `Argument list too long` متوقف شود.

نصب‌کننده نوع دیتابیس را می‌پرسد. برای رد کردن سؤال `--database sqlite`، `--database mysql` یا `--database mariadb` بدهید. برای اضافه کردن سرور، [نود رِبِکا](https://github.com/rebeccapanel/rebecca-node) را روی آن نصب کنید.

## اولین ورود

برنامه در `/opt/rebecca`، تنظیمات در `/opt/rebecca/.env` و داده‌ها در `/var/lib/rebecca` است. یک ادمین full-access بسازید:

```bash
rebecca cli admin create --role full_access
```

سپس دامنه را به سرور وصل کنید، گواهی بگیرید و `https://YOUR_DOMAIN:8000/dashboard/` را باز کنید. داشبورد با IP در دسترس نیست.

برای تست بدون دامنه، تونل SSH بزنید و تا وقتی باز است `http://localhost:8000/dashboard/` را ببینید:

```bash
ssh -L 8000:localhost:8000 user@server
```

## شیوهٔ استفاده

ساخت یک اکانت آمادهٔ اتصال پنج قدم دارد:

1. **اینباند:** پروتکل و پورتی که سرور روی آن گوش می‌دهد.
2. **هاست:** آدرسی که کلاینت به آن وصل می‌شود.
3. **سرویس:** دسته‌بندی هاست‌ها در یک پلن.
4. **کاربر:** ساخت اکانت با حجم و تاریخ انقضا.
5. **لینک:** دادن لینک اشتراک یا کد QR به کاربر.

[شروع سریع](../tutorials/content/docs/quick-start.fa.md) هر قدم را توضیح می‌دهد.

دستورهای روزمره روی سرور:

```bash
rebecca status
rebecca logs
rebecca restart
rebecca backup
rebecca update
rebecca ssl
rebecca --help
```

## تنظیمات

تنظیمات از `/opt/rebecca/.env` یا متغیرهای محیطی خوانده می‌شود. همهٔ آن‌ها با مقدار پیش‌فرض در [`.env.example`](../.env.example) آمده‌اند. معمولاً فقط این‌ها تغییر می‌کنند:

| متغیر | توضیح |
| --- | --- |
| `SQLALCHEMY_DATABASE_URL` | آدرس دیتابیس. الزامی است. نام آن برای سازگاری حفظ شده. |
| `UVICORN_HOST` | آدرسی که پنل روی آن گوش می‌دهد. پیش‌فرض `0.0.0.0`. |
| `UVICORN_PORT` | پورت پنل. پیش‌فرض `8000`. |
| `UVICORN_SSL_CERTFILE`, `UVICORN_SSL_KEYFILE` | گواهی و کلید TLS پنل. |
| `USERS_AUTODELETE_DAYS` | حذف کاربران منقضی پس از این تعداد روز. `-1` (پیش‌فرض) یعنی غیرفعال. |
| `USER_AUTODELETE_INCLUDE_LIMITED_ACCOUNTS` | حذف خودکار شامل کاربران محدودشده هم بشود. |

## مستندات

همین راهنماها داخل پنل هم در دسترس‌اند.

- [معرفی](../tutorials/content/docs/_index.fa.md)
- [نصب](../tutorials/content/docs/installation.fa.md)
- [شروع سریع](../tutorials/content/docs/quick-start.fa.md)
- [مدیریت](../tutorials/content/docs/admin/_index.fa.md)
- [نودها](../tutorials/content/docs/admin/nodes.fa.md)
- [بکاپ و بازیابی](../tutorials/content/docs/backup-restore.fa.md)
- [امنیت](../tutorials/content/docs/security.fa.md)
- [رفع مشکل](../tutorials/content/docs/troubleshooting.fa.md)
- [اتصال مدیریتی نود](../docs/node-control-transport.fa.md)

<details>
<summary>نصب دستی از سورس (پیشرفته)</summary>

1. Xray-core را با [Xray-install](https://github.com/XTLS/Xray-install) نصب کنید.
2. پروژه را clone کنید و داشبورد و باینری‌های Go را بسازید:

```bash
git clone https://github.com/rebeccapanel/Rebecca.git
cd Rebecca/dashboard
npm ci
VITE_BASE_API=/api/ npm run build -- --outDir=build --assetsDir=statics
cp ./build/index.html ./build/404.html
cd ..
bash scripts/build_binary.sh
```

3. فایل تنظیمات را بسازید و ویرایش کنید: `cp .env.example .env`
4. مهاجرت دیتابیس را اجرا کنید. بازگشت به نسخهٔ قبلی پشتیبانی نمی‌شود، پس قبل از ارتقای دیتابیس موجود `./dist/rebecca-cli migrate status` را ببینید:

```bash
./dist/rebecca-cli migrate up
```

5. سرور را اجرا کنید. برای سرویس systemd از این فایل استفاده کنید و مسیرها را با محل clone تنظیم کنید:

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

سپس `sudo systemctl daemon-reload && sudo systemctl enable --now rebecca` را اجرا کنید.

</details>

## مشارکت

از Pull Request و Issue استقبال می‌کنیم. [راهنمای مشارکت](CONTRIBUTING.md) را بخوانید، از `dev` شاخه بگیرید و PR را به `dev` بفرستید. قبل از push این‌ها را اجرا کنید:

```bash
go test ./...
cd dashboard && npm ci && npm test && npm run build
```

برای گزارش باگ، نسخه، نوع دیتابیس، نسخهٔ نود و Xray و لاگ مربوط را در [Issue](https://github.com/rebeccapanel/Rebecca/issues) بنویسید و اطلاعات محرمانه را حذف کنید. برای سؤال از [کانال تلگرام](https://t.me/rebeccapanel_rebecca) استفاده کنید.

## امنیت

آسیب‌پذیری‌ها را در Issue عمومی گزارش نکنید. از [گزارش خصوصی](https://github.com/rebeccapanel/Rebecca/security/advisories/new) استفاده کنید.

## حمایت مالی

اگر رِبِکا برایتان مفید است، می‌توانید از توسعهٔ آن حمایت کنید:

- TRON (TRC20): `TGftLESDAeRncE7yMAHrTUCsixuUwPc6qp`
- ETH, BNB, MATIC (ERC20, BEP20): `0x413eb47C430a3eb0E4262f267C1AE020E0C7F84D`
- TON: `UQDNpA3SlFMorlrCJJcqQjix93ijJfhAwIxnbTwZTLiHZ0Xa`

## مجوز

تحت مجوز [AGPL-3.0](../LICENSE) منتشر شده است.
