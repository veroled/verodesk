import Foundation
import SwiftUI

enum AppLanguage: String, CaseIterable, Identifiable, Sendable {
    case it
    case en
    case zh
    case ar

    var id: String { rawValue }

    var shortLabel: String {
        switch self {
        case .it: return "IT"
        case .en: return "EN"
        case .zh: return "中文"
        case .ar: return "عربي"
        }
    }

    var isRTL: Bool { self == .ar }

    var layoutDirection: LayoutDirection {
        isRTL ? .rightToLeft : .leftToRight
    }

    static func detectSystem() -> AppLanguage {
        let code = Locale.preferredLanguages.first?.lowercased() ?? "it"
        if code.hasPrefix("zh") { return .zh }
        if code.hasPrefix("ar") { return .ar }
        if code.hasPrefix("it") { return .it }
        return .en
    }
}

struct L10n: Sendable {
    let lang: AppLanguage

    func t(_ key: String) -> String {
        Self.table[key]?[lang] ?? Self.table[key]?[.it] ?? key
    }

    private static let table: [String: [AppLanguage: String]] = [
        "subtitle": [
            .it: "Controllo remoto P2P · 60 fps",
            .en: "P2P Remote Desktop · 60 fps",
            .zh: "P2P 远程桌面 · 60 fps",
            .ar: "تحكم عن بُعد P2P · 60 إطار/ث",
        ],
        "tab_control": [
            .it: "Controlla PC",
            .en: "Control PC",
            .zh: "控制电脑",
            .ar: "تحكم بكمبيوتر",
        ],
        "tab_assist": [
            .it: "Ricevi assistenza",
            .en: "Get Assistance",
            .zh: "请求协助",
            .ar: "طلب مساعدة",
        ],
        "sync_eyebrow": [
            .it: "SYNC ACCOUNT",
            .en: "ACCOUNT SYNC",
            .zh: "账号同步",
            .ar: "مزامنة الحساب",
        ],
        "sync_desc": [
            .it: "Sincronizza i tuoi PC tra iPhone, iPad, Mac e Windows.",
            .en: "Sync your computers across iPhone, iPad, Mac, and Windows.",
            .zh: "在 iPhone、iPad、Mac 和 Windows 之间同步您的电脑。",
            .ar: "زامِن أجهزتك بين iPhone وiPad وMac وWindows.",
        ],
        "sign_in_google": [
            .it: "Accedi con Google",
            .en: "Sign in with Google",
            .zh: "使用 Google 登录",
            .ar: "تسجيل الدخول عبر Google",
        ],
        "sign_out": [
            .it: "Esci",
            .en: "Sign out",
            .zh: "退出",
            .ar: "تسجيل الخروج",
        ],
        "delete_account": [
            .it: "Elimina account",
            .en: "Delete account",
            .zh: "删除账号",
            .ar: "حذف الحساب",
        ],
        "delete_confirm_title": [
            .it: "Eliminare definitivamente il tuo account?",
            .en: "Permanently delete your account?",
            .zh: "确定要永久删除您的账号吗？",
            .ar: "هل تريد حذف حسابك نهائيًا؟",
        ],
        "delete_confirm_action": [
            .it: "Elimina account e dispositivi",
            .en: "Delete account & devices",
            .zh: "删除账号与设备",
            .ar: "حذف الحساب والأجهزة",
        ],
        "delete_confirm_msg": [
            .it: "Questa operazione rimuove subito il tuo account e tutti i PC salvati dal server VeroDesk. Non può essere annullata.",
            .en: "This immediately removes your account and all saved devices from VeroDesk servers. This action cannot be undone.",
            .zh: "此操作会立即从 VeroDesk 服务器删除您的账号及所有已保存设备，且无法撤销。",
            .ar: "سيؤدي هذا الإجراء إلى حذف حسابك وجميع الأجهزة المحفوظة فورًا من خوادم VeroDesk ولا يمكن التراجع عنه.",
        ],
        "cancel": [
            .it: "Annulla",
            .en: "Cancel",
            .zh: "取消",
            .ar: "إلغاء",
        ],
        "account_encrypted": [
            .it: "cifrato AES-256-GCM",
            .en: "AES-256-GCM encrypted",
            .zh: "AES-256-GCM 加密",
            .ar: "مشفّر AES-256-GCM",
        ],
        "devices_personal": [
            .it: "ACCOUNT PERSONALE",
            .en: "PERSONAL ACCOUNT",
            .zh: "个人账号",
            .ar: "الحساب الشخصي",
        ],
        "devices_quick": [
            .it: "ACCESSO RAPIDO 1-TAP",
            .en: "1-TAP QUICK ACCESS",
            .zh: "一键快速连接",
            .ar: "وصول سريع بنقرة واحدة",
        ],
        "devices_title": [
            .it: "I miei dispositivi",
            .en: "My devices",
            .zh: "我的设备",
            .ar: "أجهزتي",
        ],
        "add": [
            .it: "Aggiungi",
            .en: "Add",
            .zh: "添加",
            .ar: "إضافة",
        ],
        "devices_empty": [
            .it: "Nessun dispositivo salvato. Tocca Aggiungi oppure collegati una volta con Memorizza attivo.",
            .en: "No saved devices yet. Tap Add or connect once with Remember enabled.",
            .zh: "尚未保存任何设备。点击“添加”或在开启“记住密码”后连接一次即可保存。",
            .ar: "لا توجد أجهزة محفوظة بعد. اضغط إضافة أو اتصل مرة مع تفعيل الحفظ.",
        ],
        "connect": [
            .it: "Connetti",
            .en: "Connect",
            .zh: "连接",
            .ar: "اتصال",
        ],
        "connect_eyebrow": [
            .it: "CONNESSIONE DIRETTA",
            .en: "DIRECT CONNECTION",
            .zh: "直接连接",
            .ar: "اتصال مباشر",
        ],
        "connect_title": [
            .it: "Collegati a un PC",
            .en: "Connect to a PC",
            .zh: "连接到电脑",
            .ar: "الاتصال بجهاز كمبيوتر",
        ],
        "id_label": [
            .it: "ID VeroDesk (9 cifre)",
            .en: "VeroDesk ID (9 digits)",
            .zh: "VeroDesk ID（9 位数字）",
            .ar: "معرّف VeroDesk (9 أرقام)",
        ],
        "pin_label": [
            .it: "Password / PIN (opzionale)",
            .en: "Password / PIN (optional)",
            .zh: "密码 / PIN 码（选填）",
            .ar: "كلمة المرور / رمز PIN (اختياري)",
        ],
        "pin_placeholder": [
            .it: "PIN di accesso",
            .en: "Access PIN",
            .zh: "访问 PIN 码",
            .ar: "رمز الدخول",
        ],
        "remember_toggle": [
            .it: "Memorizza ID e password per accesso 1-tap",
            .en: "Remember ID and password for 1-tap access",
            .zh: "记住 ID 与密码，支持一键快速访问",
            .ar: "حفظ المعرّف وكلمة المرور للوصول السريع",
        ],
        "connect_btn": [
            .it: "Connetti al PC",
            .en: "Connect to PC",
            .zh: "连接电脑",
            .ar: "الاتصال بالكمبيوتر",
        ],
        "diag_toggle": [
            .it: "Invia errori tecnici a VEROTEK",
            .en: "Send technical errors to VEROTEK",
            .zh: "向 VEROTEK 发送技术错误",
            .ar: "إرسال الأخطاء التقنية إلى VEROTEK",
        ],
        "diag_note": [
            .it: "Spento finché non lo attivi. Invia solo codice dell'errore, versione dell'app e di iOS, ora e un identificativo casuale. Mai ID del PC, PIN, testo o immagini. Gli eventi restano nell'Unione Europea e si cancellano dopo 30 giorni.",
            .en: "Off until you turn it on. Sends only the error code, app and iOS version, time and a random identifier. Never the PC ID, PIN, text or images. Events stay in the European Union and are deleted after 30 days.",
            .zh: "默认关闭，由您开启。仅发送错误代码、应用和 iOS 版本、时间以及随机标识符。绝不发送电脑 ID、PIN、文字或图像。数据保存在欧盟，30 天后删除。",
            .ar: "متوقف حتى تقوم بتفعيله. يرسل فقط رمز الخطأ وإصدار التطبيق وiOS والوقت ومعرّفًا عشوائيًا. لا يرسل أبدًا معرّف الكمبيوتر أو رمز PIN أو النصوص أو الصور. تبقى البيانات في الاتحاد الأوروبي وتُحذف بعد 30 يومًا.",
        ],
        "privacy": [
            .it: "Privacy",
            .en: "Privacy",
            .zh: "隐私政策",
            .ar: "الخصوصية",
        ],
        "support": [
            .it: "Supporto",
            .en: "Support",
            .zh: "技术支持",
            .ar: "الدعم",
        ],
        "assist_eyebrow": [
            .it: "CONDIVISIONE SCHERMO IPHONE / IPAD",
            .en: "IPHONE / IPAD SCREEN SHARING",
            .zh: "IPHONE / IPAD 屏幕共享",
            .ar: "مشاركة شاشة iPhone وiPad",
        ],
        "assist_title": [
            .it: "Ricevi assistenza su questo dispositivo",
            .en: "Get remote assistance on this device",
            .zh: "在此设备上获取远程协助",
            .ar: "احصل على مساعدة فنية على هذا الجهاز",
        ],
        "assist_desc": [
            .it: "Condividi ID e PIN al tecnico, poi tocca il pulsante di trasmissione qui sotto per mostrare il tuo schermo iPhone/iPad in P2P cifrato (sola visione).",
            .en: "Share your ID and PIN with the technician, then tap the broadcast button below to stream your iPhone/iPad screen via encrypted P2P (view-only).",
            .zh: "将 ID 与 PIN 码分享给技术人员，然后轻点下方广播按钮，即可通过加密 P2P 共享您的 iPhone/iPad 屏幕（仅观看）。",
            .ar: "شارك المعرّف ورمز PIN مع الفني، ثم اضغط زر البث أدناه لمشاركة شاشة iPhone أو iPad عبر اتصال P2P مشفّر (للمشاهدة فقط).",
        ],
        "assist_code_label": [
            .it: "ID assistenza (9 cifre)",
            .en: "Support ID (9 digits)",
            .zh: "协助 ID（9 位数字）",
            .ar: "معرّف المساعدة (9 أرقام)",
        ],
        "assist_pin_label": [
            .it: "PIN monouso (6 cifre)",
            .en: "One-time PIN (6 digits)",
            .zh: "一次性 PIN 码（6 位数字）",
            .ar: "رمز PIN مؤقت (6 أرقام)",
        ],
        "assist_copy": [
            .it: "Copia",
            .en: "Copy",
            .zh: "复制",
            .ar: "نسخ",
        ],
        "assist_share": [
            .it: "Condividi",
            .en: "Share",
            .zh: "分享",
            .ar: "مشاركة",
        ],
        "assist_regen": [
            .it: "Nuovo PIN",
            .en: "New PIN",
            .zh: "新 PIN 码",
            .ar: "رمز جديد",
        ],
        "assist_start_title": [
            .it: "Avvia / Ferma trasmissione schermo",
            .en: "Start / Stop screen broadcast",
            .zh: "开始 / 停止屏幕共享",
            .ar: "بدء / إيقاف بث الشاشة",
        ],
        "assist_start_sub": [
            .it: "Tocca l'icona di registrazione e scegli VeroDesk",
            .en: "Tap the record icon and select VeroDesk",
            .zh: "轻点录屏图标并选择 VeroDesk",
            .ar: "اضغط أيقونة التسجيل واختر VeroDesk",
        ],
        "assist_state_idle": [
            .it: "Pronto · Trasmissione spenta",
            .en: "Ready · Broadcast off",
            .zh: "就绪 · 未开启共享",
            .ar: "جاهز · البث متوقف",
        ],
        "assist_state_waiting": [
            .it: "In ascolto · In attesa del tecnico",
            .en: "Listening · Waiting for technician",
            .zh: "等待中 · 等待技术人员连接",
            .ar: "بانتظار اتصال الفني",
        ],
        "assist_state_live": [
            .it: "In diretta · Schermo condiviso P2P",
            .en: "Live · Screen shared via P2P",
            .zh: "共享中 · P2P 屏幕直播",
            .ar: "مباشر · الشاشة مُشارَكة عبر P2P",
        ],
        "assist_copied": [
            .it: "ID e PIN copiati negli appunti.",
            .en: "ID and PIN copied to clipboard.",
            .zh: "ID 与 PIN 码已复制到剪贴板。",
            .ar: "تم نسخ المعرّف ورمز PIN.",
        ],
        "assist_android_note": [
            .it: "Suggerimento: il tecnico può collegarsi da qualsiasi browser su desk.verotek.io (anche da Chrome su Android, Mac o Windows).",
            .en: "Tip: the technician can connect from any browser at desk.verotek.io (including Chrome on Android, Mac, or Windows).",
            .zh: "提示：技术人员可通过任意浏览器访问 desk.verotek.io 连接（包括 Android、Mac 或 Windows 上的 Chrome）。",
            .ar: "معلومة: يمكن للفني الاتصال من أي متصفح عبر desk.verotek.io (بما في ذلك Chrome على Android أو Mac أو Windows).",
        ],
        "auto_connect": [
            .it: "Auto-aggancio all'apertura",
            .en: "Auto-connect on launch",
            .zh: "打开时自动连接",
            .ar: "اتصال تلقائي عند الفتح",
        ],
        "auto_connect_desc": [
            .it: "Se questo PC è online quando apri VeroDesk, si connette subito senza toccare nulla.",
            .en: "If this computer is online when you open VeroDesk, it connects automatically.",
            .zh: "打开 VeroDesk 时如果此电脑在线，将自动连接。",
            .ar: "إذا كان هذا الكمبيوتر متصلًا عند فتح VeroDesk، يتم الاتصال تلقائيًا.",
        ],
        "auto_badge": [
            .it: "Auto-aggancio",
            .en: "Auto",
            .zh: "自动连接",
            .ar: "تلقائي",
        ],
        "trackpad_bar_hint": [
            .it: "Scorri qui per il cursore · Tocca per clic",
            .en: "Slide here to move cursor · Tap to click",
            .zh: "在此滑动移动光标 · 轻点左键",
            .ar: "مرّر هنا لتحريك المؤشر · انقر للضغط",
        ],
    ]
}
