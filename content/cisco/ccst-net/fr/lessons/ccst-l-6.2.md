---
id: ccst-l-6.2
exam: ccst-net
lang: fr
title: "Concepts fondamentaux de la sécurité"
summary: "Décrire la triade CIA (confidentialité, intégrité, disponibilité), AAA, MFA, le chiffrement, les certificats, la complexité des mots de passe, les annuaires d'identité et les menaces courantes."
---

## Scénario

Des collaborateurs cliquent sur un lien de facture soigné, un serveur rejette un certificat valide et un compte verrouillé réinitialise un mot de passe trois fois dans la même matinée. Les concepts de sécurité s'entremêlent dans chaque récit utilisateur. Confidentialité, intégrité et disponibilité (CIA) nomment ce que signifie la protection. Authentification, autorisation et traçabilité (AAA) nomment la mécanique d'accès. Le chiffrement et les certificats portent l'identité et le secret sur les câbles. Hameçonnage, logiciels malveillants, spam et déni de service nomment les forces adverses. La maîtrise au niveau débutant consiste à traduire calmement la panique des utilisateurs dans ces termes, puis à orienter l'incident sans altérer les preuves par mégarde.

## Ce qu'il faut savoir

### Objectifs CIA pour chaque décision de contrôle

La confidentialité signifie que seules les parties autorisées peuvent lire les données. Le chiffrement, le contrôle d'accès et la sécurité physique servent la confidentialité. L'intégrité signifie que les données et les systèmes restent exacts et non modifiés sauf par un changement autorisé. Le hachage, les signatures, le contrôle des changements et les sauvegardes servent l'intégrité. La disponibilité signifie que les utilisateurs autorisés peuvent accéder aux systèmes quand ils en ont besoin. La redondance, la planification des capacités, les sauvegardes et la résistance au déni de service servent la disponibilité. Les contrôles arbitrent souvent entre ces objectifs. Un verrouillage agressif des comptes protège la confidentialité et l'intégrité tout en mettant la disponibilité en péril lors d'attaques sur les mots de passe. Les questions d'examen demandent quel objectif sert principalement un contrôle décrit.

L'authentification répond à la question : qui êtes-vous ? L'autorisation répond à la question : que pouvez-vous faire après preuve d'identité ? La traçabilité (accounting) enregistre ce qui a été fait pour l'audit et la facturation. La triade AAA structure les systèmes d'identité, des serveurs de connexion au contrôle d'accès réseau. Une connexion réussie suivie d'un refus d'accès à un fichier relève d'une limite d'autorisation, et non d'un échec d'authentification. Les journaux complètent la triade en préservant les preuves pour les enquêtes. L'absence de traçabilité transforme les incidents en souvenirs invérifiables.

Des objectifs complémentaires apparaissent parfois dans des listes étendues, notamment la non-répudiation via les signatures et l'auditabilité via la journalisation. Le périmètre de niveau débutant se concentre sur les trois piliers CIA et les trois piliers AAA. Les formulations de scénarios relient les contrôles aux objectifs : un transfert de fichiers chiffré sert la confidentialité en transit. Les signatures numériques servent l'intégrité et la non-répudiation. L'équilibrage de charge et les sauvegardes servent la disponibilité. Nommer l'objectif précis évite les réponses vagues composées de jargon de sécurité.

### Mécanique d'identité : mots de passe, MFA, annuaires et certificats

Les règles de complexité des mots de passe combinent longueur, unicité et résistance aux devinettes. Les recommandations modernes privilégient les longues phrases secrètes, le contrôle par rapport aux listes de fuites connues, la limitation de débit et les temporisations ou verrouillages plutôt que le renouvellement rituel avec symboles imposés qui pousse à la réutilisation. L'authentification multifacteur (MFA) ajoute une seconde classe de preuve au-delà de la connaissance, comme un facteur de possession (application d'authentification ou jeton matériel), un facteur d'inhérence biométrique ou un signal de localisation dans les architectures basées sur le risque. La MFA atténue le vol de mot de passe et la réutilisation par hameçonnage, bien que les proxys d'hameçonnage en temps réel puissent encore dérober des sessions et que les flux d'inscription nécessitent une protection.

Les annuaires et magasins d'identités conservent les comptes et leurs attributs. Les magasins locaux résident sur un seul appareil. Les services d'annuaire centralisent de nombreux systèmes avec réplication et stratégies de groupe. Les fournisseurs d'identité cloud fédèrent la connexion entre applications grâce aux protocoles d'authentification unique (SSO). Chaque magasin régit le provisionnement, la rapidité de déprovisionnement, la politique de mots de passe et les procédures de récupération. Les comptes orphelins d'anciens collaborateurs constituent des constats d'audit dans tous les modèles. Les réinitialisations par le centre de support suivent des règles de vérification d'identité, car la récupération de compte représente souvent la porte d'authentification la plus fragile dans les organisations.

Les certificats lient des clés publiques à des identités par l'intermédiaire d'autorités de certification (CA). Les certificats TLS authentifient les serveurs web et chiffrent les sessions. Les certificats d'appareil authentifient l'accès au réseau. Les certificats de signature de code authentifient les éditeurs de logiciels. L'expiration, les noms erronés, les émetteurs non approuvés et les horloges décalées provoquent les avertissements habituels du navigateur. La santé des certificats relève d'une hygiène opérationnelle avec calendriers de renouvellement et inventaire. Les algorithmes de chiffrement se répartissent entre conceptions symétriques pour le chiffrement en masse avec clés partagées et conceptions asymétriques pour l'échange de clés et les signatures. TLS combine ces deux familles en pratique.

