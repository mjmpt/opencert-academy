---
id: cdl-l-5.2b
exam: gcp-cdl
lang: fr
title: "Produits de protection réseau et des données, et comment Google Cloud gagne la confiance"
summary: "Ce que font Cloud VPC, les pare-feu, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection et Confidential Computing, et comment la transparence, les audits, la souveraineté et la résidence des données bâtissent la confiance."
---

## Scénario

Une compagnie d'assurance allemande migre son système de gestion des polices vers Google Cloud. Le comité d'entreprise, le délégué à la protection des données et le régulateur ont chacun des questions. L'équipe réseau doit relier le centre de données du siège. L'équipe web doit protéger le portail client contre les attaques. Les experts en sinistres qui travaillent à domicile ont besoin d'accéder à une application interne sans un VPN lourd. Et le délégué à la protection des données demande : « Comment savoir que Google fait ce qu'il affirme, et pouvons-nous garder nos données dans l'UE ? »

## Ce qu'il faut savoir

### Produits de sécurité réseau

- **Cloud VPC (Virtual Private Cloud)** : un réseau privé défini par logiciel pour vos ressources Google Cloud. Les réseaux VPC sont globaux, avec des sous-réseaux dans les régions que vous choisissez. Les ressources communiquent par adresses IP internes sans passer par Internet.
- **Pare-feu** : les règles et politiques de pare-feu VPC autorisent ou refusent le trafic entrant et sortant des ressources selon les plages IP, les protocoles, les ports, les étiquettes et les comptes de service. Le refus par défaut du trafic entrant, avec seulement les ports nécessaires ouverts, respecte le moindre privilège.
- **Cloud VPN** : étend de façon sécurisée votre réseau sur site vers votre réseau VPC par un tunnel chiffré **IPsec** à travers Internet. Rapide à mettre en place, adapté à une bande passante modérée.
- **Cloud Interconnect** : une connexion privée à haut débit entre votre réseau et celui de Google, qui ne passe pas par l'Internet public. **Dedicated Interconnect** est une liaison physique directe dans un site de colocation ; **Partner Interconnect** passe par un fournisseur de services partenaire.
- **Cloud Armor** : protège les applications exposées sur Internet derrière les équilibreurs de charge de Google contre les attaques **DDoS** et, en tant que **pare-feu applicatif web (WAF)**, contre les attaques web courantes comme l'injection SQL et le cross-site scripting.
- **Identity-Aware Proxy (IAP)** : contrôle l'accès aux applications et aux VM selon l'identité et le contexte de l'utilisateur, plutôt que selon sa position réseau. Une façon zero trust d'atteindre les applications internes sans VPN.
- **Certificate Manager** : obtient, déploie et gère les certificats TLS de vos services, y compris leur renouvellement automatique, pour que les connexions chiffrées ne cassent pas à l'expiration d'un certificat.

| Besoin | Produit |
|---|---|
| Réseau privé pour les ressources cloud | Cloud VPC |
| Autoriser ou bloquer le trafic par règle | Règles et politiques de pare-feu |
| Lien chiffré vers le bureau via Internet | Cloud VPN |
| Liaison privée à haut débit vers un centre de données | Cloud Interconnect |
| Arrêter les attaques DDoS et web en périphérie | Cloud Armor |
| Atteindre les applications internes par identité, sans VPN | Identity-Aware Proxy |
| Gérer et renouveler les certificats TLS | Certificate Manager |

### Produits de données, d'identité et de visibilité

- **IAM** : qui peut faire quoi sur quelle ressource.
- **Cloud Logging** : collecte, stocke et recherche les journaux, y compris les Cloud Audit Logs, pour les enquêtes et les preuves de conformité.
- **Sensitive Data Protection** : découvre, classe et anonymise les données sensibles, comme les noms, les numéros fiscaux ou les données de santé, par exemple en les masquant dans des jeux de données de test.
- **Confidential Computing** : garde les données chiffrées pendant leur traitement.

### Comment Google Cloud gagne et conserve la confiance

La confiance se construit avec des preuves, et non avec des promesses. Le guide de l'examen cite plusieurs mécanismes :

