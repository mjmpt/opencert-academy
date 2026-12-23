---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: fr
title: "Bases de la sécurité cloud : menaces, sécurité cloud contre sécurité sur site, triade CIA et chiffrement"
summary: "Menaces courantes et leur impact métier, comment les responsabilités de sécurité changent dans le cloud, contrôle, conformité, confidentialité, intégrité et disponibilité, termes clés de la sécurité, et chiffrement au repos, en transit et en cours d'utilisation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue sécurité avant de migrer les prescriptions d'une pharmacie
Une chaîne régionale de pharmacies a dû fermer ses magasins deux jours l'an dernier après qu'un courriel d'hameçonnage a installé un rançongiciel sur un poste. Avant d'approuver la migration de la plateforme de prescription vers Google Cloud, le conseil pose trois questions à la nouvelle RSSI : « Quelles menaces font du tort à l'activité ? Le cloud est-il réellement plus sûr que notre salle de serveurs verrouillée ? Comment protéger les données patient lorsqu'elles sont stockées, transmises et traitées ? »
:::

## Menaces cloud fréquentes et conséquences métier

Les responsables cloud évaluent les menaces selon leurs conséquences opérationnelles :

| Menace | Mode d'action | Effet métier principal |
|---|---|---|
| **DDoS** | Submerge un point public de fausses requêtes | Panne du site, perte de revenus, atteinte à l'image |
| **Rançongiciel** | Chiffre des fichiers ou systèmes critiques contre rançon | Interruption, coût de reprise, fuite de données |
| **Cryptomining** | Détourne des clés de calcul pour miner des cryptomonnaies | Factures cloud surprises et applications ralenties |
| **Malware ou virus** | Logiciel nuisible qui vole ou altère des données | Fraude, coût de correction, interruption de service |
| **Hameçonnage** | Message trompeur qui vole des identifiants | Prise de compte, entrée courante du rançongiciel |
| **Mauvaise configuration** | ACL trop permissives ou bucket public | Fuite accidentelle et amende réglementaire |
| **Tiers mal sécurisé** | Portail fournisseur faible utilisé comme voie d'entrée | Compromission de la chaîne d'approvisionnement |
| **Dommage physique** | Incendie, inondation, panne électrique ou vol | Panne matérielle et destruction de données |
| **Attaque LLM ou IA** | Injection d'invite, fuite de données ou abus de modèle | Exposition de données personnelles ou réponse automatisée nuisible |

La plupart des fuites cloud réelles découlent d'une **mauvaise configuration client ou d'identifiants compromis**, et non d'une attaque réussie contre les centres physiques de Google.

## Sécurité partagée, triade CIA et vocabulaire essentiel

Sur site, l'organisation protège tout : clôtures, générateurs, commutateurs, hyperviseurs, systèmes, applications et accès. Dans Google Cloud, la sécurité est **partagée**. Google protège les installations, le matériel personnalisé, la fibre mondiale et les plateformes gérées. Le client garde la responsabilité des **identités, autorisations IAM, configurations, code applicatif et gouvernance des données**. Les garde-fous définis par logiciel rendent les règles cohérentes entre projets et produisent des journaux d'audit immuables.

Cinq piliers structurent les discussions de sécurité cloud :

- **Contrôle** : décider qui accède aux ressources, où les dossiers résident et comment les clés de chiffrement sont gérées.
- **Conformité** : répondre aux lois, exigences de confidentialité et standards sectoriels avec des preuves vérifiables.
- **Confidentialité** : réserver la lecture des dossiers sensibles aux entités autorisées.
- **Intégrité** : garder les données exactes et non modifiées. Un dosage d'ordonnance changé peut nuire directement au patient.
- **Disponibilité** : garder les systèmes réactifs pour le personnel autorisé et les clients.

Les termes opérationnels comprennent **prévention des pertes de données (DLP)** avec **Sensitive Data Protection**, **accès privilégié** pour les rôles d'administration à forte incidence, **moindre privilège** pour accorder seulement les droits nécessaires, **architecture zero trust** qui vérifie identité, appareil et contexte à chaque requête, **sécurité par défaut**, **posture de sécurité**, **cyberrésilience**, **pare-feu** et **chiffrement**.

## Protéger les données dans leurs trois états

| État | Où les données se trouvent | Protection Google Cloud par défaut ou ajoutée |
|---|---|---|
| **Au repos** | Disques persistants, Cloud Storage, BigQuery, Cloud SQL | **Chiffrement par défaut** ; clés gérées par le client (Cloud KMS) en option |
| **En transit** | Réseau entre utilisateurs, applications et sites Google | **TLS** pour HTTPS vers les services, contrôles distincts pour liens applicatifs et backend |
| **En cours d'utilisation** | Mémoire CPU et RAM pendant le calcul | **Confidential Computing** protège la mémoire des VM compatibles pendant le traitement |

