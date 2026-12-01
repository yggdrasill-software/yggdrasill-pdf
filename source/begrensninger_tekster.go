package main

// «Kjente begrensninger» nederst i Om-vinduet, på alle 18 språk. Ærlig og nøkternt,
// uten å love datoer (tekst fra «Styring\Kjente svakheter og planer.md»).
// Passordbeskyttede PDF-er kan åpnes fra 1.9.1, så det punktet er tatt ut.

var limitsTexts = map[string]string{
	"nb": "Kjente begrensninger: programmet er ikke digitalt signert ennå, så Windows kan advare første gang. Leseren kan ikke søke i tekst eller fylle ut skjemaer. Vi retter meldte feil først, og vurderer tekstsøk og signering, uten å love noen dato.",
	"en": "Known limitations: the program is not digitally signed yet, so Windows may warn the first time. The reader can't search text or fill in forms. We fix reported bugs first, and are considering text search and code signing, without promising dates.",
	"sv": "Kända begränsningar: programmet är inte digitalt signerat ännu, så Windows kan varna första gången. Läsaren kan inte söka i text eller fylla i formulär. Vi rättar rapporterade fel först och överväger textsökning och signering, utan att lova något datum.",
	"da": "Kendte begrænsninger: programmet er ikke digitalt signeret endnu, så Windows kan advare første gang. Læseren kan ikke søge i tekst eller udfylde formularer. Vi retter rapporterede fejl først og overvejer tekstsøgning og signering, uden at love nogen dato.",
	"fi": "Tunnetut rajoitukset: ohjelmaa ei ole vielä allekirjoitettu digitaalisesti, joten Windows voi varoittaa ensimmäisellä kerralla. Lukija ei osaa hakea tekstiä tai täyttää lomakkeita. Korjaamme ilmoitetut virheet ensin ja harkitsemme tekstihakua ja allekirjoitusta lupaamatta päivämääriä.",
	"de": "Bekannte Einschränkungen: Das Programm ist noch nicht digital signiert, daher kann Windows beim ersten Start warnen. Der Reader kann keinen Text durchsuchen oder Formulare ausfüllen. Wir beheben zuerst gemeldete Fehler und erwägen Textsuche und Signierung, ohne Termine zu versprechen.",
	"fr": "Limites connues : le programme n'est pas encore signé numériquement, Windows peut donc afficher un avertissement la première fois. Le lecteur ne peut ni rechercher du texte ni remplir des formulaires. Nous corrigeons d'abord les bugs signalés et envisageons la recherche de texte et la signature, sans promettre de date.",
	"es": "Limitaciones conocidas: el programa aún no está firmado digitalmente, así que Windows puede avisar la primera vez. El lector no puede buscar texto ni rellenar formularios. Primero corregimos los errores notificados y estamos considerando la búsqueda de texto y la firma, sin prometer fechas.",
	"pt": "Limitações conhecidas: o programa ainda não tem assinatura digital, então o Windows pode avisar na primeira vez. O leitor não pesquisa texto nem preenche formulários. Corrigimos primeiro os erros relatados e estamos considerando a pesquisa de texto e a assinatura, sem prometer datas.",
	"it": "Limiti noti: il programma non è ancora firmato digitalmente, quindi Windows può mostrare un avviso la prima volta. Il lettore non può cercare testo né compilare moduli. Correggiamo prima i bug segnalati e stiamo valutando la ricerca di testo e la firma, senza promettere date.",
	"nl": "Bekende beperkingen: het programma is nog niet digitaal ondertekend, dus Windows kan de eerste keer een waarschuwing geven. De lezer kan niet in tekst zoeken of formulieren invullen. We lossen eerst gemelde fouten op en overwegen zoeken in tekst en ondertekening, zonder een datum te beloven.",
	"pl": "Znane ograniczenia: program nie jest jeszcze podpisany cyfrowo, więc Windows może ostrzec przy pierwszym uruchomieniu. Czytnik nie wyszukuje tekstu ani nie wypełnia formularzy. Najpierw poprawiamy zgłoszone błędy i rozważamy wyszukiwanie tekstu oraz podpisywanie, bez obiecywania terminów.",
	"tr": "Bilinen sınırlamalar: program henüz dijital olarak imzalanmadı, bu yüzden Windows ilk seferde uyarı verebilir. Okuyucu metin arayamaz veya form dolduramaz. Önce bildirilen hataları düzeltiyoruz; metin arama ve imzalamayı tarih vermeden değerlendiriyoruz.",
	"uk": "Відомі обмеження: програма ще не має цифрового підпису, тому Windows може попередити під час першого запуску. Переглядач не вміє шукати текст чи заповнювати форми. Спершу ми виправляємо повідомлені помилки й розглядаємо пошук тексту та підписування, не обіцяючи жодних дат.",
	"ru": "Известные ограничения: программа пока не имеет цифровой подписи, поэтому Windows может предупредить при первом запуске. Читалка не умеет искать текст и заполнять формы. Сначала мы исправляем присланные ошибки и рассматриваем поиск по тексту и подпись, не обещая сроков.",
	"zh": "已知限制：本程序尚未进行数字签名，因此 Windows 首次运行时可能会发出警告。阅读器不能搜索文本或填写表单。我们会先修复用户报告的错误，并在考虑文本搜索和代码签名，但不承诺任何日期。",
	"ja": "既知の制限: このプログラムはまだデジタル署名されていないため、初回に Windows が警告することがあります。リーダーではテキスト検索やフォーム入力ができません。報告されたバグの修正を優先し、テキスト検索とコード署名を検討していますが、時期はお約束しません。",
	"ko": "알려진 제한 사항: 프로그램에 아직 디지털 서명이 없어 처음 실행할 때 Windows가 경고할 수 있습니다. 리더에서 텍스트 검색이나 양식 작성은 할 수 없습니다. 보고된 버그를 먼저 고치고 있으며, 텍스트 검색과 코드 서명을 검토하고 있지만 날짜는 약속하지 않습니다.",
}

func init() {
	for i := range languages {
		if v, ok := limitsTexts[languages[i].Code]; ok {
			languages[i].Text["about.limits"] = v
		}
	}
}
