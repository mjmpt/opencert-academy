---
id: ccst-l-1.5b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: fr
title: 'Services de noms et d''adresses en profondeur : DNS et DHCP'
summary: Approfondir DNS et DHCP, y compris les caches, types d'enregistrements, l'échange DORA, les baux, les relais et les signatures de panne.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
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
Un ordinateur portable de succursale démarre chaque matin sur un petit désastre. L'adresse semble correcte, la messagerie échoue par nom et une ancienne imprimante conserve un nom réseau disparu dans un raccourci. Trois jours de tickets désignent trois coupables différents jusqu'à ce que quelqu'un aligne les preuves : le portable a renouvelé son bail depuis un relais, le cache du résolveur conservait une réponse obsolète et l'enregistrement de l'imprimante pointait vers une adresse retirée. Les services de noms et d'adresses échouent silencieusement et se contredisent via les caches. Une maîtrise approfondie de DNS et DHCP transforme ces contradictions en diagnostics en cinq minutes grâce à `nslookup` et à l'inspection des baux.
:::

## Ce qu'il faut savoir

### Échange DHCP, baux et comportement des relais

DHCP commence par un message Discover en diffusion (broadcast) émis par un client sans bail valide. Les serveurs répondent par des messages Offer contenant une adresse proposée et des paramètres. Le client diffuse un message Request sélectionnant une offre et annonçant sa demande. Le serveur choisi confirme par un bail (Acknowledgement) contenant l'adresse, le masque, les options de passerelle, les serveurs DNS, la durée du bail et l'identité du serveur. Les initiales DORA résument cet échange. Les demandes de renouvellement se font normalement en unicast à la moitié de la durée du bail, avec une tentative de réassociation (rebinding) en diffusion plus tard si le renouvellement échoue. L'expiration ramène le client au comportement Discover et à un éventuel repli vers `169.254` sur les systèmes Windows IPv4.

Les agents relais (relay agents) résolvent la frontière de diffusion. Une interface de routeur ou de commutateur tournée vers les clients peut transférer les diffusions DHCP en unicast vers un serveur configuré, en y ajoutant des données d'identité de circuit qui aident le serveur à attribuer l'étendue (scope) appropriée. Sans relais, un serveur DHCP central ne peut pas entendre les diffusions des clients d'autres sous-réseaux, et ces sous-réseaux restent sans adresse malgré un serveur sain. Les options d'étendue diffèrent par sous-réseau : le placement des relais et la conception des étendues vont donc de pair. Les réservations lient l'identité matérielle d'un client à une adresse fixe proposée pour les imprimantes, serveurs et interfaces de gestion nécessitant des noms stables.

Les preuves liées au bail séparent les pannes d'attribution des pannes de service. `ipconfig /all` sous Windows affiche l'état d'activation DHCP, l'adresse du serveur ainsi que les heures d'obtention et d'expiration du bail. Sous Linux, `dhclient` ou les vues réseau `systemd` exposent des attributions similaires. La détection d'adresse en double après l'attribution protège contre les conflits, et les journaux de conflits expliquent pourquoi des adresses sont retirées quelques minutes après leur attribution. L'épuisement de la capacité d'un serveur se manifeste par l'échec des nouveaux clients alors que les renouvellements réussissent, une signature confirmée par les statistiques du serveur lors de l'examen de la taille des pools.

### Enregistrements DNS, caches et chemins de résolution

Les zones DNS contiennent des enregistrements sous des noms. Les enregistrements A associent des noms à des adresses IPv4. Les enregistrements AAAA associent des noms à des adresses IPv6. Les enregistrements CNAME créent un alias vers un nom canonique et ne doivent pas coexister avec d'autres données sur le même nœud. Les enregistrements MX orientent vers les serveurs de messagerie avec des valeurs de préférence. Les enregistrements PTR assurent la correspondance inverse des adresses vers les noms. Les enregistrements SRV annoncent des services avec leurs ports pour les annuaires et systèmes collaboratifs. Les enregistrements TXT transportent des politiques et textes de vérification. Les tâches de support exigent généralement une bonne maîtrise de A, AAAA, CNAME, MX et PTR ainsi que la reconnaissance de SRV et TXT dans les scénarios de découverte de services.