- **Rapports de transparence** : Google publie des données sur les demandes gouvernementales de données d'utilisateurs et sur la façon dont il y répond, et documente ses politiques en la matière.
- **Audits par des tiers** : des auditeurs indépendants vérifient Google Cloud au regard de normes comme ISO/IEC 27001, SOC 1, SOC 2 et SOC 3, et PCI DSS.
- **Ressources de conformité** : le centre de ressources de conformité répertorie les certifications et réglementations, et les clients peuvent télécharger les rapports d'audit via le **Compliance Reports Manager**.
- **Souveraineté numérique** : donner aux clients le contrôle de leurs données, de leurs opérations et de leurs logiciels, par exemple sur qui peut accéder aux données et où sont conservées les clés.
- **Résidence des données** : choisir l'emplacement géographique où les données sont stockées. **Assured Workloads** aide à l'appliquer grâce à des frontières de données, par exemple en limitant les ressources aux régions de l'UE, avec des contrôles d'accès et de personnel.

| Question de confiance | Mécanisme |
|---|---|
| Google respecte-t-il ses propres règles ? | Audits et certifications par des tiers |
| Pouvons-nous obtenir les preuves ? | Compliance Reports Manager |
| Qu'en est-il des demandes gouvernementales ? | Rapports de transparence et politiques publiées |
| Nos données peuvent-elles rester dans l'UE ? | Résidence des données avec frontières régionales (Assured Workloads) |
| Gardons-nous le contrôle ? | Options de souveraineté : contrôle des clés, contrôles d'accès |

## Comment cela fonctionne en pratique

L'architecte cloud de l'assureur rédige la conception de sécurité.

```text
Connectivité
  siège          -> Partner Interconnect (2 liaisons) vers europe-west3
  agences        -> Cloud VPN (IPsec) comme chemin de secours
Réseau
  un seul VPC, sous-réseaux dans europe-west3 et europe-west4
  pare-feu : refuser tout le trafic entrant ; autoriser le 443 uniquement depuis les plages de l'équilibreur de charge
Portail client
  équilibreur de charge applicatif externe + Cloud Armor (règles DDoS, WAF)
  certificats : Certificate Manager, renouvellement automatique
Application des experts en sinistres
  derrière Identity-Aware Proxy ; groupe claims-adjusters ; appareils gérés uniquement
Données
  Sensitive Data Protection masque les données clients dans les projets de test
  Cloud Logging conserve les journaux d'audit pendant 1 an
Conformité
  dossier Assured Workloads avec frontière de données UE
  télécharger les rapports ISO 27001 et SOC 2 depuis Compliance Reports Manager
```

### Répondre au délégué à la protection des données

Les données restent dans les régions de l'UE, car la frontière Assured Workloads bloque les ressources ailleurs. Les rapports d'audit indépendants montrent que les contrôles sont testés. Les rapports de transparence montrent comment Google traite les demandes gouvernementales. Les journaux d'audit montrent qui a accédé à quoi. Le régulateur reçoit les mêmes preuves.

### Répondre aux experts en sinistres

Ils ouvrent l'application interne dans un navigateur. IAP vérifie leur identité et le fait que leur appareil est géré, puis les laisse entrer. Pas de client VPN, et l'application n'est jamais exposée à Internet.

## Pièges courants

- **Choisir un VPN quand le besoin est une liaison privée, large et stable.** Cloud Interconnect offre un débit plus élevé et n'emprunte pas Internet.
- **Utiliser les règles de pare-feu pour arrêter les attaques web.** Les pare-feu réseau filtrent les ports et les adresses ; le WAF de Cloud Armor inspecte les requêtes web.
- **Exposer les applications internes à Internet ou à un VPN trop large.** IAP offre un accès fondé sur l'identité.
- **Laisser expirer les certificats.** Certificate Manager automatise le renouvellement.
- **Confondre résidence des données et souveraineté.** La résidence désigne l'endroit où les données sont stockées ; la souveraineté est un contrôle plus large sur les données, les accès et les opérations.

## Points clés de l'examen

- Associer Cloud VPC, les pare-feu, Cloud VPN, Cloud Interconnect, Cloud Armor, IAP et Certificate Manager à des cas d'usage.
- Reconnaître les rôles d'IAM, de Cloud Logging, de Sensitive Data Protection et de Confidential Computing.
- Décrire comment les rapports de transparence, les audits par des tiers, les ressources de conformité, la souveraineté numérique et la résidence des données bâtissent la confiance des clients.

## Résumé

- VPC et pare-feu créent et protègent les réseaux cloud privés.
- Cloud VPN utilise IPsec sur Internet ; Cloud Interconnect est une liaison privée à haut débit.
- Cloud Armor bloque les attaques DDoS et web ; IAP offre un accès fondé sur l'identité sans VPN.
- Certificate Manager garde les certificats TLS valides.
- Sensitive Data Protection repère et masque les données sensibles.
- Audits, rapports de transparence, rapports de conformité, souveraineté et résidence des données gagnent la confiance.