Pour le portail de pharmacie, vérifiez chaque connexion séparément. HTTPS public peut se terminer sur un équilibreur. Le trajet entre cet équilibreur et l'application exige sa propre protection. Notez le point de terminaison, le protocole et l'équipe responsable de chaque certificat.

## Traduire la carte de risques du conseil de la pharmacie

```text
Risque                        Protection Google Cloud principale            Responsable
----------------------------  --------------------------------------------  -------------
Hameçonnage vers rançongiciel  Validation en deux étapes, filtrage, reprise  IT et SecOps
Bucket de stockage public     Org Policy bloque le public et SCC             Équipe cloud
Cryptomining avec clé volée   Moindre privilège, pas de clé statique, budget Équipe cloud
DDoS du portail patient       Cloud Armor en périphérie mondiale              Équipe cloud
Fuite de prescriptions        Sensitive Data Protection et chiffrement      Propriétaire des données
Panne physique de centre      HA multizone et sauvegardes interrégions       Équipe cloud
Injection dans le chatbot     Filtrage prompt et sortie Model Armor          Équipe IA
```

La RSSI peut donner une réponse honnête : Google Cloud offre une sécurité physique, des correctifs rapides et un chiffrement par défaut que peu de salles régionales peuvent égaler seules. La migration n'est réellement plus sûre **que si** la pharmacie assume aussi ses responsabilités d'identité, MFA et configuration.

## Transformer les concepts en habitudes opérationnelles

Les cadres de sécurité deviennent utiles quand ils s'appliquent à des gestes concrets :

- **Prévenir les erreurs avant le déploiement** : appliquer des **Organization Policies** à l'organisation ou au dossier pour bloquer les buckets publics, refuser les IP externes sur les bases internes et limiter les régions. Une faute de frappe échoue ainsi en sécurité au lieu d'exposer un dossier.
- **Gérer les clés de chiffrement intentionnellement** : Google chiffre automatiquement les données au repos avec des clés Google, soit la **sécurité par défaut**. Les secteurs réglementés peuvent exiger des **clés de chiffrement gérées par le client (CMEK)** dans **Cloud Key Management Service (Cloud KMS)** ou une gestion externe des clés pour garder le contrôle de révocation.
- **Combattre le cryptomining et le vol d'identifiants** : imposer le **moindre privilège** aux comptes de service, supprimer les clés JSON statiques de longue durée sur les ordinateurs, activer **MFA ou validation en deux étapes** et configurer des alertes de budget **Cloud Billing**. Une pointe de GPU ou VM déclenche une enquête en heures, avant la facture mensuelle.
- **Sécuriser l'IA générative** : traiter invites et documents récupérés comme des entrées non fiables, appliquer **Model Armor** contre l'injection et les fuites sensibles, et limiter les agents aux portées API minimales.

## Équilibrer contrôle, conformité et cyberrésilience

Le succès ne signifie pas promettre zéro attaque. Il se mesure à la **cyberrésilience** : détecter vite les anomalies, isoler les identités compromises avant leur propagation, maintenir des sauvegardes immuables multirégionales testées et restaurer les services essentiels, comme la délivrance de prescriptions, dans les délais convenus.

Une matrice RACI de **responsabilité partagée** élimine les ambiguïtés avant l'incident. Vérifiez chaque année que les équipes IT révisent les droits IAM, que les développeurs analysent les dépendances des conteneurs, que les propriétaires classent les données personnelles réglementées et que la direction finance des exercices d'hameçonnage et de reprise.

Des règles concrètes de chiffrement, rotation de clés et moindre privilège transforment les engagements du conseil en routines vérifiables. Examinez chaque semaine les constats de **Security Command Center** pour que les nouveaux projets gardent les mêmes protections par défaut. Complétez les contrôles automatiques par des exercices de reprise : le personnel saura réagir lors d'un vrai incident et d'un audit de continuité.

:::predict Une équipe de santé chiffre les dossiers patient au repos dans Cloud SQL et utilise TLS en transit. Le régulateur demande aussi une protection pendant que l'analyse s'exécute dans la mémoire d'une VM. Quelle capacité couvre ce troisième état ?
**Confidential Computing.** Le chiffrement mémoire appuyé par le matériel protège les **données en cours d'utilisation** pendant le calcul et aide à les isoler de l'hôte.
:::

:::warning Le chiffrement au repos ne protège pas un bucket public mal configuré
Le chiffrement par défaut protège contre le vol d'un disque physique, **pas** contre une règle IAM `allUsers` qui autorise les téléchargements HTTPS. Associez chiffrement, **moindre privilège**, **Organization Policies** et surveillance **Security Command Center**.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-5.1
Reconnaissez les **menaces cloud**, notamment **cryptomining**, **mauvaise configuration** et **attaques LLM**. Comparez sécurité **sur site et partagée dans le cloud**, distinguez **confidentialité, intégrité, disponibilité** et associez **chiffrement par défaut au repos**, **TLS en transit** et **Confidential Computing en cours d'utilisation**.
:::
