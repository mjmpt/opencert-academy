---
id: cdl-l-4.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.3]
lang: fr
title: "La valeur métier des API et la gestion d'API avec Apigee"
summary: "Ce qu'est une API, comment une organisation crée de nouvelles activités en exposant et en monétisant des API publiques, et ce qu'Apigee API Management apporte en sécurité, contrôle et analyse."
origin: ai-draft
sources:
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apigee", "proxy", "analytics"]
  - url: https://cloud.google.com/apigee/docs/api-platform/monetization/overview
    title: "Apigee monetization overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["monetization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Transformer des fichiers météo envoyés par courriel en produit API
Une entreprise nationale de prévisions météo envoie chaque matin des CSV aux chaînes de télévision. Des compagnies aériennes, jeunes pousses agricoles et applications de livraison demandent désormais un accès programmatique en direct depuis leurs logiciels. Les ventes veulent une facturation selon l'usage, la sécurité craint les robots d'extraction et les attaques par déni de service, et l'ingénierie refuse de laisser les partenaires interroger directement les bases internes. La cheffe de produit résume le mandat : « Publier les prévisions sous forme de produit API sécurisé et en libre-service, avec un revenu prévisible par appel. »
:::

## Qu'est-ce qu'une API et comment crée-t-elle de la valeur métier ?

Une **interface de programmation applicative (API)** définit un contrat stable qui permet à un système de demander des données ou de déclencher une action dans un autre. Par exemple, `GET /v1/forecast?lat=40.4&lon=-3.7` peut renvoyer en JSON les prévisions météo. Une API **découple le consommateur de l'implémentation interne** : le fournisseur peut changer de base ou transférer le calcul des VM vers Cloud Run sans rompre les intégrations partenaires si le contrat API reste stable.

Les API transforment des capacités informatiques internes en moteurs de croissance :

- **Nouveaux revenus et monétisation** : facturer les partenaires par appel, abonnement mensuel par niveau, partage de revenus ou offre développeur freemium.
- **Canaux partenaires et écosystèmes** : des développeurs externes intègrent le service dans leurs applications et élargissent sa portée sans augmenter l'équipe commerciale.
- **Réutilisation interne plus rapide** : les équipes assemblent des API partagées d'identité, de prix et de notification au lieu de reconstruire les mêmes intégrations.
- **Modernisation historique** : placer une API REST propre devant un mainframe ou ERP ancien afin de relier une application mobile moderne sans réécriture risquée.
- **Outils sûrs pour agents IA** : l'**IA agentique** agit sur les systèmes d'entreprise en appelant des API. Une API gouvernée autorise agents internes et partenaires avec authentification et quotas stricts.

Les organisations gèrent souvent trois audiences API : **privée ou interne** pour leurs équipes, **partenaire** pour les fournisseurs sous contrat et **publique** pour des développeurs tiers avec inscription en libre-service.

## Apigee API Management : proxy, sécurité, trafic, portail et revenus

Exposer directement les serveurs backend au trafic externe invite l'extraction de données, les pannes soudaines et les erreurs de facturation. **Apigee**, plateforme Google Cloud de **gestion du cycle de vie des API**, se place entre les appelants externes et les backends sous forme de **proxy API** géré :

| Sans gestion d'API | Avec **Apigee API Management** |
|---|---|
| Les clients externes touchent directement les serveurs backend | Un **proxy API** géré protège et masque les backends |
| Des pointes illimitées saturent les bases | **Limites de débit, quotas, spike arrest** et cache absorbent les pics |
| Identifiants statiques partagés par courriel | **Clés API, OAuth 2.0**, protection contre les menaces et contrôle d'accès |
| Partenaires inscrits manuellement par ticket | **Portail développeur** en libre-service, docs, bac à sable et clés immédiates |
| Aucune visibilité sur les erreurs ou les appelants | **Analyses API** en temps réel sur usage, latence et erreurs |
| Facturation partenaire dans des tableurs | Plans tarifaires et facturation d'usage via **monétisation** |

Apigee aide aussi à la **médiation et au versionnement** : convertir d'anciennes réponses XML en JSON moderne et faire fonctionner `/v1` et `/v2` ensemble pour laisser les partenaires migrer sans rupture.

## Lancer le produit `forecast-api` sur Apigee

```text
Produit API : forecast-api
  Point de terminaison proxy : /v1/forecast -> service météo interne Cloud Run
  Authentification : clé API (niveau gratuit), OAuth 2.0 (offres pro et entreprise)
  Règles de trafic :
    Gratuit       -> 1 000 appels par jour, spike arrest à 10 requêtes/s
    Pro           -> 100 000 appels par jour
    Premium       -> SLA personnalisé et cache proxy de 5 minutes
  Monétisation : facturation automatique par 1 000 appels au-delà du niveau inclus
  Portail développeur : documentation OpenAPI interactive, code exemple, clés en libre-service
  Analyses : principaux partenaires, latence p95, taux d'erreur, demande par point de terminaison
```

