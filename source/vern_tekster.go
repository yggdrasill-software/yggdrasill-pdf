package main

// Tekstene til vernet mot ondsinnede filer (vern.go), på alle 18 språk.
// Legges inn i språkene ved oppstart.

var vernTekster = map[string]map[string]string{
	"nb": {"dlg.yes": "Ja", "dlg.no": "Nei", "images.tooLarge": "Bildet er for stort (over 250 megapiksler) og kan ikke brukes."},
	"en": {"dlg.yes": "Yes", "dlg.no": "No", "images.tooLarge": "The image is too large (over 250 megapixels) and cannot be used."},
	"sv": {"dlg.yes": "Ja", "dlg.no": "Nej", "images.tooLarge": "Bilden är för stor (över 250 megapixlar) och kan inte användas."},
	"da": {"dlg.yes": "Ja", "dlg.no": "Nej", "images.tooLarge": "Billedet er for stort (over 250 megapixel) og kan ikke bruges."},
	"fi": {"dlg.yes": "Kyllä", "dlg.no": "Ei", "images.tooLarge": "Kuva on liian suuri (yli 250 megapikseliä), eikä sitä voi käyttää."},
	"de": {"dlg.yes": "Ja", "dlg.no": "Nein", "images.tooLarge": "Das Bild ist zu groß (über 250 Megapixel) und kann nicht verwendet werden."},
	"fr": {"dlg.yes": "Oui", "dlg.no": "Non", "images.tooLarge": "L'image est trop grande (plus de 250 mégapixels) et ne peut pas être utilisée."},
	"es": {"dlg.yes": "Sí", "dlg.no": "No", "images.tooLarge": "La imagen es demasiado grande (más de 250 megapíxeles) y no se puede usar."},
	"pt": {"dlg.yes": "Sim", "dlg.no": "Não", "images.tooLarge": "A imagem é grande demais (mais de 250 megapixels) e não pode ser usada."},
	"it": {"dlg.yes": "Sì", "dlg.no": "No", "images.tooLarge": "L'immagine è troppo grande (oltre 250 megapixel) e non può essere usata."},
	"nl": {"dlg.yes": "Ja", "dlg.no": "Nee", "images.tooLarge": "De afbeelding is te groot (meer dan 250 megapixel) en kan niet worden gebruikt."},
	"pl": {"dlg.yes": "Tak", "dlg.no": "Nie", "images.tooLarge": "Obraz jest za duży (ponad 250 megapikseli) i nie można go użyć."},
	"uk": {"dlg.yes": "Так", "dlg.no": "Ні", "images.tooLarge": "Зображення завелике (понад 250 мегапікселів), і його не можна використати."},
	"zh": {"dlg.yes": "是", "dlg.no": "否", "images.tooLarge": "图片太大（超过 2.5 亿像素），无法使用。"},
	"tr": {"dlg.yes": "Evet", "dlg.no": "Hayır", "images.tooLarge": "Görüntü çok büyük (250 megapikselden fazla) ve kullanılamaz."},
	"ru": {"dlg.yes": "Да", "dlg.no": "Нет", "images.tooLarge": "Изображение слишком большое (более 250 мегапикселей), и его нельзя использовать."},
	"ja": {"dlg.yes": "はい", "dlg.no": "いいえ", "images.tooLarge": "画像が大きすぎるため（2億5000万画素超）使用できません。"},
	"ko": {"dlg.yes": "예", "dlg.no": "아니요", "images.tooLarge": "이미지가 너무 커서(2억 5천만 화소 초과) 사용할 수 없습니다."},
}

func init() {
	for i := range languages {
		for k, v := range vernTekster[languages[i].Code] {
			languages[i].Text[k] = v
		}
	}
}
