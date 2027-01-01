# AGENTS.md — Règles projet Solstice (Projet Éclipse)

## 1. Lecture obligatoire avant toute tâche
Avant d'écrire du code, lire dans cet ordre :
1. [docs/journal.md](./docs/journal.md) (état actuel et tâche prioritaire)
2. [docs/architecture.md](./docs/architecture.md) (limites des modules)
3. Les décisions pertinentes dans [docs/decisions/README.md](./docs/decisions/README.md)

## 2. Contexte et périmètre actuel (Jalon 1)
Solstice est le serveur local open source (AGPLv3) du Projet Éclipse (`GP-Partenaire-Tech/solstice`).
- **Inclus dans le Jalon 1 :** Serveur Windows (Go), lecture bibliothèque Steam locale, mods Thunderstore isolés sans toucher au dossier d'origine du jeu, pilotage transparent de Sunshine, appairage par QR code, test jeu distant via Tailscale, client Android (Moonlight standard puis fork dédié hors de ce dépôt).
- **Hors périmètre Jalon 1 :** Serveur Linux, Epic/GOG/Amazon/Game Pass, Steam Workshop, Nexus Mods, thèmes communautaires tiers, comptes utilisateurs publics, infrastructure Cloud (Equinox). Ne pas coder ces éléments sans issue dédiée.

## 3. Stack technique
- **Backend / Cœur :** Go (exécutable autonome, zéro dépendance runtime pour l'utilisateur).
- **Interface / Thèmes :** TypeScript, HTML, CSS (embarqués dans le binaire Go via `go:embed`).
- **Streaming :** Sunshine piloté en tant que processus externe (ne jamais intégrer son code source C++ dans ce dépôt).

## 4. Règles d'architecture strictes
1. **Déploiement non destructif obligatoire :** ne JAMAIS modifier, écraser ou supprimer un fichier original d'un jeu. Toute activation/désactivation de mod passe par `internal/mods/fs/` avec tests d'intégrité avant/après et rollback en cas de crash.
2. **Isolation des boutiques :** chaque boutique implémente une interface dans `internal/store/`. Aucune logique spécifique à Steam ne doit fuiter dans `internal/mods/` ou `internal/api/`.
3. **Un seul cœur (PC + Cloud) :** aucune configuration ne doit dépendre exclusivement de l'interface graphique. Toute option doit être pilotable par fichier de configuration ou variables d'environnement.
4. **Expérience néophyte testable :** zéro terminal, zéro édition manuelle de fichier pour l'utilisateur final. L'utilisateur ne doit jamais ouvrir l'interface de Sunshine. Toute option avancée doit être masquée derrière « Configuration avancée » avec avertissement et bouton « Revenir aux réglages recommandés ».
5. **Sécurité & conformité :** ne jamais stocker de mots de passe de boutiques en clair. Ne jamais coder en dur des seuils légaux/âge par pays (prévoir une configuration externe le moment venu).
6. **Propriété intellectuelle :** ne jamais inclure de logos, icônes ou noms protégés (PlayStation, Xbox, Nintendo, Steam) dans les thèmes officiels.

## 5. Workflow obligatoire
- **1 issue GitHub = 1 petite fonctionnalité = 1 branche dédiée.**
- Toujours proposer un **plan court** (fichiers impactés, tests prévus) et attendre validation avant d'implémenter.
- Écrire des tests unitaires pour toute logique métier (mock du système de fichiers et des API externes).
- **Mémoire projet :** à la fin de chaque tâche validée, mettre à jour [docs/journal.md](./docs/journal.md) (et [docs/architecture.md](./docs/architecture.md) si la structure a changé). Utiliser uniquement des liens Markdown standards (`[titre](./fichier.md)`), jamais de `[[wikilinks]]`. Rester concis.

## 6. Commandes de vérification
```bash
# Backend Go
go test -v ./...
go vet ./...
go build ./cmd/solstice

# Frontend TypeScript (dans web/)
npm test
npm run typecheck
npm run build
```
