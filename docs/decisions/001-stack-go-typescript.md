# ADR 001 — Stack serveur Go et interface TypeScript

**Statut :** Validée
**Date :** 2027-01-01

## Contexte
Le serveur Solstice doit s'installer simplement sur des PC grand public (Windows `.exe`, puis Linux `.deb`) tout en tournant à l'identique en ligne de commande dans des conteneurs Linux cloud pour Equinox. L'interface et le futur moteur de thèmes doivent fonctionner sur tous les écrans.

## Décision
- **Serveur / Cœur :** Go (binaire autonome statique avec l'UI embarquée via `go:embed`).
- **Interface & Moteur de thèmes :** TypeScript, HTML, CSS.

## Pourquoi
- Python complique la distribution grand public sous Windows (packaging lourd, faux positifs antivirus récurrents). PHP est inadapté à un service système local.
- Go compile un exécutable unique pour Windows et Linux, simplifie l'installation néophyte et se conteneurise nativement pour le cloud.
- TypeScript/HTML/CSS est le standard le plus accessible pour un SDK de thèmes communautaires.

## Conséquences
- Légère courbe d'apprentissage initiale sur Go, compensée par la clarté du langage et l'accompagnement par agent IA.
- Architecture découpée en packages Go simples et testables (`go test ./...`).
