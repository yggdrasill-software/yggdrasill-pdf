package main

// «Kjente begrensninger» nederst i Om-vinduet, på alle 18 språk. Ærlig og nøkternt,
// uten å love datoer (tekst fra «Styring\Kjente svakheter og planer.md»).
// Passordbeskyttede PDF-er kan åpnes fra 1.9.1, og tekstsøk kom i 1.10.1, så de punktene er tatt ut.

var limitsTexts = map[string]string{
	"nb": "Kjente begrensninger: programmet er ikke digitalt signert ennå, så Windows kan advare første gang. Leseren kan ikke fylle ut skjemaer, og skannede sider uten tekst kan ikke søkes i. Vi retter meldte feil først, og vurderer signering, uten å love noen dato.",
	"en": "Known limitations: the program is not digitally signed yet, so Windows may warn the first time. The reader can't fill in forms, and scanned pages without text can't be searched. We fix reported bugs first, and are considering code signing, without promising dates.",
	"sv": "Kända begränsningar: programmet är inte digitalt signerat ännu, så Windows kan varna första gången. Läsaren kan inte fylla i formulär, och skannade sidor utan text går inte att söka i. Vi rättar rapporterade fel först och överväger signering, utan att lova något datum.",
	"da": "Kendte begrænsninger: programmet er ikke digitalt signeret endnu, så Windows kan advare første gang. Læseren kan ikke udfylde formularer, og scannede sider uden tekst kan ikke søges i. Vi retter rapporterede fejl først og overvejer signering, uden at love nogen dato.",
	"fi": "Tunnetut rajoitukset: ohjelmaa ei ole vielä allekirjoitettu digitaalisesti, joten Windows voi varoittaa ensimmäisellä kerralla. Lukija ei osaa täyttää lomakkeita, eikä skannatuista sivuista ilman tekstiä voi hakea. Korjaamme ilmoitetut virheet ensin ja harkitsemme allekirjoitusta lupaamatta päivämääriä.",
	"de": "Bekannte Einschränkungen: Das Programm ist noch nicht digital signiert, daher kann Windows beim ersten Start warnen. Der Reader kann keine Formulare ausfüllen, und gescannte Seiten ohne Text lassen sich nicht durchsuchen. Wir beheben zuerst gemeldete Fehler und erwägen eine Signierung, ohne Termine zu versprechen.",
	"fr": "Limites connues : le programme n'est pas encore signé numériquement, Windows peut donc afficher un avertissement la première fois. Le lecteur ne peut pas remplir de formulaires, et les pages numérisées sans texte ne sont pas consultables. Nous corrigeons d'abord les bugs signalés et envisageons la signature, sans promettre de date.",
	"es": "Limitaciones conocidas: el programa aún no está firmado digitalmente, así que Windows puede avisar la primera vez. El lector no puede rellenar formularios, y en las páginas escaneadas sin texto no se puede buscar. Primero corregimos los errores notificados y estamos considerando la firma, sin prometer fechas.",
	"pt": "Limitações conhecidas: o programa ainda não tem assinatura digital, então o Windows pode avisar na primeira vez. O leitor não preenche formulários, e páginas digitalizadas sem texto não podem ser pesquisadas. Corrigimos primeiro os erros relatados e estamos considerando a assinatura, sem prometer datas.",
	"it": "Limiti noti: il programma non è ancora firmato digitalmente, quindi Windows può mostrare un avviso la prima volta. Il lettore non può compilare moduli, e nelle pagine scansionate senza testo non si può cercare. Correggiamo prima i bug segnalati e stiamo valutando la firma, senza promettere date.",
	"nl": "Bekende beperkingen: het programma is nog niet digitaal ondertekend, dus Windows kan de eerste keer een waarschuwing geven. De lezer kan geen formulieren invullen, en in gescande pagina's zonder tekst kun je niet zoeken. We lossen eerst gemelde fouten op en overwegen ondertekening, zonder een datum te beloven.",
	"pl": "Znane ograniczenia: program nie jest jeszcze podpisany cyfrowo, więc Windows może ostrzec przy pierwszym uruchomieniu. Czytnik nie wypełnia formularzy, a zeskanowanych stron bez tekstu nie da się przeszukiwać. Najpierw poprawiamy zgłoszone błędy i rozważamy podpisywanie, bez obiecywania terminów.",
	"tr": "Bilinen sınırlamalar: program henüz dijital olarak imzalanmadı, bu yüzden Windows ilk seferde uyarı verebilir. Okuyucu form dolduramaz ve metni olmayan taranmış sayfalarda arama yapılamaz. Önce bildirilen hataları düzeltiyoruz; imzalamayı tarih vermeden değerlendiriyoruz.",
	"uk": "Відомі обмеження: програма ще не має цифрового підпису, тому Windows може попередити під час першого запуску. Переглядач не вміє заповнювати форми, а в сканованих сторінках без тексту шукати не можна. Спершу ми виправляємо повідомлені помилки й розглядаємо підписування, не обіцяючи жодних дат.",
	"ru": "Известные ограничения: программа пока не имеет цифровой подписи, поэтому Windows может предупредить при первом запуске. Читалка не умеет заполнять формы, а в сканированных страницах без текста искать нельзя. Сначала мы исправляем присланные ошибки и рассматриваем подпись, не обещая сроков.",
	"zh": "已知限制：本程序尚未进行数字签名，因此 Windows 首次运行时可能会发出警告。阅读器不能填写表单，没有文本的扫描页面也无法搜索。我们会先修复用户报告的错误，并在考虑代码签名，但不承诺任何日期。",
	"ja": "既知の制限: このプログラムはまだデジタル署名されていないため、初回に Windows が警告することがあります。リーダーではフォーム入力ができず、テキストのないスキャンページは検索できません。報告されたバグの修正を優先し、コード署名を検討していますが、時期はお約束しません。",
	"ko": "알려진 제한 사항: 프로그램에 아직 디지털 서명이 없어 처음 실행할 때 Windows가 경고할 수 있습니다. 리더에서 양식 작성은 할 수 없고, 텍스트가 없는 스캔 페이지는 검색할 수 없습니다. 보고된 버그를 먼저 고치고 있으며, 코드 서명을 검토하고 있지만 날짜는 약속하지 않습니다.",
}

func init() {
	for i := range languages {
		if v, ok := limitsTexts[languages[i].Code]; ok {
			languages[i].Text["about.limits"] = v
		}
	}
}