Pendant la semaine de lancement, une jeune entreprise agricole obtient une clé gratuite de bac à sable et valide son intégration en un après-midi, sans écrire à l'ingénierie. Quand un robot d'extraction envoie soudain 500 requêtes par seconde à `/v1/forecast` avec cette clé, **spike arrest** bloque immédiatement l'excès au niveau Apigee, avant même que la base backend ne voie la charge.

## Concevoir la tarification et faciliter l'expérience développeur

Transformer une fonction interne en API commerciale demande de la **gestion produit** en plus de l'ingénierie :

- **Niveaux freemium** : offrir un quota quotidien limité pour que développeurs indépendants et partenaires testent les appels sans procédure d'achat.
- **Abonnements par niveau** : regrouper un volume mensuel prévisible, SLA renforcé, assistance prioritaire et identifiants OAuth dédiés.
- **Paiement à l'usage et dépassement** : facturer clairement chaque millier d'appels dépassant le quota engagé, afin que le revenu augmente avec la demande saisonnière.
- **Partage de revenus** : partager les transactions avec une place de marché partenaire ou une plateforme de réservation qui apporte de nouvelles commandes.

L'adoption dépend aussi d'une **intégration fluide**. Un portail développeur **Apigee** propose des schémas OpenAPI interactifs, essais immédiats, extraits de SDK, génération de clés en libre-service et état du service. Chaque minute gagnée lors de l'intégration transforme plus vite un évaluateur curieux en partenaire de production.

## Protéger les API utilisées par les applications et les agents IA

Les API publiques et partenaires servent aussi des **agents IA** automatisés. Un agent peut entrer dans une boucle et faire des dizaines d'appels par seconde s'il ne comprend pas une réponse. Des **quotas par consommateur, portées OAuth 2.0, spike arrest, règles de protection et analyses détaillées** au **proxy Apigee** contiennent les robots et agents défaillants. La sécurité garde un journal d'audit complet, indiquant quelle identité a appelé quelle ressource backend.

## Versionner et retirer les API sans casser les partenaires

Traitez le contrat publié comme une promesse client. Ne renommez pas silencieusement les champs JSON de `/v1/forecast` et ne changez pas leur sens. Publiez une rupture sous `/v2/forecast`, surveillez les utilisateurs de `/v1` avec **Apigee analytics**, envoyez un guide de migration plusieurs mois avant et retirez l'ancienne version après l'arrêt de son trafic.

## Relier le programme API aux indicateurs de direction

Mesurez l'adoption commerciale avec la disponibilité technique. Examinez chaque trimestre : **applications partenaires actives**, **délai jusqu'au premier appel réussi en bac à sable**, **latence p95 et taux d'erreur du proxy**, et **revenu API mensuel**. Ensemble, ces mesures gardent ingénierie, ventes et sécurité alignées sur la croissance fiable sans exposer de base interne.

## Mettre en pratique les revues de sécurité et le cycle partenaire

Avant la mise en production d'un **proxy Apigee**, contrôlez cinq points : authentification par clé API ou OAuth 2.0, quotas et **spike arrest**, suppression des en-têtes internes sensibles dans les erreurs, journalisation analytique structurée et documentation du portail conforme aux schémas actifs. À la fin d'un contrat partenaire, révoquez immédiatement ses clés au proxy. L'intégration perd l'accès sans changement backend, les journaux restent lisibles et la facturation exacte. Révisez le catalogue pour retirer les points de terminaison historiques inutilisés et investir dans les produits partenaires demandés.

:::predict Une campagne partenaire envoie dix fois le trafic API habituel et risque de faire tomber la base de stock. Quelle fonction Apigee protège immédiatement le backend ?
Les contrôles de trafic du proxy Apigee : **limites de débit, quotas et spike arrest**. Ajoutez éventuellement le cache de réponse pour que les lectures répétées n'atteignent jamais la base interne.
:::

:::warning Traitez les API publiques comme des produits gérés, pas comme des scripts temporaires
N'exposez jamais une base interne brute ou un point de terminaison sans version aux partenaires. Placez un **proxy de gestion API Apigee** devant, imposez des quotas par consommateur, publiez une documentation développeur et faites évoluer le contrat avec des versions explicites (`/v1`, `/v2`).
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-4.3
Expliquez comment les **API** découplent appelants et backends, permettent **écosystèmes et monétisation**, et fournissent des outils aux **agents IA**. Retenez les piliers d'**Apigee API Management** : sécurité du **proxy API**, gestion du trafic (quotas, limites, spike arrest), **analyses**, **portail développeur**, versionnement et médiation, **monétisation**.
:::
