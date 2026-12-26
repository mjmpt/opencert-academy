---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: fr
title: Configurer l’authentification et les clients point à site
summary: Configurer les méthodes d’identité et les profils clients point à site, puis diagnostiquer les échecs d’authentification, de routage,
  de DNS et propres à chaque plateforme.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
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
Une équipe d’analytique médicale étend l’accès distant, jusque-là limité à un petit pilote Windows, aux appareils Windows et macOS. L’architecture de sécurité prévoit une connexion avec Microsoft Entra, tandis qu’un ancien groupe de sous-traitants s’authentifie toujours via un service RADIUS. Le profil de passerelle actuel a été généré avant l’approbation du nouveau pool client et des paramètres DNS. Vous devez configurer le parcours d’authentification, publier un package client correct et résoudre les problèmes signalés par les utilisateurs sans affaiblir les contrôles d’accès.
:::

## Ce que vous devez savoir

### L’authentification Microsoft Entra ID a des prérequis précis

L’authentification Microsoft Entra ID pour Azure VPN Gateway est prise en charge uniquement avec les combinaisons documentées de configuration de passerelle, de type de tunnel et de client VPN. Consultez la procédure Microsoft Learn à jour pour connaître les exigences relatives au locataire, à la passerelle et au client. L’administrateur configure les valeurs de locataire et d’audience appropriées, active le tunnel P2S pris en charge et télécharge un profil prévu pour cette configuration. Un profil OpenVPN générique peut ne pas contenir les paramètres propres à Entra nécessaires à la connexion.

La configuration de l’identité doit respecter le principe du moindre privilège. Attribuez l’accès uniquement aux groupes qui ont besoin d’une connectivité distante et vérifiez régulièrement leur appartenance. L’authentification confirme l’identité de l’utilisateur, mais ne lui donne pas automatiquement accès à toutes les applications ou sous-réseaux. Utilisez des contrôles réseau et l’autorisation des applications pour limiter les ressources accessibles à un client authentifié. Mettez les échecs de connexion et les événements de connexion VPN à la disposition de l’équipe des opérations, tout en évitant de collecter des données personnelles inutiles.

Une connexion réussie dans le navigateur peut tout de même être suivie d’un échec du tunnel client. Vérifiez si la version installée d’Azure VPN Client prend en charge le profil généré et si celui-ci a été importé correctement. Vérifiez le locataire sélectionné, l’admissibilité du compte et les éventuelles étapes d’inscription du client indiquées dans la documentation. Comparez la configuration de l’utilisateur en échec avec celle d’un appareil géré qui fonctionne, mais ne copiez pas de jetons d’authentification ni de secrets propres à un utilisateur entre les terminaux.

### L’authentification RADIUS délègue la décision

Avec RADIUS, Azure VPN Gateway envoie des demandes d’authentification au serveur RADIUS configuré. La passerelle doit pouvoir communiquer avec ce serveur et disposer d’une configuration correspondante, notamment du secret partagé. Le service RADIUS doit reconnaître l’utilisateur qui se connecte et renvoyer un résultat d’autorisation ou de rejet. Examinez ensemble les journaux du serveur et les diagnostics de la passerelle pour localiser l’échec. Un délai d’attente indique un problème de connectivité, de pare-feu ou de disponibilité du service. Un rejet explicite oriente plutôt vers la stratégie utilisateur ou les informations d’identification.

Prévoyez la disponibilité de RADIUS. Utilisez la configuration prise en charge de serveurs principal et secondaire, le cas échéant, validez les routes et les règles de sécurité depuis le sous-réseau de la passerelle, puis testez le basculement. Renouvelez le secret partagé de manière sécurisée des deux côtés. Ne l’incluez pas dans un script validé dans le contrôle de code source ni dans un ticket. Si l’organisation ne peut pas exploiter le parcours RADIUS de manière fiable, privilégiez une méthode d’authentification qui répond aux mêmes exigences avec moins de dépendances.

### Authentification par certificat et exigences du client

