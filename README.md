# 🛡️ MYM-PC | ADB Adware & Virus Remover v1.1 (Windows Portable)

**MYM-PC** ဖုန်းဆိုင်အတွက် ထုတ်လုပ်ထားသော Android ကြော်ငြာ (Ads / Virus) များကို **USB / Wi-Fi ADB** ဖြင့် Windows PC မှ ချက်ချင်းရှာဖွေဖျက်ဆီးနိုင်သည့် Portable Software ဖြစ်ပါသည်။

A lightweight, single-executable Windows service toolkit (Burmese + English UI) for **MYM-PC** to detect, back up, neutralize, and remove stubborn Android pop-up adware and viruses over USB or Wireless ADB.

---

## 📥 Direct Download (Windows 64-bit — v1.1.0)

👉 **[MYM-PC-ADB-Adware-Remover-v1.1-Windows.zip ကို တိုက်ရိုက် Download ဆွဲရန်](https://github.com/chit785786689-pixel/adb-adware-remover/raw/v1.1.0/releases/MYM-PC-ADB-Adware-Remover-v1.1-Windows.zip)**

1. Zip ဖိုင်ကို Download ဆွဲဖြည်ပြီး **`MYM-PC-ADB-Adware-Remover.exe`** ကို Double-Click နှိပ်ဖွင့်ပါ။
2. PC တွင် `adb.exe` မရှိသေးပါက Software ထဲရှိ **Google ADB Auto-Download** ခလုတ်ကို နှိပ်၍ အလိုအလျောက် ဒေါင်းလုဒ်ဆွဲနိုင်ပါသည်။

---

## ✨ Features (v1.1.0)

- **🏪 MYM-PC Shop Branding:** Dedicated header badge, icon, and portable backup folder (`MYM-PC-Backups`).
- **🧹 1-Click Auto Clean Known Adware:** Curated signature database of common fake cleaners, RAM boosters, pop-up keyboards, and hidden overlay adware with a reviewable 1-click Auto Clean modal.
- **💾 APK Backup & Restore:** Pull and back up single or split APKs before uninstalling (with an optional Auto-Backup toggle) and reinstall them in 1 click if needed.
- **📶 Wireless ADB (Wi-Fi):** Supports Android 11+ Wireless Debugging (`adb pair` + `adb connect`), direct Wi-Fi connect, and 1-click USB-to-Wi-Fi (`adb tcpip 5555` + auto Wi-Fi IP detection) for phones with broken/loose USB ports.
- **📚 Brand-by-Brand Safe Mode & ADB Guides:** Built-in Burmese cheat sheet for **Samsung, Xiaomi/Redmi/Poco, Oppo/Realme/OnePlus, Vivo/iQOO, Tecno/Infinix/Itel, and Huawei/Honor** (including MIUI Security Settings, ColorOS Disable Permission Monitoring, and EMUI Charge-Only ADB tips).
- **🎯 Live Ad Detector:** Captures the active foreground & overlay (`TYPE_APPLICATION_OVERLAY`) package popping up on screen and nukes it in 1 click.
- **⚡ Quick Remove & One-Click Nuke:** Revokes Overlay → strips Accessibility/Device Admin → Force Stops → Clears Data → Uninstalls automatically.
- **🚑 Rescue Shortcuts & ADB Terminal:** Open Settings / App Manager / Overlay / Accessibility directly, clear Accessibility hijacks, reboot to Safe Mode, or run custom ADB commands.

---

## 🔧 Build from Source

Requires Go 1.24+ (zero external dependencies):

```bash
./build.sh
```
