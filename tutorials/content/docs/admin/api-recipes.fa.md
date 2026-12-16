---
title: "دستورهای آمادهٔ API"
weight: 18
description: "مثال‌های curl قابل‌کپی برای کارهای روزمره: خواندن مصرف، تمدید، غیرفعال‌کردن، ریست، revoke اشتراک، عملیات گروهی و مدیریت خطا."
adminOnly: true
---

این صفحه مجموعه‌ای از دستورهای کوچک `curl` برای کارهایی است که بیشتر انجام می‌دهید. بر پایهٔ [مستندات API](../api-docs/) است که احراز هویت، خانواده‌های مسیر و کدهای خطا را توضیح می‌دهد. همهٔ داده‌های زیر نمونه است: دامنه، کلید و نام‌ها را با مال خودتان عوض کنید.

## آماده‌سازی

برای ادمینی که اسکریپت باید به‌جایش کار کند کلید API بسازید ([ادمین‌ها](../admins/#قدم-۶-کلیدهای-api-ادمین) یا [حساب من](../my-account/) را ببینید)، آن را در یک متغیر محیطی نگه دارید و هرگز در تاریخچهٔ دستورها یا مخزن نگذارید.

```bash
export PANEL="https://panel.example.com"
export REBECCA_API_KEY="rk_replace_with_your_own_key"
```

هر درخواست کلید را در هدر می‌فرستد:

```bash
curl -s "$PANEL/api/admin" -H "Authorization: Bearer $REBECCA_API_KEY"
```

پنل به‌جای همان ادمین، با نقش، مجوزها و سقف‌هایش جواب می‌دهد. فراخوانی بیرون از این حدود `403` می‌دهد.

## خواندن

یک کاربر، با نام کاربری یا شناسهٔ ثابت:

```bash
curl -s "$PANEL/api/user/sample_user" -H "Authorization: Bearer $REBECCA_API_KEY"
curl -s "$PANEL/api/users/by-id/42" -H "Authorization: Bearer $REBECCA_API_KEY"
```

در یکپارچه‌سازی‌ای که باید از تغییر نام جان سالم به در ببرد، شناسه را ترجیح دهید.

مصرف یک کاربر و IPهایی که برایش دیده شده:

```bash
curl -s "$PANEL/api/user/sample_user/usage" -H "Authorization: Bearer $REBECCA_API_KEY"
curl -s "$PANEL/api/user/sample_user/ips" -H "Authorization: Bearer $REBECCA_API_KEY"
```

یک صفحه از کاربران یک سرویس (`offset` و `limit` فهرست را صفحه‌بندی می‌کنند):

```bash
curl -s "$PANEL/api/users?service_id=1&offset=0&limit=50" -H "Authorization: Bearer $REBECCA_API_KEY"
```

بار و منابع سرور:

```bash
curl -s "$PANEL/api/system" -H "Authorization: Bearer $REBECCA_API_KEY"
```

## ساخت و تمدید

ساخت کاربر. `data_limit` بر حسب بایت است (پایین ۱۰ گیگابایت) و `expire` زمان یونیکس است؛ برای نامحدود هر کدام را حذف کنید:

```bash
curl -s -X POST "$PANEL/api/user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"username": "sample_user", "service_id": 1, "data_limit": 10737418240, "expire": 1893456000}'
```

تمدید: سقف یا انقضا را عوض کنید؛ لینک فعلی همچنان کار می‌کند.

```bash
curl -s -X PUT "$PANEL/api/users/by-id/42" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data_limit": 21474836480, "expire": 1896134400}'
```

غیرفعال یا فعال‌کردن کاربر با وضعیت:

```bash
curl -s -X PUT "$PANEL/api/users/by-id/42" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"status": "disabled"}'
```

کاربر **Limited** با اضافه‌شدن حجم یا ریست مصرف دوباره وصل می‌شود و کاربر **Expired** با اضافه‌شدن زمان؛ عوض‌کردن تنهای وضعیت هیچ‌کدام را درست نمی‌کند.

## ریست و revoke

مصرف‌شدهٔ کاربر را صفر کنید:

```bash
curl -s -X POST "$PANEL/api/user/sample_user/reset" -H "Authorization: Bearer $REBECCA_API_KEY"
```

اشتراک را revoke کنید تا لینک قدیمی از کار بیفتد و لینک تازه صادر شود:

```bash
curl -s -X POST "$PANEL/api/user/sample_user/revoke_sub" -H "Authorization: Bearer $REBECCA_API_KEY"
```

هر دو مجوز کاربریِ مربوط (`reset_usage`، `revoke`) را لازم دارند.

## عملیات گروهی

`POST /api/users/actions` یک عمل را روی چند کاربر اعمال می‌کند. کاربران را با `usernames`، `user_ids`، `service_id` یا شرط‌هایی مثل `last_online_days` انتخاب کنید.

انقضای دو کاربر را ۳۰ روز تمدید کنید:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "extend_expire", "days": 30, "usernames": ["user_a", "user_b"]}'
```

۵ گیگابایت به همهٔ کاربران یک سرویس اضافه کنید:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "increase_traffic", "gigabytes": 5, "service_id": 1}'
```

قبل از عمل مخرب اول با dry run بشمارید:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "cleanup_status", "days": 60, "statuses": ["expired", "limited"], "dry_run": true}'
```

قاعده‌هایی که باید بدانید:

- `days` بین ۱ تا ۳۶۵۰۰، `factor` بیشتر از ۰ تا ۱۰۰۰ و `gigabytes` بیشتر از ۰ تا ۱٬۰۰۰٬۰۰۰ مجاز است. مقدار بزرگ‌تر با `400` رد می‌شود.
- `delete_users` و `cleanup_status` مجوز **Delete** کاربر می‌خواهند و حذفی که بیش از ۵۰۰ کاربر را بگیرد رد می‌شود؛ شرط‌ها را محدودتر کنید.
- بقیهٔ عمل‌ها مجوز **Advanced actions** می‌خواهند. فعال‌کردن، غیرفعال‌کردن و عمل‌های گروه و تگ حتی وقتی سقف حجمِ ساخته‌شدهٔ ادمین پر شده مجازند؛ بقیه نه.

## مدیریت خطا

خطاها JSON با یک فیلد `detail` هستند. روی وضعیت HTTP شاخه بزنید، نه روی متن:

```bash
status=$(curl -s -o response.json -w "%{http_code}" "$PANEL/api/user/sample_user" \
  -H "Authorization: Bearer $REBECCA_API_KEY")
if [ "$status" != "200" ]; then
  echo "Request failed with $status"; cat response.json
fi
```

روی `429`، `502` و `503` به‌جای تلاش مجدد پشت‌سرهم کمی صبر کنید و فهرست‌های بزرگ را صفحه‌بندی کنید. جدول کامل وضعیت‌ها در [مستندات API](../api-docs/#خطاها-و-کدهای-وضعیت) است.

## چک‌لیست ایمنی

- برای هر اسکریپت یک کلید، با کوتاه‌ترین عمری که کار می‌کند.
- نوشتن‌ها را اول روی کاربر یا سرویس آزمایشی امتحان کنید.
- قبل از حذف یا پاکسازی گروهی از `dry_run` استفاده کنید.
- کلید را فقط در هدر `Authorization` و روی HTTPS بفرستید، هرگز در URL.
