package main

// «Husk lista til neste gang» under arbeidslista, på norsk og engelsk.
var listRememberTexts = map[string]string{
	"nb": "Husk lista til neste gang", "en": "Remember the list for next time"}

func init() {
	for i := range languages {
		if v, ok := listRememberTexts[languages[i].Code]; ok {
			languages[i].Text["list.remember"] = v
		}
	}
}
