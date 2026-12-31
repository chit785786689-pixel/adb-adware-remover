# 🛡️ MYM-PC | ADB Adware & Virus Remover v1.2 (Windows Portable)

**MYM-PC** ဖုန်းဆိုင်အတွက် ထုတ်လုပ်ထားသော Android ကြော်ငြာ (Ads / Virus) များကို **USB / Wi-Fi ADB** ဖြင့် Windows PC မှ ချက်ချင်းရှာဖွေဖျက်ဆီးနိုင်သည့် Portable Software ဖြစ်ပါသည်။

A lightweight, single-executable Windows service toolkit (Burmese + English UI) for **MYM-PC** to detect, inspect with real APK icons, back up (including Root account data), neutralize, and remove stubborn Android pop-up adware and viruses over USB or Wireless ADB.

---

## 📥 Direct Download (Windows 64-bit — v1.2.0)

👉 **[MYM-PC-ADB-Adware-Remover-v1.2-Windows.zip ကို တိုက်ရိုက် Download ဆွဲရန်](https://github.com/chit785786689-pixel/adb-adware-remover/raw/v1.2.0/releases/MYM-PC-ADB-Adware-Remover-v1.2-Windows.zip)**

1. Zip ဖိုင်ကို Download ဆွဲဖြည်ပြီး **`MYM-PC-ADB-Adware-Remover.exe`** ကို Double-Click နှိပ်ဖွင့်ပါ။
2. PC တွင် `adb.exe` မရှိသေးပါက Software ထဲရှိ **Google ADB Auto-Download** ခလုတ်ကို နှိပ်၍ အလိုအလျောက် ဒေါင်းလုဒ်ဆွဲနိုင်ပါသည်။

---

## ✨ Features (v1.2.0)

- **🖼️ Real APK Icons Everywhere:** Pure-Go binary `AndroidManifest.xml` + `resources.arsc` + ZIP icon extractor (zero external tools needed) displays real app icons in the App Scanner, Live Ad Detector, Auto Clean modal, Package Inspector, and APK Backups tab — with red `NO ICON` badges highlighting hidden adware.
- **🔐 Root Full Account Data Backup & Restore:** Automatically detects rooted devices (`su` / `uid=0`), backs up `/data/user/0/<pkg>` (`data.tar.gz`) alongside single/split APKs, and restores both APK + Account Login Data with automatic UID `chown` and SELinux `restorecon`.
- **❄️ Safe Freeze Workflow (Non-Root):** Clear guidance and 1-click `Disable` / `Enable` to freeze suspicious apps without losing customer account logins on non-rooted phones.
- **🏪 MYM-PC Shop Branding:** Dedicated header badge, icon, and portable backup folder (`MYM-PC-Backups`).
- **🧹 1-Click Auto Clean Known Adware:** Curated signature database of fake cleaners, boosters, pop-up keyboards, and hidden overlay adware.
- **📶 Wireless ADB (Wi-Fi):** Android 11+ Wireless Pairing (`adb pair` + `adb connect`) and 1-click USB-to-Wi-Fi (`adb tcpip 5555`).
- **📚 Brand-by-Brand Safe Mode & ADB Guides:** Built-in Burmese cheat sheet for Samsung, Xiaomi/Redmi/Poco, Oppo/Realme/OnePlus, Vivo/iQOO, Tecno/Infinix/Itel, and Huawei/Honor.
- **🎯 Live Ad Detector, Quick Remove, One-Click Nuke, Rescue Shortcuts & ADB Terminal.**

---

## 🔧 Build from Source

Requires Go 1.24+ (zero external dependencies):

```bash
./build.sh
```
