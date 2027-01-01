# Cahier des Charges — Projet Éclipse (Solstice & Equinox)

**Version :** 1.1
**Dernière mise à jour :** 2027-01-01

## 1. Vision
Permettre à n'importe qui de jouer à sa propre bibliothèque de jeux PC — moddés simplement — depuis n'importe quel écran (PC portable, smartphone, tablette, SmartTV) avec une manette ou un clavier/souris, sans matériel coûteux ni configuration complexe.

Le projet repose sur deux produits partageant le même cœur applicatif :
- **Solstice (Local, Open Source AGPLv3) :** serveur installé gratuitement sur le PC du joueur.
- **Equinox (Cloud, Service payant — dépôt privé) :** infrastructure managée exécutant le cœur Solstice à la demande dans le cloud.

## 2. Public cible et règle d'or UX
Le service s'adresse en priorité aux **néophytes et joueurs casual** (et non aux seuls *power-users*).
- **Objectif mesurable :** de l'installation au premier jeu lancé en **moins de 10 minutes**, sans jamais ouvrir un terminal ni éditer un fichier texte.
- **Diagnostic automatique :** vérification au démarrage du GPU, de l'encodage matériel, des pilotes, du disque et du réseau (prérequis minimaux validés sur de vraies machines avant publication).
- **Transparence réseau/streaming :** Sunshine est installé et configuré automatiquement ; appairage client via QR code ou code court.
- **Mode avancé encadré :** une section « Configuration avancée » existe pour les utilisateurs experts, accompagnée d'un avertissement de non-garantie et d'un bouton **« Revenir aux réglages recommandés »**.

## 3. Périmètre fonctionnel par jalon

### Jalon 1 — Preuve de concept locale (Solstice v0.1)
*Objectif principal à prouver sur de vrais jeux : activer et désactiver un mod sans jamais altérer le dossier d'origine du jeu.*
- **Serveur :** Windows (installateur `.exe` avec élévation UAC standard).
- **Client cible :** Smartphone / tablette Android (Moonlight standard puis app légère dédiée).
- **Boutique :** Steam uniquement (lecture directe de la bibliothèque locale).
- **Mods :** Thunderstore (profils simples, isolation non destructive).
- **Accès :** jeu local par QR code + prototype d'accès distant via Tailscale.

### Jalon 2 — Solstice v1.0 (Local complet)
- **Serveur :** ajout du support Linux (paquet `.deb` Ubuntu/Debian) + mode CLI/variables d'environnement.
- **Boutiques :** connecteurs isolés pour Epic Games, GOG, Amazon Games / Prime Gaming et Xbox Game Pass PC (Windows uniquement).
- **Mods :** ajout de Mod.io, CurseForge, puis étude Steam Workshop ; export/import de profils JSON.
- **Interface & Thèmes (inspiration Playnite) :**
  - Mode Plein Écran (10-foot UI 100 % manette) et Mode Bureau.
  - 2 à 3 thèmes officiels visuellement neutres.
  - SDK de thèmes documenté (HTML/CSS/TS + manifeste JSON) permettant à la communauté de créer et partager des thèmes tiers (inspirations Big Picture, PS5, Xbox, etc.) sans risque de propriété intellectuelle sur le dépôt officiel.
- **Clients :** application légère dédiée Android (dépôt `eclipse-client-android`, GPLv3), puis extension iOS, TV et évaluation client web.

### Jalon 3 — Equinox (BYOC puis Bêta Cloud Linux)
- **Mode BYOC :** déploiement automatisé du binaire Solstice sur une instance GPU louée par l'utilisateur avec extinction automatique.
- **Cloud Linux managé (conteneurs) :**
  - Fichiers de base des jeux mutualisés en lecture seule (*copy-on-write* / OverlayFS).
  - Stockage personnel facturé uniquement sur la couche différentielle (50 Go à 250 Go+ pour mods, configs et sauvegardes).
  - Qualité vidéo : HD (1080p 60 FPS) et QHD/4K (jusqu'à 4K 60 FPS).
- **Facturation hybride sans engagement :**
  - Paliers mensuels Casual (base 10–15 h/mois, paliers supérieurs en heures et Go).
  - Mode consommation réelle (*pay-as-you-go*) avec marge transparente.
- **Protection automatique contre la facturation inutile :**
  - J+30 d'inactivité : détection.
  - J+45 (1 mois + 15 jours) : mise en pause automatique de l'abonnement + e-mail d'information.
  - J+365 en pause : relances préalables avec lien d'export des sauvegardes et listes de mods, puis suppression définitive du compte et de toutes les données.

### Jalon 4 — Passage à l'échelle (Equinox v2)
- Palier **Cloud Windows** (VM avec licences) débloquant Xbox Game Pass PC et les jeux à anti-triche noyau.
- Intégration OAuth2 officielle avec **Nexus Mods**.
- Déploiement multi-régions (latence cible inférieure à 35 ms).

## 4. Comptes, conformité internationale et protection des mineurs
*Conçus dès l'architecture, implémentés uniquement après validation technique du Jalon 1.*
- **Zone de lancement Equinox :** France, Union Européenne et Royaume-Uni, avec architecture extensible (RGPD, UK GDPR, Children's Code, CCPA/CPRA, LGPD, PIPL, LPRPDE, DPDP Act).
- **Identification sans friction :** SSO tiers (Google, Apple, Meta…) ou compte natif à collecte minimale.
- **Règles d'âge externalisées :** les seuils de consentement parental varient selon le pays (13 ans UK, 15 ans FR, 16 ans DE ; UK Children's Code pour les moins de 18 ans). Toutes les règles nationales doivent résider dans une **configuration dédiée**, jamais dans le code.
- **Comptes familiaux :** un parent crée et supervise le compte enfant avec collecte minimale, réglages protecteurs par défaut (aucun profilage ni publicité ciblée) et filtre d'âge pour les mods adultes.
