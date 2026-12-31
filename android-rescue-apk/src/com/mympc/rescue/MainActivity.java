package com.mympc.rescue;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.provider.Settings;
import android.text.TextUtils;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.Window;
import android.widget.Button;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.Comparator;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/**
 * MYM-PC Rescue & Adware Cleaner (v1.0.0)
 * Defensive Android utility for phone repair shops:
 * 1) 1-tap direct launchers into Developer Options, About Phone, Accessibility,
 *    Device Admin, Overlay Permissions, and App Manager.
 * 2) Offline on-phone Adware / Hidden-Icon / Overlay app scanner with 1-tap
 *    official Android Uninstall & App Info actions.
 */
public class MainActivity extends Activity {

    private static final int COLOR_BG = Color.parseColor("#0A0F1E");
    private static final int COLOR_CARD = Color.parseColor("#121A2D");
    private static final int COLOR_CARD2 = Color.parseColor("#18233B");
    private static final int COLOR_BORDER = Color.parseColor("#253454");
    private static final int COLOR_TEXT = Color.parseColor("#E7EEF8");
    private static final int COLOR_MUTED = Color.parseColor("#8FA2C2");
    private static final int COLOR_PRIMARY = Color.parseColor("#3B82F6");
    private static final int COLOR_DANGER = Color.parseColor("#EF4444");
    private static final int COLOR_WARN = Color.parseColor("#F59E0B");
    private static final int COLOR_OK = Color.parseColor("#10B981");
    private static final int COLOR_CYAN = Color.parseColor("#06B6D4");

    private static final String[] KNOWN_ADWARE_PREFIXES = new String[] {
            "com.cleanmaster.", "com.cmcm.", "com.ksmobile.", "com.ijinshan.",
            "com.dianxinos.", "com.duapps.", "com.apusapps.", "com.qihoo.security",
            "com.qihoo.cleandroid", "com.360.mobilesafe", "com.noxgroup.app.cleaner",
            "com.noxgroup.app.security", "com.one.security", "com.keepclean.",
            "com.fancyclean.", "com.fancybattery.", "com.fancysecurity.",
            "com.fancylock.", "com.lionmobi.", "com.hawk.security", "com.hi.security",
            "com.ace.cleaner", "com.mobo.clean", "com.ludashi.", "com.super.cleaner",
            "com.phone.booster", "com.fast.cleaner", "com.ultra.cleaner",
            "com.max.cleaner", "com.smart.cleaner", "com.junk.cleaner",
            "com.ram.booster", "com.speed.booster", "com.turbo.cleaner",
            "com.space.cleaner", "com.power.clean", "com.rocket.cleaner",
            "com.cooler.master", "com.cpu.cooler", "com.battery.doctor",
            "com.virus.cleaner", "com.antivirus.clean", "com.all.in.one.toolbox",
            "com.cootek.smartinputv5", "com.touchpal.", "com.jb.emoji",
            "com.ikeyboard.", "com.gomo.", "com.jiubang.", "com.gau.go.launcherex",
            "com.amber.weather", "com.amberweather.", "com.hi.app.launcher",
            "com.cool.launcher", "com.flashlight.bright", "com.super.flashlight",
            "com.caller.screen.color", "com.hd.wallpaper.live", "com.ad.push",
            "com.pop.ads", "com.fullscreen.ad", "com.fotoable."
    };

    private static final String[] SUSPICIOUS_KEYWORDS = new String[] {
            "cleaner", "booster", "junk", "ramboost", "cpucool", "flashlight",
            "torch", "antivirus", "applock", "adpush", "popad", "fullscreenad",
            "superclean", "maxclean", "phoneclean", "smartclean", "colorcall",
            "ringtone", "wallpaper", "wifimaster", "pedometer"
    };

    private static final Set<String> TRUSTED_INSTALLERS = new HashSet<>(Arrays.asList(
            "com.android.vending",
            "com.sec.android.app.samsungapps",
            "com.xiaomi.mipicks",
            "com.huawei.appmarket",
            "com.heytap.market",
            "com.oppo.market",
            "com.vivo.appstore",
            "com.bbk.appstore"
    ));

