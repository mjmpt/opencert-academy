---
id: cdl-l-5.1
exam: gcp-cdl
lang: fr
title: "Bases de la sécurité cloud : menaces, sécurité cloud contre sécurité sur site, triade CIA et chiffrement"
summary: "Menaces courantes et leur impact métier, comment les responsabilités de sécurité changent dans le cloud, contrôle, conformité, confidentialité, intégrité et disponibilité, termes clés de la sécurité, et chiffrement au repos, en transit et en cours d'utilisation."
---

## Scénario

Une chaîne régionale de pharmacies migre son système de prescriptions vers Google Cloud. L'an dernier, un courriel d'hameçonnage a conduit à un rançongiciel sur un ordinateur de magasin, et les pharmacies ont été fermées pendant deux jours. Le conseil d'administration pose maintenant trois questions au nouveau RSSI avant d'approuver la migration : « Quelles menaces affrontons-nous réellement ? Le cloud est-il plus sûr ou plus risqué que notre salle serveur ? Et comment les données des clients sont-elles protégées lorsqu'elles sont stockées, envoyées et utilisées ? »

## Ce qu'il faut savoir

### Menaces et leur impact métier

Le guide de l'examen énumère les menaces qu'un responsable cloud doit savoir reconnaître. Pour chacune, pensez à l'effet métier, et pas seulement à l'effet technique.

| Menace | Ce que c'est | Impact métier |
|---|---|---|
| DDoS | Inonde un service de trafic pour que les vrais utilisateurs ne puissent plus l'atteindre | Ventes perdues, panne, atteinte à la réputation |
| Rançongiciel (ransomware) | Logiciel malveillant qui chiffre les données et exige un paiement | Indisponibilité, rançon, perte de données |
| Cryptominage | Les attaquants utilisent votre capacité de calcul pour miner des cryptomonnaies | Factures énormes et imprévues, systèmes ralentis |
| Logiciels malveillants et virus | Logiciels qui volent, endommagent ou espionnent | Vol de données, fraude, coût de nettoyage |
| Hameçonnage (phishing) | De faux messages incitent les personnes à donner leurs identifiants ou à exécuter un logiciel malveillant | Prise de contrôle de comptes, porte d'entrée pour un rançongiciel |
| Mauvaise configuration | Paramètres qui exposent des ressources, comme un bucket de stockage public | Fuite de données, amendes |
| Systèmes tiers non sécurisés | Le système faible d'un fournisseur devient votre point d'entrée | Violation par la chaîne d'approvisionnement |
| Dommages physiques | Incendie, inondation ou vol touchant le matériel | Panne, perte de données |
| Attaques contre les LLM | Injection de prompt, fuite de données ou usage détourné des modèles d'IA | Sorties d'IA erronées ou nuisibles, données exposées |

De nombreuses violations dans le cloud proviennent de mauvaises configurations et d'identifiants volés, et non d'une attaque contre l'infrastructure du fournisseur.

### Sécurité cloud contre sécurité sur site

Sur site, l'organisation est responsable de tout : bâtiments, matériel, réseaux, systèmes d'exploitation, applications, données et personnes. Dans le cloud, la responsabilité est **partagée**. Le fournisseur sécurise l'infrastructure sous-jacente (centres de données, matériel, réseau mondial et services qu'il exécute). Le client sécurise ce qu'il place dans le cloud et la façon dont il le configure : identités et accès, données, code des applications et paramètres des services.

Le cloud change aussi les outils. Les contrôles sont définis dans le logiciel, peuvent être appliqués de façon cohérente à chaque projet, et sont journalisés par défaut. Le fournisseur emploie de grandes équipes de sécurité et corrige son infrastructure en continu. Revers de la médaille : un seul mauvais paramètre peut exposer des données à Internet ; la discipline de configuration compte donc davantage.

### Contrôle, conformité et triade CIA

Le guide cite cinq notions qui définissent un modèle de sécurité cloud :

- **Contrôle** : l'organisation décide qui peut accéder à quoi, où résident les données et comment les clés sont gérées.
- **Conformité** : respecter les lois, les réglementations et les normes, comme les règles de confidentialité de santé pour les prescriptions, et être capable de le prouver.
- **Confidentialité** : seules les personnes et les systèmes autorisés peuvent lire les données.
- **Intégrité** : les données sont exactes et n'ont pas été modifiées sans autorisation. La posologie d'une prescription ne doit pas être altérée.
- **Disponibilité** : les systèmes et les données sont utilisables quand on en a besoin. Une pharmacie ne peut pas délivrer d'ordonnances pendant une panne.

La confidentialité, l'intégrité et la disponibilité, prises ensemble, forment la **triade CIA**.

### Termes clés

- **Prévention de la perte de données (DLP)** : découvrir, classer et protéger les données sensibles pour qu'elles ne fuient pas. Sensitive Data Protection de Google Cloud le fait.
- **Accès privilégié** : comptes disposant de droits puissants, comme les administrateurs. Ils exigent la protection la plus forte et la surveillance la plus étroite.
- **Moindre privilège** : n'accorder à chaque personne ou service que l'accès nécessaire à sa tâche, et rien de plus.
- **Architecture zero trust** : ne jamais faire confiance à une requête du seul fait qu'elle vient de l'intérieur du réseau ; vérifier l'identité, l'appareil et le contexte pour chaque requête.
- **Sécurité par défaut** : les produits sont livrés avec des paramètres sécurisés déjà activés, comme le chiffrement, si bien que les clients sont protégés sans étapes supplémentaires.
- **Posture de sécurité** : l'état de sécurité global d'une organisation, y compris ses contrôles, ses configurations et ses risques connus.
- **Cyber-résilience** : la capacité à continuer de fonctionner et à se rétablir rapidement pendant et après une attaque.
- **Pare-feu** : un contrôle qui autorise ou bloque le trafic réseau selon des règles.
- **Chiffrement** : transforme des données lisibles (texte clair) en données illisibles (texte chiffré) à l'aide d'une clé. Le **déchiffrement** inverse l'opération avec la bonne clé.

