---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: fr
title: "Contrôler la facturation AWS : estimer, alerter, analyser et répartir"
summary: "Utiliser Pricing Calculator pour planifier, Budgets pour les seuils, Cost Explorer pour l'analyse et les tags d'allocation activés pour répartir les coûts entre comptes."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Dépassement imprévu sur une subvention de recherche
Une université possède trente comptes AWS membres, séparés selon les subventions de recherche. Après un week-end de congé, un laboratoire découvre qu'un travail GPU expérimental a duré plus longtemps que prévu. La finance doit estimer un remplacement, avertir le laboratoire avant un dépassement, expliquer la facture après la clôture du mois et répartir les dépenses par subvention. Chaque question demande un outil différent. L'université veut une revue en lecture seule et une démonstration de formation sans risque. Personne ne doit créer de budget réel, attacher une action ni modifier la facturation des comptes pendant cette leçon.
:::

## Choisir le bon outil à chaque étape de la facturation

| Question du ticket | Outil | Ce qu'il fournit | Ce qu'il ne fait pas |
|---|---|---|---|
| « Quel pourrait être le coût de cette architecture prévue ? » | **AWS Pricing Calculator** | Estimation modélisée selon les services, Régions, volumes d'usage, remises et hypothèses d'achat. | Il ne montre pas la facture réelle du compte et ne garantit pas l'usage réel. |
| « Les coûts réels ou prévus approchent-ils notre seuil ? » | **AWS Budgets** | Seuils de coût, usage, réservations et Savings Plans, avec alertes et actions de budget facultatives. | Un budget n'est pas un plafond de dépense. L'usage peut augmenter avant l'arrivée d'une notification. |
| « Quel compte, service, Région ou tag explique l'évolution du mois dernier ? » | **AWS Cost Explorer** | Vues interactives, filtres, regroupements, tendances et prévisions des données de coût et d'usage. | Ce n'est pas l'outil qui envoie la notification de seuil d'un budget. |
| « Quelles lignes détaillées justifient la répartition des coûts ? » | **AWS Cost and Usage Report (CUR) ou Data Exports** | Données détaillées de facturation et d'usage pour les rapports et analyses. | Cela ne remplace ni la définition d'un budget ni le choix d'un seuil. |
| « Comment les comptes sont-ils regroupés et facturés ? » | **AWS Organizations** | Comptes membres, unités organisationnelles, facturation consolidée et garde-fous de stratégie. | La facturation consolidée ne fusionne ni les ressources ni les permissions des comptes membres. |
| « À quelle subvention rattacher le coût d'une ressource ? » | **Cost allocation tags ou account tags** | Dimensions de coûts activées pour regrouper les lignes de facturation admissibles. | Un tag de ressource ordinaire n'est pas automatiquement une dimension de facturation active. |

Utilisez Pricing Calculator avant de soumettre un changement. Utilisez Budgets pendant que l'usage s'accumule. Utilisez Cost Explorer pour examiner les données après leur actualisation. Utilisez CUR ou Data Exports si la finance a besoin de lignes détaillées pour ses propres rapports. Une organisation peut combiner ces outils, mais chacun répond à une décision différente.

## Estimer avant de provisionner

Le laboratoire demande un cluster de calcul de remplacement avec une base de données, du stockage et une diffusion vers l'extérieur. L'estimation consigne la Région, la famille et le nombre d'instances, les heures prévues, le volume de stockage, le transfert de données et toute couverture Savings Plan ou Reserved Instance envisagée. Le responsable enregistre le lien de l'estimation et joint les hypothèses au ticket d'architecture. Une deuxième personne vérifie que tous les services figurent dans le calcul et que les hypothèses de durée ou d'engagement correspondent à la proposition.

Une estimation est un modèle, pas une facture. L'usage peut différer des prévisions, les prix et les remises peuvent évoluer, et l'architecture modélisée peut omettre le déplacement de données, le support ou les licences logicielles. Pour comparer des options, changez une hypothèse à la fois : instance plus petite, calendrier d'exécution raccourci, autre classe de stockage ou engagement de calcul. Si une option paraît moins coûteuse parce que l'estimation a oublié les E/S de base de données ou la sortie Internet, la proposition est incomplète. Conservez le lien et le tableau d'hypothèses pour comparer ensuite le rapport Cost Explorer sur le même périmètre.

## Configurer un budget comme contrôle d'alerte

