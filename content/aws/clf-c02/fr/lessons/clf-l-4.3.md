---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: fr
title: "AWS Support et ressources techniques : choisir la bonne escalade"
summary: "Associer les offres AWS Support actuelles aux besoins d'escalade, distinguer Trusted Advisor de AWS Health et choisir la bonne documentation, le bon partenaire ou le bon canal de signalement."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Panne du paiement à 03:00
Une chaîne régionale de magasins ne peut plus utiliser son API de paiement pendant les soldes de fin d'année. L'ingénieur d'astreinte a besoin d'une aide technique, d'un avis de maintenance AWS propre au compte et d'éléments sur un risque de configuration possible. Le responsable des opérations demande aussi si l'offre Support permet d'avoir un interlocuteur AWS nommé pour une revue d'architecture. L'équipe doit diriger chaque demande vers le service et le niveau adaptés au lieu d'ouvrir un ticket vague pour tous les problèmes.
:::

## Choisir une offre Support selon le besoin

| Offre actuelle | À choisir si le ticket demande | Limite de service à connaître |
|---|---|---|
| **Basic Support** | Aide liée au compte ou à la facturation, hausse de quota, documentation, forums et visibilité de base sur l'état des services. | Ne fournit pas de dossiers techniques traités par les Cloud Support Engineers. Comprend une sélection de contrôles Trusted Advisor. |
| **AWS Business Support+** | Accès 24 h/24 et 7 j/7 aux Cloud Support Engineers par téléphone, web et chat, plus de 500 contrôles Trusted Advisor et l'AWS Support API. | AWS indique actuellement un délai inférieur à 30 minutes pour le premier échange humain concernant une panne critique pour l'activité. Vérifiez l'admissibilité et la catégorie exacte sur la page du plan. |
| **AWS Enterprise Support** | Technical Account Manager (TAM) désigné, revues stratégiques et réponse allant jusqu'à 15 minutes pour les dossiers critiques de production. | Le TAM désigné et l'accompagnement proactif approfondi distinguent cette escalade. |
| **AWS Unified Operations** | Partenariat opérationnel renforcé pour les charges critiques, avec TAM et Domain Specialist Engineer désignés, conseils d'architecture, gestion d'événements et runbooks. | C'est le niveau d'engagement le plus poussé, pas un simple autre nom pour un dossier de support ordinaire. |

Les noms et les droits des offres ont évolué. Au **24 décembre 2026**, AWS répertorie Basic, AWS Business Support+, AWS Enterprise Support et AWS Unified Operations. Les clients existants sur Developer Support et Business Support classique peuvent conserver leur offre ou choisir une mise à niveau avant le 1er janvier 2027. Les clients Enterprise On-Ramp passent à Enterprise Support au renouvellement du contrat ou par lots périodiques en 2026 ; AWS les avertit par courriel à l'avance. AWS signale une exception pour AWS GovCloud (US), où Developer, Business et Enterprise On-Ramp restent disponibles. Dans une Région commerciale ordinaire, ne présentez donc pas un ancien nom comme une nouvelle offre à souscrire.

Les pages des offres publient des objectifs de réponse selon la gravité et le plan. Il s'agit de cibles pour le premier contact humain, pas d'une promesse de résolution complète dans ce délai. Un responsable qui a besoin d'un TAM désigné doit choisir Enterprise Support ou une offre supérieure. Passer de Basic à Business Support+ donne accès aux dossiers techniques, mais n'assigne pas à lui seul un TAM. Pour une bascule de migration ou un lancement important, vérifiez séparément les besoins de gestion d'événement. Une offre Support ne rend pas un changement sûr automatiquement et ne remplace pas un retour arrière testé.

## Acheminer l'incident vers une source de preuve précise

Pendant la panne de paiement, séparez d'abord les symptômes applicatifs des événements côté AWS. Un ingénieur peut consulter AWS Health Dashboard pour rechercher un changement planifié propre au compte ou une ressource affectée. Les événements AWS Health peuvent aussi être routés avec Amazon EventBridge afin d'avertir le canal d'incident quand un événement correspondant arrive. Le tableau de bord et la livraison des événements EventBridge sont accessibles à tous les clients AWS. L'accès à AWS Health API dépend de l'offre et de sa disponibilité dans la Région concernée. Un événement public de santé du service ne prouve pas que les ressources du magasin sont touchées ; vérifiez la portée de l'événement et les ressources indiquées avant de modifier le trafic.

AWS Trusted Advisor répond à une autre question : « La configuration AWS présente-t-elle un problème ou une possibilité d'optimisation ? » Ses recommandations peuvent concerner les coûts, les performances, la sécurité, la tolérance aux pannes, les limites de service et l'excellence opérationnelle. Basic Support comprend tous les contrôles Service Limits et une sélection de contrôles Security et Fault Tolerance. Certains contrôles doivent être actualisés manuellement. Business Support+, Enterprise Support et Unified Operations donnent accès à l'ensemble des contrôles Trusted Advisor et à l'API. Trusted Advisor formule des recommandations ; il n'applique pas automatiquement chaque correction et ne sert pas de flux d'événements pour une panne AWS.

L'équipe d'incident suit une séquence de preuves simple. Elle note le compte, la Région, les identifiants des ressources, l'heure de début, le message d'erreur et la fenêtre du dernier changement. Elle vérifie AWS Health pour repérer les événements propres au compte, puis les tableaux de bord publics pour les incidents indépendants. Elle examine ensuite la télémétrie et un constat Trusted Advisor si la configuration peut être en cause. Si un avis AWS Health nomme une maintenance sur une ressource, notez la date recommandée et le responsable. Si Trusted Advisor conseille un changement réseau ou de sécurité, vérifiez-le dans le service concerné et dans le processus de changement avant de l'appliquer. Ni un événement ni un constat ne justifie une modification de production sans revue.

