package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"gensafe/internal/cli"
	"gensafe/internal/generate"
)

type output struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

func Run(args []string) error {
	if len(args) == 0 {
		return printUsage(nil)
	}

	switch normalizeCommand(args[0]) {
	case "password":
		return runPassword(args[1:])
	case "token":
		return runToken(args[1:])
	case "uuid":
		return runUUID(args[1:])
	case "passphrase":
		return runPassphrase(args[1:])
	case "interactive":
		return runInteractive()
	case "help", "-h", "--help":
		return printUsage(nil)
	default:
		return printUsage(fmt.Errorf("unknown command %q", args[0]))
	}
}

func normalizeCommand(command string) string {
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "password", "pw":
		return "password"
	case "token", "tok":
		return "token"
	case "uuid", "id":
		return "uuid"
	case "passphrase", "phrase", "pp":
		return "passphrase"
	case "interactive", "i":
		return "interactive"
	default:
		return strings.ToLower(strings.TrimSpace(command))
	}
}

func runPassword(args []string) error {
	fs := flag.NewFlagSet("password", flag.ContinueOnError)
	length := fs.Int("length", 20, "password length")
	symbols := fs.Bool("symbols", false, "include symbols")
	uppercase := fs.Bool("uppercase", false, "include uppercase letters")
	noAmbiguous := fs.Bool("no-ambiguous", false, "exclude ambiguous characters")
	copyValue := fs.Bool("copy", false, "copy result to clipboard")
	jsonOutput := fs.Bool("json", false, "render result as JSON")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}

	value, err := generate.Password(generate.PasswordOptions{
		Length:      *length,
		UseSymbols:  *symbols,
		UseUpper:    *uppercase,
		NoAmbiguous: *noAmbiguous,
	})
	if err != nil {
		return err
	}

	return emit("password", value, *copyValue, *jsonOutput)
}

func runToken(args []string) error {
	fs := flag.NewFlagSet("token", flag.ContinueOnError)
	length := fs.Int("length", 64, "token length")
	uppercase := fs.Bool("uppercase", false, "uppercase hex output")
	copyValue := fs.Bool("copy", false, "copy result to clipboard")
	jsonOutput := fs.Bool("json", false, "render result as JSON")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}

	value, err := generate.Token(*length, *uppercase)
	if err != nil {
		return err
	}

	return emit("token", value, *copyValue, *jsonOutput)
}

func runUUID(args []string) error {
	fs := flag.NewFlagSet("uuid", flag.ContinueOnError)
	copyValue := fs.Bool("copy", false, "copy result to clipboard")
	jsonOutput := fs.Bool("json", false, "render result as JSON")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}

	value, err := generate.UUID()
	if err != nil {
		return err
	}

	return emit("uuid", value, *copyValue, *jsonOutput)
}

func runPassphrase(args []string) error {
	fs := flag.NewFlagSet("passphrase", flag.ContinueOnError)
	words := fs.Int("words", 5, "number of words")
	separator := fs.String("separator", "-", "word separator")
	uppercase := fs.Bool("uppercase", false, "capitalize each word")
	language := fs.String("lang", "en", "wordlist language: en or fr")
	copyValue := fs.Bool("copy", false, "copy result to clipboard")
	jsonOutput := fs.Bool("json", false, "render result as JSON")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}

	value, err := generate.Passphrase(generate.PassphraseOptions{
		Words:     *words,
		Separator: *separator,
		Uppercase: *uppercase,
		Language:  *language,
	})
	if err != nil {
		return err
	}

	return emit("passphrase", value, *copyValue, *jsonOutput)
}

func runInteractive() error {
	command, err := cli.Prompt("Command [password/pw token/tok uuid/id passphrase/pp]")
	if err != nil {
		return err
	}

	switch normalizeCommand(command) {
	case "password":
		length, err := cli.PromptInt("Length", 20)
		if err != nil {
			return err
		}
		symbols, err := cli.PromptBool("Include symbols", false)
		if err != nil {
			return err
		}
		uppercase, err := cli.PromptBool("Include uppercase", false)
		if err != nil {
			return err
		}
		noAmbiguous, err := cli.PromptBool("Exclude ambiguous characters", false)
		if err != nil {
			return err
		}
		copyValue, err := cli.PromptBool("Copy to clipboard", false)
		if err != nil {
			return err
		}

		value, err := generate.Password(generate.PasswordOptions{
			Length:      length,
			UseSymbols:  symbols,
			UseUpper:    uppercase,
			NoAmbiguous: noAmbiguous,
		})
		if err != nil {
			return err
		}
		return emit("password", value, copyValue, false)
	case "token":
		length, err := cli.PromptInt("Length", 64)
		if err != nil {
			return err
		}
		uppercase, err := cli.PromptBool("Uppercase output", false)
		if err != nil {
			return err
		}
		copyValue, err := cli.PromptBool("Copy to clipboard", false)
		if err != nil {
			return err
		}

		value, err := generate.Token(length, uppercase)
		if err != nil {
			return err
		}
		return emit("token", value, copyValue, false)
	case "uuid":
		copyValue, err := cli.PromptBool("Copy to clipboard", false)
		if err != nil {
			return err
		}

		value, err := generate.UUID()
		if err != nil {
			return err
		}
		return emit("uuid", value, copyValue, false)
	case "passphrase":
		words, err := cli.PromptInt("Words", 5)
		if err != nil {
			return err
		}
		language, err := cli.Prompt("Language [en/fr]")
		if err != nil {
			return err
		}
		if strings.TrimSpace(language) == "" {
			language = "en"
		}
		uppercase, err := cli.PromptBool("Capitalize words", false)
		if err != nil {
			return err
		}
		copyValue, err := cli.PromptBool("Copy to clipboard", false)
		if err != nil {
			return err
		}

		value, err := generate.Passphrase(generate.PassphraseOptions{
			Words:     words,
			Separator: "-",
			Uppercase: uppercase,
			Language:  language,
		})
		if err != nil {
			return err
		}
		return emit("passphrase", value, copyValue, false)
	default:
		return errors.New("interactive mode expects password, token, uuid, or passphrase")
	}
}

func emit(kind, value string, copyValue, jsonOutput bool) error {
	if copyValue {
		if err := cli.Copy(value); err != nil {
			return err
		}
	}

	if jsonOutput {
		body, err := json.MarshalIndent(output{Type: kind, Value: value}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(body))
		return nil
	}

	fmt.Println(value)
	if copyValue {
		fmt.Fprintln(os.Stderr, "copied to clipboard")
	}
	return nil
}

func printUsage(err error) error {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}

	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  gensafe password|pw --length 20 [--symbols] [--uppercase] [--no-ambiguous] [--copy] [--json]")
	fmt.Fprintln(os.Stderr, "  gensafe token|tok --length 64 [--uppercase] [--copy] [--json]")
	fmt.Fprintln(os.Stderr, "  gensafe uuid|id [--copy] [--json]")
	fmt.Fprintln(os.Stderr, "  gensafe passphrase|pp --words 5 [--lang en|fr] [--separator -] [--uppercase] [--copy] [--json]")
	fmt.Fprintln(os.Stderr, "  gensafe interactive|i")
	if err != nil {
		return err
	}
	return nil
}
