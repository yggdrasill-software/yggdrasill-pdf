package main

// Punktene om passord i «Hva er nytt» for 1.9.1, på alle 18 språk.
var newsPwTexts = map[string]string{
	"nb": "• Passordbeskyttede PDF-er kan nå åpnes, både i leseren og i verktøyene.\n• Nytt verktøy «🔒 Passord»: lag en kopi av en PDF med eller uten passord. Programmet kan også huske passord hvis du huker av for det (kryptert av Windows).",
	"en": "• Password-protected PDFs can now be opened, both in the reader and in the tools.\n• New tool “🔒 Password”: make a copy of a PDF with or without a password. The program can also remember passwords if you tick the box (encrypted by Windows).",
	"sv": "• Lösenordsskyddade PDF-filer kan nu öppnas, både i läsaren och i verktygen.\n• Nytt verktyg ”🔒 Lösenord”: gör en kopia av en PDF med eller utan lösenord. Programmet kan också komma ihåg lösenord om du kryssar i rutan (krypterat av Windows).",
	"da": "• Adgangskodebeskyttede PDF'er kan nu åbnes, både i læseren og i værktøjerne.\n• Nyt værktøj »🔒 Adgangskode«: lav en kopi af en PDF med eller uden adgangskode. Programmet kan også huske adgangskoder, hvis du sætter flueben (krypteret af Windows).",
	"fi": "• Salasanalla suojattuja PDF-tiedostoja voi nyt avata sekä lukijassa että työkaluissa.\n• Uusi työkalu ”🔒 Salasana”: tee PDF:stä kopio salasanalla tai ilman. Ohjelma voi myös muistaa salasanat, jos valitset sen (Windows salaa ne).",
	"de": "• Passwortgeschützte PDFs lassen sich jetzt öffnen, im Reader und in den Werkzeugen.\n• Neues Werkzeug „🔒 Passwort“: eine Kopie eines PDFs mit oder ohne Passwort erstellen. Das Programm kann sich Passwörter auch merken, wenn Sie das ankreuzen (von Windows verschlüsselt).",
	"fr": "• Les PDF protégés par mot de passe peuvent maintenant être ouverts, dans le lecteur comme dans les outils.\n• Nouvel outil « 🔒 Mot de passe » : créer une copie d'un PDF avec ou sans mot de passe. Le programme peut aussi mémoriser les mots de passe si vous cochez la case (chiffrés par Windows).",
	"es": "• Ahora se pueden abrir PDF protegidos con contraseña, tanto en el lector como en las herramientas.\n• Nueva herramienta «🔒 Contraseña»: crea una copia de un PDF con o sin contraseña. El programa también puede recordar contraseñas si marcas la casilla (cifradas por Windows).",
	"pt": "• Agora é possível abrir PDFs protegidos por senha, tanto no leitor quanto nas ferramentas.\n• Nova ferramenta “🔒 Senha”: crie uma cópia de um PDF com ou sem senha. O programa também pode lembrar senhas se você marcar a opção (criptografadas pelo Windows).",
	"it": "• Ora si possono aprire i PDF protetti da password, sia nel lettore sia negli strumenti.\n• Nuovo strumento «🔒 Password»: crea una copia di un PDF con o senza password. Il programma può anche ricordare le password se selezioni la casella (crittografate da Windows).",
	"nl": "• Met een wachtwoord beveiligde pdf's kunnen nu worden geopend, in de lezer en in de hulpmiddelen.\n• Nieuw hulpmiddel ‘🔒 Wachtwoord’: maak een kopie van een pdf met of zonder wachtwoord. Het programma kan wachtwoorden ook onthouden als je het vakje aanvinkt (versleuteld door Windows).",
	"pl": "• Pliki PDF chronione hasłem można teraz otwierać, zarówno w czytniku, jak i w narzędziach.\n• Nowe narzędzie „🔒 Hasło”: utwórz kopię PDF z hasłem lub bez. Program może też zapamiętywać hasła, jeśli zaznaczysz pole (szyfrowane przez Windows).",
	"tr": "• Parola korumalı PDF'ler artık hem okuyucuda hem de araçlarda açılabilir.\n• Yeni araç “🔒 Parola”: bir PDF'nin parolalı veya parolasız kopyasını oluşturun. Kutuyu işaretlerseniz program parolaları da hatırlayabilir (Windows tarafından şifrelenir).",
	"uk": "• Тепер можна відкривати PDF, захищені паролем, і в переглядачі, і в інструментах.\n• Новий інструмент «🔒 Пароль»: створіть копію PDF з паролем або без нього. Програма також може запам'ятовувати паролі, якщо поставите позначку (їх шифрує Windows).",
	"ru": "• Теперь можно открывать PDF, защищённые паролем, и в читалке, и в инструментах.\n• Новый инструмент «🔒 Пароль»: создайте копию PDF с паролем или без него. Программа также может запоминать пароли, если поставить отметку (их шифрует Windows).",
	"zh": "• 现在可以打开受密码保护的 PDF，阅读器和各项工具都支持。\n• 新工具“🔒 密码”：为 PDF 生成带密码或不带密码的副本。勾选后，程序也可以记住密码（由 Windows 加密）。",
	"ja": "• パスワードで保護された PDF を、リーダーでもツールでも開けるようになりました。\n• 新しいツール「🔒 パスワード」: PDF のパスワード付き、またはパスワードなしのコピーを作成。チェックを入れると、パスワードを記憶することもできます（Windows が暗号化）。",
	"ko": "• 이제 암호로 보호된 PDF를 리더와 도구 모두에서 열 수 있습니다.\n• 새 도구 '🔒 암호': PDF의 암호 있는 사본이나 암호 없는 사본을 만듭니다. 확인란을 선택하면 프로그램이 암호를 기억할 수도 있습니다(Windows가 암호화).",
}

func init() {
	for i := range languages {
		if v, ok := newsPwTexts[languages[i].Code]; ok {
			languages[i].Text["news.pw"] = v
		}
	}
}
