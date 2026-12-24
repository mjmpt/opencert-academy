---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: fr
title: "Tarification du calcul AWS : engagement, interruption, capacité et licences"
summary: "Choisir un modèle d'achat selon la stabilité de la charge, sa tolérance aux interruptions, ses besoins de capacité et ses exigences de licence, puis comparer l'engagement à l'usage réel."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Renouvellement du calcul pour l'analyse vidéo
Une petite entreprise d'analyse vidéo doit réexaminer quatre coûts de calcul avant de renouveler son budget annuel. Son API client fonctionne toute la journée, sa file d'encodage nocturne peut s'interrompre puis reprendre à partir de points de contrôle, une licence de base de données dépend des sockets physiques, et une démonstration client est prévue dans une Availability Zone précise. La finance veut réduire la facture, mais l'équipe plateforme doit prouver que l'API reste disponible et que le traitement par lots tolère les interruptions. La décision part des mesures de charge, pas de la remise affichée la plus élevée.
:::

## Associer les options d'achat aux preuves de charge

| Option | Engagement et principe de facturation | Cas adapté | Preuves à recueillir avant le choix |
|---|---|---|---|
| **On-Demand Instances** | Aucun engagement à long terme. Le calcul utilisé est facturé selon les règles du service. | Nouveau service, test court ou pic variable. | La base d'usage est inconnue ou varie trop pour justifier un engagement. |
| **Compute Savings Plans** | Engagement sur un montant de calcul horaire stable pendant un ou trois ans. | Base prévisible susceptible de migrer entre EC2, AWS Fargate et AWS Lambda. | Recommandations de Cost Explorer et base horaire prudente pour les services envisagés. |
| **EC2 Instance Savings Plans** | Engagement horaire pour une famille d'instances EC2 dans une Région pendant un ou trois ans. | Famille et Région prévisibles, avec une certaine souplesse de taille, de système d'exploitation ou de mode de location (tenancy). | Famille et Région stables, usage mesuré supérieur à l'engagement proposé. |
| **Reserved Instances** | Engagement sur une configuration correspondante pendant un ou trois ans, en échange d'un tarif réduit. | Configuration EC2 connue, ou service de base de données ou de cache pris en charge. | Attributs correspondants, durée, paiement et usage prévu pendant toute la durée. |
| **Spot Instances** | Utilisation de capacité EC2 disponible à remise variable. AWS peut interrompre l'instance. | Traitement par lots avec points de contrôle, compilation ou autre tâche tolérante aux interruptions. | Le travail peut enregistrer son état, redémarrer sans dommage et utiliser plusieurs options de capacité adaptées. |
| **Dedicated Hosts** | Hôte physique dédié au compte, avec visibilité sur l'hôte et ses sockets. | Licences liées au serveur, par socket, cœur ou machine virtuelle, et exigences d'isolation. | Conditions de licence, plan d'utilisation de l'hôte et approbation de cette unité de placement. |
| **Dedicated Instances** | Instances sur matériel mono-tenant. | Besoin de matériel dédié sans contrôle au niveau de l'hôte. | Règle ou exigence d'isolation acceptant précisément les instances dédiées. |
| **On-Demand Capacity Reservations** | Réservation de capacité EC2 dans une Availability Zone, au tarif On-Demand. | Événement connu nécessitant le lancement d'instances correspondantes dans une AZ donnée. | Attributs de l'instance, AZ, fenêtre de réservation et plan d'annulation après l'événement. |

Une remise et une garantie de capacité répondent à deux problèmes différents. Un Savings Plan ou une Reserved Instance peut réduire la facture pour un usage correspondant et admissible. Une On-Demand Capacity Reservation est facturée au tarif On-Demand et réserve de la capacité dans une Availability Zone. Elle ne crée pas de remise à elle seule. Une charge admissible peut profiter d'un Savings Plan tout en correspondant à une réservation de capacité, mais ce sont deux décisions distinctes : l'une modifie le tarif de facturation, l'autre protège la capacité.

## Estimer un engagement sans masquer les coûts restants

