# Solstice (Projet Éclipse)

**Solstice** est le serveur local open source de streaming et de modding unifié pour jeux PC du **Projet Éclipse**.

Son objectif : permettre à n'importe qui de jouer à sa propre bibliothèque de jeux PC — moddés en un clic et sans jamais altérer les fichiers d'origine — depuis n'importe quel écran (PC, smartphone, tablette, SmartTV), en moins de 10 minutes d'installation.

## État du projet
**En cours : Jalon 1 (Preuve de concept locale — Windows).**
- Lecture locale de la bibliothèque Steam.
- Activation et désactivation non destructive de mods Thunderstore (liens symboliques NTFS via service système).
- Pilotage transparent de Sunshine et streaming vers Android via Moonlight (+ prototype d'accès distant Tailscale).

## Documentation & Mémoire projet
Le dossier [`docs/`](./docs/) est un coffre compatible Obsidian et GitHub :
- [Cahier des charges](./docs/cahier-des-charges.md)
- [Architecture technique](./docs/architecture.md)
- [Journal de bord](./docs/journal.md)
- [Décisions d'architecture (ADR)](./docs/decisions/README.md)
- [Règles pour les agents IA](./AGENTS.md)

## Licence & Contributions
Distribué sous licence **GNU AGPLv3** (voir [LICENSE](./LICENSE)).
Toute contribution est soumise aux règles et au CLA décrits dans [CONTRIBUTING.md](./CONTRIBUTING.md).