L’authentification par certificat dépend d’une chaîne valide entre le certificat client et le certificat racine approuvé configuré pour la passerelle VPN. Vérifiez que le certificat est dans sa période de validité, qu’il est destiné à l’usage d’authentification requis et qu’il est installé avec sa clé privée sur l’appareil qui se connecte. Un certificat installé uniquement dans un magasin utilisateur peut être invisible pour un client qui attend un certificat machine, et inversement. Suivez la procédure d’importation propre à la plateforme.

La révocation et le renouvellement doivent être planifiés. Un ordinateur portable perdu ne doit pas conserver l’accès simplement parce qu’un fichier de profil a été supprimé d’un portail. Utilisez le processus de gestion du cycle de vie des certificats de l’organisation et vérifiez comment la configuration Azure sélectionnée traite les certificats révoqués ou expirés. Si plusieurs certificats racines approuvés sont configurés, suivez les groupes de clients qui dépendent de chacun afin que leur retrait ne déconnecte pas les utilisateurs de manière inattendue.

### Configurer et distribuer le profil client

Le package de profil fait partie de la configuration de production. Il identifie la passerelle et le comportement de connexion, et peut contenir une configuration propre au protocole. Générez un nouveau profil après les changements pertinents de la passerelle et distribuez-le à l’aide des outils de gestion des terminaux. Les utilisateurs ne doivent pas télécharger des profils arbitraires depuis un lecteur partagé ou un lien qui peut être remplacé sans vérification.

Les systèmes d’exploitation clients diffèrent par les protocoles pris en charge, les magasins de certificats et les étapes d’importation du profil. Maintenez des instructions distinctes et testées pour chaque plateforme. Pour OpenVPN, utilisez l’application cliente documentée par Microsoft pour le mode d’authentification sélectionné. Pour IKEv2 ou SSTP, vérifiez la prise en charge de la plateforme et la configuration requise du client intégré. Maintenez les versions des clients à jour selon la stratégie de gestion des terminaux et testez les mises à niveau dans un groupe pilote.

Si le tunneling complet est requis, acheminez le trafic Internet des clients via Azure et tenez compte de l’inspection du pare-feu, de la connectivité sortante et de la capacité. Si le tunneling fractionné est utilisé, acheminez uniquement les préfixes privés approuvés via le VPN et indiquez que le trafic Internet ordinaire sort localement. Le comportement DNS doit correspondre à la décision de routage. Un résolveur inaccessible via le tunnel actif ne peut pas résoudre les noms privés. Testez un nom privé et un nom externe pour confirmer le parcours prévu.

### Diagnostiquer à partir des éléments observables

Recueillez la catégorie d’identité de l’utilisateur, le système d’exploitation et la version du client, la version du profil, l’heure de connexion, l’adresse IP client attribuée, la méthode d’authentification et le texte d’erreur pertinent. Ne demandez pas à l’utilisateur d’envoyer des clés privées, des mots de passe ou le contenu de jetons. Comparez l’événement aux diagnostics de la passerelle et, pour RADIUS, à l’enregistrement correspondant de la demande sur le serveur.

Un échec d’authentification doit être examiné au niveau de l’identité, du certificat ou de RADIUS. Un échec de négociation du tunnel nécessite de vérifier la prise en charge du protocole, la configuration du profil et les paramètres de la passerelle. Si le client est connecté mais ne peut pas atteindre un sous-réseau, examinez les routes, les NSG, le pare-feu et le chemin de retour. Un échec de résolution d’un nom privé nécessite de vérifier le serveur DNS et les suffixes. Cet ordre évite de remplacer un profil client fonctionnel pour résoudre une règle d’application sans rapport avec le problème.

## Fonctionnement pratique

L’équipe répartit les utilisateurs en deux groupes. Les employés utilisent l’authentification Microsoft Entra avec la configuration de client OpenVPN prise en charge. Les sous-traitants continuent d’utiliser RADIUS tant que leur contrat est actif. L’équipe confirme que la référence SKU de la passerelle et les paramètres P2S prennent en charge les configurations requises, puis documente le package de profil associé à chaque groupe. Elle vérifie que le pool d’adresses est unique et que les préfixes distants et les adresses des résolveurs DNS sont accessibles depuis les clients.

