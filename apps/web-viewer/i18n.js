/**
 * VeroDesk Web i18n — Italiano (it), English (en), 中文 (zh · zh-Hans), العربية (ar · RTL)
 * - Auto-rileva ?lang=it|en|zh|ar, poi localStorage, poi navigator.language (zh -> zh, ar -> ar, it -> it, resto -> en)
 * - Applica document.documentElement.lang e dir="rtl"|"ltr"
 * - Zero dipendenze esterne
 */

const STORAGE_KEY = "verodesk_lang_v1";
const SUPPORTED = ["it", "en", "zh", "ar"];

const DICT = {
  it: {
    pageTitle: "VeroDesk — Controllo Remoto P2P 60 fps Gratuito dal Browser",
    serverMode: "Modalità remota",
    loginGoogle: "Accedi con Google",
    loginApple: "Accedi con Apple",
    logout: "Esci",
    devicesEyebrow: "Accesso rapido 1-clic",
    devicesTitle: "I miei dispositivi",
    refreshDevices: "Aggiorna stato",
    addDeviceSummary: "+ Aggiungi o modifica un dispositivo (ID, password e MAC WoL)",
    saveBtn: "Salva",
    tabControl: "Controlla un PC",
    tabAssist: "Ricevi assistenza",
    controlEyebrow: "Controllo remoto senza limiti",
    controlH1: "Collegati a qualsiasi PC direttamente dal browser.",
    controlLead: "Connessione cifrata punto-a-punto WebRTC con accelerazione hardware. Nessun timer, nessun blocco commerciale, nessuna pubblicità sullo schermo remoto.",
    codeLabel: "ID VeroDesk (9 cifre)",
    pinLabel: "Password / PIN di accesso (personalizzabile)",
    pinPlaceholder: "Opzionale",
    rememberLabel: "Memorizza ID e password per accesso rapido 1-clic",
    advancedSummary: "Server di signaling (avanzate)",
    connectBtn: "Connetti al PC",
    assistEyebrow: "Assistenza su richiesta · Zero installazione",
    assistH1: "Condividi lo schermo solo quando autorizzi tu.",
    assistLead: "Genera un ID e un PIN momentanei: quando arriva una richiesta ricevi una notifica e decidi se autorizzare solo questa sessione o per un tempo limitato.",
    assistStatusIdle: "Non attivo",
    assistNotifyBtn: "Attiva notifiche browser",
    assistCodeLabel: "ID momentaneo (9 cifre)",
    assistPinLabel: "PIN temporaneo (6 cifre)",
    assistKeepId: "Mantieni ID fisso per questo PC (evita di riscrivere i codici ogni volta)",
    assistToggleBtn: "Attiva codice assistenza",
    assistRegenBtn: "Rigenera",
    assistCopyCreds: "Copia ID e PIN",
    assistShareLabel: "Condividi invito",
    assistShareNative: "Condividi",
    assistNote: "Dal browser desktop (Windows/Mac/Linux) la condivisione è istantanea (sola visione). Per ricevere assistenza anche da iPhone/iPad usa l'app VeroDesk su App Store; da Android puoi controllare qualsiasi PC direttamente da Chrome senza installare nulla.",
    downloadEyebrow: "Scarica l'host o l'app",
    downloadNotice: "Sul PC o Mac da controllare in modo completo (mouse, tastiera ScanCode multi-layout, auto-zoom sul campo di testo da mobile con ripristino dopo Invio, appunti bidirezionali, telemetria Salute PC, perimetro luminoso attivo con Disconnetti 1-clic e Schermo Privacy) installa VeroDesk Host firmato VEROLED. Su iPhone e iPad usa l'app nativa VeroDesk; da Android basta Chrome.",
    downloadWin: "Windows",
    downloadWinSub: "App 1-clic · EXE",
    downloadMac: "macOS",
    downloadMacSub: "Host DMG",
    downloadIos: "iPhone e iPad",
    downloadIosSub: "App Store ↗",
    winInstallSummary: "Installazione / aggiornamento 1-riga su Windows (PowerShell)",
    macInstallSummary: "Installazione su macOS (DMG o sorgente)",
    sponsorTag: "Sponsor · Mantiene VeroDesk gratis",
    sponsorZero: "Zero ads sullo schermo remoto",
    specTransport: "Trasporto",
    specCodec: "Codec video",
    specInput: "Input tastiera",
    specInputVal: "ScanCode nativo multi-layout",
    specSecurity: "Sicurezza accesso",
    specSecurityVal: "Conferma nuovi utenti · Perimetro attivo · Schermo Privacy",
    val1Title: "Zero blocchi commerciali",
    val1Text: "Nessun timer di attesa, nessuna chiusura forzata e nessun filtro automatico per uso lavorativo.",
    val2Title: "Sicurezza trasparente sul PC assistito",
    val2Text: "Ogni nuovo utente richiede conferma esplicita; durante la sessione un bordo luminoso segnala il controllo attivo con Disconnetti 1-clic e Schermo Privacy opzionale.",
    val3Title: "P2P cifrato a 60 fps",
    val3Text: "Streaming WebRTC DTLS/SRTP con codifica H.264 hardware e monitoraggio live di CPU, RAM e dischi.",
    footerAlt: "Alternativa ad AnyDesk",
    footerDownload: "Scarica Host",
    footerPrivacy: "Privacy & Supporto",
    summaryEyebrow: "Sessione terminata",
    summaryTitle: "Connessione chiusa in sicurezza",
    summaryReconnect: "Riconnetti",
    summaryHome: "Torna alla Home",
    btnHealth: "Salute PC",
    btnPrivacyScreen: "Schermo privacy",
    btnClipboard: "Appunti",
    btnFullscreen: "Schermo intero",
    btnDisconnect: "Disconnetti",
  },
  en: {
    pageTitle: "VeroDesk — Free 60 fps P2P Remote Desktop in Your Browser",
    serverMode: "Remote mode",
    loginGoogle: "Sign in with Google",
    loginApple: "Sign in with Apple",
    logout: "Sign out",
    devicesEyebrow: "1-click quick access",
    devicesTitle: "My devices",
    refreshDevices: "Refresh status",
    addDeviceSummary: "+ Add or edit a device (ID and custom password)",
    saveBtn: "Save",
    tabControl: "Control a PC",
    tabAssist: "Get assistance",
    controlEyebrow: "Unlimited remote control",
    controlH1: "Connect to any PC right from your browser.",
    controlLead: "End-to-end encrypted WebRTC P2P streaming with hardware acceleration. No timers, no commercial-use blocks, zero ads over the remote screen.",
    codeLabel: "VeroDesk ID (9 digits)",
    pinLabel: "Access Password / PIN (customizable)",
    pinPlaceholder: "Optional",
    rememberLabel: "Remember ID and password for 1-click quick access",
    advancedSummary: "Signaling server (advanced)",
    connectBtn: "Connect to PC",
    assistEyebrow: "On-demand support · Zero install",
    assistH1: "Share your screen only when you approve.",
    assistLead: "Generate a one-time ID and PIN: when a technician connects, you get an alert and choose to allow this session only or for a limited time.",
    assistStatusIdle: "Inactive",
    assistNotifyBtn: "Enable browser alerts",
    assistCodeLabel: "Temporary ID (9 digits)",
    assistPinLabel: "Temporary PIN (6 digits)",
    assistKeepId: "Keep a fixed ID for this PC (avoid re-entering codes each time)",
    assistToggleBtn: "Activate support code",
    assistRegenBtn: "Regenerate",
    assistCopyCreds: "Copy ID & PIN",
    assistShareLabel: "Share invite",
    assistShareNative: "Share",
    assistNote: "Desktop browsers (Windows/Mac/Linux) share instantly in view-only mode. You can also get assistance on iPhone & iPad using the VeroDesk iOS app; on Android, simply open Chrome to control any PC without installing an app.",
    downloadEyebrow: "Download the Host or App",
    downloadNotice: "Install VeroDesk Host by VEROLED on any Windows or Mac you want to control completely (mouse, multi-layout ScanCode keyboard, smart mobile auto-zoom on text fields with auto-restore after Enter, bidirectional clipboard, live PC Health telemetry, active glowing border with 1-click Disconnect, and Privacy Screen). On iPhone & iPad use the native VeroDesk app; on Android use Chrome directly.",
    downloadWin: "Windows",
    downloadWinSub: "1-Click App · EXE",
    downloadMac: "macOS",
    downloadMacSub: "Host DMG",
    downloadIos: "iPhone & iPad",
    downloadIosSub: "App Store ↗",
    winInstallSummary: "1-line Windows install / update (PowerShell)",
    macInstallSummary: "macOS installation (DMG or source)",
    sponsorTag: "Sponsor · Keeps VeroDesk free",
    sponsorZero: "Zero ads on remote screen",
    specTransport: "Transport",
    specCodec: "Video codec",
    specInput: "Keyboard input",
    specInputVal: "Native multi-layout ScanCode",
    specSecurity: "Access security",
    specSecurityVal: "New-user confirmation · Active border · Privacy Screen",
    val1Title: "No commercial-use blocks",
    val1Text: "No countdown timers, no forced disconnects, and no paywall popups for business use.",
    val2Title: "Transparent security on the assisted PC",
    val2Text: "Every new operator requires explicit approval; during sessions a glowing border shows active control with 1-click Disconnect and optional Privacy Screen.",
    val3Title: "Encrypted P2P at 60 fps",
    val3Text: "WebRTC DTLS/SRTP streaming with hardware H.264 encoding and live CPU, RAM, and disk health telemetry.",
    footerAlt: "AnyDesk Alternative",
    footerDownload: "Download Host",
    footerPrivacy: "Privacy & Support",
    summaryEyebrow: "Session ended",
    summaryTitle: "Connection safely closed",
    summaryReconnect: "Reconnect",
    summaryHome: "Back to Home",
    btnHealth: "PC Health",
    btnPrivacyScreen: "Privacy Screen",
    btnClipboard: "Clipboard",
    btnFullscreen: "Fullscreen",
    btnDisconnect: "Disconnect",
  },
  zh: {
    pageTitle: "VeroDesk — 免费 60 fps 浏览器 P2P 远程桌面控制",
    serverMode: "远程模式",
    loginGoogle: "使用 Google 登录",
    loginApple: "使用 Apple 登录",
    logout: "退出登录",
    devicesEyebrow: "一键快速访问",
    devicesTitle: "我的设备",
    refreshDevices: "刷新状态",
    addDeviceSummary: "+ 添加或编辑设备（ID 与自定义密码）",
    saveBtn: "保存",
    tabControl: "远程控制电脑",
    tabAssist: "请求远程协助",
    controlEyebrow: "无限制远程控制",
    controlH1: "直接通过浏览器连接任意电脑。",
    controlLead: "端到端加密 WebRTC 点对点连接，支持 GPU 硬件加速。无时长倒计时、无商用拦截、远程画面零广告。",
    codeLabel: "VeroDesk ID（9 位数字）",
    pinLabel: "访问密码 / PIN 码（可自定义）",
    pinPlaceholder: "选填",
    rememberLabel: "记住 ID 与密码，支持一键快速连接",
    advancedSummary: "信令服务器（高级设置）",
    connectBtn: "连接电脑",
    assistEyebrow: "按需协助 · 无需安装",
    assistH1: "仅在您授权时共享屏幕。",
    assistLead: "生成临时 ID 与 PIN 码：收到连接请求时您会立即收到通知，可自由选择仅授权本次会话或限时授权。",
    assistStatusIdle: "未启用",
    assistNotifyBtn: "开启浏览器通知",
    assistCodeLabel: "临时 ID（9 位数字）",
    assistPinLabel: "临时 PIN 码（6 位数字）",
    assistKeepId: "为此电脑保留固定 ID（避免每次重新输入）",
    assistToggleBtn: "启用协助代码",
    assistRegenBtn: "重新生成",
    assistCopyCreds: "复制 ID 与 PIN",
    assistShareLabel: "分享邀请",
    assistShareNative: "分享",
    assistNote: "桌面浏览器（Windows/Mac/Linux）支持即开即用的屏幕共享（仅观看）。如需在 iPhone/iPad 上获取协助，请使用 App Store 中的 VeroDesk 应用；在 Android 上直接打开 Chrome 即可控制任意电脑，无需安装。",
    downloadEyebrow: "下载受控端或应用",
    downloadNotice: "在需要完整远程控制的 Windows 或 Mac 电脑上安装 VEROLED 官方 VeroDesk Host（支持鼠标、多布局 ScanCode 键盘、双向剪贴板、实时电脑健康监测、带一键断开的边框提示、新用户强制确认与隐私黑屏）。iPhone 和 iPad 可使用原生 VeroDesk 应用；Android 直接使用 Chrome 浏览器即可。",
    downloadWin: "Windows",
    downloadWinSub: "一键应用 · EXE",
    downloadMac: "macOS",
    downloadMacSub: "主机 DMG",
    downloadIos: "iPhone / iPad",
    downloadIosSub: "App Store ↗",
    winInstallSummary: "Windows 一行命令安装 / 更新 (PowerShell)",
    macInstallSummary: "macOS 安装说明（DMG 或源码）",
    sponsorTag: "赞助展示 · 让 VeroDesk 保持免费",
    sponsorZero: "远程操作画面零广告",
    specTransport: "传输协议",
    specCodec: "视频编码",
    specInput: "键盘输入",
    specInputVal: "原生多布局 ScanCode",
    specSecurity: "访问安全",
    specSecurityVal: "新用户确认 · 运行边框提示 · 隐私黑屏",
    val1Title: "无商用限制拦截",
    val1Text: "无等待倒计时、无强制断线，也不针对办公或商用场景弹出拦截提示。",
    val2Title: "受控端透明安全防护",
    val2Text: "每位新操作者连接均需明确确认；会话期间屏幕边框实时亮起，支持一键断开与可选隐私黑屏。",
    val3Title: "60 fps 加密 P2P 串流",
    val3Text: "基于 WebRTC DTLS/SRTP 的硬件 H.264 编码串流，并实时监测 CPU、内存与磁盘状态。",
    footerAlt: "AnyDesk 替代方案",
    footerDownload: "下载受控端",
    footerPrivacy: "隐私与支持",
    summaryEyebrow: "会话已结束",
    summaryTitle: "连接已安全断开",
    summaryReconnect: "重新连接",
    summaryHome: "返回首页",
    btnHealth: "电脑状态",
    btnPrivacyScreen: "隐私黑屏",
    btnClipboard: "剪贴板",
    btnFullscreen: "全屏",
    btnDisconnect: "断开连接",
  },
  ar: {
    pageTitle: "VeroDesk — تحكم عن بُعد مجاني بلا حدود، بديل AnyDesk",
    serverMode: "الوضع عن بُعد",
    loginGoogle: "تسجيل الدخول عبر Google",
    loginApple: "تسجيل الدخول عبر Apple",
    logout: "تسجيل الخروج",
    devicesEyebrow: "وصول سريع بنقرة واحدة",
    devicesTitle: "أجهزتي",
    refreshDevices: "تحديث الحالة",
    addDeviceSummary: "+ إضافة أو تعديل جهاز (المعرّف وكلمة المرور)",
    saveBtn: "حفظ",
    tabControl: "التحكم في كمبيوتر",
    tabAssist: "طلب مساعدة",
    controlEyebrow: "تحكم عن بُعد بلا قيود",
    controlH1: "اتصل بأي جهاز كمبيوتر مباشرة من المتصفح.",
    controlLead: "اتصال WebRTC مشفّر من طرف إلى طرف بتسريع عتادي. بلا مؤقت، بلا حظر للاستخدام التجاري، وبلا إعلانات فوق شاشة التحكم.",
    codeLabel: "معرّف VeroDesk (9 أرقام)",
    pinLabel: "كلمة المرور / رمز PIN (اختياري)",
    pinPlaceholder: "اختياري",
    rememberLabel: "حفظ المعرّف وكلمة المرور للوصول السريع بنقرة واحدة",
    advancedSummary: "خادم الإشارة (إعدادات متقدمة)",
    connectBtn: "الاتصال بالكمبيوتر",
    assistEyebrow: "مساعدة فورية · بدون تثبيت",
    assistH1: "شارك شاشتك فقط عند موافقتك.",
    assistLead: "أنشئ معرّفًا ورمز PIN مؤقتَين: عند وصول طلب دعم يصلك تنبيه وتقرر السماح لهذه الجلسة فقط أو لمدة محددة.",
    assistStatusIdle: "غير نشط",
    assistNotifyBtn: "تفعيل تنبيهات المتصفح",
    assistCodeLabel: "المعرّف المؤقت (9 أرقام)",
    assistPinLabel: "رمز PIN المؤقت (6 أرقام)",
    assistKeepId: "الاحتفاظ بمعرّف ثابت لهذا الجهاز لتجنب إعادة إدخاله كل مرة",
    assistToggleBtn: "تفعيل رمز المساعدة",
    assistRegenBtn: "إعادة توليد",
    assistCopyCreds: "نسخ المعرّف وPIN",
    assistShareLabel: "مشاركة الدعوة",
    assistShareNative: "مشاركة",
    assistNote: "من متصفح الكمبيوتر (Windows/Mac/Linux) تتم المشاركة فورًا (للمشاهدة فقط). يمكنك أيضًا طلب المساعدة على iPhone وiPad عبر تطبيق VeroDesk؛ وعلى Android يكفي متصفح Chrome للتحكم بأي كمبيوتر دون تثبيت.",
    downloadEyebrow: "تنزيل المضيف أو التطبيق",
    downloadNotice: "ثبّت VeroDesk Host من VEROLED على جهاز Windows أو Mac للتحكم الكامل (الفأرة، لوحة مفاتيح ScanCode متعددة اللغات، الحافظة ثنائية الاتجاه، مراقبة صحة الجهاز، الإطار النشط مع زر فصل بنقرة واحدة، تأكيد المستخدمين الجدد وشاشة الخصوصية). على iPhone وiPad استخدم تطبيق VeroDesk، وعلى Android يكفي Chrome.",
    downloadWin: "Windows",
    downloadWinSub: "تطبيق فوري · EXE",
    downloadMac: "macOS",
    downloadMacSub: "DMG",
    downloadIos: "iPhone وiPad",
    downloadIosSub: "App Store ↗",
    winInstallSummary: "تثبيت / تحديث بسطر واحد على Windows (PowerShell)",
    macInstallSummary: "التثبيت على macOS (DMG أو المصدر)",
    sponsorTag: "الراعي · يُبقي VeroDesk مجانيًا",
    sponsorZero: "صفر إعلانات على الشاشة البعيدة",
    specTransport: "النقل",
    specCodec: "ترميز الفيديو",
    specInput: "إدخال لوحة المفاتيح",
    specInputVal: "ScanCode أصلي متعدد التخطيطات",
    specSecurity: "أمان الوصول",
    specSecurityVal: "تأكيد المستخدمين الجدد · إطار نشط · شاشة الخصوصية",
    val1Title: "بلا قيود للاستخدام التجاري",
    val1Text: "لا مؤقت انتظار، لا قطع قسري للاتصال، ولا رسائل حظر عند الاستخدام المهني.",
    val2Title: "أمان شفاف على الجهاز المُساعد",
    val2Text: "يتطلب كل مستخدم جديد موافقة صريحة؛ وأثناء الجلسة يوضح إطار مضيء التحكم النشط مع فصل بنقرة واحدة وشاشة خصوصية اختيارية.",
    val3Title: "بث P2P مشفّر بسرعة 60 إطارًا/ث",
    val3Text: "بث WebRTC DTLS/SRTP بترميز H.264 عتادي ومراقبة مباشرة للمعالج والذاكرة والأقراص.",
    footerAlt: "بديل AnyDesk",
    footerDownload: "تنزيل Host",
    footerPrivacy: "الخصوصية والدعم",
    summaryEyebrow: "انتهت الجلسة",
    summaryTitle: "تم إغلاق الاتصال بأمان",
    summaryReconnect: "إعادة الاتصال",
    summaryHome: "العودة للرئيسية",
    btnHealth: "حالة الجهاز",
    btnPrivacyScreen: "شاشة الخصوصية",
    btnClipboard: "الحافظة",
    btnFullscreen: "ملء الشاشة",
    btnDisconnect: "قطع الاتصال",
  },
};

