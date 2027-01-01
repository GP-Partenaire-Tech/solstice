# ADR 002 — Multi-repo progressif et stratégie de licences (AGPLv3 + CLA)

**Statut :** Validée
**Date :** 2027-01-01

## Contexte
Le Projet Éclipse combine un serveur local open source (Solstice), un futur client Android basé sur Moonlight (GPL-3.0) et une plateforme cloud payante (Equinox).

## Décision
1. **Organisation multi-repo progressive :**
   - `solstice` (public) : cœur serveur Go + interface TS.
   - `eclipse-client-android` (public, plus tard) : client léger basé sur Moonlight.
   - `equinox` (privé, Phase 2) : orchestration cloud, comptes/RGPD et facturation.
2. **Licences :**
   - `solstice` sous **GNU AGPLv3** avec **CLA** documenté dans `CONTRIBUTING.md`.
   - `eclipse-client-android` sous **GPL-3.0** (conformité Moonlight).
   - `equinox` sous licence propriétaire.

## Pourquoi
- Le multi-repo garantit une frontière juridique nette entre GPL, AGPLv3 et code privé cloud, tout en limitant le volume indexé par les agents IA.
- L'AGPLv3 empêche un acteur tiers d'exploiter Solstice en SaaS cloud fermé sans publier ses modifications.
- Le CLA permet au mainteneur d'intégrer légalement Solstice dans l'offre commerciale Equinox.

## Conséquences
- Activer la signature CLA avant d'accepter des Pull Requests externes.
- Versionner les contrats d'API HTTP/WS entre `solstice` et les futurs dépôts.
