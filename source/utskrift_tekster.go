package main

// Tekstene til «Skriv ut», «Del» og «Tilpass» i leseren, på alle 18 språk.
// Rekkefølge: Skriv ut, Del, Tilpass, «skriver ut x av y», feil, e-post, kopier,
// Utforsker, «kopiert», «fant ikke e-postprogram».

var utskriftKeys = []string{"view.print", "view.share", "view.fit", "print.busy", "print.error",
	"share.mail", "share.copy", "share.explorer", "share.copied", "share.noMail"}

var utskriftTekster = map[string][]string{
	"nb": {"🖨  Skriv ut", "Del  ▾", "Tilpass", "Skriver ut %d av %d…", "Kunne ikke skrive ut:\n%s",
		"Del med e-post, Teams og andre apper…", "Kopier fila (lim inn i e-post, chat eller mappe)", "Vis i Utforsker",
		"Fila er kopiert. Lim den inn (Ctrl + V) i en e-post, en chat eller en mappe.",
		"Fant ikke noe e-postprogram som kan legge ved filer. Fila er kopiert i stedet: lim den inn (Ctrl + V) i e-posten."},
	"en": {"🖨  Print", "Share  ▾", "Fit", "Printing %d of %d…", "Could not print:\n%s",
		"Share by email, Teams and other apps…", "Copy the file (paste into email, chat or a folder)", "Show in Explorer",
		"The file has been copied. Paste it (Ctrl + V) into an email, a chat or a folder.",
		"No email program that can attach files was found. The file has been copied instead: paste it (Ctrl + V) into your email."},
	"sv": {"🖨  Skriv ut", "Dela  ▾", "Anpassa", "Skriver ut %d av %d…", "Kunde inte skriva ut:\n%s",
		"Dela via e-post, Teams och andra appar…", "Kopiera filen (klistra in i e-post, chatt eller mapp)", "Visa i Utforskaren",
		"Filen har kopierats. Klistra in den (Ctrl + V) i ett e-postmeddelande, en chatt eller en mapp.",
		"Hittade inget e-postprogram som kan bifoga filer. Filen har kopierats i stället: klistra in den (Ctrl + V) i e-posten."},
	"da": {"🖨  Udskriv", "Del  ▾", "Tilpas", "Udskriver %d af %d…", "Kunne ikke udskrive:\n%s",
		"Del via e-mail, Teams og andre apps…", "Kopiér filen (indsæt i e-mail, chat eller mappe)", "Vis i Stifinder",
		"Filen er kopieret. Indsæt den (Ctrl + V) i en e-mail, en chat eller en mappe.",
		"Der blev ikke fundet noget e-mailprogram, der kan vedhæfte filer. Filen er kopieret i stedet: indsæt den (Ctrl + V) i e-mailen."},
	"fi": {"🖨  Tulosta", "Jaa  ▾", "Sovita", "Tulostetaan %d/%d…", "Tulostus ei onnistunut:\n%s",
		"Jaa sähköpostilla, Teamsissa ja muissa sovelluksissa…", "Kopioi tiedosto (liitä sähköpostiin, chattiin tai kansioon)", "Näytä Resurssienhallinnassa",
		"Tiedosto on kopioitu. Liitä se (Ctrl + V) sähköpostiin, chattiin tai kansioon.",
		"Liitteitä tukevaa sähköpostiohjelmaa ei löytynyt. Tiedosto kopioitiin sen sijaan: liitä se (Ctrl + V) sähköpostiin."},
	"de": {"🖨  Drucken", "Teilen  ▾", "Anpassen", "Drucke %d von %d…", "Drucken nicht möglich:\n%s",
		"Per E-Mail, Teams und andere Apps teilen…", "Datei kopieren (in E-Mail, Chat oder Ordner einfügen)", "Im Explorer zeigen",
		"Die Datei wurde kopiert. Fügen Sie sie (Strg + V) in eine E-Mail, einen Chat oder einen Ordner ein.",
		"Es wurde kein E-Mail-Programm gefunden, das Dateien anhängen kann. Die Datei wurde stattdessen kopiert: fügen Sie sie (Strg + V) in die E-Mail ein."},
	"fr": {"🖨  Imprimer", "Partager  ▾", "Ajuster", "Impression %d sur %d…", "Impossible d'imprimer :\n%s",
		"Partager par e-mail, Teams et autres applis…", "Copier le fichier (coller dans un e-mail, un chat ou un dossier)", "Afficher dans l'Explorateur",
		"Le fichier a été copié. Collez-le (Ctrl + V) dans un e-mail, un chat ou un dossier.",
		"Aucun programme de messagerie capable de joindre des fichiers n'a été trouvé. Le fichier a été copié à la place : collez-le (Ctrl + V) dans votre e-mail."},
	"es": {"🖨  Imprimir", "Compartir  ▾", "Ajustar", "Imprimiendo %d de %d…", "No se pudo imprimir:\n%s",
		"Compartir por correo, Teams y otras apps…", "Copiar el archivo (pegar en correo, chat o carpeta)", "Mostrar en el Explorador",
		"El archivo se ha copiado. Pégalo (Ctrl + V) en un correo, un chat o una carpeta.",
		"No se encontró ningún programa de correo que pueda adjuntar archivos. El archivo se ha copiado: pégalo (Ctrl + V) en el correo."},
	"pt": {"🖨  Imprimir", "Compartilhar  ▾", "Ajustar", "Imprimindo %d de %d…", "Não foi possível imprimir:\n%s",
		"Compartilhar por e-mail, Teams e outros apps…", "Copiar o arquivo (colar em e-mail, chat ou pasta)", "Mostrar no Explorador",
		"O arquivo foi copiado. Cole-o (Ctrl + V) em um e-mail, um chat ou uma pasta.",
		"Nenhum programa de e-mail capaz de anexar arquivos foi encontrado. O arquivo foi copiado: cole-o (Ctrl + V) no e-mail."},
	"it": {"🖨  Stampa", "Condividi  ▾", "Adatta", "Stampa %d di %d…", "Impossibile stampare:\n%s",
		"Condividi via e-mail, Teams e altre app…", "Copia il file (incolla in e-mail, chat o cartella)", "Mostra in Esplora file",
		"Il file è stato copiato. Incollalo (Ctrl + V) in un'e-mail, una chat o una cartella.",
		"Non è stato trovato un programma di posta in grado di allegare file. Il file è stato copiato: incollalo (Ctrl + V) nell'e-mail."},
	"nl": {"🖨  Afdrukken", "Delen  ▾", "Passend", "Afdrukken %d van %d…", "Afdrukken is mislukt:\n%s",
		"Delen via e-mail, Teams en andere apps…", "Bestand kopiëren (plakken in e-mail, chat of map)", "Tonen in Verkenner",
		"Het bestand is gekopieerd. Plak het (Ctrl + V) in een e-mail, een chat of een map.",
		"Er is geen e-mailprogramma gevonden dat bijlagen kan toevoegen. Het bestand is gekopieerd: plak het (Ctrl + V) in de e-mail."},
	"pl": {"🖨  Drukuj", "Udostępnij  ▾", "Dopasuj", "Drukowanie %d z %d…", "Nie można wydrukować:\n%s",
		"Udostępnij e-mailem, w Teams i innych aplikacjach…", "Kopiuj plik (wklej do e-maila, czatu lub folderu)", "Pokaż w Eksploratorze",
		"Plik został skopiowany. Wklej go (Ctrl + V) do e-maila, czatu lub folderu.",
		"Nie znaleziono programu pocztowego, który dołącza pliki. Plik został skopiowany: wklej go (Ctrl + V) do e-maila."},
	"uk": {"🖨  Друк", "Поділитися  ▾", "Вмістити", "Друк %d з %d…", "Не вдалося надрукувати:\n%s",
		"Поділитися поштою, у Teams та інших програмах…", "Копіювати файл (вставити в лист, чат або папку)", "Показати в Провіднику",
		"Файл скопійовано. Вставте його (Ctrl + V) у лист, чат або папку.",
		"Не знайдено поштової програми, яка може додавати вкладення. Файл скопійовано: вставте його (Ctrl + V) у лист."},
	"zh": {"🖨  打印", "分享  ▾", "适应", "正在打印 %d / %d…", "无法打印：\n%s",
		"通过邮件、Teams 和其他应用分享…", "复制文件（粘贴到邮件、聊天或文件夹）", "在资源管理器中显示",
		"文件已复制。可将其粘贴（Ctrl + V）到邮件、聊天或文件夹中。",
		"找不到可以添加附件的邮件程序。已改为复制文件：请将其粘贴（Ctrl + V）到邮件中。"},
	"tr": {"🖨  Yazdır", "Paylaş  ▾", "Sığdır", "Yazdırılıyor %d / %d…", "Yazdırılamadı:\n%s",
		"E-posta, Teams ve diğer uygulamalarla paylaş…", "Dosyayı kopyala (e-postaya, sohbete veya klasöre yapıştır)", "Gezgin'de göster",
		"Dosya kopyalandı. E-postaya, sohbete veya bir klasöre yapıştırın (Ctrl + V).",
		"Dosya ekleyebilen bir e-posta programı bulunamadı. Bunun yerine dosya kopyalandı: e-postaya yapıştırın (Ctrl + V)."},
	"ru": {"🖨  Печать", "Поделиться  ▾", "Вписать", "Печать %d из %d…", "Не удалось напечатать:\n%s",
		"Поделиться по почте, в Teams и других приложениях…", "Копировать файл (вставить в письмо, чат или папку)", "Показать в Проводнике",
		"Файл скопирован. Вставьте его (Ctrl + V) в письмо, чат или папку.",
		"Не найдена почтовая программа, которая может добавлять вложения. Файл скопирован: вставьте его (Ctrl + V) в письмо."},
	"ja": {"🖨  印刷", "共有  ▾", "合わせる", "印刷中 %d / %d…", "印刷できませんでした:\n%s",
		"メール、Teams、その他のアプリで共有…", "ファイルをコピー（メール、チャット、フォルダーに貼り付け）", "エクスプローラーで表示",
		"ファイルをコピーしました。メール、チャット、フォルダーに貼り付けてください（Ctrl + V）。",
		"ファイルを添付できるメールプログラムが見つかりません。代わりにファイルをコピーしました。メールに貼り付けてください（Ctrl + V）。"},
	"ko": {"🖨  인쇄", "공유  ▾", "맞춤", "인쇄 중 %d / %d…", "인쇄할 수 없습니다:\n%s",
		"이메일, Teams 및 다른 앱으로 공유…", "파일 복사(이메일, 채팅, 폴더에 붙여넣기)", "탐색기에서 보기",
		"파일이 복사되었습니다. 이메일, 채팅 또는 폴더에 붙여넣으세요(Ctrl + V).",
		"파일을 첨부할 수 있는 이메일 프로그램을 찾지 못했습니다. 대신 파일을 복사했습니다. 이메일에 붙여넣으세요(Ctrl + V)."},
}

func init() {
	for i := range languages {
		if v, ok := utskriftTekster[languages[i].Code]; ok {
			for k, key := range utskriftKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