export function detectLang() {
  try {
    const q = new URLSearchParams(location.search).get("lang");
    if (q) {
      const low = q.toLowerCase();
      const norm = low.startsWith("zh") || low === "cn" ? "zh" : low;
      if (SUPPORTED.includes(norm)) {
        localStorage.setItem(STORAGE_KEY, norm);
        return norm;
      }
    }
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && SUPPORTED.includes(saved)) return saved;
  } catch {
    // ignore storage errors
  }
  const nav = (navigator.language || "it").toLowerCase();
  if (nav.startsWith("zh")) return "zh";
  if (nav.startsWith("ar")) return "ar";
  if (nav.startsWith("it")) return "it";
  return "en";
}

export function applyLang(lang) {
  const code = SUPPORTED.includes(lang) ? lang : "it";
  const t = DICT[code];
  document.documentElement.lang = code === "zh" ? "zh-Hans" : code;
  document.documentElement.dir = code === "ar" ? "rtl" : "ltr";
  document.title = t.pageTitle;

  document.querySelectorAll("[data-i18n]").forEach((el) => {
    const key = el.getAttribute("data-i18n");
    if (key && t[key] !== undefined) {
      el.textContent = t[key];
    }
  });

  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
    const key = el.getAttribute("data-i18n-placeholder");
    if (key && t[key] !== undefined) {
      el.setAttribute("placeholder", t[key]);
    }
  });

  document.querySelectorAll("[data-lang-btn]").forEach((btn) => {
    const isActive = btn.getAttribute("data-lang-btn") === code;
    btn.classList.toggle("is-active", isActive);
    btn.setAttribute("aria-pressed", String(isActive));
  });

  try {
    localStorage.setItem(STORAGE_KEY, code);
  } catch {
    // ignore
  }
  return code;
}

export function initI18n() {
  const current = applyLang(detectLang());
  document.querySelectorAll("[data-lang-btn]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const target = btn.getAttribute("data-lang-btn");
      if (target) applyLang(target);
    });
  });
  return current;
}
