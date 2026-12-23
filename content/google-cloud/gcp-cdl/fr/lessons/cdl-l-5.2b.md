---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: fr
title: "Produits de protection réseau et des données, et comment Google Cloud gagne la confiance"
summary: "Ce que font Cloud VPC, les pare-feu, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection et Confidential Computing, et comment la transparence, les audits, la souveraineté et la résidence des données bâtissent la confiance."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["VPC network", "firewall"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud VPN", "IPsec"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dedicated Interconnect", "Partner Interconnect"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DDoS", "WAF"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Identity-Aware Proxy"]
  - url: https://cloud.google.com/certificate-manager/docs/overview
    title: "Certificate Manager overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Certificate Manager"]
  - url: https://cloud.google.com/security/compliance
    title: "Compliance resource center (Google Cloud)"
    checked: 2026-11-24
    expect: ["compliance", "Compliance Reports Manager"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Assured Workloads", "data residency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Questions réglementaires avant de migrer un assureur allemand
Un assureur allemand prépare la migration de sa plateforme de gestion des polices vers Google Cloud. Le comité d'entreprise, la déléguée à la protection des données (DPO) et les autorités financières demandent des garanties : liens privés à haut débit vers le siège, défense DDoS et web pour le portail public, accès des gestionnaires de sinistres sans VPN, frontières de données strictement européennes et preuves vérifiables des engagements de sécurité Google.
:::

## Produits de sécurité réseau et de connectivité hybride

Google Cloud associe l'isolation logicielle à des protections spécialisées en périphérie et autour des identités :

| Besoin métier | Produit Google Cloud | Caractéristique opérationnelle |
|---|---|---|
| Réseau cloud privé isolé | **Cloud VPC** | Réseau logiciel mondial avec sous-réseaux régionaux |
| Autoriser ou refuser IP, ports et tags | **Règles et politiques VPC Firewall** | Entrée refusée par défaut, filtrage avec état et moindre privilège |
| Lien bureau chiffré par Internet | **Cloud VPN** | Tunnel **IPsec**, rapide à établir, débit modéré |
| Lien privé à haut débit | **Cloud Interconnect** | **Dedicated** en fibre physique ou **Partner** via opérateur, sans Internet public |
| Bloquer DDoS et SQLi/XSS en périphérie | **Cloud Armor** | Défense DDoS mondiale et **WAF** devant l'équilibreur |
| Accès zero trust aux applications internes | **Identity-Aware Proxy (IAP)** | Vérifie identité et contexte appareil, remplace le VPN général |
| Cycle TLS automatisé | **Certificate Manager** | Provisionne et renouvelle les certificats HTTPS |

Quatre autres protections portent sur identité et données : **IAM** lie les accès avec moindre privilège, **Cloud Logging** conserve l'historique d'audit, **Sensitive Data Protection** découvre, classe et masque ou désidentifie les données personnelles, et **Confidential Computing** protège les données pendant leur traitement en mémoire.

## Comment Google Cloud gagne et prouve la confiance

La confiance d'entreprise repose sur des **preuves indépendantes**, pas des slogans :

| Question du régulateur ou de la DPO | Mécanisme de vérification Google Cloud |
|---|---|
| Google respecte-t-il des contrôles de sécurité rigoureux ? | **Audits tiers** ISO/IEC 27001, SOC 1/2/3 et PCI DSS |
| Où récupérer les rapports signés ? | **Compliance Reports Manager** dans le centre de conformité |
| Comment sont traitées les demandes gouvernementales ? | **Rapports de transparence** publics et examen juridique strict |
| Les ressources peuvent-elles rester dans l'UE ? | Limites de **résidence des données** appliquées par **Assured Workloads** |
| Le client contrôle-t-il clés et accès ? | Contrôles de **souveraineté numérique**, clés client et accès régional |

La **résidence des données** indique *où* les données sont physiquement stockées. La **souveraineté numérique** couvre aussi l'autorité d'accès, le personnel d'exploitation, les clés cryptographiques et le contrôle logiciel.

## Choisir Cloud VPN ou Cloud Interconnect

La connexion des bureaux ou anciens centres à un **Cloud VPC** dépend du débit prévisible, de la latence et des règles :

- **Cloud VPN** établit des tunnels **IPsec** chiffrés sur Internet. Il convient aux succursales, prototypes rapides, secours et débits variables modérés. Son délai initial est faible et il ne demande pas de matériel de raccordement physique.
- **Dedicated Interconnect** fournit une fibre physique privée directe de 10 ou 100 Gbit/s dans un centre de colocation pris en charge entre le routeur du client et le réseau Google. Le trafic ne passe pas par Internet. Le débit est régulier, la latence faible et les frais de sortie peuvent diminuer.
- **Partner Interconnect** fournit un lien privé à haut débit via un opérateur agréé quand le centre n'est pas dans une installation Google ou qu'un débit inférieur à 10 Gbit/s est préférable.

Des entreprises réglementées utilisent souvent des liens **Partner ou Dedicated Interconnect** redondants comme transport principal, avec **Cloud VPN** pour une reprise secondaire moins coûteuse.

## Protéger applications publiques, consoles internes et données sensibles

Les couches de sécurité périmétrique correspondent à des menaces distinctes :

- **Cloud Armor** se place devant les équilibreurs externes. Il absorbe les inondations **DDoS** à la périphérie mondiale et applique des règles **WAF** contre les attaques OWASP, comme injection SQL, XSS ou inclusion de fichier distant, plus des listes d'IP géographiques.
- **Identity-Aware Proxy (IAP)** impose l'accès **zero trust** aux applications internes et consoles SSH/RDP. Au lieu d'accorder un accès réseau étendu, il vérifie identité, groupe et conformité de l'appareil à chaque session.
- **Certificate Manager** automatise émission, déploiement, rotation et renouvellement TLS des équilibreurs et régions pour éviter les pannes de certificats expirés.
- **Sensitive Data Protection** analyse Cloud Storage, BigQuery et flux API pour trouver les identifiants personnels, comme cartes de paiement, numéros nationaux et dossiers médicaux. Il peut **désidentifier, masquer ou tokeniser** les champs avant l'analyse ou les tests développeur.
- **Confidential Computing** complète le chiffrement au repos et TLS en transit en isolant les **données en cours d'utilisation** dans des zones mémoire chiffrées matériellement pendant le calcul santé ou finance.

## Rassurer les auditeurs avec Assured Workloads et la transparence

Les conseils réglementés demandent souvent non seulement si les contrôles fonctionnent, mais comment démontrer rapidement la conformité. **Assured Workloads** encadre des dossiers sélectionnés avec des garde-fous qui imposent résidence régionale, transparence d'accès et normes cryptographiques approuvées. Les ingénieurs ne peuvent donc pas déployer par erreur une ressource hors limites. **Compliance Reports Manager** donne aux personnes autorisées les rapports d'audit tiers ISO/IEC 27001, SOC 1/2/3 et PCI DSS à jour. Les **rapports de transparence** publient comment Google traite les demandes légales et gouvernementales. Ces preuves raccourcissent les questionnaires fournisseurs et accélèrent les approbations cloud réglementées.

## Faire vivre les contrôles de confiance pendant les changements

La conformité n'est pas une case cochée une fois au lancement. Configurez **Cloud Monitoring** et **Security Command Center** pour alerter si un développeur ajoute une règle VPC `0.0.0.0/0` trop large, désactive les règles WAF **Cloud Armor** ou retire les modèles d'analyse **Sensitive Data Protection**. Les garde-fous préventifs **Assured Workloads** et une revue trimestrielle des rapports **Compliance Reports Manager** gardent réalité technique et preuves d'audit alignées.

Une revue trimestrielle des métriques **Cloud VPN** et **Cloud Interconnect**, du trafic bloqué par **Cloud Armor** et des certificats TLS garde la connectivité rapide, les défenses ajustées et les certificats valides, sans panne ou exception d'audit inattendue.

## Concevoir la zone d'atterrissage de l'assureur allemand

```text
Connectivité :
  Centre siège   -> Partner Interconnect (deux liens redondants vers europe-west3)
  Succursales    -> Cloud VPN (chemin de secours IPsec)

Périmètre et réseau :
  1 VPC mondial ; sous-réseaux régionaux uniquement dans europe-west3 et europe-west4
  Pare-feu entrant : tout refuser sauf HTTPS 443 depuis les plages de l'équilibreur
  Portail public : Application Load Balancer + Cloud Armor (DDoS et WAF)
  Certificats TLS : Certificate Manager avec renouvellement automatique

Personnel et données :
  Application sinistres : IAP (appareils gérés et groupe claims-adjusters)
  Données hors production : Sensitive Data Protection masque les données réelles
  Audit et zone UE : Cloud Logging (archive 1 an) + frontière Assured Workloads UE
                       Rapports ISO 27001 et SOC 2 de Compliance Reports Manager
```

Les gestionnaires ouvrent les applications internes dans leur navigateur sans installer de client VPN. Les limites de résidence UE évitent qu'un ingénieur provisionne un bucket hors d'Europe.

:::predict Deux centres de données bancaires ont besoin d'un débit privé garanti de 20 Gbit/s qui ne traverse jamais Internet public. Cloud VPN ou Cloud Interconnect ?
**Cloud Interconnect**, en version **Dedicated** ou **Partner**. **Cloud VPN** chiffre les données par IPsec sur Internet et vise un débit modéré. **Cloud Interconnect** fournit un lien privé à haut débit.
:::

:::warning Les pare-feu réseau ne bloquent pas les injections SQL ni XSS
Les règles **VPC Firewall** de couche 3/4 filtrent IP, ports et protocoles. Pour défendre une application web publique contre les DDoS et attaques OWASP, attachez **Cloud Armor (WAF)** à l'équilibreur externe.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-5.2b
Associez **Cloud VPC**, **pare-feu**, **Cloud VPN (IPsec)**, **Cloud Interconnect (Dedicated ou Partner)**, **Cloud Armor (DDoS/WAF)**, **IAP (zero trust sans VPN)** et **Certificate Manager**. Distinguez **résidence des données** (lieu) et **souveraineté numérique** (contrôle plus large), puis retenez les rapports de transparence, **Compliance Reports Manager**, audits tiers et **Assured Workloads**.
:::
