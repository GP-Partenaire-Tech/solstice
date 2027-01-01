# ADR 003 — Isolation non destructive des mods sous Windows

**Statut :** Validée
**Date :** 2027-01-01

## Contexte
La promesse centrale du Jalon 1 est d'activer et désactiver des mods sans jamais altérer le dossier d'origine d'un jeu, tout en restant transparent pour un néophyte (pas de Mode Développeur Windows, pas de terminal).

## Décision
- Demander une **élévation de privilèges standard (UAC)** lors de l'installation sous Windows pour enregistrer un service système léger.
- Utiliser ce service pour gérer l'isolation des mods via **liens symboliques NTFS** avec un journal d'état persistant garantissant le rollback après crash.
- Démarrer l'intégration des mods avec **Thunderstore** plutôt que Steam Workshop.

## Pourquoi
- La création de liens symboliques NTFS requiert des privilèges élevés sous Windows ; une demande UAC unique à l'installation est familière pour tout utilisateur.
- Contrairement aux *hardlinks*, les symlinks fonctionnent entre deux disques différents.
- Contrairement à un VFS noyau (USVFS/ProjFS), les symlinks natifs réduisent la complexité Go et les faux positifs antivirus au Jalon 1.
- Thunderstore expose une API directe et des archives structurées, alors que Steam Workshop dépend du client Steam.

## Conséquences
- `internal/mods/fs` doit impérativement persister un manifeste avant tout déploiement pour retirer exactement les liens créés et restaurer tout fichier déplacé en zone tampon.
- Sous Linux (Jalon 2 / Cloud), cette même interface sera implémentée via OverlayFS.
