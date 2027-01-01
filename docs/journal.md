# Journal de bord — Solstice

*Format court pour limiter la consommation de contexte. Mis à jour à la fin de chaque tâche validée.*

## Fait
- **2027-01-01** — Définition du cahier des charges complet ([cahier-des-charges.md](./cahier-des-charges.md)).
- **2027-01-01** — Validation des décisions fondatrices (ADR 001 à 005).
- **2027-01-01** — Création du dépôt `GP-Partenaire-Tech/solstice` (AGPLv3 + CLA), de [AGENTS.md](../AGENTS.md), de la mémoire `docs/` et des automatisations GitHub (CI, Dependabot, templates).

## En cours
- Démarrage du Jalon 1 (Issue #1 : squelette Go + configuration + tests).

## Prochaine étape (Jalon 1)
1. **Issue #1 :** Initialiser le squelette Go (`go.mod`, `cmd/solstice`, `internal/config`, tests unitaires).
2. **Issue #2 :** Implémenter le connecteur Steam local (`internal/store/steam`) en lecture seule.
3. **Issue #3 :** Implémenter le prototype d'isolation non destructive (`internal/mods/fs`) via symlinks NTFS avec manifeste et rollback après crash.
4. **Issue #4 :** Connecter l'API Thunderstore (`internal/mods/thunderstore`) et valider l'installation + lancement d'un vrai jeu moddé sur Windows.
5. **Issue #5 :** Piloter Sunshine automatiquement et valider le streaming Android via Moonlight (local + prototype Tailscale).