Le tutoriel officiel présente le chemin **Use a template (simplified)** et le modèle **Monthly cost budget**. Le parcours ci-dessous permet d'observer les contrôles réels sans soumettre le formulaire. Les valeurs et l'adresse électronique de démonstration proviennent de l'image source et sont données à titre illustratif. Ne les recopiez pas dans un compte AWS. La valeur par défaut affichée de **100.00 USD** n'est ni une limite de dépense, ni le plafond d'une subvention, ni une autorisation d'achat. La capture montre des alertes à 85 % de dépense réelle, 100 % réelle et 100 % prévisionnelle.

Le walkthrough met un contrôle en évidence à la fois. Examinez d'abord le chemin du modèle simplifié, puis le modèle mensuel, le champ de montant et le récapitulatif des alertes. Les consignes s'arrêtent à la lecture du formulaire. Dans une organisation réelle, un administrateur de facturation habilité doit définir le périmètre, les destinataires, les filtres de coût, les seuils et toute action approuvée avant l'enregistrement. Une alerte finance peut viser un compte, un service, un tag ou une autre dimension prise en charge. La capture montre tous les services ; un budget de subvention réel doit vérifier explicitement son périmètre.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "Lire un modèle de budget mensuel sans le soumettre",
  "trademark": "Captures issues du tutoriel AWS Control Your AWS Costs. Les recadrages retirent l'en-tête de console et les marques du fournisseur, sans modifier les contrôles. Adaptation sous CC BY-SA 4.0. Copyright Amazon Web Services. AWS et AWS Budgets sont des marques d'Amazon.com, Inc. ou de ses filiales. OpenCert Academy est indépendant d'AWS.",
  "steps": [
    {
      "label": "Examiner le chemin du modèle simplifié",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Configuration de budget avec l'option Use a template simplified sélectionnée",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "Lisez le choix sélectionné Use a template (simplified). Ce walkthrough est visuel seulement. Il ne crée ni n'enregistre de budget."
    },
    {
      "label": "Repérer Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Modèle Monthly cost budget sélectionné parmi les modèles AWS",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "Le modèle Monthly cost budget vise un seuil de coût mensuel récurrent. Le choix visible dans cette image ne modifie aucun compte."
    },
    {
      "label": "Lire le champ de montant",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Champ budgeted amount montrant la valeur indicative 100.00",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "100.00 est une valeur d'exemple du tutoriel. Ce n'est pas un plafond et cela n'autorise aucune dépense."
    },
    {
      "label": "Examiner les seuils d'alerte par défaut",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Récapitulatif informatif des seuils d'alerte sur dépenses réelles et prévues",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "Le récapitulatif du modèle montre les dépenses réelles à 85 % et 100 %, et les dépenses prévisionnelles à 100 %. Une notification n'arrête pas les dépenses."
    }
  ]
}
```

### Définir une alerte en gardant la frontière de production explicite

Pour une subvention de recherche approuvée, la finance peut examiner une alerte de coût réel à 70 % de la cible mensuelle et une alerte prévisionnelle à 90 %. Ce sont des choix de politique, pas des valeurs AWS universelles. Une prévision demande assez de données d'usage historique et évolue avec les nouvelles données. Les données Budgets ne sont pas instantanées ; des frais peuvent donc continuer à s'accumuler avant ou après une notification. Un projet peut définir une action, mais celle-ci exige un rôle, une cible précise et une décision de politique explicite. Certaines actions peuvent appliquer une stratégie IAM restrictive ou viser des ressources EC2 ou RDS sélectionnées. Ne les ajoutez pas à la légère à un exercice.

Avant approbation, vérifiez le périmètre du payeur ou du compte, le filtre de subvention, l'abonnement de messagerie et le type de seuil. Un critère d'acceptation positif consiste à confirmer que le périmètre et le destinataire enregistrés correspondent au ticket signé, et que la console affiche le type de coût et la période attendus. Pour le contrôle négatif, recherchez la même subvention dans Cost Explorer et confirmez qu'un tag non activé n'est pas pris à tort pour une dimension valide d'allocation de coût. Si le destinataire est incorrect ou si le budget englobe tous les comptes au lieu d'une subvention, arrêtez et corrigez la conception avant toute sauvegarde.

## Relire le budget enregistré

Dans un compte de formation autorisé, cette lecture contrôle le budget nommé et renvoie sa période et son montant configurés. L'identifiant de compte et la réponse sont des données de démonstration. La limite est un seuil configuré. Vérifiez séparément les filtres et les notifications, puis notez le nom du budget et la date de revue dans le ticket de subvention.

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## Analyser les dépenses et les répartir entre comptes

Après l'actualisation des données du mois, l'université regroupe Cost Explorer par service et compte lié, puis filtre sur le tag de recherche. Elle compare le mois actuel au précédent, vérifie la granularité des dates et détermine si la hausse GPU vient d'une expérience prévue ou d'un worker oublié. Cost Explorer permet une analyse visuelle et des prévisions. Un analyste peut utiliser CUR ou un export pour les lignes détaillées, puis produire un rapport Athena séparé. Conservez les filtres et la période du rapport afin qu'un autre réviseur puisse reproduire l'analyse.

Dans AWS Organizations, le compte de gestion contrôle la facturation consolidée et peut examiner les coûts des comptes membres. Les comptes restent des limites distinctes de ressources et de sécurité même si le paiement est consolidé. L'organisation peut créer des unités organisationnelles et utiliser des Service Control Policies comme garde-fous de permissions maximales, mais une SCP n'est ni une facture ni un tag. Ne prétendez pas qu'un tag posé sur une OU répartit automatiquement les frais des ressources par projet.

Pour les tags d'allocation de coûts définis par l'utilisateur, les équipes appliquent d'abord des clés cohérentes comme `grant-id` et `project` aux ressources compatibles. Le compte de gestion de l'organisation active ensuite les clés exactes dans Billing and Cost Management. Un compte autonome peut effectuer cette activation pour lui-même. Dans une organisation, un compte membre ne peut pas activer les tags d'allocation de ressources à l'échelle de l'organisation depuis sa propre vue de facturation. Une clé peut mettre du temps à apparaître après l'étiquetage des ressources, puis les rapports peuvent nécessiter une nouvelle actualisation. Respectez la casse : `GrantId` et `grantid` sont deux clés différentes. Les tags de compte constituent une dimension distincte et peuvent couvrir des frais au niveau du compte qui ne correspondent pas clairement à des tags de ressources.

L'activation d'un tag ne réécrit pas les anciennes factures. Si le laboratoire applique `grant-id=marine-2026` lundi, active ensuite le tag et consulte son rapport mardi, des frais récents peuvent manquer pendant l'actualisation de la vue de facturation. Le responsable vérifie l'état actif du tag puis attend la prochaine actualisation des données de coût. Le rapport suivant devrait regrouper l'usage admissible sous la valeur exacte. Pour les mois antérieurs, utilisez un rapprochement documenté ou la dimension du compte ; ne supposez pas que l'activation complète toutes les lignes historiques.

## Prévoir et vérifier le bon outil de coût

:::predict Une équipe a trois demandes : estimer un déploiement Aurora prévu, avertir la finance si les dépenses réelles ou prévues franchissent le seuil d'une subvention, et expliquer quel compte et quel service ont causé la hausse du mois dernier. Quels outils AWS correspondent à ces besoins ?
Utilisez AWS Pricing Calculator pour estimer l'architecture prévue, AWS Budgets pour les alertes sur un seuil réel ou prévu, puis Cost Explorer pour analyser l'historique des coûts et de l'usage. CUR ou Data Exports fournissent des lignes détaillées si la finance a besoin d'un rapport séparé. Une alerte budgétaire n'arrête pas automatiquement les dépenses, et Cost Explorer n'est pas l'outil d'alerte de seuil.
:::

:::warning Une alerte budgétaire n'est pas un plafond de dépense
AWS Budgets peut envoyer des notifications et prendre en charge des actions configurées, mais l'usage AWS peut continuer et des frais peuvent évoluer après l'alerte. Le seuil de 100 dollars de l'image du tutoriel ne réserve pas de fonds et ne bloque pas un service. Considérez le budget comme un contrôle de surveillance. Examinez toute action automatisée séparément : périmètre, cible, rôle requis, approbation et retour arrière.
:::

:::exam-lens Objectif CLF-C02 clf-4.2 : distinguer les outils de facturation et de coût
Pricing Calculator estime l'usage prévu avant le déploiement. Budgets compare les valeurs réelles ou prévues aux seuils et peut prendre en charge des actions configurées. Cost Explorer analyse l'usage historique et les tendances. CUR ou Data Exports fournissent des enregistrements détaillés. Organizations regroupe les comptes et consolide la facturation ; les tags d'allocation des coûts doivent être activés au bon périmètre de facturation. Un tag de ressource ordinaire ne suffit pas pour produire un rapport d'allocation.
:::

### Crédit et source des captures

Les images sont des recadrages du tutoriel officiel [AWS Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html), qui utilise l'image d'origine [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). Les recadrages retirent l'en-tête de console et les marques du fournisseur sans modifier les contrôles. Copyright Amazon Web Services. Adapté sous la licence [Creative Commons Attribution-ShareAlike 4.0 International](https://creativecommons.org/licenses/by-sa/4.0/) conformément aux [AWS Site Terms](https://aws.amazon.com/terms/). AWS et AWS Budgets sont des marques d'Amazon.com, Inc. ou de ses filiales. OpenCert Academy est indépendant d'AWS.