Les 90 derniers jours de l'API montrent un minimum proche de 7 dollars par heure en semaine et un pic durable proche de 13 dollars pendant les heures ouvrées. Lors de la mise en production des fêtes, la dépense atteint brièvement 19 dollars. Un Compute Savings Plan de 12 dollars par heure pourrait couvrir une part stable de l'usage admissible, y compris après une migration vers Fargate ou Lambda. Cela ne signifie pas que les 12 dollars seront utilisés chaque heure. Si l'usage admissible passe sous l'engagement, la part inutilisée ne devient pas un crédit pour une heure ultérieure. Au-delà, l'usage admissible supplémentaire est facturé selon le tarif applicable.

Une revue utile couvre au moins un cycle d'exploitation complet. Relevez les pics hebdomadaires et saisonniers, repérez les ressources de test temporaires et séparez le calcul du stockage, du réseau, des licences et du support. Comparez l'engagement horaire à une semaine ordinaire de faible demande et à une période chargée. Si une migration vers un autre service est probable, un Compute Savings Plan couvre généralement un éventail plus large qu'un EC2 Instance Savings Plan, notamment EC2, Fargate et Lambda. Si la flotte doit rester dans une famille EC2 et une Région, le plan EC2 Instance peut être étudié. Dans les deux cas, le plan est un engagement financier, pas une instruction qui lance ou maintient des ressources.

Pour une Reserved Instance, vérifiez que la charge réelle correspond aux attributs réservés et que l'organisation utilisera la remise pendant toute la durée. AWS facture la durée entière même si l'instance correspondante est arrêtée ou absente. La réservation n'arrête pas automatiquement une instance à son échéance. À l'expiration, l'instance continue de fonctionner au tarif applicable tant qu'un opérateur ne la modifie ou ne l'arrête pas. Un ticket de renouvellement doit donc préciser la date de fin, le propriétaire, la décision de remplacement et les éléments Cost Explorer utilisés.

Les Savings Plans proposent les paiements **All Upfront**, **Partial Upfront** et **No Upfront**. Ces options indiquent quand l'engagement est payé, pas si l'engagement horaire est facultatif. Les modalités de paiement des Reserved Instances dépendent de l'offre et peuvent inclure un paiement initial ou mensuel. Comparez l'obligation totale sur la durée et le calendrier de trésorerie. « No Upfront » ne veut pas dire « sans engagement ». La remise effective dépend de l'usage admissible, du type choisi et du mode de paiement. Ne reprenez pas un taux maximal public dans un dossier financier sans vérifier le prix correspondant à la charge exacte.

## Traiter Spot comme une politique d'interruption

La file d'encodage enregistre un point de contrôle après chaque segment court et garde le manifeste d'entrée en dehors du worker. Avant d'activer Spot, le propriétaire vérifie qu'un worker peut s'arrêter au milieu d'un segment, reprendre sans corrompre les sorties terminées et éviter de traiter deux fois le même élément client. Une tâche qui ne tolère pas l'interruption ne doit pas être affectée à Spot uniquement parce que le prix est intéressant. Pour une flotte mixte, une orchestration appropriée peut employer des options de placement diversifiées ou optimisées pour la capacité. La décision Cloud Practitioner reste la même : Spot convient seulement si l'application sait gérer une interruption de capacité.

Un pilote à faible risque mesure pendant une semaine le nombre de segments terminés, les tentatives et le délai de reprise. Si une interruption simulée crée une sortie manquante ou une tâche facturable en double, le point de contrôle doit être corrigé avant un déploiement plus large. Un pilote réussi montre que la file retrouve son nombre d'éléments attendu et que chaque objet terminé possède une somme de contrôle vérifiée. Le responsable définit aussi une alerte d'interruption et une solution de repli pour une exécution soumise à une échéance.

## Séparer l’hébergement dédié du contrôle de licence

L'éditeur de la base facture sa licence par socket physique. Dedicated Hosts donnent une visibilité sur le placement de l'hôte et les sockets ou cœurs, ce qui peut aider pour une licence serveur admissible. L'équipe licences doit confirmer les conditions contractuelles et la configuration AWS License Manager avant l'achat. Dedicated Instances offrent du matériel mono-tenant, mais pas le même contrôle physique de l'hôte et des sockets requis ici. Un mauvais choix peut annuler l'économie de calcul si la licence reste facturée ou devient non conforme.