### Chiffrement dans ses trois états

- **Au repos** : données stockées sur disque ou dans une base de données. Google Cloud chiffre par défaut les données client au repos, sans action requise. Les clients peuvent aussi gérer leurs propres clés, par exemple avec Cloud Key Management Service.
- **En transit** : données qui circulent sur un réseau. Google chiffre et authentifie les données en transit sur une ou plusieurs couches réseau lorsqu'elles quittent les limites physiques que Google contrôle, et utilise TLS pour le trafic vers les services Google.
- **En cours d'utilisation** : données traitées en mémoire. Le **Confidential Computing** garde les données chiffrées même pendant leur traitement, grâce à une protection matérielle, si bien que même l'hôte ne peut pas les lire.

| État | Exemple | Protection sur Google Cloud |
|---|---|---|
| Au repos | Dossiers de prescription dans Cloud SQL | Chiffrement au repos par défaut ; clés gérées par le client en option |
| En transit | L'application du magasin envoie une prescription | TLS et chiffrement en transit de Google |
| En cours d'utilisation | Tâche d'analyse qui traite les dossiers | Confidential Computing |

## Comment cela fonctionne en pratique

Le RSSI répond au conseil avec une carte des risques d'une page.

```text
Risque                      Contrôle                                  Responsable
Hameçonnage -> rançongiciel vérification en deux étapes pour tout le personnel, IT
                            filtrage des courriels, sauvegardes conservées à part
Bucket mal configuré        politique d'organisation : bloquer l'accès public ;  Équipe cloud
                            résultats de Security Command Center examinés
Cryptominage avec clés volées moindre privilège, pas de clés de longue durée, Équipe cloud
                            alertes budgétaires en cas de dépense soudaine
DDoS sur le portail patients Cloud Armor en périphérie                    Équipe cloud
Fuite de données de prescriptions analyses Sensitive Data Protection,     Propriétaire des données
                            chiffrement au repos (par défaut)
Dommages physiques          déploiement multizone, sauvegardes dans        Équipe cloud
                            une autre région
Injection de prompt (chatbot) Model Armor filtre les prompts et les réponses  Équipe IA
```

### Le cloud est-il plus sûr ?

La réponse du RSSI est honnête : l'infrastructure du fournisseur est mieux protégée que la salle serveur de la pharmacie, et le chiffrement est activé par défaut. La pharmacie reste responsable des identités, des accès et de la configuration. La migration est plus sûre si ces devoirs du client sont bien remplis, et plus risquée s'ils sont ignorés.

### Appliquer la triade CIA

Pour les prescriptions, l'intégrité est critique : une posologie modifiée peut nuire à un patient. Les journaux d'audit enregistrent chaque modification, et seuls les pharmaciens peuvent écrire des dossiers. La disponibilité est tout aussi critique : le système fonctionne sur plusieurs zones. La confidentialité est protégée par le chiffrement et le moindre privilège.

## Pièges courants

- **Supposer que le fournisseur sécurise tout.** Les clients restent responsables des identités, des accès, des données et de la configuration.
- **Ignorer les mauvaises configurations.** C'est l'une des causes les plus fréquentes des violations dans le cloud.
- **Confondre intégrité et confidentialité.** La confidentialité concerne qui peut lire ; l'intégrité concerne la modification des données.
- **Oublier les données en cours d'utilisation.** Le chiffrement au repos et en transit ne protège pas les données en mémoire ; le Confidential Computing le fait.
- **Traiter le zero trust comme un produit.** C'est une approche : vérifier chaque requête, à chaque fois.
- **Laisser l'IA hors du modèle de menaces.** Les chatbots et les agents ajoutent des risques, comme l'injection de prompt.

## Points clés de l'examen

- Reconnaître les menaces courantes, y compris les attaques contre les LLM, et leur impact métier.
- Expliquer en quoi la responsabilité de sécurité diffère entre le cloud et le sur site.
- Définir contrôle, conformité, confidentialité, intégrité et disponibilité.
- Définir DLP, accès privilégié, moindre privilège, zero trust, sécurité par défaut, posture, résilience, pare-feu et chiffrement.
- Expliquer le chiffrement au repos, en transit et en cours d'utilisation.

## Résumé

- Les menaces vont des attaques DDoS et des rançongiciels aux mauvaises configurations et aux attaques contre les LLM.
- Dans le cloud, le fournisseur sécurise l'infrastructure ; le client sécurise ses données, ses accès et ses paramètres.
- La triade CIA : confidentialité, intégrité, disponibilité ; s'ajoutent le contrôle et la conformité.
- Le moindre privilège et le zero trust limitent ce qu'un attaquant peut atteindre.
- Google Cloud chiffre les données au repos par défaut et protège les données en transit.
- Le Confidential Computing protège les données pendant leur traitement.
