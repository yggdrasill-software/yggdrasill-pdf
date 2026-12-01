package main

// Tekstene til «📚 Legg i bibliotek ▾» i hovedvinduet, på alle 18 språk.
// Rekkefølge: knappen, ingen PDF-er i listen, lagt til (%s = antall filer, %s = bibliotek),
// alle lå der fra før (%s = bibliotek).

var libListKeys = []string{"btn.addToLib", "lib.noPdfsInList", "lib.addedFromList", "lib.alreadyAll"}

var libListTexts = map[string][]string{
	"nb": {"📚  Legg i bibliotek  ▾", "Det er ingen PDF-er i listen. Legg til filer først.", "La %s i biblioteket «%s».", "Alle PDF-ene i listen ligger allerede i «%s»."},
	"en": {"📚  Add to library  ▾", "There are no PDFs in the list. Add files first.", "Added %s to the library “%s”.", "All the PDFs in the list are already in “%s”."},
	"sv": {"📚  Till bibliotek  ▾", "Det finns inga PDF-filer i listan. Lägg till filer först.", "La %s i biblioteket ”%s”.", "Alla PDF-filer i listan finns redan i ”%s”."},
	"da": {"📚  Til bibliotek  ▾", "Der er ingen PDF'er på listen. Tilføj filer først.", "Føjede %s til biblioteket »%s«.", "Alle PDF'erne på listen er allerede i »%s«."},
	"fi": {"📚  Lisää kirjastoon  ▾", "Luettelossa ei ole PDF-tiedostoja. Lisää tiedostoja ensin.", "Lisättiin %s kirjastoon ”%s”.", "Kaikki luettelon PDF-tiedostot ovat jo kirjastossa ”%s”."},
	"de": {"📚  Zur Bibliothek  ▾", "Die Liste enthält keine PDFs. Fügen Sie zuerst Dateien hinzu.", "%s zur Bibliothek „%s“ hinzugefügt.", "Alle PDFs der Liste sind bereits in „%s“."},
	"fr": {"📚  Vers bibliothèque  ▾", "La liste ne contient aucun PDF. Ajoutez d'abord des fichiers.", "%s ajouté(s) à la bibliothèque « %s ».", "Tous les PDF de la liste sont déjà dans « %s »."},
	"es": {"📚  A biblioteca  ▾", "No hay PDF en la lista. Añade archivos primero.", "Se añadieron %s a la biblioteca «%s».", "Todos los PDF de la lista ya están en «%s»."},
	"pt": {"📚  Para biblioteca  ▾", "Não há PDFs na lista. Adicione arquivos primeiro.", "%s adicionado(s) à biblioteca “%s”.", "Todos os PDFs da lista já estão em “%s”."},
	"it": {"📚  In libreria  ▾", "Non ci sono PDF nell'elenco. Aggiungi prima dei file.", "Aggiunti %s alla libreria «%s».", "Tutti i PDF dell'elenco sono già in «%s»."},
	"nl": {"📚  Naar bibliotheek  ▾", "Er staan geen pdf's in de lijst. Voeg eerst bestanden toe.", "%s toegevoegd aan de bibliotheek ‘%s’.", "Alle pdf's in de lijst staan al in ‘%s’."},
	"pl": {"📚  Do biblioteki  ▾", "Na liście nie ma plików PDF. Najpierw dodaj pliki.", "Dodano %s do biblioteki „%s”.", "Wszystkie pliki PDF z listy są już w „%s”."},
	"tr": {"📚  Kitaplığa ekle  ▾", "Listede PDF yok. Önce dosya ekleyin.", "%s “%s” kitaplığına eklendi.", "Listedeki tüm PDF'ler zaten “%s” içinde."},
	"uk": {"📚  До бібліотеки  ▾", "У списку немає PDF. Спершу додайте файли.", "Додано %s до бібліотеки «%s».", "Усі PDF зі списку вже є в «%s»."},
	"ru": {"📚  В библиотеку  ▾", "В списке нет PDF. Сначала добавьте файлы.", "Добавлено %s в библиотеку «%s».", "Все PDF из списка уже есть в «%s»."},
	"zh": {"📚  添加到资料库  ▾", "列表中没有 PDF。请先添加文件。", "已将 %s 添加到资料库“%s”。", "列表中的所有 PDF 都已在“%s”中。"},
	"ja": {"📚  ライブラリに追加  ▾", "一覧に PDF がありません。先にファイルを追加してください。", "%s をライブラリ「%s」に追加しました。", "一覧の PDF はすべて「%s」にあります。"},
	"ko": {"📚  라이브러리에 추가  ▾", "목록에 PDF가 없습니다. 먼저 파일을 추가하세요.", "%s을(를) 라이브러리 '%s'에 추가했습니다.", "목록의 PDF가 모두 이미 '%s'에 있습니다."},
}

func init() {
	for i := range languages {
		if v, ok := libListTexts[languages[i].Code]; ok {
			for k, key := range libListKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
