---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: fr
title: Services et infrastructure AWS pour créer des applications GenAI, et leurs compromis de coût
summary: Quel service AWS convient à quel besoin GenAI (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro), pourquoi
  les services gérés aident, et comment la tarification à la demande, par lots, Provisioned Throughput, les Régions et les modèles personnalisés
  modifient le coût.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Un assureur de taille moyenne a approuvé quatre idées GenAI et dispose d'une petite équipe plateforme. Les sinistres veulent un outil de synthèse de documents. L'équipe de data science veut expérimenter avec un modèle à poids ouverts (open-weights) qu'elle peut inspecter. L'informatique veut un agent interne qui crée des tickets de support. Les analystes métier veulent poser des questions sur leurs données en langage courant. Le responsable plateforme doit recommander quels services AWS utiliser, et le partenaire financier demande un modèle de coûts avant toute mise en production : « Que payons-nous, quand, et qu'advient-il de la facture si l'usage double ? »
:::

## Ce qu'il faut savoir

### Les principales options AWS pour la GenAI

| Service | Ce que c'est | Idéal pour |
|---|---|---|
| Amazon Bedrock | Service entièrement géré pour utiliser des modèles de fondation d'AWS et d'autres fournisseurs via une API unique, avec Knowledge Bases, Guardrails, évaluations et personnalisation de modèles | La plupart des applications GenAI : appeler un FM sans gérer d'infrastructure |
| Amazon SageMaker AI | Plateforme pour construire, entraîner, ajuster finement et héberger des modèles sur des instances de votre choix | Contrôle total des modèles, de l'entraînement et de l'hébergement |
| SageMaker JumpStart | Catalogue au sein de SageMaker AI proposant des modèles pré-entraînés et ouverts à déployer et ajuster dans votre compte | Expérimenter des modèles ouverts sur vos propres points de terminaison |
| Amazon Bedrock AgentCore | Services de plateforme pour déployer et exploiter des agents à grande échelle (Runtime, Memory, Gateway, Identity, Policy, Observability) | Agents de production avec n'importe quel framework ou modèle |
| Strands Agents | SDK open source d'AWS pour développer des agents en code | Écrire la logique d'agent exécutée sur AgentCore ou ailleurs |
| Amazon Quick | Espace de travail IA pour les utilisateurs métier : recherche, flux automatisés, tableaux de bord, assistants | Utilisateurs métier exploitant les données d'entreprise et l'IA sans coder |
| Kiro | Outil de développement IA d'AWS pour écrire et modifier du code avec des agents | Développeurs qui construisent les applications |

### Avantages des services GenAI AWS

- **Accessibilité et barrière d'entrée réduite** : appelez un modèle via une API ; aucun cluster GPU à construire.
- **Efficacité et mise sur le marché rapide** : des fonctionnalités gérées (récupération, garde-fous, évaluation) remplacent des mois de développement sur mesure.
- **Rentabilité (Cost-effectiveness)** : paiement à l'usage à la demande ; aucun matériel inactif pour les prototypes.
- **Capacité à atteindre les objectifs métier** : le choix parmi de nombreux modèles vous permet d'adapter la qualité et le prix à chaque cas d'usage.

### Bénéfices de l'infrastructure AWS

- **Sécurité** : contrôle d'accès IAM, chiffrement avec AWS KMS, connectivité privée avec AWS PrivateLink, journalisation avec AWS CloudTrail.
- **Conformité** : les services AWS sont couverts par de nombreux programmes de conformité ; les rapports sont disponibles dans AWS Artifact.
- **Responsabilité partagée** : AWS sécurise l'infrastructure ; vous sécurisez vos données, vos accès, vos invites et votre application.
- **Sécurité des contenus (Safety)** : des outils tels qu'Amazon Bedrock Guardrails aident à filtrer les contenus nuisibles.
- **Traitement des données** : Amazon Bedrock documente que les fournisseurs de modèles n'ont pas accès aux invites et complétions des clients dans les comptes de déploiement de modèles Bedrock.

### Compromis de coût

| Option | Mode de facturation | Compromis |
|---|---|---|
| À la demande (On-demand) | Par jeton d'entrée et de sortie | Sans engagement, paiement uniquement à l'usage ; soumis aux quotas et à une capacité partagée |
| Inférence par lots (Batch inference) | Par jeton à un tarif inférieur à celui à la demande | Les résultats arrivent plus tard ; adapté aux grands travaux hors ligne |
| Provisioned Throughput | Par heure et par unité de modèle, avec engagement optionnel d'un mois ou de 6 mois | Capacité garantie pour un volume élevé et régulier ; vous payez même en cas d'inactivité ; requis pour certains modèles personnalisés |
| Niveaux de service | Priority coûte plus cher que standard ; flex coûte moins cher | Arbitrage entre le prix et la priorité de latence |
| Inférence inter-Régions (Cross-Region inference) | Route les requêtes entre Régions d'une zone géographique | Meilleure disponibilité et meilleur débit ; vérifiez les règles de résidence des données |
| Modèles personnalisés | Coût d'entraînement par jeton traité, plus stockage mensuel du modèle, plus inférence | Meilleure performance sur la tâche ; coût et maintenance supplémentaires |
| Auto-hébergement sur SageMaker AI | Par heure d'instance | Contrôle complet ; vous payez la capacité qu'elle soit utilisée ou non |