Pour la démonstration annuelle, le responsable de mise en production a besoin de vingt instances correspondantes dans `eu-west-1a` pendant deux jours. Il utilise une On-Demand Capacity Reservation uniquement pour la forme d'instance et la période nécessaires, vérifie l'état de la réservation et ses attributs avant l'événement, puis la supprime après celui-ci. La réservation ne garantit ni la santé de l'application ni la disponibilité du quota. Le procès-verbal d'acceptation consigne l'AZ, le type d'instance, la date cible, le test de lancement et la confirmation de nettoyage. Une réservation peut être facturée même si la capacité reste inutilisée ; ce n'est pas une réserve gratuite.

Les notifications d'interruption Spot sont émises au mieux, sans garantie de réception. Pour un arrêt ou une terminaison, le préavis est normalement de deux minutes. En cas d'hibernation, le processus commence dès l'émission de la notification, sans avertissement de deux minutes. Enregistrez donc les points de contrôle tout au long du travail afin qu'il puisse reprendre même si l'avis arrive trop tard pour terminer un fichier.

:::predict La finance propose une remise de 40 % sur une On-Demand Capacity Reservation de vingt instances et demande si Dedicated Instances satisfont une licence de base de données par socket. Que doit corriger le responsable plateforme ?
Une On-Demand Capacity Reservation réserve de la capacité correspondante dans une AZ précise au tarif On-Demand ; elle ne constitue pas elle-même une remise. Un Savings Plan peut réduire séparément certains frais de calcul admissibles. Dedicated Hosts sont à étudier pour une licence serveur par socket ou par cœur, car ils exposent les informations de l'hôte physique. Dedicated Instances fournissent du matériel mono-tenant sans le même contrôle au niveau de l'hôte.
:::

## Valider un changement d'achat avec quelques preuves

Pour l'API, joignez le graphique d'usage, le type de Savings Plan choisi, le montant horaire, la durée, le mode de paiement et une prévision de ce qui reste hors engagement. Pour la file de traitement, joignez le test des points de contrôle et le résultat d'interruption. Pour la base, joignez l'interprétation de licence approuvée et une estimation du placement sur l'hôte. Pour la démonstration, joignez le test de capacité dans l'AZ et le nom du propriétaire du nettoyage. Ces éléments permettent à la finance de comparer économies et obligations, et aux opérations de vérifier que le service restera utilisable.

Rejetez une proposition si la prévision traite une réservation comme une remise, un engagement horaire comme un plafond mensuel, ignore la durée ou place un travail sans point de contrôle sur Spot. Une solution plus prudente consiste à garder une charge incertaine en On-Demand le temps de mesurer son usage, puis à réexaminer l'achat avec une base observée. Le dossier doit aussi lister les coûts non couverts par l'option d'achat : volumes EBS, transfert de données, licences logicielles et support, par exemple.

:::warning Un engagement ne plafonne pas la facture
Savings Plans et Reserved Instances n'imposent pas de plafond aux dépenses AWS totales. Ils appliquent des avantages de facturation selon leurs règles d'admissibilité, tandis que l'usage excédentaire et les services non couverts peuvent ajouter des frais. Une On-Demand Capacity Reservation peut coûter même si aucune instance n'utilise la capacité réservée. Examinez les rapports d'usage et d'engagement avant de considérer un plan comme un plafond de dépenses.
:::

:::exam-lens Objectif CLF-C02 clf-4.1 : comparer les modèles de tarification
Repérez quatre indices dans le scénario : la **stabilité** peut justifier un engagement ; la **tolérance aux interruptions** peut orienter vers Spot ; un besoin de **capacité dans une AZ** vers une Capacity Reservation ; une **licence serveur ou un contrôle de l'hôte** vers Dedicated Hosts. On-Demand évite une durée d'engagement. Les Savings Plans engagent une dépense horaire pendant un ou trois ans : Compute Savings Plans couvrent EC2, Fargate et Lambda, tandis que les EC2 Instance Savings Plans dépendent d'une famille d'instances et d'une Région. Les Reserved Instances sont des engagements liés à une configuration. Le mode de paiement change le calendrier de trésorerie, pas l'obligation.
:::
