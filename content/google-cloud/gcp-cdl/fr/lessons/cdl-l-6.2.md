---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: fr
title: "Exploitation moderne : observabilité, fiabilité, résilience, signaux d'or et SRE"
summary: "Outils de Google Cloud Observability, excellence opérationnelle, fiabilité et haute disponibilité, conception d'une infrastructure et de processus résilients, les quatre signaux d'or, et les SLI, SLO et SLA."
origin: ai-draft
sources:
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["Observability"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Logging"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Profiler"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "Concepts in service monitoring (Google Cloud Observability documentation)"
    checked: 2026-12-23
    expect: ["slo", "error budget"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: Reliability pillar (Google Cloud)"
    checked: 2026-11-24
    expect: ["reliability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Panne de quarante minutes samedi soir à l'heure du dîner
Une application de livraison de repas subit une panne de 40 minutes pendant le pic du samedi, ce qui déclenche des plaintes en ligne. L'ingénieur d'astreinte passe les 25 premières minutes à chercher quel microservice est en panne, car les journaux sont dispersés sur des VM sans tableau commun. Après l'incident, la VP ingénierie demande trois résultats : détecter les problèmes avant que les clients ne publient, convenir de cibles de fiabilité et concevoir les services pour qu'une défaillance n'arrête pas les commandes.
:::

## Google Cloud Observability : cinq outils complémentaires

**Google Cloud Observability** réunit métriques, journaux, traces, profils et erreurs dans une plateforme opérationnelle :

| Outil | Question de diagnostic | Usage en incident |
|---|---|---|
| **Cloud Monitoring** | Le service est-il sain ? Faut-il alerter ? | Tableaux, tests de disponibilité et alertes **SLO** |
| **Cloud Logging** | Quel événement exact s'est produit et quand ? | Journaux centralisés et consultables pour tous les services |
| **Cloud Trace** | Où se cache la latence des appels distribués ? | Repérer un détour lent vers un service de paiement |
| **Cloud Profiler** | Quelles fonctions consomment CPU ou mémoire ? | Optimiser en continu les points chauds avec faible surcharge |
| **Error Reporting** | Quelles erreurs sont nouvelles ou augmentent ? | Regrouper les piles d'appels et signaler les régressions |

## Fiabilité, résilience et quatre signaux clés

L'**excellence opérationnelle** améliore continuellement les systèmes par l'automatisation, des procédures claires et l'apprentissage après incident sans blâme. La **fiabilité** signifie fournir régulièrement la fonction attendue. La **haute disponibilité** réduit les interruptions en supprimant les points de défaillance uniques.

Quatre pratiques renforcent l'infrastructure : **redondance** sur plusieurs zones, **réplication** de copies de secours entre zones ou régions, **infrastructure évolutive** avec équilibrage et mise à l'échelle, et **sauvegardes séparées testées**. La réplication ne remplace pas les sauvegardes : une suppression ou attaque par rançongiciel peut aussi se répliquer.

La pratique **Site Reliability Engineering (SRE)** de Google mesure les services visibles par l'utilisateur avec quatre **signaux clés** :

- **Latence** : durée de traitement des requêtes. Mesurez séparément les requêtes réussies et en échec.
- **Trafic** : volume de demande, requêtes par seconde ou commandes simultanées.
- **Erreurs** : proportion de requêtes échouées, erreurs HTTP 5xx, délais dépassés ou réponse incorrecte.
- **Saturation** : proximité d'une limite pour CPU, mémoire, entrées-sorties disque ou profondeur de file.

## DevOps, SRE, SLI, SLO, SLA et budget d'erreur

**DevOps** rapproche développement et exploitation pour livrer vite et de manière fiable. **SRE** applique l'ingénierie logicielle aux problèmes d'exploitation avec des accords de fiabilité mesurables :

| Terme | Sens simple | Public principal | Exemple de livraison |
|---|---|---|---|
| **SLI** (indicateur) | Mesure quantitative de l'état du service | Ingénierie | Part des appels HTTP 2xx terminés en moins de 500 ms |
| **SLO** (objectif) | Cible interne sur une fenêtre glissante | Ingénierie et produit | 99,9 % des requêtes éligibles respectent l’indicateur sur les 30 derniers jours |
| **SLA** (accord) | Contrat client externe avec recours ou crédits | Clients et juridique | 99,5 % des requêtes éligibles respectent le même indicateur sur 30 jours |

Fixer un SLO **sous 100 %** définit le **budget d'erreur**, fraction acceptable d'interruption ou d'échec, par exemple 0,1 %. Tant qu'il reste du budget, les équipes livrent des fonctions. Une fois le budget consommé par les incidents, elles suspendent les changements risqués et investissent dans la fiabilité.

## Utiliser plusieurs outils d'observabilité pendant un incident

En production, un ingénieur ouvre rarement une seule vue. Chaque outil **Google Cloud Observability** répond rapidement à la question suivante :

1. **Cloud Monitoring** déclenche une alerte quand un signal clé ou taux de consommation SLO dépasse le seuil. Il confirme l'effet client et appelle l'astreinte.
2. **Error Reporting** regroupe immédiatement les piles d'appels identiques et montre si une exception nouvelle a augmenté après un déploiement.
3. **Cloud Trace** montre le temps des requêtes distribuées entre microservices, bases et API externes afin d'identifier le saut qui ajoute la latence.
4. **Cloud Logging** donne les événements structurés, identifiants de requête et informations IAM utiles à la cause racine.
5. **Cloud Profiler** tourne en continu avec peu de surcharge et repère les boucles CPU ou fuites mémoire qui ralentissent et renchérissent le service.

Déplacer les journaux des VM vers **Cloud Logging** centralisé économise des minutes : les ingénieurs interrogent tous les services dans une console au lieu d'ouvrir SSH sur des dizaines de machines.

## Concevoir la résilience de l'architecture et des équipes

La redondance technique traite les pannes matérielles. Répartir le calcul sans état dans **plusieurs zones** survit à la panne d'une zone. Répliquer une base entre **zones ou régions** améliore la disponibilité. Associer **Cloud Load Balancing et autoscaling** absorbe les pics. Mais **la réplication ne remplace jamais les sauvegardes** : une commande accidentelle `DROP TABLE` ou une corruption par rançongiciel peut être copiée immédiatement sur les réplicas. Gardez des sauvegardes automatisées séparées et testez leur restauration.

Les **processus opérationnels** comptent également : procédures courtes liées aux alertes pour aider l'astreinte à 03 h, rotations durables, mises en production progressives canari ou bleu-vert, et revues sans blâme centrées sur les améliorations du système, pas les personnes.

## Comprendre comment le budget d'erreur aligne produit et ingénierie

Le budget s’exprime dans la même unité que l’indicateur. Une disponibilité mesurée dans le temps à 99,9 % autorise environ 43 minutes d’interruption sur 30 jours. Avec un indicateur par requête, 0,1 % des requêtes éligibles peuvent être en échec ou trop lentes. Huit minutes au pic du trafic peuvent donc consommer plus de budget qu’un incident plus long de nuit. Convenez à l’avance des mesures à prendre si le budget est épuisé.

Un tableau **fiabilité** partagé par ingénierie, produit et direction réduit les débats pendant les revues de versions hebdomadaires. Il montre tendances SLI, budget d'erreur restant, alertes de signaux clés et actions issues des dernières revues. Des exercices de bascule trimestriels et des procédures actualisées font de l'excellence opérationnelle un avantage durable pour les lancements sûrs.

## Refaire l'observabilité et la résilience de `order-api`

```text
Service : order-api
  SLI:  Eligible order requests returning HTTP 2xx in < 500 ms / all eligible order requests
  SLO:  At least 99.9% meet that indicator over the latest 30 days
  SLA:  At least 99.5% meet the same indicator over 30 days

Alertes de signaux clés (Cloud Monitoring) :
  Latence    p95 > 800 ms pendant 5 min       -> alerter l'astreinte
  Erreurs    5xx > 1 % pendant 5 min           -> alerter l'astreinte
  Trafic     baisse > 50 % sur la semaine      -> alerter (panne amont possible)
  Saturation CPU > 85 % ou file profonde       -> ticket de revue d'échelle

Résilience :
  Déploiement équilibré sur 3 zones et autoscaling ; base de secours et sauvegardes quotidiennes testées
  Revue sans blâme sous 48 h après chaque alerte
```

Un mois plus tard, la latence des paiements augmente. **Cloud Trace** identifie le prestataire lent et la personne d’astreinte bascule vers le prestataire de secours. L’incident dure huit minutes et ajoute 800 commandes lentes ou en échec. La fenêtre compte deux millions de requêtes éligibles. Un SLO de 99,9 % autorise 2 000 écarts. Avec 1 000 écarts déjà enregistrés, il en reste 200. Notez la durée de l’incident et le nombre de commandes touchées. Ce budget se calcule en nombre de requêtes.

:::predict Une responsable produit propose un SLO interne de disponibilité de 100 % et veut que le SLA externe soit identique. Pourquoi les équipes SRE évitent-elles ces deux choix ?
**Une fiabilité de 100 % est impossible** et bloque les nouvelles fonctions, car chaque version comporte un risque. Garder le **SLA moins strict que le SLO** donne à l'ingénierie une marge pour corriger les problèmes avant les pénalités du contrat.
:::

:::warning Des alertes bruyantes masquent les pannes qui touchent les clients
Alertez l'astreinte sur les **signaux clés et taux de consommation SLO qui affectent les utilisateurs**, pas sur chaque petite pointe CPU. Et testez chaque mois la **restauration des sauvegardes** ; une sauvegarde non vérifiée échoue parfois au pire moment.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-6.2
Distinguez les cinq outils **Google Cloud Observability** (Monitoring, Logging, Trace, Profiler, Error Reporting), nommez les quatre signaux clés (**latence, trafic, erreurs, saturation**), comparez **SLI, SLO et SLA** et expliquez comment le **budget d'erreur** équilibre vitesse produit et fiabilité.
:::
