# Journal de bord — Solstice

*Format court pour limiter la consommation de contexte. Mis à jour à la fin de chaque tâche validée.*

## Fait
- **2027-01-01** — Définition du cahier des charges complet ([cahier-des-charges.md](./cahier-des-charges.md)).
- **2027-01-01** — Validation des décisions fondatrices (ADR 001 à 005).
- **2027-01-01** — Création du dépôt `GP-Partenaire-Tech/solstice` (AGPLv3 + CLA), de [AGENTS.md](../AGENTS.md), de la mémoire `docs/` et des automatisations GitHub (CI, Dependabot, templates).
- **2027-01-01** — Issue #4 : Initialisation du squelette Go (`go.mod`, `cmd/solstice` avec `--version`/`--config`, `internal/config` JSON/YAML + env + `ResetToDefaults()` + tests unitaires) et activation de `gomod` dans Dependabot.

## En cours
- Validation et merge de l'issue #4 (`feat/4-go-skeleton-config`).
- *À traiter plus tard (service Windows) :* passer `DataDir` par défaut en chemin absolu (ex. `%ProgramData%\Solstice`) plutôt que relatif (`data`).

## Prochaine étape (Jalon 1)
1. **Issue #5 :** Implémenter le connecteur Steam local (`internal/store/steam`) en lecture seule.
2. **Issue #6 :** Implémenter le prototype d'isolation non destructive (`internal/mods/fs`) via symlinks NTFS avec manifeste et rollback après crash.
3. **Issue #7 :** Connecter l'API Thunderstore (`internal/mods/thunderstore`) et valider l'installation + lancement d'un vrai jeu moddé sur Windows.
4. **Issue #8 :** Piloter Sunshine automatiquement et valider le streaming Android via Moonlight (local + prototype Tailscale).
