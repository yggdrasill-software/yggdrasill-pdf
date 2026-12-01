package main

// «Hva er nytt» for patch 1.10.1 (tekstsøk i leseren), på alle 18 språk.
var news1101Texts = map[string]string{
	"nb": "• Søk i teksten i leseren: trykk Ctrl+F eller 🔍. Enter går til neste treff, og treffene markeres med gult.",
	"en": "• Search the text in the reader: press Ctrl+F or 🔍. Enter goes to the next match, and matches are highlighted in yellow.",
	"sv": "• Sök i texten i läsaren: tryck Ctrl+F eller 🔍. Enter går till nästa träff, och träffarna markeras med gult.",
	"da": "• Søg i teksten i læseren: tryk Ctrl+F eller 🔍. Enter går til næste resultat, og resultaterne markeres med gult.",
	"fi": "• Hae tekstistä lukijassa: paina Ctrl+F tai 🔍. Enter siirtyy seuraavaan osumaan, ja osumat korostetaan keltaisella.",
	"de": "• Text im Reader durchsuchen: Strg+F oder 🔍 drücken. Enter springt zum nächsten Treffer, Treffer werden gelb markiert.",
	"fr": "• Recherche dans le texte du lecteur : appuyez sur Ctrl+F ou 🔍. Entrée passe au résultat suivant, et les résultats sont surlignés en jaune.",
	"es": "• Buscar en el texto del lector: pulsa Ctrl+F o 🔍. Intro va al siguiente resultado, y los resultados se resaltan en amarillo.",
	"pt": "• Pesquisar no texto do leitor: pressione Ctrl+F ou 🔍. Enter vai para o próximo resultado, e os resultados ficam destacados em amarelo.",
	"it": "• Cerca nel testo del lettore: premi Ctrl+F o 🔍. Invio passa al risultato successivo, e i risultati sono evidenziati in giallo.",
	"nl": "• Zoeken in de tekst in de lezer: druk op Ctrl+F of 🔍. Enter gaat naar het volgende resultaat, en resultaten worden geel gemarkeerd.",
	"pl": "• Wyszukiwanie w tekście w czytniku: naciśnij Ctrl+F lub 🔍. Enter przechodzi do następnego wyniku, a wyniki są podświetlone na żółto.",
	"tr": "• Okuyucuda metin arama: Ctrl+F veya 🔍 tuşuna basın. Enter sonraki sonuca gider ve sonuçlar sarıyla vurgulanır.",
	"uk": "• Пошук у тексті в переглядачі: натисніть Ctrl+F або 🔍. Enter переходить до наступного збігу, а збіги підсвічуються жовтим.",
	"ru": "• Поиск по тексту в читалке: нажмите Ctrl+F или 🔍. Enter переходит к следующему совпадению, а совпадения подсвечиваются жёлтым.",
	"zh": "• 在阅读器中搜索文本：按 Ctrl+F 或 🔍。按 Enter 跳到下一个结果，结果以黄色突出显示。",
	"ja": "• リーダーでテキストを検索: Ctrl+F または 🔍 を押します。Enter で次の一致へ移動し、一致箇所は黄色で強調表示されます。",
	"ko": "• 리더에서 텍스트 검색: Ctrl+F 또는 🔍을 누르세요. Enter로 다음 결과로 이동하며, 결과는 노란색으로 강조됩니다.",
}

func init() {
	for i := range languages {
		if v, ok := news1101Texts[languages[i].Code]; ok {
			languages[i].Text["news.v1101"] = v
		}
	}
}