### Menaces réellement rencontrées par le personnel

Les messages d'hameçonnage (phishing) usurpent l'identité d'expéditeurs de confiance pour récolter des identifiants, des paiements ou déclencher l'exécution de logiciels malveillants. Le spam est un courrier non sollicité envoyé en masse qui véhicule l'hameçonnage et les logiciels malveillants à grande échelle. Les leurres modernes utilisent des factures crédibles, des avis de livraison, des invitations à des documents partagés et l'usurpation de dirigeants. Les identifiants récoltés alimentent la prise de contrôle de comptes, les règles de boîte aux lettres et des vagues d'hameçonnage interne. Les canaux de signalement comptent autant que les filtres. Les boutons de signalement en un clic et les en-têtes préservés accélèrent les blocages et les alertes aux autres utilisateurs.

Les logiciels malveillants (malware) couvrent virus, vers, chevaux de Troie, rançongiciels, logiciels espions et chargeurs diffusés via pièces jointes, téléchargements, supports amovibles et services exploités. Les rançongiciels chiffrent ou volent les données à des fins d'extorsion et transforment les défaillances de disponibilité et de confidentialité en pression financière. La défense superpose détection sur les terminaux, correctifs, moindre privilège, filtrage de messagerie, sauvegardes testées par restauration et segmentation réseau. Les attaques par déni de service (DoS) saturent la bande passante, les services ou les ressources applicatives pour détruire la disponibilité. Les inondations volumétriques visent les liaisons. Les attaques protocolaires et applicatives visent les serveurs et les tables d'état.

Les premiers gestes d'incident protègent les personnes et les preuves. Déconnectez un terminal suspecté d'être compromis des réseaux joignables selon les consignes de politique interne. Préservez les captures d'écran, les heures, les adresses d'expéditeur et les empreintes (hash) de fichiers au lieu de tout supprimer précipitamment. Réinitialisez les identifiants via les circuits approuvés lorsqu'une compromission est plausible. Escaladez aux responsables sécurité avec les faits chronologiques. Les initiatives hâtives qui effacent les journaux détruisent les enquêtes. Les scénarios d'examen privilégient le confinement accompagné de la préservation des preuves plutôt que les correctifs locaux précipités.

## Comment cela fonctionne en pratique

Inspectez un avertissement de certificat suspect sous Windows en vérifiant la santé de l'horloge et les données d'adressage avant d'accuser le serveur web.

```
Windows identity checks
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Browser warning evidence to record
Certificate name shown
Issuer shown
Validity dates shown
Device clock date and time
```

Les informations de passerelle et de DNS fournies par DHCP valident les bases d'adressage. L'état de l'horloge révèle un décalage susceptible de faire apparaître un certificat valide comme non encore valide ou expiré. Les champs du texte d'avertissement distinguent une discordance de nom, une expiration ou un défaut de confiance. Chaque verdict oriente différemment le travail : réparation du service de temps, renouvellement du certificat, correction DNS ou escalade de sécurité lorsqu'une usurpation est plausible. La mécanique d'identité devient visible à travers ces quatre champs.

| Concept | Question résolue | Exemple de contrôle | Objectif servi |
| --- | --- | --- | --- |
| Authentification | Qui êtes-vous | Mot de passe plus MFA | Porte de confidentialité |
| Autorisation | Que pouvez-vous faire | Permissions de groupe sur partages | Accès au moindre privilège |
| Traçabilité (Accounting) | Que s'est-il passé | Journaux centralisés horodatés | Preuves d'enquête |
| Chiffrement | Qui peut lire le contenu | TLS sur le port 443 | Confidentialité en transit |
| Certificats | À qui appartient cette clé | Identité serveur signée par CA | Intégrité et confiance |

## Pièges courants

- Qualifier tout problème de connexion d'échec d'authentification alors que l'autorisation a refusé l'accès.
- Traiter les rituels de complexité des mots de passe comme un substitut à la MFA et au contrôle des fuites.
- Supprimer un message suspect avant que les en-têtes et les preuves ne soient préservés.
- Accuser les serveurs pour des avertissements de certificat causés par une horloge client décalée.
- Signaler un hameçonnage en transférant simplement le leurre sans utiliser le circuit de signalement.

## Points clés de l'examen

- CIA désigne les objectifs de protection. AAA désigne la mécanique d'accès.
- La MFA ajoute une seconde classe de preuve au-delà des mots de passe.
- Les annuaires d'identité centralisent comptes, groupes et récupération.
- Les certificats lient les clés aux noms via des autorités de certification.
- L'hameçonnage, les logiciels malveillants, le spam et le déni de service menacent des objectifs différents.

## Résumé

- Nommez l'objectif avant de vanter un contrôle.
- L'authentification, l'autorisation et la traçabilité échouent séparément.
- Les flux de récupération méritent la même rigueur que les connexions.
- Les signalements de menaces préservent les preuves par conception.
- Escaladez toute compromission avec la chronologie et les artefacts intacts.
