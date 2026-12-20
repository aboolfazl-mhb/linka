<div align="center">
  <img src="docs/linka.svg" alt="LINKA Logo" width="92" />
  <h1>LINKA — OPSEC-First VPN, Multi-Hop Chain → Tor &amp; Network Control Suite</h1>
  <p>
    <strong>پلتفرم جامع مدیریت VPN چندمرحله‌ای، تور (Tor)، اکسس سرور (OpenVPN / WireGuard)، گراف زنده شبکه و میزبانی داخلی</strong>
  </p>
  <p>
    <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
    <img src="https://img.shields.io/badge/Engine-sing--box-10B981?style=for-the-badge" alt="sing-box" />
    <img src="https://img.shields.io/badge/Anonymity-Multi--Hop_VPN_→_Tor-7D4698?style=for-the-badge&logo=torproject&logoColor=white" alt="Tor" />
    <img src="https://img.shields.io/badge/OPSEC-Zero_CDN_%7C_TLS_%7C_2FA-0EA5E9?style=for-the-badge" alt="OPSEC" />
    <img src="https://img.shields.io/badge/UI-Embedded_SPA_%2B_TUI-6366F1?style=for-the-badge" alt="UI" />
  </p>
</div>

---

## ✨ معرفی پروژه (Overview)

**LINKA** یک ابزار تک‌باینری و فوق‌سریع به زبان **Go** است که بر پایه موتور **`sing-box`**، **Tor**، **OpenVPN** و **WireGuard** ساخته شده است. این سیستم هم دارای **رابط کاربری تحت وب مدرن (Embedded SPA با TLS و 2FA)** و هم **رابط ترمینال (TUI)** است و تمام نیازهای یک سرور ناشناس، ضدسانسور و مدیریتی را در یک محیط یکپارچه بدون هیچ وابستگی خارجی (Zero-CDN) فراهم می‌کند.

### 🗺️ معماری جریان ترافیک (Architecture)

```mermaid
flowchart LR
  U["👤 Access Users<br/>OpenVPN TCP / WireGuard"] --> A["🛡 Access Server<br/>Per-User Exit & Limits"]
  A --> C["⚙️ LINKA Core<br/>sing-box + Real Telemetry"]
  C --> H1["🔗 Hop 1 (VLESS)<br/>Country A"]
  H1 --> H2["🔗 Hop 2 (Trojan/SS)<br/>Country B"]
  H2 --> H3["🔗 Hop 3 (VLESS)<br/>Country C"]
  H3 --> T["🧅 Tor Network (3-Hop)<br/>Auto-Rotating Exit IP"]
  T --> I["🌐 Public Internet<br/>Verified Tor Exit Node"]
```

---

## 🚀 قابلیت‌های کلیدی (Key Features)

### 🔗 ۱. استودیو زنجیره اتصال چندمرحله‌ای (`Multi-Hop VPN Chain → Tor`)
- **زنجیره‌سازی ۲ تا ۵ سرور VPN پشت سر هم** با مکانیزم بومی `detour` در `sing-box` و اعتبارسنجی خودکار با `sing-box check`.
- **⚡ ساخت خودکار چندکشوری (`Auto-Build`)**: تست پینگ موازی تمام سرورهای رمزنگاری‌شده (`VLESS / VMess / Trojan / Shadowsocks`) و انتخاب خودکار سریع‌ترین سرورها از کشورهای مجزا برای حداکثر امتیاز **OPSEC (100/100)**.
- **🛡️ جایگزینی خودکار Hop خراب (`Auto-Failover Watchdog`)**: پایش مداوم زنجیره فعال در پس‌زمینه و جایگزینی آنی هر Hop قطع‌شده با **کمترین پینگ فعال** بدون شکستن زنجیره یا قطع کردن Tor.
- **تست سلامت واقعی هر Hop**: بررسی هم‌زمان پینگ TCP تک‌تک Hopها + تأیید IP خروجی نهایی و وضعیت Tor (`IsTor`).
- **اختصاص مستقیم زنجیره به کاربران Access Server**: هر کلاینت OpenVPN یا WireGuard می‌تواند مستقیماً به یک زنجیره اختصاصی `VPN` یا `Multi-Hop VPN → Tor` متصل شود.