L’opérateur configure les paramètres d’authentification P2S dans le volet de la passerelle du réseau virtuel, enregistre la configuration et récupère le package client approprié. Les libellés exacts de l’interface et la présentation du téléchargement peuvent changer avec les mises à jour du produit. La procédure de modification renvoie donc aux articles Microsoft à jour sur P2S avec Entra et la configuration du client. Le package est analysé, versionné et attribué à un petit groupe pilote via la gestion des terminaux.

Le test pilote consigne un enregistrement de diagnostic minimal :

```text
Groupe utilisateur : employé
Client : Azure VPN Client, appareil Windows géré
Version du profil : p2s-2026-12-12.2
Authentification : Microsoft Entra ID
Adresse client attribuée : 172.30.240.18
Tunnel : connecté
Recherche DNS privée : réussie
Test TCP applicatif : réussi
```

Pour le test des sous-traitants, l’ingénieur des opérations vérifie que la passerelle peut joindre le serveur RADIUS et que celui-ci enregistre la demande. Le compte de test est autorisé uniquement pour le groupe des sous-traitants. Lors d’une intervention de maintenance contrôlée, l’équipe renouvelle un secret partagé de test et confirme que les deux terminaux acceptent la nouvelle valeur avant de clôturer la modification.

Le guide d’assistance regroupe les erreurs selon l’étape observable. Si l’utilisateur ne peut pas se connecter, vérifiez l’attribution au groupe et la configuration documentée du locataire et du client. Si la connexion réussit mais qu’aucun tunnel ne se forme, comparez le protocole, la version du client et le profil. Si le tunnel se forme mais que les ressources privées sont inaccessibles, examinez les routes et les contrôles de sécurité. Si les noms privés ne sont pas résolus, testez l’adresse du serveur DNS configuré et vérifiez que sa route passe par le VPN. Si un seul système d’exploitation pose problème, comparez son protocole pris en charge et son magasin de certificats aux exigences officielles.

Lorsque le pool d’adresses de la passerelle ou le serveur DNS change, l’administrateur crée une nouvelle version du profil, la teste sur chaque plateforme cliente et la déploie dans le groupe pilote. Le déploiement général n’a lieu qu’après la réussite de la connexion, de l’établissement du tunnel, de la résolution DNS privée et de l’accès aux applications. L’ancien package reste disponible pour un retour arrière pendant la période de transition approuvée, puis il est retiré afin que les nouveaux appareils n’importent pas des paramètres obsolètes.

### Comparer les modèles d’authentification

| Méthode | Preuve d’identité | Principale dépendance opérationnelle | Éléments de diagnostic typiques |
| --- | --- | --- | --- |
| Microsoft Entra ID | Connexion de l’utilisateur avec une configuration de client prise en charge | Locataire, attribution de groupe et client VPN compatible | Enregistrement de connexion et version du profil client |
| RADIUS | Décision d’authentification du service RADIUS central | Connectivité de la passerelle et état du service RADIUS | Événement de passerelle et entrée de journal RADIUS correspondante |
| Certificat | Certificat client relié au certificat racine approuvé configuré | Émission, protection de la clé privée, renouvellement et révocation | Chaîne du certificat, validité et magasin client |