Autres facteurs figurant dans la liste de l'examen : **réactivité** (les modèles plus rapides et la capacité prioritaire coûtent plus cher), **disponibilité et redondance** (les conceptions multi-Régions coûtent plus cher), **performance** (les modèles plus grands coûtent plus cher par jeton) et **couverture régionale** (tous les modèles ne sont pas présents dans toutes les Régions).

## Comment cela fonctionne en pratique

Le responsable plateforme rédige la recommandation et un modèle de coûts.

```text
Recommandation de plateforme GenAI (PLAT-58)

1. Synthèse de documents de sinistres
   Service : Amazon Bedrock, à la demande, modèle texte de taille moyenne
   Arriéré nocturne d'anciens sinistres : inférence par lots Bedrock (tarif réduit)
2. Expérimentations à poids ouverts
   Service : SageMaker JumpStart, déploiement sur un point de terminaison SageMaker AI dans le compte data science
   Maîtrise des coûts : arrêt automatique des points de terminaison de dev à 19h00
3. Agent du centre de services
   Service : code Strands Agents sur AgentCore Runtime, API tickets via AgentCore Gateway
4. Questions des analystes sur les données
   Service : Amazon Quick pour les utilisateurs métier

Modèle de coûts pour l'élément 1 (mensuel)
  Nouveaux sinistres : 40 000 x (3 000 jetons d'entrée + 400 jetons de sortie)
  Entrée : 120 M de jetons   Sortie : 16 M de jetons  -> tarif public à la demande x volume
  Arriéré : 200 000 sinistres en une fois -> inférence par lots au tarif réduit par lots
  Si l'usage double : le coût à la demande double linéairement
  Point de revue : si le volume régulier dépasse le seuil de rentabilité avec Provisioned Throughput,
                   comparer le tarif d'engagement 1 mois par unité de modèle à la dépense à la demande
```

### Lire le seuil de rentabilité

Le coût à la demande croît en ligne droite avec les jetons. Provisioned Throughput est un tarif horaire fixe par unité de modèle. À volume faible ou irrégulier, le mode à la demande est moins cher car vous ne payez rien en période d'inactivité. À volume élevé et régulier, le tarif forfaitaire peut être inférieur à la facture en jetons, et il garantit également la capacité. Le responsable plateforme instaure une revue mensuelle : lorsque la dépense à la demande pour le synthétiseur dépasse le coût des unités de modèle nécessaires, l'équipe réalise un test et tranche.

### Choix de la Région

L'assureur doit conserver les données de sinistres dans l'UE. L'équipe sélectionne une Région de l'UE où le modèle choisi est disponible et, si elle utilise l'inférence inter-Régions, un profil géographique UE afin que les requêtes restent à l'intérieur des Régions de l'UE.

### Exemple détaillé : acheminer chaque charge de travail et comparer son coût

Si le volume des sinistres est incertain, l’assureur devrait commencer par utiliser Amazon Bedrock à la demande pour résumer les déclarations. Cela évite de payer une capacité provisionnée pendant que l’équipe mesure encore la taille des demandes et la qualité des résultats. Si les anciens dossiers peuvent attendre un traitement planifié, l’inférence par lots peut convenir à ce retard de traitement. Comparer les deux options avec le même nombre de documents, le même total de tokens et les mêmes contrôles d’acceptation. Le tarif inférieur des lots n’est avantageux que si le délai de livraison répond aux besoins des opérations de gestion des sinistres.

Le groupe de science des données a un autre besoin : examiner et expérimenter un modèle ouvert. SageMaker JumpStart permet de déployer un modèle choisi sur un point de terminaison SageMaker AI. L’équipe devrait inclure les heures de fonctionnement du point de terminaison dans l’estimation, car il peut occasionner des frais lorsqu’il est inactif. L’arrêt automatique des points de terminaison de développement réduit le temps de fonctionnement inutilisé, tandis que la disponibilité en production nécessite une conception et une analyse des coûts distinctes.

Pour l’agent du centre de services, Strands Agents peut définir la logique de l’agent et AgentCore peut l’exécuter et l’exploiter. Gateway peut exposer l’API des tickets en tant qu’outil. L’équipe de la plateforme reste responsable des autorisations, des contrôles d’identité et des règles d’action pour la création de tickets. Pour les analystes qui ont besoin d’un espace de travail destiné aux activités métier, Amazon Quick convient mieux que la création d’un agent personnalisé uniquement pour offrir un accès en langage naturel.