## Trouver une aide adaptée au travail

AWS Prescriptive Guidance propose des modèles pour les migrations, la modernisation et les opérations. AWS Knowledge Center répond à des erreurs et questions fréquentes. AWS re:Post est le site communautaire de questions-réponses AWS, où le personnel AWS et la communauté peuvent contribuer. La documentation et les guides de bonnes pratiques restent disponibles sans offre payante de support technique. Une démarche pratique consiste à chercher d'abord la documentation exacte du service et le texte de l'erreur, puis un article Knowledge Center, ensuite un modèle Prescriptive Guidance si le besoin est plus général, et enfin une discussion re:Post. Pour un incident de production qui exige un ingénieur AWS, choisissez une offre autorisant les dossiers techniques.

Pour une aide externe, AWS Partner Network rassemble des partenaires-conseils ou de services gérés ainsi que des éditeurs de logiciels. Un Systems Integrator peut aider à découvrir, migrer ou exploiter une charge ; un Independent Software Vendor fournit un produit qui fonctionne sur AWS ou s'y intègre. AWS Marketplace est un catalogue pour découvrir, acheter et déployer des logiciels, données et services tiers. Un produit Marketplace peut apparaître sur la facture AWS, mais les conditions de support du fournisseur peuvent rester distinctes. AWS Professional Services correspond aux missions de spécialistes AWS, pas à une annonce tierce de Marketplace.

Signalez à AWS Trust and Safety les abus présumés provenant de ressources AWS. Cela peut inclure des courriels non sollicités, un balayage de ports, un contenu malveillant ou une activité de déni de service. Une question de facturation ou une panne ordinaire relève d'un autre canal. Conservez l'adresse source observée, la période, la destination et les journaux utiles ; n'interagissez pas avec l'acteur soupçonné. Un dossier de support classique ne remplace pas un signalement à Trust and Safety.

Pour préparer une escalade avec la CLI, récupérez d'abord les codes actuels de services et de catégories. La lecture ci-dessous requiert un droit d'accès à l'API Support. Vérifiez le service concerné et choisissez les codes de catégorie et de gravité pertinents avant de déposer un dossier.

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## Appliquer le chemin d'escalade au cas de paiement

Supposons que le magasin confirme que son point de terminaison RDS est inaccessible pendant que les contrôles de santé des tâches applicatives échouent. L'ingénieur d'astreinte note l'identifiant de base, la Région, l'heure de début, l'erreur de l'application, la dernière requête réussie et le déploiement récent. Si AWS Health Dashboard indique une ressource RDS touchée ou un changement planifié, il relie cet événement au dossier d'incident. Si aucun événement correspondant n'apparaît, cela ne prouve pas que la configuration applicative est correcte ; poursuivez les vérifications de santé et de réseau. L'équipe ne peut ouvrir un dossier technique que si son offre inclut ce service. Le résumé du dossier indique l'impact commercial et les preuves observées, pas seulement « base de données en panne ».

Si l'équipe demande un accès permanent à des ingénieurs, la fonctionnalité actuelle correspond à Business Support+. Si elle exige un contact technique désigné pour les revues annuelles d'architecture, Enterprise Support est le niveau le plus bas qui satisfait clairement ce besoin. Unified Operations peut convenir à une charge critique qui nécessite une relation opérationnelle approfondie, des spécialistes, une gestion d'événements et des runbooks prêts. L'acheteur compare le prix et la portée publiés aux besoins au lieu de choisir selon le seul nom de l'offre. Aucun plan ne retire à l'équipe la responsabilité de l'incident, des tests de reprise et des contrôles de changement.

:::predict Un responsable demande deux contrôles : une alerte quand AWS planifie un changement touchant une ressource RDS, et un examen récurrent du stockage non chiffré ou d'autres recommandations de configuration. Quels services conviennent, et quel détail de plan compte si l'équipe veut ouvrir un dossier technique ?
Utilisez AWS Health, éventuellement relié à Amazon EventBridge, pour les événements AWS concernant le compte ou ses ressources. Utilisez AWS Trusted Advisor pour les recommandations sur la configuration. Basic Support ne fournit pas de dossiers techniques auprès de Cloud Support Engineers ; une offre technique payante actuelle comme AWS Business Support+ le permet. Un TAM désigné est une fonctionnalité Enterprise Support.
:::

:::warning Ne pas confondre événement, constat et réponse d'ingénieur
AWS Health rapporte les événements AWS et les informations sur les ressources concernées. Trusted Advisor analyse la configuration au moyen de contrôles et de recommandations. Un dossier Support donne à un client autorisé un canal vers le personnel technique AWS. Ces rôles sont différents. Vérifiez qu'un événement nomme bien le compte ou la ressource, confrontez un constat aux preuves de configuration actuelles et choisissez la gravité du dossier selon l'impact constaté. Ne sélectionnez pas « urgent » pour contourner le processus.
:::

:::exam-lens Objectif CLF-C02 clf-4.3 : identifier les ressources techniques et les offres Support
Basic couvre l'aide au compte, à la facturation et aux quotas. Business Support+ offre des dossiers techniques 24 h/24 et 7 j/7 et tous les contrôles Trusted Advisor. Enterprise Support ajoute un TAM désigné et une réponse plus rapide aux dossiers critiques de production. Unified Operations apporte un accompagnement opérationnel plus approfondi. Trusted Advisor examine la configuration, tandis qu'AWS Health signale des événements de service ou de compte. AWS Prescriptive Guidance, Knowledge Center et re:Post répondent à des besoins différents d'auto-assistance. AWS Marketplace concerne les produits tiers, et AWS Trust and Safety reçoit les signalements d'abus.
:::