:::predict Les utilisateurs Windows et macOS ont besoin de l'authentification Entra, tandis que les sous-traitants utilisent toujours RADIUS ; le profil client généré précède un changement approuvé du pool et du DNS. Que faut-il corriger en premier ?
Confirmez les prérequis d'authentification de la passerelle et la prise en charge des plateformes clientes, régénérez le profil avec le pool et les paramètres DNS approuvés, puis distribuez le bon paquet à chaque groupe. Testez séparément le chemin RADIUS des sous-traitants et conservez son périmètre d'accès prévu.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Publier le profil P2S adapté à chaque groupe d'utilisateurs",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "Un pilote Windows et macOS nécessite l'authentification Entra, mais le paquet actuel précède un changement approuvé du pool d'adresses et du DNS. Que doit faire l'équipe en premier ?",
      "choices": [
        {
          "label": "Modifier l'ancien paquet sur chaque ordinateur portable et laisser le profil de passerelle inchangé.",
          "verdict": "avoid",
          "outcome": "Les configurations clientes peuvent diverger de la passerelle et les unes des autres.",
          "explain": "Le profil doit correspondre aux paramètres approuvés de la passerelle. Un paquet généré de manière reproductible fournit au pilote une configuration cohérente des routes et du DNS."
        },
        {
          "label": "Vérifier les prérequis de la passerelle et des clients, puis générer et tester un nouveau profil Entra avec les valeurs approuvées du pool et du DNS.",
          "verdict": "best",
          "outcome": "Le paquet correspond à la configuration approuvée actuelle et aux plateformes clientes testées.",
          "explain": "Un ancien paquet client peut contenir des paramètres de pool ou de DNS obsolètes. Confirmez la prise en charge de la plateforme et publiez un nouveau profil avant sa distribution.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "Les sous-traitants utilisent toujours RADIUS. Comment gérer leur chemin d'accès pendant la migration vers Entra ?",
      "choices": [
        {
          "label": "Conservez RADIUS comme chemin d'authentification distinct, documenté et testé, avec le périmètre d'utilisateurs et de réseau prévu.",
          "verdict": "best",
          "outcome": "La migration des effectifs peut continuer sans élargir ni interrompre discrètement l'accès des sous-traitants.",
          "explain": "Le scénario comporte deux groupes d'authentification. Validez chaque chemin et explicitez son périmètre d'accès au lieu de supposer qu'un seul profil convient aux deux."
        },
        {
          "label": "Basculer les sous-traitants vers le profil Entra sans vérifier leur préparation d'identité ni la compatibilité de leurs clients.",
          "verdict": "avoid",
          "outcome": "Les sous-traitants risquent de perdre l'accès ou de recevoir un profil dont ils ne peuvent pas satisfaire les exigences d'authentification.",
          "explain": "Il faut vérifier la méthode d'authentification, la préparation des utilisateurs et la prise en charge des clients pour chaque groupe avant toute modification du profil."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Utiliser un profil prévu pour un autre mode d’authentification.** Générez et distribuez le package associé au tunnel et à la méthode d’identité configurés.
- **Supposer que la connexion avec l’identité donne un large accès réseau.** Appliquez une autorisation réseau et applicative après l’authentification.
- **Négliger la connectivité RADIUS.** Une stratégie utilisateur correcte ne sert à rien si la passerelle ne peut pas contacter le serveur.
- **Partager des clés privées de certificat.** Émettez des identifiants adaptés aux appareils et protégez leur cycle de vie.
- **Ne tester qu’un seul système d’exploitation.** Validez les versions réelles des clients, l’importation des profils et les magasins de certificats sur chaque plateforme prise en charge.
- **Confondre l’état de connexion avec le fonctionnement du DNS ou des applications.** Testez séparément le résolveur, le nom privé, la route et le port de l’application.
:::

:::exam-lens Points clés de l’examen
- Configurez l’authentification Entra ID, RADIUS ou par certificat uniquement avec des exigences compatibles pour le tunnel et le client.
- Identifiez le rôle des paramètres du locataire, de l’attribution utilisateur, de la connectivité RADIUS et des certificats racines approuvés.
- Sélectionnez et distribuez le package de configuration client approprié.
- Dépannez la connexion, l’établissement du tunnel, les routes, le DNS et l’accès aux applications comme des étapes distinctes.
- Tenez compte de l’influence des exigences du système d’exploitation et du logiciel client sur la conception.
:::

## Résumé

- Le choix de la méthode d’authentification entraîne des dépendances distinctes en matière d’identité et de disponibilité.
- P2S avec Entra ID exige la combinaison documentée de configuration de passerelle et de client.
- RADIUS dépend de la connectivité au serveur, de paramètres correspondants et de la disponibilité du service.
- L’accès par certificat exige des certificats racines approuvés, des clés privées protégées et une gestion du cycle de vie.
- Les profils clients doivent correspondre au tunnel configuré et être testés sur chaque plateforme prise en charge.
- Le dépannage doit progresser de l’authentification vers les vérifications du tunnel, des routes, du DNS et des applications.
