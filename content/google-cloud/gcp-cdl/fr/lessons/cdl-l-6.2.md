---
id: cdl-l-6.2
exam: gcp-cdl
lang: fr
title: "Exploitation moderne : observabilité, fiabilité, résilience, signaux d'or et SRE"
summary: "Outils de Google Cloud Observability, excellence opérationnelle, fiabilité et haute disponibilité, conception d'une infrastructure et de processus résilients, les quatre signaux d'or, et les SLI, SLO et SLA."
---

## Scénario

Une application de livraison de repas tombe en panne pendant 40 minutes un samedi soir, à l'heure la plus chargée. Les clients se plaignent sur les réseaux sociaux. L'ingénieur d'astreinte a passé les 25 premières minutes à trouver quel service était tombé, car les journaux se trouvaient sur des serveurs séparés et personne n'avait de tableau de bord. Lors de la revue post-incident, le vice-président de l'ingénierie écrit trois actions : « Voir les problèmes avant les clients. Convenir du niveau de fiabilité exigé. Concevoir pour qu'une seule panne n'arrête pas les commandes. »

## Ce qu'il faut savoir

### Google Cloud Observability

**Google Cloud Observability** (anciennement appelé suite d'opérations) est l'ensemble des outils pour surveiller et comprendre les systèmes qui tournent sur Google Cloud et ailleurs :

- **Cloud Monitoring** : collecte des métriques, affiche des tableaux de bord et envoie des alertes lorsqu'une condition est remplie, par exemple un taux d'erreur supérieur à 2 % pendant cinq minutes. Il prend aussi en charge les contrôles de disponibilité et la supervision de services avec des SLO.
- **Cloud Logging** : collecte, stocke, recherche et analyse les journaux des services Google Cloud et des applications, en un seul endroit.
- **Cloud Trace** : suit les requêtes à travers les services et montre où le temps est consommé, afin de trouver les goulets d'étranglement de latence.
- **Cloud Profiler** : échantillonne en continu l'usage du CPU et de la mémoire des applications en cours d'exécution, avec une surcharge faible, et montre quel code consomme le plus de ressources.
- **Error Reporting** : regroupe les erreurs et plantages des applications, les compte et prévient l'équipe lorsque de nouvelles erreurs apparaissent.

| Outil | Question à laquelle il répond |
|---|---|
| Cloud Monitoring | Le système est-il sain maintenant ? Faut-il réveiller quelqu'un ? |
| Cloud Logging | Que s'est-il exactement passé, et quand ? |
| Cloud Trace | Où la requête est-elle lente ? |
| Cloud Profiler | Quel code consomme le plus de CPU ou de mémoire ? |
| Error Reporting | Quelles erreurs sont nouvelles ou en hausse ? |

Moderniser l'exploitation signifie passer de la vérification manuelle des serveurs un par un à une observabilité centralisée et automatisée.

### Termes clés de l'exploitation

- **Excellence opérationnelle** : faire tourner et améliorer les systèmes efficacement, grâce à l'automatisation, à des processus clairs et à l'apprentissage des incidents.
- **Fiabilité** : la capacité d'un système à remplir sa fonction prévue de façon constante, comme les utilisateurs l'attendent.
- **Haute disponibilité** : concevoir un système pour qu'il reste accessible avec un temps d'arrêt minimal, en supprimant en général les points de défaillance uniques.

### Concevoir une infrastructure et des processus résilients

- **Redondance** : dupliquer les composants critiques, par exemple exécuter des instances dans plusieurs zones, pour qu'une panne soit couverte.
- **Réplication** : conserver des copies des données à plusieurs endroits, par exemple une réplique de base de données dans une autre zone ou région.
- **Infrastructure évolutive** : autoscaling et équilibrage de charge pour que le système absorbe les pics au lieu de tomber.
- **Sauvegardes** : copies régulières et testées des données, conservées séparément, pour pouvoir se rétablir après une suppression, une corruption ou un rançongiciel. La réplication seule copie aussi les erreurs.

Les processus comptent autant que l'infrastructure : runbooks, astreintes, revues d'incidents sans recherche de coupable, et entraînement à la reprise.

### Mesurer la performance et la fiabilité : les quatre signaux d'or

La pratique SRE de Google recommande quatre signaux pour tout service exposé aux utilisateurs :

- **Latence** : le temps que mettent les requêtes. Suivez séparément les requêtes réussies mais lentes et les erreurs lentes.
- **Trafic** : la demande que reçoit le système, par exemple en requêtes par seconde.
- **Erreurs** : le taux de requêtes en échec.
- **Saturation** : le degré de remplissage du système, par exemple le CPU, la mémoire ou la profondeur de file d'attente proche de sa limite.

Si vous ne pouvez surveiller que quatre choses, surveillez celles-ci.

### DevOps et Site Reliability Engineering

**DevOps** est une culture et un ensemble de pratiques qui rapprochent développement et exploitation pour livrer des changements vite et de façon fiable. Le **Site Reliability Engineering (SRE)** est la façon dont Google exploite la production : il applique l'ingénierie logicielle aux problèmes d'exploitation et utilise des objectifs de fiabilité mesurables.

- **Indicateur de niveau de service (SLI)** : une mesure de performance, par exemple le pourcentage de demandes de commande qui réussissent en moins de 500 ms.
- **Objectif de niveau de service (SLO)** : la cible d'un SLI sur une période, par exemple 99,9 % des requêtes bonnes sur 30 jours. Un SLO utile est inférieur à 100 %, car l'écart définit le **budget d'erreur** : la part d'indisponibilité que vous acceptez. Tant que le budget reste, les équipes livrent des fonctionnalités ; lorsqu'il est épuisé, elles se concentrent sur la fiabilité.
- **Accord de niveau de service (SLA)** : un contrat avec les clients qui énonce le niveau de service promis et les conséquences, comme des avoirs, s'il n'est pas tenu. Les SLA sont en général moins exigeants que les SLO internes, si bien que l'équipe est prévenue avant de rompre une promesse.

| Terme | Ce que c'est | Public |
|---|---|---|
| SLI | La valeur mesurée | Ingénierie |
| SLO | La cible interne | Ingénierie et produit |
| SLA | La promesse contractuelle avec des conséquences | Clients et juridique |

## Comment cela fonctionne en pratique

L'équipe d'ingénierie rédige son nouveau plan de fiabilité.

```text
Service : order-api
SLI   requêtes bonnes = HTTP 2xx et latence < 500 ms
SLO   99,9 % de bonnes sur 30 jours glissants  (budget d'erreur = 0,1 %, soit environ 43 min)
SLA   99,5 % par mois pour les partenaires restaurants, avec avoirs de service
Alertes sur les signaux d'or (Cloud Monitoring)
  latence    p95 > 800 ms pendant 5 min      -> réveiller l'astreinte
  erreurs    taux 5xx > 1 % pendant 5 min    -> réveiller l'astreinte
  trafic     chute > 50 % vs semaine passée  -> réveiller (panne possible en amont)
  saturation CPU > 85 % ou file d'attente élevée -> ticket, revue de mise à l'échelle
Outils
  journaux de tous les services dans Cloud Logging, requêtes enregistrées par service
  Cloud Trace sur le parcours de paiement ; Error Reporting prévient des nouvelles erreurs
  Cloud Profiler sur order-api pour trouver les chemins de code les plus sollicités
Résilience
  order-api dans 3 zones derrière un équilibreur de charge, autoscaling activé
  base de données avec un réplica de secours dans une autre zone ; sauvegardes quotidiennes, restauration testée chaque mois
Processus
  revue sans recherche de coupable dans les 48 h après chaque appel ; runbook par alerte
```

### Le prochain incident

Un mois plus tard, la latence de l'étape de paiement augmente. Une alerte réveille l'ingénieur d'astreinte dans les cinq minutes. Cloud Trace montre que le retard vient d'un appel à un prestataire de paiement externe. L'équipe bascule vers un prestataire de secours selon le runbook. Impact total pour les clients : huit minutes, dans le budget d'erreur.

### Utiliser le budget d'erreur

La panne de 40 minutes avait consommé l'essentiel du budget du mois ; l'équipe a donc consacré le sprint suivant à des travaux de fiabilité. Quand le budget se reconstitue, le travail sur les fonctionnalités reprend. Le SLO transforme la question « quel niveau de fiabilité est assez bon ? » en un chiffre sur lequel tout le monde s'est accordé.

## Pièges courants

- **Viser 100 % de fiabilité.** C'est irréaliste et bloque les changements ; fixez un SLO inférieur à 100 % avec un budget d'erreur.
- **Confondre SLO et SLA.** Le SLO est la cible interne ; le SLA est le contrat avec des conséquences.
- **Considérer la réplication comme une sauvegarde.** Les répliques copient aussi les suppressions et les corruptions ; conservez des sauvegardes séparées.
- **Alerter sur tout.** Trop d'alertes masquent les vrais problèmes ; alertez sur les signaux d'or et les SLO.
- **Journaux sur chaque serveur.** Centralisez les journaux pour pouvoir les rechercher pendant un incident.
- **Ne jamais tester la restauration.** Une sauvegarde qui n'a jamais été restaurée peut ne pas fonctionner.

## Points clés de l'examen

- Décrire Google Cloud Observability : Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler et Error Reporting.
- Définir excellence opérationnelle, fiabilité et haute disponibilité.
- Reconnaître une conception résiliente : redondance, réplication, infrastructure évolutive et sauvegardes.
- Nommer les quatre signaux d'or : latence, trafic, erreurs, saturation.
- Distinguer SLI, SLO et SLA, et expliquer le budget d'erreur.

## Résumé

- Les outils d'observabilité montrent la santé, les journaux, les traces, les profils et les erreurs en un seul endroit.
- La fiabilité et la haute disponibilité viennent de la suppression des points de défaillance uniques.
- La résilience repose sur la redondance, la réplication, l'autoscaling et des sauvegardes testées.
- Les signaux d'or sont la latence, le trafic, les erreurs et la saturation.
- Les SLI mesurent, les SLO fixent des cibles, les SLA promettent aux clients.
- Les budgets d'erreur équilibrent la vitesse des fonctionnalités et la fiabilité.
