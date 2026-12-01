package main

// «Husk lista til neste gang» under arbeidslista, på alle 18 språk.
var listRememberTexts = map[string]string{
	"nb": "Husk lista til neste gang", "en": "Remember the list for next time", "sv": "Kom ihåg listan till nästa gång",
	"da": "Husk listen til næste gang", "fi": "Muista luettelo ensi kertaan", "de": "Liste für das nächste Mal merken",
	"fr": "Mémoriser la liste pour la prochaine fois", "es": "Recordar la lista para la próxima vez", "pt": "Lembrar a lista para a próxima vez",
	"it": "Ricorda l'elenco per la prossima volta", "nl": "Lijst onthouden voor de volgende keer", "pl": "Zapamiętaj listę na następny raz",
	"tr": "Listeyi bir dahaki sefere hatırla", "uk": "Запам'ятати список на наступний раз", "ru": "Запомнить список до следующего раза",
	"zh": "下次打开时保留此列表", "ja": "次回もこの一覧を表示する", "ko": "다음에도 이 목록 기억",
}

func init() {
	for i := range languages {
		if v, ok := listRememberTexts[languages[i].Code]; ok {
			languages[i].Text["list.remember"] = v
		}
	}
}