L’examen mensuel devrait suivre les nombres réels de tokens en entrée et en sortie, le volume de traitement par lots, les heures de fonctionnement des points de terminaison et le temps de réponse. Si l’utilisation interactive devient régulière, comparer les dépenses mesurées à la demande avec l’engagement Provisioned Throughput nécessaire. Vérifier la disponibilité du modèle et l’exigence de l’assureur concernant les données dans l’UE avant de choisir une Region ou un profil d’inférence interrégional. La recommandation dépend du calendrier de la charge de travail, des besoins de contrôle et de l’utilisation mesurée, plutôt que du choix d’un seul service pour toutes les équipes.

:::predict L’équipe des sinistres peut attendre la nuit pour traiter un arriéré, mais les nouveaux dossiers nécessitent une réponse interactive et le volume mensuel reste incertain. Quelles options d’inférence conviennent à ces deux charges de travail ?
Utiliser le mode à la demande pour les nouveaux dossiers et évaluer l’inférence par lots pour l’arriéré, puisque les résultats peuvent attendre. Mesurer les deux options avec les volumes réels de tokens et l’échéance de traitement de l’arriéré. Ne pas s’engager dans Provisioned Throughput avant que la demande interactive soit assez régulière pour justifier le paiement horaire de la capacité.
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "Adapter le coût du service au calendrier de la charge de travail",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "L’assureur traite de nouveaux sinistres de façon interactive et dispose d’un important arriéré qui peut être traité pendant la nuit. Le volume mensuel n’est pas encore prévisible. Comment le responsable de la plateforme devrait-il commencer la comparaison des coûts ?",
      "choices": [
        {
          "label": "Lancer les demandes interactives à la demande et comparer l’inférence par lots pour l’arriéré traité pendant la nuit.",
          "verdict": "best",
          "outcome": "Chaque charge de travail est associée à son délai de réponse pendant que l’utilisation est mesurée.",
          "explain": "Le mode à la demande évite un engagement de capacité, et le traitement par lots convient aux tâches qui peuvent attendre.",
          "next": "endpoint-hours"
        },
        {
          "label": "Acheter Provisioned Throughput pour les deux charges de travail avant de mesurer la demande.",
          "verdict": "avoid",
          "outcome": "L’assureur risque de payer une capacité que la charge de travail incertaine n’utilisera pas.",
          "explain": "Il est difficile de justifier un engagement horaire fixe avant que le volume soit régulier."
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "Des scientifiques des données déploient un modèle ouvert sur un point de terminaison SageMaker AI pour des expérimentations en journée. Le point de terminaison reste actif toute la nuit sans recevoir de demandes. Que faut-il inclure dans la recommandation de coût ?",
      "choices": [
        {
          "label": "Inclure les heures de fonctionnement du point de terminaison et définir un calendrier d’arrêt approuvé pour l’utilisation en développement.",
          "verdict": "best",
          "outcome": "L’estimation tient compte de la durée d’utilisation de la capacité et élimine les périodes d’inactivité évitables.",
          "explain": "Les heures de fonctionnement du point de terminaison font partie du coût, même lorsqu’aucune expérimentation n’est en cours."
        },
        {
          "label": "Ne compter que les tokens générés pendant l’utilisation du modèle par un scientifique.",
          "verdict": "avoid",
          "outcome": "L’estimation omet les frais liés au temps d’inactivité du point de terminaison.",
          "explain": "La capacité d’un point de terminaison autogéré peut être facturée à l’heure par instance, même sans trafic."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Acheter du Provisioned Throughput pour un pilote.** Les engagements conviennent à un volume régulier et prouvé ; commencez à la demande.
- **Utiliser des appels en temps réel pour de gros arriérés.** L'inférence par lots est moins chère lorsque les résultats peuvent attendre.
- **Laisser tourner des points de terminaison SageMaker AI.** Les points de terminaison auto-hébergés facturent à l'heure même sans trafic.
- **Supposer que chaque modèle existe dans chaque Région.** Vérifiez la disponibilité du modèle et la résidence des données avant de concevoir.
- **Oublier la part de sécurité du client.** AWS sécurise le cloud ; vous sécurisez vos données, vos accès et votre application.
:::

:::exam-lens Points clés de l'examen
- Associer un besoin à Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick ou Kiro.
- Expliquer les avantages des services GenAI gérés : barrière réduite, rapidité, efficacité, coût.
- Décrire les bénéfices de l'infrastructure AWS en matière de sécurité, conformité et responsabilité partagée.
- Comparer les coûts à la demande, par lots, Provisioned Throughput et de modèles personnalisés, ainsi que l'effet de la latence, de la disponibilité et de la Région.
:::

## Résumé

- Bedrock est la voie gérée vers de nombreux FM ; SageMaker AI et JumpStart donnent le contrôle complet des modèles ouverts.
- AgentCore exploite les agents ; Strands Agents les construit ; Amazon Quick sert les utilisateurs métier ; Kiro sert les développeurs.
- Le mode à la demande facture par jeton, le traitement par lots est moins cher pour les tâches hors ligne, et Provisioned Throughput achète une capacité fixe à l'heure.
- Les modèles personnalisés ajoutent des coûts d'entraînement et de stockage ; les points de terminaison auto-hébergés facturent lorsqu'ils sont inactifs.
- Les choix de Région, de disponibilité et de latence modifient tous la facture.
