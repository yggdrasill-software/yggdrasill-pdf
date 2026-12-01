package main

// Tekstene til søkelinjen i leseren (Ctrl+F), på alle 18 språk.
// Rekkefølge: hint i feltet, leser teksten (%d = prosent), feil, ingen tekst,
// ingen treff, treff (%d av %d), side (%d).

var findKeys = []string{"find.cue", "find.reading", "find.error", "find.noText", "find.none", "find.count", "find.page"}

var findTexts = map[string][]string{
	"nb": {"Søk i teksten …", "Leser teksten … %d %%", "Kunne ikke lese teksten i denne PDF-en.", "Ingen søkbar tekst (skannede sider er bare bilder).", "Ingen treff", "Treff %d av %d", "side %d"},
	"en": {"Search the text …", "Reading the text … %d %%", "Could not read the text in this PDF.", "No searchable text (scanned pages are only images).", "No matches", "Match %d of %d", "page %d"},
	"sv": {"Sök i texten …", "Läser texten … %d %%", "Kunde inte läsa texten i den här PDF-filen.", "Ingen sökbar text (skannade sidor är bara bilder).", "Inga träffar", "Träff %d av %d", "sida %d"},
	"da": {"Søg i teksten …", "Læser teksten … %d %%", "Kunne ikke læse teksten i denne PDF.", "Ingen søgbar tekst (scannede sider er kun billeder).", "Ingen resultater", "Resultat %d af %d", "side %d"},
	"fi": {"Hae tekstistä …", "Luetaan tekstiä … %d %%", "Tämän PDF:n tekstiä ei voitu lukea.", "Ei haettavaa tekstiä (skannatut sivut ovat pelkkiä kuvia).", "Ei osumia", "Osuma %d/%d", "sivu %d"},
	"de": {"Im Text suchen …", "Text wird gelesen … %d %%", "Der Text dieser PDF konnte nicht gelesen werden.", "Kein durchsuchbarer Text (gescannte Seiten sind nur Bilder).", "Keine Treffer", "Treffer %d von %d", "Seite %d"},
	"fr": {"Rechercher dans le texte …", "Lecture du texte … %d %%", "Impossible de lire le texte de ce PDF.", "Aucun texte consultable (les pages numérisées ne sont que des images).", "Aucun résultat", "Résultat %d sur %d", "page %d"},
	"es": {"Buscar en el texto …", "Leyendo el texto … %d %%", "No se pudo leer el texto de este PDF.", "No hay texto que buscar (las páginas escaneadas son solo imágenes).", "Sin resultados", "Resultado %d de %d", "página %d"},
	"pt": {"Pesquisar no texto …", "Lendo o texto … %d %%", "Não foi possível ler o texto deste PDF.", "Sem texto pesquisável (páginas digitalizadas são apenas imagens).", "Nenhum resultado", "Resultado %d de %d", "página %d"},
	"it": {"Cerca nel testo …", "Lettura del testo … %d %%", "Impossibile leggere il testo di questo PDF.", "Nessun testo ricercabile (le pagine scansionate sono solo immagini).", "Nessun risultato", "Risultato %d di %d", "pagina %d"},
	"nl": {"Zoeken in de tekst …", "Tekst lezen … %d %%", "Kan de tekst in deze pdf niet lezen.", "Geen doorzoekbare tekst (gescande pagina's zijn alleen afbeeldingen).", "Geen resultaten", "Resultaat %d van %d", "pagina %d"},
	"pl": {"Szukaj w tekście …", "Czytanie tekstu … %d %%", "Nie udało się odczytać tekstu z tego pliku PDF.", "Brak tekstu do przeszukania (zeskanowane strony to tylko obrazy).", "Brak wyników", "Wynik %d z %d", "strona %d"},
	"tr": {"Metinde ara …", "Metin okunuyor … %d %%", "Bu PDF'deki metin okunamadı.", "Aranabilir metin yok (taranmış sayfalar yalnızca resimdir).", "Sonuç yok", "Sonuç %d / %d", "sayfa %d"},
	"uk": {"Пошук у тексті …", "Читання тексту … %d %%", "Не вдалося прочитати текст цього PDF.", "Немає тексту для пошуку (скановані сторінки — лише зображення).", "Нічого не знайдено", "Збіг %d з %d", "сторінка %d"},
	"ru": {"Поиск в тексте …", "Чтение текста … %d %%", "Не удалось прочитать текст этого PDF.", "Нет текста для поиска (сканированные страницы — только изображения).", "Ничего не найдено", "Совпадение %d из %d", "страница %d"},
	"zh": {"在文本中搜索 …", "正在读取文本 … %d %%", "无法读取此 PDF 中的文本。", "没有可搜索的文本（扫描页面只是图像）。", "没有结果", "第 %d 个，共 %d 个", "第 %d 页"},
	"ja": {"テキストを検索 …", "テキストを読み込み中 … %d %%", "この PDF のテキストを読み込めませんでした。", "検索できるテキストがありません（スキャンしたページは画像のみです）。", "見つかりません", "%d / %d 件", "%d ページ"},
	"ko": {"텍스트 검색 …", "텍스트 읽는 중 … %d %%", "이 PDF의 텍스트를 읽을 수 없습니다.", "검색할 텍스트가 없습니다(스캔한 페이지는 이미지일 뿐입니다).", "결과 없음", "%d / %d개", "%d페이지"},
}

func init() {
	for i := range languages {
		if v, ok := findTexts[languages[i].Code]; ok {
			for k, key := range findKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
