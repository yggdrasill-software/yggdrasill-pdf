package main

// Endringsloggen for tidligere publiserte versjoner av Yggdrasill PDF, på alle 18 språk
// (vises i «Hva er nytt – alle versjoner»). Rekkefølge: 1.8, 1.7.

var oldNewsKeys = []string{"news.v18", "news.v17"}

var oldNewsTexts = map[string][]string{
	"nb": {"• Om-vinduet med versjon, dato og litt om Yggdrasill.\n• 18 språk, de samme som i Yggdrasill Zip (nytt: tyrkisk, russisk, japansk og koreansk).\n• «Zip-fil» komprimerer PDF-en først, så zip-fila blir mindre.",
		"• Første versjon: slå sammen, del opp, roter, slett og hent ut sider, komprimer PDF og gjør bilder om til PDF.\n• Innebygd PDF-leser med zoom og bla.\n• Pakk til zip med Yggdrasill Zip, send tilbakemelding og se etter oppdateringer fra programmet.\n• 14 språk og lys/mørk modus."},
	"en": {"• About window with version, date and a little about Yggdrasill.\n• 18 languages, the same as Yggdrasill Zip (new: Turkish, Russian, Japanese and Korean).\n• “Zip file” compresses the PDF first, so the zip file gets smaller.",
		"• First version: merge, split, rotate, delete and extract pages, compress PDFs and turn images into PDF.\n• Built-in PDF reader with zoom and page browsing.\n• Pack to zip with Yggdrasill Zip, send feedback and check for updates from the program.\n• 14 languages and light/dark mode."},
	"sv": {"• Om-fönster med version, datum och lite om Yggdrasill.\n• 18 språk, samma som i Yggdrasill Zip (nytt: turkiska, ryska, japanska och koreanska).\n• ”Zip-fil” komprimerar PDF:en först, så att zip-filen blir mindre.",
		"• Första versionen: slå ihop, dela upp, rotera, ta bort och extrahera sidor, komprimera PDF och gör bilder till PDF.\n• Inbyggd PDF-läsare med zoom och bläddring.\n• Packa till zip med Yggdrasill Zip, skicka feedback och sök efter uppdateringar i programmet.\n• 14 språk och ljust/mörkt läge."},
	"da": {"• Om-vindue med version, dato og lidt om Yggdrasill.\n• 18 sprog, de samme som i Yggdrasill Zip (nyt: tyrkisk, russisk, japansk og koreansk).\n• »Zip-fil« komprimerer PDF'en først, så zip-filen bliver mindre.",
		"• Første version: flet, opdel, rotér, slet og udtræk sider, komprimér PDF og lav billeder om til PDF.\n• Indbygget PDF-læser med zoom og bladring.\n• Pak til zip med Yggdrasill Zip, send feedback og søg efter opdateringer fra programmet.\n• 14 sprog og lys/mørk tilstand."},
	"fi": {"• Tietoja-ikkuna, jossa versio, päivämäärä ja vähän Yggdrasillista.\n• 18 kieltä, samat kuin Yggdrasill Zipissä (uutta: turkki, venäjä, japani ja korea).\n• ”Zip-tiedosto” pakkaa PDF:n ensin, joten zip-tiedostosta tulee pienempi.",
		"• Ensimmäinen versio: yhdistä, jaa, käännä, poista ja irrota sivuja, pakkaa PDF ja muunna kuvat PDF:ksi.\n• Sisäänrakennettu PDF-lukija, jossa zoomaus ja selaus.\n• Pakkaa zip-tiedostoksi Yggdrasill Zipillä, lähetä palautetta ja tarkista päivitykset ohjelmasta.\n• 14 kieltä sekä vaalea ja tumma tila."},
	"de": {"• Info-Fenster mit Version, Datum und etwas über Yggdrasill.\n• 18 Sprachen, dieselben wie in Yggdrasill Zip (neu: Türkisch, Russisch, Japanisch und Koreanisch).\n• „Zip-Datei“ komprimiert das PDF zuerst, damit die Zip-Datei kleiner wird.",
		"• Erste Version: Seiten zusammenfügen, aufteilen, drehen, löschen und extrahieren, PDFs komprimieren und Bilder in PDF umwandeln.\n• Eingebauter PDF-Reader mit Zoom und Blättern.\n• Mit Yggdrasill Zip zippen, Feedback senden und im Programm nach Updates suchen.\n• 14 Sprachen und heller/dunkler Modus."},
	"fr": {"• Fenêtre À propos avec la version, la date et quelques mots sur Yggdrasill.\n• 18 langues, les mêmes que dans Yggdrasill Zip (nouveau : turc, russe, japonais et coréen).\n• « Fichier zip » compresse d'abord le PDF, pour un fichier zip plus petit.",
		"• Première version : fusionner, diviser, pivoter, supprimer et extraire des pages, compresser des PDF et convertir des images en PDF.\n• Lecteur PDF intégré avec zoom et défilement des pages.\n• Compresser en zip avec Yggdrasill Zip, envoyer des commentaires et rechercher des mises à jour depuis le programme.\n• 14 langues et mode clair/sombre."},
	"es": {"• Ventana Acerca de con la versión, la fecha y un poco sobre Yggdrasill.\n• 18 idiomas, los mismos que en Yggdrasill Zip (nuevos: turco, ruso, japonés y coreano).\n• «Archivo zip» comprime primero el PDF para que el zip sea más pequeño.",
		"• Primera versión: unir, dividir, girar, eliminar y extraer páginas, comprimir PDF y convertir imágenes en PDF.\n• Lector de PDF integrado con zoom y paso de páginas.\n• Comprimir en zip con Yggdrasill Zip, enviar comentarios y buscar actualizaciones desde el programa.\n• 14 idiomas y modo claro/oscuro."},
	"pt": {"• Janela Sobre com versão, data e um pouco sobre o Yggdrasill.\n• 18 idiomas, os mesmos do Yggdrasill Zip (novos: turco, russo, japonês e coreano).\n• “Arquivo zip” comprime o PDF primeiro, para o zip ficar menor.",
		"• Primeira versão: juntar, dividir, girar, excluir e extrair páginas, comprimir PDF e transformar imagens em PDF.\n• Leitor de PDF embutido com zoom e navegação entre páginas.\n• Compactar em zip com o Yggdrasill Zip, enviar comentários e procurar atualizações pelo programa.\n• 14 idiomas e modo claro/escuro."},
	"it": {"• Finestra Informazioni con versione, data e qualche parola su Yggdrasill.\n• 18 lingue, le stesse di Yggdrasill Zip (nuove: turco, russo, giapponese e coreano).\n• «File zip» comprime prima il PDF, così il file zip è più piccolo.",
		"• Prima versione: unisci, dividi, ruota, elimina ed estrai pagine, comprimi PDF e trasforma immagini in PDF.\n• Lettore PDF integrato con zoom e sfoglio delle pagine.\n• Comprimi in zip con Yggdrasill Zip, invia commenti e cerca aggiornamenti dal programma.\n• 14 lingue e modalità chiara/scura."},
	"nl": {"• Venster Over met versie, datum en iets over Yggdrasill.\n• 18 talen, dezelfde als in Yggdrasill Zip (nieuw: Turks, Russisch, Japans en Koreaans).\n• ‘Zip-bestand’ comprimeert de pdf eerst, zodat het zip-bestand kleiner wordt.",
		"• Eerste versie: pagina's samenvoegen, splitsen, draaien, verwijderen en uitpakken, pdf's comprimeren en afbeeldingen omzetten naar pdf.\n• Ingebouwde pdf-lezer met zoomen en bladeren.\n• Inpakken als zip met Yggdrasill Zip, feedback sturen en vanuit het programma controleren op updates.\n• 14 talen en lichte/donkere modus."},
	"pl": {"• Okno O programie z wersją, datą i kilkoma słowami o Yggdrasill.\n• 18 języków, te same co w Yggdrasill Zip (nowe: turecki, rosyjski, japoński i koreański).\n• „Plik zip” najpierw kompresuje PDF, więc plik zip jest mniejszy.",
		"• Pierwsza wersja: łączenie, dzielenie, obracanie, usuwanie i wyodrębnianie stron, kompresja PDF i zamiana obrazów na PDF.\n• Wbudowany czytnik PDF z powiększaniem i przewijaniem stron.\n• Pakowanie do zip w Yggdrasill Zip, wysyłanie opinii i sprawdzanie aktualizacji z programu.\n• 14 języków i tryb jasny/ciemny."},
	"tr": {"• Sürüm, tarih ve Yggdrasill hakkında biraz bilgi içeren Hakkında penceresi.\n• Yggdrasill Zip ile aynı 18 dil (yeni: Türkçe, Rusça, Japonca ve Korece).\n• “Zip dosyası” önce PDF'yi sıkıştırır, böylece zip dosyası küçülür.",
		"• İlk sürüm: sayfaları birleştirme, bölme, döndürme, silme ve ayıklama, PDF sıkıştırma ve resimleri PDF'ye dönüştürme.\n• Yakınlaştırma ve sayfa gezinmeli yerleşik PDF okuyucu.\n• Yggdrasill Zip ile zip'leme, geri bildirim gönderme ve programdan güncelleme denetleme.\n• 14 dil ve açık/koyu mod."},
	"uk": {"• Вікно «Про програму» з версією, датою та кількома словами про Yggdrasill.\n• 18 мов, ті самі, що в Yggdrasill Zip (нові: турецька, російська, японська й корейська).\n• «Zip-файл» спершу стискає PDF, тож zip-файл стає меншим.",
		"• Перша версія: об'єднання, поділ, поворот, видалення й вилучення сторінок, стиснення PDF і перетворення зображень на PDF.\n• Вбудований переглядач PDF із масштабуванням і гортанням сторінок.\n• Пакування в zip через Yggdrasill Zip, надсилання відгуків і перевірка оновлень із програми.\n• 14 мов і світлий/темний режим."},
	"ru": {"• Окно «О программе» с версией, датой и парой слов о Yggdrasill.\n• 18 языков, те же, что в Yggdrasill Zip (новые: турецкий, русский, японский и корейский).\n• «Zip-файл» сначала сжимает PDF, поэтому zip-файл получается меньше.",
		"• Первая версия: объединение, разделение, поворот, удаление и извлечение страниц, сжатие PDF и превращение изображений в PDF.\n• Встроенная читалка PDF с масштабом и листанием страниц.\n• Упаковка в zip через Yggdrasill Zip, отправка отзывов и проверка обновлений из программы.\n• 14 языков и светлая/тёмная тема."},
	"zh": {"• “关于”窗口，显示版本、日期和一些关于 Yggdrasill 的介绍。\n• 18 种语言，与 Yggdrasill Zip 相同（新增：土耳其语、俄语、日语和韩语）。\n• “Zip 文件”会先压缩 PDF，使 zip 文件更小。",
		"• 第一个版本：合并、拆分、旋转、删除和提取页面，压缩 PDF，以及将图片转为 PDF。\n• 内置 PDF 阅读器，可缩放和翻页。\n• 通过 Yggdrasill Zip 打包为 zip，在程序中发送反馈和检查更新。\n• 14 种语言和浅色/深色模式。"},
	"ja": {"• バージョン、日付、Yggdrasill について少し紹介するバージョン情報ウィンドウ。\n• Yggdrasill Zip と同じ 18 言語（新規: トルコ語、ロシア語、日本語、韓国語）。\n• 「Zip ファイル」は先に PDF を圧縮するので、zip ファイルが小さくなります。",
		"• 最初のバージョン: ページの結合・分割・回転・削除・抽出、PDF の圧縮、画像の PDF 変換。\n• ズームとページ移動ができる PDF リーダーを内蔵。\n• Yggdrasill Zip で zip に圧縮、フィードバックの送信、プログラムからの更新確認。\n• 14 言語とライト/ダーク モード。"},
	"ko": {"• 버전, 날짜, Yggdrasill 소개가 담긴 정보 창.\n• Yggdrasill Zip과 같은 18개 언어(새로 추가: 터키어, 러시아어, 일본어, 한국어).\n• 'Zip 파일'은 PDF를 먼저 압축하므로 zip 파일이 더 작아집니다.",
		"• 첫 번째 버전: 페이지 병합, 분할, 회전, 삭제, 추출, PDF 압축, 이미지를 PDF로 변환.\n• 확대/축소와 페이지 넘기기가 되는 PDF 리더 내장.\n• Yggdrasill Zip으로 zip 압축, 피드백 보내기, 프로그램에서 업데이트 확인.\n• 14개 언어와 밝은/어두운 모드."},
}

func init() {
	for i := range languages {
		code := languages[i].Code
		if v, ok := oldNewsTexts[code]; ok {
			for k, key := range oldNewsKeys {
				languages[i].Text[key] = v[k]
			}
		}
		if v, ok := rollbackTexts[code]; ok { // rollback_texts.go (felles med Zip)
			for k, key := range rollbackKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
