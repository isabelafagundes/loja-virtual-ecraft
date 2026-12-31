package domain

import (
	"strings"
)

var letrasSemAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n")

// CriarEndereco transforma um nome no pedaço do endereço da página: "Coração de Mãe" vira "coracao-de-mae".
// Fica vazio quando o nome não tem letra nem número.
func CriarEndereco(nome string) string {
	partes := strings.FieldsFunc(letrasSemAcento.Replace(strings.ToLower(nome)), func(letra rune) bool {
		return (letra < 'a' || letra > 'z') && (letra < '0' || letra > '9')
	})
	return strings.Join(partes, "-")
}
