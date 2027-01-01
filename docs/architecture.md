# Architecture Technique — Solstice

**État :** Cible Jalon 1 (avant premier code)
**Dernière mise à jour :** 2027-01-01

## 1. Vue d'ensemble du Projet Éclipse (Multi-repo)

| Dépôt | Visibilité | Licence | Rôle |
|---|---|---|---|
| `solstice` | Public | AGPLv3 + CLA | Cœur serveur Go + interface/thèmes TS (ce dépôt) |
| `eclipse-client-android` | Public (futur) | GPL-3.0 | Client Android léger basé sur Moonlight |
| `equinox` | Privé (futur) | Propriétaire | Orchestration cloud GPU, comptes/RGPD, facturation |

## 2. Architecture interne de `solstice`

```text
+-------------------------------------------------------------------+
|  Client distant (Moonlight Android -> futur eclipse-client)       |
|  Flux vidéo/audio/manette (Sunshine) + Contrôle HTTP/QR code      |
+---------------------------------+---------------------------------+
                                  | Réseau local (ou Tailscale Jalon 1)
                                  v
+-------------------------------------------------------------------+
|  Binaire unique `solstice` (Go + UI Web embarquée)                |
|                                                                   |
|  +------------------+   +-------------------+   +--------------+  |
|  | API HTTP / WS    |   | Moteur de Mods    |   | Connecteurs  |  |
|  | & UI Thémée (TS) |-->| Profils + VFS/FS  |-->| Boutiques    |  |
|  +------------------+   +-------------------+   | (Steam...)   |  |
|            |                     |              +--------------+  |
|            v                     v                                |
|  +------------------+   +-------------------+                     |
|  | Pont Sunshine    |   | Preflight &       |                     |
|  | (config + lancé) |   | Service Windows   |                     |
|  +------------------+   +-------------------+                     |
+---------------------------------+---------------------------------+
                                  | Processus externe (aucun code lié)
                                  v
+-------------------------------------------------------------------+
|  Sunshine (encodage matériel GPU) + Jeu lancé avec mods isolés    |
+-------------------------------------------------------------------+
```

## 3. Responsabilités des modules (`internal/`)

- `internal/config` : lecture/écriture de la configuration (JSON/YAML + variables d'environnement), validation, sauvegarde des valeurs recommandées et réinitialisation complète.
- `internal/preflight` : vérifications système au démarrage et à l'installation (GPU, encodeurs NVENC/AMF/QSV, pilotes, espace disque, connectivité locale).
- `internal/store` : interface `StoreAdapter` (`DiscoverGames`, `GetMetadata`, `BuildLaunchCommand`). Jalon 1 : `internal/store/steam` lit les fichiers locaux Steam (`libraryfolders.vdf`, `appmanifest_*.acf`).
- `internal/mods` : gestion des profils de mods, métadonnées locales, ordre de chargement et sources via interface `ModSource` (Jalon 1 : `internal/mods/thunderstore`).
- `internal/mods/fs` : isolation non destructive. Sous Windows (Jalon 1), utilise un manifeste d'état et des liens symboliques NTFS créés par le service Windows élevé, avec rollback garanti à la fermeture du jeu ou au démarrage après crash.
- `internal/streaming` : gestion du cycle de vie de Sunshine (détection, configuration automatisée, déclaration des applications, génération du payload d'appairage QR code).
- `internal/api` : API REST/WebSocket consommée par l'interface web (`web/`) et, à terme, par le client Android.

## 4. Couche Interface & Thèmes (`web/`)
- Développée en TypeScript, HTML et CSS, compilée puis intégrée dans le binaire Go (`go:embed`).
- Séparation stricte entre le **noyau UI** (appels API, navigation manette, état des téléchargements) et les **thèmes** (mise en page et styles déclarés via manifeste).

## 5. Décisions associées
Consulter l'index complet dans [docs/decisions/README.md](./decisions/README.md).
