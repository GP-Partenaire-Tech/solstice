# ADR 005 — Streaming Sunshine / Moonlight et prototype distant Tailscale

**Statut :** Validée
**Date :** 2027-01-01

## Contexte
Développer un encodeur vidéo basse latence et des clients manette multi-plateformes est hors de portée pour un MVP solo. Le service doit permettre de jouer hors du domicile dès les premiers tests.

## Décision
- Utiliser **Sunshine** côté serveur, installé et configuré automatiquement comme processus externe.
- S'appuyer sur le protocole **Moonlight** côté client : Moonlight Android standard au Jalon 1, puis un client léger dédié (`eclipse-client-android`, GPL-3.0).
- Utiliser **Tailscale** comme prototype de jeu à distance durant le Jalon 1, avant un relais réseau intégré pour les comptes publics.

## Pourquoi
- Réutiliser Sunshine et Moonlight évite des années de R&D vidéo/manette.
- Une webapp seule est limitée par le navigateur (découverte locale et pilotage Moonlight impossibles).
- Piloter Sunshine comme processus externe préserve l'indépendance de licence AGPLv3 de Solstice.
- Tailscale valide l'accès hors domicile sans ouvrir de ports ni développer un relais prématurément.

## Conséquences
- L'utilisateur ne doit jamais ouvrir l'interface web de Sunshine : Solstice gère configuration, appairage QR code et applications.
- Prévoir une abstraction dans `internal/streaming` pour brancher **Wolf (Games on Whales)** dans les conteneurs Linux d'Equinox en Phase 2.
