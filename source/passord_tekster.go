package main

// Tekstene for passordbeskyttede PDF-er, på alle 18 språk.
// Rekkefølge: tittel, spørsmål (%s = filnavn), feil passord (%s = filnavn),
// melding i leseren når passordet ikke ble skrevet, feilmelding i verktøyene.

var pwKeys = []string{"pw.title", "pw.prompt", "pw.wrong", "pw.locked", "err.passwordNeeded"}

var pwTexts = map[string][]string{
	"nb": {"Passordbeskyttet PDF", "«%s» er beskyttet med passord. Skriv passordet for å åpne den.\n\nFiler du lager av denne PDF-en, får ikke passord.",
		"Feil passord for «%s». Prøv igjen.", "PDF-en er passordbeskyttet. Åpne den på nytt og skriv inn passordet.",
		"PDF-en er passordbeskyttet, og passordet er ikke skrevet inn. Legg den til på nytt (eller åpne den) og skriv passordet."},
	"en": {"Password-protected PDF", "“%s” is protected with a password. Type the password to open it.\n\nFiles you make from this PDF don't get a password.",
		"Wrong password for “%s”. Try again.", "The PDF is password protected. Open it again and type the password.",
		"The PDF is password protected, and the password has not been entered. Add it again (or open it) and type the password."},
	"sv": {"Lösenordsskyddad PDF", "”%s” är skyddad med lösenord. Skriv lösenordet för att öppna den.\n\nFiler du skapar av denna PDF får inget lösenord.",
		"Fel lösenord för ”%s”. Försök igen.", "PDF-filen är lösenordsskyddad. Öppna den igen och skriv lösenordet.",
		"PDF-filen är lösenordsskyddad och lösenordet har inte angetts. Lägg till den igen (eller öppna den) och skriv lösenordet."},
	"da": {"Adgangskodebeskyttet PDF", "»%s« er beskyttet med adgangskode. Skriv adgangskoden for at åbne den.\n\nFiler, du laver af denne PDF, får ingen adgangskode.",
		"Forkert adgangskode til »%s«. Prøv igen.", "PDF'en er beskyttet med adgangskode. Åbn den igen, og skriv adgangskoden.",
		"PDF'en er beskyttet med adgangskode, og adgangskoden er ikke indtastet. Tilføj den igen (eller åbn den), og skriv adgangskoden."},
	"fi": {"Salasanalla suojattu PDF", "”%s” on suojattu salasanalla. Avaa se kirjoittamalla salasana.\n\nTästä PDF:stä tekemilläsi tiedostoilla ei ole salasanaa.",
		"Väärä salasana tiedostolle ”%s”. Yritä uudelleen.", "PDF on suojattu salasanalla. Avaa se uudelleen ja kirjoita salasana.",
		"PDF on suojattu salasanalla, eikä salasanaa ole annettu. Lisää se uudelleen (tai avaa se) ja kirjoita salasana."},
	"de": {"Passwortgeschütztes PDF", "„%s“ ist mit einem Passwort geschützt. Geben Sie das Passwort ein, um es zu öffnen.\n\nDateien, die Sie aus diesem PDF erstellen, erhalten kein Passwort.",
		"Falsches Passwort für „%s“. Bitte erneut versuchen.", "Das PDF ist passwortgeschützt. Öffnen Sie es erneut und geben Sie das Passwort ein.",
		"Das PDF ist passwortgeschützt, und das Passwort wurde nicht eingegeben. Fügen Sie es erneut hinzu (oder öffnen Sie es) und geben Sie das Passwort ein."},
	"fr": {"PDF protégé par mot de passe", "« %s » est protégé par un mot de passe. Saisissez le mot de passe pour l'ouvrir.\n\nLes fichiers créés à partir de ce PDF n'auront pas de mot de passe.",
		"Mot de passe incorrect pour « %s ». Réessayez.", "Le PDF est protégé par un mot de passe. Ouvrez-le à nouveau et saisissez le mot de passe.",
		"Le PDF est protégé par un mot de passe, qui n'a pas été saisi. Ajoutez-le à nouveau (ou ouvrez-le) et saisissez le mot de passe."},
	"es": {"PDF protegido con contraseña", "«%s» está protegido con contraseña. Escribe la contraseña para abrirlo.\n\nLos archivos que crees a partir de este PDF no tendrán contraseña.",
		"Contraseña incorrecta para «%s». Inténtalo de nuevo.", "El PDF está protegido con contraseña. Ábrelo de nuevo y escribe la contraseña.",
		"El PDF está protegido con contraseña y no se ha escrito la contraseña. Añádelo de nuevo (o ábrelo) y escribe la contraseña."},
	"pt": {"PDF protegido por senha", "“%s” está protegido por senha. Digite a senha para abri-lo.\n\nOs arquivos que você criar a partir deste PDF não terão senha.",
		"Senha incorreta para “%s”. Tente novamente.", "O PDF está protegido por senha. Abra-o de novo e digite a senha.",
		"O PDF está protegido por senha, e a senha não foi digitada. Adicione-o de novo (ou abra-o) e digite a senha."},
	"it": {"PDF protetto da password", "«%s» è protetto da password. Digita la password per aprirlo.\n\nI file che crei da questo PDF non avranno password.",
		"Password errata per «%s». Riprova.", "Il PDF è protetto da password. Riaprilo e digita la password.",
		"Il PDF è protetto da password e la password non è stata inserita. Aggiungilo di nuovo (o aprilo) e digita la password."},
	"nl": {"Met wachtwoord beveiligde pdf", "‘%s’ is beveiligd met een wachtwoord. Typ het wachtwoord om het te openen.\n\nBestanden die je van deze pdf maakt, krijgen geen wachtwoord.",
		"Onjuist wachtwoord voor ‘%s’. Probeer het opnieuw.", "De pdf is beveiligd met een wachtwoord. Open hem opnieuw en typ het wachtwoord.",
		"De pdf is beveiligd met een wachtwoord, en het wachtwoord is niet ingevoerd. Voeg hem opnieuw toe (of open hem) en typ het wachtwoord."},
	"pl": {"PDF chroniony hasłem", "„%s” jest chroniony hasłem. Wpisz hasło, aby go otworzyć.\n\nPliki utworzone z tego PDF nie będą miały hasła.",
		"Nieprawidłowe hasło do „%s”. Spróbuj ponownie.", "PDF jest chroniony hasłem. Otwórz go ponownie i wpisz hasło.",
		"PDF jest chroniony hasłem, a hasło nie zostało wpisane. Dodaj go ponownie (lub otwórz) i wpisz hasło."},
	"tr": {"Parola korumalı PDF", "“%s” parola ile korunuyor. Açmak için parolayı yazın.\n\nBu PDF'den oluşturduğunuz dosyalar parolasız olur.",
		"“%s” için parola yanlış. Yeniden deneyin.", "PDF parola korumalı. Yeniden açın ve parolayı yazın.",
		"PDF parola korumalı ve parola girilmedi. Yeniden ekleyin (veya açın) ve parolayı yazın."},
	"uk": {"PDF, захищений паролем", "«%s» захищено паролем. Введіть пароль, щоб відкрити файл.\n\nФайли, створені з цього PDF, не матимуть пароля.",
		"Неправильний пароль для «%s». Спробуйте ще раз.", "PDF захищено паролем. Відкрийте його знову й введіть пароль.",
		"PDF захищено паролем, а пароль не введено. Додайте його знову (або відкрийте) і введіть пароль."},
	"ru": {"PDF, защищённый паролем", "«%s» защищён паролем. Введите пароль, чтобы открыть файл.\n\nФайлы, созданные из этого PDF, не будут защищены паролем.",
		"Неверный пароль для «%s». Попробуйте ещё раз.", "PDF защищён паролем. Откройте его снова и введите пароль.",
		"PDF защищён паролем, а пароль не введён. Добавьте его снова (или откройте) и введите пароль."},
	"zh": {"受密码保护的 PDF", "“%s”受密码保护。请输入密码以打开。\n\n由此 PDF 生成的文件没有密码。",
		"“%s”的密码错误。请重试。", "此 PDF 受密码保护。请重新打开并输入密码。",
		"此 PDF 受密码保护，且尚未输入密码。请重新添加（或打开）并输入密码。"},
	"ja": {"パスワードで保護された PDF", "「%s」はパスワードで保護されています。開くにはパスワードを入力してください。\n\nこの PDF から作成したファイルにはパスワードは付きません。",
		"「%s」のパスワードが違います。もう一度お試しください。", "この PDF はパスワードで保護されています。もう一度開いてパスワードを入力してください。",
		"この PDF はパスワードで保護されていて、パスワードが入力されていません。もう一度追加する（または開く）とパスワードを入力できます。"},
	"ko": {"암호로 보호된 PDF", "'%s'은(는) 암호로 보호되어 있습니다. 열려면 암호를 입력하세요.\n\n이 PDF로 만든 파일에는 암호가 없습니다.",
		"'%s'의 암호가 틀렸습니다. 다시 시도하세요.", "이 PDF는 암호로 보호되어 있습니다. 다시 열고 암호를 입력하세요.",
		"이 PDF는 암호로 보호되어 있고 암호가 입력되지 않았습니다. 다시 추가하거나 열어서 암호를 입력하세요."},
}

func init() {
	for i := range languages {
		if v, ok := pwTexts[languages[i].Code]; ok {
			for k, key := range pwKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}
