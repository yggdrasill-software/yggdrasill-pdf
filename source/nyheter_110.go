package main

// Flere punkter i «Hva er nytt» for 1.10, på alle 18 språk.
var news110Texts = map[string]string{
	"nb": "• Søk i Bibliotek og Bokmerker, «📚 Legg i bibliotek ▾» og «Husk lista til neste gang».\n• Fremdriftslinje mens programmet jobber, og rullefelt i ⚙ Innstillinger på små skjermer.",
	"en": "• Search in Library and Bookmarks, “📚 Add to library ▾” and “Remember the list for next time”.\n• A progress line while the program works, and a scroll bar in ⚙ Settings on small screens.",
	"sv": "• Sök i Bibliotek och Bokmärken, ”📚 Till bibliotek ▾” och ”Kom ihåg listan till nästa gång”.\n• En förloppslinje medan programmet arbetar, och rullningslist i ⚙ Inställningar på små skärmar.",
	"da": "• Søg i Bibliotek og Bogmærker, »📚 Til bibliotek ▾« og »Husk listen til næste gang«.\n• En statuslinje, mens programmet arbejder, og rullepanel i ⚙ Indstillinger på små skærme.",
	"fi": "• Haku kirjastossa ja kirjanmerkeissä, ”📚 Lisää kirjastoon ▾” ja ”Muista luettelo ensi kertaan”.\n• Edistymispalkki ohjelman työskennellessä ja vierityspalkki ⚙ Asetuksissa pienillä näytöillä.",
	"de": "• Suche in Bibliothek und Lesezeichen, „📚 Zur Bibliothek ▾“ und „Liste für das nächste Mal merken“.\n• Eine Fortschrittslinie, während das Programm arbeitet, und eine Bildlaufleiste in ⚙ Einstellungen auf kleinen Bildschirmen.",
	"fr": "• Recherche dans Bibliothèque et Signets, « 📚 Vers bibliothèque ▾ » et « Mémoriser la liste pour la prochaine fois ».\n• Une ligne de progression pendant que le programme travaille, et une barre de défilement dans ⚙ Réglages sur les petits écrans.",
	"es": "• Búsqueda en Biblioteca y Marcadores, «📚 A biblioteca ▾» y «Recordar la lista para la próxima vez».\n• Una línea de progreso mientras el programa trabaja, y barra de desplazamiento en ⚙ Ajustes en pantallas pequeñas.",
	"pt": "• Pesquisa em Biblioteca e Marcadores, “📚 Para biblioteca ▾” e “Lembrar a lista para a próxima vez”.\n• Uma linha de progresso enquanto o programa trabalha, e barra de rolagem em ⚙ Configurações em telas pequenas.",
	"it": "• Ricerca in Libreria e Segnalibri, «📚 In libreria ▾» e «Ricorda l'elenco per la prossima volta».\n• Una linea di avanzamento mentre il programma lavora, e una barra di scorrimento in ⚙ Impostazioni sugli schermi piccoli.",
	"nl": "• Zoeken in Bibliotheek en Bladwijzers, ‘📚 Naar bibliotheek ▾’ en ‘Lijst onthouden voor de volgende keer’.\n• Een voortgangslijn terwijl het programma werkt, en een schuifbalk in ⚙ Instellingen op kleine schermen.",
	"pl": "• Wyszukiwanie w Bibliotece i Zakładkach, „📚 Do biblioteki ▾” i „Zapamiętaj listę na następny raz”.\n• Pasek postępu, gdy program pracuje, i pasek przewijania w ⚙ Ustawieniach na małych ekranach.",
	"tr": "• Kitaplık ve Yer İmleri'nde arama, “📚 Kitaplığa ekle ▾” ve “Listeyi bir dahaki sefere hatırla”.\n• Program çalışırken ilerleme çizgisi ve küçük ekranlarda ⚙ Ayarlar'da kaydırma çubuğu.",
	"uk": "• Пошук у Бібліотеці та Закладках, «📚 До бібліотеки ▾» і «Запам'ятати список на наступний раз».\n• Смужка поступу, поки програма працює, і смуга прокручування в ⚙ Налаштуваннях на малих екранах.",
	"ru": "• Поиск в Библиотеке и Закладках, «📚 В библиотеку ▾» и «Запомнить список до следующего раза».\n• Полоса хода работы, пока программа работает, и полоса прокрутки в ⚙ Настройках на маленьких экранах.",
	"zh": "• 在资料库和书签中搜索、“📚 添加到资料库 ▾”以及“下次打开时保留此列表”。\n• 程序工作时显示进度条，小屏幕上的 ⚙ 设置 带滚动条。",
	"ja": "• ライブラリとブックマークでの検索、「📚 ライブラリに追加 ▾」、「次回もこの一覧を表示する」。\n• 処理中の進行状況バー、小さな画面での ⚙ 設定 のスクロール バー。",
	"ko": "• 라이브러리와 책갈피에서 검색, '📚 라이브러리에 추가 ▾', '다음에도 이 목록 기억'.\n• 작업 중 진행 표시줄, 작은 화면의 ⚙ 설정에 스크롤 막대.",
}

func init() {
	for i := range languages {
		if v, ok := news110Texts[languages[i].Code]; ok {
			languages[i].Text["news.more110"] = v
		}
	}
}
