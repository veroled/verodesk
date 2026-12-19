package screenshot

import "strings"

var lingue = []string{"it", "en", "zh", "ar"}

// linguaSupportata accetta "it-IT", "zh-Hans-CN", "ar_EG"… e ripiega sull'inglese.
func linguaSupportata(l string) string {
	l = strings.ToLower(l)
	for _, c := range lingue {
		if l == c || strings.HasPrefix(l, c+"-") || strings.HasPrefix(l, c+"_") {
			return c
		}
	}
	return "en"
}

func testo(lingua, chiave string) string {
	for i, l := range lingue {
		if l == lingua {
			return testi[chiave][i]
		}
	}
	return testi[chiave][1]
}

// Ordine: IT, EN, 中文, AR.
var testi = map[string][4]string{
	"_lang": {"it", "en", "zh-Hans", "ar"},
	"_dir":  {"ltr", "ltr", "ltr", "rtl"},

	"m_schermo":  {"Cattura lo schermo", "Capture screen", "截取整个屏幕", "التقاط الشاشة"},
	"m_zona":     {"Cattura una zona", "Capture area", "截取区域", "التقاط منطقة"},
	"m_link":     {"Copia l'ultimo link", "Copy last link", "复制上一个链接", "نسخ آخر رابط"},
	"m_attesa":   {"Invia le immagini in attesa", "Send waiting images", "上传待发送的图片", "إرسال الصور المعلّقة"},
	"m_locale":   {"Mostra le immagini sul computer", "Show images on this computer", "显示本机上的图片", "عرض الصور على هذا الكمبيوتر"},
	"m_drive":    {"Apri la cartella su Google Drive", "Open Google Drive folder", "打开 Google Drive 文件夹", "فتح المجلد في Google Drive"},
	"m_collega":  {"Collega Google Drive…", "Connect Google Drive…", "连接 Google Drive…", "ربط Google Drive…"},
	"m_scollega": {"Scollega Google Drive", "Disconnect Google Drive", "断开 Google Drive", "إلغاء ربط Google Drive"},

	"invio":        {"Invio a Google Drive…", "Sending to Google Drive…", "正在上传到 Google Drive…", "جارٍ الإرسال إلى Google Drive…"},
	"copiata":      {"Immagine copiata negli appunti", "Image copied to clipboard", "图片已复制到剪贴板", "تم نسخ الصورة إلى الحافظة"},
	"appunti_no":   {"Immagine salvata, ma non copiata negli appunti", "Image saved, but not copied to the clipboard", "图片已保存，但未能复制到剪贴板", "تم حفظ الصورة ولكن لم تُنسخ إلى الحافظة"},
	"senza_drive":  {"Google Drive non è collegato. Una copia è in Immagini › VeroDesk.", "Google Drive is not connected. A copy is in Pictures › VeroDesk.", "尚未连接 Google Drive。副本保存在“图片 › VeroDesk”。", "لم يتم ربط Google Drive. توجد نسخة في الصور › VeroDesk."},
	"link_copiato": {"Link copiato negli appunti", "Link copied to clipboard", "链接已复制到剪贴板", "تم نسخ الرابط إلى الحافظة"},
	"link_privato": {"È su Google Drive, visibile solo a chi ha accesso.", "It's on Google Drive, visible only to people with access.", "已存入 Google Drive，仅有权限的人可以查看。", "الصورة في Google Drive ولا يراها إلا من لديه إذن."},
	"inviata":      {"Immagine salvata su Google Drive", "Image saved to Google Drive", "图片已保存到 Google Drive", "تم حفظ الصورة في Google Drive"},
	"inviate":      {"Immagini salvate su Google Drive", "Images saved to Google Drive", "图片已保存到 Google Drive", "تم حفظ الصور في Google Drive"},
	"link_menu":    {"Il link è nel menu: «Copia l'ultimo link».", "The link is in the menu: “Copy last link”.", "链接在菜单中：“复制上一个链接”。", "الرابط في القائمة: «نسخ آخر رابط»."},
	"salvata":      {"L'immagine è in Immagini › VeroDesk.", "The image is in Pictures › VeroDesk.", "图片保存在“图片 › VeroDesk”。", "الصورة في الصور › VeroDesk."},

	"invio_no":     {"Immagine non inviata a Google Drive", "Image not sent to Google Drive", "图片未上传到 Google Drive", "لم تُرسل الصورة إلى Google Drive"},
	"drive_no":     {"Cartella non disponibile", "Folder not available", "无法打开文件夹", "المجلد غير متاح"},
	"err_rete":     {"Manca la connessione a internet.", "No internet connection.", "没有网络连接。", "لا يوجد اتصال بالإنترنت."},
	"err_permesso": {"Google Drive va collegato di nuovo dal menu.", "Reconnect Google Drive from the menu.", "请从菜单重新连接 Google Drive。", "أعد ربط Google Drive من القائمة."},
	"err_spazio":   {"Lo spazio su Google Drive è finito.", "Google Drive storage is full.", "Google Drive 存储空间已满。", "امتلأت مساحة Google Drive."},
	"err_google":   {"Google Drive non ha risposto come previsto.", "Google Drive gave an unexpected response.", "Google Drive 返回了异常响应。", "لم يستجب Google Drive كما هو متوقع."},
	"err_tempo":    {"Tempo scaduto: riprova dal menu.", "Timed out: try again from the menu.", "已超时：请从菜单重试。", "انتهت المهلة: حاول مجددًا من القائمة."},

	"collegato":       {"Google Drive collegato", "Google Drive connected", "已连接 Google Drive", "تم ربط Google Drive"},
	"collegato_aiuto": {"Le immagini andranno nella cartella «Screenshot».", "Images will go to the “Screenshot” folder.", "图片将存入“Screenshot”文件夹。", "ستُحفظ الصور في مجلد «Screenshot»."},
	"collega_no":      {"Google Drive non collegato", "Google Drive not connected", "未能连接 Google Drive", "تعذّر ربط Google Drive"},
	"negato":          {"Permesso non concesso", "Permission not granted", "未授予权限", "لم يُمنح الإذن"},
	"negato_aiuto":    {"Gli screenshot restano negli appunti e in Immagini › VeroDesk.", "Screenshots stay in the clipboard and in Pictures › VeroDesk.", "截图仍会保存在剪贴板和“图片 › VeroDesk”。", "تبقى لقطات الشاشة في الحافظة وفي الصور › VeroDesk."},
	"non_configurato": {"Google Drive non è ancora disponibile in questa versione", "Google Drive is not available in this version yet", "此版本暂不支持 Google Drive", "Google Drive غير متاح بعد في هذا الإصدار"},
	"scollegato":      {"Google Drive scollegato", "Google Drive disconnected", "已断开 Google Drive", "تم إلغاء ربط Google Drive"},
	"scollegato_rete": {"Senza rete il permesso resta attivo nell'account Google: si toglie da myaccount.google.com.", "Offline, so the permission is still active in the Google Account: remove it at myaccount.google.com.", "当前离线，Google 账号中的授权仍有效：请在 myaccount.google.com 中移除。", "لا يوجد اتصال، لذا يبقى الإذن فعّالًا في حساب Google: أزِله من myaccount.google.com."},

	"cattura_no":       {"Cattura non riuscita", "Capture failed", "截图失败", "فشل الالتقاط"},
	"schermo_no":       {"VeroDesk non può vedere lo schermo", "VeroDesk can't see the screen", "VeroDesk 无法读取屏幕", "لا يستطيع VeroDesk رؤية الشاشة"},
	"schermo_no_aiuto": {"Impostazioni di Sistema › Privacy e sicurezza › Registrazione schermo.", "System Settings › Privacy & Security › Screen Recording.", "系统设置 › 隐私与安全性 › 屏幕录制。", "إعدادات النظام › الخصوصية والأمن › تسجيل الشاشة."},
	"tasti_occupati":   {"Scorciatoia già usata da un altro programma", "Shortcut already used by another app", "快捷键已被其他程序占用", "الاختصار مستخدم في تطبيق آخر"},

	"pagina_ok": {"Fatto. Puoi chiudere questa pagina e tornare a VeroDesk.", "Done. You can close this page and go back to VeroDesk.", "完成。您可以关闭此页面并返回 VeroDesk。", "تم. يمكنك إغلاق هذه الصفحة والعودة إلى VeroDesk."},
	"pagina_no": {"Permesso non concesso. Puoi chiudere questa pagina.", "Permission not granted. You can close this page.", "未授予权限。您可以关闭此页面。", "لم يُمنح الإذن. يمكنك إغلاق هذه الصفحة."},
}
