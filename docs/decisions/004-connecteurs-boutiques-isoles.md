# ADR 004 — Connecteurs boutiques isolés (rejet de Playnite et DroidDeck comme base)

**Statut :** Validée
**Date :** 2027-01-01

## Contexte
L'application doit agréger plusieurs boutiques PC (Steam, Epic, GOG, Amazon Games, Xbox Game Pass). Playnite et DroidDeck ont été évalués.

## Décision
- Ne pas baser Solstice sur Playnite ni sur DroidDeck.
- Isoler chaque boutique derrière une interface Go dédiée (`internal/store/`).
- **Jalon 1 :** lecture directe de la bibliothèque Steam locale.
- **Jalon 2 :** étude de `legendary` (Epic) et `gogdl` (GOG) en connecteurs séparés, ainsi qu'une passerelle optionnelle pour les utilisateurs de Playnite.

## Pourquoi
- **Playnite** (C#, MIT) est lié à Windows 10/11 (incompatible serveur Linux / conteneurs cloud) et sa v11 est réécrite en dépôt privé.
- **DroidDeck** (GPL-3.0) exécute Steam localement sur certaines puces Adreno ; il répond à un autre besoin.
- Pour une seule boutique au Jalon 1, la lecture locale Steam est simple, fiable et sans dépendance externe.

## Conséquences
- Le moteur de thèmes s'inspirera de Playnite sans en dépendre techniquement.
- Toute rupture d'API boutique reste confinée à son connecteur.