### 🧅 ۲. موتور مدیریت‌شده Tor و تغییر خودکار دوره‌ای IP
- **حالت ضدسانسور `VPN → Tor` (Onion-over-VPN)**: مخفی‌سازی کامل استفاده از Tor از دید ISP + خروج نهایی از شبکه ۳-مرحله‌ای Tor.
- **↻ تغییر خودکار دوره‌ای IP تور (`Scheduled Auto-Rotation`)**: چرخش خودکار مدار (`SIGNAL NEWNYM`) در بازه‌های قابل تنظیم (**۳۰ ثانیه تا ۱ ساعت**) با شمارش معکوس زنده در داشبورد و صفحه Tor.
- **کنترل کشور خروجی Tor** (`{ch}`, `{is}`, `{nl}`, ...) و **انتشار سایت‌های داخلی روی `.onion` (v3 Hidden Services)** تنها با یک کلیک.
- **انتخاب سریع مسیر خروج با یک کلیک** در داشبورد: `Direct` | `VPN` | `Tor` | `VPN → Tor`.

### 🌐 ۳. گراف زنده و تعاملی شبکه (`Interactive Live Flow Topology`)
- نمایش تمام لایه‌های شبکه به‌صورت زنده: **کاربران آنلاین (`👤`) ← Access Servers ← LINKA Core ← Hopهای زنجیره VPN ← شبکه Tor ← اینترنت**.
- **فیلتر پیشرفته بر اساس کاربر خاص** (نمایش اختصاصی مسیر کامل یک کاربر)، **تب آنلاین‌ها (`🟢`)** و **تب کاربران دارای ترافیک فعال (`⚡`)**.
- نمایش سرعت واقعی لحظه‌ای (`↓ / ↑ B/s`)، IP واقعی کلاینت (`Endpoint`)، مصرف روزانه و کل، با امکان جابه‌جایی گره‌ها (Drag & Drop) و زوم.

### 🛡️ ۴. Access Server حرفه‌ای (OpenVPN TCP و WireGuard)
- ساخت و مدیریت هم‌زمان چندین سرور **OpenVPN TCP** و **WireGuard**.
- صدور آنی فایل پیکربندی کامل (`.ovpn` با PKI واقعی / `.conf`) و **QR Code** مستقیم در پنل وب.
- تعیین خروجی اختصاصی برای هر کاربر (**زنجیره Multi-Hop VPN → Tor**، Tor، سرور VPN خاص، مستقیم یا فقط LAN)، محدودیت ترافیک و دسترسی شبکه داخلی.

### ⚡ ۵. پینگ خودکار سرورها، Split-Tunneling و تله‌متری ۱۰۰٪ واقعی
- **پینگ خودکار پس‌زمینه (`Auto-Ping`)**: بررسی خودکار پینگ TCP همه سرورها هر ۶۰ ثانیه و بروزرسانی زنده جدول.
- **Split-Tunneling هوشمند**: مدیریت قوانین دامنه، IP/CIDR، مسدودسازی تبلیغات (Ad-Block) و عبور مستقیم دامنه‌های دلخواه.
- **تله‌متری واقعی کرنل**: خواندن مستقیم از `/proc/net/dev` و Clash API بدون هیچ دیتای ساختگی + داشبورد مصرف برنامه‌ها (`Per-App Insights`).

### 🖥️ ۶. پنل میزبانی داخلی شبیه cPanel (۸ تب کامل)
- راه‌اندازی خودکار وب‌سایت استاتیک یا **Reverse Proxy + HTTPS خودکار** روی هر IP سرور یا VIP شبکه VPN.
- **File Manager Pro** (ویرایشگر کد، آپلود، Zip Deploy، مدیریت دسترسی `chmod`)، **Path Routes**، **Backups (`.zip`)**، **Cron Jobs**، مدیریت امن **`.env` Secrets (0600)** و **لاگ زنده با Ban آنی IP**.

