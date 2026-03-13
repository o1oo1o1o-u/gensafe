package generate

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

const (
	lowerChars             = "abcdefghijkmnopqrstuvwxyz"
	lowerCharsWithAmbig    = "abcdefghijklmnopqrstuvwxyz"
	upperChars             = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	upperCharsWithAmbig    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars             = "23456789"
	digitCharsWithAmbig    = "0123456789"
	symbolChars            = "!@#$%^&*()-_=+[]{}<>?"
	minPasswordLength      = 8
	minPassphraseWordCount = 2
)

type PasswordOptions struct {
	Length      int
	UseSymbols  bool
	UseUpper    bool
	NoAmbiguous bool
}

type PassphraseOptions struct {
	Words     int
	Separator string
	Uppercase bool
	Language  string
}

func Password(opts PasswordOptions) (string, error) {
	if opts.Length < minPasswordLength {
		return "", fmt.Errorf("password length must be at least %d", minPasswordLength)
	}

	lower := lowerCharsWithAmbig
	upper := upperCharsWithAmbig
	digits := digitCharsWithAmbig
	if opts.NoAmbiguous {
		lower = lowerChars
		upper = upperChars
		digits = digitChars
	}

	pools := []string{lower, digits}
	if opts.UseUpper {
		pools = append(pools, upper)
	}
	if opts.UseSymbols {
		pools = append(pools, symbolChars)
	}

	var chars []byte
	for _, pool := range pools {
		r, err := pick(pool)
		if err != nil {
			return "", err
		}
		chars = append(chars, r)
	}

	all := strings.Join(pools, "")
	for len(chars) < opts.Length {
		r, err := pick(all)
		if err != nil {
			return "", err
		}
		chars = append(chars, r)
	}

	if err := shuffle(chars); err != nil {
		return "", err
	}
	return string(chars), nil
}

func Token(length int, uppercase bool) (string, error) {
	if length < 16 {
		return "", fmt.Errorf("token length must be at least %d", 16)
	}

	byteLen := (length + 1) / 2
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	token := hex.EncodeToString(buf)
	if uppercase {
		token = strings.ToUpper(token)
	}
	return token[:length], nil
}

func UUID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16]), nil
}

func Passphrase(opts PassphraseOptions) (string, error) {
	if opts.Words < minPassphraseWordCount {
		return "", fmt.Errorf("passphrase must contain at least %d words", minPassphraseWordCount)
	}
	if opts.Separator == "" {
		opts.Separator = "-"
	}

	list, err := wordListFor(opts.Language)
	if err != nil {
		return "", err
	}

	parts := make([]string, 0, opts.Words)
	for i := 0; i < opts.Words; i++ {
		word, err := pickWord(list)
		if err != nil {
			return "", err
		}
		if opts.Uppercase {
			word = strings.ToUpper(word[:1]) + word[1:]
		}
		parts = append(parts, word)
	}

	return strings.Join(parts, opts.Separator), nil
}

func wordListFor(language string) ([]string, error) {
	language = strings.ToLower(strings.TrimSpace(language))
	if language == "" {
		language = "en"
	}
	list, ok := wordLists[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language %q, expected en or fr", language)
	}
	return list, nil
}

func pickWord(words []string) (string, error) {
	index, err := randomInt(len(words))
	if err != nil {
		return "", err
	}
	return words[index], nil
}

func pick(pool string) (byte, error) {
	index, err := randomInt(len(pool))
	if err != nil {
		return 0, err
	}
	return pool[index], nil
}

func randomInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

func shuffle(chars []byte) error {
	for i := len(chars) - 1; i > 0; i-- {
		j, err := randomInt(i + 1)
		if err != nil {
			return err
		}
		chars[i], chars[j] = chars[j], chars[i]
	}
	return nil
}

var wordLists = map[string][]string{
	"en": {
		"anchor", "apricot", "aurora", "badger", "bamboo", "beacon", "birch", "blossom",
		"breeze", "brook", "canyon", "cinder", "citrus", "clover", "comet", "coral",
		"cosmos", "crystal", "dawn", "delta", "ember", "falcon", "fern", "fjord",
		"forest", "fossil", "galaxy", "garden", "glacier", "harbor", "hazel", "horizon",
		"island", "jasmine", "juniper", "lagoon", "lantern", "laurel", "legend", "linen",
		"lotus", "magnet", "maple", "meadow", "meteor", "mist", "nebula", "nectar",
		"oasis", "onyx", "orchid", "otter", "pebble", "phoenix", "planet", "prairie",
		"quartz", "quill", "raven", "reef", "river", "saffron", "sailor", "shadow",
		"silver", "solstice", "spruce", "summit", "sunrise", "sunset", "thunder", "timber",
		"topaz", "trail", "valley", "velvet", "violet", "voyage", "willow", "winter",
	},
	"fr": {
		"abricot", "aigle", "ambre", "ancre", "aurore", "aviron", "balise", "bambou",
		"brise", "brume", "cactus", "canyon", "cascade", "cerise", "citron", "cloche",
		"comete", "corail", "cristal", "delta", "desert", "dune", "ecume", "eclair",
		"embrun", "epicea", "etoile", "faucon", "feuille", "fjord", "foret", "galaxie",
		"gentiane", "glacier", "grenat", "havre", "horizon", "jasmin", "jonquille", "lagon",
		"lanterne", "laurier", "legende", "limon", "lotus", "loutre", "lueur", "mangue",
		"menthe", "meteor", "mistral", "nebuleuse", "nectar", "nimbus", "oasis", "obsidienne",
		"orchidee", "orage", "ourson", "papillon", "perle", "pierre", "pivoine", "plume",
		"prairie", "quartz", "rivage", "riviere", "safran", "sapin", "silence", "source",
		"sommet", "tornade", "topaze", "vallee", "velours", "violette", "voyage", "zenith",
	},
}
