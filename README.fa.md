# ClubWizard

[English](README.md) · **فارسی**

ClubWizard هسته‌ی Firefox VPN است که اپ اندروید 8 VPN از آن استفاده می‌کند. با Firefox Accounts وارد می‌شود، چند حساب را نگه می‌دارد و هنگام تمام شدن حجم، خودکار به حساب بعدی می‌رود، و یک پراکسی محلی SOCKS5 / HTTP ارائه می‌دهد. اپ آن را به‌صورت پردازش فرزند (`libfxcore.so`) اجرا می‌کند. همین اجراکننده‌ی بدون رابط برای لینوکس، ویندوز و macOS هم ساخته می‌شود.

> **غیررسمی.** این پروژه را Mozilla نساخته، تأیید نکرده و پشتیبانی نمی‌کند و هیچ وابستگی‌ای به آن ندارد. Firefox و Mozilla علامت تجاری Mozilla Foundation هستند. فقط از حساب‌هایی استفاده کنید که مجاز به استفاده از آن‌ها هستید و شرایط سرویس Mozilla را رعایت کنید.

## قابلیت‌ها

- SOCKS5 (با CONNECT و UDP ASSOCIATE) و پراکسی HTTP روی یک پورت محلی.
- چند حساب Firefox؛ در آستانه‌ی مصرف (پیش‌فرض ۹۵٪) حساب بعدی جایگزین می‌شود.
- ارتباط بالادستی با HTTP/2 (پیش‌فرض)، HTTP/3 یا HTTP/1، با امکان پراکسی SOCKS5 بالادستی (موتور WARP).
- انتخاب مکان: پیشنهادی، `fastest` (سریع‌ترین بر اساس تأخیر اندازه‌گیری‌شده) یا کد کشور.
- مسیریابی مستقیم سایت‌های یک منطقه، تنظیمات DNS، و خواب رفتن در زمان بی‌استفاده بودن.
- API محلی خصوصی و داشبورد وب برای حساب‌ها، تنظیمات، لاگ‌ها و تست‌ها.

## ساختار ریپو

```
cmd/fxcore/    اجراکننده‌ی بدون رابط (libfxcore.so برای اندروید؛ fxcore برای لینوکس، ویندوز و macOS)
internal/      هسته: حساب‌ها، ورود، پراکسی، مسیریابی، سرویس و API محلی آن
mobile/        نقاط ورود برای قرار گرفتن در پردازش اندروید
tools/sign/    ابزار امضا برای بررسی به‌روزرسانی
doc/           راهنمای توسعه‌دهنده و اپراتور (از doc/README.md شروع کنید)
```

## بیلد

نیاز به Go نسخه‌ی 1.27.2 یا بالاتر (به `go.mod` نگاه کنید).

```
go vet ./... && go test ./...

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags "-s -w -buildid= -X github.com/clubapp8/ClubWizard/internal/version.Current=1.0.22" \
  -o libfxcore.so ./cmd/fxcore
```

برای ABIهای دیگر اندروید از `GOARCH=arm GOARM=7` یا `GOARCH=amd64` استفاده کنید.

برای رایانه، `GOOS` را `linux`، `windows` یا `darwin` و `GOARCH` را `amd64` یا `arm64` بگذارید و خروجی را `fxcore` (در ویندوز `fxcore.exe`) نام‌گذاری کنید. مثال:

```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -buildid=" -o fxcore.exe ./cmd/fxcore
```

برای امتحان سریع روی رایانه: `go run ./cmd/fxcore -data-dir ./dev-data`

workflow پروژه‌ی 8 VPN هسته را از سورس همین ریپو (شاخه‌ی `main`) و بدون release می‌سازد. با push یک تگ `v1.x.y`، فایل `.github/workflows/release.yml` هم اجرا می‌شود و سه باینری اندروید و شش باینری دسکتاپ (لینوکس، ویندوز و macOS، هر کدام amd64 و arm64) را همراه با `SHA256SUMS.txt` منتشر می‌کند؛ این بخش اختیاری است و فقط برای استفاده‌ی مستقل است.

## خط فرمان

```
libfxcore.so -data-dir DIR [-listen 127.0.0.1:1819] [-country ""|fastest|CC] [-transport h2|h3|h1]
             [-ip-version auto|dual|ipv6_first|ipv4|ipv6] [-upstream HOST:PORT] [-off]
             [-verbose] [-log-format text|json]
```

`-data-dir` الزامی است. `-off` پراکسی را خاموش شروع می‌کند (فقط حساب‌ها و مکان‌ها). وقتی API آماده شد، هسته در خروجی استاندارد `FXCORE_READY <host:port>` را چاپ می‌کند، لاگ را در خطای استاندارد می‌نویسد، و با SIGTERM یا بسته شدن ورودی استاندارد متوقف می‌شود.

## API محلی

API روی یک آدرس loopback گوش می‌دهد که با `FXCORE_READY` اعلام می‌شود. هر درخواست باید توکن فایل `<data-dir>/local-api.token` را در هدر `X-Local-Token` داشته باشد. مسیرهای اصلی (فهرست کامل: [doc/DASHBOARD.md](doc/DASHBOARD.md)):

| مسیر | کاربرد |
| --- | --- |
| `GET /api/status` | وضعیت موتور، حساب فعال، خروجی، مصرف و `failover` |
| `GET /api/health` | `{ok, phase, code, proxy_listening, active_account, accounts_usable, version}`؛ با `?ready=1` تا وقتی پراکسی سرویس نمی‌دهد، کد HTTP برابر 503 است |
| `POST /api/power` | روشن یا خاموش کردن پراکسی |
| `GET /api/accounts`، `POST /api/signin` | حساب‌ها و ورود |
| `GET/PUT /api/settings`، `POST /api/location` | تنظیمات و مکان |
| `GET /api/logs`، `GET /api/connections` | لاگ‌ها و اتصال‌ها |

فیلد `failover` در `/api/status` آستانه‌ی تعویض، تعداد حساب‌های قابل‌استفاده، مصرف حساب فعال، درصد باقی‌مانده تا تعویض و حساب بعدی را نشان می‌دهد. جزئیات: [doc/API-ADDITIONS.md](doc/API-ADDITIONS.md).

## مستندات

فهرست مستندات: [doc/README.md](doc/README.md). روش گرفتن تغییرات پروژه‌ی پایه: [doc/SYNC-UPSTREAM.md](doc/SYNC-UPSTREAM.md). (مستندات داخل `doc/` انگلیسی هستند.)

## مجوز

GPL-3.0، فایل [LICENSE](LICENSE). بخش‌هایی از این برنامه از یک پروژه‌ی قدیمی‌تر با مجوز GPL-3.0 گرفته شده است؛ [NOTICE](NOTICE) و [UPSTREAM.md](UPSTREAM.md) را ببینید.
