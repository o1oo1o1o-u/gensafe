# gensafe

`gensafe` est un petit outil en ligne de commande en Go pour generer des secrets courants: mots de passe, tokens, UUID et passphrases lisibles.

## Installation

```powershell
go build -o gensafe.exe .\cmd\gensafe
```

## Commandes

```powershell
gensafe password --length 20
gensafe pw --length 24 --symbols --uppercase --no-ambiguous
gensafe token --length 64 --copy
gensafe tok --length 48 --json
gensafe uuid
gensafe id --json
gensafe passphrase --words 5 --lang en
gensafe pp --words 6 --lang fr --separator "-"
gensafe interactive
gensafe i
```

## Options utiles

- `--copy` copie le resultat dans le presse-papiers
- `--json` exporte une sortie exploitable par script
- `--uppercase` active les majuscules pour les mots de passe, tokens ou passphrases
- `--no-ambiguous` retire les caracteres ambigus comme `0`, `O`, `1`, `I`, `l`
- `--lang en|fr` choisit la langue des passphrases

## Structure

- `cmd/gensafe/` contient le point d'entree du binaire
- `internal/app/` contient le parsing CLI et le routage des commandes
- `internal/generate/` contient la logique de generation et les listes de mots
- `internal/cli/` contient les interactions terminal et presse-papiers

## Developpement

```powershell
go fmt ./...
go build ./...
go test ./...
go run .\cmd\gensafe password --length 24 --symbols
```

Le projet utilise uniquement la bibliotheque standard pour rester simple et portable.
