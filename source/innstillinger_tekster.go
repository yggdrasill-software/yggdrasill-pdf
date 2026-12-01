package main

// Tekstene til «⚙ Innstillinger», på alle 18 språk.
// Rekkefølge: knapp, tittel, e-postprogram, skrivere, forklaring.

var innstKeys = []string{"btn.settings", "set.title", "set.mail", "set.printers", "set.hint"}

var innstTekster = map[string][]string{
	"nb": {"⚙  Innstillinger", "Innstillinger", "✉  Velg e-postprogram (i Windows)…", "🖨  Skrivere og standardskriver (i Windows)…",
		"«Skriv ut» bruker skriverne i Windows. Knappen over åpner Windows' innstillinger for skrivere."},
	"en": {"⚙  Settings", "Settings", "✉  Choose email program (in Windows)…", "🖨  Printers and default printer (in Windows)…",
		"“Print” uses the printers in Windows. The button above opens Windows' printer settings."},
	"sv": {"⚙  Inställningar", "Inställningar", "✉  Välj e-postprogram (i Windows)…", "🖨  Skrivare och standardskrivare (i Windows)…",
		"”Skriv ut” använder skrivarna i Windows. Knappen ovan öppnar Windows skrivarinställningar."},
	"da": {"⚙  Indstillinger", "Indstillinger", "✉  Vælg e-mailprogram (i Windows)…", "🖨  Printere og standardprinter (i Windows)…",
		"»Udskriv« bruger printerne i Windows. Knappen ovenfor åbner Windows' printerindstillinger."},
	"fi": {"⚙  Asetukset", "Asetukset", "✉  Valitse sähköpostiohjelma (Windowsissa)…", "🖨  Tulostimet ja oletustulostin (Windowsissa)…",
		"”Tulosta” käyttää Windowsin tulostimia. Yllä oleva painike avaa Windowsin tulostinasetukset."},
	"de": {"⚙  Einstellungen", "Einstellungen", "✉  E-Mail-Programm wählen (in Windows)…", "🖨  Drucker und Standarddrucker (in Windows)…",
		"„Drucken“ verwendet die Drucker in Windows. Die Schaltfläche oben öffnet die Druckereinstellungen von Windows."},
	"fr": {"⚙  Réglages", "Réglages", "✉  Choisir le programme de messagerie (dans Windows)…", "🖨  Imprimantes et imprimante par défaut (dans Windows)…",
		"« Imprimer » utilise les imprimantes de Windows. Le bouton ci-dessus ouvre les paramètres d'imprimante de Windows."},
	"es": {"⚙  Ajustes", "Ajustes", "✉  Elegir programa de correo (en Windows)…", "🖨  Impresoras e impresora predeterminada (en Windows)…",
		"«Imprimir» usa las impresoras de Windows. El botón de arriba abre la configuración de impresoras de Windows."},
	"pt": {"⚙  Configurações", "Configurações", "✉  Escolher programa de e-mail (no Windows)…", "🖨  Impressoras e impressora padrão (no Windows)…",
		"“Imprimir” usa as impressoras do Windows. O botão acima abre as configurações de impressora do Windows."},
	"it": {"⚙  Impostazioni", "Impostazioni", "✉  Scegli il programma di posta (in Windows)…", "🖨  Stampanti e stampante predefinita (in Windows)…",
		"«Stampa» usa le stampanti di Windows. Il pulsante qui sopra apre le impostazioni delle stampanti di Windows."},
	"nl": {"⚙  Instellingen", "Instellingen", "✉  E-mailprogramma kiezen (in Windows)…", "🖨  Printers en standaardprinter (in Windows)…",
		"'Afdrukken' gebruikt de printers in Windows. De knop hierboven opent de printerinstellingen van Windows."},
	"pl": {"⚙  Ustawienia", "Ustawienia", "✉  Wybierz program pocztowy (w Windows)…", "🖨  Drukarki i drukarka domyślna (w Windows)…",
		"„Drukuj” używa drukarek Windows. Przycisk powyżej otwiera ustawienia drukarek w Windows."},
	"uk": {"⚙  Налаштування", "Налаштування", "✉  Вибрати поштову програму (у Windows)…", "🖨  Принтери й типовий принтер (у Windows)…",
		"«Друк» використовує принтери Windows. Кнопка вище відкриває параметри принтерів Windows."},
	"zh": {"⚙  设置", "设置", "✉  选择邮件程序（在 Windows 中）…", "🖨  打印机和默认打印机（在 Windows 中）…",
		"“打印”使用 Windows 中的打印机。上面的按钮会打开 Windows 的打印机设置。"},
	"tr": {"⚙  Ayarlar", "Ayarlar", "✉  E-posta programını seç (Windows'ta)…", "🖨  Yazıcılar ve varsayılan yazıcı (Windows'ta)…",
		"“Yazdır”, Windows'taki yazıcıları kullanır. Yukarıdaki düğme Windows yazıcı ayarlarını açar."},
	"ru": {"⚙  Настройки", "Настройки", "✉  Выбрать почтовую программу (в Windows)…", "🖨  Принтеры и принтер по умолчанию (в Windows)…",
		"«Печать» использует принтеры Windows. Кнопка выше открывает параметры принтеров Windows."},
	"ja": {"⚙  設定", "設定", "✉  メールプログラムを選ぶ（Windows）…", "🖨  プリンターと既定のプリンター（Windows）…",
		"「印刷」は Windows のプリンターを使います。上のボタンで Windows のプリンター設定が開きます。"},
	"ko": {"⚙  설정", "설정", "✉  이메일 프로그램 선택(Windows)…", "🖨  프린터 및 기본 프린터(Windows)…",
		"'인쇄'는 Windows의 프린터를 사용합니다. 위 버튼은 Windows 프린터 설정을 엽니다."},
}

func init() {
	for i := range languages {
		if v, ok := innstTekster[languages[i].Code]; ok {
			for k, key := range innstKeys {
				languages[i].Text[key] = v[k]
			}
		}
		if v, ok := privacyUpdTexts[languages[i].Code]; ok {
			languages[i].Text["about.privacyUpd"] = v
		}
		if v, ok := setupUpdRec[languages[i].Code]; ok {
			languages[i].Text["setup.updRec"] = v
		}
		if v, ok := setupTexts[languages[i].Code]; ok { // velkomstvinduet (appsetup_texts.go)
			for k, key := range setupKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