    private TextView statusDevView;
    private TextView statusAdbView;
    private TextView statusAccView;
    private TextView scanSummaryView;
    private Button btnFilterSus;
    private Button btnFilterAll;
    private LinearLayout appsListContainer;

    private final List<ScannedApp> allApps = new ArrayList<>();
    private boolean showOnlySuspicious = true;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());

    private static class ScannedApp {
        String packageName;
        String appName;
        Drawable icon;
        String installer;
        boolean isKnownAdware;
        boolean isHiddenIcon;
        boolean hasOverlayPerm;
        boolean hasAccessibility;
        boolean isSideloaded;
        int riskScore;
        List<String> reasons = new ArrayList<>();
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        requestWindowFeature(Window.FEATURE_NO_TITLE);
        if (Build.VERSION.SDK_INT >= 21) {
            getWindow().setStatusBarColor(COLOR_BG);
            getWindow().setNavigationBarColor(COLOR_BG);
        }
        setContentView(buildRootUI());
    }

    @Override
    protected void onResume() {
        super.onResume();
        refreshSystemStatus();
        scanInstalledAppsAsync();
    }

    private int dp(int v) {
        return (int) TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics());
    }

    private GradientDrawable roundedBox(int bgColor, int strokeColor, int radiusDp) {
        GradientDrawable d = new GradientDrawable();
        d.setColor(bgColor);
        d.setCornerRadius(dp(radiusDp));
        if (strokeColor != 0) {
            d.setStroke(dp(1), strokeColor);
        }
        return d;
    }

    private View buildRootUI() {
        ScrollView scroll = new ScrollView(this);
        scroll.setBackgroundColor(COLOR_BG);
        scroll.setFillViewport(true);

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setPadding(dp(14), dp(14), dp(14), dp(28));
        scroll.addView(root);

        // --- HEADER ---
        LinearLayout header = new LinearLayout(this);
        header.setOrientation(LinearLayout.VERTICAL);
        header.setBackground(roundedBox(COLOR_CARD, COLOR_BORDER, 14));
        header.setPadding(dp(14), dp(14), dp(14), dp(14));

        LinearLayout titleRow = new LinearLayout(this);
        titleRow.setOrientation(LinearLayout.HORIZONTAL);
        titleRow.setGravity(Gravity.CENTER_VERTICAL);

        TextView badge = new TextView(this);
        badge.setText("MYM-PC");
        badge.setTextColor(Color.WHITE);
        badge.setTypeface(null, Typeface.BOLD);
        badge.setTextSize(12);
        badge.setBackground(roundedBox(COLOR_DANGER, 0, 6));
        badge.setPadding(dp(8), dp(3), dp(8), dp(3));
        titleRow.addView(badge);

        TextView title = new TextView(this);
        title.setText("  Rescue & Adware Cleaner v1.0");
        title.setTextColor(Color.WHITE);
        title.setTypeface(null, Typeface.BOLD);
        title.setTextSize(16);
        titleRow.addView(title);
        header.addView(titleRow);

        TextView sub = new TextView(this);
        sub.setText("Developer Options / Settings တိုက်ရိုက်ဖွင့်ရန် နှင့် ကြော်ငြာ Virus များ ဖုန်းပေါ်တင် ရှာဖျက်ရန်");
        sub.setTextColor(COLOR_MUTED);
        sub.setTextSize(12);
        sub.setPadding(0, dp(6), 0, dp(10));
        header.addView(sub);

        // Live Status Pills
        LinearLayout statusRow = new LinearLayout(this);
        statusRow.setOrientation(LinearLayout.HORIZONTAL);

        statusDevView = makeStatusPill("Dev Opts: ...");
        statusAdbView = makeStatusPill("USB ADB: ...");
        statusAccView = makeStatusPill("Accessib: ...");
        statusRow.addView(statusDevView, makeWeightParams(1, dp(4)));
        statusRow.addView(statusAdbView, makeWeightParams(1, dp(4)));
        statusRow.addView(statusAccView, makeWeightParams(1, 0));
        header.addView(statusRow);

        root.addView(header, makeBlockParams(dp(12)));

        // --- SECTION 1: DIRECT SETTINGS JUMPERS ---
        LinearLayout secJump = new LinearLayout(this);
        secJump.setOrientation(LinearLayout.VERTICAL);
        secJump.setBackground(roundedBox(COLOR_CARD, COLOR_BORDER, 14));
        secJump.setPadding(dp(14), dp(14), dp(14), dp(10));

        secJump.addView(makeSectionTitle("⚡ Settings & Developer Options တိုက်ရိုက်ဖွင့်ခလုတ်များ"));

        TextView note = new TextView(this);
        note.setText("Virus ကြောင့် Menu ဝင်မရပါက အောက်ပါခလုတ်များဖြင့် တိုက်ရိုက်ခုန်ဝင်နိုင်ပါသည်။ (Developer Options မဖွင့်ရသေးပါက About Phone ထဲဝင်၍ Build Number ၇ ချက်နှိပ်ပါ)");
        note.setTextColor(COLOR_MUTED);
        note.setTextSize(12);
        note.setPadding(0, dp(4), 0, dp(10));
        secJump.addView(note);

        // Row 1
        secJump.addView(makeTwoButtonRow(
                makeActionBtn("🔧 Developer Options", COLOR_PRIMARY, v -> openDeveloperOptions()),
                makeActionBtn("📱 About Phone (7x)", COLOR_CYAN, v -> openSettingsAction(Settings.ACTION_DEVICE_INFO_SETTINGS, "About Phone"))
        ), makeBlockParams(dp(8)));

        // Row 2
        secJump.addView(makeTwoButtonRow(
                makeActionBtn("♿ Accessibility ဖြုတ်", COLOR_DANGER, v -> openSettingsAction(Settings.ACTION_ACCESSIBILITY_SETTINGS, "Accessibility Settings")),
                makeActionBtn("🛡️ Device Admin စစ်", COLOR_WARN, v -> openDeviceAdminSettings())
        ), makeBlockParams(dp(8)));

        // Row 3
        secJump.addView(makeTwoButtonRow(
                makeActionBtn("🪟 Popup Overlay ပိတ်", COLOR_CARD2, v -> openOverlaySettings()),
                makeActionBtn("📦 Installed Apps", COLOR_CARD2, v -> openAllAppsSettings())
        ), makeBlockParams(dp(8)));

        // Row 4
        secJump.addView(makeTwoButtonRow(
                makeActionBtn("⚙️ Main Settings", COLOR_CARD2, v -> openSettingsAction(Settings.ACTION_SETTINGS, "Settings")),
                makeActionBtn("📖 Safe Mode / Fix Guide", COLOR_OK, v -> showFixGuideDialog())
        ), makeBlockParams(dp(4)));

        root.addView(secJump, makeBlockParams(dp(12)));

        // --- SECTION 2: ON-PHONE ADWARE & HIDDEN APP SCANNER ---
        LinearLayout secScan = new LinearLayout(this);
        secScan.setOrientation(LinearLayout.VERTICAL);
        secScan.setBackground(roundedBox(COLOR_CARD, COLOR_BORDER, 14));
        secScan.setPadding(dp(14), dp(14), dp(14), dp(14));

        secScan.addView(makeSectionTitle("🔍 ဖုန်းထဲက ကြော်ငြာ Virus & Hidden Apps စစ်ဆေးရန်"));

        scanSummaryView = new TextView(this);
        scanSummaryView.setText("⏳ စစ်ဆေးနေသည်...");
        scanSummaryView.setTextColor(COLOR_MUTED);
        scanSummaryView.setTextSize(12.5f);
        scanSummaryView.setPadding(0, dp(4), 0, dp(10));
        secScan.addView(scanSummaryView);

        LinearLayout filterRow = new LinearLayout(this);
        filterRow.setOrientation(LinearLayout.HORIZONTAL);
        btnFilterSus = makeActionBtn("⚠ သံသယရှိ Apps", COLOR_DANGER, v -> {
            showOnlySuspicious = true;
            updateFilterButtons();
            renderAppsList();
        });
        btnFilterAll = makeActionBtn("📦 3rd-Party အားလုံး", COLOR_CARD2, v -> {
            showOnlySuspicious = false;
            updateFilterButtons();
            renderAppsList();
        });
        Button btnRescan = makeActionBtn("🔄", COLOR_PRIMARY, v -> {
            refreshSystemStatus();
            scanInstalledAppsAsync();
        });
        filterRow.addView(btnFilterSus, makeWeightParams(1, dp(6)));
        filterRow.addView(btnFilterAll, makeWeightParams(1, dp(6)));
        LinearLayout.LayoutParams rescanLp = new LinearLayout.LayoutParams(dp(48), dp(40));
        filterRow.addView(btnRescan, rescanLp);
        secScan.addView(filterRow, makeBlockParams(dp(10)));

        appsListContainer = new LinearLayout(this);
        appsListContainer.setOrientation(LinearLayout.VERTICAL);
        secScan.addView(appsListContainer);

        root.addView(secScan, makeBlockParams(dp(12)));

        // Footer
        TextView footer = new TextView(this);
        footer.setText("MYM-PC Phone Service Toolkit • 100% Offline • No Ads • No Internet Permission");
        footer.setTextColor(COLOR_MUTED);
        footer.setTextSize(11);
        footer.setGravity(Gravity.CENTER);
        root.addView(footer);

        return scroll;
    }

    private TextView makeSectionTitle(String txt) {
        TextView tv = new TextView(this);
        tv.setText(txt);
        tv.setTextColor(Color.WHITE);
        tv.setTypeface(null, Typeface.BOLD);
        tv.setTextSize(14.5f);
        return tv;
    }

    private TextView makeStatusPill(String txt) {
        TextView tv = new TextView(this);
        tv.setText(txt);
        tv.setTextColor(COLOR_TEXT);
        tv.setTextSize(11.5f);
        tv.setTypeface(null, Typeface.BOLD);
        tv.setGravity(Gravity.CENTER);
        tv.setBackground(roundedBox(COLOR_CARD2, COLOR_BORDER, 8));
        tv.setPadding(dp(6), dp(7), dp(6), dp(7));
        return tv;
    }

    private Button makeActionBtn(String label, int bgColor, View.OnClickListener listener) {
        Button b = new Button(this);
        b.setText(label);
        b.setAllCaps(false);
        b.setTextColor(Color.WHITE);
        b.setTextSize(12.5f);
        b.setTypeface(null, Typeface.BOLD);
        int border = (bgColor == COLOR_CARD2) ? COLOR_BORDER : 0;
        b.setBackground(roundedBox(bgColor, border, 9));
        b.setPadding(dp(8), dp(6), dp(8), dp(6));
        b.setMinimumHeight(dp(40));
        b.setOnClickListener(listener);
        return b;
    }

    private LinearLayout makeTwoButtonRow(Button left, Button right) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.addView(left, makeWeightParams(1, dp(8)));
        row.addView(right, makeWeightParams(1, 0));
        return row;
    }

    private LinearLayout.LayoutParams makeWeightParams(float weight, int rightMargin) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, weight);
        lp.rightMargin = rightMargin;
        return lp;
    }

    private LinearLayout.LayoutParams makeBlockParams(int bottomMargin) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.bottomMargin = bottomMargin;
        return lp;
    }

    private void updateFilterButtons() {
        btnFilterSus.setBackground(roundedBox(showOnlySuspicious ? COLOR_DANGER : COLOR_CARD2, showOnlySuspicious ? 0 : COLOR_BORDER, 9));
        btnFilterAll.setBackground(roundedBox(!showOnlySuspicious ? COLOR_PRIMARY : COLOR_CARD2, !showOnlySuspicious ? 0 : COLOR_BORDER, 9));
    }

    private void refreshSystemStatus() {
        int devEnabled = Settings.Global.getInt(getContentResolver(), Settings.Global.DEVELOPMENT_SETTINGS_ENABLED, 0);
        int adbEnabled = Settings.Global.getInt(getContentResolver(), Settings.Global.ADB_ENABLED, 0);
        Set<String> accPkgs = getEnabledAccessibilityPackages();

        if (devEnabled == 1) {
            statusDevView.setText("Dev Opts: ON");
            statusDevView.setBackground(roundedBox(Color.parseColor("#0D3B2E"), COLOR_OK, 8));
        } else {
            statusDevView.setText("Dev Opts: OFF");
            statusDevView.setBackground(roundedBox(Color.parseColor("#3B1620"), COLOR_DANGER, 8));
        }

        if (adbEnabled == 1) {
            statusAdbView.setText("USB ADB: ON");
            statusAdbView.setBackground(roundedBox(Color.parseColor("#0D3B2E"), COLOR_OK, 8));
        } else {
            statusAdbView.setText("USB ADB: OFF");
            statusAdbView.setBackground(roundedBox(COLOR_CARD2, COLOR_BORDER, 8));
        }

        if (accPkgs.isEmpty()) {
            statusAccView.setText("Accessib: 0");
            statusAccView.setBackground(roundedBox(COLOR_CARD2, COLOR_BORDER, 8));
        } else {
            statusAccView.setText("Accessib: " + accPkgs.size() + "!");
            statusAccView.setBackground(roundedBox(Color.parseColor("#472B08"), COLOR_WARN, 8));
        }
    }

    private Set<String> getEnabledAccessibilityPackages() {
        Set<String> set = new HashSet<>();
        try {
            String raw = Settings.Secure.getString(getContentResolver(), Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES);
            if (!TextUtils.isEmpty(raw)) {
                for (String item : raw.split(":")) {
                    int idx = item.indexOf('/');
                    if (idx > 0) {
                        set.add(item.substring(0, idx).trim());
                    }
                }
            }
        } catch (Exception ignored) {
        }
        return set;
    }

    private void openDeveloperOptions() {
        int devEnabled = Settings.Global.getInt(getContentResolver(), Settings.Global.DEVELOPMENT_SETTINGS_ENABLED, 0);
        if (devEnabled == 0) {
            Toast.makeText(this,
                    "Developer Options မဖွင့်ရသေးပါ — About Phone ဖွင့်ပေးပါမည် (Build Number / MIUI Version ၇ ချက်နှိပ်ပါ)",
                    Toast.LENGTH_LONG).show();
            openSettingsAction(Settings.ACTION_DEVICE_INFO_SETTINGS, "About Phone");
            return;
        }
        try {
            Intent intent = new Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
        } catch (Exception e) {
            Toast.makeText(this, "Developer Options တိုက်ရိုက်ဖွင့်မရပါ — About Phone ဖွင့်ပေးပါမည်", Toast.LENGTH_LONG).show();
            openSettingsAction(Settings.ACTION_DEVICE_INFO_SETTINGS, "About Phone");
        }
    }

    private void openDeviceAdminSettings() {
        try {
            Intent intent = new Intent();
            intent.setComponent(new ComponentName("com.android.settings", "com.android.settings.DeviceAdminSettings"));
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
            return;
        } catch (Exception ignored) {
        }
        openSettingsAction(Settings.ACTION_SECURITY_SETTINGS, "Security Settings");
    }

    private void openOverlaySettings() {
        try {
            Intent intent = new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
            return;
        } catch (Exception ignored) {
        }
        openAllAppsSettings();
    }

    private void openAllAppsSettings() {
        try {
            Intent intent = new Intent(Settings.ACTION_MANAGE_ALL_APPLICATIONS_SETTINGS);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
            return;
        } catch (Exception ignored) {
        }
        openSettingsAction(Settings.ACTION_APPLICATION_SETTINGS, "Apps Settings");
    }

    private void openSettingsAction(String action, String label) {
        try {
            Intent intent = new Intent(action);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
        } catch (ActivityNotFoundException e) {
            Toast.makeText(this, label + " ဖွင့်မရပါ", Toast.LENGTH_SHORT).show();
        } catch (Exception e) {
            Toast.makeText(this, label + " Error: " + e.getMessage(), Toast.LENGTH_SHORT).show();
        }
    }

    private void showFixGuideDialog() {
        String msg =
                "Android Security စနစ်အရ မည်သည့် APK မှ Developer Options ကို အလိုအလျောက် ဖွင့်ခွင့်မရှိပါ။ Virus ကြောင့် ဖွင့်မရပါက အောက်ပါအဆင့်အတိုင်း လုပ်ပါ -\n\n"
                        + "၁။ Safe Mode ဝင်ပါ (ကြော်ငြာအားလုံး ရပ်သွားမည်):\n"
                        + "   • Samsung / Oppo / Vivo / Tecno: ဖုန်းပိတ် → ပြန်ဖွင့် Logo တက်ချိန် Volume Down ကို Lock Screen ရောက်သည်အထိ ဖိထားပါ။\n"
                        + "   • Xiaomi / Redmi: ဖုန်းပိတ် → Power + Volume Up ဖိ → Mi Recovery → Safe Mode ရွေးပါ။\n\n"
                        + "၂။ Accessibility နှင့် Device Admin ပိတ်ပါ:\n"
                        + "   • ဤ App ထဲမှ [♿ Accessibility ဖြုတ်] နှင့် [🛡️ Device Admin စစ်] နှိပ်၍ မသိသော App များကို ပိတ်ပါ။\n\n"
                        + "၃။ Samsung ဖုန်းများ (One UI 6+):\n"
                        + "   • Settings → Security and privacy → Auto Blocker ကို OFF ပိတ်မှ USB Debugging ဖွင့်လို့ရပါမည်။\n\n"
                        + "၄။ USB Debugging ခလုတ် မှိန်နေပါက:\n"
                        + "   • USB ကြိုး အရင်ဖြုတ်ပြီးမှ USB Debugging ဖွင့်ပါ။";

        new AlertDialog.Builder(this)
                .setTitle("📖 MYM-PC Safe Mode & Fix Guide")
                .setMessage(msg)
                .setPositiveButton("နားလည်ပါပြီ", null)
                .show();
    }

    private void scanInstalledAppsAsync() {
        scanSummaryView.setText("⏳ ဖုန်းထဲက Apps များကို စစ်ဆေးနေသည်...");
        new Thread(() -> {
            List<ScannedApp> scanned = performScan();
            mainHandler.post(() -> {
                allApps.clear();
                allApps.addAll(scanned);
                int susCount = 0;
                for (ScannedApp a : allApps) {
                    if (a.riskScore >= 25) susCount++;
                }
                scanSummaryView.setText(String.format(Locale.US,
                        "စစ်ဆေးပြီး: 3rd-Party Apps %d ခု • ⚠ သံသယရှိ Adware %d ခု",
                        allApps.size(), susCount));
                renderAppsList();
            });
        }).start();
    }

    private List<ScannedApp> performScan() {
        List<ScannedApp> list = new ArrayList<>();
        PackageManager pm = getPackageManager();
        Set<String> accPkgs = getEnabledAccessibilityPackages();
        String selfPkg = getPackageName();

        List<PackageInfo> pkgs;
        try {
            pkgs = pm.getInstalledPackages(PackageManager.GET_PERMISSIONS);
        } catch (Exception e) {
            pkgs = pm.getInstalledPackages(0);
        }

        for (PackageInfo pi : pkgs) {
            ApplicationInfo ai = pi.applicationInfo;
            if (ai == null) continue;
            // Skip system apps and self
            if ((ai.flags & ApplicationInfo.FLAG_SYSTEM) != 0) continue;
            if (selfPkg.equals(pi.packageName)) continue;

            ScannedApp app = new ScannedApp();
            app.packageName = pi.packageName;
            CharSequence labelCs = pm.getApplicationLabel(ai);
            app.appName = labelCs != null ? labelCs.toString() : pi.packageName;
            try {
                app.icon = pm.getApplicationIcon(ai);
            } catch (Exception ignored) {
            }

            // Hidden launcher icon check
            Intent launch = pm.getLaunchIntentForPackage(pi.packageName);
            app.isHiddenIcon = (launch == null);

            // Overlay permission requested check
            if (pi.requestedPermissions != null) {
                for (String perm : pi.requestedPermissions) {
                    if ("android.permission.SYSTEM_ALERT_WINDOW".equals(perm)) {
                        app.hasOverlayPerm = true;
                        break;
                    }
                }
            }

            // Active accessibility check
            app.hasAccessibility = accPkgs.contains(pi.packageName);

            // Installer source check
            try {
                if (Build.VERSION.SDK_INT >= 30) {
                    app.installer = pm.getInstallSourceInfo(pi.packageName).getInstallingPackageName();
                } else {
                    @SuppressWarnings("deprecation")
                    String inst = pm.getInstallerPackageName(pi.packageName);
                    app.installer = inst;
                }
            } catch (Exception ignored) {
            }
            app.isSideloaded = (app.installer == null || !TRUSTED_INSTALLERS.contains(app.installer));

            // Known Adware signature check
            String lowerPkg = pi.packageName.toLowerCase(Locale.US);
            for (String prefix : KNOWN_ADWARE_PREFIXES) {
                if (prefix.endsWith(".") ? lowerPkg.startsWith(prefix) : (lowerPkg.equals(prefix) || lowerPkg.startsWith(prefix + "."))) {
                    app.isKnownAdware = true;
                    break;
                }
            }

            // Score risk
            int score = 0;
            if (app.isKnownAdware) {
                score += 65;
                app.reasons.add("🎯 Known Adware Database နှင့်ကိုက်ညီ");
            }
            if (app.hasAccessibility) {
                score += 45;
                app.reasons.add("♿ Accessibility ယူထား (Settings ပိတ်ဆို့နိုင်)");
            }
            if (app.isHiddenIcon) {
                score += 35;
                app.reasons.add("👻 Home Screen တွင် Icon ဖျောက်ထား");
            }
            if (app.hasOverlayPerm) {
                score += 25;
                app.reasons.add("🪟 Popup ကြော်ငြာ Overlay ခွင့်ပြုချက်ပါ");
            }
            if (app.isSideloaded) {
                score += 15;
                app.reasons.add("📥 Play Store ပြင်ပမှ သွင်းထား (APK)");
            }
            for (String kw : SUSPICIOUS_KEYWORDS) {
                if (lowerPkg.contains(kw)) {
                    score += 15;
                    app.reasons.add("⚠ Adware နာမည်ပါ (" + kw + ")");
                    break;
                }
            }
            if (TextUtils.isEmpty(app.appName.trim())) {
                score += 35;
                app.reasons.add("👻 App နာမည် ဖျောက်ထားသည် (Blank Name)");
            }

            app.riskScore = Math.min(100, score);
            list.add(app);
        }

        Collections.sort(list, new Comparator<ScannedApp>() {
            @Override
            public int compare(ScannedApp a, ScannedApp b) {
                if (b.riskScore != a.riskScore) return b.riskScore - a.riskScore;
                return a.appName.compareToIgnoreCase(b.appName);
            }
        });
        return list;
    }

    private void renderAppsList() {
        appsListContainer.removeAllViews();

        List<ScannedApp> filtered = new ArrayList<>();
        for (ScannedApp a : allApps) {
            if (!showOnlySuspicious || a.riskScore >= 25) {
                filtered.add(a);
            }
        }

        if (filtered.isEmpty()) {
            TextView empty = new TextView(this);
            empty.setText(showOnlySuspicious
                    ? "✅ သံသယရှိ Adware App မတွေ့ပါ! (3rd-Party အားလုံး ကြည့်ရန် ဘေးခလုတ်နှိပ်ပါ)"
                    : "3rd-Party App မတွေ့ပါ");
            empty.setTextColor(COLOR_MUTED);
            empty.setGravity(Gravity.CENTER);
            empty.setPadding(dp(10), dp(22), dp(10), dp(22));
            appsListContainer.addView(empty);
            return;
        }

        for (ScannedApp app : filtered) {
            appsListContainer.addView(buildAppCard(app), makeBlockParams(dp(8)));
        }
    }

    private View buildAppCard(final ScannedApp app) {
        int border = app.riskScore >= 55 ? COLOR_DANGER : (app.riskScore >= 25 ? COLOR_WARN : COLOR_BORDER);
        int bg = app.riskScore >= 55 ? Color.parseColor("#241522") : COLOR_CARD2;

        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setBackground(roundedBox(bg, border, 10));
        card.setPadding(dp(10), dp(10), dp(10), dp(10));

        LinearLayout top = new LinearLayout(this);
        top.setOrientation(LinearLayout.HORIZONTAL);
        top.setGravity(Gravity.CENTER_VERTICAL);

        ImageView iconView = new ImageView(this);
        LinearLayout.LayoutParams iconLp = new LinearLayout.LayoutParams(dp(42), dp(42));
        iconLp.rightMargin = dp(10);
        if (app.icon != null) {
            iconView.setImageDrawable(app.icon);
        }
        top.addView(iconView, iconLp);

        LinearLayout infoCol = new LinearLayout(this);
        infoCol.setOrientation(LinearLayout.VERTICAL);

        TextView nameTv = new TextView(this);
        String dispName = TextUtils.isEmpty(app.appName.trim()) ? "(Blank / Hidden Name)" : app.appName;
        nameTv.setText(dispName + (app.riskScore >= 25 ? "  [Risk " + app.riskScore + "]" : ""));
        nameTv.setTextColor(app.riskScore >= 55 ? Color.parseColor("#FCA5A5") : Color.WHITE);
        nameTv.setTypeface(null, Typeface.BOLD);
        nameTv.setTextSize(13.5f);
        infoCol.addView(nameTv);

        TextView pkgTv = new TextView(this);
        pkgTv.setText(app.packageName);
        pkgTv.setTextColor(COLOR_MUTED);
        pkgTv.setTypeface(Typeface.MONOSPACE);
        pkgTv.setTextSize(11f);
        infoCol.addView(pkgTv);

        top.addView(infoCol, new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1));
        card.addView(top);

        if (!app.reasons.isEmpty()) {
            TextView reasonsTv = new TextView(this);
            reasonsTv.setText(TextUtils.join("  •  ", app.reasons));
            reasonsTv.setTextColor(Color.parseColor("#FDE68A"));
            reasonsTv.setTextSize(11.5f);
            reasonsTv.setPadding(0, dp(6), 0, dp(6));
            card.addView(reasonsTv);
        }

        LinearLayout btnRow = new LinearLayout(this);
        btnRow.setOrientation(LinearLayout.HORIZONTAL);
        btnRow.setPadding(0, dp(4), 0, 0);

        Button btnUninstall = makeActionBtn("🗑 Uninstall ဖျက်မည်", COLOR_DANGER, v -> uninstallApp(app.packageName));
        Button btnDetails = makeActionBtn("⚙️ App Info / Disable", COLOR_PRIMARY, v -> openAppDetails(app.packageName));
        btnRow.addView(btnUninstall, makeWeightParams(1, dp(8)));
        btnRow.addView(btnDetails, makeWeightParams(1, 0));
        card.addView(btnRow);

        return card;
    }

    private void uninstallApp(String pkg) {
        try {
            Intent intent = new Intent(Intent.ACTION_DELETE);
            intent.setData(Uri.parse("package:" + pkg));
            startActivity(intent);
        } catch (Exception e) {
            Toast.makeText(this, "Uninstall ဖွင့်မရပါ: " + e.getMessage(), Toast.LENGTH_SHORT).show();
            openAppDetails(pkg);
        }
    }

    private void openAppDetails(String pkg) {
        try {
            Intent intent = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS);
            intent.setData(Uri.parse("package:" + pkg));
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
        } catch (Exception e) {
            Toast.makeText(this, "App Info ဖွင့်မရပါ: " + e.getMessage(), Toast.LENGTH_SHORT).show();
        }
    }
}