Des caches existent au niveau des résolveurs stub, des systèmes d'exploitation, des navigateurs et des serveurs récursifs. Chaque réponse mise en cache porte une durée de vie (TTL) choisie par la zone faisant autorité. Les réponses négatives pour des noms inexistants sont brièvement mises en cache selon la politique de la zone. Les succès périmés et les échecs périmés se corrigent donc d'eux-mêmes selon les échéances TTL, ce que les utilisateurs frustrés perçoivent comme du hasard. Vider un cache local constitue un test diagnostic qui prouve l'implication du cache si la requête suivante change. Les correctifs permanents résident dans les données faisant autorité, le choix des TTL et la configuration du résolveur.

La sélection du résolveur façonne chaque requête. DHCP peut distribuer des résolveurs d'entreprise, des proxys de routeur ou des résolveurs publics selon la conception. Les listes de recherche de suffixes de domaine complètent les noms courts avant d'interroger. Les fichiers `hosts` supplantent tout le DNS pour les noms qui y figurent sur chaque plateforme. Les transports DNS chiffrés modifient qui peut observer les requêtes et quel résolveur répond, les politiques d'entreprise contrôlant ces choix sur les flottes gérées. Lancer `nslookup` vers un serveur nommé contourne le cache local et la logique de suffixes, c'est pourquoi sa ligne d'en-tête indiquant le serveur répondant compte plus que la seule réponse lors des incidents.

### Signatures de panne séparant les deux services

Les signatures de panne DHCP incluent des adresses de repli `169.254`, des conflits d'adresses en double, des adresses correctes accompagnées de mauvaises passerelles provenant de serveurs illégitimes (rogue DHCP) et des baux issus de la mauvaise étendue après un déplacement. Un serveur DHCP illégitime sur un LAN entre en concurrence avec le serveur légitime et gagne parfois la course, ce qui explique des passerelles erronées intermittentes sans motif apparent. Des fonctionnalités de commutateur telles que DHCP snooping contrent les serveurs illégitimes sur les réseaux gérés. L'épuisement d'étendue et une mauvaise configuration de relais restent les causes habituelles dans les architectures documentées.

Les signatures de panne DNS incluent une réussite par adresse accompagnée d'un échec par nom, de mauvaises réponses d'adresse dues à des caches périmés ou au fichier `hosts`, des lenteurs de résolution qui disparaissent avec des cibles IP et des échecs sur un seul nom qui persistent malgré un changement de résolveur. Les réponses IPv6 AAAA peuvent perturber les clients double pile (dual stack) lorsque les chemins IPv6 sont incomplets, provoquant des délais alors qu'IPv4 réussirait instantanément. Tester les deux familles par nom évite de déclarer le DNS sain à partir d'une réponse IPv4 seule lors d'incidents IPv6.

L'ordre combiné des preuves est fixe. Lisez d'abord le bail pour connaître l'adresse, la passerelle et les résolveurs configurés. Effectuez un `ping` vers la passerelle par adresse pour prouver le chemin local. Effectuez un `ping` vers la cible par adresse pour prouver le chemin routé. Interrogez le nom cible avec `nslookup` auprès du résolveur configuré puis d'un résolveur fiable connu. Comparez les réponses et les types d'enregistrements. Chaque résultat disculpe un service et incrimine l'autre avec des preuves exploitables par un fournisseur ou un ingénieur senior sans refaire l'intervention.

## Comment cela fonctionne en pratique

Exécutez l'ordre combiné des preuves sur un ordinateur portable Windows où la messagerie échoue par nom alors que les tests par adresse réussissent.

```
Ordre de collecte des éléments Windows
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 203.0.113.25
nslookup mail.example-office.test
nslookup mail.example-office.test 192.168.20.53
ipconfig /displaydns
```

La sortie du bail nomme le résolveur configuré. Les réponses de la passerelle et de l'adresse cible valident l'attribution DHCP et l'accessibilité routée. Le `nslookup` par défaut expose l'en-tête du serveur répondant pour le comparer à une requête directe vers le résolveur connu. La vue `displaydns` montre les réponses en cache et les valeurs TTL restantes. Des réponses divergentes entre chemins incriminent le cache ou la sélection du résolveur. Des réponses erronées identiques sur un serveur fiable connu incriminent les données de zone faisant autorité. DHCP est disculpé ou incriminé par les champs du bail avant même d'aborder la théorie DNS.

