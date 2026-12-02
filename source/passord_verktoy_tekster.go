package main

// Tekstene til «🔒 Passord – sett eller fjern» og «Husk passordet», på norsk og engelsk.

var pwToolKeys = []string{"act.password", "pw.menuSet", "pw.menuRemove", "pw.setPrompt", "pw.repeat", "pw.mismatch",
	"pw.suffixLocked", "pw.suffixUnlocked", "pw.working", "pw.doneSet", "pw.doneRemove", "pw.notProtected",
	"pw.remember", "pw.rememberHint", "set.forget", "set.forgotten", "about.privacyPw"}

var pwToolTexts = map[string][]string{
	"nb": {"🔒 Passord\nsett eller fjern", "Sett passord på PDF-en…", "Fjern passordet fra PDF-en…",
		"Velg et passord for «%s».\n\nDet lages en ny kopi med passord (AES-256). Originalen endres ikke. Husk passordet: uten det kan ingen åpne kopien.",
		"Skriv det samme passordet en gang til:", "Passordene var ikke like. Prøv igjen.",
		"med passord", "uten passord", "Lager kopien …", "Kopien med passord er laget.", "Kopien uten passord er laget.",
		"«%s» har ikke passord.", "Husk passordet på denne PC-en",
		"Passordet lagres kryptert for Windows-kontoen din. Alle som bruker kontoen, kan da åpne fila.",
		"Glem lagrede PDF-passord", "Lagrede passord er glemt.",
		"Passord til PDF-er lagres bare hvis du huker av for det, og da kryptert av Windows for brukerkontoen din."},
	"en": {"🔒 Password\nset or remove", "Set a password on the PDF…", "Remove the password from the PDF…",
		"Choose a password for “%s”.\n\nA new copy with a password (AES-256) is made. The original is not changed. Remember the password: without it, nobody can open the copy.",
		"Type the same password again:", "The passwords were not the same. Try again.",
		"with password", "without password", "Making the copy …", "The copy with a password has been made.", "The copy without a password has been made.",
		"“%s” has no password.", "Remember the password on this PC",
		"The password is stored encrypted for your Windows account. Anyone who uses the account can then open the file.",
		"Forget saved PDF passwords", "Saved passwords have been forgotten.",
		"PDF passwords are only saved if you tick the box for it, and then encrypted by Windows for your user account."},
}

func init() {
	for i := range languages {
		if v, ok := pwToolTexts[languages[i].Code]; ok {
			for k, key := range pwToolKeys {
				languages[i].Text[key] = v[k]
			}
		}
	}
}

// Fordeler og ulemper med «Husk passordet», vist første gang avkrysningen slås på.
var pwWarnTexts = map[string]string{
	"nb": "Husk passordet på denne PC-en?\n\nFordel: Du slipper å skrive passordet hver gang. Det lagres kryptert av Windows, bare for din brukerkonto, og aldri i klartekst.\n\nUlempe: Alle som kan logge inn på Windows-kontoen din, kan åpne fila uten passord. Ikke anbefalt på en PC du deler med andre, eller for svært sensitive filer.\n\nDu kan glemme lagrede passord når som helst under ⚙ Innstillinger.",
	"en": "Remember the password on this PC?\n\nPro: You don't have to type the password every time. It is stored encrypted by Windows, only for your user account, and never in plain text.\n\nCon: Anyone who can sign in to your Windows account can open the file without the password. Not recommended on a PC you share with others, or for very sensitive files.\n\nYou can forget saved passwords at any time in ⚙ Settings.",
}

func init() {
	for i := range languages {
		if v, ok := pwWarnTexts[languages[i].Code]; ok {
			languages[i].Text["pw.rememberWarn"] = v
		}
	}
}

// Melding for svært store passordbeskyttede PDF-er (%s = størrelse).
var pwBigTexts = map[string]string{
	"nb": "Dette er en stor passordbeskyttet PDF (%s). Leseren viser den som vanlig, men verktøyene (slå sammen, del opp osv.) må dekryptere den i minnet. Det kan ta litt tid og trenge mye minne på PC-er med lite minne.",
	"en": "This is a large password-protected PDF (%s). The reader shows it as usual, but the tools (merge, split and so on) have to decrypt it in memory. That can take a while and need a lot of memory on PCs with little memory.",
}

func init() {
	for i := range languages {
		if v, ok := pwBigTexts[languages[i].Code]; ok {
			languages[i].Text["pw.bigFile"] = v
		}
	}
}