### 🐳 ۷. ماژول‌های زیرساخت و امنیت OPSEC
| ماژول | قابلیت‌ها |
| :--- | :--- |
| **🔐 امنیت پنل و OPSEC** | رمزنگاری **ECDSA P-256 TLS**، **احراز هویت دو مرحله‌ای (2FA TOTP)**، **API Keys** (Read-Only / Admin)، محافظت CSRF، **Zero-CDN CSP**، **Audit Log** و دکمه **قطع اضطراری (Panic)** |
| **🔥 Kill Switch & Firewall** | قوانین `nftables` برای جلوگیری از نشت DNS / IPv6 / WebRTC / QUIC + نمایش پورت‌های باز و Ban آنی IP |
| **🐳 Docker Studio** | مدیریت کانتینرها، لاگ زنده، شبکه‌ها و انتشار یک‌کلیکی پورت کانتینر در cPanel Reverse Proxy |
| **🧭 Internal DNS Sinkhole** | سرور DNS داخلی واقعی (RFC 1035) با مسدودسازی تبلیغات/ردیاب‌ها و دامنه‌سازی خودکار `*.lan` |
| **📈 Uptime Monitor & Alerts** | پایشگر سلامت سرویس‌ها (HTTP/TCP) با تاریخچه زنده و ارسال هشدار آنی به **Telegram / Webhook** |

---

## ⚡ نصب و راه‌اندازی سریع (Quick Start)

### نصب تک‌خطی خودکار (Ubuntu / Debian)
```bash
curl -fsSL https://raw.githubusercontent.com/aboolfazl-mhb/linka/main/scripts/install.sh | sudo bash
```

### نصب دستی از سورس (Ubuntu / Debian)
```bash
sudo apt update && sudo apt install -y golang-go tor openvpn wireguard-tools qrencode nftables curl
```

### کامپایل و اجرا
```bash
git clone https://github.com/aboolfazl-mhb/linka.git
cd linka
make build          # یا: go build -o linka ./cmd/linka
sudo make install   # نصب در /usr/local/bin/linka
```

### 📂 ساختار پوشه‌های پروژه (Project Structure)
```text
linka/
├── cmd/linka/        # سورس اصلی برنامه (VPN, Multi-Hop Chain, Tor, Access Server, Web API & Embedded UI)
├── internal/mesh/    # ماژول شبکه WireGuard Mesh
├── theme/            # تم و استایل رابط ترمینال (TUI)
├── configs/          # فایل‌های نمونه کانفیگ و قوانین udev/TUN
├── scripts/lab/      # اسکریپت‌های تست و آزمایشگاه شبکه
├── docs/             # مستندات تکمیلی و لوگو
├── Makefile          # دستورات سریع build / test / vet / install
├── go.mod & go.sum   # وابستگی‌های Go
└── README.md
```

### راه‌اندازی پنل وب به‌عنوان سرویس (HTTPS خودکار)
```bash
# نصب و اجرای سرویس پنل وب روی پورت 8787 با گواهی TLS خودکار
linka web install-service --addr 0.0.0.0:8787 --tls

# یا اجرای مستقیم
linka web serve --addr 0.0.0.0:8787 --tls

# تغییر نام کاربری و رمز عبور پنل
linka web set-password admin StrongPasswordHere
```

سپس در مرورگر وارد آدرس زیر شوید:
```text
https://<SERVER-IP>:8787
```

---

## 🧪 اجرای تست‌ها (Testing)

```bash
go vet ./...
go test -v -count=1 ./...
```

---

## 🔒 نکات امنیتی (OPSEC Best Practices)
- تمام فایل‌های پیکربندی حساس (`torrc`, `chains.json`, `web-auth.json`, کلیدهای TLS) با سطح دسترسی **`0600`** ذخیره می‌شوند.
- رابط کاربری کاملاً داخل باینری Embed شده و با سیاست `Content-Security-Policy: default-src 'self'` هیچ درخواستی به CDN یا سرورهای خارجی ارسال نمی‌کند.
- پس از اولین ورود به پنل وب، توصیه می‌شود **2FA (TOTP)** را از بخش **تنظیمات** فعال کنید.

---

<div align="center">
  <sub>Built with Go · sing-box · Tor · OpenVPN · WireGuard</sub>
</div>