| Signature | Service probable | Test décisif | Orientation du correctif permanent |
| --- | --- | --- | --- |
| Adresse `169.254` | DHCP | La vue du bail ne montre aucune attribution | Serveur, relais, étendue, chemin câblé |
| Mauvaise passerelle par intermittence | Serveur DHCP illégitime ou erreur d'étendue | Examen de l'identité du serveur dans le bail | Supprimer le serveur illégitime, corriger étendues et relais |
| `ping` IP OK, nom échoue | DNS | `nslookup` comparé au `ping` par adresse | Données du résolveur ou correction du cache |
| Nom résolu de manière erronée | Cache DNS ou fichier `hosts` | Comparaison par requête directe sur serveur | Données faisant autorité, vidage comme preuve |
| Noms lents, adresses rapides | Famille DNS ou chemin | Requêtes A et AAAA | Chemin du résolveur et complétude IPv6 |

### Analyse guidée d’un ticket : distinguer un bail d’un enregistrement de nom

L’adresse de l’ordinateur portable semble correcte, mais cela indique seulement la configuration qu’il détient actuellement. Vérifiez la source du bail et l’heure de son renouvellement pour confirmer que le relais a fourni une offre actuelle pour le bon sous-réseau. Interrogez ensuite le résolveur configuré pour le service de courrier et comparez la réponse à l’enregistrement actuel attendu. Un cache local périmé peut conserver un ancien résultat même après la modification d’un enregistrement faisant autorité. Notez donc si une nouvelle recherche depuis un autre client ou un autre résolveur donne un résultat différent. Le raccourci de l’imprimante correspond à un problème d’enregistrement distinct : si son nom pointe vers une adresse retirée, vider le cache de l’ordinateur portable ne mettra pas à jour l’enregistrement ni ne corrigera l’adresse de l’imprimante. Coordonnez la correction avec la personne qui administre la zone, puis vérifiez la réponse du résolveur de l’agence après la durée de vie du cache concerné. Consignez les éléments DHCP et DNS dans des champs distincts du ticket, car un renouvellement réussi ne prouve pas que la résolution de nom fonctionne, et une réponse DNS correcte ne prouve pas que l’hôte détient un bail valide. Vous éviterez ainsi des réinitialisations répétées qui effacent les éléments utiles sans corriger la source du problème.

:::predict L’ordinateur portable de l’agence a renouvelé son bail par un relais, le courrier échoue lorsqu’on utilise son nom et un raccourci d’imprimante renvoie vers une adresse retirée. Que faut-il vérifier séparément ?
Vérifiez la source du bail de l’ordinateur portable, le sous-réseau et l’état du renouvellement, puis examinez séparément la réponse du résolveur pour le courrier et l’enregistrement de l’imprimante. Comparez les résultats périmés en cache à une nouvelle requête et confirmez la propagation de l’enregistrement corrigé ; un bail DHCP valide ne peut pas corriger les données DNS.
:::

:::warning Pièges courants
- Accuser les serveurs DNS alors que le client n'a jamais reçu de bail.
- Vider les caches à répétition comme solution permanente pour de mauvaises données faisant autorité.
- Ignorer les serveurs DHCP illégitimes derrière des passerelles erronées intermittentes.
- Tester uniquement les noms IPv4 lors de lenteurs en double pile.
- Laisser les adresses des imprimantes changer chaque nuit au lieu de réserver leurs baux.
:::

:::exam-lens Points clés de l'examen
- DORA résume Discover, Offer, Request, Acknowledgement.
- Les relais acheminent les diffusions DHCP au-delà des limites routées.
- Les réservations stabilisent les adresses d'infrastructure.
- Les caches transforment les réponses DNS en preuves bornées par un TTL.
- `nslookup` vers un serveur nommé sépare le cache de la zone faisant autorité.
:::

## Résumé

- Les preuves du bail précèdent les preuves de résolution de noms dans l'ordre de diagnostic.
- Les sources d'attribution illégitimes expliquent les pannes intermittentes de passerelle.
- Les familles d'enregistrements comptent lors des incidents en double pile.
- Les requêtes directes prouvent les fautes de résolveur ou de zone.
- Les réservations mettent fin aux confusions de réadressage pour les équipements fixes.
