# 🛡️ MYM-PC | ADB Adware & Virus Remover v1.3 (Windows Portable)

**MYM-PC** ဖုန်းဆိုင်အတွက် ထုတ်လုပ်ထားသော Android ကြော်ငြာ (Ads / Virus) ရှာဖွေဖျက်ဆီးရေး နှင့် **ADB Basic & Device Info (`getprop`)** Portable Windows Software ဖြစ်ပါသည်။

---

## 📥 Direct Download (Windows 64-bit — v1.3.0)

👉 **[MYM-PC-ADB-Adware-Remover-v1.3-Windows.zip ကို တိုက်ရိုက် Download ဆွဲရန်](https://github.com/chit785786689-pixel/adb-adware-remover/raw/v1.3.0/releases/MYM-PC-ADB-Adware-Remover-v1.3-Windows.zip)**

1. Zip ဖိုင်ကို Download ဆွဲဖြည်ပြီး **`MYM-PC-ADB-Adware-Remover.exe`** ကို Double-Click နှိပ်ဖွင့်ပါ။
2. PC တွင် `adb.exe` မရှိသေးပါက Software ထဲရှိ **Google ADB Auto-Download** ခလုတ်ကို နှိပ်၍ အလိုအလျောက် ဒေါင်းလုဒ်ဆွဲနိုင်ပါသည်။

---

## ✨ Features (v1.3.0)

- **📱 ADB Basic & Full Device Info (`getprop`):**
  - 1-Click **`adb start-server`**, **`adb kill-server`**, **`adb devices`**, **`adb reboot`**, **`Reboot Recovery`**, and **`Reboot Bootloader`**.
  - Instant **`adb shell getprop`** dashboard: **Model / Brand / Market Name**, **Android Version / SDK / Security Patch**, **OS Version** (HyperOS / MIUI / One UI / ColorOS / FuntouchOS / EMUI / HiOS), **Chipset / SoC / CPU ABI**, **`sys.boot_completed`**, **Battery**, **Root**, and **Bootloader Lock State** — plus **1-Click Copy** and a **searchable raw `getprop` explorer**!
- **🖼️ Real APK Icons Everywhere:** Pure-Go binary `AndroidManifest.xml` + `resources.arsc` + ZIP icon extractor displays real app icons in all tabs and highlights hidden adware with `NO ICON`.
- **🔐 Root Full Account Data Backup & Restore:** Auto-detects Root (`su` / `uid=0`), backs up `/data/user/0/<pkg>` (`data.tar.gz`) + APKs, and restores with UID `chown` + SELinux `restorecon`.
- **❄️ Safe Freeze Workflow (Non-Root):** 1-Click `Disable` / `Enable` to test suspicious apps without losing customer logins.
- **🧹 1-Click Auto Clean Known Adware, 📶 Wireless ADB (Wi-Fi), 📚 Brand Guides (Safe Mode), 🎯 Live Ad Detector & Rescue Terminal.**

---

## 🔧 Build from Source

```bash
./build.sh
```
